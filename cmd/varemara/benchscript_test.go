package main

import (
	"context"
	stderrors "errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

// needBench skips a test that measures where scripts/bench-compile.sh lacks what
// it needs.
func needBench(t *testing.T) {
	t.Helper()
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skipf("scripts/bench-compile.sh was not run with the real compiler: the native backend writes programs for linux/amd64, and this machine is %s/%s (go test ./scripts runs it, without -debug, with a compiler in its place)", runtime.GOOS, runtime.GOARCH)
	}
	for _, tool := range []string{"gcc", "readelf", "/usr/bin/time", "go"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s is not installed: scripts/bench-compile.sh cannot run", tool)
		}
	}
}

// benchScript runs scripts/bench-compile.sh with the arguments, in the
// repository, and returns what it wrote to the standard output.
func benchScript(t *testing.T, args ...string) (string, error) {
	t.Helper()
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("bash is not installed: scripts/bench-compile.sh cannot run")
	}
	// It takes about a minute, and many times that on a machine that has much else to do.
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "bash", append([]string{"../../scripts/bench-compile.sh"}, args...)...)
	out, err := cmd.Output()
	return string(out), err
}

// tableRows returns the cells of the rows of the tables of the output that
// start with the first cell given.
func tableRows(output, first string) [][]string {
	var rows [][]string
	for _, line := range strings.Split(output, "\n") {
		if !strings.HasPrefix(line, "| "+first+" |") {
			continue
		}
		var cells []string
		for _, c := range strings.Split(strings.Trim(line, "|"), "|") {
			cells = append(cells, strings.TrimSpace(c))
		}
		rows = append(rows, cells)
	}
	return rows
}

// TestBenchCompileDebug runs the script with -debug to its end with one small
// program (step 43.3): a row of sizes and a row of times for each way of
// building, the executable with debug information larger than the one without,
// and the stages of the native build.
func TestBenchCompileDebug(t *testing.T) {
	needBench(t)
	out, err := benchScript(t, "-debug", "-runs", "3", "-c-runs", "1", "-warmup", "0", "100")
	if err != nil {
		t.Fatalf("scripts/bench-compile.sh -debug: %v\n%s", err, out)
	}
	rows := tableRows(out, "100")
	// Three ways of building, in the table of sizes and in the one of times.
	if len(rows) != 6 {
		t.Fatalf("%d rows for the program of 100 functions, want 6:\n%s", len(rows), out)
	}
	builds := []string{"native, cold cache", "C, `gcc -O0`", "C, `gcc -O2`"}
	for i, build := range builds {
		sizes, times := rows[i], rows[3+i]
		if sizes[1] != build || times[1] != build {
			t.Errorf("the rows %d name %q and %q, want %q", i, sizes[1], times[1], build)
		}
		// The sizes: without, with, added, added share, in the sections of
		// the debug information.
		without, _ := strconv.Atoi(sizes[2])
		with, _ := strconv.Atoi(sizes[3])
		inSections, _ := strconv.Atoi(sizes[6])
		if without <= 0 || with <= without || inSections <= 0 {
			t.Errorf("%s: the executable is %s KB without and %s with debug information, %s KB of it in sections", build, sizes[2], sizes[3], sizes[6])
		}
		// The times: the runs, the median with its range for each, the load.
		wall := regexp.MustCompile(`^[0-9]+ \([0-9]+ to [0-9]+\)$`)
		load := regexp.MustCompile(`^[0-9]+\.[0-9]+ to [0-9]+\.[0-9]+$`)
		wantRuns := "3"
		if i > 0 {
			wantRuns = "1"
		}
		if times[2] != wantRuns || !wall.MatchString(times[3]) || !wall.MatchString(times[4]) || !load.MatchString(times[8]) || times[9] == "" {
			t.Errorf("%s: the row of times is %q", build, times)
		}
	}
	// A row with one run has no spread to speak of, and says so.
	if !strings.Contains(rows[4][9], "only 1 run") {
		t.Errorf("a row of one run is %q, want it called noisy", rows[4][9])
	}
	stages := tableRows(out, "total")
	if len(stages) != 1 || len(stages[0]) != 4 {
		t.Errorf("the table of stages has the rows %q", stages)
	}
	for _, stage := range []string{"parse", "check", "lower", "generate", "link", "write"} {
		if len(tableRows(out, stage)) != 1 {
			t.Errorf("the table of stages has no row for %s:\n%s", stage, out)
		}
	}
}

// TestBenchCompile runs the script as it was before, with one run and the
// smallest program: a row for each of four ways of building, and the stages.
func TestBenchCompile(t *testing.T) {
	needBench(t)
	out, err := benchScript(t, "-runs", "1", "-warmup", "0", "100")
	if err != nil {
		t.Fatalf("scripts/bench-compile.sh: %v\n%s", err, out)
	}
	rows := tableRows(out, "100")
	if len(rows) != 4 {
		t.Fatalf("%d rows for the program of 100 functions, want 4:\n%s", len(rows), out)
	}
	for i, build := range []string{"native, cold cache", "native, warm cache", "C, `gcc -O0`", "C, `gcc -O2`"} {
		if rows[i][1] != build || !regexp.MustCompile("^`-?[0-9]+`$").MatchString(rows[i][5]) || rows[i][5] != rows[0][5] {
			t.Errorf("row %d is %q, want %q and the same number printed by every build", i, rows[i], build)
		}
	}
	if len(tableRows(out, "total")) != 1 {
		t.Errorf("no row of stages for the total:\n%s", out)
	}
	// Since step 43.1 "build" writes debug information unless it is told not
	// to; the tables of step 14.7 are of builds without it, so each executable
	// is as large as the one that "build -no-debug" writes, and no larger.
	program := filepath.Join(t.TempDir(), "bench100")
	if code, _, stderr := runCommand("dev", "gen-bench", "-funcs", "100", "-o", program); code != exitOK {
		t.Fatalf("dev gen-bench: exit %d, %s", code, stderr)
	}
	for i, flags := range [][]string{{"-backend", "native"}, {"-backend", "native"}, {"-backend", "c", "-cc", "gcc"}, {"-backend", "c", "-cc", "gcc", "-release"}} {
		exe := filepath.Join(t.TempDir(), "program")
		args := append(append([]string{"build", "-no-debug", "-no-cache"}, flags...), "-o", exe, program)
		if code, _, stderr := runCommand(args...); code != exitOK {
			t.Fatalf("build %q: exit %d, %s", flags, code, stderr)
		}
		info, err := os.Stat(exe)
		if err != nil {
			t.Fatal(err)
		}
		if want := strconv.FormatInt(info.Size()/1024, 10); rows[i][3] != want {
			t.Errorf("%s: the executable is %s KB, and %s KB with -no-debug: the script builds with debug information", rows[i][1], rows[i][3], want)
		}
	}
}

// TestBenchCompileTarget compares the native build for Windows with the one for this machine
// (step 49.4), which needs no other tool: a row for each.
func TestBenchCompileTarget(t *testing.T) {
	needsNative(t)
	out, err := benchScript(t, "-target", "windows/amd64", "-ways", "native", "-runs", "2", "-warmup", "0", "100")
	if err != nil {
		t.Fatalf("scripts/bench-compile.sh -target: %v\n%s", err, out)
	}
	rows := tableRows(out, "100")
	if len(rows) != 2 {
		t.Fatalf("%d rows for the program of 100 functions, want 2:\n%s", len(rows), out)
	}
	for i, name := range []string{"native, this machine", "native, `windows/amd64`"} {
		kb, _ := strconv.Atoi(rows[i][6])
		if row := strings.Join(rows[i], "|"); rows[i][1] != name || kb < 50 || !regexp.MustCompile(`^100\|[^|]*\|2\|\d+ \(\d+ to \d+\)\|\d+\|\d+\|\d+\|[\d.]+ to [\d.]+$`).MatchString(row) {
			t.Errorf("the row %d is %q, want one of %q", i, row, name)
		}
	}
}

// TestBenchCompileUsage says that a flag that is not a flag of the script, and
// a number that is not a number, are refused with the usage.
func TestBenchCompileUsage(t *testing.T) {
	for _, args := range [][]string{{"-nonsense"}, {"-targets", "-debug"}, {"-targets", "-target", "windows/amd64"}, {"-runs", "many"}, {"-runs"}, {"-runs", "0", "100"}, {"-debug", "-ways", "clang"}, {"-debug", "-ways", "native,"}, {"-ways"}, {"-target"}, {"-target", "windows"}, {"-debug", "-target", "windows/amd64"}} {
		out, err := benchScript(t, args...)
		var exit *exec.ExitError
		if err == nil || !stderrors.As(err, &exit) || exit.ExitCode() != 2 {
			t.Errorf("%q: %v\n%s, want the exit code 2", args, err, out)
		}
	}
}

// TestBenchCompileWays measures only the native way with -ways: a row of sizes
// and one of times, and the stages.
func TestBenchCompileWays(t *testing.T) {
	needBench(t)
	out, err := benchScript(t, "-debug", "-runs", "3", "-ways", "native", "-warmup", "0", "100")
	if err != nil {
		t.Fatalf("scripts/bench-compile.sh -debug -ways native: %v\n%s", err, out)
	}
	rows := tableRows(out, "100")
	if len(rows) != 2 || rows[0][1] != "native, cold cache" || rows[1][1] != "native, cold cache" || rows[1][2] != "3" {
		t.Errorf("the rows of the program of 100 functions are %q", rows)
	}
	if strings.Contains(out, "gcc") || len(tableRows(out, "total")) != 1 {
		t.Errorf("a way that was not asked for is in the output, or the stages are not:\n%s", out)
	}
}

// TestBenchRunNoDebug: every build of scripts/bench-run.sh is a build without
// debug information, which the tables of step 18.2 are of (the script itself
// runs for an hour, so its lines are read, not run).
func TestBenchRunNoDebug(t *testing.T) {
	data, err := os.ReadFile("../../scripts/bench-run.sh")
	if err != nil {
		t.Fatal(err)
	}
	builds := 0
	for n, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "#") || !regexp.MustCompile(`"\$1?"? build |"\$varemara" build `).MatchString(line) {
			continue
		}
		builds++
		if !strings.Contains(line, "-no-debug") {
			t.Errorf("scripts/bench-run.sh:%d builds with debug information: %s", n+1, strings.TrimSpace(line))
		}
	}
	if builds != 3 {
		t.Errorf("%d lines of builds in scripts/bench-run.sh, want 3 (the warm-up, a program, all programs)", builds)
	}
}

// TestBenchCompileTargets runs the script with -targets: a row for each processor that the
// native backend writes programs for, whose programs print the same.
func TestBenchCompileTargets(t *testing.T) {
	for _, tool := range []string{"qemu-aarch64-static", "qemu-riscv64-static"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s is not installed", tool)
		}
	}
	out, err := benchScript(t, "-targets", "-runs", "3", "-warmup", "0", "100")
	if err != nil {
		t.Fatalf("scripts/bench-compile.sh -targets: %v\n%s", err, out)
	}
	rows := tableRows(out, "100")
	if len(rows) != 3 {
		t.Fatalf("%d rows for the program of 100 functions, want 3:\n%s", len(rows), out)
	}
	number := regexp.MustCompile(`^[1-9][0-9.]*$`)
	for i, target := range []string{"linux/amd64", "linux/arm64", "linux/riscv64"} {
		row := rows[i]
		if row[1] != "`"+target+"`" || !number.MatchString(row[2]) || !number.MatchString(row[5]) || row[6] == "``" || row[6] != rows[0][6] {
			t.Errorf("row %d is %q, want %s, a time, a size and the same number printed by each", i, row, target)
		}
		if i > 0 && row[5] == rows[0][5] {
			t.Errorf("the executable for %s is as large as the one for linux/amd64", target)
		}
	}
}
