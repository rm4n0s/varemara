package native

import (
	"fmt"
	"slices"

	"github.com/rm4n0s/varemara/check/lowered"
	"github.com/rm4n0s/varemara/check/meaning"
	"github.com/rm4n0s/varemara/check/x86"
)

// nodeKind says what a node of the lowered function does.
type nodeKind uint8

const (
	doNode     nodeKind = iota // an assignment, a call or an atomic operation
	branchNode                 // goes on to next when the condition is true, and to other when not
	returnNode
	panicNode
	endNode  // the end of the function without a return
	spinNode // a loop that does nothing, for ever
	gotoNode // goes on to next: there is none left behind graph
)

// A node is a statement of the lowered form with what comes behind it: loops,
// blocks and breaks are gone, and only the ways are left.
type node struct {
	kind        nodeKind
	s           *lowered.Stmt
	next, other *node
}

// A chunk is what the code keeps for itself in some bytes of the frame, or what
// the caller left above it: a word, or a copy of the memory at an address.
type chunk struct {
	lo, size int64
	value    *x86.Term // of a word: its bytes, with zeros above them
	from     *x86.Term // of a copy: where the bytes were
}

// A choice is a condition that a path took, and which way it went.
type choice struct {
	c     *x86.Term
	taken bool
}

// A path is the state of the registers on one way through the code of a
// statement. Where the ways come together again, two become one. One without
// choices is the only one: each choice made two of one.
type path struct {
	s       x86.State
	pc      int
	choices []choice
	kept    []chunk
}

type stageKind uint8

const (
	writeStage  stageKind = iota // stores a number
	regionStage                  // stores a struct, an array or zeros, upwards
	callStage
	atomicStage
	branchStage
	returnStage
	trapStage
	spinStage
)

// A stage is one thing that a statement does and that can be seen from outside.
type stage struct {
	kind stageKind

	addr, value *x86.Term // of a write, an atomic operation, a branch and a return
	size        int

	// Of a region: where it starts, what it gets, and how many bytes have it.
	from    *x86.Term
	content meaning.Whole
	next    int64

	// Of a call.
	callee *x86.Term
	floats *x86.Term // for a function of C with a "...": how many words are in registers for floats
	words  []word
	args   []argument
	float  bool // the result, also of a return, is in the register for floats

	// The result of a call, or what an atomic operation found in the memory.
	result *x86.Term

	// Of an atomic operation.
	op     string
	second *x86.Term // the new value of cas
	guess  *x86.Term // of `and` and `or`: what the first load found
	at     uint64    // and the instruction that makes the exchange, once it is reached
}

// An argument is what a word of a call has to be.
type argument struct {
	value *x86.Term     // a number, or where the result is wanted
	copy  meaning.Whole // of a struct or an array: what lies at the address
	align int64
	drop  bool // the address of a place of its own for a result that is not wanted
}

// A run compares one node of the lowered function with the code that starts at
// one instruction.
type run struct {
	c      *checker
	m      meaning.Meaning
	n      *node
	stages []stage
	cur    int
	paths  []*path
	p      *path
	inst   *x86.Inst
	allow  []meaning.Whole // structs and arrays that the statement reads
	steps  int
	start  bool // the code before the first statement, which fills the frame
	why    string

	// A jump on another condition than the one of the `if`. It may belong to the
	// code of an operation, and is the reason only when the run fails before the
	// ways come together again.
	other   string
	otherAt *x86.Inst
}

func (r *run) fail(format string, args ...any) {
	if r.why == "" {
		r.why = fmt.Sprintf(format, args...)
	}
}

func (r *run) text(x *x86.Term) string { return r.c.t.Text(x) }

func (r *run) stage() *stage {
	if r.cur < len(r.stages) {
		return &r.stages[r.cur]
	}
	return nil
}

// where says what an address leads to.
type where uint8

const (
	memory  where = iota // a variable, or memory outside the frame
	kept                 // what the code keeps for itself
	callers              // the frame of the caller: the return address and what it left there
	fixed                // an address that the function was called with, or the stack pointer of the caller
	nowhere
)

// place says where an address leads. The frame pointer and a number stand for
// the place itself. Every other address is one that the program worked out, and
// it does not lead to what the code keeps for itself (VALIDATION.md).
func (r *run) place(addr *x86.Term, size int64) (where, int64) {
	fr := r.c.fr
	base, off := r.c.t.Split(addr)
	switch base {
	case r.c.caller:
		if off >= 0 {
			return callers, off
		}
		return nowhere, off
	case r.c.fp:
	default:
		return memory, 0
	}
	switch end := off + size; {
	case off >= 0 && !fr.wide:
		return callers, off
	case off >= fr.end && end <= fr.wordsEnd:
		return memory, off
	case off >= fr.wordsEnd && end <= 0:
		for i := range fr.words {
			w := &fr.words[i]
			if off >= w.offset && end <= w.offset+8 {
				if w.param >= 0 && !w.typ.Aggregate() {
					return memory, off
				}
				return fixed, off
			}
		}
		if fr.wide && off == -8 {
			return fixed, off
		}
	case end <= fr.end:
		base, sp := r.c.t.Split(r.p.s.Regs[x86.RSP])
		if base == r.c.fp && off >= sp {
			return kept, off
		}
	}
	return nowhere, off
}

func (p *path) put(c chunk) {
	p.kept = slices.DeleteFunc(p.kept, func(k chunk) bool { return k.lo < c.lo+c.size && c.lo < k.lo+k.size })
	p.kept = append(p.kept, c)
}

func (p *path) get(lo, size int64) *x86.Term {
	for i := len(p.kept) - 1; i >= 0; i-- {
		if k := &p.kept[i]; k.lo == lo && k.size == size {
			return k.value
		}
	}
	return nil
}

// within says whether so many bytes at the address belong to a struct or an
// array.
func (r *run) within(w meaning.Whole, addr *x86.Term, size int64) bool {
	if w.Addr == nil { // zeros, or a place for a result that nobody wants
		return false
	}
	base, off := r.c.t.Split(addr)
	of, from := r.c.t.Split(w.Addr)
	return base == of && off >= from && off+size <= from+w.Size
}

// part is what a struct or an array has at some of its bytes.
func (r *run) part(w meaning.Whole, at int64, size int) *x86.Term {
	if w.Zero {
		return r.c.t.Num(0)
	}
	return r.c.t.Load(r.m.Changes, r.c.t.Add(w.Addr, r.m.Num(at)), size)
}

// Load is part of x86.World.
func (r *run) Load(addr *x86.Term, size int) *x86.Term {
	t := r.c.t
	at, off := r.place(addr, int64(size))
	switch at {
	case nowhere:
		r.fail("reads a place of the frame that holds nothing: %s", r.text(addr))
		return t.Undefined()
	case kept, callers, fixed:
		if at == callers {
			off += callersBase
		}
		if v := r.p.get(off, int64(size)); v != nil {
			return v
		}
		r.fail("reads %d bytes that the code did not keep: %s", size, r.text(addr))
		return t.Undefined()
	}
	x := t.Load(r.m.Changes, addr, size)
	s := r.stage()
	if s != nil && s.kind == regionStage && s.next > 0 {
		// The first bytes are written: only what is copied may still be read,
		// which is the same place or none that lies over it.
		if !r.within(s.content, addr, int64(size)) {
			r.fail("reads memory in the middle of a copy: %s", r.text(addr))
		}
		return x
	}
	if _, read := r.m.Reads[x]; !read && s != nil && s.kind == atomicStage && addr == s.addr && size == s.size {
		return r.atomicLoad(s)
	}
	if _, read := r.m.Reads[x]; read {
		r.m.Reads[x] = true
	} else if !slices.ContainsFunc(r.allow, func(w meaning.Whole) bool { return r.within(w, addr, int64(size)) }) {
		r.fail("reads memory that the lowered form does not read: %s", r.text(x))
	}
	return x
}

// Store is part of x86.World.
func (r *run) Store(addr, value *x86.Term, size int) {
	t := r.c.t
	value = t.Zero(size, value)
	at, off := r.place(addr, int64(size))
	switch {
	case at == kept:
		r.p.put(chunk{lo: off, size: int64(size), value: value})
		return
	case r.start && at == fixed && size == 8:
		r.p.put(chunk{lo: off, size: 8, value: value})
	case at != memory:
		r.fail("writes to a place of the frame that is not its own: %s", r.text(addr))
		return
	}
	s := r.stage()
	switch {
	case s == nil || len(r.p.choices) > 0:
		r.fail("writes on a condition that the lowered form does not have: %s", r.text(addr))
	case s.kind == writeStage:
		switch {
		case addr != s.addr:
			r.fail("writes to %s, and the lowered form to %s", r.text(addr), r.text(s.addr))
		case size != s.size:
			r.fail("writes %d bytes, and the lowered form %d", size, s.size)
		case value != t.Zero(size, s.value):
			r.fail("writes %s, and the lowered form %s", r.text(value), r.text(t.Zero(size, s.value)))
		default:
			r.done()
		}
	case s.kind == regionStage:
		if !r.inOrder(s, addr, int64(size)) {
			return
		}
		if want := r.part(s.content, s.next, size); value != want {
			r.fail("writes %s, and the lowered form %s", r.text(value), r.text(want))
			return
		}
		r.wrote(s, int64(size))
	default:
		r.fail("writes to memory where the lowered form does not: %s", r.text(addr))
	}
}

// inOrder says whether the next bytes of the region are the ones at the
// address.
func (r *run) inOrder(s *stage, addr *x86.Term, size int64) bool {
	if want := r.c.t.Add(s.from, r.m.Num(s.next)); addr != want {
		r.fail("writes to %s, and the lowered form to %s", r.text(addr), r.text(want))
		return false
	}
	if s.next+size > s.content.Size {
		r.fail("writes %d bytes too many", s.next+size-s.content.Size)
		return false
	}
	return true
}

func (r *run) wrote(s *stage, size int64) {
	if s.next += size; s.next == s.content.Size {
		r.done()
	}
}

// Copy is part of x86.World.
func (r *run) Copy(to, from, count *x86.Term) {
	n, ok := r.c.t.Split(count)
	if n != nil || ok <= 0 {
		r.fail("copies a number of bytes that is not known: %s", r.text(count))
		return
	}
	r.block(to, ok, meaning.Whole{Addr: from, Size: ok})
}

// Fill is part of x86.World.
func (r *run) Fill(to, value, count *x86.Term) {
	n, size := r.c.t.Split(count)
	if n != nil || size <= 0 || r.c.t.Zero(1, value) != r.c.t.Num(0) {
		r.fail("fills %s bytes with %s", r.text(count), r.text(value))
		return
	}
	r.block(to, size, meaning.Whole{Zero: true, Size: size})
}

// block is a copy, or zeros, in one instruction.
func (r *run) block(to *x86.Term, size int64, content meaning.Whole) {
	if !content.Zero {
		if at, _ := r.place(content.Addr, size); at != memory {
			r.fail("copies from a place that the code keeps for itself: %s", r.text(content.Addr))
			return
		}
		if !slices.ContainsFunc(r.allow, func(w meaning.Whole) bool { return r.within(w, content.Addr, size) }) {
			r.fail("copies memory that the lowered form does not read: %s", r.text(content.Addr))
			return
		}
	}
	at, off := r.place(to, size)
	switch at {
	case kept:
		c := chunk{lo: off, size: size, from: content.Addr}
		if content.Zero {
			c.value = r.c.t.Num(0)
		}
		r.p.put(c)
		return
	case memory:
	default:
		r.fail("writes to a place of the frame that is not its own: %s", r.text(to))
		return
	}
	s := r.stage()
	if s == nil || s.kind != regionStage || len(r.p.choices) > 0 {
		r.fail("writes to memory where the lowered form does not: %s", r.text(to))
		return
	}
	if !r.inOrder(s, to, size) {
		return
	}
	if content.Zero != s.content.Zero {
		r.fail("writes a copy in place of zeros, or zeros in place of a copy")
		return
	}
	if !content.Zero {
		if want := r.c.t.Add(s.content.Addr, r.m.Num(s.next)); content.Addr != want {
			r.fail("copies from %s, and the lowered form from %s", r.text(content.Addr), r.text(want))
			return
		}
	}
	r.wrote(s, size)
}

// Wrong is part of x86.World.
func (r *run) Wrong(why string) { r.fail("%s", why) }

// Divide is part of x86.World: a division is one that the lowered form does, so
// that the processor does not refuse it.
func (r *run) Divide(op x86.TermOp, x, by *x86.Term) {
	if !slices.Contains(r.m.Divisions, meaning.Division{Op: op, X: x, By: by}) {
		r.fail("divides %s by %s, and the lowered form does not", r.text(x), r.text(by))
		return
	}
	if op == x86.SignedQuotient {
		minus := r.c.t.Compare(x86.Same, by, r.m.Num(-1))
		if minus != r.c.t.Num(0) && !slices.Contains(r.p.choices, choice{minus, false}) {
			r.fail("divides by a number that may be -1: %s", r.text(by))
		}
	}
}

// done goes on to the next stage. What the statement reads is read before it
// changes anything: behind the first stage nothing may be read any more.
func (r *run) done() {
	s := r.stage()
	switch s.kind {
	case writeStage, regionStage, callStage, atomicStage, branchStage, returnStage:
		least := "" // the first by its text, so that the message is the same every time
		for x, seen := range r.m.Reads {
			if text := r.text(x); !seen && (least == "" || text < least) {
				least = text
			}
		}
		if least != "" {
			r.fail("does not read what the lowered form reads: %s", least)
		}
		clear(r.m.Reads)
	}
	if !r.start {
		r.allow = nil
	}
	r.cur++
}

// settled looks at what has to be the same between two statements: the stack
// pointer, the frame pointer and the registers of the caller.
func (r *run) settled() {
	c, s := r.c, &r.p.s
	switch {
	case s.Regs[x86.RSP] != c.t.Add(c.fp, r.m.Num(-c.size)):
		r.fail("the stack pointer is %s between two statements", r.text(s.Regs[x86.RSP]))
	case s.Regs[x86.RBP] != c.fp:
		r.fail("the frame pointer is %s between two statements", r.text(s.Regs[x86.RBP]))
	}
	r.saved()
}

// saved says that the registers which a function must keep are those of the
// caller. The frame pointer is looked at elsewhere.
func (r *run) saved() {
	for _, reg := range []x86.Reg{x86.RBX, x86.R12, x86.R13, x86.R14, x86.R15} {
		if r.p.s.Regs[reg] != r.c.entry.Regs[reg] {
			r.fail("%s is not what it was for the caller", reg.Name(8))
		}
	}
}

// exec runs the code until every stage is done. The last one but a loop that does
// nothing is done without a condition, so there is one way through the code then.
func (r *run) exec() {
	limit := 200 + 40*len(r.c.insts)
	for r.why == "" && r.cur < len(r.stages) {
		if r.p == nil && !r.pick() {
			return
		}
		if r.p.pc < 0 || r.p.pc >= len(r.c.insts) {
			r.fail("goes on behind the end of the function")
			return
		}
		r.inst = &r.c.insts[r.p.pc]
		if r.steps++; r.steps > limit {
			if r.stage().kind == spinStage {
				return
			}
			r.fail("goes round without doing what the lowered form does")
			return
		}
		r.step()
		if len(r.paths) > 0 && r.p != nil {
			r.paths = append(r.paths, r.p)
			r.p = nil
		}
	}
}

// reason is what is wrong, with the instruction where it shows.
func (r *run) reason() (string, *x86.Inst) {
	if r.other != "" {
		return r.other, r.otherAt
	}
	return r.why, r.inst
}

// jump goes on at the address, which has to be the start of an instruction of
// the function.
func (r *run) jump(p *path, to uint64) {
	i, ok := r.c.index(to)
	if !ok {
		r.fail("jumps to %#x, where no instruction of the function starts", to)
		return
	}
	p.pc = i
}

func (r *run) step() {
	p := r.p
	switch r.inst.Op {
	case x86.Jmp:
		r.jump(p, uint64(r.inst.Args[0].Imm))
	case x86.Jcc:
		r.branch()
	case x86.Call:
		r.call()
	case x86.Ret:
		r.ret()
	case x86.Ud2:
		if s := r.stage(); s.kind == trapStage && len(p.choices) == 0 {
			r.cur++
			return
		}
		r.fail("stops the program where the lowered form goes on")
	default:
		p.s.Step(r.inst, r)
		p.pc++
		// The stack pointer never leaves the stack, whatever comes behind.
		if base, _ := r.c.t.Split(p.s.Regs[x86.RSP]); base != r.c.fp && base != r.c.caller {
			r.fail("the stack pointer becomes %s", r.text(p.s.Regs[x86.RSP]))
		}
	}
}

// callerSaved takes away what a call may change: all registers but those that a
// function must keep.
func (r *run) callerSaved() {
	s := &r.p.s
	for _, reg := range []x86.Reg{x86.RAX, x86.RCX, x86.RDX, x86.RSI, x86.RDI, x86.R8, x86.R9, x86.R10, x86.R11} {
		s.Regs[reg] = r.c.t.Undefined()
	}
	for i := range s.Float {
		s.Float[i] = r.c.t.Undefined()
	}
	for i := range s.Flags {
		s.Flags[i] = r.c.t.Undefined()
	}
}

// call is a call, or the question what the processor has.
func (r *run) call() {
	p, t := r.p, r.c.t
	s := r.stage()
	var target *x86.Term
	if a := r.inst.Args[0]; a.Kind == x86.Code {
		target = t.Num(uint64(a.Imm))
	} else {
		target = p.s.Regs[a.Reg]
	}
	if at, ok := r.c.img.Address("vr_cpu_features"); ok && target == t.Num(at) && r.m.Features != nil {
		r.callerSaved()
		p.s.Regs[x86.RAX] = r.m.Features
		p.pc++
		return
	}
	if s.kind != callStage || len(p.choices) > 0 {
		r.fail("calls %s, and the lowered form does not", r.c.calledName(target))
		return
	}
	if target != s.callee {
		r.fail("calls %s, and the lowered form %s", r.c.calledName(target), r.c.calledName(s.callee))
		return
	}
	if got := p.s.Regs[x86.RAX]; s.floats != nil && got != s.floats {
		r.fail("rax says how many arguments are in registers of floats, and it is %s and not %s", r.text(got), r.text(s.floats))
		return
	}
	r.settled() // the stack is where it is between two statements, which is a multiple of 16
	var spans []chunk
	stack := int64(0)
	for i := range s.words {
		if s.words[i].stack >= 0 {
			stack += 8
		}
	}
	for i := range s.words {
		r.argument(&s.words[i], &s.args[i], stack, &spans)
	}
	// What the function may write to is gone: its own words on the stack, and
	// the place for a result that nobody wants.
	low := -r.c.size
	for i, a := range s.args {
		if a.drop {
			p.put(chunk{lo: spans[i].lo, size: spans[i].size})
		}
	}
	p.put(chunk{lo: low, size: stack})
	r.callerSaved()
	if s.result != nil && s.float {
		p.s.Float[0] = s.result
	} else if s.result != nil {
		p.s.Regs[x86.RAX] = s.result
	}
	r.done()
	p.pc++
}

// argument looks at one word of a call.
func (r *run) argument(w *word, a *argument, stack int64, spans *[]chunk) {
	p, t := r.p, r.c.t
	var got *x86.Term
	what := fmt.Sprintf("argument %d", w.param+1)
	if w.param < 0 {
		what = "the address for the result"
	}
	switch {
	case w.stack >= 0:
		got = p.get(-r.c.size+8*int64(w.stack), 8)
	case w.float:
		got = p.s.Float[w.reg]
	default:
		got = p.s.Regs[w.reg]
	}
	*spans = append(*spans, chunk{lo: 1})
	if got == nil {
		r.fail("%s of the call is not there", what)
		return
	}
	if a.value != nil {
		if got != a.value {
			r.fail("%s of the call is %s, and in the lowered form %s", what, r.text(got), r.text(a.value))
		}
		return
	}
	// The address of a copy, or of a place for a result that is not wanted.
	at, off := r.place(got, a.copy.Size)
	if at != kept || off < -r.c.size+stack || off%a.align != 0 || a.align > 16 && !r.c.fr.wide {
		r.fail("%s of the call is no address of a place of its own: %s", what, r.text(got))
		return
	}
	mine := chunk{lo: off, size: a.copy.Size}
	for i, o := range *spans {
		if o.lo < 0 && o.lo < mine.lo+mine.size && mine.lo < o.lo+o.size && (a.drop || r.stage().args[i].drop) {
			r.fail("%s of the call lies over another argument", what)
		}
	}
	(*spans)[len(*spans)-1] = mine
	if a.drop {
		return
	}
	for done := int64(0); done < a.copy.Size; {
		i := slices.IndexFunc(p.kept, func(k chunk) bool { return k.lo == off+done })
		if i < 0 {
			r.fail("%s of the call is not copied from byte %d on", what, done)
			return
		}
		k := p.kept[i]
		good := false
		switch {
		case done+k.size > a.copy.Size:
		case k.from != nil:
			good = !a.copy.Zero && k.from == t.Add(a.copy.Addr, r.m.Num(done))
		case k.value != nil: // of more than 8 bytes only zeros
			good = k.value == r.part(a.copy, done, int(k.size))
		}
		if !good {
			r.fail("%s of the call has another value at byte %d", what, done)
			return
		}
		done += k.size
	}
}

// ret is the end of the function.
func (r *run) ret() {
	p, c := r.p, r.c
	s := r.stage()
	if s.kind != returnStage || len(p.choices) > 0 {
		r.fail("returns, and the lowered form does not")
		return
	}
	base, off := c.t.Split(p.s.Regs[x86.RSP])
	if (base != c.fp || c.fr.wide) && base != c.caller || off != 8 {
		r.fail("returns with the stack pointer at %s", r.text(p.s.Regs[x86.RSP]))
		return
	}
	if p.s.Regs[x86.RBP] != c.entry.Regs[x86.RBP] {
		r.fail("returns with another frame pointer than the one of the caller: %s", r.text(p.s.Regs[x86.RBP]))
	}
	r.saved()
	if s.value != nil {
		got := p.s.Regs[x86.RAX]
		if s.float {
			got = p.s.Float[0]
		}
		if got != s.value {
			r.fail("returns %s, and the lowered form %s", r.text(got), r.text(s.value))
			return
		}
	}
	r.done()
}

// calledName is what a call leads to, for people.
func (c *checker) calledName(x *x86.Term) string {
	if x.Op == x86.Number {
		for _, f := range c.low.Functions {
			if at, ok := c.img.Address(meaning.Symbol(f)); ok && at == x.Num {
				return meaning.Symbol(f)
			}
		}
	}
	return c.t.Text(x)
}

// callersBase is added to the places in the frame of the caller, to tell them
// from those of the function in the list of what is kept.
const callersBase = 1 << 40

var _ x86.World = (*run)(nil)
