package build

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"
)

// fakeCompiler writes a file to stand for the compiler and returns its path
// and the SHA-256 of its bytes.
func fakeCompiler(t *testing.T, content string) (string, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "varemara")
	if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte(content))
	return path, hex.EncodeToString(sum[:])
}

// A small module of tools: a program that works, one with a mistake, and the
// vare.mod that the builder needs.
var toolFiles = fstest.MapFS{
	"vare.mod":                  {Data: []byte("module tools\n")},
	"hello/main.vare":           {Data: []byte("package main\n\nfunc main() {\n\tprintln(\"hello\")\n}\n")},
	"internal/broken/main.vare": {Data: []byte("package main\n\nfunc main() {\n\tundefined()\n}\n")},
}

func TestCompilerHash(t *testing.T) {
	path, want := fakeCompiler(t, "not a compiler, but a file")
	got, err := CompilerHash(path)
	if err != nil || got != want {
		t.Errorf("CompilerHash = %q, %v; want %q", got, err, want)
	}
	// The second call has the hash of the first, also when the file changed.
	if err := os.WriteFile(path, []byte("another"), 0o755); err != nil {
		t.Fatal(err)
	}
	if again, err := CompilerHash(path); err != nil || again != want {
		t.Errorf("the second CompilerHash = %q, %v; want %q again", again, err, want)
	}

	_, err = CompilerHash(filepath.Join(t.TempDir(), "none"))
	wantError(t, err, TagCompilerUnreadable, "CompilerHash.CompilerUnreadable")
	_, err = CompilerHash(t.TempDir()) // a directory cannot be read as a file
	wantError(t, err, TagCompilerUnreadable, "CompilerHash.CompilerUnreadable")
}

func TestNewToolHost(t *testing.T) {
	path, hash := fakeCompiler(t, "a compiler")
	cache := t.TempDir()
	h, err := NewToolHost(path, cache)
	if err != nil {
		t.Fatal(err)
	}
	if h.Compiler != path || h.Hash != hash {
		t.Errorf("host = %q, %q; want %q, %q", h.Compiler, h.Hash, path, hash)
	}

	_, err = NewToolHost(path, "")
	wantError(t, err, TagToolCacheNotFound, "NewToolHost.ToolCacheNotFound")
	_, err = NewToolHost(filepath.Join(t.TempDir(), "none"), cache)
	wantError(t, err, TagCompilerUnreadable, "NewToolHost->CompilerHash.CompilerUnreadable")
}

// TestToolEnv: a tool gets the path of the compiler and the directory of the library next to what the process has; without the library, only the compiler.
// covers: VR-2245
func TestToolEnv(t *testing.T) {
	t.Setenv("VAREMARA_TEST_KEEP", "yes")
	h := &ToolHost{Compiler: "/path/to/varemara"}
	env := strings.Join(h.Env("/cache/std"), "\n")
	for _, want := range []string{"VAREMARA=/path/to/varemara", "VAREMARA_STD=/cache/std", "VAREMARA_TEST_KEEP=yes"} {
		if !strings.Contains("\n"+env+"\n", "\n"+want+"\n") {
			t.Errorf("the environment has no %s", want)
		}
	}
	if without := strings.Join(h.Env(""), "\n"); strings.Contains(without, EnvStd+"=") {
		t.Errorf("an environment without a library has %s", EnvStd)
	}
}

// TestToolSource: the files are written once, whole, for each compiler, and the
// directory of another compiler is another one. Several callers at the same time all find a whole directory.
// covers: VR-2242 VR-2243
func TestToolSource(t *testing.T) {
	cache := t.TempDir()
	a, _ := fakeCompiler(t, "compiler a")
	b, _ := fakeCompiler(t, "compiler b")
	ha, err := NewToolHost(a, cache)
	if err != nil {
		t.Fatal(err)
	}
	ha.ToolFiles = toolFiles
	hb, err := NewToolHost(b, cache)
	if err != nil {
		t.Fatal(err)
	}
	hb.ToolFiles = toolFiles

	var wg sync.WaitGroup
	dirs := make([]string, 6)
	errs := make([]error, len(dirs))
	for i := range dirs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			dirs[i], errs[i] = ha.Source()
		}()
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil || dirs[i] != dirs[0] {
			t.Fatalf("caller %d: %q, %v; the first has %q", i, dirs[i], err, dirs[0])
		}
	}
	for name, data := range map[string]string{"vare.mod": "module tools\n", "hello/main.vare": string(toolFiles["hello/main.vare"].Data)} {
		got, err := os.ReadFile(filepath.Join(dirs[0], filepath.FromSlash(name)))
		if err != nil || string(got) != data {
			t.Errorf("%s: %q, %v", name, got, err)
		}
	}
	if left, _ := filepath.Glob(filepath.Join(filepath.Dir(dirs[0]), "new-*")); len(left) != 0 {
		t.Errorf("directories left over: %v", left)
	}
	// The file that is there is not written again.
	marker := filepath.Join(dirs[0], "marker")
	if err := os.WriteFile(marker, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if again, err := ha.Source(); err != nil || again != dirs[0] {
		t.Fatalf("Source again: %q, %v", again, err)
	}
	if _, err := os.Stat(marker); err != nil {
		t.Errorf("the directory was written again: %v", err)
	}
	other, err := hb.Source()
	if err != nil || other == dirs[0] || filepath.Base(filepath.Dir(other)) == filepath.Base(filepath.Dir(dirs[0])) {
		t.Errorf("another compiler has the directory %q (the first: %q), %v", other, dirs[0], err)
	}
}

// TestToolStd: the library is written as it is carried: a package is a
// directory of source files.
func TestToolStd(t *testing.T) {
	path, _ := fakeCompiler(t, "compiler")
	h, err := NewToolHost(path, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	dir, err := h.Std()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"fmt/print.vare", "vare/scanner/lexer.vare", "runtime"} {
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(name))); err != nil {
			t.Errorf("the library has no %s: %v", name, err)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "fmt", "print_test.vare")); err == nil {
		t.Errorf("the library has a test file")
	}
}

func TestToolWriteFailed(t *testing.T) {
	path, _ := fakeCompiler(t, "compiler")
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	h, err := NewToolHost(path, file) // no directory can be made below a file
	if err != nil {
		t.Fatal(err)
	}
	h.ToolFiles = toolFiles
	_, err = h.Source()
	wantError(t, err, TagToolSourceWriteFailed, "ToolHost.Source->ToolHost.write.ToolSourceWriteFailed")
	_, err = h.Std()
	wantError(t, err, TagToolSourceWriteFailed, "ToolHost.Std->ToolHost.write.ToolSourceWriteFailed")
	_, _, err = h.Build("hello")
	wantError(t, err, TagToolSourceWriteFailed, "ToolHost.Build->ToolHost.Source->ToolHost.write.ToolSourceWriteFailed")
}

// TestToolBuild: the first call builds, the next one finds the program, a
// package that is not there is an error, and a mistake in a tool is an error with its diagnostics.
// covers: VR-2238 VR-2239
func TestToolBuild(t *testing.T) {
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("the native backend writes programs for linux/amd64")
	}
	path, _ := fakeCompiler(t, "compiler")
	h, err := NewToolHost(path, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	h.ToolFiles = toolFiles

	first, built, err := h.Build("hello")
	if err != nil || !built {
		t.Fatalf("first Build: %q, built %v, %v", first, built, err)
	}
	if info, err := os.Stat(first); err != nil || info.Mode().Perm()&0o100 == 0 {
		t.Fatalf("the program %s: %v, %v", first, info, err)
	}
	second, built, err := h.Build("hello")
	if err != nil || built || second != first {
		t.Errorf("second Build: %q, built %v, %v; want %q, cached", second, built, err, first)
	}
	if left, _ := filepath.Glob(filepath.Join(filepath.Dir(first), "new-*")); len(left) != 0 {
		t.Errorf("directories left over: %v", left)
	}

	_, _, err = h.Build("nothing")
	wantError(t, err, TagToolNotFound, "ToolHost.Build.ToolNotFound")
	_, _, err = h.Build("../escape")
	wantError(t, err, TagToolNotFound, "ToolHost.Build.ToolNotFound")
	_, _, err = h.Build("")
	wantError(t, err, TagToolNotFound, "ToolHost.Build.ToolNotFound")

	_, _, err = h.Build("internal/broken")
	meta := wantError(t, err, TagToolBuildFailed, "ToolHost.Build.ToolBuildFailed")
	if text, _ := meta["diagnostics"].(string); !strings.Contains(text, "main.vare:4:2: undefined: undefined") {
		t.Errorf("the diagnostics are %q", text)
	}
	// What failed leaves no program.
	if _, _, err := h.Build("internal/broken"); err == nil {
		t.Errorf("the second build of a tool with a mistake gave a program")
	}
}

// covers: VR-1368 VR-2235
func TestToolPackage(t *testing.T) {
	h := &ToolHost{ToolFiles: toolFiles}
	for pkg, want := range map[string]bool{"hello": true, "internal/broken": true, "internal": true, "vare.mod": false, "nothing": false, "": false, "../x": false, "hello/main.vare": false} {
		if got := h.Has(pkg); got != want {
			t.Errorf("Has(%q) = %v, want %v", pkg, got, want)
		}
	}
	// The compiler carries the tools written so far (fmt of step 42.4, vet of step 42.9, doc of step 42.10,
	// prof of step 43.4, lsp of step 45.2, play of step 45.6) and no package that is not there.
	tests := []struct {
		pkg  string
		want bool
	}{
		{"internal/dump", true}, {"fmt", true}, {"vet", true}, {"doc", true}, {"prof", true}, {"lsp", true}, {"play", true},
		{"nosuch", false}, {"play/page", false},
	}
	for _, tt := range tests {
		if got := ToolPackage(tt.pkg); got != tt.want {
			t.Errorf("ToolPackage(%q) = %v, want %v", tt.pkg, got, tt.want)
		}
	}
}

// TestToolSweep: a directory "new-..." that a call left in the cache of the
// tools, because a signal ended the compiler before the call could rename or
// remove it, is removed by the next call that writes there, once it is older
// than an hour; a younger one may be that of a call at work and stays.
// covers: VR-3191
func TestToolSweep(t *testing.T) {
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("the native backend writes programs for linux/amd64")
	}
	old := time.Now().Add(-2 * time.Hour)
	for _, tt := range []struct {
		name string
		dir  string // below the directory of the compiler in the cache
		call func(h *ToolHost) error
	}{
		{"the program of a tool", "bin", func(h *ToolHost) error { _, _, err := h.Build("hello"); return err }},
		{"the files of the tools", "", func(h *ToolHost) error { _, err := h.Source(); return err }},
		{"the files of the library", "", func(h *ToolHost) error { _, err := h.Std(); return err }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			path, _ := fakeCompiler(t, "compiler")
			h, err := NewToolHost(path, t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			h.ToolFiles, h.StdFiles = toolFiles, toolFiles
			dir := filepath.Join(h.dir, tt.dir)
			left, young, other := filepath.Join(dir, "new-left"), filepath.Join(dir, "new-young"), filepath.Join(dir, "kept")
			for _, d := range []string{left, young, other} {
				if err := os.MkdirAll(d, 0o755); err != nil {
					t.Fatal(err)
				}
				write(t, d, "program", "half a program")
			}
			for _, d := range []string{left, other} {
				if err := os.Chtimes(d, old, old); err != nil {
					t.Fatal(err)
				}
			}
			if err := tt.call(h); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(left); !os.IsNotExist(err) {
				t.Errorf("the directory that was left two hours ago is still there (%v)", err)
			}
			for _, d := range []string{young, other} {
				if _, err := os.Stat(d); err != nil {
					t.Errorf("%s is gone: %v", filepath.Base(d), err)
				}
			}
		})
	}
}

// TestCleanCacheOfTools: "varemara dev cache clean" removes the files and the programs of the tools too, and a tool is built again after it.
// covers: VR-1468 VR-2248
func TestCleanCacheOfTools(t *testing.T) {
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("the native backend writes programs for linux/amd64")
	}
	path, _ := fakeCompiler(t, "compiler")
	cache := t.TempDir()
	h, err := NewToolHost(path, cache)
	if err != nil {
		t.Fatal(err)
	}
	h.ToolFiles = toolFiles
	if _, built, err := h.Build("hello"); err != nil || !built {
		t.Fatalf("Build: built %v, %v", built, err)
	}
	if _, err := h.Std(); err != nil {
		t.Fatal(err)
	}
	if err := CleanCache(cache); err != nil {
		t.Fatal(err)
	}
	if left, err := os.ReadDir(cache); err != nil || len(left) != 0 {
		t.Errorf("the cache has %v after the clean (%v)", left, err)
	}
	if _, built, err := h.Build("hello"); err != nil || !built {
		t.Errorf("Build after the clean: built %v, %v", built, err)
	}
}
