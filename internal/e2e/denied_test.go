package e2e

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/rm4n0s/varemara/internal/testutil"
)

// deniedDir has the programs of TestDenied and the tool that runs them, and
// cases.txt says what is refused in each case and what the program writes then.
const deniedDir = "../../testdata/deny"

// deniedWays are the builds that TestDenied runs, by the layer of the runtime that
// each one has.
var deniedWays = []struct {
	name, layer, cc string
	flags           []string
}{
	{"native", "linux", "", []string{"-backend", "native"}},
	{"native-libc", "libc", "gcc", []string{"-backend", "native", "-layer", "libc"}},
	{"gcc", "libc", "gcc", []string{"-backend", "c", "-cc", "gcc"}},
	{"clang", "libc", "clang", []string{"-backend", "c", "-cc", "clang"}},
}

// A deniedCase is one case of cases.txt.
type deniedCase struct {
	line    int
	layer   string // linux, libc or all
	program string // the directory of the program in deniedDir, or ""
	rules   []string
	args    []string
	want    string
}

// deniedCases reads cases.txt.
func deniedCases(t *testing.T) []deniedCase {
	t.Helper()
	text, err := os.ReadFile(filepath.Join(deniedDir, "cases.txt"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []deniedCase
	n := 0
	for line := range strings.Lines(string(text)) {
		n++
		line = strings.TrimSuffix(line, "\n")
		switch {
		case line == "" || strings.HasPrefix(line, "#"):
		case strings.HasPrefix(line, "\t"):
			if len(cases) == 0 {
				t.Fatalf("cases.txt:%d: a line of output without a case", n)
			}
			cases[len(cases)-1].want += line[1:] + "\n"
		default:
			before, args, ok := strings.Cut(line, " -- ")
			fields := strings.Fields(before)
			if !ok || len(fields) == 0 {
				t.Fatalf("cases.txt:%d: no case: %q", n, line)
			}
			c := deniedCase{line: n, rules: fields[1:], args: strings.Fields(args)}
			c.layer, c.program, _ = strings.Cut(fields[0], "/")
			cases = append(cases, c)
		}
	}
	return cases
}

// buildDeny builds the tool that refuses system calls and returns its path.
func buildDeny(t *testing.T) string {
	t.Helper()
	// The system first: where it is another one, no gcc helps.
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skipf("the tool that refuses system calls is for Linux on x86-64, and this machine is %s/%s", runtime.GOOS, runtime.GOARCH)
	}
	testutil.NeedCC(t, "gcc")
	tool := filepath.Join(t.TempDir(), "deny")
	cmd := exec.Command("gcc", "-std=gnu11", "-O1", "-Wall", "-Wextra", "-Werror", "-o", tool, filepath.Join(deniedDir, "tool", "deny.c"))
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("the tool: %v\n%s", err, out)
	}
	if out, err := exec.Command(tool, "--", "/bin/true").CombinedOutput(); err != nil {
		t.Skipf("this machine does not let a program trace another one: %v\n%s", err, out)
	}
	return tool
}

// TestDenied runs the programs of deniedDir under the tool that answers some of
// their system calls with an error (SPEC §22.8, step 31.9): no memory, no
// thread, no signal, calls that an old kernel does not have. The program goes on
// as its case says, over the Linux layer and over the C library's.
func TestDenied(t *testing.T) {
	if testing.Short() {
		t.Skip("builds programs in several ways")
	}
	tool := buildDeny(t)
	cases := deniedCases(t)
	compiler := testutil.BuildCompiler(t)
	for _, way := range deniedWays {
		t.Run(way.name, func(t *testing.T) {
			if way.cc != "" {
				testutil.NeedCC(t, way.cc)
			}
			programs := map[string]string{}
			ran := 0
			for _, c := range cases {
				if c.layer != "all" && c.layer != way.layer {
					continue
				}
				if programs[c.program] == "" {
					programs[c.program] = asanBuild(t, compiler, filepath.Join(deniedDir, c.program), way.flags...)
				}
				ran++
				t.Run(strconv.Itoa(c.line)+"-"+c.args[0], func(t *testing.T) {
					if got := runDenied(t, tool, programs[c.program], c); got != c.want {
						t.Errorf("cases.txt:%d: %s -- %s: the program writes\n%s--- want\n%s", c.line, strings.Join(c.rules, " "), strings.Join(c.args, " "), got, c.want)
					}
				})
			}
			if ran < 20 {
				t.Errorf("%d cases ran", ran)
			}
		})
	}
}

// runDenied runs the program of the case under the tool, and returns what it writes
// to both outputs and, when that is not 0, its exit code.
func runDenied(t *testing.T, tool, program string, c deniedCase) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "file"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	args := append(append([]string{}, c.rules...), "--", program)
	for _, a := range c.args {
		switch a {
		case "FILE":
			a = filepath.Join(dir, "file")
		case "NOFILE":
			a = filepath.Join(dir, "none")
		}
		args = append(args, a)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, tool, args...)
	cmd.WaitDelay = 5 * time.Second
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	err := cmd.Run()
	if ctx.Err() != nil {
		t.Fatalf("the program did not end:\n%s", out.String())
	}
	if err != nil && cmd.ProcessState == nil {
		t.Fatal(err)
	}
	if code := cmd.ProcessState.ExitCode(); code != 0 {
		out.WriteString("exit " + strconv.Itoa(code) + "\n")
	}
	return out.String()
}

// TestEvidenceRefused runs the package of tests that starts itself again under the
// tool, with evidence: a channel that cannot be written and memory that is not there
// change nothing of what the tests do.
func TestEvidenceRefused(t *testing.T) {
	if testing.Short() {
		t.Skip("builds programs in several ways")
	}
	t.Setenv("VAREMARA_TEST_DENY", buildDeny(t))
	compiler := testutil.BuildCompiler(t)
	for _, way := range deniedWays {
		t.Run(way.name, func(t *testing.T) {
			if way.cc != "" {
				testutil.NeedCC(t, way.cc)
			}
			v := testutil.Variant{Name: way.name, Flags: way.flags, Native: way.cc == ""}
			got := testutil.TestPackageWith(t, compiler, filepath.Join(deniedDir, "refused"), v, "-evidence", filepath.Join(t.TempDir(), "stream"))
			if got.Exit != 0 {
				t.Errorf("exit code %d\n%s%s", got.Exit, got.Output, got.Stderr)
			}
		})
	}
}
