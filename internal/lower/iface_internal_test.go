package lower

import (
	"testing"

	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/types"
)

// TestOnePointer checks the list of the kinds whose values an interface
// holds in its data word against the lowered types: a value is one
// pointer exactly when its lowered type is a pointer, for a type with a
// name too. The runtime has the same list of kinds.
func TestOnePointer(t *testing.T) {
	named := func(name string, under types.Type) types.Type {
		return types.NewNamed(types.NewTypeName(source.NoPos, nil, name, nil), under)
	}
	point := types.NewStruct([]*types.Var{types.NewVar(source.NoPos, nil, "x", types.Typ[types.Int])}, nil)
	tests := []struct {
		name string
		typ  types.Type
		kind int
		want bool
	}{
		{"bool", types.Typ[types.Bool], KindBool, false},
		{"int", types.Typ[types.Int], KindInt, false},
		{"int8", types.Typ[types.Int8], KindInt8, false},
		{"int16", types.Typ[types.Int16], KindInt16, false},
		{"int32", types.Typ[types.Int32], KindInt32, false},
		{"int64", types.Typ[types.Int64], KindInt64, false},
		{"uint", types.Typ[types.Uint], KindUint, false},
		{"uint8", types.Typ[types.Uint8], KindUint8, false},
		{"uint16", types.Typ[types.Uint16], KindUint16, false},
		{"uint32", types.Typ[types.Uint32], KindUint32, false},
		{"uint64", types.Typ[types.Uint64], KindUint64, false},
		{"uintptr", types.Typ[types.Uintptr], KindUintptr, false},
		{"float32", types.Typ[types.Float32], KindFloat32, false},
		{"float64", types.Typ[types.Float64], KindFloat64, false},
		{"complex64", types.Typ[types.Complex64], KindComplex64, false},
		{"complex128", types.Typ[types.Complex128], KindComplex128, false},
		{"a complex number with a name", named("C", types.Typ[types.Complex64]), KindComplex64, false},
		{"string", types.Typ[types.String], KindString, false},
		{"unsafe.Pointer", types.Typ[types.UnsafePointer], KindUnsafePointer, true},
		{"a pointer", types.NewPointer(types.Typ[types.Int]), KindPointer, true},
		{"a struct", point, KindStruct, false},
		{"an array", types.NewArray(types.Typ[types.Int], 1), KindArray, false},
		{"an array of pointers", types.NewArray(types.NewPointer(types.Typ[types.Int]), 1), KindArray, false},
		{"a slice", types.NewSlice(types.Typ[types.Int]), KindSlice, false},
		{"a dynamic array", types.NewDynamic(types.Typ[types.Int]), KindDynamic, false},
		{"a map", types.NewMap(types.Typ[types.String], types.Typ[types.Int]), KindMap, true},
		{"an interface", types.NewInterface(nil, nil), KindInterface, false},
		{"a function", types.NewSignature(nil, types.NewTuple(), types.NewTuple(), false), KindFunc, false},
		{"error", types.Typ[types.Error], KindError, true},
		{"tag", types.Typ[types.Tag], KindTag, true},
		{"route", types.Typ[types.Route], KindRoute, false},
		{"place", types.Typ[types.Place], KindPlace, true},
		{"a pointer with a name", named("P", types.NewPointer(types.Typ[types.Int])), KindPointer, true},
		{"an integer with a name", named("N", types.Typ[types.Int8]), KindInt8, false},
		{"a map with a name", named("M", types.NewMap(types.Typ[types.Int], types.Typ[types.Int])), KindMap, true},
	}
	seen := map[int]bool{}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := &lowerer{
				Layout:  Layout64,
				prog:    &Program{},
				symbols: map[string]string{},
				numbers: map[string]int{},
				named:   map[*types.TypeName]Type{},
			}
			kind := kindOf(tt.typ)
			if kind != tt.kind {
				t.Errorf("kindOf = %d, want %d", kind, tt.kind)
			}
			if got := onePointer(kind); got != tt.want {
				t.Errorf("onePointer(%d) = %v, want %v", kind, got, tt.want)
			}
			_, isPtr := l.typ(tt.typ).(*Ptr)
			if isPtr != tt.want {
				t.Errorf("the lowered type %s is a pointer: %v, want %v", l.typ(tt.typ), isPtr, tt.want)
			}
		})
		seen[tt.kind] = true
	}
	for kind := KindBool; kind <= KindComplex128; kind++ {
		if !seen[kind] {
			t.Errorf("no type of the kind %d in the test", kind)
		}
	}
}

// TestSymbolPrefix checks the start of the symbols of a package, by its
// import path (SPEC §16.5).
func TestSymbolPrefix(t *testing.T) {
	tests := []struct {
		name string
		path string
		want string
	}{
		{"one name", "main", "main"},
		{"a package of the library", "encoding/json", "encoding__json"},
		{"a path of a module", "example.com/my-app/x_y", "example_com__my_app__x_y"},
		{"a path that starts with a digit", "8.1-pass", "_8_1_pass"},
		{"a digit after the first character", "v2/9lives", "v2__9lives"},
		{"letters of other alphabets", "βήτα/x", "______x"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := symbolPrefix(tt.path); got != tt.want {
				t.Errorf("symbolPrefix(%q) = %q, want %q", tt.path, got, tt.want)
			}
		})
	}
}
