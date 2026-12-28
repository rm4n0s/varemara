package lower

import (
	"sort"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/source"
)

// The counters of statements (SPEC §22.3, §25.4). When the build asks for
// them (Options.CoverFiles) the lowering puts a counter in front of every run
// of statements that are always executed together, in the files that it names:
// the first statement of a list of statements starts a run, and a statement
// that may leave the list (an if, a loop, a switch, a return, a break, a
// statement with a try, ...) ends it, so the statement after it starts the
// next. A counter is a word of 64 bits, a member of one array of the program
// (the global runtime.cover_counters), which is added to by an atomic
// operation, so that a program with threads has no race in its counters. The
// program has a table with the position of each as constant data
// (runtime.cover_positions), sorted by file, line and column, with the number
// of statements that it counts. In a program on a system, the body of
// runtime.coverEnd, which the end of the program calls, is a call of
// runtime.coverWrite, which writes them out (std/runtime/cover_hosted.vare,
// SPEC §22.3); in every other program it does nothing.
//
// A counter is made for each position once: the instances of a generic
// function share the counters of its source. Only the functions that the
// program reaches are lowered, so a function that nothing calls has none.
//
// Without Options.CoverFiles nothing here does anything: no counter, no
// table, no store.

// CoverPos is the place of the statements that one counter counts: the file as
// the program names it in a trace (Options.Files), the line and the column of
// the first statement and the line and the column of the end of the last, both
// from 1. The end is the first position after the statement. Stmts is how
// many statements the run has, the statements inside them not counted: they
// are in runs of their own.
//
// With Options.CoverDecisions a counter is also one of the two of a decision,
// how often it was true or false, or the one of a case of a switch (SPEC
// §22.3): Kind says which, the place is that of the decision or of the case,
// and a case has the place of its switch in SwitchLine and SwitchCol.
type CoverPos struct {
	File                  string
	Line, Col             int
	EndLine, EndCol       int
	Stmts                 int
	Kind                  CoverKind
	SwitchLine, SwitchCol int
	Text                  string // of a word of MC/DC: its conditions and its ways (mcdc.go)
}

// The symbols of a freestanding program with counters (SPEC §22.3): its
// counters lie between the first two, a word of 64 bits each in the order of
// the table; the table of their places is at the third, and the mode (0 for
// statements, 1 for decisions, 2 for MC/DC), an int, at the fourth.
const (
	CoverStart = "vr_cover_start"
	CoverEnd   = "vr_cover_end"
	CoverTable = "vr_cover_table"
	CoverMode  = "vr_cover_mode"
)

// A CoverKind is what a counter counts.
type CoverKind int

// The kinds of counters. The numbers are those of the table of the program,
// which the runtime reads (std/runtime, cover.vare).
const (
	CoverStatements CoverKind = iota // a run of statements
	CoverTrue                        // a decision that was true
	CoverFalse                       // a decision that was false
	CoverCase                        // a case of a switch that was taken
	CoverNoCase                      // the way past all cases of a switch without default
	CoverMCDC                        // the word of the ways through a decision, set by an atomic or (mcdc.go)
)

// coverLess orders the places of counters by file, then by their start, then
// by their end: the order of the table and of a profile.
func coverLess(a, b CoverPos) bool {
	switch {
	case a.File != b.File:
		return a.File < b.File
	case a.Line != b.Line:
		return a.Line < b.Line
	case a.Col != b.Col:
		return a.Col < b.Col
	case a.EndLine != b.EndLine:
		return a.EndLine < b.EndLine
	case a.EndCol != b.EndCol:
		return a.EndCol < b.EndCol
	}
	return a.Kind < b.Kind
}

// coverOn reports whether the program has counters at all.
func (l *lowerer) coverOn() bool { return l.opts.CoverFiles != nil }

// decisionsOn reports whether the program counts its decisions too.
func (l *lowerer) decisionsOn() bool { return l.coverOn() && l.opts.CoverDecisions }

// mcdcOn reports whether the program records the ways through its decisions
// too (mcdc.go).
func (l *lowerer) mcdcOn() bool { return l.decisionsOn() && l.opts.CoverMCDC }

// coverPlace returns the place of the source from from to to as a counter
// has it, and false when the file is not counted.
func (l *lowerer) coverPlace(from, to source.Pos) (CoverPos, bool) {
	a, b := l.set.Position(from), l.set.Position(to)
	if !a.IsValid() || !l.opts.CoverFiles[a.File] {
		return CoverPos{}, false
	}
	return CoverPos{File: l.fileName(a.File), Line: a.Line, Col: a.Col, EndLine: b.Line, EndCol: b.Col}, true
}

// addCounter returns the number of the counter at pos, which it makes the
// first time.
func (l *lowerer) addCounter(pos CoverPos) int {
	id, ok := l.coverIDs[pos]
	if !ok {
		if l.coverIDs == nil {
			l.coverIDs = map[CoverPos]int{}
		}
		id = len(l.prog.Counters)
		l.prog.Counters = append(l.prog.Counters, pos)
		l.coverIDs[pos] = id
		l.coverRefs = append(l.coverRefs, nil)
	}
	return id
}

// countStmt is the atomic addition of one to the counter id.
func (l *lowerer) countStmt(at source.Pos, id int) Stmt {
	return l.counterStmt(at, id, AtomicAdd, &Const{Typ: Uint64Type, Bits: 1})
}

// counterStmt is the atomic operation op on the counter id with the value v.
func (l *lowerer) counterStmt(at source.Pos, id int, op AtomicOp, v Expr) Stmt {
	g := l.counterGlobal()
	// The number is the place of the counter in the order of the lowering,
	// until writeCover sorts the table and gives it its place there.
	index := l.intConst(int64(id))
	l.coverRefs[id] = append(l.coverRefs[id], index)
	addr := &AddrOf{X: &IndexOf{X: &GlobalRef{Global: g}, Index: index}}
	return &Atomic{At: at, Op: op, Addr: addr, Args: []Expr{v}}
}

// decision counts the value of the condition cond, which was lowered from
// the source from from to to, when the program counts its decisions and the
// file is counted: cond goes into a variable, a counter counts it when it is
// true and another when it is false, and the variable is returned. A
// condition that is a constant of the program is no decision (SPEC §22.3).
func (l *lowerer) decision(from, to source.Pos, cond Expr) Expr {
	if !l.decisionsOn() {
		return cond
	}
	if _, constant := cond.(*Const); constant {
		return cond
	}
	pos, ok := l.coverPlace(from, to)
	if !ok {
		return cond
	}
	pos.Kind = CoverTrue
	yes := l.addCounter(pos)
	pos.Kind = CoverFalse
	no := l.addCounter(pos)
	v := l.newLocal("d", BoolType)
	ref := &LocalRef{Local: v}
	l.assign(ref, cond)
	v.Temp = true
	at := l.pos
	l.emit(&If{At: at, Cond: &Load{X: ref}, Then: []Stmt{l.countStmt(at, yes)}, Else: []Stmt{l.countStmt(at, no)}})
	return &Load{X: ref}
}

// condition lowers the condition of an if or a for, the one decision of the
// statement: an && or an || in it is no decision of its own.
func (l *lowerer) condition(e ast.Expr) Expr {
	if cond, ok := l.mcdcCondition(e); ok {
		return l.decision(e.Pos(), e.End(), cond)
	}
	l.inDecision++
	cond := l.expr(e)
	l.inDecision--
	return l.decision(e.Pos(), e.End(), cond)
}

// countCases counts the case of a switch that was taken, after the dispatch
// that set sel to its number, and the way past all cases (sel is -1) of a
// switch without default (SPEC §22.3).
func (l *lowerer) countCases(sw ast.Node, header source.Pos, clauses []*ast.CaseClause, sel *LocalRef, fallback int64) {
	if !l.decisionsOn() {
		return
	}
	of, ok := l.coverPlace(sw.Pos(), header)
	if !ok {
		return
	}
	for i, cc := range clauses {
		end := cc.Colon
		pos, _ := l.coverPlace(cc.Pos(), end)
		pos.Kind, pos.SwitchLine, pos.SwitchCol = CoverCase, of.Line, of.Col
		id := l.addCounter(pos)
		l.emit(&If{At: cc.Pos(), Cond: &Binary{Op: Eq, X: &Load{X: sel}, Y: l.intConst(int64(i))}, Then: []Stmt{l.countStmt(cc.Pos(), id)}})
	}
	if fallback < 0 {
		of.Kind, of.SwitchLine, of.SwitchCol = CoverNoCase, of.Line, of.Col
		id := l.addCounter(of)
		l.emit(&If{At: sw.Pos(), Cond: &Binary{Op: Eq, X: &Load{X: sel}, Y: l.intConst(-1)}, Then: []Stmt{l.countStmt(sw.Pos(), id)}})
	}
}

// A rangeCount is what counts the decision of a range loop: the variable
// that its body sets, and the counter of its true.
type rangeCount struct {
	ran *Local
	yes int
}

// rangeCounted lowers a range loop of a program that counts its decisions:
// the decision is true each time the loop runs its body and false when it ran
// over nothing (SPEC §22.3).
func (l *lowerer) rangeCounted(s *ast.RangeStmt, label string) bool {
	if !l.decisionsOn() {
		return false
	}
	pos, ok := l.coverPlace(s.Pos(), s.X.End())
	if !ok {
		return false
	}
	pos.Kind = CoverTrue
	yes := l.addCounter(pos)
	pos.Kind = CoverFalse
	no := l.addCounter(pos)
	ran := l.newLocal("ran", BoolType)
	ref := &LocalRef{Local: ran}
	l.assign(ref, &Const{Typ: BoolType})
	if l.rangeRan == nil {
		l.rangeRan = map[*ast.BlockStmt]rangeCount{}
	}
	l.rangeRan[s.Body] = rangeCount{ran: ran, yes: yes}
	l.rangeStmt(s, label)
	at := s.Pos()
	l.emit(&If{At: at, Cond: &Unary{Op: Not, X: &Load{X: ref}}, Then: []Stmt{l.countStmt(at, no)}})
	return true
}

// rangeBody starts the body of a range loop whose decision is counted.
func (l *lowerer) rangeBody(body *ast.BlockStmt) {
	rc, ok := l.rangeRan[body]
	if !ok {
		return
	}
	at := body.Pos()
	l.assign(&LocalRef{Local: rc.ran}, &Const{Typ: BoolType, Bits: 1})
	l.emit(l.countStmt(at, rc.yes))
}

// stmtsCounted is stmts for a build with counters: a counter in front of each
// run of the list.
func (l *lowerer) stmtsCounted(list []ast.Stmt) {
	start := 0
	for i, s := range list {
		if i == start {
			l.counter(list[start:])
		}
		l.stmt(s, "")
		l.sealBehind(s)
		if endsRun(s) {
			start = i + 1
		}
	}
}

// counter puts the counter of the run that starts at the first of the
// statements, if the file of the run is one of the files that are counted. The
// run goes to the first statement that ends it, that one included.
func (l *lowerer) counter(rest []ast.Stmt) {
	last := 0
	for last < len(rest)-1 && !endsRun(rest[last]) {
		last++
	}
	run := rest[:last+1]
	// A run of nothing but empty statements has nothing to count.
	stmts := 0
	for _, s := range run {
		if _, empty := s.(*ast.EmptyStmt); !empty {
			stmts++
		}
	}
	if stmts == 0 {
		return
	}
	pos, ok := l.coverPlace(run[0].Pos(), run[len(run)-1].End())
	if !ok {
		return
	}
	pos.Stmts = stmts
	l.emit(l.countStmt(run[0].Pos(), l.addCounter(pos)))
}

// endsRun reports whether the statement may leave the list that it stands
// in, or does not run in a line with what stands after it: the statement
// after it starts a run of its own.
func endsRun(s ast.Stmt) bool {
	switch x := s.(type) {
	case *ast.IfStmt, *ast.ForStmt, *ast.RangeStmt, *ast.SwitchStmt, *ast.TypeSwitchStmt,
		*ast.BranchStmt, *ast.ReturnStmt, *ast.FailStmt, *ast.LabeledStmt, *ast.BlockStmt:
		return true
	case *ast.ResumeStmt:
		// Its block may leave the function (a return, a fail, a try), and what
		// stands after it is not run then.
		return true
	case *ast.ExprStmt:
		// Calls to panic change the flow: Go's cover (endsBasicSourceBlock) takes
		// the name for the predefined function without a type check, as here.
		if call, ok := x.X.(*ast.CallExpr); ok {
			if id, ok := call.Fun.(*ast.Ident); ok && id.Name == "panic" && len(call.Args) == 1 {
				return true
			}
		}
	}
	// A try gives the error to the caller and ends the function.
	tries := false
	ast.Inspect(s, func(n ast.Node) bool {
		switch n.(type) {
		case *ast.TryExpr:
			tries = true
		case *ast.FuncLit:
			return false
		}
		return !tries
	})
	return tries
}

// counterGlobal returns the global with the counters, which it makes when the
// first counter is written. Its length is the number of counters that the
// program has when the lowering ends (writeCover).
func (l *lowerer) counterGlobal() *Global {
	if l.counters == nil {
		arr := &Array{Elem: Uint64Type}
		l.counters = &Global{Symbol: l.symbol(RuntimePath+"_cover_counters", "the counters of statements"), Type: arr}
		if l.opts.Freestanding {
			// The program sends them out by its own means (SPEC §22.3).
			l.counters.Names, l.counters.EndNames = []string{CoverStart}, []string{CoverEnd}
		}
		l.prog.Globals = append(l.prog.Globals, l.counters)
	}
	return l.counters
}

// coverPosType is the struct of one entry of the table of positions
// (runtime.coverPositions): the file, then the line and the column of the
// start and of the end, the number of statements, the kind, and the line and
// the column of the switch of a case.
func (l *lowerer) coverPosType() *Struct {
	st := &Struct{Name: l.unique(RuntimePath+"_coverPos", "the place of the statements of a counter"), Fields: []Field{{"File", l.StringType}, {"Line", l.IntType}, {"Col", l.IntType}, {"EndLine", l.IntType}, {"EndCol", l.IntType}, {"Stmts", l.IntType}, {"Kind", l.IntType}, {"SwitchLine", l.IntType}, {"SwitchCol", l.IntType}, {"Text", l.StringType}}}
	l.prog.Types = append(l.prog.Types, st)
	return st
}

// sortCounters puts the table of the counters in the order of coverLess, and
// gives each counter that the lowering wrote the number of its place there.
func (l *lowerer) sortCounters() {
	order := make([]int, len(l.prog.Counters))
	for i := range order {
		order[i] = i
	}
	sort.Slice(order, func(i, j int) bool { return coverLess(l.prog.Counters[order[i]], l.prog.Counters[order[j]]) })
	sorted := make([]CoverPos, len(order))
	for to, from := range order {
		sorted[to] = l.prog.Counters[from]
		for _, c := range l.coverRefs[from] {
			c.Bits = uint64(to)
		}
	}
	l.prog.Counters = sorted
}

// writeCoverEnd writes the body of runtime.coverEnd in a program with
// counters on a system, also one where no file is counted: a call of
// runtime.coverWrite, which writes the profile (std/runtime,
// cover_hosted.vare). Every other program keeps the body that does nothing.
func (l *lowerer) writeCoverEnd() {
	if end := l.bySymbol[RuntimePath+"_coverEnd"]; end != nil && l.coverWrite != nil && l.reached(end) {
		if end.Result != nil || len(end.Params) != 1 {
			if l.err == nil {
				l.err = errors.New(TagRuntimeMismatch, "a function of the package runtime does not have the signature that the compiler writes it with",
					"function", end.Name, "have", signatureString(end.Result, paramTypes(end.Params)), "want", signatureString(nil, []Type{l.ContextPtr}))
			}
			return
		}
		end.Locals = nil
		ctx := &Load{X: &LocalRef{Local: end.Params[0]}}
		end.Body = []Stmt{&CallStmt{At: end.Pos, Fn: &FuncAddr{Fn: l.coverWrite}, Args: []Expr{ctx}}, &Return{At: end.Pos}}
	}
	// The mode that the profile says: 2 for MC/DC, 1 for decisions, 0 for
	// statements.
	if mode := l.bySymbol[RuntimePath+"_coverMode"]; mode != nil && l.opts.CoverDecisions && l.reached(mode) {
		if !Same(mode.Result, l.IntType) || len(mode.Params) != 1 {
			if l.err == nil {
				l.err = errors.New(TagRuntimeMismatch, "a function of the package runtime does not have the signature that the compiler writes it with",
					"function", mode.Name, "have", signatureString(mode.Result, paramTypes(mode.Params)), "want", signatureString(l.IntType, []Type{l.ContextPtr}))
			}
			return
		}
		mode.Locals = nil
		value := int64(1)
		if l.opts.CoverMCDC {
			value = 2
		}
		mode.Body = []Stmt{&Return{At: mode.Pos, Value: l.intConst(value)}}
	}
}

// writeCover writes the length of the array of counters and the bodies of
// runtime.coverCount, runtime.coverCounters and runtime.coverPositions in a
// program with counters: the number of counters, the address of the array of
// their words and the address of the table with their places. The source of
// the runtime says that there are none (a program without counters keeps those
// bodies), and what is not reached is not written.
func (l *lowerer) writeCover() {
	if l.coverOn() {
		l.writeCoverEnd()
	}
	if l.counters != nil {
		l.counters.Type.(*Array).Len = int64(len(l.prog.Counters))
		l.sortCounters()
	}
	count := l.bySymbol[RuntimePath+"_coverCount"]
	words := l.bySymbol[RuntimePath+"_coverCounters"]
	table := l.bySymbol[RuntimePath+"_coverPositions"]
	if !l.coverOn() || l.counters == nil || count == nil || words == nil || table == nil {
		return
	}
	// A freestanding program has the table for "varemara cover -raw" also
	// when it does not read its counters itself.
	if !l.reached(count) && !l.reached(words) && !l.reached(table) && !l.opts.Freestanding {
		return
	}
	for _, f := range []struct {
		fn   *Func
		want Type
	}{{count, l.IntType}, {words, RawPtr}, {table, RawPtr}} {
		if !Same(f.fn.Result, f.want) || len(f.fn.Params) != 1 {
			if l.err == nil {
				l.err = errors.New(TagRuntimeMismatch, "a function of the package runtime does not have the signature that the compiler writes it with",
					"function", f.fn.Name, "have", signatureString(f.fn.Result, paramTypes(f.fn.Params)), "want", signatureString(f.want, []Type{l.ContextPtr}))
			}
			return
		}
	}
	st := l.coverPosType()
	arr := &Array{Len: int64(len(l.prog.Counters)), Elem: st}
	elems := make([]Static, len(l.prog.Counters))
	for i, p := range l.prog.Counters {
		elems[i] = &StaticList{Typ: st, Elems: []Static{l.stringStatic(p.File), l.intConst(int64(p.Line)), l.intConst(int64(p.Col)), l.intConst(int64(p.EndLine)), l.intConst(int64(p.EndCol)), l.intConst(int64(p.Stmts)), l.intConst(int64(p.Kind)), l.intConst(int64(p.SwitchLine)), l.intConst(int64(p.SwitchCol)), l.stringStatic(p.Text)}}
	}
	g := &Global{
		Symbol:   l.symbol(RuntimePath+"_cover_positions", "the places of the counters"),
		Type:     arr,
		ReadOnly: true,
		Init:     &StaticList{Typ: arr, Elems: elems},
	}
	l.prog.Globals = append(l.prog.Globals, g)
	if l.opts.Freestanding {
		// What "varemara cover -raw" reads from the executable: the table,
		// and the mode.
		g.Names = []string{CoverTable}
		mode := int64(0)
		switch {
		case l.opts.CoverMCDC:
			mode = 2
		case l.opts.CoverDecisions:
			mode = 1
		}
		l.prog.Globals = append(l.prog.Globals, &Global{
			Symbol:   l.symbol(RuntimePath+"_cover_mode", "what the counters count"),
			Type:     l.IntType,
			ReadOnly: true,
			Init:     l.intConst(mode),
			Names:    []string{CoverMode},
		})
	}
	bodies := []struct {
		fn    *Func
		value Expr
	}{
		{count, l.intConst(int64(len(l.prog.Counters)))},
		{words, &Convert{To: RawPtr, X: &AddrOf{X: &GlobalRef{Global: l.counters}}}},
		{table, &Convert{To: RawPtr, X: &AddrOf{X: &GlobalRef{Global: g}}}},
	}
	for _, b := range bodies {
		if l.reached(b.fn) {
			b.fn.Locals = nil
			b.fn.Body = []Stmt{&Return{At: b.fn.Pos, Value: b.value}}
		}
	}
}
