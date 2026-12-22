package lower_test

import (
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/source"
)

// TestErrorJSON checks what the lowering makes of err.Json(): a call of
// the function write of the package internal/errjson with the error and
// the allocator, and the error of the compiler when that function is not the one that it is written for.
// covers: VR-1585
func TestErrorJSON(t *testing.T) {
	const src = "package p\n\nfunc open() cant Missing { fail Missing(\"no\") }\n\nfunc f() {\n\te := open()\n\t_ = e.Json()\n}\n"
	const signature = "a function of the package internal/errjson does not have the signature that the compiler calls it with"
	const absent = "the program asks for the JSON of an error and has no function of the package internal/errjson that writes it"

	tests := []struct {
		name    string
		errjson string // the package internal/errjson, or "" for none
		runtime bool
		wantMsg string // the message of the error, or "" when it lowers
	}{
		{"a piece without the package", "", false, ""},
		{"no result", "package errjson\n\nfunc write(e error, a any) {}\n", false, signature},
		{"other parameters", "package errjson\n\nfunc write(e error) []byte { return nil }\n", false, signature},
		{"a string", "package errjson\n\nfunc write(e error, a any) string { return \"\" }\n", false, signature},
		{"a program without the package", "", true, absent},
		{"a program whose package has no such function", "package errjson\n\nfunc Write(e error, a any) []byte { return nil }\n", true, absent},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set := source.NewSet()
			var pkgs []lower.Package
			last := lower.Package{Path: "p"}
			text := src
			if tt.runtime {
				pkgs = append(pkgs, lower.Package{Path: "runtime", Result: checkPackage(t, set, "runtime.vare", smallRuntime+errorRuntime)})
				last.Path = "main"
				text = strings.Replace(src, "package p", "package main", 1) + "\nfunc main() { f() }\n"
			}
			if tt.errjson != "" {
				pkgs = append(pkgs, lower.Package{Path: lower.ErrJSONPath, Result: checkPackage(t, set, "errjson.vare", tt.errjson)})
			}
			last.Result = checkPackage(t, set, "p.vare", text)
			var diags source.Diagnostics
			prog, err := lower.Lower(append(pkgs, last), set, &diags, lower.Options{})
			if tt.wantMsg == "" {
				if err != nil {
					t.Fatal(err)
				}
				var out strings.Builder
				if err := lower.Dump(&out, prog); err != nil {
					t.Fatal(err)
				}
				for _, want := range []string{"call internal__errjson_write(ctx, ", "func internal__errjson_write(ctx *Context, e ptr, a Interface) Slice\n"} {
					if !strings.Contains(out.String(), want) {
						t.Errorf("the program has no %q:\n%s", want, out.String())
					}
				}
				return
			}
			appErr, ok := errors.FromError(err)
			if !ok {
				t.Fatalf("expected *errors.Error, got %T: %v", err, err)
			}
			if !appErr.HasRoute("Lower->") || !appErr.HasRoute("lowerer.errorCall->lowerer.jsonWriter.RuntimeMismatch") {
				t.Errorf("unexpected failure path: %s", appErr.Route())
			}
			if appErr.Message != tt.wantMsg {
				t.Errorf("message = %q, want %q", appErr.Message, tt.wantMsg)
			}
			if appErr.Metadata["function"] != "internal/errjson.write" || appErr.Metadata["want"] != "func(*Context, ptr, Interface) Slice" {
				t.Errorf("metadata = %v", appErr.Metadata)
			}
		})
	}
}

// errorRuntime is what smallRuntime needs for a program that has an
// error, and one function that asks for the tags an error from outside
// can have, as errors.FromJson does.
const errorRuntime = `
type Tag struct{ Name, Func, Pkg string }

type Site struct {
	Tag           *Tag
	Message, File string
	Line          int
	Fn            *FuncDesc
}

type Meta struct {
	Key  string
	Kind uint8
	Bits uint64
}

func newError(site *Site, metas *Meta, n int) error { return nil }

func freeError(e error) {}

func outsideTags() unsafe.Pointer { return nil }

func outsideTagCount() int { return 0 }
`

// TestOutsideTags checks that a program that reaches the functions of the
// runtime which give the tags has a list of the tags of the cant lists
// that it names, and that a program which does not reach them has none
// (SPEC §9.8).
func TestOutsideTags(t *testing.T) {
	const program = "package main\n\nfunc open() cant Missing, Locked { if true { fail Missing(\"no\") }\n fail Locked(\"no\") }\n\nfunc unused() cant Never { fail Never(\"no\") }\n\nfunc main() {\n\t_ = open()\n\tvar t tag = unused.Never\n\t_ = t\n}\n"
	tests := []struct {
		name string
		asks bool
		want int // the tags of the list
	}{
		{"a program that reads no error", false, 0},
		// The tag of a function that the program never calls is in the
		// list when the program names it: a client compares with the tags
		// of what a server does.
		{"a program that reads errors", true, 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runtime := smallRuntime + errorRuntime
			if tt.asks {
				runtime = strings.Replace(runtime, "func runMain() { started = false }", "func runMain() { started = outsideTags() == nil && outsideTagCount() == 0 }", 1)
			}
			set := source.NewSet()
			pkgs := []lower.Package{
				{Path: "runtime", Result: checkPackage(t, set, "runtime.vare", runtime)},
				{Path: "main", Result: checkPackage(t, set, "main.vare", program)},
			}
			var diags source.Diagnostics
			prog, err := lower.Lower(pkgs, set, &diags, lower.Options{})
			if err != nil {
				t.Fatal(err)
			}
			got := 0
			for _, g := range prog.Globals {
				if g.Symbol == "runtime_outside_tags" {
					array, ok := g.Type.(*lower.Array)
					if !ok {
						t.Fatalf("the list has the type %s", g.Type)
					}
					got = int(array.Len)
				}
			}
			if got != tt.want {
				t.Errorf("%d tags in the list, want %d", got, tt.want)
			}
		})
	}
}
