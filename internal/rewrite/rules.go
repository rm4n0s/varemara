package rewrite

// The holes. A rule about a conversion has the value narrow, of the type before
// it.
var (
	x      = &Node{op: hole, name: "x"}
	y      = &Node{op: hole, name: "y"}
	narrow = &Node{op: hole, name: "x", class: ofFrom}
	p      = &Node{op: hole, name: "p", class: ofTruth}
	q      = &Node{op: hole, name: "q", class: ofTruth}
	at     = &Node{op: hole, name: "x", class: ofAddress}
	index  = &Node{op: hole, name: "y", class: ofAddress}

	// What stands behind a condition, for the rules about "if". They never look
	// into it, so two truth values stand for any two pieces of code.
	then  = &Node{op: hole, name: "x", class: ofTruth}
	other = &Node{op: hole, name: "y", class: ofTruth}
	never = &Node{op: hole, name: "z", class: ofTruth}

	c     = &Node{op: hole, name: "c"}
	s     = &Node{op: hole, name: "s"}
	d     = &Node{op: hole, name: "d"}
	was   = &Node{op: hole, name: "c", class: ofFrom}    // a constant before a conversion
	count = &Node{op: hole, name: "c", class: ofAddress} // of a shift, or of elements
	size  = &Node{op: hole, name: "s", class: ofAddress} // of an element
	bytes = &Node{op: hole, name: "d", class: ofAddress} // a distance, or a new count
	is    = &Node{op: hole, name: "d", class: ofTruth}   // the result of a comparison
	cond  = &Node{op: hole, name: "c", class: ofTruth}   // a condition that is a constant

	bitsOfT = &Node{op: width}

	zero = num(0, ofT)
	one  = num(1, ofT)
	ones = un(compl, zero)
	low  = un(convert, &Node{op: least})
	high = un(convert, &Node{op: greatest})
)

func num(n uint64, c class) *Node { return &Node{op: number, n: n, class: c} }

func un(op Op, x *Node) *Node { return &Node{op: op, x: x} }

func bin(op Op, x, y *Node) *Node { return &Node{op: op, x: x, y: y} }

func ifelse(cond, x, y *Node) *Node { return &Node{op: choose, x: cond, y: x, z: y} }

// The variants that rules hold for.

func isInts(v Variant) bool {
	return v.T.isInt() && v.From == (Type{}) && v.Cmp == 0
}

func isSigned(v Variant) bool { return isInts(v) && v.T.Kind == Signed }

func isUnsigned(v Variant) bool { return isInts(v) && v.T.Kind == Unsigned }

func isAddress(v Variant) bool { return v == Variant{T: Address} }

func isTruth(v Variant) bool { return v == Variant{T: Type{Truth, 1}} }

// isCompare is for a comparison of integers, pointers and truth values.
func isCompare(v Variant) bool {
	if v.From != (Type{}) || v.Cmp < Eq || v.Cmp > Ge {
		return false
	}
	return v.T.isInt() || v.T.Kind == Truth && v.Cmp <= Ne
}

// isAnyCompare is for one of floats too.
func isAnyCompare(v Variant) bool {
	return isCompare(v) || v.From == Type{} && v.T.Kind == Float && v.Cmp >= Eq && v.Cmp <= Ge
}

func isIntCompare(v Variant) bool { return isCompare(v) && v.T.isInt() }

// isConvert is for a conversion between two types of integers.
func isConvert(v Variant) bool { return v.T.isInt() && v.From.isInt() && v.Cmp == 0 }

// isWider is for a comparison after a conversion that changes no number.
func isWider(v Variant) bool {
	return v.T.isInt() && v.From.isInt() && v.T.Holds(v.From)
}

// isPower is the condition that c is 2^d. The product with such a number and the
// quotient are proved for each of them alone: with two unknown numbers of 64 bits
// a solver finds no end.
func isPower(result *Node) *Node {
	return bin(and, bin(Lt, bytes, bitsOfT), bin(Eq, c, result))
}

func eachPower(v Variant) [][2]uint64 {
	list := make([][2]uint64, v.T.Bits)
	for i := range list {
		list[i] = [2]uint64{1 << i, uint64(i)}
	}
	return list
}

func deriveLog(v Variant, c, _ uint64) uint64 { return log2(c & v.T.mask()) }

// deriveFrom returns a derive that works out the value of a tree.
func deriveFrom(n *Node) func(v Variant, c, s uint64) uint64 {
	return func(v Variant, c, s uint64) uint64 {
		e := env{v: v, c: c, s: s}
		out, _ := e.eval(n)
		return out.bits
	}
}

// Constants of the lowering: two of them, or one that is converted.
var (
	FoldCompare = &Rule{
		Name: "fold-compare", From: bin(compare, c, s), To: is,
		When: bin(Eq, is, bin(compare, c, s)), derive: deriveFrom(bin(compare, c, s)),
		Holds: isIntCompare,
	}
	FoldConvert = &Rule{
		Name: "fold-convert", From: un(convert, was), To: d,
		When: bin(Eq, d, un(convert, was)), derive: deriveFrom(un(convert, was)),
		Holds: isConvert,
	}
	FoldSubtract = &Rule{
		Name: "fold-subtract", From: bin(sub, c, s), To: d,
		When: bin(Eq, d, bin(sub, c, s)), derive: deriveFrom(bin(sub, c, s)),
		Holds: isInts,
	}
	FoldOffset = &Rule{
		Name: "fold-offset", From: bin(add, at, bin(mul, count, size)), To: bin(add, at, bytes),
		When: bin(Eq, bytes, bin(mul, count, size)), derive: deriveFrom(bin(mul, count, size)),
		Holds: isAddress,
	}
)

// Operations that do nothing.
var (
	SubtractZero = &Rule{
		Name: "subtract-zero", From: bin(sub, x, c), To: x,
		When: bin(Eq, c, zero), Holds: isInts,
	}
	OffsetZero = &Rule{
		Name: "offset-zero", From: bin(add, at, bin(mul, count, size)), To: at,
		When: bin(Eq, count, num(0, ofAddress)), Holds: isAddress,
	}
	OffsetOfNothing = &Rule{
		Name: "offset-of-nothing", From: bin(add, at, bin(mul, index, size)), To: at,
		When: bin(Eq, size, num(0, ofAddress)), Holds: isAddress,
	}
	ShiftLeftZero = &Rule{
		Name: "shift-left-zero", From: bin(shl, x, count), To: x,
		When: bin(Eq, count, num(0, ofAddress)), Holds: isInts,
	}
	ShiftRightZero = &Rule{
		Name: "shift-right-zero", From: bin(shr, x, count), To: x,
		When: bin(Eq, count, num(0, ofAddress)), Holds: isInts,
	}
	AssignItself = &Rule{
		Name: "assign-itself", From: bin(assign, x, x), To: x,
		Holds: isInts,
	}
)

// Operations that become cheaper ones.
var (
	MultiplyPower = &Rule{
		Name: "multiply-power-of-two", From: bin(mul, x, c), To: bin(plainShl, x, bytes),
		When: isPower(bin(shl, one, bytes)), derive: deriveLog, pairs: eachPower,
		Holds: isInts,
	}
	DividePower = &Rule{
		Name: "divide-power-of-two", From: bin(div, x, c), To: bin(plainShr, x, bytes),
		When: isPower(bin(shl, one, bytes)), derive: deriveLog, pairs: eachPower,
		Holds: isUnsigned,
	}
	RemainderPower = &Rule{
		Name: "remainder-power-of-two", From: bin(rem, x, c), To: bin(and, x, d),
		When:   bin(and, bin(Ne, c, zero), bin(and, bin(Eq, bin(and, c, d), zero), bin(Eq, d, bin(sub, c, one)))),
		derive: func(_ Variant, c, _ uint64) uint64 { return c - 1 },
		pairs: func(v Variant) [][2]uint64 {
			list := eachPower(v)
			for i := range list {
				list[i][1] = 1<<i - 1
			}
			return list
		},
		Holds: isUnsigned,
	}
	DividePlain = &Rule{
		Name: "divide-plain", From: bin(div, x, c), To: bin(plainDiv, x, c),
		When:  bin(and, bin(Ne, c, zero), bin(Ne, c, ones)),
		Holds: isSigned,
	}
	RemainderPlain = &Rule{
		Name: "remainder-plain", From: bin(rem, x, c), To: bin(plainRem, x, c),
		When:  bin(and, bin(Ne, c, zero), bin(Ne, c, ones)),
		Holds: isSigned,
	}
	ShiftLeftPlain = &Rule{
		Name: "shift-left-plain", From: bin(shl, x, count), To: bin(plainShl, x, count),
		When: bin(Lt, count, bitsOfT), Holds: isInts,
	}
	ShiftRightPlain = &Rule{
		Name: "shift-right-plain", From: bin(shr, x, count), To: bin(plainShr, x, count),
		When: bin(Lt, count, bitsOfT), Holds: isInts,
	}
	ShiftLeftAll = &Rule{
		Name: "shift-left-all", From: bin(shl, x, count), To: zero,
		When: bin(Ge, count, bitsOfT), Holds: isInts,
	}
	ShiftRightAll = &Rule{
		Name: "shift-right-all", From: bin(shr, x, count), To: zero,
		When: bin(Ge, count, bitsOfT), Holds: isUnsigned,
	}
	ShiftRightSigns = &Rule{
		Name: "shift-right-signs", From: bin(shr, x, count), To: bin(plainShr, x, bytes),
		When:   bin(and, bin(Ge, count, bitsOfT), bin(Eq, bytes, bin(sub, bitsOfT, num(1, ofAddress)))),
		derive: func(v Variant, _, _ uint64) uint64 { return uint64(v.T.Bits) - 1 },
		Holds:  isSigned,
	}
)

// Comparisons.
var (
	CompareZero = &Rule{
		Name: "compare-zero", From: bin(compare, x, c), To: bin(compare, bin(and, x, x), zero),
		When: bin(Eq, c, zero), Holds: isCompare,
	}
	CompareMirrored = &Rule{
		Name: "compare-mirrored", From: bin(compare, x, y), To: bin(mirrored, y, x),
		Holds: isAnyCompare,
	}
	CompareItself = &Rule{
		Name: "compare-itself", From: bin(compare, x, x), To: is,
		When: bin(Eq, is, bin(compare, zero, zero)), derive: deriveFrom(bin(compare, zero, zero)),
		Holds: isCompare,
	}
	// The value narrow had a smaller type before, or the same.
	OrderBeyondLimits = &Rule{
		Name: "order-beyond-limits", From: bin(compare, un(convert, narrow), c), To: is,
		When:   bin(and, bin(Eq, is, bin(compare, low, c)), bin(Eq, is, bin(compare, high, c))),
		derive: deriveFrom(bin(compare, low, c)),
		Holds:  func(v Variant) bool { return isWider(v) && v.Cmp >= Lt && v.Cmp <= Ge },
	}
	EqualBeyondLimits = &Rule{
		Name: "equal-beyond-limits", From: bin(compare, un(convert, narrow), c), To: is,
		When:   bin(and, bin(or, bin(Lt, c, low), bin(Gt, c, high)), bin(Eq, is, bin(compare, zero, one))),
		derive: deriveFrom(bin(compare, zero, one)),
		Holds:  func(v Variant) bool { return isWider(v) && v.T != v.From && (v.Cmp == Eq || v.Cmp == Ne) },
	}
	// A float32 that became a float64, and a number that no float32 is.
	EqualTooExact = &Rule{
		Name: "equal-too-exact", From: bin(compare, un(convert, narrow), c), To: is,
		When:   bin(and, bin(Ne, un(convert, un(back, c)), c), bin(Eq, is, bin(compare, num(0, ofAddress), num(1, ofAddress)))),
		derive: deriveFrom(bin(compare, num(0, ofAddress), num(1, ofAddress))),
		Holds: func(v Variant) bool {
			return v.T == Type{Float, 64} && v.From == Type{Float, 32} && (v.Cmp == Eq || v.Cmp == Ne)
		},
	}
	AddressNotNil = &Rule{
		Name: "address-not-nil", From: bin(compare, at, count), To: is,
		When:   bin(and, bin(Eq, count, num(0, ofAddress)), bin(Eq, is, bin(compare, num(0, ofAddress), num(1, ofAddress)))),
		Given:  bin(Ne, at, num(0, ofAddress)),
		derive: deriveFrom(bin(compare, num(0, ofAddress), num(1, ofAddress))),
		Holds: func(v Variant) bool {
			return v == Variant{T: Address, Cmp: Eq} || v == Variant{T: Address, Cmp: Ne}
		},
	}
	NotCompare = &Rule{
		Name: "not-compare", From: un(not, bin(compare, x, y)), To: bin(opposite, x, y),
		Holds: isCompare,
	}
	NotNot = &Rule{
		Name: "not-not", From: un(not, un(not, p)), To: p,
		Holds: isTruth,
	}
)

// Conditions.
var (
	IfTrue = &Rule{
		Name: "if-true", From: ifelse(cond, then, other), To: then,
		When: cond, Holds: isTruth,
	}
	IfFalse = &Rule{
		Name: "if-false", From: ifelse(cond, then, other), To: other,
		When: un(not, cond), Holds: isTruth,
	}
	IfNot = &Rule{
		Name: "if-not", From: ifelse(un(not, p), then, other), To: ifelse(p, other, then),
		Holds: isTruth,
	}
	IfAnd = &Rule{
		Name: "if-and", From: ifelse(bin(and, p, q), then, other), To: ifelse(p, ifelse(q, then, other), other),
		Holds: isTruth,
	}
	IfOr = &Rule{
		Name: "if-or", From: ifelse(bin(or, p, q), then, other), To: ifelse(p, then, ifelse(q, then, other)),
		Holds: isTruth,
	}
	// A condition is "the value is not 0"; the value of a comparison is asked of
	// the comparison itself.
	IfCompare = &Rule{
		Name: "if-compare", From: ifelse(bin(Ne, bin(compare, x, y), num(0, ofTruth)), p, q), To: ifelse(bin(compare, x, y), p, q),
		Holds: isAnyCompare,
	}
	IfTwice = &Rule{
		Name: "if-twice", From: ifelse(p, ifelse(p, then, never), other), To: ifelse(p, then, other),
		Holds: isTruth,
	}
	IfSame = &Rule{
		Name: "if-same", From: ifelse(p, then, then), To: then,
		Holds: isTruth,
	}
)

// Addresses.
var (
	PlaceOfAddress = &Rule{
		Name: "place-of-address", From: un(deref, un(addrOf, at)), To: at,
		Holds: isAddress,
	}
	AddressOfPlace = &Rule{
		Name: "address-of-place", From: un(addrOf, un(deref, at)), To: at,
		Holds: isAddress,
	}
)

// Constants in a register, which x was before.
var (
	ZeroByXor = &Rule{
		Name: "zero-by-xor", From: c, To: bin(xor, x, x),
		When: bin(Eq, c, zero), Holds: isAddress,
	}
	OnesByCompare = &Rule{
		Name: "ones-by-compare", From: c, To: un(compl, bin(xor, x, x)),
		When: bin(Eq, c, ones), Holds: isAddress,
	}
)

// All returns every rule, in the order of REWRITES.md.
func All() []*Rule {
	return []*Rule{
		FoldCompare, FoldConvert, FoldSubtract, FoldOffset,
		SubtractZero, OffsetZero, OffsetOfNothing, ShiftLeftZero, ShiftRightZero, AssignItself,
		MultiplyPower, DividePower, RemainderPower, DividePlain, RemainderPlain,
		ShiftLeftPlain, ShiftRightPlain, ShiftLeftAll, ShiftRightAll, ShiftRightSigns,
		CompareZero, CompareMirrored, CompareItself, OrderBeyondLimits, EqualBeyondLimits, EqualTooExact, AddressNotNil, NotCompare, NotNot,
		IfTrue, IfFalse, IfNot, IfAnd, IfOr, IfCompare, IfTwice, IfSame,
		PlaceOfAddress, AddressOfPlace,
		ZeroByXor, OnesByCompare,
	}
}
