package native

import (
	"fmt"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/check/lowered"
)

// TestNil builds a program with the safety profile, whose lowered form has the lines
// `notnil` and panics with the number of their place: each function is shown, and with
// one instruction changed only where that makes no difference.
//
// covers native: VR-3224
func TestNil(t *testing.T) {
	p, img := build(t, "nil")
	list := functions(p)
	notNil, places := 0, 0
	for _, f := range list {
		text := lowered.Text(f)
		notNil += strings.Count(text, "\tnotnil ")
		places += strings.Count(text, " at ")
		if v := Function(p, img, f); !v.Shown {
			t.Errorf("%s: %s", f.Text, v.String())
		}
	}
	if notNil < 6 || places < notNil+2 {
		t.Errorf("the program has %d lines `notnil` and %d places", notNil, places)
	}
	if !t.Failed() {
		allFaults(t, p, img)
	}
}

// TestNilReasons looks at the reason that the validator gives for wrong code: a pointer
// that is looked at the other way round, or another one, or not at all, and a panic with
// another number, which is that of its kind and of its place.
func TestNilReasons(t *testing.T) {
	p, img := build(t, "nil")
	// number is the instruction that loads the number of the first panic of a function.
	number := func(name string) (load, line string) {
		var find func(list []*lowered.Stmt) *lowered.Stmt
		find = func(list []*lowered.Stmt) *lowered.Stmt {
			for _, s := range list {
				if s.Op == lowered.Panic {
					return s
				}
				if in := find(s.Body); in != nil {
					return in
				}
			}
			return nil
		}
		s := find(p.Function("main_" + name).Body)
		if s == nil || s.At == 0 {
			t.Fatalf("%s has no panic with a place", name)
		}
		return fmt.Sprintf("mov eax, %d", s.Number()), s.String()
	}
	nilLoad, nilLine := number("read")
	divideLoad, divideLine := number("divide")
	reasons(t, p, img, []wrong{
		{"read", "test rax, rax", "taken out", "jumps on", "notnil %p at "},
		{"read", "jne ", "the opposite condition", "calls runtime_panicCheck, and the lowered form does not", ""},
		{"read", "jne ", "taken out", "", "notnil %p at "},
		{"read", nilLoad, "another number", "argument 2 of the call", nilLine},
		{"divide", divideLoad, "another number", "argument 2 of the call", divideLine},
	})
}
