package types

import (
	"strings"

	"github.com/rm4n0s/varemara/internal/ast"
)

// Check the resolved type, so an import alias works and a local type
// with the same spelling does not. Leave file I/O to the loader.
func (check *Checker) embedDeclarations() {
	for _, file := range check.files {
		for _, decl := range file.Decls {
			g, ok := decl.(*ast.GenDecl)
			if !ok {
				continue
			}
			first := directive(g.Directives, "embed")
			if first == nil || len(g.Specs) != 1 {
				continue
			}
			spec, ok := g.Specs[0].(*ast.ValueSpec)
			if !ok || len(spec.Names) != 1 || spec.Names[0].Name == "_" || spec.Type == nil || len(spec.Values) != 0 || directive(g.Directives, "extern") != nil {
				check.errorf(first.Pos(), "//vare:embed requires one package variable without an initializer")
				continue
			}
			obj, ok := check.info.Defs[spec.Names[0]].(*Var)
			if !ok {
				continue
			}
			text := obj.Type() == Type(Typ[String])
			named, ok := obj.Type().(*Named)
			if !text && (!ok || named.obj.name != "FS" || named.obj.pkg == nil || !named.obj.pkg.std || named.obj.pkg.path != "embed") {
				check.errorf(first.Pos(), "//vare:embed requires string or embed.FS")
				continue
			}
			valid := true
			seen := make(map[string]bool)
			for _, d := range g.Directives {
				if d.Name != "embed" {
					continue
				}
				if !validEmbedPath(d.Args) {
					check.errorf(d.Pos(), "invalid //vare:embed path %q", d.Args)
					valid = false
					continue
				}
				if seen[d.Args] {
					check.errorf(d.Pos(), "duplicate //vare:embed path %q", d.Args)
					valid = false
				} else if text && d != first {
					check.errorf(d.Pos(), "//vare:embed on string requires one path")
					valid = false
				}
				seen[d.Args] = true
			}
			if valid {
				check.info.Embeds = append(check.info.Embeds, g)
			}
		}
	}
}

func validEmbedPath(path string) bool {
	if strings.ContainsAny(path, "\\\x00") || len(path) >= 2 && path[1] == ':' {
		return false
	}
	for {
		part, rest, more := strings.Cut(path, "/")
		if part == "" || part == "." || part == ".." {
			return false
		}
		if !more {
			return true
		}
		path = rest
	}
}
