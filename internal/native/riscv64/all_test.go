package riscv64

import (
	"bytes"
	"crypto/sha256"
	"debug/elf"
	"encoding/binary"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
)

// Every instruction that the encoder can write (Forms), against what shares nothing
// with it (SPEC §22.6): what llvm-mc makes of it, what llvm-objdump reads in the
// bytes, and the table of the instructions that Go's assembler has, which was made
// from the files of the RISC-V foundation.

var update = flag.Bool("update", false, "write testdata/all.golden again")

// extensions are the instructions that the tools of LLVM are to know: without the
// short ones, so that every instruction has 32 bits.
const extensions = "+m,+a,+f,+d"

// ins is one instruction as Encode takes it.
type ins struct {
	name string
	ops  []Operand
}

func in(name string, ops ...Operand) ins { return ins{name, ops} }

// String returns the instruction as the assembler of Varemara reads it.
func (i ins) String() string { return Text(i.name, i.ops) }

// llvm returns the instruction as llvm-mc reads it: the address of a register is
// 8(a0) there, the memory at a name the name alone, and la, which may go through a
// table of addresses there, lla.
func (i ins) llvm() string {
	parts := make([]string, len(i.ops))
	for n, o := range i.ops {
		parts[n] = o.String()
		if m, ok := o.(Mem); ok && m.Sym < 0 {
			parts[n] = fmt.Sprintf("%d(%s)", m.Disp, m.Base)
		} else if ok {
			parts[n] = Sym{m.Sym, m.Disp}.String()
		}
	}
	name := i.name
	if name == "la" {
		name = "lla"
	}
	return name + " " + strings.Join(parts, ", ")
}

// encode returns the instructions and their fixups.
func (i ins) encode(t *testing.T) ([]uint32, []Fixup) {
	t.Helper()
	var b Buf
	if err := b.Encode(i.name, i.ops...); err != nil {
		t.Fatalf("%s: %v", i, err)
	}
	return words(b.Code), b.Fixups
}

func words(code []byte) []uint32 {
	list := make([]uint32, len(code)/4)
	for i := range list {
		list[i] = binary.LittleEndian.Uint32(code[4*i:])
	}
	return list
}

// forms are all forms, worked out once for all tests.
var forms = sync.OnceValue(Forms)

// instructionsOf returns every instruction of the forms.
func instructionsOf(forms []Form) []ins {
	var list []ins
	for _, f := range forms {
		for _, ops := range f.Operands {
			list = append(list, ins{f.Mnemonic, ops})
		}
	}
	return list
}

// need skips the test when the tool is not installed, and in a short run: the
// comparisons with the tools take most of the time of these tests.
func need(t *testing.T, tool string) string {
	t.Helper()
	if testing.Short() {
		t.Skip("the comparisons with other tools are left out with -short")
	}
	path, err := exec.LookPath(tool)
	if err != nil {
		t.Skipf("%s is not installed: the encodings are not compared with it", tool)
	}
	return path
}

// assemble runs llvm-mc on the lines, and returns the code and the fixups that the
// relocations stand for.
func assemble(t *testing.T, lines []string) ([]uint32, []Fixup) {
	t.Helper()
	tool := need(t, "llvm-mc")
	dir := t.TempDir()
	in, out := filepath.Join(dir, "a.s"), filepath.Join(dir, "a.o")
	if err := os.WriteFile(in, []byte(".text\n"+strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if msg, err := exec.Command(tool, "--triple=riscv64", "-mattr="+extensions, "-filetype=obj", "-o", out, in).CombinedOutput(); err != nil || len(msg) > 0 {
		t.Fatalf("llvm-mc: %v\n%.4000s", err, msg)
	}
	f, err := elf.Open(out)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	text, err := f.Section(".text").Data()
	if err != nil {
		t.Fatal(err)
	}
	if f.Section(".rela.text") == nil {
		return words(text), nil
	}
	syms, err := f.Symbols()
	if err != nil {
		t.Fatal(err)
	}
	rela, err := f.Section(".rela.text").Data()
	if err != nil {
		t.Fatal(err)
	}
	var fixups []Fixup
	for ; len(rela) >= 24; rela = rela[24:] {
		at, info := int32(f.ByteOrder.Uint64(rela)), f.ByteOrder.Uint64(rela[8:])
		fix := Fixup{Offset: at, Addend: int64(f.ByteOrder.Uint64(rela[16:]))}
		sym := syms[info>>32-1]
		switch kind := elf.R_RISCV(info & 0xffffffff); kind {
		case elf.R_RISCV_CALL_PLT:
			fix.Kind = PairCall
		case elf.R_RISCV_PCREL_HI20: // the next one says what stands behind the auipc
		case elf.R_RISCV_PCREL_LO12_I, elf.R_RISCV_PCREL_LO12_S:
			last := &fixups[len(fixups)-1]
			if last.Offset != at-4 || int32(sym.Value) != last.Offset || fix.Addend != 0 {
				t.Fatalf("a %v at %#x of the auipc at %#x%+d", kind, at, sym.Value, fix.Addend)
			}
			last.Kind = map[elf.R_RISCV]FixKind{elf.R_RISCV_PCREL_LO12_I: PairI, elf.R_RISCV_PCREL_LO12_S: PairS}[kind]
			continue
		default:
			t.Fatalf("a relocation of the type %v", kind)
		}
		if _, err := fmt.Sscanf(sym.Name, "sym%d", &fix.Sym); err != nil {
			t.Fatalf("a relocation of %s", sym.Name)
		}
		fixups = append(fixups, fix)
	}
	return words(text), fixups
}

// TestAllLLVM compares every instruction with the bytes of llvm-mc. A li is as many
// instructions as an assembler likes, so what it leaves in the register is compared
// there, and ours has one instruction more at most.
// covers front: VR-3396
func TestAllLLVM(t *testing.T) {
	const end = 0x00100073 // an ebreak behind each li
	var one, numbers []ins
	var lines, numberLines []string
	for _, i := range instructionsOf(forms()) {
		if i.name == "li" {
			numbers, numberLines = append(numbers, i), append(numberLines, i.llvm(), "ebreak")
		} else {
			one, lines = append(one, i), append(lines, i.llvm())
		}
	}
	got, relocs := assemble(t, lines)
	bad, at := 0, 0
	for _, i := range one {
		code, fixups := i.encode(t)
		var want []Fixup
		for len(relocs) > 0 && int(relocs[0].Offset) < 4*(at+len(code)) {
			relocs[0].Offset -= int32(4 * at)
			want, relocs = append(want, relocs[0]), relocs[1:]
		}
		theirs := got[at:min(at+len(code), len(got))]
		at += len(code)
		if !slices.Equal(code, theirs) || !slices.Equal(fixups, want) {
			if bad++; bad <= 20 {
				t.Errorf("%s\n got %08x %v\nwant %08x %v", i, code, fixups, theirs, want)
			}
		}
	}
	if at != len(got) {
		t.Errorf("%d words, want %d", at, len(got))
	}
	t.Logf("%d instructions, %d wrong", len(one), bad)

	got, _ = assemble(t, numberLines)
	bad, longer := 0, 0
	for _, i := range numbers {
		n := slices.Index(got, end)
		code, _ := i.encode(t)
		want := number64(t, got[:n], i.ops[0].(Reg))
		if x := number64(t, code, i.ops[0].(Reg)); x != want || x != int64(i.ops[1].(Imm)) && i.ops[0] != Zero || len(code) > n+1 {
			if bad++; bad <= 20 {
				t.Errorf("%s: %d instructions make %#x, want %d and %#x", i, len(code), x, n, want)
			}
		}
		if len(code) > n {
			longer++
		}
		got = got[n+1:]
	}
	t.Logf("%d numbers, %d wrong, %d with one instruction more", len(numbers), bad, longer)
}

// goInstruction is an instruction in the table of Go's assembler.
var goInstruction = regexp.MustCompile(`case A(\w+):\s+return &inst\{0x(\w+), 0x(\w+), 0x\w+, 0x(\w+), -?\d+, 0x(\w+)\}`)

// TestAllGoTable compares the bits of every instruction of the processor with those
// in the table of Go's assembler, which was made from the files of the RISC-V
// foundation (riscv-opcodes). What it does not have is a short form of another
// instruction, which TestAllReadBack compares with that one.
// covers front: VR-3396
func TestAllGoTable(t *testing.T) {
	src, err := os.ReadFile(filepath.Join("..", "..", "..", "reference", "go", "src", "cmd", "internal", "obj", "riscv", "inst.go"))
	if err != nil {
		t.Skip("reference/go is not here (scripts/fetch-reference.sh fetches it): the table of Go's assembler cannot be read")
	}
	theirs := map[string]uint32{}
	for _, m := range goInstruction.FindAllStringSubmatch(string(src), -1) {
		var op uint32
		for i, at := range []uint{0, 12, 20, 25} {
			v, err := strconv.ParseUint(m[2+i], 16, 32)
			if err != nil {
				t.Fatal(err)
			}
			op |= uint32(v) << at
		}
		theirs[m[1]] = op
	}
	known := 0
	for name, forms := range instructions {
		plain := name
		order := uint32(0) // the bits of .aq and .rl
		for suffix, bits := range map[string]uint32{".aqrl": 3 << 25, ".aq": 2 << 25, ".rl": 1 << 25} {
			if s, ok := strings.CutSuffix(name, suffix); ok {
				plain, order = s, bits
				break
			}
		}
		want, ok := theirs[strings.ToUpper(strings.ReplaceAll(plain, ".", ""))]
		if _, short := shortForms[name]; ok == short && name != "fence.i" && name != "fence.tso" { // Go writes them in another way
			t.Errorf("%s: in the table of Go: %v, and a short form: %v", name, ok, short)
		}
		if !ok || strings.HasPrefix(name, "fence") { // whose sets of accesses are no part of the table
			continue
		}
		known++
		op := forms[0].op
		if name == "jal" {
			op = forms[1].op // the first form has ra, which is left out
		}
		if strings.HasPrefix(name, "f") && op>>12&7 == uint32(DYN) {
			op &^= 7 << 12 // the way to round
		}
		if op != want|order {
			t.Errorf("%s: got %08x, want %08x", name, op, want|order)
		}
	}
	if known < 150 {
		t.Errorf("%d instructions are in the table of Go", known)
	}
	t.Logf("%d instructions", known)
}

// allGolden is the golden file with every form.
const allGolden = "testdata/all.golden"

// TestAllGolden compares every form with the golden file, which has a line for
// each: the form, the number of its instructions, the first one with its bits,
// and a digest of all of them. So no bit can change unseen where none of the
// tools is installed. -update writes it.
// covers front: VR-3396
func TestAllGolden(t *testing.T) {
	var body strings.Builder
	for _, f := range forms() {
		sum := sha256.New()
		first := ""
		for _, i := range instructionsOf([]Form{f}) {
			code, fixups := i.encode(t)
			if first == "" {
				first = fmt.Sprintf("%s %08x", i, code)
			}
			_, _ = fmt.Fprintf(sum, "%s %08x %v\n", i, code, fixups)
		}
		fmt.Fprintf(&body, "%-28s %4d %x  %s\n", strings.TrimSpace(f.Mnemonic+" "+f.Kinds), len(f.Operands), sum.Sum(nil)[:8], first)
	}
	if *update {
		head := "# Every form of every instruction of riscv64 (TestAllGolden). The tools that agreed with the bits:\n"
		for _, tool := range []string{"llvm-mc", "llvm-objdump"} {
			out, err := exec.Command(tool, "--version").Output()
			if err != nil {
				t.Fatalf("%s: %v", tool, err)
			}
			head += "# " + tool + ": " + strings.TrimSpace(regexp.MustCompile(`(?m)^.*\d+\.\d+.*$`).FindString(string(out))) + "\n"
		}
		if err := os.WriteFile(allGolden, []byte(head+body.String()), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	data, err := os.ReadFile(allGolden)
	if err != nil {
		t.Fatalf("%v (run the test with -update to write it)", err)
	}
	var want []string
	for l := range strings.Lines(string(data)) {
		if !strings.HasPrefix(l, "#") {
			want = append(want, l)
		}
	}
	got := slices.Collect(strings.Lines(body.String()))
	if len(got) != len(want) {
		t.Errorf("there are %d forms, and %s has %d", len(got), allGolden, len(want))
	}
	bad := 0
	for i := range min(len(got), len(want)) {
		if got[i] != want[i] {
			if bad++; bad <= 20 {
				t.Errorf("got  %swant %s", got[i], want[i])
			}
		}
	}
}

// TestAllMnemonics demands that every mnemonic has a form in the list, or takes a
// label, which TestAllJumps has.
func TestAllMnemonics(t *testing.T) {
	seen := map[string]bool{}
	for _, f := range forms() {
		seen[f.Mnemonic] = true
	}
	for _, j := range jumps {
		seen[j.name] = true
	}
	for name := range instructions {
		if !seen[name] {
			t.Errorf("%s has no form in the list", name)
		}
	}
}

// jumps are the instructions with the distance to a label.
var jumps = []ins{
	in("beq", A1, A2), in("bne", A1, T6), in("blt", Zero, A2), in("bge", A1, A2), in("bltu", A1, A2), in("bgeu", S11, A2),
	in("bgt", A1, A2), in("ble", A1, A2), in("bgtu", A1, A2), in("bleu", A1, A2),
	in("beqz", A1), in("bnez", A1), in("bltz", A1), in("bgez", A1), in("bgtz", A1), in("blez", A1),
	in("j"), in("jal"), in("jal", T0),
}

// TestAllJumps has every instruction with a label, backwards and forwards: llvm-mc
// agrees with the bits. The distances are such that each of their bits is set in
// some of them.
func TestAllJumps(t *testing.T) {
	var b Buf
	var lines []string
	gap := func(n int) {
		for range n {
			b.Nop()
		}
		lines = append(lines, fmt.Sprintf(".fill %d, 4, 0x13", n))
	}
	for _, distance := range []int{0, 1, 2, 5, 170, 341, 511, 700, 980} {
		before, behind := b.NewLabel(), b.NewLabel()
		n := len(lines)
		names := map[Label]string{before: fmt.Sprintf("before%d", n), behind: fmt.Sprintf("behind%d", n)}
		lines = append(lines, names[before]+":")
		b.Bind(before)
		gap(distance)
		for _, to := range []Label{before, behind} {
			for _, j := range jumps {
				ops := append(slices.Clone(j.ops), to)
				if err := b.Encode(j.name, ops...); err != nil {
					t.Fatal(err)
				}
				lines = append(lines, strings.Replace(ins{j.name, ops}.llvm(), to.String(), names[to], 1))
			}
		}
		gap(distance)
		b.Bind(behind)
		lines = append(lines, names[behind]+":")
	}
	far := b.NewLabel()
	lines = append(lines, "j far", "jal t1, far")
	b.J(far)
	if err := b.Encode("jal", T1, far); err != nil {
		t.Fatal(err)
	}
	gap(0x2aaaa)
	b.Bind(far)
	lines = append(lines, "far:")
	if err := b.FinishLabels(); err != nil {
		t.Fatal(err)
	}
	want, fixups := assemble(t, lines)
	got := words(b.Code)
	if len(got) != len(want) || fixups != nil {
		t.Fatalf("%d words, want %d; %v", len(got), len(want), fixups)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("at %#x: got %08x, want %08x", 4*i, got[i], want[i])
		}
	}
}

// shortForms are the instructions that are a second name of others: what they mean,
// with the operands by their numbers.
var shortForms = map[string]string{
	"mv": "addi %0, %1, 0", "not": "xori %0, %1, -1", "neg": "sub %0, zero, %1", "negw": "subw %0, zero, %1",
	"sext.w": "addiw %0, %1, 0", "zext.b": "andi %0, %1, 255",
	"seqz": "sltiu %0, %1, 1", "snez": "sltu %0, zero, %1", "sltz": "slt %0, %1, zero", "sgtz": "slt %0, zero, %1",
	"nop": "addi zero, zero, 0", "jr": "jalr zero, 0(%0)", "ret": "jalr zero, 0(ra)",
	"la": "auipc %0, 0; addi %0, %0, 0", "call": "auipc ra, 0; jalr ra, 0(ra)", "tail": "auipc t1, 0; jalr zero, 0(t1)",
	"fmv.s": "fsgnj.s %0, %1, %1", "fneg.s": "fsgnjn.s %0, %1, %1", "fabs.s": "fsgnjx.s %0, %1, %1",
	"fmv.d": "fsgnj.d %0, %1, %1", "fneg.d": "fsgnjn.d %0, %1, %1", "fabs.d": "fsgnjx.d %0, %1, %1",
	"fgt.s": "flt.s %0, %2, %1", "fge.s": "fle.s %0, %2, %1", "fgt.d": "flt.d %0, %2, %1", "fge.d": "fle.d %0, %2, %1",
	"li": "", "unimp": "unimp",
	"bgt": "blt %1, %0, %2", "ble": "bge %1, %0, %2", "bgtu": "bltu %1, %0, %2", "bleu": "bgeu %1, %0, %2",
	"beqz": "beq %0, zero, %1", "bnez": "bne %0, zero, %1", "bltz": "blt %0, zero, %1", "bgez": "bge %0, zero, %1",
	"bgtz": "blt zero, %0, %1", "blez": "bge zero, %0, %1", "j": "jal zero, %0",
}

// meaning returns the instructions of the processor that the instruction stands for,
// as llvm-objdump writes them without short forms.
func (i ins) meaning() []string {
	ops := make([]string, len(i.ops))
	rel := ""
	for n, o := range i.ops {
		ops[n] = o.String()
		if m, ok := o.(Mem); ok && m.Sym < 0 {
			ops[n] = fmt.Sprintf("%d(%s)", m.Disp, m.Base)
			if i.name[:2] == "lr" || i.name[:2] == "sc" || i.name[:2] == "am" {
				ops[n] = "(" + m.Base.String() + ")"
			}
		} else if ok {
			rel = i.ops[len(i.ops)-1].String() // the last register
			if n == len(i.ops)-1 {
				rel = i.ops[0].String()
			}
		}
	}
	if rel != "" {
		return []string{"auipc " + rel + ", 0", i.name + " " + ops[0] + ", 0(" + rel + ")"}
	}
	text, short := shortForms[i.name]
	switch {
	case i.name == "jalr" && len(ops) == 1:
		text = "jalr ra, 0(%0)"
	case i.name == "jalr":
		text = "jalr %0, %2(%1)"
	case i.name == "fence" && len(ops) == 0:
		text = "fence iorw, iorw"
	case !short:
		text = i.name + " " + strings.Join(ops, ", ")
		f := instructions[i.name][0]
		if len(f.args) > f.need && len(ops) == f.need {
			text += ", dyn"
		}
	}
	for n, o := range ops {
		text = strings.ReplaceAll(text, "%"+strconv.Itoa(n), o)
	}
	return strings.Split(strings.TrimSpace(text), "; ")
}

// hexNumber is a number as llvm-objdump writes it.
var hexNumber = regexp.MustCompile(`0x[0-9a-f]+`)

// dumpLine is a line of llvm-objdump: the offset, the bits, the instruction.
var dumpLine = regexp.MustCompile(`^\s*[0-9a-f]+:\s+([0-9a-f]{8})\s+(\S.*)$`)

// TestAllReadBack lets llvm-objdump read the bits of every instruction, and compares
// the instruction and its operands with what was meant.
// covers front: VR-3396
func TestAllReadBack(t *testing.T) {
	path := need(t, "llvm-objdump")
	list := instructionsOf(forms())
	var src bytes.Buffer
	src.WriteString(".text\n")
	for _, i := range list {
		code, _ := i.encode(t)
		for _, w := range code {
			fmt.Fprintf(&src, ".insn 4, 0x%08x\n", w)
		}
	}
	file := filepath.Join(t.TempDir(), "all.o")
	cmd := exec.Command(need(t, "llvm-mc"), "--triple=riscv64", "-mattr="+extensions, "-filetype=obj", "-o", file)
	cmd.Stdin = &src
	if msg, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%.2000s", err, msg)
	}
	out, err := exec.Command(path, "-d", "-M", "no-aliases", "--mattr="+extensions, file).Output()
	if err != nil {
		t.Fatal(err)
	}
	var read []string
	for line := range strings.Lines(string(out)) {
		if m := dumpLine.FindStringSubmatch(strings.TrimRight(line, "\n")); m != nil {
			text, _, _ := strings.Cut(m[2], " <")
			text = hexNumber.ReplaceAllStringFunc(text, func(s string) string {
				v, _ := strconv.ParseUint(s[2:], 16, 64)
				return strconv.FormatUint(v, 10)
			})
			read = append(read, strings.TrimSpace(strings.ReplaceAll(text, "\t", " ")))
		}
	}
	bad, at := 0, 0
	for _, i := range list {
		code, _ := i.encode(t)
		got := read[at:min(at+len(code), len(read))]
		at += len(code)
		ok := false
		want := i.meaning()
		if i.name == "li" {
			v := numberOfText(t, got, i.ops[0].String())
			ok = v == int64(i.ops[1].(Imm)) || i.ops[0] == Zero && v == 0
		} else {
			ok = slices.Equal(got, want) || i.name == "ori" && i.ops[0] == Zero && strings.HasPrefix(got[0], "prefetch.") // which a later extension made of it
		}
		if !ok {
			if bad++; bad <= 10 {
				t.Errorf("%s is read as %q\nwant %q", i, got, want)
			}
		}
	}
	if at != len(read) {
		t.Errorf("%d instructions were read, of %d", len(read), at)
	}
	t.Logf("%d instructions, %d read as another one", len(list), bad)
}

// step does an instruction of those that make a number: x is the register before it,
// or 0 when the instruction reads zero.
func step(t *testing.T, name string, x, v int64) int64 {
	t.Helper()
	switch name {
	case "lui":
		return int64(int32(v << 12))
	case "addi":
		return x + v
	case "addiw":
		return int64(int32(x + v))
	case "slli":
		return x << v
	case "srli":
		return int64(uint64(x) >> v)
	}
	t.Fatalf("%s makes no number", name)
	return 0
}

// number64 works out what the instructions leave in the register d.
func number64(t *testing.T, code []uint32, d Reg) int64 {
	t.Helper()
	var x int64
	for i, op := range code {
		if Reg(op>>7&31) != d {
			t.Fatalf("%08x writes another register than %s", op, d)
		}
		v, n := int64(int32(op))>>20, Reg(op>>15&31)
		name := map[uint32]string{0x13: "addi", 0x1b: "addiw", 0x1013: "slli", 0x5013: "srli"}[op&0x707f]
		if op&0x7f == 0x37 {
			name, v, n = "lui", int64(op>>12), Zero
		}
		if want := map[bool]Reg{true: Zero, false: d}[i == 0]; n != want && name != "lui" {
			t.Fatalf("%08x reads %s, want %s", op, n, want)
		}
		if x = step(t, name, x, v); d == Zero {
			x = 0
		}
	}
	return x
}

// numberOfText is number64 for the lines of a disassembler.
func numberOfText(t *testing.T, lines []string, d string) int64 {
	t.Helper()
	var x int64
	for _, line := range lines {
		name, rest, _ := strings.Cut(line, " ")
		ops := strings.Split(rest, ", ")
		v, err := strconv.ParseInt(ops[len(ops)-1], 10, 64)
		if err != nil || ops[0] != d {
			t.Fatalf("%q makes no number in %s", line, d)
		}
		if len(ops) == 3 && ops[1] == "zero" {
			x = 0
		}
		if x = step(t, name, x, v); d == "zero" {
			x = 0
		}
	}
	return x
}
