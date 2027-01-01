# Varemara: specification

Status: **draft 4, 2026-12-11. The owner approved the design and asked for the steps** (`docs/IMPLEMENTATION.md`). A P decision stands unless the owner changes it. Draft 2 added two backends (O1, O17). Draft 3 adds Go's standard library, explicit allocators, `any`, closures and generics, and takes threads out of the language (O10, O18 to O22). For current progress see `docs/IMPLEMENTED.md`. The roadmap in §18 includes planned work.

## 1. Purpose

Varemara is a programming language. Its compiler is written in Go and has two backends: one of its own, which writes machine code and is used for everyday builds, and one that writes C, used for release builds and for machines the first does not know yet.

Goals:

1. **As simple as Go.** Go's syntax and rules are kept wherever this document does not say otherwise. Somebody who reads Go reads Varemara.
2. **Memory like Odin.** No garbage collector. An implicit `context` carries the allocators, and code frees what it allocated, mostly with `defer`.
3. **`rm4n0s/errors` and `rm4n0s/destiny` are part of the language.** A function declares what it can't do. An error and an outcome carry the route that led to them, and a route continues on another thread without any help.
4. **Nothing allocates behind the program's back**, so that an operating system kernel can be written in it.
5. **Compiling is very fast.** An everyday build runs no other compiler and no linker.
6. **The standard library is Go's**: its packages, its names and its behaviour, ported from Go's source.

Not goals: reflection, a scheduler of lightweight threads, a package manager, an optimizer of its own (a release build goes through C, and the C compiler optimizes).

## 2. Decisions

**O** decisions were made by the owner on 2026-12-11. **P** decisions were made while this draft was written, each needed by an O decision, and are waiting for the owner.

On 2026-12-12 the owner answered the questions 1 to 163 of `docs/QUESTIONS.md`; `docs/ANSWERS.md` has every answer. What the answers change or add is O41 to O50, with P65 to P71 for what they left open. The P decisions behind the entries that were answered "as chosen" are confirmed and keep their numbers: the evidence (P39 to P48), the other systems (P49 to P52, P58, P59), and the additions to the language and the tools (P53 to P57, P60).

| | Decision | Reason |
|---|---|---|
| O1 | The compiler is written in Go and has two backends: a native one for everyday builds, and a C one for `-release` and for targets the native one lacks. (Until 2026-12-11 evening: C only) | the owner wants compiling to be very fast; C keeps optimized builds, every target, and a reference to test against |
| O17 | The C backend is built first, then the native one. The tests run every test program through both and compare | the whole language works early; a wrong instruction of a new backend shows as a difference |
| O2 | Go's syntax and rules, where nothing else is said | "as simple as Go" |
| O3 | Memory as in Odin: `context`, allocators, `defer`, no garbage collector | the owner's choice |
| O4 | The ideas of `errors` and `destiny` are built in, not libraries | the compiler can enforce the rules that the guides of both libraries have to ask for |
| O5 | `cant Tag, ...` in a signature lists what the function itself can't do. A tag belongs to that one function. `fail` works only for the function's own tags. `try` passes an error up untouched. A bare `cant` passes on what the calls can't do. A tag of an interface method stands for the tags of that name of the methods that satisfy it (§9.2) | Can't Driven Development; rules R3, R4 and R5 of the errors guide can no longer be broken; `io.EOF` needs a tag that code can ask for without knowing the type |
| O6 | `grows Tag, ...` in a signature, and the statement `grow` | the same for outcomes; `Never` needs no list |
| O7 | The compiler tracks the route in the code it writes; no stack is walked | cheap, the same in a release build, works without an operating system |
| O8 | A route is written `A->B.Tag` in the source and checked by the compiler. `switch` on an error has routes as cases | the owner's wish in the CDD post |
| O9 | `context` carries the allocator, the temporary allocator, the fate and the route. A new thread starts with a copy of it | `Async` and `Fork` are no longer needed, and no `fate` parameter is passed down |
| O10 | Threads are a library (`thread`), not a statement: there is no `go`. They are threads of the operating system, through a small layer per system | the owner's choice; a program or a kernel without threads does not import the package, and the compiler needs no rule for it |
| O11 | A kernel can be written: a freestanding target, entry points without a context, low-level access, no libc | the owner's goal |
| O12 | 28 keywords. `resume` (not `from`), `branch` and `here` are built-in functions, low-level features are `//vare:` directives | few reserved words; common names stay free |
| O13 | A tag is a value of the type `tag`, not a type. Every error has the type `error`. Metadata is `key: value` pairs of basic types | the route holds the path, so nested union types are not needed |
| O14 | `varemara cant F` prints what a function can't do. `varemara test` fails when a tag has no test of its route, and reports leaks with the route that allocated | the rules of Glutter's process, checked by the tool |
| O15 | Tests are Go's: `func TestX(t *testing.T)` | "as simple as Go" |
| O16 | `-no-fate` removes every `grow` from a build. It is off by default | a shipped game need not pay even the nil check; by default a player's session can still be recorded |
| O18 | The standard library is Go's: the same packages, names and behaviour, ported from Go's source | the owner's choice; "as simple as Go" for the library too |
| O19 | An allocation can always name its allocator: `new`, `make` and `clone` take one as their last argument, and a library function that allocates has it as its last parameter. Left out, it is `context.allocator` | the owner: allocation is both, implicit through the context and explicit by naming the allocator |
| O20 | `any`, type assertions, type switches and `...` parameters | `fmt` and most of Go's library need them |
| O21 | A function literal can use the variables around it (a closure) | `sort.Slice`, `filepath.Walk`, `sync.Once` |
| O22 | Generics, with Go's syntax. No reflection | the owner's choice |
| O23 | `err.Full()` says whether an error has its route and metadata, or is the reduced form of §9.4 | a kernel prints "route unavailable" instead of a one-step route that looks complete |
| O24 | `//vare:include <header.h>` lets the C compiler check the declarations of C functions against the real header, and gives a program the header's constants (§14.5) | a wrong hand-written declaration is otherwise found only when the program misbehaves |
| O25 | Work never stops for a question: it is written to `docs/QUESTIONS.md` with the choice that was made, and the work goes on. Publish working branches to the remote during development. Defer full validation until all planned milestones are developed. Integrate developed product milestones into `main` with annotated alpha tags after quick checks and focused regressions. Reserve plain version tags for fully validated commits. An isolated standard library change may reuse verified evidence for unaffected checks (§22.14). Distribute compiler executables through GitHub Releases only once the repository is public | owner's decisions of 2026-12-11, 2026-12-28, 2026-12-30 and 2027-01-01 |
| O26 | The package `mem` has an allocator for each job (§11.4): the heap, an arena, a pool, a tracking allocator, and also a bump allocator over a given buffer, one that fails on purpose, one that uses a buffer first and another allocator after, and whole pages from the system | the owner, 2026-12-11: as Zig has. A kernel starts with a buffer and nothing else; a test must be able to walk every path where memory runs out |
| O27 | SIMD is part of the language (§5.4): vectors of a fixed number of numbers, as types of the package `simd` that the compiler knows, with both backends | the owner, 2026-12-11: "create a milestone to add SIMD" |
| O28 | The standard library uses SIMD where it is faster, also where Go's source does not (§17.4). The code ported from Go stays as the reference that the SIMD code is tested against | the owner, 2026-12-11: "use that SIMD in the library even when the library you are porting from doesn't use it" |
| O29 | Whatever is copied or ported from somewhere else is named in `NOTICE` with its source and its licence, in the step that brings it in | the owner, 2026-12-11: "if you copy any code, please put a NOTICE" |
| O30 | The compiler can produce the evidence that an assessor asks of a compiler (ISO 26262, part 8, clause 11), for both backends, in four areas: the rules of this specification traced to tests, the checking of what the compiler writes, the runtime and the library that go into the product, and trust in what the compiler itself is built from (§22). Nothing in it makes the compiler qualified or certified, and no document, flag or message claims more than a test or a tool checks | the owner, 2026-12-12: "Varemara should be able to produce the evidence that a safety assessor asks of a compiler" |
| O31 | A private key is never made, read or stored by a script of this repository or by an assistant. Releases are signed by a script that the owner runs (§22.13) | the owner, 2026-12-12 |
| O32 | The C backend can write strict C (`-strict-c`): one way out of a function, no jump, arithmetic that needs no flag of the C compiler, plain C11, by rules that this specification writes down itself (§22.11) | the owner, 2026-12-12: C that can be reviewed line by line and that depends on the C compiler as little as it can |
| O33 | Programs and libraries for Android, macOS and iOS, on arm64 and x86-64 (§23). The steps for macOS and iOS end the original target plan and are worked on a Mac | the owner, 2026-12-12: "I have an Android, iOS and Mac", and "put Mac and iOS steps last so I will make the development in Mac mini" |
| O34 | The tools that other languages have: a formatter, a linter, documentation, fuzzing, debug information, profiles, dependencies, a language server with what editors need, and a playground (§25) | the owner, 2026-12-12: "Yes the tools. Put all the tools you mentioned" |
| O35 | The language gets `init`, embedding, tags of a build, complex numbers, `min`, `max`, `clear` and reflection (§24). This changes P14 | the owner, 2026-12-12 |
| O36 | Windows, WebAssembly and RISC-V are targets (§23.1) | the owner, 2026-12-12: "for platforms I want all three of them" |
| O37 | The library gets `text/template`, `html/template`, `encoding/xml`, the `image` packages, `os/signal`, a cookie jar and HTTP/2 (§17.2) | the owner, 2026-12-12: "all the libraries you mentioned" |
| O38 | The tools of §25 are written in Varemara | the owner, 2026-12-12: "I want the tools to be written in varemara" |
| O39 | The library and the tools grow outcomes where they touch the outside, so that a program or a test that records sees what they did (§17.5) | the owner, 2026-12-12: "I want them to use the tree, so when a test is recording, every event showing up"; and of the three ways shown, "the first one" |
| O40 | An error, a leaf and a tree are each written as JSON by one function and made again by another. An error that is read back is a full error, which can be passed on with `fail`. `encoding/json` does not do this by itself (§9.8, §10.3) | the owner, 2026-12-12: "I want a function that turns errors, trees and leafs to JSON that these jsons be able to serialize back"; of the two forms of an error that comes back, the full one; and "no" to `encoding/json` doing it for a field |
| O41 | The original plan from M26 through M52 follows this order: the outcomes of the library (M26), then the additions to the language, the library and the tools (M37 to M45), then the evidence and the first other systems (M27 to M36), then the other targets, with macOS and iOS last (M46 to M52). The numbers of the milestones stay (§18) | the owner, 2026-12-12 (`docs/ANSWERS.md` D1), of three orders shown: a formatter, a language server and dependencies are what somebody misses on the first day, and the validator and the checked mode are then built once, on the language as it will be |
| O42 | An assignment to an entry of a nil map that is a parameter is a panic, as in Go. A variable of a function or of a package and a field go on making the map (§26.1) | the owner, 2026-12-12 (D2): the map that was made was lost twice, as data and as memory |
| O43 | A method that cannot fail satisfies a method of an interface that can, and the methods of the library that never fail lose their `cant` (§26.2) | the owner, 2026-12-12 (D3): `b.Write(p)` is written as in Go; a method that never fails does all that one which may fail promises |
| O44 | A function returns its results or fails, never both: §9.1 stays. In the library the bytes come first and the failure at the next call, and a count that Go returns beside an error is metadata of the error; `os.File.Write` and `WriteAt` get `written` (§26.3) | the owner, 2026-12-12 (D4, S1), after seeing examples: a result beside an error brings back the call whose error is dropped |
| O45 | A test file may be of another package, `package x_test`, as in Go (§26.9) | the owner, 2026-12-12 (D6): the question had come back five times |
| O46 | The function of a walk of files has Go's three parameters: the error of the walk is lent to it, and it decides (§26.4) | the owner, 2026-12-12 (D7): a walk must get past a directory that it may not read |
| O47 | In the library a failure leaves no leaf, and a write to the standard output is an event like any write to a file (§17.5). A tool writes its recording to a file when a variable of the environment names one (§25) | the owner, 2026-12-12 (D11): a user can send a recording with a report of a mistake |
| O48 | Two things of §19 are planned: a file that locks the tree of `varemara cant` (§26.10), and a pool of threads in the library (§26.12). A pass-through list and typed metadata stay open | the owner, 2026-12-12 (D12) |
| O49 | P29 stays: no small value is kept inside an interface. The file `skip-native` of a test program stays | the owner, 2026-12-12 (D5, D13): a rule that depends on the size of a value is harder to explain than one without an exception; a new target will need the file for a while |
| O50 | Eight small changes: the diagnostic of `return &x` also for a slice literal and for a slice of an array of the function (§26.5); `free` of a string (§26.6); `Close` for the reader of `compress/bzip2`, the tag `CommentTooLong` in `archive/zip`, and the long texts of `fmt` from `context.allocator` (§26.7); the compiler without the tests of the library (§26.8); the calls of `os` that take a directory, with `os.Root` (§26.11); a check of `varemara vet` for an `Unmarshal` method with a wrong signature (§25.2) | the owner, 2026-12-12 (S2 to S9): yes to all of them |
| O51 | Keep manual allocation. Add allocation and release history with source locations, static memory checks in `vet`, allocator-aware sanitizing and optional ownership contracts. Revisit a general borrow checker after measuring these tools (§27) | the owner, 2026-12-17 |
| O52 | Measure coverage of error and outcome tags and routes. Show possible, executed and asserted paths, tests and sites, missing checks, HTML and JSON reports, thresholds and changes between commits. Identify incomplete analysis (§28) | the owner, 2026-12-17 |
| O53 | Finish the coverage work by running both toolsets across the standard library, repairing defects, filling gaps in ownership contracts and tests, then repeating the checks (§28.8) | the owner, 2026-12-17 |
| O54 | The command of O52 is `varemara routes`, not `coverage`. Routes start at test functions and at `main` only, and do not go on through every type behind an interface. Functions that no test reaches are a separate list. The output can be used by an editor (§28.9) | the owner, 2026-12-20 |
| O55 | `varemara routes` has no route for an outcome behind a call of what is passed in. The report says that such a call may have many events, and which of them to cover with tests is up to the user (§28.9) | the owner, 2026-12-20 |
| O56 | The C backend writes readable, editable C11, one `.c` file for each `.vare` file selected for the build (§16.8) | the owner, 2026-12-30 |
| O57 | A user can export a complete, independent C project and continue to build and change it without Varemara (§16.8) | the owner, 2026-12-30 |
| O58 | Both compilation speed and execution speed are goals of the C backend. Measure each separately (§16.8) | the owner, 2026-12-30 |
| O59 | Make one C file per source the alpha default. Keep the original compilation and execution targets as outstanding performance work when measurements miss them (§16.8) | the owner, 2026-12-30 |
| O60 | Plan asynchronous I/O and an opt-in HTTP server in the standard library (§§17.6–7). Cancel v0.23.0 qualification and qualify v0.25.0 after M76. Zero allocations during service are not a requirement. | the owner, revised 2027-01-01 |
| O61 | Complete the asynchronous I/O and HTTP work first. Then develop the standard library support a GUI library such as Glutter needs (§§17.8–10). | the owner, 2027-01-01 |
| O62 | Use a UTC date and time after `alpha.` for new product alphas (§22.14). Keep the existing numbered tags. | the owner, 2027-01-02 |
| O63 | Publish every new alpha as a public GitHub prerelease and every fully qualified stable tag as a regular release once the repository is public. Create releases without a draft stage and upload the binaries and checksums separately. Reserve the Latest label for stable releases. | the owner, 2027-01-02 |
| P1 | Source files end in `.vare` | `.vm` reads as "virtual machine" |
| P2 | The message of `fail` is a constant string | data belongs in the metadata; a constant needs no memory (O11) |
| P3 | An error value is one pointer. Its route and metadata come from `context.allocator`. Without an allocator the error keeps its tag, message and function, and loses the rest | O11: a kernel fails before it has a heap |
| P4 | A local error is freed when its block ends, unless it was passed on, sent or stored (§9.6) | handling an error should need no `free` |
| P5 | `fail e` passes on an error that a variable holds | `try` covers only a call |
| P6 | No wrapping of an error, no cause, no `Join` in 0.1 | every Varemara function already returns a tagged error; a C error code goes into the metadata |
| P7 | One rule to match a route, destiny's: whole names (§8.5) | `errors` matches any substring; two rules in one language would be a trap |
| P8 | The route of an error starts below whoever reads it (as `errors`). The route of a leaf starts at the function that set `context.fate` (as `destiny` with `Here`) | ported from the two libraries |
| P9 | `resume p { }` leaves the function that contains it out of the routes below | `Here` on a fork in `destiny` |
| P10 | `[]T` is a view, `[dynamic]T` grows and remembers its allocator; no operator and no conversion allocates | Odin's types; `append` on a shared Go slice cannot be freed correctly without a collector |
| P11 | `defer` runs at the end of its block, as in Odin | Go's `defer` in a loop needs memory per call (O11) |
| P12 | `new` and `make` panic when the allocator has no memory; `p, ok := new(T)` does not | Go's short form, and a kernel can check |
| P13 | A closure uses the variables around it where they are, on the stack, and is valid while they are. `clone` makes a copy that lives longer (§5.2) | closures without hidden memory (O19, O21) |
| P14 | Not in 0.1: struct embedding, `recover`, `goto`, `init` functions. Never: reflection. (Changed by O35 on 2026-12-12: embedding, `init` and reflection come with M37 to M40, §24; `recover` and `goto` stay out) | to finish a first version; the owner does not want reflection |
| P15 | (now an owner decision, kept under this number) Channels, and waiting on several of them, are a generic type of the library (`sync.Chan[T]`), not syntax: no `chan`, `select` or `<-` | the owner's choice; with `go` gone and generics in, the language needs no concurrency of its own |
| P16 | A map is read in the order its keys were added | the rules of a game that range over a map stay deterministic, which destiny's tape needs |
| P17 | For every type that is printed or encoded, the compiler writes a description of its shape (its fields, their names, offsets and tags). `fmt`, `encoding/json`, `encoding/binary` and `reflect` (§24.6) walk it; a program reaches it through `reflect` and through nothing else | the tape, the dump and the log need JSON, `fmt` needs `%v`, and there is no reflection |
| P18 | Slice and array indexes are checked; a build can turn the checks off | as Odin |
| P19 | A stack trace has the file and line of each function and of the `fail`, not of each call | a line per call would cost a store per call |
| P20 | What a program does is defined by this document, never by a backend (§7.1) | two backends must give the same program the same behaviour |
| P21 | The runtime is written in Varemara. Only a thin layer to the system differs: Linux system calls, the C library, or what a freestanding program supplies (§16.6) | one runtime for both backends; a native build needs no C |
| P22 | The compiler has its own assembler for `.s` files, used by both backends (§14.3) | a runtime and a kernel need a few instructions no statement produces; one syntax |
| P23 | A function declared with `//vare:extern` or `//vare:export` takes and returns only numbers and pointers | C's rules for structs passed by value differ per system and are a large part of a backend |
| P24 | The native backend uses the C calling convention of the system for every function, passing every value that is not a number or a pointer by its address, and writes a static executable itself; a program that links C is linked by the C compiler | calling C needs no translation; C's rules for structs in registers are not needed; no linker runs for a pure Varemara program |
| P25 | The first native target is Linux on x86-64. Its first version writes function names into the executable and no other debug information; M43 adds the debug information of §25.5 | the owner's machine; a route already names the functions |
| P26 | Go's library is ported in tiers (§17), with two fixed conventions: what a function returns in new memory comes from its allocator parameter and the caller frees it; a result of type `error` becomes `cant` with tags named after Go's errors | the whole library is larger than the compiler; Go's code never frees, so every function is reviewed for memory |
| P27 | The last parameters of a function may have default values, evaluated by the caller at each call (§6) | O19 needs `a mem.Allocator = context.allocator`; Odin has the same |
| P28 | A generic function or type is compiled once per set of type arguments. Constraints are Go's | no boxing and no hidden memory; costs compile time |
| P29 | A value put into an interface is copied to a hidden variable of the function that does it; the interface is valid while that function runs. (Confirmed by the owner on 2026-12-12, O49) | Go copies to the heap; this copies to the stack (O19) |
| P30 | The functions of `thread` and `sync` are not steps of a route | as both libraries leave Go's runtime and `sync` out: a route does not change when a call becomes concurrent |
| P31 | A generic function or type is checked once for each set of type arguments it is used with. One that is never used is only parsed | far simpler than Go's checking of the generic body, and every program that Go accepts is accepted |
| P32 | The layout of every built-in value and of what the runtime shares with compiled code is fixed in §21, the same for both backends | two backends and a runtime in Varemara must agree byte for byte |
| P33 | Go's package `context` is not ported: its name is a keyword here. Cancelling and deadlines ride in the implicit context (`context.cancel`, package `cancel`), and Go's `...Context(ctx, ...)` functions lose that parameter (§17.3) | what Go passes down by hand is what the implicit context is for |
| P34 | A struct field may have a tag, a string after its type, as in Go. Only the compiler reads it, for `encoding/json` | Go's library and its users write `json:"name"` |
| P35 | A vector type is `simd.<element>x<count>`, 128 or 256 bits wide, the same on every target; the operators work element by element; a target without the instructions gets a loop (§5.4) | one source for SSE2, AVX2 and NEON, as Odin, Zig and Go's own `simd` do it; raw instructions per processor would make every function of the library exist once per processor |
| P36 | A program runs on every processor of its target. Instructions that only some have are used in a function marked `//vare:cpu`, which the program calls after `cpu.Has` said yes; `-cpu` raises what the whole program may assume (§5.4) | one executable for old and new machines, and a library that picks the fast code when it runs |
| P37 | `testing.B` and `varemara test -bench`, in Go's shape and with Go's output (§15) | O28 needs measurements: SIMD code stays only where it is measured faster |
| P38 | The instructions that processors have for AES, carry-less multiplication and SHA are functions of `simd`, behind `cpu.Has` (§5.4) | `crypto/aes` with GCM, `hash/crc32` and the SHA hashes are many times faster with them, and TLS is mostly these |
| P39 | A rule of this specification has an identifier without a meaning, `VR-0412`, as a mark in this file that a reader does not see, and a test names the rules that it covers in a comment `// covers:` (§22.2) | an identifier that says where a rule stands changes when the rule moves; a list in another file loses its place when a sentence is edited |
| P40 | `-cover` with the modes `statement`, `decision` and `mcdc`. The counters are added in the lowered form; a decision of more than six conditions is not measured (§22.3) | one place for both backends, whose counts can then be compared; six conditions are 64 ways through a decision, one word |
| P41 | The flag of the owner's "qualified mode" is `-checked`: no change for speed, only documented shapes of code, vectors as loops, no cache, and the lowered form handed over as a file that the backend and the validator both read (§22.4) | O30: a flag must not claim what only an assessor can say; and each of the others takes something out of what has to be trusted |
| P42 | The validator of a build is a program of its own, `varecheck`, that imports nothing of the compiler. It compares terms and proves nothing with a solver; what it cannot show fails the build (§22.5) | a backend that does not optimize can be checked by comparing, and a validator that anybody can read is worth more here than a strong one |
| P43 | The safety profile is `profile safety` in `vare.mod` or `-profile safety`, with the rules SP-1 to SP-11 and the directives `//vare:startup`, `//vare:stack` and `//vare:noreturn` (§22.8) | the rules that a compiler can check, and no rule that it cannot |
| P44 | `varemara stack` and `-stack-limit`; through C the frames are the ones that the C compiler reports. `-flow` writes the calls and the loops for a tool that works out times, and the compiler says nothing about time (§22.9) | the compiler knows its own frames and nobody else's; the limits of loops are in the source, where only the compiler sees them |
| P45 | The panic handler is a function with `//vare:panic`, and takes the place of `vr_os_panic` (§22.10) | one way to say what a program does when it cannot go on, with rules that the compiler checks |
| P46 | A release is signed with `ssh-keygen -Y sign`, by the agent that holds the owner's key. Two Go toolchains are two releases of Go (§22.13) | no tool to install, and the script needs only the public key; no other Go compiler builds this code |
| P47 | The floors: 90% of the statements of each package of the compiler, 90% of the mutants of a backend, every decision of the runtime covered or listed, 200 random programs in the tests. A floor only goes up (§22.3, §22.7, §22.8) | numbers to start from, which the owner may change |
| P48 | The rules of strict C are SC-1 to SC-12, each checked by a test that reads the C or by the C compilers; what cannot keep a rule is a listed exception. The checked mode writes strict C when it goes through C (§22.4, §22.11) | rules that a test can check; and the validator then reads one small subset of C, without jumps |
| P49 | A phone is reached through a library with functions of C (`-lib static`, `-lib shared`, with a header), and the compiler has no package for the screen of a system (§23) | what Go and Rust do; a screen is written with the system's own tools, which change every year |
| P50 | Every new system is built through C first, with the system's own C compiler, and natively after that: arm64 for Linux and Android, then macOS with executables that the compiler writes and signs itself (§23.1) | the whole library works on a system before a backend is written for it (O17), and the fast builds of O1 are there for a Mac |
| P51 | The name of a file says its layer, its system and its processor; Android has the files of Linux and iOS those of macOS, as in Go. The layer of system calls is `_sys` (§23.2) | Go's files for each system are ported by their names |
| P52 | Android from version 9 (API 28), macOS from 12, iOS from 15, Windows from 10; no Android of 32 bits (§23.1) | the functions of the system that the library needs are there from these versions on; a word of 32 bits (§21) is that of WebAssembly alone |
| P53 | `reflect` is Go's package without what makes types or functions while a program runs, and only a program that imports it carries what it needs (§24.6) | making code at run time needs a compiler in the program; the size of every other program stays |
| P54 | A file says which builds it is for in a line `//vare:build`, with Go's grammar, and `-tags` gives the user's words (§24.4) | Go's files carry such lines, and they are ported with them |
| P55 | Debug information is DWARF; `build` writes it, `run` and `test` do not (§25.5) | every debugger reads it; the builds that are made a hundred times a day stay fast |
| P56 | A dependency is a git repository with a tag as its version; the choice of versions is Go's; `vare.sum` holds hashes; a build never fetches; there is no server of Varemara's (§25.7) | nothing to run and to trust but the repositories themselves, and a build that is the same tomorrow |
| P57 | The language server, the formatter, the linter and the playground are commands of `varemara`; the playground runs on the user's own machine (§25) | one command to learn; a public playground is a service for somebody to run, not a part of a compiler |
| P58 | WebAssembly is built through C, with a word of 32 bits and without threads (§23.1) | the modules that browsers and runtimes take everywhere have 32 bits; a native backend for them is a later question |
| P59 | Windows is reached through the libraries of the system, built with MinGW-w64, and tested under Wine; RISC-V gets its native backend first (§23.1) | the tools that this machine has; a native program for Linux needs no files of the other system |
| P60 | The tools stand on the compiler's front end ported to Varemara as packages of the library (`vare/...`), which a test compares with the compiler's own on every file; the compiler builds a tool on first use and keeps it in the cache (§25) | O38: a formatter needs a parser and a linter a checker, in the language of the tool; and one program to install stays one program |
| P61 | A tree is freed only when nothing can still grow on it; the values of a leaf are never pointers, which the language has always said (§9.2, §10.2) | the owner asked on 2026-12-12 whether a pointer on an event is a danger: the only pointer is the tree itself |
| P62 | In the library an outcome is grown once, by the function that calls the layer, behind the call that succeeded; a value never carries content (§17.5) | one leaf for one thing that happened; and a recording is a file that travels |
| P63 | The JSON of an error and of a tree is the one that the Go packages `rm4n0s/errors` and `rm4n0s/destiny` write; the function that reads an error is `errors.FromJson`, in a package of Varemara's own (§9.8) | a Go program and a Varemara program hand each other their errors; and the Go package has the function under that name |
| P64 | An error from outside has the program's tag when the program has exactly one tag of that name at that function, and otherwise a tag of its own that equals no other and lives as long as the error. What is read is limited in size (§9.8) | a `switch` on the tag goes on working across two programs built from the same code; and nothing from outside may stand for a tag that the program did not declare, or take memory without end |
| P65 | In generic code a call of a method that cannot fail may be written as a call that can (`try`, `v, err :=`, `_ =`), so that one body serves a type argument whose method has `cant` and one whose method has none (§26.2) | O43 lets both kinds satisfy one constraint, and a copy of a generic function is checked with the method of its type argument (P31) |
| P66 | The outer test package exists only in the program of `varemara test`. Its tests run after those of the package, and mark the tags of the ledger as those do (§26.9) | Go's rules for `x_test`, with the ledger of §15 |
| P67 | The lock is a text file `cant.lock` beside the package, written by `varemara cant -lock`, and compared by `varemara cant -check` and by `varemara test` when the tests have passed (§26.10) | a file that a review reads, and a test that fails by itself |
| P68 | `thread.Pool` has `NewPool`, `Go`, `Wait` and `Close`. A task has the route, the allocator, the tree and the cancel token of the function that gave it, and the pool keeps the first error (§26.12) | as a thread of `thread.Start` has those of its starter (O9) |
| P69 | The checked mode writes no debug information (§22.4) | the validator accounts for every byte of the file, and the sections of a debugger are not in the lowered form |
| P70 | The compiler carries the files of the library by a written list, which a test holds to the tree (§26.8) | a pattern of Go's `embed` cannot leave the test files out |
| P71 | The fix steps that the answers start are a milestone of their own, M53, which stands before M26 and is version 0.6.1. M26 is 0.6.2, and the versions behind it go up in the order of the work (§18) | M26 goes through every package of the library and writes the guides: after the fixes it does that on the signatures that stay; and a version that is published later has the higher number |
| P72 | M54 and M55 follow M41. M56 to M59 follow M42 (§18). Test history is opt-in. Ownership contracts are comments read by `vet` (§27) | Diagnostics can start now. The checks share the source tools of O38 and keep existing programs valid |
| P73 | M60 to M64 follow M43. Count distinct routes from each selected production function. Use asserted routes for the default policy and preserve the tag ledger (§28) | reuses the tools of M42 and source positions of M55. A test of one caller cannot cover another caller by sharing a tag |
| P74 | It changes P73. A call with several functions behind it ends a route; what a test ran through it is shown and not counted. A test that enters below `main` counts from there down. A tag of a function that no test reaches counts in a threshold as a route that did not run (§28.9) | the combinations of wrappers are no ways of a program, and taking a test away must not raise a percentage |
| P75 | `varemara transpile` exports a source tree with CMake build instructions and optional Varemara line mapping (§16.8) | edits survive independently of the compiler and a reader can debug the C directly |
| P76 | Compile units in parallel, cache objects by their inputs and offer link-time optimization for eligible release units (§16.8) | avoid rebuilding unrelated code and measure the cost and benefit of optimization separately |
| P77 | M66–M71 follow M52. Export first, then ordinary builds, releases and checked builds (§18) | preserve the existing checked path until the independent validator understands the new files |
| P78 | A caller drives an `io/async` loop and receives completions in batches (§17.6). | One API covers systems that report readiness and systems that report completed work. |
| P79 | Add `Server.Async`, `ServeMux.HandleCant` and `Server.ErrorHandler` to `net/http` (§17.7). | Keep existing handlers and routing. Separate socket waits from work that can block. |
| P80 | Start with native calls, thread identity, mapped files and event delivery (§17.8). Use typed C adapters for calls through loaded symbols. | Reuse the calling conventions and callback support of §§13–14. |
| P81 | Provide embedded files, text and image primitives and host interfaces (§§17.9–10). Keep Glutter in its own module. | Applications can use these packages independently of a window system or widget toolkit. |

## 3. A tour

The examples the owner approved, with `resume` and `branch()` as decided in O12, and with threads from the library (O10).

### 3.1 The Error Handling Challenge

```go
package main

import (
    "fmt"
    "math/rand"
)

func f1() cant AccountIsEmpty, InvestmentLost {
    if rand.Intn(2) == 0 {
        fail AccountIsEmpty("account is empty")
    }
    fail InvestmentLost("investment lost")
}

func f2() cant { try f1() }
func f3() cant { try f1() }

func f4() cant {
    if rand.Intn(2) == 0 {
        try f2()
    } else {
        try f3()
    }
}

func main() {
    err := f4()
    switch err {
    case f4->f2->f1.AccountIsEmpty:
        fmt.Println("Aand it's gone")
    case f4->f3->f1.InvestmentLost:
        fmt.Println("The money in your account didn't do well")
    default:
        fmt.Println("This line is for bank members only")
    }
    fmt.Println(err.Trace())
}
```

### 3.2 A service, and the test of its route

```go
func (r *UserRepo) Save(u *User) cant UserAlreadyExists, InsertFailed {
    if r.db.EmailExists(u.Email) {
        fail UserAlreadyExists("email already used", email: u.Email)
    }
    rc := sqlite.Step(r.insert) // a C library
    if rc != sqlite.DONE {
        fail InsertFailed("insert failed", code: rc)
    }
}

func (s *UserService) CreateUser(email string) cant {
    u := User{Email: email}
    try s.repo.Save(&u)
}

func TestRejectsDuplicateEmail(t *testing.T) {
    svc := newService(withUser("a@b.c"))
    err := svc.CreateUser("a@b.c")
    if !err.HasRoute(UserService.CreateUser->UserRepo.Save.UserAlreadyExists) {
        t.Errorf("unexpected path: %s", err.Route())
    }
}
```

### 3.3 Memory

```go
func (w *World) SpawnOrc(pos Vec2) *Orc {
    o := new(Orc) // from context.allocator
    o.pos = pos
    w.orcs = append(w.orcs, o) // w.orcs is a [dynamic]*Orc
    return o
}

func main() {
    arena := mem.NewArena(64 * mem.MB)
    defer arena.Destroy()
    context.allocator = arena.Allocator()

    w := NewWorld()
    for !w.done {
        w.Step(readInput())
        freeAll(context.temp) // the scratch memory of one frame
    }
}
```

### 3.4 Outcomes

```go
func (w *World) Step(in Input) {
    context.fate = w.fate // routes start here
    w.player.act(w, in)
    for _, o := range w.orcs {
        o.think(w)
    }
    w.fate.Tick()
}

func (o *Orc) hurt(w *World, damage int) grows Damaged {
    o.hp -= damage
    grow Damaged(orc: o.id, hp: o.hp)
    if o.hp <= 0 {
        o.die(w)
    }
}

func run(n *node, o *Orc) bool grows Succeeded {
    branch(n.name) // "Root", "Flee", "Strike"...
    // ...
    grow Succeeded(orc: o.id)
    return true
}
// World.Step->Orc.think->Root->Fight->Strike.Succeeded
```

### 3.5 Threads and later frames

```go
import "thread"

func (s *Service) Run() cant {
    t := try thread.Start(func() cant {
        try s.worker()
    })
    fail t.Join() // passes the thread's error on when it is not nil
}
// Service.Run->Service.Run.func1->Service.worker->Service.load.LoadFailed

w.events = append(w.events, event{cause: here()})

for _, e := range w.events {
    resume e.cause {
        w.door.onQuestCompleted(e)
    }
}
// ...->Quest.onKill->Door.onQuestCompleted.Unlocking
```

### 3.6 A kernel

```go
package kernel

//vare:export kmain
func kmain() {
    // no context came in: no allocator, no fate, an empty route
    context.allocator = bootPool.Allocator() // a pool over a static array
    err := boot()
    if err != nil {
        console.Print(err.Route()) // boot->Vfs.Mount->Ext2.readSuper.BadMagic
        halt()
    }
}

func boot() cant {
    try vfs.Mount("/")
    sched.Start()
    t := try thread.Start(shell.Run) // a kernel thread, through the thread layer the kernel supplies
    t.Detach()
}

//vare:extern inb
func inb(port uint16) uint8

//vare:export isr_keyboard
func isrKeyboard() {
    keyboard.push(inb(0x60))
}
```

### 3.7 Naming the allocator

```go
o := new(Orc)                 // context.allocator
o := new(Orc, arena)          // this allocator
s := make([]int, n, arena)
m := make(map[string]int, arena)

func ToUpper(s string, a mem.Allocator = context.allocator) string

up := strings.ToUpper(name)        // context.allocator
up := strings.ToUpper(name, arena) // this allocator
```

### 3.8 `any`, and a tag of an interface

```go
func Println(args ...any) {
    for _, a := range args {
        switch v := a.(type) {
        case int:
            writeInt(v)
        case string:
            writeString(v)
        case Stringer:
            writeString(v.String())
        }
    }
}

type Reader interface {
    Read(p []byte) int cant EOF
}

func (f *File) Read(p []byte) int cant EOF, ReadFailed {
    n := sysRead(f.fd, p)
    if n == 0 {
        fail EOF("end of file")
    }
    if n < 0 {
        fail ReadFailed("read failed", errno: -n)
    }
    return n
}

n, err := r.Read(buf)
switch err {
case Reader.Read.EOF: // the EOF of any Read, whichever type r holds
    return
}
```

### 3.9 A closure

```go
func (w *World) SortByDistance(pos Vec2) {
    sort.Slice(w.orcs[:], func(i, j int) bool {
        return dist(w.orcs[i].pos, pos) < dist(w.orcs[j].pos, pos)
    })
}
```

### 3.10 Generics

```go
func Map[T, U any](s []T, f func(T) U, a mem.Allocator = context.allocator) []U {
    out := make([]U, len(s), a)
    for i, v := range s {
        out[i] = f(v)
    }
    return out
}

type Stack[T any] struct {
    items [dynamic]T
}

func (s *Stack[T]) Push(v T) {
    s.items = append(s.items, v)
}

names := Map(w.orcs[:], func(o *Orc) string { return o.name })
defer free(names)
```

## 4. Source

### 4.1 Files, packages, modules
- A source file ends in `.vare` and is UTF-8; a file whose name starts with a dot is none, whatever its ending (macOS writes a `._main.vare` beside `main.vare` on some disks).<!--VR-0001 front--> A file that ends in `_test.vare` is a test file: it is read only by `varemara test`, and belongs to the package of its directory or, with `package x_test`, to the outer test package of the directory (§15).<!--VR-0002 front-->
- A directory is a package, as in Go.<!--VR-0003 front--> The files of a package start with `package name`.<!--VR-0004 front--> The package `main` has the function `main` and makes a program.<!--VR-0005-->
- The root of a module holds a file `vare.mod` with the line `module <path>`.<!--VR-0006 front--> An import path is the module path followed by the directory, or the name of a package of the standard library.<!--VR-0007 front-->
- **`vare.mod`** (step 44.1) has empty lines, comments (`//` to the end of the line) and these lines: `module <path>`, once;<!--VR-0008 front--> `require <path> <version>`, or a block `require ( ... )` with one `<path> <version>` in each line, a module once;<!--VR-0009 front--> `replace <path> => <directory>`, or a block, which takes the module at that path, in every version, from a directory (one that is not absolute is taken from the root of the module that has the line);<!--VR-0010 front--> `unsafe <import path> [<import path> ...]` and `profile <name>`, the two lines of the safety profile (§22.8).<!--VR-0011 front--> A line that is none of these is a diagnostic at its line, and so is every other that is wrong (a path that is no path, a version that is none, a module required or replaced twice, a block that is not closed);<!--VR-0012 front--> the file is read to its end, and the module is then the directory of the file under its own name.<!--VR-0013 front--> A version is `vMAJOR.MINOR.PATCH`, numbers without a leading zero, with an optional `-` and dot-separated parts of letters, digits and `-`;<!--VR-0014 front--> `v1.2.3-rc.1` is lower than `v1.2.3`, and the order is that of semantic versioning (the build metadata `+...` is not a part of a version here).<!--VR-0015 front-->
- A name that starts with an upper-case letter is exported, as in Go.<!--VR-0016 front-->
- A file that ends in `.s` in a package directory is assembly in Varemara's own syntax (§14.3) and is part of the package.<!--VR-0017--> Its name ends in the processor it is for: `stubs_amd64.s`.<!--VR-0018 front-->
- **The name of a file can say which builds have it** (§23.2): it can end in a layer to the system, a system and a processor, each with `_` in front and in this order, and the file (`os_libc_linux.vare`, `cpu_arm64.vare`) belongs only to a build that has all of them.<!--VR-3286 front--> The standard library uses this; a program may.<!--VR-0020 front-->
- A file with the layer `_libc`, `_sys` or `_freestanding` in its name belongs only to a build with that layer to the system (§16.6).<!--VR-0019 front--> The layer follows from the build: the C library's for every build through C and for a native build of a program that uses C, that of the system calls for any other native build.<!--VR-0021--> A file with `_hosted` belongs to every build but a freestanding one (§13).<!--VR-0022 front-->
- An assembly file belongs only to a build for its processor, `_amd64.s`; its layer and its system can stand in front of it, `_sys_linux_amd64.s`.<!--VR-0023 front-->
- A package under a directory named `internal` can be imported only from the tree that holds that directory, as in Go.<!--VR-0024 front--> The directory `internal` of the standard library (`internal/strconv`, `internal/bytealg`) is for the packages of the library alone: a program that imports one of its packages gets a diagnostic at the import.<!--VR-0025 front-->
- Files that end in `.c` and `.h` in a package directory are C, built by the C compiler and linked with the package.<!--VR-0026--> A program with such a package needs a C compiler (§14.2).<!--VR-0027 front-->

### 4.2 Lexical elements
As in Go: comments, semicolons that the lexer inserts at the end of a line, identifiers, integer, floating-point, rune and string literals, and the operators.<!--VR-0028 front--> Added: the token `->`, which joins the steps of a route (§8.6), and, as in Go, the imaginary literal: an integer or a floating-point literal followed by `i` (`2i`, `0.5i`, `1e3i`, `0x1p-2i`; a leading `0` without a prefix is decimal in one, so `0123i` is `123i`), whose type is an untyped complex constant (§24.5).<!--VR-0029 front--> Removed: the operator `<-`.<!--VR-0030 front-->

### 4.3 Keywords
28, none of which can be used as a name:<!--VR-0031 front-->

```
break     case      const     continue  default   defer     else      fallthrough
for       func      if        import    interface map       package   range
return    struct    switch    type      var
cant      fail      try       grows     grow      resume    context
```

Go's `go`, `chan`, `select` and `goto` are not keywords and have no meaning.<!--VR-0032 front-->

### 4.4 Predeclared names
- Types: `bool byte rune int int8 int16 int32 int64 uint uint8 uint16 uint32 uint64 uintptr float32 float64 complex64 complex128 string any comparable error tag route place`<!--VR-0033 front-->
- Constants: `true false nil iota`<!--VR-0034 front-->
- Functions: `new make free freeAll clone append len cap copy delete min max clear complex real imag panic print println here branch`<!--VR-0035 front-->

**`min`, `max` and `clear`** (O35) are Go's:

```go
lo := min(a, b, 10)
hi := max(x, 0.5)
clear(seen)   // a map: no key is left, and its memory stays
clear(row)    // a slice or a dynamic array: every element is zero, the length stays
```

- `min` and `max` take one or more values of one ordered type (integers, floats, strings), untyped constants among them taking that type;<!--VR-0036 front--> one call with several results gives all of them, `min(f())`.<!--VR-0037--> Of constants the result is a constant.<!--VR-0038 front--> With a NaN the result is NaN, and of the two zeros `min` gives the negative one and `max` the positive one (for values that are not constants: a constant `-0.0` is plain zero, as in Go).<!--VR-0039--> A string that they return is one of the arguments: nothing is allocated.<!--VR-0040-->
- `clear` takes a map, a slice or a dynamic array;<!--VR-0041 front--> an array is cleared as `a[:]`.<!--VR-0042--> It frees nothing and allocates nothing: what an element or an entry pointed to is still there, and an error in one is not freed (§9.6).<!--VR-0043--> A nil map, slice or array is fine.<!--VR-0044--> A key of a map that is not equal to itself, a NaN, goes with the others, and a `range` over a map that is cleared goes on with the keys that are added behind the `clear`.<!--VR-0045-->

`print` and `println` write their arguments to the standard error output without allocating, as in Go;<!--VR-0046--> they exist for the first programs and for debugging. `println` puts a space between its arguments and a new line after them;<!--VR-0047--> one call with several results gives all of them, `println(f())`.<!--VR-0048--> They write a truth value, an integer, a float, a string, a pointer (in base 16), a complex number (as Go's runtime writes one: `(1+2i)`, `(-0-0i)`, `(+Inf-Infi)`, `(1+NaNi)`, the two parts as floats, the second always with its sign, the parts of a `complex64` as `float32`), a slice (`[len/cap]` and the address of its elements), an interface (its two words in base 16, `(0x0,0x0)` for one that holds nothing), a function value (the address of its code), an error (its route for the function that prints it, then `: ` and its message; `nil` for no error), a tag (its function and its name, `UserRepo.Save.UserAlreadyExists`; nothing for the zero value), a route (its text) and a place (its route, `World.Step->Quest.onKill`; `nil` for none); a struct or an array is written field by field by the program.<!--VR-0049--> A float is written as the shortest number that reads back as the same value of its type, as Go writes it since 1.27 and as `strconv.FormatFloat(v, 'g', -1, 64)` does (32 for a `float32`): `1.5`, `0.1`, `1e+21`, `-0`, `+Inf`, `NaN`.<!--VR-0050--> (Until the package `strconv` was part of the library, with step 11.9, it was written with seven digits and an exponent, `+1.500000e+000`.) The text is made by the package `internal/strconv`, in an array of the function that writes it: a program that prints a float has that package without importing it (§16.6).

When the variable `VAREMARA_PRINT_FD` of the environment is `1` at the start of the program, `print` and `println` write to the standard output.<!--VR-0051--> The runtime reads it once.<!--VR-0052--> It is for the tests of the compiler, which compare one stream; the message of a `panic` goes to the standard error output either way.<!--VR-0053-->

### 4.5 Directives
A comment that starts with `//vare:` directly above a declaration (`//vare:build` alone may have empty lines behind it):

| Directive | On | Meaning |
|---|---|---|
| `//vare:export [name]` | a function | it has the C name `name`, the C calling convention, and receives no context (§13.2) <!--VR-0054--> |
| `//vare:extern [name]` | a function without a body | it is a function of C or of an assembly file, with that name (§14) <!--VR-0055--> |
| `//vare:variadic <n>` | a function with `//vare:extern` | the C function takes a variable number of arguments behind its first n parameters (§14.1) <!--VR-0056--> |
| `//vare:import <module> <name>` | a function without a body, for a target of WebAssembly (from M46 on) or of Windows (from M48 on) | it is a function that the host of the module gives it, under that module and name; on Windows a function of a library of the system, `kernel32.dll` (§14.6) <!--VR-0057--> |
| `//vare:link <flags>` | a package clause | flags for the linker, e.g. `-lsqlite3` <!--VR-0058--> |
| `//vare:include <header>` | a package clause | the C header that declares the package's `//vare:extern` functions and variables (§14.5) <!--VR-0059 front--> |
| `//vare:embed <path>` | a package variable of type `string` or `embed.FS` declared alone without an initializer | include a file of the package as data (§17.9) <!--VR-3535 front--> |
| `//vare:hosted` | a package clause | the package needs an operating system: importing it is a mistake for `-target freestanding/...` (§13.1) <!--VR-0060 front--> |
| `//vare:packed` | a struct type | no padding between the fields <!--VR-0061--> |
| `//vare:union [C-type]` | a struct type definition | its fields share storage with the layout of a C union (§5) <!--VR-3509 front--> |
| `//vare:nostep` | a package clause, in the standard library only | the functions of the package are not steps of a route (P30) <!--VR-0062--> |
| `//vare:build <expression>` | a file, before the package clause | the builds that the file is for (§24.4) <!--VR-3300 front--> |
| `//vare:cpu <features>` | a function | the function may use instructions that only some processors of the target have, e.g. `avx2` (§5.4) <!--VR-0063--> |
| `//vare:caller` | a function or a method with a body, without type parameters | a call of it by its name tells it where the call stands: `runtime.Caller()` gives the file and the line, once (below) <!--VR-0064--> |
| `//vare:startup` | a function | the function runs while the program starts: only such a function names the heap or starts a thread in the safety profile (§22.8) <!--VR-0065 front--> |
| `//vare:stack <bytes>` | a function without a body | how much stack the function of C or assembly uses, for `varemara stack` (§22.9) <!--VR-0066 front--> |
| `//vare:noreturn` | a function without a body | the function does not return (§22.10) <!--VR-0067--> |
| `//vare:panic` | a function of the package `main` | the function is the panic handler of the program (§22.10) <!--VR-0068--> |

**`//vare:caller`.** `t.Errorf` shows the line of the test that called it. A function with the directive is told that line: every call of it by its name stores the address of a `runtime.CallSite`, constant data with the file and the line of the call, in the context first (§21), and `runtime.Caller() (file string, line int)` reads it and takes it away.<!--VR-0069--> The file is named as a trace names it (§9.3).<!--VR-0070--> A deferred call is told the place of its `defer` statement.<!--VR-0071--> A call through a function value, a method value or an interface tells nothing, and `Caller` then gives `""` and 0.<!--VR-0072--> A function with the directive asks before it calls another one that has it.<!--VR-0073--> The function that has the call is on the route (§8.1): `runtime.CallerFunc(skip int) *FuncDesc` gives the function that asks for 0, the one that called it for 1, and so on, and nil when the route has no such function or goes on in a place (§8.4), as the route of a thread and of a `resume` block does;<!--VR-0074--> `log/slog` writes its name.<!--VR-0075-->

## 5. Types

As in Go, with these differences.<!--VR-3134 front-->

- **Numbers.** `int` and `uint` have the size of a pointer: 64 bits, and 32 bits for WebAssembly (§21).<!--VR-0076--> A constant is one of the `int`, the `uint` and the `uintptr` of the target: `var n int = 1 << 40` is a mistake where an `int` has 32 bits, and right elsewhere.<!--VR-3366 front--> Integer arithmetic wraps around.<!--VR-0077--> `complex64` and `complex128` are Go's (§24.5): two floats of 32 or 64 bits.<!--VR-0078-->
- **`string`** is a pointer and a length: an unchangeable view of UTF-8 bytes.<!--VR-0079--> It does not say who owns the bytes. `a + b` is allowed only between constants;<!--VR-0080 front--> a string is built with the package `strings` or `fmt`, whose functions say which allocator they use.
  - `len(s)` is the number of bytes, a constant for a constant string.<!--VR-0081--> `s[i]` is the byte `i`, a `byte` value that cannot be assigned to and has no address;<!--VR-0082 front--> an index outside the string is a panic.<!--VR-0083--> `s[a:b]` is a string of the bytes from `a` to `b`, the same bytes and no copy;<!--VR-0084--> it may cut a character in two;<!--VR-0085--> `0 <= a <= b <= len(s)` or it is a panic (`slice bounds out of range [4:2] with length 5`).<!--VR-0086--> A string has no third index and no `cap`.<!--VR-0087 front-->
  - Strings are compared with `==`, `!=`, `<`, `<=`, `>`, `>=` by their bytes;<!--VR-0088--> a string that is the start of another comes first.<!--VR-0089-->
  - `for i, r := range s` gives the index of the first byte of every character and the character, a `rune` decoded from UTF-8.<!--VR-0090--> Bytes that are no UTF-8 (a wrong first byte, a character that is cut off or written longer than needed, half of a UTF-16 pair, a character past U+10FFFF) are the character U+FFFD, one for each byte, as in Go.<!--VR-0091-->
  - `byte` is `uint8` and `rune` is `int32`.<!--VR-0092 front--> `string(r)` exists for a constant number only;<!--VR-0093 front--> `string(n)` of a variable, `[]byte(s)`, `string(b)` and the same with `[]rune` do not exist, because each would need memory.<!--VR-0094 front--> The package `strings` has them as functions with an allocator: `strings.Bytes(s, a)`, `strings.FromBytes(b, a)`, `strings.Runes(s, a)`, `strings.FromRunes(r, a)` and `strings.FromRune(r, a)`; the diagnostic of a conversion names the one to use.<!--VR-0095 front-->
- **Arrays** `[N]T` are values, as in Go.<!--VR-0096--> A type has at most 2^50 bytes, Go's limit on the same machines: a larger array or struct is an error where it is written, and in the instance of a generic that makes it.<!--VR-3177 front--> Where a word has 32 bits it has at most 2^31-1, the largest `int`.<!--VR-3371 front-->
- **Slices** `[]T` are a pointer, a length and a capacity: a view.<!--VR-0097--> `make([]T, n)` allocates one and `free(s)` frees it.<!--VR-0098--> A slice of an array, of a slice or of a dynamic array is a view of the same memory and is never freed.<!--VR-0099-->
- **Dynamic arrays** `[dynamic]T` grow. They hold the allocator they were first given memory by.<!--VR-0100--> `a = append(a, x)` grows `a` through that allocator, which frees or reuses the old block.<!--VR-0101--> `append` works only on a dynamic array, and its result is assigned back to it.<!--VR-0102 front--> `a = a[:n]`, with the same dynamic array on both sides and no lower bound, sets its length and keeps its memory.<!--VR-0103--> The zero value is empty and takes `context.allocator` at the first `append`.<!--VR-0104--> `free(a)` frees it.<!--VR-0105-->
  - **`append`** stands only in a statement of its own whose left side is written as its first argument: `a = append(a, x)`, `w.orcs = append(w.orcs, o)`.<!--VR-0106 front--> The array is worked out once and changed where it is.<!--VR-0107--> `append(a, x, y)` adds several values, and `append(a, s...)` the elements of a slice or of a dynamic array with the same element type, of `a` itself too, or the bytes of a string when the elements are bytes.<!--VR-0108--> The values are worked out before the array grows, so one of them can be an element of it.<!--VR-0109--> A slice does not grow: `append` of one is a diagnostic.<!--VR-0110 front-->
  - **Growth.** When the array is full its capacity doubles;<!--VR-0111--> it starts at four and is never less than what is needed.<!--VR-0112--> The first block is one `Alloc` of the allocator, every later one a `Resize`.<!--VR-0113--> No memory is a panic (`out of memory`).<!--VR-0114-->
  - **Reading** is as for a slice: `a[i]` is an element with an address, checked against the length (§11.5);<!--VR-0115--> `len`, `cap`, `range` and `copy` work;<!--VR-0116--> `a[i:j]` is a `[]T`, a view of the array's memory that is good until the array grows or is freed.<!--VR-0117--> A dynamic array is not a slice and is not converted to one: `a[:]` is the view of all of it.<!--VR-0118 front-->
  - **The length.** `a = a[:n]` sets the length to `n`, which is at most the capacity (otherwise a panic).<!--VR-0119--> The elements between an old shorter length and `n` are what the memory held.<!--VR-0120--> No other slice expression is assigned to a dynamic array.<!--VR-0121 front-->
  - **`make([dynamic]T)`** takes a length, a capacity and an allocator after the type, each of which can be left out: `make([dynamic]T)`, `make([dynamic]T, n)`, `make([dynamic]T, n, cap)`, and each with an allocator as the last argument.<!--VR-0122--> The array holds that allocator, or the one of the context, from then on.<!--VR-0123-->
  - **nil** is the zero value: no memory and no allocator.<!--VR-0124--> A dynamic array is compared with nil only.<!--VR-0125 front--> An array from `make` is not nil, also when it is empty.<!--VR-0126-->
  - **`free(a)`** gives the memory back to the allocator that the array holds and leaves `a` as its zero value, so `a` is a variable or a field, and `free` takes no allocator for it.<!--VR-0127--> A deferred `free(a)` frees the array as it is when the block ends, not as it was at the `defer` statement.<!--VR-0128-->
  - **A copy** of a dynamic array (an assignment, an argument) has the same memory and a length of its own, as a copy of a Go slice has.<!--VR-0129--> A function that appends takes a pointer to the array, or returns it. Only one of the copies is freed.
  - **A literal** `[dynamic]T{x, y}` is the array with those elements, in memory from `context.allocator` (see maps, below);<!--VR-0130--> an empty one is nil.<!--VR-0131-->
- **Maps** `map[K]V` hold their allocator like a dynamic array.<!--VR-0132--> `m[k] = v`, `v, ok := m[k]`, `delete(m, k)` and `free(m)`. `range` reads the keys in the order they were added (P16).<!--VR-0133-->
  - **Keys** are of a type with `==`: numbers, strings, bools, pointers, arrays and structs of those, and interfaces.<!--VR-0134 front--> Two keys are one key when `==` says so: `+0` and `-0` are one key, and a NaN is never found again.<!--VR-0135--> A key of an interface type that holds a value without `==` (a slice) is a panic, `hash of unhashable type []int`, as the comparison is (§5.1).<!--VR-0136-->
  - **nil** is a map with no memory: it is read (`m[k]` is the zero value), measured, ranged over and deleted from like an empty one.<!--VR-0137--> **An assignment to an element makes the map** when the variable that holds it is nil, with `context.allocator`: `var m map[string]int; m["a"] = 1` works.<!--VR-0138--> A nil map that is no variable (the result of a function) has nowhere to be kept: assigning to its element is a panic.<!--VR-0139--> **A parameter is no place to keep it either:** when the map is written as the name of a parameter or of a receiver and is nil, the assignment is a panic, `assignment to entry in nil map`, as in Go.<!--VR-0140--> The map would be made in the copy that the function has, the caller would never see it, and nobody would free it.
    ```go
    func add(m map[string]int) { m["a"] = 1 }  // a panic when m is nil
    func (s Set) Add(k string) { s[k] = true } // the same: a receiver is a parameter
    ```
    A function literal has parameters of its own, and those of the functions around it are parameters in it too.<!--VR-0141--> A named result is no parameter: the map that is made goes back to the caller.<!--VR-0142--> A field of a parameter and `(*p)[k]` make the map.<!--VR-0143--> The rule holds for every assignment to an element (`m[k] = v`, `m[k] += v`, `m[k]++`, `append` to an element, one side of an assignment of several values or of a `range` with `=`), and it looks at the map when the element is stored, after what stands on the right has run.<!--VR-0144--> A map is compared with nil only.<!--VR-0145 front-->
  - **`make(map[K]V)`** takes a number of entries to have room for and an allocator after the type, each of which can be left out.<!--VR-0146--> The map holds that allocator, or the one of the context, and grows through it.<!--VR-0147-->
  - **A map is one pointer**: a copy (an assignment, an argument) is the same map.<!--VR-0148--> A map that a function puts into its parameter (with `make`) is its own: the caller does not see it.<!--VR-0149-->
  - **An element** `m[k]` is a value: the zero value when the map does not have the key.<!--VR-0150--> It is assigned as a whole (`m[k] = v`, `m[k] += 1`, `m[k]++`) and has no address;<!--VR-0151 front--> `m[k].f = v` is a diagnostic.<!--VR-0152 front--> `m[k] = append(m[k], x)` grows a dynamic array that is an element.<!--VR-0153-->
  - **`delete(m, k)`** needs no memory and never fails.<!--VR-0154--> The other entries keep their order.<!--VR-0155--> A key that is added again is added at the end.<!--VR-0156-->
  - **The hashes of the keys have a seed**, which a program on an operating system takes from the random bytes of the system when it starts, as Go seeds its maps: whoever chooses the keys of a map, the bytes of a certificate or of a message, cannot choose keys that all have one place in its index table.<!--VR-0157--> Nothing that a program does depends on a hash, since the order of a map is the order of its keys.<!--VR-0158--> A freestanding program has a fixed seed, and so has a program whose system gives no random bytes when it starts.<!--VR-0159-->
  - **`range`** reads the entries in the order in which their keys were added, also while the loop changes the map: an entry that is added comes in its turn, and one that is deleted before its turn does not come.<!--VR-0160--> So a loop that adds an entry for every entry does not end. The order is the same in every run and with every backend.<!--VR-0161-->
  - **`free(m)`** gives the memory back to the allocator that the map holds, and takes no other.<!--VR-0162--> A variable is left nil.<!--VR-0163--> A deferred `free(m)` of a variable frees the map that the variable holds when the block ends.<!--VR-0164-->
  - **A literal** `map[K]V{k: v}` is the assignments that it stands for: a literal with elements takes its memory from `context.allocator`, and is freed like any map;<!--VR-0165--> an empty one is nil.<!--VR-0166--> A constant key stands once.<!--VR-0167 front--> The same holds for a dynamic array: `[dynamic]T{x, y}` has its elements in memory from `context.allocator`, and `[dynamic]T{}` is nil.<!--VR-0168-->
- **Structs** have the layout of a C struct with the fields in the order written.<!--VR-0169--> A field may have a tag (P34).<!--VR-0170 front-->
  - **Embedded fields** (built in steps 38.1 and 38.2, §24.3). A field without a name is written as a type name `T` or a pointer `*T` to one, `T` of a package (`pkg.T`) or with type arguments (`T[A]`) as any type name is, and may have a tag.<!--VR-0171 front--> It has the name of the type (`T`), which no other field of the struct has.<!--VR-0172 front--> `T` is no pointer type and no type parameter, and `*T` is no pointer to a pointer, to an interface or to a type parameter (`**T` is a syntax error, the others are diagnostics: `embedded field type cannot be a pointer`, `... a pointer to an interface`, `... a (pointer to a) type parameter`, `... unsafe.Pointer`);<!--VR-0173 front--> a type of the language (`int`) and an interface may be embedded.<!--VR-0174 front--> A struct that holds itself by value is the mistake that it is without embedding, `invalid recursive type`;<!--VR-0175 front--> `*T` of itself is fine.<!--VR-0176 front-->
  - **The search of a name** `x.f` is Go's: the fields of the struct that `x` is, or points to, and the methods of its type come first; then the fields and the methods of the types that it embeds (an embedded pointer is followed), then those of the types that these embed, depth by depth, and the nearest one wins.<!--VR-0177--> A field and a method are found together, so a method of a type nearer than a field of the same name hides the field, and the other way round.<!--VR-0178--> A name that two members of the nearest depth have (two fields, two methods, or a field and a method), also when one type is reached by two paths, is the diagnostic `ambiguous selector x.f`;<!--VR-0179 front--> naming the embedded field first (`x.A.f`) is fine.<!--VR-0180 front--> A pointer to a pointer is not followed.<!--VR-0181--> A name that is not exported is the name of its package: the exported fields and methods of an embedded type that is not exported can be reached from another package, the type itself and what is not exported cannot.<!--VR-0182 front-->
  - **Promoted methods** (step 38.2). The methods of an embedded `T` (a struct, an interface, or a type with a name that is made of anything else, a number or a slice) are methods of the outer struct `S` with Go's rules for values and pointers: the method set of `S` has the methods of `T` with a value receiver, and with a pointer receiver only when a pointer is on the way (the embedded field is `*T`); the method set of `*S` has all of them.<!--VR-0183--> `x.m()` is the call of `m` on the embedded field, `x.A.B.m()` written out, so a method with a pointer receiver needs `x` to have an address or a pointer to stand on the way (`cannot call pointer method m on S: the value has no address`); a method with a value receiver gets a copy of the field, or what an embedded pointer points to.<!--VR-0184--> A method value `x.m` and a deferred `x.m()` work out the receiver (the field or its address) where they stand, as for any method; `S.m` and `(*S).m` are the method expressions, and the function takes an `S` or an `*S` first.<!--VR-0185--> A method of the outer type with the name hides the promoted one, and a struct type without a name has the promoted methods too.<!--VR-0186--> `S` satisfies an interface by its promoted methods, and an Itab (§21) holds, for each of them, a small function that finds the field and calls on.<!--VR-0187-->
  - **A literal** names the embedded field by the name of its type (`Meter{Counter: Counter{n: 1}}`, `Meter{Counter{n: 1}, "kWh"}`);<!--VR-0188--> a promoted field is no key (`cannot use promoted field Counter.n in struct literal of type Meter`).<!--VR-0189 front-->
  - **The layout** of an embedded field is that of a field with a name, `unsafe.Sizeof`, `Alignof` and `Offsetof` of the struct give the same numbers as for the struct with the field written with its name, and the same holds for `//vare:packed`.<!--VR-0190--> `unsafe.Offsetof(x.f)` of a promoted field is the sum of the offsets along the path, and follows no pointer (`field f is embedded via a pointer in x`).<!--VR-0191--> The place of `x.f` is the place of `x.A.B.f`, so a field of an embedded struct has an address when `x` has one, and always behind a pointer;<!--VR-0192--> a packed struct refuses the address of what lies in it, in an embedded struct too.<!--VR-0193 front--> An embedded pointer owns nothing: who frees what does not change.
  - Two struct types with an embedded field are the same type when their fields have the same names and types and the same fields are embedded;<!--VR-0194 front--> a struct with an embedded `A` is not the type of one with a field `A A`.<!--VR-0195 front-->
  - `unsafe.Sizeof`, `unsafe.Alignof` and `unsafe.Offsetof` give the numbers of that layout.<!--VR-0196--> The C that the compiler writes asks the C compiler for the same numbers, for every struct: one that would lay a struct out in another way stops the build.<!--VR-0197 c-->
  - **`//vare:packed`** above a struct type leaves out the padding: every field follows the one before it, and the struct may lie at any address.<!--VR-0198--> A field of it is read and assigned like any field, but it need not lie at a multiple of its alignment, and a pointer must (§7.1).<!--VR-0199--> So nothing takes the address of what lies in a packed struct: not `&e.offset`, not a method with a pointer receiver on a field, not a slice of an array in it, not `append`, an assignment to a map element or `free` on a dynamic array or a map in it.<!--VR-0200 front--> Each is a diagnostic that says to copy the value to a variable first.<!--VR-0201 front--> What may lie anywhere is free of this: a byte, an array of bytes, another packed struct.<!--VR-0202 front--> The packed struct as a whole has an address.<!--VR-0203 front-->
  - Two struct types are the same type when they have the same fields with the same names, types and tags, in the same order, and agree on whether they are packed and whether they are unions.<!--VR-0204 front--> A struct type without a name is assigned to and from a named type with the same underlying type, as in Go.<!--VR-0205 front--> A conversion between two struct types does not look at the tags.<!--VR-0206 front-->
  - `&T{...}` is the address of a hidden variable of the function (§11.3), as `&x` is the address of `x`.<!--VR-0207--> In the body of a loop it is the same memory in every pass, as a variable declared there is: a pointer to it is for that pass.<!--VR-0208--> The literal may be one of a slice, a dynamic array or a map too: `h := &IntHeap{2, 1, 5}`.<!--VR-0209 front--> The elements of a slice literal `[]T{...}` are such a hidden variable too, an array, one for each place in the source (§11.3), and the literal is a view of it; in the body of a loop every pass writes that array again, so a slice that an earlier pass made sees the elements of the last pass (`rows[i] = []int{i, i * 10}` in a loop leaves rows that are one array), and a loop that collects slices takes each from `make`, or collects dynamic arrays.<!--VR-3187-->
- **C unions** use `//vare:union` on a non-generic struct definition. A union has at least one named field and takes neither embedded fields nor `//vare:packed`. Members are numbers other than complex numbers, booleans, pointers, nonempty arrays of these types, or nonempty structs and unions composed of them.<!--VR-3506 front-->
  - Both backends place every member at offset zero and round the largest member size up to the largest member alignment. The C backend emits a C `union`.<!--VR-3505-->
  - A union starts with zero bytes and carries no discriminator. Writing a member replaces the part of the shared storage occupied by that member. Reading a member interprets those bytes as that member's type. The program must ensure that the bytes form a valid value of the type it reads. A union literal is empty or initializes one member by name, and a union value is copied by value within Varemara. Unions do not support equality or serve as map keys.<!--VR-3507-->
- **Pointers** `*T`. No pointer arithmetic outside the package `unsafe` (§14).<!--VR-0210 front-->
- **Functions** are values of two words: the code and the variables it uses (§5.2).<!--VR-0211--> In a route a function literal is `Outer.func1`, numbered in the order of the source.<!--VR-0212-->
- **Interfaces** are sets of methods, satisfied without a declaration, as in Go.<!--VR-0213--> `any` is the interface without methods (§5.1).<!--VR-0214 front-->
- **Type parameters** as in Go (§5.3).<!--no rule-->
- **`error`**, **`tag`**, **`route`**, **`place`** (§8, §9).<!--no rule-->
- **Zero values** as in Go: every variable starts as zero.<!--VR-0215-->
- No conversion allocates.<!--VR-0216--> `[]byte(s)` and `string(b)` do not exist;<!--VR-0217 front--> `strings` has functions for both (`strings.Bytes`, `strings.FromBytes`), and `strings.Concat` for the `+` of two strings that are no constants.

### 5.1 Interfaces and `any`
- A value of an interface type is two words: a pointer to the description of the type it holds, and a pointer to the value.<!--VR-0218-->
- Putting a pointer into an interface keeps the pointer.<!--VR-0219--> Putting any other value into it copies the value to a hidden variable of the function that does so, and the interface points to that copy (P29).<!--VR-0220--> The interface is therefore valid while that function runs;<!--VR-0221--> an interface that is kept longer holds a pointer to memory that lives longer.
  - Each place in the source that puts a value into an interface has one hidden variable.<!--VR-0222--> A place that runs again, in a loop, writes it again: an interface that the place made in an earlier pass sees the new value.<!--VR-0223--> A program that collects interfaces in a loop puts pointers into them.
  - A `return` cannot put a value that is no pointer into a result of an interface type: the copy would be gone. That is a diagnostic. A function returns a pointer in the interface, or an interface that it was given.<!--VR-0224 front-->
  - A variable of a package that starts with such a value has its copy in a hidden variable of the package, which lives as long as the program.<!--VR-0225-->
- A method of an interface is called as `x.m(...)`;<!--VR-0226 front--> on an interface that holds nothing it is a panic.<!--VR-0227--> An interface is compared with `nil`.<!--VR-0228 front--> A value of an interface type can be assigned to another interface type that asks for no more methods.<!--VR-0229 front-->
- An interface may embed interfaces (`interface{ Reader; Writer }`): its methods are the ones that it lists and those of the interfaces it embeds, each name once; a method that two of them have must have the same type, and an interface that embeds itself is a diagnostic.<!--VR-0230 front--> A struct may embed an interface (§24.3): its methods are methods of the struct, and a call of one is the call of the method of the value that the field holds, a panic when it holds nothing.<!--VR-0231-->
- `x.(T)` gives the value as a `T` and panics when `x` holds something else; `v, ok := x.(T)` does not panic: `v` is then the zero value of `T` and `ok` is false.<!--VR-0232--> `T` is a type or an interface.<!--VR-0233 front-->
  - For a type `T` that is no interface, `x` must hold exactly a `T`: an `int` is no `int8`, and a `Celsius` is no `float64`.<!--VR-0234--> The value is a copy;<!--VR-0235--> a pointer is the pointer that went in.<!--VR-0236-->
  - For an interface type `T`, `x` must hold a type that has the methods of `T`.<!--VR-0237--> An `x` that holds nothing never passes, also when the type of `x` has every method of `T`.<!--VR-0238-->
  - The panic says what `x` holds and what was asked for, with the types as the source writes them and their packages: `interface conversion: int is not string`, `interface conversion: *main.Rect is not main.Named`, `interface conversion: nil is not *main.Rect`.<!--VR-0239-->
  - An assertion that can never pass is a diagnostic: a type that does not have the methods of the type of `x`, and an interface type that asks for a method of `x` with other parameters or results.<!--VR-0240 front-->
- `switch v := x.(type)` chooses by the type in `x`, as in Go: the first case that fits is taken; a case may name a type, an interface type or `nil`, and several of them.<!--VR-0241--> `v` is a new variable in every case: of the type of the case when the case names one type, and of the type of `x` in any other.<!--VR-0242 front--> There is no `fallthrough`.<!--VR-0243 front-->
- Two values of interface types are equal (`==`) when both hold nothing, or when they hold the same type and equal values of it; the interface types themselves do not count.<!--VR-0244--> A value of another type that is compared with an interface goes into one first, so `x == 5` is true when `x` holds the `int` 5.<!--VR-0245--> Comparing two interfaces that hold the same type is a panic when values of that type cannot be compared (a slice, a function, a struct with such a field): `comparing uncomparable type []int`.<!--VR-0246--> Two different types are just different. A `switch` on a value of an interface type compares in this way.<!--VR-0247-->
- The description of a type holds its name, its size and, for a type that is printed or encoded, its shape (P17, §21). The package `reflect` (§24.6) lists the fields and methods of a type, over these descriptions: a program reads them through it and through nothing else, and the names of the package `runtime` that reach a shape (`Shape`, `ShapeField`, `ShapeVia`, `TypeOf`, `DataOf`, `IfaceOf`, `OnePointer`, `ZeroBlock`, `MapIter`, `MapLen`, `MapAllocator`, `MapNext`, `MapGet`, `MapMake`, `MapSet`, `MapFree`, `MapDelete`, `MapClear`, `MapCurrent`, and `InterfaceOf`, `ErrorMessage`, `ErrorTag`, `ErrorTrace`, `ErrorSteps`, `PlaceSteps`, `PlaceStep`, with which `fmt` hands a part of a value to its methods and prints an error or a place that is a part of one, and `log` writes the steps of an error, and `Refl`, `ReflMethod`, `ReflField`, `ReflFunc`, `ReflOf`, `MethodFunc`, `PtrOf`, `AnyOf`, `ItabOf` and their flags, and `CallFrame`, `CallFunc`, `CallError`, `CallInt`, `CallFloat` and `CallMaxWords`, with which `reflect` calls a function by its address (§16.4), which are what `reflect` reads of a description and what it makes of a value, §21 and §24.6) are for the packages of the standard library, and in any other package each is a diagnostic, `runtime.TypeOf is for the standard library: a program has no reflection (SPEC §5.1)`.<!--VR-0248 front-->

### 5.2 Closures (P13)
- A function literal may use the variables of the functions around it.<!--VR-0249 front--> It uses them where they are: it holds a pointer to them and copies nothing, so making a closure allocates nothing.<!--VR-0250-->
- A closure is valid while the variables it uses are: until the block that declares them ends.<!--VR-0251--> Calling it later is undefined, like using a pointer to a local variable of a function that returned.<!--VR-0252--> Returning a closure from the function whose variables it uses is a compile error.<!--VR-0253 front-->
- `clone(f)` returns a function of the type of `f` that has its own copies of those variables, as they are at that moment, in one block from `context.allocator`, or from `a` in `clone(f, a)`.<!--VR-0254--> It is freed with `free(g)`, which takes no allocator: the block holds the one that gave it.<!--VR-0255--> `free` of a function value that is no clone does nothing.<!--VR-0256-->
  - The clone and the original share nothing from then on: what one assigns, the other does not see.<!--VR-0257--> A clone of a clone has the variables as they are then.<!--VR-0258-->
  - A copy of a variable is that variable and nothing behind it: a pointer, a slice, a dynamic array and a map still point where they did.<!--VR-0259--> The elements of a slice literal are a hidden variable of the function that wrote it (§11.3), so a clone that outlives that function gets its slice from `make`.<!--VR-0260-->
  - A function value that uses nothing around it (a named function, a literal without such variables, `T.m`, nil) is its own clone and takes no memory.<!--VR-0261-->
  - A method value (below) is cloned with its receiver: the address for a method with a pointer receiver, the copy of the value for one with a value receiver.<!--VR-0262-->
  - A literal inside the cloned one sees the copies when it also uses a variable of the cloned literal itself.<!--VR-0263--> One that uses only variables from further out has its struct in the function that declares them (§21): made by the clone, it still sees the originals and is valid as long as they are.<!--VR-0264-->
  - No memory is a panic (`out of memory`).<!--VR-0265--> With a second value, `g, ok := clone(f)`, it is a nil function and false (P12).<!--VR-0266-->
- A function literal that uses no variable around it, and a named function, are valid for ever.<!--VR-0267-->
- The variables that a literal uses may belong to several functions around it, when literals stand inside literals.<!--VR-0268--> The value is valid until the first of those functions returns, wherever it was made: a literal that a literal inside `f` makes and that uses only variables of `f` can be returned to `f` and called there.<!--VR-0269--> A variable declared in the body of a loop starts again in every pass;<!--VR-0270--> a literal made in a pass is for that pass.<!--VR-0271-->
- The diagnostic is for a `return` whose value is a function literal that uses a variable of the very function that returns: `cannot return a closure that uses local variables (use clone)`.<!--VR-0272 front--> Nothing else about the life of a closure is checked.<!--VR-0273 front-->
- A **method value** `x.m` is a function value that calls the method with `x`.<!--VR-0274--> The receiver is worked out when the value is made, as for a call: a method with a pointer receiver gets the address of `x`, a method with a value receiver a copy of `x` as it is then, and for an `x` of an interface type the value inside it, which must be there (a panic otherwise).<!--VR-0275--> The value is valid while the function that made it runs, like a closure.<!--VR-0276--> Each place in the source that makes a method value has one hidden variable for the receiver (§21), and a place that runs again, in a loop, writes it again; a value that the place made in an earlier pass then calls the method with the receiver of the last pass, and `clone(x.m)` keeps the receiver of its own.<!--VR-3184-->
- A **method of a type** `T.m`, or `(*T).m`, is a function whose first parameter is the receiver, valid for ever.<!--VR-0277--> `I.m` for an interface type `I` takes a value of `I` first.<!--VR-0278-->
- Calling a function value that is `nil` is a panic: `call of a nil function value`.<!--VR-0279--> A function value is compared with `nil` only.<!--VR-0280 front-->

### 5.3 Type parameters (P28)
- A function and a type can have type parameters, written as in Go: `func Map[T, U any](...)`, `type Stack[T any] struct{...}`.<!--VR-0281 front--> A method has those of its type and none of its own.<!--VR-0282 front--> The type parameters of a function, and those that the receiver of a method names, are names of the block of the function, as in Go; so its receiver, a parameter, a result or a declaration directly in its body with the name of one is a diagnostic (`func f[a any](a a)` gives `a redeclared in this block`), and a block inside it may declare the name again.<!--VR-3181 front-->
- A constraint is an interface, as in Go: `any`, `comparable`, a set of methods, or a list of types such as `~int | ~float64`.<!--VR-0283 front-->
  - A list of types in an interface, `int | string`, lets those types stand for the type parameter;<!--VR-0284 front--> `~int` stands for every type that is made of `int` (`type Meters int`).<!--VR-0285 front--> A type argument must be in every list of the constraint and have every method of it.<!--VR-0286 front--> A term of a list may be an interface that is itself a list (`Integer | Float`), and the constraint of a type parameter may be written as the list alone: `[T ~int | ~float64]`.<!--VR-0287 front--> `~` stands only before a type that is made of itself (`~Celsius` is a diagnostic), never before an interface.<!--VR-0288 front-->
  - An interface that has a list of types, or `comparable`, is a constraint and nothing else: it is not the type of a variable, a field, a parameter or an element, not a type argument, and nothing is converted to it or asserted to be it.<!--VR-0289 front-->
  - Inside a copy the type argument is in place, so what the copy may do with a value of the type parameter is what that type allows: `a < b` in `Max[T Ordered]` is checked for `int` in `Max[int]`.<!--VR-0290 front--> A constraint is what a caller is told;<!--VR-0291 front--> it does not widen or narrow what the body is checked against.<!--VR-0292 front-->
- The type arguments of a call are worked out from its arguments where Go works them out;<!--VR-0293 front--> otherwise they are written: `sync.NewChan[int](8)`.<!--VR-0294 front-->
  - The type of each argument is laid over the type that its parameter is written with: `[]T` over `[]string` gives `T`, through pointers, slices, arrays, dynamic arrays, maps and function types, and through the name of a type to what it is made of (`Names` for `[]T`).<!--VR-0295 front--> An argument for a `...T` parameter gives `T`, and `xs...` gives it from the elements.<!--VR-0296 front-->
  - An untyped constant gives a type only when nothing else does: its own (`int` for `1`), and for several numbers the widest of integer, rune and float (`Max(1, 2.5)` is `Max[float64]`).<!--VR-0297 front--> `nil` gives none.<!--VR-0298 front-->
  - Type arguments may be written from the left, and the rest worked out: `Convert[string](42, f)`.<!--VR-0299 front--> A type argument that is written and is an interface takes the arguments that implement it, as in Go, where it is put into the types of the parameters before the arguments are looked at: `f[any](v, v)` with `func f[T comparable, V any](val V, want T)` takes any `want`, and the call is checked against the instance (step 40.4);<!--VR-0300 front--> one that is another type is matched with what the arguments give.<!--VR-0301 front-->
  - A constraint that says what a type parameter is made of gives the others: in `Index[S ~[]E, E comparable](s S, x E)`, `S` from the argument gives `E`.<!--VR-0302 front--> That also completes `Index[[]int]` where nothing is called.<!--VR-0303 front--> The constraint may ask for methods besides, and name interfaces: in `New[H any, P interface{ *H; hash.Hash }](h func() H) H`, `H` from the argument gives `P`.<!--VR-0304 front--> That is how a function takes a type whose methods have a pointer receiver, `P(&v).Reset()` for a variable `v` of type `H`;<!--VR-0305 front--> what was worked out is checked against the whole constraint.<!--VR-0306 front-->
  - Nothing is worked out from the results or from where the call stands.<!--VR-0307 front--> What cannot be worked out is a diagnostic: `in call to Make, cannot infer T`.<!--VR-0308 front--> Two arguments that give two types for one type parameter are one too.<!--VR-0309 front-->
- The compiler makes one copy of the function or type for each set of type arguments that the program uses, and checks each copy with the type arguments in place (P31).<!--VR-0310--> A type argument must satisfy its constraint.<!--VR-0311 front-->
  - A generic function that the program never uses is only parsed: a mistake in its body is not found until something uses it.<!--VR-0312 front--> A mistake in a copy is reported once, at its line, with the copy that has it and where that one is first used: `invalid operation: a < b (operator < not defined on struct) (in Max[Point], used at main.vare:12:10)`.<!--VR-0313 front-->
  - A type argument that does not satisfy its constraint is reported where it is written, at every use: `Point does not satisfy Stringer (missing method String)`.<!--VR-0314 front--> The body of such a copy is not checked.<!--VR-0315 front-->
  - A constraint may name the type parameters, its own too: `func Max[T interface{ Less(T) bool }](a, b T) T`.<!--VR-0316 front--> It is read with the type arguments in place, like the rest of the declaration.<!--VR-0317 front-->
  - `comparable` is satisfied by every type that has `==` (§5): not by a slice, a map, a function, or a struct or an array that holds one.<!--VR-0318 front--> An interface type satisfies it;<!--VR-0319 front--> comparing two of its values can panic (§5.1).<!--VR-0320-->
  - A copy belongs to the package that declares the generic function: its body names what that package has, also what is not exported, whoever writes the type arguments.<!--VR-0321 front--> The same type arguments give the same copy, also from two packages.<!--VR-0322-->
  - With its type arguments a generic function is a function like any other: `Max[int]` is called, assigned and passed.<!--VR-0323 front--> Without them it is neither a value nor a type.<!--VR-0324 front-->
  - **A method that cannot fail** (P65). A constraint whose method has `cant` is satisfied by a type whose method has none (§6), and a copy is checked with its type arguments, so a call `h.Write(p)` in it is the method of the type argument, with `cant` or without.<!--VR-0325 front--> So that one body serves both: in the body of a generic function, of a method of a generic type and of a function literal in one, a call of a method that cannot fail may be written in the forms of a call that can (§9.1).<!--VR-0326 front--> `try h.Write(p)` calls it, in a function with `cant`.<!--VR-0327--> `n, err := h.Write(p)` gives a nil `err`.<!--VR-0328--> `_, _ = h.Write(p)` and `_ = h.Close()` drop nothing, and `fail h.Close()` goes on.<!--VR-0329--> This is for a call of a method, `x.m(...)`: of a type, of an interface or a method expression `T.m(x)`.<!--VR-0330 front--> A call of a function or of a function value that cannot fail stays as it is outside generic code, where each of these forms is a diagnostic.<!--VR-0331 front-->
  - A generic function or type that uses itself with a larger type each time (`f[*T]` in `f[T]`, `next *Deep[*T]` in `Deep[T]`) is cut off after 100 copies inside one another, with a diagnostic that names the first of them and where the program wrote it.<!--VR-0332 front-->
- A generic type with its type arguments is a type: `Stack[int]`, `Pair[string, int]`, `map[string]Stack[int]`.<!--VR-0333 front-->
  - The same type arguments give the same type, also from two packages;<!--VR-0334 front--> other type arguments give another type, and no value of the one is a value of the other.<!--VR-0335 front--> Without its type arguments the name of a generic type is no type: `var s Stack` is a diagnostic.<!--VR-0336 front-->
  - Any type can have type parameters: a struct, a slice, a map, a function type, an interface, an array, a pointer.<!--VR-0337 front--> A declaration with type parameters is never an alias (`type A[T any] = []T` is a diagnostic).<!--VR-0338 front-->
  - A generic type may name itself with its own type parameters where a type without them could name itself: `next *Node[T]`.<!--VR-0339 front-->
  - A type argument that does not satisfy its constraint is reported at every place that writes it, and the type is not made.<!--VR-0340 front-->
  - The type arguments of a call are worked out through a generic type too: `Fill[T any](s *Stack[T], v T)` called with a `*Stack[int]` gives `T`.<!--VR-0341 front-->
  - The copy is a type of the package that declares the generic type, whatever its type arguments are: its fields and methods that are not exported stay with that package.<!--VR-0342 front-->
- A method of a generic type names the type parameters in its receiver: `func (s *Stack[T]) Push(v T)`.<!--VR-0343 front--> It has none of its own.<!--VR-0344 front-->
  - The receiver names all of them, each with a name, which may be another than the one in the declaration of the type: `func (p Pair[A, B]) First() A`.<!--VR-0345 front--> A name there is a type parameter, whatever else has that name.<!--VR-0346 front-->
  - The signature of every method is made with the type.<!--VR-0347 front--> So `Pair[string, []int]` is a diagnostic at `func (p Pair[K, V]) Swap() Pair[V, K]` when `K` must be comparable, whether the program calls `Swap` or not.
  - The body of a method is checked for the copies that use it: where the method is called or taken as a value, a mistake in it is reported with that first use (`(in Stack[Point].Sum, used at main.vare:40:13)`).<!--VR-0348 front--> So a method may do what only some type arguments allow: `Sum` of a `Stack[T]` adds, and a program has a `Stack[Point]` as long as it does not use `Sum` of it.
  - When a value of the copy, or a pointer to one, goes into an interface, every method of the copy is used: through an interface a program reaches a method that it never names (`v.(interface{ Sum() int })`).<!--VR-0349 front--> A `Stack[Point]` with that `Sum` cannot go into an interface, not even into `any`.<!--VR-0350 front-->
- In a route a generic function has its name without the type arguments.<!--VR-0351-->

### 5.4 Vectors (O27, P35, P36)
A vector is a fixed number of numbers that the processor works on together (SIMD). The types are in the package `simd`, and the compiler knows them: both backends turn an operation on a vector into the instructions of the target (SSE2 and, where allowed, AVX2 on x86-64; NEON on arm64), and into a loop over the elements for a target or an operation that has none.<!--VR-0352--> A program does the same either way (§7.1): only its speed differs.<!--VR-0353--> (A build with `-no-simd` also runs the plain functions of the library, and §17.4 says what of them is the same.) As for single floats, the bits of a NaN result are not part of that (§7.1).

```go
import "simd"

a := simd.F32x4{1, 2, 3, 4}
b := simd.SplatF32x4(0.5)
c := a*b + a // element by element
sum := c.Sum()

// 16 bytes at a time.
func IndexByte(s []byte, c byte) int {
    want := simd.SplatU8x16(c)
    i := 0
    for ; i+16 <= len(s); i += 16 {
        if m := simd.LoadU8x16(s[i:]).Eq(want).Bits(); m != 0 {
            return i + bits.TrailingZeros16(m)
        }
    }
    for ; i < len(s); i++ {
        if s[i] == c {
            return i
        }
    }
    return -1
}
```

**Types.** `simd.<E>x<N>`: the element `E` is one of `I8 I16 I32 I64 U8 U16 U32 U64 F32 F64`, and `N` is the number of elements that makes 128 or 256 bits: `U8x16`, `I16x8`, `I32x4`, `I64x2`, `F32x4`, `F64x2`, and `U8x32`, `I16x16`, `I32x8`, `I64x4`, `F32x8`, `F64x4`, with the unsigned ones alike.<!--VR-0354 front--> The types are the same on every target.<!--VR-0355-->
- A vector is a value: it is assigned, passed and returned as a copy.<!--VR-0356--> Its size is 16 or 32 bytes, and its address is a multiple of its size.<!--VR-0357-->
- `simd.F32x4{1, 2, 3, 4}` is a literal: all the elements or none (zero).<!--VR-0358 front--> A mask has the literal without elements alone.<!--VR-0359 front--> `v[i]` reads an element and, for a variable, assigns one;<!--VR-0360--> the index is checked like that of an array (§11.5).<!--VR-0361--> An element has no address.<!--VR-0362 front-->
- Vectors are not compared with `==` and are not keys of a map: a comparison gives a mask (below).<!--VR-0363 front-->
- A vector is not a parameter or a result of a `//vare:extern` or `//vare:export` function (P23);<!--VR-0364 front--> a pointer to one is.<!--VR-0365 front-->

**Operators** take two vectors of the same type and work element by element: `+ - *` for every element type, `/` for floats, `& | ^ &^` for integers, `<<` and `>>` by one integer count for all elements, and the unary `-` and `^`.<!--VR-0366--> Integers wrap, as everywhere (§7.1).<!--VR-0367--> No operator takes a vector and a number: `v * simd.SplatF32x4(2)`.<!--VR-0368 front--> Integer division has no operator, because no processor has the instruction.<!--VR-0369 front-->

**Masks.** `a.Eq(b)`, `Ne`, `Lt`, `Le`, `Gt`, `Ge` compare element by element and return a mask, of the type `simd.Mask<bits>x<N>` that matches the vector (`Mask8x16` for `U8x16` and `I8x16`).<!--VR-0370--> A mask has `Bits()` (an unsigned integer with one bit for each element, element 0 the lowest), `Any()`, `All()`, `Count()`, `And`, `Or`, `Not`, and `Select(a, b)`: the elements of `a` where the mask is set and of `b` elsewhere.<!--VR-0371-->

**Functions and methods**, for every type where they make sense. `<T>` stands for the name of a vector type, as a part of the name: `simd.LoadU8x16(s)`, `v.AsU32x4()`, `v.ToF32x4()`. They are called and nothing else: none of them is a value, and the method of an interface is never one of them.<!--VR-0372 front--> A pointer to a vector is followed, as Go does for methods:<!--VR-0373-->

| | |
|---|---|
| `simd.Splat<T>(x)` | every element is `x` <!--VR-0374--> |
| `simd.Load<T>(s []E)`, `v.Store(s []E)` | reads and writes the first `N` elements of `s`, which must have them: otherwise it is the panic of `s[N-1]` (§11.5), and `Store` writes nothing. The slice needs no alignment <!--VR-0375--> |
| `simd.LoadPart<T>(s []E)`, `v.StorePart(s []E)` | for the end of the data: as many elements as `s` has, at most `N`; the others are zero, or stay unwritten. Nothing outside `s` is read or written <!--VR-0376--> |
| `Min`, `Max`, `Abs`, `Sqrt` (floats), `AddSat`, `SubSat` (integers of 8 and 16 bits) | element by element. `a.Min(b)` is `a[i] < b[i] ? a[i] : b[i]`: with a NaN the result is `b[i]`, on every target <!--VR-0377--> |
| `Sum()`, `MinOf()`, `MaxOf()` | one number out of all elements. Floats are added in pairs of neighbours, then the pairs: `(v0+v1)+(v2+v3)`, the same on every target <!--VR-0378--> |
| `Lookup(index)` on `U8x16` and `U8x32` | each element of the result is the element of the table that the lowest four bits of `index` name, or zero when its highest bit is set; in a 256-bit vector each half is a table of its own <!--VR-0379--> |
| `Permute(i0, i1, ...)` | the elements in another order, with constant indexes <!--VR-0380--> |
| `Lo()`, `Hi()`, `simd.Join(lo, hi)` | the halves of a 256-bit vector, and back <!--VR-0381--> |
| `As<T>()` | the same bits as another vector type of the same size <!--VR-0382--> |
| `To<T>()` | each element converted, between types with the same number of elements, as a conversion of numbers does (§7.1) <!--VR-0383--> |
| `WidenLo()`, `WidenHi()` | the first and the second half of the elements, each converted to the type of twice the size: a `U8x16` gives two `U16x8` <!--VR-0384--> |
| `Narrow(hi)`, `NarrowSat(hi)` | the elements of the vector and then those of `hi`, each converted to the type of half the size: two `U16x8` give a `U8x16`. `hi` may be left out: the second half is zero. `Narrow` keeps the low bits of an integer, `NarrowSat` (integers) gives the nearest value that fits <!--VR-0385--> |

**Processors (P36).** A program runs on every processor of its target, and uses what all of them have: SSE2 on x86-64, NEON on arm64.<!--VR-0386--> A 256-bit vector works there too, as two halves.<!--VR-0387--> What only some processors have is used in two ways:
- `//vare:cpu avx2` above a function lets the compiler use those instructions in it, and in the function literals inside it.<!--VR-0388--> The features are `ssse3`, `sse4.1`, `sse4.2`, `avx`, `avx2`, `bmi2`, `aes`, `pclmul` and `sha` of x86-64, and `aes`, `pmull` and `sha2` of arm64;<!--VR-0389 front--> several are separated by commas, in one directive: a second one above the same function is a diagnostic, and so is one above what is no function.<!--VR-0390 front--> One brings those that every processor with it has: `avx2` brings `avx`, the SSE 4 ones and `ssse3`.<!--VR-0391--> A function, a method and a generic function can have it, and one of C (§14.1) cannot.<!--VR-0392 front--> A feature of another kind of processor than the target is accepted and does nothing, so one source is for all targets.<!--VR-0393 front--> Calling such a function on a processor without the features is undefined (§7.1), and calls between functions with and without it need nothing special.<!--VR-0394--> The package `cpu` says what the processor has, asked once when the program starts: `if cpu.Has(cpu.AVX2) { ... }`.<!--VR-0395--> Its constants are on every target, and `Has` says no for those of another one;<!--VR-0396--> AVX counts only when the operating system saves its registers.<!--VR-0397--> For the tests of a function that has a version for some processors, `saved := cpu.Hide(cpu.AES)` takes features out of what `Has` says until `cpu.Restore(saved)`.<!--VR-0398--> A feature that `-cpu` names cannot be hidden (below), and no other thread may call `Has` while one of the two runs.<!--VR-0399-->
- `-cpu avx2` (or a list, or `native` for the machine of the compiler) raises what the whole program assumes.<!--VR-0400--> `cpu.Has` of an assumed feature, or of one that it brings, is the constant `true`, and the program does not start on a processor without it: before anything of the program runs it writes `this program needs a processor with avx2` to the standard error output and ends with the exit code 2.<!--VR-0401--> A freestanding program (§13) does not look: its boot code does.<!--VR-0402--> The features are those above, and `native` means the ones of them that the machine has.<!--VR-0403 front--> One of another kind of processor than the target is accepted and does nothing here too: `cpu.Has` says no for it, and the program starts without looking for it.<!--VR-0404-->
- An operation that the allowed instructions do not have (a `Lookup` without `ssse3`, a 256-bit vector without `avx2`) is done with the ones that are allowed, or as a loop.<!--VR-0405--> The result is the same.<!--VR-0406-->
- `-no-simd` builds every vector operation as a loop over its elements.<!--VR-0407--> The tests build every program that uses vectors both ways and compare. `simd.Enabled()` says which of the two a program is: `false` with `-no-simd`, so that a function that has a plain version beside the one with vectors takes the plain one (§17.4).<!--VR-0408--> A call of it is a constant, and of an `if` with nothing but the call as its condition only one side is in the program.<!--VR-0409-->

**Instructions for cryptography (P38).** The round of a cipher or a hash that a processor does in one instruction is a function of `simd`:

| | feature | |
|---|---|---|
| `AESEnc(state, key)`, `AESEncLast`, `AESDec`, `AESDecLast` | `aes` | one round of AES on a `U8x16`, with the key added at its end. `AESDec` is the round of the equivalent inverse cipher of FIPS 197: its keys went through InvMixColumns <!--VR-0410--> |
| `CLMul(a, b, which)` | `pclmul` or `pmull` | the product without carries of two numbers of 64 bits, as a `U64x2`, the lower half first. `which` is a constant: its lowest bit chooses the element of `a`, the next one that of `b` <!--VR-0411--> |
| `SHA1Rounds4(abcd, w, f)`, `SHA1NextE`, `SHA1Msg1`, `SHA1Msg2` | `sha` | on `U32x4`: four rounds of SHA-1, with the constant `f` from 0 to 3 for the twenty that they belong to, and the next words of the message <!--VR-0412--> |
| `SHA256Rounds2(cdgh, abef, wk)`, `SHA256Msg1`, `SHA256Msg2` | `sha` | on `U32x4`: two rounds of SHA-256, and the next words <!--VR-0413--> |

They are used only in a function whose `//vare:cpu` has the feature, and are a diagnostic elsewhere, also in a program built with `-cpu`: what a source means does not depend on a flag.<!--VR-0414 front--> The ones for SHA are the instructions of x86-64, with their order of the words;<!--VR-0415--> arm64 has others. There is no loop to fall back on that would be worth using, so a program asks `cpu.Has` and has another way. With `-no-simd` the functions are code of the package that gives the same results slowly, and not in the same time for every key.<!--VR-0416-->

**Printing.** `fmt` prints a vector like an array of its elements.<!--VR-0417-->

## 6. Functions

```
FuncDecl   = "func" [ Receiver ] Name [ TypeParams ] Parameters [ Result ] [ Cant ] [ Grows ] [ Block ] .
Parameter  = Name [ "..." ] Type [ "=" Expression ] .
Cant       = "cant" [ TagList ] .
Grows      = "grows" TagList .
TagList    = Name { "," Name } .
```

- Parameters, results, methods and receivers are Go's.<!--VR-0418 front--> Several results are allowed.<!--VR-0419 front--> A method is used as a value in Go's two ways, `x.m` and `T.m` (§5.2).<!--VR-0420 front-->
- **`...T`** on the last parameter takes any number of arguments as a `[]T`.<!--VR-0421--> The slice is made on the stack of the caller and is valid during the call: each call has its own array, which the function that is called may change but not keep.<!--VR-0422--> `f(s...)` passes a slice as it is, `f()` passes `nil`, and `f(g())` passes the results of `g`.<!--VR-0423--> Every argument of a `...any` parameter goes into an interface first (§5.1).<!--VR-0424--> A function type may have a `...T` parameter, and it is part of the type.<!--VR-0425 front-->
- **Default values** (P27). The last parameters may each have a default value.<!--VR-0426 front--> A call may leave them out, from the right.<!--VR-0427 front--> The value is evaluated by the caller at each call, so `a mem.Allocator = context.allocator` is the caller's allocator.<!--VR-0428--> A function with a `...` parameter has no default values.<!--VR-0429 front--> A call through a function value gives every argument.<!--VR-0430 front-->
  - A default value is an expression of the package that declares the function: it sees the names of that package and of the imports of its file, also the ones that are not exported, and nothing of the function, so not the other parameters.<!--VR-0431 front--> A caller in another package need not see or import what it names.<!--VR-0432 front-->
  - It is worked out after the arguments that the call gives, and the default values of one call in the order of their parameters.<!--VR-0433--> A default value that calls a function calls it once for each call that leaves the argument out.<!--VR-0434-->
  - `a, b int = 7` gives both parameters the default value;<!--VR-0435 front--> the expression is worked out for each of them.<!--VR-0436-->
  - Functions, methods and the methods of an interface have default values.<!--VR-0437 front--> A call through an interface uses the default values that the interface declares for the method, whatever the method of the type inside declares.<!--VR-0438--> A function type, and so a function value, has none: `func(a int = 1)` as a type is a diagnostic, and a call of a function value that leaves an argument out says so.<!--VR-0439 front-->
  - Two functions whose default values call each other without the argument would never finish working them out: a diagnostic.<!--VR-0440 front-->
  - A variable of a package that a default value reads counts as used by the function, for the order in which the variables of the package get their values.<!--VR-0441-->
- A function with `cant` is a **cant function** (§9).<!--VR-0442 front--> The tags after `cant` are declared by this signature and belong to this function.<!--VR-0443 front-->
- The tags after `grows` are the outcomes that this function itself grows (§10).<!--VR-0444 front--> They too belong to this function.<!--VR-0445 front-->
- The full name of a tag is the name of its function and its own name: `f1.AccountIsEmpty`, `UserRepo.Save.UserAlreadyExists`, and from another package `repo.UserRepo.Save.UserAlreadyExists`.<!--VR-0446--> Two functions may each have a tag `NotFound`;<!--VR-0447 front--> they are different tags.<!--VR-0448-->
  - Inside its function a tag is used by its own name, as a parameter is;<!--VR-0449 front--> so it cannot have the name of a parameter, of a result or of a type parameter of that function, and a name stands once in the list.<!--VR-0450 front-->
  - The tag of a method is named through its type, without the star of a pointer receiver: `Repo.Save.Exists`.<!--VR-0451--> A generic function and a method of a generic type have one tag whatever the type arguments are, named without them: `Find.Missing`, `Stack.Pop.Empty`.<!--VR-0452-->
  - A function literal may list tags too.<!--VR-0453 front--> They are named inside the literal only;<!--VR-0454 front--> the function of such a tag is the literal as a route names it, `Outer.func1`.<!--VR-0455-->
  - A tag that no `fail` statement of its function uses is a diagnostic: `tag X is declared and never used`.<!--VR-0456 front--> The list says what the function can't do, and nothing else.
- A method of an interface type may have `cant`, with or without tags (§9.2).<!--VR-0457 front--> A method with `cant` or without satisfies it, when the parameters and the results are the same: a method that cannot fail does all that one which may fail promises (O43).<!--VR-0458 front--> The other way round is a diagnostic: a method that can fail does not satisfy a method of an interface that cannot.<!--VR-0459 front--> The same holds between two interface types: a value of an interface whose method has no `cant` is assignable to one whose method has it.<!--VR-0460 front-->
  - Nothing else follows from it. `cant` stays a part of a function type: `b.Write` as a value is a `func([]byte) int`, and is not a `func([]byte) int cant`.<!--VR-0461 front--> The method of the interface stays a cant function: a call through the interface is written in one of the forms of §9.1, and its error is nil when the method behind it cannot fail.<!--VR-0462-->
- `cant` is part of a function type: `func() cant` and `func()` are different types.<!--VR-0463 front-->
- Every function has a hidden first parameter, the context (§11.1), except a function with `//vare:export` or `//vare:extern`.<!--VR-0464-->

**`init`** (O35) is Go's:

```go
var table [256]uint32

func init() {
	for i := range table {
		table[i] = crcOf(uint32(i))
	}
}
```

- A function `init` has no parameters, no results, no type parameters and no `cant`, and it has a body: an error that it meets is handled in it, and a panic ends the program.<!--VR-0465 front--> It may have `grows`, like any function;<!--VR-0466 front--> an outcome of it is named `init.Name`, also where a route of one step is expected (§8.6).<!--VR-0467--> Written alone, `init.Name` is an outcome of a function `init` of the package of the file, and `lib.init.Name` one of the package `lib`;<!--VR-0468 front--> a function literal of `init` is the step `init.func<n>` (§21).<!--VR-0469-->
- A package may have several, also in one file.<!--VR-0470 front--> The program cannot call one or name it: the name is declared nowhere, and no other declaration of a package and no import has it (`cannot declare init - must be func`).<!--VR-0471 front--> A local variable, a field and a method may.<!--VR-0472 front--> `//vare:export`, `//vare:extern` and `//vare:caller` are diagnostics on it: the start of the program calls it and nothing else does.<!--VR-0473 front-->
- They run when the variables of their package have their values (§16.5): the files in the order of their names, the functions of a file from top to bottom, and a package after the packages that it imports.<!--VR-0474--> So the functions `init` of a package run right behind its own variables, and before the variables of a package that imports it. `import _ "path"` imports a package for what its `init` does.<!--VR-0475-->
- The variables of a package get their values as in Go, in the order of the source (the files in the order of their names) with each one after the variables that its value needs, itself or through the functions that it names, so that again and again the first variable that waits for no other gets its value; a constant is nothing to wait for, so `var a = f()` in front of `var b = g()` comes first also when `f` reads a constant that is declared below the two.<!--VR-3188-->
- A package of the program has its `init` functions in it, whether anything else of it is used or not.<!--VR-0476--> A freestanding program runs them in `vr_init()` (§13.1).<!--VR-0477-->
- Each starts with the context that `main` starts with, as a function that is called does (§11.1): what it assigns to the context ends when it returns.<!--VR-0478-->
- In a route each is the step `init` (§8.1).<!--VR-0479-->

## 7. Statements and expressions

Go's, with these differences.<!--VR-3135 front-->

- **`defer`** runs its call when the block that contains it ends, in the reverse order of the `defer` statements of that block (P11).<!--VR-0480--> `return`, `fail`, `try`, `break` and `continue` run the deferred calls of every block they leave.<!--VR-0481--> The arguments are evaluated when the `defer` statement runs.<!--VR-0482-->
  - A block is what Go calls one: the body of a function, of an `if`, an `else`, a loop, a case of a `switch`, or braces alone.<!--VR-0483--> A `defer` in the body of a loop runs at the end of every turn;<!--VR-0484--> one in a case runs before a `fallthrough` goes on.<!--VR-0485-->
  - The call is of a function, a method, a function value, or a builtin that can stand as a statement (`free`, `freeAll`, `println`, `panic`, `copy`, `clear`).<!--VR-0486 front--> Its results are dropped.<!--VR-0487-->
  - Everything the call needs is worked out at the `defer` statement, once, and kept in hidden variables of the function, so `defer` needs no memory: the function value (a nil one is a panic there), the receiver of a method (the address of `x` for `defer x.Close()` with a pointer receiver, a copy of `x` with a value receiver), the arguments, the default values of parameters that the call leaves out, and for `defer free(p)` the allocator of the context.<!--VR-0488--> For a dynamic array variable, `defer free(d)` and `defer clear(d)` take the array the variable holds when the block ends, since it may grow.<!--VR-0489--> A deferred `free` of an addressable map or error variable likewise uses its contents at block exit (§9.6, §27.3).<!--VR-0490-->
  - A `return` works out its values first, then the deferred calls run, then the function returns.<!--VR-0491--> As in Go, the values are stored in the results when those have names, and a deferred function literal can still change them.<!--VR-0492-->
  - A way out that stands before a `defer` statement does not run its call.<!--VR-0493--> A `panic` runs no deferred call: the program ends where it is.<!--VR-0494-->
- **`for`** has Go's four forms.<!--VR-0495 front--> Every iteration has its own variables.<!--VR-0496-->
  - `range` goes over an array, a pointer to an array, a slice, a string (§5), a dynamic array, a map, and an integer: `for i := range n` gives the numbers from 0 to `n-1`, of the type of `n`, and nothing for an `n` that is zero or negative.<!--VR-0497--> `n` is worked out once, and what the body does to `i` does not change the loop.<!--VR-0498--> A constant `n` without a type takes the type of a variable that the loop assigns to, and `int` otherwise (`rune` when it is written as a character).<!--VR-0499-->
- **`switch`** on an error is described in §9.5.<!--no rule-->
- A **type switch** is Go's (§5.1).<!--no rule-->
- **`fail`**, **`try`**, **`grow`**, **`resume`** and assignments to **`context`** are described in §9, §10, §8.4 and §11.<!--no rule-->
- No `goto`, no labels except for `break` and `continue`, no `recover`.<!--VR-0500 front-->
- **`panic(message)`** writes the message and the current route and ends the program.<!--VR-0501--> It is for mistakes of the programmer, not for what a function can't do.
  - The two lines go to the standard error output, and the exit code is 2: `panic: too many orcs`, then `route: main->Game.run->World.Step`.<!--VR-0502--> Every panic of the runtime (a check of §11.5, a failed assertion, no memory) has the second line too.<!--VR-0503--> It is the whole route, from `main` or `init` on, unlike the route of an error (§8.5);<!--VR-0504--> of a route with more than 64 steps it is the innermost 64 after `...->`.<!--VR-0505--> Writing it allocates nothing.<!--VR-0506-->

### 7.1 Defined behaviour (P20)
A program does the same whichever backend built it.<!--VR-0507--> Where C leaves something open, this document decides:

- Operands, arguments and the parts of an assignment are evaluated from left to right.<!--VR-0508--> `for k, v = range x` is such an assignment in each iteration: where each value goes is fixed before one is stored, so `for i, a[i] = range x` writes to the element of the `i` of before, and an element of a map, `for _, m["a"] = range x`, is stored in the map.<!--VR-0509-->
- Integer arithmetic wraps around.<!--VR-0510--> A division by zero is a panic.<!--VR-0511-->
- A shift by the width of the type or more gives 0, or -1 for a negative signed number shifted right.<!--VR-0512--> A negative shift count is a panic.<!--VR-0513--> A count of 64 bits counts whole, also where an `int` has 32.<!--VR-3368-->
- A conversion of a float to an integer cuts the fraction;<!--VR-0514--> when the value does not fit, the result is the nearest value of the integer type, and 0 for NaN.<!--VR-0515-->
- A loop that never ends does not end, whatever a C compiler may take for granted of it.<!--VR-3153-->
- Every operation on floats is the IEEE 754 operation of its type, rounded by itself: `a*b + c` is a product and then a sum, never one fused operation, also on a machine that has one.<!--VR-0516-->
- The bits of a NaN that an operation on floats gives are not fixed: which of the NaNs it is, its sign included, may differ between the backends, between C compilers, and between a value that the compiler worked out and one that the program did.<!--VR-0517--> That the result is a NaN is defined.<!--VR-0518--> This holds for `+ - * /`, a square root, a sum and a conversion between `float32` and `float64`, of single numbers and of vectors alike;<!--VR-0519--> `math.Float32bits` and `math.Float64bits` can show the difference. Copying a float keeps its bits.<!--VR-0520-->
- Every variable, field and element starts as zero.<!--VR-0521-->
- A map is read in the order its keys were added (P16).<!--VR-0522-->
- The padding of a struct is zero after `new` and `make`, is unspecified after copying a struct value, and is not compared by `==`.<!--VR-0523--> Neither is a field with the name `_`.<!--VR-0524-->
- The fields of a struct and the elements of an array are compared in their order, and the first difference ends the comparison.<!--VR-0525--> It shows only when a later field holds an interface whose value cannot be compared (§5.1): that panic then does not happen.<!--VR-0526-->

What is not defined: the result of using memory after it was freed, of an index out of range when the checks are off, of a nil pointer, and of two threads that change the same memory. A test program has none of these.

## 8. Routes

### 8.1 Steps
A **step** is one function that is running, or a name given by `branch`.<!--VR-0527--> The **route** of a thread at some moment is its steps from the outermost to the innermost.<!--VR-0528-->

The name of a step is, as in both libraries:
- `FuncName` for a function,<!--VR-0529-->
- `TypeName.FuncName` for a method, without the `*` of a pointer receiver,<!--VR-0530-->
- `Outer.func1` for a function literal,<!--VR-0531-->
- no package name.<!--VR-0532-->

`main` is a step like any other, and so is `init`: the step under which the variables of a package get their values, and the step of each function `init` (§6);<!--VR-0533--> §8.5 says why they are not seen in the route of an error. No steps are:
- the functions of the package `runtime`: what the runtime calls back into the program (a method of an allocator of the program) stands directly below the function that asked the runtime;<!--VR-0534-->
- a function of C or of assembly (§14.1);<!--VR-0535-->
- the small functions that the compiler writes around others: for a method behind an interface (also the one that finds the embedded field that has the method, §24.3), for a function or a method used as a value, to compare and to hash a type.<!--VR-0536-->

A generic function is one step whatever its type arguments are: `Visit`, not `Visit[int]`.<!--VR-0537--> A deferred call runs while its function is still a step.<!--VR-0538-->

### 8.2 How the compiler tracks it
Every function gets a static descriptor with its name, file and line. On entry it puts a **frame** on its stack that points to the descriptor and to the frame of its caller, and stores the address of the frame in the context; on every way out it stores the caller's frame back. That is two stores a call.

A function that works on a copy of the context (§11.1) puts its frame on the route first, so that the copy has it, and on its way out gives the frame of its caller back to the context that it was given.<!--VR-0539--> The deferred calls of a function run before its frame leaves the route.<!--VR-0540-->

The compiler may leave the frame of a function out when no route can be read while that function is the innermost step: it calls nothing, and has no `fail`, `grow`, `here` or allocation.

### 8.3 `branch`
`branch(name)` gives the current step the name `name` in every route read from now until the function returns, in place of the function's name.<!--VR-0541--> Called again in the same function, it adds a step with the new name below the first: `Guard->Chasing`.<!--VR-0542--> `name` is a string.<!--VR-0543 front--> What keeps a route, an error (§9.4), a place (§8.4) or a tree (§10.2), keeps the bytes of the names in its own block: the string need not live longer than the call of the function that gave it.<!--VR-3194--> Names should come from a fixed set: an id in a name makes a new route per entity. `branch` may not stand inside a loop.<!--VR-0544 front-->

- `branch` is a statement of its own: it has no value, and it is not deferred.<!--VR-0545 front--> Its one argument is a string, a constant or not.<!--VR-0546 front-->
- A name holds for the routes of errors, of leaves and of places alike, for the function and for what it calls.<!--VR-0547--> In a trace the step has the name, with the file and the line of the function that gave it.<!--VR-0548-->
- Every call of `branch` in the source has one hidden frame in its function. So a call that could run twice in one call of the function is refused, `branch in a loop: move the loop body into a function`;<!--VR-0549 front--> a function literal in a loop is a function of its own, and may call it. Two calls in the two arms of an `if` are fine: the one that runs first gives the first name.<!--VR-0550-->
- The function that sets `context.fate` may name itself: the routes of its leaves then start with the name (§8.5).<!--VR-0551-->
- In a `resume` block the name is a step below the route of the place, and leaves the route when the block ends.<!--VR-0552-->
- A function of a package that is no step (§12.3) has no step to name: `branch` there is a diagnostic.<!--VR-0553 front-->

### 8.4 Places: `here` and `resume`
- `here()` returns a `place`: a copy of the current route, the function that asks as its last step.<!--VR-0554--> The copy is one block of `context.allocator`, or of the allocator given, `here(a)`, and is freed with `free(p)`;<!--VR-0555--> the place holds its allocator, so `free(p, a)` is a diagnostic.<!--VR-0556 front--> No memory is a panic, as for `new`;<!--VR-0557--> with a second value, `p, ok := here(a)`, it is a nil place and false (P12).<!--VR-0558-->
- A place is a value: it is assigned, passed, kept in a field, compared with `==` and with `nil`, which is its zero value, and put into an interface.<!--VR-0559--> `println(p)` writes its route, `World.Step->Quest.onKill`.<!--VR-0560--> It is used as often as wanted, by any function and in any order, until it is freed.<!--VR-0561-->
- `resume p { ... }` runs the block as if it stood in the function that called `here()`.<!--VR-0562--> A function called in the block has the route of `p` followed by its own step.<!--VR-0563--> The function that contains `resume`, and whatever called it, are not in those routes (P9).<!--VR-0564-->
  - The block is a block of its function: it reads and changes the variables of the function, and `break`, `continue`, `return`, `fail` and `try` leave it as they leave any block.<!--VR-0565--> After it, on every way out, the route is that of the function again.<!--VR-0566-->
  - The block runs with a copy of the context, as a function that is called does (§11.1): what it assigns to `context.allocator` holds until the block ends.<!--VR-0567-->
  - A `resume` block inside another runs under its own place: the places do not add up.<!--VR-0568-->
  - A `fail` that stands in the block itself has the route of the place too, with the tag of the function that the block stands in: `Quest.onKill.Unlocking` for a tag of the function that emptied the queue.<!--VR-0569--> A handler that the block calls reads better, and is what the block is for.
  - An error made in the block and passed on with `try` leaves the function like any error.<!--VR-0570--> Whoever reads it sees the route of the place: `World.Step->Quest.onKill->Door.onQuestCompleted.Unlocking`.<!--VR-0571-->
- A nil place in `resume` is a panic.<!--VR-0572-->
- This is destiny's `Fork` for an event that is handled in a later frame.<!--no rule-->

### 8.5 A route as text
A route is written with its steps joined by `->`.<!--VR-0573--> The route of an error or of a leaf ends with `.` and the name of the tag:<!--VR-0574-->

```
UserService.CreateUser->UserRepo.Save.UserAlreadyExists
```

Where a route starts depends on what it is the route of:
- **An error.** The steps the error was made under, without the beginning that they share with the route of whoever reads it: the function that calls `Route`, `HasRoute` or `Trace`, or prints the error.<!--VR-0575--> The two are compared from the outermost step inwards, step by step;<!--VR-0576--> two steps are the same when they are the same function and, for a step that `branch` made, have the same name.<!--VR-0577--> The last step always stays.<!--VR-0578--> A function that the error passed through therefore reads the route from just below itself, and so does a test function.<!--VR-0579--> A function that the error did not pass through, such as a helper that is handed the error to report it, reads it from below the last step that the two have in common.<!--VR-0580--> A function that calls itself is compared by its place on the route, so each of its calls reads the calls below its own.<!--VR-0581--> (As `errors`, which cuts the stack of the error at the function that reads it; it does not cut for a reader that is not on that stack, and cuts at the innermost call of a function that calls itself.)
- **A leaf.** The steps from the function that set `context.fate` (§10.2), that function included, to where the leaf grew.<!--VR-0582--> It is the same for every reader.<!--VR-0583--> (As `destiny` with `Here`.)

**Matching** (P7). A route `r` has a route `s` when `s` is a part of `r` that starts and ends at a separator.<!--VR-0584--> `.` and `->` are both separators, so a type name, a function name, a `branch` name and a tag each count as one name.<!--VR-0585--> For `Game.Tick->EnemyAI.decide->EnemyAI.flee.LowHealth`:

| Given | Matches |
|---|---|
| `EnemyAI.flee.LowHealth`, `decide->EnemyAI.flee`, `LowHealth` | yes <!--VR-0586--> |
| `flee.Low` | no: `Low` is a part of a name <!--VR-0587--> |
| `Game.Tick->EnemyAI.flee` | no: a step in the middle cannot be left out <!--VR-0588--> |
| the empty route | no <!--VR-0589--> |

It is the rule of `destiny`: the given text is looked for in the text of the route, and what stands before and after it there must be a separator or an end.<!--VR-0590--> A given route may itself start or end with a separator, `->EnemyAI.flee.`.<!--VR-0591--> Half a separator is none: `Tick-` is not in `Game.Tick->EnemyAI`.<!--VR-0592--> Asking takes no memory: the text of the route of the error is not made for it.<!--VR-0593-->

### 8.6 Routes in the source
```
RouteLit = Step { "->" Step } [ "." TagName ] .
Step     = Name | TypeName "." Name .
```

- A route literal has the type `route`.<!--VR-0594 front--> `route` is a string type: `string(r)` and `route(s)` convert without a check, and a route is measured, indexed, sliced and compared as a string is.<!--VR-0595 front--> A string constant is no route by itself, `err.HasRoute("a->b")` is a diagnostic: the conversion `route("a->b")` says that nothing checks it.<!--VR-0596 front-->
- With at least one `->` it is recognized by the parser, and is a constant: its text is its steps joined by `->`, then `.` and the tag, as an error has it.<!--VR-0597 front-->
- **The names of a route literal** are those of §8.1, without a package: a function, `init` among them (§6), `Type.Method`, and `Outer.func1` for a function literal (numbered in the order of the source, the literals inside others included).<!--VR-0598 front--> They are looked up in the package and in every package that it imports, also through other packages, and need not be exported there: a route shows what ran, and what it shows can be named.<!--VR-0599 front--> A name that several packages have stands for all of them.<!--VR-0600 front--> The last step may end with one of its tags: `Func.Tag`, `Type.Method.Tag`, `Outer.func1.Tag`.<!--VR-0601 front--> A step is never an interface method: the step is the method of the type behind the interface.<!--VR-0602 front--> The function literal of a method is three names, `Type.Method.func1`, in any step;<!--VR-0603 front--> after it the last step may have the tag of the literal.<!--VR-0604 front-->
- **Where a `route` is expected**, an expression that names one function, method or tag is a route of one step: `err.HasRoute(Save)`, `err.HasRoute(repo.UserRepo.Save)`, `var r route = UserRepo.Save.UserAlreadyExists`, an argument for a parameter of the type `route`, a case of a switch on an error.<!--VR-0605 front--> The package that qualifies the name is not a part of the route.<!--VR-0606--> This holds for names that could not stand there as values: a generic function, a method with a pointer receiver.<!--VR-0607 front--> A variable with the name of a function is the variable.<!--VR-0608 front-->
- A route of one step, where a route is expected (`err.HasRoute(sha256.Digest.UnmarshalBinary.InvalidSize)`), is an expression with the names of that place in the source, and may name the type by an alias.<!--VR-0609 front--> The step has the name that the type was declared with.<!--VR-0610--> In a literal with an arrow that name is written.<!--VR-0611 front-->
- **The compiler checks a route literal.** Every name must exist.<!--VR-0612 front--> Every `A->B` must be possible: `A` calls `B`, can call it through an interface or a function value (the types behind an interface are the ones with a name and the struct types without a name that embed a field, which have the methods of the field, §24.3), uses `B` as a function value (which a function that is not a step, such as `thread.Start`, may then call), or `A` calls `here()` and `B` is called in a `resume` block.<!--VR-0613 front--> A route that the program can never take is a compile error;<!--VR-0614 front--> the check never rejects a route that the program can take.<!--VR-0615 front-->
  - The check is made on the whole program, when the checker has accepted every package: `route: f4 never calls f1`, at the step that cannot stand there.<!--VR-0616 front-->
  - *Through an interface*: `A` calls a method of an interface, and `B` is the method with that name of a type that satisfies the interface, by itself or through a pointer;<!--VR-0617 front--> an instance of a generic type counts.<!--VR-0618 front-->
  - *Through a function value*: `A` calls a value of a function type, and `B` is a function, a method or a function literal that is used as a value of that type somewhere in the program.<!--VR-0619 front--> A function that is nowhere a value is never called this way.<!--VR-0620 front--> A function literal that is called where it stands, `defer func() { ... }()`, and gives no error is no value: nothing but that call can run it, and the call runs no other function.<!--VR-0621 front-->
  - *Through a place*: what any `resume` block of the program calls may stand below every function that calls `here()`, since any block may run under any place.<!--VR-0622 front--> It does not stand below the function that the block is written in, unless that one calls it outside the block too: `route: flush never calls open`.<!--VR-0623 front-->
  - *Through a function that is no step* (§12.3): what a function of a package with `//vare:nostep` calls may stand below every function that calls it, and a tag of its cant list or of its grows list may end a route after the name of a function that calls it, `Service.Run.StartFailed`, `Service.Run.Started`.<!--VR-0624 front--> Where a route is expected, `Service.Run.StartFailed` is such a route of one step.<!--VR-0625 front-->
  - A generic function calls what any of its instances calls.<!--VR-0626 front--> A function literal stands below the function that it is written in, and a deferred call below the function that defers it.<!--VR-0627 front-->
  - A method of an allocator of the program (§11.4) may stand below any function: the runtime calls it for whatever allocates.<!--VR-0628 front-->
  - *A name that `branch` gives* (§8.3) is a step of the function that gives it.<!--VR-0629 front--> A name that some call of `branch` has as a constant stands below whatever calls the function of that call, below another name of that function, and below the function itself (its first name takes the place of its own step, but not under a place that it kept and resumed);<!--VR-0630 front--> what the function calls stands below the name.<!--VR-0631 front--> A function that calls `branch` with a name that is not a constant may give any name that no function of the program has: `Brain.think->Root->Fight->Strike.Succeeded` is accepted when `tick`, which `Brain.think` calls and which calls itself, names its step after its node.<!--VR-0632 front--> A name may end with a tag of the function that gives it, `Guard->Entering.Asleep`.<!--VR-0633 front--> A name that no call can give is `route: the program has no function Leaving`.<!--VR-0634 front--> A name that is also the name of a type is the name.<!--VR-0635 front--> A route of one step that is a name has no expression to stand for it: it is written with the step above it, or as `route("...")`.<!--VR-0636 front-->
  - A function of the runtime, of C or of assembly is no step, and naming it in a route is a mistake.<!--VR-0637 front--> The tag at the end must be one of the last step, of its `cant` list or of its `grows` list (the route of a leaf ends with an outcome, §10.1);<!--VR-0638 front--> for a function literal this is checked here.<!--VR-0639 front-->
  - A route of one step, and a route that is made of a string with `route(...)`, are not checked.<!--VR-0640 front-->
- A route that comes from outside (a log, a recording) is a string and is not checked.<!--VR-0641 front-->

## 9. Errors

### 9.1 Cant functions
A function with `cant` can fail.<!--VR-0642--> It returns its results or an error, never both.<!--VR-0643--> The tags it lists are what it can't do itself;<!--VR-0644--> what the functions it calls can't do passes through it with `try` and is not listed.<!--VR-0645-->

A call of a cant function is used in exactly one of these ways:

| Form | Meaning |
|---|---|
| `try f(x)` | the results of `f`; when `f` failed, the enclosing function returns the same error, untouched. Only in a cant function <!--VR-0646--> |
| `v, err := f(x)` or `err := f(x)` | `err` is the error, or nil. When it is not nil, `v` is zero <!--VR-0647--> |
| `_ = f(x)` or `v, _ := f(x)` | the error is thrown away, on purpose <!--VR-0648--> |

Any other use is a compile error, so an error is never ignored by accident: `the error of f is not used (use try, or assign it)`.<!--VR-0649 front-->

- The error is the last value of the call where an assignment, a `:=` or a `var` declaration has one place more than the function has results: `v, err := f(x)`, `err := f(x)` for a function without results, `var v, err = f(x)`, `a, err := 5, f(x)` for a function without results beside other values.<!--VR-0650 front--> A place that takes it has the type `error` or is `_`.<!--VR-0651 front--> With exactly as many places as results the error would be lost, which is the diagnostic above;<!--VR-0652 front--> with any other number the assignment says how many values there are, the error counted.<!--VR-0653 front-->
- `_ = f(x)` throws the error of a function without results away;<!--VR-0654--> `_, _ = f(x)` the result and the error of a function with one.<!--VR-0655-->
- `try f(x)` is an expression with the results of `f`: one value, several (`a, b := try g()`), or none, as a statement.<!--VR-0656--> It stands wherever a call may stand, also inside a larger expression: in `try f() + try g()`, `g` is not called when `f` failed.<!--VR-0657--> When `f` failed, the function around the `try` runs its deferred calls (§7), takes its step off the route and returns the same error.<!--VR-0658--> So that function can fail too: `try` in a function without `cant`, or outside every function, is a diagnostic.<!--VR-0659 front--> `try` of a call that cannot fail is one too, except of a method in generic code (§5.3).<!--VR-0660 front-->
- When the error is not nil, the results are zero: a function that fails gives none, and the places get the zero values of their types.<!--VR-0661-->
- A function value, a method value, a method of an interface and a copy of a generic function are called in the same three ways when their type has `cant`.<!--VR-0662--> The method of an interface has the `cant` of the interface's declaration, whatever the method behind it has (§6): through `io.Writer` a `Write` that cannot fail is called as one that can, and its error is nil.<!--VR-0663-->
- A `return` in a cant function gives its results, and no error;<!--VR-0664--> so does the end of one without results.<!--VR-0665-->
- A deferred call cannot be the call of a cant function without its error being used: `defer f()` is the diagnostic above.<!--VR-0666 front--> A function literal that looks at the error is deferred.

### 9.2 `fail`
```
FailStmt = "fail" ( TagName "(" Message { "," Key ":" Expression } ")" | Expression ) .
```

- `fail Tag("message", key: value, ...)` makes an error and returns it from the function.<!--VR-0667--> `Tag` must be one of the tags of this function's `cant` list: no function makes the error of another (rule R4 of the errors guide).<!--VR-0668 front--> A function literal is a function of its own: it fails with its own tags, not with those of the function around it.<!--VR-0669 front--> A function with a bare `cant` has no tag to fail with.<!--VR-0670 front-->
- The message is a constant string (P2): a literal, or a constant with a name.<!--VR-0671 front--> It is for people; code never branches on it.
- A key is an identifier.<!--VR-0672 front--> A value is a bool, an integer, a float, a string or a tag.<!--VR-0673 front--> A key is given once.<!--VR-0674 front--> (Rule R2: the pairs cannot be malformed.)
  - The values are worked out from left to right, once, before the error is made.<!--VR-0675--> An integer is kept in 64 bits with its sign (a `uint64` above the largest `int64` comes back negative), a float as a `float64`, a string as a copy of its bytes.<!--VR-0676-->
- The error is made first, with the route of that moment;<!--VR-0677--> then the deferred calls of the function run (§7), its step leaves the route, and the function returns the error.<!--VR-0678-->
- `fail e`, where `e` is an `error`, returns `e` untouched when it is not nil, and goes on when it is nil (P5).<!--VR-0679--> It is how an error that was looked at, or that a thread ended with, is passed on. `e` is any expression of the type `error`;<!--VR-0680 front--> `fail f()` passes on what a function `f` without results can't do, and goes on when it did not fail.<!--VR-0681--> The function needs `cant`, and no tag: the tag of the error is the one it was made with.<!--VR-0682 front-->
- There is no other way to make an error, and no way to change its tag or its route (rule R3).<!--VR-0683 front--> An error that was written as JSON can be read back (§9.8): that makes again what a `fail` once made.
- **A tag of an interface method.** An interface method may list tags: `Read(p []byte) int cant EOF`.<!--VR-0684 front--> A method that satisfies it and has a tag of the same name in its own `cant` list fails with its own tag, as always, and the route names that method: `Copy->File.Read.EOF`.<!--VR-0685--> The interface's tag, `Reader.Read.EOF`, stands for all of them: as a case of a `switch` or in a comparison with `err.Tag`, it is true for the tag `EOF` of every method `Read` of a type that satisfies `Reader`.<!--VR-0686--> It cannot be used with `fail`.<!--VR-0687 front--> A method that satisfies the interface need not have the tag, and one that has not listed it cannot fail with it.<!--VR-0688 front--> The types are those of the whole program, in whatever package they are, an instance of a generic type included;<!--VR-0689--> a type satisfies the interface by itself or through a pointer.<!--VR-0690--> The tag of the interface is no value: it is compared with a tag (`err.Tag == Reader.Read.EOF`, `t != Reader.Read.EOF`) and is a case of a switch on an error or on a tag, and nothing else.<!--VR-0691 front--> It has no `Name` and no `Func`, is not kept in a variable, and two of them are not compared.<!--VR-0692 front--> A tag that is named through an interface that embeds another, `ReadCloser.Read.EOF`, is the tag of the interface that declares the method.<!--VR-0693-->

### 9.3 What an error holds
An `error` value is one pointer, or nil.

| | |
|---|---|
| `err.Tag` | the `tag` <!--VR-0694--> |
| `err.Message` | the constant message <!--VR-0695--> |
| `err.Route()` | the route as a `route`, as §8.5, written with `context.temp` unless an allocator is given <!--VR-0696--> |
| `err.HasRoute(r route)` | whether the route has `r`, as §8.5 <!--VR-0697--> |
| `err.Int(key)`, `err.Float(key)`, `err.Bool(key)`, `err.String(key)`, `err.TagOf(key)` | a value of the metadata and whether it is there with that type: an `int64`, a `float64`, a `bool`, a `string`, a `tag`. `Float` also gives an integer. The string is a view that lives as long as the error <!--VR-0698--> |
| `err.Keys()` | the keys of the metadata, in the order given, as a `[]string` that is a view and lives as long as the error; nil when there are none <!--VR-0699--> |
| `err.Trace()` | a `string`: the route, then a line for each step with the file and the line of its function, written with `context.temp` unless an allocator is given <!--VR-0700--> |
| `err.Clone()` | a copy made with `context.allocator` unless an allocator is given, which the caller frees <!--VR-0701--> |
| `err.Full()` | true when the error has its route and metadata; false for the reduced form of §9.4 (O23) <!--VR-0702--> |
| `err.Json()` | the error as JSON, a `[]byte` made with `context.allocator` unless an allocator is given, which the caller frees (§9.8) <!--VR-0703--> |

A `tag` has `t.Name` (`UserAlreadyExists`) and `t.Func` (`UserRepo.Save`), and is compared with `==`.<!--VR-0704--> It is a value like another: it is kept in a variable, passed to a function, and is the key of a map.<!--VR-0705--> The zero value of the type is no tag: it is equal to none, and its `Name` and `Func` are empty.<!--VR-0706--> A tag is not compared with `nil`.<!--VR-0707 front-->

What an error holds is read only, and reading it from an error that is nil is a panic: `nil error`.<!--VR-0708--> The tag and the message are read like fields.<!--VR-0709 front--> The rest can only be called: `err.Route` alone is no value.<!--VR-0710 front--> `Route`, `Trace`, `Clone` and `Json` take the allocator as their one argument, `err.Route(a)`.<!--VR-0711 front-->

The trace has the route, and under it a line for each of its steps, with where the function of the step is declared;<!--VR-0712--> the last line also has where the `fail` statement stands (P19):<!--VR-0713-->

```
handle->Service.Create->Repo.Save.Exists
    handle at example.com/shop/main.vare:15
    Service.Create at example.com/shop/store/service.vare:7
    Repo.Save at example.com/shop/store/repo.vare:8, fail at example.com/shop/store/repo.vare:11
```

A file is named by the import path of its package and its own name, with `std/` before a package of the standard library;<!--VR-0714--> the package of a program has the import path of its directory in the module, and without a `vare.mod` the name of its directory.<!--VR-0715--> The name does not depend on where the program was built or from which directory.<!--VR-0716-->

`Clone` always gives an error, as `fail` does (§9.4): when its allocator is nil or has no memory, the copy is the reduced error.<!--VR-0717--> The copy of a reduced error is that error and takes no memory.<!--VR-0718--> A copy is one block, of the size that `fail` asked for.<!--VR-0719-->

### 9.4 Memory of an error (P3)
`fail` asks `context.allocator` for one block that holds the steps of the route and the metadata;<!--VR-0720--> string values are copied into it, so the error depends on nothing else.<!--VR-0721--> The block remembers its allocator.<!--VR-0722--> It is the only thing that `fail` asks of the allocator: one `Alloc`, of 40 bytes, 24 for each step of the route, 32 for each pair, the bytes of the names that `branch` gave the steps, and the bytes of the strings among the values;<!--VR-0723--> the alignment is that of a pointer.<!--VR-0724--> These are the numbers for a word of 64 bits; with one of 32 bits they are 24, 16 and 24, and the alignment is 8.<!--VR-3369-->

When `context.allocator` is nil or has no memory, the error is a pointer to the static description of the `fail` statement: it has the tag, the message, the file and line and the function, its route is that one function, and it has no metadata.<!--VR-0725--> `fail` therefore always works and never calls the heap by itself.<!--VR-0726--> The error is the same one, and the allocator is not asked, when the block would have 4 GiB or more: the place and the length of a string in it have 32 bits each.<!--VR-3193-->

### 9.5 Looking at an error
- `err == nil`, `err != nil`.<!--VR-0727 front--> Two errors are not compared with each other: what they may have in common is their tag (`a.Tag == b.Tag`), and `a == b` is a diagnostic.<!--VR-0728 front--> An error is therefore no key of a map, a struct or an array with one is not compared, and it does not satisfy `comparable`;<!--VR-0729 front--> two interfaces that both hold an error panic when they are compared, as they do for a slice (§5.1).<!--VR-0730-->
- `switch err { case X: ... }`: a case is a `tag` (the error has that tag), a `route` (the route of the error has that route, as `err.HasRoute`, for the function that the switch stands in) or `nil`.<!--VR-0731--> A case that names a tag, `Repo.Save.Exists`, is the tag, which is exact;<!--VR-0732--> a case that names a function or a method is a route of one step (§8.6).<!--VR-0733--> Cases are tried in order, and the first that holds is taken, so the longer route stands before the shorter.<!--VR-0734--> A nil error takes `case nil`, or `default` when there is none.<!--VR-0735--> There is no `fallthrough`, and a case that stands twice is a diagnostic.<!--VR-0736 front-->
- `if err.Tag == repo.UserRepo.Save.UserAlreadyExists { ... }`.<!--no rule-->

### 9.6 The life of an error (P4)
An error has one holder at a time: a variable, a field, an element.<!--VR-0737--> A variable of the type `error` holds the error that it has.<!--VR-0738-->

- **Freed.** An error in a local variable is freed when the block of that variable ends: at the end of the block and at every `return`, `break`, `continue`, `fail` and failing `try` that leaves it.<!--VR-0739--> The variable of an `if`, `for` or `switch` statement (`if err := f(); err != nil`) lives as long as the statement.<!--VR-0740--> The free takes its place among the deferred calls of the block (§7), as if a `defer free(err)` stood at the declaration: a variable that is declared after `defer arena.Destroy()` is freed before the arena goes, and a call that is deferred after the declaration still sees the error.<!--VR-0741--> An error goes back to the allocator that it came from, which must still be there;<!--VR-0742--> a reduced error (§9.4) has no memory, and freeing it does nothing.<!--VR-0743-->
- **Moved.** An error is moved, and the place that it is read from becomes nil, when it is passed on with `fail e`, returned as a result, assigned to another variable, or stored: in a field, an element, a package-level variable, an interface, a composite literal, or with `append`.<!--VR-0744--> The place it is read from may itself be a field, an element, what a pointer points to, or the element of a map (which then has nil under the key, also when it is read with `e, ok := m[k]`): `err := s.last` takes the error out of the field.<!--VR-0745--> Whoever holds it then frees it: the caller, or the code that stored it, with `free`.<!--VR-0746-->
- **Replaced.** A place that gets an error frees the one that it held: `err = f()`, `s.last = err`, `m[k] = err`, `err = nil`.<!--VR-0747-->
- **Lent.** An error is lent when it is an argument of a call.<!--VR-0748--> The function called may read it and must not keep it;<!--VR-0749--> to keep it, it stores `err.Clone()`.<!--VR-0750--> A parameter of the type `error` is therefore read only for what would give the error a second holder: storing it, returning it, passing it on with `fail`, freeing it, and assigning to the parameter are diagnostics.<!--VR-0751 front--> The variable of a `range` over errors, of a type switch, and of a type assertion, `err, ok := v.(error)`, are lent in the same way: the element and the interface still hold the error.<!--VR-0752--> So a `range` with `=` cannot assign an error to anything: `for _, err = range errs` is a diagnostic, since `err` would be a second holder.<!--VR-0753 front--> The assertion itself is no way to a second holder either: `s.last = v.(error)`, `return v.(error)` and `fail v.(error)` are diagnostics, and `v.(error).Clone()` is the error to keep.<!--VR-0754 front--> The variable is lent also when the declaration names its type, `var err error = v.(error)`.<!--VR-0755--> A conversion makes no error: what `error(x)`, or a conversion of `x` to an interface, converts is moved as `x` itself would be, and where `x` is lent or is an assertion the diagnostics are those of `x`.<!--VR-0756--> `free(v.(error))` frees the one that the interface holds, which must not be used after that.<!--VR-0757--> An error that goes to another thread through a channel or a queue is sent as `err.Clone()`.
- **Thrown away.** The error of `_ = f()` and of `v, _ := f()` is freed at once, and so is an error that a call returns as a statement, `report()`.<!--VR-0758--> An error among the results that a deferred call drops (§7) is freed when that call has returned, on every way out of the block.<!--VR-3179--> The result of a call that is only looked at, `give().Message` or `log(give())`, is held until the block ends.<!--VR-0759--> In the value of a variable of a package, `var n = lines(give())`, it is held until the variables of that declaration have their value, and freed then.<!--VR-3182-->
- **By hand.** `free(err)` frees the error that a variable, a field or an element holds and leaves it nil;<!--VR-0760--> it takes no allocator.<!--VR-0761--> An error in a field, an element, a package-level variable or an interface is never freed by itself.<!--VR-0762-->
- `try` moves the error to the caller.<!--VR-0763--> A `try` that fails while an error is on its way to a new holder, in a later operand of the same statement (`a, n := give(), try count()`, and the same in an assignment, a `return`, an `append` and the arguments for a parameter of a type parameter), frees that error, and a place that it was read from stays nil; the function returns the error of the `try`.<!--VR-3180--> So does a `try` that fails while a composite literal is built, in a later element of it (`Holder{give(), try count()}`), or in a later operand of the statement that the literal is an operand of (`h, n := Holder{give(), 0}, try count()`); nobody has the literal yet, and every error that its elements took is freed, also in a literal that is an element of it and in an interface that the error went into.<!--VR-3185--> The memory of a literal of a dynamic array or of a map (§11.3) that such a `try` leaves behind goes back to its allocator.<!--VR-3186--> A call among the elements may keep what it is given, so nothing that was an argument of it is freed there.<!--no rule-->

**Generic code knows nothing of errors.** A value that a generic function or type has through a type parameter is copied as any other value is, never moved and never freed, also when the type argument is `error`.<!--VR-0764--> So an error that is given to a parameter of such a type is handed over, not lent: `stack.Push(err)` leaves `err` nil, and `queue.Send(err.Clone())` gives the copy away.<!--VR-0765--> What comes back through a type parameter is held by nothing: `e := stack.Pop()` is a variable that does not free its error, because its type is the type argument, and `stack.Peek()` may give out an error that the stack still has.<!--VR-0766--> Such an error is freed by hand, `free(e)`, or put into a variable that is declared as an error, `var e error = stack.Pop()`, which holds it from then on.<!--VR-0767-->

Nothing checks that an error is used after it was moved (the variable is nil, and reading a nil error is a panic), that a deferred call does not use the error of a block that has ended, that the two copies of a struct with an error in a field do not both free it, or what is done with a lent error through a pointer to it: after `q := &p`, `return *q` gives the caller's error a second holder (`docs/QUESTIONS.md` 194).

### 9.7 What is gone from `errors`
`New`, `NewErr`, `NewErrf`, `SetMetadata`, `RemoveMetadata`, `SetMessage`, sentinels, `Is`, `As`, `Unwrap`, `FromError`, `Async`, `AsyncRecover`.<!--VR-0768 front--> `Join` and `All` are not in 0.1: several errors are a `[dynamic]error`.<!--VR-0769 front-->

### 9.8 An error as JSON, and back (O40)
```go
data := err.Json()                 // []byte, memory of context.allocator
back := try errors.FromJson(data)  // an error again

println(back.Route())              // handle->Repo.Save.Exists
if back.Tag == Repo.Save.Exists {  // true when this program has that tag
}
fail back                          // passed on, with the route that it came with
```
```json
{"Tag":"Exists","Message":"user exists","Metadata":{"email":"a@b.c"},
 "StackFrames":[{"FuncName":"Save","StructName":"Repo","PackageName":"store"},{"FuncName":"handle","PackageName":"main"}]}
```

- **`err.Json(a)`** writes the error as one object of JSON, in memory of `a`, by default `context.allocator`, which the caller frees.<!--VR-0770--> A nil error is the panic `nil error`.<!--VR-0771--> The form is the `ErrorJson` of the Go package `rm4n0s/errors` (P63): `Tag`, the name of the tag; `Message`; `Metadata`, always there, the keys in the order in which the `fail` statement has them; and `StackFrames`, the steps of the whole route **from the function that failed outwards**, as that package has them: each with its function, the type that it is a method of, and the last part of the import path of its package, the last two left out when there is none.<!--VR-0772--> A step that `branch` made has its name alone, and a function literal the name of §8.1 as its function, `later.func1`.<!--VR-0773--> It is the whole route, as a panic prints it (§7), not the route below the reader (§8.5): the text goes to another program.<!--VR-0774--> A reduced error (§9.4) has no steps and no values.<!--VR-0775-->
  - A value of the metadata is written as JSON has it: a string with the escapes of Go's `Marshal`, a tag as the string that names it, `Repo.Save.Exists`.<!--VR-0776--> A whole float has `.0` behind it, `2.0`, so that it is read back as a float;<!--VR-0777--> a float that JSON has no form for is the string `NaN`, `+Inf` or `-Inf`.<!--VR-0778-->
  - The text is not written by `encoding/json`. The compiler loads the package `internal/errjson`, with `internal/jsonwire` and `internal/strconv`, for a program that calls the method, as it loads the latter for one that prints a float (§16.6).<!--no rule-->
- **`errors.FromJson(data, a)`** makes an error of such an object: `error cant Malformed, TooLarge`.<!--VR-0779--> The package `errors` is Varemara's own and has this one function;<!--VR-0780 front--> Go's package of that name is not ported (§17.2).
- **It is an error like any other.** It is one block of `a`.<!--VR-0781--> It has one holder, is lent and moved and freed as §9.6 says, is cloned, and is passed on with `fail`, which does not touch it: the route stays the one that was read.<!--VR-0782--> `Route`, `HasRoute`, `Trace`, `Full` and the reading of the values work on it.<!--VR-0783--> Its steps are names and no functions of the program: a route is matched against them as text, by the rule of §8.5, and its trace has `(from outside)` where the file and the line of a step would stand, and no `fail at`.<!--VR-0784--> Its route is always the whole one that was read: it shares no beginning with the route of whoever reads it (§8.5), also when the first names are the same.<!--VR-0785--> The route of one that was read without steps is the name of its tag alone.<!--VR-0786--> A test that asserts a route of an error from outside marks nothing in the ledger (§15): it is no failure of the code under test.<!--VR-0787--> This is the one way to make an error other than `fail` (§9.2), and it makes none that a `fail` did not once make: the functions of the runtime that write the block are for the standard library alone.<!--VR-0788-->
  - **Without memory**, with a nil allocator or one that gives none, `FromJson` gives the reduced error (§9.4) of the program's tag, and `Clone` of an error from outside that has a tag of the program does the same;<!--VR-0789--> for a tag from outside both give a reduced error with the tag `Lost`.<!--VR-0790--> Such an error has the message `an error from outside that there was no memory for`.<!--VR-0791-->
- **Its tag (P64).** When the program has exactly one tag of a `cant` list with that name at a function with the names of the last step, the function that failed (the function, the type and the last part of the path of its package), the error has that tag.<!--VR-0792--> The tags of the program are those that it names, in a `fail` statement or as a value, so that a client compares with the tags of what a server does: `back.Tag == Repo.Save.Exists` is true, and a `switch` on the tag takes its case.<!--VR-0793--> That is so between two programs that were built from the same packages, and between a program and itself later.<!--VR-0794--> Otherwise the tag is one from outside: `back.Tag.Name` and `back.Tag.Func` are the names that were read, it is equal to no other tag (not to one of the program, and not to the tag of another error from outside), and it lives as long as its error, as a string of the metadata does (§9.3).<!--VR-0795--> Such an error is asked by its route. A value of the metadata that is such a tag, `fail X(cause: back.Tag)` or the same in a `grow` statement, is a copy of the tag in the block of the new error or leaf, which therefore depends on nothing else (§9.4).<!--VR-0796--> A reduced error has no steps, and the function of a step that `branch` named is not in the text: both are read back with a tag from outside.<!--VR-0797-->
- **What is refused.** `Malformed`: text that is no JSON, or no object with a `Tag` that is a string;<!--VR-0798--> also a member or a name of another kind than its place asks for, a number that no `float64` holds, and values nested more than 10000 deep, as in Go's `encoding/json`.<!--VR-0799--> The error has the place in the text under `offset` and what was wrong under `why`.<!--VR-0800--> `TooLarge`, with `what`: more than 1024 steps, more than 1024 values, or more than 1 MB (1048576 bytes) of text.<!--VR-0801--> A key that is not known is skipped, and the key of a member is compared without the case of its letters;<!--VR-0802--> of two members, or two values, with one name the last one counts.<!--VR-0803--> A whole number among the values is an integer and another number a float;<!--VR-0804--> an object, an array or `null`, which a Go program may have written, is kept as the string of its JSON;<!--VR-0805--> a number that a Go program wrote and that is whole is an integer.<!--VR-0806--> The text of `OriginalErr`, when it is not empty, is the value of the key `OriginalErr`, unless the metadata has that key.<!--VR-0807-->
- **Not through `encoding/json`** (the owner, 2026-12-12). `json.Marshal` of a struct with a field of the type `error` does what it did before;<!--VR-0808--> whoever wants the error in the JSON of a reply writes `err.Json()` into a field of the type `json.RawMessage`.
- **What goes out is everything that the error holds.** The rule for the values of an outcome (§17.5) is the rule for the values of an error that may leave the program: no content, no secret. And what comes in is a claim of whoever sent it: an error from outside may name any function and any tag.<!--no rule-->

## 10. Outcomes

### 10.1 `grows` and `grow`
```
GrowStmt = "grow" TagName "(" [ Key ":" Expression { "," Key ":" Expression } ] ")" .
```

`grow Tag(key: value, ...)` adds a leaf to the tree in `context.fate`: the tag, the metadata, the tick of the tree and the route of §8.5.<!--VR-0809--> `Tag` must be in the `grows` list of this function.<!--VR-0810 front--> The values are those of `fail`.<!--VR-0811--> When `context.fate` is nil the statement does nothing, and its values are not evaluated.<!--VR-0812-->

- A name stands after `cant` or after `grows`, not after both: an error and an outcome of one function have different names.<!--VR-0813 front--> `fail` takes a tag of the `cant` list, `grow` one of the `grows` list.<!--VR-0814 front-->
- An outcome that no `grow` statement of its function grows is a diagnostic, as a tag that no `fail` uses (§6).<!--VR-0815 front-->
- A function literal that grows has a `grows` list of its own;<!--VR-0816 front--> the tags of the function around it are not its tags.<!--VR-0817 front-->
- An outcome is named as a tag of an error is, `Orc.hurt.Damaged`, and is a value of the type `tag`.<!--VR-0818 front-->
- A function type and a method of an interface may write a `grows` list.<!--VR-0819 front--> It says what the functions behind them are meant to grow and is not checked, as the names after `cant` in a function type are not: a function value of the type `func()` holds a function that grows.<!--VR-0820 front-->
- The leaf copies the strings among its values into the memory of the tree.<!--VR-0821--> No memory for a leaf is a panic.<!--VR-0822-->

### 10.2 `context.fate`
`context.fate` has the type `*destiny.Tree`.<!--VR-0823--> Assigning it, in a function `F`, makes `F` the root: the routes of leaves grown by `F` and by what it calls start with `F`.<!--VR-0824--> A game sets it in its frame function, so that its routes are the same whether a test, a page or an engine calls that function.

- A function further in that assigns it again is the root for what it calls, with the tree that it assigned; when it returns, the tree and the root of its caller are back (§11.1).<!--VR-0825--> `context.fate = nil` stops the recording for what the function calls.<!--VR-0826-->
- **A tree is freed when nothing can still grow on it (P61).** `context.fate` is a pointer, the only one that an outcome has to do with: the values of a leaf are never pointers (§9.2), and its strings are copies.<!--VR-0827--> The assignment is undone when its function returns, so `defer tree.Free()` in the function that assigned it is right as long as that function started no thread that still runs: a thread keeps the tree of the function that started it.<!--VR-0828--> Join such threads, and give a server back with `Server.Free` (§17.5), before the tree is freed. The same holds for a call that was deferred before `defer tree.Free()`: it runs after it, with the tree still in the context, so `defer os.RemoveAll(dir)` above the line that makes the tree grows on a freed tree.<!--VR-0829--> Make the tree and defer its `Free` first. Growing on a tree that was freed is a use of memory that was freed (§7.1).
- **On a thread, and under a place.** A thread starts with the tree of the function that started it (§12.1), and a `resume` block keeps the tree of its function.<!--VR-0830--> In both, the route of a leaf starts where it would have started for the function that started the thread or kept the place with `here()`: the place remembers which of its steps set the fate.<!--VR-0831--> An event that `Game.physics` sent in one frame and that a later frame handles grows `Game.Tick->Game.physics->open.DoorOpened`. A function under the place that assigns `context.fate` is the root from there on.<!--VR-0832--> A function of `time.AfterFunc` has the tree of the function that called `AfterFunc`, though the thread of the timers starts it: free the timer before the tree.<!--VR-0833-->
- Where no function of the route set the fate, a thread that was started without the package `thread`, the route of a leaf is the whole route.<!--VR-0834-->
- A package that has a `grow` statement or names `context.fate` has the package `destiny` without importing it.<!--VR-0835 front--> To name something of it, `destiny.NewTree()`, it imports the package as any other.<!--VR-0836 front-->

### 10.3 The package `destiny`
The tree and its questions are a package of the standard library, written in Varemara, which the compiler knows: `grow` calls it.

Kept from the Go package, with the meaning of its `SPEC.md`: `NewTree`, `Tick`, `HasRoute`, `Routes`, `Counts`, `TagCounts`, `CountsBy`, `Find`, `Sequels`, `SequelCounts`, `Never`, `Ends`, `Only`, `Without`, `Tagged`, `Where`, `During`, `Around`, `First`, `Last`, `Filter`, `Leaves`, `Len`, `String`, the tape (`Start`, `Input`, `Takes`, `TakeAt`, `ReadStart`, `ReadInput`, `Diverged`), `Dump`, `Load`, and the command that reads recordings.<!--VR-0837--> A function that took a route as a string takes a `route`.<!--VR-0838 front-->

Changed:
- `Grow` is the statement `grow`. `Branch` is `branch`. `Fork` and `Here` are gone: a new thread starts with a copy of the context, `here` and `resume` carry a route to a later moment, and assigning `context.fate` sets the root.<!--VR-0839 front-->
- `Never()` without arguments asks about every outcome of the program: every tag that a `grow` statement of a function of the program (§16.5) grows, the packages in the order of the imports and the tags of each in the order of its source, each written as its function and its name, `Orc.hurt.Damaged`.<!--VR-0840--> The compiler writes that list as constant data into a program that asks (§21).<!--VR-0841--> A leaf is compared with it by its tag, not by a name: `Door.toggle.Opened` and `Gate.toggle.Opened` are two outcomes.<!--VR-0842-->
- A tree is made with `context.allocator` and freed with `tree.Free()`.<!--VR-0843-->
- **A filter returns a copy**: a tree in memory of the allocator it is given, with a copy of every leaf that it has and of the metadata of each, which the caller frees with `Free`.<!--VR-0844--> A part does not need the tree it was cut from, and either may be freed first; a leaf that grows on one does not appear on the other, and a part goes on from the tick that its tree was in.<!--VR-0845--> A chain of filters makes a tree for every link, so it is written with an arena or with `context.temp`: `tree.Around(Barrel.explode, 60, 0, context.temp).Last(20, context.temp)`.
- **The allocator of a filter or a question** is its last parameter, `a mem.Allocator = context.allocator`, for `Filter`, `Only`, `Without`, `During`, `Around`, `First` and `Last`.<!--VR-0846--> `Tagged`, `Where`, `Sequels`, `SequelCounts`, `Never` and `Ends` end with a `...` parameter: they take the memory of `context.allocator`, and each has a second form with the allocator first, `TaggedIn(a, tags...)`, `WhereIn`, `SequelsIn`, `SequelCountsIn`, `NeverIn`, `EndsIn` (§11.2).<!--VR-0847-->
- `Where` and the key of `Sequels` compare values as the JSON that `Dump` writes, without writing it: a number of any type is one number (3, `int64(3)` and 3.0 are equal), a string is no number, a tag equals the string that names it (`"Orc.hurt.Damaged"`), and a float that JSON has no form for is the word `NaN`, `+Inf` or `-Inf`.<!--VR-0848--> nil given to `Where` equals the `null` that a recording of the Go package may have, and no string does.<!--VR-0849--> Any other value that metadata cannot hold (a struct, a slice, a pointer) equals nothing.<!--VR-0850-->
- `Sequel.To` is a `route`: the route of the question that the next leaf is along, the name of its tag when the question named none, and the empty route when nothing followed.<!--VR-0851--> `SequelCounts` is a `map[route]int`.<!--VR-0852--> A question with nothing to report returns nil: `Sequels` and `SequelCounts` with no leaf along the route, `Never` when everything happened, each of the two lists of `Ends`, and a part of a nil tree.<!--VR-0853-->
- `Leaves(a)` is a copy of the list of leaves in memory of `a`, by default `context.allocator`, which the caller frees;<!--VR-0854--> the leaves themselves belong to the tree and live until it is freed.<!--VR-0855--> `At(i)` is the leaf with the number `i`, for a loop over `Len()` that takes no memory.<!--VR-0856-->
- A leaf has `Tag`, the name of its tag; `TagFunc`, the function that the tag belongs to as a route names it, since two functions may each have a tag with one name (§6); and `Tick`.<!--VR-0857--> Its metadata is read as that of an error (§9.3): `Int(key)`, `Float(key)`, `Bool(key)`, `String(key)`, `TagOf(key)` and `Keys()`.<!--VR-0858--> `Route(a)` is its route as text, by default in `context.temp`, and `HasRoute(r)` asks without taking memory.<!--VR-0859-->
- The steps of a route are stored once in the tree, however many leaves grew there: a leaf is one block, and one more when it has metadata.<!--VR-0860--> The names of the steps become text only when a route is asked for.<!--VR-0861-->
- The functions that read a tree return a list or a map that the caller frees (`Routes(a)`, `Find(r, a)`, `Counts(a)`, `TagCounts(a)`, `CountsBy(key, a)`, each with `context.allocator` as the default), and `HasRoute(r)` takes nothing.<!--VR-0862--> A route in such a list, and a key of such a map, is memory of the tree, good until the tree is freed: the text of a route is written once for each tag at each path, the first time it is asked for, and so is the text of a value of the metadata that is no string.<!--VR-0863--> `Counts` has the type `map[route]int`, with the routes of `Routes` in their order.<!--VR-0864-->
- `CountsBy` writes a number as JSON does (3 and 3.0 are both `3`), a bool as `true` or `false`, and a tag as a route names it, `Orc.hurt.Damaged`.<!--VR-0865-->
- `String(a)` is the drawing as one block of `a`, by default `context.temp`.<!--VR-0866--> Two steps with one name are one line of it, as two copies of a generic function are, and a value of the metadata is written as `println` writes it.<!--VR-0867-->
- The file format of `Dump` is the one of the Go package, so that the two read each other's recordings: one line of JSON for each call, with the paths of its leaves and the leaves.<!--VR-0868--> A step is written with its function, the type it is a method of, and the last part of the import path of its package; a tag of the metadata as the string that names it; a float that JSON has no form for as the word `NaN`, `+Inf` or `-Inf`.<!--VR-0869-->
- `Dump(w io.Writer) cant DumpWriteFailed, TapeEncodeFailed` frees the leaves that it wrote, and the part of the tape that it wrote with them: a leaf that the program still holds is not read afterwards.<!--VR-0870--> When the writer fails the tree keeps both, and the error says how many leaves under `leaves`.<!--VR-0871-->
- A tick of a recording is checked: a line that names one past 1<<62, or a negative one on the tape, is wrong, since the ticks of a tree could not go on from it, and `FromJson` leaves out what names one.<!--VR-0872--> Reading a recording takes time for its text and not for the numbers that stand in it: an input that replaces the inputs of earlier ticks does so run by run.
- `Load(r io.Reader, a) *Tree cant LoadDecodeFailed` returns a tree or an error, as every function does (§9.1): when a line is wrong, the tree is freed, and the error has the number of the line under `line` and what was wrong under `why`.<!--VR-0873--> The method `tree.Load(r)` adds a recording to a tree that the program made, which then has the lines before the one that is wrong: that is how the recording of a game that crashed while writing is read.<!--VR-0874-->
- A leaf that was read back is read as any other.<!--VR-0875--> Its steps and its tag are names of the recording, kept by the tree, and no functions and tags of the program that reads: a route is matched as text, `TagFunc` is the last step of its route, and `Never()` takes it for the outcome with its name at that function.<!--VR-0876--> A whole number of its metadata is an integer, any other number a float.<!--VR-0877--> A value that metadata cannot hold, an object, an array or `null`, which a recording of the Go package may have, is the string of its JSON, and is written back by `Dump` as the value it was.<!--VR-0878--> The string has a mark in front that `String` leaves out;<!--VR-0879--> a string that starts with the mark and has anything but one object, one array or `null` behind it is a string like any other, so that no string can put something else into what a tree writes.<!--VR-0880-->
- **By one call (O40).** `tree.Json(a)` is the tree as one object of JSON, the line that `Dump` writes for all of it, without the end of the line, in memory of `a`;<!--VR-0881--> it frees nothing of the tree, and a nil tree is `{"Paths":[],"Leaves":[]}`.<!--VR-0882--> A value of the tape that JSON could not hold is not on it (`Dump` says so).<!--VR-0883--> `destiny.TreeFromJson(data, a)` makes a tree of it, as `Load` makes one of a file with that one line: `*Tree cant Malformed, TooLarge`, and there is no tree when it fails.<!--VR-0884--> `leaf.Json(a)` is one leaf that stands alone, with `Tag`, `Tick`, `Metadata` and the `StackFrames` of its route from the root of its tree (a tick 0 and metadata without a key are left out), and `tree.LeafFromJson(data)` grows it on a tree, `*Leaf cant Malformed, TooLarge`: it is kept as a leaf of a recording is (below), it keeps its tick when the tree is not past it, and the tree goes on to that tick, otherwise it gets the tick of the tree;<!--VR-0885--> it belongs to the tree.<!--VR-0886--> All of the text is checked before anything of it goes into the tree.<!--VR-0887--> A nil tree grows nothing, and the leaf is nil.<!--VR-0888--> So one program sends its leaves to another as they grow. What is refused is what §9.8 refuses, with `offset`, `why` and `what`: a text that is not of the form (for `LeafFromJson` a leaf without a `Tag` or without a step, and a tick past 1<<62), more than 1 MB of text, a path of more than 1024 steps or a leaf with more than 1024 values.<!--VR-0889--> A step that `branch` named has its name alone, so a leaf that was read back under it is not, for `Never()`, an outcome of the function that called `branch`, as after `Load`.<!--VR-0890--> `encoding/json` does none of this by itself.
- `ToJson(a)` returns the tree as a `TreeJson`, the type of the Go package with its field names, which `encoding/json` writes as the line that `Dump` writes;<!--VR-0891--> all of it is memory of one arena over `a`, which its `Free` gives back.<!--VR-0892--> A value of its metadata is a pointer to the value.<!--VR-0893--> `FromJson(tj, a)` makes a tree of one.<!--VR-0894-->
- **The tape** is kept as the Go package keeps it.<!--VR-0895--> `Start(v)` begins a take in the tick that the tree is in, and `Input(v)` is the input of that tick;<!--VR-0896--> both write `v` as JSON at once (`encoding/json`, §17), into memory of the tree, so the value may change afterwards.<!--VR-0897--> Equal inputs of ticks that follow each other are stored once, with the number of ticks.<!--VR-0898--> `Dump` writes the tape of the leaves that it writes on the same line (`"Starts"` and `"Inputs"`, as the Go package names them), and `Load`, `ToJson` (`TreeJson.Starts`, `TreeJson.Inputs`, each value a `json.RawMessage`) and `FromJson` carry it.<!--VR-0899-->
  - `Takes(a)` returns the takes of the tree in their order, a list of `a` that `destiny.FreeTakes(takes, a)` gives back;<!--VR-0900--> `TakeAt(tick, a)` returns the take of a tick, or nil, freed with its `Free`.<!--VR-0901--> **A take is a copy**, as a part is: its start value, its inputs and what it knows of its leaves are memory of one arena over `a`, so `Dump` and more leaves on the tree do not change it.<!--VR-0902--> It still names its routes through the tree that it was cut from: `Diverged` needs that tree alive.<!--VR-0903--> Inputs from before the first `Start` are a take without a start value.<!--VR-0904-->
  - `ReadStart(into, a)` and `ReadInput(tick, into, a)` fill a pointer as `json.Unmarshal` does, with memory of `a` (§17.1), and return false when there is nothing to read.<!--VR-0905--> Each is `bool cant TapeDecodeFailed, TapeEncodeFailed`: the first when the value does not fit what it is read into, with the tag of the error of `encoding/json` under `cause`;<!--VR-0906--> the second when the value that `Start` or `Input` was given was one that JSON cannot hold (a `NaN`, a map with a key that is no string or number).<!--VR-0907--> Both have the tick under `tick`.<!--VR-0908-->
  - Such a value is not on the tape, and `Start` and `Input` say nothing: they are called in every tick of a game and cannot fail.<!--VR-0909--> The tree remembers the tick, the take that covers it fails to read it, and `Dump`, which is `cant DumpWriteFailed, TapeEncodeFailed`, writes everything else and then fails once with the first such tick.<!--VR-0910--> The Go package keeps the error of its encoder and returns that one; here a function fails with a tag of its own (§9.1), so the tree keeps the tick and not the error.
  - `Diverged(replay, a)` compares the take with the tree of a game that played it again and returns nil, or a `*Divergence` with the first tick that differs and the routes that are `Missing` and `Extra` there, as `[]route`, sorted, in an arena over `a` that its `Free` gives back.<!--VR-0911--> The routes are copies: a divergence needs neither tree.<!--VR-0912-->
  - A sequel (`Sequels`, `SequelCounts`) does not cross the start of a take: what happened in the next game did not come of this one.<!--VR-0913-->
- The package does not use `encoding/json` for its file, only for the values of the tape.<!--VR-0914--> The shapes that `encoding/json` reads (§21) are written into a program that reaches one of its functions, so a program that grows leaves and dumps them, and never calls `Start`, `Input`, `ReadStart` or `ReadInput`, does not pay for them.

A tree is safe to use from several threads.<!--VR-0915-->

### 10.4 When a tree records
Nothing is recorded unless the program asks for it.<!--VR-0916-->

| Mode | How | Memory |
|---|---|---|
| Off | `context.fate` is nil, which it is until the program assigns it | none <!--VR-0917--> |
| On, kept in memory | `context.fate` holds a tree that is never dumped | grows for as long as the tree lives; what tests use <!--VR-0918--> |
| On, dumped | the program calls `Dump` from time to time | bounded: the tree forgets what it wrote <!--VR-0919--> |

- Off, a `grow` statement is a nil check, and its values are not evaluated (§10.1).<!--VR-0920-->
- The assignment holds for the function that made it and for what it calls (§11.1), so one part of a program records and another does not.<!--VR-0921--> A function stops the recording below itself with `context.fate = nil`.<!--VR-0922-->
- The tracking of the route (§8.2) does not depend on any of this: it always runs, because errors need it, and so recording can start at any moment.<!--VR-0923-->
- The tape is recorded only when the program calls `Start` and `Input`.<!--VR-0924-->

**`-no-fate`** (O16) builds a program without its `grow` statements: they are checked as always and then left out of the C, values included.<!--VR-0925--> Everything else stays: `grows` lists, `branch`, `here`, `resume`, assignments to `context.fate`, and the package `destiny`, which still reads recordings.<!--VR-0926--> A tree in such a program never gets a leaf.<!--VR-0927--> The flag belongs to `build` and `run`;<!--VR-0928 front--> `varemara test` refuses it, because the tests of the routes of a tree would all fail.<!--VR-0929 front-->

## 11. Memory

### 11.1 The context
`context` is a value that every function receives from its caller without it being written.<!--VR-0930-->

| Field | Type | |
|---|---|---|
| `context.allocator` | `mem.Allocator` | where memory is taken when no allocator is named (§11.3) <!--VR-0931--> |
| `context.temp` | `mem.Allocator` | scratch memory, freed all at once with `freeAll(context.temp)` <!--VR-0932--> |
| `context.fate` | `*destiny.Tree` | where `grow` adds leaves <!--VR-0933--> |
| `context.cancel` | `*cancel.Token` | what a function that waits (a read from a socket, a sleep) watches to stop early (§17.3) <!--VR-0934--> |

An assignment to a field holds for the rest of the function and for everything it calls from then on.<!--VR-0935--> It ends when the function returns;<!--VR-0936--> the caller's context is as before.<!--VR-0937--> The route is part of the context too, and is read with `here()` only.<!--VR-0938 front-->

- `context` alone is not a value: it is not assigned, passed, stored or compared.<!--VR-0939 front--> Only its fields are read and assigned, and a field has no address (`&context.allocator` is a diagnostic): a pointer to it would outlive the function whose context it is.<!--VR-0940 front-->
- A function literal is a function of its own. It has the context of whoever calls it, not of the function it is written in, and what it assigns ends when it returns.<!--VR-0941-->
- A default value of a parameter is evaluated by the caller (§6), so `a mem.Allocator = context.allocator` is the allocator of the caller.<!--no rule-->
- The variables of the packages get their values with the context that `main` starts with, and so do the functions `init`: what one assigns to the context ends when it returns (§6).<!--VR-0942-->

At the start of `main`, `context.allocator` is the heap of the runtime, safe for several threads, and `context.temp` is an arena of the main thread.<!--VR-0943--> A thread started with `thread.Start` has the context of that call, with a temporary arena of its own.<!--VR-0944-->

### 11.2 Allocating and freeing
- `new(T)` returns a `*T` to zeroed memory.<!--VR-0945--> `make` makes a slice, a dynamic array or a map: `make([]T, n)` and `make([]T, n, cap)` return a slice of `n` zero elements over memory for `cap` of them.<!--VR-0946--> The length and the capacity are integers of any type;<!--VR-0947--> one below zero, a capacity below the length and more elements than memory can hold are a panic (`make: length -1 out of range`).<!--VR-0948-->
- A value of no bytes (`new(struct{})`, `make([]T, 0)`) takes nothing from an allocator: its address is the same for all of them, and `free` gives nothing back for it.<!--VR-0949-->
- **The allocator can always be named** (O19): `new(T, a)`, `make([]T, n, a)`, `make([]T, n, cap, a)`, `make(map[K]V, a)`, `clone(f, a)`, `here(a)`.<!--VR-0950 front--> A function of the library that returns new memory has an allocator as its last parameter, with the default `context.allocator`;<!--VR-0951--> where a `...` parameter stands in the way, a second function with the suffix `In` takes the allocator first (`fmt.SprintfIn(a, format, args...)`).<!--VR-0952--> A dynamic array and a map keep the allocator they were made with.<!--VR-0953-->
- `free(x)` frees a pointer from `new`, a slice from `make`, a string (all three through `context.allocator`, or through `a` in `free(x, a)`: they do not remember where they came from), a dynamic array, a map, a cloned function (these three through the allocator that they hold, so `free` takes none for them), a place or an error (through the allocator that it holds;<!--VR-0954--> the variable is left nil, §9.6).<!--VR-0955--> `free(nil)` does nothing, and neither does `free` of a nil pointer, of a nil slice or of a string of the length 0, which is no memory: the length is asked when the program runs, and nothing is called.<!--VR-0956--> A slice is freed by the address of its first element, so it must start where the slice of `make` started.<!--VR-0957--> A string is freed by the address of its first byte, so it starts where its block starts: a part of another string (`s[i:j]`, the result of `strings.TrimSpace`) is not freed.<!--VR-0958--> The built-in does no origin check.<!--VR-0959--> A tracking allocator reports an unknown address as a bad free.<!--VR-0960--> `vet` checks the cases of §27.3.<!--VR-0961 front--> A constant string is refused: `invalid argument: ... for built-in free: a constant string is no memory of an allocator`.<!--VR-0962 front-->
  - `free(x)` uses the allocator that the context has when `free` runs.<!--VR-0963--> A deferred one, `defer free(x)`, uses the one that the context has at the `defer` statement (§7): what was allocated just before goes back to where it came from, whatever the function assigns to `context.allocator` afterwards.<!--VR-0964-->
- `freeAll(a)` frees everything an allocator gave out, when the allocator can do that: it calls `a.FreeAll()`.<!--VR-0965-->
- `new`, `make`, `clone` and `here` panic when the allocator returns no memory (`out of memory`).<!--VR-0966--> With a second result they do not: `p, ok := new(T)`, `s, ok := make([]T, n)`, `g, ok := clone(f)` and `p, ok := here()` give nil and false (P12).<!--VR-0967--> An allocator that is nil has no memory.<!--VR-0968-->
- In `make([]T, n, x)` the argument `x` is the capacity when it is a number, and the allocator otherwise.<!--VR-0969 front-->
- The address of a variable of a function is gone when the function returns, and a literal is such a variable (§11.3). `return &x` and `return &T{...}` are therefore diagnostics, which name the way: `p := new(T); *p = T{...}; return p`.<!--VR-0970 front--> A view of such a variable is gone with it, so three results more are diagnostics, which say to take the memory from an allocator with `make`:<!--VR-0971 front-->
  - a slice literal, the empty one included, of a slice type by its underlying type: `cannot return a slice literal: its elements are a variable of this function, which is gone after the return (SPEC §11.2); take the memory from an allocator with make`;<!--VR-0972 front-->
  - a slice of an array of the function, a parameter and a receiver included (`a[:]`, `a[i:j]`, every form of it, also with the address written in front, `(&a)[:]`, and `(&[3]int{1, 2, 3})[:]`, which is reported as a slice of a literal is): `cannot return a slice of a.rows: a is a variable of this function, which is gone after the return (SPEC §11.2); take the memory from an allocator with make`;<!--VR-0973 front-->
  - a slice of an array literal: `cannot return a slice of a literal: the literal is a variable of this function, which is gone after the return (SPEC §11.2); take the memory from an allocator with make`.<!--VR-0974 front--> (Anywhere else an array literal is not sliced: `slice of unaddressable value`, as in Go.)<!--VR-0975 front-->

  Only the return statement itself is looked at, without the parentheses around a result: a variable that holds a view (`s := []int{1}; return s`), a literal inside a call, a slice of a slice and a slice of what a pointer leads to (`return p.arr[:]`, `p := &a; return p[:]`) are not reported, and a pointer or a view that leaves a function another way is the program's mistake (§7.1).<!--VR-0976 front--> In a function literal the variables that count are those of the literal.<!--VR-0977 front-->

### 11.3 What allocates
Only these: `new`, `make`, `clone` and `here`, through the allocator they are given or `context.allocator`;<!--VR-0978--> `append` and an assignment to a map element, through the allocator the value holds;<!--VR-0979--> a literal of a dynamic array or of a map that has elements, which is the appends and the assignments that it stands for, through `context.allocator`;<!--VR-0980--> `fail`, through `context.allocator` (§9.4);<!--VR-0981--> and functions of the standard library, through their allocator parameter.<!--VR-0982--> No operator, no conversion, no `defer`, no closure, no interface value, no `...` argument and no `grow` on a nil tree allocates.<!--VR-0983-->

### 11.4 Allocators
`mem.Allocator` is an interface with the methods `Alloc`, `Free`, `Resize` and `FreeAll`.<!--VR-0984--> A program can write its own: any type with the four methods is one.<!--VR-0985-->

```go
type Allocator interface {
    Alloc(size, align uintptr) unsafe.Pointer
    Free(p unsafe.Pointer)
    Resize(p unsafe.Pointer, oldSize, newSize, align uintptr) unsafe.Pointer
    FreeAll()
}
```

- `Alloc` returns `size` bytes whose address is a multiple of `align`, a power of two, with every byte zero.<!--VR-0986--> It returns nil when there is no memory, and only then: a block of no bytes has an address too.<!--VR-0987-->
- `Free` gives back a block that `Alloc` or `Resize` of the same allocator returned.<!--VR-0988--> `Free(nil)` does nothing.<!--VR-0989-->
- `Resize` makes the block at `p`, of `oldSize` bytes, `newSize` bytes long and returns where it is now.<!--VR-0990--> The bytes that both sizes have stay, and the new ones are zero.<!--VR-0991--> When it returns nil there is no memory, and the block at `p` is as before.<!--VR-0992--> `Resize` of nil is `Alloc`.<!--VR-0993-->
- `FreeAll` gives back every block at once, for an allocator that can: an arena can, and the heap, which does not know its blocks, does nothing.<!--VR-0994-->
- No memory is nil in every build.<!--VR-0995--> The heap refuses a block of more than half of what an address can reach by itself, and for every other size the answer is the system's, also for a block that the program never uses (§16.5).<!--VR-0996-->

The type is declared in the package `runtime`, because the context has two fields of it, and `mem.Allocator` is its name: a program and the messages of the compiler use that one.<!--VR-0997 front--> The package `mem` has these (O26):

| Allocator | Made with | What it is for |
|---|---|---|
| the heap | `mem.Heap()` | general use; `context.allocator` at the start of `main` <!--VR-0998--> |
| pages | `mem.Pages()` | every block is whole pages taken from the system and given back to it by `free`; large buffers, and memory under another allocator. `mem.PageSize()` is the size of a page <!--VR-0999--> |
| an arena | `mem.NewArena(chunkSize, backing)` | many blocks that are freed together; it takes chunks from `backing`. `context.temp` is one <!--VR-1000--> |
| a bump allocator over a buffer | `mem.NewFixed(buf)` | blocks of any size from memory the program gives, one after the other, with no other allocator under it; `free` gives back only the last block, `freeAll` all of them <!--VR-1001--> |
| a buffer first, another allocator after | `mem.NewStackFallback(buf, backing)` | small work stays in `buf`, usually an array of the function, and only what does not fit goes to `backing` <!--VR-1002--> |
| a pool | `mem.NewPool(buf, blockSize, align)` | blocks of one size from memory the program gives; a block that is freed is used again <!--VR-1003--> |
| a tracking allocator | `mem.NewTracking(backing, routes)` | wraps another one and remembers, for every block, its size and, with `routes` set, the route that allocated it; the tests use it to find leaks (§15) <!--VR-1004--> |
| a failing allocator | `mem.NewFailing(n, backing)` | passes the first `n` allocations on to `backing` and refuses every later one, so that a test can run each path where memory runs out <!--VR-1005--> |
| a lock over another allocator | `mem.NewLocked(backing)` | passes every call on to `backing`, one at a time, under a mutex of the system: it makes an allocator that is not safe for several threads, an arena, safe for them (§12.1) <!--VR-1006--> |

```go
var blocks [64 * mem.KB]byte // memory of the program itself: a kernel has nothing else at first

func boot() {
    fixed := mem.NewFixed(blocks[:])
    context.allocator = fixed.Allocator()
    table := make([]Entry, 128) // from blocks
    ...
}

func render(names []string) string {
    var buf [4 * mem.KB]byte
    scratch := mem.NewStackFallback(buf[:]) // what does not fit comes from context.allocator
    parts := make([dynamic]string, scratch.Allocator())
    defer free(parts)
    ...
}

func TestLoadSurvivesNoMemory(t *testing.T) {
    count := mem.NewFailing(-1) // a negative number never refuses: it only counts
    load(count.Allocator())
    for n := 0; n < count.Allocations(); n++ {
        failing := mem.NewFailing(n)
        load(failing.Allocator()) // the allocation with the number n gets nil
    }
}

big := make([]byte, 16*mem.MB, mem.Pages()) // straight from the system
defer free(big, mem.Pages())                // and back to it
```

The heap and the pages are safe for several threads.<!--VR-1007--> An allocator that a program makes (an arena, a pool, a bump allocator, the others) is not, unless it is made so.<!--VR-1008--> `mem.Heap` and `mem.Pages` do not exist in a freestanding program (§13.1);<!--VR-1009--> the allocators over a buffer do.<!--VR-1010-->

An arena and a tracking allocator have memory of their own, which they take from the allocator under them: `mem.NewArena` and `mem.NewTracking` return a pointer (`*mem.Arena`, `*mem.Tracking`), nil when there is no memory for it, and `Destroy` gives everything back.<!--VR-1011--> The pointer is a `mem.Allocator` as it is.<!--VR-1012--> The others have none: `mem.NewFixed`, `mem.NewStackFallback`, `mem.NewPool` and `mem.NewFailing` return a value, and the allocator is the address of the variable that holds it, which `Allocator()` returns.<!--VR-1013--> Such a variable stays where it is while its blocks are in use;<!--VR-1014--> a copy of it is another allocator over the same memory.<!--VR-1015--> Every `backing` parameter has the default `context.allocator`.<!--VR-1016-->

| Type | What it has besides the four methods |
|---|---|
| `*mem.Arena` | `Allocator()`; `Reset()`, which is its `FreeAll`: every block is free, the first chunk is kept and the others go back; `Used()`; `Destroy()` <!--VR-1017--> |
| `mem.Fixed` | `Allocator()`; `Reset()`, its `FreeAll`; `Used()`; `Owns(p)`, whether an address lies in the buffer; `BeginCheck()` and `EndCheck()`, the check under the address sanitizer (§27.4) <!--VR-1018--> |
| `mem.StackFallback` | `Allocator()`, `Used()`, `Owns(p)`, `BeginCheck()` and `EndCheck()` (§27.4, for the buffer). Its `FreeAll` makes the buffer free and nothing else: a block that came from `backing` is freed one by one <!--VR-1019--> |
| `mem.Pool` | `Allocator()`, `Blocks()`, `InUse()`, `BlockSize()`, `BeginCheck()` and `EndCheck()` (§27.4). `NewPool` takes the alignment of the blocks as its last argument, 16 when it is left out (a vector of 256 bits needs 32). The size of a block is rounded up to a multiple of it, and a block serves every alignment up to it; `Alloc` returns nil for more of either, and `Resize` for a size above a block <!--VR-1020--> |
| `*mem.Tracking` | `Allocator()`; `Live()` and `Bytes()`, the blocks in use and their bytes; `Leaks(a)`, the same blocks as a `[]mem.Leak` (`Size`, and `Route`, which ends with the function that asked for the memory) in the order of their allocation; `DoubleFrees()`, and `BadFrees(a)`, the routes of those frees as a `[]route`; `Guard()`, which makes it safe for several threads from then on (the four methods of an allocator and the counts hold a mutex of the system; `Leaks` and `BadFrees` are asked when no other thread uses it), and reports whether the system had a mutex; `Destroy()`. A `Free` or a `Resize` of an address that is no block in use is counted and not passed on. Its `FreeAll` frees its blocks one by one and does not call the `FreeAll` under it, where its own notes are. `Leaks` and `BadFrees` return one block of `a`, the slice with the texts of its routes behind it, which the caller frees with the slice. The routes are kept only by a Tracking that was made with `routes` set (`mem.NewTracking(backing, true)`): each costs one more block of the allocator under it, and a block that grows keeps the route that allocated it. `EnableHistory(n)` (§27.1) makes it keep the last `n` blocks that were freed, and explain the first `n` invalid frees and resizes; it needs a fresh Tracking made with routes: no block in use, no invalid operation and no history yet. It returns false, and the Tracking is as it was, for such a Tracking that is not fresh, for a negative `n`, for a count whose records cannot be one block, and when the allocator under it has no memory for the ring, which is one block that `Destroy` gives back with all the rest of the history; `n` of 0 returns true and leaves the history off. `HistoryCap()`, `Retained()`, `Evicted()`, `Reused()` (the records dropped because their memory was given out again, §27.1) and `Omitted()` count the history, and `Released(a)` and `Incidents(a)` read it as a `[]mem.Release` and a `[]mem.Incident` in one block of `a` that the caller frees with the slice, as `Leaks` does; a route that reads empty is unavailable. In the program of a test that keeps a history (`varemara test -mem-history N`, §27.2) a Tracking that has one also stores, with each route it keeps, the source position of the operation that asked, a `mem.Pos` (`File`, `Line` and `Col` as a diagnostic has them; a `Line` of 0 is unavailable, as it is in every other program): `Leak.Site`, `Release.AllocSite` and `FreedSite`, `Incident.AllocSite`, `FreedSite` and `AskedSite`, and `BadSites(a)`, one `Pos` for each route of `BadFrees`, in one block of `a` as the others are (step 55.2) <!--VR-1021--> |
| `mem.Failing` | `Allocator()`; `Allocations()`, how many allocations were asked for, a `Resize` to a larger size being one; `Refused()` <!--VR-1022--> |
| `*mem.Locked` | `Allocator()`; `Destroy()`. Its own memory, a few words and the mutex, is a block of the heap, so a `FreeAll` of the allocator under it leaves it whole; `NewLocked` returns nil when there is no memory or no mutex. What is asked of the allocator under it directly is not guarded <!--VR-1023--> |

- In an arena, a `Fixed` and the buffer of a `StackFallback`, the block that was given out last is the only one that `Resize` makes longer where it is, and in the last two the only one that `Free` gives back.<!--VR-1024--> A dynamic array that is alone at the end of one grows without a copy.<!--VR-1025-->
- A block of the pages has a page of its own in front of it, where its size is: one byte costs two pages.<!--VR-1026--> The address of a block is a multiple of the size of a page, and an alignment above that is not served (nil).<!--VR-1027-->
- A block of no bytes of a `Fixed` takes one byte, so that no two blocks have the same address.<!--VR-1028-->
- `mem.KB`, `mem.MB` and `mem.GB` are untyped constants.<!--VR-1029 front--> `mem.Zero(p, n)` and `mem.Copy(dst, src, n)` are for a program that writes its own allocator: `Alloc` returns zero bytes, and `Resize` keeps the old ones.<!--VR-1030-->

### 11.5 Checks
An index outside a slice, an array, a dynamic array or a string is a panic with the route (P18): `index out of range [5] with length 3`.<!--VR-1031--> So are the bounds of a slice expression, which are checked against the capacity (the length, for a string; a bound that the source leaves out is written as the number that it stands for), and the length that `a = a[:n]` gives a dynamic array: `slice bounds out of range [2:9] with capacity 8`.<!--VR-1032--> When the second of three bounds is after the third, or the third is after the capacity, the message has those two: `slice bounds out of range [:4:1] with capacity 5`.<!--VR-1033--> An index, a bound or a length of a type that holds more than an `int` does (an `int64`, where an `int` has 32 bits) is checked as it is, and not as what an `int` keeps of it; the message has the number.<!--VR-3367--> `-no-bounds-check` removes these checks.<!--VR-1034--> A nil pointer is not checked by the language, but for a program with the safety profile (§22.8, SP-10).

The optional diagnostics of §27 add evidence about the lifetime of a block. The rules for allocation, copies, views, moves of errors and cleanup stay the same.<!--VR-1035-->

## 12. Threads

The language has no statement for threads and no channels (O10, P15).<!--VR-1036 front--> Both are in the standard library, written in Varemara over the thread layer (§16.6): pthreads when the program is linked with C, Linux's `clone` and `futex` in a native build, what the program supplies when it is freestanding.

### 12.1 The package `thread`
```go
func Start(f func() cant, a mem.Allocator = context.allocator) *Thread cant StartFailed
func (t *Thread) Join() error
func (t *Thread) Detach()

func NewPool(threads int, a mem.Allocator = context.allocator) *Pool cant StartFailed
func (p *Pool) Go(f func() cant)
func (p *Pool) Wait() error
func (p *Pool) Close() error
```

- `Start` runs `f` on a new thread of the operating system.<!--VR-1037--> It takes three blocks from `a`: one for the `Thread`, one for a clone of `f` (§5.2), and one for the route of the function that calls `Start` (`here(a)`, §8.4).<!--VR-1038-->
  - The thread works on its own copies of the variables that `f` uses, as they are when `Start` is called.<!--VR-1039--> What the thread shall change for others, it gets as a pointer: a thread that writes to a variable of its starter writes to its copy.<!--VR-1040--> Only `f` is cloned: a function literal that `f` makes later and that uses only variables of the starter sees the originals (§5.2), as for a task of a `Pool` (§26.12).<!--VR-1041-->
  - When there is no memory for one of the blocks, or the system has no thread to give, `Start` gives back what it took and fails with `StartFailed`.<!--VR-1042--> That error has the route of the function that called `Start` (§12.3).<!--VR-1043--> A nil `f` is a panic.<!--VR-1044-->
- The thread starts with a copy of the context of the call: the same allocator and fate, a temporary arena of its own, and the route of the function that called `Start`.<!--VR-1045--> The routes of what the thread does continue the route of what started it.<!--VR-1046--> This is `errors.Async` and `destiny.Fork`, done by the library, with `here` and `resume` (§8.4).
  - The threads of a program share `context.allocator`, so it is one that is safe for several threads: the heap, which it is when `main` starts, or another one behind `mem.NewLocked` (§11.4).<!--VR-1047--> A tracking allocator is made safe with `Guard()`.<!--VR-1048-->
- `Join` waits for the thread, frees what `Start` took, on the thread that joins, and returns the error that `f` ended with, or nil.<!--VR-1049--> The caller holds that error (§9.6).<!--VR-1050-->
- `Detach` gives the thread up: it frees itself when it ends, and its error is freed unread.<!--VR-1051--> The allocator of a detached thread is one that is safe for several threads.<!--VR-1052-->
- A thread is given up once, with `Join` or with `Detach`, and the `*Thread` is not used after that.<!--VR-1053--> A second `Join` or `Detach` is a panic while the thread still runs;<!--VR-1054--> after that the `Thread` is memory that was freed.<!--VR-1055-->
- The program ends when `main` returns, whatever its threads are doing.<!--VR-1056-->
- **`Pool`** (O48, §26.12) is a fixed number of threads that run the functions that they are given: for many short tasks, where `Start` is for one long one.<!--VR-1057--> It is Varemara's own; Go has no such type, and it is not there in a freestanding program (`context.cancel` is not, §17.3).<!--VR-1058-->
  - `NewPool(n, a)` starts `n` threads with `Start`.<!--VR-1059--> `n` below 1 is the panic `thread: NewPool with no threads`.<!--VR-1060--> It takes one block of `a` for the pool and the list of its threads, and what `Start` takes for each thread;<!--VR-1061--> `a` is safe for several threads, as for `Start` of a detached thread.<!--VR-1062--> When a thread cannot be started, the ones that run are ended and joined, the block is freed, and `NewPool` passes the error of `Start` on (`thread.Start.StartFailed`);<!--VR-1063--> with no memory for the block it fails with its own `StartFailed`.<!--VR-1064-->
  - `Go(f)` takes three small blocks from the allocator of the pool: a clone of `f` (§5.2), the place of the caller (`here`, §8.4) and the task itself, which holds `context.allocator`, `context.fate` and `context.cancel` of the caller.<!--VR-1065--> It does not wait for a thread.<!--VR-1066--> The tasks wait in a list, in the order in which they were given, and the list has no limit.<!--VR-1067--> No memory is a panic, as for `sync.WaitGroup.Go`;<!--VR-1068--> so are a nil `f` (`thread: Go of a nil function`) and `Go` on a pool that is being closed (`thread: Go on a closed Pool`).<!--VR-1069--> A task may call `Go` on its own pool.<!--VR-1070--> Only the function value that is given to `Go` is cloned, at the call of `Go`: a function literal that the task makes later and that uses only variables of the function around the task, none of the task's own, still sees the originals (§5.2), which the thread of the pool reads while that function goes on.<!--VR-1071--> Those variables must not change, and not end, before every task has returned; a task that gives a task copies what the literal needs into a variable of its own.
  - A thread takes the first task of the list and runs it under its place with the three fields set (`resume`, §8.4), so a task has the route, the allocator, the tree and the cancel token of the function that gave it, as a thread of `Start` has those of its starter.<!--VR-1072--> `context.temp` is the arena of the thread of the pool, which the thread empties (`freeAll(context.temp)`) behind every task;<!--VR-1073--> then it gives back the three blocks, so nothing of a task is left when `Wait` returns.<!--VR-1074-->
  - The pool keeps the error of the first task that failed and frees the others.<!--VR-1075--> `Wait` waits until every function that was given has returned (the ones that the tasks give while it waits too) and returns that error, which the caller holds (§9.6);<!--VR-1076--> the pool then holds none and goes on working, so a second `Wait` returns nil.<!--VR-1077--> `Close` waits as `Wait` does, ends the threads, joins them, frees the pool and returns what `Wait` would.<!--VR-1078--> The `Pool` is not used after `Close`.<!--VR-1079-->
  - A task that panics ends the program, as everywhere: the pool does not catch it (there is no `recover`, §19).<!--VR-1080--> A task that waits for another task of the same pool takes a thread: with all threads waiting, the pool waits for ever. `Wait` in a task of the same pool waits for itself.
  - `Start` and `Join` grow their outcomes (§17.5) for the threads of the pool, on the tree of the function that calls `NewPool` and of the one that calls `Close`;<!--VR-1081--> the pool grows nothing of its own.<!--VR-1082-->

### 12.2 The package `sync`
`Mutex`, `RWMutex`, `WaitGroup`, `Once`, `OnceFunc`, `OnceValue`, `OnceValues`, `Cond`, the atomic operations (the package `sync/atomic`), and channels.<!--VR-1083--> The two packages are Go's, ported (§17.1): the same names and the same behaviour, with thread where Go says goroutine, and the differences that each `PORT.md` lists.<!--VR-1084-->

- **The zero value of every type works, and none of them holds memory or an object of the system**: nothing is freed, as in Go.<!--VR-1085--> A lock is a word. A thread that finds it free takes it with one atomic operation; a thread that has to wait sleeps on the address of the word (`runtime.Wait`, §16.6).
- Where Go allocates, the function takes an allocator last (§17.1): `NewCond(l, a)`;<!--VR-1086--> `OnceFunc(f, a)`, `OnceValue(f, a)` and `OnceValues(f, a)`, which return a clone (§5.2) that `free` gives back.<!--VR-1087-->
- `(*WaitGroup).Go(f, a)` starts a thread of the operating system for `f`.<!--VR-1088--> As with `thread.Start`, the thread works on a clone of `f` and has the route of the function that called `Go`.<!--VR-1089--> It gives back what `Go` took from `a` before its task is done: when `Wait` returns, nothing of the tasks is left.<!--VR-1090--> No memory and no thread to give are panics.<!--VR-1091-->
- What Go reports as a fatal error is a panic with the same text: `sync: unlock of unlocked mutex`, `sync: negative WaitGroup counter`.<!--VR-1092-->
- **`sync/atomic`**: `AddInt32`, `LoadInt64`, `StoreUint32`, `SwapPointer`, `CompareAndSwapUintptr`, `AndUint32`, `OrInt64` and the rest of Go's functions for `int32`, `uint32`, `int64`, `uint64`, `uintptr` and `unsafe.Pointer`, and the types `Bool`, `Int32`, `Int64`, `Uint32`, `Uint64`, `Uintptr` and `Pointer[T]`.<!--VR-1093--> Every operation is sequentially consistent: all threads see the operations in one order.<!--VR-1094--> The compiler writes each function as one operation of the processor (§16.5).

```go
func NewChan[T any](size int, a mem.Allocator = context.allocator) *Chan[T]
func (c *Chan[T]) Send(v T)             // waits while the channel is full
func (c *Chan[T]) Recv() (T, bool)      // waits while it is empty; false when closed and empty
func (c *Chan[T]) Close()
func (c *Chan[T]) Len() int             // the values that were sent and not received yet
func (c *Chan[T]) Cap() int             // the size it was made with
func (c *Chan[T]) Free()
func (c *Chan[T]) SendCase(v *T) Case
func (c *Chan[T]) RecvCase(into *T, ok *bool = nil) Case
func Select(cases ...Case) int          // waits until one case can go, does it, returns its index
func TrySelect(cases ...Case) int       // -1 when none can go now
```

A channel with size 0 hands a value over directly, as Go's unbuffered channel: `Send` returns when a receiver has taken the value.<!--VR-1095--> A channel is a ring buffer with a lock; the channel and its slots are one block of `a`, which `Free` gives back.<!--VR-1096-->

- A send on a closed channel is a panic, and so are a `Send` that waits when the channel is closed, and a second `Close`.<!--VR-1097-->
- `Free` is called when no thread is inside a `Send`, a `Recv` or a `Select` of the channel.<!--VR-1098--> On a channel of size 0 the two sides of a hand-over are through with the channel when their calls return: the receiver of the last value may free the channel when its `Recv` has returned, though the sender may still be on its way out of `Send`, and so may the sender when its `Send` has returned.<!--VR-1099--> The same holds for a `Select` on either side.<!--VR-1100-->
- A case holds no memory: `SendCase(v)` sends the value that `v` points to, which is read when the case is taken, and `RecvCase(into)` receives into the variable that `into` points to.<!--VR-1101--> Both pointers are good until `Select` has returned.<!--VR-1102-->
- `Select` takes the first case, in the order of its arguments, that can go when it looks;<!--VR-1103--> Go's `select` picks one of them at random. A program that wants no case to starve puts the cases in another order from time to time.
- A case that receives can go when the channel holds a value, and when it is closed: the variable then gets the zero value, and `ok`, when it is given, false.<!--VR-1104-->
- A case that sends on a channel of size 0 can go when a receiver waits for it, in `Recv` or in a `Select`.<!--VR-1105--> Two `Select`s that meet on such a channel go both with their case for it, or neither does: a `Select` does one case and nothing of the others.<!--VR-1106-->
- A `Select` without cases waits for ever.<!--VR-1107--> The zero `Case` never goes: a case that is switched off for a round.<!--VR-1108-->

### 12.3 Rules
- The functions of `thread` and `sync` are not steps of a route (P30): `wg.Go(f)` and `thread.Start(f)` give the same route as calling `f`.<!--VR-1109-->
  - Their packages say so with `//vare:nostep` above the package clause (§4.5), which only a package of the standard library may have.<!--VR-1110 front--> No function of such a package is a step, a method and a function literal included.<!--VR-1111-->
  - What such a function calls has the route of its caller, then its own step: `Service.Run->Service.worker`, with `thread` in between or not.<!--VR-1112-->
  - An error that such a function makes itself has the route of its caller and the tag of the function: read in `main`, an error of `thread.Start` that `Service.Run` passed on is `Service.Run.StartFailed`, and its tag is `thread.Start.StartFailed`.<!--VR-1113--> The trace has the line of the `fail` statement in the library.<!--VR-1114-->
  - A leaf that such a function grows has the route of its caller too: `thread.Start` that `Service.Run` calls grows `Service.Run.Started`, and `Join` there `Service.Run.Joined`.<!--VR-1115--> The tag of the leaf is `thread.Start.Started`.<!--VR-1116-->
  - `here()` in such a function gives the place of its caller.<!--VR-1117-->
  - A route literal cannot name such a function.<!--VR-1118--> The check of §8.6 reads the program as if the package were not in between.<!--VR-1119-->
  - The outer test package of such a package (§15) is a package of its own, and has no `//vare:nostep` unless its files say so: its functions are steps, so a test of `thread` can name `TestX->work.Tag`.<!--VR-1120-->
- A value that is sent is copied.<!--VR-1121--> A pointer that is sent hands the memory over;<!--VR-1122--> the two sides agree on who frees it. An error is sent as a clone (§9.6).<!--VR-1123-->
- The language does not prevent two threads from changing the same memory.<!--no rule-->

## 13. Freestanding programs

`-target freestanding/amd64` builds a program for a machine without an operating system.<!--VR-1124-->

### 13.1 What changes
- The program calls nothing of a C library, with either backend.<!--VR-1125--> The runtime is Varemara (§16.6) and has its own `memcpy`, `memset` and `memmove`, which C compilers call by themselves.
- Packages that need an operating system cannot be imported: `os`, `time`, `cancel`, `log`, `flag`, `path/filepath`, `net`, `net/textproto`, `mime`, `mime/multipart`, `testing` and `c`, and every package of a program with `//vare:hosted` (§4.5).<!--VR-1126 front--> The diagnostic is `package os is not available for freestanding`.<!--VR-1127 front--> Of other packages the parts that need one are not there: `mem.Heap`, `mem.Pages`, `mem.PageSize` and `mem.NewLocked`, and what `fmt` prints to the standard output or reads from the standard input.<!--VR-1128 front--> `fmt.Sprintf`, `Fprintf` to a writer, and the allocators over a buffer work.<!--VR-1129--> `print` and `println` are a mistake, since there is no standard error output.<!--VR-1130 front-->
- There is no `main` and no start-up code: the program is entered through its exported functions.<!--VR-1131--> The boot code calls `vr_init()` first, a function of the runtime that gives the variables of the packages the values that are worked out and runs their functions `init` (§6).<!--VR-1132--> A constant, a table of constants and the address of a variable are there without it.<!--VR-1133-->
- The build writes an object file (`.o`), which the kernel's own link step and linker script put in place.<!--VR-1134 front--> With `-entry <name>` and `-base <address>` the native backend writes a static executable itself.<!--VR-1135 native--> A section of an assembly file whose name starts with `.boot` then stands in front of all code, at the start of the executable's first segment of code, where a boot loader looks for its mark.<!--VR-1136 native--> A section whose name starts with `.note.` holds notes of ELF, and the executable has a segment that points at them: `.note.pvh` says where an emulator enters a kernel (`examples/kernel`).<!--VR-1137 native-->
- Its functions of C and `.c` files are built and linked by whoever links the object file: a `.c` file, a `//vare:link` and a `//vare:include` in a package are a mistake.<!--VR-1138 front--> Assembly files (§14.3) are a part of the program.<!--VR-1139-->
- The program has a panic handler (§22.10), a function with `//vare:panic`, and one without it is the diagnostic `a freestanding program needs a function with //vare:panic`.<!--VR-1143 front--> The function `vr_os_panic` that a program of version 0.2 supplied is one like any other, which nothing calls.<!--VR-3237 front-->
- The program supplies the layer to the system (§16.6), as exported functions, in assembly, or in C that is linked later: then it declares the function with `//vare:extern`.<!--VR-1140--> Which of them it needs is known when it is built, and one that is missing is a diagnostic: `freestanding: thread or sync is used but vr_os_thread_start is not supplied`.<!--VR-1141 front--> A program that starts a thread needs `vr_os_cond_wait` and `vr_os_cond_broadcast` too, for the mutex of the tree that `thread.Start` grows its leaf on (§17.5), unless it is built with `-no-fate`.<!--VR-1142 front-->

| Function | What it does |
|---|---|
| `vr_os_thread_start(fn, arg unsafe.Pointer) int32` | starts a thread that calls `fn(arg)`, a function of C; 0 when it cannot, also when it cannot yet: `thread.Start` then fails with `StartFailed` <!--VR-1144--> |
| `vr_os_thread_exit()` | ends the thread that calls it; `fn` ends with it and does not return <!--VR-1145--> |
| `vr_os_yield()` | lets another thread run (`runtime.Yield`) <!--VR-1146--> |
| `vr_os_mutex_lock(m *uint32)`, `vr_os_mutex_unlock(m *uint32)` | a mutex is one 32-bit word that starts as zero <!--VR-1147--> |
| `vr_os_cond_wait(c, m *uint32)`, `vr_os_cond_signal(c *uint32)`, `vr_os_cond_broadcast(c *uint32)` | a condition variable is such a word too; `wait` gives the mutex back while it waits, and may return for no reason <!--VR-1148--> |
| `vr_os_random(p *byte, n uintptr)` | fills the `n` bytes at `p` with random bytes that are good for keys, or does not return (`crypto/rand`) <!--VR-1149--> |

A thread of such a program has the allocator of the one that started it, as any thread, and no temporary memory: `context.temp` is nil until the thread sets it.<!--VR-1150--> `examples/kernel` has the whole layer, for threads that take turns.

### 13.2 Functions without a context
A function with `//vare:export` is called by C, by assembly or by the processor's start-up code, none of which pass a context. It starts with an empty one: no allocator, no temporary allocator, no fate, an empty route.<!--VR-1151--> It sets what it needs: `context.allocator`, and `context.temp` for what uses the temporary memory (`fmt.Tprintf` and the scanning functions of `fmt` do). Its parameters and its result are numbers and pointers (P23).<!--VR-1152 front--> It handles its errors itself: it has no `cant`, no type parameters and no `...`, and is no method.<!--VR-1153 front-->

Its name is for C and for assembly alone.<!--VR-1154 front--> The program does not call it and does not use it as a function value;<!--VR-1155 front--> `unsafe.FuncAddr(f)` gives the address that C gets (§14.4).<!--VR-1156--> It is always a part of the program, whether something in the program names it or not.<!--VR-1157-->

An interrupt handler is an exported function that a stub in an assembly file calls (§14.3).

### 13.3 What already holds
Routes need no operating system (§8.2). `fail` works without memory (§9.4). Nothing allocates by itself (§11.3). The context is a parameter, not thread-local storage.

## 14. C, assembly and low-level access

### 14.1 Declaring a function of C or assembly
- `//vare:extern name` above a function without a body declares it; the name is one of C, or one with a `$` behind its first character, which a system has for the linker alone (`readdir$INODE64` of macOS on an Intel processor).<!--VR-1158 front--> Without a name, the name in C is the name of the function.<!--VR-1159--> It is called like any function and receives no context.<!--VR-1160--> No header is read: the declaration is the contract.<!--VR-1161 front-->
- Its parameters and results are numbers and pointers (P23): integers, floats, pointers and `unsafe.Pointer`, and at most one result.<!--VR-1162 front--> A `bool` is no number: C's own type for it is newer than much C code, which uses an `int`. A struct is passed by a pointer to it;<!--VR-1163--> it has C's layout (§5).<!--VR-1164--> A C function with a `...` is declared with the parameters that a call gives it, and `//vare:variadic n` says that the `...` begins behind the first n of them, at least one; a parameter behind it is no integer of 8 or 16 bits and no `float32`, since C passes an `int` or a `double` there, and all declarations of one C function in a program say the same n.<!--VR-1165 front--> The directive is needed for every such function, since a system may pass what is behind the `...` elsewhere: Apple's arm64 puts it on the stack. A function that is called with several lists of arguments is declared once for each, under names of its own (`//vare:extern printf`). In a package with `//vare:include` the header says where the `...` is, and the directive may be left out.
- A string is not passed as it is: it has no zero byte at its end. The package `c` has what a program needs for C: `c.String(s)` makes a copy for C with `context.temp`, `c.GoString(p)` is a view of a string of C, `c.Malloc` and `c.Free` are the memory of the C library, and `c.Errno()` is its `errno`.<!--VR-1166-->
- A function of the program that C calls has `//vare:export` (§13.2), and `unsafe.FuncAddr(f)` is what C gets as its function pointer.<!--VR-1167--> A function value is no such pointer, since it has a context and may have variables: a parameter of a function type is a diagnostic that says so.<!--VR-1168 front-->
- A C function reports failure its own way. The Varemara function that calls it turns that into `fail`, with the code in the metadata.<!--no rule-->
- A C function is not a step of a route.<!--VR-1169-->

### 14.2 Programs that use C
A program uses C when one of its packages has `.c` files, a `//vare:link` or a `//vare:include` directive, or declares a function with `//vare:extern` that no assembly file of it defines (§14.3).<!--VR-1170 front--> Such a program needs a C compiler, with either backend: it builds the `.c` files and links the program, and the layer to the system is the C library's (§16.6), so that the C code and Varemara's threads agree.<!--VR-1171 front--> The native backend writes an object file then, and the C compiler links it.<!--VR-1172 native--> Its build is slower than that of a program without C.

- **Files of C.** Every file that ends in `.c` in the directory of a package is compiled with the program, as C11 with `-O2`, and under the sanitizers when the program is.<!--VR-1173 front--> A warning in it is no error.<!--VR-1174 front--> A `.h` file is for those files and for `//vare:include`.<!--VR-1175 front--> A package that is built as one source file has none of them.<!--VR-1176 front-->
- **`//vare:link flags`** above the package clause gives flags to the linker: `-l<library>`, `-L<directory>` and `-pthread`, for macOS and iOS also `-framework <name>`, and no others, which are an error of the build (`LinkFlagRefused`).<!--VR-1177 front--> A directory that is not absolute is one of the package.<!--VR-1178 front-->

### 14.3 Assembly (P22)
- For `build`, `run` and `test` the compiler assembles each `.s` file itself and either links it directly in a native build or passes it to the C compiler as an object file.<!--VR-1179-->
- One instruction a line with the destination first, labels, directives for data and for sections.<!--VR-1180 front--> The instructions are those of the processor, the privileged ones included.<!--VR-1181 front--> A file is for one processor and says so in its name: `stubs_amd64.s`.<!--VR-1182 front-->
- A function of an assembly file follows the C calling convention of the system and is declared in Varemara with `//vare:extern`, in the package that has the file.<!--VR-1183--> Its label has a `.global`;<!--VR-1184 front--> without one no other file can use it, and the declaration is a mistake.<!--VR-1185 front-->
- A file whose name does not end in a processor is a mistake, since every instruction is one of a processor.<!--VR-1186 front--> The assembler knows `amd64`, `arm64` and `riscv64`: a build assembles the files for its own processor, and those for another one are no part of it.<!--VR-3294 front-->
- An assembly file sees the names that other assembly files define with `.global`, what the program exports (§13.2), and in a program that uses C the names of C.<!--VR-1187 front--> The other functions of Varemara have no names outside their code.<!--VR-1188 front--> A name that nothing defines ends the build (`UndefinedSymbol`), and so do two files with the same one (`SymbolDefinedTwice`).<!--VR-1189 front-->
- A program is not one that uses C (§14.2) because of its assembly files: natively it needs no C compiler.<!--VR-1190 front-->

**The syntax on x86-64.** `//` starts a comment.<!--VR-1191 front--> A line has any number of labels, then one instruction, one directive or nothing.<!--VR-1192 front--> Names have letters, digits, `_` and `.`, and are told apart by case;<!--VR-1193 front--> mnemonics, registers and directives are written in small letters.<!--VR-1194 front-->

```
.global count_spaces
count_spaces: // (s *byte, n int) int
	xor eax, eax
	test rsi, rsi
	jle .done
.next:
	cmp byte [rdi + rsi - 1], 32
	jne .other
	inc rax
.other:
	dec rsi
	jnz .next
.done:
	add [rel total], rax
	ret

.data
total: .quad 0
```

- **Labels.** `name:` is a label.<!--VR-1195 front--> One that starts with a point is local to the last ordinary label before it, so `.done` can be there again below the next one;<!--VR-1196 front--> from elsewhere it is `count_spaces.done`.<!--VR-1197 front--> A register, `byte`, `word`, `dword`, `qword`, `xmmword`, `ymmword` and `rel` cannot be labels.<!--VR-1198 front-->
- **Operands.** A register has its usual name (`rax`, `eax`, `ax`, `al`, `r8` to `r15` with `d`, `w` and `b`, `xmm0` to `xmm15`, `ymm0` to `ymm15`, and for `mov` alone `cr0`, `cr2`, `cr3`, `cr4` and the segment registers `cs` to `gs`);<!--VR-1199 front--> `ah`, `bh`, `ch` and `dh` are not supported.<!--VR-1200 front--> A number is an integer literal of §4.2 with an optional `-`.<!--VR-1201 front--> With an operand of 64 bits first it may have 64 bits without a sign: `0xffffffffffffffff` is -1.<!--VR-1202 front-->
- **Memory** is `[base + index*scale + disp]`, in any order and with any part left out: 64-bit registers, a scale of 1, 2, 4 or 8, and numbers added or subtracted that make 32 bits with a sign.<!--VR-1203 front--> `[rel name]` and `[rel name + 8]` are the memory at a name, addressed relative to the instruction;<!--VR-1204 front--> `lea` gives its address.<!--VR-1205 front--> `byte`, `word`, `dword`, `qword`, and for vectors `xmmword` (16 bytes) or `ymmword` (32), before the bracket says the size, and is needed where no register does.<!--VR-1206 front-->
- **Calls and jumps** go to a name, to a register or to an address in memory.<!--VR-1207 front--> `movabs rax, name` gives the address of a name as a number of 64 bits.<!--VR-1208 front-->
- **Instructions** are the integer instructions, the conditional ones by all their names, the atomic ones with `lock` before them, `rep movsb`, `movsd`, `movsq`, `stosb`, `stosd` and `stosq`, the scalar floats of SSE2, the vectors of SSE2 to AVX2 in both forms (`paddd xmm1, xmm2` and, with a `v` before the name, `vpaddd ymm1, ymm2, ymm3`), the instructions for AES, carry-less multiplication and SHA, and the privileged ones.<!--VR-1209 front--> Where one instruction has several encodings, the bytes are the ones that GNU `as` chooses, but that a jump forwards always has a distance of 32 bits.<!--VR-1210 front-->
- **`.code32`** says that what follows is for the 32-bit mode of the processor, in which a boot loader starts a kernel, and `.code64` goes back.<!--VR-1211 front--> The instructions that a kernel needs on the way to 64 bits are there: the integer ones and the privileged ones, without the 64-bit registers, `r8` to `r15`, `spl` to `dil`, SSE and `lock`.<!--VR-1212 front--> An address is made of 32-bit registers and may have a name, which is added: `[table + ecx*8 + 4]`.<!--VR-1213 front--> There is no `rel`.<!--VR-1214 front--> `mov eax, name` gives the address of the name.<!--VR-1215 front--> `jmp 8:name` goes to the name in the segment of code with that number, and so into 64-bit code.<!--VR-1216 front--> Names are addresses of 32 bits, so the program lies below 4 GB.<!--VR-1217 front-->
- **Sections.** `.text`, `.rodata`, `.data`, `.bss` and `.section name` say where what follows goes;<!--VR-1218 front--> a file starts in `.text`, and a section goes on when it is named again.<!--VR-1219 front--> An instruction in `.rodata`, `.data` or `.bss` is a diagnostic, and so is data in `.bss`, which holds zeros alone.<!--VR-1220 front-->
- **Data.** `.byte`, `.word`, `.long` and `.quad` take numbers of 8, 16, 32 and 64 bits, with or without a sign.<!--VR-1221 front--> `.quad` also takes a name, with a number added or not, for its address, and `.long` for an address below 4 GB.<!--VR-1222 front--> `.ascii` takes strings in double quotes with the escapes of §4.2, and `.asciz` puts a zero byte after each.<!--VR-1223 front--> `.zero n` is `n` zero bytes.<!--VR-1224 front--> `.align n` goes on at the next multiple of `n`, a power of two up to 4096: with `nop` in a section of code, with zeros elsewhere.<!--VR-1225 front-->
- **`.global name`** lets the rest of the program use a label of the file.<!--VR-1226 front--> A name that the file uses and does not define comes from the rest of the program.<!--VR-1227 front--> Every other label is seen in its file alone.<!--VR-1228 front-->
- A function of the file goes from its label to the next ordinary label of the section: that is its size in the executable.<!--VR-1229 front-->
- A mistake is a diagnostic with the file, the line and the column, at most one for most lines.<!--VR-1230 front-->

**The syntax on arm64.** Comments, lines, names, labels, the sections, `.global` and the directives for data are those of x86-64, with the same names and sizes: `.word` is 16 bits and `.align n` counts bytes, where the tools of Arm take 32 bits and a power of two.<!--VR-3319 front--> The instructions are written as Arm writes them, and what GNU `as` and `llvm-mc` read of them here has the same bytes there.<!--VR-3320 front-->

```
.global count_spaces
count_spaces: // (s *byte, n int) int
	mov x2, 0
.next:
	cbz x1, .done
	sub x1, x1, 1
	ldrb w3, [x0, x1]
	cmp w3, 32
	cinc x2, x2, eq
	b .next
.done:
	mov x0, x2
	adrp x1, total
	ldr x2, [x1, :lo12:total]
	add x2, x2, x0
	str x2, [x1, :lo12:total]
	ret

.data
	.align 8
total: .quad 0
```

- **Operands.** The integer registers are `x0` to `x30`, `xzr` and `sp`, with `fp` and `lr` for `x29` and `x30`, and `w0` to `w30`, `wzr` and `wsp` for their lower halves; those for floats are `b`, `h`, `s`, `d` and `q` with a number from 0 to 31.<!--VR-3321 front--> The same registers hold vectors: `v0.4s` is one with its arrangement (`16b`, `8h`, `4s`, `2d`, and `8b`, `4h`, `2s`, `1d` for the lower half), `v0.s[2]` one element, and `{v0.16b, v1.16b}` the table of a `tbl`, of one or two registers.<!--VR-3349 front--> A number may have a `#` in front, and `fmov` and `fcmp` take a float (`#1.5`).<!--VR-3322 front--> A shift or an extension stands behind the operand that it changes: `add x0, x1, x2, lsl #3`, `add x0, x1, w2, sxtw`.<!--VR-3323 front--> The names of the registers, of the conditions (`eq` to `al`), of the barriers (`ish`, `ishld`, `ishst`, `sy`) and of the shifts and extensions cannot be labels.<!--VR-3324 front-->
- **Memory** is `[x1]`, `[x1, #8]`, `[x1, x2]` with `lsl #3` behind the index or not, `[x1, w2, sxtw #3]` or `uxtw`, and with a base that changes `[x1, #8]!` (before) and `[x1], #8` (after).<!--VR-3325 front--> The instruction says the size: `ldrb`, `ldrh`, `ldr w0`, `ldr x0`.
- **The address of a name** needs two instructions: `adrp x0, name` gives the start of its page of 4 KB, and `:lo12:name` is the distance from there, as the number of an `add` or in an address (`[x0, :lo12:name + 8]`).<!--VR-3326 front--> `adr` and `ldr x0, name` go to a label of the same section that is near.<!--VR-3327 front-->
- **Jumps.** `b` and `bl` reach any name of the program within 128 MB. The conditional ones (`b.eq`, `cbz`, `tbz`) go to a label of the same section; one that does not reach it is a mistake, and nothing longer is written in its place.<!--VR-3328 front-->
- **Instructions** are those of the general registers, the scalar floats, the loads and stores of every size and of pairs, the exclusive ones with `ldar`, `stlr` and `dmb`, `svc`, and those on vectors: what every processor for arm64 has (§22.6 lists every form with its bytes).<!--VR-3329 front--> Those for AES, SHA-1, SHA-256 and the product without carries (`aese`, `sha256h`, `pmull` on `1d`) are for a processor that has them, which the program asks (§5.4).<!--VR-3350 front--> Each has 4 bytes and stands at a multiple of 4, and one that does not is a mistake: data in a section of code has an `.align 4` behind it.<!--VR-3330 front--> In a section of code `.align` puts zeros up to a multiple of 4 and `nop` from there on.<!--VR-3331 front--> There is no `.code32`.<!--VR-3332 front-->

**The syntax on RISC-V.** Comments, lines, names, labels, the sections, `.global` and the directives for data are those of x86-64, with the same names and sizes: `.word` is 16 bits and `.align n` counts bytes, where the tools of RISC-V take 32 bits and a power of two.<!--VR-3398 front--> The instructions have the names and the order of operands of the manual of RISC-V, and the addresses the brackets of the other two processors. What `llvm-mc` reads with the address in its own form, `8(a1)`, has the same bytes there.<!--VR-3399 front-->

```
.global count_spaces
count_spaces: // (s *byte, n int) int
	li a2, 0
	li a4, 32
.next:
	beqz a1, .done
	addi a1, a1, -1
	add a3, a0, a1
	lbu a3, [a3]
	bne a3, a4, .next
	addi a2, a2, 1
	j .next
.done:
	mv a0, a2
	ld a2, [rel total]
	add a2, a2, a0
	sd a2, [rel total], t0
	ret

.data
	.align 8
total: .quad 0
```

- **Operands.** The registers have the names that the calling convention gives them: `zero`, `ra`, `sp`, `gp`, `tp`, `t0` to `t6`, `s0` to `s11` with `fp` for `s0`, and `a0` to `a7`; those for floats are `ft0` to `ft11`, `fs0` to `fs11` and `fa0` to `fa7`. `x10` and `f10` are no registers. The names of the registers and `rel` cannot be labels.<!--VR-3400 front--> An instruction on floats may have a way to round as its last operand (`rne`, `rtz`, `rdn`, `rup`, `rmm`, `dyn`), and `fence` has two words of the letters `i`, `o`, `r` and `w`; these words are names everywhere else.
- **Memory** is `[a1]` or `[a1 + 8]`, with a distance from -2048 to 2047; no address has a second register. `[rel name + 8]` is the memory at a name, anywhere in the program: it is two instructions, the first of which puts a part of the address into a register. A load into an integer register uses that register; a store and a load of a float name one behind the address, `sd a0, [rel name], t0`.<!--VR-3401 front-->
- **Short forms.** `li` puts any number of 64 bits into a register, with one to eight instructions; `la a0, name + 8` puts an address there, with two. `mv`, `not`, `neg`, `seqz`, `sext.w`, `beqz`, `bgt`, `j`, `jr`, `ret`, `fmv.d` and the others of the manual are one instruction each, and `call name` and `tail name` are two and reach every name of the program.<!--VR-3402 front--> `call` changes `ra`, and `tail` changes `t1`.
- **Jumps.** The conditional ones reach 4 KB, and `j` and `jal` 1 MB; they go to a label of the same section. One that does not reach it is a mistake, and nothing longer is written in its place.<!--VR-3403 front-->
- **Instructions** are those of the base set of 64 bits and of its extensions M, A, F and D, which every system for RISC-V has: the general registers, multiplication and division, the atomic ones, the floats of 32 and 64 bits, `fence`, `ecall` and `ebreak` (§22.6 lists every form with its bytes).<!--VR-3404 front--> Each has 4 bytes, the short ones of 2 bytes are not there, and one that stands at no multiple of 4 is a mistake: data in a section of code has an `.align 4` behind it. In a section of code `.align` puts zeros up to a multiple of 4 and `nop` from there on. There is no `.code32`.
- **Object files** say that the program has no instructions of 2 bytes and passes floats in the registers for them (`rv64g`, `lp64d`). Their relocations are those of an address in two parts, without `R_RISCV_RELAX`: no linker makes the code shorter, so the distances that the assembler wrote stay true.<!--VR-3405 native-riscv64-->

### 14.4 The package `unsafe`
`Pointer` (any pointer converts to it and back, and it converts to and from `uintptr`), `Sizeof`, `Alignof` and `Offsetof`, which are constants of type `uintptr`, `Add(p, n)`, the pointer `n` bytes after `p` (before it for a negative `n` of any integer type), `String(p, n)`, the string of the `n` bytes at the `*byte` `p`, and `StringData(s)`, the `*byte` of the first byte of `s` (both as in Go: nothing is copied, nothing checks that the bytes are there, stay there and are not written to), `FuncAddr(f)`, the address of the function `f`, which has `//vare:export` or `//vare:extern`, as C takes it (a `Pointer`), and `Load(p)` and `Store(p, v)`.<!--VR-1231--> The compiler knows the package: nothing of it is written in Varemara.

`Load[T any](p *T) T` and `Store[T any](p *T, v T)` are for the registers of a device. Each is one read or one write of exactly the bytes of `T`, an integer or a pointer, at the place where it stands: no backend leaves one out, does it twice, joins two, or moves one over another.<!--VR-1232--> Ordinary reads and writes near them may move. They are not atomic operations and order nothing for another thread (§12.2): for that there is `sync/atomic`.<!--VR-1233--> `Load` may stand alone as a statement, for a register that is read for its effect.<!--VR-1234 front-->

An `error`, a `tag` and a `place` are each one pointer (§21), and only the package `runtime`, which makes them, converts between them and `unsafe.Pointer`.<!--VR-1235 front--> In every other package that conversion is a diagnostic: there is no way to make an error but `fail` (§9.2).<!--VR-1236 front-->

### 14.5 Checking against a C header (O24)
A package may say which C header declares what it uses: `//vare:include <sqlite3.h>` or `//vare:include "counter.h"` above its package clause, once per header.<!--VR-1237 front-->

- The build then writes a small C file for the package that includes the headers and holds one function for each `//vare:extern` function of the package.<!--VR-1238 front--> That function has the parameters and result that the Varemara declaration says and does nothing but call the real one, so the C compiler compares the two: a wrong number of arguments, a pointer of another type, a number that would lose bits and a `//vare:variadic n` with another n than the header has are errors of the build, shown as diagnostics at the declaration.<!--VR-1239 front--> Both backends call these functions.<!--VR-1240-->
  - A number that C takes or returns wider than the declaration is converted as C does it and is no mistake, and neither is a function or a constant that the header calls deprecated;<!--VR-1241 front--> one that could lose bits or its sign is.<!--VR-1242 front--> `*byte` fits every string of C, with `const` or without.<!--VR-1243 front--> A pointer to a number must point to that number in C;<!--VR-1244 front--> any other pointer (to a struct, to a pointer, `unsafe.Pointer`) fits every pointer, since C's types for them are not known here: the layout of a struct is not compared.<!--VR-1245 front-->
  - The header is read as `gnu11`, so that the headers of the system show what belongs to POSIX.<!--VR-1246 front--> `"name.h"` is looked for in the directory of the package.<!--VR-1247 front--> A header with a mistake is told at its directive.<!--VR-1248 front-->
- `//vare:extern NAME` above a package-level `var` without a value, in such a package, gives the variable the value of the C constant or macro `NAME` when the program starts.<!--VR-1249--> Its type is a number or a pointer, and a whole number that does not fit it is a mistake of the declaration.<!--VR-1250 front--> It cannot be assigned, and its address cannot be taken.<!--VR-1251 front-->
- For a package-level `//vare:union` definition in such a package, the C compiler checks the size and alignment of the corresponding type from the header. The directive uses a C typedef with the Varemara type's name by default. Write `//vare:union CName` for another typedef or `//vare:union union Tag` for a C union tag. Explicit C names need a package-level definition and an include. Union arguments and results cross the C interface by pointer under §14.1.<!--VR-3508 front-->
- A program that uses this needs a C compiler, as every program that uses C (§14.2).<!--VR-1252 front-->

### 14.6 A function of a module or of a library of the system
A program for WebAssembly reaches its host, and a program for Windows the system, through functions that somebody else has: the host gives a module its functions, each under the name of a module and its own, and Windows has them in libraries, each under the name of a file. `//vare:import <module> <name>` above a function without a body declares one:

```go
//vare:import kernel32.dll GetTickCount64
func tickCount64() uint64

//vare:import wasi_snapshot_preview1 random_get
func randomGet(p *byte, n int32) int32
```

- The directive is a mistake for every other target;<!--VR-3360 front--> the function stands in a file for the system (§23.2).
- It takes the module and the name, which is a name of C.<!--VR-3361 front--> For Windows the module is the name of the file of a library, in small letters and with `.dll`.<!--VR-3362 front-->
- The rules are those of `//vare:extern` (§14.1): parameters and one result that are numbers and pointers, no context, no `cant`, no `...`, no method, no type parameters. A function has one of the directives `//vare:extern`, `//vare:import` and `//vare:export`.<!--VR-3363 front--> `//vare:include` (§14.5) compares no such function with a header.

## 15. Tests

- A test is `func TestXxx(t *testing.T)` in a `_test.vare` file, where `Xxx` does not start with a small letter.<!--VR-1253 front--> A test file of the package itself is a file of the package: a test uses what is not exported too.<!--VR-1254 front--> A function with such a name and another signature is a diagnostic;<!--VR-1255 front--> a method, and a function of a file that is no test file, is no test.<!--VR-1256 front-->
- **Test files of another package** (O45, P66). In the directory of the package `x` a test file starts with `package x` or with `package x_test`, as in Go.<!--VR-1257 front--> The files with `package x_test` are a second package, the outer test package of the directory:<!--VR-1258 front-->
  ```go
  // stack_test.vare, beside stack.vare
  package stack_test

  import (
  	"example.org/kit/stack"
  	"example.org/kit/stackio" // it imports stack: allowed here, since nothing imports stack_test
  	"testing"
  )

  func TestPush(t *testing.T) { ... } // sees what stack exports, and no more
  ```
  - It exists only in the program of `varemara test`, with the import path of `x` and `_test` behind it, and the program has one copy of every package.<!--VR-1259 front-->
  - It is a package like any other: it imports `x` by its import path, sees what `x` exports and no more, and has no `//vare:nostep` unless its own files say so.<!--VR-1260 front--> So its functions are steps of a route, also when those of `x` are none (§12.3).<!--VR-1261-->
  - It may import a package that imports `x`, since nothing imports it.<!--VR-1262 front--> When `x` is a program, this is the one package that may import it, as in Go.<!--VR-1263 front-->
  - The test files with `package x` are a part of `x`, as before.<!--VR-1264 front--> One of them may export a name for the outer tests (Go's `export_test.go`);<!--VR-1265 front--> the name is there only in the program of the tests.<!--VR-1266 front-->
  - A directory with test files alone, some `package x` and some `package x_test`, is the package `x` with its outer tests.<!--VR-1267 front-->
  - The tests of `x` run first, then those of the outer package, each in the order of the source, and the benchmarks in the same way.<!--VR-1268--> This is Go's order. Two tests of the two packages may have one name;<!--VR-1269 front--> `-run` then runs both.<!--VR-1270 front-->
  - The report, the leak check and the ledger are those of one program: the ledger asks for the tags of `x`, and a test of either package marks them.<!--VR-1271-->
  - A file that is no test file with `package x_test` is a diagnostic, `package x_test; expected package x`;<!--VR-1272 front--> a test file with a third name is one too, `package y_test; expected package x or x_test`;<!--VR-1273 front--> and so is an import, in a program of tests with an outer test package, of a real package with the import path of that package: `package <path>_test is the outer test package of <path> in this program`.<!--VR-1274 front-->
- `varemara test [flags] [-run text] [-skip names] [-v] [-mem-history N] [-no-leak-check] [-no-ledger] [dir]` builds a program of the package in `dir` with its test files and runs it.<!--VR-1275 front--> The compiler writes the package `main` of that program: its function `main` gives the tests to `testing.Main`, in the order of the source, by the name of the file and then by the place in it.<!--VR-1276 front--> A package `main` is tested like any other;<!--VR-1277 front--> its own function `main` is then a function that nothing calls.<!--VR-1278 front--> The flags are those of a build (§16.1);<!--VR-1279 front--> `-run text` runs the tests that have the text in their name, and `-v` reports every test.<!--VR-1280 front--> `-skip names` leaves out the tests whose name is one of the list, which has commas between the names; as with `-run`, the list of the tags without a test and the comparison with `cant.lock` are left out then, and `-evidence` does not go with it.<!--VR-3382 front--> The program runs in `dir`, as a test of Go does, so that a test opens the files that stand beside it with a relative path, `testdata/e.txt`.<!--VR-1281-->
- **The report** is that of `go test`.<!--VR-1282--> A test that fails is a line `--- FAIL: TestX (0.00s)` and below it, indented, what the test said with `Errorf` and `Logf`, each with the file and the line of that call in front: `    stack_test.vare:27: Pop() = 1, want 2`.<!--VR-1283--> With `-v` every test is reported, with `=== RUN   TestX` when it starts and `--- PASS: TestX (0.00s)` when it passed.<!--VR-1284--> The last lines are `PASS` and `ok` with the import path of the package, or `FAIL` twice.<!--VR-1285--> Until the library has a clock the time is always `0.00s`.<!--VR-1286--> The exit code is 0 when every test passed and 1 when one failed.<!--VR-1287--> A panic in a test ends the run as it ends any program, with the exit code 2.<!--VR-1288--> `print` and `println` of a test go where they go in any program.<!--VR-1289-->
- `*testing.T` has `Errorf`, `Error`, `Fatalf`, `Fatal`, `Logf`, `Log`, `Fail`, `FailNow`, `Failed`, `Name` and `Run`.<!--VR-1290--> Their lines are written by the package `fmt`, as in Go: `Errorf` and `Logf` as `fmt.Appendf` writes the format, `Error` and `Log` as `fmt.Appendln` writes the values (an error is its message, §17).<!--VR-1291--> `testing` does not import `fmt`, so that every package that `fmt` imports can be tested with files of its own: the function `main` that the compiler writes calls `testing.SetFormat(fmt.Appendf, fmt.Appendln)` before `testing.Main`. A library without `fmt` keeps the small formatter of `testing`, with the verbs `%s`, `%d`, `%v`, `%q`, `%t`, `%x` (and `%#x`), `%p` and `%f`.<!--VR-1292--> An error that is shown stays with the variable that holds it.<!--VR-1293-->
- **`Fatalf`, `Fatal` and `FailNow` end the test at once.** The function of the test does not go on, and no function between it and the call does.<!--VR-1294--> Their deferred calls do not run and the errors that their variables hold are not freed: the test is given up where it stands (`runtime.JumpSave` and `runtime.Jump`, which are `setjmp` and `longjmp` on the layer of the C library).<!--VR-1295--> The tests after it run.<!--VR-1296-->
- `t.Run(name, f)` runs `f` as a test of its own, `TestX/name` (a space in the name is written `_`), and reports whether it passed.<!--VR-1297--> Its report stands below that of `t`, indented once more.<!--VR-1298--> When it fails `t` has failed;<!--VR-1299--> a `Fatalf` in it ends it, and `t` goes on.<!--VR-1300-->
- **Each test in a program of its own.** For WebAssembly (§23.1) `varemara test` asks the program for the names of its tests and starts it once for each of them, since a test that ends at once goes back to where it was started, and a module cannot jump out of a function. The command puts the report together: it has the bytes of the report above, and the ledger holds what every run marked.<!--VR-3384 c--> `Fatalf`, `Fatal` and `FailNow` end the run of their test with the exit code 3, also in a function that `t.Run` started: the test above it has failed, and does not go on.<!--VR-3385 c--> A variable that one test set is not there for the next, and `-bench`, `-fuzz`, `-cover`, `-evidence` and the two profiles are refused with `NotAlone`.<!--VR-3386 c--> The module may open files in the module of the package, in the directory for temporary files, in the library and in `/usr/share/zoneinfo`.
- **Several packages.** `varemara test dir/...` tests every package in `dir` and below it, as many at a time as the machine has processors, and reports them in the order of their directories, as `go test` does: the line `ok` for a package that passes (all of its output with `-v`), everything that it printed for one that fails, a line `FAIL` after the diagnostics of one that cannot be built, and `?   	path	[no test files]` for one without tests, which is not built.<!--VR-1301 front--> A directory whose name starts with a dot or an underscore, one with the name `testdata`, and one with a `vare.mod` of its own are left out with what is below them.<!--VR-1302 front--> The exit code is 1 when a package failed.<!--VR-1303 front-->
- **The library is tested the same way.** The tree that the standard library is written in is the module `std` (`std/vare.mod`).<!--VR-1304 front--> `varemara test std/testing` tests the package that programs import as `testing`, and builds the program with the library of that tree, not with the one inside the compiler.<!--VR-1305 front--> A test file of a package that `testing` itself imports (`runtime`, `mem`) cannot import `testing` in the package itself, and no test file of a package can import there a package that imports it (a test of `strconv` cannot import `fmt`): each is a cycle, as Go's tests in the package have it.<!--VR-1306 front--> A test file of the outer test package, `package x_test`, can do both.<!--VR-1307 front-->
- **Leaks.** Every test runs with memory of its own: a tracking allocator over the heap as `context.allocator`, which remembers the route of every block, and a new arena as `context.temp`.<!--VR-1308--> When the test has ended the arena is destroyed, and every block of the allocator that is still in use fails the test, with the route that allocated it from the function of the test on: `leak: 48 bytes, TestStep->World.Step->Orc.die->Loot.drop`.<!--VR-1309--> The blocks of one route are one line: `leak: 96 bytes in 2 blocks, ...`.<!--VR-1310--> An error is a block too (§9.6).<!--VR-1311--> A free of an address that is no block in use, a second free or an address that never was one, fails the test with the route of the free: `bad free: TestClose->Stack.Close`.<!--VR-1312--> A test may start threads, which share its allocator: the tracking allocator of a test is guarded (§11.4).<!--VR-1313--> The methods of `T` are for the thread that runs the test.<!--VR-1314-->
  - The cases of `t.Run` run with the memory of their test: what a case leaves is a leak of the test.<!--VR-1315-->
  - A test that ended at once (`Fatalf`) is not looked at: what it held where it stood is not its mistake.<!--VR-1316-->
  - What a test leaked is not counted again for the tests after it, and it is not given back either: a variable of the package may still point to it.<!--VR-1317--> What it took from `context.temp` is gone when it ends.<!--VR-1318-->
  - The memory that the program takes before the tests run, for the variables of its packages, is no memory of a test.<!--VR-1319-->
  - `varemara test -mem-history N` adds the history and locations of §27.1–2.<!--VR-1320 front--> The default report above stays the same.<!--VR-1321 front-->
  - `varemara test -no-leak-check` runs the tests with the memory of the program, the heap, as `main` would: a package that keeps memory from one test to the next on purpose needs it.<!--VR-1322 front-->
- **Route coverage** (§28) measures which paths a test exercised and checked. It is an additional command. Ordinary tests retain the following ledger and lock rules.<!--no rule-->
- **Every tag has a test.** While the tests run, a `HasRoute` or a route as a `case` of `switch err` that was true marks the tag of that error, when the route asked for says how the error came: it has more than one step (`Pay->Account.Deposit.Negative`), or the error has only one step for the test that reads it (`Account.Withdraw.NotEnough`, when the test called `Withdraw` itself).<!--VR-1323--> A comparison of the tag (`err.Tag == Queue.Pop.Empty`), a tag as a case, and a route of one step for an error that came a longer way mark nothing: they say what failed and not how.<!--VR-1324--> When every test has passed, `varemara test` lists the tags of the package that were never marked, sorted, and fails:<!--VR-1325-->
  ```
  untested tags:
      Account.Withdraw.Closed
  FAIL
  FAIL	example.com/bank/account
  ```
  - The tags asked for are those of the `cant` lists (and of the `grows` lists, below) of the package under test, in the files that are no test files: of its functions, its methods, its generic functions and its function literals (`Each.func1.Zero`).<!--VR-1326--> The tag of a method of an interface is not one of them;<!--VR-1327--> the tags of the methods behind the interface are.<!--VR-1328--> The tags of other packages are asked for when those are tested.
  - The list is written only when all the tests ran and passed: not with `-run` or `-skip`, and not while a test fails, which is repaired first.<!--VR-1329--> `-no-ledger` turns it off.<!--VR-1330 front-->
- **The lock (O48, §26.10).** When the directory of the package has a file `cant.lock`, `varemara test` compares it with the program where it checks the ledger: when every test has passed, not with `-run`, and not while a test fails.<!--VR-1331 front--> The file holds the tree of `varemara cant` (§16.1) of each function that was locked;<!--VR-1332 front--> a tree that differs is written as `varemara cant -check` writes it, with the lines of the file behind `- ` and those of the program behind `+ `, then `FAIL` and the line `FAIL` with the import path, and the exit code is 1.<!--VR-1333 front--> The tree is that of the package without its test files, with what it imports.<!--VR-1334 front--> `-no-lock` turns it off.<!--VR-1335 front--> A package without the file is not looked at.<!--VR-1336 front-->
- **Every outcome has a test.** The same holds for the tags of the `grows` lists of the package (§10): they are in the list of the ledger, and `untested tags:` names the ones that no test asked a tree for.<!--VR-1337--> An outcome is marked when a test asks with a route that ends with its tag and names the function before it, `Orc.hurt.Damaged` or `World.Step->Orc.think->Orc.hurt.Damaged`, and a leaf with that tag is along the route: by `Tree.HasRoute` and `Leaf.HasRoute` that are true, by `Find` and `Only` for the leaves that they give, and by `Ends` for a route that ends with one of the ends given.<!--VR-1338-->
  - What marks nothing says that something happened and not how: the tag alone (`HasRoute(route("Damaged"))`, `Tagged`, `TagCounts`), a route that does not end with the tag (`Only(World.Step->Orc.think)`), a route that no leaf is along, and the text of a route that the test compares itself (`leaf.Route() == ...`, `Routes()`): a test that compares texts also asks the tree.<!--VR-1339-->
  - A tree that was read from a recording is asked like any other: its leaves have the names of their tags, and an outcome of the package with that name at that function is marked (§10.3).<!--VR-1340-->
- **Benchmarks (P37).** `func BenchmarkX(b *testing.B)` runs its loop `b.N` times, as in Go;<!--VR-1341--> `testing.B` has `N`, `ResetTimer`, `StopTimer`, `StartTimer`, `SetBytes`, `ReportAllocs` and `Run`.<!--VR-1342--> `varemara test -bench <regexp>` runs the benchmarks that match, after the tests, and prints Go's lines (`BenchmarkIndexByte/64-8  1000000  12.3 ns/op  5203 MB/s`), so that Go's tools read them.<!--VR-1343 front--> Benchmarks are measured through C with `-release`, unless a backend is named.<!--VR-1344 front-->
  - The function stands in a `_test.vare` file, as a test does, and one with such a name and another signature is a diagnostic.<!--VR-1345 front--> `*testing.B` has the methods of `T` too that say something about the run: `Errorf`, `Fatalf`, `Logf`, `Name` and the others.<!--VR-1346-->
  - The expression is matched as Go matches it: a name is divided at each `/`, and the expression too, so `IndexByte/^64$` runs one case.<!--VR-1347--> Nothing is printed when nothing matches, and benchmarks do not run when a test has failed.<!--VR-1348--> With `dir/...` the packages are measured one after the other.<!--VR-1349 front-->
  - `-benchtime 2s` is how long each one runs at least, one second when it is left out, and `-benchtime 100x` how many turns it has.<!--VR-1350-->
  - A benchmark has the heap as `context.allocator`, and a new arena as `context.temp` for each run.<!--VR-1351--> Nobody looks for what it leaks.<!--VR-1352--> `ReportAllocs` counts what it takes from the heap, `B/op` and `allocs/op`;<!--VR-1353--> what comes from an arena, `context.temp` included, is not counted.<!--VR-1354-->
  - A C compiler leaves out what nobody reads. A benchmark gives what it worked out to `unsafe.Store(&sink, x)` (§14.4), which stays.<!--no rule-->

## 16. The compiler

### 16.1 Commands
| | |
|---|---|
| `varemara build [-o file] [dir]` | builds a program <!--VR-1355 front--> |
| `varemara transpile -o <directory> [flags] [dir]` | Write the independent C project of §16.8 without building the target binary <!--VR-3479 front--> |
| `varemara run [dir] [-- args]` | builds and runs; what follows `--` are the arguments of the program, and its exit code is the exit code of the command <!--VR-1356 front--> |
| `varemara test [-run text] [-skip names] [-v] [-mem-history N] [-no-leak-check] [-no-ledger] [-no-lock] [dir \| dir/...]` | builds the program of the tests of a package and runs it (§15); its exit code is the exit code of the command. `dir/...` tests every package in the directory and below it. A package with a `cant.lock` has it compared when every test has passed (§15, §26.10) <!--VR-1357 front--> |
| `varemara routes [flags] [dir \| dir/...]` | run tests and compare possible, executed and asserted error and outcome tags and routes (§28). Text, JSON and interactive HTML, with optional thresholds and comparison against a saved report <!--VR-1358 front--> |
| `varemara cant [-routes [-limit n]] [-backend native\|c] [dir] <Func>` | draws what a function can't do: its tags, and the functions that it passes an error on from with theirs, as a tree in destiny's drawing; with `-routes`, every route from the function to a tag, one a line <!--VR-1359 front--> |
| `varemara cant -lock [dir] <Func>`, `-lock -all [dir]`, `-check [dir]` | `-lock` writes the tree of a function into the file `cant.lock` of `dir` (the part of that function is added or written again; the other parts stay byte for byte), and `-lock -all` every part of the file again; `-check` compares the file with the program and ends with 1 when a line was printed (§26.10). The tree is the one that `cant` draws, each function once, so the file is as long as the call graph and has no `-limit`; `-lock` with `-check`, `-lock` or `-check` with `-routes`, and `-all` without `-lock` are usage errors <!--VR-1360 front--> |
| `varemara grows [-routes [-limit n]] [-backend native\|c] [dir] <Func>` | the same for outcomes: what grows below a function, by any call, and with `-routes` every route from the function to an outcome, not more than `-limit` of them <!--VR-1361 front--> |
| `varemara destiny [flags] FILE... [ROUTE]` | prints what is in a recording that `Tree.Dump` wrote (§10.3), plain or packed with gzip: its leaves, how often each route (`-counts`), each tag (`-tags`) or each value of the metadata (`-by KEY`) grew, what came of a route (`-from`) and what never grew (`-never`), of the whole or of a part of it; `-h` lists the flags <!--VR-1362 front--> |
| `varemara version` | the version, and the backends that the compiler has <!--VR-1363 front--> |
| `varemara version -targets` | a line for each target of §23.1: what builds it on this machine, or what is missing for it <!--VR-3293 front--> |
| `varemara version -v` | also what built the compiler: its commit, the Go toolchain, and the hashes of the compiler and of the library inside it (§22.12) <!--VR-1364 front--> |
| `varemara cover [-uncovered] [-func] <file>...` | reads the coverage that programs wrote, and prints the shares or what is not covered (§22.3) <!--VR-1365 front--> |
| `varemara stack [flags] [dir]` | the most stack that each entry of the program can use (§22.9) <!--VR-1366 front--> |
| `varemara manifest check <file>` | builds again what a manifest describes and says what differs (§22.12) <!--VR-1367 front--> |
| `varemara fmt [-l] [-d] [path ...]` | writes source files in the one way (§25.1). Every tool of this table that is a program of `tools/` (`fmt`, `vet`, `doc`, `prof`, `coverage`, `get`, `mod`, `lsp`, `play`) is recorded when the variable `VAREMARA_RECORD` in its environment names a file (§25) <!--VR-1368 front--> |
| `varemara vet [-checks a,b] [-target <os>/<cpu>] [-tags a,b] [dir \| dir/...]` | finds what compiles and is probably wrong (§25.2), in the files of a build for the target and the tags <!--VR-1369 front--> |
| `varemara doc [-all] [-target <os>/<cpu>] [-tags a,b] [-html dir] <name>` | the documentation of a package or a name, with what a function can't do (§25.3), from the files of a build for the target and the tags <!--VR-1370 front--> |
| `varemara prof <file>` | reads a profile (§25.6) <!--VR-1371 front--> |
| `varemara get <path>[@version]`, `varemara mod download\|tidy\|verify\|vendor` | the modules that a program needs (§25.7) <!--VR-1372 front--> |
| `varemara lsp` | the language server, for an editor (§25.8) <!--VR-1373 front--> |
| `varemara play [-addr host:port]` | the playground, on this machine (§25.9) <!--VR-1374 front--> |

`varemara run` builds the program in a directory of its own among the temporary files and removes it when the program has ended, and also when a `SIGINT`, a `SIGTERM` or a `SIGHUP` ends the program or the build before (§22.14).<!--VR-3183 front--> `varemara test`, `varemara test -fuzz` until its tool runs, `varemara destiny`, and a `varemara build` that is not native or is checked do the same with what each of them and its build write there.<!--VR-3190 front--> The tools (§25) remove theirs at such a signal too, `routes` the one for the evidence, and `mod` and `get` the ones in which they make a module or `vendor` whole; the tool then ends with 128 and the number of the signal as its exit code.<!--VR-3201 front-->

Flags of `build`, `run` and `test`. Section 16.8 defines the subset used to export C projects.

| | |
|---|---|
| `-target <os>/<cpu>` | a target of §23.1: `linux/amd64`, `freestanding/amd64` and the like; the machine of the compiler when left out <!--VR-1375 front--> |
| `-lib static\|shared` | select a library with a C header for `build` and, from M68, `transpile` (§23.3) <!--VR-3316 front--> |
| `-entry <name>`, `-base <address>` | with `-target freestanding/...` and the native backend: write an executable that starts at that symbol and lies at that address, a multiple of 4096 (§13.1) <!--VR-1376 native--> |
| `-backend native\|c` | the backend. Without the flag it is the native backend when it knows the target, and C otherwise; `-release`, `-cc`, `-strict-c` and the sanitizers alone choose C. `-release`, `-strict-c` and the sanitizers are refused with `-backend native`, and `-cc` then names the compiler of the C that the program uses <!--VR-1377 front--> |
| `-release` | through C with the C compiler's optimizer (`build` and `run`, also the exported build recipe from M68) <!--VR-1378 c--> |
| `-j N` | Bound concurrent C compilations in `build`, `run` and `test` to a positive integer N (§16.8) <!--VR-3480 front--> |
| `-lto` | Request link-time optimization with `-release` on supported C toolchains (§16.8) <!--VR-3481 front--> |
| `-cc gcc\|clang` | the C compiler, when one is needed <!--VR-1379 front--> |
| `-sysroot <dir>` | the directory with the headers and the libraries of the target, for a build through C for another machine (§23.1) <!--VR-3302 front--> |
| `-exec "<command>"` | `run` and `test`: start the program through this command, which gets the path of the program and its arguments behind its words (§23.1) <!--VR-3303 front--> |
| `-sanitize` | through C with the address and undefined-behaviour sanitizers <!--VR-1380 c--> |
| `-sanitize-threads` | through C with the thread sanitizer, which reports two threads that use the same memory without a lock (§12); not together with `-sanitize`, since a C compiler builds a program with the one or with the other <!--VR-1381 c--> |
| `-keep <dir>` | keep what a backend wrote: the C, or the bytes of the sections of a native program and a list of its symbols with their addresses <!--VR-1382 front--> |
| `-no-bounds-check` | §11.5 <!--VR-1383--> |
| `-no-cache` | bypass cache reads and writes for native programs and C objects (§§16.2, 16.8) <!--VR-1384 front--> |
| `-cache local` | keep that cache in the directory `.vare-cache` beside `vare.mod`, not in the cache directory of the user <!--VR-1385 front--> |
| `-no-fate` | §10.4 (`build` and `run`) <!--VR-1386--> |
| `-timings` | after a build without a mistake, the time of each stage (§16.2), on the standard error output <!--VR-1387 front--> |
| `-cpu <features>` | what the program may assume of the processor: a list such as `avx2,bmi2`, or `native` (§5.4) <!--VR-1388--> |
| `-no-simd` | every vector operation as a loop (§5.4) <!--VR-1389--> |
| `-strict-c` | through C, which keeps the rules of strict C (§22.11); refused with `-backend native` and with `-cpu` <!--VR-1400 front--> |
| `-run <text>` | `test` only: the tests that have the text in their name (§15) <!--VR-1390 front--> |
| `-skip <names>` | `test` only: not the tests with these names, which have commas between them (§15) <!--VR-3383 front--> |
| `-v` | says first, on the standard error output, which backend builds the program: `backend: native`. With `test` every test is reported too, not only the ones that fail <!--VR-1391 front--> |
| `-mem-history N` | `test` only. Keep the last N releases per test with routes and source positions (§27.1–2). N is a decimal integer from 0 to 2147483647; the default is 0, which is off; a positive N is a mistake with `-no-leak-check` <!--VR-1392 front--> |
| `-no-leak-check` | `test` only: the tests run without looking for memory that they leak (§15) <!--VR-1393 front--> |
| `-no-ledger` | `test` only: no list of the tags without a test (§15) <!--VR-1394 front--> |
| `-no-lock` | `test` only: `cant.lock` is not compared (§15, §26.10) <!--VR-1395 front--> |
| `-bench <regexp>` | `test` only: the benchmarks to run (§15) <!--VR-1396 front--> |
| `-benchtime <time>\|<n>x` | with `-bench`: how long each benchmark runs at least, or how many times (§15) <!--VR-1397 front--> |
| `-cover`, `-covermode statement\|decision\|mcdc`, `-coverprofile <file>` | count what runs: statements, decisions, or conditions by MC/DC (§22.3) <!--VR-1398 front--> |
| `-checked` | the checked mode: no change for speed, only documented shapes of code, and a validator that compares what was written with the lowered form (§22.4); refused with `-cpu` and with `-debug` <!--VR-1399 front--> |
| `-validator <file>` | with `-checked`: the validator to start, in place of the `varecheck` beside the compiler <!--VR-3176 front--> |
| `-profile safety` | check the rules of the safety profile (§22.8) <!--VR-1401 front--> |
| `-stack-limit <bytes>` | `build` and `run`: fail when an entry of the program can use more stack (§22.9) <!--VR-1402 front--> |
| `-flow <file>` | `build` only: write the calls and the loops of the program for a tool that works out times (§22.9) <!--VR-1403 front--> |
| `-manifest <file>` | write every input of the build with its hash, the flags and the outputs (§22.12) <!--VR-1404 front--> |
| `-lib static\|shared` | build a library with a header of C, not a program (§23.3) <!--VR-1405 front--> |
| `-ndk <dir>`, `-android-api <level>`, `-min-os <version>`, `-sysroot <dir>` | for a target on another system (§23.1) <!--VR-1406 front--> |
| `-tags a,b` | the user's words for the lines `//vare:build` (§24.4) <!--VR-1407 front--> |
| `-fuzz <regexp>`, `-fuzztime <time>`, `-fuzzseed <n>` | `test` only: run a fuzz function with new inputs, for a time (`10s`, the default) or a number of inputs (`1000x`), with the numbers of a seed (§25.4) <!--VR-1408 front--> |
| `-cpuprofile <file>`, `-memprofile <file>` | `test` only: write a profile (§25.6) <!--VR-1409 front--> |
| `-debug`, `-no-debug` | with or without what a debugger needs (§25.5) <!--VR-1410 front--> |

**The variables of the environment.** The compiler, its tools and the programs that it builds read these variables of the environment, besides the ones that a package of the library says it reads (`os`, `net/http` and the like), and no others.<!--VR-3260 front--> None of them changes the bytes of a build but `CC` and `PATH`, which choose the C compiler, an input of it (§22.12).<!--VR-3261-->

| | Who reads it | |
|---|---|---|
| `CC` | the compiler | the C compiler, when `-cc` does not name one <!--VR-3262 front--> |
| `PATH` | the compiler | where the C compiler is looked for <!--no rule--> |
| `XDG_CACHE_HOME`, `HOME` | the compiler | the cache directory of the user, with the programs of earlier builds (§16.2), the tools and the modules (§25.7) <!--no rule--> |
| `TMPDIR` | the compiler | where it makes its work directory, `/tmp` without it <!--no rule--> |
| `GOMAXPROCS`, `GOGC`, `GOMEMLIMIT`, `GODEBUG`, `GOTRACEBACK` | the compiler | the runtime of Go, which the compiler is written in: how many processors and how much memory it uses <!--no rule--> |
| `VAREMARA_C_JOBS`, `VAREMARA_C_MEMORY_MB` | the compiler | upper bounds on concurrent C jobs and their planning budget in MiB (§16.8). Allow 512 MiB per job, or 1,024 with LTO. At least one job runs. <!--no rule--> |
| `VAREMARA_SYSROOT_ARM64`, `VAREMARA_SYSROOT_RISCV64` | the compiler | the directory with the headers and the libraries of `linux/arm64` and of `linux/riscv64`, for a build without `-sysroot` (§23.1) <!--no rule--> |
| `ANDROID_NDK_HOME`, `ANDROID_HOME` | the compiler | where Android's NDK is, for a build without `-ndk`, and Android's SDK, which has the NDKs and `adb` (§23.1) <!--no rule--> |
| `ANDROID_SERIAL` | the compiler | the device of `adb` that `run` and `test` start a program for Android on, when it is not the first one that fits (§23.5) <!--no rule--> |
| `VAREMARA`, `VAREMARA_STD` | the tools | the file of the compiler that started the tool, and the directory with the sources of its library; the compiler sets them for every tool and for the programs of `varemara test`; on a device of Android there is no `VAREMARA`, since the compiler does not run there <!--no rule--> |
| `VAREMARA_RECORD` | the tools | the file that the recording of a tool goes to (§25) <!--no rule--> |
| `VAREMARA_MOD_TEST_ROOT` | the tool `mod` | for the tests of the compiler: the directory with the repositories (§25.7) <!--no rule--> |
| `VAREMARA_FUZZ_WORKER` | a program of tests | set by `test -fuzz` for the processes that it starts (§25.4) <!--no rule--> |
| `VAREMARA_EMULATOR` | a program for another system or processor | set by `run` and `test` when an emulator starts the program: its name, as in `qemu-aarch64-static` or `wine` (§23.5) <!--no rule--> |
| `VAREMARA_WASI_DIRS` | the script that runs a WASI module in `node` | `run` and `test` give the script the extra directories that the module may use, separated by `:`. The module does not get the variable (§23.5) <!--no rule--> |
| `VAREMARA_COVER_FILE` | a program built with `-cover` | the file that its profile goes to (§22.3) <!--no rule--> |
| `VAREMARA_TEST_STOP`, `VAREMARA_TEST_GO` | the compiler | for compiler tests, the build can wait during `listed` (after it lists the package files and before it reads them), `lowered` or `written` (when the program has its temporary name). A `run` reaches `running` after the compiler has started the program. The phase waits until the file that the second variable names is there. A file with `.waiting` behind that name marks that the phase was reached (§22.14) <!--VR-3282 front--> |
| `VAREMARA_ADB_DIR`, `VAREMARA_ADB_FILES`, `VAREMARA_ADB_FD3` | the script of the compiler that starts a program for Android | the directory that the program runs in, the files that it writes, and whether it writes into its descriptor 3; `run` and `test` set them (§23.5) <!--no rule--> |
| `VAREMARA_PRINT_FD` | every program | for the tests of the compiler: `print` writes to the standard output (§4.4) <!--no rule--> |
| `VAREMARA_SIMULATOR_DIR` | the iOS test program | the absolute package directory that the simulator runner passes through `SIMCTL_CHILD_` so relative fixtures resolve as on the host <!--no rule--> |
| `VAREMARA_TEST_STACK` | every hosted program | for the tests of the compiler: the program writes a pattern over that many bytes of its stack before `main` runs, and at its end the line `stack: <n> bytes` to the standard error output: how far down something else was written, counted from where `varemara stack` counts (§22.9), in the thread that ran `main` <!--VR-3246--> |

The programs that the compiler and the tools start (the C compiler, `git`) get the environment that the compiler has, and read what their own manuals say: gcc and clang look for headers and libraries in the directories of `CPATH`, `C_INCLUDE_PATH` and `LIBRARY_PATH` too, so for a build through C these belong to the C compiler, which is an input (§22.12).

**`varemara destiny`.** The command is a program in Varemara, the package `destiny/cmd/destiny` of the library inside the compiler, ported from the command of `rm4n0s/destiny`.<!--VR-1411 front--> The first call builds it, natively where the native backend knows the machine, and the cache of the user (§16.2) keeps it;<!--VR-1412 front--> a compiler with another library builds its own.<!--VR-1413 front--> Where there is no cache, or it cannot be written, every call builds it.<!--VR-1414 front--> Every argument is the program's, so the flags of a build do not exist here, and so are the three streams;<!--VR-1415 front--> its exit code is the exit code of the command: 1 when it could not do what it was asked, such as reading a file to its end.<!--VR-1416 front-->

```
$ varemara run examples/outcomes -- game.destiny
$ varemara destiny -tags game.destiny
       8  Struck
       2  Damaged
       2  Died
       2  Rested
       2  Stepped
       1  Completed
       1  Escaped
       1  Missed
       1  Opened
$ varemara destiny -by orc game.destiny Died
       1  Grok
       1  Zug
```

**`varemara cant`.** The function is named as a route names it (§8.6): `Copy`, `UserService.CreateUser`, `create.func1`.<!--VR-1417 front--> The program is the package in `dir`, the current directory when left out, with everything that it imports;<!--VR-1418 front--> it must have no mistake.<!--VR-1419 front--> When several packages have a function with the name, the one of the package in `dir` is meant;<!--VR-1420 front--> another is named with its package in front, `ledger.Open` or `example.com/bank/ledger.Open`.<!--VR-1421 front-->

```
$ varemara cant Copy
Copy
└── Reader.Read
    ├── File.Read
    │   ├── [EOF]
    │   └── [ReadFailed]
    ├── Buffer.Read
    │   └── [EOF]
    └── Zeros.Read
        └── [Tired]
$ varemara cant -routes Copy
Copy->File.Read.EOF
Copy->File.Read.ReadFailed
Copy->Buffer.Read.EOF
Copy->Zeros.Read.Tired
```

- Below a function stand its own tags, in brackets and in the order of its `cant` list, and then every function that it **passes an error on from**, in the order of the source and each once: a call under `try`; the call of `fail f()`; a call whose error is put in a variable that reaches `fail e`, or that the function returns as a result of the type `error` (directly, through other variables, or as a result with a name); and a call that is itself what `return` gives back.<!--VR-1422 front--> An error that the function handles, throws away or answers with a failure of its own is not passed on, and the function that made it does not stand in the tree.<!--VR-1423 front-->
- A call through an interface is a line with the method of the interface, `Reader.Read`, and below it every method of the program that may run (§8.6).<!--VR-1424 front--> Behind a method that can fail, one that cannot (§6) is left out, unless it returns an error that it passes on: there is nothing that it cannot do.<!--VR-1425 front--> A call of a function value is a line with its type, `func(int) int cant`, and below it every function that is a value of that type somewhere.<!--VR-1426 front--> Neither line is a step of a route: `-routes` leaves them out.<!--VR-1427 front-->
- `-backend` changes nothing: the tree is drawn from the checked program, before any backend.<!--VR-1428 front--> The flag is accepted so that the flags of a build can be given to every command.
- A function of a package with `//vare:nostep` (§12.3) has `(no step)` after its name: it is drawn, since an error passes through it, and it stands in no route of `-routes`.<!--VR-1429 front--> `varemara cant` is not asked for such a function.<!--VR-1430 front-->
- What a `resume` block passes on stands under a line `resume`: the error leaves through the function, with the route of the place (§8.4).<!--VR-1431 front--> `-routes` leaves it out: that route starts where the place was made.<!--VR-1432 front-->
- A function that is already on the way from the root is drawn once more, with `(recursive)`, and not again below;<!--VR-1433 front--> `-routes` gives the routes without the repeat, and a route that the program gets may have the steps of the circle any number of times.<!--VR-1434 front-->
- **A function is drawn in full once**, as for `varemara grows` (below): a function that passes errors on from other functions, and that was drawn before in another place of the tree, is drawn once more as its name with `(drawn above)`, and not again below.<!--VR-1435 front--> A call graph is dense, and the ways from the root double with each layer of functions that call both functions of the next. A function whose tree is its own tags alone is drawn where it stands, as often as it is called.<!--VR-1436 front-->
- **`-routes` lists at most `-limit` routes, 10000 when `-limit` is left out**, and more are an error with nothing printed, `CantTooManyRoutes`, which says to name a function lower down, to draw the tree instead, or to raise `-limit`;<!--VR-1437 front--> the search is bounded as for `varemara grows`, and ends with `CantSearchTooLong`.<!--VR-1438 front-->
- The tree is read from the source alone: it shows what can be passed on, and has a line too many where the compiler cannot know (a function value that never arrives, a variable that held another error when it left).<!--VR-1439 front-->

**`varemara grows`.** The same for outcomes (§10): what grows below a function.<!--VR-1440 front--> The function and the program are named as for `varemara cant`.<!--VR-1441 front-->

```
$ varemara grows World.Step
World.Step
├── Player.act
│   ├── [Bumped]
│   ├── [Escaped]
│   └── Player.strike
│       ├── [Missed]
│       └── Orc.hurt
│           ├── [Damaged]
│           ├── [Died]
│           └── Quest.onKill
│               ├── [Completed]
│               └── Door.onQuestCompleted
│                   └── [Opened]
└── Orc.think
    └── Orc.run (branch: any name)
        ├── [Struck]
        ├── [Stepped]
        ├── [Rested]
        └── Orc.run (recursive)
$ varemara grows -routes Orc.hurt
Orc.hurt.Damaged
Orc.hurt.Died
Orc.hurt->Quest.onKill.Completed
Orc.hurt->Quest.onKill->Door.onQuestCompleted.Opened
```

- Below a function stand its own outcomes, in brackets and in the order of its `grows` list, and then every function that may stand **directly below it in a route**, by any call, when something grows there or further down: first the ones that its body names (a call, a function literal, a function used as a value), in the order of the source and each once, then the others, in the order of the program.<!--VR-1442 front--> An outcome is not passed on as an error is: a leaf grows wherever the route goes, so this is the tree of the calls, the one that the route literals are checked against (§8.6). A function below which nothing grows is left out, and one that is asked for is then its name alone.<!--VR-1443 front-->
- Every line is a step of a route or an outcome.<!--VR-1444 front--> A function of a package with `//vare:nostep` (§12.3) is not drawn: what it calls stands below its callers, as in a route, so the function literal of a thread stands below the function that started it.<!--VR-1445 front--> So do its outcomes, behind the caller's own and in the order of their names: a function that starts a thread has `[Started]`.<!--VR-1446 front--> Behind a call through an interface stand the methods that may run, and behind a call of a function value every function that is a value of that type somewhere, each directly below the caller.<!--VR-1447 front-->
- What a `resume` block calls stands below the function that kept the place with `here()` (§8.4), where the route of its leaves has it: `Door.onQuestCompleted` below `Quest.onKill`, and not below the function that empties the queue.<!--VR-1448 front--> The compiler does not know which place a block resumes, so every function that keeps a place has what every `resume` block calls.<!--VR-1449 front-->
- A function that names its step with `branch` (§8.3) has the names after it, `Guard.update (branch: Guard, Entering)`, and `any name` for a name that is not a constant.<!--VR-1450 front--> In a route its names stand where the function would, so `-routes` writes such a function in parentheses, `World.Step->Orc.think->(Orc.run).Struck`: the line is no route literal, and says where the names go.<!--VR-1451 front-->
- A function that is already on the way from the root is drawn once more, with `(recursive)`, and not again below;<!--VR-1452 front--> `-routes` gives the routes without the repeat.<!--VR-1453 front-->
- **A function is drawn in full once.** A function that has functions below it, and that was drawn before in another place of the tree, is drawn once more as its name with `(drawn above)`, and not again below.<!--VR-1454 front--> A call graph is dense: when two functions of each layer call both functions of the next, the ways from the root double with each layer, and a drawing of every way would be 2 to the power of the number of layers long (a function that reaches `net/http` filled the memory of a machine). With this rule the drawing has a line for each function and each call, so it is as long as the call graph.<!--VR-1455 front--> A function with outcomes and nothing below it is drawn where it stands, as often as it is called.<!--VR-1456 front-->
- **`-routes` lists at most `-limit` routes, 10000 when `-limit` is left out.** The routes are every way from the function to an outcome, so their number is that of the ways, which a dense call graph makes very large.<!--VR-1457 front--> A function with more routes is an error and nothing is printed, as a list that stops short would be read as the whole: `GrowsTooManyRoutes`, which says to name a function lower down, to draw the tree instead, or to raise `-limit`.<!--VR-1458 front--> The search is bounded too, and says so in its own way: a function whose calls come back to each other has very many ways through them and few routes, and a search that uses 200 steps for each route of the limit and ten thousand more before it is done ends with `GrowsSearchTooLong`, which says that it is the search and not the number of routes.<!--VR-1459 front--> A limit that no number can multiply is a limit.
- A route of a leaf starts at the function that set `context.fate` (§8.5): ask for that function to get the routes that a tree will have. The tree is read from the source alone, and has a line too many where the compiler cannot know.<!--VR-1460 front-->

### 16.2 Stages
Source files, tokens (lexer), syntax tree (parser), names and types (checker), the call graph with the tags and the check of route literals (routes), the lowered form (lower), then a backend. A mistake in a program is a diagnostic `file:line:column: message`;<!--VR-1461 front--> the compiler reports as many as it finds in a stage and stops before the next stage.<!--VR-1462 front-->

**The lowered form** is the program with everything that is special to Varemara written out as plain operations: the frame of a function, `defer`, `try`, `fail`, `grow`, `resume`, `range`, closures, the copies of generic functions and types, the copy of a context, the index checks, the calls into the runtime. Both backends read it, so that the meaning of the language is written once.

The files of a program are parsed in parallel, and the native backend writes the code of its functions in parallel, 64 at a time. What comes out does not depend on how many processors there are: neither the program, byte for byte, nor the order of the diagnostics.<!--VR-1463 front-->

**The cache.** Section 16.8 describes the separate object cache for C builds. A program that the native backend wrote is kept in the cache: the directory `varemara` under `$XDG_CACHE_HOME` if set, otherwise under `~/Library/Caches` on macOS and `~/.cache` elsewhere.<!--VR-1464 front--> A build with the same compiler, the same flags and the same directory takes the program from there when everything that the first build looked at is as it was: the bytes of every source file, the names of the source files in every directory of a package, the `vare.mod`, that of every module that the program needs, and the places nearer to the package where none was.<!--VR-1465 front--> So `varemara run` and `varemara test` of something that did not change do no more than run it. The program of a test that keeps a history (`-mem-history N` above 0, §27.2) is another program, with the positions of its memory operations, and has an entry of its own.<!--VR-1466 front--> The native cache holds whole programs: in a typical program writing the code is about a twentieth of the work of a build, and most of the rest is checking and lowering, which need the whole program. An entry that is damaged is not used, a cache that cannot be written is no mistake, and an entry that nothing used for seven days is removed.<!--VR-1467 front--> `varemara dev cache clean` removes them all.<!--VR-1468 front-->

### 16.3 The two backends (O1, O17)
| | Native | C |
|---|---|---|
| Used for | everyday builds, `run`, `test` | `-release`, `-sanitize`, and targets the native backend does not know <!--no rule--> |
| Writes | machine code and the executable | one C11 file per selected source and the headers and support files of §16.8 after migration <!--no rule--> |
| Needs | nothing, for a program without C | gcc or clang <!--VR-1469 front--> |
| Speed of compiling | the goal of this backend | bounded parallel compilation and reuse of unchanged objects (§16.8) <!--no rule--> |
| Speed of the program | simple code, no optimizer | that of the C compiler's optimizer <!--no rule--> |

A program does the same with both (§7.1).<!--VR-1470--> The C backend is built first. From the first step of the native backend on, the compiler's tests build every test program with both backends and compare what they print and how they end.

### 16.4 The native backend
- It writes the bytes of each function straight from its lowered form.<!--VR-1471 native--> Every parameter, variable and temporary has a place in the frame of the function;<!--VR-1472 native--> the value of an expression is worked out in `rax`, or in `xmm0` for a float, and nothing stays in a register from one statement to the next.<!--VR-1473 native--> Arithmetic reads a variable or a constant directly where the instruction can, a condition becomes a jump without a truth value in between, and the code of a check that fails stands behind the function.<!--VR-1474 native--> It works a function at a time and does not optimize across functions.<!--VR-1475 native--> A change that makes the program faster and the compiler slower belongs to the C backend.
- The first target is Linux on x86-64 (P25).<!--VR-1476 native--> The second is Linux on arm64: `-target linux/arm64 -backend native`, on any machine.<!--VR-3335 native-arm64--> The third is Linux on RISC-V, `-target linux/riscv64`.
- On `android/arm64`, `-backend native` writes a standalone ARM64 ELF executable using Linux system calls when the program needs no C library.<!--VR-3474 native-arm64--> For a library the native backend writes position-independent ARM64 object code and NDK Clang links it with Android's C library.<!--VR-3475 native-arm64--> The same C library layer is used for programs with C dependencies, including the Android resolver used by `net`.
- Every function follows the C calling convention of the system, with the context as its first argument (P24).<!--VR-1477 native--> A value that is not a number or a pointer (a string, a slice, a struct, an interface, a complex number) is passed by its address, and what lies there does not change during the call: it is a variable of the caller that no pointer leads to, or a copy that the caller made.<!--VR-1478 native--> A function that changes such a parameter works on a copy of its own.<!--VR-1479 native--> Such a result is returned through a pointer that the caller gives, as the second argument, behind the context.<!--VR-1480 native--> A call of a C or assembly function needs no translation.<!--VR-1481 native-->
- **On Windows** (`windows/amd64`) every function follows the calling convention of that system, as Microsoft describes it, and all of the last point holds with other places: the context is the first argument, the address for a large result the second.<!--no rule-->
  - The first four arguments are in registers, each in the one of its number: `rcx`, `rdx`, `r8`, `r9` for an integer or a pointer, `xmm0` to `xmm3` for a float. So a float that is the third argument is in `xmm2`, and `r8` has nothing. The others are on the stack, 8 bytes each.<!--VR-3444 native-windows--> In front of them the caller leaves 32 bytes free, in every call, for the function that it calls.<!--VR-3445 native-windows-->
  - A function gives `rsi`, `rdi` and `xmm6` to `xmm15` back as they were, besides `rbx`, `rbp` and `r12` to `r15` as on Linux. The backend uses `rsi` and `rdi` only for an instruction that copies or clears more than 128 bytes, and keeps them on the stack around it; the `xmm` registers from 6 on only for vectors, and a function that does stores them in its frame. The backend finds out which while it writes the function, and starts it once more then.<!--VR-3446 native-windows-->
  - Windows makes the stack larger one page at a time, when the page below the last one is touched, and ends a program that touches one further down. A function with a frame of 4096 bytes or more takes it page after page and reads a word of each.<!--VR-3447 native-windows-->
  - A build with `-target windows/amd64` is native when no flag chooses C (§16.1). It writes the executable itself, with no other tool, for a program without C.<!--VR-3452 native-windows--> It is one for the console, in the format PE: the headers, the sections `.text`, `.rdata`, `.data`, `.bss` and `.idata`, each on pages of its own and left out when it is empty, and the names of the functions. It says 8 MB for the stack of each thread, as a build through C does (§23.2). It has no time, so the same inputs give the same bytes. It has no table for moving it, so it lies at the address 0x140000000 always.
  - `.idata` has the libraries of the functions with `//vare:import` that the program reaches, by the name in the directive, and the functions of each. The system writes the address of each function into it when it starts the program; a call goes to a jump behind the code that reads the address there.<!--VR-3453 native-windows--> No section is for variables of a thread, because the context is a parameter.
  - The entry is `vr_windows_start` (`std/runtime/start_windows_amd64.s`), in place of the start code of MinGW. It gives the runtime no arguments; the runtime takes them from the system in every program (§23.2).<!--VR-3455 native-windows-->
  - A program built with `-cpu` starts in the check of the processor as on Linux; it writes its message with the functions of the system.<!--VR-3454 native-windows-->
  - A program that uses C, and one for which `-layer libc` asks, is an object file in the format of the system, COFF, which the C compiler of a build through C links with the start code of MinGW and with what MinGW has for the libraries of the system (§23.2).<!--VR-3449 native-windows--> The file has the sections `.text`, `.rdata`, `.data` and `.bss`, the names of all functions, and no time; an assembly file reaches the linker as such a file too, with either backend.<!--VR-3448 native-windows--> A function of a library of the system (`//vare:import`) is none of C.
  - For a call by the address of a function the file is `std/runtime/reflect_windows_amd64.s`: the first three words behind the context go to the registers of their numbers, those for integers and those for floats alike, and the others to the stack.<!--VR-3450 native-windows-->
  - Debug information (§25.5) is in sections of the same names as on Linux. In an executable each stands on pages of its own behind `.idata`, since Windows starts no program with a section that has no address, and it is marked as one that nobody has to read; in an object file the linker of MinGW puts them together with those of the C.<!--VR-3456 native-windows-->
  - `-checked` is refused with the native backend, because the validator reads files of Linux: `the checked mode of the native backend knows programs for Linux on amd64 only; build through C (-backend c), which is checked on every target`.<!--VR-3451 front--> `-flow` (§22.9) is refused with both backends: it reads its addresses from a program of Linux.<!--VR-3458 front-->
- **On Apple silicon** (`darwin/arm64`) a native build without C writes the Mach-O executable and its ad hoc signature without an external tool.<!--VR-3476 native-arm64--> The loader starts it at `LC_MAIN` and resolves libSystem functions and absolute pointers from the bind and rebase streams of `LC_DYLD_INFO_ONLY`.<!--VR-3477 native-arm64--> The identifier and `LC_UUID` come from the SHA-256 of the unsigned file with a zero UUID, and the signature covers each 4096-byte page of the file before the signature, including the final UUID.<!--VR-3478 native-arm64--> The executable has 16 KiB VM pages. The Varemara runtime starts a detached pthread through an exported entry. Programs using C or frameworks, libraries and builds with `-layer libc` use Apple's clang to link Mach-O objects, with the C start and thread code.<!--no rule-->
- On Linux a program without C is written as a static executable, with no linker and no C library: the layer to the system is Linux's system calls (§16.6).<!--VR-1482 native--> A program that uses C (§14.2) is written as object files and linked by the C compiler.<!--VR-1483 native--> A freestanding program is §13.1. The segments of a Linux executable for arm64 lie on pages of 64 KB in memory, since a kernel for that processor may have pages of 4, 16 or 64 KB; in the file they follow each other without the gaps.<!--VR-3334 native-arm64-->
- The executable holds the names of its functions.<!--VR-1484 native--> A build that is asked for debug information (§25.5, `build` writes it by default) has more: the sections `.debug_abbrev`, `.debug_info`, `.debug_line` and `.debug_frame` of DWARF 5, written by `internal/obj/dwarf` from what the backend notes while it writes the code: the file and the line of each statement, and how the frame of the caller is found from any address of a function.<!--VR-1485 native--> The notes are only taken when asked for, and the code is the same bytes with and without them.<!--VR-1486 native-->
- **A call by the address of a function** (`reflect.Value.Call`, §24.6) is made by `std/runtime/call_amd64.s`, `call_arm64.s` or `call_riscv64.s`: a program that has the package `reflect` and calls through it has the file, and any other has not a byte of it.<!--VR-1487 native--> The library puts the arguments of the call into the words of a `runtime.CallFrame` in the order of this section (the address for a result that is a struct or an array, when it is the only result of a function that cannot fail; the second argument of the function, `env` or the data word of a method; the parameters, each a number extended to a word, a pointer, or the address of a struct, array or vector; the address of each result when there are several or the function can fail; a parameter of no bytes has no word), with a class for each (integer or float), and the assembly gives the first six words of the integers (behind the context) and the first eight of the floats to the registers `rdi`...`r9` and `xmm0`...`xmm7`, the others to the stack in the order of the words, aligns the stack to 16 bytes, calls, and stores `rax` and `xmm0` into the frame.<!--VR-1488 native--> It keeps `rbx`, `rbp` and `r12` to `r15` for its caller, never writes below `rsp`, keeps `rbp` as a frame pointer, and takes its memory from the stack of the thread alone: a call that makes another call, and calls from several threads, share nothing.<!--VR-1489 native--> On Apple arm64 `reflect_darwin_arm64.s` reads the width of each narrow scalar from its class byte so the stack matches a direct call. On arm64 the first seven words of the integers go to `x1` to `x7` and the first eight of the floats to `d0` to `d7`, the result is `x0` and `d0`, and `x29` is the frame pointer.<!--VR-3353 native-arm64--> It is the one piece of assembly for the native backend that is the same on Linux, with the C library or without, and freestanding.<!--VR-1490 native--> On RISC-V the registers are `a0` to `a7` and `fa0` to `fa7`, a float that finds none of its own left takes one of the others, and it keeps `s1` with `s0` as the frame pointer.<!--VR-3415 native-riscv64-->
- A vector (§5.4) is computed in the `xmm` and `ymm` registers and kept on the stack at a multiple of its size.<!--VR-1491 native--> It is passed and returned through an address, like a struct.<!--VR-1492 native-->
  - Without AVX2 a vector of 256 bits is computed in two `xmm` registers, half by half, with the instructions of SSE2 and what `//vare:cpu` adds to them.<!--VR-1493 native--> An operation that they do not have is put together from several.<!--VR-1494 native--> What works on one element after the other: `Lookup` without SSSE3, a `Permute` of bytes or of 16 bits without SSSE3 in an order that no few instructions make, the conversion of 64-bit integers to `float32`, and the conversions of floats to `uint32` and to integers of 64 bits, which the lowered form has as loops for both backends.<!--VR-1495--> A function that may use AVX2 computes 256 bits in one `ymm` register, and every instruction in it that names an `xmm` register has its VEX form, but for the ones for SHA, which have none.<!--VR-1496 native--> With `avx` alone the native backend computes as with `sse4.2`.<!--VR-1497 native-->
  - The frame of a function is at a multiple of 16, as the calling convention gives it.<!--VR-1498 native--> Only a function with a vector of 256 bits in its frame, or with one in a `ymm` register, has another one, at a multiple of 32: `rbp` is rounded down, the old `rsp` is kept below it, and the arguments that came on the stack are copied into the frame.<!--VR-1499 native--> The backend finds this out while it writes the function, and starts it once more then: a program without such vectors pays nothing.<!--VR-1500 native-->
  - In a function that may use AVX2 and has such a frame, `vzeroupper` stands before every call and every return.<!--VR-1501 native-->
  - What the processor has is asked on x86-64 by a function in assembly (`cpuid`, `xgetbv`) that the compiler adds to a program that has the package `cpu`.<!--VR-1502--> The `std/cpu` interface is the same on every platform. The native backend queries named features with `sysctlbyname` on Apple arm64, while on Linux arm64 it reads `AT_HWCAP` at startup or calls `getauxval` when linked with C.<!--VR-3348 native-arm64--> A program built with `-cpu` starts in a check that has none of the new instructions;<!--VR-1503 native--> one that uses C has the check of the C backend, and a freestanding one has none.<!--VR-1504-->
- **On arm64** the code is made in the same way with the registers of that processor: a value is worked out in `x0`, or in `d0` for a float, with `x1`, `x2` and `d1` beside it, and the variables lie above `x29`.<!--VR-3336 native-arm64-->
  - The calling convention is Arm's (AAPCS64): `x0` to `x7` and `d0` to `d7`, and 8 bytes on the stack for each argument behind them on Linux. On Apple arm64 a fixed stack argument takes its own size at its natural alignment. Arguments after the `...` of a C function start at the next multiple of eight on the stack, one eight-byte slot each (§14.1). The caller extends integers narrower than 32 bits in registers and leaves `x18` to the system. The address for a large result is the second argument here too, and not `x8`: no function of Varemara returns a struct as C does.<!--VR-3337 native-arm64-->
  - Most functions make their frame with one instruction, which takes up to 4 KB. One with a larger frame, with more than 500 bytes of arguments on the stack for a call, or with a variable at a multiple of 32 is written once more with a longer start; and so is one in which a jump on a condition does not reach its place (1 MB), with jumps over one without a condition.<!--VR-3338 native-arm64-->
  - Where the processor gives what §7.1 says, nothing stands around the instruction: the smallest number divided by -1, a float that does not fit an integer of 32 or 64 bits, a NaN.<!--VR-3339 native-arm64-->
  - A call reaches 128 MB, so a program has no more code than that (`ImageTooLarge`).<!--VR-3340 native-arm64-->
  - An operation on a vector (§5.4) uses the instructions of NEON, which every processor for arm64 has: a value is worked out in `v0`, and the upper half of one of 256 bits in `v1`, with the registers up to `v7` and from `v16` on beside them. What NEON has no instruction for is put together from others: the product of integers of 64 bits, the bits of a mask, a number of 64 bits as a `float32`.<!--VR-3341 native-arm64-->
  - A round of AES in an instruction of arm64 begins with the key, and one of `simd` ends with it: the instruction gets a key of zeros, and the real one comes behind it. `CLMul` is `pmull`. The functions for SHA are code of the package, since the instructions of arm64 do other steps.<!--VR-3347 native-arm64-->
  - A program that uses C and a library (`-lib`) are an object file that a C compiler for that processor links, as on x86-64: the one of `-cc` or of the sysroot (§23.1). The code finds a place by its distance (`adrp` and `add`), so it lies at any address.<!--VR-3346 native-arm64-->
  - `-checked` is refused there: a build through C is checked on every target.<!--VR-3342 front-->
- **On RISC-V** it is the same way with that processor's registers: a value is worked out in `a0`, or in `fa0` for a float, with `a1`, `a2` and `fa1` beside it. The code runs on every processor with the extensions M, A, F and D (`rv64g`), and uses no instruction of another one: counting bits is worked out with shifts.<!--VR-3412 native-riscv64-->
  - The frame is the one of the calling convention: `s0` is what `sp` was, `ra` and the `s0` of the caller lie right below it, and the variables below those. An instruction reaches 2 KB. A function with a larger frame, or with a variable at a multiple of 32, is written once more with a longer start; one in which a jump does not reach its place is written once more with jumps over a jump (1 MB), and again with jumps in two instructions, which reach everything.<!--VR-3406 native-riscv64-->
  - The calling convention is the one of the system (`lp64d`): `a0` to `a7` and `fa0` to `fa7`. A float that finds none of these left takes one of the others, and then 8 bytes on the stack. A number of 32 bits is passed and returned with its sign extended, also a `uint32`, as C expects it.<!--VR-3407 native-riscv64-->
  - The atomic operations (§12.2) are the instructions that C compilers write for `memory_order_seq_cst`: loads and stores between fences, `amoswap`, `amoadd`, `amoand` and `amoor` with `.aqrl`, and `lr` and `sc` for the comparing swap and for everything on 8 and 16 bits, where the word around the value is watched.<!--VR-3408 native-riscv64-->
  - A struct or an array is read and written with no width above its alignment, since a processor may leave another address to the system, which takes hundreds of times as long. A long one is looked at first, and goes by words of 8 bytes when both places allow it.<!--VR-3409 native-riscv64-->
  - Where the processor gives something else than §7.1 says, instructions stand behind: a NaN becomes 0 as an integer (the processor gives the largest number), and a `uint32` is extended with zeros. The smallest number divided by -1 is itself on the processor too.<!--VR-3413 native-riscv64-->
  - An operation on a vector is a loop over its elements, as with `-no-simd`. The extension for vectors is not used.<!--VR-3414 native-riscv64-->
  - A program that uses C and a library (`-lib`) are object files that the C compiler for the target links (§23.1): the code does not depend on where it will be.<!--VR-3416 native-riscv64--> `-checked` is refused there: a build through C is checked on every target.<!--VR-3410 front-->

### 16.5 The C backend

Section 16.8 specifies the project layout for every C target. The special shapes of §22.4 take precedence for checked builds.

- The backend writes C11 with `#line` directives in ordinary compiler builds so that a debugger and the sanitizers show Varemara lines.<!--VR-1505 c-->
- Names are `package_Name` and `package_Type_Method`, with the import path of the package written as a name of C: `__` for every `/`, `_` for any other character that C does not allow, and `_` in front of a path that starts with a digit (`_8ball_Roll`).<!--VR-1506 c--> Two things of the program that get one symbol (the function `C` of `m/a/b` and the function `_b_C` of `m/a`) are an error of the compiler, `SymbolClash`, except for a name of an outer test package (§15): its symbol is `x_test_Helper`, as the one of `test_Helper` in `x` is, so it takes a number behind it (`x_test_Helper_1`), and the name that a route prints, `x_test.Helper`, stays.<!--VR-1507 c--> Names of the runtime's own types start with `vr_`.<!--VR-1508 c-->
- A copy of a generic function (§5.3) has the symbol of the function, then `__` and each type argument in words: `main_Map__int__string`, `seq_Index__ptr_main_Point`, `main_Index__array2_byte` (`ptr_`, `slice_`, `dynamic_`, `array<n>_` and `map_<key>_<value>` before the name of the type, which has its package for a type with a name).<!--VR-1509 c--> A type argument that cannot be written so (a function type, a struct without a name), a symbol of more than 200 characters and one that another copy has get a hash of the type arguments instead: `main_Kind__h9f3c...`.<!--VR-1510 c--> A copy of a generic type has its symbol the same way, `main_Stack__int`, and a type argument that is such a copy is written with its own type arguments (`main_Cell__ptr_main_Cell__bool`);<!--VR-1511 c--> a method of the copy has the symbol of the type, `_` and its name: `main_Stack__int_Push`.<!--VR-1512 c-->
- A program has the functions that its start reaches, and no others.<!--VR-1513--> The start is the values of the variables of every package, all of them, and its functions `init` (§6), in the order of the imports, and the function `main`.<!--VR-1514--> From there a function is reached when a reached function names it: in a call, as a value, in a default value, in a deferred call, in a function literal.<!--VR-1515--> A copy of a generic function, a generic type and each of its methods is reached the same way.<!--VR-1516--> A method is reached through an interface too: by the Itab (§21) of its type and an interface type that has the method, which exists where a value of the type goes into that interface, and for every type that some interface holds and every interface type that a value is asserted to when the program runs.<!--VR-1517--> A function that nothing reaches is checked like every other and is not compiled: it takes no time of the build and no room in the program.<!--VR-1518--> This holds for both backends, because it is done in the lowered form.
  - The functions stand in the order of the source: the packages in the order of the imports, and after the declared functions the ones that the compiler made, in the order made.<!--VR-1519-->
  - While the language is not complete, a piece of it that the compiler cannot lower yet is reported only where the program reaches it.<!--VR-1520 front-->
  - A program has the variables of its packages that it reaches, the same way, and no others.<!--VR-1521--> A variable is reached when the code of a reached function names it, to read it, to write it or to take its address;<!--VR-1522--> the code that gives the variables their values when the program starts is such code, so a variable whose value is worked out then is always there, and what its value calls always runs.<!--VR-1523--> A variable whose address stands in the start value of a reached variable that is data (below) is reached too, and with a variable comes the hidden array behind a slice literal of its value and the bytes of the strings in it.<!--VR-1524--> A variable that is data and that nothing reaches is not in the program: a program that asks `unicode.IsDigit` has one table of the several hundred of that package, and is 10 KB larger than one that prints a number, not 225 KB. Nothing that a program can see changes by this: such a variable was never read or written, and a variable has no name for C or assembly (only a function has, §13). A piece of a program without a start keeps every variable.<!--VR-1525-->
- **A table is data, not code.** A variable of a package that starts with a constant has that value in the data of the program.<!--VR-1526--> So has one that starts with a literal of an array, a struct or a slice whose every part is a constant, a string, `nil` for a pointer, a slice, a map or a function, the address of a variable of a package, or such a literal again (`var pow10 = [...]uint64{1, 10, 100}`, `var names = []string{"zero", "one"}`, `var grid = [3]Point{{5, 0}, {}, {0, -1}}`, `var byName = [...]Named{{"Lu", &_Lu}, {"none", nil}}`): the program starts with the table in place, and nothing fills it.<!--VR-1527--> So has a variable that starts with the address of a variable of a package (`var Lu = &_Lu`), whichever of the two is written first: the address of a variable is known before the program runs.<!--VR-1528--> The elements of such a slice are a hidden variable of the package, so the slice can be written to like any other and must not be freed;<!--VR-1529--> a slice literal with nothing in it (`[]Range16{}`) is data too, and is not nil.<!--VR-1530--> A literal with a part that is worked out when the program starts (a call, another variable, the address of a literal, of an element or of a field, a value in an interface, a map) and an array of more than 1,048,576 elements are built by the code that starts the package, in the order in which its variables get their values.<!--VR-1531--> A package whose every variable is data has no such code at all: `unicode`, with its several hundred tables, costs a program nothing when it starts.<!--VR-1532--> A program cannot tell the two apart, except by how long its start takes.

- A function gets the context as its first parameter.<!--VR-1533 c--> A cant function returns the error and writes its results through a pointer:<!--VR-1534 c-->

```c
vr_error *app_UserService_CreateUser(vr_ctx *ctx, app_UserService *s, vr_string email) {
    vr_frame fr = {ctx->route, &FN_app_UserService_CreateUser};
    ctx->route = &fr;
    app_User u = {0};
    u.Email = email;
    vr_error *err = app_UserRepo_Save(ctx, s->repo, &u);
    ctx->route = fr.parent;
    return err;
}
```

- A function that assigns to a field of `context` works on a copy of it: when it starts, it copies the context that it was given into a variable of its own and uses that one from then on, for itself and for what it calls.<!--VR-1535--> The copy is made by every such function, whether or not the path that is taken reaches the assignment.<!--VR-1536--> A function literal is a function here too.
- The C is written so that §7.1 holds, and built with `-fwrapv -fno-strict-aliasing -ffp-contract=off -fno-math-errno`, and with every warning of `-Wall -Wextra` but for those about the numbers of a program (`-Wno-overflow -Wno-type-limits -Wno-tautological-compare`): a valid program may have a calculation that wraps around, or a comparison whose result is always the same; with `-strict-c` (§22.11) it is built with `-std=c11 -pedantic-errors -Wall -Wextra -Werror -Wconversion -Wsign-conversion -Wmissing-prototypes -fno-strict-aliasing -fno-finite-loops -ffp-contract=off -fno-builtin`.<!--VR-1537 c--> Optimized builds of generated C and their exported recipes use `-fno-finite-loops` where supported, so loops without observable work retain the meaning of §7.1.<!--VR-3504 c--> A release (`-O2`) also has `-fno-optimize-crc` where the compiler knows the flag: the pass that it turns off makes a wrong program of a loop that works out a CRC (gcc 16.2).<!--VR-1538 c--> A release also uses `-fno-aggressive-loop-optimizations` where supported because gcc 16.2 can infer an invalid loop bound in an unreachable string case of a type switch when the type table is in another translation unit.<!--VR-3503 c--> Every build with the optimizer of the C compiler (`-release`, `-sanitize`, `-sanitize-threads`) has `-fno-trapping-math` where the compiler knows the flag, since no operation on floats raises anything that a program could see, and gcc 16.2 without it takes the answer of a comparison of floats from an earlier comparison of the same two as if neither were a NaN.<!--VR-3192 c--> With `-sanitize` the driver compiles generated C with `-fno-inline` so that a recursive call does not keep the sanitizer padding of inlined helpers on every level.<!--no rule-->
- **The packages under `std/crypto` are built with `-O1` in a release**, and without the passes that write vectors (`-fno-tree-vectorize -fno-tree-slp-vectorize`).<!--VR-1539 c--> Their code has no branch and no index that depends on a secret, and the passes of `-O2` are the ones that look for a condition in such a calculation and write a jump for it. A release builds each selected `crypto` source as its own translation unit.<!--VR-1540 c--> The units share type and function declarations through headers.<!--VR-1541 c--> Each global has one definition in its owning unit.<!--VR-1542 c--> The functions of `math/bits` and `internal/byteorder` keep their own source units, with calls across files using their shared declarations.<!--VR-1543 c--> A non-release build uses `-O0`, or `-O1` with a sanitizer.<!--VR-1544 c--> This lowers a risk and is no promise: C says nothing about time, and a newer compiler may find the condition at `-O1` too. The native backend has no such passes: a calculation stays the calculation that the source has, a comparison whose result is a value is a `setcc` (`cset` on arm64), and a shift by a variable number has no jump.<!--VR-1545 native--> It jumps for `if`, `for`, `switch`, `&&`, `||` and the checks of §11.5, for a signed division on x86-64 (the divisor -1), for an atomic operation that tries again, and for some operations on floats;<!--VR-1546 native--> code with secrets has none of the last three.<!--VR-1547 native-->
- **A function of the library that is one instruction.** `math.Sqrt` has a body in the source, Go's, that works the root out bit by bit. Every processor that Varemara knows has the instruction, IEEE 754 asks the same correctly rounded result of both, and the instruction is some sixty times faster: the compiler writes the function as that instruction, as Go's compiler does, in the lowered form, so for both backends (the C backend writes `__builtin_sqrt`, which with `-fno-math-errno` is the instruction and calls no library; strict C (§22.11), which has neither, has a helper function that works the same bits out).<!--VR-1548--> The body of the source stays as the function `sqrt`, which the tests of the package compare with.<!--VR-1549--> The functions that need a processor newer than the first of its kind (`FMA`, `Floor` with SSE4.1) are not written this way.<!--VR-1550-->
- **A call that is a few instructions.** A call of `bits.Mul64`, `Add64`, `Sub64`, `Len64`, `LeadingZeros64`, `TrailingZeros64`, of the same functions for `uint`, and of `Len32` and `TrailingZeros32`, is written where it stands, as operations of the lowered form, and no function is called: the processor multiplies two words to the full width in one instruction, and Go's code does it with four multiplications.<!--VR-1551--> Cryptography and `math/big` are made of these calls. The functions keep Go's bodies, and whoever uses one as a value calls the body;<!--VR-1552--> the tests of the package compare the two.<!--VR-1553--> The time of `Mul64`, `Add64` and `Sub64` does not depend on the numbers, as Go promises it.<!--VR-1554-->
- The functions of the C library that give out memory are called as any other function (`-fno-builtin-malloc`, `-calloc`, `-realloc`, `-aligned_alloc`, `-free`): an optimizer that knows them leaves out the call for a block that is not used and takes it as done, and then no memory is not nil (§11.4).<!--VR-1555 c-->
- It builds without warnings with `-std=c11 -Wall -Wextra -Werror` on gcc and clang, and the test programs run clean under `-fsanitize=address,undefined`.<!--VR-1556 c--> The warnings are a check of the C that the compiler writes, not of the program: a program that the rules of Varemara allow is built.<!--VR-1557 c--> So the warnings about what a program means or does when it runs are off in the file itself: a comparison that is always true, the address of a variable compared with nil, a variable assigned to itself, a function that calls itself on every path, and what the optimizer finds on one path of the program (a write through a pointer that is nil there, an index past the end).<!--VR-1558 c-->
- **A vector (§5.4) is a vector type of gcc and clang** (`vector_size`), and the operators are C's on those types.<!--VR-1559 c--> Only programs with vectors include the vector prelude.<!--VR-1560 c--> A value that is one vector of 256 bits, alone or as all of a struct or an array, goes to a function and comes back as a struct of four numbers: C would pass the vector in a register or in memory depending on the instructions that the function may use, and the functions of a program need not agree on them (`//vare:cpu`).<!--VR-1561 c--> With `-no-simd` the lowered form has no vectors: each is a struct with an array of its elements and the alignment of the vector, and each operation a loop.<!--VR-1562-->
- **The features of a processor (§5.4).** A function with `//vare:cpu` has the attribute `target` of gcc and clang, and the operations on vectors in it are written with the instructions that it names.<!--VR-1563 c--> With `-cpu` the C compiler gets a flag for each feature (`-mavx2`), and the program has one file more, `cpu.c`, built without those flags: a function that runs before `main` and ends the program on a processor without them.<!--VR-1564 c--> `cpuid` and `xgetbv` stand in the prelude of a program that has the package `cpu`;<!--VR-1565 c--> on Apple arm64 the C backend queries named features with `sysctlbyname`, and on Linux and Android arm64 it calls `getauxval`.<!--VR-1566 c-->
- A program that starts threads (§12) has a separate C file for its thread support.<!--VR-1567 c--> This file, `support/threads.c`, follows a common template. It includes `<pthread.h>`, starts a thread, whose stack has room for 8 MB at least, as in a build without C, and tells the runtime the sizes of a mutex and of a condition variable.<!--VR-1568 c--> It is a file of its own so that the names of that header never meet the names of the program, whose generated application files include no header of the system. The program defines the function that a new thread starts in, `vr_thread_main`, which calls `runtime.threadMain` with a zero context as `main` calls `runtime.rt0`.<!--VR-1569 c--> Every program is built with `-pthread`.<!--VR-1570 c--> `-keep` keeps all the generated files, including `threads.c`.<!--VR-1571 c-->
- **A call by the address of a function through C** (`reflect.Value.Call`, §24.6): the program has one small function for each signature that the program may call (`vr_rcall_<n>`), which reads the words of a `runtime.CallFrame` (§16.4) in the order of the native convention, passes each to the C function pointer of that signature (a struct by value, a vector of 256 bits as `vr_pass`), and stores what it returns;<!--VR-1572 c--> and `runtime.reflectCall`, which chooses among them by the number that the description carries (`ReflFunc.Shape`, `ReflMethod.Shape`).<!--VR-1573 c--> It is written only in a program that reaches `runtime.CallFunc`.<!--VR-1574 c-->
- The body of every function of `sync/atomic` that is named after an operation and a type (`AddInt32`), and of the few that the runtime has for itself (`atomicLoadUint32`), is written by the compiler: one atomic statement of the lowered form, in place of what the function has in the source, which says what the operation does.<!--VR-1575--> The C backend writes it with the `__atomic` builtins of gcc and clang (`__atomic_add_fetch`, `__atomic_compare_exchange_n`), with `__ATOMIC_SEQ_CST`.<!--VR-1576 c--> A function of the library with such a name and other parameters is an error of the compiler, not a function that is quietly not atomic.<!--VR-1577 front--> Strict C (§22.11) has the functions of `<stdatomic.h>` in place of the builtins (`atomic_fetch_add`, `atomic_compare_exchange_strong`).<!--VR-3151 c-->
- A program built with the address sanitizer, or with the thread sanitizer, tells it to return nil for a block that is too large (`allocator_may_return_null`), as §11.4 says, in place of ending the program;<!--VR-1578 c--> the sanitizer still writes a line about it.<!--VR-1579 c--> On macOS the address sanitizer alone uses a 16 MiB stack. Strict C, checked C and builds with coverage counters use 32 MiB, or 64 MiB with the address sanitizer. The compiler reserves this stack for the main thread and requests at least the same size for each runtime thread. Ordinary builds keep the system default.<!--no rule-->
- A function of C (§14.1) is declared under its Varemara symbol with the name for the linker beside it (`int64_t runtime_write(int32_t fd, void *p, uint64_t n) __asm__("write");`, and `"_write"` on macOS, whose object files have a `_` in front of every name of C), so that the declaration never meets the one of a C header or of the C compiler itself.<!--VR-1580 c--> The generated units declaring those symbols include no header of the C library.<!--VR-1581 c--> `setjmp` and its relatives are declared as functions that return twice (`__attribute__((returns_twice))`), which the C compiler otherwise knows only by their own names.<!--VR-1582 c-->
- **With `-strict-c`** (§22.11) a function of C is declared under its own name, since C11 has no other name for the linker: `int64_t write(int32_t fd, void *p, uint64_t n);`. One with a `$` in its name (§14.1), which C11 has in no name, gets a name of the compiler and the other one beside it (an exception, E-22). The two names cannot meet. The file includes no header that declares the function, and it is built with `-fno-builtin`, so the C compiler does not compare it with the one that it knows. A name of the program is made from its package and has a `_` in it; one that is the name of a function of C all the same gets a `_` at its end, and so does a variable of a function. When packages declare one function of C in several ways, the file has one declaration: a parameter or a result that is a pointer to two types is a `void *`, any other type is the one of the first declaration, and a call through another one converts what it gives and gets. A function of C that takes any number of arguments (one with `//vare:variadic`, §14.1; without it `open`, `fcntl`, `ioctl`, `printf` and the like, or one that is declared with two numbers of parameters) has `...` in its declaration. A function with `//vare:export` has the name of the directive.<!--VR-3137 c-->
- The C function `main` makes a zero context and calls `runtime.rt0` with it and its own arguments (§16.6).<!--VR-1583 c-->

### 16.6 The runtime and the layer to the system (P21)
The runtime is the package `runtime` of the standard library, written in Varemara with `unsafe`: frames and places, errors, the heap, maps, dynamic arrays, the descriptions of types, the start of a thread and of the program, `panic`. Both backends compile it like any package. Every program has it without importing it.<!--VR-1584 front-->

**Three more packages come without an import**, each only to the program that needs it: `destiny` to a program with a `grow` statement or `context.fate` (§10.3), `internal/errjson` to a program that calls the method `Json` of an error (§9.8, the compiler calls its function `write(e error, a mem.Allocator) []byte`), and `internal/strconv` to a program that writes a float or a complex number with `print` or `println` (§4.4).<!--VR-1585 front--> Whether a float is printed, and whether the method is called, is known when the packages are checked, so the two are loaded after them, each with what it imports, and take their places behind the runtime and behind the packages of the program that they import;<!--VR-1586 front--> a program that does neither does not pay for them, neither when it is built nor in its size. The compiler calls the function `printFloat(v float64, bitSize int)` of `internal/strconv`;<!--VR-1587 front--> a library whose package has no such function is an error of the compiler, and a library without the package a diagnostic at the float.<!--VR-1588 front-->

Until the packages `os` and `fmt` exist the library reads a few things of a program from the runtime directly: `runtime.NumArgs()` and `runtime.Arg(i)`, the arguments; `runtime.Output(s)`, the standard output; `runtime.Exit(code)`; `runtime.Caller()` and `runtime.CallerFunc(skip)` (§4.5); and for `testing` alone `runtime.JumpSave`, `runtime.Jump`, `runtime.Route` and `runtime.SetRoute` (§15). `runtime.RouteLen()` and `runtime.CaptureRoute(a, skip)` give the route of the function that asks, as a number of steps and as a `[]runtime.Step` in memory of `a`: a tracking allocator keeps the route of a block with them.<!--VR-1589--> In the program of a test that keeps a history the compiler also writes the bodies of `runtime.siteCount` and `runtime.sitePositions` (the number and the address of a constant table of positions, §27.2), and `runtime.HasSites()`, `runtime.SiteAt(n)` (the file, the line and the column of the position that has the number `n`), `runtime.CaptureSited(a, skip)`, `runtime.CopySited(a, steps)` and `runtime.SiteOf(steps)` read them: a route made by `CaptureSited` owns the names of its steps and, in such a program, has behind its steps the number of the operation that its innermost step was asking for.<!--VR-1590 front--> `runtime.TestTags()`, `runtime.WatchTags(seen)`, `runtime.Watching()` and `runtime.MarkOutcome(tag, route)` are the ledger of a test program (§15): the compiler writes the list of the tags of the package under test and the program hands it to the runtime before `main` runs.<!--VR-1591 front-->

A program starts in `runtime.rt0(argc int32, argv unsafe.Pointer)`, which the entry of the executable calls with a zero context.<!--VR-1592--> It keeps the arguments, sets `context.allocator` to the heap and `context.temp` to an arena over the heap with chunks of 64 KB, which takes its first chunk when it is first used, calls `runtime.runMain` and ends the program with the exit code 0.<!--VR-1593--> A library (§23.3) starts in `runtime.libraryStart`, which does the same and returns; `runMain` calls no function `main` there. The arena and the pages are declared in the runtime for that reason, and `mem.Arena` and `mem.Pages` are their names for programs, as `mem.Allocator` is. The compiler writes the body of `runMain`: the variables of every package get their values, a package after the ones it imports and the runtime first, then `main.main` runs.<!--VR-1594--> The compiler also writes the body of `runtime.currentContext`, which returns the address of the context that its caller was given: the runtime reads the route there, and the language has no word for that address. A `panic` and a check that fails (§7.1, §11.5) write `panic: ` and the message to the standard error output, then the route of the moment (§7), and end the program with the exit code 2, at once: no deferred call runs (§7), and neither does what the C library keeps for the end of a program (`_exit`).<!--VR-1595-->

**Room in a dynamic array.** `runtime.GrowDynamic(dp unsafe.Pointer, extra int, size, align uintptr)` gives the dynamic array that `dp` points to memory for `extra` more elements after its length, as an `append` of that many would, and leaves the length as it is: `slices.Grow` is written over it, since the language has `append` and no other way to make room.<!--VR-1596--> A program calls `slices.Grow`.

**Threads.** The packages `thread` and `sync` are written over a few functions of the runtime, which a program does not call itself:

- `runtime.StartThread(run func(arg unsafe.Pointer), arg unsafe.Pointer) bool` starts a thread of the system that calls `run(arg)` and ends when `run` returns;<!--VR-1597--> false when the system has no thread to give.<!--VR-1598--> The thread starts in `runtime.threadMain`, with a zero context, which makes the context of the thread (§12.1): the allocator, the fate and the cancel token of the function that called `StartThread`, a temporary arena of its own over the heap, which is destroyed when `run` returns, and an empty route, which starts at the first step that `run` calls.<!--VR-1599--> The route of what started the thread is a place that the starter makes and the thread resumes (§8.4): `thread.Start` calls `here()`, and the function of the thread runs in a `resume` block.<!--VR-1600--> `run` is a function of a package, not a literal with variables of a function that may be gone.<!--VR-1601 front-->
- `runtime.MutexSize()`, `MutexInit(m)`, `MutexLock(m)`, `MutexTryLock(m)`, `MutexUnlock(m)`, `MutexDestroy(m)` and `runtime.CondSize()`, `CondInit(c)`, `CondWait(c, m)`, `CondSignal(c)`, `CondBroadcast(c)`, `CondDestroy(c)`: a mutex and a condition variable of the system, in a block of memory of whoever uses them, of that size and at an address that is a multiple of `runtime.SyncAlign`.<!--VR-1602--> `CondWait` may return without a signal.<!--VR-1603-->
- `runtime.Yield()` lets another thread run.<!--VR-1604-->
- `runtime.Wait(addr *uint32, expect uint32)` puts the thread to sleep while the word at `addr` has the value `expect`, and `runtime.Wake(addr)` wakes the threads that sleep for that word, after the word was changed.<!--VR-1605--> No wake-up is lost between the look at the word and the sleep;<!--VR-1606--> `Wait` may return without one, so it is called in a loop. The locks of `sync` wait with these two. On Linux they are the system call `futex`;<!--VR-1607--> over the C library, which has none for every system, the layer keeps a table of 64 mutexes and condition variables, picked by the address of the word, made when a thread first waits and kept for the life of the program.<!--VR-1608-->

A `panic` on any thread ends the program, with the route of that thread.<!--VR-1609--> The heap and the pages are safe for several threads;<!--VR-1610--> an arena is not, and neither is any other allocator of `mem`, which says so.<!--VR-1611--> `print` and `println` write each of their values by itself: two threads that print at once may mix their lines.<!--VR-1612-->

**Files.** The package `os` is written over functions of the runtime (`std/runtime/file_hosted.vare`), which a program does not call itself. Each returns its result and the error number of the system, 0 when it worked;<!--VR-1613--> a path is a pointer to bytes that end in a zero byte, and the numbers (the flags of `FileOpen`, the bits of a mode, the error numbers, the types of a directory entry) are constants of the runtime with the names of the system (`O_RDONLY`, `S_IFDIR`, `ENOENT`, `DT_DIR`), with the values of the system that the program is built for (§23.2).<!--VR-1614-->

- `FileOpen(path, flags, perm) (fd, errno)`, `FileClose(fd)`, `FileRead(fd, p []byte) (n, errno)`, `FileWrite(fd, p) (n, errno)`, `FileReadAt(fd, p, off)` and `FileWriteAt(fd, p, off)`, `FileSeek(fd, offset, whence) (offset, errno)`, `FileTruncate(fd, size)`, `FileSync(fd)`, `FileChmod(fd, mode)`: an open file.<!--VR-1615--> A read or a write may do less than it was asked for and is not repeated here;<!--VR-1616--> the caller repeats it, also after `EINTR`.<!--VR-1617-->
- `FileStatAt(path, follow, st *FileStat)` and `FileStatOf(fd, st)` fill a `FileStat`: the mode, the size, the links, the owner, the device and the number of the file, and three times in seconds and nanoseconds.<!--VR-1618--> On Linux it is the call `statx`, whose structure is the same on every processor.
- `Mkdir(path, perm)`, `Rmdir(path)`, `Unlink(path)`, `Rename(from, to)`, `Chmod(path, mode)`, `Truncate(path, size)`, `Chdir(path)`, `Getcwd(buf) (n, errno)`, `Getpid()`.<!--VR-1619-->
- **Below a directory** (§26.11, step 41.10): `Openat(dirfd, path, flags, perm) (fd, errno)`, `Mkdirat(dirfd, path, perm)`, `Unlinkat(dirfd, path, dir)` (with `dir` it removes a directory), `Renameat(olddirfd, from, newdirfd, to)`, `Fstatat(dirfd, path, follow, st)`, `Readlinkat(dirfd, path, buf, n)`, `Symlinkat(target, dirfd, link)`, `Linkat(olddirfd, from, newdirfd, to)` (a link that is the last element is not followed), `Fchmodat(dirfd, path, mode, follow)`, `Fchownat(dirfd, path, uid, gid, follow)` and `Utimensat(dirfd, path, times, follow)`: the calls above for a path relative to an open directory, and `runtime.AtCwd` for that of the process.<!--VR-1620--> `os.Root`, the `RemoveAll` of any depth and the walk of `Getwd` stand on them. On system calls each is the call of Linux of that name (`Fstatat` is `statx`, and `Fchmodat` without following a link is `fchmodat2`, or a `chmod` of `/proc/self/fd/N` on a kernel without it);<!--VR-1621--> over the C library it is the function of that name.<!--VR-1622-->
- `DirRead(fd, buf) (n, errno)` reads entries of an open directory into `buf` as the system writes them (`getdents64`), and `DirentAt(buf, at) (Dirent, next)` takes them out one by one: the number of the file, where the next entry starts (for `FileSeek`), the type, and the name as a view of `buf`.<!--VR-1623-->
  - On macOS the call is `getattrlistbulk`, which leaves out `.` and `..`, and no entry says where the next one is (0), so a `File` of `os` keeps there what it has read and not given.<!--no rule-->
  - On Windows a seek to the beginning of a directory opens a new enumeration relative to the original handle. The next read sees the current names even when the system cached the first listing (QUESTIONS 2519).<!--no rule-->
- `NumEnv()` and `Env(i)` are the environment of the process, as `NumArgs()` and `Arg(i)` are its arguments: views of the strings that the system placed behind the arguments when the program started.<!--VR-1624--> Nothing copies them, so the runtime has no way to change the environment: `os.Setenv` keeps a list of its own, which the processes that the program starts get.<!--VR-1625-->

**Processes.** `os.StartProcess`, `os.Pipe` and the package `os/exec` are written over these functions (`std/runtime/process_hosted.vare`):

- `ProcessStart(path, argv, envp, dir, fds, ops) (pid, errno)` starts a program with the descriptors `fds` as its 0, 1, 2 and so on;<!--VR-1626--> no other one is open in it, since the library opens every file with `O_CLOEXEC`.<!--VR-1627--> An error of the new process, such as a program that is not there, is the error of the call.<!--VR-1628--> On system calls it is `vr_spawn`, in assembly: `clone` with `CLONE_VM | CLONE_VFORK`, and a new process that only runs a list of system calls (`chdir`, `dup3`, `close`, the signals, `execve`) that the parent wrote, and writes the first error into that list.<!--VR-1629 native--> A handler of this program never runs in the new process, and the other program starts with the signals that this one ignores ignored, every other one at its default action, and the mask of the thread that started it: that thread blocks every signal around the `clone`, and has its own mask again when the call returns, also with an error.<!--VR-3195--> On the C library it is `posix_spawn`.<!--VR-1630 c--> On Android, whose `posix_spawn` knows no directory before Android 14 and does not give the error of the new process, it is `fork`, after which the new process makes the calls itself and writes the first error into a pipe.<!--VR-3467 c-->
- `ProcessAwait(pid)` waits until a child has ended and leaves it to be waited for, `ProcessWait(pid, usage) (status, errno)` takes it, with the times that it used, and `ProcessSignal(pid, signal)` sends a signal.<!--VR-1631--> `Getppid()` is the number of the parent.<!--VR-1632-->
- `Pipe() (r, w, errno)` makes a pipe.<!--VR-1633--> `PipeWrite(fd, p) (n, errno)` writes to one, and fails with `EPIPE` when nobody reads it: the signal `SIGPIPE`, which would end the program, is blocked for the thread during the write and taken away after it.<!--VR-1634-->
- `FileExecutable(path)` asks whether the program may run a file.<!--VR-1635--> `Symlink(target, path)` and `Readlink(path, buf, n) (length, errno)` are the symbolic links of `os`, and `Link(from, to)` the hard ones.<!--VR-1636--> `Chown`, `FileChown`, `Utimes`, `FileChdir`, `Getuid`, `Geteuid`, `Getgid`, `Getegid`, `Getgroups` and `Hostname` are the functions of `os` of those names.<!--VR-1637-->

**Sockets.** The package `net` is written over `std/internal/netfd`, and that over functions of the runtime (`std/runtime/net_hosted.vare`), one for each call of the system: `Socket`, `Connect`, `Bind`, `Listen`, `Accept`, `Getsockname`, `Getpeername`, `Setsockopt`, `GetsockoptInt`, `Shutdown`, `Send` (`sendto`, never with the signal), `Recv` (`recvfrom`), `SetNonblock`, `Dup`, and `Poll(fds []PollFD, ms) (n, errno)`. A `SockAddr` is an address of IPv4, of IPv6 or of a Unix socket, in the structures of the system.

The waiting rules below describe synchronous `net` calls. The planned `io/async` package (§17.6) shares the nonblocking operations and supplies its own wait.

- Every socket is non-blocking in the system.<!--VR-1638--> A call that has to wait does so in `Poll`, for 100 ms at most at a time, and looks between whether the socket was closed, whether its deadline has passed, and whether the token of `context.cancel` is done (§17.3).<!--VR-1639--> One thread waits for one call: there is no loop of events, and no thread behind the package.<!--VR-1640-->
- The functions of `netfd` return how a call ended as a value (`OK`, `EOF`, `Timeout`, `Closed`, `Stopped`, `System` with the error number). The types of `net` turn it into tags, so that `net.Conn.Read.Timeout` stands for every connection (§9.2).<!--VR-1641-->
- A descriptor is given back when the last call that uses it has left, so `Close` from another thread never hands its number to a call that still waits.<!--VR-1642-->

**Clocks.** The package `time` is written over four functions of the runtime (`std/runtime/time_hosted.vare`), which a program does not call itself:

- `runtime.Now() (sec int64, nsec int32)` is the wall clock: the seconds since the start of 1970 in UTC and the nanoseconds of that second.<!--VR-1643--> It can be set, and so go back.<!--VR-1644-->
- `runtime.Nanotime() int64` is the clock that only goes forward, in nanoseconds from a moment that is the same for the whole run of the program: two readings are subtracted.<!--VR-1645-->
- `runtime.Sleep(ns int64)` puts the thread to sleep for at least that long.<!--VR-1646-->
- `runtime.WaitFor(addr *uint32, expect uint32, ns int64)` is `runtime.Wait` that returns after `ns` nanoseconds at the latest: the thread of the timers sleeps in it until the next timer is due or the list of the timers changes.<!--VR-1647--> Over the C library the end of the wait is a time of the wall clock, which is what a condition variable waits by there.<!--VR-1648 c-->

A fifth, `runtime.ThreadTime() int64`, is the processor time that the thread that asks has used, in nanoseconds (`CLOCK_THREAD_CPUTIME_ID`).<!--VR-1649--> The timer of a CPU profile counts processor time, so a test that needs a number of samples works for an amount of it, never for a time of the wall clock, which a machine busy with other programs makes worth fewer samples.

**Random bytes.** The package `crypto/internal/sysrand`, which `crypto/rand` and the packages under `crypto` ask, is written over `runtime.Getrandom(p []byte) (n, errno)` (`std/runtime/random_hosted.vare`): random bytes of the system that are good for keys.<!--VR-1650--> It may give fewer than it was asked for, and is not repeated here.<!--VR-1651--> It is the call `getrandom` of Linux in the first two layers below, and `vr_os_random` of the program in the third.<!--VR-1652-->

Below it is the **layer to the system**: get and give back pages of memory, start a thread, a mutex and a condition variable, write bytes, files and directories, the time, end the program. It has four forms:

| Layer | Made of | Used by |
|---|---|---|
| System calls | those of Linux, in Varemara (`os_sys_linux.vare`) over files of assembly for the processor: the entry `_start`, which calls `rt0` with a zero context; `vr_syscall`; `JumpSave` and `Jump`; the copying, clearing and comparing of memory; and the start of a thread with `clone`, which gives its stack back when it ends. `mmap`, `munmap` and `mprotect` for pages, the heap and the stacks of threads, `futex` for `osWait`, `osWake` and the mutexes and condition variables, which are one word each, `write`, `exit_group`, `clock_gettime`, `nanosleep`, and for files the system calls of the same names as in the row below (`openat` for `open`). The environment is read behind the arguments, where the kernel puts it | a native build without C <!--VR-1653 native--> |
| The size of a page there | on x86-64 4 KB, a constant; on arm64 what the kernel says when it starts the program, in the pairs of words that it puts behind the environment: a kernel for arm64 has pages of 4, 16 or 64 KB; on RISC-V 4 KB, a constant, since the processor has no other | a native build without C <!--VR-3344 native--> |
| C library | the heap of the C library (`calloc`, `realloc`, `posix_memalign` for an alignment above 16, which gives a block of exactly the size that was asked for, so that the address sanitizer reports a byte behind it, and `free`) behind `osAlloc`, `osRealloc` and `osFree`, pages from `mmap` and `munmap` behind `osPageAlloc` and `osPageFree`, pthreads (`pthread_mutex_*`, `pthread_cond_*`, `sched_yield`, and `pthread_create` in the C file of §16.5) behind `osThreadStart`, `osMutex...`, `osCond...` and `osYield`, a table of those mutexes and condition variables behind `osWait` and `osWake`, `write`, `_setjmp` and `longjmp` as `JumpSave` and `Jump` (§15), `clock_gettime`, `nanosleep` and `pthread_cond_timedwait` for the clocks, and for files the functions of the same names as the system calls (`open`, `close`, `read`, `pread`, `pwrite`, `lseek`, `statx`, `mkdir`, `rmdir`, `unlink`, `rename`, `getdents64`, `getcwd`, `chdir`, `truncate`, `ftruncate`, `fsync`, `chmod`, `fchmod`, `getpid`) with the error number from `__errno_location`, all declared with `//vare:extern` | every build through C, and a native build of a program that uses C <!--VR-1654 c--> |
| The host of a module | the functions of WASI preview 1, declared with `//vare:import` (§14.6), in `os_sys_wasip1.vare`; what no host gives (threads, processes, sockets, signals) in the files `_sys_wasm32`. The heap makes the memory of the module longer with `memory.grow`, which the C backend writes as `__builtin_wasm_memory_grow`, as it writes `memory.copy` and `memory.fill` for the copying and clearing of memory (§16.5); a module gives no memory back, so what is freed stays in the heap <!--VR-3380 c--> | `-target wasip1/wasm32` |
| Android's C library | the same functions, but for the calls that it has in another way or that the system refuses to an app: `__errno` for the error number, `fstatat` and `fstat` in place of `statx`, `getdents64` through `syscall`, `sigaction` with Android's own structure, and `getaddrinfo` for the names of hosts. They are in files whose names end in `_libc_android`. | a build for Android <!--VR-3466 c--> |
| Freestanding | what the program supplies (§13.1) | `-target freestanding/...` <!--VR-1655--> |

On Android a thread starts with at least 8 MB of stack, as on Linux.<!--VR-3468 c-->

**The heap of the layer of system calls** (`heap_sys_linux.vare`) has 22 sizes of blocks: 16, 32 and 48 bytes, then every power of two and the number half-way to the next, up to 32 KB.<!--VR-1656 native--> Each size has a list of the blocks that were given back and a chunk of pages, 64 KB at first and up to 1 MB, that new blocks are cut from, with a mutex of its own, so that threads that use blocks of different sizes do not wait for each other.<!--VR-1657 native--> Every block has 16 bytes in front of it that name its size.<!--VR-1658 native--> A larger block, and one whose address must be a multiple of more than 16, has pages of its own: they go back to the system when it is freed, and grow with `mremap`, which copies nothing.<!--VR-1659 native--> A chunk stays with the program.<!--VR-1660 native-->

### 16.7 Layout of the repository
- `cmd/varemara/`: the command<!--no rule-->
- `internal/source`, `internal/token`, `internal/lexer`, `internal/ast`, `internal/parser`: the front end<!--no rule-->
- `internal/types`: names, types, the rules of §5 to §12<!--no rule-->
- `internal/routes`: the call graph, the tag sets, route literals, `cant` and `grows`<!--no rule-->
- `internal/lower`: the lowered form<!--no rule-->
- `internal/profile`: the rules of the safety profile, and the call graph of a program (§22.8)<!--no rule-->
- `internal/cgen`: the C backend<!--no rule-->
- `internal/native`: the native backend, with a package per processor (`internal/native/amd64`, `internal/native/arm64`) and two for what these share: `walk` (what is known of a function before an instruction is written: which variables start as zero, how a value is handled, the notes for a debugger) and `fix` (the places that wait for an address)<!--no rule-->
- `internal/asm`: the assembler<!--no rule-->
- `internal/obj`: object files and executables (ELF first)<!--no rule-->
- `internal/build`: packages, the cache, running the C compiler<!--no rule-->
- `internal/testutil`, `internal/e2e`: what the tests share, and the tests that build and run every program of `testdata/run`<!--no rule-->
- `std/`: the standard library in Varemara, the runtime included, embedded in the compiler<!--no rule-->
- `tools/`: the module `tools` (§25): the tools in Varemara, embedded in the compiler as `std/` is (`tools/embed_gen.go`, written by `go generate ./tools`)<!--no rule-->
- `examples/`, `testdata/`<!--no rule-->

The compiler carries the files of `std` that a build reads: the `.vare` files that are no test files, and the assembly and C files.<!--VR-1661 front--> The embedded source list excludes tests, `testdata` and documents, with export notices (§16.8) supplied separately.<!--VR-1662 front--> `varemara test std/<package>` reads the tree (§15).<!--VR-1663 front--> A pattern of Go's `embed` cannot leave a file out, so the files are a written list, `std/embed_gen.go`, which `go generate ./std` writes (`cmd/stdembed`) and a test holds to the tree (P70).

### 16.8 Readable, independent C projects (O56–O59)

**Scope.** All C builds, including strict, checked, freestanding and WebAssembly, use the per-source layout. The standalone export command supports hosted targets. The alpha performance policy is O59. Native builds keep their existing defaults.

**Files and ownership**

- The build selects packages and sources once using the requested target, build constraints, module versions, runtime and transitive imports. Only a test build selects test files. Every selected `.vare` file has exactly one corresponding `.c` file, including those in dependencies and `std`. No excluded file gets one. A source containing only types or unreachable functions still gets a valid unit with its source identity and no invented executable code.<!--VR-3482 c-->
- Use `main/` for the main module, `std/` for the standard library, and `deps/<module>/<version>/` for other modules. Preserve each relative directory and basename, replacing only the final `.vare` suffix. Use a stable identity for local replacements. Escape path components reversibly when needed. Distinct inputs remain distinct on case-insensitive filesystems. Reject paths that could escape the output tree.<!--VR-3483 c-->
- Each reachable function, global and addressable constant defined in Varemara has one definition in the unit of its declaration. A closure belongs to its enclosing declaration and a generic instance to its generic declaration, however many packages use it. Keep source order within a unit and the initialization order of §6 across units, independent of link order.<!--VR-3484 c-->
- Generated entry points, shared type and reflection data, test drivers, CPU checks, thread support and foreign call adapters may use named support files under `support/`. List each with its purpose. Keep the bodies of source declarations in their own units. Compile them separately, without including `.c` files or concatenating them for a build.<!--VR-3485 c-->
- Use guarded package headers for shared declarations and narrower private headers for implementation details. Forward declare incomplete types where possible. Include only required definitions, prototypes and layouts. Keep file-local symbols `static` where permitted by §14. Shared declarations must agree across translation units, including for recursive types, function pointers and the calling conventions of §§16.5 and 21.<!--VR-3486 c-->

For example, the application sources `main.vare` and `server.vare` and an imported `std/net/http/client.vare` give this part of a project. The directories under `std/` contain the library and runtime sources that the program uses.

```text
CMakeLists.txt
README.md
sources.json
main/main.h
main/main.c
main/server.c
std/net/http/http.h
std/net/http/client.c
std/runtime/...
support/entry.c
```

**What a maintainer reads**

- Retain the names and linker rules of §16.5. Preserve source names for parameters, locals and fields when C permits. Use descriptive names for generated values, consistent indentation and the narrowest valid scopes. Resolve local clashes, C keywords and reserved names deterministically. Unrelated declarations in another file must not renumber local names.<!--VR-3487 c-->
- Emit structured `if`, `switch`, `for` and `while` when the lowered flow permits. Inline a value or omit a temporary, cast, label or initialization only if doing so preserves its type, value, evaluation count and order, lifetime, checks and side effects under §7.1. Keep explicit sequencing for short circuits, multiple results, context changes, `defer`, `cant` and `grows` when needed.<!--VR-3488 c-->
- Retain documentation and explanatory comments next to their declarations and statements. Escape text that could end a comment, splice a line or introduce a directive. Record original module-relative positions in `sources.json`. Export clean C by default. `transpile -line` adds `#line` at mapping changes. Ordinary compiler builds retain source locations for diagnostics, debuggers and sanitizers (§25.5). Checked builds keep the exact shapes and debug restrictions of §22.4.<!--VR-3489 c-->

**Independent export**

- `varemara transpile -o out .` writes the selected program for one C target. Accept target and module selection, `-lib`, `-release`, `-cpu` and `-no-simd` as for a C build, plus `-line` and `-lto`. Reject native-only options, `-checked`, execution flags and unsupported combinations. Report unsupported targets or missing source inputs before publishing. The destination must be new or empty. Stage the complete export and publish it together. On error or cancellation preserve existing files, including edits in a previous export.<!--VR-3490 front-->
- Include editable C, headers, the runtime and all selected packages, local C sources, headers, data, adapters and applicable notices and licences. Translate required §14.3 assembly into editable assembler source accepted by the target toolchain or use an equivalent tested source implementation. Report an input that cannot be represented. Never rely on prebuilt Varemara objects, embedded executables or a call back into the compiler.<!--VR-3491 c-->
- `sources.json` lists source and output paths, support files, target, external requirements and build options in stable order. Supply a `CMakeLists.txt` with explicit relative inputs, the compilation and link policy of the selected target, and a README with prerequisites and commands. Exclude machine-specific checkout and cache paths, timestamps and network downloads. Identify required SDKs, headers and external libraries, and diagnose missing prerequisites by name.<!--VR-3492 c-->
- On a clean machine with only the documented C build tools, target SDK and external dependencies, `cmake -S . -B build` and `cmake --build build --parallel` build the exported tree offline. It needs no Go, Varemara installation, original sources, module cache or generator. A user can edit a translated function, rebuild and observe the change. The original export must match the corresponding compiler build's observable behaviour.<!--VR-3493 c-->

**Fast builds and fast programs**

- Ordinary C builds and export share the unit plan and writer. `-keep` retains the actual generated inputs of a build, including headers and support sources, without a second generation pass. Only `transpile` promises the standalone build files.<!--VR-3494 c-->
- Bound parallel C jobs by available processors and memory, with `-j N` as a further ceiling. Honor a shared worker budget when present. Ensure deterministic diagnostics, object selection and link order at any job count. Reap jobs and discard incomplete outputs on failure or cancellation.<!--VR-3495 front-->
- Cache reusable C objects, including library and runtime objects, across invocations. Key reuse on the actual unit, all transitive includes and their resolution, toolchain identity, target, SDK, flags, relevant environment and build mode. If an input cannot be verified, recompile. Publish completed entries atomically. Respect `-no-cache`, `-cache local` and `dev cache clean` (§16.2). Checked builds bypass reuse.<!--VR-3496 c-->
- Recompile only affected cacheable units. A change confined to a function body leaves unrelated objects reusable. A changed header invalidates its consumers. Relink when any link input or option changes. `-timings` separates generation, lookup, compilation and linking and reports unit counts, hits and misses.<!--VR-3497 c-->
- Apply the flags of §16.5 per unit in the driver and exported build. Keep `std/crypto` release units at `-O1` with vectorization disabled and outside link-time optimization, and keep the baseline CPU check free of optional features. Preserve strict, sanitizer, floating-point, overflow and target-specific constraints.<!--VR-3498 c-->
- `-lto` is opt-in for eligible release units only. Probe compilation and linking with the selected toolchain. Limit it to hosted C executables and shared libraries. Refuse native, strict, checked, sanitizer, static archive and stack evidence requests with a specific diagnostic. Keep baseline detection, restricted crypto code, assembly and foreign inputs outside LTO. Use ThinLTO on Apple targets. Preserve the existing public ABI and optimization boundaries.<!--VR-3499 c-->
- Compare cold, warm and single-edit build times, peak memory, executable size and runtime on fixed workloads against the pre-migration C backend. Report toolchain, flags, machine, repetitions, variability and results separately for development and release. Measure against the original budgets in steps 66.1, 69.5 and 70.4 before changing defaults. For alphas keep every miss open as performance work (O59). A faster build cannot offset a runtime failure, or vice versa.<!--VR-3500 front-->

**Checked builds and reproducibility**

- Strict C rules apply across translation units (§22.11). A checked build validates the exact ordered set of generated sources, headers, definitions, references and helper bodies before compilation (§§22.4–5). Reject omitted, duplicate, extra or changed generated inputs. Do not validate a substitute single-file program or fall back silently. Keep the existing evidence boundary for user C, external libraries and the C toolchain.<!--VR-3501 c-->
- The manifest (§22.12) identifies each generated input by relative path, content digest and applicable options. Identical inputs produce identical project bytes regardless of checkout, output directory, scheduling and cache state. Editing an exported project does not transfer a validation result to the edited program.<!--VR-3502 c-->

## 17. The standard library

### 17.1 Go's library is the model (O18)
A package of the standard library has the import path, the names and the behaviour of Go's package of that name, and is ported from Go's source, which `scripts/fetch-reference.sh` pins under `reference/go`.<!--VR-1664--> Go's library is under a BSD licence: Go's licence text is kept in `third_party/go/LICENSE` and named in `NOTICE` from the first ported file on.

What differs, always in the same way (P26):

| In Go | In Varemara |
|---|---|
| a function returns a new string, slice or map | it takes the memory from its last parameter, `a mem.Allocator = context.allocator`, its comment says "Allocates", and the caller frees the result. The result is new memory in every case, also where Go returns its argument because nothing changed (`strings.ToUpper` of a string without small letters, `strings.Replace` that finds nothing): the caller must know what to free. The empty string and a slice without elements are no memory, and freeing them does nothing. A string is freed with `free(s, a)`; `strings.Free(s, a)` is the same <!--VR-1665--> |
| a function returns a value and an error together (`Read` with its last bytes and `EOF`, `Write` with `n`, `ParseInt` with the nearest number) | it returns its results or fails, never both (§9.1): a read gives its last bytes without an error and fails at the next call; a count or a value that Go returns beside an error is metadata of the error (`scanned`, `written`, the nearest number of `strconv`). So an error of `os.File.Write` and of `WriteAt` says in `written` how many bytes of the call went out before the failure, as an error of a write to a connection of `net` does, and a program that tries again sends no byte twice <!--VR-1666--> |
| a function with a `...` parameter returns new memory (`fmt.Sprintf`) | a function with a `...` parameter has no default values (§6), so the allocator cannot be last: the function takes the memory of `context.allocator`, and a second one with the suffix `In` takes the allocator first, `fmt.SprintfIn(a, format, args...)` (§11.2) <!--VR-1667--> |
| a function appends to a slice that it was given (`strconv.AppendInt(dst []byte, ...) []byte`) | it works on a dynamic array, which grows through the allocator that it holds: `AppendInt(dst [dynamic]byte, ...) [dynamic]byte` <!--VR-1668--> |
| memory that a function needs only while it runs is left to the collector | it is taken from `context.temp`, or freed before the function returns <!--VR-1669--> |
| a result of type `error` | `cant`, with a tag per failure, named after Go's error: `os.ErrNotExist` is the tag `NotExist` of the function that reports it <!--VR-1670--> |
| a type with a method `Error() string` (`*strconv.NumError`, `*fs.PathError`) | a tag whose metadata has the fields of that type, each under the name of the field with a small first letter: `Num` is `num`, `Path` is `path`. A field whose name is then a keyword gets a name that the package's `PORT.md` lists (`Func` is `fn`), and a field that holds the error behind it (`Err`) is not metadata: it is the tag (`NotExist` with `op` and `path`) <!--VR-1671--> |
| a method whose `error` is always nil, so that it fits an interface (`bytes.Buffer.Write`) | no `cant`: a function that cannot fail has none, also when it is a method that fits an interface whose method has one (§6). The few functions that keep a bare `cant` though they never fail (a value of a function type that has it) are in `std/nofail.txt`, one a line with the reason, and a test fails for any other <!--VR-1672--> |
| `io.EOF` and other errors that code asks for through an interface | a tag of the interface method (§9.2) <!--VR-1673--> |
| `errors.Is`, `errors.As`, `fmt.Errorf` with `%w` | none: an error is not wrapped (P6) <!--VR-1674--> |
| a goroutine | a thread (§12), where the package needs one <!--VR-1675--> |
| `interface{}` walked with `reflect` | what the compiler writes for each type (P17): how `fmt` prints it with `%v`, and how `encoding/json` writes and reads it <!--VR-1676--> |
| `fmt.Print`, `Println` and `Printf` return `(n int, err error)`, which nearly every program drops | they return `n` and do not fail, so that a program prints with a statement; a write error of the standard output is not reported, and `Fprint`, `Fprintln` and `Fprintf` to `os.Stdout`, which are cant, give it <!--VR-1677--> |
| `fmt` prints an error with its method `Error`, and calls a method of a nil pointer and recovers its panic | an error has no methods: `fmt` prints its message, with `%+v` the message, a new line and its trace (as `rm4n0s/errors`), with `%#v` `F.Tag("message")`; a tag prints as its full name, a route as a string, a place as its route. A `String` or `GoString` method that takes the allocator of its result counts as Go's. A nil pointer is printed as `<nil>` without calling its method, since a nil pointer that is read is undefined (§7.1), not a panic <!--VR-1678--> |
| a `chan` in an API | a `*sync.Chan[T]` <!--VR-1679--> |
| a table of the package that Go's code builds when the program starts: a map with a literal (`unicode.Scripts`), a pointer to a literal (`unicode.Lu`) | constant data (§16.5): the map is an array of its entries, sorted by the bytes of its keys, with a function of the package that searches it (`unicode.Lookup(unicode.Scripts[:], "Greek")`), and the pointer is the address of a variable. A program that starts without a heap, a kernel, can use the package, and one that never asks pays nothing at its start <!--VR-1680--> |

A function of Go that cannot be kept under these rules is left out, and the package's file `PORT.md` says so with the reason.

**A ported file says where it comes from.** It starts with Go's copyright comment, followed in the same comment by the line `// Ported to Varemara from Go <version>, <path>.` with the file or the files of Go that it was made from. `std/PORT-TEMPLATE.md` has the headings of a `PORT.md`, and `std/README.md` the table of the packages.

**`portcheck` holds a port to Go's package.** `go run ./cmd/portcheck <import path>` reads the Go package under `reference/go/src` (for a package under `crypto/internal` that Go does not have there, the one of its cryptographic module under `crypto/internal/fips140`; for a package under `crypto` that Go has in neither place, the one of `golang.org/x/crypto` that Go keeps a copy of), as a build for linux and amd64 has it, and the package under `std`, and prints every exported name of Go (a function, a type, a constant, a variable, a method of an exported type) that is neither in the package nor named in its `PORT.md`; every function that returns a string, a slice or a map in Go and here, and has here no parameter of the type `mem.Allocator`, no second form with the suffix `In`, and no line in `PORT.md` that names it with the words "does not allocate"; and every ported file without the line above.<!--VR-1681 front--> Its exit code is 1 when it prints anything.<!--VR-1682 front--> A step of the library (§17.2) is done only when it prints nothing for the package of the step; `-count` prints the numbers of the table of `std/README.md`.<!--VR-1683 front-->

**A function that fills a value of the caller** (`json.Unmarshal`) takes every block from its allocator and says in its comment which parts of the value are blocks.<!--VR-1684--> It gives back to that allocator what it replaces (the string or slice that a place held), so a value can be filled again and again without a leak, and the value is either zero when the function starts or holds memory of that allocator only.<!--VR-1685--> The package has a function that gives everything back and leaves the value zero (`json.Free`), which walks the value as the first did.<!--VR-1686--> A type that reads itself (`UnmarshalJSON`, `UnmarshalText`) is given the allocator too;<!--VR-1687--> what it took is known to that type only, so `json.Free` calls the method `Free` of such a value, when it has one, and does not look into it.<!--VR-1688--> A program that wants no such bookkeeping passes an arena and frees the arena: both functions are then free of any rule about where a part came from.

**Whatever comes from somewhere else is named (O29).** `NOTICE` lists every source that code was copied or ported from, with its licence, and the licence text is under `third_party/`: Go's from the first ported file on, and in the same way `rm4n0s/errors`, `rm4n0s/destiny`, and any algorithm that is taken from a paper's or a library's code. The entry is written in the step that brings the code in. Code that is written anew after a published description is named too, as such.

### 17.2 Tiers
| Tier | Packages | When |
|---|---|---|
| 0 | Varemara's own, with no counterpart in Go or replacing one: `runtime`, `unsafe`, `mem`, `thread`, `sync` and `sync/atomic` (Go's names, plus `Chan`), `testing` (Go's shape), `destiny`, `c` (strings and memory of C), `cancel`, `simd` and `cpu` (§5.4), `errors` (§9.8) | with the feature they belong to <!--no rule--> |
| 1 | `unicode`, `unicode/utf8`, `strings`, `bytes`, `strconv`, `math`, `math/bits`, `math/cmplx` (0.6.5), `cmp`, `slices`, `maps`, `sort`, `io`, `bufio`, `os`, `path`, `path/filepath`, `time`, `fmt`, `log`, `flag`, `math/rand`, `container/...`, `hash/...`, `encoding/binary`, `encoding/hex`, `encoding/base64`, `encoding/base32`, `unicode/utf16`, and the core of `encoding/json` | 0.1 <!--no rule--> |
| 2 | `encoding`, `encoding/json`, `encoding/csv`, `regexp`, `compress/...`, `archive/...`, `io/fs`, `os/exec`, `text/tabwriter`, `math/big` (`Int` and `Rat`) | 0.3 <!--no rule--> |
| 3 | `cancel`, `net`, `net/netip`, `net/url`, `mime`, `net/textproto`, `crypto/...`, `encoding/pem`, `crypto/x509` (reading and verifying), `crypto/tls`, `net/http` (HTTP/1.1), `net/http/httptest`, `log/slog`, `testing/slogtest`, `html`, `database/sql` | 0.4 and 0.5 <!--no rule--> |
| 4 | `reflect` (§24.6), `testing/quick`, `text/template`, `text/template/parse`, `html/template`, `encoding/xml`, `image`, `image/color`, `image/color/palette`, `image/draw`, `image/png`, `image/gif`, `image/jpeg`, `os/signal`, `net/http/cookiejar`, HTTP/2 in `net/http` (with `net/http/httptrace` and the internal `http2`, `hpack`, `httpsfv` and `httpcommon`; all of these since 0.8), `os.Root`, `os.RemoveAll` of any depth and `os.Getwd` of any length (0.8), `thread.Pool` (0.8), `runtime/pprof`, and Varemara's own `vare/token`, `vare/scanner`, `vare/ast`, `vare/parser`, `vare/printer`, `vare/types`, `vare/routes`, `vare/load`, `vare/doc`, `vare/mod` (§25) | 0.7 to 0.10 (`reflect` and `testing/quick` in 0.7, the packages above in 0.8) <!--no rule--> |
| Planned after M73 | Native interfaces (§17.8), assets, text and images (§17.9) and the browser bridge (§17.10). The inventory in `std/README.md` changes when each package lands. | M74–M76 <!--no rule--> |
| Not ported | Go's `errors` (the package `errors` here is Varemara's own, §9.8), `context` (P33), `go/...`, the full Go `syscall` surface, `plugin`, `encoding/gob`, `encoding/asn1`'s `Marshal` and `Unmarshal`, HTTP/3 and the other tools of `runtime/...`. See `std/README.md` for current omissions and reasons. | <!--no rule--> |

### 17.3 Cancelling (P33)
Go hands a `context.Context` down by hand so that a call can be cancelled or given a deadline. Here that travels in the implicit context.<!--VR-1689-->

- The package `cancel` has `New(a) *Source`, `WithTimeout(d time.Duration, a) *Source`, `WithDeadline(t time.Time, a) *Source`, `(*Source).Cancel()`, `(*Source).Token() *Token`, `(*Source).Free()`, `(*Token).Done() bool`, `(*Token).Deadline() (time.Time, bool)`, and `(*Token).Wait(d time.Duration) bool`, which sleeps until the token is done, true, or `d` has passed, false.<!--VR-1690--> `a` is the allocator, `context.allocator` by default.<!--VR-1691-->
- A new source is a child of the token that `context.cancel` has at that moment: when the parent is cancelled the child is too, and of their deadlines the earlier one counts.<!--VR-1692--> Cancelling a child does nothing to its parent.<!--VR-1693--> Of a call of `Cancel` and a deadline the first one is the reason that `Check` gives.<!--VR-1694-->
- `Free` does not cancel.<!--VR-1695--> A source is freed when nothing has its token any more: the functions that were called with it have returned, the threads that were started with it are joined.<!--VR-1696--> Its children go on without it.<!--VR-1697-->
- There is no thread for deadlines.<!--VR-1698--> Whoever asks (`Done`, `Check`) looks at the clock, and whoever waits wakes up at the deadline by itself.<!--VR-1699-->
- A function sets `context.cancel = src.Token()`;<!--VR-1700--> everything it calls, and every thread it starts, sees that token.<!--VR-1701--> A nil token never cancels.<!--VR-1702-->
- `cancel.Check() cant Cancelled, DeadlineExceeded` fails when the token of `context.cancel` is done.<!--VR-1703--> A function of the library that waits calls it, so its error has the tag `cancel.Check.Cancelled` or `cancel.Check.DeadlineExceeded`, whatever function it was;<!--VR-1704--> a function that works for a long time calls it where it can stop. `cancel.Remaining() (time.Duration, bool)` is the time that is left until the deadline, and `cancel.Sleep(d)` a `time.Sleep` that stops.<!--VR-1705-->
- `time.Sleep`, `Send` and `Recv` of a `sync.Chan`, `Lock`, `Join`, and reading a file of the disk do not look at the token, as in Go.<!--VR-1706--> A command of `os/exec` is killed when the token that it was started with is done.<!--VR-1707-->
- A package that names `context.cancel` has the package `cancel` without importing it, as it has `destiny` with `context.fate` (§10.3).<!--VR-1708 front--> `cancel` is not there in a freestanding program, and neither is the field.<!--VR-1709 front-->
- A function of Go that exists twice, with and without `Context` in its name, exists once, under the name without it.<!--VR-1710-->

### 17.4 SIMD in the library (O28)
A function of the library whose work is a loop over bytes or numbers has a SIMD version (§5.4) where that is faster, whether or not Go's package has one.<!--VR-1711--> Go has assembly for some of them, which is not ported (§17.1); here the fast version is Varemara.

- **The ported code stays.** The loop as it was ported from Go stays as the reference of its SIMD version, under the name of the function with the suffix `Generic`: in the package, or in its test where the function that chooses holds the loop itself, so that choosing costs no call (`docs/QUESTIONS.md` 224).<!--VR-1712--> A build with `-no-simd` runs the ported loop (a function with a SIMD version asks `simd.Enabled()`, §5.4).<!--VR-1713-->
- **The same with and without vectors.** With an allocator that gives what it is asked for, a function of the library gives the same results, fails in the same cases and with the same routes of errors in a default build and in one with `-no-simd`.<!--VR-1714--> What it does below that is not part of the promise: the functions that it calls, so the route that an allocator reads there (`here()`, the route in a leak report of the tracking allocator), the sizes that it asks an allocator for, and how often it grows a block (`docs/QUESTIONS.md` 225).
- **The same result for every input.** A test runs the SIMD version and the reference on every length from 0 to 257, at every one of 64 offsets from an address that is a multiple of 64, and on random data, and compares; it runs under the sanitizers, with both backends and with `-no-simd`. A SIMD version never reads or writes outside its slices, not even a byte that could be read safely.<!--VR-1715-->
- **Measured.** A SIMD version stays only when `varemara test -bench` shows it at least 1.5 times as fast as the reference for data of 64 bytes and more; shorter data runs the ported loop. The numbers are in `docs/SIMD.md`, a line for each function, and are measured again for a release. They were measured on x86-64 only. **Not met everywhere:** some rows are below 1.5 times (`docs/QUESTIONS.md` 223), and a call on a few bytes can cost more than it did in 0.5.1, before the vectors; `docs/SIMD.md`, "Short calls", says where and by how much (`docs/QUESTIONS.md` 222).<!--no rule-->
- **One executable.** The version for all processors of the target comes first.<!--VR-1716--> A version for more (`//vare:cpu avx2`) is added where it is measured faster again, and is chosen once, when the program starts, through `cpu.Has`.<!--VR-1717-->
- **Nothing that leaks secrets.** In `crypto`, a SIMD version has no branch and no index that depends on a secret.<!--VR-1718-->
- **None is forgotten.** When a package is ported, its `PORT.md` lists under "SIMD" every function that can have a SIMD version: the ones whose work is a loop over bytes or numbers. Each of them ends with a SIMD version, or with the measurement in `docs/SIMD.md` that shows why it has none.<!--no rule-->
- The package's `PORT.md` lists its SIMD functions under "SIMD", each with where its method comes from; a method from a paper or from someone's code is in `NOTICE` (O29).<!--no rule-->

Where: `runtime` (copying, clearing and comparing memory), `bytes` and `strings` (`IndexByte`, `LastIndexByte`, `Count`, `Equal`, `Compare`, `Index`, `IndexAny`, the ASCII cases of `ToUpper`, `ToLower`, `EqualFold`, `Fields`, `TrimSpace`), `unicode/utf8` (`Valid`, `RuneCount`), `unicode/utf16`, `strconv` and `encoding/json` (finding what must be escaped, skipping white space), `html`, `net/url`, `encoding/hex`, `encoding/base64`, `hash/adler32`, `hash/crc32`, `slices` (for elements that are numbers), `compress/flate` (the length of a match), `crypto/subtle`, `crypto/aes` with GCM, ChaCha20 and Poly1305, and the SHA hashes. A package that calls these (`bufio`, `regexp`, `net/textproto`, `net/http`) is faster without a change.

### 17.5 Outcomes of the library (O39)
A program that records (§10.4) sees what the library did for it, and does nothing for that:

```go
func TestLoad(t *testing.T) {
	tree := destiny.NewTree()
	defer tree.Free()
	context.fate = tree

	cfg, err := load("app.conf")
	if err != nil {
		t.Fatal(err.Tag.Name)
	}
	defer cfg.Free()
	println(tree.String())
}
```
```
TestLoad
└── load
    ├── ReadFile
    │   ├── Open
    │   │   └── OpenFile
    │   │       └── [Opened] flag=0 name=app.conf
    │   ├── File.Read
    │   │   └── [Read] bytes=412 name=app.conf
    │   └── ReadFile.func1
    │       └── File.Close
    │           └── [Shut] name=app.conf
    └── [Loaded] keys=7
```
```go
func OpenFile(name string, flag int, perm FileMode) *File cant grows Opened {
	fd := try open(name, flag, perm)
	grow Opened(name: name, flag: flag)
	return newFile(fd, name)
}
```

- **Which functions grow.** A function that asks the system for something outside the memory of the program: a file or a directory that is opened, made, removed, renamed, read, written or closed; a connection that is dialled, accepted, read, written or closed; a name that is looked up; a program that is started, and its end; a thread that is started, and its end; a signal that arrived.<!--VR-1719--> And a function that ends a step of a protocol: a handshake of TLS, a chain of certificates that was checked, a request or a response of HTTP that was sent or received, a redirect.<!--VR-1720--> The tools grow what they did for their user (§25).<!--VR-1721-->
- **Which do not.** A function that works on memory alone grows nothing: `strings`, `bytes`, `strconv`, `unicode`, `math`, `sort`, `slices`, `maps`, `regexp`, the packages under `encoding`, `compress`, `hash` and the arithmetic of `crypto`, and the formatting of `fmt`.<!--VR-1722--> Reading the program's own state from the system is no outcome either: a clock, the environment, the id of the process, random bytes, what `Stat` says of a file.<!--VR-1723--> And six packages never grow, because the tree stands on them: `runtime`, `mem`, `sync` (with `sync/atomic`), `destiny`, `testing` and `unsafe`.<!--VR-1724--> A leaf takes memory and a lock; an allocator or a lock that grew a leaf would call itself. So the thread of a `sync.WaitGroup` has no leaf, and neither have the threads of the timers, which only wait and run the function of `AfterFunc` (§10.2).<!--VR-1725-->
- **Once, where it happens (P62).** The outcome is grown by the function that calls the layer of the runtime (§16.6), behind the call, when it succeeded.<!--VR-1726--> A function that only calls such functions grows nothing of its own: it is a step in the routes of their leaves.<!--VR-1727--> `ReadFile` has no outcome;<!--VR-1728--> `ReadFile->Open->OpenFile.Opened` says that it opened a file.<!--VR-1729--> (A deferred function literal is a step of a route, as any function literal: the file of `ReadFile` is closed at `ReadFile->ReadFile.func1->File.Close.Shut`.) Where two layers of the library do the same thing, the lower one grows: `tls.Conn.Read` grows nothing, and the connection below it grows the bytes that went over the wire.<!--VR-1730-->
- **A failure is no outcome.** A call that fails is an error with its route (§9), and nothing is grown for it.<!--VR-1731--> The owner confirmed this on 2026-12-12, and that a write to the standard output is an event like any other write to a file (O47).
- **Names.** An outcome is named after what happened, as a word of the past: `Opened`, `Read`, `Written`, `Closed`, `Removed`, `Renamed`, `Dialed`, `Accepted`, `Resolved`, `Started`, `Exited`, `Joined`, `Sent`, `Received`, `Redirected`, `Verified`.<!--VR-1732--> A name stands after `cant` or after `grows` (§10.1), so a `Close` whose error is the tag `Closed` grows `Shut`: `File.Close.Shut`.<!--VR-1733--> The names, the parameters and the results of Go's functions stay;<!--VR-1734--> the `grows` list is all that a declaration gains, and `portcheck` does not count it (§17.1).<!--VR-1735 front-->
- **Values (P62).** They say which thing and how much: the name of a file as the program gave it, the address of the other side, a number of bytes, a status, a method, an exit code.<!--VR-1736--> By the language a value is a bool, a number, a string or a tag, and never a pointer (§9.2);<!--VR-1737--> a string is copied into the tree.<!--VR-1738--> A value is never content: not the bytes that were read or written, not a key, a password or a secret of a session, not a header or a cookie, not the query or the user of a URL, not the arguments of a program that is started, not a value of the environment.<!--VR-1739--> A recording is a file that leaves the machine (§10.3, `Dump`), and whoever reads it must not find in it what the program was trusted with. A handle of the system (a descriptor, the id of a process) is no value either: it names nothing to a reader and differs from run to run.<!--VR-1740-->
- **What it costs.** Without a tree in `context.fate` a `grow` statement is one comparison with nil, and its values are not worked out (§10.4);<!--VR-1741--> `-no-fate` takes the statements out.<!--VR-1742--> With a tree, a program that reads and writes much grows many leaves: `tree.Without(os.File.Read.Read)` cuts them out of a tree, and a second call of `Without` the writes (each gives a new tree, which is freed), and a function stops the recording below itself with `context.fate = nil` (§10.2).
- **The threads of the library** (the thread of a connection of an HTTP server) record with the tree of the function that started them, and their routes start where that function's would (§10.2).<!--VR-1743--> `Server.Free` ends them before it returns, so that a tree may be freed behind it;<!--VR-1744--> `Serve`, `ListenAndServe` and their forms with TLS that are functions of `net/http` free their server so.<!--VR-1745--> `Server.Close` and `Server.Shutdown` do not wait for those threads, as Go's do not wait for its goroutines: a handler may call them, on the thread that they would wait for.<!--VR-1746--> `Close` cancels the tokens of the handlers and breaks the connections off, `Shutdown` waits until no connection has a request and closes them, and the threads may still run when either returns.<!--VR-1747-->
- **`Dump` and `Load` record nothing below themselves:** the writer or the reader that they are given would grow leaves on the tree that is being written.<!--VR-1748-->
- **Every outcome has its test,** as the ledger asks of every package (§15): a test that records, does the thing, and asks the tree for the route.<!--VR-1749 front--> They are in `varemara_outcomes_test.vare` of the package. The `PORT.md` of a package has a section "Outcomes": the outcomes with their values, and the functions that call the layer and grow nothing, each with its reason. `go run ./cmd/portcheck -outcomes <import path>` prints an exported function that calls the layer, grows nothing and is not in that list, an outcome that the list of outcomes lacks, a row of that list without its `grow` statement and a function that is listed as growing nothing and grows;<!--VR-1750 front--> a package is in order when it prints nothing.<!--VR-1751 front--> It asks what the body of a function calls and no further, and for the packages that never grow it prints a `grow` statement only.<!--VR-1752 front--> `std/PORT-TEMPLATE.md` has the form of the two tables.

### 17.6 Asynchronous I/O (O60, P78, M72)

The first use is TCP on hosted systems. A server can keep one accept pending, start a read for each accepted connection, send just the bytes read and start the next read when the write completes. While one peer is silent the same thread can serve the others.

- **Ownership.** `async.New(config, a)` creates a `*Loop` using `a` (default `context.allocator`). One caller thread owns the loop, submits work and collects results. Only `Wake` and `Cancel` may be called from other threads. The loop starts no scheduler or background thread and requires no new language syntax.<!--VR-3510-->
- **Capacity.** `Config.MaxConnections` and `MaxOperations` bound live connections and outstanding operations, including results awaiting collection. A handle identifies its loop, slot and generation. Reject a stale or foreign handle without touching its replacement. A full queue rejects new work with `QueueFull` and leaves room to cancel, close and drain. A pending accept waits for a free connection slot.<!--VR-3511-->
- **Submission.** `Listen(network, address, options)` creates a listener. `Accept(listener)`, `Connect(network, address)`, `Read(conn, dst)`, `Write(conn, src)` and `Close(handle)` return an operation ID or fail through `cant`. Use numeric TCP addresses. Failure to submit produces no completion. Every accepted operation produces exactly one terminal completion, even for an immediate result, cancellation or close. A connection can have one read and one write in progress together. A second operation in the same direction fails with `Busy`.<!--VR-3512-->
- **Collection.** `Poll(dst)` and `Wait(dst)` fill a nonempty slice of `Completion` and return the count. Only `Wait` may sleep. `Wake` interrupts it, including a wake just before sleeping, and may give a count of zero. Each result carries `ID`, `Kind` (`AcceptDone`, `ConnectDone`, `ReadDone`, `WriteDone` or `CloseDone`), `Conn` and byte count `N`. Call `Completion.Check()` once before reusing the entry. It consumes the result and delivers any operation error through `cant`. A failed accept or connect gives no live connection. A failure of the wait itself leaves accepted work owned by the loop.<!--VR-3513-->
- **Bytes.** `Buffer(conn)` lends the loop's buffer of `Config.BufferSize` bytes until close. A caller may also supply its own slice. For an accepted operation the storage must remain live and the caller must leave the submitted bytes alone through completion. Concurrent reads and writes need disjoint storage. A read returns available bytes, with `EOF` on a subsequent read when the stream ends. A write succeeds for the whole slice or fails with `written` in its metadata (§17.1).<!--VR-3514-->
- **Close.** Once close is accepted, refuse new work on the handle. Finish pending operations before reporting the close. Do not reuse memory or a descriptor until the system has stopped accessing it. After other callers have stopped, `Loop.Free` cancels and drains outstanding work, consumes unclaimed results, closes remaining handles and returns the loop's memory.<!--VR-3515-->
- **Cancellation.** Capture the submitting call's `context.cancel` (§17.3). Set the system wait timeout from the earliest deadline. `Cancel(id)` and token cancellation wake the loop. Cancellation can race with success and does not release a buffer. Preserve a completed result. Otherwise report cancellation, deadline expiry or closure once. Cancellation of the collecting call stops its wait without cancelling unrelated submissions.<!--VR-3516-->
- **Routes.** Keep the submitter's place (`here`, §8.4), allocator, token and fate through completion. Use `resume` and restore those fields when reporting the result. The allocator, token source and tree must outlive their uses. Temporary memory belongs to the executing thread. Grow the corresponding successful network outcome once (§17.5), with no leaf for queueing, readiness, polling or a failed operation.<!--VR-3517-->
- **Systems.** A reference implementation uses `Poll` on sets of sockets. Use `epoll` on Linux and Android, `kqueue` on macOS and iOS, and completion ports (IOCP) on Windows. A readiness notification prompts another nonblocking attempt. Only the result of the operation reaches the caller. An unsupported target reports `Unsupported` at creation.<!--VR-3518-->
- **Linux.** Automatic selection tries `io_uring` and falls back to `epoll` at initialization if unavailable (§18, M72, question 2531). An explicit backend selection never falls back. Both have the same completion rules. Never resubmit accepted work on another implementation. `Loop.Backend()` reports the selected implementation.<!--VR-3519-->

### 17.7 Asynchronous HTTP and fallible handlers (O60, P79, M73)

The HTTP application registers routes with `net/http`. For example, a server with `Async: &http.AsyncConfig{Workers: 2, HandlerWorkers: 8}` runs two I/O loops and shares eight handler threads across them. Idle keep-alive connections occupy no handler threads.

- **Opt in.** A nil `Server.Async` keeps the existing server, including its threading, TLS and HTTP/2 behaviour. With `Server.Async` pointing to an `AsyncConfig`, `ListenAndServe` and `Serve` on a TCP listener use §17.6 for plain HTTP/1.1. Incompatible listeners, explicit protocol selections and TLS entry points fail before serving. Never downgrade a TLS request or silently change execution mode.<!--VR-3520-->
- **Requests.** Preserve `Handler`, `ServeMux`, `Request` and `ResponseWriter` semantics for ordinary requests. Keep header limits, timeouts, framing, keep-alive and response order across fragmented and pipelined input. `Server.MaxConns` applies across all loops. A positive `AsyncConfig.MaxBodyBytes` bounds the decoded request body, including chunked input. Reject excess with 413 before dispatch or close if the response has begun.<!--VR-3521-->
- **Workers.** `Workers` counts I/O loops and defaults to one. In the default async mode `HandlerWorkers` counts separate handler threads shared by the server and defaults to the number of loops. Each connection stays on one loop. Queue ready requests within a fixed limit. When full, pause admission or send 503 before committing a response. Apply backpressure to slow writes. One blocking handler must leave the I/O loops free to serve other connections.<!--VR-3522-->
- **Inline.** With `Inline` set, run the handler on the owning loop with a fully buffered request and bounded response storage. In this mode zero `MaxBodyBytes` selects 1 MiB and `HandlerWorkers` must be zero. Handlers must return without blocking. Do not offer optional interfaces that would require blocking the loop. Keep output bytes until their write completes, even after the handler returns.<!--VR-3523-->
- **Registration.** In either server mode, `ServeMux.HandleCant(pattern string, f func(ResponseWriter, *Request) cant)` follows `HandleFunc` for matching, conflicts and ownership. On success it behaves like an ordinary handler. Existing `Handle` and `HandleFunc` calls keep their signatures and behaviour.<!--VR-3524-->
- **Failure.** If the registered handler fails before committing a final response, discard unsent output and call `Server.ErrorHandler` of type `func(ResponseWriter, *Request, error)` once with the original borrowed error (§9.6). Without a hook, including a standalone mux, send a generic 500. After commitment terminate the affected response without writing a second status. Preserve the error route for diagnostics. A panic still follows §22.10.<!--VR-3525-->
- **Lifetimes.** A handler borrows its request and writer until it returns. Propagate the serving route and fate, use `Server.Memory` for handler allocations and a child cancellation token for each request. Cancel on disconnect or forced close. Preserve the distinction between `Shutdown` (drain), `Close` (interrupt) and `Free` (wait for workers and release storage). Neither cancellation nor timeout permits recycling a request still in use.<!--VR-3526-->
- **Outcomes.** Keep the existing HTTP `Received` and `Sent` events and the handler's route between them (§17.5). Record a sent response only after successful transmission. Keep payloads, headers and query data out of outcomes. Reuse buffers where useful and measure allocations with and without recording. There is no allocation quota for an application handler.<!--VR-3527-->

### 17.8 Native services for GUI libraries (O61, P80, M74)

**Planned after M73.** A window system can deliver input on its own thread while workers load images. A worker can wake the window thread without taking over its event loop. M72–M73 have priority. The lifetime of a window and its event source is independent of the TCP loop in §17.6.

- **Thread identity.** On native hosted targets `thread.CurrentID()` returns a comparable `thread.ID` of the calling OS thread, including at a callback from C. The ID is stable while that thread lives and distinct across live threads of the process. The system may reuse it after exit. Comparing IDs grants no right to use a destroyed object.<!--VR-3528-->
- **Loading.** On Linux, macOS and Windows `dynlib.Open(path, a)` owns one reference to the library at the given absolute path. `Lookup(name)` returns a symbol borrowed from that open library. Reject embedded zero bytes, report load and lookup failures separately through `cant`, and leave the library usable after a failed lookup. `Close` releases the reference and its storage. The caller must finish calls and unregister callbacks before closing.<!--VR-3529-->
- **Calls.** A binding supplies a C adapter with the exact native prototype for each call through a symbol. Pass the address to that adapter under §14.1. The binding is responsible for matching the prototype. Use `//vare:export` and `unsafe.FuncAddr` for callbacks. The callback receives the empty context of §13.2 and handles errors locally. Keep user data alive until unregistration has completed and all callbacks have returned.<!--VR-3530-->
- **Mapped files.** The Unix subset of `syscall` supplies `Mmap` and `Munmap`. A successful mapping owns a region independently of the file descriptor. Views borrow it. Unmap the complete region once, after its last reader or writer. Reject invalid lengths, overflowing ranges and misaligned offsets before mapping. A failed unmap leaves the region owned by the caller.<!--VR-3531-->
- **Descriptor transfer.** Support ancillary data for Unix sockets, including `UnixRights`, `ParseSocketControlMessage` and `ParseUnixRights`. The sender keeps its descriptors. The receiver owns each received descriptor, sets close-on-exec and closes every descriptor it received on a rejected or truncated transfer. Reuse `net.UnixConn` message I/O where it applies.<!--VR-3532-->
- **Waiting.** On Linux `syscall.Poll` borrows an array of descriptors for the duration of a wait. It can wait on a native event descriptor and a wake descriptor together with a finite timeout. A wake signalled just before waiting is observable. Signals may coalesce. Drain the wake source before sleeping again and preserve the original deadline across interruptions. Stop waiters before closing the wake source.<!--VR-3533-->
- **Failures and recording.** Follow §§9, 17.1 and 17.5. Record a successful external effect once at the system boundary, including acquiring and releasing libraries and mappings. Identity checks and readiness observations produce no event. Omit addresses, descriptor numbers and buffer contents from recorded values.<!--VR-3534-->

### 17.9 Assets, text and images (O61, P81, M75)

A package can ship fonts, icons, licence texts and shader sources with its executable. A layout engine can measure advances in fractions of a pixel and request text runs in display order. Glutter owns font selection, shaping, line breaking, glyph caches and rendering.

- **Asset selection.** Each `//vare:embed` (§4.5) names one regular file relative to the declaring file's directory. Use a slash-separated literal path. Reject empty, absolute, missing or duplicate paths within a declaration, empty components, `.`, `..`, backslashes, symlinks and crossings into another module. Only selected source files contribute assets. A string takes one path. An `embed.FS` takes one or more directives.<!--VR-3536 front-->
- **Asset data.** Preserve every byte, including zeros and invalid UTF-8. A string views immutable storage for the lifetime of the loaded program or library. `embed.FS` is a read-only `io/fs.FS` with implied directories, sorted entries and the path rules of `io/fs`. A mutable `ReadFile` result is a copy owned by the caller's allocator. Reading embedded data requires no host file and grows no file outcome.<!--VR-3537-->
- **Rebuilds.** The selected relative paths and file contents participate in build and test cache keys. Use the same input snapshot for hashing and emission. Builds from different checkout roots with identical inputs have the same asset data. A project exported by `varemara transpile` carries that data and builds without the original files.<!--VR-3538 front-->
- **Fixed point.** `math/fixed` follows `golang.org/x/image/math/fixed` for signed 26.6 pixel coordinates, points and rectangles, including multiplication, floor, ceiling and rounding at negative half pixels.<!--VR-3539-->
- **Text direction.** `unicode/bidi` follows `golang.org/x/text/unicode/bidi` for rune properties, paragraph and line ordering, base direction and directional runs. Use the Unicode version of `std/unicode`. Preserve the source indices of each run and document which indices count runes and which count bytes. Run views expire when their owning ordering is freed or replaced.<!--VR-3540-->
- **Hashing.** `hash/maphash` supports seeds, byte and string hashing, incremental writes and `Comparable`. Equal keys hash alike under the same seed within a process. Resolve collisions by comparing keys. Hashes have no persistent meaning across runs.<!--VR-3541-->
- **Animation.** `math/rand/v2` supplies the reproducible `NewPCG` stream and seeded `Rand` operations of Go. State belongs to the caller. NewPCG returns a value and New borrows the source. Write the generic bounded draw as `rand.N(&r, bound)` (§5).<!--VR-3542-->
- **User directories.** `os/user.Current` supplies the current user's account and home directory on Linux, macOS and Windows. It reports lookup failures through `cant`. Each call returns an independent snapshot (§17.1). Release it with `User.Free`.<!--VR-3543-->
- **Scaling.** Extend `image/draw` with the scaling operations of `golang.org/x/image/draw`, including `CatmullRom`. Match its clipping, source bounds, alpha and `Src` and `Over` behaviour. Existing `Draw` and `DrawMask` retain their contracts.<!--VR-3544-->
- **Decoding.** `image/bmp`, `image/webp` and `image/tiff` follow the corresponding `golang.org/x/image` decoders and register with `image`. Support `DecodeConfig` and `Decode`. Check dimensions and size arithmetic before allocating, release partial results on failure and follow the ownership rules of the existing image decoders.<!--VR-3545-->

### 17.10 Host interfaces and the toolkit boundary (O61, P81, M76)

The standard library provides reusable services. A separate Glutter module owns widgets and their state, platform event loops, GPU and software backends, accessibility, input methods and desktop services. It can use owned handles with generation checks for stale references and release resources explicitly. Temporary frame storage expires only after its consumers finish. These choices require no garbage collector or additional scheduler.

- **Browser values.** On `js/wasm32`, `syscall/js` uses §14.6 imports and the host of §23.1. Provide global and property access, function and method calls and bounded byte copies in both directions. Keep null and undefined distinct. Turn host exceptions into tagged failures. Release owned host references explicitly and reject stale handles after reuse. A returned `Value` owns one reference, except for undefined and null. Copies borrow the same reference. Use `ValueOf(v)` to retain another independently. `Release` retires the reference. Calls and setters borrow their Value arguments. A stale or foreign reference fails with InvalidValue. On other targets browser operations report Unsupported.<!--VR-3546 c-->
- **Host callbacks.** A browser callback stays registered until removed. Release its retained function and user data after the last in-flight invocation. An event queued for a removed callback cannot reach its replacement. Return control to the browser between events. Preserve the single-threaded rules of §23.1 and the existing `run` and `load` interfaces. FuncOf clones a synchronous function. It lends the receiver and arguments until the call returns. Failures throw an Error with the tag. Func.Release prevents further delivery. The host operation dispose(lib) retires remaining registrations and references.<!--VR-3547 c-->
- **Native hosts.** Existing §14 imports and exports and §23.3 libraries remain usable without loading a library dynamically. Mobile hosts can pass events and opaque user data through the C ABI. An exported function starts with an empty context on the calling thread. Only the owner thread consumes queued UI events. A host must stop delivery and drain callbacks before disposing their storage.<!--VR-3548-->

## 18. Milestones

Version 0.1 is the whole language on the C backend with tier 1 of the library. Version 0.2 adds the native backend and freestanding programs. Versions 0.3 to 0.5 are tiers 2 and 3 of the library. Version 0.6 is SIMD: in the language, and then in the library; 0.6.1 has what the owner's answers of 2026-12-12 change in what was published (§26), and 0.6.2 the outcomes of the library. Versions 0.6.3 to 0.10 are the additions to the language (§24), more of the library, and the tools (§25). Versions 0.11 to 0.13 are the evidence of §22: that the compiler does what this document says, in a form that an assessor can read. Versions 0.14 and 0.15 are the first other systems of §23, Android and arm64. Versions 0.16 and 0.17 are WebAssembly, RISC-V and Windows. Versions 0.18 and 0.19 cover macOS and iOS on a Mac. The next planned bases, 0.20 through 0.23, cover the C projects of §16.8. The alpha and qualification rules in `IMPLEMENTATION.md` rule 14 apply.

**The order (O41, O53, O54, P71, P72, P73).** The rows are in the order of the work. Until 2026-12-12 the evidence (M27 to M33) and the first other systems (M34 to M36) stood before the additions to the language and the tools (M37 to M45); the owner put the language and the tools first. A milestone kept its number, so M37 stands before M27. M53 was added on that day: its number is the next free one, and it stands before M26.

| | Milestone | Ends with |
|---|---|---|
| M0 | Skeleton | the module, the layout, `scripts/fetch-reference.sh`, a command that prints its version |
| M1 | Front end | lexer and parser for all of §4 to §7, with diagnostics |
| M2 | Checker | names and types for functions, structs, control flow and basic types |
| M3 | First programs | the lowered form, the C backend, packages and imports, the start of the runtime on the C library's layer; a `hello` with `println` builds with gcc and clang and runs under the sanitizers |
| M4 | Types of a program | methods, interfaces, `any` and type switches, `...` and default parameters, function values and closures, strings |
| M5 | Memory | `context`, allocators with and without a named allocator, `new`, `make`, `free`, `defer`, dynamic arrays, maps, `clone`, the package `mem` |
| M6 | Generics | type parameters of functions and types, constraints, working out type arguments |
| M7 | Routes and errors | frames, `cant`, `fail`, `try`, error values, tags of interface methods, route literals and their check, `varemara cant`; example 3.1 runs |
| M8 | Tests | `varemara test`, leak reports, the check that every tag has a test; the tests of `rm4n0s/errors` ported |
| M9 | Threads | `here` and `resume`, the packages `thread` and `sync` on pthreads; routes across threads |
| M10 | Outcomes | `grows`, `grow`, `branch`, `context.fate`, `-no-fate`, the packages `encoding/json` (its core) and `destiny`; the tests of `rm4n0s/destiny` ported |
| M11 | Library, tier 1 | the packages of tier 1, each ported from Go with its tests |
| M12 | 0.1 | calling C (§14.1, §14.2), the examples, a guide for AI coding assistants, the release |
| M13 | Native: first programs | the executable file, the instructions of x86-64, the assembler, the native backend for integers, calls and control flow, the Linux layer; `hello` runs without a C compiler, and the tests compare both backends |
| M14 | Native: the language | every test program of M3 to M11 without threads gives the same with both backends; parallel builds and the cache |
| M15 | Native: threads and the heap | `clone` and `futex`, the runtime's own heap, files and time through system calls; the thread tests pass with both backends |
| M16 | Object files and C | object files, calling C from native code, linking through the C compiler, `.s` and `.c` files with both backends |
| M17 | Freestanding | the target with both backends, `//vare:export`; example 3.6 boots in an emulator |
| M18 | 0.2 | the native backend is the default; measurements of compile time against the C backend; the release |
| M19 | Library, tier 2 | the packages of tier 2; the command that reads destiny's recordings; release 0.3 |
| M20 | Networking | `cancel`, sockets in the layer to the system, `net`, `net/netip`, `net/url`, `mime`, `net/textproto` |
| M21 | Cryptography | hashes, MACs, ciphers, random numbers, key exchange, signatures, certificates |
| M22 | TLS and HTTP | `crypto/tls` (1.3 and 1.2), `net/http` (HTTP/1.1 client and server); release 0.4 |
| M23 | The rest of tier 3 | `log/slog`, `html`, `database/sql`; release 0.5 |
| M24 | SIMD | the vector types of `simd` with both backends, the package `cpu`, `//vare:cpu`, `-cpu`, `-no-simd`; every vector program gives the same four ways: C and native, with vectors and as loops |
| M25 | SIMD in the library | benchmarks; the functions of §17.4 with a SIMD version, each tested against the code ported from Go and measured; release 0.6 |
| M53 | What the owner's answers change | the fixes of §26 in what M0 to M25 published: a panic for a nil map that is a parameter; a method that cannot fail in an interface that can, and the library without the `cant` that nothing needs; `written` on a failed write of a file; a walk whose function gets the error; two more diagnostics of `return`; `free` of a string; the compiler without the tests of the library; release 0.6.1 |
| M26 | Outcomes of the library, and JSON | the functions of the library that touch the outside grow outcomes; a command that checks it; an error, a leaf and a tree as JSON and back; the rules in the two guides; release 0.6.2 |
| M37 | Small things of the language and of its tests | `min`, `max`, `clear`, `init`; test files of another package (`package x_test`); the lock of `varemara cant` |
| M38 | Embedding | embedded fields and their methods, and the API of the library that had waited for them |
| M39 | Complex numbers | the two types, their arithmetic, `math/cmplx` |
| M40 | Reflection | the package `reflect`; release 0.7 |
| M41 | More of the library | `text/template`, `html/template`, `encoding/xml`, the `image` packages, `os/signal`, `net/http/cookiejar`, HTTP/2; the calls of `os` that take a directory, with `os.Root`; a pool of threads; release 0.8 |
| M54 | Memory diagnostics | bounded release history and precise reasons for invalid frees and resizes (§27.1) |
| M55 | Memory source locations | allocation, release and invalid operation sites on both backends (§27.2) |
| M42 | Tools for source code | the front end in Varemara (`vare/...`), compared with the compiler's; `varemara fmt`, `vet`, `doc`, and fuzzing, written in Varemara |
| M56 | Local memory checks | the first checks of lifetimes in `varemara vet` (§27.3) |
| M57 | Control flow and aliases | follow allocation identities, views and block cleanup through a function (§27.3) |
| M58 | Allocator-aware sanitizing | detect invalidated storage in arenas and opt-in buffer allocators (§27.4) |
| M59 | Ownership contracts | optional annotations, an audit of missing contracts, library examples and a review of remaining risks (§27.5–6) |
| M43 | Debuggers and profiles | debug information of the native backend; profiles of time and of memory |
| M60 | Possible routes | a bounded inventory of error and outcome tags, routes, source locations and uncertain paths (§28.1–2) |
| M61 | Test evidence | test and subtest attribution for execution and explicit assertions on both backends (§28.3) |
| M62 | Coverage reports | `varemara routes`, package and function summaries, missing checks, versioned JSON and interactive HTML (§28.4–5) |
| M63 | Coverage policy, and `varemara routes` | thresholds, comparison between commits, integration tests, examples and costs (§28.6–7); then the name, the roots, the open calls and the reports that the owner changed (§28.9) |
| M64 | Standard library audit and repairs | run tracking, sanitizers, ownership analysis and route coverage across `std/...`, fix defects, add tests and repeat the audit (§28.8) |
| M44 | Dependencies | `vare.mod` with what a module needs, `vare.sum`, `varemara get`; release 0.9 |
| M45 | Editors and the playground | `varemara lsp`, what an editor needs, `varemara play`; release 0.10 |
| M27 | Requirements and coverage | every rule of this document has an identifier and its tests, for each backend; the coverage of the compiler has a floor; `-cover` measures statements, decisions and MC/DC of a Varemara program; release 0.11 |
| M28 | Strict C | `-strict-c`: the rules SC-1 to SC-12, a test for each, and the list of exceptions |
| M29 | The checked mode | `-checked` and the documents of its shapes; every encoding against two other tools; random programs compared every way, and a reducer; the mutants of the backends |
| M30 | Translation validation | `varecheck` shows, function by function, that the machine code and the C do what the lowered form says, and `-checked` fails on what it cannot show; release 0.12 |
| M31 | The safety profile | the rules SP-1 to SP-11, the panic handler, the stack of a program, the file for timing tools, MC/DC of the runtime |
| M32 | The supply chain | the same bytes from the same inputs; what built the compiler; the manifest of a build; checksums and the owner's signature; two Go toolchains compared |
| M33 | The evidence together | the compiler under bad conditions, the known issues, the manual, one script that runs every check; release 0.13 |
| M34 | Targets | files for one system or processor, by their names and by tags of a build; the numbers of each system in the runtime; cross builds through C; libraries with a header (`-lib`) |
| M35 | Android | programs and libraries for Android through the NDK, tested on a device over `adb`; an app that loads a library; release 0.14 |
| M36 | Native: arm64 | the instructions of arm64, the native backend for Linux and Android on arm64, vectors with NEON, and for arm64 what M40 to M43 built for x86-64 (the debugger, the profile, signals, calls through `reflect`); release 0.15 |
| M46 | WebAssembly | a word of 32 bits; modules for WASI and for a web page; release 0.16 |
| M47 | RISC-V | the native backend for Linux on RISC-V of 64 bits |
| M48 | Windows | programs and libraries for Windows through C, tested under Wine |
| M49 | Native: Windows | the native backend for Windows, with executables that the compiler writes itself; release 0.17 |
| M65 | Validation performance and infrastructure | internal milestone included in release 0.17 before M50 |
| M50 | macOS | on a Mac: the compiler and its tests on macOS, the layer over the system's library, the whole library through C |
| M51 | Native: macOS | the native backend on a Mac, with executables that the compiler writes and signs itself; release 0.18 |
| M52 | iOS | libraries for an app and programs for the simulator, through C and natively; an app that calls a library; release 0.19 |
| M66 | Sources and C translation units | measure the old backend, map files, assign definitions and derive header dependencies, included in M68 |
| M67 | Readable C11 | names, control flow, comments, source mapping and separate compilation, included in M68 |
| M68 | Independent C projects | export editable sources and build them offline with CMake, base 0.20 |
| M69 | Fast C builds | bounded parallel jobs and persistent incremental builds, base 0.21 |
| M70 | Fast release programs | measure and tune optimized builds, including optional link-time optimization, base 0.22 |
| M71 | Checked C projects | strict C, independent validation of the whole project and completion of the migration, base 0.23 (alpha only) |
| M72 | Asynchronous TCP I/O | `io/async` and its system implementations (§17.6), included in M73 |
| M73 | Asynchronous HTTP | optional HTTP/1.1 loops and fallible handlers (§17.7), base 0.24 (alpha only) |
| M74 | Native services | thread identity, dynamic libraries, Unix mappings and native events (§17.8), included in M76 |
| M75 | Assets, text and images | embedded files, layout primitives, data utilities, scaling and decoding (§17.9), included in M76 |
| M76 | Host interfaces | browser bridge and integration tests for native and web hosts (§17.10), base 0.25 |

**Release boundaries (O60, O61).** Qualification of v0.23.0 is cancelled. Publish M72 with M73 as a v0.24.0 alpha before starting M74. Publish M74–M76 as a v0.25.0 alpha. Then qualify all accumulated changes on the exact v0.25.0 stable candidate with a fresh full run under rule 14.

## 19. Open after this draft

- For the evidence of §22: the rules that have no test yet, which `docs/qualification/open.tsv` lists with the reasons (most of them were written before a test had to name its rule, step 27.6); the check of a signature, which needs the first signed release (O31); and the entries of `docs/QUESTIONS.md` that the owner has not answered. No entry of `KNOWN-ISSUES.md` is open.
- For the evidence of §22: a second processor for the validator when the native backend has one; vectors in the checked mode; a proof, in place of tests, that the lowered form means what the source means; and a way to sign the tags of the steps, which an assistant makes and so cannot sign (O31).
- Whether a pass-through function may list the functions whose errors it passes on (`cant f2, f3`), checked by the compiler; and declared, typed metadata per tag. The owner left both open on 2026-12-12 (O48): each is a design with more than one reasonable answer, and waits for examples.
- For §23.1, the [target table](GUIDE.md#other-systems) records which programs ran on the Mac and which ones still need a runner or toolchain. A signed app on a physical iPhone and the full comparison of all targets under §22 remain open.
- Of §23: a package for the screen of a phone; Android of 32 bits; the native backend for a Mac with an Intel processor; freestanding programs for arm64; the checked mode of the native backend for arm64; watches and television boxes.
- Vectors of 512 bits (AVX-512) and of a length that the processor decides (SVE, RISC-V).
- `goto` and `recover`, the two things of P14 that are still out.
- Of the owner's answers (§26): the synchronous paths of `net/http` and `net` keep their threads. See §§17.6–7 for the planned alternative. A lock for the tree of `varemara grows` and the other packages of Go's tests that could move to an outer test package remain open.
- Asynchronous TLS, HTTP/2, streaming, files and DNS remain separate proposals. M74 follows M73 directly. The synchronous APIs remain available throughout.
- Of §24 and §25: making types and functions while a program runs (`reflect.MakeFunc`); a registry or a proxy for modules; a playground on the internet, which is the owner's to run; an extension for an editor.
- Of §23: a native backend for WebAssembly, and threads there; Windows on arm64; vectors of RISC-V; a test of Windows on Windows itself.
- HTTP/3, and making certificates (`x509.CreateCertificate`).
- Keys that a quantum computer does not break (`crypto/mlkem`) in `crypto/tls`, which waits for somebody who needs it.

## 20. Differences from the two libraries

| Library | There | Here |
|---|---|---|
| `errors` | a tag is a string; a constant by convention | a tag is declared by a signature |
| `errors` | `HasRoute` matches any substring | whole names (P7) |
| `errors` | a message can be formatted | a constant; data is metadata (P2) |
| `errors` | a foreign error is wrapped and kept as `OriginalErr` | there are no foreign errors; a C code is metadata (P6) |
| `errors` | a stack frame has the line of the call | the line of the function (P19) |
| `errors` | `Async` carries a route to a goroutine | `thread.Start` does |
| `destiny` | the tree is passed down as an argument | it is in the context |
| `destiny` | `Here` sets the root | assigning `context.fate` does |
| `destiny` | `Fork` to a later moment keeps the functions that dispatch | `resume` leaves them out (P9) |
| `destiny` | a tag is a string, the same from any function | a tag belongs to a function; questions by name (`Tagged`, `TagCounts`) put equal names together |
| `destiny` | metadata holds any value | bool, integer, float, string, tag |

## 21. Representation (P32)

Both backends and the runtime use these layouts.<!--VR-1753--> A word is the size of a pointer:<!--VR-1754--> 8 bytes, and 4 bytes for a target of WebAssembly (§23.1).<!--VR-3364--> Names are those of the package `runtime`.

| Value | Layout |
|---|---|
| `string` | `data *byte`, `len int` <!--VR-1755--> |
| `[]T` | `data *T`, `len int`, `cap int` <!--VR-1756--> |
| `[dynamic]T` | `data *T`, `len int`, `cap int`, `alloc mem.Allocator` <!--VR-1757--> |
| `map[K]V` | one pointer to a `runtime.Map`, nil for a map that is empty and has no memory yet <!--VR-1758--> |
| an interface, `any` included | `tab *Itab`, `data unsafe.Pointer`; nil is two zero words <!--VR-1759--> |
| a function value | `code unsafe.Pointer`, `env unsafe.Pointer` <!--VR-1760--> |
| `error` | one pointer: to an `ErrorRecord`, or, with its lowest bit set, to a `Site` (the reduced error of §9.4) <!--VR-1761--> |
| `tag` | `*Tag` <!--VR-1762--> |
| `route` | as `string` <!--VR-1763--> |
| `place` | `*Place` <!--VR-1764--> |
| `complex64`, `complex128` (§24.5) | two floats, the real part `re` first and then the imaginary part `im`: as the struct `struct{ re, im float32 }` (size 8, alignment 4) and `struct{ re, im float64 }` (size 16, alignment 8) <!--VR-1765--> |
| a vector, `simd.F32x4` (§5.4) | its elements in their order, element 0 at the lowest address; size and alignment are those of the whole, 16 or 32 <!--VR-1766--> |
| a mask, `simd.Mask32x4` | as a vector of as many unsigned integers of that size, each with all its bits set or with none <!--VR-1767--> |

The sizes in bytes, for the two words:<!--VR-3365 front-->

| Type | a word of 64 bits | a word of 32 bits |
|---|---|---|
| `int`, `uint`, `uintptr`, `*T`, `unsafe.Pointer`, `map[K]V`, `error`, `tag`, `place` | 8 | 4 <!--no rule--> |
| `string`, `route`, an interface, a function value | 16 | 8 <!--no rule--> |
| `[]T` | 24 | 12 <!--no rule--> |
| `[dynamic]T` | 40 | 20 <!--no rule--> |

The address of each is a multiple of the word. Every other type has the same size and the same alignment for both: an `int64`, a `uint64` and a `float64` stand at a multiple of 8 also where a word has 4 bytes, as C has them for WebAssembly. A number in bytes elsewhere in this document that follows from the word is the one for 64 bits.

A `runtime.Map` is two blocks of the allocator that the map holds: a header, and a block with an index table followed by the entries.<!--VR-1768--> The entries stand in the order in which their keys were added;<!--VR-1769--> each is a sequence number, the key and the value.<!--VR-1770--> The index table has a number of 64 bits for each of its places: the high half of the hash of a key and the position of the entry of that key.<!--VR-1771--> The hashes are seeded (§5, `std/runtime/hash.vare`): four words of random bytes that `rt0` takes with `getrandom`, without waiting, before the variables of the packages get their values, and constants where there is no operating system.<!--VR-1772--> An entry that is deleted keeps its place, marked and empty, until half of the entries are such;<!--VR-1773--> then the others move together, in their order, without a new block.<!--VR-1774--> A block that is full is replaced by one with twice the places.<!--VR-1775--> A range loop keeps its position, the sequence number of the entry that it gave last and a count of how often the entries moved;<!--VR-1776--> when they moved, it finds its place by the sequence number.<!--VR-1777-->

The compiler writes a `runtime.MapType` for each map type: the description of the key type, the sizes of a key and a value, the size of an entry, where the key and the value start in it, and what the address of an entry is a multiple of.<!--VR-1778--> The description of a key type has the functions `Hash` and `Equal`.<!--VR-1779--> `Hash` mixes a number, hashes a string over its bytes, a float by its bits with the two zeros as one, a struct and an array field by field and element by element, and a value in an interface by the `Hash` of its own type.<!--VR-1780--> The process seed (§5) can change the layout of a map’s index table between runs.<!--VR-1781-->

```go
type Type struct { // the description of a type
    Name   string           // the type as Go's reflect writes it, which %T prints: main.Point, []uint8, interface {}, struct { a int }
    Size   uintptr
    Align  uintptr
    Kind   uint8            // bool, int kinds, float kinds, string, pointer, struct, array, slice, dynamic, map, interface, func, error, tag, complex kinds
    Methods bool            // Itabs has one, or Shape has a Ptr: a value may have a method that the program asks for
    Shape  *Shape           // what the type is made of, for fmt and the encoders; nil when the program never prints or encodes it, and for a type that is made of nothing (a number, a string) and needs no Ptr
    Hash   unsafe.Pointer   // func(p unsafe.Pointer) uint64, nil when not comparable
    Equal  unsafe.Pointer   // func(a, b unsafe.Pointer) bool, of the addresses of two values; nil when not comparable, and in a program that compares no interfaces
    Itabs  []*Itab          // for every interface the program asserts to and this type satisfies
}
type Itab struct {
    Iface   *Type
    Typ     *Type
    Methods [n]unsafe.Pointer // in the order of the interface's methods sorted by name; each takes the context, the data pointer, then the method's parameters
}
type Shape struct { // what a type is made of (P17)
    Elem   *Type        // what a pointer points to; the element of an array, a slice, a dynamic array; the value of a map
    Key    *Type        // the key of a map
    Len    int          // the length of an array; the number of methods of an interface type, which has no shape when it has none
    Map    *MapType     // of a map
    Fields []ShapeField // the fields of a struct, in their order
    Ptr    *Type        // of a type T with a name, the description of *T, when *T satisfies an interface that encoding/json asserts to and T does not
    JSON   []ShapeField // of a struct with an embedded field: the fields that encoding/json writes and reads, in the order of their paths; nil for a struct without one
}
type ShapeField struct {
    Name   string  // as the source writes it: for an embedded field the name of its type
    Key    string  // its name in JSON: the one of its tag `json:"name"`, or Name
    Offset uintptr // in the list JSON, in the last struct of Via
    Typ    *Type
    Flags  uint8   // 1 exported, 2 not in JSON (not exported, `json:"-"`, or its name is taken), 4 omitempty, 8 omitzero, 16 the option string, 32 embedded
    Via    []ShapeVia // in the list JSON: the embedded fields to go through to reach the field, outermost first
}
type ShapeVia struct { // an embedded field on the way to a field of an embedded struct
    Name   string  // the name of the embedded field
    Offset uintptr // where it starts in the struct that has it
    Typ    *Type   // its type, a struct or a pointer to one
    Flags  uint8   // 1 exported, 32 embedded
}
type shapeRefl struct { // the shape of a type in a program that reaches runtime.ReflOf (below): a Shape, and behind its fields
    Shape
    Refl *Refl
}
type Refl struct { // what reflect reads of a type besides its shape (§24.6)
    Pkg     string       // the import path of the package of a type with a name; empty for any other type and for the types of the language (int, error)
    Ident   string       // the name of a type with a name, without its package: Point, Pair[int,string], int; empty for any other type
    Flags   uint8        // 1 comparable, 2 a vector (its Kind is the one of an array), 4 a mask (the same)
    Methods []ReflMethod // sorted by name; below
    Fields  []ReflField  // of a struct: one for each of Shape.Fields, in their order
    Func    *ReflFunc    // of a function type
    PtrTo   *Type        // the description of the pointer to the type, for reflect.PointerTo, Addr and New (runtime.PtrOf); nil for a pointer to a pointer, and for a pointer in a program that does not reach PtrOf
    Any     Itab         // the Itab that an interface of the type any holds for a value of this type: Iface nil, Typ the type
    Slice   *Type        // of an array and of a dynamic array: the description of the slice of its elements, for reflect.Value.Slice; nil for any other type
}
type ReflMethod struct {
    Name string
    Pkg  string         // the import path of the package of a name that is not exported; empty for an exported name
    Typ  *Type          // the type of the method as a function without its receiver, which a Value that has the method (reflect.Value.Method) has as its type; written for a method that is not exported and for one of an interface, and, for any other, when the program reaches runtime.MethodFunc
    Func unsafe.Pointer // the function that an Itab holds for the method; nil unless the program asks for a method by its name (below), and for a method of an interface and for one that is not exported
    Full *Type          // the type of the method as a function with the receiver as its first parameter (the type that has the method, T or *T), which reflect.Type.Method gives; written when the program reaches runtime.MethodFull (every program that has a reflect.Type does), for an exported method of a type that is no interface
    Shape uintptr       // the number of the signature of Func among those that a call through reflect has (below); written only in a program that reaches runtime.CallFunc
}
type ReflField struct {
    Tag string // the tag as the source wrote it, without the quotes of the literal and with its escapes read; empty for none
    Pkg string // the import path of the package of a name that is not exported; empty for an exported field
}
type ReflFunc struct { // of a function type, and of the type of a method
    In    []*Type // the parameters; the last of a variadic function is the slice
    Out   []*Type // the results
    Flags uint8   // 1 variadic (the last parameter takes any number of values), 2 cant
    Shape uintptr // the number of the signature of the code of a value of the type among those that a call through reflect has (below); written only in a program that reaches runtime.CallFunc
}
type CallFrame struct { // one call by the address of a function, for reflect.Value.Call (§16.4, §24.6)
    Fn      unsafe.Pointer // the code
    Shape   uintptr        // through C: the number of the signature, ReflFunc.Shape or ReflMethod.Shape; natively not read
    N       uintptr        // the number of words
    Words   unsafe.Pointer // N words: the arguments after the context, in the order of the calling convention (§16.4)
    Classes unsafe.Pointer // N bytes: bit 0 selects floats (1) or integers (0). On Apple arm64 bits 1 to 3 give the stack width in bytes, zero for 8
    Ret     uint64         // what the function returned in the register of integers: a number, a pointer, or the error of a function that can fail
    RetF    uint64         // what it returned in the register of floats: the bits of a float64, or in the lowest 32 bits those of a float32
}
type FuncDesc struct { Name, Pkg, File string; Line int }
type Frame struct { Parent *Frame; Fn *FuncDesc }
type BranchFrame struct { Frame; Name string; First bool } // Fn is &branchDesc
type PlaceFrame struct { Frame; Place *Place }             // Fn is &placeDesc; Parent is nil
type Step struct { Fn *FuncDesc; Name string }             // Name is set for a step made by branch
type Place struct { Alloc mem.Allocator; RootIndex int; N int; Test *TestRun; Steps [n]Step } // RootIndex is -1 when no step set the fate; Test is the run of a test that the route was kept in (§28.3), nil outside the tests and without evidence
type Tag struct { Name, Func, Pkg string }
type Site struct { Tag *Tag; Message, File string; Line int; Fn *FuncDesc } // one per fail or grow statement
type ErrorRecord struct { Site *Site; Alloc mem.Allocator; NSteps, NMeta int } // followed by NSteps Step, the NMeta keys (each a string, so that Keys is a view of them), NMeta Value, then the tags that the record carries and the bytes of the strings
type Value struct { Kind uint8; Bits uint64 } // Kind: 1 bool, 2 integer, 3 float, 4 string, 5 tag. Bits: the number (a float as the bits of a float64), or the offset of a string from the start of the record in the upper half and its length in the lower, or a *Tag
type Meta struct { Key string; Kind uint8; Bits uint64 } // a pair as a fail statement hands it to the runtime: as a Value, but for a string Bits is the address of the string value
type Context struct {
    Route     *Frame
    FateRoot  *Frame // the frame of the function that set Fate; nil when the root lies in a place
    Allocator mem.Allocator
    Temp      mem.Allocator
    Fate      *destiny.Tree
    Cancel    *cancel.Token
    Caller    *CallSite // where the call of a function with //vare:caller stands, until runtime.Caller reads it (§4.5)
    Test      *TestRun  // the test that the work of the thread is done for (§28.3), nil outside the tests and without evidence
}
type CallSite struct { File string; Line int } // one per call, by its name, of a function with //vare:caller
```

**An error from outside** (§9.8) is an `ErrorRecord` like any other, in one block, so that everything that reads an error reads it.<!--VR-1782--> Behind the values it has `runtime.outsideTail`: the `Site` of the record, which is no constant here and has the line -1; the size of the block; the `Site` of the reduced error that stands for it when there is no memory to copy it; and room for a tag.<!--VR-1783--> Behind that stand a `FuncDesc` for each step, with the line -1, the name that the step has in a route and, in `File`, the name of the type;<!--VR-1784--> and the texts.<!--VR-1785--> A tag from outside lies in that room, and its `Pkg` is the empty string that starts at `runtime.outsideMark`, by which a `fail` or `grow` statement knows that the value needs a copy: a record carries such a tag behind its values, at a multiple of a word, with its two names.<!--VR-1786--> Whoever copies a record moves what points inside it (`runtime.moveRecord`).<!--VR-1787--> A program that reaches `errors.FromJson` has one constant array of `Site`, one for each tag of a `cant` list that it names, each with that tag, the line -1 and a `FuncDesc` of its function: `runtime.outsideTags` and `outsideTagCount`, whose bodies the compiler writes, as it writes that of `Outcomes`.<!--VR-1788-->

**Shapes (P17).** A program that reaches a function (§16.5) of a package which walks values, `encoding/json`, `encoding/binary` and `fmt`, gets a `Shape` for every type that it puts into an interface anywhere, and for every type that such a type is made of, whether its field is exported or not: constant data, reached from the field `Shape` of the description.<!--VR-1789--> A type that such a type is made of other than through a field that is not exported (what a pointer points to, an element, a key, a value, an exported field) counts as put into an interface: `fmt` hands it to its methods, a `String` method of a field for one, so it has the field `Itabs` of a type that an interface holds.<!--VR-1790--> A program that reaches no such function has none, and pays nothing, even when a package that it imports imports one: `destiny` imports `encoding/json` for its tape, and a program that never keeps a tape has no shape.<!--VR-1791--> The name of a field in JSON and its flags are worked out by the compiler from the tag of the field (P34) by the rules of Go's `encoding/json`: a field that is not exported has no place in JSON, nor has one with the tag `json:"-"`; the name is the one of the tag when the tag has one that is valid; of two fields with one name the one whose name comes from its tag stays, and neither when both or neither do; the option `string` counts for a string, a number, a bool and a pointer to one of them.<!--VR-1792--> A struct with embedded fields (§24.3) has its fields in `Fields` as any struct has, an embedded one with the flag 32 and the name of its type, and the compiler works out for it the list `JSON` by the rules of Go's `typeFields`, which is what `encoding/json` walks (a struct without an embedded field has none, and `Fields` is that list).<!--VR-1793--> The list has the fields of the struct and those of the structs that it embeds (an embedded pointer is followed), depth by depth, in the order of their paths (Go sorts them by their index): an embedded struct whose tag has no name is replaced by its fields, one with a name in its tag, and one that is not a struct (a number, an interface, a pointer to a number), is a field with the name of its type, an embedded field that is not exported and is no struct (or a pointer to one) has no place in JSON, and the fields that are not exported of an embedded struct that is not exported have none either, but its exported fields do; of fields with one name the one at the lesser depth stays, and of those at one depth the one whose name comes from its tag, and none when there are several or none of them (a struct that two paths reach has its own fields twice, so that they hide each other: what is behind such a struct that has no field of its own is found once, as in Go); a type is visited once.<!--VR-1794--> An entry of the list has in `Via` the embedded fields that lead to the field, outermost first, each with its offset in the struct that holds it and its type, `T` or `*T`: the encoder follows them from the struct and leaves the field out when a pointer on the way is nil, and the decoder makes the value of a pointer that is nil (a block of the allocator of `Unmarshal`, which `Free` gives back) when it reads a field behind it, but for one whose name is not exported, which is the failure `UnmarshalType` with the text `json: cannot set embedded pointer to unexported struct` and the type that it points to, after which the value is skipped.<!--VR-1795--> `Offset` of an entry is the place of the field in the last struct of `Via`.<!--VR-1796--> A list that has no field left has one entry with the flags 2 and 32, so that it is not nil.<!--VR-1797--> In `Fields` of such a struct the flag 2 stands on a field that JSON has no place for (as for any struct) and not on an embedded struct that JSON replaces by its fields.<!--VR-1798--> The key type of a map with a shape has its functions `Hash` and `Equal`, since the library adds to such a map.<!--VR-1799-->

`encoding/json` also calls the methods that a type has through a pointer: it has the address of a value of the type `T`, and `MarshalJSON` may have the receiver `*T`.<!--VR-1800--> A program need not put a `*T` into an interface anywhere for that, so the compiler does it.<!--VR-1801--> For each interface type that a function of `encoding/json` in the program asserts to (`json.Marshaler`, `json.Unmarshaler`, those of `encoding`, and the ones with which it looks for `IsZero` and `Free`), a type `T` with a name that has a shape or could have one, when `*T` satisfies that interface and `T` does not, gets a shape with the field `Ptr`, the description of `*T`;<!--VR-1802--> and `*T` counts as put into an interface, so it has its `Itabs`.<!--VR-1803--> All of it is constant data. A program that does not reach `encoding/json` has no `Ptr`, also when it has `fmt`: `fmt` finds the methods of the type that it is given, as in Go.<!--VR-1804-->

**What reflect reads (§24.6).** A program that reaches `runtime.ReflOf` or `runtime.MethodFunc` (§16.5: the functions of the package `reflect` that read a description call them; no other function does) has, besides the shapes above, a `Refl` for the description of every type that has a shape, which is every type that it puts into an interface and every type that such a type is made of (a type made of nothing, a number or a string, has an empty shape for it): the shape is then a `shapeRefl`, a `Shape` with the address of its `Refl` behind its fields, where every other program has a `Shape` that is no bigger for it; a program that reaches neither has no `Refl` and pays nothing, not even a word, and a program that prints one number is as big as it was.<!--VR-1805--> The rest of the rule:

- **The methods** of a type (`Refl.Methods`) are written for a type that a program puts into an interface, or that such a type is made of through a field that is exported, an element, a key, a value or what a pointer points to, and for the pointer to such a type (`Refl.PtrTo`, below): the methods of its method set, by the rules of §24.3 (a type with a name has those with a value receiver, a pointer to it all of them; the ones that an embedded field gives it are there; a name that two embedded fields of one depth have, or that a field hides, is no method), the exported ones first and then those that are not exported (`Implements` of an interface with a method that is not exported asks for them, which a type of the package of the interface has; they have the package of their name and no function), each part sorted by name, each exported one with its type as a function with the receiver first (`ReflMethod.Full`: `func(T, int) string`, with `cant` and the last parameter of a variadic function as it is), and each that is not exported with its type without the receiver (`ReflMethod.Typ`: `func(int) string`).<!--VR-1806--> An interface type has all its methods, the ones that are not exported too (with the package of the name), sorted as in an `Itab`, with the type of the method without a receiver (`Typ`).<!--VR-1807--> A type that is only a field that is not exported, a parameter or a result of a function type has a description and a shape and no methods: a program that holds one in an interface has them.<!--VR-1808--> The type of a method, its parameter types and its result types are descriptions that the program has because of the methods, with their shapes and no methods of their own;<!--VR-1809--> **the type of a method has no description of the pointer to it**, whether or not the program reaches `runtime.PtrOf` (no variable has it: `reflect.PointerTo` and `reflect.New` of it are a panic, as for a pointer to a pointer), unless the program has the same function type for another reason.<!--VR-1810--> The pointer to a type that is held is held too (it has its methods and its Itabs, so that what `AssignableTo` says of it, `Set`, `Convert` and `TypeAssert` do).<!--VR-1811-->
- **The Itab for `any`** (`Refl.Any`): `reflect.Value.Interface` makes an interface of a value that it looks at, and an interface needs an `Itab` that stays: the pair of the empty interface and the type is written here, constant data, two words for each type that has a `Refl`, `Iface` nil and `Typ` the description.<!--VR-1812--> `runtime.AnyOf(t, data)` is an interface with the address of this `Itab` and the data word `data` (the value itself for a value that is one pointer, its address otherwise), and `runtime.ItabOf(t, iface)` the `Itab` that the type has for an interface that the program converts to (`Type.Itabs`), nil for none.<!--VR-1813-->
- **The pointer to a type** (`Refl.PtrTo`): a program that reaches `runtime.PtrOf` (`reflect.PointerTo`, `Value.Addr`, `reflect.New` and `NewAt` call it; no other does) has, for every type that has a `Refl` and is no pointer, the description of `*T` too, since a program cannot make a type while it runs; a program that does not has none and pays nothing for it (before the review of M40 every program that reached `reflect` had them: a description, a shape and a `Refl` for each type of the program and each of its parts).<!--VR-1814--> It is the description that the program puts into an interface when it does, there is one description of a type;<!--VR-1815--> its shape has the type as its `Elem`, and it has the methods of the pointer when `T` is held.<!--VR-1816--> A program that reaches `runtime.PtrOf` (the three functions above and `NewAt` call it;<!--VR-1817--> no other does) has it for a pointer type `*T` too, as `**T`, which `reflect.New` of a pointer type makes (what a decoder does for a field of a pointer type).<!--VR-1818--> `**T` has none: `reflect.PointerTo` of a pointer to a pointer is a panic, and so is `reflect.New` of one.<!--VR-1819-->
- **The slice of an array** (`Refl.Slice`): an array type `[N]T` and a dynamic array type `[dynamic]T` have the description of `[]T`, for `reflect.Value.Slice` and `Slice3`, which make a value of a slice type from an array;<!--VR-1820--> the description of `[]T` is a part of theirs, it has a shape and a `Refl`.<!--VR-1821--> A slice has none, and `reflect.SliceOf` is not there.<!--VR-1822-->
- **The Itabs** of a program that reaches `runtime.ReflOf`: every interface type with methods that has a description counts as one that a value is assigned to (the `Itabs` of a type, §21, assertions), so that `reflect.Value.Set`, `Convert`, `SetMapIndex` and `MapIndex`, which assign a value to a variable of an interface type that Go makes the `Itab` for while it runs, find it;<!--VR-1823--> a program that does not reach it has the `Itabs` that its own conversions and assertions need.<!--VR-1824-->
- **The functions** (`ReflMethod.Func`) are there when the program reaches `runtime.MethodFunc`, which `reflect.Value.Call` and `Value.Method` reach (a program that asks for the types of its values and for a `Method` of a type has no function, until it calls: `Method.Func` is a `Value` that looks at the table, and calling it is what keeps the methods), and in no other program: the function of the `Itab` of the method (above: the context, the data word of an interface that holds a value of the type, then the parameters), the one function for a type and for the pointer to it.<!--VR-1825--> Every exported method of every type that the program puts into an interface is then a part of the program, with what its body reaches, as in Go when a program uses `Method` or `MethodByName`: so a program that holds many types gets larger, by what those methods are. The function of a method that has none because nothing asks is not written, and a method that no program asks for is not a part of it.<!--VR-1826--> Such a method also has `Typ`, the description of its type without the receiver (`func(int) int` for `func(Point, int) int`), which is the type of the `Value` that `Value.Method` makes.<!--VR-1827--> The body of a function that reflect calls is not a step of a route that the compiler can follow (the safety profile refuses it, SP-11).
- **The signatures of a call** (`ReflFunc.Shape`, `ReflMethod.Shape`, `Program.CallShapes`): a program that reaches `runtime.CallFunc` (the function that `reflect.Value.Call` and `CallSlice` call, no other does) numbers each signature that such a call may have: the type of the code of a function value (the context, `env`, the parameters, a pointer for each result when there are several or the function can fail, §21), which is the type of the function of a method with its data word in place of `env`.<!--VR-1828--> Each function type of the program and each method that has a function carries the number of its signature, and the C backend writes one small C function for each (§16.5, `internal/cgen/reflectcall.go`): it reads the words of a `CallFrame` and calls the code with them.<!--VR-1829 c--> The native backend has one piece of assembly for each processor (`std/runtime/call_amd64.s`, `call_arm64.s`) and ignores the numbers.<!--VR-1830 native--> A program that does not reach `runtime.CallFunc` has none of it.<!--VR-1831-->
- **A function type** has its parameters and its results with their types, whether the last parameter takes any number of values, and whether the function is `cant`;<!--VR-1832--> the type of a method is such a type.<!--VR-1833--> A parameter or a result is a part of the type that the description of the function type points to, so it has a shape.<!--VR-1834-->
- **A field** has its tag in full and, when it is not exported, its package.<!--VR-1835--> The flag `1` (exported) of the shape is the one that says whether it is.<!--VR-1836-->
- **A type with a name** has the import path of its package and its name;<!--VR-1837--> a type without a name has neither.<!--VR-1838--> Two types are the same when they have the same description (§21, assertions).<!--VR-1839-->
- A type that Go's `reflect` has no kind for is told by its kind and its flags: a dynamic array, `error`, `tag`, `route` and `place` have their own kinds (above), a vector and a mask have the kind of an array and a flag, and a function that can fail has a flag in its `ReflFunc`.<!--VR-1840-->

**Outcomes.** A program that asks which of its outcomes never happened without naming them (`destiny.Never()`, §10.3) gets one constant array of `runtime.Outcome`, the address of a `Tag` and a string: an entry for every tag that a `grow` statement of the program grows, the packages in the order of the imports and the tags of each in the order of its source, with the route that names the tag, its function, a dot, its name.<!--VR-1841--> `runtime.Outcomes()` returns it as a slice.<!--VR-1842--> A program that does not ask has no such array, and `Outcomes()` is empty in it.<!--VR-1843-->

Calls:
- Every function compiled from Varemara takes `*Context` as its first parameter.<!--VR-1844--> A function that assigns to a field of the context copies `*ctx` into a variable of its own when it starts and points `ctx` to the copy (§11.1, §16.5).<!--VR-1845-->
- A function value is called as `code(ctx, env, args...)`.<!--VR-1846--> A named function used as a value gets a small function of that form that drops `env`.<!--VR-1847--> The first word of what `env` points to is a pointer to a static list of the sizes and alignments of the variables the closure uses, which is all that `clone` needs.<!--VR-1848-->
  - What `env` points to is a struct: the address of that list, then a pointer to each variable that the literal uses, in the order of their first use, then the address of the struct of each literal inside it that needs one from outside (below).<!--VR-1849--> The list is words: the number of variables, the size and the alignment of each, and the number of addresses after them.<!--VR-1850-->
  - The struct of a literal is a hidden variable of its *home*: of the functions that declare the variables it uses, the innermost one.<!--VR-1851--> The home fills it when it starts.<!--VR-1852--> A literal that stands in its home gets the address there.<!--VR-1853--> A literal that stands deeper, inside other literals, gets it from the literal around it, whose own struct carries the address: so the value lives as long as its variables, not only as long as the literal that made it.<!--VR-1854-->
  - A clone is one block of its allocator: the allocator, then a struct of the same form as the one `env` pointed to, then the copies of the variables, each at a multiple of its alignment;<!--VR-1855--> the pointers of the new struct point to the copies, and the addresses of the structs of the literals inside are copied as they are.<!--VR-1856--> The first word of the struct of a clone, the address of the list, has its lowest bit set: that is how `free` tells a clone, whose block it gives back to the allocator in front of the struct, from a value whose struct is a variable of a function.<!--VR-1857--> The code of a function never reads that word.
  - A method value `x.m` has the receiver in a hidden variable of the function that makes it, and `env` points to a struct of the same form with that one variable.<!--VR-1858--> The code is a function that the compiler writes once for the method: it reads the receiver behind `env` and calls the method;<!--VR-1859--> for an interface it reads the function from the `Itab` then.<!--VR-1860-->
  - `T.m` is a function that the compiler writes: it drops `env` and calls the method with its first argument.<!--VR-1861-->
  - The function of a literal has the symbol `<package>_<Outer>_func<n>` and the name `Outer.func<n>` (§8.1), numbered from 1 in the order of the source within the declaration of the outermost function, the literals inside literals included.<!--VR-1862--> A literal in the value of a variable of a package belongs to `init`: `init.func1`;<!--VR-1863--> the literals in the functions `init` of the package are numbered on from those, in the order of the functions, and are `init.func<n>` too.<!--VR-1864--> A function `init` itself has the symbol `<package>_init_<n>`, numbered from 1 in the order in which the package's run (`<package>_init` is the function that gives the variables their values), and the name `init`.<!--VR-1865-->
- A cant function returns its `error`, nil when it did what it was asked;<!--VR-1866--> its results are written through pointers given as its last parameters, also a single one, and only when it does not fail.<!--VR-1867--> A function with more than one result writes all of them through such pointers.<!--VR-1868--> The caller that takes the error as a value makes the places of the results zero before the call.<!--VR-1869-->
- A method called through an interface gets `data` as its receiver.<!--VR-1870--> The function in the `Itab` is one that the compiler writes for the method: it gives the method the pointer, or the value that the pointer points to for a method with a value receiver, and passes the other parameters on.<!--VR-1871--> So the same function serves the type and the pointer to it.<!--VR-1872--> For a method that the type has through an embedded field (§24.3) the function follows the path of fields from the struct that `data` points to, and gives the method of the last field its receiver, as a call `x.A.B.m()` does;<!--VR-1873--> when that field is an interface, it calls the method that the interface holds, and a field that holds nothing is the panic of a nil interface.<!--VR-1874--> It has the shape of the method of the interface.<!--VR-1875--> Where that one has `cant` and the method of the type has none (§6), it is a second function: it takes a pointer for every result, as a cant function does, calls the method, stores its results through the pointers and returns a nil error.<!--VR-1876--> It is no step of a route, as the other functions of an `Itab` are none.<!--VR-1877-->
- A value that is one pointer is the `data` word of an interface as it is: a pointer, `unsafe.Pointer`, a map, an `error`, a `tag`, a `place` (the kinds 16, 17, 22, 25, 26 and 28).<!--VR-1878--> For every other kind `data` is the address of a copy of the value (P29).<!--VR-1879-->
- A type assertion to a type that is no interface compares `tab.Typ` with the address of the description of that type: a type has one description in the whole program.<!--VR-1880--> An assertion to an interface type, and a case of a type switch with one, ask the runtime (`runtime.convItab`, and `runtime.assertItab`, which panics), which looks in `Typ.Itabs`;<!--VR-1881--> the compiler puts there the `Itab` of every interface type that the program assigns or asserts to and that the type satisfies.<!--VR-1882-->
- `==` of two interfaces is `runtime.ifaceEqual(tabA, dataA, tabB, dataB)`: it compares `Typ`, then the data words of a one-pointer kind, and for any other kind calls `Typ.Equal` with the two data words.<!--VR-1883--> `Equal` is a function like every other (the context first), written by the compiler for each type that goes into an interface and can be compared, once the program compares interfaces anywhere.<!--VR-1884-->
- `Kind` is 1 for `bool`; 2 to 6 for `int`, `int8`, `int16`, `int32`, `int64`; 7 to 12 for `uint`, `uint8`, `uint16`, `uint32`, `uint64`, `uintptr`; 13 and 14 for `float32` and `float64`; then 15 `string`, 16 `unsafe.Pointer`, 17 a pointer, 18 a struct, 19 an array, 20 a slice, 21 a dynamic array, 22 a map, 23 an interface, 24 a function, 25 `error`, 26 `tag`, 27 `route`, 28 `place`; then 29 `complex64` and 30 `complex128`, which come after the others so that no number of the kinds above has changed (Go's `reflect` has them after the floats).<!--VR-1885--> A value of these two kinds is the address of a copy in an interface, like any value that is not one pointer.<!--VR-1886--> A complex number is made of nothing: its description has no `Shape`, and a package that walks values by their shapes (`encoding/json`) sees the kind alone.<!--VR-1887--> `Equal` of a complex type compares the real parts and then the imaginary parts as floats do (a NaN is not equal to itself, the two zeros are equal), and `Hash` hashes the two parts as floats, the real part first, with the two zeros as one.<!--VR-1888-->

The route of a thread is the chain of `Frame`s from `Context.Route` outwards.<!--VR-1889--> It ends at the first frame of the thread or at a `PlaceFrame`, whose place holds the steps before it.<!--VR-1890--> A `BranchFrame` with `First` set replaces the step of the function frame it follows;<!--VR-1891--> one without adds a step.<!--VR-1892-->

In the program of a test that keeps a history (§27.2) the variable that is the `Frame` of a function is a struct of the `Frame` and one `int`, the number of the memory operation that the function is asking for (0: none), and the `Frame` is its first field, so everything that reads a route is as it was;<!--VR-1893--> a `BranchFrame` and a `PlaceFrame` have no such word, and the frame of a function without steps has none.<!--VR-1894--> No other program has the word.<!--VR-1895-->

A `resume p` block (§8.4) has two hidden variables of its function: a `PlaceFrame`, which `runtime.enterPlace` fills (`Fn` is `&placeDesc`, `Parent` is nil, `Place` is `p`;<!--VR-1896--> a nil `p` is the panic), and a copy of the context whose `Route` is the address of that frame and whose `FateRoot` is nil.<!--VR-1897--> The block and what it calls are given the copy;<!--VR-1898--> every way out of the block gives the function the context it had.<!--VR-1899-->

`branch(name)` (§8.3) has one hidden variable of its function for each call in the source, a `BranchFrame`, and calls `runtime.pushBranch(&frame, name, own)`, where `own` is the address of the `Frame` of the function: the frame gets the innermost frame of the route as its `Parent`, `First` when that is `own`, and becomes the innermost frame.<!--VR-1900--> Nothing takes it off: a function gives its caller's frame back when it returns, and with it all of its own.<!--VR-1901-->

A `grow` statement (§10.1) is `if ctx.Fate != nil { ... }`: inside, the values are worked out into a hidden array of `Meta`, as for `fail`, and `destiny.growLeaf(ctx.Fate, &site, &metas, n)` adds the leaf.<!--VR-1902--> Its `Site` has an empty message.<!--VR-1903--> The context holds the tree as a plain pointer, which a program reads and writes as the `*destiny.Tree` that it is.<!--VR-1904--> An assignment to `context.fate` also stores the address of the frame of the function in `FateRoot`;<!--VR-1905--> in a function that is no step, the frame of its caller.<!--VR-1906--> The steps of a leaf are those from the frame `FateRoot`, included, inwards; when `FateRoot` is nil and the route ends in a `PlaceFrame`, those of the place from its `RootIndex` on, then the frames; and the whole route when there is neither (`runtime.LeafSteps`).<!--VR-1907--> A leaf holds its metadata in a record with no steps (`runtime.NewRecord`), which has the layout of an `ErrorRecord`.<!--VR-1908-->

## 22. Evidence for the qualification of the compiler (O30)

A compiler that builds the software of a car, a machine or a medical device is a tool that a safety standard asks about. ISO 26262 does it in part 8, clause 11: the ones who use a tool classify it for their use, and where a mistake of the tool could reach the product without being noticed, they need evidence that the tool does what its specification says. This section says which evidence Varemara produces, for the native backend and for the C backend, and how each piece is made.

### 22.1 What this is, and what it is not
**Nothing here makes the compiler qualified or certified.** A tool is qualified by the ones who use it, for their use of it, and their assessor judges that. The compiler produces evidence and holds no certificate. Three rules follow, for every document, flag and message of this repository:

- None of them says "qualified", "certified", "compliant" or "safe" of the compiler, of a build or of a program.<!--VR-1909 front--> A message says what was checked and by what: `checked: 212 functions shown equal to their lowered form (varecheck 0.12.0)`.<!--VR-1910 front-->
- A claim names the test or the tool behind it, with the version of the tool.<!--VR-1911 front--> What no test and no tool checks stands in the same document, under "not shown".<!--VR-1912 front-->
- A check that cannot run, because a tool is not installed, says so and counts as not done.<!--VR-1913 front--> It never counts as passed.<!--VR-1914 front-->

A test reads the documents and the messages of the compiler for the words above and fails when one stands without what the rules ask (step 27.1).<!--VR-1915 front-->

**The documents** are under `docs/qualification/`.<!--VR-1916 front--> Each is written by a step of M27 to M33, and `README.md` there lists them with the command that makes each one again:<!--VR-1917 front-->

| | |
|---|---|
| `variants.tsv` | the ways in which the tests build a program, with the backend and the target of each (§22.2) <!--no rule--> |
| `requirements.tsv`, `open.tsv`, `TRACE.md` | the rules of this specification with their identifiers, the ones without a test, and the tests of each (§22.2) <!--VR-1918 front--> |
| `coverage-floor.tsv`, `coverage-floor-darwin-arm64.tsv` | The first file gives the compiler floors and the Linux standard library floors. The second gives the standard library floors for Apple silicon. Both library comparisons use the same margins and upward-only rule (§22.3). <!--VR-1919 front--> |
| `LOWERED.md`, `SHAPES-native.md`, `SHAPES-c.md` | the file format of the lowered form, and every shape of code that a backend writes in the checked mode (§22.4) <!--VR-1920 front--> |
| `VALIDATION.md` | what the validator shows of a build and what it does not (§22.5) <!--VR-1921 front--> |
| `REWRITES.md`, `MUTATION.md` | every rule that replaces one piece of code by another, with its proof and the places that use it; the mutants of the backends that the tests catch (§22.6, §22.7) <!--VR-1922 front--> |
| `strict-c/RULES.tsv`, `strict-c/EXCEPTIONS.md` | the rules of strict C with what checks each, and the places where the C does not keep one (§22.11) <!--VR-1923 front--> |
| `uncovered.tsv` | the decisions of the runtime that no test covers, each with its reason (§22.8) <!--VR-1924 front--> |
| `FLOW.md` | the format of the file for a tool that works out times (§22.9) <!--VR-1925 front--> |
| `KNOWN-ISSUES.md`, `SAFETY-MANUAL.md` | every mistake of the compiler that made a wrong program, fixed or open; and what a user of the compiler has to know and to do (§22.14) <!--VR-1926 front--> |

### 22.2 Requirements and their tests
**Every rule of this specification has an identifier.** A rule is a sentence, a list item or a row of a table in §4 to §17, §21, §22 or §24 to §28 that says what a program means, what the compiler accepts, refuses, writes or prints, or what the runtime does.<!--VR-1927 front--> Reasons and examples are not rules. The identifier is `VR-` and four digits, given in the order in which the rules were marked.<!--VR-1928 front--> It means nothing, so it stays when the rule moves to another section, and it is never used again: a rule that is taken away stays in the list as withdrawn, with the version that took it away.<!--VR-1929 front-->

- In this file a rule ends with a mark that a reader of the page does not see: `<!--VR-0412-->`.<!--VR-1930 front-->
- Which text a mark names (the sentence that it ends, the whole list item, the whole table row) is in `docs/qualification/README.md`, with the format of the list (step 27.1).<!--VR-1931 front-->
- `docs/qualification/requirements.tsv` is the list that a program reads: the identifier, the section, which backends the rule needs a test with (`front` for a rule about a diagnostic or a tool, `both` for a rule about what a program does), its state, and its text.<!--VR-1932 front--> `cmd/reqtrace` writes it from this file, and a test fails when the two differ, when an identifier stands twice, and when one is gone without being withdrawn.<!--VR-1933 front-->
- A package of the library is one rule, `VL-` and four digits: it does what Go's package of that name does, but for what its `PORT.md` lists (§17.1).<!--VR-1934 front--> Its tests are the tests of the package, and `portcheck`.<!--VR-1935 front-->

**A test names the rules that it covers**, in a comment that starts with `// covers:`.<!--VR-1936 front--> It stands in the first comment of a test program (`testdata/run`, `testdata/errors`, `testdata/vtest`), and above a test function in Go or in Varemara.<!--VR-1937 front-->

```go
// A slice expression past the capacity is a panic with both numbers.
// covers: VR-0733 VR-0734
package main
```

**The report.** `cmd/reqtrace` reads the list, the tests, and what the tests did the last time they ran (`go test -json`): a test that failed or was skipped covers nothing.<!--VR-1938 front--> For each rule it writes the tests that cover it with the front end, with the native backend and with the C backend.<!--VR-1939 front--> The native backend has a column more for each processor beside x86-64: a rule that needs a test with the native backend needs one there too, or a line of `open.tsv` for that processor (`native-arm64`, `native-riscv64`).<!--VR-3354 front--> A line for `native` holds for every processor. A rule about one processor has `native-arm64` or `native-riscv64` in its mark, and needs a test there alone.<!--VR-3355 front--> The native Windows column records passing native Windows variants and tests marked for that target. A rule marked `native-windows` needs evidence in that column or a reason in `open.tsv`.<!--VR-3460 front--> A test program counts for a backend when the tests ran it with that backend.<!--VR-1940 front--> `docs/qualification/variants.tsv` is the table of the ways in which the tests build a program: the name of each, its backend and its target. The target `host` resolves to the system and processor running the tests and report. Tests reject variants missing from the table and the report counts rules with a passing test for each target.<!--VR-3472 front-->

```
$ scripts/trace.sh
rules: 1840 (1795 in force, 45 withdrawn)
front end: 612 of 612 have a test
native:    1101 of 1183
  arm64: 1080 of 1183
  riscv64: 1078 of 1183
  Windows: 0 of 0
C:         1183 of 1183
open (docs/qualification/open.tsv): 81: 0 of the front end, 81 native, 0 C
  and for arm64 alone: 22
  and for riscv64 alone: 22
  and for Windows alone: 0
on linux/amd64: 1183 have a test that passed there
on android/arm64: 1101 have a test that passed there
VR-0733 (§11.5) native: no test that passed, and not in the list of open ones
exit status 1
```

(The numbers of the examples in this section are examples.) A rule without a test fails the check, unless `open.tsv` has it with a reason.<!--VR-1941 front--> A rule in `open.tsv` that has a test fails the check too, so the list only gets shorter.<!--VR-1942 front--> A line for a processor may have one: whether a program that uses C runs for it depends on the compilers of the machine.<!--VR-3356 front--> `TRACE.md` is the whole table.<!--VR-1943 front-->

### 22.3 Coverage
**Of the compiler's own code.** `scripts/coverage.sh` builds the compiler with Go's counters (`go build -cover`), runs the tests of every package and the end-to-end tests with it, and adds up, for each package, the share of statements that ran.<!--VR-1944 front--> `coverage-floor.tsv` has the least share of each package, and the script fails below it.<!--VR-1945 front--> The floor of a package only goes up.<!--VR-1946 front--> Go counts statements and nothing finer: no document says more of the compiler's code than that.

**Of a Varemara program**, so of the runtime and the library, which become part of the product:

```
$ varemara test -covermode mcdc -coverprofile cover.out std/unicode/utf8
PASS
coverage: 100.0% of statements, 98.6% of decisions, 97.1% of conditions (MC/DC)
ok  	unicode/utf8
$ varemara cover -uncovered cover.out
std/unicode/utf8/utf8.vare:412:5: decision was never false: p0 < RuneSelf
std/unicode/utf8/utf8.vare:431:9: condition 2 of 3 was not shown to decide alone: c1 <= accept.hi
```

| | |
|---|---|
| `-cover` | `build`, `run` and `test`: count the statements that run <!--VR-1947--> |
| `-covermode statement\|decision\|mcdc` | what is counted; each mode has the ones before it <!--VR-1948--> |
| `-coverprofile <file>` | where a program writes its counts when it ends; `%p` in the name stands for the number of the process, so that a program that starts itself writes a file for each; `test` prints the shares either way <!--VR-1949--> |
| `-coverpkg <import paths>` | more packages that get counters, separated by commas, those of the library too (`-coverpkg runtime`); without it the packages of the program's own module get them, and with `test` the package under test <!--VR-3136--> |
| `varemara cover [-uncovered] [-func] <file>...` | reads profiles, adds them up, and prints the shares or what is not covered <!--VR-1950 front--> |

- **A statement** is covered when it ran.<!--VR-1951-->
- **A decision** is the condition of an `if` or a `for`, a `range` loop (true when it runs its body, false when it ran over nothing), a case of a `switch`, and every expression with `&&` or `||` wherever it stands.<!--VR-1952--> It is covered when it was true once and false once;<!--VR-1953--> a `switch` when every case was taken once, and no case once where the source allows that.<!--VR-1954-->
- **A condition** is an operand of `&&` or `||` that has none of the two in it.<!--VR-1955--> It is covered (MC/DC) when two evaluations of its decision are on record in which this condition differs, the decision differs, and every other condition is the same or was not evaluated in one of the two.<!--VR-1956--> That is the usual reading of the measure for a language that stops evaluating as soon as the result is known.
- A decision with more than six conditions is not measured: each of its conditions counts as not covered, and the report says why.<!--VR-1957--> The safety profile refuses such a decision (§22.8).<!--VR-1958 front-->
- The counters are added in the lowered form, so both backends count the same, and the tests compare their profiles byte for byte.<!--VR-1959--> A profile is text: the format is in `docs/qualification/README.md`.<!--VR-1960 front-->
- A freestanding program has no file to write to. Its counters lie between two symbols, `vr_cover_start` and `vr_cover_end`, and the program sends them out by its own means;<!--VR-1961--> `varemara cover -raw` reads them with the executable beside them.<!--VR-1962 front-->
- **What it does not show:** the program with counters is another program than the one that ships. That the two do the same is what the tests of both show, by their output. It is not proved.<!--no rule-->

### 22.4 The checked mode
The owner's goal calls this the qualified mode. The flag is named after what it does, because a build that was made with it is not a qualified build (§22.1).

```
$ varemara build -checked -v -o brake ./cmd/brake
backend: native
checked: 212 functions, 38 tables of data, 1 entry: shown equal to the lowered form (varecheck 0.12.0)
taken as written: 3 assembly files of std/runtime
```

With `-checked` the compiler:

- **Makes no change for speed.** A backend writes each operation of the lowered form as the shape of code that its document has for that operation: `SHAPES-native.md` for the native backend, and `SHAPES-c.md` for the C backend.<!--VR-1963 front--> The native shapes are written by a small generator of their own (`internal/native/amd64/checked.go`) next to the one of §16.4: the code of an operation depends on the operation and on the types of its operands and on nothing else, every value is worked out in `rax`, and every parameter and variable lives in the frame, which starts as zeros.<!--VR-3163 native--> That costs speed: the programs of `testdata/bench` take 1.4 to 2.9 times as long as with the native backend by itself. The validator (§22.5) is written from these documents and not from the backends.<!--VR-1964 front-->
- **Writes vectors as loops**, as `-no-simd` does (§5.4), and refuses `-cpu`.<!--VR-1965 front--> The shapes then have no vector instruction.<!--VR-1966 front-->
- **Through C, writes strict C** (§22.11), in the shapes of its document: each operation is a call of a helper function, each early way out a flag, and nothing is left out or put together.<!--VR-1967 c--> The headers and helper functions follow the fixed text of the checked shapes document, in the checked project of §16.8. The reachability rule of §16.5 has an exception here: everything that the lowered form has is written, and the warnings about what nothing uses are off (exception E-20).<!--VR-3154 c--> No function is `_Noreturn` but the one that every check calls.<!--VR-3155 c--> With `-sanitize` or `-sanitize-threads` the lowered form names the sanitizer, and the functions that tell the sanitizer something have the texts that the document gives for it; the validator takes no other text there.<!--VR-3178 c--> The C compiler's own optimizer (`-release`) is allowed: what a C compiler does with the C is the business of that compiler's qualification.
- **Compiles every function from its source**, but for the short list of the shapes documents of functions that are one instruction (`math.Sqrt`, §16.5) or one atomic statement, and of calls of `math/bits` that are a few operations.<!--VR-1968 front--> Each of those is tested against its source.<!--VR-1969-->
- **Does not use the cache** (§16.2), neither to read nor to write.<!--VR-1970 front-->
- **Writes no debug information** (§25.5, P69): `-checked` is as `-no-debug`, and `-debug` with it is refused.<!--VR-1971 front--> The lowered form accounts for every byte of the generated inputs (§22.5).<!--VR-1972 front-->
- **Hands the lowered form over as a file**, in the format of `LOWERED.md`.<!--VR-1973 front--> It is `<name of the program>.low`, in the directory of `-keep` or in a temporary one.<!--VR-3156 front--> The backend reads the program from that file again, and the validator reads the same file.<!--VR-1974 front--> So the two work from the same bytes, and the code that writes the file is not something to trust: a mistake in it gives a program that differs from its tests, not a check that passes wrongly.
- **Runs the validator on what it wrote**, and fails when the validator cannot show something: the message names the function and the reason, the exit code is 1, and no output file is left.<!--VR-1975 front-->
- **Validates the panic handler too**: the program's own, or the one of the runtime when a hosted program has none (§22.10).<!--VR-1976 front-->

**The validator** is the program `varecheck` that lies beside the compiler, or the one that `-validator <file>` names.<!--VR-3169 front--> Before it builds, the compiler asks it for its version. A validator that is not there, that is of another version than the compiler, or that ends without a result is an error of the build.<!--VR-3170 front--> After such an error, and after a check that did not show everything, no file has the name of the output, not even the one of an earlier build.<!--VR-3171 front--> What is not shown is printed line by line, and behind it `varemara: the build is not checked; no file was written`.<!--VR-3172 front-->

The validator reads what the backend wrote: the executable or the object file of a native program, and for a program with C files the object file before the C compiler links it; through C, the generated C inputs before the C compiler reads them (§16.8).<!--VR-3173 front--> A checked release applies the flags of §16.5 to each generated unit, including the restrictions on `std/crypto` and its shared helpers. The validator returns the digest of `project.json`, which binds the ordered inputs, the lowered program and its source layout. A changed input or a result for a different inventory stops the build.<!--VR-3174 c-->

With `-v`, `build` and `run` say what the example above shows: the counts, the files that are a part of the program as they were written, and for a native program that a C compiler linked the line `linked by <the C compiler>: not checked`.<!--VR-3175 front--> The files are counted by the directory that they have in the module, and those that the compiler wrote itself as `of the compiler`.<!--VR-3277 front--> Without `-v` a build that passes prints nothing;<!--VR-1977 front--> the manifest of the build (§22.12) has the result of the check.<!--VR-1978 front-->

### 22.5 Translation validation
The validator is a program of its own, `varecheck`.<!--VR-1979 front--> It does not prove that a backend is right. It shows, for one build, that what the backend wrote does what the lowered form of that build says, function by function.<!--VR-1980 front-->

**It shares no code with what it checks.** Its code is under `check/` and imports Go's standard library, the package that both use for their errors (`rm4n0s/errors`), and nothing of the compiler;<!--VR-1981 front--> a test fails for any other import.<!--VR-1982 front--> It has its own reader of the lowered form's file, its own reader of executables and object files, its own decoder of instructions, its own model of what each instruction does, and its own parser of the C that the C backend writes.<!--VR-1983 front--> What it shares with the compiler are documents: `LOWERED.md`, the two shapes documents, the layouts of §21 and the calling convention of §16.4.<!--VR-1984 front-->

```
$ varecheck -lowered brake.low -native brake
main.filter: not shown: block 7, instruction at 0x4012c6: movaps is not in the model
211 of 212 functions shown, 38 of 38 tables of data, 1 entry
exit status 1
```

**What is shown, for the native backend:**

1. Every byte of a function's code belongs to an instruction that the validator's decoder knows, a jump goes to the start of an instruction of the same function, and a call goes to the start of the function that the lowered form names.<!--VR-1985 native-->
2. Block by block, the instructions do what the operations of the lowered form say: the same values go to the places of the same variables, the same memory is read and written in the same order, the same functions are called with the same arguments in the same order, a jump is taken on the same condition, and the same result is returned.<!--VR-1986 native--> A value is compared as a term, the expression that it is in the values that the block started with;<!--VR-1987 native--> two terms are equal when they are the same after the few steps that `VALIDATION.md` lists.<!--VR-1988 native-->
3. Every variable has a place of its own in the frame, no two places overlap, all of them are inside the frame, the stack pointer and the registers that a function must keep are as they were when it returns, and the stack is aligned at every call.<!--VR-1989 native-->
4. The data of the program (constants, strings, tables, the descriptions of types and of functions) are, byte for byte, what the lowered form says under the layouts of §21.<!--VR-1990 native-->
5. In the file that was written, every use of a name leads to the address of that name, the entry is the one that the lowered form names, and code cannot be written to.<!--VR-1991 native-->

**What is shown, for the C backend:**

6. Each generated C input is, token for token, in the subset of C that `SHAPES-c.md` describes, and the helper functions match the text of that document.<!--VR-1992 c-->
7. Statement by statement, each C function does what the operations of the lowered function say, with terms as above;<!--VR-1993 c--> every variable has the C type that the shapes document gives its type.<!--VR-1994 c-->

**What is not shown:**

- That the lowered form means what the source means. The front end, the checker of types and the lowering are covered by the tests of §22.2, not by `varecheck`.<!--no rule-->
- That an instruction does what the validator's model says. The model is meant to be written from the manual of the processor. Today it is written from general knowledge, as `VALIDATION.md` says, and is tested against the processor of the machine that runs the tests, instruction by instruction (step 30.3). A processor that does something else than that one is outside.<!--no rule-->
- Anything after the C: the C compiler, the linker and the C library, and that the C compiler keeps to `-fno-strict-aliasing` and `-fno-finite-loops`, the two flags that the meaning of strict C still needs (§22.11). For a build through C the evidence ends at the generated C inputs.<!--no rule-->
- What the link does, for a native program with C files (§16.2). The C compiler links such a program: `varecheck` reads the object file that the native backend wrote, before the link.<!--no rule-->
- Assembly files and the C files of a program. They are taken as written, and the report lists them.<!--VR-1995 front--> Their instructions are covered by §22.6 as far as the compiler's own assembler wrote them.
- That the program ends, how long it takes, and what several threads do to each other.<!--no rule-->
- That the validator itself is right. It is small, it is independent, and it is tested with wrong code: outputs with one changed instruction, and backends with one changed line (§22.7), each of which it has to report.<!--VR-1996 front--> `VALIDATION.md` has the share that it catches.<!--VR-1997 front-->

### 22.6 Instructions and rewrite rules
**Every encoding.** A test writes every instruction that the native backend and the assembler (§14.3) can write, with every kind of operand, every register, and the smallest and largest numbers of each size, and compares the bytes with two tools that share nothing with Varemara: the assembler and disassembler of GNU binutils (`as`, `objdump`) and those of LLVM (`llvm-mc`, `llvm-objdump`).<!--VR-1998 front--> Which operands an instruction takes is asked of the encoder itself, for every combination of the kinds of operands, so no form can be missing from the list. A golden file has a line for each form, with a digest of the bytes of all its instructions and the versions of the tools that agreed with them, so that the bytes cannot change unseen on a machine without the tools.<!--VR-1999 front--> The few choices between two encodings of one instruction that `llvm-mc` makes in another way than `as` are a list in the test, each with its reason; the bytes of Varemara are always those of `as`.<!--VR-3157 front-->

The same holds for the instructions of arm64 (`internal/native/arm64`), where every form agrees with GNU as, llvm-mc and Apple's assembler, and both disassemblers read back what was meant.<!--VR-3317 front--> A combination of registers for which the processor does not say what happens (a pair of loads into one register, a base that changes and is loaded too, an exclusive store whose status is one of its other registers) is refused.<!--VR-3318 front-->

For the instructions of RISC-V (`internal/native/riscv64`) the two sources are the tools of LLVM, which agree with every form, and the table of Go's assembler, which was made from the files of the RISC-V foundation and agrees with the bits of every instruction that it has.<!--VR-3396 front--> A `li` has several instructions, which no two assemblers choose alike, so what they leave in the register is compared. An address that would go through the register `zero`, or through the register that is stored there, is refused.<!--VR-3397 front-->

**Every rewrite rule.** A rule that replaces one piece of code by another that does the same (a multiplication by a shift, a comparison by a simpler one) is an entry of one table, listed in `REWRITES.md`, and has one of two things: a test with every value of its operands, when those are at most 2^32 cases, or a proof by a solver (`z3`) of a file that states the rule for the full width.<!--VR-2000 front--> A test fails for a rule that has neither.<!--VR-2001 front-->

A rule is two small trees of operations and a condition on their constants, as values of the compiler. The lowering and the backends ask the table for it at each place, with the constants that they have, and the table works the condition out for those; the file for the solver is written from the same trees.<!--VR-3158 front--> So what is proved is what is used, but for the code that a backend writes for the right side, which the tests of the programs cover.

In the checked mode the backends use no rule at all: the shape of an operation is the same for a constant 0, 1 or a power of two as for a variable, and the validator needs to know none of the rules.<!--VR-2002 front--> The rules of the lowering stay: they come before the lowered form, which is where the validator starts.<!--VR-3159 front--> They leave out a check that a constant decides, as `3 == 0` before `x / 3`; with them the program has no condition that is never true, which no test could cover (§22.3).

### 22.7 Random programs and mutants
**Random programs.** `cmd/varesmith` writes a valid program from a number: `go run ./cmd/varesmith -seed 7`, with 100 statements or as many as `-size` says.<!--VR-2003 front--> Such a program ends, since its loops have fixed ends and its calls have no cycle; it prints the same in every run, since it has no time, no address, no thread, and nothing that §7.1 leaves undefined; and it prints its values as it goes and a sum of all of them at its end.<!--VR-2004 front--> The tests and the script build it every way and compare the output and the exit code: natively, through gcc and through clang without and with the optimizer, with the sanitizers, with `-no-simd`, with `-strict-c` and with `-checked`.<!--VR-2005 front--> They build it natively for arm64 and for RISC-V too and run it in the emulator, when that is installed.<!--VR-3357 front--> All of these have the front end and the lowering in common, so a mistake there is the same in each. A program has integers, arrays, structs, control flow and functions, and the features below, of which `-only maps,strings` keeps the named ones and `-no-maps` leaves one out, so that a difference can be narrowed.<!--VR-3160 front--> With `-pure` it has only what means the same in Go, and a test compares such programs with what Go makes of them.<!--VR-3161 front-->

| Feature | What it adds | Also with `-pure` |
|---|---|---|
| `floats`, `complex` | `float32`, `float64`, `complex64`, `complex128`, `math`; every value is printed by its bits, and each NaN as 1 (§7.1) | yes <!--no rule--> |
| `strings`, `vectors` | parts of strings, joining, `range`, `switch`; operators and methods of `simd`, masks | <!--no rule--> |
| `slices`, `dynamic`, `maps` | slice expressions, `append`, `copy`, `delete`, `clear`, `range`; a nil map that is a parameter | <!--no rule--> |
| `pointers`, `memory`, `arenas` | pointers to variables that live as long; `new`, `make` and `free` in pairs; functions whose context has an arena | <!--no rule--> |
| `defer`, `closures`, `errors` | deferred calls and function literals; function values, method values, clones; `cant`, `fail`, `try`, `switch` on an error, its route and its metadata | <!--no rule--> |
| `methods`, `embedding`, `generics`, `init` | with both kinds of receivers; promoted fields and methods; functions and a type with type parameters; functions `init` | yes, without pointer receivers and the type <!--no rule--> |
| `interfaces` | interfaces with and without `cant`, `any`, type switches, assertions | <!--no rule--> |

A program gives back all the memory that it takes: a test runs programs under the tracking allocator.<!--VR-3162 front-->

```
$ scripts/smith.sh -minutes 60
programs: 860   ways: 12   differences: 0   refused by the compiler: 0   too slow: 0
```

The thirteen ways are `scripts/smith-ways.txt`; the first one, the native backend, is the one that the others are compared with, in all that a program prints and in its exit code.<!--VR-3164 front--> The script keeps a program with a difference, one that a way refuses and one that does not end in time, with what each of the ways did, and ends with 1.<!--VR-3165 front--> With `-android` the selected adb device runs four C backend variants (default, optimized, strict and checked).<!--VR-3473 front-->

- A difference is a mistake of a backend or of this specification. `cmd/varereduce` makes the program small while the difference stays, and the small program becomes a test program with the fix.<!--VR-2006 front--> It takes out declarations, statements and parts of expressions, half of a list first and then less, and keeps each change after which the program is valid and a command still ends with 0:<!--VR-3166 front--> `go run ./cmd/varereduce -keep 'scripts/smith-differs.sh native gcc-release' main.vare`.
- `testdata/smith/` has 200 such programs as files, which the tests run every time.<!--VR-2007 front--> The script is for long runs with new numbers.

**Mutants.** `cmd/mutants` changes one thing in the Go code of a backend (an operator, a number, a condition, a line that is taken out) and runs the tests: a mutant that no test notices is alive.<!--VR-2008 front--> The tests of a mutant are those of its package, and then thirty test programs that go through its backend. Exclude changes that do not build and count a timeout as a detection only when the mutation reproducibly causes a hang on a working host.<!--VR-3167 front--> If unrelated programs also fail to start, preserve the logs and retry the affected tests once the host recovers (§22.1 and the [validation guide](VALIDATION.md#reviewing-mutation-timeouts)).<!--no rule-->

```
$ scripts/mutants.sh internal/native/amd64
mutants: 1840   killed: 1711   alive: 96   the same program, by review: 33
killed: 94.7% of 1807 (floor: 90%)
```

The packages are the native backend, the assembler, the writer of object files, the C backend, and the validator itself.<!--VR-2009 front--> The generators for arm64 and for RISC-V are two more (`internal/native/arm64`, `internal/native/riscv64`), whose programs run in the emulator.<!--VR-3358 front--> A mutant that changes nothing that a program could show is taken out of the count only with a reason in `MUTATION.md`, written by a person.<!--VR-2010 front--> The script fails below the floor.<!--VR-2011 front--> The floor and the numbers of each package are a table of that document, which `scripts/mutants.sh -record` writes; the floor only goes up.<!--VR-3168 front-->

### 22.8 The safety profile
A profile is a set of written rules that the compiler checks, for the program and for every package that goes into it, the runtime and the library included.<!--VR-2012 front--> A program asks for it with the line `profile safety` in its `vare.mod`, or a build with `-profile safety`.<!--VR-2013 front--> The name is that of the set of rules: the compiler does not say that a program is safe.

```
$ varemara build -profile safety ./cmd/brake
cmd/brake/filter.vare:31:17: profile safety (SP-2): recursion: filter.walk->filter.visit->filter.walk
cmd/brake/log.vare:14:9: profile safety (SP-1): mem.Heap is named outside a start function
cmd/brake/main.vare:40:2: profile safety (SP-6): the error of sensor.Read is dropped
```

| | Rule | How it is checked |
|---|---|---|
| SP-1 | The system gives memory only while the program starts. `mem.Heap` and `mem.Pages` are named only in a function with `//vare:startup`. Such a function is called only by the first statements of `main`, by another start function, or it is an exported function (§13.2) | the names by the compiler. When the last start function has returned, the runtime refuses: asking for memory of the heap or for pages is then the panic `memory asked of the system after the start`, in every layer, also where the layer still holds memory that it could give. An allocator that was made during the start (an arena, a pool) goes on working inside the memory that it has <!--VR-2014--> |
| SP-2 | No recursion: the calls of the program have no cycle. A call through a function value counts as a call of every function of that type whose value the program takes, and a call of a method of an interface as a call of that method of every type that the program puts into the interface | by the compiler, which prints the cycle <!--VR-2015 front--> |
| SP-3 | The stack has a limit: every function of C or of assembly that is called says how much stack it uses, `//vare:stack <bytes>`, and `varemara stack` then has a number for every entry (§22.9) | the directive by the compiler; the number in it is taken as written, and the report lists such functions <!--VR-2016 front--> |
| SP-4 | Threads are started only while the program starts | `thread.Start` and `thread.NewPool` are named only in a start function and in the first statements of `main` <!--VR-2017 front--> |
| SP-5 | The checks stay: `-no-bounds-check` is refused | by the compiler <!--VR-2018 front--> |
| SP-6 | No error is dropped: a result of a cant function is not assigned to `_` | by the compiler <!--VR-2019 front--> |
| SP-7 | `unsafe` is imported only by the packages that a line `unsafe <import path> ...` of `vare.mod` names. The packages of the library that import it are listed in `std/README.md` | by the compiler <!--VR-2020 front--> |
| SP-8 | A decision has at most six conditions, so that its coverage can be measured (§22.3) | by the compiler <!--VR-2021 front--> |
| SP-9 | The program declares a panic handler (§22.10) | by the compiler, at the function `main` <!--VR-2022 front--> |
| SP-10 | A pointer is looked at before it is used: with the profile the compiler adds a check, and a nil pointer is the panic `nil pointer`. Without the profile it is not checked (§11.5) | a check in the program, with both backends <!--VR-2023--> |
| SP-11 | No call through `reflect` (§24.6): the compiler could not know what is called | by the compiler <!--VR-2024 front--> |

- There is one profile, `safety`, and another name is a mistake of the line (`unknown profile speed`, with the one that there is) and an error of the flag (`UnknownProfile`).<!--VR-3202 front--> The line counts in the `vare.mod` of the program alone, and a module that the program needs is held to the rules that the program asks for, whatever its own line says.<!--VR-3203 front--> `varemara test` takes the line and the flag, and prints no diagnostic of the profile, since the program of the tests has a `main` of its own, which does what no program with the profile may.<!--VR-3204 front-->
- SP-2 looks at every function that the program reaches, also in the packages whose functions are no steps of a route (§12.3), and at every instance of a generic function as a function of its own. A group of functions that can all reach each other has one diagnostic, at the first of them in the order of the source, with the shortest way from it back to itself.<!--VR-3205 front--> A deferred call is a call, and a function literal counts as called by the function that it is written in, besides every place where a value of its type is called.<!--VR-3206 front--> What a thread runs is not called by the function that starts the thread, since it has a stack of its own.<!--VR-3207 front--> A panic is no call of the panic handler either: nothing comes back from it.<!--VR-3229 front-->
- **The start** (SP-1, SP-4). The directive `//vare:startup` stands above a function, one without type parameters that is no method, no `init` and not `main`; it takes no argument.<!--VR-2025 front--> An `init` (§24.2), and what gives the variables of the packages their values, are start functions without the directive, since they run before `main`.<!--VR-2115 front--> A function literal in a start function is no part of the start, but a function of its own, which may run later.<!--VR-3209 front-->
  - **The start of `main`** is the run of its first statements that are each one of: a call of a start function; a declaration or an assignment whose values are such calls (`arena := setup()`); an assignment to `context.allocator` or to `context.temp`. It ends before the first other statement.<!--VR-3210 front-->
  - `thread.Start`, `thread.NewPool` and `mem.NewLocked` are start functions, and so are `mem.Heap` and `mem.Pages`, but these two are not named in `main`.<!--VR-3208 front-->
  - A start function that is called anywhere else, or used as a value, is a diagnostic (`the start function setup is called outside the start of the program`).<!--VR-3211 front--> Only the functions that the program reaches are looked at.<!--VR-3213 front-->
  - An assignment to `context.allocator` in a start function ends when that function returns (§11.1), so it is `main` that gives the program its allocator. A `main` whose start has no assignment to `context.allocator` is the diagnostic `main leaves the heap as context.allocator after the start`.<!--VR-3214 front--> A program that takes no memory says `context.allocator = nil`.
  - **The seal.** Behind the start of `main` the compiler writes a call of `runtime.SealStart()`. From then on the runtime refuses, as SP-1 says, also when the program asks the heap behind another name, which the compiler does not find.<!--VR-3216--> Giving memory back is allowed, and a block of the heap or of the pages that is made smaller stays where it is.<!--VR-3217-->
  - What needs memory of the system later has it since the start. `mem.NewArena` and `Arena.Init` take the first chunk when they are called, `context.temp` before `main`, and a thread that is started has the first chunk of its own `context.temp`, the memory of its start and, with the C library, the table that the threads wait with, from the function that starts it.<!--VR-3218--> A further chunk of an arena comes from the heap or the pages of the system, which refuse it then; an arena over another allocator has its first chunk and no other, so that its calls have an end (SP-2).<!--VR-3243-->
  - The entry function of a freestanding program, which has no `main`, calls its start functions and then `runtime.SealStart()`, in the source, and a program that never calls it is the diagnostic `no call of runtime.SealStart`.<!--VR-3215 front--> What stands behind that call in a start function is no part of the start.<!--VR-3212 front-->
- **What the source says by itself** (SP-5 to SP-8, SP-11). SP-6, SP-8 and SP-11 look at the functions that the program reaches, and at what gives the variables of the packages their values.<!--VR-3227 front-->
  - A build with `-no-bounds-check` of a program with the profile ends with the error `ChecksRemoved`, that of its tests too.<!--VR-3228 front-->
  - An error is dropped where a call stands in an assignment or a declaration and the place of its error is `_`.<!--VR-3221 front--> Another result of the function may go to `_`.
  - The line `unsafe` counts in the `vare.mod` of the program alone: it names the packages of the modules that the program needs too, and such a line of another module allows nothing.<!--VR-3220 front--> The packages of the library that import `unsafe` need no line, since the compiler has their list, which is the column `unsafe` of `std/README.md`.<!--VR-3219 front-->
  - A decision is a whole expression of `&&`, `||` and `!`, wherever it stands, and its conditions are counted as the coverage counts them (§22.3). A decision inside a condition, such as an argument of a call, is one of its own.<!--VR-3222 front-->
  - A call through `reflect` is the use of the method `Call` or `CallSlice` of a `reflect.Value`, also when the method is taken as a value and called later.<!--VR-3223 front--> The function of the runtime that makes the call, `runtime.CallFunc`, counts as one too, and needs no number for SP-3.<!--VR-3258 front-->
- **The nil check** (SP-10) stands in front of every place where a pointer is followed, written out or not: `*p`, `p.f`, `&p.f`, `p[i]` and `p[a:b]` of a pointer to an array, a `range` over such a pointer that reads its elements, the call of a method with a value receiver through a pointer, a field or a method that is promoted through an embedded pointer, and the operations of `sync/atomic` and of `unsafe` on what a pointer points to.<!--VR-3224--> The panic comes before the place is read or written, with the exit code and the route of every other panic (§7).<!--VR-3225--> The call of a method with a pointer receiver checks nothing by itself, and a pointer that is written right there as `&x` is not looked at.<!--VR-3226 front-->
- `//vare:stack <bytes>` stands above a function without a body (§14.1), and says how many bytes of the stack it uses, its return address left out.<!--VR-2026 front--> A function that a program without an operating system supplies to the runtime (§13.1) is declared by the program too, with `//vare:extern vr_os_yield` and its number, and SP-3 asks for that.<!--VR-3245 front-->
- A package of the library is in the profile when all of it passes.<!--VR-2027 front--> `std/README.md` says which are, and for the others which rule they break.<!--VR-2028 front--> A program with the profile that uses one of the others gets the diagnostics of the lines of it that it reaches.<!--VR-2029 front--> The file is then written as `std:` and its path in the library, `std:math/pow.vare:50:6`, and a cycle that goes through a function of the program is told there and not in the library.<!--VR-3256 front-->
  - All of a package is every function and method of it, whether something calls it or not, and of a generic one the instance for `int`, or for what its constraint asks for, natively and over the C library.<!--VR-3257 front-->
  - `runtime`, `mem`, `unsafe`, `sync/atomic`, `math/bits`, `cmp` and `unicode/utf8` are in the profile, for an operating system and without one.<!--VR-3252--> A ported package that breaks a rule stays as Go wrote it.
  - The type of a value in an interface is never an interface type, so the comparison of two interfaces, and the hash of one, count as calls of the functions of the other types alone.<!--VR-3253 front--> A type of the program that has an interface in it, and is put into one, can hold its like, and its comparison is recursion.
  - **An allocator over another one** calls it by its type in a program with the profile, and takes only one that stands lower: first the heap, the pages, an `Arena`, a `Fixed` and a `Pool`; then a `StackFallback`; then a `Failing`; then a `Locked`. Under an allocator of any other type, such as one that the program wrote, `NewStackFallback`, `NewFailing` and `NewLocked` end the program with a panic.<!--VR-3254--> In every other program they take any allocator, as §11.4 says.
  - A tracking allocator is for the tests of a program: its notes are memory that it asks for while it gives some. A program with the profile that names `mem.NewTracking` has a diagnostic (SP-2), and `Tracking.Allocator` returns nil there.<!--VR-3255 front-->
- **What the profile does not show:** that a loop ends, that an arena is large enough, that the numbers of `//vare:stack` are right, and that two threads do not use the same memory.<!--no rule-->

**Coverage of the runtime.** The decisions and conditions of the package `runtime` are measured with `-covermode mcdc` (§22.3) over the test programs and the tests of the library, with both backends and for each layer to the system: the calls of Linux, the C library, and none.<!--VR-2030 front--> Every one that no test covers stands in `uncovered.tsv` with its reason, such as a line that only another system than Linux reaches.<!--VR-2031 front--> The check fails for one that is not covered and not listed, and for one that is listed and covered.<!--VR-2032 front--> It fails too for one that only one of the two backends reached over the C library; what a run reaches only when two threads or a signal meet at the right moment is listed as `sometimes`, and may be covered or not.<!--VR-3259 front--> `scripts/coverage-runtime.sh` is the check (`docs/qualification/README.md`).

### 22.9 The stack, and what a timing tool gets
**The stack.** `varemara stack` prints the most stack that each entry of the program can use: `main`, the function of every thread, and every exported function.<!--VR-2033 front--> It needs a program without recursion (SP-2) and says `no limit: recursion f->g->f` for another one.<!--VR-2034 front-->

```
$ varemara stack ./cmd/brake
entry                  bytes   deepest path
main                    1872   main->control.Step->filter.Apply->runtime.panicCheck->runtime.raise->runtime.callHandler->onPanic
thread sampler.run       944   sampler.run->adc.Read
vr_irq_timer             312   irqTimer->control.Tick
frames: as the native backend writes them
taken as written: adc.Read (//vare:stack 128)
not counted: what the system or the processor puts on the stack at the entry, at an interrupt and at a signal
```

- With the native backend the frames are the compiler's own, and the number is exact for the deepest path.<!--VR-2035 native--> A function with vectors of 256 bits counts 16 bytes more than it may lose when it aligns its frame. The number of `main` and of a thread has the `Context` in it that the start of the program, or of the thread, puts on the stack.<!--VR-3240 native--> On arm64 a call puts nothing there: the frame of a function has the place for the address that it returns to, and a frame with the longer start (§16.4) counts what it may lose when it is aligned to 32 bytes.<!--VR-3359 native-arm64--> On RISC-V a call puts nothing there: the frame of a function has the place for the address that it returns to, and one with the large frame (§16.4) counts the 16 bytes that it may lose when it aligns it.<!--VR-3418 native-riscv64-->
- A call of a function value, or of a method of an interface, counts as SP-2 counts it, and a deferred call too.<!--VR-3241 front--> A function without a body counts with its `//vare:stack`, and a program that calls one without it has no limit, with the name of that function.<!--VR-3242 front--> A thread is every function that `thread.Start`, or another function of the library that starts a thread, may be given.<!--VR-3244 front-->
- A panic of a panic (§22.10) is counted to the function that stops the thread, and the checks of that function itself are not counted.<!--no rule-->
- Through C the frames are the C compiler's.<!--VR-2036 c--> The compiler asks it for them (`-fstack-usage` of gcc and clang), adds them up along its own call graph, and the report names the C compiler and its flags.<!--VR-2037 c--> The number is an upper limit as far as the C compiler's numbers are right;<!--VR-2038 c--> a function whose frame the C compiler calls dynamic has no limit.<!--VR-2039 c--> A function that the C compiler says nothing about was put into its callers and counts as nothing; what every function may use beside its frame is counted below it: the 128 bytes below the stack pointer that x86-64 allows, a call of `memcpy` or another of the four functions that a C compiler calls by itself, and the functions that the C backend writes for operations.<!--no rule-->
- The functions of the C library that the runtime calls have numbers in the library, larger than what the C library of the compiler's own tests takes (glibc on x86-64). They hold for a program that was bound to the C library when it started, so a build over the C library with the profile or with `-stack-limit` is linked with `-z now`.<!--VR-3247--> A program that has another C library, or wants another number, declares the function itself with `//vare:extern` and a larger `//vare:stack`: the largest number counts.<!--VR-3248 front--> A function of the C library without a number (those for files, processes and the network beyond reading, writing, opening and closing) gives `no limit`.<!--no rule-->
- Each program with the profile or with `-stack-limit` is built through gcc with `-fno-ipa-icf` too: otherwise gcc makes one function of two that do the same and does not say so.<!--no rule-->
- The path of a panic to the handler (§22.10) is part of every path that can panic.<!--VR-2040 front-->
- `-stack-limit <bytes>`, a flag of `build` and `run`, fails a build in which an entry can need more, or has no limit: a diagnostic at the entry says how much, with the deepest path.<!--VR-2041 front-->

**Time.** The compiler says nothing about time: not of a function, not of a loop, not of a program. For a tool that works such times out from the executable, `-flow <file>` writes what the compiler knows and that tool does not (`FLOW.md` has the format, which is JSON):<!--VR-2042 front-->

- every function with its symbol, its address and its size, and the file and line of its source;<!--VR-2043 front-->
- every call with the address of its instruction and the function that it calls;<!--VR-2044 front--> for a call through a function value or an interface, every function that it can call (as SP-2 counts);<!--VR-2045 front-->
- every loop with the addresses of its start and of its jumps back, its line, and its limit where the source has one: `for i := range 16`, a `range` over an array, a count that is a constant.<!--VR-2046 front--> The last form is `for i := a; i < b; i += c` with constants, up or down, whose body leaves `i` alone.<!--VR-3249 front--> Another loop has no limit in the file, and the user gives one to the tool;<!--VR-2047 front-->
- whether the calls have a cycle.<!--VR-2048 front-->

The instructions that call and jump back are all of them: those of a check that fails, and those that the backend writes for an operation, too.<!--VR-3250 native--> On RISC-V a call of a function by its name, and a jump back of more than 1 MB, are two instructions, `auipc` and `jalr`: the address is that of the first.<!--VR-3419 native-riscv64--> The program is the same with and without the flag, and the same source gives the same file.<!--VR-3251 front-->

In the checked mode the machine code follows the source statement by statement, so these facts hold for the machine code as they stand. Through C the file has names and lines and no addresses.<!--VR-2049 c-->

### 22.10 The panic handler
A panic (§7, §11.5) calls the panic handler.<!--VR-2050--> A freestanding program and a program with the safety profile must declare it;<!--VR-2051 front--> a hosted program may, and has the one of the runtime otherwise, which does what §7 says:<!--VR-2052-->

```go
//vare:panic
func onPanic(p *runtime.Panic) {
	outputs.AllOff()
	n := p.Text(report[:]) // into memory that was there before
	uart.Write(report[:n])
	for {
	}
}
```

`runtime.Panic` has the kind of the panic (`p.Kind`: an index, a division by zero, no memory, a call of `panic`, and the others of §11.5), its message (`p.Message`, bytes of the program that are not copied), and the file and the line (`p.File`, `p.Line`).<!--VR-2053--> `p.Text(buf)` writes the two lines of §7 into a buffer and returns their length;<!--VR-2054--> `p.Route(buf)` the route alone, `main->Game.run`.<!--VR-2055--> What has no room in the buffer is left out.

- **The kinds** are constants of the type `runtime.PanicKind`. The checks have `PanicDivide`, `PanicIndex`, `PanicSlice`, `PanicShift`, `PanicUnreachable`, `PanicNilInterface`, `PanicNilFunc`, `PanicStringSlice`, `PanicUintIndex` (an index of an unsigned type above the largest `int`), `PanicSliceMax` (the last two of three bounds) and `PanicNilPointer`; a call of `panic` has `PanicCall`, a request that got no memory `PanicNoMemory`, a `make` with a length that nothing can have `PanicMake`, a type assertion `PanicAssert`, a type whose values cannot be compared `PanicUncomparable`, and what else the runtime finds `PanicRuntime`.<!--VR-3231-->
- **The numbers of a check** are `p.A`, `p.B` and `p.C`, in the order in which its text has them: the index and the length, the bounds and the capacity, the count of a shift.<!--VR-3232--> They are of the type `int`, and where a word has 32 bits of the type `int64`, since an index of 64 bits fits no `int` there.<!--VR-3370--> The message of a check is its text without them: `index out of range`.
- **The place** is that of the statement for a check, a call of `panic` and a type assertion. A panic that a function of the runtime finds (no memory, `make`, a comparison, a map) has the place where the innermost function of the route is declared.<!--VR-3233-->
- **The directive** stands above a function that is no method, has no type parameters and is not `main`, and that has no other directive which says who calls it.<!--VR-3236 front--> The tests of a program have the handler of the runtime, also when its package `main` has one.<!--VR-3230-->
- **`//vare:noreturn`** stands above a function without a body and without a result, into which the compiler does not see; in the library `runtime.Exit` and `os.Exit` have it.<!--VR-3239 front-->

The compiler checks that:

- there is exactly one such function, in the package `main`, with this parameter and no result, and that the program neither calls it nor uses it as a value;<!--VR-2056 front-->
- **it never returns:** it has no `return`, and every way through it ends in `for { }` without a `break` or in a call of a function with `//vare:noreturn` (a function without a body, §14.1, or one of the runtime such as the one behind `os.Exit`);<!--VR-2057 front-->
- **it allocates nothing:** neither it nor any function that it can call (as SP-2 counts) has a `new`, a `make`, an `append`, a `clone`, a `here`, an assignment to an element of a map, or a parameter of the type `mem.Allocator`.<!--VR-2058 front-->

The last two are checked for every program with a handler, with or without a profile; each place that asks for memory is told where the handler, or a function of the program that it calls, does so, with the way there.<!--VR-3238 front--> Giving memory back is no mistake.

**What holds when it runs:**

1. It runs once.<!--VR-2059--> A panic while it runs, in any thread, does not call it again: the thread stops for good, in a freestanding program with the instruction that halts the processor, in a loop;<!--VR-2060--> a hosted program ends with the exit code 2 and writes nothing.<!--VR-2061--> The handler of the runtime has one thing more to do, to write its text: a thread that panics meanwhile waits until the program has ended.<!--VR-3234-->
2. It runs on the stack of the thread that panicked, and `varemara stack` has counted it there (§22.9).<!--VR-2062-->
3. Nothing was undone: no deferred call has run and none will, a lock that was held is held, and other threads go on until the handler ends the program or stops them.<!--VR-2063-->
4. The operation that failed has changed nothing: nothing was written outside an array, nothing was divided.<!--VR-2064--> What the statement did before that operation stays done.<!--VR-2065-->
5. `context.allocator` and `context.temp` refuse every request while it runs, and the route of the context is whole and can be read.<!--VR-2066-->
6. `p` and what it points at are memory of the runtime that was there when the program started.<!--VR-2067-->
7. Interrupts are as they were.<!--VR-2068--> A freestanding handler turns them off if it must.

**What does not reach it:** what the language does not check and the processor reports or does not notice. Using memory after it was freed. A stack that is too small: the language does not check the stack, which is why §22.9 gives the number to make it large enough. A fault of the processor, which goes to the system or to the fault handler of a freestanding program. A nil pointer reaches it only with the safety profile (SP-10).

A hosted build without the profile needs no handler of its own, with or without `-checked`.<!--VR-2069 front--> The handler of the runtime writes a message of any length whole.<!--VR-3235-->

### 22.11 Strict C (O32)
`-strict-c` makes the C backend write C that keeps to a small set of written rules, SC-1 to SC-12 below.<!--VR-2070 c--> They are rules of this specification: they come from what C11 itself leaves undefined or open, and from what is usual for code that has to be reviewed line by line. "Strict C" is the name of this set. The compiler does not say that the C follows any standard but C11.

The rules cover all generated C sources and headers, including the program, the library, the runtime, the helpers and `threads.c`.<!--VR-2071 c--> The C files of a program itself (§14.2) are the program's and are not touched or checked.<!--VR-2072 c--> The flag chooses the C backend, and is a mistake with `-backend native`.<!--VR-2073 front-->

| | Rule | How it is checked |
|---|---|---|
| SC-1 | Plain C11: nothing that only gcc or clang knows, and no warning turned off in the file | both compilers build the file with `-std=c11 -pedantic-errors -Wall -Wextra -Werror`, and a test looks for the words that only they know <!--VR-2074 c--> |
| SC-2 | The meaning of integer arithmetic does not depend on a flag of the C compiler: arithmetic on signed numbers that wraps around (§7.1), their shifts and divisions, and a conversion to a signed type that may not fit are helper functions that C11 defines for every value; arithmetic on a number below 32 bits without a sign, which C would do with an `int`, is done with `uint32_t` | the file is built without `-fwrapv`, the test programs run under the undefined-behaviour sanitizer, and a test works out the type of every expression of the C <!--VR-2075 c--> |
| SC-3 | A function with a result has one `return`, its last statement; one without a result has none | a test reads the C of every test program <!--VR-2076 c--> |
| SC-4 | No `goto`, no label and no `continue`, and `break` only in a `switch`. A loop is left through its condition | the same <!--VR-2077 c--> |
| SC-5 | Every `if`, `else` and loop has braces; every `switch` has a `default`, and every case ends with `break` | the same <!--VR-2078 c--> |
| SC-6 | A pointer is not converted to a pointer of another type where the type is known: a slice and a dynamic array have a C type of their own for each type of element. A pointer may become a `void *`, which C11 defines and which claims nothing; what makes a pointer with a type of a `void *`, of a number or of a pointer to another type is an exception, with its reason | the same, with the list of exceptions <!--VR-2079 c--> |
| SC-7 | Every conversion between numbers of different kinds or sizes is written out, a constant has the type of its use, and a truth value is no number | the same, and `-Wconversion -Wsign-conversion` of both compilers <!--VR-2080 c--> |
| SC-8 | No macro makes code. The preprocessor is used for three headers of C11 (`stdbool.h`, `stddef.h`, `stdint.h`, and `stdatomic.h` in a program with atomic operations) and for `#line`. Project headers may be included by literal path with a path-derived include guard whose macro has no replacement text | a test reads the C <!--VR-2081 c--> |
| SC-9 | Every variable has a value from its declaration on, every function and every object is defined once and is `static` when one file uses it, and every function has a prototype before it is used. What no file uses is not written | both compilers (`-Wmissing-prototypes`, `-Wuninitialized`), and a test <!--VR-2082 c--> |
| SC-10 | The result of a function is used, or dropped with `(void)` | a test reads the C <!--VR-2083 c--> |
| SC-11 | A freestanding program calls no function of a C library. A hosted one calls the ones that the document lists, and no other | a test reads the C for every name that it does not define <!--VR-2084 c--> |
| SC-12 | Two functions or variables of the program differ in the first 31 characters of their names, the number that C11 promises for what the linker sees; the `static` ones too | a test reads the C <!--VR-2085 c--> |

- **Names.** The C type of a slice is `vr_slice_` and the name of the type of its elements, `vr_dyn_` for a dynamic array: `vr_slice_int32`, `vr_slice_main_Point`, `vr_slice_vr_slice_uint8`, `vr_slice_ptr_main_Point` for `[]*Point`. They have the layout of §21, which the C asserts. A symbol of more than 31 characters (§16.5 allows 200) is `v<n>_<symbol>`, where n is its place among the long symbols of the program in the order of their names; `-keep` leaves the file `symbols.tsv` beside the C, with both names of each.<!--VR-3138 c-->
- **Exceptions.** A line of the C that does not keep a rule ends with the number of the reason: `/* E-2 */`. The numbers are the headings of `EXCEPTIONS.md`. The first lines of a file name the flags that change what a C compiler makes of C11, with their numbers.<!--VR-3139 c-->
- **What has no size.** C11 has no struct without members and no array without elements. Such a type is a struct with one byte in C, for a variable, a parameter, a result and what a pointer points to. No value of it is read or written, and a field or an element of such a type is not in the C, so the layout of §21 and what `unsafe.Sizeof` says stay as they are. The field behind one keeps its place with `_Alignas`.<!--VR-3140 c-->
- **Comparisons** that have one result for every value of their variables (`u >= 0`, `x == x`) are written as that result, and a variable that is assigned to itself is not written, since both compilers warn about them. A question that `min` or `max` with a constant would ask twice, or for the same answer, is asked once or not at all.<!--VR-3141 c-->
- **What never returns.** A function without a result whose every way ends in a panic, in a loop that nothing leaves, or in a call of another such function is `_Noreturn`, and so are `abort`, `exit` and `_exit`: whoever reads the C, a person or a tool, need not ask what comes after a call.<!--VR-3142 c-->
- **Long strings.** C11 promises 4095 characters in a string literal (5.2.4.1). The bytes of a longer one are a list of numbers.<!--VR-3143 c-->
- **The address of a function** goes into a word that holds any address, and back, through `uintptr_t`: C11 converts no pointer to a function to one to an object.<!--VR-3144 c-->
- **The processor.** No line of strict C is for one processor, so a program built with it is told that there is nothing to use: `cpu.Has` is false for every feature.<!--VR-3145 c--> `-strict-c` with `-cpu` is refused.<!--VR-3146 front-->
- **The sanitizers.** The other C asks the preprocessor whether it is built with one. Strict C is written for the build that it is for: with `-sanitize` or `-sanitize-threads` it has the lines that tell the sanitizer something, without them it has not.<!--VR-3147 c-->
- A program built with `-strict-c` has no vectors: each operation on one is a loop, as with `-no-simd` (§5.4). The vector types belong to gcc and clang, and what a sum of two of them means for signed numbers depends on `-fwrapv` (SC-1, SC-2). `simd.Enabled()` is false, and `//vare:cpu` changes nothing in the C.<!--VR-3148 c-->
- `docs/qualification/strict-c/RULES.tsv` has each rule with the test or the flag that checks it, and `EXCEPTIONS.md` every place where the C does not keep a rule, with the reason: the word of an interface that holds values of many types (SC-6), and `-fno-strict-aliasing`, which stays, because the runtime looks at memory as bytes and as values.<!--VR-2086 front-->
- When `clang-tidy` is installed, a test also runs it over the C of every test program, with the checks of the rows of kind `tidy` in `RULES.tsv`: `bugprone-*` and `clang-analyzer-*`, without the ones that a row takes out with its reason.<!--VR-2087 c--> They ask for no rule of their own and stand under SC-1. The analyzer goes less deep than by itself (`mode=shallow`, `max-nodes=4000`). A finding fails the test.<!--VR-2088 c--> Without the tool that test is skipped with a message that names it.<!--VR-2089 c-->
- Every test program is built with `-strict-c` by gcc and by clang, run, and its output compared with that of the normal build. The tests of the library, of the examples and of the tools are run in the same builds.<!--VR-2090 c-->

A function as the C backend writes it today (without its `#line` lines), from this source:

```go
func average(xs []int32) int32 {
	var sum, n int32
	for _, x := range xs {
		if x < 0 {
			continue
		}
		sum += x
		n++
	}
	if n == 0 {
		return -1
	}
	return sum / n
}
```

```c
int32_t main_average(vr_ctx *ctx, vr_slice xs) {
    vr_frame frame = {0};
    int32_t sum = 0;
    int32_t n = 0;
    vr_slice t = {0};
    int64_t t_1 = 0;
    int64_t index = 0;
    int32_t x = 0;
    int32_t t_2 = 0;
    frame.parent = (*ctx).route;
    frame.fn = (void *)(&main_average_step);
    (*ctx).route = &frame;
    sum = (int32_t)0;
    n = (int32_t)0;
    t = xs;
    t_1 = t.len;
    index = 0;
    for (;;) {
        if (index >= t_1) {
            goto L1;
        }
        x = *((int32_t *)t.data + index);
        {
            if (x < (int32_t)0) {
                goto L2;
            }
            sum = sum + x;
            n = n + (int32_t)1;
        }
    L2:;
        index = index + 1;
    }
L1:;
    if (n == (int32_t)0) {
        (*ctx).route = frame.parent;
        return (int32_t)-1;
    }
    if (n == (int32_t)0) {
        vr_panic(ctx, 1, 0, 0, 0); /* DivideByZero */
    }
    t_2 = vr_div_s32(sum, n);
    (*ctx).route = frame.parent;
    return t_2;
}
```

The same function with `-strict-c`; the helper functions that it calls, and the type of its slice, stand at the start of the file:

```c
struct vr_slice_int32 {
    int32_t *data;
    int64_t len;
    int64_t cap;
};
static inline int32_t vr_s32(uint32_t x) {
    return x <= (uint32_t)INT32_MAX ? (int32_t)x : -1 - (int32_t)~x;
}
static inline int32_t vr_add_s32(int32_t x, int32_t y) {
    return vr_s32((uint32_t)x + (uint32_t)y);
}
```

```c
static int32_t main_average(vr_ctx *ctx, vr_slice_int32 xs) {
    vr_frame frame = {0};
    int32_t sum = (int32_t)0;
    int32_t n = (int32_t)0;
    vr_slice_int32 t = {0};
    int64_t t_1 = INT64_C(0);
    int64_t index = INT64_C(0);
    int32_t x = (int32_t)0;
    int32_t t_2 = (int32_t)0;
    int32_t result = (int32_t)0;
    bool left_L2 = false;
    bool done = false;
    frame.parent = (*ctx).route;
    frame.fn = (void *)(&main_average_step);
    (*ctx).route = &frame;
    sum = (int32_t)0;
    n = (int32_t)0;
    t = xs;
    t_1 = t.len;
    index = INT64_C(0);
    while (index < t_1) {
        x = *(t.data + index);
        left_L2 = false;
        {
            if (x < (int32_t)0) {
                left_L2 = true;
            }
            if (!left_L2) {
                sum = vr_add_s32(sum, x);
                n = vr_add_s32(n, (int32_t)1);
            }
        }
        index = vr_add_s64(index, INT64_C(1));
    }
    if (n == (int32_t)0) {
        result = (int32_t)-1;
        done = true;
    }
    if (!done) {
        if (n == (int32_t)0) {
            vr_panic(ctx, 1, INT64_C(0), INT64_C(0), INT64_C(0)); /* DivideByZero */
        }
        t_2 = vr_div_s32(sum, n);
        result = t_2;
    }
    (*ctx).route = frame.parent;
    return result;
}
```

| What changed | Rule |
|---|---|
| a `continue`, a `break` and a jump out of a block set the flag of what they leave (`left_L2`), which the statements after them ask, one stretch after the other and not one inside the other, and which the condition of a loop asks first | SC-4 <!--VR-2091 c--> |
| an early `return` sets the result and the flag `done`; the one `return` is at the end, and what every way out does last, the leaving of the frame and the deferred calls that all of them run, stands once before it | SC-3 <!--VR-2092 c--> |
| `sum + x` is a helper function that works with unsigned numbers and gives the signed result back by a way that C11 defines for every value. (gcc and clang write the one instruction for it that they write for `sum + x`, from `-O1` on.) A file has the helper functions that it calls | SC-2 <!--VR-2093 c--> |
| a constant says its type, `INT64_C(1)` and `(int32_t)1` | SC-7 <!--VR-3149 c--> |
| the slice has the type of its elements, so an element is reached without a conversion of a pointer | SC-6 <!--VR-2094 c--> |
| the function is `static`: no other file uses it | SC-9 <!--VR-3150 c--> |

```
$ scripts/strict-c.sh
gcc 16.2.1 and clang 23.1.6 with -strict-c: 604 programs built and run, 0 differences
rules checked by a test: 9 of 12; by the C compilers: 3 of 12; exceptions: 19
clang-tidy 23.1.6: the C of 607 programs, 0 findings
```

**The words.** The documents say what the tests check: "the C that `-strict-c` writes keeps the rules SC-1 to SC-12 of this specification, but for the listed exceptions, for the test programs of this repository".<!--VR-2095 front--> They name no other set of rules.<!--VR-2096 front-->

### 22.12 The same bytes, and what built what
**The same inputs give the same bytes.** The inputs of a build are the bytes of the source files, the flags, the target, the compiler, and for a build through C the C compiler.<!--VR-2097--> Nothing else changes what is written: not the directory that the program lies in, the time, the user, the language of the system, the variables of the environment, the number of processors, or the cache.<!--VR-2098-->

A directory without a `vare.mod` is a module with the name of the directory (§4.1), which a trace prints (§9.3): the name of that one directory is then an input, and the place where it lies is not.<!--VR-3263-->

- The native backend writes the same executable, byte for byte.<!--VR-2099 native--> The C backend writes the same C files and headers byte for byte, and passes the C compiler what it needs to do the same (`-ffile-prefix-map`);<!--VR-2100 c--> the C compiler runs at the project root with relative source names (a sanitizer writes that name into the program), and is told to write the work directory of the build as `.` and the one of a package by its place in the module, as the lines of Varemara are named (§25.5);<!--VR-3264 c--> the executable is then the same as far as that C compiler repeats itself, which the tests check for the gcc and clang of the machine.<!--VR-2101 c-->
- The compiler itself is built by `scripts/build.sh`, which gives the same bytes from the same commit and the same Go toolchain in any directory.<!--VR-2102 front--> It sets every setting of Go that changes the bytes, whatever the environment has for it, uses the toolchain that it is given and no other (`GO`, the Go command, and `GCFLAGS`, flags for Go's compiler, are its two variables), and writes the commit into the compiler itself: what Go writes about a commit (`-buildvcs`) has the nearest tag in it, so a clone without the tags would give other bytes.<!--VR-3266 front-->

**The compiler says what built it:**

```
$ varemara version -v
varemara 0.13.0
commit: 3f2c9a1e5b0c… (no changes)
built with: go1.27.3 linux/amd64, -trimpath, CGO_ENABLED=0
this file: sha256 9b1d…
library: sha256 77aa… (std, inside the compiler)
backends and their targets:
  native: linux/amd64, freestanding/amd64
  c (through gcc or clang): linux/amd64, freestanding/amd64
```

- The hash of the library is the SHA-256 over, for each file that the compiler carries in the order of its path, byte by byte: the path, a zero byte, the length of the file in decimal digits, a zero byte, and the bytes of the file.<!--VR-3267 front-->
- The line `commit` ends with `(with changes)` when a file of the tree was not the one of the commit, or was not in it. A compiler that something else than the script built says `commit: unknown (not built by scripts/build.sh)`.<!--VR-3268 front-->

**A build writes down what it was made of.** `-manifest <file>` writes every input with its hash, the flags, the tools and the outputs, as JSON with sorted keys and without a time, so that the manifest is the same when the build is.<!--VR-2103 front--> `varemara manifest check <file>` builds again and says what differs.<!--VR-2104 front--> `docs/qualification/README.md` has the format.

```json
{
  "checked": {"by": "varecheck 0.13.0", "entries": 1, "functions": 212, "not_shown": 0, "tables": 38, "taken": ["cmd/brake/one_amd64.s"]},
  "command": ["build", "-backend", "native", "-checked", "-o", "brake", "-target", "freestanding/amd64", "./cmd/brake"],
  "inputs": [
    {"path": "cmd/brake/main.vare", "sha256": "…"},
    {"path": "example.org/units@v1.2.0:text/log.vare", "sha256": "…"},
    {"path": "std:runtime/panic.vare", "sha256": "…"},
    {"path": "vare.mod", "sha256": "…"}
  ],
  "modules": [{"path": "example.org/units", "sha256": "…", "version": "v1.2.0"}],
  "outputs": [{"path": "brake", "sha256": "…"}],
  "target": "freestanding/amd64",
  "tools": [{"name": "varecheck", "path": "~/bin/varecheck", "sha256": "…", "version": "varecheck 0.13.0"}],
  "varemara": {"commit": "3f2c9a1e5b0c… (no changes)", "go": "go1.27.3", "library": "77aa…", "sha256": "9b1d…", "version": "0.13.0"}
}
```

- The inputs are the files that the compiler read, the ones of the library that is inside it too, and the files that a C compiler read for the packages of the program, without the headers of the system; the outputs are the program or the library with its header (§23.3), the file of `-flow` and what `-keep` keeps.<!--VR-3269 front--> A path is the one from the directory of the module, and nothing in the file says where that lies, who built it or on which machine.
- The command makes the same program again on any machine that has the compiler and the inputs: it names the backend, the output and the C compiler also when the call left them open, and the features of the processor in place of `-cpu native`; a `-sysroot` that lies outside of the module is not named, since another machine has the files of that system elsewhere, and says where with `VAREMARA_SYSROOT_ARM64`.<!--VR-3270 front--> A build that writes a manifest does not take its program from the cache (§16.2).
- With `-checked` the manifest has what the validator showed, the files that it took as written, and its own file among the tools. The command names a validator only when it lies in the module; otherwise the check takes the one beside the compiler, and its line `differs: tool varecheck` says that it is another file.<!--VR-3276 front-->
- `manifest check` runs in the module of the program and writes nothing into it. A line is `differs: input cmd/brake/log.vare: 9b1d… in the manifest, c04e… now`, for the compiler, each tool, each input, each module and each output, in this order; the exit code is 1 when a line was written, and nothing is written when nothing differs.<!--VR-3271 front-->

### 22.13 Releases, and two toolchains
**A release has checksums and a signature.** `scripts/release.sh <version>` builds the compiler for each target from the tag and writes `SHA256SUMS`.<!--VR-2105 front--> It makes no release of a tree that does not stand on the tag or has changes, of a compiler that says another version than the tag, or of a file that is not the same when it is built twice, the second time in a fresh clone and with an empty cache of Go.<!--VR-3273 front--> `scripts/release-sign.sh` signs that file;<!--VR-2106 front--> the owner runs it. It is given the file of the public key, whose name ends in `.pub`, and refuses any other.<!--VR-3274 front--> `scripts/release-verify.sh <directory>` checks the files against `SHA256SUMS`, and that against its signature; a signature that is not there, or that there is no key for, is said to be not checked, with an exit code of its own.<!--VR-3275 front-->

**The private key is the owner's (O31).** No script and no assistant makes one, reads one or stores one. The signing script is given the public key, and the agent of the owner's system, which holds the private one, makes the signature. The public key is in the repository, in `docs/release/allowed_signers`, put there by the owner. Until it is, a release has checksums and no signature, and `docs/RELEASING.md` says so.

```
$ sha256sum -c SHA256SUMS
varemara-0.13.0-linux-amd64: OK
$ ssh-keygen -Y verify -f allowed_signers -I varemara-release -n varemara -s SHA256SUMS.sig < SHA256SUMS
Good "varemara" signature for varemara-release with ED25519 key SHA256:…
```

**Two toolchains.** The compiler is written in Go, so the Go toolchain could put a mistake, or something worse, into it. `scripts/ddc.sh` builds the compiler with two Go toolchains, lets both compilers build every test program with both backends, and compares what they wrote, byte for byte.<!--VR-2107 front--> A line names each file that differs, with its program and its compiler, and the exit code is then 1; so it is when one of the compilers builds a program that another refuses. Without a second toolchain the script compares the build without Go's optimizer alone, and says so.<!--VR-3272 front-->

```
$ scripts/ddc.sh go1.27.3 go1.28.0
compiler A: go1.27.3, sha256 9b1d…
compiler B: go1.28.0, sha256 c04e…
compiler A without Go's optimizer: go1.27.3 -gcflags=all=-N -l, sha256 51aa…
programs: 437   files compared: 874 (native executables, C files)   different: 0
```

- **What it shows:** the two toolchains made compilers that write the same. A mistake or a change in one of them that reaches what Varemara writes would be a difference.<!--no rule-->
- **What it does not show:** anything about a fault that both toolchains have. The whole method of diverse double-compiling needs a compiler that builds itself, and Varemara's is built by Go. Both toolchains here are also releases of the same Go compiler, since no second Go compiler builds this code today; the script takes any two commands, and a third build with Go's optimizer off (`-gcflags=all=-N -l`) is compared too.<!--no rule-->

### 22.14 What stays with the user

**Development and qualification.** In a source checkout, `varemara dev validate` selects development (`-quick`, `-affected`), milestone (`-milestone`) or full release (`-release`) checks. `-status`, `-failed` and `-resume` inspect, retry and continue the last selection. During development run quick checks and focused regressions. Inspect the affected plan before running it and select individual tests if it expands to the full suite. Defer all full runs, including milestone checks and retries, until every planned milestone is developed (O25). Each developed product milestone can enter `main` as an experimental `vX.Y.Z-alpha.YYYYMMDDHHMMSS` under rule 14 (O62). The 14 digits give the UTC year, month, day, hour, minute and second chosen before the final checks. The compiler and validator report the same version including the suffix. Rebuilding the tag preserves that timestamp. For a public repository the release workflow publishes each new alpha as a visible prerelease as soon as the archives and checksums are ready (O63). Full qualification runs on the exact candidate for a plain version tag once development is complete and the owner permits it. It checks every available variant. Only matching results count and every omission stays visible in the logs. The runner may partition the tests and reuse identical evidence. For an isolated standard library change, [rule 14](VALIDATION.md#qualifying-a-library-change) permits prior results for checks whose complete effective inputs and successful execution can be verified. Always build and smoke-test the exact candidate and rerun checks of affected packages and their dependents. Changes to the runtime, allocators, compiler or shared infrastructure, or an unknown scope of impact, require a fresh full run. Independent configurations can run concurrently in a shared worker pool. Checks that depend on the same mutable state run in order. The test harness may share generated C between readers and reuse host C objects during development. These caches are separate from the compiler cache of §16.2. See [rule 14](IMPLEMENTATION.md#rules) for publication, the applicable implementation step for any special checks and [validation](VALIDATION.md) for commands.

`scripts/evidence.sh` runs every check of this section on the user's machine, for the version in front of it, and writes one directory with what each check printed, the versions of the tools, and a list of the checks that did not run.<!--VR-2108 front--> A check that cannot do its work, because a tool is missing or the version does not have it, is "not done", with the reason, and stands before the others in the summary; so does a case that a test skipped.<!--VR-3284 front--> The script ends with 0 only when no check failed.<!--VR-3285 front--> `docs/qualification/SAFETY-MANUAL.md` says how to use the compiler for such work: which flags the evidence is for, what the checks show and do not show, and the known issues.<!--VR-2109 front-->

- **The compiler under bad conditions.** A file that cannot be read, a disk that is full, a place that cannot be written to, a C compiler that fails or is missing, a damaged cache, no memory, a build that is stopped half way: the compiler ends with a message and an exit code that is not 0, and leaves no output file.<!--VR-2110 front--> An output is written under another name and renamed when it is whole.<!--VR-2111 front--> Tests make each of these happen.
  - **Every file goes this way:** the program or the object file, the files of `-keep`, the manifest, `cant.lock`, the evidence of tests, and a profile, which the program writes under the temporary name that the compiler gives it.<!--VR-3278 front--> The name is `.varemara-` and 16 hexadecimal digits, in the directory of the file. What is no file, such as `/dev/null`, is written where it is.
  - **The file of an earlier build stays as it was** when the build does not come to its end.<!--VR-3279 front--> The one exception is a build with `-checked` whose validator does not show the program, or is missing, or fails (§22.4). A file of `-keep` is whole by itself and stays also when a later part of the build fails: the C that a C compiler refuses is what somebody wants to look at.
  - **A signal.** `SIGINT`, `SIGTERM` and `SIGHUP` stop a build: the C compiler or the validator that it waits for is ended with everything that it has started, the temporary files are taken away, and the exit code is 128 plus the number of the signal, also when the C compiler got the signal too and has ended first.<!--VR-3280 front--> When the program of `run`, `test` or a tool runs, `SIGTERM` and `SIGHUP` are sent on to it, and `SIGINT`, which a terminal gives to both, is left to it, unless it came while the program was being started, when the compiler sends it on; the compiler waits for the program, takes its temporary files away, and has its exit code; `test` with the packages of a tree has the exit code 128 plus the number of the signal then, unless every package passed.<!--VR-3281 front-->
  - **What cannot be cleaned up:** when the system ends the compiler itself (`SIGKILL`) or gives it no memory, a file with a temporary name may stay behind. The final name has nothing new then either.<!--VR-3283 front-->
- **What the user does:** decides what the tool can do to their product and how a mistake would be found (the classification of the standard); qualifies the C compiler, the linker and the C library when the build goes through C; trusts or tests the processor and the system; and runs the evidence for the version and the flags that they use.<!--no rule-->

## 23. Systems and processors (O33)

Varemara builds programs for Linux, Android, macOS and iOS, on x86-64 and on arm64, and for a machine without a system (§13).

**What "for a phone" means.** The compiler builds the part of an app that is written in Varemara, as a library that the app loads, and command-line programs. It has no package for the screen of Android or of iOS: the screen is written in Kotlin or Swift, with the tools of the system, and calls the library through functions of C (§13.2). An app is put together, signed and installed by those tools and by its owner. An assistant never handles a signing identity or a provisioning profile, as it never handles a key (O31).

### 23.1 Targets

| `-target` | Native backend | Through C, with | The layer (§16.6) | What is built |
|---|---|---|---|---|
| `linux/amd64` | yes | gcc or clang on the target, a cross compiler elsewhere | system calls, or the C library | programs, libraries |
| `linux/arm64` | yes (M36) | a cross compiler with its files of the system | system calls, or the C library | programs, libraries |
| `android/arm64` | yes, with `-backend native` | NDK Clang | system calls, or Android's C library | programs for `adb shell`, libraries for an app |
| `android/amd64` | no | NDK Clang | Android's C library | programs for `adb shell`, libraries for an app |
| `darwin/arm64` | yes (M51) | Apple's clang | the system's library, always | programs, libraries |
| `darwin/amd64` | no | Apple's clang | the system's library | programs, libraries |
| `ios/arm64`, `ios-simulator/arm64` | object files (M52) | the clang of Xcode, with the files of the system that Xcode has | the system's library | static libraries for an app; programs for the simulator, which the tests run |
| `linux/riscv64` | yes (M47) | a cross compiler with its files of the system | system calls, or the C library | programs, libraries |
| `windows/amd64` | yes | the gcc of MinGW-w64, or clang | the libraries of the system, always | programs (`.exe`), libraries (`.dll` with `lib<name>.dll.a`, and `lib<name>.a`) |
| `wasip1/wasm32` | no | clang, and `wasm-ld` | the functions that WASI gives a module, called from Varemara without a C library | a module for a runtime such as `node` or `wasmtime` |
| `js/wasm32` | no | clang, and `wasm-ld` | a few functions that `varemara.js`, a file of the compiler, gives the module | a module and that file, for a web page |
| `freestanding/amd64` | yes | gcc, clang | the program's own (§13) | object files, executables |

- On macOS and iOS a program reaches the system through the system's library and never through system calls of its own, also when the native backend built it: Apple keeps only the library the same from one version to the next.
- `varemara version -targets` has a line for each target, in the order of the table, with what builds it on this machine, or what it would need: `linux/amd64: native, through C (gcc, clang)`, `linux/arm64: native, through C (clang with -sysroot)`, `android/arm64: native, through C (clang of the NDK)` or `android/arm64: native, needs the NDK (ANDROID_NDK_HOME) for C and libraries` (§16.1).
- A `-target` that is not in the list is an error that names the list, `UnknownTarget`.<!--VR-3292 front--> One that is in the list and that this version does not build is the error `NotImplemented`.
- On Windows, as on macOS, a program reaches the system through the system's own libraries. The oldest Windows is 10; a socket with a path (`net`'s `unix`) needs its release 1803.<!--no rule-->
- A module of WebAssembly has a word of 32 bits: there an `int` and a pointer have 32 bits (the tag `wordsize32`, §24.4), and the layouts of §21, which are given in words, are half as large. It has no threads: `thread.Start` fails with `StartFailed`. An exported function (§13.2) is a function that the page or the runtime calls.
- **How a module is built.** The C goes through clang, `--target=wasm32 -ffreestanding -nostdlib`, or the clang that `-cc` names, and `wasm-ld` links it. The module has a stack of 8 MB, as the main thread of a system has, which lies below the data: a stack that overflows is a fault, and no data was changed. What a program does not use of it costs no memory of the machine. That stack is what `varemara stack` counts;<!--VR-3381 c--> the engine that runs the module keeps the returns and other values elsewhere, with a limit of its own, about 1 MB in a browser. What of the library calls itself for each level of a text, such as `encoding/json`, refuses the text at a lower depth than elsewhere (its `PORT.md` says at which). It shows its memory under the name `memory`, and the function `_start`, which the runtime has: it runs the program and ends with its exit code.<!--VR-3372 c--> It uses the instructions for vectors of 128 bits, which browsers and runtimes have had since 2023; with `-no-simd` it has none of them. Without `-o` the file is called `hello.wasm`, for a directory `hello`. Without `wasm-ld` a build fails with `NoWasmLinker`. There is no native backend and no sanitizer for the target.<!--VR-3373 c--> The checked mode (§22.4) works there through C: the layouts in the lowered form are those of a word of 32 bits, and the functions of the host stand in the C under the names that their directives give them.<!--VR-3395 c-->
- **What WASI gives a program** is the layer of the runtime (§16.6): the standard streams, the clocks, random bytes, the arguments and the environment, and files.<!--VR-3374 c--> It has no current directory, so the runtime keeps one: it is the one that the variable `PWD` of the environment names, and the directory that the host opened with the name `.` is that one. A path is looked up, without `.` and `..`, in the directory of the host with the longest name that it starts with, and is `NotExist` when there is none.<!--VR-3375 c--> A file has no permissions there: a directory shows 0700 and a file 0600, and `os.Chmod` changes nothing, as in Go.<!--VR-3376 c-->
- **What a module cannot have:** a socket, a pipe, a second program, a signal, another thread. The call of the runtime returns the error number `ENOSYS`, and the package fails with the tag that it has for a call that the system refuses, `Failed`; `exec.Cmd.Start` fails with `Unsupported`, and `thread.Start` with `StartFailed`.<!--VR-3377 c--> A lock that is held already, and a wait that nobody can end, is a panic, since the one thread would sleep for ever.<!--VR-3378 c-->
- On WASI the runtime holds a directory listing from its first read until the file is closed or rewound. Removing an earlier entry leaves the positions in that listing intact. Seeking to offset zero frees the listing and the next read takes a fresh one.<!--no rule-->
- **For a web page** the layer stands on four functions that `varemara.js` gives the module, declared with `//vare:import varemara <name>`: `write(fd int32, p *byte, n int32)`, `now() float64` (milliseconds since 1970), `random(p *byte, n int32)` and `exit(code int32)`. Programs using `syscall/js` also import the synchronous value operations of §17.10. The build writes `varemara.js`, a module of JavaScript, beside the module.<!--VR-3387 c--> A program has the clock, random bytes and the two streams for text; `os.Args` is the name `js` alone, the environment is empty, and the standard input is at its end. `time.Sleep` works until the time has passed, since the page cannot go on in the middle of a function. A file, like all that WASI gives and a page does not, is a call that the system refuses (`ENOSYS`), and the rest is as for WASI.<!--VR-3388 c-->
- `run(module, options)` of `varemara.js` runs a program and returns its exit code; `load(module, options)` starts a library (§23.3). Both take the bytes of the module and return a promise. `options.write(fd, bytes)` gets what the module writes; without it the lines go to the console. A panic of a program is its exit code 2, one in a function of a library is thrown as an error with the field `code`, and a stack that overflows is the error of the browser.<!--VR-3389 c-->
- Android of 32 bits is not a target. The word of 32 bits (M46) is what it would start from.

```
$ varemara build -target android/arm64 -o hello ./cmd/hello
$ adb push hello /data/local/tmp/ && adb shell /data/local/tmp/hello
hello from arm64
$ varemara build -target ios-simulator/arm64 -o hello ./cmd/hello
$ xcrun simctl spawn booted ./hello
hello from arm64
```

Flags:

| | |
|---|---|
| `-ndk <dir>` | Android's NDK; when left out, the variable `ANDROID_NDK_HOME` of the environment, and then the newest NDK in the directory `ndk` of `ANDROID_HOME` <!--VR-3461 front-->. The C compiler is the clang in it, for `aarch64-linux-android<level>` or `x86_64-linux-android<level>`; another one that `-cc` names has to know the target itself. When the build needs the NDK and cannot find it, the build fails with `NoNDK`, which names the three ways to give one |
| `-android-api <level>` | the oldest Android that the program runs on; 28 (Android 9) when left out. A level that the NDK has no libraries for is the error `UnknownAndroidAPI`, which names the ones that it has. The level is part of the key of the cache and of the command in a manifest <!--VR-3462 front--> |
| `-min-os <version>` | the oldest macOS or iOS that the program runs on; macOS 12 and iOS 15 when left out, and an older one is refused, as the flag is for another system (`MinOSRefused`). With `//vare:include` a declaration of a function that the header says is newer than that is a mistake (§14.5) |
| `-cc <command>`, `-sysroot <dir>` | For `linux/amd64`, `linux/arm64` and `linux/riscv64` from another machine, a build through C or one that uses C needs a cross compiler. With `-sysroot` alone, clang gets `--sysroot=<dir>` and `--target=` with `x86_64-linux-gnu`, `aarch64-linux-gnu` or `riscv64-linux-gnu` respectively. For arm64 and RISC-V the variable `VAREMARA_SYSROOT_ARM64` or `VAREMARA_SYSROOT_RISCV64` supplies the directory when the flag is absent. A compiler named with `-cc` that knows its own target, such as `aarch64-linux-gnu-gcc`, gets `--sysroot` only when `-sysroot` is given. Without a compiler or a directory the build fails with `NoSysroot`, which names the available choices. A compiler for another processor fails with `WrongCompiler`. <!--VR-3304 c--> |
| `-exec "<command>"` | `run` and `test`: start the program through this command, which gets the path of the program and its arguments. Without it a program for another system is started through the runner that the machine has for the target (§23.5), and it is a mistake when there is none: `cannot run a program for linux/arm64 on this machine: give -exec` <!--VR-3305 front--> |

### 23.2 Files for one system or one processor
The name of a source file can end in a layer, a system and a processor, in this order, each with `_` in front: `os_libc_darwin.vare`, `sys_sys_linux_arm64.s`, `cpu_arm64.vare`. The file belongs only to a build that has all of them (§4.1). A file without a system in its name is for every system, unless its line `//vare:build` (§24.4) says otherwise: `//vare:build unix`. A file of `_linux` that Android must not take has the line `//vare:build !android`, and one of `_darwin` that iOS must not take `//vare:build !ios`. That is how Android and iOS get a function of their own that a file of `_linux` or `_darwin` also has: the function goes into a file of its own on both sides, `x_android.vare` and `x_linux.vare` with that line, as Go does it.

| | |
|---|---|
| Layer | `_libc`: over a C library; on Windows, whose one layer it is, over the system's own libraries. `_sys`: the system calls of the kernel, without a library (it was `_linux` until M34). `_freestanding`, `_hosted`: as in §4.1 <!--no rule--> |
| System | `_linux`, `_android`, `_darwin`, `_ios`, `_windows`. As in Go, a build for Android also has the files of `_linux`, and a build for iOS those of `_darwin`; `ios-simulator` counts as `ios`. `_wasip1` and `_js` are for a module of WebAssembly with WASI and for one of a web page. <!--VR-3287 front--> |
| Processor | `_amd64`, `_arm64`, `_riscv64`, `_wasm32` <!--VR-3288 front--> |

- Only these words choose, and only at the end of a name (`linux.vare`, `path_unix.vare` and `a_linux_x.vare` belong to every build).<!--VR-3289 front--> In the name of a test file they stand before `_test` (`os_linux_test.vare`).<!--VR-3290 front-->
- A name whose endings stand in another order, or that has two of a kind, is a mistake in a build for every target, told at the start of the file.<!--VR-3291 front--> The message is `the name a_linux_libc.vare has the ending _linux before _libc: a name ends in a layer, a system and a processor, one of each at most and in this order (SPEC §23.2)`.
- The endings are read of files in Varemara and of assembly files. A file of C (§14.2) belongs to every build, whatever its name, since C has a preprocessor for this.<!--VR-3295 front-->

The numbers of the system (the flags of `open`, the error numbers, the shape of what `stat` fills in) are constants and types of the runtime in files for each system: `consts_linux.vare` and `types_linux.vare`, and `consts_linux_amd64.vare` and `types_linux_amd64.vare` for what another processor has differently (`O_NOFOLLOW` is 0x20000 on x86-64 and 0x8000 on arm64). `runtime.ENOENT` is 2 everywhere, and `runtime.EAGAIN` is 11 on Linux and 35 on macOS. The numbers of the system calls are in `sysnum_linux_amd64.vare`, `sysnum_linux_arm64.vare` and `sysnum_linux_riscv64.vare`, with the names of the kernel (`SYS_openat`): all have the same names, and where Linux has an older and a newer form of a call the layer uses the newer one, which is there on every processor (`openat` and no `open`, `ppoll` and no `poll`). RISC-V has no `renameat`: `SYS_renameat` is the number of `renameat2` there, which does the same when its fifth argument is 0, as the layer gives it.<!--VR-3333 front--> A package that needs a number of the system takes it from the runtime by its name and never writes the number.<!--VR-3301 front--> What only the C library of one system has is in a file for that system too (`os_libc_linux.vare`: where the error number is, `statx`, `getdents64`), behind a function of the layer whose name is the same on every system.

**Windows** is no Unix, and its files say more of what is there:

- The layer calls the functions of the system's own libraries, declared with `//vare:import` (§14.6), and none of a C library, though MinGW's start code calls `main`.<!--VR-3422 c--> The files of the layer `_libc` that are written for the C libraries of Unix have the line `//vare:build unix`; the files `_libc_windows` have every function of the layer.
- The native backend writes the executable as in §16.4. A build through C uses the gcc of MinGW-w64 (`x86_64-w64-mingw32-gcc`) or the command of `-cc`, and a clang gets `--target=x86_64-w64-mingw32`. A build that uses MinGW links with its import libraries. The executable has no timestamp and reserves 8 MB of address space for the stack of each thread. The file has exactly the name of `-o`, and without `-o` the name of the directory with `.exe`.<!--VR-3423 c--> A parameter whose type has an alignment above 16 is copied into a variable by the function that gets it, since that gcc passes it at a multiple of 16.<!--VR-3443 c--> There is no `-sanitize` and no `-sanitize-threads`: MinGW's gcc has no such libraries, and the build is the error `NotImplemented`. So is one with the safety profile, `-stack` or `-stack-limit`: how much stack the functions of Windows take is not known.
- Memory is the heap of the process (`HeapAlloc`). Windows gives a block an address that is a multiple of 16, and does not say the alignment back when the block is freed; so each block has 16 bytes in front of it with the address of the system's.<!--VR-3424 c-->
- Texts go to the system as UTF-16 and come back as UTF-8, and only the functions whose names end in `W` are called. The half of a pair, which the name of a file may have, is written as WTF-8 has it, so that no name is lost: Go's rule. `runtime.UTF16From`, `UTF16To` and `UTF16Len` do it for the library.<!--VR-3425 c-->
- An assembly file has the calling convention of Windows, which is another one than on Unix: the arguments are in `rcx`, `rdx`, `r8`, `r9`, and `rdi`, `rsi` and `xmm6` to `xmm15` are kept too. A file that is for both systems does not exist, so it says so in its name: `stubs_windows_amd64.s`.<!--VR-3426 c-->
- An error number is the one of Windows where the system has it: `runtime.EACCES` is 5 (`ERROR_ACCESS_DENIED`) and `runtime.ECONNREFUSED` 10061. For what only Unix knows (`EISDIR`) it is Go's invented number, above 2^29.<!--VR-3427 c-->
- A file descriptor is a handle of Windows, which has 32 bits; 0, 1 and 2 are the three streams of the program.<!--VR-3428 c--> The system leaves the two lowest bits of a handle to the program: the library sets the lowest one for a file on a disk and the next one for a socket, which are read, written and closed in their own ways.
- A read or a write at an offset leaves the position of a file as it was, also while another thread reads or writes at the position, though Windows moves it.<!--VR-3429 c-->
- `os` finds files as Go does there: a path may be longer than 260 letters, a file with the attribute "read only" has the mode 0444, `Chown` and the numbers of users fail, a link is one that Windows makes, and a file that is open can be renamed and removed.<!--VR-3430 c-->
- The local time zone is made of what Windows says of it, with Go's abbreviations. Windows has no database of time zones: `time.LoadLocation` finds a zone by its name where `ZONEINFO` says, and fails otherwise.<!--VR-3431 c-->
- The command line is one text, which the start of the program splits into `os.Args` by Go's rules for quotes and backslashes.<!--VR-3432 c--> In the names of variables capital letters and small ones are the same, for `os.Getenv` and for `os.Setenv`.<!--VR-3433 c-->
- A program that has a console sets both of its pages to UTF-8 (65001) when it starts, and leaves them so.<!--VR-3434 c-->
- The events of the console are signals: Ctrl-C and Ctrl-Break are `os.Interrupt`, the end of the console, of the session or of the machine is `os.SIGTERM`. A program that asked for the second with `signal.Notify` runs on until it ends by itself or Windows ends it. No other signal ever comes.<!--VR-3435 c-->
- Sockets are those of Windows; of the ones with a path there are streams alone (`unix`). Names of hosts are looked up by the client of `net`, as on every system: with the name servers of the adapters and the file `hosts` of Windows.<!--VR-3436 c-->
- `os.StartProcess` writes the arguments as one line that a program splits into the same ones again (Go's rules). A process inherits its three streams and nothing else, its exit code has 32 bits, and it can be killed but gets no other signal.<!--VR-3437 c-->
- The roots of `crypto/x509` are the certificates of the store `ROOT` of the system; the package verifies the chain itself.<!--VR-3438 c-->
- Clocks have the steps of 100 nanoseconds that Windows has, and a thread that waits for a word waits in the system (`WaitOnAddress`).<!--no rule-->

### 23.3 A library for an app
`-lib static` and `-lib shared` build a library and not a program, with a header of C beside it.<!--VR-3307--> The package is `main`, and has no function `main`: the program that loads the library has one. A library with a function `main`, and one without an exported function, are mistakes.<!--VR-3308 front-->

```go
package main

//vare:export tally_add
func add(a, b int32) int32 { return a + b }
```

```
$ varemara build -lib shared -target android/arm64 -o libtally.so ./tally
$ ls
libtally.so  tally.h
$ cat tally.h
/* Written by the Varemara compiler from ./tally. Do not edit. */
#include <stdint.h>
int32_t tally_add(int32_t a, int32_t b);
```

- Every function with `//vare:export` (§13.2) of the packages that are not the standard library's is in the library and in its header, and nothing that they and the start do not reach. A shared library shows the names of its header alone.<!--VR-3309-->
- **The header** has the name of the library without `lib` and its ending: `tally.h` for `libtally.so`. It has a prototype for each exported function, in the order of the packages, those that are imported first, and of the source. The types are those of C for the numbers (`int32_t`, `int64_t` for an `int`, `uintptr_t`, `double`), a pointer to a number is one in C too, and any other pointer is a `void *`. A parameter has its name, with `_` behind it when that is a word of C.<!--VR-3310--> For a static library a second comment names the flags that a program needs to link it, those of `//vare:link` (§14.2). Without `-o` the library has the name of the directory: `libtally.so`, `libtally.a`.
- The library gives the variables of its packages their values by itself when the system loads it, before any of its functions can be called, and runs the functions `init`, once and in the order of a program (§24.2). A static library does it in the same way, when the program that it is linked into starts.<!--VR-3311--> The library has no arguments (`os.Args` is empty), and the environment is the one that the program had when the library was loaded.<!--VR-3312-->
- An exported function starts with an empty context (§13.2) and may be called from any thread.<!--VR-3313-->
- The C compiler makes the library, with either backend; the layer is the C library's (§16.6). `-lib` is not for `-checked`, `-cover` and `-target freestanding/...`.<!--VR-3314 front-->
- `print`, `println` and the text of a panic go to the standard error output;<!--VR-3315--> in a shared library on Android, where an app has none, to the log of the system, under the name of the library.<!--VR-3470 c--> The name is that of the file, without `lib` in front and without its ending. Each line is an entry of the log with the priority of an error, as Go writes them.
- **For WebAssembly** `-lib shared` builds a module, `tally.wasm` without `-o`, and no header; there is no static library.<!--VR-3390 c--> It shows the exported functions, and `_initialize`, which its host calls once before any other: it gives the variables their values and runs the functions `init`. For a page, `load` of `varemara.js` does that and returns an object with the functions, the memory (`memory`) and two helpers: `text(p, n)` is the string of the `n` bytes at `p`, and `bytes(string)` puts a string into the memory of the module and returns `{p, n}`, its address and its length. `vr_alloc(n)` and `vr_free(p)`, which the module has for them, take and give back such memory.<!--VR-3391 c-->
- **For Windows** `-lib shared` writes `tally.dll` and beside it `libtally.dll.a`, the import library that a program is linked with (`-ltally`); `-lib static` writes `libtally.a`.<!--VR-3439 c--> In the C of a shared one each function of the header has the word `__declspec(dllexport)`, and the library shows no other name;<!--VR-3440 c--> for one of the native backend the linker gets a list of the names.<!--VR-3459 native-windows--> The start of a shared library is its function `DllMain`, which Windows calls when a process loads the library, and that of a static one a function that the start code of MinGW calls before `main`.<!--VR-3441 c--> While `DllMain` runs, Windows starts no thread and loads no other library: a function `init` of a shared library that waits for a thread waits for ever. A library leaves the pages of a console as they are (§23.4), and the header of a static one names the libraries of Windows that it needs.
- A program for WebAssembly shows its functions with `//vare:export` too, beside `_start`.<!--VR-3392 c-->
- A panic in a library ends the whole app, as it ends a program. With the safety profile it calls the handler (§22.10).
- On Android the functions that Java or Kotlin calls have the names that JNI asks for (`//vare:export Java_org_example_Tally_add`); their first two parameters are pointers of JNI, which the function passes on to C or ignores.<!--VR-3471 c--> The library has its name in the file (`DT_SONAME`), asks for no library of the system that it does not use, and is aligned for pages of 16 KB.<!--VR-3469 c-->
- For iOS, `scripts/xcframework.sh` puts the static libraries for the phone and for the simulator into one directory that Xcode takes.

### 23.4 What is different on each system
The library does what Go's does on that system, by Go's files for it (`_android.go`, `_darwin.go`, `_ios.go`), and `PORT.md` of each package lists the differences as it does for Linux. The ones that a program meets first:

| | Android | macOS | iOS |
|---|---|---|---|
| Names of hosts (`net`) | asked of the system's library | asked of the system's library | the same |
| The certificates that are trusted (`crypto/x509`) | the directories of the system | the system checks the chain | the same |
| Time zones (`time`) | the one file of the system | the directory of the system | `time.Local` starts in UTC. For named zones, `time.LoadLocation` tries `ZONEINFO`, the app's `zoneinfo.zip` and the system directory in that order. |
| Starting a program (`os/exec`) | works in `adb shell`; an app may not | works | fails with the tag `Unsupported`: the system allows no second program (as in a module of WebAssembly, §23.1) |
| Directories (`os.TempDir`, `os.UserHomeDir`, `os.UserCacheDir`) | as Go: an app is told its own directories by Java, and passes them in | as Go | the directories of the app's own box |
| What the processor has (`cpu.Has`) | from the words that the kernel gives a program | asked of the system by name | the same |

### 23.5 How it is tested
- **Linux on arm64** runs on this machine under `qemu-aarch64-static`, an emulator of the processor that starts a program as if it were one of the machine. A program that is linked to shared libraries finds them in the sysroot of its build, which the runner names in the variable `QEMU_LD_PREFIX`.<!--VR-3306 c--> The test programs are built for it when `VAREMARA_SYSROOT_ARM64` names a sysroot, or `VAREMARA_CC_ARM64` a cross compiler (the variants `clang-arm64` and `cc-arm64`). A test program that is not for a system or a processor has a file `skip-targets`, with a line for each and the reason. Use `emulator` for a limitation specific to an emulator. The native backend needs neither a sysroot nor a C compiler: every test program, and every package with tests, is built natively for `linux/arm64` too and does the same there. A program that uses C needs one of the two after all, and with it every program is also built over the C library (`native-libc-arm64`).<!--VR-3343 native-arm64--> A program with vectors is built with `-no-simd` too, as here (`native-arm64-nosimd`, `cc-arm64-nosimd`). The same holds for `linux/riscv64` under `qemu-riscv64-static` (the variant `native-riscv64`), and through C with `VAREMARA_SYSROOT_RISCV64` or `VAREMARA_CC_RISCV64` (`clang-riscv64`, `cc-riscv64`); a program that uses C needs one of the two for both.<!--VR-3411 native-riscv64--> The emulator is not the system in every point: it does not tell a program that another one could not be started, it knows other numbers for the signals above 31, it does not let a program read its own memory with `process_vm_readv`, which the CPU profile does (§25.6), and a signal can end a program when its handler is taken away at the same moment. The program finds the name of the emulator in the variable `VAREMARA_EMULATOR`, and a test of the library leaves out by it what only a real system does.<!--VR-3345 front-->
- **Android** runs on whatever `adb devices` lists, a phone or an emulator: the tests push each program to `/data/local/tmp`, run it with `adb shell`, and compare the output and the exit code. Without a device the programs are built and not run, and the tests say so. A program that needs nothing of Android but its C library is also linked statically and run under `qemu-aarch64-static`, as a quick first check on any Linux machine; it is no test of Android, which is the device (the variant `android-static`, for a program that starts no threads and imports none of `os`, `os/exec`, `net`, `time` and `thread`).<!--VR-3465 front-->
  - `varemara run` and `varemara test` take the first device that is ready, that runs programs for the processor, and that has the version of the program or a later one; `ANDROID_SERIAL` names another. Without one they fail with `NoDevice`, which says why.<!--VR-3463 front-->
  - The program runs in a directory of its own below `/data/local/tmp`, which is removed at its end, and after a signal too. It gets its arguments, the standard input, and the variables of the environment whose names start with `VAREMARA_`; both outputs and the exit code are its own. The program of `varemara test` runs in a copy of the directory of its package, with the directories `testdata` above it as far as the one of the module; and the files that it was asked to write (a profile, the evidence) are copied back. When Android translates a package test for another processor, the launcher reserves descriptor 3 for the test with a read-only handle to `/dev/null` unless the evidence stream already uses it. This lets a child replace that descriptor with its first extra file without disturbing the translator.<!--VR-3464 front-->
  - On an arm64 device, the test harness also runs the native variant `native-android-arm64`. Tests under QEMU check standalone ARM64 programs independently of adb.
  - The emulator of Android's SDK for x86-64 also runs programs for arm64, through a translator of machine code: `VAREMARA_EMULATOR` is `android-translator` there. That is Android with its C library, and not an arm64 processor.
- **macOS** uses Apple clang for C builds. The native backend can build standalone Linux executables on a Mac (§23.1). Run Linux-specific tests on trusted Linux workers and report any missing tools and skipped checks (§22.1). Apple's thread sanitizer can leave the interrupted registers unavailable to `SIGPROF`. In that configuration, `TestDarwinProfileWithoutSamples` runs the other `runtime/pprof` tests and reports the seven live sampling tests it omits. Keep the sampling tests enabled in other configurations.
  - Check debug information, breakpoints, types and scopes even when LLDB cannot launch the program. Run the live checks when authorized and report any skips. A leak check requires a completed report. A timeout or missing report fails the check even when the program output matches.
- **Linux on RISC-V** runs under `qemu-riscv64-static`, as arm64 does.
- **Windows** runs under Wine, a program that gives a Windows program on Linux the functions of Windows. Wine is not Windows: what it lacks is listed as not run, and a Windows machine, when the owner has one, runs the same tests with `-target windows/amd64` and no runner. The test programs are the variant `cc-windows`, and `cc-windows-strict` and `cc-windows-checked` with `-strict-c` and `-checked`; natively they are `native-windows`, and `native-mingw` with the linker of MinGW. The tests of every package of the library run too.<!--VR-3442 c--> The random programs of §22.7 are built natively and compared with what they do natively on Linux: the 200 of `testdata/smith` in the tests, and new ones by `scripts/smith.sh -ways "native native-windows"`, a way that `scripts/smith-targets.txt` has beside the eleven.<!--VR-3457 native-windows-->
- **WebAssembly** runs in `wasmtime` when the machine has it, and otherwise in `node`, with its class for WASI: the runner hands over the arguments and the environment, and opens the current directory, which is the only one that the module may use.<!--VR-3379 c--> The test programs are the variant `wasm`; one that is not for WebAssembly has a file `skip-wasm` with the reason, and a package with tests names the tests in it that are not. A program for a web page runs with `varemara.js` under `node`.<!--VR-3393 c--> `varemara test` builds for WASI and not for a page, which hands over no arguments: it fails with `NoTestsInPage` for `js/wasm32`.<!--VR-3394 front-->
- **iOS** runs in the simulator on the Mac (`xcrun simctl spawn`). The compiler prefers a running iPhone simulator, then one already starting. Otherwise it boots the first available iPhone and waits for it. Only tests inherit the package and temporary directories. The file tests may raise their own soft limit on open files within the hard limit. Normal app settings and iOS process restrictions stay in force.
  - The automated test of the SwiftUI example uses an unsigned simulator build. To run the app on a physical iPhone, the owner signs it in Xcode. No automated test installs it on a phone.
- A test that cannot run on the machine is skipped with a message that names what is missing (`no device in adb devices`, `not a Mac`, `Xcode has no simulator that runs`), and counts as not done (§22.1).
- The evidence of §22 for a new target: the encodings of arm64 are compared with two other tools like those of x86-64 (§22.6); the random programs run on every target that the machine can run (§22.7); the rules have a column for each processor (§22.2), and the generator of each has its mutants (§22.7); a build through C is checked on every target, because the validator reads the C (§22.5). The checked mode of the native backend knows programs for Linux on x86-64 only: `-checked` with the native backend for arm64, RISC-V or Windows is refused, with a message that says so.

## 24. Additions to the language (O35)

The owner asked for these on 2026-12-12. They change P14, which had left two of them for later and one out for good. A panic stays what it was: it ends the program, or calls the panic handler (§22.10);<!--VR-2112--> there is no `recover`. Each is described here; the step that builds one moves its rules into the section where they belong (§4 to §12). They get their identifiers there with the other rules of this document (§22.2): since 2026-12-12 these additions are built before the evidence of §22 (O41). Where nothing else is said, a feature does what it does in Go.<!--VR-2113-->

### 24.1 `min`, `max` and `clear`
Built (step 37.1): the rules are in §4.4.

### 24.2 `init`
Built (step 37.2): the rules are in §6, §8.1 and §13.1. A library runs them when it is loaded (§23.3).<!--VR-2114--> In the safety profile an `init` is a start function: §22.8 says what that means.

### 24.3 Embedding
```go
type Counter struct{ n int }

func (c *Counter) Add(d int) { c.n += d }
func (c *Counter) Value() int { return c.n }

type Meter struct {
	Counter // embedded: a Meter has n, Add and Value
	Unit    string
}

type Valuer interface{ Value() int }

func show() {
	m := Meter{Counter: Counter{n: 1}, Unit: "kWh"}
	m.Add(2)           // m.Counter.Add(2)
	var v Valuer = &m  // *Meter has the method Value
	println(v.Value()) // 3
}
```
- A field without a name, of a type `T` or `*T`, has the name of the type.<!--VR-2116 front--> Its fields and methods are those of the outer struct too, unless the outer struct has one of that name;<!--VR-2117--> of two at the same depth neither is, and naming it is a diagnostic.<!--VR-2118 front--> A literal names the embedded field.<!--VR-2119 front--> The fields are built (step 38.1), the methods (step 38.2), and their rules are in §5, "Embedded fields" and "Promoted methods".
- A struct may embed an interface, and an interface may embed interfaces (built in step 38.2).<!--VR-2120 front-->
- The embedded value is a part of the struct, and an embedded pointer owns nothing: who frees what does not change.<!--VR-2121-->
- In a route the step is the method of the embedded type, `Counter.Add`;<!--VR-2122--> the small function that the compiler writes so that `*Meter` fits an interface is no step.<!--VR-2123-->
- The description of a struct (§21) says which fields are embedded (step 38.3).<!--VR-2124--> `fmt` prints them as Go does, by the name of their type: the exported fields of an embedded field that is not exported are handed to the methods that print, as reflect has it, where those of a field that is not embedded are not.<!--VR-2125--> `encoding/json` treats them by Go's rules, which it could not before: the fields of an embedded struct are fields of the struct that holds it, with Go's rules for names that two have, for tags, for embedded pointers and for types that are no struct.<!--VR-2126-->

- The library has the embedded fields that Go's exported types have (step 38.4): `bufio.ReadWriter` (`*Reader`, `*Writer`), `archive/zip` (`File` has `FileHeader`, `ReadCloser` has `*Reader`), `compress/gzip` (`Reader` and `Writer` have `Header`), `crypto/ecdsa` (`PublicKey` has `elliptic.Curve`, `PrivateKey` has `PublicKey`), `crypto/rsa` (`PrivateKey` has `PublicKey`), `net/textproto` (`Conn` has `Reader`, `Writer` and `Pipeline`) and `net/http/internal` (`FlushAfterChunkWriter` has `*bufio.Writer`), so a program written for Go's API fits and `portcheck` counts a method that Go's type has through an embedded field as the port's when its type has it the same way (§17.1).<!--VR-2127--> A program that named the field of an earlier version builds as before: the embedded field has that name.<!--VR-2128 front--> A route is the exception: a method that the port had of its own, which forwarded to the field (the 20 of `bufio.ReadWriter`, the 17 of `textproto.Conn`, `zip.ReadCloser.Open`, the 3 of `FlushAfterChunkWriter`, `rsa.PrivateKey.Size`), is the method of the field now, so the step `ReadWriter.ReadByte` of a route is `Reader.ReadByte` and a route literal that names the old one is a diagnostic (RELEASES.md 0.6.4, question 308).<!--VR-2129--> An embedding inside a package, or of a type that is not exported and has no method that the outer type lacks, stays as the port wrote it.

### 24.4 Tags of a build
A line of a source file says for which builds the file is (built, step 34.2):

```go
//vare:build linux && (amd64 || arm64) && !tiny

package fast
```
- The line stands before the package clause, with empty lines and comments around it or none.<!--VR-2130 front--> Its words are joined with `&&`, `||`, `!` and parentheses, by the grammar of Go's line `//go:build`: `!` before `&&` before `||`, and a word is letters, digits, `_` and `.`.<!--VR-2131 front-->
- Known words: the systems and processors of §23.1 (`linux` holds for Android too and `darwin` for iOS, as with the endings of names; the word of a system or a processor whose milestone is not there yet is false), `unix` (Linux, Android, macOS and iOS), the layers (`libc`, `sys`, `hosted`, `freestanding`), `test` (the program of `varemara test`, in every package of it), and `wordsize32` and `wordsize64`, of which the one that is the word of the target is true (§21).<!--VR-2132 front--> Any other word is a tag of the user, true when `-tags a,b` names it.<!--VR-2133 front--> `-tags` with a known word is an error of the call, and so is one with something that is no word.<!--VR-3297 front-->
- A file belongs to a build when its line is true and the endings of its name fit (§23.2).<!--VR-2134 front--> An assembly file has the line too, before its first instruction.<!--VR-3298 front--> A file that a command is given by its own name is built whatever its name and its line say.<!--VR-3299 front--> A file that does not belong is not parsed: it may have anything below the line.
- These are mistakes in a build for every target: a line that the grammar does not have, a second line in a file, a line below the package clause, and a line that is false whatever its words are, each for itself (`linux && !linux`).<!--VR-3296 front--> That two known words never hold together (`linux && darwin`) is not looked for, and neither is a line with more than 16 words.
- The tags are part of the key of the cache and of the manifest of a build (§22.12).<!--VR-2135 front-->

### 24.5 Complex numbers
```go
var z complex128 = complex(1, 2)
w := z * 2i
fmt.Println(w, real(w), imag(w), cmplx.Abs(w))
```
```
(-4+2i) -4 2 4.47213595499958
```
- `complex64` and `complex128` are two floats, the real part first (§21).<!--VR-2136--> A literal ends in `i`.<!--VR-2137 front--> `complex(r, i)`, `real(z)` and `imag(z)` are builtins;<!--VR-2138 front--> `+ - * /`, `==` and `!=` work on two values of one type;<!--VR-2139--> a conversion goes from one complex type to the other.<!--VR-2140 front-->
- A division is worked out as Go does it, also where a part is infinite or NaN, and a division by zero is no panic.<!--VR-2141--> Every operation gives the bits that Go's compiler gives (the results of `+ - * /` and of a conversion are the same bit for bit, but for the payload and the sign of a NaN, which the processor and the order of the operands of a sum decide).<!--VR-2142--> A `complex64` is computed in the way Go computes it: `+` and `-` work on its two `float32` parts;<!--VR-2143--> `*` is worked out in `float64` (`re = a.re*b.re - a.im*b.im`, `im = a.re*b.im + a.im*b.re`, each product rounded once, no product fused with a sum) and each part is rounded to `float32`;<!--VR-2144--> `/` makes both numbers `complex128`, calls `runtime.complex128div`, which is Go's function of `src/runtime/complex.go` (Smith's algorithm of 1962, with the corrections of C99 Annex G for infinities and zeros), and rounds the parts of the result.<!--VR-2145--> `==` is `real(a) == real(b) && imag(a) == imag(b)` with the equality of floats.<!--VR-2146--> `z++` and `z += 1` add `1+0i`, so a negative zero in the imaginary part becomes a positive one.<!--VR-2147--> A conversion from a `complex128` to a `complex64` rounds each part to the nearest `float32`, and the other way is exact.<!--VR-2148-->
- In the lowered form a complex number is a struct of two floats (§21), and an operation on it is operations on the floats: no backend has a new kind of value.<!--VR-2149--> Both backends pass and return it like any struct (§16.4), and it is stored, compared as a part of a struct, put into an interface and sent over a channel like one.<!--VR-2150--> The C backend does not use C's complex types, so §7.1 holds whatever the C compiler thinks;<!--VR-2151 c--> it builds with `-ffp-contract=off`, so that the C compiler does not fuse a product and a sum that the lowered form keeps apart, with every optimization level.<!--VR-2152 c-->
- A complex type may be the key of a map and of an interface (`==` and the hash are those of §21: the parts are compared and hashed as floats, so `0+0i` and `-0+0i` are one key and a NaN is never found), and the type argument of a generic function.<!--VR-2153-->
- `math/cmplx` is ported, all of it, with Go's files and Go's bits. `strconv.ParseComplex` and `FormatComplex` are ported from `internal/strconv`'s `atoc.go` and `ctoa.go`: `ParseComplex` fails with `Syntax` and `Range` as `ParseFloat` does, and since a function that fails returns no result (§9.1) the two parts of a number out of range are the metadata `real` and `imag`.<!--VR-2154--> `fmt` prints a complex number with every verb of a float, as `(r+ji)`, for both types and for a type made of one, in any value it walks, and its keys of a map are sorted by real and then imaginary part;<!--VR-2155--> it scans `(N+Ni)` into a pointer to one, and a text that is no such number fails with the tag `BadComplex` of `Fscan`, `Fscanln` and `Fscanf`.<!--VR-2156--> `encoding/json` has no form for a complex number, as Go's has none: `Marshal` fails with `Unsupported` (Go's `UnsupportedTypeError`), with the type and the field as metadata, and `Unmarshal` into one fails with `UnmarshalType`.<!--VR-2157-->

### 24.6 Reflection
```go
type Config struct {
	Host string `env:"HOST"`
	Port int    `env:"PORT"`
}

func describe(c any) {
	v := reflect.ValueOf(c).Elem()
	for i := range v.NumField() {
		f := v.Type().Field(i)
		fmt.Println(f.Name, f.Tag.Get("env"), v.Field(i).Kind())
		free(f.Index)
	}
}
```
```
Host HOST string
Port PORT int
```
The package `reflect` has Go's names and behaviour, over the descriptions of types that the compiler already writes for `fmt` and `encoding/json` (§21).<!--VR-2158-->

- **There:** `TypeOf` and `ValueOf`; a `Type` with its kind, name, size, elements, fields with their tags, and methods; a `Value` that reads and, where Go allows it, sets numbers, strings, fields, elements and the entries of a map; `New`, `MakeSlice`, `MakeMap`, `Append`, `Zero`, `Copy`, `DeepEqual`, `Swapper`; calling a function or a method by its name (`Call`, `MethodByName`).<!--VR-2159-->
- **Not there:** making a type or a function while the program runs (`StructOf`, `FuncOf`, `MakeFunc` and the like), which would need a compiler inside the program, and what Go has for channels.<!--VR-2160-->
- A `Value` is a view: a type and an address.<!--VR-2161--> It owns nothing.<!--VR-2162--> The functions that make memory take an allocator as their last parameter (§17.1).<!--VR-2163-->
- **Reading a `Value`** (step 40.3) has Go's names and Go's panics, with Go's text (`reflect: call of reflect.Value.Int on string Value`, `reflect: slice index out of range`; a panic ends the program, there is no `recover`).<!--VR-2164--> `ValueOf(i)` looks at the value that `i` holds, which lives as long as the memory that `i` points to (§5.1);<!--VR-2165--> `Elem`, `Field`, `Index`, `MapIndex` and the keys and values of a map iterator look at what the value has inside, and a map entry only until the map changes.<!--VR-2166--> A field that is not exported is read but not handed out, and `CanInterface`, `CanSet` and the rest follow Go's rules, an embedded field that is not exported included; reading through a pointer or a field that lies at an address that is no multiple of its alignment (a field of a packed struct, §5) copies the bytes (also `TypeAssert` to the type of the field, and `MapIndex` with the field as the key); what would hand out the address of such a field, or a view of it, is refused, as the language refuses `&e.offset` in a packed struct: `CanAddr` is false for it, and `Addr`, `UnsafeAddr`, `Slice` and `Slice3` of an array in it, `Set` (`SetMapIndex`, `Convert`, `MapIter.SetKey`) of it into an interface, which would hold its address, and `TypeAssert` of it to an interface type are a panic that says so; `CanSet` stays true, since a field is written by copying its bytes, and `Interface()` makes a copy.<!--VR-2167--> The rule is made by the address that the value lies at when the program runs, as `runtime.Realign` does it (QUESTIONS 367).<!--VR-2168--> `Len`, `Cap` and `Index` work for a dynamic array, `Len` and `Index` for a vector, a mask and a route; `IsNil` for a function that can fail, an error, a tag and a place; `Bytes` for a `[dynamic]byte`; `String` of a route is its text, and of a value that is no string `<T Value>` in `context.temp`.<!--VR-2169--> Nothing here follows a pointer on its own: `IsZero`, `Equal` and `Comparable` look at the value and what an interface in it holds, so a cycle of pointers ends them.<!--VR-2170-->
- `Interface(a)` makes a copy for a value that is no pointer, since an interface that stays holds the address of a value and the copy of §5.1 would be gone when the function returns: it takes the block from `a` and says "Allocates";<!--VR-2171--> `FreeInterface(i, a)`, which Go has no need of, gives it back, and does nothing for a value that is one pointer (a pointer, an `unsafe.Pointer`, a map, an error, a tag, a place), for a value of no bytes and for nil.<!--VR-2172--> `MapKeys(a)` makes the slice of its keys, one block.<!--VR-2173--> `MapRange()` gives its iterator, not a pointer to one.<!--VR-2174--> The entries of a map come in the order in which their keys were added (P16);<!--VR-2175--> a key that is a NaN is in the walk and is never found by `MapIndex`;<!--VR-2176--> a key of an interface type is found by a value of a type that implements it.<!--VR-2177--> `FieldByIndexErr` fails with the tag `NilEmbedded`, where Go returns an error.<!--VR-2178--> `Slice` and `Slice3` make a header that a view has no place for, and are with setting and making (step 40.4, below);<!--VR-2179--> `Call` comes with step 40.5.
- **Setting and making** (step 40.4) have Go's names and Go's panics, with Go's text (`reflect: reflect.Value.SetInt using value obtained using unexported field`, `... using unaddressable value`, `reflect.Set: value of type string is not assignable to type int`, `assignment to entry in nil map`).<!--VR-2180--> A `Value` can be set when it is addressable and not obtained through a field that is not exported (`CanSet`, `CanAddr`; an embedded field that is not exported has fields that are exported, as in Go); `Set` and the `Set` functions write through the address, with a store that is aligned also for a field of a packed struct (§5), and make no memory.<!--VR-2181--> `Set` of an interface variable holds the address of the value that its argument looks at, as converting a value to an interface does (§5.1): the argument lives as long as the variable is used.<!--VR-2182--> `SetMapIndex` adds, replaces and deletes entries (a zero `Value` as the element deletes) and takes no allocator: a map grows through the allocator that it holds, and the Value of a nil map that is a variable (addressable) gets a map from `context.allocator`, as `m[k] = v` makes it (§5);<!--VR-2183--> the Value of any other nil map is the panic of Go's.<!--VR-2184--> The key and the element are copied before the map changes, so that a view of an entry of this very map is fine for either;<!--VR-2185--> a `MapIter` finds its entry again after a change (`MapIter.Key` and `Value`), and panics for one that was deleted.<!--VR-2186--> `Copy` (also from a string to bytes), `Clear`, `SetLen`, `SetCap` (a slice), `SetBytes`, `SetZero`, `Addr`, `Convert` and `CanConvert` are Go's, for the kinds of §21 as the reading is: a dynamic array is set as a slice is, but for `SetCap`, since its capacity is the one of its block.<!--VR-2187--> The conversions are those of the language (§5): a string does not convert to a slice and a number does not convert to a string, which are functions of the library with an allocator.<!--VR-2188-->
- **What makes memory** says "Allocates", takes the allocator last, and has it given back by a function that Go has no need of.<!--VR-2189--> `New`, `Zero`, `MakeSlice` (of a slice and of a dynamic array, which holds the allocator that it is given), `MakeMap` and `MakeMapWithSize` (the map holds it), `Value.Slice` and `Slice3` (the header of the result), `Value.Convert` (a copy, never a view of its argument), `Value.Grow` (the elements of a slice that has no room; a dynamic array grows through its own allocator), `AppendSlice` and `Swapper` take `a mem.Allocator = context.allocator`; `Append` takes `context.allocator` and `AppendIn(a, s, x...)` takes one first (a function with `...` has no default values, §17.1).<!--VR-2190--> A `Value` that such a function made owns a block, and `reflect.Free(v, a)` gives it back (the zero value that `New` points to, the value of `Zero`, a header, the map; nothing for a value that is one pointer or has no bytes, and for any `Value` that came from `ValueOf`, `Elem`, `Field` and the like); `reflect.FreeData(v, a)` gives back the elements of a slice or a dynamic array that a function made, first, since it reads them through the header; `free(f)` gives back the function of `Swapper`.<!--VR-2191--> `DeepEqual` makes a map of the pairs of pointers, maps, slices and interfaces that it has seen, from `context.allocator`, for more than the first eight, and frees it before it returns;<!--VR-2192--> the pairs cut a cycle, as in Go, so it ends.<!--VR-2193--> `DeepEqual` and `Swapper` also take a dynamic array as a slice.<!--VR-2194-->
- **A pointer to a type** is `PointerTo`, `Addr` and `New`'s: the type that the program has (§21, `Refl.PtrTo`), and a pointer to a pointer to a pointer, which a program does not have, is a panic that says so.<!--VR-2195--> `Slice` of an array has the slice type that the description of the array carries (`Refl.Slice`).<!--VR-2196-->
- **A `Type`** is an interface, as in Go, and two `Type`s are equal when they are the same description (§21), so a `Type` is the key of a map.<!--VR-2197--> Its `Kind` is Go's, with Go's numbers, and behind them the kinds of the types that only Varemara has: `Dynamic` (`[dynamic]T`), `CantFunc` (a function type with `cant`; `In`, `Out`, `NumIn`, `NumOut` and `IsVariadic` work for it as for `Func`), `Vector` and `Mask` (which have the layout of an array; `Elem` and `Len` work for them), `Error`, `Tag`, `Route` and `Place`.<!--VR-2198--> `Chan` is a kind that no type has.<!--VR-2199--> `Implements`, `AssignableTo`, `ConvertibleTo` and `Comparable` are answered from the descriptions: a method that cannot fail stands for a method of an interface that can (§6), `AssignableTo` has Go's rules, and `ConvertibleTo` the conversions that the language has (§5), not Go's (a string does not convert to `[]byte`, nor a number to a string).<!--VR-2200--> `Method` and `NumMethod` count the exported methods of a type that is no interface and all those of an interface, as Go's do;<!--VR-2201--> `Method.Func` comes with the calls (step 40.5). `PointerTo(t)` is the description of `*T`, which is written with that of `T` (§21);<!--VR-2202--> a pointer to a pointer that the program does not have is a panic, as is every wrong use of a `Type` (`Elem` of an int), with Go's text.<!--VR-2203-->
- `Field`, `FieldByIndex`, `FieldByName` and `FieldByNameFunc` of a `Type` make the `Index` of the `StructField` that they return, and take an allocator as their last parameter for it (§17.1): the caller frees it with `free(f.Index, a)`.<!--VR-2204--> `StructTag.Get` and `Lookup` return a part of the tag when the value has no escape in it, and a new string of the allocator when it has;<!--VR-2205--> `FreeValue` gives back either.<!--VR-2206--> `VisibleFields` and `FreeFields` do the same for a slice of fields.<!--VR-2207-->
- **Calling** (step 40.5) has Go's names and Go's panics, with Go's text (`reflect: Call with too few input arguments`, `reflect: Call using int as type string`, `reflect: call of reflect.Value.Call on zero Value`, `reflect.Value.Call: call of nil function`): `Value.Call(in []Value, a mem.Allocator = context.allocator) []Value cant`, `CallSlice` (the last argument is the slice of a variadic function), `Value.Method(i)` and `MethodByName(name)` (a `Value` whose type is the type of the method without its receiver, and which `Call` calls with the receiver), `NumMethod`, and `Method.Func` of a `Type` (the function with the receiver as its first parameter).<!--VR-2208--> A function value, a method value, a method of an interface (resolved to the method of the dynamic type, by its name) and a function that can fail are all called, with the parameters that Go allows: the arguments are converted as Go converts them for an assignment, a variadic function is called with the extra arguments packed into a slice that the library gives back, and a struct, an array, a vector, a string, a slice, an interface or any other argument that goes by its address, and a value that goes into an interface parameter, is copied into the scratch memory of the call (the stack and `context.temp`, given back whichever way the call ends; only when a result is no number, no bool and no string, a value in an interface stays in `context.temp` until that is emptied, since the function may return an interface that it was given, §5.1): the function reads a copy, as a direct call gives it (§16.4), and not the memory of the caller, which it may change through another argument.<!--VR-2209--> A call has no limit of pieces of scratch memory but the memory itself and the 65536 words.<!--VR-2210-->
- **What comes back** is memory of the allocator `a`: the slice of the results and a block for each result that has bytes (a pointer, a map, an error and a tag too: the callee writes through its address);<!--VR-2211--> `FreeResults(out, a)` gives all of it back, and `Free`/`FreeData` give back one `Value`.<!--VR-2212--> `Free` of a result gives back its block and never what it holds: a map that is a result is the callee's, an error or a tag is the holder's (it is one pointer, §5.1), and only the `Value` of `MakeMap` owns a map.<!--VR-2213--> When the called function can fail (`cant`), its error is the error of `Call`, untouched, with its route, and the results of that call are given back before `Call` returns: a failing call leaks nothing.<!--VR-2214--> `Call` itself can fail only by that error, so its `cant` has no tag of its own, and it is bare (`cant` without a tag set, §10.4).<!--VR-2215-->
- **The context** of the caller is the context of the callee: `Call` passes it on, so a function that is called through `reflect` allocates from the same allocator and the same `temp` as one that is called by name.<!--VR-2216--> A call may call `Call`, and several threads may call at once: the assembly shares nothing (§16.4).<!--VR-2217-->
- **A method value** cannot be put into an interface (`Interface` and `TypeAssert` panic for it, since there is no `MakeFunc`, and no closure to make): it can be called and its type read.<!--VR-2218--> Nor is it a function value where one is wanted: the `Value` of a method (what `Value.Method` and `MethodByName` give, and the `Func` of a `Method`, whose receiver is its first parameter) has no code with the layout of a function value (§21), so `Set`, `SetMapIndex`, `Append`, `Convert` and an argument of `Call` that would put it where a function value goes are a panic that says so (`reflect.Set: cannot use the value of a method as a function value: ...`), after the check of the types that Go makes: the method value of a type `T` that is assigned to a `T` is Go's `value of type func() int is not assignable to type main.T`.<!--VR-2219--> Nothing is copied or jumped into (QUESTIONS 364). A function of a method expression cannot be compared.<!--VR-2220--> At most 65536 words of arguments (`runtime.CallMaxWords`) can be passed, and a call with more is a panic, as is a call of a nil function.<!--VR-2221-->
- **What it costs, and whom:** a program that does not import `reflect` has none of it, and is as big as it was: only a program that reaches the functions of `reflect` that read a description has what they read (§21, "What reflect reads").<!--VR-2222--> One that does has the description of every type that it puts into an interface, with its methods, their names and their types, the tags of its fields, and the parameters and the results of its function types (and those types are held with the function type, so that they have their Itabs: a package that makes values of them, as `testing/quick` does for the arguments of a function that it is given, finds out whether they are a `Generator`); and when it asks for a method by a name or calls one, every exported method of those types stays in the program (§16.5), as in Go, with its function; and a program that reaches `Call` also has the small C function of each signature that it may call (`ReflFunc.Shape`, §21).<!--VR-2223--> A program that holds a type that has methods but never names one has the names and the types of the methods and not their code.<!--VR-2224-->
- The safety profile refuses a call through `reflect` (SP-11): the compiler cannot know what is called.<!--VR-2225 front-->
- **`testing/quick`** (step 40.6) is Go's package over `reflect`: `Check` and `CheckEqual` call a function with arbitrary values, `Value` makes one, a `Generator` makes its own.<!--VR-2226--> The values are new memory: `Value(t, rand, a)` and `Generate(rand, size, a)` take the allocator last and everything that a value holds is a block of it, so `Check` and `CheckEqual` make the values of each iteration in an arena and reset it before the next one, and the caller of `Value` passes an arena.<!--VR-2227--> The three error types of Go are tags with their numbers and texts as metadata (`Check.SetupError`, `Check.CheckError`, `CheckEqual.SetupError`, `CheckEqual.CheckEqualError`).<!--VR-2228--> A type that is a pointer to a pointer has no arbitrary value (it would need a pointer to a pointer to a pointer, which a program does not have, above).<!--VR-2229--> `fmt` and `encoding/json` stay on the descriptions of the compiler and are not rewritten over `reflect`.<!--VR-2230--> The rule SP-11 of the safety profile is built with the profile (step 31.3).

## 25. Tools (O34)

All of them are commands of `varemara`, so there is one thing to install.<!--VR-2231 front--> `editors/` in the repository has what an editor needs.

**They grow outcomes (O39, §17.5).** A tool grows an outcome for each thing that it did for its user (a file that the formatter wrote again, a finding of `vet`, a module that was fetched, a request that the language server answered), and what it did to files and to the network is on the tree through the library.<!--VR-2232 front--> The tests of a tool record, and ask the tree. A tool that is run with the variable `VAREMARA_RECORD=<file>` in its environment records what it does and writes the recording to that file when it ends (O47), in the format of `Tree.Dump` (§10.3): somebody who reports a mistake of a tool can send it, since no value of a leaf carries content (§17.5).<!--VR-2233 front--> The `main` of a tool is `rec := record.Start()`, `context.fate = rec.Tree`, the work, `context.fate = nil` and `rec.End()` (`tools/internal/record`, step 42.4): without the variable `Start` gives the zero `Recording`, `context.fate` stays nil and nothing is written; with it the file is made new, in place of one that is there; a file that cannot be written is the line `record: cannot write <file>` on the standard error output and the exit code of the tool is not changed; a tool that ends by a panic writes no recording.<!--VR-2234 front--> `varemara fmt` is the first tool with these lines, and every tool that a user starts has them (`vet`, `doc`, `prof`, `coverage`, `mod`, `lsp`, `play`);<!--VR-2235 front--> `tools/fuzz` and `tools/internal/dump` have not.<!--VR-2236 front-->

**Written in Varemara (O38).** The tools are programs in Varemara, in the module `tools`, which the compiler carries inside itself as it carries the library.<!--VR-2237 front--> `varemara fmt` builds the program `tools/fmt` the first time it is asked for, keeps it in the cache (§16.2), and runs it;<!--VR-2238 front--> from then on it only runs it.<!--VR-2239 front-->

- **How a tool is run (step 42.1).** The compiler has a table of the tools, each a name, a package under `tools/` and the arguments that go in front of the user's (`get` is `tools/mod` with the argument `get`);<!--VR-2240 front--> a name that is not in it is the error `unknown command`.<!--VR-2241 front--> The cache has a directory for each compiler, named by the SHA-256 of the file of the compiler that is running (`<cache>/tools/<hash>/`): there the compiler writes the files of the module `tools` once (`src/`), builds a package from them with the backend that is the default on this machine and keeps the program (`bin/`), and writes the source files of the library once (`std/`).<!--VR-2242 front--> Each is written under another name and renamed, so that a process that finds it finds all of it.<!--VR-2243 front--> The other name starts with `new-`, and a directory of that name which is older than an hour is what a compiler left that a signal ended before the rename, so the next call that writes there removes it.<!--VR-3191 front--> The tool runs in the current directory, with the standard input and outputs of the command, and its exit code is the exit code of the command.<!--VR-2244 front--> It is told two variables of the environment, `VAREMARA`, the path of the compiler, and `VAREMARA_STD`, the directory with the source files of the library;<!--VR-2245 front--> `varemara test` sets the same two for every program of tests it starts.<!--VR-2246 front--> `varemara dev tool <name>` builds a tool, or a package under `tools/internal` (which is no command), and writes the path of its program and `built` or `cached`;<!--VR-2247 front--> `varemara dev cache clean` removes all of it.<!--VR-2248 front-->

- **The tree in Varemara (step 42.2).** `vare/parser.ParseFile(file, diags, a)` gives the tree of `vare/ast` that the compiler's parser gives, with the same diagnostics (text, line and column) and the same way of going on after a mistake: every node, every list in it, the lexer and the parser itself are blocks of the allocator `a`, which the caller frees all at once by freeing the arena that it is, and no node is freed alone.<!--VR-2249 front--> The parser accepts 2000 levels of nesting, or 250 in a WebAssembly module (§23.1, QUESTIONS 1313), where the compiler's parser accepts 100000: a program of Varemara has the stack of its thread and no `recover`, and the parser and the walks of the tree call themselves once for each level (QUESTIONS 580).<!--VR-2250 front--> Memory that runs out is the panic `out of memory`, as everywhere in the library (QUESTIONS 582).<!--VR-2251 front--> `dump ast <file>` of `tools/internal/dump` prints the tree in the format of `varemara dev ast`.<!--VR-2252 front-->
- **The printer in Varemara (step 42.3).** `vare/printer.Fprint(w, file, tree, a)` writes the tree of a file as text by the rules of §25.1: Go's `go/printer` with the configuration of `gofmt`, and the rules for what only Varemara has.<!--VR-2253 front--> It reads the tree and does not change it;<!--VR-2254 front--> `printer.SortImports(file, tree, a)` sorts the imports in the tree, as `gofmt` does, and is called before it by the command.<!--VR-2255 front--> Everything that the printer needs is memory of an arena over `a` that `Fprint` destroys before it returns; what is written goes to `w`, and a writer that fails is the tag `PrintWriteFailed`; a tree nested deeper than 500 levels of expressions, types and statements (the parser takes 2,000) is the tag `TooDeep`, and nothing is written, since the stack of the program is not enough for it (QUESTIONS 772).<!--VR-2256 front--> Every comment and every directive of the file is written once.<!--VR-2257 front--> The tests print every `.vare` file of the repository, and the text parses to the same tree (but for the empty statements, the parentheses of a header and the spelling of numbers, which §25.1 says change), prints to itself, and has the same number of comments (`internal/frontcompat.TestPrinter`).
- The tools stand on packages of the library, `vare/token`, `vare/scanner`, `vare/ast`, `vare/parser`, `vare/printer`, `vare/types`, `vare/routes`, `vare/load`, `vare/doc` and `vare/mod`: the front end of the compiler, ported from the compiler's Go code file by file.<!--VR-2258 front--> Any program can import them, as a Go program imports `go/parser`.<!--VR-2259 front-->
- **Two front ends that must agree.** A test runs both over every source file of the repository and compares what they say, byte for byte: the tokens, the trees, the type of every expression, every diagnostic, and what each function can't do.<!--VR-2260 front--> A change of the language is made in both in the same step.
- **What stays in the compiler, in Go:** what a build itself needs (reading `vare.mod` and checking the hashes of modules, §25.7; the counters that fuzzing reads, §25.4) and what is a part of a backend (debug information, §25.5).<!--VR-2261 front-->
- The tools of §22 that work on the compiler's own Go code or must share nothing with it (`cmd/reqtrace`, `cmd/mutants`, `varecheck`, the generator and the reducer of random programs) stay in Go.<!--no rule-->

### 25.1 `varemara fmt`
One way to write a program, which nobody argues about: tabs, and the rules of Go's `gofmt`.<!--VR-2262 front--> Formatting twice gives the same, and no comment is lost.<!--VR-2263 front--> A comment may stand where the printer has no place for it (`[ // c` of a `[]int`): the text is printed again until it stays as it is, and a file whose text could not be read again is left as it is, with a line on the standard error output and the exit code 2 (QUESTIONS 2302).<!--VR-3197 front-->
```
$ varemara fmt -l ./...
cmd/brake/filter.vare
$ varemara fmt -d cmd/brake/filter.vare
-func  Apply( xs []int32 )int32{
+func Apply(xs []int32) int32 {
```
Without a flag the files are written again;<!--VR-2264 front--> `-l` lists the files that would change, and `-d` shows how.<!--VR-2265 front-->

**The command (step 42.4).** `varemara fmt [-l] [-d] [path ...]`.<!--VR-2266 front--> A path is a file, a directory (the `.vare` files in it) or `dir/...` (the `.vare` files in it and in every directory below it, in the order of their names);<!--VR-2267 front--> without a path the command takes the current directory.<!--VR-2268 front--> A name that starts with a dot is left out of a directory.<!--VR-2269 front--> Each file is parsed, it is printed (§25.1 below; the imports are not sorted: their order is the order of initialization); when the text differs from the file, the file is written again to a temporary file in the same directory, with the mode of the file, which is then renamed to it, and with `-l` the name is printed and with `-d` the difference, in the unified format that `gofmt -d` writes (`diff name.orig name`, as Go's `internal/diff` makes it), and nothing is written.<!--VR-2270 front--> For a symbolic link the file that it names is written, and the link stays; a file that the user may not write is refused, as `gofmt` refuses it.<!--VR-3198 front--> A file with a syntax error is not changed: its diagnostics are printed to the standard error output and the exit code is 2, also when other files were formatted;<!--VR-2271 front--> a path that is not there or a file that cannot be read or written is a line on the standard error output and the exit code 2.<!--VR-2272 front--> The exit code is 1 when `-l` or `-d` found a file that differs, and 0 otherwise (a run without a flag that wrote files is 0).<!--VR-2273 front--> The tool grows `Formatted` for a file whose text differs and `Unchanged` for one that is the same, each with the size of the text, and no name and no content of a file (§25).<!--VR-2274 front-->

**The rules of the printer (step 42.3).** The package `vare/printer` writes a tree as text, and `varemara fmt` is that and a comparison. Its rules are those of Go's `go/printer` with the configuration of `gofmt` (tabs for the indentation of a line, blanks for the alignment inside it, a tab is 8 columns wide, numbers written as `gofmt` writes them: `0X1F` is `0x1F`, `1E3` is `1e3`, `0123i` is `123i`), so that a file in the syntax that Go has comes out as `gofmt` writes it:<!--VR-2275 front-->
- one tab for each level; a blank between the operands of a binary operator by Go's rule of depth (`a + b*c`, `f(a+b, c*d)`); at most one empty line is kept between two declarations or two statements; a function that is short and has a body of one line stays on one line;<!--VR-2276 front-->
- the names, types, tags and comments of the fields of a struct, the values and comments of a group of constants, the keys of a literal and the comments at the end of lines are aligned in columns;<!--VR-2277 front--> a comment stays on the line where it was and a comment alone on a line stays alone, at the indentation of the line after it;<!--VR-2278 front-->
- the order of the imports is kept: `gofmt` sorts them, but here the order of the imports is the order in which the packages are initialized (§6, §16.5), so sorting them could change what a program does, and `varemara fmt` does not.<!--VR-2279 front--> `printer.SortImports` is the port of Go's sort (each run of imports on consecutive lines by path, then by name; an import written twice with the same name and no comment at the end of its line once), for a tool that knows that the order does not matter; the quotes of a path are `"`;<!--VR-2280 front-->
- the parentheses around the condition of an `if`, `for`, `switch` or `resume` are taken off, and an empty statement is left out (they are the two things that change the tree: no program changes what it does).<!--VR-2281 front-->

What only Varemara has is written by these rules:
1. **`cant` and `grows`** come after the results, on the line of the signature, each with a blank before it and its tags after a blank, separated by `, `: `func f(a int) (int, error) cant NotFound, Broken grows Seen {`.<!--VR-2282 front--> The same for a function literal, a function type and a method of an interface.<!--VR-2283 front--> A bare `cant` is `cant`.<!--VR-2284 front--> The tags never go on a line of their own.<!--VR-2285 front-->
2. **A parameter** is `name T`, `name ...T` or `...T`, and with a default value `name T = x`, with a blank on each side of the `=`.<!--VR-2286 front--> The type parameters of a function are written right after its name, `func f[T any, U comparable](a T)`, as in Go.<!--VR-2287 front-->
3. **`fail`, `grow`.** `fail Tag("message", key: value, other: 2)` and `grow Tag(key: value)`: the tag, `(`, the message (for `fail`) and the metadata separated by `, `, `)`;<!--VR-2288 front--> a `key: value` has one blank after the colon, and its value is written as the value of a key in a composite literal is (a binary operator has blanks around it: `discarded: n - remain`, as `T{discarded: n - remain}` does).<!--VR-2289 front--> `fail err` and `fail f(err)` have a blank after `fail`.<!--VR-2290 front--> A list that goes over several lines is written as the arguments of a call are: one element on each line as in the source, the last one with a comma, and the values of consecutive `key: value` lines aligned in a column.<!--VR-2291 front-->
4. **`try`** is a prefix with one blank after it, `try f(x)`, and binds as the unary operators do: `!try f()`, `(try f()) + 1`.<!--VR-2292 front-->
5. **`resume`** is `resume place {`, written as the header of an `if`: the place is not parenthesized, and the body is a block.<!--VR-2293 front-->
6. **`context`** is written as a name: `context.allocator = a`, with no blank before or after the dot.<!--VR-2294 front-->
7. **A route literal** has no blank around `->` or `.`: `save->read.NoFile`, `World.Step->Orc.hurt.Died`.<!--VR-2295 front-->
8. **A directive** (`//vare:`, SPEC §4.5) is a comment: it keeps its text, with no blank put after `//`, and stays on its own line directly above the declaration that it belongs to, below the comment of the declaration if there is one.<!--VR-2296 front--> A declaration with a directive is separated from the one before it by an empty line, as one with a comment is.<!--VR-2297 front-->
9. **`[dynamic]T`** is written without blanks inside the brackets, `[dynamic]T`, also in `[dynamic][dynamic]T`, `*[dynamic]T` and `map[K][dynamic]V`.<!--VR-2298 front-->
10. **What stays as Go's printer has it:** the comment above a declaration is not reflowed (Go's `gofmt` rewrites the lists and headings of a documentation comment;<!--VR-2299 front--> `varemara fmt` does not), and the files that the parser reports a mistake in are not written: `varemara fmt` prints the diagnostics and the exit code is 2.<!--VR-2300 front-->

### 25.2 `varemara vet`
Finds what compiles and is probably wrong. Each check has a name. The library passes all default checks.<!--VR-2301 front--> The `missingownership` audit of §27.5 runs only when explicitly selected.<!--VR-2302 front-->
```
$ varemara vet ./...
cmd/brake/log.vare:14:2: vet(printf): Sprintf has 2 values for 3 verbs
cmd/brake/main.vare:31:3: vet(lostmemory): the result of strings.Concat is new memory and is dropped
cmd/brake/poll.vare:9:3: vet(deferblock): the deferred call runs at the end of this loop's body, not of the function
```
The first checks: `printf`, `lostmemory`, `deferblock`, `copylock` (a mutex that is copied), `unreachable`, `selfassign`, `structtag`, `shadow` of an error, `bymessage` (deciding by the text of an error, §9.5), `viewfree` (freeing a view that was not allocated), and `stdmethods` (a method named `UnmarshalJSON`, `UnmarshalText` or `UnmarshalBinary` whose signature is not that of its interface, so that the type is silently decoded by its shape;<!--VR-2303 front--> O50).<!--VR-2304 front--> `-checks a,b` chooses.<!--VR-2305 front--> The checks that read types (`printf`, `lostmemory`, `copylock`, `shadow`, `bymessage`, `viewfree`) also read each instance of a generic function and of a method of a generic type, since the body of a generic function has its types only in its copies (§5.3);<!--VR-2306 front--> a finding is kept once for a place.<!--VR-2307 front--> Since 0.8.4 the checks of memory of §27.3 are in it: `doublefree`, `useafterfree`, `wrongallocator` and `stackescape`, with `viewfree` and `lostmemory` as that section extends them. Since 0.8.5 they follow views, branches and loops, the cleanup on every exit and the allocators that take their blocks back (M57); M59 extends the same checks and command (§27.3, §27.5). Use `varemara vet -checks missingownership dir/...` to list gaps in ownership contracts. `loopshare` finds a loop that collects, with `append` or in an element whose index changes, a slice literal or a method value that every pass writes into the same hidden variable (§5, §5.2), where the passes differ and the loop goes on and keeps what it collected.<!--VR-3189 front-->

### 25.3 `varemara doc`
```
$ varemara doc os.ReadFile
package os // import "os"

func ReadFile(name string, a mem.Allocator = context.allocator) []byte cant
    ReadFile reads the named file and returns the contents. Allocates.

can't: OpenFile.NotExist, OpenFile.Permission, File.Read.ReadFailed
```
The comment above a declaration is its documentation, as in Go.<!--VR-2308 front--> The last line is what only Varemara can say: the tags that the function can fail with (§16.1, `varemara cant`).<!--VR-2309 front--> `-all` prints a whole package, and `-html <dir>` writes the pages of a module as files.<!--VR-2310 front-->

### 25.4 Fuzzing
```go
func FuzzParse(f *testing.F) {
	f.Add("1+2")
	f.Fuzz(func(t *testing.T, src string) {
		_, _ = Parse(src) // must not panic, whatever src is
	})
}
```
```
$ varemara test -fuzz FuzzParse -fuzztime 10s ./parse
fuzz: elapsed: 3s, execs: 412033 (137344/sec), new interesting: 12 (total: 31)
--- FAIL: FuzzParse (3.41s)
    parse.vare:22: index out of range [4] with length 4
    Failing input written to testdata/fuzz/FuzzParse/8a1c0e5f
```
`testing.F` is Go's, with Go's files for the inputs.<!--VR-2311--> The inputs that reach new code are found with the counters of `-cover` (§22.3).<!--VR-2312 front--> An input that failed is made small, kept under `testdata/fuzz`, and from then on runs with every `varemara test`.<!--VR-2313 front-->

- **What a fuzz function is (step 42.11).** `func FuzzName(f *testing.F)` in a `_test.vare` file, as in Go.<!--VR-2314 front--> `f.Add(args...)` gives an input to start from; `f.Fuzz(func(t *testing.T, a T1, b T2))` gives the function that tests one, whose parameters after `t` are of the types that Go allows (`[]byte`, `string`, `bool`, the integers, `byte`, `rune`, `float32` and `float64`); a function that is not one of those is a failure of the test with the text of what is wrong, and `Fuzz` is called once.<!--VR-2315 front--> Without `-fuzz`, `varemara test` runs each fuzz function after the tests, once for each input of `Add` and each file of `testdata/fuzz/<Name>/`, as a test of its own (`FuzzName/seed#0`, `FuzzName/<file>`, with `-v`).<!--VR-2316 front--> The files have Go's format (`go test fuzz v1`, then a line for each argument: `[]byte("a\x00")`, `string("b")`, `int(-3)`, `byte('c')`, `float64(1.5)`, `bool(true)`);<!--VR-2317 front--> a file of another format, or with other types than the function takes, fails the test with its name.<!--VR-2318 front--> The compiler finds the fuzz functions by their names and their signature (`func(*testing.F)`), and the package `testing/fuzzhost`, which the program of the tests imports for them alone, reads and writes the files and calls the function with the values of whatever types it takes (`testing` cannot import `reflect`).<!--VR-2319 front-->
- **`-fuzz <regexp>`.** The regular expression must match one fuzz function of the package (none, or more than one, is an error before anything is built;<!--VR-2320 front--> `dir/...` is no pattern for it).<!--VR-2321 front--> The compiler builds the program of the tests with the counters (below), and starts the tool `fuzz`, whose row in the table of §25 is not one that a user can call (`varemara fuzz` is `unknown command`): `fuzz -program <path> -func <Name> -dir <directory of the package> -fuzztime <time> -fuzzseed <n>`.<!--VR-2322 front--> The tool starts the program as a worker (the variable `VAREMARA_FUZZ_WORKER` has the name of the function), sends it inputs through its standard input, each as its length in four bytes (the lowest first) and then a file of Go's format, and reads one line for each from the file descriptor 3 of the worker, a pipe that is made for that alone (what the function under test prints to its standard output goes nowhere, so that no text of it can join an answer or look like one;<!--VR-2323 front--> its standard error output is read while it runs, and the last 64 KB of it are what the report of a crash says): `ok <n>`, with the number of counters that this input was the first to reach, or `fail <message>`.<!--VR-2324 front--> Before the first input the worker says one line `types <the types of the arguments>`, a line `seed <the file in hexadecimal>` for each input of `Add`, and `ready` (a line `error <message>` and the exit code 2 instead, when the fuzz function cannot be used);<!--VR-2325 front--> the end of the input of the worker is the end of the run.<!--VR-2326 front--> The message of a `fail` has the end of line as `\n` and the backslash as `\\`.<!--VR-2327 front--> Each input runs in an arena of its own, which is the allocator and the temporary memory of the function and is destroyed after it, so that nothing that one input does to memory is there for the next;<!--VR-2328--> a panic of the function, a call of `t.Fatal` and a mistake that stops the program are the failure of that input.<!--VR-2329--> The inputs that reached a counter that was zero are kept, and the next input is made of one of them, or of a seed, by a change of one of its values (bytes inserted, removed, copied, flipped or set to an interesting value; numbers added to, flipped or set to a limit; a string that is cut or doubled), with random numbers of the tool alone: a run with the same `-fuzzseed` (default 1) and the same program makes the same inputs, and a worker that had to be started again gets the kept inputs once more first, with its answers not counted.<!--VR-2330 front--> `-fuzztime` is a time (`10s`, the default), or a number of inputs (`1000x`);<!--VR-2331 front--> an input that takes longer than ten seconds is a failure.<!--VR-2332 front--> The tool and its workers are a process group of their own: a `SIGINT`, `SIGTERM` or `SIGHUP` that the compiler gets during the run ends the whole group (`SIGTERM`, and `SIGKILL` after two seconds for what is left), the compiler removes its work directory and ends with 128 plus the number of the signal (143 for `SIGTERM`).<!--VR-2333 front--> A signal during the build of the program of the tests, or during the run of the tests before the fuzzing, ends the compiler as for any other command.<!--VR-2334 front-->
- **A failing input.** When the function fails, or the worker ends (a crash, a hang, the exit of the program), the tool makes the input smaller while it still fails (a byte string loses ranges, the large ones first; then a byte becomes `'0'` and a number 0 or half of itself; it stops when nothing changes, after 5,000 tries or after 20 seconds, and a change stays when the function still fails with it, in any way), writes it as `testdata/fuzz/<Name>/<the first eight hexadecimal digits of the SHA-256 of the file>`, prints the lines above and ends with the exit code 1; the compiler's own exit code is 1.<!--VR-2335 front--> The next `varemara test` runs that file with the others and fails with it, and so on until the function is repaired.<!--VR-2336 front--> An input of `Add` or a file that fails is shown with the line `Failure while testing the seed corpus entry <name>` and is not made smaller or written again.<!--VR-2337 front--> A run that found nothing prints `PASS` and `ok <package>`.<!--VR-2338 front--> The line `fuzz: elapsed: ...` is written at the start, every three seconds and at the end;<!--VR-2339 front--> its numbers are the time, the inputs run, the rate, the inputs that reached something new in this run and the size of the set (the seeds and the files included).<!--VR-2340 front-->
- **The counters (step 42.11, §22.3).** `build.Options.Counters` (`-fuzz` sets it, and since step 27.8 `-cover`) makes the lowering add a counter in front of every run of statements that run together, in the package under test without its `_test.vare` files: a word of 64 bits that an atomic addition adds one to, in a table of the program (`std/runtime/cover.vare`: `CoverCount`, `CoverCounter`, `CoverPosition` with the file, the lines and the columns of each as constant data, and `CoverReached`, the number of counters that are not zero).<!--VR-2341--> The option is a part of the key of the cache;<!--VR-2342 front--> without it nothing changes in the program.<!--VR-2343--> Step 27.8 stands on these counters for `-cover`, and a program with them writes its profile when it ends.

### 25.5 Debug information
The native backend writes what a debugger needs, in the DWARF format: the lines, the functions, the variables with their places, and the types.<!--VR-2344 native-->
```
$ varemara build -o brake ./cmd/brake && gdb -q ./brake
(gdb) break filter.Apply
Breakpoint 1 at 0x4012c0: file cmd/brake/filter.vare, line 31.
(gdb) run
Breakpoint 1, filter.Apply (xs=...) at cmd/brake/filter.vare:31
(gdb) print sum
$1 = 12
```
- `build` writes it; `run` and `test` do not, to stay fast; `-debug` and `-no-debug` say otherwise.<!--VR-2345 front--> `docs/BENCHMARKS.md` has what it costs. A build with `-checked` writes none (§22.4).<!--VR-2346 front-->
- Through C the C compiler writes it (`-g`), and the lines are Varemara's (§16.5).<!--VR-2347 c--> On macOS it is in the directory `<program>.dSYM` beside the program, where that system keeps it.<!--no rule-->
- `scripts/gdb/varemara.py` shows a string, a slice, a dynamic array, a map and an error as a person wants to read them.<!--VR-2348 front-->
- **The lines and the functions** (step 43.1). One unit, `DW_TAG_compile_unit`, for the program, with the file of the package `main` as its name and `DW_LANG_C11` as its language, so that a debugger shows a program in the way it shows C; in it a `DW_TAG_subprogram` for every function that has code, with its name as a route prints it (`main.add`, `mod/text.Width`, `main.Rect.Area`: a debugger takes `break mod/text.Width`), the file and the line of its name, and the first byte of its code and the one behind it.<!--VR-2349 native--> A function that the compiler wrote has no file and no line.<!--VR-2350 native--> The table of lines has a row where each statement of the source starts, and one sequence for each function; the row that `DW_LNS_set_prologue_end` marks is the first statement of the source, so that `break main.add` stops behind the frame that the compiler writes and not in it (a function with no statement has it where its prologue ends).<!--VR-2351 native--> The code that the compiler wrote between two statements belongs to the one before it.<!--VR-2352 native--> A check that fails has its code behind the function, with the line of the statement that it checks.<!--VR-2353 native-->
- **The variables** (step 43.2). Each parameter, receiver, named result and variable that the source declares has an entry in its function, `DW_TAG_formal_parameter` or `DW_TAG_variable`, with its name as the source writes it, its type and its place.<!--VR-2354 native--> The native backend gives every one of them a place in the frame for the whole run of the function (§16.4), so the place is one expression: from the address of the frame (`DW_OP_fbreg`, which the table of frames below gives for every instruction, the prologue and the epilogue too), or from `rbp` (`x29` on arm64, `s0` on RISC-V) for a function whose frame is aligned to 32 bytes; a parameter that is a struct, a string or the like, which is passed by its address (§16.4), has its place followed by a dereference.<!--VR-2355 native--> A parameter is visible in the whole function.<!--VR-2356 native--> A variable is visible from the end of its declaration to the end of its block: it stands in a `DW_TAG_lexical_block` whose range is the code of the statements of that part of the source, from the first statement at or behind the declaration to the first one behind the block, and the blocks hold each other as the blocks of the source do (`info locals` of a debugger lists the names of the block that the stop is in and of those around it, and none of one that has not begun or has ended).<!--VR-2357 native--> A name with no statement in its scope has no entry.<!--VR-2358 native--> The names that the compiler makes (temporaries, the context, the frame of the route) have none, and neither has a variable that a function literal takes from the function around it: that one is reached through the environment of the literal, which is no variable of the source (QUESTIONS 733).<!--VR-2359 native-->
- **The types** (step 43.2). Every type of a variable has one entry, each type once, written as a debugger shows it: a number or a truth value as a base type with the name of the source (`int`, `uint8`, `float64`, `bool`); a pointer, an array and a struct as DWARF has them, a struct with its fields at their offsets; a type with a name that is not a struct (`type Celsius float64`) as a typedef of what it is, and a struct with a name as that struct, named with its package (`main.Point`).<!--VR-2360 native--> The types of §21 are structs with the fields that the table there gives and the names of the source: `string` has `data` and `len`; `[]T` has `data`, `len` and `cap`; `[dynamic]T` adds `alloc`; an interface, whatever its name, has `tab` and `data`; `error` is a struct of one pointer, `rec`, to a `runtime.ErrorRecord` (an error whose lowest bit is set is the reduced error of §9.4, which `scripts/gdb/varemara.py` knows); a function value has `code` and `env`; a complex number has `re` and `im`; a `tag` is a pointer to a `runtime.Tag`.<!--VR-2361 native--> A map is a struct `map[K]V` of one pointer, `m`, to a header with the fields of a `runtime.Map` (§21), whose `entries` points to entries of the type `map[K]V.entry`, with `seq`, `key` and `value` at the offsets that `runtime.MapType` has: the printer reads the entries from there.<!--VR-2362 native-->
- **The printers** (step 43.2). `scripts/gdb/varemara.py` (`source scripts/gdb/varemara.py` in `gdb`) shows a string as its text, a slice and a dynamic array as `len 3, cap 3 = {1, 2, 3}`, a map as `len 2 = {["ann"] = 31, ...}` in the order in which its keys were added, an interface as `(main.Rect) {w = 3, h = 4}` (the type that it holds, and its value when `gdb` has that type), and an error as `check.TooBig: "the number is too big"`, its tag as a route names it and its message.<!--VR-2363 front--> It knows only the layouts of §21 and what the debug information says of them.<!--VR-2364 front--> `lldb` shows the same variables, with the same names and types, as the C structs that they are, without printers. A line breakpoint (`break file:line`) is put at the statements: the code of the checks that stands behind a function has rows that are marked as no statement (`is_stmt`), so a line with a check has one place and not two, and a backtrace still names its line.<!--VR-2365 native-->
- **The frames** (step 43.1). The native backend always writes `push rbp; mov rbp, rsp`, so `.debug_frame` has for each function the rules of the table of frames (§6.4 of the standard) from its first byte to its last: at its start the frame of the caller is at `rsp+8`, behind the push at `rsp+16`, in the body at `rbp+16`, and again at `rsp+8` between the instruction that gives the frame back and `ret`; the caller's `rbp` is saved at the address of the frame minus 16 whenever it has been pushed.<!--VR-2366 native--> A function whose frame is aligned to 32 bytes (§16.4) has the rules that find the old `rsp` in the word below `rbp`.<!--VR-2367 native--> A debugger that stops on any instruction of a function, also in its prologue and before a `ret`, finds the same caller.<!--VR-2368 native--> On arm64 the address of the frame is what `sp` was in the caller: a function moves `sp` down by the size of its frame, stores `x29` and `x30` and lets `x29` point to them, so the distance from `x29` is another one in each function, and a function with the longer start (§16.4) keeps the address itself behind the two.<!--VR-3351 native-arm64--> The code where the stack of the program or of a thread begins has an entry too that says that it has no caller, since a debugger for arm64 would look for one in `x30`.<!--VR-3352 native-arm64--> On RISC-V the address of the frame is what `sp` was in the caller, and what `s0` has in the body of a function; `s0` and `ra` of the caller lie right below it, and a function with the large frame, whose `s0` is another address, keeps it in the word below the two.<!--VR-3420 native-riscv64--> The code where a stack begins has its entry there too, for `ra`.<!--VR-3421 native-riscv64-->
- **The names of the files** are their places in the module: `cmd/brake/filter.vare`, `main.vare` for a file at the root of it, and `std/runtime/start_hosted.vare` for the library.<!--VR-2369 native--> A file of another module (§25.7) has the path of that module in front, `example.org/units/text/log.vare`: two modules may have a file with one name, and the directory of the program has neither.<!--VR-3265--> They are not the names of a trace (§9.3), which start with the path of the module: a debugger that is started in the directory of the module finds the sources by these names, and does not find those of `std/`, and says so.<!--VR-2370 native--> No directory of the build and no time are written, and the name of the module is not either, so two builds of the same inputs give the same bytes, also when the module is in another directory, and the sections that a debugger reads are the same for a module that has another name; this holds in an object file that a C compiler links too.<!--VR-2371 native--> Through C the lines are those of the `#line` directives (§16.5), which have the same names, and so has the file with the lowered form of the checked mode (§22.4); the C compiler uses `.` for the work directory and stable project-relative paths for its inputs.<!--VR-2372 c-->
- The native backend writes these sections for Linux on x86-64, arm64 and RISC-V, and for Windows on x86-64 (§16.4 says where they stand in a file of Windows); a program that uses C (§14.2) has them in the object file of its Varemara part.<!--VR-2373 native--> The C files of its packages are compiled with `-g` whenever `-debug` is in effect (which `build` does by default), in a native build too, so that a debugger shows their lines; only the glue that the compiler writes for the packages that use C (§14.2) has no debug information in a native build, which the C compiler does not need to write for it.<!--VR-2374--> A program built through C (the C backend) has `-g` on all of its C, and `-debug` for it is the C compiler's `-g`.<!--VR-2375 c--> A build with a sanitizer (`-sanitize`, `-sanitize-threads`) has `-g1`, the lines without the variables, whether or not it is asked for debug information, in its C and in the C files of its packages: with `-g` the C compiler takes several times as long (the tests of `fmt` through `clang` with `-sanitize`: 84 seconds with `-g1`, 347 with `-g`), and a report of a sanitizer needs the lines only.<!--VR-2376 c-->

### 25.6 Profiles
```
$ varemara test -bench Parse -cpuprofile cpu.prof ./parse
$ varemara prof cpu.prof
      flat  flat%   cum%  function
     1.82s  41.2%  41.2%  bytes.IndexByte
     0.95s  21.5%  62.7%  parse.Reader.next
```
- A program is asked a hundred times a second where it is, and the answers are counted.<!--VR-2377--> `-memprofile` writes the memory that is still held, by the route that allocated it (step 43.5, below).<!--VR-2378 front-->
- The package `runtime/pprof` has Go's functions for a program that profiles itself.<!--VR-2379--> The file is in the format of the tool `pprof`, so `go tool pprof` reads it too.<!--VR-2380-->
- **The CPU profile (step 43.4).** `pprof.StartCPUProfile(w)` asks the system for a timer that counts the processor time of all threads (`ITIMER_PROF`) and sends `SIGPROF` to the process every 1/100 of a second of it; the function that handles the signal (`runtime.ProfileNote`, which the handler of `runtime/pprof` calls and does nothing else) is the second function that a signal calls, with the one of `os/signal`, and it allocates nothing, takes no lock and waits for nothing.<!--VR-2381--> It knows those of RISC-V too, where `s0` is the frame pointer and the two words lie below it.<!--VR-3417--> It walks the frames of the thread that it interrupted: each frame holds the address of the frame of its caller and the address that its function returns to, which the native backend always writes (`push rbp; mov rbp, rsp`) and a program that reaches `ProfileStart` has from the C compiler (`-fno-omit-frame-pointer`, for the C files of its packages as well).<!--VR-2382--> The walk recognizes native frame entry and exit (`push rbp`, `mov rbp, rsp` and `pop rbp` on x86-64) and uses `x30` on arm64 whenever the function has no frame, including before it sets `x29` and during Apple clang's register reloads after restoring `x29` and `x30`, but shrink-wrapping or another restore sequence in C can still lose the caller (QUESTIONS 821).<!--VR-2383--> It knows the places where a function has no frame yet or no more, and the frames of 32 bytes alignment of the functions with vectors; the memory that a frame points to is read with `process_vm_readv`, which answers an address that is not there with an error.<!--VR-2384--> On RISC-V `rt_sigprocmask` is asked first whether it can be read (QUESTIONS 1504). A stack is 64 frames at most, and the samples go into a buffer of 8 MB that was made when the profile started;<!--VR-2385--> what does not fit is counted, and is a sample of `runtime/pprof.lostProfileEvent`.<!--VR-2386--> `StopCPUProfile()` stops the timer, ignores the signal, waits for the handlers that run, and writes the profile packed with gzip.<!--VR-2387--> A program built through C has helper functions of the backend beside its own. The optimizer puts them into their callers; without it (`-strict-c` without `-release` has the most of them) their time is booked under the function that the C compiler placed before them.<!--VR-3152 c-->
- **Which function an address is in (step 43.4).** A program that reaches `runtime.ProfileStart` has a table of its functions: a row for each function that was compiled (also one that is no step of a route, which the descriptions of §21 have no row for), with its address, its name, its file and the line of its declaration (a generated function with no source declaration has file `<generated>` and line zero).<!--VR-2388--> The lowering lists them (`runtime.profileFuncs`, written by the compiler as `runtime.sitePositions` is), the native backend writes the addresses when it links, and the C backend writes pointers to the functions.<!--VR-2389--> The runtime sorts a copy by address when a profile starts;<!--VR-2390--> an address belongs to the function with the nearest address below it, and the line of a sample is that of its function.<!--VR-2391--> A program that does not reach `ProfileStart` has no table and no flag.<!--VR-2392--> One that does not import `runtime/pprof` either is the same bytes as before; one that imports it and never starts a CPU profile (a program that writes a memory profile) has the handler of the signal, `vr_profile_handler`, and `runtime.ProfileNote` that it calls, which are linked whenever the package is (QUESTIONS 786), and nothing else of the profile.<!--VR-2393-->
- **`varemara test -cpuprofile file`** starts the profile before the tests and ends it after the tests and the benchmarks, in the directory of the package; it is for one package (a tree of packages is tested at the same time, and each would write the file).<!--VR-2394 front--> The program of the tests has `runtime/pprof` and `os` only when the flag is given.<!--VR-2395 front--> A file that cannot be made fails the run with the exit code 1 and a line `testing: cannot start the CPU profile: <tag>`.<!--VR-2396 front-->
- **The memory profile (step 43.5).** `pprof.WriteHeapProfile(w, t)` writes the blocks that the tracking allocator `t` still holds (§11.4): for each route that allocated blocks that are in use, one sample with the number of the blocks (`inuse_objects`, count) and their bytes (`inuse_space`, bytes), and as its stack the route, the function that asked for the memory first and the first function of the route last.<!--VR-2397--> A route that is an empty text (a tracker made without routes, or one that had no memory to keep it) is the function `(no route)`.<!--VR-2398--> The file is in the format of `pprof`, packed with gzip, with the sample types and the order of the messages that Go's heap profile has; it has no addresses and no mapping (`go tool pprof` says that the main binary is not available, and reads the rest), and no sample for a tracker that holds nothing.<!--VR-2399--> `pprof.WriteHeapBlocks(w, blocks)` is the same for a list of `pprof.HeapBlock` (a size and a route as text).<!--VR-2400--> Everything that the profile needs is taken from `context.allocator` before the first byte is written and given back before the function returns: a request that has no memory is the tag `NoMemory` and nothing is written (the compressor, which takes its memory when the first byte is written, is the one that ends the program, as in `StopCPUProfile`).<!--VR-2401--> `t` is read as `Leaks` reads it, when no other thread uses it.<!--VR-2402-->
- **`varemara test -memprofile file`** gives each test the tracking allocator of §15, as it always does, and keeps, for every test, the size and the route (from the function of the test on, as a leak line has it) of each block that was still held when the test ended;<!--VR-2403 front--> when the tests have ended it writes all of them as one memory profile, with `WriteHeapBlocks`, in the directory of the package.<!--VR-2404 front--> So the file shows what the tests leaked, test by test: tests that leave nothing give a file with no sample.<!--VR-2405 front--> The tests still fail for their leaks, as they do without the flag.<!--VR-2406 front--> It needs the leak check (`-no-leak-check` with it is the tag `MemProfileUnguarded`), is for one package like `-cpuprofile`, and can be given with it.<!--VR-2407 front--> The program of the tests has `runtime/pprof` and `os` for it, and the CPU profile (the timer, the handler, the table of functions and the frame pointer of a C program) only when `-cpuprofile` is given too.<!--VR-2408 front--> A file that cannot be made fails the run with the exit code 1 and a line `testing: cannot write the memory profile: <tag>`.<!--VR-2409 front-->
- **`varemara prof [-n rows] file`** is the tool `tools/prof`, in Varemara.<!--VR-2410 front--> It reads the file of the format of `pprof` (gzip, or the message alone) and prints the table above: `flat` is the time of the samples whose innermost frame is in the function, `flat%` its share of all of them, and `cum%` the sum of the shares from the first row down to this one.<!--VR-2411 front--> The rows are sorted by `flat` and, when two are equal, by name;<!--VR-2412 front--> `-n` is the number of rows (20 when it is not given, all of them for 0).<!--VR-2413 front--> A location that has no function is written as its address, in hexadecimal.<!--VR-2414 front--> A profile that has no kind of values called `cpu` counts the last of its kinds, as `go tool pprof` does without `-sample_index`: in a memory profile that is `inuse_space`, the bytes that are held, and the table has them in place of seconds with the unit that fits them (`B`, `kB`, `MB`, `GB`, `TB`, `PB`, 1024 times each, two decimals and no `.00`: `4kB`, `1.43MB`, `300B`); a function that holds nothing is no row.<!--VR-2415 front--> The numbers are those of `go tool pprof -top`.<!--VR-2416 front-->

### 25.7 Dependencies
```
$ varemara get github.com/rm4n0s/units@v1.2.0
get: github.com/rm4n0s/units v1.2.0 (sha256 9b1d…): added to vare.mod and vare.sum
$ cat vare.mod
module example.org/brake

require (
	github.com/rm4n0s/units v1.2.0
)
```
- A module is a git repository with a `vare.mod` at its top (a module in a directory below is not there yet).<!--VR-2417 front--> A version is a tag of the repository, `v1.2.3`;<!--VR-2418 front--> a module that breaks its users from version 2 on has `/v2` at the end of its path.<!--VR-2419 front-->
- `vare.mod` names the modules that this one needs with the least version of each.<!--VR-2420 front--> The version that a build takes is the highest of the least versions that anybody in the build asks for (Go's way).<!--VR-2421 front--> So the same `vare.mod` files always give the same versions, and no second file is needed to hold them.
- `vare.sum` has the hash of the files of every module and version.<!--VR-2422 front--> A build fails when a module on the disk has another hash.<!--VR-2423 front-->
- **A build never fetches anything.** `varemara get` and `varemara mod download` do, with `git`, from the places that the paths name, into a directory of the user.<!--VR-2424 front--> There is no server of Varemara's in between.
- `varemara mod tidy` adds and removes lines, `mod verify` checks the hashes, `mod vendor` copies the modules into `vendor/` of the program, and a line `replace <path> => <directory>` takes a module from the disk.<!--VR-2425 front-->
- The manifest of a build (§22.12) lists every module with its version and hash, and the line `unsafe` of the safety profile (SP-7) also holds for them.<!--VR-2426 front-->
- **What a build reads (step 44.1).** The modules of a program are the ones that its `vare.mod` requires and, for each of them, the ones that its own `vare.mod` requires, and so on; the version of each is the highest that anybody asks for (Go's Minimal Version Selection, `internal/mod`, ported from `cmd/go/internal/mvs` and `x/mod/semver`, §17 `NOTICE`).<!--VR-2427 front--> The program's own module has no version and is higher than any.<!--VR-2428 front--> A module lies in the directory of modules, `varemara/mod` in the cache directory of the user (`$XDG_CACHE_HOME`, or `~/.cache`), in the directory `<path>@<version>/`; a module of a line `replace` lies in the directory of the line; and a module that a directory `vendor/<path>` of the program has is read from there (`mod vendor` writes it, step 44.3).<!--VR-2429 front--> A program with no line `require` and no line `replace` reads none of this and has no directory of modules.<!--VR-2430 front-->
- **Hash.** The hash of a module is made as Go makes its `h1`, in hex: a text with a line for every file below the directory of the module, without a directory `.git`, sorted by path: the SHA-256 of the file in hex, two spaces, the path with `/` from the directory of the module, a line feed; the hash is the SHA-256 of that text in hex.<!--VR-2431 front--> Only regular files count (a link in the tree is an error).<!--VR-2432 front--> `vare.sum`, next to `vare.mod`, has a line `<path> <version> <hash>` for each module and version;<!--VR-2433 front--> the directory of a `replace` has no hash and no line.<!--VR-2434 front-->
- **Checks.** A build looks up an import path in the module that owns it (the longest module path that is the import path or starts it up to a `/`), reads its files from where the module lies, and checks it against `vare.sum` once, before the first file of it is read: a module that is not on the machine is the error `module <path> <version> is not on this machine: run varemara mod download`; one without a line in `vare.sum` is `module <path> <version> is not in vare.sum: run varemara mod tidy`; a hash that differs is an error with both hashes (the tag `HashMismatch`, the metadata `got` and `want`).<!--VR-2435 front--> A `replace` whose directory is not there is an error too (`ReplaceDirMissing`).<!--VR-2436 front--> A build never starts `git` and never uses the network.<!--VR-2437 front-->
- **`varemara dev modgraph [dir]`** prints, as JSON, an array of the modules of the build of the program in `dir`: the program's own first, without a version and a hash, and the others by path, each an object with `path`, `version`, `dir` (where the build reads the module, or where it belongs when it is not there), `hash` (of the files that are there now; none for a replaced module and for one that is missing) and `missing`.<!--VR-2438 front--> A module that is not on the machine is no error here: its own `vare.mod` cannot be read, so the list may lack what it needs.<!--VR-2439 front--> The tools of the modules (§25, "Written in Varemara") ask the compiler for it.<!--VR-2440 front-->
- **`varemara mod download` (step 44.2)** is the tool `tools/mod`.<!--VR-2441 front--> It asks the compiler for the list (`$VAREMARA dev modgraph` in the current directory), fetches every module that is `missing`, and asks again until none is: what a module needs is known only once it is there.<!--VR-2442 front--> A module is fetched with `git clone --depth 1 --branch <version>` of the repository that its path names, `https://<path>` without a last part `/v2`, `/v3` and so on (which is the version and no directory of the address), into a temporary directory beside its place;<!--VR-2443 front--> the directory `.git` is removed, the hash is worked out, and the directory is renamed to `<modules>/<path>@<version>`.<!--VR-2444 front--> When `vare.sum` has the module, the hash must be the same, or the files are removed and the command fails with both hashes;<!--VR-2445 front--> when it has not, the line is added (`vare.sum` is written through a file beside it that is renamed).<!--VR-2446 front--> A module that is there is not touched, and one that a line `replace` takes from a directory is never fetched.<!--VR-2447 front--> git runs with `GIT_TERMINAL_PROMPT=0`, so a repository that asks for a password fails at once.<!--VR-2448 front--> The variable `VAREMARA_MOD_TEST_ROOT` is for the tests: the repository of a path is then the directory `<root>/<path>`, and nothing goes to the network.<!--VR-2449 front--> The tools read and write `vare.mod`, `vare.sum` and the hash with `vare/mod`, the port of `internal/mod` (the choice of versions is not ported): a file that a tool writes again keeps its comments and the order of its lines, and `internal/frontcompat.TestModHash` holds the two hashes to each other.<!--VR-2450 front-->
- **`get`, `tidy`, `verify` and `vendor` (step 44.3)** are the same tool.<!--VR-2451 front--> `varemara get <path>[@<version>]` takes, without a version or with `@latest`, the highest tag of the repository that is a version of the path's major number (`v0` and `v1` for a path without an ending, `vN` for `/vN`), and one with a part behind `-` only when there is no other (Go's rule; the tags are what `git ls-remote --tags` lists); it adds or changes the line `require` of `vare.mod` (the other lines and the comments stay as they are), downloads, and prints `get: <path> <version> (sha256 <the first four digits of the hash>…): added to vare.mod and vare.sum`, or what it did instead (`changed in vare.mod from <version>`, `already in vare.mod`; `added to vare.sum`, `already in vare.sum`).<!--VR-2452 front--> When the download fails, `vare.mod` is written back as it was.<!--VR-2453 front--> `varemara mod tidy` gives `vare.mod` a line `require` for every module that an import of the program needs and that no line names (the imports of every `.vare` file of the module, its tests too, without the directories `vendor`, `testdata`, those whose name starts with `.` or `_`, and those of another module; a package of the library is no module): the module of the build that has the package, at the version of the build, or else the longest of the import path, the path without its last part and so on that git finds a repository for, at its latest version; it removes the lines of the modules that nothing imports, prints a line `tidy: added <path> <version>` or `tidy: removed <path> <version>` for each, downloads, and writes `vare.sum` with exactly the modules of the build (the hash that it had for a module, or that of the files).<!--VR-2454 front--> `varemara mod verify` works out the hash of every module of the build and prints each that differs from `vare.sum`, has no line, or is not on the machine, with the exit code 1;<!--VR-2455 front--> or `all modules verified`.<!--VR-2456 front--> `varemara mod vendor` downloads, copies the files of every module of the build (not those of a line `replace`, which the build reads from their directories) to `vendor/<path>/` of the program, without a directory `.git`, writes `vendor/modules.txt` (a line `# <path> <version>` for each), and puts the new directory in the place of the old one when it is whole;<!--VR-2457 front--> a build reads a module from `vendor/<path>` and checks it against `vare.sum`, so a program with `vendor` builds with the directory of modules empty.<!--VR-2458 front--> A program without modules has no directory `vendor` (`vendor: no modules to vendor`).<!--VR-2459 front-->
- **`/vN`.** A module whose version is 2 or more has `/v2` (or its number) at the end of its path, in the line `require`, in its own `vare.mod` and in the imports: a line `require` whose path and version disagree (`require a v2.0.0`, `require a/v2 v1.0.0`) is a mistake of `vare.mod` with its line (`the version v2.0.0 of a needs the path a/v2`), in the compiler and in `vare/mod`, and `varemara get a@v2.0.0` refuses it.<!--VR-2460 front-->
- **The other tools (step 44.4).** `vare/load`, which `varemara doc` and `varemara vet` load with, reads `vare.mod` as the compiler does, and for a module whose file requires or replaces others asks `$VAREMARA dev modgraph` where each module of the build lies: an import path is read from the module that has it (the longest path), and a module that is not on the machine is the compiler's diagnostic.<!--VR-2461 front--> So `varemara vet` checks a program whose imports are packages of modules, and a package of a module in the directory of modules;<!--VR-2462 front--> `varemara doc <path>` finds a package, or a name of one, in a module of the build of the current directory.<!--VR-2463 front--> The choice of versions and the check of the hashes stay in the compiler.<!--VR-2464 front-->

### 25.8 Editors
`varemara lsp` speaks the Language Server Protocol on its standard input and output, which every editor of today understands.<!--VR-2465 front-->

| | |
|---|---|
| While typing | the diagnostics of the compiler, and the findings of `vet` <!--VR-2466 front--> |
| Asking | the type and the documentation of what the cursor is on, and for a function what it can't do; where a name is declared and where it is used; the symbols of a file <!--VR-2467 front--> |
| Writing | completion, the parameters of the function that is being called, renaming, formatting (§25.1) <!--VR-2468 front--> |

The server answers from snapshots of the program (`tools/internal/ide`, step 45.1): the packages loaded by `vare/load` in the mode of an editor, with the files that the editor holds in place of the ones on the disk.<!--VR-3113 front--> A file with mistakes still gives a tree and the types of what is outside the mistakes (QUESTIONS 926, 927).<!--VR-3114 front--> A change checks again the package of the file and the packages that import it, directly or not, and the next snapshot shares the others;<!--VR-3115 front--> each package is in an arena of its own, which is freed with the last snapshot that uses it (QUESTIONS 925, 928).<!--VR-3116 front--> Each load gives new positions to the files that it reads, and a position has 31 bits: before they run out, a snapshot loads the whole program again with positions from the start.<!--VR-3196 front--> The instances that a package makes of the generic declarations of another one, and the mistakes that are found in them, belong to the package that makes them and go with it; two instances of one declaration with identical type arguments are one type, whichever package made each (QUESTIONS 2301).<!--VR-3199 front-->

The server (`tools/lsp`, step 45.2) keeps a snapshot for each directory in which the editor holds a file: the package of that directory with what it imports.<!--VR-3117 front--> A file belongs to a module, the nearest directory above it with a `vare.mod`, or the root that `initialize` names when there is none;<!--VR-3118 front--> a change of a file goes to every snapshot of its module, and the server sends the diagnostics of every file of the module that the editor holds (QUESTIONS 929).<!--VR-3119 front--> A mistake of the front end is an error with the source `varemara`, a finding of `vet` (its default set, run when the program has no mistake) a warning with the source `vet` and the name of the check as its code, each at the place that the front end gives (QUESTIONS 930).<!--VR-3120 front--> Formatting is one edit of the whole file through `vare/printer`, and no edit for a file with a syntax error.<!--VR-3121 front--> The exit code is 0 after `shutdown` and `exit`, and 1 for an `exit` without `shutdown` or an input that ends.<!--VR-3122 front-->

Asking (step 45.3): hover shows the declaration as text (the source of a function's signature, of a type, of a constant or a variable of a package; a field, a parameter and a local variable by their type), its comment and for a function the line `can't:` of `varemara doc` when the program has no mistake;<!--VR-3123 front--> a definition is the name in its declaration, also in the standard library;<!--VR-3124 front--> references are the uses in every program of the module, found by the place of the declaration, so the instances of a generic function or type count;<!--VR-3125 front--> the symbols of a file have the fields and methods under their type, and `workspace/symbol` finds the names of the programs, without the library, that contain the text, without regard to case.<!--VR-3126 front--> A name inside the body of a generic declaration has no object (QUESTIONS 931, 932).<!--VR-3127 front-->

Writing (step 45.4): completion offers, after a dot, the fields and methods of the type in front of it (its embedded structs' too) or the exported names of a package, and elsewhere the names of the scopes from the innermost outward and the keywords, each with its kind and type;<!--VR-3128 front--> signature help gives the function of the innermost call around the place and the parameter at it.<!--VR-3129 front--> A rename changes the declaration and every use in the module, the names of routes and tags included, and is refused with a message for a name that is no identifier, one that a scope of the declaration or of a use has, a member that the type has, and a declaration of the library, a package name or a name of the language (QUESTIONS 933, 934).<!--VR-3130 front-->

`editors/` has the colours for a source file as a grammar in the TextMate format, which GitHub and several editors read, a syntax file for Vim, and a page on how to set up Neovim, Helix and Emacs.<!--VR-2469 front--> No extension for an editor is part of this repository.

### 25.9 The playground
```
$ varemara play
playground: http://127.0.0.1:8080
```
A page with an editor and the buttons Run, Format and Vet.<!--VR-2470 front--> The server is this machine, it listens only on the machine's own address (`-addr` takes another, after a warning that whoever reaches it can run programs), and a program runs with a limit of time and of output:<!--VR-2471 front--> 10 seconds, 1 MB, and 512 MB of memory through `ulimit -v` (on macOS, the same address-space limit set from the program’s own initial mappings).<!--VR-3131 front--> Where the machine has `setsid`, a program and the processes that it starts are stopped together, also when the command is stopped, and the kernel holds a program to a limit of processor time of 11 seconds (QUESTIONS 936).<!--VR-3132 front--> The page loads nothing from another server.<!--VR-3133 front--> A request to run, build, format or vet that the page of another server sent, as its header `Origin` says, is refused, and so is one for a host that is not this machine while the server listens on its own address (QUESTIONS 2303).<!--VR-3200 front--> The button "Run in the page" runs the program in the browser itself, as WebAssembly, and the server only builds it (`POST /wasm`).<!--VR-2472 front--> The page stops it after the same time and the same output. A playground for everybody on the internet is a service that somebody runs: the page and the server are here, and running one is the owner's to decide.

### 25.10 `varemara routes`

The command is `varemara routes`, its tool `tools/routes`, its page `docs/ROUTES.md` (O54).<!--VR-2473 front--> Until step 63.5 it was called `coverage`, which stays for statements, decisions and conditions: `varemara test -cover` and `varemara cover` (§22.3).<!--VR-2474 front-->

The tool of §28 joins the compiler's route inventory to evidence from tests.<!--VR-2475 front--> Like `vet`, the report tool is written in Varemara.<!--VR-2476 front--> Test builds and instrumentation stay in the compiler.<!--VR-2477 front--> Statement, decision and MC/DC coverage (§22.3) answer separate questions.

## 26. What the owner's answers change (O42 to O50)

The owner answered the open questions of `docs/QUESTIONS.md` on 2026-12-12; `docs/ANSWERS.md` has every answer. Most say that a choice stands. The ones that change something, or add something, are described here, as §24 describes the additions to the language: nothing of this section is built when it is written, and the step that builds a part moves its rule into the section where it belongs and leaves here one line that says where it is now. Each part names its step of `docs/IMPLEMENTATION.md`.

### 26.1 A nil map that is a parameter (O42, step 53.2)
The rule is in §5, in the item on maps.

### 26.2 A method that cannot fail, in an interface that can (O43, P65, steps 53.3 and 53.4)
The rule of the language is in §6, for generic code in §5.3 (P65), for the calls in §9.1 and for the function of an `Itab` in §21; the rule of the library is in §17.1, with `std/nofail.txt`.

### 26.3 A result beside an error (O44, step 53.5)
The rule is now in §17.1, the row of a value and an error together.

### 26.4 The function of a walk (O46, step 53.6)
The rule is now in `std/io/fs/PORT.md` and `std/path/filepath/PORT.md`.

### 26.5 A view of a stack that is gone (O50, step 53.7)
The rule is in §11.2: `return []T{...}` and `return a[:]` of an array of the function are diagnostics, as `return &x` is.

### 26.6 `free` of a string (O50, step 53.8)
The rule is in §11.2: `free(s)` and `free(s, a)` free a string, and `strings.Free(s, a)` is the same call.

### 26.7 Three small things of the library (O50, step 53.9)
Each rule is now in the `PORT.md` of its package: the `Close` of the reader in `std/compress/bzip2`, the tag `CommentTooLong` of `CreateHeader` and `CreateRaw` in `std/archive/zip`, and the memory of a long text in `std/fmt`.

### 26.8 What the compiler carries of the library (O50, P70, step 53.10)
The rule is now in §16.7: the source files that a build reads, and no test file, in the written list `std/embed_gen.go`.

### 26.9 Test files of another package (O45, P66, steps 37.3 and 37.4)
The rule is now in §15 and §4.1: a test file may say `package x_test`, and the files that do are the outer test package of the directory, so that a package that `testing` imports, a package with `//vare:nostep`, and a test that needs a package which imports the package under test can each have their tests beside the code. Step 37.4 moved the tests of the library that had waited for it.

### 26.10 The lock of `varemara cant` (O48, P67, step 37.5)
```
$ varemara cant -lock . UserService.CreateUser
$ varemara cant -check .
cant.lock: the tree of UserService.CreateUser changed
- UserService.CreateUser
- └── UserRepo.Save
-     └── [Exists]
+ UserService.CreateUser
+ └── UserRepo.Save
+     ├── [Exists]
+     └── [TooLong]
```
- `cant.lock` is a text file beside a package.<!--VR-2478 front--> It holds, for each function that was locked, the tree that `varemara cant` draws for it (§16.1):<!--VR-2479 front-->
  ```
  # varemara cant -lock wrote this file. varemara cant -check and varemara test compare it.

  == Pay
  <the tree, as "varemara cant <dir> Pay" prints it>

  == UserService.CreateUser
  <the tree>
  ```
  A part starts with `== ` and the name of the function as it was given to `-lock` (a route's way of writing it, `Pay` or `UserService.CreateUser`, or with its package in front when several packages have one) and ends with one empty line.<!--VR-2480 front--> The parts are in the order of their names, by their bytes.<!--VR-2481 front--> Before the first part there are comment lines, which start with `#`, and empty lines.<!--VR-2482 front--> A file with CRLF line ends is read as one with LF: the `\r` before a `\n` is no part of the line, so the file is compared by its lines;<!--VR-2483 front--> what is written is written with `\n`, also the parts that were not touched.<!--VR-2484 front-->
- `varemara cant -lock [dir] <Func>` works out the tree as the command does without the flag and writes it into `cant.lock` of `dir`, which it makes when there is none: the part of that function is added where its name belongs, or written again where it is, and the other parts stay byte for byte.<!--VR-2485 front--> It prints nothing.<!--VR-2486 front--> `-lock -all [dir]` writes every part again for the functions that the file names, in the order of the names; a function that the program no longer has is the error `CantNoFunction`, and nothing is written; a directory without the file has nothing to write.<!--VR-2487 front-->
- `varemara cant -check [dir]` works out the tree of every function of the file and compares the text.<!--VR-2488 front--> For a part that differs it prints `cant.lock: the tree of <Func> changed`, then the lines of the file with `- ` in front, then the lines of the program with `+ ` in front;<!--VR-2489 front--> for a function that the program no longer has, `cant.lock: no function <Func>`.<!--VR-2490 front--> It ends with 1 when it printed a line, and with 0 otherwise;<!--VR-2491 front--> a directory without the file is 0, and nothing is printed.<!--VR-2492 front-->
- The tree is the one that `varemara cant` draws for the package in the directory and what it imports, without its test files: each function that passes errors on is drawn once and then as `(drawn above)` (§16.1).<!--VR-2493 front--> The drawing is as long as the call graph, and not as long as the number of ways through it, so a lock has no limit to reach, as `-routes` has `-limit`.<!--VR-2494 front--> A program with mistakes is not locked or checked: its diagnostics are printed, with the exit code 1.<!--VR-2495 front-->
- `varemara test` compares too, when every test has passed, as it checks the ledger (§15): not with `-run`, and not after a failed test.<!--VR-2496 front--> A difference is printed as above, then `FAIL` and the line `FAIL` with the import path, and the exit code is 1.<!--VR-2497 front--> `-no-lock` turns that off.<!--VR-2498 front-->
- The errors of the compiler are `CantLockNoDir` (the directory does not exist: a directory without the file is not an error, it has nothing to check), `CantLockRead` (the file cannot be read), `CantLockMalformed` (text before the first part that is no comment, a part without a name, a name twice, with the line) and `CantLockWrite`; `-lock` and `-check` together, `-lock` or `-check` with `-routes`, and `-all` without `-lock` are `CantUsage`.<!--VR-2499 front-->
- This is step 4 of Can't Driven Development: what a function can't do is a promise to its callers, and a change of it shows in a review as a change of this file.<!--no rule-->

### 26.11 The calls of `os` that take a directory (O50, step 41.10)
The layer to the system (§16.6) gets the calls that work below an open directory (`openat`, `unlinkat`, `fstatat` and their relatives). `os` gets what waited for them: Go's `RemoveAll`, which removes a tree of any depth; the walk of `Getwd` for a directory whose path the system will not give in one piece; and `os.Root`, the files below one directory, with Go's check that a path does not leave it.

### 26.12 A pool of threads (O48, P68, step 41.11)
```go
pool := try thread.NewPool(4)
for _, job := range jobs {
	pool.Go(func() cant { try job.Run() })
}
err := pool.Close() // waits for every task, ends the threads, frees the pool
```
- `thread.NewPool(threads, a)` starts a fixed number of threads. `Go(f)` gives them a function to run and does not wait; `Wait()` waits until every function that was given has returned; `Close()` waits, ends the threads and frees the pool.<!--no rule-->
- A function that is given to a pool has the route, the allocator, the tree and the cancel token of the function that gave it, as a thread of `thread.Start` has those of its starter (§12.1). Its `context.temp` is the arena of the thread that runs it, which is emptied behind every task.<!--no rule-->
- The pool keeps the error of the first task that failed. `Wait` and `Close` return it, and the caller holds it (§9.6).<!--no rule-->
- Only the function value that is given to `Go` is cloned, at the call of `Go`. A function literal that the task makes later and that uses only variables of the function around the task still sees the originals (§5.2): a task that gives a task copies what the literal needs into a variable of its own, or the function around it keeps the variables as they are until every task has returned.<!--no rule-->
- The pool is Varemara's own; Go has none. It is not there in a freestanding program.<!--no rule-->
- Step 41.11 wrote it: the rules are in §12.1. `NewPool` has the tag `StartFailed` (a function with a bare `cant` has no tag to fail with, §9.2, and the pool has no memory to give back in one case that `Start` does not know: the block of the pool itself), and `Go` takes three blocks, not one (`docs/QUESTIONS.md` 453).<!--no rule-->

## 27. Finding memory mistakes (O51, P72)

These are planned additions. A program still chooses its allocator and when to give memory back (§11). The new checks introduce no hidden copies, implicit destruction, reserved words or changes to the ABI. Existing diagnostics such as returning a local address and keeping a lent error remain compiler errors (§9.6, §11.2). A clean test covers the executions it saw. A clean `vet` covers the facts it could establish. Neither proves memory safety.

### 27.1 Release history (M54)

`varemara test -mem-history N dir/...` keeps up to N recent releases in each test's guarded tracking allocator (§15), shared by its subtests.<!--VR-2500 front--> N is a nonnegative decimal integer.<!--VR-2501 front--> Zero turns history off.<!--VR-2502 front--> Reject invalid or overflowing counts and a positive count with `-no-leak-check`.<!--VR-2503 front--> Report a failure to set up requested tracking, including failure to reserve its history.<!--VR-2504 front--> Never silently run such a test unguarded.<!--VR-2505 front--> Ordinary tests keep their output and costs when history is off.<!--VR-2506 front--> A program can enable the same history on a fresh `mem.Tracking` with routes enabled.<!--VR-2507-->

- The key is the tracker and the exact base address.<!--VR-2508--> A successful allocation starts a new lifetime.<!--VR-2509--> Record size, allocation route and site.<!--VR-2510--> On a valid free keep these with the release route, site and reason before forgetting the live block.<!--VR-2511--> Bound the retained records by N, evict oldest first and release their storage.<!--VR-2512--> History belongs to the tracker, outside its live counts, leak reports and heap profiles.<!--VR-2513--> Destroying the tracker gives it back.<!--VR-2514--> Keep the same locking rules as `Guard`.<!--VR-2515-->
- A failed resize preserves the live record.<!--VR-2516--> An in-place resize updates the size.<!--VR-2517--> A move retains the allocation origin, retires the old address with reason `resize` and makes the new one live.<!--VR-2518--> `FreeAll` retires live blocks in allocation order with reason `freeAll`.<!--VR-2519--> Reuse invalidates old evidence for the address.<!--VR-2520--> Live storage takes precedence, including an interior address of a live block.<!--VR-2521--> A stale pointer with the same bits as a new live pointer cannot be distinguished.
- Reject an unknown free or resize without passing it to the backing allocator.<!--VR-2522--> Report a second free of a retained, individually freed base as `double free`, an attempt after resize or bulk release as `free after resize` or `free after freeAll`, and an invalid resize as `bad resize` with the known cause.<!--VR-2523--> For a strict interior address of a live block give its offset and allocation.<!--VR-2524--> Otherwise say `bad free` or `bad resize`.<!--VR-2525--> Never infer a foreign allocator, a stack address or a second free from missing history.<!--VR-2526--> Follow §11.2 for operations that do nothing.
- Preserve `DoubleFrees()` as the count of **all** invalid frees and resizes, including when routes are off.<!--VR-2527--> `BadFrees(a)` returns the captured routes as before.<!--VR-2528--> Test failure depends on counts even if formatting, copying a route or allocating a report fails.<!--VR-2529 front--> A missing detail reads `unavailable`.<!--VR-2530--> Keep evidence for a reported incident independent of later eviction.<!--VR-2531--> Bound detailed incidents too, reporting how many lack detail.<!--VR-2532--> With history off the existing §15 lines stay unchanged when available.<!--VR-2533 front-->
- **The lines of the report** (step 54.3; with the positions of §27.2 they are written as there, since step 55.3). With `-mem-history N` above 0 a test that has a block in use at its end, or an invalid free or resize, fails as before: the leak lines are those of §15, and for each invalid operation that has details there is a line `double free: <route>`, `free after resize: <route>`, `free after freeAll: <route>`, `bad resize after free: <route>` (also `after resize` and `after freeAll`), `bad free: <route>` or `bad resize: <route>`, with the route of the operation, from the test on, and below it, indented once more, `<size> bytes, allocated at <route>, retired by <reason> at <route>` for a release that is kept, and `inside a block of <size> bytes at offset <offset>, allocated at <route>` for an address inside a block in use.<!--VR-2534 front--> An address that nothing is known of has the line alone, as without a history.<!--VR-2535 front--> A route that could not be kept reads `unavailable`.<!--VR-2536 front--> Then `more invalid operations without details: K` for the operations after the first N (and those for which no memory was left for their record), and `invalid operations whose details are unavailable: K` for details that could not be read when the report was written;<!--VR-2537 front--> a leak whose routes could not be read is `leak: <bytes> bytes in <blocks> blocks, route unavailable`.<!--VR-2538 front--> A test whose guarded tracker, with its history, cannot be made fails with `-mem-history N: no memory <for what>; the test did not run` and does not run.<!--VR-2539 front--> `N` is at most 2147483647.<!--VR-2540 front--> Cases of `t.Run` share the tracker of their test;<!--VR-2541 front--> a test that ended at once with `Fatalf` is not looked at, as without a history.<!--VR-2542 front-->

### 27.2 Where memory came from (M55)

History mode records the source operation at each end of a block's lifetime on native and C builds, including `test -sanitize -mem-history N`.<!--VR-2543--> Give the route from the test, then the source file, line and column as for a compiler diagnostic.<!--VR-2544 front--> A function's declaration line is insufficient. Report the site of a deferred call where it was written.<!--VR-2545 front--> Preserve the originating operation through runtime helpers.<!--VR-2546--> When an exact site is unavailable, keep the route and mark the position unavailable.<!--VR-2547 front--> Never print raw addresses in the report.<!--VR-2548 front--> An example with two frees in one function follows.

```text
double free
    allocated    TestBuffer             buffer_test.vare:8:7
    first freed  TestBuffer->discard    buffer_test.vare:3:2
    freed again  TestBuffer->discard    buffer_test.vare:4:2
```

Include the allocation site for leaks in this mode.<!--VR-2549 front--> Keep separate sites separate when grouping.<!--VR-2550 front--> Order incidents by observation under the guard.<!--VR-2551 front--> Use the same positions and route spelling on both backends.<!--VR-2552-->

**The report with positions** (step 55.3). In a test with `-mem-history N` above 0 the file is named as the program names it in a trace (§9.3: the import path of its package in the module and the file;<!--VR-2553 front--> for a package of the library `std/`, its path and the file, as `std/encoding/json/free.vare`), then `:line:column`.<!--VR-2554 front--> A leak line is the line of §15 with ` at <position>` behind its route, and the blocks that one route allocated are one line for each position: `leak: 24 bytes in 3 blocks, TestBuffer->fill at example.org/kit/buffer/buffer.vare:19:7`; a leak whose route could not be kept has `unavailable` in the place of the route and no position behind it (`leak: 8 bytes, unavailable`, and `leak: 24 bytes in 3 blocks, unavailable` for several), one whose position is not known ends with `at unavailable`, and when the readout of the leaks as a whole could not be made (no memory for it) the one line stays `leak: <bytes> bytes in <blocks> blocks, route unavailable`, as in §27.1.<!--VR-2555 front--> An invalid free or resize is the block of the example above: a heading with the name of §27.1 (`double free`, `free after resize`, `free after freeAll`, `bad resize after free|resize|freeAll`, `bad free`, `bad resize`; for an address inside a block in use `bad free, inside a block of 32 bytes at offset 8`), and under it, indented once more, a line for each operation that took part, in the order of time: `allocated` (when a block is known), what ended the block (`first freed`, `moved by resize` or `released by freeAll`), and the operation that was wrong (`freed again` after a release, `resized`, or `freed` for an address that was no block).<!--VR-2556 front--> Each line has its label, its route from the test on and its position;<!--VR-2557 front--> the labels are padded to the longest one and two blanks, the routes to the longest and four.<!--VR-2558 front--> The size of a released block is not printed in this form: the position says which allocation it was.<!--VR-2559 front--> A route or a position that was not kept reads `unavailable`.<!--VR-2560 front--> The other lines of §27.1 (`more invalid operations without details: K`, `invalid operations whose details are unavailable: K`) are as they were.<!--VR-2561 front--> A test run without positions (a tracker made by a program, `testing` run by its own tests) keeps the lines of §27.1 as step 54.3 wrote them.<!--VR-2562 front--> In the lowered form (step 55.1) each call that is a memory operation of the source carries the number of its position in a table of the program (`new`, `make`, `clone`, `here`, `free`, `freeAll`, the free of an error that nothing holds any more, and a call of `Alloc`, `Free`, `Resize` or `FreeAll` of a value that is an allocator); a number is one position, so two operations of one line have two; a deferred call and the cleanup of a failing exit keep the number of the call where it was written; a position that is not known has the number of "unavailable"; and the runtime and the packages without steps carry none, since their operations are done for the one that called them.<!--VR-2563--> Only a test that keeps a history has the numbers and the table;<!--VR-2564--> every other program has neither, and no other operation or layout of the lowered form changes.<!--VR-2565--> The numbers reach the tracker (step 55.2) in code that both backends share: in such a program the frame of every step has one word behind its `Frame`, and the lowering writes the number of an operation into the word of the function that holds it before the call and 0 after it.<!--VR-2566--> An allocator that runs for the operation reads the word in the frame of the innermost step of its route (`runtime.CaptureSited`), which is the function that asked, on the stack of the thread that runs it: operations of other functions, other threads and the allocator's own requests for memory write other words, so nothing is saved or restored by hand, and an allocator below another one (a counter, an arena, a second tracker) has the position of the operation that its own caller asked.<!--VR-2567--> A helper without a step passes the word of its caller on, an operation that has no number (the growth of a dynamic array, an error) reads unavailable, and a `resume` block, whose route goes on in a place, does too (QUESTIONS 518).<!--VR-2568--> The tracker keeps the number behind each route it stores, and the readouts of §11.4 give the file, the line and the column.<!--VR-2569--> Tracking sees allocator calls. A read through a freed pointer calls no allocator. For such reads the C sanitizer supplies access, allocation and release stacks where available, and `vet` can relate source operations statically.

### 27.3 Memory checks in `varemara vet` (M56 and M57)

Extend §25.2. Run the following checks by default in `vet`, selectable with `-checks`.<!--VR-2570 front--> They have no effect on `build`, `run` or `test`.<!--VR-2571 front--> A finding names the offending operation and gives the earlier relevant positions on the same line.<!--VR-2572 front--> Report one primary cause per operation.<!--VR-2573 front--> Keep `//vare:vet-ignore <check> <reason>`, the exit status, and one `Found` outcome per emitted finding.<!--VR-2574 front--> For example, given `p := new(int)`, `q := p`, `free(p)`, then `free(q)` on successive lines, report the last call.

```text
main.vare:7:2: vet(doublefree): free of q: q aliases p allocated at main.vare:4:7 and freed at main.vare:6:2
```

| Check | Evidence sufficient for a finding |
|---|---|
| `doublefree` | Two releases of one block, including an alias or a pending `defer free(p)` that will release it again <!--VR-2575 front--> |
| `useafterfree` | Dereference, indexing or other access to storage known to have been released, including a view after a known arena reset or destruction <!--VR-2576 front--> |
| `viewfree` | A free of local storage, a literal's storage, a known borrowed view or a slice/string starting strictly inside an allocation. A slice starting at its allocated base may be freed under §11.2 <!--VR-2577 front--> |
| `stackescape` | Returning the address or view of a local through another variable, also when the variable holds it on one of the ways to the return only, returning a block of an allocator that a field or an element of was given such storage, or returning a block that pending cleanup releases before the caller can use it <!--VR-2578 front--> |
| `wrongallocator` | The allocator used for a pointer, slice or string is provably different from the one that allocated it <!--VR-2579 front--> |
| `lostmemory` | Extend §25.2 to discarded owned results (§27.5). A contract takes precedence over a guess based on an allocator parameter <!--VR-2580 front--> |

M56 handles direct, straight-line cases. M57 follows copies, reassignments, views and control flow. Track **which allocation** a value refers to, its base or offset, its allocator and lifetime.<!--VR-2581 front--> Copying a pointer makes an alias.<!--VR-2582 front--> Rebinding one name leaves other aliases alone.<!--VR-2583 front--> A new execution of an allocation in a loop may produce a different block.<!--VR-2584 front--> Respect nil, zero-sized values, empty strings, allocation failure, allocator-specific no-ops, containers cleared by `free`, and moves of errors.<!--VR-2585 front--> A change to `context.allocator` does not change the allocator captured by a preceding defer.<!--VR-2586 front-->

Apply §7 block exits in reverse registration order on fallthrough, return, break, continue, `fail` and failing `try`.<!--VR-2587 front--> Evaluate return expressions first.<!--VR-2588 front--> Follow the actual value or place captured by each defer.<!--VR-2589 front--> Report definite violations at reachable operations.<!--VR-2590 front--> At a join retain only facts true on every incoming path.<!--VR-2591 front--> A violation inside one reachable branch can be reported there.<!--VR-2592 front--> A value freed on only one arm is uncertain after the join.<!--VR-2593 front--> Invalidate affected facts for unresolved calls, alias writes, escaping closures, unsafe code and concurrent mutation.<!--VR-2594 front--> Do not infer ownership from a name like `Free`.<!--VR-2595 front--> Explain these limits in the guide.

### 27.4 Allocators under the address sanitizer (M58)

Hosted C builds with `-sanitize` mark invalidated payload bytes inaccessible to AddressSanitizer and restore access before legitimate allocator or client use.<!--VR-2596 c--> Keep the existing undefined-behaviour checks.<!--VR-2597 c--> Other builds, including native, freestanding and `-sanitize-threads`, have no dependency on these hooks.<!--VR-2598--> This work adds no per-access checks to ordinary builds.<!--VR-2599-->

- After an arena reset or `FreeAll`, stale accesses to the used part of the retained chunk should be detected before reuse.<!--VR-2600 c--> This includes `context.temp`.<!--VR-2601 c--> Keep the header accessible.<!--VR-2602 c--> Restore access before zeroing, growing, reusing or returning storage to the backing allocator.<!--VR-2603 c--> An arena's individual `Free` does nothing.<!--VR-2604--> In such a build every byte of a chunk that is not given out is poisoned (step 58.2): the tail of a new chunk, the bytes that alignment skips between two blocks, what an in-place `Resize` cuts off the last block, and after `Reset` or `FreeAll` the whole chunk that the arena keeps;<!--VR-2605 c--> a chunk is made accessible whole before it goes back to the backing allocator.<!--VR-2606 c--> Memory that the arena gives out again is valid again, so an old pointer into it is not reported, and a chunk that went back is the backing allocator's to check (the heap reports it itself).<!--VR-2607 c-->
- A pool or fixed buffer belongs to its caller. Provide an explicit, scoped opt-in for these buffers with a matching end operation that restores the caller's access.<!--VR-2608 c--> Never leave a caller's stack or shared buffer poisoned after that scope.<!--VR-2609 c--> Cover pool release and bulk reset, and fixed-buffer last-block release, shrink and reset.<!--VR-2610 c--> Protect allocator metadata, including a pool's links in freed blocks.<!--VR-2611 c--> Preserve live neighbours, alignment, zero filling, successful copies and the old block on failed resize.<!--VR-2612 c--> The opt-in is `BeginCheck()` and `EndCheck()` of a `mem.Pool`, a `mem.Fixed` and a `mem.StackFallback` (for its buffer;<!--VR-2613--> the blocks of the allocator behind it are that allocator's), called as `p.BeginCheck()` and at once `defer p.EndCheck()` (step 58.3).<!--VR-2614--> `BeginCheck` is for an allocator that has given out nothing yet (otherwise, and a second time, it panics) and poisons all the memory that the allocator manages; from then on only what is given out is accessible: a block of a pool is poisoned whole when it is freed, its link to the next free block with it, and unpoisoned before the pool reads the link and zeroes the block to give it out again; `FreeAll` poisons every block; a `Fixed` poisons the last block when it is freed, what a shrink cuts off, and everything at `Reset`, and a free of another block still does nothing, so that block stays accessible.<!--VR-2615 c--> `EndCheck` makes the whole memory accessible again and the allocator goes on unchecked;<!--VR-2616 c--> it does nothing for one that is not checked.<!--VR-2617 c--> The program uses the buffer only through the allocator until then. An allocator that is not checked calls no hook.<!--VR-2618-->
- Check only ranges the sanitizer can represent without affecting live bytes.<!--VR-2619 c--> Document partial granules, reuse, uninstrumented code and custom allocators outside these hooks. The hooks are `runtime.Poison(p, n)` and `runtime.Unpoison(p, n)`, for the allocators of `mem` (step 58.1), and `runtime.Sanitized()`, which says whether they mark anything.<!--VR-2620--> The C backend writes them: in a build with `-sanitize` they call the sanitizer's `__asan_poison_memory_region` and `__asan_unpoison_memory_region`, in every other build they do nothing and the program has no reference to the sanitizer.<!--VR-2621 c--> A native program has them as functions that do nothing, also one that stands on the C library.<!--VR-2622 native--> `Poison` marks only the whole granules of eight bytes inside the range: the bytes of a partial granule at either end stay accessible, so a range may be under-marked but a live neighbour is never made inaccessible.<!--VR-2623 c--> `Unpoison` restores the whole range.<!--VR-2624 c--> A deliberately invalid access belongs in a subprocess test whose expected result is a sanitizer report at the access. The ordinary suite still runs clean. Never use a crash alone as evidence.

**Routes for a stale access.** In a test with both `-sanitize` and positive `-mem-history`, supplement the original ASan report for a use after free in tracked storage.<!--VR-2625 c--> For an instrumented Varemara access to a uniquely identified retained block, show the allocation, release and access routes with their source sites.<!--VR-2626 c--> A read through a view may point inside the old range.<!--VR-2627 c--> Preserve the original sanitizer diagnostic and failure status.<!--VR-2628 c--> For example, a test of a connection could report the following.

```text
use after free
    allocated  TestServer->Server.Start->NewConnection  server.vare:20:7
    released   TestServer->Server.Stop->Connection.Close  conn.vare:40:2
    accessed   TestServer->Worker.Run->Connection.Read  conn.vare:18:9
```

A missing or ambiguous match, an evicted or reused address, or a call from uninstrumented code must never be attributed to an unrelated lifetime.<!--VR-2629 c--> Mark missing evidence unavailable.<!--VR-2630 c--> A tracker alone receives no notification of a stale read. No general interception of reads on native builds is implied.

How it is done (step 58.4). Only the program of a test that keeps a history and is built with `-sanitize` has it (`lower.Options.Correlate`).<!--VR-2631 c--> Every tracker with a history writes what its ring keeps into a snapshot of the runtime (`runtime.SnapRetire`): the range of the block, why it was retired, and the routes of its allocation and its release as the descriptions of their functions (constant data) and copies of the names of branches, the innermost 24 steps after the innermost step of the package `testing`, with the numbers of their sites.<!--VR-2632 c--> The snapshot is memory of the system, has room for the largest N that a tracker asked for, and drops a record when the tracker evicts it and when memory that overlaps it is given out again: by a tracker, the heap of the runtime, an arena, or a checked pool or `Fixed`.<!--VR-2633 c--> Its writers take a lock of their own;<!--VR-2634 c--> a record is invisible while it is written.<!--VR-2635 c--> The runtime sets the callback of the reports of the sanitizer (`__asan_set_error_report_callback`);<!--VR-2636 c--> the sanitizer calls it with the text of a report, on the thread of the access, before it ends the program.<!--VR-2637 c--> For `heap-use-after-free` and `use-after-poison` it matches the address of the report (`__asan_get_report_address`) to the one record whose range holds it, at any offset, and writes the heading (`use after free`, `use after resize`, `use after freeAll`, or `use after release` with `unavailable` for the allocation and the release when there is no single match) and the three lines after the report.<!--VR-2638 c--> The access is read from the stack of the report: the frames whose functions are steps of the program, by a table of their names in C that the compiler writes, from the innermost outwards to the first function of the package `testing`;<!--VR-2639 c--> its position is the file of the innermost one and the line of its frame.<!--VR-2640 c--> The callback takes no lock of the program, allocates nothing and reads no memory that was freed;<!--VR-2641 c--> the report and the exit code are the sanitizer's.<!--VR-2642 c--> Both gcc and clang have the interface. Limits: the access has a line and no column (the column of a report is one of the C); a frame of a function that the C compiler put inline is named by that function; an allocator of the program that is not one of those above does not drop the records of memory that it gives out again; the access of a block that a tracker never retired, or that left its ring, reads `unavailable`. So that the line of a frame is the line of its statement, the C backend writes a `#line` directive before every line of C after the first that one line of the source becomes, except declarations and lines that only open or close a block.<!--VR-2643 c-->

### 27.5 Optional ownership contracts (M59)

A function or method may give `vet` a contract in its immediately preceding documentation comment.<!--VR-2644 front--> Each of the following forms takes one line.<!--VR-2645 front--> These ordinary comments survive formatting.<!--VR-2646 front--> They add no language keywords. The compiler ignores them.<!--VR-2647 front--> The default `ownership` check in `vet` reads them and reports violations.<!--VR-2648 front--> A project can require this check to pass before accepting a change.

```vare
// vet:borrow data
func Inspect(data []byte) int { return len(data) }

// vet:own data
func Destroy(data []byte) { free(data) }

// vet:result 1 own
func Create() []byte { return make([]byte, 100) }

// vet:borrow data
// vet:result 1 borrow data
func Tail(data []byte) []byte { return data[1:] }
```

- A parameter is named by its declared name.<!--VR-2649 front--> Results are numbered from 1, left to right, excluding the implicit error.<!--VR-2650 front--> Initially support named, non-variadic pointer, slice and string parameters and corresponding result types.<!--VR-2651 front--> Leave `error` to §9.6.<!--VR-2652 front--> A duplicate, contradictory, malformed or unsupported contract, an unknown parameter or a bad result index is a `vet(ownership)` finding at the comment.<!--VR-2653 front--> Ignore the invalid contract for inference.<!--VR-2654 front-->
- `borrow` permits access during the call, including mutation where the type permits it.<!--VR-2655 front--> The callee cannot release the block, transfer ownership or retain an alias after return except through a declared borrowed result tied to that parameter.<!--VR-2656 front--> The result shares its source's lifetime and cannot be freed independently.<!--VR-2657 front-->
- `own` on a parameter transfers responsibility at call entry on success and failure.<!--VR-2658 front--> The caller and its aliases lose permission to access or release it.<!--VR-2659 front--> A deferred consuming call transfers at execution, using the value captured at registration.<!--VR-2660 front--> The callee may release, return as owned, or pass on ownership.<!--VR-2661 front--> An owned result transfers responsibility to the caller on success.<!--VR-2662 front--> A nil result carries no block.<!--VR-2663 front--> No annotation changes which allocator a value needs.<!--VR-2664 front-->
- Check declarations, bodies and statically resolved calls, including imports.<!--VR-2665 front--> Report proven contract violations as `ownership`, including passing a borrow as owned, using an alias after transfer and returning a borrow as owned.<!--VR-2666 front--> Use `lostmemory` for dropping an owned result.<!--VR-2667 front--> An unannotated parameter or result has unknown ownership.<!--VR-2668 front--> A contract describes the outer block only.<!--VR-2669 front--> Dynamic dispatch, deep ownership of fields and arbitrary retention through unsafe code remain outside this first version.

How a contract is read (step 59.1). A line of a contract is a `//` comment of the documentation comment of a function or a method declaration whose text, after the `//` and its blanks, starts with `vet:`;<!--VR-2670 front--> the word follows the colon at once (`vet: borrow data` is no form), the line has the words of one form and nothing else, and a `vet:` line anywhere else (a comment of a type, a block comment, a comment inside a body) is an ordinary comment.<!--VR-2671 front--> Each clause is checked against the declaration, and one that is wrong is a finding at its comment and gives no fact, while the valid clauses of the same comment stay: a second clause that says the same of a parameter or a result is reported and the first is kept; two that say different things are both dropped; a borrowed result whose parameter has no valid `borrow` is dropped.<!--VR-2672 front--> The parameters and results of a generic function and of a method of a generic type, which are checked only in their copies (§5.3), are read from their declaration: a pointer and a slice are eligible, a type parameter is not, and a name is looked up in the package, in the universe and in the packages it imports.<!--VR-2673 front--> The contract of a declaration is found for a call through the declaration of what the call names: a function, a method, an instance of a generic function or of a method of a generic type, in the package or in one it imports.<!--VR-2674 front--> A finding of `ownership` is at a comment, and a comment cannot end with `//vare:vet-ignore`: a wrong contract is fixed, not silenced.<!--VR-2675 front-->

How a body is checked against its own contract (step 59.2). The walk of §27.3 follows the function with each parameter that a valid clause names as a block that it knows, so that a copy or a view of it is the same block, and a parameter that may be nil is no block on the way where a comparison with nil says so.<!--VR-2676 front--> A borrowed parameter: its free (also deferred, also through a copy) is a finding at the call; giving it to a parameter that the contract of a resolved callee owns is a finding at the argument; an assignment of it to a global, or to a field, an element or the target of a pointer reached through a parameter, the receiver or a global, is a finding at the value (a variable of the function, and what is reached through one, is not known to outlive the call); and a return of it is a finding unless the result is declared `borrow` of that parameter, also through a result that has no clause.<!--VR-2677 front--> An owned parameter: at each way out of the function that is reached (a return, a fail, a `try` that fails, the end of the body), after the deferred calls of the blocks that it leaves ran, it is freed, given to a parameter that a resolved callee owns (a deferred call takes it when it runs), or given back as a result (with or without a clause); a way out where it is none of these is a finding at the return, the fail, the `try` or the closing brace.<!--VR-2678 front--> An owned parameter that the body keeps or gives where the walk cannot follow (an argument of a call without a contract for it, the receiver of a method, an element of a literal or of `append`, an assignment to anything but a variable of the function, a capture, its address; through any variable that is given a copy or a view of it) may have gone to an owner, and none of its ways out is a finding.<!--VR-2679 front--> An owned result: a borrowed parameter, a string constant, a view that starts inside a block, and a block that was freed or given to an owner are findings (the storage of a variable of the function is `stackescape`'s).<!--VR-2680 front--> A borrowed result: another borrowed parameter, an owned parameter, a block that the function allocated, and a string constant are findings.<!--VR-2681 front--> The copies of a generic declaration are checked with their types, against the contract of the declaration.<!--VR-2682 front-->

How a call is checked (step 59.3). In every function, a call that resolves to a function or a method with a contract gives the walk of §27.3 its facts, for all the checks of memory: a result declared `own` (the only result of the call) is a new block, which may be nil;<!--VR-2683 front--> a result declared `borrow p` is a view of the argument for `p`, of its block when the walk knows it, and never a block to free.<!--VR-2684 front--> So `lostmemory` reports a dropped owned result by the contract and not by the guess from an allocator parameter (a function with a contract is judged by it alone), `useafterfree` a view of a freed block, `viewfree` the free of a borrowed result, and `doublefree` an owned result freed twice once a comparison with nil has made it a block.<!--VR-2685 front--> `ownership` adds: an argument for a parameter declared `own` is the callee's from the call on, on both of its ways out, also through every copy and view of it, or from when a deferred call runs;<!--VR-2686 front--> a use, a free or a second transfer of it afterwards is a finding (through `history`: "b was given to store.Destroy, which owns it, at ..."), and so is a borrowed parameter, a borrowed result or a block already freed given to an owner.<!--VR-2687 front--> An owned result is the caller's: a way out of the function where it is neither freed, given to an owner nor returned is a finding at the return, the fail, the failing `try` or the closing brace, unless a variable that holds it (not a view of it) is kept where the walk cannot follow, as for an owned parameter, or belongs to the function around a function literal.<!--VR-2688 front--> A function without a contract that calls none is not walked by `ownership`;<!--VR-2689 front--> a function literal is walked as a function of its own.<!--VR-2690 front--> A call that does not resolve (a function value, an interface method) and a function without a contract stay unknown.<!--VR-2691 front-->

A call that can fail (step 64.5). The error of a function with `cant` is no result of it: `v := try f()` gives `v` the contract of the one result of `f`, and so does `v, err := f()`, where `v` is nil on every way on which `err` is not (after `if err != nil`, and where `fail err` leaves).<!--VR-2692 front--> Before this step only a call that cannot fail gave its contract, so most of the owned results of the library, which come from functions that can fail, gave nothing; the demonstration of 64.5 found it, and the library had one place to repair: `text/template.safeCall` dropped the slice of the results of `reflect.Value.Call` (in the arena of the execution, so nothing grew), and frees it now.

When nobody has to free an owned result (step 64.3). Declaring the library gave every program that calls it owned results, so the check asks who frees one only where somebody has to.<!--VR-2693 front--> (1) The allocator that the call gives decides: the argument for the last parameter that is a `mem.Allocator` (a list that is handed on with `...` behind it changes nothing), the default value of that parameter, or `context.allocator` for a function that takes none.<!--VR-2694 front--> A result in `context.temp`, in an arena or a fixed buffer that the function made, or in a `context.allocator` that the function set to one of them goes with all the blocks of that allocator, and keeping it to the end is no finding.<!--VR-2695 front--> (2) An allocator that came as a parameter can be an arena of the caller: nothing is reported for its blocks.<!--VR-2696 front--> A function whose caller set `context.allocator` to an arena cannot know it, and is asked as any other;<!--VR-2697 front--> it says what it means by an allocator argument.<!--VR-2698 front--> (3) An empty string has no block: on the way where a comparison (`s == ""`, `len(s) == 0`) says that the owned string is empty there is nothing to free.<!--VR-2699 front--> An empty slice can have a block and is asked for.<!--VR-2700 front--> (4) A block that is freed only where a comparison says that it is not nil is freed on both ways.<!--VR-2701 front--> (5) A key or a value that an assignment puts into a map is kept by the map, as one that goes into a list is.<!--VR-2702 front--> All of this is about a block that nobody frees;<!--VR-2703 front--> a block that is freed twice, used after its free or given to an owner twice is a finding with every allocator.<!--VR-2704 front-->

What a contract cannot say, in this version: a result that is a new block on one way and its argument on another (conditional ownership: such a function has no `result` clause, and its callers are not checked for it); a transfer that happens only when the call succeeds (an `own` parameter is the callee's on both ways); a result with several values from one call (a clause is read only for the result of a call that has one; the error of a function that can fail is not one of them); the ownership of what a block holds (the elements of the list of `strings.Split` are views of `s` while the list is the caller's block; a `bytes.Buffer` owns its array): a contract says nothing of fields and elements; the receiver of a method; a variadic parameter; and which allocator a block needs, which the code says (`free(b, a)`).

What the library declares (step 64.3). Each of the 12,046 parameters and results of the standard library without a clause was decided from its body and its documentation: 9,000 clauses in 733 files, with the files of every layer to the system. `varemara vet -checks missingownership std/...` lists the 3,136 that stay without one, and `docs/STD_AUDIT.md` has the reason for each group. In a function that a program calls the most common ones are: a result that is a view of the receiver or a part of it (`bytes.Buffer.Bytes`); a result that belongs to something else, which gives it back (the variable of `flag.Int`, a template that `Template.New` adds to a set, the strings of `Request.BasicAuth`); a constant or a variable of the package (`time.Month.String`); memory of `context.temp`; and a result that is new memory on one way only (`csv.Reader.Read` with `ReuseRecord`). A declaration is a comment: the program that is built is the same with and without them, but for the numbers of the lines.<!--VR-2705 front-->

**Audit of missing contracts.** `varemara vet -checks missingownership dir/...` asks which declarations still need a decision.<!--VR-2706 front--> It is opt-in.<!--VR-2707 front--> Combine it with `ownership` by writing `-checks missingownership,ownership`.<!--VR-2708 front--> Normal builds, ordinary `vet` and default editor diagnostics stay quiet about omissions.<!--VR-2709 front--> Explicitly selecting this check enables the audit even in a package that has no annotations at all.<!--VR-2710 front-->

- Inspect exported and private function and method declarations in the selected packages, once per source declaration.<!--VR-2711 front--> Load dependencies for resolution but report their omissions only when selected.<!--VR-2712 front--> Include every eligible slot from this section, including named types with those underlying types, named parameters in grouped declarations and both named and unnamed results.<!--VR-2713 front--> Exclude receivers, unnamed or blank parameters, variadic tails, implicit errors, function literals and unsupported types.<!--VR-2714 front--> No annotation can currently describe those exclusions. Document these limits.
- Give one `missingownership` finding for each eligible parameter or result with no valid clause.<!--VR-2715 front--> Point at the parameter name or at the result name or type.<!--VR-2716 front--> Include the qualified function or method name, the parameter name or 1-based result index and the available forms.<!--VR-2717 front--> Check partially annotated signatures slot by slot.<!--VR-2718 front--> A malformed clause supplies no evidence.<!--VR-2719 front--> Under combined checks its syntax error points at the comment, and the missing contract points at the declaration.<!--VR-2720 front--> A borrowed result must name a parameter declared borrowed.<!--VR-2721 front--> Never guess a contract or edit the source.<!--VR-2722 front-->
- Apply §25.2 selection and suppression, order by file and source position, then by declaration order for a tie.<!--VR-2723 front--> Give each unsuppressed finding its own `Found` outcome.<!--VR-2724 front--> On a successfully loaded program exit 1 if findings remain, 0 otherwise.<!--VR-2725 front--> A reasoned suppression only hides the finding, it supplies no ownership facts.<!--VR-2726 front-->

For example, in the following declaration only `src` is annotated.

```vare
// vet:borrow src
func CopyInto(dst []byte, src []byte) []byte {
    copy(dst, src)
    return dst
}
```

```text
buffer.vare:2:15: vet(missingownership): buffer.CopyInto parameter dst needs vet:borrow dst or vet:own dst
buffer.vare:2:39: vet(missingownership): buffer.CopyInto result 1 needs vet:result 1 own or vet:result 1 borrow <parameter>
```

After reviewing this body, add `// vet:borrow dst` and `// vet:result 1 borrow dst`. The audit is then clean for this declaration and the caller knows the result shares the lifetime of `dst`.

How it is done (step 59.4). The checks are of two sets: those that run by default (`checks.Names`, the set that the editor and the playground of M45 use), and those that run only when they are named (`checks.Optional`): `missingownership`.<!--VR-2727 front--> Both share `slotsOf` and `readContract` with `ownership`, so a slot is eligible and a clause valid for one exactly when they are for the other. The audit reads each declaration of the selected packages once, from its source (a generic declaration is not read again in its instances), and a package that two patterns select is loaded once.<!--VR-2728 front--> The qualified name is the name of the package, the receiver type for a method, and the function: `buffer.CopyInto`, `bytes.Buffer.Bytes`.<!--VR-2729 front--> A result that is a view of the receiver is a slot that no clause can close in this version.<!--VR-2730 front--> The audit of the library at step 59.4 (`docs/implemented-proofs/59.4-audit.txt`): 11,856 slots without a clause in 172 packages, four decided.

### 27.6 Evidence and decision after M59

For each memory bug fixed, keep a regression that fails for the original reason before the fix and passes afterwards. Include allocation failure and early exits where relevant. Check the compiler's error moves and cleanup on both backends, and library ownership under tracking and sanitizers. Separate mistakes in lowering from mistakes in library contracts and in user code.

After the library pilot, record which regressions each check catches, misses and false alarms, the runtime and memory cost of history, and the cost of running `vet`. Decide whether additional checks, more contracts or a general borrow checker would address the remaining cases. A mandatory borrow checker, automatic cleanup of ordinary values and a change to assignment semantics require a separate language decision.

The evidence of M59 (step 59.5) is in `docs/implemented-proofs/59.5-evidence.txt`: of the six regressions that the reviews of M23, M38, M40 and M53 fixed, two were mistakes of the compiler and one of a test, which no reader of the source can see; of the three of the library, `vet` finds the shape of two when the function that makes the block or the view has a contract, and none finds what a block holds or the release by a growth. The recommendation and the decisions that remain are QUESTIONS 889.

## 28. Route coverage for errors and outcomes (O52 to O55, P73, P74)

**§28.9 holds where it differs from the sections before it:** the owner changed on 2026-12-20 the name, the roots, the calls that a route follows and the reports.

This is planned work. An event here is a Varemara outcome emitted by `grow`. A package can pass the tag ledger (§15) even when one caller has never exercised a failure another caller checked. Coverage shows the difference. It leaves the meaning of `cant`, `grows`, matching, recording and ordinary tests unchanged.

### 28.1 What is counted (M60)

There are four independent inventories.<!--VR-2731 front--> Each row has a **possible** total, an **executed** subset and an **asserted** subset of those executions.<!--VR-2732 front--> Count unique identities, never calls or leaves.<!--VR-2733 front--> Repeating a test cannot increase a percentage by repeating the same path.<!--VR-2734 front-->

| Row | Identity | Owner in a breakdown |
|---|---|---|
| Error tags | `cant` declaration and tag | declaring package and function <!--VR-2735 front--> |
| Error routes | selected root, visible ordered steps and terminal error tag | root package and function <!--VR-2736 front--> |
| Outcome tags | `grows` declaration and tag | declaring package and function <!--VR-2737 front--> |
| Outcome routes | selected root, visible ordered steps and terminal outcome tag | root package and function <!--VR-2738 front--> |

- Load the selected packages as for `test`, using the actual build configuration.<!--VR-2739 front--> That has the layer to the system: the files that end with `_sys` with the native backend, those with `_libc` with the C backend, by the rule with which `test` chooses its backend from the flags (step 64.2).<!--VR-2740 front--> A package that has both and whose program uses C (§14.2) is built with the native backend on the C library;<!--VR-2741 front--> its routes are asked for with `-backend c`.<!--VR-2742 front--> With no directory use the current package.<!--VR-2743 front--> Include subdirectories for `dir/...`.<!--VR-2744 front--> Inventory production sources without test files.<!--VR-2745 front--> Use the ledger's tag owners (§15), including private declarations, methods, function literals and generic declarations.<!--VR-2746 front--> Exclude synthetic test code and interface promises without concrete declarations.<!--VR-2747 front--> A production package without tests still contributes its possible items with zero evidence.<!--VR-2748 front-->
- By default use every route-visible production function in a selected package as a root, including private helpers.<!--VR-2749 front--> Keep cross-package steps and terminal tags reachable from it.<!--VR-2750 front--> Count an imported tag in the tag totals only when its declaring package is selected.<!--VR-2751 front--> An observation can cover a root and a shorter route rooted at one of its steps.<!--VR-2752 front--> Require independent evidence for each root as in §28.3.<!--VR-2753 front--> Never count the same identity twice in the combined report.<!--VR-2754 front--> A function breakdown shows owned tags separately from routes starting there.<!--VR-2755 front-->
- Identity includes kind, module import paths, declaration names with receiver and literal numbering as in §8, and the terminal declaration and tag.<!--VR-2756 front--> Use the compiler's identity for generic declarations.<!--VR-2757 front--> Keep distinct declarations separate even when their printed route names coincide.<!--VR-2758 front--> Two sites with the same route share a row with both locations.<!--VR-2759 front--> Store stable structural keys independent of address, absolute directory, line numbers and traversal order.<!--VR-2760 front--> Use package-relative source paths and compiler line and column conventions for root, intermediate calls, terminal `fail` or `grow` sites, test declarations and matching assertions.<!--VR-2761 front--> List multiple candidate sites where an edge has several.<!--VR-2762 front--> Distinguish an inferred site from a site observed at runtime.<!--VR-2763 front-->
- For errors follow only propagation edges of `cant -routes` (§16.1), including `try`, returned errors and `fail e`.<!--VR-2764 front--> A caller that catches an error and succeeds does not acquire a propagated route.<!--VR-2765 front--> For outcomes follow `grows -routes` call edges, including calls whose errors are handled.<!--VR-2766 front--> Apply §8 and §16.1 for invisible steps, generic functions, interfaces, function values, `branch`, threads and saved places.<!--VR-2767 front--> A static possibility means a candidate in this graph.<!--VR-2768 front--> It does not guarantee feasible input.
- **How it is written (step 60.1).** `tools/routes/internal/model` holds an item as its kind, its steps (each the import path of its package and the name of §8.1: `UserService.CreateUser`, `UserService.Batch.func1`, a generic function by its declaration) and its tag; its key is that and nothing else, `error-route example.org/cov/service.UserService.CreateUser -> example.org/cov/store.Save : DiskFull`, and its display is what `cant -routes` prints, `UserService.CreateUser->Save.DiskFull`, which two items may share.<!--VR-2769 front--> As in the names of Go's symbols, a dot in the last element of an import path is written `%2e` and a `%` is written `%25` (`gopkg.in/yaml%2ev3.Marshal`), so that the first dot after the last slash ends the path.<!--VR-2770 front--> A site is `call`, `fail` or `grow` with the import path of its package, a slash, the name of the file in the package's directory, and the compiler's line and column: the column of a call is where the call starts (after `try`), that of a `fail` or a `grow` where the statement starts.<!--VR-2771 front--> Evidence is the tests that executed an item, each once, and the checks that asserted it (`test@site`), each once; a check of an item that no test executed is not counted (asserted ⊆ executed).<!--VR-2772 front--> The text that `Parse` reads and `Text` writes is the format of `testdata/coverage/basic/inventory.txt`, the inventory written by hand that M60 to M62 test against; memory that runs out is the panic `out of memory`, and a line that is not of the format is the failure `Syntax` with the number of the line.<!--VR-2773 front-->
- **How the routes are found (step 60.2).** `EachRoute` of the call graph (`internal/routes`, and its port `vare/routes`, which give the same routes: `internal/frontcompat.TestEachRouteOfPrograms`) walks what `Routes` walks for `cant -routes` and gives each route by its functions: the steps, the places of the calls out of each (several when a body calls the next step at several places, or through an interface at several), the function that declares the tag and the places of its `fail` statements with it.<!--VR-2774 front--> Routes that print alike through two declarations are two; one route reached by two ways (by name and through an interface, or through two functions of a package with `//vare:nostep`) is given for each, and the inventory merges the places.<!--VR-2775 front--> When a function of a package with `//vare:nostep` declares the tag, the route ends at its caller, as it prints, and its key has ` in ` and that declaration (`error-route m/p.spawn : StartFailed in thread.Start`); the last step then has the call that leads there.<!--VR-2776 front--> The limit counts routes by their functions, so a root can reach it where `cant -routes`, which counts texts, does not; that search is reported as stopped and its routes found so far stay.<!--VR-2777 front--> `tools/routes/internal/inventory` adds the tags of the selected packages and the routes of each of their functions to the inventory; a package that is imported and not selected adds no tag, and the routes that end there are routes of the root that reaches it.<!--VR-2778 front--> In a program loaded by patterns the package `main` has the import path of its directory.<!--VR-2779 front-->
- **How the outcomes are found (step 60.3).** `EachGrowsRoute` walks what `GrowsRoutes` walks for `grows -routes` (every edge of the call graph that leads to an outcome, a call whose errors are handled included) and gives each route as `EachRoute` does, with the places of the edges out of each step and their kinds: a call by name, a literal, a function value, a method behind an interface, a call that goes on through a function of a package with `//vare:nostep`, and a call in a resume block, which stands below every function that keeps a place.<!--VR-2780 front--> A place is noted once, with the kind of the call in the body.<!--VR-2781 front--> An outcome that a function with no step declares keeps that declaration (`... : Started in thread.Start`), and the route ends at the caller, at its call of that function.<!--VR-2782 front--> The inventory marks a route `uncertain` with the reasons of its edges when an edge has no call by name and no literal (`interface`, `value`, `through`, `resume`), and `branch` when a step works out the name that it gives its step with `branch`; a constant name is certain.<!--VR-2783 front--> Two outcomes spelled alike are two items when their declarations differ.<!--VR-2784 front--> The site of a call is in the file where it is written, which for a resume block may be another function's, of another package.<!--VR-2785 front-->

### 28.2 Finite analysis and honest totals (M60)

Use the bounded searches of §16.1.<!--VR-2786 front--> `-limit N` is a positive integer, default 10000 routes per root per kind.<!--VR-2787 front--> Keep a separate bounded search budget.<!--VR-2788 front--> Stream or share common prefixes so a dense graph cannot require materializing every path before applying a limit.<!--VR-2789 front-->

- Enumerate simple paths once.<!--VR-2790 front--> Report a recursive edge at its source, with repeated depths outside the finite inventory.<!--VR-2791 front--> Distinguish resolved concrete candidates from unresolved dispatch.<!--VR-2792 front--> Expand known constant branch alternatives only where their mapping to steps is established.<!--VR-2793 front--> Identify dynamic names, unresolved targets, ambiguous saved places, unsupported roots and ambiguous tag identities explicitly.<!--VR-2794 front--> Never count an interface placeholder, branch pattern or recursion marker as a covered route.<!--VR-2795 front-->
- Report `complete`, `partial` or `unavailable` for each affected kind and root with reasons, including route limit, search budget, unavailable evidence and dropped records.<!--VR-2796 front--> Keep finite candidates visible with their status.<!--VR-2797 front--> A computed percentage over an incomplete set is labelled **known routes only**.<!--VR-2798 front--> Never present it as complete coverage.<!--VR-2799 front--> With no usable denominator show `n/a` and JSON `null`.<!--VR-2800 front--> Include counts and locations of observed paths outside the inventory in a separate list.<!--VR-2801 front--> They cannot silently increase the numerator or denominator.<!--VR-2802 front-->
- A limitation affects only the rows it touches.<!--VR-2803 front--> A recursive outcome path need not obscure the error tags.<!--VR-2804 front--> A parent summary inherits limitations in its selected rows.<!--VR-2805 front--> Source, loader, build and corrupt-data errors are command failures.<!--VR-2806 front--> Never turn a failed search or lost evidence into a clean zero.<!--VR-2807 front-->
- **How the bounds are kept (step 60.4).** `WalkRoutes` and `WalkGrowsRoutes` take a `Walk`: the limit of routes, by their functions (the search stops with too many routes at the first new route past it, and with too long a search after `200 * limit + 10000` steps, so a dense graph is never walked to its end), a function for each route, one for each call back into a function on the way (the recursion, reported once at that call, by the function that makes it, the one it calls again and its first place, with the way on which the search met it first), and one for each call that nothing stands behind (an interface that no type of the program has, a function value of a type that no function is a value of: once, with what it calls); `Steps` counts what the search did.<!--VR-2808 front--> The search in Varemara keeps its way on stacks and what it works out of a function once, so its memory grows with the depth of the way, the functions and edges that it meets and the routes that it gives, and not with its steps; the inventory gives the search of each root a scratch arena.<!--VR-2809 front--> Each of these is a limitation of the inventory, with its root, its kind, its reason (`limit`, `budget`, `recursion`, `unresolved`), its places and its detail; a row is `partial` when a limitation of its own kind hides routes (a limit, a budget, an unresolved call), and a recursion leaves it complete, since its repeated depths are no routes.<!--VR-2810 front--> The tags never are partial for a limitation of routes.<!--VR-2811 front--> An unresolved call of outcomes is reported along the ways that the search of outcomes walks, which are those that lead to an outcome (a root is always walked).<!--VR-2812 front-->

### 28.3 Execution and assertion evidence (M61)

Run the selected package tests with opt-in coverage instrumentation, including the outer test package and `t.Run` cases.<!--VR-2813--> Use the production inventory of the same build.<!--VR-2814--> Attribute each observation to a package, test, nested case and source site.<!--VR-2815--> Distinguish repeated case names by their occurrence in the parent.<!--VR-2816--> Carry the identity into workers independently of route frames.<!--VR-2817--> Preserve the logical route through threads, `branch`, `here` and `resume`.<!--VR-2818--> End a case's attribution when it ends.<!--VR-2819--> Late or ambiguous observations are listed separately, never charged to a subsequent test.<!--VR-2820-->

| Evidence | Errors | Outcomes |
|---|---|---|
| Executed tag | a local `fail Tag` creates the error | a real leaf was appended to the current tree <!--VR-2821--> |
| Executed route | that error actually leaves the specified root through the given chain | a recorded leaf has that chain from the root to the tag <!--VR-2822--> |
| Asserted tag | a qualifying successful error-route check as in §15 on that execution | a qualifying successful outcome query as in §15 on that live leaf <!--VR-2823--> |
| Asserted route | a successful test check explicitly names the complete chain for that root and the terminal tag | the successful query explicitly names that chain and tag on a matching leaf <!--VR-2824--> |

1. Capture the original error's steps before reader-relative trimming (§8.5) and confirm propagation at each relevant exit.<!--VR-2825--> Preserve identity through moves, clones and forwarding.<!--VR-2826--> A caught error can execute the callee's route without executing a route out of its caller.<!--VR-2827--> Do not invent missing steps of a reduced error (§9.4).<!--VR-2828--> A deserialized error, a replayed tree, or a leaf loaded from disk supplies no new execution.<!--VR-2829--> Copying or filtering a live tree retains origin where provable.<!--VR-2830--> Copies and repeated queries do not create new executions.<!--VR-2831-->
2. Respect `context.fate` and its root (§10.2).<!--VR-2832--> With nil fate a `grow` emits nothing.<!--VR-2833--> Never switch recording on implicitly, evaluate skipped metadata or count a potential call as an event.<!--VR-2834--> Report recording-disabled observations separately where observable.<!--VR-2835--> Provide a guide example that creates a tree inside the test, records, queries it and frees it after all workers finish.
3. For assertions use successful `err.HasRoute`, a matching route case of `switch err`, `Tree.HasRoute`, `Leaf.HasRoute`, `Find`, `Only` and `Ends` as specified in §15.<!--VR-2836--> Match the actual error or returned leaves, including several distinct paths in a query.<!--VR-2837--> Count checks made from test source or its test helpers, including the external test package.<!--VR-2838--> Exclude production error handling, incidental logging, printing, tag comparisons and unmatched queries.<!--VR-2839--> Record the source of the check.<!--VR-2840--> Here “asserted” means that a qualifying query succeeded. It cannot prove the test would fail if its result changed.
4. A route assertion requires every visible step from the selected root through the tag, in order, as complete step names.<!--VR-2841--> Respect the reader's view and the actual matched identity.<!--VR-2842--> A longer explicit chain also verifies its explicitly named suffixes.<!--VR-2843--> A shorter query cannot verify omitted callers.<!--VR-2844--> For example, `Save.DiskFull` alone cannot assert `UpdateUser->Save.DiskFull`. A check of `CreateUser->Save.DiskFull` cannot verify the route from `UpdateUser`. Preserve the less restrictive tag rules of §15 independently.<!--VR-2845--> Keep the two sets of test names for executions and assertions.<!--VR-2846--> Match each assertion to evidence of the same origin.<!--VR-2847--> Do not combine an unrelated execution in another test with a matching string.<!--VR-2848-->
5. Only passing tests in a passing case hierarchy contribute credit.<!--VR-2849--> Keep failed, aborted, skipped and filtered runs labelled, with their evidence separate.<!--VR-2850--> A failed or incomplete test run cannot pass a coverage gate.<!--VR-2851--> Do not credit setup outside tests or benchmarks.<!--VR-2852--> Keep ordinary test failures, leak detection, `cant.lock` and the ledger visible.<!--VR-2853 front--> Still write usable reports when tests or the ledger fail.<!--VR-2854 front--> Do not disable existing checks to obtain a successful status.
6. Coverage instrumentation is separate from the ledger's mark per tag and independent of `-cover`.<!--VR-2855--> It must not change user routes, add user allocator requests, touch application output, capture metadata values or change program results.<!--VR-2856--> Use bounded, thread-safe storage outside the tested allocator, report overflow, and release it after collection.<!--VR-2857--> Ordinary builds contain no coverage probes, tables or recording overhead.<!--VR-2858-->

- **How the evidence is written (step 61.1).** `varemara test -evidence FILE` builds the program of the tests with evidence and runs it with `FILE` open as its file descriptor 3, which is the channel: its arguments, its environment and its output are those of every other run.<!--VR-2859 front--> With `dir/...` the flag names a directory, and each package with tests writes into a file named after its import path, with `%` written `%25` and `/` written `%2f`, and `.evidence` behind it;<!--VR-2860 front--> a package without test files is not built and has none.<!--VR-2861 front--> `-evidence-limit N` (default 1048576, 0 for no limit) is the most records of what the tests did;<!--VR-2862 front--> the starts and the ends of the runs are never left out.<!--VR-2863 front--> The flag is for the tool of §28.4;<!--VR-2864 front--> `-fuzz` refuses it.<!--VR-2865 front--> The program is another program for the cache: the key has the evidence, its limit and its line `build`.<!--VR-2866 front--> The stream, version 1, is lines of words: `varemara-evidence 1`; `build` with the compiler's version, the target, the backend and the options that change the program (`release`, `sanitize`, `sanitize-threads`, `no-bounds-check`, `no-simd`, `cpu=...`), and no path; `source` with the SHA-256 of the files of the package that are no test files, each by its name, its length and its bytes in the order of the names; `package` with the import path; `filter` with the text of `-run`, when there is one; then, in the order in which they happened, `start ID PARENT OCCURRENCE NAME` (a run of a test or of a case: `PARENT` is 0 for a test, `OCCURRENCE` counts the earlier runs with the same name under the same parent, so a test of the outer test package with the name of one of the package has 1), `end ID pass|fail`, the records of what a run did (`mark ID TEXT` in this step, which `runtime.EvidenceMark` writes for the tests of the channel; the next steps add theirs), `late ID ...` for one that came for a run that had ended and `outside ...` for one with no run (an `init`, a benchmark); and at the end `dropped N` and `done`.<!--VR-2867--> A name and a text have each byte below `!`, the byte 0x7f, `%`, `:` and `@` written as `%` and two hexadecimal digits (`:` and `@` since step 61.2).<!--VR-2868--> A stream without `done` was cut: the buffer is written at each start and end, so it ends with the start of the run that the program was in, and a run that did not end is no evidence.<!--VR-2869--> The runtime keeps the stream in 64 KiB of the system's memory, outside every allocator of the program, and a lock that the threads spin on guards it;<!--VR-2870--> what comes before the first test waits in the buffer, and is dropped and counted when it does not fit.<!--VR-2871--> The run that work is done for is the one of the innermost place that its route goes on in, or the one of the context (a word that every context has, `Test`): `testing` sets it for each test and case, a thread gets the one of the function that started it, and `here` keeps it in the place, so a job of a pool counts for the test that gave it and a resumed place for the test that kept it.<!--VR-2872--> A program built without evidence writes nothing, and its runtime does not look for a run.<!--VR-2873--> The program takes the descriptor only when it is a file that nothing was written to, at its start, and closes it in every program that it starts (step 64.2): a test that runs its own program again has a child without the channel, and what a child does is no evidence of the test;<!--VR-2874--> a pipe or another file that a program finds at its descriptor 3 is not the channel, and is left alone.<!--VR-2875-->
- **How errors are observed (step 61.2).** A program with evidence has two probes of errors that no other program has.<!--VR-2876--> A `fail` statement, after it made its error, writes `fail ID TAG SITE STEP...`: the tag (the import path, the function and the name, with `:` between them), the statement (its file as a trace names it, `:` and its line) and the whole route that the error was made under, from the outermost step, which in a test starts at the harness (`main:main`, `testing:Main` and the others) and in a thread at the place of `Start`, before any reader trims it (§8.5); a reduced error (§9.4) has `reduced` in place of the steps.<!--VR-2877--> Every way out of a function that can fail and has a step (`return`, `fail`, `try`, the end of the body), after its deferred calls and while its step is on the route, hands the error that it returns to the runtime, which writes `exit ID TAG SITE STEP...` when the error was made below the function: when the steps of the error start with the steps of the route up to the function.<!--VR-2878--> The steps of the record are those from the function to the tag, the route that ran from that root.<!--VR-2879--> When there are more than 64 of them the record says `+K/N` in their place (step 64.2): the last `K` of the `N` steps of the record `fail` with the same tag and statement and `N` steps, the last one before it.<!--VR-2880--> An error of a recursion leaves every call of it, and with all the steps in every record a stream grows with the square of the depth: 1 GB for the tests of `text/template`, 2.6 MB with this. The records of one error that stand together, its `fail`, each `exit` and each `check` that found its route, are in the stream once for each run (step 64.4): a run that makes an error again with the same records, as a loop over a thousand inputs does, writes nothing for the second one, as a whole and never in part, so one that leaves one function more is written.<!--VR-2881--> Records left out so are no `dropped` ones: the evidence is whole.<!--VR-2882--> An error that only passes through a function, as one that a helper was given and passes on, was not made below it and has no record there;<!--VR-2883--> a copy (`err.Clone()`) and an error moved from variable to variable carry the steps of their origin, so nothing is kept by the address of an error and a block that is used again is no other error.<!--VR-2884--> A reduced error has `exit ID TAG SITE reduced`, since it has no route, and one that `errors.FromJson` made `exit ID TAG - imported`: it ran nowhere in this program.<!--VR-2885--> A step is the import path, `:` and the name of the function as a route has it, and for a step of `branch` `@` and its name;<!--VR-2886--> `:` and `@` are escaped in each part as the other bytes are.<!--VR-2887--> Nothing of the metadata is copied.<!--VR-2888-->
- **How outcomes are observed (step 61.3).** When a grow statement has added its leaf to the tree of the context, `destiny` writes `grow ID TAG SITE LEAF STEP...`: the tag, the statement, the leaf (`#` and its address in hexadecimal, which names it while it lives; the record of a leaf is the last one with its address) and its path, the steps from the one that set the fate (§10.3) as the leaf has them.<!--VR-2889--> A grow statement without a tree does nothing, its metadata included, and has no record;<!--VR-2890--> the root of a route that lies above the step that set the fate is not on the path, and a leaf is no evidence for it.<!--VR-2891--> A filter (`Tagged`, `Only`, `Where`, `First` and the others) writes `copy ID LEAF FROM` for each leaf that it copies, which is known as the leaf that it copies and is no new outcome, also once the tree of that leaf is freed;<!--VR-2892--> a tree read back from a dump writes `loaded ID LEAF` for each of its leaves, which ran in no program here.<!--VR-2893--> A leaf grown in a thread, or in a resumed place, has the path that the leaf has, and the record goes to the run that the place or the thread works for.<!--VR-2894--> `runtime.EvidenceBuild` (until this step the private `evidenceBuild`) is answered by the compiler as a constant, so that a probe written `if runtime.EvidenceBuild() { ... }` is not in a program without evidence at all;<!--VR-2895--> the dumps and the requests of the program to its allocators are the same with evidence and without.<!--VR-2896-->
- **How checks are observed (step 61.4).** A check is what a test file asks of a route: `err.HasRoute(r)`, a route case of a switch on an error (§9.5), and the questions of `destiny` that name a route, `Tree.HasRoute`, `Tree.Find`, `Tree.Only`, `Tree.Ends` (and `EndsIn`) and `Leaf.HasRoute`.<!--VR-2897--> In a program with evidence, a check that finds its route and is written in a file `_test.vare`, or in a file that imports `testing` (step 64.4: helpers of the tests of several packages, such as `internal/testroutes` of the library, stand in a package of their own), writes `check ID AT QUERY error TAG STEP...` for an error: the place of the check (`file:line:col`, the file as a trace names it), the route that it asked for as it was given, the tag of the error and the steps that the function that checks sees of its route (§8.5), which are what the check could see; and `check ID AT QUERY leaf LEAF` for each leaf that a question found, one record each when one question finds several.<!--VR-2898--> A check that does not find its route has no record, nor has a tag case, which says nothing of how the error came, nor a check in any other file: what a package does with its own errors and trees is handling, not a test, and a helper of the tests checks for the test that runs it, with its own place.<!--VR-2899--> The record says what was asked and what was found: a reader credits the steps that the query names, the whole chain for `Create->Save.DiskFull` and only the end for `Save.DiskFull` or a bare tag.<!--VR-2900--> The compiler writes the places into one table of the program and passes the address of the place: to the runtime after an error check that found its route, and to a question of `destiny` in the word of the context that a function with `//vare:caller` is given (§4.5), which the question takes with `runtime.EvidenceQuery` and which the compiler empties when the call returns, so that no question asked later in other code finds it.<!--VR-2901--> A program without evidence has none of this.<!--VR-2902--> The marks of the ledger (§15) are those of a program without evidence: the questions of a tree look at every line when they have a place, as they do while a ledger is open, and mark the same.<!--VR-2903-->
- **How the evidence is merged (step 61.5).** `tools/routes/internal/evidence` reads a stream (`Parse`) and refuses one of another version, one whose header is not `build`, `source` and `package`, and one whose lines break their order: a run that starts with the next id under a parent that has not ended, ends once, and has records only while it runs;<!--VR-2904 front--> nothing after `done`.<!--VR-2905 front--> A stream without `done` was cut, and its last line without an end of line is left out.<!--VR-2906 front--> A merge (`NewMerge`) is given the inventory, the line `build` of the build and the SHA-256 of each selected package (`SourceHash`, the bytes of the line `source`), and refuses a stream of another build, of a package that is not selected and of other files: evidence of another program is a command failure.<!--VR-2907 front--> A run credits only when it passed and every run above it passed;<!--VR-2908 front--> a test is named by the import path of its package, a dot and its name, a case by its test, `/` and its name, with `#` and its occurrence in two digits when an earlier run under the same parent had its name.<!--VR-2909 front--> An error tag is executed by `fail`, an error route by `exit`, with the function that the error left as its root;<!--VR-2910 front--> an outcome tag by `grow`, and an outcome route by the path of a leaf from any of its steps to the tag, so a leaf executes the routes of each of its roots, none of them in a test file.<!--VR-2911 front--> A check of an error asserts the tag by the rule of the ledger (§15: a view of one step, or a query with an arrow), and the routes from each step that the query names whole: the query is the end of the route as written, up to the tag, and the step starts in it (a query that starts inside the name of a step names the steps after it);<!--VR-2912 front--> and only what the same run executed.<!--VR-2913 front--> A check of a leaf asserts what the leaf executed, the tag when the query ends with `.` and its name and names more than it;<!--VR-2914 front--> a copy is the leaf that it copies, and a leaf read back asserts nothing.<!--VR-2915 front--> The tests of an item are sorted by their names and its checks by their tests and places, so the order of the streams and of a repeated record changes nothing.<!--VR-2916 front--> The evidence of the runs that credit nothing is `Labelled` with its status (`fail`, `parent`, `unended`, `late`); a path that ran from a root of the inventory, or a tag of a selected package, that the inventory does not have is `Unmatched` (`not-in-inventory`), and so is an error that left a function without its route (`reduced`, by its tag); a path from a root that is not one of the inventory (a test function, a package that is not selected) is outside what is counted.<!--VR-2917 front--> A stream that was cut, records that the limit dropped, a filter, records that came late or outside every run, and a package whose stream is missing (`Missing`) are `Problems`: the evidence is not whole, and every row is `partial`.<!--VR-2918 front--> `model.Inventory` counts the rows overall (`Count`), by package (`CountIn`) and by function (`CountOf`), by the owner of each item, from sets: an asserted item is counted only when it is executed.<!--VR-2919 front-->

### 28.4 Command and reports (M62)

```text
varemara routes ./...
varemara routes -errors ./...
varemara routes -outcomes ./...
varemara routes -missing ./...
varemara routes -unasserted ./...
varemara routes -func UserService.CreateUser ./service
varemara routes -html routes.html -json routes.json ./...
varemara routes -min-errors 90 -min-outcomes 95 ./...
varemara routes -baseline previous.json -fail-on-regression ./...
```

The command runs the selected tests once per package, sharing the evidence between all requested renderers.<!--VR-2920 front--> Follow the build's backend and target selection.<!--VR-2921 front--> Support `-backend native|c`, `-cc`, `-sanitize`, `-sanitize-threads` and `-tags` with §16.1 compatibility rules.<!--VR-2922 front--> `-run` selects tests as in §15 and labels the report filtered.<!--VR-2923 front--> Keep diagnostics and test output separate from machine output.<!--VR-2924 front--> Every format has the same routes, counts and limitations.<!--VR-2925 front-->

**The text.** One line for each route, with its status (`checked`, `ran`, `not run`: §28.9), its route and a place `file:line:column`, as a diagnostic of the compiler has it, so that an editor or a terminal can open it.<!--VR-2926 front--> The routes stand below the tests that ran them, and one that no test ran below the first test that can reach it.<!--VR-2927 front-->

```text
TestOpen (store/store_test.vare:12:6)
  checked   Open->readHeader.BadFormat  store/header.vare:31:3
  ran       Open->readHeader.TooShort   store/header.vare:24:3   not checked
  not run   Open->os.Open.NotFound      store/store.vare:18:12

TestSave (store/store_test.vare:40:6)
  checked   Save->encode.TooLarge  store/encode.vare:55:3
  checked   Save=>Saved            store/store.vare:47:2   event
  not run   Save->File.Write.*     store/store.vare:44:9   depends on what is passed in

No test reaches these functions:
  Repair  Corrupt, NotFound  store/repair.vare:9:6
  Delete  NotFound           store/store.vare:71:6

6 routes: 3 checked, 1 ran but not checked, 2 not run. 2 functions not reached.
  errors:    5 routes: 2 checked, 1 ran but not checked, 2 not run
  outcomes:  1 route: 1 checked, 0 ran but not checked, 0 not run
```

- `-errors` and `-outcomes` show the routes of their kinds;<!--VR-2928 front--> both together show both.<!--VR-2929 front--> `-missing` shows the routes that are not checked, and `-unasserted` only those of them that ran;<!--VR-2930 front--> with both the narrower is taken.<!--VR-2931 front--> `-func Name` (a function or `Type.Method`, as a route names it) shows the routes that go through one function, with the places of their calls, the tests that ran them and the checks that named them.<!--VR-2932 front--> A name that several packages have is refused before the tests run, with the candidates, and so is one that is on no route and declares no tag.<!--VR-2933 front--> These flags choose what is shown.<!--VR-2934 front--> They never change the counts, the list of the functions that no test reaches, or what a threshold looks at.<!--VR-2935 front-->
- **The place of a route (step 63.8)** is that of its `fail` or `grow`, or of the open call.<!--VR-2936 front--> A route that ends in a package that is not selected has the last call in a selected package.<!--VR-2937 front--> The file of a place is written from the directory of the call, with `/` between the names, for the packages of a module that holds that directory or lies below it: `../stock/stock.vare` from `shop`.<!--VR-2938 front--> Those of another module, and those of the library that the compiler carries, have the import path of their package in front, since a path out of the module would say where it lies on the machine.<!--VR-2939 front--> The library measured in its own module has files like another module.<!--VR-2940 front-->
- **How the text is written (step 63.8).** The starts are sorted by package, file and line, the functions `main` behind the tests.<!--VR-2941 front--> Below a start come the checked routes, those that ran, then the others, each by the import path and the name of their entries, errors first, then by key.<!--VR-2942 front--> An outcome has `=>` before its name in the text and in the page alone;<!--VR-2943 front--> a route literal of a program stays as §8.1 has it.<!--VR-2944 front--> What tests ran through an open call is below it, indented.<!--VR-2945 front--> A route of `main` that no test ran says which end of it a test checked or ran.<!--VR-2946 front--> Behind the routes come the functions that no test reaches, what a search could not see (a recursion hides no route and is in the JSON alone), what ran and has no route in the inventory, why the evidence is not whole, the tests that failed, and the counts.<!--VR-2947 front--> The columns are those of the routes of one test;<!--VR-2948 front--> a route too long for its column moves its own line alone.<!--VR-2949 front--> Two routes that print alike, of functions with one name in two packages, differ by their places.<!--VR-2950 front-->
- **A package of the library (step 63.5).** The loader names the directory of a package of the standard library by its path inside the library;<!--VR-2951 front--> the tool joins it with the directory of the module `std` before it looks for tests.<!--VR-2952 front--> A directory that cannot be read ends the command with the exit code 2.<!--VR-2953 front--> Before, the error was taken for a package without tests, and every package of the library had a report in which nothing ran.
- **How the command runs (step 62.1).** `varemara routes` is the tool `tools/routes`, which the compiler carries and runs as it runs `vet` (§25), with `VAREMARA`, the path of the compiler that started it.<!--VR-2954 front--> It loads the selected packages once, as `vet` does (`dir`, `dir/...`, `...`;<!--VR-2955 front--> the current directory without a pattern), finds their items with the bound of `-limit N` (a positive number, 10000 by default), and works out the hash of the sources of each (§28.3).<!--VR-2956 front--> Then it runs the tests of each selected package that has a test file once, one package after the other, with `varemara test -evidence` and the flags `-backend native|c`, `-cc`, `-sanitize`, `-sanitize-threads` and `-run` of the call, and merges the streams (step 61.5) with the line `build` of the first.<!--VR-2957 front--> Everything that the tests print, their failures, the ledger's and the lock's included, goes to the standard error output, with the diagnostics of the tool;<!--VR-2958 front--> the standard output has the report alone.<!--VR-2959 front--> The exit code is 0 when every test passed, 1 when a test, the ledger or the lock failed, with the report written all the same, and 2 when nothing can be counted: a mistake of the call or of the program, tests that did not build (a package with test files that wrote no stream), or a stream that cannot be read or is of another program.<!--VR-2960 front-->

### 28.5 Portable artifacts (M62)

- `-json FILE` writes UTF-8 JSON with `schemaVersion: 1`.<!--VR-2961 front--> `-json -` reserves stdout for that JSON alone.<!--VR-2962 front--> The document contains build identity (compiler, target, backend, instrumentation options, source digest and revision when available), selected packages, roots, test filter, analysis limits, completion and test status, the counts, routes, open calls, calls of what is passed in, functions that no test reaches, tags, unmatched observations, limitations and policy results.<!--VR-2963 front--> Every route has a structural key, its text, kind, status, entry, tag, ordered steps, place, calls and both lists of tests with their places.<!--VR-2964 front--> A place has `file`, `line` and `column`, the file as in the text (§28.4) and `null` where that has an import path, and always the import path of its package and the name of the file in it.<!--VR-2965 front--> Preserve integer counts.<!--VR-2966 front--> Emit empty arrays consistently.<!--VR-2967 front--> No absolute host paths, error messages from the tested program, user metadata, tree payloads, timestamps or raw addresses.<!--VR-2968 front--> Document the schema with a complete fixture.<!--VR-2969 front--> Identical inputs and evidence give byte-identical JSON.<!--VR-2970 front-->
- `-html FILE` writes a self-contained, interactive report usable offline.<!--VR-2971 front--> Show the counts, status in text as well as color, filters by kind and status, the routes below their tests, route search, expandable test and place details, the functions that no test reaches, gaps, limitations, and comparison results.<!--VR-2972 front--> Support keyboard use, visible focus, and a readable summary without scripting.<!--VR-2973 front--> Escape all labels and embedded data.<!--VR-2974 front--> No external scripts, fonts, analytics or network calls.<!--VR-2975 front-->
- Text, JSON and HTML use one result model.<!--VR-2976 front--> Only explicitly named report files are written as user artifacts.<!--VR-2977 front--> Reject colliding destinations including the baseline.<!--VR-2978 front--> Write through a temporary file beside the destination, replace only after a successful write and report errors.<!--VR-2979 front--> Preserve useful artifacts on policy failure.<!--VR-2980 front-->
- **How the JSON is written (steps 62.3 and 63.8).** Schema 1 is `tools/routes/internal/report`, documented field by field in `docs/ROUTES.md` with a complete example that a test keeps true.<!--VR-2981 front--> The fields are in a fixed order; the routes are sorted by the import path and the name of their entry, their kind and their key, the checks by test and place, the calls by place; every list is an array, empty when it has nothing, and `policy` and `comparison` are `null` without the flags that ask for them.<!--VR-2982 front--> `routes` has the routes of the tests and of `main` (which say `main`), `openCalls` the open ones, each with what ran through it, `passedIn` the calls whose outcomes are up to what is passed in (§28.9), `unreached` the functions that no test reaches, and `tags` every declared tag with its status by the rules of §15, which no count has.<!--VR-2983 front--> The build is the version, the target, the backend and the options of the line `build` of the streams (null when no test ran), the digest of the sources (the SHA-256 of a line `path hash` for each selected package, in the order of the paths) and the revision (null: the tool does not ask a version control).<!--VR-2984 front--> A route keeps its arrows: the JSON is written without the escapes that HTML needs.<!--VR-2985 front--> `-json FILE` writes through a temporary file in the same directory, renamed over the file only when all of it is written;<!--VR-2986 front--> a write that fails is exit code 2 and leaves the file as it was.<!--VR-2987 front-->
- **Memory (step 63.8).** No report is built whole in memory, neither as a tree of values nor as text.<!--VR-2988 front--> The three formats are written from the inventory one route at a time, what was made for one route is given back before the next, and the inventory keeps each name once.<!--VR-2989 front--> `-baseline` reads a saved report the same way and keeps of each route its key, its text, its entry and its status.<!--VR-2990 front--> `internal/e2e.TestRoutesManyRoutes` measures a package of 100,000 routes whose process may have 600 MB of data: it takes 330 MB with the JSON, the page and a comparison, where the writer of step 62.3 took 3.1 GB for the JSON alone.
- **What a saved report is refused for (step 63.8).** `report.Read` refuses what is no JSON of this schema (a field that the schema does not have, one twice, one missing), another version, two routes of one key, a status that the tests and the checks of the route do not give, and counts that are not those of the routes and of the functions in it.<!--VR-2991 front-->
- **How the page is written (steps 62.4 and 63.8).** `-html FILE` writes one page (`tools/routes/internal/html`) with `html/template`, part by part, which escapes every value for its place: the text of an element, an attribute, and the data of the script, where the document of the JSON is embedded (`<script type="application/json" id="routes-data">`) and no text can end the script.<!--VR-2992 front--> The counts, the notices of incomplete data, the comparison, the thresholds, every route below its test, the functions that no test reaches, the limitations, what ran outside the inventory and the tests that failed are in the markup.<!--VR-2993 front--> A route stands there once, below the first test that ran it or can reach it.<!--VR-2994 front--> Tests and routes are `details` elements, which open from the keyboard and without a script, and a status is written in words as well as in color.<!--VR-2995 front--> The script of the page shows the search of the routes, the filters by kind and by status (which hide routes and never change a count, as a line under them says) and the keys `/` (to the search) and Escape (clears it).<!--VR-2996 front--> The style and the script are in the page, which asks for nothing outside its file.<!--VR-2997 front--> `-html -` is refused, and so are `-json` and `-html` that name one file, before the tests run, which run once for both.<!--VR-2998 front-->

### 28.6 Thresholds and regression detection (M63)

`-min-errors P` and `-min-outcomes P` require at least P percent **checked routes** of the respective kind across the selected scope.<!--VR-2999 front--> The whole is the routes of the tests, and one route more that did not run for each tag of the kind that a function declares which no test reaches (§28.9).<!--VR-3000 front--> The routes of `main` are not in it.<!--VR-3001 front--> Accept 0 through 100 inclusive with up to two fractional digits.<!--VR-3002 front--> Compare exact counts using checked arithmetic before display rounding.<!--VR-3003 front--> Equality passes.<!--VR-3004 front--> Report required and actual counts and list gaps.<!--VR-3005 front--> A complete empty category with a requested threshold is an error with no denominator.<!--VR-3006 front--> A partial, filtered, failed or unavailable measurement cannot satisfy a gate for the affected category.<!--VR-3007 front--> Without a gate show the limitation and retain the test status.<!--VR-3008 front-->

`-baseline FILE` compares a saved JSON report from a previous commit with the current run.<!--VR-3009 front--> It reads the file without modifying it or checking out another revision.<!--VR-3010 front--> Require compatible schema, identity rules, package patterns and root selection policy, target, backend, build options and limits.<!--VR-3011 front--> Differences in code revision and source line numbers are expected. Allow packages and functions to appear and disappear inside the same pattern.<!--VR-3012 front--> Label both revisions when available, otherwise give their digests.<!--VR-3013 front--> Reject corrupt or incompatible baselines with the field that differs.<!--VR-3014 front-->

Compare the counts of both kinds and the individual routes.<!--VR-3015 front--> Report the changes of the counts, routes newly run and newly checked, lost runs and lost checks, new routes that are not checked, removed routes and functions that no test reaches any more separately.<!--VR-3016 front--> Moving a line alone is unchanged.<!--VR-3017 front--> Renamed paths appear as removed and added.<!--VR-3018 front--> `-fail-on-regression` requires `-baseline` and complete comparable runs.<!--VR-3019 front--> Fail on a lost run or a lost check, on a function that a test reached before and none reaches now, or on a smaller exact share of checked routes or of routes that ran.<!--VR-3020 front--> Gains elsewhere cannot hide a lost check.<!--VR-3021 front-->

Exit 0 for successful tests with requested policies satisfied.<!--VR-3022 front--> Exit 1 for test, ledger, lock or policy failures, including incomplete gated runs.<!--VR-3023 front--> Exit 2 for invalid usage, incompatible data, analysis or build errors, and report I/O failure.<!--VR-3024 front--> Give operational errors precedence.<!--VR-3025 front--> Never replace a failed test's result with success because a report was written.<!--VR-3026 front-->

- **How the thresholds are applied (step 63.1).** `tools/routes/internal/policy` reads P as hundredths (digits, then at most two decimals, at most 100, the reading stopping as soon as the whole part is above 100 so that no number of digits overflows; a sign, a space, an exponent or a point without digits is refused) and decides with `checked × 10000 ≥ P × total` in 128 bits (`math/bits.Mul64`); how many checked routes more are needed is the ceiling of `P × total / 10000` less `checked`.<!--VR-3027 front--> The counts are those of the selection, whatever the details show.<!--VR-3028 front--> The reasons that make a measurement of a kind not whole are the filter of `-run`, tests that failed (the ledger and the lock among them), each problem of the streams (`truncated`, `dropped` and the others), and a search of that kind that is partial or unavailable;<!--VR-3029 front--> with one of them the threshold is `incomplete`.<!--VR-3030 front--> A threshold of a kind whose complete search found no route and no tag that no test reaches is refused before the tests run, with the exit code 2.<!--VR-3031 front--> The text ends with a line for each threshold and, under one that did not pass, the routes of its kind that are not checked and the tags that no test reaches; the JSON has `policy.gates` with all of them, a route by its key and a tag as `unreached path.Function : Tag`; the page has a section for it, open where a threshold did not pass.<!--VR-3032 front--> The exit code is 1 for a threshold that failed or is incomplete, after every report is written;<!--VR-3033 front--> the mistakes that are 2 come first.<!--VR-3034 front-->
- **How a saved report is compared (step 63.2).** `-baseline FILE` reads a JSON of schema 1 with the checked reader (`report.Read`) before the tests run, and refuses it with the exit code 2 and the first field that differs, with its values there and here: `selection.patterns` (the patterns of the call as given, sorted, which schema 1 now has), `selection.routeLimit`, `selection.testFilter`;<!--VR-3035 front--> after the tests, when both reports ran tests, `build.target`, `build.backend`, `build.options` (a report whose tests did not run has no build, and the comparison notes it).<!--VR-3036 front--> `-json` or `-html` that name the file are refused before the tests, and the file is never written.<!--VR-3037 front--> `tools/routes/internal/compare` pairs the routes by their keys and gives the counts before, the routes newly run, newly checked, run or checked before and not now, added (and those of them not checked) and removed, the functions that a test reached before and none reaches now, and notes of what makes either side not whole: evidence that is not whole, failed tests, no test, a count that is partial or unavailable.<!--VR-3038 front--> A test that was taken away takes its routes out of the inventory (step 63.8): a route that ran before and is gone is a lost run, and a lost check when it was checked, when its entry is still a function of the selection and no test enters it any more.<!--VR-3039 front--> When a test still enters the function, or the function is gone, the route is removed and nothing else: the code changed.<!--VR-3040 front--> The text writes the counts now with their changes and the lists with their routes; the JSON has `comparison`; the page a section, where a removed route is shown by the text that the saved report has for it.<!--VR-3041 front-->
- **How a regression fails (steps 63.3 and 63.8).** `-fail-on-regression` without `-baseline` is refused before the tests run.<!--VR-3042 front--> With it, `compare.Regressions` decides the errors and the outcomes apart: `failed` for a lost run or a lost check, a function with a tag of the kind that no test reaches any more, or a share that fell (`after × total before < before × total after`, in 128 bits, when neither total is 0; the total of §28.6); `incomplete`, which takes precedence and still lists the losses, when a stream of either run had a problem other than the filter, the tests were filtered, failed or did not run in either, or the counts of the kind are partial or unavailable in either; `passed` otherwise.<!--VR-3043 front--> A function that only passes errors on declares no tag and is in no list when its test is taken away: its routes leave the total, the share can rise, and the lost run is what fails.<!--VR-3044 front--> The text writes a line for each kind and, under one that did not pass, its losses; the JSON has `policy.regression` (an empty array when the policy has thresholds and no flag); the page has the results in the section of the thresholds with links to the routes that were lost.<!--VR-3045 front--> The exit code is 1 for a result that is not `passed`.<!--VR-3046 front--> `docs/ROUTES.md` has a workflow for CI.

### 28.7 Compatibility and evidence (M63)

Compare the same programs on native and C, with sanitizers as applicable. Preserve ordinary `test`, `cant`, `grows`, `destiny`, ledger, lock, profile and later statement coverage behaviour and formats.<!--VR-3047 front--> Measure runtime, peak storage, artifact size and uninstrumented overhead. Record tool outcomes under §25 for packages analysed, reports written and policy results, without recursively measuring the reporting tool.<!--VR-3048 front--> Explain the distinction between tag coverage, route coverage, assertion and general code coverage in both guides.

- **How the tool is recorded (step 62.5).** `varemara routes` grows `Analysed(items, tests)` for each selected package, when its evidence is merged, and `Written(format, stdout)` for each report written as JSON (`format` is `json`, `stdout` true for `-json -`) or as a page (`html`);<!--VR-3049 front--> the text on the standard output is a write of the library, as every write is.<!--VR-3050 front--> No value is a name of the program that is measured, and the leaves of the library (the files read and written, the programs started) carry what §17.5 lets them carry.<!--VR-3051 front--> The tool is not recorded twice: the command of `varemara test` that it starts has the environment of the tool without `VAREMARA_RECORD`, so neither the compiler nor the tests that are measured write into the file of the tool, nor record themselves as a tool;<!--VR-3052 front--> the tool's own functions are never items of the report, which counts only the selected packages.<!--VR-3053 front--> The examples `routes-errors` and `routes-events` each have a route that a test executes and does not assert and, beside the tests, the file with the assertion (`main_test.vare.after`); `internal/e2e.TestRoutesExamples` runs the command on copies of them outside the repository, with an empty cache, with both backends and the three formats, before and after the change, and reads the recording back with `varemara destiny`.
- **How the builds are compared, and what it costs (step 63.4).** `internal/e2e.TestRoutesMatrix` runs `varemara routes -json -` on `testdata/coverage/matrix` (a small package, a dense one of 51 error routes, a recursive one, a threaded one) with the native backend, gcc and clang, plain and with `-sanitize`, and under `-sanitize-threads`, and with `-limit 5`, which overflows the searches of the dense package: the documents are the same but for `build.backend` and `build.options`, and a second native run with the cache that the first one filled writes the same bytes. `TestEvidenceAbsent` reads the symbols of the native programs and the C that is written: an ordinary program has no symbol of the evidence, an ordinary program of tests has only the bookkeeping of the runtime (`EvidenceOpen`, `EvidenceStart`, `EvidenceEnd`, which do nothing without a channel) and none of the probes, and with `-evidence` it has them. `TestRoutesDiagnostics` compares what the tests print under `varemara routes` with what they print under `varemara test`: the ledger, the lock, a failing test and a leak; and a profile is written with evidence as without. `scripts/bench-routes.sh` measures the costs (`docs/BENCHMARKS.md`, "What route coverage costs"). An error that a thread passes back through `Join` and a run that repeats a recursive function are outside the inventory by its rules, and `docs/ROUTES.md` lists them with the other cases that it does not see. The coverage of statements (step 27.8) does not exist yet; its coexistence with the evidence is to be checked when it does.<!--no rule-->

### 28.8 Standard library audit and repairs (O53, M64)

The final milestone of this work updates the standard library itself. Inventory all packages under `std/...`, including runtime, allocator, testing, reflection, error and event infrastructure, packages with no tests, and source selected only on particular targets. Keep a per-package record of applicability, commands, results, findings, changes and before/after evidence for the same configuration. Run the final matrix from one revision. A stale report, a timeout or a skipped package is never a pass.

1. **Memory and threads.** Exercise ordinary native and C tests, guarded history, gcc and clang address and undefined-behaviour sanitizers, then the thread sanitizer separately on packages that use threads. Include the scoped allocator probes, allocation-failure cases, error propagation, early exits and delayed cleanup of §27. Keep intentional invalid accesses isolated. Repair leaks, invalid frees, use after free, allocator mismatches, races and other confirmed defects in the responsible layer.<!--no rule-->
2. **Ownership.** Run default `vet` and the explicit `missingownership,ownership` audit. Review every eligible input and result, including private helpers. Add accurate clauses and update the documentation of ownership, views, allocator choice and release responsibility. Exercise annotated calls across packages. If lifetime depends on a condition or refers to storage the contract language cannot describe, record the exact limitation and add a focused lifetime test. Never invent an owner to silence a finding.<!--no rule-->
3. **Errors and events.** Keep the tag ledger and locks enabled. Review all four rows and both kinds of gaps per package and function. Add deterministic tests for each feasible missing error and outcome route, including alternate callers of the same tag. Assert the exact route and check the intended behaviour. Review every incomplete search, untested package, unresolved path and backend disagreement. Use targeted roots or larger bounded searches to investigate, retaining the original full-scope report. Record demonstrably infeasible or platform-specific paths separately with reasons and supporting evidence. Never remove them from raw totals to reach a percentage.<!--no rule-->
4. **Acceptance.** Rerun after repairs. Require passing applicable tests and ledgers, no outstanding confirmed memory, ownership or race defects, no unexplained audit gaps, and assertions for every demonstrated feasible path. Record incomplete or unavailable checks as such and keep unresolved defects open. Report exact counts, residual limitations and unverified targets. Preserve the final JSON and HTML for later comparisons. The result is evidence for these builds, inputs and paths. It is no guarantee about all future executions.<!--no rule-->

### 28.9 What the owner changed: `varemara routes` (O54, O55, P74, steps 63.5 to 63.10)

The first measurement of a package of the library (`archive/zip`, 2026-12-20) showed what §28.1 counts in a real package: more than 400,000 routes, with the search of most functions stopped at its limit, a report of more than a gigabyte, and more than 8 GB of memory. Most of the routes were no way that a program goes. A call of `Read` through `io.Reader` was followed into every type that has the method, and again at the next such call inside that type, so the wrappers of the library stood inside each other in every order. Every function was also a root of its own, so that one way counted once for each function on it.

The owner decided on 2026-12-20 what follows. Where it differs from §28.1 to §28.8 and §25.10, this section holds. The step that builds a part moves its rule there and leaves here one line that says where it is now. `varemara coverage` was never published, so no name or format of it is kept.

**The name** is in §25.10 and §28.4 since step 63.5. The words of a report are **checked** (a test ran the route and named it in a check that succeeded: "asserted" in §28.3), **ran** (a test ran it and no test checked it: "executed, unasserted") and **not run**, since step 63.8 in the reports and in the fields of the JSON.<!--VR-3054 front--> The flags keep the names of §28.4.<!--VR-3055 front-->

**Where a route starts.** A route is what a run can do, and a run starts at a test or at `main`.<!--VR-3056 front-->

- The roots are the test functions of the selected packages, and the function `main` of a selected package `main`.<!--VR-3057 front--> No other function is a root.<!--VR-3058 front-->
- The functions of test files are walked and are no steps.<!--VR-3059 front--> A route is written from its **entry**, the first function of a selected package that is not in a test file: `TestOpen` that calls `Open` through a helper gives `Open->readHeader.BadFormat`.<!--VR-3060 front--> A test that enters no selected package gives no route.<!--VR-3061 front-->
- The identity of a route is its kind, its steps from the entry and its terminal declaration and tag.<!--VR-3062 front--> Two tests that reach it are one route.<!--VR-3063 front--> Its status is the best that any test gave it.<!--VR-3064 front--> The report writes it below each test that ran it, and a route that no test ran once, below the first test, by file and line, that can reach it.<!--VR-3065 front-->
- A route from `main` is listed apart, below `main`.<!--VR-3066 front--> A test that calls a function below `main` directly counts from that function down, for the route of that entry.<!--VR-3067 front--> The route from `main` is then shown as not run, with the entry from which the rest of it was checked or ran.<!--VR-3068 front--> Only a run through `main` gives the route of `main` itself a status.<!--VR-3069 front-->

- **How the routes are found and matched (step 63.7).** `load.Config.LoadTest` loads the program of the tests of a package (its test files, and its outer test package as a package of its own), one program for each package, since the test files of two packages of one program may import each other.<!--VR-3070 front--> `routes.Graph.Edges` gives the functions that a function calls for certain and says for each whether its error goes on (`try`, `return`) or is handled.<!--VR-3071 front--> From each test, `tools/routes/internal/inventory` follows these calls: for outcomes the entry is the first function of a selected package;<!--VR-3072 front--> for errors it is also every function whose error is handled above it, because the route of that error ends there (`Price` handles the error of `rate`: the route is `rate.Free`, as §28.3 has it for a caught error).<!--VR-3073 front--> An error that `main` handles is written from `main`.<!--VR-3074 front--> The routes of an entry are walked once for each program.<!--VR-3075 front--> A function that a test entered through a call that does not say its function (a table of functions declared outside the test) is an entry too when the evidence shows it, and its routes are then walked like the others.<!--VR-3076 front--> Such a function that neither failed nor had an outcome leaves no evidence, so it stays in the list below.<!--VR-3077 front-->
- **Evidence from an entry (step 63.7).** An error that leaves several functions is one route, the longest: a function that passes the error on is no route of the function below it.<!--VR-3078 front--> A check asserts a route when it names every step from the entry;<!--VR-3079 front--> the end of a route asserts the tag by the rules of §15 and no route.<!--VR-3080 front--> A function of a test file that the code of a package calls is left out of the route, and a tag that it declares is written as that of a function with no step (§28.1).<!--VR-3081 front--> A worker's error that another function took over through `Join` is the route of the worker, when the inventory has none from the function that took it.<!--VR-3082 front--> A run that goes through a function twice, and one from an entry whose search stopped, is never taken for a shorter route that its end looks like: it ran and is not counted (step 63.8).<!--VR-3083 front-->

**What no test reaches.** A function of a selected package that declares an error tag or an outcome tag, and that no test can reach by the walk below and no test ran, would be on no route and vanish.<!--VR-3084 front--> The report has a separate list of these functions, with the tags that each declares and its place.<!--VR-3085 front--> The list is never left out because of a filter, and its length is in the summary.<!--VR-3086 front-->

**Where a route ends.** A walk goes on only where the source says what is called.<!--VR-3087 front-->

- A call by its name, and a function literal called or passed where it is written, are followed as before.<!--VR-3088 front-->
- A call of a method of an interface, or of a function value, is followed when exactly one function of the program of the tests can stand behind it.<!--VR-3089 front--> With two or more it is **open**: the route ends there, with the method of the interface or the type of the function value as its last step and `*` in the place of the tag: `NewReader->readFull->Reader.Read.*`.<!--VR-3090 front--> It says that what the caller passed can fail there.<!--VR-3091 front--> A call of a function value is followed too when the declaration that it stands in names functions of that type (`f := func() { ... }; f()`): those are what it can run.<!--VR-3092 front--> An open call in a resume block is one of the functions of the same package that keep a place, as `thread.Start` keeps the one that its thread resumes.<!--VR-3093 front--> A block of another package could resume any place and gives no route.<!--VR-3094 front--> One call gives one open route, whatever the number of the functions behind it, and none when none of them can fail.<!--VR-3095 front-->
- What a test ran through an open call is known.<!--VR-3096 front--> The route that ran is written below the open route, with the functions that it went through and its own status, and the open route has the best status of these.<!--VR-3097 front--> They are evidence and not possibilities, so they are not counted: passing another reader in a test does not change the number of the routes.<!--VR-3098 front-->
- **The outcomes of what is passed in are not listed (O55, step 63.10).** An open call has no route for the outcomes that the functions behind it could have: the function that makes the call does not know them, and a test that has none there missed nothing.<!--VR-3099 front--> The report says so once and names the functions of the selected packages, without those of test files, that make such a call, with what they call and its place (`passedIn` in the JSON;<!--VR-3100 front--> the text names the first ten).<!--VR-3101 front--> Which outcomes to see there is up to whoever writes the tests.<!--VR-3102 front--> An outcome that a test did run through an open call is shown, with its tests and checks, below the open route `Save->Writer.Write=>*`, which is in the report for that reason alone.<!--VR-3103 front--> No count, no threshold, no regression and no comparison has either of them.<!--VR-3104 front--> An error behind an open call stays an open route: a caller has to expect it, and a test can make it happen.<!--VR-3105 front-->
- Recursion, unresolved calls, `branch`, threads, saved places and functions without a step stay as §28.1 and §28.2 say.<!--VR-3106 front--> `-limit N` stays as a bound and not as a way to make a report small.<!--VR-3107 front-->
- `cant -routes` and `grows -routes` are published and keep what they print (§16.1).<!--VR-3108 front-->

**What is counted.** The summary has, for errors and for outcomes apart, how many routes are checked, ran and not run, and how many functions no test reaches.<!--VR-3109 front--> The routes of `main` have counts of their own.<!--VR-3110 front--> The tags (§28.1) are of declarations and stay in `-json`.<!--VR-3111 front--> The thresholds and the regressions are in §28.6 since step 63.8: each tag of a function that no test reaches counts there as one route that did not run, so that taking away the test of such a function does not raise the share.<!--VR-3112 front-->

**The text** is in §28.4, **the JSON** and **the memory** in §28.5 since step 63.8. A measurement of a package of the library belongs to the tests of the step, with a limit on the memory of the process.
