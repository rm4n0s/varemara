/* deny runs a program and answers some of its system calls itself, for the tests of what
 * the runtime does when the system refuses something (SPEC section 22.8, step 31.9).
 *
 *   deny [-b SIGNAL] [-e ENTRY] [RULE]... -- PROGRAM [ARGUMENT]...
 *
 * RULE is NAME[:ARG(==|>=)NUMBER][@N|@N+]=RESULT: the call with the number NAME (one of the
 * table below), when its argument ARG (from 0) is the number or not below it, returns RESULT
 * (0, or -E for an error number of the table) and does nothing. With @N it is the N-th such
 * call alone, with @N+ that one and every later one. The program says when the rules begin:
 * with a call of getppid; before it nothing is refused, but for a rule that begins with '!'.
 * -b starts the program with the signal blocked, and -e gives it one more entry of the
 * environment, which may have no '='.
 *
 * The threads of the program are followed, the processes that it starts are not.
 * For Linux on x86-64. Written for this repository.
 */
#define _GNU_SOURCE
#include <errno.h>
#include <signal.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/ptrace.h>
#include <sys/syscall.h>
#include <sys/user.h>
#include <sys/wait.h>
#include <unistd.h>

#ifndef SYS_fchmodat2
#define SYS_fchmodat2 452
#endif

struct name { const char *name; long number; };

static const struct name calls[] = {
	{"write", SYS_write}, {"openat", SYS_openat}, {"mmap", SYS_mmap}, {"mremap", SYS_mremap}, {"brk", SYS_brk},
	{"rt_sigaction", SYS_rt_sigaction}, {"clone", SYS_clone}, {"clone3", SYS_clone3}, {"vfork", SYS_vfork},
	{"wait4", SYS_wait4}, {"uname", SYS_uname}, {"getcwd", SYS_getcwd}, {"getgroups", SYS_getgroups}, {"poll", SYS_poll},
	{"ppoll", SYS_ppoll}, {"nanosleep", SYS_nanosleep}, {"clock_nanosleep", SYS_clock_nanosleep}, {"setitimer", SYS_setitimer},
	{"getrandom", SYS_getrandom}, {"eventfd2", SYS_eventfd2}, {"statx", SYS_statx}, {"newfstatat", SYS_newfstatat},
	{"fchmodat2", SYS_fchmodat2}, {"fchmodat", SYS_fchmodat}, {"process_vm_readv", SYS_process_vm_readv},
	{"fcntl", SYS_fcntl}, {"read", SYS_read}, {"futex", SYS_futex}, {"mprotect", SYS_mprotect}, {"lseek", SYS_lseek},
	{"execve", SYS_execve}, {"pipe2", SYS_pipe2}, {"pread64", SYS_pread64}, {"getdents64", SYS_getdents64}, {"faccessat2", SYS_faccessat2}, {"faccessat", SYS_faccessat},
};

static const struct name errors[] = {
	{"0", 0}, {"-EPERM", -EPERM}, {"-ENOENT", -ENOENT}, {"-EINTR", -EINTR}, {"-EIO", -EIO}, {"-EBADF", -EBADF}, {"-EAGAIN", -EAGAIN},
	{"-ENOMEM", -ENOMEM}, {"-EINVAL", -EINVAL}, {"-EMFILE", -EMFILE}, {"-ENOSYS", -ENOSYS}, {"-EPIPE", -EPIPE}, {"-ENOSPC", -ENOSPC},
	{"-5000", -5000}, /* below every error number */
};

struct rule {
	long call, result;
	int arg; /* -1 for any */
	int least; /* >= and not == */
	unsigned long value;
	long from, to; /* which of the calls that match */
	int always; /* also before getppid */
	long seen;
};

static struct rule rules[32];
static int nrules;

static void die(const char *what, const char *arg) {
	fprintf(stderr, "deny: %s: %s\n", what, arg);
	exit(125);
}

static long find(const struct name *table, size_t n, const char *s, size_t len, const char *rule) {
	for (size_t i = 0; i < n; i++)
		if (strlen(table[i].name) == len && memcmp(table[i].name, s, len) == 0)
			return table[i].number;
	die("no such name in the rule", rule);
	return 0;
}

static void parse(const char *text) {
	if (nrules == sizeof rules / sizeof rules[0])
		die("too many rules", text);
	struct rule *r = &rules[nrules++];
	*r = (struct rule){.arg = -1, .from = 1, .to = -1};
	const char *s = text;
	if (*s == '!') {
		r->always = 1;
		s++;
	}
	const char *result = strrchr(s, '=');
	if (result == NULL)
		die("a rule has no result", text);
	r->result = find(errors, sizeof errors / sizeof errors[0], result + 1, strlen(result + 1), text);
	size_t len = strcspn(s, ":@=");
	r->call = find(calls, sizeof calls / sizeof calls[0], s, len, text);
	s += len;
	char *end;
	if (*s == ':') {
		r->arg = (int)strtol(s + 1, &end, 10);
		if ((strncmp(end, "==", 2) != 0 && strncmp(end, ">=", 2) != 0) || r->arg < 0 || r->arg > 5)
			die("the argument of a rule is wrong", text);
		r->least = *end == '>';
		r->value = strtoul(end + 2, &end, 0);
		s = end;
	}
	if (*s == '@') {
		r->from = strtol(s + 1, &end, 10);
		r->to = r->from;
		if (*end == '+') {
			r->to = -1;
			end++;
		}
		s = end;
	}
	if (s != result)
		die("the rule is wrong", text);
}

static struct rule *match(const struct user_regs_struct *regs, int armed) {
	unsigned long args[6] = {regs->rdi, regs->rsi, regs->rdx, regs->r10, regs->r8, regs->r9};
	for (int i = 0; i < nrules; i++) {
		struct rule *r = &rules[i];
		if ((unsigned long)r->call != regs->orig_rax || (!armed && !r->always))
			continue;
		if (r->arg >= 0 && (r->least ? args[r->arg] < r->value : args[r->arg] != r->value))
			continue;
		r->seen++;
		if (r->seen >= r->from && (r->to < 0 || r->seen <= r->to))
			return r;
	}
	return NULL;
}

/* A thread is between the start and the end of a call when inside is set. */
struct thread { pid_t id; int inside; struct rule *rule; };
static struct thread threads[256];

static struct thread *thread(pid_t id) {
	struct thread *empty = NULL;
	for (int i = 0; i < 256; i++) {
		if (threads[i].id == id)
			return &threads[i];
		if (threads[i].id == 0 && empty == NULL)
			empty = &threads[i];
	}
	if (empty == NULL)
		die("too many threads", "256");
	*empty = (struct thread){.id = id};
	return empty;
}

int main(int argc, char **argv) {
	sigset_t blocked;
	sigemptyset(&blocked);
	char *entry = NULL;
	int i = 1;
	for (; i < argc && strcmp(argv[i], "--") != 0; i++) {
		if (strcmp(argv[i], "-b") == 0 && i + 1 < argc)
			sigaddset(&blocked, atoi(argv[++i]));
		else if (strcmp(argv[i], "-e") == 0 && i + 1 < argc)
			entry = argv[++i];
		else
			parse(argv[i]);
	}
	if (i + 1 >= argc)
		die("no program", "after --");
	argv += i + 1;
	pid_t child = fork();
	if (child < 0)
		die("fork", strerror(errno));
	if (child == 0) {
		int n = 0;
		while (environ[n] != NULL)
			n++;
		char **env = calloc((size_t)n + 2, sizeof *env);
		if (env == NULL)
			_exit(125);
		memcpy(env, environ, (size_t)n * sizeof *env);
		env[n] = entry;
		sigprocmask(SIG_BLOCK, &blocked, NULL);
		ptrace(PTRACE_TRACEME, 0, NULL, NULL);
		raise(SIGSTOP);
		execve(argv[0], argv, env);
		perror(argv[0]);
		_exit(125);
	}
	int status, armed = 0;
	if (waitpid(child, &status, 0) != child || !WIFSTOPPED(status))
		die("the program did not start", argv[0]);
	ptrace(PTRACE_SETOPTIONS, child, NULL, (void *)(long)(PTRACE_O_TRACESYSGOOD | PTRACE_O_TRACECLONE | PTRACE_O_TRACEEXEC | PTRACE_O_EXITKILL));
	ptrace(PTRACE_SYSCALL, child, NULL, NULL);
	for (;;) {
		pid_t id = waitpid(-1, &status, __WALL);
		if (id < 0) {
			if (errno == EINTR)
				continue;
			die("wait", strerror(errno));
		}
		if (WIFEXITED(status) || WIFSIGNALED(status)) {
			if (id == child) {
				if (WIFEXITED(status))
					return WEXITSTATUS(status);
				return 128 + WTERMSIG(status);
			}
			thread(id)->id = 0;
			continue;
		}
		struct thread *t = thread(id);
		int sig = WSTOPSIG(status), pass = 0;
		if (sig == (SIGTRAP | 0x80)) {
			struct user_regs_struct regs;
			ptrace(PTRACE_GETREGS, id, NULL, &regs);
			if (!t->inside) {
				t->inside = 1;
				if (regs.orig_rax == SYS_getppid)
					armed = 1;
				t->rule = match(&regs, armed);
				if (t->rule != NULL) {
					regs.orig_rax = (unsigned long)-1; /* no call */
					ptrace(PTRACE_SETREGS, id, NULL, &regs);
				}
			} else {
				t->inside = 0;
				if (t->rule != NULL) {
					regs.rax = (unsigned long)t->rule->result;
					ptrace(PTRACE_SETREGS, id, NULL, &regs);
					t->rule = NULL;
				}
			}
		} else if (sig == SIGTRAP && status >> 16 == PTRACE_EVENT_EXEC) {
			t->inside = 1; /* the end of execve comes */
		} else if (sig != SIGTRAP && !(sig == SIGSTOP && id != child)) {
			pass = sig;
		}
		ptrace(PTRACE_SYSCALL, id, NULL, (void *)(long)pass);
	}
}
