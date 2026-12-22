/*
 * How much stack the functions of the C library take that the runtime of Varemara calls
 * (std/runtime/os_libc.vare, SPEC §22.9): each one runs in a process of its own, on a
 * stack that this process can read, which is filled with a pattern before.
 * TestCLibraryStack of internal/build builds and runs it. It prints "<name> <bytes>".
 */
#define _GNU_SOURCE
#include <errno.h>
#include <fcntl.h>
#include <pthread.h>
#include <sched.h>
#include <setjmp.h>
#include <signal.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/mman.h>
#include <sys/random.h>
#include <sys/wait.h>
#include <time.h>
#include <ucontext.h>
#include <unistd.h>

enum { SIZE = 1 << 18, PATTERN = 0xa5 };

static char a[4096], b[4096];
static void *kept[64];
static pthread_mutex_t mutex = PTHREAD_MUTEX_INITIALIZER;
static pthread_cond_t cond = PTHREAD_COND_INITIALIZER;
static jmp_buf jump;
static int file;

static void *idle(void *arg) { return arg; }
static void *wake(void *arg) {
    for (int i = 0; i < 20; i++) {
        (void)usleep(5000);
        (void)pthread_mutex_lock(&mutex);
        (void)pthread_cond_broadcast(&cond);
        (void)pthread_mutex_unlock(&mutex);
    }
    return arg;
}
static void *hold(void *arg) {
    (void)pthread_mutex_lock(&mutex);
    (void)usleep(20000);
    (void)pthread_mutex_unlock(&mutex);
    return arg;
}

static void *waiter(void *arg) {
    (void)pthread_mutex_lock(&mutex);
    (void)pthread_cond_wait(&cond, &mutex);
    (void)pthread_mutex_unlock(&mutex);
    return arg;
}

/* Sizes of blocks that each way through the allocator of the C library meets. */
static const size_t sizes[] = {1, 24, 100, 1000, 1040, 5000, 70000, 200000, 40000000};
enum { SIZES = sizeof sizes / sizeof sizes[0] };

static void none(void) {}
static void do_write(void) { (void)!write(file, a, 10); }
static void do_exit(void) { exit(0); }
static void do__exit(void) { _exit(0); }
static void do_abort(void) { abort(); }
static void do_getenv(void) { kept[0] = getenv("NO_SUCH_NAME"); kept[1] = getenv("PATH"); }
static void do_memcpy(void) { memcpy(b, a, sizeof a); memcpy(kept, a, 100); }
static void do_memmove(void) { memmove(a + 1, a, 4000); memmove(b, a, sizeof a); memmove(a, a + 1, 33); }
static void do_memcmp(void) { errno = memcmp(a, b, sizeof a); }
static void do_memset(void) { memset(a, 1, sizeof a); memset(b, 0, 7); }
static void do_calloc(void) { for (int i = 0; i < SIZES; i++) kept[i] = calloc(1, sizes[i]); }
static void do_malloc(void) { for (int i = 0; i < SIZES; i++) kept[i] = malloc(sizes[i]); }
static void do_free(void) {
    do_calloc();
    for (int i = 0; i < SIZES; i++) free(kept[i]);
    for (int i = 0; i < 60; i++) kept[i] = malloc(2000);
    for (int i = 0; i < 60; i += 2) free(kept[i]);
    for (int i = 1; i < 60; i += 2) free(kept[i]);
}
static void do_realloc(void) {
    void *p = NULL;
    for (int i = 0; i < SIZES; i++) p = realloc(p, sizes[i]);
    for (int i = SIZES - 1; i >= 0; i--) p = realloc(p, sizes[i]);
    kept[0] = p;
}
static void do_posix_memalign(void) {
    for (int i = 0; i < SIZES; i++) (void)!posix_memalign(&kept[i], 4096, sizes[i]);
    for (int i = 0; i < SIZES; i++) (void)!posix_memalign(&kept[i], 32, sizes[i]);
}
static void do_getrandom(void) { (void)!getrandom(a, 16, 0); }
static void do_sysconf(void) { errno = (int)sysconf(_SC_PAGESIZE); }
static void do_mmap(void) { kept[0] = mmap(NULL, 8192, PROT_READ | PROT_WRITE, MAP_PRIVATE | MAP_ANONYMOUS, -1, 0); }
static void do_munmap(void) { do_mmap(); (void)munmap(kept[0], 8192); }
static void thread(void *(*f)(void *)) {
    pthread_t t;
    pthread_attr_t attr;
    if (pthread_attr_init(&attr) != 0 || pthread_attr_setdetachstate(&attr, PTHREAD_CREATE_DETACHED) != 0 || pthread_create(&t, &attr, f, NULL) != 0) _exit(1);
    (void)pthread_attr_destroy(&attr);
}
/* What the function vr_thread_start of threads.c does. */
static void do_vr_thread_start(void) { thread(idle); thread(idle); }

/* The other thread of a function that waits for one, or wakes one: it is started before. */
static void with_wake(void) { thread(wake); }
static void with_hold(void) { thread(hold); (void)usleep(2000); }
static void with_waiter(void) { thread(waiter); (void)usleep(2000); }

static void do_sched_yield(void) { (void)sched_yield(); }
static void do_pthread_mutex_init(void) { (void)pthread_mutex_init(&mutex, NULL); }
static void do_pthread_mutex_lock(void) {
    for (int i = 0; i < 30; i++) { (void)pthread_mutex_lock(&mutex); (void)pthread_mutex_unlock(&mutex); (void)sched_yield(); }
}
static void do_pthread_mutex_trylock(void) { (void)pthread_mutex_trylock(&mutex); (void)pthread_mutex_trylock(&mutex); }
static void do_pthread_mutex_destroy(void) { (void)pthread_mutex_destroy(&mutex); }
static void do_pthread_cond_init(void) { (void)pthread_cond_init(&cond, NULL); }
static void do_pthread_cond_wait(void) { (void)pthread_mutex_lock(&mutex); (void)pthread_cond_wait(&cond, &mutex); (void)pthread_mutex_unlock(&mutex); }
static void do_pthread_cond_signal(void) { (void)pthread_cond_signal(&cond); }
static void do_pthread_cond_broadcast(void) { (void)pthread_cond_broadcast(&cond); }
static void do_pthread_cond_destroy(void) { (void)pthread_cond_destroy(&cond); }
static void do_pthread_cond_timedwait(void) {
    struct timespec at;
    (void)clock_gettime(CLOCK_REALTIME, &at);
    at.tv_sec -= 1;
    (void)pthread_mutex_lock(&mutex);
    (void)pthread_cond_timedwait(&cond, &mutex, &at);
    at.tv_sec += 3;
    (void)pthread_cond_timedwait(&cond, &mutex, &at);
    (void)pthread_mutex_unlock(&mutex);
}
static void do___errno_location(void) { errno = 1; }
static void do_open(void) { errno = open("/dev/null", O_RDWR | O_CLOEXEC); }
static void do_close(void) { (void)close(file); }
static void do_read(void) { (void)!read(file, a, 10); }
static void do_pread(void) { (void)!pread(file, a, 10, 0); }
static void do_pwrite(void) { (void)!pwrite(file, a, 10, 0); }
static void do_lseek(void) { (void)lseek(file, 0, SEEK_CUR); }
static void do_clock_gettime(void) { struct timespec t; (void)clock_gettime(CLOCK_REALTIME, &t); (void)clock_gettime(CLOCK_THREAD_CPUTIME_ID, &t); }
static void do_nanosleep(void) { struct timespec t = {0, 1000}; (void)nanosleep(&t, &t); }
static void do__setjmp(void) { (void)_setjmp(jump); }
static void do_longjmp(void) { if (_setjmp(jump) == 0) longjmp(jump, 1); }

static const struct { const char *name; void (*f)(void); void (*before)(void); } calls[] = {
    {"none", none, NULL}, {"memcpy", do_memcpy, NULL}, {"write", do_write, NULL}, {"exit", do_exit, NULL}, {"_exit", do__exit, NULL}, {"abort", do_abort, NULL},
    {"getenv", do_getenv, NULL}, {"memmove", do_memmove, NULL}, {"memcmp", do_memcmp, NULL}, {"memset", do_memset, NULL},
    {"calloc", do_calloc, NULL}, {"malloc", do_malloc, NULL}, {"free", do_free, NULL}, {"realloc", do_realloc, NULL},
    {"posix_memalign", do_posix_memalign, NULL}, {"sysconf", do_sysconf, NULL}, {"getrandom", do_getrandom, NULL}, {"mmap", do_mmap, NULL}, {"munmap", do_munmap, NULL},
    {"vr_thread_start", do_vr_thread_start, NULL}, {"sched_yield", do_sched_yield, NULL},
    {"pthread_mutex_init", do_pthread_mutex_init, NULL}, {"pthread_mutex_lock", do_pthread_mutex_lock, with_hold},
    {"pthread_mutex_trylock", do_pthread_mutex_trylock, NULL}, {"pthread_mutex_unlock", do_pthread_mutex_lock, with_hold},
    {"pthread_mutex_destroy", do_pthread_mutex_destroy, NULL}, {"pthread_cond_init", do_pthread_cond_init, NULL},
    {"pthread_cond_wait", do_pthread_cond_wait, with_wake}, {"pthread_cond_signal", do_pthread_cond_signal, with_waiter},
    {"pthread_cond_broadcast", do_pthread_cond_broadcast, with_waiter}, {"pthread_cond_destroy", do_pthread_cond_destroy, NULL},
    {"pthread_cond_timedwait", do_pthread_cond_timedwait, with_wake}, {"__errno_location", do___errno_location, NULL},
    {"open", do_open, NULL}, {"close", do_close, NULL}, {"read", do_read, NULL}, {"pread", do_pread, NULL}, {"pwrite", do_pwrite, NULL},
    {"lseek", do_lseek, NULL}, {"clock_gettime", do_clock_gettime, NULL}, {"nanosleep", do_nanosleep, NULL},
    {"_setjmp", do__setjmp, NULL}, {"longjmp", do_longjmp, NULL},
};

static void (*chosen)(void);
static void start(void) { chosen(); _exit(0); }

int main(void) {
    unsigned char *stack = mmap(NULL, SIZE, PROT_READ | PROT_WRITE, MAP_SHARED | MAP_ANONYMOUS, -1, 0);
    if (stack == MAP_FAILED || (file = open("/dev/null", O_RDWR)) < 0) return 1;
    for (size_t i = 0; i < sizeof calls / sizeof calls[0]; i++) {
        memset(stack, PATTERN, SIZE);
        chosen = calls[i].f;
        pid_t child = fork();
        if (child < 0) return 1;
        if (child == 0) {
            ucontext_t here, there;
            (void)signal(SIGABRT, SIG_DFL);
            if (calls[i].before) calls[i].before();
            if (getcontext(&there) != 0) _exit(1);
            there.uc_stack.ss_sp = stack;
            there.uc_stack.ss_size = SIZE;
            there.uc_link = NULL;
            makecontext(&there, start, 0);
            (void)swapcontext(&here, &there);
            _exit(1);
        }
        int status = 0;
        if (waitpid(child, &status, 0) != child || (WIFEXITED(status) && WEXITSTATUS(status) != 0)) return 1;
        size_t at = 0;
        while (at < SIZE && stack[at] == PATTERN) at++;
        (void)printf("%s %zu\n", calls[i].name, SIZE - at);
        (void)fflush(stdout);
    }
    return 0;
}
