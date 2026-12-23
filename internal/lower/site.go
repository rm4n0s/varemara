package lower

import (
	"strings"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/types"
)

// The source position of a memory operation (SPEC §27.2). In the program of
// a test that keeps a history (Options.Sites) each call that is a memory
// operation of the source carries the number of its position in
// Program.Sites (CallStmt.Site): the calls of the runtime that new, make,
// clone, here, free and freeAll come to, the free of an error that nothing
// holds any more, and a call of Alloc, Free, Resize or FreeAll of an
// allocator. The number is a mark on the call, and the lowering delivers it
// (step 55.2) in shared code, so that both backends do the same: each step
// has a word after its Frame, and a call with a number writes it there
// before the call and writes NoSite after it. The allocator that the call
// reaches finds the word in the frame of the innermost step of its route
// (runtime.CaptureSited), which is the function that holds the operation
// that it was asked for: a nested operation of another function writes the
// word of that function, so nothing is saved or restored by hand, the word
// belongs to the thread that runs the function, and what the tracker does
// for itself writes the frames of the tracker. A helper without a number
// (the runtime, a package without steps) leaves the word of its caller as
// the operation of that caller set it, so it works for that operation.
//
// Without Options.Sites nothing here does anything: no number, no table, no
// word, no store.

// memoryOps are the functions of the runtime whose calls are memory
// operations: the ones that get memory from an allocator, give it back, or
// give back the memory of a value that holds its allocator.
var memoryOps = map[string]bool{
	"alloc": true, "tryAlloc": true, "makeSlice": true, "tryMakeSlice": true,
	"dealloc": true, "freeAll": true,
	"mapMake": true, "mapFree": true, "freeDynamic": true,
	"cloneEnv": true, "tryCloneEnv": true, "freeFunc": true,
	"herePlace": true, "tryHerePlace": true, "freePlace": true,
	"freeError": true,
}

// allocatorMethods are the methods of an allocator (SPEC §11.4) whose direct
// call is a memory operation.
var allocatorMethods = map[string]bool{"Alloc": true, "Free": true, "Resize": true, "FreeAll": true}

// siteOf returns the number of the site of the source position pos, which it
// adds to the table when it is not there: NoSite when the program has no
// table, and for a helper of the runtime or of a package without steps,
// which works for the operation that called it; SiteUnavailable when the
// position is not known.
func (l *lowerer) siteOf(pos source.Pos) int {
	if !l.opts.Sites || l.noStep[l.path] {
		return NoSite
	}
	at := l.set.Position(pos)
	if !at.IsValid() {
		return SiteUnavailable
	}
	site := SitePos{File: l.fileName(at.File), Line: at.Line, Col: at.Col}
	if id, ok := l.siteIDs[site]; ok {
		return id
	}
	if l.siteIDs == nil {
		l.siteIDs = map[SitePos]int{}
	}
	l.prog.Sites = append(l.prog.Sites, site)
	id := len(l.prog.Sites)
	l.siteIDs[site] = id
	return id
}

// memorySite returns the site that a call of the runtime function fn that is
// being written carries: the one that the builtin being lowered gave
// (l.site), and otherwise the one of the statement, which is where the
// implicit cleanup of a block stands. NoSite when fn is no memory operation.
func (l *lowerer) memorySite(fn *Func) int {
	if !l.opts.Sites || !memoryOps[strings.TrimPrefix(fn.Symbol, RuntimePath+"_")] {
		return NoSite
	}
	if l.site != NoSite {
		return l.site
	}
	return l.siteOf(l.pos)
}

// atSite makes the position of the call e the site of the memory operations
// that are written until the function that it returns is called: that of a
// builtin that is a memory operation, as the source wrote it, which is also
// where the call of a deferred builtin is written again. The operands of e are
// lowered inside, so an operation that is nested there and has a site of its
// own, as a deferred call or a call of an allocator, keeps it.
func (l *lowerer) atSite(e ast.Expr) (restore func()) {
	saved := l.site
	if l.opts.Sites {
		l.site = l.siteOf(e.Pos())
	}
	return func() { l.site = saved }
}

// allocatorCallSite returns the site of the call e if it is a call of a
// method of an allocator, "a.Alloc(...)": the method has the name of one of
// the four of an allocator, and the type of the receiver is one that can be
// used as a mem.Allocator, an interface or a type with its methods.
func (l *lowerer) allocatorCallSite(e *ast.CallExpr, sel *ast.SelectorExpr, s *types.Selection) int {
	if !l.opts.Sites || !allocatorMethods[s.Method().Name()] {
		return NoSite
	}
	iface, ok := l.allocatorIface()
	if !ok {
		return NoSite
	}
	recv := l.typeOf(sel.X)
	if recv == nil || !types.Implements(recv, iface) && !types.Implements(types.NewPointer(recv), iface) {
		return NoSite
	}
	return l.siteOf(e.Pos())
}

// allocatorIface returns the interface mem.Allocator of the program.
func (l *lowerer) allocatorIface() (*types.Interface, bool) {
	t := l.allocatorType()
	if t == nil {
		return nil, false
	}
	iface, ok := t.Underlying().(*types.Interface)
	return iface, ok
}

// siteFrameType is the type of the frame variable of a step in a program with
// sites: the Frame (SPEC §21), which is what the context points to, and one
// word behind it, the number of the memory operation that the function is
// asking for now, NoSite between two of them. The runtime reads the word at the
// offset of the end of a Frame (runtime.frameSite).
func (l *lowerer) siteFrameType() *Struct {
	if l.siteFrame == nil {
		l.siteFrame = &Struct{Name: l.unique(RuntimePath+"_siteFrame", "the frame of a step, with the site of its memory operation"), Fields: []Field{{"frame", l.FrameType}, {"site", l.IntType}}}
		l.prog.Types = append(l.prog.Types, l.siteFrame)
	}
	return l.siteFrame
}

// siteWord returns the word of the site in the frame of the function being
// lowered, which has a frame and Options.Sites.
func (l *lowerer) siteWord() Place {
	return &FieldOf{X: &LocalRef{Local: l.frame}, Index: 1}
}

// emitSited adds the call to the statements with the number of its site in
// the frame of the function before it, and NoSite after it. A function
// that is no step (a package without steps, the runtime) has no word: its
// operations carry no number (siteOf). A program with no frames at all (a piece
// of a program, in a test) has none either.
func (l *lowerer) emitSited(call *CallStmt) {
	if l.frame == nil {
		*l.cur = append(*l.cur, call)
		return
	}
	// The store of NoSite that the call before it left is the one that this
	// store takes the place of: nothing runs between them.
	if n := len(*l.cur); n > 0 && l.noSite != nil && (*l.cur)[n-1] == Stmt(l.noSite) {
		*l.cur = (*l.cur)[:n-1]
	}
	l.noSite = &Assign{At: call.At, Dst: l.siteWord(), Src: l.intConst(int64(NoSite))}
	*l.cur = append(*l.cur, &Assign{At: call.At, Dst: l.siteWord(), Src: l.intConst(int64(call.Site))}, call, l.noSite)
}

// sitePosType is the struct of one entry of the table that the program holds
// (runtime.sitePositions): the file, the line and the column, which are the
// fields of a SitePos.
func (l *lowerer) sitePosType() *Struct {
	st := &Struct{Name: l.unique(RuntimePath+"_sitePos", "the position of a memory operation"), Fields: []Field{{"File", l.StringType}, {"Line", l.IntType}, {"Col", l.IntType}}}
	l.prog.Types = append(l.prog.Types, st)
	return st
}

// writeSites writes the bodies of runtime.siteCount and
// runtime.sitePositions in the program of a test that keeps a history: the
// number of entries of the table of the positions, and the address of a
// constant array with them, the entry of the number n at the place n-1. The
// source of the runtime says that there are none (a program without
// Options.Sites keeps those bodies), and what is not reached is not
// written.
func (l *lowerer) writeSites() {
	count := l.bySymbol[RuntimePath+"_siteCount"]
	table := l.bySymbol[RuntimePath+"_sitePositions"]
	if !l.opts.Sites || count == nil || table == nil || !l.reached(count) && !l.reached(table) {
		return
	}
	for _, f := range []struct {
		fn   *Func
		want Type
	}{{count, l.IntType}, {table, RawPtr}} {
		if !Same(f.fn.Result, f.want) || len(f.fn.Params) != 1 {
			if l.err == nil {
				l.err = errors.New(TagRuntimeMismatch, "a function of the package runtime does not have the signature that the compiler writes it with",
					"function", f.fn.Name, "have", signatureString(f.fn.Result, paramTypes(f.fn.Params)), "want", signatureString(f.want, []Type{l.ContextPtr}))
			}
			return
		}
	}
	st := l.sitePosType()
	arr := &Array{Len: int64(len(l.prog.Sites)), Elem: st}
	elems := make([]Static, len(l.prog.Sites))
	for i, p := range l.prog.Sites {
		elems[i] = &StaticList{Typ: st, Elems: []Static{l.stringStatic(p.File), l.intConst(int64(p.Line)), l.intConst(int64(p.Col))}}
	}
	g := &Global{
		Symbol:   l.symbol(RuntimePath+"_site_positions", "the positions of the memory operations"),
		Type:     arr,
		ReadOnly: true,
		Init:     &StaticList{Typ: arr, Elems: elems},
	}
	l.prog.Globals = append(l.prog.Globals, g)
	count.Locals, table.Locals = nil, nil
	count.Body = []Stmt{&Return{At: count.Pos, Value: l.intConst(int64(len(l.prog.Sites)))}}
	table.Body = []Stmt{&Return{At: table.Pos, Value: &Convert{To: RawPtr, X: &AddrOf{X: &GlobalRef{Global: g}}}}}
}

// writeStepSymbols writes the bodies of runtime.stepSymbolCount and
// runtime.stepSymbols in a program with Options.Correlate: the number of the
// functions that are steps, and the address of a constant array with, for each,
// its name in C and the address of its description (the FuncDesc of its
// frame). The callback of the address sanitizer finds the steps of the stack of
// a report by these names (SPEC §27.4). The source of the runtime says that
// there are none, and what is not reached is not written.
func (l *lowerer) writeStepSymbols() {
	count := l.bySymbol[RuntimePath+"_stepSymbolCount"]
	table := l.bySymbol[RuntimePath+"_stepSymbols"]
	if !l.opts.Sites || !l.opts.Correlate || count == nil || table == nil || !l.reached(count) && !l.reached(table) {
		return
	}
	for _, f := range []struct {
		fn   *Func
		want Type
	}{{count, l.IntType}, {table, RawPtr}} {
		if !Same(f.fn.Result, f.want) || len(f.fn.Params) != 1 {
			if l.err == nil {
				l.err = errors.New(TagRuntimeMismatch, "a function of the package runtime does not have the signature that the compiler writes it with",
					"function", f.fn.Name, "have", signatureString(f.fn.Result, paramTypes(f.fn.Params)), "want", signatureString(f.want, []Type{l.ContextPtr}))
			}
			return
		}
	}
	// In the order of the functions of the program, so that the table is the
	// same in every build.
	var fns []*Func
	for _, fn := range l.prog.Funcs {
		if _, ok := l.stepOf[fn]; ok {
			fns = append(fns, fn)
		}
	}
	st := &Struct{Name: l.unique(RuntimePath+"_stepSymbol", "the name in C of a function that is a step, and its description"), Fields: []Field{{"Symbol", l.StringType}, {"Desc", RawPtr}}}
	l.prog.Types = append(l.prog.Types, st)
	arr := &Array{Len: int64(len(fns)), Elem: st}
	elems := make([]Static, len(fns))
	for i, fn := range fns {
		entry := &StaticList{Typ: st, Elems: []Static{l.stringStatic(fn.Symbol), &GlobalAddr{Global: l.stepOf[fn]}}}
		if l.stepNames == nil {
			l.stepNames = map[*Func]*StaticList{}
		}
		l.stepNames[fn] = entry
		elems[i] = entry
	}
	g := &Global{
		Symbol:   l.symbol(RuntimePath+"_step_symbols", "the names in C of the functions that are steps"),
		Type:     arr,
		ReadOnly: true,
		Init:     &StaticList{Typ: arr, Elems: elems},
	}
	l.prog.Globals = append(l.prog.Globals, g)
	count.Locals, table.Locals = nil, nil
	count.Body = []Stmt{&Return{At: count.Pos, Value: l.intConst(int64(len(fns)))}}
	table.Body = []Stmt{&Return{At: table.Pos, Value: &Convert{To: RawPtr, X: &AddrOf{X: &GlobalRef{Global: g}}}}}
}
