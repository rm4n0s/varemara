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
			if !e.IsDir() && strings.HasSuffix(e.Name(), ".c") {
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

// compileC compiles each file of C into an object file in work, and
// returns the objects. The files are not the compiler's output: a warning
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
// uses it. Only -l, -L and -pthread are let through: any other flag could
// make another program of the rest. A directory of -L that is not absolute
// is one of the package.
//
// It fails with the tag LinkFlagRefused for another flag.
func linkFlags(pkgs []*Package, set *source.Set) ([]string, error) {
	var flags []string
	seen := map[string]bool{}
	for i := len(pkgs) - 1; i >= 0; i-- {
		p := pkgs[i]
		if p.Result == nil {
			continue
		}
		for _, d := range p.Result.Pkg.LinkDirectives() {
			for _, flag := range strings.Fields(d.Args) {
				dir, isDir := strings.CutPrefix(flag, "-L")
				isLib := strings.HasPrefix(flag, "-l") && len(flag) > 2
				if flag != "-pthread" && !isLib && (!isDir || dir == "") {
					pos := set.Position(d.Pos)
					return nil, errors.New(TagLinkFlagRefused, "//vare:link takes -l<library>, -L<directory> and -pthread only", "flag", flag, "file", pos.File, "line", pos.Line)
				}
				if base, ok := sourceDir(p); isDir && ok && !filepath.IsAbs(dir) {
					flag = "-L" + filepath.Join(base, dir)
				}
				if !seen[flag] {
					seen[flag] = true
					flags = append(flags, flag)
				}
			}
		}
	}
	// The directories before the libraries that are looked for in them.
	sort.SliceStable(flags, func(i, j int) bool {
		return strings.HasPrefix(flags[i], "-L") && !strings.HasPrefix(flags[j], "-L")
	})
	return flags, nil
}

// TagLinkFlagRefused is the tag of the error of a //vare:link directive with
// a flag that is not let through to the linker.
const TagLinkFlagRefused = "LinkFlagRefused"
