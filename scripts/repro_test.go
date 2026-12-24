package scripts

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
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
