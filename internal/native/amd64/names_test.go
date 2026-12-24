package amd64_test

import (
	"fmt"
	"testing"

	"github.com/rm4n0s/varemara/internal/native/amd64"
)

// TestNames: an operand prints as the assembler reads it, and one that no processor
// has prints its number.
func TestNames(t *testing.T) {
	for _, tt := range []struct {
		x    fmt.Stringer
		want string
	}{
		{amd64.Label(3), "label3"},
		{amd64.Sym(4), "sym4"},
		{amd64.R15, "r15"},
		{amd64.Reg(16), "Reg(16)"},
		{amd64.Reg(17), "Reg(17)"},
		{amd64.GP{Reg: amd64.RAX, Width: 3}, "Reg(0)"},
		{amd64.GS, "gs"},
		{amd64.SReg(6), "SReg(6)"},
		{amd64.SReg(7), "SReg(7)"},
		{amd64.Ptr{Size: 3, Mem: amd64.MemB(amd64.RAX, 0)}, "Width(3) [rax]"},
		{amd64.MemSym(0, 8), "[rel sym0 + 8]"},
	} {
		if got := tt.x.String(); got != tt.want {
			t.Errorf("got %q, want %q", got, tt.want)
		}
	}
}

// TestLookupNoReg: a name that is nearly one of a register is none.
func TestLookupNoReg(t *testing.T) {
	for _, name := range []string{"ymm", "ymm1/", "ymm1:", "ymm16", "ymm20", "ymm/", "ymm:", "ymm010", "xmm16", "r16", "cr1"} {
		if r, ok := amd64.LookupReg(name); ok {
			t.Errorf("%s is the register %s", name, r)
		}
	}
}
