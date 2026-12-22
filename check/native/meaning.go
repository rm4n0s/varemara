package native

import (
	"math"

	"github.com/rm4n0s/varemara/check/lowered"
	"github.com/rm4n0s/varemara/check/x86"
)

// A meaning works out what the values of the lowered form are, as terms: the
// section "What each operation does" of LOWERED.md, operation by operation. A
// value that is no struct and no array is a number of 64 bits, extended as its
// type says; a float is its bits.
type meaning struct {
	t       *x86.Terms
	img     *Image
	fp      *x86.Term // the frame pointer
	fr      *frame
	changes int // how often the memory has changed

	reads     map[*x86.Term]bool // what was read from memory, and whether the code has read it
	divisions []division
	features  *x86.Term // what the processor has, when a value asks for it
	missing   string    // a name that the program does not have
}

// A division is one that the lowered form does, whose second value is not 0.
type division struct {
	op    x86.TermOp // Quotient or SignedQuotient
	x, by *x86.Term
}

// A whole is a value that is a struct or an array: the bytes at an address, or
// zeros.
type whole struct {
	zero bool
	addr *x86.Term
	size int64
}

func (m *meaning) reset(changes int) {
	m.changes = changes
	m.reads = map[*x86.Term]bool{}
	m.divisions = nil
	m.features = nil
}

func (m *meaning) num(n int64) *x86.Term { return m.t.Num(uint64(n)) }

// extend makes the value one of the type: its lowest bytes, with the sign of the
// type or with zeros above them.
func (m *meaning) extend(t *lowered.Type, x *x86.Term) *x86.Term {
	if t.Signed() {
		return m.t.Sign(int(t.Size()), x)
	}
	return m.t.Zero(int(t.Size()), x)
}

// name is the address of a name of the program.
func (m *meaning) name(name string) *x86.Term {
	at, ok := m.img.Address(name)
	if !ok {
		m.missing = name
	}
	return m.t.Num(at)
}

// symbol is the name of a function in the file.
func symbol(f *lowered.Function) string {
	switch {
	case f.Extern != "":
		return f.Extern
	case f.Export != "":
		return f.Export
	default:
		return f.Name
	}
}

// address is the address of a place.
func (m *meaning) address(e *lowered.Expr) *x86.Term {
	switch e.Op {
	case lowered.LocalVar:
		if e.Local.Param {
			return m.t.Add(m.fp, m.num(m.fr.params[e.Local.Index]))
		}
		return m.t.Add(m.fp, m.num(m.fr.vars[e.Local.Index]))
	case lowered.GlobalVar:
		if e.Global.Extern != "" {
			return m.name(e.Global.Extern)
		}
		return m.name(e.Global.Name)
	case lowered.Deref:
		return m.value(e.X)
	case lowered.FieldOf:
		return m.t.Add(m.address(e.X), m.num(e.X.Type.Struct.Fields[e.Field].Offset))
	default:
		index := m.value(e.Y)
		return m.t.Add(m.address(e.X), m.t.Mul(index, m.num(e.Type.Size())))
	}
}

// load is what the memory has at an address, as a value of the type.
func (m *meaning) load(t *lowered.Type, addr *x86.Term) *x86.Term {
	x := m.t.Load(m.changes, addr, int(t.Size()))
	if _, have := m.reads[x]; !have {
		m.reads[x] = false
	}
	return m.extend(t, x)
}

// all is a value that is a struct or an array.
func (m *meaning) all(e *lowered.Expr) whole {
	if e.Op == lowered.Zero {
		return whole{zero: true, size: e.Type.Size()}
	}
	return whole{addr: m.address(e), size: e.Type.Size()}
}

// constant is a number of the lowered form as a register holds it.
func (m *meaning) constant(e *lowered.Expr) *x86.Term {
	if e.Type.Kind == lowered.Float32 {
		return m.t.Num(uint64(math.Float32bits(float32(math.Float64frombits(e.Bits)))))
	}
	return m.extend(e.Type, m.t.Num(e.Bits))
}

// value is a value that is no struct and no array.
func (m *meaning) value(e *lowered.Expr) *x86.Term {
	t := m.t
	switch e.Op {
	case lowered.AddressOf:
		return m.address(e.X)
	case lowered.Const:
		return m.constant(e)
	case lowered.Zero:
		return t.Num(0)
	case lowered.FuncAddr:
		return m.name(symbol(e.Func))
	case lowered.DataAddr:
		return m.name(e.Data.Name)
	case lowered.Unary:
		return m.onOne(e.Type, e.Word, m.value(e.X))
	case lowered.Binary:
		// The second value is worked out first; nothing can tell.
		y := m.value(e.Y)
		return m.binary(e, m.value(e.X), y)
	case lowered.Convert:
		return m.convert(e.Type, e.X.Type, m.value(e.X))
	case lowered.Saturate:
		return m.saturate(e.Type, e.X.Type, m.value(e.X))
	case lowered.CPUFeatures:
		if m.features == nil {
			m.features = t.Start("what the processor has", 32)
		}
		return m.features
	default:
		return m.load(e.Type, m.address(e))
	}
}

// signBit is the bit of the sign of a float.
func signBit(t *lowered.Type) uint64 { return 1 << (8*t.Size() - 1) }

// onOne is an operation on one value of the type.
func (m *meaning) onOne(of *lowered.Type, word string, x *x86.Term) *x86.Term {
	t := m.t
	switch {
	case word == "neg" && of.Float():
		return t.Xor(x, t.Num(signBit(of)))
	case word == "neg":
		return m.extend(of, t.Neg(x))
	case word == "not":
		return t.Xor(x, t.Num(1))
	case word == "compl":
		return m.extend(of, t.Not(x))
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

func (m *meaning) binary(e *lowered.Expr, x, y *x86.Term) *x86.Term {
	t, of := m.t, e.X.Type
	if lowered.Comparison(e.Word) {
		if of.Float() {
			return m.compareFloats(of, e.Word, x, y)
		}
		return t.Compare(ways(of, e.Word), x, y)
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
		return t.Add(x, t.Mul(y, m.num(size)))
	case "/", "%":
		v = m.divide(of, e.Word == "%", x, y)
	default:
		v = m.shift(of, e.Word, x, y)
	}
	return m.extend(e.Type, v)
}

// convert is a value as another type.
func (m *meaning) convert(to, from *lowered.Type, x *x86.Term) *x86.Term {
	if to.Float() || from.Float() {
		return m.convertFloat(to, from, x)
	}
	return m.extend(to, x)
}
