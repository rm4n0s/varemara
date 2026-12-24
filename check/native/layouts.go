package native

import (
	"fmt"
	"strings"

	"github.com/rm4n0s/varemara/check/lowered"
)

// A layout is a struct of SPEC §21, with the type of each field: a word (the
// address of something, or a number of 64 bits), a string, a slice, another
// struct, and so on. It is written from §21 and not from the compiler.
type layout struct {
	name   string
	fields string
}

// layouts are the structs that §21 gives a layout and that a program can have.
// The types of their fields are those of the source in short: word stands for
// every address and every integer of 64 bits.
func layouts() []layout {
	return []layout{
		{"String", "word word"},
		{"Slice", "word word word"},
		{"Dynamic", "word word word Interface"},
		{"Interface", "word word"},
		{"FuncValue", "word word"},
		{"Frame", "word word"},
		{"Context", "word word Interface Interface word word word word"},
		{"Complex64", "float32 float32"},
		{"Complex128", "float64 float64"},
		{"runtime_Type", "String word word uint8 bool word word word Slice"},
		{"runtime_Itab", "word word"},
		{"runtime_MapType", "word word word word word word word"},
		{"runtime_Shape", "word word word word Slice word Slice"},
		{"runtime_ShapeField", "String String word word uint8 Slice"},
		{"runtime_ShapeVia", "String word word uint8"},
		{"runtime_shapeRefl", "runtime_Shape word"},
		{"runtime_Refl", "String String uint8 Slice Slice word word runtime_Itab word"},
		{"runtime_ReflMethod", "String String word word word word"},
		{"runtime_ReflField", "String String"},
		{"runtime_ReflFunc", "Slice Slice uint8 word"},
		{"runtime_CallFrame", "word word word word word word word"},
		{"runtime_FuncDesc", "String String String word"},
		{"runtime_Frame", "word word"},
		{"runtime_BranchFrame", "runtime_Frame String bool"},
		{"runtime_PlaceFrame", "runtime_Frame word"},
		{"runtime_Context", "word word Interface Interface word word word word"},
		{"runtime_Place", "Interface word word word"},
		{"runtime_Step", "word String"},
		{"runtime_Tag", "String String String"},
		{"runtime_Site", "word String String word word"},
		{"runtime_ErrorRecord", "word Interface word word"},
		{"runtime_Value", "uint8 word"},
		{"runtime_Meta", "String uint8 word"},
		{"runtime_CallSite", "String word"},
	}
}

// wrongLayouts compares the structs of the lowered form that §21 gives a layout
// with that layout. The sizes and the offsets follow from the fields, which the
// reader of the lowered form has looked at.
func wrongLayouts(low *lowered.Program) []string {
	var bad []string
	kind := func(t *lowered.Type) string {
		switch {
		case t.Kind == lowered.Struct && t.Struct.Of != nil && t.Struct.Dynamic:
			return "Dynamic"
		case t.Kind == lowered.Struct && t.Struct.Of != nil:
			return "Slice"
		case t.Address(), t.Kind == lowered.Int64, t.Kind == lowered.Uint64:
			return "word"
		default:
			return t.String()
		}
	}
	for _, l := range layouts() {
		s := low.Struct(l.name)
		if s == nil {
			continue
		}
		var have []string
		for _, f := range s.Fields {
			have = append(have, kind(f.Type))
		}
		if got := strings.Join(have, " "); got != l.fields || s.Packed {
			bad = append(bad, fmt.Sprintf("the struct %s has the fields %s, and SPEC §21 gives it %s", l.name, got, l.fields))
		}
	}
	return bad
}
