package amd64

import (
	"fmt"
	"strings"
	"testing"
)

// TestArguments has the place of every argument of a call in the convention of each
// system: the context, the address for a large result behind it, which is an m too, and
// the parameters. A result that is a number is in rax or xmm0 in both, which the tests of
// the package native that run code show.
// covers native: VR-1477
// covers native-windows: VR-3444 VR-3445
func TestArguments(t *testing.T) {
	tests := []struct {
		signature      string // the classes: i for an integer or a pointer, f for a float, m for a struct, 0 for no bytes
		linux, windows string
	}{
		{"", "", ""},
		{"i", "rdi", "rcx"},
		{"ii", "rdi rsi", "rcx rdx"},
		{"iiiiiiii", "rdi rsi rdx rcx r8 r9 [0] [8]", "rcx rdx r8 r9 [32] [40] [48] [56]"},
		{"f", "xmm0", "xmm0"},
		{"if", "rdi xmm0", "rcx xmm1"},
		{"ifif", "rdi xmm0 rsi xmm1", "rcx xmm1 r8 xmm3"},
		{"iffff", "rdi xmm0 xmm1 xmm2 xmm3", "rcx xmm1 xmm2 xmm3 [32]"},
		{"ifffi", "rdi xmm0 xmm1 xmm2 rsi", "rcx xmm1 xmm2 xmm3 [32]"},
		{"fffffffffi", "xmm0 xmm1 xmm2 xmm3 xmm4 xmm5 xmm6 xmm7 [0] rdi", "xmm0 xmm1 xmm2 xmm3 [32] [40] [48] [56] [64] [72]"},
		{"immmmmf", "rdi rsi rdx rcx r8 r9 xmm0", "rcx rdx r8 r9 [32] [40] [48]"},
		{"iiiiiifi", "rdi rsi rdx rcx r8 r9 xmm0 [0]", "rcx rdx r8 r9 [32] [40] [48] [56]"},
	}
	classes := map[rune]class{'i': classInt, 'f': classFloat, 'm': classMem}
	for _, tt := range tests {
		for name, of := range map[string]struct {
			abi  *abi
			want string
		}{"Linux": {&sysV, tt.linux}, "Windows": {&win64, tt.windows}} {
			w := of.abi.walk()
			var got []string
			for _, c := range tt.signature {
				got = append(got, w.next(classes[c]).name())
			}
			if g := strings.Join(got, " "); g != of.want {
				t.Errorf("%s: %q goes to %s, want %s", name, tt.signature, g, of.want)
			}
		}
	}
}

// name is the place as the tests write it.
func (l argLoc) name() string {
	switch {
	case l.stack >= 0:
		return fmt.Sprintf("[%d]", l.stack)
	case l.reg != NoReg:
		return l.reg.String()
	}
	return fmt.Sprintf("xmm%d", l.xreg)
}
