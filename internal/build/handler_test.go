package build

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/hosttest"
)

// handlerKinds has what the handler of testdata/build/handler is told for each of its
// arguments: the number of the kind (runtime.PanicKind), the numbers of the check, the
// message, how many lines below the case of the argument the statement stands (0 for a
// panic of the runtime, which has the place of the function), and the first line of the
// text.
var handlerKinds = []struct {
	arg     string
	kind    int
	numbers string
	message string
	below   int
	text    string
}{
	{"divide", 1, "0 0 0", "integer divide by zero", 1, "integer divide by zero"},
	{"index", 2, "5 3 0", "index out of range", 1, "index out of range [5] with length 3"},
	{"slice", 3, "1 5 3", "slice bounds out of range", 1, "slice bounds out of range [1:5] with capacity 3"},
	{"slice2", 3, "5 2 3", "slice bounds out of range", 1, "slice bounds out of range [5:2] with capacity 3"},
	{"shift", 4, "-3 0 0", "negative shift amount", 1, "negative shift amount -3"},
	{"interface", 6, "0 0 0", "call of a method of a nil interface value", 1, "call of a method of a nil interface value"},
	{"func", 7, "0 0 0", "call of a nil function value", 1, "call of a nil function value"},
	{"string", 8, "5 10 6", "slice bounds out of range", 1, "slice bounds out of range [5:10] with length 6"},
	{"unsigned", 9, "-1 3 0", "index out of range", 2, "index out of range [18446744073709551615] with length 3"},
	{"max", 10, "4 1 3", "slice bounds out of range", 1, "slice bounds out of range [:4:1] with capacity 3"},
	{"nil", 11, "0 0 0", "nil pointer", 1, "nil pointer"},
	{"call", 12, "0 0 0", "no more: stop", 1, "no more: stop"},
	{"memory", 13, "0 0 0", "out of memory: the allocator is nil", 0, "out of memory: the allocator is nil"},
	{"make", 14, "-1 0 0", "make: length", 0, "make: length -1 out of range"},
	{"assert", 15, "0 0 0", "interface conversion", 2, "interface conversion: int is not string"},
	{"assertShape", 15, "0 0 0", "interface conversion", 2, "interface conversion: int is not main.shape"},
	{"compare", 16, "0 0 0", "comparing uncomparable type", 0, "comparing uncomparable type main.pair"},
	{"hash", 16, "0 0 0", "hash of unhashable type", 0, "hash of unhashable type main.pair"},
}

// TestHandlerKinds: the panic handler of a program gets every kind of panic, with its
// message, its numbers, its place, its text and its route, whatever the backend is.
//
// covers native: VR-2050 VR-2053 VR-2054 VR-2055 VR-2066 VR-2067 VR-3231 VR-3232 VR-3233
// covers native-arm64: VR-2050 VR-2053 VR-2054 VR-2055 VR-2066 VR-2067 VR-3231 VR-3232 VR-3233
// covers c: VR-2050 VR-2053 VR-2054 VR-2055 VR-2066 VR-2067 VR-3231 VR-3232 VR-3233
func TestHandlerKinds(t *testing.T) {
	needCC(t)
	source, err := os.ReadFile(testdata + "handler/main.vare")
	if err != nil {
		t.Fatal(err)
	}
	lineOf := func(text string) int {
		before, _, ok := strings.Cut(string(source), text)
		if !ok {
			t.Fatalf("the program has no %q", text)
		}
		return 1 + strings.Count(before, "\n")
	}
	for _, tt := range []struct {
		name string
		opts Options
	}{
		{"native", Options{Backend: BackendNative}},
		{"native, checked", Options{Backend: BackendNative, Checked: true}},
		{"native-arm64", Options{Backend: BackendNative, Target: crossTarget}},
		{"gcc", Options{Backend: BackendC, CC: "gcc"}},
		{"clang, optimized", Options{Backend: BackendC, CC: "clang", Release: true}},
		{"gcc with the sanitizers", Options{Backend: BackendC, CC: "gcc", Sanitize: true}},
		{"clang, checked", Options{Backend: BackendC, CC: "clang", Checked: true}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			opts := tt.opts
			opts.Dir, opts.Output = testdata+"handler", filepath.Join(t.TempDir(), "handler")
			if why := hosttest.MissingCC(opts.CC); opts.CC != "" && why != "" {
				t.Skip(why)
			}
			if opts.Backend == BackendNative && opts.Target == "" && !hosttest.RunsLinuxAMD64() {
				t.Skip("the native backend writes programs for this machine only on Linux on x86-64; native-arm64 is built everywhere")
			}
			runner, noRunner := opts.FindRunner("", exec.LookPath)
			opts.Validator, opts.Version = validatorOf(t, saysShown), testVersion // for Checked; check reads the programs of testdata/run
			res, err := Build(opts)
			if err != nil {
				t.Fatal(err)
			}
			if res.Diags.Len() != 0 {
				t.Fatalf("diagnostics:\n%s", diagnostics(t, res.Set, res.Diags))
			}
			if noRunner != nil {
				t.Skipf("the program was built and not run: %v", noRunner)
			}
			for _, k := range handlerKinds {
				line := lineOf("func work(")
				if k.below > 0 {
					line = lineOf(`case "`+k.arg+`":`) + k.below
				}
				const route = "main->work"
				text := "panic: " + k.text + "\nroute: " + route + "\n"
				want := fmt.Sprintf("kind %d message %s\nat example.org/handler/main.vare %d\nnumbers %s\nroute %d:%s\ntext %d:%s\neight bytes 8:%s\nnothing 0 0\nan allocator true true\n",
					k.kind, k.message, line, k.numbers, len(route), route, len(text), text, text[:8])
				cmd := exec.Command("timeout", slices.Concat([]string{"-k", "5", "60"}, runner.Command, []string{opts.Output, k.arg})...)
				out, err := cmd.CombinedOutput()
				if cmd.ProcessState == nil {
					t.Fatal(err)
				}
				if code := cmd.ProcessState.ExitCode(); code != 45 {
					t.Errorf("%s: exit code %d, want 45", k.arg, code)
				}
				if string(out) != want {
					t.Errorf("%s: the program prints:\n%s\nwant:\n%s", k.arg, out, want)
				}
			}
		})
	}
}
