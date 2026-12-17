package e2e

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/rm4n0s/varemara/internal/testutil"
)

// TestParseFileOutOfMemory is the sweep of SPEC §27.6 over the parser of the
// front end in Varemara (step 42.2): the program testdata/run/42.2-oom parses a
// file with every block of the tree, the lexer and the parser coming from an
// allocator that refuses the request with the number that the environment
// variable PARSE_OOM names. Out of memory is a panic in the library
// ("out of memory", SPEC §11, no recover): the sweep asks each of the requests
// that the parse makes to fail, one process for each, and demands the same
// answer every time, the panic and the exit code 2 and nothing else (no
// signal, no other message); and a number past the last request, which is not
// refused, parses. It runs natively and, when gcc is installed, with its
// address and undefined-behaviour sanitizers.
func TestParseFileOutOfMemory(t *testing.T) {
	sweepOutOfMemory(t, "42.2-oom", "PARSE_OOM", 100)
}

// TestFprintOutOfMemory is the same sweep over the printer of step 42.3: the
// program testdata/run/42.3-oom sorts the imports of a file and prints it, with
// every block of the printer coming from the allocator that refuses the request
// that PRINT_OOM names.
func TestFprintOutOfMemory(t *testing.T) {
	sweepOutOfMemory(t, "42.3-oom", "PRINT_OOM", 10)
}

// sweepOutOfMemory builds the program testdata/run/<name> and runs it once for
// each request that it counts, with the number of the request that is refused in
// the variable env.
func sweepOutOfMemory(t *testing.T, name, env string, least int) {
	compiler := testutil.BuildCompiler(t)
	dir := filepath.Join("..", "..", "testdata", "run", name)
	variants := map[string][]string{"native": {"-backend", "native"}}
	if _, err := exec.LookPath("gcc"); err == nil {
		variants["gcc-sanitize"] = []string{"-backend", "c", "-cc", "gcc", "-sanitize"}
	}
	for name, flags := range variants {
		t.Run(name, func(t *testing.T) {
			program := filepath.Join(t.TempDir(), "oom")
			args := append([]string{"build"}, flags...)
			args = append(args, "-o", program, dir)
			if out, err := exec.Command(compiler, args...).CombinedOutput(); err != nil {
				t.Fatalf("varemara build: %v\n%s", err, out)
			}
			run := func(oom string) (stdout, stderr string, exit int) {
				ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
				defer cancel()
				cmd := exec.CommandContext(ctx, program)
				cmd.Env = append(os.Environ(), env+"="+oom, "ASAN_OPTIONS=detect_leaks=0")
				var out, errOut bytes.Buffer
				cmd.Stdout, cmd.Stderr = &out, &errOut
				err := cmd.Run()
				exit = 0
				if exited, ok := err.(*exec.ExitError); ok {
					exit = exited.ExitCode()
				} else if err != nil {
					t.Fatal(err)
				}
				return out.String(), errOut.String(), exit
			}

			counted, _, exit := run("count")
			requests, err := strconv.Atoi(strings.TrimSpace(counted))
			if err != nil || exit != 0 || requests < least {
				t.Fatalf("%s=count: %q, exit code %d", env, counted, exit)
			}
			t.Logf("%d requests", requests)
			for n := range requests {
				stdout, stderr, exit := run(strconv.Itoa(n))
				if exit != 2 || stdout != "" || !strings.HasPrefix(stderr, "panic: out of memory\n") {
					t.Fatalf("request %d refused: exit code %d, stdout %q, stderr %q", n, exit, stdout, stderr)
				}
			}
			stdout, _, exit := run(strconv.Itoa(requests))
			if exit != 0 || stdout != "no request was refused\n" {
				t.Errorf("no request refused: exit code %d, stdout %q", exit, stdout)
			}
		})
	}
}
