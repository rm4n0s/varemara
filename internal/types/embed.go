package types

import (
	"slices"

	"github.com/rm4n0s/varemara/internal/ast"
)

// Embedded fields (SPEC §24.3). A field without a name has the name of its
// type, and the fields of an embedded struct are fields of the outer struct
// too: "x.f" is found by depth, the field of the struct itself first, then
// those of the structs it embeds, and so on. The step that adds the methods
// of an embedded type (38.2) looks along the same paths.

// embeddedName returns the identifier that names the field written as the
// type e without a name: T for "T", "*T", "pkg.T" and "T[A]". It returns
// nil for a type that no field can be written as, which the parser has
// reported.
func embeddedName(e ast.Expr) *ast.Ident {
	for {
		switch x := e.(type) {
		case *ast.Ident:
			return x
		case *ast.StarExpr:
			e = x.X
		case *ast.SelectorExpr:
			return x.Sel
		case *ast.IndexExpr:
			e = x.X
		default:
			return nil
		}
	}
}

// embeddedTypeParam reports whether the type e written for an embedded
// field is the name of a type parameter, or a pointer to one. A generic type
// is made again for each list of type arguments, with every type parameter
// as another name of its type argument, so what is looked at is the name.
func (check *Checker) embeddedTypeParam(e ast.Expr) bool {
	if star, ok := e.(*ast.StarExpr); ok {
		e = star.X
	}
	id, ok := e.(*ast.Ident)
	if !ok {
		return false
	}
	tn, ok := check.lookup(id).(*TypeName)
	return ok && tn.tparam
}

// embeddedField makes the field that the type e, written without a name,
// stands for, and checks what may stand there: the name of a type that is
// no pointer, no type parameter, or a pointer to one that is no pointer and
// no interface. It returns nil when e is no type name.
func (check *Checker) embeddedField(e ast.Expr, typ Type) *Var {
	name := embeddedName(e)
	if name == nil {
		return nil
	}
	fld := NewEmbeddedField(name.Pos(), check.pkg, name.Name, typ)
	if check.embeddedTypeParam(e) {
		check.errorf(e.Pos(), "embedded field type cannot be a (pointer to a) type parameter")
		return fld
	}
	// The type may be one that is being declared: looked at later.
	check.later(func() {
		base, isPtr := typ, false
		if p, ok := typ.(*Pointer); ok {
			base, isPtr = p.base, true
		}
		if !isValid(base) {
			return
		}
		switch u := base.Underlying().(type) {
		case *Basic:
			if u.kind == UnsafePointer {
				check.errorf(e.Pos(), "embedded field type cannot be unsafe.Pointer")
			}
		case *Pointer:
			check.errorf(e.Pos(), "embedded field type cannot be a pointer")
		case *Interface:
			if isPtr {
				check.errorf(e.Pos(), "embedded field type cannot be a pointer to an interface")
			}
		}
	})
	return fld
}

// An embeddedType is a struct type that the search of a field looks into,
// with the path of fields that leads to it.
type embeddedType struct {
	typ       Type
	path      []int // the index of each field that was followed
	indirect  bool  // a pointer was followed on the way
	multiples bool  // the type is found by more than one path at this depth
}

// A fieldHit is the result of a search for a field.
type fieldHit struct {
	field     *Var
	path      []int // the index of each field from the outermost struct to field
	indirect  bool  // a pointer is followed on the way, the first one too
	ambiguous bool  // two fields of one depth have the name: field is nil
}

// lookupField looks for the field name in the struct that typ is, or that
// typ points to, and in the structs that it embeds, depth by depth (as Go
// does): the nearest field wins, and two of one depth make a name that
// cannot be used. With exact a name that is not exported counts only in the
// package that is being checked; without it every field of that name is
// one.
func (check *Checker) lookupField(typ Type, name string, exact bool) fieldHit {
	indirect := false
	if p, ok := typ.Underlying().(*Pointer); ok {
		if _, isStruct := p.base.Underlying().(*Struct); isStruct {
			typ, indirect = p.base, true
		}
	}
	current := []embeddedType{{typ: typ, indirect: indirect}}
	seen := map[*Named]bool{}
	for len(current) > 0 {
		var next []embeddedType
		var hit fieldHit
		for _, e := range current {
			if n, ok := e.typ.(*Named); ok {
				if seen[n] {
					continue // a struct that embeds itself through a pointer
				}
				seen[n] = true
			}
			st, ok := e.typ.Underlying().(*Struct)
			if !ok {
				continue
			}
			for i, f := range st.fields {
				if f.name == name && (!exact || f.Exported() || f.pkg == check.pkg) {
					if hit.field != nil || e.multiples {
						return fieldHit{ambiguous: true}
					}
					hit = fieldHit{field: f, path: append(slices.Clone(e.path), i), indirect: e.indirect}
					continue
				}
				if hit.field != nil || !f.embedded {
					continue
				}
				ft, viaPtr := f.typ, false
				if p, ok := ft.(*Pointer); ok {
					ft, viaPtr = p.base, true
				}
				if _, isStruct := ft.Underlying().(*Struct); isStruct {
					next = append(next, embeddedType{
						typ:       ft,
						path:      append(slices.Clone(e.path), i),
						indirect:  e.indirect || viaPtr,
						multiples: e.multiples,
					})
				}
			}
		}
		if hit.field != nil {
			return hit
		}
		current = consolidateMultiples(next)
	}
	return fieldHit{}
}

// consolidateMultiples merges the entries of list that have the same type,
// and marks them: a field that such a type has is found twice.
func consolidateMultiples(list []embeddedType) []embeddedType {
	if len(list) <= 1 {
		return list
	}
	out := make([]embeddedType, 0, len(list))
	for _, e := range list {
		if i := slices.IndexFunc(out, func(o embeddedType) bool { return Identical(o.typ, e.typ) }); i >= 0 {
			out[i].multiples = true
			continue
		}
		out = append(out, e)
	}
	return out
}

// A pathStep is one field that a selection goes through.
type pathStep struct {
	strct    Type // the struct that has the field
	field    *Var
	viaPtr   bool // the struct is reached through a pointer
	fieldIdx int
}

// steps returns the fields that the selection goes through, the one of the
// outermost struct first, with the structs that have them. It is empty for
// a method.
func (s *Selection) steps() []pathStep {
	if s.obj == nil {
		return nil
	}
	t := s.recv
	viaPtr := false
	if p, ok := t.Underlying().(*Pointer); ok {
		if _, isStruct := p.base.Underlying().(*Struct); isStruct {
			t, viaPtr = p.base, true
		}
	}
	steps := make([]pathStep, 0, len(s.path))
	for _, i := range s.path {
		st, ok := t.Underlying().(*Struct)
		if !ok {
			return nil
		}
		f := st.fields[i]
		steps = append(steps, pathStep{strct: t, field: f, viaPtr: viaPtr, fieldIdx: i})
		t, viaPtr = f.typ, false
		if p, ok := t.(*Pointer); ok {
			t, viaPtr = p.base, true
		}
	}
	return steps
}

// promotedName writes the path of a field that a search found in the struct
// typ as the program has to write it: the names of the embedded fields and
// the field, "Counter.n".
func (check *Checker) promotedName(typ Type, hit fieldHit) string {
	sel := &Selection{recv: typ, obj: hit.field, path: hit.path}
	var name string
	for i, step := range sel.steps() {
		if i > 0 {
			name += "."
		}
		name += step.field.name
	}
	return name
}
