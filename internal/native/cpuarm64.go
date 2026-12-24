package native

import (
	"fmt"
	mathbits "math/bits"
	"strings"

	"github.com/rm4n0s/varemara/internal/cpu"
	"github.com/rm4n0s/varemara/internal/native/walk"
)

// What an arm64 processor has (SPEC §5.4) is no instruction of a program: Linux
// says it, in the word with the number 16 (AT_HWCAP) of the pairs that stand behind
// the environment when a program starts (SPEC §16.6). So a program without C keeps it
// where it starts, before anything is written over that memory, and one that uses C asks
// the C library.

// hwcaps are the bits of that word.
var hwcaps = []struct {
	feature cpu.Features
	bit     int
}{{cpu.NEON, 1}, {cpu.AES, 3}, {cpu.PMULL, 4}, {cpu.SHA2, 6}}

// featuresOf writes w0 = the bits of cpu.Features for the word in x1. It changes x2.
func featuresOf(src *strings.Builder) {
	src.WriteString("\tmov w0, 0\n")
	for _, c := range hwcaps {
		fmt.Fprintf(src, "\tubfx x2, x1, %d, 1\n\torr w0, w0, w2, lsl %d\n", c.bit, mathbits.TrailingZeros32(uint32(c.feature)))
	}
}

// featuresStackC is how much stack the function of cpuSourceC takes: its own 16 bytes,
// and for getauxval what the runtime counts for a function of the C library that does as
// little (//vare:stack in std/runtime/os_libc.vare). The one of cpuSourceARM64 takes none.
const featuresStackC = 16 + 512

// cpuSourceC is the function walk.FeaturesFunc of a program that uses C.
func cpuSourceC() string {
	var src strings.Builder
	fmt.Fprintf(&src, `
.text
.global %[1]s
%[1]s: // () uint32
	stp x29, x30, [sp, -16]!
	mov x29, sp
	mov x0, 16
	bl getauxval
	mov x1, x0
`, walk.FeaturesFunc)
	featuresOf(&src)
	src.WriteString("\tldp x29, x30, [sp], 16\n\tret\n")
	return src.String()
}

// cpuSourceARM64 is the function walk.FeaturesFunc of a program without C, and the
// function startChecked, where it starts: it keeps what the processor has, ends the
// program when that lacks one of the features need, and goes on at entry otherwise.
func cpuSourceARM64(need cpu.Features, entry string) string {
	texts := []string{"this program needs a processor with ", ", ", "\n"}
	var src strings.Builder
	fmt.Fprintf(&src, `
.bss
.align 4
vr_cpu_has: .zero 4
.text
.global %[1]s
%[1]s: // () uint32
	adrp x0, vr_cpu_has
	ldr w0, [x0, :lo12:vr_cpu_has]
	ret
%[2]s:
	ldr x3, [sp] // the arguments, whose table ends with a nil
	add x4, sp, 16
	add x4, x4, x3, lsl 3
.environment:
	ldr x3, [x4], 8
	cbnz x3, .environment
.pair:
	ldp x3, x1, [x4], 16
	cbz x3, .none
	cmp x3, 16
	b.ne .pair
	b .found
.none:
	mov x1, 0
.found:
`, walk.FeaturesFunc, startChecked)
	featuresOf(&src)
	fmt.Fprintf(&src, `	adrp x2, vr_cpu_has
	str w0, [x2, :lo12:vr_cpu_has]
	mov w19, %d
	bics w19, w19, w0
	b.ne .missing
	b %s
.missing:
	mov w20, 0 // whether a name is written
`, uint32(need), entry)
	write := func(n int) {
		fmt.Fprintf(&src, "\tadrp x1, vr_cpu_text%[1]d\n\tadd x1, x1, :lo12:vr_cpu_text%[1]d\n\tmov x2, %[2]d\n\tbl vr_cpu_write\n", n, len(texts[n]))
	}
	write(0)
	for i, name := range need.Names() {
		bit, _ := cpu.Parse(name)
		fmt.Fprintf(&src, "\ttst w19, %d\n\tb.eq .has%d\n\tcbz w20, .first%d\n", uint32(bit), i, i)
		write(1)
		fmt.Fprintf(&src, ".first%d:\n\tmov w20, 1\n", i)
		texts = append(texts, name)
		write(len(texts) - 1)
		fmt.Fprintf(&src, ".has%d:\n", i)
	}
	write(2)
	src.WriteString(`	mov x0, 2
	mov x8, 94 // exit_group
	svc 0
	udf 0
vr_cpu_write: // x2 bytes at x1, to the standard error output
	mov x0, 2
	mov x8, 64
	svc 0
	ret
.rodata
`)
	for i, text := range texts {
		fmt.Fprintf(&src, "vr_cpu_text%d: .ascii %q\n", i, text)
	}
	return src.String()
}
