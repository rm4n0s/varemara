package lower_test

import (
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/types"
)

// TestVecTypes checks that every vector type has the size and the alignment
// that the checker gives it, with vectors and without (SPEC §21), and that a
// program without vectors has none of them in its types.
func TestVecTypes(t *testing.T) {
	kinds := map[string]lower.Type{
		"int8": lower.Int8Type, "int16": lower.Int16Type, "int32": lower.Int32Type, "int64": lower.Int64Type,
		"uint8": lower.Uint8Type, "uint16": lower.Uint16Type, "uint32": lower.Uint32Type, "uint64": lower.Uint64Type,
		"float32": lower.Float32Type, "float64": lower.Float64Type,
	}
	for _, v := range types.Vectors() {
		vec := &lower.Vec{Elem: kinds[v.Elem().Name()], N: v.Len()}
		st := &lower.Struct{Name: "v", Vec: vec, Fields: []lower.Field{{Name: "v", Type: &lower.Array{Len: int64(vec.N), Elem: vec.Elem}}}}
		for _, typ := range []lower.Type{vec, st} {
			if size, align := lower.Sizeof(typ), lower.Alignof(typ); size != types.Sizeof(v) || align != types.Alignof(v) {
				t.Errorf("%s: %T has the size %d and the alignment %d, want %d", v, typ, size, align, types.Sizeof(v))
			}
		}
		if !lower.Same(vec, &lower.Vec{Elem: vec.Elem, N: vec.N}) || lower.Same(vec, st) {
			t.Errorf("%s: Same does not compare the parts of a Vec", v)
		}
	}

	prog, _ := loadProgramWith(t, "../../testdata/lower/vectors", lower.Options{NoSIMD: true})
	found := 0
	for _, st := range prog.Types {
		if st.Vec != nil {
			found++
			if !strings.HasPrefix(st.Name, "simd_") || lower.Alignof(st) != lower.Sizeof(st.Vec) {
				t.Errorf("the struct of %s is %s with the alignment %d", st.Vec, st.Name, lower.Alignof(st))
			}
		}
		for _, f := range st.Fields {
			if _, isVec := f.Type.(*lower.Vec); isVec {
				t.Errorf("%s.%s is a vector in a program without them", st.Name, f.Name)
			}
		}
	}
	if found != 12 { // F32x4, F64x2, I8x16, I16x8, I32x4, U8x16, U16x8, U32x4, U64x2, I16x16, U8x32 and F64x4
		t.Errorf("%d structs stand for vectors, want 12", found)
	}
}
