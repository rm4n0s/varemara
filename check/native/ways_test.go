package native

import "testing"

// TestWays builds a program with jumps, checks, divisions, shifts, floats and
// atomic operations: each function is shown, and with one instruction changed
// only where that makes no difference.
func TestWays(t *testing.T) {
	p, img := build(t, "ways")
	list := functions(p)
	if len(list) != 17 {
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

// TestWaysReasons looks at the reason that the validator gives for wrong code.
func TestWaysReasons(t *testing.T) {
	p, img := build(t, "ways")
	reasons(t, p, img, []wrong{
		{"sign", "setl al", "setge al", "jumps on", "if (%x < 0) {"},
		{"sign", "je ", "the opposite condition", "reads memory that the lowered form does not read", ""},
		{"sign", "je ", "a jump to a neighbour", "", ""},
		{"sum", "jmp ", "a jump to a neighbour", "", "call"},
		{"either", "test rax, rax", "taken out", "jumps on", "if "},
		{"divide", "cmp rcx, -1", "cmp rcx, 0", "divides by a number that may be -1", "/"},
		{"divide", "cqo", "taken out", "the upper half of what idiv divides is not the sign of the lower one", "(%a / %b)"},
		{"divide", "idiv rcx", "div rcx", "the upper half of what div divides is not zero", "(%a / %b)"},
		{"divide", "idiv rcx", "idiv rax", "and the lowered form does not", "(%a / %b)"},
		{"divide", "je ", "the opposite condition", "divides by a number that may be -1", "(%a / %b)"},
		{"unsigned", "xor rdx, rdx", "taken out", "the upper half of what div divides is not zero", "(%a / %b)"},
		{"unsigned", "div rcx", "idiv rcx", "the upper half of what idiv divides", "(%a / %b)"},
		{"shifts", "cmp rcx, rdx", "cmp rdx, rcx", "writes", ">>?"},
		{"shifts", "sbb rdx, rdx", "taken out", "writes", "<<?"},
		{"floats", "seta al", "setne al", "writes", "convert(float64, %z)"},
		{"floats", "mulsd xmm0, xmm1", "addsd xmm0, xmm1", "fadd64", "(%x * %y)"},
		{"floats", "setp cl", "setnp cl", "writes", "(%x != %y)"},
		{"convert", "js ", "a jump to a neighbour", "writes", "convert(float32, %n)"},
		{"convert", "jp ", "the opposite condition", "writes", "saturate("},
		{"convert", "jae ", "a jump to a neighbour", "come together in another order", "saturate("},
		{"SwapUint32", "xchg dword [r8], ecx", "taken out", "", "atomic"},
		{"SwapUint32", "xchg dword [r8], ecx", "another size", "", "atomic"},
		{"CompareAndSwapUint32", "sete al", "setne al", "writes", "atomic"},
		{"AddInt64", "add rax, rcx", "taken out", "writes", "atomic"},
		{"AndUint32", "jne ", "the opposite condition", "tries an atomic operation again on another condition", "atomic"},
		{"AndUint32", "jne ", "a jump to a neighbour", "tries an atomic operation again in another way", "atomic"},
	})
}
