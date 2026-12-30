# `runtime/pprof`, ported

Source: Go 1.27.3, `reference/go/src/runtime/pprof` (`pprof.go` for the names and the documentation of `StartCPUProfile` and `StopCPUProfile`, `protobuf.go` for the encoder, and `proto.go` for the numbers of the fields and the order of the messages), BSD 3-Clause, see `third_party/go/LICENSE`. The messages that the package writes (`build.vare` for the CPU profile, `heap.vare` for the memory profile) are written anew after the format of `profile.proto` (the tool `pprof` reads it); `NOTICE` says so.

The package writes the CPU profile of the program, the way Go's does: `StartCPUProfile(w)` and `StopCPUProfile()` (step 43.4, SPEC §25.6). The file is a message `Profile` of protocol buffers, packed with gzip, which `go tool pprof` and `varemara prof` read. `WriteHeapProfile` (step 43.5) writes the memory that a tracking allocator holds; the rest of Go's package (the profiles of goroutines, locks and the scheduler, the labels) is left out below.

`go run ./cmd/portcheck runtime/pprof` and `go run ./cmd/portcheck -outcomes runtime/pprof` print nothing for this package.

## How the profile is made

The functions that make it are in `std/runtime`: `profile_hosted.vare` (what both layers share), `profile_hosted_amd64.vare`, `profile_hosted_arm64.vare` and `profile_hosted_riscv64.vare` (the frames of each processor), `profile_sys_linux.vare` (the system call `setitimer`), `profile_vm_sys_linux.vare` (`process_vm_readv`) and `profile_vm_sys_linux_riscv64.vare` (`rt_sigprocmask` in its place), `profile_libc.vare` and `profile_libc_linux.vare` (the same through the C library), and `types_linux_amd64.vare` and its relatives (where the registers of a thread are for a handler).
Android uses the Linux profiling calls through its C library.

1. `StartCPUProfile` asks the runtime (`runtime.ProfileStart(100, handler, 1<<20)`) for a timer of the kind that counts the processor time of all threads (`ITIMER_PROF`), which sends `SIGPROF` to the process every 1/100 of a second of it, and makes the exported function `onProfile` the action for the signal. The buffer of the samples (a million words, 8 MB) and a copy of the table of the functions of the program, sorted by address, are made here from the allocator of the context; both are given back by `StopCPUProfile`.
2. The system calls `onProfile` on whichever thread it chooses, in the middle of whatever that thread was doing. It has no context and calls `runtime.ProfileNote(ucontext)` and nothing else. `ProfileNote` allocates nothing, takes no lock and waits for nothing: it counts itself in a word, looks whether a profile is running (two atomic loads), walks the frames of the thread and stores the sample with a reservation in the buffer made by an atomic compare-and-swap. A sample that does not fit is counted in a word and shows in the profile as `runtime/pprof.lostProfileEvent`. The rules are those of the handler of `os/signal` (`std/os/signal/PORT.md`).
3. The walk (`profWalk`) starts from the registers that the system saved for the handler (`rip`, `rbp`, `rsp`, `r11` of the `ucontext_t`). A frame holds the frame pointer of its caller and the address that its function returns to, which is how the native backend always writes them (`push rbp; mov rbp, rsp`), and how a C compiler does with `-fno-omit-frame-pointer`, which a program that reaches `ProfileStart` is built with. The walk knows the instructions where the frame is not yet or no longer there: before `push rbp`, between it and `mov rbp, rsp`, at `pop rbp` and at `ret`; the frame of 32 bytes alignment of a function with vectors (the native backend, `push rbp; mov r11, rsp; mov rbp, rsp; and rbp, -32`), which keeps the old stack pointer under the frame pointer and is walked through it, and through `r11` while it is not kept; and the `endbr64` that a C compiler may write first. Every read of memory that a frame points to is the system call `process_vm_readv` on the program itself, which answers with an error for an address that is not there where a read would be a `SIGSEGV`: the C library has functions with no frame pointer (`memset`, the stubs of the linker) that use `rbp` for something else. A frame that cannot be read, a frame that is not above the one before, a frame pointer of 0 (the start of a thread) or 64 frames end the walk. A sample in code that is not one of the functions of the program (the C library, a sanitizer) is one whose first word is the address of the code, and whose caller is taken from the top of the stack when that is an address of the program, and from the frame pointer otherwise.
4. `StopCPUProfile` stops the timer, makes the system ignore the signal (which discards the ones that are waiting; the default action ends the program), waits for the handlers that are running, gives back the action that was there, and writes the profile.

The function of an address is found in a table that a program has when it reaches `runtime.ProfileStart`: a row for every function that was compiled, also one that is no step of a route, with its address, its name, the file and the line of its declaration (`internal/lower/profile.go`; the native backend writes the addresses when it links, and the C backend writes pointers to the functions). An address belongs to the function with the nearest address below it, if that is less than 256 KiB below; the line of a sample is the line of its function. The frames above `runtime.rt0` and `runtime.threadMain` (the start of the program, which the C library has) are not written.

What it does not know: a function that the C compiler of a release puts into its caller is not a frame (the table has its out-of-line copy, which no sample is in); a sample in assembly of the runtime that has no row (a stub of a system call, `memmove`) is counted for the function with the nearest address below; a tail call (`jmp` after `pop rbp`) shows the caller of the function that called it, and is rare in a program that is built with frames.

## Changed

| Go | Here | Why |
|---|---|---|
| `func StartCPUProfile(w io.Writer) error` | `func StartCPUProfile(w io.Writer) cant AlreadyInUse, NoMemory, NotAvailable` | `cant` in place of `error` (SPEC §17.1). `AlreadyInUse` is Go's `"cpu profiling already in use"`; `NoMemory` is what Go has no tag for; `NotAvailable` has the metadata `code` (the error number of the system, or `runtime.ProfileNoTable` and the like) |
| `func WriteHeapProfile(w io.Writer) error` | `func WriteHeapProfile(w io.Writer, t *mem.Tracking) cant NoMemory` | Go reads the profile of its collector, which samples the allocations of the whole program (`runtime.MemProfileRate`); here the memory that is held is what a tracking allocator knows (SPEC §11.4), which the function is given. `NoMemory` is what Go has no tag for. The error of the writer passes through untouched |
| (none) | `func WriteHeapBlocks(w io.Writer, blocks []HeapBlock) cant NoMemory`, `type HeapBlock struct { Size uintptr; Route string }` | the same profile for a list of blocks that a program keeps itself: `varemara test -memprofile` writes what its tests left, test by test, with it; the package `testing` cannot import this one, so the program of the tests passes the blocks (SPEC §25.6) |
| `heap` profile, `alloc_objects`, `alloc_space`, `inuse_objects`, `inuse_space` | `inuse_objects` and `inuse_space` only | a tracking allocator knows what it holds and not what it gave out and took back: there are no allocations "of all time" to count |
| the profile of the heap has the address of each frame, in a mapping, and `runtime.CallersFrames` looks up the names | the stack of a sample is the names of the route, one location and one function for each, and no mapping | the tracker keeps the names of the functions as text (`mem.Leak.Route`), not their addresses; `go tool pprof` says that the main binary is not available, and reads the rest. A name that has "->" in it would be two functions: no function of a program has one |
| `func StopCPUProfile()` | `func StopCPUProfile() cant` | the file is written here, and the writer may fail; Go's panics with `"runtime/pprof: converting profile: ..."` in its goroutine. The error of the writer is passed on untouched. The memory is given back whatever happens. It does nothing when no profile runs |
| a goroutine (`profileWriter`) reads the samples while the profile runs and writes them in the end | the samples are in a buffer of 8 MB, and `StopCPUProfile` writes them | no thread for a profile; a profile of more than about 15 minutes at 100 Hz loses its last samples, and says so (`lostProfileEvent`) |
| `runtime.SetCPUProfileRate`, `runtime.readProfile` | `runtime.ProfileStart`, `ProfileStop`, `ProfileSamples`, `ProfileFree` and `ProfileNote` | the layer of this runtime; they are in `std/runtime/profile_hosted.vare` |
| the frames of a stack are expanded with `runtime.CallersFrames` (inlined functions, symbol names of the table of the program) | the table that the compiler writes (one row for each function) | a Varemara program has no table of PCs and no inlining of its own: the C backend of a release may inline, and then the function is not a frame |
| the file `proto.go`'s mappings are read from `/proc/self/maps` | one mapping, from the first function of the table to the highest address of a sample, with `has_functions` | the functions are known, so the tool does not look for the file of the program |
| `runtime/pprof` imports `compress/gzip` with a `Writer` that is flushed from time to time | the whole message is made in memory and packed with `compress/gzip` once | the message of a profile of minutes is a few hundred KB |

## Left out

| What | Why |
|---|---|
| `Profile`, `NewProfile`, `Lookup`, `Profiles`, `Profile.Add`, `Profile.Count`, `Profile.Name`, `Profile.Remove`, `Profile.WriteTo` | Go's profiles that have a name (`goroutine`, `threadcreate`, `heap`, `allocs`, `block`, `mutex`) look into Go's scheduler and collector, which are not here (SPEC §17.2); a list of stacks that a program keeps itself has no use in a language where the memory is the program's |
| `Do`, `ForLabels`, `Label`, `LabelSet`, `Labels`, `SetGoroutineLabels`, `WithLabels` | labels are kept on a goroutine and passed in a `context.Context`; there are neither |
| `pprof_windows.go`, `proto_darwin.go`, `proto_windows.go`, `vminfo_darwin.go`, `defs_darwin*.go`, `elf.go`, `pe.go`, `pprof_rusage.go`, `protomem.go`, `map.go`, `label.go`, `runtime.go` | other systems; the symbols and mappings of the program of another system; the memory profile of Go's collector (`protomem.go` writes it from the records of its sampler; `heap.vare` writes the memory that a tracking allocator holds, anew); the tables of labels and of stacks that the runtime of Go keeps |
| the tests of `pprof_test.go`, `proto_test.go`, `mprof_test.go`, `protomem_test.go`, `label_test.go`, `runtime_test.go`, `rusage_test.go`, `vminfo_darwin_test.go` | each is about Go's profiles, its runtime or its labels; what asks of a CPU profile that a hot function is the first row is in `testdata/run/43.4-thread-profile` and in `cmd/varemara/cpuprofile_test.go` |

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `fmt.Errorf("cpu profiling already in use")` | the tag `AlreadyInUse` of `StartCPUProfile` | none |
| (none: Go has no memory to run out of) | the tag `NoMemory` of `StartCPUProfile` | none |
| (none: Go's `SetCPUProfileRate` prints "runtime: cannot set cpu profile rate until previous profile has finished" and goes on) | the tag `NotAvailable` of `StartCPUProfile` | `code`: the error number of the system, or `runtime.ProfileBadArg`, `ProfileNoTable`, `ProfileNoSyscall` |
| (none: Go has no memory to run out of) | the tag `NoMemory` of `WriteHeapProfile` and of `WriteHeapBlocks` | none |

`StopCPUProfile` makes no error of its own: the error of the writer passes through it.

## Memory

- `StartCPUProfile(w)` allocates three blocks of `context.allocator` in `runtime.ProfileStart`: the state of the profile, the buffer of the samples (`1<<20` words) and the sorted table of the functions. The runtime keeps the allocator that it took them from, and `StopCPUProfile` gives all three back (`runtime.ProfileFree`) with it, whichever allocator the context has by then. No memory is `NoMemory`: what was made is given back (`TestNoMemory` asks the tracking allocator, and asks that every block of the start can be the one that fails).
- `StopCPUProfile()` allocates the message (a dynamic array), the string table, the map of the stacks, the maps of the locations and of the strings and the lists of locations, functions and the packed integers, from `context.allocator`, and the compressor and its output from the same one, and gives all of them back before it returns. A request that has no memory ends the program (SPEC P12): the function has no `NoMemory` for it.
- The handler allocates nothing.
- `WriteHeapProfile(w, t)` allocates, from `context.allocator`, the leaks of `t` (`Leaks`: one block, the slice and the texts of the routes) and the list of blocks. `WriteHeapBlocks` allocates, before it writes a byte, a copy of the blocks to sort, the list of the steps of all their routes (sorted, to number the functions), the locations of one sample and the message, one block of the size that it can be at most, which the writing does not grow (`TestHeapBound` asks for it). That is four blocks, and the compressor's. A request that has no memory for one of the four is `NoMemory`, and what was made is given back (`TestHeapNoMemory` asks the allocator under it, and asks that every block can be the one that fails, through both functions). The compressor of `compress/gzip` takes its memory when the first byte is written, and no memory there ends the program (SPEC P12), as in `StopCPUProfile`. Everything is given back before the function returns (`TestHeapGivesBack`).

## Outcomes

### Outcomes

| Function | Outcome | Values |
|---|---|---|

### Grows nothing

| Function | Calls | Why |
|---|---|---|
| `StartCPUProfile` | `runtime.ProfileStart` | it starts a timer and a signal handler of the program itself, to look at the program: it reads the program's own state, and a leaf for it would be a part of the profile that it starts (QUESTIONS 751) |
| `StopCPUProfile` | `runtime.ProfileStop` | the same: it stops them and writes the profile to the writer that the program gave |

## SIMD

No function of this package is a loop over bytes or numbers that vectors would speed up. The writer of a varint (protobuf.varint, in proto.vare) writes one number at a time, with a dependence from one byte to the next, and the lists of locations are a few numbers each; the sort of the rows of the table (a heap sort, in the runtime) and the walk of the frames (pointer chasing, one system call for each frame) are not data-parallel. The loops over bytes of the profile are in `compress/gzip` and `compress/flate`, whose `PORT.md` have them.

## Tests

On macOS, Apple's thread sanitizer does not reliably deliver the interrupted registers for SIGPROF. The harness reports this variant as skipped and runs the tests that do not inspect live samples separately under the same sanitizer (question 1297).


The tests are written for the port: Go's tests are about the profiles that Go's runtime keeps (see "Left out"). They run under the tracking allocator, so that a block that `StopCPUProfile` forgets is a failure.

On Android they use the processor twenty times as long (`burnTimes`): the timer sends no more signals than the kernel has ticks, 100 to 300 in a second.

| Test | What it asks |
|---|---|
| `TestWalkReachesTheStart` | at 1000 Hz, the samples in `fib` (which is its own prologue and epilogue) are chains of frames that end in `runtime.rt0`, with the depth of the recursion, and none is lost |
| `TestCallersInOrder` | the frames of `fib`, then those of `down`, then the function that burns, then the test: in that order |
| `TestWideFrames` | a function with a frame of 32 bytes alignment (native only) is a sample whose callers are right |
| `TestThreads` | four threads and the main one: every chain ends in `runtime.threadMain` or `runtime.rt0` |
| `TestStartStopWrites` | the file is gzip, and has the names of the functions, the units and the name of the file of the source |
| `TestAlreadyInUse`, `TestNoMemory`, `TestNotAvailable` | the three tags with their routes; every allocation of the start in turn is the one that fails |
| `TestProfileContent` | the message that the runtime's samples make: the period, the duration and the time, the sum of the counts is the number of the samples, the time of a sample is its count of periods, every location, function and string that is named is there |
| `TestEncode` | samples and functions that are made here: the stacks that are the same are one sample with its count, a frame in no function ends the stack, so does `runtime.rt0`, a sample in no function stays, the lost samples have a function of their own, a profile of no sample is the header |
| `TestLostSamples` | a buffer of 4096 words is full in a fraction of a second: the lost samples are counted and are in the profile, which has as many samples as were taken |
| `TestStopStopsTheTimer` | after `StopCPUProfile` the program goes on with the processor and is not ended by the signal that it has no handler for |
| `TestWriterFails` | a writer that fails ends `StopCPUProfile` with its error, the memory is given back, and the next profile starts |
| `TestHeapTwoPlaces` | a tracker that holds three blocks of 100 bytes from one function and one of 4096 from another, and a block that was freed: two samples with their sizes, the function that asked innermost, the sample types and the period, a function for each location |
| `TestHeapEmpty`, `TestHeapNoRoutes` | no sample for a tracker that holds nothing; one function, `(no route)`, for the blocks of a tracker without routes |
| `TestHeapGroups` | the blocks of one route are one sample with their count and bytes; a function that several routes have is one; the order of the blocks does not matter and the caller's slice is not changed; every message stays inside the bound it was given |
| `TestHeapBound` | routes of 1 to 40 steps with names from 1 to 1,500 bytes and sizes of 2^33 and up: the message is in the block that was made for it, which never grew |
| `TestHeapNoMemory`, `TestHeapReadFails`, `TestHeapGivesBack`, `TestHeapWriterFails` | every block of the profile in turn is the one that fails: `NoMemory`, nothing written, nothing left; the tracking allocator under it holds no block afterwards, also when the writer fails |

`std/runtime/profile_hosted_amd64_test.vare` has the walk in every state that a function can be in when the signal comes, without a signal: before `push rbp`, after it, with the frame, at `leave`, `pop rbp` and `ret`, with `endbr64`, in a wide frame (before `and`, after it with `r11`, kept, at `pop rbp`), in the middle of a chain, in code with no frame, and the cases that end the walk. `profile_sys_linux_riscv64_test.vare` does the same with every instruction of three functions for RISC-V. `testdata/run/43.4-thread-profile` is run with the thread sanitizer.
