package e2e

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/testutil"
)

var (
	stackMain     = regexp.MustCompile(`(?m)^main +([0-9]+) `)
	stackMeasured = regexp.MustCompile(`(?m)^stack: ([0-9]+) bytes$`)
	caseOfNames   = regexp.MustCompile(`(?m)^\tcase "([a-zA-Z0-9]+)":$`)
)

// testedStack is how many bytes of the stack a program gets the pattern on: more than
// any of the programs uses.
const testedStack = 300000

// stackPrograms returns the directories of the programs that ask for the safety profile,
// with the arguments that they run with: those of testdata/run, and the two of
// testdata/build that end in a panic of the kind that their argument names.
func stackPrograms(t *testing.T) map[string][]string {
	t.Helper()
	programs := map[string][]string{}
	mods, err := filepath.Glob("../../testdata/run/*/vare.mod")
	if err != nil {
		t.Fatal(err)
	}
	for _, mod := range mods {
		text, err := os.ReadFile(mod)
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Contains(text, []byte("\nprofile safety\n")) {
			programs[filepath.Dir(mod)] = []string{""}
		}
	}
	for _, dir := range []string{"../../testdata/build/nil", "../../testdata/build/handler"} {
		text, err := os.ReadFile(filepath.Join(dir, "main.vare"))
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range caseOfNames.FindAllSubmatch(text, -1) {
			programs[dir] = append(programs[dir], string(m[1]))
		}
	}
	return programs
}

// TestStackUsed: the stack that a program really uses is not more than "varemara stack"
// says. The start of the program writes a pattern below itself, and its end says how far
// down something else was written (VAREMARA_TEST_STACK).
//
// covers native: VR-2035 VR-2062 VR-3246
// covers c: VR-2036 VR-2038 VR-2062 VR-3246
// covers native-arm64: VR-2035 VR-2062 VR-3246
// covers native-riscv64: VR-2035 VR-2062 VR-3240 VR-3246
func TestStackUsed(t *testing.T) {
	compiler := testutil.BuildCompiler(t)
	for _, v := range []struct {
		name  string
		cc    string // the C compiler, or "" for a native program
		flags []string
	}{
		{"native", "", []string{"-backend", "native"}},
		{"native-checked", "", []string{"-backend", "native", "-checked"}},
		{"native-arm64", "", []string{"-backend", "native", "-target", arm64Target}},
		{"native-riscv64", "", []string{"-backend", "native", "-target", riscv64Target}},
		{"native-libc", "gcc", []string{"-backend", "native", "-layer", "libc"}},
		{"gcc", "gcc", []string{"-cc", "gcc"}},
		{"gcc-release", "gcc", []string{"-cc", "gcc", "-release"}},
		{"gcc-strict", "gcc", []string{"-cc", "gcc", "-strict-c"}},
		{"gcc-checked", "gcc", []string{"-cc", "gcc", "-checked"}},
		{"clang", "clang", []string{"-cc", "clang"}},
		{"clang-release", "clang", []string{"-cc", "clang", "-release"}},
		{"clang-checked", "clang", []string{"-cc", "clang", "-checked"}},
	} {
		t.Run(v.name, func(t *testing.T) {
			if strings.HasPrefix(v.name, "native") && !testutil.Native() {
				t.Skip("the native backend writes no program for this machine")
			}
			if v.cc != "" {
				if _, err := exec.LookPath(v.cc); err != nil {
					t.Skipf("%s is not on this machine", v.cc)
				}
			}
			var other testutil.Variant // for another processor
			var runner []string
			if i := slices.Index(v.flags, "-target"); i >= 0 {
				list := testutil.NativeCrossVariants(t, v.flags[i+1])
				if len(list) == 0 {
					t.Skip("there is no emulator for " + v.flags[i+1])
				}
				other, runner = list[0], testutil.Runner(t, list[0].Target).Command
				v.flags = other.Flags // with the C compiler for the programs that use C
			}
			for dir, args := range stackPrograms(t) {
				t.Run(filepath.Base(dir), func(t *testing.T) {
					t.Parallel()
					if why := testutil.LeftOut(t, other, dir); why != "" {
						t.Skip(why)
					}
					compareStack(t, compiler, dir, args, v.flags, runner)
				})
			}
		})
	}
}

// compareStack compares the number of the report with the stack that the program uses
// with each of the arguments. The runner starts a program for another processor.
func compareStack(t *testing.T, compiler, dir string, args, flags, runner []string) {
	t.Helper()
	report, err := exec.Command(compiler, append(append([]string{"stack"}, flags...), dir)...).Output()
	if err != nil {
		t.Fatalf("varemara stack: %v", err)
	}
	m := stackMain.FindSubmatch(report)
	if m == nil {
		t.Fatalf("the report has no number for main:\n%s", report)
	}
	most, err := strconv.Atoi(string(m[1]))
	if err != nil {
		t.Fatal(err)
	}
	if most > testedStack {
		t.Fatalf("main can need %d bytes, more than the %d that the test looks at", most, testedStack)
	}
	bin := filepath.Join(t.TempDir(), "program")
	if out, err := exec.Command(compiler, append(append([]string{"build", "-no-debug", "-no-cache", "-o", bin}, flags...), dir)...).CombinedOutput(); err != nil {
		t.Fatalf("varemara build: %v\n%s", err, out)
	}
	for _, arg := range args {
		cmd := exec.Command("timeout", slices.Concat([]string{"-k", "5", "60"}, runner, []string{bin}, strings.Fields(arg))...)
		cmd.Env = append(os.Environ(), "VAREMARA_TEST_STACK="+strconv.Itoa(testedStack))
		out, err := cmd.CombinedOutput()
		if cmd.ProcessState == nil {
			t.Fatal(err)
		}
		m := stackMeasured.FindSubmatch(out)
		if m == nil {
			t.Fatalf("%s: the program does not say how much stack it used:\n%s", arg, out)
		}
		used, err := strconv.Atoi(string(m[1]))
		if err != nil {
			t.Fatal(err)
		}
		if used > most || used < 100 {
			t.Errorf("%s: the program used %d bytes of the stack, and the report says %d at most", arg, used, most)
		}
		t.Logf("%s: %d of %d bytes", arg, used, most)
	}
}
