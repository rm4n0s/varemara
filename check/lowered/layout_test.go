package lowered

import (
	"strings"
	"testing"
)

// TestLayouts reads structs whose layout does not follow from their fields, and
// structs that hold themselves.
func TestLayouts(t *testing.T) {
	const later = "type B size 8 align 8 {\n\tx int64 at 0\n}\n"
	for _, c := range []struct{ name, types, want string }{
		{"a struct in front of its field", "type A size 8 align 8 {\n\tb B at 0\n}\n" + later, ""},
		{"a struct in front of its field, at another place", "type A size 16 align 8 {\n\tb B at 8\n}\n" + later, "a field is not where the ones before it end; expected 0; field b; offset 8; type A"},
		{"itself", "type A size 8 align 8 {\n\ta A at 0\n}\n", "a struct is a part of itself; field a; type A"},
		{"itself, and nothing else", "type A size 0 align 1 {\n\ta A at 0\n}\n", "a struct is a part of itself; field a; type A"},
		{"an array of itself", "type A size 0 align 1 {\n\ta [0][2]A at 0\n}\n", "a struct is a part of itself; field a; type A"},
		{"two that hold each other", "type A size 8 align 8 {\n\tn int64 at 0\n\tb B at 8\n}\ntype B size 0 align 1 {\n\ta A at 0\n}\n", "a struct is a part of itself; field b; type A"},
		{"one that holds two that hold each other", "type C size 0 align 1 {\n\tb B at 0\n}\ntype A size 0 align 1 {\n\tb B at 0\n}\ntype B size 0 align 1 {\n\ta A at 0\n}\n", "a struct is a part of itself; field b; type A"},
		{"addresses of itself", "type A size 16 align 8 {\n\ta *A at 0\n\tf func(A) A at 8\n}\n", ""},
		{"one struct twice", "type A size 16 align 8 {\n\ta B at 0\n\tb B at 8\n}\n" + later, ""},
		{"a union", "type U size 16 align 8 union {\n\ta [9]uint8 at 0\n\tb uint64 at 0\n}\n", ""},
		{"a union member outside the shared storage", "type U size 16 align 8 union {\n\ta [9]uint8 at 0\n\tb uint64 at 8\n}\n", "a field is not where the ones before it end; expected 0; field b; offset 8; type U"},
		{"a packed union", "type U size 8 align 8 packed union {\n\ta uint64 at 0\n}\n", "a union must have its own nonempty layout; type U"},
		{"no alignment", "type A size 0 align 1 {\n\tb B at 0\n}\ntype B size 0 align 0 {\n}\n", "a field has no alignment; field b; type A"},
		{"no alignment, packed", "type A size 0 align 1 packed {\n\tb B at 0\n}\ntype B size 0 align 1 {\n}\n", ""},
		{"another size", strings.Replace(later, "size 8", "size 16", 1), "a struct does not have the size and the alignment of its fields; align 8; expected align 8; expected size 8; size 16; type B"},
		{"another alignment", strings.Replace(later, "align 8", "align 4", 1), "a struct does not have the size and the alignment of its fields; align 4; expected align 8; expected size 8; size 8; type B"},
	} {
		_, err := Read([]byte("varemara lowered 2\nfile 1 \"x\"\n" + c.types + "end " + string(rune('0'+strings.Count("\n"+c.types, "\ntype "))) + " 0 0 0\n"))
		got := ""
		if err != nil {
			got = said(err)
		}
		if got != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.name, got, c.want)
		}
	}
}
