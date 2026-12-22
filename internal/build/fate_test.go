package build

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/types"
)

// TestFateImport checks that a package which grows an outcome, or names
// context.fate, has the package destiny without importing it (SPEC §10.3), and that a package which does neither does not.
// covers: VR-0835
func TestFateImport(t *testing.T) {
	lib := fstest.MapFS{
		"runtime/runtime.vare": {Data: []byte("package runtime\n\ntype Allocator interface{}\n")},
		"destiny/destiny.vare": {Data: []byte("package destiny\n\ntype Tree struct{ n int }\n\nfunc NewTree() *Tree { return nil }\n")},
		"plain/plain.vare":     {Data: []byte("package plain\n\nfunc Nothing() {}\n")},
	}
	tests := []struct {
		name      string
		src       string
		std       fstest.MapFS
		wantOrder string
		want      bool   // the package main has destiny
		wantDiag  string // the one diagnostic, or ""
	}{
		{
			"a grow statement",
			"package main\n\nfunc hit() grows Hit { grow Hit() }\n\nfunc main() { hit() }\n",
			lib, "runtime destiny main", true, "",
		},
		{
			"context.fate",
			"package main\n\nfunc main() { println(context.fate == nil) }\n",
			lib, "runtime destiny main", true, "",
		},
		{
			"the package is imported besides",
			"package main\n\nimport \"destiny\"\n\nfunc main() { context.fate = destiny.NewTree() }\n",
			lib, "runtime destiny main", true, "",
		},
		{
			"a package that does neither",
			"package main\n\nimport \"plain\"\n\nfunc main() { plain.Nothing() }\n",
			lib, "runtime plain main", false, "",
		},
		{
			"a library without the package",
			"package main\n\nfunc hit() grows Hit {\n\tgrow Hit()\n}\n\nfunc main() { hit() }\n",
			fstest.MapFS{"runtime/runtime.vare": lib["runtime/runtime.vare"]}, "runtime main", false,
			"main.vare:4:2: package destiny not found: it is not in the module",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, dir, "main.vare", tt.src)
			set := source.NewSet()
			var diags source.Diagnostics
			conf := &Config{Std: tt.std}
			pkgs, err := conf.LoadProgram(dir, set, &diags)
			if err != nil {
				t.Fatal(err)
			}
			got := diagnostics(t, set, &diags)
			switch {
			case tt.wantDiag == "" && diags.Len() != 0:
				t.Fatalf("diagnostics:\n%s", got)
			case tt.wantDiag != "" && (diags.Len() != 1 || !strings.Contains(got, tt.wantDiag)):
				t.Fatalf("diagnostics:\n%s\nwant one with %q", got, tt.wantDiag)
			}
			var paths []string
			for _, p := range pkgs {
				paths = append(paths, p.Path)
			}
			if order := strings.Join(paths, " "); order != tt.wantOrder {
				t.Errorf("packages in the order %q, want %q", order, tt.wantOrder)
			}
			main := pkgs[len(pkgs)-1]
			d, has := main.Imports[types.DestinyPath]
			if has != tt.want && tt.wantDiag == "" {
				t.Errorf("the package main has destiny: %t, want %t", has, tt.want)
			}
			if tt.want && (d == nil || d.Result == nil || !d.Std) {
				t.Errorf("the package destiny of main is %+v", d)
			}
		})
	}
}

// TestCancelImport checks the same for a package that names context.cancel
// and the package cancel (SPEC §17.3), and that a package which names both fields has both packages.
// covers: VR-1708 VR-1709
func TestCancelImport(t *testing.T) {
	lib := fstest.MapFS{
		"runtime/runtime.vare": {Data: []byte("package runtime\n\ntype Allocator interface{}\n")},
		"destiny/destiny.vare": {Data: []byte("package destiny\n\ntype Tree struct{ n int }\n")},
		"cancel/cancel.vare":   {Data: []byte("package cancel\n\ntype Token struct{ n int }\n\nfunc Done() bool { return context.cancel != nil }\n")},
	}
	tests := []struct {
		name, src, wantOrder, wantDiag string
		std                            fstest.MapFS
	}{
		{"read", "package main\n\nfunc main() { println(context.cancel == nil) }\n", "runtime cancel main", "", lib},
		{"assigned", "package main\n\nfunc main() { context.cancel = nil }\n", "runtime cancel main", "", lib},
		{"both", "package main\n\nfunc main() { println(context.cancel == nil, context.fate == nil) }\n", "runtime destiny cancel main", "", lib},
		{"imported besides", "package main\n\nimport \"cancel\"\n\nfunc main() { println(cancel.Done(), context.cancel == nil) }\n", "runtime cancel main", "", lib},
		{"neither", "package main\n\nfunc main() {}\n", "runtime main", "", lib},
		{
			"a library without the package", "package main\n\nfunc main() { context.cancel = nil }\n", "runtime main",
			"main.vare:3:15: package cancel not found: it is not in the module",
			fstest.MapFS{"runtime/runtime.vare": lib["runtime/runtime.vare"]},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, dir, "main.vare", tt.src)
			set := source.NewSet()
			var diags source.Diagnostics
			pkgs, err := (&Config{Std: tt.std}).LoadProgram(dir, set, &diags)
			if err != nil {
				t.Fatal(err)
			}
			got := diagnostics(t, set, &diags)
			if (tt.wantDiag == "" && diags.Len() != 0) || !strings.Contains(got, tt.wantDiag) {
				t.Fatalf("diagnostics:\n%s\nwant %q", got, tt.wantDiag)
			}
			var paths []string
			for _, p := range pkgs {
				paths = append(paths, p.Path)
			}
			if order := strings.Join(paths, " "); order != tt.wantOrder {
				t.Errorf("packages in the order %q, want %q", order, tt.wantOrder)
			}
		})
	}
}
