package lower

import (
	"strings"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/types"
)

// The evidence of the tests (SPEC §28.3). The program of "varemara test
// -evidence" keeps the runs of its tests and writes what they did into a
// channel of its own (std/runtime, evidence_hosted.vare). The runtime asks
// runtime.EvidenceBuild whether it is such a program. The compiler answers
// a call of it with a constant (known, cpu.go), so the side of an if
// statement that asks it alone and cannot run is not lowered, and writes
// the body that answers true for a call through a function value, as it
// writes those of runtime.siteCount (site.go). Every other program keeps
// the body of the source.
//
// Such a program has two probes of errors more, which no other program has
// (step 61.2): a fail statement hands the error that it made to
// runtime.evidenceFail, and every way out of a function that can fail and
// has a step hands the error that it returns, after the deferred calls and
// before its step leaves the route, to runtime.evidenceExit with the address
// of its frame. The runtime writes the tag that ran, and the route from the
// function to the tag when the error was made below the function.

// evidenceBuild is the function of the runtime that says whether the
// program was built with evidence.
const evidenceBuild = "EvidenceBuild"

// isEvidenceBuild reports whether obj is runtime.EvidenceBuild.
func isEvidenceBuild(obj *types.Func) bool {
	return obj != nil && obj.Pkg() != nil && obj.Pkg().Path() == RuntimePath && obj.Name() == evidenceBuild && obj.Signature().Recv() == nil
}

// evidenceConst is what runtime.EvidenceBuild answers in this program.
func (l *lowerer) evidenceConst() *Const {
	c := &Const{Typ: BoolType}
	if l.opts.Evidence {
		c.Bits = 1
	}
	return c
}

// writeEvidence writes the body of runtime.EvidenceBuild in a program with
// Options.Evidence that reaches it.
func (l *lowerer) writeEvidence() {
	fn := l.bySymbol[RuntimePath+"_"+evidenceBuild]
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

// The checks (step 61.4). In a program with evidence, a check that a test
// file makes says where it stands: the compiler writes the place of each one,
// its file, its line and its column, into a table (runtime.EvidenceSite), and
// the place goes with the check to the runtime. A check is a call of the
// method HasRoute of an error, a route case of a switch on an error, and a call
// of a question of destiny that names a route: Tree.HasRoute, Tree.Find,
// Tree.Only, Tree.Ends, Tree.EndsIn and Leaf.HasRoute. For the first two the
// compiler writes "if found { runtime.evidenceCheckError(err, r, &place) }"
// after the check; for a question it puts the address of the place into the
// word of the context that a call of a function with //vare:caller fills
// (noteCaller), which the question takes with runtime.EvidenceQuery, and
// empties the word when the call returns, so that no question asked elsewhere
// finds it. The files that check are the test files and the files that import
// "testing" (step 64.4), which are helpers of tests in a package of their own.
// A check in any other file, or in a program without evidence, has
// none of this: what the code of the package does with errors and trees for
// itself is no check of a test.

// destinyQueries are the questions of destiny that are checks, by the type of
// their receiver and their name.
var destinyQueries = map[string]bool{
	"Tree.HasRoute": true,
	"Tree.Find":     true,
	"Tree.Only":     true,
	"Tree.Ends":     true,
	"Tree.EndsIn":   true,
	"Leaf.HasRoute": true,
}

// isDestinyQuery reports whether obj is one of destinyQueries.
func isDestinyQuery(obj *types.Func) bool {
	if obj == nil || obj.Pkg() == nil || obj.Pkg().Path() != "destiny" {
		return false
	}
	recv := obj.Signature().Recv()
	if recv == nil {
		return false
	}
	t := recv.Type()
	if p, ok := t.(*types.Pointer); ok {
		t = p.Elem()
	}
	named, ok := t.(*types.Named)
	if !ok {
		return false
	}
	return destinyQueries[named.Obj().Name()+"."+obj.Name()]
}

// noteTestHelpers notes the files of a package that import "testing": what they
// check, they check for the test that calls them.
func (l *lowerer) noteTestHelpers(pkg Package) {
	if !l.opts.Evidence {
		return
	}
	for _, file := range pkg.Result.Files() {
		for _, imp := range file.Imports {
			if imp.Path.Value != `"testing"` {
				continue
			}
			if l.testHelpers == nil {
				l.testHelpers = map[string]bool{}
			}
			l.testHelpers[l.set.Position(file.Package).File] = true
		}
	}
}

// checkSite returns the address of the place of the check at pos in the table,
// or nil when the check is not one: the program has no evidence, or pos is
// neither in a test file nor in one that imports "testing".
func (l *lowerer) checkSite(pos source.Pos) Expr {
	if !l.opts.Evidence {
		return nil
	}
	at := l.set.Position(pos)
	if !at.IsValid() || !strings.HasSuffix(at.File, "_test.vare") && !l.testHelpers[at.File] {
		return nil
	}
	p := SitePos{File: l.fileName(at.File), Line: at.Line, Col: at.Col}
	id, ok := l.checkIDs[p]
	if !ok {
		if l.checkIDs == nil {
			l.checkIDs = map[SitePos]int{}
		}
		id = len(l.checkPlaces)
		l.checkPlaces = append(l.checkPlaces, p)
		l.checkIDs[p] = id
	}
	if l.checkTable == nil {
		st := &Struct{Name: l.unique(RuntimePath+"_evidenceSite", "the place of a check"), Fields: []Field{{"File", StringType}, {"Line", IntType}, {"Col", IntType}}}
		l.prog.Types = append(l.prog.Types, st)
		l.checkTable = &Global{Symbol: l.symbol(RuntimePath+"_evidence_sites", "the places of the checks"), Type: &Array{Elem: st}, ReadOnly: true}
		l.prog.Globals = append(l.prog.Globals, l.checkTable)
	}
	return &Convert{To: RawPtr, X: &AddrOf{X: &IndexOf{X: &GlobalRef{Global: l.checkTable}, Index: intConst(int64(id))}}}
}

// evidenceCheck writes, after a check of the error err for the route r whose
// answer is found, the call of runtime.evidenceCheckError with the place of
// the check, when it is one. All three are stable.
func (l *lowerer) evidenceCheck(pos source.Pos, err, r, found Expr) {
	site := l.checkSite(pos)
	if site == nil {
		return
	}
	then := l.block(func() {
		l.callRuntime(l.runtimeFunc("evidenceCheckError", nil, ErrorType, StringType, RawPtr), err, r, site)
	})
	l.emit(&If{At: l.pos, Cond: found, Then: then})
}

// setQuerySite puts the place of the check into the context before a call of a
// question of destiny, and clearQuerySite takes it out when the call returns.
func (l *lowerer) setQuerySite(site Expr) {
	l.assign(&FieldOf{X: &Deref{Ptr: &Load{X: &LocalRef{Local: l.ctx}}}, Index: contextCaller}, site)
}

func (l *lowerer) clearQuerySite() {
	l.assign(&FieldOf{X: &Deref{Ptr: &Load{X: &LocalRef{Local: l.ctx}}}, Index: contextCaller}, zero(RawPtr))
}

// writeEvidenceSites writes the length and the places of the table of the
// checks, and the bodies of runtime.evidenceSites and
// runtime.evidenceSiteCount, which give the runtime its address and its
// length. The source of the runtime says that there are none (a program
// without checks keeps those bodies).
func (l *lowerer) writeEvidenceSites() {
	if l.checkTable == nil {
		return
	}
	arr := l.checkTable.Type.(*Array)
	arr.Len = int64(len(l.checkPlaces))
	st := arr.Elem.(*Struct)
	elems := make([]Static, len(l.checkPlaces))
	for i, p := range l.checkPlaces {
		elems[i] = &StaticList{Typ: st, Elems: []Static{l.stringStatic(p.File), intConst(int64(p.Line)), intConst(int64(p.Col))}}
	}
	l.checkTable.Init = &StaticList{Typ: arr, Elems: elems}
	sites := l.bySymbol[RuntimePath+"_evidenceSites"]
	count := l.bySymbol[RuntimePath+"_evidenceSiteCount"]
	if sites == nil || count == nil || !l.reached(sites) && !l.reached(count) {
		return
	}
	for _, f := range []struct {
		fn   *Func
		want Type
	}{{count, IntType}, {sites, RawPtr}} {
		if !Same(f.fn.Result, f.want) || len(f.fn.Params) != 1 {
			if l.err == nil {
				l.err = errors.New(TagRuntimeMismatch, "a function of the package runtime does not have the signature that the compiler writes it with",
					"function", f.fn.Name, "have", signatureString(f.fn.Result, paramTypes(f.fn.Params)), "want", signatureString(f.want, []Type{ContextPtr}))
			}
			return
		}
	}
	sites.Locals, count.Locals = nil, nil
	count.Body = []Stmt{&Return{At: count.Pos, Value: intConst(int64(len(l.checkPlaces)))}}
	sites.Body = []Stmt{&Return{At: sites.Pos, Value: &Convert{To: RawPtr, X: &AddrOf{X: &GlobalRef{Global: l.checkTable}}}}}
}
