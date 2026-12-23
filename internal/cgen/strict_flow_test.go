package cgen_test

import (
	"bytes"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/cgen"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/source"
)

// TestStrictFlow: a function of strict C has no jump and one return at its end. It
// has no variable and no statement for a flag that nothing asks, none for a result
// that has no size, and the return has the line of the one that the body ends with.
// covers: VR-2076 VR-2077 VR-2091 VR-2092
func TestStrictFlow(t *testing.T) {
	set := source.NewSet()
	file := set.Add(&source.File{Name: "a.vare", Content: []byte("one\ntwo\nthree\nfour\n")})
	line := func(n int) source.Pos {
		return file.Pos(strings.Index("one\ntwo\nthree\nfour\n", []string{"", "one", "two", "three", "four"}[n]))
	}
	empty := &lower.Struct{Name: "main_Empty"}
	yes, x := &lower.Local{Name: "yes", Type: lower.BoolType}, &lower.Local{Name: "x", Type: &lower.Ptr{Elem: lower.Int64Type}}
	a, b := &lower.Local{Name: "a", Type: empty}, &lower.Local{Name: "b", Type: empty}
	store := func(n int64) lower.Stmt { return &lower.Assign{Dst: &lower.Deref{Ptr: contents(x)}, Src: number(n)} }
	inner, outer := &lower.Label{Name: "inner", Used: true}, &lower.Label{Name: "outer", Used: true}
	when := func(then ...lower.Stmt) lower.Stmt { return &lower.If{Cond: contents(yes), Then: then} }
	for _, tt := range []struct {
		name   string
		result lower.Type
		body   []lower.Stmt
		want   string // between the braces, without the "(void)" of what is not used
	}{
		{"nothing", nil, nil, ""},
		{"never comes back", lower.Int64Type, []lower.Stmt{&lower.Panic{Kind: lower.Unreachable}}, `    vr_panic(ctx, 5, INT64_C(0), INT64_C(0), INT64_C(0)); /* Unreachable */
#line 1
    return (int64_t){0};
`},
		{"values without a size", empty, []lower.Stmt{when(&lower.Return{Value: contents(a)}), store(1), &lower.Return{Value: contents(b)}}, `    bool done = false;
    if (yes) {
        done = true;
    }
    if (!done) {
        *x = INT64_C(1);
    }
    return (main_Empty){0};
`},
		{"an early return behind else", lower.Int64Type, []lower.Stmt{&lower.If{Cond: contents(yes), Then: []lower.Stmt{store(1)}, Else: []lower.Stmt{&lower.Return{Value: number(2)}}}, &lower.Return{Value: number(3)}}, `    int64_t result = INT64_C(0);
    bool done = false;
    if (yes) {
        *x = INT64_C(1);
    } else {
        result = INT64_C(2);
        done = true;
    }
    if (!done) {
        result = INT64_C(3);
    }
    return result;
`},
		{"one return before a panic", nil, []lower.Stmt{when(store(1), &lower.Return{}), &lower.Panic{Kind: lower.Unreachable}}, `    bool done = false;
    if (yes) {
        *x = INT64_C(1);
        done = true;
    }
    if (!done) {
        vr_panic(ctx, 5, INT64_C(0), INT64_C(0), INT64_C(0)); /* Unreachable */
    }
`},
		{"a flag that nothing asks", nil, []lower.Stmt{
			&lower.Block{Label: outer, Stmts: []lower.Stmt{
				&lower.Block{Label: inner, Stmts: []lower.Stmt{when(&lower.Break{Label: outer}), &lower.Break{Label: inner}}},
				store(1),
			}}, store(2)}, `    bool left_outer = false;
    left_outer = false;
    {
        {
            if (yes) {
                left_outer = true;
            }
        }
        if (!left_outer) {
            *x = INT64_C(1);
        }
    }
    *x = INT64_C(2);
`},
		{"a loop of a condition alone", nil, []lower.Stmt{&lower.Loop{Label: inner, Body: []lower.Stmt{when(&lower.Break{Label: inner})}}}, `    while (!yes) {
    }
`},
		{"a loop of nothing", nil, []lower.Stmt{&lower.Loop{Label: inner}}, `    while (true) {
    }
`},
		{"the line of the return", lower.Int64Type, []lower.Stmt{&lower.Return{At: line(3), Value: number(1)}}, `#line 3
    return INT64_C(1);
`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := &lower.Func{Symbol: "main_f", Name: "main.f", HasBody: true, Pos: line(1), Result: tt.result, Params: []*lower.Local{context(), yes, x, a, b}, Body: tt.body}
			var out bytes.Buffer
			if err := cgen.Generate(&out, &lower.Program{Types: append(lower.BuiltinStructs(), empty), Funcs: []*lower.Func{f}}, cgen.Options{StrictC: true, Set: set}); err != nil {
				t.Fatal(err)
			}
			_, code, _ := strings.Cut(out.String(), "main_Empty b) {\n")
			code = regexp.MustCompile(`(?m)^    \(void\)\w+;\n`).ReplaceAllString(strings.TrimSuffix(code, "}\n"), "")
			if code != tt.want {
				t.Errorf("the function has\n%s\nwant\n%s", code, tt.want)
			}
		})
	}
}

// TestStrictSharedEnd: what stands before every return of a function, the same
// statements but for their lines, is written once, at its end. It is not when a jump
// leaves it, when the function also ends without a return, or when it can change what
// the function returns.
// covers: VR-2092
func TestStrictSharedEnd(t *testing.T) {
	set := source.NewSet()
	file := set.Add(&source.File{Name: "a.vare", Content: []byte("one\ntwo\nthree\n")})
	i64, raw := lower.Int64Type, lower.RawPtr
	ctx, yes, x, y := context(), &lower.Local{Name: "yes", Type: lower.BoolType}, &lower.Local{Name: "x", Type: &lower.Ptr{Elem: i64}}, &lower.Local{Name: "y", Type: &lower.Ptr{Elem: i64}}
	n, kept, other := &lower.Local{Name: "n", Type: i64}, &lower.Local{Name: "kept", Type: i64, Temp: true}, &lower.Local{Name: "other", Type: i64, Temp: true}
	bytesOf := func(n int64) lower.Type { return &lower.Ptr{Elem: &lower.Array{Len: n, Elem: lower.Int8Type}} }
	list := &lower.Local{Name: "list", Type: raw}
	callee := &lower.Func{Symbol: "main_g", Name: "main.g", Result: i64, Params: []*lower.Local{{Type: lower.ContextPtr}, {Type: i64}}}
	second := &lower.Func{Symbol: "main_h", Name: "main.h", Result: i64, Params: []*lower.Local{{Type: lower.ContextPtr}, {Type: i64}}}
	label := &lower.Label{Name: "l", Used: true}
	store := func(p *lower.Local, v lower.Expr) lower.Stmt {
		return &lower.Assign{Dst: &lower.Deref{Ptr: contents(p)}, Src: v}
	}
	calls := func(f *lower.Func, dst lower.Place, v int64) lower.Stmt {
		return &lower.CallStmt{Dst: dst, Fn: &lower.FuncAddr{Fn: f}, Args: []lower.Expr{contents(ctx), number(v)}}
	}
	clear := func(n int64) lower.Stmt {
		typ := bytesOf(n)
		return &lower.Assign{Dst: &lower.Deref{Ptr: &lower.Convert{To: typ, X: contents(list)}}, Src: &lower.Zero{Typ: typ.(*lower.Ptr).Elem}}
	}
	when := func(then ...lower.Stmt) lower.Stmt { return &lower.If{Cond: contents(yes), Then: then} }
	pop := func(field int) lower.Stmt {
		return &lower.Assign{Dst: &lower.FieldOf{X: &lower.Deref{Ptr: contents(ctx)}, Index: field}, Src: &lower.Zero{Typ: lower.ContextType.Fields[field].Type}}
	}
	route := slices.IndexFunc(lower.ContextType.Fields, func(f lower.Field) bool { return f.Name == "route" })
	fate := slices.IndexFunc(lower.ContextType.Fields, func(f lower.Field) bool { return f.Name == "fate" })
	one := func(s lower.Stmt) []lower.Stmt { return []lower.Stmt{s} }
	loop := func() lower.Stmt {
		return &lower.Loop{Label: label, Body: []lower.Stmt{store(x, number(1)), &lower.Break{Label: label}}}
	}
	for _, tt := range []struct {
		name   string
		a, b   []lower.Stmt
		va, vb lower.Expr // what the two ways return, or nil for the same number
		mark   string     // the C of the first statement
		want   int        // how often it stands in the function
	}{
		{"the same", one(store(x, number(9))), one(store(x, number(9))), nil, nil, "*x = INT64_C(9);", 1},
		{"on another line", one(&lower.Assign{At: file.Pos(0), Dst: &lower.Deref{Ptr: contents(x)}, Src: number(9)}), one(&lower.Assign{At: file.Pos(5), Dst: &lower.Deref{Ptr: contents(x)}, Src: number(9)}), nil, nil, "*x = INT64_C(9);", 1},
		{"another number", one(store(x, number(9))), one(store(x, number(8))), nil, nil, "*x = ", 2},
		{"another variable", one(store(x, number(9))), one(store(y, number(9))), nil, nil, " = INT64_C(9);", 2},
		{"another operation", one(store(x, &lower.Binary{Op: lower.Add, X: contents(n), Y: number(9)})), one(store(x, &lower.Binary{Op: lower.Sub, X: contents(n), Y: number(9)})), nil, nil, "*x = ", 2},
		{"another node", one(store(x, number(9))), one(store(x, contents(n))), nil, nil, "*x = ", 2},
		{"another function", one(calls(callee, nil, 1)), one(calls(second, nil, 1)), nil, nil, "(ctx, INT64_C(1));", 2},
		{"the same function", one(calls(callee, nil, 1)), one(calls(callee, nil, 1)), nil, nil, "main_g(ctx, INT64_C(1));", 1},
		{"a result that one has", one(calls(callee, nil, 1)), one(calls(callee, &lower.LocalRef{Local: n}, 1)), nil, nil, "main_g(ctx, INT64_C(1));", 2},
		{"another type", one(clear(8)), one(clear(9)), nil, nil, "list = ", 2},
		{"the same type, made twice", one(clear(8)), one(clear(8)), nil, nil, "list = ", 1},
		{"more statements inside", one(when(store(x, number(9)))), one(when(store(x, number(9)), store(x, number(9)))), nil, nil, "*x = ", 3},
		{"the same inside", one(when(store(x, number(9)))), one(when(store(x, number(9)))), nil, nil, "*x = ", 1},
		{"the last one alone", []lower.Stmt{store(x, number(9)), store(y, number(3))}, []lower.Stmt{store(x, number(8)), store(y, number(3))}, nil, nil, "*y = INT64_C(3);", 1},
		{"both statements", []lower.Stmt{store(x, number(9)), store(y, number(3))}, []lower.Stmt{store(x, number(9)), store(y, number(3))}, nil, nil, "*x = INT64_C(9);", 1},
		{"one way has more", []lower.Stmt{store(x, number(9)), store(y, number(3))}, one(store(y, number(3))), nil, nil, "*y = INT64_C(3);", 1},
		{"a loop, and what stands behind it", []lower.Stmt{loop(), store(y, number(3))}, []lower.Stmt{loop(), store(y, number(3))}, nil, nil, "*y = INT64_C(3);", 1},
		{"a loop", []lower.Stmt{loop(), store(y, number(3))}, []lower.Stmt{loop(), store(y, number(3))}, nil, nil, "while (", 2},
		{"a jump inside", one(when(loop())), one(when(loop())), nil, nil, "while (", 2},
		{"two numbers", one(store(x, number(9))), one(store(x, number(9))), number(1), number(2), "*x = INT64_C(9);", 1},
		{"two converted numbers", one(store(x, number(9))), one(store(x, number(9))), &lower.Convert{To: i64, X: &lower.Const{Typ: lower.Int32Type, Bits: 1}}, number(2), "*x = INT64_C(9);", 1},
		{"two variables of the compiler", one(store(x, number(9))), one(store(x, number(9))), contents(kept), contents(other), "*x = INT64_C(9);", 1},
		{"a variable and a number", one(store(x, number(9))), one(store(x, number(9))), contents(n), number(2), "*x = INT64_C(9);", 2},
		{"a value in memory", one(store(x, number(9))), one(store(x, number(9))), number(2), &lower.Load{X: &lower.Deref{Ptr: contents(x)}}, "*x = INT64_C(9);", 2},
		{"the step off the route", []lower.Stmt{store(x, number(9)), pop(route)}, []lower.Stmt{store(x, number(9)), pop(route)}, contents(n), number(2), "(*ctx).route = ", 1},
		{"what stands before it", []lower.Stmt{store(x, number(9)), pop(route)}, []lower.Stmt{store(x, number(9)), pop(route)}, contents(n), number(2), "*x = INT64_C(9);", 2},
		{"another field of the context", one(pop(fate)), one(pop(fate)), contents(n), number(2), "(*ctx).fate = ", 2},
	} {
		for _, end := range []string{"a return", "a panic", "a statement"} {
			t.Run(tt.name+", "+end, func(t *testing.T) {
				va, vb, result, want := tt.va, tt.vb, lower.Type(i64), tt.want
				if va == nil {
					va, vb = number(5), number(5)
				}
				back := func(v lower.Expr) lower.Stmt { return &lower.Return{Value: v} }
				body := []lower.Stmt{&lower.If{Cond: contents(yes), Then: append(slices.Clone(tt.a), back(va))}}
				switch end {
				case "a return":
					body = append(append(body, tt.b...), back(vb))
				case "a panic":
					body = append(body, when(append(slices.Clone(tt.b), back(vb))...), &lower.Panic{Kind: lower.Unreachable})
				default: // the function ends by running to its end: nothing is shared
					if tt.va != nil {
						t.Skip("a function without a result returns no value")
					}
					result, want = nil, 2
					if tt.name == "more statements inside" {
						want = 3
					}
					body = []lower.Stmt{when(append(slices.Clone(tt.a), back(nil))...), when(append(slices.Clone(tt.b), back(nil))...), store(y, number(7))}
				}
				f := &lower.Func{Symbol: "main_f", Name: "main.f", HasBody: true, Result: result, Params: []*lower.Local{ctx, yes, x, y, n, list}, Locals: []*lower.Local{kept, other}, Body: body}
				var out bytes.Buffer
				if err := cgen.Generate(&out, &lower.Program{Types: lower.BuiltinStructs(), Funcs: []*lower.Func{callee, second, f}}, cgen.Options{StrictC: true}); err != nil {
					t.Fatal(err)
				}
				code := out.String()
				code = code[strings.LastIndex(code, "main_f("):]
				if got := strings.Count(code, tt.mark); got != want {
					t.Errorf("%q stands %d times in the function, want %d:\n%s", tt.mark, got, want, code)
				}
			})
		}
	}
}

// TestStrictSetjmp: where a function calls setjmp, in whatever statement, the
// variables that strict C adds are volatile.
// covers: VR-2091
func TestStrictSetjmp(t *testing.T) {
	jump := &lower.Func{Symbol: "runtime_save", Name: "runtime.save", Extern: "_setjmp", Result: lower.Int32Type, Params: []*lower.Local{{Name: "buf", Type: lower.RawPtr}}}
	plain := &lower.Func{Symbol: "runtime_other", Name: "runtime.other", Extern: "other", Result: lower.Int32Type, Params: jump.Params}
	yes, x, buf := &lower.Local{Name: "yes", Type: lower.BoolType}, &lower.Local{Name: "x", Type: &lower.Ptr{Elem: lower.Int64Type}}, &lower.Local{Name: "buf", Type: lower.RawPtr}
	store := &lower.Assign{Dst: &lower.Deref{Ptr: contents(x)}, Src: number(1)}
	label := &lower.Label{Name: "l", Used: true}
	for _, tt := range []struct {
		name string
		in   func(s lower.Stmt) lower.Stmt
	}{
		{"alone", func(s lower.Stmt) lower.Stmt { return s }},
		{"then", func(s lower.Stmt) lower.Stmt {
			return &lower.If{Cond: contents(yes), Then: []lower.Stmt{s}, Else: []lower.Stmt{store}}
		}},
		{"else", func(s lower.Stmt) lower.Stmt {
			return &lower.If{Cond: contents(yes), Then: []lower.Stmt{store}, Else: []lower.Stmt{s}}
		}},
		{"a loop", func(s lower.Stmt) lower.Stmt { return &lower.Loop{Label: label, Body: []lower.Stmt{store, s}} }},
		{"a block", func(s lower.Stmt) lower.Stmt { return &lower.Block{Label: label, Stmts: []lower.Stmt{store, s}} }},
	} {
		for _, callee := range []*lower.Func{jump, plain} {
			t.Run(tt.name+", "+callee.Extern, func(t *testing.T) {
				f := &lower.Func{Symbol: "main_f", Name: "main.f", HasBody: true, Params: []*lower.Local{context(), yes, x, buf}, Body: []lower.Stmt{
					&lower.If{Cond: contents(yes), Then: []lower.Stmt{&lower.Return{}}},
					tt.in(&lower.CallStmt{Fn: &lower.FuncAddr{Fn: callee}, Args: []lower.Expr{contents(buf)}}),
				}}
				var out bytes.Buffer
				if err := cgen.Generate(&out, &lower.Program{Types: lower.BuiltinStructs(), Funcs: []*lower.Func{callee, f}}, cgen.Options{StrictC: true}); err != nil {
					t.Fatal(err)
				}
				want := "\n    bool done = false;\n"
				if callee == jump {
					want = "\n    bool volatile done = false;\n"
				}
				if !strings.Contains(out.String(), want) {
					t.Errorf("the function does not have %q:\n%s", want, out.String()[strings.Index(out.String(), "/* Functions. */"):])
				}
			})
		}
	}
}
