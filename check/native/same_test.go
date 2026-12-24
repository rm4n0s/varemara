package native

import (
	"encoding/binary"
	"testing"

	"github.com/rm4n0s/varemara/check/lowered"
)

// TestSameWhenRun compares two pieces of code by running them. Those that differ in
// how many jumps and other instructions they take do the same, also when neither ends
// and the runs are stopped. Another number in memory, a loop that ends no more, and
// one that ends now are seen.
// covers: VR-1996
func TestSameWhenRun(t *testing.T) {
	const (
		load  = "\x48\x8b\x07"     // mov rax, [rdi]
		one   = "\x48\x83\xc0\x01" // add rax, 1
		two   = "\x48\x83\xc0\x02" // add rax, 2
		store = "\x48\x89\x07"     // mov [rdi], rax
		count = load + one + store // 10 bytes
		ret   = "\xc3"
		zero  = "\x48\x83\xc1\x00"             // add rcx, 0
		over  = "\xeb\x02\xc3\xc3"             // a jump over the rest of it
		turns = "\x48\xc7\xc1\x4c\x04\x00\x00" // mov rcx, 1100
		again = "\x48\x83\xe9\x01\x75\xf6"     // sub rcx, 1; jne to 4 bytes before them
	)
	jmp := func(distance int32) string {
		return "\xe9" + string(binary.LittleEndian.AppendUint32(nil, uint32(distance)))
	}
	for _, c := range []struct {
		name, code, other string
		same              bool
	}{
		{"the same code", count + ret, count + ret, true},
		{"a jump more in front of the end", jmp(5) + jmp(0) + count + ret, jmp(0) + jmp(0) + count + ret, true},
		{"a jump more in front of a loop without an end", jmp(5) + jmp(0) + count + jmp(-15), jmp(0) + jmp(0) + count + jmp(-15), true},
		{"a jump more in each turn of a loop without an end", jmp(5) + jmp(0) + count + jmp(-15), jmp(5) + jmp(0) + count + jmp(-20), true},
		{"a jump to itself, and two that go round", jmp(-5) + jmp(-5), jmp(0) + jmp(-10), true},
		{"an instruction less in each turn of a loop without an end", zero + count + jmp(-19), over + count + jmp(-19), true},
		{"an instruction less, and another number", zero + count + jmp(-19), over + load + two + store + jmp(-19), false},
		{"an instruction less in a long loop that ends", turns + zero + again + ret, turns + over + again + ret, true},
		{"an instruction less in a long loop, and another result", turns + zero + again + load + ret, turns + over + again + ret, false},
		{"an instruction less in a loop that writes when it has ended", turns + zero + again + count + count + count + jmp(-35), turns + over + again + count + count + count + jmp(-35), true},
		{"another number", count + ret, load + two + store + ret, false},
		{"another number in a loop without an end", count + jmp(-15), load + two + store + jmp(-15), false},
		{"a loop without an end that loads nothing", count + jmp(-15), count + jmp(-8), false},
		{"a loop that ends no more", count + jmp(0) + ret, count + jmp(-15) + ret, false},
		{"a loop that ends", count + jmp(-15) + ret, count + jmp(0) + ret, false},
		{"a loop of a jump alone that ends no more", jmp(0) + ret, jmp(-5) + ret, false},
		{"a loop of a jump alone that ends", jmp(-5) + ret, jmp(0) + ret, false},
		{"a loop of a jump alone in place of one that counts", count + jmp(-15), count + jmp(-5), false},
	} {
		if got := sameWhenRun(&lowered.Program{}, &Image{}, &lowered.Function{Result: &lowered.Type{Kind: lowered.Uint64}}, []byte(c.code), []byte(c.other), 0x1000); got != c.same {
			t.Errorf("%s: the same is %t", c.name, got)
		}
	}
}
