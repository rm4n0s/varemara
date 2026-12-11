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
			recv := sel.Recv()
			if p, ok := recv.Underlying().(*Pointer); ok {
				recv = p.base
			}
			if st, ok := recv.Underlying().(*Struct); ok && st.packed {
				return recv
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
	align := Alignof(T)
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
