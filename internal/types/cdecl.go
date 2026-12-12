package types

import (
	"strings"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/source"
)

// What a package says about the C that it uses (SPEC §14.2, §14.5): the
// flags for the linker, the headers that its declarations are checked
// against, and the constants of those headers.

// A CDirective is a directive above a package clause that the builder
// looks at: "//vare:link -lm", "//vare:include <math.h>".
type CDirective struct {
	Pos  source.Pos
	Args string // a header with its brackets or quotes, or the flags
}

// LinkDirectives returns the //vare:link directives of the package.
func (p *Package) LinkDirectives() []CDirective { return p.links }

// Includes returns the //vare:include directives of the package, each
// header once.
func (p *Package) Includes() []CDirective { return p.includes }

// cDirectives collects the directives for C above the package clauses.
func (check *Checker) cDirectives() {
	seen := map[string]bool{}
	for _, f := range check.files {
		for _, dir := range f.Directives {
			switch dir.Name {
			case "link":
				if dir.Args == "" {
					check.errorf(dir.Pos(), "//vare:link needs flags for the linker, such as -lm")
					continue
				}
				check.pkg.links = append(check.pkg.links, CDirective{dir.Pos(), dir.Args})
			case "include":
				if !isHeader(dir.Args) {
					check.errorf(dir.Pos(), "//vare:include needs one header, <name.h> or \"name.h\" (found %q)", dir.Args)
					continue
				}
				if !seen[dir.Args] {
					seen[dir.Args] = true
					check.pkg.includes = append(check.pkg.includes, CDirective{dir.Pos(), dir.Args})
				}
			}
		}
	}
}

// isHeader reports whether s is a header as C's #include has it.
func isHeader(s string) bool {
	if len(s) < 3 {
		return false
	}
	name := s[1 : len(s)-1]
	return (s[0] == '<' && s[len(s)-1] == '>' || s[0] == '"' && s[len(s)-1] == '"') && !strings.ContainsAny(name, "<>\"\n\\")
}

// externVar checks the declaration of obj, a variable of the package with
// the directive dir, "//vare:extern [NAME]": a constant or a macro of a C
// header, whose value the variable has when the program starts (SPEC
// §14.5). It has a type and no value, and nothing assigns to it.
func (check *Checker) externVar(obj *Var, d *declInfo, dir *ast.Directive) {
	at := obj.Pos()
	name := obj.name
	switch words := strings.Fields(dir.Args); {
	case len(words) > 1:
		check.errorf(at, "//vare:extern takes one name, the name of the constant in C; found %d", len(words))
	case len(words) == 1 && !isCName(words[0]):
		check.errorf(at, "//vare:extern %s: %s is not a name of C", words[0], words[0])
	case len(words) == 1:
		name = words[0]
	case !isCName(name):
		check.errorf(at, "//vare:extern needs the name of the constant in C: %s is not a name of C", name)
	}
	obj.extern = name
	switch {
	case len(check.pkg.includes) == 0:
		check.errorf(at, "the variable %s has //vare:extern, and the package has no //vare:include: its value comes from a C header (SPEC §14.5)", obj.name)
	case d.init != nil:
		check.errorf(at, "the //vare:extern variable %s has a value: the C header gives it", obj.name)
	case isValid(obj.typ) && !isCValue(obj.typ):
		check.errorf(at, "the //vare:extern variable %s has the type %s: a constant of C is a number or a pointer", obj.name, obj.typ)
	}
}
