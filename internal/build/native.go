package build

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"syscall"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/asm"
	"github.com/rm4n0s/varemara/internal/cgen"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/native"
	"github.com/rm4n0s/varemara/internal/obj"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/types"
	"github.com/rm4n0s/varemara/std"
)

// nativeEntry is the symbol that an executable without C starts at
// (std/runtime/start_linux_amd64.s).
const nativeEntry = "_start"

// nativeTarget is the one system and processor that the native backend writes
// programs for (SPEC P25).
const nativeTarget = "linux/amd64"

// threadFile is the file of the runtime that only a program with threads
// has in it: it calls a function that no other program has.
const threadFile = "thread_linux_amd64.s"

// threadSignalFile is the file that a program with threads and with signals has
// in the place of threadFile: a thread that ends blocks the signals first, so
// that the system does not write the frame of a handler on the stack that the
// thread gave back.
const threadSignalFile = "thread_signals_linux_amd64.s"

// signalFile is the file of the runtime that only a program with signals has
// in it (os/signal, step 41.6): the function that a handler returns to, which
// the system calls when the handler ends. It is a part of a program that
// reaches the function of C or of assembly that has the name sigreturnExtern.
const signalFile = "signal_linux_amd64.s"

// sigreturnExtern is the name of the function of assembly that signalFile
// defines (std/runtime/signal_linux.vare).
const sigreturnExtern = "vr_sigreturn"

// buildNative writes the executable itself (SPEC §16.4): no C compiler, no
// assembler and no linker is started.
//
// It is for a program that does not use C; writeObject is for the others. It
// fails with the tags of native.Compile, with PackageReadFailed and with
// ExeWriteFailed. A mistake in an assembly file is a diagnostic.
func buildNative(opts Options, pkgs []*Package, prog *lower.Program, added libraryObjects, ask *stackAsk, res *Result) error {
	opts.Timings.start(StageGenerate)
	img, err := native.Compile(prog, native.Objects{Runtime: append(added.runtime, added.calls...), Program: assembly(pkgs)}, native.Options{Entry: nativeEntry, CPU: opts.CPU, NeedCPU: true, Checked: opts.Checked, Rules: opts.Rules, Facts: ask.native(), Debug: debugOf(opts, pkgs, res.Set), Linking: func() { opts.Timings.start(StageLink) }})
	if err != nil || ask.nativeDone(res) {
		return err
	}
	opts.Timings.start(StageWrite)
	if opts.Keep != "" {
		if err := opts.keepImage(img, obj.ExeOptions{}); err != nil {
			return err
		}
	}
	return writeExecutable(opts.Output, img, obj.ExeOptions{})
}

// libraryObjects are the assembly files of the library that a build adds to a
// program besides those of its packages.
type libraryObjects struct {
	runtime []*asm.Object // the layer to the system, for a program that no C compiler links
	calls   []*asm.Object // what only a program that reaches it has (askedFiles)
}

// assembleLibrary assembles them, from the library that the packages pkgs were
// loaded with. It fails with PackageReadFailed; a mistake in a file is a diagnostic.
func assembleLibrary(opts Options, pkgs []*Package, prog *lower.Program, isNative, alone bool, res *Result) (libraryObjects, error) {
	var added libraryObjects
	var err error
	loader := opts.Loader
	for _, p := range pkgs {
		if p.stdDir != "" {
			loader.Std = treeFS{os.DirFS(p.stdDir), p.stdDir, opts.Loader.inputs}
		}
	}
	if alone {
		signals := slices.ContainsFunc(prog.Funcs, func(f *lower.Func) bool { return f.Extern == sigreturnExtern })
		if added.runtime, err = runtimeObjects(&loader, prog.Thread != nil, signals, res); err != nil {
			return added, err
		}
	}
	added.calls, err = askedObjects(&loader, prog, isNative, res)
	return added, err
}

// treeFS is the library in a tree on the disk (LoadTest). It notes the files that
// are read, as the loader does, so that the cache sees when one changes.
type treeFS struct {
	fs.FS
	dir    string
	inputs *inputs
}

// ReadFile implements fs.ReadFileFS.
func (t treeFS) ReadFile(name string) ([]byte, error) {
	content, err := fs.ReadFile(t.FS, name)
	if err == nil {
		t.inputs.file(filepath.Join(t.dir, filepath.FromSlash(name)), content)
	}
	return content, err
}

// libraryFile notes a file of the library that a build has read besides the
// packages. A library in a tree on the disk notes its files itself.
func (c *Config) libraryFile(name string, content []byte) {
	if _, onDisk := c.Std.(treeFS); !onDisk {
		c.inputs.stdFile(name, content)
	}
}

// assembly returns the assembly files of the packages.
func assembly(pkgs []*Package) []*asm.Object {
	var all []*asm.Object
	for _, p := range pkgs {
		all = append(all, p.Assembly...)
	}
	return all
}

// usesC reports whether the program is one that uses C (SPEC §14.2): a
// package has files of C, names a library or a header, or declares a function
// that no assembly file of its own defines. Such a program is linked by a C compiler with the C library, so the
// runtime stands on that too. The runtime itself does not count: what it
// declares is its layer to the system.
func usesC(pkgs []*Package) (bool, error) {
	files, err := cFiles(pkgs)
	if err != nil || len(files) > 0 {
		return len(files) > 0, err
	}
	for _, p := range pkgs {
		if p.Result == nil || p.Result.Pkg == nil || p.Path == lower.RuntimePath {
			continue
		}
		if len(p.Result.Pkg.LinkDirectives()) > 0 || len(p.Result.Pkg.Includes()) > 0 {
			return true, nil
		}
		scope, assembled := p.Result.Pkg.Scope(), p.Assembled()
		for _, name := range scope.Names() {
			if fn, ok := scope.Lookup(name).(*types.Func); ok && fn.Extern() != "" && !assembled[fn.Extern()] {
				return true, nil
			}
		}
	}
	return false, nil
}

// writeObject writes the program as an object file into the directory dir,
// which it makes when it is not there, and beside it the C that starts it and
// its threads: the file start.c, and for a program with threads threads.c. It
// returns the files, for the C compiler. It fails with the tags of
// native.CompileUnit, with obj.TagObjectWriteFailed and with CWriteFailed.
func writeObject(dir string, unit *obj.Unit, prog *lower.Program) ([]string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, errors.NewErr(obj.TagObjectWriteFailed, err).SetMetadata("dir", dir)
	}
	name := filepath.Join(dir, "program.o")
	file, err := os.Create(name)
	if err != nil {
		return nil, errors.NewErr(obj.TagObjectWriteFailed, err).SetMetadata("file", name)
	}
	if err := obj.WriteObject(file, unit); err != nil {
		_ = file.Close()
		return nil, err
	}
	if err := file.Close(); err != nil {
		return nil, errors.NewErr(obj.TagObjectWriteFailed, err).SetMetadata("file", name)
	}
	parts := map[string]string{"start.c": startC(prog)}
	if prog.Thread != nil {
		parts["threads.c"] = cgen.Threads
	}
	srcs := []string{name}
	for _, part := range []string{"start.c", "threads.c"} {
		text, has := parts[part]
		if !has {
			continue
		}
		path := filepath.Join(dir, part)
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			return nil, errors.NewErr(TagCWriteFailed, err).SetMetadata("file", path)
		}
		srcs = append(srcs, path)
	}
	return srcs, nil
}

// startC is the C that starts a program of an object file: the function main,
// and for a program with threads the function that threads.c calls on a new
// thread. Both make a zero context, as the C backend does (cgen).
func startC(prog *lower.Program) string {
	context := fmt.Sprintf("    uint64_t ctx[%d] = {0};\n", (lower.Sizeof(lower.ContextType)+7)/8)
	var b strings.Builder
	b.WriteString("/* Written by the Varemara compiler. Do not edit. */\n#include <stdint.h>\n\n")
	fmt.Fprintf(&b, "void %s(void *ctx, int32_t argc, void *argv);\n\n", prog.Start.Symbol)
	fmt.Fprintf(&b, "int main(int argc, char **argv) {\n%s    %s(ctx, argc, argv);\n    return 0;\n}\n", context, prog.Start.Symbol)
	if prog.Thread != nil {
		fmt.Fprintf(&b, "\nvoid %s(void *ctx, void *arg);\nvoid vr_thread_main(void *arg);\n\n", prog.Thread.Symbol)
		fmt.Fprintf(&b, "void vr_thread_main(void *arg) {\n%s    %s(ctx, arg);\n}\n", context, prog.Thread.Symbol)
	}
	// The runtime marks memory for the address sanitizer through functions
	// of C (SPEC §27.4); an object file has none, and nothing here is built
	// with the sanitizer, so they do nothing.
	var hooks []string
	for _, f := range prog.Funcs {
		if f.Extern != "" {
			hooks = append(hooks, f.Extern)
		}
	}
	if text := cgen.AsanHooks("", hooks...); text != "" {
		b.WriteString("\n" + text)
	}
	return b.String()
}

// hasRuntimeObject reports whether a program that has threads, or signals, or
// both, has the file of the runtime with the name: the files of the threads and
// of the signals are a part of the programs that have them, and a program with
// both has the file of the threads that blocks the signals.
func hasRuntimeObject(name string, threads, signals bool) bool {
	switch name {
	case threadFile:
		return threads && !signals
	case threadSignalFile:
		return threads && signals
	case signalFile:
		return signals
	}
	return true
}

// runtimeObjects assembles the files of the package runtime that are written
// in assembly: the ones for the layer of Linux on this processor. The file of
// the threads and the file of the signals are a part of a program that has them.
func runtimeObjects(c *Config, threads, signals bool, res *Result) ([]*asm.Object, error) {
	library := c.Std
	if library == nil {
		library = std.FS
	}
	entries, err := fs.ReadDir(library, lower.RuntimePath)
	if err != nil {
		return nil, errors.NewErr(TagPackageReadFailed, err).SetMetadata("path", "std/"+lower.RuntimePath)
	}
	var objects []*asm.Object
	for _, e := range entries {
		name := e.Name()
		if !strings.HasSuffix(name, "_"+LayerLinux+"_amd64.s") || !hasRuntimeObject(name, threads, signals) {
			continue
		}
		full := path.Join(lower.RuntimePath, name)
		content, err := fs.ReadFile(library, full)
		if err != nil {
			return nil, errors.NewErr(TagPackageReadFailed, err).SetMetadata("path", "std/"+full)
		}
		c.libraryFile(full, content)
		file := res.Set.Add(&source.File{Name: "std/" + full, Content: content})
		objects = append(objects, asm.Assemble(file, res.Diags))
	}
	return objects, nil
}

// writeExecutable writes the image to the file name, which can be run.
func writeExecutable(name string, img *obj.Image, opts obj.ExeOptions) error {
	return writeProgram(name, func(w io.Writer) error { return obj.WriteExecutable(w, img, opts) })
}

// writeProgram writes a file that can be run. An executable that runs cannot
// be written over, so an old one is removed first.
//
// No other goroutine starts a process while the file is open: the new process
// would have it open too until it runs its own program, and the system does not
// run a file that somebody has open for writing ("text file busy").
func writeProgram(name string, write func(w io.Writer) error) error {
	syscall.ForkLock.RLock()
	defer syscall.ForkLock.RUnlock()
	// A directory is no old program: an empty one would be removed like one.
	if info, err := os.Lstat(name); err == nil && info.IsDir() {
		return errors.New(TagOutputIsDirectory, "the output is a directory: a program is written as a file", "file", name)
	}
	if err := os.Remove(name); err != nil && !os.IsNotExist(err) {
		return errors.NewErr(obj.TagExeWriteFailed, err).SetMetadata("file", name)
	}
	file, err := os.OpenFile(name, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
	if err != nil {
		return errors.NewErr(obj.TagExeWriteFailed, err).SetMetadata("file", name)
	}
	if err := write(file); err != nil {
		_ = file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return errors.NewErr(obj.TagExeWriteFailed, err).SetMetadata("file", name)
	}
	return nil
}

// keepImage writes what the executable was made of into the directory dir
// (-keep): the bytes of its sections, and a list of its symbols with their
// addresses, by address.
func (o *Options) keepImage(img *obj.Image, exe obj.ExeOptions) error {
	dir, layout := o.Keep, obj.LayoutOf(img, exe)
	symbols := append([]obj.Symbol(nil), img.Symbols...)
	sort.SliceStable(symbols, func(i, j int) bool {
		a, b := symbols[i], symbols[j]
		return layout.Addr(a.Section, a.Offset) < layout.Addr(b.Section, b.Offset)
	})
	var list strings.Builder
	for _, s := range symbols {
		fmt.Fprintf(&list, "%#x %6d %-7s %s\n", layout.Addr(s.Section, s.Offset), s.Size, s.Section, s.Name)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return errors.NewErr(TagKeepWriteFailed, err).SetMetadata("dir", dir)
	}
	for name, data := range map[string][]byte{"text.bin": img.Text, "rodata.bin": img.ROData, "data.bin": img.Data, "symbols.txt": []byte(list.String())} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			return errors.NewErr(TagKeepWriteFailed, err).SetMetadata("file", name)
		}
		o.made.keep(filepath.Join(dir, name))
	}
	return nil
}

// TagKeepWriteFailed is the tag of the error of what -keep asks for and that
// cannot be written.
const TagKeepWriteFailed = "KeepWriteFailed"

// TagOutputIsDirectory is the tag of the error of a program whose output file
// is a directory.
const TagOutputIsDirectory = "OutputIsDirectory"
