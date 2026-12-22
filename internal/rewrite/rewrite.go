// Package rewrite is the table of the rules by which the compiler replaces one
// piece of code by another that does the same (SPEC §22.6), as a multiplication
// by a power of two by a shift.
//
// A rule is a value: two small trees of operations with holes, and the condition
// under which they are the same. The lowering and the backends ask the table
// (Table.Apply) at each place where the code of an operation depends on a
// constant or on the operation beside it. docs/qualification/REWRITES.md lists
// the rules with those places. Every rule is proved from its trees: with every
// value of its holes where those are few, and by a solver where they are not
// (Rule.SMT and the directory smt).
//
// In the checked mode the backends use no rule (Table.Off).
package rewrite

import (
	"math"
	"math/bits"
)

// A Kind says what the bits of a value mean.
type Kind uint8

// The kinds of values.
const (
	Unsigned Kind = iota + 1
	Signed
	Truth // one bit: false or true
	Float // IEEE 754
)

// A Type is the type of a value of a rule. A pointer is a number of 64 bits
// without a sign here.
type Type struct {
	Kind Kind
	Bits uint8
}

// Address is the type of a pointer, and of a number that is counted in bytes.
var Address = Type{Unsigned, 64}

func (t Type) isInt() bool { return t.Kind == Unsigned || t.Kind == Signed }

// mask returns the bits that a value of the type has.
func (t Type) mask() uint64 { return math.MaxUint64 >> (64 - t.Bits) }

// limits returns the least and the greatest value of a type of integers.
func (t Type) limits() (least, greatest uint64) {
	if t.Kind == Signed {
		return 1 << (t.Bits - 1), t.mask() >> 1
	}
	return 0, t.mask()
}

// Holds reports whether every value of the type u is one of the type t, for two
// types of integers.
func (t Type) Holds(u Type) bool {
	if t.Kind == u.Kind {
		return t.Bits >= u.Bits
	}
	return t.Kind == Signed && t.Bits > u.Bits
}

// A Variant is one of the cases that a rule holds for.
type Variant struct {
	T    Type // of the values
	From Type // of the values before a conversion to T, for a rule with one
	Cmp  Op   // the comparison, for a rule that holds for several
}

// An Op is what a Node does.
type Op uint8

// The operations. Those from Add to Ge are the ones of the lowered form with
// the same names (SPEC §7.1), also where a processor or C does something else:
// numbers wrap around, a shift by the width or more leaves nothing but copies
// of the sign, and the least number divided by -1 is itself.
const (
	hole     Op = iota + 1
	number      // N, a number of the type T
	least       // the least value of the type From
	greatest    // the greatest one
	width       // the number of bits of the type T
	convert     // X, of the type From, as a value of the type T
	back        // X, of the type T, as a value of the type From

	add
	sub
	mul
	div
	rem
	and
	or
	xor
	compl
	not
	shl
	shr

	// Eq to Ge are the comparisons. A NaN is not equal to anything.
	Eq
	Ne
	Lt
	Le
	Gt
	Ge

	compare  // the comparison of the variant
	opposite // the one that is true when that is false
	mirrored // the one that says the same of the two sides changed around

	// What the instructions of a processor and the operators of C do. They
	// give nothing at all for some values: a division for the least number by
	// -1 and for a division by 0, a shift for the width or more.
	plainDiv
	plainRem
	plainShl
	plainShr

	choose // Y when X is true, otherwise Z
	assign // the value of a place with the value X after Y is assigned to it
	addrOf // the address of the place X. A place is a number here: where it is
	deref  // the place that the pointer X points to
)

// A class says which type a hole has.
type class uint8

const (
	ofT       class = iota // the type T
	ofFrom                 // the type From
	ofTruth                // a truth value
	ofAddress              // a number of 64 bits: a pointer, or the count of a shift
)

// A Node is an operation of a tree.
type Node struct {
	op      Op
	x, y, z *Node

	n     uint64 // of a number
	name  string // of a hole
	class class  // of a hole and of a number
}

// A Rule says that the code From may be replaced by the code To.
//
// The holes x, y, z, p and q stand for any value, and c and s for a constant that
// the place that asks has. d is a constant that the rule works out from those.
type Rule struct {
	Name  string // also its heading in REWRITES.md and its file in the directory smt
	From  *Node
	To    *Node
	When  *Node // a condition on the constants, which Apply tests, or nil
	Given *Node // a condition on the values, which the place that asks has made sure of, or nil

	// Holds reports whether the rule holds for a variant.
	Holds func(v Variant) bool

	// derive proposes d. It is not trusted: Apply tests When with it.
	derive func(v Variant, c, s uint64) uint64

	// pairs returns every c that When allows with its d, for a rule that the
	// solver proves for one pair after the other.
	pairs func(v Variant) [][2]uint64
}

// A Table answers the places that ask for a rule. The zero value has every rule.
type Table struct {
	Off  bool             // no rule applies
	Used func(rule *Rule) // is called for each rule that applied, when it is set; from several goroutines at once
}

// Apply reports whether the rule may be used for the variant v and the constants
// c and s, whose bits above their types do not count, and returns the constant
// d. A rule without one of the constants does not look at it.
func (t Table) Apply(r *Rule, v Variant, c, s uint64) (d uint64, ok bool) {
	if t.Off || !r.Holds(v) {
		return 0, false
	}
	if r.When != nil {
		e := env{v: v, c: c, s: s}
		if r.derive != nil {
			e.d = r.derive(v, c, s)
		}
		if when, ok := e.eval(r.When); !ok || when.bits == 0 {
			return 0, false
		}
		d = e.d
	}
	if t.Used != nil {
		t.Used(r)
	}
	return d, true
}

// An env has the values of the holes.
type env struct {
	v             Variant
	x, y, z, p, q uint64
	c, s, d       uint64
}

// A value is a number of a type. The bits above those of the type are 0.
type value struct {
	t    Type
	bits uint64
}

// signed returns the number with its sign.
func (v value) signed() int64 {
	unused := 64 - v.t.Bits
	return int64(v.bits<<unused) >> unused
}

func (v value) float() float64 {
	if v.t.Bits == 32 {
		return float64(math.Float32frombits(uint32(v.bits)))
	}
	return math.Float64frombits(v.bits)
}

func (e *env) typeOf(c class) Type {
	switch c {
	case ofFrom:
		return e.v.From
	case ofTruth:
		return Type{Truth, 1}
	case ofAddress:
		return Address
	}
	return e.v.T
}

// slot returns where the value of a hole is.
func (e *env) slot(name string) *uint64 {
	switch name {
	case "x":
		return &e.x
	case "y":
		return &e.y
	case "z":
		return &e.z
	case "p":
		return &e.p
	case "q":
		return &e.q
	case "c":
		return &e.c
	case "s":
		return &e.s
	}
	return &e.d
}

func truth(b bool) value {
	v := value{t: Type{Truth, 1}}
	if b {
		v.bits = 1
	}
	return v
}

// eval works out the value of a tree, and reports whether it has one: the
// operations whose name starts with "plain" have none for some values.
func (e *env) eval(n *Node) (value, bool) {
	switch n.op {
	case hole:
		t := e.typeOf(n.class)
		return value{t, *e.slot(n.name) & t.mask()}, true
	case number:
		t := e.typeOf(n.class)
		return value{t, n.n & t.mask()}, true
	case least:
		low, _ := e.v.From.limits()
		return value{e.v.From, low}, true
	case greatest:
		_, high := e.v.From.limits()
		return value{e.v.From, high}, true
	case width:
		return value{Address, uint64(e.v.T.Bits)}, true
	case choose:
		if cond, ok := e.eval(n.x); !ok {
			return cond, false
		} else if cond.bits != 0 {
			return e.eval(n.y)
		}
		return e.eval(n.z)
	}
	x, ok := e.eval(n.x)
	if !ok {
		return x, false
	}
	if n.y == nil {
		return e.unary(n.op, x), true
	}
	y, ok := e.eval(n.y)
	if !ok {
		return y, false
	}
	return e.binary(n.op, x, y)
}

func (e *env) unary(op Op, x value) value {
	t := x.t
	switch op {
	case convert:
		t = e.v.T
	case back:
		t = e.v.From
	case compl, not:
		return value{t, ^x.bits & t.mask()}
	}
	if t.Kind == Float && x.t.Bits != t.Bits {
		if t.Bits == 32 {
			return value{t, uint64(math.Float32bits(float32(x.float())))}
		}
		return value{t, math.Float64bits(x.float())}
	}
	if x.t.Kind == Signed {
		return value{t, uint64(x.signed()) & t.mask()}
	}
	return value{t, x.bits & t.mask()}
}

func (e *env) binary(op Op, x, y value) (value, bool) {
	switch op {
	case compare:
		op = e.v.Cmp
	case opposite:
		op = Opposite(e.v.Cmp)
	case mirrored:
		op = Mirrored(e.v.Cmp)
	}
	if op >= Eq && op <= Ge {
		return truth(holds(op, x, y)), true
	}
	t := x.t
	least, _ := t.limits()
	wraps := t.Kind == Signed && x.bits == least && y.bits == t.mask()
	var r uint64
	switch op {
	case add:
		r = x.bits + y.bits
	case sub:
		r = x.bits - y.bits
	case mul:
		r = x.bits * y.bits
	case div, rem, plainDiv, plainRem:
		quotient := op == div || op == plainDiv
		switch {
		case y.bits == 0 || wraps && (op == plainDiv || op == plainRem):
			return value{t, 0}, false
		case wraps && quotient:
			r = x.bits
		case wraps:
			r = 0
		case t.Kind == Signed && quotient:
			r = uint64(x.signed() / y.signed())
		case t.Kind == Signed:
			r = uint64(x.signed() % y.signed())
		case quotient:
			r = x.bits / y.bits
		default:
			r = x.bits % y.bits
		}
	case and:
		r = x.bits & y.bits
	case or:
		r = x.bits | y.bits
	case xor:
		r = x.bits ^ y.bits
	case shl, shr, plainShl, plainShr:
		if y.bits >= uint64(t.Bits) && (op == plainShl || op == plainShr) {
			return value{t, 0}, false
		}
		// Go's shifts do what SPEC §7.1 asks for.
		switch {
		case op == shl || op == plainShl:
			r = x.bits << y.bits
		case t.Kind == Signed:
			r = uint64(x.signed() >> y.bits)
		default:
			r = x.bits >> y.bits
		}
	case assign:
		r = y.bits
	}
	return value{t, r & t.mask()}, true
}

// holds compares two values of one type.
func holds(op Op, x, y value) bool {
	var less, equal bool
	switch x.t.Kind {
	case Float:
		less, equal = x.float() < y.float(), x.float() == y.float()
		if op == Ge || op == Gt {
			return y.float() < x.float() || op == Ge && equal
		}
	case Signed:
		less, equal = x.signed() < y.signed(), x.bits == y.bits
	default:
		less, equal = x.bits < y.bits, x.bits == y.bits
	}
	switch op {
	case Eq:
		return equal
	case Ne:
		return !equal
	case Lt:
		return less
	case Le:
		return less || equal
	case Gt:
		return !less && !equal
	}
	return !less
}

// Opposite returns the comparison that is true when op is false, for anything
// but floats.
func Opposite(op Op) Op {
	switch op {
	case Eq:
		return Ne
	case Ne:
		return Eq
	case Lt:
		return Ge
	case Le:
		return Gt
	case Gt:
		return Le
	}
	return Lt
}

// Mirrored returns the comparison that y and x have when x and y have op.
func Mirrored(op Op) Op {
	switch op {
	case Lt:
		return Gt
	case Le:
		return Ge
	case Gt:
		return Lt
	case Ge:
		return Le
	}
	return op
}

// log2 returns the number of the highest bit of c.
func log2(c uint64) uint64 { return uint64(max(bits.Len64(c), 1) - 1) }
