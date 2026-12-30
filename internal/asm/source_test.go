package asm

import (
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/source"
)

func TestToolSource(t *testing.T) {
	for _, tc := range []struct {
		arch     string
		apple    bool
		input    string
		expected []string
	}{
		{AMD64, false, ".section .note.pvh\n.long 10\n.section .boot\n.global boot, next\n.code32\nboot:\njmp 8:next\n.code64\nnext:\nret\n", []string{`.section .note.pvh,"a",@note`, `.section .boot,"ax",@progbits`, ".globl boot, next", "ljmpl $8, $next"}},
		{AMD64, true, ".global sum, another\nsum:\nret\nanother:\nret\n", []string{".globl _sum, _another"}},
		{AMD64, false, ".global sum\nsum:\n.loop:\nmov rax, qword [rel size]\njnz .loop\nret\n.data\nsize: .quad 10\n", []string{".globl sum", "sum.loop:", "qword ptr [rip + size]", "jnz sum.loop"}},
		{ARM64, true, ".global read\nread:\nadrp x0, data\nldr x0, [x0, :lo12:data]\nret\n.data\n.align 8\ndata: .quad 2\n", []string{"_read:", "_data@PAGE", "_data@PAGEOFF", ".balign 8"}},
		{RISCV64, false, ".global load\nload:\nld a0, [a1 + 8]\nsd a0, [rel size], t0\nret\n.data\nsize: .quad 3\n", []string{"ld a0, 8(a1)", "sd a0, size, t0"}},
		{AMD64, false, ".rodata\ntext: .asciz \"A//B\"\n.word 42\n", []string{".section .rodata", `.ascii "\101\057\057\102\000"`, ".short 42"}},
	} {
		file := source.NewSet().Add(&source.File{Name: "part.s", Content: []byte(tc.input)})
		var diags source.Diagnostics
		o := AssembleFor(tc.arch, file, &diags)
		if diags.Len() != 0 {
			t.Fatalf("invalid input %s", tc.input)
		}
		got := o.ToolSource(tc.apple, &diags)
		for _, want := range tc.expected {
			if !strings.Contains(got, want) || diags.Len() != 0 {
				t.Errorf("%s: missing %q in\n%s", tc.arch, want, got)
			}
		}
	}
}
