package types

import "testing"

// TestStructIdentity checks what makes two struct types one type (SPEC
// §5): the fields with their names, types and tags, and //vare:packed. A
// conversion compares them without the tags.
func TestStructIdentity(t *testing.T) {
	const src = `package a

type Plain struct {
	X int
	Y string
}

type Tagged struct {
	X int ` + "`json:\"x\"`" + `
	Y string
}

type OtherTag struct {
	X int ` + "`json:\"y\"`" + `
	Y string
}

type Renamed struct {
	Z int
	Y string
}

type Retyped struct {
	X int32
	Y string
}

//vare:packed
type Packed struct {
	X int
	Y string
}

type Nested struct {
	In struct {
		A int ` + "`a`" + `
	}
}

type NestedOther struct {
	In struct {
		A int ` + "`b`" + `
	}
}
`
	res, diags := checkSource(t, src)
	if len(diags) != 0 {
		t.Fatalf("diagnostics: %v", diags)
	}
	under := func(name string) Type {
		obj := res.Pkg.Scope().Lookup(name)
		if obj == nil {
			t.Fatalf("no type %s", name)
		}
		return obj.Type().Underlying()
	}
	tests := []struct {
		a, b        string
		same, loose bool // identical, and identical without the tags
	}{
		{"Plain", "Plain", true, true},
		{"Tagged", "Tagged", true, true},
		{"Plain", "Tagged", false, true},
		{"Tagged", "OtherTag", false, true},
		{"Plain", "Renamed", false, false},
		{"Plain", "Retyped", false, false},
		{"Plain", "Packed", false, false},
		{"Nested", "NestedOther", false, true},
	}
	for _, tt := range tests {
		t.Run(tt.a+"/"+tt.b, func(t *testing.T) {
			a, b := under(tt.a), under(tt.b)
			if got := Identical(a, b); got != tt.same {
				t.Errorf("Identical(%s, %s) = %v, want %v", tt.a, tt.b, got, tt.same)
			}
			if got := Identical(b, a); got != tt.same {
				t.Errorf("Identical(%s, %s) = %v, want %v", tt.b, tt.a, got, tt.same)
			}
			if got := IdenticalIgnoreTags(a, b); got != tt.loose {
				t.Errorf("IdenticalIgnoreTags(%s, %s) = %v, want %v", tt.a, tt.b, got, tt.loose)
			}
		})
	}
}
