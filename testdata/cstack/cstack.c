/*
 * How much stack the functions of the C library take that the runtime of Varemara calls
 * (std/runtime/os_libc.vare, SPEC §22.9): each one runs in a process of its own, on a
 * stack that this process can read, which is filled with a pattern before.
 * TestCLibraryStack of internal/build builds and runs it. It prints "<name> <bytes>".
 */
#define _GNU_SOURCE
#include <dirent.h>
#include <errno.h>
#include <fcntl.h>
#include <grp.h>
#include <netinet/in.h>
#include <poll.h>
#include <pthread.h>
#include <sched.h>
#include <setjmp.h>
#include <signal.h>
#include <spawn.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/eventfd.h>
#include <sys/file.h>
#include <sys/ioctl.h>
#include <sys/mman.h>
#include <sys/random.h>
#include <sys/socket.h>
#include <sys/stat.h>
#include <sys/time.h>
#include <sys/uio.h>
#include <sys/utsname.h>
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
static void do_msync(void) { do_mmap(); (void)msync(kept[0], 8192, MS_SYNC); (void)munmap(kept[0], 8192); }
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

/* Files and directories, with names in the directory that the program runs in. The
 * functions with a path are called for one that is there and for one that is not. */
#define F "cstack.file"
#define D "cstack.dir"
#define N "cstack.new"
#define NONE "cstack.none/x"
static void clear(void) { (void)unlink(F); (void)unlink(N); (void)rmdir(D); (void)rmdir(N); }
static void with_file(void) { clear(); (void)close(open(F, O_CREAT | O_RDWR, 0600)); }
static void with_dir(void) { clear(); (void)mkdir(D, 0700); }

static void do_statx(void) { struct statx st; (void)statx(AT_FDCWD, F, 0, STATX_ALL, &st); (void)statx(AT_FDCWD, NONE, 0, STATX_ALL, &st); }
static void do_mkdir(void) { (void)mkdir(N, 0700); (void)mkdir(NONE, 0700); }
static void do_rmdir(void) { (void)rmdir(D); (void)rmdir(NONE); }
static void do_unlink(void) { (void)unlink(F); (void)unlink(NONE); }
static void do_rename(void) { (void)rename(F, N); (void)rename(NONE, N); }
static void do_symlink(void) { (void)!symlink(F, N); (void)!symlink(F, NONE); }
static void do_readlink(void) { (void)!readlink("/proc/self/exe", a, sizeof a); (void)!readlink(NONE, a, sizeof a); }
static void do_getdents64(void) { int d = open("/", O_RDONLY | O_DIRECTORY); (void)getdents64(d, a, sizeof a); (void)getdents64(-1, a, sizeof a); }
static void do_getcwd(void) { (void)!getcwd(a, sizeof a); (void)!getcwd(a, 1); }
static void do_chdir(void) { (void)!chdir("/"); (void)!chdir(NONE); }
static void do_ftruncate(void) { (void)!ftruncate(file, 0); (void)!ftruncate(-1, 0); }
static void do_truncate(void) { (void)!truncate(F, 10); (void)!truncate(NONE, 10); }
static void do_fsync(void) { (void)fsync(file); (void)fsync(-1); }
static void do_chmod(void) { (void)chmod(F, 0600); (void)chmod(NONE, 0600); }
static void do_fchmod(void) { int f = open(F, O_RDWR); (void)fchmod(f, 0600); (void)fchmod(-1, 0600); }
static void do_getpid(void) { errno = getpid(); }
static void do_openat(void) { errno = openat(AT_FDCWD, F, O_RDWR | O_CLOEXEC, 0); errno = openat(AT_FDCWD, N, O_CREAT | O_RDWR, 0600); errno = openat(AT_FDCWD, NONE, O_RDWR); }
static void do_mkdirat(void) { (void)mkdirat(AT_FDCWD, N, 0700); (void)mkdirat(AT_FDCWD, NONE, 0700); }
static void do_unlinkat(void) { (void)unlinkat(AT_FDCWD, F, 0); (void)unlinkat(AT_FDCWD, NONE, AT_REMOVEDIR); }
static void do_renameat(void) { (void)renameat(AT_FDCWD, F, AT_FDCWD, N); (void)renameat(AT_FDCWD, NONE, AT_FDCWD, N); }
static void do_readlinkat(void) { (void)!readlinkat(AT_FDCWD, "/proc/self/exe", a, sizeof a); (void)!readlinkat(AT_FDCWD, NONE, a, sizeof a); }
static void do_symlinkat(void) { (void)!symlinkat(F, AT_FDCWD, N); (void)!symlinkat(F, AT_FDCWD, NONE); }
static void do_linkat(void) { (void)!linkat(AT_FDCWD, F, AT_FDCWD, N, 0); (void)!linkat(AT_FDCWD, NONE, AT_FDCWD, N, 0); }
static void do_fchmodat(void) { (void)fchmodat(AT_FDCWD, F, 0600, 0); (void)fchmodat(AT_FDCWD, F, 0600, AT_SYMLINK_NOFOLLOW); (void)fchmodat(AT_FDCWD, NONE, 0600, 0); }
static void do_fchownat(void) { (void)!fchownat(AT_FDCWD, F, getuid(), getgid(), 0); (void)!fchownat(AT_FDCWD, NONE, 0, 0, AT_SYMLINK_NOFOLLOW); }
static void do_link(void) { (void)!link(F, N); (void)!link(NONE, N); }
static void do_chown(void) { (void)!chown(F, getuid(), getgid()); (void)!chown(NONE, 0, 0); }
static void do_lchown(void) { (void)!lchown(F, getuid(), getgid()); (void)!lchown(NONE, 0, 0); }
static void do_fchown(void) { (void)!fchown(open(F, O_RDWR), getuid(), getgid()); (void)!fchown(-1, 0, 0); }
static void do_utimensat(void) { struct timespec t[2] = {{1, 1}, {1, 1}}; (void)utimensat(AT_FDCWD, F, t, 0); (void)utimensat(AT_FDCWD, NONE, t, 0); }
static void do_fchdir(void) { (void)!fchdir(open("/", O_RDONLY | O_DIRECTORY)); (void)!fchdir(-1); }
static void do_faccessat(void) {
    (void)!faccessat(AT_FDCWD, F, X_OK, AT_EACCESS);
    (void)!faccessat(AT_FDCWD, "/", X_OK, AT_EACCESS);
    (void)!faccessat(AT_FDCWD, NONE, X_OK, AT_EACCESS);
}

/* Processes and signals. */
static posix_spawn_file_actions_t actions;
static pid_t child;
static siginfo_t info;
static sigset_t set, old;
static char *args[] = {"true", NULL}, *env[] = {"PATH=/usr/bin:/bin", NULL};
static void with_actions(void) { (void)posix_spawn_file_actions_init(&actions); }
static void with_child(void) { child = fork(); if (child == 0) _exit(0); }
static void do_posix_spawn_file_actions_init(void) { (void)posix_spawn_file_actions_init(&actions); }
static void do_posix_spawn_file_actions_addclose(void) { for (int i = 3; i < 40; i++) (void)posix_spawn_file_actions_addclose(&actions, i); }
static void do_posix_spawn_file_actions_adddup2(void) { for (int i = 3; i < 40; i++) (void)posix_spawn_file_actions_adddup2(&actions, 0, i); }
static void do_posix_spawn_file_actions_addchdir_np(void) { for (int i = 3; i < 40; i++) (void)posix_spawn_file_actions_addchdir_np(&actions, "/"); }
static void do_posix_spawn_file_actions_destroy(void) { do_posix_spawn_file_actions_addchdir_np(); (void)posix_spawn_file_actions_destroy(&actions); }
static void do_posix_spawn(void) {
    int status;
    do_posix_spawn_file_actions_addchdir_np();
    if (posix_spawn(&child, "/bin/true", &actions, NULL, args, env) == 0) (void)waitpid(child, &status, 0);
    (void)posix_spawn(&child, NONE, &actions, NULL, args, env);
}
static void do_waitid(void) { (void)waitid(P_PID, (id_t)child, &info, WEXITED | WNOWAIT); (void)waitid(P_PID, (id_t)getpid(), &info, WEXITED); }
static void do_wait4(void) { (void)wait4(child, NULL, 0, NULL); (void)wait4(getpid(), NULL, 0, NULL); }
static void do_kill(void) { (void)kill(getpid(), 0); (void)kill(getpid(), 1000); }
static void do_getppid(void) { errno = getppid(); }
static void do_pipe2(void) { int p[2]; (void)!pipe2(p, O_CLOEXEC); (void)!pipe2(p, -1); }
static void do_sigemptyset(void) { (void)sigemptyset(&set); }
static void do_sigfillset(void) { (void)sigfillset(&set); }
static void do_sigaddset(void) { (void)sigaddset(&set, SIGPIPE); }
static void do_sigismember(void) { errno = sigismember(&set, SIGPIPE); }
static void do_pthread_sigmask(void) { (void)sigaddset(&set, SIGPIPE); (void)pthread_sigmask(SIG_BLOCK, &set, &old); (void)pthread_sigmask(SIG_SETMASK, &old, NULL); }
static void do_sigtimedwait(void) { struct timespec t = {0, 1000}; (void)sigaddset(&set, SIGPIPE); (void)sigtimedwait(&set, &info, &t); }
static void do_sigaction(void) { struct sigaction act = {0}, was; act.sa_handler = SIG_IGN; (void)sigaction(SIGPIPE, &act, &was); (void)sigaction(SIGPIPE, NULL, &was); (void)sigaction(1000, &act, NULL); }
static void do_eventfd(void) { errno = eventfd(0, EFD_CLOEXEC); errno = eventfd(0, -1); }
static void do_poll(void) { struct pollfd p = {file, POLLIN, 0}; (void)poll(&p, 1, 1); (void)poll(&p, 1, 0); }
static void do_getuid(void) { errno = (int)getuid(); }
static void do_geteuid(void) { errno = (int)geteuid(); }
static void do_getgid(void) { errno = (int)getgid(); }
static void do_getegid(void) { errno = (int)getegid(); }
static void do_getgroups(void) { gid_t list[8]; (void)!getgroups(0, NULL); (void)!getgroups(8, list); }
static void do_uname(void) { static struct utsname name; (void)uname(&name); }
static void do_setitimer(void) { struct itimerval t = {{1, 0}, {1, 0}}; (void)setitimer(ITIMER_PROF, &t, NULL); (void)setitimer(1000, &t, NULL); }
static void do_process_vm_readv(void) { struct iovec x = {a, 16}, y = {b, 16}, bad = {(void *)16, 16}; (void)process_vm_readv(getpid(), &x, 1, &y, 1, 0); (void)process_vm_readv(getpid(), &x, 1, &bad, 1, 0); }

/* The network: a socket that listens on this machine, and one that is connected to it. */
static int server = -1, client = -1;
static struct sockaddr_in addr;
static void with_server(void) {
    socklen_t n = sizeof addr;
    server = socket(AF_INET, SOCK_STREAM, 0);
    addr.sin_family = AF_INET;
    addr.sin_addr.s_addr = htonl(INADDR_LOOPBACK);
    (void)bind(server, (struct sockaddr *)&addr, n);
    (void)listen(server, 5);
    (void)getsockname(server, (struct sockaddr *)&addr, &n);
    client = socket(AF_INET, SOCK_STREAM, 0);
}
static void with_client(void) { with_server(); (void)connect(client, (struct sockaddr *)&addr, sizeof addr); }
static void with_data(void) { with_client(); int s = accept(server, NULL, NULL); (void)!write(s, a, 100); }
static void do_socket(void) { errno = socket(AF_INET, SOCK_STREAM, 0); errno = socket(-1, 0, 0); }
static void do_socketpair(void) { int fds[2]; if (socketpair(AF_UNIX, SOCK_STREAM, 0, fds) == 0) { close(fds[0]); close(fds[1]); } errno = socketpair(-1, 0, 0, fds); }
static void do_connect(void) { (void)connect(client, (struct sockaddr *)&addr, sizeof addr); (void)connect(-1, (struct sockaddr *)&addr, sizeof addr); }
static void do_bind(void) { struct sockaddr_in any = {0}; any.sin_family = AF_INET; (void)bind(client, (struct sockaddr *)&any, sizeof any); (void)bind(-1, (struct sockaddr *)&any, sizeof any); }
static void do_listen(void) { (void)listen(server, 1); (void)listen(-1, 1); }
static void do_accept4(void) { struct sockaddr_in from; socklen_t n = sizeof from; errno = accept4(server, (struct sockaddr *)&from, &n, SOCK_CLOEXEC); errno = accept4(-1, NULL, NULL, 0); }
static void do_getsockname(void) { struct sockaddr_in from; socklen_t n = sizeof from; (void)getsockname(client, (struct sockaddr *)&from, &n); (void)getsockname(-1, (struct sockaddr *)&from, &n); }
static void do_getpeername(void) { struct sockaddr_in from; socklen_t n = sizeof from; (void)getpeername(client, (struct sockaddr *)&from, &n); (void)getpeername(-1, (struct sockaddr *)&from, &n); }
static void do_setsockopt(void) { int one = 1; struct timeval t = {1, 0}; (void)setsockopt(client, SOL_SOCKET, SO_REUSEADDR, &one, sizeof one); (void)setsockopt(client, SOL_SOCKET, SO_RCVTIMEO, &t, sizeof t); (void)setsockopt(-1, 0, 0, &one, sizeof one); }
static void do_getsockopt(void) { int one; struct timeval t; socklen_t n = sizeof one, m = sizeof t; (void)getsockopt(client, SOL_SOCKET, SO_ERROR, &one, &n); (void)getsockopt(client, SOL_SOCKET, SO_RCVTIMEO, &t, &m); (void)getsockopt(-1, 0, 0, &one, &n); }
static void do_shutdown(void) { (void)shutdown(client, SHUT_WR); (void)shutdown(-1, SHUT_WR); }
static void do_sendto(void) { (void)sendto(client, a, 10, MSG_NOSIGNAL, NULL, 0); (void)sendto(-1, a, 10, 0, NULL, 0); }
static void do_recvfrom(void) { (void)recvfrom(client, a, 10, 0, NULL, NULL); (void)recvfrom(-1, a, 10, 0, NULL, NULL); }
static void do_sendmsg(void) { struct iovec v = {a, 10}; struct msghdr m = {0}; m.msg_iov = &v; m.msg_iovlen = 1; (void)sendmsg(client, &m, MSG_NOSIGNAL); (void)sendmsg(-1, &m, 0); }
static void do_recvmsg(void) { struct iovec v = {a, 10}; struct msghdr m = {0}; m.msg_iov = &v; m.msg_iovlen = 1; (void)recvmsg(client, &m, 0); (void)recvmsg(-1, &m, 0); }
static void do_fcntl(void) { (void)fcntl(file, F_SETFL, fcntl(file, F_GETFL)); (void)fcntl(file, F_SETFD, FD_CLOEXEC); (void)fcntl(file, F_DUPFD_CLOEXEC, 3); (void)fcntl(-1, F_GETFL); }
static void do_ioctl(void) { int n = 0; (void)ioctl(client, FIONREAD, &n); (void)ioctl(-1, FIONREAD, &n); }

static const struct { const char *name; void (*f)(void); void (*before)(void); } calls[] = {
    {"none", none, NULL}, {"memcpy", do_memcpy, NULL}, {"write", do_write, NULL}, {"exit", do_exit, NULL}, {"_exit", do__exit, NULL}, {"abort", do_abort, NULL},
    {"getenv", do_getenv, NULL}, {"memmove", do_memmove, NULL}, {"memcmp", do_memcmp, NULL}, {"memset", do_memset, NULL},
    {"calloc", do_calloc, NULL}, {"malloc", do_malloc, NULL}, {"free", do_free, NULL}, {"realloc", do_realloc, NULL},
    {"posix_memalign", do_posix_memalign, NULL}, {"sysconf", do_sysconf, NULL}, {"getrandom", do_getrandom, NULL}, {"mmap", do_mmap, NULL}, {"munmap", do_munmap, NULL}, {"msync", do_msync, NULL},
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
    {"statx", do_statx, with_file}, {"mkdir", do_mkdir, clear}, {"rmdir", do_rmdir, with_dir},
    {"unlink", do_unlink, with_file}, {"rename", do_rename, with_file}, {"symlink", do_symlink, clear},
    {"readlink", do_readlink, NULL}, {"getdents64", do_getdents64, NULL}, {"getcwd", do_getcwd, NULL},
    {"chdir", do_chdir, NULL}, {"ftruncate", do_ftruncate, NULL}, {"truncate", do_truncate, with_file},
    {"fsync", do_fsync, NULL}, {"chmod", do_chmod, with_file}, {"fchmod", do_fchmod, with_file},
    {"getpid", do_getpid, NULL}, {"openat", do_openat, with_file}, {"mkdirat", do_mkdirat, clear},
    {"unlinkat", do_unlinkat, with_file}, {"renameat", do_renameat, with_file},
    {"readlinkat", do_readlinkat, NULL}, {"symlinkat", do_symlinkat, clear}, {"linkat", do_linkat, with_file},
    {"fchmodat", do_fchmodat, with_file}, {"fchownat", do_fchownat, with_file}, {"link", do_link, with_file},
    {"chown", do_chown, with_file}, {"lchown", do_lchown, with_file}, {"fchown", do_fchown, with_file},
    {"utimensat", do_utimensat, with_file}, {"fchdir", do_fchdir, NULL},
    {"faccessat", do_faccessat, with_file},
    {"posix_spawn_file_actions_init", do_posix_spawn_file_actions_init, NULL},
    {"posix_spawn_file_actions_addclose", do_posix_spawn_file_actions_addclose, with_actions},
    {"posix_spawn_file_actions_adddup2", do_posix_spawn_file_actions_adddup2, with_actions},
    {"posix_spawn_file_actions_addchdir_np", do_posix_spawn_file_actions_addchdir_np, with_actions},
    {"posix_spawn_file_actions_destroy", do_posix_spawn_file_actions_destroy, with_actions},
    {"posix_spawn", do_posix_spawn, with_actions}, {"waitid", do_waitid, with_child},
    {"wait4", do_wait4, with_child}, {"kill", do_kill, NULL}, {"getppid", do_getppid, NULL},
    {"pipe2", do_pipe2, NULL}, {"sigemptyset", do_sigemptyset, NULL}, {"sigfillset", do_sigfillset, NULL},
    {"sigaddset", do_sigaddset, NULL}, {"sigismember", do_sigismember, NULL},
    {"pthread_sigmask", do_pthread_sigmask, NULL}, {"sigtimedwait", do_sigtimedwait, NULL},
    {"sigaction", do_sigaction, NULL}, {"eventfd", do_eventfd, NULL}, {"poll", do_poll, NULL},
    {"getuid", do_getuid, NULL}, {"geteuid", do_geteuid, NULL}, {"getgid", do_getgid, NULL},
    {"getegid", do_getegid, NULL}, {"getgroups", do_getgroups, NULL}, {"uname", do_uname, NULL},
    {"setitimer", do_setitimer, NULL}, {"process_vm_readv", do_process_vm_readv, NULL},
    {"socket", do_socket, NULL}, {"socketpair", do_socketpair, NULL}, {"connect", do_connect, with_server}, {"bind", do_bind, with_server},
    {"listen", do_listen, with_server}, {"accept4", do_accept4, with_client},
    {"getsockname", do_getsockname, with_client}, {"getpeername", do_getpeername, with_client},
    {"setsockopt", do_setsockopt, with_client}, {"getsockopt", do_getsockopt, with_client},
    {"shutdown", do_shutdown, with_client}, {"sendto", do_sendto, with_client},
    {"recvfrom", do_recvfrom, with_data}, {"sendmsg", do_sendmsg, with_client},
    {"recvmsg", do_recvmsg, with_data}, {"fcntl", do_fcntl, NULL}, {"ioctl", do_ioctl, with_client},
};

static void (*chosen)(void);
static void start(void) { chosen(); _exit(0); }

int main(void) {
    unsigned char *stack = mmap(NULL, SIZE, PROT_READ | PROT_WRITE, MAP_SHARED | MAP_ANONYMOUS, -1, 0);
    if (stack == MAP_FAILED || (file = open("/dev/null", O_RDWR)) < 0) return 1;
    for (size_t i = 0; i < sizeof calls / sizeof calls[0]; i++) {
        memset(stack, PATTERN, SIZE);
        chosen = calls[i].f;
        pid_t pid = fork();
        if (pid < 0) return 1;
        if (pid == 0) {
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
        if (waitpid(pid, &status, 0) != pid || (WIFEXITED(status) && WEXITSTATUS(status) != 0)) return 1;
        size_t at = 0;
        while (at < SIZE && stack[at] == PATTERN) at++;
        (void)printf("%s %zu\n", calls[i].name, SIZE - at);
        (void)fflush(stdout);
    }
    clear();
    return 0;
}
