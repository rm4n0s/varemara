package types

import (
	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/token"
)

// Strings (SPEC §5): a string is a view of bytes that nothing changes.
// Its length, its bytes and its parts are read without copying anything;
// the rules for len, s[i] and s[a:b] stand with those of arrays and
// slices (builtins.go, index.go). Here are the two forms of range that
// are no array and no slice, and the two functions of the package unsafe
// that make a string from bytes and give its bytes back.

// rangeBasic returns the types of the two variables of "for k, v := range
// x" for an x of a basic type: a string gives the index of every
// character and the character, a rune decoded from UTF-8; an integer n
// gives the numbers from 0 to n-1, of the type of n, and has no second
// variable. For any other basic type it returns nil and nil.
func (check *Checker) rangeBasic(x *operand, s *ast.RangeStmt) (key, val Type) {
	u, _ := x.typ.Underlying().(*Basic)
	switch {
	case u == nil:
		return nil, nil
	case isString(u):
		return Typ[Int], runeType
	case isInteger(u):
		// A constant without a type takes the type of the variable that
		// the loop assigns to, and its default type otherwise: int, or
		// rune for a character (Go's rule).
		if isUntyped(x.typ) {
			target := Default(x.typ)
			if id, ok := unparenExpr(s.Key).(*ast.Ident); ok && s.Tok == token.Assign && id.Name != "_" {
				if v, ok := check.lookup(id).(*Var); ok && v.typ != nil && isInteger(v.typ) {
					target = v.typ
				}
			}
			check.convertUntyped(x, target)
		}
		if x.mode == invalid {
			return Typ[Invalid], Typ[Invalid]
		}
		if s.Value != nil {
			check.errorf(s.Value.Pos(), "range over %s permits only one iteration variable", x)
			return x.typ, Typ[Invalid]
		}
		return x.typ, Typ[Invalid]
	}
	return nil, nil
}

// unsafeString checks unsafe.String(p, n): p is a pointer to a byte and n
// an integer, and the result is the string of the n bytes at p. Nothing
// is copied, and nothing checks that the bytes are there and stay as
// they are (SPEC §14.4).
func (check *Checker) unsafeString(x *operand, e *ast.CallExpr) {
	var p, n operand
	check.expr(&p, e.Args[0])
	check.expr(&n, e.Args[1])
	if p.mode != invalid {
		check.assignment(&p, NewPointer(byteType), "argument to unsafe.String")
	}
	if n.mode != invalid && isUntyped(n.typ) {
		check.assignment(&n, Typ[Int], "argument to unsafe.String")
	}
	x.mode = invalid
	if p.mode == invalid || n.mode == invalid {
		return
	}
	if !isInteger(n.typ) {
		check.errorf(n.Pos(), invalidArg+"%s for unsafe.String: the number of bytes is an integer", &n)
		return
	}
	x.mode = value
	x.typ = Typ[String]
	x.val = nil
	x.expr = e
}

// unsafeStringData checks unsafe.StringData(s): the address of the first
// byte of the string s, which nothing may write to.
func (check *Checker) unsafeStringData(x *operand, e *ast.CallExpr) {
	var s operand
	check.expr(&s, e.Args[0])
	if s.mode != invalid {
		check.assignment(&s, Typ[String], "argument to unsafe.StringData")
	}
	x.mode = invalid
	if s.mode == invalid {
		return
	}
	x.mode = value
	x.typ = NewPointer(byteType)
	x.val = nil
	x.expr = e
}

// unsafeLoad checks unsafe.Load(p): the integer or the pointer at p, read
// with one instruction that no backend leaves out (SPEC §14.4).
func (check *Checker) unsafeLoad(x *operand, e *ast.CallExpr) {
	elem := check.registerAt(e.Args[0], "unsafe.Load")
	x.mode = invalid
	if elem == nil {
		return
	}
	x.mode = value
	x.typ = elem
	x.val = nil
	x.expr = e
}

// unsafeStore checks unsafe.Store(p, v), which writes as unsafeLoad reads.
func (check *Checker) unsafeStore(x *operand, e *ast.CallExpr) {
	elem := check.registerAt(e.Args[0], "unsafe.Store")
	var v operand
	check.expr(&v, e.Args[1])
	if elem != nil && v.mode != invalid {
		check.assignment(&v, elem, "argument to unsafe.Store")
	}
	x.mode = novalue
	x.expr = e
}

// registerAt checks the pointer p that the function fn reads or writes
// through, and returns the type of what it points to, or nil.
func (check *Checker) registerAt(e ast.Expr, fn string) Type {
	check.hasCall = true
	var p operand
	check.expr(&p, e)
	if p.mode == invalid {
		return nil
	}
	ptr, ok := p.typ.Underlying().(*Pointer)
	if !ok {
		check.errorf(p.Pos(), invalidArg+"%s for %s: it takes a pointer to an integer or to a pointer", &p, fn)
		return nil
	}
	switch u := ptr.Elem().Underlying().(type) {
	case *Pointer:
		return ptr.Elem()
	case *Basic:
		if isInteger(u) || u.Kind() == UnsafePointer {
			return ptr.Elem()
		}
	}
	check.errorf(p.Pos(), invalidArg+"%s for %s: one instruction reads or writes an integer or a pointer alone", &p, fn)
	return nil
}
