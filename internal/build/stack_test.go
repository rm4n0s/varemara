package build

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/native"
	"github.com/rm4n0s/varemara/internal/profile"
	"github.com/rm4n0s/varemara/internal/source"
)

// contextPushed finds the instruction that says how much of the stack a zero Context
// takes in the code that starts a program or a thread: the count of the loop that pushes
// words of eight bytes, and on arm64 the number of bytes.
var contextPushed = map[string]*regexp.Regexp{
	"amd64": regexp.MustCompile(`\tmov ecx, ([0-9]+)[^\n]*\n\.zero:\n\tpush 0\n\tdec ecx\n\tjne \.zero\n`),
	"arm64": regexp.MustCompile(`\tstp xzr, xzr, \[sp, -([0-9]+)\]!`),
}

// TestStackOfTheStart: the number of main and of each thread is what their functions
// take, and what the code in assembly puts on the stack before it calls the first of
// them. The program of the test has two threads.
//
// covers native: VR-3240
// covers native-arm64: VR-3240
func TestStackOfTheStart(t *testing.T) {
	for processor, pushed := range contextPushed {
		t.Run(processor, func(t *testing.T) {
			files, err := filepath.Glob("../../std/runtime/*_sys_linux_" + processor + ".s")
			if err != nil {
				t.Fatal(err)
			}
			start, starts := 0, 0
			for _, name := range files {
				if base := filepath.Base(name); !strings.HasPrefix(base, "start_") && !strings.HasPrefix(base, "thread_") {
					continue
				}
				text, err := os.ReadFile(name)
				if err != nil {
					t.Fatal(err)
				}
				m := pushed.FindSubmatch(text)
				if m == nil {
					t.Fatalf("%s puts no Context on the stack", name)
				}
				n, err := strconv.Atoi(string(m[1]))
				if err != nil {
					t.Fatal(err)
				}
				if processor == "amd64" {
					n *= 8
				}
				if starts++; starts > 1 && n != start {
					t.Errorf("%s puts %d bytes on the stack, and another file %d", name, n, start)
				}
				start = n
			}
			if starts != 3 {
				t.Fatalf("%d files start a program or a thread, want 3", starts)
			}

			opts := Options{Target: "linux/" + processor, Backend: BackendNative, Stack: true, Loader: Config{Target: "linux/" + processor, Layer: LayerSys}}
			res := &Result{Set: source.NewSet(), Diags: &source.Diagnostics{}}
			pkgs, err := loadFor(opts, "../../testdata/run/31.5-stack", res)
			if err != nil || res.Diags.Len() > 0 {
				t.Fatalf("%v\n%s", err, diagnostics(t, res.Set, res.Diags))
			}
			list := make([]lower.Package, len(pkgs))
			for i, p := range pkgs {
				list[i] = lower.Package{Path: p.Path, Result: p.Result, Assembled: p.Assembled()}
			}
			prog, err := lower.Lower(list, res.Set, res.Diags, lower.Options{Links: true, Seal: true, NilChecks: true, Arch: processor})
			if err != nil || res.Diags.Len() > 0 {
				t.Fatalf("%v\n%s", err, diagnostics(t, res.Set, res.Diags))
			}
			a := &stackAsk{program: opts.profiled(pkgs, prog, res.Set, false), opts: opts}
			if _, err := native.CompileUnitWith(prog, native.Options{ARM64: opts.arm64(), Facts: &a.facts}); err != nil {
				t.Fatal(err)
			}
			if !a.nativeDone(res) {
				t.Fatal("there is no report")
			}
			functions := map[string]int{} // what the functions take alone
			for _, e := range profile.Stack(a.program, profile.Frames{Of: framesOf(&a.facts)}).Entries {
				functions[e.Name] = e.Bytes
			}
			threads := 0
			for _, e := range res.Stack.Entries {
				want := functions[e.Name]
				if want == 0 || e.NoLimit != "" {
					t.Errorf("%s has %d bytes %s", e.Name, want, e.NoLimit)
				}
				if e.Name == "main" || strings.HasPrefix(e.Name, "thread ") {
					want += start
					threads++
				}
				if e.Bytes != want {
					t.Errorf("%s can need %d bytes, want %d", e.Name, e.Bytes, want)
				}
			}
			if threads != 3 {
				t.Errorf("main and %d threads are in the report, want 2", threads-1)
			}
		})
	}
}
