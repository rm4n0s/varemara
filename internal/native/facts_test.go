package native

import (
	"bytes"
	"slices"
	"sync/atomic"
	"testing"

	"github.com/rm4n0s/varemara/internal/rewrite"
)

// TestRulesAndFacts: the generator of each processor asks the table of the rewrite rules
// that it was given, and notes the stack, the calls and the loops of a function when
// somebody wants the facts.
// covers: VR-2035 VR-3250
// covers native-arm64: VR-2035 VR-3250
// covers native-riscv64: VR-2035 VR-3250
func TestRulesAndFacts(t *testing.T) {
	for name, opts := range map[string]Options{"amd64": {}, "arm64": {ARM64: true}, "riscv64": {RISCV64: true}} {
		t.Run(name, func(t *testing.T) {
			prog := lowered(t, `package main

func twice(n int) int { return n * 2 }

func result(i int) int {
	sum := 0
	for k := 0; k < i; k++ {
		for sum < 100 {
			sum++
		}
		sum += twice(k) * 8
	}
	return sum
}
`)
			code := func(o Options) []byte {
				u, err := CompileUnitWith(prog, o)
				if err != nil {
					t.Fatal(err)
				}
				return u.Sections[0].Data
			}
			var used atomic.Int32
			asked, off, facts := opts, opts, Facts{}
			asked.Rules.Used = func(*rewrite.Rule) { used.Add(1) }
			asked.Facts = &facts
			off.Rules.Off = true
			plain := code(opts)
			if got := code(asked); !bytes.Equal(got, plain) || used.Load() == 0 {
				t.Errorf("%d rules were used, and the code is the same: %v", used.Load(), bytes.Equal(got, plain))
			}
			if bytes.Equal(code(off), plain) {
				t.Error("the code without the rules is the one with them")
			}
			i := slices.IndexFunc(facts.Funcs, func(f FuncFacts) bool { return f.Symbol == "main_result" })
			if i < 0 {
				t.Fatalf("no facts of main_result among those of %d functions", len(facts.Funcs))
			}
			f := facts.Funcs[i]
			if f.Size == 0 || f.Stack.Size < 16 || len(f.Flow.Calls) != 1 || f.Flow.Calls[0].Fn == nil || f.Flow.Calls[0].Fn.Symbol != "main_twice" {
				t.Errorf("the facts of main_result: %+v", f)
			}
			// The second loop stands in the first one.
			loops := f.Flow.Loops
			if len(loops) != 2 || len(loops[0].Back) != 1 || len(loops[1].Back) != 1 ||
				loops[0].Start >= loops[1].Start || loops[1].Start >= loops[1].Back[0] || loops[1].Back[0] >= loops[0].Back[0] {
				t.Errorf("the loops of main_result: %+v", loops)
			}
		})
	}
}
