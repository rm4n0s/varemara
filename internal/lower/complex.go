package lower

import (
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/types"
)

// Complex numbers (SPEC §24.5). The checker knows them (step 39.1); the
// lowering does not yet: step 39.2 makes a complex number two floats. Until
// then a program that has one gets a diagnostic at each place that has one,
// and is not built. A complex constant that is only the argument of real,
// imag or a conversion to a real type never reaches the lowering (the
// checker has folded it), so it is no problem.

// complexNotYetText is the diagnostic of a complex number in the program.
const complexNotYetText = "complex numbers are not built yet (step 39.2): the checker knows %s, the lowering does not"

// isComplexType reports whether t is a complex type, typed or not.
func isComplexType(t types.Type) bool {
	if t == nil {
		return false
	}
	b, ok := t.Underlying().(*types.Basic)
	return ok && b.Info()&types.IsComplex != 0
}

// complexNotYet says at pos that the program uses a complex number: what is
// "the type complex128", "the built-in real" and the like. A place gets one
// diagnostic however often it is lowered.
func (l *lowerer) complexNotYet(pos source.Pos, what string) {
	if l.complexAt == nil {
		l.complexAt = map[source.Pos]bool{}
	}
	if l.complexAt[pos] {
		return
	}
	l.complexAt[pos] = true
	l.diags.Add(pos, complexNotYetText, what)
}

// noComplex reports, at pos, that a type has a complex type in it: a map
// with complex keys, an array of complex numbers.
func (l *lowerer) noComplex(pos source.Pos, t types.Type) {
	if types.ContainsComplex(t) {
		l.complexNotYet(pos, "the type "+t.String())
	}
}

// noComplexInSignature does so for the receiver, the parameters and the
// results of a function.
func (l *lowerer) noComplexInSignature(pos source.Pos, sig *types.Signature) {
	if recv := sig.Recv(); recv != nil {
		l.noComplex(pos, recv.Type())
	}
	for _, tuple := range []*types.Tuple{sig.Params(), sig.Results()} {
		for i := 0; i < tuple.Len(); i++ {
			l.noComplex(pos, tuple.At(i).Type())
		}
	}
}
