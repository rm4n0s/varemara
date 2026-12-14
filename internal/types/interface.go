package types

import (
	"sort"

	"github.com/rm4n0s/varemara/internal/source"
)

// methodSet returns every method of the interface, those of the
// interfaces it embeds included, each once, sorted by name. It is the
// order of the methods in an Itab (SPEC §21). A name that is not exported
// is sorted with the path of its package in front.
func (i *Interface) methodSet() []*Func {
	list := i.allMethods()
	sort.Slice(list, func(a, b int) bool { return list[a].id() < list[b].id() })
	return list
}

// NumMethods returns the number of methods of the interface, those of the
// interfaces it embeds included.
func (i *Interface) NumMethods() int { return len(i.allMethods()) }

// Method returns the method with the index n among all methods of the
// interface, sorted by name: its place in an Itab (SPEC §21).
func (i *Interface) Method(n int) *Func { return i.methodSet()[n] }

// MethodIndex returns the place of the method m of the interface among
// all its methods sorted by name, or -1 when the interface has no such
// method.
func (i *Interface) MethodIndex(m *Func) int {
	for n, other := range i.methodSet() {
		if other.id() == m.id() {
			return n
		}
	}
	return -1
}

// Implements reports whether a value of type v can be put into the
// interface t (Go's rules): v has every method of t, with the same
// parameters and results, and with cant only where the method of t has
// it (SPEC §6). A type with a name has its
// methods with a value receiver; a pointer to it has all of them. The
// methods of the packages involved must be resolved, as they are once
// their packages are checked.
func Implements(v Type, t *Interface) bool {
	return missingMethod(v, t, nil) == ""
}

// missingMethod returns why the type v does not implement the interface
// t, naming the first method of t that v does not have as t wants it, or
// "" when v implements t. A method of an embedded field is one of v (SPEC
// §24.3): the nearest of the name, and with a pointer receiver only when v
// is a pointer or a pointer is embedded on the way. q writes the name of a
// type that a cause names.
func missingMethod(v Type, t *Interface, q Qualifier) string {
	methods := t.methodSet()
	if len(methods) == 0 {
		return ""
	}
	if vi, ok := v.Underlying().(*Interface); ok {
		have := map[string]*Func{}
		for _, f := range vi.allMethods() {
			have[f.id()] = f
		}
		for _, m := range methods {
			f := have[m.id()]
			if f == nil {
				return "missing method " + m.name
			}
			if cause := wrongMethod(f, m); cause != "" {
				return cause
			}
		}
		return ""
	}
	for _, m := range methods {
		p, ambiguous := promotion(v, m)
		if p == nil {
			if ambiguous {
				base := v
				if ptr, ok := v.(*Pointer); ok {
					base = ptr.base
				}
				return "ambiguous selector " + TypeString(base, q) + "." + m.name
			}
			return "missing method " + m.name
		}
		f := p.Method
		sig := f.Signature()
		if sig == nil {
			return "" // the declaration of the method has a mistake, which was reported
		}
		if _, held := p.Holder.Underlying().(*Interface); !held {
			if sig.recv == nil {
				return ""
			}
			if _, ptrRecv := sig.recv.typ.(*Pointer); ptrRecv && !p.Indirect {
				return "method " + m.name + " has pointer receiver"
			}
		}
		if cause := wrongMethod(f, m); cause != "" {
			return cause
		}
	}
	return ""
}

// wrongMethod returns why the method have cannot stand for the method
// want of an interface, or "" when it can: the two have the same
// parameters and results, and either both can fail or neither can, or
// only want can: a method that cannot fail does all that one which may
// fail promises (SPEC §6).
func wrongMethod(have, want *Func) string {
	h, w := have.Signature(), want.Signature()
	if h == nil || w == nil {
		return "" // reported where the method is declared
	}
	if Identical(h, w) {
		return ""
	}
	if h.cant != w.cant && Identical(h.params, w.params) && Identical(h.results, w.results) && h.variadic == w.variadic {
		if w.cant {
			return ""
		}
		return "method " + want.name + " can fail (cant) and the method of the interface cannot"
	}
	return "wrong type for method " + want.name + ": have " + signatureString(h) + ", want " + signatureString(w)
}

// signatureString writes a signature without its receiver.
func signatureString(sig *Signature) string {
	return TypeString(sig, nil)
}

// implements is Implements for the checker: the methods of the package
// that is being checked are resolved first. The cause names the two types
// and the method that is missing or wrong.
func (check *Checker) implements(v Type, t Type) (bool, string) {
	ti, _ := t.Underlying().(*Interface)
	if ti == nil {
		return false, ""
	}
	check.resolveMethods()
	cause := missingMethod(v, ti, check.qualifier)
	if cause == "" {
		return true, ""
	}
	return false, check.sprintf("%s does not implement %s (%s)", v, t, cause)
}

// interfaceMethods looks at the interfaces that the interface type ityp,
// written at pos, embeds: it reports an interface that embeds itself, and
// a method that it gets twice with different types.
func (check *Checker) interfaceMethods(ityp *Interface, pos source.Pos) {
	first := map[string]*Func{}
	var visit func(t *Interface, path []*Interface)
	visit = func(t *Interface, path []*Interface) {
		for _, p := range path {
			if p == t {
				if t == ityp {
					check.errorf(pos, "invalid recursive type: the interface embeds itself")
				}
				return
			}
		}
		path = append(path, t)
		for _, m := range t.methods {
			other := first[m.id()]
			switch {
			case other == nil:
				first[m.id()] = m
			case other != m && !Identical(other.typ, m.typ):
				check.errorf(pos, "duplicate method %s: the interface has it with two types through the interfaces it embeds (at %s and at %s)", m.name, check.posString(other.pos), check.posString(m.pos))
			}
		}
		for _, e := range t.embeddeds {
			if u, ok := e.Underlying().(*Interface); ok {
				visit(u, path)
			}
		}
	}
	visit(ityp, nil)
}

// returnedInterface reports a return statement that puts the value x, of
// the type from, into a result of the interface type to. An interface
// holds a pointer as it is, and a copy of any other value in a hidden
// variable of the function that makes the interface (SPEC P29): that
// variable is gone when the function returns, so the caller would get an
// interface that points to nothing.
func (check *Checker) returnedInterface(x *operand, from, to Type) {
	if from == nil || to == nil || !isValid(from) || !isInterface(to) || isInterface(from) {
		return
	}
	if b, ok := from.(*Basic); ok && b.kind == UntypedNil {
		return
	}
	if pointerShaped(from) {
		return
	}
	check.errorf(x.Pos(), "cannot return %s as %s: an interface holds a copy of such a value in a variable of this function, which is gone after the return (SPEC §5.1); return a pointer, or a value that is an interface already", x.expr, to)
}

// pointerShaped reports whether a value of type t is one pointer, which
// an interface holds as it is (SPEC §21).
func pointerShaped(t Type) bool {
	switch u := t.Underlying().(type) {
	case *Pointer, *Map:
		return true
	case *Basic:
		switch u.kind {
		case UnsafePointer, Error, Tag, Place:
			return true
		}
	}
	return false
}
