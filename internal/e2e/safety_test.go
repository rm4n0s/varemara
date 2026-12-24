package e2e

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/testutil"
)

// safetyRuns are the ways in which the example examples/safety is built and started.
var safetyRuns = []struct {
	name, script, cc string
	flags            []string
}{
	{"native", "run.sh", "", nil},
	{"gcc", "run-c.sh", "gcc", nil},
	{"gcc, release", "run-c.sh", "gcc", []string{"-release"}},
	{"gcc, strict", "run-c.sh", "gcc", []string{"-strict-c"}},
	{"clang", "run-c.sh", "clang", nil},
	{"clang, release", "run-c.sh", "clang", []string{"-release"}},
	{"clang, strict", "run-c.sh", "clang", []string{"-strict-c"}},
}

// needSafety skips the test on a machine without the programs that the script needs.
func needSafety(t *testing.T, cc string) {
	t.Helper()
	tools := []string{"qemu-system-x86_64"}
	if cc != "" {
		tools = append(tools, cc, "ld")
	}
	for _, tool := range tools {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip(tool + " is not installed")
		}
	}
}

// runSafety runs a script of the example in dir and returns what the controller wrote,
// what its valve was set to, and whether it stopped by itself.
func runSafety(t *testing.T, compiler, dir, script, cc string, flags ...string) (out string, valve []byte, ok bool) {
	t.Helper()
	work := t.TempDir()
	set := filepath.Join(work, "valve")
	cmd := exec.Command(filepath.Join(dir, script), flags...)
	cmd.Env = append(os.Environ(), "VAREMARA="+compiler, "TMPDIR="+work, "XDG_CACHE_HOME="+work, "CC="+cc, "VALVE="+set)
	var text, said bytes.Buffer
	cmd.Stdout, cmd.Stderr = &text, &said
	err := cmd.Run()
	if left, err := exec.Command("pgrep", "-af", work).Output(); err == nil {
		t.Errorf("still running:\n%s", left)
	}
	valve, readErr := os.ReadFile(set)
	if readErr != nil {
		t.Fatalf("%v, %v\n%s%s", err, readErr, &text, &said)
	}
	if err != nil {
		t.Logf("%s: %v\n%s", script, err, &said)
	}
	return text.String(), valve, err == nil
}

// TestSafety builds the example with its scripts, in the checked mode, with the safety
// profile, the limit of the stack and -flow, and starts it in the emulator: it writes its
// want.txt, and the valve is where the lines say.
//
// covers: VR-2013 VR-2041 VR-3215
func TestSafety(t *testing.T) {
	compiler := testutil.BuildCompiler(t)
	dir, err := filepath.Abs(filepath.Join(examplesDir, "safety"))
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile(filepath.Join(dir, "want.txt"))
	if err != nil {
		t.Fatal(err)
	}
	// Open before the first reading and after the last, and between them what each line says.
	wantValve := []byte{1}
	for line := range strings.Lines(string(want)) {
		switch {
		case strings.HasSuffix(line, ", valve open\n"):
			wantValve = append(wantValve, 1)
		case strings.HasSuffix(line, ", valve closed\n"):
			wantValve = append(wantValve, 0)
		}
	}
	for _, tt := range safetyRuns {
		t.Run(tt.name, func(t *testing.T) {
			needSafety(t, tt.cc)
			flow := filepath.Join(t.TempDir(), "flow.json")
			out, valve, ok := runSafety(t, compiler, dir, tt.script, tt.cc, append(tt.flags, "-flow", flow)...)
			if !ok || out != string(want) {
				t.Errorf("the controller writes\n%swant\n%s", out, want)
			}
			if !bytes.Equal(valve, wantValve) {
				t.Errorf("the valve was set to %v, want %v", valve, wantValve)
			}
			text, err := os.ReadFile(flow)
			if err != nil {
				t.Fatal(err)
			}
			var file struct {
				Checked   bool
				Cycles    [][]string
				Functions []struct{ Name, Address string }
			}
			if err := json.Unmarshal(text, &file); err != nil {
				t.Fatal(err)
			}
			if !file.Checked || len(file.Cycles) > 0 {
				t.Errorf("the file of -flow has checked %v and the cycles %v", file.Checked, file.Cycles)
			}
			found := false
			for _, f := range file.Functions {
				found = found || f.Name == "main.kmain" && (f.Address != "") == (tt.cc == "")
			}
			if !found {
				t.Error("the file of -flow has no kmain, or not where it is")
			}
		})
	}
}

// TestSafetyPanic gives the controller an arena without room for a line: its handler opens
// the valve, says what happened and stops the machine.
//
// covers native: VR-2050 VR-2054
// covers c: VR-2050 VR-2054
func TestSafetyPanic(t *testing.T) {
	compiler := testutil.BuildCompiler(t)
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(filepath.Join(examplesDir, "safety"))); err != nil {
		t.Fatal(err)
	}
	const before, after = "cycleBytes = 2048\n", "cycleBytes = 16\n"
	main := filepath.Join(dir, "safety.vare")
	text, err := os.ReadFile(main)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Count(text, []byte(before)) != 1 {
		t.Fatalf("%s has no line %q", main, before)
	}
	if err := os.WriteFile(main, bytes.Replace(text, []byte(before), []byte(after), 1), 0o644); err != nil {
		t.Fatal(err)
	}
	const want = "controller started\npanic: out of memory\nroute: kmain->step->readLine\n"
	for _, tt := range safetyRuns {
		t.Run(tt.name, func(t *testing.T) {
			needSafety(t, tt.cc)
			out, valve, ok := runSafety(t, compiler, dir, tt.script, tt.cc, tt.flags...)
			if ok || out != want {
				t.Errorf("stopped by itself: %v; the controller writes\n%swant\n%s", ok, out, want)
			}
			if !bytes.Equal(valve, []byte{1, 1}) {
				t.Errorf("the valve was set to %v, want open at the start and by the handler", valve)
			}
		})
	}
}

// TestSafetyLimit: the limits of the stack in the scripts and in the README are what
// "varemara stack" says, rounded up to the next 1024, and a build with a smaller limit
// is refused. The frames of a C compiler change with its version, so of gcc's number the
// test asks only that it is below the limit.
//
// covers: VR-2033 VR-2041
func TestSafetyLimit(t *testing.T) {
	compiler := testutil.BuildCompiler(t)
	dir := filepath.Join(examplesDir, "safety")
	readme, err := os.ReadFile(filepath.Join(dir, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	inScript := regexp.MustCompile(`-stack-limit ([0-9]+) `)
	entry := regexp.MustCompile(`(?m)^kmain +([0-9]+) +kmain->`)
	for _, tt := range []struct {
		name, script, row string
		flags             []string
		exact             bool
	}{
		{"native", "run.sh", "native", []string{"-backend", "native"}, true},
		{"gcc", "run-c.sh", "C, gcc [0-9.]+", []string{"-backend", "c", "-cc", "gcc"}, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if !tt.exact {
				testutil.NeedCC(t, "gcc")
			}
			flags := append([]string{"-target", "freestanding/amd64", "-checked"}, tt.flags...)
			run := func(command string, more ...string) (string, error) {
				cmd := exec.Command(compiler, append(append([]string{command}, flags...), more...)...)
				cmd.Env = append(os.Environ(), "XDG_CACHE_HOME="+t.TempDir())
				out, err := cmd.CombinedOutput()
				return string(out), err
			}
			out, err := run("stack", dir)
			if err != nil {
				t.Fatalf("%v\n%s", err, out)
			}
			m := entry.FindStringSubmatch(out)
			if m == nil {
				t.Fatalf("no number for kmain in\n%s", out)
			}
			used, err := strconv.Atoi(m[1])
			if err != nil {
				t.Fatal(err)
			}
			script, err := os.ReadFile(filepath.Join(dir, tt.script))
			if err != nil {
				t.Fatal(err)
			}
			said := inScript.FindSubmatch(script)
			row := regexp.MustCompile(`(?m)^ +\| ` + tt.row + ` \| ([0-9]+) \| ([0-9]+) \|$`).FindSubmatch(readme)
			if said == nil || row == nil {
				t.Fatalf("%s or the README has no limit", tt.script)
			}
			limit, err := strconv.Atoi(string(said[1]))
			if err != nil {
				t.Fatal(err)
			}
			if string(row[2]) != string(said[1]) {
				t.Errorf("the README has the limit %s and %s has %d", row[2], tt.script, limit)
			}
			if used > limit {
				t.Errorf("kmain can use %d bytes, above the limit %d", used, limit)
			}
			if up := (used + 1023) / 1024 * 1024; tt.exact && (string(row[1]) != m[1] || limit != up) {
				t.Errorf("kmain can use %d bytes, so the limit is %d; the README has %s and %d", used, up, row[1], limit)
			}
			out, err = run("build", "-stack-limit", strconv.Itoa(used-1), "-o", filepath.Join(t.TempDir(), "x.o"), dir)
			if err == nil || !strings.Contains(out, fmt.Sprintf("kmain can need %d bytes of the stack", used)) {
				t.Errorf("a build with a limit of %d: %v\n%s", used-1, err, out)
			}
		})
	}
}
