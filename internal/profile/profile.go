// Package profile checks the rules of the safety profile (SPEC §22.8): what a
// program that asks for it, with a line of its vare.mod or a flag of the build,
// keeps to, in every package that goes into it. The rules are checked on the
// lowered program, which has the functions that the program reaches and nothing
// else, and on the syntax trees of its packages.
//
// The name of the set of rules says nothing of a program that keeps them: what
// was checked is the list of the rules.
package profile

import (
	"path/filepath"
	"strings"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/types"
)

// Safety is the name of the one set of rules there is.
const Safety = "safety"

// A Package is a package of the program that is checked.
type Package struct {
	Path   string // the import path; "main" for the program itself
	Source string // the import path, that of the program itself too
	Std    bool   // it is a package of the standard library
	Files  []*ast.File
	Info   *types.Info
}

// A Program is what the rules are checked on.
type Program struct {
	Lowered  *lower.Program // made with lower.Options.Links
	Set      *source.Set
	Packages []Package // in the order of the program: a package after the ones that it imports

	Unsafe []string // the packages that the lines "unsafe" of its vare.mod name

	Freestanding bool // it is a program without an operating system (SPEC §13)
}

// Check checks the rules on the program, and adds a diagnostic to diags for each
// place that breaks one, those of the standard library among them, whose files it names
// as std:<path>.
func Check(p Program, diags *source.Diagnostics) {
	c := newChecker(p, diags)
	c.startup()
	c.recursion()
	c.bodyless()
	c.source()
	c.noHandler()
}

// newChecker returns the checker of the program.
func newChecker(p Program, diags *source.Diagnostics) *checker {
	c := &checker{prog: p, diags: diags, files: map[string]fileOf{}, reached: map[source.Pos]bool{}}
	for i, pkg := range p.Packages {
		for j, f := range pkg.Files {
			c.files[p.Set.Position(f.FileStart).File] = fileOf{pkg: i, file: j}
		}
	}
	for _, fn := range p.Lowered.Funcs {
		c.reached[fn.Pos] = true
	}
	c.graph = NewGraph(p)
	return c
}

// A checker checks the rules on one program.
type checker struct {
	prog    Program
	diags   *source.Diagnostics
	files   map[string]fileOf
	reached map[source.Pos]bool // where the names of the functions that the program reaches stand
	graph   *Graph
}

// A fileOf is the place of a file among those of the program.
type fileOf struct {
	pkg, file int // the package, and the file in it
}

// report adds a diagnostic for a place that breaks the rule with the number n.
func (c *checker) report(pos source.Pos, n string, format string, args ...any) {
	file := ""
	if c.known(pos) && !c.shown(pos) {
		file = libraryFile(c.prog.Set.Position(pos).File)
	}
	c.diags.AddIn(file, pos, "profile "+Safety+" (SP-"+n+"): "+format, args...)
}

// libraryFile returns how a diagnostic of the profile names a file of the library, by
// the name that it has in the set: std:sort/sort.vare.
func libraryFile(name string) string {
	return "std:" + strings.TrimPrefix(name, "std/")
}

// known reports whether the place lies in a file of the program, the library included.
func (c *checker) known(pos source.Pos) bool {
	if !pos.IsValid() {
		return false
	}
	_, ok := c.files[c.prog.Set.Position(pos).File]
	return ok
}

// shown reports whether the place lies in a file of the program itself or of a module
// that it needs, and not in the library.
func (c *checker) shown(pos source.Pos) bool {
	if !pos.IsValid() {
		return false
	}
	f, ok := c.files[c.prog.Set.Position(pos).File]
	return ok && !c.prog.Packages[f.pkg].Std
}

// before reports whether the place a comes before the place b in the source of
// the program: by the package, the file and the line.
func (c *checker) before(a, b source.Pos) bool {
	x, y := c.prog.Set.Position(a), c.prog.Set.Position(b)
	f, g := c.files[x.File], c.files[y.File]
	switch {
	case f.pkg != g.pkg:
		return f.pkg < g.pkg
	case f.file != g.file:
		return f.file < g.file
	case x.Line != y.Line:
		return x.Line < y.Line
	}
	return x.Col < y.Col
}

// shownName returns the name of a function of the lowered program as a
// diagnostic writes it: Func, Type.Method or Outer.func1 for one of the package
// main, and with the name of its package in front for any other.
func shownName(name string, packages []Package) string {
	at := ""
	for _, p := range packages {
		if len(p.Path) > len(at) && strings.HasPrefix(name, p.Path+".") {
			at = p.Path
		}
	}
	switch at {
	case "":
		return name
	case "main":
		return strings.TrimPrefix(name, "main.")
	}
	return filepath.Base(at) + strings.TrimPrefix(name, at)
}
