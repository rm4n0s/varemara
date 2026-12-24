package walk

import "github.com/rm4n0s/varemara/internal/lower"

// A Slot is where a parameter or a variable lives.
type Slot struct {
	Off       int32 // from the register of the frame
	ByAddr    bool  // the slot holds the address of the value: a large parameter
	Addressed bool  // the program has a pointer to it, or may write to it in parts
	Written   bool  // something is assigned to it
	seen      bool
	Zero      bool // it may be read before it is written: it starts as zero
	block     int  // the block that its first write stands in
}

// Vars are the parameters and the variables of the function that a generator
// writes. One is used for one function after the other.
type Vars struct {
	Slots map[*lower.Local]*Slot

	fn     *lower.Func
	memory []Slot // behind Slots
	blocks []bool // whether each block is open, see Scan
}

// NewVars returns Vars for Scan.
func NewVars() Vars { return Vars{Slots: map[*lower.Local]*Slot{}} }

// Scan reads the body of a function once, before any code is written, and
// finds out about its variables: which of them the program has a pointer to,
// which parameters it assigns to, and which variables may be read before they
// are written.
//
// A variable starts as zero. When its first mention in the source is an
// assignment to the whole of it, and every later mention stands in the block
// of that assignment or in a block inside it, then no way leads to a read
// that does not come by the assignment, since the lowered form jumps only out
// of blocks: its start value is never seen.
func (v *Vars) Scan(f *lower.Func) {
	v.fn = f
	clear(v.Slots)
	if need := len(f.Params) + len(f.Locals); cap(v.memory) < need {
		v.memory = make([]Slot, need)
	}
	v.memory = v.memory[:0]
	for _, l := range f.Params {
		v.memory = append(v.memory, Slot{seen: true})
		v.Slots[l] = &v.memory[len(v.memory)-1]
	}
	for _, l := range f.Locals {
		v.memory = append(v.memory, Slot{})
		v.Slots[l] = &v.memory[len(v.memory)-1]
	}
	v.blocks = v.blocks[:0]
	v.scanBlock(f.Body)
}

func (v *Vars) scanBlock(list []lower.Stmt) {
	id := len(v.blocks)
	v.blocks = append(v.blocks, true)
	for _, s := range list {
		v.scanStmt(s, id)
	}
	v.blocks[id] = false
}

func (v *Vars) scanStmt(s lower.Stmt, block int) {
	switch s := s.(type) {
	case *lower.Assign:
		v.scanExpr(s.Src)
		v.scanDst(s.Dst, block)
	case *lower.CallStmt:
		v.scanExpr(s.Fn)
		for _, a := range s.Args {
			v.scanExpr(a)
		}
		if s.Dst != nil {
			v.scanDst(s.Dst, block)
		}
	case *lower.Atomic:
		v.scanExpr(s.Addr)
		for _, a := range s.Args {
			v.scanExpr(a)
		}
		if s.Dst != nil {
			v.scanDst(s.Dst, block)
		}
	case *lower.NilCheck:
		v.scanExpr(s.Ptr)
		v.scanStmt(s.Panic(), block)
	case *lower.If:
		v.scanExpr(s.Cond)
		v.scanBlock(s.Then)
		v.scanBlock(s.Else)
	case *lower.Loop:
		v.scanBlock(s.Body)
	case *lower.Block:
		v.scanBlock(s.Stmts)
	case *lower.Return:
		if s.Value != nil {
			v.scanExpr(s.Value)
		}
	case *lower.Panic:
		if ctx := v.fn.OwnCtx; ctx != nil {
			v.scanExpr(&lower.Load{X: &lower.LocalRef{Local: ctx}})
		}
		for _, a := range s.Args {
			v.scanExpr(a)
		}
	case *lower.VecStore:
		v.scanExpr(s.Ptr)
		v.scanExpr(s.X)
		if s.Len != nil {
			v.scanExpr(s.Len)
		}
	}
}

// scanDst looks at a place that is assigned to.
func (v *Vars) scanDst(p lower.Place, block int) {
	if l, ok := p.(*lower.LocalRef); ok {
		s := v.Slots[l.Local]
		s.Written = true
		if !s.seen {
			s.seen = true
			s.block = block
			return
		}
		v.mention(s)
		return
	}
	if l := Root(p); l != nil {
		v.Slots[l].Written = true
	}
	v.scanPlace(p)
}

func (v *Vars) scanPlace(p lower.Place) {
	switch p := p.(type) {
	case *lower.LocalRef:
		v.mention(v.Slots[p.Local])
	case *lower.Deref:
		v.scanExpr(p.Ptr)
	case *lower.FieldOf:
		v.scanPlace(p.X)
	case *lower.IndexOf:
		v.scanPlace(p.X)
		v.scanExpr(p.Index)
	case *lower.VecElem:
		v.scanPlace(p.X)
		v.scanExpr(p.Index)
	}
}

// mention notes a use of a variable that is not the first write to it.
func (v *Vars) mention(s *Slot) {
	if !s.seen {
		s.seen = true
		s.Zero = true
	} else if !v.blocks[s.block] {
		s.Zero = true
	}
}

func (v *Vars) scanExpr(e lower.Expr) {
	switch e := e.(type) {
	case *lower.Load:
		v.scanPlace(e.X)
	case *lower.AddrOf:
		if l := Root(e.X); l != nil {
			v.Slots[l].Addressed = true
		}
		v.scanPlace(e.X)
	case *lower.Unary:
		v.scanExpr(e.X)
	case *lower.Binary:
		v.scanExpr(e.X)
		v.scanExpr(e.Y)
	case *lower.Convert:
		v.scanExpr(e.X)
	case *lower.Const, *lower.Zero, *lower.FuncAddr, *lower.DataAddr:
	case lower.VecExpr:
		for _, x := range e.Operands() {
			v.scanExpr(x)
		}
	}
}

// Root returns the variable that a place is a part of, or nil.
func Root(p lower.Place) *lower.Local {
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
