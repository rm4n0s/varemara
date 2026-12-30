# The safety manual

For somebody who builds software with Varemara for a product whose faults can hurt people, and who has to say why the compiler may be used for it. It says what the compiler gives for that work, what it does not give, and what is left for you to do. Read [`KNOWN-ISSUES.md`](KNOWN-ISSUES.md) with it.

**What this is not.** Nothing here makes the compiler qualified or certified (SPEC §22.1). The ones who use a tool qualify it, for their use of it, and their assessor judges that. The project has no certificate, no assessor has looked at this evidence, and no sentence of this manual says that a program is right. It says what was checked, by which test or tool, and what nothing checks.

## 1. What the compiler is for

`varemara build` makes an executable or an object file from the source of a program, natively for `linux/amd64`, `freestanding/amd64`, `linux/arm64` and `linux/riscv64`, and through a C compiler (gcc or clang) for the same four and for WebAssembly (`wasip1/wasm32`, `js/wasm32`). Android uses NDK Clang for `android/arm64` and `android/amd64`. The language is [`SPEC.md`](../SPEC.md); what a program does is defined there (§7.1) and not by what a backend happens to do.

It is not for:

- **times.** The compiler says nothing about how long a function, a loop or a program takes (SPEC §22.9);
- **finding the mistakes of your program.** It checks types, indexes, divisions and what §11.5 lists. It does not find a use of memory after it was freed, two threads that use the same memory without a lock, a loop that does not end, or a wrong algorithm;
- **other systems and processors** than those that `varemara version -v` lists. The evidence was made on Linux on x86-64; programs for `linux/arm64` and `linux/riscv64` ran in an emulator, and those for WebAssembly in node; the native backend has no checked mode for these two processors (`-checked` builds such a program through C). The Android alpha still needs qualification on the intended device.

## 2. The flags that the evidence is for

Evidence that was made with one set of flags says nothing of another set. Use these, and run the evidence (section 6) with the ones that you use.

| Flag | What it does | Described in |
|---|---|---|
| `-checked` | the backend writes one documented shape of code for each operation and makes no change for speed; the validator `varecheck` then compares what was written with the lowered form, and no program is written when it does not show all of it | SPEC §22.4, §22.5 |
| `-profile safety`, or the line `profile safety` in `vare.mod` | the rules SP-1 to SP-11 for the program and everything that goes into it, the library and the runtime too: memory and threads of the system only at the start, no recursion, no dropped error, a panic handler, a check of every pointer | SPEC §22.8 |
| `-strict-c` | through C: C11 that keeps the rules SC-1 to SC-12; `-checked` through C has it by itself | SPEC §22.11 |
| `-target` | `linux/amd64` or `freestanding/amd64` | SPEC §13, §23 |
| `-stack-limit <bytes>`, `varemara stack` | the most stack that each entry can use, and a limit for it | SPEC §22.9 |
| `-manifest <file>` | every input, tool and output of the build with its hash | SPEC §22.12 |

A build for a product is therefore something like

```
varemara build -checked -profile safety -target freestanding/amd64 -stack-limit 4096 -manifest brake.json -v -o brake ./cmd/brake
```

**Do not use for it:** `-no-bounds-check`, which takes the checks out (the profile refuses it), `-cpu` and `-debug`, which `-checked` refuses, and a compiler that `scripts/build.sh` did not build, which `varemara version -v` tells by `commit: unknown`.

## 3. What is checked, and what is not shown

Each row names the document that has the numbers, the commands and the limits. What is in the last column is not checked by anything here: it is yours (section 5).

| What | Checked by | Document | Not shown |
|---|---|---|---|
| The rules of the specification have tests | `scripts/trace.sh` | [`TRACE.md`](TRACE.md), [`open.tsv`](open.tsv) | the rules that `open.tsv` lists; that the specification says what you mean |
| The tests reach the code of the compiler and of the library | `scripts/coverage.sh`, `scripts/coverage-std.sh` | [`coverage-floor.tsv`](coverage-floor.tsv) | that a line which ran did the right thing |
| The tests reach every decision and condition of the runtime, over each layer to the system | `scripts/coverage-runtime.sh` | [`uncovered.tsv`](uncovered.tsv) | the places that the list has, each with the reason |
| Your program keeps the rules SP-1 to SP-11 | the compiler, in every build with `-profile safety` | SPEC §22.8; the column "Safety profile" of [`std/README.md`](../../std/README.md) says which packages of the library a program can use | the numbers of `//vare:stack`, and what a package that a line `unsafe` names does |
| No entry of your program takes more stack than the limit | the compiler, in every build with `-stack-limit`; `varemara stack` shows the deepest calls | SPEC §22.9 | the frames of C and assembly, which are taken as written; through C the frames are those that the C compiler reports |
| Where the calls and the loops of your program are | the file of `-flow` | [`FLOW.md`](FLOW.md) | any time: a tool that knows the processor works that out |
| Your build does what its lowered form says, function by function | `varecheck`, in every build with `-checked` | [`VALIDATION.md`](VALIDATION.md) | that the lowered form means what the source means; assembly files and C files; what a C compiler and a linker do afterwards |
| The bytes of every instruction | the tests of `internal/native/amd64` and `internal/asm`, with binutils and LLVM | SPEC §22.6 | that the processor does what its manual says |
| The rules that rewrite operations (not used with `-checked`) | every value, or the solver `z3` | [`REWRITES.md`](REWRITES.md) | |
| Random programs do the same in eleven ways | `scripts/smith.sh`, `TestSmith` | SPEC §22.7 | a mistake that all the ways share |
| The tests notice changes of the backends | `scripts/mutants.sh` | [`MUTATION.md`](MUTATION.md) | the changes that are alive there |
| The C keeps SC-1 to SC-12 | `TestStrictC`, `scripts/strict-c.sh` | [`strict-c/`](strict-c/RULES.tsv) | that the C keeps any standard but C11; the exceptions of [`EXCEPTIONS.md`](strict-c/EXCEPTIONS.md) |
| The same inputs give the same bytes | `TestRepro` | SPEC §22.12 | |
| Two Go toolchains make compilers that write the same | `scripts/ddc.sh` | SPEC §22.13 | a fault that both toolchains have |
| The compiler under bad conditions says so and leaves no wrong program | `TestAnomalies` | SPEC §22.14 | `SIGKILL` and no memory: the final name has nothing new, a file with a temporary name may stay |

**How to read what a build says.** `checked: 212 functions, 38 tables of data, 1 entry: shown equal to the lowered form` is about that one build. `taken as written:` lists the files that nothing looked at. `linked by gcc: not checked` says that a C compiler made the last step.

## 4. Known issues

[`KNOWN-ISSUES.md`](KNOWN-ISSUES.md) has every known mistake that made a program do something else than the specification says, with the versions that had it. For each release that you use:

1. read the open entries, and those that were fixed in a later version than yours;
2. for each, write down whether your program has what it needs to show the mistake (the entry says what that is) and what you did about it;
3. do it again before a release of your product: the list grows.

## 5. What you do

- **Classify the tool.** What can a mistake of the compiler do to your product, and how would you notice it? The answers are about your product, and nothing here has them.
- **Test your program,** the executable that goes into the product and not only one that was built for tests. `varemara test -cover -covermode mcdc` says what the tests reached (SPEC §22.3).
- **Look at what was taken as written:** the assembly and C files of the program, those of the runtime that `-v` lists, the numbers of `//vare:stack`, and every package that a line `unsafe` of `vare.mod` names.
- **The C compiler, the assembler, the linker and the C library,** when the build goes through C or uses C: for them the evidence ends at the C file or at the object file. The native backend without C files needs none of them.
- **The processor and the system,** their errata, and the memory that the program gets.
- **What the language does not check** (section 1), with the tools for it: `-sanitize`, `-sanitize-threads` and `-mem-history` in the tests, `varemara vet`, a tool for times that reads the file of `-flow`.
- **Hold on to the tools.** Keep the compiler, `varecheck`, the manifest and the evidence of the version that built the product. `varemara manifest check <file>` builds again and says what differs. Check a download with `sha256sum -c SHA256SUMS`; [`RELEASING.md`](../RELEASING.md) says how the signature is checked, when a release has one.

## 6. Making the evidence on your machine

The evidence belongs to a version, to a machine and to its tools, so it is made again where the compiler is used:

```
git clone https://github.com/rm4n0s/varemara && cd varemara
git checkout v<version>
scripts/evidence.sh
```

It runs every check of section 3 and writes a directory `evidence/<version>-<commit>/` with what each printed, the versions of the tools, and `SUMMARY.md`: a row for each check that **passed**, **failed** or was **not done**, those that were not done first, each with the reason. A check that needs a tool which is not there is not done. It never counts as passed, and it is for you to say whether you need it. The same holds for a case that a test left out: the check passes with the others, and the first part of the summary names it. [`README.md`](README.md) describes each document and the command that makes it.

It takes hours, and with `-full`, which runs the long ones at their full length, days; `-quick` is for a look at whether everything runs: its result is no evidence.

## 7. Reporting a mistake

Write an issue at `https://github.com/rm4n0s/varemara/issues` with:

- what `varemara version -v` prints, and the version of the C compiler when the build goes through C;
- the smallest program that shows it, and the flags. `go run ./cmd/varereduce` makes a program small while a command still finds the mistake (SPEC §22.7);
- what it does and what the specification says, by section;
- whether the build was made with `-checked`, and what `varecheck` said. A wrong program that the validator showed is the most serious mistake that there can be.

A mistake that makes a wrong program gets an entry in `KNOWN-ISSUES.md` when it is known, before it is fixed.
