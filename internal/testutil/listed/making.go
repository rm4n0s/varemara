// Package listed has functions of the lowered form (docs/qualification/LOWERED.md) that the
// tests of the native backends write as machine code and compare with a golden file. They
// have every operation in many shapes, with operands in every place where one can stand, and
// know nothing of a processor.
package listed

import (
	"fmt"

	"github.com/rm4n0s/varemara/internal/lower"
)

// A Making is a function of the lowered form that a test puts together. Its first
// parameter is the context.
type Making struct {
	*lower.Func
	params, locals int
}

// New returns a function without results, parameters but the context, and statements.
func New(name string) *Making {
	m := &Making{Func: &lower.Func{Symbol: name, Name: "main." + name, HasBody: true}}
	m.Param(lower.ContextPtr)
	return m
}

// Param adds a parameter.
func (m *Making) Param(t lower.Type) *lower.LocalRef {
	m.params++
	l := &lower.Local{Name: fmt.Sprintf("p%d", m.params), Type: t}
	m.Params = append(m.Params, l)
	return &lower.LocalRef{Local: l}
}

// Local adds a variable of the function.
func (m *Making) Local(t lower.Type) *lower.LocalRef {
	m.locals++
	l := &lower.Local{Name: fmt.Sprintf("l%d", m.locals), Type: t}
	m.Locals = append(m.Locals, l)
	return &lower.LocalRef{Local: l}
}

// Add adds statements.
func (m *Making) Add(s ...lower.Stmt) { m.Body = append(m.Body, s...) }

// Set adds an assignment.
func (m *Making) Set(dst lower.Place, x lower.Expr) { m.Add(&lower.Assign{Dst: dst, Src: x}) }

// Context is the context that the function was given.
func (m *Making) Context() lower.Expr { return Get(&lower.LocalRef{Local: m.Params[0]}) }

// Get is the value in a place.
func Get(p lower.Place) lower.Expr { return &lower.Load{X: p} }

// Behind is the place that a pointer in p leads to: one that needs a register.
func Behind(p lower.Place) lower.Place { return &lower.Deref{Ptr: Get(p)} }

// Pointer is the type of a pointer.
func Pointer(t lower.Type) lower.Type { return &lower.Ptr{Elem: t} }

// Bin is an operation on two values.
func Bin(op lower.Op, x, y lower.Expr) lower.Expr {
	return &lower.Binary{Op: op, X: x, Y: y}
}

// Int is a type of integers.
func Int(signed bool, bits int) *lower.Int { return &lower.Int{Bits: bits, Signed: signed} }

// Num is a number as a constant.
func Num(t lower.Type, v int64) lower.Expr { return &lower.Const{Typ: t, Bits: uint64(v)} }

// Far is a place that takes every register: an element of an array behind a pointer,
// with an index that is worked out.
func Far(list, i lower.Place) lower.Place {
	return &lower.IndexOf{X: Behind(list), Index: Bin(lower.Add, Get(i), Num(lower.Int64Type, 1))}
}

var allInts = []*lower.Int{Int(true, 8), Int(false, 8), Int(true, 16), Int(false, 16), Int(true, 32), Int(false, 32), Int(true, 64), Int(false, 64)}
