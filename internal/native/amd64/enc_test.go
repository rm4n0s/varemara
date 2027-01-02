package amd64

import (
	"bytes"
	"debug/elf"
	"encoding/hex"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/hosttest"
)

var update = flag.Bool("update", false, "write testdata/enc.golden again, from the bytes of GNU as")

// ins is one instruction as Encode takes it.
type ins struct {
	name   string
	ops    []Operand
	bits32 bool // an instruction of 32-bit code
}

// in makes an ins.
func in(name string, ops ...Operand) ins { return ins{name: name, ops: ops} }

// String returns the instruction as the assembler of Varemara reads it.
func (i ins) String() string { return textOf(i.name, i.ops, i.bits32) }

// gnu returns the instruction as GNU as reads it in its Intel syntax.
func (i ins) gnu() string {
	var ops []string
	for _, o := range i.ops {
		s := o.String()
		if p, ok := o.(Ptr); ok {
			s = p.Mem.String()
			if i.bits32 {
				s = mem32(p.Mem)
				if p.Mem.Base == NoReg && p.Mem.Index == NoReg && p.Mem.Sym < 0 && i.name != "lea" {
					s = "ds:" + s
				}
			}
			if p.Mem.Sym >= 0 && !i.bits32 {
				s = strings.Replace(s, "rel ", "rip + ", 1)
			}
			switch {
			case i.name == "movabs":
			case p.Size != 0:
				s = p.Size.word() + " ptr " + s
			}
		}
		if _, ok := o.(Sym); ok && (i.name == "movabs" || i.name == "mov") {
			s = "offset " + s
		}
		ops = append(ops, s)
	}
	return i.name + " " + strings.Join(ops, ", ")
}

// encode returns the bytes of the instruction and its fixups.
func (i ins) encode(t *testing.T) ([]byte, []Fixup) {
	t.Helper()
	var b Buf
	b.SetBits32(i.bits32)
	if err := b.Encode(i.name, i.ops...); err != nil {
		t.Fatalf("%s: %v", i, err)
	}
	return b.Code, b.Fixups
}

// assembled is what GNU as made of one instruction.
type assembled struct {
	code   []byte
	fixups []Fixup // with the number of sym<n> as the symbol
}

// gnuAssemble runs GNU as, or clang in its place (hosttest.X86As), on the
// lines, each of which is one or more instructions, and returns what became of each. The mode is the directive for
// the code of the processor's mode, .code64 or .code32. It skips the test when
// there is neither.
func gnuAssemble(t *testing.T, mode string, lines []string) []assembled {
	t.Helper()
	as, _ := hosttest.X86As(t)
	return assembleWith(t, mode, lines, as...)
}

// assembleWith is gnuAssemble with another assembler that reads the same syntax:
// a command with its flags, to which the files are added.
func assembleWith(t *testing.T, mode string, lines []string, command ...string) []assembled {
	t.Helper()
	var src strings.Builder
	src.WriteString(".intel_syntax noprefix\n.text\n" + mode + "\n")
	for i, l := range lines {
		fmt.Fprintf(&src, "line%d:\n%s\n", i, l)
	}
	fmt.Fprintf(&src, "line%d:\n", len(lines))
	dir := t.TempDir()
	in, out := filepath.Join(dir, "a.s"), filepath.Join(dir, "a.o")
	if err := os.WriteFile(in, []byte(src.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	if msg, err := exec.Command(command[0], append(command[1:], "-o", out, in)...).CombinedOutput(); err != nil {
		t.Fatalf("%s: %v\n%.4000s", command[0], err, msg)
	} else if len(msg) > 0 {
		t.Fatalf("%s has something to say:\n%.4000s", command[0], msg)
	}
	f, err := elf.Open(out)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := f.Close(); err != nil {
			t.Error(err)
		}
	}()
	text, err := f.Section(".text").Data()
	if err != nil {
		t.Fatal(err)
	}
	syms, err := f.Symbols()
	if err != nil {
		t.Fatal(err)
	}
	starts := make([]int, len(lines)+1)
	for _, s := range syms {
		var n int
		if _, err := fmt.Sscanf(s.Name, "line%d", &n); err == nil {
			starts[n] = int(s.Value)
		}
	}
	res := make([]assembled, len(lines))
	for i := range lines {
		res[i].code = text[starts[i]:starts[i+1]]
	}
	if rela := f.Section(".rela.text"); rela != nil {
		data, err := rela.Data()
		if err != nil {
			t.Fatal(err)
		}
		for ; len(data) >= 24; data = data[24:] {
			off := int(f.ByteOrder.Uint64(data))
			info := f.ByteOrder.Uint64(data[8:])
			fix := Fixup{Addend: int64(f.ByteOrder.Uint64(data[16:]))}
			if _, err := fmt.Sscanf(syms[info>>32-1].Name, "sym%d", &fix.Sym); err != nil {
				t.Fatalf("relocation of %s", syms[info>>32-1].Name)
			}
			switch typ := elf.R_X86_64(info & 0xffffffff); typ {
			case elf.R_X86_64_PC32:
				fix.Kind = Rel32
			case elf.R_X86_64_PLT32:
				fix.Kind, fix.Branch = Rel32, true
			case elf.R_X86_64_64:
				fix.Kind = Abs64
			case elf.R_X86_64_32, elf.R_X86_64_32S: // llvm-mc and clang write the second in 32-bit code
				fix.Kind = Abs32
			default:
				t.Fatalf("relocation of the type %v", typ)
			}
			i, found := slices.BinarySearch(starts, off)
			if !found {
				i--
			}
			fix.Offset = int32(off - starts[i])
			res[i].fixups = append(res[i].fixups, fix)
		}
	}
	return res
}

// widths are the four widths.
var widths = []Width{W8, W16, W32, W64}

// gps returns the sixteen registers with the width w.
func gps(w Width) []Operand {
	var regs []Operand
	for r := RAX; r <= R15; r++ {
		regs = append(regs, GP{r, w})
	}
	return regs
}

// table returns the instructions of enc.golden: every mnemonic, every shape
// of operands, every register in every place, and the special cases.
func table() []ins {
	var list []ins
	add := func(name string, ops ...Operand) { list = append(list, in(name, ops...)) }
	gp := func(r Reg, w Width) Operand { return GP{r, w} }
	at := func(w Width, m Mem) Operand { return Ptr{w, m} }
	rcxMem := MemB(RCX, 16)

	// mov, with every register in both places and every width.
	for _, w := range widths {
		for r := RAX; r <= R15; r++ {
			add("mov", gp(r, w), gp(R15-r, w))
		}
		add("mov", gp(RDX, w), at(0, rcxMem))
		add("mov", at(0, rcxMem), gp(RDX, w))
		add("mov", gp(RSI, w), at(w, rcxMem))
		add("mov", at(w, rcxMem), gp(RDI, w))
		add("mov", at(w, rcxMem), Imm(5))
		add("mov", at(w, MemSym(3, 4)), Imm(-5))
		add("mov", gp(RAX, w), Imm(5))
		add("mov", gp(RSP, w), Imm(-1))
		add("mov", gp(R9, w), Imm(100))
	}
	add("mov", gp(RAX, W8), Imm(255))
	add("mov", gp(RAX, W16), Imm(65535))
	add("mov", gp(RAX, W32), Imm(1<<32-1))
	add("mov", at(W64, rcxMem), Imm(-1<<31))
	for _, v := range []int64{0, 1<<31 - 1, 1 << 31, 1<<32 - 1, 1 << 32, -1 << 31, -1<<31 - 1, 1<<63 - 1, -1 << 63} {
		add("mov", gp(RBX, W64), Imm(v))
		add("mov", gp(R12, W64), Imm(v))
	}
	add("movabs", gp(RAX, W64), Imm(5))
	add("movabs", gp(R10, W64), Imm(-5))
	add("movabs", gp(RDI, W64), Sym(1))
	add("movabs", gp(R8, W64), Sym(2))
	for s := ES; s <= GS; s++ {
		if s != CS {
			list = append(list, in("mov", s, GP{Reg(s), W16}), in("mov", s, GP{Reg(s) + 8, W32}))
		}
		list = append(list, in("mov", GP{Reg(s) + 8, W16}, s), in("mov", GP{Reg(s), W32}, s))
	}
	for _, c := range []CReg{CR0, CR2, CR3, CR4} {
		add("mov", c, gp(RAX, W64))
		add("mov", gp(R9, W64), c)
	}

	// Every register as a base, with the displacements of each length, and
	// every register as an index with every scale.
	for r := RAX; r <= R15; r++ {
		for _, d := range []int32{0, 8, -128, 128} {
			add("lea", gp(RAX, W64), at(0, MemB(r, d)))
		}
		add("lea", gp(R8, W64), at(0, MemBI(r, RAX, 1, 0)))
		if r != RSP {
			add("lea", gp(RCX, W64), at(0, MemBI(RBX, r, 1<<(r&3), 0)))
			add("lea", gp(RCX, W64), at(0, MemBI(NoReg, r, 8, 4)))
		}
	}
	for _, m := range []Mem{
		MemBI(RBP, R13, 8, 0), MemBI(R13, RBP, 4, 127), MemBI(RSP, R12, 2, -129), MemBI(R12, RAX, 1, 1<<31-1),
		MemB(NoReg, 4096), MemB(NoReg, -8), MemBI(NoReg, RAX, 1, 0), MemSym(7, 0), MemSym(7, -12),
	} {
		add("lea", gp(RDX, W64), at(0, m))
		add("mov", at(W32, m), Imm(70000))
		add("add", at(W16, m), gp(R11, W16))
		add("movsd", X9, at(W64, m))
	}
	add("lea", gp(RAX, W32), at(0, rcxMem))
	add("lea", gp(RAX, W16), at(0, rcxMem))

	// Wide arithmetic, with distinct source and destination registers.
	for _, name := range []string{"bt", "btr", "bts"} {
		add(name, gp(R11, W64), Imm(63))
	}
	for _, name := range []string{"shld", "shrd"} {
		add(name, gp(R13, W64), gp(RCX, W64), Imm(59))
		add(name, gp(R8, W64), gp(R9, W64), gp(RCX, W8))
	}
	for _, source := range []Operand{gp(R10, W64), at(0, MemBI(R15, R8, 8, 16)), at(W64, MemSym(1, 0))} {
		add("mulx", gp(R14, W64), gp(R9, W64), source)
		add("adcx", gp(RBX, W64), source)
		add("adox", gp(R12, W64), source)
	}

	// The operations on integers.
	for _, name := range []string{"add", "or", "adc", "sbb", "and", "sub", "xor", "cmp", "test"} {
		for _, w := range widths {
			add(name, gp(RCX, w), gp(RSI, w))
			add(name, at(w, rcxMem), gp(RSI, w))
			add(name, gp(R14, w), at(0, rcxMem))
			add(name, gp(RAX, w), Imm(5))
			add(name, gp(RDI, w), Imm(-5))
			add(name, at(w, rcxMem), Imm(5))
			if w != W8 {
				add(name, gp(RAX, w), Imm(1000))
				add(name, gp(R9, w), Imm(1000))
				add(name, at(w, rcxMem), Imm(1000))
			}
		}
		add(name, gp(RCX, W8), Imm(255))
		add(name, gp(RCX, W16), Imm(65535))
		add(name, gp(RCX, W32), Imm(1<<32-1))
		add(name, at(W32, MemSym(1, 0)), Imm(5))
		add(name, at(W16, MemSym(1, 0)), Imm(500))
	}
	for _, name := range []string{"neg", "not", "inc", "dec", "mul", "imul", "div", "idiv"} {
		for _, w := range widths {
			add(name, gp(RBP, w))
			add(name, gp(R10, w))
			add(name, at(w, MemB(R13, 0)))
		}
	}
	for _, w := range widths[1:] {
		add("imul", gp(RAX, w), gp(R8, w))
		add("imul", gp(R8, w), at(0, rcxMem))
		add("imul", gp(RCX, w), Imm(5))
		add("imul", gp(RCX, w), gp(RDX, w), Imm(5))
		add("imul", gp(RCX, w), gp(R12, w), Imm(-1000))
		add("imul", gp(RCX, w), at(w, rcxMem), Imm(-5))
		add("imul", gp(RCX, w), at(0, MemSym(2, 8)), Imm(1000))
		for _, name := range []string{"bsf", "bsr", "popcnt", "tzcnt", "lzcnt"} {
			add(name, gp(RAX, w), gp(R8, w))
			add(name, gp(R8, w), at(w, rcxMem))
		}
	}
	for _, name := range []string{"rol", "ror", "shl", "shr", "sar"} {
		for _, w := range widths {
			add(name, gp(RSI, w), Imm(1))
			add(name, gp(R11, w), Imm(7))
			add(name, gp(RAX, w), gp(RCX, W8))
			add(name, at(w, rcxMem), Imm(1))
			add(name, at(w, MemSym(1, 0)), Imm(3))
			add(name, at(w, rcxMem), gp(RCX, W8))
		}
	}

	// Moves with a change of the width.
	for _, name := range []string{"movzx", "movsx"} {
		for i, to := range widths {
			for _, from := range []Width{W8, W16}[:min(i, 2)] {
				add(name, gp(RAX, to), gp(RSI, from))
				add(name, gp(R8, to), gp(R9, from))
				add(name, gp(RDX, to), at(from, rcxMem))
			}
		}
	}
	add("movsxd", gp(RAX, W64), gp(RCX, W32))
	add("movsxd", gp(R8, W64), gp(R9, W32))
	add("movsxd", gp(RAX, W64), at(W32, rcxMem))

	// Every condition, by each of its names.
	names := make([]string, 0, len(conditions))
	for name := range conditions {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		add("j"+name, Sym(1))
		add("set"+name, gp(RAX, W8))
		add("cmov"+name, gp(RAX, W32), gp(RCX, W32))
	}
	for r := RAX; r <= R15; r++ {
		add("sete", gp(r, W8))
		add("push", gp(r, W64))
		add("pop", gp(r, W64))
		add("movzx", gp(RAX, W32), gp(r, W8))
	}
	add("setg", at(W8, rcxMem))
	for _, w := range widths[1:] {
		add("cmovl", gp(R8, w), gp(RCX, w))
		add("cmovge", gp(RCX, w), at(w, rcxMem))
	}

	// The stack, calls and jumps.
	add("push", gp(RAX, W16))
	add("pop", gp(R9, W16))
	for _, v := range []int64{0, 127, -128, 128, -129, 1<<31 - 1, -1 << 31} {
		add("push", Imm(v))
	}
	for _, w := range []Width{W64, W16} {
		add("push", at(w, rcxMem))
		add("pop", at(w, MemB(R12, 0)))
	}
	for _, name := range []string{"call", "jmp"} {
		add(name, Sym(5))
		add(name, gp(RAX, W64))
		add(name, gp(R11, W64))
		add(name, at(W64, MemBI(R11, RAX, 8, 0)))
		add(name, at(W64, MemSym(6, 0)))
	}

	// What several processors do at once.
	for _, w := range widths {
		add("xchg", gp(RCX, w), gp(RSI, w))
		add("xchg", gp(RAX, w), gp(R8, w))
		add("xchg", gp(R8, w), gp(RAX, w))
		add("xchg", gp(RAX, w), gp(RAX, w))
		add("xchg", at(w, rcxMem), gp(RDI, w))
		add("xchg", gp(RDI, w), at(w, rcxMem))
		for _, name := range []string{"xadd", "cmpxchg"} {
			add(name, gp(RCX, w), gp(RSI, w))
			add(name, at(w, rcxMem), gp(RSI, w))
			add("lock "+name, at(0, rcxMem), gp(R9, w))
		}
		for _, name := range []string{"add", "or", "and", "xor", "sub", "adc", "sbb"} {
			add("lock "+name, at(w, rcxMem), gp(RDX, w))
			add("lock "+name, at(w, rcxMem), Imm(5))
		}
		for _, name := range []string{"inc", "dec", "neg", "not"} {
			add("lock "+name, at(w, rcxMem))
		}
		add("lock xchg", at(w, rcxMem), gp(RDX, w))
		add("lock xadd", at(0, MemSym(1, 0)), gp(RDX, w))
		add("lock add", at(w, MemSym(1, 4)), Imm(100))
	}

	// Floats.
	for i := X0; i <= X15; i++ {
		add("movaps", i, X15-i)
		add("addsd", i, X15-i)
	}
	for _, name := range []string{"movaps", "movups"} {
		add(name, X1, X2)
		add(name, X1, at(0, rcxMem))
		add(name, at(0, rcxMem), X9)
	}
	for _, s := range []struct {
		name string
		w    Width
	}{{"ss", W32}, {"sd", W64}} {
		add("mov"+s.name, X1, X10)
		add("mov"+s.name, X10, at(s.w, rcxMem))
		add("mov"+s.name, at(0, rcxMem), X1)
		for _, op := range []string{"add", "sub", "mul", "div", "sqrt", "ucomi"} {
			add(op+s.name, X1, X2)
			add(op+s.name, X9, X10)
			add(op+s.name, X9, at(s.w, rcxMem))
			add(op+s.name, X1, at(0, MemSym(1, 8)))
		}
		for _, w := range []Width{W32, W64} {
			add("cvtsi2"+s.name, X1, gp(RSI, w))
			add("cvtsi2"+s.name, X9, gp(R9, w))
			add("cvtsi2"+s.name, X9, at(w, rcxMem))
			add("cvtt"+s.name+"2si", gp(RSI, w), X1)
			add("cvtt"+s.name+"2si", gp(R9, w), X9)
			add("cvtt"+s.name+"2si", gp(R9, w), at(s.w, rcxMem))
		}
	}
	for _, name := range []string{"cvtsd2ss", "cvtss2sd", "xorps", "xorpd", "andps", "andpd"} {
		add(name, X1, X2)
		add(name, X9, X10)
		add(name, X9, at(0, MemB(RBP, 0)))
	}
	add("movd", X1, gp(RAX, W32))
	add("movd", X9, gp(R9, W32))
	add("movd", gp(RAX, W32), X1)
	add("movd", gp(R9, W32), X9)
	add("movd", X9, at(W32, rcxMem))
	add("movd", at(W32, rcxMem), X9)
	add("movq", X1, gp(RAX, W64))
	add("movq", X9, gp(R9, W64))
	add("movq", gp(RAX, W64), X1)
	add("movq", gp(R9, W64), X9)
	add("movq", X1, X9)
	add("movq", X9, at(W64, rcxMem))
	add("movq", at(W64, rcxMem), X9)

	// What stands alone, and what an operating system needs.
	for _, name := range []string{
		"cdq", "cqo", "ret", "leave", "nop", "int3", "ud2", "syscall", "mfence", "pause", "cld",
		"rep movsb", "rep movsd", "rep movsq", "rep stosb", "rep stosd", "rep stosq",
		"hlt", "cli", "sti", "rdmsr", "wrmsr", "swapgs", "iretq", "retfq", "cpuid", "rdtsc", "pushfq", "popfq",
		"endbr64", "xgetbv", "vzeroupper", "vzeroall",
	} {
		add(name)
	}
	for _, name := range []string{"lgdt", "lidt", "invlpg"} {
		add(name, at(0, MemB(R8, 0)))
		add(name, at(0, MemSym(1, 0)))
	}
	add("ltr", gp(RCX, W16))
	add("ltr", at(W16, rcxMem))
	for _, w := range widths[:3] {
		add("in", gp(RAX, w), gp(RDX, W16))
		add("in", gp(RAX, w), Imm(0x60))
		add("out", gp(RDX, W16), gp(RAX, w))
		add("out", Imm(0x64), gp(RAX, w))
	}
	add("int", Imm(3))
	add("int", Imm(0x80))
	return list
}

// line returns a line of enc.golden.
func line(i ins, code []byte, fixups []Fixup) string {
	s := fmt.Sprintf("%-40s %s", i, hex.EncodeToString(code))
	for _, f := range fixups {
		kind := "rel32"
		switch {
		case f.Kind == Abs64:
			kind = "abs64"
		case f.Kind == Abs32:
			kind = "abs32"
		case f.Branch:
			kind = "branch"
		}
		s += fmt.Sprintf(" %s at %d: sym%d%+d", kind, f.Offset, f.Sym, f.Addend)
	}
	return s + "\n"
}

// TestEncodeGolden compares every instruction of the table with the golden
// file, which -update makes from the output of GNU as.
func TestEncodeGolden(t *testing.T) {
	list := table()
	if len(list) < 400 {
		t.Errorf("the table has %d instructions, want 400 or more", len(list))
	}
	covered := map[string]bool{}
	for _, x := range list {
		covered[strings.TrimPrefix(x.name, "lock ")] = true
	}
	golden(t, "enc.golden", list)
	for name := range instructions {
		if !covered[name] {
			t.Errorf("the table has no %s", name)
		}
	}
}

// golden compares the instructions with the golden file, which -update makes
// from the output of GNU as. All of them are for one mode of the processor.
func golden(t *testing.T, name string, list []ins) {
	t.Helper()
	name = filepath.Join("testdata", name)
	if *update {
		hosttest.GNUAs(t) // clang does not write this file
		var out strings.Builder
		for i, a := range gnuAssembleAll(t, list, ins.gnu) {
			out.WriteString(line(list[i], a.code, a.fixups))
		}
		if err := os.WriteFile(name, []byte(out.String()), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatalf("%v (run the test with -update to write it)", err)
	}
	want := strings.SplitAfter(string(data), "\n")
	if len(want) != len(list)+1 {
		t.Fatalf("%s has %d lines, the table %d instructions", name, len(want)-1, len(list))
	}
	for i, x := range list {
		code, fixups := x.encode(t)
		if got := line(x, code, fixups); got != want[i] {
			t.Errorf("got  %swant %s", got, want[i])
		}
	}
}

// gnuAssembleAll runs GNU as on the instructions, or clang on what text gives for
// them.
func gnuAssembleAll(t *testing.T, list []ins, text func(ins) string) []assembled {
	t.Helper()
	if len(list) == 0 {
		return nil
	}
	mode := ".code64"
	if list[0].bits32 {
		mode = ".code32"
	}
	var lines []string
	for _, i := range list {
		lines = append(lines, text(i))
	}
	return gnuAssemble(t, mode, lines)
}

// sweep returns many more instructions than the table: the product of the
// operations, the widths, and the registers and addresses in every place.
func sweep() []ins {
	list := table()
	var mems []Mem
	for base := RAX; base <= R15; base++ {
		for _, d := range []int32{0, 1, -1, 127, 128, -128, -129, 1 << 20, -1 << 31} {
			mems = append(mems, MemB(base, d))
		}
		for index := RAX; index <= R15; index++ {
			if index == RSP {
				continue
			}
			for _, scale := range []uint8{1, 2, 4, 8} {
				mems = append(mems, MemBI(base, index, scale, 0), MemBI(base, index, scale, -7),
					MemBI(base, index, scale, 1000), MemBI(NoReg, index, scale, 4))
			}
		}
	}
	for i, m := range mems {
		w := widths[i%4]
		r := Reg(i/4) % 16
		list = append(list,
			in("mov", GP{r, w}, Ptr{0, m}),
			in("xor", Ptr{w, m}, GP{r, w}),
			in("imul", GP{r, W64}, Ptr{0, m}, Imm(i)),
			in("movss", XReg(r), Ptr{0, m}))
	}
	for _, w := range widths {
		regs := gps(w)
		for i, x := range regs {
			for j, y := range regs {
				for _, name := range []string{"mov", "add", "cmp", "test", "xchg", "xadd", "cmpxchg"} {
					list = append(list, in(name, x, y))
				}
				if w != W8 {
					list = append(list, in("imul", x, y), in("bsr", x, y), in("cmovns", x, y),
						in("movzx", x, GP{Reg(j), W8}), in("movsx", x, GP{Reg(j), W8}))
				}
				if w == W64 {
					list = append(list, in("movsxd", x, GP{Reg(j), W32}), in("cvttsd2si", x, XReg(j)),
						in("cvtsi2ss", XReg(j), x), in("movq", XReg(j), x), in("movq", x, XReg(j)),
						in("ucomisd", XReg(i), XReg(j)), in("sqrtss", XReg(i), XReg(j)), in("xorps", XReg(i), XReg(j)))
				}
			}
			for _, name := range []string{"mov", "add", "or", "adc", "sbb", "and", "sub", "xor", "cmp", "test"} {
				for _, v := range []int64{0, 1, -1, 127, 128, -128, 255, -129, 32767, 65535, 1 << 20, 1<<31 - 1, -1 << 31, 1<<32 - 1} {
					if number(0, arg{v: v}, w).msg == "" {
						list = append(list, in(name, x, Imm(v)))
					}
				}
			}
			for n := range Imm(10) {
				list = append(list, in("shr", x, n))
			}
		}
	}
	return list
}

// TestAgainstGNU compares the encoder with GNU as.
func TestAgainstGNU(t *testing.T) {
	if testing.Short() {
		t.Skip("-short: the golden files have the bytes")
	}
	against(t, sweep())
}

// against compares the encoder with GNU as, which assembles the same
// instructions. Where clang takes its place, the instructions that it encodes in
// another way of the same meaning are assembled again as clangForm writes them,
// and must be the same bytes then.
func against(t *testing.T, list []ins) {
	t.Helper()
	text := ins.gnu
	_, isClang := hosttest.X86As(t)
	if isClang {
		text = ins.clang
	}
	differ := func(list []ins, text func(ins) string, report func(x ins, code []byte, fixups []Fixup, want assembled)) {
		for i, want := range gnuAssembleAll(t, list, text) {
			code, fixups := list[i].encode(t)
			if !bytes.Equal(code, want.code) || !slices.Equal(fixups, want.fixups) {
				report(list[i], code, fixups, want)
			}
		}
	}
	bad := 0
	wrong := func(x ins, code []byte, fixups []Fixup, want assembled) {
		if bad++; bad <= 20 {
			t.Errorf("%s\n got %x %v\nwant %x %v", x, code, fixups, want.code, want.fixups)
		}
	}
	if !isClang {
		differ(list, text, wrong)
		t.Logf("%d instructions, %d wrong", len(list), bad)
		return
	}
	var again []ins
	differ(list, text, func(x ins, code []byte, fixups []Fixup, want assembled) {
		if x.clangForm() == "" {
			wrong(x, code, fixups, want)
			return
		}
		again = append(again, x)
	})
	differ(again, ins.clangForm, wrong)
	t.Logf("%d instructions, compared with clang and not with GNU as, %d of them in the form of clangForm; %d wrong", len(list), len(again), bad)
}

// clang returns the instruction as clang reads it: gnu, but for a jump to another
// segment, which clang knows in the syntax of AT&T alone, and for the ds: before a
// number, which clang writes out as a prefix.
func (i ins) clang() string {
	if len(i.ops) == 1 {
		if far, ok := i.ops[0].(Far); ok {
			return fmt.Sprintf(".att_syntax\nljmp $%d, $sym%d\n.intel_syntax noprefix", far.Segment, far.Sym)
		}
	}
	return strings.Replace(i.gnu(), "ds:[", "[", 1)
}

// clangForm returns the instruction written so that clang encodes it as GNU as
// does, where it has another way of its own, or "":
//   - xchg of two registers, whose order means nothing, the other way round;
//   - a move to a segment register from 16 bits as one from 32, which has no
//     prefix and does the same, and one from it to 16 bits with the prefix, which
//     clang leaves out;
//   - an instruction with a VEX prefix in the long form of the prefix: for the
//     short one clang swaps two operands whose order means nothing.
func (i ins) clangForm() string {
	if strings.HasPrefix(i.name, "v") {
		return "{vex3} " + i.gnu()
	}
	if len(i.ops) != 2 {
		return ""
	}
	x, xIsGP := i.ops[0].(GP)
	y, yIsGP := i.ops[1].(GP)
	_, toSegment := i.ops[0].(SReg)
	_, fromSegment := i.ops[1].(SReg)
	switch {
	case i.name == "xchg" && xIsGP && yIsGP:
		return ins{name: i.name, ops: []Operand{y, x}, bits32: i.bits32}.gnu()
	case i.name == "mov" && toSegment && yIsGP && y.Width == W16:
		return ins{name: i.name, ops: []Operand{i.ops[0], GP{y.Reg, W32}}, bits32: i.bits32}.gnu()
	case i.name == "mov" && fromSegment && xIsGP && x.Width == W16:
		return "data16 " + i.gnu()
	}
	return ""
}
