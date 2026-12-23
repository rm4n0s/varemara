package types

import "github.com/rm4n0s/varemara/internal/ast"

// Packed structs (SPEC §5): a struct with //vare:packed has no padding,
// so a field of it need not lie at a multiple of its alignment, and a
// pointer to such a field would be a pointer that no pointer may be. The
// program reads and assigns the field as it likes; what it cannot do is
// take its address, in any of the ways that the language has for that.

// packedIn returns the packed struct that the place e lies in, or nil. e
// lies in one when it is a field of it, or a field or an element of an
// array inside such a field: what a pointer or a slice in the struct
// leads to is somewhere else.
func (check *Checker) packedIn(e ast.Expr) Type {
	for {
		switch x := unparenExpr(e).(type) {
		case *ast.SelectorExpr:
			sel := check.info.Selections[x]
			if sel == nil || sel.Method() != nil || sel.Obj() == nil {
				return nil
			}
			// The field lies in the struct that has it, and in every struct
			// that has the embedded fields that lead to it, up to the last
			// pointer on the way: what lies behind a pointer is elsewhere.
			steps := sel.steps()
			for i := len(steps) - 1; i >= 0; i-- {
				if st, ok := steps[i].strct.Underlying().(*Struct); ok && st.packed {
					return steps[i].strct
				}
				if steps[i].viaPtr {
					break
				}
			}
			if sel.Indirect() {
				return nil
			}
			e = x.X
		case *ast.IndexExpr:
			tv, ok := check.info.Types[x.X]
			if !ok || tv.Type == nil {
				return nil
			}
			if _, isArray := tv.Type.Underlying().(*Array); !isArray {
				return nil
			}
			e = x.X
		default:
			return nil
		}
	}
}

// packedAddress reports whether an operation that needs the address of
// the place e, which holds a T, is refused because e lies in a packed
// struct, and writes the diagnostic then. what says the operation: "take
// the address of". A T that may lie anywhere (a byte, an array of bytes,
// another packed struct) is fine.
func (check *Checker) packedAddress(e ast.Expr, T Type, what string) bool {
	if T == nil || !isValid(T) {
		return false
	}
	align := check.conf.Sizes.Alignof(T)
	if align <= 1 {
		return false
	}
	owner := check.packedIn(e)
	if owner == nil {
		return false
	}
	check.errorf(e.Pos(), invalidOp+"cannot %s %s: it lies in the packed struct %s, where its address need not be a multiple of %d; copy it to a variable first",
		what, ExprString(e), owner, align)
	return true
}

// packedPromoted reports whether calling the method with a pointer receiver
// that the selection s names, which an embedded field has (SPEC §24.3),
// is refused because the field lies in a packed struct: the method is given
// the address of the field, which need not be a multiple of its alignment.
// A field that is a pointer is read, and needs no address.
func (check *Checker) packedPromoted(e *ast.SelectorExpr, s *Selection, name string) bool {
	if _, isPtr := s.holder.(*Pointer); isPtr || s.holder == nil || !isValid(s.holder) {
		return false
	}
	align := check.conf.Sizes.Alignof(s.holder)
	if align <= 1 {
		return false
	}
	steps := s.steps()
	var owner Type
	crossed := false
	for i := len(steps) - 1; i >= 0; i-- {
		if st, ok := steps[i].strct.Underlying().(*Struct); ok && st.packed {
			owner = steps[i].strct
			break
		}
		if steps[i].viaPtr {
			crossed = true // what lies behind a pointer is somewhere else
			break
		}
	}
	if owner == nil && !crossed {
		owner = check.packedIn(e.X)
	}
	if owner == nil {
		return false
	}
	place := ExprString(e.X)
	for _, step := range steps {
		place += "." + step.field.name
	}
	check.errorf(e.Pos(), invalidOp+"cannot call the pointer method %s on %s: it lies in the packed struct %s, where its address need not be a multiple of %d; copy it to a variable first",
		name, place, owner, align)
	return true
}
