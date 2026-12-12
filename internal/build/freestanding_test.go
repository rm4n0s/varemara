package build

import (
	"bytes"
	"debug/elf"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"
)

// freeMain is a freestanding program. It imports packages of every kind that
// it can have, fails before it has any memory, then takes some from an array
// of its own, and formats a text.
const freeMain = `package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand"
	"mem"
	"sort"
	"strings"
)

var memory [1 << 18]byte

// worked is worked out when the program starts, by vr_init.
var worked = strings.Repeat("ab", 3, fixed())

var pool mem.Fixed

var _ = json.Valid

func fixed() mem.Allocator {
	pool = mem.NewFixed(memory[:])
	return pool.Allocator()
}

//vare:export vr_os_panic
func onPanic(msg *byte, n uintptr) { halt(msg, n) }

//vare:extern halt
func halt(msg *byte, n uintptr)

//vare:extern put
func put(text *byte, n uintptr)

func say(s string) { put(unsafe.StringData(s), uintptr(len(s))) }

func look(n int) string cant Odd {
	if n%2 == 1 {
		fail Odd("an odd number", n: n)
	}
	return worked[:n]
}

//vare:export
func kmain(n int32) int32 {
	_, err := look(1)
	say(err.Message)
	if err.Full() || context.allocator != nil {
		return 1
	}
	context.allocator = fixed()
	context.temp = context.allocator
	_, err = look(3)
	var b bytes.Buffer
	list := []int{3, 1, 2}
	sort.Ints(list)
	r := rand.New(rand.NewSource(1))
	_, _ = fmt.Fprintf(&b, "%v %s %d %d", err.Full(), err.Route(), list, r.Intn(1))
	say(b.String())
	if n == 0 {
		list[n+int32(len(list))] = 1
	}
	return 0
}
`

// freeHost is the other side of the test: a program in C that stands for the
// machine.
const freeHost = `#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
int32_t kmain(int32_t n);
void vr_init(void);
void put(const char *text, uintptr_t n) { fwrite(text, 1, n, stdout); putchar('\n'); }
void halt(const char *text, uintptr_t n) { put(text, n); exit(7); }
int main(void) {
	char a[16] = "abc", b[16];
	vr_init();
	if (memcmp(memcpy(b, a, 16), a, 16) != 0) return 2;
	if (strcmp(memmove(b + 1, b, 4), "abc") != 0) return 3;
	if (((unsigned char *)memset(b, 0x1ff, 3))[2] != 0xff || b[3] != 'c') return 4;
	if (kmain(1) != 0) return 5;
	return kmain(0);
}
`

// TestFreestanding builds the program as an object file with both backends:
// it needs nothing but the two functions that its machine has, and runs when
// a C program has them.
func TestFreestanding(t *testing.T) {
	nativeOnly(t)
	dir := asmProgram(t, map[string]string{"main.vare": strings.Replace(freeMain, "\t\"strings\"\n", "\t\"strings\"\n\t\"unsafe\"\n", 1)})
	host := filepath.Join(t.TempDir(), "host.c")
	write(t, filepath.Dir(host), "host.c", freeHost)
	builds := []struct {
		name string
		opts Options
	}{
		{"native", Options{Backend: BackendNative}},
		{"gcc", Options{Backend: BackendC, CC: "gcc"}},
		{"gcc, release", Options{Backend: BackendC, CC: "gcc", Release: true}},
		{"clang", Options{Backend: BackendC, CC: "clang"}},
		{"clang, release", Options{Backend: BackendC, CC: "clang", Release: true}},
	}
	want := "an odd number\ntrue look.Odd [1 2 3] 0\n"
	want += want + "panic: index out of range [3] with length 3\nroute: kmain\n"
	for _, b := range builds {
		t.Run(b.name, func(t *testing.T) {
			if b.opts.CC != "" {
				if _, err := exec.LookPath(b.opts.CC); err != nil {
					t.Skip(b.opts.CC + " is not installed")
				}
			}
			object := filepath.Join(t.TempDir(), "kernel.o")
			b.opts.Dir, b.opts.Output, b.opts.Target = dir, object, TargetFreestanding
			res, err := Build(b.opts)
			if err != nil || res.Diags.Len() > 0 {
				t.Fatalf("%v\n%s", err, diagnostics(t, res.Set, res.Diags))
			}
			if got := undefined(t, object); !slices.Equal(got, []string{"halt", "put"}) {
				t.Errorf("the object file needs %q, want halt and put alone", got)
			}
			cc, err := FindCC("")
			if err != nil {
				t.Skip("no C compiler is installed")
			}
			bin := filepath.Join(t.TempDir(), "kernel")
			if out, err := exec.Command(cc, "-no-pie", "-fno-builtin", "-o", bin, host, object).CombinedOutput(); err != nil {
				t.Fatalf("%v\n%s", err, out)
			}
			cmd := exec.Command("timeout", "-k", "5", "20", bin)
			out, _ := cmd.Output()
			if code := cmd.ProcessState.ExitCode(); code != 7 || !strings.HasPrefix(string(out), want) {
				t.Errorf("the program ends with %d, want 7, and says\n%swant\n%s", code, out, want)
			}
		})
	}
}

// undefined returns the names that the object file needs from others, sorted.
func undefined(t *testing.T, object string) []string {
	t.Helper()
	f, err := elf.Open(object)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	if f.Type != elf.ET_REL {
		t.Fatalf("the file is %s, want an object file", f.Type)
	}
	symbols, err := f.Symbols()
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, s := range symbols {
		if s.Section == elf.SHN_UNDEF && s.Name != "" {
			names = append(names, s.Name)
		}
	}
	slices.Sort(names)
	return names
}

const (
	// freeHook is what every freestanding program has.
	freeHook = "package main\n\n//vare:export vr_os_panic\nfunc onPanic(msg *byte, n uintptr) {\n\tfor {\n\t}\n}\n"
	// freeStart is the entry of one, which starts a thread.
	freeStart = "\nimport \"thread\"\n\n//vare:export\nfunc kmain() {\n\t_, _ = thread.Start(func() cant {})\n}\n"
)

// TestFreestandingMistakes has programs that cannot be freestanding ones.
func TestFreestandingMistakes(t *testing.T) {
	nativeOnly(t)
	if _, err := FindCC(""); err != nil {
		t.Skip("no C compiler is installed")
	}
	missing := func(names ...string) string {
		var b strings.Builder
		for _, n := range names {
			b.WriteString("main.vare:1:9: freestanding: thread or sync is used but " + n + " is not supplied (SPEC §13.1)\n")
		}
		return b.String()
	}
	tests := []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"no panic hook", map[string]string{"main.vare": "package main\n\n//vare:export\nfunc kmain() {}\n"},
			"main.vare:1:9: freestanding: vr_os_panic is not supplied: the program says what happens with the text of a panic (SPEC §13.1)\n"},
		{"a package that needs an operating system", map[string]string{"main.vare": strings.Replace(freeHook, "main\n", "main\n\nimport (\n\t\"log\"\n\t\"os\"\n\t\"time\"\n)\n\nvar _ = os.Exit\nvar _ = log.Println\nvar _ = time.Now\n", 1)},
			"main.vare:4:2: package log is not available for freestanding: it needs an operating system (SPEC §13.1)\n" +
				"main.vare:5:2: package os is not available for freestanding: it needs an operating system (SPEC §13.1)\n" +
				"main.vare:6:2: package time is not available for freestanding: it needs an operating system (SPEC §13.1)\n"},
		{"the heap of the system", map[string]string{"main.vare": strings.Replace(freeHook, "main\n", "main\n\nimport \"mem\"\n\nvar a = mem.Heap()\n", 1)},
			"main.vare:5:13: undefined: mem.Heap\n"},
		{"the terminal", map[string]string{"main.vare": strings.Replace(freeHook, "main\n", "main\n\nimport \"fmt\"\n\n//vare:export\nfunc kmain() { fmt.Println(1) }\n", 1)},
			"main.vare:6:20: undefined: fmt.Println\n"},
		{"println", map[string]string{"main.vare": freeHook + "\n//vare:export\nfunc kmain() {\n\tprintln(1)\n\tprint(2)\n}\n"},
			"main.vare:11:2: println is not available for freestanding: there is no standard error output (SPEC §13.1)\n" +
				"main.vare:12:2: print is not available for freestanding: there is no standard error output (SPEC §13.1)\n"},
		{"a function main", map[string]string{"main.vare": freeHook + "\nfunc main() {}\n"},
			"main.vare:9:6: freestanding: a program without an operating system has no function main: it is entered through its functions with //vare:export (SPEC §13.1)\n"},
		{"C beside it", map[string]string{"main.vare": freeHook, "twice.c": "int twice(int n) { return 2 * n; }\n"},
			"main.vare:1:9: freestanding: the package main has the C file twice.c: build it with your C compiler and link it with the object file of this program (SPEC §13.1)\n"},
		{"two functions with a name", map[string]string{"main.vare": freeHook + "\n//vare:export kmain\nfunc one() {}\n\n//vare:export kmain\nfunc two() {}\n"},
			"main.vare:13:6: two functions have the name kmain in C: main.one and main.two\n"},
		{"a thread without its layer", map[string]string{"main.vare": strings.Replace(freeHook, "main\n", "main\n"+freeStart, 1)},
			missing("vr_os_cond_signal", "vr_os_mutex_lock", "vr_os_mutex_unlock", "vr_os_thread_exit", "vr_os_thread_start")},
		{"a thread with a part of its layer, in assembly", map[string]string{"main.vare": strings.Replace(freeHook, "main\n", "main\n"+freeStart, 1),
			"hooks_amd64.s": ".text\n.global vr_os_thread_start, vr_os_thread_exit, vr_os_mutex_lock, vr_os_mutex_unlock\nvr_os_thread_start:\nvr_os_thread_exit:\nvr_os_mutex_lock:\nvr_os_mutex_unlock:\n\tret\n"},
			missing("vr_os_cond_signal")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := asmProgram(t, tt.files)
			for _, backend := range []string{BackendNative, BackendC} {
				res, err := Build(Options{Dir: dir, Output: filepath.Join(t.TempDir(), "kernel.o"), Backend: backend, Target: TargetFreestanding})
				if err != nil {
					t.Fatalf("%s: %v", backend, err)
				}
				if got := strings.ReplaceAll(diagnostics(t, res.Set, res.Diags), dir+"/", ""); got != tt.want {
					t.Errorf("%s: diagnostics:\n%swant:\n%s", backend, got, tt.want)
				}
			}
		})
	}
}

// entryAsm stands in front of all code and calls a function of the program.
// It starts with a mark that a boot loader would look for.
const entryAsm = `.section .boot
.global _start
	.ascii "MARK"
_start:
	call kmain
	mov edi, eax
	mov eax, 60
	syscall
`

// TestFreestandingEntry builds an executable with its entry and its address
// given. This machine runs it, since the entry asks Linux to end it.
func TestFreestandingEntry(t *testing.T) {
	nativeOnly(t)
	dir := asmProgram(t, map[string]string{"main.vare": freeHook + "\n//vare:export\nfunc kmain() int32 { return 5 }\n", "entry_amd64.s": entryAsm})
	bin := filepath.Join(t.TempDir(), "kernel")
	res, err := Build(Options{Dir: dir, Output: bin, Backend: BackendNative, Target: TargetFreestanding, Entry: "_start", Base: 0x10000000})
	if err != nil || res.Diags.Len() > 0 {
		t.Fatalf("%v\n%s", err, diagnostics(t, res.Set, res.Diags))
	}
	if got := run(t, bin); got != 5 {
		t.Errorf("the program ends with %d, want 5", got)
	}
	data, err := os.ReadFile(bin)
	if err != nil {
		t.Fatal(err)
	}
	f, err := elf.NewFile(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	first := f.Progs[0]
	for _, p := range f.Progs {
		if p.Type == elf.PT_LOAD && p.Flags&elf.PF_X != 0 {
			first = p
		}
	}
	mark := make([]byte, 4)
	if _, err := first.ReadAt(mark, int64(f.Entry-first.Vaddr)-4); err != nil || string(mark) != "MARK" || f.Entry-first.Vaddr > 0x1004 || f.Entry>>28 != 1 {
		t.Errorf("the entry is %#x in the segment at %#x, behind %q (%v); want it at the start, behind the mark", f.Entry, first.Vaddr, mark, err)
	}

	_, err = Build(Options{Dir: dir, Output: bin, Backend: BackendNative, Target: TargetFreestanding, Entry: "_begin"})
	appErr, ok := errors.FromError(err)
	if !ok || !appErr.HasRoute("Build->buildFreestanding->Compile->compile") {
		t.Errorf("an entry that nobody defines: %v", err)
	}
	t.Log(appErr.Route(), appErr.Message)
}

// TestFreestandingTwice has an object file of two that define one name.
func TestFreestandingTwice(t *testing.T) {
	nativeOnly(t)
	dir := asmProgram(t, map[string]string{"main.vare": freeHook, "hook_amd64.s": ".text\n.global vr_os_panic\nvr_os_panic:\n\thlt\n"})
	_, err := Build(Options{Dir: dir, Output: filepath.Join(t.TempDir(), "kernel.o"), Backend: BackendNative, Target: TargetFreestanding})
	appErr, ok := errors.FromError(err)
	if !ok {
		t.Fatalf("expected *errors.Error, got %T: %v", err, err)
	}
	if !appErr.HasRoute("Build->buildFreestanding->Join.SymbolDefinedTwice") || appErr.Metadata["symbol"] != "vr_os_panic" {
		t.Errorf("unexpected failure path: %s, %v", appErr.Route(), appErr.Metadata)
	}
}
