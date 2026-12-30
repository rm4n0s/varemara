package amd64

import (
	"encoding/binary"
	"math"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/native/walk"
)

// The generator of the checked mode (SPEC §22.4). It has one shape of code for
// each operation of the lowered form, and docs/qualification/SHAPES-native.md
// has them all; the tests hold the two together. Nothing is chosen for speed:
// what the code of an operation is depends on the operation and on the types,
// never on what its operands are.
//
//   - The value of an expression is worked out into rax: a number with its sign or
//     zeros up to 64 bits, a float as its bits. A value that waits for another
//     one waits on the stack.
//   - The place of a value is worked out as an address, into rax too.
//   - A struct or an array is handled by its address.
//   - Every parameter and every variable has a place in the frame, and every
//     variable starts as zero.

// A shapes writes one function after the other into buf.
type shapes struct {
	buf   *Buf
	syms  Symbols
	check *lower.Func // what a Panic calls, or nil

	fn     *lower.Func
	places map[*lower.Local]int32 // where each parameter and variable is, from rbp
	labels []openLabel

	frame    int32 // the bytes of the frame that are given out, below rbp
	maxFrame int32
	out      int32 // the bytes for arguments on the stack, at the lower end of the frame
	sret     int32 // where the address for a large result is kept, below rbp

	// wide says that something in the frame has an alignment of 32, so the frame
	// has it too. It is found out on the way, as in Gen.
	wide, needWide bool

	stack   walk.Frame    // what the function that was written last takes
	flow    *walk.Tracker // see Gen
	missing string        // the first construct that has no shape
}

// largeMove is the number of bytes up to which a struct is copied, or made
// zero, word by word, and not with an instruction that repeats.
const largeMove = 64

// function writes the code of f at the end of the buffer. It fails with the tag
// NativeNotYet for what has no shape.
func (s *shapes) function(f *lower.Func) error {
	start, fixups := len(s.buf.Code), len(s.buf.Fixups)
	s.wide, s.needWide = false, false
	s.write(f)
	if s.needWide {
		s.buf.Code, s.buf.Fixups = s.buf.Code[:start], s.buf.Fixups[:fixups]
		s.buf.DropLabels()
		s.wide, s.needWide = true, false
		s.write(f)
	}
	if err := s.buf.FinishLabels(); err != nil {
		return err
	}
	if s.missing != "" {
		return errors.New(TagNativeNotYet, "the checked mode of the native backend has no shape for a part of this program", "function", f.Name, "construct", s.missing)
	}
	return nil
}

func (s *shapes) lack(what string) {
	if s.missing == "" {
		s.missing = what
	}
}

func (s *shapes) write(f *lower.Func) {
	b := s.buf
	s.fn, s.places, s.labels = f, map[*lower.Local]int32{}, s.labels[:0]
	s.frame, s.maxFrame, s.out, s.sret, s.missing = 0, 0, 0, 0, ""
	s.flow.Begin(b.Len())
	b.TrackBacks(s.flow != nil)

	b.Push(RBP)
	pushed := int32(0) // what the start has pushed below rbp
	if s.wide {
		// The profiler of the runtime (profFirst in std/runtime) knows such a
		// frame by its first instructions, those of Gen, and finds the old rsp
		// in r11 for 22 bytes, and in the word below rbp from then on.
		b.MovRR(W64, R11, RSP)
		b.MovRR(W64, RBP, RSP)
		b.AluRI(AND, W64, RBP, -32)
		b.MovRR(W64, RSP, RBP)
		b.Push(R11)
		pushed = 8
		s.alloc(8, 8)
	} else {
		b.MovRR(W64, RBP, RSP)
	}
	b.MovRI(R11, math.MaxInt32) // the size of the frame is known at the end
	sizeAt := b.Len() - 4
	b.AluRR(SUB, W64, RSP, R11)
	b.stack = depth{}
	if s.wide {
		b.MovRM(W64, R10, MemB(RBP, -8))
	}
	s.params()
	s.variables()
	s.stmts(f.Body)
	s.leave()
	size := (s.maxFrame + s.out + 31) &^ 31
	s.stack = b.stack.frameOf(size, s.wide)
	binary.LittleEndian.PutUint32(b.Code[sizeAt:], uint32(size-pushed))
}

// leave returns from the function.
func (s *shapes) leave() {
	if s.wide {
		s.buf.MovRM(W64, RSP, MemB(RBP, -8))
		s.buf.Pop(RBP)
		s.buf.stack.now += wordSize // it is the push of the prologue
	} else {
		s.buf.Leave()
	}
	s.buf.Ret()
}

// alloc gives out a place in the frame and returns where it is, from rbp.
func (s *shapes) alloc(size, align int64) int32 {
	end, ok := walk.InFrame(s.frame, size, align)
	if !ok {
		s.lack(walk.LargeFrame)
	}
	s.frame = end
	s.maxFrame = max(s.maxFrame, s.frame)
	if align > 16 && !s.wide {
		s.needWide = true
	}
	return -s.frame
}

func (s *shapes) allocFor(t lower.Type) int32 {
	return s.alloc(lower.Sizeof(t), max(lower.Alignof(t), 1))
}

// params stores the arguments into the frame: first each word that came, in
// the order of the calling convention, which is where a number, a pointer or a
// float then lives; then a copy of each struct and array.
func (s *shapes) params() {
	b := s.buf
	walk := sysV.walk()
	home := func(c class) int32 {
		loc := walk.next(c)
		at := s.alloc(8, 8)
		switch {
		case loc.reg != NoReg:
			b.MovMR(W64, MemB(RBP, at), loc.reg)
		case loc.stack >= 0:
			from := RBP
			if s.wide {
				from = R10
			}
			b.MovRM(W64, RAX, MemB(from, 16+loc.stack))
			b.MovMR(W64, MemB(RBP, at), RAX)
		default:
			b.MovMX(W64, MemB(RBP, at), loc.xreg)
		}
		return at
	}
	result := classOf(s.fn.Result) == classMem
	for i, p := range s.fn.Params {
		if i == 1 && result {
			s.sret = home(classMem)
		}
		if c := classOf(p.Type); c != classNone {
			s.places[p] = home(c)
		} else {
			s.places[p] = s.alloc(0, 1)
		}
	}
	if len(s.fn.Params) <= 1 && result {
		s.sret = home(classMem)
	}
	for _, p := range s.fn.Params {
		if classOf(p.Type) == classMem {
			at := s.allocFor(p.Type)
			b.MovRM(W64, RCX, MemB(RBP, s.places[p]))
			b.Lea(RAX, MemB(RBP, at))
			s.copy(lower.Sizeof(p.Type))
			s.places[p] = at
		}
	}
}

// variables gives the variables their places, in their order, and makes all of
// them zero.
func (s *shapes) variables() {
	start := s.frame
	for _, l := range s.fn.Locals {
		s.places[l] = s.allocFor(l.Type)
	}
	if size := s.frame - start; size > 0 {
		s.buf.Lea(RAX, MemB(RBP, -s.frame))
		s.zero(int64(size))
	}
}

// copy copies n bytes from where rcx points to where rax points. It may change
// rcx, rdx, rsi and rdi.
func (s *shapes) copy(n int64) {
	b := s.buf
	if n > largeMove {
		b.MovRR(W64, RDI, RAX)
		b.MovRR(W64, RSI, RCX)
		b.MovRI(RCX, n)
		b.RepMovsb()
		return
	}
	words(n, func(w Width, at int32) {
		b.MovRM(w, RDX, MemB(RCX, at))
		b.MovMR(w, MemB(RAX, at), RDX)
	})
}

// zero makes n bytes zero where rax points. It may change rax, rcx and rdi.
func (s *shapes) zero(n int64) {
	b := s.buf
	if n > largeMove {
		b.MovRR(W64, RDI, RAX)
		b.MovRI(RCX, n)
		b.MovRI(RAX, 0)
		b.RepStosb()
		return
	}
	words(n, func(w Width, at int32) { b.MovMI(w, MemB(RAX, at), 0) })
}

// words calls f for the words that n bytes are made of: as many of 8 bytes as
// there are, then at most one each of 4, 2 and 1.
func words(n int64, f func(w Width, at int32)) {
	at := int64(0)
	for _, w := range [...]Width{W64, W32, W16, W8} {
		for ; n-at >= w.bytes(); at += w.bytes() {
			f(w, int32(at))
		}
	}
}

func (s *shapes) stmts(list []lower.Stmt) {
	for _, st := range list {
		// What a statement keeps in the frame is free again after it.
		frame := s.frame
		s.stmt(st)
		s.frame = frame
	}
}

func (s *shapes) stmt(st lower.Stmt) {
	b := s.buf
	switch st := st.(type) {
	case *lower.Assign:
		s.assign(st)
	case *lower.CallStmt:
		s.flow.Statement(st)
		s.call(st.Dst, st.Fn, st.Args)
	case *lower.Atomic:
		s.atomic(st)

	case *lower.NilCheck:
		after := b.NewLabel()
		s.value(st.Ptr)
		b.TestRR(W64, RAX, RAX)
		b.Jcc(CondNE, after)
		s.flow.Statement(st)
		s.panic(st.Panic())
		b.Bind(after)

	case *lower.If:
		other, after := b.NewLabel(), b.NewLabel()
		s.value(st.Cond)
		b.TestRR(W64, RAX, RAX)
		b.Jcc(CondE, other)
		s.stmts(st.Then)
		b.Jmp(after)
		b.Bind(other)
		s.stmts(st.Else)
		b.Bind(after)

	case *lower.Loop:
		top, after := b.NewLabel(), b.NewLabel()
		b.Bind(top)
		loop := s.flow.Loop(b.Len(), st)
		s.inside(st.Label, after, st.Body)
		s.flow.Back(b.Len(), loop)
		b.Jmp(top)
		b.Bind(after)

	case *lower.Block:
		after := b.NewLabel()
		s.inside(st.Label, after, st.Stmts)
		b.Bind(after)

	case *lower.Break:
		for i := len(s.labels) - 1; i >= 0; i-- {
			if s.labels[i].label == st.Label {
				b.Jmp(s.labels[i].at)
				return
			}
		}
		s.lack("a break out of no block")

	case *lower.Return:
		s.result(st.Value)
		s.leave()

	case *lower.Panic:
		s.flow.Statement(st)
		s.panic(st)

	default:
		s.lack("a statement")
	}
}

// inside writes the statements of a loop or a block whose Break goes to after.
func (s *shapes) inside(l *lower.Label, after Label, list []lower.Stmt) {
	s.labels = append(s.labels, openLabel{l, after})
	s.stmts(list)
	s.labels = s.labels[:len(s.labels)-1]
}

func (s *shapes) assign(st *lower.Assign) {
	b := s.buf
	t := st.Dst.Type()
	switch c := classOf(t); c {
	case classNone:
	case classMem:
		load, ok := st.Src.(*lower.Load)
		if !ok { // a Zero: there is no other value of this class
			s.address(st.Dst)
			s.zero(lower.Sizeof(t))
			return
		}
		s.address(load.X)
		b.Push(RAX)
		s.address(st.Dst)
		b.Pop(RCX)
		s.copy(lower.Sizeof(t))
	default:
		s.value(st.Src)
		s.store(st.Dst)
	}
}

// store stores the value in rax, which is no struct and no array, in a place.
func (s *shapes) store(dst lower.Place) {
	b := s.buf
	b.Push(RAX)
	s.address(dst)
	b.Pop(RCX)
	b.MovMR(width(dst.Type()), MemB(RAX, 0), RCX)
}

// result puts what a function returns where its caller looks for it.
func (s *shapes) result(v lower.Expr) {
	b := s.buf
	if v == nil {
		return
	}
	switch t := v.Type(); classOf(t) {
	case classInt:
		s.value(v)
	case classFloat:
		s.value(v)
		b.MovdXR(W64, 0, RAX)
	case classMem:
		load, ok := v.(*lower.Load)
		if ok {
			s.address(load.X)
			b.MovRR(W64, RCX, RAX)
		}
		b.MovRM(W64, RAX, MemB(RBP, s.sret))
		if ok {
			s.copy(lower.Sizeof(t))
		} else {
			s.zero(lower.Sizeof(t))
		}
	}
}

// panic ends the program through the runtime. The instruction behind the call
// is one that the processor refuses: nothing comes back.
func (s *shapes) panic(st *lower.Panic) {
	if ctx := s.fn.Context(); s.check != nil && ctx != nil {
		args := []lower.Expr{
			&lower.Load{X: &lower.LocalRef{Local: ctx}},
			&lower.Const{Typ: lower.Int32Type, Bits: uint64(st.Number())},
		}
		for _, a := range st.Args {
			args = append(args, &lower.Convert{To: lower.Int64Type, X: a})
		}
		for len(args) < len(s.check.Params) {
			args = append(args, &lower.Const{Typ: lower.Int64Type})
		}
		s.call(nil, &lower.FuncAddr{Fn: s.check}, args)
	}
	s.buf.Ud2()
}

// A word is one that a call passes, with the place where it waits and the one
// that it goes to.
type word struct {
	kept Mem
	to   argLoc
}

// call writes a call. What it passes is worked out first, word after word in
// the order of the calling convention, each into a place of the frame; then the
// words go from there to the stack and to the registers.
func (s *shapes) call(dst lower.Place, fn lower.Expr, args []lower.Expr) {
	b := s.buf
	t := fn.Type().(*lower.FuncPtr)
	resultClass := classOf(t.Result)

	walk := sysV.walk()
	var list []word
	keep := func(c class) {
		list = append(list, word{s.keep(), walk.next(c)})
	}
	// The address for a struct or an array that comes back: the place where it is
	// wanted, or one in the frame.
	result := func() {
		if dst != nil {
			s.address(dst)
		} else {
			b.Lea(RAX, MemB(RBP, s.allocFor(t.Result)))
		}
		keep(classMem)
	}
	named, isName := fn.(*lower.FuncAddr)
	var target Mem
	if !isName {
		s.value(fn)
		target = s.keep()
	}
	for i, a := range args {
		if i == 1 && resultClass == classMem {
			result()
		}
		switch c := classOf(a.Type()); c {
		case classNone:
		case classMem:
			s.passed(a)
			keep(c)
		default:
			s.value(a)
			keep(c)
		}
	}
	if len(args) <= 1 && resultClass == classMem {
		result()
	}
	s.out = max(s.out, walk.stack)

	for _, w := range list {
		if w.to.stack >= 0 {
			b.MovRM(W64, RAX, w.kept)
			b.MovMR(W64, MemB(RSP, w.to.stack), RAX)
		}
	}
	for _, w := range list {
		switch {
		case w.to.stack >= 0:
		case w.to.reg != NoReg:
			b.MovRM(W64, w.to.reg, w.kept)
		default:
			b.MovXM(W64, w.to.xreg, w.kept)
		}
	}
	if isName {
		s.flow.Call(b.Len(), named.Fn)
		if named.Fn.Variadic > 0 {
			// A function with a "..." reads in al how many of its arguments
			// came in the registers of floats.
			b.MovRI(RAX, int64(walk.floats))
		}
		b.CallSym(s.syms.Symbol(named.Fn))
	} else {
		b.MovRM(W64, RAX, target)
		s.flow.Call(b.Len(), nil)
		b.CallR(RAX)
	}

	switch {
	case dst == nil || resultClass == classMem || resultClass == classNone:
		return
	case resultClass == classFloat:
		b.MovdRX(width(t.Result), RAX, 0)
	}
	s.store(dst)
}

// keep stores rax in the frame until the statement ends.
func (s *shapes) keep() Mem {
	m := MemB(RBP, s.alloc(8, 8))
	s.buf.MovMR(W64, m, RAX)
	return m
}

// passed makes a copy of a struct or an array that a call passes, and puts its
// address into rax.
func (s *shapes) passed(a lower.Expr) {
	t := a.Type()
	at := MemB(RBP, s.allocFor(t))
	if load, ok := a.(*lower.Load); ok {
		s.address(load.X)
		s.buf.MovRR(W64, RCX, RAX)
		s.buf.Lea(RAX, at)
		s.copy(lower.Sizeof(t))
	} else {
		s.buf.Lea(RAX, at)
		s.zero(lower.Sizeof(t))
	}
	s.buf.Lea(RAX, at)
}

// address works out the address of a place into rax.
func (s *shapes) address(p lower.Place) {
	b := s.buf
	switch p := p.(type) {
	case *lower.LocalRef:
		b.Lea(RAX, MemB(RBP, s.places[p.Local]))
	case *lower.GlobalRef:
		b.Lea(RAX, MemSym(s.syms.Symbol(p.Global), 0))
	case *lower.Deref:
		s.value(p.Ptr)
	case *lower.FieldOf:
		s.address(p.X)
		b.MovRI(RCX, lower.Offsetof(p.X.Type().(*lower.Struct), p.Index))
		b.AluRR(ADD, W64, RAX, RCX)
	case *lower.IndexOf:
		s.value(p.Index)
		b.Push(RAX)
		s.address(p.X)
		b.Pop(RCX)
		s.step(lower.Sizeof(p.Type()))
	default:
		s.lack("a place")
	}
}

// step moves the address in rax by the number of elements in rcx, each of the
// size given.
func (s *shapes) step(size int64) {
	s.buf.MovRI(RDX, size)
	s.buf.ImulRR(W64, RCX, RDX)
	s.buf.AluRR(ADD, W64, RAX, RCX)
}

// value works out a value that is no struct and no array into rax.
func (s *shapes) value(e lower.Expr) {
	b := s.buf
	switch e := e.(type) {
	case *lower.Const:
		if classOf(e.Typ) == classFloat {
			b.MovRI(RAX, floatBits(e))
		} else {
			b.MovRI(RAX, constant(e))
		}
	case *lower.Zero:
		b.MovRI(RAX, 0)
	case *lower.FuncAddr:
		b.Lea(RAX, MemSym(s.syms.Symbol(e.Fn), 0))
	case *lower.DataAddr:
		b.Lea(RAX, MemSym(s.syms.Symbol(e.Data), 0))
	case *lower.Load:
		s.address(e.X)
		s.load(e.Type())
	case *lower.AddrOf:
		s.address(e.X)
	case *lower.Unary:
		s.value(e.X)
		s.unary(e)
	case *lower.Binary:
		s.value(e.Y)
		b.Push(RAX)
		s.value(e.X)
		b.Pop(RCX)
		s.binary(e)
	case *lower.Convert:
		s.value(e.X)
		s.convert(e)
	case *lower.CPUFeatures:
		s.flow.Own(b.Len(), FeaturesFunc)
		b.CallSym(s.syms.Symbol(FeaturesFunc)) // its code says what it changes
		b.stack.call(featuresPushes)
	default:
		s.lack("a value")
	}
}

// load reads the value of the type t that rax points to into rax.
func (s *shapes) load(t lower.Type) {
	w := width(t)
	switch at := MemB(RAX, 0); {
	case w == W64:
		s.buf.MovRM(W64, RAX, at)
	case signed(t):
		s.buf.MovSXM(w, RAX, at)
	default:
		s.buf.MovZXM(w, RAX, at)
	}
}

// extend makes rax the value of the type t that its low bits are.
func (s *shapes) extend(t lower.Type) {
	w := width(t)
	switch {
	case w == W64:
	case signed(t):
		s.buf.MovSX(w, RAX, RAX)
	default:
		s.buf.MovZX(w, RAX, RAX)
	}
}

// unary works on the value in rax.
func (s *shapes) unary(e *lower.Unary) {
	b := s.buf
	t := e.X.Type()
	isFloat := classOf(t) == classFloat
	switch {
	case e.Op == lower.Neg && isFloat:
		// The sign alone is turned: the negation of 0 is -0.
		sign := int64(math.MinInt64)
		if width(t) == W32 {
			sign = 1 << 31
		}
		b.MovRI(RCX, sign)
		b.AluRR(XOR, W64, RAX, RCX)
	case e.Op == lower.Sqrt && isFloat:
		b.MovdXR(W64, 0, RAX)
		b.SSE(SSESqrt, width(t), 0, 0)
		b.MovdRX(width(t), RAX, 0)
	case e.Op == lower.Neg:
		b.Neg(W64, RAX)
		s.extend(t)
	case e.Op == lower.Compl:
		b.Not(W64, RAX)
		s.extend(t)
	case e.Op == lower.Not:
		b.AluRI(XOR, W64, RAX, 1)
	case e.Op == lower.BitLen:
		b.MovRI(RCX, -1)
		b.Bsr(W64, RAX, RAX)
		b.Cmov(CondE, W64, RAX, RCX) // there is no highest bit in 0
		b.AluRI(ADD, W64, RAX, 1)
	case e.Op == lower.TrailingZeros:
		b.MovRI(RCX, 64)
		b.Bsf(W64, RAX, RAX)
		b.Cmov(CondE, W64, RAX, RCX)
	default:
		s.lack("the operation " + e.Op.String())
	}
}

var (
	plainOps = map[lower.Op]ALU{lower.Add: ADD, lower.Sub: SUB, lower.And: AND, lower.Or: OR, lower.Xor: XOR}
	floatOps = map[lower.Op]SSEOp{lower.Add: SSEAdd, lower.Sub: SSESub, lower.Mul: SSEMul, lower.Div: SSEDiv}

	signedConds   = map[lower.Op]Cond{lower.Eq: CondE, lower.Ne: CondNE, lower.Lt: CondL, lower.Le: CondLE, lower.Gt: CondG, lower.Ge: CondGE}
	unsignedConds = map[lower.Op]Cond{lower.Eq: CondE, lower.Ne: CondNE, lower.Lt: CondB, lower.Le: CondBE, lower.Gt: CondA, lower.Ge: CondAE}
)

// binary works on the values in rax and rcx.
func (s *shapes) binary(e *lower.Binary) {
	b := s.buf
	t := e.X.Type()
	if classOf(t) == classFloat {
		s.floats(e)
		return
	}
	if e.Op.IsComparison() {
		conds := unsignedConds
		if signed(t) {
			conds = signedConds
		}
		b.AluRR(CMP, W64, RAX, RCX)
		b.SetCC(conds[e.Op], RAX)
		b.MovZX(W8, RAX, RAX)
		return
	}
	switch e.Op {
	case lower.Add, lower.Sub, lower.And, lower.Or, lower.Xor:
		b.AluRR(plainOps[e.Op], W64, RAX, RCX)
	case lower.AndNot:
		b.Not(W64, RCX)
		b.AluRR(AND, W64, RAX, RCX)
	case lower.Mul:
		b.ImulRR(W64, RAX, RCX)
	case lower.MulHigh:
		b.Mul(W64, RCX)
		b.MovRR(W64, RAX, RDX)
	case lower.Div, lower.Rem:
		s.divide(e.Op == lower.Rem, signed(t))
	case lower.Shl, lower.Shr:
		s.shift(e.Op == lower.Shr, e.Wide, signed(t))
	case lower.PtrAdd:
		size := int64(1)
		if p := t.(*lower.Ptr); p.Elem != nil {
			size = lower.Sizeof(p.Elem)
		}
		s.step(size)
	default:
		s.lack("the operation " + e.Op.String())
	}
	s.extend(t)
}

// divide works out a quotient or a remainder. The divisor is not zero: the
// statements before the division checked it. The processor refuses the smallest
// value by -1, so -1 takes a way of its own: the quotient is the negation, which
// wraps around, and the remainder is 0.
func (s *shapes) divide(rem, sign bool) {
	b := s.buf
	if !sign {
		b.AluRR(XOR, W64, RDX, RDX)
		b.Div(W64, RCX)
		if rem {
			b.MovRR(W64, RAX, RDX)
		}
		return
	}
	special, done := b.NewLabel(), b.NewLabel()
	b.AluRI(CMP, W64, RCX, -1)
	b.Jcc(CondE, special)
	b.Cqo()
	b.Idiv(W64, RCX)
	if rem {
		b.MovRR(W64, RAX, RDX)
	}
	b.Jmp(done)
	b.Bind(special)
	if rem {
		b.MovRI(RAX, 0)
	} else {
		b.Neg(W64, RAX)
	}
	b.Bind(done)
}

// shift works out a shift. The processor looks at the low six bits of the count
// alone, so a count that may be 64 or more needs care: it gives 0, or -1 for a
// negative number shifted right.
func (s *shapes) shift(right, wide, sign bool) {
	b := s.buf
	if right && sign {
		if wide {
			b.MovRI(RDX, 63)
			b.AluRR(CMP, W64, RCX, RDX)
			b.Cmov(CondA, W64, RCX, RDX)
		}
		b.ShiftCL(SAR, W64, RAX)
		return
	}
	op := SHL
	if right {
		op = SHR
	}
	b.ShiftCL(op, W64, RAX)
	if wide {
		// rdx is all ones for a count below 64, and zero otherwise.
		b.AluRI(CMP, W64, RCX, 64)
		b.AluRR(SBB, W64, RDX, RDX)
		b.AluRR(AND, W64, RAX, RDX)
	}
}

// floats works on two floats, whose bits are in rax and rcx.
func (s *shapes) floats(e *lower.Binary) {
	b := s.buf
	w := width(e.X.Type())
	b.MovdXR(W64, 0, RAX)
	b.MovdXR(W64, 1, RCX)
	if op, ok := floatOps[e.Op]; ok {
		b.SSE(op, w, 0, 1)
		b.MovdRX(w, RAX, 0)
		return
	}
	// The flags are those of numbers without a sign, and for a NaN "below",
	// "equal" and "parity" at once. "Above" is false then, so every order is
	// asked as "above", with the sides changed where they must be.
	switch e.Op {
	case lower.Lt, lower.Le:
		b.Ucomi(w, 1, 0)
	case lower.Eq, lower.Ne, lower.Gt, lower.Ge:
		b.Ucomi(w, 0, 1)
	default:
		s.lack("the operation " + e.Op.String())
	}
	switch e.Op {
	case lower.Eq:
		b.SetCC(CondE, RAX)
		b.SetCC(CondNP, RCX)
		b.AluRR(AND, W64, RAX, RCX)
	case lower.Ne:
		b.SetCC(CondNE, RAX)
		b.SetCC(CondP, RCX)
		b.AluRR(OR, W64, RAX, RCX)
	case lower.Lt, lower.Gt:
		b.SetCC(CondA, RAX)
	default:
		b.SetCC(CondAE, RAX)
	}
	b.MovZX(W8, RAX, RAX)
}

// convert works on the value in rax.
func (s *shapes) convert(e *lower.Convert) {
	b := s.buf
	from, to := e.X.Type(), e.To
	fromFloat, toFloat := classOf(from) == classFloat, classOf(to) == classFloat
	switch {
	case !fromFloat && !toFloat:
		s.extend(to)
	case fromFloat && toFloat:
		if width(from) != width(to) {
			b.MovdXR(W64, 0, RAX)
			b.CvtFloat(width(to), 0, 0)
			b.MovdRX(width(to), RAX, 0)
		}
	case toFloat:
		s.toFloat(width(to), width(from) < W64 || signed(from))
	default:
		t, ok := to.(*lower.Int)
		if !ok {
			s.lack("the conversion of a float")
			return
		}
		s.toInt(width(from), t, e.Saturating)
	}
}

// toFloat converts the integer in rax to a float of the width w. small says that
// the number is one of 64 bits with a sign, which one of a smaller type is.
func (s *shapes) toFloat(w Width, small bool) {
	b := s.buf
	if small {
		b.CvtIntFloat(w, 0, W64, RAX)
		b.MovdRX(w, RAX, 0)
		return
	}
	// The instruction takes a number with a sign. One that has the highest bit
	// set is halved, and doubled afterwards; the bit that the halving drops is
	// kept in the lowest one, where it decides the rounding.
	large, done := b.NewLabel(), b.NewLabel()
	b.TestRR(W64, RAX, RAX)
	b.Jcc(CondS, large)
	b.CvtIntFloat(w, 0, W64, RAX)
	b.Jmp(done)
	b.Bind(large)
	b.MovRR(W64, RCX, RAX)
	b.ShiftI(SHR, W64, RCX, 1)
	b.AluRI(AND, W64, RAX, 1)
	b.AluRR(OR, W64, RCX, RAX)
	b.CvtIntFloat(w, 0, W64, RCX)
	b.SSE(SSEAdd, w, 0, 0)
	b.Bind(done)
	b.MovdRX(w, RAX, 0)
}

// toInt converts the float whose bits are in rax, of the width w, to an integer
// of the type t: the fraction is cut. When the value may not fit, the result is
// the nearest value of the type, and 0 for a NaN (SPEC §7.1).
func (s *shapes) toInt(w Width, t *lower.Int, saturating bool) {
	b := s.buf
	limit := func(v float64) { // xmm1 = v
		b.MovRI(RCX, int64(math.Float64bits(v)))
		b.MovdXR(W64, 1, RCX)
	}
	b.MovdXR(W64, 0, RAX)
	if w == W32 {
		b.CvtFloat(W64, 0, 0) // exact
	}
	done := b.NewLabel()
	if saturating {
		// The limits as float64: the largest int64 and uint64 are rounded up to
		// the power of two there, which does not fit, so "or equal" is right for
		// every type.
		low, high := int64(0), int64(-1) // as rax holds them
		lowFloat, highFloat := 0.0, math.Ldexp(1, t.Bits)
		if t.Signed {
			low, high = -1<<(t.Bits-1), 1<<(t.Bits-1)-1
			lowFloat, highFloat = -math.Ldexp(1, t.Bits-1), math.Ldexp(1, t.Bits-1)
		} else if t.Bits < 64 {
			high = 1<<t.Bits - 1
		}
		if t.Bits < 64 {
			highFloat--
		}
		b.MovRI(RAX, 0)
		b.Ucomi(W64, 0, 0)
		b.Jcc(CondP, done)
		limit(lowFloat)
		b.MovRI(RAX, low)
		b.Ucomi(W64, 1, 0)
		b.Jcc(CondAE, done)
		limit(highFloat)
		b.MovRI(RAX, high)
		b.Ucomi(W64, 0, 1)
		b.Jcc(CondAE, done)
	}
	if !t.Signed && t.Bits == 64 {
		// From 2^63 on that much less is converted, and the highest bit set
		// afterwards.
		large := b.NewLabel()
		limit(math.Ldexp(1, 63))
		b.Ucomi(W64, 0, 1)
		b.Jcc(CondAE, large)
		b.CvtFloatInt(W64, W64, RAX, 0)
		b.Jmp(done)
		b.Bind(large)
		b.SSE(SSESub, W64, 0, 1)
		b.CvtFloatInt(W64, W64, RAX, 0)
		b.MovRI(RCX, math.MinInt64)
		b.AluRR(XOR, W64, RAX, RCX)
	} else {
		b.CvtFloatInt(W64, W64, RAX, 0)
	}
	b.Bind(done)
}

// atomic writes an operation that every thread sees at one moment, and all
// threads see in one order (lower.Atomic). The values wait in the frame, and the
// address is in r8.
func (s *shapes) atomic(st *lower.Atomic) {
	b := s.buf
	t := st.Addr.Type().(*lower.Ptr).Elem
	w := width(t)
	var kept []Mem
	for _, a := range st.Args {
		s.value(a)
		kept = append(kept, s.keep())
	}
	s.value(st.Addr)
	if len(kept) > 0 {
		b.MovRR(W64, R8, RAX)
		b.MovRM(W64, RCX, kept[0])
	}
	at := MemB(R8, 0)
	switch st.Op {
	case lower.AtomicLoad, lower.RegisterLoad: // which are the same instruction here
		s.load(t)
	case lower.AtomicStore:
		b.Xchg(w, at, RCX) // it waits until every thread sees the value
	case lower.RegisterStore:
		b.MovMR(w, at, RCX)
	case lower.AtomicSwap:
		b.Xchg(w, at, RCX)
		b.MovRR(W64, RAX, RCX)
	case lower.AtomicAdd:
		b.MovRR(W64, RAX, RCX)
		b.LockXadd(w, at, RAX)
		b.AluRR(ADD, W64, RAX, RCX)
	case lower.AtomicAnd, lower.AtomicOr:
		op := AND
		if st.Op == lower.AtomicOr {
			op = OR
		}
		again := b.NewLabel()
		b.MovRM(w, RAX, at)
		b.Bind(again)
		b.MovRR(W64, RDX, RAX)
		b.AluRR(op, W64, RDX, RCX)
		b.LockCmpxchg(w, at, RDX) // a thread came between: rax has the value that is there
		b.Jcc(CondNE, again)
	case lower.AtomicCompareAndSwap:
		b.MovRM(W64, RDX, kept[1])
		b.MovRR(W64, RAX, RCX)
		b.LockCmpxchg(w, at, RDX)
		b.SetCC(CondE, RAX)
	}
	if st.Dst != nil {
		s.store(st.Dst)
	}
}
