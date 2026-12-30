# `os/signal`, ported

Source: Go 1.27.3, `reference/go/src/os/signal` (`doc.go`, `signal.go`, `signal_unix.go`, and the tests `signal_test.go`, `signal_linux_test.go`, `example_test.go` and `example_unix_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`. Go's `runtime/signal_unix.go`, `runtime/sigqueue.go` and `runtime/sigtab_linux_generic.go` are read for the method (how a handler hands a signal to a thread, which signals a program may ask for, what `Stop` waits for) and are **not ported**: the method is written anew for the layer of this library, and `NOTICE` says so.

The package relays incoming signals to channels, as Go's does: `Notify`, `Stop`, `Reset`, `Ignore` and `Ignored`, with Go's documentation. It is there for Linux (the layer of system calls and the layer of the C library; on x86-64 and on arm64) and for Android, over its C library (step 35.3). `NotifyContext` is `NotifyCancel` (SPEC P33, QUESTIONS 428). The numbers of the signals are constants of `os` (`os.SIGHUP`, `os.SIGUSR1`, ... the names and values of the signals of Go's `syscall` for Linux, and `os.Signal` for their type), which `std/os/PORT.md` and `std/README.md` say too.

`go run ./cmd/portcheck os/signal` and `go run ./cmd/portcheck -outcomes os/signal` print nothing for this package.

The files have Go's names (ending in `.vare`): `doc.vare` for `doc.go`, `signal.vare`, `signal_unix.vare`, which is for Windows too (Go's `signal_unix.go` is as well). `signal_plan9.go` is Plan 9's. The layer is in `std/runtime`: `signal_hosted.vare` (what both layers share), `signal_sys_linux.vare` (the system calls `rt_sigprocmask` and `eventfd2`), `signal_rt_sys_linux.vare` (`rt_sigaction`, with the function that a handler returns to in `signal_sys_linux_amd64.s`) and `signal_rt_sys_linux_riscv64.vare` (the same for RISC-V, whose kernel has that function itself), `signal_libc.vare` (`pthread_sigmask`) and `signal_libc_linux.vare` (`sigaction`, whose structure each C library has its own way, and `eventfd`); the numbers are in `consts_linux.vare`.
Android uses the signal layout in `std/runtime/signal_libc_android.vare`.

## The handler

The system calls a handler of the program on whichever thread it chooses, in the middle of whatever that thread was doing: in the allocator, holding a lock, between a system call and the look at its error. So the handler may use only what is safe there (async-signal-safe), and it does nothing else:

1. `signal_unix.vare` has one function with `//vare:export vr_signal_handler`. It has no context (SPEC §13.2: an exported function starts with an empty one, so it has no allocator and no temporary memory) and its only statement is `runtime.SignalNote(sig)`.
2. `SignalNote` adds 1 to a counter of running handlers, sets the bit of the signal in the word `pending` with an atomic compare-and-swap, adds 1 to the counter of an **eventfd** (one `write` of 8 bytes: the system call itself on the layer of system calls; on the layer of the C library `write` with the error number put back, since the thread that was interrupted may be between a call and the look at `errno`), and subtracts 1 from the counter. No lock, no allocation, no channel, no wait, no call of anything else of the runtime. (`TestHandlerDoesNotWait` holds the lock of the package while 300 signals are sent; `TestHandlerHasNoAllocator` sends 500 while the thread's allocator fails every request; `TestHandlerInterruptsTheAllocator` sends signals while three threads allocate and free.)
3. The thread of the library (`loop`, started at the first `Notify` that asks for a signal and ended by the last `Stop`, `Reset` or `Ignore`, so that a program that has stopped everything has no thread and no descriptor: `TestNoThreadAndNoDescriptorAfterStop`) sleeps in a `read` of the eventfd. It takes the whole word `pending` in one exchange (`SignalRecv`), returns the signals one after the other in the order of their numbers, and `process` sends each to the channels that asked for it with `sync.TrySelect` over `SendCase`: a full channel drops the signal. A signal that arrives twice before the thread looks is one signal, as in Go (`sigqueue.go`'s `mask` is the same); a burst of signals is a burst of wake-ups of the eventfd, which add up in its counter (`TestBurst`). The thread looks at `pending` again before it sleeps, and a new thread (`SignalOpen`) starts with it empty: a signal that was noted as the last thread ended, for a descriptor that was then given back, would otherwise leave a bit that no wake-up came for, and `Stop` would wait for it for ever (found by the sanitized run of `TestManyStoppersAndChannelsFromThreads`).
4. A signal that nobody wants any more (the handler was called just before `Stop` or `Reset` gave the action back) is handled as Go does: the action that the program started with is made again and the signal is sent to the process, which the system delivers when the handler returns. So a signal that races with `Stop` is either received on the channel or takes the default action: `TestAtomicStop` starts the test binary ten times and counts a "lost signal" as a failure. On macOS the handler is not taken away for a signal whose default does not end the process (`SIGURG`, `SIGCONT`, `SIGCHLD`, `SIGIO`, `SIGWINCH`, `SIGINFO`, `SIGTSTP`, `SIGTTIN`, `SIGTTOU`): the system ends a process whose handler goes while another thread is about to run it, whatever the default of the signal is. The handler does then what the default does, as Go's does, which stays too (`signalStays` of the runtime; `TestStopWhileTheSignalComes`). `Ignore` of a signal that has a handler keeps this fault there, in Go too: the process may end by a `SIGBUS` when the signal is on its way at that moment.
5. `Stop` waits until every signal that was delivered before it has been handed on (`SignalWaitUntilIdle`, Go's `signalWaitUntilIdle`: no handler is running, nothing is pending, and the thread sleeps with nothing to do), with the handler kept in the list, marked "stopping", as Go keeps `handlers.stopping`: when `Stop` returns the channel receives nothing more and may be freed.

On the layer of system calls the action is made with `rt_sigaction`, the flags `SA_SIGINFO | SA_RESTORER | SA_RESTART` and every signal blocked while the handler runs, and `vr_sigreturn` of `signal_sys_linux_amd64.s` (the system call `rt_sigreturn`) as the function that the handler returns to. That file is a part of a program that reaches it, as `thread_sys_linux_amd64.s` is a part of a program with threads: a program without signals is the same bytes as before. A program with signals and threads has `thread_signals_sys_linux_amd64.s` in the place of `thread_sys_linux_amd64.s`: the thread blocks every signal before it gives its stack back, since a signal that came after the `munmap` of that stack would have its frame written to memory that is not there (it ended the program with SIGSEGV, found by `TestNotifyCancelNotifications`). On the layer of the C library `sigaction` makes the restorer, and the C library's own thread exit blocks the signals (the runs with the sanitizers and the thread sanitizer show no such crash).

## Windows

As in Go, the events of the console are signals: Ctrl-C and Ctrl-Break are `os.Interrupt`, and the end of the console, of the session and of the machine is `os.SIGTERM`; the program has some seconds then to end by itself, for which the thread of the system waits. Windows has no other signal: asking for one is allowed and brings nothing. `Ignore` of the two takes the event away (in Go it does so too, by `ctrlHandler`). `signal_libc_windows.vare` has the handler (`SetConsoleCtrlHandler`), which Windows calls on a thread of its own, and an event of the system (`CreateEventW`) in place of the eventfd; the bit, the thread of the library, `Stop` and what waits are the same as on Linux, so `signal_hosted.vare` is shared.

Go's `TestCtrlBreak` starts a program in a new group of processes and sends it Ctrl-Break. A program of Varemara makes no such group, so `signal_windows_test.vare` calls what the system calls (`vr_console_event`): `TestConsoleEvents` and `TestTerminate`.

## Changed

| Go | Here | Why |
|---|---|---|
| `func Notify(c chan<- os.Signal, sig ...os.Signal)` | `func Notify(c *sync.Chan[os.Signal], sig ...os.Signal)` | a channel is a `*sync.Chan[T]` (SPEC §12.2); the registration is a block of `context.allocator` that `Stop` gives back |
| `func Stop(c chan<- os.Signal)` | `func Stop(c *sync.Chan[os.Signal])` | the same; `Stop` also gives the registration back, so the channel may be freed after it |
| `os.Signal` is an interface; `syscall.Signal` a type with `Signal()` and `String()` | `os.Signal` is `int` with the constants `os.SIG...` | there is no `syscall` (SPEC §17) |
| `func NotifyContext(parent context.Context, signals ...os.Signal) (ctx context.Context, stop context.CancelFunc)` | `func NotifyCancel(signals ...os.Signal) *Stopper`, and `NotifyCancelIn(a mem.Allocator, signals ...os.Signal) *Stopper` | P33; a function that uses local variables cannot be returned (SPEC §5.2), so the result is a value with `Token`, `Signal` and `Stop`. QUESTIONS 428 |
| Go's `numSig`, `signum` with a type switch on `syscall.Signal` | `numSig = 65`, `signum` converts the integer | there is one type |
| `watchSignalLoopOnce`, `watchSignalLoop`, `loop` with `signal_recv` | `startLoop` and `endLoop` with `lifecycle`; the thread of the library lives while a signal is wanted | Go's goroutine lives for good; a thread that did would be a leak (QUESTIONS 430) |
| the runtime functions `signal_enable`, `signal_disable`, `signal_ignore`, `signal_ignored`, `signal_recv`, `signalWaitUntilIdle` | `runtime.SignalEnable`, `SignalDisable`, `SignalIgnore`, `SignalIgnored`, `SignalRecv`, `SignalWaitUntilIdle`, in `std/runtime/signal_hosted.vare` | the method of `sigqueue.go`, written for this layer |
| `handlers.m` is a map from the channel to its handler; `handlers.stopping` a list | `handlers.m` is a linked list of handlers, and a handler that is being stopped is marked | a program has a few channels; no map type of its own was needed |
| the function `cancel` (`signal.go`) | `cancel`, with the package `cancel` imported as `cancelpkg` | the name of a package is declared in the file, and a function of the package has it |
| the signals that Go handles itself (`SIGSEGV` to a panic, `SIGQUIT` to a dump, `SIGURG` for preemption, `SIGPROF`) | no handler for any signal unless a program asks | a Varemara program has the system's default for a signal that nobody asked for: `SIGUSR1` ends it, where Go ignores it. `TestStop` sends a signal that nobody asked for only when the system ignores it (`SIGWINCH`) |
| Go unblocks a signal that the program was started with blocked for every thread, and blocks it again at `Reset` | the signal is unblocked for the thread that calls `Notify` (and the thread of the library inherits that); `Reset` does not block it again | QUESTIONS 429 |
| `Ignored` after `Reset` of a signal that was ignored by the system when the program started | it is ignored (Go's `Reset` leaves `Ignored` false) | the documentation says "the signal will once again be ignored" |

`Notify(c)` with a nil channel is a `panic` with Go's text, as in Go.

## Left out

| What | Why |
|---|---|
| `NotifyContext` | it returns a `context.Context` and a `context.CancelFunc`, which Varemara does not have (SPEC P33); `NotifyCancel` is what a program uses (QUESTIONS 428) |
| `signal_plan9.go`, `signal_plan9_test.go` | Plan 9 |
| the sections of `doc.go` about cgo, SWIG and `-buildmode=c-archive` and `c-shared` | Varemara's programs that call C have no runtime of Go with handlers to keep working: a program that installs its own handler for a signal with C code and also asks for it here replaces this package's, and `Reset` gives back what was there before the first `Notify` |

## Errors and their tags

Go's package has no error that a function returns. `signalError`, the cause of the context that `NotifyContext` makes (`"interrupt signal received"`, with `Is(context.Canceled)`), is `Stopper.Signal`, the signal that cancelled the token; there is no `context.Cause`. The package has no tag, and no `cant`.

## Memory

- `Notify(c, sig...)` allocates the registration of the channel, one block of `context.allocator` (the allocator that the call has, kept in the block), unless `c` has one already. `Stop(c)` gives it back; so do `Reset` and `Ignore` for a handler that has no signal left. **A program calls `Stop` (or `Reset`) before it frees the channel**, and before the allocator that `Notify` had ends: the thread of the library sends to the channel while it is registered. The tests run under the tracking allocator, and `TestNoMemoryAfterStop` asks it for the blocks after `Stop`, `Reset` and `Ignore`.
- `NotifyCancel(signals...)` allocates the `Stopper`, the `cancel.Source` that it owns (a child of the token of `context.cancel`) and the registration, from `context.allocator`; `NotifyCancelIn(a, signals...)` from `a`. `Stopper.Stop()` stops the watching (as `Stop` does) and gives all three back; a `Stopper` is stopped once, and its token is not used after that.
- The handler allocates nothing and the thread of the library allocates nothing of its own: it sets its allocator to the heap, so that the allocator of the thread that made it (the first `Notify`) may end first. `process` sends with `TrySelect`, which allocates nothing.
- `Ignored`, `Ignore` and `Reset` of a signal allocate nothing. `Ignore()` and `Reset()` without signals go through the 65 numbers.
- The eventfd is a descriptor that the first wanted signal makes and the last `Stop` gives back (`runtime.SignalOpen`, `SignalClose`): a handler that the system dispatched just before is waited for (`delivering`), and one that starts later finds no descriptor and does nothing.

## Outcomes

The functions that reach the system are unexported (Go's `enableSignal`, `disableSignal` and `ignoreSignal` of `signal_unix.go`): they grow, and the exported functions are steps of the routes of their leaves, as `ReadFile->Open->OpenFile.Opened` is. A signal that arrives is no outcome of the thread of the library: it has no tree, since it serves every channel and not the function that started it. A signal that nobody can ask for (`SIGSEGV`, `SIGKILL`, 32 to 34) is no change of the system, so it grows nothing.

### Outcomes

| Function | Outcome | Values |
|---|---|---|
| `enableSignal` | `Notified` | `signal`: the number of the signal whose action is now the handler of the package |
| `disableSignal` | `Released` | `signal`: the number of a signal whose action went back to what it was before the first change (a signal that this package never changed grows nothing) |
| `ignoreSignal` | `Silenced` | `signal`: the number of the signal that the system now ignores |

### Grows nothing

| Function | Calls | Why |
|---|---|---|
| `signalIgnored` | `runtime.SignalIgnored` | it reads the program's own state: whether the signal is ignored |
| `signalWaitUntilIdle` | `runtime.SignalWaitUntilIdle` | it reads the program's own state and waits for the thread of the package; no change of the system |

## SIMD

Nothing: the package has no loop over bytes or numbers whose work a vector would do. The signals of a burst are bits of three words, taken with three exchanges, and the loops over the 65 numbers of signals (for Notify and Reset without signals, and the scan for the next bit) are tests of single bits. Go has no assembly for the package (`sig.s` is an empty file that lets the package declare functions without bodies).

## Tests

The tests do not run where the emulator of Android translates a program for arm64 (`VAREMARA_EMULATOR` is `android-translator`): SIGABRT ends the program there, also when it has a handler, the signal 36 does not arrive, and with both left out a run stood still.

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `signal_test.go` | 19 | 16: `TestSignal`, `TestStress`, `TestReset`, `TestIgnore`, `TestIgnored`, `TestDetectNohup`, `TestStop` (with its three subtests), `TestNohup` (with its two groups of two), `TestSIGCONT`, `TestAtomicStop`, `TestTime`, and five of `NotifyContext` as `TestNotifyCancelNotifications`, `...Stop`, `...CancelParent`, `...PrematureCancelParent`, `...Cause` | `TestNotifyContextSimultaneousStop` (a `Stopper` is stopped once, since its `Stop` frees it; `TestManyStoppersAndChannelsFromThreads` stops 240 from six threads), `TestNotifyContextStringer` (a `Stopper` has no `String`), `TestSignalTrace` (`runtime/trace` is not ported) |
| `signal_linux_test.go` | 1 | 0 | `TestAllThreadsSyscallSignals` (`syscall.AllThreadsSyscall` is not ported) |
| `example_test.go` | 2 | 2, compiled, and a test runs each | |
| `example_unix_test.go` | 1 | 1 (`ExampleNotifyCancel`, with its output) | |
| `signal_cgo_test.go` | 1 | 0 | `TestTerminalSignal` needs cgo and a terminal made by a program in C |
| `signal_windows_test.go` | 1 | 0 | written anew (above) |
| `signal_plan9_test.go` | 3 | 0 | Plan 9 |

What changed in the tests that were ported: Go's tests start the test binary again with flags (`-check_sighup_ignored`, `-send_uncaught_sighup`, `-die_from_sighup`, `-check_notify_ctx`, `-ctx_notify_times`) and `GO_TEST_ATOMIC_STOP`; the test binary of Varemara has `-run`, `-v` and a few more, so the tests start it with `-run <name>` and **variables of the environment** that the same test reads (`os.Executable`, `exec.Command`). A subtest is `t.Run`, one after the other (no `t.Parallel`); a goroutine is a thread (`sync.WaitGroup.Go`), and what the threads share is reached through a pointer; `select` with a `default` is `sync.TrySelect`; a timer is a sleep in a loop; the channels are freed. `TestStress` and `TestTime` last 0.5 s (Go's 3 s, 100 ms under `-short`). `TestStop` sends a signal that nobody asked for only for `SIGWINCH` and, as Go's flags say, for `SIGHUP` (see "Changed": a Varemara program does not ignore `SIGUSR1`). `TestAtomicStop` finds the child's death by its signal (`err.Int("signal")`).

`varemara_test.vare` has 20 tests written for the port (`TestQuitHandsOnWhatWasNoted` since the review of M30: a signal that was noted before the thread of the package ends is handed on): every signal that a program may ask for arrives (52 of them on Linux and 22 on macOS, one at a time) and the signals of errors are not asked for; a full channel, and a channel of size 0 with nobody receiving, drop; twenty channels get a copy each; `Ignore`, `Notify` and `Reset` of one signal in turn, `Stop` of a channel that is not registered, `Notify` that adds signals; no thread, no descriptor and no memory is left after `Stop`, `Reset` and `Ignore`; a burst of 1000 signals from four threads and of 2000 from one (real-time signals among them, which macOS does not have); the handler does not wait for the lock, has no allocator and interrupts the allocator; a `Stopper` cancels its token, keeps the first signal and frees everything with `Stop`; the token reaches `cancel.Check` through `context.cancel`; `NotifyCancel()` without signals; 240 `Notify` and `NotifyCancel` with `Stop` from six threads. `varemara_outcomes_test.vare` has 3: `Notified`, `Released` and `Silenced` with their routes and values. Every test runs under the tracking allocator: no leak. The package is also run under the thread sanitizer (`std/os/signal` is in `threadPackages`).

`exec_test.vare`, of the port too, has what a program that is started knows of the signals of this one: `TestSignalsOfAStartedProgram` (its mask, what it ignores and catches, and the thread that started it, also when the start failed) and `TestStartWhileSignalsCome` (100 starts while another thread sends a signal that has a handler). What these files ask the system stands in `system_linux_test.vare` (files of `/proc`) and `system_darwin_test.vare` (`proc_pidinfo`, `/dev/fd`, `sigaction`, and Perl for what a started program has).
