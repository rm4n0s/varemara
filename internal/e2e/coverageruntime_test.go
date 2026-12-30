package e2e

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/testutil"
)

// TestCoverageRuntimeScript runs scripts/coverage-runtime.sh with -from over the
// profiles of one program, built natively over the C library and through gcc (the
// measure itself takes hours): -write puts what is not covered into the list, where
// every line needs a reason; with them the script ends with 0. It ends with 1 for a
// line that the list lacks, for one that is covered, which "sometimes" allows, and for
// a place that one of the two backends reached alone.
//
// covers: VR-2030 VR-2031 VR-2032 VR-3259
func TestCoverageRuntimeScript(t *testing.T) {
	testutil.NeedNative(t) // first: on another machine no gcc helps
	testutil.NeedCC(t, "gcc")
	compiler := testutil.BuildCompiler(t)
	repo, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	tmp := t.TempDir()
	keep := filepath.Join(tmp, "profiles")
	for way, flags := range map[string][]string{
		"libc": {"-backend", "native", "-layer", "libc"},
		"gcc":  {"-backend", "c", "-cc", "gcc"},
	} {
		if err := os.MkdirAll(filepath.Join(keep, way), 0o755); err != nil {
			t.Fatal(err)
		}
		program := asanBuild(t, compiler, filepath.Join(repo, "testdata", "run", "31.9-panics"), append(flags, "-covermode", "mcdc", "-coverpkg", "runtime")...)
		// The program starts itself for each of its cases: every process has a file of its own.
		cmd := exec.Command(program)
		cmd.Env = append(os.Environ(), "VAREMARA_COVER_FILE="+filepath.Join(keep, way, "%p.prof"))
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		// Compare the panic cases. The parent joins its stderr reader and
		// only calls CondWait if that thread has not already finished.
		parent := filepath.Join(keep, way, strconv.Itoa(cmd.Process.Pid)+".prof")
		if err := os.Remove(parent); err != nil {
			t.Fatal(err)
		}
		files, err := filepath.Glob(filepath.Join(keep, way, "*.prof"))
		if err != nil || len(files) != 30 {
			t.Fatalf("%d profiles, %v", len(files), err)
		}
		for _, f := range files {
			keepRuntime(t, f)
		}
	}
	list := filepath.Join(tmp, "uncovered.tsv")
	write := func(text string) {
		if err := os.WriteFile(list, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	run := func(args ...string) (string, int) {
		cmd := exec.Command("bash", append([]string{"scripts/coverage-runtime.sh", "-from", keep, "-list", list}, args...)...)
		cmd.Dir = repo
		cmd.Env = append(os.Environ(), "VAREMARA="+compiler, "TMPDIR="+tmp)
		out, err := cmd.CombinedOutput()
		if err != nil && cmd.ProcessState == nil {
			t.Fatal(err)
		}
		return string(out), cmd.ProcessState.ExitCode()
	}
	write("# the columns\n")
	out, code := run("-write", "libc", "gcc")
	if code != 1 || !strings.Contains(out, "no reason: std/runtime/") || strings.Contains(out, "not in the list") {
		t.Fatalf("-write: exit code %d\n%s", code, out)
	}
	text, err := os.ReadFile(list)
	if err != nil {
		t.Fatal(err)
	}
	// Some of what this program does is a matter of time: none here.
	full := strings.ReplaceAll(string(text), "\tnever\t?\n", "\tnever\tthe program does not do it\n")
	lines := strings.SplitAfter(full, "\n")
	if len(lines) < 100 || lines[0] != "# the columns\n" {
		t.Fatalf("the list has %d lines and starts with %q", len(lines), lines[0])
	}
	missing := strings.Split(lines[7], "\t")
	covered := "std/runtime/panic.vare\t1\t1\tdecision was never true: x\t"
	tests := []struct {
		name, list string
		ways       []string
		code       int
		want       string
	}{
		{"everything has its reason", full, []string{"libc", "gcc"}, 0, "the two backends reach the same over the C library\n"},
		{"a line is missing", strings.Replace(full, lines[7], "", 1), []string{"libc", "gcc"}, 1, "not covered, and not in the list: " + missing[0] + ":" + missing[1] + ":" + missing[2] + ": " + missing[3] + "\n"},
		{"a line is covered", full + covered + "never\tno test\n", []string{"libc", "gcc"}, 1, "in the list, and covered: std/runtime/panic.vare:1:1: decision was never true: x\n"},
		{"a line is covered at times", full + covered + "sometimes\ttwo threads\n", []string{"libc", "gcc"}, 0, "the two backends reach"},
		{"a word that is none", full + covered + "often\ttwo threads\n", []string{"libc", "gcc"}, 1, "no reason: std/runtime/panic.vare:1:1:"},
		{"a way that is none", full, []string{"clang"}, 2, "scripts/coverage-runtime.sh [-keep DIR]"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			write(tt.list)
			if out, code := run(tt.ways...); code != tt.code || !strings.Contains(out, tt.want) {
				t.Errorf("exit code %d, want %d and %q\n%s", code, tt.code, tt.want, out)
			}
		})
	}
	// -write again: a reason stays with its place, and a line with "sometimes" stays though it is covered.
	reason := strings.TrimSuffix(lines[7], "the program does not do it\n") + "a reason of its own\n"
	kept := strings.Replace(full, lines[7], reason, 1) + covered + "sometimes\ttwo threads\n"
	write(kept)
	if out, code := run("-write", "libc", "gcc"); code != 0 {
		t.Errorf("-write over a list with reasons: exit code %d\n%s", code, out)
	}
	if text, err = os.ReadFile(list); err != nil {
		t.Fatal(err)
	}
	if got := string(text); !strings.Contains(got, reason) || !strings.Contains(got, covered+"sometimes\ttwo threads\n") || len(got) != len(kept) {
		t.Errorf("-write has changed the reasons:\n%s", got)
	}
	// Keep just one GCC child. The script must name the difference.
	files, err := filepath.Glob(filepath.Join(keep, "gcc", "*.prof"))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files[1:] {
		if err := os.Remove(f); err != nil {
			t.Fatal(err)
		}
	}
	write(full)
	if out, code := run("libc", "gcc"); code != 1 || !strings.Contains(out, "reached by one of the two backends alone:\nstd/runtime/") {
		t.Errorf("one backend reaches more: exit code %d\n%s", code, out)
	}
}

// keepRuntime leaves the lines of the package runtime of the profile in it, as the
// script does.
func keepRuntime(t *testing.T, name string) {
	t.Helper()
	text, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	for line := range strings.Lines(string(text)) {
		if strings.HasPrefix(line, "mode: ") || strings.HasPrefix(line, "std/runtime/") {
			b.WriteString(line)
		}
	}
	if err := os.WriteFile(name, []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
}
