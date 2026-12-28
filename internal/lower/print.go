package lower

import (
	"github.com/rm4n0s/errors"
)

// StrconvPath is the import path of the package of the standard library
// that writes the floats of print and println (SPEC §4.4): a program that
// prints a float has it, whether a package imports it or not.
const StrconvPath = "internal/strconv"

// floatPrinter returns strconv.printFloat, which takes the float as a
// float64 and the number of bits of its type, and writes the shortest
// text that reads back as that float. In a program that has the package
// the function is the one declared there, and a signature that is not
// this one is an error of the compiler with the tag RuntimeMismatch; so
// is a whole program, one with a runtime, that prints a float and has no
// such function. A piece of a program without a runtime, in a test, gets
// a function without a body.
func (l *lowerer) floatPrinter() *Func {
	if l.printFloat != nil {
		return l.reach(l.printFloat)
	}
	params := []Type{Float64Type, l.IntType}
	name := StrconvPath + ".printFloat"
	symbol := symbolPrefix(StrconvPath) + "_printFloat"
	fn := l.bySymbol[symbol]
	if fn == nil {
		if l.hasRuntime && l.err == nil {
			l.err = errors.New(TagRuntimeMismatch, "the program prints a float and has no function of the package internal/strconv that writes it",
				"function", name, "want", signatureString(nil, append([]Type{l.ContextPtr}, params...)))
		}
		fn = &Func{Symbol: symbol, Name: name}
		fn.Params = append(fn.Params, &Local{Name: "ctx", Type: l.ContextPtr})
		for i, param := range []string{"v", "bitSize"} {
			fn.Params = append(fn.Params, &Local{Name: param, Type: params[i]})
		}
		l.symbols[symbol] = "the function " + fn.Name
		l.bySymbol[symbol] = fn
		l.prog.Funcs = append(l.prog.Funcs, fn)
	} else {
		same := fn.Result == nil && len(fn.Params) == len(params)+1
		for i := 0; same && i < len(params); i++ {
			same = Same(fn.Params[i+1].Type, params[i])
		}
		if !same && l.err == nil {
			l.err = errors.New(TagRuntimeMismatch, "a function of the package internal/strconv does not have the signature that the compiler calls it with",
				"function", fn.Name, "have", signatureString(fn.Result, paramTypes(fn.Params)), "want", signatureString(nil, append([]Type{l.ContextPtr}, params...)))
		}
	}
	l.printFloat = fn
	return l.reach(fn)
}
