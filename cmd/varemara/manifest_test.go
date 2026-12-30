package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/cpu"
	modpkg "github.com/rm4n0s/varemara/internal/mod"
	"github.com/rm4n0s/varemara/internal/testutil"
	"github.com/rm4n0s/varemara/std"
)

// brakeModule writes the module of the tests of the manifest into dir: a program
// of two packages, with a file of assembly in one of them.
func brakeModule(t *testing.T, dir string) {
	t.Helper()
	putFiles(t, dir, map[string]string{
		"vare.mod":                 "module example.org/brake\n",
		"cmd/brake/main.vare":      "package main\n\nimport \"example.org/brake/filter\"\n\nfunc main() {\n\tprintln(filter.Half(8) + one())\n\tlog()\n}\n",
		"cmd/brake/log.vare":       "package main\n\nfunc log() { println(\"log\") }\n",
		"cmd/brake/one.vare":       "package main\n\n//vare:extern one\nfunc one() int\n",
		"cmd/brake/one_amd64.s":    "\t.global one\none:\n\tmov eax, 1\n\tret\n",
		"cmd/brake/main_test.vare": "package main\n",
		"filter/filter.vare":       "package filter\n\n// Half is half of n.\nfunc Half(n int) int { return n / 2 }\n",
	})
}

// unitsModule writes a program that needs three modules into dir: one in the
// directory of modules of the user, one that a line replace takes from a
// directory beside the program, and one in its directory vendor. Its package main
// has a file of C, which includes a header of its directory and one of the
// system. It sets the cache directory of the user.
func unitsModule(t *testing.T, dir string) {
	t.Helper()
	cache := filepath.Join(filepath.Dir(dir), "cache")
	t.Setenv("XDG_CACHE_HOME", cache)
	units := modpkg.ModuleDir(filepath.Join(cache, "varemara", "mod"), "example.org/units", "v1.2.0")
	putFiles(t, units, map[string]string{"vare.mod": "module example.org/units\n", "text/log.vare": "package text\n\nfunc Log(n int32) { println(n) }\n"})
	bundled := filepath.Join(dir, "vendor", "example.org", "bundled")
	putFiles(t, bundled, map[string]string{"vare.mod": "module example.org/bundled\n", "b.vare": "package bundled\n\nconst B = 2\n"})
	putFiles(t, filepath.Join(filepath.Dir(dir), "local"), map[string]string{"vare.mod": "module example.org/local\n", "local.vare": "package local\n\nconst A = 1\n"})
	sum := modpkg.NewSum()
	for path, at := range map[string]string{"example.org/units": units, "example.org/bundled": bundled} {
		hash, err := modpkg.HashDir(at)
		if err != nil {
			t.Fatal(err)
		}
		sum.Add(path, map[string]string{"example.org/units": "v1.2.0", "example.org/bundled": "v0.3.0"}[path], hash)
	}
	putFiles(t, dir, map[string]string{
		"vare.sum":     string(sum.Format()),
		"vare.mod":     "module example.org/app\n\nrequire (\n\texample.org/units v1.2.0\n\texample.org/bundled v0.3.0\n\texample.org/local v0.0.0\n)\n\nreplace example.org/local => ../local\n",
		"main.vare":    "//vare:include \"twice.h\"\npackage main\n\nimport (\n\t\"example.org/bundled\"\n\t\"example.org/local\"\n\t\"example.org/units/text\"\n)\n\n//vare:extern twice\nfunc twice(n int32) int32\n\nfunc main() { text.Log(twice(bundled.B + local.A)) }\n",
		"twice.h":      "#include <stdint.h>\nint32_t twice(int32_t n);\n",
		"with blank.h": "#define TWO 2\n",
		"twice.c":      "#include \"twice.h\"\n#include \"with blank.h\"\n#include <stdlib.h>\nint32_t twice(int32_t n) { return TWO * n; }\n",
	})
}

// shownManifest checks what a golden file cannot have, and returns the manifest
// as the golden file has it: with HASH for every hash and for what names the
// compiler and the C compiler of this machine, and one entry for the files of the
// library.
func shownManifest(t *testing.T, text []byte) string {
	t.Helper()
	// The keys are sorted: as Go writes a map.
	var tree any
	if err := json.Unmarshal(text, &tree); err != nil {
		t.Fatal(err)
	}
	var sorted bytes.Buffer
	enc := json.NewEncoder(&sorted)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(tree); err != nil {
		t.Fatal(err)
	}
	if sorted.String() != string(text) {
		t.Errorf("the keys are not sorted:\n%s", text)
	}
	var m build.Manifest
	if err := json.Unmarshal(text, &m); err != nil {
		t.Fatal(err)
	}

	compiler, err := manifestCompiler()
	if err != nil {
		t.Fatal(err)
	}
	if m.Compiler != compiler {
		t.Errorf("the compiler is %v, want %v", m.Compiler, compiler)
	}
	m.Compiler = build.ManifestCompiler{Commit: "HASH", Go: "HASH", Library: "HASH", SHA256: "HASH", Version: "HASH"}
	for i, tool := range m.Tools {
		path, err := exec.LookPath(tool.Name)
		if err != nil {
			t.Fatal(err)
		}
		content, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if tool.Path != path || tool.SHA256 != sha(content) || !strings.Contains(tool.Version, tool.Name) {
			t.Errorf("the tool is %v, and %s has the hash %s", tool, path, sha(content))
		}
		m.Tools[i] = build.ManifestTool{Name: tool.Name, Path: "HASH", SHA256: "HASH", Version: "HASH"}
	}
	var own []build.ManifestFile
	library := 0
	for _, f := range m.Inputs {
		if name, ok := strings.CutPrefix(f.Path, "std:"); ok {
			content, err := fs.ReadFile(std.FS, name)
			if err != nil || f.SHA256 != sha(content) {
				t.Errorf("%s has not the hash of the file in the compiler (%v)", f.Path, err)
			}
			library++
			continue
		}
		own = append(own, f)
	}
	if library < 20 {
		t.Errorf("the manifest has %d files of the library", library)
	}
	m.Inputs = append(own, build.ManifestFile{Path: "std:...", SHA256: "HASH"})
	if len(m.Generated) > 0 {
		// Check every generated hash against the corresponding retained output.
		// Keep the module-specific paths in the snapshot, folding the library,
		// dependencies, headers and common runtime into one entry.
		kept := map[string]string{}
		var outputs []build.ManifestFile
		for _, o := range m.Outputs {
			if rel, ok := strings.CutPrefix(o.Path, "kept/"); ok {
				kept[rel] = o.SHA256
			} else {
				outputs = append(outputs, o)
			}
		}
		var shown []build.ManifestUnit
		prev := ""
		library := 0
		for _, u := range m.Generated {
			if prev >= u.Path || kept[u.Path] != u.SHA256 || u.SHA256 == "" || strings.HasSuffix(u.Path, ".c") != (len(u.Flags) > 0) {
				t.Fatalf("bad unit after %q: %+v", prev, u)
			}
			delete(kept, u.Path)
			prev = u.Path
			if strings.HasPrefix(u.Path, "std/") {
				library++
			}
			switch u.Path {
			case "foreign/main/twice.c", "main/main.c", "support/adapters/main/glue.c":
				u.Flags = []string{"FLAGS"}
				shown = append(shown, u)
				outputs = append(outputs, build.ManifestFile{Path: "kept/" + u.Path, SHA256: u.SHA256})
			}
		}
		if library < 20 || len(kept) != 0 {
			t.Errorf("%d standard units, unlisted outputs %v", library, kept)
		}
		m.Generated = append(shown, build.ManifestUnit{Path: "...", SHA256: "HASH"})
		m.Outputs = append(outputs, build.ManifestFile{Path: "kept/...", SHA256: "HASH"})
	}
	shown, err := m.Format()
	if err != nil {
		t.Fatal(err)
	}
	return regexp.MustCompile(`[0-9a-f]{64}`).ReplaceAllString(string(shown), "HASH")
}

func sha(content []byte) string {
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:])
}

// TestManifest: the manifest of a native program, and that of a program with
// modules and C that gcc builds, against their golden files; and every input, tool
// and output has the hash of its file.
// covers: VR-1404 VR-2103 VR-2426 VR-3269 VR-3270
func TestManifest(t *testing.T) {
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("the golden files are those of linux/amd64")
	}
	tests := []struct {
		name  string
		write func(*testing.T, string)
		cwd   string // from the directory of the module
		args  []string
		out   string
	}{
		{"native", brakeModule, ".", []string{"-manifest", "brake.json", "-no-simd", "-cpu", "avx2,bmi2", "./cmd/brake"}, "brake"},
		{"modules", unitsModule, "cmd", []string{"-manifest=../brake.json", "-timings", "-cc", "gcc", "-keep", "../kept", "-o", "../bin/app", ".."}, "bin/app"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if slices.Contains(tt.args, "gcc") {
				if _, err := exec.LookPath("gcc"); err != nil {
					t.Skip("gcc is not installed")
				}
			}
			golden, err := filepath.Abs(filepath.Join("testdata", "manifest", tt.name+".json"))
			if err != nil {
				t.Fatal(err)
			}
			dir := filepath.Join(t.TempDir(), "app")
			tt.write(t, dir)
			for _, sub := range []string{"cmd", "bin"} {
				if err := os.MkdirAll(filepath.Join(dir, sub), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			t.Chdir(filepath.Join(dir, tt.cwd))
			if code, _, stderr := runCommand(append([]string{"build"}, tt.args...)...); code != exitOK {
				t.Fatalf("exit code %d: %s", code, stderr)
			}
			text, err := os.ReadFile(filepath.Join(dir, "brake.json"))
			if err != nil {
				t.Fatal(err)
			}
			for _, private := range []string{filepath.Dir(dir), "/varemara-build-"} {
				if bytes.Contains(text, []byte(private)) {
					t.Errorf("the manifest has the text %q", private)
				}
			}
			var m build.Manifest
			if err := json.Unmarshal(text, &m); err != nil {
				t.Fatal(err)
			}
			for _, f := range append(slices.Clone(m.Inputs), m.Outputs...) {
				if strings.Contains(f.Path, ":") {
					continue
				}
				content, err := os.ReadFile(filepath.Join(dir, f.Path))
				if err != nil || sha(content) != f.SHA256 {
					t.Errorf("%s has not the hash of the file (%v)", f.Path, err)
				}
			}
			if !slices.ContainsFunc(m.Outputs, func(f build.ManifestFile) bool { return f.Path == tt.out }) {
				t.Errorf("the outputs are %v, without %s", m.Outputs, tt.out)
			}

			got := shownManifest(t, text)
			if *update {
				if err := os.WriteFile(golden, []byte(got), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			want, err := os.ReadFile(golden)
			if err != nil {
				t.Fatal(err)
			}
			if got != string(want) {
				t.Errorf("the manifest is\n%s\nwant\n%s", got, want)
			}
			if code, stdout, stderr := runCommand("manifest", "check", filepath.Join(dir, "brake.json")); code != exitOK || stdout+stderr != "" {
				t.Errorf("manifest check: exit code %d\n%s%s", code, stdout, stderr)
			}
		})
	}
}

// TestManifestSame: the manifest is the same when the build is: in another
// directory, with flags that change nothing, in another order, and when the cache
// has the program.
// covers: VR-2103
func TestManifestSame(t *testing.T) {
	needNative(t)
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	var first []byte
	for i, args := range [][]string{
		{"-target", "linux/amd64", "-no-simd", "-o", "brake"},
		{"-v", "-o=brake", "-no-simd", "-target=linux/amd64", "-timings"},
		{"-no-cache", "-release=false", "-no-simd", "-backend", "native", "-target", "linux/amd64", "-o", "brake"},
	} {
		dir := filepath.Join(t.TempDir(), strings.Repeat("deeper/", i))
		brakeModule(t, dir)
		t.Chdir(dir)
		for _, manifest := range [][]string{nil, {"-manifest", "brake.json"}} { // the first one leaves the program in the cache
			if code, _, stderr := runCommand(slices.Concat([]string{"build"}, manifest, args, []string{"./cmd/brake"})...); code != exitOK {
				t.Fatalf("exit code %d: %s", code, stderr)
			}
		}
		text, err := os.ReadFile("brake.json")
		if err != nil {
			t.Fatal(err)
		}
		if first == nil {
			first = text
		}
		if !bytes.Equal(first, text) {
			t.Errorf("build %v: the manifest is\n%s\nand that of the first build\n%s", args, text, first)
		}
	}
}

// TestManifestFlow: the file of -flow is an output of the build, and the check writes
// it anew beside the program that it builds.
// covers: VR-2104 VR-3269
func TestManifestFlow(t *testing.T) {
	needNative(t)
	dir := t.TempDir()
	t.Chdir(dir)
	brakeModule(t, dir)
	if err := os.Mkdir("times", 0o755); err != nil {
		t.Fatal(err)
	}
	if code, _, stderr := runCommand("build", "-manifest", "brake.json", "-o", "brake", "-flow", "times/brake.flow", "cmd/brake"); code != exitOK {
		t.Fatalf("exit code %d: %s", code, stderr)
	}
	flow, err := os.ReadFile("times/brake.flow")
	if err != nil {
		t.Fatal(err)
	}
	m, err := build.ReadManifest("brake.json")
	if err != nil {
		t.Fatal(err)
	}
	if want := (build.ManifestFile{Path: "times/brake.flow", SHA256: sha(flow)}); len(m.Outputs) != 2 || m.Outputs[1] != want {
		t.Errorf("the outputs are %v, want the program and %v", m.Outputs, want)
	}
	if code, stdout, stderr := runCommand("manifest", "check", "brake.json"); code != exitOK || stdout != "" {
		t.Errorf("exit code %d: %s%s", code, stdout, stderr)
	}
	putFiles(t, ".", map[string]string{"cmd/brake/log.vare": "package main\n\nfunc log() { println(\"a\"); println(\"b\") }\n"})
	if code, stdout, stderr := runCommand("manifest", "check", "brake.json"); code != exitDiagnostics || !strings.Contains(stdout, "differs: output times/brake.flow: ") {
		t.Errorf("after a change: exit code %d: %s%s", code, stdout, stderr)
	}
	if after, err := os.ReadFile("times/brake.flow"); err != nil || !bytes.Equal(after, flow) {
		t.Errorf("the check has written the file of -flow (%v)", err)
	}
}

// TestManifestAndroid: the manifest of a program for Android names the API level that
// a build without -android-api has, and an NDK only when it lies in the module.
// covers: VR-3462 VR-3461
func TestManifestAndroid(t *testing.T) {
	cc, err := (&build.Options{Target: "android/arm64"}).CompilerPath()
	if err != nil {
		t.Skip(err)
	}
	ndk := filepath.Clean(filepath.Join(filepath.Dir(cc), "..", "..", "..", "..", ".."))
	dir := t.TempDir()
	t.Chdir(dir)
	brakeModule(t, dir)
	if err := os.Symlink(ndk, "ndk"); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name string
		args []string
		want string
	}{
		{"nothing said", nil, "-android-api 28 -backend c -cc clang -o brake -target android/arm64"},
		{"a level, and an NDK somewhere else", []string{"-android-api", "30", "-ndk", ndk}, "-android-api 30 -backend c -cc clang -o brake -target android/arm64"},
		{"an NDK in the module", []string{"-ndk", "ndk"}, "-android-api 28 -backend c -cc clang -ndk ndk -o brake -target android/arm64"},
	} {
		args := slices.Concat([]string{"build", "-target", "android/arm64", "-o", "brake", "-manifest", "brake.json"}, tt.args, []string{"./cmd/other"})
		putFiles(t, dir, map[string]string{"cmd/other/main.vare": "package main\n\nfunc main() { println(1) }\n"})
		if code, _, stderr := runCommand(args...); code != exitOK {
			t.Fatalf("%s: exit code %d: %s", tt.name, code, stderr)
		}
		m, err := build.ReadManifest("brake.json")
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.Join(m.Command, " "); got != "build "+tt.want+" ./cmd/other" {
			t.Errorf("%s: the command is\n%s\nwant\nbuild %s ./cmd/other", tt.name, got, tt.want)
		}
		if code, stdout, stderr := runCommand("manifest", "check", "brake.json"); code != exitOK || stdout+stderr != "" {
			t.Errorf("%s: manifest check: exit code %d\n%s%s", tt.name, code, stdout, stderr)
		}
	}
}

// TestManifestLibrary: the header of a library is an output beside the library, and
// the check builds both again.
// covers: VR-3269
func TestManifestLibrary(t *testing.T) {
	if _, err := build.FindCC(""); err != nil {
		t.Skip(err)
	}
	dir := t.TempDir()
	t.Chdir(dir)
	putFiles(t, dir, map[string]string{"vare.mod": "module example.org/half\n", "main.vare": "package main\n\n//vare:export half\nfunc half(n int32) int32 { return n / 2 }\n"})
	if code, _, stderr := runCommand("build", "-backend", "c", "-lib", "static", "-o", "libhalf.a", "-manifest", "half.json"); code != exitOK {
		t.Fatalf("exit code %d: %s", code, stderr)
	}
	m, err := build.ReadManifest("half.json")
	if err != nil {
		t.Fatal(err)
	}
	var outputs []string
	for _, f := range m.Outputs {
		outputs = append(outputs, f.Path)
	}
	if want := []string{"half.h", "libhalf.a"}; !slices.Equal(outputs, want) {
		t.Errorf("the outputs are %v, want %v", outputs, want)
	}
	if code, stdout, stderr := runCommand("manifest", "check", "half.json"); code != exitOK || stdout != "" {
		t.Errorf("exit code %d: %s%s", code, stdout, stderr)
	}
	putFiles(t, dir, map[string]string{"main.vare": "package main\n\n//vare:export half\nfunc half(n int64) int64 { return n / 2 }\n"})
	if code, stdout, _ := runCommand("manifest", "check", "half.json"); code != exitDiagnostics || !strings.Contains(stdout, "differs: output libhalf.a: ") || !strings.Contains(stdout, "differs: output half.h: ") {
		t.Errorf("after a change: exit code %d: %s", code, stdout)
	}
}

func needNative(t *testing.T) {
	t.Helper()
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("the native backend writes programs for linux/amd64 alone")
	}
}

// TestManifestCheck: "varemara manifest check" writes a line for each hash that is
// another one, and nothing when all are the same.
// covers: VR-1367 VR-2104 VR-3271
func TestManifestCheck(t *testing.T) {
	needNative(t)
	const hash = "[0-9a-f]{64}"
	tests := []struct {
		name   string
		change func(t *testing.T)
		want   []string // a line each
		stderr string
	}{
		{"nothing", func(*testing.T) {}, nil, ""},
		{"a source file", func(t *testing.T) {
			putFiles(t, ".", map[string]string{"cmd/brake/log.vare": "package main\n\nfunc log() { println(\"other\") }\n"})
		}, []string{"differs: input cmd/brake/log.vare: H in the manifest, H now", "differs: output bin/brake: H in the manifest, H now"}, ""},
		{"a file that says the same", func(t *testing.T) {
			putFiles(t, ".", map[string]string{"filter/filter.vare": "package filter\n\n// Half is the half of n.\nfunc Half(n int) int { return n / 2 }\n"})
		}, []string{"differs: input filter/filter.vare: H in the manifest, H now"}, ""},
		{"a file more", func(t *testing.T) {
			putFiles(t, ".", map[string]string{"cmd/brake/more.vare": "package main\n\nfunc more() {}\n"})
		}, []string{"differs: input cmd/brake/more.vare: none in the manifest, H now"}, ""},
		{"a file less", func(t *testing.T) {
			if err := os.Remove("cmd/brake/log.vare"); err != nil {
				t.Fatal(err)
			}
			putFiles(t, ".", map[string]string{"cmd/brake/main.vare": "package main\n\nfunc main() { println(one()) }\n"})
		}, []string{"differs: input cmd/brake/log.vare: H in the manifest, none now", "differs: input cmd/brake/main.vare: H in the manifest, H now",
			"differs: input filter/filter.vare: H in the manifest, none now", "differs: output bin/brake: H in the manifest, H now"}, ""},
		{"a mistake", func(t *testing.T) {
			putFiles(t, ".", map[string]string{"cmd/brake/log.vare": "package main\n\nfunc log() { println(x) }\n"})
		}, []string{"differs: input cmd/brake/log.vare: H in the manifest, H now"}, "log.vare:3:22: undefined: x\n"},
		{"the compiler", func(t *testing.T) {
			text, err := os.ReadFile("brake.json")
			if err != nil {
				t.Fatal(err)
			}
			var m build.Manifest
			if err := json.Unmarshal(text, &m); err != nil {
				t.Fatal(err)
			}
			m.Compiler.SHA256 = sha([]byte("another"))
			if err := build.WriteManifest("brake.json", &m); err != nil {
				t.Fatal(err)
			}
		}, []string{"differs: compiler: H in the manifest, H now"}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			t.Chdir(dir)
			brakeModule(t, dir)
			if err := os.Mkdir("bin", 0o755); err != nil {
				t.Fatal(err)
			}
			if code, _, stderr := runCommand("build", "-manifest", "brake.json", "-no-debug", "-o", "bin/brake", "cmd/brake"); code != exitOK {
				t.Fatalf("exit code %d: %s", code, stderr)
			}
			before, err := os.ReadFile("bin/brake")
			if err != nil {
				t.Fatal(err)
			}
			tt.change(t)
			// The command may run in any directory of the module.
			t.Chdir(filepath.Join(dir, "filter"))
			code, stdout, stderr := runCommand("manifest", "check", "../brake.json")
			want := exitOK
			if len(tt.want) > 0 {
				want = exitDiagnostics
			}
			var lines []string
			if stdout != "" {
				lines = strings.Split(strings.TrimSuffix(regexp.MustCompile(hash).ReplaceAllString(stdout, "H"), "\n"), "\n")
			}
			if code != want || !slices.Equal(lines, tt.want) || !strings.HasSuffix(stderr, tt.stderr) || tt.stderr == "" && stderr != "" {
				t.Errorf("exit code %d, want %d\n%s\nwant\n%s\nstderr:\n%s", code, want, strings.Join(lines, "\n"), strings.Join(tt.want, "\n"), stderr)
			}
			for _, line := range strings.Split(stdout, "\n") {
				if sums := regexp.MustCompile(hash).FindAllString(line, -1); len(sums) == 2 && sums[0] == sums[1] {
					t.Errorf("the line has one hash twice: %s", line)
				}
			}
			// What the program was built into stays as it is.
			after, err := os.ReadFile(filepath.Join(dir, "bin", "brake"))
			if err != nil || !bytes.Equal(before, after) {
				t.Errorf("the check has written the program (%v)", err)
			}
		})
	}
}

// TestManifestCheckTools: a C compiler that is another file, and a file of a
// module that a line replace takes from a directory.
// covers: VR-2104
func TestManifestCheckTools(t *testing.T) {
	if _, err := exec.LookPath("gcc"); err != nil {
		t.Skip("gcc is not installed")
	}
	dir := filepath.Join(t.TempDir(), "app")
	unitsModule(t, dir)
	t.Chdir(dir)
	cc := func(comment string) {
		putFiles(t, dir, map[string]string{"tools/cc": "#!/bin/sh\n# " + comment + "\nexec gcc \"$@\"\n"})
		if err := os.Chmod("tools/cc", 0o755); err != nil {
			t.Fatal(err)
		}
	}
	cc("one")
	if code, _, stderr := runCommand("build", "-manifest", "app.json", "-backend", "c", "-cc", "tools/cc", "-o", "app"); code != exitOK {
		t.Fatalf("exit code %d: %s", code, stderr)
	}
	cc("two")
	putFiles(t, dir, map[string]string{"../local/local.vare": "package local\n\nconst A = 3\n"})
	code, stdout, stderr := runCommand("manifest", "check", "app.json")
	got := regexp.MustCompile("[0-9a-f]{64}").ReplaceAllString(stdout, "H")
	want := "differs: tool cc: H in the manifest, H now\ndiffers: input example.org/local:local.vare: H in the manifest, H now\ndiffers: generated main/main.c: H in the manifest, H now\ndiffers: output app: H in the manifest, H now\n"
	if code != exitDiagnostics || got != want || stderr != "" {
		t.Errorf("exit code %d\n%s\nwant\n%s\nstderr:\n%s", code, got, want, stderr)
	}
}

// TestManifestValidator: the manifest of a build with -checked has what the
// validator showed, its hash among the tools, and in the command the validator
// that lies in the module; and what "manifest check" says when the validator is
// another file, shows less, or is gone.
// covers: VR-1978 VR-2104 VR-3276
func TestManifestValidator(t *testing.T) {
	needNative(t)
	compiler := testutil.BuildCompiler(t)
	validator := filepath.Join(filepath.Dir(compiler), validatorName)
	dir := t.TempDir()
	t.Chdir(dir)
	brakeModule(t, dir)
	// Without the flag both commands take the validator beside the compiler.
	for _, args := range [][]string{{"build", "-checked", "-o", "brake", "-manifest", "beside.json", "./cmd/brake"}, {"manifest", "check", "beside.json"}} {
		if said, err := exec.Command(compiler, args...).CombinedOutput(); err != nil || len(said) > 0 {
			t.Errorf("%s: %v\n%s", args[0], err, said)
		}
	}
	wrapper := func(does string) {
		putFiles(t, dir, map[string]string{"tools/varecheck": "#!/bin/sh\n" + does + "\nexec '" + validator + "' \"$@\"\n"})
		if err := os.Chmod("tools/varecheck", 0o755); err != nil {
			t.Fatal(err)
		}
	}
	wrapper("")
	read := func(args ...string) *build.Manifest {
		t.Helper()
		if code, _, stderr := runCommand(append([]string{"build", "-manifest", "brake.json", "-backend", "native", "-o", "brake", "-checked"}, args...)...); code != exitOK || stderr != "" {
			t.Fatalf("exit code %d: %s", code, stderr)
		}
		m, err := build.ReadManifest("brake.json")
		if err != nil {
			t.Fatal(err)
		}
		return m
	}

	// The validator of a directory that is not the module's is no part of the command.
	m := read("-validator", validator, "./cmd/brake")
	if got, want := strings.Join(m.Command, " "), "build -backend native -checked -o brake ./cmd/brake"; got != want {
		t.Errorf("the command is %q, want %q", got, want)
	}
	m = read("-validator", "tools/varecheck", "./cmd/brake")
	if got, want := strings.Join(m.Command, " "), "build -backend native -checked -o brake -validator tools/varecheck ./cmd/brake"; got != want {
		t.Errorf("the command is %q, want %q", got, want)
	}
	taken := []string{"cmd/brake/one_amd64.s", "std/runtime/start_sys_linux_amd64.s", "std/runtime/sys_sys_linux_amd64.s"}
	if c := m.Checked; c == nil || c.By != "varecheck "+version || c.Functions < 5 || c.NotShown != 0 || c.Tables == 0 || c.Entries != 1 || !slices.Equal(c.Taken, taken) {
		t.Errorf("the validator showed %+v", c)
	}
	content, err := os.ReadFile("tools/varecheck")
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Tools) != 1 || m.Tools[0].Name != "varecheck" || m.Tools[0].Version != "varecheck "+version || m.Tools[0].SHA256 != sha(content) {
		t.Errorf("the tools are %+v", m.Tools)
	}

	const differs = "differs: tool varecheck: H in the manifest, H now\n"
	for _, tt := range []struct {
		name   string
		does   string // before the validator itself
		stdout string
		stderr string // a pattern
		code   int
	}{
		{"nothing", "", "", "", exitOK},
		{"another file", "# another", differs, "", exitDiagnostics},
		{"one that shows less", `[ "$1" = -version ] || sed -i '/filter_Half/,/^}/s| / 2| / 3|' "$3"`, differs, `.*filter\.Half: not shown: .*\n(.*\n)*` + notChecked + `\n`, exitDiagnostics},
	} {
		t.Run(tt.name, func(t *testing.T) {
			wrapper(tt.does)
			code, stdout, stderr := runCommand("manifest", "check", "brake.json")
			stdout = regexp.MustCompile("[0-9a-f]{64}").ReplaceAllString(stdout, "H")
			if code != tt.code || stdout != tt.stdout || !regexp.MustCompile("^"+tt.stderr+"$").MatchString(stderr) {
				t.Errorf("exit code %d, stdout:\n%s\nstderr:\n%s", code, stdout, stderr)
			}
		})
	}
	if err := os.Remove("tools/varecheck"); err != nil {
		t.Fatal(err)
	}
	_, err = dispatch([]string{"manifest", "check", "brake.json"}, io.Discard, io.Discard)
	appErr, ok := errors.FromError(err)
	if !ok || !appErr.HasRoute("dispatch->cmdManifest->Build->Options.askValidator.ValidatorMissing") {
		t.Errorf("without the validator: %v", err)
	}
}

// TestManifestErrors: each error of the manifest, with its route.
func TestManifestErrors(t *testing.T) {
	needNative(t)
	dir := t.TempDir()
	t.Chdir(dir)
	brakeModule(t, dir)
	file := func(name, text string) string {
		putFiles(t, dir, map[string]string{name: text})
		return name
	}
	if code, _, stderr := runCommand("build", "-manifest", "good.json", "-o", "brake", "cmd/brake"); code != exitOK {
		t.Fatalf("exit code %d: %s", code, stderr)
	}
	tests := []struct {
		name  string
		args  []string
		route string
	}{
		{"no command", []string{"manifest"}, "dispatch->cmdManifest.ManifestUsage"},
		{"another command", []string{"manifest", "write", "good.json"}, "dispatch->cmdManifest.ManifestUsage"},
		{"two files", []string{"manifest", "check", "good.json", "good.json"}, "dispatch->cmdManifest.ManifestUsage"},
		{"no file", []string{"manifest", "check", "none.json"}, "dispatch->cmdManifest->ReadManifest.ManifestReadFailed"},
		{"no JSON", []string{"manifest", "check", file("text.json", "text")}, "dispatch->cmdManifest->ReadManifest.BadManifest"},
		{"a field that is not known", []string{"manifest", "check", file("field.json", `{"command": ["build", "."], "colour": "red"}`)}, "dispatch->cmdManifest->ReadManifest.BadManifest"},
		{"more behind it", []string{"manifest", "check", file("more.json", `{"command": ["build", "."]} {}`)}, "dispatch->cmdManifest->ReadManifest.BadManifest"},
		{"another command in it", []string{"manifest", "check", file("run.json", `{"command": ["run", "."]}`)}, "dispatch->cmdManifest->ReadManifest.BadManifest"},
		{"a command without a package", []string{"manifest", "check", file("nothing.json", `{"command": ["build", "-checked"]}`)}, "dispatch->cmdManifest.ManifestUsage"},
		{"a flag that is not known", []string{"manifest", "check", file("flag.json", `{"command": ["build", "-colour", "."]}`)}, "dispatch->cmdManifest->buildFlags.BuildUsage"},
		{"a program that is gone", []string{"manifest", "check", file("gone.json", `{"command": ["build", "-o", "x", "./gone"]}`)}, "dispatch->cmdManifest->Build->loadFor->Config.LoadProgram->Config.load->Config.findModule->FindModule.ModuleNotFound"},
		{"a place that is not there", []string{"build", "-manifest", "none/brake.json", "-o", "brake", "cmd/brake"}, "dispatch->cmdBuild->WriteManifest->writeText->WriteFile->Output.create.ManifestWriteFailed"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code, err := dispatch(tt.args, &stdout, &stderr)
			appErr, ok := errors.FromError(err)
			if !ok {
				t.Fatalf("expected *errors.Error, got %T: %v", err, err)
			}
			if code != exitError || !appErr.HasRoute(tt.route) {
				t.Errorf("exit code %d, unexpected failure path: %s", code, appErr.Route())
			}
		})
	}
	t.Run("nobody reads", func(t *testing.T) {
		putFiles(t, dir, map[string]string{"cmd/brake/log.vare": "package main\n\nfunc log() {}\n"})
		_, err := dispatch([]string{"manifest", "check", "good.json"}, failingWriter{}, failingWriter{})
		appErr, ok := errors.FromError(err)
		if !ok {
			t.Fatalf("expected *errors.Error, got %T: %v", err, err)
		}
		if !appErr.HasRoute("dispatch->cmdManifest.OutputWriteFailed") {
			t.Errorf("unexpected failure path: %s", appErr.Route())
		}
	})
}

// TestManifestCommand: the command of a manifest is the one that builds the same
// program again.
// covers: VR-3270
func TestManifestCommand(t *testing.T) {
	needNative(t)
	dir := t.TempDir()
	brakeModule(t, dir)
	putFiles(t, dir, map[string]string{"cmd/c/main.vare": "package main\n\n//vare:extern abs\nfunc abs(n int32) int32\n\nfunc main() { println(abs(-1)) }\n"})
	if err := os.Symlink("/", filepath.Join(dir, "root")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CC", "cc") // the environment names the C compiler, and the manifest does
	have, err := cpu.Host()
	if err != nil {
		t.Skipf("this system does not say what its processor has: %v", err)
	}
	features := ""
	if have != 0 {
		features = "-cpu " + strings.Join(have.Names(), ",") + " "
	}
	tests := []struct {
		name string
		cwd  string
		args []string
		want string
	}{
		{"the features of this processor", ".", []string{"-cpu", "native", "cmd/brake"}, "build -backend native " + features + "-o brake ./cmd/brake"},
		{"nothing said", "cmd/brake", nil, "build -backend native -o cmd/brake/brake ./cmd/brake"},
		{"from the module", ".", []string{"cmd/brake"}, "build -backend native -o brake ./cmd/brake"},
		{"flags that change nothing", ".", []string{"-v", "-timings", "-no-cache", "-checked=false", "cmd/brake"}, "build -backend native -o brake ./cmd/brake"},
		{"an output elsewhere", ".", []string{"-o", filepath.Join(t.TempDir(), "x"), "-keep", filepath.Join(t.TempDir(), "k"), "cmd/brake"}, "build -backend native -keep k -o x ./cmd/brake"},
		{"the file for timing tools", "cmd", []string{"-flow", "b.flow", "-o", "b", "brake"}, "build -backend native -flow cmd/b.flow -o cmd/b ./cmd/brake"},
		{"a program that uses C", ".", []string{"-backend", "native", "cmd/c"}, "build -backend native -cc cc -o c ./cmd/c"},
		{"a sysroot in the module", "cmd", []string{"-backend", "native", "-sysroot", "../root", "-o", "c/c", "c"}, "build -backend native -cc cc -o cmd/c/c -sysroot root ./cmd/c"},
		{"a sysroot elsewhere", ".", []string{"-backend", "native", "-sysroot", "/", "cmd/c"}, "build -backend native -cc cc -o c ./cmd/c"},
		{"flags in another order", ".", []string{"-no-simd", "-no-debug", "-o=b", "cmd/brake"}, "build -backend native -no-debug -no-simd -o b ./cmd/brake"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := exec.LookPath("cc"); err != nil && strings.Contains(tt.want, "-cc") {
				t.Skip("there is no C compiler cc")
			}
			t.Chdir(filepath.Join(dir, tt.cwd))
			name := filepath.Join(t.TempDir(), "m.json")
			if code, _, stderr := runCommand(append([]string{"build", "-manifest", name}, tt.args...)...); code != exitOK {
				t.Fatalf("exit code %d: %s", code, stderr)
			}
			m, err := build.ReadManifest(name)
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.Join(m.Command, " "); got != tt.want {
				t.Errorf("the command is %q, want %q", got, tt.want)
			}
		})
	}
}
