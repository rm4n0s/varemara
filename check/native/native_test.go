package native

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/check/elf"
	"github.com/rm4n0s/varemara/check/faults"
	"github.com/rm4n0s/varemara/check/lowered"
	"github.com/rm4n0s/varemara/check/meaning"
	"github.com/rm4n0s/varemara/check/testbuild"
	"github.com/rm4n0s/varemara/check/x86"
)

// read reads what a build left.
func read(t *testing.T, low, program string) (*lowered.Program, *Image) {
	t.Helper()
	p, err := lowered.ReadFile(low)
	if err != nil {
		t.Fatal(err)
	}
	file, err := elf.ReadFile(program)
	if err != nil {
		t.Fatal(err)
	}
	img, err := NewImage(file)
	if err != nil {
		t.Fatal(err)
	}
	return p, img
}

// build builds a program of testdata.
func build(t *testing.T, name string) (*lowered.Program, *Image) {
	t.Helper()
	testbuild.NeedNative(t)
	b := testbuild.Build(t, testbuild.Compiler(t), filepath.Join("testdata", name))
	return read(t, b.Lowered, b.Native)
}

// functions are the functions of the package main of a program.
func functions(p *lowered.Program) []*lowered.Function {
	return slices.DeleteFunc(slices.Clone(p.Functions), func(f *lowered.Function) bool {
		return !strings.HasPrefix(f.Name, "main_") && !strings.HasPrefix(f.Name, "sync__atomic_") || !f.HasBody
	})
}

// allFaults makes every fault of the functions. The validator reports each, but
// for those that make no difference: then the function does the same with some
// random numbers in its registers and its memory (concrete_test.go).
func allFaults(t *testing.T, p *lowered.Program, img *Image) {
	t.Helper()
	made, quiet := map[string]int{}, map[string]int{}
	for _, f := range functions(p) {
		name := meaning.Symbol(f)
		code, _ := img.Bytes(name)
		addr, _ := img.Address(name)
		insts, err := x86.DecodeAll(code, addr)
		if err != nil {
			t.Fatal(err)
		}
		for i, x := range faults.All(code, addr, insts) {
			if (testbuild.Race || testing.Short()) && i%10 != 0 {
				continue
			}
			made[x.Kind]++
			if v := Function(p, img.With(name, x.Code), f); !v.Shown {
				continue
			}
			quiet[x.Kind]++
			if !sameWhenRun(p, img, f, code, x.Code, addr) {
				t.Errorf("%s: instruction %d, %s: `%s` became `%s`, which makes a difference, and the validator does not see it",
					f.Text, x.Index, x.Kind, x.Was, x.Is)
			}
		}
	}
	for _, k := range faults.Kinds() {
		t.Logf("%5d of %-24s %5d not reported, and they make no difference", made[k], k+",", quiet[k])
	}
}

// TestStraight builds a program of functions without jumps: each is shown, and
// with one instruction changed it is not.
func TestStraight(t *testing.T) {
	p, img := build(t, "straight")
	list := functions(p)
	if len(list) != 13 {
		t.Errorf("the program has %d functions", len(list))
	}
	for _, f := range list {
		if v := Function(p, img, f); !v.Shown {
			t.Errorf("%s: %s", f.Text, v.String())
		}
	}
	if !t.Failed() {
		allFaults(t, p, img)
	}
}

// A wrong is a function with one instruction changed, and the reason that the
// validator has to give for one of the instructions that are so.
type wrong struct {
	name      string // of the function
	was, is   string // the instruction, or how it starts when a space stands behind it; and what it became, or the kind of the change
	why       string // a part of the reason
	statement string // the statement that the reason names, or ""
}

func reasons(t *testing.T, p *lowered.Program, img *Image, list []wrong) {
	t.Helper()
	for _, w := range list {
		t.Run(w.name+" "+w.is, func(t *testing.T) {
			f := p.Function("main_" + w.name)
			if f == nil {
				f = p.Function("sync__atomic_" + w.name)
			}
			if f == nil {
				t.Fatal("the program has no such function")
			}
			code, _ := img.Bytes(meaning.Symbol(f))
			addr, _ := img.Address(meaning.Symbol(f))
			insts, err := x86.DecodeAll(code, addr)
			if err != nil {
				t.Fatal(err)
			}
			said := ""
			for _, x := range faults.All(code, addr, insts) {
				if x.Was != w.was && (!strings.HasSuffix(w.was, " ") || !strings.HasPrefix(x.Was, w.was)) || x.Is != w.is && x.Kind != w.is {
					continue
				}
				v := Function(p, img.With(meaning.Symbol(f), x.Code), f)
				said += "\n" + v.String()
				if v.Shown || !strings.Contains(v.Why, w.why) || !strings.Contains(v.Why, w.statement) {
					continue
				}
				if v.Block == 0 || v.Addr < addr || v.Addr >= addr+uint64(len(code)) {
					t.Errorf("the verdict has block %d and the address %#x", v.Block, v.Addr)
				}
				return
			}
			if said != "" {
				t.Errorf("no verdict is %q in %q:%s", w.why, w.statement, said)
				return
			}
			t.Errorf("no fault makes `%s` of `%s`", w.is, w.was)
		})
	}
}

// TestStraightReasons looks at the reason that the validator gives for wrong
// code.
func TestStraightReasons(t *testing.T) {
	p, img := build(t, "straight")
	reasons(t, p, img, []wrong{
		{"integers", "sub rax, rcx", "sub rcx, rax", "returns", "return (%a - (%b * 3))"},
		{"integers", "imul rax, rcx", "taken out", "returns", "return (%a - (%b * 3))"},
		{"integers", "mov qword [rbp - 24], rdx", "mov qword [rbp - 16], rdx", "writes to (rbp + -16), and the lowered form to (rbp + -24)", ""},
		{"narrow", "movzx eax, word [rax]", "movzx eax, byte [rax]", "reads memory that the lowered form does not read", "return"},
		{"narrow", "xor rax, rcx", "xor rcx, rax", "returns", "return"},
		{"narrow", "movzx eax, al", "movzx esp, al", "the stack pointer becomes", "return"},
		{"compare", "setbe al", "seta al", "returns", "return (%a <= %b)"},
		{"swap", "mov qword [rax], rcx", "mov dword [rax], ecx", "writes 4 bytes, and the lowered form 8", "%frame.parent = (*%ctx).route"},
		{"global", "mov dword [rax], ecx", "mov byte [rax], cl", "writes 1 bytes, and the lowered form 4", "@main_counter = "},
		{"global", "neg rax", "not rax", "writes", "@main_counter = "},
		{"largeCopy", "mov ecx, 88", "mov ecx, 96", "copies memory that the lowered form does not read", ""},
		{"largeCopy", "mov ecx, 88", "mov ecx, 80", "writes 7, and the lowered form mem8[(mem64[(rbp + -24)] + 80)]", "%w = (*%p)"},
		{"calls", "mov rdi, qword [rbp - 136]", "taken out", "argument 1 of the call", "call fn(@main_move)"},
		{"calls", "mov rsi, qword [rbp - 144]", "mov rsi, qword [rbp - 136]", "the address for the result of the call", "call fn(@main_move)"},
		{"seven", "mov rax, qword [rbp + 24]", "mov rax, qword [rbp + 16]", "writes word 1 on the stack, and the lowered form word 2 on the stack", ""},
		{"masked", "mov rax, qword [rax]", "taken out", "does not read what the lowered form reads", "return ((*%p) & 0)"},
		{"integers", "leave", "ret", "returns with the stack pointer at", "return"},
		{"move", "sub rsp, r11", "sub r11, rsp", "the function starts with `sub r11, rsp`", ""},
	})
}

// TestFrame gives the checker functions whose places cannot be, and demands
// that it says so: the rule that makes the places is looked at by another one.
func TestFrame(t *testing.T) {
	p, err := lowered.ReadFile(filepath.Join("..", "lowered", "testdata", "everything.low"))
	if err != nil {
		t.Fatal(err)
	}
	f := p.Function("over there")
	good := newFrame(f, false)
	if why := good.problem(f); why != "" || good.vars[0] != -40 || good.params[2] != -24 {
		t.Fatalf("the frame is %+v: %s", good, why)
	}
	for _, c := range []struct {
		name   string
		change func(*frame)
		why    string
	}{
		{"a variable over a parameter", func(fr *frame) { fr.vars[0] = -32 }, "lie over each other"},
		{"a variable behind the end", func(fr *frame) { fr.vars[0] = -48 }, "outside the frame"},
		{"a variable at another multiple", func(fr *frame) { fr.vars[0] = -44; fr.end = -48 }, "multiple of its alignment"},
		{"a word over another", func(fr *frame) { fr.words[1].offset = -8 }, "lie over each other"},
		{"a variable of 32 bytes", func(fr *frame) { fr.align = 32 }, "needs a multiple of 32"},
	} {
		fr := newFrame(f, false)
		c.change(fr)
		if why := fr.problem(f); !strings.Contains(why, c.why) {
			t.Errorf("%s: %q", c.name, why)
		}
	}
}

// program makes a lowered program of the declarations that all blocks of the
// shapes document use and the function of one block.
func shapeBlocks(t *testing.T) (around string, blocks [][2]string) {
	t.Helper()
	text, err := os.ReadFile(filepath.Join(testbuild.Root(t), "docs", "qualification", "SHAPES-native.md"))
	if err != nil {
		t.Fatal(err)
	}
	_, rest, _ := strings.Cut(string(text), "```around\n")
	around, rest, _ = strings.Cut(rest, "```")
	for _, part := range strings.Split(rest, "```lowered\n")[1:] {
		low, asm, _ := strings.Cut(part, "```")
		_, asm, _ = strings.Cut(asm, "```asm\n")
		asm, _, _ = strings.Cut(asm, "```")
		blocks = append(blocks, [2]string{low, asm})
	}
	return around, blocks
}

// TestShapes compares the function of every block of the shapes document with
// the instructions beside it, which as assembled: the document and the
// validator say the same, without the compiler between them.
// covers: VR-1964 VR-1984
func TestShapes(t *testing.T) {
	around, blocks := shapeBlocks(t)
	p, img := assembleBlocks(t, around, blocks)
	for _, f := range p.Functions {
		if !f.HasBody {
			continue
		}
		if v := Function(p, img, f); !v.Shown {
			t.Errorf("%s: %s", f.Text, v.String())
		}
	}
}

// TestWrongShapes writes other instructions into a block of the shapes
// document. Each is code that does something else than the function, and that no
// change of one instruction makes.
func TestWrongShapes(t *testing.T) {
	around, blocks := shapeBlocks(t)
	for _, c := range []struct{ function, old, now, why string }{
		{"ifElse", "\tmov qword [rax], rcx\n.2:", "\ttest rdx, rdx\n\tje .2\n\tmov qword [rax], rcx\n.2:", "writes on a condition that the lowered form does not have"},
		{"ifElse", "\tjmp .2\n", "\ttest rdx, rdx\n\tje .2\n", "writes on a condition that the lowered form does not have"},
		{"ifElse", "\tjmp .2\n", "", "writes to memory where the lowered form does not"},
		{"loopAndBreak", "\tjmp .1\n", "\tjmp .2\n", "goes round without doing what the lowered form does"},
		{"loopAndBreak", "\tjmp .3\n", "\tjmp .1\n", "reads memory that the lowered form does not read"},
		{"atomicSwap", "\txchg dword [r8], ecx\n", "\ttest rdx, rdx\n\tje .1\n\txchg dword [r8], ecx\n.1:\n", "does an atomic operation where the lowered form does none"},
		{"atomicSwap", "\txchg dword [r8], ecx\n", "\tmov eax, dword [r8]\n\tmov dword [r8], ecx\n\tmov rcx, rax\n", "reads memory that the lowered form does not read"},
		{"atomicSwap", "\txchg dword [r8], ecx\n", "\txchg dword [r8], ecx\n\txchg dword [r8], ecx\n", "does an atomic operation where the lowered form does none"},
		{"atomicAnd", ".1:\n\tmov rdx, rax\n\tand rdx, rcx\n", "\tmov rdx, rax\n\tand rdx, rcx\n.1:\n", "tries an atomic operation again in another way"},
		{"atomicAnd", "\tjne .1\n", "", "writes to memory where the lowered form does not"},
		{"atomicAnd", "\tjne .1\n", "\tje .1\n", "tries an atomic operation again on another condition"},
		{"notNil", "\tjne .1\n", "\tje .1\n", "reads memory that the lowered form does not read"},
		{"notNil", "\ttest rax, rax\n", "\ttest rdx, rdx\n", "jumps on"},
		{"notNil", "\ttest rax, rax\n\tjne .1\n", "", "reads memory that the lowered form does not read"},
	} {
		t.Run(c.function+" "+strings.Join(strings.Fields(c.now), " "), func(t *testing.T) {
			changed := slices.Clone(blocks)
			i := slices.IndexFunc(changed, func(b [2]string) bool { return strings.HasPrefix(b[0], "func @"+c.function+" ") })
			if i < 0 || strings.Count(changed[i][1], c.old) != 1 {
				t.Fatalf("the document has no function %s with these instructions", c.function)
			}
			changed[i][1] = strings.Replace(changed[i][1], c.old, c.now, 1)
			p, img := assembleBlocks(t, around, changed)
			if v := Function(p, img, p.Function(c.function)); v.Shown || !strings.Contains(v.Why, c.why) {
				t.Errorf("%s", v.String())
			}
		})
	}
}

// assembleBlocks makes one program of all blocks, and assembles their
// instructions.
func assembleBlocks(t *testing.T, around string, blocks [][2]string) (*lowered.Program, *Image) {
	t.Helper()
	testbuild.NeedTools(t, "as")
	declared, check, _ := strings.Cut(around, "\ncheck ")
	low := "varemara lowered 2\nfile 1 \"shapes\"\n" + "type Context size 8 align 8 builtin {\n\troute ptr at 0\n}\n" + declared + "\n"
	asm := ".intel_syntax noprefix\n.text\n"
	for i, b := range blocks {
		low += b[0]
		name := regexp.MustCompile(`func @(\w+)`).FindStringSubmatch(b[0])[1]
		code := regexp.MustCompile(`\b(byte|word|dword|qword) \[`).ReplaceAllString(b[1], "$1 ptr [")
		code = regexp.MustCompile(`\[rel (\w+)\]`).ReplaceAllString(code, "[rip + $1]")
		code = regexp.MustCompile(`\.(\d)\b`).ReplaceAllString(code, fmt.Sprintf(".Lb%d_$1", i))
		asm += fmt.Sprintf(".globl \"%s\"\n.type \"%s\", @function\n\"%s\":\n%s.size \"%s\", . - \"%s\"\n", name, name, name, code, name, name)
	}
	count := func(word string) int { return strings.Count("\n"+low, "\n"+word+" ") }
	low += "check " + check + fmt.Sprintf("end %d %d %d %d\n", count("type"), count("data"), count("global"), count("func"))
	// The names that the instructions of as have too stand in quotes.
	asm = regexp.MustCompile(`\[rip \+ (\w+)\]`).ReplaceAllString(asm, `[rip + "$1"]`)
	dir := t.TempDir()
	in, out := filepath.Join(dir, "in.s"), filepath.Join(dir, "out.o")
	if err := os.WriteFile(in, []byte(asm), 0o644); err != nil {
		t.Fatal(err)
	}
	if msg, err := exec.Command("as", "--64", "-o", out, in).CombinedOutput(); err != nil {
		t.Fatalf("as: %v\n%s", err, msg)
	}
	p, err := lowered.Read([]byte(low))
	if err != nil {
		appErr, _ := errors.FromError(err)
		t.Fatalf("%v: %v", err, appErr.Metadata)
	}
	file, err := elf.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	img, err := NewImage(file)
	if err != nil {
		t.Fatal(err)
	}
	return p, img
}
