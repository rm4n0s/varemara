package x86

import (
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/check/elf"
	"github.com/rm4n0s/varemara/check/testbuild"
)

// shapes returns the blocks of instructions of the shapes document: the lines
// of each.
func shapes(t *testing.T) [][]string {
	t.Helper()
	text, err := os.ReadFile(filepath.Join(testbuild.Root(t), "docs", "qualification", "SHAPES-native.md"))
	if err != nil {
		t.Fatal(err)
	}
	var blocks [][]string
	for _, part := range strings.Split(string(text), "```asm\n")[1:] {
		block, _, _ := strings.Cut(part, "```")
		var lines []string
		for line := range strings.Lines(block) {
			lines = append(lines, strings.TrimSpace(line))
		}
		blocks = append(blocks, lines)
	}
	if len(blocks) < 100 {
		t.Fatalf("the shapes document has %d blocks of instructions", len(blocks))
	}
	return blocks
}

// assemble gives text in the syntax of the shapes document to as, and returns
// the object file.
func assemble(t *testing.T, text string) *elf.File {
	t.Helper()
	testbuild.NeedTools(t, "as")
	dir := t.TempDir()
	in, out := filepath.Join(dir, "in.s"), filepath.Join(dir, "out.o")
	text = regexp.MustCompile(`\b(byte|word|dword|qword) \[`).ReplaceAllString(text, "$1 ptr [")
	text = regexp.MustCompile(`\[rel `).ReplaceAllString(text, "[rip + ")
	if err := os.WriteFile(in, []byte(".intel_syntax noprefix\n.text\n"+text), 0o644); err != nil {
		t.Fatal(err)
	}
	if msg, err := exec.Command("as", "--64", "-o", out, in).CombinedOutput(); err != nil {
		t.Fatalf("as: %v\n%s", err, msg)
	}
	f, err := elf.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// TestShapes assembles every block of the shapes document with as, decodes the
// bytes, and compares each instruction with the line of the document.
func TestShapes(t *testing.T) {
	blocks := shapes(t)
	var text strings.Builder
	label := regexp.MustCompile(`\.(\d)\b`)
	for n, lines := range blocks {
		fmt.Fprintf(&text, "block%d:\n", n)
		for _, line := range lines {
			line = regexp.MustCompile(`\[rel (\w+)\]`).ReplaceAllString(line, "[rel s_$1]")
			line = regexp.MustCompile(`^call ([a-z]\w{3,})$`).ReplaceAllString(line, "call s_$1")
			fmt.Fprintln(&text, label.ReplaceAllString(line, fmt.Sprintf(".Lb%d_$1", n)))
		}
	}
	text.WriteString("end:\n")
	f := assemble(t, text.String())
	code := f.Symbol("block0").Section
	names := map[uint64]string{}
	for _, r := range code.Relocs {
		names[r.Offset] = strings.TrimPrefix(r.Symbol.Name, "s_")
	}
	seen := map[string]bool{}
	for n, lines := range blocks {
		next := fmt.Sprintf("block%d", n+1)
		if n == len(blocks)-1 {
			next = "end"
		}
		from, to := f.Symbol(fmt.Sprintf("block%d", n)).Value, f.Symbol(next).Value
		insts, err := DecodeAll(code.Bytes[from:to], from)
		if err != nil {
			appErr, _ := errors.FromError(err)
			t.Errorf("block %d: %v: %v", n, err, appErr.Metadata)
			continue
		}
		// The label of a jump is the address of the instruction behind it.
		labels := map[string]string{}
		at := 0
		for _, line := range lines {
			if name, is := strings.CutSuffix(line, ":"); is {
				addr := to
				if at < len(insts) {
					addr = insts[at].Addr
				}
				labels[name] = fmt.Sprintf("0x%x", addr)
			} else {
				at++
			}
		}
		if at != len(insts) {
			t.Errorf("block %d has %d instructions, and %d were decoded", n, at, len(insts))
			continue
		}
		at = 0
		for _, line := range lines {
			if strings.HasSuffix(line, ":") {
				continue
			}
			inst := insts[at]
			at++
			got := inst.String()
			if name := names[inst.Addr+uint64(inst.ImmAt)]; name != "" && inst.ImmLen > 0 {
				got = regexp.MustCompile(`rel 0x\w+`).ReplaceAllString(got, "rel "+name)
				got = regexp.MustCompile(`^call 0x\w+`).ReplaceAllString(got, "call "+name)
			}
			want := label.ReplaceAllStringFunc(line, func(l string) string { return labels[l] })
			// A number of 64 bits without a sign is the same number with one.
			want = regexp.MustCompile(`\d{19,}`).ReplaceAllStringFunc(want, testbuild.Number)
			if got != want {
				t.Errorf("block %d: decoded %q, the document has %q", n, got, want)
			}
			seen[inst.Op.String()] = true
		}
	}
	for op := range numOps {
		// These three are named in the text of the document and in no block.
		if !seen[op.String()] && op != Subss && op != Mulss && op != Divss {
			t.Errorf("no block of the document has the instruction %s", op)
		}
	}
}

// TestNotInModel gives the decoder bytes that are no instruction of the shapes:
// ones that are cut off, and ones that a processor knows and the document does
// not have.
func TestNotInModel(t *testing.T) {
	for _, c := range []struct{ name, code string }{
		{"nothing", ""},
		{"a prefix alone", "48"},
		{"two bytes for the registers", "484889e5"},
		{"a prefix twice", "f3f3a4"},
		{"mov without its operands", "4889"},
		{"mov without its number", "b8010000"},
		{"a distance that is cut off", "488b85feffff"},
		{"nop", "90"},
		{"int3", "cc"},
		{"syscall", "0f05"},
		{"adc rax, rcx", "4811c8"},
		{"adc rax, 1", "4883d001"},
		{"add eax, ecx", "01c8"},
		{"add rax, [rcx]", "480301"},
		{"add [rcx], rax", "480101"},
		{"add rax, 1 in its short form", "480501000000"},
		{"add qword [rax], 1", "48830001"},
		{"and eax, 1", "83e001"},
		{"cmp al, cl", "38c8"},
		{"cmp rax, [rcx]", "483b01"},
		{"cmp eax, 1", "83f801"},
		{"test eax, eax", "85c0"},
		{"inc rax", "48ffc0"},
		{"rol rax, cl", "48d3c0"},
		{"rcl rax, cl", "48d3d0"},
		{"shl eax, cl", "d3e0"},
		{"shl rax, 3", "48c1e003"},
		{"imul rax, rcx, 8", "486bc108"},
		{"imul rcx", "48f7e9"},
		{"mul ecx", "f7e1"},
		{"div ecx", "f7f1"},
		{"cdq", "99"},
		{"mov ah, 1 as a register", "88e0"},
		{"sete ah", "0f94c4"},
		{"seto al", "0f90c0"},
		{"sete [rax]", "0f9400"},
		{"movzx rax, al", "480fb6c0"},
		{"movzx eax, ah", "0fb6c4"},
		{"movsx eax, al", "0fbec0"},
		{"movsxd eax, eax", "63c0"},
		{"mov rax, [rbp + rcx]", "488b440d00"},
		{"mov rax, [rsp + rcx]", "488b040c"},
		{"mov rax, [rcx*8]", "488b04cd00000000"},
		{"mov rax, [16]", "488b042510000000"},
		{"mov [rel x], 1", "48c7050000000001000000"},
		{"mov rax, fs:[0]", "6448c7c000000000"},
		{"lea eax, [rax]", "8d00"},
		{"lea of a register", "488dc0"},
		{"push of memory", "ff30"},
		{"jmp rax", "ffe0"},
		{"call [rax]", "ff10"},
		{"jo", "7000"},
		{"jns", "7900"},
		{"loop", "e200"},
		{"ret 8", "c20800"},
		{"repeated ret", "f3c3"},
		{"rep movsq", "f348a5"},
		{"movsb once", "a4"},
		{"repne movsb", "f2a4"},
		{"xadd without lock", "490fc100"},
		{"cmpxchg without lock", "490fb110"},
		{"lock add", "f04983000001"},
		{"lock xadd of registers", "f0480fc1c1"},
		{"xchg of registers", "4887c1"},
		{"movaps", "0f28c1"},
		{"movapd", "660f28c1"},
		{"movups", "0f1000"},
		{"movss", "f30f1000"},
		{"movsd of registers", "f20f10c1"},
		{"movq from memory", "66480f6e00"},
		{"movd xmm0, eax", "660f6ec0"},
		{"addsd from memory", "f20f5800"},
		{"addps", "0f58c1"},
		{"addpd", "660f58c1"},
		{"sqrtss", "f30f51c0"},
		{"minsd", "f20f5dc1"},
		{"comisd", "660f2fc1"},
		{"cvtsi2sd xmm0, eax", "f20f2ac0"},
		{"cvttsd2si eax, xmm0", "f20f2cc0"},
		{"cvtsd2si rax, xmm0", "f2480f2dc0"},
		{"cvttss2si rax, xmm0", "f3480f2cc0"},
		{"vaddsd", "c5fb58c1"},
		{"endbr64", "f30f1efa"},
	} {
		t.Run(c.name, func(t *testing.T) {
			code, err := hex.DecodeString(c.code)
			if err != nil {
				t.Fatal(err)
			}
			inst, err := Decode(code, 0x1000)
			appErr, ok := errors.FromError(err)
			if !ok {
				t.Fatalf("decoded as %s", inst.String())
			}
			if !appErr.HasRoute("Decode.NotInModel") || appErr.Metadata["address"] != uint64(0x1000) {
				t.Errorf("unexpected failure path: %s %v", appErr.Route(), appErr.Metadata)
			}
		})
	}
	_, err := DecodeAll([]byte{0x55, 0x48, 0x89, 0xe5, 0x90}, 0x1000)
	appErr, ok := errors.FromError(err)
	if !ok || !appErr.HasRoute("DecodeAll->Decode.NotInModel") || appErr.Metadata["address"] != uint64(0x1004) {
		t.Errorf("a function that ends in another instruction: %v", err)
	}
}

// TestEveryStart gives the decoder every three bytes, with others behind them,
// and compares what it takes with objdump: the length and the text of each.
func TestEveryStart(t *testing.T) {
	testbuild.NeedTools(t, "objdump")
	var code []byte
	var insts []Inst
	tail := []byte{0x24, 0x11, 0x22, 0x33, 0x44, 0x55, 0x66, 0x77, 0x08}
	add := func(front ...byte) {
		bytes := append(append([]byte{}, front...), tail...)
		inst, err := Decode(bytes, uint64(len(code)))
		if err != nil {
			return
		}
		insts = append(insts, inst)
		code = append(code, bytes[:inst.Len]...)
	}
	for _, front := range [][]byte{nil, {0x48}, {0x4c}, {0x49}, {0x4d}, {0x41}, {0x44}, {0x66}, {0x66, 0x48}, {0x66, 0x4d}, {0xf2},
		{0xf2, 0x4c}, {0xf2, 0x45}, {0xf3}, {0xf3, 0x49}, {0xf0}, {0xf0, 0x4d}, {0xf0, 0x66}, {0x66, 0x44}, {0x45}, {0x40}} {
		for a := range 256 {
			for b := range 256 {
				add(append(append([]byte{}, front...), byte(a), byte(b))...)
				if a == 0x0f {
					for c := range 256 {
						add(append(append([]byte{}, front...), byte(a), byte(b), byte(c))...)
					}
				}
			}
		}
	}
	want := testbuild.ObjdumpCode(t, code)
	wrong := 0
	for _, inst := range insts {
		if got := inst.String(); got != want[inst.Addr] {
			if wrong++; wrong <= 20 {
				t.Errorf("% x: decoded %q, objdump has %q", code[inst.Addr:inst.Next()], got, want[inst.Addr])
			}
		}
	}
	t.Logf("%d of %d instructions are the same", len(insts)-wrong, len(insts))
	if len(insts) < 10000 {
		t.Errorf("only %d instructions were decoded", len(insts))
	}
}
