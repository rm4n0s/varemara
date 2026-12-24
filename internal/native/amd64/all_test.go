package amd64

import (
	"bytes"
	"crypto/sha256"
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

	"github.com/rm4n0s/varemara/internal/hosttest"
	"github.com/rm4n0s/varemara/internal/obj"
)

// Every instruction that the encoder can write (Forms), against four tools that
// share nothing with it (SPEC §22.6): what GNU as and llvm-mc make of it, and
// what objdump and llvm-objdump read in the bytes.

// allForms returns the forms for a mode of the processor, their instructions, and
// the directive for that mode.
func allForms(bits32 bool) (mode string, list []ins, forms []Form) {
	if bits32 {
		return ".code32", instructionsOf(forms32()), forms32()
	}
	return ".code64", instructionsOf(forms64()), forms64()
}

// The forms of each mode, worked out once for all tests.
var (
	forms32 = sync.OnceValue(func() []Form { return Forms(true) })
	forms64 = sync.OnceValue(func() []Form { return Forms(false) })
)

// instructionsOf returns every instruction of the forms.
func instructionsOf(forms []Form) []ins {
	var list []ins
	for _, f := range forms {
		for _, ops := range f.Operands {
			list = append(list, ins{name: f.Mnemonic, ops: ops, bits32: f.Bits32})
		}
	}
	return list
}

// inModes runs the test for the 64-bit mode of the processor and for the 32-bit
// one.
func inModes(t *testing.T, test func(t *testing.T, bits32 bool)) {
	for name, bits32 := range map[string]bool{"64": false, "32": true} {
		t.Run(name, func(t *testing.T) { test(t, bits32) })
	}
}

// allGolden is the golden file with every form.
const allGolden = "testdata/all.golden"

// TestFormText: the text of an instruction is the one that the assembler reads, with
// the registers of an address by the names that the mode has for them.
// covers front: VR-1999
func TestFormText(t *testing.T) {
	ecx := GP{RCX, W32}
	for _, tt := range []struct {
		bits32 bool
		ops    []Operand
		want   string
	}{
		{false, []Operand{ecx, Ptr{W32, MemB(RCX, 1)}}, "mov ecx, dword [rcx + 1]"},
		{true, []Operand{ecx, Ptr{W32, MemB(RCX, 1)}}, "mov ecx, dword [ecx + 1]"},
		{true, []Operand{ecx, Ptr{0, MemB(RCX, 0)}}, "mov ecx, [ecx]"},
		{true, []Operand{ecx, Ptr{0, MemBI(RBX, RSI, 4, -8)}}, "mov ecx, [ebx + esi*4 - 8]"},
		{true, []Operand{ecx, Ptr{0, MemB(NoReg, -1)}}, "mov ecx, [4294967295]"},
		{true, []Operand{ecx, Ptr{0, MemSym(1, 2)}}, "mov ecx, [" + Sym(1).String() + " + 2]"},
		{true, nil, "mov"},
	} {
		if got := (Form{Mnemonic: "mov", Bits32: tt.bits32}).Text(tt.ops); got != tt.want {
			t.Errorf("32 bits %t: the text is %q, want %q", tt.bits32, got, tt.want)
		}
	}
}

// TestAllGolden compares every form with the golden file, which has a line for
// each: the form, the number of its instructions, the first one with its bytes,
// and a digest of the bytes of all of them and of the places that the linker fills
// in. So no byte can change unseen where none of the tools is installed. -update
// writes it, and its first lines name the versions of the tools, which must be
// there and are asked by the other tests of this file.
// covers front: VR-1999
func TestAllGolden(t *testing.T) {
	if testing.Short() {
		t.Skip("-short: working out all forms takes a while")
	}
	t.Parallel()
	var body strings.Builder
	for _, bits32 := range []bool{false, true} {
		mode, _, forms := allForms(bits32)
		body.WriteString(mode + "\n")
		for _, f := range forms {
			sum := sha256.New()
			first := ""
			for _, i := range instructionsOf([]Form{f}) {
				code, fixups := i.encode(t)
				if first == "" {
					first = strings.TrimRight(line(i, code, fixups), "\n")
				}
				_, _ = fmt.Fprintf(sum, "%s %x %v\n", i, code, fixups)
			}
			fmt.Fprintf(&body, "%-52s %4d %x  %s\n", strings.TrimSpace(f.Mnemonic+" "+f.Kinds), len(f.Operands), sum.Sum(nil)[:8], strings.Join(strings.Fields(first), " "))
		}
	}
	if *update {
		head := "# Every form of every instruction (TestAllGolden). The tools that agreed with the bytes:\n"
		for _, tool := range []string{"as", "objdump", "llvm-mc", "llvm-objdump"} {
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

// TestAllGNU compares every instruction with the bytes of GNU as: they are the
// same, all of them.
// covers front: VR-1998
func TestAllGNU(t *testing.T) {
	if testing.Short() {
		t.Skip("-short: the golden files have the bytes")
	}
	t.Parallel()
	inModes(t, func(t *testing.T, bits32 bool) {
		_, list, _ := allForms(bits32)
		against(t, list)
	})
}

// A pair is a choice between two encodings of one instruction that llvm-mc makes
// in another way than GNU as does. other returns the bytes of the other choice, or
// nil where the choice is not this one; encode gives the bytes of this encoder.
type pair struct {
	why   string
	other func(i ins, encode func(ins) []byte) []byte
}

// pairs are all the choices in which the two assemblers differ.
var pairs = []pair{
	{"a segment register and a general one of 16 bits: the prefix for 16 bits changes nothing that is seen in the 16 bits, and each of the two assemblers writes it in one direction", func(i ins, encode func(ins) []byte) []byte {
		if i.name != "mov" || !slices.ContainsFunc(i.ops, func(o Operand) bool { _, ok := o.(SReg); return ok }) {
			return nil
		}
		code := encode(i)
		if rest, ok := bytes.CutPrefix(code, []byte{0x66}); ok {
			return rest
		}
		return append([]byte{0x66}, code...)
	}},
	{"xchg of two registers does the same in both orders, and each of the two assemblers takes another one", func(i ins, encode func(ins) []byte) []byte {
		if i.name != "xchg" || len(i.ops) != 2 {
			return nil
		}
		return encode(ins{i.name, []Operand{i.ops[1], i.ops[0]}, i.bits32})
	}},
	{"an operation that gives the same for its two sources in both orders: llvm-mc exchanges them when that saves a byte of the VEX prefix, and as does so only when it is asked to optimize", func(i ins, encode func(ins) []byte) []byte {
		if !commutes[i.name] || len(i.ops) != 3 {
			return nil
		}
		return encode(ins{i.name, []Operand{i.ops[0], i.ops[2], i.ops[1]}, i.bits32})
	}},
}

// commutes has the operations of the last of the pairs.
var commutes = func() map[string]bool {
	set := map[string]bool{}
	for _, name := range strings.Fields(`vaddpd vaddps vandpd vandps vmulpd vmulps vorpd vorps vxorpd vxorps
		vpaddb vpaddw vpaddd vpaddq vpaddsb vpaddsw vpaddusb vpaddusw vpand vpor vpxor vpavgb vpavgw
		vpcmpeqb vpcmpeqw vpcmpeqd vpmaddwd vpmaxsw vpmaxub vpminsw vpminub vpmulhuw vpmulhw vpmullw vpmuludq vpsadbw`) {
		set[name] = true
	}
	return set
}()

// TestAllLLVM compares every instruction with the bytes of llvm-mc: they are the
// same, or those of one of the pairs. Each pair is needed.
// covers front: VR-1998 VR-3157
func TestAllLLVM(t *testing.T) {
	if testing.Short() {
		t.Skip("-short: the golden files have the bytes")
	}
	t.Parallel()
	mc, err := exec.LookPath("llvm-mc")
	if err != nil {
		t.Skip("llvm-mc is not installed: the encodings are not compared with it")
	}
	used := make([]int, len(pairs))
	inModes(t, func(t *testing.T, bits32 bool) {
		mode, all, _ := allForms(bits32)
		var list []ins
		var lines []string
		for _, i := range all {
			if len(i.ops) == 1 {
				if _, ok := i.ops[0].(Far); ok {
					continue // its syntax has no such jump; the disassemblers read it
				}
			}
			list, lines = append(list, i), append(lines, strings.Replace(i.gnu(), "ds:[", "[", 1)) // with it, it writes a prefix
		}
		bad, chosen := 0, 0
		for n, want := range assembleWith(t, mode, lines, mc, "-triple=x86_64", "-mattr=+avx2,+aes,+pclmul,+sha,+popcnt,+lzcnt,+bmi", "-filetype=obj") {
			code, fixups := list[n].encode(t)
			if bytes.Equal(code, want.code) && slices.Equal(fixups, want.fixups) {
				continue
			}
			known := false
			for p, x := range pairs {
				encode := func(i ins) []byte { code, _ := i.encode(t); return code }
				if bytes.Equal(x.other(list[n], encode), want.code) {
					known = true
					used[p]++
					chosen++
				}
			}
			if !known {
				if bad++; bad <= 20 {
					t.Errorf("%s\n got %x %v\nwant %x %v", list[n], code, fixups, want.code, want.fixups)
				}
			}
		}
		t.Logf("%d instructions, %d wrong, %d with another choice", len(list), bad, chosen)
	})
	for p, n := range used {
		if n == 0 && !t.Failed() {
			t.Errorf("no instruction needs the pair %q", pairs[p].why)
		}
	}
}

// A disassembler is one of the two tools that read the bytes back.
type disassembler struct {
	name string
	args []string
	in32 []string // for 32-bit code besides
}

var disassemblers = []disassembler{
	{"objdump", []string{"-d", "-w", "-M", "intel"}, []string{"-m", "i386"}},
	{"llvm-objdump", []string{"-d", "-M", "intel", "--mattr=+avx2,+aes,+pclmul,+sha,+popcnt,+lzcnt,+bmi"}, []string{"--triple=i386"}},
}

// find returns the path of the tool, and skips the test when it is not there. The
// objdump of a Mac is the one of LLVM under the other name: it is taken for that
// one, and GNU's is missing there.
func (d disassembler) find(t *testing.T) string {
	t.Helper()
	path, err := exec.LookPath(d.name)
	other, otherErr := exec.LookPath("objdump")
	isLLVM := false
	if otherErr == nil {
		version, err := exec.Command(other, "--version").Output()
		isLLVM = err == nil && strings.Contains(string(version), "LLVM version")
	}
	switch {
	case d.name == "objdump" && isLLVM:
		t.Skip("the objdump of this machine is the one of LLVM, and GNU's is not installed: the encodings are not read back with it")
	case d.name == "llvm-objdump" && err != nil && isLLVM:
		return other
	case err != nil:
		t.Skipf("%s is not installed: the encodings are not read back with it", d.name)
	}
	return path
}

// flags returns the flags of the tool for a mode of the processor.
func (d disassembler) flags(bits32 bool) []string {
	if bits32 {
		return slices.Concat(d.args, d.in32)
	}
	return d.args
}

// TestAllReadBack lets objdump and llvm-objdump read the bytes of every
// instruction, and compares the instruction and its operands with what was meant.
// covers front: VR-1998
func TestAllReadBack(t *testing.T) {
	if testing.Short() {
		t.Skip("-short: the golden files have the bytes")
	}
	t.Parallel()
	for _, tool := range disassemblers {
		t.Run(tool.name, func(t *testing.T) {
			path := tool.find(t)
			t.Parallel()
			inModes(t, func(t *testing.T, bits32 bool) {
				t.Parallel()
				_, list, _ := allForms(bits32)
				readBack(t, list, tool, path, bits32)
			})
		})
	}
}

// readBack writes the instructions into an object file and compares what the
// disassembler finds there.
func readBack(t *testing.T, list []ins, tool disassembler, path string, bits32 bool) {
	t.Helper()
	var code []byte
	at := map[uint64]int{} // the instructions by the places where they start
	for n, i := range list {
		at[uint64(len(code))] = n
		b, _ := i.encode(t)
		code = append(code, b...)
	}
	bad, read := 0, 0
	disassemble(t, code, path, tool.flags(bits32), func(offset uint64, text string) {
		n, ok := at[offset]
		if !ok {
			t.Fatalf("an instruction is read where none starts, at %#x: %s", offset, text)
		}
		read++
		if !sameMeaning(meaningOf(list[n].String(), list[n].bits32), meaningOf(text, list[n].bits32)) && !misread(tool, list[n]) {
			if bad++; bad <= 40 {
				b, _ := list[n].encode(t)
				t.Errorf("%s: %x is read as %s", list[n], b, text)
			}
		}
	})
	if read != len(list) {
		t.Errorf("%d instructions were read, of %d", read, len(list))
	}
	t.Logf("%d instructions, %d read as another one", read, bad)
}

// disassemble calls found for each instruction that the disassembler reads in the
// code, with the place where it starts.
func disassemble(t *testing.T, code []byte, path string, args []string, found func(offset uint64, text string)) {
	t.Helper()
	file := filepath.Join(t.TempDir(), "all.o")
	var out bytes.Buffer
	if err := obj.WriteObject(&out, &obj.Unit{Sections: []obj.UnitSection{{Name: ".text", Code: true, Align: 16, Data: code}}}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, out.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(path, append(slices.Clone(args), file)...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	text, err := cmd.Output()
	if err != nil {
		t.Fatalf("%s: %v\n%s", path, err, stderr.String())
	}
	before, start := "", uint64(0) // a prefix that stands on a line of its own
	for line := range strings.Lines(string(text)) {
		m := dumpLine.FindStringSubmatch(strings.TrimRight(line, "\n"))
		if m == nil {
			continue
		}
		offset, err := strconv.ParseUint(m[1], 16, 64)
		if err != nil {
			t.Fatal(err)
		}
		text := m[2]
		if text == "lock" || text == "rep" || text == "repz" {
			before, start = text+" ", offset
			continue
		}
		if before != "" {
			text, offset, before = before+text, start, ""
		}
		found(offset, text)
	}
}

// TestAllJumps has the short form of each jump, which Encode writes for a label
// that is near: here one that stands in front of the jump. The four tools agree
// with its bytes.
func TestAllJumps(t *testing.T) {
	var names []string
	for name, in := range instructions {
		if in.form == formJcc || name == "jmp" {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	inModes(t, func(t *testing.T, bits32 bool) {
		mode := ".code64"
		if bits32 {
			mode = ".code32"
		}
		var b Buf
		b.SetBits32(bits32)
		var lines []string
		for n, name := range names {
			here := b.NewLabel()
			b.Bind(here)
			if err := b.Encode(name, here); err != nil {
				t.Fatal(err)
			}
			lines = append(lines, fmt.Sprintf("%s line%d", name, n)) // the label of assembleWith
		}
		if b.Len() != 2*len(names) {
			t.Fatalf("%d jumps have %d bytes, want 2 for each", len(names), b.Len())
		}
		for _, name := range []string{"as", "llvm-mc"} {
			t.Run(name, func(t *testing.T) {
				command := []string{name, "-triple=x86_64", "-filetype=obj"}
				if name == "as" {
					command, _ = hosttest.X86As(t)
				} else if _, err := exec.LookPath(name); err != nil {
					t.Skipf("%s is not installed", name)
				}
				for n, want := range assembleWith(t, mode, lines, command...) {
					if got := b.Code[2*n : 2*n+2]; !bytes.Equal(got, want.code) {
						t.Errorf("%s: got %x, want %x", lines[n], got, want.code)
					}
				}
			})
		}
		for _, d := range disassemblers {
			t.Run(d.name, func(t *testing.T) {
				path := d.find(t)
				read := 0
				disassemble(t, b.Code, path, d.flags(bits32), func(offset uint64, text string) {
					read++
					m := meaningOf(text, bits32)
					fields := strings.Fields(text)
					target, err := strconv.ParseUint(strings.TrimPrefix(fields[1], "0x"), 16, 64)
					if want := meaningOf(names[offset/2]+" sym1", bits32); !sameMeaning(want, m) || err != nil || target != offset {
						t.Errorf("%s at %#x is read as %s", names[offset/2], offset, text)
					}
				})
				if read != len(names) {
					t.Errorf("%d jumps were read, of %d", read, len(names))
				}
			})
		}
	})
}

// misread has what a disassembler reads wrongly: objdump looks at the numbers 2
// and 3 behind pclmulqdq as if they were 16 and 17. The processor looks at the
// bits 0 and 4.
func misread(tool disassembler, i ins) bool {
	return tool.name == "objdump" && strings.HasSuffix(i.name, "pclmulqdq") && slices.Contains(i.ops, Operand(Imm(3)))
}

// dumpLine is a line of a disassembler: the offset, the bytes, the instruction.
var dumpLine = regexp.MustCompile(`^\s*([0-9a-f]+):\s+[0-9a-f]{2}(?: [0-9a-f]{2})*\s+(\S.*)$`)

// A meaning is an instruction as this encoder, objdump and llvm-objdump write it,
// taken apart: they differ in blanks, in the bases of numbers, in the order of the
// parts of an address and in some names.
type meaning struct {
	name string
	ops  []meant
}

// meant is an operand of a meaning: a register, a number, or memory.
type meant struct {
	reg    string
	number uint64
	mem    bool
	size   string // of the memory, "" when it is not said
	base   string
	index  string
	scale  string
}

// meaningOf reads the instruction.
func meaningOf(text string, bits32 bool) meaning {
	text, _, _ = strings.Cut(text, " #")
	text, _, _ = strings.Cut(text, " <")
	text = strings.ToLower(strings.Join(strings.Fields(text), " "))
	text = strings.NewReplacer("ptr ", "", "repz ", "rep ", "rex.w ", "").Replace(text)
	var m meaning
	m.name, text, _ = strings.Cut(text, " ")
	for m.name == "lock" || m.name == "rep" {
		var next string
		next, text, _ = strings.Cut(text, " ")
		m.name += " " + next
	}
	if unit, ok := map[string]string{"rep movs": "", "rep stos": ""}[m.name]; ok {
		size, _, _ := strings.Cut(text, " ")
		return meaning{name: m.name + unit + size[:1]}
	}
	if strings.HasPrefix(m.name, "rep ") {
		return meaning{name: m.name} // the operands are always the same
	}
	if text != "" {
		for _, o := range strings.Split(text, ",") {
			m.ops = append(m.ops, meantBy(strings.TrimSpace(o)))
		}
	}
	m.settle(bits32)
	return m
}

var memoryText = regexp.MustCompile(`^(?:(byte|word|dword|qword|xmmword|ymmword|fword|tbyte) )?(?:[c-g]s:)?(?:\[(.*)\]|(0x[0-9a-f]+))$`)

// meantBy reads one operand.
func meantBy(text string) meant {
	if v, ok := numberOf(text); ok {
		return meant{number: v}
	}
	m := memoryText.FindStringSubmatch(text)
	if m == nil {
		return meant{reg: text}
	}
	o := meant{mem: true, size: m[1]}
	symbol := false
	for _, part := range addressPart.FindAllStringSubmatch(strings.ReplaceAll(m[2]+m[3], " ", ""), -1) {
		sign, x := part[1], part[2]
		x = strings.TrimPrefix(x, "rel")
		a, b, isIndex := strings.Cut(x, "*")
		if v, ok := numberOf(a); ok && isIndex { // "4*rax"
			a, b = b, strconv.FormatUint(v, 10)
		}
		v, isNumber := numberOf(x)
		switch {
		case strings.HasPrefix(x, "sym"):
			symbol = true
			if strings.HasPrefix(part[2], "rel") {
				o.base = "rip"
			}
		case isNumber && sign == "-":
			o.number -= v
		case isNumber:
			o.number += v
		case a == "riz" || a == "eiz": // no index
		case isIndex:
			o.index, o.scale = a, b
		case o.base == "":
			o.base = a
		default:
			o.index, o.scale = a, "1"
		}
	}
	if symbol {
		o.number = 0 // the linker fills it in: the bytes have nothing
	}
	o.number = uint64(uint32(o.number))
	return o
}

var addressPart = regexp.MustCompile(`([+-]?)([^+-]+)`)

func numberOf(text string) (uint64, bool) {
	digits, negative := strings.CutPrefix(text, "-")
	v, err := strconv.ParseUint(digits, 0, 64)
	if negative {
		v = -v
	}
	return v, err == nil
}

// settle writes the instruction in one of the ways in which it can be written.
func (m *meaning) settle(bits32 bool) {
	for _, before := range []string{"cmov", "set", "j"} {
		if c, ok := conditions[strings.TrimPrefix(m.name, before)]; ok && strings.HasPrefix(m.name, before) {
			m.name = fmt.Sprintf("%s-condition-%d", before, c)
		}
	}
	if name, ok := otherNames[m.name]; ok {
		m.name = name
	}
	switch {
	case m.name == "int3":
		m.name, m.ops = "int", []meant{{number: 3}}
	case m.name == "ltr" && !m.ops[0].mem:
		m.ops[0].reg = low16(m.ops[0].reg)
	case m.name == "mov" && segment[m.ops[0].reg]:
		// The processor reads 16 bits of the register, whichever it is called.
		m.ops[1].reg = low16(m.ops[1].reg)
	case m.name == "jmp" && len(m.ops) == 2: // "ljmp 8, 0"
		m.ops = []meant{{number: m.ops[0].number & 0xffff}, {reg: "a target"}}
	case m.name == "jmp" && strings.Contains(m.ops[0].reg, ":"): // "jmp 8:0"
		part, _, _ := strings.Cut(m.ops[0].reg, ":")
		n, _ := numberOf(part)
		m.ops = []meant{{number: n}, {reg: "a target"}}
	}
	// The names for some numbers behind a comparison, and behind pclmulqdq.
	if c := comparison.FindStringSubmatch(m.name); c != nil {
		if n := slices.Index(comparisons, c[2]); n >= 0 {
			m.name = c[1] + "cmp" + c[3]
			m.ops = append(m.ops, meant{number: uint64(n)})
		}
	}
	if c := product.FindStringSubmatch(m.name); c != nil {
		n := uint64(0)
		if c[2] == "h" {
			n |= 1
		}
		if c[3] == "h" {
			n |= 16
		}
		m.name = c[1] + "pclmulqdq"
		m.ops = append(m.ops, meant{number: n})
	}
	last := len(m.ops) - 1
	if implicitX0[m.name] && last == 2 && m.ops[last].reg == "xmm0" {
		m.ops = m.ops[:last]
		last--
	}
	if shifts[m.name] && last == 0 { // by 1
		m.ops = append(m.ops, meant{number: 1})
		last++
	}
	if m.name == "imul" && last == 1 && m.ops[1].isNumber() {
		m.ops = []meant{m.ops[0], m.ops[0], m.ops[1]}
		last++
	}
	if m.name == "call" || m.name[0] == 'j' && last == 0 {
		for i := range m.ops { // the distance is in the bytes, the target is not
			if name := m.ops[i].reg; m.ops[i].isNumber() || strings.HasPrefix(name, "sym") {
				m.ops[i] = meant{reg: "a target"}
			}
		}
	}
	for i := range m.ops {
		if strings.HasPrefix(m.ops[i].reg, "sym") {
			m.ops[i] = meant{} // an address, which the linker fills in
		}
	}
	// Of a number there are as many bits as the operation has, or eight.
	bits := 64
	if bits32 {
		bits = 32
	}
	if last >= 0 {
		if n := sizeOf(m.ops[0]); n != 0 {
			bits = n
		}
	}
	if shifts[m.name] || last == 0 && m.name == "int" || m.name == "out" {
		bits = 8
	}
	for i := range m.ops {
		if m.ops[i].isNumber() && bits < 64 {
			m.ops[i].number &= 1<<bits - 1
		}
	}
	// Either operand may come first.
	if strings.HasSuffix(m.name, "xchg") && last == 1 && !strings.HasSuffix(m.name, "cmpxchg") || m.name == "test" && last == 1 && !m.ops[1].isNumber() {
		slices.SortFunc(m.ops, func(a, b meant) int { return strings.Compare(a.reg, b.reg) })
	}
}

func (o meant) isNumber() bool { return !o.mem && o.reg == "" }

// sizeOf returns the bits of an operand, 0 when they are not known. A vector
// counts as 8: the number behind it has as many.
func sizeOf(o meant) int {
	if o.mem {
		return map[string]int{"byte": 8, "word": 16, "dword": 32, "qword": 64}[o.size]
	}
	if strings.HasPrefix(o.reg, "xmm") || strings.HasPrefix(o.reg, "ymm") {
		return 8
	}
	if r, ok := LookupReg(o.reg); ok {
		if g, ok := r.(GP); ok {
			return int(g.Width) * 8
		}
	}
	return 0
}

// low16 returns the name of the lower 16 bits of a register.
func low16(name string) string {
	if r, ok := LookupReg(name); ok {
		if g, ok := r.(GP); ok {
			return GP{g.Reg, W16}.String()
		}
	}
	return name
}

var (
	otherNames = map[string]string{"movabs": "mov", "lgdtd": "lgdt", "lidtd": "lidt", "ljmp": "jmp", "popf": "popfq", "pushf": "pushfq"}
	segment    = map[string]bool{"es": true, "ss": true, "ds": true, "fs": true, "gs": true}

	comparisons = strings.Fields(`eq lt le unord neq nlt nle ord eq_uq nge ngt false neq_oq ge gt true
		eq_os lt_oq le_oq unord_s neq_us nlt_uq nle_uq ord_s eq_us nge_uq ngt_uq false_os neq_os ge_oq gt_oq true_us`)
	comparison = regexp.MustCompile(`^(v?)cmp([a-z_]+?)([ps][sd])$`)
	product    = regexp.MustCompile(`^(v?)pclmul([lh])q([lh])qdq$`)
	implicitX0 = map[string]bool{"pblendvb": true, "blendvps": true, "blendvpd": true, "sha256rnds2": true}
	shifts     = map[string]bool{"rol": true, "ror": true, "shl": true, "shr": true, "sar": true}
)

// sameMeaning compares an instruction of this encoder with what a disassembler
// read. A size of memory that one of them does not say is as the other says it.
func sameMeaning(want, got meaning) bool {
	if want.name != got.name || len(want.ops) != len(got.ops) {
		return false
	}
	for i, w := range want.ops {
		g := got.ops[i]
		if w.size == "" || g.size == "" {
			w.size, g.size = "", ""
		}
		if w != g {
			return false
		}
	}
	return true
}

// TestMeanings checks the comparison itself: what it takes for the same
// instruction in two ways of writing, and that it sees each kind of difference.
func TestMeanings(t *testing.T) {
	const ours = "mov dword [rcx + rdx*4 + 8], 5"
	for _, tt := range []struct {
		ours, read string
		bits32     bool
		same       bool
	}{
		{ours, "mov    DWORD PTR [rcx+rdx*4+0x8],0x5", false, true},
		{ours, "mov\tdword ptr [rcx + 4*rdx + 0x8], 0x5", false, true},
		{ours, "mov    DWORD PTR [rbx+rdx*4+0x8],0x5", false, false},
		{ours, "mov    DWORD PTR [rcx+rsi*4+0x8],0x5", false, false},
		{ours, "mov    DWORD PTR [rcx+rdx*8+0x8],0x5", false, false},
		{ours, "mov    DWORD PTR [rcx+rdx*4-0x8],0x5", false, false},
		{ours, "mov    DWORD PTR [rcx+0x8],0x5", false, false},
		{ours, "mov    QWORD PTR [rcx+rdx*4+0x8],0x5", false, false},
		{ours, "mov    DWORD PTR [rcx+rdx*4+0x8],0x6", false, false},
		{ours, "add    DWORD PTR [rcx+rdx*4+0x8],0x5", false, false},
		{ours, "mov    DWORD PTR [rcx+rdx*4+0x8],eax", false, false},
		{"add cl, 255", "add    cl,0xff", false, true},
		{"add cl, -1", "add    cl,0xff", false, true},
		{"add rcx, -1", "add    rcx,0xffffffffffffffff", false, true},
		{"add rcx, -1", "add    rcx,0xffffffff", false, false},
		{"add ecx, edx", "add    edx,ecx", false, false},
		{"xchg ecx, edx", "xchg   edx,ecx", false, true},
		{"cmovnae rax, rcx", "cmovb  rax,rcx", false, true},
		{"cmovnae rax, rcx", "cmovae rax,rcx", false, false},
		{"lea rax, [rel sym1 - 12]", "lea    rax,[rip+0x0]        # 0x7", false, true},
		{"lea rax, [4096]", "lea    rax,ds:0x1000", false, true},
		{"mov ecx, [sym1 + eax + 4]", "mov    ecx,DWORD PTR [eax+0x0]", true, true},
		{"cmpps xmm1, xmm2, 2", "cmpleps xmm1,xmm2", false, true},
		{"cmpps xmm1, xmm2, 2", "cmpltps xmm1,xmm2", false, false},
		{"pclmulqdq xmm1, xmm2, 1", "pclmulhqlqdq xmm1,xmm2", false, true},
		{"pclmulqdq xmm1, xmm2, 16", "pclmulhqlqdq xmm1,xmm2", false, false},
		{"shl rax, 1", "shl\trax", false, true},
		{"rep movsq", "rep movs QWORD PTR es:[rdi],QWORD PTR ds:[rsi]", false, true},
		{"rep movsq", "rep movs DWORD PTR es:[rdi],DWORD PTR ds:[rsi]", false, false},
		{"mov ds, ax", "mov    ds,eax", false, true},
		{"mov ds, ax", "mov    ds,ecx", false, false},
	} {
		if got := sameMeaning(meaningOf(tt.ours, tt.bits32), meaningOf(tt.read, tt.bits32)); got != tt.same {
			t.Errorf("%q and %q: the same %v, want %v", tt.ours, tt.read, got, tt.same)
		}
	}
}
