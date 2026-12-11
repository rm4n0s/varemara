package types

import (
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/parser"
	"github.com/rm4n0s/varemara/internal/source"
)

// checkConfig checks one file with the configuration given and returns
// the result and the diagnostics, one a line.
func checkConfig(t *testing.T, conf *Config, src string) (*Result, []string) {
	t.Helper()
	set := source.NewSet()
	var diags source.Diagnostics
	file := set.Add(&source.File{Name: "a.vare", Content: []byte(src)})
	files := []*ast.File{parser.ParseFile(file, &diags)}
	if diags.Len() != 0 {
		t.Fatalf("the test source does not parse: %d diagnostics", diags.Len())
	}
	res := conf.Check(files, set, &diags)
	diags.Sort(set)
	var out strings.Builder
	if err := diags.Print(&out, set); err != nil {
		t.Fatal(err)
	}
	var lines []string
	if out.Len() > 0 {
		lines = strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
	}
	return res, lines
}

// A runtime with the type of the allocators and nothing else.
const allocatorRuntime = `package runtime

import "unsafe"

type Allocator interface {
	Alloc(size, align uintptr) unsafe.Pointer
	Free(p unsafe.Pointer)
}
`

// TestContextFields checks the type of the fields of the context that a
// program reads and assigns (SPEC §11.1): the interface Allocator of the
// package runtime that the package is checked with, which the messages
// call mem.Allocator; and what a package gets that is checked without a
// runtime, or with one that has no such type.
func TestContextFields(t *testing.T) {
	rt, diags := checkConfig(t, &Config{Path: RuntimePath}, allocatorRuntime)
	if len(diags) != 0 {
		t.Fatalf("the runtime has diagnostics:\n%s", strings.Join(diags, "\n"))
	}
	allocator := rt.Pkg.Scope().Lookup("Allocator").Type()
	bare, diags := checkConfig(t, &Config{Path: RuntimePath}, "package runtime\n\nfunc f() {}\n")
	if len(diags) != 0 {
		t.Fatalf("the runtime without the type has diagnostics:\n%s", strings.Join(diags, "\n"))
	}
	notType, diags := checkConfig(t, &Config{Path: RuntimePath}, "package runtime\n\nfunc Allocator() {}\n")
	if len(diags) != 0 {
		t.Fatalf("the runtime with a function Allocator has diagnostics:\n%s", strings.Join(diags, "\n"))
	}

	tests := []struct {
		name    string
		runtime *Package
		src     string
		want    []string
	}{
		{"read and assigned", rt.Pkg, `package p

func f() bool {
	a := context.allocator
	context.temp = a
	context.allocator, context.temp = context.temp, nil
	return context.allocator == context.temp
}

var start = context.allocator
`, nil},
		{"the name in a message", rt.Pkg, `package p

func f() {
	var n int = context.allocator
	context.temp = n
}
`, []string{
			"a.vare:4:14: cannot use context.allocator (variable of type mem.Allocator) as int value in variable declaration",
			"a.vare:5:17: cannot use n (variable of type int) as mem.Allocator value in assignment: int does not implement mem.Allocator (missing method Alloc)",
		}},
		{"without a runtime", nil, `package p

var a = context.allocator

func f() {
	context.temp = nil
	_ = context.other
}
`, []string{
			"a.vare:3:9: context.allocator needs the package runtime, which this package is checked without",
			"a.vare:6:2: context.temp needs the package runtime, which this package is checked without",
			"a.vare:7:14: context has no field other: its fields are context.allocator, context.temp, context.fate and context.cancel (SPEC §11.1)",
		}},
		{"a runtime without the type", bare.Pkg, `package p

var a = context.allocator
`, []string{
			"a.vare:3:9: context.allocator needs the package runtime, which this package is checked without",
		}},
		{"a runtime where Allocator is no type", notType.Pkg, `package p

var a = context.temp
`, []string{
			"a.vare:3:9: context.temp needs the package runtime, which this package is checked without",
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, got := checkConfig(t, &Config{Path: "p", Runtime: tt.runtime}, tt.src)
			if strings.Join(got, "\n") != strings.Join(tt.want, "\n") {
				t.Fatalf("diagnostics:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(tt.want, "\n"))
			}
			if len(tt.want) != 0 {
				return
			}
			// Every use of a field has the type of the runtime.
			uses := 0
			for e, tv := range res.Info.Types {
				if !isContextField(e) {
					continue
				}
				uses++
				if !Identical(tv.Type, allocator) {
					t.Errorf("%s has the type %s, want the Allocator of the runtime", ExprString(e), tv.Type)
				}
			}
			if uses == 0 {
				t.Error("no field of the context among the expressions of the result")
			}
		})
	}
}

// TestContextInRuntime checks that the package runtime uses its own
// Allocator for the fields of the context, also when the function that
// assigns one stands before the type and the type before what it needs:
// rt0 sets the heap before main runs. Its own messages have the plain
// name of the type.
func TestContextInRuntime(t *testing.T) {
	const src = `package runtime

import "unsafe"

var first = context.allocator

func rt0() {
	context.allocator = Heap()
	var n int = context.temp
	_ = n
}

func Heap() Allocator { return &theHeap }

var theHeap heap

type heap struct{}

func (h *heap) Alloc(size, align size_t) unsafe.Pointer { return nil }

type Allocator interface {
	Alloc(size, align size_t) unsafe.Pointer
}

type size_t = uintptr
`
	res, diags := checkConfig(t, &Config{Path: RuntimePath}, src)
	want := "a.vare:9:14: cannot use context.temp (variable of type Allocator) as int value in variable declaration"
	if len(diags) != 1 || diags[0] != want {
		t.Fatalf("diagnostics:\n%s\nwant:\n%s", strings.Join(diags, "\n"), want)
	}
	allocator := res.Pkg.Scope().Lookup("Allocator").Type()
	first := res.Pkg.Scope().Lookup("first").Type()
	if !Identical(first, allocator) {
		t.Errorf("the variable first has the type %s, want %s", first, allocator)
	}
}
