package e2e

import (
	"bytes"
	"context"
	"debug/elf"
	"debug/macho"
	stderrors "errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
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

// plainCC returns the C compiler of the variant that is built without a flag, for a
// test that has native variants too: gcc, or clang on a machine whose gcc is clang.
// It is gcc where there is none, so that testutil.NeedCC skips that variant alone.
func plainCC(t *testing.T) string {
	t.Helper()
	if list := testutil.CCs(t); len(list) > 0 {
		return list[0]
	}
	return "gcc"
}

// asanBuild builds the program in dir with the flags and returns the path of
// the executable.
func asanBuild(t *testing.T, compiler, dir string, flags ...string) string {
	t.Helper()
	program := filepath.Join(t.TempDir(), "program")
	args := append([]string{"build", "-o", program}, flags...)
	args = append(args, dir)
	cmd := testutil.CompilerCommand(t, compileLimit, compiler, args...)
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
	cmd.Env = append(os.Environ(), testutil.AsanLeaks())
	err := cmd.Run()
	if ctx.Err() != nil {
		t.Fatalf("case %s did not end in 60 s\nstderr:\n%s", name, errOut.String())
	}
	if err != nil && cmd.ProcessState == nil {
		t.Fatalf("case %s cannot be run: %v", name, err)
	}
	return out.String(), errOut.String(), cmd.ProcessState.ExitCode()
}

// An asanWay is a way to build a program with the address sanitizer.
type asanWay struct {
	name, cc string
	flags    []string
}

// asanWays are the ways through each C compiler, and one in the checked mode,
// whose validator reads the C of such a build too (SPEC §22.4).
func asanWays() []asanWay {
	return []asanWay{
		{"gcc", "gcc", []string{"-backend", "c", "-cc", "gcc", "-sanitize"}},
		{"clang", "clang", []string{"-backend", "c", "-cc", "clang", "-sanitize"}},
		{"gcc-checked", "gcc", []string{"-backend", "c", "-cc", "gcc", "-sanitize", "-checked"}},
	}
}

// TestAsanHooks runs each case of the program built through C with the
// address sanitizer, with gcc and with clang, and in the checked mode. A case that is legal must end
// with 0, print what it reads and have no report. A case that reads or writes
// a poisoned range must end in the category use-after-poison of the sanitizer,
// with the kind and size of the access and the function that made it: a crash
// alone, a clean exit or the whole log are no evidence (the addresses are not
// compared). A toolchain that is not there skips its test.
// covers c: VR-3178
func TestAsanHooks(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the program with the sanitizers")
	}
	testutil.NeedRuntime(t)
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
	for _, w := range asanWays() {
		t.Run(w.name, func(t *testing.T) {
			testutil.NeedCC(t, w.cc)
			program := asanBuild(t, compiler, asanProgram, w.flags...)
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
					for _, want := range append([]string{"AddressSanitizer: use-after-poison", c.access}, reportedNames(t, c.in, "main.vare")...) {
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
// every way that must not have it: plain C, optimized C, the thread sanitizer,
// the checked mode and the native backend. The hooks do nothing there, so every case, also the
// ones that read what is marked in the sanitized build, ends with 0 and says
// "sanitized false"; and the executable has no reference to the sanitizer.
func TestAsanHooksOff(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the program in several ways")
	}
	testutil.NeedRuntime(t)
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
		{"gcc-checked", "gcc", []string{"-backend", "c", "-cc", "gcc", "-checked"}},
		{"clang-checked-threads", "clang", []string{"-backend", "c", "-cc", "clang", "-sanitize-threads", "-checked"}},
		{"native", "", []string{"-backend", "native"}},
		// A native program that uses C stands on the C library: its start file
		// has the hooks (internal/build).
		{"native-libc", "gcc", []string{"-backend", "native", "-layer", "libc"}},
	}
	cases := []string{"restored", "neighbours", "zero", "stale-read", "stale-write", "inside"}
	for _, w := range ways {
		t.Run(w.name, func(t *testing.T) {
			if slices.Contains(w.flags, "native") {
				testutil.NeedNative(t)
			}
			if w.cc != "" {
				testutil.NeedCC(t, w.cc)
			}
			if slices.Contains(w.flags, "-sanitize-threads") {
				testutil.NeedThreadSanitizer(t, w.cc)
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
	testutil.NeedNative(t)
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
		cmd := testutil.CompilerCommand(t, compileLimit, compiler, append(args, asanProgram)...)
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
	data, err := os.ReadFile(program)
	if err != nil {
		t.Fatal(err)
	}
	all, err := symbolNames(data)
	if err != nil {
		t.Fatalf("%s: %v", program, err)
	}
	return slices.DeleteFunc(all, func(name string) bool { return !strings.Contains(name, "__asan") })
}

// symbolNames returns the names of the symbols of an executable of Linux, from
// both of its tables, or of macOS, whose one table has those of its libraries
// too.
func symbolNames(program []byte) ([]string, error) {
	var names []string
	if !bytes.HasPrefix(program, []byte(elf.ELFMAG)) {
		f, err := macho.NewFile(bytes.NewReader(program))
		if err != nil {
			return nil, err
		}
		if f.Symtab != nil {
			for _, s := range f.Symtab.Syms {
				names = append(names, s.Name)
			}
		}
		return names, nil
	}
	f, err := elf.NewFile(bytes.NewReader(program))
	if err != nil {
		return nil, err
	}
	for _, table := range []func() ([]elf.Symbol, error){f.Symbols, f.DynamicSymbols} {
		symbols, err := table()
		if err != nil && !stderrors.Is(err, elf.ErrNoSymbols) {
			return nil, err
		}
		for _, s := range symbols {
			names = append(names, s.Name)
		}
	}
	return names, nil
}

// TestAsanSymbols: the symbols of the address sanitizer are found in what the C
// compiler of this machine writes with it, and not in what it writes without,
// so that TestAsanHooksOff looks at something. The C is not of Varemara.
func TestAsanSymbols(t *testing.T) {
	cc := testutil.AnyCC(t)
	dir := t.TempDir()
	src := filepath.Join(dir, "main.c")
	if err := os.WriteFile(src, []byte("int main(int argc, char **argv) { return argv[argc - 1][0] == 0; }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, sanitized := range []bool{true, false} {
		program := filepath.Join(dir, "plain")
		args := []string{"-o", program, src}
		if sanitized {
			program = filepath.Join(dir, "sanitized")
			args = []string{"-fsanitize=address", "-o", program, src}
		}
		if out, err := exec.Command(cc, args...).CombinedOutput(); err != nil {
			if sanitized {
				t.Skipf("%s has no address sanitizer here: %v\n%s", cc, err, out)
			}
			t.Fatalf("%s %q: %v\n%s", cc, args, err, out)
		}
		if names := asanSymbols(t, program); (len(names) > 0) != sanitized {
			t.Errorf("sanitized is %t, and the symbols of the sanitizer are %q", sanitized, names)
		}
	}
}

// reportedFile returns how a report of the address sanitizer names the file with
// the path given. On a Mac the sanitizer asks atos, a tool of the system, for the
// position of a frame, which gives the name of the file without its directory.
func reportedFile(path string) string {
	if runtime.GOOS == "darwin" {
		return filepath.Base(path)
	}
	return path
}

// reportedNames returns the names that a report of the address sanitizer has to
// have: all of them, or none on a machine where the sanitizer cannot ask for them,
// with a note in the log of the test.
func reportedNames(t *testing.T, names ...string) []string {
	t.Helper()
	if why := testutil.NoAttach(); why != "" {
		t.Logf("the report is not asked for %q: %s", names, why)
		return nil
	}
	return names
}

// TestReportedFile: a report of the address sanitizer has the file and the line of
// a #line directive as reportedFile says, so that TestAsanArena and TestAsanScoped
// ask for what this machine writes. The C is not of Varemara.
func TestReportedFile(t *testing.T) {
	if why := testutil.NoAttach(); why != "" {
		t.Skip("a report of the address sanitizer has no names of files here: " + why)
	}
	cc := testutil.AnyCC(t)
	dir := t.TempDir()
	src, program := filepath.Join(dir, "main.c"), filepath.Join(dir, "main")
	text := "#include <stdlib.h>\n#line 7 \"" + dir + "/58.2-arena/main.vare\"\n" +
		"int main(int argc, char **argv) { char *p = malloc(8); (void)argv; free(p); return p[argc]; }\n"
	if err := os.WriteFile(src, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := testutil.Timed(t, 60, cc, "-g", "-fsanitize=address", "-o", program, src).CombinedOutput(); err != nil {
		t.Skipf("%s has no address sanitizer here: %v\n%s", cc, err, out)
	}
	cmd := testutil.Timed(t, 30, program)
	cmd.Env = append(os.Environ(), testutil.AsanLeaks())
	out, err := cmd.CombinedOutput()
	if testutil.TimedOut(cmd.ProcessState) {
		t.Fatalf("%s:\n%s", testutil.ReportHangs, out)
	}
	if want := reportedFile("58.2-arena/main.vare") + ":7"; err == nil || !strings.Contains(string(out), want) {
		t.Errorf("the program ends with %v, and the report has no %q:\n%s", err, want, out)
	}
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
	testutil.NeedRuntime(t)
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
					for _, want := range append([]string{c.access}, reportedNames(t, c.in, reportedFile("58.2-arena/main.vare"))...) {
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
	testutil.NeedRuntime(t)
	compiler := testutil.BuildCompiler(t)
	cc := plainCC(t)
	ways := []struct {
		name  string
		cc    string
		flags []string
	}{
		{cc, cc, []string{"-backend", "c", "-cc", cc}},
		{"clang-release", "clang", []string{"-backend", "c", "-cc", "clang", "-release"}},
		{"clang-threads", "clang", []string{"-backend", "c", "-cc", "clang", "-sanitize-threads"}},
		{"native", "", []string{"-backend", "native"}},
	}
	for _, w := range ways {
		t.Run(w.name, func(t *testing.T) {
			if slices.Contains(w.flags, "native") {
				testutil.NeedNative(t)
			}
			if w.cc != "" {
				testutil.NeedCC(t, w.cc)
			}
			if slices.Contains(w.flags, "-sanitize-threads") {
				testutil.NeedThreadSanitizer(t, w.cc)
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
	testutil.NeedRuntime(t)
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
					for _, want := range append([]string{c.access}, reportedNames(t, c.in, reportedFile("58.3-scoped/main.vare"))...) {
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
	testutil.NeedRuntime(t)
	compiler := testutil.BuildCompiler(t)
	cc := plainCC(t)
	ways := []struct {
		name  string
		cc    string
		flags []string
	}{
		{cc, cc, []string{"-backend", "c", "-cc", cc}},
		{"clang-release", "clang", []string{"-backend", "c", "-cc", "clang", "-release"}},
		{"clang-threads", "clang", []string{"-backend", "c", "-cc", "clang", "-sanitize-threads"}},
		{"native", "", []string{"-backend", "native"}},
	}
	for _, w := range ways {
		t.Run(w.name, func(t *testing.T) {
			if slices.Contains(w.flags, "native") {
				testutil.NeedNative(t)
			}
			if w.cc != "" {
				testutil.NeedCC(t, w.cc)
			}
			if slices.Contains(w.flags, "-sanitize-threads") {
				testutil.NeedThreadSanitizer(t, w.cc)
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

// routesPackage is the package of tests whose tests access memory after its
// release (SPEC §27.4, step 58.4).
const routesPackage = "../../testdata/asan/58.4-routes"

// routesTestLimit is how long one run of routesTest may take, the build of the
// tests with the sanitizers included, beside the others.
const routesTestLimit = 15 * time.Minute

// routesTest runs "varemara test" on routesPackage with the flags, for the one
// test name, as a child with a limit of time: a report that hangs (a deadlock
// in the callback of the sanitizer) is a failure. It returns the standard
// output and the standard error output together, and the exit code.
func routesTest(t *testing.T, compiler, name string, env []string, flags ...string) (string, int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), routesTestLimit)
	defer cancel()
	args := append([]string{"test"}, flags...)
	args = append(args, "-run", name, routesPackage)
	cmd := exec.CommandContext(ctx, compiler, args...)
	cmd.WaitDelay = 5 * time.Second
	cmd.Env = append(testutil.CompilerEnv(compiler), env...)
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		t.Fatalf("varemara %s did not end in %s\n%s", strings.Join(args, " "), routesTestLimit, out)
	}
	if err != nil && cmd.ProcessState == nil {
		t.Fatalf("varemara %s cannot be run: %v", strings.Join(args, " "), err)
	}
	return string(out), cmd.ProcessState.ExitCode()
}

// TestAsanRoutes runs each test of the package of the routes with -sanitize and
// -mem-history 4, with gcc and with clang, and in the checked mode, each test in a run
// of its own, side by side since each run builds the package. A stale access must keep
// the report of the sanitizer, its category and the failing exit code, and be
// followed by the lines of SPEC §27.4: the allocation and the release of the
// block from the history, with their routes and positions, where the history
// knows the block alone (a direct read, a write through a view inside the
// block, a release on another thread, a FreeAll through an arena, a growth,
// whose release has no position), and "unavailable" where it does not (a block
// that left the history, also when another tracker made the snapshot larger,
// memory that an untracked allocation of an arena gave out again, a block of the
// C library): never the lifetime of another block. The access is
// the route of the stack of the report and the line of its position (the column
// of a report is one of the C). The control passes, and
// without -mem-history the report has nothing more.
func TestAsanRoutes(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the tests with the sanitizers, once for each test")
	}
	testutil.NeedRuntime(t)
	compiler := testutil.BuildCompiler(t)
	const file = "58.4-routes/routes.vare"
	const tests = "58.4-routes/routes_test.vare"
	cases := []struct {
		name, category, heading, allocated, released, accessed string
		env                                                    []string
	}{
		{"TestStaleRead", "heap-use-after-free", "use after free",
			"TestStaleRead->Server.Start->NewConn  " + file + ":18:9",
			"TestStaleRead->Server.Stop->Conn.Close  " + file + ":23:2",
			"TestStaleRead->work->Conn.Read  " + file + ":28", nil},
		{"TestViewWrite", "heap-use-after-free", "use after free",
			"TestViewWrite  " + tests + ":32:7",
			"TestViewWrite  " + tests + ":34:2",
			"TestViewWrite  " + tests + ":35", nil},
		{"TestThreads", "heap-use-after-free", "use after free",
			"TestThreads->NewConn  " + file + ":18:9",
			"TestThreads->TestThreads.func1->Conn.Close  " + file + ":23:2",
			"TestThreads->Conn.Read  " + file + ":28", nil},
		{"TestEvicted", "heap-use-after-free", "use after release",
			"unavailable", "unavailable",
			"TestEvicted->Conn.Read  " + file + ":28", nil},
		{"TestFreeAll", "use-after-poison", "use after freeAll",
			"TestFreeAll  " + tests + ":81:14",
			"TestFreeAll  " + tests + ":82:2",
			"TestFreeAll  " + tests + ":84", nil},
		{"TestReuse", "use-after-poison", "use after release",
			"unavailable", "unavailable",
			"TestReuse  " + tests + ":112", nil},
		{"TestGrowth", "heap-use-after-free", "use after resize",
			"TestGrowth  " + tests + ":120:7",
			"TestGrowth  unavailable",
			"TestGrowth  " + tests + ":126", nil},
		{"TestUntracked", "heap-use-after-free", "use after release",
			"unavailable", "unavailable",
			"TestUntracked  " + tests + ":134", nil},
	}
	for _, w := range asanWays() {
		t.Run(w.name, func(t *testing.T) {
			testutil.NeedCC(t, w.cc)
			flags := append([]string{"-mem-history", "4"}, w.flags...)
			t.Run("TestClean", func(t *testing.T) {
				t.Parallel()
				out, exit := routesTest(t, compiler, "TestClean", nil, flags...)
				if exit != 0 || !strings.Contains(out, "ok  \t58.4-routes\n") || strings.Contains(out, "AddressSanitizer") {
					t.Errorf("exit %d, want 0 and ok\n%s", exit, out)
				}
			})
			for _, c := range cases {
				t.Run(c.name, func(t *testing.T) {
					t.Parallel()
					out, exit := routesTest(t, compiler, c.name, c.env, flags...)
					if exit == 0 {
						t.Fatalf("a clean exit: the stale access was not reported\n%s", out)
					}
					// The route of the access comes from the names in the stack of
					// the report, and the others from the history.
					accessed := strings.Join(reportedNames(t, c.accessed), "")
					want := "\n" + c.heading + "\n" +
						"    allocated  " + c.allocated + "\n" +
						"    released   " + c.released + "\n" +
						"    accessed   " + accessed
					report := strings.Index(out, "ERROR: AddressSanitizer: "+c.category)
					lines := strings.Index(out, want)
					if report < 0 || lines < report {
						t.Fatalf("want the report of %s, then %q with its three lines\n%s", c.category, c.heading, out)
					}
					// The position of the access is the line: the column of a
					// report is one of the C.
					rest := out[lines+len(want):]
					if accessed != "" && !strings.HasPrefix(rest, "\n") {
						t.Errorf("the position of the access goes on with %q\n%s", rest[:strings.IndexByte(rest+"\n", '\n')], out)
					}
				})
			}
			t.Run("NoHistory", func(t *testing.T) {
				t.Parallel()
				out, exit := routesTest(t, compiler, "TestStaleRead", nil, w.flags...)
				if exit == 0 || !strings.Contains(out, "ERROR: AddressSanitizer: heap-use-after-free") || strings.Contains(out, "\nuse after ") {
					t.Errorf("want the report of the sanitizer and nothing more\n%s", out)
				}
			})
		})
	}
}

// oddReports is the package that gives the explanation of a report texts that no
// sanitizer here writes, through the function that the callback calls.
const oddReports = "../../testdata/asan/31.9-reports"

// TestAsanOddReports runs it with gcc and with clang: what it writes is in
// want.stderr, without the warnings of the sanitizer for the requests that are too
// large for it, and the program ends with 0, so the sanitizer finds no leak either:
// not the one of the snapshot that a larger one took the place of.
func TestAsanOddReports(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the tests with the sanitizers")
	}
	compiler := testutil.BuildCompiler(t)
	want, err := os.ReadFile(filepath.Join(oddReports, "want.stderr"))
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("ASAN_OPTIONS", "allocator_may_return_null=1")
	for _, cc := range []string{"gcc", "clang"} {
		t.Run(cc, func(t *testing.T) {
			testutil.NeedCC(t, cc)
			v := testutil.Variant{Name: cc + "-sanitize", Flags: []string{"-backend", "c", "-cc", cc, "-sanitize"}}
			got := testutil.TestPackageWith(t, compiler, oddReports, v, "-mem-history", "4")
			var lines strings.Builder
			for line := range strings.Lines(string(got.Stderr)) {
				if !strings.Contains(line, "WARNING: AddressSanitizer failed to allocate") {
					lines.WriteString(line)
				}
			}
			if got.Exit != 0 {
				t.Errorf("exit code %d:\n%s", got.Exit, got.Output)
			}
			if lines.String() != string(want) {
				t.Errorf("the program writes\n%s--- want\n%s", lines.String(), want)
			}
		})
	}
}
