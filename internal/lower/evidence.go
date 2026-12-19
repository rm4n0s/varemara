package lower

import (
	"github.com/rm4n0s/errors"
)

// The evidence of the tests (SPEC §28.3). The program of "varemara test
// -evidence" keeps the runs of its tests and writes what they did into a
// channel of its own (std/runtime, evidence_hosted.vare). The runtime asks
// runtime.evidenceBuild whether it is such a program; its source answers
// false, and the compiler writes the body that answers true, as it writes
// those of runtime.siteCount (site.go). Every other program keeps the body
// of the source.

// writeEvidence writes the body of runtime.evidenceBuild in a program with
// Options.Evidence that reaches it.
func (l *lowerer) writeEvidence() {
	fn := l.bySymbol[RuntimePath+"_evidenceBuild"]
	if !l.opts.Evidence || fn == nil || !l.reached(fn) {
		return
	}
	if !Same(fn.Result, BoolType) || len(fn.Params) != 1 {
		if l.err == nil {
			l.err = errors.New(TagRuntimeMismatch, "a function of the package runtime does not have the signature that the compiler writes it with",
				"function", fn.Name, "have", signatureString(fn.Result, paramTypes(fn.Params)), "want", signatureString(BoolType, []Type{ContextPtr}))
		}
		return
	}
	fn.Locals = nil
	fn.Body = []Stmt{&Return{At: fn.Pos, Value: &Const{Typ: BoolType, Bits: 1}}}
}
