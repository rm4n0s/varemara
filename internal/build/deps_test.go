package build

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	modpkg "github.com/rm4n0s/varemara/internal/mod"
	"github.com/rm4n0s/varemara/internal/source"
)

// The modules of a program (SPEC §25.7, step 44.1): the program example.org/app
// imports example.org/a, which imports example.org/b; they are in a directory of
// modules that the test makes, with the hash of each in vare.sum.

// A depsWorld is a program and its directory of modules.
type depsWorld struct {
	app, mods string
}

// put writes the files of a tree below dir.
func put(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		write(t, filepath.Dir(path), filepath.Base(path), content)
	}
}

// newDepsWorld makes the three modules, and the vare.sum of the program with the
// hash of the two that it needs. b v1.1.0 is there too: the program asks for it,
// and a asks for b v1.2.0.
func newDepsWorld(t *testing.T) *depsWorld {
	t.Helper()
	w := &depsWorld{app: filepath.Join(t.TempDir(), "app"), mods: filepath.Join(t.TempDir(), "mod")}
	put(t, w.app, map[string]string{
		"vare.mod":  "module example.org/app\n\nrequire (\n\texample.org/a v1.0.0\n\texample.org/b v1.1.0\n)\n",
		"main.vare": "package main\n\nimport \"example.org/a/pkg\"\n\nfunc main() {\n\tprintln(pkg.Name())\n}\n",
	})
	put(t, modpkg.ModuleDir(w.mods, "example.org/a", "v1.0.0"), map[string]string{
		"vare.mod":   "module example.org/a\nrequire example.org/b v1.2.0\n",
		"pkg/a.vare": "package pkg\n\nimport \"example.org/b/lower\"\n\nfunc Name() string { return lower.Name() }\n",
	})
	for _, v := range []string{"v1.1.0", "v1.2.0"} {
		put(t, modpkg.ModuleDir(w.mods, "example.org/b", v), map[string]string{
			"vare.mod":     "module example.org/b\n",
			"lower/b.vare": "package lower\n\nfunc Name() string { return \"b " + v + "\" }\n",
		})
	}
	w.writeSum(t, "example.org/a@v1.0.0", "example.org/b@v1.2.0")
	return w
}

// writeSum writes the vare.sum of the program with a line for each "path@version"
// of the modules, with the hash that the files have on the disk now.
func (w *depsWorld) writeSum(t *testing.T, modules ...string) {
	t.Helper()
	sum := modpkg.NewSum()
	for _, m := range modules {
		path, version, _ := strings.Cut(m, "@")
		hash, err := modpkg.HashDir(modpkg.ModuleDir(w.mods, path, version))
		if err != nil {
			t.Fatal(err)
		}
		sum.Add(path, version, hash)
	}
	write(t, w.app, modpkg.SumFileName, string(sum.Format()))
}

// load loads the program with the directory of modules of the world.
func (w *depsWorld) load(t *testing.T) ([]*Package, string, error) {
	t.Helper()
	set := source.NewSet()
	var diags source.Diagnostics
	pkgs, err := (&Config{ModDir: w.mods}).Load(w.app, set, &diags)
	return pkgs, diagnostics(t, set, &diags), err
}

// The program loads: the packages of the modules are read from the directory of
// modules at the versions that the build has, with the import path as their name for the program and the path of the module as their module.
// covers: VR-2427
func TestDepsLoad(t *testing.T) {
	w := newDepsWorld(t)
	pkgs, diags, err := w.load(t)
	if err != nil || diags != "" {
		t.Fatalf("%v\n%s", err, diags)
	}
	got := map[string]*Package{}
	for _, p := range pkgs {
		got[p.Path] = p
	}
	a, b := got["example.org/a/pkg"], got["example.org/b/lower"]
	if a == nil || b == nil {
		t.Fatalf("packages %v", len(pkgs))
	}
	if a.Module != "example.org/a" || b.Module != "example.org/b" || a.Source != "example.org/a/pkg" || b.Std {
		t.Errorf("a: %+v, b: %+v", a.Module, b.Module)
	}
	// b v1.2.0, the highest that anybody asks for, not v1.1.0 of the program.
	if want := modpkg.ModuleDir(w.mods, "example.org/b", "v1.2.0"); b.Dir != filepath.Join(want, "lower") {
		t.Errorf("b is read from %s, want %s", b.Dir, want)
	}
	if want := modpkg.ModuleDir(w.mods, "example.org/a", "v1.0.0"); a.Dir != filepath.Join(want, "pkg") {
		t.Errorf("a is read from %s, want %s", a.Dir, want)
	}
}

func (w *depsWorld) wantFailure(t *testing.T, tag, route, msg string) map[string]any {
	t.Helper()
	_, _, err := w.load(t)
	appErr, ok := errors.FromError(err)
	if !ok || appErr.Tag != tag {
		t.Fatalf("error %v, want the tag %s", err, tag)
	}
	if !appErr.HasRoute(route) || !strings.Contains(appErr.Message, msg) {
		t.Errorf("message %q, route %s; want %q at %s", appErr.Message, appErr.Route(), msg, route)
	}
	return appErr.Metadata
}

// One file that changed: the error has both hashes.
// covers: VR-2423
func TestDepsHashMismatch(t *testing.T) {
	w := newDepsWorld(t)
	dir := modpkg.ModuleDir(w.mods, "example.org/b", "v1.2.0")
	want, _ := modpkg.HashDir(dir)
	put(t, dir, map[string]string{"lower/b.vare": "package lower\n\nfunc Name() string { return \"changed\" }\n"})
	got, _ := modpkg.HashDir(dir)
	meta := w.wantFailure(t, modpkg.TagHashMismatch, "loader.load->deps.owner->Check.HashMismatch", "module example.org/b v1.2.0")
	if meta["got"] != got || meta["want"] != want {
		t.Errorf("hashes %v", meta)
	}
}

// One directory that is not there: the error names the command.
func TestDepsMissing(t *testing.T) {
	w := newDepsWorld(t)
	if err := os.RemoveAll(modpkg.ModuleDir(w.mods, "example.org/b", "v1.2.0")); err != nil {
		t.Fatal(err)
	}
	w.wantFailure(t, modpkg.TagModuleNotOnMachine, "loader.load->deps.owner->Check.ModuleNotOnMachine", "module example.org/b v1.2.0 is not on this machine: run varemara mod download")
}

// A module with no line in vare.sum.
func TestDepsNotInSum(t *testing.T) {
	w := newDepsWorld(t)
	w.writeSum(t, "example.org/a@v1.0.0")
	w.wantFailure(t, modpkg.TagModuleNotInSum, "loader.load->deps.owner->Check.ModuleNotInSum", "module example.org/b v1.2.0 is not in vare.sum: run varemara mod tidy")
	// No vare.sum at all.
	if err := os.Remove(filepath.Join(w.app, modpkg.SumFileName)); err != nil {
		t.Fatal(err)
	}
	w.wantFailure(t, modpkg.TagModuleNotInSum, "Check.ModuleNotInSum", "module example.org/a v1.0.0 is not in vare.sum")
}

// A line of vare.sum that is wrong is a diagnostic with its line.
func TestDepsBadSum(t *testing.T) {
	w := newDepsWorld(t)
	put(t, w.app, map[string]string{modpkg.SumFileName: "example.org/a v1.0.0 abc\n"})
	set := source.NewSet()
	var diags source.Diagnostics
	_, err := (&Config{ModDir: w.mods}).Load(w.app, set, &diags)
	if got := strings.ReplaceAll(diagnostics(t, set, &diags), w.app, "APP"); !strings.HasPrefix(got, "APP/vare.sum:1:1: invalid hash abc") {
		t.Errorf("diagnostics %q (%v)", got, err)
	}
}

// A line replace takes the module from a directory; it has no hash, so no line in vare.sum, and a change of its files is no mismatch.
// covers: VR-0010 VR-2434 VR-2436 VR-2447
func TestDepsReplace(t *testing.T) {
	w := newDepsWorld(t)
	local := filepath.Join(filepath.Dir(w.app), "b-local")
	put(t, local, map[string]string{"vare.mod": "module example.org/b\n", "lower/b.vare": "package lower\n\nfunc Name() string { return \"local\" }\n"})
	put(t, w.app, map[string]string{"vare.mod": "module example.org/app\nrequire (\n\texample.org/a v1.0.0\n\texample.org/b v1.1.0\n)\nreplace example.org/b => ../b-local\n"})
	w.writeSum(t, "example.org/a@v1.0.0") // no line for b
	pkgs, diags, err := w.load(t)
	if err != nil || diags != "" {
		t.Fatalf("%v\n%s", err, diags)
	}
	for _, p := range pkgs {
		if p.Path == "example.org/b/lower" && p.Dir != filepath.Join(local, "lower") {
			t.Errorf("b is read from %s", p.Dir)
		}
	}
	// A directory that is not there.
	if err := os.RemoveAll(local); err != nil {
		t.Fatal(err)
	}
	w.wantFailure(t, modpkg.TagReplaceDirMissing, "Check.ReplaceDirMissing", "that replaces the module example.org/b is not there")
}

// A directory vendor of the program has the modules; they are checked as the others are.
// covers: VR-2458 VR-2459
func TestDepsVendor(t *testing.T) {
	w := newDepsWorld(t)
	for _, m := range []string{"example.org/a@v1.0.0", "example.org/b@v1.2.0"} {
		path, version, _ := strings.Cut(m, "@")
		src := modpkg.ModuleDir(w.mods, path, version)
		dst := filepath.Join(w.app, modpkg.VendorDir, filepath.FromSlash(path))
		if err := os.CopyFS(dst, os.DirFS(src)); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.RemoveAll(w.mods); err != nil {
		t.Fatal(err)
	}
	pkgs, diags, err := w.load(t)
	if err != nil || diags != "" {
		t.Fatalf("%v\n%s", err, diags)
	}
	for _, p := range pkgs {
		if p.Path == "example.org/b/lower" && p.Dir != filepath.Join(w.app, modpkg.VendorDir, "example.org", "b", "lower") {
			t.Errorf("b is read from %s", p.Dir)
		}
	}
	// A vendored file that changed is a mismatch too.
	put(t, w.app, map[string]string{"vendor/example.org/b/lower/b.vare": "package lower\n\nfunc Name() string { return \"x\" }\n"})
	w.wantFailure(t, modpkg.TagHashMismatch, "Check.HashMismatch", "module example.org/b v1.2.0")
}

// TestCacheModules: the directory vendor that a build looked for and did not
// find is a part of what it looked at. The cache served the program of an
// earlier build also when the program had got that directory since: what lies
// there was never read, nor checked against vare.sum, and a build that fails
// without the cache gave a program with it.
// covers: VR-1465
func TestCacheModules(t *testing.T) {
	nativeOnly(t)
	for _, tt := range []struct {
		name   string
		change func(t *testing.T, w *depsWorld)
		want   string // the tag of the failure of the second build; none: the cache serves it
	}{
		{"nothing", func(*testing.T, *depsWorld) {}, ""},
		{"a directory vendor with other files of a module", func(t *testing.T, w *depsWorld) {
			put(t, filepath.Join(w.app, modpkg.VendorDir, "example.org", "b"), map[string]string{
				"vare.mod":     "module example.org/b\n",
				"lower/b.vare": "package lower\n\nfunc Name() string { return \"b of vendor\" }\n",
			})
		}, modpkg.TagHashMismatch},
	} {
		t.Run(tt.name, func(t *testing.T) {
			w := newDepsWorld(t)
			opts := Options{Dir: w.app, Backend: BackendNative, Cache: t.TempDir(), Loader: Config{ModDir: w.mods}}
			first, cached := cachedBuild(t, opts)
			if cached {
				t.Fatal("the first build came from the cache")
			}
			tt.change(t, w)
			if tt.want == "" {
				second, cached := cachedBuild(t, opts)
				if !cached {
					t.Errorf("the second build did not come from the cache")
				}
				if !bytes.Equal(first, second) {
					t.Errorf("the cache gave another program")
				}
				return
			}
			opts.Output = filepath.Join(t.TempDir(), "program")
			res, err := Build(opts)
			appErr, ok := errors.FromError(err)
			if !ok || appErr.Tag != tt.want {
				t.Fatalf("error %v, want the tag %s (from the cache: %t)", err, tt.want, res != nil && res.Cached)
			}
		})
	}
}

// A package that no module owns is not found, as before.
func TestDepsNotFound(t *testing.T) {
	w := newDepsWorld(t)
	put(t, w.app, map[string]string{"main.vare": "package main\n\nimport \"example.org/c/pkg\"\n\nfunc main() { pkg.F() }\n"})
	_, diags, err := w.load(t)
	if err != nil || !strings.Contains(diags, "package example.org/c/pkg not found: it is not in the module example.org/app and not in the standard library") {
		t.Errorf("%v\n%s", err, diags)
	}
	// A directory that the module does not have.
	put(t, w.app, map[string]string{"main.vare": "package main\n\nimport \"example.org/a/nope\"\n\nfunc main() { nope.F() }\n"})
	_, diags, err = w.load(t)
	if err != nil || !strings.Contains(diags, "package example.org/a/nope not found: the module example.org/a has no directory ") {
		t.Errorf("%v\n%s", err, diags)
	}
}

// A dependency whose own vare.mod is wrong.
func TestDepsBadModule(t *testing.T) {
	w := newDepsWorld(t)
	put(t, modpkg.ModuleDir(w.mods, "example.org/a", "v1.0.0"), map[string]string{"vare.mod": "module example.org/a\nfrob\n"})
	w.wantFailure(t, modpkg.TagBadModFile, "Resolve->BuildList->diskReqs.Required.BadModFile", "vare.mod:2: unknown directive frob")
}

// A program with no requirement does not read the directory of modules, or have one: the cache directory of the user may not exist.
// covers: VR-2430
func TestDepsNone(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, map[string]string{"vare.mod": "module example.org/plain\n", "main.vare": "package main\n\nfunc main() { println(1) }\n"})
	t.Setenv("HOME", "")
	t.Setenv("XDG_CACHE_HOME", "")
	set := source.NewSet()
	var diags source.Diagnostics
	if _, err := (&Config{}).Load(dir, set, &diags); err != nil || diags.Len() != 0 {
		t.Errorf("%v %d", err, diags.Len())
	}
	// A program that needs one without a directory of modules has the error.
	put(t, dir, map[string]string{"vare.mod": "module example.org/plain\nrequire example.org/a v1.0.0\n"})
	_, err := (&Config{}).Load(dir, set, &diags)
	wantError(t, err, modpkg.TagNoModuleDir, "loadDeps->CacheDir.NoModuleDir")
}

// The tests of a package of a program that needs modules read them too.
func TestDepsLoadTest(t *testing.T) {
	w := newDepsWorld(t)
	put(t, w.app, map[string]string{"main_test.vare": "package main\n\nimport \"testing\"\n\nfunc TestName(t *testing.T) {\n\tif pkg.Name() == \"\" {\n\t\tt.Error(\"no name\")\n\t}\n}\n"})
	set := source.NewSet()
	var diags source.Diagnostics
	_, err := (&Config{ModDir: w.mods}).LoadTest(w.app, set, &diags)
	if err != nil {
		t.Fatal(err)
	}
	// The test file does not import the package: a diagnostic, not a failure of the modules.
	if !strings.Contains(diagnostics(t, set, &diags), "pkg") {
		t.Errorf("no diagnostic about pkg")
	}
	// A module that changed fails the test program's load as it fails a build.
	dir := modpkg.ModuleDir(w.mods, "example.org/b", "v1.2.0")
	put(t, dir, map[string]string{"lower/b.vare": "package lower\n"})
	put(t, w.app, map[string]string{"main_test.vare": "package main\n\nimport (\n\t\"testing\"\n\t\"example.org/a/pkg\"\n)\n\nfunc TestName(t *testing.T) { _ = pkg.Name() }\n"})
	_, err = (&Config{ModDir: w.mods}).LoadTest(w.app, source.NewSet(), &source.Diagnostics{})
	wantError(t, err, modpkg.TagHashMismatch, "Check.HashMismatch")
}

// ModuleList is what "varemara dev modgraph" prints: the program first, the others
// by path with the directory that is read and the hash of the files; a module that is not there is missing and has no hash.
// covers: VR-2438
func TestModuleList(t *testing.T) {
	w := newDepsWorld(t)
	list, err := (&Config{ModDir: w.mods}).ModuleList(w.app, source.NewSet(), &source.Diagnostics{})
	if err != nil {
		t.Fatal(err)
	}
	hashA, _ := modpkg.HashDir(modpkg.ModuleDir(w.mods, "example.org/a", "v1.0.0"))
	hashB, _ := modpkg.HashDir(modpkg.ModuleDir(w.mods, "example.org/b", "v1.2.0"))
	want := []ModuleInfo{
		{Path: "example.org/app", Dir: w.app},
		{Path: "example.org/a", Version: "v1.0.0", Dir: modpkg.ModuleDir(w.mods, "example.org/a", "v1.0.0"), Hash: hashA},
		{Path: "example.org/b", Version: "v1.2.0", Dir: modpkg.ModuleDir(w.mods, "example.org/b", "v1.2.0"), Hash: hashB},
	}
	if len(list) != 3 || list[0] != want[0] || list[1] != want[1] || list[2] != want[2] {
		t.Errorf("modules:\n%+v\nwant\n%+v", list, want)
	}
	// A module that is gone is missing, with no hash and no error.
	if err := os.RemoveAll(modpkg.ModuleDir(w.mods, "example.org/b", "v1.2.0")); err != nil {
		t.Fatal(err)
	}
	list, err = (&Config{ModDir: w.mods}).ModuleList(w.app, source.NewSet(), &source.Diagnostics{})
	if err != nil || len(list) != 3 || !list[2].Missing || list[2].Hash != "" || list[2].Dir != want[2].Dir {
		t.Errorf("missing: %+v, %v", list, err)
	}
	// A program of no module has the list of itself.
	plain := t.TempDir()
	put(t, plain, map[string]string{"vare.mod": "module example.org/plain\n"})
	list, err = (&Config{ModDir: w.mods}).ModuleList(plain, source.NewSet(), &source.Diagnostics{})
	if err != nil || len(list) != 1 || list[0].Path != "example.org/plain" || list[0].Version != "" {
		t.Errorf("plain: %+v, %v", list, err)
	}
	// A vare.mod that is wrong is diagnostics, and no list.
	put(t, plain, map[string]string{"vare.mod": "frob\n"})
	var diags source.Diagnostics
	list, err = (&Config{}).ModuleList(plain, source.NewSet(), &diags)
	if err != nil || list != nil || diags.Len() == 0 {
		t.Errorf("wrong: %+v, %v, %d", list, err, diags.Len())
	}
}

// A module is checked once, when the first package of it is wanted: what happens to
// its files after that is not looked at again in the same build, and the error of
// a module that failed is the answer to every later import of it.
func TestDepsOwnerChecksOnce(t *testing.T) {
	w := newDepsWorld(t)
	d, err := (&Config{ModDir: w.mods}).loadDeps(&Module{Path: "example.org/app", Dir: w.app, File: mustModFile(t, w.app)}, source.NewSet(), &source.Diagnostics{})
	if err != nil {
		t.Fatal(err)
	}
	dirB := modpkg.ModuleDir(w.mods, "example.org/b", "v1.2.0")
	dir, module, ok, err := d.owner("example.org/b/lower")
	if err != nil || !ok || module != "example.org/b" || dir != filepath.Join(dirB, "lower") {
		t.Fatalf("owner = %q, %q, %v, %v", dir, module, ok, err)
	}
	put(t, dirB, map[string]string{"lower/b.vare": "package lower\n"})
	if _, _, _, err := d.owner("example.org/b/lower"); err != nil {
		t.Errorf("the second import of a module that passed is checked again: %v", err)
	}
	// A module that failed fails every time.
	dirA := modpkg.ModuleDir(w.mods, "example.org/a", "v1.0.0")
	put(t, dirA, map[string]string{"pkg/a.vare": "package pkg\n"})
	for i := 0; i < 2; i++ {
		if _, _, ok, err := d.owner("example.org/a/pkg"); !ok || err == nil {
			t.Errorf("import %d of a module that changed: ok %v, %v", i+1, ok, err)
		}
	}
	// What no module owns, and a build with no module.
	if _, _, ok, err := d.owner("strings"); ok || err != nil {
		t.Errorf("strings: %v, %v", ok, err)
	}
	var none *deps
	if _, _, ok, err := none.owner("example.org/a/pkg"); ok || err != nil {
		t.Errorf("no modules: %v, %v", ok, err)
	}
}

// mustModFile reads the vare.mod of the module in dir.
func mustModFile(t *testing.T, dir string) *modpkg.File {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(dir, ModFile))
	if err != nil {
		t.Fatal(err)
	}
	f, errs := modpkg.ParseModFile(content)
	if len(errs) != 0 {
		t.Fatal(errs)
	}
	return f
}
