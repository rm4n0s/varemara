package profile_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/hosttest"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/profile"
	"github.com/rm4n0s/varemara/internal/source"
)

// stackProgram is a program whose longest paths are easy to count.
const stackProgram = `package main

import "runtime"

//vare:panic
func onPanic(p *runtime.Panic) {
	halt()
}

func halt() { stop() }

//vare:extern
//vare:noreturn
//vare:stack 24
func stop()

//vare:extern
//vare:stack 1000
func large()

//vare:extern
func unknown()

//vare:extern shared
//vare:stack 300
func small()

//vare:extern shared
//vare:stack 100
func again()

//vare:export two_numbers
func numbers() { small() }

type device interface {
	put(n int)
}

type printer struct{}

func (p printer) put(n int) { leaf() }

type network struct{}

func (w network) put(n int) { large() }

func leaf() {}

func one() { leaf() }

func two() { one() }

func three() { two() }

func four() { three() }

func five() { four() }

func six() { five() }

//vare:export through_value
func value() {
	f := six // the check that f is not nil is deeper than the shorter ones
	if word > 0 {
		f = leaf
	}
	f()
}

var word int32

//vare:export through_interface
func iface() {
	var d device = printer{}
	if word > 0 {
		d = network{}
	}
	d.put(1)
}

//vare:export with_panic
func check(p *int32) int32 { return 100 / *p }

//vare:export no_number
func none() { one(); unknown() }

//vare:export around
func around() { left(int(word)) }

func left(n int) {
	if n > 0 {
		right(n - 1)
	}
}

func right(n int) { left(n) }

//vare:export with_defer
func deferred() {
	defer two()
	leaf()
}
`

// stackOf returns the report of the program with frames of 100 bytes for each function,
// and 7 bytes that each pushes for a moment.
func stackOf(t *testing.T, src string) *profile.StackReport {
	t.Helper()
	conf := build.Config{Layer: build.LayerFreestanding}
	set := source.NewSet()
	var diags source.Diagnostics
	pkgs, err := conf.LoadProgram(program(t, map[string]string{"main.vare": src}), set, &diags)
	if err != nil || diags.Len() > 0 {
		t.Fatalf("%v, %v", err, diags.List())
	}
	list := make([]lower.Package, len(pkgs))
	p := profile.Program{Set: set, Freestanding: true}
	for i, pkg := range pkgs {
		list[i] = lower.Package{Path: pkg.Path, Result: pkg.Result, Assembled: pkg.Assembled()}
		one := profile.Package{Path: pkg.Path, Std: pkg.Std, Files: pkg.Files}
		if pkg.Result != nil {
			one.Info = pkg.Result.Info
		}
		p.Packages = append(p.Packages, one)
	}
	p.Lowered, err = lower.Lower(list, set, &diags, lower.Options{Links: true, Freestanding: true})
	if err != nil || diags.Len() > 0 {
		t.Fatalf("%v, %v", err, diags.List())
	}
	frames := map[string]profile.Frame{}
	for _, fn := range p.Lowered.Funcs {
		frames[fn.Symbol] = profile.Frame{Size: 100, Pushed: 7}
	}
	return profile.Stack(p, profile.Frames{Of: frames, From: "of the test"})
}

// TestStackOfPaths: the stack of an entry is the longest path below it, through calls by
// name, of function values, of the methods of an interface and of deferred calls, and
// through a panic to the handler.
//
// covers: VR-2033 VR-2034 VR-2040 VR-3241 VR-3242 VR-3248
func TestStackOfPaths(t *testing.T) {
	report := stackOf(t, stackProgram)
	const toHandler = "runtime.panicCheck->runtime.raise->runtime.callHandler->onPanic->halt->stop"
	want := map[string]string{
		"through_value":     "907 value->six->five->four->three->two->one->leaf", // a function that is used as a value has one of the compiler around it
		"through_interface": "1308 iface->network.put->large",
		"with_panic":        "632 check->" + toHandler,
		"no_number":         "no limit: unknown has no body and no //vare:stack",
		"around":            "no limit: recursion left->right->left",
		"two_numbers":       "408 numbers->small", // the larger number counts
		"with_defer":        "407 deferred->two->one->leaf",
	}
	for _, e := range report.Entries {
		got := fmt.Sprintf("%d %s", e.Bytes, e.Path)
		if e.NoLimit != "" {
			got = "no limit: " + e.NoLimit
		}
		if w, ok := want[e.Name]; ok && got != w {
			t.Errorf("%s: got %q, want %q", e.Name, got, w)
		}
		delete(want, e.Name)
	}
	for name := range want {
		t.Errorf("%s is no entry of the report", name)
	}
	if got := strings.Join(report.AsWritten, ", "); !strings.Contains(got, "large (//vare:stack 1000)") || !strings.Contains(got, "stop (//vare:stack 24)") || strings.Contains(got, "unknown") {
		t.Errorf("the functions whose number is taken as written are %s", got)
	}
}

// TestStackOfASecondPanic: a check of the handler that fails stops the program in the
// runtime, and the stack that this takes is counted below the handler.
//
// covers: VR-2062
func TestStackOfASecondPanic(t *testing.T) {
	const src = `package main

import "runtime"

var codes [3]int32

//vare:panic
func onPanic(p *runtime.Panic) {
	show(codes[p.Line])
}

//vare:extern
//vare:noreturn
//vare:stack 24
func show(code int32)

//vare:export entry
func entry(p *int32) int32 { return 100 / *p }
`
	report := stackOf(t, src)
	const want = "entry->runtime.panicCheck->runtime.raise->runtime.callHandler->onPanic->runtime.panicCheck->runtime.newPanic->runtime.panicAgain->"
	for _, e := range report.Entries {
		if e.Name == "entry" && !strings.HasPrefix(e.Path, want) {
			t.Errorf("the deepest path is %s, want %s", e.Path, want)
		}
	}
}

type failing struct{}

func (failing) Write([]byte) (int, error) { return 0, fmt.Errorf("no room") }

// TestStackPrint: the report as "varemara stack" prints it.
// covers: VR-1366
func TestStackPrint(t *testing.T) {
	report := &profile.StackReport{
		Entries:   []profile.StackEntry{{Name: "main", Bytes: 1872, Path: "main->step"}, {Name: "thread run", NoLimit: "recursion a->a"}},
		Frames:    "of the test",
		AsWritten: []string{"adc.Read (//vare:stack 128)", "stop (//vare:stack 0)"},
	}
	const want = `entry          bytes   deepest path
main            1872   main->step
thread run  no limit: recursion a->a
frames: of the test
taken as written: adc.Read (//vare:stack 128), stop (//vare:stack 0)
not counted: what the system or the processor puts on the stack at the entry, at an interrupt and at a signal
`
	var b strings.Builder
	if err := report.Print(&b); err != nil {
		t.Fatal(err)
	}
	if b.String() != want {
		t.Errorf("got\n%s\nwant\n%s", b.String(), want)
	}
	err := report.Print(failing{})
	appErr, ok := errors.FromError(err)
	if !ok {
		t.Fatalf("expected *errors.Error, got %T", err)
	}
	if !appErr.HasRoute("StackReport.Print.StackPrintFailed") {
		t.Errorf("unexpected failure path: %s", appErr.Route())
	}
}

// TestStackLimit: a build in which an entry can need more than the limit, or has no
// limit, has a diagnostic for it, and is written when the stack is small enough.
//
// covers: VR-1402 VR-2041
func TestStackLimit(t *testing.T) {
	const src = `package main

func main() {
	context.allocator = nil
	println(deep(3))
}

func deep(n int) int {
	var room [20000]byte
	room[n] = 1
	return int(room[n])
}
`
	dir := program(t, map[string]string{"main.vare": src})
	for _, tt := range []struct {
		limit int
		want  string
	}{
		{100000, ""},
		{20000, "main.vare:3:6: -stack-limit 20000: main can need "},
	} {
		for _, opts := range []build.Options{{}, {Checked: true}} {
			if opts.Checked && !hosttest.RunsLinuxAMD64() {
				t.Log("the checked mode of the native backend is for Linux on x86-64: not asked on this machine")
				continue
			}
			opts.Dir, opts.Output, opts.Profile, opts.StackLimit = dir, filepath.Join(t.TempDir(), "x"), profile.Safety, tt.limit
			opts.Validator, opts.Version = shows(t), "1.2.3"
			got := built(t, opts)
			if tt.want == "" && got != "" || !strings.HasPrefix(got, tt.want) {
				t.Errorf("limit %d: got %q, want %q", tt.limit, got, tt.want)
			}
		}
	}
	dir = program(t, map[string]string{"main.vare": strings.Replace(src, "return int(room[n])", "return deep(int(room[n]))", 1)})
	got := built(t, build.Options{Dir: dir, Output: filepath.Join(t.TempDir(), "x"), StackLimit: 100000, Backend: build.BackendNative})
	if !strings.HasPrefix(got, "main.vare:3:6: -stack-limit 100000: the stack of main has no limit: recursion ") {
		t.Errorf("got %q for a program that calls itself", got)
	}
}

// shows writes a validator that says of every program that it is shown, and returns its
// path: what these tests are about is known before it runs.
func shows(t *testing.T) string {
	t.Helper()
	name := filepath.Join(t.TempDir(), "varecheck")
	text := "#!/bin/sh\nif [ \"$1\" = -version ]; then echo varecheck 1.2.3; exit; fi\n" +
		`project=
case "$5" in */project.json) project=$(python3 -c 'import sys,hashlib; print(hashlib.sha256(open(sys.argv[1],"rb").read()).hexdigest())' "$5") ;; esac
echo '{"project":"'"$project"'","version":"1.2.3","functions":1,"functionsShown":1,"tables":1,"tablesShown":1,"entries":1,"taken":[]}'` + "\n"
	if err := os.WriteFile(name, []byte(text), 0o755); err != nil {
		t.Fatal(err)
	}
	return name
}

// built builds the program natively and returns its diagnostics.
func built(t *testing.T, opts build.Options) string {
	t.Helper()
	opts.Backend = build.BackendNative
	if !hosttest.RunsLinuxAMD64() {
		opts.Target = "linux/arm64" // the native target that every machine builds for
	}
	res, err := build.Build(opts)
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	res.Diags.Sort(res.Set)
	for _, d := range res.Diags.List() {
		at := res.Set.Position(d.Pos)
		fmt.Fprintf(&b, "%s:%d:%d: %s\n", filepath.Base(at.File), at.Line, at.Col, d.Msg)
	}
	return strings.TrimSpace(b.String())
}
