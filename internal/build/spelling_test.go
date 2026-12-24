package build

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/rm4n0s/varemara/internal/source"
)

// TestImportSpelling: the letters of an import path have the case of the
// directories, also where the file system finds them with another one, as on a
// Mac. The packages of the module of the program and those of another module are
// looked for alike.
func TestImportSpelling(t *testing.T) {
	dir := t.TempDir()
	other := filepath.Join(dir, "other")
	app := filepath.Join(dir, "App")
	for _, d := range []string{filepath.Join(app, "Kit", "low"), filepath.Join(other, "low")} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
		write(t, d, "low.vare", "package low\n\nconst X = 1\n")
	}
	write(t, app, ModFile, "module example.org/app\n\nrequire example.org/other v1.0.0\n\nreplace example.org/other => ../other\n")
	write(t, other, ModFile, "module example.org/other\n")
	for _, tt := range []struct{ path, noDir string }{
		{"example.org/app/Kit/low", ""},
		{"example.org/app/Kit/Low", filepath.Join(app, "Kit", "Low")},
		{"example.org/app/kit/low", filepath.Join(app, "kit", "low")},
		{"example.org/other/low", ""},
		{"example.org/other/LOW", filepath.Join(other, "LOW")},
	} {
		t.Run(tt.path, func(t *testing.T) {
			write(t, app, "main.vare", "package main\n\nimport low \""+tt.path+"\"\n\nfunc main() { _ = low.X }\n")
			set, diags := source.NewSet(), source.Diagnostics{}
			if _, err := Load(app, set, &diags); err != nil {
				t.Fatal(err)
			}
			module := "example.org/app"
			if filepath.Dir(tt.noDir) == other {
				module = "example.org/other"
			}
			want := ""
			if tt.noDir != "" {
				want = filepath.Join(app, "main.vare") + ":3:12: package " + tt.path + " not found: the module " + module + " has no directory " + tt.noDir + "\n"
			}
			if got := diagnostics(t, set, &diags); got != want {
				t.Errorf("diagnostics:\n%swant:\n%s", got, want)
			}
		})
	}
}

// TestImportSpellingHere: the same for a program that is built in its own
// directory, "varemara build .", where a package of the module has a name without
// a directory above it.
func TestImportSpellingHere(t *testing.T) {
	app := t.TempDir()
	if err := os.MkdirAll(filepath.Join(app, "low", "deep"), 0o700); err != nil {
		t.Fatal(err)
	}
	write(t, app, ModFile, "module example.org/app\n")
	write(t, filepath.Join(app, "low"), "low.vare", "package low\n\nconst X = 1\n")
	write(t, filepath.Join(app, "low", "deep"), "low.vare", "package low\n\nconst X = 1\n")
	t.Chdir(app)
	for _, tt := range []struct{ path, noDir string }{
		{"low", ""},
		{"low/deep", ""},
		{"Low", "Low"},
		{"Low/deep", filepath.Join("Low", "deep")},
		{"low/Deep", filepath.Join("low", "Deep")},
	} {
		t.Run(tt.path, func(t *testing.T) {
			write(t, app, "main.vare", "package main\n\nimport low \"example.org/app/"+tt.path+"\"\n\nfunc main() { _ = low.X }\n")
			set, diags := source.NewSet(), source.Diagnostics{}
			if _, err := Load(".", set, &diags); err != nil {
				t.Fatal(err)
			}
			want := ""
			if tt.noDir != "" {
				want = "main.vare:3:12: package example.org/app/" + tt.path + " not found: the module example.org/app has no directory " + tt.noDir + "\n"
			}
			if got := diagnostics(t, set, &diags); got != want {
				t.Errorf("diagnostics:\n%swant:\n%s", got, want)
			}
		})
	}
}
