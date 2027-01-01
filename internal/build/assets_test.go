package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/rm4n0s/varemara/internal/hosttest"
	"github.com/rm4n0s/varemara/internal/source"
)

// covers: VR-3535 VR-3536
func TestAssetSelection(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "vare.mod", "module example.org/m\n")
	for _, sub := range []string{"images", "module"} {
		if err := os.Mkdir(filepath.Join(dir, sub), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	write(t, dir, "images/icon", "\x00\xff")
	write(t, dir, "module/vare.mod", "module example.org/n\n")
	write(t, dir, "module/icon", "hidden")
	write(t, dir, "a", "")
	write(t, dir, "excluded.vare", "//vare:build omit\npackage p\n//vare:embed missing\nvar none string\n")
	conf := Config{Std: fstest.MapFS{"embed/fs.vare": {Data: []byte("package embed\ntype FS struct{}\n")}}}
	for _, tc := range []struct{ body, want string }{
		{"//vare:embed images/icon\nvar data string", ""},
		{"import e \"embed\"\n//vare:embed images/icon\n//vare:embed a\nvar files e.FS", ""},
		{"//vare:embed a\nvar x int", "string or embed.FS"},
		{"//vare:embed a\nvar x string = \"abc\"", "one package variable"},
		{"//vare:embed a\nvar a,b string", "one package variable"},
		{"//vare:embed a\n//vare:embed a\nvar x string", "duplicate"},
		{"//vare:embed a\n//vare:embed images/icon\nvar x string", "one path"},
		{"//vare:embed a\nvar _ string", "one package variable"},
		{"//vare:embed a\ntype T string", "one package variable"},
		{"var (\n//vare:embed a\nx string\n)", "one package variable"},
		{"//vare:embed a\nconst x = 1", "one package variable"},
	} {
		write(t, dir, "p.vare", "package p\n"+tc.body+"\n")
		set := source.NewSet()
		var d source.Diagnostics
		pkgs, err := conf.Load(dir, set, &d)
		if err != nil {
			t.Fatal(err)
		}
		if tc.want != "" {
			if d.Len() != 1 || !strings.Contains(d.List()[0].Msg, tc.want) || set.Position(d.List()[0].Pos).Col != 1 {
				t.Errorf("%s: %v", tc.body, d.List())
			}
			continue
		}
		if d.Len() != 0 {
			t.Fatal(d.List())
		}
		got := pkgs[len(pkgs)-1].Assets
		if len(got) != strings.Count(tc.body, "//vare:embed") || got[len(got)-1].Path != "images/icon" || string(got[len(got)-1].Data) != "\x00\xff" || len(got) == 2 && (got[0].Path != "a" || len(got[0].Data) != 0) {
			t.Fatalf("assets %v", got)
		}
	}
	for _, name := range []string{"", "/a", "C:/a", "a\\b", "images/./icon", "images//icon", "images/../a", "a/", "missing", "images", "module/icon", "a/x", "../a"} {
		t.Run(name, func(t *testing.T) { checkBadAsset(t, dir, name) })
	}
	for _, name := range []string{"a", "images"} {
		t.Run("link-"+name, func(t *testing.T) {
			if err := os.Symlink(name, filepath.Join(dir, "link-"+name)); err != nil {
				t.Skip(err)
			}
			path := "link-" + name
			if name == "images" {
				path += "/icon"
			}
			checkBadAsset(t, dir, path)
		})
	}
}

func checkBadAsset(t *testing.T, dir, path string) {
	t.Helper()
	write(t, dir, "p.vare", "package p\n//vare:embed "+path+"\nvar data string\n")
	set := source.NewSet()
	var d source.Diagnostics
	if _, err := Load(dir, set, &d); err != nil {
		t.Fatal(err)
	}
	if d.Len() != 1 || !strings.Contains(d.List()[0].Msg, "embed") {
		t.Fatalf("%q: %v", path, d.List())
	}
	if pos := set.Position(d.List()[0].Pos); pos.Line != 2 || pos.Col != 1 {
		t.Fatalf("%q: %v", path, pos)
	}
}

// covers: VR-3537
func TestEmbeddedWithoutSources(t *testing.T) {
	for _, backend := range hostBackends(t) {
		t.Run(backend, func(t *testing.T) {
			t.Parallel()
			needRun(t, backend)
			src := t.TempDir()
			write(t, src, ModFile, "module example.org/assets\n")
			write(t, src, "data", "\x00\xffz")
			write(t, src, "main.vare", `package main
import "embed"
//vare:embed data
var files embed.FS
//vare:embed data
var raw string
var initialized = read()
func read() int {
 b,err:=files.ReadFile("data")
 if err!=nil {panic(err.Message)}
 defer free(b)
 return int(b[0])+int(b[1])+int(raw[2])
}
func main(){println(initialized,read())}
`)
			bin := filepath.Join(t.TempDir(), "app")
			opts := Options{Dir: src, Output: bin, Backend: backend}
			if backend == BackendNative {
				opts.CC = hosttest.LinkCC(t, "")
			}
			res, err := Build(opts)
			if err != nil {
				t.Fatal(err)
			}
			if res.Diags.Len() != 0 {
				t.Fatal(diagnostics(t, res.Set, res.Diags))
			}
			if err := os.RemoveAll(src); err != nil {
				t.Fatal(err)
			}
			cmd := hosttest.Timed(t, 60, bin)
			cmd.Dir = filepath.Dir(bin)
			if out, err := cmd.CombinedOutput(); err != nil || string(out) != "377 377\n" {
				t.Fatalf("after deleting sources: %q, %v", out, err)
			}
		})
	}
}
