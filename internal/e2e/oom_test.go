package e2e

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rm4n0s/varemara/internal/build"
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
	testutil.NeedRuntime(t)
	compiler := testutil.BuildCompiler(t)
	dir := filepath.Join("..", "..", "testdata", "run", name)
	variants := map[string][]string{"native": {"-backend", "native"}}
	if ccs := testutil.CCs(t); len(ccs) > 0 {
		variants[ccs[0]+"-sanitize"] = []string{"-backend", "c", "-cc", ccs[0], "-sanitize"}
	}
	for name, flags := range variants {
		t.Run(name, func(t *testing.T) {
			if name == "native" {
				testutil.NeedNative(t)
			}
			program := filepath.Join(t.TempDir(), "oom")
			args := append([]string{"build"}, flags...)
			args = append(args, "-o", program, dir)
			build := testutil.CompilerCommand(t, compileLimit, compiler, args...)
			if out, err := build.CombinedOutput(); err != nil {
				t.Fatalf("varemara build: %v\n%s", err, out)
			}
			run := func(oom string) (stdout, stderr string, exit int) {
				ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
				defer cancel()
				cmd := exec.CommandContext(ctx, program)
				cmd.Env = append(os.Environ(), env+"="+oom, testutil.AsanNoLeaks())
				var out, errOut bytes.Buffer
				cmd.Stdout, cmd.Stderr = &out, &errOut
				err := cmd.Run()
				exit = 0
				if exited, ok := err.(*exec.ExitError); ok {
					exit = exited.ExitCode()
				} else if err != nil {
					return "", err.Error(), -1 // no answer that a caller asks for
				}
				return out.String(), errOut.String(), exit
			}

			counted, _, exit := run("count")
			requests, err := strconv.Atoi(strings.TrimSpace(counted))
			if err != nil || exit != 0 || requests < least {
				t.Fatalf("%s=count: %q, exit code %d", env, counted, exit)
			}
			t.Logf("%d requests", requests)
			all := make([]int, requests)
			for n := range all {
				all[n] = n
			}
			sweep(t, all, sweepJobs(), func(n int) string {
				stdout, stderr, exit := run(strconv.Itoa(n))
				if exit != 2 || stdout != "" || !strings.HasPrefix(stderr, "panic: out of memory\n") {
					return fmt.Sprintf("request %d refused: exit code %d, stdout %q, stderr %q", n, exit, stdout, stderr)
				}
				return ""
			})
			stdout, _, exit := run(strconv.Itoa(requests))
			if exit != 0 || stdout != "no request was refused\n" {
				t.Errorf("no request refused: exit code %d, stdout %q", exit, stdout)
			}
		})
	}
}

// sweepJobs is how many processes of a sweep run at once.
func sweepJobs() int { return max(1, runtime.GOMAXPROCS(0)/2) }

// sweep asks for each of the requests, so many at once, and ends the test with the
// first complaint. A sweep over the checker has 27,000 requests: one after the other
// they take hours.
func sweep(t *testing.T, requests []int, jobs int, one func(n int) (complaint string)) {
	t.Helper()
	var (
		next   atomic.Int64
		failed atomic.Bool
		wg     sync.WaitGroup
	)
	for range jobs {
		wg.Go(func() {
			for !failed.Load() {
				i := int(next.Add(1)) - 1
				if i >= len(requests) {
					return
				}
				if complaint := one(requests[i]); complaint != "" && !failed.Swap(true) {
					t.Error(complaint)
				}
			}
		})
	}
	wg.Wait()
	if failed.Load() {
		t.FailNow()
	}
}

// TestSweep: every request is asked for once, and the first complaint ends the sweep.
func TestSweep(t *testing.T) {
	all := make([]int, 1000)
	for n := range all {
		all[n] = n
	}
	asked := make([]atomic.Int64, len(all))
	sweep(t, all, 7, func(n int) string {
		asked[n].Add(1)
		return ""
	})
	for n := range asked {
		if got := asked[n].Load(); got != 1 {
			t.Errorf("request %d was asked for %d times", n, got)
		}
	}
}

// TestFmtOutOfMemory is the same sweep over the command fmt of step 42.4. The
// test TestOutOfMemory of tools/fmt runs the command (the listing, the diff and
// the rewriting, over a directory with a file that has a mistake) with an
// allocator that refuses the request that the variable FMT_OOM names; the
// arenas of the command take small chunks in it, so that most blocks of the
// parser and the printer are requests of their own. The test is started by
// "varemara test -run TestOutOfMemory tools/fmt" once for each request that it
// is asked to refuse, and the answer must be the panic "out of memory" and the
// exit code 2 every time, never another message; FMT_OOM=count says how many
// requests there are, and a number past the last one is a run that passes, in
// which the leak check of the test framework found nothing left. Natively every
// request is refused in turn (the whole sweep takes a few seconds), and with gcc and its sanitizers, which builds the
// test again each time, the first and the last request, the middle one and the
// run that refuses none.
func TestFmtOutOfMemory(t *testing.T) {
	sweepPackageOutOfMemory(t, filepath.Join("..", "..", "tools", "fmt"), "FMT_OOM", "TestOutOfMemory", 100)
}

// TestVetOutOfMemory is the same sweep over the command vet of step 42.9. The test
// TestOutOfMemory of tools/vet loads a small package that imports a small library
// (testdata/library), checks it with twelve of the checks and writes the findings, with an
// allocator that refuses the request that the variable VET_OOM names; the arena of the
// command takes small chunks in it, so that most blocks of the loader, the checker and the
// checks are requests of their own.
func TestVetOutOfMemory(t *testing.T) {
	sweepPackageOutOfMemory(t, filepath.Join("..", "..", "tools", "vet"), "VET_OOM", "TestOutOfMemory", 500)
}

// TestTypesOutOfMemory is the same sweep over the leaves of the checker in Varemara
// (step 42.5, part A): the test TestOutOfMemory of std/vare/types makes types, scopes,
// strings of types and of expressions and sizes with an allocator that refuses the request
// that TYPES_OOM names, and the one of std/vare/types/internal/constant does the same
// with constants (CONST_OOM): the panic "out of memory", exit code 2 and nothing else,
// for each request. Part B adds the check of two packages of declarations,
// TestCheckOutOfMemory (CHECK_OOM, 1,328 requests, every one natively), and step 42.6 part A
// four programs of expressions to it (6,631 requests); step 42.7 part C adds TestLoadOutOfMemory of
// std/vare/load (LOAD_OOM); step 42.8 TestRoutesOutOfMemory of std/vare/routes (ROUTES_OOM).
func TestTypesOutOfMemory(t *testing.T) {
	t.Run("types", func(t *testing.T) {
		sweepPackageOutOfMemory(t, filepath.Join("..", "..", "std", "vare", "types"), "TYPES_OOM", "TestOutOfMemory", 50)
	})
	t.Run("constant", func(t *testing.T) {
		sweepPackageOutOfMemory(t, filepath.Join("..", "..", "std", "vare", "types", "internal", "constant"), "CONST_OOM", "TestOutOfMemory", 50)
	})
	t.Run("check", func(t *testing.T) {
		sweepPackageOutOfMemory(t, filepath.Join("..", "..", "std", "vare", "types"), "CHECK_OOM", "TestCheckOutOfMemory", 5000)
	})
	// Step 42.8: the call graph, the check of route literals, the trees and the routes of a
	// program of its own (testdata/pass).
	t.Run("routes", func(t *testing.T) {
		sweepPackageOutOfMemory(t, filepath.Join("..", "..", "std", "vare", "routes"), "ROUTES_OOM", "TestRoutesOutOfMemory", 500)
	})
	// Step 42.7 part C: loading three programs (two modules with several packages, and a program
	// of the repository that imports a package of the library).
	t.Run("load", func(t *testing.T) {
		sweepPackageOutOfMemory(t, filepath.Join("..", "..", "std", "vare", "load"), "LOAD_OOM", "TestLoadOutOfMemory", 300)
	})
}

// sweepPackageOutOfMemory is the sweep of the test named test (TestOutOfMemory, or the
// like) of the package in dir (see TestFmtOutOfMemory); least is the fewest requests that
// the count may be.
func sweepPackageOutOfMemory(t *testing.T, dir, env, test string, least int) {
	sweepPackageOutOfMemoryTolerating(t, dir, env, test, least, 0, "out of memory")
}

// sweepPackageOutOfMemoryTolerating is the sweep with two differences for a command that
// waits for a process: the last tolerated requests are those of a failure value that the
// runtime makes when the command fails ("fail Exit(...)" in os/exec.Cmd.Wait), which the
// command discards, so that a run that refuses one of them goes on; and the panic of a
// request may also have the text alternative (time.AfterFunc has its own: "time: AfterFunc:
// out of memory"), besides "out of memory".
func sweepPackageOutOfMemoryTolerating(t *testing.T, dir, env, test string, least, tolerated int, alternative string) {
	testutil.NeedRuntime(t)
	compiler := testutil.BuildCompiler(t)
	cache := t.TempDir()
	host, err := build.NewToolHost(compiler, filepath.Join(cache, "varemara"))
	if err != nil {
		t.Fatal(err)
	}
	stdDir, err := host.Std()
	if err != nil {
		t.Fatal(err)
	}
	testEnv := slices.Clip(append(host.Env(stdDir), "XDG_CACHE_HOME="+cache, "ASAN_OPTIONS=detect_leaks=0"))

	type variant struct {
		name  string
		build build.Options
		jobs  int // so many requests at once
		pick  func(requests int) []int
	}
	variants := []variant{{"native", build.Options{Backend: build.BackendNative}, sweepJobs(), func(requests int) []int {
		var picked []int
		for n := range requests {
			picked = append(picked, n)
		}
		return picked
	}}}
	if ccs := testutil.CCs(t); len(ccs) > 0 && !testing.Short() {
		variants = append(variants, variant{ccs[0] + "-sanitize", build.Options{Backend: build.BackendC, CC: ccs[0], Sanitize: true}, 1, func(requests int) []int {
			return []int{0, 1, requests / 2, requests - 1 - tolerated}
		}})
	}
	for _, v := range variants {
		t.Run(v.name, func(t *testing.T) {
			if v.name == "native" {
				testutil.NeedNative(t)
			}
			// The command is ended by the panic in most runs, so what a test of the package
			// makes in the temporary directory (tools/fuzz makes a directory and a program) is not
			// removed by its defers: the directory is one of this test, which removes it.
			tmp := t.TempDir()
			// A sweep changes the environment of the test program. Build it once so
			// the time spent compiling a large package does not count against a run.
			buildCtx, cancelBuild := context.WithTimeout(context.Background(), 15*time.Minute)
			defer cancelBuild()
			opts := v.build
			opts.Dir = dir
			opts.Test = true
			opts.Output = filepath.Join(tmp, build.ProgramOutput("oom", ""))
			opts.Context = buildCtx
			res, err := build.Build(opts)
			if err != nil {
				t.Fatal(err)
			}
			if res.Diags.Len() != 0 {
				var diag bytes.Buffer
				if err := res.Diags.Print(&diag, res.Set); err != nil {
					t.Fatal(err)
				}
				t.Fatalf("building allocation sweep: %s", &diag)
			}
			run := func(oom string) (stdout, stderr string, exit int) {
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
				defer cancel()
				cmd := exec.CommandContext(ctx, opts.Output, "-v", "-run", test)
				cmd.Dir = dir
				cmd.Env = append(testEnv, env+"="+oom, "TMPDIR="+tmp, testutil.AsanNoLeaks())
				var out, errOut bytes.Buffer
				cmd.Stdout, cmd.Stderr = &out, &errOut
				err := cmd.Run()
				if ctx.Err() != nil {
					return out.String(), errOut.String() + ctx.Err().Error(), -1
				}
				if exited, ok := err.(*exec.ExitError); ok {
					exit = exited.ExitCode()
				} else if err != nil {
					return "", err.Error(), -1 // no answer that a caller asks for
				}
				if testutil.TimedOut(cmd.ProcessState) {
					fmt.Fprintf(&errOut, "[ended after %d s]\n", compileLimit)
				}
				exit = testutil.ExitCode(cmd.ProcessState)
				return out.String(), errOut.String(), exit
			}

			counted, stderr, exit := run("count")
			_, after, found := strings.Cut(counted, env+"_COUNT=")
			requests, err := strconv.Atoi(strings.TrimSpace(strings.SplitN(after, "\n", 2)[0]))
			if !found || err != nil || exit != 0 || requests < least || strings.Contains(counted, "leak:") {
				t.Fatalf("%s=count: exit code %d, stdout %q, stderr %q", env, exit, counted, stderr)
			}
			t.Logf("%d requests", requests)
			sweep(t, v.pick(requests-tolerated), v.jobs, func(n int) string {
				stdout, stderr, exit := run(strconv.Itoa(n))
				refused := strings.HasPrefix(stderr, "panic: out of memory\n") || strings.HasPrefix(stderr, "panic: "+alternative+"\n")
				if exit != 2 || strings.Contains(stdout, "PASS") || !refused || strings.Count(stderr, "panic:") != 1 {
					return fmt.Sprintf("request %d refused: exit code %d, stdout %q, stderr %q", n, exit, stdout, stderr)
				}
				return ""
			})
			stdout, stderr, exit := run(strconv.Itoa(requests))
			if exit != 0 || !strings.Contains(stdout, env+"_DONE: no request was refused") || stderr != "" {
				t.Errorf("no request refused: exit code %d, stdout %q, stderr %q", exit, stdout, stderr)
			}
		})
	}
}

// TestDocOutOfMemory is the same sweep over the command doc of step 42.10. The test
// TestOutOfMemory of tools/doc reads a package with every kind of declaration and writes its
// text, the text of a method with what it can't do, and the pages of the module, with an
// allocator that refuses the request that the variable DOC_OOM names; the arena of the command
// takes small chunks in it, so that most blocks of the loader, the checker, the reading of the
// package and the printer are requests of their own.
func TestDocOutOfMemory(t *testing.T) {
	sweepPackageOutOfMemory(t, filepath.Join("..", "..", "tools", "doc"), "DOC_OOM", "TestOutOfMemory", 1000)
}

// TestFuzzOutOfMemory is the same sweep over tools/fuzz (step 42.11): the test TestOutOfMemory
// of the package starts the tool against a worker (testdata/fakeworker) that does not
// fail and one that does, in an arena whose chunks are small, with an allocator that refuses
// the request that FUZZ_OOM names. The last request is the failure value of the Wait of the
// worker that was killed, which the tool discards (stop in worker.vare), so that its
// refusal is not a panic; and the timer of an input is time.AfterFunc, whose panic has
// its own text.
func TestFuzzOutOfMemory(t *testing.T) {
	sweepPackageOutOfMemoryTolerating(t, filepath.Join("..", "..", "tools", "fuzz"), "FUZZ_OOM", "TestOutOfMemory", 100, 1, "time: AfterFunc: out of memory")
}
