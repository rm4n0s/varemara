package profile_test

import (
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/build"
)

// TestNeverReturns: which bodies of a panic handler never come to their end.
//
// covers: VR-2057 VR-3239
func TestNeverReturns(t *testing.T) {
	for _, tt := range []struct {
		name, body string
		ends       bool
	}{
		{"an endless loop", "for { }", false},
		{"runtime.Exit", "runtime.Exit(2)", false},
		{"os.Exit in parentheses", "(os.Exit)(2)", false},
		{"a function without a body", "stop()", false},
		{"nothing", "", true},
		{"another function", "other()", true},
		{"a function value", "f := runtime.Exit; f(2)", true},
		{"a panic", `panic("again")`, true},
		{"a loop with a condition", "for p.Line > 0 { }", true},
		{"a loop with a break", "for { if p.Line > 0 { break } }", true},
		{"a break of a loop inside", "for { for { break } }", false},
		{"a break with the label of the loop", "out: for { for { break out } }", true},
		{"both sides of an if", "if p.Line > 0 { stop() } else { for { } }", false},
		{"an if without an else", "if p.Line > 0 { stop() }", true},
		{"an else if", "if p.Line > 0 { stop() } else if p.Line < 0 { stop() } else { stop() }", false},
		{"one side of an if", "if p.Line > 0 { stop() } else { other() }", true},
		{"every clause of a switch", "switch p.Line { case 1: stop(); case 2: other(); fallthrough; default: stop() }", false},
		{"a switch without a default", "switch p.Line { case 1: stop() }", true},
		{"a break in a clause", "switch p.Line { case 1: if p.A > 0 { break }; stop(); default: stop() }", true},
		{"a clause that ends", "switch p.Line { case 1: other(); default: stop() }", true},
		{"a type switch", "switch v.(type) { case int: stop(); default: stop() }", false},
		{"a block", "{ other(); stop() }", false},
		{"something behind the end", "stop(); other()", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			dir := program(t, map[string]string{"main.vare": `package main

import (
	"os"
	"runtime"
)

var v any

//vare:extern
//vare:noreturn
func stop()

func other() { os.Getpid() }

//vare:panic
func onPanic(p *runtime.Panic) { ` + tt.body + ` }

func main() { println(v == nil) }
`})
			got := check(t, build.Options{Dir: dir})
			if ends := strings.Contains(got, "the panic handler onPanic comes to its end"); ends != tt.ends || !ends && got != "" {
				t.Errorf("got %q, want an end: %t", got, tt.ends)
			}
		})
	}
}

// TestPanicIsNoCycle: what a panic does is no call for SP-2, so a panic handler may call
// a function that can panic, and that function runs in the program too.
//
// covers: VR-3229
func TestPanicIsNoCycle(t *testing.T) {
	dir := program(t, map[string]string{"main.vare": `package main

import "runtime"

//vare:panic
func onPanic(p *runtime.Panic) {
	look(p.Line)
	for {
	}
}

func look(n int) {
	if n < 0 {
		panic("a line below zero")
	}
}

func main() {
	context.allocator = nil
	look(1)
}
`})
	if got := check(t, build.Options{Dir: dir, Profile: "safety"}); got != "" {
		t.Errorf("got %s", got)
	}
}
