package mod

import (
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"
)

// A program of three modules: the program needs a v1.0.0 and b v1.1.0, and a
// needs b v1.2.0, so the build has b v1.2.0.
type world struct {
	root, mods string // the module of the program, and the directory of modules
	file       *File
}

func newWorld(t *testing.T, main string) *world {
	t.Helper()
	w := &world{root: filepath.Join(t.TempDir(), "app"), mods: filepath.Join(t.TempDir(), "mod")}
	write(t, w.root, map[string]string{"vare.mod": main, "main.vare": "package main\n"})
	f, errs := ParseModFile([]byte(main))
	if len(errs) != 0 {
		t.Fatal(errs)
	}
	w.file = f
	return w
}

func (w *world) module(t *testing.T, path, version, modfile string) string {
	t.Helper()
	dir := ModuleDir(w.mods, path, version)
	write(t, dir, map[string]string{"vare.mod": modfile, "pkg.vare": "package pkg\n"})
	return dir
}

const threeModules = "module example.org/app\nrequire (\n\texample.org/a v1.0.0\n\texample.org/b v1.1.0\n)\n"

func threeWorld(t *testing.T) *world {
	w := newWorld(t, threeModules)
	w.module(t, "example.org/a", "v1.0.0", "module example.org/a\nrequire example.org/b v1.2.0\n")
	w.module(t, "example.org/b", "v1.1.0", "module example.org/b\n")
	w.module(t, "example.org/b", "v1.2.0", "module example.org/b\n")
	return w
}

func TestResolve(t *testing.T) {
	w := threeWorld(t)
	list, err := Resolve(w.root, w.file, w.mods)
	if err != nil {
		t.Fatal(err)
	}
	want := []Module{
		{Path: "example.org/app", Dir: w.root},
		{Path: "example.org/a", Version: "v1.0.0", Dir: ModuleDir(w.mods, "example.org/a", "v1.0.0")},
		{Path: "example.org/b", Version: "v1.2.0", Dir: ModuleDir(w.mods, "example.org/b", "v1.2.0")},
	}
	if !reflect.DeepEqual(list, want) {
		t.Errorf("modules:\n%+v\nwant\n%+v", list, want)
	}
}

// What is not on the machine is no error: it is Missing, and needs nothing here.
func TestResolveMissing(t *testing.T) {
	w := threeWorld(t)
	if err := os.RemoveAll(ModuleDir(w.mods, "example.org/b", "v1.2.0")); err != nil {
		t.Fatal(err)
	}
	list, err := Resolve(w.root, w.file, w.mods)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 3 || !list[2].Missing || list[2].Dir != ModuleDir(w.mods, "example.org/b", "v1.2.0") || list[2].Version != "v1.2.0" || list[1].Missing {
		t.Errorf("modules: %+v", list)
	}
	// a is missing too: what it asks for is not known, so b stays at v1.1.0.
	if err := os.RemoveAll(ModuleDir(w.mods, "example.org/a", "v1.0.0")); err != nil {
		t.Fatal(err)
	}
	list, err = Resolve(w.root, w.file, w.mods)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 3 || !list[1].Missing || list[2].Version != "v1.1.0" || list[2].Missing {
		t.Errorf("modules: %+v", list)
	}
}

// A replace, and a vendor directory, give the directory that is read.
func TestResolveReplaceAndVendor(t *testing.T) {
	w := newWorld(t, "module example.org/app\nrequire (\n\texample.org/a v1.0.0\n\texample.org/b v1.1.0\n\texample.org/c v1.0.0\n)\nreplace example.org/a => ../elsewhere/a\nreplace example.org/c => "+filepath.ToSlash(filepath.Join(t.TempDir(), "c"))+"\n")
	elsewhere := filepath.Join(filepath.Dir(w.root), "elsewhere", "a")
	write(t, elsewhere, map[string]string{"vare.mod": "module example.org/a\nrequire example.org/b v1.3.0\n"})
	write(t, filepath.Join(w.root, VendorDir, "example.org", "b"), map[string]string{"vare.mod": "module example.org/b\n"})
	list, err := Resolve(w.root, w.file, w.mods)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 4 {
		t.Fatalf("modules: %+v", list)
	}
	a, b, c := list[1], list[2], list[3]
	if !a.Replaced || a.Dir != filepath.Join(w.root, "..", "elsewhere", "a") && a.Dir != elsewhere || a.Missing {
		t.Errorf("a: %+v", a)
	}
	// The replaced module asks for b v1.3.0, which is the version that the build has.
	if b.Version != "v1.3.0" || !b.Vendored || b.Dir != filepath.Join(w.root, VendorDir, "example.org", "b") || b.Missing {
		t.Errorf("b: %+v", b)
	}
	// c is replaced by a directory that is not there.
	if !c.Replaced || !c.Missing || c.Dir == "" {
		t.Errorf("c: %+v", c)
	}
}

func TestResolveErrors(t *testing.T) {
	for _, tt := range []struct {
		name  string
		files map[string]string // for example.org/a v1.0.0
		tag   string
		route string
		msg   string
	}{
		{"no vare.mod", map[string]string{"x.vare": "package x\n"}, TagModuleFileMissing, "Resolve->BuildList->diskReqs.Required.ModuleFileMissing", "the module example.org/a@v1.0.0 has no vare.mod"},
		{"bad vare.mod", map[string]string{"vare.mod": "module example.org/a\nfrob\n"}, TagBadModFile, "Resolve->BuildList->diskReqs.Required.BadModFile", "vare.mod:2: unknown directive frob"},
		{"other path", map[string]string{"vare.mod": "module example.org/other\n"}, TagModulePathMismatch, "Resolve->BuildList->diskReqs.Required.ModulePathMismatch", "its vare.mod says example.org/other"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			w := newWorld(t, "module example.org/app\nrequire example.org/a v1.0.0\n")
			write(t, ModuleDir(w.mods, "example.org/a", "v1.0.0"), tt.files)
			_, err := Resolve(w.root, w.file, w.mods)
			appErr, ok := errors.FromError(err)
			if !ok || appErr.Tag != tt.tag || !appErr.HasRoute(tt.route) || !strings.Contains(appErr.Message, tt.msg) {
				t.Errorf("error %v; route %s", err, routeOf(err))
			}
			if ok && (appErr.Metadata["module"] != "example.org/a" || appErr.Metadata["version"] != "v1.0.0") {
				t.Errorf("metadata %v", appErr.Metadata)
			}
		})
	}
	// A vare.mod that cannot be read.
	if os.Getuid() != 0 {
		w := newWorld(t, "module example.org/app\nrequire example.org/a v1.0.0\n")
		dir := w.module(t, "example.org/a", "v1.0.0", "module example.org/a\n")
		_ = os.Chmod(filepath.Join(dir, "vare.mod"), 0)
		_, err := Resolve(w.root, w.file, w.mods)
		if appErr, ok := errors.FromError(err); !ok || appErr.Tag != TagBadModFile || !appErr.HasRoute("diskReqs.Required.BadModFile") {
			t.Errorf("a vare.mod that cannot be read: %v", err)
		}
	}
}

// Check is what a build asks of a module before it reads its files.
func TestCheck(t *testing.T) {
	w := threeWorld(t)
	list, err := Resolve(w.root, w.file, w.mods)
	if err != nil {
		t.Fatal(err)
	}
	a := list[1]
	hash, err := HashDir(a.Dir)
	if err != nil {
		t.Fatal(err)
	}
	sum := NewSum()
	sum.Add(a.Path, a.Version, hash)

	got, err := Check(a, sum)
	if err != nil || got != hash {
		t.Errorf("Check = %q, %v", got, err)
	}
	check := func(name string, m Module, s *Sum, tag, msg string) {
		t.Helper()
		_, err := Check(m, s)
		appErr, ok := errors.FromError(err)
		if !ok || appErr.Tag != tag || !appErr.HasRoute("Check."+tag) || !strings.Contains(appErr.Message, msg) {
			t.Errorf("%s: %v (%s)", name, err, routeOf(err))
		}
	}
	// A module that has no line.
	check("not in sum", list[2], sum, TagModuleNotInSum, "module example.org/b v1.2.0 is not in vare.sum: run varemara mod tidy")
	check("empty sum", a, NewSum(), TagModuleNotInSum, "run varemara mod tidy")
	// A module that is not there.
	gone := list[2]
	gone.Missing = true
	check("missing", gone, sum, TagModuleNotOnMachine, "module example.org/b v1.2.0 is not on this machine: run varemara mod download")
	// A file that changed: both hashes are in the message and the metadata.
	write(t, a.Dir, map[string]string{"pkg.vare": "package pkg // changed\n"})
	_, err = Check(a, sum)
	changed, _ := HashDir(a.Dir)
	appErr, _ := errors.FromError(err)
	if appErr == nil || appErr.Tag != TagHashMismatch || !strings.Contains(appErr.Message, changed) || !strings.Contains(appErr.Message, hash) ||
		appErr.Metadata["got"] != changed || appErr.Metadata["want"] != hash {
		t.Errorf("a changed file: %v", err)
	}
	// A replaced module has no hash and no line; its directory must be there.
	rep := Module{Path: "example.org/r", Version: "v1.0.0", Dir: w.root, Replaced: true}
	if h, err := Check(rep, NewSum()); err != nil || h != "" {
		t.Errorf("a replaced module: %q, %v", h, err)
	}
	rep.Dir, rep.Missing = filepath.Join(w.root, "nowhere"), true
	check("replace missing", rep, NewSum(), TagReplaceDirMissing, "that replaces the module example.org/r is not there")
	// A directory that cannot be hashed passes its error on.
	if err := os.Symlink("pkg.vare", filepath.Join(a.Dir, "link")); err == nil {
		_, err := Check(a, sum)
		if appErr, ok := errors.FromError(err); !ok || appErr.Tag != TagBadModuleFile {
			t.Errorf("a link: %v", err)
		}
	}
}

func TestOwner(t *testing.T) {
	list := []Module{
		{Path: "example.org/app"},
		{Path: "example.org/a", Version: "v1.0.0"},
		{Path: "example.org/a/sub", Version: "v1.0.0"},
		{Path: "example.org/ab", Version: "v1.0.0"},
		{Path: "other.org/x/v2", Version: "v2.0.0"},
	}
	for _, tt := range []struct {
		path, owner, rest string
		ok                bool
	}{
		{"example.org/a", "example.org/a", "", true},
		{"example.org/a/pkg", "example.org/a", "pkg", true},
		{"example.org/a/sub/pkg/deep", "example.org/a/sub", "pkg/deep", true},
		{"example.org/ab/x", "example.org/ab", "x", true},
		{"example.org/abc", "", "", false},
		{"example.org/app/x", "", "", false}, // the program's own module is not asked
		{"other.org/x/v2/p", "other.org/x/v2", "p", true},
		{"other.org/x", "", "", false},
		{"strings", "", "", false},
	} {
		m, rest, ok := Owner(list, tt.path)
		if ok != tt.ok || m.Path != tt.owner || rest != tt.rest {
			t.Errorf("Owner(%q) = %q, %q, %v; want %q, %q, %v", tt.path, m.Path, rest, ok, tt.owner, tt.rest, tt.ok)
		}
	}
}

// TestResolveNotes: the files that the choice of the versions depends on, each
// with its content, and without one for a module that is not on the machine.
func TestResolveNotes(t *testing.T) {
	root, mods := t.TempDir(), t.TempDir()
	write := func(dir, text string) {
		t.Helper()
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, FileName), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	a, b := filepath.Join(root, "local"), ModuleDir(mods, "m/b", "v1.0.0")
	write(a, "module m/a\nrequire m/b v1.0.0\n")
	write(b, "module m/b\nrequire m/c v1.0.0\n")
	file, errs := ParseModFile([]byte("module m\nrequire m/a v0.0.0\nreplace m/a => ./local\n"))
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	got := map[string]string{}
	if _, err := Resolve(root, file, mods, func(name string, content []byte) {
		got[name] = string(content)
		if content == nil {
			got[name] = "missing"
		}
	}); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		filepath.Join(a, FileName):                                "module m/a\nrequire m/b v1.0.0\n",
		filepath.Join(b, FileName):                                "module m/b\nrequire m/c v1.0.0\n",
		filepath.Join(ModuleDir(mods, "m/c", "v1.0.0"), FileName): "missing",
	}
	if !maps.Equal(got, want) {
		t.Errorf("the files are %v, want %v", got, want)
	}
}
