package types

import (
	"slices"
	"testing"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/parser"
	"github.com/rm4n0s/varemara/internal/source"
)

// TestSizes checks the sizes, the alignments and the places of fields
// that the package unsafe gives (SPEC §14.4, §21): those of C, on a
// machine of 64 bits and on one of 32.
//
// covers c: VR-3364 VR-3365
func TestSizes(t *testing.T) {
	const src = `package p

import "unsafe"

type pair struct {
	a int8
	b int64
	c int16
}

//vare:packed
type tight struct {
	a int8
	b int64
	c int16
}

type outer struct {
	flag bool
	in   pair
	t    tight
	last uint8
}

type empty struct{}

type named int16

type alias = pair

var (
	b    bool
	i8   int8
	u16  uint16
	i32  int32
	r    rune
	i    int
	up   uintptr
	f32  float32
	f64  float64
	s    string
	sl   []pair
	ptr  *pair
	raw  unsafe.Pointer
	arr  [3]int16
	none [0]int64
	grid [2][3]tight
	p    pair
	q    tight
	o    outer
	e    empty
	n    named
	al   alias
	a    any
	fn   func()
	m    map[string]int
	d    [dynamic]int
	err  error
)
`
	res, diags := checkSource(t, src)
	if len(diags) != 0 {
		t.Fatalf("diagnostics: %v", diags)
	}
	tests := []struct {
		name        string
		size, align int64
		// of a word of 32 bits
		size32, align32 int64
		offsets         []int64 // the same for both words: the structs have no word
	}{
		{"b", 1, 1, 1, 1, nil},
		{"i8", 1, 1, 1, 1, nil},
		{"u16", 2, 2, 2, 2, nil},
		{"i32", 4, 4, 4, 4, nil},
		{"r", 4, 4, 4, 4, nil},
		{"i", 8, 8, 4, 4, nil},
		{"up", 8, 8, 4, 4, nil},
		{"f32", 4, 4, 4, 4, nil},
		{"f64", 8, 8, 8, 8, nil},
		{"s", 16, 8, 8, 4, nil},
		{"sl", 24, 8, 12, 4, nil},
		{"ptr", 8, 8, 4, 4, nil},
		{"raw", 8, 8, 4, 4, nil},
		{"arr", 6, 2, 6, 2, nil},
		{"none", 0, 8, 0, 8, nil},
		{"grid", 66, 1, 66, 1, nil},
		{"p", 24, 8, 24, 8, []int64{0, 8, 16}},
		{"q", 11, 1, 11, 1, []int64{0, 1, 9}},
		{"o", 48, 8, 48, 8, []int64{0, 8, 32, 43}},
		{"e", 0, 1, 0, 1, []int64{}},
		{"n", 2, 2, 2, 2, nil},
		{"al", 24, 8, 24, 8, []int64{0, 8, 16}},
		{"a", 16, 8, 8, 4, nil},
		{"fn", 16, 8, 8, 4, nil},
		{"m", 8, 8, 4, 4, nil},
		{"d", 40, 8, 20, 4, nil},
		{"err", 8, 8, 4, 4, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			obj := res.Pkg.Scope().Lookup(tt.name)
			if obj == nil {
				t.Fatalf("no variable %s", tt.name)
			}
			typ := obj.Type()
			for _, on := range []struct {
				sizes       Sizes
				size, align int64
			}{{Sizes64, tt.size, tt.align}, {Sizes{}, tt.size, tt.align}, {Sizes32, tt.size32, tt.align32}} {
				if got := on.sizes.Sizeof(typ); got != on.size {
					t.Errorf("%+v: Sizeof(%s) = %d, want %d", on.sizes, typ, got, on.size)
				}
				if got := on.sizes.Alignof(typ); got != on.align {
					t.Errorf("%+v: Alignof(%s) = %d, want %d", on.sizes, typ, got, on.align)
				}
				if st, ok := typ.Underlying().(*Struct); ok && !slices.Equal(on.sizes.Offsetsof(st), tt.offsets) {
					t.Errorf("%+v: Offsetsof(%s) = %v, want %v", on.sizes, typ, on.sizes.Offsetsof(st), tt.offsets)
				}
			}
		})
	}
}

// TestWordOfTheTarget: the constants of a program are those of its target, and one
// that no int, uint or uintptr of the target holds is a mistake there alone.
//
// covers front: VR-3365 VR-3366
func TestWordOfTheTarget(t *testing.T) {
	const src = `package p

import "unsafe"

type words struct {
	small uint8
	p     *int
	wide  int64
	last  int
}

const (
	size  = unsafe.Sizeof(words{})
	align = unsafe.Alignof(words{})
	at    = unsafe.Offsetof(words{}.last)
	bits  = 32 << (^uint(0) >> 63)
	most  = int(^uint(0) >> 1)
)

var (
	i int     = 1 << 40
	n int     = -1 << 31
	m int     = -1<<31 - 1
	u uint    = 1 << 32
	p uintptr = 1<<32 - 1
	c         = uintptr(1 << 32)
	w int64   = 1 << 40
	x         = 1099511627776
	s         = "text"[1<<31:]
	a [4]int
	e         = a[int64(1)<<33]
	b [1 << 29]int32
)
`
	for _, tt := range []struct {
		name   string
		sizes  Sizes
		consts map[string]string
		diags  []string
	}{
		{"64 bits", Sizes64, map[string]string{"size": "32", "align": "8", "at": "24", "bits": "64", "most": "9223372036854775807"}, []string{
			"p.vare:29:21: invalid argument: index 2147483648 out of bounds [0:5]",
			"p.vare:31:16: invalid argument: index 8589934592 out of bounds [0:4]",
		}},
		{"32 bits", Sizes32, map[string]string{"size": "24", "align": "8", "at": "16", "bits": "32", "most": "2147483647"}, []string{
			"p.vare:21:14: cannot use 1 << 40 (untyped int constant 1099511627776) as int value in variable declaration (overflows)",
			"p.vare:23:14: cannot use -1 << 31 - 1 (untyped int constant -2147483649) as int value in variable declaration (overflows)",
			"p.vare:24:14: cannot use 1 << 32 (untyped int constant 4294967296) as uint value in variable declaration (overflows)",
			"p.vare:26:22: constant 4294967296 overflows uintptr",
			"p.vare:28:14: cannot use 1099511627776 (untyped int constant) as int value in variable declaration (overflows)",
			"p.vare:29:21: 1 << 31 (untyped int constant 2147483648) overflows int",
			"p.vare:31:16: invalid argument: index int64(1) << 33 (constant 8589934592 of type int64) overflows int",
			"p.vare:32:4: type [536870912]int32 is larger than the address space",
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			set, diags := source.NewSet(), &source.Diagnostics{}
			file := parser.ParseFile(set.Add(&source.File{Name: "p.vare", Content: []byte(src)}), diags)
			res := (&Config{Sizes: tt.sizes}).Check([]*ast.File{file}, set, diags)
			for name, want := range tt.consts {
				c, ok := res.Pkg.Scope().Lookup(name).(*Const)
				if !ok || c.Val().String() != want {
					t.Errorf("the constant %s is %v, want %s", name, c, want)
				}
			}
			var got []string
			for _, d := range diags.List() {
				got = append(got, set.Position(d.Pos).String()+": "+d.Msg)
			}
			if !slices.Equal(got, tt.diags) {
				t.Errorf("the mistakes are\n%q\nwant\n%q", got, tt.diags)
			}
		})
	}
}

// TestSizesOfMistakes checks that a size is worked out, and the work
// ends, for a type with a mistake that the checker has reported: a type
// that holds itself, and a constant without a type.
func TestSizesOfMistakes(t *testing.T) {
	res, diags := checkSource(t, "package p\n\ntype loop struct {\n\ta int32\n\tin loop\n}\n\ntype row [2]row\n\nvar l loop\n\nvar r row\n")
	if len(diags) == 0 {
		t.Fatalf("a type that holds itself is accepted")
	}
	for _, name := range []string{"l", "r"} {
		typ := res.Pkg.Scope().Lookup(name).Type()
		// What the number is does not matter: the program is not built.
		_ = Sizes64.Sizeof(typ)
		_ = Sizes64.Alignof(typ)
	}
	for _, tt := range []struct {
		typ  Type
		size int64
	}{
		{Typ[UntypedBool], 1},
		{Typ[UntypedRune], 4},
		{Typ[UntypedInt], 8},
		{Typ[UntypedFloat], 8},
		{Typ[UntypedString], 16},
		{Typ[UntypedNil], 8},
		{Typ[Route], 16},
		{Typ[Tag], 8},
		{Typ[Place], 8},
		{Typ[Invalid], 0},
		{NewTuple(), 0},
	} {
		if got := Sizes64.Sizeof(tt.typ); got != tt.size {
			t.Errorf("Sizeof(%s) = %d, want %d", tt.typ, got, tt.size)
		}
	}
	if got := Sizes64.Alignof(Typ[Invalid]); got != 1 {
		t.Errorf("Alignof(invalid type) = %d, want 1", got)
	}
	if got := Sizes64.Alignof(NewTuple()); got != 1 {
		t.Errorf("Alignof(a tuple) = %d, want 1", got)
	}
}

// TestMaxSize checks the sizes of types near the largest one (SPEC §5): a size
// that has no place in 64 bits is a large one, not a small or a negative one.
// The largest one has a size that is an int of the target.
//
// covers c: VR-3177 VR-3371
func TestMaxSize(t *testing.T) {
	bytes := func(n int64) Type { return NewArray(Typ[Uint8], n) }
	holds := func(types ...Type) *Struct {
		var fields []*Var
		for _, f := range types {
			fields = append(fields, NewField(0, nil, "f", f))
		}
		return NewStruct(fields, nil)
	}
	for _, tt := range []struct {
		sizes Sizes
		want  int64
	}{{Sizes64, 1 << 50}, {Sizes{}, 1 << 50}, {Sizes32, 1<<31 - 1}} {
		if got := tt.sizes.MaxSize(); got != tt.want {
			t.Errorf("%+v: the largest size is %d, want %d", tt.sizes, got, tt.want)
		}
	}
	for _, z := range []Sizes{Sizes64, Sizes32} {
		most := z.MaxSize()
		tooLarge := most + 1
		tests := []struct {
			name string
			t    Type
			size int64
		}{
			{"the largest", bytes(most), most},
			{"one byte more", bytes(most + 1), tooLarge},
			{"the largest of int64s", NewArray(Typ[Int64], most/8), most / 8 * 8},
			{"one int64 more", NewArray(Typ[Int64], most/8+1), tooLarge},
			{"ints of 1 << 64 bytes", NewArray(Typ[Int], 1<<61), tooLarge},
			{"ints of 1 << 63 bytes", NewArray(Typ[Int], 1<<60), tooLarge},
			{"an array of too large ones", NewArray(bytes(1<<62), 4), tooLarge},
			{"no elements that are too large", NewArray(bytes(1<<62), 0), 0},
			{"elements of nothing", NewArray(holds(), 1<<62), 0},
			{"two halves", holds(bytes(most/2), bytes(most/2)), most / 2 * 2},
			{"two halves and two bytes", holds(bytes(most/2), bytes(most/2), Typ[Uint16]), tooLarge},
			{"the padding is too much", holds(Typ[Int64], bytes(most-9), Typ[Uint16]), tooLarge},
			{"fields that are too large", holds(bytes(1<<62), bytes(1<<62), Typ[Int]), tooLarge},
		}
		for _, tt := range tests {
			if got := z.Sizeof(tt.t); got != tt.size {
				t.Errorf("%d bits, %s: Sizeof = %d, want %d", 8*z.Word(), tt.name, got, tt.size)
			}
		}
		if got := z.Offsetsof(holds(Typ[Int8], bytes(1<<62), Typ[Int])); got[0] != 0 || got[1] != 1 || got[2] <= most {
			t.Errorf("Offsetsof = %d, want 0, 1 and one above the largest", got)
		}
	}
}
