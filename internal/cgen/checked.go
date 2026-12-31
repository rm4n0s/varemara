package cgen

import (
	"slices"
	"strconv"
	"strings"

	"github.com/rm4n0s/varemara/internal/lower"
)

// The C of the checked mode (SPEC §22.4, docs/qualification/SHAPES-c.md). It is
// strict C with one shape for each operation of the lowered form, which depends
// on the operation and on the types and on nothing else:
//
//   - The file starts with one text (CheckedHead), and everything that the
//     lowered form has follows, used or not.
//   - An operation on numbers is a call of a helper function of that text. So no
//     C compiler sees what is compared or added, and warns about it.
//   - Every Break and every Return is a flag, which what comes behind it asks.
//   - No constant, no statement and no question is left out or put together with
//     another one.
//
// The names, the types, the variables with their start values and the calls by
// address are those of strict C.

// kindOf returns the end of the names of the helper functions for the type t:
// "s32", "u8", "f64", "bool" or "ptr".
func kindOf(t lower.Type) string {
	switch t := t.(type) {
	case *lower.Int:
		if t.Signed {
			return "s" + strconv.Itoa(t.Bits)
		}
		return "u" + strconv.Itoa(t.Bits)
	case *lower.Float:
		return "f" + strconv.Itoa(t.Bits)
	case *lower.Bool:
		return "bool"
	case *lower.Ptr, *lower.FuncPtr:
		return "ptr"
	}
	return ""
}

// checkedOps are the names of the helper functions of the operations, without
// their ends.
var checkedOps = map[lower.Op]string{
	lower.Neg: "neg", lower.Not: "not", lower.Compl: "compl", lower.Sqrt: "sqrt",
	lower.BitLen: "bitlen", lower.TrailingZeros: "zeros",
	lower.Add: "add", lower.Sub: "sub", lower.Mul: "mul", lower.Div: "div", lower.Rem: "rem",
	lower.And: "and", lower.Or: "or", lower.Xor: "xor", lower.AndNot: "andnot",
	lower.Shl: "shl", lower.Shr: "shr", lower.MulHigh: "mulhigh",
	lower.Eq: "eq", lower.Ne: "ne", lower.Lt: "lt", lower.Le: "le", lower.Gt: "gt", lower.Ge: "ge",
}

// lack notes the first construct that has no shape. What is written for it is
// no C, and Generate fails.
func (g *generator) lack(what string) string {
	if g.missing == "" {
		g.missing, g.missingIn = what, g.writing
	}
	return "?"
}

// helper returns the name of the helper function for op on values of the type t.
func (g *generator) helper(op lower.Op, t lower.Type) string {
	name := "vr_" + checkedOps[op] + "_" + kindOf(t)
	if op == lower.Sqrt && kindOf(t) == "f64" {
		return sqrtHelper
	}
	if checkedOps[op] == "" || !slices.Contains(checkedNames, name) {
		return g.lack("the operation " + op.String() + " on the type " + t.String())
	}
	return name
}

// checkedPlace writes a place.
func (g *generator) checkedPlace(p lower.Place) string {
	switch p := p.(type) {
	case *lower.LocalRef:
		return g.locals[p.Local]
	case *lower.GlobalRef:
		return g.symbols[p.Global]
	case *lower.Deref:
		return "(*" + g.checkedExpr(p.Ptr) + ")"
	case *lower.FieldOf:
		return g.checkedPlace(p.X) + "." + g.fields[p.X.Type().(*lower.Struct)][p.Index]
	case *lower.IndexOf:
		return g.checkedPlace(p.X) + ".a[" + g.checkedExpr(p.Index) + "]"
	}
	return g.lack("a place")
}

// checkedAddress writes the address of a place. A field or an element without a
// size is not in the C: its address is worked out from the one of what it is a
// part of.
func (g *generator) checkedAddress(p lower.Place) string {
	t := g.typeName(&lower.Ptr{Elem: p.Type()})
	part := func(whole lower.Place, at int64) string {
		g.excused[exceptionOf[lower.WhyNothing]] = true
		return "(" + t + ")((uint8_t *)" + g.checkedAddress(whole) + " + INT64_C(" + strconv.FormatInt(at, 10) + "))"
	}
	if nothing(p.Type()) {
		switch p := p.(type) {
		case *lower.Deref:
			return g.checkedExpr(p.Ptr)
		case *lower.FieldOf:
			return part(p.X, g.words.OffsetOf(p.X.Type().(*lower.Struct), p.Index))
		case *lower.IndexOf:
			return part(p.X, 0)
		}
	}
	return "(" + t + ")(&" + g.checkedPlace(p) + ")"
}

// checkedExpr writes a value, so that it can be the operand of a cast and of any
// operator with two sides: a name, a constant, a call, a cast, or in
// parentheses.
func (g *generator) checkedExpr(e lower.Expr) string {
	if t := e.Type(); nothing(t) {
		return "(" + g.typeName(t) + "){0}"
	}
	switch e := e.(type) {
	case *lower.Const:
		return g.strictConstant(e)
	case *lower.Zero:
		switch e.Typ.(type) {
		case *lower.Struct, *lower.Array:
			return "(" + g.typeName(e.Typ) + "){0}"
		}
		return g.strictConstant(&lower.Const{Typ: e.Typ})
	case *lower.Load:
		return g.checkedPlace(e.X)
	case *lower.AddrOf:
		return g.checkedAddress(e.X)
	case *lower.Unary:
		return g.helper(e.Op, e.X.Type()) + "(" + g.checkedExpr(e.X) + ")"
	case *lower.Binary:
		return g.checkedBinary(e)
	case *lower.Convert:
		return g.checkedConvert(e)
	case *lower.FuncAddr:
		return g.symbols[e.Fn]
	case *lower.DataAddr:
		return "(uint8_t *)" + g.symbols[e.Data]
	case *lower.CPUFeatures:
		return g.strictConstant(&lower.Const{Typ: e.Type()}) // C11 is for no processor
	}
	return g.lack("a value")
}

func (g *generator) checkedBinary(e *lower.Binary) string {
	x, y := g.checkedExpr(e.X), g.checkedExpr(e.Y)
	switch t := e.X.Type().(type) {
	case *lower.Ptr:
		if e.Op == lower.PtrAdd {
			switch {
			case t.Elem == nil:
				return g.lack("a sum with a pointer to no type")
			case nothing(t.Elem):
				return x // the elements all stand in one place
			}
			return "(" + x + " + " + y + ")"
		}
		x, y = "(uintptr_t)"+x, "(uintptr_t)"+y
	case *lower.FuncPtr:
		x, y = "(uintptr_t)"+x, "(uintptr_t)"+y
	case *lower.Int:
		if e.Op == lower.Shl || e.Op == lower.Shr {
			y = "(uint64_t)" + y
		}
	}
	return g.helper(e.Op, e.X.Type()) + "(" + x + ", " + y + ")"
}

// checkedConvert writes a conversion. What it gives is said by the two kinds of
// type alone.
func (g *generator) checkedConvert(e *lower.Convert) string {
	e = g.throughWord(e)
	x := g.checkedExpr(e.X)
	isAddress := func(t lower.Type) bool { return kindOf(t) == "ptr" }
	_, fromFloat := e.X.Type().(*lower.Float)
	g.excuse(e)
	to := g.typeName(e.To)
	switch t := e.To.(type) {
	case *lower.Int:
		if fromFloat {
			return "vr_float_to_" + kindOf(t) + "((double)" + x + ")"
		}
		if isAddress(e.X.Type()) {
			x = "(uintptr_t)" + x
		}
		if t.Signed {
			return "vr_s" + strconv.Itoa(t.Bits) + "((" + intName(false, t.Bits) + ")" + x + ")"
		}
		return "(" + to + ")" + x
	case *lower.Float:
		return "(" + to + ")" + x
	case *lower.Bool:
		if _, ok := e.X.Type().(*lower.Bool); ok {
			return "(" + to + ")" + x
		}
	case *lower.Ptr, *lower.FuncPtr:
		if fromFloat {
			break
		}
		_, fromObject := e.X.Type().(*lower.Ptr)
		if _, toObject := e.To.(*lower.Ptr); !toObject || !fromObject {
			// A number, or the address of a function on one side.
			x = "(uintptr_t)" + x
			if _, fromFunc := e.X.Type().(*lower.FuncPtr); toObject && fromFunc {
				g.excused[exceptionWord] = true
			}
		}
		return "(" + to + ")" + x
	}
	return g.lack("the conversion of the type " + e.X.Type().String() + " to " + e.To.String())
}

// The flags of a function: result has what it returns, done says that a Return
// ran, and there is one for each label, which says that the Loop or the Block
// was left.

// ways has the flags of the function that is written.
type ways struct {
	left map[*lower.Label]string // the C names of the flags of the labels
	done string
	// result is the C name of the variable with what the function returns.
	result string
	order  []string // all flags, in the order in which the first Break or Return of each stands
}

// flagsOf returns the flags that the statements of list can set and that are not
// of a Loop or a Block inside it.
func (w *ways) flagsOf(list ...lower.Stmt) map[string]bool {
	set := map[string]bool{}
	add := func(inner []lower.Stmt, own *lower.Label) {
		for name := range w.flagsOf(inner...) {
			if own == nil || w.left[own] != name {
				set[name] = true
			}
		}
	}
	for _, s := range list {
		switch s := s.(type) {
		case *lower.Break:
			set[w.left[s.Label]] = true
		case *lower.Return:
			set[w.done] = true
		case *lower.If:
			add(s.Then, nil)
			add(s.Else, nil)
		case *lower.Loop:
			add(s.Body, s.Label)
		case *lower.Block:
			add(s.Stmts, s.Label)
		}
	}
	return set
}

// none writes the condition that no flag of the set is set.
func (w *ways) none(set map[string]bool) string {
	var names []string
	for _, name := range w.order {
		if set[name] {
			names = append(names, name)
		}
	}
	return "!(" + strings.Join(names, " || ") + ")"
}

// name gives names to the flags that list sets.
func (w *ways) name(list []lower.Stmt, scope *names) {
	for _, s := range list {
		switch s := s.(type) {
		case *lower.Break:
			if w.left[s.Label] == "" {
				w.left[s.Label] = scope.add("left_" + s.Label.Name)
				w.order = append(w.order, w.left[s.Label])
			}
		case *lower.Return:
			if w.done == "" {
				w.done = scope.add("done")
				w.order = append(w.order, w.done)
			}
		case *lower.If:
			w.name(s.Then, scope)
			w.name(s.Else, scope)
		case *lower.Loop:
			w.name(s.Body, scope)
		case *lower.Block:
			w.name(s.Stmts, scope)
		}
	}
}

// checkedFunction writes the definition of a function.
func (g *generator) checkedFunction(f *lower.Func) {
	g.writing = f.Name
	g.locals = map[*lower.Local]string{}
	scope := newNames()
	scope.outer = g.externs // a function of C is called by its own name
	for _, l := range slices.Concat(f.Params, f.Locals) {
		g.locals[l] = scope.add(l.Name)
	}
	g.ctx = "NULL"
	if ctx := f.Context(); ctx != nil {
		g.ctx = g.locals[ctx]
	}
	g.ways = &ways{left: map[*lower.Label]string{}}
	if f.Result != nil {
		g.ways.result = scope.add("result")
	}
	g.ways.name(f.Body, scope)

	g.printf("\n")
	g.line, g.lineFile = 0, ""
	g.pos = f.Pos
	g.lineDirective(true)
	g.printf("%s%s {\n", g.linkage(f), g.signature(f))
	g.depth, g.head = 1, true
	g.takeParams(f)
	var addressed map[*lower.Local]bool
	if callsTwice(f.Body) {
		addressed = make(map[*lower.Local]bool)
		readLocals(f, addressed)
	}
	for _, l := range f.Locals {
		name := g.locals[l]
		if addressed != nil && keptAcrossJump(l, addressed) {
			name = "volatile " + name
		}
		g.linef("%s = %s;", g.decl(l.Type, name), g.startValue(l.Type))
	}
	// What a function changes between the two returns of setjmp is lost, unless
	// the variable is volatile (C11, 7.13.2.1).
	kept := ""
	if addressed != nil {
		kept = "volatile "
	}
	if f.Result != nil {
		g.linef("%s = %s;", g.decl(f.Result, kept+g.ways.result), g.startValue(f.Result))
	}
	for _, name := range g.ways.order {
		g.linef("bool %s%s = false;", kept, name)
	}
	g.head = false
	g.checkedList(f.Body)
	if f.Result != nil {
		g.linef("return %s;", g.ways.result)
	}
	g.depth = 0
	g.printf("}\n")
	g.locals = nil
}

// startValue writes the zero value of t as the start value of a variable.
func (g *generator) startValue(t lower.Type) string {
	switch t.(type) {
	case *lower.Struct, *lower.Array:
		return "{0}"
	}
	return g.strictConstant(&lower.Const{Typ: t})
}

// checkedList writes statements that run in order. Behind one that can set a
// flag, the next ones, up to and with the next such one, ask all the flags that
// were set by then.
func (g *generator) checkedList(list []lower.Stmt) {
	behind := map[string]bool{}
	for i := 0; i < len(list); {
		end := i
		for end < len(list) && len(g.ways.flagsOf(list[end])) == 0 {
			end++
		}
		end = min(end+1, len(list))
		if len(behind) > 0 {
			g.pos = list[i].Pos()
			g.linef("if (%s) {", g.ways.none(behind))
			g.depth++
		}
		for _, s := range list[i:end] {
			g.checkedStmt(s)
		}
		if len(behind) > 0 {
			g.depth--
			g.linef("}")
		}
		for name := range g.ways.flagsOf(list[i:end]...) {
			behind[name] = true
		}
		i = end
	}
}

func (g *generator) checkedStmt(s lower.Stmt) {
	g.pos = s.Pos()
	inside := func(list []lower.Stmt) {
		g.depth++
		g.checkedList(list)
		g.depth--
	}
	switch s := s.(type) {
	case *lower.Assign:
		if !nothing(s.Dst.Type()) {
			g.linef("%s = %s;", g.checkedPlace(s.Dst), g.checkedExpr(s.Src))
		}
	case *lower.CallStmt:
		g.checkedCall(s)
	case *lower.Atomic:
		g.checkedAtomic(s)

	case *lower.NilCheck:
		g.linef("if (%s == NULL) {", g.checkedExpr(s.Ptr))
		g.depth++
		g.checkedStmt(s.Panic())
		g.depth--
		g.linef("}")

	case *lower.If:
		g.linef("if (%s) {", g.checkedExpr(s.Cond))
		inside(s.Then)
		g.linef("} else {")
		inside(s.Else)
		g.linef("}")

	case *lower.Loop:
		g.clearFlag(s.Label)
		cond := "true"
		if set := g.ways.flagsOf(s.Body...); len(set) > 0 {
			cond = g.ways.none(set)
		}
		g.linef("while (%s) {", cond)
		inside(s.Body)
		g.linef("}")

	case *lower.Block:
		g.clearFlag(s.Label)
		g.linef("{")
		inside(s.Stmts)
		g.linef("}")

	case *lower.Break:
		g.linef("%s = true;", g.ways.left[s.Label])

	case *lower.Return:
		if s.Value != nil && !nothing(s.Value.Type()) {
			g.linef("%s = %s;", g.ways.result, g.checkedExpr(s.Value))
		}
		g.linef("%s = true;", g.ways.done)

	case *lower.Panic:
		args := []string{"INT64_C(0)", "INT64_C(0)", "INT64_C(0)"}
		for i, a := range s.Args[:min(len(s.Args), len(args))] {
			args[i] = g.checkedExpr(&lower.Convert{To: lower.Int64Type, X: a})
		}
		g.linef("vr_panic(%s, %d, %s); /* %s */", g.ctx, s.Number(), strings.Join(args, ", "), s.Kind)

	default:
		g.linef("%s;", g.lack("a statement"))
	}
}

// clearFlag writes that the Loop or the Block with the label was not left, when a
// Break names it. It stands in front of each one, also outside a loop: setjmp
// can return a second time to a place before it.
func (g *generator) clearFlag(l *lower.Label) {
	if name := g.ways.left[l]; l != nil && name != "" {
		g.linef("%s = false;", name)
	}
}

func (g *generator) checkedCall(s *lower.CallStmt) {
	passed, result := s.Args, resultOf(s.Fn)
	name := "(" + g.checkedExpr(s.Fn) + ")"
	fixed := 0 // how many arguments stand before the "..." of a function of C
	if f, ok := s.Fn.(*lower.FuncAddr); ok {
		name = g.symbols[f.Fn]
		if f.Fn.Extern != "" {
			passed, result = g.foreignCall(f.Fn, passed)
			fixed = g.open[f.Fn.Extern]
		}
	}
	var args []string
	for i, a := range passed {
		text := g.checkedExpr(a)
		if fixed > 0 && i >= fixed && text == "NULL" {
			// It may be a 0 in C (C11 7.19), and no prototype converts it.
			text = "(" + g.typeName(a.Type()) + ")NULL"
		}
		args = append(args, text)
	}
	call := name + "(" + strings.Join(args, ", ") + ")"
	switch {
	case result == nil:
	case s.Dst == nil || nothing(s.Dst.Type()):
		call = "(void)" + call
	default:
		if !lower.Same(result, s.Dst.Type()) {
			call = g.returned(s.Dst.Type(), result, call)
		}
		call = g.checkedPlace(s.Dst) + " = " + call
	}
	g.linef("%s;", call)
}

// checkedAtomic writes an atomic operation as C11 has it (strictAtomic).
func (g *generator) checkedAtomic(s *lower.Atomic) {
	elem := s.Addr.Type().(*lower.Ptr).Elem
	name := g.typeName(elem)
	store := func(value string) {
		if s.Dst == nil {
			g.linef("(void)%s;", value)
			return
		}
		g.linef("%s = %s;", g.checkedPlace(s.Dst), value)
	}
	atomic := func(fn string, args ...string) string {
		g.excused[exceptionAtomic] = true
		at := "(_Atomic(" + name + ") *)" + g.checkedExpr(s.Addr)
		return fn + "(" + strings.Join(append([]string{at}, args...), ", ") + ")"
	}
	// inBlock writes lines behind a variable that has the first value.
	inBlock := func(variable string, lines func()) {
		g.linef("{")
		g.depth++
		g.linef("%s = %s;", g.decl(elem, variable), g.checkedExpr(s.Args[0]))
		lines()
		g.depth--
		g.linef("}")
	}
	arg := func(i int) string { return g.checkedExpr(s.Args[i]) }
	switch s.Op {
	case lower.AtomicLoad:
		store(atomic("atomic_load"))
	case lower.AtomicStore:
		g.linef("%s;", atomic("atomic_store", arg(0)))
	case lower.AtomicSwap:
		store(atomic("atomic_exchange", arg(0)))
	case lower.AtomicAnd:
		store(atomic("atomic_fetch_and", arg(0)))
	case lower.AtomicOr:
		store(atomic("atomic_fetch_or", arg(0)))
	case lower.AtomicAdd:
		// C11 gives the number from before.
		inBlock("vr_more", func() {
			store(g.helper(lower.Add, elem) + "(" + atomic("atomic_fetch_add", "vr_more") + ", vr_more)")
		})
	case lower.AtomicCompareAndSwap:
		// The function takes the address of the value that is expected, and
		// writes there what it found.
		inBlock("vr_old", func() { store(atomic("atomic_compare_exchange_strong", "&vr_old", arg(1))) })
	case lower.RegisterLoad:
		store("*(" + name + " volatile *)" + g.checkedExpr(s.Addr))
	case lower.RegisterStore:
		g.linef("*(%s volatile *)%s = %s;", name, g.checkedExpr(s.Addr), arg(0))
	default:
		g.lack("the atomic operation " + s.Op.String())
	}
}

// checkedLinks finds what a file defines and the other one of a release uses.
// Everything that the lowered form has is written, used or not.
func (g *generator) checkedLinks() {
	g.usage = &usage{external: map[any]bool{}}
	main := Whole
	if g.part != Whole {
		main = Main
	}
	for user, used := range g.names {
		for _, s := range used {
			if g.home(s) != g.home(user) {
				g.usage.external[s] = true
			}
		}
	}
	for _, f := range g.prog.Funcs {
		if f.Export != "" {
			g.usage.external[f] = true
		}
	}
	for _, v := range g.prog.Globals {
		if isNamed(v) {
			g.usage.external[v] = true
		}
	}
	// main, the start of a thread and vr_panic stand in the file Main; each file
	// has a vr_panic of its own.
	for _, f := range []*lower.Func{g.prog.Start, g.prog.Thread, g.prog.AsanReport, g.prog.Check} {
		if f != nil && (g.home(f) != main || f == g.prog.Check && g.part != Whole) {
			g.usage.external[f] = true
		}
	}
}

// TagNoShape is the tag of the error that Generate returns with Options.Checked
// for a program with a construct that SHAPES-c.md does not have.
const TagNoShape = "NoShape"
