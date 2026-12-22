package build

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/std"
)

// freeAgain is a freestanding program whose panic handler panics.
const freeAgain = `package main

import (
	"runtime"
	"unsafe"
)

var text [64]byte

//vare:panic
func onPanic(p *runtime.Panic) {
	put(&text[0], uintptr(p.Text(text[:])))
	text[p.Line*100] = 1
	put(&text[0], 0)
	for {
	}
}

//vare:extern put
func put(text *byte, n uintptr)

//vare:export
func kmain(p unsafe.Pointer) { *(*[4]byte)(p) = [4]byte{}; panic("stop") }
`

// haltHost stands for the machine of that program. A program of a system may not stop
// the processor, and gets a signal in its place: the instruction is the one that halts,
// and the program goes on behind it as after an interrupt.
const haltHost = `#define _GNU_SOURCE
#include <signal.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <ucontext.h>
void kmain(void *p);
void vr_init(void);
void put(const char *text, uintptr_t n) { printf("%d:%.*s\n", (int)n, (int)n, text); }
static int halts;
static void halted(int sig, siginfo_t *info, void *context) {
	ucontext_t *u = context;
	(void)sig; (void)info;
	if (*(unsigned char *)u->uc_mcontext.gregs[REG_RIP] != 0xf4) _Exit(3);
	if (++halts == 3) { printf("halted three times\n"); fflush(stdout); _Exit(7); }
	u->uc_mcontext.gregs[REG_RIP]++;
}
int main(void) {
	struct sigaction a = {0};
	char room[4];
	a.sa_sigaction = halted;
	a.sa_flags = SA_SIGINFO;
	sigaction(SIGSEGV, &a, NULL);
	vr_init();
	kmain(room);
	return 0;
}
`

// TestHaltedForGood: a panic of the panic handler does not call it again in a program
// without an operating system, and stops the processor in a loop.
//
// covers: VR-2059 VR-2060
func TestHaltedForGood(t *testing.T) {
	nativeOnly(t)
	dir := asmProgram(t, map[string]string{"main.vare": freeAgain})
	runFree(t, dir, haltHost, []string{"put"}, "25:panic: stop\nroute: kmain\n\nhalted three times\n", 7)
}

// TestInterruptsStay: no file of the runtime turns interrupts on or off, so a panic
// handler finds them as they were.
//
// covers: VR-2068
func TestInterruptsStay(t *testing.T) {
	turns := regexp.MustCompile(`(?m)^\s*(cli|sti|popf[qdw]?)\b`)
	files := 0
	err := fs.WalkDir(std.FS, "runtime", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".s") {
			return err
		}
		files++
		text, err := fs.ReadFile(std.FS, path)
		if err != nil {
			return err
		}
		if m := turns.Find(text); m != nil {
			t.Errorf("%s has the instruction %s", path, strings.TrimSpace(string(m)))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if files < 5 {
		t.Errorf("%d assembly files in the runtime, want at least 5", files)
	}
}
