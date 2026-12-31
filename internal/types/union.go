package types

import (
	"strings"

	"github.com/rm4n0s/varemara/internal/ast"
)

// unionDecl marks a struct definition as a union and records its header binding.
func (check *Checker) unionDecl(obj *TypeName, rhs Type, dir *ast.Directive, packed bool) {
	st, ok := rhs.(*Struct)
	if !ok {
		if isValid(rhs) {
			check.errorf(obj.Pos(), "//vare:union is for a struct type")
		}
		return
	}
	st.union = true
	if packed {
		check.errorf(obj.Pos(), "//vare:union cannot be combined with //vare:packed")
	}
	if st.NumFields() == 0 {
		check.errorf(obj.Pos(), "a union must have at least one field")
	}
	for _, field := range st.fields {
		if field.embedded || field.name == "_" {
			check.errorf(field.Pos(), "a union field needs a name")
		} else if !unionMember(field.typ, nil) {
			check.errorf(field.Pos(), "a union field needs a C-compatible type of nonzero size")
		}
	}
	hasHeader := obj.Parent() == check.pkg.Scope() && len(check.pkg.includes) != 0
	if dir.Args == "" {
		if hasHeader {
			obj.unionCType = obj.Name()
			if !isCName(obj.unionCType) {
				check.errorf(obj.Pos(), "//vare:union needs a C type name for the header")
			}
		}
		return
	}
	if !hasHeader {
		check.errorf(obj.Pos(), "a C type name on //vare:union needs a package-level type and //vare:include")
		return
	}
	words := strings.Fields(dir.Args)
	switch {
	case len(words) == 1 && isCName(words[0]):
		obj.unionCType = words[0]
	case len(words) == 2 && words[0] == "union" && isCName(words[1]):
		obj.unionCType = "union " + words[1]
	default:
		check.errorf(obj.Pos(), "//vare:union takes a C typedef name or union followed by a tag")
	}
}

// unionMember permits C scalars and aggregates composed of them. Recursive
// types reached by value are diagnosed by the ordinary type checker.
func unionMember(t Type, parents []Type) bool {
	t = t.Underlying()
	for _, parent := range parents {
		if parent == t {
			return true
		}
	}
	switch t := t.(type) {
	case *Basic:
		return t.kind == Invalid || t.kind == Bool || isCValue(t)
	case *Pointer:
		return true
	case *Array:
		return t.len > 0 && unionMember(t.elem, append(parents, t))
	case *Struct:
		parents = append(parents, t)
		for _, field := range t.fields {
			if !unionMember(field.typ, parents) {
				return false
			}
		}
		return len(t.fields) != 0
	}
	return false
}
