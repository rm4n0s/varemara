package types

import (
	"slices"
)

// Methods of embedded fields (SPEC §24.3). The methods of a type that is
// embedded are methods of the outer type, with Go's rules: a search by depth
// for a name, in which the fields of a struct and the methods of a type with
// a name are looked at together; the nearest finds it, and two of one depth
// make a name that cannot be used. The method sets of S and *S follow from
// where a pointer stands on the way (a method with a pointer receiver is in
// the method set of S only when a pointer is followed to the embedded field).

// An embeddedType is a type that the search for a name looks into, with the
// path of fields that leads to it.
type embeddedType struct {
	typ       Type  // the type, without the pointer of an embedded *T
	holder    Type  // the type of the field as it was written, T or *T; the type searched for the first
	path      []int // the index of each field that was followed
	indirect  bool  // a pointer was followed on the way
	multiples bool  // the type is found by more than one path at this depth
}

// A memberHit is the result of a search for a field or a method.
type memberHit struct {
	field     *Var  // the field, or nil
	method    *Func // the method, or nil: of a type with a name, or of an interface
	path      []int // the index of each embedded field from the outermost struct; the field itself last for a field
	indirect  bool  // a pointer is followed on the way, the one of the type searched included
	holder    Type  // for a method: the type that has it, which is the type of the last embedded field in path, or the type searched
	ambiguous bool  // two members of one depth have the name: nothing else is set
}

// lookupMember looks for the field or the method name in the type typ, and
// in the types that it embeds, depth by depth (as Go does): the nearest finds
// it, and two of one depth make a name that cannot be used. typ is a type
// with a name, a struct, an interface, or a pointer to one that is no
// interface. With exact a name that is not exported counts only in the
// package pkg; without it every member of that name is one. resolve is
// called before the methods of a type with a name are read.
func lookupMember(typ Type, name string, pkg *Package, exact bool, resolve func(*Named)) memberHit {
	holder := typ
	indirect := false
	namedPtr := false
	switch t := typ.(type) {
	case *Pointer:
		if isInterface(t.base) {
			return memberHit{} // a pointer to an interface has no members
		}
		typ, indirect = t.base, true
	case *Named:
		// A type with a name that is a pointer to a struct has the fields
		// of the struct and no methods, those of the struct included.
		if p, ok := t.Underlying().(*Pointer); ok {
			if _, isStruct := p.base.Underlying().(*Struct); isStruct {
				typ, indirect, namedPtr = p.base, true, true
			}
		}
	}
	visible := func(exported bool, p *Package) bool { return !exact || exported || p == pkg }
	current := []embeddedType{{typ: typ, holder: holder, indirect: indirect}}
	seen := map[*Named]bool{}
	for len(current) > 0 {
		var next []embeddedType
		var hit memberHit
		found := false
		// collide reports that a second member has the name at this depth.
		collide := func(e embeddedType) bool { return found || e.multiples }
		for _, e := range current {
			if n, ok := e.typ.(*Named); ok {
				if seen[n] {
					continue // a struct that embeds itself through a pointer
				}
				seen[n] = true
				if resolve != nil {
					resolve(n)
				}
				here := false
				for _, m := range n.allMethods() {
					if m.name == name && visible(m.Exported(), m.pkg) {
						if collide(e) {
							return memberHit{ambiguous: true}
						}
						hit = memberHit{method: m, path: slices.Clone(e.path), indirect: e.indirect, holder: e.holder}
						found, here = true, true
						break
					}
				}
				if here {
					continue // the type has no field or interface method of that name
				}
			}
			switch u := e.typ.Underlying().(type) {
			case *Struct:
				for i, f := range u.fields {
					if f.name == name && visible(f.Exported(), f.pkg) {
						if collide(e) {
							return memberHit{ambiguous: true}
						}
						hit = memberHit{field: f, path: append(slices.Clone(e.path), i), indirect: e.indirect}
						found = true
						continue
					}
					if found || !f.embedded {
						continue
					}
					ft, viaPtr := f.typ, false
					if p, ok := ft.(*Pointer); ok {
						ft, viaPtr = p.base, true
					}
					// A type with a name has methods whatever it is made of
					// (an embedded number or slice type); one without a name
					// has fields or methods only as a struct or an interface.
					_, named := ft.(*Named)
					switch ft.Underlying().(type) {
					case *Struct, *Interface:
						named = true
					}
					if named {
						next = append(next, embeddedType{
							typ:       ft,
							holder:    f.typ,
							path:      append(slices.Clone(e.path), i),
							indirect:  e.indirect || viaPtr,
							multiples: e.multiples,
						})
					}
				}
			case *Interface:
				for _, m := range u.allMethods() {
					if m.name == name && visible(m.Exported(), m.pkg) {
						if collide(e) {
							return memberHit{ambiguous: true}
						}
						hit = memberHit{method: m, path: slices.Clone(e.path), indirect: e.indirect, holder: e.holder}
						found = true
						break
					}
				}
			}
		}
		if found {
			if namedPtr && hit.method != nil {
				return memberHit{}
			}
			return hit
		}
		current = consolidateMultiples(next)
	}
	return memberHit{}
}

// consolidateMultiples merges the entries of list that have the same type,
// and marks them: a member that such a type has is found twice.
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

// lookupField looks for the field name in the type typ and in the structs
// that it embeds. A method that is nearer than a field of that name hides
// it, as in Go: the result has no field then. With exact a name that is not
// exported counts only in the package that is being checked; without it
// every field of that name is one.
func (check *Checker) lookupField(typ Type, name string, exact bool) memberHit {
	hit := check.lookupMember(typ, name, exact)
	if hit.method != nil {
		return memberHit{}
	}
	return hit
}

// lookupMember is lookupMember for the checker: the methods of the package
// that is being checked are resolved before they are read, when one of them
// has the name.
func (check *Checker) lookupMember(typ Type, name string, exact bool) memberHit {
	return lookupMember(typ, name, check.pkg, exact, func(n *Named) {
		if n.obj.pkg == check.pkg && check.declaresMethod(name) {
			check.resolveMethods()
		}
	})
}

// declaresMethod reports whether a method of the package that is being
// checked has the name. The methods are known by name before they are
// resolved, so that a search for a field need not resolve any.
func (check *Checker) declaresMethod(name string) bool {
	if check.methodsResolved {
		return true
	}
	for _, m := range check.methodList {
		if m.name == name {
			return true
		}
	}
	return false
}

// A Promotion says how a type has a method: itself, or through the fields
// that it embeds (SPEC §24.3).
type Promotion struct {
	// Method is the method. It is a method of an interface when the last
	// embedded field is one.
	Method *Func
	// Path is the index of each embedded field, from the outermost struct
	// to the one that has the method. It is empty for a method of the type
	// itself.
	Path []int
	// Holder is the type that has the method: the type of the last embedded
	// field, T or *T, or the type itself.
	Holder Type
	// Indirect reports whether a pointer is followed on the way, the one
	// that the type may be included.
	Indirect bool
}

// LookupPromoted returns how the type t has the method m of an interface: its
// own, or one that an embedded field has (SPEC §24.3). t is a type with a
// name, a struct, or a pointer to one. It returns nil when t has no method
// that stands for m: none has its name, a field of that name is nearer, or two
// of one depth have the name. The type of the method is not compared, nor is
// the pointer receiver looked at.
func LookupPromoted(t Type, m *Func) *Promotion {
	p, _ := promotion(t, m)
	return p
}

// promotion is LookupPromoted, and says whether it found none because two
// methods or fields of one depth have the name.
func promotion(t Type, m *Func) (p *Promotion, ambiguous bool) {
	hit := lookupMember(t, m.name, m.pkg, true, nil)
	if hit.method == nil {
		return nil, hit.ambiguous
	}
	return &Promotion{Method: hit.method, Path: hit.path, Holder: hit.holder, Indirect: hit.indirect}, false
}

// LookupMethod returns the method of the type t that stands for the method
// m of an interface: the method with that name of t, or of a type that t
// embeds. It returns nil when there is none. The type of the method is not
// compared.
func LookupMethod(t Type, m *Func) *Func {
	if p := LookupPromoted(t, m); p != nil {
		return p.Method
	}
	return nil
}

// Holder returns the type that has the method that the selector names: the
// type of the expression before the period, or the type of the embedded
// field that has the method (SPEC §24.3). It is nil for a field.
func (s *Selection) Holder() Type {
	if s.method == nil {
		return nil
	}
	if s.holder != nil {
		return s.holder
	}
	return s.recv
}
