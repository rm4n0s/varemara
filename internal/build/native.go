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
// (std/runtime/start_sys_linux_amd64.s).
const nativeEntry = "_start"

// nativeTarget is the first system and processor that the native backend writes
// programs for (SPEC P25), and the one that it is the default backend for.
const nativeTarget = "linux/amd64"

// macTarget is the native Apple silicon target.
const macTarget = "darwin/arm64"

// hasNative reports whether the native backend writes programs for the target.
func hasNative(target string) bool {
	return target == macTarget || target == nativeTarget || target == crossTarget || target == riscvTarget || target == windowsTarget
}

// The files of the layer of system calls in assembly that not every program has, by
// the start of their names, which end in _sys_linux_ and the processor.

// threadFile is the file of the runtime that only a program with threads
// has in it: it calls a function that no other program has.
const threadFile = "thread"

// threadSignalFile is the file that a program with threads and with signals has
// in the place of threadFile: a thread that ends blocks the signals first, so
// that the system does not write the frame of a handler on the stack that the
// thread gave back.
const threadSignalFile = "thread_signals"

// signalFile is the file of the runtime that only a program with signals has
// in it (os/signal, step 41.6): the function that a handler returns to, which
// the system calls when the handler ends. It is a part of a program that
// reaches the function of C or of assembly that has the name sigreturnExtern.
const signalFile = "signal"

// signalSymbol is the function of the runtime that every program with signals has:
// it makes a handler the action of a signal (std/runtime/signal_rt_sys_linux.vare).
const signalSymbol = "runtime_osSigAction"

// buildNative writes the executable itself (SPEC §16.4): no C compiler, no
// assembler and no linker is started.
//
// It is for a program that does not use C; writeObject is for the others. It
// fails with the tags of native.Compile, with PackageReadFailed and with
// ExeWriteFailed. A mistake in an assembly file is a diagnostic.
func buildNative(opts Options, pkgs []*Package, prog *lower.Program, added libraryObjects, ask *stackAsk, res *Result) error {
	opts.Timings.start(StageGenerate)
	entry, exe := nativeEntry, obj.ExeOptions{}
	if targetOf(opts.Target, "").String() == macTarget {
		entry, exe = "vr_mac_start", obj.ExeOptions{Darwin: true, MinOS: macVersion(opts.MinOS)}
	}
	if targetOf(opts.Target, "").System == systemWindows {
		entry, exe = windowsEntry, obj.ExeOptions{Windows: true, Stack: windowsStack}
	}
	img, err := native.Compile(prog, native.Objects{Runtime: append(added.runtime, added.calls...), Program: assembly(pkgs)}, native.Options{ARM64: opts.arm64(), RISCV64: opts.riscv64(), Windows: exe.Windows, Darwin: exe.Darwin, Entry: entry, Exe: exe, CPU: opts.CPU, NeedCPU: true, Checked: opts.Checked, Rules: opts.Rules, Facts: ask.native(), Debug: debugOf(opts, pkgs, res.Set), Linking: func() { opts.Timings.start(StageLink) }})
	if err != nil || ask.nativeDone(res) {
		return err
	}
	opts.Timings.start(StageWrite)
	if opts.Keep != "" {
		if err := opts.keepImage(img, exe); err != nil {
			return err
		}
	}
	return writeExecutable(opts.out, img, exe)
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
	target := targetOf(opts.Target, "")
	if alone {
		signals := slices.ContainsFunc(prog.Funcs, func(f *lower.Func) bool { return f.Symbol == signalSymbol })
		if added.runtime, err = runtimeObjects(&loader, target, prog.Thread != nil, signals, res); err != nil {
			return added, err
		}
	}
	added.calls, err = askedObjects(&loader, target, prog, isNative, res)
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
// that no assembly file of its own defines; one of a library of Windows
// (//vare:import) is none of C. Such a program is linked by a C compiler with the C library, so the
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
			if fn, ok := scope.Lookup(name).(*types.Func); ok && fn.Extern() != "" && fn.Module() == "" && !assembled[fn.Extern()] {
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
func writeObject(dir string, unit *obj.Unit, prog *lower.Program, opts cgen.Options) ([]string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, errors.NewErr(obj.TagObjectWriteFailed, err).SetMetadata("dir", dir)
	}
	name := filepath.Join(dir, "program.o")
	system := "linux"
	if opts.Windows {
		system = systemWindows
	} else if opts.SymbolPrefix == "_" {
		system = "darwin"
	}
	if err := writeObjectFile(name, unit, system); err != nil {
		return nil, err
	}
	parts := map[string]string{"start.c": startC(prog, opts)}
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
		if err := writeText(TagCWriteFailed, path, []byte(text)); err != nil {
			return nil, err
		}
		srcs = append(srcs, path)
	}
	return srcs, nil
}

// startC is the C that starts a program of an object file: the function main, or
// for a library the function that the system calls when it loads it,
// and for a program with threads the function that threads.c calls on a new
// thread. Both make a zero context, as the C backend does (cgen).
func startC(prog *lower.Program, opts cgen.Options) string {
	context := fmt.Sprintf("    uint64_t ctx[%d] = {0};\n", (lower.Sizeof(lower.ContextType)+7)/8)
	var b strings.Builder
	b.WriteString("/* Written by the Varemara compiler. Do not edit. */\n#include <stdint.h>\n\n")
	fmt.Fprintf(&b, "void %s(void *ctx, int32_t argc, void *argv);\n\n", prog.Start.Symbol)
	switch {
	case opts.Shown != nil:
		b.WriteString(dllStart(prog, context))
	case opts.Library:
		b.WriteString(libraryStart(prog, context, opts.Windows))
	default:
		fmt.Fprintf(&b, "int main(int argc, char **argv) {\n%s    %s(ctx, argc, argv);\n    return 0;\n}\n", context, prog.Start.Symbol)
	}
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
	what, _, _ := strings.Cut(name, "_sys_linux_")
	switch what {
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
// in assembly: the ones for the layer of system calls on the processor. The file of
// the threads and the file of the signals are a part of a program that has them. For
// Windows it is the file with the entry alone.
func runtimeObjects(c *Config, target Target, threads, signals bool, res *Result) ([]*asm.Object, error) {
	library := c.Std
	if library == nil {
		library = std.FS
	}
	entries, err := fs.ReadDir(library, lower.RuntimePath)
	if err != nil {
		return nil, errors.NewErr(TagPackageReadFailed, err).SetMetadata("path", "std/"+lower.RuntimePath)
	}
	var names []string
	for _, name := range targetOf("linux/"+target.Processor, LayerSys).list(entries, false).assembly {
		// The file of the call by address is for every layer (askedObjects).
		if endings, _ := readEndings(strings.TrimSuffix(name, asmExt)); endings[endingLayer] != "" && hasRuntimeObject(name, threads, signals) {
			names = append(names, name)
		}
	}
	if target.System == systemWindows {
		names = []string{startFileWindows}
	}
	if target.String() == macTarget {
		names = []string{"start_libc_darwin_arm64.s"}
	}
	var objects []*asm.Object
	for _, name := range names {
		full := path.Join(lower.RuntimePath, name)
		content, err := fs.ReadFile(library, full)
		if err != nil {
			return nil, errors.NewErr(TagPackageReadFailed, err).SetMetadata("path", "std/"+full)
		}
		c.libraryFile(full, content)
		file := res.Set.Add(&source.File{Name: "std/" + full, Content: content})
		objects = append(objects, asm.AssembleFor(target.Processor, file, res.Diags))
	}
	return objects, nil
}

// writeObjectFile writes the object file name, in the format of the system.
func writeObjectFile(name string, unit *obj.Unit, system string) error {
	return WriteFile(obj.TagObjectWriteFailed, name, 0o644, func(w io.Writer) error {
		if system == "darwin" {
			return obj.WriteMachO(w, unit)
		}
		if system == systemWindows {
			return obj.WriteCOFF(w, unit)
		}
		return obj.WriteObject(w, unit)
	})
}

// writeExecutable writes the image to the output, which can be run once it has
// its name.
func writeExecutable(out *Output, img *obj.Image, opts obj.ExeOptions) error {
	return out.create(obj.TagExeWriteFailed, 0o755, func(w io.Writer) error {
		if opts.Windows {
			return obj.WritePE(w, img, opts)
		}
		return obj.WriteExecutable(w, img, opts)
	})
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
		if err := writeText(TagKeepWriteFailed, filepath.Join(dir, name), data); err != nil {
			return err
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
