# `os/exec`, ported

Source: Go 1.27.3, `reference/go/src/os/exec` (`exec.go`, `exec_unix.go`, `lookpath.go`, `lp_unix.go`, `exec_windows.go`, `lp_windows.go`, and the tests `exec_test.go`, `exec_posix_test.go`, `internal_test.go`, `env_test.go`, `dot_test.go`, `lp_test.go`, `lp_unix_test.go`, `lp_windows_test.go`, `exec_windows_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

The package runs other programs: `Command` finds the program in `$PATH`, and a `Cmd` runs it with its arguments, its environment, its directory and its three streams, which are files, or readers and writers that a thread copies. All of Go's package is here; what stops a command that takes too long is the token of `context.cancel` (SPEC §17.3).

`go run ./cmd/portcheck os/exec` prints nothing for this package.

## Changed

| Go | Here | Why |
|---|---|---|
| `func Command(name string, arg ...string) *Cmd` | `func Command(name string, arg ...string) Cmd` | a value; its memory is of `context.allocator`. An allocator cannot be a parameter behind the arguments, so `CommandIn(a, name, arg...)` takes it first |
| `func LookPath(file string) (string, error)` | `func LookPath(file string, a mem.Allocator = context.allocator) string cant NotFound, Dot, Directory, Permission` | new memory |
| `func (c *Cmd) String() string` | `func (c *Cmd) String(a mem.Allocator = context.allocator) string` | new memory |
| `func (c *Cmd) Environ() []string` | `func (c *Cmd) Environ(a mem.Allocator = context.allocator) []string` | new memory |
| `func (c *Cmd) Output() ([]byte, error)` | `func (c *Cmd) Output(a mem.Allocator = context.allocator) []byte cant StdoutSet, Exit` | new memory |
| `func (c *Cmd) CombinedOutput() ([]byte, error)` | `func (c *Cmd) CombinedOutput(a mem.Allocator = context.allocator) []byte cant StdoutSet, StderrSet, Exit` | new memory |
| `func (c *Cmd) StdinPipe() (io.WriteCloser, error)` | `func (c *Cmd) StdinPipe() *os.File cant StdinSet, Started` | the file itself, which is an `io.WriteCloser`; it belongs to the `Cmd` |
| `func (c *Cmd) StdoutPipe() (io.ReadCloser, error)`, `StderrPipe` | `func (c *Cmd) StdoutPipe() *os.File cant StdoutSet, Started`, `StderrPipe` | the same |
| `Cmd.Process *os.Process`, `Cmd.ProcessState *os.ProcessState` | `Cmd.Process os.Process`, `Cmd.ProcessState os.ProcessState` | values: the zero value is what nil is in Go, a process that does not exist, whose `ExitCode` is -1 |

Other differences:

- *A `Cmd` is freed.* `Free` is not in Go. It closes the pipes, gives back the memory, and waits for a command that was started and not waited for, so that no thread uses the `Cmd` any more. Before it waits it closes the files that `StdinPipe`, `StdoutPipe` and `StderrPipe` returned, so that a command that reads from the program ends, and one that writes to it is not held up by a full pipe. A function can therefore say `defer cmd.Free()` and leave at any place.
- *The threads and the allocator.* The threads that copy have the `context.allocator` of `Start`, which may be an arena, and an arena is not safe for several threads (SPEC §11.4). What the package takes on them for itself (their errors, what `Output` and `CombinedOutput` gather before it is copied into the allocator of the call) comes from the heap. The thread that waits for the token has the heap too. `Read` of `Stdin` and `Cancel` are called with the heap as `context.allocator`, and `Write` of `Stdout` and `Stderr` with the allocator of `Start`, one at a time: in Go two writers may be called at once. A `Write` that waits until the other stream was read waits for ever; the pipes are the way for that. What the program takes from that allocator itself between `Start` and `Wait` is taken while a writer may take from it: such an allocator is safe for several threads, or guarded with `mem.NewLocked`.
- *The output of a command that fails is in the error.* Go's `CombinedOutput` returns the output and the error together. A function that fails returns nothing else here (SPEC §9.1), so the output is the metadata `output` of `Exit`, as Go's `Output` puts what came on the standard error into `ExitError.Stderr`: here the metadata `stderr`. `Output` loses what the command wrote to its standard output when it fails; `Stdout` set to a `strings.Builder` keeps it.
- *An error in `Cmd.Err` belongs to the `Cmd`*, and `Start` fails with it. A program that wants to run what `LookPath` found in the current directory frees `cmd.Err` (which sets it to nil), as Go's sets it to nil.
- *A pipe is an `os.File`, which is for one thread at a time.* `Wait` closes the pipes: a thread that writes to the one of `StdinPipe` is joined before `Wait`. (Go's files have a lock inside, so there it may still run.)
- *`Cancel` and `WaitDelay` work without a `CommandContext`.* When `context.cancel` has a token at `Start`, a thread waits for it and calls `Cancel`, or kills the command when `Cancel` is nil. (In Go a nil `Cancel` does nothing: `CommandContext` sets one. A program that wants nothing to happen gives a function that does nothing.) `Cancel` is called on that thread, with `context.cancel` nil, as a function of Go that has no context: the token of `Start` is done by then. What it fails with comes from `Wait` as it is, where Go wraps it.
- *`WaitDelay` stops the copying and not the reading.* Go closes the pipe below whoever reads it, which its poller allows. Here a thread that copies waits in `poll` for 50 ms at a time when there is a `WaitDelay`, and looks whether it shall stop. A program's own `Read` of the file of `StdoutPipe` is not stopped.
- *`Cmd.Start` is in `start.vare`*, and in `start_unsupported.vare` for iOS or a module of WebAssembly, which can start no program: there it fails with `Unsupported` (SPEC §23.4), where Go fails with the `ENOSYS` of the system call.
- *An entry of `Env` with a zero byte* fails with `InvalidEnv` at `Start`. In Go the same is an `errors.New`.
- *The environment variable `GODEBUG=execerrdot`* is not read.

## Windows

`lp_windows.vare` is Go's `lp_windows.go`: `LookPath` looks in the current directory first (and then fails with `Dot`) unless `NoDefaultCurrentDirectoryInExePath` is set, and tries the endings of `%PATHEXT%`; `lookExtensions` completes the name of a `Cmd` when it starts. A program that gets no `SYSTEMROOT` gets the one of this program, and the names of variables are compared without regard to capital letters (`dedupEnv`). `ExtraFiles` cannot be handed over (`os.StartProcess`), as in Go. `Cmd.Path` stays the name that `Command` found, as in Go.

The tests that run `/bin/sh` do nothing there. `TestWaitid` builds only on Unix targets that can start a child process. It stops and resumes that process with SIGSTOP and SIGCONT, which Windows does not provide. `lp_windows_test.vare` has Go's three tests, which run with `NoDefaultCurrentDirectoryInExePath` as in Go, and `TestLookPathErrors`, `TestPathExt` and `TestLookPathCurrentDirectory`, which asks for what a search does without that variable. `exec_windows_test.vare` has 13 tests that start the program of the tests again, for what those ask: the streams, the arguments with every kind of quoting, the order of the variables, the exit code, pipes, the directory, `Cancel`, `WaitDelay` and eight threads at once.

## Left out

| What | Why |
|---|---|
| `CommandContext` | it is `Command`: `Start` takes the token of `context.cancel` (P33) |
| `ErrDot`, `ErrNotFound`, `ErrWaitDelay`, `Error`, `Error.Error`, `Error.Unwrap`, `ExitError`, `ExitError.Error` | they are tags (below) |
| the field `SysProcAttr` | it is a `syscall.SysProcAttr`: sessions, owners, new namespaces. `os.ProcAttr` has no `Sys` either (`std/os/PORT.md`) |

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `Error{Name, ErrNotFound}` | the tag `NotFound` of `LookPath`, "executable file not found in $PATH" | `name` |
| `Error{Name, ErrDot}` | the tag `Dot` of `LookPath`, "cannot run executable found relative to current directory" | `name`, `path` (what was found) |
| `Error` around `EISDIR` | the tag `Directory` of `LookPath`: a name with a slash that is a directory | `name` |
| `Error` around `fs.ErrPermission` | the tag `Permission` of `LookPath`: a name with a slash that may not be run | `name` |
| `Error` around a `PathError` | the error of `os.Stat` passed on | `op`, `path`, `errno`, `text` |
| `ExitError` | the tag `Exit` of `Cmd.Wait` (and through it of `Run`), of `Cmd.Output` and of `Cmd.CombinedOutput` | `code` (-1 for a signal), `signal` (0 for none), `status` ("exit status 1", "signal: killed"); `stderr` from `Output`, `output` from `CombinedOutput` |
| "exec: already started", "exec: no command" | `AlreadyStarted`, `NoCommand` of `Cmd.Start` | |
| "exec: environment variable contains NUL" | `InvalidEnv` of `Cmd.Start` | |
| "exec: not started", "exec: Wait was already called" | `NotStarted`, `AlreadyWaited` of `Cmd.Wait` | |
| `ErrWaitDelay` | `WaitDelayExpired` of `Cmd.Wait`, with the same message | |
| `ctx.Err()` from `Start`, or from `Wait` for a command that ended well after it was cancelled | the error of `cancel.Check` | |
| "exec: Stdout already set" and the others | `StdoutSet` and `StderrSet` of `Output`, `CombinedOutput`, `StdoutPipe` and `StderrPipe`, `StdinSet` of `StdinPipe` | |
| "exec: StdinPipe after process started" and the others | `Started` of the three | |

A program that does not exist is the tag `NotExist` of `os.StartProcess`, passed on by `Start`. An error of the copying (the reader or the writer that the program gave) comes from `Wait` when the command itself ended well, as in Go.

## Memory

- `Command` and `CommandIn` allocate: the list of the arguments and the path that was found. `Cmd.Free` gives them back, with the pipes and the threads. The arguments, `Env`, `Dir` and `ExtraFiles` are the program's.
- `LookPath(file, a)` allocates the path, which the caller frees with `strings.Free(path, a)`.
- `Cmd.String(a)` allocates the string, which the caller frees with `strings.Free(s, a)`.
- `Cmd.Environ(a)` allocates the list, which the caller frees with `free(list, a)`. Its strings are views, and the variable `PWD` that a `Dir` adds stands in the same block.
- `Cmd.Output(a)` and `Cmd.CombinedOutput(a)` allocate the output, which the caller frees with `free(out, a)`.
- `Cmd.StdinPipe`, `Cmd.StdoutPipe` and `Cmd.StderrPipe` return files of the `Cmd`: `Wait` closes them, and `Free` gives them back.
- `Start` starts a thread for every stream that is no file, and one that waits for the token when there is one, whose memory is of the `Cmd` and is given back by `Wait`. What it needs only while it runs (the list of the environment, the one of the files) is freed before it returns.

## Outcomes

The package grows no outcome of its own (SPEC §17.5): a tree that records gets what `os.StartProcess`, `os.Process`, the files and `thread` grow, with `Cmd.Start`, `Cmd.Wait`, `Cmd.Run`, `Cmd.Output` and `Cmd.CombinedOutput` as steps of the routes. So `Run` of a program grows `Cmd.Run->Cmd.Start->StartProcess.Started` and `Cmd.Run->Cmd.Wait->Process.Wait.Exited`, the files of the null device or of the pipes that are opened and closed, and for a stream that is no file `Cmd.Run->Cmd.Start.Started` and `Cmd.Run->Cmd.Wait.Joined` of the thread that copies it, which reads and writes the pipe on the same tree. The arguments of the program are never a value: `Started` counts them.

The threads that copy grow on the tree of the function that called `Start`, while that function goes on. A tree takes its memory from its allocator on each thread that grows on it, so a tree that records a command with such a stream is made with an allocator that is safe for several threads (the heap, or `mem.NewLocked`), also when everything else of the program that the threads touch is its own arena.

### Grows nothing

| Function | Calls | Why |
|---|---|---|
| `Cmd.Wait` | `runtime.Nanotime` | it reads the program's own state: a clock, for `WaitDelay` |

## SIMD

Nothing: the work is done by the system and by the other program. The copying is `io.Copy`. Go has no assembly for the package.

## Tests

59 tests on Unix and 58 on Windows. The environment tests include case folding and exact key boundaries for `SYSTEMROOT`. A Unix test checks that `Output` preserves an explicit standard error writer. Go's tests start the program of the tests again as a helper ("echo", "cat", "pipetest", "exit", "yes", …). The tests here run `/bin/sh` with a script of a line or two that does the same; where there is no `/bin/sh` they do nothing. Five of them leave out in an emulator (`VAREMARA_EMULATOR`, SPEC §23.5) that a program which cannot be started is an error, since the emulator does not say so.

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `exec_test.go` | 32 and `TestMain` | 30, and 2 more as parts of others | `TestMain`. `TestContext`, `TestContextCancel`, `TestCancelErrors` and `TestWaitInterrupt` are in `cancel_test.vare`, the last one with commands that leave a child behind in place of ones that sleep, and without the cases that a signal handler needs (`os/signal`). `TestExtraFilesRace` has files where Go's has listeners; `TestStringPathNotResolved` is a part of `TestString`, and `TestNoStringPanic` a line of `TestNoPath` |
| `exec_posix_test.go` | 5 | 3: `TestWaitid`, `TestImplicitPWD`, `TestExplicitPWD` (a part of the one before) | `TestCredentialNoSetGroups` (`SysProcAttr`), `TestSIGCHLD` (`os/signal`) |
| `internal_test.go`, `env_test.go` | 2 | 2 | of `TestDedupEnv` the cases for Plan 9; those for Windows are `TestDedupEnvWindows` |
| `dot_test.go`, `lp_test.go`, `lp_unix_test.go`, `lp_linux_test.go` | 4 | 3, all in `TestLookPath` | `TestFindExecutableVsNoexec` (it mounts a file system) |
| `lp_windows_test.go` | 3 | 3 | |
| `exec_windows_test.go` | 3 | 1, `TestChildCriticalEnv` | `TestPipePassing` and `TestNoInheritHandles` hand handles over with `SysProcAttr` |
| `bench_test.go`, `example_test.go` | | | the benchmarks and the examples |

Added: `TestContextDone`, `TestContextUnused`, `TestContextLiteral`, `TestWaitDelayStdin`, `TestPipeEnd`, `TestTags` (the tags that no test of Go asks for), `TestFreeWaits`, `TestCancelContext` (what `Cmd.Cancel` sees in `context.cancel`), `TestFreeClosesPipes`, `TestFailedStartKeepsPipes`, `TestFailedStartKeepsErr`, `TestEnvironNULDir`, `TestArenaAndThreads` and `TestArenaAndCancel` (which the thread sanitizer looks at), `TestTwoWritersFail`, and a writer that fails beside a command that ends well in `TestClosePipeOnCopyError`. `TestRunOutcomes` and `TestOutputOutcomes` (`varemara_outcomes_test.vare`) ask a tree for what a command grows.

The program `testdata/run/19.11-exec` prints what the same program prints in Go.

### iOS

iOS shares the WebAssembly Start implementation. No child is started and a valid command fails with Unsupported. The iOS tests check the route, retry, and invalid input. Go's internal/testenv checks whether a process can start another program. Here SPEC §23.4 forbids that on iOS. The tests of child commands, cancellation and their outcome trees are excluded on this target. The environment and prefix/suffix tests still run.

### Async commands

CommandAsync and the Cmd methods StartAsync, RunAsync, WaitAsync and
OutputAsync adapt the existing implementation with a bounded worker pool.
Use thread-safe command storage through Check. A command has one pending
operation at a time. Capture holds borrowed fixed-size output buffers.
A successful exit with excess output reports OutputLimit after draining.
Exit and wait failures take precedence. Check NeedsWait after cancellation.
A queued wait can be cancelled before it starts. Free after the last Check.

### Reusable async pumps

NewAsyncPumps provides four reusable threads for one Output at a time.
The submitter retains the command, capture and pumps until Check.
Wait joins stream tasks and preserves stream error order and WaitDelay.
Disjoint buffers receive bytes directly. Overlapping destinations keep
the locked writer. The overflow path still drains both streams.

On Linux the waiting worker can drain two private capture pipes while
polling a process descriptor and the cancellation signal. Reap the child
before waiting for descendants to close inherited pipes. Keep independent
tasks for platforms without process descriptors, custom cancellation,
WaitDelay, recording, overlapping buffers and input that needs pumping.
For an unmodified directory and implicit environment on Unix, the pumps
remember only whether the initial keys permit direct inheritance.
StartProcess still reads the current environment for every child.

Start and the stream tasks can close descriptors before Wait and Free.
Skip the second close on a closed handle. TestAsyncReusablePipeEnd checks
separate end-of-file events, empty output and a final buffer filled exactly.

Start keeps the three standard file pointers locally. With ExtraFiles
the larger table lives through StartProcess. On Linux private capture
pipes with a hangup alone have reached EOF. Read any remaining bytes
when the same poll reports readable data. TestAsyncReusableExtraFiles
alternates both launch paths with full stdout and stderr buffers.
