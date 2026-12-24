package main

import (
	"bytes"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/rm4n0s/varemara/internal/cpu"
)

const withBenchmarks = vtestData + "25.1-bench"

// benchLine is the line of a result, as Go's benchstat reads it.
var benchLine = regexp.MustCompile(`^(Benchmark\S*?)(-\d+)?\s+(\d+)\s+([0-9.]+) ns/op(?:\s+([0-9.]+) MB/s)?(?:\s+(\d+) B/op\s+(\d+) allocs/op)?$`)

// runBench runs "varemara test" with the arguments and returns its exit
// code, its report, and the lines of results by the names of the
// benchmarks.
func runBench(t *testing.T, args ...string) (int, string, map[string][]string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := run(append([]string{"test"}, args...), &stdout, &stderr)
	if stderr.Len() > 0 {
		t.Errorf("stderr = %q, want it empty", stderr.String())
	}
	results := map[string][]string{}
	for line := range strings.Lines(stdout.String()) {
		if m := benchLine.FindStringSubmatch(strings.TrimSuffix(line, "\n")); m != nil {
			results[m[1]] = m[3:]
		}
	}
	return code, stdout.String(), results
}

// TestBench runs the benchmarks of a package natively: which ones run, and what their lines say.
// covers: VR-1343
func TestBench(t *testing.T) {
	onlyNative(t, "test", "-backend", "native", "-bench", ".", withBenchmarks+"/...")
	native := []string{"-backend", "native", "-benchtime", "100x"}
	tests := []struct {
		pattern  string
		wantCode int
		want     []string // the names that have a result
		parts    []string // of the report
	}{
		{"IndexByte", 0, []string{"BenchmarkIndexByte/64", "BenchmarkIndexByte/8"}, []string{"goos: ", "goarch: ", "pkg: 25.1-bench\n", "PASS\nok  \t25.1-bench\n"}},
		{"^BenchmarkIndexByte$/^8$|Allocs", 0, []string{"BenchmarkAllocs", "BenchmarkIndexByte/8"}, nil},
		{"Fails", 1, []string{"BenchmarkFails/not"}, []string{"find_test.vare:78: N = 1\n    find_test.vare:78: N = 100\n    find_test.vare:80: too many\n", "--- FAIL: BenchmarkFails\n", "FAIL\nFAIL\t25.1-bench\n"}},
	}
	for _, tt := range tests {
		t.Run(tt.pattern, func(t *testing.T) {
			code, report, results := runBench(t, append(native, "-bench", tt.pattern, withBenchmarks)...)
			if code != tt.wantCode || len(results) != len(tt.want) {
				t.Errorf("exit code %d, want %d:\n%s", code, tt.wantCode, report)
			}
			for _, name := range tt.want {
				if r := results[name]; r == nil || r[0] != "100" {
					t.Errorf("%s: %q", name, r)
				}
			}
			for _, part := range tt.parts {
				if !strings.Contains(report, part) {
					t.Errorf("the report has no %q:\n%s", part, report)
				}
			}
			if r := results["BenchmarkAllocs"]; r != nil && (r[3] != "32" || r[4] != "1") {
				t.Errorf("BenchmarkAllocs: %s B/op, %s allocs/op, want 32 and 1", r[3], r[4])
			}
			if r := results["BenchmarkIndexByte/8"]; r != nil && r[2] == "" {
				t.Errorf("no MB/s:\n%s", report)
			}
		})
	}

	t.Run("nothing that matches", func(t *testing.T) {
		code, report, _ := runBench(t, append(native, "-bench", "Nothing", withBenchmarks)...)
		if want := "PASS\nok  \t25.1-bench\n"; code != 0 || report != want {
			t.Errorf("exit code %d, the report:\n%swant:\n%s", code, report, want)
		}
	})
	t.Run("several packages", func(t *testing.T) {
		code, report, results := runBench(t, append(native, "-bench", "IndexByte", withBenchmarks+"/...")...)
		if code != 0 || len(results) != 2 {
			t.Errorf("exit code %d:\n%s", code, report)
		}
	})
	t.Run("a pattern that is no regular expression", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run(append(append([]string{"test"}, native...), "-bench", "a/[", withBenchmarks), &stdout, &stderr)
		if want := "testing: invalid regexp for element 1 of -bench: [ - "; code != 1 || !strings.HasPrefix(stderr.String(), want) {
			t.Errorf("exit code %d, stderr %q, want %q", code, stderr.String(), want)
		}
	})
}

// spinLine is what BenchmarkSpin logs of a run: its turns, and what its own
// clock says of the time before the timer was reset, with the timer on and
// with the timer off.
var spinLine = regexp.MustCompile(`spun (\d+) turns: setup (\d+), timed (\d+), untimed (\d+)`)

// A spinRun is one such line: the turns, and the times in nanoseconds.
type spinRun struct{ turns, setup, timed, untimed float64 }

// TestBenchTime: the runner runs the turns that the time asked for needs, and
// the time that it reports is the time with the timer on. A turn takes 200
// microseconds, and several times that on a busy machine, so no upper limit
// here is a fixed time: the turns and the time are held to what the clock of the benchmark itself measured.
// covers: VR-1397
func TestBenchTime(t *testing.T) {
	onlyNative(t, "test", "-backend", "native", "-bench", "Spin", withBenchmarks)
	const turn, asked = 200 * time.Microsecond, 20 * time.Millisecond
	for try := 1; ; try++ {
		code, report, results := runBench(t, "-backend", "native", "-bench", "Spin", "-benchtime", asked.String(), withBenchmarks)
		r := results["BenchmarkSpin"]
		logs := spinLine.FindAllStringSubmatch(report, -1)
		if code != 0 || r == nil || logs == nil {
			t.Fatalf("exit code %d:\n%s", code, report)
		}
		n, err := strconv.Atoi(r[0])
		if err != nil {
			t.Fatal(err)
		}
		ns, err := strconv.ParseFloat(r[1], 64)
		if err != nil {
			t.Fatal(err)
		}
		runs := make([]spinRun, len(logs))
		for i, line := range logs {
			var values [4]float64
			for j, s := range line[1:] {
				if values[j], err = strconv.ParseFloat(s, 64); err != nil {
					t.Fatal(err)
				}
			}
			runs[i] = spinRun{turns: values[0], setup: values[1], timed: values[2], untimed: values[3]}
		}
		last, total := runs[len(runs)-1], float64(n)*ns
		// The turns of a run are predicted from the run before it: 1.2
		// times what the time asked for needs, or one more than that run
		// had. The runner measured no less of that run than the benchmark
		// did, so a slow machine gives fewer turns, never more.
		most := 1.0
		if len(runs) > 1 {
			before := runs[len(runs)-2]
			most = max(before.turns+1, 1.2*float64(asked)*before.turns/before.timed)
		}
		if n != int(last.turns) || float64(n) > most || ns < float64(turn) || total < float64(asked) {
			t.Fatalf("%d turns of %.0f ns, want at most %.0f turns, of at least %v each, that take %v:\n%s", n, ns, most, turn, asked, report)
		}
		// The report has the time of a turn rounded, so total is within half a
		// nanosecond a turn of what was measured. What it has beyond the timed
		// parts is less than what counts when a timer does not stop or is not
		// reset. The machine may stop the program between the two clocks,
		// which is why there are three tries.
		beyond := total - last.timed
		if beyond > -float64(n) && beyond < min(last.setup, last.untimed)/2 {
			return
		}
		if try == 3 {
			t.Fatalf("the report has %.0f ns, the timer was on for %.0f ns (off for %.0f ns, reset after %.0f ns):\n%s", total, last.timed, last.untimed, last.setup, report)
		}
	}
}

// TestBenchRelease: without a backend the benchmarks are built through C with
// the optimizer.
func TestBenchRelease(t *testing.T) {
	tests := []struct {
		args    []string
		release bool
		backend string
	}{
		{[]string{"-bench", "."}, true, "c"},
		{[]string{"-bench", ".", "-cc", "clang"}, true, "c"},
		{[]string{"-bench", ".", "-backend", "native"}, false, "native"},
		{[]string{"-bench", ".", "-backend", "c"}, false, "c"},
		{[]string{"-bench", ".", "-sanitize"}, false, "c"},
	}
	for _, tt := range tests {
		opts, _, err := buildFlags("test", tt.args)
		if err != nil {
			t.Fatal(err)
		}
		if opts.Release != tt.release || opts.Backend != tt.backend || !opts.Loader.Bench {
			t.Errorf("%q: release %v, backend %s, benchmarks %v", tt.args, opts.Release, opts.Backend, opts.Loader.Bench)
		}
	}
}

// TestBenchHost: the report says the system, and the processor by the name that
// the system has for it.
func TestBenchHost(t *testing.T) {
	want := "goos: " + runtime.GOOS + "\ngoarch: " + runtime.GOARCH + "\n"
	if name := cpu.Name(); name != "" {
		want += "cpu: " + name + "\n"
	} else if runtime.GOOS == "darwin" {
		t.Error("a Mac says no name of its processor")
	}
	if got := benchHost(); got != want {
		t.Errorf("benchHost() = %q, want %q", got, want)
	}
}
