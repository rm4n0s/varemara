package native

import (
	"fmt"
	"slices"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/check/lowered"
	"github.com/rm4n0s/varemara/check/meaning"
	"github.com/rm4n0s/varemara/check/x86"
)

// Verdict is what the validator says of a function.
type Verdict struct {
	Function *lowered.Function
	Shown    bool
	Taken    bool // the code is not in the lowered form: it is taken as written

	// Of a function that is not shown: the block of its code, counted from 1,
	// the address of the instruction, the statement, and what differs.
	Block int
	Addr  uint64
	Pos   lowered.Pos
	Why   string
}

// String is the verdict for people, without the name of the function.
func (v *Verdict) String() string {
	switch {
	case v.Taken:
		return "taken as written"
	case v.Shown:
		return "shown"
	case v.Addr == 0:
		return "not shown: " + v.Why
	}
	return fmt.Sprintf("not shown: block %d, instruction at %#x: %s", v.Block, v.Addr, v.Why)
}

// A checker compares one function with its code.
type checker struct {
	low    *lowered.Program
	img    *Image
	f      *lowered.Function
	fr     *frame
	t      *x86.Terms
	insts  []x86.Inst
	from   uint64  // the address of the function
	starts []int32 // for each byte the number of the instruction that starts there, from 1, or 0
	size   int64   // of the frame, below the frame pointer

	fp     *x86.Term // the frame pointer
	caller *x86.Term // the stack pointer behind the first push: the frame of the caller lies from there on
	entry  x86.State // what the registers hold when the function is called
	above  []chunk   // what the caller left, and what the first instructions keep for the whole function
	result *x86.Term // the address for the result

	work []step
	seen map[step]bool
}

// A step is a node of the lowered function with the instruction where its code
// starts.
type step struct {
	n  *node
	pc int
}

func (c *checker) push(n *node, pc int) {
	s := step{n, pc}
	if !c.seen[s] {
		c.seen[s] = true
		c.work = append(c.work, s)
	}
}

func (c *checker) index(addr uint64) (int, bool) {
	if addr < c.from || addr-c.from >= uint64(len(c.starts)) || c.starts[addr-c.from] == 0 {
		return 0, false
	}
	return int(c.starts[addr-c.from]) - 1, true
}

// Function compares the function with its code in the program.
func Function(low *lowered.Program, img *Image, f *lowered.Function) Verdict {
	v := Verdict{Function: f}
	if !f.HasBody {
		v.Taken = true
		return v
	}
	if bad := f.CheckTypes(); len(bad) > 0 {
		v.Pos, v.Why = bad[0].Pos, "the lowered form does not fit its types: "+bad[0].Text+": "+bad[0].Why
		return v
	}
	c := &checker{low: low, img: img, f: f, t: x86.NewTerms(), seen: map[step]bool{}}
	if v.Addr, v.Why = c.decode(); v.Why != "" {
		v.Block = c.block(v.Addr)
		return v
	}
	r := c.prologue()
	for r.why == "" && len(c.work) > 0 {
		next := c.work[len(c.work)-1]
		c.work = c.work[:len(c.work)-1]
		r = c.node(next)
	}
	if r.why != "" {
		var at *x86.Inst
		if v.Why, at = r.reason(); at != nil {
			v.Addr, v.Block = at.Addr, c.block(at.Addr)
		}
		v.Pos = f.Pos
		if r.n != nil && r.n.s != nil {
			v.Pos = r.n.s.Pos
			v.Why += ": in `" + r.n.s.String() + "`"
		}
		return v
	}
	v.Shown = true
	v.Addr = 0
	return v
}

// decode reads the code of the function: every byte belongs to an instruction
// of the model, and every jump leads to the start of one.
func (c *checker) decode() (uint64, string) {
	name := meaning.Symbol(c.f)
	code, ok := c.img.Bytes(name)
	if !ok || len(code) == 0 {
		return 0, "the program has no code of the name " + name
	}
	c.from, _ = c.img.Address(name)
	insts, err := x86.DecodeAll(code, c.from)
	c.insts = insts
	c.starts = make([]int32, len(code))
	for i := range insts {
		c.starts[insts[i].Addr-c.from] = int32(i + 1)
	}
	if err != nil {
		at := c.from
		if appErr, ok := errors.FromError(err); ok {
			at, _ = appErr.Metadata["address"].(uint64)
		}
		return at, err.Error()
	}
	for i := range insts {
		if op := insts[i].Op; op == x86.Jmp || op == x86.Jcc {
			if _, ok := c.index(uint64(insts[i].Args[0].Imm)); !ok {
				return insts[i].Addr, fmt.Sprintf("jumps to %#x, where no instruction of the function starts", uint64(insts[i].Args[0].Imm))
			}
		}
	}
	return 0, ""
}

// block is the number of the block of code that has the address, from 1: a
// block starts where a jump leads to, and behind a jump.
func (c *checker) block(addr uint64) int {
	starts := map[uint64]bool{}
	for i := range c.insts {
		switch inst := &c.insts[i]; inst.Op {
		case x86.Jmp, x86.Jcc:
			starts[uint64(inst.Args[0].Imm)] = true
			starts[inst.Next()] = true
		case x86.Ret, x86.Ud2:
			starts[inst.Next()] = true
		}
	}
	n := 1
	for at := range starts {
		if at > c.from && at <= addr {
			n++
		}
	}
	return n
}

// meaning is what the lowered form means with the places of the frame and the
// addresses of the program.
func (c *checker) meaning() meaning.Meaning {
	t := c.t
	return meaning.Meaning{
		T: t,
		Local: func(v *lowered.Local) *x86.Term {
			if v.Param {
				return t.Add(c.fp, t.Num(uint64(c.fr.params[v.Index])))
			}
			return t.Add(c.fp, t.Num(uint64(c.fr.vars[v.Index])))
		},
		Name: func(name string) (*x86.Term, bool) {
			at, ok := c.img.Address(name)
			return t.Num(at), ok
		},
	}
}

// prologue compares the start of the function with the start that the shapes
// document has: the frame is made, the words that came are kept, a struct or an
// array that came is copied, and the variables become zero. Every statement
// then starts with the same frame.
func (c *checker) prologue() *run {
	t := c.t
	r := &run{c: c, start: true}
	for i := range c.entry.Regs {
		reg := x86.Reg(i)
		c.entry.Regs[i] = t.Start(reg.Name(8)+" of the caller", 64)
		c.entry.Float[i] = t.Start(fmt.Sprintf("xmm%d of the caller", i), 64)
	}
	for i := range c.entry.Flags {
		c.entry.Flags[i] = t.Start("a flag of the caller", 1)
	}
	c.entry.T = t

	// The frame. Both forms start with push rbp; the second instruction tells
	// them apart.
	wide := len(c.insts) > 1 && c.insts[1].String() == "mov r11, rsp"
	text := []string{"push rbp", "mov rbp, rsp", "mov r11d, *", "sub rsp, r11"}
	if wide {
		text = []string{"push rbp", "mov r11, rsp", "mov rbp, rsp", "and rbp, -32", "mov rsp, rbp", "push r11", "mov r11d, *", "sub rsp, r11", "mov r10, qword [rbp - 8]"}
	}
	if len(c.insts) < len(text) {
		r.fail("the function has no start")
		return r
	}
	c.size = -1
	for i, want := range text {
		r.inst = &c.insts[i]
		got := r.inst.String()
		if want == "mov r11d, *" && r.inst.Op == x86.Mov && r.inst.Args[0].Kind == x86.Register && r.inst.Args[0].Reg == x86.R11 && r.inst.Args[1].Kind == x86.Immediate {
			c.size = r.inst.Args[1].Imm
			continue
		}
		if got != want {
			r.fail("the function starts with `%s` in place of `%s`", got, want)
			return r
		}
	}
	c.fp = t.Start("rbp", 64)
	c.caller = t.Start("the frame of the caller", 64)
	c.fr = newFrame(c.f, wide)
	if wide {
		c.size += 8
	}
	if c.size < 0 || c.size > 1<<31 || c.size%16 != 0 || -c.size > c.fr.end {
		r.fail("a frame of %d bytes is no multiple of 16, or too small for the variables", c.size)
		return r
	}
	if bad := c.fr.problem(c.f); bad != "" {
		r.fail("%s", bad)
		return r
	}

	// What these instructions have done: the frame pointer stands 8 bytes below
	// the stack pointer of the caller, or below that at a multiple of 32, and the
	// stack pointer the size below it.
	p := &path{s: c.entry, pc: len(text)}
	p.s.Regs[x86.RBP] = c.fp
	p.s.Regs[x86.RSP] = t.Add(c.fp, t.Num(uint64(-c.size)))
	p.s.Regs[x86.R11] = t.Undefined()
	for i := range p.s.Flags {
		p.s.Flags[i] = t.Undefined()
	}
	c.above = []chunk{{lo: callersBase, size: 8, value: c.entry.Regs[x86.RBP]},
		{lo: callersBase + 8, size: 8, value: t.Start("the return address", 64)}}
	if wide {
		p.s.Regs[x86.R10] = c.caller
		c.above = append(c.above, chunk{lo: -8, size: 8, value: c.caller})
	}

	// The words that came.
	came := make([]*x86.Term, len(c.fr.words))
	for i := range c.fr.words {
		w := &c.fr.words[i]
		switch {
		case w.stack >= 0:
			came[i] = t.Start(fmt.Sprintf("word %d on the stack", w.stack+1), 64)
			c.above = append(c.above, chunk{lo: callersBase + 16 + 8*int64(w.stack), size: 8, value: came[i]})
		case w.float:
			came[i] = c.entry.Float[w.reg]
		default:
			came[i] = c.entry.Regs[w.reg]
		}
		if w.param < 0 || w.typ.Aggregate() {
			// The address stays for the whole function.
			c.above = append(c.above, chunk{lo: w.offset, size: 8, value: came[i]})
		}
		if w.param < 0 {
			c.result = came[i]
		}
	}
	p.kept = slices.Clone(c.above)
	place := func(off int64) *x86.Term { return t.Add(c.fp, t.Num(uint64(off))) }
	r.p = p
	r.m = c.meaning()
	r.m.Reset(0)
	for i, w := range c.fr.words {
		r.stages = append(r.stages, stage{kind: writeStage, addr: place(w.offset), value: came[i], size: 8})
	}
	for i, w := range c.fr.words {
		if w.param >= 0 && w.typ.Aggregate() {
			size := w.typ.Size()
			from := meaning.Whole{Addr: came[i], Size: size}
			r.allow = append(r.allow, from)
			r.stages = append(r.stages, region(place(c.fr.params[w.param]), from))
		}
	}
	if size := c.fr.copies - c.fr.end; size > 0 {
		r.stages = append(r.stages, region(place(c.fr.end), meaning.Whole{Zero: true, Size: size}))
	}
	r.exec()
	if r.why == "" {
		if r.p == nil {
			r.fail("the ways through the start of the function do not come together")
			return r
		}
		r.settled()
		c.push(graph(c.f), r.p.pc)
	}
	return r
}

// node compares one statement with the code that starts at the instruction. It
// may hold anything in the registers that a statement may change.
func (c *checker) node(at step) *run {
	t := c.t
	r := &run{c: c, n: at.n}
	r.m = c.meaning()
	r.m.Reset(0)
	p := &path{pc: at.pc, kept: slices.Clone(c.above)}
	p.s = c.entry
	for _, reg := range []x86.Reg{x86.RAX, x86.RCX, x86.RDX, x86.RSI, x86.RDI, x86.R8, x86.R9, x86.R10, x86.R11} {
		p.s.Regs[reg] = c.entry.Regs[reg]
	}
	p.s.Regs[x86.RBP] = c.fp
	p.s.Regs[x86.RSP] = t.Add(c.fp, t.Num(uint64(-c.size)))
	r.p = p
	if at.pc < len(c.insts) {
		r.inst = &c.insts[at.pc]
	}
	r.expect()
	if r.m.Missing != "" {
		r.fail("the program has no name %s", r.m.Missing)
	}
	r.exec()
	if r.why != "" || at.n.kind != doNode {
		return r
	}
	if r.p == nil {
		r.fail("the ways through a statement do not come together")
		return r
	}
	r.settled()
	c.push(at.n.next, r.p.pc)
	return r
}

// region is the stage of storing a struct, an array or zeros at an address.
func region(at *x86.Term, content meaning.Whole) stage {
	return stage{kind: regionStage, from: at, content: content}
}

// expect makes the stages of the node.
func (r *run) expect() {
	n, m := r.n, &r.m
	switch n.kind {
	case spinNode:
		r.stages = []stage{{kind: spinStage}}
	case endNode:
		if r.c.f.Result.Kind != lowered.Void {
			r.fail("the lowered form comes to the end of a function that has a result")
		}
		r.stages = []stage{{kind: returnStage}}
	case branchNode:
		r.stages = []stage{{kind: branchStage, value: m.Value(n.s.Value)}}
	case returnNode:
		r.expectReturn(n.s)
	case panicNode:
		r.expectPanic(n.s)
	default:
		switch s := n.s; s.Op {
		case lowered.Assign:
			if s.Place.Type.Aggregate() {
				content := m.All(s.Value)
				r.allow = append(r.allow, content)
				r.stages = []stage{region(m.Address(s.Place), content)}
				return
			}
			r.stages = []stage{r.write(s.Place, m.Value(s.Value))}
		case lowered.Call:
			r.expectCall(s)
		default:
			r.expectAtomic(s)
		}
	}
}

func (r *run) write(place *lowered.Expr, value *x86.Term) stage {
	return stage{kind: writeStage, addr: r.m.Address(place), value: value, size: int(place.Type.Size())}
}

func (r *run) expectReturn(s *lowered.Stmt) {
	end := stage{kind: returnStage}
	switch {
	case s.Value == nil || s.Value.Type.Size() == 0:
	case s.Value.Type.Aggregate():
		content := r.m.All(s.Value)
		r.allow = append(r.allow, content)
		r.stages = append(r.stages, region(r.c.result, content))
	default:
		end.value, end.float = r.m.Value(s.Value), s.Value.Type.Float()
	}
	r.stages = append(r.stages, end)
}

// arguments makes what the words of a call have to be.
func (r *run) arguments(list []word, args []*lowered.Expr, result *lowered.Expr) []argument {
	var out []argument
	for _, w := range list {
		align := w.typ.Align()
		switch {
		case w.param < 0 && result != nil:
			out = append(out, argument{value: r.m.Address(result)})
		case w.param < 0:
			out = append(out, argument{copy: meaning.Whole{Size: w.typ.Size()}, align: align, drop: true})
		case w.typ.Aggregate():
			content := r.m.All(args[w.param])
			r.allow = append(r.allow, content)
			out = append(out, argument{copy: content, align: align})
		default:
			out = append(out, argument{value: r.m.Value(args[w.param])})
		}
	}
	return out
}

func (r *run) expectCall(s *lowered.Stmt) {
	m, t := &r.m, r.c.t
	ft := s.Value.Type
	call := stage{kind: callStage, callee: m.Value(s.Value), words: words(ft), float: ft.Result.Float()}
	call.args = r.arguments(call.words, s.Args, s.Place)
	if s.Place == nil || ft.Result.Aggregate() {
		r.stages = []stage{call}
		return
	}
	call.result = t.Start("the result of the call", 64)
	r.stages = []stage{call, r.write(s.Place, call.result)}
}

func (r *run) expectPanic(s *lowered.Stmt) {
	trap := stage{kind: trapStage}
	ctx, check := meaning.Context(r.c.f), r.c.low.Check
	if ctx == nil || check == nil {
		r.stages = []stage{trap}
		return
	}
	m, t := &r.m, r.c.t
	kind := slices.Index(lowered.PanicKinds(), s.Word) + 1
	call := stage{kind: callStage, callee: m.At(meaning.Symbol(check)), words: words(check.Type)}
	values := []*x86.Term{m.Value(&lowered.Expr{Op: lowered.LocalVar, Type: ctx.Type, Local: ctx}), t.Num(uint64(kind))}
	for i := range 3 {
		v := t.Num(0)
		if i < len(s.Args) {
			v = m.Value(s.Args[i])
		}
		values = append(values, v)
	}
	if len(call.words) != len(values) {
		r.fail("the function that a panic calls takes %d values, and not %d", len(call.words), len(values))
		return
	}
	for _, v := range values {
		call.args = append(call.args, argument{value: v})
	}
	r.stages = []stage{call, trap}
}
