package build

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/asm"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/native"
	"github.com/rm4n0s/varemara/internal/obj"
	"github.com/rm4n0s/varemara/internal/source"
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

// buildNative writes the executable itself (SPEC §16.4): no C compiler, no
// assembler and no linker is started.
//
// A program that uses C cannot be built so yet: NativeNotYet. Besides, it
// fails with the tags of native.Compile, with PackageReadFailed and with
// ExeWriteFailed. A mistake in an assembly file is a diagnostic.
func buildNative(opts Options, pkgs []*Package, prog *lower.Program, res *Result) error {
	if c, err := usesC(pkgs, res.Set); err != nil || c != "" {
		if err != nil {
			return err
		}
		return errors.New(native.TagNativeNotYet, "the native backend cannot build a program that uses C yet (step 16.2)", "uses", c)
	}
	opts.Timings.start(StageGenerate)
	objects, err := runtimeObjects(opts.Loader.Std, prog.Thread != nil, res)
	if err != nil || res.Diags.Len() > 0 {
		return err
	}
	img, err := native.Compile(prog, objects, nativeEntry, func() { opts.Timings.start(StageLink) })
	if err != nil {
		return err
	}
	opts.Timings.start(StageWrite)
	if opts.Keep != "" {
		if err := keepImage(opts.Keep, img); err != nil {
			return err
		}
	}
	return writeExecutable(opts.Output, img)
}

// usesC returns what makes the program one that uses C (SPEC §14.2), for a
// message, or "".
func usesC(pkgs []*Package, set *source.Set) (string, error) {
	files, err := cFiles(pkgs)
	if err != nil {
		return "", err
	}
	if len(files) > 0 {
		return filepath.Base(files[0]), nil
	}
	flags, err := linkFlags(pkgs, set)
	if err != nil {
		return "", err
	}
	if len(flags) > 0 {
		return flags[0], nil
	}
	for _, p := range pkgs {
		if includes := p.Result.Pkg.Includes(); len(includes) > 0 {
			return includes[0].Args, nil
		}
	}
	return "", nil
}

// runtimeObjects assembles the files of the package runtime that are written
// in assembly: the ones for the layer of Linux on this processor.
func runtimeObjects(library fs.FS, threads bool, res *Result) ([]*asm.Object, error) {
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
		if !strings.HasSuffix(name, "_"+LayerLinux+"_amd64.s") || name == threadFile && !threads {
			continue
		}
		full := path.Join(lower.RuntimePath, name)
		content, err := fs.ReadFile(library, full)
		if err != nil {
			return nil, errors.NewErr(TagPackageReadFailed, err).SetMetadata("path", "std/"+full)
		}
		file := res.Set.Add(&source.File{Name: "std/" + full, Content: content})
		objects = append(objects, asm.Assemble(file, res.Diags))
	}
	return objects, nil
}

// writeExecutable writes the image to the file name, which can be run.
func writeExecutable(name string, img *obj.Image) error {
	return writeProgram(name, func(w io.Writer) error { return obj.WriteExecutable(w, img, obj.ExeOptions{}) })
}

// writeProgram writes a file that can be run. An executable that runs cannot
// be written over, so an old one is removed first.
func writeProgram(name string, write func(w io.Writer) error) error {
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
func keepImage(dir string, img *obj.Image) error {
	layout := obj.LayoutOf(img, obj.ExeOptions{})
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
	}
	return nil
}

// TagKeepWriteFailed is the tag of the error of what -keep asks for and that
// cannot be written.
const TagKeepWriteFailed = "KeepWriteFailed"
