package amd64

import "github.com/rm4n0s/varemara/internal/lower"

// scan reads the body of a function once, before any code is written, and
// finds out about its variables: which of them the program has a pointer to,
// which parameters it assigns to, and which variables may be read before they
// are written.
//
// A variable starts as zero. When its first mention in the source is an
// assignment to the whole of it, and every later mention stands in the block
// of that assignment or in a block inside it, then no way leads to a read
// that does not come by the assignment, since the lowered form jumps only out
// of blocks: its start value is never seen.
func (g *Gen) scan(f *lower.Func) {
	g.blocks = g.blocks[:0]
	g.scanBlock(f.Body)
}

func (g *Gen) scanBlock(list []lower.Stmt) {
	id := len(g.blocks)
	g.blocks = append(g.blocks, true)
	for _, s := range list {
		g.scanStmt(s, id)
	}
	g.blocks[id] = false
}

func (g *Gen) scanStmt(s lower.Stmt, block int) {
	switch s := s.(type) {
	case *lower.Assign:
		g.scanExpr(s.Src)
		g.scanDst(s.Dst, block)
	case *lower.CallStmt:
		g.scanExpr(s.Fn)
		for _, a := range s.Args {
			g.scanExpr(a)
		}
		if s.Dst != nil {
			g.scanDst(s.Dst, block)
		}
	case *lower.Atomic:
		g.scanExpr(s.Addr)
		for _, a := range s.Args {
			g.scanExpr(a)
		}
		if s.Dst != nil {
			g.scanDst(s.Dst, block)
		}
	case *lower.NilCheck:
		g.scanExpr(s.Ptr)
		g.scanStmt(s.Panic(), block)
	case *lower.If:
		g.scanExpr(s.Cond)
		g.scanBlock(s.Then)
		g.scanBlock(s.Else)
	case *lower.Loop:
		g.scanBlock(s.Body)
	case *lower.Block:
		g.scanBlock(s.Stmts)
	case *lower.Return:
		if s.Value != nil {
			g.scanExpr(s.Value)
		}
	case *lower.Panic:
		if ctx := g.fn.OwnCtx; ctx != nil {
			g.scanExpr(&lower.Load{X: &lower.LocalRef{Local: ctx}})
		}
		for _, a := range s.Args {
			g.scanExpr(a)
		}
	case *lower.VecStore:
		g.scanExpr(s.Ptr)
		g.scanExpr(s.X)
		if s.Len != nil {
			g.scanExpr(s.Len)
		}
	}
}

// scanDst looks at a place that is assigned to.
func (g *Gen) scanDst(p lower.Place, block int) {
	if l, ok := p.(*lower.LocalRef); ok {
		s := g.locals[l.Local]
		s.written = true
		if !s.seen {
			s.seen = true
			s.block = block
			return
		}
		g.mention(s)
		return
	}
	if l := root(p); l != nil {
		g.locals[l].written = true
	}
	g.scanPlace(p)
}

func (g *Gen) scanPlace(p lower.Place) {
	switch p := p.(type) {
	case *lower.LocalRef:
		g.mention(g.locals[p.Local])
	case *lower.Deref:
		g.scanExpr(p.Ptr)
	case *lower.FieldOf:
		g.scanPlace(p.X)
	case *lower.IndexOf:
		g.scanPlace(p.X)
		g.scanExpr(p.Index)
	case *lower.VecElem:
		g.scanPlace(p.X)
		g.scanExpr(p.Index)
	}
}

// mention notes a use of a variable that is not the first write to it.
func (g *Gen) mention(s *slot) {
	if !s.seen {
		s.seen = true
		s.zero = true
	} else if !g.blocks[s.block] {
		s.zero = true
	}
}

func (g *Gen) scanExpr(e lower.Expr) {
	switch e := e.(type) {
	case *lower.Load:
		g.scanPlace(e.X)
	case *lower.AddrOf:
		if l := root(e.X); l != nil {
			g.locals[l].addressed = true
		}
		g.scanPlace(e.X)
	case *lower.Unary:
		g.scanExpr(e.X)
	case *lower.Binary:
		g.scanExpr(e.X)
		g.scanExpr(e.Y)
	case *lower.Convert:
		g.scanExpr(e.X)
	case *lower.Const, *lower.Zero, *lower.FuncAddr, *lower.DataAddr:
	case lower.VecExpr:
		for _, x := range e.Operands() {
			g.scanExpr(x)
		}
	}
}

// root returns the variable that a place is a part of, or nil.
func root(p lower.Place) *lower.Local {
	for {
		switch q := p.(type) {
		case *lower.LocalRef:
			return q.Local
		case *lower.FieldOf:
			p = q.X
		case *lower.IndexOf:
			p = q.X
		case *lower.VecElem:
			p = q.X
		default:
			return nil
		}
	}
}
