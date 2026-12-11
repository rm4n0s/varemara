package types

import (
	"github.com/rm4n0s/varemara/internal/ast"
)

// A Selection describes a selector expression "x.f" that names a field.
type Selection struct {
	recv     Type // the type of x
	obj      *Var // the field
	index    int  // its index in the struct
	indirect bool // x is a pointer to the struct
}

// Recv returns the type of the expression before the period.
func (s *Selection) Recv() Type { return s.recv }

// Obj returns the field that the selector names.
func (s *Selection) Obj() *Var { return s.obj }

// Index returns the index of the field in its struct.
func (s *Selection) Index() int { return s.index }

// Indirect reports whether the expression before the period is a pointer
// to the struct, which the selector follows.
func (s *Selection) Indirect() bool { return s.indirect }

// selector checks "x.f".
func (check *Checker) selector(x *operand, e *ast.SelectorExpr) {
	// What stands before the period may be something that is not a value.
	switch lhs := e.X.(type) {
	case *ast.ContextExpr:
		check.notYet(e.Pos(), "context", "5.1")
		x.mode = invalid
		return
	case *ast.Ident:
		if pn, isPkg := check.lookup(lhs).(*PkgName); isPkg {
			check.recordUse(lhs, pn)
			check.qualified(x, e, pn)
			return
		}
	}

	check.exprOrType(x, e.X)
	switch x.mode {
	case invalid:
		return
	case typexpr:
		check.notYet(e.Pos(), "a method of a type as a value", "4.5")
		x.mode = invalid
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

	// A field of a struct, or of the struct a pointer points to.
	typ := x.typ
	indirect := false
	if p, ok := typ.Underlying().(*Pointer); ok {
		if _, isStruct := p.base.Underlying().(*Struct); isStruct {
			typ = p.base
			indirect = true
		}
	}
	if s, ok := typ.Underlying().(*Struct); ok {
		for i, f := range s.fields {
			if f.name != sel {
				continue
			}
			if check.hidden(f) {
				check.errorf(e.Sel.Pos(), "%s.%s undefined (cannot refer to unexported field %s)", e.X, sel, sel)
				x.mode = invalid
				return
			}
			check.recordUse(e.Sel, f)
			check.info.Selections[e] = &Selection{recv: x.typ, obj: f, index: i, indirect: indirect}
			// A field has an address when its struct has one, and always
			// behind a pointer.
			if indirect {
				x.mode = variable
			} else if x.mode != variable {
				x.mode = value
			}
			x.typ = f.typ
			return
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

	// Methods come in steps 4.1 and 4.2. Until then a method that the
	// package declares is said to wait, and any other name that is no
	// field is reported as missing.
	if _, isInterface := x.typ.Underlying().(*Interface); isInterface {
		check.notYet(e.Sel.Pos(), "a method of an interface", "4.2")
		x.mode = invalid
		return
	}
	recv := x.typ
	if p, ok := recv.(*Pointer); ok {
		recv = p.base
	}
	if named, ok := recv.(*Named); ok && check.methods[named.obj.name+"."+sel] {
		check.notYet(e.Sel.Pos(), "a method", "4.1")
		x.mode = invalid
		return
	}
	what := "field or method"
	why := ""
	if _, isPtr := x.typ.Underlying().(*Pointer); isPtr && !indirect {
		if pp, ok := x.typ.Underlying().(*Pointer).base.Underlying().(*Pointer); ok {
			if _, isStruct := pp.base.Underlying().(*Struct); isStruct {
				why = ": a pointer to a pointer is not followed"
			}
		}
	}
	check.errorf(e.Sel.Pos(), "%s.%s undefined (type %s has no %s %s%s)", e.X, sel, x.typ, what, sel, why)
	x.mode = invalid
}
