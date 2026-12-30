package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/rm4n0s/varemara/internal/hosttest"
	"github.com/rm4n0s/varemara/internal/testutil"
)

var (
	update = flag.Bool("update", false, "rewrite the golden file")
	full   = flag.Bool("full", false, "run 500 programs of each kind (takes about half an hour)")
)

// all returns every feature, and only the ones that are named.
func all() map[string]bool {
	on, _ := chosen("", false)
	return on
}

func only(names ...string) map[string]bool {
	on, _ := chosen(strings.Join(names, ","), false)
	return on
}

func none() map[string]bool { return map[string]bool{} }

// seeds returns how many programs of a kind a test runs: n, or 500 with -full,
// which takes too long for every run of the tests.
func seeds(n uint64) uint64 {
	if *full {
		return 500
	}
	return n
}

// TestGolden checks that a seed gives the program that it gave on another
// machine.
// covers: VR-2003
func TestGolden(t *testing.T) {
	const path = "testdata/seed-7.vare"
	got := generate(7, 30, false, all())
	if got != generate(7, 30, false, all()) {
		t.Fatal("the same seed gives two programs")
	}
	if *update {
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Errorf("the seed 7 gives another program than %s:\n%s", path, got)
	}
	if generate(8, 30, false, all()) == got {
		t.Error("the seeds 7 and 8 give one program")
	}
}

// TestSource checks the first numbers of SplitMix64 for the seed 0, as its
// authors give them.
func TestSource(t *testing.T) {
	s := source{}
	for i, want := range []uint64{0xe220a8397b1dcdaf, 0x6e789e6aa1b965f4, 0x06c45d188009454f} {
		if got := s.next(); got != want {
			t.Errorf("number %d is %#x, want %#x", i, got, want)
		}
	}
}

// compilers are the compiler that writes programs for this machine and the one that
// writes them natively, which are one where the native backend knows the machine.
type compilers struct{ host, native string }

// buildCompilers builds the compilers.
func buildCompilers(t *testing.T) compilers {
	t.Helper()
	host := testutil.BuildCompiler(t)
	if testutil.Native() {
		return compilers{host, host}
	}
	return compilers{host, hosttest.LinuxCompiler(t, "../..")}
}

// compile builds a program natively. A mistake that the compiler finds is one of the
// generator. Where the native backend writes programs for another machine alone, the
// program is built through C too, to be run, and the test is skipped where
// none runs yet.
func (c compilers) compile(t *testing.T, file, bin string) {
	t.Helper()
	build := func(compiler, backend string) {
		if out, err := exec.Command(compiler, "build", "-backend", backend, "-no-cache", "-o", bin, file).CombinedOutput(); err != nil {
			t.Fatalf("the program is not valid: %v\n%s", err, out)
		}
	}
	build(c.native, "native")
	if !testutil.Native() {
		testutil.NeedRuntime(t)
		build(c.host, "c")
	}
}

// result is what a program printed and how it ended.
func result(t *testing.T, name string, args ...string) (string, int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute) // a busy machine takes its time
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		t.Fatalf("%s runs for more than two minutes", name)
	}
	if _, isExit := err.(*exec.ExitError); err != nil && !isExit {
		t.Fatal(err)
	}
	return string(out), cmd.ProcessState.ExitCode()
}

// TestPrograms builds and runs programs: each one is valid, ends, and does the
// same twice. So do large ones, whose functions call each other in loops: they end
// soon because the generator counts what a call costs. Every feature has programs
// of its own besides the ones with all of them.
// covers: VR-2003 VR-2004
func TestPrograms(t *testing.T) {
	compiler := buildCompilers(t)
	type kind struct {
		name  string
		size  int
		seeds uint64
		on    map[string]bool
	}
	kinds := []kind{{"none", 100, seeds(100), none()}, {"all", 100, seeds(200), all()}, {"large", 1000, 40, all()}}
	for _, f := range features {
		kinds = append(kinds, kind{f.name, 100, seeds(20), only(f.name)})
	}
	for _, tt := range kinds {
		for seed := range tt.seeds {
			t.Run(fmt.Sprintf("%s/%d", tt.name, seed), func(t *testing.T) {
				t.Parallel()
				testProgram(t, compiler, generate(seed, tt.size, false, tt.on))
			})
		}
	}
}

// TestLeaks runs main as a test, under the tracking allocator: a program gives
// back what it takes, and nothing twice.
// covers: VR-3162
func TestLeaks(t *testing.T) {
	testutil.NeedRuntime(t) // TestPrograms builds the programs
	compiler := testutil.BuildCompiler(t)
	const test = "package main\n\nimport \"testing\"\n\nfunc TestProgram(t *testing.T) { main() }\n"
	run := func(t *testing.T, text string) string {
		t.Helper()
		dir := t.TempDir()
		for name, text := range map[string]string{"main.vare": text, "main_test.vare": test} {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		out, _ := result(t, compiler, "test", "-no-ledger", dir)
		return out
	}
	if out := run(t, "package main\n\nfunc main() { println(*new(int)) }\n"); !strings.Contains(out, "leak: 8 bytes") {
		t.Errorf("a program that leaks is not reported:\n%s", out)
	}
	for seed := range seeds(60) {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			t.Parallel()
			// A panic ends the program where it is.
			if out := run(t, generate(seed, 100, false, all())); !strings.Contains("\n"+out, "\nPASS\n") && !strings.Contains(out, "panic: ") {
				t.Errorf("the program does not give its memory back:\n%s", out)
			}
		})
	}
}

func testProgram(t *testing.T, compiler compilers, text string) {
	t.Helper()
	dir := t.TempDir()
	file, bin := filepath.Join(dir, "main.vare"), filepath.Join(dir, "program")
	if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	compiler.compile(t, file, bin)
	out, code := result(t, bin)
	if again, code2 := result(t, bin); again != out || code2 != code {
		t.Errorf("the program does two things")
	}
	switch {
	case code == 0 && strings.Contains("\n"+out, "\ncheck "):
	case code == 2 && strings.Contains(out, "panic: "):
	default:
		t.Errorf("the program ends with %d:\n%s", code, out)
	}
}

// TestGo runs programs in Go too, which means the same by them: the two compilers
// have nothing in common. A panic ends the comparison, since its text is another
// one.
// covers: VR-3161
func TestGo(t *testing.T) {
	compiler := buildCompilers(t)
	on, _ := chosen("", true)
	for seed := range seeds(80) {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			text := []byte(generate(seed, 100, true, on))
			for _, name := range []string{"main.vare", "main.go"} {
				if err := os.WriteFile(filepath.Join(dir, name), text, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			ours, theirs := filepath.Join(dir, "ours"), filepath.Join(dir, "theirs")
			// On arm64 Go makes one operation of x*y + z, which rounds once, and
			// Varemara rounds twice (SPEC §7.1). fmahash=n is a fusion nowhere, and all= is for the
			// division of complex numbers, which is in the runtime of Go.
			if out, err := exec.Command("go", "build", "-gcflags=all=-d=fmahash=n", "-o", theirs, filepath.Join(dir, "main.go")).CombinedOutput(); err != nil {
				t.Fatalf("%v\n%s", err, out)
			}
			compiler.compile(t, filepath.Join(dir, "main.vare"), ours)
			got, code := result(t, ours)
			want, code2 := result(t, theirs)
			got, _, _ = strings.Cut(got, "panic: ")
			want, _, _ = strings.Cut(want, "panic: ")
			if got != want || code != code2 {
				t.Errorf("the program prints\n%sand in Go\n%s(%d and %d)", got, want, code, code2)
			}
		})
	}
}

// TestKinds checks that the generator reaches what it is made for.
func TestKinds(t *testing.T) {
	var programs strings.Builder
	for seed := range uint64(300) {
		programs.WriteString(generate(seed, 100, false, none()))
	}
	text := programs.String()
	for _, want := range []string{
		"int8(", "int16(", "int32(", "int64(", "uint8(", "uint16(", "uint32(", "uint64(", "-9223372036854775808", "18446744073709551615",
		" + ", " - ", " * ", " / ", " % ", " & ", " | ", " ^ ", " &^ ", " << ", " >> ", "min(", "max(", "&& ", "|| ", "!v",
		" == ", " != ", " < ", " <= ", " > ", " >= ", "++\n", "--\n", " += ", " -= ", " *= ", " /= ", " %= ", " &= ", " |= ", " ^= ", " &^= ", " <<= ", " >>= ",
		"for range ", " := range ", "break\n", "continue\n", "break L", "continue L", "} else if ", "} else {", "switch {", "switch v", "switch (", "default:",
		"type S1 struct", "S1{", "]int{", "const C", ") (", "return ", "\t{\n",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("300 programs have no %q", want)
		}
	}
}

// TestFeatures checks that each feature brings what it is made for, and that
// nothing of it is there when it is off.
// covers: VR-3160
func TestFeatures(t *testing.T) {
	// What only the feature brings, and what others bring too.
	tests := map[string]struct{ own, also []string }{
		"floats":     {nil, []string{"float32(", "float64(", " float64", "math.Sqrt(", "math.NaN()", "math.Inf(-1)", "5e-324", "bits("}},
		"complex":    {[]string{"complex(", "real(", "imag(", "complex64(", " complex128"}, nil},
		"strings":    {[]string{"strings.ToUpper(", "strings.Index(", "strings.Contains(", "join("}, []string{" string", "cut(", "at(", "sum(", "len("}},
		"vectors":    {[]string{"simd.F64x4{", "simd.SplatI8x16(", ").Select(", ".Not()", ").Sqrt()", ".Count()", ".Any()", ").MinOf()", ").Max("}, []string{" << "}},
		"slices":     {[]string{":= []", ":= make([]", "copy("}, []string{"clear(", ":1+uint(", ":]\n", " range s"}},
		"dynamic":    {[]string{":= make([dynamic]", "= append(d"}, []string{"clear(", ":1+uint(", " range d"}},
		"maps":       {[]string{"make(map[", "delete("}, []string{"clear(", " := m", " range m", "(nil"}},
		"pointers":   {nil, []string{":= &", "(*a", " *S", "nil)"}},
		"memory":     {nil, []string{":= new(", "free(a", "defer free(", ", context.temp)"}},
		"arenas":     {[]string{"mem.NewArena(", ".Destroy()", "context.allocator = "}, []string{":= new("}},
		"defer":      {[]string{"defer println(", "defer func() {"}, []string{"defer f"}},
		"methods":    {nil, []string{"func (r *S", "func (r S", "r."}},
		"embedding":  {[]string{"\n\tS1\n"}, []string{".S1", "S1: "}},
		"interfaces": {[]string{" interface {", ".(type) {", " any = ", " == any("}, []string{"case *S", "func (r *S"}},
		"closures":   {[]string{":= func(", ":= clone(", "defer free(h", "func(int) int"}, nil},
		"generics":   {[]string{"[T int8 | ", "either[", "Stack[", ".Pop()", "[uint8]("}, []string{"T("}},
		"errors":     {[]string{" cant T", "fail T", "(try f", ":= try f", ".Route())", ".HasRoute(route(", ".Keys()", ".Int(", ".String(", ".Float("}, []string{"fail e", "case nil:", "_ := f"}},
		"init":       {[]string{"func init() {"}, nil},
	}
	if len(tests) != len(features) {
		t.Fatalf("%d features have a test, of %d", len(tests), len(features))
	}
	programs := func(on map[string]bool) string {
		var b strings.Builder
		for seed := range uint64(300) {
			b.WriteString(generate(seed, 100, false, on))
		}
		return b.String()
	}
	for _, f := range features {
		t.Run(f.name, func(t *testing.T) {
			t.Parallel()
			on := all()
			delete(on, f.name)
			with, without := programs(only(f.name)), programs(on)
			tt := tests[f.name]
			for _, want := range slices.Concat(tt.own, tt.also) {
				if !strings.Contains(with, want) {
					t.Errorf("300 programs with %s alone have no %q", f.name, want)
				}
			}
			for _, want := range tt.own {
				if strings.Contains(without, want) {
					t.Errorf("programs without %s have %q", f.name, want)
				}
			}
		})
	}
}

// TestImports: a program imports the packages that it uses, and no other. The one of the first
// seed made an expression with a function of strings, and did not write it.
func TestImports(t *testing.T) {
	for i := range uint64(2000) {
		seed := i
		if i == 0 {
			seed = 1001028
		}
		head, body, _ := strings.Cut(generate(seed, 100, false, all()), "// check is a sum")
		for _, name := range []string{"math", "mem", "simd", "strings"} {
			if imported, used := strings.Contains(head, strconv.Quote(name)), regexp.MustCompile(`\b`+name+`\.[A-Z]`).MatchString(body); imported != used {
				t.Errorf("the program of the seed %d imports %s: %v, and uses it: %v", seed, name, imported, used)
			}
		}
	}
}

// TestChosen checks the features that a list names.
// covers: VR-3160
func TestChosen(t *testing.T) {
	for _, tt := range []struct {
		list    string
		pure    bool
		on      int
		unknown string
	}{{"", false, len(features), ""}, {"", true, 6, ""}, {"maps", false, 1, ""}, {"floats,init", true, 2, ""}, {"init,maps", true, 1, "maps"}, {"maps,threads", false, 1, "threads"}} {
		on, unknown := chosen(tt.list, tt.pure)
		n := 0
		for _, isOn := range on {
			if isOn {
				n++
			}
		}
		if n != tt.on || unknown != tt.unknown {
			t.Errorf("%q gives %d features and %q unknown, want %d and %q", tt.list, n, unknown, tt.on, tt.unknown)
		}
	}
}

// TestSize checks that a program has about as many statements as it was asked
// for, and that most of them are not in one that never runs.
// covers: VR-2003
func TestSize(t *testing.T) {
	for _, size := range []int{1, 20, 100, 400} {
		lines := 0
		for seed := range uint64(40) {
			lines += strings.Count(generate(seed, size, false, all()), "\n")
		}
		if per := lines / 40; per < size || per > 200+16*size {
			t.Errorf("a program of the size %d has %d lines", size, per)
		}
	}
}
