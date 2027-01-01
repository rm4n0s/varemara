package build

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/asm"
	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/routes"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/types"
	"github.com/rm4n0s/varemara/std"
)

// SourceExt is the ending of a source file (SPEC §4.1).
const SourceExt = ".vare"

// TestSuffix is the ending of a test file (SPEC §4.1).
const TestSuffix = "_test" + SourceExt

// A Package is one package of a program, parsed and checked.
type Package struct {
	Path     string              // the import path; "main" for the package that is the program
	Name     string              // the name of its package clause
	Dir      string              // where its files are: a directory, or the path inside the standard library
	Source   string              // where its files are for the program itself (SPEC §9.3): its import path in the module, or "std/" and its path
	Mod      *Module             // for the package that is the program, that of a test too: the module that it is in; nil for a program of the library
	Module   string              // the path of the module that it is a package of, which Source starts with; "" for a package of the standard library
	Std      bool                // it is a package of the standard library
	Tested   bool                // it is the package under test of a test program, with its test files (LoadTest)
	Files    []*ast.File         // its files, in the order of their names
	Assets   []Asset             // selected file snapshots in declaration and path order
	Assembly []*asm.Object       // its assembly files, in the order of their names; not those of the runtime
	Imports  map[string]*Package // what its files import, by import path; nil for a package that was not found
	Result   *types.Result       // what the checker made of it; nil when a syntax error kept the checker from running

	testMain bool     // synthesized driver of LoadTest
	version  string   // selected dependency version, independent of the module cache path
	loading  bool     // its imports are being loaded: importing it now closes a cycle
	outerOf  *Package // for the outer test package of a test program, the package under test (SPEC §15)
	stdDir   string   // for a package under test that is one of the library: the directory of the tree that the program is built from, its library too
}

// target returns what the program of the configuration is built for; tests says
// that it is the program of the tests of a package.
func (c *Config) target(tests bool) Target {
	t := targetOf(c.Target, c.Layer)
	t.Tags, t.Test, t.word32 = c.Tags, tests, c.word32
	return t
}

// importer returns the import path that the rule of the directories named
// internal goes by for what p imports: its own, and for an outer test
// package the one of the package that it tests, whose directory it is in.
func (p *Package) importer() string {
	if p.outerOf != nil {
		return p.outerOf.Path
	}
	return p.Path
}

// Config says where Load finds the packages that are not in the module.
// The zero Config is the one of a build: a test changes it.
type Config struct {
	Std        fs.FS     // the standard library; the one inside the compiler when nil
	Target     string    // what the program is for, "<system>/<processor>" of Targets; the machine of the compiler when empty
	Tags       []string  // the user's words that are true in the lines //vare:build (SPEC §24.4), as ParseTags returns them
	Layer      string    // the layer to the system; LayerLibc when empty, LayerFreestanding for a target without a system
	Bench      bool      // the program of LoadTest has the benchmarks of the package too
	Profile    bool      // the program of LoadTest can write a CPU profile (-cpuprofile): it has the packages runtime/pprof and os (SPEC §25.6)
	MemProfile bool      // ... or a memory profile (-memprofile): it has those packages too, and not the start of a CPU profile
	Evidence   *Evidence // the program of LoadTest writes the evidence of its tests (-evidence, SPEC §28.3); nil for none
	ModDir     string    // the directory of modules (SPEC §25.7); the one of the user (modpkg.CacheDir) when empty

	word32  bool      // for a test: Target.word32
	library bool      // the program is a package of the library, named by its import path (Options.Library)
	inputs  *inputs   // collects what is read, for the cache; or nil
	timings *Timings  // measures the stages, or nil
	stop    *testStop // makes the build wait, for the tests of the compiler (Options.stop)
}

// Load is Config.Load with the standard library of the compiler and the
// layer of the C library.
func Load(path string, set *source.Set, diags *source.Diagnostics) ([]*Package, error) {
	return (&Config{}).Load(path, set, diags)
}

// LoadPackage is Load for a package that is looked at and not built, as
// "varemara dev nofail" does. A directory of the tree that the standard
// library is written in (the module std) is then the package of the
// library that every program knows by its import path, and is checked
// with the library of that tree, as LoadTest does it. path is a
// directory, or one source file, as for Load.
func (c *Config) LoadPackage(path string, set *source.Set, diags *source.Diagnostics) ([]*Package, error) {
	if info, err := os.Stat(path); err == nil && !info.IsDir() {
		return c.load(path, set, diags, false)
	}
	dir := path
	// Where the directory is says how it is loaded. What is wrong with
	// the module is said by the load below.
	var found source.Diagnostics
	mod, err := c.findModule(dir, set, &found)
	if err != nil {
		return nil, err
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, errors.NewErr(TagModuleNotFound, err).SetMetadata("dir", dir)
	}
	if rel, err := filepath.Rel(mod.Dir, abs); err == nil && rel != "." && isStdModule(mod) {
		std := *c
		std.library, std.Std = true, os.DirFS(mod.Dir)
		return std.load(filepath.ToSlash(rel), set, diags, false)
	}
	return c.load(dir, set, diags, false)
}

// LoadProgram is Load for a package that is built into a program: the
// package runtime, which every program has without importing it (SPEC
// §16.6), is loaded too, and comes first, with what it imports. It fails
// with the tag RuntimeNotFound when the standard library has no package
// runtime.
func (c *Config) LoadProgram(path string, set *source.Set, diags *source.Diagnostics) ([]*Package, error) {
	return c.load(path, set, diags, true)
}

// Load parses and checks the package at path and every package it needs,
// and returns them in the order in which they are initialized: a package
// after the ones it imports, the package at path last. path is a
// directory, or one source file, which is then a package of its own.
//
// An import path that starts with the path of the module (SPEC §4.1) is a
// directory of the module; any other is a package of the standard
// library. The files of the packages are added to set. Every mistake of
// the program goes to diags: a syntax error, an import that is not found,
// a cycle of imports, and what the checker finds, which runs when no file
// has a syntax error.
//
// Load fails with the tag ModuleNotFound when the directory of path is
// not there, with PackageReadFailed when a directory or a file of a
// package cannot be read, with NoSourceFiles when the directory at path
// has no source file, and with the tags of source.ReadFile.
func (c *Config) Load(path string, set *source.Set, diags *source.Diagnostics) ([]*Package, error) {
	return c.load(path, set, diags, false)
}

func (c *Config) load(path string, set *source.Set, diags *source.Diagnostics, program bool) ([]*Package, error) {
	dir := path
	if info, err := os.Stat(path); err == nil && !info.IsDir() {
		dir = filepath.Dir(path)
	}
	c.timings.start(StageParse)
	// A program of the library has no directory on the disk.
	mod := &Module{Path: StdModule}
	var err error
	if !c.library {
		if mod, err = c.findModule(dir, set, diags); err != nil {
			return nil, err
		}
	}
	ld := &loader{
		set:      set,
		diags:    diags,
		mod:      mod,
		std:      c.Std,
		target:   c.target(false),
		inputs:   c.inputs,
		timings:  c.timings,
		stop:     c.stop,
		pkgs:     map[string]*Package{},
		relative: !filepath.IsAbs(path),
	}
	if ld.std == nil {
		ld.std = std.FS
	}
	if !c.library {
		if ld.deps, err = c.loadDeps(mod, set, diags); err != nil {
			return nil, err
		}
	}

	// The package at path. Its import path is that of its directory in
	// the module.
	before := diags.Len()
	library := []string(nil)
	if program {
		library = programLibrary
	}
	var files []*ast.File
	var assembly []*asm.Object
	importPath, shown := mod.Path, ""
	if c.library {
		importPath, shown = path, mod.Path+"/"+path
		defer ld.prefetch("", false, append([]string{path}, library...)...)()
		var found bool
		if files, assembly, found, err = ld.parseStd(path); err != nil {
			return nil, err
		}
		if !found {
			return nil, errors.New(TagNoSourceFiles, "the standard library has no such package", "path", path)
		}
	} else {
		abs, err := filepath.Abs(dir)
		if err != nil {
			return nil, errors.NewErr(TagModuleNotFound, err).SetMetadata("dir", dir)
		}
		if rel, err := filepath.Rel(mod.Dir, abs); err == nil && rel != "." {
			importPath = mod.Path + "/" + filepath.ToSlash(rel)
		}
		shown = importPath
		defer ld.prefetch(path, false, library...)()
		if files, assembly, err = ld.parse(path, false); err != nil {
			return nil, err
		}
	}
	ld.syntaxErrors = diags.Len() > before
	root := &Package{Path: importPath, Dir: dir, Source: shown, Std: c.library, Files: files, Assembly: assembly, Imports: map[string]*Package{}, loading: true}
	if !c.library {
		root.Module, root.Mod = mod.Path, mod
	}
	root.Name = packageName(files)
	ld.pkgs[importPath] = root
	if program {
		// The runtime first: its variables get their values before
		// those of any other package.
		if _, err := fs.Stat(ld.std, lower.RuntimePath); err != nil {
			return nil, errors.NewErr(TagRuntimeNotFound, err).SetMetadata("package", lower.RuntimePath)
		}
		if _, err := ld.load(lower.RuntimePath, source.NoPos, root); err != nil {
			return nil, err
		}
	}
	ld.stack = []string{importPath}
	if err := ld.imports(root); err != nil {
		return nil, err
	}
	root.loading = false
	if root.Name == "main" {
		// The package of a program: its symbols start with "main_"
		// whatever the module is called (SPEC §16.5).
		root.Path = "main"
	}
	ld.order = append(ld.order, root)

	// The runtime has the types of the context (SPEC §11.1): a package
	// that is checked without being built gets it on the side, when the
	// library has it and nothing imported it.
	order := ld.order
	runtime := ld.pkgs[lower.RuntimePath]
	if runtime == nil && !program {
		if _, err := fs.Stat(ld.std, lower.RuntimePath); err == nil {
			if runtime, err = ld.load(lower.RuntimePath, source.NoPos, root); err != nil {
				return nil, err
			}
		}
	}

	ld.checkAll(order, runtime, before)
	if program {
		return ld.floats(runtime, before)
	}
	return order, nil
}

// floats gives a program the packages of the library that the compiler
// calls without an import of the program: the one that formats a float,
// for a program that writes one with print or println (lower.StrconvPath,
// SPEC §4.4), and the one that writes an error as JSON, for a program that
// calls the method Json of an error (lower.ErrJSONPath, SPEC §9.8).
// Whether a package does either is known when it is checked, so this
// comes last; a program that does neither does not pay for them.
//
// A program with a mistake is returned as it is. A library without one of
// the packages is a diagnostic at the first use that needs it.
func (ld *loader) floats(runtime *Package, before int) ([]*Package, error) {
	if ld.syntaxErrors || ld.diags.Len() != before || runtime == nil {
		return ld.order, nil
	}
	printed, written := source.NoPos, source.NoPos
	for _, p := range ld.order {
		if p.Result == nil || p.Result.Info == nil {
			continue
		}
		if !printed.IsValid() {
			printed = p.Result.Info.PrintsFloat
		}
		if !written.IsValid() {
			written = p.Result.Info.WritesErrorJSON
		}
	}
	// The writer of JSON imports the formatter of floats, so it comes
	// first: what it brought is not loaded again.
	for _, need := range []struct {
		path string
		at   source.Pos
	}{{lower.ErrJSONPath, written}, {lower.StrconvPath, printed}} {
		if _, seen := ld.pkgs[need.path]; !need.at.IsValid() || seen {
			continue
		}
		if err := ld.also(runtime, need.path, need.at); err != nil {
			return nil, err
		}
	}
	return ld.order, nil
}

// also loads and checks the package with the import path, which nothing
// of the program imports, and what it imports, and puts the new packages
// in their place among those of the program: after the runtime, which
// stays first, and after the packages of the program that they import.
func (ld *loader) also(runtime *Package, path string, at source.Pos) error {
	ld.timings.start(StageParse)
	n := len(ld.order)
	if _, err := ld.load(path, at, runtime); err != nil {
		return err
	}
	added := append([]*Package{}, ld.order[n:]...)
	for _, p := range added {
		ld.check(p, runtime)
	}
	// Nothing that was loaded before imports a new package, so the new
	// ones may stand anywhere behind what they import themselves.
	index := map[*Package]int{}
	for i, p := range ld.order[:n] {
		index[p] = i
	}
	after := index[runtime] + 1
	for _, p := range added {
		for _, q := range p.Imports {
			if i, loaded := index[q]; loaded && i >= after {
				after = i + 1
			}
		}
	}
	order := make([]*Package, 0, len(ld.order))
	order = append(order, ld.order[:after]...)
	order = append(order, added...)
	order = append(order, ld.order[after:n]...)
	ld.order = order
	return nil
}

// check runs the checker over the package p, once: with what it imports,
// and with the runtime on the side, which has the types of the context.
func (ld *loader) check(p, runtime *Package) {
	if p.Result != nil {
		return
	}
	ld.timings.start(StageCheck)
	conf := &types.Config{Path: p.Path, Imports: map[string]*types.Package{}, Std: p.Std, Target: ld.target.String(), Sizes: ld.target.Sizes()}
	if p.Tested {
		// The package under test may have no file of its own, only
		// outer test files.
		conf.Name = p.Name
	}
	for importPath, q := range p.Imports {
		conf.Imports[importPath] = nil
		if q != nil && q.Result != nil {
			conf.Imports[importPath] = q.Result.Pkg
		}
	}
	if runtime != nil && runtime.Result != nil && p != runtime {
		conf.Runtime = runtime.Result.Pkg
	}
	p.Result = conf.Check(p.Files, ld.set, ld.diags)
	ld.selectAssets(p)
}

// checkAll checks every package that was loaded, those of order last,
// when no file has a syntax error; and then, when the program has no
// mistake since the diagnostic before, the routes that its source names
// against the calls of the whole program (SPEC §8.6). A program with
// another mistake is not looked at: its calls are not all known.
func (ld *loader) checkAll(order []*Package, runtime *Package, before int) {
	if ld.syntaxErrors {
		return
	}
	// What was loaded on the side first: the runtime and what it
	// imports.
	for _, p := range ld.order[len(order):] {
		ld.check(p, runtime)
	}
	for _, p := range order {
		ld.check(p, runtime)
	}
	if ld.diags.Len() == before {
		ld.checkRoutes()
	}
}

// checkRoutes checks the route literals of every loaded package against
// the call graph of them all.
func (ld *loader) checkRoutes() {
	ld.timings.start(StageRoutes)
	var all []routes.Package
	for _, p := range ld.order {
		if p.Result != nil && p.Result.Info != nil {
			all = append(all, routes.Package{Path: p.Path, Files: p.Files, Info: p.Result.Info, NoStep: p.Result.Pkg.NoStep()})
		}
	}
	routes.Check(all, ld.diags)
}

// CallGraph returns the call graph of the program that the packages
// pkgs and everything they import are (SPEC §8.6), for the commands
// that read it. The packages were loaded without a mistake.
func CallGraph(pkgs []*Package) *routes.Graph {
	var all []routes.Package
	seen := map[*Package]bool{}
	var visit func(p *Package)
	visit = func(p *Package) {
		if p == nil || seen[p] {
			return
		}
		seen[p] = true
		paths := make([]string, 0, len(p.Imports))
		for path := range p.Imports {
			paths = append(paths, path)
		}
		sort.Strings(paths)
		for _, path := range paths {
			visit(p.Imports[path])
		}
		// The package unsafe has no source: the compiler knows it.
		if p.Result != nil && p.Result.Info != nil {
			all = append(all, routes.Package{Path: p.Path, Files: p.Files, Info: p.Result.Info, NoStep: p.Result.Pkg.NoStep()})
		}
	}
	for _, p := range pkgs {
		visit(p)
	}
	return routes.Build(all)
}

type loader struct {
	set    *source.Set
	diags  *source.Diagnostics
	mod    *Module
	std    fs.FS
	target Target

	stdDir string                   // the directory on the disk that std is, or "" for the library inside the compiler
	inputs *inputs                  // collects what is read, or nil
	assets map[fileKey][]byte       // immutable input shared by all embedding declarations
	texts  map[fileKey]*source.File // the files that were read

	timings *Timings  // measures the stages, or nil
	stop    *testStop // makes the build wait, or nil

	deps         *deps               // the modules that the program needs besides its own (SPEC §25.7), or nil when it needs none
	relative     bool                // the package to load was named by a path that starts at the current directory
	pkgs         map[string]*Package // every package met, by import path; nil for one that was not found
	order        []*Package          // the loaded packages, each after its imports
	stack        []string            // the import paths from the first package to the one being loaded
	syntaxErrors bool
	ahead        *prefetcher                 // the files that are parsed already, or nil
	listings     map[listingKey]packageFiles // the directories that were looked at

	// In a test program (LoadTest).
	untested  *Package // the package under test until its imports are loaded, or nil
	outerPath string   // the import path of the outer test package, or "" when there is none
}

// A listingKey is what sources was asked for.
type listingKey struct {
	path  string
	tests bool
}

func packageName(files []*ast.File) string {
	for _, f := range files {
		if f.Name != nil {
			return f.Name.Name
		}
	}
	return "_"
}

// imports loads what the files of p import.
func (ld *loader) imports(p *Package) error {
	for _, file := range p.Files {
		for _, spec := range file.Imports {
			if spec.Path == nil {
				continue
			}
			importPath, err := strconv.Unquote(spec.Path.Value)
			if err != nil || importPath == "" {
				continue // the checker reports it
			}
			if _, seen := p.Imports[importPath]; seen {
				continue
			}
			q, err := ld.load(importPath, spec.Path.Pos(), p)
			if err != nil {
				return err
			}
			p.Imports[importPath] = q
		}
	}
	// A package that grows an outcome or names context.fate has the
	// package destiny, whose tree that is, without importing it (SPEC
	// §10.3), and one that names context.cancel the package cancel
	// (SPEC §17.3).
	fate, token := usesContext(p.Files)
	for _, use := range []struct {
		path string
		pos  source.Pos
	}{{types.DestinyPath, fate}, {types.CancelPath, token}} {
		if !use.pos.IsValid() || p.Path == use.path {
			continue
		}
		if _, seen := p.Imports[use.path]; !seen {
			q, err := ld.load(use.path, use.pos, p)
			if err != nil {
				return err
			}
			p.Imports[use.path] = q
		}
	}
	return nil
}

// usesContext returns where the first grow statement or context.fate of
// the files stands, and where the first context.cancel does: no position
// when there is none.
func usesContext(files []*ast.File) (fate, token source.Pos) {
	fate, token = source.NoPos, source.NoPos
	for _, file := range files {
		ast.Inspect(file, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.GrowStmt:
				if !fate.IsValid() {
					fate = n.Pos()
				}
			case *ast.SelectorExpr:
				if _, isContext := n.X.(*ast.ContextExpr); !isContext || n.Sel == nil {
					return true
				}
				switch {
				case n.Sel.Name == "fate" && !fate.IsValid():
					fate = n.Pos()
				case n.Sel.Name == "cancel" && !token.IsValid():
					token = n.Pos()
				}
			}
			return true
		})
	}
	return fate, token
}

// load returns the package with the import path given, which a file of
// from imports at pos. A package that cannot be imported is a diagnostic
// at pos and a nil package.
func (ld *loader) load(importPath string, pos source.Pos, from *Package) (*Package, error) {
	if !validImportPath(importPath) {
		ld.diags.Add(pos, "invalid import path %q", importPath)
		return nil, nil
	}
	if msg := internalRule(importPath, from.importer(), from.Std); msg != "" {
		ld.diags.Add(pos, "%s", msg)
		return nil, nil
	}
	if importPath == types.Unsafe.Path() {
		// The compiler knows the package unsafe (SPEC §14.4): nothing
		// of it is parsed, checked or lowered.
		q := ld.pkgs[importPath]
		if q == nil {
			q = &Package{Path: importPath, Name: types.Unsafe.Name(), Dir: importPath, Std: true, Result: &types.Result{Pkg: types.Unsafe}}
			ld.pkgs[importPath] = q
		}
		return q, nil
	}
	if ld.outerPath != "" && importPath == ld.outerPath {
		ld.diags.Add(pos, "package %s is the outer test package of %s in this program", importPath, strings.TrimSuffix(importPath, "_test"))
		return nil, nil
	}
	if ld.untested != nil && ld.untested.Path == importPath {
		// What the package runtime or one of its imports needs is
		// loaded here, when it is first asked for.
		if err := ld.loadUntested(); err != nil {
			return nil, err
		}
	}
	if q, seen := ld.pkgs[importPath]; seen {
		switch {
		case q == nil:
			ld.diags.Add(pos, "package %s was not found (see the first import of it)", importPath)
		case q.loading:
			ld.diags.Add(pos, "import cycle: %s", ld.cycle(importPath))
			return nil, nil
		case q.Name == "main" && (from.outerOf == nil || from.outerOf != q):
			// The outer test package of a program imports it, as
			// in Go.
			ld.diags.Add(pos, "import %q is a program, not a package that can be imported", importPath)
			return nil, nil
		}
		return q, nil
	}

	q := &Package{Path: importPath, Source: importPath, Imports: map[string]*Package{}, loading: true}
	before := ld.diags.Len()
	var err error
	// The module that owns the package: the program's own, or one that it needs
	// (SPEC §25.7), which is checked against vare.sum before its first file is read.
	dir, modPath, inModule := "", "", false
	if d, ok := ld.moduleDir(importPath); ok {
		dir, modPath, inModule = d, ld.mod.Path, true
	} else if d, m, ok, depErr := ld.deps.owner(importPath); ok {
		if depErr != nil {
			return nil, depErr
		}
		dir, modPath, inModule = d, m, true
		q.version = ld.deps.checked[m].version
	}
	if inModule {
		q.Dir, q.Module = dir, modPath
		if info, statErr := os.Stat(q.Dir); statErr != nil || !info.IsDir() || !spelled(q.Dir, importPath, modPath) {
			ld.diags.Add(pos, "package %s not found: the module %s has no directory %s", importPath, modPath, q.Dir)
			ld.pkgs[importPath] = nil
			return nil, nil
		}
		q.Files, q.Assembly, err = ld.parse(q.Dir, false)
		if tagOf(err) == TagNoSourceFiles {
			ld.diags.Add(pos, "package %s not found: no source files in %s", importPath, q.Dir)
			ld.pkgs[importPath] = nil
			return nil, nil
		}
	} else {
		q.Dir = importPath
		q.Source = "std/" + importPath
		q.Std = true
		var found bool
		q.Files, q.Assembly, found, err = ld.parseStd(importPath)
		if err == nil && !found {
			ld.diags.Add(pos, "package %s not found: it is not in the module %s and not in the standard library", importPath, ld.mod.Path)
			ld.pkgs[importPath] = nil
			return nil, nil
		}
	}
	if err != nil {
		return nil, err
	}
	if ld.diags.Len() > before {
		ld.syntaxErrors = true
	}
	q.Name = packageName(q.Files)
	if ld.target.Layer == LayerFreestanding && hosted(q.Files) {
		ld.diags.Add(pos, "package %s is not available for freestanding: it needs an operating system (SPEC §13.1)", importPath)
		ld.pkgs[importPath] = nil
		return nil, nil
	}
	ld.pkgs[importPath] = q
	if q.Name == "main" {
		ld.diags.Add(pos, "import %q is a program, not a package that can be imported", importPath)
		q.loading = false
		return nil, nil
	}

	ld.stack = append(ld.stack, importPath)
	if err := ld.imports(q); err != nil {
		return nil, err
	}
	ld.stack = ld.stack[:len(ld.stack)-1]
	q.loading = false
	ld.order = append(ld.order, q)
	return q, nil
}

// loadUntested loads what the package under test of a test program
// imports, when that has not been done, and puts the package behind it in
// the order of the program.
func (ld *loader) loadUntested() error {
	p := ld.untested
	if p == nil {
		return nil
	}
	ld.untested = nil
	ld.stack = append(ld.stack, p.Path)
	if err := ld.imports(p); err != nil {
		return err
	}
	ld.stack = ld.stack[:len(ld.stack)-1]
	p.loading = false
	ld.order = append(ld.order, p)
	return nil
}

// display returns the absolute directory dir as the diagnostics name it:
// from the current directory when the package to load was named that way,
// so that all files of a program are named alike.
func (ld *loader) display(dir string) string {
	if !ld.relative {
		return dir
	}
	cwd, err := os.Getwd()
	if err != nil {
		return dir
	}
	rel, err := filepath.Rel(cwd, dir)
	if err != nil {
		return dir
	}
	return rel
}

// cycle describes the cycle that an import of importPath closes: "a
// imports b, b imports a".
func (ld *loader) cycle(importPath string) string {
	start := 0
	for i, p := range ld.stack {
		if p == importPath {
			start = i
		}
	}
	var parts []string
	chain := append(append([]string{}, ld.stack[start:]...), importPath)
	for i := 0; i+1 < len(chain); i++ {
		parts = append(parts, chain[i]+" imports "+chain[i+1])
	}
	return strings.Join(parts, ", ")
}

// internalRule is the rule of SPEC §4.1 for a directory named internal: a
// package under it can be imported only from the tree that holds that
// directory. from is the import path of the package that imports, and
// std says that it is a package of the standard library: the directory
// internal at the top of an import path is the library's, and only the
// library imports what is under it. It returns the message for an import
// that breaks the rule.
func internalRule(importPath, from string, std bool) string {
	elems := strings.Split(importPath, "/")
	for i, elem := range elems {
		if elem != "internal" {
			continue
		}
		parent := strings.Join(elems[:i], "/")
		if parent == "" {
			if std {
				return ""
			}
			return "use of internal package " + importPath + " not allowed: only packages of the standard library can import it"
		}
		if from == parent || strings.HasPrefix(from, parent+"/") {
			return ""
		}
		return "use of internal package " + importPath + " not allowed: only packages under " + parent + " can import it"
	}
	return ""
}

// isHidden reports whether a file with the name given is no file of a package,
// whatever its ending: its name starts with a dot. On a disk that keeps no
// attributes of files (FAT, ExFAT, some disks of a network) macOS writes them
// into a file "._main.vare" beside main.vare, and Emacs marks a file that it
// changes with a link ".#main.vare". Go leaves such files out too.
func isHidden(name string) bool { return strings.HasPrefix(name, ".") }

// hosted reports whether one of the files has //vare:hosted above its package
// clause: the package is for programs on an operating system.
func hosted(files []*ast.File) bool {
	for _, f := range files {
		for _, d := range f.Directives {
			if d.Name == "hosted" {
				return true
			}
		}
	}
	return false
}

// sources returns the source files of the package at path on the disk: the
// file itself, or the files of a directory in the order of their names, with
// its test files when tests is set. It also returns the assembly files of the
// directory, and the files whose names or lines //vare:build are wrong.
//
// It looks at a directory once: prefetch asks first and the loader later, and a
// file that went away in between is one that cannot be read, and not one that the
// package never had.
func (ld *loader) sources(path string, tests bool) (files packageFiles, err error) {
	at := listingKey{path, tests}
	if l, ok := ld.listings[at]; ok {
		return l, nil
	}
	defer func() {
		if err == nil {
			if ld.listings == nil {
				ld.listings = map[listingKey]packageFiles{}
			}
			ld.listings[at] = files
		}
	}()
	info, err := os.Stat(path)
	if err != nil {
		return files, errors.NewErr(TagPackageReadFailed, err).SetMetadata("path", path)
	}
	if !info.IsDir() {
		files.source = []fileKey{{false, path}}
		return files, nil
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		return files, errors.NewErr(TagPackageReadFailed, err).SetMetadata("path", path)
	}
	ld.inputs.dir(path, entries)
	files = ld.target.list(entries, tests).keys(false, func(name string) string { return filepath.Join(path, name) })
	ld.stop.at(stopListed)
	files = ld.belonging(files)
	if len(files.source)+len(files.wrong) == 0 {
		return files, errors.New(TagNoSourceFiles, "no source files in the directory", "path", path)
	}
	return files, nil
}

// parse parses the package at path on the disk, the files of sources, and
// assembles its assembly files.
func (ld *loader) parse(path string, tests bool) ([]*ast.File, []*asm.Object, error) {
	files, err := ld.sources(path, tests)
	if err != nil {
		return nil, nil, err
	}
	return ld.parseFiles(files)
}

// parseFiles parses and assembles the files of a package, and reports those
// whose names or lines //vare:build are wrong.
func (ld *loader) parseFiles(files packageFiles) ([]*ast.File, []*asm.Object, error) {
	for _, w := range files.wrong {
		ld.diags.Add(ld.set.Add(w.file).Pos(w.at), "%s", w.text)
	}
	var trees []*ast.File
	for _, key := range files.source {
		tree, err := ld.parseFile(key)
		if err != nil {
			return nil, nil, err
		}
		trees = append(trees, tree)
	}
	objects, err := ld.assemble(files.assembly)
	return trees, objects, err
}

// parseStd parses the package of the standard library with the import
// path given. It reports whether there is such a package.
func (ld *loader) parseStd(importPath string) ([]*ast.File, []*asm.Object, bool, error) {
	files := ld.stdSources(importPath)
	trees, objects, err := ld.parseFiles(files)
	return trees, objects, len(files.source)+len(files.wrong) > 0, err
}

// tagOf returns the tag of an error of this module, or "".
func tagOf(err error) string {
	if appErr, ok := errors.FromError(err); ok {
		return appErr.Tag
	}
	return ""
}

// ParsePackage parses the source files of one package and returns their
// syntax trees, without looking at what they import. path is a source
// file, which is then the whole package, or a directory, whose files that
// end in .vare and not in _test.vare are the package, in the order of
// their names. The files are added to set and their syntax errors to
// diags.
//
// It fails with the tag PackageReadFailed when the path cannot be read,
// with NoSourceFiles when a directory has no source file, and with the
// tags of source.ReadFile for a file.
func ParsePackage(path string, set *source.Set, diags *source.Diagnostics) ([]*ast.File, error) {
	ld := &loader{set: set, diags: diags, target: targetOf("", "")}
	files, _, err := ld.parse(path, false)
	return files, err
}

const (
	// TagPackageReadFailed is the tag of the error of a package whose
	// directory or file cannot be read.
	TagPackageReadFailed = "PackageReadFailed"
	// TagNoSourceFiles is the tag of the error of a directory that
	// should be a package and has no source file.
	TagNoSourceFiles = "NoSourceFiles"
	// TagRuntimeNotFound is the tag of the error of a standard library
	// without the package runtime, which every program needs.
	TagRuntimeNotFound = "RuntimeNotFound"
)
