package x86

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"maps"
	"math"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/check/elf"
	"github.com/rm4n0s/varemara/check/testbuild"
)

// A record is what a small program loads before an instruction and stores behind
// it: the registers, the flags, and some memory that addresses lead to.
type record struct {
	Regs   [16]uint64
	Float  [16]uint64
	Flags  uint64
	Jumped uint64 // whether a jump was taken; a call has left the address behind it
	Memory [bufferSize]byte
}

const (
	bufferSize = 512
	middle     = 256 // where the registers that are addresses point to
)

// machineFlags are the places of the flags in the register of the flags.
func machineFlags() [numFlags]int { return [numFlags]int{CF: 0, PF: 2, ZF: 6, SF: 7, OF: 11} }

// harness is a program that reads records from the standard input. For each it
// loads the registers and the flags, does the instruction, stores everything
// and writes the record. It has a part for each instruction.
func harness(cases []modelCase, records int) string {
	var b strings.Builder
	b.WriteString("\t.intel_syntax noprefix\n\t.text\n\t.globl _start\n_start:\n")
	for n, c := range cases {
		fmt.Fprintf(&b, "\tmov dword ptr [count], %d\n", records)
		fmt.Fprintf(&b, "again%d:\n\tcall read\n", n)
		b.WriteString("\tpush qword ptr [record + 256]\n\tpopfq\n")
		for x := range 16 {
			fmt.Fprintf(&b, "\tmovsd xmm%d, qword ptr [record + %d]\n", x, 128+8*x)
		}
		// mov changes no flag. The register of the stack comes last.
		for _, r := range []Reg{RAX, RCX, RDX, RBX, RBP, RSI, RDI, R8, R9, R10, R11, R12, R13, R14, R15, RSP} {
			fmt.Fprintf(&b, "\tmov %s, qword ptr [record + %d]\n", r.Name(8), 8*r)
		}
		fmt.Fprintf(&b, "case%d:\n", n)
		text := regexp.MustCompile(`\b(byte|word|dword|qword) \[`).ReplaceAllString(c.text, "$1 ptr [")
		switch {
		case c.jump:
			fmt.Fprintf(&b, "\t%s jumped%d\nafter%d:\n\tmov qword ptr [record + 264], 0\n\tjmp stored%d\n", text, n, n, n)
			fmt.Fprintf(&b, "jumped%d:\n\tmov qword ptr [record + 264], 1\nstored%d:\n", n, n)
		default:
			fmt.Fprintf(&b, "\t%s\nafter%d:\n", text, n)
		}
		for _, r := range []Reg{RSP, RAX, RCX, RDX, RBX, RBP, RSI, RDI, R8, R9, R10, R11, R12, R13, R14, R15} {
			fmt.Fprintf(&b, "\tmov qword ptr [record + %d], %s\n", 8*r, r.Name(8))
		}
		for x := range 16 {
			fmt.Fprintf(&b, "\tmovsd qword ptr [record + %d], xmm%d\n", 128+8*x, x)
		}
		// lea and mov change no flag either.
		b.WriteString("\tlea rsp, [stack]\n\tpushfq\n\tpop qword ptr [record + 256]\n\tcall write\n")
		fmt.Fprintf(&b, "\tdec dword ptr [count]\n\tjnz again%d\n", n)
	}
	fmt.Fprintf(&b, `	mov eax, 60
	xor edi, edi
	syscall
read:
	xor ebx, ebx
more:
	xor eax, eax
	xor edi, edi
	lea rsi, [record + rbx]
	mov edx, %d
	sub edx, ebx
	syscall
	test rax, rax
	jle fail
	add ebx, eax
	cmp ebx, %d
	jne more
	ret
write:
	mov eax, 1
	mov edi, 1
	lea rsi, [record]
	mov edx, %d
	syscall
	cmp eax, %d
	jne fail
	ret
fail:
	mov eax, 60
	mov edi, 1
	syscall
	.bss
	.balign 64
	.globl record
record:
	.zero %d
count:
	.zero 8
	.zero 4096
stack:
	.zero 64
`, recordSize, recordSize, recordSize, recordSize, recordSize)
	return b.String()
}

const recordSize = 16*8 + 16*8 + 8 + 8 + bufferSize

// A modelCase is an instruction with what its registers may hold.
type modelCase struct {
	text string
	jump bool
	inst Inst
}

// limits are the values where an instruction may change what it does.
func limits() []uint64 {
	list := []uint64{0, 1, 2, 3, 7, 8, 31, 32, 63, 64, 65, 127, 128, 255, 256, 1<<15 - 1, 1 << 15, 1<<16 - 1, 1 << 16,
		1<<31 - 1, 1 << 31, 1<<32 - 1, 1 << 32, 1<<53 - 1, 1 << 53, 1<<53 + 1, 1<<63 - 1, 1 << 63, 1<<63 + 1}
	for _, n := range list[1:10] {
		list = append(list, -n)
	}
	for _, f := range []float64{1, -1, 0.5, 1.5, 0.1, -0.1, 1 << 31, 1 << 32, 1 << 62, 1 << 63, -(1 << 63), 1 << 64, 9223372036854774784,
		math.MaxFloat64, math.SmallestNonzeroFloat64, math.MaxFloat32, math.SmallestNonzeroFloat32, math.Inf(1), math.Inf(-1), math.NaN(),
		math.Copysign(0, -1), 1e-310, 16777217} {
		list = append(list, math.Float64bits(f), uint64(math.Float32bits(float32(f))))
	}
	return append(list, 0x7ff0000000000001, 0xfff8000000000000, 0x7f800001, 0xffc00000)
}

// fill makes the values of a record. The first records go through the limits of
// two registers, all others are random.
func fill(c *modelCase, n int, rnd *rand.Rand, buffer uint64) record {
	var r record
	edges := limits()
	value := func() uint64 {
		if rnd.IntN(2) == 0 {
			return edges[rnd.IntN(len(edges))]
		}
		return rnd.Uint64() >> rnd.IntN(64)
	}
	for i := range r.Regs {
		r.Regs[i], r.Float[i] = value(), value()
	}
	// 7919 is a prime number: every pair comes once, and few records have pairs
	// from everywhere.
	pair := n * 7919 % (len(edges) * len(edges))
	r.Regs[RAX], r.Regs[RCX] = edges[pair%len(edges)], edges[pair/len(edges)]
	r.Float[0], r.Float[1] = r.Regs[RAX], r.Regs[RCX]
	if n >= len(edges)*len(edges) {
		r.Regs[RAX], r.Regs[RCX], r.Float[0], r.Float[1] = value(), value(), value(), value()
	}
	for _, bit := range machineFlags() {
		r.Flags |= uint64(rnd.IntN(2)) << bit
	}
	r.Flags |= 1 << 1 // this one is always set
	for i := range r.Memory {
		r.Memory[i] = byte(rnd.Uint32())
	}
	address := func(reg Reg) { r.Regs[reg] = buffer + middle + uint64(rnd.IntN(8)) }
	for _, a := range c.inst.Args {
		if a.Kind == Memory && c.inst.Op != Lea {
			address(a.Reg)
			r.Regs[a.Reg] -= uint64(a.Imm)
		}
	}
	switch c.inst.Op {
	case Push, Pop, Call:
		address(RSP)
	case Leave:
		address(RBP)
	case RepMovsb, RepStosb:
		address(RDI)
		address(RSI)
		r.Regs[RSI] += uint64(rnd.IntN(40)) - 20 // the two may lie over each other
		r.Regs[RCX] = uint64(n % 100)
	case LockCmpxchg:
		if n%2 == 0 { // the value there is the expected one
			var b [8]byte
			binary.LittleEndian.PutUint64(b[:], r.Regs[RAX])
			a := c.inst.Args[0]
			copy(b[:a.Size], r.Memory[r.Regs[a.Reg]+uint64(a.Imm)-buffer:])
			r.Regs[RAX] = binary.LittleEndian.Uint64(b[:])
		}
	case Div:
		r.Regs[RDX] = 0
		if r.Regs[c.inst.Args[0].Reg] == 0 {
			r.Regs[c.inst.Args[0].Reg] = 1
		}
	case Idiv:
		r.Regs[RDX] = uint64(int64(r.Regs[RAX]) >> 63)
		if by := &r.Regs[c.inst.Args[0].Reg]; *by == 0 || *by == math.MaxUint64 {
			*by = 1
		}
	}
	return r
}

// modelWorld is the memory of one record, for the model.
type modelWorld struct {
	t      *Terms
	loads  int
	stores []func(memory []byte, value func(*Term) uint64)
	base   uint64
	wrong  string
}

func (w *modelWorld) Load(addr *Term, size int) *Term {
	w.loads++
	return w.t.Load(0, addr, size)
}

func put(memory []byte, at, value uint64, size int) {
	var b [8]byte
	binary.LittleEndian.PutUint64(b[:], value)
	copy(memory[at:], b[:size])
}

func (w *modelWorld) Store(addr, value *Term, size int) {
	w.stores = append(w.stores, func(m []byte, v func(*Term) uint64) {
		put(m, v(addr)-w.base, v(value), size)
	})
}

func (w *modelWorld) Atomic(op AtomicOp, addr, value, expected *Term, size int) *Term {
	old := w.t.Load(0, addr, size)
	w.stores = append(w.stores, func(m []byte, v func(*Term) uint64) {
		at, new := v(addr)-w.base, v(value)
		switch op {
		case AtomicAdd:
			new += v(old)
		case AtomicCAS:
			if v(old) != v(expected) {
				return
			}
		}
		put(m, at, new, size)
	})
	return old
}

func (w *modelWorld) Copy(to, from, count *Term) {
	w.stores = append(w.stores, func(m []byte, v func(*Term) uint64) {
		for i := range v(count) {
			m[v(to)-w.base+i] = m[v(from)-w.base+i]
		}
	})
}

func (w *modelWorld) Fill(to, value, count *Term) {
	w.stores = append(w.stores, func(m []byte, v func(*Term) uint64) {
		for i := range v(count) {
			m[v(to)-w.base+i] = byte(v(value))
		}
	})
}

func (w *modelWorld) Divide(TermOp, *Term, *Term) {}

func (w *modelWorld) Wrong(why string) { w.wrong = why }

// modelCases are all instructions of the shapes document, each once, and some
// with other registers.
func modelCases(t *testing.T) []modelCase {
	var cases []modelCase
	seen := map[string]bool{}
	long := regexp.MustCompile(`\b\d{2,}`)
	add := func(text string) {
		// Of those that differ by a number of several digits one is enough.
		short := long.ReplaceAllString(text, "10")
		if seen[short] || strings.HasSuffix(text, ":") || strings.Contains(text, "[rel ") {
			return
		}
		seen[short] = true
		word, _, _ := strings.Cut(text, " ")
		switch {
		case word == "jmp", word[0] == 'j':
			text = word
			if seen[text] {
				return
			}
			seen[text] = true
			cases = append(cases, modelCase{text: word, jump: true})
		case word == "call", word == "ret", word == "ud2":
			// These three have their own tests.
		default:
			cases = append(cases, modelCase{text: text})
		}
	}
	for _, block := range shapes(t) {
		for _, line := range block {
			add(line)
		}
	}
	for _, c := range []Cond{B, AE, E, NE, BE, A, S, P, NP, L, GE, LE, G} {
		add("j" + c.String() + " .1")
		add("set" + c.String() + " dl")
		add("cmov" + c.String() + " rdx, rcx")
	}
	for _, text := range []string{
		"subss xmm0, xmm1", "mulss xmm0, xmm1", "divss xmm0, xmm1", "or rax, 1", "sub rax, 1", "cmp rax, -1", "cmp rcx, 100000",
		"add rax, -128", "add r9, r12", "sub r13, rsi", "sbb rax, rcx", "sbb rax, 1", "xor r8, r8", "test rax, rcx", "test r9, r9",
		"mov r9b, r10b", "mov sil, al", "mov byte [r12], sil", "mov byte [r13], r9b", "mov r14w, ax", "mov ax, word [r13 + 4]",
		"mov qword [rsi + 100], -5", "mov word [rsi], -5", "mov r15d, ecx", "movzx r9d, r10b", "movsx r9, word [r12]", "movsxd r11, r10d",
		"push r12", "pop r12", "push rsp", "pop rsp", "neg r11", "not r11", "mul r9", "imul r9, r10", "div r9", "idiv r9", "bsf r9, r10", "bsr r9, r10",
		"shl r9, cl", "sar rax, 1", "shl rax, 1", "xchg byte [r8], cl", "xchg word [r8], cx", "xchg qword [r9], rdx",
		"lock xadd byte [r8], al", "lock xadd word [r8], ax", "lock xadd dword [r8], eax", "lock xadd qword [r9], rdx",
		"lock cmpxchg byte [r8], dl", "lock cmpxchg word [r8], dx", "movq xmm9, r10", "movq r10, xmm9", "movd r10d, xmm9",
		"movsd xmm9, qword [r12]", "movsd qword [r12 + 8], xmm9", "addsd xmm9, xmm10", "ucomiss xmm0, xmm1", "ucomisd xmm9, xmm10",
		"cvtsi2sd xmm9, r10", "cvtsi2ss xmm9, r10", "cvttsd2si r10, xmm9", "cvtss2sd xmm9, xmm10", "cvtsd2ss xmm9, xmm10", "sqrtsd xmm9, xmm10",
	} {
		add(text)
	}
	return cases
}

// run assembles and links a program, and gives it the input.
func run(t *testing.T, text string, input []byte) (out []byte, file *elf.File, err error) {
	t.Helper()
	if runtime.GOARCH != "amd64" || runtime.GOOS != "linux" {
		t.Skip("the model is tested on linux/amd64 alone: it was not tested against a processor here")
	}
	testbuild.NeedTools(t, "as", "ld")
	dir := t.TempDir()
	in, object, program := filepath.Join(dir, "in.s"), filepath.Join(dir, "in.o"), filepath.Join(dir, "in")
	if err := os.WriteFile(in, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	if msg, err := exec.Command("as", "--64", "-o", object, in).CombinedOutput(); err != nil {
		t.Fatalf("as: %v\n%s", err, msg)
	}
	if msg, err := exec.Command("ld", "-z", "noexecstack", "-o", program, object).CombinedOutput(); err != nil {
		t.Fatalf("ld: %v\n%s", err, msg)
	}
	file, err = elf.ReadFile(program)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("timeout", "-k", "5", "120", program)
	cmd.Stdin = bytes.NewReader(input)
	out, err = cmd.Output()
	return out, file, err
}

// TestModel runs every instruction of the model on the processor of this
// machine, for the limits of its operands and for random values, and works out
// the terms of the model for the same values: the registers, the flags and the
// memory agree.
func TestModel(t *testing.T) {
	cases := modelCases(t)
	edges := len(limits())
	records := edges*edges + 1000
	if testing.Short() || testbuild.Race {
		records = 400
	}
	buffer := linked(t, cases)
	// The programs of 2 instructions each run side by side, but no more than 6:
	// what one reads and writes is some 100 MB.
	const together = 2
	places := make(chan struct{}, 6)
	seen := map[Op]bool{Call: true, Ret: true, Ud2: true}
	for _, c := range cases {
		seen[c.inst.Op] = true
	}
	for op := range numOps {
		if !seen[op] {
			t.Errorf("no test has the instruction %s", op)
		}
	}
	t.Logf("%d instructions, %d records each", len(cases), records)
	for from := 0; from < len(cases); from += together {
		part := cases[from:min(from+together, len(cases))]
		t.Run(fmt.Sprintf("%d", from), func(t *testing.T) {
			t.Parallel()
			places <- struct{}{}
			defer func() { <-places }()
			testModel(t, slices.Clone(part), records, buffer)
		})
	}
}

// linked links the program of the instructions, decodes each of them, and returns
// where the record of the program lies.
func linked(t *testing.T, cases []modelCase) uint64 {
	t.Helper()
	_, file, _ := run(t, harness(cases, 0), nil)
	buffer := file.Symbol("record").Value + 272
	for n := range cases {
		s, after := file.Symbol(fmt.Sprintf("case%d", n)), file.Symbol(fmt.Sprintf("after%d", n))
		s.Size = after.Value - s.Value
		code, _ := s.Bytes()
		inst, err := Decode(code, s.Value)
		if err != nil || inst.Len != len(code) {
			t.Fatalf("%s: % x: %v", cases[n].text, code, err)
		}
		cases[n].inst = inst
	}
	return buffer
}

// TestModelOnce is TestModel with few records, and with all instructions in one
// program: most mistakes of the model are seen in a second.
func TestModelOnce(t *testing.T) {
	cases := modelCases(t)
	testModel(t, cases, 40, linked(t, cases))
}

func testModel(t *testing.T, cases []modelCase, records int, guess uint64) {
	_, file, _ := run(t, harness(cases, 0), nil)
	buffer := file.Symbol("record").Value + 272
	rnd := rand.New(rand.NewPCG(30, 3))
	var in bytes.Buffer
	for i := range cases {
		for n := range records {
			r := fill(&cases[i], n, rnd, buffer)
			if err := binary.Write(&in, binary.LittleEndian, &r); err != nil {
				t.Fatal(err)
			}
		}
	}
	input := in.Bytes()
	out, _, err := run(t, harness(cases, records), input)
	if err != nil || len(out) != len(input) {
		t.Fatalf("the program gave %d bytes of %d: %v", len(out), len(input), err)
	}
	for i := range cases {
		wrong := 0
		for n := range records {
			at := (i*records + n) * recordSize
			var before, after record
			if err := binary.Read(bytes.NewReader(input[at:at+recordSize]), binary.LittleEndian, &before); err != nil {
				t.Fatal(err)
			}
			if err := binary.Read(bytes.NewReader(out[at:at+recordSize]), binary.LittleEndian, &after); err != nil {
				t.Fatal(err)
			}
			if why := compare(&cases[i], &before, &after, buffer); why != "" {
				if wrong++; wrong <= 3 {
					t.Errorf("%s: %s\nbefore: rax %#x rcx %#x rdx %#x xmm0 %#x xmm1 %#x flags %#x", cases[i].text, why,
						before.Regs[RAX], before.Regs[RCX], before.Regs[RDX], before.Float[0], before.Float[1], before.Flags)
				}
			}
		}
		if wrong > 0 {
			t.Errorf("%s: %d of %d records differ", cases[i].text, wrong, records)
		}
	}
}

// compare works out the terms of the model for the values from before, and says
// what differs from what the processor left.
func compare(c *modelCase, before, after *record, buffer uint64) string {
	terms := NewTerms()
	s := &State{T: terms}
	values := map[*Term]uint64{}
	start := func(name string, width int, v uint64) *Term {
		x := terms.Start(name, width)
		values[x] = v
		return x
	}
	for i := range s.Regs {
		s.Regs[i] = start(Reg(i).Name(8), 64, before.Regs[i])
		s.Float[i] = start(fmt.Sprintf("xmm%d", i), 64, before.Float[i])
	}
	for f, bit := range machineFlags() {
		s.Flags[f] = start(fmt.Sprintf("flag%d", f), 1, before.Flags>>bit&1)
	}
	switch c.inst.Op {
	case Div:
		s.Regs[RDX] = terms.Num(0)
	case Idiv:
		s.Regs[RDX] = terms.Shift(ShiftSign, s.Regs[RAX], terms.Num(63))
	}
	w := &modelWorld{t: terms, base: buffer}
	value := func(x *Term) uint64 {
		return Value(x, func(leaf *Term, addr uint64) uint64 {
			if leaf.Op == Loaded {
				var b [8]byte
				copy(b[:leaf.Size], before.Memory[addr-buffer:])
				return binary.LittleEndian.Uint64(b[:])
			}
			return values[leaf]
		})
	}
	if c.jump {
		jumped := uint64(1)
		if c.inst.Op == Jcc {
			jumped = value(s.Condition(c.inst.Cond))
		}
		if s.Step(&c.inst, w) || jumped != after.Jumped {
			return fmt.Sprintf("the model jumps %d, the processor %d", jumped, after.Jumped)
		}
	} else if !s.Step(&c.inst, w) {
		return "the model does not know the instruction"
	}
	if w.wrong != "" {
		return w.wrong
	}
	for i := range s.Regs {
		if why := differ(terms, s.Regs[i], after.Regs[i], value); why != "" {
			return Reg(i).Name(8) + ": " + why
		}
		if why := differFloat(terms, s.Float[i], after.Float[i], value); why != "" {
			return fmt.Sprintf("xmm%d: %s", i, why)
		}
	}
	for f, bit := range machineFlags() {
		if why := differ(terms, s.Flags[f], after.Flags>>bit&1, value); why != "" {
			return fmt.Sprintf("flag %d: %s", f, why)
		}
	}
	memory := before.Memory
	for _, store := range w.stores {
		store(memory[:], value)
	}
	if memory != after.Memory {
		return "the memory differs"
	}
	return ""
}

// differ compares a term with a number. Of what is undefined nothing is
// compared.
func differ(terms *Terms, x *Term, got uint64, value func(*Term) uint64) string {
	if x.Op == Choice && x.Y.Op == Undefined {
		if value(x.X) != 0 {
			return ""
		}
		x = x.Z
	}
	want, mask := uint64(0), uint64(math.MaxUint64)
	switch {
	case x.Op == Undefined:
		return ""
	case x.Op == Joined && x.X.Op == Undefined:
		want, mask = value(x.Y), 1<<(8*x.Size)-1
	default:
		want = value(x)
	}
	if want&mask != got&mask {
		return fmt.Sprintf("the model has %#x, the processor %#x: %s", want, got, terms.Text(x))
	}
	return ""
}

// differFloat is differ for a register for floats, where two results that are
// no number are the same whatever their bits are.
func differFloat(terms *Terms, x *Term, got uint64, value func(*Term) uint64) string {
	op, size := x.Op, x.Size
	if x.Op == Joined {
		op = x.Y.Op
	}
	if op >= AddF && op <= FromInt {
		want := value(x)
		if size == 4 && want>>32 == got>>32 && isNaN32(want) && isNaN32(got) || size == 8 && isNaN64(want) && isNaN64(got) {
			return ""
		}
	}
	return differ(terms, x, got, value)
}

func isNaN32(v uint64) bool {
	f := math.Float32frombits(uint32(v))
	return f != f
}

func isNaN64(v uint64) bool {
	f := math.Float64frombits(v)
	return f != f
}

// TestCalls runs call, ret and ud2, which the model leaves to the validator of
// functions: what they do to the stack and where they go on.
func TestCalls(t *testing.T) {
	const program = `
	.intel_syntax noprefix
	.text
	.globl _start
_start:
	mov rbx, rsp
	call f
back:
	lea rcx, [back]
	cmp rax, rcx         # call left the address behind it at the top of the stack
	jne wrong
	lea rcx, [rbx - 8]
	cmp rdx, rcx         # which had grown by 8 bytes
	jne wrong
	cmp rsp, rbx         # and ret took it off
	jne wrong
	lea rax, [f]
	call rax             # a call by address does the same
	lea rcx, [rbx - 8]
	cmp rdx, rcx
	jne wrong
	mov eax, 60
	xor edi, edi
	syscall
f:
	mov rax, [rsp]
	mov rdx, rsp
	ret
wrong:
	mov eax, 60
	mov edi, 1
	syscall
`
	if _, _, err := run(t, program, nil); err != nil {
		t.Errorf("call and ret: %v", err)
	}
	_, _, err := run(t, "\t.globl _start\n_start:\n\tud2\n\tmov $60, %eax\n\txor %edi, %edi\n\tsyscall\n", nil)
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() == 0 {
		t.Errorf("ud2 does not end the program: %v", err)
	}
}

// plain is what an operation gives without any step of the list: the numbers
// themselves.
func plain(op TermOp, size int, ways uint64, a, b uint64) uint64 {
	return work(&Term{Op: op, Size: uint8(size), Num: ways}, a, b)
}

// TestSteps builds random expressions with the steps of the list, and works out
// each one twice: as the term that came out, and operation by operation without
// any step. A step that changes what an expression means gives another number.
// covers native: VR-1988
func TestSteps(t *testing.T) {
	rnd := rand.New(rand.NewPCG(30, 4))
	edges := limits()
	rounds := 400000
	if testing.Short() || testbuild.Race {
		rounds = 20000
	}
	changed := 0
	for round := range rounds {
		terms := NewTerms()
		type both struct {
			x *Term
			v uint64
		}
		var have []both
		values := map[*Term]uint64{}
		for n := range 4 {
			v, width := edges[rnd.IntN(len(edges))], 64
			if n == 3 {
				v, width = v&1, 1
			}
			x := terms.Start(fmt.Sprintf("s%d", n), width)
			values[x] = v
			have = append(have, both{x, v})
		}
		for _, v := range []uint64{0, 1, 63, 64, math.MaxUint64, edges[rnd.IntN(len(edges))]} {
			have = append(have, both{terms.Num(v), v})
		}
		pick := func() both { return have[rnd.IntN(len(have))] }
		truthOf := func() both {
			for range 20 {
				if b := pick(); b.x.Bits <= 1 {
					return b
				}
			}
			return both{terms.Num(1), 1}
		}
		for range 12 {
			a, b := pick(), pick()
			size := []int{1, 2, 4, 8}[rnd.IntN(4)]
			ways := uint64(rnd.IntN(32))
			var x *Term
			var v uint64
			switch rnd.IntN(20) {
			case 0:
				x, v = terms.Add(a.x, b.x), plain(Sum, 0, 0, a.v, b.v)
			case 1:
				x, v = terms.Sub(a.x, b.x), plain(Difference, 0, 0, a.v, b.v)
			case 2:
				x, v = terms.Mul(a.x, b.x), plain(Product, 0, 0, a.v, b.v)
			case 3:
				x, v = terms.MulHigh(a.x, b.x), plain(HighProduct, 0, 0, a.v, b.v)
			case 4:
				x, v = terms.And(a.x, b.x), plain(Conjunction, 0, 0, a.v, b.v)
			case 5:
				x, v = terms.Or(a.x, b.x), plain(Disjunction, 0, 0, a.v, b.v)
			case 6:
				x, v = terms.Xor(a.x, b.x), plain(Exclusive, 0, 0, a.v, b.v)
			case 7:
				x, v = terms.Not(a.x), plain(Complement, 0, 0, a.v, 0)
			case 8:
				x, v = terms.Neg(a.x), plain(Negative, 0, 0, a.v, 0)
			case 9:
				op := ShiftLeft + TermOp(rnd.IntN(3))
				x, v = terms.Shift(op, a.x, b.x), plain(op, 0, 0, a.v, b.v)
			case 10:
				x, v = terms.Zero(size, a.x), plain(Zeros, size, 0, a.v, 0)
			case 11:
				x, v = terms.Sign(size, a.x), plain(Signs, size, 0, a.v, 0)
			case 12:
				size = min(size, 4)
				x, v = terms.Join(size, a.x, b.x), plain(Joined, size, 0, a.v, b.v)
			case 13, 14:
				x, v = terms.Compare(ways, a.x, b.x), plain(Compared, 0, ways, a.v, b.v)
			case 15:
				size, ways = max(size, 4), ways&allFloatWays
				low := uint64(math.MaxUint64)
				if size == 4 {
					low = math.MaxUint32
				}
				x, v = terms.CompareF(size, ways, a.x, b.x), plain(ComparedF, size, ways, a.v&low, b.v&low)
			case 16, 17:
				c := truthOf()
				x, v = terms.Choose(c.x, a.x, b.x), b.v
				if c.v != 0 {
					v = a.v
				}
			case 18:
				c := truthOf()
				x, v = terms.And(a.x, terms.Neg(c.x)), a.v&-c.v
			default:
				x = terms.Xor(terms.Flag(SubSign, a.x, b.x), terms.Flag(SubOver, a.x, b.x))
				v = plain(SubSign, 0, 0, a.v, b.v) ^ plain(SubOver, 0, 0, a.v, b.v)
			}
			if got := Value(x, func(leaf *Term, _ uint64) uint64 { return values[leaf] }); got != v {
				t.Fatalf("round %d: %s is %#x, and without the steps %#x", round, terms.Text(x), got, v)
			}
			if x.Bits < 64 && v>>x.Bits != 0 {
				t.Fatalf("round %d: %s has %d bits and is %#x", round, terms.Text(x), x.Bits, v)
			}
			if x == a.x || x == b.x || x.Op == Number {
				changed++
			}
			have = append(have, both{x, v})
		}
	}
	t.Logf("%d expressions, %d of which a step made to a part or a number", rounds*12, changed)
}

// TestSame lists pairs that have to be one term, and pairs that have not.
func TestSame(t *testing.T) {
	terms := NewTerms()
	x, y := terms.Start("x", 64), terms.Start("y", 64)
	b := terms.Start("b", 1)
	n := func(v uint64) *Term { return terms.Num(v) }
	for _, c := range []struct {
		name string
		a, b *Term
		same bool
	}{
		{"a sum of numbers", terms.Add(terms.Add(x, n(8)), n(16)), terms.Add(x, n(24)), true},
		{"a number moves out", terms.Add(terms.Add(x, n(8)), y), terms.Add(terms.Add(x, y), n(8)), true},
		{"a sum the other way round", terms.Add(x, y), terms.Add(y, x), false},
		{"a difference the other way round", terms.Sub(x, y), terms.Sub(y, x), false},
		{"below, from both sides", terms.Compare(Below, x, y), terms.Compare(AboveLess|AboveGreater, y, x), true},
		{"below and less", terms.Compare(Below, x, y), terms.Compare(Less, x, y), false},
		{"not below, and above or the same", terms.Xor(terms.Compare(Below, x, y), n(1)), terms.Compare(AboveLess|AboveGreater|Same, x, y), true},
		{"less by the flags", terms.Xor(terms.Flag(SubSign, x, y), terms.Flag(SubOver, x, y)), terms.Compare(Less, x, y), true},
		{"not less, of floats", terms.Xor(terms.CompareF(8, FloatLess, x, y), n(1)), terms.CompareF(8, FloatSame|FloatGreater, x, y), false},
		{"a float less than itself, and greater", terms.CompareF(8, FloatLess, x, x), terms.CompareF(8, FloatGreater, x, x), true},
		{"a float less than itself or the same, and greater or the same", terms.CompareF(8, FloatLess|FloatSame, x, x), terms.CompareF(8, FloatGreater|FloatSame, x, x), true},
		{"a float not less than itself, and the same or unordered", terms.Xor(terms.CompareF(8, FloatLess, x, x), n(1)), terms.CompareF(8, FloatSame|FloatUnordered, x, x), true},
		{"a float the same as itself and not unordered", terms.And(terms.CompareF(8, FloatSame|FloatUnordered, x, x), terms.CompareF(8, FloatSame|FloatLess|FloatGreater, x, x)), terms.CompareF(8, FloatSame, x, x), true},
		{"a float the same as itself, and unordered", terms.CompareF(8, FloatSame, x, x), terms.CompareF(8, FloatUnordered, x, x), false},
		{"a float of four bytes less than itself, and one of eight", terms.CompareF(4, FloatLess, x, x), terms.CompareF(8, FloatLess, x, x), false},
		{"an integer below itself, and above", terms.Compare(Below, x, x), terms.Compare(AboveLess|AboveGreater, x, x), true},
		{"the sign of a byte", terms.Sign(1, terms.Zero(2, x)), terms.Sign(1, x), true},
		{"the sign of two bytes", terms.Sign(2, terms.Zero(1, x)), terms.Sign(2, x), false},
		{"the lowest byte of two truth values that were set", terms.Zero(1, terms.And(terms.Join(1, x, b), terms.Join(1, y, b))), b, true},
		{"the lowest bytes of a choice", terms.Zero(4, terms.Choose(b, terms.Join(4, x, y), x)), terms.Choose(b, terms.Zero(4, y), terms.Zero(4, x)), true},
		{"a value beside a truth value", terms.And(terms.Join(2, x, y), b), terms.And(terms.Zero(1, y), b), true},
		{"a value and all ones", terms.And(x, n(math.MaxUint64)), x, true},
		{"a mask", terms.And(x, terms.Neg(b)), terms.Choose(b, x, n(0)), true},
		{"a mask of a number", terms.And(x, terms.Neg(y)), terms.Choose(b, x, n(0)), false},
		{"memory before and behind a change", terms.Load(0, x, 8), terms.Load(1, x, 8), false},
		{"memory of another size", terms.Load(0, x, 4), terms.Load(0, x, 8), false},
		{"two that are undefined", terms.Undefined(), terms.Undefined(), false},
	} {
		if got := c.a == c.b; got != c.same {
			t.Errorf("%s: %s and %s are one term: %v", c.name, terms.Text(c.a), terms.Text(c.b), got)
		}
	}
}

// TestDocument compares the instructions and the letters of the steps that
// VALIDATION.md lists with those of the code.
func TestDocument(t *testing.T) {
	dir := testbuild.Root(t)
	text, err := os.ReadFile(filepath.Join(dir, "docs", "qualification", "VALIDATION.md"))
	if err != nil {
		t.Fatal(err)
	}
	_, block, _ := strings.Cut(string(text), "```instructions\n")
	block, _, _ = strings.Cut(block, "```")
	if got, want := strings.Join(strings.Fields(block), " "), strings.Join(mnemonics(), " "); got != want {
		t.Errorf("the document lists the instructions\n%s\nand the model has\n%s", got, want)
	}
	code, err := os.ReadFile("term.go")
	if err != nil {
		t.Fatal(err)
	}
	letters := func(text, pattern string) string {
		seen := map[string]bool{}
		for _, m := range regexp.MustCompile(pattern).FindAllStringSubmatch(text, -1) {
			seen[m[1]] = true
		}
		return strings.Join(slices.Sorted(maps.Keys(seen)), "")
	}
	if doc, have := letters(string(text), `(?m)^\| ([A-Z]) \|`), letters(string(code), `// ([A-Z])(?::|\n)`); doc != have || doc == "" {
		t.Errorf("the document has the steps %s, and term.go %s", doc, have)
	}
}
