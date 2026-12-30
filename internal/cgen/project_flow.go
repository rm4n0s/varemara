package cgen

import "github.com/rm4n0s/varemara/internal/lower"

// sourceFlow records which enclosing exits are spelled break and continue
// here. More distant exits keep their original, function-local labels.
type sourceFlow struct {
	stop, next *lower.Label
	jump       map[*lower.Label]bool
	results    map[*lower.CallStmt]*lower.Assign
	omit       map[*lower.Local]bool
}

func (g *generator) sourceFlow(f *lower.Func) *sourceFlow {
	w := &sourceFlow{jump: map[*lower.Label]bool{}, results: map[*lower.CallStmt]*lower.Assign{}, omit: map[*lower.Local]bool{}}
	if callsTwice(f.Body) {
		return w
	}
	var scan func([]lower.Stmt)
	scan = func(list []lower.Stmt) {
		for i, s := range list {
			switch s := s.(type) {
			case *lower.If:
				scan(s.Then)
				scan(s.Else)
			case *lower.Block:
				scan(s.Stmts)
			case *lower.Loop:
				scan(s.Body)
			case *lower.CallStmt:
				// A temporary used only to ferry this call's result to
				// the next simple store needs no C variable. Count every
				// occurrence, including writes, field bases and addresses.
				dst, ok := s.Dst.(*lower.LocalRef)
				if !ok || i+1 == len(list) || g.project.occurrences[dst.Local] != 2 ||
					!dst.Local.Temp || dst.Local.Debug != nil || lower.Empty(dst.Type()) {
					continue
				}
				store, ok := list[i+1].(*lower.Assign)
				if !ok || !lower.Same(dst.Type(), store.Dst.Type()) {
					continue
				}
				load, ok := store.Src.(*lower.Load)
				if !ok {
					continue
				}
				ref, ok := load.X.(*lower.LocalRef)
				if !ok || ref.Local != dst.Local {
					continue
				}
				switch store.Dst.(type) {
				case *lower.LocalRef, *lower.GlobalRef:
					w.results[s] = store
					w.omit[dst.Local] = true
				}
			}
		}
	}
	scan(f.Body)
	return w
}

func (g *generator) sourceJump(label *lower.Label) {
	switch label {
	case g.flow.stop:
		g.linef("break;")
	case g.flow.next:
		g.linef("continue;")
	default:
		g.flow.jump[label] = true
		g.linef("goto %s;", label.Name)
	}
}

// sourceLoop recognizes the header and optional continue block made by
// lower.forStmt. In particular a continue must run the post statement.
func (g *generator) sourceLoop(loop *lower.Loop) {
	body := loop.Body
	cond := ""
	if len(body) > 0 {
		if test, ok := body[0].(*lower.If); ok && len(test.Then) == 1 && len(test.Else) == 0 {
			neg, unary := test.Cond.(*lower.Unary)
			br, exit := test.Then[0].(*lower.Break)
			if unary && neg.Op == lower.Not && exit && br.Label == loop.Label {
				cond = g.value(neg.X)
				body = body[1:]
			}
		}
	}
	stop, next := g.flow.stop, g.flow.next
	g.flow.stop, g.flow.next = loop.Label, nil
	post := ""
	if len(body) == 1 || len(body) == 2 {
		if b, ok := body[0].(*lower.Block); ok && b.Label != nil && b.Label.Used {
			if len(body) == 2 && g.set == nil {
				if a, ok := body[1].(*lower.Assign); ok && !lower.Empty(a.Dst.Type()) {
					post = unwrap(g.place(a.Dst)) + " = " + g.value(a.Src)
				}
			}
			if len(body) == 1 || post != "" {
				g.flow.next = b.Label
				body = b.Stmts
			}
		}
	}
	switch {
	case post != "":
		g.linef("for (; %s; %s) {", cond, post)
	case cond != "":
		g.linef("while (%s) {", cond)
	default:
		g.linef("for (;;) {")
	}
	g.depth++
	g.stmts(body)
	// A continue from a nested loop needs an explicit jump. Its target
	// stays inside this body so C still executes the post and condition.
	g.label(g.flow.next)
	g.depth--
	g.linef("}")
	g.label(loop.Label)
	g.flow.stop, g.flow.next = stop, next
}

// sourceSwitch recognizes the second block of lower.switchStmt. The first
// block still evaluates the case expressions, including any calls, in order.
// Every nonfinal arm must jump out. Keep the original chain for fallthrough.
func (g *generator) sourceSwitch(b *lower.Block) bool {
	if len(b.Stmts) < 2 || b.Label == nil {
		return false
	}
	var sel *lower.Local
	for i, s := range b.Stmts {
		arm, ok := s.(*lower.If)
		if !ok || len(arm.Else) != 0 {
			return false
		}
		eq, ok := arm.Cond.(*lower.Binary)
		if !ok || eq.Op != lower.Eq {
			return false
		}
		index, ok := eq.Y.(*lower.Const)
		if !ok || index.Bits != uint64(i) {
			return false
		}
		load, ok := eq.X.(*lower.Load)
		if !ok {
			return false
		}
		ref, ok := load.X.(*lower.LocalRef)
		if !ok || i > 0 && ref.Local != sel {
			return false
		}
		sel = ref.Local
		if typ, ok := sel.Type.(*lower.Int); !ok || typ.Bits < 32 {
			return false
		}
		if i+1 < len(b.Stmts) {
			if len(arm.Then) == 0 {
				return false
			}
			switch arm.Then[len(arm.Then)-1].(type) {
			case *lower.Return, *lower.Break, *lower.Panic:
			default:
				return false
			}
		}
	}
	stop := g.flow.stop
	g.flow.stop = b.Label
	g.linef("switch (%s) {", g.locals[sel])
	for i, s := range b.Stmts {
		g.pos = s.Pos()
		g.linef("case %d: {", i)
		g.depth++
		g.stmts(s.(*lower.If).Then)
		g.depth--
		g.linef("}")
	}
	g.linef("}")
	g.flow.stop = stop
	g.label(b.Label)
	return true
}
