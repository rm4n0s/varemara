# Answers to the questions

`docs/QUESTIONS.md` has every question that the work met, each with the choice that was made meanwhile. This file is the other half: what the owner answered, and what still waits for an answer. A number here is the number of the entry there.

Parts 1 and 2 cover entries 1 to 163 as they stood on 2026-12-12 (commit `11f56d6`). [Apple decisions](#apple-decisions) records later answers for macOS and iOS.

## How to read it, and how to answer

- **Part 1** is short: what only the owner can do (T), the decisions that I ask for (D), and small changes that I recommend (S). Each has a line **Answer:**.
- **Part 2** has every entry in one row: what is in force, the other way, and its state. Most rows say "stands": the choice is a P decision of the spec, and it stays unless the owner changes it (CLAUDE.md). Nothing has to be written there. To change one, write in its last column, or say the number in a message.
- An answer that changes a choice becomes a fix step (rule 9 of `docs/IMPLEMENTATION.md`), and the spec changes on the same branch.

The recommendations are mine (the assistant's). Where one differs from what I chose when the entry was written, it says so.

---

# Part 1: what waits for the owner

## T. Only the owner can do these

| | Entry | What | State on 2026-12-12 |
|---|---|---|---|
| T1 | 4 | `sudo dnf install libubsan`, so that gcc reports a finding of `-fsanitize=undefined` with a message. Without it gcc still checks everything, and a finding is an illegal instruction with no text | not installed (`rpm -q libubsan`) |
| T2 | 114 | `sudo dnf install lld`, for the linker `wasm-ld` of WebAssembly | not installed; needed from M46 on |
| T3 | 94 | `z3` for step 29.5; a second Go toolchain for step 32.5; a key for releases that is yours (`ssh-keygen -t ed25519`, the public half as a line of `docs/release/allowed_signers`) | `z3` 5.3.2 is installed now, so the row of entry 94 is out of date; Go 1.27.0 is installed; the key is needed before step 32.4 |
| T4 | 110 | For Android: a phone in `adb devices` (USB debugging on), Gradle or Android Studio for the example app (step 35.5), the files of an arm64 Linux for `linux/arm64` through C (step 34.3). For the Mac: Xcode with a simulator, Go, Rosetta, your Apple ID as a team | the NDK is there; `adb devices` listed nothing when entry 110 was written; the Mac is needed from step 50.1 on |
| T5 | 163 | Three sets of test vectors state no licence in their files (`pss-vect.txt`, the vectors of c2sp.org/det-keygen, the selection of `sign.input`). Somebody who reads their sources copies the terms to `third_party/`, or the three files and their four tests go | **answered 2026-12-12.** The sources were read. (1) det-keygen has a licence: the README of github.com/C2SP/C2SP puts all code and data of the repository under the BSD 1-Clause License. The owner: it gets its notice. Done on the branch `fix/det-keygen-licence` (F5). (2) `pss-vect.txt`: no notice and no terms in the file or the readme beside it. (3) `sign.input`: ed25519.cr.yp.to could not be read. The owner: both stay as they are, and `NOTICE` goes on saying that no licence is stated |
| T6 | 113, 116 | Lines for `CLAUDE.md`, which is yours: steps 42.8 and 42.12 will write them to `docs/QUESTIONS.md` for you to add | nothing to do before M42 |

- **Answer:** T5 is answered (its row). T1 to T4 are the owner's to do, each when its row says it is needed; T6 is nothing to do yet.

## D. Decisions that I ask for

They are in the order of what they cost when they are made late.

### D1. The order of the rest of the plan (entries 107, 109, 115)

The plan after M25 is: M26 (the library on the tree), M27 to M33 (the evidence), M34 to M36 (targets, Android, arm64), M37 to M40 (the additions to the language), M41 (more of the library), M42 to M45 (the tools), M46 to M49 (WebAssembly, RISC-V (retired in M92), Windows), M50 to M52 (on a Mac).

1. **As it is.**
2. **The language and the tools first** (recommended): M26, M37 to M45, then M27 to M36, then M46 to M52. The steps do not change; what a moved step needs from one that now stands behind it (step 34.2, the tags of a build, is the one I know of) is looked at when the plan is reordered.
3. **Android first too:** M34 and M35 before everything else after M26.

Why the second: a formatter, a language server and dependencies are what somebody misses on the first day with the language (entry 115). And the evidence is built on the lowered form: the validator of M30 and the checked mode of M29 would have to learn complex numbers, reflection and the 32-bit word of step 46.1 after they are finished, where they could be built once on the language as it will be.

- **Answer (the owner, 2026-12-12):** the second: the language and the tools first. M26, then M37 to M45, then M27 to M36, then M46 to M52.

### D2. An assignment to an entry of a nil map that is a parameter (entries 16, 58)

Today `func add(m map[string]int) { m["a"] = 1 }` with a nil argument makes a map that only `add` has: the caller's map stays nil, and the new map leaks. Go panics there. `maps.Copy` already needed a check of its own because of it (entry 58).

1. **A panic for a parameter, as in Go** (recommended); a variable of the function or of a package and a field keep making the map.
2. As it is.

Why: the program is wrong in both cases, and a panic says so where the silent map hides it twice (the data is gone, and the memory too).

- **Answer (the owner, 2026-12-12):** a panic for a parameter, as in Go.

### D3. A method that cannot fail satisfies a method of an interface that can (entry 61)

`bytes.Buffer.Write` never fails. To be an `io.Writer` it has a bare `cant`, so every call is `_, _ = b.Write(p)` or `try b.Write(p)`. The same holds for `strings.Builder`, the hashes and every writer to memory.

1. **Allow it** (recommended): the compiler writes the small function between the two. `Buffer.Write` loses its `cant`, and a program writes `b.Write(p)` as in Go.
2. As it is.

Why: it is sound (a method that never fails does everything that one which may fail promises), it is a change of SPEC §6 and of the checker and the Itabs only, and entry 61 called it "the change that would make the most code look like Go's". It gets more expensive with every package that is ported with a bare `cant`.

- **Answer (the owner, 2026-12-12):** allow it.

### D4. A result beside an error (entries 59, 60, 64, 69, 90, 143, 147)

Go returns a value and an error together in many places: `Read` with its last bytes and `EOF`, `Copy` with `written`, `ParseInt` with the nearest number, `csv.Read` with the record, `ParseQuery` with the right parameters. A function here returns its results or fails (SPEC §9.1). The library's rule became: the bytes first and the failure at the next call, and a count as metadata of the error.

1. **Keep the rule, and close the one hole** (recommended): `os.File.Write` and `WriteAt` put `written` on their errors (entry 147), as the connections of `net` do.
2. A rule of the language that a function returns its results and fails (`return x, fail Range(...)`). Go's tests of `io`, `bufio` and `strconv` could then be ported line for line.

Why the first: §9.1 is what makes an error impossible to overlook, and the second way brings back the call whose result is used while its error is dropped. The library has lived with the rule through 21 milestones. Entry 147 is the one place where it loses something that a program needs: a write that stops in the middle is sent twice by a program that tries again.

- **Answer (the owner, 2026-12-12):** the first, after seeing examples: the rule stays (the bytes first, the failure at the next call), and `os.File.Write` and `WriteAt` put `written` on their errors.

### D5. Small values inside an interface (entry 11)

A value that is no pointer goes into an interface as a copy in a hidden variable of the function (P29). A function cannot return such an interface (a diagnostic), and a loop that fills a list of interfaces fills it with one value (documented, not reported). In entry 11 I recommended to keep a value of at most one word in the interface itself.

1. **Leave P29 as it is** (recommended now).
2. Values of one word inside the interface.

Why I changed my mind: the rule would then depend on the size of the value (`return Unit(7)` works, `return Rect{2, 2}` does not), which is harder to explain than a rule without an exception. And since M10 and M11, `fmt`, `encoding/json` and `destiny` read what an interface holds through a pointer.

- **Answer (the owner, 2026-12-12):** as recommended: P29 stays as it is.

### D6. Test files of another package (entries 34, 39, 56, 57)

A test file is a part of its package. So a package that `testing` imports cannot have tests, a package with `//vare:nostep` (`thread`, `destiny`) has its tests under `testdata/vtest`, a test cannot use a package that imports the package under test, and Go's tests that are `package x_test` were renamed inside. The question came back four times on `main` and once more in M22. No step of the plan has it.

1. **Add `package x_test`, as Go has it** (recommended), as a step of M37 to M40.
2. As it is.

- **Answer (the owner, 2026-12-12):** as recommended: `package x_test` is added, as a step of M37.

### D7. The function of `filepath.WalkDir` (entry 66)

The plan gave it two parameters and a bool. An error of the walk itself (a directory that cannot be read) then ends the whole walk; Go hands the error to the function, which decides. Three of Go's tests are about that and were ported to "the walk fails".

1. **Go's three parameters** (recommended): `func(path string, d os.DirEntry, err error) bool cant`, the error lent to the function. A fix step that changes the two types, the two walks and seven tests, and takes Go's tests as they are.
2. As it is.

Why: a program that walks a tree with one directory that it may not read (a backup, a search) cannot do its work today, and CLAUDE.md says to port Go's behaviour.

- **Answer (the owner, 2026-12-12):** as recommended: Go's three parameters.

### D8. The evidence of M27 to M33 (entries 95 to 106, 108)

These are the choices of the plan that you have not confirmed. Each stands as a P decision; a word per row is enough, or "all as chosen".

**Answer (the owner, 2026-12-12):** all as chosen.

| Entry | What I chose | The other option | Answer |
|---|---|---|---|
| 95 | the flag is `-checked`; the spec says once that it is what your goal calls the qualified mode | `-qualified`, your word | as chosen |
| 96 | a rule's identifier is a hidden mark in the spec, `<!--VR-0412-->`, a number without a meaning | a visible `[VR-0412]`; the section in the number | as chosen |
| 97 | a rule without a test fails the check unless `open.tsv` lists it with a reason; the list can only get shorter | no list | as chosen |
| 98 | `-cover`, `-covermode statement\|decision\|mcdc`; counters in the lowered form; at most six conditions in a measured decision | one flag with a value; a higher limit | as chosen |
| 99 | the floors: 90% of statements for the core of the compiler, 90% of mutants of a backend, every decision of the runtime, and for the library what Go's tests give | other numbers | as chosen |
| 100 | the checked mode has no vectors and no cache, and the lowered form goes through a file | vectors in the mode: several steps more | as chosen |
| 101 | the validator `varecheck` compares terms and proves nothing; it imports nothing of the compiler and uses `rm4n0s/errors` | a solver; the standard library alone | as chosen |
| 102 | ten rules of the safety profile (two are yours, eight mine); a ported package that breaks one is listed, not rewritten | name the packages that should be rewritten | as chosen |
| 103 | the stack through C from `-fstack-usage` along our call graph; `-flow` in a JSON format of our own; no time is worked out | the format of a certain timing tool | as chosen |
| 104 | a function of Varemara with `//vare:panic` takes the place of `vr_os_panic`. **This breaks freestanding programs of 0.2** | keep `vr_os_panic`, or both | as chosen |
| 105 | releases signed with `ssh-keygen -Y sign` and your key; the tags of steps are not signed | `gpg`, `minisign`, Sigstore; you make the tag of each release yourself, signed | as chosen |
| 106 | M33 (bad conditions, `KNOWN-ISSUES.md`, a manual, one script) and a test that reads the documents for claims: both were not asked for | take M33 out | as chosen |
| 108 | `-strict-c` with twelve rules in our own words, each with a check of ours | a rule more or less | as chosen |

### D9. Other systems (entries 109, 111, 114)

**Answer (the owner, 2026-12-12):** all as chosen.

| Entry | What I chose | The other option | Answer |
|---|---|---|---|
| 109 | through C first, then natively: a native backend for arm64, and on the Mac executables that the compiler writes and signs itself. A phone gets a library with a header (`-lib`), and its screen is Kotlin or Swift | through C only: 13 of the 33 steps go | as chosen |
| 111 | the oldest systems are Android 9, macOS 12, iOS 15; no Android of 32 bits; a Mac with an Intel processor through C only; `-lib static\|shared`; the layer `_linux` is renamed `_sys` | each is one row of entry 111 | as chosen |
| 114 | RISC-V retired by O66. Windows through MinGW and then natively, tested with Wine; WebAssembly through C only, with 32 bits and without threads | a Windows machine, if you get one | as chosen |

### D10. The additions to the language and the tools (entries 112, 113, 116)

**Answer (the owner, 2026-12-12):** all as chosen.

| Entry | What I chose | The other option | Answer |
|---|---|---|---|
| 112 | Go's `reflect` without making types and functions (P53); `recover`, `goto`, checked enums and iterators are not added | reading only; all of `reflect` | as chosen |
| 113 | the nine tools as the table of entry 113 has them: `fmt` without settings, `vet` with ten checks, DWARF on for `build` only, git repositories as dependencies, no public playground | each is one row of entry 113 | as chosen |
| 116 | the front end is ported to Varemara (`vare/token` to `vare/routes`) and the tools are written over it. **From M42 on there are two front ends**, and every change of the language is made in both | thin tools that ask the Go compiler for everything | as chosen |

### D11. Events of the tree in the library (entry 119)

Three things that entry 119 left for you to say. Today: a failure leaves no leaf (it is an error with its route); a write to the standard output is an event, as every write to a file; the tools record only in a test.

1. Should a failure leave a leaf too? It is a change of the language. I recommend no.
2. Should a write to the standard output not be an event? I recommend to leave it one: `Without` cuts it.
3. Should a tool write its recording to a file when a variable of the environment asks for it, so that a user can send one with a report of a mistake? I recommend yes; it is one task of a step of M42.

- **Answer (the owner, 2026-12-12):** as recommended: a failure leaves no leaf; a write to the standard output stays an event; a tool writes its recording to a file when a variable of the environment asks for it.

### D12. What is left of section 19 (entry 1)

Your "yes" to section 19 was taken as `err.Full()` and `//vare:include`. Later decisions took most of the rest into the plan (the other backends, debug information, `init`, embedding, HTTP/2, `encoding/xml`) and left `recover` and `goto` out. Four things of that list are still open in SPEC §19 with no step: a way to lock the architecture (a test that fails when the tree of `varemara cant F` changes); a pass-through function that lists the functions whose errors it passes on; typed metadata for each tag; a pool of threads in the library.

- Do you want any of the four planned? I recommend the first (it is small, `varemara cant` already prints the tree) and the pool of threads (entry 137 has one thread for each blocked call until there is one); the other two are designs with more than one reasonable answer and need your examples first.

- **Answer (the owner, 2026-12-12):** as recommended: a way to lock the tree of `varemara cant`, and a pool of threads, are planned. A pass-through list and typed metadata stay open in SPEC §19.

### D13. The file `skip-native` (entry 83)

No test program has one any more. The plan says that the mechanism goes only when you agree.

- I recommend to keep it: entry 118 adds `skip-targets` and `skip-wasm` beside it, and a new target will need it for a while.

- **Answer (the owner, 2026-12-12):** as recommended: the mechanism stays.

## S. Small changes that I recommend

None of them changes a design. Each is a fix step of an hour or two; a "yes" or "no" is enough.

**Answer (the owner, 2026-12-12):** yes to all of them.

| | Entry | The change | Why | Answer |
|---|---|---|---|---|
| S1 | 147 | `written` on the errors of `os.File.Write` and `WriteAt` | it is the first option of D4 | **yes** (the owner, 2026-12-12, with D4) |
| S2 | 122 | Do not put the tests of the library into the compiler. `std/embed.go` embeds all of `std`: of its 15 MB today, 5.3 MB are test files and 2.3 MB their `testdata`. `varemara test std/<package>` reads the tree, not the copy inside the compiler | the compiler is about 7.6 MB larger than it has to be, and grows with every ported test | **yes** |
| S3 | 61 | The diagnostic of `return &x` also for `return []T{...}` and `return a[:]` of a local array | both return a view of a stack that is gone; nothing warns before the sanitizer does, and I fell into it myself | **yes** |
| S4 | 61, 62 | `free(s)` and `free(s, a)` for a string | today it is `strings.Free(s, a)`, and a package that cannot import `strings` writes `a.Free(unsafe.Pointer(unsafe.StringData(s)))` | **yes** |
| S5 | 124 | A method `Close` for the reader of `compress/bzip2`, beside `Free` | all five readers of `compress` are then an `io.ReadCloser` | **yes** |
| S6 | 127 | A tag `CommentTooLong` for `CreateHeader` and `CreateRaw` of `archive/zip` | as in Go, a comment of more than 65535 bytes is written with its length cut, and the archive is broken without a word | **yes** |
| S7 | 88 | A check of `varemara vet` (step 42.9) for a method named `UnmarshalJSON`, `UnmarshalText` or `UnmarshalBinary` whose signature is not the one of its interface | such a type compiles and is silently decoded by its shape | **yes** |
| S8 | 68 | The memory of a printed text of more than 512 bytes from `context.allocator`, freed before `Fprintf` returns, not from `context.temp` | a server that logs long lines and never frees `context.temp` grows | **yes** |
| S9 | 65 | A step in M41 for the `*at` calls in `os`: Go's `RemoveAll` for any depth, the walk of `Getwd`, and `os.Root` (26 names that no step has) | today a tree deeper than 4096 bytes of path is not removed, and `Root` is missing | **yes** |

## F. What the answers start

An answer that changes a choice is a fix step, with the spec changed on the same branch. None of these is started: M22 to M25 are in work on a stack of branches, and each of these touches the spec, the plan or the compiler under them. They are listed here so that the session that works the plan takes them up.

| | From | The work |
|---|---|---|
| F1 | D1 | Reorder `docs/IMPLEMENTATION.md`: M26, M37 to M45, M27 to M36, M46 to M52. The ids of the steps stay as they are; rule 14 (the versions of the milestones), SPEC §22 to §25 where they name an order, and what a moved step needs from one that now stands behind it are looked at |
| F2 | D2 | SPEC §5: an assignment to an entry of a nil map that is a parameter is a panic (`assignment to entry in nil map`). The lowering tells a parameter from another variable; `maps.Copy` loses its own check; test programs for both backends; `docs/GUIDE.md` and `docs/AI_GUIDE.md` where they show the rule |
| F3 | D3 | SPEC §6: a method without `cant` satisfies a method of an interface with `cant`; the checker, and the function between the two in the Itab. Then the library: the bare `cant` goes from the methods that never fail (`bytes.Buffer`, `strings.Builder`, the hashes and what else writes to memory), with their callers and each `PORT.md` |
| F4 | D4, S1 | `os.File.Write` and `WriteAt` fail with the metadata `written`, the count of bytes that went out before the failure, as the connections of `net` do; `std/os/PORT.md`; a test that a write which stops in the middle says how far it came. `net.Buffers.WriteTo` needs no change: it already reads `written` |
| F5 | T5 | **Done, not merged:** the commit `c7046b2` on the branch `fix/det-keygen-licence`, made from `main`. `third_party/c2sp/LICENSE` (the text as downloaded), `NOTICE` for the two files, entry 163 of `docs/QUESTIONS.md` and an entry in `docs/IMPLEMENTED.md`. The branch waits for the stack of M22 to M25, which also appends to those two documents |

---

# Part 2: every entry

**State:** *stands* = the choice is in force and nothing is asked; *answered* = the owner said it; *settled* = a later step or decision closed it; *T, D, S* = see Part 1. The last column is for the owner.

## M0 to M3: the start, the front end, the C backend

| # | About | In force | The other way | State | Answer |
|---|---|---|---|---|---|
| 1 | What "implement section 19" covers | only `err.Full()` and `//vare:include` (O23, O24) | every item of §19 | mostly overtaken by O33 to O35; the rest is D12 | |
| 2 | A branch for each step, or for each milestone | for each step, merged step by step | for each milestone | settled by the rule of 2026-12-12: a milestone is reviewed, then merged and pushed | |
| 3 | `&T{...}` and a slice literal | a hidden variable of the function, valid while it runs | forbid `&T{...}` | stands | |
| 4 | gcc has no library for `-fsanitize=undefined` here | gcc traps where it would report | install it | T1 | |
| 5 | `return &local` and `return &T{...}` | diagnostics | | settled in step 5.2 | |
| 6 | Floats | no fused multiply-add; `math.FMA` for who wants it | allow the fusion, as Go | stands | |
| 7 | `println` of a float before `strconv` | | | settled in step 11.9: the shortest form | |
| 8 | A `bool` to a C function | refused: write `int32` | allow it | stands | |
| 9 | C code with unions | `unsafe` | `//vare:union`, a check of sizes | **answered 2026-12-11:** `unsafe`; neither is added | |
| 10 | More allocators | the four that were missing (O26); the names `NewFixed`, `NewStackFallback`, `NewFailing`, `Pages` | other names | answered (O26); my names stand | |

## M4 to M6: interfaces, memory, generics

| # | About | In force | The other way | State | Answer |
|---|---|---|---|---|---|
| 11 | An interface that outlives its function | P29; a diagnostic at `return`; the loop is documented | small values inside the interface | D5 | |
| 12 | Default values | allowed on methods of an interface (the interface's own are used), not on function types | none on interface methods | stands | |
| 13 | The allocator's type, and the C compiler | declared in `runtime`, `mem.Allocator` is its alias; a block of no bytes has an address; `-fno-builtin-malloc` and the others | declared in `mem`; keep the knowledge of `malloc` in a release | stands | |
| 14 | `new`, `make`, `free`, `defer` at the edges | `defer free(p)` reads the allocator at the `defer`; a wrong length is a panic; a nil allocator has no memory | `defer free` reads the context when it runs | stands | |
| 15 | Dynamic arrays | `append` is a statement, `a = append(a, x)`; a panic ends the program at once | `append` as an expression | stands | |
| 16 | Maps, and literals that need memory | a literal of a map or a dynamic array takes `context.allocator`; an assignment to an entry of a nil variable makes the map; no seed | no literals that allocate; a panic for a nil parameter | D2; the rest stands | |
| 17 | The allocators of `mem` | `Arena` and `Tracking` are pointers, the four over a buffer are values; `Leaks(a)` | all pointers; a pool that checks every `Free` | stands | |
| 18 | `clone` | `g, ok := clone(f)`; `free(g)` without an allocator; what a variable points to is not copied | a deep copy; a diagnostic | stands | |
| 19 | SIMD: its shape and its place | P35 to P38; M24 and M25 at the end | earlier; 512 bits; another bar than 1.5 times | answered (O27, O28); M24 is in work; 512 bits are open in §19 | |
| 20 | Packed structs | no address of a packed field; the layout is checked in every build; `&T{...}` in a loop is one memory | pointers to packed fields; a diagnostic in a loop | stands | |
| 21 | Generic functions | a copy for each set of type arguments; nothing is checked at the declaration (P31) | Go's: the body once, against its constraints | stands | |
| 22 | Constraints and inference | a constraint does not limit the body; working out goes through named types | Go's rule; inference from the result | stands | |
| 23 | Methods of a generic type | a body is checked only for a method that is used; a value in an interface uses all | Go's | stands | |
| 24 | A program is what its start reaches | a function that is not reached is checked and not compiled | a flag that keeps everything; a warning | stands | |

## M7: errors and routes

| # | About | In force | The other way | State | Answer |
|---|---|---|---|---|---|
| 25 | Steps, and the route of a panic | the runtime's functions are no steps, `init` is one; at most 64 steps are written | the runtime in routes; no limit | stands | |
| 26 | Which forms take the error | `_ = f()` only for a function without results; an error is compared with nil only; `return try f()` | `_ = f()` for any; errors compared by identity | stands | |
| 27 | Tags and `fail` | one tag for a generic function; one kind of integer (64 bits, signed) in metadata | a tag for each instance; unsigned numbers | stands | |
| 28 | Reading an error | §8.5 where it differs from `errors` (a reader that is not on the route, recursion); a quoted string is no route; one line for each step of a trace | the route of `errors`; quoted strings accepted | stands | |
| 29 | The life of an error | freed as a deferred call at its declaration; every place is a source; what is lent cannot be kept; generic code copies errors | results of generic functions held like any other | stands. A wart that I named then: `e := stack.Pop()` does not free its error, and `var e error = stack.Pop()` does | |
| 30 | What a step of a route may name | the package and all that it imports; names that are not exported too | only exported names; a package in a literal | stands | |
| 31 | What counts as a call | a function value by its type; an interface by the types that satisfy it; the allocators' methods below every function | by where a value flows | stands | |
| 32 | The tag of an interface method | no value: only compared, and a case of a switch | a value | stands | |
| 33 | `varemara cant` | a returned `error` is passed on too; one line for a function | only `try` and `fail` | stands | |

## M8 and M9: tests and threads

| # | About | In force | The other way | State | Answer |
|---|---|---|---|---|---|
| 34 | `testing` and `varemara test` | `//vare:caller`; the time is always `(0.00s)`, so that reports are the same in every run; `-run` takes a text; the library is the module `std` | `t.Helper()`; real times; `-run` as a regular expression | stands; test files of another package are D6 | |
| 35 | Leaks of a test | what leaked stays allocated; `bad free` for both kinds | give it back; an allocator for each case | stands | |
| 36 | The ledger | a route with an arrow counts, or one step | the whole route only | stands | |
| 37 | Places | everything in a `resume` block has the route of the place; places do not add up | a diagnostic for `fail` in the block | stands | |
| 38 | The thread layer | `threads.c` as a second file; the place belongs to `thread`; an error of a function without a step has its caller's route | a step of its own for `thread.Start` | stands | |
| 39 | The package `thread` | its tests are a package over it; `here` has a second value; `mem.NewLocked` and `Tracking.Guard` | a `Thread` that `Join` does not free | stands; D6 | |
| 40 | `sync` | a lock is a word, a waiting thread sleeps on its address; no type has `Free` | a mutex of the system behind every lock, with `Free` | stands | |
| 41 | Channels | `SendCase(v *T)`; `RecvCase(into, ok)`; the first case that can go | a value in `context.temp`; a random case, as Go | stands; the locking of `Select` became Go's in step 12.4 | |
| 42 | Routes across threads | 11 of 19 tests ported; an error of a thread of a thread has both parents; `-sanitize-threads` | the library's rule; `-sanitize=thread` | stands | |
| 43 | SIMD wherever a ported function can have it | a section "SIMD" in every `PORT.md`; M25 works from them | the vectors before the library | answered (O28); the other order no longer applies, the library is ported | |

## M10: outcomes and the tree

| # | About | In force | The other way | State | Answer |
|---|---|---|---|---|---|
| 44 | Outcomes | `destiny` is no step; no memory for a leaf is a panic; a `grows` list in a function type is accepted and not checked | checked wherever it stands | stands | |
| 45 | `branch` | the first name is decided when the program runs; no `branch` in a loop | allowed in a loop | stands | |
| 46 | The tree | `Leaves(a)` is a copy; `At(i)` and `Len()`; a route in the source may end with an outcome | `context.temp` as the default | stands | |
| 47 | `encoding/json` | `Unmarshal` gives back what it replaces; `Free(v, a)`; a slice is replaced | never free, as Go | stands; an error as JSON came with O40 (entry 120) | |
| 48 | Reading a tree | the texts of routes and the keys of `CountsBy` are memory of the tree | blocks of the caller | stands | |
| 49 | Tables of constants are data | | read-only tables, a new rule | settled in step 10.5 | |
| 50 | Filters | a part of a tree is a copy; six functions have a form `...In` | a view | stands | |
| 51 | `Dump` and `Load` | `Load` the function frees and fails, the method keeps what was read; a whole number is an integer | a second result; every number a float | stands | |
| 52 | The tape | shapes only when a function of `encoding/json` is reached; `Start` and `Input` cannot fail | the reason kept as text; `cant` functions | stands | |
| 53 | `varemara grows` and the ledger of outcomes | the tree of possible routes; one list `untested tags:` | functions without a step drawn too | stands | |

## M11: the library, tier 1

| # | About | In force | The other way | State | Answer |
|---|---|---|---|---|---|
| 54 | `portcheck` | Go's package for linux and amd64; "named" is the whole word anywhere in `PORT.md` | only in a section "Left out" | stands | |
| 55 | `unicode` | Go's six maps are sorted arrays with `Lookup`; a program has the variables that it reaches | maps that are constant data | stands | |
| 56 | `math` | the bits of Go's Go code (12 of 60 lines differ from Go on amd64); `Sqrt` is the instruction | the bits of Go on amd64 | stands | |
| 57 | `slices` | `Insert`, `Replace`, `Grow` on dynamic arrays; panics as 16 programs | `t.Panics`; `testing.Short` | stands; `min`, `max`, `clear` come with §24.1; D6 | |
| 58 | `maps` | `Copy` into a nil map panics; `Keys` in the order of adding | `Copy(&dst, src)` | D2 | |
| 59 | `strconv` | the value that Go returns with `ErrRange` is metadata; `internal/strconv` keeps Go's shape; `Unquote` is always new memory; a program that prints a float carries `ftoa` (189 KB against 48) | a narrower `printFloat`; unsigned metadata | D4; the rest stands | |
| 60 | `io` | bytes or an error; a constructor takes an allocator and returns a pointer; each exported function has its own tags; `EOF` costs a block | `EOF` without memory; values | D4; the rest stands | |
| 61 | `bytes` | the write methods have a bare `cant`; `NewBuffer` returns a value; the last line comes without an error; `String()` is a view | a pointer; `String(a)` copies | D3, S3, S4; the rest stands | |
| 62 | `strings` | every result is new memory; the string of a `Builder` is its block; `Reset` keeps the memory; five functions for the conversions | a second result; `Take()`; other names | stands; S4 | |
| 63 | `sort` | `Reverse` returns a value; `Slice` knows its type | an exported `Reversed` | stands | |
| 64 | `bufio` | values with `Free`; the bytes first, the failure at the next call; 37 tags, one set for each method; `Scan() bool` and `Err() cant` | `Scan() bool cant`; tags that functions share | D4; the rest stands | |
| 65 | `os` | a `File` is a value; `FileInfo` and `DirEntry` are structs; the error number picks the tag; `Root` is left out | `*File`; the `*at` calls | stands; S9 | |
| 66 | `path/filepath` | the walk function has two parameters and a bool; always new memory; `Glob` is one block | the error as a third parameter | D7; the rest stands | |
| 67 | `time` | Locations are kept for good; four tags for `Parse`; the channel of `After` is the caller's | `LoadLocation(name, a)`; one tag | stands | |
| 68 | `fmt` | the test program hands `fmt` to `testing`; `Println` returns `n` and does not fail; a method of a nil pointer is not called; `String(a)` counts as a `Stringer` | Go's `Println`; call the method | stands; S8 | |
| 69 | `fmt` scanning | the number of items is the metadata `scanned`; a tag for each failure | `(n, err)` as Go | D4 | |
| 70 | `log` | the keys of `slog` for the line of an error; `Metadata` as raw JSON with getters | the prefix in front | stands | |
| 71 | `flag` | `Get` returns a pointer; the set owns its variables; `Parse` fails with `BadValue` | the error of `Set` passed on | stands | |
| 72 | `math/rand` | `New` a value, `NewSource` a pointer; `Seed` works; SplitMix64 for the top-level functions | ChaCha8 for each thread; `Seed` that does nothing, as Go now | stands | |
| 73 | `container` | `Remove` frees the element; `heap.Pop[int](h)` names the type | type arguments worked out from methods | stands | |
| 74 | `hash` | `New` returns a value of an exported type; `Clone(a)` and `hash.Free(h, a)` | `New(a)` with `Free()` | stands | |
| 75 | `encoding/hex`, `base64`, `base32` | `AppendDecode` takes a pointer to the array; exported `Encoder` and `Decoder` | check the whole input first | stands | |

## M12 to M18: C, the native backend, freestanding programs

| # | About | In force | The other way | State | Answer |
|---|---|---|---|---|---|
| 76 | A declaration and its header | a wider parameter in C is fine, a narrower one a diagnostic; a struct is not compared | `//vare:struct`, a check of the layout | stands; you declined the check of sizes in entry 9 | |
| 77 | The encoder of x86-64 | a `.s` file gives the bytes of GNU `as`; the code generator takes the shortest form | the shortest form in `.s` files too | stands | |
| 78 | The assembler | no expressions, named constants or macros | `.equ`, the difference of two labels | stands | |
| 79 | The native backend | no copy of a large argument where nobody can see the difference; three small improvements | registers for variables | stands | |
| 80 | The layer of Linux | a thread has 8 MB of stack, as with the C library | 1 MB, the plan's number | stands | |
| 81 | The cache | whole programs, by measurement (12 ms of 319 would be saved by a cache of code) | a cache of checked packages | stands | |
| 82 | A program that uses C | also one with `//vare:include`, or with an `extern` function that no assembly defines | `//vare:link -lc` by hand | stands | |
| 83 | The file `skip-native` | it stays; no program has one | take it out | D13 | |
| 84 | Without an operating system | `_hosted.vare` and `//vare:hosted`; `time` is not available; `println` is refused | `time` split, an hour's step | stands | |
| 85 | Between a kernel and its runtime | `int32` for a yes or no; the boot code calls `vr_init()` | called by itself at first use | stands | |
| 86 | `unsafe.Load` and `Store` | integers and pointers only | | stands | |

## M19: the library, tier 2

| # | About | In force | The other way | State | Answer |
|---|---|---|---|---|---|
| 87 | `json.Free` and a type with `UnmarshalJSON` | it calls the `Free` of the value and does not look inside | walk it by its shape | stands | |
| 88 | The allocator of an `Unmarshal` method | the last parameter of the interface's method | `context.allocator`, set for the call | stands; S7 | |
| 89 | The error of a `MarshalJSON` | passed on untouched | a tag `Method` | stands | |
| 90 | A CSV record with a wrong number of fields | `Read` fails and the record is lost | a method `Last()` | D4 | |
| 91 | `regexp/syntax` | trees and programs share nothing | nodes from the first tree's arena | stands | |
| 92 | The machines of a `Regexp` | from the allocator of `Compile` | always the heap | stands | |
| 93 | A list of lists | one block | blocks of their own | stands | |
| 121 | `compress/flate` | `Close` frees; `Reset` after it takes the memory again | `Free` beside `Close`, or `Finish` | stands | |
| 122 | Tests run in their directory; `testdata` is in the compiler | all of `std` is embedded | leave the tests out | S2 | |
| 123 | `gzip` and `zlib` | the texts of a header are the reader's; one tag `UnexpectedEOF` | a second allocator | stands | |
| 124 | `bzip2` and `lzw` | `bzip2` has `Free`; wrong arguments of `lzw` fail at the first call | `Close`; constructors that fail | S5; the rest stands | |
| 125 | `io/fs` | `FileInfo` and `DirEntry` are values; `File.Close` frees | interfaces with `Free` | stands | |
| 126 | `archive/tar` | a `Header` is the reader's until the next `Next`; owner and group stay zero | `Next(a)`; the numbers behind `Sys()` | stands | |
| 127 | `archive/zip` | the `Writer` copies the header; a long comment as in Go | a tag `CommentTooLong` | stands; S6 | |
| 128 | `os/exec` | `Cmd` is a value with `Free`; `ExitError` is the tag `Exit`; the output of a failed command is metadata | the output with an empty error | stands | |
| 129 | `big.NewInt` and `NewRat` | values | pointers | stands | |
| 130 | Where Go's `math/big` is wrong | `Exp` as Go (the wrong sign); `DivMod`, `Divide` and the zero of `GCD` right | the right sign in `Exp` | stands | |
| 131 | `Rat.Denom` | it writes the denominator of a zero value | the place for the result as a parameter | stands | |
| 132 | `strings.NewReplacer` | the allocator first | `NewReplacerIn` | stands | |
| 133 | `varemara destiny` without a cache | it builds at every call, and says nothing | the program beside the compiler | stands | |
| 134 | `null` in `Tree.Where` | as the Go package | | stands | |
| 135 | Which `encoding/json` of Go | the old one; an installed Go 1.27 runs the new one and differs in some messages | port the new one, several times the size | stands | |

## The plan after M25

| # | About | In force | The other way | State | Answer |
|---|---|---|---|---|---|
| 94 | Tools for M27 to M33 | | | T3 | |
| 95 to 106, 108 | The evidence | | | D8 | |
| 107 | The order of M27 to M33 | requirements, strict C, the checked mode, the validator, the safety profile, the supply chain, the evidence together | the supply chain first | stands; where the block stands is D1 | |
| 109, 111, 114 | Other systems | | | D9; the order is D1 | |
| 110 | What other systems need | | | T4 | |
| 112, 113, 116 | The language and the tools | | | D10 | |
| 115 | The size and the order of the plan | 170 steps after M25, in the order of the list | the tools first | D1 | |
| 117 | Steps that a smaller model can follow | the steps were made exact and read twice by agents of that model | | a report; nothing is asked | |
| 118 | What making the steps exact changed | 27 choices, each a P decision | each is one row of entry 118 | stands | |
| 119 | The library and the tools on the tree | O39, with eight additions of mine | | answered (O39); three points are D11 | |
| 120 | Errors, leaves and trees as JSON | O40, with P63 and P64 | | answered (O40); my additions stand | |

## M20: networking

| # | About | In force | The other way | State | Answer |
|---|---|---|---|---|---|
| 136 | `cancel` | a source is a child of `context.cancel`; the tags are those of `cancel.Check`; `Free` does not cancel | `Free` cancels first | stands | |
| 137 | A call that waits | a thread for each blocked call, which looks up ten times a second | `eventfd`; one thread with `epoll` | stands; see D12 for a pool of threads | |
| 138 | The zone of an address | an `Unmarshal` method copies it; `Addr.Free(a)` | 15 bytes in the `Addr` | stands | |
| 139 | An IP address | a struct; a connection has `Close` and `Free` | a slice, as Go | stands | |
| 140 | What TCP leaves out | Multipath TCP, `File`, `splice`; `net.IsRefused`, `IsTimeout`, `IsClosed` are added | `File` later | stands | |
| 141 | Looking up names | nothing is kept; one question after the other | both at once | stands | |
| 142 | `url.Values` and the headers | the map owns a copy of everything in it | the strings as they are given | stands | |
| 143 | `ParseQuery` | a map or an error; `Values.AddQuery` fills and fails | two results without `cant` | D4 | |
| 144 | `mime/multipart` | one `Part` inside the `Reader` | a block for each part | stands | |
| 145 | The tables of `mime` | kept for good | a copy for the caller | stands | |
| 146 | `ReadResponse` | fails at once for a line that is no response, where Go reads to the end of the connection | as Go | stands | |
| 147 | A failed `File.Write` | does not say how much it wrote | `written` on the error | D4, S1 | |

## M21: cryptography

| # | About | In force | The other way | State | Answer |
|---|---|---|---|---|---|
| 148 | Flags for `std/crypto` | a release has two files of C, `crypto.c` with `-O1` | the whole program with `-O1` | stands | |
| 149 | `crypto.Hash.New` | takes an allocator; `hash.Free` | always `context.allocator` | stands | |
| 150 | How `Hash.New` finds the hashes | `crypto` imports the five packages | each package registers itself | stands; `init` (§24.2) would allow the other way, and this one needs none | |
| 151 | HMAC | generic over its hash, a value | an interface with blocks | stands | |
| 152 | The modes of `crypto/cipher` | values; `Open` takes a pointer to the array | `NewGCM(block, a)` | stands | |
| 153 | Random bytes without a system | the program supplies `vr_os_random` | `crypto/rand` not available there | stands | |
| 154 | The reader of `ecdh.GenerateKey` | ignored, as in Go | | settled by the review of M21 | |
| 155 | The keys of `ed25519` | arrays | slices | stands | |
| 156 | A `PrivateKey` of RSA | a value with one `Free` | one block; a pointer | stands; the embedded `PublicKey` comes back with step 38.4 | |
| 157 | RSA keys under 1024 bits | refused; a program cannot turn that off | an exported variable | stands | |
| 158 | `cryptobyte`, `pem`, `asn1` | a continuation calls `SetError`; `Block.Free`; no tags in `asn1` | two functions with tags | stands | |
| 159 | ECDSA keys | without `X`, `Y` and `D` | the three fields, and a `Free` | stands | |
| 160 | The reader in `crypto/ecdsa` | ignored, as in Go | | settled by the review of M21 | |
| 161 | `crypto/x509` | requests are not read; a DSA key is nil | `ParseCertificateRequest`; `crypto/dsa` | stands | |
| 162 | Keys behind `any`; a certificate | a `Certificate` is one arena; `FreePrivateKey`, `FreePublicKey` | an arena of the caller | stands | |
| 163 | Test vectors without a stated licence | `NOTICE` names each source and says so | | T5: answered, and done on a branch (F5) | |

# Apple decisions

On 2026-12-30 the owner approved the decisions for all 20 questions from M50 to M52. The step numbers distinguish these entries from earlier questions with the same numbers.

| Entries | Topic | Owner's decision |
|---|---|---|
| [1293 (step 50.1)](QUESTIONS.md#1293-the-playground-memory-limit-on-macos-2026-12-25-step-501), [1307 (step 51.5)](QUESTIONS.md#1307-applying-the-playground-memory-allowance-to-apple-silicon-2026-12-29-step-515) | macOS playground memory | Keep the process-based limit in [§25.9](SPEC.md#259-the-playground). Measure the program's own initial mappings before `main`, respect any tighter inherited limit and stop if the limit cannot be applied. |
| [1294 (step 50.1)](QUESTIONS.md#1294-building-for-linux-on-x86-64-from-macos-2026-12-28-step-501) | Linux builds from macOS | Build standalone `linux/amd64` programs with the native backend on a Mac. For builds that use C, supply a cross compiler with `-cc` or a Linux sysroot for clang with `-sysroot`. |
| [1295 (step 50.1)](QUESTIONS.md#1295-optional-tools-for-checks-on-apple-silicon-2026-12-28-step-501) | Tools and test hosts | Use Apple clang for macOS C builds and trusted Linux workers for Linux-specific tests. Report missing tools and skipped checks explicitly. |
| [1296 (step 50.1)](QUESTIONS.md#1296-source-locations-of-generated-profile-functions-2026-12-28-step-501) | Generated functions in CPU profiles | Keep the function name and report `<generated>` at line zero when there is no source declaration. |
| [1297 (step 50.1)](QUESTIONS.md#1297-sampling-under-apples-thread-sanitizer-2026-12-28-step-501) | Apple thread sanitizer | Report the seven live CPU sampling tests as omitted under this sanitizer. Run the rest of the profiler tests there and keep sampling enabled in other configurations. |
| [1298 (step 50.1)](QUESTIONS.md#1298-strict-c-with-the-address-sanitizer-on-macos-2026-12-28-step-501), [1299 (step 50.4)](QUESTIONS.md#1299-stack-space-for-coverage-on-macos-2026-12-28-step-504) | macOS stack sizes | Reserve 32 MiB for strict C or coverage builds and 64 MiB when either uses AddressSanitizer. Keep the same minimum for runtime threads and leave ordinary builds unchanged. |
| [1300 (step 50.4)](QUESTIONS.md#1300-standard-library-coverage-on-apple-silicon-2026-12-28-step-504) | Standard library coverage | Compare Linux and Apple silicon against their own baselines. Apply the same margins to both, raise floors only, and fail if a floor is missing or coverage falls below it. |
| [1301 (step 51.1)](QUESTIONS.md#1301-direct-and-reflected-calls-on-apple-arm64-2026-12-28-step-511) | Apple arm64 calls | Follow Apple's argument sizes and alignment for both direct calls and calls through reflection. Keep the existing Linux calling convention. |
| [1302 (step 51.2)](QUESTIONS.md#1302-how-the-standalone-mac-executable-starts-and-identifies-itself-2026-12-29-step-512) | Native macOS executables | Keep deterministic executable identifiers and automatic ad hoc signing. The native backend links ordinary Apple silicon programs without clang. Programs that use C or frameworks still use Apple clang. |
| [1303 (step 51.3)](QUESTIONS.md#1303-which-cache-moves-on-a-mac-and-where-to-query-the-cpu-2026-12-29-step-513) | Downloaded modules on macOS | Keep `$XDG_CACHE_HOME/varemara/mod` or, by default, `~/.cache/varemara/mod` so offline builds can reuse existing downloads. Build outputs and tools keep their separate macOS default. |
| [1303 (step 51.3)](QUESTIONS.md#1303-which-cache-moves-on-a-mac-and-where-to-query-the-cpu-2026-12-29-step-513) | CPU detection | Keep one `std/cpu` interface across platforms. Both backends implement the platform-specific queries internally. |
| [1304 (step 51.4)](QUESTIONS.md#1304-running-lldb-without-a-person-at-the-keyboard-2026-12-29-step-514) | LLDB authorization | Run live LLDB tests when authorized. Otherwise check the debug information, breakpoints, types and scopes without launching the program and report the live tests as skipped. |
| [1305 (step 51.4)](QUESTIONS.md#1305-the-mac-leak-checker-waits-at-exit-2026-12-29-step-514) | Leak reports | Require a completed leak report. A timeout or missing report fails the check even if the program produced the expected output. |
| [1306 (step 51.5)](QUESTIONS.md#1306-program-launches-during-macos-qualification-2026-12-29-step-515) | Mutation timeouts | Count a reproducible hang caused by the mutation as a detection. If unrelated programs also fail to start, keep the results inconclusive, preserve the logs and retry once the host recovers. |
| [1308 (step 51.5)](QUESTIONS.md#1308-instrumenting-the-compiler-used-for-linux-comparisons-2026-12-30-step-515) | Linux coverage builds | For Linux comparisons on macOS, instrument private copies of `cmd/varemara` and `internal/build`. Verify the Linux target, the x86-64 ELF executable and the coverage counters. |
| [1309 (step 51.5)](QUESTIONS.md#1309-a-complete-http2-response-before-the-request-thread-starts-2026-12-30-step-515) | Early HTTP/2 responses | If the request writer cannot start, return the complete response when the server has already stopped the upload with `RST_STREAM(NO_ERROR)`. Propagate the thread error if the response is incomplete. |
| [1310 (step 52.1)](QUESTIONS.md#1310-which-iphone-runs-a-test-and-how-to-find-local-time-2026-12-30-step-521) | iOS time zones | Start `time.Local` in UTC. Apps can load named zones explicitly with `time.LoadLocation`. |
| [1310 (step 52.1)](QUESTIONS.md#1310-which-iphone-runs-a-test-and-how-to-find-local-time-2026-12-30-step-521) | Simulator selection | The compiler prefers a running iPhone, then one already starting. Otherwise it boots the first available iPhone. |
| [1311 (step 52.2)](QUESTIONS.md#1311-what-a-simulator-test-inherits-2026-12-30-step-522) | Simulator test settings | Pass package and temporary directories only for tests. Allow file tests to raise their own soft limit on open files within the hard limit. Preserve app restrictions. |
| [1312 (step 52.4)](QUESTIONS.md#1312-how-to-test-the-iphone-app-without-signing-it-2026-12-30-step-524) | App signing | Keep automated simulator builds unsigned. Use the owner's signing identity in Xcode only for a physical device. |
