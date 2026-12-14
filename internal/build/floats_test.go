package build

import (
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/std"
)

// withComplex returns lib with a package whose function prints a complex64.
func withComplex(lib fstest.MapFS) fstest.MapFS {
	out := fstest.MapFS{}
	for name, f := range lib {
		out[name] = f
	}
	out["cplx/cplx.vare"] = &fstest.MapFile{Data: []byte("package cplx\n\nfunc Show(x complex64) { println(x / 2) }\n")}
	return out
}

// TestFloats checks that a program which writes a float with print or
// println has the package that formats it without importing it (SPEC
// §4.4), in its place among the packages, and that a program which
// writes none does not have it.
func TestFloats(t *testing.T) {
	lib := fstest.MapFS{
		"runtime/runtime.vare":          {Data: []byte("package runtime\n\ntype Allocator interface{}\n")},
		"mem/mem.vare":                  {Data: []byte("package mem\n\nfunc Zero() {}\n")},
		"math/bits/bits.vare":           {Data: []byte("package bits\n\nfunc Len64(x uint64) int { return 0 }\n")},
		"internal/strconv/strconv.vare": {Data: []byte("package strconv\n\nimport (\n\t\"math/bits\"\n\t\"mem\"\n)\n\nfunc printFloat(v float64, bitSize int) {\n\tmem.Zero()\n\t_ = bits.Len64(1)\n}\n")},
		"strconv/strconv.vare":          {Data: []byte("package strconv\n\nimport \"internal/strconv\"\n\nconst IntSize = strconv.IntSize\n")},
		"plain/plain.vare":              {Data: []byte("package plain\n\nimport \"mem\"\n\nfunc Nothing() { mem.Zero() }\n")},
		"half/half.vare":                {Data: []byte("package half\n\nfunc Show(x float32) { println(x / 2) }\n")},
	}
	lib["internal/strconv/size.vare"] = &fstest.MapFile{Data: []byte("package strconv\n\nconst IntSize = 64\n")}
	bare := fstest.MapFS{"runtime/runtime.vare": lib["runtime/runtime.vare"]}
	tests := []struct {
		name      string
		src       string
		std       fstest.MapFS
		wantOrder string
		wantDiag  string // the one diagnostic, or ""
	}{
		{
			"a float in the package main",
			"package main\n\nfunc main() { println(1.5) }\n",
			lib, "runtime math/bits mem internal/strconv main", "",
		},
		{
			"a float in a package that main imports",
			"package main\n\nimport \"half\"\n\nfunc main() { half.Show(3) }\n",
			lib, "runtime math/bits mem internal/strconv half main", "",
		},
		{
			"behind a package of the program that it imports",
			"package main\n\nimport \"plain\"\n\nfunc main() {\n\tplain.Nothing()\n\tprint(0.5)\n}\n",
			lib, "runtime mem math/bits internal/strconv plain main", "",
		},
		{
			"the package is in the program already",
			"package main\n\nimport \"strconv\"\n\nfunc main() { println(1.5, strconv.IntSize) }\n",
			lib, "runtime math/bits mem internal/strconv strconv main", "",
		},
		{
			"a complex number in the package main",
			"package main\n\nfunc main() { println(1.5i) }\n",
			lib, "runtime math/bits mem internal/strconv main", "",
		},
		{
			"a complex64 in a package that main imports",
			"package main\n\nimport \"cplx\"\n\nfunc main() { cplx.Show(3) }\n",
			withComplex(lib), "runtime math/bits mem internal/strconv cplx main", "",
		},
		{
			"no float is printed",
			"package main\n\nimport \"plain\"\n\nfunc main() {\n\tplain.Nothing()\n\tprintln(1, \"a\", 5/2)\n}\n",
			lib, "runtime mem plain main", "",
		},
		{
			"a program with a mistake",
			"package main\n\nfunc main() {\n\tprintln(1.5)\n\tprintln(none)\n}\n",
			lib, "runtime main", "main.vare:5:10: undefined: none",
		},
		{
			"a library without the package",
			"package main\n\nfunc main() {\n\tprintln(\"half\", 0.5)\n}\n",
			bare, "runtime main", "main.vare:4:18: package internal/strconv not found: it is not in the module",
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
				if tt.wantDiag == "" && p.Result == nil {
					t.Errorf("the package %s is not checked", p.Path)
				}
			}
			if order := strings.Join(paths, " "); order != tt.wantOrder {
				t.Errorf("packages in the order %q, want %q", order, tt.wantOrder)
			}
		})
	}

	// A package that is only checked is not built: nothing is added.
	t.Run("a package that is not built", func(t *testing.T) {
		dir := t.TempDir()
		write(t, dir, "main.vare", "package main\n\nfunc main() { println(1.5) }\n")
		set := source.NewSet()
		var diags source.Diagnostics
		pkgs, err := (&Config{Std: lib}).Load(dir, set, &diags)
		if err != nil {
			t.Fatal(err)
		}
		if diags.Len() != 0 {
			t.Fatalf("diagnostics:\n%s", diagnostics(t, set, &diags))
		}
		if len(pkgs) != 1 || pkgs[0].Path != "main" {
			t.Errorf("%d packages, want the package main alone", len(pkgs))
		}
	})

	// The tests of a package, with the library of the compiler: a test
	// that prints a float brings the package, behind what it imports.
	for _, tt := range []struct {
		name string
		test string
		want bool
	}{
		{"a test that prints a float", "package calc\n\nimport \"testing\"\n\nfunc TestHalf(t *testing.T) { println(Half(3)) }\n", true},
		{"a test that prints none", "package calc\n\nimport \"testing\"\n\nfunc TestHalf(t *testing.T) { println(Half(3) > 1) }\n", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, dir, "vare.mod", "module calc\n")
			write(t, dir, "calc.vare", "package calc\n\nfunc Half(x float64) float64 { return x / 2 }\n")
			write(t, dir, "calc_test.vare", tt.test)
			set := source.NewSet()
			var diags source.Diagnostics
			// The library without fmt: fmt, which writes the lines of the
			// tests, imports strconv and so internal/strconv.
			pkgs, err := (&Config{Std: withoutFmt{std.FS}}).LoadTest(dir, set, &diags)
			if err != nil {
				t.Fatal(err)
			}
			if diags.Len() != 0 {
				t.Fatalf("diagnostics:\n%s", diagnostics(t, set, &diags))
			}
			index := map[string]int{}
			for i, p := range pkgs {
				index[p.Path] = i + 1
			}
			at := index[lower.StrconvPath]
			if (at != 0) != tt.want {
				t.Fatalf("the program has the package %s: %t, want %t", lower.StrconvPath, at != 0, tt.want)
			}
			if !tt.want {
				return
			}
			if pkgs[0].Path != lower.RuntimePath || pkgs[len(pkgs)-1].Path != "main" {
				t.Errorf("the first package is %s and the last %s, want the runtime and main", pkgs[0].Path, pkgs[len(pkgs)-1].Path)
			}
			for path, q := range pkgs[at-1].Imports {
				if q.Result != nil && q.Result.Info != nil && index[path] > at {
					t.Errorf("the package %s stands before %s, which it imports", lower.StrconvPath, path)
				}
			}
			if index["calc"] < at {
				t.Errorf("the package %s stands behind the package under test", lower.StrconvPath)
			}
		})
	}
}

// withoutFmt is a library without the package fmt.
type withoutFmt struct {
	fs.FS
}

func (w withoutFmt) Open(name string) (fs.File, error) {
	if name == FmtPath || strings.HasPrefix(name, FmtPath+"/") {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
	}
	return w.FS.Open(name)
}
