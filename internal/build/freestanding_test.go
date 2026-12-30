package build

import (
	"bytes"
	"debug/elf"
	"debug/macho"
	"encoding/binary"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/hosttest"
	"github.com/rm4n0s/varemara/internal/obj"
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
	"runtime"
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

var panicText [1024]byte

//vare:panic
func onPanic(p *runtime.Panic) { halt(&panicText[0], uintptr(p.Text(panicText[:]))) }

//vare:extern halt
//vare:noreturn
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
// it needs nothing but the two functions that its machine has, and runs when a C program has them.
// covers: VR-1134
func TestFreestanding(t *testing.T) {
	dir := asmProgram(t, map[string]string{"main.vare": strings.Replace(freeMain, "\t\"strings\"\n", "\t\"strings\"\n\t\"unsafe\"\n", 1)})
	want := "an odd number\ntrue look.Odd [1 2 3] 0\n"
	want += want + "panic: index out of range [3] with length 3\nroute: kmain\n"
	runFree(t, dir, freeHost, []string{"halt", "put"}, want, 7)
}

// runFree builds the freestanding program in dir in every way, checks that it
// needs the given names alone, links it with the C program host, and compares
// what that writes and its exit code.
func runFree(t *testing.T, dir, host string, needs []string, want string, wantCode int) {
	t.Helper()
	source := filepath.Join(t.TempDir(), "host.c")
	write(t, filepath.Dir(source), "host.c", host)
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
	for _, b := range builds {
		t.Run(b.name, func(t *testing.T) {
			twin, commands := "", func() []string { return nil }
			if b.opts.CC != "" {
				if _, err := exec.LookPath(b.opts.CC); err != nil {
					t.Skip(b.opts.CC + " is not installed")
				}
				b.opts.CC, twin = hosttest.TwinCC(t, b.opts.CC)
				b.opts.CC, commands = loggingCC(t, b.opts.CC)
			}
			object := filepath.Join(t.TempDir(), "kernel.o")
			b.opts.Dir, b.opts.Output, b.opts.Target = dir, object, TargetFreestanding
			res, err := Build(b.opts)
			if list := commands(); err != nil && len(list) > 0 && stoppedJoining(list) {
				hosttest.LinuxAMD64(t, joiner)
			}
			if err != nil || res.Diags.Len() > 0 {
				t.Fatalf("%v\n%s", err, diagnostics(t, res.Set, res.Diags))
			}
			if got := undefined(t, object); !slices.Equal(got, needs) {
				t.Errorf("the object file needs %q, want %q alone", got, needs)
			}
			flags := []string{"-no-pie"}
			switch {
			case twin != "":
				object, flags = twin, hosttest.TwinFlags(t, twin)
			case runtime.GOOS == "darwin" && b.opts.Backend == BackendNative:
				if why := hosttest.NoIntel(t); why != "" {
					t.Skip(why)
				}
				object, flags = machObject(t, object), []string{"-arch", "x86_64"}
			default:
				hosttest.LinuxAMD64(t, "the program that the object file is linked into")
			}
			cc, err := FindCC("")
			if err != nil {
				t.Skip("no C compiler is installed")
			}
			bin := filepath.Join(t.TempDir(), "kernel")
			if out, err := exec.Command(cc, append(flags, "-fno-builtin", "-pthread", "-o", bin, source, object)...).CombinedOutput(); err != nil {
				t.Fatalf("%v\n%s", err, out)
			}
			cmd := hosttest.Timed(t, 20, bin)
			out, _ := cmd.Output()
			if code := cmd.ProcessState.ExitCode(); code != wantCode || strings.TrimSpace(string(out)) != strings.TrimSpace(want) {
				t.Errorf("the program ends with %d, want %d, and says\n%swant\n%s", code, wantCode, out, want)
			}
		})
	}
}

// machObject writes the object file that the native backend wrote once more, for
// macOS on x86-64, and returns its name. A freestanding program calls no system, so
// its code is right there too, and a Mac runs it, on arm64 with Rosetta.
func machObject(t *testing.T, object string) string {
	t.Helper()
	file, err := elf.Open(object)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = file.Close() }()
	u := &obj.Unit{}
	number := map[elf.SectionIndex]int{elf.SHN_UNDEF: obj.UndefinedSection}
	for i, s := range file.Sections {
		if s.Flags&elf.SHF_ALLOC == 0 {
			continue // the tables, which the other format has in its own way
		}
		out := obj.UnitSection{Name: s.Name, Align: s.Addralign, Code: s.Flags&elf.SHF_EXECINSTR != 0, Writes: s.Flags&elf.SHF_WRITE != 0}
		if s.Type == elf.SHT_NOBITS {
			out.Zeros = s.Size
		} else if out.Data, err = s.Data(); err != nil {
			t.Fatal(err)
		}
		number[elf.SectionIndex(i)] = len(u.Sections)
		u.Sections = append(u.Sections, out)
	}
	symbols, err := file.Symbols()
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range symbols {
		section, ok := number[s.Section]
		if !ok {
			t.Fatalf("the symbol %q is in the section %v, which is not a part of the program", s.Name, s.Section)
		}
		u.Symbols = append(u.Symbols, obj.UnitSymbol{Name: s.Name, Section: section, Offset: s.Value, Size: s.Size,
			Global: elf.ST_BIND(s.Info) == elf.STB_GLOBAL, OfSection: elf.ST_TYPE(s.Info) == elf.STT_SECTION})
	}
	kinds := map[elf.R_X86_64]obj.RelocKind{elf.R_X86_64_PC32: obj.RelocPC32, elf.R_X86_64_PLT32: obj.RelocPLT32, elf.R_X86_64_64: obj.RelocAbs64, elf.R_X86_64_32: obj.RelocAbs32}
	for _, s := range file.Sections {
		if s.Type != elf.SHT_RELA {
			continue
		}
		data, err := s.Data()
		if err != nil {
			t.Fatal(err)
		}
		list := make([]elf.Rela64, len(data)/24)
		if err := binary.Read(bytes.NewReader(data), binary.LittleEndian, list); err != nil {
			t.Fatal(err)
		}
		for _, r := range list {
			kind, ok := kinds[elf.R_X86_64(elf.R_TYPE64(r.Info))]
			if !ok {
				t.Fatalf("a reference of the kind %v in %s", elf.R_X86_64(elf.R_TYPE64(r.Info)), s.Name)
			}
			// The first symbol of the file is none, and Symbols leaves it out.
			u.Relocs = append(u.Relocs, obj.Reloc{Section: number[elf.SectionIndex(s.Info)], Offset: r.Off, Kind: kind, Symbol: int(elf.R_SYM64(r.Info)) - 1, Addend: r.Addend})
		}
	}
	var buf bytes.Buffer
	if err := obj.WriteMachO(&buf, u); err != nil {
		t.Fatal(err)
	}
	return write(t, t.TempDir(), "mach.o", buf.String())
}

// freeInit is a freestanding program with functions init, whose variables
// have their values without a call.
const freeInit = `package main

import "runtime"

var squares [8]int

var calls = 0

func init() {
	for i := range squares {
		squares[i] = i * i
	}
	calls++
}

func init() { calls = calls*10 + squares[1] }

//vare:panic
func onPanic(p *runtime.Panic) { halt() }

//vare:extern halt
//vare:noreturn
func halt()

//vare:export
func kmain() int32 { return int32(calls*100 + squares[7]) }
`

// TestFreestandingInit builds a program whose functions init vr_init runs, in
// their order (SPEC §13.1).
func TestFreestandingInit(t *testing.T) {
	dir := asmProgram(t, map[string]string{"main.vare": freeInit})
	host := `#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
int32_t kmain(void);
void vr_init(void);
void halt(void) { exit(7); }
int main(void) {
	printf("%d\n", (int)kmain());
	vr_init();
	printf("%d\n", (int)kmain());
	return 0;
}
`
	runFree(t, dir, host, []string{"halt"}, "0\n1149\n", 0)
}

// freeThreads is a freestanding program that uses threads: mutexes, condition
// variables, channels and groups, and an allocator that it guards itself.
const freeThreads = `package main

import (
	"mem"
	"runtime"
	"sync"
	"thread"
	"unsafe"
)

var memory [1 << 20]byte

// guarded is a pool that several threads use.
type guarded struct {
	mutex sync.Mutex
	pool  mem.Pool
}

func (g *guarded) Alloc(size, align uintptr) unsafe.Pointer {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	return g.pool.Alloc(size, align)
}

func (g *guarded) Free(p unsafe.Pointer) {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	g.pool.Free(p)
}

func (g *guarded) Resize(p unsafe.Pointer, oldSize, newSize, align uintptr) unsafe.Pointer {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	return g.pool.Resize(p, oldSize, newSize, align)
}

func (g *guarded) FreeAll() {}

var shared guarded

var panicText [1024]byte

//vare:panic
func onPanic(p *runtime.Panic) { halt(&panicText[0], uintptr(p.Text(panicText[:]))) }

//vare:extern halt
//vare:noreturn
func halt(msg *byte, n uintptr)

// The thread layer is in C.

//vare:extern vr_os_thread_start
func osThreadStart(fn, arg unsafe.Pointer) int32

//vare:extern vr_os_thread_exit
func osThreadExit()

//vare:extern vr_os_yield
func osYield()

//vare:extern vr_os_mutex_lock
func osMutexLock(m *uint32)

//vare:extern vr_os_mutex_unlock
func osMutexUnlock(m *uint32)

//vare:extern vr_os_cond_wait
func osCondWait(c, m *uint32)

//vare:extern vr_os_cond_signal
func osCondSignal(c *uint32)

//vare:extern vr_os_cond_broadcast
func osCondBroadcast(c *uint32)

func add(in *sync.Chan[int], out *sync.Chan[int], limit int) int cant TooMany {
	sum := 0
	for {
		n, ok := in.Recv()
		if !ok {
			break
		}
		sum += n
		runtime.Yield()
	}
	out.Send(sum)
	if sum > limit {
		fail TooMany("more than the thread may have", limit: limit)
	}
	return sum
}

//vare:export
func kmain(limit int32) int32 {
	shared.pool = mem.NewPool(memory[:], 4096)
	context.allocator = &shared
	in, out := sync.NewChan[int](2), sync.NewChan[int](0)
	var threads [4]*thread.Thread
	for i := range threads {
		most := int(limit)
		t, err := thread.Start(func() cant { _ = try add(in, out, most) })
		if err != nil {
			return -1
		}
		threads[i] = t
	}
	for i := 1; i <= 1000; i++ {
		in.Send(i)
	}
	in.Close()
	sum := 0
	for range threads {
		n, _ := out.Recv()
		sum += n
	}
	failed := int32(0)
	for _, t := range threads {
		err := t.Join()
		if err != nil && err.HasRoute(kmain.func1->add.TooMany) {
			failed++
		}
	}
	in.Free()
	out.Free()
	if sum != 500500 || shared.pool.InUse() != 0 {
		return -2
	}
	return failed
}
`

// threadHost has the thread layer, over the one of its own system: a mutex
// and a condition variable of one word each, as a kernel would have them.
const threadHost = `#include <pthread.h>
#include <sched.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
int32_t kmain(int32_t limit);
void halt(const char *text, uintptr_t n) { fwrite(text, 1, n, stdout); exit(9); }

struct start { void (*fn)(void *); void *arg; };
static void *enter(void *p) {
	struct start s = *(struct start *)p;
	free(p);
	s.fn(s.arg);
	abort(); /* it ends in vr_os_thread_exit */
}
static int refuse;
int32_t vr_os_thread_start(void *fn, void *arg) {
	pthread_t t;
	if (refuse) return 0;
	struct start *s = malloc(sizeof *s);
	s->fn = (void (*)(void *))(uintptr_t)fn;
	s->arg = arg;
	if (pthread_create(&t, 0, enter, s) != 0) return 0;
	pthread_detach(t);
	return 1;
}
void vr_os_thread_exit(void) { pthread_exit(0); }
void vr_os_yield(void) { sched_yield(); }
void vr_os_mutex_lock(uint32_t *m) { while (__atomic_exchange_n(m, 1, __ATOMIC_ACQUIRE)) sched_yield(); }
void vr_os_mutex_unlock(uint32_t *m) { __atomic_store_n(m, 0, __ATOMIC_RELEASE); }
void vr_os_cond_wait(uint32_t *c, uint32_t *m) {
	uint32_t seen = __atomic_load_n(c, __ATOMIC_RELAXED);
	vr_os_mutex_unlock(m);
	while (__atomic_load_n(c, __ATOMIC_ACQUIRE) == seen) sched_yield();
	vr_os_mutex_lock(m);
}
void vr_os_cond_signal(uint32_t *c) { __atomic_add_fetch(c, 1, __ATOMIC_RELEASE); }
void vr_os_cond_broadcast(uint32_t *c) { __atomic_add_fetch(c, 1, __ATOMIC_RELEASE); }

int main(void) {
	int32_t none = kmain(1000000), all = kmain(-1);
	refuse = 1;
	printf("%d %d %d\n", none, all, kmain(0));
	return 0;
}
`

// TestFreestandingThreads runs threads on a layer that the machine supplies.
// covers: VR-1142
func TestFreestandingThreads(t *testing.T) {
	dir := asmProgram(t, map[string]string{"main.vare": freeThreads})
	runFree(t, dir, threadHost, []string{"halt", "vr_os_cond_broadcast", "vr_os_cond_signal", "vr_os_cond_wait", "vr_os_mutex_lock",
		"vr_os_mutex_unlock", "vr_os_thread_exit", "vr_os_thread_start", "vr_os_yield"}, "0 4 -1", 0)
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
	freeHook = "package main\n\nimport \"runtime\"\n\n//vare:panic\nfunc onPanic(p *runtime.Panic) {\n\tfor {\n\t}\n}\n"
	// freeStart is the entry of one, which starts a thread.
	freeStart = "\n//vare:export\nfunc kmain() {\n\t_, _ = thread.Start(func() cant {})\n}\n"
)

// TestFreestandingOtherMachine has C compilers that write the object file for
// another machine, with an assembly file beside the C and without: the build fails
// and leaves no file, and does not say that it is done.
func TestFreestandingOtherMachine(t *testing.T) {
	object := func(machine elf.Machine) string {
		var b bytes.Buffer
		header := elf.Header64{Ident: [16]byte{0x7f, 'E', 'L', 'F', 2, 1, 1}, Type: uint16(elf.ET_REL), Machine: uint16(machine), Version: 1, Ehsize: 64, Shentsize: 64}
		if err := binary.Write(&b, binary.LittleEndian, header); err != nil {
			t.Fatal(err)
		}
		return b.String()
	}
	var mach bytes.Buffer
	if err := binary.Write(&mach, binary.LittleEndian, []uint32{macho.Magic64, uint32(macho.CpuArm64), 0, uint32(macho.TypeObj), 0, 0, 0, 0}); err != nil {
		t.Fatal(err)
	}
	asmFile := map[string]string{"seven_amd64.s": asmSeven}
	tests := []struct {
		name, object string
		files        map[string]string
		want         string // the machine in the metadata, or "" for a build that is done
	}{
		{"x86-64", object(elf.EM_X86_64), nil, ""},
		{"arm64", object(elf.EM_AARCH64), nil, "ELF EM_AARCH64"},
		{"a Mac", mach.String(), nil, "Mach-O CpuArm64"},
		{"a Mac, with assembly", mach.String(), asmFile, "Mach-O CpuArm64"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			work := t.TempDir()
			dir := asmProgram(t, map[string]string{"main.vare": freeHook})
			for name, content := range tt.files {
				write(t, dir, name, content)
			}
			// It writes the object to the file behind -o.
			cc := write(t, work, "cc", "#!/bin/sh\nout= last=\nfor a; do [ \"$last\" = -o ] && out=$a; last=$a; done\n[ -z \"$out\" ] || cp '"+write(t, work, "object", tt.object)+"' \"$out\"\n")
			if err := os.Chmod(cc, 0o700); err != nil {
				t.Fatal(err)
			}
			output := filepath.Join(work, "kernel.o")
			_, err := Build(Options{Dir: dir, Output: output, Backend: BackendC, CC: cc, Target: TargetFreestanding})
			if tt.want == "" {
				if err != nil {
					t.Error(err)
				}
				return
			}
			if meta := wantError(t, err, TagObjectOfOtherMachine, "Build->freestandingC->checkObject.ObjectOfOtherMachine"); meta["object"] != tt.want || meta["cc"] != cc {
				t.Errorf("metadata %v, want the object %s", meta, tt.want)
			}
			if _, err := os.Stat(output); err == nil {
				t.Error("the object file for another machine is still there")
			}
		})
	}
}

// freeProgram returns a freestanding program with more imports, and what stands behind
// the handler.
func freeProgram(imports, decls string) string {
	return strings.Replace(freeHook, "main\n", "main\n\nimport ("+imports+")\n", 1) + decls
}

// TestFreestandingMistakes has programs that cannot be freestanding ones.
// covers: VR-1127 VR-1141 VR-1126 VR-1128 VR-1130 VR-0060
func TestFreestandingMistakes(t *testing.T) {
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
		{"no panic handler", map[string]string{"main.vare": "package main\n\n//vare:export\nfunc kmain() {}\n"},
			"main.vare:1:9: a freestanding program needs a function with //vare:panic: it says what happens when the program cannot go on (SPEC §22.10)\n"},
		{"a package that needs an operating system", map[string]string{"main.vare": freeProgram("\n\t\"log\"\n\t\"os\"\n\t\"time\"\n", "\nvar _ = os.Exit\nvar _ = log.Println\nvar _ = time.Now\n")},
			"main.vare:4:2: package log is not available for freestanding: it needs an operating system (SPEC §13.1)\n" +
				"main.vare:5:2: package os is not available for freestanding: it needs an operating system (SPEC §13.1)\n" +
				"main.vare:6:2: package time is not available for freestanding: it needs an operating system (SPEC §13.1)\n"},
		{"the heap of the system", map[string]string{"main.vare": freeProgram("\"mem\"", "\nvar a = mem.Heap()\n")},
			"main.vare:13:13: undefined: mem.Heap\n"},
		{"the terminal", map[string]string{"main.vare": freeProgram("\"fmt\"", "\n//vare:export\nfunc kmain() { fmt.Println(1) }\n")},
			"main.vare:14:20: undefined: fmt.Println\n"},
		{"println", map[string]string{"main.vare": freeHook + "\n//vare:export\nfunc kmain() {\n\tprintln(1)\n\tprint(2)\n}\n"},
			"main.vare:13:2: println is not available for freestanding: there is no standard error output (SPEC §13.1)\n" +
				"main.vare:14:2: print is not available for freestanding: there is no standard error output (SPEC §13.1)\n"},
		{"a function main", map[string]string{"main.vare": freeHook + "\nfunc main() {}\n"},
			"main.vare:11:6: freestanding: a program without an operating system has no function main: it is entered through its functions with //vare:export (SPEC §13.1)\n"},
		{"C beside it", map[string]string{"main.vare": freeHook, "twice.c": "int twice(int n) { return 2 * n; }\n"},
			"main.vare:1:9: freestanding: the package main has the C file twice.c: build it with your C compiler and link it with the object file of this program (SPEC §13.1)\n"},
		{"two functions with a name", map[string]string{"main.vare": freeHook + "\n//vare:export kmain\nfunc one() {}\n\n//vare:export kmain\nfunc two() {}\n"},
			"main.vare:15:6: two functions have the name kmain in C: main.one and main.two\n"},
		// The tree that thread.Start grows its leaf on has a mutex of sync,
		// which waits with the condition variables of the layer.
		{"a thread without its layer", map[string]string{"main.vare": freeProgram("\"thread\"", freeStart)},
			missing("vr_os_cond_broadcast", "vr_os_cond_signal", "vr_os_cond_wait", "vr_os_mutex_lock", "vr_os_mutex_unlock", "vr_os_thread_exit", "vr_os_thread_start")},
		{"a thread with a part of its layer, in assembly", map[string]string{"main.vare": freeProgram("\"thread\"", freeStart),
			"hooks_amd64.s": ".text\n.global vr_os_thread_start, vr_os_thread_exit, vr_os_mutex_lock, vr_os_mutex_unlock\nvr_os_thread_start:\nvr_os_thread_exit:\nvr_os_mutex_lock:\nvr_os_mutex_unlock:\n\tret\n"},
			missing("vr_os_cond_broadcast", "vr_os_cond_signal", "vr_os_cond_wait")},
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
// given. This machine runs it when it is Linux on x86-64, since the entry asks
// Linux to end it. What cannot be written is an error with its tag and route.
func TestFreestandingEntry(t *testing.T) {
	dir := asmProgram(t, map[string]string{"main.vare": freeHook + "\n//vare:export\nfunc kmain() int32 { return 5 }\n", "entry_amd64.s": entryAsm})
	bin := filepath.Join(t.TempDir(), "kernel")
	res, err := Build(Options{Dir: dir, Output: bin, Backend: BackendNative, Target: TargetFreestanding, Entry: "_start", Base: 0x10000000})
	if err != nil || res.Diags.Len() > 0 {
		t.Fatalf("%v\n%s", err, diagnostics(t, res.Set, res.Diags))
	}
	if !hosttest.RunsLinuxAMD64() {
		t.Log("the program is for Linux on x86-64, and is not run on this machine")
	} else if got := run(t, bin); got != 5 {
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
	if !ok || !appErr.HasRoute("Build->buildFreestanding->Compile->compile->linker.resolve.UndefinedSymbol") {
		t.Errorf("an entry that nobody defines: %v", err)
	}

	opts := Options{Dir: dir, Output: "/no/such/directory/kernel", Backend: BackendNative, Target: TargetFreestanding, Entry: "_start"}
	_, err = Build(opts)
	wantError(t, err, obj.TagExeWriteFailed, "Build->buildFreestanding->writeExecutable->Output.create.ExeWriteFailed")
	opts.Output, opts.Keep = bin, filepath.Join(write(t, t.TempDir(), "file", "in the way"), "sub")
	_, err = Build(opts)
	wantError(t, err, TagKeepWriteFailed, "Build->buildFreestanding->Options.keepImage.KeepWriteFailed")
	opts.Output, opts.Keep, opts.Entry = "/no/such/directory/kernel.o", "", ""
	_, err = Build(opts)
	wantError(t, err, obj.TagObjectWriteFailed, "Build->buildFreestanding->Output.create.ObjectWriteFailed")
}

// TestFreestandingCPU builds a program with an instruction for cryptography
// that x86-64 has: the target decides about it, and not the machine of the
// compiler, so the program is the same on every one.
func TestFreestandingCPU(t *testing.T) {
	const program = `
//vare:export
//vare:cpu %s
func kmain(a, b *simd.U64x2) { *a = simd.CLMul(*a, *b, 0) }
`
	pclmulqdq := []byte{0x0f, 0x3a, 0x44}
	for feature, want := range map[string]bool{"pclmul": true, "pmull": false} {
		dir := asmProgram(t, map[string]string{"main.vare": strings.Replace(freeHook, "main\n", "main\n\nimport \"simd\"\n", 1) + fmt.Sprintf(program, feature)})
		bin := filepath.Join(t.TempDir(), "kernel")
		res, err := Build(Options{Dir: dir, Output: bin, Backend: BackendNative, Target: TargetFreestanding, Entry: "kmain"})
		if err != nil || res.Diags.Len() > 0 {
			t.Fatalf("%s: %v\n%s", feature, err, diagnostics(t, res.Set, res.Diags))
		}
		data, err := os.ReadFile(bin)
		if err != nil {
			t.Fatal(err)
		}
		if got := bytes.Contains(data, pclmulqdq); got != want {
			t.Errorf("//vare:cpu %s: the program has the instruction pclmulqdq: %v, want %v", feature, got, want)
		}
	}
}

// TestFreestandingTwice has an object file of two that define one name.
// covers: VR-0022
func TestFreestandingTwice(t *testing.T) {
	dir := asmProgram(t, map[string]string{"main.vare": freeHook + "\n//vare:export\nfunc kmain() {}\n", "hook_amd64.s": ".text\n.global kmain\nkmain:\n\thlt\n"})
	_, err := Build(Options{Dir: dir, Output: filepath.Join(t.TempDir(), "kernel.o"), Backend: BackendNative, Target: TargetFreestanding})
	appErr, ok := errors.FromError(err)
	if !ok {
		t.Fatalf("expected *errors.Error, got %T: %v", err, err)
	}
	if !appErr.HasRoute("Build->buildFreestanding->Join.SymbolDefinedTwice") || appErr.Metadata["symbol"] != "kmain" {
		t.Errorf("unexpected failure path: %s, %v", appErr.Route(), appErr.Metadata)
	}
}
