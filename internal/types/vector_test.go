package types

import (
	"slices"
	"strings"
	"testing"
)

// TestVectorTypes checks every vector type and every mask: its name, its size and its alignment (SPEC §5.4, §21), and which methods it has.
// covers: VR-0354
func TestVectorTypes(t *testing.T) {
	const (
		all    = "Store StorePart Eq Ne Lt Le Gt Ge Min Max Sum MinOf MaxOf Permute"
		signed = all + " Abs"
		small  = " AddSat SubSat"
		wide   = " WidenLo WidenHi"
		tight  = " Narrow NarrowSat"
	)
	tests := []struct {
		name    string
		elem    string
		n, size int
		mask    string
		methods string
		as, to  string // the types of its methods As<T> and To<T>
	}{
		{"I8x16", "int8", 16, 16, "Mask8x16", signed + small + wide, "I16x8 I32x4 I64x2 U8x16 U16x8 U32x4 U64x2 F32x4 F64x2", "U8x16 I16x16 U16x16"},
		{"I16x8", "int16", 8, 16, "Mask16x8", signed + small + wide + tight, "I8x16 I32x4 I64x2 U8x16 U16x8 U32x4 U64x2 F32x4 F64x2", "U16x8 I32x8 U32x8 F32x8"},
		{"I32x4", "int32", 4, 16, "Mask32x4", signed + wide + tight, "I8x16 I16x8 I64x2 U8x16 U16x8 U32x4 U64x2 F32x4 F64x2", "U32x4 F32x4 I64x4 U64x4 F64x4"},
		{"I64x2", "int64", 2, 16, "Mask64x2", signed + tight, "I8x16 I16x8 I32x4 U8x16 U16x8 U32x4 U64x2 F32x4 F64x2", "U64x2 F64x2"},
		{"U8x16", "uint8", 16, 16, "Mask8x16", all + small + wide + " Lookup", "I8x16 I16x8 I32x4 I64x2 U16x8 U32x4 U64x2 F32x4 F64x2", "I8x16 I16x16 U16x16"},
		{"U16x8", "uint16", 8, 16, "Mask16x8", all + small + wide + tight, "I8x16 I16x8 I32x4 I64x2 U8x16 U32x4 U64x2 F32x4 F64x2", "I16x8 I32x8 U32x8 F32x8"},
		{"U32x4", "uint32", 4, 16, "Mask32x4", all + wide + tight, "I8x16 I16x8 I32x4 I64x2 U8x16 U16x8 U64x2 F32x4 F64x2", "I32x4 F32x4 I64x4 U64x4 F64x4"},
		{"U64x2", "uint64", 2, 16, "Mask64x2", all + tight, "I8x16 I16x8 I32x4 I64x2 U8x16 U16x8 U32x4 F32x4 F64x2", "I64x2 F64x2"},
		{"F32x4", "float32", 4, 16, "Mask32x4", signed + " Sqrt" + wide, "I8x16 I16x8 I32x4 I64x2 U8x16 U16x8 U32x4 U64x2 F64x2", "I32x4 U32x4 I64x4 U64x4 F64x4"},
		{"F64x2", "float64", 2, 16, "Mask64x2", signed + " Sqrt Narrow", "I8x16 I16x8 I32x4 I64x2 U8x16 U16x8 U32x4 U64x2 F32x4", "I64x2 U64x2"},

		{"I8x32", "int8", 32, 32, "Mask8x32", signed + small + wide + " Lo Hi", "I16x16 I32x8 I64x4 U8x32 U16x16 U32x8 U64x4 F32x8 F64x4", "U8x32"},
		{"I16x16", "int16", 16, 32, "Mask16x16", signed + small + wide + tight + " Lo Hi", "I8x32 I32x8 I64x4 U8x32 U16x16 U32x8 U64x4 F32x8 F64x4", "I8x16 U8x16 U16x16"},
		{"I32x8", "int32", 8, 32, "Mask32x8", signed + wide + tight + " Lo Hi", "I8x32 I16x16 I64x4 U8x32 U16x16 U32x8 U64x4 F32x8 F64x4", "I16x8 U16x8 U32x8 F32x8"},
		{"I64x4", "int64", 4, 32, "Mask64x4", signed + tight + " Lo Hi", "I8x32 I16x16 I32x8 U8x32 U16x16 U32x8 U64x4 F32x8 F64x4", "I32x4 U32x4 F32x4 U64x4 F64x4"},
		{"U8x32", "uint8", 32, 32, "Mask8x32", all + small + wide + " Lookup Lo Hi", "I8x32 I16x16 I32x8 I64x4 U16x16 U32x8 U64x4 F32x8 F64x4", "I8x32"},
		{"U16x16", "uint16", 16, 32, "Mask16x16", all + small + wide + tight + " Lo Hi", "I8x32 I16x16 I32x8 I64x4 U8x32 U32x8 U64x4 F32x8 F64x4", "I8x16 U8x16 I16x16"},
		{"U32x8", "uint32", 8, 32, "Mask32x8", all + wide + tight + " Lo Hi", "I8x32 I16x16 I32x8 I64x4 U8x32 U16x16 U64x4 F32x8 F64x4", "I16x8 U16x8 I32x8 F32x8"},
		{"U64x4", "uint64", 4, 32, "Mask64x4", all + tight + " Lo Hi", "I8x32 I16x16 I32x8 I64x4 U8x32 U16x16 U32x8 F32x8 F64x4", "I32x4 U32x4 F32x4 I64x4 F64x4"},
		{"F32x8", "float32", 8, 32, "Mask32x8", signed + " Sqrt" + wide + " Lo Hi", "I8x32 I16x16 I32x8 I64x4 U8x32 U16x16 U32x8 U64x4 F64x4", "I16x8 U16x8 I32x8 U32x8"},
		{"F64x4", "float64", 4, 32, "Mask64x4", signed + " Sqrt Narrow Lo Hi", "I8x32 I16x16 I32x8 I64x4 U8x32 U16x16 U32x8 U64x4 F32x8", "I32x4 U32x4 F32x4 I64x4 U64x4"},
	}
	if len(Vectors()) != len(tests) {
		t.Fatalf("%d vector types, the table has %d", len(Vectors()), len(tests))
	}
	for i, test := range tests {
		v := Vectors()[i]
		if v.Name() != test.name || v.String() != "simd."+test.name || v.Elem().Name() != test.elem || v.Len() != test.n || v.Mask().Name() != test.mask {
			t.Errorf("the type %d is %s, %d elements of %s with the mask %s; want %+v", i, v, v.Len(), v.Elem(), v.Mask(), test)
		}
		if size, align := Sizes64.Sizeof(v), Sizes64.Alignof(v); size != int64(test.size) || align != size {
			t.Errorf("%s: size %d and alignment %d, want %d", v, size, align, test.size)
		}
		if Comparable(v) || !Identical(v, v) {
			t.Errorf("%s: Comparable %v, identical to itself %v", v, Comparable(v), Identical(v, v))
		}
		want := strings.Fields(test.methods)
		for _, to := range strings.Fields(test.as) {
			want = append(want, "As"+to)
		}
		for _, to := range strings.Fields(test.to) {
			want = append(want, "To"+to)
		}
		checkMethods(t, v, want)
	}

	masks := []struct {
		name          string
		bits, n, size int
		of            string // the type of Bits
	}{
		{"Mask8x16", 8, 16, 16, "uint16"}, {"Mask16x8", 16, 8, 16, "uint8"}, {"Mask32x4", 32, 4, 16, "uint8"}, {"Mask64x2", 64, 2, 16, "uint8"},
		{"Mask8x32", 8, 32, 32, "uint32"}, {"Mask16x16", 16, 16, 32, "uint16"}, {"Mask32x8", 32, 8, 32, "uint8"}, {"Mask64x4", 64, 4, 32, "uint8"},
	}
	for i, test := range masks {
		m := Masks()[i]
		if m.String() != "simd."+test.name || m.Bits() != test.bits || m.Len() != test.n || Sizes64.Sizeof(m) != int64(test.size) || Sizes64.Alignof(m) != int64(test.size) || Comparable(m) {
			t.Errorf("the mask %d is %s, %d elements of %d bits, %d bytes at a multiple of %d; want %+v", i, m, m.Len(), m.Bits(), Sizes64.Sizeof(m), Sizes64.Alignof(m), test)
		}
		checkMethods(t, m, strings.Fields("Bits Any All Count And Or Not Select"))
		if f, _ := vectorMethod(m, "Bits"); f.result.String() != test.of {
			t.Errorf("%s.Bits gives %s, want %s", m, f.result, test.of)
		}
	}
}

// checkMethods compares the methods of the vector or mask type typ with the
// names given, and looks for a reason for each method that others have.
func checkMethods(t *testing.T, typ Type, want []string) {
	t.Helper()
	var names []string
	for name := range methodOps {
		names = append(names, name)
	}
	for _, v := range Vectors() {
		names = append(names, "As"+v.Name(), "To"+v.Name())
	}
	for _, name := range names {
		f, why := vectorMethod(typ, name)
		if (f != nil) != slices.Contains(want, name) {
			t.Errorf("%s has the method %s: %v", typ, name, f != nil)
		}
		if f == nil && why == "" {
			t.Errorf("%s has no method %s, and nothing says why", typ, name)
		}
		if f != nil && (f.Name() != name || f.recv != typ) {
			t.Errorf("the method %s of %s is %+v", name, typ, f)
		}
	}
}

// TestSimdScope checks the names that the compiler puts into the package
// simd, and that only the package of the standard library gets them.
func TestSimdScope(t *testing.T) {
	pkg := NewPackage(SimdPath, "simd")
	declareVectors(pkg)
	// A type, Splat, Load and LoadPart for each vector, the masks, Join, and
	// the instructions for cryptography.
	if got, want := pkg.Scope().Len(), 20*4+8+1+12; got != want {
		t.Errorf("%d names, want %d: %v", got, want, pkg.Scope().Names())
	}
	for _, name := range []string{"U8x16", "Mask64x4", "SplatF64x4", "LoadI8x32", "LoadPartU16x16", "Join", "AESEnc", "CLMul", "SHA256Msg2"} {
		if pkg.Scope().Lookup(name) == nil {
			t.Errorf("the package has no %s", name)
		}
	}
}
