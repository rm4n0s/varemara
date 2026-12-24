package meaning

import (
	"math"

	"github.com/rm4n0s/varemara/check/lowered"
	"github.com/rm4n0s/varemara/check/x86"
)

// bitsAndRoots is an operation on one value that is no sign and no turning of
// bits.
func (m *Meaning) bitsAndRoots(word string, x *x86.Term) *x86.Term {
	t := m.T
	isZero := t.Compare(x86.Same, x, t.Num(0))
	switch word {
	case "sqrt":
		return t.Float(x86.RootF, 8, x, nil)
	case "bitlen":
		return t.Add(t.Choose(isZero, m.Num(-1), t.Bit(x86.HighestBit, x)), t.Num(1))
	default: // trailingzeros
		return t.Choose(isZero, t.Num(64), t.Bit(x86.LowestBit, x))
	}
}

// waysOfFloats is ways for floats: a NaN stands in no order, and is not equal to
// anything.
func waysOfFloats(sign string) uint64 {
	switch sign {
	case "==":
		return x86.FloatSame
	case "!=":
		return x86.FloatLess | x86.FloatGreater | x86.FloatUnordered
	case "<":
		return x86.FloatLess
	case "<=":
		return x86.FloatLess | x86.FloatSame
	case ">":
		return x86.FloatGreater
	default:
		return x86.FloatGreater | x86.FloatSame
	}
}

func (m *Meaning) compareFloats(of *lowered.Type, sign string, x, y *x86.Term) *x86.Term {
	return m.T.CompareF(int(of.Size()), waysOfFloats(sign), x, y)
}

func (m *Meaning) onFloats(of *lowered.Type, sign string, x, y *x86.Term) *x86.Term {
	op := map[string]x86.TermOp{"+": x86.AddF, "-": x86.SubF, "*": x86.MulF, "/": x86.DivF}[sign]
	return m.T.Float(op, int(of.Size()), x, y)
}

func (m *Meaning) divide(of *lowered.Type, rest bool, x, y *x86.Term) *x86.Term {
	t := m.T
	if !of.Signed() {
		m.Divisions = append(m.Divisions, Division{x86.Quotient, x, y})
		if rest {
			return t.Divide(x86.Remainder, x, y)
		}
		return t.Divide(x86.Quotient, x, y)
	}
	m.Divisions = append(m.Divisions, Division{x86.SignedQuotient, x, y})
	byMinusOne := t.Compare(x86.Same, y, m.Num(-1))
	if rest {
		return t.Choose(byMinusOne, t.Num(0), t.Divide(x86.SignedRemainder, x, y))
	}
	return t.Choose(byMinusOne, t.Neg(x), t.Divide(x86.SignedQuotient, x, y))
}

func (m *Meaning) shift(of *lowered.Type, word string, x, n *x86.Term) *x86.Term {
	t := m.T
	below := t.Compare(x86.Below, n, t.Num(64))
	if m.AnyCount && len(word) == 2 {
		word += "?"
	}
	switch word {
	case "<<":
		return t.Shift(x86.ShiftLeft, x, n)
	case "<<?":
		return t.Choose(below, t.Shift(x86.ShiftLeft, x, n), t.Num(0))
	}
	any := word == ">>?"
	switch {
	case of.Signed() && any:
		most := t.Choose(t.Compare(x86.Below, t.Num(63), n), t.Num(63), n)
		return t.Shift(x86.ShiftSign, x, most)
	case of.Signed():
		return t.Shift(x86.ShiftSign, x, n)
	case any:
		return t.Choose(below, t.Shift(x86.ShiftRight, x, n), t.Num(0))
	default:
		return t.Shift(x86.ShiftRight, x, n)
	}
}

// wide is a float as a float64.
func (m *Meaning) wide(from *lowered.Type, x *x86.Term) *x86.Term {
	if from.Kind == lowered.Float32 {
		return m.T.Float(x86.WidenF, 8, x, nil)
	}
	return x
}

// convertFloat is convert from a float, or to one.
func (m *Meaning) convertFloat(to, from *lowered.Type, x *x86.Term) *x86.Term {
	t := m.T
	switch {
	case to.Kind == from.Kind:
		return x
	case to.Kind == lowered.Float64 && from.Float():
		return m.wide(from, x)
	case to.Float() && from.Float():
		return t.Float(x86.NarrowF, 4, x, nil)
	case from.Float():
		return m.cut(to, m.wide(from, x))
	}
	size := int(to.Size())
	near := t.Float(x86.FromInt, size, x, nil)
	if from.Kind != lowered.Uint64 {
		return near
	}
	half := t.Float(x86.FromInt, size, t.Or(t.Shift(x86.ShiftRight, x, t.Num(1)), t.And(x, t.Num(1))), nil)
	return t.Choose(t.Compare(x86.Less, x, t.Num(0)), t.Float(x86.AddF, size, half, half), near)
}

func (m *Meaning) float(f float64) *x86.Term { return m.T.Num(math.Float64bits(f)) }

// cut is a float64 that fits as an integer of the type, without its fraction.
func (m *Meaning) cut(to *lowered.Type, x *x86.Term) *x86.Term {
	t := m.T
	low := t.Float(x86.ToInt, 8, x, nil)
	if to.Kind != lowered.Uint64 {
		return low
	}
	half := m.float(1 << 63)
	high := t.Xor(t.Float(x86.ToInt, 8, t.Float(x86.SubF, 8, x, half), nil), t.Num(1<<63))
	return t.Choose(t.CompareF(8, x86.FloatSame|x86.FloatGreater, x, half), high, low)
}

// Saturate is the nearest integer of the type, and 0 for a NaN.
func (m *Meaning) Saturate(to, from *lowered.Type, x *x86.Term) *x86.Term {
	t := m.T
	x = m.wide(from, x)
	bits := 8 * uint(to.Size())
	least, most := uint64(0), uint64(math.MaxUint64)>>(64-bits)
	low, high := 0.0, math.Ldexp(1, int(bits))-1 // for 64 bits this is the power of two itself
	if to.Signed() {
		least, most = -(uint64(1) << (bits - 1)), uint64(1)<<(bits-1)-1
		low, high = -math.Ldexp(1, int(bits)-1), math.Ldexp(1, int(bits)-1)-1
	}
	unordered := t.CompareF(8, x86.FloatUnordered, x, x)
	under := t.CompareF(8, x86.FloatSame|x86.FloatGreater, m.float(low), x)
	over := t.CompareF(8, x86.FloatSame|x86.FloatGreater, x, m.float(high))
	return t.Choose(unordered, t.Num(0), t.Choose(under, t.Num(least), t.Choose(over, t.Num(most), m.cut(to, x))))
}
