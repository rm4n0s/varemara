package e2e

import (
	"bytes"
	"context"
	"debug/elf"
	stderrors "errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/rm4n0s/varemara/internal/testutil"
)

// asanProgram is the program of the tests of runtime.Poison and Unpoison
// (SPEC §27.4, step 58.1). It is outside testdata/run and testdata/vtest: its
// cases that read poisoned memory end in a report of the sanitizer, so each
// case is a child of its own and the clean matrix never runs them.
const asanProgram = "../../testdata/asan/58.1-poison"

// asanBuild builds the program in dir with the flags and returns the path of
// the executable.
func asanBuild(t *testing.T, compiler, dir string, flags ...string) string {
	t.Helper()
	program := filepath.Join(t.TempDir(), "program")
	args := append([]string{"build", "-o", program}, flags...)
	args = append(args, dir)
	cmd := exec.Command(compiler, args...)
	cmd.Env = testutil.CompilerEnv(compiler)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("varemara %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return program
}

// asanRun runs one case of the program as a child, with a limit of time, and
// returns its standard output, its standard error output and its exit code. A
// child that does not end in the time is a failure: a report of the sanitizer
// that hangs is not evidence of anything.
func asanRun(t *testing.T, program, name string) (stdout, stderr string, exit int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, program, name)
	cmd.WaitDelay = 5 * time.Second
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	cmd.Env = append(os.Environ(), "ASAN_OPTIONS=detect_leaks=1")
	err := cmd.Run()
	if ctx.Err() != nil {
		t.Fatalf("case %s did not end in 60 s\nstderr:\n%s", name, errOut.String())
	}
	if err != nil && cmd.ProcessState == nil {
		t.Fatalf("case %s cannot be run: %v", name, err)
	}
	return out.String(), errOut.String(), cmd.ProcessState.ExitCode()
}

// TestAsanHooks runs each case of the program built through C with the
// address sanitizer, with gcc and with clang. A case that is legal must end
// with 0, print what it reads and have no report. A case that reads or writes
// a poisoned range must end in the category use-after-poison of the sanitizer,
// with the kind and size of the access and the function that made it: a crash
// alone, a clean exit or the whole log are no evidence (the addresses are not
// compared). A toolchain that is not there skips its test.
func TestAsanHooks(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the program with the sanitizers")
	}
	compiler := testutil.BuildCompiler(t)
	clean := []struct{ name, want string }{
		{"restored", "restored 2016"},
		{"neighbours", "neighbours 1 2"},
		{"zero", "zero 0 0 0 0"},
	}
	stale := []struct{ name, access, in string }{
		{"stale-read", "READ of size 1", "main_readByte"},
		{"stale-write", "WRITE of size 1", "main_writeByte"},
		{"inside", "READ of size 1", "main_readByte"},
	}
	for _, cc := range []string{"gcc", "clang"} {
		t.Run(cc, func(t *testing.T) {
			testutil.NeedCC(t, cc)
			program := asanBuild(t, compiler, asanProgram, "-backend", "c", "-cc", cc, "-sanitize")
			// The control of the check of TestAsanHooksOff: the symbols of the
			// sanitizer are found where they are.
			if len(asanSymbols(t, program)) == 0 {
				t.Errorf("the sanitized program has no symbol of the address sanitizer")
			}
			for _, c := range clean {
				t.Run(c.name, func(t *testing.T) {
					out, errOut, exit := asanRun(t, program, c.name)
					if exit != 0 || strings.Contains(errOut, "AddressSanitizer") {
						t.Errorf("exit %d, want 0 and no report\nstdout:\n%s\nstderr:\n%s", exit, out, errOut)
					}
					// println writes to the standard error output.
					if !strings.Contains(errOut+out, "sanitized true") || !strings.Contains(errOut+out, c.want) {
						t.Errorf("want %q after \"sanitized true\"\nstdout:\n%s\nstderr:\n%s", c.want, out, errOut)
					}
				})
			}
			for _, c := range stale {
				t.Run(c.name, func(t *testing.T) {
					out, errOut, exit := asanRun(t, program, c.name)
					if exit == 0 {
						t.Fatalf("a clean exit: the access of a poisoned range was not reported\nstdout:\n%s\nstderr:\n%s", out, errOut)
					}
					for _, want := range []string{"AddressSanitizer: use-after-poison", c.access, c.in, "main.vare"} {
						if !strings.Contains(errOut, want) {
							t.Errorf("the report has no %q\nstderr:\n%s", want, errOut)
						}
					}
					if strings.Contains(errOut, "read ") && strings.Contains(out+errOut, "\nread ") {
						t.Errorf("the case went on after the access\n%s", errOut)
					}
				})
			}
		})
	}
}

// TestAsanHooksOff builds the same program without the address sanitizer, in
// every way that must not have it: plain C, optimized C, the thread sanitizer
// and the native backend. The hooks do nothing there, so every case, also the
// ones that read what is marked in the sanitized build, ends with 0 and says
// "sanitized false"; and the executable has no reference to the sanitizer.
func TestAsanHooksOff(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the program in several ways")
	}
	compiler := testutil.BuildCompiler(t)
	ways := []struct {
		name  string
		cc    string
		flags []string
	}{
		{"gcc", "gcc", []string{"-backend", "c", "-cc", "gcc"}},
		{"gcc-release", "gcc", []string{"-backend", "c", "-cc", "gcc", "-release"}},
		{"clang", "clang", []string{"-backend", "c", "-cc", "clang"}},
		{"clang-release", "clang", []string{"-backend", "c", "-cc", "clang", "-release"}},
		{"clang-threads", "clang", []string{"-backend", "c", "-cc", "clang", "-sanitize-threads"}},
		{"native", "", []string{"-backend", "native"}},
		// A native program that uses C stands on the C library: its start file
		// has the hooks (internal/build).
		{"native-libc", "gcc", []string{"-backend", "native", "-layer", "libc"}},
	}
	cases := []string{"restored", "neighbours", "zero", "stale-read", "stale-write", "inside"}
	for _, w := range ways {
		t.Run(w.name, func(t *testing.T) {
			if w.cc != "" {
				testutil.NeedCC(t, w.cc)
			}
			program := asanBuild(t, compiler, asanProgram, w.flags...)
			for _, c := range cases {
				out, errOut, exit := asanRun(t, program, c)
				if exit != 0 || !strings.Contains(out+errOut, "sanitized false") {
					t.Errorf("case %s: exit %d\nstdout:\n%s\nstderr:\n%s", c, exit, out, errOut)
				}
			}
			for _, name := range asanSymbols(t, program) {
				t.Errorf("the program has the symbol %s of the address sanitizer", name)
			}
		})
	}
}

// TestAsanHooksCache builds the program with one cache in the order sanitized
// C, native, sanitized C again, and native again: each build is what its mode
// asks, so a sanitized program never comes from the entry of a native one, or
// the other way (the cache keeps native programs only, SPEC §16.2).
func TestAsanHooksCache(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the program four times")
	}
	testutil.NeedCC(t, "gcc")
	compiler := testutil.BuildCompiler(t)
	cache := t.TempDir()
	steps := []struct {
		flags []string
		want  string
	}{
		{[]string{"-backend", "c", "-cc", "gcc", "-sanitize"}, "sanitized true"},
		{[]string{"-backend", "native"}, "sanitized false"},
		{[]string{"-backend", "c", "-cc", "gcc", "-sanitize"}, "sanitized true"},
		{[]string{"-backend", "native"}, "sanitized false"},
	}
	for i, s := range steps {
		program := filepath.Join(t.TempDir(), "poison")
		args := append([]string{"build", "-o", program}, s.flags...)
		cmd := exec.Command(compiler, append(args, asanProgram)...)
		cmd.Env = append(testutil.CompilerEnv(compiler), "XDG_CACHE_HOME="+cache)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("build %d: %v\n%s", i, err, out)
		}
		out, errOut, exit := asanRun(t, program, "zero")
		if exit != 0 || !strings.Contains(out+errOut, s.want) {
			t.Errorf("build %d (%s): exit %d, want %q\n%s%s", i, strings.Join(s.flags, " "), exit, s.want, out, errOut)
		}
	}
}

// asanSymbols returns the names of the symbols of the executable that belong
// to the address sanitizer, from its table of symbols and its table of dynamic
// symbols. A table that the executable does not have is empty.
func asanSymbols(t *testing.T, program string) []string {
	t.Helper()
	f, err := elf.Open(program)
	if err != nil {
		t.Fatal(err)
	}
	syms, err := f.Symbols()
	if err != nil && !stderrors.Is(err, elf.ErrNoSymbols) {
		t.Fatal(err)
	}
	dyn, err := f.DynamicSymbols()
	if err != nil && !stderrors.Is(err, elf.ErrNoSymbols) {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, s := range append(syms, dyn...) {
		if strings.Contains(s.Name, "__asan") {
			names = append(names, s.Name)
		}
	}
	return names
}

// arenaProgram is the program of the arenas under the address sanitizer (SPEC
// §27.4, step 58.2).
const arenaProgram = "../../testdata/asan/58.2-arena"

// arenaClean are the cases of arenaProgram that use only what the arena gives
// out, with what they print: they run clean in every build.
var arenaClean = []struct{ name, want string }{
	{"zeroed", "zeroed true 0\nzeroed used 64\n"},
	{"several", "several 807 0\n"},
	{"growth", "growth 32\n"},
	{"resize-fails", "resize fails true 48\n"},
	{"nested", "nested 64 512\n"},
	{"pool-backing", "pool backing true 7 0\n"},
	{"temp", "temp 1\n"},
}

// TestAsanArena runs each case of the program of the arenas as a child under
// the address sanitizer, with gcc and with clang. A clean case ends with 0 and
// prints what it reads: memory that the arena gives out again after Reset is
// zero and can be used whole. A stale case accesses a block after the
// operation that released it, which the case prints first (the sanitizer's
// report names the access and the allocation of the chunk, not that
// operation): its report has the category, the kind of the access and the
// function of the case. A block of the chunk that the arena keeps is
// use-after-poison (this step); a block of a chunk that went back to the heap
// is the heap's own heap-use-after-free.
func TestAsanArena(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the program with the sanitizers")
	}
	compiler := testutil.BuildCompiler(t)
	stale := []struct{ name, op, category, access, in string }{
		{"stale-reset", "released by ar.Reset()", "use-after-poison", "READ of size 1", "main_staleReset"},
		{"stale-write", "released by ar.FreeAll()", "use-after-poison", "WRITE of size 1", "main_staleWrite"},
		{"stale-twice", "released by the second ar.Reset()", "use-after-poison", "READ of size 1", "main_staleTwice"},
		{"stale-retained", "released by ar.Reset(), with two chunks given back", "use-after-poison", "READ of size 1", "main_staleRetained"},
		{"stale-extra", "released by ar.Reset(), which gave the chunk", "heap-use-after-free", "READ of size 1", "main_staleExtra"},
		{"stale-tail", "released by nothing: the bytes after the block were never given out", "use-after-poison", "READ of size 1", "main_staleTail"},
		{"stale-shrink", "released by a.Resize(p, 64, 8, 8)", "use-after-poison", "READ of size 1", "main_staleShrink"},
		{"stale-temp", "released by freeAll(context.temp)", "use-after-poison", "READ of size 1", "main_staleTemp"},
		{"stale-inner", "released by inner.Reset()", "use-after-poison", "READ of size 1", "main_staleInner"},
		{"stale-outer", "released by inner.Destroy(), then outer.Reset()", "use-after-poison", "READ of size 1", "main_staleOuter"},
		{"stale-destroy", "released by ar.Destroy()", "heap-use-after-free", "READ of size 1", "main_staleDestroy"},
	}
	for _, cc := range []string{"gcc", "clang"} {
		t.Run(cc, func(t *testing.T) {
			testutil.NeedCC(t, cc)
			program := asanBuild(t, compiler, arenaProgram, "-backend", "c", "-cc", cc, "-sanitize")
			for _, c := range arenaClean {
				t.Run(c.name, func(t *testing.T) {
					out, errOut, exit := asanRun(t, program, c.name)
					if exit != 0 || errOut != c.want {
						t.Errorf("exit %d, want 0 and %q\nstdout:\n%s\nstderr:\n%s", exit, c.want, out, errOut)
					}
				})
			}
			for _, c := range stale {
				t.Run(c.name, func(t *testing.T) {
					out, errOut, exit := asanRun(t, program, c.name)
					if exit == 0 {
						t.Fatalf("a clean exit: the stale access was not reported\nstdout:\n%s\nstderr:\n%s", out, errOut)
					}
					op := strings.Index(errOut, c.op)
					report := strings.Index(errOut, "AddressSanitizer: "+c.category)
					if op < 0 || report < op {
						t.Errorf("want %q, then a report of %s\nstderr:\n%s", c.op, c.category, errOut)
					}
					for _, want := range []string{c.access, c.in, "58.2-arena/main.vare"} {
						if !strings.Contains(errOut, want) {
							t.Errorf("the report has no %q\nstderr:\n%s", want, errOut)
						}
					}
				})
			}
		})
	}
}

// TestAsanArenaOff runs the clean cases of the program of the arenas in the
// builds without the address sanitizer, natively too: they print the same, so
// the hooks change nothing that a program sees. (The stale cases read memory
// that the heap has taken back in two of them, which is undefined without the
// sanitizer, so they are not run here.)
func TestAsanArenaOff(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the program in several ways")
	}
	compiler := testutil.BuildCompiler(t)
	ways := []struct {
		name  string
		cc    string
		flags []string
	}{
		{"gcc", "gcc", []string{"-backend", "c", "-cc", "gcc"}},
		{"clang-release", "clang", []string{"-backend", "c", "-cc", "clang", "-release"}},
		{"clang-threads", "clang", []string{"-backend", "c", "-cc", "clang", "-sanitize-threads"}},
		{"native", "", []string{"-backend", "native"}},
	}
	for _, w := range ways {
		t.Run(w.name, func(t *testing.T) {
			if w.cc != "" {
				testutil.NeedCC(t, w.cc)
			}
			program := asanBuild(t, compiler, arenaProgram, w.flags...)
			for _, c := range arenaClean {
				out, errOut, exit := asanRun(t, program, c.name)
				if exit != 0 || errOut != c.want {
					t.Errorf("case %s: exit %d, want 0 and %q\nstdout:\n%s\nstderr:\n%s", c.name, exit, c.want, out, errOut)
				}
			}
		})
	}
}

// scopedProgram is the program of the checked pools and fixed buffers (SPEC
// §27.4, step 58.3).
const scopedProgram = "../../testdata/asan/58.3-scoped"

// scopedClean are the cases of scopedProgram that use only what the
// allocators give out, and the buffers after EndCheck, with what they print:
// they run clean in every build.
var scopedClean = []struct{ name, want string }{
	{"pool-links", "pool links 640 0 6\n"},
	{"pool-resize", "pool resize 0 32 true\n"},
	{"pool-freeall", "pool freeAll 0 1\n"},
	{"fixed-blocks", "fixed blocks 5 48 0 0 true\n"},
	{"fallback", "fallback 576 0\n"},
	{"early-return", "early return 1 256\n"},
	{"heap-after", "heap after 512 512\n"},
	{"unchecked", "unchecked 0 0\n"},
}

// scopedMisuse are the cases that start a check where it cannot start: a
// panic, the same in every build.
var scopedMisuse = []struct{ name, want string }{
	{"begin-late-pool", "panic: mem: BeginCheck of a pool that has given out blocks\nroute: main->beginLatePool->Pool.BeginCheck\n"},
	{"begin-late-fixed", "panic: mem: BeginCheck of a Fixed that has given out blocks\nroute: main->beginLateFixed->Fixed.BeginCheck\n"},
	{"begin-twice", "panic: mem: BeginCheck of a pool that is checked already\nroute: main->beginTwice->Pool.BeginCheck\n"},
}

// TestAsanScoped runs each case of the program of the checked pools and fixed
// buffers as a child under the address sanitizer, with gcc and with clang. The
// clean cases end with 0 and print what they read: the links of a pool are
// followed through poisoned blocks, the blocks given out again are zero, the
// live neighbours of a freed block, the alignment and a failed resize are as
// without the check, and after EndCheck an array of the stack, after an early
// return, and a buffer of the heap are the caller's again. A stale case prints
// the operation that released the memory, then must end in use-after-poison
// with the kind of the access and the function of the case: a block of a pool
// after Free (also its link) and after FreeAll, the last block of a Fixed after
// Free, the tail that a shrink cut off, a view of a block after Reset, and the
// buffer of a StackFallback. A misuse is a panic with its route.
func TestAsanScoped(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the program with the sanitizers")
	}
	compiler := testutil.BuildCompiler(t)
	stale := []struct{ name, op, access, in string }{
		{"stale-pool", "released by a.Free(p) of the pool", "READ of size 1", "main_stalePool"},
		{"stale-pool-fresh", "released by nothing: the next block of the pool was never given out", "READ of size 1", "main_stalePoolFresh"},
		{"stale-pool-link", "released by a.Free(p) of the pool, whose link is in the block", "WRITE of size 1", "main_stalePoolLink"},
		{"stale-pool-all", "released by pool.FreeAll()", "READ of size 1", "main_stalePoolAll"},
		{"stale-fixed", "released by a.Free(p), the last block of the Fixed", "READ of size 1", "main_staleFixed"},
		{"stale-fixed-fresh", "released by nothing: the bytes after the block were never given out", "READ of size 1", "main_staleFixedFresh"},
		{"stale-tail", "released by a.Resize(p, 64, 16, 8) of the Fixed", "READ of size 1", "main_staleTail"},
		{"stale-view", "released by fx.Reset()", "READ of size 1", "main_staleView"},
		{"stale-fallback", "released by Free of the last block of the buffer of the StackFallback", "READ of size 1", "main_staleFallback"},
	}
	for _, cc := range []string{"gcc", "clang"} {
		t.Run(cc, func(t *testing.T) {
			testutil.NeedCC(t, cc)
			program := asanBuild(t, compiler, scopedProgram, "-backend", "c", "-cc", cc, "-sanitize")
			for _, c := range scopedClean {
				t.Run(c.name, func(t *testing.T) {
					out, errOut, exit := asanRun(t, program, c.name)
					if exit != 0 || errOut != c.want {
						t.Errorf("exit %d, want 0 and %q\nstdout:\n%s\nstderr:\n%s", exit, c.want, out, errOut)
					}
				})
			}
			for _, c := range scopedMisuse {
				t.Run(c.name, func(t *testing.T) {
					out, errOut, exit := asanRun(t, program, c.name)
					if exit != 2 || !strings.HasPrefix(errOut, c.want) {
						t.Errorf("exit %d, want 2 and %q\nstdout:\n%s\nstderr:\n%s", exit, c.want, out, errOut)
					}
				})
			}
			for _, c := range stale {
				t.Run(c.name, func(t *testing.T) {
					out, errOut, exit := asanRun(t, program, c.name)
					if exit == 0 {
						t.Fatalf("a clean exit: the stale access was not reported\nstdout:\n%s\nstderr:\n%s", out, errOut)
					}
					op := strings.Index(errOut, c.op)
					report := strings.Index(errOut, "AddressSanitizer: use-after-poison")
					if op < 0 || report < op {
						t.Errorf("want %q, then a report of use-after-poison\nstderr:\n%s", c.op, errOut)
					}
					for _, want := range []string{c.access, c.in, "58.3-scoped/main.vare"} {
						if !strings.Contains(errOut, want) {
							t.Errorf("the report has no %q\nstderr:\n%s", want, errOut)
						}
					}
				})
			}
		})
	}
}

// TestAsanScopedOff runs the clean cases and the misuses of the program of the
// checked pools and fixed buffers in the builds without the address sanitizer,
// natively too: they print the same, so the check changes nothing that a
// program sees.
func TestAsanScopedOff(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the program in several ways")
	}
	compiler := testutil.BuildCompiler(t)
	ways := []struct {
		name  string
		cc    string
		flags []string
	}{
		{"gcc", "gcc", []string{"-backend", "c", "-cc", "gcc"}},
		{"clang-release", "clang", []string{"-backend", "c", "-cc", "clang", "-release"}},
		{"clang-threads", "clang", []string{"-backend", "c", "-cc", "clang", "-sanitize-threads"}},
		{"native", "", []string{"-backend", "native"}},
	}
	for _, w := range ways {
		t.Run(w.name, func(t *testing.T) {
			if w.cc != "" {
				testutil.NeedCC(t, w.cc)
			}
			program := asanBuild(t, compiler, scopedProgram, w.flags...)
			for _, c := range scopedClean {
				out, errOut, exit := asanRun(t, program, c.name)
				if exit != 0 || errOut != c.want {
					t.Errorf("case %s: exit %d, want 0 and %q\nstdout:\n%s\nstderr:\n%s", c.name, exit, c.want, out, errOut)
				}
			}
			for _, c := range scopedMisuse {
				out, errOut, exit := asanRun(t, program, c.name)
				if exit != 2 || !strings.HasPrefix(errOut, c.want) {
					t.Errorf("case %s: exit %d, want 2 and %q\nstdout:\n%s\nstderr:\n%s", c.name, exit, c.want, out, errOut)
				}
			}
		})
	}
}
