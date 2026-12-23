package x86

import (
	"fmt"
	"math"
	"math/bits"
	"strconv"
	"strings"
)

// TermOp says what a term is.
type TermOp uint8

// The terms. Each one is a number of 64 bits; a truth value is 0 or 1, and a
// float32 is its bits with zeros above them.
const (
	Number    TermOp = iota // Num
	Start                   // a value that a block starts with, or that comes from outside: Num counts them
	Undefined               // a value of which nothing is known
	Loaded                  // the Size bytes at the address X, as the memory was after Num changes, with zeros above
	Sum                     // X + Y
	Difference
	Product
	HighProduct // the upper half of the product of two numbers without a sign
	Conjunction
	Disjunction
	Exclusive
	Complement
	Negative
	ShiftLeft  // by the lowest six bits of Y
	ShiftRight // the same, with zeros
	ShiftSign  // the same, with the sign
	Quotient   // of numbers without a sign; Y is not 0
	Remainder
	SignedQuotient // Y is not 0, and not -1
	SignedRemainder
	LowestBit  // the place of the lowest 1 of X, which is not 0
	HighestBit // the place of the highest one
	Zeros      // the lowest Size bytes of X, with zeros above
	Signs      // the lowest Size bytes of X, with their sign above
	Joined     // X with its lowest Size bytes from Y
	Choice     // Y when X is 1, and Z when it is 0
	Compared   // how the integers X and Y stand to each other is one of the ways in Num
	ComparedF  // the same of two floats of Size bytes
	SubSign    // whether X - Y has its highest bit
	SubOver    // whether X - Y of numbers with a sign is not the number that it should be
	AddOver    // the same of X + Y
	EvenBits   // whether the lowest byte of X has an even number of ones
	AddF       // on floats of Size bytes, as all below
	SubF
	MulF
	DivF
	RootF
	WidenF  // a float32 as a float64
	NarrowF // a float64 as a float32
	FromInt // an integer with a sign as a float of Size bytes
	ToInt   // a float64 as an integer with a sign, cut; 1<<63 for one that does not fit
)

// The ways in which two integers can stand to each other. The first word is of
// the numbers without a sign, the second one of those with a sign.
const (
	Same           = 1 << iota
	BelowLess      // X is below Y, and less with a sign
	BelowGreater   // X is below Y, and greater with a sign
	AboveLess      // X is above Y, and less with a sign
	AboveGreater   // X is above Y, and greater with a sign
	allWays        = 1<<iota - 1
	Below          = BelowLess | BelowGreater
	Less           = BelowLess | AboveLess
	FloatSame      = 1
	FloatLess      = 2
	FloatGreater   = 4
	FloatUnordered = 8 // one of the two is a NaN
	allFloatWays   = 15
)

// Term is a value as an expression. Two terms of one Terms are the same
// expression when they are the same pointer.
type Term struct {
	Op      TermOp
	Size    uint8
	Bits    uint8 // the number is below 1<<Bits
	Num     uint64
	X, Y, Z *Term
	id      uint32
}

type key struct {
	op      TermOp
	size    uint8
	num     uint64
	x, y, z uint32
}

// Terms makes terms. It has each one once, and writes some of them in one of
// several ways that mean the same: the steps are the list in VALIDATION.md, and
// each stands here with its letter.
type Terms struct {
	have  map[key]*Term
	names []string
	next  uint32
}

// NewTerms returns an empty set of terms.
func NewTerms() *Terms { return &Terms{have: map[key]*Term{}} }

// Reset forgets all terms, which must not be used any more.
func (t *Terms) Reset() {
	clear(t.have)
	t.names = t.names[:0]
	t.next = 0
}

func id(x *Term) uint32 {
	if x == nil {
		return 0
	}
	return x.id
}

func (t *Terms) make(op TermOp, size int, num uint64, width int, x, y, z *Term) *Term {
	k := key{op, uint8(size), num, id(x), id(y), id(z)}
	if have := t.have[k]; have != nil {
		return have
	}
	t.next++
	term := &Term{Op: op, Size: uint8(size), Num: num, Bits: uint8(width), X: x, Y: y, Z: z, id: t.next}
	t.have[k] = term
	return term
}

// Num is a number.
func (t *Terms) Num(n uint64) *Term { return t.make(Number, 0, n, bits.Len64(n), nil, nil, nil) }

// Start makes a value that comes from outside, with a name for people and the
// number of its bits that can be other than 0.
func (t *Terms) Start(name string, width int) *Term {
	t.names = append(t.names, name)
	return t.make(Start, 0, uint64(len(t.names)-1), width, nil, nil, nil)
}

// Undefined makes a value of which nothing is known. It is the same as no other.
func (t *Terms) Undefined() *Term {
	t.names = append(t.names, "undefined")
	return t.make(Undefined, 0, uint64(len(t.names)-1), 64, nil, nil, nil)
}

// Load is what the memory has at the address after so many changes.
func (t *Terms) Load(changes int, addr *Term, size int) *Term {
	return t.make(Loaded, size, uint64(changes), 8*size, addr, nil, nil)
}

func num(x *Term) (uint64, bool) { return x.Num, x.Op == Number }

// both says whether two terms are numbers (step A works those out).
func both(x, y *Term) bool { return x.Op == Number && y.Op == Number }

// Add is x + y.
func (t *Terms) Add(x, y *Term) *Term {
	if x.Op == Number {
		x, y = y, x
	}
	if n, ok := num(y); ok {
		if x.Op == Number { // A
			return t.Num(x.Num + n)
		}
		if n == 0 { // B
			return x
		}
		if x.Op == Sum && x.Y.Op == Number { // B
			return t.Add(x.X, t.Num(x.Y.Num+n))
		}
		return t.make(Sum, 0, 0, 64, x, y, nil)
	}
	if x.Op == Sum && x.Y.Op == Number { // B
		return t.Add(t.Add(x.X, y), x.Y)
	}
	if y.Op == Sum && y.Y.Op == Number { // B
		return t.Add(t.Add(x, y.X), y.Y)
	}
	return t.make(Sum, 0, 0, 64, x, y, nil)
}

// Sub is x - y.
func (t *Terms) Sub(x, y *Term) *Term {
	if x == y { // C
		return t.Num(0)
	}
	if n, ok := num(y); ok { // B
		return t.Add(x, t.Num(-n))
	}
	if n, ok := num(x); ok && n == 0 { // C
		return t.Neg(y)
	}
	return t.make(Difference, 0, 0, 64, x, y, nil)
}

// Neg is -x.
func (t *Terms) Neg(x *Term) *Term {
	if n, ok := num(x); ok { // A
		return t.Num(-n)
	}
	return t.make(Negative, 0, 0, 64, x, nil, nil)
}

// Mul is the lower half of x * y.
func (t *Terms) Mul(x, y *Term) *Term {
	if both(x, y) { // A
		return t.Num(x.Num * y.Num)
	}
	return t.make(Product, 0, 0, 64, x, y, nil)
}

// MulHigh is the upper half of x * y without a sign.
func (t *Terms) MulHigh(x, y *Term) *Term {
	if both(x, y) { // A
		high, _ := bits.Mul64(x.Num, y.Num)
		return t.Num(high)
	}
	return t.make(HighProduct, 0, 0, 64, x, y, nil)
}

// Not has every bit of x turned.
func (t *Terms) Not(x *Term) *Term {
	if n, ok := num(x); ok { // A
		return t.Num(^n)
	}
	return t.make(Complement, 0, 0, 64, x, nil, nil)
}

// combine puts two questions about the same two values together.
func (t *Terms) combine(x, y *Term, with func(a, b uint64) uint64) *Term {
	// E
	if (x.Op != Compared && x.Op != ComparedF) || x.Op != y.Op || x.Size != y.Size || x.X != y.X || x.Y != y.Y {
		return nil
	}
	return t.compared(x.Op, int(x.Size), with(x.Num, y.Num), x.X, x.Y)
}

// And is x & y.
func (t *Terms) And(x, y *Term) *Term {
	if both(x, y) { // A
		return t.Num(x.Num & y.Num)
	}
	if x == y || y.Op == Number && y.Num == math.MaxUint64 { // C
		return x
	}
	if y.Op == Number && y.Num == 0 { // C
		return y
	}
	if both := t.combine(x, y, func(a, b uint64) uint64 { return a & b }); both != nil {
		return both
	}
	if y.Op == Negative && y.X.Bits <= 1 { // F
		return t.Choose(y.X, x, t.Num(0))
	}
	// D: of a value beside one with few bits only the lowest bytes count.
	for _, size := range []int{1, 2, 4} {
		if int(y.Bits) <= 8*size && int(x.Bits) > 8*size {
			return t.And(t.Zero(size, x), y)
		}
		if int(x.Bits) <= 8*size && int(y.Bits) > 8*size {
			return t.And(x, t.Zero(size, y))
		}
	}
	return t.make(Conjunction, 0, 0, int(min(x.Bits, y.Bits)), x, y, nil)
}

// Or is x | y.
func (t *Terms) Or(x, y *Term) *Term {
	if both(x, y) { // A
		return t.Num(x.Num | y.Num)
	}
	if x == y { // C
		return x
	}
	if both := t.combine(x, y, func(a, b uint64) uint64 { return a | b }); both != nil {
		return both
	}
	return t.make(Disjunction, 0, 0, int(max(x.Bits, y.Bits)), x, y, nil)
}

// Xor is x ^ y.
func (t *Terms) Xor(x, y *Term) *Term {
	if both(x, y) { // A
		return t.Num(x.Num ^ y.Num)
	}
	if x == y { // C
		return t.Num(0)
	}
	if both := t.combine(x, y, func(a, b uint64) uint64 { return a ^ b }); both != nil {
		return both
	}
	if n, ok := num(y); ok && n == 1 { // E
		switch x.Op {
		case Compared:
			return t.compared(x.Op, 0, ^x.Num&allWays, x.X, x.Y)
		case ComparedF:
			return t.compared(x.Op, int(x.Size), ^x.Num&allFloatWays, x.X, x.Y)
		}
	}
	if x.Op == SubSign && y.Op == SubOver && x.X == y.X && x.Y == y.Y { // E
		return t.Compare(Less, x.X, x.Y)
	}
	return t.make(Exclusive, 0, 0, int(max(x.Bits, y.Bits)), x, y, nil)
}

// Shift is x shifted by the lowest six bits of n: ShiftLeft, ShiftRight or
// ShiftSign.
func (t *Terms) Shift(op TermOp, x, n *Term) *Term {
	if both(x, n) { // A
		return t.Num(shifted(op, x.Num, n.Num))
	}
	return t.make(op, 0, 0, 64, x, n, nil)
}

func shifted(op TermOp, x, n uint64) uint64 {
	switch op {
	case ShiftLeft:
		return x << (n & 63)
	case ShiftRight:
		return x >> (n & 63)
	default:
		return uint64(int64(x) >> (n & 63))
	}
}

// Divide is a quotient or a remainder. It is not worked out for numbers, since
// some have none.
func (t *Terms) Divide(op TermOp, x, y *Term) *Term { return t.make(op, 0, 0, 64, x, y, nil) }

// Bit is LowestBit or HighestBit of x.
func (t *Terms) Bit(op TermOp, x *Term) *Term { return t.make(op, 0, 0, 6, x, nil, nil) }

// Zero is the lowest bytes of x, with zeros above them.
func (t *Terms) Zero(size int, x *Term) *Term {
	if int(x.Bits) <= 8*size { // D
		return x
	}
	if n, ok := num(x); ok { // A
		return t.Num(n & (1<<(8*size) - 1))
	}
	if (x.Op == Joined || x.Op == Signs || x.Op == Zeros) && size <= int(x.Size) { // D
		if x.Op == Joined {
			return t.Zero(size, x.Y)
		}
		return t.Zero(size, x.X)
	}
	switch x.Op { // D
	case Conjunction:
		return t.And(t.Zero(size, x.X), t.Zero(size, x.Y))
	case Disjunction:
		return t.Or(t.Zero(size, x.X), t.Zero(size, x.Y))
	case Choice:
		return t.Choose(x.X, t.Zero(size, x.Y), t.Zero(size, x.Z))
	}
	return t.make(Zeros, size, 0, 8*size, x, nil, nil)
}

// Sign is the lowest bytes of x, with their sign above them.
func (t *Terms) Sign(size int, x *Term) *Term {
	if size == 8 || int(x.Bits) < 8*size { // D
		return x
	}
	if n, ok := num(x); ok { // A
		return t.Num(signed(size, n))
	}
	if (x.Op == Joined || x.Op == Signs || x.Op == Zeros) && size <= int(x.Size) { // D
		if x.Op == Joined {
			return t.Sign(size, x.Y)
		}
		return t.Sign(size, x.X)
	}
	switch x.Op { // D
	case Conjunction:
		return t.And(t.Sign(size, x.X), t.Sign(size, x.Y))
	case Disjunction:
		return t.Or(t.Sign(size, x.X), t.Sign(size, x.Y))
	case Choice:
		return t.Choose(x.X, t.Sign(size, x.Y), t.Sign(size, x.Z))
	}
	return t.make(Signs, size, 0, 64, x, nil, nil)
}

func signed(size int, n uint64) uint64 {
	shift := 64 - 8*size
	return uint64(int64(n<<shift) >> shift)
}

// Join is x with its lowest bytes from y.
func (t *Terms) Join(size int, x, y *Term) *Term {
	if x.Op == Joined && int(x.Size) <= size { // D
		x = x.X
	}
	y = t.Zero(size, y)
	if n, ok := num(x); ok && n>>(8*size) == 0 { // D
		return y
	}
	return t.make(Joined, size, 0, 64, x, y, nil)
}

// Choose is y when c is 1 and z when it is 0.
func (t *Terms) Choose(c, y, z *Term) *Term {
	if n, ok := num(c); ok { // A
		if n != 0 {
			return y
		}
		return z
	}
	if y == z { // G
		return y
	}
	// G: a question that is asked by its opposite has the two sides changed.
	switch {
	case c.Op == Compared && c.Num&AboveGreater != 0, c.Op == ComparedF && c.Num&FloatUnordered != 0:
		return t.Choose(t.Xor(c, t.Num(1)), z, y)
	}
	if y.Op == Choice && y.X == c { // G
		y = y.Y
	}
	if z.Op == Choice && z.X == c { // G
		z = z.Z
	}
	if y == z {
		return y
	}
	return t.make(Choice, 0, 0, int(max(y.Bits, z.Bits)), c, y, z)
}

// Compare says whether two integers stand to each other in one of the ways.
func (t *Terms) Compare(ways uint64, x, y *Term) *Term { return t.compared(Compared, 0, ways, x, y) }

// CompareF says the same of two floats of the size.
func (t *Terms) CompareF(size int, ways uint64, x, y *Term) *Term {
	return t.compared(ComparedF, size, ways, t.Zero(size, x), t.Zero(size, y))
}

func (t *Terms) compared(op TermOp, size int, ways uint64, x, y *Term) *Term {
	all := uint64(allWays)
	if op == ComparedF {
		if x == y {
			// E: a float is neither less nor greater than itself. The question
			// stays one, also when no way or both ways are left: the two sides
			// of a comparison ask it with other ways, and get the same term.
			return t.make(op, size, ways&(FloatSame|FloatUnordered), 1, x, y, nil)
		}
		all = allFloatWays
	}
	if ways == 0 || ways == all { // E
		return t.Num(ways & 1)
	}
	if op == Compared {
		if x == y || both(x, y) { // A
			if ways&wayOf(x.Num, y.Num) != 0 {
				return t.Num(1)
			}
			return t.Num(0)
		}
	}
	if id(x) > id(y) { // E: the question is asked from the other side
		x, y = y, x
		if op == Compared {
			ways = ways&Same | swap(ways, BelowLess, AboveGreater) | swap(ways, BelowGreater, AboveLess)
		} else {
			ways = ways&(FloatSame|FloatUnordered) | swap(ways, FloatLess, FloatGreater)
		}
	}
	return t.make(op, size, ways, 1, x, y, nil)
}

func swap(ways, a, b uint64) uint64 {
	var out uint64
	if ways&a != 0 {
		out |= b
	}
	if ways&b != 0 {
		out |= a
	}
	return out
}

// wayOf is how two numbers stand to each other.
func wayOf(x, y uint64) uint64 {
	switch {
	case x == y:
		return Same
	case x < y && int64(x) < int64(y):
		return BelowLess
	case x < y:
		return BelowGreater
	case int64(x) < int64(y):
		return AboveLess
	default:
		return AboveGreater
	}
}

// Flag is SubSign, SubOver, AddOver or EvenBits, which only the flags of an
// instruction have.
func (t *Terms) Flag(op TermOp, x, y *Term) *Term { return t.make(op, 0, 0, 1, x, y, nil) }

// Float is an operation on floats of the size, which stays as it is: the
// processor knows what it means.
func (t *Terms) Float(op TermOp, size int, x, y *Term) *Term {
	from, to := size, 8*size
	switch op {
	case WidenF:
		from, to = 4, 64
	case NarrowF:
		from, to = 8, 32
	case ToInt:
		from, to = 8, 64
	case FromInt:
		from = 8
	}
	x = t.Zero(from, x)
	if y != nil {
		y = t.Zero(from, y)
	}
	return t.make(op, size, 0, to, x, y, nil)
}

// Split takes a term for a base and a number that is added to it.
func (t *Terms) Split(x *Term) (base *Term, offset int64) {
	if x.Op == Sum && x.Y.Op == Number {
		return x.X, int64(x.Y.Num)
	}
	if n, ok := num(x); ok {
		return nil, int64(n)
	}
	return x, 0
}

// Value works a term out as a number. The values that come from outside are
// asked of get: Start and Undefined by the term, and Loaded by the term with
// its address worked out.
func Value(x *Term, get func(leaf *Term, addr uint64) uint64) uint64 {
	seen := map[*Term]uint64{}
	var value func(x *Term) uint64
	value = func(x *Term) uint64 {
		if x == nil {
			return 0
		}
		if x.Op == Number {
			return x.Num
		}
		if v, ok := seen[x]; ok {
			return v
		}
		var v uint64
		switch x.Op {
		case Start, Undefined:
			v = get(x, 0)
		case Loaded:
			v = get(x, value(x.X))
		case Choice:
			if value(x.X) != 0 {
				v = value(x.Y)
			} else {
				v = value(x.Z)
			}
		default:
			v = work(x, value(x.X), value(x.Y))
		}
		seen[x] = v
		return v
	}
	return value(x)
}

func truth(b bool) uint64 {
	if b {
		return 1
	}
	return 0
}

// work works out an operation on two numbers.
func work(x *Term, a, b uint64) uint64 {
	size := int(x.Size)
	low := uint64(math.MaxUint64)
	if size > 0 && size < 8 {
		low = 1<<(8*size) - 1
	}
	switch x.Op {
	case Sum:
		return a + b
	case Difference:
		return a - b
	case Product:
		return a * b
	case HighProduct:
		high, _ := bits.Mul64(a, b)
		return high
	case Conjunction:
		return a & b
	case Disjunction:
		return a | b
	case Exclusive:
		return a ^ b
	case Complement:
		return ^a
	case Negative:
		return -a
	case ShiftLeft, ShiftRight, ShiftSign:
		return shifted(x.Op, a, b)
	case Quotient, Remainder, SignedQuotient, SignedRemainder:
		if b == 0 {
			return 0 // the term has no value: nothing asks for it
		}
		switch x.Op {
		case Quotient:
			return a / b
		case Remainder:
			return a % b
		case SignedQuotient:
			return uint64(int64(a) / int64(b))
		default:
			return uint64(int64(a) % int64(b))
		}
	case LowestBit:
		return uint64(bits.TrailingZeros64(a) & 63)
	case HighestBit:
		return uint64((bits.Len64(a) - 1) & 63)
	case Zeros:
		return a & low
	case Signs:
		return signed(size, a)
	case Joined:
		return a&^low | b&low
	case Compared:
		return truth(x.Num&wayOf(a, b) != 0)
	case SubSign:
		return (a - b) >> 63
	case SubOver:
		return ((a ^ b) & (a ^ (a - b))) >> 63
	case AddOver:
		return ((a ^ (a + b)) & (b ^ (a + b))) >> 63
	case EvenBits:
		return truth(bits.OnesCount8(uint8(a))%2 == 0)
	}
	return workFloat(x, a, b)
}

func workFloat(x *Term, a, b uint64) uint64 {
	if x.Size == 4 && x.Op != WidenF && x.Op != NarrowF && x.Op != FromInt {
		f, g := math.Float32frombits(uint32(a)), math.Float32frombits(uint32(b))
		switch x.Op {
		case ComparedF:
			return truth(x.Num&wayOfFloats(float64(f), float64(g)) != 0)
		case AddF:
			f += g
		case SubF:
			f -= g
		case MulF:
			f *= g
		case DivF:
			f /= g
		}
		return uint64(math.Float32bits(f))
	}
	f, g := math.Float64frombits(a), math.Float64frombits(b)
	switch x.Op {
	case ComparedF:
		return truth(x.Num&wayOfFloats(f, g) != 0)
	case AddF:
		f += g
	case SubF:
		f -= g
	case MulF:
		f *= g
	case DivF:
		f /= g
	case RootF:
		f = math.Sqrt(f)
	case WidenF:
		f = float64(math.Float32frombits(uint32(a)))
	case NarrowF:
		return uint64(math.Float32bits(float32(f)))
	case FromInt:
		if x.Size == 4 {
			return uint64(math.Float32bits(float32(int64(a))))
		}
		f = float64(int64(a))
	case ToInt:
		if !(f >= -1<<63 && f < 1<<63) {
			return 1 << 63
		}
		return uint64(int64(f))
	}
	return math.Float64bits(f)
}

func wayOfFloats(f, g float64) uint64 {
	switch {
	case f == g:
		return FloatSame
	case f < g:
		return FloatLess
	case f > g:
		return FloatGreater
	default:
		return FloatUnordered
	}
}

// Text is a term for people. Terms that are deep are cut.
func (t *Terms) Text(x *Term) string { return t.text(x, 8) }

func (t *Terms) text(x *Term, depth int) string {
	if x == nil {
		return "nothing"
	}
	if depth == 0 {
		return "..."
	}
	sub := func(y *Term) string { return t.text(y, depth-1) }
	switch x.Op {
	case Number:
		if x.Num > 1<<63 {
			return strconv.FormatInt(int64(x.Num), 10)
		}
		if x.Num >= 1<<16 {
			return fmt.Sprintf("%#x", x.Num)
		}
		return strconv.FormatUint(x.Num, 10)
	case Start, Undefined:
		return t.names[x.Num]
	case Loaded:
		return fmt.Sprintf("mem%d[%s]", 8*int(x.Size), sub(x.X))
	case Compared, ComparedF:
		list := []string{"==", "below+less", "below+greater", "above+less", "above+greater"}
		if x.Op == ComparedF {
			list = []string{"==", "<", ">", "unordered"}
		}
		var ways []string
		for i, w := range list {
			if x.Num>>i&1 != 0 {
				ways = append(ways, w)
			}
		}
		return "(" + sub(x.X) + " " + strings.Join(ways, "|") + " " + sub(x.Y) + ")"
	case Choice:
		return "(" + sub(x.X) + " ? " + sub(x.Y) + " : " + sub(x.Z) + ")"
	}
	if sign := map[TermOp]string{Sum: "+", Difference: "-", Product: "*", Conjunction: "&", Disjunction: "|", Exclusive: "^",
		ShiftLeft: "<<", ShiftRight: ">>", ShiftSign: ">>s", Quotient: "/", Remainder: "%", SignedQuotient: "/s", SignedRemainder: "%s"}[x.Op]; sign != "" {
		return "(" + sub(x.X) + " " + sign + " " + sub(x.Y) + ")"
	}
	name := map[TermOp]string{HighProduct: "mulhigh", Complement: "not", Negative: "neg", LowestBit: "lowest", HighestBit: "highest",
		Zeros: "low", Signs: "signed", Joined: "join", SubSign: "subsign", SubOver: "subover", AddOver: "addover", EvenBits: "even",
		AddF: "fadd", SubF: "fsub", MulF: "fmul", DivF: "fdiv", RootF: "fsqrt", WidenF: "widen", NarrowF: "narrow",
		FromInt: "tofloat", ToInt: "toint"}[x.Op]
	if x.Size != 0 {
		name += strconv.Itoa(8 * int(x.Size))
	}
	if x.Y == nil {
		return name + "(" + sub(x.X) + ")"
	}
	return name + "(" + sub(x.X) + ", " + sub(x.Y) + ")"
}
