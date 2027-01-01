package build

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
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

// covers: VR-3538
func TestAssetSnapshot(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, ModFile, "module example.org/assets\n")
	write(t, dir, "data", "old")
	write(t, dir, "p.vare", "package p\n//vare:embed data\nvar text string\n")
	set := source.NewSet()
	var d source.Diagnostics
	pkgs, err := Load(dir, set, &d)
	if err != nil {
		t.Fatal(err)
	}
	if d.Len() != 0 {
		t.Fatal(d.List())
	}
	p := pkgs[len(pkgs)-1]
	p.Assets = nil
	ld := loader{inputs: &inputs{}, diags: &d}
	ld.selectAssets(p)
	write(t, dir, "data", "new")
	ld.selectAssets(p)
	if len(p.Assets) != 2 || len(ld.inputs.list) != 1 {
		t.Fatal(p.Assets, ld.inputs.list)
	}
	for _, a := range p.Assets {
		if string(a.Data) != "old" || ld.inputs.list[0].Sum != hashOf(a.Data) {
			t.Fatalf("emitted %q differs from snapshot", a.Data)
		}
	}
}

func changeAsset(t *testing.T, dir, name, data string) {
	t.Helper()
	path := filepath.Join(dir, name)
	st, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if st.Size() != int64(len(data)) {
		t.Fatal("size changed")
	}
	write(t, dir, name, data)
	if err := os.Chtimes(path, st.ModTime(), st.ModTime()); err != nil {
		t.Fatal(err)
	}
}

// covers: VR-3538
func TestAssetCache(t *testing.T) {
	nativeOnly(t)
	app := cacheProgram(t)
	dep := filepath.Join(filepath.Dir(app), "text")
	if err := os.Mkdir(filepath.Join(dep, "icons"), 0700); err != nil {
		t.Fatal(err)
	}
	write(t, dep, "text.vare", "package text\n//vare:embed icons/raw\nvar Width string\n")
	write(t, dep, "icons/raw", "abc")
	write(t, app, "main_test.vare", "package main\nimport (\"testing\"; \"mod/text\")\n//vare:embed expected\nvar want string\nfunc TestText(t *testing.T){if text.Width!=want {t.Fail()}}\n")
	write(t, app, "expected", "abc")
	write(t, app, "excluded.vare", "//vare:build omit\npackage main\n//vare:embed unused\nvar unused string\n")
	write(t, app, "unused", "one")
	o := Options{Dir: app, Backend: BackendNative, Test: true, Cache: t.TempDir()}
	build := func(why string, hit bool) []byte {
		t.Helper()
		prog, cached := cachedBuild(t, o)
		if cached != hit {
			t.Fatalf("%s: cached=%v", why, cached)
		}
		t.Logf("%s: %s", why, map[bool]string{true: "hit", false: "miss"}[hit])
		return prog
	}
	before := build("cold test", false)
	build("unchanged", true)
	changeAsset(t, app, "unused", "two")
	build("excluded file changed", true)
	changeAsset(t, dep, "icons/raw", "xyz")
	after := build("dependency bytes changed, same size and mtime", false)
	if bytes.Equal(before, after) {
		t.Fatal("stale dependency")
	}
	changeAsset(t, app, "expected", "xyz")
	if bytes.Equal(after, build("test bytes changed, same size and mtime", false)) {
		t.Fatal("stale test")
	}
	build("repeated test", true)
	reject := func(why string) {
		t.Helper()
		o.Output = filepath.Join(t.TempDir(), "bad")
		res, err := Build(o)
		if err != nil {
			t.Fatal(err)
		}
		if res.Cached || res.Diags.Len() == 0 || !strings.Contains(res.Diags.List()[0].Msg, "cannot embed") {
			t.Fatalf("%s: cached %v, diagnostics %v", why, res.Cached, res.Diags.List())
		}
		t.Logf("%s: miss, diagnosed", why)
	}
	write(t, dep, "icons/vare.mod", "module other\n")
	reject("new module boundary")
	for _, name := range []string{"icons/vare.mod", "icons/raw"} {
		if err := os.Remove(filepath.Join(dep, name)); err != nil {
			t.Fatal(err)
		}
	}
	reject("deleted input")
	if err := os.Symlink(filepath.Join(app, "expected"), filepath.Join(dep, "icons/raw")); err != nil {
		t.Fatal(err)
	}
	reject("same bytes through symlink")
}

// covers: VR-3538
func TestAssetRoots(t *testing.T) {
	nativeOnly(t)
	var first []byte
	for i := 0; i < 2; i++ {
		dir := t.TempDir()
		write(t, dir, ModFile, "module example.org/assets\n")
		write(t, dir, "data", "\x00\xff")
		write(t, dir, "main.vare", "package main\n//vare:embed data\nvar text string\nfunc main(){println(text)}\n")
		prog, _ := cachedBuild(t, Options{Dir: dir, Backend: BackendNative})
		if i != 0 && !bytes.Equal(first, prog) {
			t.Fatal("different binaries from identical roots")
		}
		first = prog
	}
}

// covers: VR-3538
func TestAssetCacheC(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, ModFile, "module example.org/assets\n")
	write(t, dir, "main.vare", "package main\n//vare:embed data\nvar text string\nfunc main(){println(text)}\n")
	write(t, dir, "data", "old")
	o := driveC(t, dir)
	o.Keep, o.Cache = "", t.TempDir()
	for _, tc := range []struct {
		value string
		warm  bool
	}{{"old", false}, {"old", true}, {"new", false}, {"new", true}} {
		changeAsset(t, dir, "data", tc.value)
		o.Timings = NewTimings()
		runDriver(t, o)
		runTreeProgram(t, o.Output, tc.value+"\n")
		if parsed := slices.ContainsFunc(o.Timings.stages, func(s Stage) bool { return s.Name == StageParse }); parsed == tc.warm {
			t.Fatalf("%s: parsed=%v", tc.value, parsed)
		}
	}
}
