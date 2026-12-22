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

// FuzzHostPath is the import path of the package testing/fuzzhost, which the
// program of a package with a fuzz function has (SPEC §25.4): it calls the
// function that takes an input and reads and writes the files of inputs, which
// testing cannot, since it may not import reflect.
const FuzzHostPath = "testing/fuzzhost"

// PprofPath and OsPath are the import paths of the packages that the program of
// a test has with c.Profile: the one that writes the profile, and the one that
// makes its file (SPEC §25.6).
const (
	PprofPath = "runtime/pprof"
	OsPath    = "os"
)

// FmtPath is the import path of the package fmt, which writes the
// lines of the tests when the library has it.
const FmtPath = "fmt"

// TestMainFile is the name of the file that the compiler writes for the
// package main of a test program. No file of a package has the name: it
// starts with "_".
const TestMainFile = "_testmain.vare"

// LoadTest parses and checks the program that tests the package in the
// directory dir: the package with its files that end in _test.vare and
// start with its own package clause, everything it imports, the packages
// runtime and testing, and a package main, the last one returned, whose
// function main calls testing.Main with the tests of the package in the
// order of the source: by the name of the file, then by the place in it.
//
// The test files with "package x_test", in the directory of the package x,
// are a second package, the outer test package (SPEC §15). Its import path
// is the one of x with "_test" behind it, it imports x as any package does,
// and the program has its tests behind those of x.
//
// A test is a function "func TestXxx(t *testing.T)" of a test file, where
// Xxx does not start with a small letter. A function with such a name
// and another signature is a diagnostic. The package may be a program
// itself: its function main is then a function like any other.
//
// A benchmark is a function "func BenchmarkXxx(b *testing.B)" in the same
// way. With c.Bench the program has them too, and the package regexp. With
// c.Profile or c.MemProfile it has the packages runtime/pprof and os, and starts
// the CPU profile that the flag -cpuprofile asks for, or writes the memory profile
// of -memprofile (SPEC §25.6).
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
		stop:     c.stop,
		pkgs:     map[string]*Package{},
		relative: !filepath.IsAbs(dir),
	}
	if ld.std == nil {
		ld.std = std.FS
	}
	if ld.layer == "" {
		ld.layer = LayerLibc
	}
	if ld.deps, err = c.loadDeps(mod, set, diags); err != nil {
		return nil, err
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
	if c.Profile || c.MemProfile {
		needed = append(slices.Clone(needed), PprofPath, OsPath)
	}
	defer ld.prefetch(dir, true, needed...)()
	files, assembly, err := ld.parse(dir, true)
	if err != nil {
		return nil, err
	}
	ld.syntaxErrors = diags.Len() > before
	if library && importPath == lower.RuntimePath {
		// The assembly of the runtime is a part of the layer to the
		// system (runtimeObjects), and not of the package.
		assembly = nil
	}
	name, own, outerFiles := splitTests(files, set)
	tested := &Package{Path: importPath, Name: name, Dir: dir, Source: shown, Std: library, Tested: true, Files: own, Assembly: assembly, Imports: map[string]*Package{}, loading: true}
	if !library {
		tested.Module = mod.Path
	}
	tested.stdDir = ld.stdDir
	ld.pkgs[importPath] = tested
	ld.untested = tested
	var outer *Package
	if len(outerFiles) > 0 {
		outer = &Package{Path: importPath + outerSuffix, Name: name + outerSuffix, Dir: dir, Source: shown, Std: library, Files: outerFiles, Imports: map[string]*Package{}, outerOf: tested}
		ld.outerPath = outer.Path
		outer.Module = tested.Module
	}
	if importPath == "main" && len(files) > 0 {
		diags.Add(files[0].Pos(), "a package with the import path main cannot be tested: give its module a %s with another path", ModFile)
	}

	// The package main of the test program. What it imports is loaded
	// in its name: the runtime first, as for any program.
	root := &Package{Path: "main", Name: "main", Dir: dir, Source: shown, Mod: mod, Imports: map[string]*Package{}}
	if _, err := fs.Stat(ld.std, lower.RuntimePath); err != nil {
		return nil, errors.NewErr(TagRuntimeNotFound, err).SetMetadata("package", lower.RuntimePath)
	}
	runtime, err := ld.load(lower.RuntimePath, source.NoPos, root)
	if err != nil {
		return nil, err
	}
	if err := ld.loadUntested(); err != nil {
		return nil, err
	}
	if outer != nil {
		ld.stack = []string{outer.Path}
		if err := ld.imports(outer); err != nil {
			return nil, err
		}
		ld.order = append(ld.order, outer)
	}
	ld.stack = nil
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
	// A fuzz function is written "func FuzzXxx(f *testing.F)" in a test file:
	// a program that has one, or a name that may be one, has the package that
	// calls it.
	var fuzzPkg *Package
	if hasFuzzNames(files, set) {
		if importPath == FuzzHostPath {
			fuzzPkg = tested
		} else if fuzzPkg, err = ld.load(FuzzHostPath, source.NoPos, root); err != nil {
			return nil, err
		}
	}
	var regexpPkg *Package
	if c.Bench {
		if regexpPkg, err = ld.load(RegexpPath, source.NoPos, root); err != nil {
			return nil, err
		}
	}
	var pprofPkg, osPkg *Package
	if c.Profile || c.MemProfile {
		if pprofPkg, err = ld.load(PprofPath, source.NoPos, root); err != nil {
			return nil, err
		}
		if osPkg, err = ld.load(OsPath, source.NoPos, root); err != nil {
			return nil, err
		}
	}
	if ld.syntaxErrors {
		return append(ld.order, root), nil
	}
	for _, p := range ld.order {
		ld.check(p, runtime)
	}

	// The tests are known when the packages are checked: the package
	// main is written, parsed and checked after them.
	inside := testsOf(tested, testing, set, diags)
	beside := testsOf(outer, testing, set, diags)
	if fmtPkg == nil || regexpPkg == nil {
		inside.benchmarks, beside.benchmarks = nil, nil
	}
	if fuzzPkg == nil {
		inside.fuzzers, beside.fuzzers = nil, nil
	}
	count := inside.len() + beside.len()
	withFmt := fmtPkg != nil && count > 0
	content := testMain(importPath, inside, beside, withFmt, c.profileKinds(pprofPkg != nil && osPkg != nil))
	if c.Evidence != nil {
		content = withEvidence(content, c.Evidence, own, set)
	}
	main := set.Add(&source.File{Name: filepath.Join(dir, TestMainFile), Content: content})
	root.Files = []*ast.File{parser.ParseFile(main, diags)}
	root.Imports[TestingPath] = testing
	if inside.len() > 0 {
		root.Imports[importPath] = tested
	}
	if beside.len() > 0 {
		root.Imports[outer.Path] = outer
	}
	if len(inside.benchmarks)+len(beside.benchmarks) > 0 {
		root.Imports[RegexpPath] = regexpPkg
	}
	if withFmt {
		root.Imports[FmtPath] = fmtPkg
	}
	if len(inside.fuzzers)+len(beside.fuzzers) > 0 && importPath != FuzzHostPath {
		root.Imports[FuzzHostPath] = fuzzPkg
	}
	if pprofPkg != nil && osPkg != nil {
		root.Imports[PprofPath] = pprofPkg
		root.Imports[OsPath] = osPkg
	}
	ld.check(root, runtime)
	ld.order = append(ld.order, root)
	if diags.Len() == before {
		ld.checkRoutes()
	}
	return ld.floats(runtime, before)
}

// outerSuffix is the end of the name and of the import path of an outer
// test package.
const outerSuffix = "_test"

// splitTests splits the files of the directory of a package, its test
// files included, in the order of their names. name is the name of the
// package: the one of its first file that is no test file, and in a
// directory of test files alone the one of its first file, without
// "_test" behind it. outer are the test files with "package <name>_test",
// and own the other files, those with a wrong name too, which the checker
// reports.
func splitTests(files []*ast.File, set *source.Set) (name string, own, outer []*ast.File) {
	isTest := func(f *ast.File) bool {
		return strings.HasSuffix(set.Position(f.FileStart).File, TestSuffix)
	}
	for _, f := range files {
		if f.Name != nil && !isTest(f) {
			name = f.Name.Name
			break
		}
	}
	if name == "" {
		name = strings.TrimSuffix(packageName(files), outerSuffix)
	}
	for _, f := range files {
		if f.Name != nil && f.Name.Name == name+outerSuffix && isTest(f) {
			outer = append(outer, f)
		} else {
			own = append(own, f)
		}
	}
	return name, own, outer
}

// The tests and the benchmarks of one package of a test program, by their
// names.
type testNames struct {
	tests, benchmarks, fuzzers []string
}

func (n testNames) len() int { return len(n.tests) + len(n.benchmarks) + len(n.fuzzers) }

// testsOf returns the tests and the benchmarks of the package p; none for
// a nil p.
func testsOf(p, testing *Package, set *source.Set, diags *source.Diagnostics) testNames {
	if p == nil {
		return testNames{}
	}
	return testNames{testFuncs(p, testing, testKind, set, diags), testFuncs(p, testing, benchmarkKind, set, diags), testFuncs(p, testing, fuzzKind, set, diags)}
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
	fuzzKind      = testFuncKind{"Fuzz", "F", "f"}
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

// hasFuzzNames reports whether a test file of files has a function whose name
// is one of a fuzz function: Fuzz, and a name that does not start with a small
// letter.
func hasFuzzNames(files []*ast.File, set *source.Set) bool {
	for _, file := range files {
		if !strings.HasSuffix(set.Position(file.FileStart).File, TestSuffix) {
			continue
		}
		for _, decl := range file.Decls {
			if fdecl, ok := decl.(*ast.FuncDecl); ok && fdecl.Recv == nil && fdecl.Name != nil && fuzzKind.isName(fdecl.Name.Name) {
				return true
			}
		}
	}
	return false
}

// testMain writes the package main of a test program: its function main
// hands the tests of the package with the import path given, and behind
// them those of its outer test package, by their names, to testing.Main,
// and the benchmarks to testing.SetBenchmarks.
func testMain(importPath string, inside, outer testNames, withFmt bool, prof profileKind) []byte {
	var b strings.Builder
	b.WriteString("// Written by the Varemara compiler for \"varemara test\". Do not edit.\n")
	b.WriteString("package main\n\n")
	if inside.len()+outer.len() == 0 {
		if prof != 0 {
			fmt.Fprintf(&b, "import (\n\t%q\n\tprofos %q\n\tprofpprof %q\n)\n\n", TestingPath, OsPath, PprofPath)
		} else {
			fmt.Fprintf(&b, "import %q\n\n", TestingPath)
		}
		b.WriteString("func main() {\n")
		b.WriteString(profileCalls(prof))
		fmt.Fprintf(&b, "\ttesting.Main(%q, nil)\n", importPath)
		b.WriteString("}\n")
		b.WriteString(profileFuncs(prof))
		return []byte(b.String())
	}
	// The package under test has the name "tested" here, whatever its
	// own name is, and its outer test package the name "outer"; the
	// packages testing, fmt and regexp, tested themselves, are imported
	// once.
	tested := "tested"
	printer := "fmt"
	matcher := "regexp"
	host := "fuzzhost"
	benchmarks := len(inside.benchmarks) + len(outer.benchmarks)
	fuzzers := len(inside.fuzzers) + len(outer.fuzzers)
	switch {
	case importPath == TestingPath:
		tested = "testing"
	case importPath == FmtPath && inside.len() > 0:
		printer = tested
	case importPath == RegexpPath && inside.len() > 0:
		matcher = tested
	case importPath == FuzzHostPath && inside.len() > 0:
		host = tested
	}
	b.WriteString("import (\n")
	if inside.len() > 0 && importPath != TestingPath {
		fmt.Fprintf(&b, "\ttested %q\n", importPath)
	}
	if outer.len() > 0 {
		fmt.Fprintf(&b, "\touter %q\n", importPath+outerSuffix)
	}
	fmt.Fprintf(&b, "\t%q\n", TestingPath)
	if withFmt && printer == "fmt" {
		fmt.Fprintf(&b, "\t%q\n", FmtPath)
	}
	if benchmarks > 0 && matcher == "regexp" {
		fmt.Fprintf(&b, "\t%q\n", RegexpPath)
	}
	if fuzzers > 0 && host == "fuzzhost" {
		fmt.Fprintf(&b, "\t%q\n", FuzzHostPath)
	}
	if prof != 0 {
		fmt.Fprintf(&b, "\tprofos %q\n\tprofpprof %q\n", OsPath, PprofPath)
	}
	b.WriteString(")\n\n")
	b.WriteString("func main() {\n")
	b.WriteString(profileCalls(prof))
	if withFmt {
		fmt.Fprintf(&b, "\ttesting.SetFormat(%s.Appendf, %s.Appendln)\n", printer, printer)
	}
	if benchmarks > 0 {
		b.WriteString("\tbenchmarks := [...]testing.Benchmark{\n")
		for _, name := range inside.benchmarks {
			fmt.Fprintf(&b, "\t\t{Name: %q, F: %s.%s},\n", name, tested, name)
		}
		for _, name := range outer.benchmarks {
			fmt.Fprintf(&b, "\t\t{Name: %q, F: outer.%s},\n", name, name)
		}
		b.WriteString("\t}\n")
		fmt.Fprintf(&b, "\ttesting.SetBenchmarks(benchmarks[:], %s.MatchString)\n", matcher)
	}
	if fuzzers > 0 {
		b.WriteString("\tfuzzers := [...]testing.Fuzzer{\n")
		for _, name := range inside.fuzzers {
			fmt.Fprintf(&b, "\t\t{Name: %q, F: %s.%s},\n", name, tested, name)
		}
		for _, name := range outer.fuzzers {
			fmt.Fprintf(&b, "\t\t{Name: %q, F: outer.%s},\n", name, name)
		}
		b.WriteString("\t}\n")
		fmt.Fprintf(&b, "\ttesting.SetFuzzers(fuzzers[:], %s.Host())\n", host)
	}
	if len(inside.tests)+len(outer.tests) == 0 {
		fmt.Fprintf(&b, "\ttesting.Main(%q, nil)\n}\n", importPath)
		b.WriteString(profileFuncs(prof))
		return []byte(b.String())
	}
	b.WriteString("\ttests := [...]testing.Test{\n")
	for _, name := range inside.tests {
		fmt.Fprintf(&b, "\t\t{Name: %q, F: %s.%s},\n", name, tested, name)
	}
	for _, name := range outer.tests {
		fmt.Fprintf(&b, "\t\t{Name: %q, F: outer.%s},\n", name, name)
	}
	b.WriteString("\t}\n")
	fmt.Fprintf(&b, "\ttesting.Main(%q, tests[:])\n", importPath)
	b.WriteString("}\n")
	b.WriteString(profileFuncs(prof))
	return []byte(b.String())
}

// A profileKind says which profiles the program of a test can write: the CPU
// profile of -cpuprofile and the memory profile of -memprofile (SPEC §25.6).
type profileKind int

const (
	profileCPU profileKind = 1 << iota
	profileMem
)

// profileKinds returns the profiles that the program has: none unless the
// packages that write them were loaded.
func (c *Config) profileKinds(loaded bool) profileKind {
	var k profileKind
	if loaded && c.Profile {
		k |= profileCPU
	}
	if loaded && c.MemProfile {
		k |= profileMem
	}
	return k
}

// profileCalls returns the lines of main that give testing the functions of the
// profiles.
func profileCalls(prof profileKind) string {
	var b strings.Builder
	if prof&profileCPU != 0 {
		b.WriteString("\ttesting.SetCPUProfile(startCPUProfile, stopCPUProfile)\n")
	}
	if prof&profileMem != 0 {
		b.WriteString("\ttesting.SetMemProfile(writeMemProfile)\n")
	}
	return b.String()
}

// profileFuncs returns the functions that the package main of a test program has
// when the flags -cpuprofile and -memprofile can be given (Config.Profile and
// Config.MemProfile).
func profileFuncs(prof profileKind) string {
	var b strings.Builder
	if prof&profileCPU != 0 {
		b.WriteString(cpuProfileMain)
	}
	if prof&profileMem != 0 {
		b.WriteString(memProfileMain)
	}
	return b.String()
}

// cpuProfileMain is what the package main of a test program has when the flag
// -cpuprofile can be given (Config.Profile): the two functions that testing.Main
// calls to start the CPU profile into a file and to stop it. They answer with
// the name of the tag of the error, or with "" when it worked. The packages are
// imported under names that no package under test has.
const cpuProfileMain = `
var profileFile profos.File

func startCPUProfile(path string) string {
	f, err := profos.Create(path)
	if err != nil {
		return err.Tag.Name
	}
	profileFile = f
	if err := profpprof.StartCPUProfile(&profileFile); err != nil {
		_ = profileFile.Close()
		return err.Tag.Name
	}
	return ""
}

func stopCPUProfile() string {
	failure := ""
	if err := profpprof.StopCPUProfile(); err != nil {
		failure = err.Tag.Name
	}
	if err := profileFile.Close(); err != nil && failure == "" {
		failure = err.Tag.Name
	}
	return failure
}
`

// memProfileMain is what it has when the flag -memprofile can be given
// (Config.MemProfile): the function that testing.Main calls, with the blocks that
// the tests left behind, to write the memory profile into a file. It answers
// with the name of the tag of the error, or with "" when it worked.
const memProfileMain = `
func writeMemProfile(path string, blocks []testing.HeapBlock) string {
	rows, ok := make([]profpprof.HeapBlock, len(blocks))
	if !ok {
		return "NoMemory"
	}
	defer free(rows)
	for i := range blocks {
		rows[i] = profpprof.HeapBlock{Size: blocks[i].Size, Route: blocks[i].Route}
	}
	f, err := profos.Create(path)
	if err != nil {
		return err.Tag.Name
	}
	failure := ""
	if err := profpprof.WriteHeapBlocks(&f, rows); err != nil {
		failure = err.Tag.Name
	}
	if err := f.Close(); err != nil && failure == "" {
		failure = err.Tag.Name
	}
	return failure
}
`

const (
	// TagNotADirectory is the tag of the error of LoadTest for a path
	// that is a file.
	TagNotADirectory = "NotADirectory"
	// TagTestingNotFound is the tag of the error of LoadTest when the
	// standard library has no package testing.
	TagTestingNotFound = "TestingNotFound"
)
