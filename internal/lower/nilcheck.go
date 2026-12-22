package lower

// The check of a pointer that the program follows (SPEC §22.8, SP-10). With
// Options.NilChecks a NilCheck stands in front of every place where a pointer of the
// source is followed, written out or not: *p, p.f, p[i] and p[a:b] for a pointer to
// an array, a range over one that reads elements, a method with a value receiver that
// is called through a pointer, a field that an embedded pointer leads to, an atomic
// operation, and unsafe.Load and unsafe.Store. A method with a pointer receiver that
// is called on a pointer follows nothing yet: what the method does with it is checked
// there.
//
// The pointers that the lowering makes itself (to the context, to the variables of a
// function literal, to the copy in an interface) are not nil and have no check.

// follow returns the pointer ptr, which what comes next follows, after the check
// that it is not nil. A pointer that is written right there as &x needs none.
func (l *lowerer) follow(ptr Expr) Expr {
	if !l.opts.NilChecks {
		return ptr
	}
	if _, taken := ptr.(*AddrOf); taken {
		return ptr
	}
	ptr = l.reuse(ptr)
	l.emit(&NilCheck{At: l.pos, Ptr: ptr})
	return ptr
}
