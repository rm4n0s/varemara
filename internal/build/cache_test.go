package build

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/cpu"
	"github.com/rm4n0s/varemara/internal/hosttest"
	"github.com/rm4n0s/varemara/internal/source"
)

// cacheProgram writes a module with two packages and returns the directory
// of its program.
func cacheProgram(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	app := filepath.Join(root, "app")
	for _, dir := range []string{app, filepath.Join(root, "text")} {
		if err := os.Mkdir(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	write(t, root, ModFile, "module mod\n")
	write(t, app, "main.vare", "package main\n\nimport \"mod/text\"\n\nfunc main() { println(text.Width) }\n")
	write(t, filepath.Join(root, "text"), "text.vare", "package text\n\nconst Width = 80\n")
	return app
}

// hostBackends returns the backends that write programs for this machine, with a
// note in the log of the test when the native one does not.
func hostBackends(t *testing.T) []string {
	t.Helper()
	if runtime.GOOS+"/"+runtime.GOARCH != nativeTarget {
		t.Log("the native backend writes programs for " + nativeTarget + ": TestToldLinux runs the test for it, and here it is for the C backend alone")
		return []string{BackendC}
	}
	return []string{BackendNative, BackendC}
}

// needRun skips what runs a program of the backend on a machine that cannot.
func needRun(t *testing.T, backend string) {
	t.Helper()
	if backend == BackendNative {
		hosttest.LinuxAMD64(t, "the program, which was built and not run,")
	}
	hosttest.NeedRuntime(t)
}

// nativeOnly skips a test on a machine that the native backend does not
// write programs for. There TestToldLinux runs the test: what follows this call
// may build natively, and must not run a program without hosttest.LinuxAMD64.
func nativeOnly(t *testing.T) {
	t.Helper()
	if runtime.GOOS+"/"+runtime.GOARCH != nativeTarget {
		t.Skip("the native backend writes programs for " + nativeTarget + ": TestToldLinux runs this part of the test")
	}
}

// cachedBuild builds and returns the bytes of the program, and whether it
// came from the cache.
func cachedBuild(t *testing.T, opts Options) ([]byte, bool) {
	t.Helper()
	opts.Output = filepath.Join(t.TempDir(), "program")
	res, err := Build(opts)
	if err != nil {
		t.Fatal(err)
	}
	if res.Diags.Len() > 0 {
		t.Fatalf("diagnostics:\n%s", diagnostics(t, res.Set, res.Diags))
	}
	info, err := os.Stat(opts.Output)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm()&0o100 == 0 {
		t.Errorf("the program cannot be run: its mode is %v", info.Mode())
	}
	program, err := os.ReadFile(opts.Output)
	if err != nil {
		t.Fatal(err)
	}
	return program, res.Cached
}

// TestCache builds a program, changes something, and builds it again: the
// cache serves the second build only when nothing that the first one looked at has changed, and what it serves is what the build would give.
// covers: VR-1465
func TestCache(t *testing.T) {
	nativeOnly(t)
	edit := func(name, content string) func(t *testing.T, app string, opts *Options) {
		return func(t *testing.T, app string, _ *Options) {
			write(t, filepath.Dir(filepath.Join(app, name)), filepath.Base(name), content)
		}
	}
	tests := []struct {
		name   string
		change func(t *testing.T, app string, opts *Options)
		want   bool // the cache serves the second build
	}{
		{"nothing", func(*testing.T, string, *Options) {}, true},
		{"the program itself", edit("main.vare", "package main\n\nfunc main() { println(1) }\n"), false},
		{"a package that it imports", edit("../text/text.vare", "package text\n\nconst Width = 81\n"), false},
		{"a file more in the program", edit("more.vare", "package main\n\nvar more int\n"), false},
		{"a file more in a package that it imports", edit("../text/more.vare", "package text\n\nvar more int\n"), false},
		{"the module", edit("../vare.mod", "module mod // the same\n"), false},
		{"a vare.mod that is nearer", func(t *testing.T, app string, _ *Options) {
			write(t, app, ModFile, "module mod/app\n")
			write(t, app, "main.vare", "package main\n\nfunc main() {}\n")
		}, false},
		{"a file that is no source", edit("notes.txt", "text\n"), true},
		{"a test file of a package that it imports", edit("../text/text_test.vare", "package text\n"), false},
		{"the times of the files", func(t *testing.T, app string, _ *Options) {
			old := time.Now().Add(-time.Hour)
			if err := os.Chtimes(filepath.Join(app, "main.vare"), old, old); err != nil {
				t.Fatal(err)
			}
		}, true},
		{"the same bytes written again", edit("../text/text.vare", "package text\n\nconst Width = 80\n"), true},
		{"a flag that changes the code", func(_ *testing.T, _ string, opts *Options) { opts.NoBoundsCheck = true }, false},
		{"the flag for the vectors", func(_ *testing.T, _ string, opts *Options) { opts.NoSIMD = true }, false},
		{"the flag for the outcomes", func(_ *testing.T, _ string, opts *Options) { opts.NoFate = true }, false},
		{"the flag of strict C", func(_ *testing.T, _ string, opts *Options) { opts.StrictC = true }, false},
		{"a build without a cache", func(_ *testing.T, _ string, opts *Options) { opts.Cache = "" }, false},
		{"a build that keeps what it made", func(t *testing.T, _ string, opts *Options) { opts.Keep = t.TempDir() }, false},
		{"the list of the entry is not one", func(t *testing.T, _ string, opts *Options) {
			spoil(t, opts.Cache, manifestExt, func([]byte) []byte { return []byte("{") })
		}, false},
		{"the list of the entry is empty", func(t *testing.T, _ string, opts *Options) {
			spoil(t, opts.Cache, manifestExt, func([]byte) []byte { return []byte("{}") })
		}, false},
		{"the program of the entry was cut off", func(t *testing.T, _ string, opts *Options) {
			spoil(t, opts.Cache, programExt, func(b []byte) []byte { return b[:len(b)/2] })
		}, false},
		{"the program of the entry is another one", func(t *testing.T, _ string, opts *Options) {
			spoil(t, opts.Cache, programExt, func(b []byte) []byte { b[len(b)/2] ^= 1; return b })
		}, false},
		{"the cache was cleaned", func(t *testing.T, _ string, opts *Options) {
			if err := CleanCache(opts.Cache); err != nil {
				t.Fatal(err)
			}
		}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			app := cacheProgram(t)
			opts := Options{Dir: app, Backend: BackendNative, Cache: filepath.Join(t.TempDir(), "cache")}
			if _, cached := cachedBuild(t, opts); cached {
				t.Fatal("the first build comes from the cache")
			}
			tt.change(t, app, &opts)
			got, cached := cachedBuild(t, opts)
			if cached != tt.want {
				t.Errorf("from the cache: %v, want %v", cached, tt.want)
			}
			opts.Cache = ""
			if want, _ := cachedBuild(t, opts); string(got) != string(want) {
				t.Error("the program is another one than that of a build without a cache")
			}
		})
	}
}

// spoil changes the one file of the cache with the ending given.
func spoil(t *testing.T, cache, ext string, change func([]byte) []byte) {
	t.Helper()
	names, err := filepath.Glob(filepath.Join(cache, programsDir, "*"+ext))
	if err != nil || len(names) != 1 {
		t.Fatalf("%d files with the ending %s (%v), want 1", len(names), ext, err)
	}
	data, err := os.ReadFile(names[0])
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(names[0], change(data), 0o600); err != nil {
		t.Fatal(err)
	}
}

// TestCacheMistakes builds a program that has a mistake, or that uses C: the
// cache keeps nothing, the mistake is reported every time, and the C compiler
// runs every time.
func TestCacheMistakes(t *testing.T) {
	nativeOnly(t)
	app := cacheProgram(t)
	opts := Options{Dir: app, Backend: BackendNative, Cache: filepath.Join(t.TempDir(), "cache"), Output: filepath.Join(t.TempDir(), "program")}
	if _, cached := cachedBuild(t, opts); cached {
		t.Fatal("the first build comes from the cache")
	}
	write(t, app, "main.vare", "package main\n\nfunc main() { none() }\n")
	for range 2 {
		res, err := Build(opts)
		if err != nil {
			t.Fatal(err)
		}
		if res.Diags.Len() != 1 || res.Cached {
			t.Errorf("%d diagnostics, from the cache: %v", res.Diags.Len(), res.Cached)
		}
	}
	write(t, app, "main.vare", "package main\n\nfunc main() {}\n")
	write(t, app, "part.c", "int part;\n")
	opts.CC = hosttest.LinkCC(t, "")
	for range 2 {
		res, err := Build(opts)
		if tagOf(err) == TagCCNotFound {
			t.Skip("no C compiler is installed")
		}
		if err != nil || res.Cached {
			t.Errorf("a program with a C file: %v, from the cache: %v", err, res.Cached)
		}
	}
}

// TestCacheUnwritable builds with a cache that cannot be written, and one whose place is a file: the program is built as without one.
// covers: VR-1414 VR-1467
func TestCacheUnwritable(t *testing.T) {
	nativeOnly(t)
	app := cacheProgram(t)
	locked := filepath.Join(t.TempDir(), "locked")
	if err := os.Mkdir(locked, 0o500); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{filepath.Join(locked, "cache"), write(t, t.TempDir(), "file", "")} {
		for range 2 {
			if _, cached := cachedBuild(t, Options{Dir: app, Backend: BackendNative, Cache: dir}); cached {
				t.Errorf("%s: from the cache", dir)
			}
		}
	}
}

// TestCacheTests builds the tests of a package: the entry is not that of the
// program, and a test file is an input of it. A package of the standard library is tested with the library of its tree, whose files are inputs.
// covers: VR-1305
func TestCacheTests(t *testing.T) {
	nativeOnly(t)
	app := cacheProgram(t)
	text := filepath.Join(filepath.Dir(app), "text")
	write(t, text, "text_test.vare", "package text\n\nimport \"testing\"\n\nfunc TestWidth(t *testing.T) {}\n")
	opts := Options{Dir: text, Test: true, Backend: BackendNative, Cache: filepath.Join(t.TempDir(), "cache")}
	for i, want := range []bool{false, true} {
		if _, cached := cachedBuild(t, opts); cached != want {
			t.Errorf("build %d from the cache: %v, want %v", i, cached, want)
		}
	}
	write(t, text, "text_test.vare", "package text\n\nimport \"testing\"\n\nfunc TestOther(t *testing.T) {}\n")
	if _, cached := cachedBuild(t, opts); cached {
		t.Error("from the cache after a change of the test file")
	}

	tree := filepath.Join(t.TempDir(), "std")
	if err := os.CopyFS(tree, os.DirFS("../../std")); err != nil {
		t.Fatal(err)
	}
	opts.Dir = filepath.Join(tree, "path")
	for i, want := range []bool{false, true} {
		if _, cached := cachedBuild(t, opts); cached != want {
			t.Errorf("std/path, build %d from the cache: %v, want %v", i, cached, want)
		}
	}
	// A package that only the runtime of the tree imports: nothing of the
	// package under test names it.
	write(t, filepath.Join(tree, "runtime"), "more.vare", "package runtime\n\nvar more int\n")
	if _, cached := cachedBuild(t, opts); cached {
		t.Error("from the cache after a file more in the runtime of the tree")
	}
}

// TestCacheTrim writes an entry beside an old one and one that is young: the
// old one is removed, once a day.
func TestCacheTrim(t *testing.T) {
	dir := t.TempDir()
	e := &entry{dir: dir}
	now := time.Now()
	file := func(name string, age time.Duration) string {
		path := write(t, dir, name, "")
		if err := os.Chtimes(path, now.Add(-age), now.Add(-age)); err != nil {
			t.Fatal(err)
		}
		return path
	}
	there := func(path string) bool {
		_, err := os.Stat(path)
		return err == nil
	}
	old, young := file("old"+programExt, cacheAge+time.Hour), file("young"+programExt, cacheAge-time.Hour)
	e.trim(now)
	if there(old) || !there(young) {
		t.Errorf("after trim: the old entry is there: %v, the young one: %v", there(old), there(young))
	}
	old = file("old"+programExt, cacheAge+time.Hour)
	e.trim(now.Add(time.Hour))
	if !there(old) {
		t.Error("trim looked at the entries again after an hour")
	}
	e.trim(now.Add(cacheTrim + time.Hour))
	if there(old) {
		t.Error("trim did not look at the entries after a day")
	}
}

// TestLocalCache finds the cache beside the vare.mod.
// covers: VR-1385
func TestLocalCache(t *testing.T) {
	app := cacheProgram(t)
	want := filepath.Join(filepath.Dir(app), LocalCacheDir)
	for _, path := range []string{app, filepath.Join(app, "main.vare")} {
		if got, err := LocalCache(path); err != nil || got != want {
			t.Errorf("LocalCache(%s) = %s, %v, want %s", path, got, err, want)
		}
	}
	_, err := LocalCache(filepath.Join(app, "none"))
	wantError(t, err, TagModuleNotFound, "LocalCache->FindModule.ModuleNotFound")
}

// TestCleanCache fails with its tag when the entries cannot be removed.
func TestCleanCache(t *testing.T) {
	dir := t.TempDir()
	programs := filepath.Join(dir, programsDir)
	if err := os.MkdirAll(programs, 0o700); err != nil {
		t.Fatal(err)
	}
	write(t, programs, "x"+programExt, "")
	if err := os.Chmod(programs, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(programs, 0o700) })
	err := CleanCache(dir)
	if err == nil {
		t.Skip("this user can remove a file without permission")
	}
	wantError(t, err, TagCacheCleanFailed, "CleanCache.CacheCleanFailed")
	if err := CleanCache(filepath.Join(dir, "none")); err != nil {
		t.Errorf("a cache that is not there: %v", err)
	}
}

// TestCompilerID is the same every time, and no path.
func TestCompilerID(t *testing.T) {
	id := compilerID()
	if len(id) != 64 || strings.Contains(id, "/") || id != compilerID() {
		t.Errorf("compilerID() = %q", id)
	}
}

// TestCacheLibraryProgram builds a program of the library inside the
// compiler: its entry has no inputs, since the compiler is all that it was made of, and another compiler has another entry.
// covers: VR-1413
func TestCacheLibraryProgram(t *testing.T) {
	nativeOnly(t)
	const path = "destiny/cmd/destiny"
	opts := Options{Dir: path, Library: true, Cache: t.TempDir()}
	// The directory of the test does not matter, nor what is in it.
	t.Chdir(t.TempDir())
	first, cached := cachedBuild(t, opts)
	if cached {
		t.Error("the first build came from an empty cache")
	}
	second, cached := cachedBuild(t, opts)
	if !cached || !bytes.Equal(first, second) {
		t.Errorf("the second build: from the cache %v, the same program %v", cached, bytes.Equal(first, second))
	}
	id := compilerID()
	name := entryName(opts, path, id)
	if name == entryName(opts, path, id+"x") {
		t.Error("another compiler would take the program of this one")
	}
	opts.Library = false
	if name == entryName(opts, path, id) {
		t.Error("a directory with the name of the program has the same entry")
	}

	opts.Dir, opts.Library = "destiny/cmd/nothing", true
	opts.Output = filepath.Join(t.TempDir(), "program")
	_, err := Build(opts)
	appErr, ok := errors.FromError(err)
	if !ok || !appErr.HasRoute("Build->loadFor->Config.LoadProgram->Config.load."+TagNoSourceFiles) {
		t.Errorf("a program that is not there: %v", err)
	}
}

// TestCacheMemSites builds the program of a test with and without the
// source positions of its memory operations (SPEC §27.2), one after the
// other and again: each is a build of its own, so that the second kind never
// finds the entry of the first, and each is served from the cache the second
// time. The key of every build that has no positions is what it was before
// them, and the option changes nothing for a build that is no test.
func TestCacheMemSites(t *testing.T) {
	nativeOnly(t)
	cache := t.TempDir()
	build := func(opts Options) (cached bool, sites int) {
		t.Helper()
		opts.Dir, opts.Test, opts.Cache = vtestdata+"8.1-pass", true, cache
		opts.Output = filepath.Join(t.TempDir(), "tests")
		res, err := Build(opts)
		if err != nil {
			t.Fatal(err)
		}
		if res.Diags.Len() > 0 {
			t.Fatalf("diagnostics:\n%s", diagnostics(t, res.Set, res.Diags))
		}
		return res.Cached, res.Sites
	}
	steps := []struct {
		name       string
		sites      bool
		wantCached bool
	}{
		{"plain, the first time", false, false},
		{"with positions, the first time: no entry of the plain one", true, false},
		{"plain again", false, true},
		{"with positions again", true, true},
		{"plain a third time", false, true},
	}
	for _, s := range steps {
		cached, sites := build(Options{MemSites: s.sites})
		if cached != s.wantCached {
			t.Errorf("%s: from the cache %v, want %v", s.name, cached, s.wantCached)
		}
		// A table is only there when the program was made, not served.
		if !cached && (sites > 0) != s.sites {
			t.Errorf("%s: the table has %d positions, with positions asked for: %v", s.name, sites, s.sites)
		}
	}

	id := "id"
	test, sites := Options{Test: true}, Options{Test: true, MemSites: true}
	if entryName(test, "app", id) == entryName(sites, "app", id) {
		t.Error("the test with positions has the entry of the test without them")
	}
	// MemSites is for the program of a test: nothing else changes with it.
	if entryName(Options{}, "app", id) != entryName(Options{MemSites: true}, "app", id) {
		t.Error("a build that is no test has another entry with MemSites")
	}
	// The key of a build without positions is the one that the compiler made
	// before there were any, so that the entries of the cache stay.
	if entryName(Options{}, "app", id) == entryName(Options{StackLimit: 5000}, "app", id) || entryName(Options{StackLimit: 6000}, "app", id) == entryName(Options{StackLimit: 5000}, "app", id) {
		t.Error("a program with -stack-limit has the entry of one with another limit, or without one")
	}
	abs, err := filepath.Abs("app")
	if err != nil {
		t.Fatal(err)
	}
	old, err := json.Marshal([]any{cacheFormat, id, abs, true, false, false, false, false, cpu.Features(0)})
	if err != nil {
		t.Fatal(err)
	}
	if got := entryName(test, "app", id); got != hashOf(old) {
		t.Errorf("the entry of a test without positions is %s, want %s", got, hashOf(old))
	}
}

// TestCacheCounters builds the program of a test with and without the counters of
// statements (SPEC §22.3, §25.4), one after the other and again: each is a build of its
// own, so that the second kind never finds the entry of the first, and each is served
// from the cache the second time. The key of every build without counters is what it
// was before them.
func TestCacheCounters(t *testing.T) {
	nativeOnly(t)
	cache := t.TempDir()
	build := func(opts Options) bool {
		t.Helper()
		opts.Dir, opts.Test, opts.Cache = vtestdata+"8.1-pass", true, cache
		opts.Output = filepath.Join(t.TempDir(), "tests")
		res, err := Build(opts)
		if err != nil {
			t.Fatal(err)
		}
		if res.Diags.Len() > 0 {
			t.Fatalf("diagnostics:\n%s", diagnostics(t, res.Set, res.Diags))
		}
		return res.Cached
	}
	for _, s := range []struct {
		name       string
		counters   bool
		wantCached bool
	}{
		{"plain, the first time", false, false},
		{"with counters, the first time: no entry of the plain one", true, false},
		{"plain again", false, true},
		{"with counters again", true, true},
	} {
		if got := build(Options{Counters: s.counters}); got != s.wantCached {
			t.Errorf("%s: from the cache %v, want %v", s.name, got, s.wantCached)
		}
	}

	id := "id"
	if entryName(Options{Test: true}, "app", id) == entryName(Options{Test: true, Counters: true}, "app", id) {
		t.Error("the test with counters has the entry of the test without them")
	}
	if entryName(Options{}, "app", id) == entryName(Options{Counters: true}, "app", id) {
		t.Error("a program with counters has the entry of the one without them")
	}
	if entryName(Options{Counters: true}, "app", id) == entryName(Options{Counters: true, CoverPkgs: []string{"strings"}}, "app", id) {
		t.Error("a program with the counters of -coverpkg has the entry of the one without them")
	}
	abs, err := filepath.Abs("app")
	if err != nil {
		t.Fatal(err)
	}
	old, err := json.Marshal([]any{cacheFormat, id, abs, true, false, false, false, false, cpu.Features(0)})
	if err != nil {
		t.Fatal(err)
	}
	if got := entryName(Options{Test: true}, "app", id); got != hashOf(old) {
		t.Errorf("the entry of a test without counters is %s, want %s", got, hashOf(old))
	}
}

// TestCoverPackages builds programs with the counters of statements and
// -coverpkg (step 27.8, SPEC §22.3): a package of the library that the
// program has gets counters, the files of the runtime that keep them get
// none, and a package that the program does not have fails the build with
// CoverPackageNotInProgram.
// covers: VR-1947
func TestCoverPackages(t *testing.T) {
	tests := []struct {
		name      string
		pkgs      []string
		test      bool
		want      []string // files that get counters, by their base name
		wantNot   []string
		wantRoute string
	}{
		{"the module of the program", nil, false, []string{"main.vare"}, []string{"alloc.vare", "cover.vare"}, ""},
		{"the package under test", nil, true, []string{"game.vare"}, []string{"game_test.vare"}, ""},
		{"and the runtime", []string{"runtime"}, true, []string{"game.vare", "alloc.vare"}, []string{"cover.vare", "cover_hosted.vare"}, ""},
		{"a package that the program does not have", []string{"nothing/here"}, false, nil, nil, "coverFiles.CoverPackageNotInProgram"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set := source.NewSet()
			var diags source.Diagnostics
			conf := &Config{}
			var pkgs []*Package
			var err error
			if tt.test {
				pkgs, err = conf.LoadTest(vtestdata+"10.1-grow", set, &diags)
			} else {
				pkgs, err = conf.LoadProgram("../../testdata/run/10.1-outcomes", set, &diags)
			}
			if err != nil {
				t.Fatal(err)
			}
			files, err := coverFiles(pkgs, set, tt.test, tt.pkgs)
			if tt.wantRoute != "" {
				appErr, ok := errors.FromError(err)
				if !ok {
					t.Fatalf("expected *errors.Error, got %T", err)
				}
				if !appErr.HasRoute(tt.wantRoute) {
					t.Errorf("unexpected failure path: %s", appErr.Route())
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			bases := map[string]bool{}
			for name := range files {
				bases[filepath.Base(name)] = true
			}
			for _, w := range tt.want {
				if !bases[w] {
					t.Errorf("%s has no counters", w)
				}
			}
			for _, w := range tt.wantNot {
				if bases[w] {
					t.Errorf("%s has counters", w)
				}
			}
		})
	}
}

// TestMacProgramCache also runs as a cross build. A change to LC_BUILD_VERSION
// changes the signed bytes and must never reuse the previous executable.
func TestMacProgramCache(t *testing.T) {
	opts := Options{Target: macTarget, Dir: "../../testdata/run/3.4-hello", Cache: t.TempDir(), Backend: BackendNative}
	var last []byte
	for _, tt := range []struct {
		version string
		hit     bool
	}{
		{"", false}, {"", true}, {"13.1", false}, {"13.1", true}, {"13.1.1", false}, {"13.1.1", true},
	} {
		opts.MinOS = tt.version
		got, hit := cachedBuild(t, opts)
		if hit != tt.hit || bytes.Equal(got, last) != tt.hit {
			t.Errorf("min-os %q: cache hit %v, same %v, want %v", tt.version, hit, bytes.Equal(got, last), tt.hit)
		}
		last = got
	}
}

// TestMacUserCache keeps an explicit XDG override for isolated builds.
func TestMacUserCache(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("macOS user directories")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	for _, tt := range []struct{ xdg, want string }{
		{"", filepath.Join(home, "Library", "Caches", "varemara")},
		{home, filepath.Join(home, "varemara")},
	} {
		t.Setenv("XDG_CACHE_HOME", tt.xdg)
		if got := UserCache(); got != tt.want {
			t.Errorf("cache %q, want %q", got, tt.want)
		}
	}
}
