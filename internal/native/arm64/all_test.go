package arm64

import (
	"bytes"
	"crypto/sha256"
	"debug/elf"
	"encoding/binary"
	"flag"
	"fmt"
	"maps"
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

// Every instruction that the encoder can write (Forms), against tools that share
// nothing with it (SPEC §22.6): what GNU as and llvm-mc make of it, and what
// objdump and llvm-objdump read in the bytes.

var update = flag.Bool("update", false, "write testdata/all.golden again")

// gnu is what stands in front of the names of the tools of GNU for arm64.
const gnu = "aarch64-linux-gnu-"

// Ask Apple's assembler for ELF so all three read the same relocation syntax.
var (
	commandApple = []string{"xcrun", "as", "-target", "aarch64-linux-gnu", "-march=armv8-a+crypto"}
	commandAs    = []string{gnu + "as", "-march=armv8-a+crypto"}
	commandMC    = []string{"llvm-mc", "--triple=aarch64", "-mattr=+aes,+sha2", "-filetype=obj"}
)

// ins is one instruction as Encode takes it.
type ins struct {
	name string
	ops  []Operand
}

func in(name string, ops ...Operand) ins { return ins{name, ops} }

// String returns the instruction as the assembler of Varemara reads it.
func (i ins) String() string { return Text(i.name, i.ops) }

// encode returns the instruction and its fixups.
func (i ins) encode(t *testing.T) (uint32, []Fixup) {
	t.Helper()
	var b Buf
	if err := b.Encode(i.name, i.ops...); err != nil {
		t.Fatalf("%s: %v", i, err)
	}
	if b.Len() != 4 {
		t.Fatalf("%s: %d bytes", i, b.Len())
	}
	return binary.LittleEndian.Uint32(b.Code), b.Fixups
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

// assembled is what an assembler made of one instruction.
type assembled struct {
	code   uint32
	fixups []Fixup // with the number of sym<n> as the symbol
}

// relocations has the kinds of fixups by the types of the format.
var relocations = map[elf.R_AARCH64]FixKind{
	elf.R_AARCH64_ABS64: Abs64, elf.R_AARCH64_ABS32: Abs32,
	elf.R_AARCH64_CALL26: Call26, elf.R_AARCH64_JUMP26: Jump26,
	elf.R_AARCH64_ADR_PREL_PG_HI21: Page21, elf.R_AARCH64_ADD_ABS_LO12_NC: Add12,
	elf.R_AARCH64_LDST8_ABS_LO12_NC: Mem8, elf.R_AARCH64_LDST16_ABS_LO12_NC: Mem16, elf.R_AARCH64_LDST32_ABS_LO12_NC: Mem32,
	elf.R_AARCH64_LDST64_ABS_LO12_NC: Mem64, elf.R_AARCH64_LDST128_ABS_LO12_NC: Mem128,
}

// assemble runs an assembler on the lines, each of which is one instruction or a
// label, and returns what became of each instruction.
func assemble(t *testing.T, lines []string, command ...string) []assembled {
	t.Helper()
	command = slices.Clone(command)
	command[0] = need(t, command[0])
	dir := t.TempDir()
	in, out := filepath.Join(dir, "a.s"), filepath.Join(dir, "a.o")
	if err := os.WriteFile(in, []byte(".text\n"+strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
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
	defer func() { _ = f.Close() }()
	text, err := f.Section(".text").Data()
	if err != nil {
		t.Fatal(err)
	}
	res := make([]assembled, len(text)/4)
	for i := range res {
		res[i].code = binary.LittleEndian.Uint32(text[4*i:])
	}
	if f.Section(".rela.text") == nil {
		return res
	}
	syms, err := f.Symbols()
	if err != nil {
		t.Fatal(err)
	}
	rela, err := f.Section(".rela.text").Data()
	if err != nil {
		t.Fatal(err)
	}
	for ; len(rela) >= 24; rela = rela[24:] {
		at, info := f.ByteOrder.Uint64(rela), f.ByteOrder.Uint64(rela[8:])
		fix := Fixup{Addend: int64(f.ByteOrder.Uint64(rela[16:]))}
		name := syms[info>>32-1].Name
		if _, err := fmt.Sscanf(name, "sym%d", &fix.Sym); err != nil {
			t.Fatalf("a relocation of %s", name)
		}
		known := false
		if fix.Kind, known = relocations[elf.R_AARCH64(info&0xffffffff)]; !known {
			t.Fatalf("a relocation of the type %v", elf.R_AARCH64(info&0xffffffff))
		}
		res[at/4].fixups = append(res[at/4].fixups, fix)
	}
	return res
}

// against compares every instruction with what the assembler makes of it.
func against(t *testing.T, command ...string) {
	list := instructionsOf(forms())
	lines := make([]string, len(list))
	for n, i := range list {
		lines[n] = i.String()
	}
	got := assemble(t, lines, command...)
	if len(got) != len(list) {
		t.Fatalf("%d instructions, want %d", len(got), len(list))
	}
	bad := 0
	for n, want := range got {
		code, fixups := list[n].encode(t)
		if code != want.code || !slices.Equal(fixups, want.fixups) {
			if bad++; bad <= 20 {
				t.Errorf("%s\n got %08x %v\nwant %08x %v", list[n], code, fixups, want.code, want.fixups)
			}
		}
	}
	t.Logf("%d instructions, %d wrong", len(list), bad)
}

// TestAllGNU compares every instruction with the bytes of GNU as.
// covers front: VR-3317
func TestAllGNU(t *testing.T) { against(t, commandAs...) }

// TestAllLLVM compares every instruction with the bytes of llvm-mc.
// covers front: VR-3317
func TestAllLLVM(t *testing.T) { against(t, commandMC...) }

// TestAllApple compares every instruction and fixup with Apple's assembler.
// covers front: VR-3317
func TestAllApple(t *testing.T) { against(t, commandApple...) }

// allGolden is the golden file with every form.
const allGolden = "testdata/all.golden"

// TestAllGolden compares every form with the golden file, which has a line for
// each: the form, the number of its instructions, the first one with its bits,
// and a digest of all of them. So no bit can change unseen where none of the
// tools is installed. -update writes it.
// covers front: VR-3317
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
		head := "# Every form of every instruction of arm64 (TestAllGolden). The tools that agreed with the bits:\n"
		for _, tool := range []string{gnu + "as", gnu + "objdump", "llvm-mc", "llvm-objdump"} {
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
		if !seen[name] && !strings.HasPrefix(name, "b.") {
			t.Errorf("%s has no form in the list", name)
		}
	}
}

// jumps are the instructions with the distance to a label, with the number of bits
// that they have for it and the bytes that one of the distance is.
var jumps = []struct {
	name string
	ops  []Operand
	bits uint
	unit int64
}{
	{"b", nil, 26, 4}, {"bl", nil, 26, 4},
	{"cbz", []Operand{GP{X9, W64}}, 19, 4}, {"cbz", []Operand{GP{XZR, W32}}, 19, 4},
	{"cbnz", []Operand{GP{X30, W64}}, 19, 4}, {"cbnz", []Operand{GP{X1, W32}}, 19, 4},
	{"tbz", []Operand{GP{X2, W64}, Imm(63)}, 14, 4}, {"tbz", []Operand{GP{X2, W32}, Imm(31)}, 14, 4},
	{"tbnz", []Operand{GP{X2, W64}, Imm(32)}, 14, 4}, {"tbnz", []Operand{GP{X2, W64}, Imm(0)}, 14, 4},
	{"adr", []Operand{GP{X3, W64}}, 21, 1},
	{"ldr", []Operand{GP{X4, W32}}, 19, 4}, {"ldr", []Operand{GP{X4, W64}}, 19, 4}, {"ldrsw", []Operand{GP{X4, W64}}, 19, 4},
	{"ldr", []Operand{FReg{5, W32}}, 19, 4}, {"ldr", []Operand{FReg{5, W64}}, 19, 4}, {"ldr", []Operand{FReg{5, W128}}, 19, 4},
	{"b.eq", nil, 19, 4}, {"b.al", nil, 19, 4},
}

// TestAllJumps has every instruction with a label, backwards and forwards, and
// each condition: the two assemblers agree with the bits.
func TestAllJumps(t *testing.T) {
	list := slices.Clone(jumps)
	for _, name := range slices.Sorted(maps.Keys(conditions)) {
		list = append(list, list[0])
		list[len(list)-1].name = "b." + name
	}
	var b Buf
	before, behind := b.NewLabel(), b.NewLabel()
	lines := []string{"before:"}
	b.Bind(before)
	for _, to := range []Label{before, behind} {
		name := map[Label]string{before: "before", behind: "behind"}[to]
		for _, j := range list {
			if err := b.Encode(j.name, append(slices.Clone(j.ops), to)...); err != nil {
				t.Fatal(err)
			}
			text := Text(j.name, append(slices.Clone(j.ops), to))
			lines = append(lines, strings.Replace(text, to.String(), name, 1))
		}
	}
	b.Bind(behind)
	lines = append(lines, "behind:")
	if err := b.FinishLabels(); err != nil {
		t.Fatal(err)
	}
	for _, command := range [][]string{commandAs, commandMC, commandApple} {
		t.Run(command[0], func(t *testing.T) {
			words := assemble(t, lines, command...)
			if len(words)*4 != len(b.Code) {
				t.Fatalf("%d instructions, want %d", len(words), len(b.Code)/4)
			}
			for n, want := range words {
				if got := binary.LittleEndian.Uint32(b.Code[4*n:]); got != want.code || want.fixups != nil {
					t.Errorf("%s: got %08x, want %08x %v", lines[n+1], got, want.code, want.fixups)
				}
			}
		})
	}
}

// TestAllReadBack lets objdump and llvm-objdump read the bits of every
// instruction, and compares the instruction and its operands with what was meant.
// covers front: VR-3317
func TestAllReadBack(t *testing.T) {
	list := instructionsOf(forms())
	var code []byte
	for _, i := range list {
		word, _ := i.encode(t)
		code = binary.LittleEndian.AppendUint32(code, word)
	}
	for _, command := range [][]string{{gnu + "objdump", "-d", "-z"}, {"llvm-objdump", "-d", "-z", "--mattr=+aes,+sha2"}} {
		t.Run(command[0], func(t *testing.T) {
			t.Parallel()
			path := need(t, command[0])
			file := filepath.Join(t.TempDir(), "all.o")
			writeText(t, file, code)
			out, err := exec.Command(path, append(command[1:], file)...).Output()
			if err != nil {
				t.Fatal(err)
			}
			read, bad := 0, 0
			for line := range strings.Lines(string(out)) {
				m := dumpLine.FindStringSubmatch(strings.TrimRight(line, "\n"))
				if m == nil {
					continue
				}
				i := list[read]
				read++
				if want, got := meaning(i.String()), meaning(m[2]); want != got {
					if bad++; bad <= 10 {
						t.Errorf("%s: %s is read as %s\nwant %s\n got %s", i, m[1], m[2], want, got)
					}
				}
			}
			if read != len(list) {
				t.Errorf("%d instructions were read, of %d", read, len(list))
			}
			t.Logf("%d instructions, %d read as another one", read, bad)
		})
	}
}

// writeText writes an object file for arm64 with the code. The writer of this
// repository makes them for this processor from the next step on, so an assembler
// does it here.
func writeText(t *testing.T, file string, code []byte) {
	t.Helper()
	var src bytes.Buffer
	src.WriteString(".text\n")
	for ; len(code) > 0; code = code[4:] {
		fmt.Fprintf(&src, ".inst 0x%08x\n", binary.LittleEndian.Uint32(code))
	}
	cmd := exec.Command(need(t, "llvm-mc"), "--triple=aarch64", "-filetype=obj", "-o", file)
	cmd.Stdin = &src
	if msg, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%.2000s", err, msg)
	}
}

// dumpLine is a line of a disassembler: the offset, the bits, the instruction.
var dumpLine = regexp.MustCompile(`^\s*[0-9a-f]+:\s+([0-9a-f]{8})\s+(\S.*)$`)

// meaning writes an instruction of the encoder or of a disassembler in one of the
// ways in which it can be written: many instructions have a second name, which the
// disassemblers prefer in some cases and the encoder has in others.
func meaning(text string) string {
	text, _, _ = strings.Cut(text, "//")
	text, _, _ = strings.Cut(text, " <")
	text = strings.ToLower(strings.TrimSpace(strings.ReplaceAll(text, "\t", " ")))
	name, rest, _ := strings.Cut(text, " ")
	if vectorText.MatchString(rest) {
		return meaningOfVector(name, rest)
	}
	var ops []string
	depth, part := 0, ""
	for _, c := range rest + "," {
		switch c {
		case '[':
			depth++
		case ']':
			depth--
		}
		if c == ',' && depth == 0 {
			ops = append(ops, strings.TrimSpace(part))
			part = ""
			continue
		}
		part += string(c)
	}
	if rest == "" {
		ops = nil
	}
	wide := false // the instruction has 64 bits
	for i, o := range ops {
		ops[i] = plain(o)
	}
	if len(ops) > 0 {
		wide = ops[0][0] == 'x' || ops[0] == "sp"
	}
	size, zero := 32, "wzr"
	if wide {
		size, zero = 64, "xzr"
	}
	number := func(i int) int {
		v, err := strconv.ParseInt(ops[i], 0, 64)
		if err != nil {
			return -1 << 40
		}
		return int(v)
	}
	isNumber := func(i int) bool {
		if i >= len(ops) {
			return false
		}
		_, ok := numberOf(ops[i])
		return ok
	}
	insert := func(at int, s ...string) { ops = slices.Insert(ops, at, s...) }
	field := func(op string, from, to int) { name, ops = op, append(ops[:2:2], strconv.Itoa(from), strconv.Itoa(to)) }

	// Shifts by nothing, and a number with its shift.
	if n := len(ops) - 1; n >= 1 {
		if shift, ok := strings.CutPrefix(ops[n], "lsl "); ok {
			by, _ := strconv.Atoi(shift)
			if v, isNumber := numberOf(ops[n-1]); isNumber && name != "movk" {
				ops[n-1] = strconv.FormatUint(v<<by, 10)
				ops = ops[:n]
			} else if by == 0 && name != "movk" && !slices.Contains(ops, "sp") && !slices.Contains(ops, "wsp") {
				ops = ops[:n]
			}
		}
	}
	if name == "movk" && len(ops) == 2 {
		insert(2, "lsl 0")
	}
	for i, o := range ops {
		if strings.HasPrefix(o, "sym") || strings.HasPrefix(o, ":lo12:") || name == "adrp" && i == 1 || (name == "b" || name == "bl") && i == 0 {
			ops[i] = "a place" // the linker fills it in: the bits have nothing
			if name == "add" {
				ops[i] = "0"
			}
		}
	}
	switch name {
	case "cmp":
		name = "subs"
		wide = ops[0][0] == 'x' || ops[0] == "sp"
		insert(0, zero)
	case "cmn":
		name = "adds"
		insert(0, zero)
	case "neg", "negs":
		name = map[string]string{"neg": "sub", "negs": "subs"}[name]
		insert(1, zero)
	case "ngc", "ngcs":
		name = map[string]string{"ngc": "sbc", "ngcs": "sbcs"}[name]
		insert(1, zero)
	case "tst":
		name = "ands"
		insert(0, zero)
	case "mvn":
		name = "orn"
		insert(1, zero)
	case "mul":
		name = "madd"
		insert(3, zero)
	case "mneg":
		name = "msub"
		insert(3, zero)
	case "cset", "csetm":
		name = map[string]string{"cset": "csinc", "csetm": "csinv"}[name]
		ops = []string{ops[0], zero, zero, opposite(ops[1])}
	case "cinc", "cinv", "cneg":
		name = map[string]string{"cinc": "csinc", "cinv": "csinv", "cneg": "csneg"}[name]
		ops = []string{ops[0], ops[1], ops[1], opposite(ops[2])}
	case "lsl", "lsr", "asr", "ror":
		if !isNumber(2) {
			break
		}
		switch n := number(2); name {
		case "lsl":
			field("ubfm", (size-n)%size, size-1-n)
		case "lsr":
			field("ubfm", n, size-1)
		case "asr":
			field("sbfm", n, size-1)
		case "ror":
			name = "extr"
			insert(2, ops[1])
		}
	case "ubfx", "sbfx", "bfxil":
		field(map[string]string{"ubfx": "ubfm", "sbfx": "sbfm", "bfxil": "bfm"}[name], number(2), number(2)+number(3)-1)
	case "ubfiz", "sbfiz", "bfi":
		field(map[string]string{"ubfiz": "ubfm", "sbfiz": "sbfm", "bfi": "bfm"}[name], (size-number(2))%size, number(3)-1)
	case "bfc":
		ops = []string{ops[0], zero, ops[1], ops[2]}
		field("bfm", (size-number(2))%size, number(3)-1)
	case "uxtb", "uxth", "sxtb", "sxth", "sxtw":
		last := map[byte]int{'b': 7, 'h': 15, 'w': 31}[name[3]]
		ops[1] = ops[0][:1] + ops[1][1:]
		field(map[byte]string{'u': "ubfm", 's': "sbfm"}[name[0]], 0, last)
	case "ret":
		if len(ops) == 0 {
			ops = []string{"x30"}
		}
	case "movz":
		name = "mov"
	case "movn":
		name = "mov"
		v, _ := numberOf(ops[1])
		ops[1] = strconv.FormatUint(^v, 10)
	case "orr":
		if v, ok := numberOf(ops[len(ops)-1]); ok && ops[1] == zero {
			name, ops = "mov", []string{ops[0], strconv.FormatUint(v, 10)}
		}
	case "add", "sub":
		if len(ops) == 3 && ops[2] == "0" && (strings.HasSuffix(ops[0]+ops[1], "sp") || strings.HasSuffix(ops[0], "sp")) && name == "add" {
			name, ops = "mov", ops[:2]
		}
	}
	if name == "mov" && len(ops) == 2 {
		if v, ok := numberOf(ops[1]); ok {
			if !wide {
				v = uint64(uint32(v))
			}
			ops[1] = strconv.FormatUint(v, 10)
		} else if !strings.HasSuffix(ops[0], "sp") && !strings.HasSuffix(ops[1], "sp") {
			name = "orr"
			insert(1, zero)
		}
	}
	if last := len(ops) - 1; last >= 0 {
		// A subtraction of -1 is an addition of 1. A number of 32 bits has no
		// more of them, and an address with a distance may have two names.
		if v, ok := numberOf(ops[last]); ok && int64(v) < 0 && (name == "add" || name == "sub" || name == "adds" || name == "subs") {
			name = map[string]string{"add": "sub", "sub": "add", "adds": "subs", "subs": "adds"}[name]
			ops[last] = strconv.FormatUint(-v, 10)
		} else if ok && !wide && !strings.HasPrefix(ops[0], "[") {
			ops[last] = strconv.FormatUint(uint64(uint32(v)), 10)
		}
		// Beside sp an extension of all bits is a shift.
		full, isSP := "uxtx", strings.Contains(strings.Join(ops, " ")+" ", "sp ")
		if !wide {
			full = "uxtw"
		}
		if n := strings.TrimPrefix(ops[last], full); n != ops[last] && isSP {
			ops[last] = "lsl" + n
		}
		if isSP && (ops[last] == "lsl" || ops[last] == "lsl 0") {
			ops = ops[:last]
		}
	}
	name = strings.NewReplacer("ldur", "ldr", "stur", "str", "b.cs", "b.hs", "b.cc", "b.lo").Replace(name)
	return name + " " + strings.Join(ops, ", ")
}

// vectorText finds the operands of an instruction for vectors.
var (
	vectorText = regexp.MustCompile(`\bv\d+\.`)
	listText   = regexp.MustCompile(`\{ *v(\d+)\.16b(?:[-, ]+v(\d+)\.16b)? *\}`)
	hexText    = regexp.MustCompile(`#?(0x[0-9a-f]+)`)
)

// meaningOfVector is meaning for an instruction for vectors.
func meaningOfVector(name, rest string) string {
	rest = listText.ReplaceAllStringFunc(rest, func(list string) string {
		return strings.NewReplacer("{", "<", "}", ">", "-", "+", ",", "+", " ", "").Replace(list)
	})
	rest = hexText.ReplaceAllStringFunc(rest, func(n string) string {
		v, _ := numberOf(strings.TrimPrefix(n, "#"))
		return strconv.FormatUint(v, 10)
	})
	ops := strings.Split(strings.ReplaceAll(rest, "#", ""), ",")
	for i := range ops {
		ops[i] = strings.TrimSpace(ops[i])
	}
	switch name {
	case "not":
		name = "mvn"
	case "sxtl", "sxtl2", "uxtl", "uxtl2": // a shift by nothing
		name = map[byte]string{'s': "sshll", 'u': "ushll"}[name[0]] + name[4:]
		ops = append(ops, "0")
	case "mov":
		switch {
		case strings.HasSuffix(ops[0], ".16b"):
			name, ops = "orr", append(ops, ops[1])
		case ops[0][0] == 'v':
			name = "ins"
		default:
			name = "umov"
		}
	}
	return name + " " + strings.Join(ops, ", ")
}

var numberText = regexp.MustCompile(`#?(-?(?:0x[0-9a-f]+|\d+(?:\.\d+)?(?:e[+-]?\d+)?))`)

// plain writes an operand without the signs that may be left out, and its numbers
// in base 10.
func plain(o string) string {
	if o == "cs" || o == "cc" {
		return map[string]string{"cs": "hs", "cc": "lo"}[o]
	}
	if m := memoryText.FindStringSubmatch(o); m != nil {
		var parts []string
		for _, p := range strings.Split(m[1], ",") {
			p = plain(strings.TrimSpace(p))
			if p != "0" && p != "lsl 0" && !strings.HasPrefix(p, ":lo12:") {
				parts = append(parts, p)
			}
		}
		if m[2] == "!" && len(parts) == 1 {
			parts = append(parts, "0")
		}
		return "[" + strings.Join(parts, ", ") + "]" + m[2]
	}
	if m := numberText.FindStringSubmatchIndex(o); m != nil && m[1] == len(o) && (m[0] == 0 || o[m[0]] == '#') {
		text := o[m[2]:m[3]]
		if v, ok := numberOf(text); ok {
			text = strconv.FormatInt(int64(v), 10)
			if m[0] == 0 {
				text = strconv.FormatUint(v, 10)
			}
		} else if f, err := strconv.ParseFloat(text, 64); err == nil {
			text = "float " + strconv.FormatFloat(f, 'g', -1, 64)
		}
		return o[:m[0]] + text
	}
	return o
}

var memoryText = regexp.MustCompile(`^\[(.*)\](!?)$`)

func numberOf(text string) (uint64, bool) {
	digits, negative := strings.CutPrefix(text, "-")
	v, err := strconv.ParseUint(digits, 0, 64)
	if negative {
		v = -v
	}
	return v, err == nil
}

// opposite returns the name of the opposite condition.
func opposite(name string) string { return conditions[name].Not().String() }

// TestMeanings checks the comparison itself: what it takes for the same
// instruction in two ways of writing, and that it sees each kind of difference.
func TestMeanings(t *testing.T) {
	for _, tt := range []struct {
		ours, read string
		same       bool
	}{
		{"add x1, x2, #4096", "add	x1, x2, #0x1, lsl #12", true},
		{"add x1, x2, #4096", "add	x1, x2, #0x1", false},
		{"add x1, x2, #-1", "sub	x1, x2, #0x1", true},
		{"add x1, x2, #-1", "add	x1, x2, #0x1", false},
		{"add x1, x2, x3", "add	x1, x3, x2", false},
		{"add x1, x2, x3", "add	w1, w2, w3", false},
		{"add x1, x2, x3, lsl #3", "add	x1, x2, x3, lsl #4", false},
		{"add x1, x2, x3, lsl #3", "add	x1, x2, x3, lsr #3", false},
		{"add sp, x2, x3", "add	sp, x2, x3, uxtx", true},
		{"add x1, sp, #0", "mov	x1, sp", true},
		{"subs xzr, x2, x3", "cmp	x2, x3", true},
		{"subs xzr, x2, x3", "cmn	x2, x3", false},
		{"lsl x1, x2, #3", "ubfiz	x1, x2, #3, #61", true},
		{"lsl x1, x2, #3", "lsr	x1, x2, #3", false},
		{"ubfx w1, w2, #8, #8", "ubfx	w1, w2, #8, #9", false},
		{"movz x1, #1, lsl #16", "mov	x1, #0x10000                	// #65536", true},
		{"movn w1, #0", "mov	w1, #0xffffffff", true},
		{"movn x1, #0", "mov	x1, #0xffffffff", false},
		{"orr x1, xzr, #255", "mov	x1, #0xff", true},
		{"csinc x1, xzr, xzr, eq", "cset	x1, ne", true},
		{"csinc x1, xzr, xzr, eq", "cset	x1, eq", false},
		{"ldr x1, [x2, #-8]", "ldur	x1, [x2, #-8]", true},
		{"ldr x1, [x2, #8]!", "ldr	x1, [x2], #8", false},
		{"ldr x1, [x2, #8]", "ldr	x1, [x2, #16]", false},
		{"ldr x1, [x2, x3, lsl #3]", "ldr	x1, [x2, x3]", false},
		{"ldr x1, [x2, w3, sxtw]", "ldr	x1, [x2, w3, uxtw]", false},
		{"fmov d1, #1.5", "fmov	d1, #1.50000000", true},
		{"fmov d1, #1.5", "fmov	d1, #1.25", false},
		{"ret", "ret	x30", true},
		{"add v1.4s, v2.4s, v3.4s", "add	v1.4s, v2.4s, v3.4s", true},
		{"add v1.4s, v2.4s, v3.4s", "add	v1.2d, v2.2d, v3.2d", false},
		{"orr v1.16b, v2.16b, v2.16b", "mov	v1.16b, v2.16b", true},
		{"orr v1.16b, v2.16b, v3.16b", "mov	v1.16b, v2.16b", false},
		{"mvn v1.16b, v2.16b", "not	v1.16b, v2.16b", true},
		{"sshll v1.8h, v2.8b, #0", "sxtl	v1.8h, v2.8b", true},
		{"sshll v1.8h, v2.8b, #1", "sxtl	v1.8h, v2.8b", false},
		{"ushll2 v1.8h, v2.16b, #0", "uxtl2	v1.8h, v2.16b", true},
		{"ins v1.s[2], w3", "mov	v1.s[2], w3", true},
		{"ins v1.s[2], w3", "mov	v1.s[1], w3", false},
		{"umov w1, v3.s[2]", "mov	w1, v3.s[2]", true},
		{"tbl v1.16b, { v2.16b, v3.16b }, v4.16b", "tbl	v1.16b, {v2.16b-v3.16b}, v4.16b", true},
		{"tbl v1.16b, { v2.16b, v3.16b }, v4.16b", "tbl	v1.16b, {v2.16b}, v4.16b", false},
		{"movi v1.16b, #255", "movi	v1.16b, #0xff", true},
	} {
		if got := meaning(tt.ours) == meaning(tt.read); got != tt.same {
			t.Errorf("%q is %q, and %q is %q", tt.ours, meaning(tt.ours), tt.read, meaning(tt.read))
		}
	}
}
