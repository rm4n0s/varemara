package asm

import (
	"bytes"
	"debug/elf"
	"encoding/binary"
	"encoding/hex"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/rm4n0s/varemara/internal/hosttest"
	"github.com/rm4n0s/varemara/internal/native/amd64"
	"github.com/rm4n0s/varemara/internal/native/fix"
	"github.com/rm4n0s/varemara/internal/source"
)

var update = flag.Bool("update", false, "rewrite the golden files")

// processorOf returns the processor of a file: the one of its directory in testdata,
// and x86-64 outside of them.
func processorOf(name string) string {
	if strings.HasPrefix(name, "arm64/") {
		return ARM64
	}
	if strings.HasPrefix(name, "riscv64/") {
		return RISCV64
	}
	return AMD64
}

// assemble assembles src and returns the object and the diagnostics as they
// are printed.
func assemble(t testing.TB, name, src string) (*Object, string) {
	t.Helper()
	set := source.NewSet()
	var diags source.Diagnostics
	obj := AssembleFor(processorOf(name), set.Add(&source.File{Name: name, Content: []byte(src)}), &diags)
	diags.Sort(set)
	var out strings.Builder
	for _, d := range diags.List() {
		fmt.Fprintf(&out, "%s: %s\n", set.Position(d.Pos), d.Msg)
	}
	if (obj == nil) != (diags.Len() > 0) {
		t.Errorf("%s: %d diagnostics and the object %v", name, diags.Len(), obj)
	}
	return obj, out.String()
}

// mustAssemble assembles a file of testdata that has no mistake.
func mustAssemble(t testing.TB, name string) *Object {
	t.Helper()
	src, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	obj, msgs := assemble(t, name, string(src))
	if obj == nil {
		t.Fatalf("diagnostics:\n%s", msgs)
	}
	return obj
}

// dump writes an object as text.
func dump(o *Object) string {
	var b strings.Builder
	for _, s := range o.Sections {
		fmt.Fprintf(&b, "section %s: %d bytes, align %d", s.Name, s.Size, s.Align)
		if s.Code {
			b.WriteString(", code")
		}
		b.WriteString("\n")
		zeros := 0
		for i := 0; i < len(s.Data); i += 16 {
			line := s.Data[i:min(i+16, len(s.Data))]
			if len(bytes.Trim(line, "\x00")) == 0 {
				if zeros++; zeros == 2 {
					b.WriteString("  ...\n")
				}
				if zeros >= 2 {
					continue
				}
			} else {
				zeros = 0
			}
			fmt.Fprintf(&b, "  %04x  % x\n", i, line)
		}
	}
	section := func(n int) string {
		if n == Undefined {
			return "undefined"
		}
		return o.Sections[n].Name
	}
	for _, s := range o.Symbols {
		fmt.Fprintf(&b, "symbol %s: %s", s.Name, section(s.Section))
		if s.Section != Undefined {
			fmt.Fprintf(&b, "+%#x, size %d", s.Offset, s.Size)
		}
		if s.Global {
			b.WriteString(", global")
		}
		b.WriteString("\n")
	}
	for _, r := range o.Relocs {
		kind := [...]string{fix.Rel32: "rel32", fix.Abs64: "abs64", fix.Abs32: "abs32", fix.Call26: "call26", fix.Jump26: "jump26", fix.Page21: "page21",
			fix.Add12: "add12", fix.Mem8: "mem8", fix.Mem16: "mem16", fix.Mem32: "mem32", fix.Mem64: "mem64", fix.Mem128: "mem128",
			fix.PairCall: "paircall", fix.PairI: "pairi", fix.PairS: "pairs"}[r.Kind]
		if r.Branch {
			kind = "branch"
		}
		fmt.Fprintf(&b, "reloc %s+%#x: %s %s%+d\n", section(r.Section), r.Offset, kind, o.Symbols[r.Symbol].Name, r.Addend)
	}
	return b.String()
}

// golden compares got with a file of testdata.
func golden(t *testing.T, name, got string) {
	t.Helper()
	name = filepath.Join("testdata", name)
	if *update {
		if err := os.WriteFile(name, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(name)
	if err != nil {
		t.Fatalf("%v (run the test with -update to write it)", err)
	}
	if got != string(want) {
		t.Errorf("%s differs; got\n%s", name, got)
	}
}

// good are the files of testdata without a mistake.
var good = []string{"syscall.s", "start.s", "forms.s", "data.s", "boot.s", "simd.s"}

// goodARM64 are the same for arm64.
var goodARM64 = []string{"arm64/syscall.s", "arm64/start.s", "arm64/forms.s", "arm64/data.s", "arm64/simd.s"}

// goodRISCV64 are the same for RISC-V.
var goodRISCV64 = []string{"riscv64/syscall.s", "riscv64/start.s", "riscv64/forms.s", "riscv64/data.s"}

// TestObjects compares the objects with golden dumps.
// covers: VR-1180 VR-1181 VR-1192 VR-1195 VR-1196 VR-1197 VR-1199 VR-1204 VR-1205 VR-1206 VR-1207 VR-1208 VR-1209 VR-1211 VR-1213 VR-1215 VR-1216 VR-1218 VR-1219 VR-1221 VR-1222 VR-1223 VR-1224 VR-1226 VR-1227 VR-3319 VR-3321 VR-3322 VR-3323 VR-3325 VR-3326 VR-3327 VR-3329 VR-3331 VR-3349 VR-3350 VR-3398 VR-3401 VR-3402 VR-3404
func TestObjects(t *testing.T) {
	for _, name := range slices.Concat(good, goodARM64, goodRISCV64) {
		golden(t, strings.TrimSuffix(name, ".s")+".golden", dump(mustAssemble(t, name)))
	}
}

// TestMistakes compares the diagnostics of files with mistakes.
// covers: VR-1193 VR-1194 VR-1198 VR-1200 VR-1201 VR-1203 VR-1212 VR-1214 VR-1220 VR-3324 VR-3328 VR-3330 VR-3332 VR-3349 VR-3400 VR-3403
func TestMistakes(t *testing.T) {
	for _, name := range []string{"mistakes.s", "mistakes2.s", "mistakes3.s", "scope.s", "simd_mistakes.s", "arm64/mistakes.s", "arm64/far.s", "arm64/odd.s", "arm64/simd_mistakes.s",
		"riscv64/mistakes.s", "riscv64/far.s", "riscv64/odd.s"} {
		src, err := os.ReadFile(filepath.Join("testdata", name))
		if err != nil {
			t.Fatal(err)
		}
		_, msgs := assemble(t, name, string(src))
		golden(t, strings.TrimSuffix(name, ".s")+".golden", msgs)
	}
}

// TestDirectivesCovered checks that the golden files have every directive.
func TestDirectivesCovered(t *testing.T) {
	var src []byte
	for _, name := range []string{"data.s", "boot.s"} {
		data, err := os.ReadFile(filepath.Join("testdata", name))
		if err != nil {
			t.Fatal(err)
		}
		src = append(src, data...)
	}
	for name := range directives {
		if !regexp.MustCompile(`(?m)(^|\s)` + regexp.QuoteMeta(name) + `(\s|$)`).Match(src) {
			t.Errorf("neither data.s nor boot.s has %s", name)
		}
	}
}

// TestSameAsEncoder assembles every instruction of the encoder's golden files
// and compares the bytes and the references to symbols with them.
func TestSameAsEncoder(t *testing.T) {
	sameAsEncoder(t, "enc.golden", ".code64\n")
	sameAsEncoder(t, "enc_simd.golden", ".code64\n")
	sameAsEncoder(t, "enc32.golden", ".code32\n")
}

// sameAsEncoder does it for one file, whose instructions are for the mode of
// the directive.
func sameAsEncoder(t *testing.T, name, mode string) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "native", "amd64", "testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	line := regexp.MustCompile(`^(.*?) +([0-9a-f]+)((?: (?:rel32|branch|abs64|abs32) at .*)?)$`)
	fix := regexp.MustCompile(`^ (\w+) at (\d+): (sym\d+)([+-]\d+)$`)
	var src, wantRelocs strings.Builder
	src.WriteString(mode)
	var want []byte
	n := 0
	for l := range strings.Lines(string(data)) {
		m := line.FindStringSubmatch(strings.TrimSuffix(l, "\n"))
		if m == nil {
			t.Fatalf("a line of another form: %s", l)
		}
		code, err := hex.DecodeString(m[2])
		if err != nil {
			t.Fatal(err)
		}
		src.WriteString(m[1] + "\n")
		if f := fix.FindStringSubmatch(m[3]); f != nil {
			var off int
			if _, err := fmt.Sscan(f[2], &off); err != nil {
				t.Fatal(err)
			}
			fmt.Fprintf(&wantRelocs, "reloc .text+%#x: %s %s%s\n", len(want)+off, f[1], f[3], f[4])
		} else if m[3] != "" {
			t.Fatalf("a line of another form: %s", l)
		}
		want = append(want, code...)
		n++
	}
	obj, msgs := assemble(t, "enc.s", src.String())
	if obj == nil {
		t.Fatalf("diagnostics:\n%s", msgs)
	}
	if len(obj.Sections) != 1 || !bytes.Equal(obj.Sections[0].Data, want) {
		t.Error("the bytes differ from those of the encoder")
	}
	text := dump(obj)
	if i := strings.Index(text, "reloc "); i < 0 || text[i:] != wantRelocs.String() {
		t.Error("the relocations differ from those of the encoder")
	}
	t.Logf("%d instructions", n)
}

// gnuNop stands for the byte 0x90 in the padding of code: as writes longer
// instructions when it is asked for that one. No instruction of the files
// has it.
const gnuNop = 0x91

// toGNU translates a .s file of testdata into the syntax of GNU as, line by
// line. It makes no label global, because as leaves a reference to a global
// label of the same section to the linker.
func toGNU(src string) string {
	var out strings.Builder
	out.WriteString(".intel_syntax noprefix\n.text\n")
	src = strings.NewReplacer("0o17", "017", "1_000_000", "1000000").Replace(src) // as has no such numbers
	label := regexp.MustCompile(`^\s*([\w.]+):`)
	local := regexp.MustCompile(`(^|[\s\[])(\.[a-z]\w*)`)
	jump := regexp.MustCompile(`^(j\w+) ([\w.]+)$`)
	addressOf := regexp.MustCompile(`^(mov (?:\w+|.*\])), ([a-zA-Z]{6,})$`) // no register has so long a name
	scope, section, code32 := "", ".text", false
	seen := map[string]string{} // the labels so far, with their sections
	for line := range strings.Lines(src) {
		line, _, _ = strings.Cut(line, "//")
		for {
			m := label.FindStringSubmatch(line)
			if m == nil {
				break
			}
			name := m[1]
			if strings.HasPrefix(name, ".") {
				name = scope + name
			} else {
				scope = name
			}
			seen[name] = section
			fmt.Fprintf(&out, "%s:\n", name)
			line = line[len(m[0]):]
		}
		line = strings.TrimSpace(line)
		word, rest, _ := strings.Cut(line, " ")
		switch {
		case word == ".code32" || word == ".code64":
			code32 = word == ".code32"
		case word == ".section":
			section = rest
			line = ".section " + rest
			if rest == ".boot" {
				line += `,"ax"`
			}
		case word == ".text" || word == ".data" || word == ".bss":
			section = word
		case word == ".rodata":
			section = word
			line = ".section .rodata"
		case word == ".global":
			line = ""
		case word == ".align" && (section == ".text" || section == ".boot" && strings.Contains(out.String(), "entry:")):
			line = fmt.Sprintf(".balign %s, %#x", rest, gnuNop)
		case word == ".align" && section == ".boot":
			line = ".balign " + rest + ", 0" // as takes the whole section for code
		case word == ".quad" || word == ".long" || !strings.HasPrefix(word, "."):
			line = word + " " + local.ReplaceAllString(rest, "${1}"+scope+"${2}")
			line = strings.Replace(line, "[rel ", "[rip + ", 1)
			line = regexp.MustCompile(`\b(byte|word|dword|qword|xmmword|ymmword) \[`).ReplaceAllString(line, "$1 ptr [")
			if word == "mov" && code32 {
				line = addressOf.ReplaceAllString(line, "${1}, offset ${2}")
			}
			if word == "movabs" {
				line = strings.Replace(line, ", ", ", offset ", 1)
			}
			if m := jump.FindStringSubmatch(line); m != nil && seen[m[2]] != section {
				if _, isReg := amd64.LookupReg(m[2]); !isReg {
					line = "{disp32} " + line
				}
			}
		}
		out.WriteString(line + "\n")
	}
	return out.String()
}

// target is what a relocation points at: a name, or for a name of the same
// file the place of it.
func target(name, section string, offset, addend int64) string {
	if section == "" {
		return fmt.Sprintf("%s%+d", name, addend)
	}
	return fmt.Sprintf("%s:%#x", section, offset+addend)
}

// farJump is a jump to a label of another segment, as toGNU writes it.
var farJump = regexp.MustCompile(`(?m)^jmp (0x\w+):(\w+)$`)

// TestAgainstGNU translates the files of testdata for GNU as, or clang in its place (hosttest.X86As), and compares the sections, the labels and the relocations.
// covers: VR-1210
func TestAgainstGNU(t *testing.T) {
	as, isClang := hosttest.X86As(t)
	for _, name := range good {
		t.Run(name, func(t *testing.T) {
			src, err := os.ReadFile(filepath.Join("testdata", name))
			if err != nil {
				t.Fatal(err)
			}
			if isClang && name == "boot.s" {
				// clang takes the names of these two labels for words of its own.
				src = regexp.MustCompile(`\b(flags|long)\b`).ReplaceAll(src, []byte("${1}Label"))
				src = bytes.ReplaceAll(src, []byte(".longLabel"), []byte(".long"))
			}
			obj, msgs := assemble(t, name, string(src))
			if obj == nil {
				t.Fatalf("diagnostics:\n%s", msgs)
			}
			if isClang {
				// clang aligns the code of every file to 4 bytes at least.
				if i := slices.IndexFunc(obj.Sections, func(s Section) bool { return s.Name == ".text" }); i >= 0 {
					obj.Sections[i].Align = max(obj.Sections[i].Align, 4)
				}
			}
			dir := t.TempDir()
			in, out := filepath.Join(dir, "a.s"), filepath.Join(dir, "a.o")
			gnu := toGNU(string(src))
			if isClang {
				// It knows a jump to another segment in the other syntax alone.
				gnu = farJump.ReplaceAllString(gnu, ".att_syntax\nljmp $$$1, $$$2\n.intel_syntax noprefix")
			}
			if err := os.WriteFile(in, []byte(gnu), 0o600); err != nil {
				t.Fatal(err)
			}
			if msg, err := exec.Command(as[0], append(as[1:], "-o", out, in)...).CombinedOutput(); err != nil || len(msg) > 0 {
				t.Fatalf("as: %v\n%s\n%s", err, msg, gnu)
			}
			compareELF(t, obj, out, isClang && name == "boot.s")
		})
	}
}

// typeOf returns the type of the relocation in a file for the machine.
func typeOf(machine elf.Machine, r Reloc, sym Symbol) fmt.Stringer {
	if machine == elf.EM_AARCH64 {
		return map[fix.Kind]elf.R_AARCH64{
			fix.Abs64: elf.R_AARCH64_ABS64, fix.Abs32: elf.R_AARCH64_ABS32, fix.Call26: elf.R_AARCH64_CALL26, fix.Jump26: elf.R_AARCH64_JUMP26,
			fix.Page21: elf.R_AARCH64_ADR_PREL_PG_HI21, fix.Add12: elf.R_AARCH64_ADD_ABS_LO12_NC,
			fix.Mem8: elf.R_AARCH64_LDST8_ABS_LO12_NC, fix.Mem16: elf.R_AARCH64_LDST16_ABS_LO12_NC, fix.Mem32: elf.R_AARCH64_LDST32_ABS_LO12_NC,
			fix.Mem64: elf.R_AARCH64_LDST64_ABS_LO12_NC, fix.Mem128: elf.R_AARCH64_LDST128_ABS_LO12_NC,
		}[r.Kind]
	}
	if machine == elf.EM_RISCV {
		return map[fix.Kind]elf.R_RISCV{
			fix.Abs64: elf.R_RISCV_64, fix.Abs32: elf.R_RISCV_32, fix.PairCall: elf.R_RISCV_CALL_PLT,
			fix.PairI: elf.R_RISCV_PCREL_HI20, fix.PairS: elf.R_RISCV_PCREL_HI20,
		}[r.Kind]
	}
	if r.Branch && sym.Section == Undefined {
		return elf.R_X86_64_PLT32
	}
	return map[fix.Kind]elf.R_X86_64{fix.Rel32: elf.R_X86_64_PC32, fix.Abs64: elf.R_X86_64_64, fix.Abs32: elf.R_X86_64_32}[r.Kind]
}

// compareELF compares an object with a file that GNU as wrote. With signed the
// file has 32-bit code of clang, which asks for a signed address of 32 bits in
// front of an index where as asks for one without a sign: the same in that mode.
func compareELF(t *testing.T, obj *Object, file string, signed bool) {
	t.Helper()
	f, err := elf.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := f.Close(); err != nil {
			t.Error(err)
		}
	}()
	syms, err := f.Symbols()
	if err != nil {
		t.Fatal(err)
	}
	places := map[string]string{}
	for _, s := range syms {
		if int(s.Section) < len(f.Sections) && s.Section != elf.SHN_UNDEF {
			places[s.Name] = target("", f.Sections[s.Section].Name, int64(s.Value), 0)
		}
	}
	for _, s := range obj.Symbols {
		want := places[s.Name]
		got := ""
		if s.Section != Undefined {
			got = target("", obj.Sections[s.Section].Name, int64(s.Offset), 0)
		}
		if got != want {
			t.Errorf("the symbol %s is at %q, want %q", s.Name, got, want)
		}
	}

	for i, s := range obj.Sections {
		sec := f.Section(s.Name)
		if sec == nil {
			t.Errorf("as has no section %s", s.Name)
			continue
		}
		if f.Machine == elf.EM_RISCV && s.Code {
			sec.Addralign = max(sec.Addralign, 4) // which llvm-mc gives .text alone
		}
		if sec.Size != s.Size || int(sec.Addralign) != s.Align {
			t.Errorf("%s: %d bytes, align %d; want %d, align %d", s.Name, s.Size, s.Align, sec.Size, sec.Addralign)
		}
		if sec.Type == elf.SHT_NOBITS {
			if s.Data != nil {
				t.Errorf("%s has data", s.Name)
			}
			continue
		}
		data, err := sec.Data()
		if err != nil {
			t.Fatal(err)
		}
		if f.Machine == elf.EM_X86_64 {
			data = bytes.ReplaceAll(data, []byte{gnuNop}, []byte{0x90})
		}
		if !bytes.Equal(data, s.Data) {
			t.Errorf("%s:\n got % x\nwant % x", s.Name, s.Data, data)
		}
		var got, want []string
		for _, r := range obj.Relocs {
			if r.Section != i {
				continue
			}
			sym := obj.Symbols[r.Symbol]
			section := ""
			if sym.Section != Undefined {
				section = obj.Sections[sym.Section].Name
			}
			typ := typeOf(f.Machine, r, sym)
			got = append(got, fmt.Sprintf("%#x %v %s", r.Offset, typ, target(sym.Name, section, int64(sym.Offset), r.Addend)))
			// The second instruction of a pair refers to the first one there.
			switch auipc := target("", s.Name, int64(r.Offset), 0); r.Kind {
			case fix.PairI:
				got = append(got, fmt.Sprintf("%#x %v %s", r.Offset+4, elf.R_RISCV_PCREL_LO12_I, auipc))
			case fix.PairS:
				got = append(got, fmt.Sprintf("%#x %v %s", r.Offset+4, elf.R_RISCV_PCREL_LO12_S, auipc))
			}
		}
		if rela := f.Section(".rela" + s.Name); rela != nil {
			data, err := rela.Data()
			if err != nil {
				t.Fatal(err)
			}
			for ; len(data) >= 24; data = data[24:] {
				info := f.ByteOrder.Uint64(data[8:])
				sym := syms[info>>32-1]
				section := ""
				if sym.Section != elf.SHN_UNDEF {
					section = f.Sections[sym.Section].Name
				}
				var typ fmt.Stringer = elf.R_X86_64(info & 0xffffffff)
				if f.Machine == elf.EM_AARCH64 {
					typ = elf.R_AARCH64(info & 0xffffffff)
				} else if f.Machine == elf.EM_RISCV {
					typ = elf.R_RISCV(info & 0xffffffff)
				} else if section != "" && typ == elf.R_X86_64_PLT32 {
					typ = elf.R_X86_64_PC32 // the same where the label is in the file
				}
				if signed && typ == elf.R_X86_64_32S {
					typ = elf.R_X86_64_32
				}
				want = append(want, fmt.Sprintf("%#x %v %s", f.ByteOrder.Uint64(data), typ,
					target(sym.Name, section, int64(sym.Value), int64(f.ByteOrder.Uint64(data[16:])))))
			}
		}
		slices.Sort(got)
		slices.Sort(want) // as has them in another order
		if !slices.Equal(got, want) {
			t.Errorf("relocations of %s:\n got %s\nwant %s", s.Name, strings.Join(got, "\n     "), strings.Join(want, "\n     "))
		}
	}
}

// link joins objects into a static executable with one segment, which is as
// much of a linker as the test needs, and returns the file.
func link(t *testing.T, machine elf.Machine, objs ...*Object) []byte {
	t.Helper()
	const base, header = 0x400000, 64 + 56
	image := make([]byte, header)
	places := make([][]uint64, len(objs)) // the address of each section
	symbols := map[string]uint64{}
	for i, o := range objs {
		for _, s := range o.Sections {
			for len(image)%max(s.Align, 1) != 0 {
				image = append(image, 0)
			}
			places[i] = append(places[i], base+uint64(len(image)))
			image = append(image, s.Data...)
			image = append(image, make([]byte, int(s.Size)-len(s.Data))...)
		}
		for _, s := range o.Symbols {
			if s.Global {
				symbols[s.Name] = places[i][s.Section] + s.Offset
			}
		}
	}
	for i, o := range objs {
		for _, r := range o.Relocs {
			sym := o.Symbols[r.Symbol]
			at, ok := symbols[sym.Name]
			if sym.Section != Undefined {
				at, ok = places[i][sym.Section]+sym.Offset, true
			}
			if !ok {
				t.Fatalf("undefined symbol %s", sym.Name)
			}
			place := places[i][r.Section] + r.Offset
			f := fix.Fixup{Offset: int32(place - base), Kind: r.Kind, Addend: r.Addend}
			if !f.Apply(image, place, at) {
				t.Fatalf("the address of %s does not fit", sym.Name)
			}
		}
	}
	var head bytes.Buffer
	size := uint64(len(image))
	for _, v := range []any{
		elf.Header64{
			Ident: [elf.EI_NIDENT]byte{0x7f, 'E', 'L', 'F', byte(elf.ELFCLASS64), byte(elf.ELFDATA2LSB), byte(elf.EV_CURRENT)},
			Type:  uint16(elf.ET_EXEC), Machine: uint16(machine), Version: uint32(elf.EV_CURRENT),
			Entry: symbols["_start"], Phoff: 64, Ehsize: 64, Phentsize: 56, Phnum: 1,
		},
		elf.Prog64{
			Type: uint32(elf.PT_LOAD), Flags: uint32(elf.PF_R | elf.PF_W | elf.PF_X),
			Vaddr: base, Paddr: base, Filesz: size, Memsz: size, Align: 4096,
		},
	} {
		if err := binary.Write(&head, binary.LittleEndian, v); err != nil {
			t.Fatal(err)
		}
	}
	copy(image, head.Bytes())
	return image
}

// TestRun runs a program made of two files: _start reads the arguments from
// the stack, and the function for system calls takes six arguments. The one for
// arm64 runs in the emulator, or on such a machine.
func TestRun(t *testing.T) {
	program := link(t, elf.EM_X86_64, mustAssemble(t, "start.s"), mustAssemble(t, "syscall.s"))
	hosttest.LinuxAMD64(t, "the program")
	runProgram(t, nil, program)
}

// runProgram runs the program of TestRun with several arguments, under the
// command when there is one.
func runProgram(t *testing.T, command []string, program []byte) {
	t.Helper()
	file := filepath.Join(t.TempDir(), "program")
	if err := os.WriteFile(file, program, 0o700); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		args []string
		out  string
		code int
	}{
		{nil, file + "\n", 1 + len(file)},
		{[]string{"hello"}, "hello\n", 2 + 5},
		{[]string{"a", "", "last one"}, "last one\n", 4 + 8},
	}
	for _, tt := range tests {
		words := append(append(slices.Clone(command), file), tt.args...)
		cmd := exec.Command(words[0], words[1:]...)
		timer := time.AfterFunc(10*time.Second, func() {
			if err := cmd.Process.Kill(); err != nil {
				t.Error(err)
			}
		})
		out, err := cmd.Output()
		timer.Stop()
		if cmd.ProcessState == nil {
			t.Fatal(err)
		}
		if got := cmd.ProcessState.ExitCode(); string(out) != tt.out || got != tt.code {
			t.Errorf("%q: printed %q and ended with %d (%v), want %q and %d", tt.args, out, got, err, tt.out, tt.code)
		}
	}
}

// TestLines checks what the form of the lines of a file may be.
// covers: VR-1191
func TestLines(t *testing.T) {
	const want = "section .text: 2 bytes, align 1, code\n  0000  90 c3\nsymbol f: .text+0x0, size 2\n"
	for _, src := range []string{
		"f:\nnop\nret\n",
		"f: nop\nret",
		"\r\n f :\tnop // comment\r\n//ret\r\n\tret//x",
		".text\nf:\n\n\n.text\nnop\nret\n.data\n.align 8\n",
	} {
		obj, msgs := assemble(t, "lines.s", src)
		if obj == nil {
			t.Errorf("%q: %s", src, msgs)
		} else if got := dump(obj); got != want {
			t.Errorf("%q gives\n%s", src, got)
		}
	}
	if obj, msgs := assemble(t, "empty.s", ""); obj == nil || len(obj.Sections)+len(obj.Symbols)+len(obj.Relocs) != 0 {
		t.Errorf("an empty file gives %v %s", obj, msgs)
	}
}

// TestSpec assembles the examples of SPEC §14.3.
// covers: VR-1184
func TestSpec(t *testing.T) {
	spec, err := os.ReadFile(filepath.Join("..", "..", "docs", "SPEC.md"))
	if err != nil {
		t.Fatal(err)
	}
	for heading, name := range map[string]string{"**The syntax on x86-64.**": "SPEC.md", "**The syntax on arm64.**": "arm64/SPEC.md", "**The syntax on RISC-V.**": "riscv64/SPEC.md"} {
		_, text, ok := strings.Cut(string(spec), heading)
		if !ok {
			t.Fatalf("%s is not in SPEC.md", heading)
		}
		_, text, _ = strings.Cut(text, "\n```\n")
		src, _, ok := strings.Cut(text, "```\n")
		if !ok {
			t.Fatal("the example is not in SPEC.md")
		}
		obj, msgs := assemble(t, name, src)
		if obj == nil {
			t.Fatal(msgs)
		}
		if s := obj.Symbols[0]; s.Name != "count_spaces" || !s.Global || s.Size != obj.Sections[s.Section].Size {
			t.Errorf("the function is %+v", s)
		}
	}
}

// TestSizes checks where a symbol ends.
// covers: VR-1229
func TestSizes(t *testing.T) {
	src := "a: ret\n.local: ret\n.align 4\n.align 16\nb:\n.align 32\nnop\nc: d: .byte 1\n.data\n.byte 2\n.text\n.byte 3\n.align 64\ne:\n.align 256\n"
	obj, msgs := assemble(t, "sizes.s", src)
	if obj == nil {
		t.Fatal(msgs)
	}
	var got []string
	for _, s := range obj.Symbols {
		got = append(got, fmt.Sprintf("%s:%d+%d", s.Name, s.Offset, s.Size))
	}
	if want := []string{"a:0+2", "b:16+17", "c:33+0", "d:33+2", "e:64+0"}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// TestLimits: a section takes as many bytes as the limit says, and what would
// make it larger is a mistake. An instruction is written without a question, and
// the next thing in the section is the mistake.
func TestLimits(t *testing.T) {
	text := func(n int) string { return `.ascii "` + strings.Repeat("x", n) + `"` }
	const tooLarge = "the section .text has more than 1 GB"
	for _, tt := range []struct {
		src  string
		want string // the mistake, with its line and column
	}{
		{".zero 64", ""},
		{".zero 65", "1:1: " + tooLarge},
		{".zero 18446744073709551615", "1:1: " + tooLarge},
		{".zero 9223372036854775807", "1:1: " + tooLarge},
		{".zero 1\n.zero 18446744073709551615", "2:1: " + tooLarge},
		{".zero 60\n.long 1", ""},
		{".zero 61\n.long 1", "2:7: " + tooLarge},
		{text(63), ""}, // a 0 behind it would have its place
		{text(64), "1:8: " + tooLarge},
		{".zero 64\nret", ""},
		{".zero 64\nret\nret", "3:1: " + tooLarge},
		{".zero 64\nret\n.align 1", "3:1: " + tooLarge},
		{".zero 63\n.align 4", ""},
		{".zero 62\nret\nret\n.align 128", "4:1: " + tooLarge},
		{".bss\n.zero 64", ""},
		{".bss\n.zero 64\n.zero 1", "3:1: the section .bss has more than 1 GB"},
	} {
		set, diags := source.NewSet(), &source.Diagnostics{}
		obj := assembleWithin(AMD64, set.Add(&source.File{Name: "x.s", Content: []byte(tt.src + "\n")}), diags, 64)
		var msgs strings.Builder
		if err := diags.Print(&msgs, set); err != nil {
			t.Fatal(err)
		}
		got := strings.TrimPrefix(strings.TrimSuffix(msgs.String(), "\n"), "x.s:")
		if got != tt.want || (obj == nil) != (tt.want != "") {
			t.Errorf("%q: %q, want %q", tt.src, got, tt.want)
		}
	}
}

// TestTokens: the tokens of pieces of a file, line by line, with what is wrong.
func TestTokens(t *testing.T) {
	for _, tt := range []struct{ src, want string }{
		{"", "[]"},
		{"az_AZ.09:", "[name(az_AZ.09) :]"},
		{"@", "[] illegal character '@'"}, // the neighbours of A, Z, a, z, 0 and 9
		{"`", "[] illegal character '`'"},
		{"{", "[] illegal character '{'"},
		{"^", "[] illegal character '^'"},
		{";", "[] illegal character ';'"},
		{"x /", "[name(x)] illegal character '/'"},
		{"x / /", "[name(x)] illegal character '/'"},
		{"x /*", "[name(x)] illegal character '/'"},
		{"x *//", "[name(x) *]"},
		{"x //", "[name(x)]"},
		{"x // y /\nz", "[name(x)][name(z)]"},
		{"x//", "[name(x)]"},
		{"\r\t x \r\n", "[name(x)][]"},
		{"$ 1 \"\n2", "[] illegal character '$'[int(2)]"},
		{"0x1F 0b11 0o17 1_000", "[int(31) int(3) int(15) int(1000)]"},
		{"18446744073709551615 0", "[int(18446744073709551615) int(0)]"},
		{"18446744073709551616", "[] the number 18446744073709551616 does not fit in 64 bits"},
		{"0x", "[] invalid number 0x"},
		{"+-*,[]", "[+ - * , [ ]]"},
		{`"a\"b" "\\" ""`, `[string(a"b) string(\) string()]`},
		{`"a`, `[] string literal not terminated`},
		{`"a\`, `[] string literal not terminated`},
		{"\"a\\\nx", "[] string literal not terminated[name(x)]"},
		{`"\"`, `[] string literal not terminated`},
	} {
		set, diags := source.NewSet(), &source.Diagnostics{}
		l := &lexer{file: set.Add(&source.File{Name: "x.s", Content: []byte(tt.src)}), src: []byte(tt.src), diags: diags}
		var got strings.Builder
		for {
			before := diags.Len()
			toks, ok := l.line()
			if toks == nil {
				if !ok {
					t.Errorf("%q: no line, and a mistake", tt.src)
				}
				break
			}
			var parts []string
			for i, x := range toks {
				switch last := i == len(toks)-1; {
				case last != (x.kind == tokEOL):
					t.Errorf("%q: the end of the line is token %d of %d", tt.src, i, len(toks))
				case x.kind == tokName:
					parts = append(parts, "name("+x.text+")")
				case x.kind == tokInt:
					parts = append(parts, fmt.Sprintf("int(%d)", x.num))
				case x.kind == tokString:
					parts = append(parts, "string("+x.text+")")
				case !last:
					parts = append(parts, x.text)
				}
			}
			got.WriteString("[" + strings.Join(parts, " ") + "]")
			if ok != (diags.Len() == before) {
				t.Errorf("%q: the line is right: %t, with %d mistakes", tt.src, ok, diags.Len()-before)
			}
			if !ok {
				var msgs strings.Builder
				if err := diags.Print(&msgs, set); err != nil {
					t.Fatal(err)
				}
				lines := strings.Split(strings.TrimSpace(msgs.String()), "\n")
				_, msg, _ := strings.Cut(lines[len(lines)-1], ": ")
				got.WriteString(" " + msg)
			}
		}
		if got.String() != tt.want {
			t.Errorf("%q gives %s, want %s", tt.src, got.String(), tt.want)
		}
	}
}

// TestNumbers: the numbers in addresses and in far jumps at their limits, in code
// of 64 and of 32 bits, and what a .code32 is in force for.
func TestNumbers(t *testing.T) {
	const (
		displacement = "the displacement does not fit in 32 bits with a sign"
		distance     = "the distance does not fit in 32 bits with a sign"
	)
	for _, tt := range []struct {
		src  string
		want string // the bytes of .text, or the mistake with its line and column
	}{
		{"mov eax, [rbx + 0x7fffffff]", "8b 83 ff ff ff 7f"},
		{"mov eax, [rbx + 0x80000000]", "1:17: " + displacement},
		{"mov eax, [rbx - 0x80000000]", "8b 83 00 00 00 80"},
		{"mov eax, [rbx - 0x80000001]", "1:17: " + displacement},
		{"mov eax, [rbx + 0xffffffff80000000]", "8b 83 00 00 00 80"},
		{"mov eax, [rbx + 0xffffffff7fffffff]", "1:17: " + displacement},
		{"mov eax, [rbx - 1 + 0x80000000]", "8b 83 ff ff ff 7f"},
		{"mov eax, [rbx - 2 + 0x8000000000000001]", "1:21: " + displacement},
		{"x: mov eax, [rel x + 0x7fffffff]", "8b 05 f9 ff ff 7f"},
		{"x: mov eax, [rel x + 0x80000000]", "1:22: " + distance},
		{"x: mov eax, [rel x - 0x80000001]", "1:22: " + distance},
		{".code32\nmov eax, [ebx + 0xffffffff]", "8b 43 ff"},
		{".code32\nmov eax, [ebx + 0x100000000]", "2:17: " + displacement},
		{".code32\nmov eax, [ebx - 0x80000000]", "8b 83 00 00 00 80"},
		{".code32\nmov eax, [ebx - 0x80000001]", "2:17: " + displacement},
		{".code32\n.align 4\n.byte 1\nmov eax, [ebx]", "01 8b 03"},
		{".code32\nmov eax, [.x]", "2:11: the local label .x has no ordinary label before it"},
		{"mov eax, [rel .x]", "1:15: the local label .x has no ordinary label before it"},
		{".code32\nx: jmp 65535:x", "ea 00 00 00 00 ff ff"},
		{".code32\nx: jmp 65536:x", "2:8: the number of a segment is from 0 to 65535"},
		{`mov eax, dword "["`, "1:16: unexpected string, expected [ after dword"},
		{"mov eax, dword ]", "1:16: unexpected ], expected [ after dword"},
	} {
		obj, msgs := assemble(t, "x.s", tt.src+"\n")
		got := strings.TrimPrefix(strings.TrimSuffix(msgs, "\n"), "x.s:")
		if obj != nil {
			got = fmt.Sprintf("% x", obj.Sections[0].Data)
		}
		if got != tt.want {
			t.Errorf("%q: %s, want %s", tt.src, got, tt.want)
		}
	}
	// A section of one byte is there without a name in it, and an empty one is not.
	if obj, msgs := assemble(t, "x.s", ".data\n.byte 7\n.rodata\n"); obj == nil || len(obj.Sections) != 1 || obj.Sections[0].Name != ".data" {
		t.Errorf("one byte in .data: %+v %s", obj, msgs)
	}
}

// FuzzAssemble looks for a file that makes the assembler panic, for any
// processor.
func FuzzAssemble(f *testing.F) {
	mistakes := []string{"mistakes.s", "mistakes2.s", "mistakes3.s", "scope.s", "simd_mistakes.s", "arm64/mistakes.s", "arm64/odd.s", "arm64/simd_mistakes.s", "riscv64/mistakes.s", "riscv64/odd.s"}
	for _, name := range slices.Concat(mistakes, good, goodARM64, goodRISCV64) {
		src, err := os.ReadFile(filepath.Join("testdata", name))
		if err != nil {
			f.Fatal(err)
		}
		f.Add(string(src))
	}
	f.Fuzz(func(t *testing.T, src string) {
		if strings.Contains(src, ".zero") {
			return // a small file may ask for much memory
		}
		assemble(t, "fuzz.s", src)
		assemble(t, "arm64/fuzz.s", src)
		assemble(t, "riscv64/fuzz.s", src)
	})
}
