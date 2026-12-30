package build

import (
	"debug/elf"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/hosttest"
	"github.com/rm4n0s/varemara/internal/profile"
)

// TestReadStackUsage: what the lines of a C compiler about the stack mean.
//
// covers c: VR-2037 VR-2039
func TestReadStackUsage(t *testing.T) {
	const text = "std/runtime/alloc.vare:30:7:runtime_tryAlloc.part.0\t48\tstatic\n" +
		"std/runtime/alloc.vare:30:7:runtime_tryAlloc\t16\tstatic\n" +
		"main.vare:3:6:main_step.constprop.0\t64\tstatic\n" +
		"main.vare:3:6:main_step.isra.0\t96\tstatic\n" +
		"main.vare:3:6:main_wide\t144\tdynamic,bounded\n" +
		"main.vare:3:6:main_open\t32\tdynamic\n" +
		"program.c:7:main_far.constprop.0.part.0\t24\tstatic\n"
	want := map[string]stackUse{
		"runtime_tryAlloc": {bytes: 16, parts: 48},
		"main_step":        {bytes: 96},
		"main_wide":        {bytes: 144},
		"main_open":        {bytes: 32, dynamic: true},
		"main_far":         {parts: 24},
	}
	for _, clang := range []bool{false, true} {
		used := map[string]stackUse{}
		if err := readStackUsage([]byte(text), clang, used); err != nil {
			t.Fatal(err)
		}
		for name, w := range want {
			if clang { // which leaves the return address out
				if w.bytes > 0 {
					w.bytes += 8
				}
				if w.parts > 0 {
					w.parts += 8
				}
			}
			if used[name] != w {
				t.Errorf("clang %v: %s is %+v, want %+v", clang, name, used[name], w)
			}
		}
		if len(used) != len(want) {
			t.Errorf("clang %v: %d functions, want %d", clang, len(used), len(want))
		}
	}
	for _, line := range []string{"main.c:1:f 16 static", "main.c:1:f\tmany\tstatic"} {
		wantError(t, readStackUsage([]byte(line), false, map[string]stackUse{}), TagStackUsageUnread, "readStackUsage.StackUsageUnread")
	}
}

// TestCFrames: the frames that the report of a program through C is made of.
//
// covers c: VR-2039
func TestCFrames(t *testing.T) {
	a := &stackAsk{opts: Options{Target: TargetFreestanding}, names: map[string]string{"main_a": "main_a", "entry": "main_a", "main_b": "main_b"}}
	frames := a.cFrames(map[string]stackUse{
		"main_a": {bytes: 100, parts: 20}, "main_b": {bytes: 8, dynamic: true}, "vr_shr_u64": {bytes: 16}, "vr_div_s64": {bytes: 24},
		"vr_panic": {bytes: 64}, "main": {bytes: 112}, "vr_thread_main": {bytes: 96}, "vr_thread_entry": {bytes: 32},
	})
	below := returnAddress + memoryCall + 16 + 24
	if got, want := frames.Of["main_a"], (profile.Frame{Size: 120, Pushed: below}); got != want {
		t.Errorf("main_a has %+v, want %+v", got, want)
	}
	if got := frames.Of["main_b"].NoLimit; got != "the C compiler calls the frame of main_b dynamic" {
		t.Errorf("the reason of main_b is %q", got)
	}
	if frames.Rest == nil || *frames.Rest != (profile.Frame{Pushed: below}) || len(frames.Of) != 2 {
		t.Errorf("a function that was put into its callers has %+v; %d functions have a frame", frames.Rest, len(frames.Of))
	}
	if frames.Start != 112 || frames.Thread != 128 || frames.Check != 64 {
		t.Errorf("the start has %d bytes, a thread %d, and the call of the runtime for a check %d", frames.Start, frames.Thread, frames.Check)
	}
}

// TestSameCode: two functions that do the same have a number each, although gcc makes
// one of them where it may.
//
// covers c: VR-2038
func TestSameCode(t *testing.T) {
	for _, cc := range []string{"gcc", "clang"} {
		if _, err := exec.LookPath(cc); err != nil {
			t.Logf("%s is not on this machine", cc)
			continue
		}
		res, err := Build(Options{Dir: testdata + "samecode", Stack: true, Backend: BackendC, CC: cc, Release: true})
		if err != nil || res.Diags.Len() > 0 {
			t.Fatalf("%v, %s", err, diagnostics(t, res.Set, res.Diags))
		}
		found := 0
		for _, e := range res.Stack.Entries {
			if strings.HasPrefix(e.Name, "entry_") {
				found++
				if e.NoLimit != "" || e.Bytes < 5000 || e.Bytes > 40000 {
					t.Errorf("%s: %s can need %d bytes %s, and its array has 5000", cc, e.Name, e.Bytes, e.NoLimit)
				}
			}
		}
		if found != 2 {
			t.Errorf("%s: %d of the two entries are in the report", cc, found)
		}
	}
}

// freestandingDir returns the directory of a program without an operating system, and
// without a file of assembly.
func freestandingDir(t *testing.T) string {
	t.Helper()
	const src = `package main

import "runtime"

//vare:panic
func onPanic(p *runtime.Panic) { halt() }

//vare:extern
//vare:noreturn
//vare:stack 40
func halt()

//vare:export
func kmain(n int32) int32 {
	var room [3000]byte
	for i := range room {
		room[i] = byte(n)
	}
	return int32(room[n/2])
}
`
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "main.vare"), []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

// TestFreestandingStackC: a program without an operating system that is held to a limit is
// built from the object files whose stack was counted.
//
// covers: VR-2041
// covers c: VR-2036
func TestFreestandingStackC(t *testing.T) {
	dir := freestandingDir(t)
	for _, cc := range []string{"gcc", "clang"} {
		if why := hosttest.MissingCC(cc); why != "" {
			t.Log(why)
			continue
		}
		compiler, commands := loggingCC(t, hosttest.ObjectCC(t, cc))
		for _, limit := range []int{3000, 100000} {
			opts := Options{Dir: dir, Output: filepath.Join(t.TempDir(), "k.o"), Target: TargetFreestanding, Backend: BackendC, CC: compiler, StackLimit: limit}
			res, err := Build(opts)
			if list := commands(); err != nil && stoppedJoining(list) {
				hosttest.LinuxAMD64(t, joiner)
			}
			if err != nil {
				t.Fatal(err)
			}
			got := diagnostics(t, res.Set, res.Diags)
			file, openErr := elf.Open(opts.Output)
			if limit == 3000 {
				if !strings.Contains(got, "-stack-limit 3000: kmain can need ") || openErr == nil {
					t.Errorf("%s, limit %d: diagnostics %q, an object file: %v", cc, limit, got, openErr == nil)
				}
				continue
			}
			if got != "" || openErr != nil {
				t.Errorf("%s, limit %d: %s, %v", cc, limit, got, openErr)
				continue
			}
			symbols, err := file.Symbols()
			if err != nil {
				t.Error(err)
			}
			if !slices.ContainsFunc(symbols, func(s elf.Symbol) bool { return s.Name == "kmain" && s.Section != elf.SHN_UNDEF }) {
				t.Errorf("%s: the object file has no kmain", cc)
			}
			_ = file.Close()
		}
	}
}

// TestNoStackUsage: a C compiler that does not know -fstack-usage, and one that knows it
// and writes nothing.
func TestNoStackUsage(t *testing.T) {
	gcc, err := exec.LookPath("gcc")
	if err != nil {
		t.Skip("gcc is not on this machine")
	}
	for _, tt := range []struct{ name, script, tag, route string }{
		{"does not know the flag", `case " $* " in *" -fstack-usage "*) exit 1;; esac; exec ` + gcc + ` "$@"`, TagNoStackUsage, "Build->cDriver.compile->cDriver.jobs.NoStackUsage"},
		{"writes nothing", `case "$*" in *" -E "*) ;; *) for a; do shift; [ "$a" = -fstack-usage ] || set -- "$@" "$a"; done;; esac; exec ` + gcc + ` "$@"`, TagStackUsageUnread, "Build->cDriver.compile->cDriver.objects.StackUsageUnread"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cc := filepath.Join(t.TempDir(), "cc")
			if err := os.WriteFile(cc, []byte("#!/bin/sh\n"+tt.script+"\n"), 0o700); err != nil {
				t.Fatal(err)
			}
			_, err := Build(Options{Dir: testdata + "samecode", Stack: true, Backend: BackendC, CC: cc})
			meta := wantError(t, err, tt.tag, tt.route)
			if meta["cc"] != cc {
				t.Errorf("the metadata is %v", meta)
			}
		})
	}
}

// TestBoundAtStart: a program that is held to a limit of the stack, or that has the
// safety profile, is bound to the C library when it starts: the dynamic linker takes no
// stack later.
//
// covers native: VR-3247
// covers c: VR-3247
func TestBoundAtStart(t *testing.T) {
	if why := hosttest.MissingCC("gcc"); why != "" {
		t.Skip(why + ": TestBoundAtStartOnMac asks the same of a program for macOS")
	}
	for _, tt := range []struct {
		name string
		opts Options
		want bool
	}{
		{"with a limit", Options{Dir: testdata + "samecode", Backend: BackendC, StackLimit: 1000000}, true},
		{"with the profile", Options{Dir: "../../testdata/run/31.5-stack", Backend: BackendC}, true},
		{"natively over the C library", Options{Dir: "../../testdata/run/31.5-stack", Backend: BackendNative, Loader: Config{Layer: LayerLibc}}, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if tt.opts.Backend == BackendNative {
				nativeOnly(t)
			}
			tt.opts.Output, tt.opts.CC = filepath.Join(t.TempDir(), "x"), "gcc"
			res, err := Build(tt.opts)
			if err != nil || res.Diags.Len() > 0 {
				t.Fatalf("%v, %s", err, diagnostics(t, res.Set, res.Diags))
			}
			file, err := elf.Open(tt.opts.Output)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = file.Close() }()
			flags, err := file.DynValue(elf.DT_FLAGS_1)
			if err != nil {
				t.Fatal(err)
			}
			if now := len(flags) > 0 && flags[0]&uint64(elf.DF_1_NOW) != 0; now != tt.want {
				t.Errorf("bound at the start: %v, want %v", now, tt.want)
			}
		})
	}
}

// TestCLibraryStack measures how much stack the functions of the C library take that
// the runtime calls, and compares each with its number in std/runtime.
//
// covers native: VR-3247
// covers c: VR-3247
func TestCLibraryStack(t *testing.T) {
	declared := regexp.MustCompile(`(?m)^//vare:extern ?(\w*)\n//vare:stack ([0-9]+)\nfunc (\w+)\(`)
	numbers := map[string]int{"memcpy": memoryCall}
	files, err := filepath.Glob("../../std/runtime/*_libc.vare")
	if err != nil || len(files) == 0 {
		t.Fatalf("%d files, %v", len(files), err)
	}
	for _, name := range files {
		text, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range declared.FindAllStringSubmatch(string(text), -1) {
			name := m[1]
			if name == "" {
				name = m[3]
			}
			if numbers[name], err = strconv.Atoi(m[2]); err != nil {
				t.Fatal(err)
			}
		}
	}
	for _, own := range []string{"vr_sizeof_mutex", "vr_sizeof_cond", "vr_asan_poison", "vr_asan_unpoison", "vr_asan_active", "vr_asan_install"} {
		if numbers[own] == 0 {
			t.Errorf("%s has no number", own)
		}
		delete(numbers, own) // the C backend writes these: a constant, and nothing at all
	}
	if runtime.GOOS != "linux" {
		t.Skipf("the numbers are those of the C library of Linux, and this machine is %s: nothing was measured", runtime.GOOS)
	}
	for _, cc := range []string{"gcc", "clang"} {
		if _, err := exec.LookPath(cc); err != nil {
			t.Logf("%s is not on this machine", cc)
			continue
		}
		bin := filepath.Join(t.TempDir(), "cstack")
		if out, err := exec.Command(cc, "-O1", "-Wall", "-Werror", "-pthread", bindNow, "-o", bin, "../../testdata/cstack/cstack.c").CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		run := exec.Command("timeout", "-k", "5", "60", bin)
		run.Dir = t.TempDir() // it makes files there
		out, err := run.Output()
		if err != nil {
			t.Fatal(err)
		}
		measured := map[string]int{}
		for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
			name, n, _ := strings.Cut(line, " ")
			if measured[name], err = strconv.Atoi(n); err != nil {
				t.Fatal(err)
			}
		}
		for name, most := range numbers {
			n, ok := measured[name]
			if !ok {
				t.Errorf("%s is not measured", name)
			} else if n > most {
				t.Errorf("%s: %s takes %d bytes of the stack, and its number is %d", cc, name, n, most)
			}
		}
		t.Logf("%s: %s", cc, strings.ReplaceAll(strings.TrimSpace(string(out)), "\n", ", "))
	}
}

// A code-free WebAssembly object can have no stack-usage file. Reject
// missing reports for other modules and for incomplete sections.
func TestWasmStackObject(t *testing.T) {
	const magic = "\x00asm\x01\x00\x00\x00"
	const linking = "\x00\x89\x80\x80\x80\x00\x07linking\x02"
	for _, tt := range []struct {
		name, data string
		empty      bool
	}{
		{"data only", magic + linking, true},
		{"module", magic, false},
		{"function", magic + "\x03\x02\x01\x00" + linking, false},
		{"code", magic + "\x0a\x04\x01\x02\x00\x0b" + linking, false},
		{"truncated length", magic + linking + "\x00\x80", false},
		{"truncated payload", magic + linking + "\x00\x03x", false},
		{"unknown", "bad" + linking, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			file := filepath.Join(t.TempDir(), "empty.o")
			if err := os.WriteFile(file, []byte(tt.data), 0600); err != nil {
				t.Fatal(err)
			}
			if got := noMachineCode(file); got != tt.empty {
				t.Errorf("noMachineCode = %v, want %v", got, tt.empty)
			}
		})
	}
}
