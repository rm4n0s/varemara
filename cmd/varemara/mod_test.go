package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/build"
	modpkg "github.com/rm4n0s/varemara/internal/mod"
	"github.com/rm4n0s/varemara/internal/testutil"
)

// The modules of a program (SPEC §25.7, step 44.1), through the commands: a
// program of three modules in a temporary directory of modules (the cache directory
// of the user, which XDG_CACHE_HOME names) builds and runs; with one changed file
// it fails with both hashes; with one directory missing it fails with the command
// to run. "varemara dev modgraph" prints the list that the tools read.

type modWorld struct {
	app, mods string
}

func putFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func newModWorld(t *testing.T) *modWorld {
	t.Helper()
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	w := &modWorld{app: filepath.Join(t.TempDir(), "app"), mods: filepath.Join(cache, "varemara", "mod")}
	putFiles(t, w.app, map[string]string{
		"vare.mod":  "module example.org/app\n\nrequire (\n\texample.org/a v1.0.0\n\texample.org/b v1.1.0\n)\n",
		"main.vare": "package main\n\nimport (\n\t\"fmt\"\n\n\t\"example.org/a/pkg\"\n)\n\nfunc main() {\n\tfmt.Println(pkg.Name())\n}\n",
	})
	putFiles(t, modpkg.ModuleDir(w.mods, "example.org/a", "v1.0.0"), map[string]string{
		"vare.mod":   "module example.org/a\nrequire example.org/b v1.2.0\n",
		"pkg/a.vare": "package pkg\n\nimport \"example.org/b/lower\"\n\nfunc Name() string { return lower.Name() }\n",
	})
	for _, v := range []string{"v1.1.0", "v1.2.0"} {
		putFiles(t, modpkg.ModuleDir(w.mods, "example.org/b", v), map[string]string{
			"vare.mod":     "module example.org/b\n",
			"lower/b.vare": "package lower\n\nfunc Name() string { return \"b " + v + "\" }\n",
		})
	}
	w.writeSum(t, "example.org/a@v1.0.0", "example.org/b@v1.2.0")
	return w
}

func (w *modWorld) writeSum(t *testing.T, modules ...string) {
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
	putFiles(t, w.app, map[string]string{modpkg.SumFileName: string(sum.Format())})
}

// covers: VR-2420
func TestModulesBuildAndRun(t *testing.T) {
	for _, b := range profileBackends {
		t.Run(b.name, func(t *testing.T) {
			needCC(t, b.args)
			w := newModWorld(t)
			args := append(append([]string{"run"}, b.args...), w.app)
			needRun(t, args)
			code, stdout, stderr := runCommand(args...)
			if code != exitOK || stdout != "b v1.2.0\n" || stderr != "" {
				t.Fatalf("exit %d, stdout %q, stderr %q", code, stdout, stderr)
			}
		})
	}
}

// The same program built, then a file of a module changes: the program is not built again from the cache, and the error has both hashes.
// covers: VR-2423
func TestModulesChangedFile(t *testing.T) {
	// The program is run where the native backend writes programs for the
	// machine; elsewhere it is built through C, which checks the module too.
	args := []string{"run", "-backend", "native"}
	if !testutil.Native() {
		openCC(t)
		args = []string{"build", "-o", filepath.Join(t.TempDir(), "x")}
	}
	w := newModWorld(t)
	good := func(want string) {
		t.Helper()
		if args[0] == "build" {
			want = ""
		}
		if code, stdout, stderr := runCommand(append(args, w.app)...); code != exitOK || stdout != want {
			t.Fatalf("exit %d, stdout %q, stderr %q", code, stdout, stderr)
		}
	}
	good("b v1.2.0\n")
	dir := modpkg.ModuleDir(w.mods, "example.org/b", "v1.2.0")
	want, _ := modpkg.HashDir(dir)
	putFiles(t, dir, map[string]string{"lower/b.vare": "package lower\n\nfunc Name() string { return \"changed\" }\n"})
	got, _ := modpkg.HashDir(dir)
	var stdout, stderr bytes.Buffer
	code, err := dispatch(append(args, w.app), &stdout, &stderr)
	appErr, ok := errors.FromError(err)
	if code == exitOK || !ok || appErr.Tag != modpkg.TagHashMismatch || !appErr.HasRoute("Check.HashMismatch") ||
		!strings.Contains(appErr.Message, got) || !strings.Contains(appErr.Message, want) || stdout.Len() != 0 {
		t.Errorf("exit %d, %v, stdout %q", code, err, stdout.String())
	}
	// With the line of the new hash the program builds and runs.
	w.writeSum(t, "example.org/a@v1.0.0", "example.org/b@v1.2.0")
	good("changed\n")
}

// covers: VR-2435
func TestModulesMissingAndNotInSum(t *testing.T) {
	w := newModWorld(t)
	var stdout, stderr bytes.Buffer
	if err := os.RemoveAll(modpkg.ModuleDir(w.mods, "example.org/b", "v1.2.0")); err != nil {
		t.Fatal(err)
	}
	code, err := dispatch([]string{"build", "-o", filepath.Join(t.TempDir(), "x"), w.app}, &stdout, &stderr)
	appErr, ok := errors.FromError(err)
	if code == exitOK || !ok || appErr.Tag != modpkg.TagModuleNotOnMachine || !strings.Contains(appErr.Message, "module example.org/b v1.2.0 is not on this machine: run varemara mod download") {
		t.Errorf("exit %d, %v", code, err)
	}
	w = newModWorld(t)
	w.writeSum(t, "example.org/a@v1.0.0")
	code, err = dispatch([]string{"build", "-o", filepath.Join(t.TempDir(), "x"), w.app}, &stdout, &stderr)
	appErr, ok = errors.FromError(err)
	if code == exitOK || !ok || appErr.Tag != modpkg.TagModuleNotInSum || !strings.Contains(appErr.Message, "module example.org/b v1.2.0 is not in vare.sum: run varemara mod tidy") {
		t.Errorf("exit %d, %v", code, err)
	}
}

func TestDevModGraph(t *testing.T) {
	w := newModWorld(t)
	code, stdout, stderr := runCommand("dev", "modgraph", w.app)
	if code != exitOK || stderr != "" {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	var list []build.ModuleInfo
	if err := json.Unmarshal([]byte(stdout), &list); err != nil {
		t.Fatalf("%v: %s", err, stdout)
	}
	hashA, _ := modpkg.HashDir(modpkg.ModuleDir(w.mods, "example.org/a", "v1.0.0"))
	hashB, _ := modpkg.HashDir(modpkg.ModuleDir(w.mods, "example.org/b", "v1.2.0"))
	want := []build.ModuleInfo{
		{Path: "example.org/app", Dir: w.app},
		{Path: "example.org/a", Version: "v1.0.0", Dir: modpkg.ModuleDir(w.mods, "example.org/a", "v1.0.0"), Hash: hashA},
		{Path: "example.org/b", Version: "v1.2.0", Dir: modpkg.ModuleDir(w.mods, "example.org/b", "v1.2.0"), Hash: hashB},
	}
	if len(list) != 3 || list[0] != want[0] || list[1] != want[1] || list[2] != want[2] {
		t.Errorf("modules:\n%+v\nwant\n%+v", list, want)
	}
	// All five fields are always there, for a tool in another language.
	var raw []map[string]any
	if err := json.Unmarshal([]byte(stdout), &raw); err != nil {
		t.Fatal(err)
	}
	for i, o := range raw {
		for _, key := range []string{"path", "version", "dir", "hash", "missing"} {
			if _, ok := o[key]; !ok || len(o) != 5 {
				t.Errorf("object %d has %v", i, o)
			}
		}
	}
	// A module that is not on the machine: missing, with no hash, no error.
	if err := os.RemoveAll(modpkg.ModuleDir(w.mods, "example.org/b", "v1.2.0")); err != nil {
		t.Fatal(err)
	}
	code, stdout, _ = runCommand("dev", "modgraph", w.app)
	list = nil
	if code != exitOK || json.Unmarshal([]byte(stdout), &list) != nil || len(list) != 3 || !list[2].Missing || list[2].Hash != "" || list[2].Dir == "" {
		t.Errorf("missing: exit %d, %s", code, stdout)
	}
	// The directory is the current one when none is given.
	t.Chdir(w.app)
	if code, out, _ := runCommand("dev", "modgraph"); code != exitOK || !strings.Contains(out, `"path": "example.org/app"`) {
		t.Errorf("no directory: exit %d, %s", code, out)
	}
	// A vare.mod that is wrong is a diagnostic.
	putFiles(t, w.app, map[string]string{"vare.mod": "module a\nfrob\n"})
	code, stdout, stderr = runCommand("dev", "modgraph", w.app)
	if code != exitDiagnostics || stdout != "" || !strings.Contains(stderr, "vare.mod:2:1: unknown directive frob") {
		t.Errorf("exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	// Too many words.
	if code, _, _ := runCommand("dev", "modgraph", "a", "b"); code != exitError {
		t.Errorf("exit %d for two directories", code)
	}
}

// TestModulesChangedRequire: a module that a line replace takes from a directory
// asks for another version of a third one. The program that the cache has was
// made with the first, and is not taken. The same holds for the vare.mod of a
// module that was not on the machine and now is.
// covers: VR-1465
func TestModulesChangedRequire(t *testing.T) {
	w := newModWorld(t)
	local := filepath.Join(filepath.Dir(w.app), "local")
	require := func(version string) {
		putFiles(t, local, map[string]string{"vare.mod": "module example.org/local\nrequire example.org/b " + version + "\n"})
	}
	require("v1.1.0")
	putFiles(t, w.app, map[string]string{
		"vare.mod":  "module example.org/app\nrequire example.org/local v0.0.0\nreplace example.org/local => ../local\n",
		"main.vare": "package main\n\nimport \"example.org/b/lower\"\n\nfunc main() {\n\tprintln(lower.Name())\n}\n",
	})
	w.writeSum(t, "example.org/b@v1.1.0", "example.org/b@v1.2.0")
	args := []string{"run", "-backend", hostBackend(), w.app}
	needCC(t, args)
	needRun(t, args)
	for _, version := range []string{"v1.1.0", "v1.1.0", "v1.2.0"} {
		require(version)
		if code, _, stderr := runCommand(args...); code != exitOK || stderr != "b "+version+"\n" {
			t.Errorf("with b %s: exit %d, stderr %q", version, code, stderr)
		}
	}
}
