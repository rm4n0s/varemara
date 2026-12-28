package main

import (
	"bytes"
	"io"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/build"
)

// TestRunAlone: a run for each test gives the report and the exit code of one program
// that runs them all. The programs are those of this machine, which can do both.
//
// covers c: VR-3384
func TestRunAlone(t *testing.T) {
	for _, tt := range []struct {
		dir  string
		args []string
	}{
		{"8.1-pass", nil},
		{"8.1-pass", []string{"-v"}},
		{"8.1-pass", []string{"-v", "-run", "Half"}},
		{"8.1-pass", []string{"-run", "Nothing"}},
		{"8.1-pass", []string{"-v", "-skip", "TestHalf"}},
		{"8.1-fail", nil},
		{"8.1-panic", []string{"-v"}}, // the second test panics, and the third does not run
		{"8.1-notests", nil},
		{"8.2-leak", nil},
		{"8.2-leak", []string{"-no-leak-check"}},
		{"8.2-clean", []string{"-mem-history", "4"}},
		{"8.2-clean", []string{"-mem-history", "4", "-no-leak-check"}}, // the program refuses the arguments
		{"8.3-untested", nil},
		{"8.3-untested", []string{"-no-ledger"}},
		{"8.3-tested", nil},                  // two tests mark the tags of the package between them
		{"37.3-outer-clash", []string{"-v"}}, // two tests have one name
		{"42.11-seeds", []string{"-v"}},
	} {
		t.Run(strings.Join(append([]string{tt.dir}, tt.args...), " "), func(t *testing.T) {
			dir := vtestData + tt.dir
			program := filepath.Join(t.TempDir(), "tests")
			res, err := build.Build(build.Options{Dir: dir, Output: program, Test: true})
			if err != nil || res.Diags.Len() > 0 {
				t.Fatalf("%v, %d mistakes", err, res.Diags.Len())
			}
			var together, togetherErr, alone, aloneErr bytes.Buffer
			want, err := runTests(t.Context(), build.Runner{}, program, dir, tt.args, nil, "", &together, &togetherErr)
			if err != nil {
				t.Fatal(err)
			}
			start := func(args []string, out io.Writer) (int, error) {
				return runTests(t.Context(), build.Runner{}, program, dir, args, nil, "", out, &aloneErr)
			}
			code, err := runAlone(start, tt.args, &alone)
			if err != nil || code != want {
				t.Errorf("exit code %d, %v, want %d", code, err, want)
			}
			if alone.String() != together.String() || aloneErr.String() != togetherErr.String() {
				t.Errorf("a run for each test says\n%s%swant\n%s%s", &alone, &aloneErr, &together, &togetherErr)
			}
		})
	}
}

// TestRunAloneFatal: a test that ends at once ends its program, after the reports of the
// tests above it, and the tests behind it run. What a case leaves out is in the SPEC.
//
// covers c: VR-3385
func TestRunAloneFatal(t *testing.T) {
	dir := vtestData + "8.1-subtests"
	program := filepath.Join(t.TempDir(), "tests")
	res, err := build.Build(build.Options{Dir: dir, Output: program, Test: true})
	if err != nil || res.Diags.Len() > 0 {
		t.Fatalf("%v, %d mistakes", err, res.Diags.Len())
	}
	var codes []int
	start := func(args []string, out io.Writer) (int, error) {
		code, err := runTests(t.Context(), build.Runner{}, program, dir, args, nil, "", out, io.Discard)
		codes = append(codes, code)
		return code, err
	}
	var out bytes.Buffer
	code, err := runAlone(start, nil, &out)
	const want = `--- FAIL: TestRect (0.00s)
    --- FAIL: TestRect/three_by_four (0.00s)
        shape_test.vare:36: Rect(3, 4) = 7, want 12
    shape_test.vare:42: the test goes on after a case that failed
    --- FAIL: TestRect/fatal (0.00s)
        shape_test.vare:44: a Fatalf ends the case, not the test above it
FAIL
FAIL	8.1-subtests
`
	if err != nil || code != 1 || out.String() != want {
		t.Errorf("exit code %d, %v, the report is\n%swant\n%s", code, err, &out, want)
	}
	if !slices.Contains(codes, 3) || codes[0] != 0 {
		t.Errorf("the runs ended with %v", codes)
	}
}

// TestRunAloneEnds: what runAlone makes of runs that end in another way.
//
// covers c: VR-3384
func TestRunAloneEnds(t *testing.T) {
	const names = "package a/b\n0 TestA\n1 TestB\n2 TestC\n\x00passed 0 1 2\n"
	for _, tt := range []struct {
		name string
		runs map[string]string // the output of the run for each test, by its number
		code map[string]int
		want string
		exit int
	}{
		{"all pass", map[string]string{"0": "\x00passed 0 1\n", "1": "said\n\x00passed 1 2\n", "2": "\x00passed 0 2\n"}, nil, "said\nPASS\nok  \ta/b\n", 0},
		{"a tag that no run marked", map[string]string{"0": "\x00passed 0 1\n", "1": "\x00passed 1 2\n", "2": "\x00passed 0 1\n"}, nil, "the tags 1\nFAIL\nFAIL\ta/b\n", 1},
		{"a test that fails", map[string]string{"0": "\x00passed 1\n", "1": "bad\n\x00failed\n", "2": "\x00passed 1\n"}, map[string]int{"1": 1}, "bad\nFAIL\nFAIL\ta/b\n", 1},
		{"a zero byte in what a test says", map[string]string{"0": "a\x00b\n\x00passed\n", "1": "\x00passed\n", "2": "\x00passed\n"}, nil, "a\x00b\nPASS\nok  \ta/b\n", 0},
		{"a test that ends its program", map[string]string{"0": "\x00passed\n", "1": "bye\n"}, map[string]int{"1": 0}, "bye\n", 0},
		{"a panic", map[string]string{"0": "x"}, map[string]int{"0": 2}, "x", 2},
	} {
		t.Run(tt.name, func(t *testing.T) {
			start := func(args []string, out io.Writer) (int, error) {
				last := args[len(args)-1]
				text, code := "", 0
				switch {
				case last == "-list-tests":
					text = names
				case args[len(args)-2] == "-untested":
					text = "the tags " + last + "\n"
				default:
					text = tt.runs[last]
					if text == "" {
						t.Errorf("the test %s ran", last)
					}
					code = tt.code[last]
				}
				_, err := io.WriteString(out, text)
				return code, err
			}
			var out bytes.Buffer
			code, err := runAlone(start, []string{"-v"}, &out)
			if err != nil || code != tt.exit || out.String() != tt.want {
				t.Errorf("exit code %d, %v, the report is\n%q, want %d and\n%q", code, err, out.String(), tt.exit, tt.want)
			}
		})
	}
}

// TestNotAlone: the flags of "varemara test" that need all the tests in one program are
// refused for a module.
//
// covers c: VR-3386
func TestNotAlone(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("there is nothing on this machine that runs a module")
	}
	for _, args := range [][]string{
		{"-bench", "."}, {"-cpuprofile", "x"}, {"-memprofile", "x"}, {"-cover"}, {"-coverprofile", "x"}, {"-evidence", "x"}, {"-fuzz", "x"},
	} {
		_, err := dispatch(append(append([]string{"test", "-target", build.TargetWasi}, args...), vtestData+"8.1-pass"), io.Discard, io.Discard)
		appErr, ok := errors.FromError(err)
		if !ok {
			t.Fatalf("%v: expected *errors.Error, got %T", args, err)
		}
		if !appErr.HasRoute("dispatch->cmdTest->checkAlone.NotAlone") || appErr.Metadata["flag"] != args[0] {
			t.Errorf("%v: %s %v", args, appErr.Route(), appErr.Metadata)
		}
	}
}
