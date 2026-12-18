package lower

import (
	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/ast"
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
// (runtime.cover_positions); nothing is written when the program ends.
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
// from 1. The end is the first position after the statement.
type CoverPos struct {
	File            string
	Line, Col       int
	EndLine, EndCol int
}

// coverOn reports whether the program has counters at all.
func (l *lowerer) coverOn() bool { return l.opts.CoverFiles != nil }

// stmtsCounted is stmts for a build with counters: a counter in front of each
// run of the list.
func (l *lowerer) stmtsCounted(list []ast.Stmt) {
	start := 0
	for i, s := range list {
		if i == start {
			l.counter(list[start:])
		}
		l.stmt(s, "")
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
	real := false
	for _, s := range run {
		if _, empty := s.(*ast.EmptyStmt); !empty {
			real = true
		}
	}
	if !real {
		return
	}
	from := l.set.Position(run[0].Pos())
	to := l.set.Position(run[len(run)-1].End())
	if !from.IsValid() || !l.opts.CoverFiles[from.File] {
		return
	}
	pos := CoverPos{File: l.fileName(from.File), Line: from.Line, Col: from.Col, EndLine: to.Line, EndCol: to.Col}
	id, ok := l.coverIDs[pos]
	if !ok {
		if l.coverIDs == nil {
			l.coverIDs = map[CoverPos]int{}
		}
		id = len(l.prog.Counters)
		l.prog.Counters = append(l.prog.Counters, pos)
		l.coverIDs[pos] = id
	}
	g := l.counterGlobal()
	addr := &AddrOf{X: &IndexOf{X: &GlobalRef{Global: g}, Index: intConst(int64(id))}}
	l.emit(&Atomic{At: run[0].Pos(), Op: AtomicAdd, Addr: addr, Args: []Expr{&Const{Typ: Uint64Type, Bits: 1}}})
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
		l.prog.Globals = append(l.prog.Globals, l.counters)
	}
	return l.counters
}

// coverPosType is the struct of one entry of the table of positions
// (runtime.coverPositions): the file, then the line and the column of the
// start and of the end.
func (l *lowerer) coverPosType() *Struct {
	st := &Struct{Name: l.unique(RuntimePath+"_coverPos", "the place of the statements of a counter"), Fields: []Field{{"File", StringType}, {"Line", IntType}, {"Col", IntType}, {"EndLine", IntType}, {"EndCol", IntType}}}
	l.prog.Types = append(l.prog.Types, st)
	return st
}

// writeCover writes the length of the array of counters and the bodies of
// runtime.coverCount, runtime.coverCounters and runtime.coverPositions in a
// program with counters: the number of counters, the address of the array of
// their words and the address of the table with their places. The source of
// the runtime says that there are none (a program without counters keeps those
// bodies), and what is not reached is not written.
func (l *lowerer) writeCover() {
	if l.counters != nil {
		l.counters.Type.(*Array).Len = int64(len(l.prog.Counters))
	}
	count := l.bySymbol[RuntimePath+"_coverCount"]
	words := l.bySymbol[RuntimePath+"_coverCounters"]
	table := l.bySymbol[RuntimePath+"_coverPositions"]
	if !l.coverOn() || l.counters == nil || count == nil || words == nil || table == nil {
		return
	}
	if !l.reached(count) && !l.reached(words) && !l.reached(table) {
		return
	}
	for _, f := range []struct {
		fn   *Func
		want Type
	}{{count, IntType}, {words, RawPtr}, {table, RawPtr}} {
		if !Same(f.fn.Result, f.want) || len(f.fn.Params) != 1 {
			if l.err == nil {
				l.err = errors.New(TagRuntimeMismatch, "a function of the package runtime does not have the signature that the compiler writes it with",
					"function", f.fn.Name, "have", signatureString(f.fn.Result, paramTypes(f.fn.Params)), "want", signatureString(f.want, []Type{ContextPtr}))
			}
			return
		}
	}
	st := l.coverPosType()
	arr := &Array{Len: int64(len(l.prog.Counters)), Elem: st}
	elems := make([]Static, len(l.prog.Counters))
	for i, p := range l.prog.Counters {
		elems[i] = &StaticList{Typ: st, Elems: []Static{l.stringStatic(p.File), intConst(int64(p.Line)), intConst(int64(p.Col)), intConst(int64(p.EndLine)), intConst(int64(p.EndCol))}}
	}
	g := &Global{
		Symbol:   l.symbol(RuntimePath+"_cover_positions", "the places of the counters"),
		Type:     arr,
		ReadOnly: true,
		Init:     &StaticList{Typ: arr, Elems: elems},
	}
	l.prog.Globals = append(l.prog.Globals, g)
	count.Locals, words.Locals, table.Locals = nil, nil, nil
	count.Body = []Stmt{&Return{At: count.Pos, Value: intConst(int64(len(l.prog.Counters)))}}
	words.Body = []Stmt{&Return{At: words.Pos, Value: &Convert{To: RawPtr, X: &AddrOf{X: &GlobalRef{Global: l.counters}}}}}
	table.Body = []Stmt{&Return{At: table.Pos, Value: &Convert{To: RawPtr, X: &AddrOf{X: &GlobalRef{Global: g}}}}}
}
