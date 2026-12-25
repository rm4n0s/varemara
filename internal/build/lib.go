package build

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/cgen"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/types"
)

// Libraries with a header of C (SPEC §23.3). The compiler writes the package
// main without a function main, as C or as an object file, and the C compiler
// makes the library: the start, which gives the variables their values and runs
// the functions init, is a function of C with the attribute constructor, whose
// address the C compiler puts into the section .init_array. The system calls
// what stands there when it loads a shared library, and when it starts a program
// that a static one is a part of. The start code of MinGW does the same for a program,
// and a shared library of Windows has a function DllMain in its place (windows.go).

// The kinds of a library, as -lib names them.
const (
	LibStatic = "static" // an archive, .a
	LibShared = "shared" // a shared object, .so, or .dll with an import library
)

// LibraryKinds returns the values of -lib.
func LibraryKinds() []string { return []string{LibStatic, LibShared} }

// ProgramOutput returns the name of the file of a program called name, for the target.
func ProgramOutput(name, target string) string {
	switch t := targetOf(target, ""); {
	case t.isWasm():
		return name + ".wasm"
	case t.System == systemWindows:
		return name + ExeExt
	}
	return name
}

// LibraryOutput returns the name of the file of a library called name, for the target.
func LibraryOutput(kind, name, target string) string {
	t := targetOf(target, "")
	switch {
	case t.isWasm():
		return name + ".wasm"
	case kind == LibStatic:
		return "lib" + name + ".a"
	case t.System == systemWindows:
		return name + dllExt
	}
	return "lib" + name + ".so"
}

// headerOf returns the name of the header for the library at the path output:
// beside it, with its name without "lib" and without its ending.
func headerOf(output string) string {
	base := filepath.Base(output)
	if at := strings.IndexByte(base, '.'); at > 0 {
		base = base[:at] // libtally.so.1 is of tally too
	}
	if name := strings.TrimPrefix(base, "lib"); name != "" {
		base = name
	}
	return filepath.Join(filepath.Dir(output), base+".h")
}

// checkLibrary adds to diags what is wrong with the package main of a library,
// the last one of pkgs: it has no function main, since the program that loads it
// has one, and the packages of the program export a function.
func checkLibrary(pkgs []*Package, diags *source.Diagnostics) {
	p := pkgs[len(pkgs)-1]
	if len(p.Files) == 0 || p.Result == nil || p.Name != "main" {
		return // checkMain says it
	}
	if obj := p.Result.Pkg.Scope().Lookup("main"); obj != nil {
		diags.Add(obj.Pos(), "a library has no function main: the program that loads it has one (SPEC §23.3)")
	}
	if len(exportedFuncs(pkgs)) == 0 {
		diags.Add(p.Files[0].Name.Pos(), "a library has a function with //vare:export, for the program that loads it to call, and this one has none (SPEC §23.3)")
	}
}

// exportedFuncs returns the functions with //vare:export of the packages that are not
// the standard library's, in the order of the packages, of their files and of
// the source.
func exportedFuncs(pkgs []*Package) []*types.Func {
	var list []*types.Func
	for _, p := range pkgs {
		if p.Std || p.Result == nil {
			continue
		}
		scope := p.Result.Pkg.Scope()
		for _, file := range p.Files {
			for _, d := range file.Decls {
				d, ok := d.(*ast.FuncDecl)
				if !ok || d.Recv != nil {
					continue
				}
				if fn, ok := scope.Lookup(d.Name.Name).(*types.Func); ok && fn.Export() != "" {
					list = append(list, fn)
				}
			}
		}
	}
	return list
}

// prototypes returns what the header says of the functions.
func prototypes(funcs []*types.Func) []cgen.Prototype {
	var list []cgen.Prototype
	for _, fn := range funcs {
		sig := fn.Signature()
		p := cgen.Prototype{Name: fn.Export()}
		if sig.Results().Len() > 0 {
			p.Result = cType(sig.Results().At(0).Type(), "")
		}
		for i := range sig.Params().Len() {
			param := sig.Params().At(i)
			p.Params = append(p.Params, cgen.Param{Type: cType(param.Type(), ""), Name: param.Name()})
		}
		list = append(list, p)
	}
	return list
}

// exportsFile is the script for the linker with the names that a shared library
// shows: those of its header, and nothing of the runtime or of the C library.
const exportsFile = "exports.map"

// linkLibrary makes the library of the C files, the objects and the flags for
// the linker in srcs, with the flags for the C compiler, and writes its header,
// which it returns and which gets its name after the library. It fails with
// CCFailed, ArchiveFailed, CWriteFailed and HeaderWriteFailed.
func linkLibrary(opts Options, cc Compiler, target Target, work string, flags, srcs []string, pkgs []*Package) (*Output, error) {
	header := NewOutput(headerOf(opts.Output))
	if info, err := os.Lstat(header.Name); err == nil && info.IsDir() {
		return header, errors.New(TagHeaderWriteFailed, "the header of the library has the name of a directory", "file", header.Name)
	}
	funcs := exportedFuncs(pkgs)
	link := slices.DeleteFunc(slices.Clone(srcs), func(s string) bool { return !strings.HasPrefix(s, "-") })
	if opts.Lib == LibShared && target.System == systemWindows {
		link = nil // the library names its own libraries
		var shown []string
		if opts.Backend == BackendNative {
			for _, fn := range funcs {
				shown = append(shown, fn.Export())
			}
		}
		if err := linkDLL(opts, cc, work, flags, srcs, shown); err != nil {
			return header, err
		}
	} else if opts.Lib == LibShared {
		text := "{\n  global:\n"
		for _, fn := range funcs {
			text += "    " + fn.Export() + ";\n"
		}
		script := filepath.Join(work, exportsFile)
		if err := writeText(TagCWriteFailed, script, []byte(text+"  local: *;\n};\n")); err != nil {
			return header, err
		}
		link = nil // the library names its own libraries
		if err := RunCC(opts.context(), work, cc, append(slices.Clone(flags), "-shared", "-Wl,--version-script="+script), srcs, opts.out.Temp, work); err != nil {
			return header, err
		}
	} else if err := archive(opts, cc, target, work, flags, srcs); err != nil {
		return header, err
	}
	opts.made.keep(header.Name)
	text := cgen.Header(pkgs[len(pkgs)-1].Source, prototypes(funcs), link)
	return header, header.create(TagHeaderWriteFailed, 0o644, func(w io.Writer) error {
		_, err := io.WriteString(w, text)
		return err
	})
}

// archive makes the static library: every file becomes an object, the objects
// are joined into one, and the archive has that one alone. A linker takes the
// objects of an archive that define a name that it looks for: with several, the
// one with the start stays behind when nothing else in it is asked for.
func archive(opts Options, cc Compiler, target Target, work string, flags, srcs []string) error {
	var objects []string
	for _, src := range srcs {
		switch {
		case strings.HasPrefix(src, "-"):
			// A flag for the linker: the header names it.
		case filepath.Ext(src) == ".c":
			object := filepath.Join(work, "lib_"+strings.TrimSuffix(filepath.Base(src), ".c")+".o")
			if err := RunCC(opts.context(), work, cc, append(without(flags, bindNow), "-c"), []string{src}, object, work); err != nil {
				return err
			}
			objects = append(objects, object)
		default:
			objects = append(objects, src)
		}
	}
	whole := libraryObject(opts, work)
	if err := RunCC(opts.context(), work, cc, []string{"-nostdlib", "-no-pie", "-r"}, objects, whole, work); err != nil {
		return err
	}
	ar := arFor(target, exec.LookPath)
	// One that is not there is told by the call below.
	if path, err := exec.LookPath(ar); err == nil {
		if err := opts.made.tool(path, "--version"); err != nil {
			return err
		}
	}
	ctx := opts.context()
	out, err := toolSaid(ctx, tool(ctx, ar, "rcsD", opts.out.Temp, whole))
	if stopped := goOn(ctx); stopped != nil {
		return stopped
	}
	if err != nil {
		return errors.NewErr(TagArchiveFailed, err).SetMetadata("ar", ar, "output", out)
	}
	return nil
}

// libraryObject is the one object of a static library, before the archive has it.
func libraryObject(opts Options, work string) string {
	return filepath.Join(work, strings.TrimSuffix(filepath.Base(opts.Output), filepath.Ext(opts.Output))+".o")
}

// arFor returns the program that writes archives for the target: ar for this
// machine, and for another one the ar of its cross tools or LLVM's, which knows
// every processor. look finds a program, as exec.LookPath does.
func arFor(target Target, look func(string) (string, error)) string {
	names := []string{"ar", "llvm-ar"}
	if target.String() != hostTarget() {
		names = []string{crossBuilds[target.String()].triple + "-ar", "llvm-ar", "ar"}
	}
	if target.System == systemWindows {
		names[0] = mingwTriple + "-ar"
	}
	for _, name := range names {
		if path, err := look(name); err == nil {
			return path
		}
	}
	return names[0]
}

// libraryStart is the C that starts a library: a function that the system calls
// when it loads it. The runtime gets no arguments and the environment, which
// stands behind them in a program: -1 for their number says that nothing stands
// in front of it (std/runtime/start_hosted.vare). On Windows the runtime asks the
// system for the environment.
func libraryStart(prog *lower.Program, context string, windows bool) string {
	declared, environment := "extern char **environ;\n\n", "(void *)environ"
	if windows {
		declared, environment = "", "0"
	}
	return declared + "__attribute__((constructor)) static void vr_library_start(void) {\n" + context +
		"    " + prog.Start.Symbol + "(ctx, -1, " + environment + ");\n}\n"
}

const (
	// TagArchiveFailed is the tag of the error of Build when a static library
	// cannot be written.
	TagArchiveFailed = "ArchiveFailed"
	// TagHeaderWriteFailed is the tag of the error of Build when the header of a
	// library cannot be written.
	TagHeaderWriteFailed = "HeaderWriteFailed"
)
