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
				if m.Exported() && !seen[m.name] {
					seen[m.name] = true
					names = append(names, m)
				}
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
				if m.Exported() && !seen[m.name] {
					seen[m.name] = true
					names = append(names, m)
				}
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
	sort.Slice(list, func(a, b int) bool { return list[a].Method.name < list[b].Method.name })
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
