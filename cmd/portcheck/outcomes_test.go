package main

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/source"
)

const outcomesData = data + "outcomes/std"

// TestOutcomes runs "portcheck -outcomes" on small packages: one in order,
// one with one thing of every kind that is not, one that never grows and one without a PORT.md.
// covers: VR-1750
func TestOutcomes(t *testing.T) {
	tests := []struct {
		name string
		pkg  string
		want []string // the lines that are printed, in their order
	}{
		{"a package in order: what grows, what is listed, what only calls, a test file and what is not of the layer", "done", nil},
		{"one of each thing", "open", []string{
			// A function of the layer that is passed on as a value.
			"open.Conn.Close calls runtime.FileClose and grows nothing",
			// The first one that the body names.
			"open.Dial calls runtime.Socket and grows nothing",
			`open.Listen grows Listening and has no row for it in the table "Outcomes" of PORT.md`,
			`open.Accept has the row Refused in the table "Outcomes" of PORT.md and no grow statement of it`,
			`open.Now has a grow statement and a row in the table "Grows nothing" of PORT.md`,
		}},
		{"a package that never grows", "mem", []string{"mem.Free grows Freed, and the package mem never grows (SPEC §17.5)"}},
		{"a package without a PORT.md", "bare", []string{"bare.Open calls runtime.FileOpen and grows nothing"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run([]string{"-outcomes", "-std", outcomesData, tt.pkg}, &stdout, &stderr)
			wantCode, want := exitOK, ""
			if len(tt.want) > 0 {
				wantCode, want = exitFindings, strings.Join(tt.want, "\n")+"\n"
			}
			if code != wantCode || stderr.Len() != 0 {
				t.Fatalf("exit code %d, want %d; stderr:\n%s", code, wantCode, stderr.String())
			}
			if stdout.String() != want {
				t.Errorf("output:\n%swant:\n%s", stdout.String(), want)
			}
		})
	}
}

// TestLayerFile: the files of the runtime that are of the layer to the
// system, by their names.
func TestLayerFile(t *testing.T) {
	for file, want := range map[string]bool{
		"file_hosted.vare": true, "os_libc.vare": true, "call_sys.vare": true, "os_linux.vare": true,
		"time_windows.vare": true, "sys_linux_arm64.vare": true,
		"string.vare": false, "linux.vare": false, "mem_freestanding.vare": false, "hosted.vare": false,
	} {
		if got := layerFile(file); got != want {
			t.Errorf("layerFile(%q) = %v, want %v", file, got, want)
		}
	}
}

// TestOutcomesErrors checks the errors that "portcheck -outcomes" can end
// with, by their routes.
func TestOutcomesErrors(t *testing.T) {
	const layer = "package runtime\n\nfunc FileOpen() {}\n"
	// tree makes a std with the files given.
	tree := func(files map[string]string) string {
		dir := t.TempDir()
		for name, text := range files {
			path := filepath.Join(dir, filepath.FromSlash(name))
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		return dir
	}
	noRuntime := tree(map[string]string{"fake/fake.vare": "package fake\n"})
	onlyRuntime := tree(map[string]string{"runtime/a_hosted.vare": layer})
	empty := tree(map[string]string{"runtime/a_hosted.vare": layer, "fake/PORT.md": "# fake\n"})
	broken := tree(map[string]string{"runtime/a_hosted.vare": layer, "fake/fake.vare": "package fake\n\nfunc Open( {\n"})
	brokenRuntime := tree(map[string]string{"runtime/a_hosted.vare": "package runtime\n\nfunc Open( {\n", "fake/fake.vare": "package fake\n"})
	portDir := tree(map[string]string{"runtime/a_hosted.vare": layer, "fake/fake.vare": "package fake\n", "fake/PORT.md/x": ""})
	dangling := tree(map[string]string{"runtime/a_hosted.vare": layer, "fake/fake.vare": "package fake\n"})
	if err := os.Symlink(filepath.Join(dangling, "nothing"), filepath.Join(dangling, "fake", "gone.vare")); err != nil {
		t.Fatal(err)
	}

	of := func(std, pkg string) []string { return []string{"-outcomes", "-std", std, pkg} }
	tests := []struct {
		name      string
		args      []string
		stdout    interface{ Write([]byte) (int, error) }
		wantTag   string
		wantRoute string
	}{
		{"-count with -outcomes", []string{"-outcomes", "-count", "-std", outcomesData, "done"}, &bytes.Buffer{}, tagUsage, "check.PortcheckUsage"},
		{"no runtime", of(noRuntime, "fake"), &bytes.Buffer{}, tagPackageReadFailed, "check->checkOutcomes->parseDir.PackageReadFailed"},
		{"no such package", of(onlyRuntime, "fake"), &bytes.Buffer{}, tagPackageReadFailed, "check->checkOutcomes->parseDir.PackageReadFailed"},
		{"a package without a file", of(empty, "fake"), &bytes.Buffer{}, tagPackageReadFailed, "check->checkOutcomes.PackageReadFailed"},
		{"a package with a syntax error", of(broken, "fake"), &bytes.Buffer{}, tagPackageHasMistakes, "check->checkOutcomes->parseDir.PackageHasMistakes"},
		{"a runtime with a syntax error", of(brokenRuntime, "fake"), &bytes.Buffer{}, tagPackageHasMistakes, "check->checkOutcomes->parseDir.PackageHasMistakes"},
		{"a file that cannot be read", of(dangling, "fake"), &bytes.Buffer{}, source.TagSourceReadFailed, "check->checkOutcomes->parseDir->ReadFile."},
		{"a PORT.md that cannot be read", of(portDir, "fake"), &bytes.Buffer{}, tagPortFileReadFailed, "check->checkOutcomes.PortFileReadFailed"},
		{"the findings cannot be written", of(outcomesData, "open"), failingWriter{}, tagOutputWriteFailed, "check->checkOutcomes.OutputWriteFailed"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stderr bytes.Buffer
			code, err := check(tt.args, tt.stdout, &stderr)
			if code != exitError {
				t.Errorf("exit code = %d, want %d", code, exitError)
			}
			appErr, isApp := errors.FromError(err)
			if !isApp {
				t.Fatalf("expected *errors.Error, got %T: %v", err, err)
			}
			if appErr.Tag != tt.wantTag {
				t.Errorf("tag = %q, want %q", appErr.Tag, tt.wantTag)
			}
			if !appErr.HasRoute(tt.wantRoute) {
				t.Errorf("unexpected failure path: %s", appErr.Route())
			}
		})
	}
}

// TestNeverGrow: no file of a package that the tree of the outcomes stands on
// has a grow statement (SPEC §17.5): a leaf takes memory and a lock, and an
// allocator or a lock that grew one would call itself. A package in a
// directory below one of them is another package, but for sync/atomic. A test of such a package may grow.
// covers: VR-1752
func TestNeverGrow(t *testing.T) {
	std := filepath.Join("..", "..", "std")
	for _, pkg := range neverGrow {
		t.Run(pkg, func(t *testing.T) {
			files, err := parseDir(filepath.Join(std, filepath.FromSlash(pkg)), func(string) bool { return true }, os.Stderr)
			if err != nil {
				t.Fatal(err)
			}
			if len(files) == 0 {
				t.Fatal("no file of Varemara")
			}
			for _, f := range functions(files, nil) {
				if len(f.outcomes) > 0 {
					t.Errorf("%s.%s grows %s", pkg, f.name, strings.Join(f.outcomes, ", "))
				}
			}
			// Also outside the body of a declared function: in the value of
			// a variable of the package.
			for _, file := range files {
				ast.Inspect(file, func(n ast.Node) bool {
					if _, ok := n.(*ast.GrowStmt); ok {
						t.Errorf("%s has a grow statement", pkg)
					}
					return true
				})
			}
		})
	}
	// A new directory under one of them is looked at here: is it a package of
	// its own, or one that never grows?
	t.Run("the directories below", func(t *testing.T) {
		below := map[string]bool{"sync/atomic": true, "destiny/cmd": true, "testing/fstest": true, "testing/fuzzhost": true, "testing/quick": true, "testing/simdtest": true, "testing/slogtest": true, "runtime/pprof": true}
		for _, pkg := range neverGrow {
			entries, err := fs.ReadDir(os.DirFS(std), pkg)
			if err != nil {
				t.Fatal(err)
			}
			for _, e := range entries {
				if e.IsDir() && e.Name() != "testdata" && !below[pkg+"/"+e.Name()] {
					t.Errorf("%s/%s: add it to neverGrow or to the list of this test", pkg, e.Name())
				}
			}
		}
	})
}

// TestOutcomesInOrder runs "portcheck -outcomes" on the packages of the
// standard library that are in order: it prints nothing for any of them. A
// step that brings a package in order adds it here; step 26.9 asks every
// package of std/README.md.
func TestOutcomesInOrder(t *testing.T) {
	std := filepath.Join("..", "..", "std")
	for _, pkg := range []string{
		"runtime",
		"runtime/pprof",
		"mem",
		"sync",
		"sync/atomic",
		"destiny",
		"testing",
		"unsafe",
		"strings",
		"bytes",
		"encoding/json",
		"os",
		"thread",
		"io/async",
		"internal/netfd",
		"os/exec",
		"time",
		"net",
		"crypto/tls",
		"crypto/x509",
		"net/http",
		"net/http/httptest",
		"net/http/httputil",
	} {
		t.Run(pkg, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run([]string{"-outcomes", "-std", std, pkg}, &stdout, &stderr)
			if code != exitOK || stdout.Len() != 0 || stderr.Len() != 0 {
				t.Errorf("exit code %d\n%s%s", code, stdout.String(), stderr.String())
			}
		})
	}
}
