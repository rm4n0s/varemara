package types

import (
	"strings"
	"testing"
)

// TestNoStepDirective checks "//vare:nostep" above a package clause
// (SPEC §4.5): a package of the standard library may have it, and its
// functions are then no steps of a route (SPEC P30); any other package
// may not.
func TestNoStepDirective(t *testing.T) {
	tests := []struct {
		name   string
		std    bool
		src    string
		noStep bool
		want   string
	}{
		{"a package of the library", true, "//vare:nostep\npackage sync\n\nfunc Lock() {}\n", true, ""},
		{"under the comment of the package", true, "// Package sync has locks.\n//\n//vare:nostep\npackage sync\n", true, ""},
		{"a package of the library without it", true, "package strings\n\nfunc Len() {}\n", false, ""},
		{"a package of a program", false, "//vare:nostep\npackage p\n", false,
			"a.vare:1:1: //vare:nostep is for the packages of the standard library: every function of a program is a step of its routes (SPEC §4.5)"},
		{"with an argument", true, "//vare:nostep all\npackage sync\n", false, `a.vare:1:1: //vare:nostep takes no argument (found "all")`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, diags := checkConfig(t, &Config{Std: tt.std}, tt.src)
			if got := strings.Join(diags, "\n"); got != tt.want {
				t.Errorf("diagnostics:\n%s\nwant:\n%s", got, tt.want)
			}
			if got := res.Pkg.NoStep(); got != tt.noStep {
				t.Errorf("NoStep() = %v, want %v", got, tt.noStep)
			}
		})
	}
}
