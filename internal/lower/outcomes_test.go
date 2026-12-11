package lower_test

import (
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/lower"
)

// TestOutcomes checks the list of the outcomes of a program (SPEC
// §10.3): a program that asks what never happened without naming a
// route has a constant array with every tag that it grows, in the order
// of the source, each with the route that names it, and the two
// functions of the runtime return that array and its length. A program
// that does not ask has no such array. The programs are lowered with
// the runtime of the compiler, so the test also says that
// runtime.Outcome has the fields that the lowering writes.
func TestOutcomes(t *testing.T) {
	tests := []struct {
		name string
		dir  string
		want []string // the routes of the list; nil for a program without one
	}{
		{
			"a program that calls Never without a route",
			"../../testdata/run/10.6-filters",
			[]string{"Guard.look.Spotted", "Guard.grab.Caught", "Guard.chase.LostSight", "Museum.steal.Stolen", "Museum.burn.Burned", "Museum.burn.Saved"},
		},
		{
			// The packages in the order of the imports; a generic
			// function once, a function literal by its name, and
			// nothing of a function that the program does not reach.
			"a program of two packages",
			"../../testdata/run/10.6-never",
			[]string{"Feed.Fed", "Feed.Refused", "Count.Counted", "Night.func1.Hooted", "Gate.toggle.Opened", "Gate.toggle.Closed", "knock.Opened"},
		},
		{"a program that grows and does not ask", "../../testdata/run/10.5-read", nil},
		{"a program without outcomes", "../../testdata/run/4.2-interfaces", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			prog, _ := loadProgram(t, tt.dir)
			var list *lower.Global
			for _, g := range prog.Globals {
				if g.Symbol == "runtime_outcomes" {
					list = g
				}
			}
			var listFn, countFn *lower.Func
			for _, fn := range prog.Funcs {
				switch fn.Symbol {
				case "runtime_outcomeList":
					listFn = fn
				case "runtime_outcomeCount":
					countFn = fn
				}
			}
			if tt.want == nil {
				if list != nil || listFn != nil || countFn != nil {
					t.Errorf("the program has a list of outcomes, or a function that returns it")
				}
				return
			}
			if list == nil || listFn == nil || countFn == nil {
				t.Fatalf("the program has no list of outcomes: list %v, functions %v and %v", list != nil, listFn != nil, countFn != nil)
			}
			if !list.ReadOnly {
				t.Errorf("the list is not constant data")
			}
			init, ok := list.Init.(*lower.StaticList)
			if !ok {
				t.Fatalf("the list starts with %T", list.Init)
			}
			var got []string
			for _, e := range init.Elems {
				pair, ok := e.(*lower.StaticList)
				if !ok || len(pair.Elems) != 2 {
					t.Fatalf("an outcome is %T", e)
				}
				tag, isTag := pair.Elems[0].(*lower.GlobalAddr)
				route, isRoute := pair.Elems[1].(*lower.StaticList)
				if !isTag || !isRoute || len(route.Elems) != 2 || !strings.HasSuffix(tag.Global.Symbol, "_tag") {
					t.Fatalf("an outcome is not the address of a tag and a string")
				}
				data, ok := route.Elems[0].(*lower.DataAddr)
				if !ok {
					t.Fatalf("the route of an outcome starts with %T", route.Elems[0])
				}
				got = append(got, string(data.Data.Bytes))
			}
			if strings.Join(got, " ") != strings.Join(tt.want, " ") {
				t.Errorf("the outcomes are\n  %s\nwant\n  %s", strings.Join(got, " "), strings.Join(tt.want, " "))
			}
			// The two bodies: the address of the list, and its length.
			if len(listFn.Body) != 1 || len(countFn.Body) != 1 {
				t.Fatalf("the bodies have %d and %d statements, want one each", len(listFn.Body), len(countFn.Body))
			}
			listRet, isRet := listFn.Body[0].(*lower.Return)
			countRet, isRet2 := countFn.Body[0].(*lower.Return)
			if !isRet || !isRet2 {
				t.Fatalf("the bodies are %T and %T, want a return each", listFn.Body[0], countFn.Body[0])
			}
			var returned *lower.Global
			if conv, ok := listRet.Value.(*lower.Convert); ok {
				if addr, ok := conv.X.(*lower.AddrOf); ok {
					if ref, ok := addr.X.(*lower.GlobalRef); ok {
						returned = ref.Global
					}
				}
			}
			if returned != list {
				t.Errorf("outcomeList does not return the address of the list")
			}
			if n, ok := countRet.Value.(*lower.Const); !ok || n.Bits != uint64(len(tt.want)) {
				t.Errorf("outcomeCount does not return %d", len(tt.want))
			}
		})
	}
}
