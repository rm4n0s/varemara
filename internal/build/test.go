package build

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/parser"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/types"
	"github.com/rm4n0s/varemara/std"
)

// The program of "varemara test" (SPEC §15): the package of a directory
// with its test files, and a package main that the compiler writes,
// which hands the tests of the package to testing.Main.

// TestingPath is the import path of the package testing.
const TestingPath = "testing"

// RegexpPath is the import path of the package regexp, which finds the
// benchmarks of -bench by their names.
const RegexpPath = "regexp"

// FmtPath is the import path of the package fmt, which writes the
// lines of the tests when the library has it.
const FmtPath = "fmt"

// TestMainFile is the name of the file that the compiler writes for the
// package main of a test program. No file of a package has the name: it
// starts with "_".
const TestMainFile = "_testmain.vare"

// LoadTest parses and checks the program that tests the package in the
// directory dir: the package with its files that end in _test.vare,
// everything it imports, the packages runtime and testing, and a
// package main, the last one returned, whose function main calls
// testing.Main with the tests of the package in the order of the source:
// by the name of the file, then by the place in it.
//
// A test is a function "func TestXxx(t *testing.T)" of a test file, where
// Xxx does not start with a small letter. A function with such a name
// and another signature is a diagnostic. The package may be a program
// itself: its function main is then a function like any other.
//
// A benchmark is a function "func BenchmarkXxx(b *testing.B)" in the same
// way. With c.Bench the program has them too, and the package regexp.
//
// A directory of the tree that the standard library is written in (the
// module std) is a package of the library: the program is then built
// with the library of that tree.
//
// LoadTest fails with the tags of Load, with NotADirectory when dir is a
// file, and with TestingNotFound when the library has no package
// testing.
func (c *Config) LoadTest(dir string, set *source.Set, diags *source.Diagnostics) ([]*Package, error) {
	if info, err := os.Stat(dir); err == nil && !info.IsDir() {
		return nil, errors.New(TagNotADirectory, "the tests of a package are those of its directory: name the directory", "path", dir)
	}
	c.timings.start(StageParse)
	mod, err := c.findModule(dir, set, diags)
	if err != nil {
		return nil, err
	}
	ld := &loader{
		set:      set,
		diags:    diags,
		mod:      mod,
		std:      c.Std,
		layer:    c.Layer,
		inputs:   c.inputs,
		timings:  c.timings,
		pkgs:     map[string]*Package{},
		relative: !filepath.IsAbs(dir),
	}
	if ld.std == nil {
		ld.std = std.FS
	}
	if ld.layer == "" {
		ld.layer = LayerLibc
	}

	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, errors.NewErr(TagModuleNotFound, err).SetMetadata("dir", dir)
	}
	importPath := mod.Path
	rel, err := filepath.Rel(mod.Dir, abs)
	if err == nil && rel != "." {
		importPath = mod.Path + "/" + filepath.ToSlash(rel)
	}
	shown := importPath
	library := false
	if isStdModule(mod) && err == nil && rel != "." {
		// A package of the standard library, in the tree that the
		// library is written in: it has the import path that every
		// program knows it by, and the program is built with the
		// library of that tree, not with the one inside the compiler.
		importPath = filepath.ToSlash(rel)
		shown = "std/" + importPath
		library = true
		ld.std = os.DirFS(mod.Dir)
		ld.stdDir = mod.Dir
	}
	before := diags.Len()
	needed := testLibrary
	if c.Bench {
		needed = append(slices.Clone(needed), RegexpPath)
	}
	defer ld.prefetch(dir, true, needed...)()
	files, assembly, err := ld.parse(dir, true)
	if err != nil {
		return nil, err
	}
	ld.syntaxErrors = diags.Len() > before
	tested := &Package{Path: importPath, Dir: dir, Source: shown, Std: library, Tested: true, Files: files, Assembly: assembly, Imports: map[string]*Package{}, loading: true}
	tested.Name = packageName(files)
	ld.pkgs[importPath] = tested
	if importPath == "main" && len(files) > 0 {
		diags.Add(files[0].Pos(), "a package with the import path main cannot be tested: give its module a %s with another path", ModFile)
	}

	// The package main of the test program. What it imports is loaded
	// in its name: the runtime first, as for any program.
	root := &Package{Path: "main", Name: "main", Dir: dir, Source: shown, Imports: map[string]*Package{}}
	if _, err := fs.Stat(ld.std, lower.RuntimePath); err != nil {
		return nil, errors.NewErr(TagRuntimeNotFound, err).SetMetadata("package", lower.RuntimePath)
	}
	runtime, err := ld.load(lower.RuntimePath, source.NoPos, root)
	if err != nil {
		return nil, err
	}
	ld.stack = []string{importPath}
	if err := ld.imports(tested); err != nil {
		return nil, err
	}
	tested.loading = false
	ld.order = append(ld.order, tested)
	testing, err := ld.load(TestingPath, source.NoPos, root)
	if err != nil {
		return nil, err
	}
	if testing == nil {
		// The diagnostic of ld.load has no place to show.
		return nil, errors.New(TagTestingNotFound, "the standard library has no package testing", "package", TestingPath)
	}
	// The lines of the tests are written by fmt, which the package
	// main hands to testing (testing.SetFormat): testing does not
	// import it, so that a package that fmt imports can be tested
	// with files of its own. A library without fmt keeps the small
	// formatter of testing.
	var fmtPkg *Package
	if _, err := fs.Stat(ld.std, FmtPath); err == nil {
		if fmtPkg, err = ld.load(FmtPath, source.NoPos, root); err != nil {
			return nil, err
		}
	}
	var regexpPkg *Package
	if c.Bench {
		if regexpPkg, err = ld.load(RegexpPath, source.NoPos, root); err != nil {
			return nil, err
		}
	}
	if ld.syntaxErrors {
		return append(ld.order, root), nil
	}
	for _, p := range ld.order {
		ld.check(p, runtime)
	}

	// The tests are known when the package is checked: the package
	// main is written, parsed and checked after it.
	tests := testFuncs(tested, testing, testKind, set, diags)
	benchmarks := testFuncs(tested, testing, benchmarkKind, set, diags)
	if fmtPkg == nil || regexpPkg == nil {
		benchmarks = nil
	}
	withFmt := fmtPkg != nil && len(tests)+len(benchmarks) > 0
	main := set.Add(&source.File{Name: filepath.Join(dir, TestMainFile), Content: testMain(importPath, tests, benchmarks, withFmt)})
	root.Files = []*ast.File{parser.ParseFile(main, diags)}
	root.Imports[TestingPath] = testing
	if len(tests)+len(benchmarks) > 0 {
		root.Imports[importPath] = tested
	}
	if len(benchmarks) > 0 {
		root.Imports[RegexpPath] = regexpPkg
	}
	if withFmt {
		root.Imports[FmtPath] = fmtPkg
	}
	ld.check(root, runtime)
	ld.order = append(ld.order, root)
	if diags.Len() == before {
		ld.checkRoutes()
	}
	return ld.floats(runtime, before)
}

// StdModule is the path of the module that the standard library is
// written in: the line of the vare.mod of its tree (std/vare.mod).
const StdModule = "std"

// isStdModule reports whether mod is the tree of the standard library:
// the module std, with the package runtime in it.
func isStdModule(mod *Module) bool {
	if mod.Path != StdModule {
		return false
	}
	info, err := os.Stat(filepath.Join(mod.Dir, lower.RuntimePath))
	return err == nil && info.IsDir()
}

// TestTags returns the tags of the cant lists and of the grows lists of
// the package under test in the program pkgs that LoadTest made, in the
// order of the source: of its functions, its methods and its function
// literals, in the files that are no test files (SPEC §15). The tag of a method of an
// interface is not one of them: it stands for the tags of the methods
// behind the interface.
func TestTags(pkgs []*Package, set *source.Set) []*types.TagName {
	var tested *Package
	for _, p := range pkgs {
		if p.Tested {
			tested = p
		}
	}
	if tested == nil || tested.Result == nil || tested.Result.Info == nil {
		return nil
	}
	var tags []*types.TagName
	for _, file := range tested.Files {
		if strings.HasSuffix(set.Position(file.FileStart).File, TestSuffix) {
			continue
		}
		ast.Inspect(file, func(n ast.Node) bool {
			ft, ok := n.(*ast.FuncType)
			if !ok {
				return true
			}
			var ids []*ast.Ident
			if ft.Cant != nil {
				ids = append(ids, ft.Cant.Tags...)
			}
			if ft.Grows != nil {
				ids = append(ids, ft.Grows.Tags...)
			}
			for _, id := range ids {
				t, _ := tested.Result.Info.Defs[id].(*types.TagName)
				if t == nil {
					continue
				}
				if iface, _ := t.Interface(); iface == nil {
					tags = append(tags, t)
				}
			}
			return true
		})
	}
	return tags
}

// A testFuncKind is what the program of the tests calls by itself: the start
// of the names, and the type of the package testing that the function gets,
// with the name that its parameter has in a message.
type testFuncKind struct {
	prefix, typ, param string
}

var (
	testKind      = testFuncKind{"Test", "T", "t"}
	benchmarkKind = testFuncKind{"Benchmark", "B", "b"}
)

// isName reports whether name is the name of a test: Test, or Test
// and a name that does not start with a small letter.
func (k testFuncKind) isName(name string) bool {
	rest, ok := strings.CutPrefix(name, k.prefix)
	if !ok {
		return false
	}
	r, _ := utf8.DecodeRuneInString(rest)
	return rest == "" || !unicode.IsLower(r)
}

// testFuncs returns the names of the tests of the package p, or of its
// benchmarks, in the order of the source: the functions of its test files
// with the name of a test. One that is not "func TestXxx(t *testing.T)" is a
// diagnostic and no test.
func testFuncs(p, testing *Package, kind testFuncKind, set *source.Set, diags *source.Diagnostics) []string {
	if p.Result == nil || p.Result.Pkg == nil {
		return nil
	}
	var names []string
	for _, file := range p.Files {
		if !strings.HasSuffix(set.Position(file.FileStart).File, TestSuffix) {
			continue
		}
		for _, decl := range file.Decls {
			fdecl, ok := decl.(*ast.FuncDecl)
			if !ok || fdecl.Recv != nil || fdecl.Name == nil || !kind.isName(fdecl.Name.Name) {
				continue
			}
			fn, _ := p.Result.Pkg.Scope().Lookup(fdecl.Name.Name).(*types.Func)
			if fn == nil {
				continue // declared twice: the checker said so
			}
			if !kind.isSignature(fn, testing) {
				diags.Add(fdecl.Name.Pos(), "wrong signature for %s, must be: func %s(%s *testing.%s)", fn.Name(), fn.Name(), kind.param, kind.typ)
				continue
			}
			names = append(names, fn.Name())
		}
	}
	return names
}

// isSignature reports whether fn is a "func(t *testing.T)", with T
// of the package testing given.
func (k testFuncKind) isSignature(fn *types.Func, testing *Package) bool {
	sig := fn.Signature()
	if sig == nil || sig.Params().Len() != 1 || sig.Results().Len() != 0 || sig.Cant() || sig.Variadic() {
		return false
	}
	ptr, ok := sig.Params().At(0).Type().(*types.Pointer)
	if !ok {
		return false
	}
	named, ok := ptr.Elem().(*types.Named)
	if !ok || testing.Result == nil {
		return false
	}
	return named.Obj().Name() == k.typ && named.Obj().Pkg() == testing.Result.Pkg
}

// testMain writes the package main of a test program: its function main
// hands the tests of the package with the import path given, by their
// names, to testing.Main, and the benchmarks to testing.SetBenchmarks.
func testMain(importPath string, tests, benchmarks []string, withFmt bool) []byte {
	var b strings.Builder
	b.WriteString("// Written by the Varemara compiler for \"varemara test\". Do not edit.\n")
	b.WriteString("package main\n\n")
	if len(tests)+len(benchmarks) == 0 {
		fmt.Fprintf(&b, "import %q\n\n", TestingPath)
		b.WriteString("func main() {\n")
		fmt.Fprintf(&b, "\ttesting.Main(%q, nil)\n", importPath)
		b.WriteString("}\n")
		return []byte(b.String())
	}
	// The package under test has the name "tested" here, whatever its
	// own name is; the package testing, tested itself, is imported
	// once.
	tested := "tested"
	printer := "fmt"
	matcher := "regexp"
	switch importPath {
	case TestingPath:
		tested = "testing"
	case FmtPath:
		printer = tested
	case RegexpPath:
		matcher = tested
	}
	b.WriteString("import (\n")
	if importPath != TestingPath {
		fmt.Fprintf(&b, "\ttested %q\n", importPath)
	}
	fmt.Fprintf(&b, "\t%q\n", TestingPath)
	if withFmt && importPath != FmtPath {
		fmt.Fprintf(&b, "\t%q\n", FmtPath)
	}
	if len(benchmarks) > 0 && importPath != RegexpPath {
		fmt.Fprintf(&b, "\t%q\n", RegexpPath)
	}
	b.WriteString(")\n\n")
	b.WriteString("func main() {\n")
	if withFmt {
		fmt.Fprintf(&b, "\ttesting.SetFormat(%s.Appendf, %s.Appendln)\n", printer, printer)
	}
	if len(benchmarks) > 0 {
		b.WriteString("\tbenchmarks := [...]testing.Benchmark{\n")
		for _, name := range benchmarks {
			fmt.Fprintf(&b, "\t\t{Name: %q, F: %s.%s},\n", name, tested, name)
		}
		b.WriteString("\t}\n")
		fmt.Fprintf(&b, "\ttesting.SetBenchmarks(benchmarks[:], %s.MatchString)\n", matcher)
	}
	if len(tests) == 0 {
		fmt.Fprintf(&b, "\ttesting.Main(%q, nil)\n}\n", importPath)
		return []byte(b.String())
	}
	b.WriteString("\ttests := [...]testing.Test{\n")
	for _, name := range tests {
		fmt.Fprintf(&b, "\t\t{Name: %q, F: %s.%s},\n", name, tested, name)
	}
	b.WriteString("\t}\n")
	fmt.Fprintf(&b, "\ttesting.Main(%q, tests[:])\n", importPath)
	b.WriteString("}\n")
	return []byte(b.String())
}

const (
	// TagNotADirectory is the tag of the error of LoadTest for a path
	// that is a file.
	TagNotADirectory = "NotADirectory"
	// TagTestingNotFound is the tag of the error of LoadTest when the
	// standard library has no package testing.
	TagTestingNotFound = "TestingNotFound"
)
