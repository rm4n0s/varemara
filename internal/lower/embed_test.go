package lower_test

import (
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/lower"
)

// TestEmbeddedFieldPath checks the lowering of "x.f" for a field of an
// embedded struct (SPEC §24.3): it is the path of fields that the checker
// found, written out, and a pointer on the way is followed with a load and
// a dereference; the layout is the one of a struct whose fields have names,
// so the fields of the lowered struct are the same.
func TestEmbeddedFieldPath(t *testing.T) {
	const decls = `package main

type Leaf struct{ v int }
type Mid struct {
	Leaf
	m int
}
type Top struct {
	Mid
	t int
}
type PtrMid struct{ *Mid }
type Outer struct {
	PtrMid
	o int
}

`
	tests := []struct {
		name string
		body string
		want []string // lines of the dump, in this order
		not  []string
	}{
		{"three deep", "return t.v", []string{"t.Mid.Leaf.v"}, nil},
		{"two deep by name", "return t.Mid.m", []string{"t.Mid.m"}, nil},
		{"through the pointer of the receiver", "return pt.v", []string{"(*pt).Mid.Leaf.v"}, nil},
		{"an embedded pointer", "return p.v", []string{"(*p.Mid).Leaf.v"}, nil},
		{"a pointer in the middle", "return o.v", []string{"(*o.PtrMid.Mid).Leaf.v"}, nil},
		{"a pointer in the middle and a pointer outside", "return po.m", []string{"(*(*po).PtrMid.Mid).m"}, nil},
		{"assigned", "t.v = 3\n\treturn 0", []string{"t.Mid.Leaf.v = 3"}, nil},
		{"assigned through a pointer", "po.v = 3\n\treturn 0", []string{"= 3"}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := decls + "func f(t Top, pt *Top, p PtrMid, o Outer, po *Outer) int {\n\t" + tt.body + "\n}\n"
			dump := lowerSource(t, src, lower.Options{NoBoundsCheck: true})
			body := dump[strings.Index(dump, "func main_f("):]
			if end := strings.Index(body, "\n}\n"); end >= 0 {
				body = body[:end]
			}
			at := 0
			for _, line := range tt.want {
				i := strings.Index(body[at:], line)
				if i < 0 {
					t.Fatalf("no %q after the ones before it:\n%s", line, body)
				}
				at += i + len(line)
			}
			for _, text := range tt.not {
				if strings.Contains(body, text) {
					t.Errorf("the function has %q:\n%s", text, body)
				}
			}
		})
	}
}

// TestEmbeddedStructLayout checks that the lowered struct of a type with an
// embedded field is the one of the same type with a field of that name: the
// same fields in the same order with the same types, so that the C compiler
// and the native backend lay them out alike.
func TestEmbeddedStructLayout(t *testing.T) {
	const src = `package main

type Base struct {
	id   int32
	name string
}

type Embedded struct {
	flag bool
	Base
	n int16
}

type Named struct {
	flag bool
	Base Base
	n    int16
}

type PtrEmbedded struct {
	flag bool
	*Base
}

type PtrNamed struct {
	flag bool
	Base *Base
}

//vare:packed
type PackedEmbedded struct {
	flag bool
	Base
}

//vare:packed
type PackedNamed struct {
	flag bool
	Base Base
}

func main() {
	var e Embedded
	var n Named
	var pe PtrEmbedded
	var pn PtrNamed
	var ke PackedEmbedded
	var kn PackedNamed
	_, _, _, _, _, _ = e, n, pe, pn, ke, kn
}
`
	dump := lowerSource(t, src, lower.Options{NoBoundsCheck: true})
	body := func(name string) string {
		start := strings.Index(dump, "type main_"+name+" ")
		if start < 0 {
			t.Fatalf("no type %s in the dump:\n%s", name, dump)
		}
		text := dump[start:]
		end := strings.Index(text, "\n}\n")
		return strings.TrimPrefix(text[:end], "type main_"+name+" ")
	}
	for _, pair := range [][2]string{{"Embedded", "Named"}, {"PtrEmbedded", "PtrNamed"}, {"PackedEmbedded", "PackedNamed"}} {
		if got, want := body(pair[0]), body(pair[1]); got != want {
			t.Errorf("%s is laid out as\n%s\nbut %s as\n%s", pair[0], got, pair[1], want)
		}
	}
	if got := body("Embedded"); !strings.Contains(got, "Base main_Base") {
		t.Errorf("the embedded field has no name of its type:\n%s", got)
	}
}
