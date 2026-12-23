package cgen

import (
	"reflect"
	"strings"

	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/rewrite"
	"github.com/rm4n0s/varemara/internal/source"
)

// The control flow of strict C (SPEC §22.11, SC-3 to SC-5): a function without
// a jump. The lowered form leaves a Loop or a Block with a Break and a function
// with a Return, wherever they stand. Here both become a flag that is set, and
// the statements that such a jump would have passed over ask the flag:
//
//	if (x < 0) {              if (x < 0) {
//	    goto L2;                  left_L2 = true;
//	}                         }
//	sum = sum + x;            if (!left_L2) {
//	L2:;                          sum = sum + x;
//	                          }
//
// The statements behind a jump are asked for one stretch after the other, and
// not one inside the other: a function with some hundred calls under try would
// be nested as deeply, and C11 promises 127 levels (5.2.4.1).
//
// The lowered program itself is not changed: both backends read the same one.

// A guard is a run of statements that is passed over when one of the flags is
// set.
type guard struct {
	*lower.Block
	flags []*lower.Local
}

// A while is a Loop that is left through its condition: it runs as long as no
// flag is set and until, when there is one, is false.
type while struct {
	*lower.Loop
	flags []*lower.Local
	until lower.Expr
}

// strictFunc returns f as a function of strict C: with its Break and Return
// statements as flags, and one Return, its last statement, when it has a
// result. f is not changed. The flags and the result are new variables at the
// end of the list of variables.
//
// What every way out of the function does last, the leaving of the frame and
// the deferred calls that all of them run, stands once, before that Return.
func strictFunc(f *lower.Func, rules rewrite.Table) *lower.Func {
	w := &flow{rules: rules, left: map[*lower.Label]*lower.Local{}, asked: map[*lower.Local]bool{}}
	returns := returnsOf(f.Body, nil)
	n := len(f.Body)
	var last *lower.Return // the Return at the end of the body
	if n > 0 {
		last, _ = f.Body[n-1].(*lower.Return)
	}
	w.last = last
	w.single = len(returns) == 1 && returns[0].ret == last
	hasResult := f.Result != nil && !lower.Empty(f.Result)

	var tail []lower.Stmt // what all the ways out do last
	var value lower.Expr  // the value of the one Return
	switch {
	case len(returns) == 0:
		value = &lower.Zero{Typ: f.Result} // a function that never returns
	case w.single:
		value = last.Value
	default:
		same := true
		for _, r := range returns[1:] {
			same = same && sameNode(reflect.ValueOf(r.ret.Value), reflect.ValueOf(returns[0].ret.Value))
		}
		w.shared = sharedTail(f, returns, same)
		first := returns[0]
		tail = first.list[first.at-w.shared : first.at]
		switch {
		case same || !hasResult:
			value = first.ret.Value
		default:
			w.result = &lower.Local{Name: "result", Type: f.Result}
			value = &lower.Load{X: &lower.LocalRef{Local: w.result}}
		}
	}

	body, _ := w.list(f.Body)
	end, _ := w.list(tail)
	body = append(body, end...)
	if f.Result != nil {
		at := f.Pos
		if last != nil {
			at = last.At
		}
		body = append(body, &lower.Return{At: at, Value: value})
	}

	strict := *f
	strict.Body = w.drop(body)
	strict.Locals = append([]*lower.Local(nil), f.Locals...)
	if w.result != nil {
		strict.Locals = append(strict.Locals, w.result)
	}
	for _, flag := range w.flags {
		if w.asked[flag] {
			strict.Locals = append(strict.Locals, flag)
		}
	}
	return &strict
}

// A flow is the rewriting of one function.
type flow struct {
	rules  rewrite.Table
	left   map[*lower.Label]*lower.Local // the flag of each label that a Break names
	done   *lower.Local                  // the flag of the Return statements, or nil
	result *lower.Local                  // the variable that they store their value in, or nil
	flags  []*lower.Local                // every flag, in the order in which they were made
	asked  map[*lower.Local]bool         // the flags that a condition asks
	shared int                           // how many statements before each Return stand at the end of the function in place of there
	last   *lower.Return                 // the Return that the body of the function ends with, or nil
	single bool                          // the only Return is the last statement: it stays what it is, and ends the function
}

// list rewrites statements that run in order. It returns them, and the flags
// that they can set and that are for something around them.
func (w *flow) list(in []lower.Stmt) ([]lower.Stmt, []*lower.Local) {
	var out, run []lower.Stmt
	var pending []*lower.Local
	flush := func() {
		if len(run) == 0 {
			return
		}
		if len(pending) == 0 {
			out = append(out, run...)
		} else {
			w.ask(pending)
			out = append(out, &guard{Block: &lower.Block{At: run[0].Pos(), Stmts: run}, flags: pending})
		}
		run = nil
	}
	skipFrom, skipTo := w.moved(in)
	for i, s := range in {
		if i >= skipFrom && i < skipTo {
			continue // it stands at the end of the function
		}
		stmts, sets := w.stmt(s)
		run = append(run, stmts...)
		if len(sets) > 0 {
			flush()
			pending = union(pending, sets)
		}
	}
	flush()
	return out, pending
}

// moved returns the part of the list, in front of its Return, that stands at
// the end of the function.
func (w *flow) moved(list []lower.Stmt) (int, int) {
	for i, s := range list {
		if _, ok := s.(*lower.Return); ok {
			return i - w.shared, i
		}
	}
	return 0, 0
}

// stmt rewrites one statement, and returns the flags that it can set and that
// are for something around it.
func (w *flow) stmt(s lower.Stmt) ([]lower.Stmt, []*lower.Local) {
	switch s := s.(type) {
	case *lower.Break:
		flag := w.flag(s.Label)
		return []lower.Stmt{set(s.At, flag, true)}, []*lower.Local{flag}

	case *lower.Return:
		if w.single {
			return nil, nil // the end of the function
		}
		var out []lower.Stmt
		if w.result != nil {
			out = append(out, &lower.Assign{At: s.At, Dst: &lower.LocalRef{Local: w.result}, Src: s.Value})
		}
		if s == w.last {
			return out, nil // nothing follows that must not run
		}
		if w.done == nil {
			w.done = w.newFlag("done")
		}
		return append(out, set(s.At, w.done, true)), []*lower.Local{w.done}

	case *lower.If:
		then, a := w.list(s.Then)
		otherwise, b := w.list(s.Else)
		return []lower.Stmt{&lower.If{At: s.At, Cond: s.Cond, Then: then, Else: otherwise}}, union(a, b)

	case *lower.Block:
		body, sets := w.list(s.Stmts)
		flag := w.left[s.Label]
		if flag == nil {
			return []lower.Stmt{&lower.Block{At: s.At, Stmts: body}}, sets
		}
		return append([]lower.Stmt{set(s.At, flag, false)}, &lower.Block{At: s.At, Stmts: body}), without(sets, flag)

	case *lower.Loop:
		in := s.Body
		var until lower.Expr
		if len(in) > 0 {
			// The loop of a condition starts with the test that leaves it.
			if test, ok := in[0].(*lower.If); ok && len(test.Then) == 1 && len(test.Else) == 0 {
				if b, ok := test.Then[0].(*lower.Break); ok && b.Label == s.Label {
					until, in = w.negate(test.Cond), in[1:]
				}
			}
		}
		body, sets := w.list(in)
		flag := w.left[s.Label]
		w.ask(sets)
		loop := &while{Loop: &lower.Loop{At: s.At, Body: body}, flags: sets, until: until}
		if flag == nil {
			return []lower.Stmt{loop}, sets
		}
		return []lower.Stmt{set(s.At, flag, false), loop}, without(sets, flag)
	}
	return []lower.Stmt{s}, nil
}

// flag returns the flag that says that the Loop or the Block with the label
// was left. It is cleared wherever its statement starts, also outside a loop:
// setjmp can return a second time to a place before it.
func (w *flow) flag(l *lower.Label) *lower.Local {
	if w.left[l] == nil {
		w.left[l] = w.newFlag("left_" + l.Name)
	}
	return w.left[l]
}

func (w *flow) newFlag(name string) *lower.Local {
	flag := &lower.Local{Name: name, Type: lower.BoolType}
	w.flags = append(w.flags, flag)
	return flag
}

// ask notes that a condition asks the flags.
func (w *flow) ask(flags []*lower.Local) {
	for _, flag := range flags {
		w.asked[flag] = true
	}
}

// drop leaves out the statements that set a flag that nothing asks: the jump
// was the last thing in what it left. A C compiler warns about a variable that
// is only written.
func (w *flow) drop(list []lower.Stmt) []lower.Stmt {
	var out []lower.Stmt
	for _, s := range list {
		switch s := s.(type) {
		case *lower.Assign:
			if ref, ok := s.Dst.(*lower.LocalRef); ok && w.isFlag(ref.Local) && !w.asked[ref.Local] {
				continue
			}
		case *lower.If:
			s.Then, s.Else = w.drop(s.Then), w.drop(s.Else)
		case *lower.Block:
			s.Stmts = w.drop(s.Stmts)
		case *guard:
			s.Stmts = w.drop(s.Stmts)
			if len(s.Stmts) == 0 {
				continue
			}
		case *while:
			s.Body = w.drop(s.Body)
		}
		out = append(out, s)
	}
	return out
}

func (w *flow) isFlag(l *lower.Local) bool {
	for _, flag := range w.flags {
		if flag == l {
			return true
		}
	}
	return false
}

// set returns the statement that gives a flag its value.
func set(at source.Pos, flag *lower.Local, value bool) lower.Stmt {
	bits := uint64(0)
	if value {
		bits = 1
	}
	return &lower.Assign{At: at, Dst: &lower.LocalRef{Local: flag}, Src: &lower.Const{Typ: lower.BoolType, Bits: bits}}
}

// union returns the flags of a and then those of b that a does not have, in a
// list of its own.
func union(a, b []*lower.Local) []*lower.Local {
	out := append([]*lower.Local(nil), a...)
	for _, x := range b {
		out = append(without(out, x), x)
	}
	return out
}

// without returns the flags of list but for one, in a list of its own.
func without(list []*lower.Local, flag *lower.Local) []*lower.Local {
	var out []*lower.Local
	for _, x := range list {
		if x != flag {
			out = append(out, x)
		}
	}
	return out
}

// negate returns the condition that is true when cond is false. The opposite
// of a comparison of floats is no comparison: with a NaN both are false.
func (w *flow) negate(cond lower.Expr) lower.Expr {
	switch e := cond.(type) {
	case *lower.Unary:
		if e.Op == lower.Not {
			if _, ok := w.rules.Apply(rewrite.NotNot, condition, 0, 0); ok {
				return e.X
			}
		}
	case *lower.Binary:
		opposite := map[lower.Op]lower.Op{
			lower.Eq: lower.Ne, lower.Ne: lower.Eq, lower.Lt: lower.Ge, lower.Ge: lower.Lt, lower.Le: lower.Gt, lower.Gt: lower.Le,
		}
		op := opposite[e.Op]
		if _, ok := w.rules.Apply(rewrite.NotCompare, rewrite.Variant{T: lower.RuleType(e.X.Type()), Cmp: e.Op.Rule()}, 0, 0); ok {
			turned := *e
			turned.Op = op
			return &turned
		}
	}
	return &lower.Unary{Op: lower.Not, X: cond}
}

// A wayOut is a Return and where it stands.
type wayOut struct {
	ret  *lower.Return
	list []lower.Stmt
	at   int
}

// returnsOf adds the Return statements of list to out: the first of each list,
// since nothing after it runs.
func returnsOf(list []lower.Stmt, out []wayOut) []wayOut {
	for i, s := range list {
		switch s := s.(type) {
		case *lower.Return:
			return append(out, wayOut{s, list, i})
		case *lower.If:
			out = returnsOf(s.Then, out)
			out = returnsOf(s.Else, out)
		case *lower.Loop:
			out = returnsOf(s.Body, out)
		case *lower.Block:
			out = returnsOf(s.Stmts, out)
		}
	}
	return out
}

// sharedTail returns how many statements in front of every Return of f are the
// same, so that they can stand once at the end. same says that all of them
// return the same expression, which is then worked out there too; otherwise
// the value is worked out before those statements run, and only as many are
// counted as cannot change it.
func sharedTail(f *lower.Func, returns []wayOut, same bool) int {
	if len(returns) < 2 {
		return 0
	}
	switch f.Body[len(f.Body)-1].(type) {
	case *lower.Return, *lower.Panic:
	default:
		return 0 // the function also ends by running to its end
	}
	n := 0
	for {
		first := returns[0]
		if first.at <= n {
			return n
		}
		s := first.list[first.at-1-n]
		if jumps(s) {
			return n
		}
		for _, r := range returns {
			if r.at <= n || !sameNode(reflect.ValueOf(s), reflect.ValueOf(r.list[r.at-1-n])) {
				return n
			}
			if !same && !isPop(s) && !settled(r.ret.Value) {
				return n
			}
		}
		n++
	}
}

// callsTwice reports whether list calls a function that can return a second
// time (setjmp). What a function changes between the two is lost, unless its
// variable is volatile (C11, 7.13.2.1): the flags and the result of strictFunc
// are, in such a function.
func callsTwice(list []lower.Stmt) bool {
	for _, s := range list {
		switch s := s.(type) {
		case *lower.CallStmt:
			if fn, ok := s.Fn.(*lower.FuncAddr); ok && returnsTwice[fn.Fn.Extern] {
				return true
			}
		case *lower.If:
			if callsTwice(s.Then) || callsTwice(s.Else) {
				return true
			}
		case *lower.Loop:
			if callsTwice(s.Body) {
				return true
			}
		case *lower.Block:
			if callsTwice(s.Stmts) {
				return true
			}
		}
	}
	return false
}

// jumps reports whether a Break or a Return stands in s, also one that stays
// inside s.
func jumps(s lower.Stmt) bool {
	switch s := s.(type) {
	case *lower.Break, *lower.Return, *lower.Loop, *lower.Block:
		return true
	case *lower.If:
		for _, x := range append(append([]lower.Stmt(nil), s.Then...), s.Else...) {
			if jumps(x) {
				return true
			}
		}
	}
	return false
}

// isPop reports whether s takes the step of the function off the route: it stores in the
// first field of the context, through the variable that holds the context. Only
// the runtime reads a route, and its functions have no frame, so no value that
// a function returns can depend on it.
func isPop(s lower.Stmt) bool {
	a, ok := s.(*lower.Assign)
	if !ok {
		return false
	}
	field, ok := a.Dst.(*lower.FieldOf)
	if !ok {
		return false
	}
	if _, ok := field.X.(*lower.Deref); !ok {
		return false
	}
	ctx, ok := field.X.Type().(*lower.Struct)
	return ok && (ctx == lower.Layout64.ContextType || ctx == lower.Layout32.ContextType) && ctx.Fields[field.Index].Name == "route"
}

// settled reports whether the value of a Return is the same before and after
// the statements that a function ends with: a constant, or a variable that the
// lowering made for one value (Local.Temp), whose address nothing has.
func settled(e lower.Expr) bool {
	switch e := e.(type) {
	case nil:
		return true
	case *lower.Const, *lower.Zero, *lower.FuncAddr, *lower.DataAddr:
		return true
	case *lower.Convert:
		return settled(e.X)
	case *lower.Load:
		ref, ok := e.X.(*lower.LocalRef)
		return ok && ref.Local.Temp
	}
	return false
}

// sameNode reports whether two statements or expressions of one function are
// the same but for their positions in the source: the same operations on the
// same variables, functions and constants.
func sameNode(a, b reflect.Value) bool {
	if !a.IsValid() || !b.IsValid() {
		return a.IsValid() == b.IsValid()
	}
	if a.Type() != b.Type() {
		return false
	}
	if a.Type() == reflect.TypeFor[source.Pos]() {
		return true
	}
	if a.Kind() == reflect.Pointer || a.Kind() == reflect.Interface {
		if a.IsNil() || b.IsNil() {
			return a.IsNil() == b.IsNil()
		}
		if a.CanInterface() {
			switch x := a.Interface().(type) {
			case *lower.Local, *lower.Global, *lower.Func, *lower.Data, *lower.Label:
				return a.Interface() == b.Interface()
			case lower.Type:
				y, ok := b.Interface().(lower.Type)
				return ok && lower.Same(x, y)
			}
		}
		return sameNode(a.Elem(), b.Elem())
	}
	switch a.Kind() {
	case reflect.Struct:
		for i := range a.NumField() {
			if !sameNode(a.Field(i), b.Field(i)) {
				return false
			}
		}
		return true
	case reflect.Slice, reflect.Array:
		if a.Len() != b.Len() {
			return false
		}
		for i := range a.Len() {
			if !sameNode(a.Index(i), b.Index(i)) {
				return false
			}
		}
		return true
	}
	return a.Comparable() && a.Equal(b)
}

// noFlag writes the condition that no flag is set: "!done", or
// "!(left_L1 || done)".
func (g *generator) noFlag(flags []*lower.Local) string {
	names := make([]string, len(flags))
	for i, flag := range flags {
		names[i] = g.locals[flag]
	}
	if len(names) == 1 {
		return "!" + names[0]
	}
	return "!(" + strings.Join(names, " || ") + ")"
}

// strictGuard writes a guard.
func (g *generator) strictGuard(s *guard) {
	g.linef("if (%s) {", g.noFlag(s.flags))
	g.depth++
	g.stmts(s.Stmts)
	g.depth--
	g.linef("}")
}

// strictWhile writes a while. The flags are asked first: what the condition
// reads may be past the end once the loop was left.
func (g *generator) strictWhile(s *while) {
	cond := "true"
	switch {
	case len(s.flags) > 0 && s.until != nil:
		cond = g.noFlag(s.flags) + " && " + g.expr(s.until)
	case len(s.flags) > 0:
		cond = g.noFlag(s.flags)
	case s.until != nil:
		cond = g.value(s.until)
	}
	g.linef("while (%s) {", cond)
	g.depth++
	g.stmts(s.Body)
	g.depth--
	g.linef("}")
}
