package testutil

import (
	"debug/elf"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// TestOnLinux: a source that asks for the machine is told linux and amd64, with
// its import still in use, and another one stays as it is.
func TestOnLinux(t *testing.T) {
	const used = "\nvar _ = runtime.Version\n"
	for _, tt := range []struct {
		name, source, want string
		asks               bool
	}{
		{"both", "host := runtime.GOOS + \"/\" + runtime.GOARCH\n", "host := \"linux\"      + \"/\" + \"amd64\"       \n" + used, true},
		{"one", "if runtime.GOARCH != x {", "if \"amd64\"        != x {" + used, true},
		{"another function of the package", "n := runtime.NumCPU()\n", "n := runtime.NumCPU()\n", false},
		{"other names", "myruntime.GOOS, runtime.GOOSX, runtime.GOROOT()", "myruntime.GOOS, runtime.GOOSX, runtime.GOROOT()", false},
	} {
		got, asks := onLinux(tt.source)
		if got != tt.want || asks != tt.asks {
			t.Errorf("%s: %q and %t, want %q and %t", tt.name, got, asks, tt.want, tt.asks)
		}
	}
}

// TestLinuxOverlay: the overlay has the sources that ask for the machine and no
// others, and what "go build -overlay" makes of a program with it is told that
// the machine is linux/amd64, whatever it is.
func TestLinuxOverlay(t *testing.T) {
	root := t.TempDir()
	asking := "package main\n\nimport \"runtime\"\n\nfunc main() { println(runtime.GOOS + \"/\" + runtime.GOARCH, other()) }\n"
	for name, text := range map[string]string{
		"go.mod":                      "module overlaid\n\ngo 1.24\n",
		"cmd/varemara/main.go":        asking,
		"cmd/varemara/other.go":       "package main\n\nfunc other() string { return \"other\" }\n",
		"cmd/varemara/main_test.go":   "package main\n\nimport \"runtime\"\n\nvar host = runtime.GOOS\n",
		"internal/build/build.go":     "package build\n\nimport \"runtime\"\n\nvar Host = runtime.GOOS\n",
		"internal/other/untouched.go": "package other\n\nimport \"runtime\"\n\nvar Host = runtime.GOOS\n",
	} {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	overlay, err := linuxOverlay(root, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(overlay)
	if err != nil {
		t.Fatal(err)
	}
	var list struct{ Replace map[string]string }
	if err := json.Unmarshal(data, &list); err != nil {
		t.Fatal(err)
	}
	var replaced []string
	for path := range list.Replace {
		name, err := filepath.Rel(root, path)
		if err != nil {
			t.Fatal(err)
		}
		replaced = append(replaced, filepath.ToSlash(name))
	}
	slices.Sort(replaced)
	if want := []string{"cmd/varemara/main.go", "internal/build/build.go"}; !slices.Equal(replaced, want) {
		t.Errorf("the overlay has %q, want %q", replaced, want)
	}
	run := func(flags ...string) string {
		cmd := exec.Command("go", append(append([]string{"run"}, flags...), "./cmd/varemara")...)
		cmd.Dir = root
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("go run: %v\n%s", err, out)
		}
		return strings.TrimSpace(string(out))
	}
	if got, want := run(), runtime.GOOS+"/"+runtime.GOARCH+" other"; got != want {
		t.Errorf("without the overlay the program prints %q, want %q", got, want)
	}
	if got, want := run("-overlay", overlay), "linux/amd64 other"; got != want {
		t.Errorf("with the overlay the program prints %q, want %q", got, want)
	}

	broken := filepath.Join(root, "cmd/varemara/main.go")
	if err := os.WriteFile(broken, []byte("package main\n\nfunc main() { runtime.GOOS \n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := linuxOverlay(root, t.TempDir()); err == nil {
		t.Error("a source that is no Go is no error")
	}
	if _, err := linuxOverlay(t.TempDir(), t.TempDir()); err == nil {
		t.Error("a module without the packages of the compiler is no error")
	}
}

// TestObjectCC: the C compiler that links nothing gives the object file of the
// native backend for the program, and a file with an empty line for what it compiles.
func TestObjectCC(t *testing.T) {
	dir := t.TempDir()
	cc, object := filepath.Join(dir, "cc"), filepath.Join(dir, "program.o")
	for path, text := range map[string]string{cc: objectCC, object: "the object"} {
		if err := os.WriteFile(path, []byte(text), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, tt := range []struct {
		name string
		args []string
		want string
	}{
		{"link", []string{"-O0", object, "start.c", "-o", filepath.Join(dir, "link"), "-lm"}, "the object"},
		{"compile", []string{"-c", "-o", filepath.Join(dir, "compile"), "glue.c"}, "\n"},
	} {
		if out, err := exec.Command(cc, tt.args...).CombinedOutput(); err != nil {
			t.Fatalf("%s: %v\n%s", tt.name, err, out)
		}
		if got, err := os.ReadFile(filepath.Join(dir, tt.name)); err != nil || string(got) != tt.want {
			t.Errorf("%s: %q and %v, want %q", tt.name, got, err, tt.want)
		}
	}
	if out, err := exec.Command(cc, "--version").CombinedOutput(); err != nil || len(out) > 0 {
		t.Errorf("without a result: %v\n%s", err, out)
	}
}

// TestLinuxCoverageCompiler checks the executable as well as the command's
// target. Coverage must use the same Linux sources as an ordinary build.
// covers: VR-1944
func TestLinuxCoverageCompiler(t *testing.T) {
	counters := t.TempDir()
	t.Setenv(coverVariable, "1")
	t.Setenv(coverDirVariable, counters)
	compiler := BuildLinuxCompiler(t)
	out, err := CompilerCommand(t, 30, compiler, "version").CombinedOutput()
	if err != nil || !strings.Contains(string(out), "c (through gcc or clang): linux/amd64,") {
		t.Errorf("version: %v, output %q, want Linux on amd64", err, out)
	}
	program := BuildLinuxProgram(t, compiler, "../../testdata/run/3.4-hello")
	exe, err := elf.Open(program)
	if err != nil {
		t.Fatal(err)
	}
	if exe.Machine != elf.EM_X86_64 || exe.Type != elf.ET_EXEC {
		t.Errorf("want an amd64 executable, got %v %v", exe.Machine, exe.Type)
	}
	if err := exe.Close(); err != nil {
		t.Fatal(err)
	}
	files, err := filepath.Glob(filepath.Join(counters, "*", "covcounters.*"))
	if err != nil || len(files) == 0 {
		t.Errorf("coverage counters: %v, files %q", err, files)
	}
}
