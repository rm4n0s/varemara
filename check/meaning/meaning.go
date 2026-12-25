// Package meaning says what the values of the lowered form are, as terms
// (docs/qualification/LOWERED.md, "What each operation does"). Both sides of the
// validator compare with it: the code of the native backend (check/native) and
// the C of the C backend (check/c).
package meaning

import (
	"math"

	"github.com/rm4n0s/varemara/check/lowered"
	"github.com/rm4n0s/varemara/check/x86"
)

// A Meaning works out what the values of the lowered form are, as terms: the
// section "What each operation does" of LOWERED.md, operation by operation. A
// value that is no struct and no array is a number of 64 bits, extended as its
// type says; a float is its bits.
type Meaning struct {
	T *x86.Terms

	// Where a variable of the function lies, and what a name of the program is
	// the address of; false for a name that the program does not have.
	Local func(v *lowered.Local) *x86.Term
	Name  func(name string) (*x86.Term, bool)

	// AnyCount gives a value to what the lowered form leaves open: a shift by the
	// width of the number or more is the one with `?`, and `convert` of a float
	// that does not fit is `saturate`. Code that does one thing for all values is
	// then compared with one term, and does the right thing for those that the
	// lowered form speaks of.
	AnyCount bool

	// Unsized says that the place among elements without a size is not worked out:
	// they all have one address, and what the lowered form reads for the number of
	// one changes nothing.
	Unsized bool

	Changes   int                // how often the memory has changed
	Reads     map[*x86.Term]bool // what was read from memory, and whether the code has read it
	Divisions []Division
	Features  *x86.Term // what the processor has, when a value asks for it
	Missing   string    // a name that the program does not have
}

// A Division is one that the lowered form does, whose second value is not 0.
type Division struct {
	Op    x86.TermOp // Quotient or SignedQuotient
	X, By *x86.Term
}

// A Whole is a value that is a struct or an array: the bytes at an address, or
// zeros.
type Whole struct {
	Zero bool
	Addr *x86.Term
	Size int64
}

// Reset forgets what was read. The memory has changed so often.
func (m *Meaning) Reset(changes int) {
	m.Changes = changes
	m.Reads = map[*x86.Term]bool{}
	m.Divisions = nil
	m.Features = nil
}

// Num is a number.
func (m *Meaning) Num(n int64) *x86.Term { return m.T.Num(uint64(n)) }

// Extend makes the value one of the type: its lowest bytes, with the sign of the
// type or with zeros above them.
func (m *Meaning) Extend(t *lowered.Type, x *x86.Term) *x86.Term {
	if t.Signed() {
		return m.T.Sign(int(t.Size()), x)
	}
	return m.T.Zero(int(t.Size()), x)
}

// Number is the number that a value of the type is: of an address of 32 bits its
// lowest 4 bytes, and of everything else the value itself. An address is worked out
// with 64 bits, and stays in its object, below 1 << 32.
func (m *Meaning) Number(t *lowered.Type, x *x86.Term) *x86.Term {
	if t.Address() && t.Size() == 4 {
		return m.T.Zero(4, x)
	}
	return x
}

// At is the address of a name of the program.
func (m *Meaning) At(name string) *x86.Term {
	at, ok := m.Name(name)
	if !ok {
		m.Missing = name
		return m.T.Num(0)
	}
	return at
}

// Symbol is the name of a function in the file.
func Symbol(f *lowered.Function) string {
	switch {
	case f.Module != "":
		return f.Module + " " + f.Extern // two modules may have one name each
	case f.Extern != "":
		return f.Extern
	case f.Export != "":
		return f.Export
	default:
		return f.Name
	}
}

// Address is the address of a place.
func (m *Meaning) Address(e *lowered.Expr) *x86.Term {
	switch e.Op {
	case lowered.LocalVar:
		return m.Local(e.Local)
	case lowered.GlobalVar:
		if e.Global.Extern != "" {
			return m.At(e.Global.Extern)
		}
		return m.At(e.Global.Name)
	case lowered.Deref:
		return m.Value(e.X)
	case lowered.FieldOf:
		return m.T.Add(m.Address(e.X), m.Num(e.X.Type.Struct.Fields[e.Field].Offset))
	default:
		if m.Unsized && e.Type.Size() == 0 {
			return m.Address(e.X)
		}
		index := m.Value(e.Y)
		return m.T.Add(m.Address(e.X), m.T.Mul(index, m.Num(e.Type.Size())))
	}
}

// Load is what the memory has at an address, as a value of the type.
func (m *Meaning) Load(t *lowered.Type, addr *x86.Term) *x86.Term {
	x := m.T.Load(m.Changes, addr, int(t.Size()))
	if _, have := m.Reads[x]; !have {
		m.Reads[x] = false
	}
	return m.Extend(t, x)
}

// All is a value that is a struct or an array.
func (m *Meaning) All(e *lowered.Expr) Whole {
	if e.Op == lowered.Zero {
		return Whole{Zero: true, Size: e.Type.Size()}
	}
	return Whole{Addr: m.Address(e), Size: e.Type.Size()}
}

// constant is a number of the lowered form as a register holds it.
func (m *Meaning) constant(e *lowered.Expr) *x86.Term {
	if e.Type.Kind == lowered.Float32 {
		return m.T.Num(uint64(math.Float32bits(float32(math.Float64frombits(e.Bits)))))
	}
	return m.Extend(e.Type, m.T.Num(e.Bits))
}

// Value is a value that is no struct and no array.
func (m *Meaning) Value(e *lowered.Expr) *x86.Term {
	t := m.T
	switch e.Op {
	case lowered.AddressOf:
		return m.Address(e.X)
	case lowered.Const:
		return m.constant(e)
	case lowered.Zero:
		return t.Num(0)
	case lowered.FuncAddr:
		return m.At(Symbol(e.Func))
	case lowered.DataAddr:
		return m.At(e.Data.Name)
	case lowered.Unary:
		return m.OnOne(e.Type, e.Word, m.Value(e.X))
	case lowered.Binary:
		if m.Unsized && e.Word == "+ptr" && e.X.Type.Kind == lowered.Pointer && e.X.Type.Elem.Size() == 0 {
			return m.Value(e.X)
		}
		// The second value is worked out first; nothing can tell.
		y := m.Value(e.Y)
		return m.Binary(e, m.Value(e.X), y)
	case lowered.Convert:
		if m.AnyCount && e.X.Type.Float() && !e.Type.Float() {
			return m.Saturate(e.Type, e.X.Type, m.Value(e.X))
		}
		return m.Convert(e.Type, e.X.Type, m.Value(e.X))
	case lowered.Saturate:
		return m.Saturate(e.Type, e.X.Type, m.Value(e.X))
	case lowered.CPUFeatures:
		if m.Features == nil {
			m.Features = t.Start("what the processor has", 32)
		}
		return m.Features
	default:
		return m.Load(e.Type, m.Address(e))
	}
}

// signBit is the bit of the sign of a float.
func signBit(t *lowered.Type) uint64 { return 1 << (8*t.Size() - 1) }

// OnOne is an operation on one value of the type.
func (m *Meaning) OnOne(of *lowered.Type, word string, x *x86.Term) *x86.Term {
	t := m.T
	switch {
	case word == "neg" && of.Float():
		return t.Xor(x, t.Num(signBit(of)))
	case word == "neg":
		return m.Extend(of, t.Neg(x))
	case word == "not":
		return t.Xor(x, t.Num(1))
	case word == "compl":
		return m.Extend(of, t.Not(x))
	default:
		return m.bitsAndRoots(word, x)
	}
}

// ways are the ways in which two integers of the type stand to each other when
// the comparison is true.
func ways(t *lowered.Type, sign string) uint64 {
	less := uint64(x86.Below)
	greater := uint64(x86.AboveLess | x86.AboveGreater)
	if t.Signed() {
		less, greater = x86.Less, x86.BelowGreater|x86.AboveGreater
	}
	switch sign {
	case "==":
		return x86.Same
	case "!=":
		return less | greater
	case "<":
		return less
	case "<=":
		return less | x86.Same
	case ">":
		return greater
	default:
		return greater | x86.Same
	}
}

// Binary is an operation on two values, of which e has the types and the sign.
func (m *Meaning) Binary(e *lowered.Expr, x, y *x86.Term) *x86.Term {
	t, of := m.T, e.X.Type
	if lowered.Comparison(e.Word) {
		if of.Float() {
			return m.compareFloats(of, e.Word, x, y)
		}
		return t.Compare(ways(of, e.Word), m.Number(of, x), m.Number(of, y))
	}
	if of.Float() {
		return m.onFloats(of, e.Word, x, y)
	}
	var v *x86.Term
	switch e.Word {
	case "+":
		v = t.Add(x, y)
	case "-":
		v = t.Sub(x, y)
	case "*":
		v = t.Mul(x, y)
	case "&":
		v = t.And(x, y)
	case "|":
		v = t.Or(x, y)
	case "^":
		v = t.Xor(x, y)
	case "&^":
		v = t.And(x, t.Not(y))
	case "*high":
		return t.MulHigh(x, y)
	case "+ptr":
		size := int64(1)
		if of.Kind == lowered.Pointer {
			size = of.Elem.Size()
		}
		return t.Add(x, t.Mul(y, m.Num(size)))
	case "/", "%":
		v = m.divide(of, e.Word == "%", x, y)
	default:
		v = m.shift(of, e.Word, x, y)
	}
	return m.Extend(e.Type, v)
}

// Convert is a value as another type.
func (m *Meaning) Convert(to, from *lowered.Type, x *x86.Term) *x86.Term {
	if to.Float() || from.Float() {
		return m.convertFloat(to, from, x)
	}
	if to.Address() && from.Address() {
		return x // the same one, as a number of 64 bits
	}
	return m.Extend(to, m.Number(from, x))
}

// Context is the variable that holds the pointer to the context, or nil.
func Context(f *lowered.Function) *lowered.Local {
	if f.Context != nil {
		return f.Context
	}
	if len(f.Params) > 0 {
		if t := f.Params[0].Type; t.Kind == lowered.Pointer && t.Elem.Kind == lowered.Struct && t.Elem.Struct.Name == "Context" && t.Elem.Struct.Builtin {
			return f.Params[0]
		}
	}
	return nil
}
