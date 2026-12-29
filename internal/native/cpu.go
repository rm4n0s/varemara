package native

import (
	"fmt"
	"slices"
	"strings"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/asm"
	"github.com/rm4n0s/varemara/internal/cpu"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/native/walk"
	"github.com/rm4n0s/varemara/internal/source"
)

// What the processor has (SPEC §5.4) is asked by a function in assembly, which
// is a part of a program that uses lower.CPUFeatures or is built with -cpu. It
// returns the bits of cpu.Features. The registers of AVX count only when the
// system saves them, which xgetbv says.
const featuresCode = `
.text
.global ` + walk.FeaturesFunc + `
` + walk.FeaturesFunc + `: // () uint32
	push rbx
	xor r8d, r8d // the result
	xor eax, eax
	xor ecx, ecx
	cpuid
	mov r9d, eax // the last leaf
	mov eax, 1
	xor ecx, ecx
	cpuid
	mov r10d, ecx
	xor esi, esi // 1 when the ymm registers are saved
	test r10d, 0x8000000
	je .ymm // there is no xgetbv
	xor ecx, ecx
	xgetbv
	and eax, 6
	cmp eax, 6
	sete sil
.ymm:
`

// A featureBit says where the processor has the bit of a feature.
type featureBit struct {
	feature cpu.Features
	reg     string // what cpuid returned it in, as featuresCode keeps it
	bit     int
	ymm     bool // it counts only when the ymm registers are saved
}

// Those of the first leaf, then those of the one with the number 7.
var (
	leaf1 = []featureBit{
		{cpu.PCLMUL, "r10d", 1, false}, {cpu.SSSE3, "r10d", 9, false}, {cpu.SSE41, "r10d", 19, false},
		{cpu.SSE42, "r10d", 20, false}, {cpu.AES, "r10d", 25, false}, {cpu.AVX, "r10d", 28, true},
	}
	leaf7 = []featureBit{{cpu.AVX2, "ebx", 5, true}, {cpu.BMI2, "ebx", 8, false}, {cpu.SHA, "ebx", 29, false}}
)

// startChecked is the name of the entry of a program built with -cpu.
const startChecked = "vr_cpu_start"

// cpuObject assembles the function that asks the processor. With an entry it
// has the function startChecked too, where the program starts: it ends the
// program when the processor lacks one of the features need, and goes on at
// entry otherwise. It stands before all other code, since that may have the
// instructions. For Windows the function keeps rsi, as every function does there.
func cpuObject(need cpu.Features, entry string, windows bool) (*asm.Object, error) {
	var src strings.Builder
	first, last := featuresCode, "\tpop rbx\n\tret\n"
	if windows {
		first, last = strings.Replace(first, "\tpush rbx\n", "\tpush rbx\n\tpush rsi\n", 1), "\tpop rsi\n"+last
	}
	src.WriteString(first)
	bits := func(list []featureBit) {
		for _, b := range list {
			fmt.Fprintf(&src, "\tmov eax, %s\n\tshr eax, %d\n\tand eax, 1\n", b.reg, b.bit)
			if b.ymm {
				src.WriteString("\tand eax, esi\n")
			}
			fmt.Fprintf(&src, "\tneg eax\n\tand eax, %d\n\tor r8d, eax\n", uint32(b.feature))
		}
	}
	bits(leaf1)
	src.WriteString("\tcmp r9d, 7\n\tjb .done\n\tmov eax, 7\n\txor ecx, ecx\n\tcpuid\n")
	bits(leaf7)
	src.WriteString(".done:\n\tmov eax, r8d\n" + last)
	if entry != "" {
		code := checkLinux
		if windows {
			code = checkWindows
		}
		startCode(&src, need, entry, code)
	}

	return assembleCPU(asm.AMD64, src.String())
}

// assembleCPU assembles the code that asks the processor.
func assembleCPU(processor, src string) (*asm.Object, error) {
	set := source.NewSet()
	var diags source.Diagnostics
	o := asm.AssembleFor(processor, set.Add(&source.File{Name: "cpu.s", Content: []byte(src)}), &diags)
	if o == nil {
		return nil, errors.New(TagCPUCheckFailed, "the code that asks the processor has a mistake", "mistake", diags.List()[0].Msg)
	}
	return o, nil
}

// A checkCode has the instructions of startChecked that differ from one system to the
// other: the first ones, what is in front of the texts when a feature is missing, how a
// text is written (the format gets its number and its length), and the end of the program
// with 2, with the function that writes. They keep rbx and r12.
type checkCode struct{ first, missing, write, end string }

var checkLinux = checkCode{
	write: "\tlea rsi, [rel vr_cpu_text%d]\n\tmov edx, %d\n\tcall vr_cpu_write\n",
	end: `	mov eax, 231 // exit_group
	mov edi, 2
	syscall
	ud2
vr_cpu_write: // rdx bytes at rsi, to the standard error output
	mov eax, 1
	mov edi, 2
	syscall
	ret
`,
}

var checkWindows = checkCode{
	first: "\tand rsp, -16\n\tsub rsp, 32 // the room of the functions that are called\n",
	missing: `	mov ecx, -12 // STD_ERROR_HANDLE
	call GetStdHandle
	mov rsi, rax
`,
	write: "\tlea rdx, [rel vr_cpu_text%d]\n\tmov r8d, %d\n\tcall vr_cpu_write\n",
	end: `	mov ecx, 2
	call ExitProcess
	ud2
vr_cpu_write: // r8 bytes at rdx, to the handle in rsi
	sub rsp, 56
	mov rcx, rsi
	lea r9, [rsp + 48] // how many were written
	mov qword [rsp + 32], 0
	call WriteFile
	add rsp, 56
	ret
`,
}

// startCode writes the function startChecked.
func startCode(src *strings.Builder, need cpu.Features, entry string, code checkCode) {
	texts := []string{"this program needs a processor with ", ", ", "\n"}
	fmt.Fprintf(src, `
%s:
%s	call %s
	not eax
	and eax, %d
	jne .missing
	jmp %s
.missing:
	mov ebx, eax
%s	xor r12d, r12d // whether a name is written
`, startChecked, code.first, walk.FeaturesFunc, uint32(need), entry, code.missing)
	write := func(n int) { fmt.Fprintf(src, code.write, n, len(texts[n])) }
	write(0)
	for i, name := range need.Names() {
		bit, _ := cpu.Parse(name)
		fmt.Fprintf(src, "\ttest ebx, %d\n\tje .has%d\n\ttest r12d, r12d\n\tje .first%d\n", uint32(bit), i, i)
		write(1)
		fmt.Fprintf(src, ".first%d:\n\tmov r12d, 1\n", i)
		texts = append(texts, name)
		write(len(texts) - 1)
		fmt.Fprintf(src, ".has%d:\n", i)
	}
	write(2)
	src.WriteString(code.end + ".rodata\n")
	for i, text := range texts {
		fmt.Fprintf(src, "vr_cpu_text%d: .ascii %q\n", i, text)
	}
}

// addFeatures adds the function that asks the processor to the objects of the
// runtime, when the program p calls it or is checked for the features need, and
// what has to run in front of the entry then. It returns the symbol where the
// program starts. An object file has no entry, and nothing is checked there.
func (l *linker) addFeatures(p *lower.Program, objects Objects, need cpu.Features, entry string) (Objects, string, error) {
	if l.riscv64 {
		return objects, entry, nil // the code says that it has none
	}
	if need == 0 && !asksCPU(p) {
		return objects, entry, nil
	}
	var o *asm.Object
	var err error
	switch {
	case l.arm64 && l.darwin:
		// The same features as the Apple arm64 path of prelude_cpu.h.
		const features = cpu.NEON | cpu.AES | cpu.PMULL | cpu.SHA2
		o, err = assembleCPU(asm.ARM64, fmt.Sprintf(".text\n.global %[1]s\n%[1]s:\n mov w0, %d\n ret\n", walk.FeaturesFunc, uint32(features)))
	case l.arm64 && l.unit:
		o, err = assembleCPU(asm.ARM64, cpuSourceC())
	case l.arm64:
		o, err = assembleCPU(asm.ARM64, cpuSourceARM64(need, entry))
		entry = startChecked
	case need == 0:
		o, err = cpuObject(0, "", l.windows)
	default:
		if l.windows {
			for _, name := range []string{"ExitProcess", "GetStdHandle", "WriteFile"} {
				l.imported("kernel32.dll", name)
			}
		}
		o, err = cpuObject(need, entry, l.windows)
		entry = startChecked
	}
	if err != nil {
		return objects, entry, err
	}
	l.ids[walk.FeaturesFunc] = l.named(walk.FeaturesFunc)
	objects.Runtime = append(slices.Clone(objects.Runtime), o)
	return objects, entry, nil
}

// asksCPU reports whether a function of the program asks what the processor
// has: the lowering writes it as the whole body of one.
func asksCPU(p *lower.Program) bool {
	for _, f := range p.Funcs {
		if len(f.Body) != 1 {
			continue
		}
		if r, ok := f.Body[0].(*lower.Return); ok {
			if _, ok := r.Value.(*lower.CPUFeatures); ok {
				return true
			}
		}
	}
	return false
}

// TagCPUCheckFailed is the tag of the error of a compiler whose own assembly
// for the features of the processor cannot be assembled.
const TagCPUCheckFailed = "CPUCheckFailed"
