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
	LibShared = "shared" // a shared object, .so, .dylib, or .dll with an import library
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
	case isMac(t):
		return "lib" + name + ".dylib"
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

// exportsFile is the file for the linker with the names that a library shows
// outside: those of its header, and nothing of the runtime or of the C library.
const exportsFile = "exports.map"

// linkLibrary makes the library of the C files, the objects and the flags for
// the linker in srcs, with the flags for the C compiler, and writes its header,
// which it returns and which gets its name after the library. It fails with
// CCFailed, ArchiveFailed, CWriteFailed and HeaderWriteFailed, and for macOS, where
// it returns the debug information of a shared library too, with the tags of linkMac.
func linkLibrary(opts Options, cc Compiler, target Target, work string, flags, srcs []string, pkgs []*Package) (*Output, macSymbols, error) {
	var symbols macSymbols
	header := NewOutput(headerOf(opts.Output))
	if info, err := os.Lstat(header.Name); err == nil && info.IsDir() {
		return header, symbols, errors.New(TagHeaderWriteFailed, "the header of the library has the name of a directory", "file", header.Name)
	}
	funcs := exportedFuncs(pkgs)
	link := slices.DeleteFunc(slices.Clone(srcs), func(s string) bool { return !strings.HasPrefix(s, "-") })
	exports, err := writeExports(work, target, funcs)
	if err != nil {
		return header, symbols, err
	}
	if opts.Lib == LibShared && target.System == systemWindows {
		link = nil // the library names its own libraries
		var shown []string
		if opts.Backend == BackendNative {
			for _, fn := range funcs {
				shown = append(shown, fn.Export())
			}
		}
		if err := linkDLL(opts, cc, work, flags, srcs, shown); err != nil {
			return header, symbols, err
		}
	} else if opts.Lib == LibShared {
		link = nil // the library names its own libraries
		shared := sharedFlags(target, exports, opts.Output)
		if isMac(target) {
			symbols, err = opts.linkMac(cc, work, flags, shared, srcs)
		} else {
			err = RunCC(opts.context(), work, cc, append(slices.Clone(flags), shared...), srcs, opts.out.Temp, work)
		}
		if err != nil {
			return header, symbols, err
		}
	} else if err := archive(opts, cc, target, work, exports, flags, srcs); err != nil {
		return header, symbols, err
	}
	opts.made.keep(header.Name)
	text := cgen.Header(pkgs[len(pkgs)-1].Source, prototypes(funcs), link)
	return header, symbols, header.create(TagHeaderWriteFailed, 0o644, func(w io.Writer) error {
		_, err := io.WriteString(w, text)
		return err
	})
}

// archive makes the static library: every file becomes an object, the objects
// are joined into one, and the archive has that one alone. A linker takes the
// objects of an archive that define a name that it looks for: with several, the
// one with the start stays behind when nothing else in it is asked for.
func archive(opts Options, cc Compiler, target Target, work, exports string, flags, srcs []string) error {
	var objects []string
	for _, src := range srcs {
		switch {
		case strings.HasPrefix(src, "-"):
			// A flag for the linker: the header names it.
		case filepath.Ext(src) == ".c":
			object := filepath.Join(work, "lib_"+strings.TrimSuffix(filepath.Base(src), ".c")+".o")
			if err := RunCC(opts.context(), work, cc, append(without(without(flags, bindNow), bindNowMac), "-c"), []string{src}, object, work); err != nil {
				return err
			}
			objects = append(objects, object)
		default:
			objects = append(objects, src)
		}
	}
	whole := libraryObject(opts, work)
	join, err := joinFlags(target, work, exports)
	if err != nil {
		return err
	}
	if err := RunCC(opts.context(), work, cc, join, objects, whole, work); err != nil {
		return err
	}
	ar := arFor(target, exec.LookPath)
	if target.ios() {
		ar = filepath.Join(filepath.Dir(cc.Path), "libtool")
	}
	if own := filepath.Join(filepath.Dir(cc.Path), "llvm-ar"); target.System == systemAndroid {
		if _, err := exec.LookPath(own); err == nil {
			ar = own // the one of the NDK
		}
	}
	// One that is not there is told by the call below.
	if path, err := exec.LookPath(ar); err == nil {
		if err := opts.made.tool(path, "--version"); err != nil {
			return err
		}
	}
	ctx := opts.context()
	command := tool(ctx, ar, "rcsD", opts.out.Temp, whole)
	if target.ios() {
		command = tool(ctx, ar, "-static", "-D", "-o", opts.out.Temp, whole)
	} else if isMac(target) {
		// The ar of Apple does not know D, and asks the environment for the same bytes
		// each time (SPEC §22.12).
		command = tool(ctx, ar, "rcs", opts.out.Temp, whole)
		command.Env = append(os.Environ(), "ZERO_AR_DATE=1")
	}
	out, err := toolSaid(ctx, command)
	if stopped := goOn(ctx); stopped != nil {
		return stopped
	}
	if err != nil {
		return errors.NewErr(TagArchiveFailed, err).SetMetadata("ar", ar, "output", out)
	}
	return nil
}

// writeExports writes the file exportsFile into work, as the linker of the target
// reads it, and returns its path: a script of GNU's, or for macOS a name in each
// line with the _ that every function of C has there.
func writeExports(work string, target Target, funcs []*types.Func) (string, error) {
	name := filepath.Join(work, exportsFile)
	return name, writeText(TagCWriteFailed, name, []byte(exportNames(target, funcs)))
}

func exportNames(target Target, funcs []*types.Func) string {
	start, before, after, end := "{\n  global:\n", "    ", ";\n", "  local: *;\n};\n"
	if hasFrameworks(target) {
		start, before, after, end = "", "_", "\n", ""
	}
	text := start
	for _, fn := range funcs {
		text += before + fn.Export() + after
	}
	return text + end
}

// sharedFlags returns the flags with which the C compiler links the shared library
// output for the target, which shows the names in the file exports. A program for
// macOS looks for a library under the name that the library gives itself: that is
// @rpath and the name of the file, so that the program says with -rpath where its
// libraries are, and not the path at which this one was built.
func sharedFlags(target Target, exports, output string) []string {
	if isMac(target) {
		return append([]string{"-dynamiclib"}, forLinker("-exported_symbols_list", exports, "-install_name", "@rpath/"+filepath.Base(output))...)
	}
	words := []string{"--version-script=" + exports}
	if target.System == systemAndroid {
		// Android loads the library by its soname, including on 16 KB pages.
		words = append(words, "-soname", filepath.Base(output), "-z", "max-page-size=16384", "--as-needed")
	}
	return append([]string{"-shared"}, forLinker(words...)...)
}

// joinFlags returns the flags with which the C compiler joins the object files of a
// static library for the target into one. For macOS the names that the file exports
// does not have are hidden: two libraries that both have the runtime could not be
// linked into one program. It fails with WorkDirFailed.
func joinFlags(target Target, work, exports string) ([]string, error) {
	if !hasFrameworks(target) {
		return []string{"-nostdlib", "-no-pie", "-r"}, nil
	}
	real, err := realDir(work)
	if err != nil {
		return nil, err
	}
	return slices.Concat([]string{"-nostdlib", "-r"}, forLinker("-exported_symbols_list", exports), sameObjectFlags(real)), nil
}

// forLinker returns the flags with which the C compiler gives the words to the linker,
// each as it is: -Wl takes a word apart at its commas, which the name of a file and the
// directory of temporary files may have.
func forLinker(words ...string) []string {
	var flags []string
	for _, word := range words {
		flags = append(flags, "-Xlinker", word)
	}
	return flags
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
