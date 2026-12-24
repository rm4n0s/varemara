package build

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/hosttest"
	"github.com/rm4n0s/varemara/internal/obj"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/types"
)

const testdata = "../../testdata/build/"

// diagnostics returns the diagnostics as text, sorted.
func diagnostics(t *testing.T, set *source.Set, diags *source.Diagnostics) string {
	t.Helper()
	var out strings.Builder
	diags.Sort(set)
	if err := diags.Print(&out, set); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

// wantError checks that err has the tag and the route, and returns its
// metadata.
func wantError(t *testing.T, err error, tag, route string) map[string]any {
	t.Helper()
	appErr, ok := errors.FromError(err)
	if !ok {
		t.Fatalf("expected *errors.Error, got %T: %v", err, err)
	}
	if appErr.Tag != tag {
		t.Errorf("tag = %q, want %q", appErr.Tag, tag)
	}
	if !appErr.HasRoute(route) {
		t.Errorf("unexpected failure path: %s", appErr.Route())
	}
	return appErr.Metadata
}

func TestFindModule(t *testing.T) {
	root := t.TempDir()
	mk := func(rel, content string) string {
		t.Helper()
		dir := filepath.Join(root, rel)
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		if content != "" {
			write(t, dir, ModFile, content)
		}
		return dir
	}
	mk("plain", "module example.com/plain\n")
	mk("plain/deep/er", "")
	mk("comments", "// A comment.\n\nmodule   comments // the path\n\n")
	mk("alone/program", "")
	mk("nested", "module outer\n")
	mk("nested/inner", "module inner\n")
	mk("empty", "\n// nothing\n")
	mk("wrong", "modul wrong\n")
	mk("words", "module a b\n")
	mk("twice", "module one\nmodule two\n")
	mk("badpath", "module has space/../x\n")
	mk("dots", "module a/../b\n")

	tests := []struct {
		dir       string
		wantPath  string
		wantDir   string // from root
		wantDiags string
	}{
		{"plain", "example.com/plain", "plain", ""},
		{"plain/deep/er", "example.com/plain", "plain", ""},
		{"comments", "comments", "comments", ""},
		{"nested/inner", "inner", "nested/inner", ""},
		{"empty", "empty", "empty", "DIR/empty/vare.mod:1:1: no module line: expected the line: module <path>\n"},
		{"wrong", "wrong", "wrong", "DIR/wrong/vare.mod:1:1: unknown directive modul: expected module, require, replace, unsafe or profile\n"},
		{"words", "words", "words", "DIR/words/vare.mod:1:1: the line module has one path: module <path>\n"},
		{"twice", "twice", "twice", "DIR/twice/vare.mod:2:1: a second module line: a vare.mod has one\n"},
		{"badpath", "badpath", "badpath", "DIR/badpath/vare.mod:1:1: the line module has one path: module <path>\n"},
		{"dots", "dots", "dots", "DIR/dots/vare.mod:1:1: invalid module path a/../b\n"},
	}
	for _, tt := range tests {
		t.Run(tt.dir, func(t *testing.T) {
			set := source.NewSet()
			var diags source.Diagnostics
			mod, err := FindModule(filepath.Join(root, tt.dir), set, &diags)
			if err != nil {
				t.Fatal(err)
			}
			if mod.Path != tt.wantPath || mod.Dir != filepath.Join(root, tt.wantDir) {
				t.Errorf("module %s in %s, want %s in %s", mod.Path, mod.Dir, tt.wantPath, filepath.Join(root, tt.wantDir))
			}
			if got := strings.ReplaceAll(diagnostics(t, set, &diags), root, "DIR"); got != tt.wantDiags {
				t.Errorf("diagnostics:\n%swant:\n%s", got, tt.wantDiags)
			}
		})
	}

	// A directory with no vare.mod above it is a module with its name.
	// (The temporary directory of the test has none above it.)
	t.Run("no vare.mod", func(t *testing.T) {
		set := source.NewSet()
		var diags source.Diagnostics
		dir := filepath.Join(root, "alone", "program")
		mod, err := FindModule(dir, set, &diags)
		if err != nil {
			t.Fatal(err)
		}
		if mod.Path != "program" || mod.Dir != dir || diags.Len() != 0 {
			t.Errorf("module %s in %s with %d diagnostics", mod.Path, mod.Dir, diags.Len())
		}
	})

	t.Run("errors", func(t *testing.T) {
		set := source.NewSet()
		var diags source.Diagnostics
		_, err := FindModule(filepath.Join(root, "none"), set, &diags)
		wantError(t, err, TagModuleNotFound, "FindModule.ModuleNotFound")
		file := write(t, root, "file.txt", "x")
		_, err = FindModule(file, set, &diags)
		wantError(t, err, TagModuleNotFound, "FindModule.ModuleNotFound")
		bad := mk("notutf8", "module caf\xe9\n")
		_, err = FindModule(bad, set, &diags)
		wantError(t, err, source.TagSourceNotUTF8, "FindModule->ReadFile.SourceNotUTF8")
	})
}

func TestValidImportPath(t *testing.T) {
	tests := []struct {
		path string
		want bool
	}{
		{"fmt", true},
		{"encoding/json", true},
		{"example.com/user/my-app_v2", true},
		{"a/~b", true},
		{"größe/π", true},
		{"", false},
		{"/a", false},
		{"a/", false},
		{"a//b", false},
		{"a/./b", false},
		{"a/../b", false},
		{"a b", false},
		{"a\\b", false},
		{"a:b", false},
		{"a\"b", false},
	}
	for _, tt := range tests {
		if got := validImportPath(tt.path); got != tt.want {
			t.Errorf("validImportPath(%q) = %v, want %v", tt.path, got, tt.want)
		}
	}
}

func TestInternalRule(t *testing.T) {
	tests := []struct {
		importPath, from string
		std              bool // from is a package of the standard library
		allowed          bool
	}{
		{"m/internal/x", "m", false, true},
		{"m/internal/x", "m/cmd/tool", false, true},
		{"m/internal/x", "other", false, false},
		{"m/a/internal/x", "m/a", false, true},
		{"m/a/internal/x", "m/a/b", false, true},
		{"m/a/internal/x", "m", false, false},
		{"m/a/internal/x", "m/ab", false, false},
		{"m/a/internal", "m/a", false, true},
		{"m/a/internal", "m/b", false, false},
		{"internal/abi", "runtime", true, true},          // the standard library's own
		{"internal/abi", "internal/strconv", true, true}, // from another of its internal packages
		{"internal/abi", "main", false, false},           // not for a program
		{"internal/abi", "m/internal/x", false, false},   // nor for an internal package of a module
		{"internal", "m", false, false},
		{"encoding/internal/x", "encoding/json", true, true},
		{"encoding/internal/x", "strconv", true, false}, // the library's own rule inside the library
		{"m/internals/x", "other", false, true},         // not the name internal
	}
	for _, tt := range tests {
		if got := internalRule(tt.importPath, tt.from, tt.std) == ""; got != tt.allowed {
			t.Errorf("import of %s from %s: allowed = %v, want %v", tt.importPath, tt.from, got, tt.allowed)
		}
	}

	// A program that imports an internal package of the library: the
	// diagnostic stands at the import.
	dir := t.TempDir()
	write(t, dir, "main.vare", "package main\n\nimport \"internal/strconv\"\n\nfunc main() { println(strconv.IntSize) }\n")
	set := source.NewSet()
	var diags source.Diagnostics
	if _, err := (&Config{}).LoadProgram(dir, set, &diags); err != nil {
		t.Fatal(err)
	}
	got := diagnostics(t, set, &diags)
	if want := "main.vare:3:8: use of internal package internal/strconv not allowed: only packages of the standard library can import it"; !strings.Contains(got, want) {
		t.Errorf("diagnostics:\n%s\nwant one with %q", got, want)
	}
}

// TestLoad loads the module of three packages: every package once, each
// after the ones it imports, checked.
func TestLoad(t *testing.T) {
	set := source.NewSet()
	var diags source.Diagnostics
	pkgs, err := Load(testdata+"app", set, &diags)
	if err != nil {
		t.Fatal(err)
	}
	if diags.Len() != 0 {
		t.Fatalf("diagnostics:\n%s", diagnostics(t, set, &diags))
	}
	want := []struct {
		path, name, dir string
		files, imports  int
	}{
		{"example.com/app/internal/numbers", "numbers", testdata + "app/internal/numbers", 1, 0},
		{"example.com/app/geometry", "geometry", testdata + "app/geometry", 1, 1},
		{"main", "main", testdata + "app", 2, 2},
	}
	if len(pkgs) != len(want) {
		t.Fatalf("%d packages, want %d", len(pkgs), len(want))
	}
	for i, w := range want {
		p := pkgs[i]
		if p.Path != w.path || p.Name != w.name || filepath.Clean(p.Dir) != filepath.Clean(w.dir) || p.Std {
			t.Errorf("package %d: %s (%s) in %s, std %v; want %s (%s) in %s", i, p.Path, p.Name, p.Dir, p.Std, w.path, w.name, w.dir)
		}
		if len(p.Files) != w.files || len(p.Imports) != w.imports {
			t.Errorf("%s: %d files and %d imports, want %d and %d", p.Path, len(p.Files), len(p.Imports), w.files, w.imports)
		}
		if p.Result == nil || p.Result.Pkg.Path() != w.path {
			t.Errorf("%s: not checked under its path", p.Path)
		}
	}
	if pkgs[1].Imports["example.com/app/internal/numbers"] != pkgs[0] || pkgs[2].Imports["example.com/app/geometry"] != pkgs[1] {
		t.Errorf("an import does not point to the loaded package")
	}

	// One file is a package of its own; a package that is no program
	// keeps its import path.
	set = source.NewSet()
	pkgs, err = Load(testdata+"app/geometry/shapes.vare", set, &diags)
	if err != nil || diags.Len() != 0 {
		t.Fatalf("err %v, diagnostics:\n%s", err, diagnostics(t, set, &diags))
	}
	if len(pkgs) != 2 || pkgs[1].Path != "example.com/app/geometry" {
		t.Errorf("%d packages, the last with the path %s", len(pkgs), pkgs[len(pkgs)-1].Path)
	}
}

// TestLoadStd loads packages of a standard library that the test makes:
// any import path outside the module is looked up there, and a file for another layer to the system is left out (SPEC §4.1).
// covers: VR-0019
func TestLoadStd(t *testing.T) {
	lib := fstest.MapFS{
		"text/text.vare":             {Data: []byte("package text\n\nimport \"text/internal/low\"\n\nconst Width = low.Width * 2\n")},
		"text/text_test.vare":        {Data: []byte("package text\n\nvar wrong int = \"a test file\"\n")},
		"text/notes.txt":             {Data: []byte("not a source file")},
		"text/internal/low/low.vare": {Data: []byte("package low\n\nconst Width = 40\n")},
		"sys/sys.vare":               {Data: []byte("package sys\n\nconst Name = name\n")},
		"sys/os_libc.vare":           {Data: []byte("package sys\n\nconst name = 1\n")},
		"sys/os_sys.vare":            {Data: []byte("package sys\n\nconst name = 2\n")},
		"sys/os_freestanding.vare":   {Data: []byte("package sys\n\nconst name = 3\n")},
		"broken/broken.vare":         {Data: []byte("package broken\n\nvar = 1\n")},
		"empty/readme.txt":           {Data: []byte("no source file here")},
	}
	dir := t.TempDir()
	write(t, dir, "main.vare", "package main\n\nimport (\n\t\"sys\"\n\t\"text\"\n)\n\nvar total = text.Width + sys.Name\n\nfunc main() {}\n")

	for _, tt := range []struct {
		layer    string
		wantFile string
	}{
		{"", "std/sys/os_libc.vare"},
		{LayerSys, "std/sys/os_sys.vare"},
		{LayerFreestanding, "std/sys/os_freestanding.vare"},
	} {
		set := source.NewSet()
		var diags source.Diagnostics
		pkgs, err := (&Config{Std: lib, Layer: tt.layer}).Load(dir, set, &diags)
		if err != nil {
			t.Fatal(err)
		}
		if diags.Len() != 0 {
			t.Fatalf("diagnostics:\n%s", diagnostics(t, set, &diags))
		}
		var paths, names []string
		for _, p := range pkgs {
			paths = append(paths, p.Path)
			if p.Std != (p.Path != "main") {
				t.Errorf("%s: Std = %v", p.Path, p.Std)
			}
		}
		for _, f := range set.Files() {
			names = append(names, strings.TrimPrefix(f.Name, dir+"/"))
		}
		if got := strings.Join(paths, " "); got != "sys text/internal/low text main" {
			t.Errorf("packages in the order %q", got)
		}
		// A package is read before the packages it imports.
		wantNames := "main.vare " + tt.wantFile + " std/sys/sys.vare std/text/text.vare std/text/internal/low/low.vare"
		if got := strings.Join(names, " "); got != wantNames {
			t.Errorf("layer %q: files %q, want %q", tt.layer, got, wantNames)
		}
	}

	// A syntax error in a package that is imported: the checker does not
	// run for any package. A directory without a source file is no
	// package.
	write(t, dir, "main.vare", "package main\n\nimport (\n\t\"broken\"\n\t\"empty\"\n\t\"text\"\n)\n\nvar wrong int = \"not checked\"\n\nfunc main() {}\n")
	set := source.NewSet()
	var diags source.Diagnostics
	pkgs, err := (&Config{Std: lib}).Load(dir, set, &diags)
	if err != nil {
		t.Fatal(err)
	}
	want := "DIR/main.vare:5:2: package empty not found: it is not in the module " + filepath.Base(dir) + " and not in the standard library\n" +
		"std/broken/broken.vare:3:5: expected 'IDENT', found '='\n"
	if got := strings.ReplaceAll(diagnostics(t, set, &diags), dir, "DIR"); got != want {
		t.Errorf("diagnostics:\n%swant:\n%s", got, want)
	}
	for _, p := range pkgs {
		if p.Result != nil {
			t.Errorf("%s was checked after a syntax error", p.Path)
		}
	}
}

// TestLoadRuntime checks that a package which is checked without being
// built has the package runtime of the library for the types of the
// context (SPEC §11.1): it is loaded and checked on the side, with what
// it imports, and is not one of the packages returned, unless the package
// imports it. A library without a runtime gives the diagnostic of a
// context without its types.
func TestLoadRuntime(t *testing.T) {
	const runtime = "package runtime\n\nimport \"low\"\n\ntype Allocator interface {\n\tAlloc(size low.Size) bool\n}\n"
	lib := fstest.MapFS{
		"runtime/runtime.vare": {Data: []byte(runtime)},
		"low/low.vare":         {Data: []byte("package low\n\ntype Size uintptr\n")},
		"mem/mem.vare":         {Data: []byte("package mem\n\nimport \"runtime\"\n\ntype Allocator = runtime.Allocator\n")},
	}
	const usesContext = "package main\n\nvar start = context.allocator\n\nfunc main() {\n\tcontext.temp = start\n}\n"
	tests := []struct {
		name      string
		lib       fstest.MapFS
		src       string
		wantPaths string // the packages returned
		wantFiles string // the files read
		wantDiags string
	}{
		{
			"on the side", lib, usesContext,
			"main", "main.vare std/runtime/runtime.vare std/low/low.vare", "",
		},
		{
			"imported by what the package imports", lib,
			"package main\n\nimport \"mem\"\n\nvar start mem.Allocator = context.allocator\n\nfunc main() {}\n",
			"low runtime mem main", "main.vare std/mem/mem.vare std/runtime/runtime.vare std/low/low.vare", "",
		},
		{
			"a package without the context", lib, "package main\n\nfunc main() {}\n",
			"main", "main.vare std/runtime/runtime.vare std/low/low.vare", "",
		},
		{
			"a library without a runtime", fstest.MapFS{"low/low.vare": lib["low/low.vare"]}, usesContext,
			"main", "main.vare",
			"DIR/main.vare:3:13: context.allocator needs the package runtime, which this package is checked without\n" +
				"DIR/main.vare:6:2: context.temp needs the package runtime, which this package is checked without\n",
		},
		{
			"a runtime with a mistake",
			fstest.MapFS{"runtime/runtime.vare": {Data: []byte("package runtime\n\ntype Allocator interface {\n\tAlloc() missing\n}\n")}},
			usesContext,
			"main", "main.vare std/runtime/runtime.vare",
			"std/runtime/runtime.vare:4:10: undefined: missing\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, dir, "main.vare", tt.src)
			set := source.NewSet()
			var diags source.Diagnostics
			pkgs, err := (&Config{Std: tt.lib}).Load(dir, set, &diags)
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.ReplaceAll(diagnostics(t, set, &diags), dir, "DIR"); got != tt.wantDiags {
				t.Errorf("diagnostics:\n%swant:\n%s", got, tt.wantDiags)
			}
			var paths, names []string
			for _, p := range pkgs {
				paths = append(paths, p.Path)
				if p.Result == nil {
					t.Errorf("%s was not checked", p.Path)
				}
			}
			for _, f := range set.Files() {
				names = append(names, strings.TrimPrefix(f.Name, dir+"/"))
			}
			if got := strings.Join(paths, " "); got != tt.wantPaths {
				t.Errorf("packages %q, want %q", got, tt.wantPaths)
			}
			if got := strings.Join(names, " "); got != tt.wantFiles {
				t.Errorf("files %q, want %q", got, tt.wantFiles)
			}
		})
	}
}

// failingFS is a standard library whose files cannot be read.
type failingFS struct{ fstest.MapFS }

func (f failingFS) ReadFile(string) ([]byte, error) { return nil, fs.ErrPermission }

func TestLoadErrors(t *testing.T) {
	dir := t.TempDir()
	set := source.NewSet()
	var diags source.Diagnostics

	_, err := Load(filepath.Join(dir, "none"), set, &diags)
	wantError(t, err, TagModuleNotFound, "Load->Config.Load->Config.load->Config.findModule->FindModule.ModuleNotFound")

	empty := filepath.Join(dir, "empty")
	if err := os.Mkdir(empty, 0o700); err != nil {
		t.Fatal(err)
	}
	_, err = Load(empty, set, &diags)
	wantError(t, err, TagNoSourceFiles, "Load->Config.Load->Config.load->loader.parse->loader.sources.NoSourceFiles")

	// A package of the module whose directory cannot be read.
	mod := filepath.Join(dir, "mod")
	locked := filepath.Join(mod, "locked")
	if err := os.MkdirAll(locked, 0o700); err != nil {
		t.Fatal(err)
	}
	write(t, mod, ModFile, "module mod\n")
	write(t, mod, "main.vare", "package main\n\nimport \"mod/locked\"\n\nfunc main() { _ = locked.X }\n")
	write(t, locked, "locked.vare", "package locked\n\nconst X = 1\n")
	if err := os.Chmod(locked, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o700) })
	if _, statErr := os.ReadDir(locked); statErr == nil {
		t.Skip("this user can read a directory without permissions")
	}
	_, err = Load(mod, set, &diags)
	wantError(t, err, TagPackageReadFailed, "Load->Config.Load->Config.load->loader.imports->loader.load->loader.parse->loader.sources.PackageReadFailed")

	// A file of the standard library that cannot be read.
	prog := filepath.Join(dir, "prog")
	if err := os.Mkdir(prog, 0o700); err != nil {
		t.Fatal(err)
	}
	write(t, prog, "main.vare", "package main\n\nimport \"text\"\n\nfunc main() { _ = text.X }\n")
	lib := failingFS{fstest.MapFS{"text/text.vare": {Data: []byte("package text\n")}}}
	_, err = (&Config{Std: lib}).Load(prog, set, &diags)
	meta := wantError(t, err, TagPackageReadFailed, "Config.Load->Config.load->loader.imports->loader.load->loader.parseStd->loader.parseFiles->loader.parseFile->loader.read.PackageReadFailed")
	if meta["path"] != "std/text/text.vare" {
		t.Errorf("metadata path = %v", meta["path"])
	}
}

// run runs a built program and returns its exit code.
func run(t *testing.T, bin string) int {
	t.Helper()
	hosttest.NeedRuntime(t)
	cmd := hosttest.Timed(t, 60, bin)
	if err := cmd.Run(); err != nil {
		exit, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatal(err)
		}
		return exit.ExitCode()
	}
	return 0
}

// TestBuild builds the test programs with both C compilers in every
// mode, and runs them.
func TestBuild(t *testing.T) {
	for _, cc := range []string{"gcc", "clang"} {
		for _, mode := range []string{ModePlain, ModeRelease, ModeSanitize} {
			t.Run(cc+" "+mode, func(t *testing.T) {
				needCC(t, cc)
				t.Parallel()
				programs := []struct {
					dir      string
					wantCode int
				}{
					{"app", 0},
					{"fails", 2},
					{"bounds", 2},
				}
				// All are built first: the first run skips the test where
				// no program runs.
				work := t.TempDir()
				for _, prog := range programs {
					bin := filepath.Join(work, prog.dir)
					opts := Options{Dir: testdata + prog.dir, Output: bin, CC: hosttest.OpenCC(t, cc), Release: mode == ModeRelease, Sanitize: mode == ModeSanitize, Backend: "c"}
					res, err := Build(opts)
					if err != nil {
						t.Fatal(err)
					}
					if res.Diags.Len() != 0 {
						t.Fatalf("%s: diagnostics:\n%s", prog.dir, diagnostics(t, res.Set, res.Diags))
					}
				}
				for _, prog := range programs {
					if code := run(t, filepath.Join(work, prog.dir)); code != prog.wantCode {
						t.Errorf("%s ends with the exit code %d, want %d", prog.dir, code, prog.wantCode)
					}
				}
			})
		}
	}
}

// TestBuildOptions checks -keep and -no-bounds-check, and the C compiler
// that the environment names.
// covers: VR-3262
func TestBuildOptions(t *testing.T) {
	needCC(t)
	work := t.TempDir()
	keep := filepath.Join(work, "kept", "deep")
	bin := filepath.Join(work, "bounds")
	res, err := Build(Options{Dir: testdata + "bounds", Output: bin, Backend: BackendC, Keep: keep, NoBoundsCheck: true})
	if err != nil || res.Diags.Len() != 0 {
		t.Fatalf("err %v, %d diagnostics", err, res.Diags.Len())
	}
	code, err := os.ReadFile(filepath.Join(keep, "program.c"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"int main(int argc, char **argv) {", "    runtime_rt0(&ctx, (int32_t)argc, (void *)argv);\n", "    main_main(ctx);\n", "#line 11 \"main.vare\"\n"} {
		if !strings.Contains(string(code), want) {
			t.Errorf("the C that was kept has no %q", want)
		}
	}
	if strings.Contains(string(code), "IndexOutOfRange") {
		t.Errorf("the C has a check of an index with -no-bounds-check")
	}
	t.Run("run", func(t *testing.T) {
		// Without the check the index 2 of first is the element 0 of second.
		if got := run(t, bin); got != 0 {
			t.Errorf("the program without checks ends with %d", got)
		}
	})

	// The same program with the check has it.
	res, err = Build(Options{Dir: testdata + "bounds", Output: bin, Backend: BackendC, Keep: keep})
	if err != nil || res.Diags.Len() != 0 {
		t.Fatalf("err %v, %d diagnostics", err, res.Diags.Len())
	}
	if code, err = os.ReadFile(filepath.Join(keep, "program.c")); err != nil || !strings.Contains(string(code), "IndexOutOfRange") {
		t.Errorf("the C has no check of the index (err %v)", err)
	}

	// The init functions are called in the order of the imports, before
	// main, by the function of the runtime whose body the compiler writes.
	res, err = Build(Options{Dir: testdata + "app", Output: filepath.Join(work, "app"), Backend: BackendC, Keep: keep})
	if err != nil || res.Diags.Len() != 0 {
		t.Fatalf("err %v, %d diagnostics", err, res.Diags.Len())
	}
	if code, err = os.ReadFile(filepath.Join(keep, "program.c")); err != nil {
		t.Fatal(err)
	}
	code = lineDirectives.ReplaceAll(code, nil)
	start := "void runtime_runMain(vr_ctx *ctx) {\n    example_com__app__geometry_init(ctx);\n    main_init(ctx);\n    main_main(ctx);\n    return;\n}\n"
	if !strings.Contains(string(code), start) {
		t.Errorf("the C has no runtime_runMain that starts the packages in the order of the imports and calls main:\n%s", code[len(code)-300:])
	}

	t.Setenv("CC", "clang")
	cc, err := FindCC("")
	if err != nil || filepath.Base(cc) != "clang" {
		t.Errorf("FindCC with CC=clang = %q, %v", cc, err)
	}
	cc, err = FindCC("gcc")
	if err != nil || filepath.Base(cc) != "gcc" {
		t.Errorf("FindCC(gcc) with CC=clang = %q, %v", cc, err)
	}
	t.Setenv("CC", "")
	cc, err = FindCC("")
	if err != nil || filepath.Base(cc) != "gcc" {
		t.Errorf("FindCC without a choice = %q, %v", cc, err)
	}
}

// TestTablesAreData builds a program that has the package unicode and
// reads the C: every table of that package is a variable with its
// values written out, a name of a table is the address of it, the
// lists by name are arrays of such addresses, and the package has no
// function that would fill any of them when the program starts (SPEC
// §16.5; the plan's check of step 11.3). And the program has the tables
// that it reaches, not all of the package.
func TestTablesAreData(t *testing.T) {
	needCC(t)
	work := t.TempDir()
	keep := filepath.Join(work, "kept")
	res, err := Build(Options{Dir: "../../testdata/run/11.3-unicode", Output: filepath.Join(work, "unicode"), Backend: BackendC, Keep: keep})
	if err != nil || res.Diags.Len() != 0 {
		t.Fatalf("err %v, %d diagnostics", err, res.Diags.Len())
	}
	code, err := os.ReadFile(filepath.Join(keep, "program.c"))
	if err != nil {
		t.Fatal(err)
	}
	code = lineDirectives.ReplaceAll(code, nil)
	if strings.Contains(string(code), "unicode_init") {
		t.Errorf("the C has a function unicode_init: a variable of the package unicode is filled when the program starts")
	}
	for _, want := range []string{
		// A table, with its two lists of ranges as hidden arrays.
		"\nunicode_RangeTable unicode__Lu = {{(void *)&unicode_hidden_",
		// A table without ranges of 32 bits: a slice that is nil.
		"\nunicode_RangeTable unicode__Pc = {{(void *)&unicode_hidden_",
		// The names of a table.
		"\nunicode_RangeTable *unicode_Lu = &unicode__Lu;\n",
		"\nunicode_RangeTable *unicode_Upper = &unicode__Lu;\n",
		"\nunicode_RangeTable *unicode_Greek = &unicode__Greek;\n",
		// A list by name, a list of tables, and the special cases.
		"}, (unicode_RangeTable *)&unicode__Lu}, {",
		"\nvr_slice unicode_GraphicRanges = {(void *)&unicode_hidden_",
		"\nvr_slice unicode_CaseRanges = {(void *)&unicode_hidden_",
		"\nvr_slice unicode_TurkishCase = {(void *)&unicode_hidden_",
	} {
		if !strings.Contains(string(code), want) {
			t.Errorf("the C has no %q", want)
		}
	}
	// What the program does not reach is not in it (lower.unused): the
	// Azeri cases, the tables of case folding by name, and the
	// properties but the one that the program asks for, of which it
	// takes only the length of the list, a constant.
	for _, lost := range []string{"unicode_AzeriCase", "unicode_FoldCategory", "unicode_foldLu", "unicode_FoldScript", "unicode_Properties", "unicode__Soft_Dotted", "unicode_STerm", "\"Soft_Dotted\""} {
		if strings.Contains(string(code), lost) {
			t.Errorf("the C has %s, which the program does not reach", lost)
		}
	}
	for _, text := range []string{"\"Uppercase_Letter\"", "\"Zanabazar_Square\"", "unicode__White_Space = {"} {
		if !strings.Contains(string(code), text) {
			t.Errorf("the C has no %s, which the program reaches", text)
		}
	}
	// The program has no variable of its own that needs a start either:
	// the function that starts it calls main and nothing of unicode.
	if !strings.Contains(string(code), "void runtime_runMain(vr_ctx *ctx) {\n") {
		t.Fatalf("the C has no runtime_runMain")
	}
	start := string(code)[strings.Index(string(code), "void runtime_runMain(vr_ctx *ctx) {\n"):]
	start = start[:strings.Index(start, "}\n")]
	if strings.Contains(start, "unicode") {
		t.Errorf("the function that starts the program names unicode:\n%s", start)
	}
}

// TestInstruction builds a program that calls math.Sqrt and reads the
// C: the function is the instruction of the processor, which the C
// compiler writes for __builtin_sqrt, and the body that it has in the
// source, the function sqrt that works the root out bit by bit, is not
// in the program (lower, intrinsic.go). The flags name no library of
// mathematics: the program links without one.
func TestInstruction(t *testing.T) {
	needCC(t)
	work := t.TempDir()
	keep := filepath.Join(work, "kept")
	res, err := Build(Options{Dir: "../../testdata/run/11.6-bits", Output: filepath.Join(work, "bits"), Backend: BackendC, Keep: keep})
	if err != nil || res.Diags.Len() != 0 {
		t.Fatalf("err %v, %d diagnostics", err, res.Diags.Len())
	}
	code, err := os.ReadFile(filepath.Join(keep, "program.c"))
	if err != nil {
		t.Fatal(err)
	}
	code = lineDirectives.ReplaceAll(code, nil)
	if want := "\ndouble math_Sqrt(vr_ctx *ctx, double x) {\n    (void)ctx;\n    return __builtin_sqrt(x);\n}\n"; !strings.Contains(string(code), want) {
		t.Errorf("the C has no %q", want)
	}
	if strings.Contains(string(code), "math_sqrt(") {
		t.Errorf("the C has the function math.sqrt, the body of the source")
	}
	for _, mode := range []string{ModePlain, ModeRelease, ModeSanitize, ModeThreads} {
		flags := CCFlags("gcc", mode)
		if !slices.Contains(flags, "-fno-math-errno") {
			t.Errorf("the flags of the mode %s have no -fno-math-errno: the C compiler would call sqrt of the C library to set errno", mode)
		}
		if slices.Contains(flags, "-lm") {
			t.Errorf("the flags of the mode %s name the library of mathematics", mode)
		}
	}
}

// TestReached checks that the program is what its start reaches (SPEC
// §16.5), in the C that is kept: an instance that three packages use is
// there once, and a function, an instance and a method that nothing
// reaches from main are not there at all.
func TestReached(t *testing.T) {
	needCC(t)
	work := t.TempDir()
	keep := filepath.Join(work, "kept")
	res, err := Build(Options{Dir: "../../testdata/run/6.4-shared", Output: filepath.Join(work, "shared"), Backend: BackendC, Keep: keep})
	if err != nil || res.Diags.Len() != 0 {
		t.Fatalf("err %v, %d diagnostics", err, res.Diags.Len())
	}
	code, err := os.ReadFile(filepath.Join(keep, "program.c"))
	if err != nil {
		t.Fatal(err)
	}
	code = lineDirectives.ReplaceAll(code, nil)
	const box = "example_com__shared__box_"
	tests := []struct {
		name string
		text string // a piece of the C
		want int    // how often the C has it
	}{
		{"Max[int] is written once", "\nint64_t " + box + "Max__int(vr_ctx *ctx, int64_t a, int64_t b) {\n", 1},
		{"and declared once", "\nint64_t " + box + "Max__int(vr_ctx *ctx, int64_t a, int64_t b);\n", 1},
		{"Max[string] is written once", "\nvr_string " + box + "Max__string(vr_ctx *ctx, vr_string a, vr_string b) {\n", 1},
		{"Counter[int] is one type", "\nstruct " + box + "Counter__int {\n", 1},
		{"its method Add is written once", "\nvoid " + box + "Counter__int_Add(vr_ctx *ctx, " + box + "Counter__int *c, int64_t v) {\n", 1},
		{"its method Count is written once", "\nint64_t " + box + "Counter__int_Count(vr_ctx *ctx, " + box + "Counter__int *c) {\n", 1},
		{"main calls Max[int]", box + "Max__int(ctx, 7, 2)", 1},
		{"a method that nothing uses", "Counter__int_Reset", 0},
		{"an instance that only a lost function uses", "Max__float64", 0},
		{"a function of main that nothing calls", "main_orphan", 0},
		{"a function of a package that nothing calls", "right_unused", 0},
		{"another", box + "Never", 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := strings.Count(string(code), tt.text); got != tt.want {
				t.Errorf("the C has %q %d times, want %d", tt.text, got, tt.want)
			}
		})
	}
}

// TestFileNames builds a program once from a path that starts at the
// current directory and once from an absolute one: the names that the
// program has for its files, in the trace of an error (SPEC §9.3), are
// the import path of each package and the name of the file, and the lines
// that tell the C compiler where the source is have its place in the module,
// so the two builds write the same C.
func TestFileNames(t *testing.T) {
	needCC(t)
	tests := []struct {
		name string
		dir  string
		want []string
	}{
		{
			"a module with a package",
			"../../testdata/run/7.4-trace",
			[]string{`"example.com/shop/main.vare"`, `"example.com/shop/store/repo.vare"`, `"example.com/shop/store/service.vare"`, `"std/mem/arena.vare"`},
		},
		{
			"a program without a module: the name of its directory",
			"../../testdata/run/7.4-println",
			[]string{`"7.4-println/main.vare"`, `"std/mem/arena.vare"`},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			abs, err := filepath.Abs(tt.dir)
			if err != nil {
				t.Fatal(err)
			}
			var built []string
			for i, dir := range []string{tt.dir, abs} {
				work := t.TempDir()
				keep := filepath.Join(work, "kept")
				res, err := Build(Options{Dir: dir, Output: filepath.Join(work, "program"), Backend: BackendC, Keep: keep})
				if err != nil || res.Diags.Len() != 0 {
					t.Fatalf("build %d: err %v, %d diagnostics", i, err, res.Diags.Len())
				}
				data, err := os.ReadFile(filepath.Join(keep, "program.c"))
				if err != nil {
					t.Fatal(err)
				}
				code := string(data)
				for _, want := range tt.want {
					if !strings.Contains(code, want) {
						t.Errorf("build %d: the C has no %s", i, want)
					}
				}
				if strings.Contains(code, abs) {
					t.Errorf("build %d: the C has the directory of the program", i)
				}
				built = append(built, code)
			}
			if built[0] != built[1] {
				t.Error("the C of the two builds differs")
			}
		})
	}
}

// TestFrames checks the steps of a program in the C that is kept (SPEC
// §8.2, §21): a function of the program has a description, puts its
// frame on the route when it starts and takes it off before it returns;
// a function of the runtime, and one that the compiler writes around a
// method, has none.
func TestFrames(t *testing.T) {
	needCC(t)
	work := t.TempDir()
	keep := filepath.Join(work, "kept")
	res, err := Build(Options{Dir: "../../testdata/run/7.1-panic-route", Output: filepath.Join(work, "route"), Backend: BackendC, Keep: keep})
	if err != nil || res.Diags.Len() != 0 {
		t.Fatalf("err %v, %d diagnostics", err, res.Diags.Len())
	}
	data, err := os.ReadFile(filepath.Join(keep, "program.c"))
	if err != nil {
		t.Fatal(err)
	}
	code := string(lineDirectives.ReplaceAll(data, nil))
	// function returns the C of the function whose first line ends with
	// the text given.
	function := func(start string) string {
		at := strings.Index(code, start)
		if at < 0 {
			t.Fatalf("the C has no %q", start)
		}
		end := strings.Index(code[at:], "\n}\n")
		return code[at : at+end]
	}
	const push = "    vr_frame frame = {0};\n    frame.parent = (*ctx).route;\n    frame.fn = (void *)(&main_check_step);\n    (*ctx).route = &frame;\n"
	const pop = "    (*ctx).route = frame.parent;\n    return n;"
	check := function("int64_t main_check(vr_ctx *ctx, int64_t n) {\n")
	if !strings.Contains(check, push) || !strings.HasSuffix(check, pop) {
		t.Errorf("check does not put its frame on the route and take it off:\n%s", check)
	}
	tests := []struct {
		name  string
		start string
		frame bool
	}{
		{"a method with a pointer receiver", "void main_Game_run(vr_ctx *ctx, main_Game *g) {\n", true},
		{"a method with a value receiver", "void main_World_Step(vr_ctx *ctx, main_World w, int64_t depth) {\n", true},
		{"a function literal", "void main_World_Step_func1(vr_ctx *ctx, void *env, int64_t n) {\n", true},
		{"an instance of a generic function", "int64_t main_Visit__int(vr_ctx *ctx, int64_t v, vr_func f) {\n", true},
		{"main", "void main_main(vr_ctx *ctx) {\n", true},
		{"the function of a method in an Itab", "void main_World_Step_iface_1(vr_ctx *ctx, void *data, int64_t a0) {\n", false},
		{"the function of a method value", "void main_World_walk_bound(vr_ctx *ctx, void *env, int64_t a0) {\n", false},
		{"a function of the runtime", "void runtime_panicCall(vr_ctx *ctx, vr_string msg, int64_t place) {\n", false},
		{"the function that starts the program", "void runtime_runMain(vr_ctx *ctx) {\n", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := function(tt.start)
			if got := strings.Contains(body, "vr_frame frame") && strings.Contains(body, "(*ctx).route = &frame;") && strings.Contains(body, "(*ctx).route = frame.parent;"); got != tt.frame {
				t.Errorf("a frame: %v, want %v:\n%s", got, tt.frame, body)
			}
		})
	}
	for _, want := range []string{
		"const runtime_FuncDesc main_Game_run_step = {",
		"const runtime_FuncDesc main_World_Step_func1_step = {",
		"const runtime_FuncDesc main_Visit__int_step = {",
		"runtime_Context *runtime_currentContext(vr_ctx *ctx) {\n    return (runtime_Context *)ctx;\n}\n",
	} {
		if !strings.Contains(code, want) {
			t.Errorf("the C has no %q", want)
		}
	}
	// A step is named as a route names it, without the package and
	// without type arguments.
	for _, name := range []string{"\"Game.run\"", "\"World.Step.func1\"", "\"Visit\"", "\"World.walk.func1\""} {
		if !strings.Contains(code, name) {
			t.Errorf("the C has no text %s", name)
		}
	}
	if strings.Contains(code, "\"Visit[int]\"") || strings.Contains(code, "\"main.check\"") {
		t.Errorf("a step has its type arguments or its package in its name")
	}
}

// TestBuildDiagnostics checks the mistakes of a program that the builder
// itself finds, and that no program is written then.
func TestBuildDiagnostics(t *testing.T) {
	tests := []struct {
		dir  string
		want string
	}{
		{"notmain", "DIR/notmain/lib.vare:1:9: package lib is not a program: a program is the package main\n"},
		{"nomain", "DIR/nomain/main.vare:1:9: function main is undeclared in the main package\n"},
		{"mainargs", "DIR/mainargs/main.vare:3:6: func main must have no arguments and no return values\n"},
	}
	for _, tt := range tests {
		t.Run(tt.dir, func(t *testing.T) {
			bin := filepath.Join(t.TempDir(), "program")
			res, err := Build(Options{Dir: testdata + tt.dir, Output: bin})
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.ReplaceAll(diagnostics(t, res.Set, res.Diags), "../../testdata/build", "DIR"); got != tt.want {
				t.Errorf("diagnostics:\n%swant:\n%s", got, tt.want)
			}
			if _, err := os.Stat(bin); err == nil {
				t.Errorf("a program was written for a package with a mistake")
			}
		})
	}
}

// TestBuildErrors checks every error of the compiler that Build can end
// with, by its route.
func TestBuildErrors(t *testing.T) {
	needCC(t)
	work := t.TempDir()
	bin := filepath.Join(work, "program")

	// A C compiler that prints and fails, and one that prints a lot.
	fake := filepath.Join(work, "fakecc")
	if err := os.WriteFile(fake, []byte("#!/bin/sh\necho 'program.c:1:1: error: this compiler refuses everything'\nexit 1\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	loud := filepath.Join(work, "loudcc")
	if err := os.WriteFile(loud, []byte("#!/bin/sh\ni=0\nwhile [ $i -lt 400 ]; do echo 'a line of thirty-two characters.'; i=$((i+1)); done\nexit 1\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	file := write(t, work, "file", "in the way")
	// A directory in the place of the program: an empty one is not removed.
	dir := filepath.Join(work, "dir")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if info, err := os.Stat(dir); err != nil || !info.IsDir() {
			t.Errorf("the directory in the place of the program is gone: %v", err)
		}
	})

	tests := []struct {
		name      string
		opts      Options
		wantTag   string
		wantRoute string
	}{
		{"no such backend", Options{Dir: testdata + "app", Output: bin, Backend: "llvm"}, TagNotImplemented, "Build.NotImplemented"},
		{"C with the native backend and no C compiler", Options{Dir: "../../testdata/run/12.1-link", Output: bin, Backend: BackendNative, CC: "no-such-c-compiler"}, TagCCNotFound, "Build->Options.compiler->FindCC.CCNotFound"},
		{"an object file that cannot be kept", Options{Dir: "../../testdata/run/12.1-link", Output: bin, Backend: BackendNative, Keep: filepath.Join(file, "sub")}, obj.TagObjectWriteFailed, "Build->writeParts->writeObject.ObjectWriteFailed"},
		{"an output that cannot be written", Options{Dir: testdata + "app", Output: "/no/such/directory/app", Backend: BackendNative}, obj.TagExeWriteFailed, "Build->buildNative->writeExecutable->Output.create.ExeWriteFailed"},
		{"an output that is a directory", Options{Dir: testdata + "app", Output: dir, Backend: BackendNative}, TagOutputIsDirectory, "Build->Options.finish.OutputIsDirectory"},
		{"an output that is a directory, through C", Options{Dir: testdata + "app", Output: dir, Backend: BackendC}, TagOutputIsDirectory, "Build->Options.finish.OutputIsDirectory"},
		{"a directory that cannot be kept", Options{Dir: testdata + "app", Output: bin, Backend: BackendNative, Keep: filepath.Join(file, "sub")}, TagKeepWriteFailed, "Build->buildNative->Options.keepImage.KeepWriteFailed"},
		{"another target", Options{Dir: testdata + "app", Output: bin, Target: "plan9/mips"}, TagUnknownTarget, "Build->ParseTarget.UnknownTarget"},
		{"no such directory", Options{Dir: filepath.Join(work, "none"), Output: bin}, TagModuleNotFound, "Build->loadFor->Config.LoadProgram->Config.load->Config.findModule->FindModule.ModuleNotFound"},
		{"two things with one symbol", Options{Dir: testdata + "clash", Output: bin}, "SymbolClash", "Build->Lower->lowerer.declareFuncs->lowerer.declare.SymbolClash"},
		{"no such C compiler", Options{Dir: testdata + "app", Output: bin, CC: "no-such-c-compiler"}, TagCCNotFound, "Build->Options.compiler->FindCC.CCNotFound"},
		{"the C compiler fails", Options{Dir: testdata + "app", Output: bin, CC: fake}, TagCCFailed, "Build->RunCC.CCFailed"},
		{"the C cannot be kept", Options{Dir: testdata + "app", Output: bin, Backend: BackendC, Keep: filepath.Join(file, "sub")}, TagCWriteFailed, "Build->writeParts->writeC.CWriteFailed"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.opts.Backend == BackendNative {
				nativeOnly(t)
			}
			res, err := Build(tt.opts)
			meta := wantError(t, err, tt.wantTag, tt.wantRoute)
			if res == nil {
				t.Errorf("no result next to the error")
			}
			if output, _ := meta["output"].(string); tt.wantTag == TagCCFailed && !strings.Contains(output, "this compiler refuses everything") {
				t.Errorf("the output of the C compiler is not in the metadata: %v", meta)
			}
		})
	}

	t.Run("a long output of the C compiler is cut", func(t *testing.T) {
		_, err := Build(Options{Dir: testdata + "app", Output: bin, CC: loud})
		meta := wantError(t, err, TagCCFailed, "Build->RunCC.CCFailed")
		output, _ := meta["output"].(string)
		if len(output) != maxCCOutput+len("\n[cut]") || !strings.HasSuffix(output, "\n[cut]") {
			t.Errorf("the output has %d bytes and ends with %q", len(output), output[len(output)-10:])
		}
	})

	t.Run("no work directory", func(t *testing.T) {
		t.Setenv("TMPDIR", filepath.Join(work, "no-such-tmp"))
		_, err := Build(Options{Dir: testdata + "app", Output: bin, Backend: BackendC})
		wantError(t, err, TagWorkDirFailed, "Build.WorkDirFailed")
	})
}

// TestNativeStartsNothing builds a program with the native backend while no
// program can be found: it needs no C compiler, no assembler and no linker.
func TestNativeStartsNothing(t *testing.T) {
	nativeOnly(t)
	timeout, err := exec.LookPath("timeout")
	if err != nil && hosttest.RunsLinuxAMD64() {
		t.Skip("there is no program timeout to run the result under")
	}
	t.Setenv("PATH", "")
	t.Setenv("CC", "")
	work := t.TempDir()
	// The second one has threads, the third one files.
	for _, name := range []string{"3.4-hello", "15.1-many", "11.27-words"} {
		want, err := os.ReadFile("../../testdata/run/" + name + "/want.txt")
		if err != nil {
			t.Fatal(err)
		}
		bin := filepath.Join(work, name)
		res, err := Build(Options{Dir: "../../testdata/run/" + name, Output: bin, Backend: BackendNative, Keep: filepath.Join(work, "kept")})
		if err != nil || res.Diags.Len() > 0 {
			t.Fatalf("%s: %v", name, err)
		}
		if hosttest.RunsLinuxAMD64() {
			cmd := exec.Command(timeout, "-k", "5", "30", bin)
			cmd.Env = []string{"VAREMARA_PRINT_FD=1"}
			out, err := cmd.Output()
			if err != nil || string(out) != string(want) {
				t.Errorf("%s: %v, output %q, want %q", name, err, out, want)
			}
		}
		symbols, err := os.ReadFile(filepath.Join(work, "kept", "symbols.txt"))
		if err != nil || !strings.Contains(string(symbols), " .text   main_main\n") || !strings.Contains(string(symbols), " .text   _start\n") {
			t.Errorf("%s: the list of symbols lacks main_main or _start (%v)", name, err)
		}
	}
	hosttest.LinuxAMD64(t, "the program, which was built and not run,")
}

// covers c: VR-1537
func TestCCFlags(t *testing.T) {
	// The five before the last: no memory is nil, also for a block that
	// nothing uses (SPEC §11.4, §16.5). The last: threads (SPEC §12).
	base := "-std=c11 -Wall -Wextra -Werror -Wno-overflow -Wno-type-limits -Wno-tautological-compare -fwrapv -fno-strict-aliasing -ffp-contract=off -fno-math-errno" +
		" -fno-builtin-malloc -fno-builtin-calloc -fno-builtin-realloc -fno-builtin-aligned_alloc -fno-builtin-free" +
		" -pthread"
	// Every build with the optimizer: floats raise nothing (gcc 16.2 is wrong
	// about a NaN without the flag), where the compiler knows the flag.
	quiet := func(cc string) string {
		if takesFlag(Compiler{Path: cc}, noTrappingMath) {
			return " " + noTrappingMath
		}
		return ""
	}
	tests := []struct {
		mode string
		want string
	}{
		{ModePlain, base + " -O0 -g"},
		{"", base + " -O0 -g"},
		{ModeThreads, base + quiet("gcc") + " -O1 -g1 -fsanitize=thread -fno-omit-frame-pointer"},
	}
	for _, tt := range tests {
		if got := strings.Join(CCFlags("gcc", tt.mode), " "); got != tt.want {
			t.Errorf("CCFlags(%q) = %q, want %q", tt.mode, got, tt.want)
		}
	}
	// The C of -strict-c wraps around by itself, and says every conversion
	// (SPEC §22.11, SC-2 and SC-7), every function has a prototype (SC-9), and
	// nothing but C11 is there (SC-1). The warnings of E-19 are off: more of
	// them with the optimizer.
	strict := "-std=c11 -pedantic-errors -Wall -Wextra -Werror -Wconversion -Wsign-conversion -Wmissing-prototypes" +
		" -fno-strict-aliasing -ffp-contract=off -fno-builtin -pthread -fno-finite-loops" +
		" -Wno-unknown-warning-option -Wno-infinite-recursion -Wno-dangling-pointer -Wno-type-limits -Wno-tautological-compare"
	if got := strings.Join(ccFlags(Compiler{Path: "gcc"}, ModePlain, true, true), " "); got != strict+" -O0 -g" {
		t.Errorf("the flags of -strict-c = %q", got)
	}
	strict += " -Wno-stringop-overflow -Wno-stringop-overread -Wno-array-bounds -Wno-nonnull -Wno-return-local-addr -Wno-return-stack-address"
	if got := strings.Join(ccFlags(Compiler{Path: "clang"}, ModeRelease, false, true), " "); got != strict+quiet("clang")+" -O2" {
		t.Errorf("the flags of a release with -strict-c = %q", got)
	}
	// gcc leaves a function with one caller where it is.
	if got := strings.Join(ccFlags(Compiler{Path: "gcc"}, ModeSanitize, false, true), " "); takesFlag(Compiler{Path: "gcc"}, noSingleCallers) && !strings.HasPrefix(got, strict+" -fno-inline-functions-called-once"+quiet("gcc")+" -O1 ") {
		t.Errorf("the flags of the sanitizers with -strict-c = %q", got)
	}
	// A release: without the CRC loops of gcc, where the compiler has them.
	for _, cc := range []string{"gcc", "clang"} {
		got := strings.Join(CCFlags(cc, ModeRelease), " ")
		want := base + quiet(cc) + " -O2"
		if got != want && (cc != "gcc" || got != want+" -fno-optimize-crc") {
			t.Errorf("CCFlags(%s, release) = %q", cc, got)
		}
	}
	if got := strings.Join(CCFlags("no-such-c-compiler", ModeRelease), " "); got != base+" -O2" {
		t.Errorf("CCFlags of a compiler that is not there = %q", got)
	}
	// The sanitizers: a finding ends the program, with a report where
	// the compiler has the library for it and with a trap where not.
	for _, cc := range []string{"gcc", "clang"} {
		got := strings.Join(CCFlags(cc, ModeSanitize), " ")
		want := base + quiet(cc) + " -O1 -g1 -fsanitize=address,undefined -fno-omit-frame-pointer -fno-sanitize-recover=all"
		if got != want && got != want+" -fsanitize-trap=undefined" {
			t.Errorf("CCFlags(%s, sanitize) = %q", cc, got)
		}
	}
	// A compiler that cannot be run is not guessed about.
	if got := strings.Join(CCFlags("no-such-c-compiler", ModeSanitize), " "); !strings.HasSuffix(got, "-fsanitize-trap=undefined") {
		t.Errorf("CCFlags of a compiler that is not there = %q", got)
	}
}

// TestLoadProgram checks the packages of a program: the package runtime
// is loaded though nothing imports it, and comes first with what it
// imports; the package unsafe is known to the compiler and is no package
// of the list.
func TestLoadProgram(t *testing.T) {
	lib := fstest.MapFS{
		"runtime/runtime.vare":          {Data: []byte("package runtime\n\nimport (\n\t\"runtime/internal/sys\"\n\t\"unsafe\"\n)\n\nvar word = sys.Word + int(unsafe.Sizeof(int8(0)))\n")},
		"runtime/internal/sys/sys.vare": {Data: []byte("package sys\n\nconst Word = 8\n")},
		"text/text.vare":                {Data: []byte("package text\n\nimport \"unsafe\"\n\nconst Width = unsafe.Sizeof(int32(0))\n")},
	}
	dir := t.TempDir()
	write(t, dir, "main.vare", "package main\n\nimport (\n\t\"text\"\n\t\"unsafe\"\n)\n\nvar p unsafe.Pointer\n\nvar w = text.Width\n\nfunc main() {}\n")

	set := source.NewSet()
	var diags source.Diagnostics
	conf := &Config{Std: lib}
	pkgs, err := conf.LoadProgram(dir, set, &diags)
	if err != nil {
		t.Fatal(err)
	}
	if diags.Len() != 0 {
		t.Fatalf("diagnostics:\n%s", diagnostics(t, set, &diags))
	}
	var paths []string
	for _, p := range pkgs {
		paths = append(paths, p.Path)
		if p.Result == nil {
			t.Errorf("%s was not checked", p.Path)
		}
	}
	if got := strings.Join(paths, " "); got != "runtime/internal/sys runtime text main" {
		t.Errorf("packages in the order %q", got)
	}
	main := pkgs[len(pkgs)-1]
	if u := main.Imports["unsafe"]; u == nil || u.Result == nil || u.Result.Pkg != types.Unsafe || !u.Std {
		t.Errorf("the import of unsafe is %+v", u)
	}

	// Load, the check of a package alone, leaves the runtime out.
	set = source.NewSet()
	pkgs, err = conf.Load(dir, set, &diags)
	if err != nil || diags.Len() != 0 {
		t.Fatalf("err %v, %d diagnostics", err, diags.Len())
	}
	if len(pkgs) != 2 || pkgs[0].Path != "text" {
		t.Errorf("Load gives %d packages, the first %s", len(pkgs), pkgs[0].Path)
	}

	// A program that imports the runtime itself has it once.
	write(t, dir, "main.vare", "package main\n\nimport _ \"runtime\"\n\nfunc main() {}\n")
	set = source.NewSet()
	pkgs, err = conf.LoadProgram(dir, set, &diags)
	if err != nil || diags.Len() != 0 {
		t.Fatalf("err %v, diagnostics:\n%s", err, diagnostics(t, set, &diags))
	}
	if len(pkgs) != 3 || pkgs[1].Path != "runtime" {
		t.Errorf("LoadProgram gives %d packages", len(pkgs))
	}

	// A standard library without the package runtime builds nothing.
	_, err = (&Config{Std: fstest.MapFS{}}).LoadProgram(dir, source.NewSet(), &diags)
	meta := wantError(t, err, TagRuntimeNotFound, "Config.LoadProgram->Config.load.RuntimeNotFound")
	if meta["package"] != "runtime" {
		t.Errorf("metadata = %v", meta)
	}

	// A mistake in the runtime is a diagnostic like any other.
	lib["runtime/runtime.vare"] = &fstest.MapFile{Data: []byte("package runtime\n\nvar = 1\n")}
	set = source.NewSet()
	var broken source.Diagnostics
	if _, err = conf.LoadProgram(dir, set, &broken); err != nil {
		t.Fatal(err)
	}
	if got, want := diagnostics(t, set, &broken), "std/runtime/runtime.vare:3:5: expected 'IDENT', found '='\n"; got != want {
		t.Errorf("diagnostics:\n%swant:\n%s", got, want)
	}
}

// TestRuntime checks the runtime that the compiler carries: it has no
// mistake, in every layer that exists, and it is what Build puts under a
// program.
func TestRuntime(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "main.vare", "package main\n\nfunc main() {}\n")
	set := source.NewSet()
	var diags source.Diagnostics
	pkgs, err := (&Config{}).LoadProgram(dir, set, &diags)
	if err != nil {
		t.Fatal(err)
	}
	if diags.Len() != 0 {
		t.Fatalf("the runtime has diagnostics:\n%s", diagnostics(t, set, &diags))
	}
	if len(pkgs) != 2 || pkgs[0].Path != "runtime" || !pkgs[0].Std {
		t.Fatalf("the packages of an empty program: %d, the first %s", len(pkgs), pkgs[0].Path)
	}
	scope := pkgs[0].Result.Pkg.Scope()
	for _, name := range []string{"rt0", "runMain", "panicCheck", "panicMessage", "printString", "printInt", "printUint", "printBool", "printPointer", "printSpace", "printNewline", "stringEqual", "stringCompare", "memmove", "osWrite", "osExit"} {
		if _, ok := scope.Lookup(name).(*types.Func); !ok {
			t.Errorf("the runtime has no function %s", name)
		}
	}
}
