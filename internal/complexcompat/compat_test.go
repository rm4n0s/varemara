package complexcompat

import (
	"bytes"
	"context"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var update = flag.Bool("update", false, "write want.txt of the programs again, from what Go prints")

// runDir is the directory of the test programs that run.
const runDir = "../../testdata/run"

// programs are the programs of testdata/run whose golden output is Go's.
// twin is the file that Go runs in place of main.vare, for a program that
// uses the library's channel, which Go has built in; "" means that main.vare
// is a Go program too: it differs from Go only by the built-in function
// free, which the test defines as a function that does nothing. (The
// programs of step 39.3 that use fmt and strconv are Go programs with the
// same output; a function of Varemara's library that fails with a tag where
// Go's returns an error has a go.txt.)
var programs = []struct{ name, twin string }{
	{"39.2-complex-arith", ""},
	{"39.2-complex-values", ""},
	{"39.2-complex-print", ""},
	{"39.2-complex-chan", "go.txt"},
	{"39.3-complex-fmt", ""},
	{"39.3-complex-parse", "go.txt"},
	{"39.R-complex-spread", "go.txt"},
}

// notGo are the programs of the step that are not Go programs: they count
// blocks of the tracking allocator or use a package of the library with no
// Go counterpart.
var notGo = map[string]string{
	"39.2-complex-blocks":  "counts the blocks of the tracking allocator",
	"39.2-complex-json":    "its package encoding/json is Varemara's, with errors of its own",
	"39.2-complex-generic": "has a dynamic array, which Go has not",
}

// goTool returns the go command, and skips the test when there is none.
func goTool(t *testing.T) string {
	t.Helper()
	path, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go is not installed: the programs cannot be run in Go")
	}
	return path
}

// TestEveryProgramIsKnown checks that every program of the step that is
// named testdata/run/39.2-complex-*, 39.3-complex-* or 39.R-complex-* is either run in Go here or says why it
// is not.
func TestEveryProgramIsKnown(t *testing.T) {
	entries, err := os.ReadDir(runDir)
	if err != nil {
		t.Fatal(err)
	}
	known := map[string]bool{}
	for _, p := range programs {
		known[p.name] = true
	}
	for name := range notGo {
		known[name] = true
	}
	for _, e := range entries {
		if e.IsDir() && (strings.HasPrefix(e.Name(), "39.2-complex-") || strings.HasPrefix(e.Name(), "39.3-complex-") || strings.HasPrefix(e.Name(), "39.R-complex-")) && !known[e.Name()] {
			t.Errorf("testdata/run/%s is in neither programs nor notGo of this test", e.Name())
		}
	}
	for name := range known {
		if _, err := os.Stat(filepath.Join(runDir, name, "main.vare")); err != nil {
			t.Errorf("testdata/run/%s: %v", name, err)
		}
	}
}

// TestGoPrintsTheGoldenOutput runs each program in Go and compares what Go
// writes to its standard error output, where its println writes, with
// want.txt, which the harness of the end-to-end tests compares with what
// the program prints in Varemara with every backend.
func TestGoPrintsTheGoldenOutput(t *testing.T) {
	goCmd := goTool(t)
	for _, p := range programs {
		t.Run(p.name, func(t *testing.T) {
			dir := filepath.Join(runDir, p.name)
			file := "main.vare"
			if p.twin != "" {
				file = p.twin
			}
			src, err := os.ReadFile(filepath.Join(dir, file))
			if err != nil {
				t.Fatal(err)
			}
			text := string(src)
			if p.twin == "" && strings.Contains(text, "free(") {
				text += "\nfunc free[T any](T) {}\n"
			}
			work := t.TempDir()
			if err := os.WriteFile(filepath.Join(work, "main.go"), []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(work, "go.mod"), []byte("module complexcompat\n\ngo 1.22\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
			defer cancel()
			// On arm64, ppc64 and s390x Go's compiler fuses x*y+z into one
			// operation, which rounds once. fmahash=n is a fusion nowhere,
			// so every processor gives the bits of the golden output. The
			// compiler may write about the switch, so the program is built
			// first: its standard error output is what the test compares.
			program := filepath.Join(work, "program")
			compile := exec.CommandContext(ctx, goCmd, "build", "-o", program, ".")
			compile.Dir = work
			compile.Env = append(os.Environ(), "GOFLAGS=-mod=mod -gcflags=all=-d=fmahash=n", "GOPROXY=off", "GOWORK=off")
			if out, err := compile.CombinedOutput(); err != nil {
				t.Fatalf("go build: %v\n%s", err, out)
			}
			cmd := exec.CommandContext(ctx, program)
			cmd.Dir = work
			var stdout, stderr bytes.Buffer
			cmd.Stdout, cmd.Stderr = &stdout, &stderr
			if err := cmd.Run(); err != nil {
				t.Fatalf("the program: %v\n%s", err, stderr.String())
			}
			if stdout.Len() != 0 {
				t.Errorf("the program wrote to its standard output: %q", stdout.String())
			}
			golden := filepath.Join(dir, "want.txt")
			if *update {
				if err := os.WriteFile(golden, stderr.Bytes(), 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			want, err := os.ReadFile(golden)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(stderr.Bytes(), want) {
				t.Errorf("Go prints a different output than %s: %d bytes, and the golden file has %d (first difference at byte %d)", golden, stderr.Len(), len(want), firstDifference(stderr.Bytes(), want))
			}
		})
	}
}

// firstDifference returns the index of the first byte where a and b differ.
func firstDifference(a, b []byte) int {
	n := min(len(a), len(b))
	for i := 0; i < n; i++ {
		if a[i] != b[i] {
			return i
		}
	}
	return n
}
