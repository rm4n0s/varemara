package lower

import (
	"strings"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/types"
)

// The functions of the library that are one instruction of the
// processor (SPEC §16.5). The package math declares Sqrt with a body
// that works the root out bit by bit, Go's, which is the reference:
// every processor that Varemara knows has the instruction, it gives the
// same bits (IEEE 754 asks for the correctly rounded root of both), and
// it is some sixty times faster. So the compiler writes the body of
// math.Sqrt as one Sqrt, as Go's compiler does for a call of it, and
// what the function has in the source is gone; the function sqrt next
// to it, which nothing replaces, stays for the tests to compare with.

// MathPath is the import path of the package whose function Sqrt is
// the instruction.
const MathPath = "math"

// instruction reports whether the function with the name given of the
// package with the path given is written by the compiler as one
// operation on its parameter, and which.
func instruction(path, name string) (Op, bool) {
	if path == MathPath && name == "Sqrt" {
		return Sqrt, true
	}
	return 0, false
}

// writeInstruction writes the body of fn as the operation op on its
// parameter, a float64, and returns the result. A function that does
// not have that parameter and that result is a mistake of the library.
func (l *lowerer) writeInstruction(fn *Func, op Op) {
	if len(fn.Params) != 2 || !Same(fn.Params[1].Type, Float64Type) || !Same(fn.Result, Float64Type) {
		if l.err == nil {
			l.err = errors.New(TagInstructionMismatch, "a function of the library that is one instruction does not have the signature that the compiler writes it with",
				"function", fn.Name, "have", signatureString(fn.Result, paramTypes(fn.Params)))
		}
		return
	}
	fn.Locals = nil
	fn.Body = []Stmt{&Return{At: fn.Pos, Value: &Unary{Op: op, X: &Load{X: &LocalRef{Local: fn.Params[1]}}}}}
}

// BitsPath is the import path of the package math/bits. A call of one of its
// functions that the processor has an instruction for, or a few, is written in
// the place of the call. The functions keep their bodies: whoever uses one as a
// value calls the body, which is how the tests of the package compare the two.
const BitsPath = "math/bits"

// inPlace returns the results of the call of the function obj with the
// arguments args as operations. obj is one of the functions of isInPlace. Each
// result is a variable of its own, worked out here: the caller may assign the
// first one to an argument.
func (l *lowerer) inPlace(obj *types.Func, args []Expr) []Expr {
	u64 := &Int{Bits: 64}
	n := func(v int64) Expr { return &Const{Typ: u64, Bits: uint64(v)} }
	op := func(op Op, x, y Expr) Expr { return &Binary{Op: op, X: x, Y: y} }
	count := func(x Expr) []Expr { return []Expr{l.temp(&Convert{To: l.IntType, X: x})} }
	for i := range args {
		args[i] = l.reuse(args[i])
	}
	x := args[0]
	name := obj.Name()
	if l.Word() != 8 && !strings.HasSuffix(name, "64") {
		name = strings.TrimSuffix(name, "32") + "32" // a uint has 32 bits
	}
	switch name {
	case "Mul", "Mul64":
		high := l.temp(op(MulHigh, x, args[1]))
		return []Expr{high, l.temp(op(Mul, x, args[1]))}
	case "Add", "Add64":
		y := args[1]
		sum := l.temp(op(Add, op(Add, x, y), args[2]))
		return []Expr{sum, l.temp(op(Shr, op(Or, op(And, x, y), op(AndNot, op(Or, x, y), sum)), n(63)))}
	case "Sub", "Sub64":
		y := args[1]
		diff := l.temp(op(Sub, op(Sub, x, y), args[2]))
		return []Expr{diff, l.temp(op(Shr, op(Or, op(AndNot, y, x), op(AndNot, diff, op(Xor, x, y))), n(63)))}
	case "Len", "Len64":
		return count(&Unary{Op: BitLen, X: x})
	case "Len32":
		return count(&Unary{Op: BitLen, X: l.reuse(l.temp(&Convert{To: u64, X: x}))})
	case "LeadingZeros", "LeadingZeros64":
		return count(op(Sub, n(64), &Unary{Op: BitLen, X: x}))
	case "LeadingZeros32":
		return count(op(Sub, n(32), &Unary{Op: BitLen, X: l.reuse(l.temp(&Convert{To: u64, X: x}))}))
	case "TrailingZeros", "TrailingZeros64":
		return count(&Unary{Op: TrailingZeros, X: x})
	}
	// TrailingZeros32: a bit above the 32 stops the count.
	wide := l.reuse(l.temp(op(Or, &Convert{To: u64, X: x}, n(1<<32))))
	return count(&Unary{Op: TrailingZeros, X: wide})
}

// isInPlace reports whether a call of obj is written by inPlace.
// The ones that work with a uint of two words have a body for one of 32 bits.
func (l *lowerer) isInPlace(obj *types.Func) bool {
	if obj.Pkg() == nil || obj.Pkg().Path() != BitsPath || obj.Signature().Recv() != nil {
		return false
	}
	wide, known := inPlaceNames[obj.Name()]
	return known && (l.Word() == 8 || !wide)
}

// inPlaceNames are the functions of math/bits that inPlace writes, with true for
// one that it writes only where a uint has 64 bits.
var inPlaceNames = map[string]bool{
	"Mul": true, "Mul64": false, "Add": true, "Add64": false, "Sub": true, "Sub64": false,
	"Len": false, "Len64": false, "Len32": false, "LeadingZeros": false, "LeadingZeros64": false,
	"TrailingZeros": false, "TrailingZeros64": false, "TrailingZeros32": false,
}

// TagInstructionMismatch is the tag of the error that Lower returns
// when a function of the library that the compiler writes as one
// instruction does not have the parameter and the result of it.
const TagInstructionMismatch = "InstructionMismatch"
