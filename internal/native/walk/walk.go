// Package walk has what the generators of the native backend (SPEC §16.4) know of
// a function before they write an instruction, and what does not depend on the
// processor: how a value is handled, which variables start as zero or are pointed
// to, how the frame grows, and the notes for a debugger.
package walk

import (
	"math"

	"github.com/rm4n0s/varemara/internal/lower"
)

// Symbols gives the number of every function, global and piece of data that
// the code names: what a Fixup refers to.
type Symbols interface {
	Symbol(x any) int32 // x is a *lower.Func, a *lower.Global, a *lower.Data or FeaturesFunc
}

// FeaturesFunc is the name of the function that returns what the processor has
// (lower.CPUFeatures). The program brings it with it when a function asks.
const FeaturesFunc = "vr_cpu_features"

// A Class says how a value is handled.
type Class uint8

// The classes.
const (
	ClassNone  Class = iota // it has no bytes: nothing is passed or stored
	ClassInt                // an integer, a truth value or a pointer, in the register for the value of an expression
	ClassFloat              // a float, in the one for floats
	ClassMem                // a struct or an array, handled by its address
)

// ClassOf returns the class of the values of the type, ClassNone for nil.
func ClassOf(t lower.Type) Class {
	switch t.(type) {
	case nil:
		return ClassNone
	case *lower.Int, *lower.Bool, *lower.Ptr, *lower.FuncPtr:
		return ClassInt
	case *lower.Float:
		return ClassFloat
	}
	if lower.Sizeof(t) == 0 {
		return ClassNone
	}
	return ClassMem
}

// Signed reports whether the type is an integer with a sign.
func Signed(t lower.Type) bool {
	i, ok := t.(*lower.Int)
	return ok && i.Signed
}

// Constant returns an integer, a truth value or a pointer as a register holds it:
// extended to 64 bits, with its sign when its type has one.
func Constant(c *lower.Const) int64 {
	if t, ok := c.Typ.(*lower.Int); ok && t.Bits < 64 {
		shift := 64 - uint(t.Bits)
		if t.Signed {
			return int64(c.Bits<<shift) >> shift
		}
		return int64(c.Bits << shift >> shift)
	}
	return int64(c.Bits)
}

// Keeps reports whether a value of the type from, in a register, is the same
// 64 bits as a value of the type to.
func Keeps(from, to lower.Type) bool {
	if ClassOf(from) != ClassInt || ClassOf(to) != ClassInt {
		return false
	}
	t, ok := to.(*lower.Int)
	if !ok || t.Bits == 64 {
		return true
	}
	f, ok := from.(*lower.Int)
	if !ok {
		_, isBool := from.(*lower.Bool)
		return isBool // a truth value is 0 or 1
	}
	if f.Signed == t.Signed {
		return f.Bits <= t.Bits
	}
	return !f.Signed && f.Bits < t.Bits
}

// FloatBits returns the bits of a float constant in memory.
func FloatBits(c *lower.Const) int64 {
	if c.Typ.(*lower.Float).Bits == 32 {
		return int64(math.Float32bits(float32(c.Float)))
	}
	return int64(math.Float64bits(c.Float))
}

// IsNear reports whether the parts at a fixed distance that the place p is
// made of lie near what it starts with, together.
func IsNear(p lower.Place) bool {
	for n := int64(0); n >= 0 && n <= Farthest; {
		switch q := p.(type) {
		case *lower.FieldOf:
			n += lower.Offsetof(q.X.Type().(*lower.Struct), q.Index)
			p = q.X
		case *lower.IndexOf:
			n += fixed(q, q.Index)
			p = q.X
		case *lower.VecElem:
			n += fixed(q, q.Index)
			p = q.X
		case *lower.Deref:
			a, ok := q.Ptr.(*lower.AddrOf)
			if !ok {
				return true
			}
			p = a.X
		default:
			return true
		}
	}
	return false
}

// fixed returns how far the place p, an element, lies behind the first one,
// when the index is a constant.
func fixed(p lower.Place, index lower.Expr) int64 {
	if c, ok := index.(*lower.Const); ok {
		return int64(c.Bits) * lower.Sizeof(p.Type())
	}
	return 0
}

// Farthest is the distance from a register or a symbol up to which it stands
// in the instruction. One has room for twice as much; the rest is for what
// lies behind the place.
const Farthest = 1 << 30

// LargeFrame is the construct that no stack has the room for.
const LargeFrame = "a function with more than 1 GB of variables"

// InFrame returns where a place of the frame ends when the frame
// has the given bytes already, and false when that is too far for an
// instruction.
func InFrame(frame int32, size, align int64) (int32, bool) {
	if size > Farthest || int64(frame)+size+align > Farthest {
		return frame, false
	}
	return int32((int64(frame) + size + align - 1) / align * align), true
}

// TagNativeNotYet is the tag of the error of a program that the native
// backend cannot build yet.
const TagNativeNotYet = "NativeNotYet"
