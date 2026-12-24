package cgen_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/rm4n0s/varemara/internal/cgen"
	"github.com/rm4n0s/varemara/internal/testutil"
)

// threadsMain starts a thread that writes over 6 MB of its stack. A thread that
// has less ends the program with a signal.
const threadsMain = `#include <pthread.h>
#include <stdint.h>
#include <stdio.h>
int32_t vr_thread_start(void *arg);
void vr_thread_main(void *arg);
static pthread_mutex_t lock = PTHREAD_MUTEX_INITIALIZER;
static pthread_cond_t ended = PTHREAD_COND_INITIALIZER;
void vr_thread_main(void *arg) {
    volatile char room[6 << 20];
    int sum = 0;
    for (size_t i = sizeof room; i > 0; i -= 1024) {
        room[i - 1] = 1;
        sum += room[i - 1];
    }
    pthread_mutex_lock(&lock);
    *(int *)arg = sum;
    pthread_cond_signal(&ended);
    pthread_mutex_unlock(&lock);
}
int main(void) {
    int sum = 0;
    if (vr_thread_start(&sum) != 1) {
        return 1;
    }
    pthread_mutex_lock(&lock);
    while (sum == 0) {
        pthread_cond_wait(&ended, &lock);
    }
    pthread_mutex_unlock(&lock);
    printf("%d\n", sum);
    return 0;
}
`

// TestThreadStack: a thread has a stack of 8 MB at least, as in a build without
// C, also where the C library gives less when nothing is said: 512 KB on macOS,
// and on Linux what "ulimit -s" says.
// covers: VR-1568
func TestThreadStack(t *testing.T) {
	needCCs(t)
	dir := t.TempDir()
	helper, main := filepath.Join(dir, "threads.c"), filepath.Join(dir, "main.c")
	for file, text := range map[string]string{helper: cgen.Threads, main: threadsMain} {
		if err := os.WriteFile(file, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, cc := range []string{"gcc", "clang"} {
		program := filepath.Join(dir, cc)
		if out, err := exec.Command(cc, "-std=c11", "-Wall", "-Wextra", "-Werror", "-pthread", "-o", program, helper, main).CombinedOutput(); err != nil {
			t.Fatalf("%s: %v\n%s", cc, err, out)
		}
		for _, limit := range []string{"", "ulimit -s 1024; "} {
			out, err := exec.Command("sh", "-c", limit+`exec timeout -k 5 20 "$1"`, "sh", program).CombinedOutput()
			if err != nil || string(out) != "6144\n" {
				t.Errorf("%s, %q: %v, %q, want 6144", cc, limit, err, out)
			}
		}
	}
}

// TestThreadsStrict holds threads.c, which goes with every program of strict C
// that starts a thread, to the rules of SPEC §22.11 that look at one file:
// TestStrictC of internal/e2e does it with whole programs, and takes minutes.
func TestThreadsStrict(t *testing.T) {
	tokens, err := testutil.TokenizeC("threads.c", []byte(cgen.Threads))
	if err != nil {
		t.Fatal(err)
	}
	for rule, check := range map[string]func([]testutil.CToken) []testutil.Finding{
		"SC-1": testutil.CheckPlain, "SC-2": testutil.CheckArithmetic, "SC-3": testutil.CheckReturns, "SC-4": testutil.CheckJumps,
		"SC-5": testutil.CheckBraces, "SC-6": testutil.CheckPointers, "SC-7": testutil.CheckConversions, "SC-10": testutil.CheckResults,
	} {
		for _, f := range check(tokens) {
			t.Errorf("%s: threads.c:%d: %s", rule, f.Line, f.Text)
		}
	}
}
