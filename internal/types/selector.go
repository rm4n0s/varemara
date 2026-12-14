package types

import (
	"github.com/rm4n0s/varemara/internal/ast"
)

// A Selection describes a selector expression "x.f" that names a field
// or a method.
type Selection struct {
	recv     Type  // the type of x
	obj      *Var  // the field, or nil
	index    int   // its index in its own struct
	path     []int // the index of each field that the selector goes through, the field itself last
	method   *Func // the method, or nil
	indirect bool  // x is a pointer to the struct, or to the type that has the method; for a field: a pointer is followed on the way
	expr     bool  // x is a type: "T.m", the method as a function that takes its receiver first
}

// Recv returns the type of the expression before the period.
func (s *Selection) Recv() Type { return s.recv }

// Obj returns the field that the selector names, or nil when it names a
// method.
func (s *Selection) Obj() *Var { return s.obj }

// Method returns the method that the selector names, or nil when it names
// a field.
func (s *Selection) Method() *Func { return s.method }

// MethodExpr reports whether the selector is "T.m" with a type T: the
// method as a function whose first parameter is the receiver. Recv is
// then T.
func (s *Selection) MethodExpr() bool { return s.expr }

// Index returns the index of the field in its own struct: the struct that
// the expression before the period is, or that an embedded field of it is
// (Path).
func (s *Selection) Index() int { return s.index }

// Path returns, for a field, the index of each field that the selector goes
// through: the one of the struct that the expression before the period is
// (or points to) first, and the field that the selector names last. A field
// of an embedded struct (SPEC §24.3) has a path of more than one index. It
// is nil for a method.
func (s *Selection) Path() []int { return s.path }

// Indirect reports whether the selector follows a pointer: the expression
// before the period is a pointer to the struct or to the type with the
// method, and for a field also an embedded field that is a pointer on the
// path.
func (s *Selection) Indirect() bool { return s.indirect }

// selector checks "x.f".
func (check *Checker) selector(x *operand, e *ast.SelectorExpr) {
	// What stands before the period may be something that is not a value.
	switch lhs := e.X.(type) {
	case *ast.ContextExpr:
		check.contextField(x, e)
		return
	case *ast.Ident:
		if pn, isPkg := check.lookup(lhs).(*PkgName); isPkg {
			check.recordUse(lhs, pn)
			check.qualified(x, e, pn)
			return
		}
	}

	// "F.Tag": a tag of a function or of a method, by its full name
	// (SPEC §9.2).
	if check.tagSelector(x, e) {
		return
	}

	check.exprOrType(x, e.X)
	switch x.mode {
	case invalid:
		return
	case typexpr:
		check.methodExpr(x, e)
		return
	case builtin:
		check.errorf(e.Pos(), "%s must be called", x)
		x.mode = invalid
		return
	}

	sel := e.Sel.Name
	if sel == "_" {
		check.errorf(e.Sel.Pos(), "cannot refer to blank field or method")
		x.mode = invalid
		return
	}

	if t := pointedVector(x.typ); t != nil {
		check.vectorSelector(x, e, t)
		return
	}

	// A field of a struct, of the struct a pointer points to, or of a struct
	// that it embeds (SPEC §24.3); a name that is not exported counts as the
	// name of the package that has it.
	hit := check.lookupField(x.typ, sel, true)
	if hit.field == nil && !hit.ambiguous {
		hit = check.lookupField(x.typ, sel, false)
	}
	if hit.ambiguous {
		check.errorf(e.Sel.Pos(), "ambiguous selector %s.%s", e.X, sel)
		x.mode = invalid
		return
	}
	if f := hit.field; f != nil {
		// A method of the type itself is nearer than a field of a struct
		// that it embeds.
		if len(hit.path) > 1 {
			if m, viaPointer := check.lookupMethod(x.typ, sel, e.Sel.Pos()); m != nil {
				check.methodSelector(x, e, m, viaPointer)
				return
			}
		}
		if check.hidden(f) {
			check.errorf(e.Sel.Pos(), "%s.%s undefined (cannot refer to unexported field %s)", e.X, sel, sel)
			x.mode = invalid
			return
		}
		check.recordUse(e.Sel, f)
		check.info.Selections[e] = &Selection{recv: x.typ, obj: f, index: hit.path[len(hit.path)-1], path: hit.path, indirect: hit.indirect}
		// A field has an address when its struct has one, and always
		// behind a pointer.
		if hit.indirect {
			x.mode = variable
		} else if x.mode != variable {
			x.mode = value
		}
		x.typ = f.typ
		return
	}
	indirect := false
	if p, ok := x.typ.Underlying().(*Pointer); ok {
		if _, isStruct := p.base.Underlying().(*Struct); isStruct {
			indirect = true
		}
	}

	if x.isNil() {
		check.errorf(e.Sel.Pos(), "invalid operation: nil has no field or method %s", sel)
		x.mode = invalid
		return
	}

	// The type was reported where it was written.
	base := x.typ
	for {
		p, ok := base.Underlying().(*Pointer)
		if !ok {
			break
		}
		base = p.base
	}
	if !isValid(base) {
		x.mode = invalid
		return
	}

	// A method of an interface: one of its own, or of an interface that
	// it embeds.
	if it, isInterface := x.typ.Underlying().(*Interface); isInterface {
		for _, m := range it.allMethods() {
			if m.name != sel {
				continue
			}
			if m.pkg != check.pkg && !m.Exported() {
				check.errorf(e.Sel.Pos(), "%s.%s undefined (cannot refer to unexported method %s)", e.X, sel, sel)
				x.mode = invalid
				return
			}
			check.recordUse(e.Sel, m)
			if m.Signature() == nil {
				x.mode = invalid // the declaration of the method has a mistake
				return
			}
			check.info.Selections[e] = &Selection{recv: x.typ, method: m}
			x.mode = value
			x.typ = m.typ
			x.val = nil
			return
		}
		check.errorf(e.Sel.Pos(), "%s.%s undefined (type %s has no method %s)", e.X, sel, x.typ, sel)
		x.mode = invalid
		return
	}

	// A method of the type, or of the type a pointer points to.
	if m, viaPointer := check.lookupMethod(x.typ, sel, e.Sel.Pos()); m != nil {
		check.methodSelector(x, e, m, viaPointer)
		return
	}
	// The members of a tag (SPEC §9.3). A tag of an interface method
	// has none: it is no value.
	if check.noIfaceTag(x) {
		return
	}
	if b, ok := x.typ.Underlying().(*Basic); ok && b.kind == Tag && check.tagMember(x, sel) {
		return
	}
	// What an error holds (SPEC §9.3) is read from step 7.4 on.
	if b, ok := x.typ.Underlying().(*Basic); ok && b.kind == Error && check.errorMember(x, sel) {
		return
	}
	what := "field or method"
	why := ""
	if p, isPtr := x.typ.Underlying().(*Pointer); isPtr && !indirect {
		if pp, ok := p.base.Underlying().(*Pointer); ok {
			if _, isStruct := pp.base.Underlying().(*Struct); isStruct {
				why = ": a pointer to a pointer is not followed"
			}
		}
		if isInterface(p.base) {
			why = ": a pointer to an interface is not followed"
		}
	}
	check.errorf(e.Sel.Pos(), "%s.%s undefined (type %s has no %s %s%s)", e.X, sel, x.typ, what, sel, why)
	x.mode = invalid
}
