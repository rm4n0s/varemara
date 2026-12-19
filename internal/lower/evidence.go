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
//
// Such a program has two probes of errors more, which no other program has
// (step 61.2): a fail statement hands the error that it made to
// runtime.evidenceFail, and every way out of a function that can fail and
// has a step hands the error that it returns, after the deferred calls and
// before its step leaves the route, to runtime.evidenceExit with the address
// of its frame. The runtime writes the tag that ran, and the route from the
// function to the tag when the error was made below the function.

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

// evidenceExit writes the call of runtime.evidenceExit with the error that
// the function returns, a variable or a constant, and the address of the
// frame of the function.
func (l *lowerer) evidenceExit(err Expr) {
	frame := &Convert{To: RawPtr, X: &AddrOf{X: l.framePlace()}}
	l.callRuntime(l.runtimeFunc("evidenceExit", nil, ErrorType, RawPtr), err, frame)
}
