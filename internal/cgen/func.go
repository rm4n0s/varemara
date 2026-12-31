package cgen

import (
	"strconv"
	"strings"

	"github.com/rm4n0s/varemara/internal/lower"
)

// signature writes the head of a function: its result, its name and its
// parameters.
func (g *generator) signature(f *lower.Func) string {
	var params []string
	locals := g.locals
	if locals == nil && g.readable() {
		locals = g.localNames(f)
	}
	passed := func(t lower.Type, name string) string {
		if wide(t) {
			return g.passedType(t) + " " + name
		}
		return g.decl(t, name)
	}
	for i, p := range f.Params {
		name := paramName(f, i)
		if locals != nil {
			name = "p" + strconv.Itoa(i)
			if n, ok := locals[p]; ok {
				name = n
				if wide(p.Type) || g.copiesParam(p.Type) {
					name = "vr_p" + strconv.Itoa(i) // the function takes it apart, or copies it
				}
			}
		}
		params = append(params, passed(p.Type, name))
	}
	if len(params) == 0 {
		params = []string{"void"}
	}
	if f.Variadic > 0 {
		params = append(params[:f.Variadic], "...") // SPEC §14.1
	}
	return passed(f.Result, g.symbols[f]) + "(" + strings.Join(params, ", ") + ")"
}

// paramName returns the name of a parameter of a function that is only declared.
func paramName(f *lower.Func, i int) string {
	if name := f.Params[i].Name; !isReserved(name) {
		return name
	}
	return "p" + strconv.Itoa(i)
}

// function writes the definition of a function: its locals, declared at
// the top and zero, then its statements.
func (g *generator) function(f *lower.Func) {
	if g.checked {
		g.checkedFunction(f)
		return
	}
	whole := f // what the program knows it by
	twice := callsTwice(f.Body)
	volatileFrom := len(f.Locals)
	if g.strict {
		c := *f
		c.Body = g.body(f)
		f = strictFunc(&c, g.rules)
		if !twice {
			volatileFrom = len(f.Locals)
		}
	}
	g.may = g.cpu | f.CPU
	g.locals = g.localNames(f)
	g.ctx = "NULL"
	if ctx := f.Context(); ctx != nil {
		g.ctx = g.locals[ctx]
	}
	var addressed map[*lower.Local]bool
	if twice {
		addressed = make(map[*lower.Local]bool)
	}
	read := readLocals(f, addressed)
	if g.readable() {
		g.flow = g.sourceFlow(f)
		defer func() { g.flow = nil }()
	}

	g.printf("\n")
	// The head and the locals belong to the line of the function's name.
	g.line, g.lineFile = 0, ""
	g.pos = f.Pos
	if g.mapping != nil {
		g.mapping.seen = map[int]bool{}
	}
	g.lineDirective(true)
	g.printf("%s%s {\n", g.storage(whole), g.signature(whole))
	g.depth = 1
	g.head = true
	g.takeParams(f)
	for i, l := range f.Locals {
		if g.flow != nil && g.flow.omit[l] {
			continue
		}
		name := g.locals[l]
		if twice && (i >= volatileFrom || keptAcrossJump(l, addressed)) {
			name = "volatile " + name // the variable, not what it points to: "void *volatile result"
		}
		decl := g.decl(l.Type, name)
		switch l.Type.(type) {
		case *lower.Struct, *lower.Array, *lower.Vec:
			g.linef("%s = %s;", decl, g.zeroValue(l.Type))
		case *lower.Bool:
			g.linef("%s = false;", decl)
		case *lower.Ptr, *lower.FuncPtr:
			g.linef("%s = NULL;", decl)
		default:
			zero := "0"
			if g.strict {
				zero = g.constant(&lower.Const{Typ: l.Type})
			}
			g.linef("%s = %s;", decl, zero)
		}
	}
	// A C compiler warns about what is never read; the program may well
	// have a parameter it does not use and a result it drops.
	for _, p := range f.Params {
		if !read[p] || lower.Empty(p.Type) || pointsToNothing(p.Type) {
			g.linef("(void)%s;", g.locals[p])
		}
	}
	for _, l := range f.Locals {
		// Nothing is stored in a local without a size, so C sees no
		// use of it at all.
		if g.flow != nil && g.flow.omit[l] {
			continue
		}
		if !read[l] || lower.Empty(l.Type) {
			g.linef("(void)%s;", g.locals[l])
		}
	}
	g.head = false
	g.stmts(f.Body)
	g.depth = 0
	g.printf("}\n")
	g.locals = nil
}

// takeParams writes the variables for the parameters that the function does not use where
// they were passed.
func (g *generator) takeParams(f *lower.Func) {
	for i, p := range f.Params {
		switch {
		case wide(p.Type):
			g.linef("%s = VR_TAKE(%s, vr_p%d);", g.decl(p.Type, g.locals[p]), g.typeName(p.Type), i)
		case g.copiesParam(p.Type):
			g.linef("%s = vr_p%d;", g.decl(p.Type, g.locals[p]), i)
		}
	}
}

// pointsToNothing reports whether t is a pointer to a struct or an array
// without a size. Nothing is stored through such a pointer, so C sees no
// use of a parameter of that type: the result of a function with several
// results, one of which is an empty struct, is such a parameter.
func pointsToNothing(t lower.Type) bool {
	p, ok := t.(*lower.Ptr)
	if !ok {
		return false
	}
	switch p.Elem.(type) {
	case *lower.Struct, *lower.Array:
		return lower.Empty(p.Elem)
	}
	return false
}

// keptAcrossJump reports whether a scalar local can keep its value in a volatile
// C object across a call that returns twice. An addressed local must keep its
// pointer type because the lowered program can access it through that pointer.
func keptAcrossJump(l *lower.Local, addressed map[*lower.Local]bool) bool {
	if addressed[l] {
		return false
	}
	switch l.Type.(type) {
	case *lower.Int, *lower.Float, *lower.Bool, *lower.Ptr, *lower.FuncPtr:
		return true
	}
	return false
}

// readLocals returns the parameters and locals of f whose value or
// address is used somewhere. If addressed is provided, it records which
// locals can be accessed through pointers.
func readLocals(f *lower.Func, addressed map[*lower.Local]bool) map[*lower.Local]bool {
	read := map[*lower.Local]bool{}
	var place func(p lower.Place, asValue, byAddress bool)
	var expr func(e lower.Expr)
	var stmts func(list []lower.Stmt)
	place = func(p lower.Place, asValue, byAddress bool) {
		switch p := p.(type) {
		case *lower.LocalRef:
			if asValue {
				read[p.Local] = true
			}
			if byAddress && addressed != nil {
				addressed[p.Local] = true
			}
		case *lower.Deref:
			expr(p.Ptr)
		case *lower.FieldOf:
			place(p.X, asValue, byAddress)
		case *lower.IndexOf:
			place(p.X, asValue, byAddress)
			expr(p.Index)
		case *lower.VecElem:
			place(p.X, asValue, byAddress)
			expr(p.Index)
		}
	}
	expr = func(e lower.Expr) {
		switch e := e.(type) {
		case *lower.Load:
			place(e.X, true, false)
		case *lower.AddrOf:
			place(e.X, true, true)
		case *lower.Unary:
			expr(e.X)
		case *lower.Binary:
			expr(e.X)
			expr(e.Y)
		case *lower.Convert:
			expr(e.X)
		case lower.VecExpr:
			for _, x := range e.Operands() {
				expr(x)
			}
		}
	}
	stmts = func(list []lower.Stmt) {
		for _, s := range list {
			switch s := s.(type) {
			case *lower.Assign:
				// What has no size is not stored (stmt), so C sees
				// neither side: m[k] = struct{}{} leaves a pointer
				// into the map that nothing reads.
				if lower.Empty(s.Dst.Type()) {
					continue
				}
				place(s.Dst, false, false)
				expr(s.Src)
			case *lower.CallStmt:
				if s.Dst != nil && !lower.Empty(s.Dst.Type()) {
					place(s.Dst, false, false)
				}
				expr(s.Fn)
				for _, a := range s.Args {
					expr(a)
				}
			case *lower.Atomic:
				if s.Dst != nil {
					place(s.Dst, false, false)
				}
				expr(s.Addr)
				for _, a := range s.Args {
					expr(a)
				}
			case *lower.VecStore:
				expr(s.Ptr)
				expr(s.X)
				if s.Len != nil {
					expr(s.Len)
				}
			case *lower.NilCheck:
				expr(s.Ptr)
				stmts([]lower.Stmt{s.Panic()})
			case *lower.If:
				expr(s.Cond)
				stmts(s.Then)
				stmts(s.Else)
			case *lower.Loop:
				stmts(s.Body)
			case *lower.Block:
				stmts(s.Stmts)
			case *guard:
				for _, flag := range s.flags {
					read[flag] = true
				}
				stmts(s.Stmts)
			case *while:
				for _, flag := range s.flags {
					read[flag] = true
				}
				expr(s.until)
				stmts(s.Body)
			case *lower.Return:
				if s.Value != nil && !lower.Empty(s.Value.Type()) {
					expr(s.Value)
				}
			case *lower.Panic:
				// The context goes to the runtime.
				if len(f.Params) > 0 {
					read[f.Params[0]] = true
				}
				for _, a := range s.Args {
					expr(a)
				}
			}
		}
	}
	stmts(f.Body)
	return read
}

func (g *generator) stmts(list []lower.Stmt) {
	for i := 0; i < len(list); i++ {
		s := list[i]
		if g.flow != nil {
			if call, ok := s.(*lower.CallStmt); ok {
				if store := g.flow.results[call]; store != nil {
					copyCall := *call
					copyCall.Dst = store.Dst
					s = &copyCall
					i++
				}
			}
		}
		g.stmt(s)
	}
}

// lineDirective writes "#line" when what is written next comes from
// another line of the source than what was written before it, and with
// exact again before every line after the first that one line of the source
// is written as: a directive numbers the lines after it one by one, so
// without it the second line of a statement (the store after the check of an
// index) would have the number of the next line of the source, and a report
// of a sanitizer or a debugger would point there (SPEC §27.4).
func (g *generator) lineDirective(exact bool) {
	if g.mapping != nil && !g.head && exact {
		m := g.mapping
		n := len(m.spans)
		m.note(g)
		if len(m.spans) > n {
			defer func() { m.spans[n].Output = g.row + 1 }()
		}
	}
	if g.set == nil || !g.pos.IsValid() {
		return
	}
	p := g.set.Position(g.pos)
	if g.mapping != nil && p.File == g.lineFile && p.Line == g.line+g.drift {
		return
	}
	if !p.IsValid() || p.Line == g.line && p.File == g.lineFile && (g.drift == 0 || !exact) {
		return
	}
	if p.File == g.lineFile {
		g.printf("#line %d\n", p.Line)
	} else {
		g.printf("#line %d %s\n", p.Line, cString([]byte(p.File)))
	}
	g.line, g.lineFile = p.Line, p.File
	g.drift = 0
}

func (g *generator) stmt(s lower.Stmt) {
	// The directive is written with the first line of the statement, so
	// that a statement that writes nothing leaves none.
	g.pos = s.Pos()
	switch s := s.(type) {
	case *lower.Assign:
		if lower.Empty(s.Dst.Type()) {
			return // nothing to store
		}
		g.linef("%s = %s;", unwrap(g.place(s.Dst)), g.value(s.Src))

	case *lower.CallStmt:
		var args []string
		passed, result := s.Args, lower.Type(nil)
		behind := len(passed) // the first argument behind the "..." of a function of C
		if f, ok := s.Fn.(*lower.FuncAddr); ok && f.Fn.Extern != "" {
			fixed := f.Fn.Variadic
			if g.strict {
				passed, result = g.foreignCall(f.Fn, passed)
				fixed = g.open[f.Fn.Extern]
			}
			if fixed > 0 {
				behind = fixed
			}
		}
		for i, a := range passed {
			text := g.passed(a)
			if i >= behind && (!g.strict || text == "NULL") {
				// No prototype converts it: it goes with the type that it
				// is written with. Strict C writes every number with its
				// type already, but NULL may be a 0 there (C11 7.19).
				text = "(" + g.typeName(a.Type()) + ")(" + unwrap(text) + ")"
			}
			args = append(args, text)
		}
		call := g.callee(s.Fn) + "(" + strings.Join(args, ", ") + ")"
		if s.Dst != nil && wide(s.Dst.Type()) {
			call = "VR_TAKE(" + g.typeName(s.Dst.Type()) + ", " + arg(call) + ")"
		}
		if s.Dst != nil && result != nil && !lower.Same(result, s.Dst.Type()) {
			call = g.returned(s.Dst.Type(), result, call)
		}
		if s.Dst != nil && !lower.Empty(s.Dst.Type()) {
			call = unwrap(g.place(s.Dst)) + " = " + call
		} else if g.strict && resultOf(s.Fn) != nil {
			call = "(void)" + call // SC-10
		}
		g.linef("%s;", call)

	case *lower.Atomic:
		g.atomic(s)

	case *lower.VecStore:
		g.vecStore(s)

	case *lower.NilCheck:
		g.linef("if (%s) {", g.value(&lower.Binary{Op: lower.Eq, X: s.Ptr, Y: &lower.Const{Typ: s.Ptr.Type()}}))
		g.depth++
		g.stmt(s.Panic())
		g.depth--
		g.linef("}")

	case *lower.If:
		g.linef("if (%s) {", g.value(s.Cond))
		g.depth++
		g.stmts(s.Then)
		g.depth--
		if len(s.Else) > 0 {
			g.linef("} else {")
			g.depth++
			g.stmts(s.Else)
			g.depth--
		}
		g.linef("}")

	case *lower.Loop:
		if g.flow != nil {
			g.sourceLoop(s)
			return
		}
		g.linef("for (;;) {")
		g.depth++
		g.stmts(s.Body)
		g.depth--
		g.linef("}")
		g.label(s.Label)

	case *lower.Block:
		if g.flow != nil && g.sourceSwitch(s) {
			return
		}
		g.linef("{")
		g.depth++
		g.stmts(s.Stmts)
		g.depth--
		g.linef("}")
		g.label(s.Label)

	case *guard:
		g.strictGuard(s)

	case *while:
		g.strictWhile(s)

	case *lower.Break:
		if g.flow != nil {
			g.sourceJump(s.Label)
			return
		}
		g.linef("goto %s;", s.Label.Name)

	case *lower.Return:
		if s.Value != nil && !lower.Empty(s.Value.Type()) {
			g.linef("return %s;", g.passed(s.Value))
		} else if s.Value != nil {
			g.linef("return (%s)%s;", g.typeName(s.Value.Type()), g.zeroValue(s.Value.Type()))
		} else {
			g.linef("return;")
		}

	case *lower.Panic:
		zero := "0"
		if g.strict {
			zero = "INT64_C(0)"
		}
		args := []string{zero, zero, zero}
		for i, a := range s.Args {
			if i >= len(args) {
				break
			}
			args[i] = g.value(a)
			if !lower.Same(a.Type(), lower.Int64Type) {
				args[i] = g.value(&lower.Convert{To: lower.Int64Type, X: a})
			}
		}
		g.linef("vr_panic(%s, %d, %s); /* %s */", g.ctx, s.Number(), strings.Join(args, ", "), s.Kind)
	}
}

// resultOf returns the type of what a call of fn returns, or nil.
func resultOf(fn lower.Expr) lower.Type {
	if f, ok := fn.(*lower.FuncAddr); ok {
		return f.Fn.Result
	}
	if t, ok := fn.Type().(*lower.FuncPtr); ok {
		return t.Result
	}
	return nil
}

// label writes the label that the Break statements of a Loop or a Block
// go to: the place after it. A label that no Break names is left out, as
// the C compiler would warn about it.
func (g *generator) label(l *lower.Label) {
	if l == nil || !l.Used || g.flow != nil && !g.flow.jump[l] {
		return
	}
	g.depth--
	g.linef("%s:;", l.Name)
	g.depth++
}
