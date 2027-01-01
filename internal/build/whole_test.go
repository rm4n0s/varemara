package build

import (
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/std"
)

// libraryWith returns the library of the compiler with one more package, "odd", whose
// one file has the text.
func libraryWith(text string) Config {
	return Config{Std: overlay{std.FS, map[string]string{"odd/odd.vare": text}}}
}

// TestCheckLibrary: a package of the library is looked at whole, what nothing calls and
// the instances of what is generic included, and a place in it is printed as
// std:<path>.
//
// covers: VR-2027 VR-3255 VR-3257 VR-3258
func TestCheckLibrary(t *testing.T) {
	tests := []struct{ name, text, want string }{
		{"a package that keeps the rules", "func Twice(n int) int { return 2 * n }\n", ""},
		{"concrete hashing with an unrelated boxed type", "import \"runtime\"\n\ntype Nested struct{ Value any }\n\nfunc present(v any) bool { return v != nil }\n\nfunc Hash(v int) uint64 {\n if present(Nested{Value: v}) { return runtime.HashValue(v, 1) }\n return 0\n}\n", ""},
		{"a function that nothing calls", "func down(n int) int {\n\tif n == 0 {\n\t\treturn 0\n\t}\n\treturn down(n - 1)\n}\n",
			"std:odd/odd.vare:3:6: profile safety (SP-2): recursion: odd.down->odd.down\n"},
		{"a method", "type T struct{}\n\nfunc (t *T) Down(n int) {\n\tif n > 0 {\n\t\tt.Down(n - 1)\n\t}\n}\n",
			"std:odd/odd.vare:5:13: profile safety (SP-2): recursion: odd.T.Down->odd.T.Down\n"},
		{"a generic function", "func Last[S ~[]E, E any](s S) int {\n\tif len(s) == 0 {\n\t\treturn 0\n\t}\n\treturn Last[S, E](s[1:])\n}\n",
			"std:odd/odd.vare:3:6: profile safety (SP-2): recursion: odd.Last->odd.Last\n"},
		{"a method of a generic type", "type List[T any] struct{ next *List[T] }\n\nfunc (l *List[T]) Len() int {\n\tif l == nil {\n\t\treturn 0\n\t}\n\treturn 1 + l.next.Len()\n}\n",
			"std:odd/odd.vare:5:19: profile safety (SP-2): recursion: odd.List.Len->odd.List.Len\n"},
		{"a function of C", "//vare:extern\nfunc far()\n", "std:odd/odd.vare:4:6: profile safety (SP-3): odd.far has no body and no //vare:stack\n"},
		{"unsafe, which the list of the compiler does not have", "import \"unsafe\"\n\nvar P unsafe.Pointer\n",
			"std:odd/odd.vare:3:8: profile safety (SP-7): std/odd imports unsafe, and no line \"unsafe std/odd\" of the program's vare.mod allows it\n"},
		{"the memory of the system", "import \"mem\"\n\nfunc Memory() mem.Allocator { return mem.Heap() }\n",
			"std:odd/odd.vare:5:42: profile safety (SP-1): mem.Heap is named outside a start function\n"},
		{"the side of an if statement that the program does not have", "import \"mem\"\nimport \"runtime\"\n\nfunc Memory() mem.Allocator {\n\tif runtime.SealBuild() {\n\t\treturn nil\n\t} else {\n\t\treturn mem.Heap()\n\t}\n}\n", ""},
		{"a tracking allocator", "import \"mem\"\n\nfunc Count() *mem.Tracking { return mem.NewTracking(nil) }\n",
			"std:odd/odd.vare:5:41: profile safety (SP-2): mem.NewTracking is named: a tracking allocator asks for memory while it gives some, which is recursion; it is for tests\n"},
		{"a call of a function that only the running program knows", "import \"runtime\"\n\nfunc Call(fr *runtime.CallFrame) { runtime.CallFunc(fr) }\n",
			"std:odd/odd.vare:5:44: profile safety (SP-11): call through reflect: the compiler cannot know what is called\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, opts := range []Options{{Backend: BackendNative, Target: crossTarget}, {Backend: BackendC}, {Target: TargetFreestanding}} {
				if opts.Target != "" && strings.Contains(tt.text, "mem.Heap") {
					continue // there is none
				}
				opts.Loader = libraryWith("package odd\n\n" + tt.text)
				res, err := CheckLibrary("odd", opts)
				if err != nil {
					t.Fatal(err)
				}
				if got := diagnostics(t, res.Set, res.Diags); got != tt.want {
					t.Errorf("backend %q, target %q:\n%swant\n%s", opts.Backend, opts.Target, got, tt.want)
				}
			}
		})
	}
}

// TestCheckLibraryErrors: a package that is not there, and a generic function that the
// compiler does not know type arguments for.
func TestCheckLibraryErrors(t *testing.T) {
	for _, tt := range []struct{ path, text, route string }{
		{"even", "", "CheckLibrary.NoSourceFiles"},
		{"odd", "type shape interface {\n\t*int\n\tArea() int\n}\n\nfunc Area[S interface {\n\t*int\n\tArea() int\n}](s S) int { return 0 }\n", "CheckLibrary->instanceUses->instanceUses.func1.NoTypeArguments"},
	} {
		_, err := CheckLibrary(tt.path, Options{Loader: libraryWith("package odd\n\n" + tt.text)})
		appErr, ok := errors.FromError(err)
		if !ok {
			t.Fatalf("%s: expected *errors.Error, got %T", tt.path, err)
		}
		if !appErr.HasRoute(tt.route) {
			t.Errorf("unexpected failure path: %s", appErr.Route())
		}
	}
}

// freeProfile is a freestanding program with the safety profile that uses each of the
// packages that have to be in it.
const freeProfile = `package main

import (
	"cmp"
	"math/bits"
	"mem"
	"runtime"
	"sync/atomic"
	"unicode/utf8"
	"unsafe"
)

var (
	memory [1 << 12]byte
	pool   mem.Fixed
	calls  atomic.Int32
	text   [512]byte
)

//vare:extern put
//vare:stack 4096
func put(text *byte, n uintptr)

//vare:extern halt
//vare:stack 4096
//vare:noreturn
func halt(msg *byte, n uintptr)

//vare:panic
func onPanic(p *runtime.Panic) { halt(&text[0], uintptr(p.Text(text[:]))) }

//vare:startup
func start() mem.Allocator {
	pool = mem.NewFixed(memory[:])
	return &pool
}

func number(n int) {
	var digits [20]byte
	i := len(digits)
	for {
		i--
		digits[i] = byte('0' + n%10)
		n /= 10
		if n == 0 {
			break
		}
	}
	put(&digits[i], uintptr(len(digits)-i))
}

//vare:startup
//vare:export
func kmain(n int32) int32 {
	context.allocator = start()
	runtime.SealStart()
	list := make([]int, 4)
	for i := range list {
		list[i] = bits.OnesCount(uint(i)) + cmp.Compare(i, 2)
		calls.Add(1)
	}
	number(list[3])
	number(int(calls.Load()))
	number(utf8.RuneCountInString("aß€"))
	number(int(*(*int64)(unsafe.Pointer(&list[3]))))
	return int32(list[n])
}
`

const freeProfileHost = `#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
int32_t kmain(int32_t n);
void vr_init(void);
void put(const char *text, uintptr_t n) { fwrite(text, 1, n, stdout); putchar('\n'); }
void halt(const char *text, uintptr_t n) { put(text, n); exit(7); }
int main(void) {
	vr_init();
	return kmain(3) == 3 ? kmain(4) : 1;
}
`

// TestFreestandingProfile builds a freestanding program with the safety profile through
// every backend and runs it.
//
// covers: VR-3252
func TestFreestandingProfile(t *testing.T) {
	nativeOnly(t)
	dir := asmProgram(t, map[string]string{"main.vare": freeProfile, "vare.mod": "module free\n\nprofile safety\nunsafe free\n"})
	numbers := "3\n4\n3\n3\n"
	runFree(t, dir, freeProfileHost, []string{"halt", "put"}, numbers+strings.Replace(numbers, "4", "8", 1)+"panic: index out of range [4] with length 4\nroute: kmain\n", 7)
}
