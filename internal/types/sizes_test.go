package types

import "testing"

// TestSizes checks the sizes, the alignments and the places of fields
// that the package unsafe gives (SPEC §14.4, §21): those of C on a
// machine of 64 bits.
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
		offsets     []int64
	}{
		{"b", 1, 1, nil},
		{"i8", 1, 1, nil},
		{"u16", 2, 2, nil},
		{"i32", 4, 4, nil},
		{"r", 4, 4, nil},
		{"i", 8, 8, nil},
		{"up", 8, 8, nil},
		{"f32", 4, 4, nil},
		{"f64", 8, 8, nil},
		{"s", 16, 8, nil},
		{"sl", 24, 8, nil},
		{"ptr", 8, 8, nil},
		{"raw", 8, 8, nil},
		{"arr", 6, 2, nil},
		{"none", 0, 8, nil},
		{"grid", 66, 1, nil},
		{"p", 24, 8, []int64{0, 8, 16}},
		{"q", 11, 1, []int64{0, 1, 9}},
		{"o", 48, 8, []int64{0, 8, 32, 43}},
		{"e", 0, 1, []int64{}},
		{"n", 2, 2, nil},
		{"al", 24, 8, []int64{0, 8, 16}},
		{"a", 16, 8, nil},
		{"fn", 16, 8, nil},
		{"m", 8, 8, nil},
		{"d", 40, 8, nil},
		{"err", 8, 8, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			obj := res.Pkg.Scope().Lookup(tt.name)
			if obj == nil {
				t.Fatalf("no variable %s", tt.name)
			}
			typ := obj.Type()
			if got := Sizeof(typ); got != tt.size {
				t.Errorf("Sizeof(%s) = %d, want %d", typ, got, tt.size)
			}
			if got := Alignof(typ); got != tt.align {
				t.Errorf("Alignof(%s) = %d, want %d", typ, got, tt.align)
			}
			st, ok := typ.Underlying().(*Struct)
			if !ok {
				return
			}
			got := Offsetsof(st)
			if len(got) != len(tt.offsets) {
				t.Fatalf("Offsetsof(%s) = %v, want %v", typ, got, tt.offsets)
			}
			for i := range got {
				if got[i] != tt.offsets[i] {
					t.Errorf("Offsetsof(%s) = %v, want %v", typ, got, tt.offsets)
					break
				}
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
		_ = Sizeof(typ)
		_ = Alignof(typ)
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
		if got := Sizeof(tt.typ); got != tt.size {
			t.Errorf("Sizeof(%s) = %d, want %d", tt.typ, got, tt.size)
		}
	}
	if got := Alignof(Typ[Invalid]); got != 1 {
		t.Errorf("Alignof(invalid type) = %d, want 1", got)
	}
	if got := Alignof(NewTuple()); got != 1 {
		t.Errorf("Alignof(a tuple) = %d, want 1", got)
	}
}

// TestMaxSize checks the sizes of types near the largest one (SPEC §5): a size
// that has no place in 64 bits is a large one, not a small or a negative one.
func TestMaxSize(t *testing.T) {
	bytes := func(n int64) Type { return NewArray(Typ[Uint8], n) }
	holds := func(types ...Type) *Struct {
		var fields []*Var
		for _, f := range types {
			fields = append(fields, NewField(0, nil, "f", f))
		}
		return NewStruct(fields, nil)
	}
	tests := []struct {
		name string
		t    Type
		size int64
	}{
		{"the largest", bytes(MaxSize), MaxSize},
		{"one byte more", bytes(MaxSize + 1), tooLarge},
		{"the largest of ints", NewArray(Typ[Int], MaxSize/8), MaxSize},
		{"one int more", NewArray(Typ[Int], MaxSize/8+1), tooLarge},
		{"ints of 1 << 64 bytes", NewArray(Typ[Int], 1<<61), tooLarge},
		{"ints of 1 << 63 bytes", NewArray(Typ[Int], 1<<60), tooLarge},
		{"an array of too large ones", NewArray(bytes(1<<62), 4), tooLarge},
		{"no elements that are too large", NewArray(bytes(1<<62), 0), 0},
		{"elements of nothing", NewArray(holds(), 1<<62), 0},
		{"two halves", holds(bytes(MaxSize/2), bytes(MaxSize/2)), MaxSize},
		{"two halves and a byte", holds(bytes(MaxSize/2), bytes(MaxSize/2), Typ[Uint8]), tooLarge},
		{"the padding is too much", holds(Typ[Int], bytes(MaxSize-9), Typ[Uint16]), tooLarge},
		{"fields that are too large", holds(bytes(1<<62), bytes(1<<62), Typ[Int]), tooLarge},
	}
	for _, tt := range tests {
		if got := Sizeof(tt.t); got != tt.size {
			t.Errorf("%s: Sizeof = %d, want %d", tt.name, got, tt.size)
		}
	}
	if got := Offsetsof(holds(Typ[Int8], bytes(1<<62), Typ[Int])); got[0] != 0 || got[1] != 1 || got[2] <= MaxSize {
		t.Errorf("Offsetsof = %d, want 0, 1 and one above MaxSize", got)
	}
}
