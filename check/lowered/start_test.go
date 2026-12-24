package lowered

import (
	"strings"
	"testing"
)

// TestStartOfOtherTypes gives a place a start value of another type. An address fits
// every place for one, and a list the struct whose parts lie at the same places.
func TestStartOfOtherTypes(t *testing.T) {
	const head = `varemara lowered 2
file 1 "x"
type Pair size 16 align 8 {
	a *int64 at 0
	b int64 at 8
}
type Same size 16 align 8 {
	x ptr at 0
	y int64 at 8
}
type Numbers size 16 align 8 {
	a int64 at 0
	b int64 at 8
}
type Three size 16 align 8 {
	a ptr at 0
	b int32 at 8
	c int32 at 12
}
type Short size 8 align 8 {
	a ptr at 0
}
type Large size 16 align 8 {
	a ptr at 0
	b int32 at 8
}
type Packed size 16 align 1 packed {
	a ptr at 0
	b int64 at 8
}
type Longer size 24 align 8 {
	a ptr at 0
	b int64 at 8
	c Nothing at 16
	d int64 at 16
}
type Two size 24 align 8 {
	a ptr at 0
	b int64 at 8
	c int64 at 16
}
type Nothing size 0 align 1 {
}
global @g int64
`
	const wrong = "a start value has another type than its place"
	for _, c := range []struct{ line, why string }{
		{"global @x ptr = &@g", ""},
		{"global @x *int32 = &@g", ""},
		{"global @x uint64 = &@g", wrong},
		{"global @x ptr = 5", wrong},
		{"global @x ptr = nil:*int64", ""},
		{"global @x int64 = 5:uint64", wrong},
		{"global @x Same = list(Pair, &@g, 5)", ""},
		{"global @x Pair = list(Same, &@g, 5)", ""},
		{"global @x Pair = list(Same, _, _)", ""},
		{"global @x Numbers = list(Same, &@g, 5)", wrong},
		{"global @x Same = list(Numbers, 5, 5)", wrong},
		{"global @x Three = list(Same, &@g, 5)", wrong},
		{"global @x Same = list(Three, &@g, 5:int32, 5:int32)", wrong},
		{"global @x Same = list(Short, &@g)", wrong},
		{"global @x Same = list(Large, &@g, 5:int32)", wrong},
		{"global @x Large = list(Same, &@g, 5)", wrong},
		{"global @x Same = list(Packed, &@g, 5)", wrong},
		{"global @x Packed = list(Same, &@g, 5)", wrong},
		{"global @x Longer = list(Two, &@g, 5, 6)", wrong},
		{"global @x Two = list(Longer, &@g, 5, _, 6)", wrong},
		{"global @x Same = zero(Pair)", wrong},
		{"global @x int64 = list(Pair, &@g, 5)", wrong},
		{"global @x [2]int64 = list([2]int64, 5, 6)", ""},
		{"global @x [2]int64 = list([2]uint64, 5:uint64, 6:uint64)", wrong},
		{"global @x Numbers = list([2]int64, 5, 6)", wrong},
		{"global @x [2]int64 = list(Numbers, 5, 6)", wrong},
	} {
		_, err := Read([]byte(head + c.line + "\nend 10 0 2 0\n"))
		got := ""
		if err != nil {
			got, _, _ = strings.Cut(said(err), ";")
		}
		if got != c.why {
			t.Errorf("%s: %q, want %q", c.line, got, c.why)
		}
	}
}

// TestSmallReadBack reads and writes a program with what the one with every form does
// not have.
func TestSmallReadBack(t *testing.T) {
	const lines = `file 1 "a"
file 2 "b"
type Nothing size 0 align 1 {
}
type "void" size 1 align 1 {
	a uint8 at 0
}
type "func" size 1 align 1 {
	a "void" at 0
}
type "int8" size 1 align 1 {
	a "func" at 0
}
global @"" int64
global @e Nothing = list(Nothing)
global @f float64 = 1.25:float64
global @g float32 = 0.1:float32
func @one "one" (%"" int64) void { !2:3:4
	@"" = %"" !5:6
	@e = zero(Nothing) !1:7:8
}
`
	const two = "func @two \"two\" () void { !2:9:10\n\treturn !11:12\n}\n"
	p := parse(t, lines+two)
	want := "varemara lowered 2\n" + lines + two + "end 4 0 4 2\n"
	if got := string(Write(p)); got != want {
		t.Errorf("written again, the file is\n%s", got)
	}
	if got := Text(p.Function("two")); got != two {
		t.Errorf("the function is\n%s", got)
	}
	if p.Function("three") != nil || p.Struct("Something") != nil {
		t.Error("the program has what it does not have")
	}
}
