package testutil

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/rm4n0s/varemara/internal/build"
)

// wantFailFile is the file of a package with tests that must fail: its
// lines are lines of the report, in that order (docs/IMPLEMENTATION.md,
// step 8.1).
const wantFailFile = "want-fail"

// TestPackage runs "varemara test" with the compiler at the path given,
// the flags of the variant and the flags of the file "flags" of dir, on
// the package in dir, with the time limits that buildLimit and timeLimit give
// it for the build and for the run of the program of its tests, and returns
// what it did.
// print and println of the tests go to the standard error output, as in
// any program. With the flag -v the compiler says there first which backend it
// uses; that line is left out, since it is not the same in every variant. So is
// the one that a build of the checked mode has (SPEC §22.4).
func TestPackage(t testing.TB, compiler, dir string, v Variant) Outcome {
	t.Helper()
	return TestPackageWith(t, compiler, dir, v)
}

// TestPackageWith is TestPackage with more flags of "varemara test", which
// stand behind those of the file "flags".
func TestPackageWith(t testing.TB, compiler, dir string, v Variant, extra ...string) Outcome {
	t.Helper()
	NeedRuntime(t)
	var limits [2]time.Duration
	for i, text := range []string{buildLimit(dir), timeLimit(dir)} {
		seconds, err := strconv.Atoi(text)
		if err != nil {
			t.Fatalf("the time limit of %s is no number: %v", dir, err)
		}
		limits[i] = time.Duration(seconds) * time.Second
	}
	if v.Target != "" {
		limits[1] *= 4 // an emulator takes its time
	}
	return testPackageWithin(t, compiler, dir, v, limits[0], limits[1], extra...)
}

// testPackageWithin is TestPackage with the limits given. A build that is still
// going at buildLimit, or a program of tests that has run for runLimit, is
// stopped, and the exit code is 124, as that of timeout(1) was; what its
// processes were doing, with the stack of every thread of the test program, is at
// the end of its standard error output (watchdog.go): a hang and a slow run look
// alike from outside, and the report says which one it was and which part.
func testPackageWithin(t testing.TB, compiler, dir string, v Variant, buildLimit, runLimit time.Duration, extra ...string) Outcome {
	t.Helper()
	args := []string{"test"}
	args = append(args, v.Flags...)
	args = append(args, programFlags(t, dir)...)
	args = append(args, extra...)
	args = append(args, dir)
	validationCC(args, v)
	var stdout, stderr bytes.Buffer
	cmd := exec.Command(compiler, args...)
	cmd.Env = CompilerEnv(compiler)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.WaitDelay = outputDelay
	exit, report, err := runWithin(cmd, buildLimit, runLimit)
	if err != nil {
		t.Fatalf("varemara test %s cannot be started: %v", dir, err)
	}
	said := stderr.Bytes()
	if bytes.Contains(said, []byte("."+build.TagCCNotFound+"\n")) {
		t.Skip("no C compiler is installed, and this package uses C")
	}
	if noMachO(stderr.String()) {
		t.Skipf("the assembler of the compiler writes no object file for macOS on this processor yet, and this package has assembly\n%s", said)
	}
	if slices.Contains(args, "-v") && bytes.HasPrefix(said, []byte("backend: ")) {
		_, said, _ = bytes.Cut(said, []byte("\n"))
	}
	if report != "" {
		said = append(slices.Clone(said), report...)
	}
	return Outcome{Output: stdout.Bytes(), Exit: exit, Stderr: said}
}

// timeLimit returns how many seconds the program of the tests of the package in
// dir may run, counted from the moment that it starts, not from the one of the
// start of "varemara test" (QUESTIONS 680): it is the limit that detects a hang.
// A package takes seconds by itself; the suite runs many at the same time, and
// five minutes are there against a test that hangs. The packages that have a
// large build below them (largePackage) have ten. The program of std/net/http
// is the only one that runs for minutes: measured with gcc, the sanitizers and
// -no-simd (the slowest variant) it uses 280 s of user and 20 s of system time,
// and takes 330 s of wall time at a load average of 18 to 22 on 16 processors
// and 461 s at 25 to 29 (its tests are mostly one after the other, so a loaded
// machine slows it by the load); at the 50 of the fifth full run, by that
// proportion (not measured), about 900 s. Its limit is 1200. The program of
// std/vare/routes under gcc and the sanitizers takes 186 s alone and spends most
// of its end in the address sanitizer's quarantine, which gives back millions of
// blocks of the arena of the tests: at a load average of 43 (the second full run
// of M42) it had passed all its tests and was still at that end after 301 s, with
// 148 s of processor time. Its limit is 600. The program of tools/routes runs the
// command about eighty times, which loads the library each time. It takes 189 s
// with clang and 320 to 327 s with the sanitizers on a machine that is not busy,
// and at a load average of 25 (the full run of M60 to M63) it was stopped at 300 s
// in three variants. Its limit is 1200. The tests of tools/routes/internal/evidence
// load a module of the library about twenty times: with gcc and the sanitizers the
// whole variant, its build included, takes 143 s and 138 s of processor time on a
// machine that is not busy, and at a load average of 53 (the full run of M64) the
// program was stopped at 300 s with 116 s of processor time, still loading. Its
// limit is 600. In the full run of M44 (load averages of 47 to 56, the machine
// shared with the checks of the next milestone) three more were stopped: std/vare/routes
// with clang and the sanitizers at 600 s (215 s of user time; 183 s of wall time
// alone, its build included), std/encoding/xml with gcc and the sanitizers at 600 s,
// inside TestHuge (220 s of user time; 169 s alone), and std/text/template with clang
// and the thread sanitizer at 300 s (115 s of user time; 80 s alone). The first two
// have the 1200 of std/net/http, the third 600: six to seven times the time alone.
// Since M29 every limit is three times the one that is told of here (QUESTIONS 955):
// the machine runs the steps of several milestones beside a full run, at a load average
// of 130, where std/crypto/sha3 in the checked mode had 122 s of processor time in 300 s.
func timeLimit(dir string) string {
	dir = filepath.ToSlash(filepath.Clean(dir))
	for _, slow := range []string{"/std/net/http", "/tools/routes", "/std/vare/routes", "/std/encoding/xml"} {
		if strings.HasSuffix(dir, slow) {
			return "3600"
		}
	}
	if largePackage(dir) || strings.HasSuffix(dir, "/tools/routes/internal/evidence") || strings.HasSuffix(dir, "/std/text/template") {
		return "1800"
	}
	return "900"
}

// buildLimit returns how many seconds "varemara test" may take to build the program
// of the tests of the package in dir, and "varemara build" the test program in dir
// (runBuild), against a compiler that hangs. A package
// takes seconds to a minute by itself. The large ones (largePackage): with the TLS
// below net/http their tests are half a million lines of C, which takes a compiler
// about five minutes with -release or a sanitizer, and so have the packages whose
// slowest variant took more than half of the five minutes in the runs of the suite
// under load (load average 14 to 16, M41 review): internal/http2 (300 s, killed,
// with gcc and the sanitizers; 156 s alone), net/http/cookiejar (224 s),
// net/http/internal/httpcommon (197 s), encoding/xml (213 s, clang with the thread
// sanitizer) and html/template (30 to 146 s alone, clang with the thread sanitizer
// 146 s). std/net/http with gcc, the sanitizers and -no-simd, with an empty cache as
// in the suite: 191 s at a load average of 13 to 21, and more than 560 s in the
// fifth full run at a load of 50 (the test program had lived 33.6 s when the 600 s
// of the whole run were over), which is three times as much. The limit of the large
// packages is 1800 s: three times the worst build that was seen. tools/play is a server
// of net/http: with gcc and the sanitizers the variant takes 248 s by itself, its build
// included, and in the full run of M27 (load averages of 47 to 67) it was stopped at
// 600 s, still building. These limits are three times as long since M29 too.
func buildLimit(dir string) string {
	if largePackage(filepath.ToSlash(filepath.Clean(dir))) {
		return "5400"
	}
	return "1800"
}

// largePackage reports whether the package in dir (a slash-separated path) has a
// large build below it, as buildLimit says.
func largePackage(dir string) bool {
	for _, large := range []string{
		"std/net/http", "std/net/http/httptest", "std/net/http/httputil", "examples/http",
		"std/net/http/internal/http2", "std/net/http/internal/httpcommon", "std/net/http/cookiejar",
		"std/encoding/xml", "std/html/template", "tools/play",
	} {
		if strings.HasSuffix(dir, "/"+large) {
			return true
		}
	}
	return false
}

// RunTests is the harness for one package with tests in Varemara: it
// runs "varemara test" on the package in dir in every variant, each a
// subtest, and compares what it did with the files of dir:
//
//   - want-fail: the tests must fail, with the exit code 1; every line
//     of the file is a line of the report, in the order of the file, and
//     nothing is written to the standard error output;
//   - otherwise want.txt, want.exit and want.stderr, as for a program
//     that runs: the report byte for byte, the exit code (2 after a
//     panic), and lines of the standard error output.
//
// The variant of the thread sanitizer is only for a package with a file
// "tsan".
//
// With update set, want.txt is first written from what the first
// variant prints, for a package without want-fail; it must be read
// afterwards.
func RunTests(t *testing.T, compiler, dir string, variants []Variant, update bool) {
	t.Helper()
	inTable(t, variants)
	readAll(t, dir) // the compiler reads the package, not the test: see BuildCompiler
	wantFail := nonEmptyLines(readOptional(t, filepath.Join(dir, wantFailFile)))
	if update && len(variants) > 0 && wantFail == nil {
		got := TestPackage(t, compiler, dir, variants[0])
		if err := os.WriteFile(filepath.Join(dir, wantOutputFile), got.Output, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want := ReadExpectation(t, dir)
	for _, v := range variants {
		if why := LeftOut(t, v, dir); why != "" {
			t.Run(v.Name, func(t *testing.T) { t.Skip(why) })
			continue
		}
		if !v.For(dir) {
			continue
		}
		t.Run(v.Name, func(t *testing.T) {
			if v.Parallel {
				t.Parallel()
			}
			if v.Target != "" {
				if why := SkippedOn(t, v.Target, dir); why != "" {
					t.Skip(why)
				}
				if names, _ := skipWasm(t, dir); names != nil && v.Target == build.TargetWasi {
					v.Flags = append(slices.Clone(v.Flags), "-skip", strings.Join(names, ","))
				}
			}
			got := TestPackage(t, compiler, dir, v)
			if v.Native && !v.Checked { // which has no cache
				// Again, with the program that the cache has: the report
				// that is compared below is the second one.
				again := TestPackage(t, compiler, dir, v)
				if !bytes.Equal(got.Output, again.Output) || got.Exit != again.Exit {
					t.Errorf("the second run, exit code %d:\n%s--- the first, exit code %d:\n%s---", again.Exit, again.Output, got.Exit, got.Output)
				}
				got = again
			}
			if wantFail == nil {
				for _, diff := range Compare(want, got) {
					t.Error(diff)
				}
				return
			}
			if got.Exit != 1 {
				t.Errorf("exit code: got %d, want 1: the tests must fail", got.Exit)
			}
			if len(got.Stderr) > 0 {
				t.Errorf("standard error output: got\n%s--- want nothing", got.Stderr)
			}
			if missing := missingLine(wantFail, string(got.Output)); missing != "" {
				t.Errorf("the report has no line %s after the lines before it:\n%s---", strconv.Quote(missing), got.Output)
			}
		})
	}
}

// PassTests is the harness for a package whose tests must pass, a
// package of the standard library: it runs "varemara test" on the
// package in dir in every variant given, each a subtest. The exit code
// is 0, the report ends with the line "ok" of the package, and nothing
// is written to the standard error output. The library has no files for
// the harness, so the caller chooses the variants: the one of the thread
// sanitizer is for the packages that start threads.
func PassTests(t *testing.T, compiler, dir string, variants []Variant) {
	t.Helper()
	inTable(t, variants)
	readAll(t, dir)
	for _, v := range variants {
		if why := LeftOut(t, v, dir); why != "" {
			t.Run(v.Name, func(t *testing.T) { t.Skip(why) })
			continue
		}
		var extra []string
		if v.Target != "" && emulated(v.Target) {
			// In an emulator some tests leave something out (SPEC §23.5): whether every
			// tag has a test is asked by the variants for this machine.
			extra = []string{"-no-ledger"}
		}
		t.Run(v.Name, func(t *testing.T) {
			if v.Parallel {
				t.Parallel()
			}
			got := TestPackageWith(t, compiler, dir, v, extra...)
			if got.Exit != 0 {
				t.Errorf("exit code: got %d, want 0", got.Exit)
			}
			if len(got.Stderr) > 0 {
				t.Errorf("standard error output: got\n%s--- want nothing", got.Stderr)
			}
			lines := strings.Split(strings.TrimSuffix(string(got.Output), "\n"), "\n")
			if last := lines[len(lines)-1]; !strings.HasPrefix(last, "ok  \t") || got.Exit != 0 {
				t.Errorf("the tests do not pass:\n%s---", got.Output)
			}
		})
	}
}

// nonEmptyLines returns the lines of data that are not empty, and nil
// for no data at all.
func nonEmptyLines(data []byte) []string {
	var lines []string
	for _, line := range strings.Split(string(data), "\n") {
		if strings.TrimSpace(line) != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

// missingLine returns the first of the lines want that output does not
// have as a whole line after the ones before it, and "" when it has them
// all, in their order.
func missingLine(want []string, output string) string {
	have := strings.Split(output, "\n")
	at := 0
	for _, line := range want {
		found := false
		for ; at < len(have); at++ {
			if strings.TrimRight(have[at], "\r") == line {
				found = true
				at++
				break
			}
		}
		if !found {
			return line
		}
	}
	return ""
}
