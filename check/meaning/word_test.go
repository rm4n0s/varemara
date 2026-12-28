package meaning

import (
	"testing"

	"github.com/rm4n0s/varemara/check/lowered"
	"github.com/rm4n0s/varemara/check/x86"
)

// TestShortAddresses: an address of 32 bits is worked out with 64, and what a program
// asks of its number is asked of the lowest 32.
// covers c: VR-3395
func TestShortAddresses(t *testing.T) {
	numbers := numberTypes(t)
	const near, far = 0x1000, 0x5_0000_1000 // the same 32 bits
	for _, c := range []struct {
		size        int64
		same        uint64 // near == far
		back        uint64 // far as a uint32
		wide, again uint64 // far as a uint64, and as another address
	}{
		{8, 0, near, far, far},
		{4, 1, near, near, far},
	} {
		at := lowered.Address(c.size)
		for _, v := range []struct {
			what string
			got  uint64
			want uint64
		}{
			{"==", try(func(m *Meaning, x, y *x86.Term) *x86.Term {
				return m.Binary(&lowered.Expr{Op: lowered.Binary, Word: "==", Type: numbers["bool"], X: &lowered.Expr{Type: at}, Y: &lowered.Expr{Type: at}}, x, y)
			}, near, far), c.same},
			{"a uint32", try(func(m *Meaning, x, _ *x86.Term) *x86.Term { return m.Convert(numbers["uint32"], at, x) }, far, 0), c.back},
			{"a uint64", try(func(m *Meaning, x, _ *x86.Term) *x86.Term { return m.Convert(numbers["uint64"], at, x) }, far, 0), c.wide},
			{"another address", try(func(m *Meaning, x, _ *x86.Term) *x86.Term { return m.Convert(at, at, x) }, far, 0), c.again},
		} {
			if v.got != v.want {
				t.Errorf("an address of %d bytes, %s: %#x, want %#x", c.size, v.what, v.got, v.want)
			}
		}
	}
}

// TestSymbol: two modules may each have a function of one name.
func TestSymbol(t *testing.T) {
	for want, f := range map[string]*lowered.Function{
		"env write":  {Name: "main_put", Module: "env", Extern: "write"},
		"write":      {Name: "main_write", Extern: "write"},
		"main_count": {Name: "main_count"},
		"count":      {Name: "main_count", Export: "count"},
	} {
		if got := Symbol(f); got != want {
			t.Errorf("%s: %q, want %q", f.Name, got, want)
		}
	}
}
