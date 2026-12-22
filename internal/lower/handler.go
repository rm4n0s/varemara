package lower

import (
	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/types"
)

// The panic handler of a program (SPEC §22.10): the function of the package main with
// //vare:panic. The runtime calls it for every panic, through runtime.callHandler,
// whose body the lowering writes: a program without a handler has the call of
// runtime.defaultHandler there.
//
// A program with a handler tells it the file and the line of the statement that ended
// it. Each statement of a Panic or a NilCheck, and each call of the runtime for a panic
// or an assertion of the source, carries the number of its place in a table that such a
// program has. Every other program has the number 0 everywhere, and no table.

// hasHandler is the function of the runtime that says whether the program has a
// handler of its own.
const hasHandler = "hasHandler"

// maxPlace is the largest number of a place: it stands in one number of 32 bits with
// the kind of the panic, which has the lowest 8.
const maxPlace = 1<<23 - 1

// Number returns what the runtime gets for the panic (runtime.panicCheck): the kind,
// and above its 8 bits the number of the place.
func (s *Panic) Number() int { return int(s.Kind) | s.Place<<8 }

// A panicPlace is a line of the source that a panic can come from.
type panicPlace struct {
	file string
	line int
}

// isHasHandler reports whether obj is runtime.hasHandler.
func isHasHandler(obj *types.Func) bool {
	return obj != nil && obj.Pkg() != nil && obj.Pkg().Path() == RuntimePath && obj.Name() == hasHandler && obj.Signature().Recv() == nil
}

// findHandler notes the panic handler of the program, which the package main has.
func (l *lowerer) findHandler(pkg Package) {
	if pkg.Path != "main" || !l.hasRuntime {
		return
	}
	obj := pkg.Result.Pkg.PanicHandler()
	if obj == nil {
		return
	}
	l.prog.Handler = l.funcs[obj]
	if it, ok := l.allocatorIface(); ok && l.opts.Links {
		l.prog.Allocator = l.linkKey("iface ", it)
	}
}

// reachHandler makes the function that callHandler calls a part of the program.
func (l *lowerer) reachHandler() {
	if l.prog.Handler != nil {
		l.reach(l.prog.Handler)
	} else if fn := l.bySymbol[RuntimePath+"_defaultHandler"]; fn != nil {
		l.reach(fn)
	}
}

// placeOf returns the number of the place of the source position pos: 0 in a program
// without a handler, and for a position that is not known.
func (l *lowerer) placeOf(pos source.Pos) int {
	if l.prog.Handler == nil {
		return 0
	}
	at := l.set.Position(pos)
	if !at.IsValid() || len(l.places) == maxPlace {
		return 0
	}
	place := panicPlace{l.fileName(at.File), at.Line}
	if n, ok := l.placeIDs[place]; ok {
		return n
	}
	if l.placeIDs == nil {
		l.placeIDs = map[panicPlace]int{}
	}
	l.places = append(l.places, place)
	l.placeIDs[place] = len(l.places)
	return len(l.places)
}

// placeArg returns the number of the place of the statement that is being lowered, for
// a call of the runtime.
func (l *lowerer) placeArg() Expr { return intConst(int64(l.placeOf(l.pos))) }

// placePanics gives every Panic and every NilCheck of the program its place.
func (l *lowerer) placePanics() {
	if l.prog.Handler == nil {
		return
	}
	for _, fn := range l.prog.Funcs {
		EachStmt(fn.Body, func(s Stmt) {
			switch s := s.(type) {
			case *Panic:
				s.Place = l.placeOf(s.At)
			case *NilCheck:
				s.Place = l.placeOf(s.At)
			}
		})
	}
}

// EachStmt calls f with every statement of the list and with those inside them.
func EachStmt(list []Stmt, f func(Stmt)) {
	for _, s := range list {
		f(s)
		switch s := s.(type) {
		case *If:
			EachStmt(s.Then, f)
			EachStmt(s.Else, f)
		case *Loop:
			EachStmt(s.Body, f)
		case *Block:
			EachStmt(s.Stmts, f)
		}
	}
}

// writeHandler writes the body of runtime.callHandler, the call of the handler with the
// context and the record that it is given, and in a program with a handler of its own
// those of runtime.placeCount and runtime.placePositions: the table of the places.
func (l *lowerer) writeHandler() {
	call := l.bySymbol[RuntimePath+"_callHandler"]
	if call == nil || !l.reached(call) {
		return // a runtime without panics, in a test
	}
	handler := l.prog.Handler
	if handler == nil {
		handler = l.bySymbol[RuntimePath+"_defaultHandler"]
	}
	if handler == nil || len(call.Params) != 3 || call.Result != nil || len(handler.Params) != 2 || !Same(handler.Params[1].Type, call.Params[2].Type) {
		l.mismatch(call, nil, call.Params)
		return
	}
	call.Locals = nil
	call.Body = []Stmt{
		&CallStmt{At: call.Pos, Fn: &FuncAddr{Fn: handler}, Args: []Expr{
			&Convert{To: ContextPtr, X: &Load{X: &LocalRef{Local: call.Params[1]}}, Why: WhyRuntime},
			&Load{X: &LocalRef{Local: call.Params[2]}},
		}},
		&Return{At: call.Pos},
	}
	if l.prog.Handler == nil {
		return
	}
	l.placePanics()
	count, table := l.bySymbol[RuntimePath+"_placeCount"], l.bySymbol[RuntimePath+"_placePositions"]
	if count == nil || table == nil || !l.reached(count) || !l.reached(table) || !Same(count.Result, IntType) || !Same(table.Result, RawPtr) {
		l.mismatch(call, nil, call.Params)
		return
	}
	st := l.runtimeStruct("CallSite", []Field{{"File", StringType}, {"Line", IntType}})
	arr := &Array{Len: int64(len(l.places)), Elem: st}
	elems := make([]Static, len(l.places))
	for i, p := range l.places {
		elems[i] = &StaticList{Typ: st, Elems: []Static{l.stringStatic(p.file), intConst(int64(p.line))}}
	}
	g := &Global{
		Symbol:   l.symbol(RuntimePath+"_panic_places", "the places of the panics"),
		Type:     arr,
		ReadOnly: true,
		Init:     &StaticList{Typ: arr, Elems: elems},
	}
	l.prog.Globals = append(l.prog.Globals, g)
	count.Locals, table.Locals = nil, nil
	count.Body = []Stmt{&Return{At: count.Pos, Value: intConst(int64(len(l.places)))}}
	table.Body = []Stmt{&Return{At: table.Pos, Value: &Convert{To: RawPtr, X: &AddrOf{X: &GlobalRef{Global: g}}}}}
}

// mismatch notes that the runtime does not have fn, or what belongs to it, as the
// lowering writes it.
func (l *lowerer) mismatch(fn *Func, result Type, params []*Local) {
	if l.err == nil {
		l.err = errors.New(TagRuntimeMismatch, "a function of the package runtime does not have the signature that the compiler writes it with",
			"function", fn.Name, "have", signatureString(fn.Result, paramTypes(fn.Params)), "want", signatureString(result, paramTypes(params)))
	}
}

// CanPanic reports whether the function has a Panic or a NilCheck of its own: a place
// that can end the program. The Panics that stand for a place that the program cannot
// get to count too.
func CanPanic(fn *Func) bool {
	found := false
	EachStmt(fn.Body, func(s Stmt) {
		switch s.(type) {
		case *Panic, *NilCheck:
			found = true
		}
	})
	return found
}
