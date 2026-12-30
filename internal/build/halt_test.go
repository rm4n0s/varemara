package build

import (
	"fmt"
	"io/fs"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/hosttest"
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
#ifdef __APPLE__
#define _XOPEN_SOURCE 700
#define _DARWIN_C_SOURCE
#endif
#include <signal.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <ucontext.h>
#ifdef __APPLE__
#define PLACE(u) (u)->uc_mcontext->__ss.__rip
#else
#define PLACE(u) (u)->uc_mcontext.gregs[REG_RIP]
#endif
void kmain(void *p);
void vr_init(void);
void put(const char *text, uintptr_t n) { printf("%d:%.*s\n", (int)n, (int)n, text); }
static int halts;
static void halted(int sig, siginfo_t *info, void *context) {
	ucontext_t *u = context;
	(void)sig; (void)info;
	if (*(unsigned char *)PLACE(u) != 0xf4) _Exit(3);
	if (++halts == 3) { printf("halted three times\n"); fflush(stdout); _Exit(7); }
	PLACE(u)++;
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
// covers native: VR-2059 VR-2060
// covers c: VR-2059 VR-2060
func TestHaltedForGood(t *testing.T) {
	dir := asmProgram(t, map[string]string{"main.vare": freeAgain})
	runFree(t, dir, haltHost, []string{"put"}, "25:panic: stop\nroute: kmain\n\nhalted three times\n", 7)
}

// TestInterruptsStay: nothing turns interrupts on or off, so a panic handler finds them as
// they were: no file of the runtime, and no instruction of a program without an operating
// system, natively and through C.
//
// covers native: VR-2068
// covers c: VR-2068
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
	dir := asmProgram(t, map[string]string{"main.vare": freeAgain})
	for _, opts := range []Options{
		{Backend: BackendNative}, {Backend: BackendNative, Checked: true},
		{Backend: BackendC, CC: "gcc"}, {Backend: BackendC, CC: "gcc", Release: true}, {Backend: BackendC, CC: "clang"},
	} {
		t.Run(strings.TrimSpace(fmt.Sprintf("%s %s checked=%t release=%t", opts.Backend, opts.CC, opts.Checked, opts.Release)), func(t *testing.T) {
			commands := func() []string { return nil }
			if opts.CC != "" {
				if _, err := exec.LookPath(opts.CC); err != nil {
					t.Skip(opts.CC + " is not installed")
				}
				opts.CC, commands = loggingCC(t, hosttest.ObjectCC(t, opts.CC))
			}
			opts.Dir, opts.Output, opts.Target = dir, filepath.Join(t.TempDir(), "kernel.o"), TargetFreestanding
			opts.Validator, opts.Version = validatorOf(t, saysShown), testVersion
			res, err := Build(opts)
			if list := commands(); err != nil && len(list) > 0 && stoppedJoining(list) {
				hosttest.LinuxAMD64(t, joiner)
			}
			if err != nil || res.Diags.Len() > 0 {
				t.Fatalf("%v\n%s", err, diagnostics(t, res.Set, res.Diags))
			}
			halts := 0
			for _, i := range allCode(t, opts.Output) {
				if turns.MatchString(i) {
					t.Errorf("the program has the instruction %s", i)
				}
				if strings.HasPrefix(i, "hlt") {
					halts++
				}
			}
			if halts == 0 {
				t.Error("the program has no hlt: this is not all of its code")
			}
		})
	}
}

// allCode returns the instructions of every section of the object file.
func allCode(t *testing.T, object string) []string {
	t.Helper()
	if _, err := exec.LookPath("objdump"); err != nil {
		t.Skip("objdump is not on this machine")
	}
	out, err := exec.Command("objdump", "-d", "--no-show-raw-insn", object).Output()
	if err != nil {
		t.Fatal(err)
	}
	var list []string
	for _, m := range regexp.MustCompile(`(?m)^\s*[0-9a-f]+:\s*\t(.*)$`).FindAllSubmatch(out, -1) {
		list = append(list, string(m[1]))
	}
	return list
}
