package lower

import "github.com/rm4n0s/errors"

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

// TagInstructionMismatch is the tag of the error that Lower returns
// when a function of the library that the compiler writes as one
// instruction does not have the parameter and the result of it.
const TagInstructionMismatch = "InstructionMismatch"
