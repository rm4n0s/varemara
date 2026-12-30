package scripts

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rm4n0s/varemara/internal/hosttest"
)

// fusedCode are the instructions of arm64 that multiply and add with one
// rounding, as "go tool objdump" writes them.
var fusedCode = strings.Fields("FMADDD FMADDS FMSUBD FMSUBS FNMADDD FNMADDS FNMSUBD FNMSUBS")

// fused builds the package in dir for arm64 and returns the functions whose
// names match and that have such an instruction.
func fused(t *testing.T, dir, pkg, names string) []string {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute)
	defer cancel()
	bin := filepath.Join(t.TempDir(), "program")
	build := exec.CommandContext(ctx, "go", "build", "-o", bin, pkg)
	build.Dir = dir
	build.Env = append(os.Environ(), "GOOS=linux", "GOARCH=arm64", "CGO_ENABLED=0", "GOFLAGS=", "GOWORK=off")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build %s for arm64: %v\n%s", pkg, err, out)
	}
	text, err := exec.CommandContext(ctx, "go", "tool", "objdump", "-s", names, bin).Output()
	if err != nil {
		t.Fatalf("go tool objdump: %v", err)
	}
	var found []string
	function, functions := "", 0
	for line := range strings.Lines(string(text)) {
		if name, ok := strings.CutPrefix(line, "TEXT "); ok {
			function, _, _ = strings.Cut(name, "(SB)")
			functions++
			continue
		}
		// The place, the address, the code and the instruction. A regular
		// expression takes minutes for these lines under the race detector.
		if !strings.Contains(line, "\tF") {
			continue
		}
		if f := strings.Fields(line); len(f) > 3 && slices.Contains(fusedCode, f[3]) && !slices.Contains(found, function) {
			found = append(found, function)
		}
	}
	if functions == 0 {
		t.Fatalf("no function of %s matches %s", pkg, names)
	}
	return found
}

// TestCompilerFusesNothing: Go rounds x*y+z once on arm64 and twice on x86-64
// (the specification of Go allows both), so a compiler with such an expression
// could write another constant on a Mac than on Linux (SPEC §22.12). None of its
// own functions has one; float64(x*y) + z keeps the two roundings. It reads the
// code of the compiler for arm64 on every machine. The functions of Go's library
// are not looked at.
func TestCompilerFusesNothing(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	for name, text := range map[string]string{
		"go.mod":  "module example.org/fuses\n\ngo 1.27\n",
		"main.go": "package main\n\nimport \"os\"\n\n//go:noinline\nfunc one(x, y, z float64) float64 { return x*y + z }\n\n//go:noinline\nfunc two(x, y, z float64) float64 { return float64(x*y) + z }\n\nfunc main() {\n\tn := float64(len(os.Args))\n\tprintln(one(n, n, n), two(n, n, n))\n}\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// The instruction is found where it is, or the test below says nothing.
	if got := fused(t, dir, ".", `^main\.`); !slices.Equal(got, []string{"main.one"}) {
		t.Fatalf("the functions that fuse are %q, want main.one alone", got)
	}
	for _, function := range fused(t, "..", "./cmd/varemara", `^(main|github\.com/rm4n0s/varemara/.*)\.`) {
		t.Errorf("%s rounds x*y+z once on arm64 and twice on x86-64: write float64(x*y) + z", function)
	}
}

// TestTwoProcessors is what a Mac alone can say of step 50.1's comparison: the
// compiler built for arm64 and the one built for x86-64, which the translator
// runs, write the same bytes for the programs that repro-compare.sh compares.
// Each compiler runs on macOS and targets Linux explicitly.
func TestTwoProcessors(t *testing.T) {
	if runtime.GOOS != "darwin" || runtime.GOARCH != "arm64" {
		t.Skipf("a Mac with Apple's processor runs programs for two, and this machine is %s on %s", runtime.GOOS, runtime.GOARCH)
	}
	if testing.Short() {
		t.Skip("sixty builds take about a minute")
	}
	if why := hosttest.NoIntel(t); why != "" {
		t.Skip(why)
	}
	var compilers []string
	for _, processor := range []string{"arm64", "amd64"} {
		path := filepath.Join(t.TempDir(), "varemara")
		cmd := hosttest.Timed(t, 120, "go", "build", "-o", path, "../cmd/varemara")
		cmd.Env = append(os.Environ(), "GOARCH="+processor)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("build the compiler for %s: %v\n%s", processor, err, out)
		}
		compilers = append(compilers, path)
	}
	// A few programs at a time: each build is a process of its own.
	var compared atomic.Int32
	free := make(chan struct{}, 4)
	t.Run("programs", func(t *testing.T) {
		for _, name := range strings.Fields(read(t, "../cmd/mutants/programs.txt")) {
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				free <- struct{}{}
				defer func() { <-free }()
				if sameProgram(t, compilers, name) {
					compared.Add(1)
				}
			})
		}
	})
	if n := compared.Load(); n < 27 {
		t.Errorf("%d programs were compared, want 27 or more", n)
	}
}

// sameProgram builds the program of testdata/run with each of the compilers and
// fails when they write two programs. It returns false, and the test is skipped,
// when none of them can build it.
func sameProgram(t *testing.T, compilers []string, name string) bool {
	t.Helper()
	dir, out := filepath.Join("../testdata/run", name), filepath.Join(t.TempDir(), "program")
	args := []string{"build", "-no-cache", "-backend", "native", "-target", "linux/amd64", "-o", out}
	if flags, err := os.ReadFile(filepath.Join(dir, "flags")); err == nil {
		args = append(args, strings.Fields(string(flags))...)
	}
	var programs [][]byte
	for _, compiler := range compilers {
		log, err := hosttest.Timed(t, 120, compiler, append(args, dir)...).CombinedOutput()
		if err != nil {
			if !strings.Contains(string(log), "NoSysroot") {
				t.Errorf("%s: %v\n%s", name, err, log)
			}
			continue // it has C in it, and no C compiler for Linux is here
		}
		program, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		programs = append(programs, program)
		if err := os.Remove(out); err != nil {
			t.Fatal(err)
		}
	}
	if len(programs) == 0 {
		if !t.Failed() {
			t.Skipf("%s was not compared: it needs a C compiler for Linux", name)
		}
		return false
	}
	if len(programs) == 1 || !bytes.Equal(programs[0], programs[1]) {
		t.Errorf("%s: the compilers for arm64 and for x86-64 write two programs", name)
		return false
	}
	return true
}
