package types

import (
	"sort"

	"github.com/rm4n0s/varemara/internal/source"
)

// What a description of a type tells reflect (SPEC §21, §24.6): the
// methods that a type has, with the types they have as functions.

// ExportedMethods returns the methods that a value of the type t has and
// that a package may name, each with how t has it (SPEC §24.3): its own,
// or one of a type that it embeds; sorted by name. They are the method
// set of Go's reflect: a type with a name has the methods with a value
// receiver, and a pointer to it, or a struct that embeds a pointer, has
// all of them. A name that two embedded fields of one depth both have is
// no method, and nor is one that a field of the struct hides.
//
// t is a type with a name, a struct, or a pointer to one that is no
// interface; any other type has none. The methods of the packages
// involved must be resolved, as they are once their packages are checked.
func ExportedMethods(t Type) []*Promotion {
	return methodSet(t, false)
}

// MethodSet is ExportedMethods with the methods that are not exported
// behind the others, each part sorted by name: Go's reflect keeps them for
// Implements, which asks whether a type has the methods of an interface
// with one that is not exported, which only a type of the package of the
// interface has (step 40.2). Two methods with one name that two packages
// declare are two.
func MethodSet(t Type) []*Promotion {
	return methodSet(t, true)
}

// methodSet is the work of ExportedMethods and of MethodSet.
func methodSet(t Type, all bool) []*Promotion {
	base := t
	if p, ok := t.(*Pointer); ok {
		base = p.base
	}
	switch base.(type) {
	case *Named, *Struct:
	default:
		return nil
	}
	if _, isInterface := base.Underlying().(*Interface); isInterface {
		return nil
	}
	// The names of the methods that the type, or a type that it
	// embeds, declares.
	var names []*Func
	seen := map[string]bool{}
	visited := map[Type]bool{}
	take := func(m *Func) {
		if (m.Exported() || all) && !seen[m.id()] {
			seen[m.id()] = true
			names = append(names, m)
		}
	}
	var visit func(Type)
	visit = func(t Type) {
		if p, ok := t.(*Pointer); ok {
			t = p.base
		}
		if visited[t] {
			return
		}
		visited[t] = true
		if n, ok := t.(*Named); ok {
			for _, m := range n.allMethods() {
				take(m)
			}
		}
		switch u := t.Underlying().(type) {
		case *Struct:
			for _, f := range u.fields {
				if f.embedded {
					visit(f.typ)
				}
			}
		case *Interface:
			for _, m := range u.allMethods() {
				take(m)
			}
		}
	}
	visit(base)
	var list []*Promotion
	for _, m := range names {
		p, _ := promotion(t, m)
		if p == nil || p.Method.Signature() == nil {
			continue
		}
		if _, held := p.Holder.Underlying().(*Interface); !held {
			// A method with a pointer receiver belongs to the method set
			// of a type that is reached through a pointer only.
			if recv := p.Method.Signature().recv; recv == nil {
				continue
			} else if _, ptrRecv := recv.typ.(*Pointer); ptrRecv && !p.Indirect {
				continue
			}
		}
		list = append(list, p)
	}
	sort.Slice(list, func(a, b int) bool {
		x, y := list[a].Method, list[b].Method
		if x.Exported() != y.Exported() {
			return x.Exported()
		}
		if x.name != y.name {
			return x.name < y.name
		}
		return pkgPath(x.pkg) < pkgPath(y.pkg)
	})
	return list
}

// WithReceiver returns the type of the function that the method of s is
// when its receiver is the first parameter: the same parameters behind
// recv, the same results, and the same variadic and cant. It is the type
// that reflect gives a method that is asked from its type (SPEC §24.6).
func (s *Signature) WithReceiver(recv Type) *Signature {
	vars := []*Var{NewParam(source.NoPos, nil, "", recv)}
	if s.params != nil {
		vars = append(vars, s.params.vars...)
	}
	out := *s
	out.recv = nil
	out.params = NewTuple(vars...)
	out.scope = nil
	out.own = nil
	return &out
}

// WithoutReceiver returns the type of the function that the method of s is
// when it is called through a value that has it (reflect.Value.Method): the
// same parameters, results, variadic and cant, and no receiver.
func (s *Signature) WithoutReceiver() *Signature {
	out := *s
	out.recv = nil
	out.scope = nil
	out.own = nil
	return &out
}

// pkgPath is the import path of a package, empty for none.
func pkgPath(p *Package) string {
	if p == nil {
		return ""
	}
	return p.Path()
}
