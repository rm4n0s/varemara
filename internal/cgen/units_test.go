package cgen

import (
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"
)

// covers: VR-3483
func TestProjectPaths(t *testing.T) {
	input := []Unit{{Path: "main/foo.c"}, {Path: "main/Foo.c"}, {Path: "main/aux.c"}, {Path: "main/é.c"}, {Path: "main/%41.c"}, {Path: "main/Bar.c"}, {Path: "main/X/m.c"}, {Path: "main/x/n.c"}}
	for i := 0; i < 2; i++ {
		units := slices.Clone(input)
		if i != 0 {
			slices.Reverse(units)
		}
		if err := ProjectPaths(units); err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, u := range units {
			got = append(got, u.Path)
		}
		want := "main/%2541.c main/%46oo.c main/%58/m.c main/%61ux.c main/%C3%A9.c main/Bar.c main/foo.c main/x/n.c"
		if strings.Join(got, " ") != want {
			t.Errorf("got %v, want %s", got, want)
		}
	}
}

func TestProjectPathErrors(t *testing.T) {
	for _, tc := range []struct {
		paths []string
		tag   string
	}{
		{[]string{"main/../x.c"}, tagInvalidUnitPath},
		{[]string{"/x.c"}, tagInvalidUnitPath},
		{[]string{"main/a\\b.c"}, tagInvalidUnitPath},
		{[]string{"main/x.c", "main/x.c"}, tagDuplicateUnit},
		{[]string{"main/x.c/z.c", "main/x.c"}, tagUnitDirectoryClash},
	} {
		var units []Unit
		for _, p := range tc.paths {
			units = append(units, Unit{Path: p})
		}
		err := ProjectPaths(units)
		appErr, ok := errors.FromError(err)
		if !ok {
			t.Fatalf("%v: expected tagged error, got %v", tc.paths, err)
		}
		if appErr.Tag != tc.tag || !appErr.HasRoute("ProjectPaths."+tc.tag) {
			t.Errorf("%v: unexpected route %s", tc.paths, appErr.Route())
		}
	}
}
