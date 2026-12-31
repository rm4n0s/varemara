package asm

import (
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/source"
)

func TestToolSource(t *testing.T) {
	for _, tc := range []struct {
		arch     string
		dialect  SourceDialect
		input    string
		expected []string
	}{
		{AMD64, SourceELF, ".section .note.pvh\n.long 10\n.section .boot\n.global boot, next\n.code32\nboot:\njmp 8:next\n.code64\nnext:\nret\n", []string{`.section .note.pvh,"a",@note`, `.section .boot,"ax",@progbits`, ".globl boot, next", "ljmpl $8, $next"}},
		{AMD64, SourceMachO, ".global sum, another\nsum:\nret\nanother:\nret\n", []string{".globl _sum, _another"}},
		{AMD64, SourceELF, ".global sum\nsum:\n.loop:\nmov rax, qword [rel size]\njnz .loop\nret\n.data\nsize: .quad 10\n", []string{".globl sum", "sum.loop:", "qword ptr [rip + size]", "jnz sum.loop"}},
		{ARM64, SourceMachO, ".global read\nread:\nadrp x0, data\nldr x0, [x0, :lo12:data]\nret\n.data\n.align 8\ndata: .quad 2\n", []string{"_read:", "_data@PAGE", "_data@PAGEOFF", ".balign 8"}},
		{RISCV64, SourceELF, ".global load\nload:\nld a0, [a1 + 8]\nsd a0, [rel size], t0\nret\n.data\nsize: .quad 3\n", []string{"ld a0, 8(a1)", "sd a0, size, t0"}},
		{AMD64, SourceELF, ".rodata\ntext: .asciz \"A//B\"\n.word 42\n", []string{".section .rodata", `.ascii "\101\057\057\102\000"`, ".short 42"}},
		{AMD64, SourceMachO, ".rodata\n.quad f\n.section .init_array\n.quad f\n.section .data.rel.ro\n.quad f\n.section .note.pointers\n.quad f\n", []string{".section __DATA,__const", ".section __DATA,__mod_init_func,mod_init_funcs", ".section __DATA,__note.pointers"}},
		{AMD64, SourceMachO, ".section .hot\nret\n.section .bssdata\n.quad 42\n.section .bss.stack\n.align 64\n.zero 64\n.section .state\n.quad 5\n.section .note.meta\n.long 1\n", []string{".section __TEXT,__hot,regular,pure_instructions", ".section __DATA,__bssdata\n", ".section __DATA,__bss.stack,zerofill", ".balign 64", ".section __DATA,__state", ".section __TEXT,__note.meta"}},
		{ARM64, SourceMachO, ".section .text\nret\n.section .rodata\n.byte 1\n.section .data\n.byte 2\n.section .bss\n.zero 8\n", []string{".section __TEXT,__text,regular,pure_instructions", ".section __TEXT,__const", ".section __DATA,__data", ".section __DATA,__bss,zerofill"}},
		{AMD64, SourceCOFF, ".section .code\nret\n.section .extra\n.byte 1\n.section .bss.own\n.zero 4\n.section .rodata.own\n.byte 2\n.rodata\n.byte 3\n", []string{`.section .code,"xr"`, `.section .extra,"dw"`, `.section .bss.own,"bw"`, `.section .rodata.own,"dr"`, `.section .rdata,"dr"`}},
	} {
		file := source.NewSet().Add(&source.File{Name: "part.s", Content: []byte(tc.input)})
		var diags source.Diagnostics
		o := AssembleFor(tc.arch, file, &diags)
		if diags.Len() != 0 {
			t.Fatalf("invalid input %s", tc.input)
		}
		got := o.ToolSource(tc.dialect, &diags)
		for _, want := range tc.expected {
			if !strings.Contains(got, want) || diags.Len() != 0 {
				t.Errorf("%s: missing %q in\n%s", tc.arch, want, got)
			}
		}
	}
}

func TestMachSectionName(t *testing.T) {
	for _, name := range []string{".abcdefghijklmn", ".abcdefghijklmno"} {
		file := source.NewSet().Add(&source.File{Name: "part.s", Content: []byte(".section " + name + "\n.byte 1\n")})
		var diags source.Diagnostics
		o := AssembleFor(AMD64, file, &diags)
		if diags.Len() != 0 {
			t.Fatalf("invalid input %s", name)
		}
		got := o.ToolSource(SourceMachO, &diags)
		if name == ".abcdefghijklmn" {
			if diags.Len() != 0 || !strings.Contains(got, "__DATA,__abcdefghijklmn\n") {
				t.Errorf("16-byte section name: %q, %v", got, diags.List())
			}
		} else if got != "" || diags.Len() != 1 || diags.List()[0].Msg != "Mach-O section name for "+name+" exceeds 16 bytes" {
			t.Errorf("17-byte section name: %q, %v", got, diags.List())
		}
	}
}
