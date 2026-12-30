package build

import (
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/types"
)

// The C that the packages of a program bring (SPEC §14.2): files of C in
// the directory of a package, which are compiled with the program, and
// libraries of the system, which "//vare:link" names.

// cFiles returns the files of C of the packages of the program, in the
// order of the packages. A package that is one source file has none, and
// neither has one of the standard library. Each file is listed once: in a
// test program the package main stands in the directory of the package
// under test.
func cFiles(pkgs []*Package) ([]string, error) {
	var files []string
	seen := map[string]bool{}
	for _, p := range pkgs {
		dir, ok := sourceDir(p)
		if !ok || seen[dir] {
			continue
		}
		seen[dir] = true
		entries, err := os.ReadDir(dir)
		if err != nil {
			return nil, errors.NewErr(TagPackageReadFailed, err).SetMetadata("path", dir)
		}
		for _, e := range entries {
			if !e.IsDir() && !isHidden(e.Name()) && strings.HasSuffix(e.Name(), ".c") {
				files = append(files, filepath.Join(dir, e.Name()))
			}
		}
	}
	return files, nil
}

// sourceDir returns the directory of the package p on the disk, and false
// for a package of the library, and for one that is a single file.
func sourceDir(p *Package) (string, bool) {
	if p.Std || len(p.Files) == 0 {
		return "", false
	}
	info, err := os.Stat(p.Dir)
	return p.Dir, err == nil && info.IsDir()
}

// cFileFlags returns the flags that a file of C of a package is compiled with:
// -g when the build is asked for debug information, but not with a sanitizer,
// whose -g1 stays (ccFlags). With frames, the program profiles itself (SPEC
// §25.6), they keep the frame pointer as the rest of the program does, so that
// a sample in their code finds the Varemara function that called them.
func cFileFlags(cc Compiler, mode string, debug, frames bool) []string {
	flags := append([]string{"-std=c11", "-O2", "-pthread"}, sanitizers(cc, mode)...)
	if len(sanitizers(cc, mode)) == 0 {
		flags = append(flags, cDebug(debug)...)
	}
	if frames {
		flags = append(flags, framePointerFlag)
	}
	return flags
}

// compileC compiles each file of C into an object file in work,
// and returns the objects. The files are not the compiler's output: a warning
// in them is no error. A header is found next to the file that includes it.
// The debug information and __FILE__ name a file by its place in the module, as
// those of Varemara are named (debugNames). It fails with the tag CCFailed when a
// file is wrong.
func (o *Options) compileC(cc Compiler, mode string, frames bool, work string, files []string, pkgs []*Package) ([]string, error) {
	flags := cFileFlags(cc, mode, o.Debug, frames)
	places, own := map[string]string{}, ownModule(pkgs)
	for _, p := range pkgs {
		if dir, ok := sourceDir(p); ok {
			places[filepath.Clean(dir)] = writtenDir(p, own)
		}
	}
	var objects []string
	for i, file := range files {
		object := filepath.Join(work, strconv.Itoa(i)+"_"+strings.TrimSuffix(filepath.Base(file), ".c")+".o")
		dir := filepath.Dir(file)
		abs, err := filepath.Abs(dir)
		if err != nil {
			return nil, errors.NewErr(TagWorkDirFailed, err).SetMetadata("file", file)
		}
		of := append(slices.Clone(flags), prefixMap(abs, places[dir]), "-c")
		if o.made != nil {
			of = append(of, listHeaders(object)...)
		}
		if err := RunCC(o.context(), abs, cc, of, []string{file}, object, work); err != nil {
			return nil, err
		}
		if err := o.made.headers(object, abs, work); err != nil {
			return nil, err
		}
		objects = append(objects, object)
	}
	return objects, nil
}

// writtenDir returns the name that a C compiler writes for the directory of the
// package p, with own the module of the program: "." for the root of it, "./cmd"
// for a directory below.
func writtenDir(p *Package, own string) string {
	return strings.TrimSuffix("./"+placeOf(p, own), "/")
}

// linkFlags returns the flags of every //vare:link directive, in the order
// of the packages from the last to the first: a library stands behind what
// uses it. Only -l, -L and -pthread are let through, and "-framework <name>"
// when frameworks is set: any other flag could make another program of the
// rest. A directory of -L that is not absolute is one of the package.
//
// It fails with the tag LinkFlagRefused for another flag.
func linkFlags(pkgs []*Package, set *source.Set, frameworks bool) ([]string, error) {
	var flags [][]string // each with its argument, when that is a word of its own
	seen := map[string]bool{}
	for i := len(pkgs) - 1; i >= 0; i-- {
		p := pkgs[i]
		if p.Result == nil {
			continue
		}
		for _, d := range p.Result.Pkg.LinkDirectives() {
			words := strings.Fields(d.Args)
			for len(words) > 0 {
				flag := words[:1]
				if flag[0] == frameworkFlag && len(words) > 1 {
					flag = words[:2]
				}
				words = words[len(flag):]
				if why := refusedLinkFlag(flag, frameworks); why != "" {
					pos := set.Position(d.Pos)
					return nil, errors.New(TagLinkFlagRefused, why, "flag", strings.Join(flag, " "), "file", pos.File, "line", pos.Line)
				}
				dir, isDir := strings.CutPrefix(flag[0], "-L")
				if base, ok := sourceDir(p); isDir && ok && !filepath.IsAbs(dir) {
					flag = []string{"-L" + filepath.Join(base, dir)}
				}
				if key := strings.Join(flag, " "); !seen[key] {
					seen[key] = true
					flags = append(flags, flag)
				}
			}
		}
	}
	// The directories before the libraries that are looked for in them.
	sort.SliceStable(flags, func(i, j int) bool {
		return strings.HasPrefix(flags[i][0], "-L") && !strings.HasPrefix(flags[j][0], "-L")
	})
	return slices.Concat(flags...), nil
}

// frameworkFlag is the flag for a framework of macOS and iOS, whose name is the
// next word.
const frameworkFlag = "-framework"

// refusedLinkFlag says why a flag of a //vare:link directive, with its argument,
// is not let through to the linker, or returns "".
func refusedLinkFlag(flag []string, frameworks bool) string {
	name := flag[0]
	switch {
	case name == frameworkFlag && !frameworks:
		return "//vare:link takes -framework <name> for macOS and iOS only"
	case name == frameworkFlag && (len(flag) < 2 || !isFrameworkName(flag[1])):
		return "-framework of //vare:link needs the name of a framework, of letters, digits and _"
	case name == frameworkFlag, name == "-pthread",
		len(name) > 2 && (strings.HasPrefix(name, "-l") || strings.HasPrefix(name, "-L")):
		return ""
	case frameworks:
		return "//vare:link takes -l<library>, -L<directory>, -pthread and -framework <name> only"
	}
	return "//vare:link takes -l<library>, -L<directory> and -pthread only"
}

// isFrameworkName reports whether the linker reads the word as the name of a
// framework and nothing else: behind a comma it takes options (",weak").
func isFrameworkName(name string) bool {
	return name != "" && !strings.ContainsFunc(name, func(r rune) bool {
		return (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (r < '0' || r > '9') && r != '_'
	})
}

// hasFrameworks reports whether the system that a program for the target runs
// on has frameworks, which macOS and iOS do.
func hasFrameworks(target Target) bool { return slices.Contains(target.systems(), "darwin") }

// TagLinkFlagRefused is the tag of the error of a //vare:link directive with
// a flag that is not let through to the linker.
const TagLinkFlagRefused = "LinkFlagRefused"

// checkVariadics reports the functions of C that two packages of the program
// declare with another place of the "..." (SPEC §14.1): it begins at one, and a
// system that passes what is behind it elsewhere calls one of the two wrongly.
// The checker does the same inside of a package. What the standard library
// declares is taken as right, also when it says that there is no "...", then
// what a package with a header says, then the first package that says something.
// A package with a header is not reported: its calls go through the glue file,
// and buildGlue compares it with the header. Nor is a function of an assembly
// file of the package, which is another one of that name.
func checkVariadics(pkgs []*Package, res *Result) {
	type place struct {
		fn   *types.Func
		p    *Package
		rank int
	}
	var all []place
	right := map[string]place{} // by the name in C
	for _, p := range pkgs {
		if p.Result == nil || p.Result.Pkg == nil {
			continue
		}
		rank := 1
		if p.Std {
			rank = 3
		} else if len(p.Result.Pkg.Includes()) > 0 {
			rank = 2
		}
		scope, assembled := p.Result.Pkg.Scope(), p.Assembled()
		for _, name := range scope.Names() {
			fn, ok := scope.Lookup(name).(*types.Func)
			if !ok || fn.Extern() == "" || assembled[fn.Extern()] {
				continue
			}
			here := place{fn, p, rank}
			all = append(all, here)
			if (fn.Variadic() > 0 || p.Std) && rank > right[fn.Extern()].rank {
				right[fn.Extern()] = here
			}
		}
	}
	for _, f := range all {
		first := right[f.fn.Extern()]
		if first.fn == nil || first.p == f.p || f.rank > 1 {
			continue
		}
		name, n, want := f.fn.Name(), f.fn.Variadic(), first.fn.Variadic()
		who := first.fn.Name() + " of the package " + first.p.Path
		switch {
		case n == want:
		case n == 0:
			res.Diags.Add(f.fn.Pos(), "the function %s needs //vare:variadic %d: %s says so of the C function %s", name, want, who, f.fn.Extern())
		case want == 0:
			res.Diags.Add(f.fn.Pos(), "the function %s has //vare:variadic %d, and the C function %s has no ...: %s is declared without one", name, n, f.fn.Extern(), who)
		default:
			res.Diags.Add(f.fn.Pos(), "the C function %s has its ... behind %d of the parameters of %s, and behind %d of those of %s: it begins at one place", f.fn.Extern(), want, who, n, name)
		}
	}
}
