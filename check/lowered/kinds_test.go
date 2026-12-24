package lowered

import (
	"fmt"
	"strings"
	"testing"
)

// parse reads a program of these lines, between the first one and the last one.
func parse(t *testing.T, lines string) *Program {
	t.Helper()
	count := func(word string) int { return strings.Count("\n"+lines, "\n"+word+" ") }
	text := fmt.Sprintf("%s\n%send %d %d %d %d\n", firstLine, lines, count("type"), count("data"), count("global"), count("func"))
	p, err := Read([]byte(text))
	if err != nil {
		t.Fatalf("%s\n%s", said(err), lines)
	}
	return p
}

const kindTypes = `file 1 "x"
type Pair size 16 align 8 {
	small int8 at 0
	wide int64 at 8
}
type Odd size 9 align 1 packed {
	small int8 at 0
	wide int64 at 1
}
type Nothing size 0 align 1 {
}
type A size 24 align 8 slice int64 {
	data *int64 at 0
	len int64 at 8
	cap int64 at 16
}
type B size 24 align 8 slice int64 {
	data *int64 at 0
	len int64 at 8
	cap int64 at 16
}
type C size 24 align 8 slice int32 {
	data *int32 at 0
	len int64 at 8
	cap int64 at 16
}
type D size 24 align 8 dynamic int64 {
	data *int64 at 0
	len int64 at 8
	cap int64 at 16
}
type AA size 24 align 8 slice A {
	data *A at 0
	len int64 at 8
	cap int64 at 16
}
type BB size 24 align 8 slice B {
	data *B at 0
	len int64 at 8
	cap int64 at 16
}
type R size 24 align 8 slice R {
	data *R at 0
	len int64 at 8
	cap int64 at 16
}
type S size 24 align 8 slice S {
	data *S at 0
	len int64 at 8
	cap int64 at 16
}
type T size 24 align 8 slice *T {
	data **T at 0
	len int64 at 8
	cap int64 at 16
}
`

// TestKinds says of a type of each kind how large it is, where it may lie, and what
// it is.
func TestKinds(t *testing.T) {
	var lines strings.Builder
	list := []struct {
		text        string
		size, align int64
		is          string // of: signed, integer, float, address, aggregate, scalar
	}{
		{"int8", 1, 1, "signed integer scalar"},
		{"int16", 2, 2, "signed integer scalar"},
		{"int32", 4, 4, "signed integer scalar"},
		{"int64", 8, 8, "signed integer scalar"},
		{"uint8", 1, 1, "integer scalar"},
		{"uint16", 2, 2, "integer scalar"},
		{"uint32", 4, 4, "integer scalar"},
		{"uint64", 8, 8, "integer scalar"},
		{"float32", 4, 4, "float scalar"},
		{"float64", 8, 8, "float scalar"},
		{"bool", 1, 1, "scalar"},
		{"ptr", 8, 8, "address scalar"},
		{"*int8", 8, 8, "address scalar"},
		{"func(int8, *Pair) void", 8, 8, "address scalar"},
		{"[3]int16", 6, 2, "aggregate"},
		{"[0]int64", 0, 8, "aggregate"},
		{"[2][3]Pair", 96, 8, "aggregate"},
		{"Pair", 16, 8, "aggregate"},
		{"Odd", 9, 1, "aggregate"},
		{"Nothing", 0, 1, "aggregate"},
	}
	for i, k := range list {
		fmt.Fprintf(&lines, "global @g%d %s\n", i, k.text)
	}
	p := parse(t, kindTypes+lines.String()+"func @f \"f\" () void\n")
	check := func(x *Type, size, align int64, is string) {
		t.Helper()
		var have []string
		for _, w := range []struct {
			word string
			is   bool
		}{{"signed", x.Signed()}, {"integer", x.Integer()}, {"float", x.Float()}, {"address", x.Address()}, {"aggregate", x.Aggregate()}, {"scalar", x.scalar()}} {
			if w.is {
				have = append(have, w.word)
			}
		}
		if got := strings.Join(have, " "); x.Size() != size || x.Align() != align || got != is {
			t.Errorf("%s has %d bytes at multiples of %d and is %q, want %d, %d and %q", x, x.Size(), x.Align(), got, size, align, is)
		}
	}
	for i, k := range list {
		x := p.Global(fmt.Sprintf("g%d", i)).Type
		if x.String() != k.text {
			t.Errorf("the type %s is written %s", k.text, x)
		}
		check(x, k.size, k.align, k.is)
	}
	check(p.Function("f").Result, 0, 1, "")
}

// TestSame compares types that are written in different ways.
func TestSame(t *testing.T) {
	for _, c := range []struct {
		a, b string
		same bool
	}{
		{"int64", "int64", true},
		{"int64", "uint64", false},
		{"ptr", "*int8", false},
		{"Pair", "Odd", false},
		{"Pair", "A", false},
		{"A", "Pair", false},
		{"A", "B", true},
		{"A", "C", false},
		{"A", "D", false},
		{"AA", "BB", true},
		{"AA", "A", false},
		{"R", "S", true},
		{"R", "T", false},
		{"*A", "*B", true},
		{"*A", "*C", false},
		{"[3]A", "[3]B", true},
		{"[3]A", "[4]B", false},
		{"[3]A", "[3]C", false},
		{"func(A) void", "func(B) void", true},
		{"func(A) void", "func(C) void", false},
		{"func(A) void", "func(A, A) void", false},
		{"func(int8, A) void", "func(int8, C) void", false},
		{"func() A", "func() B", true},
		{"func() A", "func() C", false},
	} {
		p := parse(t, kindTypes+"global @a "+c.a+"\nglobal @b "+c.b+"\n")
		if got := Same(p.Global("a").Type, p.Global("b").Type); got != c.same {
			t.Errorf("%s and %s are one type: %t", c.a, c.b, got)
		}
	}
}

// TestIsPlace says which expressions are places.
func TestIsPlace(t *testing.T) {
	for op := LocalVar; op <= List; op++ {
		want := op == LocalVar || op == GlobalVar || op == Deref || op == FieldOf || op == Element
		if e := (&Expr{Op: op}); e.IsPlace() != want {
			t.Errorf("the expression %d is a place: %t", op, !want)
		}
	}
}
