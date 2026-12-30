package cgen_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/cgen"
	"github.com/rm4n0s/varemara/internal/hosttest"
	"github.com/rm4n0s/varemara/internal/lower"
)

// writeLimitMain stands for a system with the write of macOS: it refuses 2 GB,
// writes less than it is asked for now and then, and says what it was asked.
// Nothing reads the memory, so there is none.
const writeLimitMain = `#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
_Noreturn void vr_panic(void);
_Noreturn void vr_panic(void) { abort(); } /* the runtime, which is not here */
int64_t limited(int32_t fd, void *p, uint64_t n);
void run(int32_t fd, uint64_t at, int64_t n);
static int calls;
int64_t limited(int32_t fd, void *p, uint64_t n) {
    calls++;
    printf("%d %llu %llu\n", fd, (unsigned long long)(uintptr_t)p, (unsigned long long)n);
    if (n > INT32_MAX || calls == 7) { return -1; }
    return calls == 2 ? 24 : (int64_t)n;
}
int main(void) {
    run(1, 4096, 3221225472);
    run(2, 4096, 5);
    run(2, 4096, 0);
    run(2, 4096, 2147483648);
    return 0;
}
`

// TestWriteLimit: what the program prints goes out also when it is more than
// the system takes at once (macOS: less than 2 GB, SPEC §16.6). The test takes
// osWrite out of the layer over a C library and gives it a write of its own.
func TestWriteLimit(t *testing.T) {
	layer, err := os.ReadFile("../../std/runtime/os_libc.vare")
	if err != nil {
		t.Fatal(err)
	}
	from, to := strings.Index(string(layer), "\n// maxWrite is "), strings.Index(string(layer), "\n// osExit ends ")
	if from < 0 || to < from {
		t.Fatal("os_libc.vare: maxWrite is not in front of osExit")
	}
	printLayer, err := os.ReadFile("../../std/runtime/print_libc.vare")
	if err != nil {
		t.Fatal(err)
	}
	_, body, ok := strings.Cut(string(printLayer), "\nfunc osWrite(")
	if !ok {
		t.Fatal("print_libc.vare: missing osWrite")
	}
	src := `package main

import "unsafe"

//vare:extern limited
func write(fd int32, p unsafe.Pointer, n uintptr) int
` + string(layer[from:to]) + "\nfunc osWrite(" + body + `
//vare:export run
func run(fd int32, at uintptr, n int) { osWrite(fd, unsafe.Pointer(at), n) }
`
	const want = "1 4096 1073741824\n" +
		"1 1073745920 1073741824\n" + // 24 bytes of it are written
		"1 1073745944 1073741824\n" +
		"1 2147487768 1073741800\n" +
		"2 4096 5\n" +
		"2 4096 1073741824\n" +
		"2 1073745920 1073741824\n" // fails: the rest is dropped

	dir := t.TempDir()
	source, piece, main := filepath.Join(dir, "a.vare"), filepath.Join(dir, "a.c"), filepath.Join(dir, "main.c")
	if err := os.WriteFile(source, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	code := generateAs(t, source, false, cgen.Options{SymbolPrefix: hostPrefix()}, lower.Options{})
	for file, text := range map[string]string{piece: code, main: writeLimitMain} {
		if err := os.WriteFile(file, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, cc := range needCCs(t) {
		object, program := filepath.Join(dir, "a.o"), filepath.Join(dir, "a")
		if out, err := exec.Command(cc, append(cgen.Flags(false), "-c", "-o", object, piece)...).CombinedOutput(); err != nil {
			t.Fatalf("%s: %v\n%s", cc, err, out)
		}
		if out, err := exec.Command(cc, "-std=c11", "-o", program, main, object).CombinedOutput(); err != nil {
			t.Fatalf("%s: %v\n%s", cc, err, out)
		}
		out, err := hosttest.Timed(t, 20, program).CombinedOutput()
		if err != nil || string(out) != want {
			t.Errorf("%s: %v, %q, want %q", cc, err, out, want)
		}
	}
}
