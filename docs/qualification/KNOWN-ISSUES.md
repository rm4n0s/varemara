# Known issues

The mistakes of the compiler, the runtime and the library that made a program do something else than the specification says, or that refused a program which it allows (SPEC §22.14). Read the open ones before you rely on a build, and the fixed ones when you stay on an older version.

**What is in the list.** Every such mistake that a published version since 0.1.0 had. The list was made from the logs of the work (`docs/IMPLEMENTED.md`, `docs/QUESTIONS.md`, `docs/STD_AUDIT.md`, the messages of the commits) and is as complete as they are. What was found and fixed before a version was published is not in it, and neither are:

- mistakes of the tools that read a program and do not build it (`vet`, `cant`, `grows`, `routes`, `doc`, `fmt`, `lsp`), and of the tests;
- decisions that changed, such as the assignment to a nil map that is a parameter: [`RELEASES.md`](../RELEASES.md) has them under "What changes";
- what costs time or memory and nothing else.

**How to read an entry.** `State:` is `open` or `fixed in <version>`. `Test:` is the test program or the package that finds the mistake now. `Versions:` are those that had it: *run* means that a program which shows the mistake was built with the compilers of the first and the last version named, *read* that the versions follow from the commits that brought the mistake and took it away. A version that is not published yet is named by the number that the plan has for it.

A step that fixes such a mistake adds its entry (rule 12 of [`IMPLEMENTATION.md`](../IMPLEMENTATION.md), "Finishing a step"). `docs/known_issues_test.go` reads the list, and `TestSmith` leaves out the random programs that an open entry names.

## Fixed: a right program did not build, known for long

### KI-1: A type that contains itself through a pointer, and through no struct with a name, did not build
State: fixed in 0.13.0
Test: testdata/run/33.R-pointer-to-itself
Versions: 0.1.0 to 0.12.2 (run for `type Loop *Loop`, 0.1.0, 0.11.0 and the version before the fix; read for the others)

`type Loop *Loop` with `var a, b Loop; a = &b` was right with the native backend, and through C the C compiler refused it: `assignment to 'void **' from incompatible pointer type 'void ***'`. The compiler ended with a panic of its own (`interface conversion: lower.Type is nil`) or a stack overflow, with both backends, for more of such a type: `**a == b`, a field read through `type P *struct{ next P }` or `type P *Node`, and an array that a struct holds which the array points to (`type Slots [2]*Holder` with `type Holder struct{ slots Slots }`). No wrong program is known. (QUESTIONS 344)

### KI-2: A constraint with a method that names an instance of what it constrains was refused
State: fixed in 0.13.0
Test: testdata/run/33.R-constraint-names-itself
Versions: 0.1.0 to 0.12.2 (run)

`type Linker interface { Link(next *Chain[*Node]) }` with `type Chain[T Linker] struct` was the diagnostic `*Node does not satisfy Linker (*Node missing in Linker)`, with both backends, where Go takes it. No wrong program was made. In an older version, give the method a parameter whose type is no instance, such as an interface. (QUESTIONS 42)

## Open

None is known.

## Fixed: a program did something else

### KI-3: A method of a map type, called through an interface, got a wrong map
State: fixed in 0.3.0
Test: testdata/run/19.10-map-methods
Versions: 0.1.0 to 0.2.0 (run)

The function behind the interface read the value behind the pointer also for a map, which is that pointer itself. The program read other memory and mostly crashed, with both backends.

### KI-4: `encoding/json` kept a negative zero with `omitzero`, and chose the wrong method or error
State: fixed in 0.3.0
Test: std/encoding/json
Versions: 0.1.0 to 0.2.0 (run for the first, read for the others)

A field with `omitzero` that is -0 was written as `-0`. A field of the type `encoding.TextMarshaler` was written with the method `MarshalJSON` of its value, where Go calls `MarshalText`. The error of an object whose key does not fit the type of the map was that of the key, also when its value was wrong too and came first in Go. (`TestOmitZeroNegativeZero`, `TestTextMarshalerField`, `TestBadMapKeyValue`)

### KI-5: `destiny` took -0 and 0 for two values
State: fixed in 0.3.0
Test: testdata/vtest/10.6-ask
Versions: 0.1.0 to 0.2.0 (read)

`Where` and `Sequels` compared them as one number that they are not, and `Load` read -0 as the integer 0.

### KI-6: `os.ReadFile` of an empty file kept a block
State: fixed in 0.3.0
Test: std/io/fs
Versions: 0.1.0 to 0.2.0 (read)

The result had no elements and a block behind it, which a caller need not free (SPEC §17.1): a leak for each empty file. (`TestReadEmptyFile`)

### KI-7: Whoever chooses the keys of a map could make it slow
State: fixed in 0.3.2
Test: testdata/run/21.13-map-seed
Versions: 0.1.0 to 0.3.1 (read)

The hash of a key had no seed, so keys from outside, such as the headers of a request, could be chosen so that all of them meet in one place. A program takes a seed from the system when it starts, as one of Go does. A freestanding program has a fixed one still.

### KI-8: An error that was converted, or taken out of an interface, was freed twice
State: fixed in 0.5.0
Test: testdata/run/23.1-lent
Versions: 0.1.0 to 0.4.0 (run)

After `error(err)`, `any(err)` and `err, ok := v.(error)` two variables held one error, and both freed it: a use of freed memory. A program that would make a second holder is a diagnostic now. (QUESTIONS 190)

### KI-9: `fmt`, `encoding/json` and `encoding/binary` read the fields of a packed struct at addresses that C does not allow
State: fixed in 0.5.1
Test: testdata/run/5.7-packed-walk
Versions: 0.1.0 to 0.5.0 (run)

Through C this is undefined behaviour. On x86-64 the result was right in every run that was seen; `-sanitize` ended the program.

### KI-10: A `range` with `=` did not store like an assignment
State: fixed in 0.6.1
Test: testdata/run/53.2-range-assign
Versions: 0.1.0 to 0.6.0 (run)

`for k, m[x] = range y` stored nothing into the map, `for _, a = range ints` into an `any` crashed natively and did not build through C, and `for i, a[i] = range x` stored into the element of the new `i`, where Go takes the one of before. `for _, err = range errs` and `e, ok := m[k]` of a map of errors left two holders of one error, which was freed twice (`testdata/run/53.2-map-error-pair`); the first is a diagnostic now.

### KI-11: A variable of a package that took an error from a place shared it
State: fixed in 0.6.1
Test: testdata/run/53.1-package-move
Versions: 0.1.0 to 0.6.0 (run)

`var last error = byName["a"]`, and the same from a field or an element, left the error in its place too. Freeing both was a use of freed memory.

### KI-12: A long comment of a file made a broken zip archive
State: fixed in 0.6.1
Test: std/archive/zip
Versions: 0.3.0 to 0.6.0 (read)

`CreateHeader` and `CreateRaw` wrote a comment of more than 65535 bytes whole, and its length cut to 16 bits. They fail with `CommentTooLong` now.

### KI-13: `Close` of a file of `os.DirFS` or `http.Dir` could put freed memory into its error
State: fixed in 0.6.2
Test: std/os
Versions: 0.3.0 to 0.6.1, `http.Dir` from 0.4.0 (read)

The name of the file was freed before the file was closed, and an error of the closing copied it. (`TestDirFSCloseNamesTheFile`)

### KI-14: A function of `time.AfterFunc` had the tree and the cancel token of another caller
State: fixed in 0.6.2
Test: testdata/run/26.3-afterfunc-fate
Versions: 0.1.0 to 0.6.1 (read; 0.6.1 run)

It got those of whoever made the first timer of the program, which could be freed by then.

### KI-15: A recording from outside could forge a leaf, stop the reader or crash it
State: fixed in 0.6.2
Test: testdata/vtest/26.8-ticks
Versions: 0.1.0 to 0.6.1 (read)

`destiny.Load` of a tape with a large `Repeat` did not end, and a negative tick crashed `Takes`. A string that starts with the mark of a value was written into a line as it was (`testdata/vtest/26.8-raw`), and the reader took the escape `\'`, which JSON does not have, so a line could hold what the Go package does not read. A leaf with the last tick made the tree unreadable for good.

### KI-16: The text of an interface type with a method that is not exported lacked the package
State: fixed in 0.7.0
Test: testdata/run/40.R-unexported-interface-name
Versions: 0.1.0 to 0.6.5 (run)

`%T` and the message of a failed assertion said `interface { hidden() int }` where Go says `interface { main.hidden() int }`.

### KI-17: The HTTP/2 client gave the body of a request back while a thread still read it
State: fixed in 0.8.12
Test: std/net/http/internal/http2
Versions: 0.8.0 to 0.8.11 (read)

When a request failed or was given up, or its answer was closed early, the caller got the request back while a thread could still be in a `Read` of its body. A program that then freed the body, as a server does that hands the body of its own request on, used freed memory or hung. HTTP/1 was right. (`TestTransportLeavesRequestBody`)

### KI-18: The HTTP/2 client recorded on a tree that could be freed
State: fixed in 0.8.13
Test: std/net/http
Versions: 0.8.0 to 0.8.12 (read)

The thread that reads a connection, and those that write its PING and GOAWAY, recorded on the tree of the request that had dialed it. A program without a tree (`context.fate`) was not touched. (`TestConnectionOutlivesTheTree`)

### KI-19: `Server.Free` raced with a server that was starting
State: fixed in 0.8.13
Test: std/net/http
Versions: 0.8.0 to 0.8.12 (read)

`Serve` and `ServeTLS` read the error of the configuration of HTTP/2 without the lock that `Free` takes. (`TestSetupHTTP2WhileFreed`)

### KI-20: `net.Dial` did not use a `DefaultResolver` that the program had replaced
State: fixed in 0.8.13
Test: std/net
Versions: 0.3.1 to 0.8.12 (read)

`net.Dial` and a `Dialer` without a resolver asked the resolver that the program had started with. (`TestWholeOfSocketsByName`)

### KI-21: Deeply nested JSON overflowed the stack in a build with the sanitizer and the history of memory
State: fixed in 0.8.13
Test: std/encoding/json
Versions: 0.8.1 to 0.8.12 (read)

`varemara test -sanitize -mem-history N` of a program that decodes 9999 nested values, which Go and every other build take, ended with a stack overflow. (`TestDeepValues`)

### KI-22: A slice of a constant string was not checked
State: fixed in 0.11.0
Test: testdata/run/29.5-panic-constant-string
Versions: 0.1.0 to 0.10.0 (run)

`"hello"[low:high]` with a variable `high` above 5 read the memory behind the string, with both backends, and there was no panic. A constant with a name is one too. The slice of a string in a variable was always checked.

### KI-23: The native backend took a wrong place two gigabytes behind the start of a variable
State: fixed in 0.12.0
Test: testdata/run/29.5-far
Versions: 0.1.1 to 0.11.1 (run up to 0.11.0)

The distance of a field or a constant index had 32 bits with a sign. The program read and wrote other memory, or crashed. The C backend was right. A function with more than a gigabyte of variables, whose frame had the same limit, is an error of the native backend now.

### KI-24: The size of a type that is larger than the address space wrapped around
State: fixed in 0.12.0
Test: testdata/run/30.8-type-size
Versions: 0.1.0 to 0.11.1, natively from 0.1.1 (run up to 0.11.0)

`new` of a struct with a `[1 << 62]int` gave a block that was too small and said that it went well, and an assignment to a field behind the array wrote into memory that the program never got. Through C the C compiler refused most of these programs. A type of more than 2^50 bytes is a diagnostic now, as in Go. (also a program that must not compile, `testdata/errors/30.8-type-size.vare`)

### KI-25: The cache gave out a program that a changed `vare.mod` no longer describes
State: fixed in 0.12.2
Test: cmd/varemara
Versions: 0.9.0 to 0.12.1 (read)

When a module that a line `replace` takes from a directory asked for another version of a third module, `build`, `run` and `test` gave out the program of before. *In a version that has it,* build with `-no-cache` after such a change. A build with `-checked` never uses the cache. (`TestModulesChangedRequire`)

### KI-26: A build that failed left a damaged program, or none
State: fixed in 0.13.0
Test: internal/e2e
Versions: 0.1.0 to 0.12.2 (run up to 0.11.0 for the C compiler, read for the others)

A C compiler that failed or was killed, a full disk and a signal could leave a half-written file under the name of the program, or take the program of the build before away. A C compiler that wrote nothing and said that it went well was believed: the build ended with 0, and the old program stood there. *In a version that has it,* look at the exit code of the build before the program is used. (`TestAnomalies`)

## Fixed: a right program was refused

### KI-27: A route through a method that is used as a value was refused
State: fixed in 0.1.2
Test: testdata/run/14.6-interface-value
Versions: 0.1.0 to 0.1.1 (run)

`call(r.Read)`, with the type behind the interface `r` declared in the same package or a later one, gave `route: call never calls File.Read`.

### KI-28: gcc refused a comparison of an address with nil
State: fixed in 0.5.1
Test: testdata/run/3.5-address-nil
Versions: 0.1.0 to 0.5.0 (run)

`&x != nil` did not build with gcc: its warning is an error.

### KI-29: A type argument that is an interface was refused when the call wrote it
State: fixed in 0.7.0
Test: testdata/errors
Versions: 0.1.0 to 0.6.5 (run)

`same[any](x, x)` of `func same[T, V any](want T, v V)` was `type A of x does not match any, which T of same is already`. (`40.4-explicit-type-argument.vare` there, and the ported tests of `std/reflect`)

### KI-30: clang refused an argument that is a literal without a size
State: fixed in 0.11.1
Test: testdata/run/28.5-empty-literal
Versions: 0.1.0 to 0.11.0 (run)

`f([0]int32{})` did not build with clang: `variable 'lit' is uninitialized when used here`.

### KI-31: gcc refused programs whose numbers it knows
State: fixed in 0.11.1
Test: testdata/run/29.6-warnings
Versions: 0.1.0 to 0.11.0 (run)

A calculation that wraps around and that gcc works out itself, and a comparison with the turned bits of a number without a sign, are warnings of gcc, and so were errors. The warnings are off now.

## Fixed in the macOS playground

### KI-32: A playground program on macOS could exceed its memory allowance
State: fixed in 0.18.0
Test: tools/play
Versions: 0.17.1 (read)

The playground added the allowance to the size of the shell that started the program. Mappings that disappeared on exec could leave enough room for a 128 MiB allocation with a 64 MiB allowance. `TestLargeShell` reproduces the difference and `TestMemoryAllowance` checks both sides of the limit. The program now sets the limit from its own initial mappings.

## Fixed in the HTTP/2 client

### KI-33: A complete response could be discarded when the HTTP/2 client ran out of threads
State: fixed in 0.18.0
Test: std/net/http/internal/http2
Versions: 0.8.0 to 0.17.1 (read)

When the server finished a response and stopped an upload with `RST_STREAM(NO_ERROR)`, closing the upload could use the last thread before the client started the request writer. The client returned a stream error and discarded the response. `TestResponseBeforeRequestThread` forces this order and checks that the caller receives the response without reading the upload.

## Fixed in assembly source translation

### KI-34: Exported assembly lost all but the first global on a line
State: fixed in 0.23.0
Test: internal/asm
Versions: 0.20.0-alpha.1 to 0.22.0-alpha.1 (read)

An assembly file with several labels on one `.global` line could leave references to the later labels unresolved when building the exported project. `TestToolSource` checks all names on that line, including their Mach-O prefixes. It also checks the section names and far jumps needed for freestanding objects in the new driver.

## Fixed in per-source C builds

### KI-35: Clang rejected a private global that was only written
State: fixed in 0.23.0
Test: internal/cgen
Versions: 0.21.0-alpha.1 to 0.23.0-alpha.1 (run with Clang 23)

An ordinary C build of even `testdata/run/3.4-hello` could fail when the program initialized the runtime page size but never used it. Clang diagnosed the file-local variable as set but unused. `TestProjectWriteOnlyGlobals` checks how the writer distinguishes stores from reads and address uses. `testdata/run/71-write-only` checks that the expressions supplying the values still run.

### KI-36: C builds of tests with CPU profiling could fail
State: fixed in 0.23.0
Test: internal/cgen
Versions: 0.23.0-alpha.1 (read)

A generated test driver could use a shared callback before its declaration. GCC and Clang rejected the calls that set up CPU profiling. `TestSupportPrototype` checks the declaration in ordinary and strict C. The command tests build and run the profiled tests in `testdata/vtest/43.4-cpuprofile`.

### KI-37: C builds could fail on pointer offsets and empty values
State: fixed in 0.23.0
Test: internal/cgen
Versions: 0.23.0-alpha.1 (read)

A generic slice operation could advance a pointer with only a forward declaration of the element type. A store of an empty value could also leave a private global unused when the writer omitted the store. `TestPointerArithmeticHeader` and `TestEmptyGlobalStore` check both cases. The run fixtures include `11.7-repeat-overflow`, `11.7-concat-large` and `28.4-types`.

### KI-38: Stack reports could reject data-only WebAssembly objects or omit C flags
State: fixed in 0.23.0
Test: internal/build
Versions: 0.23.0-alpha.1 (read)

Clang can omit a stack report for a translation unit with no code. The driver recognized this for ELF and Mach-O objects only. It also reported the link flags without the options used to measure frames. `TestWasmStackObject` checks the distinction between data and code, including truncated inputs. The command tests exercise GCC, Clang and WASI.

### KI-39: WASI directory reads could skip entries after removals
State: fixed in 0.23.0
Test: std/os
Versions: 0.23.0-alpha.1 and 0.23.0-alpha.2 (read)

A WASI host can number entries by their position in its current directory listing. Removing an entry then moves later entries to different positions. A counted read could resume too far into the listing and miss files. `TestReadDirWhileRemoving` reads and removes 700 entries and checks that rewinding sees a new entry.

### KI-40: A release build for Windows could report clobbered local values
State: fixed in 0.23.0
Test: internal/build
Versions: 0.23.0-alpha.1 and 0.23.0-alpha.2 (read)

MinGW GCC rejected the generated C when a function computed local values in a loop and used them after a call to `runtime.JumpSave`. The C backend marks the scalar locals that it accesses directly as volatile in such a function. `TestWindowsJump` builds the optimized regression and the Windows layer suite runs it under Wine.

### KI-41: Windows C builds emitted custom assembly sections with ELF syntax
State: fixed in 0.23.0
Test: internal/e2e
Versions: 0.23.0-alpha.1 and 0.23.0-alpha.2 (read)

MinGW and Clang rejected a custom section with the ELF flags and type suffix. Windows C builds now emit COFF section directives. `TestWindows` assembles and runs the fixture with both toolchains.

### KI-42: A Windows static library built with Clang could make an executable unloadable
State: fixed in 0.23.0
Test: internal/e2e
Versions: 0.23.0-alpha.1 and 0.23.0-alpha.2 (read)

The per-source C driver passed `-fno-addrsig` at link time. Clang still put LLVM's address-significance table in each object, and the MinGW linker copied it from the static archive into the executable below its image base. The C compile flags now carry the option. `TestLibrariesWindows` links and runs programs with the plain and optimized archives under Wine.

### KI-43: macOS C builds rejected custom assembly sections
State: fixed in 0.23.0
Test: internal/asm
Versions: 0.23.0-alpha.1 and 0.23.0-alpha.2 (read)

The C backend rejected every explicit assembly section on macOS. It now writes Apple assembler directives that place code, initialized data and zero-filled storage in the corresponding Mach-O sections. `TestToolSource` checks both processors. `TestMachSectionName` checks the 16-byte name limit. The program in `30.10-asm-sections` reads and writes the sections on amd64.

### KI-44: Rewinding an open directory on Windows could miss new entries
State: fixed in 0.23.0
Test: std/os
Versions: 0.16.2 to 0.23.0-alpha.2 (read)

Under Wine the system could reuse the original list of names on a restart. After removing the old entries and creating a new file, reading after a seek to the start returned an empty list. The runtime now starts a fresh enumeration of the same directory. TestReadDirWhileRemoving and TestReadDirRewind cover this case.

### KI-45: A concrete map hash could introduce an unrelated safety profile cycle

State: fixed in 0.25.0-alpha.11
Test: internal/build
Versions: 0.25.0-alpha.1 through 0.25.0-alpha.10

`TestCheckLibrary` covers the regression. HashValue enabled hash dispatch for all boxed values, even when its argument
had a concrete type. That could add a call cycle through a boxed type whose
hash was never needed. The compiler now requests the concrete hash and adds
dynamic dispatch targets only when the key contains an interface value.

### KI-46: The core runtime profile included the Unix account service

State: fixed in 0.25.0-alpha.12
Test: internal/e2e
Versions: 0.25.0-alpha.1 through 0.25.0-alpha.11

`TestProfileOfTheRuntime` covers the regression. The runtime declared the system account lookup even for programs without
os/user. The libc call can use external account providers whose stack use
is unknown to the compiler. The lookup and its ABI definitions now
belong to os/user. The core runtime profile check and account tests both
run with their original expectations.

### KI-47: A cancelled queued job could wait for an occupied worker

State: fixed in 0.29.0
Test: std/io/async
Versions: 0.28.0-alpha.20270102045739

A job with a cleanup callback could be removed from the queue and then
queued again for cleanup even when it had never started. If the busy
worker needed that cancellation to finish, both waited indefinitely.
`TestPoolCancelBeforeStart` holds the worker while checking cancellation.
Only jobs that started can have a worker result to discard.
