# Varemara: Implementation guide

This file breaks the milestones of `docs/SPEC.md` §18 into small steps. Each step is one unit of work for one coding agent session. Work goes strictly top to bottom. Every finished step is recorded in `docs/IMPLEMENTED.md`.

**The order is the order of this file, not of the numbers.** After M25 work through M53, M26, M37 to M41, M54 and M55, M42, M56 to M59, M43, M60 to M64, M44 and M45, M27 to M36, M46 to M49, M65, M50 to M52 and M66 to M87 (SPEC O41, O51, O52, O53, O54, O56–O58, O60–O61, O64, P72–P83). A step and a milestone kept the number that it had. The Milestone overview has the order and why.

**After M71 (SPEC O60, O61).** The owner cancelled v0.23.0 qualification. Do not retry or resume it. Complete M72–M73 and integrate the v0.24.0 alpha, then complete M74–M76 and integrate the v0.25.0 alpha. Use quick checks, focused tests and step proofs throughout. Defer full qualification until after the v0.30.0 alpha.

**Async coverage (SPEC O64, P82–P83).** M77–M87 are planned work. Start from the integrated M76 code including 73.7–73.8. Integrate and publish a public alpha for each product increment at M78, M80, M82, M84 and M87. Only then qualify the exact stable v0.30.0 candidate with a fresh full run under rule 14.

**Who this is for**: coding agents (and humans) implementing Varemara. You don't need to read the whole file; you need the Rules below and the one step you're doing.

---

## Rules

### Before you start a step

1. **Find your step.** Implement and review it in this session without parallel agents. Keep `docs/IMPLEMENTED.md` in step order. It's the first step in this file that has no entry in `docs/IMPLEMENTED.md`. Do only that step. Never work on two steps at once, and never skip ahead. "First" is by the place in this file: step 37.1 stands before step 27.1, and step 41.10 before step 41.9.
2. **Read, in this order:**
   1. `AGENTS.md`, all of it.
   2. The whole step in this file, and "Conventions of this guide" below.
   3. Every section of `docs/SPEC.md` listed under **Read**. Always read §21 (the layouts) when the step touches a backend, the lowered form or the package `runtime`.
   4. The files listed under **Port from**. They're under `reference/` (created by step 0.2). If `reference/` is missing, run `scripts/fetch-reference.sh`.
   5. The entries in `docs/IMPLEMENTED.md` of the steps this one builds on, for their deviations and follow-ups.
3. **Create the branch.**
   ```sh
   git switch <the branch of the step before, or main when that step is on main>
   git switch -c feat/step-<id>-<slug>     # e.g. feat/step-1.3-lexer
   ```

### While you work

4. **Do exactly the step's Tasks.** Don't do work that belongs to a later step, even if it looks easy. If a later step will need a hook, leave only a comment: `// TODO(step 7.2): ...`.
5. **Follow AGENTS.md.** In particular: `rm4n0s/errors` for every error of the compiler, used the way its `AI_GUIDE.md` says.
6. **Port, don't invent.** When `rm4n0s/errors`, `rm4n0s/destiny` or Go's standard library has the behaviour, port its rules and edge cases from `reference/`. Port the test cases listed under **Tests**. In `docs/IMPLEMENTED.md`, say how many test cases you ported.
7. **The spec decides.** When this file and `docs/SPEC.md` disagree, the spec is right: stop and tell the user. A name, a layout or a file format that a step fixes and the spec does not mention is binding for later steps; when a step says "record in SPEC", add it to the spec on the step's branch.
8. **Write the test programs first.** For a step that changes what a Varemara program does, first add the programs under `testdata/run` or `testdata/errors` (see Conventions) that show the new behaviour, see them fail, then write the code.
9. **Never stop for a question; write it down and go on** (the owner's rule of 2026-12-11, SPEC O25). Wherever this file or the spec says "stop and tell the user" or "ask", do this instead: add an entry to `docs/QUESTIONS.md` (the date, the step, the question, what you chose meanwhile and why, and what would have to change if the owner chooses otherwise), make the most reasonable choice, and continue. This holds when:
   - the step is ambiguous, or it needs a decision that neither the step nor the spec makes
   - the spec looks wrong or contradicts the two libraries or Go (follow the libraries or Go, and record the difference in the spec)
   - a tool is missing or something needs `sudo` (write the exact install command in the entry, make the tests that need the tool skip with a message that names it, and do everything else; a tool that needs neither `sudo` nor a licence to accept and goes under the home directory may be installed, and the entry then says what was installed)
   - a new dependency of the compiler seems necessary (do without it)
   - a check still fails after a real attempt to fix it (say exactly which, in the entry and in `docs/IMPLEMENTED.md`, and go on to the next step only if later steps do not build on the broken part; otherwise keep fixing)
   - the step turns out to be too large for one session: split it into `<id>a`, `<id>b` in `docs/IMPLEMENTED.md`, finishing whole tasks

   Never weaken or delete a test, or mark something done that is not, to get past a problem. A test that cannot run on this machine is skipped with a message, never removed.

**Processes you start.** Every program you start for a test, a proof or a check is stopped when you are done with it: run it under `timeout -k`. Before you finish a step, check with `pgrep -a` that nothing you started is still running (no test program, no `qemu`).

### Finishing a step

10. **Validate the step.** Run `go run ./cmd/varemara dev validate -quick` from the repository root, plus the step's tests, regressions and proofs. This includes gofmt on repository Go files, `varemara fmt -l` on changed files in the [formatting check](VALIDATION.md), vet, lint, build and selected race tests. For language behaviour changes inspect `-affected -base <previous step> -plan`. Run the selection only if focused. If it expands to the full suite, run the relevant packages and fixtures directly. Record the scope and any deferred checks. Rule 14 governs the timing of all full checks, including those in individual steps and proofs. See `docs/VALIDATION.md` for commands, invalidation and recovery.
    In the full suite, from step 3.3 on, `go test` builds every program of `testdata/run` through the C backend with `gcc` and with `clang` (`-std=c11 -Wall -Wextra -Werror -fwrapv -fno-strict-aliasing`) and runs it plain and under `-fsanitize=address,undefined`, and from step 3.5 on also with the optimizer (`-release`). From step 13.6 on, it also builds each one with the native backend and compares the output and the exit code.
11. **Proof transcripts.** Only when the step has a **Proof** item:
    - Produce exactly the files it lists, in `docs/implemented-proofs/`, named `<id>-<name>.txt` (e.g. `3.4-hello.txt`), with `scripts/proof.sh` (from step 3.3; a step before that says how).
    - A proof is the command that was run, the Varemara source, what the backend wrote when the step is about that (the C, or the disassembly of the machine code) and the output of the program, as they really came out. Write the file by running the command, never by hand.
    - **Read every proof file** and check that it shows what **Proof** describes. If it doesn't, fix the code. The step isn't done.
    - Never edit a proof file, and never reuse an older one.
12. **Record the step.** On the step branch, add an entry to `docs/IMPLEMENTED.md`, using the format at the top of that file.
    - **A mistake that made a program do something else than the specification says,** or that refused a program which it allows, and that a published version has: the step or the fix that ends it adds its entry to `docs/qualification/KNOWN-ISSUES.md`, with the versions that had it and the test that finds it now (step 33.2). One that is found and not fixed gets an entry with `State: open` and a way to keep away from it.
13. **Commit on the step branch.** Use one commit per step, with the message `Step <id>: <imperative summary>`:
    ```sh
    git add -A && git commit -m "Step 1.3: Add the lexer"
    ```
14. **Integrate developed milestones as alphas. Reserve stable tags for fully validated commits.**
    - **Develop the milestone.** Complete rules 10–13 for each step. Run quick checks, focused regressions and step-specific proofs during development. Record the scope, skips and deferred work. Keep one-time instructions in the relevant step.
    - **Defer full validation.** Until all planned milestones are developed, do not start, retry or resume `-milestone`, `-release`, the whole race suite or equivalent full checks, including full coverage, evidence and randomized campaigns. This timing overrides individual step instructions. An explicit stop takes precedence even after the last milestone.
    - **Choose the alpha version.** Use the [milestone overview](#milestone-overview) as the base for a product milestone. Use a newer base if the planned one is already released or superseded. Before the final step checks, run `date -u +%Y%m%d%H%M%S` once for the suffix of `vX.Y.Z-alpha.YYYYMMDDHHMMSS` (SPEC O62). Choose a UTC second later than the last alpha on that base. Set the compiler, `varecheck`, their tests, the README and the release notes to the same version without the leading `v`. Keep the experimental status visible in the README. Use that exact version for the tag and all rebuilds. Internal milestones ship with their product milestone.
    - **Publish the branches.** Push each committed step or fix branch with `git push --no-follow-tags -u origin <branch>`. Verify its tip with `git ls-remote --heads origin`. Publishing a branch alone never changes `main` or tags.
    - **Integrate the alpha.** Once the milestone is developed and its required quick and focused checks pass, verify the checked tree matches the published tip and includes the current remote `main`. Reconcile divergence on a branch and repeat affected checks before integration. Fast-forward local `main` with `git merge --ff-only <verified tip>`. Never commit directly on `main`.
    - **Tag and verify.** Annotate each `step-<id>` on its own step commit and the alpha version on the milestone tip including fixes. State that full validation is pending. A step is finished when its tagged commit is on local `main`. Push `main` and only the new tags with explicit refs. Verify the branch and peeled tag commits with `git ls-remote origin`. Stop on conflicts and report them. Never move or delete tags. Keep remote branches. Continue from integrated `main` unless the owner instructed a stop.
    - **Recover failures.** Preserve evidence. Use `-failed` then `-resume` only for an eligible plan on the same inputs. Add a failing regression test for a defect, commit a separate `M<id> fix: <imperative summary>` and publish the fix branch after its step checks. Repeat invalidated checks. An interrupted or failed required check cannot count as a pass.
    - **Qualify the stable candidate.** Only after every planned milestone is developed and subject to owner instructions, prepare the unsuffixed version on a branch and verify its published tip. Account for the full release plan on that clean commit. Run `go run ./cmd/varemara dev validate -release -fresh` unless the change qualifies under [Qualifying a library change](VALIDATION.md#qualifying-a-library-change). For an isolated standard library change, rebuild and smoke-test the final candidate, rerun affected checks and reuse only independently verified, unchanged results. Run the full suite fresh for changes to the runtime, allocators, compiler or shared infrastructure, or when the impact cannot be bounded. Complete deferred checks and proofs, verify every shard and report reuse and omissions. Only after success may that exact commit be fast-forwarded into `main` and tagged with the plain annotated version. Never retroactively promote earlier alphas.
    - **Distribute binaries only after the repository becomes public.** While private, publish source tags only. Once public, attach compiler executables and checksums to GitHub Releases for new product versions following [the asset procedure](VALIDATION.md#github-release-assets). Publish every new alpha as a public prerelease and every qualified stable tag as a regular release (SPEC O63). Create the public release first and then upload the archives and checksums. Never create drafts or mark an alpha Latest. Never commit binaries or change repository visibility.
15. **Report to the user.** Give the step id, a two-line summary, the check results, the proof file paths, and the commit hash. Report branch publication, checks, integration, tags and binary availability separately. Unless the owner has instructed a stop, start the next step (AGENTS.md, "Working through the steps").

**Default "Done when".** A step without a **Done when** line is done when its Tasks are complete, its **Tests** are written or ported and passing, its **Proof** files are verified, and the standard checks pass.

### Conventions of this guide

**Words.** "The checker" is `internal/types`, "the lowering" `internal/lower`, "the C backend" `internal/cgen`, "the native backend" `internal/native`, "the builder" `internal/build`, "the runtime" the Varemara package `std/runtime`. "A diagnostic" is a mistake in a Varemara program (`file:line:col: message`); "an error" is something the compiler itself cannot do, made with `rm4n0s/errors`.

**Test programs that run** live in `testdata/run/<name>/`:
- `main.vare` (and more files or sub-packages when needed) is the program. Its first lines are a comment that says what it shows.
- `want.txt` is what it must write to standard output, byte for byte. `want.<system>.txt`, when present, gives the expected output for builds targeting that system.
- `want.exit` (optional) holds the exit code when it is not 0, and `want.stderr` (optional) lines that the standard error output must contain.
- `flags` (optional) holds extra flags for `varemara build`, one a line; `skip-native` (optional, with a reason inside) keeps the native backend from this program until the step named in it.
- `tsan` (optional, with a line of text inside) marks a program or a package of tests that starts threads: it is also built with `-sanitize-threads` and must run without a report of the thread sanitizer (step 9.6).
- A `skip-targets` line of the form `<system>+<variant>: <reason>` leaves out that build variant on the named system.
- `cpu` (optional) has features of the processor, as `-cpu` takes them: without one of them the test is skipped (step 24.5).
- `simd` (optional, with a line of text inside) marks a program with vectors: each of its builds through C (step 24.2) and the native one (step 24.7) are made once more with `-no-simd`; and on a processor with AVX2 it is built with `-cpu avx2` too, natively and with one C compiler.
- `skip-targets` (optional) has a line for each system or processor that the program is not for, with the reason: `windows: it names /dev/null`, `riscv64: its start is assembly for x86-64` (step 34.4; read by `testutil.SkippedOn`). A program with a file of assembly for one processor, or with a feature of one in its file `cpu`, needs no line for the others.
- A test program prints only what is the same on every run and with every backend: no addresses, no times, nothing that depends on which thread ran first. It has none of the undefined behaviour of SPEC §7.1.
- Name: the step id and what it shows, e.g. `7.3-fail-metadata`.

**Test programs that must not compile** live in `testdata/errors/<name>.vare` (or a directory for several packages). A line that must produce a diagnostic ends with the comment `// ERROR "text"`, where the text is a part of the message. The test fails when a marked line gives no such diagnostic, and when an unmarked line gives one. What the safety profile finds in the standard library, whose files have no marks, is in the file `library` of the directory, one line for each: `std:<file>: text`.

**Tests written in Varemara** (from step 8.1 on) are `_test.vare` files beside the code under `std/`, and under `testdata/vtest/<name>/` for the language itself. `go test` runs them through `varemara test`.

**Golden files** (`want.txt`, dumps of syntax trees, generated C in `testdata/`) are rewritten with `go test ./... -update`, and then read, every one that changed, before the commit.

**Diagnostics** start with a lower-case letter, name the thing in backquotes or as written in the source, and never end with a period: `undefined: x`, `cannot use "a" (untyped string) as int`. Where Go's compiler has a message for the same mistake, use its wording.

**Words from M27 on.** "The validator" is the program `varecheck` under `check/` (SPEC §22.5), which compares what a backend wrote with the lowered form. It is not "the checker", which stays `internal/types`. "The checked mode" is a build with `-checked` (SPEC §22.4). "The shapes documents" are `docs/qualification/SHAPES-native.md` and `SHAPES-c.md`. "The layer" is the part of the runtime that reaches the system (SPEC §16.6, §23.2). "A runner" is the way a test starts a program for another system: the program itself, an emulator, `adb`, the simulator (`internal/testutil`).

**Documents that are not in the repository.** Some steps name under **Read** a document that is neither in the repository nor under `reference/`: the manual of a processor, a standard (DWARF, the Language Server Protocol), the description of a file format, Go's language specification (for a rule of Go, the type checker of Go under `reference/go/src/go/types` and its tests are in reach, and decide). Work from what you know of it, and let the tools that the **Tests** of the step name decide what is right (an assembler, a disassembler, a debugger, the system's own loader). A fact of such a document that you are not sure of and that no test checks is not guessed: write it to `docs/QUESTIONS.md` and say so in the entry of the step.

**Names of Go files.** Go leaves a file out of a build when its name ends in `_<system>.go` or `_<processor>.go` (`_linux`, `_windows`, `_darwin`, `_android`, `_ios`, `_js`, `_wasip1`, `_amd64`, `_arm64`, `_riscv64`, `_wasm`). The compiler writes code for every target on every machine, so no Go file of it has such a name: `elfarm64.go`, not `elf_arm64.go`. A file that is named after a target alone (`darwin.go`, `riscv64.go`) is fine.

**Running a program for another system.** A test and the commands `run` and `test` start a program that was built for another system through a runner (step 34.4): `qemu-aarch64-static` for Linux on arm64, `adb` for Android, the simulator for iOS, and so on. The flag `-exec "<command>"` names another one: the command is started with the path of the program and its arguments behind it.

**The tools grow outcomes** (SPEC §17.5, §25; the owner's rule of 2026-12-12). A tool grows an outcome for each thing that it does for its user: `fmt` a `Formatted` for a file that it wrote again and an `Unchanged` for one that it left, `vet` a `Found` for a finding, `mod` a `Fetched` for a module, the language server a `Handled` for a request, with the name of the file or of the method as the value. The step that writes a tool lists its outcomes in the tool's `README.md`, and the tool's tests record and ask the tree by its routes, as the ledger demands; what the tool does to files and to the network is on the tree already, through the library. A tool writes its recording to a file when the variable `VAREMARA_RECORD` of the environment names one (the owner's answer of 2026-12-12, SPEC O47): the `main` of every tool starts and ends with the package `tools/internal/record` of step 42.4.

**Memory regressions (SPEC §27.6).** From 54.1 on, every memory fix starts with a small reproducer. Keep the failing observation before the fix and the passing observation afterwards in the proof. Name the responsible layer (checker, lowering, backend, runtime, library or caller). Assert the right route, site or count. A crash alone proves little. Pair each failing case with a legal neighbour. For fallible allocation paths, count requests with `mem.NewFailing(-1)`, then refuse at each index with a fresh allocator over a tracker. Check the specified failure and cleanup, including partial initialization, `try` and `defer` where applicable. Assert `Live()`, `Bytes()` and `DoubleFrees()` against the baseline. An empty `BadFrees` without routes proves nothing. Keep deliberate sanitizer failures in isolated subprocesses. Run valid programs on native and C, the latter with and without `-sanitize`. Run thread tests separately under `-sanitize-threads` as in the existing harness.

**Tools and the front end in Varemara** (M42 to M45 and M60 to M64, SPEC O38). The tools of SPEC §25 are programs in Varemara, each a package `main` under `tools/<name>/` of the module `tools`, which the compiler embeds, builds on first use and runs (step 42.1). They stand on packages of the library under `std/vare/`, "the front end in Varemara", which are ports of the compiler's own Go packages:

| The compiler (Go) | The library (Varemara) |
|---|---|
| `internal/token` | `std/vare/token` |
| `internal/source`, `internal/lexer` | `std/vare/scanner` |
| `internal/ast` | `std/vare/ast` |
| `internal/parser` | `std/vare/parser` |
| `internal/types` | `std/vare/types` |
| `internal/routes` | `std/vare/routes` |

A port of one of them means: the same file names (ending in `.vare`), the same names of types and functions, the same order of declarations, and the same text of every diagnostic. What differs is written in the package's `PORT.md`: memory comes from one allocator that the caller gives and is freed all at once, and a mistake in the program that is read is a diagnostic in a list, never an error of the package (a file that cannot be read is an error, with a tag). The Go tests of the package are ported to `_test.vare` files. `go test ./internal/frontcompat` compares the two front ends on every file of the repository. A change of `internal/lexer`, `internal/parser`, `internal/types` or `internal/routes` is made in `std/vare/...` in the same step; `go test ./internal/frontcompat` shows a difference. A part of a tool that every build needs, or that belongs to a backend, stays in the compiler in Go, and its step says so in its first task.

**A step of the library** (M11, M19 to M23, M41) ports one package of Go. Unless the step says otherwise, it means all of this:
1. Read the Go package under `reference/go/src/<path>`: its `doc.go` or package comment, every file without `_test`, without an operating-system or processor suffix other than `_linux`, `_unix`, `_amd64`, and without assembly. Where Go has an assembly version and a `_generic.go` or `_noasm.go` version, port the generic one.
2. Write `std/<path>/` with the same file names (ending in `.vare`), the same exported names, the same order of declarations and Go's comments.
3. Apply SPEC §17.1: the allocator as the last parameter of every function that returns new memory (and "Allocates" in its comment); `cant` with a tag per failure in place of a result of type `error`; memory that the function needs only while it runs comes from `context.temp` or is freed before it returns; nothing of `reflect`, `errors`, `context`, goroutines or `unsafe` tricks that the spec does not allow.
4. Leave out what cannot be kept, and list it in `std/<path>/PORT.md` with one line of reason each. `PORT.md` also lists every Go error and the tag it became. And it has a section "SIMD" (the owner's rule of 2026-12-11, SPEC §17.4): every function of the package whose work is a loop over bytes or numbers, so every one that can have a SIMD version, with one line on what the vectors would do, and every file of assembly that Go has for the package. A package without such a function says so in that section. Before M24 the list is what M25 works from, so that no function is forgotten; from M24 on, the SIMD version is written in the step that ports the function, by the rules of M25.
5. Port Go's tests of the package (`*_test.go`, the example tests left out) to `_test.vare` files, table-driven as they are. A test of something that was left out is left out and counted. Add a test of every tag with its route (`varemara test` demands it), and run the package's tests under the tracking allocator: no leak.
6. Add the package to the list in `std/README.md` with its tier, the Go version it was ported from and the number of tests.
7. The step is done when `varemara test std/<path>` passes with every backend that exists, and the standard checks pass.
8. From M26 on (SPEC §17.5, the owner's rule of 2026-12-12): a function of the package that touches the outside grows its outcome, `PORT.md` has the section "Outcomes", each outcome has its test in `varemara_outcomes_test.vare`, and `go run ./cmd/portcheck -outcomes <path>` prints nothing.
9. From step 53.10 on: a step that adds, renames or removes a file of `std` runs `go generate ./std` and commits `std/embed_gen.go`, the list of what the compiler carries (SPEC §16.7). That holds for every step that does so, a port or not.

---

## Milestone overview

The rows are in the order of the work. M0 to M25 are in the order of their numbers. Behind them the owner chose the order on 2026-12-12 (`docs/ANSWERS.md` D1, SPEC O41): the fixes that the answers start (M53), the outcomes of the library (M26), the language, the library and the tools (M37 to M45), the evidence (M27 to M33), the other systems (M34 to M36), three more targets (M46 to M49), and finally the Mac (M50 to M52). M66 to M71 follow those targets and address the three C backend goals approved on 2026-12-30. Why the language and the tools come first: a formatter, a language server and dependencies are what somebody misses on the first day; and the evidence is built on the lowered form, so the validator and the checked mode are built once, on the language as it will be. The numbers of the milestones and of the steps did not change, so that an entry of `docs/IMPLEMENTED.md`, a tag and a note in another document still name the same thing. Three steps were added inside a milestone and stand before its last one: 36.9, 41.10 and 41.11.

On 2026-12-17 the owner added six memory tasks (SPEC §27). Start diagnostics after M41. M42 builds the checker and `vet` in Varemara. Extend that tool after M42, then continue with M43. Existing step numbers and published versions stay fixed. After M43 build route coverage and use it together with the memory tools to audit the library (M60 to M64, SPEC §28). On 2026-12-20 the owner changed the name, the roots and the reports of route coverage (O54, SPEC §28.9): steps 63.5 to 63.9 stand after 63.4, and M60 to M63 are published together after 63.9. Resume at 44.1.

The **Release** column records historical versions and planned bases (SPEC O25 and O41). Apply rule 14 to new milestones, including steps that list a plain version. Historical numbered alpha tags stay unchanged.

| | Milestone | Steps | Release |
|---|---|---|---|
| M0 | Skeleton | 0.1–0.3 | v0.0.1 |
| M1 | Front end | 1.1–1.8 | v0.0.2 |
| M2 | Checker | 2.1–2.5 | v0.0.3 |
| M3 | First programs | 3.1–3.5 | v0.0.4 |
| M4 | Types of a program | 4.1–4.6 | v0.0.5 |
| M5 | Memory | 5.1–5.7 | v0.0.6 |
| M6 | Generics | 6.1–6.4 | v0.0.7 |
| M7 | Routes and errors | 7.1–7.10 | v0.0.8 |
| M8 | Tests | 8.1–8.4 | v0.0.9 |
| M9 | Threads | 9.1–9.6 | v0.0.10 |
| M10 | Outcomes | 10.1–10.9 | v0.0.11 |
| M11 | Library, tier 1 | 11.1–11.27 | v0.0.12 |
| M12 | 0.1 | 12.1–12.4 | v0.1.0 |
| M13 | Native: first programs | 13.1–13.6 | v0.1.1 |
| M14 | Native: the language | 14.1–14.8 | v0.1.2 |
| M15 | Native: threads and the heap | 15.1–15.4 | v0.1.3 |
| M16 | Object files and C | 16.1–16.4 | v0.1.4 |
| M17 | Freestanding | 17.1–17.5 | v0.1.5 |
| M18 | 0.2 | 18.1–18.3 | v0.2.0 |
| M19 | Library, tier 2 | 19.1–19.16 | v0.3.0 |
| M20 | Networking | 20.1–20.9 | v0.3.1 |
| M21 | Cryptography | 21.1–21.13 | v0.3.2 |
| M22 | TLS and HTTP | 22.1–22.10 | v0.4.0 |
| M23 | The rest of tier 3 | 23.1–23.4 | v0.5.0 |
| M24 | SIMD | 24.1–24.8 | v0.5.1 |
| M25 | SIMD in the library | 25.1–25.10 | v0.6.0 |
| M53 | What the owner's answers change | 53.1–53.11 | v0.6.1 |
| M26 | Outcomes of the library, and JSON | 26.1–26.9 | v0.6.2 |
| M37 | Small things of the language and of its tests | 37.1–37.5 | v0.6.3 |
| M38 | Embedding | 38.1–38.4 | v0.6.4 |
| M39 | Complex numbers | 39.1–39.3 | v0.6.5 |
| M40 | Reflection | 40.1–40.6 | v0.7.0 |
| M41 | More of the library | 41.1–41.11 | v0.8.0 |
| M54 | Memory diagnostics | 54.1–54.3 | v0.8.1 |
| M55 | Memory source locations | 55.1–55.3 | v0.8.2 |
| M42 | Tools for source code | 42.1–42.12 | v0.8.3 |
| M56 | Local memory checks | 56.1–56.3 | v0.8.4 |
| M57 | Control flow and aliases | 57.1–57.4 | v0.8.5 |
| M58 | Allocator-aware sanitizing | 58.1–58.5 | v0.8.6 |
| M59 | Ownership contracts | 59.1–59.5 | v0.8.7 |
| M43 | Debuggers and profiles | 43.1–43.5 | v0.8.8 |
| M60 | Possible routes | 60.1–60.4 | v0.8.9 |
| M61 | Test evidence | 61.1–61.5 | v0.8.10 |
| M62 | Coverage reports | 62.1–62.5 | v0.8.11 |
| M63 | Coverage policy, and `varemara routes` | 63.1–63.10 | v0.8.12 |
| M64 | Standard library audit and repairs | 64.1–64.5 | v0.8.13 |
| M44 | Dependencies | 44.1–44.4 | v0.9.0 |
| M45 | Editors and the playground | 45.1–45.6 | v0.10.0 |
| M27 | Requirements and coverage | 27.1–27.11 | v0.11.0 |
| M28 | Strict C | 28.1–28.6 | v0.11.1 |
| M29 | The checked mode | 29.1–29.11 | v0.11.2 |
| M30 | Translation validation | 30.1–30.9 | v0.12.0 |
| M31 | The safety profile | 31.1–31.10 | v0.12.1 |
| M32 | The supply chain | 32.1–32.6 | v0.12.2 |
| M33 | The evidence together | 33.1–33.4 | v0.13.0 |
| M34 | Targets | 34.1–34.6 | v0.13.1 |
| M35 | Android | 35.1–35.6 | v0.17.2-alpha.1 |
| M36 | Native: arm64 | 36.1–36.9 | v0.15.0 |
| M46 | WebAssembly | 46.1–46.5 | v0.16.0 |
| M47 | RISC-V | 47.1–47.5 | v0.16.1 |
| M48 | Windows | 48.1–48.5 | v0.16.2 |
| M49 | Native: Windows | 49.1–49.4 | v0.17.0 |
| M65 | Validation performance and infrastructure | 65.1 | included in M49 |
| M50 | macOS (on a Mac) | 50.1–50.4 | v0.17.1 |
| M51 | Native: macOS (on a Mac) | 51.1–51.5 | v0.18.0 |
| M52 | iOS (on a Mac) | 52.1–52.5 | v0.19.0 |
| M66 | Sources and C translation units | 66.1–66.4 | included in M68 |
| M67 | Readable C11 | 67.1–67.4 | included in M68 |
| M68 | Independent C projects | 68.1–68.4 | v0.20.0 |
| M69 | Fast C builds | 69.1–69.5 | v0.21.0 |
| M70 | Fast release programs | 70.1–70.4 | v0.22.0 |
| M71 | Checked C projects | 71.1–71.5 | v0.23.0 alpha only |
| M72 | Asynchronous TCP I/O (§17.6) | 72.1–72.9 | included in M73 |
| M73 | Asynchronous HTTP (§17.7) | 73.1–73.6 | v0.24.0 alpha only |
| M74 | Native services for GUI libraries (§17.8) | 74.1–74.6 | included in M76 |
| M75 | Assets, text and images (§17.9) | 75.1–75.12 | included in M76 |
| M76 | Host interfaces and integration (§17.10) | 76.1–76.4 | v0.25.0 |
| M77 | Version flag and shared async operations (§§16.1, 17.11) | 77.1–77.5 | included in M78 |
| M78 | TLS and HTTPS (§17.12) | 78.1–78.4 | v0.26.0 |
| M79 | HTTP streaming (§17.13) | 79.1–79.3 | included in M80 |
| M80 | HTTP/2 (§17.13) | 80.1–80.3 | v0.27.0 |
| M81 | Sockets and DNS (§17.14) | 81.1–81.4 | included in M82 |
| M82 | HTTP clients (§17.15) | 82.1–82.3 | v0.28.0 |
| M83 | Files and pipes (§17.16) | 83.1–83.3 | included in M84 |
| M84 | Processes and notifications (§17.16) | 84.1–84.3 | v0.29.0 |
| M85 | Database I/O (§17.17) | 85.1–85.3 | included in M87 |
| M86 | Library consumers and hosts (§17.17) | 86.1–86.3 | included in M87 |
| M87 | Async coverage and performance (§17.18) | 87.1–87.2 | v0.30.0 |
| M88 | CLI help and measured performance fixes | 88.1–88.4 | v0.30.0 alpha follow-up |
| M89 | Worker waits, HTTP and HTTPS performance | 89.1–89.4 | v0.30.0 alpha follow-up |
| M90 | Fresh TLS handshakes | 90.1–90.2 | v0.30.0 alpha follow-up |
| M91 | Async performance follow-up | 91.1–91.4 | v0.30.0 alpha follow-up |

---

## M0: Skeleton

### 0.1 Module and package layout
**Goal:** an empty but complete repository skeleton that passes all checks.
**Read:** SPEC §16.7; AGENTS.md "Layout".
**Tasks:**
1. `go mod init github.com/rm4n0s/varemara`, set `go 1.27`.
2. Create every directory of SPEC §16.7 (`cmd/varemara`, `internal/source`, `token`, `lexer`, `ast`, `parser`, `types`, `routes`, `lower`, `cgen`, `native`, `native/amd64`, `asm`, `obj`, `build`). Give each Go package a `doc.go` whose package comment says in two or three sentences what the package does and which SPEC section it implements. `cmd/varemara/main.go` is an empty `main` for now.
3. Create `std/README.md` (one line: "The standard library, in Varemara. See SPEC §17."), `examples/README.md`, `testdata/run/.gitkeep`, `testdata/errors/.gitkeep`, `scripts/README.md` (a list of the scripts, empty for now), `docs/implemented-proofs/.gitkeep`.
4. Add `.gitignore`: Go's usual entries, `reference/`, `*.o`, `*.out`, `/varemara`, `.vare-cache/`, `.env`.
5. Add `.golangci.yml` (version 2 format) enabling the default linters plus `gofmt`, `govet`, `errcheck`, `staticcheck`, `revive` with the rule `exported` (doc comments on exported names).
6. Add `NOTICE` with one line for now: "Varemara, Copyright (c) 2026, Manos Ragiadakos. BSD 3-Clause, see LICENSE."
**Done when:** the standard checks pass.

### 0.2 Reference sources
**Goal:** pinned local copies of the three sources that Varemara ports from.
**Read:** AGENTS.md "Port, don't invent"; SPEC §17.1.
**Files:** `scripts/fetch-reference.sh`, `reference/VERSION` (git-ignored, written by the script).
**Tasks:**
1. Write `scripts/fetch-reference.sh` (bash, `set -euo pipefail`). It must:
   1. If `reference/VERSION` exists, check out exactly the commits recorded there. Otherwise clone, each with `--depth 1 --branch <tag>`: `https://github.com/rm4n0s/errors` at `v0.3.2` into `reference/errors`; `https://github.com/rm4n0s/destiny` at `v0.6.2` into `reference/destiny`; `https://go.googlesource.com/go` at `go1.27.3` into `reference/go`, with `--filter=blob:none --sparse` and the sparse paths `src`, `LICENSE`, `PATENTS`, `VERSION`.
   2. Write `reference/VERSION` with the three tags and commit hashes.
2. Run it. Check that `reference/errors/AI_GUIDE.md`, `reference/destiny/SPEC.md` and `reference/go/src/strings/strings.go` exist. If a clone fails (network, a private repository), stop and tell the user.
3. Confirm with `git status` that `reference/` is ignored. Add the script to `scripts/README.md`.
**Done when:** the script runs twice in a row without errors (the second run uses `VERSION`), and the standard checks pass.

### 0.3 Command skeleton
**Goal:** `varemara` dispatches its commands and reports its own errors the way the project does.
**Read:** SPEC §16.1; AGENTS.md "Error handling" and `AI_GUIDE.md` of `rm4n0s/errors` (all of it).
**Files:** `cmd/varemara/main.go`, `cmd/varemara/run.go`, `cmd/varemara/run_test.go`.
**Tasks:**
1. Add `github.com/rm4n0s/errors` v0.3.2 to `go.mod`.
2. `run(args []string, stdout, stderr io.Writer) int` dispatches on the first argument to `build`, `run`, `test`, `cant`, `grows`, `version`, `dev`. `main` calls it with `os.Args[1:]` and exits with its result. Keep `main.go` to that.
3. `version` prints `varemara 0.0.0-dev`. Every other command returns an error with the tag `NotImplemented` and the command in its metadata. An unknown command, and no command, return an error with the tag `UnknownCommand`.
4. An error of the compiler is printed to `stderr` as `varemara: <message>` followed by its route on the next line, and the exit code is 2. (Exit code 1 is for diagnostics of a program, later.)
**Tests:** a table test of `run` for every command; route tests for both tags (`run->...UnknownCommand`, written out in full).
**Done when:** `go run ./cmd/varemara version` prints the version, `go run ./cmd/varemara build` prints the `NotImplemented` error with its route; the standard checks pass.

---

## M1: Front end

### 1.1 Source files and diagnostics
**Goal:** the types that every later stage uses to say where something is and what is wrong with it.
**Read:** SPEC §4.1, §16.2.
**Files:** `internal/source/{file.go,pos.go,diag.go}` and tests.
**Tasks:**
1. `File{Name string; Content []byte}` with a table of line starts built on first use. `Set` holds files and gives each a base offset.
2. `Pos` is a compact value (an `int32` offset into the `Set`); `Set.Position(Pos) Position{File string; Line, Col int}`. Lines and columns start at 1; a column counts bytes. `NoPos` is the zero value.
3. `Diagnostic{Pos Pos; Msg string}` and `Diagnostics`, a list with `Add(pos, format, args...)`, `Sort()` (by file, line, column, then message) and `Print(w, set)`, which writes `file:line:col: message` a line, and at most 50 of them followed by `too many errors`.
4. `ReadFile(name) (*File, error)` with the tags `SourceReadFailed` (wraps the error of `os.ReadFile`) and `SourceNotUTF8`.
**Tests:** positions at the start, the end, on an empty file, after `\r\n`; sorting; the limit of 50; route tests of both tags.

### 1.2 Tokens
**Goal:** the token kinds of the language.
**Read:** SPEC §4.2 to §4.5.
**Files:** `internal/token/token.go` and test.
**Tasks:**
1. `Kind` with: `EOF`, `Illegal`, `Comment`, `Directive`; `Ident`, `Int`, `Float`, `Rune`, `String`; every operator and delimiter of Go except `<-` (so no `ARROW`), plus `Route` for `->`; the 28 keywords of SPEC §4.3.
2. `Lookup(ident string) Kind` returns the keyword or `Ident`. `go`, `chan`, `select` and `goto` are identifiers.
3. `Kind.String()`, `IsKeyword`, `IsOperator`, `IsLiteral`, and `Precedence()` with Go's five levels of binary operators.
**Tests:** a table over every keyword and operator; that exactly 28 kinds are keywords.

### 1.3 Lexer
**Goal:** a source file becomes tokens, with Go's automatic semicolons.
**Read:** SPEC §4.2, §4.5. Go's rules are in the Go specification, "Lexical elements" and "Semicolons"; the code to learn from is `reference/go/src/go/scanner/scanner.go`.
**Files:** `internal/lexer/lexer.go` and tests; `testdata/lexer/*.vare` with `*.tokens` golden files.
**Tasks:**
1. `New(file *source.File, set *source.Set, diags *source.Diagnostics)` and `Next() (pos source.Pos, kind token.Kind, lit string)`.
2. Identifiers (Unicode letters and digits as in Go), integer literals (decimal, `0x`, `0o`, `0b`, `_` separators), floating-point literals (decimal and hexadecimal), rune literals and string literals (interpreted and raw) with Go's escapes. No imaginary literals: `1i` is the integer `1` followed by the identifier `i`.
3. Comments: `//` and `/* */`. A `//vare:` comment that starts a line is returned as `token.Directive` with its text; other comments are returned as `token.Comment` (the parser keeps doc comments).
4. Semicolons: insert one at a newline or the end of the file after an identifier, a literal, `break`, `continue`, `fallthrough`, `return`, `cant`, `context`, `++`, `--`, `)`, `]` or `}`.
5. `->` is one token. A lone `<-` is two tokens, `<` and `-`.
6. Diagnostics, not panics, for: an illegal character, an unterminated string, rune or comment, a bad escape, a malformed number. The lexer always goes on to the end of the file.
**Tests:** golden token lists for files that cover every kind; a table of malformed inputs with their diagnostics; a fuzz test (`go test -fuzz` target with a seed corpus) that never panics and always ends in `EOF`.

### 1.4 Syntax tree
**Goal:** the node types of the syntax tree and a way to print a tree as text, for golden tests.
**Read:** SPEC §4 to §10 for every construct; `reference/go/src/go/ast/ast.go` as the model for the node types.
**Files:** `internal/ast/{ast.go,walk.go,dump.go}` and tests.
**Tasks:**
1. Nodes, each with `Pos()` and `End()`. Follow `go/ast` for everything Go has. Declarations: `File` (package name, directives of the package clause, imports, declarations, comments), `ImportSpec`, `ConstSpec`, `VarSpec`, `TypeSpec` (with `TypeParams`), `FuncDecl` (directives, doc, receiver, name, `TypeParams`, type, body).
2. Types: `Ident`, `SelectorExpr`, `StarExpr`, `ArrayType`, `SliceType`, `DynamicArrayType`, `MapType`, `StructType` (fields with an optional tag), `FuncType` (params, results, `Cant *CantClause`, `Grows []*Ident`), `InterfaceType` (methods, embedded interfaces, type lists `A | ~B`), `IndexExpr`/`IndexListExpr` for `T[A, B]`.
3. `Field{Names, Type, Variadic bool, Default Expr, Tag *BasicLit}`. `CantClause{Pos; Tags []*Ident}` (a bare `cant` has no tags and is still not nil).
4. Expressions: Go's (`BasicLit`, `CompositeLit`, `FuncLit`, `ParenExpr`, `SelectorExpr`, `IndexExpr`, `SliceExpr`, `TypeAssertExpr`, `CallExpr` with `Ellipsis`, `StarExpr`, `UnaryExpr`, `BinaryExpr`, `KeyValueExpr`), plus `TryExpr{X Expr}`, `RouteLit{Steps []*RouteStep; Tag *Ident}` with `RouteStep{Type *Ident; Name *Ident}` (`Type` is nil for a function), `ContextExpr` (the keyword `context`), `TagCall{Tag *Ident; Message Expr; Pairs []*MetaPair}` with `MetaPair{Key *Ident; Value Expr}`.
5. Statements: Go's without `GoStmt`, `SelectStmt`, `SendStmt`, `GotoStmt` (`AssignStmt`, `IncDecStmt`, `ExprStmt`, `BlockStmt`, `IfStmt`, `ForStmt`, `RangeStmt`, `SwitchStmt`, `TypeSwitchStmt`, `CaseClause`, `ReturnStmt`, `BranchStmt`, `LabeledStmt`, `DeferStmt`, `DeclStmt`, `EmptyStmt`), plus `FailStmt{Call *TagCall; X Expr}` (exactly one is set), `GrowStmt{Call *TagCall}`, `ResumeStmt{Place Expr; Body *BlockStmt}`.
6. `Walk(v Visitor, n Node)` and `Inspect(n, func(Node) bool)` as in `go/ast`.
7. `Dump(w, node, set)` prints a tree as indented text, one node a line with its kind and its important fields (names, literal values, operators), without positions unless asked. This is the format of the parser's golden files; make it stable.
**Tests:** `Dump` of a tree built by hand for one node of every kind; `Inspect` visits every node once.

### 1.5 Parser: declarations and types
**Goal:** parse the top of a file and every type.
**Read:** SPEC §4.1, §4.5, §5, §5.3, §6; `reference/go/src/go/parser/parser.go` as the model (a recursive-descent parser with one token of look-ahead).
**Files:** `internal/parser/{parser.go,decl.go,type.go}`, tests, `testdata/parser/decl-*.vare` with `.ast` golden files.
**Tasks:**
1. `ParseFile(file, set, diags) *ast.File`. The package clause, with the `//vare:` directives directly above it. Imports, single and grouped, with an optional name.
2. `const`, `var` and `type` declarations, single and grouped, with `iota` handled later by the checker. A `type` declaration with type parameters: `type Stack[T any] struct{...}`. Tell `type A [N]int` (an array) from `type A[T any] ...` (type parameters) the way Go's parser does: try to parse the bracket's content as a type parameter list when it starts with an identifier followed by something that starts a type or a constraint.
3. Function declarations: receiver, name, type parameters, parameters, result, `cant`, `grows`, body or no body (a function with `//vare:extern`). The directives directly above a declaration are attached to it. Doc comments are attached as in Go.
4. Parameters: Go's forms (`a, b int`, unnamed types), `...T` on the last one, and `name Type = expr` default values (SPEC §6).
5. The result: a type, or a parenthesized list. Then `cant` with zero or more identifiers separated by commas, on the same line. Then `grows` with one or more identifiers. `cant` before `grows`.
6. Types: names, qualified names, `*T`, `[N]T`, `[]T`, `[dynamic]T` (the bracket holds exactly the identifier `dynamic`), `map[K]V`, `struct` with field tags, `func` types with `cant`, `interface` with methods (each may have `cant` and tags), embedded interfaces and type lists with `|` and `~`, and instantiated types `T[A, B]`.
7. On a syntax error: one diagnostic ("expected X, found Y"), then skip to the next token that can start a declaration. Never more than one diagnostic for the same position.
**Tests:** golden trees for every form of every declaration and type; a table of malformed declarations with the diagnostic each one gives.

### 1.6 Parser: expressions
**Goal:** parse every expression.
**Read:** SPEC §5.1 to §5.3, §8.6, §9.1, §11.1.
**Files:** `internal/parser/expr.go`, tests, `testdata/parser/expr-*.vare`.
**Tasks:**
1. Go's expressions with Go's precedence: operands, literals, composite literals (with Go's rule that `T{` is not a composite literal in the header of `if`, `for` and `switch` unless parenthesized), function literals, selectors, indexes, slices (two and three indexes), type assertions `x.(T)` and `x.(type)`, calls with `...`, unary and binary operators. No `<-`.
2. `x[A]` and `x[A, B]` are parsed as index expressions; the checker decides whether they index or instantiate.
3. `try` is a unary operator that binds like `!`: `try f(x)`, `v := try f(x)`, `total += try w.Write(p)`. Its operand must be a call; otherwise a diagnostic.
4. `context` is an operand (`ast.ContextExpr`); it is followed by `.field` in every use, which the checker enforces.
5. A route literal (SPEC §8.6). After an operand that is an identifier or `Ident.Ident`, the token `->` starts one: collect steps, each an identifier or `Ident.Ident`, separated by `->`; when the last step is followed by `.Ident`, that identifier may be the tag. The parser cannot tell `Type.Method` from `Func.Tag`: store the last step's names as they come (one, two or three identifiers) and let the checker decide. A route without `->` is not recognized here; it is an ordinary selector that the checker turns into a route where one is expected.
6. Function literals have the full signature syntax of step 1.5, including `cant`.
**Tests:** golden trees; precedence tables (`a + b * c`, `try f() + 1`, `-x.y[1]`); every form of route literal; malformed expressions and their diagnostics.

### 1.7 Parser: statements
**Goal:** parse every statement.
**Read:** SPEC §7, §8.4, §9.2, §10.1.
**Files:** `internal/parser/stmt.go`, tests, `testdata/parser/stmt-*.vare`.
**Tasks:**
1. Go's statements without `go`, `select`, `goto` and send: blocks, declarations, simple statements (expression, assignment with every operator, `:=`, `++`, `--`), `if` with an init statement and `else`, the forms of `for` including `range` (also `for range n` and `for i := range n`), `switch` with an init statement and with no tag, type switches, `case` and `default`, `fallthrough`, `return`, `break` and `continue` with an optional label, labeled statements, `defer`.
2. `fail`: after the keyword, parse an expression. When it is a call whose function is a plain identifier and whose first argument is a string literal, or whose arguments contain `key: value` pairs, build an `ast.TagCall` (message, then pairs; every argument after the message must be `identifier: expression`). Otherwise it is `fail e` with an expression.
3. `grow Tag(key: value, ...)`: always a `TagCall`, with no message.
4. `resume expr { ... }`: the expression is parsed without composite literals, as the header of `if` is.
5. An assignment whose left side starts with `context.` is an ordinary assignment statement.
6. Error recovery: after a syntax error inside a block, skip to the next `;` or `}` at the same depth and go on.
**Tests:** golden trees for every statement; the examples of SPEC §3.1 to §3.10, each as a file that must parse without a diagnostic (keep them as `testdata/parser/tour-*.vare`); malformed statements and their diagnostics.

### 1.8 The `dev` command, recovery and fuzzing
**Goal:** look at what the front end makes of a file, and make sure it never crashes.
**Read:** steps 1.3 to 1.7 in `docs/IMPLEMENTED.md`.
**Files:** `cmd/varemara/dev.go`; `internal/parser/fuzz_test.go`.
**Tasks:**
1. `varemara dev tokens <file>` prints the tokens; `varemara dev ast <file>` prints `ast.Dump`. Diagnostics go to the standard error output, and the exit code is 1 when there is one. A file that cannot be read is an error of the compiler (exit code 2). `dev` and its subcommands are not listed in the help: they are for the people who work on the compiler.
2. A fuzz target for `ParseFile` seeded with every file of `testdata/parser` and `testdata/lexer`: no panic, no endless loop (give the parser a guard that reports a compiler bug when it makes no progress), at most one diagnostic for a position. Run it for two minutes and add every crasher it finds to the seed corpus after fixing it.
3. A test that parses every `.vare` file under `testdata/parser` and checks, for each, that every node's `Pos()` is before its `End()` and inside its parent.
**Proof:** `docs/implemented-proofs/1.8-ast.txt`: the command `go run ./cmd/varemara dev ast testdata/parser/tour-3.1.vare` and its output (write it with a shell redirect that puts the command line first). It shows the tree of the Error Handling Challenge, with `cant` clauses, `fail`, `try` and the two route literals of the `switch`.

---

## M2: Checker

### 2.1 Types, scopes and constants
**Goal:** the data model of the checker, and the declarations of one package collected and resolved.
**Read:** SPEC §4.4, §5, §6; `reference/go/src/go/types/{type.go,basic.go,scope.go,object.go,universe.go}` as the model.
**Files:** `internal/types/{types.go,universe.go,scope.go,object.go,check.go,decl.go,const.go}` and tests.
**Tasks:**
1. Types as Go structs: `Basic` (every predeclared numeric type, `bool`, `string`, the untyped kinds), `Named` (a declared type with its underlying type and methods), `Pointer`, `Array`, `Slice`, `Dynamic`, `Map`, `Struct` (fields with tags), `Signature` (params, results, variadic, defaults, `Cant bool`, own tags, grows tags, receiver), `Interface`, `Tuple`, and placeholders for `TypeParam`, `Error`, `Tag`, `Route`, `Place` (the last four are singletons used from M7 on). `Identical(a, b)`, `Underlying`, and a `String()` that prints a type as the source writes it.
2. Objects: `Const`, `Var`, `TypeName`, `Func`, `PkgName`, `Builtin`, `Nil`. Scopes: universe, package, file (imports), function, block.
3. The universe of SPEC §4.4. Builtins that later steps implement are declared now and report `not implemented yet (step N)` when used, with the step from this guide.
4. `Check(files []*ast.File, set, diags) *Package`: collect the package-level declarations of all files, then resolve them in dependency order, so that order in the source does not matter; report a cycle (`initialization cycle`, `invalid recursive type`).
5. Constants with `go/constant` (arbitrary precision, as Go): typed and untyped constants, `iota`, constant expressions, overflow of a typed constant as a diagnostic, representability.
6. The result records, for every identifier, the object it uses or defines, and for every expression its type and, for a constant, its value (`Info`, as in `go/types`).
**Tests:** tables for `Identical` and `String`; declaration order; cycles; constant arithmetic and overflow, `iota` in groups.

### 2.2 Expressions
**Goal:** type every expression of the basic types.
**Read:** SPEC §5, §7.1. Go's rules for operators, conversions and assignability are in the Go specification; the code to learn from is `reference/go/src/go/types/{expr.go,conversions.go,operand.go}`.
**Files:** `internal/types/{expr.go,conv.go,assign.go}` and tests; `testdata/errors/2.2-*.vare`.
**Tasks:**
1. Operands with a mode (constant, variable, value, type, builtin, no value), as in `go/types`.
2. Unary and binary operators on booleans, integers, floats and strings: operand types must be identical after untyped constants take their type; comparisons give untyped bool; shifts with Go's rules for the count. String `+` only when both sides are constants (SPEC §5): otherwise `cannot add strings at run time (use strings.Concat)`.
3. Conversions `T(x)` between numeric types, and of constants. No conversion between `string` and `[]byte` or `[]rune` (`use the package strings`); `string(rune)` only for constants.
4. Assignability as in Go for the types that exist so far, and the default type of an untyped constant.
5. Division by a constant zero is a diagnostic.
**Tests:** a table of expressions with their expected types or constant values; `testdata/errors` files with a marked line for every diagnostic of this step.

### 2.3 Statements and functions
**Goal:** check function bodies.
**Read:** SPEC §6, §7.
**Files:** `internal/types/{stmt.go,call.go,return.go}` and tests; `testdata/errors/2.3-*.vare`.
**Tasks:**
1. Variable declarations, `:=` (at least one new variable on the left, as Go), assignments including `op=` and tuple assignment, `++` and `--`.
2. `if`, `for` (all forms except `range`, which comes in 2.4 and 4.6), `switch` on values with `case` lists, `default` and `fallthrough`, `break` and `continue` with labels, blocks and their scopes.
3. Calls of functions with fixed parameters; several results in `a, b := f()` and `f(g())` as in Go; `return` with the right number and types of results; a function with results must end in a terminating statement (Go's definition).
4. "declared and not used" for local variables and "imported and not used" for imports, as Go.
5. Unreachable-code and missing-return diagnostics as Go's compiler gives them.
**Tests:** a file of functions that must check without a diagnostic; `testdata/errors` for every diagnostic.

### 2.4 Pointers, arrays, slices and structs
**Goal:** the composite types that need no memory management.
**Read:** SPEC §5.
**Files:** `internal/types/{composite.go,index.go,selector.go,lit.go}` and tests; `testdata/errors/2.4-*.vare`.
**Tasks:**
1. `&x` (of something addressable, as Go), `*p`, and automatic dereference in `p.field`.
2. Arrays: types with a constant length, `[...]T{}` literals, indexing (a constant index is checked against the length here), `len`, comparison with `==`, assignment by value.
3. Slices as views: the type, slicing an array, a pointer to an array or a slice with two and three indexes, indexing, `len`, `cap`, `copy`. `make` and `append` come in M5. A slice literal `[]T{...}` makes a slice of a hidden array variable of the function that writes it; this is recorded in `Info` for the lowering.
4. Structs: types, field selection, composite literals with and without field names, comparison with `==` when every field is comparable, the zero value.
5. `for i, v := range x` over an array, a pointer to an array and a slice.
6. `nil` for pointers and slices.
**Tests:** a file that uses every construct; `testdata/errors` for every diagnostic (unknown field, missing key, wrong count, not addressable, not comparable).

### 2.5 `dev check` and the suite of programs that must not compile
**Goal:** run the checker from the command, and fix the format of the `testdata/errors` suite for all later steps.
**Read:** "Conventions of this guide" above.
**Files:** `cmd/varemara/dev.go`; `internal/types/errors_test.go`; `internal/testutil/errorcheck.go`.
**Tasks:**
1. `varemara dev check <file-or-dir>` parses and checks one package and prints the diagnostics, sorted. Exit code 1 when there is one.
2. `internal/testutil.ErrorCheck(t, path)` implements the `// ERROR "text"` convention: every marked line must have a diagnostic that contains the text, no unmarked line may have one, and it reports all differences at once.
3. A test that runs `ErrorCheck` over every file of `testdata/errors`. Move the tests of steps 2.2 to 2.4 onto it where they are not already.
4. A test that checks every file under `testdata/parser/tour-*.vare` and expects only diagnostics of the form `not implemented yet (step N)` or about names of packages that do not exist yet. List in the test which tour file waits for which step, so that later steps take entries off the list.
**Done when:** the standard checks pass, and `testdata/errors` has at least one file for every diagnostic that steps 2.1 to 2.4 can give.

---

## M3: First programs

### 3.1 The lowered form
**Goal:** the plain form of a program that both backends read (SPEC §16.2), and the lowering of everything the checker knows so far.
**Read:** SPEC §7.1, §16.2, §21.
**Files:** `internal/lower/{ir.go,types.go,lower.go,expr.go,stmt.go,dump.go}` and tests; `testdata/lower/*.vare` with `.lir` golden files.
**Tasks:**
1. Types of the lowered form: `Int{Bits, Signed}`, `Float{Bits}`, `Bool`, `Ptr{Elem}`, `Struct{Name, Fields}`, `Array{Len, Elem}`, `FuncPtr`. A `string` is the struct of §21 with two fields, a slice the one with three; the built-in structs (`String`, `Slice`, `Context`, `Frame`) are declared once in `types.go` with the layouts of §21.
2. `Program{Types, Globals, Funcs, Data}`; `Func{Symbol, Params, Results, Locals, Body, Pos}`; `Global{Symbol, Type, Init}`; `Data` holds constant bytes (string literals), each once.
3. Statements: `Assign{Dst Place, Src Expr}`, `CallStmt{Dst []Place, Fn Expr, Args []Expr}`, `If{Cond, Then, Else}`, `Loop{Label, Body}` (runs until a `Break`), `Break{Label}`, `Continue{Label}`, `Block{Label, Stmts}`, `Return`, `Panic{Kind}` (a call into the runtime that does not return). Places: `Local`, `GlobalRef`, `Deref{Ptr Expr}`, `FieldOf{Place, Index}`, `IndexOf{Place, Index Expr}`. Expressions have no side effects: `Const`, `Load{Place}`, `AddrOf{Place}`, `Unary`, `Binary`, `Convert{To, X}`, `FuncAddr`, `DataAddr`.
4. **The order of evaluation is fixed by the lowering** (SPEC §7.1): every call, and every operation that can panic, becomes a statement of its own whose result goes into a new local, in the left-to-right order of the source. A backend never has to choose an order.
5. Every function gets the hidden first parameter `ctx *Context` now, although nothing uses it yet.
6. Lower: constants, variables, the operators with the meaning of §7.1 (a division gets a check for zero that leads to `Panic{DivideByZero}`; a shift is `Binary{Shl}` with a flag that the count may exceed the width; a conversion of a float to an integer is `Convert` with the flag "saturating"), assignments, `if`, every `for`, `switch` as a chain of `If`, `break`/`continue` with labels, calls, several results (through pointers when there is more than one, §21), pointers, arrays, slices of arrays with index checks (`Panic{IndexOutOfRange}`), structs, composite literals, `range` over arrays and slices.
7. Symbols: `<package path with "/" as "__">_<Name>`, methods `<pkg>_<Type>_<Name>`. `main.main` is `main_main`. The mangler keeps a table and fails with a compiler error (tag `SymbolClash`) when two things get one symbol.
8. `Dump(w, program)` prints the lowered form as text; it is the golden format of this package.
**Tests:** golden dumps for small functions of every construct; a test of evaluation order: `f(a(), b()) + c()` lowers to calls of `a`, `b`, `f`, `c` in that order; route test of `SymbolClash`.

### 3.2 The C backend
**Goal:** a lowered program becomes a C file that gcc and clang accept without a warning.
**Read:** SPEC §7.1, §16.5, §21.
**Files:** `internal/cgen/{cgen.go,types.go,func.go,expr.go,prelude.go,prelude.h}` and tests; `testdata/cgen/*.vare` with `.c` golden files and `testdata/cgen/driver_*.c`.
**Tasks:**
1. `Generate(w io.Writer, p *lower.Program, opts Options) error`. The output is one C11 file: the prelude (embedded from `prelude.h`), the struct declarations in an order that C accepts (forward declarations first), the prototypes of every function, the globals and data, then the functions.
2. The prelude includes only `<stdint.h>`, `<stddef.h>`, `<stdbool.h>`. It defines the built-in structs of §21 with the prefix `vr_`, and `static inline` helpers for what C leaves undefined: shifts by any count (`vr_shl64(x, n)` and the like give 0, or -1 for an arithmetic right shift of a negative number, when `n` is the width or more), signed division and remainder (`INT_MIN / -1` gives `INT_MIN`, remainder 0), float to integer conversions that saturate and give 0 for NaN.
3. Types: `Int` as `int8_t` to `uint64_t`, `Bool` as `bool`, pointers, structs, arrays wrapped in a struct so that they are values. A local is a C local declared at the top of the function and zeroed.
4. Statements and expressions map one to one. `Loop` is `for (;;)`, a label is a C label used with `goto` for a labeled `break` or `continue`, `Panic` is a call of `vr_panic(kind, ...)` declared `_Noreturn` (its body comes with the runtime in 3.4; until then the test driver defines it).
5. `#line` directives before every statement, from the positions the lowered form carries, so that a warning of the C compiler and a debugger show the Varemara file and line.
6. Nothing in the output may warn under `-std=c11 -Wall -Wextra -Werror -fwrapv -fno-strict-aliasing`: mark unused parameters with a cast to `void`, never leave an unused label or variable.
**Tests:** golden C for the files of `testdata/cgen`. For each of them a small C driver (`driver_<name>.c`) calls the generated functions and prints what they return; the test builds both with `gcc` and with `clang`, plain and with `-fsanitize=address,undefined`, runs them under `timeout`, and compares the output with a golden file. Cover: arithmetic on every integer width, the helpers of task 2 at their edges, loops, structs by value, arrays, several results.
**Done when:** the standard checks pass with both C compilers installed; if `clang` or `gcc` is missing, stop and tell the user.

### 3.3 Packages, the builder, `build` and `run`
**Goal:** a program of several packages is found, checked, lowered, built and run by the command.
**Read:** SPEC §4.1, §16.1, §16.2.
**Files:** `internal/build/{load.go,module.go,std.go,cc.go,build.go}`, `std/embed.go`, `cmd/varemara/{build.go,run.go}`, `internal/types/import.go`, tests.
**Tasks:**
1. `vare.mod`: one line `module <path>`. The builder finds it by walking up from the directory given. A directory without one in any parent is a module named after the directory (so a single folder with `main.vare` works).
2. Imports: an import path that starts with the module path is a directory of the module; any other path is a package of the standard library, read from `std/` through `go:embed` (`std/embed.go` exports the `embed.FS`). An unknown path is a diagnostic at the import. An import cycle is a diagnostic that lists the cycle.
3. The checker checks packages in dependency order. A package sees the exported names of what it imports through a `PkgName` object; `pkg.Name` resolves them; using an unexported name is a diagnostic.
4. All files of a directory that end in `.vare` and not in `_test.vare` are the package; they must have the same package name.
5. `build.Build(opts) (binary string, diags, err)`: load, check, lower all packages into one `lower.Program`, run the C backend into `<work>/program.c`, run the C compiler. The compiler is `opts.CC`, else `$CC`, else `gcc`, else `clang`. Flags: `-std=c11 -Wall -Wextra -Werror -fwrapv -fno-strict-aliasing`, then `-O0 -g` by default, `-O2` with `-release`, `-O1 -g -fsanitize=address,undefined -fno-omit-frame-pointer` with `-sanitize`. `-keep <dir>` copies `program.c` there. The work directory is a temporary one, removed afterwards.
6. The C backend now writes `int main(int argc, char **argv)`: it zeroes a `vr_ctx`, calls `main_main(&ctx)` and returns 0. (Step 3.4 puts the runtime in between.)
7. `varemara build [-o file] [flags] [dir]` and `varemara run [flags] [dir] [-- args]`. Diagnostics are printed and give exit code 1. `run` passes the program's exit code on. Errors of the compiler have tags: `ModuleNotFound`, `PackageReadFailed`, `CCNotFound`, `CCFailed` (with the C compiler's output in the metadata, shortened to 4 KB), `ProgramStartFailed`.
8. `-backend`, `-target` and `-no-bounds-check` are accepted; `-backend native` and any target other than the machine's own answer `NotImplemented`.
**Tests:** a module of three packages under `testdata/build/`; the diagnostics for an unknown import, a cycle and an unexported name; route tests for every tag (use a fake `CC` script that fails for `CCFailed`).

### 3.4 The start of the runtime: `extern`, `unsafe`, `println`, `panic`
**Goal:** the first Varemara program that prints, with the runtime written in Varemara, and the harness that all later steps test with.
**Read:** SPEC §4.4, §4.5, §7, §14.1, §14.4, §16.6, §21.
**Files:** `std/runtime/{runtime.vare,print.vare,panic.vare,os_libc.vare}`, `std/unsafe/unsafe.vare`, `internal/types/{builtins.go,directive.go}`, `internal/testutil/runprog.go`, `internal/e2e/run_test.go`, `scripts/proof.sh`.
**Tasks:**
1. `//vare:extern [name]` on a function without a body: the checker requires parameters and results that are numbers and pointers (SPEC P23); the lowering marks it `Extern` with the C name and gives it no `ctx` parameter; the C backend writes a prototype and plain calls.
2. The package `unsafe`, known to the checker: `Pointer`, conversions between any pointer, `Pointer` and `uintptr`, `Sizeof`, `Alignof`, `Offsetof` as constants, `Add(p Pointer, n uintptr) Pointer`. (`Load` and `Store` come in 17.2.)
3. `std/runtime/os_libc.vare`, the C library's layer (SPEC §16.6): `write(fd int32, p unsafe.Pointer, n uintptr) int`, `exit(code int32)`, `abort()`, declared with `//vare:extern`. Keep every use of the system behind the functions `osWrite`, `osExit` of this file: step 15.1 writes a second file with the same functions for Linux.
4. `runtime.rt0(argc int32, argv unsafe.Pointer)`: called by the C `main` (change the C backend), it keeps the arguments, calls `main.main` and then `osExit(0)`. Every program imports `runtime` without saying so; the builder adds it.
5. The builtins `print` and `println`: the lowering turns each argument into a call of `runtime.printInt`, `printUint`, `printFloat`, `printBool`, `printString`, `printPointer`, `printNewline`, by its type, with a space between the arguments of `println`. They write to the standard error output, as Go's do (task 7 lets the harness send them to the standard output). Write `printFloat` like Go's runtime does (`reference/go/src/runtime/print.go`), so that both backends print the same digits.
6. `panic(msg string)` and the runtime's own panics (`Panic{Kind}` of the lowered form: divide by zero, index out of range with the index and the length, nil map and the others as later steps add them): write `panic: <message>` to the standard error output and call `osExit(2)`.
7. The harness of "Conventions": `internal/e2e` walks `testdata/run/*/`, builds each program with gcc and with clang, plain and with `-sanitize`, runs it under `timeout -k 5 60`, and compares the standard output with `want.txt`, the exit code with `want.exit` and the standard error output with `want.stderr`. Because `println` writes to the standard error output, give the harness a variable `VAREMARA_PRINT_FD=1` that `runtime` reads once at start to send `print` and `println` to the standard output instead; the harness sets it. Record this variable in SPEC §4.4.
8. `scripts/proof.sh <proof-name> <program-dir> [flags]` writes `docs/implemented-proofs/<proof-name>.txt`: the command line, every `.vare` file of the program, with `-keep` the generated C of the package `main` only (cut after 200 lines with a note), and the output and exit code of the program.
**Tests:** `testdata/run/3.4-hello` (prints `hello`), `3.4-print-kinds` (every type that `println` prints, with the edge values of each integer type and of `float64`), `3.4-panic` (exit code 2, `want.stderr` with `panic: boom`), `3.4-divide` (a division by zero at run time).
**Proof:** `3.4-hello.txt` from `scripts/proof.sh 3.4-hello testdata/run/3.4-hello -keep`: it shows the source, the C with `main_main` taking `vr_ctx *ctx`, and the output `hello`.

### 3.5 The suite of defined behaviour
**Goal:** every sentence of SPEC §7.1 has a program that shows it, before a second backend exists.
**Read:** SPEC §7.1.
**Files:** `testdata/run/3.5-*`.
**Tasks:** write one test program for each: left-to-right evaluation of operands, of arguments and of the two sides of an assignment (functions that `println` their name and return a value); wraparound of every integer type at both ends, and of constants folded by the compiler against the same computation at run time; shifts by 0, by width-1, by the width, by more, of signed and unsigned values of every width; `/` and `%` of negative numbers and of the smallest value by -1; conversions between integer widths (truncation, sign extension); conversions of floats to every integer type for values inside, above, below, NaN and the infinities; zero values of every type declared so far; the index check of arrays and slices (exit code 2 and the message). Fix every difference between gcc and clang, plain and sanitized, in the lowering or the prelude, never in a test.
**Done when:** all of them pass with both C compilers, plain and sanitized, and the standard checks pass.

---

## M4: Types of a program

### 4.1 Methods
**Goal:** methods with value and pointer receivers.
**Read:** SPEC §6.
**Files:** `internal/types/method.go`, `internal/lower/method.go`, tests, `testdata/run/4.1-*`, `testdata/errors/4.1-*`.
**Tasks:**
1. Method declarations on a type declared in the same package; a receiver is `T` or `*T`; duplicate methods and a method with the name of a field are diagnostics.
2. Method sets and selection as in Go: `x.M()` takes the address of an addressable `x` for a pointer receiver and dereferences a pointer for a value receiver.
3. Lowering: a method is a function whose first parameter after `ctx` is the receiver (a struct receiver is copied by the caller).
**Tests:** value and pointer receivers that change and do not change the caller's value; methods on named non-struct types; the diagnostics.

### 4.2 Interfaces
**Goal:** interface types, conversion to them, calls through them.
**Read:** SPEC §5, §5.1, §21.
**Files:** `internal/types/interface.go`, `internal/lower/iface.go`, `std/runtime/iface.vare`, tests, `testdata/run/4.2-*`, `testdata/errors/4.2-*`.
**Tasks:**
1. Interface types with methods and embedded interfaces; the method set of an interface; `Implements(T, I)` with Go's rules, and the diagnostic that names the missing method or the wrong receiver kind.
2. Assignability to an interface. A method of the interface with `cant` is satisfied only by a method with `cant` (SPEC §6); say so in the diagnostic.
3. The lowering of a conversion (SPEC P29): a pointer goes into `data` as it is; any other value is copied into a new hidden local of the converting function and `data` points to it. `tab` points to the `Itab` of the pair.
4. `runtime.Type` and `runtime.Itab` as in §21, written by the lowering as constant data: one `Type` for every type that is converted to an interface, one `Itab` for every pair that a conversion needs. Methods are in the order of the interface's method names sorted. For a method with a value receiver the `Itab` holds a small generated function that loads the value from the pointer and calls the method.
5. A call through an interface loads the function from `tab.Methods[i]` and passes `data` as the receiver. A call on a nil interface is a panic (`Panic{NilInterface}`).
6. Comparison of an interface with `nil`; assignment between interface types where the method set of the source includes that of the target, through `runtime.convItab(target *Type, tab *Itab) *Itab`, which finds the `Itab` in `tab.Typ.Itabs`. The lowering fills `Type.Itabs` for the whole program: for every interface that is the target of such an assignment (and, from 4.3, of an assertion), every concrete type that satisfies it and is converted to an interface somewhere.
**Tests:** two types behind one interface; an interface with an embedded interface; a value changed after it was put into an interface (the interface keeps the copy, as in Go); the nil call; the diagnostics.

### 4.3 `any`, type assertions and type switches
**Goal:** the interface without methods, and getting the value back out.
**Read:** SPEC §5.1, §21.
**Files:** `internal/types/assert.go`, `internal/lower/assert.go`, `std/runtime/{iface.vare,type.vare}`, tests, `testdata/run/4.3-*`, `testdata/errors/4.3-*`.
**Tasks:**
1. `any` and `comparable` in the universe. `any` holds every type.
2. `x.(T)` and `v, ok := x.(T)` for a concrete `T` (compare `tab.Typ` with the `Type` of `T`) and for an interface `T` (`runtime.assertItab`, which looks in `Itabs`). A failed assertion without `ok` is a panic: `interface conversion: <dynamic type> is not <T>`.
3. `switch v := x.(type)` with concrete types, interface types, several types in one case (then `v` has the type of `x`), `nil` and `default`.
4. `==` and `!=` between two interfaces and between an interface and a value: equal when the types are the same and `Type.Equal` says the values are. The lowering writes an `Equal` and a `Hash` function for every comparable type that needs one (numbers, bool, strings, pointers, arrays and structs of them; floats compare by value, so NaN is not equal to itself). Comparing two interfaces that hold a type that is not comparable is a panic.
5. `Type.Name` is the type as the source writes it, with the package: `main.Point`, `[]int`, `*os.File`.
**Tests:** assertions that succeed and fail, with and without `ok`; a type switch over ten types; interface to interface; comparisons; the panic messages.

### 4.4 `...` parameters and default values
**Goal:** the two things that let a call have fewer or more arguments than parameters.
**Read:** SPEC §6, P27.
**Files:** `internal/types/call.go`, `internal/lower/call.go`, tests, `testdata/run/4.4-*`, `testdata/errors/4.4-*`.
**Tasks:**
1. `...T`: the arguments are stored in a hidden array local of the caller and passed as a `[]T` of it; `f(s...)` passes `s` itself; no arguments pass a nil slice. `...any` converts each argument as 4.2 says.
2. Default values: only on the last parameters; none together with `...`; the expression is checked in the scope of the function's declaration (it may use package-level names and `context`, not other parameters) and is evaluated by the caller at each call, after the arguments that were given. Arguments may be left out only from the right.
3. A function value has no defaults: a call through one gives every argument. Say so in the diagnostic (`not enough arguments in call to f (a function value has no default values)`).
**Tests:** `sum(nums ...int)` with zero, one and many arguments and with `s...`; a default that calls a function (it runs once per call, in the caller, after the other arguments); the diagnostics.

### 4.5 Function values, closures and method values
**Goal:** functions as values, and function literals that use the variables around them.
**Read:** SPEC §5.2, §8.1, §21, P13.
**Files:** `internal/types/funclit.go`, `internal/lower/closure.go`, tests, `testdata/run/4.5-*`, `testdata/errors/4.5-*`.
**Tasks:**
1. Function types, including `cant` as a part of the type (the calls of cant functions come in 7.2; for now a `cant` function value cannot be called and says `not implemented yet (step 7.2)`).
2. A function value is `{code, env}` (§21). A named function used as a value gets a generated function `code(ctx, env, args...)` that drops `env`; `env` is nil.
3. A function literal is lowered to a function `<Outer>_func<n>` (numbered in source order within the outermost function; this is also its route name `Outer.func1`). For a closure, the variables it uses are found by the checker; the creating function makes a hidden local struct whose first field points to a static list of the sizes and alignments of the captured variables (§21) and whose other fields are pointers to them; `env` points to that struct. The closure's code reaches the variables through `env`.
4. Variables declared in a loop body are new for each iteration (Go's rule); a closure made in the loop must see its own iteration's variable while that iteration runs.
5. Returning a function literal that captures, directly in a `return` statement of the function whose variables it uses, is a diagnostic: `cannot return a closure that uses local variables (use clone)`. Nothing else is checked (SPEC §5.2).
6. A method value `x.M` is a function value whose `env` points to a hidden local that holds the receiver; it is valid like a closure.
7. `nil` function values; calling one is a panic.
**Tests:** a function passed and called; a closure that counts; the loop-variable case; a method value; a recursive literal through a variable; the diagnostics.

### 4.6 Strings and the other forms of `range`
**Goal:** strings as views, without any allocation.
**Read:** SPEC §5.
**Files:** `internal/types/string.go`, `internal/lower/string.go`, `std/runtime/string.vare`, tests, `testdata/run/4.6-*`, `testdata/errors/4.6-*`.
**Tasks:**
1. String literals are constant data. `len(s)`, `s[i]` (a `byte`, with an index check), `s[a:b]` (a view), `==`, `!=`, `<` and the other orderings (byte-wise, in `runtime.cmpString`).
2. `for i, r := range s` decodes UTF-8 with `runtime.decodeRune` (ported from `reference/go/src/runtime/utf8.go`: an invalid byte gives U+FFFD and advances by one).
3. `for i := range n` and `for range n` over an integer.
4. `byte` and `rune` are `uint8` and `int32`. The conversion `string(r)` exists only for a constant rune.
5. A string and a `[]byte` do not convert (SPEC §5). `unsafe.String(p *byte, n int) string` and `unsafe.StringData(s string) *byte` exist, as in Go, for the library.
**Tests:** indexing and slicing at the edges and beyond; comparisons; `range` over ASCII, multi-byte and invalid UTF-8; the diagnostics for `s + t` at run time and `[]byte(s)`.

---

## M5: Memory

### 5.1 The context, `mem.Allocator` and the heap
**Goal:** `context` works as SPEC §11.1 says, and a program starts with a heap.
**Read:** SPEC §11.1, §11.4, §16.6, §21.
**Files:** `std/mem/{allocator.vare,heap.vare}`, `std/runtime/{context.vare,os_libc.vare}`, `internal/types/context.go`, `internal/lower/context.go`, tests, `testdata/run/5.1-*`, `testdata/errors/5.1-*`.
**Tasks:**
1. `mem.Allocator` is an interface: `Alloc(size, align uintptr) unsafe.Pointer` (zeroed memory, or nil when there is none), `Free(p unsafe.Pointer)`, `Resize(p unsafe.Pointer, oldSize, newSize, align uintptr) unsafe.Pointer` (keeps the content, zeroes what is new, nil when there is no memory, and then the old block is untouched), `FreeAll()`.
2. `runtime.Context` as in §21. The checker knows `context.allocator`, `context.temp`, `context.fate`, `context.cancel`. The last two answer `not implemented yet (step 10.1)` and `(step 20.1)`. `context` alone, or with any other field, is a diagnostic.
3. Reading a field loads it through `ctx`. **Assigning** one (SPEC §11.1): at the first assignment in a function the lowering copies `*ctx` into a hidden local and makes `ctx` point to it for the rest of the function (decide it per function, not per path: a function that contains such an assignment makes the copy at its entry). Functions it calls get the copy; its caller's context is untouched.
4. `mem.Heap() mem.Allocator` returns the heap of the runtime, safe for several threads. On the C library's layer it is `malloc`, `free`, `realloc` and `aligned_alloc` behind `osAlloc`, `osFree`, `osRealloc` in `os_libc.vare`.
5. `runtime.rt0` sets `ctx.Allocator` to the heap before `main.main`. `ctx.Temp` stays nil until 5.5.
**Tests:** a function that swaps `context.allocator` for a counting allocator written in the test program, calls a function that reads it, and the caller still sees the old one after the call; the diagnostics.

### 5.2 `new`, `make`, `free` and `defer`
**Goal:** allocate and free single values and slices, with and without a named allocator.
**Read:** SPEC §7 (`defer`), §11.2, §11.3, O19, P11, P12.
**Files:** `internal/types/builtins.go`, `internal/lower/{alloc.go,defer.go}`, `std/runtime/alloc.vare`, tests, `testdata/run/5.2-*`, `testdata/errors/5.2-*`.
**Tasks:**
1. `new(T)` and `new(T, a)`; `make([]T, n)`, `make([]T, n, cap)`, `make([]T, n, a)`, `make([]T, n, cap, a)`: the last argument is the allocator when its type is `mem.Allocator`. They call `Alloc` with the size and alignment of the type and panic with `out of memory` when it returns nil. With two results (`p, ok := new(T)`, `s, ok := make([]T, n)`) they do not panic. A negative or too large length is a panic.
2. `free(x)` for a pointer and a slice calls `Free` on `context.allocator`; `free(x, a)` on `a`. `free(nil)` and `free` of an empty slice do nothing. Record in SPEC §11.2 that a pointer and a slice do not remember their allocator, so `free` uses `context.allocator` unless one is named.
3. `freeAll(a)` calls `a.FreeAll()`.
4. `defer` (SPEC §7, P11): the deferred call belongs to the innermost block. Its function value and arguments are evaluated at the `defer` statement into hidden locals. The lowering writes the deferred calls, in reverse order, at every way out of the block: its end, `return`, `break`, `continue` (and, from M7, `fail` and `try`), for every block that is left. A `defer` in a loop body runs at the end of each iteration.
5. A panic does not run deferred calls (there is no `recover`).
**Tests:** allocation through a counting allocator, named and from the context; both forms of failure with an allocator that returns nil; `defer` order in nested blocks, in a loop, with `return` in the middle, with arguments that change after the `defer` statement.

### 5.3 Dynamic arrays, `append` and the index checks
**Goal:** `[dynamic]T`.
**Read:** SPEC §5, §11.5, P10, P18, §21.
**Files:** `internal/types/dynamic.go`, `internal/lower/dynamic.go`, `std/runtime/dynamic.vare`, tests, `testdata/run/5.3-*`, `testdata/errors/5.3-*`.
**Tasks:**
1. The type, its zero value (empty, no allocator), `make([dynamic]T, n)`, `make([dynamic]T, n, cap)` and both with an allocator, `len`, `cap`, indexing, `range`.
2. `a = append(a, x)`, `append(a, x, y, z)`, `append(a, s...)` where `s` is a `[]T` or a `[dynamic]T`. The first argument must be a dynamic array and the result must be assigned back to the same variable or field; anything else is a diagnostic (`append: the result must be assigned to its first argument`). Growth: when `len == cap`, the new capacity is twice the old one (at least 4, and at least what is needed), through `Resize` of the allocator the array holds; an array without one takes `context.allocator` first. No memory is a panic.
3. `a[i:j]` gives a `[]T` view. `free(a)` frees through the held allocator and leaves the zero value. `copy(dst, src)` between slices and dynamic arrays.
4. Index checks on every index and slice expression of arrays, slices, dynamic arrays and strings: `panic: index out of range [5] with length 3`, `panic: slice bounds out of range [:9] with capacity 4`. `-no-bounds-check` leaves them out of the lowered form.
5. Changing the length: `a = a[:n]`, with the same dynamic array on both sides and no lower bound, sets its length to `n` (at most its capacity) and keeps its memory and allocator, as Go code does with `s = s[:0]`. Any other assignment of a slice expression to a dynamic array is a diagnostic. Record this in SPEC §5.
**Tests:** growth from empty to a thousand elements through a counting allocator (the number of `Resize` calls is fixed); `append` of a slice of itself; the view after growth still shows the old memory only until `free` (do not print it); the checks with and without the flag (`flags` file); the diagnostics.

### 5.4 Maps
**Goal:** `map[K]V`, read in the order the keys were added.
**Read:** SPEC §5, P16, §21.
**Files:** `std/runtime/map.vare`, `internal/types/map.go`, `internal/lower/map.go`, tests, `testdata/run/5.4-*`, `testdata/errors/5.4-*`.
**Tasks:**
1. `runtime.Map`: a list of entries in insertion order (`hash`, key, value, a "deleted" mark) and an index table of open addressing that holds positions in that list. Everything is one or two blocks from the map's allocator. The key and value sizes, and the key's `Hash` and `Equal` functions, come from a static `MapType` that the lowering writes for each map type.
2. `m[k]` (the zero value when absent), `v, ok := m[k]`, `m[k] = v`, `m[k] += 1`, `delete(m, k)`, `len(m)`, `make(map[K]V)`, `make(map[K]V, a)`, a map literal, `free(m)`. A nil map can be read and ranged; assigning to an element of a nil map variable makes the map with `context.allocator` (SPEC §5). The key type must be comparable.
3. `Hash` (step 4.3 left the `Hash` functions of the descriptions to this step: they are written next to `equalFunc` in `internal/lower/assert.go`, for the key types of the maps of the program and, when a map has keys of an interface type, for every comparable type that goes into an interface): for integers, a fixed multiplicative mix; for strings, FNV-1a 64; for structs and arrays, the fields combined in order; floats hash their bits with +0 and -0 made equal. The seed is always 0: the order and the layout of a map are the same on every run.
4. Growth: when the entries reach three quarters of the index table, or half of the entries are deleted, rebuild both with the deleted entries removed, keeping the order.
5. `range`: by position in the entry list, skipping deleted entries. An entry added during the loop is visited; one deleted before it is reached is not. The iterator holds the number of live entries it has passed and the map's rebuild counter, so that after a rebuild it goes on at the right entry.
6. A float NaN key is never found again and each insert adds an entry, as in Go.
**Tests:** insertion order kept through growth and deletion; a thousand keys of `int`, `string` and a struct; delete and insert during `range`; nil map; the same program prints the same order with every C compiler; no leak (count `Alloc` and `Free` with a counting allocator).

### 5.5 The package `mem`
**Goal:** the allocators of SPEC §11.4, and the temporary allocator.
**Read:** SPEC §11.1, §11.4.
**Files:** `std/mem/{arena.vare,pool.vare,tracking.vare,fixed.vare,fallback.vare,failing.vare,pages.vare,size.vare}`, `std/runtime/{context.vare,os_libc.vare}`, tests, `testdata/run/5.5-*`.
**Tasks:**
1. `mem.KB`, `MB`, `GB`.
2. `mem.NewArena(chunkSize uintptr, backing mem.Allocator = context.allocator) *Arena`: `Allocator()`, `Reset()` (keeps the first chunk), `Destroy()`. `Alloc` bumps a pointer and takes a new chunk (at least `chunkSize`) when the current one is full; `Free` does nothing; `Resize` grows in place when the block is the last one, else allocates and copies; `FreeAll` is `Reset`.
3. `mem.NewPool(buf []byte, blockSize uintptr) Pool` over memory the caller gives (a static array in a kernel): `Allocator()`; `Alloc` returns nil for a size above `blockSize` or when no block is free; `Resize` returns the same block when the new size fits.
4. `mem.NewTracking(backing mem.Allocator = context.allocator) *Tracking`: remembers every live block with its size in a map that uses `backing`; `Live() int`, `Bytes() uintptr`, `Leaks() []Leak` (`Leak{Size uintptr; Route route}`; the route stays empty until step 8.2), `DoubleFrees() int`; freeing an unknown pointer is counted, not passed on. `Destroy()`.
5. `runtime.rt0` makes an arena of 64 KB chunks on the heap as `ctx.Temp`.
6. `mem.NewFixed(buf []byte) Fixed` (SPEC O26), a bump allocator over memory the caller gives, with nothing under it: `Allocator()`, `Reset()`, `Used() uintptr`, `Owns(p unsafe.Pointer) bool`. `Alloc` rounds the next free address up to `align` and returns nil when the block does not fit; `Free` gives the memory back only when the block is the last one, and does nothing otherwise; `Resize` grows or shrinks the last block in place, and for any other block allocates and copies; `FreeAll` is `Reset`. It keeps the start of the last block, so no header is needed.
7. `mem.NewStackFallback(buf []byte, backing mem.Allocator = context.allocator) StackFallback`: a `Fixed` over `buf` and `backing`. `Alloc` asks the `Fixed` and, when that returns nil, `backing`; `Free` and `Resize` go to the one that owns the block (`Owns`), and a `Resize` that no longer fits in the buffer moves the block to `backing`. `FreeAll` resets the buffer only: a block that came from `backing` is freed one by one, and the comment says so.
8. `mem.NewFailing(n int, backing mem.Allocator = context.allocator) Failing`: counts every `Alloc`, and every `Resize` to a larger size, from 0; the ones with a number below `n` go to `backing`, every later one returns nil. A negative `n` never refuses. `Allocator()`, `Allocations() int` (how many were asked for), `Refused() int`. `Free` and `FreeAll` are passed on.
9. `mem.Pages() mem.Allocator` and `mem.PageSize() uintptr`: every block is its own run of whole pages from the system, with its size in a header of one page in front, so that `Free(p)` can give exactly that run back; the block itself starts on a page, which serves every `align` up to the size of a page (a larger one returns nil). `Resize` inside the pages the block has is in place; otherwise new pages, a copy, and the old ones go back. New pages are zero. Behind it, in `os_libc.vare`: `osPageSize()` (`sysconf(_SC_PAGESIZE)`), `osPageAlloc(n uintptr) unsafe.Pointer` (`mmap`, private and anonymous; nil when it fails) and `osPageFree(p unsafe.Pointer, n uintptr)` (`munmap`).
10. The heap and the pages are safe for several threads. None of the others is; their comments say so.
**Tests:** each allocator alone; a program that runs a loop with `freeAll(context.temp)` and shows through a tracking backing allocator that memory does not grow; `Pool` exhaustion; a double free counted. `Fixed`: blocks with every alignment from 1 to 64 lie inside the buffer and do not overlap, the buffer runs out (nil, and `new` with a second result gives `false`), the last block is freed and its memory used again, a block that is not the last is not, `Reset`. `StackFallback`: with a tracking allocator as `backing`, nothing reaches it while the buffer has room, the first block that does not fit does, a `Resize` moves a block out of the buffer with its content, and every block goes back to its owner. `Failing`: the examples of SPEC §11.4 as a program: count the allocations of a function that builds a list, then run it once for every number and show that it returns without a leak each time (a tracking allocator under it). `Pages`: a block starts on a page and is zero, its last byte can be written, 1000 blocks are taken and given back, a `Resize` across a page keeps the content; under `-sanitize`.
**Notes:** if this is too much for one session, finish tasks 1 to 5 as `5.5a` and 6 to 10 as `5.5b` (rule 9).

### 5.6 `clone`
**Goal:** a closure that outlives the function that made it.
**Read:** SPEC §5.2, §21.
**Files:** `std/runtime/closure.vare`, `internal/lower/closure.go`, tests, `testdata/run/5.6-*`.
**Tasks:**
1. `clone(f)` and `clone(f, a)`: `runtime.cloneFunc` reads the list that the first word of `env` points to, allocates one block that holds the allocator, a new `env` struct and a copy of every captured variable, points the new `env` at the copies, and returns `{code, newEnv}`. A function value with a nil `env` is returned as it is.
2. `free(f)` on a function value frees that block through the allocator it holds; on a value that was not cloned it does nothing.
3. A method value clones its receiver the same way.
4. Since step 4.5 the struct behind `env` may end with addresses of the structs of literals inside the cloned one (SPEC §21; the list gives their number). `clone` copies them as they are: a literal that the clone makes and that uses only variables from further out still sees the originals. Test it, and say it in SPEC §5.2.
**Tests:** a function that returns `clone` of a counter closure, called after the maker returned; the clone and the original no longer share the variable; `free`; no leak.

### 5.7 Structs in full
**Goal:** the remaining rules about structs and zero values.
**Read:** SPEC §4.5, §5, §7.1.
**Files:** `internal/types/struct.go`, `internal/lower/struct.go`, tests, `testdata/run/5.7-*`, `testdata/errors/5.7-*`.
**Tasks:**
1. `//vare:packed` on a struct type: no padding (`__attribute__((packed))` in C). Without it, C's layout in the order written; `unsafe.Sizeof`, `Alignof` and `Offsetof` give what the C compiler gives (test it against `sizeof` and `offsetof` in a C driver).
2. `==` on structs and arrays compares field by field through the generated `Equal`, never the padding. Structs as map keys.
3. Field tags are parsed, kept on the type, and ignored (SPEC P34).
4. Anonymous structs, nested composite literals, taking the address of a composite literal (`&T{}` is a pointer to a hidden local; a diagnostic when it is returned directly: `cannot return the address of a local value (use new)`), arrays of structs, struct assignment by value.
**Tests:** layout against C; equality with padding that differs; the diagnostics.

---

## M6: Generics

### 6.1 Generic functions
**Goal:** a function with type parameters, used with type arguments written out.
**Read:** SPEC §5.3, P28, P31.
**Files:** `internal/types/{typeparam.go,instantiate.go,constraint.go}`, tests, `testdata/run/6.1-*`, `testdata/errors/6.1-*`.
**Tasks:**
1. Declarations with type parameters. The body of a generic function is parsed and kept; it is not checked when it is declared.
2. `f[int, string](x, y)`: the checker tells an instantiation from an index by what `f` is. Instantiating: check the number of type arguments, check each against its constraint (task 3), then check a copy of the declaration with the type parameters bound to the arguments, exactly as an ordinary function (P31). The same set of type arguments gives the same instance, checked once.
3. Constraints for now: `any`, `comparable` (Go's definition), and an interface with methods (the type argument must have them).
4. A diagnostic inside an instance is reported once, with a note: `(in f[int, string], used at file:line)`. A generic function that is never used is only parsed.
5. Recursive instantiation is cut off at depth 100 with a diagnostic.
**Tests:** `Max[T]`, `Map[T, U]`, `Contains[T comparable]`, a constraint with a method; the diagnostics (wrong count, constraint not satisfied, an operation the type does not have, shown at the use).

### 6.2 Type sets and working out type arguments
**Goal:** Go's constraints and calls without written type arguments.
**Read:** SPEC §5.3. Go's rules are in the Go specification, "Type constraints" and "Type inference"; only function-argument inference is implemented.
**Files:** `internal/types/{typeset.go,infer.go}`, tests, `testdata/run/6.2-*`, `testdata/errors/6.2-*`.
**Tasks:**
1. Interfaces with type lists: `int | int64`, `~int | ~float64`, mixed with methods, and embedded constraint interfaces (`cmp.Ordered` will be one). Such an interface can be used only as a constraint (a diagnostic otherwise). A type argument satisfies it when it, or with `~` its underlying type, is in the list.
2. Inference: unify each parameter type with the type of its argument (through pointers, slices, dynamic arrays, arrays, maps, function types and instantiated generic types); an untyped constant gives its default type only when nothing else fixes the parameter. What cannot be worked out is a diagnostic: `cannot infer T`. Type arguments may be given partly, from the left.
3. A generic function is not a value: it must be instantiated before it is assigned or passed (`Map[int, string]` is a value).
**Tests:** `slices`-like functions called without type arguments; a slice of a named type against `~[]E`-style constraints written as two parameters (`[S ~[]E, E any]`); the diagnostics.

### 6.3 Generic types
**Goal:** types with type parameters and their methods.
**Read:** SPEC §5.3.
**Files:** `internal/types/generictype.go`, tests, `testdata/run/6.3-*`, `testdata/errors/6.3-*`.
**Tasks:**
1. `type Stack[T any] struct{...}`, `type Pair[K comparable, V any] struct{...}`, generic named types of every kind. `Stack[int]` is a type; two instantiations with identical arguments are identical.
2. Methods: the receiver names the type parameters (`func (s *Stack[T]) Push(v T)`); a method has no type parameters of its own. A method of an instance is checked when it is first used or when the instance is converted to an interface.
3. Recursive generic types (`type Node[T any] struct { next *Node[T] }`); a cycle that would make an infinite type is a diagnostic.
4. An instantiated type satisfies interfaces as any other type.
**Tests:** a stack, a linked list, a pair; a generic type behind an interface; the diagnostics.

### 6.4 Lowering instances
**Goal:** every instance that a program uses is compiled, once.
**Read:** SPEC §8.1 (the name of a generic function in a route), §21.
**Files:** `internal/lower/generic.go`, tests, `testdata/run/6.4-*`.
**Tasks:**
1. The lowering walks the program from `main.main` and the package-level initializers and lowers every function and instance that is reached; what is never reached is not in the program.
2. Symbols of instances: the generic symbol followed by `__` and the type arguments written with letters, digits and `_` (`main_Map__int__string`); when that would clash or be longer than 200 characters, a hash of the type arguments instead.
3. The route name of an instance is the function's name without type arguments (`Map`, `Stack.Push`).
4. `Type.Name` of an instantiated type is as written: `main.Stack[int]`.
**Tests:** a program that uses the same instance from two packages (one copy in the C file: grep the kept C); twenty instances of one function; `println` of values through generic containers; all of `testdata/run/6.*` under the sanitizers.
**Proof:** `6.4-generics.txt` from the program of SPEC §3.10 extended with a `main` that prints the mapped names: it shows the source and the output.

---

## M7: Routes and errors

### 7.1 Frames and the route as text
**Goal:** every function is a step, and the runtime can write the route of the moment.
**Read:** SPEC §8.1, §8.2, §8.5, §21; `reference/errors/AI_GUIDE.md` section 4 and `reference/destiny/SPEC.md` "Concepts" for how names are written.
**Files:** `internal/lower/frame.go`, `std/runtime/{route.vare,panic.vare}`, tests, `testdata/run/7.1-*`.
**Tasks:**
1. The lowering writes one static `FuncDesc` per function compiled from Varemara: `Name` as SPEC §8.1 (`Func`, `Type.Method` without `*`, `Outer.func1`, generic instances without type arguments), `Pkg`, `File`, `Line`.
2. On entry a function sets a hidden local `Frame{Parent: ctx.Route, Fn: &desc}` and stores its address in `ctx.Route`; on every way out (after the deferred calls) it stores `fr.Parent` back **into the context it was given**, also when it works on a copy of the context (step 5.1): the frame is pushed before the copy is made.
3. Not steps, so no frame: functions with `//vare:extern`, the small generated functions of steps 4.2 and 4.5, and the functions of the package `runtime`. Do not leave out any other frame; the optimization of SPEC §8.2 is not done in 0.1.
4. `runtime.routeSteps`: walk the frames from `ctx.Route` outwards and give the steps from the outermost inwards. Handle `BranchFrame` and `PlaceFrame` as §21 says already now, although nothing makes them yet. Walk by recursion or in two passes; allocate nothing.
5. `panic` and the runtime's panics write a second line: `route: main->Game.run->World.Step`.
**Tests:** `testdata/run/7.1-panic-route` (functions, methods with value and pointer receivers, a closure, a generic function, three levels deep; `want.stderr` has the route); a program that returns early from loops and switches inside nested calls and then panics, to show that every way out pops its frame.

### 7.2 Cant functions and `try`
**Goal:** functions that can fail, and the three ways to call them.
**Read:** SPEC §6, §9.1, §21.
**Files:** `internal/types/cant.go`, `internal/lower/cant.go`, tests, `testdata/run/7.2-*`, `testdata/errors/7.2-*`.
**Tasks:**
1. The type `error` in the universe; `nil` is its zero value; `err == nil` and `err != nil`. Two errors are not compared with each other (a diagnostic: `compare err.Tag`).
2. A cant function returns its `error` and writes its results through pointers (§21). A `return` in it gives the results and a nil error. Falling off the end of a cant function without results returns nil.
3. A call of a cant function must be in one of the forms of SPEC §9.1: the operand of `try`; the right side of an assignment or `:=` whose last left side takes the error (`v, err := f()`, `err := f()`, `v, _ := f()`, `_ = f()`); or the expression of `fail` (7.3). Anything else is the diagnostic `the error of f is not used (use try, or assign it)`.
4. `try f(x)`: only inside a cant function (`try in a function without cant`). It evaluates to the results of `f`. When the error is not nil the enclosing function runs its deferred calls, pops its frame and returns that same error.
5. Function values of a `cant` type are called the same way. `cant` is part of the type: assigning a `func()` to a `func() cant` variable is a diagnostic.
6. Until 7.3 a cant function can only pass errors on; test with a runtime helper `runtime.testError() error` that is removed in 7.3.
**Tests:** every call form; `try` in expressions (`a := try f() + try g()`: `f` runs, and when it fails `g` does not); `defer` runs before the error leaves; the diagnostics.

### 7.3 `fail`, tags and the memory of an error
**Goal:** make an error.
**Read:** SPEC §6, §9.2, §9.4, §21, O5, P2, P3; `reference/errors/AI_GUIDE.md` rules R1 to R5.
**Files:** `internal/types/{tag.go,fail.go}`, `internal/lower/fail.go`, `std/runtime/error.vare`, tests, `testdata/run/7.3-*`, `testdata/errors/7.3-*`.
**Tasks:**
1. The tags of a `cant` list are declared by the signature: objects that belong to the function, with the full names of SPEC §6. A tag name used twice in one list, and a tag with the name of a parameter or result, are diagnostics.
2. The type `tag`; a tag is used as a value by its full name from outside the function (`f1.AccountIsEmpty`, `UserRepo.Save.UserAlreadyExists`, `repo.UserRepo.Save.UserAlreadyExists`) and by its bare name inside it. `==` and `!=` on tags; `t.Name` and `t.Func`. The lowering writes one static `Tag` each.
3. `fail Tag("message", key: value, ...)`: the tag must be one of this function's own (`fail: InsertFailed is not in the cant list of Save`); the message must be a constant string; keys are identifiers, each once; a value is a bool, an integer, a float, a string or a tag. One static `Site` per `fail` statement.
4. The lowering stores the metadata values in a hidden local array of `Meta` and calls `runtime.newError(site, metas, n)`. It walks the route, asks `ctx.Allocator` for one block for the record, the steps, the metadata and the bytes of the string values (copied), and returns the pointer. When `ctx.Allocator` is nil or returns nil, it returns the address of the site with the lowest bit set (§21, the reduced error). `Site` and `ErrorRecord` are aligned to 8, so the bit is free.
5. Then the function runs its deferred calls, pops its frame and returns the error.
6. A function with `cant` and tags that has no `fail` for one of them gets a diagnostic: `tag X is declared and never used`.
7. Remove `runtime.testError`.
**Tests:** an error with every kind of metadata value; the same program with `context.allocator = nil` set first (the reduced error still has its tag: test with `err.Tag ==`, which needs only this step); with a `mem.Pool` over a local array as the allocator; the diagnostics.

### 7.4 What an error holds
**Goal:** read an error: its tag, message, metadata and route.
**Read:** SPEC §8.5, §9.3, P7, P8, P19; `reference/errors/errors.go` (`Route`, `HasRoute`, the trimming), `reference/errors/tests/path_test.go`; `reference/destiny/SPEC.md` "Reading" (the table of what matches) and `reference/destiny/path.go`.
**Files:** `internal/types/errmethods.go`, `std/runtime/{error.vare,match.vare}`, tests, `testdata/run/7.4-*`.
**Tasks:**
1. `err.Tag`, `err.Message` (fields, read-only), and the methods of SPEC §9.3 as builtin methods that lower to calls of the runtime with `ctx`: `Int`, `Float`, `Bool`, `String`, `TagOf` (each returns the value and whether the key is there with that type; an integer value is given by `Int` as `int64` and also by `Float`), `Keys() []string` (a view into the record), `Clone(a mem.Allocator = context.allocator) error`.
2. `err.Route(a mem.Allocator = context.temp) route` and `err.Trace(a mem.Allocator = context.temp) string`: the text is written with `a`. Record in SPEC §9.3 that these two default to `context.temp`.
3. **Where the route starts** (SPEC §8.5): the steps of the record without the beginning they share with the route of the reader, compared from the outermost step by `FuncDesc` and branch name. The reader is the function that calls `Route`, `HasRoute` or `Trace`. At least the last step always stays. Then `.` and the tag's name. A reduced error has the one step of its site.
4. **Matching** (`HasRoute(r route) bool`, no allocation): split the pattern at `->` and `.` into names; the route is the list of names of its steps (a method step is two names, type and function) followed by the tag's name; the pattern matches when its names equal a run of consecutive names of the route. The empty pattern matches nothing. Port every row of the table in destiny's `SPEC.md` and every case of destiny's `filter_test.go` and `path_test`-like tests that is about matching.
5. `Trace`: the route, then one line per step: the name, `file:line` of the function, and for the last step `file:line` of the `fail` (P19).
6. Every method on a nil error is a panic: `nil error`.
7. `err.Full() bool` (SPEC O23): false for a reduced error, true otherwise.
8. Port the cases of `reference/errors/tests/path_test.go` and `errors_test.go` that are about `Route`, `HasRoute`, metadata and trimming as test programs. Where the rule of task 3 gives another route than the Go library for a case, stop and tell the user (rule 9).
**Tests:** the ported cases; the route of one error read at three depths; `Keys` order; `Clone` then the original freed.

### 7.5 The life of an error
**Goal:** an error is freed without the programmer writing it, and moved where the spec says.
**Read:** SPEC §9.6, P4, P5.
**Files:** `internal/types/errlife.go`, `internal/lower/errlife.go`, `std/runtime/error.vare`, tests, `testdata/run/7.5-*`, `testdata/errors/7.5-*`.
**Tasks:**
1. A local variable of type `error` is freed (`runtime.freeError`: nothing for nil and for a reduced error; else `Free` on the allocator in the record) at every way out of its block, like a deferred call that runs last.
2. A **move** sets the source variable to nil right after: `fail e`; `return e` as an ordinary result of type `error`; an assignment of the variable to another variable, a field, an element or a package-level variable. Assigning to an error variable that still holds an error frees the old one first.
3. An argument of a call is lent: nothing happens to the variable.
4. `fail e`: `e` is any expression of type `error`; when it is nil the statement does nothing and execution goes on; otherwise the function returns it untouched (after moving it out of its variable, when it is one). `fail f()` with a cant function without results is allowed and means `fail` of its error.
5. `free(err)` frees it now and sets the variable to nil.
6. An `error` that is a field, an element or a package-level variable is never freed automatically.
**Tests:** with a `mem.Tracking` allocator around each case, `Live()` is 0 afterwards: handled and dropped; passed on with `try`; with `fail e`; moved to a field and freed by hand; in a loop that fails a thousand times; cloned by a function that keeps it.

### 7.6 Routes in the source, and `switch` on an error
**Goal:** route literals as values, and errors as the subject of a `switch`.
**Read:** SPEC §8.6, §9.5, O8.
**Files:** `internal/types/route.go`, `internal/lower/route.go`, tests, `testdata/run/7.6-*`, `testdata/errors/7.6-*`.
**Tasks:**
1. The type `route`, a string type: `string(r)` and `route(s)` convert; a `route` is passed where a `route` parameter is, and printed as a string.
2. A route literal with `->` (from the parser): resolve every step to a function or method of the program (the names are those of §8.1, without package names; a name that several packages have matches any of them), and the last element to `Type.Method.Tag`, `Func.Tag` or a plain step. An unknown name is a diagnostic at that name. The literal is a constant of type `route` whose text is the steps joined by `->`, with `.Tag` at the end.
3. Where a `route` is expected, an expression that names one function, method or tag is a route of one step (SPEC §8.6).
4. `switch err { case X, Y: ... }` with an `error` as its subject: a case of type `tag` is `err != nil && err.Tag == X`; a case of type `route` is `err != nil && err.HasRoute(X)`; `case nil` is allowed; cases are tried in order; a nil error takes `default` when there is no `case nil`. No `fallthrough`.
5. The check that a route can happen comes in 7.7; for now every resolvable literal is accepted.
**Tests:** `testdata/run/7.6-challenge`, the program of SPEC §3.1 with the random choice replaced by a package-level counter, run so that it prints all three messages; literals of every form; the diagnostics.

### 7.7 The call graph and the check of routes
**Goal:** a route that the program can never take is a compile error.
**Read:** SPEC §8.6.
**Files:** `internal/routes/{graph.go,check.go}`, tests, `testdata/errors/7.7-*`, `testdata/run/7.7-*`.
**Tasks:**
1. Build the graph of the whole program after checking: a node per function (generic functions once, not per instance). Edges `A -> B` when: `A` calls `B` directly; `A` calls a method of an interface that `B` satisfies with that method; `A` calls a function value and `B` has that function type and is used as a value somewhere; `A` uses `B` as a function value (`B` may then be run by a function that is not a step); and, from 9.1, `A` calls `here()` and `B` is called inside a `resume` block.
2. Check every route literal with `->`: each neighbouring pair must be an edge; when a tag ends it, the tag must belong to the last step. A function that is not a step never appears.
3. A step may also be a name that `branch` gives (from 10.2): then accept it when some `branch` call has that constant name, and accept any name directly below a function that calls `branch` with a name that is not constant. Leave the hook; 10.2 fills it.
4. The diagnostic names the broken pair: `route: f4 never calls f1`.
5. The check never rejects a route that can happen: when in doubt (function values, interfaces), there is an edge.
**Tests:** `testdata/errors/7.7-*` for a missing edge, a wrong tag owner, a reversed pair; `testdata/run/7.7-*` with routes through an interface, a function value, a closure and a generic function that must be accepted.

### 7.8 Tags of interface methods
**Goal:** `Reader.Read.EOF`.
**Read:** SPEC §9.2 (the last rule), §3.8, O5.
**Files:** `internal/types/ifacetag.go`, `internal/lower/ifacetag.go`, tests, `testdata/run/7.8-*`, `testdata/errors/7.8-*`.
**Tasks:**
1. An interface method may list tags after `cant`. They are objects that belong to the interface method: `Reader.Read.EOF`.
2. Such a tag cannot be used with `fail` (a diagnostic). As a case of a `switch` on an error, or compared with `err.Tag`, it is true when the error's tag has the same name and belongs to a method of that name of a type that satisfies the interface. The lowering writes, for every interface tag that the program uses, a static list of the tags it stands for, and the comparison walks it (`runtime.tagIn`).
3. In a route literal an interface method is not a step; the real method is.
4. A method that satisfies the interface need not have the tag.
**Tests:** the program of SPEC §3.8 with a `File`-like type and a buffer type behind `Reader`, and a `Copy` that stops at `EOF` of either; a third type whose `Read` has no `EOF`; the diagnostics.

### 7.9 `varemara cant`
**Goal:** read what a function can't do without reading its code.
**Read:** SPEC §16.1; `reference/destiny/draw.go` for the drawing.
**Files:** `internal/routes/tree.go`, `cmd/varemara/cant.go`, tests with golden output.
**Tasks:**
1. `varemara cant [dir] <Func>`: `Func` is written as in a route (`UserService.CreateUser`); when several packages have it, ask for `pkg.Func`.
2. The tree: the function; below it its own tags in brackets, in the order of its `cant` list; then every function it can pass an error on from (a call that is the operand of `try`, or whose error reaches a `fail e`), each with its own subtree. A call through an interface shows the interface method and below it every method that satisfies it (SPEC's example in §3.8). A function that is already on the path from the root is drawn once more with `(recursive)` and not expanded.
3. Draw with the characters of destiny's `String()` (`├──`, `└──`, `│`).
4. `-routes` prints instead every route from the function to a tag, one a line, as text that can be pasted into a test.
**Tests:** golden outputs for the programs of 7.6 and 7.8 and for a recursive one.
**Proof:** `7.9-cant.txt`: the command `varemara cant testdata/run/7.8-reader Copy` and its output, the tree of SPEC §3.8.

### 7.10 The first two examples
**Goal:** the tour's error examples run as written.
**Read:** SPEC §3.1, §3.2.
**Files:** `testdata/run/7.10-service/`, `docs/implemented-proofs/`.
**Tasks:**
1. `7.10-service`: the program of SPEC §3.2 made complete: a fake database behind an interface, the service, and a `main` that prints the route, the tag, the message and the metadata of each failure, and `err.Trace()`.
2. Take the tour files of steps 1.7 and 2.5 that now check off the waiting list.
3. Run every program of `testdata/run/7.*` once more with `-sanitize` under both C compilers and read the output for leaks: an error that is not freed is a bug of step 7.5.
**Proof:** `7.10-challenge.txt` (`scripts/proof.sh 7.10-challenge testdata/run/7.6-challenge -keep`): the source of SPEC §3.1, the C of `f2` with its frame and the passed-on error, and the three messages with their traces.

---

## M8: Tests

### 8.1 `testing` and `varemara test`
**Goal:** tests written in Varemara.
**Read:** SPEC §15, §16.1; `reference/go/src/testing/testing.go` for the output format only.
**Files:** `std/testing/testing.vare`, `internal/build/test.go`, `cmd/varemara/test.go`, `std/runtime/{jump.vare,os_libc.vare}`, `internal/e2e/vtest_test.go`, `testdata/vtest/8.1-*`.
**Tasks:**
1. Files that end in `_test.vare` belong to the package only under `varemara test`. A test is `func TestXxx(t *testing.T)`.
2. `varemara test [flags] [dir]` builds a program from the package, its test files and a generated `main` that calls `testing.Main` with the list of tests in source order (file name, then position), runs it, and passes its exit code on. `-run <text>` runs the tests whose name contains the text. `-v` prints every test.
3. `testing.T`: `Errorf`, `Error`, `Fatalf`, `Fatal`, `Logf`, `Log`, `Failed`, `Name`, `Run(name string, f func(t *testing.T)) bool`. Formatting uses a small formatter inside `testing` until `fmt` exists (verbs `%s %d %v %q %t %x %f`; step 11.18 replaces it with `fmt`).
4. `Fatalf` ends the test at once: `runtime.jumpSave` and `runtime.jump` (on the C library's layer `setjmp` and `longjmp`, declared with `//vare:extern` and called directly by the function that must stay alive). The runner saves before each test; `Fatalf` jumps back, and the runner puts `ctx.Route` back to its own frame. Deferred calls of the test do not run after `Fatalf`; its comment says so.
5. Output as `go test`: with `-v`, `=== RUN   TestX` and `--- PASS: TestX`; always `--- FAIL: TestX` followed by the lines of `Errorf` and `Logf` with `file:line:` in front; then `PASS` and `ok  <package>` or `FAIL`. Exit code 1 when a test failed.
6. A panic in a test ends the run with exit code 2, as any panic.
7. `internal/e2e` runs `varemara test` over every directory of `testdata/vtest` and over every package of `std` that has tests, with every backend; a directory with a file `want-fail` must fail, with the lines of that file in its output.
**Tests:** passing tests; a failing one (`want-fail`); `Fatalf` in a helper two calls deep; `Run` with subtests; `-run`.

### 8.2 Leaks
**Goal:** a test that leaks memory fails, and says which route allocated it.
**Read:** SPEC §15, O14.
**Files:** `std/testing/leak.vare`, `std/mem/tracking.vare`, `std/runtime/route.vare`, `testdata/vtest/8.2-*`.
**Tasks:**
1. `runtime.captureRoute(a mem.Allocator) []Step`-like helper for the library: the steps of the caller's route, stored with `a`. `mem.Tracking` records it for every block (with its backing allocator) when made with `NewTracking(backing, true)`.
2. The runner gives every test a new `mem.Tracking` over the heap as `context.allocator` and a fresh temporary arena. After the test: `freeAll(context.temp)`, then every block still live is a failure `leak: 48 bytes, TestX->World.Step->Orc.die->Loot.drop`, with the route starting at the test function; equal routes are one line with a count. A double free or a free of an unknown pointer is a failure with the route of the `free`.
3. A test that ended with `Fatalf` is not checked for leaks.
4. `varemara test -no-leak-check` turns it off.
**Tests:** a leak one, two and three calls deep (`want-fail` with the routes); a double free; a clean test; a test that leaks an error by storing it in a package-level variable.

### 8.3 Every tag has a test
**Goal:** `varemara test` fails when a tag was never asserted with its route.
**Read:** SPEC §15, O14; `reference/destiny/AI_GUIDE.md`, the part about the ledger.
**Files:** `std/testing/ledger.vare`, `std/runtime/match.vare`, `internal/build/test.go`, `testdata/vtest/8.3-*`.
**Tasks:**
1. In a test build, `HasRoute` and a route case of a `switch` on an error call `runtime.markTag(tag)` when they are true **and** the pattern names more than the tag: it has at least one `->`, or the error's whole route as read is a single step.
2. The generated `main` gives `testing.Main` the list of every tag of every `cant` list of the package under test (not of its test files, not of other packages).
3. After the last test, when no `-run` was given and no test failed: every tag that was never marked is listed (`untested tags:` and one full tag name a line, sorted), and the run fails. `-no-ledger` turns it off.
4. An interface tag is not in the list; the tags it stands for are.
**Tests:** a package with three tags of which one is untested (`want-fail` lists it); the same with the test added; a test that asserts only `.Tag` (does not count).

### 8.4 The tests of `rm4n0s/errors`
**Goal:** the library's own tests, as far as they apply, pass in Varemara.
**Read:** `reference/errors/tests/errors_test.go`, `path_test.go`, `tests/crash2`, `examples/challenge/main.go`.
**Files:** `testdata/vtest/8.4-errors-port/`.
**Tasks:**
1. Port every test that is about tags, messages, metadata, routes, `HasRoute`, trimming and the challenge. Keep Go's test names. A test about something that SPEC §9.7 or §20 says is gone (`NewErr`, `SetMetadata`, `Is`, JSON until 10.4) is left out; list each with its reason in `testdata/vtest/8.4-errors-port/PORT.md`.
2. `async_test.go` waits for step 9.6.
3. Where a ported test fails because Varemara's rule differs and SPEC §20 does not list the difference, stop and tell the user.
**Done when:** the ported tests pass, `PORT.md` counts ported and left-out tests, and the standard checks pass.

---

## M9: Threads

### 9.1 Places: `here` and `resume`
**Goal:** carry a route to a later moment.
**Read:** SPEC §8.4, §21, P9; `reference/destiny/SPEC.md` "Paths" (the rows `Fork` and `Here`).
**Files:** `internal/types/place.go`, `internal/lower/place.go`, `std/runtime/place.vare`, `internal/routes/graph.go`, tests, `testdata/run/9.1-*`, `testdata/errors/9.1-*`.
**Tasks:**
1. The type `place`; `nil`; `here()` and `here(a)` return a `Place` (§21) with the steps of the current route, made with the allocator; `RootIndex` is the index of the step whose frame is `ctx.FateRoot`, or the one a `PlaceFrame` on the way hands down, or -1. `free(p)`.
2. `resume p { ... }`: a nil place is a panic. The block runs with a hidden local `PlaceFrame{Place: p}` as `ctx.Route`, on a copy of the context whose `FateRoot` is nil; the old route is back after the block on every way out (`break`, `continue`, `return`, `fail`, `try`).
3. `runtime.routeSteps` and the error functions already read through a `PlaceFrame`: now test it.
4. The call graph gets the edges of 7.7 task 1 for `here` and `resume`.
**Tests:** the event queue of SPEC §3.5: an error made inside `resume` has the route of the place followed by the handler; a place used twice; freed; `resume` inside `resume`; the diagnostics.

### 9.2 The thread layer and functions that are not steps
**Goal:** the part of the layer to the system that threads need, on the C library.
**Read:** SPEC §12, §16.6, P30.
**Files:** `std/runtime/{os_libc.vare,thread.vare}`, `internal/types/directive.go`, `internal/build/cc.go`, tests.
**Tasks:**
1. In `os_libc.vare`, behind functions that step 15.1 will write again for Linux: `osThreadStart(fn unsafe.Pointer, arg unsafe.Pointer) bool` (`pthread_create`, detached), `osThreadExit()`, a mutex (`osMutexInit/Lock/Unlock/Destroy` over a block that holds a `pthread_mutex_t`; ask `sizeof` through a tiny C helper compiled into the prelude: `vr_sizeof_mutex()`), a condition variable (`osCondInit/Wait/Signal/Broadcast/Destroy`), `osYield`.
2. The builder passes `-pthread` to the C compiler.
3. `//vare:nostep` on a package clause, accepted only under `std/`: no function of the package gets a frame. Put it on `thread` and `sync` when they come; `runtime` is built in.
4. `runtime.threadMain`: the function a new thread starts in. It builds the thread's `Context` (allocator, fate and cancel copied from the starter; a new temporary arena on the heap; `Route` pointing to a `PlaceFrame` of the starter's place; `FateRoot` nil), runs the function it was given, destroys the arena and frees the place.
5. The heap of step 5.1 is safe for several threads already (`malloc`). Say in the comment of every other allocator of `mem` that it is not.
**Tests:** Go tests that the directive is refused outside `std/`; the thread functions are tested through step 9.3.

### 9.3 The package `thread`
**Goal:** `thread.Start`, `Join`, `Detach`.
**Read:** SPEC §12.1, §12.3, §3.5, O9, O10.
**Files:** `std/thread/thread.vare`, `std/thread/thread_test.vare`, `testdata/run/9.3-*`.
**Tasks:**
1. `Start(f func() cant, a mem.Allocator = context.allocator) *Thread cant StartFailed`: one block from `a` for the `Thread` (its state, a mutex and a condition variable for `Join`, the error) and for `clone(f, a)`; `here(a)` for the starter's place; then `osThreadStart`. When that fails, free everything and `fail StartFailed`.
2. The thread runs the clone, stores the error it returns in the `Thread`, and wakes a waiting `Join`.
3. `Join() error`: waits, frees the clone, the place and the `Thread`, returns the error (moved to the caller). Calling it twice is a panic.
4. `Detach()`: the thread frees everything itself when it ends, and frees its error.
5. `thread` is `//vare:nostep`: the route of what the thread does continues with the steps of the function that called `Start`, then the closure (`Service.Run->Service.Run.func1->...`).
6. A program that ends while threads run just ends.
**Tests:** the program of SPEC §3.5 (the route in `want.txt`); ten threads joined in order; an error from a thread read after `Join` on the main thread with its full route; `Detach`; no leak after `Join` (tracking allocator made safe by a mutex in the test).

### 9.4 The package `sync`
**Goal:** Go's `sync` and `sync/atomic`, without channels.
**Read:** SPEC §12.2; `reference/go/src/sync/{mutex.go,rwmutex.go,waitgroup.go,once.go,cond.go,oncefunc.go}` and `reference/go/src/sync/atomic/{doc.go,type.go}` for the API and the documented behaviour, not for the implementation.
**Files:** `std/sync/*.vare`, `std/sync/atomic/*.vare`, `internal/lower/atomic.go`, `internal/cgen/atomic.go`, tests.
**Tasks:**
1. `sync/atomic`: the functions (`AddInt32`, `LoadInt64`, `StoreUint32`, `SwapPointer`, `CompareAndSwapInt64` and the rest of Go's list) and the types (`Int32`, `Int64`, `Uint32`, `Uint64`, `Uintptr`, `Bool`, `Pointer[T]`). The functions are known to the lowering and become atomic operations of the lowered form; the C backend writes them with the `__atomic_*` builtins of gcc and clang, sequentially consistent.
2. `sync.Mutex` (`Lock`, `Unlock`, `TryLock`), `RWMutex`, `WaitGroup` (`Add`, `Done`, `Wait`, `Go(f func())`, which starts a thread), `Once` (`Do`), `OnceFunc`, `OnceValue[T]`, `Cond` (`NewCond`, `Wait`, `Signal`, `Broadcast`), built on the layer's mutex and condition variable. The zero value of each works, as in Go: the system object is made at first use (guard that with an atomic flag). A type that holds a system object has `Free()`; say in `PORT.md` that Go has none.
3. `sync.Map` and `sync.Pool` are left out (`PORT.md`).
4. The package is `//vare:nostep`.
**Tests:** port Go's tests of these types that do not depend on goroutine scheduling or the race detector (`mutex_test.go`, `once_test.go`, `waitgroup_test.go`, `atomic_test.go` in part); a counter raised by eight threads with a mutex and with atomics.

### 9.5 Channels
**Goal:** `sync.Chan[T]`, `Select`, `TrySelect`.
**Read:** SPEC §12.2, P15. Go's behaviour of channels is in the Go specification, "Channel types", "Send statements", "Receive operator", "Select statements".
**Files:** `std/sync/chan.vare`, `std/sync/chan_test.vare`.
**Tasks:**
1. `NewChan[T](size int, a mem.Allocator = context.allocator) *Chan[T]`: a ring buffer of `size` elements (one slot for `size` 0), a mutex, condition variables for "not full" and "not empty", a counter of waiting receivers for the hand-over of an unbuffered channel.
2. `Send(v T)` (a send on a closed channel is a panic), `Recv() (T, bool)`, `Close()` (twice is a panic), `Len()`, `Cap()`, `Free()`.
3. An unbuffered channel: `Send` returns only after a receiver took the value.
4. `SendCase(v T) Case`, `RecvCase(into *T) Case`, `Select(cases ...Case) int`, `TrySelect(cases ...Case) int`. `Select` locks the channels of its cases in the order of their addresses, takes the first case in the list that can go, and otherwise waits on one condition variable that every channel of the cases signals (each channel keeps a list of waiting selects). A receive case on a closed, empty channel can go; `Case.Ok()` then says false. `Select` with no cases blocks for ever.
5. The route rule: none of this is a step.
**Tests:** producer and consumer with buffered and unbuffered channels (the sum received is printed, not the order); close while a receiver waits; `Select` over two channels of different types; `TrySelect` on empty channels; a ping-pong of 10,000 messages finishes.

### 9.6 Routes across threads
**Goal:** the promise of O9 holds, and the rest of the errors tests is ported.
**Read:** `reference/errors/async.go`, `reference/errors/tests/async_test.go`, `reference/errors/AI_GUIDE.md` rule R7.
**Files:** `testdata/vtest/9.6-async-port/`, `testdata/run/9.6-*`, `internal/e2e/run_test.go`.
**Tasks:**
1. Port `async_test.go`: every case that hands work to a goroutine becomes `thread.Start` or `sync.WaitGroup.Go`, and the expected routes stay as they are in Go, with `func1` names where the closure is the same. A case about `AsyncRecover` is left out (no `recover`). Count both in `PORT.md`.
2. Errors of several threads: collect them into a `[dynamic]error` under a mutex (each `Clone`d or moved), and read the route of each on the main thread.
3. A thread started inside a thread: the route has both parents.
4. The harness gains a file `tsan` in a test directory: such a program is also built with `-fsanitize=thread` (clang) and must run clean. Mark the programs of 9.3 to 9.6.
**Proof:** `9.6-thread-route.txt`: the program of SPEC §3.5 and its output with the route `Service.Run->Service.Run.func1->Service.worker->Service.load.LoadFailed`.

---

## M10: Outcomes

### 10.1 `grows`, `grow` and `context.fate`
**Goal:** the statement that records an outcome, and where it records.
**Read:** SPEC §6, §10.1, §10.2, §10.4, §21, O6, O16; `reference/destiny/SPEC.md` "Growing", "Nil tree".
**Files:** `internal/types/grow.go`, `internal/lower/grow.go`, `std/destiny/{tree.vare,grow.vare}` (a first, small version), tests, `testdata/run/10.1-*`, `testdata/errors/10.1-*`.
**Tasks:**
1. The tags of a `grows` list are objects of the function, like those of `cant` (7.3), with the same full names. One name cannot be in both lists.
2. `grow Tag(key: value, ...)`: the tag must be in this function's `grows` list; values as for `fail`; one static `Site` (with an empty message). A `grows` tag with no `grow` statement is a diagnostic.
3. `context.fate` has the type `*destiny.Tree`; a package that reads or assigns it, or has a `grow`, imports `destiny` without writing it (the builder adds it). Assigning it also stores the address of the current function's frame in `ctx.FateRoot`.
4. Lowering of `grow`: `if ctx.Fate != nil { ...evaluate the values into a hidden Meta array...; destiny.grow(ctx.Fate, site, metas, n) }`. The values are not evaluated when the fate is nil.
5. `runtime.leafSteps`: the steps from `ctx.FateRoot` (that frame included) to the current function; when `FateRoot` is nil and the route passes a `PlaceFrame`, from the place's `RootIndex`; when there is no root at all, the whole route.
6. `destiny.NewTree(a mem.Allocator = context.allocator) *Tree`, `(*Tree).Free()`, the unexported `grow`, `Len()`, and for now `Leaves() []*Leaf` with `Leaf{Tag string; Tick int}` and `(*Leaf).Route(a = context.temp) route`. A leaf copies its metadata into the tree's memory. One mutex guards the tree.
7. `-no-fate` (SPEC §10.4): `grow` statements are checked and then left out of the lowered form. `varemara test` refuses the flag (tag `NoFateInTest`).
**Tests:** the `Orc.hurt` example of SPEC §3.4 with a `main` that prints the routes of the leaves; a nil fate with a value expression that would print (it must not); the root when a test sets the fate against when the frame function does; `-no-fate` (a `flags` file; the tree stays empty); the diagnostics.

### 10.2 `branch`
**Goal:** a name in place of a function that calls itself.
**Read:** SPEC §8.3, §21; `reference/destiny/SPEC.md` "Paths" (the row `Branch` and its consequences), `reference/destiny/branch_test.go`.
**Files:** `internal/types/builtins.go`, `internal/lower/branch.go`, `std/runtime/route.vare`, `internal/routes/check.go`, tests, `testdata/run/10.2-*`.
**Tasks:**
1. `branch(name string)`: pushes a hidden local `BranchFrame` (its `First` set when it is the first `branch` of this function call) as `ctx.Route`. It stays until the function returns.
2. Each `branch` call in the source has one hidden frame, so a call that ran twice in one function call would need two: `branch` may not stand inside a loop (`branch in a loop: move the loop body into a function`). Record this rule in SPEC §8.3.
3. Errors and leaves read the names through `routeSteps` (already done in 7.1).
4. Fill the hook of 7.7 task 3.
**Tests:** port the cases of `branch_test.go`: a tree of nodes walked by one recursive function reads `Root->Fight->Strike`; `branch` twice in one function gives `Guard->Chasing`; an error under a branch has the names in its route; the diagnostic.

### 10.3 The tree
**Goal:** destiny's tree as a data structure: paths stored once, leaves in order, ticks.
**Read:** SPEC §10.3; `reference/destiny/SPEC.md` "Concepts", "Growing", "Ticks", "Memory", "Concurrency"; `reference/destiny/{destiny.go,path.go}`.
**Files:** `std/destiny/{tree.vare,path.vare,leaf.vare}`, tests.
**Tasks:**
1. Paths are interned: a table from the hash of the steps (`FuncDesc` addresses and branch names) to a `Path` that holds the steps; a leaf holds a pointer to its path. Names are turned into text only when asked.
2. `Leaf{Tag string; TagFunc string; Tick int}` with `Route`, `HasRoute`, and the metadata getters of an error (`Int`, `Float`, `Bool`, `String`, `Keys`).
3. `Tick() int`, leaves in the order they grew, `Leaves()`, `Len()`.
4. Everything works on a nil `*Tree` as destiny's "Nil tree" section says.
5. Safe for several threads: one mutex.
**Tests:** port `destiny_test.go` as far as it is about growing, order, ticks, nil trees and paths shared by leaves; `race_test.go` as a program with threads under the thread sanitizer.

### 10.4 The shape of a type, and the core of `encoding/json`
**Goal:** write and read plain data as JSON without reflection.
**Read:** SPEC P17, P34, §5.1, §21; `reference/go/src/encoding/json/{encode.go,decode.go,scanner.go}` for the format rules (what is escaped, how numbers are written, how a struct field is named).
**Files:** `std/runtime/shape.vare`, `internal/lower/shape.go`, `std/encoding/json/{encode.vare,decode.vare,scanner.vare,json_test.vare}`.
**Tasks:**
1. `runtime.Shape`, reached from `Type.Shape`: the kind; for a pointer, slice, dynamic array and array the element `*Type` (and the length); for a map the key and value types; for a struct the fields (`Name`, the JSON name and `omitempty` from the tag, `Offset`, `*Type`, whether it is exported). The lowering writes it as constant data for every type that is converted to `any` anywhere in a program that imports `encoding/json` (or, later, `fmt`), and for everything such a type contains. Programs cannot name `Shape`; only the standard library can.
2. A value in an `any` already carries its `*Type` (§21): `json` reads the shape from there. For `Unmarshal` the `any` holds a pointer, and the shape of what it points to is the element of the pointer's shape.
3. `json.Marshal(v any, a mem.Allocator = context.allocator) []byte cant Unsupported` and `json.Unmarshal(data []byte, v any, a mem.Allocator = context.allocator) cant Syntax, UnmarshalType, NotAPointer`, with Go's signatures: walk the shape. Go's rules for field names, unexported fields, `omitempty`, `-`, string escaping (with HTML escaping on, as Go's `Marshal`), numbers (floats written as Go writes them: with a private copy of `strconv`'s shortest formatting, which step 11.9 replaces by the package), nil slices as `null`, maps with string keys in the map's order (Go sorts keys; **sort them too**, so that the output equals Go's).
4. `Unmarshal` allocates strings, slices, maps and pointed-to values with `a`; its comment says what the caller must free, and `json.Free(v any, a mem.Allocator = context.allocator)` (not in Go) frees everything `Unmarshal` allocated for the value that `v` points to, by walking the shape.
5. `json.Valid`, and `json.RawMessage` as a `[]byte` that is copied as it is.
6. An interface, a function or a channel inside `T` is the failure `Unsupported` (the tag names the field in its metadata).
**Tests:** port the cases of `encode_test.go` and `decode_test.go` that use plain structs, slices, maps, numbers and strings; round trips; no leak after `json.Free`.

### 10.5 Reading a tree
**Goal:** destiny's questions that return values.
**Read:** `reference/destiny/SPEC.md` "Reading" up to the filters; `reference/destiny/{destiny.go,draw.go,utils.go}` and their tests.
**Files:** `std/destiny/{read.vare,draw.vare}`, tests.
**Tasks:** `HasRoute(r route) bool`, `Routes(a) []route`, `Counts(a) map[route]int`, `TagCounts(a) map[string]int`, `CountsBy(key string, a) map[string]int` (a value as the text that `Dump` would write for it), `Find(r route, a) []*Leaf`, `String(a) string` (the drawing, with `x<n>` for repeated leaves and sorted metadata keys). Every function that returns new memory has the allocator parameter with the default `context.allocator`, except `String`, whose default is `context.temp`. Matching is `runtime`'s (7.4).
**Tests:** port `destiny_test.go`, `utils_test.go` and `dump_test.go`'s drawing cases for these functions, with the expected trees as they are in Go.

### 10.6 Filters and questions about whole games
**Goal:** the rest of destiny's reading API.
**Read:** `reference/destiny/SPEC.md` "Reading" (the filters, `Sequels`, `Never`, `Ends`); `reference/destiny/{filter.go,ask.go}` and their tests.
**Files:** `std/destiny/{filter.vare,ask.vare}`, tests.
**Tasks:** `Only`, `Without`, `Tagged`, `Where(key string, values ...any)` (values compared as the JSON that `Dump` writes), `During`, `Around`, `First`, `Last`, `Filter(keep func(*Leaf) bool)`; `Ends(ends ...route) (missing, extra []route)`, `Never(routes ...route) []route` (with no arguments: every tag of every `grows` list of the program, a list the lowering writes as constant data), `Sequels`, `SequelCounts`, `Sequel.Ticks`. A filter returns a new tree made with `a mem.Allocator = context.allocator`, which the caller frees with `Free`.
**Tests:** port `filter_test.go` and `ask_test.go` whole.

### 10.7 `Dump` and `Load`
**Goal:** a tree is written to a file and read back, in the format of the Go package.
**Read:** `reference/destiny/SPEC.md` "Memory, and dumping to disk"; `reference/destiny/json.go`, `dump_test.go`.
**Files:** `std/destiny/{json.vare,dump.vare}`, tests, `testdata/vtest/10.7-compat/`.
**Tasks:**
1. `TreeJson`, `PathJson`, `LeafJson`, `StackFrame` with Go's field names, so that the JSON is the same.
2. `Dump(w io.Writer) cant DumpEncodeFailed, DumpWriteFailed` writes one line and forgets the leaves, as the Go package; `Load(r io.Reader, a = context.allocator) *Tree cant LoadDecodeFailed`; `ToJson`, `FromJson`. `io.Writer` and `io.Reader` do not exist yet: declare the two interfaces in a small `std/io/io.vare` now, with Go's signatures and `cant EOF` on `Read`; step 11.10 completes the package.
3. A loaded leaf has its tag and route as text; matching works on text for such leaves.
4. Compatibility: `testdata/vtest/10.7-compat/` holds two recordings made by the Go package (write a small Go program under `internal/destinycompat/` that makes them with `reference/destiny` and commit its output, not the reference). Varemara loads them and answers the same questions with the same results; and a recording that Varemara dumps is loaded by the Go program (a Go test that runs only when `reference/destiny` exists).
**Tests:** port `dump_test.go`; the two compatibility tests.

### 10.8 The tape
**Goal:** go back to any moment of a recording.
**Read:** `reference/destiny/SPEC.md` "The tape" (all of it); `reference/destiny/tape.go`, `tape_test.go`.
**Files:** `std/destiny/tape.vare`, tests.
**Tasks:** `(*Tree).Start(v any)` and `(*Tree).Input(v any)` (they turn `v` into JSON at once, with the tree's allocator), `Takes`, `TakeAt`, `Take.First`, `Take.Last`, `(*Take).ReadStart(into any) bool cant TapeDecodeFailed`, `(*Take).ReadInput(tick int, into any) bool cant TapeDecodeFailed`, `(*Take).Diverged(replay *Tree) *Divergence`; equal inputs of ticks that follow each other stored once; the tape in `Dump`, `Load`, `ToJson`, `FromJson`. A value that JSON cannot hold is the failure `TapeEncodeFailed`, kept and reported as the Go package does.
**Tests:** port `tape_test.go` whole.

### 10.9 `varemara grows`, the ledger for outcomes, and destiny's remaining tests
**Goal:** outcomes have the tools that errors have.
**Read:** SPEC §15, §16.1; `reference/destiny/AI_GUIDE.md` (the ledger, R13).
**Files:** `cmd/varemara/grows.go`, `internal/routes/tree.go`, `std/testing/ledger.vare`, `testdata/vtest/10.9-*`, `testdata/run/10.9-game/`.
**Tasks:**
1. `varemara grows [dir] <Func>`: the tree of every function reachable from `Func` (by any call, not only `try`) that has `grows` tags, drawn like `varemara cant`; `-routes` lists them.
2. The ledger of 8.3 also demands every `grows` tag: `Tree.HasRoute`, `Find`, `Only`, `Ends` and `Leaf.HasRoute` mark the tag that their pattern ends with, under the same condition (the pattern names more than the tag).
3. Port what is left of destiny's tests (`fork_test.go` as `thread.Start` and `here`/`resume` cases; `bench_test.go` is left out).
4. `testdata/run/10.9-game`: a small deterministic game without graphics (a grid, a player driven by a fixed list of inputs, two orcs with a behaviour tree walked by one recursive function with `branch`, a quest, a door opened by an event handled one tick later through `here` and `resume`). It records with a tape, dumps to a buffer, loads it back, replays to a tick and prints `Diverged` (nil), the drawing of the tree, and `TagCounts`.
**Proof:** `10.9-game.txt`: the game's output: the drawn tree with routes such as `World.Step->Orc.think->Root->Fight->Strike` and the door's route that carries its cause.

---

## M11: Library, tier 1

Every step of this milestone except 11.1 and 11.27 is "a step of the library" (see Conventions): it ports one package of Go with the seven points listed there. A step below says only what is special about its package. Port in this order; a package uses only packages of earlier steps.

### 11.1 The porting kit
**Goal:** what every library step needs, once.
**Read:** SPEC §17.1, §17.2, P26; AGENTS.md "Port, don't invent".
**Files:** `third_party/go/LICENSE`, `NOTICE`, `std/README.md`, `std/PORT-TEMPLATE.md`, `cmd/portcheck/` (Go), tests.
**Tasks:**
1. Copy `reference/go/LICENSE` to `third_party/go/LICENSE` and add to `NOTICE`: "The standard library under std/ is ported from the Go standard library, Copyright (c) 2009 The Go Authors, BSD 3-Clause, see third_party/go/LICENSE." Every ported file starts with Go's copyright comment followed by "Ported to Varemara from Go <version>, <path>."
2. `std/README.md`: the conventions of SPEC §17.1 in ten lines, then a table of packages (path, tier, Go version, exported names ported / left out, number of tests).
3. `std/PORT-TEMPLATE.md`: the headings of a `PORT.md` ("Left out", "Changed", "Errors and their tags", "Memory": which functions allocate and what the caller frees).
4. `go run ./cmd/portcheck <import path>`: reads the Go package from `reference/go/src` with `go/parser` and the Varemara package with the project's own parser, and prints every exported name of Go that is neither in the Varemara package nor named in its `PORT.md`, and every function whose Go version returns a string, slice or map and whose Varemara version has no `mem.Allocator` parameter and no "does not allocate" note in `PORT.md`. Exit code 1 when it prints anything. A library step is done only when `portcheck` is silent for its package.
5. Two more conventions, recorded in SPEC §17.1: where a `...` parameter keeps the allocator from being last, a second function with the suffix `In` takes the allocator first (`fmt.SprintfIn(a, format, args...)`); a Go type with a method `Error() string` becomes a tag whose metadata has that type's fields.
**Tests:** `portcheck` on a fake pair of packages under `testdata/portcheck/`.

### 11.2 `unicode/utf8`
**Port from:** `reference/go/src/unicode/utf8/`.
**Notes:** nothing allocates. `AppendRune(p []byte, r rune) []byte` becomes `AppendRune(p [dynamic]byte, r rune) [dynamic]byte`: this is the rule for every Go function that appends to a slice it was given. Replace `runtime.decodeRune` of step 4.6 by a call of this package only if that makes no import cycle; otherwise keep both and say so in `PORT.md`.

### 11.3 `unicode`
**Port from:** `reference/go/src/unicode/` (`letter.go`, `graphic.go`, `digit.go`, `casetables.go`, `tables.go`).
**Notes:** `tables.go` is 8,000 lines of data: convert it with a small Go program, `cmd/portcheck/gentables` (reads the Go file with `go/parser`, writes `std/unicode/tables.vare`), and commit the result as a generated file with a header that says how to make it again. The range tables are package-level variables with composite literals: they must be constant data in the program, not built at start (check in the kept C that each is a variable with its values written out, with no statement for it in the function that starts the package). Step 10.5 did this for every package-level literal of constants (`internal/lower/static.go`, SPEC §16.5), which took the sanitized clang build of `internal/strconv` from 60 seconds to 19; a table that this step finds is still filled by code has a part that `staticValue` does not know, and gets a case there and a row in `TestStatic`. (Done: the address of a variable of a package, `nil` and a slice literal with nothing in it are data since this step, and Go's maps from a name to a table are sorted arrays with `Lookup` and `LookupAlias`, `docs/QUESTIONS.md` 55.)

### 11.4 `unicode/utf16`
**Port from:** `reference/go/src/unicode/utf16/`.
**Notes:** `Encode` and `Decode` allocate: allocator parameter.

### 11.5 `math/bits`
**Port from:** `reference/go/src/math/bits/`.
**Notes:** port the plain Go bodies; they are the reference for both backends. Functions that Go panics in (`Div` overflow) panic here too.

### 11.6 `math`
**Port from:** `reference/go/src/math/` (the `.go` files without an architecture suffix; skip `*_asm.go` and stubs, keep the pure Go implementation of each function).
**Notes:** `Float64bits` and its family need a builtin for the standard library that reinterprets bits (`unsafe` pointer cast is enough). Results must equal Go's to the last bit: port the tests' tables (`all_test.go`) and compare with `==` or Go's own tolerance functions, as Go's tests do. `math/cmplx` is not ported (no complex numbers).

### 11.7 `cmp` and `slices`
**Port from:** `reference/go/src/cmp/`, `reference/go/src/slices/` (`slices.go`, `sort.go`, `zsortordered.go`, `zsortanyfunc.go`).
**Notes:** every function of `iter.go` is left out (no iterators). A function that returns a longer or new slice (`Insert`, `Grow`, `Clone`, `Concat`, `Repeat`, `AppendSeq`...) works on `[dynamic]E` or takes an allocator: decide per function by what Go's does, list each in `PORT.md`. Functions that only read or reorder (`Index`, `Sort`, `BinarySearch`, `Reverse`, `Equal`, `Compact` returning a shorter view) take and return `[]E` views. Constraints `~[]E` stay.

### 11.8 `maps`
**Port from:** `reference/go/src/maps/maps.go`.
**Notes:** `Keys`, `Values`, `All`, `Collect`, `Insert` use iterators in Go: `Keys(m, a) []K` and `Values(m, a) []V` return slices here, in the map's order; the rest of `iter.go` is left out. `Clone(m, a)`, `Copy`, `DeleteFunc`, `Equal`, `EqualFunc` are kept.

### 11.9 `strconv`
**Port from:** `reference/go/src/strconv/` (and `internal/strconv` if Go's version keeps the code there; follow the imports).
**Notes:** `ParseInt`, `ParseUint`, `ParseFloat`, `ParseBool`, `Atoi`, `Unquote` are cant functions with the tags `Syntax` and `Range` (Go's `ErrSyntax`, `ErrRange`); `NumError`'s fields `Func` and `Num` are metadata. `Itoa`, `FormatInt`, `FormatFloat`, `Quote` allocate; the `Append...` forms take `[dynamic]byte`. Float parsing and formatting must give Go's results exactly: port Eisel-Lemire, Ryu and the slow paths as they are, and all of `atof_test.go`, `ftoa_test.go`. Then make `runtime.printFloat` (3.4) and `json` (10.4) use `strconv`. **Since step 10.4** `std/internal/strconv` holds the conversions of floats (`ftoa`, `atof`, `decimal`, `uscale`, `pow10tab`, with their tests) and `AppendInt` and `AppendUint`, as `encoding/json` needed them: port the rest of the package around that part, and replace `parseInt` and `parseUint` of `std/encoding/json/text.vare`.

### 11.10 `io`
**Port from:** `reference/go/src/io/` (`io.go`, `multi.go`, `pipe.go`), replacing the small file of step 10.7.
**Notes:** `Reader.Read(p []byte) int cant EOF`; `Writer.Write(p []byte) int cant`. `EOF`, `ErrUnexpectedEOF`, `ErrShortWrite`, `ErrShortBuffer`, `ErrNoProgress`, `ErrClosedPipe` are tags of the function or interface method that reports them; a caller asks through the interface tag (step 7.8). `ReadAll(r, a) []byte`; `Copy`, `CopyN`, `CopyBuffer` use a buffer from `context.temp`. `Pipe` uses `sync`. `io/ioutil` is not ported.

### 11.11 `bytes`
**Port from:** `reference/go/src/bytes/`, with `reference/go/src/internal/bytealg/` (the `_generic.go` files and `bytealg.go`) as `std/internal/bytealg`.
**Notes:** `Buffer` holds a `[dynamic]byte` and has `Free()`; `NewBuffer(buf [dynamic]byte)`. Functions that return new bytes (`ToUpper`, `Repeat`, `Join`, `Replace`, `Split` and its family, `Fields`, `Clone`, `Map`) take an allocator; `Split` returns a slice of views into the input, and only the outer slice is new. `Reader` does not allocate. Packages under `std/internal/` can be imported only by packages under `std/` (the builder checks it; add the check).

### 11.12 `strings`
**Port from:** `reference/go/src/strings/` (and `internal/stringslite`).
**Notes:** as `bytes`. `Builder` has `Free()`, and `String()` returns a view of its buffer that is valid until the builder changes or is freed (say so); `strings.Clone(s, a)` makes a copy. Add `strings.Concat(a mem.Allocator, parts ...string) string` (not in Go; the replacement of `+`, SPEC §5) and `strings.Free(s string, a mem.Allocator = context.allocator)`, which frees a string that a function of this package made. `Replacer` waits for step 19.14. `strings.Title` is left out (deprecated in Go).

### 11.13 `sort`
**Port from:** `reference/go/src/sort/`.
**Notes:** `Sort`, `Stable`, `Slice`, `SliceStable`, `Search` and the typed helpers. `Slice(x any, less func(i, j int) bool)` uses reflection in Go to swap: here it is `Slice[S ~[]E, E any](x S, less func(i, j int) bool)`. The closure passed to it is the stack closure of SPEC §5.2.

### 11.14 `bufio`
**Port from:** `reference/go/src/bufio/` (`bufio.go`, `scan.go`).
**Notes:** `NewReader(r, a)`, `NewReaderSize`, `NewWriter`, `NewScanner` take an allocator for their buffer and have `Free()`. `Scanner.Text()` returns a view valid until the next `Scan`, as `Bytes()` is in Go (Go copies; say so in `PORT.md`); `ReadString(delim, a)` allocates. Tags: `BufferFull`, `NegativeCount`, `TooLong` and the others of Go's `Err...` list.

### 11.15 Files in the layer to the system, and `os`
**Port from:** `reference/go/src/os/` (`file.go`, `file_posix.go`, `file_unix.go`, `dir.go`, `dir_unix.go`, `env.go`, `error.go`, `getwd.go`, `path.go`, `proc.go`, `stat_linux.go`, `tempfile.go`, `types.go`, `types_unix.go`), for the API and behaviour; the system calls below it are written new.
**Notes:**
1. Extend `std/runtime/os_libc.vare` with `open`, `close`, `read`, `write`, `pread`, `pwrite`, `lseek`, `fstat`, `stat`, `lstat`, `mkdir`, `rmdir`, `unlink`, `rename`, `getdents64` or `readdir`, `getcwd`, `chdir`, `ftruncate`, `fsync`, `getenv`/`environ`, `getpid`, `exit`, and `errno`. Each has one Varemara function `osXxx` that returns the result and the error number; step 15.3 writes them again with system calls. Linux numbers and struct layouts only; other systems are later work.
2. `os.File` with `Open`, `Create`, `OpenFile`, `Read`, `Write`, `ReadAt`, `WriteAt`, `Seek`, `Close`, `Stat`, `Sync`, `Truncate`, `ReadDir`, `Name`; `Stdin`, `Stdout`, `Stderr`; `ReadFile(name, a)`, `WriteFile`, `Mkdir`, `MkdirAll`, `Remove`, `RemoveAll`, `Rename`, `Stat`, `Lstat`, `ReadDir(name, a)`, `Getwd(a)`, `Chdir`, `Getenv`, `LookupEnv`, `Environ(a)`, `Args`, `Exit`, `Getpid`, `TempDir`, `MkdirTemp`, `CreateTemp`, `FileInfo`, `FileMode`, `DirEntry`.
3. Tags: `NotExist`, `Exist`, `Permission`, `Closed`, `Invalid`, `DeadlineExceeded` kept for 20.1, and `Failed` for every other error number. Each failing function has its own (they are tags of functions); the metadata has `op`, `path` and `errno`, as Go's `PathError`. `os.IsNotExist(err)` and its family test the tag's name.
4. `*os.File` satisfies `io.Reader`, `io.Writer`, `io.Closer`, `io.Seeker`; its `Read` fails with `EOF` at the end.
5. Left out: processes (`StartProcess`, `Process`: step 19.11), signals, `user`, links and permissions beyond `Chmod`, `fs.FS` (19.10), pipes.
**Tests:** Go's `os_test.go` cases for the kept functions, in a temporary directory that the test removes.

### 11.16 `path` and `path/filepath`
**Port from:** `reference/go/src/path/`, `reference/go/src/path/filepath/` (`path.go`, `path_unix.go`, `match.go`, `symlink.go` left out), and `internal/filepathlite`.
**Notes:** `Clean`, `Join`, `Split`, `Dir`, `Base`, `Ext`, `Abs`, `Rel` allocate when Go's do; `Match` fails with `BadPattern`. `filepath.WalkDir(root, fn)`: `fn` is `func(path string, d os.DirEntry) bool cant`, where returning false skips a directory (Go's `SkipDir` error value). `Walk` and `Glob(pattern, a)` are kept.

### 11.17 `time`
**Port from:** `reference/go/src/time/` (`time.go`, `format.go`, `format_rfc3339.go`, `zoneinfo.go`, `zoneinfo_read.go`, `zoneinfo_unix.go`, `sleep.go` and `tick.go` for the API).
**Notes:** the layer gets `clock_gettime` (real and monotonic) and `nanosleep`. `Time`, `Duration`, `Month`, `Weekday`, `Now`, `Since`, `Until`, `Unix`, `Date`, arithmetic, comparison, `Format(layout, a)`, `AppendFormat`, `Parse` (tags for its errors), `Location`, `UTC`, `Local` (read from `/etc/localtime`, loaded once), `LoadLocation` from `/usr/share/zoneinfo`. `Sleep`. `Timer`, `Ticker`, `After`, `AfterFunc`, `Tick` use one timer thread started at first use and `*sync.Chan[Time]` for `C`; they have `Stop` and `Free`. A `Time` holds a pointer to a `Location` that lives for the whole program.
**Tests:** `format_test.go`, `time_test.go` (arithmetic, calendar), `zoneinfo_test.go` for UTC and two fixed zones; timer tests with generous margins, printing nothing that depends on timing.

### 11.18 `fmt`: printing
**Port from:** `reference/go/src/fmt/` (`doc.go`, `print.go`, `format.go`, `errors.go` left out).
**Notes:**
1. `Print`, `Println`, `Printf`, `Fprint`, `Fprintln`, `Fprintf`, `Sprint`, `Sprintln`, `Sprintf` (with `context.allocator`), `SprintIn`, `SprintlnIn`, `SprintfIn` (allocator first), `Tprintf(format, args...)` (with `context.temp`, not in Go), `Append`, `Appendf`, `Appendln` on `[dynamic]byte`; `Stringer`, `GoStringer`, `Formatter`, `State`. `Errorf` does not exist (SPEC P6).
2. Go's `printValue` walks values with `reflect`. Here: a type switch for the basic types and the interfaces above, then `runtime.Shape` (step 10.4) for pointers, structs, arrays, slices, dynamic arrays and maps. The lowering writes a `Shape` for every type that is converted to `any` anywhere in a program that imports `fmt`. Output must equal Go's for every verb and flag, including `%v`, `%+v`, `%#v`, `%T`, `%p` (print `0x...` but never test its value), widths, precision, `%[n]`, and Go's `%!verb(type=value)` texts for mistakes. Maps print with sorted keys, as Go.
3. An `error` argument prints its message with `%v` and `%s`, and its message followed by `Trace()` with `%+v` (as `rm4n0s/errors`). A `tag` prints its full name; a `route` prints as a string.
4. The printer's buffer comes from `context.temp` for the `Print` and `Fprint` families.
5. Replace the small formatter of `testing` (8.1) by `fmt`.
**Tests:** port `fmt_test.go`'s big table (`fmtTests`) for every row whose value can exist in Varemara; count the rows left out by reason (complex numbers, channels, reflection values).

### 11.19 `fmt`: scanning
**Port from:** `reference/go/src/fmt/scan.go`.
**Notes:** `Sscan`, `Sscanf`, `Sscanln`, `Fscan`, `Fscanf`, `Fscanln`, `Scan`, `Scanf`, `Scanln`, `Scanner`, `ScanState`. Arguments are pointers in `...any`; the type switch over pointer types replaces reflection; a pointer to a type that is not in the switch and has no `Scanner` fails with `BadType`. A scanned string is allocated with `context.allocator`; say so.
**Tests:** `scan_test.go`'s tables.

### 11.20 `log`
**Port from:** `reference/go/src/log/log.go`.
**Notes:** `Logger`, `New`, `Default`, the `Print`, `Fatal` and `Panic` families, flags, prefixes, `SetOutput`, `Writer`. Added, and listed in `PORT.md` as not from Go: `log.Error(msg string, err error)` and `(*Logger).Error`, which write one line of JSON with the time, the message and the error as an object with the keys `Tag`, `Message`, `Route`, `Metadata` and `StackFrames` (the keys of `ErrorJson` in `reference/errors/errors.go`), and the type `log.ErrorJson` with `Route()` and `HasRoute(r route)`, which `encoding/json` reads such a line into. This is the "replay a failure from a log" of `rm4n0s/errors`; port its test `TestReproduce...` pattern from the README as a test.

### 11.21 `flag`
**Port from:** `reference/go/src/flag/flag.go`.
**Notes:** `FlagSet`, `Bool`, `Int`, `String`, `Duration` and the `...Var` forms, `Parse`, `Args`, `Usage`, `Value`. `Func` takes a `func(string) cant`. Parse errors are tags (`Help`, `BadSyntax`, `NotDefined`, `BadValue`).

### 11.22 `math/rand`
**Port from:** `reference/go/src/math/rand/` (`rand.go`, `rng.go`, `exp.go`, `normal.go`, `zipf.go`).
**Notes:** the same numbers as Go for the same seed (`rand.New(rand.NewSource(1))`): port `rng.go` with its table as it is, and the first values of each function into the tests. The top-level functions use a source seeded from the clock unless `Seed` was called. `Shuffle` takes a closure. `math/rand/v2` is not ported.

### 11.23 `container/list`, `container/heap`, `container/ring`
**Port from:** `reference/go/src/container/`.
**Notes:** make them generic: `list.List[T]`, `ring.Ring[T]`, `heap.Interface` as it is and the functions `heap.Push[T]`, `heap.Pop[T]` without `any`. Nodes come from an allocator kept by the container (`list.New[T](a)`), and it has `Free()`. List the change of every signature in `PORT.md`.

### 11.24 `hash` and its small packages
**Port from:** `reference/go/src/hash/` (`hash.go`), `hash/crc32` (`crc32.go`, `crc32_generic.go`), `hash/crc64`, `hash/adler32`, `hash/fnv`.
**Notes:** the tables of `crc32` are built at first use into memory that lives for the program (`sync.Once`), as in Go. `hash/maphash` is left out. Test vectors from Go's tests.

### 11.25 `encoding/binary`
**Port from:** `reference/go/src/encoding/binary/` (`binary.go`, `varint.go`).
**Notes:** `ByteOrder`, `LittleEndian`, `BigEndian`, `NativeEndian`, the `Uint16`..`PutUint64` and `Append...` families, varints. `Read`, `Write` and `Size` use reflection in Go: here they keep Go's signatures (`data any`) and walk `runtime.Shape` (step 10.4; `encoding/binary` is one more package for which the lowering writes shapes), accepting fixed-size numbers, arrays, slices and structs of them; anything else fails with `InvalidType`.

### 11.26 `encoding/hex`, `encoding/base64`, `encoding/base32`
**Port from:** `reference/go/src/encoding/hex/`, `base64/`, `base32/`.
**Notes:** `EncodeToString(src, a)`, `DecodeString(s, a)`; the streaming encoders and decoders; `hex.Dump(data, a)` and `Dumper`. Tags: `InvalidByte`, `Length`, `CorruptInput`.

### 11.27 Tier 1 together
**Goal:** the library as a whole holds.
**Tasks:**
1. `varemara test std/...` accepts the pattern `...` and runs the tests of every package below a directory.
2. Run all tier 1 tests with gcc and clang, plain and under `-sanitize`; fix what fails.
3. `go run ./cmd/portcheck` is silent for every tier 1 package; `std/README.md` has every row filled.
4. Three programs under `testdata/run/11.27-*` that use many packages together: a word counter over a file (os, bufio, strings, sort, fmt), a table printer (strconv, fmt widths, time formatting with a fixed time), a small config reader with flags (flag, os, strings, strconv, fmt), each with `want.txt`.
**Done when:** all of the above, and the standard checks pass.

---

## M12: 0.1

### 12.1 Programs that use C
**Goal:** call a C library from Varemara, through the C backend.
**Read:** SPEC §14.1, §14.2, P23.
**Files:** `internal/build/{cfiles.go,cc.go}`, `internal/types/directive.go`, `std/c/c.vare`, `testdata/run/12.1-*`.
**Tasks:**
1. `//vare:link <flags>` on a package clause: the flags are given to the C compiler at the link step. Flags that are not `-l...`, `-L...` or `-pthread` are refused (tag `LinkFlagRefused`).
2. `.c` and `.h` files in a package directory are compiled with the program (`-std=c11 -O2`, without `-Werror`: they are not the compiler's output) and linked. `.h` files are for those `.c` files only.
3. A struct is given to C by pointer; check P23 for every `//vare:extern` declaration (done in 3.4) and give a diagnostic that says so for a struct parameter.
4. The package `c`: `c.String(s string, a mem.Allocator = context.temp) *byte` (a copy with a zero byte), `c.GoString(p *byte) string` (a view up to the zero byte), `c.Free(p unsafe.Pointer)` (C's `free`), `c.Malloc(n uintptr) unsafe.Pointer`, `c.Errno() int32`.
5. A C callback into Varemara needs `//vare:export`, which comes in 17.2; until then the diagnostic says so.
6. `//vare:include` (SPEC §14.5, O24): for a package that has it, the builder writes `<work>/<pkg>_glue.c`: the includes, then for every `//vare:extern` function of the package a function `vr_x_<symbol>` with the declared parameters and result that returns the call of the real one, and for every `//vare:extern` variable a definition `const <type> vr_v_<symbol> = NAME;`. It is compiled with `-Wall -Wextra -Wconversion -Werror`. The C backend calls `vr_x_...` and reads `vr_v_...` instead of the plain names. An error of the C compiler in the glue file is turned into a diagnostic at the Varemara declaration it belongs to (map the line of the glue file back; keep the C compiler's own text after it).
**Tests:** `testdata/errors/12.1-include-*`: a declaration with one argument too few, one with `int32` where the header has `int64_t` as a parameter, one with `*int32` where the header has `char *`; `testdata/run/12.1-include`: constants of a header read through `//vare:extern` variables. `testdata/run/12.1-clib`: a package with a small `counter.c` and `counter.h` (declared with `//vare:include "counter.h"`) (a struct, functions that take and return numbers, pointers and C strings, one that fails with a code) and a Varemara wrapper that turns the code into `fail` with the code in the metadata; a program that links `-lm` and calls `cos`.

### 12.2 The examples
**Goal:** the tour of SPEC §3 as real programs that people can run.
**Read:** SPEC §3. Every example starts with a comment that says what it shows and how to run it, and uses only what the spec defines.
**Files:** `examples/{challenge,service,memory,outcomes,threads,interfaces,closures,generics}/`, each with `main.vare`, tests where it has logic, and a `README.md` of a few lines.
**Tasks:** one example per section 3.1 to 3.5 and 3.7 to 3.10, complete and with `math/rand` where the spec has it. `outcomes` is the game of step 10.9 moved here, with its tests of routes. Every example is also a directory of `testdata/run` through a symbolic link or a list in the harness, with a `want.txt` (seed fixed).
**Proof:** `12.2-examples.txt`: the output of `varemara run examples/challenge` and `varemara test examples/service`.

### 12.3 The guide and the README
**Goal:** a person or an AI assistant can write Varemara from the repository alone.
**Read:** `reference/errors/AI_GUIDE.md` and `reference/destiny/AI_GUIDE.md` as the models of tone and form.
**Files:** `README.md`, `docs/AI_GUIDE.md`, `docs/GUIDE.md`, `docs/docs_test.go`.
**Tasks:**
1. `README.md`: why (three short paragraphs: Go's simplicity, Odin's memory, routes for errors and outcomes), a first program, how to build the compiler and run a program, the state of the project (0.1: the C backend; what 0.2 brings), links.
2. `docs/GUIDE.md`: the language for somebody who knows Go: every difference, each with a small example, in the order of SPEC §4 to §15.
3. `docs/AI_GUIDE.md`: the rules an assistant breaks without being told, numbered, each with a wrong and a right example: memory (who frees what, `defer free`, the temporary allocator, views), errors (`cant` lists, `fail` only in the function that fails, `try`, never ignore, `Clone` to keep), routes in tests (the whole route, every tag), outcomes (`grows`, the frame function sets `context.fate`, `branch`), closures (valid while the variables are), threads, a checklist.
4. `docs/docs_test.go` extracts every code block marked `vare` from the three files and checks that it compiles (blocks marked `vare,fragment` are wrapped in a function first; blocks marked `vare,wrong` must not compile).
**Done when:** the test passes and the standard checks pass.

### 12.4 Release 0.1
**Goal:** version 0.1.0.
**Tasks:**
1. `varemara version` prints `varemara 0.1.0` and the backends it has.
2. Run the standard checks, all of `testdata`, all of `std`, the examples. Read `docs/IMPLEMENTED.md` from the top and list every follow-up that is still open at the end of this entry.
3. Add `docs/RELEASES.md` with what 0.1 has and has not (no native backend, Linux only, tier 1 of the library).
4. Commit, merge, tag `step-12.4` and `v0.1.0`, publish the milestone (rule 14).

---

## M13: Native: first programs

From here on there are two backends. The rule of AGENTS.md holds for every step: what a program does is defined by SPEC §7.1 and §21; when the backends differ, find out from the spec which one is wrong.

### 13.1 Executable files
**Goal:** write a static ELF executable for Linux on x86-64 from bytes.
**Read:** SPEC §16.4, P24, P25. The format is in the System V ABI ("ELF-64 Object File Format") and `man 5 elf`; `/usr/include/elf.h` has the constants (reading it is allowed).
**Files:** `internal/obj/{elf.go,exe.go}` and tests.
**Tasks:**
1. `obj.Image{Text, ROData, Data []byte; BSS uint64; Entry uint64 (an offset into Text); Symbols []Symbol{Name string; Section int; Offset, Size uint64}}` and `WriteExecutable(w io.Writer, img *Image, opts ExeOptions) error`.
2. Layout: the ELF header and the program headers at the start of the file; three `PT_LOAD` segments, each starting on a 4 KB page: text (read, execute), read-only data (read), data and bss (read, write); `PT_GNU_STACK` without execute. The base address is `0x400000` unless `opts.Base` says otherwise. `Addr(section, offset)` gives the address something will have, for the backend to resolve references before writing.
3. Section headers for `.text`, `.rodata`, `.data`, `.bss`, `.symtab`, `.strtab`, `.shstrtab`, so that `objdump -d` and `gdb` show function names (P25).
4. Errors of the compiler: `ExeWriteFailed`.
**Tests:** an image whose text is the 12 bytes of `mov eax, 60; mov edi, 42; syscall` (write them as a byte literal with a comment): the test writes the file, makes it executable, runs it under `timeout` and expects exit code 42. A second image that writes a string from `.rodata` with the `write` system call. When `readelf` exists, `readelf -hlS` must not warn. Skip the run tests on a machine that is not Linux on x86-64, and say so in the test's skip message.

### 13.2 The instructions of x86-64
**Goal:** turn an instruction with its operands into bytes.
**Read:** the Intel manual's volume 2 is the truth for encodings. Go's own assembler is under `reference/go/src/cmd/internal/obj/x86/` (`asm6.go`), but it is hard to read: use it to look one thing up, not as a model. Verify every encoding against GNU `as`.
**Files:** `internal/native/amd64/{reg.go,operand.go,enc.go,insts.go}` and tests, `internal/native/amd64/testdata/enc.golden`.
**Tasks:**
1. Operands: `Reg` (the sixteen 64-bit registers and their 32, 16 and 8-bit forms, `xmm0` to `xmm15`), `Mem{Base, Index Reg; Scale uint8; Disp int32; RIPRel bool; Sym string}`, `Imm`, `Label`.
2. `Buf` collects bytes, and `Fixup`s for what is not known yet (a 32-bit relative reference to a label or a symbol, an absolute 64-bit address).
3. Encode, with REX, ModRM, SIB and displacement chosen as short as possible, for the widths 8, 16, 32 and 64 where they exist: `mov` (register, memory, immediate; `movabs`), `movzx`, `movsx`, `movsxd`, `lea`, `add`, `sub`, `and`, `or`, `xor`, `cmp`, `test`, `neg`, `not`, `inc`, `dec`, `imul` (two and three operands), `mul`, `div`, `idiv`, `cdq`, `cqo`, `shl`, `shr`, `sar` (by `cl` and by an immediate), `push`, `pop`, `call` (relative and through a register or memory), `ret`, `jmp`, every `jcc`, every `setcc`, every `cmovcc`, `xchg`, `lock` with `xadd`, `cmpxchg`, `add`, `or`, `and`, `xor`, `mfence`, `pause`, `rep movsb`, `rep stosb`, `syscall`, `nop`, `int3`, `ud2`; SSE2: `movsd`, `movss`, `movq`, `movd`, `movaps`, `addsd`, `subsd`, `mulsd`, `divsd`, `sqrtsd` and their `ss` forms, `ucomisd`, `ucomiss`, `cvtsi2sd`, `cvtsi2ss`, `cvttsd2si`, `cvttss2si`, `cvtsd2ss`, `cvtss2sd`, `xorpd`, `xorps`, `andpd`, `andps`.
4. Special cases that bite: `rsp` and `r12` as a base need a SIB byte; `rbp` and `r13` as a base need a displacement; `spl`, `bpl`, `sil`, `dil` need a REX prefix; `ah`, `bh`, `ch`, `dh` are not supported at all (a compiler error with the tag `BadOperand`).
**Tests:** a table of at least 400 instructions (every mnemonic, every operand shape, every register as base and as index, the special cases) with the expected bytes in `enc.golden`. A second test, which runs only when `as` and `objdump` are installed, writes the same instructions as a GNU assembler file (`.intel_syntax noprefix`), assembles it, and compares the bytes with the encoder's: the golden file is made from this once and then read by a person. Never write expected bytes from memory.

### 13.3 The assembler
**Goal:** `.s` files in Varemara's own syntax (SPEC §14.3).
**Read:** SPEC §14.3, P22.
**Files:** `internal/asm/{lex.go,parse.go,asm.go}` and tests, `internal/asm/testdata/*.s` with golden hex dumps. Record the syntax in SPEC §14.3 as you fix it.
**Tasks:**
1. One statement a line; `//` starts a comment. `name:` is a label; a label that starts with `.` is local to the last ordinary label.
2. Instructions: the mnemonics of step 13.2, the destination first, registers by their usual names, immediates as Go's integer literals, memory as `[base + index*scale + disp]` with an optional size word before it (`byte`, `word`, `dword`, `qword`), a symbol as `[rel name]` for RIP-relative data and a bare name for a jump or call target.
3. Directives: `.text`, `.rodata`, `.data`, `.bss`, `.section name`, `.global name`, `.byte`, `.word`, `.long`, `.quad` (numbers or symbols), `.ascii`, `.asciz`, `.zero n`, `.align n`.
4. The result is `asm.Object{Sections map[string][]byte; Symbols; Relocs}` with relocations for references to symbols the file does not define.
5. Mistakes in a `.s` file are diagnostics with file, line and column, like those of a `.vare` file.
**Tests:** golden dumps for files that use every directive and operand form; a file with ten kinds of mistakes and its diagnostics; the assembler's bytes for a file equal the encoder's for the same instructions.

### 13.4 The native backend: integers, calls and control flow
**Goal:** machine code for the part of the lowered form that needs neither floats nor values larger than a register.
**Read:** SPEC §7.1, §16.4, §21, P24. The System V AMD64 ABI, "Function Calling Sequence", for the registers of arguments and what a function must keep.
**Files:** `internal/native/{native.go,link.go}`, `internal/native/amd64/{gen.go,call.go,frame.go}` and tests.
**Tasks:**
1. **Deliberately simple code** (SPEC §16.4): every local, parameter and hidden temporary has a slot in the function's stack frame; an expression is computed into `rax` (with `rcx`, `rdx`, `r10`, `r11` as scratch and the machine stack for the left side of a binary operation while the right side is computed); nothing is kept in a register across a statement. No pass over the code tries to improve it.
2. A frame: `push rbp; mov rbp, rsp; sub rsp, N` with `N` rounded so that `rsp` is a multiple of 16 at every call; the red zone is never used.
3. Calls (P24): the context in `rdi`; further number and pointer arguments in `rsi`, `rdx`, `rcx`, `r8`, `r9`, then on the stack from right to left; a single number or pointer result in `rax`. (Floats and larger values come in 14.2 and 14.3.)
4. Statements and expressions of the lowered form for integers of every width, booleans and pointers: loads and stores of the right width with sign or zero extension, arithmetic with wraparound by the width, the shift and division rules of SPEC §7.1 written out as instructions (compare the count with the width; test the divisor for zero and for -1), comparisons, `If`, `Loop`, `Break`, `Continue`, `Block`, `Return`, `Panic`.
5. Globals and constant data are addressed relative to `rip`, and calls are relative: the code does not depend on where it is loaded.
6. `native.Compile(p *lower.Program) (*obj.Image, error)`: generate every function, lay out text and data, resolve the fixups, and fail with the tag `UndefinedSymbol` (naming it) for a reference that nothing defines. Functions written in assembly (step 13.5) are objects of step 13.3 joined in here.
7. Field and element addresses, struct and array copies with `rep movsb`, zeroing with `rep stosb`.
**Tests:** Go tests that compile small lowered programs and run them through a start-up stub written as bytes in the test (it calls the function and exits with the low byte of its result): arithmetic at the edges of every width, the rules of §7.1, loops, recursion (`fib(20)`), eight arguments, struct copies.

### 13.5 The Linux layer: start, `write`, `exit`
**Goal:** the runtime on system calls, enough for the first programs.
**Read:** SPEC §16.6, P21.
**Files:** `std/runtime/{os_linux.vare,sys_linux_amd64.s,start_linux_amd64.s}`, `internal/build/layer.go`; rename `os_libc.vare` files where needed.
**Tasks:**
1. **Which files belong to a build.** A file whose name ends in `_libc.vare`, `_linux.vare` or `_freestanding.vare` belongs only to the build with that layer; one that ends in `_amd64.s` (or `_linux_amd64.s`) only to that processor (and layer). The builder chooses the layer: `linux` for a native build of a program without C, `libc` for every build through C and for a native build of a program that uses C (step 16.2), `freestanding` for that target. Record the rule in SPEC §4.1 and §16.6. Rename the existing `os_libc.vare`.
2. `sys_linux_amd64.s`: `runtime.rawSyscall6(n, a1, a2, a3, a4, a5, a6 uintptr) uintptr`, which puts the arguments where the kernel wants them (`rax`, `rdi`, `rsi`, `rdx`, `r10`, `r8`, `r9`), runs `syscall` and returns `rax` (a negative number is minus the error number). It is declared in Varemara with `//vare:extern`.
3. `start_linux_amd64.s`: `_start`: clear `rbp`, read `argc` and the address of `argv` from the stack, align the stack, make room for a zeroed `Context`, call `runtime.rt0`. It is the entry of the executable.
4. `os_linux.vare`: `osWrite`, `osExit` (`exit_group`), `osPageSize`, `osPageAlloc` and `osPageFree` (`mmap`, `munmap`; what `mem.Pages` of step 5.5 stands on), and `osAlloc`, `osFree`, `osRealloc` as the simplest thing that is correct: every block is its own `mmap` with its size in a header (step 15.2 writes the real heap).
5. The environment variable of step 3.4 (`VAREMARA_PRINT_FD`) is read from the strings after `argv` on the initial stack.
**Tests:** come with step 13.6.

### 13.6 `-backend native`, and the harness with two backends
**Goal:** `hello` runs with no C compiler involved, and every test program from now on is compared between the backends.
**Read:** SPEC §16.1, §16.3, O17.
**Files:** `internal/build/native.go`, `cmd/varemara/build.go`, `internal/e2e/run_test.go`, `scripts/proof.sh`.
**Tasks:**
1. `-backend native`: load, check, lower, `native.Compile`, assemble the `.s` files of the packages, `obj.WriteExecutable`. No other program is started: a test runs the build with an empty `PATH` and it must succeed.
2. The harness builds every program of `testdata/run` with the native backend too, and demands the same standard output, standard error lines and exit code as `want.*` (and so as the C backend). A program that the native backend cannot build yet has a file `skip-native` that names the step that will remove it. Add that file now, with the right step, to every existing program that needs it; a build that fails with the tag `NativeNotYet` (give the generator that error for every construct it lacks, naming the construct) makes this easy to find. A program without the file must pass.
3. `scripts/proof.sh` gets `-disasm <symbol>`: with the native backend it adds `objdump -d` of that one function to the proof.
4. `-keep` keeps the executable's image parts and a listing of symbols and addresses.
**Tests:** `3.4-hello`, the integer programs of `3.5-*` and every other program of M3 that uses no floats and no value larger than a register: all without `skip-native`.
**Proof:** `13.6-hello-native.txt`: `scripts/proof.sh 13.6-hello-native testdata/run/3.4-hello -backend native -disasm main_main`, run with an empty `PATH` for the build: the source, the disassembly of `main_main` with its frame and the call of the print function, and `hello`.

---

## M14: Native: the language

Each step of this milestone ends by taking `skip-native` off the programs it makes pass. A program that then differs from the C backend is a bug to fix in this step, not a file to put back.

### 14.1 Data: strings, slices, structs as values
**Goal:** values larger than a register.
**Read:** SPEC §16.4, §21, P24.
**Files:** `internal/native/amd64/{aggregate.go,call.go}`, tests.
**Tasks:**
1. P24 in full: a parameter that is not a number or a pointer is passed as the address of a copy that the caller made in its own frame; a result that is not a number or a pointer, and every result of a function with several, is written through a pointer the caller gives (the lowered form already does this for several results; do it here for a single large one). The callee may change its copy.
2. More than six register arguments go on the stack; keep `rsp` aligned.
3. Function values: `call` through `code` with `env` as the second argument; closures and their `env` structs (they are ordinary locals of the lowered form); method calls through an `Itab`.
4. The data the lowering writes (`Type`, `Itab`, `FuncDesc`, `Tag`, `Site`, `Shape`, map types, string bytes) is laid out in `.rodata` with its pointers resolved; data that holds addresses and is written at run time goes to `.data`.
**Tests:** take `skip-native` off the programs of M3 to M5 that need only this (strings, slices, structs, methods, interfaces, closures, type switches); a Go test that passes twelve arguments of mixed sizes.

### 14.2 Floats
**Goal:** `float32` and `float64`.
**Read:** SPEC §7.1.
**Files:** `internal/native/amd64/float.go`, tests.
**Tasks:**
1. Floats are computed in `xmm0` and `xmm1`, stored in stack slots like everything else. Arguments in `xmm0` to `xmm7` in the order of the float parameters, as the C convention says; a float result in `xmm0`.
2. Arithmetic, comparisons with NaN handled as Go does (`ucomisd` sets the parity flag for unordered: `==` is false, `!=` is true, the orderings are false), negation by flipping the sign bit, constants from `.rodata`.
3. Conversions: integer to float for every width (unsigned 64-bit needs the two-step method), float to integer with the saturation of SPEC §7.1 written out (compare with the limits first; NaN gives 0), `float32` to and from `float64`.
**Tests:** `3.4-print-kinds`, the float programs of `3.5-*`, and the `math` package's tests when they are reached in 14.5; a Go test of every conversion at its edges against the C backend's output for the same program.

### 14.3 The runtime, natively
**Goal:** the package `runtime` and the builtins that call it work with the native backend.
**Read:** SPEC §16.6, §21; the runtime's files.
**Files:** `std/runtime/jump_amd64.s`, `internal/native/amd64/atomic.go`, fixes wherever a program differs.
**Tasks:**
1. Build `std/runtime` with the native backend and run the programs of M4 and M5 that use dynamic arrays, maps, `new`, `make`, `free`, `defer`, `clone`, the context and the allocators of `mem`.
2. Atomic operations of the lowered form: `lock xadd`, `lock cmpxchg`, `xchg`, plain `mov` for loads, `xchg` or `mov` followed by `mfence` for stores.
3. `runtime.jumpSave` and `runtime.jump` (step 8.1) in assembly for the Linux layer: save and restore `rbx`, `rbp`, `r12` to `r15`, `rsp` and the return address.
**Tests:** every program of `testdata/run/4.*` and `5.*` without `skip-native`.

### 14.4 Generics, routes, errors, places
**Goal:** the programs of M6, M7 and step 9.1 pass natively.
**Tasks:** these features are all in the lowered form, so this step is running their programs and fixing the generator: frames on every way out, the out-pointer results of cant functions, the tagged pointer of a reduced error (the lowest bit), `BranchFrame` and `PlaceFrame` as locals. Take `skip-native` off `6.*`, `7.*`, `9.1-*`, `10.1-*`, `10.2-*`.
**Tests:** those programs; `varemara cant` gives the same output whichever backend is chosen (it does not use one; test that the flag is accepted and ignored).

### 14.5 `varemara test` and the library without files and threads
**Goal:** tests written in Varemara run natively.
**Tasks:**
1. `varemara test -backend native`. `internal/e2e` runs `testdata/vtest` and the tests of `std` with both backends.
2. Make pass natively: the ported tests of `rm4n0s/errors` (8.4), of destiny without threads (10.3 to 10.8), and of the tier 1 packages that need neither files, time nor threads (`unicode/...`, `math/...`, `cmp`, `slices`, `maps`, `strconv`, `bytes`, `strings`, `sort`, `io` without `Pipe`, `bufio`, `fmt`, `container/...`, `hash/...`, `encoding/...`, `path`).
3. Where the results of `math` differ by a bit between the backends, the reason is almost always that the C compiler fused a multiplication and an addition: build through C with `-ffp-contract=off` (add the flag to the builder for every C build, and record it in SPEC §16.5), never loosen the test.
**Tests:** as listed.

### 14.6 Building in parallel, and the cache
**Goal:** the speed that the native backend is for.
**Read:** SPEC §16.2 (the last paragraph), §16.3.
**Files:** `internal/build/{cache.go,parallel.go}`, `internal/native/unit.go`, tests.
**Tasks:**
1. Parsing of files and code generation of functions run on as many goroutines as there are processors; the result must be the same bytes whatever the number (sort before laying out; a test builds the same program with 1 and with 8 workers and compares the executables).
2. A compiled unit: the code of the non-generic functions of one package, with its symbols and fixups, written to the cache directory (`$XDG_CACHE_HOME/varemara` or `~/.cache/varemara`, or `.vare-cache` beside `vare.mod` with `-cache local`) under a hash of: the compiler's version, the flags that change code, the package's files and the hashes of the packages it imports. Instances of generic functions, the data that needs the whole program (`Itabs`, the lists of tags), and the layout are done at every build.
3. `-no-cache`; `varemara dev cache clean`. A unit that cannot be read is ignored and rebuilt.
4. The cache never changes what a program does: the harness runs once with a cold and once with a warm cache.
**Tests:** as in the tasks; a test that a changed file rebuilds only its package and the ones that import it (count through a hook).

### 14.7 Compile time, measured
**Goal:** numbers, so that later changes can be judged.
**Files:** `scripts/bench-compile.sh`, `cmd/varemara/dev.go` (`dev gen-bench`), `docs/BENCHMARKS.md`.
**Tasks:**
1. `varemara dev gen-bench -funcs N -o dir` writes a synthetic program: `N` functions in ten packages with arithmetic, loops, structs, calls, a few errors and closures, and a `main` that calls into each package and prints a checksum.
2. `scripts/bench-compile.sh` builds it for `N` of 1,000, 10,000 and 50,000 with the native backend (cold cache, warm cache), the C backend with `gcc -O0` and with `gcc -O2`, three times each, and prints a table of the median times, the sizes of the executables and the run time of each.
3. `docs/BENCHMARKS.md`: the table, the machine, the date, and the command. Add the per-stage times of the native build (`-timings` prints them: read, parse, check, lower, generate, link, write).
4. If one stage of the native build takes more than half of the time, look at it once with `go test -cpuprofile` or `pprof` on the command and fix what is plainly wasteful (a quadratic loop, a map where a slice would do). Do not start on optimizing the generated code.
**Done when:** the document exists with real numbers, the checksums are the same for every backend, and the standard checks pass.

### 14.8 Everything without threads and files, on both backends
**Goal:** close the milestone.
**Tasks:** list every `skip-native` file that is left; each must name step 15.3 (files and time), 15.4 (threads) or 16.x (C). Anything else is fixed now. Run the whole harness three times in a row; a test that passes only sometimes is a bug.

---

## M15: Native: threads and the heap

### 15.1 Threads on Linux system calls
**Goal:** the thread layer without the C library.
**Read:** SPEC §12, §16.6; `man 2 clone`, `man 2 futex`, `man 2 mmap`. For the mutex, Ulrich Drepper's "Futexes Are Tricky" (the three-state mutex); the algorithm is small enough to write from its description.
**Files:** `std/runtime/{os_linux.vare,thread_linux.vare,thread_linux_amd64.s}`, tests.
**Tasks:**
1. A stack for each thread: `mmap` of 1 MB plus a guard page without access at its low end (the size is a constant with a comment; a deep recursion faults on the guard page).
2. `thread_linux_amd64.s`: `runtime.cloneThread(stackTop, fn, arg)`: the `clone` system call with the flags of a thread (`CLONE_VM | CLONE_FS | CLONE_FILES | CLONE_SIGHAND | CLONE_THREAD | CLONE_SYSVSEM`), and in the child: call `fn(arg)` on the new stack, then unmap the stack and exit the thread without touching the stack again (`munmap` and `exit` as two system calls written in assembly with their arguments in callee-saved registers).
3. A mutex as one 32-bit word with the states free, locked, locked with waiters, and `futex` wait and wake. A condition variable as a sequence counter and `futex`. `osYield` is `sched_yield`.
4. The functions have the names and meanings of the C library's layer (step 9.2), so `thread` and `sync` do not change.
**Tests:** the programs and tests of 9.3 to 9.6 with the native backend; a program that starts and joins 2,000 threads one after another (no memory left behind: read `VmRSS` from `/proc/self/status` before and after and print only "ok" when it grew by less than 8 MB).

### 15.2 The heap
**Goal:** `mem.Heap()` on pages from the kernel.
**Read:** SPEC §11.4, §16.6.
**Files:** `std/runtime/heap_linux.vare`, `std/runtime/heap_test.vare`.
**Tasks:**
1. Size classes from 16 bytes to 32 KB (each power of two and the value half-way to the next). Each class has a list of free blocks cut from 64 KB to 1 MB chunks taken with `mmap`. A block has a 16-byte header with its class, so that `Free` needs no size. Larger blocks are their own `mmap`, with the size in the header.
2. `Alloc` returns zeroed memory (a block from a fresh chunk is zero already; one from a free list is cleared), aligned to 16; a larger alignment is served by over-allocating inside a large block.
3. `Resize` in place when the class is the same; otherwise allocate, copy, free. Large blocks use `mremap`.
4. One mutex for the whole heap at first. Measure with a program of 8 threads that allocate and free; when the mutex is the bottleneck, give each size class its own. Nothing more.
5. Chunks are never given back to the kernel; large blocks are, at `Free`.
**Tests:** a test in Varemara that allocates and frees a million blocks of random sizes from a fixed seed with a pattern written in each and checked before `Free`; the same from eight threads; every test of `mem`; the leak check of `varemara test` works on this heap.

### 15.3 Files and time through system calls
**Goal:** `os` and `time` natively.
**Read:** step 11.15 and 11.17 for the list of `osXxx` functions; `man 2` for each call.
**Files:** `std/runtime/{file_linux.vare,time_linux.vare}`.
**Tasks:** write every `osXxx` function of steps 11.15 and 11.17 with `rawSyscall6`: `openat`, `close`, `read`, `write`, `pread64`, `pwrite64`, `lseek`, `newfstatat`, `fstat`, `mkdirat`, `unlinkat`, `renameat`, `getdents64`, `getcwd`, `chdir`, `ftruncate`, `fsync`, `getpid`, `clock_gettime`, `nanosleep`. The layouts of `struct stat`, `struct linux_dirent64` and `struct timespec` for x86-64 are written as Varemara structs with a test of their sizes and offsets against a C program compiled in the Go test (when a C compiler exists). The environment comes from the initial stack.
**Tests:** the tests of `os`, `path/filepath`, `time`, `log`, `flag` and the three programs of 11.27, natively.

### 15.4 Everything hosted, on both backends
**Goal:** close the milestone.
**Tasks:**
1. No `skip-native` file is left except those that name a step of M16.
2. The whole of `testdata/run`, `testdata/vtest`, `std` and `examples` passes with gcc, clang, the sanitizers and the native backend, three runs in a row.
3. A program that the native backend builds starts no other program during the build: the test with the empty `PATH` (13.6) now covers a program with threads and files.

---

## M16: Object files and C

### 16.1 Object files
**Goal:** write a relocatable ELF object.
**Read:** the ELF format for relocatable files; the x86-64 psABI for relocation types.
**Files:** `internal/obj/relocatable.go`, tests.
**Tasks:** `WriteObject(w, unit)`: sections `.text`, `.rodata`, `.data`, `.bss`, a symbol table with local and global symbols and undefined ones for what the unit references, and `.rela.*` sections with `R_X86_64_PLT32` (calls), `R_X86_64_PC32` (data relative to `rip`), `R_X86_64_64` (addresses in data), plus `.note.GNU-stack`.
**Tests:** an object with one function `add` is linked with a C `main` by `cc` and run; `readelf -r -s` shows what was written; an object made by `as` from the same assembly has the same relocations (compare kinds and symbols, not offsets).

### 16.2 Native programs that use C
**Goal:** `//vare:extern`, `.c` files and `//vare:link` with the native backend.
**Read:** SPEC §14.1, §14.2, P23, P24.
**Files:** `internal/build/native.go`, `internal/native/amd64/extern.go`, tests.
**Tasks:**
1. A program that uses C (SPEC §14.2) is built with the layer `libc`: the native backend writes one object file, the C compiler compiles the `.c` files and links everything (`cc ... -pthread` and the `//vare:link` flags). The object defines `main` with C's parameters, which calls `runtime.rt0`. The code is already independent of its address (13.4), so the default position-independent link works.
2. A call of an extern function: arguments by the C convention (numbers and pointers only, P23), `rsp` aligned to 16, `al` irrelevant because functions with a variable number of arguments cannot be called. Results in `rax` or `xmm0`. A package with `//vare:include` (step 12.1, task 6) gets its glue file compiled by the C compiler here too, and the native code calls `vr_x_...` and reads `vr_v_...`.
3. `os_libc.vare` and the other `_libc` files are now compiled by the native backend too: run the whole harness once with `-backend native` and the layer forced to `libc` (a flag for the compiler's own tests, `-layer libc`).
**Tests:** `12.1-clib` and the `-lm` program with both backends; the forced-layer run.

### 16.3 Assembly and C files in user packages, with both backends
**Goal:** SPEC §14.3 in full.
**Files:** `internal/build/{asmfiles.go,cfiles.go}`, `testdata/run/16.3-*`.
**Tasks:**
1. A `.s` file of a user package is assembled by `internal/asm`. Native build without C: joined into the image. Any build that links through the C compiler (the C backend, or native with C): written with `WriteObject` and given to `cc`.
2. A function of a `.s` file is declared with `//vare:extern` and follows the C convention; a `.s` file may call a Varemara function only if that one is `//vare:export` (step 17.2).
3. `_amd64.s` is the only processor suffix that exists; a `.s` file without a suffix is a diagnostic.
**Tests:** `16.3-asm`: a package with `add_amd64.s` (a function that adds with carry and returns the high word through a pointer) called from Varemara, same output with both backends.

### 16.4 Close the milestone
**Tasks:** no `skip-native` file is left anywhere; remove the mechanism's mention from "Conventions" only if the owner agrees (ask in the report; leave it otherwise). Run everything three times.

---

## M17: Freestanding

### 17.1 The target
**Goal:** `-target freestanding/amd64` builds an object file that needs no operating system and no C library.
**Read:** SPEC §13, O11.
**Files:** `internal/build/freestanding.go`, `std/runtime/{os_freestanding.vare,mem_freestanding.vare}`, tests. Record the hooks in SPEC §13.1.
**Tasks:**
1. The layer `freestanding`: `os_freestanding.vare` declares, with `//vare:extern`, what the program must supply: `vr_os_panic(msg *byte, n uintptr)` (it must not return), and for threads `vr_os_thread_start(fn, arg unsafe.Pointer) bool`, `vr_os_thread_exit()`, `vr_os_mutex_lock(m *uint32)`, `vr_os_mutex_unlock(m *uint32)`, `vr_os_cond_wait(c *uint32, m *uint32)`, `vr_os_cond_signal(c *uint32)`, `vr_os_cond_broadcast(c *uint32)`, `vr_os_yield()`. A mutex and a condition variable are one zeroed 32-bit word each.
2. There is no `runtime.rt0`, no heap and no pages (`mem.Heap`, `mem.Pages` and `mem.PageSize` do not exist in this build; `mem.NewFixed`, `NewStackFallback`, `NewPool`, `NewArena`, `NewTracking` and `NewFailing` do), no temporary arena, no `os`, no `time`'s clock, no `fmt` output to a file descriptor (`fmt.Sprintf` and `Fprintf` to a writer work). A package that cannot be used says so through the file-suffix rule: importing it gives `package os is not available for freestanding`.
3. The builder checks before linking that every hook the program reaches is defined by the program (an exported function or a symbol of a `.s` file): a missing thread hook when `thread` or `sync` is imported is the diagnostic `freestanding: thread or sync is used but vr_os_thread_start is not supplied`, and so on for each.
4. Output: with the native backend one object file (`-o kernel.o`), or with `-entry <symbol> -base <address>` a static executable whose sections named `.boot` come first. With the C backend: the C file compiled with `-ffreestanding -fno-stack-protector -mno-red-zone -fno-pic -c`, to an object file.
5. `mem_freestanding.vare` exports `memcpy`, `memset`, `memmove`, `memcmp` (plain loops in Varemara with `//vare:export`, step 17.2), because C compilers call them.
**Tests:** a Go test builds a small freestanding package with both backends and checks with `nm` (when present) that the object has no undefined symbol other than the hooks; the diagnostics of tasks 2 and 3.

### 17.2 `//vare:export`, the empty context, and the low-level builtins
**Goal:** functions that the outside world can call, and what a kernel needs from the language.
**Read:** SPEC §13.2, §14.4, §4.5.
**Files:** `internal/types/directive.go`, `internal/lower/export.go`, both backends, `internal/asm/priv.go`, tests, `testdata/run/17.2-*`.
**Tasks:**
1. `//vare:export [name]`: the function has that C name (its own name when none is given), the C convention, numbers and pointers as parameters and results (P23), and no context parameter. At entry it makes a zeroed `Context` in its frame, pushes its own frame as the first step of the route, and goes on as any function. It cannot be called from Varemara code (a diagnostic), cannot be generic and cannot be a method.
2. On a hosted target too: this is how C calls back into Varemara (step 12.1, task 5). Test it with a C function that takes a function pointer; `unsafe.FuncAddr(f) unsafe.Pointer` gives the address of an exported function.
3. `unsafe.Load[T any](p *T) T` and `unsafe.Store[T any](p *T, v T)`: one read or write of exactly the size of `T`, never removed, merged or reordered: the C backend reads and writes through a `volatile` pointer; the native backend through a plain `mov`.
4. `//vare:packed` is checked again here with a struct that mirrors a hardware table (an entry of an interrupt table, 16 bytes).
5. The assembler learns: `cli`, `sti`, `hlt`, `lgdt`, `lidt`, `ltr`, `mov` to and from `cr0`, `cr2`, `cr3`, `cr4`, `in` and `out` (8, 16 and 32 bits), `rdmsr`, `wrmsr`, `cpuid`, `rdtsc`, `iretq`, `swapgs`, `invlpg`, `int n`, far jumps and far returns, and a directive `.code32` after which the instructions needed to leave 32-bit mode are encoded without REX and with 32-bit operands: `mov` (register, immediate, memory with 32-bit addressing, control registers), `or`, `and`, `xor`, `add`, `sub`, `cmp`, `test`, `jmp`, `jcc`, `call`, `ret`, `lgdt`, `rdmsr`, `wrmsr`, `cpuid`, `push`, `pop`, `rep stosd`, and `jmp sel:label`. `.code64` goes back. Verify every new encoding against `as` as in 13.2.
**Tests:** the callback program (both backends); a hosted program whose exported function fails before any allocator is set and prints the reduced error (tag, message, the one-step route), then sets a `mem.Pool` and shows the full route and metadata: the two forms of SPEC §9.4 side by side; the encoder tests.

### 17.3 The kernel example
**Goal:** a kernel written in Varemara starts in an emulator and reports through the serial port.
**Read:** SPEC §3.6, §13. `qemu-system-x86_64` must be installed (`sudo dnf install qemu-system-x86` if not: stop and ask).
**Files:** `examples/kernel/{boot_amd64.s,io_amd64.s,kernel.vare,serial.vare,pool.vare,vfs.vare,vare.mod,README.md,run.sh}`, `internal/e2e/kernel_test.go`.
**Tasks:**
1. How it starts: QEMU's `-kernel` with the PVH entry (an ELF note of type 18, `XEN_ELFNOTE_PHYS32_ENTRY`, in a `PT_NOTE` segment, which `WriteExecutable` must now be able to write from a section named `.note.pvh`). The processor arrives in 32-bit protected mode without paging. If the QEMU of this machine does not start the kernel this way, use the multiboot 1 header with its address fields (flag bit 16) in the `.boot` section instead, and write down in the example's README which one is used and why.
2. `boot_amd64.s`, in `.code32`: set up page tables that map the first gigabyte one to one with 2 MB pages (tables in `.bss`), enable PAE, set the long-mode bit in the `EFER` register, enable paging, load a 64-bit code segment, far-jump into `.code64`; there: enable SSE (the bits of `cr0` and `cr4`), set a 64 KB stack, call `kmain`, and halt in a loop if it returns.
3. `io_amd64.s`: `inb`, `outb`, `halt`. `serial.vare`: the first serial port (`0x3F8`) initialised and written with them.
4. `kernel.vare`: `kmain` (exported): sets `context.allocator` to a `mem.Pool` over a static array, prints a greeting, calls `boot()`, which mounts a fake file system that fails with `BadMagic` three calls deep, prints the error's route, metadata and trace, then shows the same failure with `context.allocator = nil` (the reduced error: `err.Full()` is false, and the kernel prints `route unavailable` after the one step it has), then an interrupt: an interrupt table with one entry for the breakpoint, a stub in assembly that saves registers and calls an exported Varemara handler, `int 3`, and the handler's line on the serial port. Last, it writes to the port of QEMU's `isa-debug-exit` device.
5. `vr_os_panic` writes the text to the serial port and halts.
6. `run.sh`: build with `varemara build -target freestanding/amd64 -entry _start32 -base 0x100000 -o kernel.elf`, then `timeout -k 2 20 qemu-system-x86_64 -kernel kernel.elf -serial stdio -display none -no-reboot -device isa-debug-exit,iobase=0xf4,iosize=0x04`.
7. `internal/e2e/kernel_test.go` runs it when QEMU is installed, compares the serial output with `examples/kernel/want.txt`, and checks with `pgrep` that no QEMU is left.
**Proof:** `17.3-kernel.txt`: the command, `kernel.vare`, and the serial output with the line `boot->Vfs.Mount->Ext2.readSuper.BadMagic`.

### 17.4 Threads in the kernel
**Goal:** `thread.Start` in a kernel, through a thread layer that the kernel supplies (SPEC §3.6).
**Read:** SPEC §12, §13.1.
**Files:** `examples/kernel/{sched.vare,switch_amd64.s,shell.vare}`.
**Tasks:**
1. A cooperative scheduler in Varemara: a fixed table of 8 threads, each with a 32 KB stack from the kernel's pool; `switch_amd64.s` saves and restores the callee-saved registers and the stack pointer.
2. The hooks of 17.1: `vr_os_thread_start` puts a thread in the table; `vr_os_yield` switches to the next runnable one; a mutex is a flag that yields while taken; `vr_os_cond_wait` releases the mutex, marks the thread as waiting on that word and yields; signal and broadcast make waiters runnable; `vr_os_thread_exit` frees the slot and switches away.
3. `kmain` starts `shell.Run` with `thread.Start` and joins it; the shell "runs" three commands from a fixed list, one of which fails; the error comes back through `Join` and is printed with its route, which starts at `boot`.
**Tests:** the kernel test's `want.txt` grows by these lines.

### 17.5 The same kernel through C
**Goal:** the freestanding target is checked by the second backend too.
**Files:** `examples/kernel/{linker.ld,run-c.sh}`, `internal/e2e/kernel_test.go`.
**Tasks:**
1. `run-c.sh`: `varemara build -backend c -target freestanding/amd64 -o kernel-c.o`, the `.s` files assembled by `varemara dev asm -o` into objects, linked with `ld -T linker.ld` (a script that puts `.boot` and the note first at 1 MB), started the same way.
2. The serial output must equal `want.txt` byte for byte.
**Proof:** `17.5-kernel-c.txt`: both commands and both outputs.

---

## M18: 0.2

### 18.1 The native backend is the default
**Tasks:**
1. `build`, `run` and `test` use the native backend when it knows the target, otherwise C, and say once on the standard error output which backend ran only when `-v` is given. `-release` and `-sanitize` choose C. `varemara version` lists the targets of each backend.
2. A machine without a C compiler can build, run and test every program that uses no C: a test with an empty `PATH` runs `varemara test` on a tier 1 package.
3. The Go tests of the compiler that need a C compiler skip with a clear message when none is installed, and the standard checks on the owner's machine (which has both) still run them all.

### 18.2 Measurements
**Tasks:** extend `docs/BENCHMARKS.md` (step 14.7): build times of the compiler's own test programs, of `std` with its tests, and of the examples, native against C with `-O0` and `-O2`; run times of five programs (the game of 10.9 for 100,000 ticks, `strconv` float formatting of a million numbers, a sort of a million integers, a map of a million strings, the JSON round trip of a large value) with native, `-O0` and `-O2`. Write under the table, in three or four sentences, what the numbers say. No optimization work in this step.

### 18.3 Release 0.2
**Tasks:** update `README.md`, `docs/GUIDE.md` (a chapter on freestanding programs and one on calling C and assembly) and `docs/AI_GUIDE.md`; `docs/RELEASES.md`; `varemara version` prints `0.2.0`; tag `step-18.3` and `v0.2.0`; publish the milestone.

---

## M19: Library, tier 2

Every step of this milestone except 19.15 and 19.16 is "a step of the library" (see Conventions). Each must pass with both backends.

### 19.1 `encoding/json`, complete
**Port from:** `reference/go/src/encoding/json/` (`encode.go`, `decode.go`, `scanner.go`, `indent.go`, `stream.go`, `fold.go`, `tables.go`, `tags.go`).
**Notes:** on top of step 10.4: `MarshalIndent`, `Indent`, `Compact`, `HTMLEscape`; the interfaces `Marshaler` and `Unmarshaler` (found through `Itabs`: add the two interfaces to the list of those every type that reaches `json` is checked against); `Encoder` and `Decoder` with `SetIndent`, `SetEscapeHTML`, `DisallowUnknownFields`, `UseNumber`, `More`, `Buffered`; `Number`; decoding into `any` (objects become `map[string]any`, arrays `[]any`, numbers `float64`), all from the allocator, with `Free` knowing what such an interface holds; the folding of letters outside ASCII (`fold.go`, after `unicode`); a table for each struct type in place of the walk over its fields, if a benchmark asks for it. (`,string` in tags, pointers and nil are done in 10.4.) `Token` and `Delim` are kept. Go's embedded structs do not exist here. Error types `SyntaxError`, `UnmarshalTypeError`, `UnsupportedTypeError`, `UnsupportedValueError`, `InvalidUnmarshalError` are tags with their fields as metadata since 10.4 (`offset`, `field`, `typeName`, `structName`, `value`: `std/encoding/json/PORT.md`).

### 19.2 `encoding/csv`
**Port from:** `reference/go/src/encoding/csv/`.
**Notes:** `Reader.Read(a) []string` allocates a record (with `ReuseRecord`, into the reader's own memory); `ReadAll`. Tags `BareQuote`, `Quote`, `FieldCount`; the line and column are metadata.

### 19.3 `regexp/syntax`
**Port from:** `reference/go/src/regexp/syntax/`.
**Notes:** a parsed `Regexp` and a compiled `Prog` are trees of many small blocks: build each with an arena that belongs to it and free it in one go (`(*Regexp).Free()`, `(*Prog).Free()`). Parse errors are tags (`ErrorCode`'s values).

### 19.4 `regexp`
**Port from:** `reference/go/src/regexp/` (`regexp.go`, `exec.go`, `backtrack.go`, `onepass.go`).
**Notes:** `Compile(expr, a) *Regexp cant` (the tags of 19.3), `MustCompile` (panics), `(*Regexp).Free()`. Matching uses machines from a pool in Go: keep one free list per `Regexp` behind a mutex. The `Find...` functions return views into the input where Go returns subslices, and take an allocator for what is new (`FindAllString`, `ReplaceAllString`, `Split`). `ReplaceAllStringFunc` takes a closure. Port `find_test.go`, `all_test.go` and the RE2 test files that Go keeps in `testdata` (read them with `os` in the test; they are bzip2-compressed in Go: use the plain ones now and the rest after 19.7).

### 19.5 `compress/flate`
**Port from:** `reference/go/src/compress/flate/`.
**Notes:** `NewReader(r, a)`, `NewWriter(w, level, a)`, both with `Close` that frees. The Huffman tables and windows live in the reader's and writer's own memory. Tags: `CorruptInput`, `Internal`, `BadLevel`.

### 19.6 `compress/gzip` and `compress/zlib`
**Port from:** `reference/go/src/compress/gzip/`, `reference/go/src/compress/zlib/`.
**Notes:** headers (name, comment, time), checksums from `hash/crc32` and `hash/adler32`, multistream. Tags `Header`, `Checksum`, `Dictionary`.

### 19.7 `compress/bzip2` and `compress/lzw`
**Port from:** `reference/go/src/compress/bzip2/`, `reference/go/src/compress/lzw/`.
**Notes:** `bzip2` only reads, as in Go. Then finish the tests of 19.4 that waited for it.

### 19.8 `archive/tar`
**Port from:** `reference/go/src/archive/tar/`.
**Notes:** `Reader`, `Writer`, `Header`, the formats USTAR, PAX and GNU. `FileInfoHeader` and `Header.FileInfo` are kept; the parts that ask the system for user names are left out.

### 19.9 `archive/zip`
**Port from:** `reference/go/src/archive/zip/`.
**Notes:** `OpenReader`, `NewReader` over an `io.ReaderAt`, `Writer`, stored and deflated entries, ZIP64. `RegisterCompressor` takes closures that must live for the program: they are cloned into memory that is never freed (say so).

### 19.10 `io/fs`, `os.DirFS` and `testing/fstest`
**Port from:** `reference/go/src/io/fs/`, `reference/go/src/os/dir.go` (`DirFS`), `reference/go/src/testing/fstest/` (`mapfs.go`, `testfs.go`).
**Notes:** the interfaces `FS`, `File`, `DirEntry`, `ReadDirFS`, `ReadFileFS`, `StatFS`, `SubFS`, `GlobFS`; `WalkDir` with the callback of step 11.16; `ValidPath`, `Glob`, `ReadFile`, `ReadDir`, `Stat`, `Sub`. `archive/zip.Reader` and `os.DirFS` satisfy `fs.FS`. `embed` does not exist.

### 19.11 `os/exec` and processes
**Port from:** `reference/go/src/os/exec/` (`exec.go`, `lp_unix.go`), `reference/go/src/os/` (`exec.go`, `exec_posix.go`, `pipe2_unix.go`).
**Notes:** the layer gets `pipe2`, `dup3`, `execve`, `wait4`, `kill`, and a way to start a process: on the C library `posix_spawn`; on Linux system calls a `clone` with `CLONE_VM | CLONE_VFORK` followed by `execve` in the child, written in assembly so that the child touches nothing but its registers and the arguments. `os.StartProcess`, `Process` (`Wait`, `Kill`, `Signal`), `os.Pipe`; `exec.Command`, `Cmd` (`Run`, `Start`, `Wait`, `Output`, `CombinedOutput`, `StdinPipe`, `StdoutPipe`), `LookPath`, `ExitError` as a tag with the exit code in the metadata. The copying between pipes and writers uses threads. `CommandContext` is `Command` (P33); it is cancelled through `context.cancel` once 20.1 exists.
**Tests:** run `/bin/echo`, `/bin/cat` with input, `/bin/false`, a missing program; skip a test whose program is not on the machine.

### 19.12 `text/tabwriter`
**Port from:** `reference/go/src/text/tabwriter/`.

### 19.13 `math/big`: `Int` and `Rat`
**Port from:** `reference/go/src/math/big/` (`arith.go` and `arith_decl_pure.go` for the word operations, `nat.go`, `natconv.go`, `natdiv.go`, `natmul.go`, `int.go`, `intconv.go`, `intmarsh.go` without gob, `prime.go`, `rat.go`, `ratconv.go`).
**Notes:** a `nat` is a `[dynamic]Word`; every `Int` and `Rat` owns its words and has `Free()`. Go's methods return the receiver (`z.Add(x, y)`), which is kept: nothing new is allocated beyond growing `z`. Temporaries inside multiplication and division come from `context.temp`. `Float` is left out. Port the test tables (`int_test.go`, `nat_test.go`, `rat_test.go`, `prime_test.go`).

### 19.14 What tier 1 left for later
**Port from:** `reference/go/src/strings/replace.go`; `reference/go/src/os/` (`file_posix.go`, `file_unix.go` for the rest).
**Notes:** `strings.Replacer` and `NewReplacer(a, oldnew...)`; `os.Chmod`, `Chown`, `Chtimes`, `Symlink`, `Readlink`, `Link`, `Hostname`, `Getuid`, `Getgid`, `Executable`, `UserHomeDir`, `UserCacheDir`, `UserConfigDir`, `Expand`, `ExpandEnv`, `Setenv`, `Unsetenv`. Update each package's `PORT.md` and `portcheck`.

### 19.15 The command that reads recordings
**Goal:** destiny's command, in Varemara.
**Read:** `reference/destiny/cmd/destiny/main.go` and `main_test.go`; `reference/destiny/README.md` "Read a recording without writing code".
**Files:** `std/destiny/cmd/destiny/main.vare` and tests, `cmd/varemara/destiny.go`.
**Tasks:**
1. Port the command with every flag (`-counts`, `-tags`, `-by`, `-where`, `-tag`, `-without`, `-during`, `-around` with `-before` and `-after`, `-first`, `-last`, `-from`, `-to`, `-same`, `-never`, `-h`), several files, and files packed with gzip, including one that was flushed and never closed.
2. `varemara destiny <args>` builds that program from the embedded library into the cache on first use and runs it with the arguments.
3. Port `main_test.go`; the recordings it reads are made by the test itself.
**Proof:** `19.15-destiny.txt`: `varemara destiny -counts` and `-by` on a recording of the game example.

### 19.16 Release 0.3
**Tasks:** `portcheck` silent for every tier 2 package; `std/README.md` complete; all tests with both backends; `docs/RELEASES.md`; version `0.3.0`; tag `step-19.16` and `v0.3.0`; publish.

---

## M20: Networking

### 20.1 Cancelling
**Goal:** the package `cancel` and `context.cancel` (SPEC §17.3, P33).
**Read:** SPEC §11.1, §17.3; `reference/go/src/context/context.go` for the behaviour that is kept (parents and children, deadlines) and what is not (values).
**Files:** `std/cancel/cancel.vare` and tests, `internal/types/context.go`, `std/runtime/context.vare`.
**Tasks:**
1. `context.cancel` is usable: a `*cancel.Token`, copied to new threads like the other fields.
2. `cancel.New(a) *Source`, `WithTimeout(d, a)`, `WithDeadline(t, a)`: a new source is a child of the token in `context.cancel` at that moment: cancelling the parent cancels it, and its deadline is the earlier of the two. `(*Source).Cancel()`, `Token()`, `Free()` (removes it from its parent). `(*Token).Done() bool`, `Deadline() (time.Time, bool)`, `Wait(d time.Duration) bool` (sleeps until cancelled or `d` passed).
3. `cancel.Check() cant Cancelled, DeadlineExceeded`: what a function of the library calls at a point where it may stop. `cancel.Remaining() (time.Duration, bool)` gives a waiting function its time limit.
4. Safe for several threads. Deadlines are checked when asked; there is no timer thread.
5. `time.Sleep`, `sync.Chan`'s `Send` and `Recv` do **not** watch the token (as in Go); `cancel` has `Sleep(d) cant Cancelled, DeadlineExceeded` that does.
**Tests:** parent and child; a deadline that passes; a token seen by a thread started after it was set; every tag with its route.

### 20.2 Sockets in the layer to the system
**Goal:** the calls that `net` stands on, in both hosted layers.
**Read:** `man 2` of each call; `reference/go/src/internal/poll/fd_unix.go` for how Go orders them (the netpoller itself is not ported).
**Files:** `std/runtime/{net_libc.vare,net_linux.vare}`, `std/internal/netfd/netfd.vare` and tests.
**Tasks:**
1. `socket`, `connect`, `bind`, `listen`, `accept4`, `getsockname`, `getpeername`, `setsockopt`, `getsockopt`, `shutdown`, `sendto`, `recvfrom`, `poll`, `close`, `fcntl` for non-blocking mode. The address structures for IPv4, IPv6 and Unix sockets as Varemara structs with layout tests against C.
2. `netfd.FD`: a socket in non-blocking mode with `Read`, `Write`, `Accept`, `Connect`, `Close`, each of which, when the call would block, waits in `poll` for at most 100 ms at a time and between waits calls `cancel.Check` and compares with the deadline set by `SetDeadline`, `SetReadDeadline`, `SetWriteDeadline`. There is one thread per blocked call; there is no event loop.
3. Tags: `Timeout`, `Closed`, `Refused`, `Reset`, `Unreachable`, `AddrInUse`, and `Failed` with `errno`, each on the function that reports it.
**Tests:** a pair of connected sockets on the loopback address through `netfd` alone; a read that times out; a read that is cancelled from another thread.

### 20.3 `net/netip`
**Port from:** `reference/go/src/net/netip/` (and `internal/bytealg`, `unique` replaced: an IPv6 zone is kept as a string that the `Addr` does not own).
**Notes:** nothing allocates except `String` and `MarshalText`.

### 20.4 `net`: addresses
**Port from:** `reference/go/src/net/` (`ip.go`, `mac.go`, `ipsock.go`, `parse.go`, `port.go`, `net.go` for the interfaces and errors).
**Notes:** `IP`, `IPMask`, `IPNet`, `ParseIP`, `ParseCIDR`, `HardwareAddr`, `ParseMAC`, `JoinHostPort`, `SplitHostPort`; the interfaces `Addr`, `Conn`, `Listener`, `PacketConn`, `Error`. Go's `OpError`, `AddrError`, `ParseError`, `DNSError` become tags with their fields as metadata; `Timeout()` is asked as `err.Tag.Name == "Timeout"` through a helper `net.IsTimeout(err)`.

### 20.5 `net`: TCP
**Port from:** `reference/go/src/net/` (`tcpsock.go`, `tcpsock_posix.go`, `dial.go`, `sock_posix.go`, `sockopt_linux.go`, `tcpsockopt_*.go` for Linux).
**Notes:** `Dial`, `DialTCP`, `DialTimeout`, `Dialer` (`Timeout`, `Deadline`, `LocalAddr`, `KeepAlive`), `Listen`, `ListenTCP`, `TCPListener.Accept`, `TCPConn` with deadlines, `SetNoDelay`, `SetKeepAlive`, `CloseRead`, `CloseWrite`. `DialContext` is `Dial` (P33). Dialing a name waits for 20.7; an address works now. Happy Eyeballs (trying IPv6 and IPv4 at once) is left out: addresses are tried in order.
**Tests:** an echo server and client on the loopback address with ten clients on threads; deadlines; cancelling a blocked `Accept`.

### 20.6 `net`: UDP and Unix sockets
**Port from:** `reference/go/src/net/` (`udpsock.go`, `udpsock_posix.go`, `unixsock.go`, `unixsock_posix.go`).

### 20.7 Names: the DNS client
**Port from:** `reference/go/src/net/` (`dnsclient.go`, `dnsclient_unix.go`, `dnsconfig.go`, `dnsconfig_unix.go`, `hosts.go`, `lookup.go`, `lookup_unix.go`, `nss.go` left out, `conf.go` left out), and `reference/go/src/vendor/golang.org/x/net/dns/dnsmessage/`.
**Notes:** the pure resolver only: `/etc/hosts`, then the servers of `/etc/resolv.conf` over UDP with a retry over TCP for truncated answers. `LookupHost`, `LookupIP`, `LookupAddr`, `LookupPort` (from a built-in table and `/etc/services`), `LookupCNAME`, `LookupTXT`, `LookupMX`, `Resolver`. `Dial` now takes host names.
**Tests:** `dnsmessage`'s tests; the resolver against a fake DNS server that the test starts on the loopback address; no test needs the internet.

### 20.8 `net/url`
**Port from:** `reference/go/src/net/url/`.
**Notes:** `Parse(rawURL, a) *URL cant` allocates one block for the URL and its strings (`(*URL).Free()`); `Values` is a map of dynamic arrays with `Free`. `QueryEscape`, `PathEscape` and their inverses.

### 20.9 `mime`, `mime/multipart`, `mime/quotedprintable`, `net/textproto`
**Port from:** those directories.
**Notes:** `mime.TypeByExtension` from the built-in table and the system's files as Go does; `ParseMediaType`, `FormatMediaType`, `WordEncoder`, `WordDecoder`. `textproto.Reader`, `Writer`, `MIMEHeader`, `CanonicalMIMEHeaderKey`. `multipart.Reader`, `Writer`, `Form` (files above the memory limit go to temporary files, as Go).

---

## M21: Cryptography

For every step of this milestone: Go keeps most implementations under `reference/go/src/crypto/internal/fips140/<name>/` and thin packages above them; port both, the inner one as `std/crypto/internal/<name>`. Port only the generic code path (files named `_generic.go`, `_noasm.go`, or without a processor suffix). The FIPS self-tests, the indicator and the `boring` hooks are left out. Every function that compares secrets uses `crypto/subtle`. The test vectors of Go's tests are ported whole: they are the proof. Add to each package's `PORT.md` the sentence: "Ported from audited code; this port itself has not been audited."

### 21.1 `crypto/subtle`, `crypto`
**Port from:** `reference/go/src/crypto/subtle/`, `reference/go/src/crypto/crypto.go`, `crypto/internal/fips140/subtle`, `crypto/internal/fips140/alias`, `crypto/internal/constanttime`.
**Notes:** `ConstantTimeCompare`, `ConstantTimeSelect`, `ConstantTimeByteEq`, `ConstantTimeEq`, `ConstantTimeCopy`, `ConstantTimeLessOrEq`, `XORBytes`, `WithDataIndependentTiming` as a plain call. With the C backend a C compiler may turn branch-free code into branches: build the packages under `std/crypto` with `-O1` and without auto-vectorizing in release builds (a per-package flag in the builder; record it in SPEC §16.5), and say in `PORT.md` what is and is not promised. `crypto.Hash`, `RegisterHash`, `Signer`, `Decrypter`, `PublicKey`, `PrivateKey`.

### 21.2 Hashes
**Port from:** `crypto/sha256`, `crypto/sha512`, `crypto/sha1`, `crypto/md5`, `crypto/sha3`, and their inner packages.
**Notes:** each digest is a value type with `Write`, `Sum(b [dynamic]byte) [dynamic]byte`, `Reset`, `Size`, `BlockSize`; the one-shot `Sum256(data) [32]byte` forms allocate nothing. The marshalling of a digest's state is kept as `AppendBinary` and `UnmarshalBinary`.

### 21.3 `crypto/hmac`, `crypto/hkdf`, `crypto/pbkdf2`
**Port from:** those directories and their inner packages.
**Notes:** `hmac.New(h func() hash.Hash, key, a)`: Go's generic functions over a hash constructor stay generic here where Go's are.

### 21.4 `crypto/aes` and `crypto/cipher`
**Port from:** `crypto/aes`, `crypto/cipher`, `crypto/internal/fips140/aes` (with `gcm` and its generic field multiplication).
**Notes:** the generic AES with its tables; `Block`, `BlockMode` (CBC), `Stream` (CTR, and OFB and CFB as Go still has them), `AEAD` with `NewGCM`, `NewGCMWithNonceSize`, `NewGCMWithTagSize`. `Seal` and `Open` append to a `[dynamic]byte` given by the caller.

### 21.5 ChaCha20 and Poly1305
**Port from:** `reference/go/src/vendor/golang.org/x/crypto/chacha20/`, `chacha20poly1305/`, `internal/poly1305/` (generic files), as `std/crypto/chacha20`, `std/crypto/chacha20poly1305`, `std/crypto/internal/poly1305`.
**Notes:** these are outside Go's standard library in name; `PORT.md` says where they come from. `x/crypto`'s licence is Go's.

### 21.6 `crypto/rand`
**Port from:** `crypto/rand`, `crypto/internal/sysrand` (the Linux file), `crypto/internal/fips140/drbg` only if `rand.Read` needs it.
**Notes:** the layer gets `getrandom` (the system call, and the C library's function). `Read`, `Int`, `Prime`, `Text`. A failure of the system to give random bytes is a panic, as in Go.

### 21.7 Key exchange: `crypto/ecdh`
**Port from:** `crypto/ecdh`, `crypto/internal/fips140/ecdh`, `nistec` (the generic `fiat` field arithmetic and `p256.go` generic form, P-384, P-521), `edwards25519/field`, and X25519.
**Notes:** the `fiat` files are generated code of thousands of lines: port them mechanically (write a small converter in Go under `cmd/portcheck/` if hand-porting is error-prone) and test with the known-answer vectors.

### 21.8 `crypto/ed25519`
**Port from:** `crypto/ed25519`, `crypto/internal/fips140/ed25519`, `edwards25519`.

### 21.9 `crypto/ecdsa`
**Port from:** `crypto/ecdsa`, `crypto/internal/fips140/ecdsa`, `crypto/elliptic` only for the `Curve` names that `x509` needs.
**Notes:** signatures in ASN.1 form are written and read with `cryptobyte`, so do step 21.11's `cryptobyte` first if it is not there (it has no dependencies; swap the order of the two steps' work and say so in the entry).

### 21.10 `crypto/rsa`
**Port from:** `crypto/rsa`, `crypto/internal/fips140/rsa`, `crypto/internal/fips140/bigmod`.
**Notes:** PKCS #1 v1.5 and PSS signatures, OAEP and PKCS #1 v1.5 encryption, key generation and validation. `bigmod` is constant-time big arithmetic of its own; `math/big` (19.13) is needed only where Go's API takes `*big.Int`.

### 21.11 `cryptobyte`, `encoding/pem`, the types of `encoding/asn1`
**Port from:** `reference/go/src/vendor/golang.org/x/crypto/cryptobyte/` (as `std/crypto/cryptobyte`), `reference/go/src/encoding/pem/`, and from `reference/go/src/encoding/asn1/asn1.go` only the types `ObjectIdentifier`, `BitString`, `RawValue`, `Enumerated`, the tag constants and the error tags.
**Notes:** `asn1.Marshal` and `Unmarshal` walk structs by reflection and are not ported (SPEC §17.2); code that used them is rewritten with `cryptobyte`, as Go's own `x509` parser already is.

### 21.12 `crypto/x509`: reading and verifying
**Port from:** `crypto/x509` (`parser.go`, `x509.go` for the types, `verify.go`, `constraints` code, `cert_pool.go`, `root.go`, `root_unix.go`, `root_linux.go`, `pkcs1.go`, `pkcs8.go`, `sec1.go`, `oid.go`, `pem_decrypt.go` left out), `crypto/x509/pkix`.
**Notes:** `ParseCertificate`, `ParseCertificates`, `Certificate.Verify` with chains, name constraints, key usages and host names, `CertPool`, `SystemCertPool` (the bundle files and directories of Linux), `ParsePKCS1PrivateKey`, `ParsePKCS8PrivateKey`, `ParseECPrivateKey`, `ParsePKIXPublicKey`, `CheckSignature`. The functions that still use `asn1.Unmarshal` in Go (the key parsers, `pkix` names) are rewritten with `cryptobyte`; list each in `PORT.md`. Making certificates and requests (`CreateCertificate`, `CreateCertificateRequest`, `MarshalPKCS8PrivateKey` and the like) is left out (SPEC §19). A certificate owns one block with a copy of its bytes and everything parsed from it; `Free()`.
**Tests:** `parser_test.go`, `verify_test.go`, `name_constraints_test.go` (its certificates are made by Go at test time: keep a Go program under `internal/x509testgen/` that writes them to `std/crypto/x509/testdata/` once, and commit the output), `root_unix_test.go`.

### 21.13 Close the milestone
**Tasks:** every crypto test with both backends and under the sanitizers; `portcheck`; a program under `testdata/run/21.13-*` that hashes, signs and verifies fixed inputs and prints hex that equals what the same Go program prints (keep the Go program in `internal/cryptocompat/` and compare in a Go test when `go` can run it).

---

## M22: TLS and HTTP

### 22.1 `crypto/tls`: records, messages, key schedule
**Port from:** `crypto/tls` (`common.go`, `alert.go`, `cipher_suites.go`, `conn.go`, `prf.go`, `key_schedule.go`, `handshake_messages.go`, `defaults.go`), `crypto/internal/fips140/tls12`, `tls13`.
**Notes:** the record layer over a `net.Conn` (fragmenting, encryption with AES-GCM and ChaCha20-Poly1305, sequence numbers, alerts), the handshake messages with their marshalling (`cryptobyte`), the TLS 1.3 key schedule and the TLS 1.2 PRF. Cipher suites: the TLS 1.3 three, and for 1.2 only ECDHE with AES-GCM or ChaCha20. No CBC suites, no RSA key exchange, no 3DES, no TLS 1.0 or 1.1, no session tickets, no 0-RTT, no QUIC hooks, no post-quantum key exchange in this port; each is a line in `PORT.md`.
**Tests:** `handshake_messages_test.go` (round trips of every message), `prf_test.go`, `key_schedule_test.go` with the RFC 8448 vectors.

### 22.2 TLS 1.3, client
**Port from:** `crypto/tls/handshake_client.go`, `handshake_client_tls13.go`, `auth.go`, `key_agreement.go`.
**Notes:** X25519 and P-256 key shares, server certificate verification through `x509`, SNI, ALPN, `HelloRetryRequest`, client certificates.
**Tests:** Go's client tests replay recorded conversations from `crypto/tls/testdata/Client-TLSv13-*`: port the replay harness and the files as they are. They need the fixed keys and the fixed "random" source of Go's tests: port those too.

### 22.3 TLS 1.3, server
**Port from:** `handshake_server.go`, `handshake_server_tls13.go`.
**Tests:** the `Server-TLSv13-*` recordings; a Varemara client against a Varemara server on the loopback address.

### 22.4 TLS 1.2
**Port from:** the TLS 1.2 paths of the same files, `ticket.go` left out.
**Tests:** the `Client-TLSv12-*` and `Server-TLSv12-*` recordings for the kept cipher suites; count the recordings left out by reason.

### 22.5 The API of `crypto/tls`
**Port from:** `crypto/tls/tls.go`, `conn.go`'s public methods.
**Notes:** `Config` (as a plain struct; the callbacks are function values that the config's owner keeps alive), `Client`, `Server`, `Dial`, `DialWithDialer`, `Listen`, `NewListener`, `Conn` (`Handshake`, `Read`, `Write`, `Close`, `ConnectionState`, deadlines), `LoadX509KeyPair`, `X509KeyPair`, `Certificate`. Alerts and handshake failures are tags with the alert's name. `HandshakeContext` is `Handshake` (P33).
**Tests:** when `openssl` is installed: a Varemara client against `openssl s_server` and `openssl s_client` against a Varemara server, for both versions, with a certificate made by the test with `openssl`; skipped with a message otherwise.

### 22.6 `net/http`: messages
**Port from:** `net/http` (`header.go`, `request.go`, `response.go`, `cookie.go`, `status.go`, `method.go`, `transfer.go`, `http.go`), `net/http/internal` (chunked), `net/http/internal/ascii`, `vendor/golang.org/x/net/http/httpguts`.
**Notes:** `Header`, `Request`, `Response`, `Cookie`, `ReadRequest`, `ReadResponse`, `Request.Write`, `Response.Write`, chunked bodies, trailers, `NewRequest` (`NewRequestWithContext` is the same, P33), `ParseHTTPVersion`, `ParseTime`. A `Request` and a `Response` each own an arena for their headers and strings, freed with the body's `Close` or `Free`. HTTP/2 and HTTP/3 are not ported.
**Tests:** `readrequest_test.go`, `requestwrite_test.go`, `response_test.go`, `responsewrite_test.go`, `header_test.go`, `cookie_test.go`.

### 22.7 `net/http`: the client
**Port from:** `net/http/client.go`, `transport.go` (HTTP/1.1 paths), `roundtrip.go`.
**Notes:** `Transport` with a pool of idle connections per host, keep-alive, `MaxIdleConns`, `IdleConnTimeout`, TLS through `crypto/tls`, transparent gzip, `Proxy` from the environment for plain proxies and `CONNECT`; one reader thread per connection as Go has goroutines. `Client` with redirects, `Timeout`, `CheckRedirect`, `Jar` (the interface; `net/http/cookiejar` is left out). `Get`, `Head`, `Post`, `PostForm`, `Do`. Cancelling through `context.cancel`.
**Tests:** against the server of 22.8 once it exists (write the tests there); here, against a fake server made of `net.Listen` and canned responses.

### 22.8 `net/http`: the server
**Port from:** `net/http/server.go` (HTTP/1.1 paths), `pattern.go`, `routing_tree.go`, `routing_index.go`, `servemux121.go` left out.
**Notes:** `Server` (`ListenAndServe`, `ListenAndServeTLS`, `Serve`, `Shutdown`, `Close`, the timeouts, `MaxHeaderBytes`), one thread per connection with a limit (`MaxConns`, not in Go, default 1024; a connection beyond it waits in the listen queue), `Handler`, `HandlerFunc`, `ResponseWriter`, `Flusher`, `Hijacker`, `ServeMux` with the method and wildcard patterns of Go 1.22, `Request.PathValue`, `Error`, `NotFound`, `Redirect`, `StripPrefix`, `TimeoutHandler`, `MaxBytesReader`. A panic in a handler ends the program (there is no `recover`): say so at the top of the package.
**Tests:** `serve_test.go` and `clientserver_test.go` cases for HTTP/1.1 that do not need `httptest`'s HTTP/2 mode, ported onto the `httptest` of 22.9 (do 22.9's `httptest` first if needed and say so); `pattern_test.go`, `routing_tree_test.go`.

### 22.9 `net/http`: files, sniffing, `httptest`
**Port from:** `net/http/fs.go`, `sniff.go`, `net/http/httptest/` (`recorder.go`, `server.go`, `httptest.go`), `net/http/httputil/dump.go`.
**Notes:** `FileServer`, `ServeFile`, `ServeContent` with ranges and conditional requests, `Dir`, `FS`, `DetectContentType`; `httptest.NewRecorder`, `NewRequest`, `NewServer`, `NewTLSServer` (with a fixed test certificate, as Go); `httputil.DumpRequest`, `DumpResponse`.

### 22.10 Release 0.4
**Tasks:** a program under `examples/http/`: a small server with three routes, one of which fails with a tagged error that the handler turns into a status code by `switch` on the route, and a client that calls it over TLS on the loopback address; its tests assert the routes. `portcheck`; both backends; `docs/RELEASES.md`; version `0.4.0`; tags; publish.

---

## M23: The rest of tier 3

### 23.1 `log/slog`
**Port from:** `reference/go/src/log/slog/` (without `internal/benchmarks`).
**Notes:** `Logger`, `Handler`, `TextHandler`, `JSONHandler`, `Attr`, `Value` with its kinds, `Level`, `LevelVar`, `Group`, `With`, `Default`, `SetDefault`. A `Value` of kind `Any` is printed through `runtime.Shape`. `LogValuer` is kept. An `error` as an attribute's value is written by the JSON handler as the object of `log.ErrorJson` (step 11.20) and by the text handler as its message and route: this is `rm4n0s/errors`' `LogValue`. The `...Context` methods are merged (P33). Source positions (`AddSource`) use the `FuncDesc` of the caller's frame instead of program counters.

### 23.2 `html`
**Port from:** `reference/go/src/html/` (`escape.go`, `entity.go`).
**Notes:** `EscapeString(s, a)`, `UnescapeString(s, a)`. The entity table is constant data.

### 23.3 `database/sql` and `database/sql/driver`
**Port from:** `reference/go/src/database/sql/` (`sql.go`, `convert.go`), `database/sql/driver/` (`driver.go`, `types.go`).
**Notes:** `driver`'s interfaces as they are, with `driver.Value` as `any` holding `int64`, `float64`, `bool`, `[]byte`, `string` or `time.Time`. `sql.DB` with its connection pool (threads instead of goroutines), `Conn`, `Tx`, `Stmt`, `Rows`, `Row`, `Result`, `Register`, `Open`, the `Null...` types and `Null[T]`. `Scan(dest ...any)` converts through a type switch over pointers to the basic types, `*[]byte`, `*any`, `*time.Time` and `sql.Scanner`; what Go converts through reflection beyond that (named types) fails with `UnsupportedScan`. The `...Context` methods are merged (P33). `ErrNoRows`, `ErrTxDone`, `ErrConnDone` are tags.
**Tests:** port Go's fake driver (`fakedb_test.go`) and `sql_test.go` as far as the kept conversions go; there is no real driver in the library.

### 23.4 Release 0.5
**Tasks:** `std/README.md` shows every package of SPEC §17.2 with its state, and the "Not ported" list with reasons; SPEC §19 is updated with what is still open; all tests with both backends; `docs/RELEASES.md`; version `0.5.0`; tags; publish.

---

## M24: SIMD

The owner asked for this milestone on 2026-12-11 (SPEC O27). It adds the vectors of SPEC §5.4 to the language, with both backends. Each step from 24.2 on is done when its test programs give the same output four ways: through C and natively, with vector instructions and with `-no-simd`. The native backend is the one for x86-64 that M13 to M15 built; until step 24.6 the native builds of a program with vectors use the loops of `-no-simd`.

### 24.1 The types of `simd`
**Goal:** the checker knows vectors and masks.
**Read:** SPEC §5.4, §7.1, §21.
**Files:** `std/simd/{simd.vare,PORT.md}`, `internal/types/{vector.go,sizes.go,universe.go}`, tests, `testdata/errors/24.1-*`.
**Tasks:**
1. `types.Vector{elem *Basic; n int}` and `types.Mask{bits, n int}`. The package `simd` declares their names (`type F32x4 = ...` cannot say it: the compiler puts the twenty vector types and their mask types into the scope of the package `simd` when it is loaded, as it does for `unsafe`). Size and alignment are the size of the vector; `unsafe.Sizeof`, `Alignof`.
2. Literals (`simd.F32x4{1, 2, 3, 4}`: all elements or none, constants or expressions that are assignable to the element type), `v[i]` to read and, for a variable, to assign, with the constant index checked at compile time; no `&v[i]`; no `==`; not a map key; not comparable in a constraint.
3. Operators as SPEC §5.4 lists them, with a diagnostic for each one that is left out (`/` and `%` on integers, a vector with a number, two vector types mixed, `<<` by a vector): `invalid operation: v / w (integer vectors have no division)`.
4. The functions and methods of the table in §5.4 as builtins of the package, with their types worked out per vector type (`simd.LoadU8x16`, `v.Eq`, `m.Bits()` of the unsigned type with `N` bits, `Lookup` only on `U8x16` and `U8x32`, `Sqrt` only on floats, and so on). A wrong one names what exists: `simd.I32x4 has no method Sqrt (Sqrt is for vectors of floats)`.
5. Vectors in the signature of a `//vare:extern` or `//vare:export` function are a diagnostic (P23).
6. `SPEC §21` gets the layout: a vector is its elements in order, element 0 at the lowest address; a mask is a vector of the same shape whose elements are all ones or zero.
**Tests:** `testdata/errors/24.1-vectors.vare` with every diagnostic; a unit test of the size, alignment and method set of every type; the examples of SPEC §5.4 pass the checker.

### 24.2 Vectors through C: arithmetic, loading and storing
**Goal:** programs with vectors run, built by gcc and clang.
**Read:** SPEC §5.4, §16.5; the GCC manual, "Vector Extensions".
**Files:** `internal/lower/{vector.go,ir.go,dump.go}`, `internal/cgen/{vector.go,prelude_simd.h}`, `cmd/varemara` (`-no-simd`), tests, `testdata/run/24.2-*`, `testdata/lower/vectors/`, `testdata/cgen/vectors.*`.
**Tasks:**
1. The lowered form gets the type `Vec{Elem, N}` and the operations `VecBinary`, `VecUnary`, `VecShift`, `VecSplat`, `VecLit`, `VecLoad`, `VecStore`, `VecElem` (read and write of one element). Nothing of a target appears in it.
2. C: a vector is `typedef E vr_<name> __attribute__((vector_size(B), aligned(B)))`. The operators are C's operators on these types; shifts by a count are written with a splat of the count. Wrapping is guaranteed by `-fwrapv`. Loading and storing go through `memcpy` of `B` bytes after the bounds check, so that no alignment is assumed.
3. `LoadPart` and `StorePart`: a `memcpy` of `len(s)*size` bytes into or out of a zeroed vector. Nothing outside the slice is touched: test it under the address sanitizer with slices that end at the end of a block.
4. `-no-simd`: the lowering writes every vector operation as a loop over a struct that holds an array of the elements. The flag is part of the key of the build cache.
5. The harness (`internal/e2e`) builds a program whose directory has the file `simd` in two more variants, `gcc-nosimd` and `clang-nosimd`, and compares all outputs.
**Tests:** every operator on every element type at its edges (the largest and smallest integers, wrapping, shifts by 0 and by the width minus one, floats with NaN, the infinities and -0), against a table that the same program computes element by element; `Load` and `Store` at every offset 0 to 63 of a buffer; `LoadPart` with 0 to N elements; a panic program for a `Load` from a slice that is too short and for an index out of range; a vector as a parameter, a result, a field of a struct, an element of an array and of a dynamic array, in a closure and its clone, in a map as a value; memory from `new` and `make` with alignment 32 from every allocator of `mem`. The lowered form and the C of one function are golden files, read.

### 24.3 Masks, comparisons and the element-wise methods
**Goal:** the rest of the table of SPEC §5.4 that keeps the elements in their places.
**Read:** SPEC §5.4.
**Files:** `internal/lower/vector.go`, `internal/cgen/{vector.go,prelude_simd.h}`, tests, `testdata/run/24.3-*`.
**Tasks:**
1. `Eq`, `Ne`, `Lt`, `Le`, `Gt`, `Ge`: C's comparison of vectors gives the mask. Floats compare as §7.1 says for NaN.
2. `Bits()`: in the prelude three ways, chosen by the C preprocessor: `_mm_movemask_epi8` and its relatives when `__SSE2__` is defined, the narrowing-shift method when `__ARM_NEON` is, and a loop otherwise. `Any`, `All`, `Count`, `And`, `Or`, `Not`, `Select` (`(m & a) | (~m & b)`).
3. `Min` and `Max` exactly as `a[i] < b[i] ? a[i] : b[i]`: written as a comparison and a `Select`, never as the target's own minimum, whose answer for NaN differs between processors. `Abs`, `Sqrt`, `AddSat`, `SubSat`.
4. `Sum`, `MinOf`, `MaxOf` with the order that the spec fixes (pairs of neighbours).
**Tests:** each method against the element-by-element table of 24.2, with NaN in every position for the float ones; `Bits` of every mask with one element set and with all; `IndexByte` of the spec against a plain loop on every length 0 to 257 with the byte at every position.

### 24.4 Rearranging and converting
**Goal:** `Lookup`, `Permute`, halves, the conversions.
**Read:** SPEC §5.4.
**Files:** as 24.3, `testdata/run/24.4-*`.
**Tasks:**
1. `Permute` with constant indexes: `__builtin_shufflevector` (clang, and gcc from 12 on) or `__builtin_shuffle` (older gcc), chosen in the prelude. An index out of range is a diagnostic.
2. `Lookup`: `_mm_shuffle_epi8` when `__SSSE3__` is defined, `vqtbl1q_u8` with the high bit handled for NEON, a loop otherwise; the 256-bit one is two tables.
3. `Lo`, `Hi`, `Join`; `As<T>` (a `memcpy` between the two types); `To<T>` with the saturation of §7.1 for a float that does not fit, written out as for single numbers; `WidenLo`, `WidenHi`, `Narrow`, `NarrowSat`.
**Tests:** every method against the table; `Lookup` with every index 0 to 255; a round trip of every `As`; conversions at the edges of step 14.2's table.

### 24.5 The package `cpu`, `//vare:cpu` and `-cpu`
**Goal:** code for a newer processor in a program that runs on every one.
**Read:** SPEC §5.4 "Processors", §16.6.
**Files:** `std/cpu/{cpu.vare,cpu_amd64.vare,cpu_arm64.vare}`, `std/runtime/os_libc.vare`, `internal/types/directive.go`, `internal/lower`, `internal/cgen`, `cmd/varemara`, tests, `testdata/run/24.5-*`, `testdata/errors/24.5-*`.
**Tasks:**
1. `cpu.Feature` and the constants `SSSE3`, `SSE41`, `SSE42`, `AVX`, `AVX2`, `BMI2`, `AES`, `PCLMUL`, `SHA`, and for arm64 `NEON`, `PMULL`, `SHA2`. `cpu.Has(f) bool` reads a word that the runtime fills before `main`: on x86-64 from `cpuid` and `xgetbv` (the operating system must have turned on the saving of the `ymm` registers, or `AVX` and `AVX2` are false), on arm64 from `getauxval(AT_HWCAP)`. Through C the two instructions are a small function in the prelude (`__cpuid_count` of `<cpuid.h>`, and inline assembly for `xgetbv`).
2. `//vare:cpu <list>` on a function: checked names, kept on the `Func`. C: `__attribute__((target("avx2")))`, and the prelude's choices of 24.3 and 24.4 are made by functions with that attribute. A 256-bit operation in such a function is one instruction; elsewhere the C compiler splits it by itself. A literal inside the function has the features too.
3. `-cpu <list>|native`: the list goes to the C compiler (`-mavx2`, `-march=native`), `cpu.Has` of a listed feature is the constant `true`, and `runtime.rt0` ends the program with `this program needs a processor with avx2` (exit code 2) when the processor lacks one. The flag is part of the key of the build cache.
4. The functions of P38 (`AESEnc` and the others) are a diagnostic outside a function that has their feature: `simd.AESEnc needs //vare:cpu aes on the function that calls it`.
**Tests:** a program that sums floats with `F32x8` in a `//vare:cpu avx2` function behind `cpu.Has`, and prints the same sum as its plain version; the same program with `-cpu avx2`. A test that needs a feature is skipped with a message on a machine without it, never removed. A program built with `-cpu` for a feature that this machine lacks, when there is one, ends with the message. The diagnostics.

### 24.6 The vector instructions of x86-64
**Goal:** the encoder knows SSE2 to AVX2.
**Read:** the Intel manual, volume 2, for the encodings (the VEX prefix: §2.3); step 13.2 for the method. Verify every encoding against GNU `as`.
**Files:** `internal/native/amd64/{vex.go,insts_simd.go}` and tests, `internal/native/amd64/testdata/enc_simd.golden`.
**Tasks:**
1. Registers `ymm0` to `ymm15`. The VEX prefix in its two and three byte forms, chosen as short as possible.
2. Encode, in the SSE form and in the VEX form for 128 and 256 bits: moves (`movdqu`, `movups`, `movupd`, `movd`, `movq`), integer arithmetic for every element size that exists (`padd`, `psub`, `pmullw`, `pmulld`, `pmuludq`, the saturating ones, `pavg`, `pmin`, `pmax`, `pabs`), logic (`pand`, `pandn`, `por`, `pxor`), shifts by a count, comparisons (`pcmpeq`, `pcmpgt`), `pmovmskb`, `movmskps`, `movmskpd`, `pshufb`, `pshufd`, `pshuflw`, `pshufhw`, `punpck*`, `packss*`, `packus*`, `pmovzx*`, `pmovsx*`, `pblendvb`, `blendvps`, `blendvpd`, `pextr*`, `pinsr*`, the float arithmetic (`addps` and the others, `sqrtps`, `cmpps` with its predicate, `cvt*`), `vinserti128`, `vextracti128`, `vperm2i128`, `vpermq`, `vpbroadcast*`, `vzeroupper`, and `aesenc`, `aesenclast`, `aesdec`, `aesdeclast`, `pclmulqdq`, `sha1rnds4`, `sha1msg1`, `sha1msg2`, `sha1nexte`, `sha256rnds2`, `sha256msg1`, `sha256msg2`, and `cpuid`, `xgetbv`.
**Tests:** as 13.2: a golden table of at least 600 instructions with every register and operand shape, made from GNU `as` once and read by a person, and the test that compares against `as` when it is installed. Never write expected bytes from memory.

### 24.7 Vectors in the native backend
**Goal:** every program of 24.2 to 24.5 gives the same natively.
**Read:** SPEC §5.4, §16.4; steps 14.1 and 14.2.
**Files:** `internal/native/amd64/vector.go`, `std/runtime/os_linux.vare`, `std/cpu/cpu_amd64.vare`, tests.
**Tasks:**
1. A vector is computed in `xmm0` to `xmm2` (or `ymm`) and lives in a stack slot that is a multiple of its size from the frame, which is aligned to 32 when the function has a 256-bit vector. It is passed and returned through an address (SPEC §16.4).
2. Every operation of the lowered form with the instructions of 24.6: with SSE2 only in a function without `//vare:cpu`; an operation that SSE2 lacks (`pmulld`, `pshufb`, `pblendvb`, 64-bit comparisons, 8-bit shifts and multiplications, unsigned comparisons, saturated conversions) is put together from what it has, or done as a loop. A 256-bit vector is two halves there. With `avx2` the VEX forms, and `vzeroupper` before every call and return of a function that used a `ymm` register.
3. `Min`, `Max`, `Sum` and the conversions in the order and with the answers that the spec fixes, not the instruction's own.
4. `cpuid` and `xgetbv` as two functions of the runtime written in assembly (step 16.3's assembler files), and `-cpu` for native builds.
5. The harness compares the four ways from here on, and the two more with `-cpu avx2` on a machine that has it.
**Tests:** every program of 24.2 to 24.5; a Go test that builds each operation alone for every type and compares with the C backend's result for 1000 random inputs and the edge values.

### 24.8 Close the milestone
**Tasks:** `examples/simd-sum`, `examples/simd-find` (a byte in a file) and `examples/simd-gray` (a picture in memory to grey), each with a plain version beside it and a test that both give the same; the guide for AI coding assistants (step 12.3) gets a section on vectors: the tail of the data, `LoadPart`, `//vare:cpu` behind `cpu.Has`, and the mistakes (reading past a slice, assuming an alignment, a `Min` that is expected to skip NaN); `std/README.md`; SPEC §19; all tests the four ways; `docs/RELEASES.md`; version `0.5.1`; tags; publish.

---

## M25: SIMD in the library

The owner asked for this on 2026-12-11 (SPEC O28): the library uses SIMD where it is faster, also where Go's source does not. SPEC §17.4 has the rules, and every step of this milestone except 25.1 and 25.10 follows them:

1. The function as ported from Go keeps its body under the name with the suffix `Generic`. It is never changed in this milestone.
2. The SIMD version is written in Varemara with `simd`: first for every processor of the target, then, where it is measured faster again, a `//vare:cpu avx2` version behind `cpu.Has`, chosen once in a variable of the package.
3. `simdtest.Pair` (step 25.2) compares the two on every length 0 to 257 at 64 offsets and on random data. It runs in the package's tests, so with both backends, under the sanitizers and with `-no-simd`.
4. A benchmark for each function, with the sizes 8, 64, 1024 and 65536. The SIMD version stays only at 1.5 times the speed of the reference or more from 64 bytes on, and not slower below; otherwise it is deleted and `docs/SIMD.md` says that it was tried. The numbers go into `docs/SIMD.md`.
5. `PORT.md` of the package lists the function under "SIMD" with where the method comes from. A method that is taken from a paper or from someone's code is named in `NOTICE` with its licence in the same step (SPEC O29). Go's own assembly may be read to learn a method; it is under Go's licence, which `NOTICE` already names.
6. Nothing outside a slice is read or written.
7. **Every function that can have it gets it** (the owner's rule of 2026-12-11: "make sure that simd will be used when the ported function can have it"). The steps below name the functions that were known when the plan was written. The list that counts is the section "SIMD" of every `PORT.md`: a step of this milestone goes through that section of each package it touches, and step 25.10 through all of them. At the end every function listed there has a SIMD version, or a line in `docs/SIMD.md` with the numbers that show why it has none.

### 25.1 Benchmarks
**Goal:** `varemara test -bench`.
**Read:** SPEC §15 (P37); `reference/go/src/testing/benchmark.go`.
**Port from:** `reference/go/src/testing/benchmark.go`, the parts for `B.N`, the choice of `N` (run for one second, round up), `ResetTimer`, `StopTimer`, `StartTimer`, `SetBytes`, `ReportAllocs`, `Run`, and the output line.
**Files:** `std/testing/benchmark.vare`, `cmd/varemara/test.go`, tests.
**Tasks:**
1. `func BenchmarkX(b *testing.B)` is found like a test. `-bench <regexp>` runs the ones that match after the tests, each in the program built through C with `-release` (or with the backend that is named), and prints Go's line: name with `-<threads>`, `N`, `ns/op`, and `MB/s` when `SetBytes` was called. `-benchtime 2s` and `-benchtime 100x`.
2. `ReportAllocs` counts through a tracking allocator: `allocs/op` and `B/op`.
3. `scripts/bench-simd.sh` runs the benchmarks of the packages of this milestone with gcc, clang and the native backend and writes the table of `docs/SIMD.md`: function, size, reference, SIMD, the ratio, the machine.
**Tests:** a benchmark of a loop of known length reports an `N` and a time that fit together within a factor of two; the output parses with the regular expression of Go's `benchstat` line; `-bench` with nothing that matches prints nothing.

### 25.2 The kit, and memory in the runtime
**Goal:** the helper that every later step uses, and the first functions.
**Read:** SPEC §17.4; `reference/go/src/internal/bytealg/` for what Go does in assembly (the method only).
**Files:** `std/testing/simdtest/simdtest.vare`, `std/internal/bytealg/{bytealg.vare,indexbyte.vare,count.vare,equal.vare,compare.vare,index.vare}` and tests, `std/runtime/{mem.vare,string.vare}`, `docs/SIMD.md`.
**Tasks:**
1. `simdtest.Pair(t, fast, slow func(data []byte) uint64)` and its forms for two slices and for a slice with a byte: the lengths, the offsets and the random data of rule 3, each buffer allocated so that it ends at the end of a block of the tracking allocator (a read past the end is then a report of the sanitizer).
2. `internal/bytealg`: `IndexByte`, `LastIndexByte`, `Count`, `Equal`, `Compare`, `Index` (the first and the last byte of the needle compared at once, then the candidates checked), each with `...Generic`.
3. The runtime: `memMove`, `memZero`, `memEqual` and the comparison of strings with vectors, for 16 bytes and more. The C backend already gets these from the C compiler's own expansion; measure, and keep the vector version only for the native backend where it wins.
**Tests:** rule 3 for each; the map and string programs of M4 and M5 unchanged in output; the benchmarks.

### 25.3 `bytes` and `strings`
**Tasks:** `IndexByte`, `LastIndexByte`, `Count` of one byte, `Equal`, `Compare`, `Index`, `Contains`, `HasPrefix`, `HasSuffix` through `internal/bytealg`; `IndexAny` and `ContainsAny` for a set of up to 16 ASCII bytes (two `Lookup`s on the halves of each byte); the ASCII parts of `ToUpper`, `ToLower`, `EqualFold`; the scans of `Fields`, `TrimSpace` and `Split` on one byte. Go's tests of both packages pass unchanged with every one of the four ways.

### 25.4 `unicode/utf8` and `unicode/utf16`
**Tasks:** `Valid` and `ValidString` (the whole of the data when it is ASCII in one pass; otherwise the method with three `Lookup`s, which is from the paper "Validating UTF-8 In Less Than One Instruction Per Byte" by Keiser and Lemire: written from the paper, named in `NOTICE`); `RuneCount` and `RuneCountInString` (count the bytes that do not continue a rune); the ASCII run at the start of `utf16.Encode` and `Decode`. Rule 3 with data that is valid, that is broken at every position, and that is cut in the middle of a rune.

### 25.5 Finding what must be escaped
**Tasks:** the scans of `strconv.Quote` and `AppendQuote`, `strconv.Unquote`, `encoding/json` (the bytes of a string that need an escape when writing; the closing quote or a backslash when reading; white space between values), `html.EscapeString` and `net/url`'s `shouldEscape` loop: each finds the first byte of a set, with comparisons or a `Lookup`. The JSON test suite of step 19.1 and the tests of the other packages pass the four ways.

### 25.6 `encoding/hex` and `encoding/base64`
**Tasks:** `hex.Encode` and `Decode` (a `Lookup` per half byte; a wrong character falls back to the reference from that position, so the tag and its metadata are the same); `base64` `Encode` and `Decode` for the standard and the URL alphabet, with and without padding (the methods of Muła and Lemire, "Faster Base64 Encoding and Decoding Using AVX2 Instructions": written from the paper for 128 bits first, named in `NOTICE`). Decoding stops at the same byte with the same tag as the reference for every wrong input: rule 3 with a wrong byte at every position.

### 25.7 Sums and searches over numbers
**Tasks:** `hash/adler32` (sums of 16 or 32 bytes at once, with the modulo taken before the sums can overflow); `slices.Index`, `Contains`, `Equal`, `Min`, `Max` and `slices.Reverse` for the element types that have a vector, through the copies that the compiler makes for those type arguments (if step 6 left no way for a generic function to have a body for one type argument, write the question to `docs/QUESTIONS.md`, give `slices` the functions `IndexInt32` and the like under `internal`, and call them where the element type is known). `Min` and `Max` of floats keep Go's answers for NaN and for the two zeros.

### 25.8 `compress/flate`
**Tasks:** the length of a match (compare 16 or 32 bytes, find the first difference with `Bits`), and the copy of a match in `inflate` when the distance is at least the width of the vector. The compressed bytes are the same as the reference's for every file of Go's test data, at every level.

### 25.9 Cryptography
**Read:** SPEC §5.4 (P38), §17.4 "Nothing that leaks secrets".
**Tasks:**
1. `crypto/subtle.XORBytes` and `ConstantTimeCompare` with vectors.
2. ChaCha20: four blocks at once with `U32x4`, eight with `U32x8` behind `cpu.Has(cpu.AVX2)`. Poly1305 stays as ported unless a vector version is measured faster.
3. `crypto/aes`: the rounds with `simd.AESEnc` and `AESDec` behind `cpu.Has(cpu.AES)`, and GCM's multiplication with `simd.CLMul` behind `cpu.Has(cpu.PCLMUL)`; the ported code stays for a processor without them.
4. `hash/crc32` for the IEEE polynomial with `simd.CLMul`, and the SHA-1 and SHA-256 blocks with the SHA instructions behind `cpu.Has(cpu.SHA)`.
5. Every version passes the test vectors of M21 (Wycheproof's included) the four ways, and with each feature turned off by the test (`cpu` has a function for tests that hides a feature).
6. No branch and no index depends on a secret: review each function for it and say so in its comment.

### 25.10 Release 0.6
**Tasks:** `docs/SIMD.md` is complete: every function with its numbers on this machine, for gcc, clang and the native backend, and the list of what was tried and deleted; every `PORT.md` has its "SIMD" section, and no function listed in one is without a SIMD version or its line in `docs/SIMD.md` (rule 7; a Go test walks the `PORT.md` files and `docs/SIMD.md` and fails for one that is missing); `NOTICE` names every method that came from a paper or from code; all tests of the library the four ways, and with `-cpu avx2` where the machine has it; TLS 1.3 against `openssl s_client` and the HTTP tests of M22 once more, since they stand on the functions that changed; `docs/RELEASES.md`; version `0.6.0`; tags; publish. The next step is 26.1.

---

## M53: What the owner's answers change

The owner answered the open questions on 2026-12-12 (`docs/ANSWERS.md`; SPEC O41 to O50). An answer that changes a choice is a fix step (rule 9). This milestone has the fix steps for what M0 to M25 published. SPEC §26 describes each change; read §26 before any step.

**Why it stands here**, behind M25 and before M26:

- M22 to M25 are published first. Their branches change the same documents and the same packages.
- M26 goes through every package of the library and writes rules into the two guides. After this milestone it does that on the signatures that stay: `b.Write(p)` without an error, a walk with three parameters.
- Every package that is ported with a bare `cant` makes step 53.4 larger.

The number 53 is the next free one. It says nothing about the order: the order is that of this file. Step 25.10 says that the next step is 26.1. That was written before this milestone: the step behind 25.10 is 53.1.

What the answers add that is new stands where the answers put it: test files of another package and the lock of `varemara cant` in M37, the `*at` calls of `os` and the pool of threads in M41, a check of `vet` and the recording of a tool in M42.

These rules hold for every step of M53:

1. **Read the answer.** Each step names its answer (D2, S3 and so on). Read it in `docs/ANSWERS.md`, and the entries of `docs/QUESTIONS.md` that it cites.
2. **The rule moves out of SPEC §26.** The step writes its rule into the section of the spec where it belongs (the step names it), takes out the note "(From step ... on ...)" that stands there, and leaves in §26 the heading with one line that says where the rule is now. A rule of one package of the library belongs in the `PORT.md` of that package, and the line of §26 names that file.
3. **A program of 0.6 that has to change is told.** A step that changes what a program does, or a signature of the library, adds its line to the part "0.6.1" of `docs/RELEASES.md`, under "What to change in a program of 0.6". The first step that needs the part makes it.
4. **The guides are compiled.** `docs/docs_test.go` compiles every block of code of `README.md`, `docs/GUIDE.md` and `docs/AI_GUIDE.md`. A step that changes a rule or a signature changes the blocks that use it, in the same step.
5. **Nothing else changes.** A step changes what its answer says and no more. Where the code that it meets looks wrong in another way, that is an entry of `docs/QUESTIONS.md`.

### 53.1 The licence of the det-keygen vectors
**Goal:** the commit of the branch `fix/det-keygen-licence` is part of this milestone (answers T5 and F5).
**Read:** `docs/ANSWERS.md` (T5, F5); `docs/QUESTIONS.md` 163; `git show c7046b2`; AGENTS.md ("Whatever is copied gets a notice").
**Files:** `third_party/c2sp/LICENSE`, `NOTICE`, `docs/QUESTIONS.md` (entry 163), `docs/IMPLEMENTED.md`.
**Tasks:**
1. The branch `fix/det-keygen-licence` has one commit, `c7046b2`, made from `main` as it was after M21. Bring it onto the branch of this step without a commit of its own, since a step is one commit (rule 13): `git cherry-pick -n c7046b2`.
2. Where it conflicts, keep both sides. In `docs/QUESTIONS.md` the lines that the commit adds stay under entry 163. In `docs/IMPLEMENTED.md` the entry "Fix: the licence of the det-keygen vectors" of the commit is not kept where it stands: its text becomes the entry of this step, at the end of the file, in the format of that file.
3. Check the commit against the tree as it is now. `NOTICE` names the vectors of c2sp.org/det-keygen with the BSD 1-Clause License and `third_party/c2sp/LICENSE`. Run `git grep -l det-keygen`: a file of those vectors that M22 to M25 added and that `NOTICE` does not name gets its line there.
4. `pss-vect.txt` and the selection of `sign.input` stay as they are, and `NOTICE` goes on saying that no licence is stated for them. That is the owner's answer.
5. Nothing is deleted on `origin`. The local branch `fix/det-keygen-licence` is deleted when this milestone is on `main`.
**Tests:** the standard checks. No code changes.
**Done when:** `git diff c7046b2 HEAD -- third_party/c2sp/LICENSE` prints nothing, and `NOTICE` has the two lines as the commit wrote them.

### 53.2 A nil map that is a parameter
**Goal:** an assignment to an entry of a nil map that is a parameter is a panic, as in Go (answer D2, SPEC O42, §26.1).
**Read:** SPEC §5 (maps), §11.3, §26.1; `docs/QUESTIONS.md` 16 and 58; `internal/lower/map.go` (`mapSlotOf`, `mapSlot.place`); `std/runtime/map.vare` (`mapSet`, `panicNilMap`); `internal/types/object.go` (`Var`, `NewParam`, `IsParam`); `std/maps/maps.vare` (`Copy`).
**Files:** `internal/types/object.go`, the places of `internal/types` that make the results of a function (`typexpr.go`), `internal/lower/map.go`, `std/runtime/map.vare`, `std/maps/{maps.vare,maps_test.vare,PORT.md}`, `docs/SPEC.md` (§5, §26.1), `docs/GUIDE.md`, `docs/AI_GUIDE.md`, `docs/RELEASES.md`, tests, `testdata/run/53.2-*`.
**Tasks:**
1. The rule. In `m[k] = v`, `m[k] += v` and `m[k]++`, when `m` is written as the name of a parameter of the function, and the map is nil, the program panics with `assignment to entry in nil map`. A parameter here is: a parameter of the function or of the function literal that the statement stands in, its receiver, and a parameter or the receiver of a function around a function literal, which the literal uses. A named result is no parameter: it is a variable of the function, and the map that is made goes back to the caller.
   ```go
   func add(m map[string]int) { m["a"] = 1 }        // panics when m is nil
   func (s Set) Add(k string) { s[k] = true }       // panics when s is nil: a receiver is a parameter
   func make1() (m map[string]int) { m["a"] = 1; return } // makes the map: m is a result
   func fill(p *map[string]int) { (*p)["a"] = 1 }   // makes the map in the caller's variable
   func local() { var m map[string]int; m["a"] = 1 } // makes the map, as before
   ```
   A field of a parameter (`p.m["a"] = 1`), a variable of the function, a variable of a package and the variable of a `range` are as before: the assignment makes the map.
2. `types.Var.IsParam` is true for a result too. Give `Var` a second mark for a result, set where the checker makes the results of a signature, and a method `IsResult() bool` with a doc comment.
3. `internal/lower/map.go`, `mapSlotOf`: when the map is the name of a variable that `IsParam` and not `IsResult`, take the way of a map that is no variable (`s.m`), so that nothing is made. `mapSlot.place` then calls a new function of the runtime, `panicNilMapParam`, which ends the program with `assignment to entry in nil map`. The panic of a map that is no variable keeps its function and its text (`assignment to an entry of a nil map that is not a variable`).
4. `maps.Copy` loses the check at its start: the assignment in its loop panics by itself now, with the same text. Its comment and `PORT.md` say so.
5. Run every test. A program of the library, of the examples or of the tests that now panics relied on a map that was lost: make the map at the caller, or hand over a pointer to the variable. List each in the entry of the step.
6. SPEC §5: write the rule into the item on nil maps, with the first two lines of the example above. `docs/GUIDE.md` and `docs/AI_GUIDE.md`: where they say that an assignment makes a nil map, say what holds for a parameter (`git grep -n -i 'nil' docs/GUIDE.md docs/AI_GUIDE.md` and read the hits about maps); where they do not show the rule, add one sentence to the part on maps of `docs/GUIDE.md`.
**Tests:** `testdata/run/53.2-nil-map-param` (a program for each of the five lines of the example: the three that make the map print it, with both backends); `testdata/run/53.2-panic-param` and `53.2-panic-receiver` with `want.exit` 2 and the text in `want.stderr`; a parameter that a function literal assigns through; a parameter that the function gave a map first (`if m == nil { m = make(map[string]int) }`) does not panic; the tests of `maps`, with `Copy` into a nil map as a program that panics, as it is today; a unit test of `IsResult`.
**Done when:** the programs give the same with both backends, and every golden file of the lowered form that changed was read.

### 53.3 A method that cannot fail, in an interface that can
**Goal:** a method without `cant` satisfies a method of an interface that has `cant` (answer D3, SPEC O43, §26.2). The library changes in step 53.4.
**Read:** SPEC §5.1, §5.3, §6, §9.1, §9.2 (the tag of an interface method), §21 (`Itab`, and the function that an `Itab` holds), §26.2; `docs/QUESTIONS.md` 61; `internal/types/interface.go` (`missingMethod`, `wrongMethod`), `internal/types/cant.go`, `internal/types/assign.go`; `internal/lower/iface.go` (`itab`, `wrapper`, `wrapperKey`), `internal/lower/cant.go` (`resultShape`).
**Files:** `internal/types/{interface.go,cant.go,assign.go,interface_test.go}`, `internal/lower/{iface.go,cant.go}`, `cmd/varemara/{dev.go,dev_test.go}`, `docs/SPEC.md` (§5.3, §6, §9.1, §21, §26.2), `docs/GUIDE.md`, `docs/AI_GUIDE.md`, `docs/RELEASES.md`, tests, `testdata/run/53.3-*`, `testdata/errors/53.3-*`.
**Tasks:**
1. The checker (`wrongMethod`). A method `have` stands for a method `want` of an interface when the two have the same parameters, the same results and the same `...`, and either both have `cant`, or only `want` has it. The diagnostic `method X cannot fail and the method of the interface can: it needs cant too (SPEC §6)` goes. The other direction stays a diagnostic, with its text: `method X can fail (cant) and the method of the interface cannot`. The same holds between two interface types (`missingMethod`, the first branch): an interface whose method has no `cant` is assignable to one whose method has it.
2. Nothing else of the language changes. `cant` stays a part of a function type (§6): `b.Write`, as a value, is a `func([]byte) int`, and is not assignable to a `func([]byte) int cant`. The method of the interface stays a cant function: a call through the interface is written in one of the three forms of §9.1, and its error is nil when the method behind it cannot fail.
   ```go
   type Buffer struct{ buf [dynamic]byte }

   func (b *Buffer) Write(p []byte) int { // no cant: it never fails
   	b.buf = append(b.buf, p...)
   	return len(p)
   }

   func use(b *Buffer) cant {
   	b.Write(nil)              // the method itself: no error to take
   	var w io.Writer = b       // io.Writer has Write(p []byte) int cant
   	n := try w.Write(nil)     // through the interface: a cant function
   	_ = n
   }
   ```
3. The lowering. The function that an `Itab` holds for a method (`wrapper`) has the shape of the method of the interface. For a method without `cant` in the place of a method with `cant`, write a second function: it has the results of a cant function (`resultShape` of the interface's method: every result through a pointer, the error returned), calls the method, stores its results through the pointers and returns a nil error. `wrapperKey` gets a field for it, since one method may stand in the `Itab` of an interface with `cant` and in that of one without. The function is no step of a route, as the other functions of an `Itab` are none. Add the sentence to SPEC §21 where it describes that function.
4. Generic code. A copy of a generic function is checked with its type arguments (P31), so a call `h.Write(p)` there is the method of the type argument, which may or may not have `cant`. So that one body serves both: **in the body of a generic function, of a method of a generic type, and of a function literal in one, a call of a method that cannot fail may be written in the forms of a call that can.** `try h.Write(p)` calls it. `n, err := h.Write(p)` gives a nil `err`. `_, _ = h.Write(p)` and `_ = h.Close()` drop nothing. The diagnostics `try of ..., which cannot fail` and the count of values of an assignment do not fire there for a call of a method (`check.inst` is not nil while a copy is checked). Outside generic code they fire as before, and for a call of a function that is no method they fire everywhere. Write the rule into SPEC §5.3 and §9.1.
5. `varemara dev nofail <dir>`: for the package in the directory, print a line for every declared function and method (no function literal) that has a bare `cant`, without tags, and whose body has no `fail`, no `try`, and no call of a function, a method, a method of an interface or a function value whose type has `cant`: `<file>:<line>: <name> has cant and cannot fail`, sorted by file and line, with the name as a route writes it (`Buffer.Write`). The exit code is 0. Step 53.4 works from this list. Add it to `devUsage`.
6. SPEC §6: the sentence "A method that satisfies it must be a cant function too" becomes the rule of §26.2. `docs/GUIDE.md` (the part on interfaces and the part on errors) and `docs/AI_GUIDE.md` (rule E1, or beside it) get the rule in two sentences and the example of task 2.
**Tests:** `testdata/run/53.3-nofail-method`: a type whose methods cannot fail, with no result, one result and two results, called through an interface with `cant` in the three forms, and through an interface that another interface is assigned to; a type assertion and a type switch to the interface with `cant`; a method with a value receiver and one with a pointer receiver; the same method in the `Itab` of an interface with `cant` and of one without. `testdata/run/53.3-generic`: one generic function instantiated with a type whose method has `cant` and with one whose method has none, in the three forms. `testdata/errors/53.3-cant.vare`: a method with `cant` for an interface method without; a method value given to a function type with `cant`; `try` of a method that cannot fail outside generic code. The rows of `interface_test.go` for the old diagnostic change to rows that pass. `varemara dev nofail` over a small package under `cmd/varemara/testdata`, with its output as a golden file. `varemara cant` over the program of the first test prints nothing below the interface for the type that cannot fail.
**Done when:** both backends give the same for the two programs, and no test of the library changed: this step takes no `cant` out of `std`.

### 53.4 The library loses the `cant` that nothing needs
**Goal:** a method of the library that never fails has no `cant`, and a program writes `b.Write(p)` as in Go (answer D3, the second half of F3).
**Read:** SPEC §26.2; step 53.3; `std/README.md` (the conventions); `docs/QUESTIONS.md` 61 and 62; the output of `go run ./cmd/varemara dev nofail std/<package>` for `bytes`, `strings`, `fmt`, `hash/crc32` and `crypto/hmac`.
**Files:** the packages of `std` that the command names, their tests and their `PORT.md`; `examples/`, `testdata/run`, `testdata/vtest` where a call changes; `std/README.md`; `docs/GUIDE.md`, `docs/AI_GUIDE.md`, `README.md`; `docs/RELEASES.md`; `internal/e2e` (the test of task 5).
**Tasks:**
1. Run `varemara dev nofail` for every package of the table of `std/README.md`. For each line, take the `cant` out of the declaration. The answer names `bytes.Buffer`, `strings.Builder`, the hashes and what else writes to memory; the list of the command is what counts.
2. Keep the `cant` in two cases, and list each in the entry of the step with its reason. First: the function is used as a value where a function type with `cant` is asked for (the compiler says so when the `cant` is gone). Second: Go's function of that name returns an error that this port does not make yet, and its `PORT.md` says that it will (a deadline, a limit).
3. The callers. The compiler finds every one: `try b.Write(p)` and `_, _ = b.Write(p)` become `b.Write(p)`; `n, err := b.Write(p)` becomes `n := b.Write(p)`, and the code that looked at `err` goes. A call in generic code stays as it is (step 53.3, task 4): `crypto/hmac` calls the `Write` of its hash in the form of a cant call, and keeps doing so, since a hash of a program may fail.
4. A function that had a bare `cant` only because it called such methods has nothing to pass on now: the command names it in a second run. Repeat until it prints nothing but the lines of task 2.
5. A Go test in `internal/e2e` runs `varemara dev nofail` for every package of the table of `std/README.md` and fails for a line that is not in `std/nofail.txt` (one line a function: the import path, the name, the reason of task 2). So a later step of the library does not bring a bare `cant` back.
6. The documents. Every `PORT.md` that says "a bare `cant`" of a method that lost it says what holds now. `std/README.md`, the conventions: a function that cannot fail has no `cant`, also when it fits an interface whose method has one. The blocks of the guides and of `README.md` that call such a method change (rule 4 of M53). `docs/RELEASES.md`: `try b.Write(p)` and `_, _ = b.Write(p)` of 0.6 are diagnostics now, with what to write.
**Tests:** every test of the library, with both backends; the test of task 5; `go run ./cmd/portcheck <import path>` prints nothing for each package that changed; the examples and `docs/docs_test.go`.
**Done when:** the command prints only the lines of `std/nofail.txt`. If the step is too large for one session, split it by rule 9 into `53.4a` (`bytes`, `strings`, `fmt` and the packages under `hash` and `crypto`) and `53.4b` (the rest, and tasks 5 and 6).

### 53.5 A write to a file says how far it came
**Goal:** an error of `os.File.Write` and of `WriteAt` has the metadata `written` (answers D4 and S1, SPEC O44).
**Read:** SPEC §9.1, §17.1, §26.3; `docs/QUESTIONS.md` 147; `std/os/file.vare` (`Write`, `WriteAt`); `std/net/sock.vare` (how a connection sets `written`); `std/net/net.vare` (`Buffers.WriteTo`, which reads it).
**Files:** `std/os/{file.vare,os_test.vare,PORT.md}`, `docs/SPEC.md` (§17.1, §26.3), `docs/RELEASES.md`.
**Tasks:**
1. Every `fail` of `File.Write` and of `File.WriteAt` gets `written: n`: the number of bytes of this call that the system took before the failure. It is 0 for a file that is closed or was never opened, for `AppendMode` and for `NegativeOffset`. `WriteString` passes the error on and needs nothing.
2. The rule of the library does not change (the owner's answer D4): a function returns its results or fails; a read gives its bytes first and fails at the next call; a count that Go returns beside an error is metadata of the error. Write that paragraph into SPEC §17.1, as a row of its table: "a function returns a value and an error together (`Read` with its last bytes and `EOF`, `Write` with `n`, `ParseInt` with the nearest number)" on Go's side.
3. `std/os/PORT.md`: the sentence "the bytes that went out before a failure are not counted" becomes the rule of task 1, and the table of the tags names `written` for the two methods. `net.Buffers.WriteTo` is not changed.
**Tests:** in `os_test.vare`: a pipe (`os.Pipe`) whose reading side is read for 65536 bytes by a second thread and then closed, while the test writes 4 MB to the other side in one call: the error is `File.Write.Failed`, and its `written` is at least 65536 and less than 4 MB. A `Write` to a closed file: `written` is 0. A `WriteAt` with a negative offset: `written` is 0. The tests ported from Go, unchanged.
**Done when:** `varemara test std/os` passes with both backends, and under the tracking allocator no block is left.

### 53.6 The function of a walk gets the error
**Goal:** `filepath.WalkDir`, `filepath.Walk` and `fs.WalkDir` hand an error of the walk to their function, as in Go (answer D7, SPEC O46, §26.4).
**Read:** SPEC §9.6 (lent), §26.4; `docs/QUESTIONS.md` 66; `reference/go/src/path/filepath/path.go` (`walkDir`, `walk`, `WalkDir`, `Walk`) and `path_test.go` (`TestWalk`, `TestWalkDir`, `TestWalkSkipDirOnFile`, `TestWalkSkipAllOnFile`, `TestWalkFileError`, `TestIssue51617`); `reference/go/src/io/fs/walk.go` and `walk_test.go`; `std/path/filepath/{path.vare,PORT.md}`; `std/io/fs/walk.vare`.
**Files:** `std/io/fs/{walk.vare,walk_test.vare,PORT.md}`, `std/path/filepath/{path.vare,path_test.vare,PORT.md}`, the callers (`std/os/dirfs.vare`, `std/archive/tar/writer.vare`, and the tests of `std/os`, `std/testing/fstest` and `std/archive/zip`; `git grep -n 'WalkDir(\|filepath.Walk('` finds all), `docs/SPEC.md` (§26.4), `docs/RELEASES.md`.
**Tasks:**
1. The two types:
   ```go
   // package io/fs
   type WalkDirFunc func(path string, d DirEntry, err error) bool cant
   // package path/filepath
   type WalkFunc func(path string, info fs.FileInfo, err error) bool cant
   ```
   `err` is nil in an ordinary call. The function returns true to go on and false to skip (Go's `SkipDir`): the directory, or for a file the rest of its directory. A function that fails ends the walk, which fails with that error. Go's `SkipAll` stays what it is here: a failure of the function with a tag of its own.
2. The three walks, with Go's order of calls. `WalkDir` calls the function for a directory with a nil error, and reads the directory then. When the reading fails, it calls the function a second time for the same directory, with the error: true and false both go on with the next entry of the parent, and nothing below the directory is visited. When the `Lstat` of the root fails, the function is called once with the root, a zero `DirEntry` and the error, and `WalkDir` returns without a failure unless the function fails. `Walk` reads the names of a directory before it calls the function for it, as Go does (`readDirNames`), and hands the error of that reading, or of the `Lstat` of a file, to the function.
3. The error is lent to the function (SPEC §9.6): the walk holds it and frees it when the function has returned. The function may read it. To end the walk with it, the function fails with a copy:
   ```go
   err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) bool cant {
   	if err != nil {
   		if err.Tag == os.OpenFile.Permission {
   			return false // a directory that may not be read: skip it
   		}
   		fail err.Clone() // any other error ends the walk
   	}
   	println(path)
   	return true
   })
   ```
   `fail err` is a diagnostic there, as for every parameter of the type `error`.
4. The callers: a function that has no use for the error ends the walk with it, as the walk did before: `if err != nil { fail err.Clone() }` as its first statement. `os.CopyFS` and `tar.Writer.AddFS` do so.
5. The tests of Go that were bent are ported as they are in Go: `TestWalk` and `TestWalkDir` with the two directories without permissions (the function gets the two errors, and the walk goes on, or stops when the function fails), `TestWalkFileError` (Go puts a function in place of `os.Lstat`: keep the directory that may be read and not searched, and hand the error to the function), `TestIssue51617` (the function returns false when it is handed the error). `std/path/filepath/PORT.md`: the part "The function of a walk returns a bool and gets no error" is written again, with the table of the two types, and the four tests leave the list of the tests that differ.
**Tests:** the ported tests; a walk over a tree with one directory without permissions that visits every other file; a function that fails with `err.Clone()`: the walk fails with the tag and the route of the error of the reading; `testdata/errors/53.6-fail-lent.vare` with `fail err` in such a function; every test of `std/os`, `std/io/fs`, `std/testing/fstest`, `std/archive/tar` and `std/archive/zip`; under the tracking allocator no test leaves a block, the error of a directory that was skipped included.
**Done when:** `go run ./cmd/portcheck path/filepath` and `io/fs` print nothing, and the tests pass with both backends.

### 53.7 A view of a stack that is gone
**Goal:** `return []T{...}` and `return a[:]` of an array of the function are diagnostics, as `return &x` is (answer S3, §26.5).
**Read:** SPEC §11.2 (the last item), §11.3, §26.5; `docs/QUESTIONS.md` 61 ("What I met"); `internal/types/alloc.go` (`returnedAddress`, `localRoot`).
**Files:** `internal/types/alloc.go` and its test, `docs/SPEC.md` (§11.2, §26.5), `docs/AI_GUIDE.md` (rule M5), `testdata/errors/53.7-view.vare`, the files of `std`, `examples` and `testdata` that the diagnostic finds.
**Tasks:**
1. `returnedAddress` looks at each result of a `return` statement, without its parentheses, for two more forms. A composite literal whose type is a slice type, by its underlying type:
   `cannot return a slice literal: its elements are a variable of this function, which is gone after the return (SPEC §11.2); take the memory from an allocator with make`
   A slice expression (`a[:]`, `a[i:j]`, any of its forms) whose operand is an array that `localRoot` finds, a parameter included. The message has the operand as the source writes it, then the name of the variable:
   `cannot return a slice of a.rows: a is a variable of this function, which is gone after the return (SPEC §11.2); take the memory from an allocator with make`
   A slice expression whose operand is an array literal:
   `cannot return a slice of a literal: the literal is a variable of this function, which is gone after the return (SPEC §11.2); take the memory from an allocator with make`
2. What is not reported, as for `&x`: a result of a function without the statement (`s := []int{1}; return s`), a literal inside a call (`return wrap([]int{1})`), a slice of a slice (`return s[1:]`), a slice of what a pointer leads to (`return p.arr[:]` with a pointer `p`), and a literal of a dynamic array or of an array, which are values. A `return` of a function literal is looked at for the variables of the literal.
3. Build the library, the examples and every test program. A place that the diagnostic finds returns memory that is gone: change it (a variable of the package for a table, `make` for a result), and list each in the entry of the step.
4. SPEC §11.2: the item on `return &x` names the two forms and their messages. `docs/AI_GUIDE.md`, rule M5: one more line of the example, a function that returns a slice literal, with the comment that it does not compile.
**Tests:** `testdata/errors/53.7-view.vare` with a line for each form that is reported (a literal of `[]int`, of a named slice type, in parentheses, as the second of two results; `a[:]`, `a[1:3]`, a parameter that is an array, an array literal) and a line for each form of task 2, without a mark; the unit test of `returnedAddress`, table-driven.
**Done when:** the standard checks pass, and `docs/docs_test.go` with them.

### 53.8 `free` of a string
**Goal:** `free(s)` and `free(s, a)` free a string (answer S4, §26.6).
**Read:** SPEC §11.2 (`free`), §17.1 (the first row of the table), §26.6; `docs/QUESTIONS.md` 61 and 62; `internal/types/alloc.go` (`builtinFree`); `internal/lower/alloc.go` (`free`); `std/strings/memory.vare` (`Free`).
**Files:** `internal/types/alloc.go`, `internal/lower/alloc.go`, their tests, `std/strings/memory.vare`, `docs/SPEC.md` (§11.2, §17.1, §26.6), `docs/GUIDE.md`, `docs/AI_GUIDE.md`, `std/README.md`, `testdata/run/53.8-*`, `testdata/errors/53.8-*`.
**Tasks:**
1. The checker: a value whose underlying type is `string` is accepted by `free`, with one argument or with an allocator as the second, as a slice is. A constant is refused, in the form of the other diagnostics of `free`: `invalid argument: ... for built-in free: a constant string is no memory of an allocator`. The list of what `free` takes, in the message for a wrong type, names a string.
2. The lowering: `free(s)` gives the address of the first byte of `s` back to the allocator (`context.allocator`, or the one that is named), by the function of the runtime that a slice uses. The empty string is no memory: nothing is called for a string of the length 0, which is asked when the program runs. `defer free(s)` reads the allocator at the `defer` statement, as for a slice (§11.2).
3. The rule for the program is the one of a slice: the string starts where its block starts. A part of another string (`s[i:j]`, the result of `strings.TrimSpace`) is not freed; nothing checks that, and the tracking allocator of a test reports it as `bad free`.
4. `strings.Free(s, a)` stays, with the body `free(s, a)`: some 600 places of the library call it, and they are not changed in this step. The places of `std` (13 when this step was written) that write `a.Free(unsafe.Pointer(unsafe.StringData(s)))` because their package cannot import `strings` (`git grep -n 'unsafe.StringData' std | grep Free`) become `free(s, a)`.
5. SPEC §11.2: a string is in the list of what `free` takes, and the sentence "A string is freed by the function of `strings` that matches the one that made it" goes. §17.1: "A string is freed with `free(s, a)`; `strings.Free(s, a)` is the same". The two guides say `free(s)` where they explain how a string is given back, and keep one sentence that `strings.Free` is the same call.
**Tests:** `testdata/run/53.8-free-string`: a string of `strings.Clone` freed with `free(s)`, one of another allocator with `free(s, a)`, the empty string, `defer free(s)` after `context.allocator` changed, each under a tracking allocator that then holds nothing; `testdata/errors/53.8-free.vare`: a constant, and a string with two allocators; the tests of `strings`.
**Done when:** both backends give the same, and the places of task 4 are changed.

### 53.9 Three small things of the library
**Goal:** `bzip2`'s reader has `Close`; `archive/zip` refuses a comment that is too long; `fmt` gives back the memory of a long text (answers S5, S6 and S8, §26.7).
**Read:** SPEC §26.7; `docs/QUESTIONS.md` 124, 127 and 68; `std/compress/bzip2/bzip2.vare` (`NewReader`, `Free`); `std/archive/zip/writer.vare` (`CreateHeader`, `CreateRaw`, `SetComment`); `std/fmt/print.vare` (`pp.init`, `pp.free`, `stackBytes`).
**Files:** `std/compress/bzip2/{bzip2.vare,bzip2_test.vare,PORT.md}`, `std/archive/zip/{writer.vare,writer_test.vare,PORT.md}`, `std/fmt/{print.vare,PORT.md}` and a test file of `fmt`, `docs/SPEC.md` (§26.7).
**Tasks:**
1. `bzip2`: `func (bz2 *Reader) Close()`, without `cant` (step 53.3 lets it be the `Close` of an `io.ReadCloser`). It gives back what `Free` gives back. `Free` stays. Exactly one of the two is called, once, and the `Reader` is not used after it; the comments of both say so. `PORT.md`: the five readers of `compress` are each an `io.ReadCloser`.
2. `archive/zip`: `CreateHeader` and `CreateRaw` fail with a tag of their own, `CommentTooLong("zip: FileHeader.Comment too long")`, when `len(fh.Comment)` is more than 65535, beside the checks of the name and of the extra data and before anything is written. `PORT.md`: the item "A comment of a file with more than 65535 bytes" and the table of the errors say so; it is a difference from Go, which writes a broken archive.
3. `fmt`: the memory that a printer takes beyond its 512 bytes comes from `context.allocator` and is given back before the function that prints returns: in `pp.init` the allocator behind the array is `context.allocator`, and `pp.free` gives back every block (the two buffers, and what `freeText` holds). `Tprintf` and the functions with the suffix `In` keep the allocator that they name for their result. The comments that say "memory of context.temp" change. No function gets a new parameter.
**Tests:** `bzip2`: a reader as an `io.ReadCloser`, closed, under the tracking allocator: no block is left. `zip`: a header with a comment of 65535 bytes is written, one of 65536 fails with the tag by its route, for both functions, and the archive has no entry of the second. `fmt`: `Fprintf` to `io.Discard` of a text of 4000 bytes, 1000 times, with a tracking allocator as `context.allocator` and, as `context.temp`, an arena over a second tracking allocator: the second holds no block afterwards (an arena gives no chunk back before it is destroyed, so one block there means that the printer took memory of `context.temp`), and the first holds nothing at the end; a text of 100 bytes takes no block at all; the tests ported from Go, unchanged.
**Done when:** `varemara test` of the three packages passes with both backends, and `portcheck` prints nothing for them.

### 53.10 The tests of the library leave the compiler
**Goal:** the compiler carries the files of the library that a build reads, and no test file (answer S2, §26.8).
**Read:** SPEC §15 ("The library is tested the same way"), §16.7, §26.8; `docs/QUESTIONS.md` 122; `std/embed.go`; `internal/build/{load.go,test.go,native.go}` for where `std.FS` is read; `go doc embed` on patterns.
**Files:** `std/embed.go`, `std/embed_gen.go` (written by the command), `cmd/stdembed/{main.go,main_test.go}`, `std/embed_test.go`, `docs/SPEC.md` (§16.7, §26.8), `scripts/README.md`, `docs/IMPLEMENTATION.md` (Conventions).
**Tasks:**
1. A pattern of `//go:embed` cannot leave a file out, so the files are named. `cmd/stdembed` walks `std` and writes `std/embed_gen.go`: the variable `FS` with one `//go:embed` line for each directory that has a file to carry, naming its files, sorted. A file is carried when it ends in `.vare` and not in `_test.vare`, or in `.s`, `.c` or `.h`, and lies in no directory named `testdata`. Nothing else is carried: no `PORT.md`, no `README.md`, no `vare.mod`.
2. `std/embed.go` keeps the package comment and gets the line `//go:generate go run ../cmd/stdembed`; the variable moves to the written file, which starts with `// Code generated by cmd/stdembed. DO NOT EDIT.`
3. `std/embed_test.go`: the list that `cmd/stdembed` would write is the list of the file. It fails with `std/embed_gen.go is out of date: run go generate ./std`. So a step that adds a file to the library and forgets the command fails its checks.
4. `varemara test std/<package>` reads the tree and not the copy inside the compiler (it does so already: `LoadTest`, `os.DirFS`). Check that nothing reads a test file or a `testdata` directory from `std.FS`: `git grep -n 'std\.FS'`; `docs/docs_test.go` walks it for the comments of the library, which stay.
5. Add to the Conventions of this guide, under "A step of the library", an item: a step that adds, renames or removes a file of `std` runs `go generate ./std` and commits `std/embed_gen.go`. Add the command to `scripts/README.md`. SPEC §16.7 says what the compiler carries.
6. Measure: the size of `go build -o /tmp/... ./cmd/varemara` before and after. Both numbers go into the entry of the step.
**Tests:** `cmd/stdembed` over a small tree under its `testdata` (a test file, a `testdata` directory, an assembly file, a `PORT.md`): the lines that it writes; `std/embed_test.go`; every test of the repository, since each build reads the library from the new list; `varemara test std/compress/flate`, whose tests read files of `testdata`.
**Done when:** the compiler is smaller by about the size of the test files (the answer measured 7.6 MB), and the entry has the two sizes.

### 53.11 Release 0.6.1
**Goal:** the milestone is closed, and somebody with a program of 0.6 knows what to change.
**Read:** `docs/RELEASES.md`; `docs/ANSWERS.md` (Part 1); SPEC §26.
**Files:** `docs/RELEASES.md`, `docs/SPEC.md` (§26), `cmd/varemara/{run,run_test}.go`.
**Tasks:**
1. `docs/RELEASES.md`, the part 0.6.1: what is new (`free` of a string, a method that cannot fail in an interface that can, `Close` of `bzip2`'s reader), and "What to change in a program of 0.6", one line for each: a nil map that is a parameter (step 53.2), `try b.Write(p)` (53.4), the function of a walk (53.6), `return []T{...}` (53.7), a comment of a zip file that is too long (53.9).
2. SPEC §26: every part that a step of this milestone built is one line that names the section where its rule is now (rule 2 of M53). The parts that M37, M41 and M42 build stay as they are.
3. Version `0.6.1`; tags; publish. The next step is 26.1.
**Tests:** all tests, with both backends; `docs/docs_test.go`.

---

## M26: Outcomes of the library, and JSON

The owner asked for this on 2026-12-12 (SPEC O39): the library and the tools grow outcomes, so that a program or a test that records (SPEC §10.4) sees what the library did for it. SPEC §17.5 has the rules; read it before any step of this milestone. The steps 26.7 and 26.8 are a second request of the same day (SPEC O40): an error, a leaf and a tree are written as JSON by one call and made again by another. Three things hold for every step:

1. **Go's functions keep their names, parameters and results.** A function gets a `grows` list and a `grow` statement, and nothing else of it changes. A test ported from Go passes as before, since it records nothing.
2. **The step is done when `go run ./cmd/portcheck -outcomes <import path>` prints nothing** for each of its packages, every outcome has its test (the ledger of `varemara test` asks for it, SPEC §15), and the `PORT.md` of the package has its section "Outcomes".
3. **No content in a value** (SPEC §17.5, "Values"): a recording is a file that leaves the machine. A reviewer of a step reads every `grow` statement for a value that could carry a secret.

### 26.1 The rule, and the command that checks it
**Goal:** the frame of the milestone: SPEC §17.5 can be checked by a command, and the packages that the tree stands on are kept out of it.
**Read:** SPEC §10, §15 (the ledger), §16.6 (the layer of the runtime), §17.5; `cmd/portcheck` (all files); `std/destiny/{tree.vare,dump.vare}`; `std/PORT-TEMPLATE.md`.
**Files:** `cmd/portcheck/{outcomes.go,outcomes_test.go}`, `testdata/portcheck` (small packages for the test), `std/PORT-TEMPLATE.md`, `std/README.md`, `std/destiny/dump.vare` and its test, `internal/e2e` or `cmd/portcheck` (the test of task 4), `testdata/run/26.1-*`.
**Tasks:**
1. `portcheck` reads the `grows` list of a function and does not count it as a difference from Go's function.
2. `portcheck -outcomes <import path>`: for every exported function and method of the package, look whether its body calls a function of the layer: a function of the package `runtime` that is declared in a file whose name has `_hosted`, `_libc`, `_sys` or the name of a system in it. Print a line for each one that calls the layer, has no `grow` statement, and is not in the table "Grows nothing" of the package's `PORT.md`: `os.Chmod calls runtime.FileChmod and grows nothing`. Print also an outcome of the package that the table "Outcomes" of `PORT.md` lacks, and a row of that table without its `grow` statement. Nothing is printed for a package that is in order.
3. `std/PORT-TEMPLATE.md` gets the section "Outcomes" with its two tables: "Outcomes" (the function, the outcome, each value with what it is) and "Grows nothing" (the function, the function of the layer that it calls, the reason, which is one of SPEC §17.5: it reads the program's own state; another function grows for it, with its name).
4. A Go test fails when a file of `std/runtime`, `std/mem`, `std/sync`, `std/destiny`, `std/testing` or `std/unsafe` has a `grow` statement (SPEC §17.5, "Which not").
5. `destiny.Dump`, `Tree.Dump`, `destiny.Load` and `Tree.Load` set `context.fate = nil` for what they call: the writer or the reader that they are given must not grow leaves on the tree that is being written or read.
**Tests:** `outcomes_test.go`, table-driven over small packages under `testdata/portcheck`: a function that calls the layer and grows, one that does not, one that is listed, a row without its statement, each error tag with its route; a test program that dumps a tree to a file while it records: the file has no leaf of the writing itself; the test of task 4.

### 26.2 `os`: files and directories
**Goal:** opening, reading, writing, closing and changing files and directories are on the tree.
**Read:** SPEC §17.5; `std/os` (every file) and its `PORT.md`; the output of `go run ./cmd/portcheck -outcomes os`.
**Files:** `std/os/*.vare`, `std/os/varemara_outcomes_test.vare`, `std/os/PORT.md`.
**Tasks:**
1. The outcomes, each grown behind the call of the layer that succeeded, with these values: `OpenFile.Opened` (`name`, `flag`), `File.Read.Read` and `File.ReadAt.Read` (`name`, `bytes`), `File.Write.Written` and `File.WriteAt.Written` (`name`, `bytes`), `File.Close.Closed` (`name`), `File.Sync.Synced`, `File.Truncate.Truncated` (`name`, `size`), `Mkdir.Created`, `Remove.Removed`, `RemoveAll.Removed` (`name`, and `entries`, the number of things removed: one leaf, not one for each), `Rename.Renamed` (`from`, `to`), `Symlink.Linked`, `Link.Linked`, `Chmod.Changed`, `Chown.Changed`, `Chtimes.Changed`, `Chdir.Changed`, `ReadDir.Listed` and `File.ReadDir.Listed` (`name`, `entries`), `Pipe.Opened`.
2. A function that only calls these grows nothing: `Open`, `Create`, `ReadFile`, `WriteFile`, `MkdirAll`, `MkdirTemp`, `CreateTemp`, `CopyFS`. A function that reads the state of the process or of a file without changing anything grows nothing and gets its row in "Grows nothing": `Stat`, `Lstat`, `Getwd`, `Getenv`, `Environ`, `Getpid`, `Hostname`, `Readlink`, `Executable`, `UserHomeDir` and the like.
3. The standard input, output and error output are files like any other: a write to `os.Stdout` is `File.Write.Written` with the name `/dev/stdout`. The builtins `print` and `println` are of the runtime and grow nothing.
4. `PORT.md`: the section "Outcomes".
**Tests:** `varemara_outcomes_test.vare`: a test for each outcome that sets `context.fate`, does the thing in a temporary directory, and asks the tree for the route (`ReadFile->OpenFile.Opened`) and the values; a test that a failed call grows nothing (`Open` of a name that is not there leaves the tree empty); the tests ported from Go, unchanged; `portcheck -outcomes os` prints nothing; under the tracking allocator no test leaves a block.

### 26.3 Programs, threads and waiting
**Goal:** a program that was started, a thread that was started, and their ends are on the tree.
**Read:** SPEC §12, §17.5; `std/os/exec`, `std/thread`, `std/time`, and `std/os` (the files for processes) with their `PORT.md`.
**Files:** those packages, a `varemara_outcomes_test.vare` in each, their `PORT.md`.
**Tasks:**
1. `os.StartProcess.Started` (`path`, `args`: the number of arguments, never their text), `Process.Wait.Exited` (`path`, `code`), `Process.Kill.Killed`, `Process.Signal.Signaled` (`signal`). `exec.Cmd.Start`, `Run`, `Output` and `CombinedOutput` call these and grow nothing.
2. `thread.Start.Started` and `Thread.Join.Joined`. The leaf of `Started` is grown by the thread that starts the other, before the new one runs; a thread records with the tree of the function that started it (SPEC §10.2).
3. `time.Sleep`, the timers and the tickers grow nothing: they read a clock and wait. Their rows go into "Grows nothing".
**Tests:** a test for each outcome by its route; a program that is started and ends with the exit code 3 (`code=3`); four threads that each grow a leaf of the test's own, under the thread sanitizer (a file `tsan`), with the count of leaves; `portcheck -outcomes` for the three packages.

### 26.4 `net`
**Goal:** connections and the looking up of names are on the tree.
**Read:** SPEC §17.5; `std/net` (every file) and its `PORT.md`; step 20.2 in `docs/IMPLEMENTED.md` for how a descriptor waits.
**Files:** `std/net/*.vare`, `std/net/varemara_outcomes_test.vare`, `std/net/PORT.md`.
**Tasks:**
1. `Dialer.Dial.Dialed` (`network`, `address`: the address that was reached), `ListenConfig.Listen.Listening` (`network`, `address`), `TCPListener.Accept.Accepted` and the same for the other listeners (`local`, `remote`), the `Read.Read` and `Write.Written` of each kind of connection (`remote`, `bytes`), `Close.Closed` of connections and listeners, `Resolver.LookupHost.Resolved` and the other lookups (`name`, `answers`: how many, not which).
2. The functions `Dial`, `DialTimeout`, `Listen`, `DialTCP` and the like call these and grow nothing. Setting an option or a deadline of a socket grows nothing and has its row.
3. A wait for a descriptor that ends by a deadline or a cancelling is an error, with its route, and no leaf.
**Tests:** a server and a client on the loopback address in one test: the tree has `Listening`, `Dialed`, `Accepted`, the reads and writes with their numbers of bytes, and `Closed` on both sides, each asked by its route; a lookup of `localhost`; `portcheck -outcomes net`; the tests ported from Go, unchanged.

### 26.5 `crypto/tls` and `crypto/x509`
**Goal:** a handshake and the checking of a chain of certificates are on the tree, and no secret is.
**Read:** SPEC §17.5 ("Values"); `std/crypto/tls` (`conn.vare`, `handshake_client*.vare`, `handshake_server*.vare`) and `std/crypto/x509/verify.vare`, with their `PORT.md`.
**Files:** those packages, a `varemara_outcomes_test.vare` in each, their `PORT.md`.
**Tasks:**
1. `Conn.Handshake.Done` (`version`: `1.3`; `suite`: the name of the cipher suite; `server`: the name that the client asked for; `resumed`), grown once for a connection, by the client and by the server. `Conn.Close.Closed`.
2. `Certificate.Verify.Verified` (`subject`: the common name; `chains`: how many).
3. `Conn.Read` and `Conn.Write` of `tls` grow nothing: the connection below them grows its reads and writes, with the bytes that went over the wire. They get their rows.
4. Read every `grow` statement of the two packages once more for what must never be a value: a key, a secret of a session, a ticket, the bytes of a certificate, a random number of the handshake.
**Tests:** a handshake over a pipe of the test and over the loopback address: `Done` on both sides with the version and the suite; a chain that verifies; a handshake that fails grows no `Done`; a Go test reads the dump of a recorded handshake for the bytes of the test's private key and of its session secrets and finds none; `portcheck -outcomes`.

### 26.6 `net/http`
**Goal:** a request and its answer are on the tree, on the side of the client and of the server.
**Read:** SPEC §17.5; `std/net/http` (`client.vare`, `transport.vare`, `server.vare`) and its `PORT.md`.
**Files:** `std/net/http/*.vare`, `std/net/http/varemara_outcomes_test.vare`, `std/net/http/PORT.md`, and `httptest` and `httputil` where they call the layer.
**Tasks:**
1. The client: `Transport.RoundTrip.Sent` (`method`, `host`, `path`), `Transport.RoundTrip.Received` (`status`, `bytes`: the length that the response names, or -1), `Client.Do.Redirected` (`status`, `host`, `path` of where it goes on). A connection that is taken from the pool grows `Transport.RoundTrip.Reused`.
2. The server: `Server.Serve.Serving` (`address`), `conn.serve.Received` (`method`, `path`, `remote`) before the handler is called, and `conn.serve.Sent` (`status`, `bytes`) behind it. The thread of a connection records with the tree of the function that called `Serve` (SPEC §10.2).
3. Never a value: the query of a URL, the user and the password of a URL, a header, a cookie, a body.
4. `Server.Shutdown` and `Server.Close` end the threads of the connections before they return, so that a test may free its tree behind them (SPEC §10.2); where the port does not do that yet, it is a mistake to fix here.
**Tests:** a server and a client in one test, with a redirect: the tree has every outcome by its route, in the order of what happened for one connection; a request with a query and a header `Authorization`: the dump of the tree has neither; a handler's own outcome stands under `conn.serve` in the tree; `portcheck -outcomes net/http`; the HTTP tests of M22, unchanged.

### 26.7 An error as JSON, and back
**Goal:** `err.Json()` writes an error as JSON, and `errors.FromJson` makes an error of it again, which a program holds, asks and passes on as any other (SPEC §9.8).
**Read:** SPEC §9.2 to §9.6, §9.8, §21 (`Tag`, `Site`, `ErrorRecord`, `Value`); `reference/errors/errors.go` (`ErrorJson`, `StackFrame`, `ToJson`, `FromJson`) and the tests of them under `reference/errors/tests`; `std/runtime` (the files of the error record: `fail`, `Clone`, `Route`); `std/destiny/{json.vare,load.vare,loaded.vare}` for how a step that is only a name is kept and matched; `internal/destinycompat` for how a test compares with a Go library.
**Files:** `std/runtime/errjson.vare`, `std/runtime` (an error made of parts), `std/errors/{errors.vare,errors_test.vare,PORT.md}`, `internal/types` (the method `Json` of the type `error`), `internal/lower` (the list of the tags of a program), `internal/errorscompat/{compat_test.go,gen/}`, `cmd/portcheck` (a package of Varemara's own that has a name of Go's), `std/README.md`, `docs/SPEC.md` (§17.2, §21), `NOTICE`, `testdata/run/26.7-*`, `testdata/errors/26.7-*`.
**Tasks:**
1. `err.Json(a mem.Allocator = context.allocator) []byte`, a method like `Route` and `Trace`: the object of SPEC §9.8, with the keys in that order, the metadata in the order of its keys, and a string written by the rules of JSON. It is written by the runtime's own few lines and not by `encoding/json`, so that a program which never names that package does not carry it. A reduced error (§9.4) has its tag and its message and no steps. A nil error is the panic `nil error`.
2. The package `errors`, Varemara's own, with one function: `FromJson(data []byte, a mem.Allocator = context.allocator) error cant Malformed, TooLarge`. Go's package of that name is not ported (SPEC §17.2): the table of `std/README.md` says "Varemara's own" for it, and `portcheck` compares such a package with nothing.
3. The error that comes back is one block of `a`, as an error of `fail` is: its message, its steps, its keys and values, all as bytes of that block. `Clone`, `free`, `Route`, `HasRoute`, `Trace`, the reading of values, `Full` and `fail err` work on it as on any error. A step is a name (function, type, package); `HasRoute` matches it as text, by the rule of §8.5, and `Trace` writes `(from outside)` where it has no file. `Route` gives all the steps that were read: nothing is taken off for the route of the reader, also when both begin with `main`. Write the layout into SPEC §21.
4. The tag. A program that reaches `FromJson` has the list of its tags as constant data: every tag of a `cant` list of a function of the program (§16.5), with its function. `FromJson` looks for the tag whose name is `Tag` and whose function is the last step (function, type, last part of the package's path). Exactly one: the error has that tag, and `err.Tag == Repo.Save.Exists` is true. None, or more than one: the error has a tag from outside, which is in the error's own block: its `Name` and `Func` are the names that were read, it is equal to no other tag, and it lives as long as its error.
5. What is refused. `Malformed`: text that is no JSON, or no object with a `Tag` that is a string; the error has the place in the text under `offset`. `TooLarge`: more than 1024 steps, more than 1024 values, or more than 1 MB of text; a text from outside must not make a program take memory without end. A key that is not known is skipped, as `encoding/json` does. A value of the metadata that is a whole number is an integer, another number a float; an object, an array or `null` is kept as the string of its JSON. The text of `OriginalErr`, which a Go program may have written, becomes the value of the key `OriginalErr`.
6. `internal/errorscompat`, in the way of `internal/destinycompat`: a Go program of the module `gen`, built against `reference/errors`, writes errors as JSON, and Varemara reads them; Varemara writes, and the Go program reads with its `FromJson` and answers `HasRoute` for a list of routes. Both sides must agree.
**Tests:** table-driven in `errors_test.vare`: an error with every kind of value, through a thread, reduced, with a string that needs every escape: written, read back, and equal in tag (`==`), message, route, keys and values; a tag that the program does not have; two packages with one last name; each kind of `Malformed`, and `TooLarge`, by their routes; read back and passed on with `fail` through two functions, the route still the one that was read; under the tracking allocator no block is left; the test of task 6; a program that never calls `FromJson` has no list of tags (its size is the one before).

### 26.8 A leaf and a tree as JSON, and back
**Goal:** the same for outcomes: one leaf, and a whole tree, each by one call (SPEC §10.3).
**Read:** SPEC §10.3; `std/destiny/{json.vare,dump.vare,load.vare,loaded.vare}`; step 26.7.
**Files:** `std/destiny/{json.vare,leafjson.vare}`, their tests, `std/destiny/PORT.md`, `internal/destinycompat`, `testdata/run/26.8-*`.
**Tasks:**
1. `tree.Json(a mem.Allocator = context.allocator) []byte`: the tree as one object of JSON, the line that `Dump` writes for the whole tree. Unlike `Dump` it frees nothing: the tree keeps its leaves. `destiny.TreeFromJson(data []byte, a mem.Allocator = context.allocator) *Tree cant Malformed, TooLarge` makes a tree of it, as `Load` makes one of a file with that one line.
2. `leaf.Json(a mem.Allocator = context.allocator) []byte`: one leaf that stands alone: `Tag`, `Tick`, `Metadata`, and `StackFrames`, the steps of its route from the root of its tree.
3. `tree.LeafFromJson(data []byte) *Leaf cant Malformed, TooLarge` grows that leaf on a tree: it is kept as a leaf that was read from a recording is (§10.3), so its steps and its tag are names, and every question of the tree finds it. It keeps its tick when the tree is not past it, and the tree moves on to that tick; otherwise it gets the tick of the tree, since the ticks of a tree never go back. The leaf that is returned belongs to the tree.
4. The limits and the refusals of step 26.7, with the same tags of their own functions. `tree.Json` and `leaf.Json` are written by the writer of `Dump`, not by `encoding/json`.
5. `destiny.Dump`, `ToJson`, `FromJson` and `Load` stay as they are: `Json` and `TreeFromJson` are the same form in one call.
**Tests:** a tree with leaves on three paths, a tape and every kind of value: `TreeFromJson(tree.Json())` answers `Routes`, `Counts`, `Find` and `Never` as the tree does, and written again gives the same bytes; every leaf of a tree sent one by one to a second tree, which then has the routes and the ticks of the first; a leaf that is behind the tick of its new tree; each refusal by its route; the line of `tree.Json` read by the Go package, and a line of the Go package read by `TreeFromJson` (`internal/destinycompat`); under the tracking allocator no block is left.

### 26.9 Every other package, the guides, release 0.6.2
**Goal:** every package of the library is in order, and somebody who writes Varemara, a person or an assistant, knows the rule.
**Read:** SPEC §17.5, §10; `docs/AI_GUIDE.md` (section 6 and the last section); `docs/GUIDE.md` (the section on outcomes); `std/README.md`.
**Files:** the packages that the command names, their `PORT.md` and tests, `std/README.md`, `docs/AI_GUIDE.md`, `docs/GUIDE.md`, `examples/recording/` (a program, its test, `want.txt`, `README.md`), `examples/README.md`, `internal/e2e` (the test of task 1), `docs/RELEASES.md`, `cmd/varemara/{run,run_test}.go`.
**Tasks:**
1. Run `portcheck -outcomes` for every package in the table of `std/README.md`. Each line that it prints is settled by SPEC §17.5: an outcome with its test, or a row in "Grows nothing". A Go test runs the command for every package of the table and fails for a line. The table gets the column "outcomes": their number, or `none`.
2. `docs/AI_GUIDE.md`, section 6, gets the part "What the library records, and JSON", with these rules, each with a short example that `docs/docs_test.go` compiles or runs:
   - L1. The library grows an outcome where it touches the outside: a file, a connection, a program, a thread, a step of a protocol. A test that sets `context.fate` sees them without anything else.
   - L2. Ask the tree for what the code did to the outside, by its route (`tree.HasRoute(load->ReadFile->OpenFile.Opened)`), in place of a fake of the file system or of the network.
   - L3. In your own code, grow an outcome in every function that touches the outside through something that the library does not see (a device, a function of C), and where your program decides something that a reader of a recording wants to know. A function that only calls others that grow needs none.
   - L4. A value says which thing and how much: a name, an address, a count, a code. It is a bool, a number, a string or a tag; a pointer cannot be one. Never the content: no bytes that were read or written, no key, no password, no header, no query of a URL, no arguments of a program.
   - L5. A failure is an error with its route and no outcome. Do not grow `Failed`.
   - L6. Free a tree only when nothing can still grow on it: join the threads that were started under it, and shut a server down, first.
   - L7. The reads and writes of a busy program are many leaves: cut a tree with `Without` and `Only` before you print it, and stop the recording below a function with `context.fate = nil` where a part is of no interest.
   - L8. `runtime`, `mem`, `sync`, `destiny` and `testing` grow nothing, and code that an allocator calls must not grow.
   - L9. `err.Json()`, `leaf.Json()` and `tree.Json()` write JSON, and `errors.FromJson`, `tree.LeafFromJson` and `destiny.TreeFromJson` read it back. `encoding/json` does not do it by itself: a struct with an error in it is written field by field. What goes out is every value of the error or the leaf, so L4 holds for the values of a `fail` too when its error may leave the program.
   - L10. An error that was read back is an error: hold it, ask it, pass it on with `fail`. Its tag is your program's tag when your program has that tag at that function; otherwise ask it by its route, which is matched as text, and do not keep its tag longer than the error. JSON from outside is not to be trusted: `FromJson` refuses what is too large, and a tag or a route that it carries is a claim of whoever sent it.
3. The last section of `docs/AI_GUIDE.md` ("Before you say that it is done") gets the line: every function of yours that touches the outside grows, and no value carries content.
4. `docs/GUIDE.md`: a part "What the library records" in the section on outcomes, with the program of `examples/recording` and the drawing of its tree.
5. `examples/recording`: a program that reads a file of settings, asks a server of its own test over HTTP on the loopback address, and writes a file; its test records, prints the tree without the reads and writes, and asks for three routes.
6. `docs/RELEASES.md`; version `0.6.2`; tags; publish. The next step is 37.1.
**Tests:** the Go test of task 1; `docs/docs_test.go` over the two guides; the example in the end-to-end tests, with both backends; `varemara test std/...` with every backend: the ledger names no outcome without a test; all tests.

---

## M37 to M45: The language, the library and the tools

The owner asked for these milestones on 2026-12-12 (SPEC O34, O35, O37, O38), and on the same day put them here, before the evidence of M27 to M33 and before the other systems (SPEC O41). SPEC §24 has the additions to the language, §25 the tools, §17.2 the packages, and §26 what the owner's answers added. These rules hold for every step of M37 to M45:

1. **A change of the language is done everywhere in its step:** the rules move from SPEC §24 or §26 into the section where they belong; the checker, the lowering and both backends have it; the two guides and their table "What is not there" change; and, once M42 is done, the front end in Varemara has it too (its parser, its checker and its printer), so that `go test ./internal/frontcompat` passes.
2. **Port from Go** what Go has: the packages, the behaviour of `gofmt`, the choice of versions, the files of a fuzzer, the format of a profile. `NOTICE` names each in the step that brings it in. A new package of the library gets its row in the table of `std/README.md`.
3. **Nothing is published by an assistant** to a registry or a public server, and no test fetches anything from the internet: a test of fetching uses git repositories that it makes in a temporary directory.
4. **A tool that is missing** (rule 9 of the Rules): the test that needs it is skipped with a message that names it, the step writes the install command to `docs/QUESTIONS.md`, and its entry in `docs/IMPLEMENTED.md` lists what did not run. A check that did not run is never written down as passed.
5. **The part of a feature that needs a Mac** (the file format of macOS, its debugger, its signals) is in M50 to M52.
6. **What M27 to M36 build is not there yet.** These milestones stood behind M36 when they were written, and some steps leaned on what is now behind them. Each such step says what it does without it, and the step that builds the missing part says what it takes over. In short:
   - No rule gets an identifier here, and no package a `VL-` rule: the steps 27.1 to 27.3 mark every rule of the spec and every package, these included.
   - No step here writes a shape of the checked mode or a part of the validator, or teaches the generator of random programs: M29 and M30 are written for the whole language.
   - The native backend knows x86-64 only, and the one system is Linux. arm64 gets its part of the debugger, of the profile, of signals and of `reflect.Value.Call` in step 36.9, Android its signals in step 35.3.
   - `-cover` (step 27.8) is behind step 42.11, which writes the counters that fuzzing needs. The safety profile (M31), the manifest of a build (step 32.3) and the tags of a build (step 34.2) are behind M37 to M45: the steps 31.2, 31.3, 31.8, 32.1, 32.3, 34.1, 34.2, 34.5, 35.3, 35.6 and 36.9 have the tasks that the steps 37.2, 40.5, 40.6, 41.6, 41.9, 42.7, 43.3 and 44.4 gave up.

## M37: Small things of the language and of its tests

### 37.1 `min`, `max` and `clear`
**Goal:** SPEC §24.1.
**Read:** SPEC §24.1, §4.4, §7.1; Go's specification on the three builtins.
**Files:** `internal/types/builtins.go`, `internal/lower`, both backends, `docs/SPEC.md`, `std` (the places with a comment that says `min` is missing), tests, `testdata/run/37.1-*`, `testdata/errors/37.1-*`.
**Tasks:** the three builtins with Go's rules for types and constants, and for NaN and the two zeros; `clear` for a map, a slice and a dynamic array; in the ported packages, put Go's `min`, `max` and `clear` back where the port wrote an `if` or a loop for them (their `PORT.md` lists the places).
**Tests:** every ordered type, constants, NaN and zeros, with every backend; the diagnostics for a type without an order, for no argument, and for `clear` of an array.

### 37.2 `init`
**Goal:** SPEC §24.2.
**Read:** SPEC §24.2, §8.1, §13.1, §16.5.
**Files:** `internal/types`, `internal/lower/static.go`, `std/runtime`, `docs/SPEC.md`, tests, `testdata/run/37.2-*`, `testdata/errors/37.2-*`.
**Tasks:** the functions `init` of a package, in the order of §24.2, called by the code that gives the package's variables their values; always part of a program that has the package. The order is Go's: the `init` functions of a package run right behind its own variables, and the packages in the order of their imports. A package may have several: each has a symbol with its number (`<package>_init_1`), and in a route each is the step `init`. A function literal in one is numbered on from the literals in the values of the package's variables, which are `init.func<n>` already (§21). A freestanding program runs them in `vr_init()`. Two sentences of §24.2 wait for what they stand on, which is behind this step now: a library runs its `init` functions when it is loaded (step 34.5 builds that), and an `init` is a start function of the safety profile (step 31.2 builds that). Leave both sentences in §24.2 when the other rules move. Where a ported package works its tables out in a variable's value because it had no `init`, the port stays as it is: a table as data is better (§16.5). The milestone is closed by step 37.5.
**Tests:** the order across files and packages, printed; an error that a function called from `init` makes and `init` handles, whose route is printed (it starts below `init`, §8.5), and a panic there, whose route starts with `init` (§7); a panic in `init`; calling or naming `init` (diagnostics); a freestanding program.

### 37.3 Test files of another package
**Goal:** a test file may say `package x_test`, as in Go (answer D6, SPEC O45, §26.9).
**Read:** SPEC §4.1, §12.3 (`//vare:nostep`), §15, §26.9; `docs/QUESTIONS.md` 34, 39, 57 and 184; `internal/build/test.go` (all of it: `LoadTest`, `testFuncs`, `testMain`, `TestTags`), `internal/build/load.go` (`parse`, `packageName`, `imports`), `internal/types/decl.go` (the diagnostic `package %s; expected package %s`); how Go does it: `reference/go/src/cmd/go/internal/load/test.go` (the comment of `TestPackagesFor`).
**Files:** `internal/build/{test.go,load.go}` and their tests, `internal/types/decl.go`, `cmd/varemara/test.go`, `docs/SPEC.md` (§4.1, §15, §26.9), `docs/GUIDE.md` (the part on tests), `docs/AI_GUIDE.md` (section 5), `testdata/vtest/37.3-*`, `testdata/errors/37.3-*`.
**Tasks:**
1. The rule. In a directory whose package is `x`, a file that ends in `_test.vare` starts with `package x` or with `package x_test`. The files with `package x_test` are a second package, the outer test package of the directory. It exists only in the program of `varemara test`, with the import path of `x` and `_test` behind it. It is a package like any other: it imports `x` by its import path, sees only what `x` exports, and has no `//vare:nostep` unless its own files say so.
   ```go
   // stack_test.vare
   package stack_test

   import (
   	"example.org/kit/stack"
   	"example.org/kit/stackio" // it imports stack: allowed here, since nothing imports stack_test
   	"testing"
   )

   func TestPush(t *testing.T) {
   	s := stack.New[int]()
   	defer s.Free()
   	s.Push(1)
   	if got := stackio.Count(&s); got != 1 {
   		t.Errorf("Count() = %d, want 1", got)
   	}
   }
   ```
2. The package under test is as before: the files that are no test files and the test files with `package x`, as one package. So a test file with `package x` may export a name for the outer tests (Go's `export_test.go`), and that name is there only in the program of the tests.
3. The loader (`LoadTest`): split the test files of the directory by their package clause, load the outer package after the package under test with its own imports, and check it as a package. The program has one copy of every package. The outer package may import a package that imports `x`; `x` and its own test files may not, as before (a cycle).
4. The program. `testMain` imports both packages and gives `testing.Main` the tests of the package under test first, then those of the outer package, each in the order of the source (the name of the file, then the place in it). That is Go's order. Benchmarks are found in both in the same way. Two tests of the two packages may have one name; `-run` then runs both.
5. What does not change: the report, the leak check and the ledger. The tags that the ledger asks for are those of `x` (§15), and a test of the outer package marks them as a test of `x` does.
6. The diagnostics. A file that is no test file with `package x_test` in the directory of `x`: `package x_test; expected package x`, as today. A test file with a third name: `package y_test; expected package x or x_test`. The outer package naming something of `x` that is not exported: the diagnostic that any package gets. A directory that has only test files, some `package x` and some `package x_test`, is the package `x` with its outer tests. A program of tests that also imports a real package with the import path of the outer package: `package <path>_test is the outer test package of <path> in this program`.
7. `varemara test dir/...` counts a directory with only outer test files as one with tests. `varemara build` and `varemara run` never read a test file, as before.
8. SPEC §4.1 and §15 get the rule (rule 1 of this part): the items of §15 that say what a test file cannot do ("A package that `testing` itself imports ... cannot import it back", "A test file cannot import a package that imports the package under test") say that the outer test package can.
**Tests:** `testdata/vtest/37.3-outer` (a package with a test in `package x`, a test in `package x_test`, and an `export_test.vare`; `want.txt` with `-v` shows Go's order); `37.3-outer-import` (the outer test imports a package that imports `x`); `37.3-outer-ledger` (a tag of `x` that only an outer test asks for by its route: no `untested tags`); `testdata/errors/37.3-*` for the diagnostics of task 6; the Go tests of `internal/build` for the split of the files, table-driven, and one in the way of `nostep_test.go` (a small library with a `//vare:nostep` package laid over the real one): a function of the outer test package of that package is a step of a route; every existing package of tests, unchanged.
**Done when:** the three packages pass with both backends, and `varemara test std/...` passes as before.

### 37.4 The tests that waited for it
**Goal:** the tests of the library that were moved, renamed or left out because a test file belonged to its package stand where Go has them.
**Read:** step 37.3; `docs/QUESTIONS.md` 39, 57 and 184; the `PORT.md` of `hash`, `cmp`, `slices`, `os`, `io/fs`, `testing/fstest`, `net/http`, `net/http/httptest`, `net/http/httputil` and `thread`, each for its part on tests.
**Files:** the test files named below, the `PORT.md` of those packages, `std/README.md` (the numbers of tests).
**Tasks:**
1. `net/http`: the 53 tests of `std/net/http/httptest/transport_test.vare` that are tests of `net/http` in Go move to `std/net/http/transport_test.vare`, `package http_test`; the two of `std/net/http/httputil/dump_test.vare` that `PORT.md` names (`TestTransportEmptyMethod`, `TestH12_AutoGzipWithDumpResponse`) move to the files that Go has them in.
2. `io/fs` and `os`: the tests of `std/testing/fstest/iofs_test.vare` move to `std/io/fs`, and those of `std/testing/fstest/dirfs_test.vare` to `std/os`, each as the outer test package and under Go's file name.
3. `cmp`: `TestSort` moves from `slices` to `std/cmp/cmp_test.vare`, `package cmp_test`.
4. `hash`: `TestMarshalHash` (`reference/go/src/hash/marshal_test.go`), which was left out as a cycle, is ported as `package hash_test`.
5. `thread`: `std/thread/thread_test.vare`, `package thread_test`, with the cases of `testdata/vtest/9.3-thread`, so that `varemara test std/thread` has tests and its tag is asked for by a route. The package under `testdata/vtest` stays: it is a test of the language.
6. Nothing else moves. A test that passes inside its package stays there, also where Go has it in `x_test` (the tests of `unicode`, `time`, `sync` and the others that their `PORT.md` names): moving it shows nothing new.
7. The `PORT.md` files say where each test is now, and the sentences about a cycle go. `std/README.md` has the new numbers.
**Tests:** `varemara test` of each package named, with both backends; the ledger of `net/http`, `io/fs`, `os`, `cmp`, `hash` and `thread` names no tag without a test; the number of tests of the library is the number before plus `TestMarshalHash` and the tests of `thread` (the entry has both numbers).
**Done when:** `varemara test std/...` passes, and no test is in two places.

### 37.5 The lock of `varemara cant`
**Goal:** a file holds the tree of what a function can't do, and a test fails when the tree changes (answer D12, SPEC O48, §26.10).
**Read:** SPEC §9, §15 (the ledger), §16.1 (`varemara cant`), §26.10; `cmd/varemara/{cant.go,cant_test.go,test.go}`; `internal/routes/tree.go` (`Tree`, `Find`); AGENTS.md ("Error handling").
**Files:** `cmd/varemara/{cant.go,cantlock.go,cantlock_test.go,test.go}`, `docs/SPEC.md` (§15, §16.1, §19, §26.10), `docs/GUIDE.md`, `docs/AI_GUIDE.md` (section 5), `examples/service/cant.lock`, `testdata/vtest/37.5-*`, `docs/RELEASES.md`, `cmd/varemara/{run,run_test}.go`.
**Tasks:**
1. The file is `cant.lock` in the directory of a package. It is text:
   ```
   # varemara cant -lock wrote this file. varemara cant -check and varemara test compare it.

   == Pay
   <the tree, as "varemara cant <dir> Pay" prints it>

   == UserService.CreateUser
   <the tree>
   ```
   A part starts with `== ` and the name of the function as a route writes it, and ends with one empty line. The parts are in the order of their names, by their bytes. A line that starts with `#` before the first part is a comment.
2. `varemara cant -lock [dir] <Func>` works out the tree as the command does without the flag, and writes it into `cant.lock` of `dir`: the part of that function is added or replaced, and the other parts stay byte for byte. It prints nothing. `varemara cant -lock -all [dir]` writes every part of the file again, for the functions that the file names.
3. `varemara cant -check [dir]` works out the tree of every function of the file and compares the text. For a part that differs it prints `cant.lock: the tree of <Func> changed`, then the lines of the file with `- ` in front, then the lines of the program with `+ ` in front. For a function that the program no longer has: `cant.lock: no function <Func>`. The exit code is 1 when a line was printed, and 0 otherwise. A directory without the file: 0, and nothing is printed.
4. `varemara test`: when the directory of the package has a `cant.lock`, the command checks it when every test has passed, where the ledger is checked: not with `-run`, and not when a test failed. The flag `-no-lock` turns it off. A difference prints the lines of task 3, then `FAIL` and the line `FAIL` with the import path, and the exit code is 1.
5. The tree is the one of `varemara cant`: of the package in the directory with what it imports, without its test files. `varemara test` builds another program, with the test files; so it loads the package once more as `varemara cant` does (`build.Load`), only when the file is there.
6. The errors of the command, with `rm4n0s/errors`, a tag and a route test each: `CantLockRead` (the file cannot be read), `CantLockMalformed` (text before the first part that is no comment, a part without a name, a name twice; with the line), `CantLockWrite`. `-lock` and `-check` together, `-lock` with `-routes`, and `-all` without `-lock` are `CantUsage`.
7. `examples/service` gets a `cant.lock` for the function that its README shows, and its tests run with it.
8. The documents. SPEC §16.1: the row of `varemara cant` and of `varemara test`; §15: an item "The lock"; §19 loses "Locking the architecture". `docs/GUIDE.md` (the part on `varemara cant`) and `docs/AI_GUIDE.md` (section 5, a rule R4): lock the functions whose failures are a promise to their callers; when the tree changes on purpose, write the file again with `-lock -all` and read the difference in the review; never write it again to make a test pass.
9. `docs/RELEASES.md`; version `0.6.3`; tags; publish. The next step is 38.1.
**Tests:** `cantlock_test.go`, table-driven: a file with two parts, read and written back the same; `-lock` adds a part between two others; `-check` with nothing changed, with a new tag below a function, with a function that is gone; each error tag with its route. `testdata/vtest/37.5-lock` (a package with a `cant.lock` that fits: `want.txt` is the usual report) and `37.5-lock-changed` (the file names a tag that the code no longer has: `want-fail` with the lines of task 3 and `FAIL`); the package of `examples/service` in the end-to-end tests.
**Done when:** the two packages give their reports with both backends, and all tests pass.

## M38: Embedding

### 38.1 Embedded fields
**Goal:** the fields of §24.3.
**Read:** SPEC §24.3, §5; Go's specification on struct types and selectors.
**Files:** `internal/parser`, `internal/ast`, `internal/types/{embed.go,selector.go,lit.go}`, `internal/lower` (the path of a selector), tests, `testdata/run/38.1-*`, `testdata/errors/38.1-*`.
**Tasks:** a field without a name, of a type or a pointer to one, with Go's rules for what may stand there (the name of a type or a pointer to one; no pointer to a pointer, no pointer to an interface, no type parameter); the search for a field by depth, with the diagnostic for a name that two fields of one depth have (a struct that embeds itself by value is the mistake that it is today, a type that holds itself); literals; the layout, which is that of a field with a name; the lowering of `x.f` to the path of fields that the checker found, through pointers too.
**Tests:** fields three deep, through pointers, shadowed and ambiguous; the diagnostics; the size and the offsets against the same struct with named fields.

### 38.2 Promoted methods, and interfaces
**Goal:** the methods of §24.3, with every backend.
**Read:** SPEC §24.3, §5.1, §8.1, §21 (Itab).
**Files:** `internal/types/methodset.go`, `internal/lower/embed.go`, `internal/routes`, both backends where a new operation needs it, tests, `testdata/run/38.2-*`.
**Tasks:** the methods of an embedded field are methods of the outer type, with Go's rules for values and pointers; a call of one is a call of the inner method on the inner field; for an interface the compiler writes a small function that finds the field and calls on, which is no step of a route; a struct that embeds an interface; an interface that embeds interfaces, which the checker has already (`internal/types/interface.go`) and which gets its test here.
**Tests:** a method called directly, through an interface, as a method value and deferred; the route of an error from a promoted method, which names the inner type; `varemara cant` over one.

### 38.3 Descriptions, printing and JSON
**Goal:** the library sees embedded fields.
**Read:** SPEC §21 (shapes), §24.3; Go's `encoding/json` on embedded structs, and its tests for them.
**Files:** `std/runtime/shape.vare`, `internal/lower/shape.go`, `std/fmt`, `std/encoding/json` and its `PORT.md`, `docs/SPEC.md` (§21, with its sentence on structs without embedded fields in the part on shapes).
**Tasks:** the flag of an embedded field in the description of a struct; `fmt` prints as Go; `encoding/json` gets the rules and the tests for embedded structs that its port left out.
**Tests:** Go's tests of both packages for embedded fields, ported and no longer listed as left out.

### 38.4 The library gets its embedded structs back
**Goal:** the ported packages have Go's API where the missing embedding had changed it.
**Read:** every `PORT.md` for the word "embed".
**Files:** the packages found, their `PORT.md`, `cmd/portcheck`, `std/README.md`, `docs/GUIDE.md`, `docs/AI_GUIDE.md`, `docs/RELEASES.md`, `cmd/varemara/{run,run_test}.go`.
**Tasks:** list the places from the `PORT.md` files; where Go's exported type embeds another (`bufio.ReadWriter`) put it back, so that a program written for Go's API fits; where the embedding is inside a package, leave the port. A program of an earlier version that used the named field still builds, because the embedded field has that name. Change `cmd/portcheck` so that a method which Go's type has through an embedded field counts as present when the port's type has it the same way. Version `0.6.4`; tags; publish.
**Tests:** Go's tests of those packages for the promoted methods; `portcheck` is silent.

## M39: Complex numbers

### 39.1 The types, the literals and the builtins
**Goal:** the checker of types knows SPEC §24.5.
**Read:** SPEC §24.5, §5, §7.1; Go's specification on complex types and constants.
**Files:** `internal/token` and `internal/lexer` (the literal that ends in `i`), `internal/ast` and `internal/parser` (its node), `internal/types/{complex.go,const.go}`, tests, `testdata/errors/39.1-*`.
**Tasks:** literals that end in `i`; `complex64` and `complex128`; `complex`, `real`, `imag`; constants that are complex, with Go's rules for when one fits a real type; the operators and conversions that are allowed.
**Tests:** table-driven over expressions and their types and constant values; the diagnostics (an order of complex numbers, a conversion to a float).

### 39.2 Lowering and the backends
**Goal:** complex numbers run.
**Read:** SPEC §16.4, §21, §24.5; Go's `runtime/complex.go` for the division, and `reference/go/src/cmd/compile/internal/ssagen/ssa.go` (the cases of `OMUL` and `ODIV` for complex numbers) and `cmd/compile/internal/walk/expr.go` for how Go works out a `complex64`.
**Files:** `internal/lower/{complex.go,shape.go}`, `std/runtime/{complex.vare,shape.vare}`, both backends, `docs/SPEC.md` (§4.4, §21), tests, `testdata/run/39.2-*`.
**Tasks:** a complex number as two floats in the lowered form, so that no backend needs a new kind of value: a variable of a complex type is two variables, and an operation on it is operations on floats; in memory, at a call and at a return it is a struct of two floats (§16.4, §21); the division as a function of the runtime, ported; equality; passing and returning; the hash of a complex key of a map. The bits must be Go's, and Go does not work in `float32` for a `complex64`: it multiplies in `float64` and makes the result narrow, and it divides by making both numbers `complex128`, calling the division of the runtime, and making the result narrow. Do the same. The two kinds of the descriptions of types come with this step (`std/runtime/shape.vare`, `internal/lower/shape.go`, SPEC §21): the hash and a complex number in an interface need them. `print` and `println` write a complex number as Go's do; add it to the list of SPEC §4.4.
**Tests:** arithmetic at the limits (infinities, NaN, zeros of both signs) with the bits of every result printed, the same with every backend; the golden output is Go's for the same program (the way of `internal/mathcompat`).

### 39.3 `math/cmplx`, and the parts of `strconv` and `fmt`
**Goal:** the library for them.
**Port from:** `reference/go/src/math/cmplx`; `reference/go/src/internal/strconv/{ctoa.go,atoc.go}` with their tests, into the package where the port of `strconv` has its other files; the parts of `reference/go/src/fmt/{print.go,format.go,scan.go}` for complex numbers.
**Tasks:** a step of the library (Conventions) for `math/cmplx`; `ParseComplex` and `FormatComplex`; `%v`, `%f`, `%g` and `%e` of a complex number, and the scanning of one; `encoding/json` refuses the two kinds of step 39.2 as Go does, and `reflect` reads them later. Version `0.6.5`; tags; publish.
**Tests:** Go's tests of the three, ported; `portcheck` is silent.

## M40: Reflection

### 40.1 What a program must carry
**Goal:** the descriptions that `reflect` needs, and only in a program that reaches the functions which read them (§24.6).
**Read:** SPEC §24.6, §16.5 (what a program has), §21 (shapes, Itab); Go's `internal/abi/type.go` for what Go keeps.
**Files:** `std/runtime/shape.vare`, `internal/lower/shape.go`, `internal/routes` or where reaching is worked out, `docs/SPEC.md` (§21), tests.
**Tasks:** the description of a type gets what is missing for `reflect`: the methods with their names and types, the tags of fields in full, the package of a name, whether a field is exported. The description of a function type has its parameters and its results with their types, whether the last parameter takes any number of values, and whether it is `cant`; that of a method is such a type with the receiver first, and the address of the function, which step 40.5 calls. Write the new fields into SPEC §21; the rule of §24.6 for which descriptions and which methods a program has; the size of a program that prints one number does not change: measure its native executable before and after the changes of this step, and write both numbers into the entry. What a test holds from then on does not depend on the runtime of later steps: the dump of the descriptions of that program has no method.
**Tests:** the descriptions of a list of types as a golden dump; the sizes of three programs (without `reflect`, with it, with a method asked by name).

### 40.2 `reflect.Type`
**Port from:** `reference/go/src/reflect/type.go`, as far as §24.6 has it.
**Tasks:** `TypeOf`, `Kind`, and the methods of `Type`; `StructField`, `StructTag`, `Method` (its field `Func` comes with step 40.5); two types are equal when they are the same description. `Implements`, `AssignableTo`, `ConvertibleTo` and `Comparable` are kept: they are answered from the descriptions as Go answers them from its own. `Type` is an interface, as in Go. A type that Go does not have (a dynamic array, a cant function, a vector, and `error`, `tag`, `route` and `place`, which are kinds of their own in §21) has a `Kind` of its own, behind Go's. `PORT.md` lists what is left out: what §24.6 names as not there, and what is about channels.
**Tests:** Go's `all_test.go` for types, ported as far as the API goes; `portcheck` is silent.

### 40.3 `reflect.Value`: reading
**Port from:** `reference/go/src/reflect/value.go`.
**Tasks:** `ValueOf`; the kind and the numbers, strings and bools; fields, elements, the entries and the walk of a map (in its order, P16); `Elem`, `Interface`, `IsNil`, `IsZero`, `IsValid`; a value of an interface that is asked for the wrong thing fails as Go panics, with Go's text. Every function that makes memory takes the allocator as its last parameter (§17.1) and says "Allocates" in its comment: `Interface()` of a value that is no pointer (a copy that the caller frees; the copy of §5.1 would not outlive the function), `MapKeys`, and later `Call` for its results. `StructTag.Get` and `Lookup` return a part of the tag itself when the value has no escape in it, and take an allocator for the others.
**Tests:** Go's tests for these, ported. Go tests a panic with `recover`, which is not there: five such cases, one of each kind of mistake, are test programs under `testdata/run/40.3-*` with `want.exit` and `want.stderr`, and the others are in `PORT.md` as tests that are not ported.

### 40.4 `reflect.Value`: setting and making
**Goal:** a program changes and makes values through `reflect`.
**Read:** SPEC §17.1, §24.6; `reference/go/src/reflect/value.go` (the `Set` functions, `New`, `MakeSlice`, `MakeMap`, `Append`), `deepequal.go`, `swapper.go`.
**Files:** `std/reflect/{value.vare,deepequal.vare,swapper.vare}` and their tests, `std/reflect/PORT.md`.
**Tasks:** when a value can be set, by Go's rules; the `Set` functions; `New`, `MakeSlice`, `MakeMap`, `Append`, `Zero`, `Copy`, `Convert`; `DeepEqual` and `Swapper`. The ones that make memory take the allocator of §17.1: `New`, `MakeSlice`, `MakeMap`, `Append`, `Zero`, and `Convert` to a string or a slice. `Copy` and the `Set` functions make none.
**Tests:** Go's tests, ported; every function that makes memory under the tracking allocator.

### 40.5 Calling by name
**Goal:** `Call`, `Method` and `MethodByName`.
**Read:** SPEC §16.4 (the calling convention), §24.6.
**Files:** `std/reflect/call.vare`, `std/runtime/call_amd64.s`, `std/runtime/shape.vare`, `internal/lower/shape.go`, `internal/cgen/reflectcall.go`, `internal/native`, tests.
**Tasks:** natively, a piece of assembly that puts arguments from a block of memory where the convention wants them, calls, and takes the results, for x86-64, the one processor that the native backend has by now (arm64 gets its piece in step 36.9, RISC-V in step 47.4, a Mac in step 51.4); through C, one small function for each shape of parameters and results that the kept methods and functions have; the context is passed on; the error of a cant function is the error of `Call`; `Method.Func` (step 40.2) gets its value.
**Tests:** functions with every kind of parameter and result, more arguments than registers, methods with value and pointer receivers, a cant function that fails (the route), with every backend.

### 40.6 What stands on it, release 0.7
**Port from:** `reference/go/src/testing/quick`.
**Tasks:** `testing/quick`; `fmt` and `encoding/json` stay on the descriptions and are not rewritten; the rule SP-11 of the safety profile (no call through `reflect`) is built with the profile, in step 31.3; the guides get a section that says when not to reach for `reflect`; `std/README.md` moves the package out of the list "Not ported" that step 23.4 wrote, into the table. Version `0.7.0`; tags; publish.
**Tests:** Go's tests of `testing/quick`; all tests.

## M41: More of the library

Each step is a step of the library (Conventions), but for 41.11, which is Varemara's own. The steps 41.10 and 41.11 came with the owner's answers of 2026-12-12; they stand before 41.9, which closes the milestone: the order is 41.1 to 41.8, 41.10, 41.11, 41.9.

### 41.1 `text/template` and `text/template/parse`
**Port from:** `reference/go/src/text/template`.
**Notes:** values are reached through `reflect`; a function of a template is a function value that is called through `reflect.Value.Call`; an error of executing is a tag with the name of the template and the line; a `Template` owns its trees and has `Free`.

### 41.2 `html/template`
**Port from:** `reference/go/src/html/template`.
**Notes:** the escaping by context, with all of Go's tests for it: this package is about not letting a text become code, so no test is left out without a line in `PORT.md` that says why it cannot apply.

### 41.3 `encoding/xml`
**Port from:** `reference/go/src/encoding/xml`.
**Notes:** over `reflect`, with embedded structs (M38).

### 41.4 `image`, `image/color`, `image/color/palette`, `image/draw`
**Port from:** those directories.
**Notes:** an image owns its pixels and has `Free`; the image that `SubImage` returns shares them, and its `Free` does nothing (the comment of the function says so). `PORT.md` has the SIMD section (SPEC §17.4), and every function whose work is a loop over the bytes of pixels gets its vector version in this step (Conventions, item 4), by the rules of M25.

### 41.5 `image/png`, `image/gif`, `image/jpeg`
**Port from:** those directories.
**Notes:** a file that Go wrote is read here to the same pixels, and the other way round; for PNG and GIF the bytes written are Go's.

### 41.6 `os/signal`
**Port from:** `reference/go/src/os/signal`. Go's `runtime/signal_unix.go` and `runtime/sigqueue.go` are read for the method (how the handler hands a signal to a thread) and are not ported.
**Notes:** the numbers of the signals that Go has in `syscall`, which is not ported, are constants of `os` beside `os.Interrupt` and `os.Kill` (`os.SIGTERM`, `os.SIGHUP`, `os.SIGUSR1` and the others of Go's list for the system), and `PORT.md` says so. Signals arrive on a `*sync.Chan[os.Signal]`, sent without waiting as Go sends them (a `sync.Select` over `SendCase` with a default: a signal that finds the channel full is dropped); the layer gets the calls for both Linux layers (system calls and the C library), in files named as the layer names them until step 34.1 (`signal_hosted.vare`, `signal_linux.vare`, `signal_libc.vare`); Android gets them in step 35.3 and arm64 in step 36.9, which stand behind this step now; the handler that the system calls does nothing but note the signal for a thread of the library; `signal.NotifyCancel(signals ...os.Signal) *Stopper` takes the place of `NotifyContext` (P33): it cancels `context.cancel` of the caller, as the functions of the package `cancel` do, when one of the signals arrives. Go returns a function to stop it; a function that uses local variables cannot be returned here (§5.2), so the result is a value with the method `Stop`, which ends the watching and frees the value. Whether the package passes the safety profile is found by step 31.8.

### 41.7 `net/http/cookiejar`
**Port from:** `reference/go/src/net/http/cookiejar`.

### 41.8 HTTP/2
**Port from:** `reference/go/src/net/http/internal/http2` (frames, the server, the transport, the flow control), `reference/go/src/net/http/internal/httpcommon`, `reference/go/src/vendor/golang.org/x/net/http2/hpack`, and the places of `net/http` that choose the protocol: `http2.go`, and what `server.go` and `transport.go` do with the name of the protocol that the handshake of TLS agreed on. Go's code for HTTP/2 imports three packages that no earlier step ported: `reference/go/src/net/http/httptrace` and `net/http/internal/httpsfv` are small and are ported in this step; of `golang.org/x/net/idna` only `ToASCII` is used, for the name of a host, and it is written for names of ASCII alone: another name fails with a tag, and the question of the whole package goes to `docs/QUESTIONS.md`.
**Notes:** client and server, over TLS with the name of the protocol agreed in the handshake; the flow control and the limits of Go; each stream is served as Go serves it, with threads in place of goroutines and the limit of step 22.8. HTTP/3 stays out.
**Tests:** Go's tests of `http2` and `hpack` (the ones that need `testing/synctest`, which is not ported, are listed in `PORT.md`); the server of `net/http/httptest` gets Go's switch `EnableHTTP2`, and the tests of M22 that go through `httptest` run a second time with it; against `curl --http2 -k` when it is installed, with the certificate of `reference/go/src/net/http/internal/testcert`, which `httptest` has.

### 41.10 `os`: the calls that take a directory, `RemoveAll`, `Getwd`, `Root`
**Goal:** the layer has the `*at` calls of the system, and `os` has what waited for them: Go's `RemoveAll` for a tree of any depth, the walk of `Getwd`, and `os.Root` (answer S9, §26.11).
**Read:** SPEC §16.6 ("Files"), §17.1, §17.5, §26.11; `docs/QUESTIONS.md` 65; `std/os/PORT.md` (the rows of `Root`, `Getwd`, `RemoveAll`, `TestLongPath`, `TestRootDirFS`); `std/os/{path.vare,getwd.vare}`; `std/runtime/{file_hosted.vare,os_libc.vare,os_linux.vare}` for how a call of the layer is written in both layers.
**Port from:** `reference/go/src/os/{removeall_at.go,getwd.go,root.go,root_unix.go,root_openat.go,root_nonwindows.go,statat.go,statat_unix.go}`, and `reference/go/src/internal/syscall/unix/{at.go,at_fstatat.go,fchmodat_linux.go,nofollow_posix.go}` for which call of the system each one is; the tests `removeall_test.go`, `getwd_unix_test.go`, `root_test.go`, `root_unix_test.go`, and `TestLongPath` and `TestRootDirFS` of `os_test.go`.
**Files:** `std/runtime/{file_hosted.vare,os_libc.vare,os_linux.vare}`, `std/os/{removeall_at.vare,getwd.vare,root.vare,root_unix.vare,root_openat.vare,statat.vare,path.vare}`, their tests, `std/os/varemara_outcomes_test.vare`, `std/os/PORT.md`, `std/README.md`, `NOTICE`.
**Tasks:**
1. The layer. Eleven functions, each with the descriptor of a directory as its first parameter and the kernel's name: `Openat(dirfd int, path *byte, flags int, perm uint32) (fd int, errno int)`, `Mkdirat`, `Unlinkat(dirfd int, path *byte, dir bool) (errno int)` (with `dir` it removes a directory), `Renameat(olddirfd int, from *byte, newdirfd int, to *byte) (errno int)`, `Fstatat(dirfd int, path *byte, follow bool, st *FileStat) (errno int)`, `Readlinkat`, `Symlinkat`, `Linkat`, `Fchmodat`, `Fchownat` and `Utimensat`, with the parameters of the functions of the layer that take a path today (`Mkdir`, `Readlink`, `Symlink`, `Link`, `Chmod`, `Chown`, `Utimes`) behind the descriptor. `runtime.AtCwd` is the constant that stands for the directory of the process. Each has its body in both layers, the C library's and Linux's system calls, as the calls beside it have.
2. `RemoveAll` is Go's `removeall_at.go`: it opens the parent, removes by name below that descriptor, and goes down with `Openat`, so the length of a path does not count. The version that works with paths goes. Its outcome stays the one of step 26.2: one leaf `Removed`, with `entries`.
3. `Getwd`: when the system refuses the path as too long, walk up through `..` as Go's `getwd.go` does, and put the names together. The failures keep their tags.
4. `Root`. Go's API, by the choices that this port made for `File` (`docs/QUESTIONS.md` 65): `OpenRoot(name string) Root cant` returns a value, its methods have a pointer receiver, and `Close` ends it. The 26 names of `std/os/PORT.md` are all there: `OpenRoot`, `OpenInRoot`, and the methods `Chmod`, `Chown`, `Chtimes`, `Close`, `Create`, `FS`, `Lchown`, `Link`, `Lstat`, `Mkdir`, `MkdirAll`, `Name`, `Open`, `OpenFile`, `OpenRoot`, `ReadFile`, `Readlink`, `Remove`, `RemoveAll`, `Rename`, `Stat`, `Symlink`, `WriteFile`. The way through a path is Go's (`root_openat.go`: one part at a time, each opened below the one before, a link followed by hand and counted): a path that leaves the root fails. Port that code line by line; it is what keeps a program inside its directory.
5. The tags are those of `os`: the error number picks `NotExist`, `Exist`, `Permission` or `Failed`, each function has its own, and the metadata is `op`, `path`, `errno` and `text`. Go's `errPathEscapes` is the tag `PathEscapes` of the method that met it, and a method of a closed `Root` fails with `Closed`.
6. Outcomes (Conventions, item 8 of a step of the library): a method of `Root` that calls the layer grows what the function of `os` of the same name grows, with the name as the program gave it: `Root.OpenFile.Opened`, `Root.Mkdir.Created`, `Root.Remove.Removed`, `Root.Rename.Renamed` and so on; the methods that only call these grow nothing; `Stat`, `Lstat` and `Readlink` get their rows in "Grows nothing".
7. `std/os/PORT.md`: `Root`, the second ways of `Getwd` and `RemoveAll`, `TestLongPath` and `TestRootDirFS` leave the lists of what is left out. `NOTICE` names the files of Go.
**Tests:** Go's tests named above, ported, with what `Root`'s tests need of Go's `export_test.go`; a tree of directories whose path is longer than 4096 bytes is made, `Getwd` inside it gives the path, and `RemoveAll` removes it; a path with `..` and one with a link that leave a `Root` fail with `PathEscapes`, by their routes; `varemara_outcomes_test.vare` for each new outcome; `portcheck os` and `portcheck -outcomes os` print nothing; under the tracking allocator no test leaves a block.
**Done when:** `varemara test std/os` passes with both backends, and through C under the sanitizers.

### 41.11 A pool of threads
**Goal:** `thread.Pool`: a fixed number of threads that run the functions they are given (answer D12, SPEC O48, §26.12).
**Read:** SPEC §8.4, §11.1, §12 (all of it), §17.3, §26.12; `docs/QUESTIONS.md` 137; `std/thread/thread.vare` (all of it); `std/sync/waitgroup.vare` (`Go`, for how a task carries its function and its place).
**Files:** `std/thread/{pool_hosted.vare,pool_test.vare}`, `std/thread/PORT.md` if the package has one (the table of `std/README.md` otherwise), `testdata/vtest/41.11-pool/` (with a file `tsan`), `docs/SPEC.md` (§12.1, §19, §26.12), `docs/GUIDE.md` (the part on threads), `docs/AI_GUIDE.md` (section 8, a rule T5), `std/README.md`.
**Tasks:**
1. The API. It is Varemara's own: Go has no such type.
   ```go
   // NewPool starts the threads. Allocates: one block of a for the pool, and what Start takes for each thread.
   func NewPool(threads int, a mem.Allocator = context.allocator) *Pool cant
   // Go gives the pool a function to run. It does not wait for a thread.
   func (p *Pool) Go(f func() cant)
   // Wait waits until every function that was given has returned.
   func (p *Pool) Wait() error
   // Close waits as Wait does, ends the threads and frees the pool.
   func (p *Pool) Close() error
   ```
2. `NewPool` starts the threads with `thread.Start`. A number below 1 is the panic `thread: NewPool with no threads`. When a thread cannot be started, the ones that run are ended and joined, the block is freed, and `NewPool` passes the error of `Start` on.
3. `Go` takes one block from the allocator of the pool: a clone of `f` (§5.2), the place of the caller (`here`), and three fields of the context of the caller: `context.allocator`, `context.fate` and `context.cancel`. The tasks wait in a list, in the order in which they were given; the list has no limit. No memory is a panic, as for `sync.WaitGroup.Go`. A nil `f` is the panic `thread: Go of a nil function`, and `Go` after `Close` the panic `thread: Go on a closed Pool`.
4. A thread of the pool takes the first task of the list and runs it under its place, with the three fields set:
   ```go
   resume task.at {
   	context.allocator = task.allocator
   	context.fate = task.fate
   	context.cancel = task.cancel
   	err = task.f()
   }
   ```
   So a function that is given to a pool has the route, the allocator, the tree and the cancel token of the function that gave it, as a thread of `thread.Start` has those of its starter. `context.temp` is the arena of the thread of the pool, and the thread empties it (`freeAll(context.temp)`) behind every task. Then it frees the block of the task.
5. Errors. The pool keeps the first error that a task ended with and frees the others. `Wait` returns it, and the caller holds it (§9.6); the pool then holds none, and goes on working. `Close` returns what `Wait` would. The `Pool` is not used after `Close`.
6. The lock is a `sync.Mutex`, with a `sync.Cond` for "a task is there" and one for "nothing waits and nothing runs" (`sync` does not import `thread`). The file is `pool_hosted.vare`: `context.cancel` is not there in a freestanding program (§17.3), and neither is the pool.
7. The pool grows nothing of its own (§17.5): `thread.Start` and `Thread.Join` grow for it. Nothing of the library uses the pool in this step: `net` and `net/http` keep their threads as they are.
8. SPEC §12.1 gets the four functions and the rules of tasks 3 to 5; §19 loses "A pool of threads in the standard library". The guides: when to take a pool (many short tasks) and when a thread (`thread.Start`: one long one), and the rule T5 of `docs/AI_GUIDE.md`: join a pool with `Close` before the tree and the allocator of its tasks go.
**Tests:** `pool_test.vare`, as `package thread_test` (step 37.3): 1000 tasks on 4 threads each add to an atomic counter, and `Wait` returns nil; a task that fails: `Wait` returns its error, whose route continues the route of the function that called `Go` (`submit->work.Failed`), and a second `Wait` returns nil; three tasks that fail: one error comes back and no block is left; a task grows a leaf on the tree of the function that called `Go`, by its route; a task allocates from the allocator of the caller of `Go`; `NewPool` with a failing allocator fails and leaves nothing; `Close`, then the tracking allocator holds nothing. `testdata/vtest/41.11-pool`, with the file `tsan`: the first test once more, under the thread sanitizer. The three panics as programs under `testdata/run/41.11-*`.
**Done when:** `varemara test std/thread` passes with both backends, and the package under `testdata/vtest` runs without a report of the thread sanitizer.

### 41.9 Release 0.8
**Goal:** the new packages are in the documents, and pass on Linux, the one system that there is by now.
**Read:** SPEC §17.2; `std/README.md`.
**Files:** `std/README.md`, `docs/SPEC.md` (§17.2), `docs/GUIDE.md`, `docs/RELEASES.md`, `cmd/varemara/{run,run_test}.go`.
**Tasks:** `std/README.md` and SPEC §17.2 with the new packages; `portcheck` for each; version `0.8.0`; tags; publish. Android runs these packages with every other, in step 35.6.
**Tests:** `go run ./cmd/portcheck` prints nothing for each package of M41; `varemara test` of each with every backend.

## M54: Memory diagnostics

**Task 1 of 6.** Start here after M41. Follow the Rules and the memory regression convention above for all six milestones. Each numbered step is a separate session. The last step of each milestone updates the guides, release notes and version as in the Rules. Keep these additions planned until the corresponding proof exists.

### 54.1 Preserve evidence when a block is freed
**Goal:** a tracker can explain a second free without retaining the block itself.
**Read:** SPEC §11.2, §11.4, §15, §27.1, QUESTIONS at “bad free”, `testdata/vtest/8.2-leak`.
**Files:** `std/mem/tracking.vare`, `std/mem/history.vare` and tests, `std/runtime/route.vare` for the lifetime of a saved route.
**Tasks:**
1. On a fresh tracker with routes, add `EnableHistory(n int) bool` and document its preconditions in §11.4. Reserve a bounded ring from the backing allocator. Leave tracking usable on failure. Give the history a readout for `testing` with explicit ownership of returned storage. Document that API and its limits.
2. Transfer the allocation evidence before `forget` frees it. Save the first release, take an independent snapshot on an invalid operation and retain the invalid operation's route. Preserve the old counters and reports. Bound detailed snapshots by N separately from the release ring. Account for omitted details. Free all metadata on eviction or destruction, including partial failures. Never recurse into the tracker.
**Tests:** capacities 0, 1 and 2, two calls from one function, foreign base, live interior pointer, eviction before and after a bad free, no routes, failed reservation, failed route capture and a backing tracker with no leaked history after destruction.

### 54.2 Reuse, resizing and threads
**Goal:** old evidence cannot accuse a later allocation.
**Read:** SPEC §11.4, §12, §27.1, step 54.1.
**Files:** `std/mem/{tracking,history}.vare` and tests, `testdata/run/54.2-history`.
**Tasks:** update the ring and live records inside the guard on every path of `Alloc`, `Free`, `Resize` and `FreeAll`. Give live ranges priority. Check offsets without overflowing an address. Preserve old evidence on failed resize. Keep the original route across a move and retain the reason for retiring the old base. Avoid unbounded stale entries on reuse.
**Tests:** a deterministic backing allocator reuses addresses and forces failed, in-place and moving resizes. Exercise bulk release past capacity, stale resize, nil, live base reuse and interior overlap. Add a guarded threaded case with the `tsan` marker. Compare counters without relying on thread order.

### 54.3 Show the history in tests
**Goal:** `varemara test -mem-history 16 dir/...` distinguishes two releases from a free of unknown storage.
**Read:** SPEC §15, §16.1, §27.1. Read the old test runner before changing its report.
**Files:** `cmd/varemara/{build,test}.go`, `std/testing/{testing,leak}.vare`, their tests, `internal/e2e`, `testdata/vtest/8.2-leak`.
**Tasks:** parse and forward the option to each test binary. Configure the per-test guarded tracker. Fail explicitly on requested setup failure. Use live and invalid-operation counts even if collecting details fails. Print the routes and reasons of §27.1. Step 55.3 adds positions. Preserve default reports, subtest sharing, early termination rules and the ledger. Document the flag and version `0.8.1`.
**Tests:** compare the original golden unchanged and a separate history run of `TestDoubleFree`. Check two different reasons, exact routes, exit status, flags in §27.1, unavailable details, a truncated report and an ordinary clean test. Verify that a tracker without routes still counts an invalid operation.

## M55: Memory source locations

**Task 2 of 6.** Build on M54. Debug information of M43 is not available yet.

### 55.1 Carry the operation's source position
**Goal:** the lowered program can identify individual memory operations even when two share a function or line.
**Read:** SPEC §7, §8, §11, §16.2–3, §21, §27.2. Inspect `runtime.FuncDesc` and `Step`.
**Files:** `cmd/varemara/test.go`, `internal/build`, `internal/lower/{alloc,defer,frame,errlife}.go` and tests.
**Tasks:** distinguish builds with history enabled in the cache key. Attach compact source identifiers only for instrumented tests. Use source positions of built-ins, direct allocator calls and release calls, retaining the original position through deferred and implicit cleanup. Define an unavailable value. Keep the allocator interface, public layouts and evaluation order intact.
**Tests:** inspect lowered operations for nested calls, `new`, `make`, `free`, `freeAll`, explicit `Resize`, two operations on one line and a deferred free on a failing exit. Alternate plain and instrumented cache hits. Verify ordinary builds contain no extra operations or position tables.

### 55.2 Deliver the same positions on both backends
**Goal:** the tracker receives the correct site at the instant of each operation.
**Read:** SPEC §12, §16.3, §21, §27.2, step 55.1.
**Files:** `internal/lower`, `internal/cgen`, `internal/native`, `std/runtime`, `std/mem/{tracking,history}.vare` and tests.
**Tasks:** lower the site information through shared code where possible. Save and restore scoped state around nested operations. Keep it per running thread. Prevent the tracker's own metadata allocations from overwriting the caller's site. Store sites with live records and snapshots. Preserve existing route and recording formats.
**Tests:** a program prints recorded positions on native, gcc and clang, including sanitizer runs. Cover nested allocators, two threads, a helper with no route frame, explicit and deferred frees and a genuinely unavailable site. Compare file, line and column, including two columns of one line.

### 55.3 Reports and regression corpus
**Goal:** reproduce the three positions in §27.2 from source.
**Read:** SPEC §15, §27.1–2, §27.6. Read the fixes `46061393`, `f112fc5e`, `ab709ee4`, `2328fe64`, `bc2c67f1`, `0ca8e218`.
**Files:** `std/testing/leak.vare`, `internal/e2e`, `testdata/vtest`, `testdata/run/{23.1-lent,53.1-package-move}`, `std/encoding/json`, `std/reflect` and the guides.
**Tasks:** print sites and group leaks by route and allocation site in history mode. Map the six fixes to existing tests, add missing cases only, and keep a table for 59.5 in the step's proof. Include converted errors, package initializers, hidden JSON fields, reflected map results, key lifetime and the counter without routes. Document how to read a report and measure history off versus on. Version `0.8.2`. Continue with 42.1.
**Tests:** assert exact reports and exit codes under native and sanitized C. Check that the ordinary §15 report is unchanged. Record wall time and peak memory for the same workload with history off, 16 and 1024, plus the test size and commands.

## M42: Tools for source code

The tools of SPEC §25 are programs written in Varemara (SPEC O38). Read "Tools and the front end in Varemara" in the Conventions of this guide before any step of M42 to M45.

### 42.1 How a tool is built and run; `vare/token` and `vare/scanner`
**Goal:** `varemara <tool>` builds a program of the module `tools` and runs it; the first two packages of the front end in Varemara exist and give the tokens that the compiler gives.
**Read:** SPEC §25 (the part "Written in Varemara"), §4.2 to §4.5, §16.2 (the cache); `internal/token`, `internal/source`, `internal/lexer` (all files); `cmd/varemara/dev.go` for `dev tokens`.
**Files:** `tools/{vare.mod,embed.go,README.md}`, `tools/internal/dump/main.vare`, `cmd/varemara/tool.go` and its test, `internal/build/tool.go`, `std/vare/token/{token.vare,token_test.vare,PORT.md}`, `std/vare/scanner/*.vare` (the files of `internal/source` and of `internal/lexer` under their own names: `diag.vare`, `file.vare`, `pos.vare`, `lexer.vare` and their tests) with `PORT.md`, `internal/frontcompat/tokens_test.go`, `std/README.md`.
**Tasks:**
1. The module `tools`: `tools/vare.mod` with the line `module tools`, and `tools/embed.go`, a Go file that embeds the directory as `std/embed.go` embeds the library: by a written list of the files, without the test files (step 53.10). `cmd/stdembed` gets the directory as an argument and writes `tools/embed_gen.go` too, and `tools/embed_test.go` holds the list to the tree.
2. `cmd/varemara/tool.go`: a table of the tool names (`fmt`, `vet`, `doc`, `prof`, `get`, `mod`, `lsp`, `play`; each is added by the step that writes the tool). A row of the table has the name, the directory of the package under `tools/`, and arguments that go in front of the user's: `fmt` is `tools/fmt`, and `get` is `tools/mod` with the argument `get` in front. `varemara <name> <arguments>` builds that package from the embedded files with the backend that is the default on this machine, keeps the executable in the cache under a key that has the hash of the compiler (the SHA-256 of the file of the compiler that is running), and runs it with the arguments. The builder reads a module from the disk: the compiler writes the embedded files of `tools` into the cache once for each hash of the compiler, as it does with the library in task 3, and builds from there. The exit code of the tool is the exit code of the command.
3. Before it runs a tool, the command sets two variables of the environment for it: `VAREMARA`, the path of the compiler that is running, and `VAREMARA_STD`, a directory in the cache into which the compiler has written the source files of the library (once for each hash of the compiler). `varemara test` sets the same two variables for every program of tests that it starts, so that the tests of `std/vare/load`, of `std/vare/types` and of the tools find the library and the compiler. In a Go test the compiler is the one that `internal/testutil` builds for the end-to-end tests, never the test's own program.
4. `varemara dev tool <name>` builds the tool and prints its path, and in a second line `built` or `cached`, for the tests. It also takes the names of the packages under `tools/internal` (`dump`), which are no commands.
5. Port `internal/token` to `std/vare/token`, and `internal/source` and `internal/lexer` to `std/vare/scanner`, by the rule of the Conventions (same names, same order, same messages). The types of `internal/source` keep their names: a mistake of the source is added to a `*scanner.Diagnostics`, which the caller makes and gives to the scanner, and later to the parser and the checker, as the compiler does with `*source.Diagnostics`. `PORT.md` has the exported functions with their parameters; the steps 42.2 to 42.8 build on them.
6. `tools/internal/dump`: a program with the subcommand `tokens <file>`, which prints one line for each token in the format of `varemara dev tokens`.
7. `internal/frontcompat/tokens_test.go` (a Go test): for every file that ends in `.vare` under `std`, `tools`, `examples` and `testdata`, `varemara dev tokens <file>` and `dump tokens <file>` give the same bytes on the standard output and on the standard error output (the diagnostics), and the same exit code.
**Tests:** the Go test of task 7; the tests of the two packages (port the Go tests of `internal/token` and `internal/lexer` to `_test.vare` files); `varemara dev tool dump` twice says `built` and then `cached`; a tool name that is not in the table is the error `unknown command`.

### 42.2 `vare/ast` and `vare/parser`
**Goal:** the Varemara parser gives the tree that the compiler's parser gives, for every file of the repository.
**Read:** SPEC §4 to §7, §24; `internal/ast` and `internal/parser` (all files); step 1.8 in `docs/IMPLEMENTED.md` for how the parser goes on after a mistake.
**Files:** `std/vare/ast/*.vare`, `std/vare/parser/*.vare`, their tests and `PORT.md`, `tools/internal/dump/main.vare`, `internal/frontcompat/ast_test.go`.
**Tasks:**
1. Port `internal/ast` to `std/vare/ast` and `internal/parser` to `std/vare/parser`, file by file.
2. Memory: `parser.ParseFile(file *scanner.File, diags *scanner.Diagnostics, a mem.Allocator) *ast.File` takes every node from `a`. The caller frees all of them at once by freeing the arena that `a` is. No node is freed alone.
3. A mistake in the source is added to `diags`, with the same text, line and column as the compiler's. The parser goes on after it, as the compiler's does.
4. `dump ast <file>` prints the tree in the format of `varemara dev ast`.
5. `internal/frontcompat/ast_test.go`: `varemara dev ast <file>` and `dump ast <file>` give the same standard output, the same standard error output and the same exit code for every `.vare` file of the repository, the files under `testdata/errors` included (a file there whose mistakes are all of types parses without a diagnostic in both).
**Tests:** the Go test of task 5; the ported tests of the two packages; `dump ast` under the tracking allocator leaves no block.

### 42.3 Comments, and `vare/printer`
**Goal:** a tree is written back as source text in the one style.
**Read:** SPEC §25.1; Go's `go/printer` (`reference/go/src/go/printer/nodes.go`, `printer.go`, `comment.go`) for the rules, and its `testdata` for the cases.
**Files:** `std/vare/printer/{printer.vare,nodes.vare,comments.vare,printer_test.vare,PORT.md}`, `std/vare/printer/testdata/*.input` and `*.golden`, `docs/SPEC.md` (§25.1), `NOTICE`.
**Tasks:**
1. The compiler's parser keeps every comment already (`File.Comments`, and `Doc` at a declaration), and so does its port of step 42.2: nothing is added to the tree here. Check with a test that no comment of a file is missing from its tree.
2. `printer.Fprint(w io.Writer, file *scanner.File, tree *ast.File) cant` (the first gives the lines of the positions, for blank lines and comments): writes a file by the rules of Go's printer: one tab for each level, a blank between a binary operator's operands by Go's rule of depth, fields and their comments of a struct aligned in columns, at most one blank line kept between declarations and statements, a comment kept on its line.
3. The syntax that only Varemara has is written by rules that this step adds to SPEC §25.1 as a list: `cant` and its tags after the results, `grows` and its tags, `fail`, `try`, `grow` with its metadata, `resume`, `context` and its fields, a route literal, the metadata of a tag, a default value of a parameter, a directive (`//vare:` stays directly above its declaration, without a blank after `//`), `[dynamic]T`.
4. The imports of a file are sorted as `gofmt` sorts them.
5. Port the files of `go/printer/testdata` whose syntax Varemara shares, as `.input` and `.golden` pairs; write pairs of this repository's own for the list of task 3.
**Tests:** every pair; printing the printed text again changes nothing; for every `.vare` file of the repository, `dump ast` of the file and of its printed text are the same (the dump has no positions); the number of comments before and after is the same.

### 42.4 `varemara fmt`
**Goal:** SPEC §25.1, and a repository that is formatted.
**Read:** SPEC §25.1; `reference/go/src/cmd/gofmt/gofmt.go` for the flags and the exit codes.
**Files:** `tools/fmt/{main.vare,diff.vare,main_test.vare,README.md}`, `tools/internal/record/{record.vare,record_test.vare}`, `cmd/varemara/tool.go`, `internal/frontcompat/fmt_test.go`, `docs/SPEC.md` (§16.1, §25), `NOTICE`, every `.vare` file that changes.
**Tasks:**
1. `tools/fmt`: for each file or directory given (the current directory when none is given; `dir/...` for every directory below), parse, print, and compare with the file. Without a flag a file that differs is written again (to a temporary file in the same directory, then renamed). `-l` prints the names of the files that differ and writes nothing. `-d` prints the difference in the unified format as `gofmt -d` writes it, and writes nothing; the comparison of lines and that format are ported from `reference/go/src/internal/diff/diff.go` into `tools/fmt/diff.vare` (a line in `NOTICE`).
2. A file with a syntax error is not changed: its diagnostics are printed and the exit code is 2. The exit code is 1 when `-l` or `-d` found a file, and 0 otherwise.
3. Run `varemara fmt` over `std`, `tools`, `examples`, `testdata/run` and `testdata/vtest` and commit the result in this step. Read the difference of twenty files of different kinds before the commit. A golden file that has the line or the column of a statement that moved is made again and read.
4. `internal/frontcompat/fmt_test.go`: `varemara fmt -l` over `std`, `tools`, `examples` and `testdata/run` prints nothing. (`testdata/errors` is left out: files there may be wrong on purpose.)
5. The recording of a tool (the owner's answer D11 of 2026-12-12, SPEC O47). `tools/internal/record` has one type and two functions. `record.Start(a mem.Allocator = context.allocator) Recording` reads the variable `VAREMARA_RECORD` of the environment. When it is not set or empty, it returns the zero `Recording`. Otherwise it makes a tree (`destiny.NewTree(a)`) and returns a `Recording` with the tree, in its field `Tree`, and the name of the file. `(*Recording).End()` does nothing for the zero value; otherwise it writes the tree to the file with `Tree.Dump` and frees the tree. The `main` of a tool is these lines around its work:
   ```go
   func main() {
   	rec := record.Start()   // the zero Recording when VAREMARA_RECORD is not set
   	context.fate = rec.Tree // nil then: nothing is recorded
   	code := run(os.Args[1:])
   	context.fate = nil      // the writing of the recording is not recorded
   	rec.End()
   	os.Exit(code)
   }
   ```
   The file is made new, in place of one that is there, and has what `Tree.Dump` writes, so `varemara destiny <file>` reads it. A file that cannot be written is one line on the standard error output, `record: cannot write <file>`, and does not change the exit code of the tool. A tool that ends by a panic writes no recording. A recording holds no content of a file and no argument of the command line (SPEC §17.5, "Values"), so a user can send it with a report of a mistake. `tools/fmt` is the first tool with these lines. Every later tool that a user starts has them (`vet`, `doc`, `prof`, `mod`, `lsp`, `play`), and its step says nothing more about it; `tools/fuzz` and `tools/internal/dump` have not. Write the sentence into SPEC §25 where it says that the tools grow outcomes, and the variable into the row of the tools in §16.1.
**Tests:** that test; the flags and exit codes with small files in a temporary directory; every test of the repository still passes after task 3 (a formatter that changes what a program does is a mistake of the printer); `record_test.vare`: with the variable set, a run that formats one file of two leaves a file that `destiny.Load` reads, with `Formatted` and `Unchanged` by their routes and no leaf of the writing of the recording itself; without the variable no file is written and `context.fate` stays nil; a file that cannot be written is the line on the standard error output, and the exit code is that of the tool.

### 42.5 `vare/types`: scopes, constants and declarations
**Goal:** the first third of the checker in Varemara.
**Read:** SPEC §4.4, §5, §6; the files of `internal/types` that steps 2.1 and 2.3 wrote (the entries of those steps in `docs/IMPLEMENTED.md` list them).
**Files:** `std/vare/types/*.vare` for those files, their tests, `std/vare/types/PORT.md`.
**Tasks:**
1. Port the universe (the predeclared names), scopes, objects, the types themselves and their sizes, constants with their arithmetic (over `math/big`), and the checking of declarations of constants, variables, types and functions.
2. `PORT.md` has a table with a row for every Go file of `internal/types`: the Varemara file, and `done` or the step that will port it. Make the table first. The files have grown since the steps that began them, so the three steps share them by file: a file goes to the step 42.5, 42.6 or 42.7 that most of it belongs to, and is ported whole there. Where a file of this step calls a function of a later one, write that function with a body that panics with `not ported yet`, and list it in `PORT.md`; step 42.7 leaves none.
3. Everything of one program comes from one allocator, as in step 42.2.
4. The function that checks a package keeps the name and the parameters that it has in `internal/types`, with the allocator as the last one; the tests call it with files that `vare/parser` read.
**Tests:** the Go tests of those files, ported; a program with only declarations is checked without a diagnostic, and for the files of `testdata/errors` that `std/vare/types/testdata/files.txt` lists, the diagnostics are the compiler's, line for line. A file goes on the list when that is true for it with the checker of this step; the list is not empty, never gets shorter, and step 42.8 checks every file without it.
**Done in two commits** (the owner's decision of 2026-12-17: the step was too large for one session): part A, the leaves (types, objects, scopes, universe, sizes, `ExprString`, and the constants in `std/vare/types/internal/constant`), and part B, the checking of declarations (`Check`, the declarations, the types as the source writes them, the order of initialization; QUESTIONS 642 to 644). The table of `std/vare/types/PORT.md` says which Go file is ported in which step, and QUESTIONS 640 where that differs from the thirds of this plan; the tag `step-42.5` goes on part B.

### 42.6 `vare/types`: expressions and statements
**Goal:** the second third.
**Read:** SPEC §7, §8.6, §9, §11; the files of `internal/types` for expressions, calls, conversions, assignments, statements, `cant`, `fail` and `try`.
**Files:** `std/vare/types/*.vare` for those files, their tests, `PORT.md`.
**Tasks:** port them; the table of `PORT.md`; the type of every expression is kept in a table of the checked program that a tool can ask (`Info.TypeOf(expr)`), and the declaration that a name refers to (`Info.ObjectOf(ident)`).
**Tests:** the Go tests of those files, ported; the list of step 42.5's test grows by the files of `testdata/errors` that now give the compiler's diagnostics.
**Done in two commits** (QUESTIONS 650): part A, the checking of expressions (operators, conversions, calls, builtins, literals, selectors, indexes, maps, allocation, routes, the search through embedded fields), and part B, statements, `return`, `fail`, `grow`, function literals, type assertions and type switches; the tag `step-42.6` goes on part B.

### 42.7 `vare/types`: the rest, and loading a whole program
**Goal:** the checker in Varemara checks every program of the repository.
**Read:** SPEC §4.1, §5.1 to §5.4, §12, §15 (the outer test package), §24; the remaining files of `internal/types`; `internal/build/{load.go,module.go}` for how the packages of a program are found.
**Files:** `std/vare/types/*.vare`, `std/vare/load/{load.vare,files.vare,load_test.vare,PORT.md}`, `cmd/varemara/dev.go`, `tools/internal/dump/main.vare`.
**Tasks:**
1. Port what is left: interfaces and method sets, embedding, generics, closures, vectors, directives, complex numbers, the rules of the lifetime of an error.
2. `std/vare/load`: from a directory, find the module (`vare.mod`), the files of each package for the build, by the endings of their names as SPEC §4.1 has them today, and the packages that they import; a package of the library is read from the directory that `VAREMARA_STD` names. Port from `internal/build/load.go` and `module.go`. The targets of SPEC §23.2 and the tags of a build (§24.4) stand behind this step now: the steps 34.1 and 34.2 build them in the loader and in this package together.
3. `varemara dev check -types <dir>`: a new flag of the compiler's own command (`cmdDev` takes exactly two arguments today: change how it reads them). It prints a line for every expression of the packages of the program's own module, the library left out: `<file>:<line>:<column>`, a tab, and the type as a diagnostic writes it. The files are in the order of their names and the expressions in the order of where they start; of two that start at one place (`f` and `f(x)`) the longer one is first. The build is for the machine's own target and its default layer. `dump types <dir>` prints the same from the Varemara checker.
4. Every row of the table in `PORT.md` is `done`.
**Tests:** the Go tests of those files, ported; `dump types` of three programs as golden files.

### 42.8 `vare/routes`, and the two front ends compared
**Goal:** it is shown, for every program of the repository, that the front end in Varemara and the compiler's say the same.
**Read:** SPEC §8, §9.1, §16.1 (`varemara cant`); `internal/routes` (all files).
**Files:** `std/vare/routes/*.vare`, its tests and `PORT.md`, `tools/internal/dump/main.vare`, `internal/frontcompat/{types_test.go,errors_test.go,cant_test.go}`, `docs/IMPLEMENTATION.md` (Conventions), `docs/QUESTIONS.md` (see task 5; `AGENTS.md` is not changed).
**Tasks:**
1. Port `internal/routes`: the call graph, the tags that each function can fail with, the check of route literals.
2. `dump cant <dir> <Func>` prints what `varemara cant -routes <dir> <Func>` prints.
3. `types_test.go`: for every directory under `testdata/run` and `examples`, `varemara dev check -types` and `dump types` print the same bytes.
4. `errors_test.go`: for every file and directory under `testdata/errors`, the diagnostics of `varemara dev check` and of `dump types` are the same lines. For that `dump types` does everything that `dev check` does: the rules of the loader (a cycle of imports, a package `internal`) and the checks of routes of this step. `cant_test.go`: the first twenty directories of `testdata/run`, in the order of their names, in which the package `main` has a function with `cant`; for every such function of that package (the test finds them in the source by the word), the two outputs of task 2 are the same.
5. From this step on the two front ends change together: add the sentence "A change of `internal/lexer`, `internal/parser`, `internal/types` or `internal/routes` is made in `std/vare/...` in the same step; `go test ./internal/frontcompat` shows a difference" to the Conventions of this guide. Write the same sentence into `docs/QUESTIONS.md` for the owner to add to `AGENTS.md`, which an assistant does not change by itself.
**Tests:** the three Go tests. A difference is a mistake of the port, or of the compiler: find out which from the spec, and never change a test to hide it.

### 42.9 `varemara vet`
**Goal:** SPEC §25.2.
**Read:** SPEC §25.2; `docs/AI_GUIDE.md` (the rules M1 to M8, E1 to E6, T1 to T4: most checks are these mistakes); `reference/go/src/cmd/vet` and `reference/go/src/cmd/vendor/golang.org/x/tools/go/analysis/passes` for the checks of the same name.
**Files:** `tools/vet/main.vare`, `tools/vet/checks/{checks.vare,<check>.vare,<check>_test.vare}`, `tools/vet/checks/testdata/<check>/*.vare`, `std/vare/load`, `cmd/varemara/tool.go`.
**Tasks:**
1. `tools/vet`: load the program (`vare/load`), check it (`vare/types`), and stop with the diagnostics when it has a mistake. Then run each check over each function. The checks are the package `tools/vet/checks`, with a function `Run(program, names) []Finding`, so that `tools/lsp` and `tools/play` (M45) import them; `main.vare` is only the command. `vare/load` gets the patterns: `dir/...` is every directory below `dir` with a `.vare` file, but one that is named `testdata` or lies below one, and the packages of each module (found by its `vare.mod`) are loaded as one program.
2. The eleven checks, one file each, with the names of SPEC §25.2: `printf`, `lostmemory`, `deferblock`, `copylock`, `unreachable`, `selfassign`, `structtag`, `shadow`, `bymessage`, `viewfree`, `stdmethods`. For each, the first lines of its file say in two sentences what it finds and what it does not. Six of them need a definition. `deferblock`: a `defer` in the body of a loop. Explain that it runs at the end of that iteration’s block (§7). `shadow`: a `:=` in an inner block that declares a variable of the type `error` under the name of one of an outer block of the same function, when the outer one is read behind the inner block. `bymessage`: a comparison, a `switch` or a call of a function of `strings` on the `Message` of an error or on the result of its `Error()` (§9.5). `lostmemory`: a call whose result is dropped (a statement of its own, or assigned to `_`), of a function that has a parameter of the type `mem.Allocator` and a result that is a pointer, a slice, a string, a map or a dynamic array. `viewfree`: a `free` of a known nonzero-offset view into a block or of the address of a local. Keep legal base slices and operations that do nothing under §11.2 clean. M56 and M57 extend this check (§27.3). `stdmethods` (the owner's answer S7 of 2026-12-12; the name is that of Go's check): a method named `UnmarshalJSON`, `UnmarshalText` or `UnmarshalBinary` whose type does not have the method of `json.Unmarshaler`, `encoding.TextUnmarshaler` or `encoding.BinaryUnmarshaler` with it, because its parameters or results are others. Such a type compiles and is decoded by its shape, without a word. The interfaces ask for `(data []byte, a mem.Allocator = context.allocator) cant`; a method without `cant` fits too (step 53.3). The finding names both signatures: `vet(stdmethods): method UnmarshalJSON(data []byte) cant should be UnmarshalJSON(data []byte, a mem.Allocator = context.allocator) cant`.
3. A finding is a line `file:line:col: vet(<check>): <message>`. Keep the structured source position and check name for callers of `Run`. Emit one `Found` per reported finding (§25). The exit code is 1 with a finding and 0 without. `-checks a,b` runs only those.
4. A line that ends with the comment `//vare:vet-ignore <check> <reason>` is not reported for that check; a comment without a reason is itself a finding.
5. `varemara vet std/... tools/...` finds nothing: fix what it finds, or give the line its comment with the reason.
**Tests:** for each check, files under `checks/testdata/<check>`: a line that must be found ends with `// VET "part of the message"`, and no other line may be found; the library and the tools are clean (a Go test in `internal/frontcompat`).

### 42.10 `varemara doc`
**Goal:** SPEC §25.3.
**Read:** SPEC §25.3; `reference/go/src/go/doc` for which comment belongs to which declaration, and `reference/go/src/cmd/go/internal/doc` for the output.
**Files:** `std/vare/doc/{doc.vare,doc_test.vare,PORT.md}`, `tools/doc/{main.vare,html.vare,main_test.vare}`, `tools/doc/testdata/*.golden`, `cmd/varemara/tool.go`.
**Tasks:**
1. `vare/doc`: for a package, its comment, and for each exported constant, variable, type, function and method the comment above it and its declaration as text (through `vare/printer`).
2. `tools/doc <name>`: a name is a package (`os`), a name in a package (`os.ReadFile`) or a method (`os.File.Read`). The output has the form of SPEC §25.3.
3. For a function and a method, the last line `can't:` lists what it can fail with (`vare/routes`), each as the example of SPEC §25.3 has it: the function that fails and its tag (`OpenFile.NotExist`), which is the end of a route and not the whole of it. They are sorted, at most ten, then `and <n> more`. A function without tags has no such line.
4. `-all` prints every exported name of a package. `-html <dir>` writes one file for each package of the module, with links between names; a page loads nothing from another server.
**Tests:** golden outputs for `strings`, `os.ReadFile`, `os.File.Read` and a package of the test with every kind of declaration; the pages of that package; a name that does not exist (`doc: no such name: <name>`, exit code 1).

### 42.11 Fuzzing
**Goal:** SPEC §25.4.
**Read:** SPEC §25.4, §22.3 (the counters), §15; step 27.8 of this file, which stands behind this step now and makes `-cover` of the counters that task 1 writes; `reference/go/src/testing/fuzz.go` for the API, `reference/go/src/internal/fuzz/{mutator.go,encoding.go,minimize.go}` for how an input is changed, written and made small.
**Files:** `internal/lower/cover.go` and its test, `std/testing/fuzz.vare` and its test, `std/runtime/cover.vare`, `tools/fuzz/{main.vare,mutate.vare,corpus.vare,main_test.vare}`, `internal/build/test.go`, `cmd/varemara/test.go`, `testdata/vtest/42.11-*`, `NOTICE`.
**Tasks:**
1. The counters. `-cover` is step 27.8, which stood before this step and stands behind it now. Fuzzing needs its counters of statements, so this step writes that part, and step 27.8 builds the flags, the profile and `varemara cover` on it. `internal/lower/cover.go`: when the build asks for counters (`build.Options.Counters`, which no flag of the command line sets yet), the lowering adds a counter in front of every run of statements that are always executed together, in the package under test, without its `_test.vare` files. A counter is a word of 64 bits that is added to by an atomic operation. The counters are a table of the program (`std/runtime/cover.vare`), with the file, the lines and the columns of each as constant data. The option is part of the key of the cache. Nothing is written when the program ends.
2. `testing.F` with `Add` and `Fuzz`. The function given to `Fuzz` has a `*testing.T` and then parameters of the types that Go allows (`[]byte`, `string`, the integers, the floats, `bool`).
3. Without `-fuzz`, a fuzz function runs its function once for each input of `Add` and of each file under `testdata/fuzz/<Name>/`. The files have Go's format (`go test fuzz v1`).
4. With `-fuzz <regexp>`, the compiler builds the program of the tests with the counters of task 1 and starts `tools/fuzz`, which has a row in the table of step 42.1 that no user can call: `fuzz -program <path> -func <Name> -dir <directory of the package> -fuzztime <time> -fuzzseed <n>`. `tools/fuzz` starts the program as a worker, sends it inputs through a pipe, and reads back whether the input reached a counter that was zero. Such an input goes into the set that new inputs are made from. `-fuzztime` ends the run.
   The worker: `testing` enters this mode when the variable `VAREMARA_FUZZ_WORKER` has the name of a fuzz function. It reads inputs from its standard input, each as its length in four bytes (the lowest first) and then the bytes of a file in Go's format, runs the function, and answers each with one line on its standard output: `ok <n>`, where n is the number of counters that this input was the first to reach, or `fail <message>`. The counters are those of task 1; `std/runtime/cover.vare` gets `CoverReached() int`, the number of counters that are not zero. `tools/fuzz` has its own source of random numbers and the flag `-fuzzseed <n>`, so that a run can be made again. It keeps the inputs that reached something new itself: a worker that it has to start again gets them all once more before new ones, with its answers not counted.
5. When the worker fails or dies, the input is the failing one: `tools/fuzz` makes it smaller (shorter, then simpler bytes) while it still fails, writes it to `testdata/fuzz/<Name>/<hash>`, prints the lines of SPEC §25.4, and ends with the exit code 1.
**Tests:** a Go test of `internal/lower`: for a small function with an `if` and a loop, the lowered form that is built with the option has one counter in front of each run of statements, with its file and its lines (a golden file, read), and none without the option; a fuzz function with a panic behind three conditions on the input is found within 30 seconds with `-fuzzseed 1`, and its file is written; the next `varemara test` without `-fuzz` fails with that file; a fuzz function that cannot fail ends with `PASS` after `-fuzztime 2s`; no process is left afterwards.

### 42.12 The end of the milestone
**Goal:** the tools of this milestone are in the documents and in the checks.
**Read:** SPEC §25.1 to §25.4; AGENTS.md ("Definition of done").
**Files:** `docs/GUIDE.md`, `docs/AI_GUIDE.md`, `docs/QUESTIONS.md`, `std/README.md`, `docs/RELEASES.md`, `cmd/varemara/{run,run_test}.go`.
**Tasks:**
1. A section "Tools" in `docs/GUIDE.md` with one example of each of the four tools; the last section of `docs/AI_GUIDE.md` ("Before you say that it is done") gets `varemara fmt -l` and `varemara vet`.
2. Write into `docs/QUESTIONS.md` the two lines that the owner may add to the "Definition of done" of `AGENTS.md`: `varemara fmt -l std tools examples` prints nothing, and `varemara vet std/... tools/...` finds nothing.
3. `std/README.md`: the rows of the packages `vare/...`. Version `0.8.3`; tags; publish.
**Tests:** all tests; `go test ./internal/frontcompat`.

## M56: Local memory checks

**Task 3 of 6.** Requires 42.9. Implement the checks once in Varemara in `tools/vet/checks`. Use the typed program from `vare/load` and `vare/types`. All steps through M57 and the checks of M59 use the fixture and suppression rules of 42.9. Each positive fixture has a clean neighbour. Assert the check, primary position and earlier sites, and verify that no other findings appear. Build the fixtures with both backends without running invalid programs.

### 56.1 Origins of local values
**Goal:** the checks share one account of where a value came from.
**Read:** SPEC §5, §7, §11.2–4, §25.2, §27.3. Read `internal/types/alloc.go` and its Varemara counterpart.
**Files:** `tools/vet/checks/{memory,viewfree,lostmemory}.vare`, tests and `testdata` under that package.
**Tasks:** use resolved objects and built-ins. Record a fresh allocation identity, source position, allocator if known, local storage, base or offset and unknown state. Start with simple straight-line assignments. Forget uncertain facts at unsupported statements. Refine the existing `viewfree` check in place. Keep `lostmemory` available for dropped results.
**Tests:** `free(&local)`, a slice literal, `free(data[1:])` on known allocated storage, `free(data[:n])` at its base, empty strings, zero-size allocations, shadowing and a user-defined function sharing a built-in name. Test that an unknown offset alone produces no finding.

### 56.2 Direct release and subsequent access
**Goal:** detect definite local errors before running the program.
**Read:** SPEC §7, §9.6, §11, §27.3, `internal/lower/{alloc,defer,errlife}.go`.
**Files:** `tools/vet/checks/{checks,memory,doublefree,useafterfree,wrongallocator}.vare`, tests and fixtures.
**Tasks:** register the three checks. For a known block, record a release and diagnose a second release or a later access. Model a pending direct deferred free at the exit of a straight-line block. Track explicit versus captured context allocators. Only assert mismatch when the two allocators are provably different. Respect arena no-ops, nil and values that become empty. Give each operation a single primary finding.
**Tests:** two frees of a pointer, reading and writing after free, deferred plus explicit free, replacement by a fresh allocation, two names for one allocator, distinct trackers, `context.allocator` changed after defer, an empty map after free and a moved error. An access before deferred cleanup stays clean.

### 56.3 Indirect returns and command integration
**Goal:** close the simple gap left by `returnedAddress` and make all local checks usable from the command.
**Read:** SPEC §11.2, §25.2, §27.3, step 42.9.
**Files:** `tools/vet/checks/{checks,stackescape,memory}.vare`, `tools/vet/main.vare`, `internal/frontcompat`, tests, fixtures and guides.
**Tasks:** follow a local binding to a returned address, literal or slice of a local array. Check a result released by a pending defer. Preserve direct compiler errors. Verify selection, suppressions with reasons, stable ordering, exit status, and one recorded `Found` per finding. Document the first checks, their limits and version `0.8.4`.
**Tests:** `x := 42` then `p := &x` then `return p`, a returned local array view, a returned parameter, a live heap result and a result freed on block exit. Run `varemara vet -checks doublefree,useafterfree,viewfree,stackescape,wrongallocator,lostmemory std/... tools/...` and the full 42.9 checks. Inspect every finding. Fix bugs or narrow unsound rules with regression tests.

## M57: Control flow and aliases

**Task 4 of 6.** Extend the analysis of M56. The compiler's evaluation and cleanup rules decide the result in every fixture.

### 57.1 Follow copies and views
**Goal:** relate the release of one name to the use of another.
**Read:** SPEC §5, §7, §9.6, §11.2, §27.3, steps 56.1–3.
**Files:** `tools/vet/checks/memory.vare`, alias analysis, tests and fixtures in that package.
**Tasks:** map bindings to allocation identities. Track alias chains, re-slicing, constant offsets, reassignments and parallel assignments using the old right-hand sides. Keep the storage lifetime separate from the variable's current contents. Preserve the earlier allocation and release sites in findings. Invalidate affected facts conservatively on unknown writes.
**Tests:** the example in §27.3, a pointer alias after rebinding the first name, a slice used after freeing its base, a swap, a copied map after freeing the original and a fresh allocation assigned to the same name.

### 57.2 Branches and loops
**Goal:** report only facts proved at the operation.
**Read:** SPEC §7, §9, §27.3 and the transfer rules of 57.1.
**Files:** `tools/vet/checks` control-flow graph, analysis, tests and fixtures.
**Tasks:** construct per-function basic blocks and edges for branches, short circuiting, switches, loops and early exits. Mark unreachable edges. Iterate to a fixed point with finite states. At joins keep agreement and discard uncertainty. Distinguish repeated allocation on a loop back edge from reusing one block. Split known two-result allocation success from failure. Deduplicate findings after convergence.
**Tests:** both arms free, one arm frees, a terminating arm, repeated loop allocation, a block released outside the loop, zero iterations, short circuit and failed allocation. Assert termination and identical output across repeated runs.

### 57.3 Block cleanup on every exit
**Goal:** model actual cleanup order on success and failure.
**Read:** SPEC §7, §9.6, §11, §27.3. Compare `internal/lower/{defer,errlife}.go` with `docs/AI_GUIDE.md`.
**Files:** `tools/vet/checks` graph, cleanup analysis and fixtures.
**Tasks:** add cleanup edges in last-in-first-out order for the scopes left by each exit. Evaluate results before cleanup. Distinguish captured arguments and allocator from a saved place for a variable holding a dynamic array, map or error. Do not introduce a second release for an error already moved or cleared.
**Tests:** nested blocks, fallthrough, break, continue, return, `fail`, failing `try`, two deferred releases, reassignment after defer, a growing dynamic array, a map created after defer and a moved error. Check a valid loop with one cleanup per iteration.

### 57.4 Allocator lifetimes and limits
**Goal:** recognize a known reset without treating unknown code as evidence.
**Read:** SPEC §11.4, §12, §14, §27.3, §27.6.
**Files:** `tools/vet/checks`, `internal/frontcompat`, test fixtures and guides.
**Tasks:** connect allocations to known arena identities. Invalidate their views on reset, bulk release and destruction. Treat dynamic dispatch, captured aliases, unsafe writes and thread handoff conservatively. Preserve independent facts. Run the entire tool over the library, tools and examples. Record accepted and rejected findings with reasons, analysis time and peak memory for 59.5. Version `0.8.5`.
**Tests:** two independent arenas, a view after reset, a fresh block after reset, individual arena free, a call through an unresolved interface and a closure that can rebind a pointer. Verify §27.3 command examples, the clean corpus of 42.9 and no change to ordinary build diagnostics.

## M58: Allocator-aware sanitizing

**Task 5 of 6.** Keep `-sanitize` on the hosted C backend. Each negative test runs as a child separately from the clean test matrix. Require the sanitizer category and evidence of the intended access. Never compare unstable addresses or the whole sanitizer log.

### 58.1 C hooks and isolated test runner
**Goal:** make a range inaccessible and restore it under ASan.
**Read:** SPEC §11.4, §16.1–3, §27.4. Inspect `internal/build/cc.go`, `internal/cgen/cgen.go` and `internal/testutil/runprog.go`.
**Files:** `internal/cgen`, `internal/build`, `std/runtime`, `internal/e2e`, isolated programs under `testdata` outside `run` and `vtest`.
**Tasks:** provide internal poison and unpoison operations using the sanitizer interface with gcc and clang. Reduce them to no operations elsewhere. Handle empty, unaligned and partial ranges without poisoning live neighbours. Keep build modes separate in the cache. Add a bounded subprocess harness that distinguishes an unavailable toolchain from an unexpected clean exit.
**Tests:** a deliberate stale read in a controlled range, a legal read after restoration, unaligned live neighbours and zero length. Inspect ordinary and thread-sanitized builds for absent ASan references. Verify native and freestanding builds. Preserve existing ASan and UBSan tests.

### 58.2 Arena reset and temporary storage
**Goal:** catch stale use inside the retained first chunk.
**Read:** SPEC §11.1, §11.4, §27.4, step 58.1.
**Files:** `std/runtime/arena.vare`, `std/mem/arena.vare`, tests and isolated programs.
**Tasks:** cover reset and `FreeAll`, including `context.temp`. Keep metadata accessible. Unpoison before legitimate zeroing, copy, growth, reuse and return to the backing allocator. Keep individual arena free a no-op. Test real chunk reuse rather than relying on an extra chunk freed by the heap.
**Tests:** an invalid read and write before reuse, multiple resets, a retained chunk plus extra chunks, valid zeroed reuse, growth, resize failure, destruction and nested arenas. Record which source operation triggered each expected report.

### 58.3 Scoped checking of pools and fixed buffers
**Goal:** detect invalid use without poisoning a caller's buffer after the caller takes it back.
**Read:** SPEC §11.4, §27.4, `std/mem/{pool,fixed,fallback}.vare`.
**Files:** those allocators, tests, isolated programs, SPEC §11.4 and guides.
**Tasks:** add and document paired opt-in begin and end operations on a fresh pool or fixed allocator. Require exclusive use of the buffer until end. End restores access to the whole borrowed range on every exit through a matching defer. Keep the ordinary constructors usable without the opt-in. Cover pool release, reuse and `FreeAll`, fixed last-block free, shrink and reset. Restore pool link bytes before the allocator reads them. Respect the fixed allocator's non-last free rule.
**Tests:** stale block, stale tail and stale view after reset, adjacent live blocks, pool link traversal, alignment, zero filling, failed resize, fallback, early return and direct caller reuse of both stack and heap buffers after end.

### 58.4 Join a sanitizer failure to Varemara routes
**Goal:** show where a block was allocated, released and accessed in the same report (§27.4).
**Read:** SPEC §8, §12, §16.3, §27.1–4, steps 54.2, 55.2 and 58.1.
**Files:** `internal/cgen`, `internal/lower`, `std/runtime`, `std/mem/history.vare`, `std/testing` and isolated sanitizer tests.
**Tasks:** enable correlation only for sanitized C tests with history. Keep a bounded, independently readable snapshot of retired ranges, sites and routes. Associate instrumented Varemara accesses with the current thread's source position and route. Match the sanitizer's fault address only to an unambiguous lifetime, including offsets within it. Invalidate stale snapshots on reuse. Use the supported sanitizer reporting interface or collect evidence before the access and combine it with the original report in the parent. Never acquire the tracker's lock, allocate through it or dereference freed storage while handling a fault. Keep sanitizer output and exit status intact. Document limitations per toolchain.
**Tests:** isolate direct stale reads, writes through a view, a release and access on different synchronized threads, eviction, address reuse, absent sites and an untracked C allocation. Check the three actual routes and sites where known, no false attribution elsewhere, and an unchanged ASan diagnostic without history. Include a clean control and a timeout to detect reporting deadlocks.

### 58.5 Compatibility and costs
**Goal:** show which cases the sanitizer detects and which it cannot.
**Read:** SPEC §16.3, §27.4, §27.6, steps 58.1–4.
**Files:** `internal/e2e`, `internal/testutil`, guides, release notes and version.
**Tasks:** exercise sanitized C with and without history. Confirm no dependency in other modes and no added calls in normal allocation paths. Document diagnostics, opt-in scope, partial coverage and reuse limits. Record cost on the same input as 55.3. Version `0.8.6`.
**Tests:** run the clean matrix and isolated failures under both available C compilers, the native comparison and separate thread tests. Preserve the actual sanitizer reports in the proof. A skipped mode is listed as unverified.

## M59: Ownership contracts

**Task 6 of 6.** Extend `vet` without changing assignment, call semantics or ABI. The final review informs a later language decision.

### 59.1 Parse and resolve contracts
**Goal:** §27.5 comments identify real parameters and results.
**Read:** SPEC §6, §9.6, §25.1–2, §27.5. Read steps 42.3, 42.7 and 42.9.
**Files:** `tools/vet/checks/{checks,ownership}.vare`, fixtures, `std/vare/load` and printer tests.
**Tasks:** retain declaration comments through loading and formatting. Resolve names against signatures and result indices against declared results. Index summaries by resolved declaration, including methods and imports. Diagnose invalid contracts at their comment. Discard invalid summaries. Register `ownership` with the existing check selection and reporting machinery.
**Tests:** the four §27.5 examples, formatted twice, imported declarations, duplicate and conflicting clauses, unsupported types, unnamed parameters, bad indices, unknown borrowed source, an ordinary comment and an unannotated package. Ordinary compiler output stays unchanged.

### 59.2 Check the callee
**Goal:** find a callee breaking its declared promise.
**Read:** SPEC §9.6, §27.3, §27.5, steps 57.1–4 and 59.1.
**Files:** `tools/vet/checks` contract and flow analysis, tests and fixtures.
**Tasks:** seed borrowed and owned parameters. Follow copies and views. Check releases, retention in longer-lived storage, transfers and each result's origin against the summary. Distinguish a borrow of one parameter from a borrow of another. Verify cleanup or transfer on exits where responsibility is provably lost. Preserve unknown facts where retention cannot be determined.
**Tests:** release of a borrowed alias, storing it in a global, legal mutation, returning a declared view, returning a different borrow, an owned result backed by local storage, ownership passed on and cleanup through both success and failure.

### 59.3 Check the caller and pilot the library
**Goal:** apply summaries across packages and keep the checks useful for ports from Go.
**Read:** SPEC §11, §17.1, §27.5, `docs/AI_GUIDE.md` on owned results and views.
**Files:** `tools/vet/checks`, imported fixtures, selected declarations and tests in `std/strings` and `std/bytes`, guides.
**Tasks:** on resolved calls transfer owned arguments and invalidate their aliases on both exits. Defer transfer until a deferred call executes. Give owned results new responsibility and tie borrowed results to the source lifetime. Refine `lostmemory` and `viewfree` without duplicate reports. Audit actual implementations before annotating one owned result and one borrowed view in the library. Document conditional or deep ownership that the comments cannot express. Keep unresolved calls conservative.
**Tests:** `Create`, `Inspect`, `Tail` and `Destroy` across packages, a use through a copied alias after transfer, dropping a result, passing a borrow to an owner, a deferred transfer, a failed call and a correctly released result. Run `vet` over the real pilot and the clean corpus. Verify runtime ownership under tracking and sanitizers.

### 59.4 Audit unannotated parameters and results
**Goal:** `varemara vet -checks missingownership dir/...` inventories missing ownership decisions without changing the default checks.
**Read:** SPEC §25.2, §27.5, steps 42.9 and 59.1–3.
**Files:** `tools/vet/checks/{checks,ownership,missingownership}.vare`, tests and fixtures, `tools/vet/main.vare`, `internal/frontcompat`, the guides and command help.
**Tasks:**
1. Separate checks available by name from those enabled by default. Share one slot eligibility function and resolved contract table with `ownership`. Enumerate every selected declaration, including those with no comment. Keep imported summaries separate from the declarations to report. Deduplicate generic instantiations and overlapping patterns by source declaration.
2. Report each missing slot per §27.5. Preserve source order, reasons for suppressions, recorded outcomes and exit status. Support `-checks missingownership,ownership`. Keep omission findings out of default runs and the default set later used in M45. Never insert an inferred annotation.
3. Audit `std/strings`, `std/bytes` and then `std/...`. Record commands, eligible counts, valid clauses, gaps and reviewed exclusions in the proof. A gap list is the expected output of an incomplete audit. Keep the default library run clean. In both guides show the partial and complete `CopyInto` signatures, output before and after, and how to select one package.
**Tests:** unannotated, partial and complete contracts, a fully unannotated package, grouped parameters, results sharing a type, methods, named types, generic instantiations, unsupported slots, invalid clauses, imports inside and outside the selected set, overlapping patterns, a reasoned suppression and one missing its reason. Check exact locations and counts, status 1 before and 0 after annotation, one `Found` per finding, deterministic repeated output and no omissions in the default output.

### 59.5 Review the evidence and decide what remains
**Goal:** give the owner a measured recommendation about a general borrow checker.
**Read:** SPEC §27.6, proofs of 55.3, 57.4, 58.5 and 59.3–4.
**Files:** `docs/{GUIDE,AI_GUIDE,QUESTIONS,RELEASES}.md`, version and the proof for this step.
**Tasks:** make a table of the six historical regressions and new cases. For each, record the responsible layer, what detects it, what misses it and why. Use reduced failing fixtures where practical. Label untested claims. Compare false alarms, time and memory with the same workload and commands. Include the audit baseline and distinguish a missing annotation from a proven violation. Explain the cost to existing code of more contracts, stronger static checks or mandatory borrowing. Record the recommendation and remaining decisions in `QUESTIONS.md`. Leave a language redesign for separate approval. Version `0.8.7`. Resume at 43.1.
**Tests:** run documented examples, the memory regression corpus, the checks of 42.9 and the full definition of done. Verify each claim of detection against its recorded test, including negative controls and allocation failures.

## M43: Debuggers and profiles

### 43.1 Lines and functions for a debugger
**Goal:** a debugger stops on a line of a native program and shows who called.
**Read:** SPEC §25.5, §16.4, §22.12; the DWARF 5 standard, sections 2, 3, 6.2 (the table of lines) and 6.4 (the frames).
**Files:** `internal/obj/dwarf/{line.go,info.go,frame.go,abbrev.go}` and tests, `internal/obj` (the sections `.debug_*` in executables and object files), `internal/native` (the place of every line in the code), `internal/build`, `cmd/varemara`, `docs/SPEC.md` (§16.4, which says today that no other debug information is written).
**Tasks:**
1. This part is in the compiler, in Go, because it is a part of the native backend (SPEC §25, "Written in Varemara").
2. The native backend notes, for each instruction that starts a statement, the file and the line. `line.go` writes the table of lines from the notes.
3. `info.go`: an entry for the program, and one for each function with its name, its file and line, and its first and last address.
4. `frame.go`: for each function, how a debugger finds the caller's frame from any address in it.
5. `-debug` and `-no-debug`. Without either, `build` writes debug information and `run` and `test` do not. The flag is part of the key of the cache. Through C the flag gives the C compiler `-g`; the `#line` lines of the C (§16.5) make its debug information name the Varemara source.
6. The same inputs give the same bytes (§22.12): nothing in the sections depends on the directory of the build or on the time.
**Tests:** `llvm-dwarfdump --verify` finds no error in every test program built with `-debug`; a file of `gdb` commands (`break`, `run`, `backtrace`) for three programs, with the output as golden files after the addresses are taken out; both skipped with a message that names the tool when it is missing; two builds have the same bytes.

### 43.2 Variables and types
**Goal:** a debugger prints a variable.
**Read:** SPEC §21 (every layout), §25.5; the DWARF 5 standard, sections 4 and 5.
**Files:** `internal/obj/dwarf/{types.go,vars.go}` and tests, `internal/native`, `scripts/gdb/varemara.py`.
**Tasks:**
1. `vars.go`: for each parameter and variable of a function, its name, its type, its place in the frame (the native backend gives every variable one, §16.4), and the range of addresses of the block that it lives in.
2. `types.go`: an entry for every type that a variable has: the numbers, pointers, arrays and structs as DWARF has them; a string, a slice, a dynamic array, an interface, a map and an error as structs with the fields of §21.
3. `scripts/gdb/varemara.py`: printers for `gdb` that show a string as its text, a slice and a dynamic array as their elements with the length, a map as its entries, and an error as its tag and message.
**Tests:** files of `gdb` commands and of `lldb` commands that stop in a function and print a variable of each kind, with golden outputs; skipped with a message without the tool.

### 43.3 What debug information costs
**Goal:** numbers for the choice of §25.5: `build` writes debug information, `run` and `test` do not.
**Read:** steps 43.1 and 43.2; SPEC §25.5; `docs/BENCHMARKS.md` and `scripts/bench-compile.sh`.
**Files:** `scripts/bench-compile.sh`, `docs/BENCHMARKS.md`.
**Tasks:** measure, for the programs of `docs/BENCHMARKS.md`, the time of a build and the size of the executable with and without debug information, natively for x86-64 and through C, and write the table with the command that made it. This step had the debug information of arm64 too. The arm64 backend (M36) stands behind it now: step 36.9 writes that part and adds its rows to this table.
**Tests:** the measurements are in the document with the command that made them; the script runs to its end in the tests with one small program.

### 43.4 The CPU profile, and `varemara prof`
**Goal:** SPEC §25.6 for time.
**Read:** SPEC §25.6, §16.6; `reference/go/src/runtime/pprof/{pprof.go,proto.go,protobuf.go}` for the API and for how the file is written; the description of the format, `profile.proto`, of the tool `pprof`.
**Files:** `std/runtime/{profile_hosted.vare,profile_linux.vare,profile_libc.vare}` (the names that the layer has until step 34.1, which renames them with the others), `internal/lower`, `internal/native`, `internal/cgen` (the table of functions), `std/runtime/pprof/{pprof.vare,proto.vare,pprof_test.vare,PORT.md}`, `tools/prof/{main.vare,read.vare,main_test.vare}`, `cmd/varemara/{test.go,tool.go}`, `NOTICE`.
**Tasks:**
1. The runtime: `ProfileStart(hz int)` asks the system for a timer that sends the signal for profiles to the program that many times a second; the function that handles the signal walks the frames of the thread that it interrupted (each frame holds the address of its caller's frame: the native backend always writes frames so, and through C a program that reaches `ProfileStart` is built with `-fno-omit-frame-pointer`) and writes the return addresses into a buffer that was allocated in `ProfileStart`. It allocates nothing and takes no lock, like the handler of step 41.6, the other function of Varemara that a signal calls. `ProfileStop()` ends it and returns the buffer.
2. `runtime/pprof`: `StartCPUProfile(w io.Writer) cant` and `StopCPUProfile()`, which writes the samples with the function of each address, in the format of `pprof`. The function is found in a table that a program has when it reaches `ProfileStart`: a row for every function that was compiled, also one that is no step of a route, with its address, its name, its file and the line of its declaration. The table is new (the descriptions of §21 have no address and are for steps only): the lowering lists the functions, the native backend writes the addresses, and the C backend writes pointers to the functions. An address belongs to the function with the nearest address below it; the line of a sample is that of its function. The file is (a message of protocol buffers, packed with gzip), with an encoder of the few field kinds that the format needs.
3. `varemara test -cpuprofile <file>` starts and stops the profile around the tests and benchmarks.
4. `tools/prof <file>`: reads the file and prints the table of SPEC §25.6 with its columns: `flat`, the time in the function itself; `flat%`, its share; `cum%`, the sum of the shares down to this row. The rows are sorted by `flat`. `-n <rows>`.
**Tests:** a program with one function that takes nearly all the time: it is the first row of `varemara prof`; the file is read by `go tool pprof -top` (skipped with a message when `go` is not there); a program with four threads; `tools/prof` on a golden file.

### 43.5 The memory profile, and the end of the milestone
**Goal:** SPEC §25.6 for memory.
**Read:** SPEC §25.6, §11.4 (the tracking allocator), §15 (how a test finds a leak).
**Files:** `std/runtime/pprof/heap.vare` and its test, `cmd/varemara/test.go`, `tools/prof`, `docs/GUIDE.md`, `docs/RELEASES.md`, `cmd/varemara/{run,run_test}.go`.
**Tasks:**
1. `pprof.WriteHeapProfile(w io.Writer, t *mem.Tracking) cant`: for every block that the tracking allocator still holds, its size and the route that allocated it, in the format of `pprof`.
2. `varemara test -memprofile <file>`: the program of the tests gives each test a tracking allocator of its own and fails a test that leaves a block (step 8.2). With the flag it keeps, for every test, the size and the route of the blocks that were still held when the test ended, and writes all of them when the tests end. So the file shows what the tests leaked; without a leak it has no sample. `tools/prof` prints bytes in place of seconds for such a file.
3. A section "Profiles and debuggers" in `docs/GUIDE.md`. Version `0.8.8`; tags; publish.
**Tests:** a program that keeps memory from two places and writes its own profile with `WriteHeapProfile`: both rows are there with their sizes; a package of tests with a test that leaks, under `-memprofile`; all tests.

## M60: Possible routes

**Before 60.1.** Read SPEC §28 in full and steps 42.1, 42.7–9 and 55.1–2. Follow the Rules, including the memory regression convention. Work on one numbered step per session. Use the same small fixtures throughout these milestones. Steps 60.1 to 61.5 exercise internal interfaces. Step 62.1 exposes the public command. The reporting tool lives in `tools/coverage` and uses `std/vare/...`. Keep test builds and runtime instrumentation with the compiler and library. M27 statement coverage and M44 dependencies are still ahead. Each milestone's last step updates release notes and the version.

### 60.1 Define the inventory and the example that the ledger misses
**Goal:** make the four counting units of §28.1 executable as tests.
**Read:** SPEC §6, §8.5–6, §15, §16.1, §28.1. Inspect `std/testing/ledger.vare` and `internal/routes/{graph,tree}.go`.
**Files:** `tools/coverage/internal/model`, `tools/embed.go`, shared fixtures under `testdata/coverage`, `internal/frontcompat`.
**Tasks:** define structural keys, sites, status and per-kind counts. Make a tiny module with two callers of one failure and two callers of one event. Give one caller a test that asserts the route and another a test that only executes it. Include a third caller never exercised, leading to the same tags. Hand-write the exact expected inventory and evidence before implementing the searches.
**Tests:** ordinary tests pass the tag ledger while the fixture has route gaps. Count the helper's own route as well. Cover identical names across packages, repeated sites, a method, a literal and generic instances. Moving a declaration by one line changes its location only.

### 60.2 Error routes and ownership of tags
**Goal:** enumerate all selected error declarations and propagation paths.
**Read:** SPEC §9, §16.1, §28.1–2, `internal/routes/tree.go` and its M42 port.
**Files:** `internal/routes`, `std/vare/{routes,load}`, `tools/coverage/internal/inventory`, `internal/frontcompat`.
**Tasks:** expose a structured visitor with declaration identities, call sites, terminal sites and search status. Keep both front ends in sync. Use production files and the selected package patterns. Include packages with no tests. Follow actual passing edges through `try`, `fail e`, assignments, named returns and resolved indirect calls. Preserve identity through invisible steps. Share the existing search rules. Never parse a printed tree to manufacture identities.
**Tests:** compare finite paths with `cant -routes` root by root. Cover wrapping with a different tag, a caught error, direct and indirect returns, `resume`, an import outside the selected set, private declarations and a package with no tests. Existing command goldens stay unchanged.

### 60.3 Outcome routes and dynamic edges
**Goal:** enumerate outcomes even where a callee's errors are handled.
**Read:** SPEC §8.3–6, §10, §16.1, §28.1–2.
**Files:** both route packages, `tools/coverage/internal/inventory`, fixtures and comparison tests.
**Tasks:** walk the outcome graph using `GrowsRoutes` rules. Retain the declaring tag even when its function is invisible. Resolve known alternatives and identify uncertain targets, dynamic branch names, thread callbacks and resumed places. Keep possible sites separate from observed ones.
**Tests:** compare with `grows -routes` for direct, interface and function-value calls. Exercise constant and computed branches, invisible functions, a thread, multiple saved places, two declarations with the same tag spelling and a function that grows without propagating errors.

### 60.4 Bound analysis and report uncertainty
**Goal:** no infinite traversal or silently inflated percentages.
**Read:** SPEC §16.1, §28.2, steps 60.1–3.
**Files:** route packages, inventory and model packages, `internal/frontcompat`, graph stress tests.
**Tasks:** enforce route and traversal budgets before materializing large results. Detect cycles on the current path. Deduplicate identities independently of display strings. Store root, kind, site and reason for each limitation. Aggregate statuses without contaminating unaffected categories. Record peak memory, traversal count and command for a dense graph. Version `0.8.9`.
**Tests:** self and mutual recursion, a shared diamond, exact limit and limit plus one, exhausted search budget, unresolved dispatch, empty inventory, bounded and repeatable output. Compare both front ends and confirm ordinary `cant` and `grows` failures retain their tags.

## M61: Test evidence

### 61.1 Instrumented tests and attribution
**Goal:** identify the test responsible for each observation without changing the tested program.
**Read:** SPEC §8, §12, §15, §16.2–3, §21, §28.3, steps 55.1–2.
**Files:** `cmd/varemara/test.go`, `internal/build`, `internal/lower`, `std/runtime`, `std/testing/testing.vare`, `std/thread`, `internal/e2e`.
**Tasks:** implement an internal test build option, distinct cache entry and private per-package evidence channel independent of stdout. Define a versioned stream with build and package identity, test start and finish, identifiers, sites, status, dropped-record counters and completion marker. Bound storage and synchronize workers outside user allocators. Carry test identity into threads and nested cases. Preserve the environment and cleanup on failure.
**Tests:** normal and external test packages, duplicate case names, nested failure, `Fatalf`, filtered tests, setup outside tests, late worker, interrupted stream, forced exhaustion, cache alternation and a noisy test. No evidence may migrate into the next test. Run native, C and a separate thread-sanitized fixture.

### 61.2 Observe errors and actual propagation
**Goal:** credit an executed route only when that error leaves its root.
**Read:** SPEC §8.5, §9.2–8, §28.3. Inspect `internal/lower/{fail,errlife,defer}.go`, `std/runtime/{error,match,route}.vare`.
**Files:** those packages, shared lowering and backend tests, `testdata/coverage`.
**Tasks:** record creation before reader trimming. Link a local error to its origin through a move, clone, return and propagation. Observe actual exits after deferred work that can change results. Keep lifetimes distinct when addresses are reused. Do not copy metadata. Distinguish reduced and imported errors. Preserve the normal ABI and output.
**Tests:** two callers and one tag, caught versus propagated failures, retry then success, replacement by a new error, an error passed to a helper, reduced error under allocation failure, JSON import, recursive calls and same-address reuse. Compare exact executed sets across backends.

### 61.3 Observe live events
**Goal:** credit real leaf creation and preserve its provenance.
**Read:** SPEC §8.3–5, §10, §12, §28.3.
**Files:** `internal/lower/grow.go`, `std/runtime/route.vare`, `std/destiny/{grow,path,tree,filter,loaded}.vare`, fixtures.
**Tasks:** observe a successful append under the correct fate root. Retain sufficient origin data for live copies. Distinguish loaded recordings. Handle repeated leaves, filters, threads, branches and resumed places. Keep nil-fate semantics and tree locking intact. A disabled recording produces no executed event.
**Tests:** a metadata expression with a visible side effect under nil fate, nested roots, a copied tree after the original is freed, repeated identical leaves, a loaded dump, a worker and a delayed resume. Verify byte-identical ordinary dumps and zero additional user allocations.

### 61.4 Distinguish explicit checks from execution
**Goal:** know exactly which test verified each path.
**Read:** SPEC §8.5, §15, §28.3, `std/testing/ledger.vare` and `runtime.MarkOutcome`.
**Files:** `std/runtime/match.vare`, `std/destiny/{read,leaf,ask,filter}.vare`, `internal/lower`, `std/testing`, fixtures.
**Tasks:** preserve the existing marks independently. Capture the effective test call site and actual matched object for each qualifying query. Carry successful matches through route cases of error switches and each §15 tree query. Credit full root-to-tag chains and explicitly named suffixes. Keep assertions from internal production handling out. Record matching leaves individually even when one query returns several.
**Tests:** true and false matches, partial method names, a bare tag, a shorter suffix, `HasRoute`, route and tag switches, `Find`, `Only`, `Ends`, a test helper and a production helper. Include two tests with identical text but different objects. Confirm the ledger gives the same answer with probes on and off.

### 61.5 Merge evidence and inventory
**Goal:** every credited assertion has an execution of the same identity and origin.
**Read:** SPEC §28.1–3 and proofs of 60.4 and 61.1–4.
**Files:** `tools/coverage/internal/{evidence,model}`, test driver, `internal/e2e`.
**Tasks:** validate records against the binary and inventory. Keep passing observations and failing or ambiguous evidence separate. Merge unique keys, sites and test names in stable order. Retain unmatched paths with reasons. Respect final parent status. Compute per-function, per-package and overall counts from sets. Version `0.8.10`.
**Tests:** check the hand-written fixture of 60.1, a test failing after a successful assertion, partial data, incompatible or truncated streams, shuffled order, duplicate events and two packages exercising the same dependency. Assert `asserted <= executed <= possible` for each counted row and no invented coverage for unresolved observations.

## M62: Coverage reports

### 62.1 Public command and one test run
**Goal:** `varemara coverage ./...` prints the four counts and both percentages.
**Read:** SPEC §15, §16.1, §25, §28.4, steps 42.1, 61.1 and 61.5.
**Files:** `cmd/varemara/tool.go`, `tools/{embed.go,README.md}`, `tools/coverage/main.vare`, runner and text renderer, CLI tests.
**Tasks:** register the embedded tool. Use the running compiler's path and library from step 42.1 for instrumented tests. Discover each selected package once. Handle flags for backend, compiler, sanitizers, test filter and route limit. Preserve test, ledger, leak and lock failures. Route tool and child diagnostics independently from report data. Implement aggregate and package summaries with exact counts and display-only rounding.
**Tests:** current directory, subtree, no tests, no routes, unknown package, invalid flags, build failure, failed test, untested tag, lock mismatch, filtered run, large counts and repeated invocations. Prove one test run per package with a side-effect counter.

### 62.2 Detailed gaps and test attribution
**Goal:** give a developer a missing path and the exact code to test.
**Read:** SPEC §28.1–4.
**Files:** `tools/coverage/internal/{model,text}`, command and golden tests.
**Tasks:** add function summaries, `-func`, `-errors`, `-outcomes`, `-missing` and `-unasserted`. Show sites, test and subtest names, successful check positions, uncertain candidates and unmatched executions. Keep display filters separate from counted sets. Include limitations in summaries.
**Tests:** golden output for each flag and meaningful combinations, ambiguous and unknown functions, partial searches, repeated sites, different packages with the same display names and the three statuses of §28.4. Compare totals before and after filtering.

### 62.3 Stable JSON for agents and CI
**Goal:** consumers can recover every count and inspect evidence without parsing the terminal.
**Read:** SPEC §28.4–6, `std/encoding/json` ownership rules.
**Files:** `tools/coverage/internal/report`, `tools/coverage/testdata`, `docs/ROUTE_COVERAGE.md`, CLI tests.
**Tasks:** pin field names, types, enums, ordering, nullability and identity encoding for schema 1. Include the run configuration, revision when available and deterministic source digest. Implement `-json FILE` and `-json -`, temporary output with safe replacement and a checked reader for later comparison. Reserve policy and comparison fields. Document a complete example and release all decoded storage.
**Tests:** round-trip and independent decoding, byte-stability under shuffled evidence, stdout with noisy tests, empty and partial runs, malformed input, unknown version, duplicate identities, bad counts, failed write and absence of absolute paths or user values.

### 62.4 Offline interactive HTML
**Goal:** go from a low percentage to the exact untested route or assertion site without a server.
**Read:** SPEC §28.4–5, §17.1 and the HTML template guidance in `docs/AI_GUIDE.md`.
**Files:** `tools/coverage/internal/html`, embedded assets, fixture and CLI tests.
**Tasks:** generate a self-contained `-html FILE` from the same model. Add expandable package, function, route, test and site details, search, filters, readable status labels, incomplete-data notices and keyboard controls. Make the summary usable with scripts off. Embed all assets locally and escape data for each context. Reject output collisions before running tests.
**Tests:** compare HTML counts with JSON and terminal output. Check escaping of markup, quotes, Unicode and script terminators. Exercise filters, navigation, focus, narrow and wide layouts offline in a browser. Record the checks and any unavailable browser in the proof. Request JSON and HTML together and show the tests ran once.

### 62.5 Tool outcomes, examples and integration
**Goal:** the public command works from the embedded distribution.
**Read:** SPEC §17.5, §25, §28.4–5, §28.7.
**Files:** `tools/coverage`, `tools/embed.go`, `examples`, `docs/{GUIDE,AI_GUIDE,ROUTE_COVERAGE}.md`, README and end-to-end tests.
**Tasks:** grow outcomes for packages analysed and reports written. Support the tool recording rules without recursively instrumenting the reporter or exposing user payloads. Add a runnable error example and an event example showing an explicit tree, worker join and cleanup. Document how to turn an executed but unasserted route into a checked one. Version `0.8.11`.
**Tests:** run from a clean cache outside the checkout, replay tool outcomes with `destiny`, compare both backends and all formats, run the examples before and after adding assertions, and verify ordinary tests, `cant`, `grows` and `destiny` goldens.

## M63: Coverage policy

### 63.1 Exact thresholds
**Goal:** CI can require asserted route coverage by kind.
**Read:** SPEC §28.2, §28.4 and §28.6.
**Files:** `tools/coverage/internal/policy`, CLI, renderers and tests.
**Tasks:** parse `-min-errors` and `-min-outcomes` as exact decimals. Use checked integer arithmetic for comparisons. Apply each policy to its full selected set independent of display filters. Print required, actual, missing and incomplete reasons in all formats. Keep reports on nonzero exits.
**Tests:** 0, 100, exact equality, 2/3 against 66.67, malformed decimals, overflow, one empty kind, filtered and partial runs, an unrelated incomplete category, failed tests and combined thresholds. Verify exit codes and diagnostic precedence.

### 63.2 Compare commits without changing the checkout
**Goal:** compare a previous JSON artifact with the current source.
**Read:** SPEC §28.5–6, steps 60.1 and 62.3.
**Files:** `tools/coverage/internal/{policy,report}`, fixtures for two revisions and tests.
**Tasks:** implement `-baseline FILE`. Validate schema, configuration, integrity and scope. Preserve the old artifact. Diff identities and exact fractions for all rows, with package and function drill-down. Separate removed, added, newly exercised, newly checked and lost paths. Surface incompatible or unavailable observations.
**Tests:** two saved revisions, changed line numbers only, renamed and removed routes, a new package inside a pattern, one lost assertion offset by a gain, empty rows, mismatched build options, an edited baseline and a baseline colliding with an output path.

### 63.3 Regression gates and diagnostic parity
**Goal:** one lost assertion remains visible even if the global percentage improves.
**Read:** SPEC §28.5–7.
**Files:** command, policy and the three renderers, CLI and tool recording tests.
**Tasks:** add `-fail-on-regression`, per-kind policy outcomes, deltas and links to the affected rows in HTML. Apply §28.6 independently to surviving items and aggregate coverage. Keep the report-only comparison useful without a gate. Document a CI workflow saving one revision's JSON and comparing a later one.
**Tests:** unchanged, improved and decreased coverage, including equal displayed fractions with different exact values, incomplete baselines, missing baseline flag, combined policies, a failing ledger and report I/O failure. Check all three outputs and the status code together.

### 63.4 Cross-backend validation and costs
**Goal:** quantify the cost and limits before the library audit.
**Read:** SPEC §28, steps 58.5 and 62.5.
**Files:** `internal/e2e`, `internal/frontcompat`, `scripts`, `docs/{GUIDE,AI_GUIDE,ROUTE_COVERAGE}.md`.
**Tasks:** compare normalized identities, evidence and statuses across native, gcc, clang and sanitizer modes. Measure ordinary and instrumented time, memory, binary and artifact size for small, dense, recursive and threaded fixtures. Verify the instrumentation is absent in ordinary output. Document unsupported and uncertain cases and all command examples, including CI. Version `0.8.12`.
**Tests:** run the complete fixture matrix with clean controls, hot and cold caches and deliberate overflow. Check unchanged ledger, lock, profiles and memory diagnostics. Recheck coexistence with statement counters when step 27.8 adds them.

**After 63.4: what the owner changed (2026-12-20, SPEC O54, P74, §28.9).** The first run on a package of the library listed more than 400,000 routes, nearly all of them combinations of wrappers that no program has, and took more than 8 GB. Steps 63.5 to 63.10 change the tool before any of M60 to M63 is published. The four milestones are published together when the whole run passes on 63.10. Each step moves the rules that it builds from §28.9 into §28.1 to §28.7 and §25.10. The version stays `0.8.12`.

### 63.5 The name, and a report that said nothing ran
**Goal:** the command is `varemara routes`, and its counts of what ran are right for a package of the library.
**Read:** SPEC §25.10, §28.3 and §28.9; steps 61.2, 61.5 and 62.1.
**Files:** `tools/coverage` to `tools/routes`, `tools/{embed.go,README.md}`, `cmd/varemara`, `docs/ROUTE_COVERAGE.md` to `docs/ROUTES.md`, `examples/coverage-*` to `examples/routes-*`, `scripts/{bench-coverage.sh,coverage-html.mjs}`, guides, tests (`scripts/audit-std.sh` of 64.1 follows when its branch does).
**Tasks:**
1. `varemara coverage -limit 1000` in `std/archive/zip` said that its tests ran none of 40,610 routes, the shortest included, although they pass. Find the cause in the probes, the stream, the merge or the inventory, and fix it there. If the evidence was lost or refused, the report must say so and not show a zero (§28.2).
2. Rename the command, the tool, the page, the scripts, the examples and the tests. `varemara coverage` is an unknown command. Leave `testdata/coverage` and the proofs of finished steps as they are.
**Tests:** a small package that shows the cause of task 1 and fails without the fix, and a package of the library whose count of what ran is not zero. `go test ./docs ./tools ./cmd/varemara` and the end-to-end tests of the tool. No `varemara coverage` is left outside the entries and proofs of finished steps.

### 63.6 Routes end at an open call
**Goal:** a call that can be many functions is one route and not all their combinations.
**Read:** SPEC §8.6, §16.1 and §28.9; steps 60.2 to 60.4.
**Files:** `internal/routes`, `std/vare/routes`, `tools/routes/internal/{inventory,model,evidence}`, `internal/frontcompat`, `testdata/coverage`.
**Tasks:** give `Walk` a setting that ends a way at a call with two or more functions behind it, reported once for the call and the kind, and follows it when there is one. `cant -routes` and `grows -routes` do not use it. Give the model an open route. Merge what ran through an open call as observed routes below it, with their tests and checks, outside the counts.
**Tests:** one, two and no functions behind an interface and behind a function value; a wrapper that wraps itself; three wrappers, whose orders gave many routes before and give one now; a literal passed to `t.Run` and to `thread.Start`, which is followed; a call where no function can fail and one can have an outcome. Two readers passed by two tests give two observed routes and the same count. The compiler and its port give the same routes (`internal/frontcompat`). The output of `cant -routes` and `grows -routes` is the same bytes as before.

### 63.7 Routes start at the tests and at `main`
**Goal:** a report follows what a run does, and names what no test reaches.
**Read:** SPEC §15 and §28.9; steps 60.2, 61.1 and 61.5.
**Files:** `tools/routes/internal/{inventory,model,evidence}`, `tools/routes/main.vare`, `std/vare/load`, fixtures.
**Tasks:**
1. Load the test files with the packages, the external test package included. Take the test functions and `main` as roots, leave out the steps of test files, and write a route from its entry.
2. Merge the routes of several tests, and choose the test that a route that did not run stands below.
3. Show a route of `main` with the entry from which tests checked or ran the rest.
4. List the functions with tags that no test reaches.
**Tests:** a helper between a test and the package; two tests with one route, one of which checks it; a test of an external package; nested cases; a package without tests, whose functions are all in the list; a function reached only through an open call, which leaves the list when a test ran it; a program whose test calls a function below `main`; a test that starts in another package and enters the selected one.

### 63.8 The reports: for a reader, for an editor, and not in memory
**Goal:** the text of §28.9, a JSON that an editor can use, and a small process.
**Read:** SPEC §28.4 to §28.6 and §28.9; steps 62.2 to 63.3.
**Files:** `tools/routes/internal/{text,report,html,policy,compare}`, `docs/ROUTES.md`, golden files, `scripts`.
**Tasks:**
1. Write the text grouped by test, with places relative to the directory of the call, the open calls, the list of the functions that no test reaches and the counts. Use the words checked, ran and not run in the text, the page and the documents. Keep the flags of §28.4.
2. Define the JSON anew: places with `file`, `line` and `column`, the statuses, the open calls with what ran through them, the functions that no test reaches. Document each field with a complete example that a test keeps true.
3. Write the JSON and the page one route at a time, through the temporary file, and store each name once in the inventory. Read a saved report of `-baseline` the same way.
4. Apply the thresholds and the regressions to the new counts as §28.9 says.
**Tests:** golden files of the three formats; a place opened from another directory and from a package of the library; the same bytes twice; a failed write that leaves the old file; a test taken away, which cannot raise a share and is a regression; a generated package of 100,000 routes under a limit on the memory of the process, which fails with the writer of 62.3.

### 63.9 Measured on the library, and the end of M60 to M63
**Goal:** the counts are of use in a real package before the audit of the library starts.
**Read:** SPEC §28.7 and §28.9; step 63.4.
**Files:** `docs/{BENCHMARKS,ROUTES,GUIDE,AI_GUIDE,RELEASES,QUESTIONS}.md`, `internal/e2e`, `scripts/audit-std.sh`.
**Tasks:** run `archive/zip`, `archive/tar`, `compress/flate`, `encoding/json`, `net/http` and `strings` with the default limit, one at a time and each with a limit on its memory. Record for each the routes, the open calls, the searches that stopped, the functions that no test reaches, the size of the JSON, the time and the peak, beside the figures of `archive/zip` from before 63.5. When ordinary calls still give too many routes for a reader, write the figures and a proposal to `docs/QUESTIONS.md`. Repeat the matrix of 63.4. Give every command of `scripts/audit-std.sh` a limit on its memory, record a command that goes past it as such, and keep the sum of the limits below the memory of the machine.
**Tests:** the matrix of 63.4, the examples and the script with a command that goes past its limit. The whole `go test -race ./...` for M60 to M63 on this commit.

### 63.10 The outcomes of what is passed in are not listed
**Goal:** the owner's answer to QUESTIONS 913 (2026-12-20, SPEC O55): a function that does not know which events it can have has no routes for them; the user is told, and chooses what to test.
**Read:** SPEC §28.9; QUESTIONS 913; steps 63.6 and 63.9.
**Files:** `std/vare/routes`, `tools/routes`, `docs/{SPEC,ROUTES,GUIDE,AI_GUIDE,BENCHMARKS,RELEASES,QUESTIONS}.md`, `internal/{e2e,testutil}`.
**Tasks:**
1. The search for outcomes goes only where the source names the function, and only where that leads to an outcome. It gives nothing for an open call.
2. Note the open calls behind which a function has an outcome, and name those of the selected packages in the three formats.
3. Show an outcome that a test ran through such a call, with its tests and checks, and leave it out of every count, threshold, regression and comparison.
4. Measure the six packages of 63.9 again. Repair what the whole run on 63.9 found.
**Tests:** a package whose function is given a writer with an outcome, one without, and a function value, with its text and its JSON; a threshold of 100 that it meets; a saved report with such a route and one without, compared both ways; a call in a package that is not selected; a call that the source names beside one that it does not. The whole `go test -race ./...` for M60 to M63 on this commit.

## M64: Standard library audit and repairs

**Final application of both toolsets.** Finish steps 54.1–59.5 in their order in this file and 60.1–63.10 first. Read SPEC §27, §28 and the memory regression convention. These steps require running the commands, changing the affected library code and tests, and verifying the fixes. A plan or a list of findings alone leaves the milestone unfinished. Split a large step by package using rule 9. Keep a single checklist across sessions so packages cannot disappear between batches.

### 64.1 Inventory and baseline
**Goal:** account for every standard library package before repairs.
**Read:** SPEC §15, §16.1, §17, §28.8. Inspect `std/README.md`, `std/vare.mod`, the embed list, `internal/e2e/vtest_test.go`, `internal/testutil` and the current build constraints.
**Files:** `scripts/audit-std.sh`, `scripts/README.md`, `docs/STD_AUDIT.md`, harness tests and step proofs.
**Tasks:**
1. Discover packages from source independently of the test runner. Reconcile this set with the loader and embedded library. Include internal packages, packages without tests, target-specific files and packages with test exclusions. Keep fixtures separate. Record revision, compiler, host, target, C compilers, available sanitizers, commands, limits, timeout and exit status per package and mode.
2. Build the compiler from the checkout. Run ordinary tests, the history and sanitizer matrix of 64.2, both vet selections of 64.3 and the full coverage sweep of 64.4, including sanitized C for comparison in 64.5. Keep independent checks running after a failure. Preserve raw results in separate revision and mode directories outside `std`. Use the repository timeouts and process cleanup rules. Keep a concise index and counts in the proof.
3. Give every issue a package, source location, evidence, responsible layer, next step and state. Reconcile discovered, run, skipped, failed, untested and unsupported sets explicitly. Never overwrite this baseline with a later run.
**Tests:** exercise the script on temporary packages with a skipped mode, no tests, one failure followed by a passing package, an unavailable sanitizer and a forced timeout. Omit a package report on purpose and check the reconciliation fails. Then produce the real baseline.

### 64.2 Fix memory and concurrency defects
**Goal:** repair every reproducible memory or race failure and protect against recurrence.
**Read:** SPEC §9.6, §11–12, §27, §28.8 and the 64.1 findings. Review `PORT.md` and ownership rules for each affected package.
**Files:** affected `std` packages and tests, compiler or runtime where responsible, `testdata/coverage`, `testdata/run`, isolated sanitizer fixtures and audit record.
**Tasks:** run the following matrix from the checkout with the just-built compiler. Run each sanitized C build both with the history option shown below and without that option. Use individual package reruns for diagnosis. Run thread sanitization separately on every threaded package, including newly discovered ones missing their `tsan` marker. Check the marker list against actual worker, timer and callback use.

```sh
varemara test -backend native std/...
varemara test -backend c -cc gcc std/...
varemara test -backend c -cc clang std/...
varemara test -backend native -mem-history 1024 std/...
varemara test -sanitize -cc gcc -mem-history 1024 std/...
varemara test -sanitize -cc clang -mem-history 1024 std/...
varemara test -sanitize-threads "$threaded_package"
```

For each problem first preserve a failing reproducer. Inspect allocation, release and access sites. Test the correct allocator, copied handles, views after resize or reset, repeated cleanup, partial initialization, `try`, `fail`, deferred cleanup and cross-thread lifetime as applicable. Sweep allocation failures with `mem.NewFailing` on affected fallible operations. Fix the underlying cause and repeat all applicable modes. Where a package has no direct tests, add focused tests or a checked integration fixture exercising its behaviour.
**Tests:** verify a failing and a clean neighbour for every fix. Rerun the isolated stale-access controls of M58 and the six regressions of 55.3. Require expected live counts, no invalid releases and no unhandled sanitizer reports. Keep failure logs and rerun results, including unavailable modes.

### 64.3 Complete the ownership review across the library
**Goal:** turn inferred assumptions into reviewed library contracts and correct callers.
**Read:** SPEC §17.1, §27.3, §27.5–6, §28.8 and the 59.4 inventory.
**Files:** `std/**/*.vare`, associated tests and `PORT.md` files, ownership fixtures, guides and audit record.
**Tasks:** run `varemara vet std/...` and `varemara vet -checks missingownership,ownership std/...`. Review annotated slots as well as missing ones, including unexported methods and cross-package calls. Trace allocation, borrowing, retention and release on success and failure. Fix invalid callers, actual lifetime errors, misleading documentation and incorrect contracts. Add supported annotations. Document the lifetime of nested storage, conditional ownership, receivers and other unexpressible cases with a concrete test and reason. Keep the raw gaps visible. Do not blanket-suppress warnings.
**Tests:** rerun both commands. Reconcile every original finding, added declaration and remaining gap. Check callers of changed APIs under tracking and sanitizers. Pair each checker correction with a fixture distinguishing a false alarm from a real violation. Confirm annotations alone do not change ordinary binary behaviour.

### 64.4 Close missing error and outcome paths
**Goal:** test and explicitly assert every feasible route exposed by the audit.
**Read:** SPEC §8–10, §15, §17.5, §28.1–4, §28.8. Review the 64.1 JSON and affected packages' ledger and lock files.
**Files:** affected library implementations, ordinary and external tests, `varemara_outcomes_test.vare` where present, focused integration fixtures and audit record.
**Tasks:**
1. Run `varemara routes -missing -json native.json -html native.html std/...` on the native host and repeat explicitly with `-backend c -cc gcc` and `-backend c -cc clang` using distinct destinations. Inspect `-errors`, `-outcomes`, `-unasserted` and `-func` views. Reconcile the counts by package, including the functions that no test reaches, unmatched observations, recursion and search limits. Compare equivalent backend evidence.
2. For each executed but unasserted route add a successful explicit full-route check and verify the behaviour behind it. For each never-executed feasible route construct a deterministic input, failing allocator, local fixture or controlled dependency to exercise it first. Use a real tree and correct fate root for events. Exercise both callers when a tag is shared. Test failure and success, exact error route, emitted and absent outcomes, relevant values and cleanup. Avoid internet dependencies. Never synthesize coverage by loading a recording.
3. Investigate surprises in library bodies, declarations and the coverage tool. Fix the responsible layer. Recheck dense roots using `cant -routes` or `grows -routes` for one root and rerun package coverage with a recorded higher `-limit` where practical. Keep unresolved entries visible. Record why a statically possible path cannot occur when that conclusion can be demonstrated. Never weaken a tag, lock, assertion or denominator to make the report green.
**Tests:** show each new test changes its intended item's evidence from missing to asserted. In a temporary fixture remove the assertion and confirm it returns to executed-only. Run ordinary tests, ledger and lock checks and repeat the affected coverage and sanitizer runs.

### 64.5 Final full-library rerun and handoff
**Goal:** verify the repaired standard library from one revision and preserve evidence for future releases.
**Read:** SPEC §27.6, §28.6–8, steps 64.1–4 and the repository definition of done.
**Files:** final fixes and tests in affected packages, `scripts/audit-std.sh`, `docs/{STD_AUDIT,ROUTES,RELEASES}.md`, version and proof.
**Tasks:**
1. Repeat the complete 64.1 inventory, ordinary tests, both history and sanitizer builds, separate thread runs, default vet, explicit ownership audit and all coverage reports on the repaired tree. Run coverage with sanitized C too, using the same options for the initial and final reports. Record exact commands and revision. Any further fix triggers a fresh final run. Preserve baseline, final JSON, HTML, logs and a per-package summary without machine-local paths in the published documents.
2. Compare like-for-like artifacts with `-baseline` and, on complete comparable runs, `-fail-on-regression`. Check losses even when overall percentages rise. For incomplete runs compare observed evidence and explain why a gate could not pass. List counts of possible, executed and asserted errors and outcomes at tag and route level, all regressions, remaining unknowns, ownership exceptions and skipped configurations. Keep unsupported checks distinct from passes.
3. Apply §28.8 acceptance criteria. Fix remaining reproducible failures before closing. Record any concrete blocker and its affected scope. Do not claim universal memory safety or 100% verification from a partial report. Keep a reproducible final baseline for subsequent library changes. Version `0.8.13`. Continue with 44.1.
**Tests:** check that every discovered package has a final entry and every old finding a disposition backed by a test or documented limitation. Run the full repository checks. Demonstrate on a temporary fixture that an injected ownership mistake, bad free, lost error assertion and lost event assertion each fail their corresponding check. Remove the fixture from the audited input.

## M44: Dependencies

### 44.1 What a build needs to know of modules
**Goal:** the compiler reads the modules that a program needs from the disk, picks their versions and checks their hashes. Nothing is fetched yet.
**Read:** SPEC §25.7, §4.1, §16.2; `reference/go/src/cmd/go/internal/mvs/mvs.go` and its test for the choice of versions; `reference/go/src/cmd/vendor/golang.org/x/mod/semver` for the order of versions.
**Files:** `internal/mod/{modfile.go,semver.go,mvs.go,hash.go,dir.go}` and tests, `internal/build/load.go`, `cmd/varemara/dev.go`, `NOTICE`.
**Tasks:**
1. This part is in the compiler, in Go, because every build needs it (SPEC §25, "Written in Varemara").
2. `modfile.go`: read `vare.mod`: `module`, `require` (one line, or a block in parentheses), `replace <path> => <directory>`, and the two lines of the safety profile, `unsafe <import path> [<import path> ...]` and `profile <name>` (SPEC §22.8). The profile stands behind this step now: the two lines are read, kept and written back here, and nothing acts on them until the steps 31.1 and 31.3. A line that is none of these is a diagnostic with its line.
3. `semver.go`: versions `vMAJOR.MINOR.PATCH` with an optional part after `-`, and their order.
4. `mvs.go`: from the `vare.mod` of the program and of every module that it needs, the list of modules with the version of each: the highest of the versions that any of them asks for.
5. `dir.go`: the directory of modules is `varemara/mod` in the cache directory of the user (`$XDG_CACHE_HOME`, or `~/.cache`); a module lies in `<path>@<version>/`.
6. `hash.go`: the hash of a module is made as Go makes its `h1`: a text with a line for every file below the directory of the module, without a directory `.git`, sorted by path: the SHA-256 of the file in hex, two spaces, the path with `/` from the directory of the module, a line feed. The hash is the SHA-256 of that text, in hex. `vare.sum` has a line `<path> <version> <hash>` for each module. The directory of a `replace` has no hash and no line.
7. A build looks up an import path in the module that owns it, reads its files from the directory of modules (or from the directory of a `replace`), and checks the hash against `vare.sum`. A module that is not there is the error `module <path> <version> is not on this machine: run varemara mod download`. A module without a line in `vare.sum` is the error `module <path> <version> is not in vare.sum: run varemara mod tidy`. A hash that differs is an error with both hashes. A build never starts `git` and never uses the network.
8. `varemara dev modgraph [dir]` prints the list of task 4 as JSON, for the tools: an array of objects with the fields `path`, `version`, `dir`, `hash` and `missing`; the program's own module is the first, without a version and a hash, and a module of a `replace` or of `vendor` has the directory that the build reads. A module that is not on the machine has `missing` as true and no hash, and is no error here: its own `vare.mod` could not be read, so the list may still lack what it needs.
**Tests:** Go's tests of the choice, ported to the Go test of `mvs.go`; `modfile` and `semver` table-driven; a program of three modules in a temporary directory of modules: it builds; with one changed file, the error of the hash; with one directory missing, the error that names the command. Every error tag with its route.

### 44.2 `varemara mod download` and `vare.sum`
**Goal:** the modules of a program are fetched by a tool in Varemara.
**Read:** SPEC §25.7; step 44.1; the manual of `git clone` and `git archive`.
**Files:** `std/vare/mod/{modfile.vare,semver.vare,hash.vare,*_test.vare,PORT.md}`, `tools/mod/{main.vare,download.vare,git.vare,main_test.vare}`, `cmd/varemara/tool.go`, `internal/frontcompat/mod_test.go`.
**Tasks:**
1. `std/vare/mod`: the reading and the writing of `vare.mod` (a file that is written again keeps its comments and the order of its lines), the order of versions, and the hash of step 44.1, ported from `internal/mod`.
2. `tools/mod download`: ask the compiler for the list (`$VAREMARA dev modgraph`), download every module that is `missing`, and ask again until none is (what a module needs is known only when it is there). For a module, run `git` (`os/exec`): clone the repository that the path names (`https://<path>`, without a last part `/v2`, `/v3` and so on, which is the version and no directory of the address), take the files of the tag `<version>` into a temporary directory beside the place, work out the hash, and rename the directory to its place. A module that is there is not touched.
3. When `vare.sum` has the module, the hash must be the same, or the module is removed again and the command fails with both hashes. When it has not, the line is added.
4. The variable `VAREMARA_MOD_TEST_ROOT`, for the tests: when it is set, the repository of a path is the directory `<root>/<path>` and not a place on the internet.
5. `internal/frontcompat/mod_test.go`: for a list of directories, the hash that the Go code and the Varemara code work out is the same.
**Tests:** with git repositories that the test makes under a temporary root (rule 3 of this part): downloading two modules, one of which needs the other; a tag that does not exist; a hash in `vare.sum` that is wrong; a second run that does nothing. No test uses the network.

### 44.3 `get`, `tidy`, `verify`, `vendor`
**Goal:** the other commands of SPEC §25.7.
**Read:** SPEC §25.7; steps 44.1 and 44.2.
**Files:** `tools/mod/{get.vare,tidy.vare,verify.vare,vendor.vare}` and tests, `internal/build/load.go` (the directory `vendor`), `cmd/varemara/tool.go`.
**Tasks:**
1. `varemara get <path>[@<version>]`: without a version, or with `@latest`, the highest tag of the repository that is a version of the path's major number (`v0` and `v1` for a path without an ending, `v2` for `/v2`), and one with a part behind `-` only when there is no other, which is Go's rule; add or change the line `require` of `vare.mod`; download; print the line of SPEC §25.7.
2. `varemara mod tidy`: add a `require` for every import of the program that no module of `vare.mod` owns (with the highest version). The module of such an import is found as Go finds it: the whole path, then the path without its last part, and so on, is asked as a repository (`git ls-remote`, or a directory under the root of the tests), and the longest one that exists is the module. Then remove the ones that nothing imports, and write `vare.sum` with exactly the modules of the build.
3. `varemara mod verify`: work out the hash of every module of the build on the disk and compare with `vare.sum`; print each that differs; exit code 1 when one does.
4. `varemara mod vendor`: copy the files of every module of the build to `vendor/<path>/` of the program, and write `vendor/modules.txt` with the list. A build of a program with a directory `vendor` reads the modules from there and checks them against `vare.sum`.
5. A module whose version is 2 or more has `/v2` (or the number) at the end of its path, in its `vare.mod` and in the imports.
**Tests:** each command over the repositories of the test, with `vare.mod` and `vare.sum` after it as golden files; a build from `vendor` with the directory of modules empty.

### 44.4 Modules and the other tools, release 0.9
**Goal:** the tools that knew one module know many, and the milestone is closed.
**Read:** SPEC §25.7; steps 42.9, 42.10 and 44.1.
**Files:** `std/vare/load`, `tools/doc`, `tools/vet`, `docs/GUIDE.md`, `docs/RELEASES.md`, `cmd/varemara/{run,run_test}.go`.
**Tasks:**
1. `varemara doc <path>` and `varemara vet` work for a package of a module in the directory of modules: `vare/load` asks `$VAREMARA dev modgraph` where each module lies (the choice of versions is not ported).
2. A section "Dependencies" in `docs/GUIDE.md`. Version `0.9.0`; tags; publish.
3. This step had three tasks more, for parts of the compiler that stand behind it now. They moved: the manifest of a build lists every module (step 32.3); the rule SP-7 of the safety profile holds for a package of another module (step 31.3); a program of two modules gives the same bytes from the same `vare.mod` and `vare.sum` (step 32.1).
**Tests:** `varemara doc` and `varemara vet` over a program of two modules that the test makes in a temporary directory of modules; all tests.

## M45: Editors and the playground

### 45.1 Answering questions about a program that is being written
**Goal:** a package that the language server asks: what is at this place of this file, in a program that may not compile.
**Read:** SPEC §25.8; steps 42.2 and 42.7.
**Files:** `tools/internal/ide/{snapshot.vare,query.vare,ide_test.vare}`, `std/vare/load`, `std/vare/parser`, `std/vare/types` (where a mistake stopped the work too early).
**Tasks:**
1. `ide.Snapshot`: a program (loaded by `vare/load`; `ide.Open(dir, a)` makes the first one) in which some files are replaced by text that the editor holds. `snapshot.With(file, text)` gives a new snapshot; the old one stays good until it is freed. The memory is by package: the tree and the types of a package are in an arena of their own, with a count of the snapshots that use it. A new snapshot shares the packages that it does not check again; freeing a snapshot lowers the counts, and an arena is freed when its count is zero. `vare/load` gets what this needs: files whose text is given in place of the one on the disk, and the parsing and checking of one package at a time.
2. A file with mistakes still gives a tree (step 42.2: the parser goes on after a mistake, and is not changed here) and types for everything outside the mistake. One thing more is needed of the parser, for the completion of step 45.4: `x.` without a name behind the dot gives a selector with an empty name, in a mode that only `ide` turns on. For the types: where `vare/types` stops at the first mistake of a function, give it a mode that only `ide` turns on, in which it marks that expression as "type unknown" and goes on. Without the mode the checker is as it was, diagnostic for diagnostic, and the tests of step 42.8 run without it.
3. A package is checked again in a new snapshot when one of its files changed, or when a package that it imports was checked again. Every other package uses the result of the snapshot before. `ide` counts the packages that it checks, for the test.
4. `snapshot.At(file, line, col)` returns what stands there: the identifier, its type, the declaration that it refers to, and the innermost call that the position is inside of.
5. `snapshot.Diagnostics(file)`: the diagnostics of the parser and of the checker for one file.
**Tests:** for files with a mistake in each kind of place (a missing brace, an unknown name, a wrong type), `At` still answers for the lines before and after; a program of ten packages: after one changed line in a package that nothing imports, the count of checked packages grows by one, and after a change in a package that two others import, by three (the test prints both times and judges neither); freeing every snapshot leaves no block.

### 45.2 The language server: files and diagnostics
**Goal:** an editor shows the mistakes of a file while it is typed.
**Read:** SPEC §25.8; the specification of the Language Server Protocol 3.17: "Base Protocol", "Lifecycle Messages", "Text Document Synchronization", "Publish Diagnostics", "Document Formatting".
**Files:** `tools/lsp/{main.vare,rpc.vare,protocol.vare,text.vare,server.vare,lsp_test.vare}`, `tools/lsp/testdata/*.session`, `cmd/varemara/tool.go`.
**Tasks:**
1. `rpc.vare`: read and write messages on the standard input and output: a header `Content-Length`, then JSON (`encoding/json`).
2. `protocol.vare`: the types of the messages that the steps 45.2 to 45.4 use, with the names of the protocol.
3. `text.vare`: the protocol counts a column in units of UTF-16, the front end in bytes: the two functions that convert a position.
4. `server.vare`: `initialize` (answer with the list of what the server can do, which grows with the steps), `initialized`, `shutdown`, `exit`; `textDocument/didOpen`, `didChange` (whole text), `didClose`: make a new snapshot and send `textDocument/publishDiagnostics` for the file, with the diagnostics of the front end and the findings of `vet` (the package `tools/vet/checks`, step 42.9). The program of a file is the one of the nearest directory above it with a `vare.mod`; the root that `initialize` names is used when there is none.
5. `textDocument/formatting`: the text through `vare/printer`, as one edit of the whole file; no edit for a file with a syntax error.
6. A session file under `testdata` has the messages that an editor sends and the ones that the server must answer, in order: a line that starts with `> ` is sent, a line that starts with `< ` must come back, each one message as a line of JSON without its header. The test compares the messages as parsed JSON, so the order of the keys does not count, and puts the directory of the test's program where a file has `$ROOT`.
**Tests:** `lsp_test.vare` runs each session against the server in the same process (through two pipes); a message that is not JSON, and a method that the server does not know, get the error answers of the protocol; the server ends with the exit code 0 after `shutdown` and `exit`.

### 45.3 The language server: asking
**Goal:** hover, go to definition, find references, the symbols of a file.
**Read:** the specification of the protocol: "Hover", "Go to Definition", "Find References", "Document Symbols", "Workspace Symbols".
**Files:** `tools/lsp/{hover.vare,definition.vare,references.vare,symbols.vare}`, `tools/internal/ide/refs.vare`, `tools/lsp/testdata/*.session`.
**Tasks:**
1. `textDocument/hover`: the declaration of the name as text, its comment (`vare/doc`), and for a function or a method the line `can't:` of step 42.10.
2. `textDocument/definition`: the file and the range of the declaration, also in the library (a file under `VAREMARA_STD`).
3. `textDocument/references`: every use of the declared thing in the program; `ide` gets an index from a declaration to its uses.
4. `textDocument/documentSymbol` (the declarations of a file, methods under their type) and `workspace/symbol` (names of the program that contain the text asked).
**Tests:** sessions over `examples/service` and `examples/generics` with the positions and answers written out.

### 45.4 The language server: writing
**Goal:** completion, the parameters of a call, renaming.
**Read:** the specification of the protocol: "Completion", "Signature Help", "Rename", "Prepare Rename".
**Files:** `tools/lsp/{completion.vare,signature.vare,rename.vare}`, `tools/internal/ide/complete.vare`, `tools/lsp/testdata/*.session`.
**Tasks:**
1. `textDocument/completion`: after a dot, the fields and methods of the type in front of it, or the exported names of the package; elsewhere, the names of the scopes from the innermost outward, and the keywords. Each item has its kind and its type as detail.
2. `textDocument/signatureHelp`: inside the parentheses of a call, the declaration of the function and the number of the parameter that the cursor is at.
3. `textDocument/prepareRename` and `textDocument/rename`: every use is changed; the rename is refused with a message when the new name is no identifier, when it is already declared in a scope of one of the uses, or when the thing is declared in the library.
**Tests:** sessions; after each rename of the tests the program is built with the compiler and must have no diagnostic.

### 45.5 What an editor needs
**Goal:** the directory `editors/`.
**Read:** SPEC §25.8; the description of TextMate grammars.
**Files:** `editors/varemara.tmLanguage.json`, `editors/grammar_test.go`, `editors/testdata/*.vare`, `editors/vim/{syntax/varemara.vim,ftdetect/varemara.vim}`, `editors/README.md`.
**Tasks:**
1. The grammar: comments, strings with their escapes, numbers, keywords (SPEC §4.3), predeclared names (§4.4), directives (`//vare:`), the names of declared functions and types.
2. `grammar_test.go`: a small Go program of the test applies the grammar's patterns line by line; a line of a test file is followed by a comment that marks columns and the scope expected there (`// ^^^^ keyword.control.varemara` for the four columns above the marks). The grammar keeps to patterns that Go's `regexp` runs too (no looking ahead or behind, no reference to a group): the test fails for a pattern that it cannot compile.
3. `editors/vim`: a syntax file with the same groups.
4. `editors/README.md`: for Neovim, Helix and Emacs, the lines of their configuration that start `varemara lsp` for files that end in `.vare`.
**Tests:** the grammar test; the grammar file is valid JSON; the lines of `editors/README.md` for each editor name the command `varemara lsp`. No extension for an editor is written in this step (the owner's word, 2026-12-12).

### 45.6 The playground, release 0.10
**Goal:** SPEC §25.9.
**Read:** SPEC §25.9; `std/net/http` (the server).
**Files:** `tools/play/{main.vare,server.vare,run.vare,page.vare,play_test.vare}`, `tools/play/page/{index.html,play.js,play.css}`, `scripts/play-page.sh`, `cmd/varemara/tool.go`, `docs/GUIDE.md`, `docs/RELEASES.md`, `cmd/varemara/{run,run_test}.go`.
**Tasks:**
1. The page: a text area with line numbers, the buttons Run, Format and Vet, and a place for the output. Its three files are part of the tool as constant strings (`page.vare` is written from them by `scripts/play-page.sh`, which this step adds); it loads nothing from another server.
2. `POST /run` with the source as the body, plain text: write it to a temporary directory, build it with `$VAREMARA build`, run the program under three limits, and answer with JSON that has the fields `output`, `diagnostics` and `exit`. The limits: after 10 seconds the process is stopped (`Process.Kill`); the server reads at most 1 MB of output and then stops it; and the program is started through `sh -c 'ulimit -v 524288; exec "$0"' <program>`, so that the system gives it no more than 512 MB. `POST /fmt` and `POST /vet` the same way through `vare/printer` and `tools/vet/checks`: the answer of `/fmt` has the fields `source` and `diagnostics`, that of `/vet` the fields `findings` and `diagnostics`.
3. The server listens on `127.0.0.1:8080`. `-addr` with another address prints first: `warning: anybody who reaches this address can run programs on this machine`.
4. A section "Editors and the playground" in `docs/GUIDE.md`. Version `0.10.0`; tags; publish. The next step is 27.1.
**Tests:** `play_test.vare` starts the server on a free port of the loopback address and sends the three requests; a program that never ends is stopped after the limit; a program that prints without end is cut; after the test no process and no temporary directory is left.

---

## M27 to M33: Evidence for the qualification of the compiler

The owner asked for these milestones on 2026-12-12 (SPEC O30 to O31). SPEC §22 says what each piece of evidence is; read §22.1 before any step. These rules hold for every step of M27 to M33:

1. **No claim.** No document, flag, message, comment or commit message says "qualified", "certified", "compliant" or "safe" of the compiler, of a build or of a program. Write what was checked and by which test or tool, with the tool's version. What nothing checks goes under "not shown" in the same document. Step 27.1 adds the test that reads for these words.
2. **A tool that is missing.** A test that needs a tool which is not on the machine is skipped with a message that names the tool (`z3 is not installed: the rewrite rules for 64 bits were not proved`). The step writes the install command to `docs/QUESTIONS.md`, and its entry in `docs/IMPLEMENTED.md` lists what did not run. A check that did not run is never written down as passed. A tool may be installed by the agent when it needs neither `sudo` nor a licence to accept and goes under the home directory of the user (the owner's rule of 2026-12-12; a Go toolchain with `go install golang.org/dl/...` is such a tool): say in the entry what was installed and where. Any other tool is the owner's to install.
3. **Nothing of a text under copyright.** The clauses of a standard are named by number. No sentence of one is copied, not into a comment either.
4. **No private key.** Never make, read, copy or store one, not for a test either. A script that signs takes the public key and leaves the signing to the agent of the owner's system (SPEC O31).
5. **Long runs** (random programs, mutants) are started under `timeout -k` in the background. The step is finished with the result of a run of the length that the step names, and the entry in `docs/IMPLEMENTED.md` has the commit, the date, the length and the numbers.
6. **The validator is alone.** Nothing under `check/` imports a package of the compiler, and no package of the compiler imports one of `check/`. Both use `github.com/rm4n0s/errors` for their errors, as AGENTS.md asks.
7. **A floor only goes up.** A step that measures a number below the floor that the spec names writes tests until it is reached. If that cannot be done in the step, the floor in the file is the number that was measured, the entry says so, and `docs/QUESTIONS.md` gets the question. A later step never lowers a floor.
8. **Evidence is made by a command.** Every number in a document under `docs/qualification/` comes from a script under `scripts/`, and the document names it. Nothing there is typed in by hand but reasons.
9. **The language, the library and the tools are whole.** Since 2026-12-12 M37 to M45 stand before these milestones (SPEC O41), so that the evidence is built once. Every step here works on all of it: the rules that came from SPEC §24 to §26, embedding, `init`, complex numbers, `min`, `max` and `clear`, the descriptions that `reflect` reads, the packages of M41, the packages `vare/...`, the module `tools`, debug information, the profiles and the modules of a build. A step that lists what it covers (the operations of the lowered form, the kinds of statement that the generator writes, the packages that a script walks) lists these too.
10. **There are two front ends.** A step that changes `internal/lexer`, `internal/parser`, `internal/types`, `internal/routes` or the loading of files and modules (a new directive, a new line of `vare.mod`, a new rule for which files belong to a build) changes `std/vare/...` in the same step (Conventions), and `go test ./internal/frontcompat` passes.

## M27: Requirements and coverage

### 27.1 Identifiers for the rules of the specification
**Goal:** a rule of the spec can be named, and a program can read the list.
**Read:** SPEC §22.1, §22.2.
**Files:** `cmd/reqtrace/{main.go,spec.go}` and tests, `docs/qualification/{README.md,requirements.tsv,claims-allowed.tsv}`, `docs/SPEC.md` (§4 to §7), `docs/claims_test.go`, `scripts/README.md`.
**Tasks:**
1. `cmd/reqtrace list`: read `docs/SPEC.md`, find every mark `<!--VR-nnnn-->`, and write `docs/qualification/requirements.tsv`: identifier, section, `front`, `native`, `c` or `both`, state (`in force`, `withdrawn` with the version), and the text of the sentence, list item or table row that the mark ends. The need of a rule is `both` unless a second word in the mark says otherwise (`<!--VR-0007 front-->`). A mark between backquotes or in a block of code is text and no mark (SPEC §22.2 shows one that way). The text of a list item or of a table row is the whole item or row; the text of a sentence starts behind the last full stop, question mark or colon that a space or the end of a line follows and that is not between backquotes, and at the start of the paragraph when there is none. A mark at the end of a list item takes the item's own text, without the items below it; a mark inside an item takes the sentence that it ends. `<!--no rule-->` at the end of an item or a row says that it is a reason or an example and has no rule (step 27.2 tests that every item and row has one of the two).
   A rule is withdrawn by hand: its mark is taken out of the spec and the state of its row in the file becomes `withdrawn 0.13.0`. `list` keeps a withdrawn row as it is and writes every other row anew.
2. `cmd/reqtrace mark -next`: print the next free number, so that two steps never give the same one.
3. Mark every rule of §4 to §7, as §22.2 defines a rule. One sentence that says two things that can be tested apart is two rules: split the sentence. Do not change what the spec says.
4. Errors of the command with `rm4n0s/errors`, a tag and a route test each: a mark that stands twice, a mark without text before it, a number that is in the list and gone from the spec without being withdrawn.
5. `docs/claims_test.go` (rule 1): read every Markdown file of the repository, every string of the Go files under `cmd/`, every string of the `.vare` files under `tools/` (the tools print messages too) and every script, without `reference/`, `third_party/` and `testdata/`. A hit is a sentence (or a string) that has one of the words `qualified`, `certified`, `compliant`, `compliance`, `conformant` or `safe` as a whole word, in any case, together with one of `compiler`, `Varemara`, `varemara`, `build`, `program`, `executable` or `backend`. The test fails for a hit that is not in `docs/qualification/claims-allowed.tsv`: file, the sentence, the reason. Go through the hits that exist once: rewrite the ones that claim something, and list the others (the sentences of SPEC §22.1 that say what the compiler is not, the name of the standard, "safe for several threads", the places of the plan and of `docs/QUESTIONS.md` that quote the words).
**Tests:** the list is the one that the command writes from the spec (the test fails when they differ); no identifier twice; a table-driven test of the reader with small documents; every code block and every sentence of §1 to §3 and §18 to §20 is without a mark; the claims test, with a table of sentences that must and must not pass.

### 27.2 Marks for §8 to §12
**Goal:** routes, errors, outcomes, memory and threads have identifiers.
**Read:** SPEC §8 to §12, §22.2.
**Files:** `docs/SPEC.md`, `docs/qualification/requirements.tsv`.
**Tasks:** mark every rule of §8 to §12 by the method of step 27.1, and give the items and rows of §4 to §12 that are no rule their `<!--no rule-->`. A rule that the two libraries decide (AGENTS.md, "Port, don't invent") is still a rule of the spec and gets its mark.
**Tests:** those of step 27.1; a test that every list item and table row of the marked sections has a mark or the word that leaves it out (`<!--no rule-->` for a reason or an example).

### 27.3 Marks for §13 to §17, §21, §22 and §24 to §28, and the packages of the library
**Goal:** the list is complete.
**Read:** SPEC §13 to §17, §21, §22, §24 to §28 and `std/README.md`.
**Files:** `docs/SPEC.md`, `cmd/reqtrace/library.go`, `docs/qualification/requirements.tsv`.
**Tasks:**
1. Mark the remaining sections. The rules of §16 about the commands and of §22 are `front` unless they are about what a built program does. The steps of M53 and of M37 to M45 moved the rules of §24 and §26 into the sections where they belong, without identifiers (those milestones stand before this one): they are marked with their sections, by the steps 27.1 to 27.3. What is still a rule in §24 or §26 is marked there. The rules of §25 about the tools are `front`. Include §27. Mark the `vet` and command rules `front`, shared tracking behaviour `both` and ASan-specific behaviour `c`. For §28 mark inventory, reports and policy `front`, execution and assertion evidence `both`. Use the tests of M60 to M64. §23 is marked by the steps that build its targets (step 34.6 on).
2. A rule `VL-nnnn` for every package in the table of `std/README.md`, the packages of M37 to M45 included (`reflect`, `math/cmplx`, the packages of M41, `runtime/pprof`, `vare/...`), numbered in the order of the table, kept in a column of that table: "does what Go's package does, but for what `PORT.md` lists". A package that Go does not have (`runtime`, `mem`, `thread`, `c`, `simd`, `cpu` and the others that the table shows without a Go package) has the text "does what SPEC says" with the section of the spec that describes it. `reqtrace list` reads them from there.
**Tests:** every package of `std` that a program can import has its `VL-` rule, and every `VL-` rule a package.

### 27.4 Tests name their rules, and the report
**Goal:** `scripts/trace.sh` prints which rule has which tests, for each backend.
**Read:** SPEC §22.2; `internal/testutil/runprog.go` for the variants of a test program.
**Files:** `cmd/reqtrace/{tests.go,report.go}` and tests, `scripts/trace.sh`, `docs/qualification/{open.tsv,TRACE.md}`.
**Tasks:**
1. Find the comments `// covers: VR-0733 VR-0734`: in the first comment of `main.vare` of a directory under `testdata/run`; above the functions `Test...` of the `_test.vare` files of a directory under `testdata/vtest`, of a package of `std` and of a package of `tools`; in the first comment of a file under `testdata/errors`, and of the first file by name where a test there is a directory; and above a function `Test...` of a Go test. The Go test of a file of `testdata/errors` is `TestErrorFiles/errors/<name>` of `internal/types`. A rule that is not in the list is an error of the command.
2. Which backend a test counts for: a program under `testdata/run` or `testdata/vtest` for `native` and `c`, and only for `c` with a file `skip-native`; a Go test of `internal/native`, `internal/asm` or `internal/obj` for `native`; one of `internal/cgen` for `c`; a program under `testdata/errors`, a test of a package of `tools` and a Go test of any other package (`internal/frontcompat` among them) for `front`; a test of a package of `std` for its `VL-` rule with both.
   A test program is a subtest with a subtest for each variant (`TestRun/programs/<name>/<variant>`; the variant is the last part of the name, also where the name of a package of `std` has slashes of its own). A variant whose name starts with `native` is of the native backend, one whose name starts with `gcc` or `clang` of the C backend (the later variants `-strict` and `-checked` too). The program covers its rules for a backend when at least one variant of that backend passed and none of that backend failed; a skipped variant is neither. A function `Test...` of a `_test.vare` file has the result of the Go subtest that ran its package.
3. `scripts/trace.sh` runs `go test -json ./...` and gives the result to `cmd/reqtrace report`: a test that failed, was skipped or did not run covers nothing.
4. The report of §22.2 on the standard output, and `TRACE.md`: a row for each rule with its tests in three columns.
5. `open.tsv`: identifier, backend (`front`, `native` or `c`; a rule that is open for two has two lines), reason. The exit code is 1 for a rule in force that lacks a test for a backend that it needs and is not in `open.tsv`, and for a rule in `open.tsv` that has a test.
**Tests:** table-driven, over a small tree of a spec and tests under `cmd/reqtrace/testdata`: a rule with tests for both, one for C only, one that is open, one that is open and covered, a test that was skipped, a test that names a rule which does not exist. Every error tag with its route.

### 27.5 The test programs name their rules
**Goal:** every program under `testdata/run` and `testdata/errors` says what it covers.
**Read:** SPEC §22.2; the first comment of each program.
**Files:** `testdata/run/*/main.vare`, `testdata/errors/*`, `docs/qualification/open.tsv`.
**Tasks:**
1. Add the `// covers:` line to every program, from what its first comment says that it shows and from reading it. A program covers a rule when it would fail if the compiler broke that rule; a rule that the program merely uses is not covered by it.
2. No golden file changes: the line is a comment.
**Tests:** every directory under `testdata/run` and every file under `testdata/errors` has the line; `scripts/trace.sh` runs to its end (it may still exit with 1).

### 27.6 The other tests name their rules, and the gaps are closed
**Goal:** `scripts/trace.sh` ends with 0.
**Read:** SPEC §22.2.
**Files:** `testdata/vtest/*`, the Go tests of `internal/`, new programs under `testdata/run/27.6-*` and `testdata/errors/27.6-*`, `docs/qualification/{open.tsv,TRACE.md}`.
**Tasks:**
1. The `// covers:` lines of the packages under `testdata/vtest` and of the Go tests that test a rule of the spec.
2. For every rule that still has no test: write the test program, with both backends. Where a test cannot be written in this step (a target that the machine lacks, a rule that waits for a later milestone), put the rule in `open.tsv` with that reason.
3. A new program that finds a difference between the backends, or between a backend and the spec, is a mistake to fix in this step when the fix is small, and otherwise an entry of `docs/QUESTIONS.md` with the program kept as a test under `skip-native` or in `open.tsv`.
**Tests:** `scripts/trace.sh` exits with 0; the entry in `docs/IMPLEMENTED.md` has the numbers of its report.

### 27.7 Coverage of the compiler's own code
**Goal:** the share of statements that the tests run is known for each package, and cannot fall.
**Read:** SPEC §22.3; `go help build` on `-cover`, and `go tool covdata`.
**Files:** `scripts/coverage.sh`, `docs/qualification/coverage-floor.tsv`, `internal/testutil` (the compiler that the end-to-end tests build), `scripts/README.md`.
**Tasks:**
1. `scripts/coverage.sh [-module <directory>] [-floor <file>]` (the repository and `docs/qualification/coverage-floor.tsv` without them): run `go test -cover` for every package with `-test.gocoverdir`, build the compiler of the end-to-end tests with `go build -cover` (`internal/testutil` does that when the variable `VAREMARA_TEST_COVER` is `1`) and run those tests with `GOCOVERDIR`, merge, and print for each package of `internal/`, `cmd/` and (later) `check/` the share of statements.
2. `coverage-floor.tsv`: package, floor. `scripts/coverage.sh -write-floors` writes the file from what it measured (rule 8: nothing under `docs/qualification/` is typed by hand but reasons). The floor is 90% for the packages of SPEC P47 (`lexer`, `parser`, `types`, `routes`, `lower`, `cgen`, `native` and its packages, `asm`, `obj`) and the number measured, rounded down, for the others. Rule 7 for a package below 90%.
3. The script fails below a floor, and prints a package that is two points above its floor so that the floor can be raised.
**Tests:** the script on a small module under `scripts/testdata` with a floor that holds and one that does not. The entry in `docs/IMPLEMENTED.md` has the table.

### 27.8 `-cover`: statements
**Goal:** a Varemara program counts the statements that it runs.
**Read:** SPEC §22.3, §16.2, §16.6, §21.
**Files:** `internal/lower/cover.go`, `internal/build`, `cmd/varemara/{cover.go,build.go,test.go}`, `std/runtime/cover.vare`, `docs/qualification/README.md` (the format of a profile), tests, `testdata/run/27.8-*`, `testdata/vtest/27.8-*`.
**Tasks:**
1. The counters of statements are there: step 42.11, which stands before this step since 2026-12-12, wrote them for fuzzing (`internal/lower/cover.go`, `std/runtime/cover.vare`, `build.Options.Counters`). Read that code and its entry first. This task says what the counters are; where what is there differs from it, change it, and run the tests of step 42.11 again. The lowering adds a counter in front of every run of statements that are always executed together, when the build has `-cover` (the flag sets the option of step 42.11). A counter is added to by an atomic operation, so that a program with threads has no race in its counters. The packages of the program's own module get counters, without their `_test.vare` files; with `test` it is the package under test. The library gets none unless it is the module under test, or `-coverpkg <import paths>` names packages of it (`-coverpkg runtime`); add the flag to SPEC §22.3. The counters are a table of the program with, as constant data, the file, the lines and the columns of each.
2. The runtime writes the profile when the program ends, also after a panic and after `os.Exit`: to the file that the variable `VAREMARA_COVER_FILE` of the environment names, and nowhere without it. `-coverprofile <file>` is a flag of `run` and `test`, which start the program with that variable. `-covermode` takes only `statement` in this step. The format is text, a line for a counter, sorted, without a time.
3. `varemara test -cover` prints `coverage: 87.5% of statements` before the last line of a package. `varemara cover <file>...` adds profiles up and prints the shares for each file; `-func` for each function; `-uncovered` the statements that did not run.
4. `-cover` is part of the key of the cache. The runtime's own functions for the counters are not counted.
5. Check coexistence with M60 to M64. Run the route fixtures and standard library audit after enabling statement coverage. Preserve separate counters, cache entries, denominators and reports for `cover` and `routes`.
**Tests:** a program with a branch that is not taken, with the profile as a golden file, the same byte for byte with both backends; a program that panics still writes its profile; two profiles added up; the diagnostics and the error tags of `cover` with their routes.

### 27.9 `-covermode decision`
**Goal:** every decision is known to have been true and false.
**Read:** SPEC §22.3.
**Files:** `internal/lower/cover.go`, `cmd/varemara/cover.go`, tests, `testdata/run/27.9-*`, `docs/qualification/README.md` (the format of a profile).
**Tasks:**
1. The decisions, as §22.3 defines them. Two counters, for true and for false: the condition of an `if` and of a `for`, and an expression with `&&` or `||` wherever it stands (an argument, a result, the value of a variable). Only the outermost such expression is a decision, `a && (b || c)` is one, and an `if` whose condition is such an expression has one decision and not two. One counter: each case of a `switch` and of a type switch, and the way past all cases where there is no `default`.
2. A `for` without a condition has no decision, and neither has a condition that is a constant of the program (`for true`, `if debug` with a constant `debug`). A `range` loop has one: it is true when the loop runs its body and false when it ran over nothing. SPEC §22.3 has the `range` loop in its definition. The profile gets, for each decision, its position; `cover` reads the text of a decision from the source file.
3. The report: `decision was never false`, `decision was never true`, `case was never taken`.
**Tests:** a program that has every kind of decision, covered and not, with its profile and the output of `cover -uncovered` as golden files, the same with both backends.

### 27.10 `-covermode mcdc`
**Goal:** every condition is shown to decide alone.
**Read:** SPEC §22.3; the definition of the measure there, and nothing else: no text of a standard is copied.
**Files:** `internal/lower/cover.go`, `cmd/varemara/{cover.go,mcdc.go}`, `std/runtime/cover.vare`, `docs/qualification/README.md` (the format of a profile), tests, `testdata/run/27.10-*`.
**Tasks:**
1. For a decision of two to six conditions the program keeps a word of 64 bits: a bit for each way through the decision, which is the conditions that were evaluated with their values. Evaluating the decision sets the bit of the way taken. With threads the bit is set by an atomic operation. The lowering numbers the ways: it lists them in the order in which the conditions are evaluated from left to right, at every condition the way with `false` before the way with `true`, and the way at place i of the list has bit i (six conditions never give more than 64 ways). The list is written into the constant data of the counter and from there into the profile, with the positions of the conditions, so that `cover` reads it and does not work it out again. A decision of one condition has no word: its two counters of step 27.9 say whether its condition is covered.
2. `cover` works out from the bits of a decision which of its conditions are covered, by the rule of §22.3: two ways on record that differ in the condition and in the result, and in no other condition that both evaluated.
3. A decision of more than six conditions has no word: its conditions count as not covered and the report says `not measured: 9 conditions`.
4. The line of `test`: `coverage: 100.0% of statements, 98.6% of decisions, 97.1% of conditions (MC/DC)`.
**Tests:** a table of decisions (`a && b`, `a || b`, `a && (b || c)`, `(a || b) && (c || d)`, six conditions, seven) each with sets of inputs that cover every condition, all but one, and none, compared with what a small function of the test works out from the definition by trying all pairs; the same profiles with both backends; a program with threads under the thread sanitizer.

### 27.11 Freestanding counters, the library measured, release 0.11
**Goal:** the milestone is closed.
**Read:** SPEC §22.3, §13.
**Files:** `std/runtime/cover_freestanding.vare`, `cmd/varemara/cover.go`, `scripts/coverage-std.sh`, `docs/qualification/coverage-floor.tsv`, `docs/GUIDE.md`, `docs/RELEASES.md`, `cmd/varemara/{run,run_test}.go`.
**Tasks:**
1. A freestanding program has its counters between `vr_cover_start` and `vr_cover_end`. `varemara cover -raw <file> <executable>` makes a profile of the bytes that the program sent out, which are in the file; the table of the counters with their places is read from the executable, at the symbol `vr_cover_table`. The bytes are the counters in the order of the table, each a word of 64 bits with its lowest byte first. `runtime.CoverBytes() []byte` gives a freestanding program the memory between the two symbols, and nothing in a build without `-cover`. `examples/kernel` sends them over its serial line when it is built with `-cover`, behind a line `--- cover <n> bytes ---` and after everything else, so that its output without `-cover` is what it was.
2. `scripts/coverage-std.sh` runs the tests of every package of `std` with `-covermode mcdc` and writes the three shares of each into `coverage-floor.tsv`, as the floor of that package. From this step on the file has four columns: package, statements, decisions, conditions; the last two are empty for a package of the compiler, and `scripts/coverage.sh` reads the first two. No package is brought to a number in this step: the numbers are what the tests ported from Go reach.
3. A section "Coverage" in `docs/GUIDE.md`, with a program and its output, which `docs/docs_test.go` runs; `docs/RELEASES.md`; version `0.11.0`; tags; publish.
**Tests:** the kernel's profile is read back; all tests with both backends; `scripts/trace.sh` and `scripts/coverage.sh` end with 0.

## M28: Strict C

### 28.1 The flag, the rules as a table, and the tests around them
**Goal:** the frame of the milestone: a flag that changes nothing yet, the rules in a file that a test reads, and a test for each rule that still fails.
**Read:** SPEC §22.1, §22.11, §16.5.
**Files:** `cmd/varemara`, `internal/build`, `internal/cgen/strict.go`, `internal/testutil/{runprog.go,strictc.go}`, `internal/e2e/strictc_test.go`, `docs/qualification/strict-c/{RULES.tsv,EXCEPTIONS.md}`, `scripts/strict-c.sh`.
**Tasks:**
1. `-strict-c` for `build`, `run` and `test`: it chooses the C backend, is a mistake with `-backend native`, and is part of the key of the cache. `cgen.Options.StrictC`.
2. `RULES.tsv`, one row for each check of a rule, with five columns: the rule (`SC-3`); the kind of check (`test`, `compiler`, `sanitizer` or `tidy`); what does it (the name of the Go subtest, the flags of the C compiler, the name of the sanitizer, the check of `clang-tidy`); the state (`open` until the step that settles it, then `kept`); a reason, where one is asked for. A rule with several rows counts in the line of §22.11 under the kind of its first row.
   `EXCEPTIONS.md`: first the list of the functions of the C library (step 28.5), then a heading `### E-<number>: <rule>, <the function of the backend that writes it>` for each exception, with the reason under it. The number of exceptions is the number of those headings. Where the backend writes an exception into the C, it writes the comment `/* E-<number> */` on the same line. An exception that is a flag for the C compiler (`-fno-strict-aliasing`) has its comment in the first lines of the file, beside the line that names the flags.
3. Three variants of every test program: `gcc-strict` and `clang-strict`, built with `-strict-c`, and `gcc-strict-sanitize`, built with `-strict-c -sanitize`; each is run and its output compared with `want.txt`. "The strict variants" in the next steps are these three.
4. `testutil.ReadC`: the C that `-keep` left, as tokens, for the tests that read it. `TestStrictC` in `internal/e2e` has a subtest for each rule; the subtest of a rule that is `open` is skipped with that word, so the list of what is not done yet is what the test prints.
5. `scripts/strict-c.sh` prints the lines of §22.11.
**Tests:** the reader of the table (table-driven, with its error tags and routes); the flag with the native backend; the variants; `ReadC` on small pieces of C.

### 28.2 Control flow
**Goal:** SC-3, SC-4 and SC-5.
**Read:** SPEC §22.11 (the example); `internal/cgen/func.go`; `internal/lower/ir.go` for the statements that jump.
**Files:** `internal/cgen/{strict_flow.go,func.go}`, tests, `RULES.tsv`, `docs/SPEC.md`.
**Tasks:**
1. With `-strict-c` a function has one `return`, its last statement. A `return` before the end sets `result` and the flag `done`; a `break`, a `continue` and a jump to a label of the lowered form set a flag of their loop or block. The statements behind such a jump stand in an `if` that asks the flag, and a loop asks the flags in its condition.
2. A loop is `while` with its condition. A `switch` of C has a `break` at the end of every case and a `default`.
3. The deferred calls and the leaving of the frame of the route stand once, before the `return`.
4. Replace the example of SPEC §22.11 by what the backend now writes for that function, if it differs.
**Tests:** a golden C file of a function with each kind of jump, nested three deep, read before it is committed; every test program gives its output in the two strict variants and under the sanitizers; the subtests of the three rules.

### 28.3 Arithmetic and conversions
**Goal:** SC-2 and SC-7: the C means what §7.1 says without `-fwrapv`.
**Read:** SPEC §7.1, §22.11; `internal/cgen/prelude.go`; C11, 6.3.1.3, 6.5 and Annex J.2 for what is undefined.
**Files:** `internal/cgen/{strict_arith.go,prelude.go,expr.go}`, tests, `RULES.tsv`.
**Tasks:**
1. With `-strict-c` every addition, subtraction, multiplication, negation and shift of signed numbers is a helper function that works with the unsigned type and gives the signed result back by arithmetic that C11 defines for every value. The program is built without `-fwrapv`.
2. Every conversion between numbers of different kinds or sizes is written out, and a constant has the type of its use.
3. The helper functions are written one by one (SC-8 for them).
**Tests:** a program that takes every operation to its limits for every integer type, with the same output in the normal and the two strict variants, under the undefined-behaviour sanitizer and with `-Wconversion -Wsign-conversion`.

### 28.4 Pointers, types and declarations
**Goal:** SC-6, SC-9, SC-10 and SC-12.
**Read:** SPEC §21, §16.5, §22.11; `internal/cgen/types.go`.
**Files:** `internal/cgen/{strict_types.go,strict_names.go,types.go,expr.go}`, tests, `RULES.tsv`, `EXCEPTIONS.md`.
**Tasks:**
1. A slice, a dynamic array and a pointer have C types that name their element, with the layout of §21. The name is `vr_slice_` (`vr_dyn_` for a dynamic array) and the name that the backend already gives the type of the element in C: `vr_slice_int32`, `vr_slice_main_Point`, `vr_slice_vr_slice_uint8`. The helper functions that work on any slice get the size of an element and a pointer to bytes.
2. Where one word holds values of many types (the data of an interface, the environment of a closure, the block of an allocator) the conversion stays, as an entry of `EXCEPTIONS.md` for each kind, with the reason and the function of the backend that writes it.
3. Every object is defined once, with `static` when one file uses it; every function has a prototype; a result that is not needed is dropped with `(void)`.
4. A symbol of more than 31 characters (§16.5 allows 200) is written as `v<n>_<symbol>`, where n is its place among the long symbols of the program in the order of their names, so that two names differ in their first 31 characters. `-keep` leaves a file `symbols.tsv` beside the C with both forms.
**Tests:** the sizes and offsets of the new types against §21 (`_Static_assert` in the C, and a Go test); the subtests of the four rules; every test program in the strict variants.

### 28.5 Plain C11, the C library and the runtime
**Goal:** SC-1, SC-8 and SC-11.
**Read:** SPEC §13, §16.5, §16.6, §22.11.
**Files:** `internal/cgen/{strict_plain.go,prelude.go,atomic.go}`, the text of `threads.c`, `std/runtime/*_libc.vare` where a declaration has to change, tests, `RULES.tsv`, `EXCEPTIONS.md`, `docs/SPEC.md` (§16.5, §22.11).
**Tasks:**
1. List everything in today's C that only gcc and clang know (`__attribute__`, a name for the linker beside a declaration, `__builtin_` functions, the `__atomic` builtins, `#pragma`) and take the C11 way for each: atomic operations are those of `<stdatomic.h>`, a function of C is declared under its own name (SPEC §16.5 says today that it is declared under its Varemara symbol with the name for the linker beside it: add to §16.5 what `-strict-c` writes, and why the two names cannot meet). What has no C11 way is an entry of `EXCEPTIONS.md`. The same holds for what is no C at all: each flag that the build still gives the C compiler for the meaning of the program (`-fno-strict-aliasing`, `-ffp-contract=off`, `-fno-math-errno`) and each header beside the three of SC-8 (`<setjmp.h>`, `<pthread.h>`) is an exception with its entry. `math.Sqrt` is `__builtin_sqrt` today, which is no C11: with `-strict-c` it is compiled from its source. The text of `threads.c` is `internal/cgen/threads.c.txt`. The types of vectors are of gcc and clang only: with `-strict-c` every vector operation is a loop, as with `-no-simd` (done in step 28.3, which needed it for SC-2). Go through what M37 to M45 added to the C backend in the same way: the functions that `reflect.Value.Call` goes through (step 40.5, `internal/cgen/reflectcall.go`), the table of functions of the CPU profile and `-fno-omit-frame-pointer` (step 43.4), and `-g` (step 43.1): each keeps the rules, or is an exception with its entry.
2. The warnings that the file turns off for itself (§16.5) are not turned off: the C is written so that they do not fire, or the place is an exception.
3. No macro makes code; `#line` stays, so that a finding names the Varemara line.
4. The functions of the C library that the hosted runtime calls are a list in `EXCEPTIONS.md`'s first part. A freestanding program built with `-strict-c` calls none.
**Tests:** the strict variants build with `-std=c11 -pedantic-errors -Wall -Wextra -Werror` on gcc and clang; the subtests of the three rules; `examples/kernel` built with `-backend c -strict-c` starts in the emulator.

### 28.6 Every rule is kept or is an exception
**Goal:** the milestone is closed.
**Read:** SPEC §22.1, §22.11.
**Files:** `docs/qualification/strict-c/{RULES.tsv,EXCEPTIONS.md}`, `internal/e2e/strictc_test.go`, `docs/GUIDE.md`, `docs/RELEASES.md`, `cmd/varemara/{run,run_test}.go`.
**Tasks:**
1. No rule of `RULES.tsv` is `open`. Every exception names the rule, the reason and where the backend writes it (the format of step 28.1). The subtest of a rule passes over a line of the C that has a comment `/* E-<number> */` whose number is in `EXCEPTIONS.md` under that rule, and fails for every other place that breaks the rule; a test fails for a number of the file that the C of no test program has.
2. `clang-tidy` over the C of every test program, with the checks of the rows of kind `tidy` in `RULES.tsv` (start from `bugprone-*` and `clang-analyzer-*`; a check that is taken out is a row with a `-` in front of its name and the reason in the last column); skipped with a message that names the tool when it is missing.
3. A section on `-strict-c` in `docs/GUIDE.md` with the words of §22.11, which `docs/claims_test.go` reads; `docs/RELEASES.md`; version `0.11.1`; tags; publish.
**Tests:** `TestStrictC` without a skipped subtest; the tests of the library through `-strict-c` with gcc and clang; all tests.

## M29: The checked mode

### 29.1 `-checked`, and the lowered form as a file
**Goal:** the mode exists, and both backends build every test program in it. The validator comes with M30.
**Read:** SPEC §22.4, §16.2; `internal/lower/{ir.go,dump.go}`.
**Files:** `internal/lower/{file.go,read.go}` and tests, `docs/qualification/LOWERED.md`, `internal/build`, `cmd/varemara`, `internal/testutil/runprog.go`.
**Tasks:**
1. `LOWERED.md`: a text format for a whole lowered program, its functions, its types with their layouts and its data, with a version in its first line. Write it so that a person can read a function in it and so that it can be read back without loss. `lower.WriteFile` and `lower.ReadFile`.
2. `-checked` for `build`, `run` and `test`: the lowering writes the file (`<name of the program>.low` in the directory of `-keep`, in a temporary directory otherwise), the backend gets the program that `ReadFile` made of it and never the one in memory, the cache is not read or written, vectors are loops as with `-no-simd`, `-cpu` is refused, and with the C backend `-strict-c` is on. No debug information is written (step 43.1): the validator accounts for every byte of the file (step 30.6), and the sections of a debugger are not in the lowered form. `-checked` alone is as `-no-debug`, and `-checked -debug` is refused: `-checked writes no debug information: leave -debug out`. Add both to the list of SPEC §22.4.
3. Until step 30.8 the mode ends with the line `not checked: the validator comes with step 30.8` on the standard error output, so that no build of this milestone looks checked.
4. The variants `native-checked`, `gcc-checked` and `clang-checked` of every test program. A program whose file `flags` has `-cpu` or `-layer` has none of them, and a program with a file `skip-native` has no `native-checked`; the test says so in the line of the skip.
**Tests:** written and read back, the file is the same, byte for byte, for every test program; a test program gives the same output in the three variants; the cache directory is untouched after a build with `-checked`; `-checked -cpu avx2` and `-checked -debug` are refused, and an executable of `varemara build -checked` has no section whose name starts with `.debug`; a damaged file is an error with its tag and route.

### 29.2 The shapes of the native backend
**Goal:** a document says, for every operation of the lowered form, which instructions the native backend writes in the checked mode.
**Read:** SPEC §16.4, §21, §22.4; `internal/native`.
**Files:** `docs/qualification/SHAPES-native.md`, `internal/native/shapes_test.go`, `internal/native` where a shape has more than one form today.
**Tasks:**
1. Write the document from the backend's code, operation by operation: the place of every variable in the frame, the start and the end of a function, the calling convention, and for each operation and each kind of operand the instructions in the assembly syntax of §14.3. Where the backend has several forms for speed (an operand read from memory directly, a condition that becomes a jump), the checked mode has the ones that the document lists and no others.
2. The list of functions that are not compiled from their source in the checked mode (`math.Sqrt`, the atomic operations), each with its instructions.
3. Every shape of the document is in a block that a test can read: a whole small function in the format of `LOWERED.md` that has the operation, with its variables, then all the instructions of that function, its start and its end included. An address that the linker fills in (a call, a table of data) stands in the block as its name.
**Tests:** `shapes_test.go` reads the blocks, lets the backend compile each operation in the checked mode, and compares the bytes with the assembled instructions of the document, with the bytes of an address that the linker fills in set to zero on both sides; a test that each of the functions of task 2 gives the same as its source for a table of values that has every limit.

### 29.3 The shapes of the C backend
**Goal:** the same for the C of the checked mode.
**Read:** SPEC §16.5, §22.4, §22.11; `internal/cgen`; `docs/qualification/strict-c/RULES.tsv`.
**Files:** `docs/qualification/SHAPES-c.md`, `internal/cgen/shapes_test.go`.
**Tasks:**
1. The subset of C that `-checked` writes, as a grammar in the notation that the spec uses for syntax (§10.1: `GrowStmt = "grow" TagName "(" ... ")" .`): the declarations, the statements and the expressions that occur, and nothing else of C. It is strict C (§22.11): no jump and no label; where the backend has several forms for one operation, the checked mode has the ones of the document.
2. For each operation of the lowered form the C statement, and for each type its C type.
3. The whole text of the helper functions at the start of the file, as the document's last part: in the checked mode the file starts with exactly that text, one text for every hosted program and one for every freestanding program (`<stdatomic.h>` is included in every hosted one, with threads or without): the rule of §16.5 that only what a program reaches is written does not hold in the checked mode. The types of the program follow it.
**Tests:** as in step 29.2, for the blocks of this document (a block is a whole small function, and the C is compared as tokens); the start of the C of every test program is the text of the document.

### 29.4 Every encoding against two tools
**Goal:** no instruction that the compiler can write has bytes that GNU's and LLVM's tools read differently.
**Read:** SPEC §22.6; steps 13.2 and 24.6 in `docs/IMPLEMENTED.md`; `internal/native/amd64/enc_test.go`.
**Files:** `internal/native/amd64/{forms.go,all_test.go}`, `internal/asm/all_test.go`, `internal/native/amd64/testdata/all.golden`.
**Tasks:**
1. `forms.go`: a function for the tests that goes through every instruction of the encoder with every kind of operand that it takes: each register in each place, memory with every kind of address (base, index with each scale, displacements of 0, 8 and 32 bits, relative to `rip`), and immediates at the limits of each size. The assembler of §14.3 is led through the same list in its own syntax.
2. Compare the bytes three ways: with what `as` makes of the same instruction, with what `llvm-mc` makes of it, and by reading the bytes back with `objdump -d` and `llvm-objdump -d` and comparing the instruction and its operands. Where two tools choose different bytes for one instruction, the list of such pairs is in the test with the reason, and ours must be one of them.
3. The golden file has every form with its bytes, and in its first lines the versions of the tools that agreed with it.
**Tests:** the three comparisons, each skipped with a message that names the tool when it is missing; the golden file without any tool. The entry in `docs/IMPLEMENTED.md` has the number of forms.

### 29.5 Rewrite rules
**Goal:** every place where the compiler replaces code by other code is listed, and each has its proof.
**Read:** SPEC §22.6.
**Files:** `docs/qualification/REWRITES.md`, `internal/rewrite/{rewrite.go,rules.go}` and tests, `internal/rewrite/smt/*.smt2`, `internal/lower`, `internal/native`, `internal/cgen`.
**Tasks:**
1. Read the lowering and both backends for every rewrite: a place where the code that is written for an operation depends on the value of a constant operand or on the operation beside it (an operation with a constant that becomes another operation, a comparison that is simplified, a helper that is left out). A form that is chosen by the kind of an operand (a register, memory) is a shape of step 29.2 and no rewrite. The arithmetic of constants that the language itself asks for (§7) is not one. Write each into `REWRITES.md` with where it is.
2. Move each into the table of `internal/rewrite`. A rule is a Go value with a name, which is also its heading in `REWRITES.md`: two small trees of lowered operations with named holes (a value `x`, a constant `c`), a condition on the constants, and the widths that it holds for. The package has a small function that works out the value of such a tree for integers of a width; the test of task 3 uses it. The backends ask the table; the checked mode does not.
3. A rule has a test with every value of its operands when those are at most 2^32 cases, and otherwise the file `internal/rewrite/smt/<name of the rule>.smt2` in SMT-LIB that says "the two sides differ for some value", which `z3` must answer with `unsat`.
4. `TestEveryRuleHasItsProof` fails for a rule without either.
**Tests:** that no rewrite was missed is tested from the other side: the shape tests of steps 29.2 and 29.3 run once more for every operation that takes a constant, with the constants 0, 1, -1, 2, a higher power of two and the two limits of the type, and the checked mode must write the shape of the document for each; the tests of task 3 (the ones with `z3` skipped with a message when it is missing: the rules behind them are then listed as not proved on this machine); a build with `-checked` asks the table for nothing.

### 29.6 Random programs: integers, control flow, functions
**Goal:** a generator of valid programs that end and print the same every time.
**Read:** SPEC §7.1, §22.7; "Finding and understanding bugs in C compilers" (Yang, Chen, Eide, Regehr, 2011) for the method; name it in `NOTICE` as a method that the code was written after.
**Files:** `cmd/varesmith/{main.go,gen.go,types.go,stmt.go,expr.go}` and tests, `NOTICE`.
**Tasks:**
1. `varesmith -seed N [-size S]` writes one program to the standard output; the size is the number of statements, 100 without the flag. The same seed and size give the same bytes, on every machine: the generator has its own source of random numbers.
2. This step: integers of every size, bools, arithmetic, shifts, comparisons and conversions with their limits, variables, `if`, `for` with a constant count, `switch`, functions with several results, arrays and structs.
3. The program ends: a loop counts to a constant, and a function calls only functions that were written before it.
4. The program is defined: no use of memory that was freed, no nil pointer, nothing of the last paragraph of §7.1. A panic is defined, and may happen: an index that is sometimes outside, a division that is sometimes by zero.
5. The program prints a value after each few statements, and at its end a sum over every variable.
**Tests:** 500 seeds: each program compiles without a diagnostic, ends within 10 seconds, and prints the same when it runs twice; the same seed gives the same file.

### 29.7 Random programs: the rest of the language
**Goal:** the generator reaches what makes Varemara its own.
**Read:** SPEC §5 to §12.
**Files:** `cmd/varesmith/{memory.go,errors.go,generic.go,iface.go}` and tests.
**Tasks:** floats (every value printed by its bits, so that the two backends cannot differ in how they print), strings, slices and slice expressions, dynamic arrays, maps (their order is defined, P16), pointers to variables that live, methods, interfaces and type switches, closures, generic functions and types, `defer`, `cant` with `fail` and `try` and the route of the error printed, `new`, `make` and `free` in pairs that the generator keeps track of, an arena, vectors. And what M53 and M37 to M40 added (rule 9 of this part): embedded fields and methods that are promoted through them, `min`, `max` and `clear`, complex numbers (printed by the bits of their two parts), a package with `init` functions, a method without `cant` behind an interface whose method has it, and a nil map that is a parameter among the panics that may happen. A flag for each kind turns it off, so that a difference can be narrowed.
**Tests:** as in step 29.6, with 500 seeds of each kind alone and 500 of all together; the tests of the generated programs run under the tracking allocator and leak nothing.

### 29.8 The comparison, the corpus and the script
**Goal:** the random programs run every way, in the tests and for hours.
**Read:** SPEC §22.7; `internal/testutil/runprog.go`.
**Files:** `internal/e2e/smith_test.go`, `testdata/smith/0001.vare` to `0200.vare`, `scripts/smith.sh`, `scripts/README.md`.
**Tasks:**
1. The eleven ways, by the names of the variants of a test program: `native`; `gcc`, `gcc-release`, `gcc-sanitize`, `clang`, `clang-release`, `clang-sanitize`; `gcc-no-simd` (no variant of the test programs: the test builds it with `-backend c -no-simd`); `gcc-strict`; `native-checked` and `gcc-checked`. The first way is the reference; another way differs when its standard output, its exit code or the first line of its standard error output differs.
2. `testdata/smith/`: 200 programs of the seeds 1 to 200 at their default size, as files, so that a change of the generator does not change them. `TestSmith` copies each into a temporary directory as `main.vare` and runs it every way; it skips, with the number of the entry, a program that an open entry of `KNOWN-ISSUES.md` names in its `Test:` line.
3. `scripts/smith.sh -minutes N [-from SEED]`, with the compiler that the variable `VAREMARA` names (built from the tree without it): new seeds until the time is over, in parallel, each program under `timeout -k`. A program with a difference is kept in a directory with the outputs of the ways that differ. The last line is the one of §22.7.
4. A difference that the corpus or a run of 60 minutes finds is fixed in this step when it is one of the compiler, with the reduced program (by hand until step 29.9) as a test program under `testdata/run`. One that is not fixed is an entry of `docs/qualification/KNOWN-ISSUES.md` (a heading `### KI-<number>: <title>`, then the lines `State: open` or `State: fixed in <version>`, and `Test: <directory of the test program>` when there is one) and of `docs/QUESTIONS.md`.
**Tests:** `TestSmith`; the script with a small time, and with a compiler that a test made wrong on purpose (a wrapper that changes the output of one way) to see that a difference is reported and kept.

### 29.9 The reducer
**Goal:** a program with a difference becomes a small one.
**Read:** SPEC §22.7; "Simplifying and isolating failure-inducing input" (Zeller, Hildebrandt, 2002) for the method; name it in `NOTICE`.
**Files:** `cmd/varereduce/{main.go,reduce.go}` and tests, `NOTICE`.
**Tasks:**
1. `varereduce -keep '<command>' file.vare`: the command is run by `sh -c` with the path of a file behind it as its last argument, and ends with 0 while the program in that file still shows what is looked for. `scripts/smith-differs.sh <way A> <way B> <file>` is the command for a difference of two ways, named as in step 29.8.
2. Find the places by the syntax tree (`internal/parser`) and change the text: the compiler has no printer of a tree in Go, so a step cuts the text between the first and the last position of a node, or puts the text of a part or a constant in its place. Take out functions, then statements, then replace an expression by one of its parts or by a constant, and keep a step when the program still compiles and the command still says yes. End when no step is kept.
3. Print the text that is left, without the lines that became empty.
**Tests:** table-driven with commands that say yes while the text has a certain call or number: the result has it and no statement that can go; a program that the command never accepts; a command that fails.

### 29.10 Mutants: the tool
**Goal:** a tool that changes the Go code of a package one place at a time and says which changes no test notices.
**Read:** SPEC §22.7.
**Files:** `cmd/mutants/{main.go,mutate.go,run.go,programs.txt}` and tests, `cmd/mutants/testdata/`, `scripts/mutants.sh`, `docs/qualification/MUTATION.md`, `scripts/README.md`.
**Tasks:**
1. The mutants of a package, from its syntax tree (`go/ast`, of the standard library): a comparison by its opposite and by its neighbour (`<` by `<=`), `+` by `-` and the like, `&&` by `||`, a number by the one above and below it, a condition by `true` and by `false`, a statement taken out when the file still compiles, a `return` of a zero value. Each has a number that stays the same while the file does.
2. A mutant runs in a copy of the module in a temporary directory: build, then the command of tests under a time limit. It is killed when a test fails, alive when everything passes, and "too slow" counts as killed with a note. A change that does not build is no mutant: it is not counted, neither as killed nor as alive.
3. The command of tests is given with `-test '<command>'` and run by `sh -c` in the copy. `scripts/mutants.sh` makes it: for a backend it is the package's own tests, the end-to-end tests of the thirty test programs that `cmd/mutants/programs.txt` lists, and from M30 on `varecheck` over that list.
4. `scripts/mutants.sh <package> [-sample N]`: the lines of §22.7, the alive ones into a file, the exit code by the floor of `docs/qualification/MUTATION.md`. `-sample N` takes every N-th mutant, for a short run. This step begins `MUTATION.md` with two tables that the script reads: the floors (package, floor) and the mutants taken out of the count (file, number of the mutant in that file, reason); the number of the second is the "by review" of §22.7.
**Tests:** over a small package under `testdata` whose tests miss two known changes: the tool finds exactly those; the numbering; a mutant that does not compile is not counted.

### 29.11 The mutants of the backends, and the end of the milestone
**Goal:** nine of ten mutants of each backend package are caught.
**Read:** SPEC §22.7, P47; rule 5 and rule 7 of this part.
**Files:** tests in `internal/native`, `internal/asm`, `internal/obj`, `internal/cgen`; `docs/qualification/MUTATION.md`; `docs/RELEASES.md`; `cmd/varemara/{run,run_test}.go`.
**Tasks:**
1. Run `scripts/mutants.sh` for the four packages: `internal/native` with the packages under it as one, `internal/asm`, `internal/obj` and `internal/cgen`. Read the alive ones: each is a missing test (write it), or a change that no program can show (give the reason in `MUTATION.md`, in a sentence that a person can check).
2. `MUTATION.md`: for each package the commit, the date, the numbers and the floor, which `scripts/mutants.sh -record` writes, and the list of mutants taken out of the count with their reasons, which is the part that a person writes.
3. A full run takes hours: run it in the background (rule 5), and write tests while it runs.
4. `docs/RELEASES.md`; version `0.11.2`; tags; publish.
**Tests:** the new tests; `scripts/mutants.sh -sample 50` for each package ends with 0.

## M30: Translation validation

### 30.1 The validator reads the lowered form
**Goal:** `check/` exists, alone, and reads every program.
**Read:** SPEC §22.5; `docs/qualification/LOWERED.md`. Do not read `internal/lower/read.go`: the reader is written from the document.
**Files:** `check/lowered/{read.go,program.go}`, `cmd/varecheck/main.go`, `check/imports_test.go`, tests.
**Tasks:**
1. A reader of the format into the validator's own types, and a writer that gives the same bytes back.
2. `varecheck -lowered file` reads a file and prints one line: `212 functions, 38 tables of data, 1 entry`. `varecheck -version` prints `varecheck <version>`. The exit code is 0 for a file that was read, and 2 for a file that cannot be read or a wrong command line (1 is kept for "not shown").
3. `imports_test.go`: every package under `check/` and `cmd/varecheck` imports only the standard library, `github.com/rm4n0s/errors` and packages under `check/`; no package outside `check/` and `cmd/varecheck` imports one under `check/`. The test reads the `_test.go` files too: a test under `check/` gets what the compiler writes by running the compiler as a program (built once for the package), or from files under `testdata`, never by importing it.
4. Where the document does not say enough to read a file, change the document (and with it the compiler's writer), not the reader's way of guessing.
**Tests:** the file of every test program is read and written back the same; the import test; a file with each kind of damage, with the error tags and their routes.

### 30.2 The validator reads executables and instructions
**Goal:** every byte of code that the checked mode writes is decoded by the validator's own decoder.
**Read:** SPEC §22.5; `docs/qualification/SHAPES-native.md`; the Intel manual, volume 2, for the encodings. Do not read `internal/native/amd64` or `internal/asm`.
**Files:** `check/elf/elf.go`, `check/x86/{decode.go,inst.go}`, tests.
**Tasks:**
1. Executables and object files through `debug/elf` of the standard library: the sections, the symbols with their sizes, the relocations.
2. A decoder for the instructions of the shapes document and no others: an instruction that is not in the document is the result "not in the model", with its address.
3. A function's bytes decode from its first to its last byte with nothing left over. The functions of assembly files are not decoded: the lowered file lists them, and they are "taken as written" (§22.5).
**Tests:** every function of every test program, built with `-checked`, decodes; the instruction and the operands of each decoded instruction equal what `objdump -d -M intel` prints for it, after a function of the test took out of both texts what is only a way of writing (the words for sizes, spaces, how a number is written); skipped with a message without `objdump`; bytes that are no instruction of the model.

### 30.3 The model of the instructions, tested against the processor
**Goal:** the validator knows what each instruction does, and that knowledge is tested against a real processor.
**Read:** the Intel manual, volume 2, for what each instruction does to registers, flags and memory.
**Files:** `check/x86/{model.go,term.go}`, `check/x86/model_test.go`, `docs/qualification/VALIDATION.md` (first part).
**Tasks:**
1. A term is a constant, a value that a block started with (a register, a place in the frame, memory at a term), or an operation on terms. The model of an instruction says which terms the registers, the flags and the memory hold after it. A flag that the manual leaves undefined after an instruction holds the term `undefined`: the test does not compare it, and code that reads it is "not shown".
2. Operations on floats are terms too (`fadd64(a, b)`): the validator compares which operation is done on which values, and leaves the meaning of the operation to the processor.
3. `model_test.go`: for each instruction of the model, a small program that runs the instruction on the limits of its operands and on random values and prints registers and flags; the same values through the model, with the terms worked out as numbers; the two must agree. For the test an operation on floats is worked out with Go's `float64` and `float32` and compared bit for bit; where the result is no number (NaN), only that both are is compared. The small programs are assembled by `as` and linked by `ld`.
4. `VALIDATION.md` says what the model covers and what it trusts.
**Tests:** `model_test.go`, skipped with a message without `as` and `ld` or on another processor than x86-64: the entry in `docs/IMPLEMENTED.md` then says that the model was not tested against a processor on this machine.

### 30.4 Straight code: values, memory and calls
**Goal:** the validator shows a function without jumps equal to its lowered form.
**Read:** SPEC §16.4, §21, §22.5; `SHAPES-native.md`.
**Files:** `check/native/{frame.go,block.go,compare.go}`, `check/faults/faults.go`, `cmd/varecheck`, `docs/qualification/LOWERED.md`, tests.
**Tasks:**
1. The frame: from the lowered function and the shapes document, where each variable must lie. Check items 1 and 3 of §22.5.
2. Run the instructions of a block through the model, and the operations of the lowered block through the validator's own reading of what each operation means. That reading is written from `LOWERED.md`, which gets a section "What each operation does" in this step where step 29.1 left it out: a sentence and the term for each operation. Compare, in order: every write to the place of a variable, every read and write of other memory, every call with its arguments, and the result.
3. Two terms are equal when they are the same after the steps that `VALIDATION.md` lists (a value moved through a register is the value; an address of a variable is its place in the frame). Add a step only with a sentence there that says why it is right.
4. The verdict of a function: `shown`, or `not shown` with the block, the address and what differs.
**Tests:** functions of integers, pointers, structs, strings, slices and calls, from small programs in Varemara under `check/native/testdata`, which the test builds by running the compiler with `-checked -keep`: each is shown; and for each, wrong code (two operands swapped, a store to the neighbour's place, an argument left out, a wrong size of a load) is not shown, with the right reason. The wrong code is made by changing bytes of what the compiler wrote: the package `check/faults`, which only tests import, finds an instruction with the validator's own decoder and writes other bytes in its place (another register is another value in the byte that names the operands). No encoder of the compiler is used.

### 30.5 Jumps, checks, floats and the rest
**Goal:** every function of every test program is shown; the only ones that are not are functions of assembly files, which are listed as taken as written.
**Read:** SPEC §7.1, §11.5, §22.5.
**Files:** `check/native/{flow.go,ops.go}`, tests, `docs/qualification/VALIDATION.md`.
**Tasks:**
1. Blocks and jumps: the jumps of the machine code lead to the blocks that the jumps of the lowered form lead to, on the same conditions; the code of a failed check behind the function belongs to its check.
2. The remaining operations: conversions with the rules of §7.1, shifts, divisions with their checks, floats, the copy of a context, the frame of a route, `defer`, atomic operations, the functions of the list of step 29.2.
3. Run `varecheck` over every test program in the variant `native-checked`. A function that is not shown is a missing piece of the validator (write it), a shape that the document lacks (add it to the document, with its test of step 29.2), or a mistake of the backend (fix it, with a test program).
4. `VALIDATION.md`: the list of what is shown, in the words of §22.5, and the list of functions of the test programs that are not, which should be empty but for assembly.
**Tests:** every test program; the wrong code of step 30.4 for jumps and conditions (a condition turned round, a jump to the neighbour's block).

### 30.6 Data and the whole file
**Goal:** items 4 and 5 of §22.5.
**Read:** SPEC §21, §13.1, §16.4.
**Files:** `check/native/{data.go,link.go}`, `docs/SPEC.md` (§22.5), tests.
**Tasks:**
1. Every table of the lowered form (constants, strings, the start values of variables, the descriptions of types, of functions and of tags) against the bytes of the file, under the layouts of §21, written anew from §21 and not from the compiler.
2. Every relocation and every address in code and data leads to the symbol that the lowered form names; the entry; the segments and what may be done with each; nothing in the file that the lowered form does not account for, but the assembly files, which are listed.
3. Object files and the executables of a freestanding program (`-entry`, `-base`, the `.boot` sections). A native program with C files (step 16.2) is linked by the C compiler: the validator then reads the object file that the native backend wrote, before the link, and what the link does is not shown. Add that sentence to "What is not shown" of SPEC §22.5.
**Tests:** every test program and `examples/kernel`; files with one changed byte in a table, one changed address, a segment of code that can be written to: each is reported.

### 30.7 The C side
**Goal:** items 6 and 7 of §22.5.
**Read:** SPEC §22.5, §22.11; `docs/qualification/SHAPES-c.md`. Do not read `internal/cgen`.
**Files:** `check/c/{lex.go,parse.go,compare.go}`, `cmd/varecheck`, tests.
**Tasks:**
1. A parser for the grammar of the shapes document. Anything else in the file is "not in the subset", with its line.
2. The start of the file is the text of the document.
3. Function by function: the C statements against the operations of the lowered function, with terms as for the native side. The meaning of a C operation is the one that C11 defines, with `-fno-strict-aliasing`, which `VALIDATION.md` names as trusted; an operation that C11 leaves undefined or open for some values is "not shown" unless the shapes document has it behind a helper function of the fixed text.
4. `varecheck -lowered file -c program.c`.
**Tests:** every test program in the variant `gcc-checked` (the C is the same for clang); hand-made wrong C as in step 30.4; C outside the subset.

### 30.8 `-checked` runs the validator
**Goal:** the mode does what SPEC §22.4 says.
**Read:** SPEC §22.4.
**Files:** `internal/build/checked.go`, `cmd/varemara`, tests, `docs/GUIDE.md`.
**Tasks:**
1. A build with `-checked` starts `varecheck`, the program that lies beside the compiler or the one that `-validator <file>` names. It is a process of its own: `varecheck -json -lowered <file> -native <executable or object file>`, or `-c <file>` for the C. The file of `-native` is the executable when the compiler wrote it alone, and the object file of the native backend when a C compiler links the program (step 30.6); the C and assembly files of the program are in `taken`, and with `-v` such a build has the line `linked by <the C compiler>: not checked`. What else the validator must know of the build (the target, `-entry`, `-base`) stands in the head of the lowered file; add to `LOWERED.md` what is missing. Its exit code is 0 for shown, 1 for not shown, and anything else is a validator that failed. With `-json` its last line is one object of JSON, with the fields `version`, `functions`, `functionsShown`, `tables`, `tablesShown`, `entries` and `taken` (the list of files taken as written); the lines before it are its messages. Before the build the compiler asks `varecheck -version` and compares. The validator has its version as a constant of its own, in `cmd/varecheck/version.go`, since it imports nothing of the compiler; a Go test of `cmd/varemara` reads both constants from the two files and fails when they differ, so every later step that sets the version sets both.
2. Not shown: the messages of the validator, then `varemara: the build is not checked; no file was written`, the exit code 1, and no output file.
3. With `-v`, the lines of §22.4. The line of step 29.1 is gone.
4. A validator that is missing, that is of another version than the compiler, or that crashes is an error of the build, with its tags and routes, and no output file.
5. A section on the checked mode in `docs/GUIDE.md`, with the words of §22.5 on what is not shown.
**Tests:** every test program in the three checked variants; a build with a validator that says no (a small program of the test) leaves no file; the missing and the wrong validator.

### 30.9 The validator tested with wrong code, release 0.12
**Goal:** it is known how much wrong code the validator reports.
**Read:** SPEC §22.5 (the last item of "not shown"), §22.7.
**Files:** `check/faults_test.go`, `scripts/check-faults.sh`, `docs/qualification/{VALIDATION.md,MUTATION.md}`, `docs/RELEASES.md`, `cmd/varemara/{run,run_test}.go`.
**Tasks:**
1. Changed outputs: for the test programs of `cmd/mutants/programs.txt` (step 29.10), every instruction of every function is changed in turn, with the package `check/faults` of step 30.4 (another register, another size, the opposite condition, a neighbouring place in the frame, the instruction taken out), and the validator runs on the result. One that it does not report is looked at: either the change makes no difference that a program could show (the reason goes into `VALIDATION.md`), or the validator has a hole to close.
2. Changed backends: `scripts/mutants.sh` for `internal/native` and `internal/cgen` with `varecheck` over the fixed list as the only test; the script gets the flag `-test '<command>'` for it, which takes the place of the command that it makes itself. `VALIDATION.md` has the share of mutants that the validator alone reports. That number has no floor: it is measured and written down.
3. The mutants of `check/` itself, with the floor of P47.
4. `VALIDATION.md` is complete: shown, not shown, trusted, and the numbers of this step with their commit and date. `docs/RELEASES.md`; version `0.12.0`; tags; publish.
**Tests:** `faults_test.go` over a small list in the tests, the script for the full one (rule 5).

## M31: The safety profile

### 31.1 The profile, and no recursion
**Goal:** `-profile safety` exists and finds every cycle of calls.
**Read:** SPEC §22.8 (SP-2); `internal/routes` for the call graph that is there.
**Files:** `internal/profile/{profile.go,calls.go}` and tests, `internal/mod`, `internal/build`, `cmd/varemara`, `testdata/errors/31.1-*`.
**Tasks:**
1. `profile safety` in `vare.mod` and `-profile safety`. The line is read already: `internal/mod/modfile.go` and its port `std/vare/mod` keep it since step 44.1, and nothing acted on it. A name other than `safety` is a diagnostic with its line. The rules are checked for the whole program, on the functions that the program reaches. The lowering works that list out (§16.5), so the profile runs on the lowered program, where every copy of a generic function is a function of its own. It builds its own graph of calls: the one of `internal/routes` leaves out the packages with `//vare:nostep`, which count here. Until step 31.8 a diagnostic of the profile is printed only for a package of the program's own module, so that the tests of steps 31.1 to 31.7 do not wait for the library; the call graph has every function from the start.
2. The call graph of the profile: a call by name; a call of a function value as a call of every reached function of that type whose value is taken somewhere; a call of a method of an interface as a call of that method of every type that has the methods of the interface and that the program converts to an interface somewhere; a deferred call as a call; a function literal as called by the function that it is written in, and wherever a value of its type is called.
3. SP-2: one diagnostic for each group of functions that can all reach each other (a strongly connected component of the graph, and a function that calls itself): at the first function of the group in the order of the source, with the shortest cycle through that function as a route.
4. The form of every diagnostic of the profile: `profile safety (SP-n): ...`.
**Tests:** a function that calls itself; a cycle of three; a cycle through a function value, through an interface and through a `defer`; a function value of a type that no cycle goes through; a program without the profile has none of the diagnostics.

### 31.2 Memory and threads only at the start
**Goal:** SP-1 and SP-4.
**Read:** SPEC §22.8, §11.4, §16.6.
**Files:** `internal/types/directive.go` and its port in `std/vare/types` (rule 10 of this part), `internal/profile/startup.go`, `std/runtime` (the heap and the pages of every layer: `memory_hosted.vare`, `heap_linux.vare`, `os_libc.vare`, `mem_freestanding.vare`, and `thread_hosted.vare` for the block of a thread), `std/mem`, `docs/SPEC.md` (§22.8), tests, `testdata/run/31.2-*`, `testdata/errors/31.2-*`.
**Tasks:**
1. `//vare:startup` on a function. With the profile: `mem.Heap`, `mem.Pages` and `thread.Start` are named only in such a function; such a function is called only in the start of `main`, by another start function, or is exported (`//vare:export`, §13.2). An `init` function (step 37.2, SPEC §24.2) is a start function without the directive: it runs before `main`, so it may name the three, and the seal of task 3 comes after every `init`. Move that sentence of §24.2 into §22.8.
2. The start of `main` is the run of its first statements that are each one of: a call of a start function; a declaration or an assignment whose value is such a call (`arena := setup()`); an assignment to `context.allocator` or to `context.temp`. It ends before the first other statement. Write that definition into SPEC §22.8.
3. The seal: with the profile the compiler writes a call of `runtime.SealStart()` behind the start of `main`. From then on every request to the heap of the runtime and every request for pages is the panic of §22.8, in every layer and also where the layer could have served it from memory that it holds: so the moment of the panic is the same with the C library, with Linux's calls and freestanding. Giving memory back is allowed. A freestanding program has no `main`: its entry function calls its start functions and then `runtime.SealStart()` itself, in the source, and a freestanding program with the profile and without that call is the diagnostic `profile safety (SP-1): no call of runtime.SealStart`.
4. An assignment to `context.allocator` in a start function ends when that function returns (§11.1), so it is `main` that gives the program its allocator. A `main` whose start has no assignment to `context.allocator` gets the diagnostic `profile safety (SP-1): main leaves the heap as context.allocator after the start`. A value that is the heap behind another name is not found by the compiler: the first request after the seal panics.
5. The functions of the library that take the heap by themselves run before the seal and are start functions. `context.temp` takes its first block at its first use today (§16.6): with the profile `runtime.rt0` takes it before `main`, and a block that it needs after the seal is the same panic. A thread takes the first block of its own `context.temp` when it starts; with the profile `thread.Start` takes it, before the thread runs.
**Tests:** a program that makes an arena over the heap at the start and works in it; one that names `mem.Heap` later (diagnostic); one whose arena grows after the start (the panic, with both backends); a thread started late; a `main` without an assignment to `context.allocator`; an `init` that makes an arena over the heap, and a function that `init` calls and that names `mem.Heap` without the directive (a diagnostic); a freestanding program with and without the call of `SealStart`.

### 31.3 The other rules that the compiler checks
**Goal:** SP-5 to SP-8, SP-10 and SP-11.
**Read:** SPEC §22.8, §11.5, §24.6, §25.7; step 44.1 (the modules of a build).
**Files:** `internal/profile/{rules.go,unsafe.go}`, `internal/lower` (the nil check), `internal/native`, `internal/cgen`, `check/native`, `check/c`, `docs/qualification/{LOWERED.md,SHAPES-native.md,SHAPES-c.md}`, `internal/mod` and `internal/build` (the line `unsafe` of `vare.mod`, and the modules of a build), tests, `testdata/run/31.3-*`, `testdata/errors/31.3-*`.
**Tasks:**
1. SP-5: `-no-bounds-check` with the profile is refused. SP-6: a result of a cant function assigned to `_`. SP-7: the line `unsafe <import path> ...` of `vare.mod`, which step 44.1 reads and keeps, and the diagnostic at an import of `unsafe` in a package that is not named; the packages of the library that import it are a list in the compiler (`internal/profile/unsafe.go`), and this step adds a column `unsafe` to the table of `std/README.md`, which a test compares with that list. The rule holds for the modules that the program needs too (step 44.4 had this task): a package of another module that imports `unsafe` must be named in the line of the program's own `vare.mod`, and the line of the other module's `vare.mod` does not count. SP-8: a decision of more than six conditions. SP-11 (step 40.6 had this task): a call of `reflect.Value.Call` that the program reaches is the diagnostic `profile safety (SP-11): call through reflect: the compiler cannot know what is called`, at the call.
2. SP-10: with the profile the lowering puts a check in front of every place where a pointer is followed, written out or not: `*p` (read or assigned), `p.f`, `&p.f`, `p[i]` and `p[a:b]` for a pointer to an array, a `range` over such a pointer that reads elements, and the call of a method with a value receiver through a pointer. The only place without a check is one whose pointer is written right there as `&x` (`(&x).f`, and the call of a method with a pointer receiver on a variable, where the compiler takes the address itself). The call of a method with a pointer receiver checks nothing by itself: the uses inside the method are checked. The panic is `nil pointer`, with the route. The check is a new operation of the lowered form: add it to `LOWERED.md`, give it a shape in both shapes documents with its test (steps 29.2 and 29.3), and teach it to the validator (`check/native`, `check/c`), so that a program with the profile is shown in the checked mode.
**Tests:** a diagnostic test for each rule, SP-7 also with a program of two modules in a temporary directory of modules; a program that reads through a nil pointer in each of the ways, with both backends; a program without the profile has no such check (its code is as before); a program with the profile in the three checked variants.

### 31.4 The panic handler
**Goal:** SPEC §22.10, with both backends, hosted and freestanding.
**Read:** SPEC §22.10, §7, §13.1, §16.6; `std/runtime/panic.vare`.
**Files:** `internal/types/directive.go` and its port in `std/vare/types`, `internal/profile/handler.go`, `std/runtime/{panic.vare,panic_hosted.vare,panic_freestanding.vare}`, `std/runtime/os_freestanding.vare`, `internal/build/freestanding.go`, `internal/lower`, `examples/kernel`, `docs/SPEC.md` (§13.1, §22.10), `docs/GUIDE.md` and `docs/AI_GUIDE.md` (where they name `vr_os_panic`), tests, `testdata/run/31.4-*`, `testdata/errors/31.4-*`.
**Tasks:**
1. `//vare:panic` and `//vare:noreturn`, and the three checks of §22.10: one handler, it never returns, it allocates nothing (by the call graph of step 31.1).
2. `runtime.Panic` with `Kind`, `Message`, `File`, `Line`, and the numbers of a check (`A`, `B`, `C`: the index and the length, as `panicCheck` carries them today), from which `Text` writes the lines that the programs print today (`index out of range [5] with length 3`). `Kind` is of the type `runtime.PanicKind`, with a constant for each check of §11.5, for `panic`, for no memory and for the nil pointer of step 31.3: name them (`PanicIndex`, `PanicDivide`, `PanicCall` and so on) and write the list into SPEC §22.10. The methods are `Text(buf []byte) int` and `Route(buf []byte) int`, which write into the buffer and nothing else. The record is a variable of the runtime.
3. A panic with a handler: a flag that is set by an atomic operation says that a panic is running; `context.allocator` and `context.temp` become an allocator that gives nothing (a new one of the runtime, whose every request fails as that of an allocator without memory does); the handler is called. A second panic does what item 1 of §22.10 says.
4. The program must have a handler with the profile and for a freestanding target: `a freestanding program needs a function with //vare:panic`. A hosted program without one, with or without `-checked`, has the handler of the runtime (`panic_hosted.vare`), which does what §7 says with what `Text` and `Route` write; so no test program changes. `vr_os_panic` leaves the layer (§13.1; change that section), and `examples/kernel` gets a handler that prints what `vr_os_panic` printed. A program that still has a function `vr_os_panic` gets nothing special: it is an exported function that nothing calls, and the diagnostic of the missing handler says what to write.
5. `docs/RELEASES.md` gets the line for programs of 0.2 that have a `vr_os_panic`.
**Tests:** each kind of panic reaches the handler with its kind, message and line, with both backends; a handler that returns, that allocates, that calls a function which allocates, two handlers, none where one is needed (diagnostics); a panic in the handler ends as §22.10 says; two threads that panic together, under the thread sanitizer; the kernel in the emulator.

### 31.5 The stack of a program, natively
**Goal:** `varemara stack` and `-stack-limit`.
**Read:** SPEC §22.9, §16.4.
**Files:** `internal/native/frames.go`, `internal/profile/stack.go`, `cmd/varemara/stack.go`, `internal/types/directive.go` and its port in `std/vare/types` (the directive `//vare:stack`), `std/runtime` (the `//vare:stack` of its assembly functions, `call_amd64.s` of step 40.5 among them), tests, `testdata/run/31.5-*`.
**Tasks:**
1. The native backend gives the size of every frame, with the return address and the alignment at calls. `//vare:stack <bytes>` on functions without a body; with the profile one that is called and has none is the diagnostic `profile safety (SP-3): <function> has no body and no //vare:stack`. Without the profile `varemara stack` works too, and such a function gives `no limit`, with its name.
2. The most stack of each entry: the longest path in the call graph of step 31.1, with the path of a panic to the handler (the program's, or the runtime's in a hosted program without one) below every operation that can panic. A cycle gives `no limit`. The entries are `main`, every exported function, and every function whose value can be given to `thread.Start` (found as the function values of step 31.1 are).
3. The report of §22.9, and `-stack-limit`.
4. The numbers of the runtime's own assembly functions are measured (task of the tests) and written down.
**Tests:** a program with a known deepest path; for a list of test programs, the stack is filled with a pattern before `main`, the program runs, and the deepest byte that changed is not below what `varemara stack` said (with the variable `VAREMARA_TEST_STACK=<bytes>` of the environment, `runtime.rt0` writes the pattern over that many bytes below itself, and the program prints at its end how many of them changed; the variable goes into the list of SPEC §16.1 as one for the tests of the compiler); a limit that is too small fails the build; `no limit` for recursion.

### 31.6 The stack through C
**Goal:** the same report for a build through C.
**Read:** SPEC §22.9; the documentation of `-fstack-usage` of gcc and of clang.
**Files:** `internal/build/stackusage.go`, `internal/profile/stack.go`, tests.
**Tasks:**
1. Build with `-fstack-usage`, read the file that the C compiler writes, and take each function's number as its frame. A function that the file calls `dynamic` has no limit; one that is missing was put into its callers and counts as 0.
2. The report names the C compiler, its version and its flags, and says "as the C compiler reports them".
3. A C compiler without the flag: `varemara stack` says that it cannot tell, with the name of the compiler.
**Tests:** the programs of step 31.5 through gcc and clang, plain and with the optimizer: the stack that is used is not more than the report says.

### 31.7 The file for timing tools
**Goal:** `-flow`.
**Read:** SPEC §22.9.
**Files:** `internal/build/flow.go`, `internal/native` (the addresses of loops and calls), `docs/qualification/FLOW.md`, tests.
**Tasks:**
1. `FLOW.md`: the JSON of §22.9, field by field, with a version.
2. The native backend records the address of every call and of the start and the jumps back of every loop; the lowering knows the limit of a loop where the source has one, by the three forms of §22.9 and no cleverer reasoning.
3. Through C the file has no addresses.
4. The first lines of `FLOW.md` say that the file has no time in it and promises none.
**Tests:** a program with each kind of loop and call: the limits; every address of the file is, in `objdump -d` of the executable, the instruction that the file says (skipped with a message without `objdump`); the same file from two builds.

### 31.8 The runtime and the library in the profile
**Goal:** it is known which packages a program with the profile can use.
**Read:** SPEC §22.8; `std/README.md`.
**Files:** `std/runtime`, `std/mem`, `std/README.md`, `internal/e2e/profile_test.go`, `scripts/profile-std.sh`.
**Tasks:**
1. `scripts/profile-std.sh` builds a program that imports one package, for each package of `std`, with the profile, and writes into a new column "safety profile" of the table of `std/README.md`: `yes`, or the first rule that it breaks and where (`SP-2 sort.vare:214`). From this step on the diagnostics of the profile are printed for the packages of the library too (step 31.1), with the file as `std:<path>`.
2. `runtime`, `mem`, `unsafe`, `sync/atomic`, `math/bits`, `cmp` and `unicode/utf8` have to pass: change the runtime where it breaks a rule (a recursion becomes a loop, the heap is taken at the start).
3. A package that was ported from Go and breaks a rule (the recursion of a sort, the heap in `fmt`, the thread that `os/signal` starts at the first `Notify`, every call of `reflect` in `text/template` and `encoding/xml`) is not rewritten in this step: it is listed. Write the question to `docs/QUESTIONS.md` with the list.
**Tests:** `profile_test.go`: the column of the table is what the script finds; a program with the profile that uses the packages of task 2, hosted and freestanding, with both backends.

### 31.9 MC/DC of the runtime
**Goal:** every decision of the runtime is covered or listed.
**Read:** SPEC §22.3, §22.8.
**Files:** `scripts/coverage-runtime.sh`, `docs/qualification/uncovered.tsv`, `std/runtime/*_test.vare`, `testdata/run/31.9-*`.
**Tasks:**
1. The script builds every test program and the tests of the library with `-covermode mcdc -coverpkg runtime` (step 27.8), once with each backend and each layer to the system (the C library's, Linux's, and the freestanding one through `examples/kernel`), adds the profiles of the package `runtime` up, and prints what is not covered.
2. For each: a test that reaches it, or a line in `uncovered.tsv` (file, line, decision or condition, reason). Reasons are such as "only when the system has no memory, which no test can make it do"; "not reached yet" is no reason.
3. The script fails for something that is not covered and not listed, and for something that is listed and covered. The counts of both backends are the same, or the difference is a mistake to fix.
**Tests:** the script ends with 0; the entry in `docs/IMPLEMENTED.md` has the three shares and the number of lines of `uncovered.tsv`.

### 31.10 An example, the guides, the end of the milestone
**Goal:** somebody can see the profile at work.
**Read:** SPEC §22.8 to §22.10; `examples/kernel` for how a freestanding example is built and started.
**Files:** `examples/safety/` (a small controller for `-target freestanding/amd64`: it reads numbers, filters them and sets an output, with the profile, a panic handler, an arena that is made at the start, and its tests), `examples/README.md`, `docs/GUIDE.md`, `docs/AI_GUIDE.md`, `docs/RELEASES.md`, `cmd/varemara/{run,run_test}.go`.
**Tasks:** the example builds with `-checked -profile safety -flow` and `-stack-limit` with both backends (the limit is what `varemara stack` reports for that backend, rounded up to the next 1024; the README of the example has both numbers), and its tests run hosted; its entry function calls the start functions and `runtime.SealStart()` (step 31.2); a section on the profile in each guide, with the mistakes that are made first (a `fmt.Sprintf` after the start, a recursive walk, a handler that formats with `fmt`); `docs/claims_test.go` reads the new text; version `0.12.1`; tags; publish.
**Tests:** the example in the end-to-end tests; the guides' code through `docs/docs_test.go`.

## M32: The supply chain

### 32.1 The same program from the same source
**Goal:** a build depends on its inputs and on nothing else.
**Read:** SPEC §22.12, §16.2.
**Files:** `internal/e2e/repro_test.go`, `internal/build`, `internal/cgen`, the places that the test finds.
**Tasks:**
1. The test builds a list of programs (every example, the thirty test programs of `cmd/mutants/programs.txt`, and a program of two modules that the test makes in a temporary directory of modules, with its `vare.mod` and `vare.sum`: step 44.4 had this task) twice, with everything changed that is no input: another directory, another user's home and cache directory, another time zone and language, an environment with nothing but `PATH` and the variables of task 4 against the full one, one processor and many, an empty and a full cache. Natively: the executables are the same bytes, with debug information (step 43.1) and without. Through C: the C files are the same bytes. The executables of gcc and of clang are compared too; a difference there with the same C file is written into the entry of the step and does not fail the test (§22.12: as far as that C compiler repeats itself).
2. Fix what differs: a path that is not relative to the module, an order that comes from a map of Go, a time.
3. For C: `-ffile-prefix-map`, no macro of the date, and the C file always under the name `program.c`.
4. The variables of the environment that the compiler reads are a list in SPEC §16.1; add it, with the ones that the tools read (`VAREMARA`, `VAREMARA_STD`, `VAREMARA_RECORD`: steps 42.1 and 42.4).
**Tests:** `repro_test.go`; each cause that was found gets a line in the entry of `docs/IMPLEMENTED.md`.

### 32.2 The same compiler from the same commit, and what built it
**Goal:** `scripts/build.sh` and `varemara version -v`.
**Read:** SPEC §22.12; `go help build` on `-trimpath` and `-buildvcs`; `runtime/debug.ReadBuildInfo`.
**Files:** `scripts/build.sh`, `cmd/varemara/{version.go,version_test.go}`, `std/embed.go`, `scripts/README.md`.
**Tasks:**
1. `scripts/build.sh [-o file]`: `CGO_ENABLED=0 go build -trimpath -buildvcs=true -ldflags '-buildid= -X main.builtBy=scripts/build.sh'`. `builtBy` is a variable of `cmd/varemara` that nothing assigns.
2. `varemara version -v`: the commit and whether the tree had changes (from the build information), the Go toolchain and the settings of the build, the hash of the file that runs, and the hash of the library inside it: SHA-256 over, for each embedded file in the order of its path, the path, a zero byte, the length of the file in decimal digits, a zero byte, and the bytes of the file.
3. A compiler that was built without the script (`go run`, a plain `go build`: `builtBy` is empty) says `commit: unknown (not built by scripts/build.sh)`.
**Tests:** the script twice, in two directories, from a clean clone of the commit made by the test: the same bytes; the lines of `version -v`; the hash of the library changes when a file of it does.

### 32.3 The manifest of a build
**Goal:** `-manifest` and `varemara manifest check`.
**Read:** SPEC §22.12.
**Files:** `internal/build/manifest.go`, `cmd/varemara/manifest.go`, tests, `docs/qualification/README.md` (the format).
**Tasks:**
1. The loader already knows every file that a build read (the cache asks it, §16.2): the manifest has each with its hash, the files of the library as `std:<path>`, the `vare.mod`, assembly and C files, the flags as given (a path of a flag inside the module relative to it, one outside by its last part only), the target, the compiler as `version -v` says, each tool that ran (the C compiler: its path, what it says its version is, and the hash of its file), the outputs with their hashes, and with `-checked` the result of the validator. It has every module that the program needs, with its path, its version and its hash of `vare.sum` (step 44.1; step 44.4 had this task), and for a module of a `replace` or of `vendor` the directory in place of the version.
2. JSON with sorted keys, paths relative to the module, no time and no name of a user or a machine.
3. `varemara manifest check <file>`, run in the module of the program: build again with the flags of the manifest into a temporary directory and print a line for every hash that differs, `differs: input cmd/brake/log.vare`, `differs: compiler`, `differs: tool gcc`, `differs: output brake`, each with the two hashes. The exit code is 1 when a line was printed.
**Tests:** the manifest of a program as a golden file (with the hashes and the versions of the compiler and of the tools replaced by the word `HASH`), and that of a program with two modules; two builds, the same manifest; `check` after a changed source file, and with nothing changed; the error tags with their routes.

### 32.4 Releases: checksums, and the owner's signature
**Goal:** the scripts and the instructions. No key.
**Read:** SPEC §22.13, O31; rule 4 of this part; `man ssh-keygen` on `-Y sign` and `-Y verify`.
**Files:** `scripts/release.sh`, `scripts/release-sign.sh`, `scripts/release-verify.sh`, `docs/RELEASING.md`, `docs/release/README.md`.
**Tasks:**
1. `scripts/release.sh <version>`: check that the tag exists and the tree is clean, build the compiler and `varecheck` with `scripts/build.sh` for `linux/amd64`, `linux/arm64`, `darwin/arm64`, `darwin/amd64` and `windows/amd64` (Go builds each from any machine: `GOOS`, `GOARCH`), name the files `varemara-<version>-<os>-<cpu>` and `varecheck-<version>-<os>-<cpu>`, and write `SHA256SUMS`. The version is written without a `v` (`0.12.2`); the tag is `v0.12.2`. Build twice and stop when the two differ.
2. `scripts/release-sign.sh <public key file>`: `ssh-keygen -Y sign -f <public key file> -n varemara SHA256SUMS`, which asks the agent of the system for the signature. The script refuses a file that does not end in `.pub`, and reads nothing else. It is never run by a test or by an assistant.
3. `scripts/release-verify.sh <directory> [-signers <file>]`: the two commands of §22.13, over the `SHA256SUMS` and `SHA256SUMS.sig` of the directory, with `docs/release/allowed_signers` unless another file is named.
4. `docs/RELEASING.md`: what the owner does for a release, step by step, how to put the public key into `docs/release/allowed_signers`, and what a user does to check a download. Until the owner has put a key there, the file says that releases have checksums only.
**Tests:** `release.sh` in a clone that the test makes, with a tag of the test; `sha256sum -c`; `release-sign.sh` with a file that is no `.pub` is refused. No test makes a key, and the entry in `docs/IMPLEMENTED.md` says that signing and verifying a signature were not run.

### 32.5 Two toolchains
**Goal:** `scripts/ddc.sh`.
**Read:** SPEC §22.13; "Countering trusting trust through diverse double-compiling" (Wheeler, 2005) for the method and for what of it applies here; name it in `NOTICE` as the method.
**Files:** `scripts/ddc.sh`, `scripts/build.sh`, `internal/e2e/ddc_test.go`, `scripts/README.md`.
**Tasks:**
1. `scripts/ddc.sh <go A> <go B>`: build the compiler with each, and a third time with A and `-gcflags=all=-N -l`. This step gives `scripts/build.sh` the two variables for it: `GO`, the Go command, and `GCFLAGS`. Each compiler builds every test program natively and through C with `-keep`; compare the native executables and the C files of the three, byte for byte. The lines of §22.13.
2. The test runs the script when a second toolchain is there: the command that the variable `VAREMARA_GO2` names, or a `go1.*` in the path that is not the first. Otherwise it runs the comparison with the third build alone and says: `no second Go toolchain (set VAREMARA_GO2): only the build without Go's optimizer was compared`.
3. The comment at the top of the script says what the comparison shows and what it does not, in the words of §22.13.
**Tests:** the test of task 2; the script with a compiler that the test made different (a wrapper that changes one output) reports the difference.

### 32.6 The end of the milestone
**Goal:** the first release that is built by the release script.
**Read:** SPEC §22.12, §22.13.
**Files:** `docs/qualification/README.md`, `docs/GUIDE.md`, `docs/RELEASES.md`, `cmd/varemara/{run,run_test}.go`.
**Tasks:** `docs/qualification/README.md` has the commands of M32; `docs/GUIDE.md` has a section "What built this", with `version -v`, `-manifest` and how to check a release; `docs/RELEASES.md`; version `0.12.2`; tags; publish. The release is the first that is made with `scripts/release.sh`: its `SHA256SUMS` is attached by the owner, who signs it or not.
**Tests:** all tests; `scripts/ddc.sh` and `repro_test.go` once more over the whole list.

## M33: The evidence together

### 33.1 The compiler under bad conditions
**Goal:** whatever goes wrong around the compiler, it says so and leaves no output.
**Read:** SPEC §22.14.
**Files:** `internal/build/{output.go,output_test.go}`, `internal/e2e/anomaly_test.go`, the places that the test finds.
**Tasks:**
1. Every output (an executable, an object file, a C file of `-keep`, a profile, a manifest) is written under a temporary name in its directory and renamed when it is whole and, with `-checked`, checked.
2. The test makes each of these happen and looks at the message, the exit code and the directory: a source file that cannot be read; a source file that goes away between the moment when the compiler lists its directory and the moment when it reads the file; an output directory that cannot be written to; no room (a limit on the size of files, `ulimit -f`); too little memory (`ulimit -v`); a C compiler that is missing, that fails, that is killed, that writes nothing; a validator that is missing or killed; a cache with a damaged entry and one that cannot be written; the compiler stopped by a signal half way.
   For the cases that need a moment in the middle of a build, the compiler has a stop for tests: with the variable `VAREMARA_TEST_STOP=<phase>` (`listed`: the files of the packages are known and none is read; `lowered`; `written`: the output has its temporary name) it waits at that point until the file that `VAREMARA_TEST_GO` names is there. The test takes the file away, or sends the signal, and then makes the file of `VAREMARA_TEST_GO`. Both variables go into the list of SPEC §16.1 as "for the tests of the compiler".
3. In each case: a message that names what went wrong, an exit code that is not 0, and nothing new under the final name: a file that an earlier build left there stays as it was. No temporary file is left, also after `SIGINT` and `SIGTERM`, which the compiler catches to clean up. Two cases are weaker, and the test checks only the exit code and the final name: too little memory, where Go's runtime ends the compiler with its own message, and `SIGKILL`, after which nothing can clean up.
**Tests:** `anomaly_test.go`, table-driven, with both backends where the case applies. Every new error has its tag and its route test.

### 33.2 The known issues, and the manual
**Goal:** the two documents that a user of the compiler reads first.
**Read:** SPEC §22.14; `docs/IMPLEMENTED.md` and `docs/QUESTIONS.md` for every mistake of the compiler that was found.
**Files:** `docs/qualification/{KNOWN-ISSUES.md,SAFETY-MANUAL.md}`, `docs/known_issues_test.go`.
**Tasks:**
1. `KNOWN-ISSUES.md` (begun by step 29.8): every mistake of the compiler, the runtime or the library that made a program do something else than the spec says, from the logs: what it was, the versions that had it, how it shows, the test program that now finds it, or that it is open and how to keep away from it. From now on a step that fixes such a mistake adds its line (add that sentence to the Rules, "Finishing a step").
2. `SAFETY-MANUAL.md`: what the compiler is for and what not; the flags that the evidence is for (`-checked`, `-profile safety`, `-strict-c`, the targets); what each check shows and does not show, by pointing at §22 and the documents; what the user has to do (§22.14); how to make the evidence on their machine; how to report a mistake. It keeps to rule 1.
3. `known_issues_test.go` reads the entries in the format of step 29.8: every one has a `State:` line, and every one that is fixed has a `Test:` line that names a directory which exists.
**Tests:** that test; `docs/claims_test.go` over both documents.

### 33.3 One script for all of it
**Goal:** `scripts/evidence.sh`.
**Read:** SPEC §22.14; every script of M27 to M32.
**Files:** `scripts/evidence.sh`, `docs/qualification/README.md`, `.gitignore` (the directory `evidence/`).
**Tasks:**
1. The script has a table at its head, a line for each check: its name, its command, and its time limit (30 minutes where nothing else is needed); a Go test is named by its package and its function (`go test ./internal/e2e -run TestRepro`). It runs them in this order, each under `timeout -k`: the standard checks, `trace.sh`, `coverage.sh`, `coverage-std.sh`, `coverage-runtime.sh`, the tests of the encodings and of the rewrite rules, `smith.sh` (30 minutes unless told otherwise), `mutants.sh -sample 50` for the four packages of step 29.11 and for `check/` (the full run with `-full`, which also gives `smith.sh` 240 minutes), the checked variants of every test program, `check-faults.sh`, `strict-c.sh`, `profile-std.sh`, the tests of the stack and of the flow file, `repro_test.go`, `ddc.sh`, `anomaly_test.go`.
2. It writes `evidence/<version>-<commit>/`: what each check printed, a file with the version of every tool that was used and the hash of the compiler, and `SUMMARY.md` with a row for each check: passed, failed, or not done with the reason (a tool that is missing). A check is "not done" when its command ends with the exit code 77, or is a Go test whose every subtest was skipped; the reason is its last line. Change the scripts of M27 to M32 so that they end with 77 when a tool that they need is missing.
3. Its exit code is 0 only when nothing failed. "Not done" does not fail it and is the first thing that `SUMMARY.md` shows.
4. `docs/qualification/README.md`: the table of §22.1 with the script and the step of each document.
**Tests:** the script with `-quick` in the tests: every check over the programs of `cmd/mutants/programs.txt` only, one minute of `smith.sh`, `-sample 500`. The table at the head of the script has a second command for the checks that take a list or a time; a check without one (`trace.sh`, `coverage.sh`, `profile-std.sh`) runs as always. With the variable `EVIDENCE_TEST_FAIL=<name of a check>` that check ends with 1: the test uses it, and hides a tool from the path, and reads the summary for both.

### 33.4 Release 0.13
**Goal:** the evidence is made once on this machine, and the release says what it is and what it is not.
**Read:** SPEC §22.1, §22.14.
**Files:** `docs/IMPLEMENTED.md`, `docs/SPEC.md` (§19), `std/README.md`, `docs/RELEASES.md`, `cmd/varemara/{run,run_test}.go`.
**Tasks:** run `scripts/evidence.sh -full` on this machine and read `SUMMARY.md`; the entry in `docs/IMPLEMENTED.md` lists every check that passed with its numbers and every one that was not done, with the tool that is missing; SPEC §19 is updated with what is still open (the rules of `open.tsv`, the open entries of `KNOWN-ISSUES.md`, and the entries of `docs/QUESTIONS.md` that wait for the owner); the columns of `std/README.md` are those that the scripts of this commit write; `docs/RELEASES.md`, which says of 0.13 what it has (the evidence of SPEC §22, made by `scripts/evidence.sh`) and in the same paragraph what it is not (a qualified or certified compiler); version `0.13.0`; tags; publish. The next step is 34.1.
**Tests:** all tests; `scripts/evidence.sh -full` ends with 0, or the entry says which check failed and the release is not made; `docs/claims_test.go` over the release notes.

---

## M34 to M36, and M50 to M52: Other systems and processors

The owner asked for these milestones on 2026-12-12 (SPEC O33): Android, macOS and iOS. SPEC §23 says what a target is and how it is tested. These rules hold for every step of M34 to M36 and of M50 to M52, and rules 2 to 4 also for the targets of M46 to M49:

1. **Through C first.** A system has the whole library and passes every test through C before a step of the native backend for it starts (SPEC P50).
2. **Port from Go's files for the system.** For what differs on Android, macOS and iOS, read Go's `_android.go`, `_darwin.go`, `_ios.go` and `_bsd.go` files of the package under `reference/go/src`, and Go's `syscall` and `internal/syscall/unix` for which function of the system is called. Go has already found which calls each system allows. The differences go into the `PORT.md` of the package.
3. **A test that cannot run here is skipped with a message** that names what is missing (the NDK, a device in `adb devices`, a Mac, Xcode, a simulator), the step writes the install command to `docs/QUESTIONS.md`, and its entry in `docs/IMPLEMENTED.md` lists what was built and not run. A tool is installed by the agent only under the rule of M27 to M33 (no `sudo`, no licence, under the home directory). Never accept a licence or change a setting of a phone yourself.
4. **Nothing is signed by an assistant** (SPEC §23, O31): no signing identity, no provisioning profile, no keystore of Android. Where an app has to be signed to run on a phone, the step ends with the app built for the emulator or the simulator, and `docs/QUESTIONS.md` says what the owner does.
5. **Every existing test stays as it is.** A change of the layer for a new system changes no golden file of Linux.
6. **The Mac steps (M50 to M52) are worked on a Mac** with Apple's processor and Xcode. While these steps are pending, a session on another system stops before step 50.1 and reports the missing host. Later milestones can start after M52 is integrated.
7. **The tools and the front end in Varemara are there.** M42 to M45 stand before these milestones since 2026-12-12 (SPEC O41). A step that changes which files belong to a build changes `std/vare/load` with the loader, and a new directive is known to `std/vare/types` too (Conventions). What M40 to M43 built for x86-64 and for Linux alone gets its part for a new processor or system in the steps here that say so (35.3, 36.9).

## M34: Targets

### 34.1 Names of files for a system and a processor
**Goal:** the rule of SPEC §23.2, with nothing else changed.
**Read:** SPEC §4.1, §16.6, §23.1, §23.2; `internal/build` for how a file is chosen today.
**Files:** `internal/build/{target.go,files.go}` and tests, `std/vare/load` and its tests, `std/runtime` (renames), `docs/SPEC.md` (§4.1, and §16.6 where it names the files), `cmd/varemara/run.go`.
**Tasks:**
1. `build.Target`: system, processor, layer. The list of §23.1, with what each can be built by. A target that is not in the list is the error that names the list.
2. A file is chosen by the three endings of its name, in the order of §23.2; Android takes the files of `_linux`, iOS and the simulator those of `_darwin`. A name with an ending in the wrong order, or twice, is a diagnostic.
3. Rename the files of the layer of system calls from `_linux` to `_sys_linux` (`os_sys_linux.vare`, `start_sys_linux_amd64.s`), and write §4.1 again with the rule. The files that M41 and M43 added to the layer are renamed with the others (`signal_linux.vare`, `profile_linux.vare`).
4. `varemara version -targets` prints a line for every target: `linux/arm64: through C (aarch64-linux-gnu-gcc)`, `linux/amd64: native, through C (gcc, clang)`, or `android/amd64: needs the NDK (ANDROID_NDK_HOME)`. The line of `varemara version` without the flag stays as it is.
5. `std/vare/load` (step 42.7) chooses the files of a package as the loader does: port tasks 1 and 2 to it, and give `varemara vet` and `varemara doc` the flag `-target`. A test of `internal/frontcompat` asks both loaders which files of `std/runtime` and `std/os` each target of the list takes, and compares.
**Tests:** table-driven: which files of a directory each target takes; the diagnostics; every test program as before with both backends; the lines of `version`.

### 34.2 Tags of a build
**Goal:** SPEC §24.4: a file says in a line which builds it is for. The steps for other systems need it, to keep a file for Linux out of a build for macOS.
**Read:** SPEC §24.4, §23.2; `reference/go/src/go/build/constraint/expr.go` and its test for the grammar.
**Files:** `internal/build/{constraint.go,files.go}` and tests, `std/vare/load/{constraint.vare,files.vare}` and tests, `tools/vet`, `tools/doc`, `cmd/varemara`, `docs/SPEC.md` (§4.1, §4.5).
**Tasks:**
1. The line `//vare:build <expression>` before the package clause. The grammar is Go's: words, `!`, `&&`, `||`, parentheses.
2. The known words: every system and processor of SPEC §23.1, the layers `libc`, `sys`, `hosted` and `freestanding`, `unix` (true for `linux`, `android`, `darwin` and `ios`), `test`, `wordsize32` and `wordsize64`. As with the endings of names, `linux` is true in a build for Android and `darwin` in one for iOS. Any other word is true only when `-tags` names it.
3. `-tags a,b` for `build`, `run`, `test` and the tools. The tags are part of the key of the cache and of the manifest (§22.12). The tools are there (M42 to M45): `varemara vet` and `varemara doc` take the flag and hand it to `std/vare/load`, to which this step ports the grammar and the choice of files (`constraint.vare`, with Go's tests of the grammar once more); the formatter needs nothing, since it reads one file at a time and leaves the line where it stands (a pair of files for `std/vare/printer` shows it).
4. A file belongs to a build when its line is true and the endings of its name fit (step 34.1). A file whose line is false whatever its words are (`linux && !linux`: every word is tried as true and as false, each for itself) is a diagnostic; that two known words never hold together (`linux && darwin`) is not looked for.
5. Give every file of `std` that is only for systems like Unix, and has no system in its name, its line: `//vare:build unix` (`std/time/zoneinfo_unix.vare`, `std/path/filepath/path_unix.vare` and the others whose name ends in `_unix`). The word `unix` in a file name is part of the name and chooses nothing. Where Go's file has a line that leaves systems out, the port has it too, with the words that exist here (`zoneinfo_unix.vare`: `//vare:build unix && !android && !ios`).
6. Android takes the files of `_linux` and iOS those of `_darwin` (step 34.1). Where the later steps give Android or iOS a function of its own that a `_linux` or `_darwin` file also has, the function goes into a file of its own on both sides, and the one for Linux gets the line `//vare:build !android` (the one for macOS `//vare:build !ios`), as Go does it. Write that into SPEC §23.2.
**Tests:** Go's tests of the grammar, ported to the Go test of `constraint.go`; which files a build takes, table-driven, with endings of names and lines together; the diagnostics; every test program as before.

### 34.3 The numbers of a system
**Goal:** nothing outside a file for one system holds a number of that system.
**Read:** SPEC §16.6 ("Files", "Clocks", the functions for sockets and processes), §23.2; Go's `syscall/zerrors_linux_amd64.go`, `zerrors_linux_arm64.go`, `zerrors_darwin_arm64.go` and `ztypes_*` for the numbers and the shapes.
**Files:** `std/runtime/{file_hosted.vare,consts_linux.vare,consts_linux_amd64.vare,consts_linux_arm64.vare,types_linux_amd64.vare,types_linux_arm64.vare,sysnum_linux_amd64.vare,*_libc_linux.vare}`, the packages that use the numbers, `internal/build/sysnames_test.go`.
**Tasks:**
1. Move the flags, the error numbers, the bits of a mode, the numbers of signals and of socket options, and the types that the system fills in (what `stat` gives, an address of a socket, a directory entry) into files for Linux, the types into files for Linux and one processor where they differ. Some constants differ between the processors too (`O_DIRECTORY`, `O_NOFOLLOW`, `O_DIRECT`, `O_LARGEFILE`: compare Go's two `zerrors` files): those go into `consts_linux_amd64.vare` and `consts_linux_arm64.vare`.
2. A Go test (`internal/build/sysnames_test.go`) reads every file of `std` outside `std/runtime`, and every file of `std/runtime` without a system in its name, and fails when one declares a constant or a type whose name is declared in a file `consts_<system>.vare`, `consts_<system>_<processor>.vare` or `types_<system>_<processor>.vare`. Which types differ between the two processors is found by comparing Go's two `ztypes` files; the entry of the step lists them.
3. The functions of the layer keep their names and results (`FileStatAt` fills a `runtime.FileStat`, the same on every system).
4. Split every file of the runtime whose name ends in `_libc.vare`: what every C library has stays in it; what only Linux's C library has moves to a file `_libc_linux.vare` behind a function of the layer whose name is the same on every system. The files that M41 and M43 added are split in the same way (`signal_libc.vare`, `profile_libc.vare`). The parts to move are the ones that the later steps replace for Android and macOS: where the error number is found (`__errno_location`), and the calls `statx`, `getdents64`, `accept4`, `pipe2`, `getrandom`, `sigtimedwait` and `posix_spawn_file_actions_addchdir_np`.
5. The numbers of the system calls of the layer `_sys` go into `std/runtime/sysnum_linux_amd64.vare`, as constants with the kernel's names (`SYS_openat`).
**Tests:** that test; every test of the library and every test program, unchanged.

### 34.4 Building through C for another machine
**Goal:** `-target linux/arm64` through C builds on this machine and runs under the emulator.
**Read:** SPEC §16.5, §23.1, §23.5.
**Files:** `internal/build/{cc.go,cross.go,runner.go}`, `internal/cgen` (what depends on the processor), `std/cpu/cpu_arm64.vare`, `internal/testutil/runprog.go`, `cmd/varemara`, `docs/SPEC.md` (§16.1), tests.
**Tasks:**
1. The command of the C compiler for a target: `clang --target=aarch64-linux-gnu --sysroot=<dir>` when `-sysroot` is given, or the command of `-cc`. Without `-sysroot`, `-cc` and the variable `VAREMARA_SYSROOT_ARM64` the build fails with an error that names the three. The flags that `-cpu` adds for x86-64 (`-mavx2` and the like, step 24.5) have their arm64 forms (`-march=armv8-a+aes+sha2`).
2. What the C backend writes for x86-64 only (the instructions that `cpu` asks the processor with, the names of vector features) has its arm64 form (SPEC §5.4): NEON through the C compiler's vectors, and `std/cpu/cpu_arm64.vare`, which step 24.5 wrote and which asks `getauxval` of the C library for what the processor has: this step makes it build and tests it (step 36.7 adds the way without a C library).
3. Runners (Conventions): `internal/build/runner.go` picks the runner of a target, which is nothing for the machine's own target and `qemu-aarch64-static` for `linux/arm64` when it is in the path; `-exec "<command>"` for `run` and `test` names another. With `-target` for another system, `varemara run` and `varemara test` build the program and start it through the runner; without a runner they fail with `cannot run a program for linux/arm64 on this machine: give -exec`. `testutil.Runner` is the same choice for the Go tests. A program that is linked to shared libraries finds them under the emulator through the variable `QEMU_LD_PREFIX`, which the runner sets to the sysroot of the build. Add the flag to SPEC §16.1.
4. The variants `clang-arm64` of every test program, when a sysroot for arm64 is there (the variable `VAREMARA_SYSROOT_ARM64`); skipped with a message otherwise.
**Tests:** the commands for each target (table-driven, without running them); the variants; a program with vectors and one with `cpu.Has` under the emulator.

### 34.5 Libraries with a header
**Goal:** SPEC §23.3 on Linux.
**Read:** SPEC §13.2, §14, §23.3.
**Files:** `internal/build/lib.go`, `internal/cgen/header.go`, `internal/native` and `internal/obj` (a shared library natively), `std/runtime/start_hosted.vare`, `cmd/varemara`, tests, `testdata/lib/34.5-*`.
**Tasks:**
1. `-lib static` and `-lib shared`: the package `main` without `main`; every exported function is in the library, and nothing that they do not reach.
2. The start: a function that the system calls when the library is loaded gives the variables their values and runs the `init` functions of its packages (step 37.2, SPEC §24.2), once and in the order of a program. On Linux such a function is one whose address stands in the section `.init_array` of an object file.
3. The header: a prototype for each exported function, with the types of C for its parameters (§13.2, P23), in the order of the source; the name of the header is that of the library.
4. Through C: the C compiler makes the library (`-shared -fPIC`, or `ar`). Natively on Linux: object files that the C compiler links, as for a program that uses C (§14.2); a shared library that the native backend writes alone is not part of this step.
**Tests:** a small C program under `testdata/lib`, which the Go test builds with the `gcc` or `clang` of the machine, that includes the header, links the library both ways and calls it from two threads; a library whose variable is worked out at the start, and one with two `init` functions that print, which run once and in their order when the C program loads it; the header as a golden file; a library with a `main` and one without an exported function (diagnostics).

### 34.6 The end of the milestone
**Goal:** the targets are in the documents.
**Read:** SPEC §23.1 to §23.3; step 27.4 (how a rule of the spec gets its tests).
**Files:** `docs/GUIDE.md`, `docs/AI_GUIDE.md`, `docs/RELEASES.md`, `std/README.md`, `cmd/varemara/{run,run_test}.go`.
**Tasks:** a section "Other systems" in the guide with the table of §23.1 as it stands now (only Linux built so far) and a library with its header, which `docs/docs_test.go` builds; the rule of the file names in the guide for assistants; version `0.13.1`; tags; publish.
**Tests:** all tests; `scripts/trace.sh` with the new rules of §23 marked and covered or open.

## M35: Android

### 35.1 The NDK and the first program
**Goal:** `hello` runs on an Android device.
**Read:** SPEC §23.1, §23.5; the NDK's own document on using its clang from another build system, when the NDK is there.
**Files:** `internal/build/android.go`, `internal/testutil/adb.go`, `std/runtime/*_libc_android.vare`, tests.
**Tasks:**
1. Find the NDK: `-ndk`, then `ANDROID_NDK_HOME`, then the directory with the highest version number under `$ANDROID_HOME/ndk`. The compiler is the clang inside it, with `--target=aarch64-linux-android<api>` or `x86_64-linux-android<api>`. Without an NDK the error names both ways to give one.
2. `-android-api`, 28 when left out. The level is part of the key of the cache and of the manifest (§22.12).
3. What Android's C library has differently from Linux's (where the error number is found, the functions that are missing or have another name): files `_libc_android.vare`, by Go's files for Android.
4. The runner for Android (`internal/build/runner.go`, and `testutil.Runner` through it): push to `/data/local/tmp`, run with `adb shell`, take the output and the exit code, remove the file. The device is the first of `adb devices`; with none, the tests of this milestone build and do not run. A second runner links a program statically and runs it under `qemu-aarch64-static` (SPEC §23.5): the variant `android-static`, for the programs of `testdata/run` that have no file `tsan` and import none of `os`, `os/exec`, `net`, `time` and `thread` (the harness reads the imports).
**Tests:** `hello` and the first twenty directories of `testdata/run`, in the order of their names, on the device, with the output of Linux; the errors without an NDK and with a level that the NDK does not have.

### 35.2 Files, time, memory and threads on Android
**Goal:** the test programs of M3 to M12 pass on a device.
**Read:** SPEC §16.6; rule 2 of this part for `os`, `time` and `runtime`.
**Files:** `std/runtime/*_libc_android.vare`, `std/os`, `std/time/zoneinfo_android.vare` (from Go's `zoneinfo_android.go`), their `PORT.md`.
**Tasks:**
1. Files and directories with the calls that Android allows a program and an app. Android stops some system calls for an app, so use only the functions that Go's `syscall` and `internal/syscall/unix` packages call in a build for Linux, without the ones that their build lines or comments keep away from Android.
2. The time zones from the one file of the system, as Go reads it.
3. `os.TempDir` and the directories of a user as Go has them for Android.
4. Threads, mutexes and the waiting of `sync` over Android's C library.
**Tests:** every test program without the network on the device, and the tests of `os`, `time`, `sync` and `thread` built for Android and run there through `varemara test -target android/arm64`, which pushes and runs the program of the tests.

### 35.3 The network, processes and random numbers on Android
**Goal:** the rest of the layer.
**Read:** rule 2 for `net`, `os/exec`, `os/signal`, `crypto/rand` and `crypto/x509`; steps 41.6 and 43.4.
**Files:** `std/runtime/{net,process,random,signal,profile}_libc_android.vare`, `std/net` (names of hosts through the system's library), `std/crypto/x509/root_android.vare`, their `PORT.md`.
**Tasks:**
1. Names of hosts are asked of the system's library (`getaddrinfo`) on Android, because the file that Linux's resolver reads is not there. The resolver of the library stays for Linux. A native program for Android (step 36.6) has no library of the system to ask: there a name that is no address and not `localhost` fails with the tag `Unsupported`, and step 36.6 writes the question to `docs/QUESTIONS.md`.
2. The certificates of the system from its directories, as Go's file for Linux does for Android.
3. `os/exec` and the processes: what works in `adb shell`.
4. Random bytes from the system.
5. Signals and the timer of the CPU profile over Android's C library, where it differs from Linux's: `os/signal` (step 41.6) and `runtime/pprof` (step 43.4) were written for Linux alone, since Android stands behind them now.
**Tests:** the tests of `net`, `net/http`, `crypto/tls`, `os/exec`, `os/signal`, `runtime/pprof` and `crypto/rand` on the device, with the loopback address; a name that the device can resolve without the internet (`localhost`); the tests that need the internet are skipped as on Linux.

### 35.4 A library for an app
**Goal:** SPEC §23.3 on Android.
**Read:** SPEC §23.3; step 34.5.
**Files:** `internal/build/{lib.go,android.go}`, `std/runtime/print_libc_android.vare`, tests, `testdata/lib/35.4-*`.
**Tasks:**
1. `-lib shared -target android/arm64`: `lib<name>.so` with its name inside the file (`-Wl,-soname,lib<name>.so`), which Android's loader asks for, aligned for pages of 16 KB, linked with the libraries of the system that it uses and no other.
2. In a shared library `print`, `println` and the text of a panic go to the log of the system, under the name of the library. The builder gives the runtime that name as constant data: the name of the file of `-o`, without `lib` in front and without its ending.
3. Exported functions with the names of JNI: nothing to do but a test that the names with their underscores and numbers are kept.
**Tests:** a small C program that loads the library on the device with `dlopen`, calls it from two threads, and prints the results; the page alignment and the needed libraries read from the file (`llvm-readelf`); a line of `println` found in `adb logcat`.

### 35.5 An app
**Goal:** somebody with an Android phone can see Varemara in an app.
**Read:** SPEC §23, rule 4 of this part.
**Files:** `examples/applib/{applib.vare,call.c,applib_test.vare}`, `examples/android/` (an app in Kotlin with one screen that calls the library; `jni.c`; `build.sh`; `README.md`), `examples/README.md`.
**Tasks:**
1. The library is the package `examples/applib`, which the example for iOS uses too (step 52.4). Its exported functions have plain names of C (`applib_count`, `applib_check`, `applib_each`): one takes a text and returns a number, one fails inside with a tagged error and returns the text of its route, and one calls back a function of C that it is given as a pointer, through a small function of C in `examples/applib/call.c`. The names that JNI asks for are functions of C in `examples/android/jni.c`, which call these.
2. `build.sh` builds the library for `arm64` and `amd64` and, when Android's SDK and Gradle are there, a debug build of the app, which Android's tools sign with their own debug key. Without them it builds the libraries and says what is missing.
3. `README.md`: how the owner installs the debug build on a phone (`adb install`), and that a build for a shop needs the owner's own key, which nothing here touches.
**Tests:** the library's own tests on Linux and on the device; `build.sh` up to the libraries. The entry in `docs/IMPLEMENTED.md` says whether the app was built and whether it was started on a device.

### 35.6 The emulator's processor, the evidence and the Android alpha
**Goal:** the milestone is closed.
**Read:** SPEC §22.7, §22.14, §23.5; steps 29.8 and 33.3.
**Files:** `internal/e2e`, `scripts/smith.sh`, `scripts/evidence.sh`, `std/README.md`, `docs/GUIDE.md`, `docs/RELEASES.md`, `cmd/varemara/{run,run_test}.go`.
**Tasks:**
1. `android/amd64`, for the emulator: the variants of the tests when the device of `adb` has that processor.
2. The random programs (§22.7) run on the device as one more way; `-checked -backend c` and `-strict-c` for Android; `scripts/evidence.sh` has a row for each target that the machine can run, and "not done" for the others.
3. `std/README.md` gets a column for Android (the later systems add theirs): passes, or what is left out there. `cmd/reqtrace` gets a column for each target that the tests ran, and `scripts/trace.sh` prints it. For that, the variants get a table that both read, `docs/qualification/variants.tsv`: the name of a variant (`gcc`, `native-arm64`, `android-static`), its backend (`native` or `c`) and its target. `internal/testutil` fails for a variant that is not in the table, and `cmd/reqtrace` takes the backend and the target of a test from it, in place of the rule of step 27.4 about how a name starts. Every later step that adds a variant adds its row. Version `0.17.2-alpha.1` follows the published `0.17.1`. Integrate the alpha under rule 14.
4. **Android handoff (owner, 2026-12-30).** Keep the full device matrix, trace and campaigns deferred. The owner subsequently requested the remaining implementation. Continue with the Android part of 36.6 here. M51 and M52 belong to the separate Mac session.
**Tests:** every test program and the tests of every package of `std` on the device through C, the packages of M37 to M45 among them (`reflect`, the packages of M41, `runtime/pprof`, `vare/...`); `scripts/trace.sh` shows the column for Android.

## M36: Native: arm64

Step 36.9 came with the owner's order of 2026-12-12; it stands before 36.8, which closes the milestone: the order is 36.1 to 36.7, 36.9, 36.8.

### 36.1 The instructions of arm64
**Goal:** an encoder for the instructions that the backend and the runtime need.
**Read:** Arm's reference manual of the A64 instructions, for the encodings; step 13.2 in `docs/IMPLEMENTED.md` for the method; SPEC §22.6.
**Files:** `internal/native/arm64/{enc.go,insts.go,forms.go}` and tests, `internal/native/arm64/testdata/all.golden`.
**Tasks:**
1. Moves with their ways of making a number of 64 bits, loads and stores of every size with every kind of address, arithmetic, logic with its odd encoding of a mask, shifts, multiplication and division, comparisons and conditional jumps, calls and returns, the instructions for floats, the ones for atomic operations that every arm64 processor has (the exclusive load and store, `ldxr` and `stxr` with their sizes, `ldar` and `stlr`, and the barrier `dmb`; none of the later extension), and the system call. This list is the whole task: a later step that needs one more instruction adds it with its forms.
2. `forms.go` goes through every form, as step 29.4 does for x86-64, and the test compares the bytes with `llvm-mc --triple=aarch64` and, when it is installed, with the assembler of GNU for arm64; and the other way round with `llvm-objdump`.
**Tests:** the comparison, skipped with a message that names the tool; the golden file without any tool; numbers at the limits of every field.

### 36.2 The assembler, and the executable for arm64
**Goal:** assembly files for arm64, and a program that the compiler writes alone.
**Read:** SPEC §14.3; steps 13.3 and 13.1; the ELF supplement for arm64 (relocations).
**Files:** `internal/asm/arm64.go`, `internal/obj/{elfarm64.go,relocarm64.go}`, `std/runtime/{start,sys,thread}_sys_linux_arm64.s`, tests.
**Tasks:**
1. The syntax of §14.3 for arm64: the registers, the kinds of address, the same directives. Record what differs in SPEC §14.3.
2. Executables and object files for arm64, with the relocations for a call, for an address in two instructions, and for data.
3. Every function of the assembly files of the runtime for Linux on x86-64, written for arm64: the entry, the system call and the start of a thread, and also `vr_jump_save`, `vr_jump`, `vr_memmove`, `vr_memzero` and `vr_memcmp`; and `std/runtime/sysnum_linux_arm64.vare`. Linux on arm64 has only the newer forms of some calls (`openat` and no `open`, `renameat`, `getdents64`): where `os_sys_linux.vare` calls an older form, write it over the newer one for both processors.
**Tests:** a `hello` in assembly alone runs under `qemu-aarch64-static`; object files against `llvm-readelf` and against what `llvm-mc` makes of the same source; the encodings of the assembler through step 36.1's comparison.

### 36.3 The backend: numbers, calls and control flow
**Goal:** the first test programs run natively on arm64.
**Read:** SPEC §16.4, §21; the procedure call standard of arm64; `internal/native` for what is shared between processors.
**Files:** `internal/native/arm64/{gen.go,frame.go,call.go}`, `internal/native` (the part that both processors share), tests.
**Tasks:**
1. Take what does not depend on the processor out of the x86-64 backend into `internal/native`: the walk over the lowered form, the frames, the order of the functions, and nothing else; the entry of the step lists the files that moved. No byte of an x86-64 program changes: the tests of M13 to M18 are the proof.
2. The way of §16.4 with arm64's registers: a value is worked out in `x0`, or in `d0` for a float; the context is the first argument.
3. Integers, comparisons, jumps, calls, the checks of §11.5.
**Tests:** the test programs of M3 natively for `linux/arm64` under the emulator, with the output of the C backend; every x86-64 golden file is unchanged.

### 36.4 The backend: the whole language
**Goal:** every test program without threads gives the same natively on arm64.
**Read:** steps 14.1 to 14.8 in `docs/IMPLEMENTED.md`.
**Files:** `internal/native/arm64`, tests.
**Tasks:** floats and conversions by the rules of §7.1 (arm64 gives other results than x86-64 for a float that does not fit an integer: the code makes §7.1's), structs, strings, slices, interfaces, closures, generics, `defer`, errors and routes, maps, the copy of a context, and what M37 to M40 added to the lowered form: embedded fields, `init`, complex numbers, `min`, `max` and `clear`, the descriptions for `reflect`. Parallel builds and the cache for the new target.
**Tests:** every test program of M3 to M12 and of the library without threads, as the variant `native-arm64`; a difference from the C backend is a mistake of one of the two (AGENTS.md).

### 36.5 Threads, the heap and atomic operations
**Goal:** the thread tests pass.
**Read:** steps 15.1 to 15.4; SPEC §16.6.
**Files:** `std/runtime/*_sys_linux_arm64.*`, `internal/native/arm64/atomic.go`, tests.
**Tasks:** the start of a thread and the waiting on a word with Linux's calls on arm64; the heap of the layer (`heap_sys_linux.vare`) needs nothing but its calls for pages on arm64; the atomic statements of the lowered form with the instructions that every arm64 processor has; files, time and the network through system calls, with the numbers of step 34.3 for arm64.
**Tests:** the thread tests under the emulator and, when a device is there, on it (a program of the native backend for `linux/arm64` runs in `adb shell` as it is); the tests of `sync/atomic` with many threads.

### 36.6 Object files, C, and libraries for Android
**Goal:** the native backend builds what an app loads.

**Android follow-up (2026-12-30).** The existing `step-36.6` tag records the Linux part. Keep it unchanged. Integrate the Android part after M35 as `step-36.6-android` and `v0.17.2-alpha.2` under rule 14. Use quick and focused checks only. Record missing NDK and device checks and leave the Mac steps to the Mac session.

**Read:** steps 16.1 to 16.4; step 35.4.
**Files:** `internal/native/arm64`, `internal/obj`, `internal/build/{lib.go,android.go}`, tests.
**Tasks:**
1. Object files for arm64 that a C compiler links; calling C from native code with arm64's convention; a program that uses C.
2. `-target android/arm64` natively: a program is the one for Linux, which needs no library of the system; a library is object files that the NDK's clang links, with the layer over Android's C library.
3. Position-independent code, which a shared library needs.
**Tests:** the tests of M16 for arm64; the library of step 35.4 built natively and loaded on the device; `examples/android` with a library of the native backend.

### 36.7 Vectors with NEON
**Goal:** SPEC §5.4 natively on arm64.
**Read:** SPEC §5.4, §16.4; steps 24.6 and 24.7; Arm's manual for the vector instructions.
**Files:** `internal/native/arm64/{enc_neon.go,vec.go}`, `std/cpu/cpu_arm64.vare`, tests.
**Tasks:**
1. The encodings of the vector instructions, with the comparison of step 36.1.
2. Every operation of §5.4 for the types of 128 bits; a vector of 256 bits as two halves; what NEON lacks as the loop.
3. `cpu.Has` for arm64 from the words that the kernel gives a program, and the instructions for AES, carry-less multiplication and SHA behind `//vare:cpu`.
4. The SIMD functions of the library (M25) are measured again on an arm64 processor: the length from which each version begins, and whether it stays at all, were measured on x86-64 (`docs/SIMD.md`).
**Tests:** the vector programs of M24 four ways for arm64 (through C and natively, with vectors and with `-no-simd`), under the emulator and on the device; the SIMD functions of the library (M25) against their plain versions there.

### 36.9 Debuggers, profiles, signals and `reflect` on arm64
**Goal:** what M40 to M43 built for x86-64 works on arm64. Those milestones stand before this one since 2026-12-12 (SPEC O41), so their parts for the second processor are here.
**Read:** SPEC §24.6, §25.5, §25.6; steps 40.5, 41.6 and 43.1 to 43.5; step 36.3 (the frames of arm64).
**Files:** `internal/obj/dwarf`, `internal/native/arm64`, `std/runtime/{call_arm64.s,profile_sys_linux.vare,os_sys_linux.vare}` and the files of the layer for arm64 that step 36.5 wrote, `std/os/signal`, `scripts/bench-compile.sh`, `docs/BENCHMARKS.md`, tests.
**Tasks:**
1. Debug information (steps 43.1 and 43.2) for arm64: the notes of lines and the places of variables from the arm64 backend, and the description of frames with arm64's registers.
2. The piece of assembly for `reflect.Value.Call` (step 40.5) with arm64's calling convention.
3. The CPU profile (step 43.4): the function that handles the signal walks the frames of arm64. `os/signal` (step 41.6): the calls of the layer of system calls for arm64.
4. `varemara fmt`, `vet`, `doc`, `lsp`, `play`, `get` and fuzzing are programs in Varemara: build each for `linux/arm64` with the native backend and run its own tests under the emulator.
5. Measure, for the programs of `docs/BENCHMARKS.md`, the time of a build and the size of the executable for arm64 with and without debug information, and add the rows to the table of step 43.3.
**Tests:** `llvm-dwarfdump --verify` for arm64 programs built with `-debug`; the tests of `reflect`, `os/signal` and `runtime/pprof` as the variant `native-arm64` under the emulator, and on a device when one is there; the tests of the tools under the emulator. Each is skipped with a message that names the tool when it is missing.
**Done when:** the tests of M40 to M45 pass natively for `linux/arm64`, or the entry lists what did not run and why.

### 36.8 The evidence for arm64, release 0.15
**Goal:** what §22 has for x86-64, as far as §23.5 says, for arm64.
**Read:** SPEC §22, §23.5.
**Files:** `scripts/{mutants.sh,smith.sh,evidence.sh,coverage.sh}`, `docs/qualification/*`, `cmd/reqtrace`, `internal/build/checked.go`, `docs/RELEASES.md`, `cmd/varemara/{run,run_test}.go`.
**Tasks:**
1. `cmd/reqtrace` has a column for each native processor; the rules that need a native test need one for arm64, or are in `open.tsv`.
2. The mutants of `internal/native/arm64` with the floor of the other backend packages (90%, SPEC P47); the random programs natively for arm64; the coverage floors of the new packages; the tests of steps 31.5 and 31.7 (`varemara stack`, `-flow`) for arm64.
3. `scripts/repro-hashes.sh` writes `testdata/repro/linux.sha256`: the SHA-256 of the executables that the native backend writes for `linux/amd64` and `linux/arm64`, for the thirty programs of `cmd/mutants/programs.txt`, with the commit in its first line. The file is good for its commit only, since the library is an input of every program: the last step that is worked on Linux (49.4 for the compiler, with 65.1 for validation) runs the script again, and step 50.1 compares a compiler on a Mac with that file.
4. `-checked` with the native backend for arm64 is refused: `the checked mode of the native backend knows programs for Linux on amd64 only; build through C (-backend c), which is checked on every target`.
5. `docs/BENCHMARKS.md`: the times of compiling for arm64. Version `0.15.0`; tags; publish. The next step is 46.1.
**Tests:** `scripts/evidence.sh -quick`; all tests.

---

## M46 to M49: Three more targets

The owner asked for these targets on 2026-12-12 (SPEC O36): WebAssembly, RISC-V and Windows. SPEC §23 has them. They were planned together with M37 to M45. Rules 2 to 5 of that part hold here too (port from Go, nothing is published by an assistant, a tool that is missing, the part that needs a Mac), and so do rules 2 to 4 of the part on other systems (M34 to M36).

M27 to M33 are done when these steps start. So a step here that changes the language, the lowered form or the library does in the same step what a step of M37 to M45 left to them:

1. A rule that the step adds to the spec gets its identifier and its tests, or its line in `open.tsv` (SPEC §22.2).
2. A new operation of the lowered form gets its shape in both shapes documents and its part in the validator (SPEC §22.4, §22.5).
3. The generator of random programs writes the new thing where it can (SPEC §22.7).
4. A new package of the library gets its `VL-` rule (step 27.3).
5. The front end in Varemara has the change too (Conventions), so that `go test ./internal/frontcompat` passes.

## M46: WebAssembly

### 46.1 A word of 32 bits
**Goal:** the compiler can be told that a pointer and an `int` have 32 bits.
**Read:** SPEC §5, §21 (every layout is given in words), §23.1; `internal/types/sizes.go`.
**Files:** `internal/types/sizes.go`, `internal/lower`, `internal/cgen` (every place that writes `int64_t` for an `int`), `std/runtime` (what the test of this step reaches), `docs/SPEC.md` (§21, §24.4, and the other places that give a size in bytes: §9.4, P52), `testdata/run/*/skip-wasm`.
**Tasks:**
1. The sizes come from the target: a value `types.Sizes` with the size of a word is part of the configuration of the checker and of the lowering, and the constant `types.WordSize` goes away. No target of 32 bits exists before step 46.2, so the tests of this step make the value themselves.
2. Constants are checked against the `int`, the `uint` and the `uintptr` of the target, with Go's words: `constant 1099511627776 overflows int`.
3. The lowering and the C backend write lengths, indexes and words with the size of the target; the tags `wordsize32` and `wordsize64` (step 34.2) get their values from it.
4. Where the spec gives a size in bytes, it says that the number is for a word of 64 bits, and §21 gives both.
5. The runtime is checked with a word of 32 bits for the first time here, and has places that took 64 for granted (`mapMaxSlots = 1 << 32` in `map.vare`; the two counts packed into the one field `evicted` of `mem.Tracking`, QUESTIONS 496): fix the ones that the test of this step reaches. The rest of the library and of the test programs is step 46.3's.
6. A test program that cannot be built for a word of 32 bits (a constant that does not fit an `int` there) gets a file `skip-wasm` with the reason in its one line. Step 46.3 adds the file to the programs that need threads, processes or sockets.
**Tests:** the sizes and offsets of §21 for both words (table-driven); the C of the first twenty directories of `testdata/run` without `skip-wasm`, for a word of 32 bits, is compiled by `clang --target=wasm32 -c -ffreestanding -std=c11 -Wall -Wextra -Werror` without a warning (compiled only: linking comes with step 46.2; skipped with a message without a clang that has the target); every program for 64 bits has the same C and the same bytes as before.

### 46.2 The target, and the first program
**Goal:** `hello` runs in `node`.
**Read:** SPEC §23.1, §23.2, §13 (a program without a C library), §4.5 (directives); the description of WASI preview 1; rule 2 of the part on other systems: Go's `reference/go/src/syscall/fs_wasip1.go`, `runtime/os_wasip1.go` and `internal/syscall/unix/*_wasip1.go` for which functions Go calls.
**Files:** `internal/build/{wasm.go,target.go,runner.go}`, `internal/types/directive.go`, `internal/cgen`, `std/runtime/*_sys_wasip1.vare`, `docs/SPEC.md` (§4.5, §23.2), `docs/qualification/strict-c/EXCEPTIONS.md`, tests.
**Tasks:**
1. The target `wasip1/wasm32`, with the endings `_wasip1` and `_wasm32` and their words of a build (SPEC §23.2, `internal/build/target.go`). The layer of the target is `_sys`: the functions that the host gives a module are its system calls, and there is no C library.
2. A function that the host gives is declared with a new directive, `//vare:import <module> <name>`, above a function without a body (`//vare:import wasi_snapshot_preview1 fd_write`). It is a mistake for another target. The C backend writes clang's attributes `import_module` and `import_name` for it, which is an exception of strict C with its entry. SPEC §4.5 has its row; write its rules into §14.
3. Through C: `clang --target=wasm32 -ffreestanding -nostdlib`, linked by `wasm-ld` with a stack of 8 MB (QUESTIONS 1316; the step was written with 1 MB) that lies below the data (`-z stack-size=8388608 --stack-first`, so that a stack that overflows is a fault and not changed data) and with the entry `_start`, an exported function of the runtime that calls `main` and then `proc_exit` with the exit code. The memory is exported under the name `memory`. `memcpy` and `memset` are the runtime's own, as in a freestanding program (§13.1).
4. The layer in Varemara over the functions of WASI: writing, the clock, random bytes, the arguments and the environment, files below the directories that the runner opens. What the target cannot do (a socket, a second program): the functions of the layer return the error number `ENOSYS`, and a package makes of it the tag that it has for a call that the system refuses. `exec.Cmd.Start` is different (SPEC §23.4): its body for this target is in a file for the target and fails with a tag of its own, `Unsupported`. The tag exists only in a build for such a target, so the ledger of the tests on Linux does not ask for it.
5. The heap takes its memory by growing the module's memory: a function of the runtime that the C backend writes as `__builtin_wasm_memory_grow`, in the list of functions that are one instruction (§16.5). No threads: `thread.Start` fails with `StartFailed`.
6. The runner (step 34.4): `wasmtime --dir=.` when it is installed, otherwise `node` with a script of a few lines that the compiler writes into its cache and that starts the module with node's own `WASI` class, the arguments, the environment, and the current directory opened as `.`.
**Tests:** `hello` and the first twenty directories of `testdata/run` without a file `skip-wasm`, in the runner; the diagnostics of the directive; skipped with a message without `wasm-ld` or a runner.

### 46.3 The runtime and the library with 32 bits
**Goal:** every package of the library that can work without threads, processes and sockets passes its tests with a word of 32 bits.
**Read:** SPEC §23.1, §24.4; step 46.1.
**Files:** `std/runtime` and the packages that the tests find, their `PORT.md`, `std/testing`, `cmd/varemara/test.go` (a run for each test), `internal/e2e` (the variant `wasm`), `std/README.md`.
**Tasks:** every test program without a file `skip-wasm` runs as the variant `wasm`: give the file, with the reason, to the programs that start a thread or a program or open a socket. A package of the library that cannot be tested there (`thread`, `net`, `os/exec` and the ones that stand on them) is a line of `internal/e2e/testdata/wasm-skip.txt` with the reason, and its cell of the new column says so; a line may also name one test of a package (`time TestTimer`). The files `path_unix.vare`, which Go also uses for WebAssembly, get the line `//vare:build unix || wasip1 || js`. `testing` ends a test that fails by a jump (step 8.1), and WebAssembly has none without a C library: for these targets `varemara test` asks the module for the names of its tests and starts it once for each, `Fatalf`, `FailNow`, `SkipNow` and a panic end that run with an exit code of their own, and the command puts the report together, in the bytes that it has elsewhere. Benchmarks are not run there; the places of the runtime and of the ported packages that took an `int` for 64 bits are found by these tests and fixed (Go's own code is written for both, so a difference is a mistake of the port); `std/README.md` gets the column.
**Tests:** the test programs, and `varemara test -target wasip1/wasm32` for every package of `std` that is not in the list.

### 46.4 A web page
**Goal:** `-target js/wasm32`.
**Read:** SPEC §13.2, §23.1, §23.3, §25.9; step 46.2. Go has such a script (`lib/wasm/wasm_exec.js`), which is not under `reference/`: write `varemara.js` from the tasks below.
**Files:** `internal/build/{wasm.go,target.go}`, `std/runtime/*_sys_js.vare`, `misc/wasm/varemara.js` (embedded in the compiler), `examples/web/`, `tools/play`, `docs/SPEC.md` (§23.2).
**Tasks:**
1. The target `js/wasm32`, with the ending `_js` and its word.
2. The layer is over four functions that `varemara.js` gives the module, declared with `//vare:import varemara <name>`: `write(fd int32, p *byte, n int32)`, `now() float64` (milliseconds), `random(p *byte, n int32)` and `exit(code int32)`. Everything else of the layer fails with `Unsupported`.
3. The module exports its memory, the functions of the program with `//vare:export` (§13.2), the start function of a library (§23.3), and `vr_alloc(n int32) *byte` and `vr_free(p *byte)`, so that the page can hand over bytes.
4. `varemara.js` has two functions. `run(bytes)` is for a program: it calls `_start`, which runs `main`, and returns the exit code. `load(bytes)` is for a library: it calls the start function of §23.3 once and returns an object with the exported functions and two helpers: `text(p, n)` makes a string of the page from bytes of the module, and `bytes(string)` puts a string into the module's memory and returns `{p, n}`, its address and length. `varemara build -target js/wasm32 -o x.wasm` writes `varemara.js` beside the module.
5. `examples/web`: a page that calls a library.
6. `tools/play` (step 45.6) gets `POST /wasm`: it builds the source for `js/wasm32` and answers with the bytes of the module, and the page has a button that runs them with `varemara.js`.
**Tests:** the module under `node` with `varemara.js`; the example's functions called from a script of the test; `/wasm` of the playground, with the module run under `node`.

### 46.5 Release 0.16
**Goal:** the milestone is closed.
**Read:** SPEC §22.4, §22.11, §23.1.
**Files:** `docs/GUIDE.md`, `scripts/evidence.sh`, `internal/e2e`, `docs/RELEASES.md`, `cmd/varemara/{run,run_test}.go`.
**Tasks:** the guide; `scripts/evidence.sh` rows; strict C and the checked mode through C for the target; version `0.16.0`; tags; publish.
**Tests:** every test program of the variant `wasm` also with `-strict-c` and with `-checked -backend c`; all tests.

## M47: RISC-V

### 47.1 The instructions
**Goal:** an encoder for RV64 with the extensions for multiplication, atomic operations and floats.
**Read:** the RISC-V manual of the instruction set, volume 1; step 36.1 for the method.
**Files:** `internal/native/riscv64/{enc.go,insts.go,forms.go}` and tests.
**Tasks:** the instructions that the backend and the runtime need, in their full form of 32 bits (none of the short ones); every form against `llvm-mc --triple=riscv64` and back through `llvm-objdump`.
**Tests:** the comparison; the golden file.

### 47.2 The assembler, the executable, the start
**Goal:** a program for RISC-V that the compiler writes alone.
**Read:** SPEC §14.3; step 36.2; the ELF supplement for RISC-V (relocations).
**Files:** `internal/asm/riscv64.go`, `internal/obj/{elfriscv64.go,relocriscv64.go}`, `internal/build/{target.go,runner.go}`, `std/runtime/{start,sys,thread}_sys_linux_riscv64.s`, `std/runtime/{types_linux_riscv64.vare,sysnum_linux_riscv64.vare}`, `std/cpu/cpu_riscv64.vare`, `testdata/run/*/skip-targets`, `docs/SPEC.md` (§14.3, §23.2), tests.
**Tasks:**
1. The target `linux/riscv64`, with the ending `_riscv64` and its word (SPEC §23.2, `internal/build/target.go`), and `qemu-riscv64-static` as its runner (step 34.4).
2. The syntax of §14.3 for RISC-V: the registers have the names of the calling convention (`a0`, `sp`, `t0`), an address is written as §14.3 writes it for the other processors, and the short forms `li`, `la`, `mv`, `call` and `ret` are there. Record in SPEC §14.3 what differs, as step 36.2 does.
3. Executables and object files with its relocations. The linker's shortening of code is not used: no relocation `R_RISCV_RELAX` is written and no instruction of 16 bits, and the flags of the file name the calling convention with floats of 64 bits.
4. Every function of the assembly files of the runtime for Linux, written for RISC-V: the entry, the system call, the start of a thread, `vr_jump_save`, `vr_jump`, `vr_memmove`, `vr_memzero` and `vr_memcmp`.
5. What a first program needs of the system: the types and the numbers of the system calls from Go's `ztypes_linux_riscv64.go` and `zsysnum_linux_riscv64.go` (step 34.3's way), and `std/cpu/cpu_riscv64.vare`, in which `cpu.Has` is false for every feature, so that vectors are loops (the vectors of RISC-V have a length that the processor decides, SPEC §19).
6. A test program that cannot run for a target (it has a file `_amd64.s`, it is freestanding for x86-64, it names a path of Unix) gets a file `skip-targets`: a line for each system or processor that it is not for (`riscv64`, `windows`), with the reason. What only the emulator cannot do stands behind the word `emulator`, so that a machine with that processor runs the program. The tests of the later targets read the same file.
**Tests:** `hello` in assembly under `qemu-riscv64-static`; object files against `llvm-readelf`.

### 47.3 The backend
**Goal:** every test program without threads runs natively on RISC-V.
**Read:** SPEC §16.4, §21; the calling convention of RISC-V; steps 36.3 and 36.4.
**Files:** `internal/native/riscv64/{gen.go,frame.go,call.go}`, tests.
**Tasks:** the way of §16.4 with the registers and the calling convention of RISC-V; integers, calls, control flow; then the whole language, by the list of step 36.4: where an instruction of the processor gives another result than §7.1 at the limits (a float to an integer), the code makes the result of §7.1.
**Tests:** every test program without threads as the variant `native-riscv64`, with its `want.txt`.

### 47.4 Threads, atomic operations, object files and C
**Goal:** threads, and programs that use C, on RISC-V.
**Read:** steps 36.5, 36.6 and 36.9; SPEC §16.6.
**Files:** `std/runtime/*_sys_linux_riscv64.*`, `std/runtime/call_riscv64.s`, `internal/native/riscv64/atomic.go`, `internal/obj`, tests.
**Tasks:** step 36.5 for RISC-V, and tasks 1 and 3 of step 36.6 (object files, and C; nothing of Android or of a device); tasks 2 and 3 of step 36.9 (the assembly of `reflect.Value.Call`, the CPU profile and `os/signal`) for RISC-V; the numbers of the system that threads need are in the files of step 47.2.
**Tests:** the thread tests under the emulator; the tests of M16 for RISC-V when a cross compiler with its files is there (`VAREMARA_SYSROOT_RISCV64`), skipped with a message otherwise.

### 47.5 Through C, the evidence, the end of the milestone
**Goal:** the milestone is closed.
**Read:** SPEC §22, §23.5, §25.5; steps 34.4, 36.8, 36.9 and 43.1 to 43.3.
**Files:** `internal/build/cross.go`, `internal/obj/dwarf`, `internal/native/riscv64`, `scripts/{mutants.sh,smith.sh,evidence.sh}`, `cmd/reqtrace`, `docs/BENCHMARKS.md`, `docs/RELEASES.md`, `cmd/varemara/{run,run_test}.go`.
**Tasks:** `-target linux/riscv64` through C with a cross compiler (`-cc`, `-sysroot`, `VAREMARA_SYSROOT_RISCV64`, as step 34.4 for arm64); every task of step 36.8 for RISC-V (`linux/riscv64` in `scripts/repro-hashes.sh`, the column of `reqtrace`, the mutants, the random programs, the coverage floors, `varemara stack` and `-flow`, `-checked` refused natively, the times of compiling); debug information (M43) for the processor; version `0.16.1`. Follow step 65.1 for publication.
**Tests:** every test program natively under `qemu-riscv64-static` and the focused M47 checks. Step 65.1 covers full integration and publication.

## M48: Windows

### 48.1 The target, and the first program
**Goal:** `hello.exe` runs.
**Read:** SPEC §23.1; rule 2 of the part on other systems: Go's `_windows.go` files; Microsoft's documentation of each function that is called.
**Files:** `internal/build/{windows.go,target.go,runner.go}`, `internal/types/directive.go`, `internal/cgen`, `std/runtime/{consts_windows.vare,types_windows.vare,utf16_windows.vare,jump_windows_amd64.s,*_libc_windows.vare,*_libc.vare}`, `docs/SPEC.md` (§4.5, §23.2), tests.
**Tasks:**
1. The target `windows/amd64`, with the ending `_windows` and its word (SPEC §23.2, `internal/build/target.go`). Its one layer is `_libc`, which on Windows means the system's own libraries; say so in §23.2.
2. Through C with `x86_64-w64-mingw32-gcc`, or with the clang that `-cc` names. The program starts as a C program does there: MinGW's start code calls `main`. A function of the system is declared with `//vare:import <library> <name>` (the directive of step 46.2; here the module is the library of the system, `//vare:import kernel32.dll CreateFileW`). `internal/build/windows.go` has the table from such a library to what MinGW links for it (`kernel32.dll`: `-lkernel32`; `api-ms-win-core-synch-l1-2-0.dll`: `-lsynchronization`); step 49.3 writes the same names into the executable itself. Change the row of the directive in SPEC §4.5.
3. The layer calls the functions of the system's own libraries and nothing of a C library: memory is `HeapAlloc`, `HeapReAlloc` and `HeapFree` of the system, and `vr_jump_save` and `vr_jump` are an assembly file for Windows (`jump_windows_amd64.s`), since the registers that a function keeps differ there. The files of the layer `_libc` without a system in their name are written for the C libraries of Unix: they get the line `//vare:build unix`, and the `_libc_windows` files have every function of the layer that they have; the entry of the step lists them. Texts go to the system in its form of 16 bits and back, by two functions of the runtime written after Go's `syscall.UTF16FromString` and `UTF16ToString`; only the functions of the system whose name ends in `W` are called.
4. The runner (step 34.4) is `wine`, or the program itself on a Windows machine.
**Tests:** `hello` and the first twenty directories of `testdata/run` without `windows` in a file `skip-targets` (step 47.2), under `wine`; skipped with a message without it or without the compiler.

### 48.2 Files, time, memory and threads
**Goal:** the test programs of M3 to M12 run on Windows.
**Read:** SPEC §16.6, §23.1; `reference/go/src/syscall/{syscall_windows.go,zsyscall_windows.go,types_windows.go}`, `os/file_windows.go`, `runtime/os_windows.go` for which functions of the system Go calls.
**Files:** `std/runtime/{file,time,memory,thread}_libc_windows.vare`, `std/os/*_windows.vare`, their `PORT.md`.
**Tasks:** files and directories with the functions of the system, and Go's translation of its error numbers into the ones that `os` knows; clocks; pages of memory; threads, mutexes, and waiting on a word with the system's own calls for it (`WaitOnAddress`, `WakeByAddressSingle`, `WakeByAddressAll`). The oldest Windows is 10: add it to SPEC P52 and §23.1. `os.TempDir` is Go's for Windows. A test program that names `/tmp` is changed to `os.TempDir()` where that changes no output, and has `windows` in its `skip-targets` otherwise.
**Tests:** the test programs of M3 to M12, and the tests of `os`, `time`, `sync`, `thread`.

### 48.3 Paths, the console and the environment
**Port from:** `reference/go/src/path/filepath/path_windows.go`, `os/*_windows.go` (with `commandLineToArgv` of `os/exec_windows.go`), `internal/filepathlite/path_windows.go`, into files of the same names in `std/path/filepath`, `std/os` and `std/internal/filepathlite`.
**Tasks:** drive letters, both kinds of separators, the long and the reserved names, as Go has them; arguments of the program split by Go's rules; the environment; the console in UTF-8 (`SetConsoleCP` and `SetConsoleOutputCP` with 65001 when the program starts).
**Tests:** Go's tests of `path/filepath` and `os` for Windows, ported with what Go's `export_windows_test.go` gives them, under `wine`; a program that prints a text outside ASCII.

### 48.4 The network, processes, random numbers, certificates, time zones
**Goal:** the rest of the layer for Windows.
**Read:** `reference/go/src/net/*_windows.go`, `os/exec_windows.go`, `syscall/exec_windows.go`, `crypto/internal/sysrand/rand_windows.go`, `crypto/x509/root_windows.go`, `time/zoneinfo_windows.go`.
**Files:** `std/runtime/{net,process,random}_libc_windows.vare`, the `_windows.vare` files of `net`, `os/exec`, `time`, `crypto/x509`, their `PORT.md`.
**Tasks:** sockets of Windows; starting a program with Go's way of quoting its arguments; random bytes of the system; the certificates of the system's store; the local time zone as Go reads it from the system; a zone by its name comes from where the port of `time` finds it on every system, and fails as in Go when nothing is there.
**Tests:** the tests of `net`, `net/http`, `crypto/tls`, `os/exec`, `crypto/rand` under `wine`, as far as it has each function: what `wine` lacks is listed as not run, never as passed.

### 48.5 Libraries, every package, the end of the milestone
**Goal:** libraries for Windows, and every package of the library.
**Read:** SPEC §23.3, §22.4, §22.11; step 34.5.
**Files:** `internal/build/{lib.go,windows.go}`, `docs/SPEC.md` (§23.1), `std/README.md`, `docs/GUIDE.md`, `docs/RELEASES.md`, `cmd/varemara/{run,run_test}.go`.
**Tasks:** `-lib` for Windows with MinGW's names: `-lib shared` writes `<name>.dll` and its import library `lib<name>.dll.a`, with `__declspec(dllexport)` at the exported functions of the C; `-lib static` writes `lib<name>.a`. The table of SPEC §23.1 says `.lib` today: change it to these names. The start of step 34.5 in Windows's way: the function `DllMain` of a shared library when a process loads it, and for a static library a function that MinGW's start code calls before `main`; the column of `std/README.md`; strict C and the checked mode through C; version `0.16.2`. Follow step 65.1 for publication.
**Tests:** `varemara test -target windows/amd64 std/...` under `wine`; the tests of `testdata/lib` (step 34.5) for Windows under `wine`.

## M49: Native: Windows

### 49.1 The calling convention of Windows
**Goal:** the x86-64 backend calls and is called in Windows's way.
**Read:** Microsoft's description of the x64 calling convention; SPEC §16.4.
**Files:** `internal/native/amd64/{abi.go,abiwin64.go}`, tests.
**Tasks:** which registers carry arguments and which a function keeps, and the room that a caller leaves for them; chosen by the target, with no byte of a Linux program changed. A struct needs nothing new: Varemara passes it by address (§16.4), and only numbers and pointers cross to C (P23). Windows gives a thread its stack one page at a time, and only when the page below the last one is touched: a function whose frame is larger than a page touches every page of it on the way down, before it uses the frame.
**Tests:** no native program for Windows can be linked before step 49.2, so this step tests without one: a table of signatures with the place of every parameter and result (register or place on the stack), the bytes of small functions as golden files, read with `llvm-objdump`, among them one with a local array of 64 KB; the golden files of Linux. Step 49.2 runs the functions with every kind and number of parameters, called from C and calling C.

### 49.2 Object files of Windows
**Goal:** the native backend builds programs for Windows, linked by MinGW's linker.
**Read:** Microsoft's description of the PE and COFF file formats; step 16.1.
**Files:** `internal/obj/{coff.go,coff_reloc.go}`, `internal/build/windows.go`, tests.
**Tasks:** the format of the system's object files with its relocations and symbols; a native build that MinGW's linker links, with MinGW's start code and with the layer of M48 as it is (`_libc_windows`: the native code calls the functions of the system by the convention of step 49.1).
**Tests:** every test program natively for Windows under `wine`; the functions of step 49.1 called from C and calling C; the object files against `llvm-readobj`.

### 49.3 The executable, written by the compiler
**Goal:** a native build for Windows needs no linker.
**Read:** Microsoft's description of the PE format (the headers, the sections, the import table); SPEC §16.4, §22.12.
**Files:** `internal/obj/pe_exe.go`, `internal/build/windows.go`, tests.
**Tasks:** a `.exe` with its sections, the table of the functions that it takes from the system's libraries (each function under the library of its `//vare:import`, step 48.1), and the entry, without a linker; the same bytes from the same inputs. The choices: a program for the console; the entry is a start function of the runtime that takes the place of MinGW's start code and reads the command line from the system (step 48.3); the room for the stack that MinGW's linker gives (read the number from a file that it linked); a fixed address and no table for moving the image, which is written to `docs/QUESTIONS.md`, since the system likes an image that can move; no section for variables of a thread, because the context is a parameter (§16.4).
**Tests:** every test program without C files built without any other tool (one with C files is still linked by MinGW's linker); a program with a large frame and one that starts threads, since `wine` forgives a stack that real Windows does not; the files against `llvm-readobj`; two builds.

### 49.4 Debuggers, the evidence, release 0.17
**Goal:** the milestone is closed.
**Read:** SPEC §22, §23.5, §25.5; step 36.8.
**Files:** `internal/obj/dwarf`, `scripts/{mutants.sh,smith.sh,evidence.sh}`, `cmd/reqtrace`, `internal/build/checked.go`, `docs/SPEC.md` (§23.5), `docs/BENCHMARKS.md`, `docs/RELEASES.md`, `cmd/varemara/{run,run_test}.go`.
**Tasks:** debug information as MinGW's tools write it: the DWARF sections of M43 in the file of Windows, with their long names in its table of strings; of step 36.8's tasks, the ones that fit a system: the column of `reqtrace`, the random programs natively under `wine`, the mutants of the new files of `internal/obj` and of `internal/native/amd64` with the floor, and `-checked` refused for a native build for Windows (the validator reads the files of Linux only), with the message `the checked mode of the native backend knows programs for Linux on amd64 only; build through C (-backend c), which is checked on every target`, which step 36.8's message becomes too, and SPEC §23.5 with it; the native backend is the default for `windows/amd64`; the times of compiling; version `0.17.0`; tags; publish. Run `scripts/repro-hashes.sh` (step 36.8) as the last change of this step, so that `testdata/repro/linux.sha256` is that of this commit. The validation step 65.1 follows on Linux. Step 50.1 needs a Mac (rule 6 of the part on other systems).
**Tests:** `llvm-dwarfdump --verify` over the test programs built for Windows with `-debug`. Step 65.1 covers the combined release run on Linux and all available targets.

## M65: Validation performance and infrastructure

### 65.1 Incremental development and resumable qualification
**Goal:** keep complete release coverage while shortening feedback between edits. This internal milestone ships with M49, before M50.
**Read:** SPEC §16.2, §18, §22.2–§22.5, §22.11, §22.14 and rules 10 and 14.
**Tasks:** add the validation commands of `docs/VALIDATION.md`, dependency selection, per-group checkpoints, prioritized scheduling, tool and artifact reuse, a bounded queue shared by independent program and package configurations, distributed collection and the M47–M49 batch. Keep the compiler's ordinary build semantics unchanged.
**Tests:** selection, worker and memory budgets, overlapping independent configurations, serial fixtures, invalidation, retry, interruption, evidence scripts, C caching with both compilers, watchdog and shard completeness. Exercise a real quick run and a warm resume. The combined release run covers this step.

#### One-time qualification and integration of M47–M49

1. The clean M47 and M48 commits predate the runner. Their focused checks used the absolute path of this step's `scripts/validate.py` with `-milestone -batch 47` for RISC-V and `-milestone -batch 48` for Windows through C under Wine. Keep their results and target proofs.
2. On 2026-12-28 the branches were pushed and `main` was advanced from M46 through M47 (`v0.16.1`), M48 (`v0.16.2`) and M49 (`v0.17.0`) before full validation finished. The owner chose to retain that history and its tags. M49 includes `step-65.1`. M65 has no separate version.
3. On 2026-12-30 the owner deferred full validation until all planned milestones are developed. The M49 run stopped after 1,029 of 1,046 groups. Keep its logs as partial evidence. Include the M49 fixes in final qualification under rule 14.

---

## M50: macOS

### 50.1 The compiler and its tests on a Mac
**Goal:** `go test ./...` runs on macOS and says truthfully what it could not do there.
**Read:** rule 6 of this part; AGENTS.md; `internal/testutil`.
**Files:** `internal/testutil`, the tests that assume Linux, `scripts/*.sh`, `AGENTS.md` (the section "Commands", for a Mac), `docs/QUESTIONS.md`.
**Tasks:**
1. Build the compiler on the Mac. Go through every test that fails: a test of something that needs Linux (running a Linux program, `qemu`, a tool of GNU) is skipped with a message when the machine is not Linux; everything else is a mistake to fix.
2. The scripts: no command that macOS lacks without a check (`timeout`, `sha256sum`, GNU's `sed`); each says what it needs.
3. On a Mac `gcc` is clang: the variants of the tests are `clang` alone, and the tests say so.
4. The programs for Linux are still built on the Mac, by the native backend and through a cross compiler when one is there, and their hashes compared with `testdata/repro/linux.sha256`, which the last step on Linux wrote for its commit (step 36.8). Compare before this step changes anything else, at that commit: a compiler on a Mac writes the same Linux program as one on Linux (§22.12).
   What a Mac says (macOS 27.2 on arm64, go1.27.3, measured on 2026-12-24 with a compiler that is told that it runs on Linux, `hosttest.LinuxCompiler`): built for arm64 and built for x86-64, the compiler of the commit `a0f3430e` writes the same bytes for `linux/amd64` for the 27 programs of `cmd/mutants/programs.txt` that need no C compiler for Linux (`TestTwoProcessors` of `scripts` asks this of every commit), and for all of the 598 programs of `testdata/run` that do not. Nobody has compared them with Linux yet. This prints `cc921435e1fb3f081135794f4c0142d6226ba52d63804cba21fa3d597631e8ee` when they are the same there, in a clone of that commit with its compiler in `./varemara`:
   ```
   for p in $(cat cmd/mutants/programs.txt); do ./varemara build -backend native $(cat testdata/run/$p/flags 2>/dev/null) -o program testdata/run/$p && echo "$(sha256sum <program | cut -c1-64)  $p"; rm -f program; done | grep -vE ' (3.4-extern|17.2-callback|20.2-layout)$' | LC_ALL=C sort -k 2 | sha256sum
   ```
   The same for `linux/arm64`, which a Mac writes since step 36.4, for the commit `7badb06e` (v0.15.0): the Mac has `0bcf5687970be3398a7a7c5ac27356e2d4175775015e7ab9f945f0c1c9524a9a` for the 27 programs, and nobody has compared it with Linux yet. In a clone of that commit on Linux this prints it when the bytes are the same (the `repro-hashes.sh` of that commit does not run with the bash of macOS, so the Mac took the script of step 50.1 there, as `repro-compare.sh -script` does):
   ```
   scripts/repro-hashes.sh -o hashes linux/arm64 && grep -v '^#' hashes | LC_ALL=C sort -k 2 | sha256sum
   ```
**Tests:** `go test ./...` on the Mac; the entry in `docs/IMPLEMENTED.md` has the list of what is skipped there and why.

### 50.2 The layer over the system's library
**Goal:** `hello`, files, time, memory and threads on macOS through C.
**Read:** SPEC §16.6, §23.1, §23.2; rule 2: Go's `syscall/*_darwin*.go`, `zerrors_darwin_arm64.go`, `ztypes_darwin_arm64.go`, and `runtime/sys_darwin.go` for which functions of the system's library Go calls.
**Files:** `std/runtime/{consts_darwin.vare,types_darwin_arm64.vare,types_darwin_amd64.vare,*_libc_darwin.vare,*_libc.vare}`, `std/c`, `internal/types/directive.go`, `internal/cgen`, `internal/build/darwin.go`, `docs/SPEC.md` (§4.5, §14.1), tests.
**Tasks:**
1. The numbers and the shapes of macOS (step 34.3's files for Darwin).
   What a Mac says (macOS 27.2 on arm64, measured on 2026-12-24):
   - `TestSystemNumbers` of `internal/cgen` compares the constants of the runtime with the headers, and `TestSystemStructs` the structs that it shares with the system: 80 constants have another number there or none, and 9 structs another shape. The lists `numbersOfDarwin` and `shapesOfDarwin` have each one with what macOS has; both are empty when this step is done. A constant whose name is not the one in C is asked about when it stands in `numbersInC`.
   - `uname` writes 1,280 bytes, and `utsname` has 390: called as it is, it writes over the stack. The first byte of the address of a socket is its length, and the family is the second one alone.
   - macOS has two numbers for an operation that is not supported, `ENOTSUP` (45) and `EOPNOTSUPP` (102). `std/os` asks for both, as Go does.
   - `fchmodat` with `AT_SYMLINK_NOFOLLOW` changes a symbolic link there and returns 0, where Linux has `EOPNOTSUPP` (`std/os/system_{linux,darwin}_test.vare` have what the tests expect of each system).
   - The header has `MSG_NOSIGNAL` and does not say since which macOS; it was tried on macOS 27.2 alone, where `send` gives `EPIPE` and no signal. The option `SO_NOSIGPIPE` of a socket, which the header has too, is the other way.
   - `std/c` declares `__errno_location` itself, for `c.Errno`, outside the runtime: it needs a file for each system too.
2. A function of C with `...`. On Apple's arm64 the arguments behind the `...` go on the stack, so a declaration that hides the `...` (the runtime declares `open` with three parameters) calls it wrongly, through C too. A new directive, `//vare:variadic <n>`, stands with `//vare:extern` and says that the `...` of the C function begins behind its first n parameters: the C backend writes the prototype with `...`, and the native backend (step 51.1) puts the other arguments where the system wants them. Give it to `open`, `openat`, `fcntl` and `ioctl` in the layer over a C library, for every system, and change SPEC §14.1, which says today that such a function cannot be called, and the table of §4.5.
3. The functions of the layer over the ones that macOS has: where the error number is found; `stat` in place of `statx`; reading a directory; a socket and a pipe that are made first and get their flags after; random bytes; the clocks; waiting for a child without the call that macOS lacks.
   What a Mac says (macOS 27.2 on arm64, measured on 2026-12-24):
   - macOS 12 has none of `__errno_location`, `accept4`, `eventfd`, `getdents64`, `getrandom`, `pipe2`, `process_vm_readv`, `sigtimedwait` and `statx`. `pipe2` is there from macOS 27 on, so a program that calls it is linked on a new Mac without a warning, also with `-min-os 12.0`, and asks an older system for a function that it lacks. `TestSystemFunctions` of `internal/cgen` compares every function of C that the library declares with the headers; its list `waitsForDarwin` is empty when this step is done.
   - On an Intel processor `stat`, `fstat`, `lstat`, `fstatat`, `opendir`, `readdir`, `statfs` and `fstatfs` are functions of old programs, with other structs; the headers give the ones of today other names for the linker (`fstat$INODE64`). The C of the compiler includes no header, so `fstat` is called wrongly there and works on arm64. A file `*_libc_darwin_amd64.vare` declares `stat64`, `lstat64`, `fstat64`, `fstatat64`, `statfs64` and `fstatfs64`, as Go does (`syscall_darwin_amd64.go`). The functions of directories have no such second name: only `readdir$INODE64` and `fdopendir$INODE64`, which `//vare:extern` takes by these names (SPEC §14.1); Go's linker puts the end there (`cmd/link/internal/ld/macho.go`). `TestSystemNames` of `internal/cgen` asks the headers for both processors.
   - An entry of a directory does not say where the next one is: `d_seekoff` is 0 for each (measured on APFS), and after one read of a short directory the descriptor stands at 2147483647. So the layer (`osGetdents` of `os_libc_darwin.vare`) reads with `getattrlistbulk`, which is public and keeps the position in the descriptor: on macOS 27.2 it gives the names, types and numbers of the files in `/dev/fd`, in `/dev`, on APFS, and in a directory that may be read and not searched, leaves out `.` and `..`, and `lseek` to 0 begins again. The `File` keeps what it has read and `ReadDir(n)` has not given, as Go's does, until it is given, or `Seek` or `Close` drops it (`std/os/dirrest_darwin.vare`); on Linux it stays without memory. Going back in place of that was tried in C and does not work: reading the last block again finds nothing, or other entries, when a file was removed in between (APFS), and a buffer that has room for n entries at most loses entries on ExFAT.
   - A receipt from a socket with no room for a byte gives 0 at once, also without a message; and a message to the own machine is there a moment after it was sent, not at once.
   - Accepted sockets inherit `SO_NOSIGPIPE` from the listener. Setting it again can fail with `EINVAL` when a Unix peer sends data and closes before `accept`. Keeping that descriptor allows the listener to return the queued data.
   - `posix_spawn` ends with `EBADF` when it is told to close a descriptor that is not open. A `write` to a pipe whose reader leaves in the middle gives `EPIPE` and not what went out, in Go too.
   - A path that ends in a slash: `open` of `new/` to make a file fails with `ENOENT` (Linux: `EISDIR`), `mkdir` of `file/` with `ENOTDIR` (Linux: `EEXIST`).
   - `rmdir` of a path that ends in `..` fails with `EINVAL`, and on Linux with `ENOTEMPTY`. Reading the entries of a file that is no directory fails with `EINVAL` too, where Linux has `ENOTDIR`, and so has Go on macOS, since `fdopendir` says it: the layer has to make it `ENOTDIR` (`TestReadDir`).
   - A process whose handler of a signal is taken away while the system hands the signal to another thread is ended: by that signal when the new action is the default one, also for `SIGWINCH` and the others that the system drops, and by `SIGBUS` when it is to ignore the signal (42 of 42 processes of a program in C, on macOS 27.2; with a handler that stays, none of 4 in 920,000 rounds). So the handler of `os/signal` stays for the signals whose default does not end the process, and the one of the CPU profile stays for good (`signalStays` and `profileStays` in `consts_darwin.vare`). `Ignore` after `Notify` is open: a program that is started must find the signal ignored, so the action has to change.
   - `JumpSave` is `setjmp` there, and `Jump` is `longjmp`. `longjmp` sets the signal mask of the thread from the buffer, where `_setjmp` stores none: after a `Fatalf` the mask is whatever lay there. `_longjmp`, which leaves the mask alone, crashes under the thread sanitizer after many jumps.
   - A `write` of 2 GB or more fails with `EINVAL` and writes nothing, so `osWrite` asks for less at a time, as `std/os` does (`maxRW`). `read`, `pwrite`, `send` and `recv` refuse such a number too: `std/internal/netfd` asks for 1 GB of a stream at most (`maxRW`), as Go does (`internal/poll/fd_unix.go`).
4. Building: Apple's clang, `-min-os`, both processors (`-arch`); the sanitizers that it has.
   Strict and checked C use a 32 MiB stack on macOS. This leaves room for the deep nesting tests of `vare/printer` and `vare/types`. With the address sanitizer, strict C uses 64 MiB for the deep values of `fmt` and `encoding/json`. Other address-sanitized C builds use 16 MiB.
5. The waiting of `sync` over the table of mutexes of the C library layer (§16.6), since macOS has no public call for it on the versions of P52.
**Tests:** the test programs of M3 to M12 through C on the Mac, plain, with the sanitizers and with the optimizer; the tests of `os`, `time`, `sync`, `thread`, `mem`.

### 50.3 The library on macOS
**Goal:** every package of `std` passes its tests on macOS through C.
**Read:** rule 2 for `net`, `os`, `os/exec`, `time`, `crypto/x509`, `mime`, `path/filepath`.
**Files:** the `_darwin.vare` files of those packages, `std/crypto/x509/root_darwin.vare`, their `PORT.md`, `internal/build` (the flag `-framework`), `docs/SPEC.md` (§14.2), `std/README.md`.
**Tasks:**
1. Names of hosts through the system's library; addresses of sockets in the shape of macOS.
2. The certificates: the system checks a chain (Apple's Security framework, as Go does), so `SystemCertPool` is what Go makes of it there; `//vare:link -framework Security -framework CoreFoundation`. The flag `-framework <name>` is new: `internal/build` takes it for macOS and iOS and refuses it elsewhere (`LinkFlagRefused`), and SPEC §14.2 gets it.
3. Processes, the directories of a user, the time zones, the types of files by their endings.
   `os.UserCacheDir` becomes `$HOME/Library/Caches`, as in Go (§23.4). `CacheDir` of `std/vare/mod` takes the directory from it and has to be the one of the compiler (`internal/mod`), which stays `$XDG_CACHE_HOME` or `~/.cache` on a Mac (§16.2): it needs a lookup of its own then, or `varemara get` puts the modules where no build looks.
4. The column for macOS in `std/README.md`.
**Tests:** `varemara test std/...` on the Mac through C; TLS to the test server on the loopback address with a certificate that the test trusts; the tests that Go skips on macOS are skipped with Go's reason.

What a Mac says (macOS 27.2 on arm64, measured on 2026-12-25):

- `std/net` uses `getaddrinfo` with the macOS resolver settings. An explicit DNS transport or a cancellation token selects the DNS client that can interrupt a pending lookup. On Darwin, receiving Unix descriptors sets `FD_CLOEXEC` on the received descriptors, and multicast listeners set `SO_REUSEPORT` so two sockets can share a multicast port.
- `std/crypto/x509` evaluates system pools with Security and CoreFoundation. The tests use a fixed certificate chain and trust object, and the HTTP test server exercises TLS and HTTP/2 over loopback. `-strict-c -sanitize` and `-checked` pass the targeted trust tests.
- The loader in Varemara selects the host's Darwin files by default. `TestTypesOfPrograms` and `TestTypesLoad` agree with the Go compiler on the programs they compare.
- `varemara test -backend c std/...` passed all 182 packages that have tests. The `net`, `crypto/x509` and `net/http/httptest` packages also passed through Rosetta.

### 50.4 Libraries, the Intel processor, the end of the milestone
**Goal:** macOS through C is complete.
**Read:** SPEC §23.1, §23.3, §22.4, §22.11; step 34.5.
**Files:** `internal/build/{lib.go,darwin.go}`, `docs/GUIDE.md`, `docs/RELEASES.md`, `cmd/varemara/{run,run_test}.go`.
**Tasks:** `-lib static` and `-lib shared` (`.a`, `.dylib`) with the header and the start of step 34.5 in macOS's way; `-target darwin/amd64` through C, run on the Mac through Apple's translator when it is installed, and built only otherwise; `-strict-c` and `-checked -backend c` on macOS; the evidence script's rows for macOS; the guide's table; version `0.17.1`; tags; publish.
What a Mac says (macOS 27.2 on arm64, Apple's clang 21, measured on 2026-12-24 with small libraries of C):
- A `.dylib` is made with `clang -dynamiclib` (`-shared` does the same). It shows every function that is not `static`, the runtime's too: `-Wl,-exported_symbols_list,<file>`, a file with a name in each line and the `_` in front, leaves the exported ones. Without `-Wl,-install_name,@rpath/<name>` the library has the path that `-o` named, and a program that uses it looks for it there. With it the program needs `-Wl,-rpath,<directory>`, or it ends before `main` ("no LC_RPATH's found", exit code 134). With `-Wl,-reproducible` two builds in two directories are the same bytes.
- Apple's `ar` has no flag `D`, and writes the time of each object file into the library: with `ZERO_AR_DATE=1` in its environment two builds are the same bytes.
- Two static libraries that both have the runtime cannot be linked into one program ("duplicate symbol"). `clang -nostdlib -r program.o -Wl,-exported_symbols_list,<file> -o library.o` hides the names that are not exported, the same bytes each time, and then they can.
- A function with `__attribute__((constructor))` runs before `main` from a `.dylib`, and from a static library when the program uses a function of the same object file, after `-r` too.
- `-lib` of step 34.5, with the flags above in `internal/build/lib.go`, makes the libraries of `testdata/lib` on a Mac: `TestLibraries` passes with clang for both kinds, plain, `-release`, `-sanitize`, `-sanitize-threads` and `-strict-c`, over the layer of step 50.2 (macOS 27.2 on arm64). A program with two static libraries, each with its runtime, gives what both give. `TestTwoLibrariesOnMac` asks this of both kinds, and `TestLibraryOfBothProcessors` makes one library for arm64 and x86-64 with `lipo`. What this asked for besides:
  - `-fno-common` for the C of a library. Apple's clang makes a variable without a value a common one, and the linker with `-r` does not hide those (`runtime_theHeap`); its flag `-d`, which its manual has, is unknown to it.
  - The script of GNU's linker (`--version-script`) and `-no-pie` are not for Apple's; the archive is made with `ar rcs`, since `D` is not known.
  - For the same bytes `-reproducible` and `-oso_prefix`, as a program has them, also in the call with `-r`. From step 33.1 on the C compiler runs in the work directory and gets names such as `./program.c`, so the linker writes the real path of that directory (`/private/var/...`): `-oso_prefix` needs the path without symbolic links. A `.dylib` that is compiled and linked in one command has the name of an object file that clang draws by chance; its C has to be compiled first, as for a program with debug information.
  - `-Wl,-z,now`, which a build with the safety profile or `-stack-limit` has (step 31.6), ends the link with "unknown option". `-Wl,-fixup_chains` does the same there, without a warning, for both processors from macOS 12 on. Without it a program for x86-64 and macOS 12 finds its functions when they are called first, and one for arm64 does not; `-bind_at_load` gives a warning.
- A program that takes a library from a directory of its package (`//vare:link -Llib -lseven`): when the directory has `libseven.dylib` and `libseven.a`, the linker takes the `.dylib`. The program names a `.dylib` as that names itself. With a bare name (what `-o libseven.dylib` gives) it starts only in the directory of the library, and with `@rpath/` nowhere, since `//vare:link` takes no `-rpath` (the program ends before `main` with the exit code 134, "Library not loaded"); both start with `DYLD_LIBRARY_PATH`, and with the whole path for a name no variable is needed. macOS takes that variable from every program that a tool of the system starts, `/usr/bin/timeout` and `/usr/bin/env` too, so a test cannot use it. A library for a newer macOS than the program's is a warning, and one for the other processor is left out with a warning, after which its functions are missing. `TestPackageLibraries` of `internal/build` links both kinds.
- `-target darwin/amd64` and `-target darwin/arm64` build through C on every Mac (`TestBothProcessorsOfMac`), and a program for x86-64 runs on arm64 through Apple's translator. So do the libraries of `testdata/lib`: `TestLibrariesIntelMac` builds both kinds with `-target darwin/amd64`, plain, `-release`, `-strict-c`, `-sanitize` and `-sanitize-threads`, and runs the program of C with each. A compiler for `darwin/amd64` that runs through the translator builds and runs the test programs in the variant `clang` (`TestRun` of `internal/e2e`, built and run with `GOARCH=amd64`, in 33 groups, 21 minutes beside other work): of 656 programs 647 give the output of Linux, 7 are skipped with a reason (`15.1-many`, `20.2-layout`, `24.5-assumed`, `24.5-crypto`, `36.7-assumed`, `36.8-other-assumed`, `36.9-stacks`), and the other two, `25.2-compare` and `30.10-asm-sections`, showed a system call of Linux in a test and a mistake of `obj.WriteMachO`, and pass since. Every thirteenth program (51 of 658) ran through the translator in the other variants too, `clang-release`, `clang-sanitize`, `clang-strict` and, for the 5 of them that start threads, `clang-threads`: all give the output of Linux, and `24.5-assumed` is skipped in two of them; so do `TestStrictRelease` and `TestCheckedRelease` with clang. Not done: the other programs in these variants, and the examples for x86-64; debug information of a static library, whose joined object names object files that are gone after the build; a freestanding program through C, whose object files Apple's linker cannot join.
- For the Intel processor: `clang` takes the C of the test programs, the examples and the packages of tests, with the variants that `TestCompilesVariants` chooses, from a compiler for `darwin/amd64` (`GOARCH=amd64 go test ./internal/e2e -run TestCompiles`, 11 minutes); it was compiled and not run, since the layer of step 50.2 is not there. Through Apple's translator the processor has SSSE3, SSE4.1, SSE4.2, AES and PCLMUL, and neither AVX nor BMI2, so that a program with `-cpu avx2` ends with its message. The address sanitizer works there. The thread sanitizer found a race of two threads in 12 runs of 60, and in 47 of 60 on arm64: the tests with a file `tsan` say less there.
- `GOARCH=amd64 go test <package>` runs the tests of the compiler through the translator, as on a Mac with an Intel processor. `clang` builds for arm64 there too unless it gets `-arch x86_64`, which the build gives it.
- The assembly of a program, `_amd64.s` and `_arm64.s`, is an object file for macOS by `obj.WriteMachO`, linked with C and run, the one for x86-64 through the translator. For arm64 a number that is added to the address in an instruction (`adrp x9, name+8`) stands in an entry of its own in front of the relocation, with 24 bits: more than 8 MB from the name is refused (`NotInMachO`), and so are an address and a distance of 32 bits in data. `16.3-asm`, `17.2-panic` and `36.9-call-keeps` give the output of Linux on arm64 in the six variants of clang (plain, `-release`, `-sanitize`, `-strict-c`, that with `-sanitize`, `-checked`). `NeedMachO` of `internal/testutil` skipped them until then, and has nothing to skip any more. For step 51.1 this is the object file without what the native backend needs besides: debug information, and functions of C without a definition in the file that are read as data (through the table of the loader).
- What the native backend writes for x86-64 runs through the translator too, when it calls no system: the tests of `internal/native`, and the freestanding programs of `internal/build` (`TestFreestanding`, `TestFreestandingInit`, `TestFreestandingThreads`), are written as object files for macOS by `obj.WriteMachO`, linked with a start in C, and give the results that they give on Linux.
- One command of the documents for users is GNU's alone: `/usr/bin/time -f "..."` in `docs/GUIDE.md` ("What the history costs") ends on a Mac with `illegal option -- f`, and nothing is measured. `/usr/bin/time -l varemara test ...` is the one there: the time is in its first line, and `maximum resident set size` is the peak in bytes, not KB. `sha256sum -c` of SPEC §22.13 is in step 51.3.
**Tests:** the library tests of step 34.5 on the Mac; every test program for both processors.

`scripts/evidence.sh -only "macos-c macos-intel"` passes on Apple silicon. The full `macos-c` row checks the SDK, libraries, strict and checked C, and `std/...`. The `macos-intel` row builds both CPU targets and checks the Intel libraries. The test binary runs through Rosetta where it is installed.
Apple’s thread sanitizer suppresses `SIGPROF` from `ITIMER_PROF`. A standalone C program received 23 samples in 250 ms of CPU time and zero with `-fsanitize=thread`. The `43.4-thread-profile` test keeps the other macOS C variants, and the optimized build preserves the runtime thread entry frame so the profiler can identify worker samples.

## M51: Native: macOS

### 51.1 Object files of macOS, and the first native programs
**Goal:** the arm64 backend of M36 builds programs for a Mac, linked by the system's linker.
**Read:** SPEC §16.4, §23.1; Apple's description of its arm64 calling convention (where it differs from the common one: a register that is the system's, and arguments of a function with `...`, which go on the stack); Apple's headers for the file format (`mach-o/loader.h`, `mach-o/arm64/reloc.h`) under the SDK.
**Files:** `internal/obj/{macho.go,macho_reloc.go}`, `internal/native/arm64/darwin.go`, `internal/build/darwin.go`, tests.
**Tasks:**
1. Object files in the format of macOS: sections, symbols with the leading `_`, the relocations of arm64, the mark of the system and its version.
2. The backend for `darwin/arm64`: no use of the register that the system keeps; a call of a function of C with `//vare:variadic` (step 50.2: `open`, `fcntl`, `ioctl`) passes the arguments behind the `...` on the stack. The layer is the one of step 50.2; there is no layer of system calls.
3. `varemara build` natively on the Mac: object files, linked by `clang`.
**Tests:** the object files against `otool` and `llvm-objdump`; every test program natively on the Mac, with the output of the C backend; the functions with `...` with arguments that show a wrong place.

### 51.2 The executable, written and signed by the compiler
**Goal:** a native build on a Mac needs no linker and no other tool.
**Read:** SPEC §16.4 (the Linux executable), §22.12; Apple's `mach-o/loader.h`, and its open source of the code signature's format; Go's `cmd/link/internal/ld/macho.go` and `cmd/internal/codesign` under `reference/go` for the method (name them in `NOTICE` when code is ported).
**Files:** `internal/obj/{macho_exe.go,macho_sign.go}`, `internal/build/darwin.go`, tests.
**Tasks:**
1. An executable for macOS: the commands for the loader, the library of the system that it needs, the functions that it takes from that library, which the loader fills in from the older table of names that every macOS of SPEC P52 reads (`LC_DYLD_INFO_ONLY`, as Go's linker writes it), the entry, the version of the system.
2. The signature that macOS asks of every arm64 program: the kind without an identity ("ad hoc"), which is hashes of the pages of the file and needs no key. This is not signing with the owner's identity, and nothing of step 51.2 touches one.
3. The same bytes from the same inputs (§22.12): the identifier in the file is a hash of its content.
4. A program that uses C or frameworks is still linked by `clang`.
5. Without `clang` there is no `threads.c` (§16.5), which tells the runtime the sizes of a mutex and of a condition variable and starts a thread. For macOS the two sizes are constants of `types_darwin_<processor>.vare`, and the function that a new thread starts in is written in Varemara and exported; a test through C compares the constants with `sizeof`.
What a Mac says (macOS 27.2 on arm64, measured on 2026-12-24): a program without the command `LC_UUID` is ended before it starts (`missing LC_UUID load command`, exit code 134) when its `LC_BUILD_VERSION` names an SDK of 26.0 or later, and runs when it names 12.0 or 15.0. So the executable gets one, made of its content like the identifier of task 3.
**Tests:** the executables against `otool -l`, `codesign -v`; every test program built without any other tool and run (the loader of the system refuses a file that is wrong); two builds, the same bytes; the time of `varemara build` of `hello` this way and through `clang`, written into `docs/BENCHMARKS.md`.

### 51.3 Vectors, the cache, and what built it
**Goal:** the rest of a native compiler on a Mac.
**Read:** SPEC §5.4, §16.2, §22.12; steps 36.7, 32.2 and 32.4.
**Files:** `std/cpu/cpu_darwin.vare`, `internal/build`, `scripts/{build.sh,release.sh}`, tests.
**Tasks:** `cpu.Has` asked of the system by name; the vector programs four ways on the Mac; the cache in the directory that macOS has for it; `scripts/build.sh` and `scripts/release.sh` build the compiler for `darwin/arm64` too, the same bytes from Linux and from the Mac; `varemara version -v` on a Mac.
What a Mac says (macOS 27.2 on arm64, go1.27.3, measured on 2026-12-24 with the command of step 32.2 before `scripts/build.sh` was there):
- Two clones of a commit in two directories give the same bytes for `darwin/arm64`, `darwin/amd64`, `linux/arm64` and `linux/amd64`. For Linux to compare, `cmd/varemara` of the commit `a0f3430e`, in a clone with the tag `v0.11.2`, has the SHA-256 `9f88719026e35bb21ffb022c4246c2d30a26df159f5f4e56c1d504a9648022ef` for `darwin/arm64` and `01b195a03ee2efe39ba61e16b20a8ca860d06465cb022119bcbc24953a53058b` for `linux/amd64`. Nobody has compared them yet.
- The bytes depend on the tags of the clone: `-buildvcs=true` writes the version of the module, which is `v0.11.2` where the tag of the commit is there and `v0.0.0-20261224043507-a0f3430e0486` where it is not. Two machines that compare need the same tags, and the same version of Go.
- With `-buildid=` the file for macOS still has an `LC_UUID` (Go's linker takes a hash of the file), which macOS asks for (step 51.2), and the one for `darwin/arm64` has a signature that `codesign -v` accepts. The one for `darwin/amd64` has none, and runs through Apple's translator.
- `sha256sum -c SHA256SUMS`, the command of §22.13, ends with 0 on a Mac when the file is empty or has no hash in it, where GNU's fails. `shasum -a 256 -c SHA256SUMS` fails for both files there, so that is the command that `docs/RELEASING.md` (step 32.4) gives to somebody on a Mac, and a script calls `sha256_check` of `scripts/portable.sh`.
**Tests:** the tests of M24 and M25 on the Mac; the release script's two builds; the compiler for macOS that Linux built is, byte for byte, the one that the Mac built.

### 51.4 Debuggers, profiles and signals on a Mac
**Goal:** the tools and the additions of M37 to M45 work on a Mac as on Linux.
**Read:** SPEC §24.6, §25.5, §25.6; steps 40.5, 41.6 and 43.1 to 43.5.
**Files:** `internal/obj/dwarf`, `internal/obj/macho*.go`, `std/runtime/{profile,call}_*_darwin*`, `std/os/signal`, tests.
**Tasks:** debug information in the executables of macOS, where `lldb` looks for it; the CPU profile with the timer of macOS; `os/signal` over the layer of step 50.2; the piece of assembly for `reflect.Value.Call` with Apple's convention; `varemara fmt`, `vet`, `doc`, `lsp`, `play`, `get` and fuzzing pass their own tests on the Mac.
What a Mac says (macOS 27.2 on arm64, measured on 2026-12-24): the limit of the playground on the memory of a program (SPEC §25.9), `sh -c 'ulimit -v 524288; exec "$0"'`, is refused there (`cannot modify limit: Invalid argument`), so the program runs without one and the message stands at the head of its output. `ulimit -v` counts addresses, and a process has 489 GB of them when it starts; `ulimit -d` and `ulimit -m` take nothing. A limit counted from there holds, for each process: `ulimit -v $(($(ps -o vsz= -p $$) + 524288))` stops an arm64 program at 512 MB, by `malloc` and by `mmap`. It does not hold a program for x86-64 under Apple's translator, and the address sanitizer cannot start under it. `memory_limit` of `scripts/portable.sh` is this command. An Intel processor was not asked.
**Tests:** the `lldb` scripts of M43 on the Mac; the tests of M40 to M45 there, natively and through C.

### 51.5 The evidence on a Mac, release 0.18
**Goal:** the milestone is closed, and the native backend is what a Mac uses when nothing is said.
**Read:** SPEC §22, §23.5; step 36.8.
**Files:** `scripts/evidence.sh`, `docs/qualification/*`, `docs/BENCHMARKS.md`, `docs/GUIDE.md`, `docs/RELEASES.md`, `cmd/varemara/{run,run_test}.go`.
**Tasks:** the native backend is the default for `darwin/arm64`; the random programs and the mutants of `internal/obj`'s new files on the Mac; `scripts/evidence.sh` on the Mac with its rows; the encodings of arm64 once more against Apple's assembler as one more tool; the times of compiling on the Mac; version `0.18.0`; tags; publish.
What a Mac says (macOS 27.2 on arm64, measured on 2026-12-24) of the limits that `anomaly_test.go` (step 33.1) sets: too little memory needs the limit of step 51.4, counted from the size of the process (under 1 GB more a program of Go ends with `runtime: out of memory`, and `go build` of the compiler too; under 3 GB it works). `ulimit -f 8` is 8 KB in `bash` and in the `sh` of macOS, and 4 KB in `dash` and `zsh`, which count blocks of 512 bytes. A program of Go that goes past it gets the error `file too large`, as on Linux; one of C, such as `clang`, is ended by the signal `SIGXFSZ`.
**Tests:** all tests on the Mac, natively and through C.

## M52: iOS

### 52.1 The targets, and programs in the simulator
**Goal:** every test program runs in the iOS simulator, through C.
**Read:** SPEC §23.1, §23.5; `xcrun --help`, `xcrun simctl help spawn`.
**Files:** `internal/build/ios.go`, `internal/testutil/simulator.go`, `std/runtime/*_libc_ios.vare`, tests.
**Tasks:**
1. `ios/arm64` and `ios-simulator/arm64`: the clang and the files of the system that `xcrun --sdk iphoneos` and `--sdk iphonesimulator` name, `-min-os`. Without Xcode the error says so.
2. What iOS has differently from macOS in the layer, by Go's `_ios.go` files.
3. The runner for the simulator (`internal/build/runner.go`): `xcrun simctl spawn booted <program>`. The simulator must be running: the runner starts the first available iPhone with `xcrun simctl boot` and waits with `xcrun simctl bootstatus`. A variable of the environment reaches the program only under a name that starts with `SIMCTL_CHILD_`: the runner passes the ones that the tests set (`VAREMARA_PRINT_FD` and the others of SPEC §16.1) that way. With no simulator running, the tests build and do not run, and say which command starts one.
**Tests:** every test program that does not import `os/exec`, in the simulator, as the variant `ios-simulator`; a build for `ios/arm64` of each, which is checked with `otool` for its system and version and not run.

### 52.2 The library on iOS
**Goal:** every package of `std` passes its tests in the simulator, or says why not.
**Read:** rule 2: Go's `_ios.go` files, and its tests' skips for iOS.
**Files:** the `_ios.vare` files of `os`, `os/exec`, `time`, `net`, `crypto/x509`; their `PORT.md`; `std/README.md`.
**Tasks:** starting a program fails with the tag `Unsupported` of `exec.Cmd.Start` (SPEC §23.4), in a file for iOS, as step 46.2 does it for WebAssembly: the tag exists only in a build for such a system; the directories of the app's own box; the time zones as Go finds them on iOS; names of hosts and certificates as on macOS; the column for iOS in `std/README.md`.
**Tests:** `varemara test -target ios-simulator/arm64 std/...`; the tests that Go skips on iOS are skipped with Go's reason.

### 52.3 A library for an app, through C and natively
**Goal:** SPEC §23.3 for iOS.
**Read:** SPEC §23.3; steps 34.5 and 51.1.
**Files:** `internal/build/{lib.go,ios.go}`, `internal/obj/macho.go`, `scripts/xcframework.sh`, tests.
**Tasks:**
1. `-lib static` for both targets, with the header. A shared library is not built for iOS: `-lib shared` there is the error `-lib shared is not available for ios: an app links a static library`.
2. Natively: the object files of step 51.1 with the mark of iOS or of the simulator, put into the library with Apple's `libtool -static`; Xcode's linker does the rest.
3. `scripts/xcframework.sh <directory of the package> <name>` builds `lib<name>.a` for both targets and lets `xcodebuild -create-xcframework` put them, with the header, into `<name>.xcframework` in the current directory.
**Tests:** a small C program that links the library for the simulator and calls it from two threads, through C and natively; the marks of the system in both libraries; the script.

### 52.4 An app
**Goal:** somebody with an iPhone can see Varemara in an app.
**Read:** rule 4 of this part.
**Files:** `examples/ios/` (the library is `examples/applib` of step 35.5; an app in Swift with one screen that calls it through the header; an Xcode project; `build.sh`; `README.md`), `examples/README.md`.
**Tasks:**
1. The project links the `xcframework` of step 52.3. `build.sh` builds the app for the simulator (`xcodebuild` without signing), installs it on the first iPhone that `xcrun simctl list devices available` names, and starts it (`xcrun simctl install`, `xcrun simctl launch --console-pty`, which gives the test what the app prints). The app prints each text that it shows, in a line that starts with `screen:`.
2. `README.md`: what the owner does to run it on a phone (choose their team in Xcode, which signs it), and that nothing here holds or asks for that identity.
**Tests:** `build.sh` in the simulator, with the lines `screen:` that the app printed compared with a golden file. The entry in `docs/IMPLEMENTED.md` says that the app was not run on a phone.

### 52.5 Release 0.19
**Goal:** every target of SPEC §23.1 is built and tested as far as a machine can.
**Read:** SPEC §23, §22.1.
**Files:** `docs/GUIDE.md`, `docs/AI_GUIDE.md`, `std/README.md`, `docs/SPEC.md` (§19), `docs/RELEASES.md`, `docs/qualification/README.md`, `cmd/varemara/{run,run_test}.go`.
**Tasks:** the table of §23.1 in the guide with what was tested where (a device, the emulator, the simulator, a Mac), and what was only built; `scripts/evidence.sh` on the Mac with a row for every target; SPEC §19 with what is still open; version `0.19.0`; tags; publish. This ends the original target plan. The C project work below follows the integrated M52 alpha.
**Tests:** all tests on the Mac. What a Mac cannot run (Android without a device, Windows, RISC-V, a Linux program) is a row "not done" of `scripts/evidence.sh`, with its reason, and the entry of the step lists those rows.

---

## M66: Sources and C translation units

Start after step 52.5. M66 and M67 are internal milestones included in M68. Work in the order below. Use the same typed and lowered program for both backends. Preserve native output and keep the existing C path available for comparison until step 71.4.

**Checks throughout M66–M71.** Follow rules 9–14. For each changed rule in SPEC §§16 and 22 add focused tests with `// covers:`, regenerate the list with `go run ./cmd/reqtrace list` and remove an `open.tsv` entry only with passing evidence for its backend. Review changed goldens and capture listed proofs under rule 11. Compare observable results with golden output and the native and existing C builds where supported. Exercise warnings as errors, sanitizers and optimized code on the affected fixtures. Record unavailable tools and targets. Keep broad qualification deferred under rule 14.

### 66.1 Measure the existing C backend

**Goal** Establish reproducible comparisons for compilation and execution before changing the writer.

**Read** SPEC §§7.1, 16.1–5, 16.8, 21 and 22.12, plus `docs/VALIDATION.md`.

**Files** `internal/build/timings.go`, `scripts/`, `scripts/README.md`, `testdata/` and a new `docs/C-PERFORMANCE.md`.

**Tasks** Pin the pre-migration compiler commit and fixed inputs. Include a tiny program, `examples/service`, `examples/http` and deterministic CPU, allocation, parsing and cross-package call workloads from `testdata/bench/` or new fixtures. Freeze the runtime workload list and inputs before timing. Use a prebuilt compiler. Measure a cold build with an empty private object cache, an unchanged warm build, one private body edit, one shared header change and a clean release. Drive the header change by editing a shared Varemara type. Time generated binaries separately on fixed inputs with verified outputs. Record wall time, generation, compilation, link, object counts, peak memory for the process tree, binary size and runtime. Include standalone CMake builds from M68.

**Tests** Check the measurement parser, cache resets, edit isolation, bad outputs and failed runs. Hold hardware, compiler versions, target, flags, job budget and inputs fixed. Interleave at least seven measured pairs after warm-up, report medians and dispersion, and rerun inconclusive comparisons on an idle host. Time competing runs serially to avoid contention. Keep raw samples and benchmark versions with the report. Steps 69.5 and 70.4 set provisional budgets before measurement. Record any proposed change and its reason under rule 9.

**Proof** `66.1-baseline.txt` records the pinned reference and a complete baseline table including build and runtime measurements.

### 66.2 Give every selected source a stable output path

**Goal** Derive a deterministic file list from the package loader, including a file with no reachable code.

**Read** SPEC §§6, 15, 16.2, 16.8, 21, 25.5 and 25.7.

**Files** `internal/build/`, `internal/source/`, `internal/lower/`, `internal/cgen/`.

**Tasks** Carry the selected source list and original identities separately from reachable functions. Implement the paths of §16.8, reserve support names, and define escaping and collision handling. Keep build roots, temporary names and traversal order out of identities. Map user-supplied C files separately from generated ones.

**Tests** Compare complete path lists for ordinary and test builds, build constraints, platform suffixes, same basenames, local replacements, case collisions, non-ASCII names and type-only files. Reject traversal and conflicting destinations. Repeat from a different root with shuffled inputs.

### 66.3 Assign each definition to one file

**Goal** Give every reachable definition a unique owner while preserving the program's order of effects.

**Read** SPEC §§5.3, 6, 9, 14, 16.5–6, 16.8, 21 and 24.6.

**Files** `internal/lower/`, `internal/cgen/`, `testdata/run/`.

**Tasks** Map declarations, generic instances, methods, function literals, constant data and compiler-created helpers back to an owning unit. Plan the startup sequence, runtime tables, type identities, exported symbols and cross-unit references. Check the plan for missing and duplicate definitions before writing files.

**Tests** Exercise a generic called from two packages, shared globals and their addresses, closures, reflection, initialization with side effects, `init` across files, dead code and duplicate symbols. Compare initialization traces and symbol ownership under reordered discovery.

### 66.4 Derive the headers from actual uses

**Goal** Share declarations without copying the entire program's type table into each unit.

**Read** SPEC §§5, 14, 16.5, 16.8, 21 and 22.11.

**Files** `internal/cgen/` and its `testdata/`.

**Tasks** Compute which declarations need complete types. Emit forward declarations and guarded public and private headers in dependency order. Separate file-local declarations, cross-unit symbols and the existing external library ABI. Keep runtime layouts and the declarations for foreign functions consistent.

**Tests** Compile each header alone, twice and in varying include orders. Cover mutually recursive pointers, by-value dependencies, arrays, function pointers, vectors, multi-result signatures and opaque foreign types. A private implementation edit must leave unrelated headers byte-identical.

---

## M67: Readable C11

### 67.1 Keep source names and format the generated C

**Goal** Make functions and data easy to locate and review in a diff.

**Read** SPEC §§5, 6, 14, 16.5, 16.8 and 21.

**Files** `internal/cgen/`, `internal/cgen/testdata/`.

**Tasks** Add a scoped C writer for declarations, expressions and blocks. Preserve source identifiers where valid and existing linker names everywhere. Give generated values names based on their role, with function-local disambiguation. Group prototypes, data and functions predictably.

**Tests** Read small paired source and C goldens for shadowing, keywords, unnamed results, imports with the same basename and generic names. Check an unrelated edit does not rename locals or reformat other files. Compile the examples with warnings as errors.

### 67.2 Express control flow and values directly

**Goal** Remove avoidable temporaries, casts and jumps while preserving evaluation order.

**Read** SPEC §§7–11, 16.5, 16.8, 21 and 22.6.

**Files** `internal/cgen/func.go`, `internal/cgen/`, `internal/rewrite/`, `docs/qualification/REWRITES.md` and `testdata/run/`.

**Tasks** Recover structured branches and loops from known lowered shapes. Use explicit sequencing when C could evaluate operands in a different order. Preserve checks, lifetimes, context copies, cleanup and nonlocal exits. Keep a direct rendering of unrecognized flow. Register and prove any new semantic rewrite under §22.6.

**Tests** Review goldens for loops with `continue`, nested switches, jumps, short circuits, arithmetic conversions and value returns. Compare traces for side-effecting arguments, aliasing, panics, `defer`, `cant`, `grows` and routes under plain, sanitized and optimized C.

### 67.3 Preserve comments and source positions

**Goal** Support both maintainers reading C and users debugging Varemara.

**Read** SPEC §§4, 16.5, 16.8, 21 and 25.5.

**Files** `internal/source/`, `internal/parser/`, `internal/lower/`, `internal/cgen/` and `internal/build/debug_test.go`.

**Tasks** Carry comment associations and origin spans through lowering without changing native semantics. Emit safe comments, a relative file and span map and optional line directives. Coalesce redundant directives only when the line and filename stay correct.

**Tests** Read both forms of the same golden. Include comments with `*/`, trailing backslashes, directives, quotes, Unicode and repeated generic instantiations. Exercise a compiler diagnostic, a debugger location and a sanitizer report, then compare output from relocated roots.

### 67.4 Compile and link the per-source files together

**Goal** Demonstrate separate compilation end to end before exposing a command.

**Read** SPEC §§6, 12, 14, 16.5–6, 16.8 and 21.

**Files** `internal/cgen/`, `internal/build/`, `internal/testutil/` and `testdata/run/`.

**Tasks** Emit one translation unit per selected source. Emit named support units for synthesized work only. Build units independently using an internal test path. Link in stable order. Keep the legacy writer available for differential testing.

**Tests** Assert a bijection between selected sources and translated units. Inspect the files for misplaced bodies, duplicate definitions, textual inclusion and accidental global headers. Build and run a multi-package fixture with generics, threads, C interop and initialization. Exercise a type-only unit and reordered link inputs.

**Proof** `67.4-units.txt` shows a small multi-file input, its complete generated files, separate compilation commands and matching output.

---

## M68: Independent C projects

### 68.1 Collect the complete source tree

**Goal** Make all program-specific inputs available after the export leaves the checkout.

**Read** SPEC §§13–14, 16.5–8, 17.1, 21, 23 and 25.7, plus `NOTICE`.

**Files** `internal/build/`, `internal/asm/`, `internal/cgen/`, `std/`, `NOTICE`, `third_party/` and `testdata/`.

**Tasks** Collect the selected runtime, standard library, dependencies, foreign adapters, local C and headers, embedded data and notices. Handle nested local includes. Provide editable target-assembler source or a tested source fallback for required assembly. Keep project files separate from documented system and external library prerequisites. Make required support and notice text available to an installed compiler. Report unsupported inputs at their origins.

**Tests** Export from an installed compiler with a local dependency, a nested include, a foreign call, assembly and embedded data. Compare results with the original build. Check notices, missing inputs and collisions. Inspect the tree for absolute checkout references, precompiled objects and missing sources.

### 68.2 Write a relocatable build recipe

**Goal** Build the project with ordinary C tools and no Varemara-specific build step.

**Read** SPEC §§13–14, 16.1, 16.5, 16.8, 21, 22.12 and 23.1.

**Files** `internal/build/` and project goldens under `internal/build/testdata/`.

**Tasks** Write `sources.json`, `CMakeLists.txt` and a short build README. Derive a single per-unit flag and link policy usable by CMake and the compiler driver. Cover executable and library outputs, public headers, target features, baseline CPU checks, thread flags, protected optimization settings and system dependencies. Use relative inputs and quote paths for each output format. Select target SDK and library locations at configure time. Require no dependency downloads or separate generator at build time.

**Tests** Read a minimal complete project golden. Configure and build in paths with spaces, move the source tree and configure again. Check flags per unit against §16.5 and test missing SDKs, libraries and headers. Link an external C caller to an exported library and compare the ABI and results.

### 68.3 Add the transpile command

**Goal** Let a user export an editable project safely with `varemara transpile -o out .`.

**Read** SPEC §§16.1–3, 16.8, 21, 23.1 and 25.7.

**Files** `cmd/varemara/`, `internal/build/` and CLI tests.

**Tasks** Add help, target and module selection, `-lib`, `-line` and applicable C build options. Document the accepted combinations and reject execution, native-only options and unsupported modes. Generate into a temporary sibling and publish only a complete tree. Protect source directories, existing edits and symlink destinations. Make `-keep` and `transpile` distinct in help.

**Tests** Cover help, default directory, explicit target, library and line mapping. Exercise missing output, invalid flags, nonempty destinations, path escapes, a destination created during export, write failures and interruption. Verify cleanup and that a second export cannot replace edits.

### 68.4 Prove independence and publish the export feature

**Goal** Show a maintainer can keep working on the exported project after removing the Varemara toolchain.

**Read** SPEC §§7.1, 16.8, 18, 21 and 23, and rule 14.

**Files** `internal/e2e/`, `testdata/`, `scripts/`, `README.md`, `docs/{GUIDE,AI_GUIDE,RELEASES}.md`, `cmd/varemara/` and `cmd/varecheck/`.

**Tasks** Add an isolated build fixture that receives only the exported directory, documented build tools, SDK and external libraries. Keep the checkout, Go, Varemara, caches and network unavailable to that build. Document export, build, edit and rebuild. State platform limits and the current migration stage. Prepare the 0.20.0 alpha including M66 and M67.

**Tests** Move the project, configure and build offline, then compare stdout, stderr, status and library calls with the original. Edit a C function, rebuild and verify the new result without re-export. Exercise a small app, a standard-library-heavy app and a library. Record the tools and targets actually run.

**Proof** `68.4-standalone.txt` shows the small fixture's inventory, isolated tool list, clean build, original result, C edit and changed result.

---

## M69: Fast C builds

### 69.1 Use one generation pass for compiler builds

**Goal** Compile the same units that the driver retains for inspection.

**Read** SPEC §§14, 16.1–3, 16.5, 16.8, 21, 22.9, 22.12 and 25.5.

**Files** `internal/build/{build,cc,cfiles,glue,manifest,stackusage,timings}.go`, `internal/cgen/` and `internal/testutil/`.

**Tasks** Consume the plan of M66 and the policy of M68 directly, without invoking CMake. Assign stable paths to generated, foreign and support sources and their objects. Use one emission for compilation and `-keep`. Carry per-file identity into debug information, manifests and stack reports. For stack reports collect the frame sizes for every unit, rebuilding any cached object whose frame sizes are missing. Keep the new path internal until 69.5.

**Tests** Count generator invocations. Compare every kept source and header with the bytes consumed by the C compiler. Verify filenames, diagnostic positions, link order, library exports, same-basename objects, cross-unit stack limits and clean failure with several units.

### 69.2 Bound concurrent C compilations

**Goal** Reduce wall time on multicore machines without exceeding the caller's resource budget.

**Read** SPEC §§16.1–2, 16.8, 21 and 22.12, plus the scheduling section of `docs/VALIDATION.md`.

**Files** `cmd/varemara/`, `internal/build/`, `internal/testutil/` and the validation worker integration in `scripts/`.

**Tasks** Add `-j N` for C builds. Use a bounded queue with a CPU and memory budget shared with surrounding test jobs when present. Limit queued work, respect cancellation and reap subprocesses. Retain deterministic reporting and link ordering without holding all output in memory.

**Tests** Instrument concurrent workers and peak memory. Compare one job, several jobs, a low memory budget and nested validation jobs. Test invalid bounds, multiple failures, a stalled compiler and cancellation. Check deterministic diagnostics and artifacts and absence of surviving jobs.

### 69.3 Reuse unchanged C objects across builds

**Goal** Avoid recompiling unchanged application, runtime and library files, including across programs when their inputs match.

**Read** SPEC §§16.1–2, 16.5, 16.8, 21, 22.4 and 22.12.

**Files** `internal/build/{cache,cc,cfiles}.go`, `internal/build/` and `cmd/varemara/`.

**Tasks** Introduce a versioned object cache. Include the actual toolchain, ABI, target, flags, relevant environment, sysroot and transitive headers in reuse decisions. Track include search order, missing earlier candidates and generated headers. Bypass reuse for untracked dependencies or nondeterministic inputs. Verify integrity, publish atomically and honor cache modes, cleanup and expiry. Keep this independent of the development validation cache.

**Tests** Check true hits and misses across cold and warm invocations, changed compilers, SDKs, include order, newly shadowed headers, environment, CPU options, sanitizers and build modes. Exercise concurrent writers, corruption, interruption, a read-only cache, local cleanup and checked and uncached builds.

### 69.4 Limit invalidation and expose build costs

**Goal** Reuse unrelated objects after an edit to one private function.

**Read** SPEC §§16.2, 16.8, 21 and 22.12 and step 66.1.

**Files** `internal/build/`, `internal/cgen/`, `cmd/varemara/` and `docs/C-PERFORMANCE.md`.

**Tasks** Remove incidental global numbering and unstable header content from cache inputs. Key the link on actual objects, libraries and ordered flags. Report generation, lookup, compilation and linking wall times and unit counts under `-timings`. Track cold, warm and edit costs in the benchmark driver.

**Tests** A warm build invokes no C compilation for reusable inputs. A private body edit with unchanged interface and dependencies rebuilds only its unit. A type layout change rebuilds its transitive consumers. Check added and deleted sources, link-only changes and a second application sharing `std`. Compare each incremental result with a clean build.

### 69.5 Switch ordinary C builds after measurement

**Goal** Make the per-source layout the default for ordinary C builds, runs, tests and sanitizers.

**Read** SPEC §§7.1, 15, 16.8, 18, 21, 23 and 25.5, steps 66.1 and 69.4 and rule 14.

**Files** `internal/build/`, `internal/e2e/`, `cmd/varemara/`, `cmd/varecheck/`, `docs/{GUIDE,AI_GUIDE,C-PERFORMANCE,RELEASES}.md`.

**Tasks** Compare the ordinary C path against the pinned baseline. Proposed limits for the median end-to-end development builds of each of `examples/service` and `examples/http` are 90% of baseline cold time, 25% of baseline unchanged time and 50% of baseline private-edit time. Keep tiny-program cold cost within 100 ms of baseline and stay within the worker memory budget. Investigate missed limits and repeat comparisons before switching. For alphas follow O59 and report every miss as outstanding work. Publish the measurements, document flags and prepare the 0.21.0 alpha. Keep release, strict and checked modes on their existing paths.

**Tests** Run the focused comparison on fixed inputs with caching enabled and disabled. Exercise `build`, `run`, `test`, `-lib`, `-keep` and both sanitizer modes on applicable fixtures. Verify the native default and remaining legacy modes are unchanged.

**Proof** `69.5-builds.txt` records tool versions, budgets, medians, variability, peak memory, unit counts and clean versus incremental output comparisons.

---

## M70: Fast release programs

### 70.1 Build optimized units with the right flags

**Goal** Give release builds the multi-file layout while retaining each unit's compilation constraints.

**Read** SPEC §§5.4, 7.1, 16.5, 16.8, 21, 22.9 and 23.

**Files** `internal/build/`, `internal/cgen/` and `internal/e2e/`.

**Tasks** Use the policy from 68.2 on the internal release path and in exported projects. Classify generated helpers by the restrictions of their callers. Keep ordinary release code at `-O2` and the §16.5 exceptions intact. Preserve the baseline CPU probe, supported compiler workarounds, ABI, SIMD dispatch and stack reporting across objects.

**Tests** Capture the actual compile and link arguments for mixed workloads. Compare scalar and vector results, CPU selection, checked arithmetic, floating-point edge cases, CRC and representative library outputs. Ensure the driver and CMake agree on the flags that affect semantics.

### 70.2 Add optional link-time optimization

**Goal** Offer cross-file optimization where the target compiler and linker support it.

**Read** SPEC §§13–14, 16.1, 16.5, 16.8, 21, 22.4 and 22.9.

**Files** `cmd/varemara/`, `internal/build/`, CMake writer and cache tests.

**Tasks** Add `-release -lto` to the C path and export. Probe compilation and final linking for the target. Exclude restricted objects, including `std/crypto` and baseline feature detection, from optimization across units. Account for linker, plugin, flags and memory in caching and scheduling. Reject unsupported modes before building the program.

**Tests** Compare on and off for a hot cross-file call, an exported library and a mixed eligible and excluded build. Check failure diagnostics for missing support, incompatible requested options, checked mode and unavailable stack information. Verify cache separation and preserved exported symbols.

### 70.3 Tune measured runtime costs

**Goal** Recover cross-unit performance without making the source tree harder to maintain.

**Read** SPEC §§7.1, 16.5, 16.8, 21 and 22.6 and the baseline from 66.1.

**Files** `internal/cgen/`, `internal/build/`, `internal/rewrite/`, `docs/qualification/REWRITES.md` and `docs/C-PERFORMANCE.md`.

**Tasks** Profile the fixed workloads first. Investigate call overhead, aggregate copies, aliasing barriers and missed optimizations. Restrict changes to demonstrated costs. Keep source function bodies in their owning units and one address for each function value. Record effects on clean and incremental build time, peak memory, runtime and size for each candidate. Prove any new rewrite before retaining it.

**Tests** Add a focused correctness case for each change. Compare results with the unmodified path, both C compilers where available and native builds. Include function pointers, indirect calls, module boundaries and the readability goldens. Remove changes without reproducible benefit.

### 70.4 Switch release builds after measurement

**Goal** Demonstrate faster execution and preserve development build gains independently.

**Read** SPEC §§7.1, 16.8, 18, 21 and 23, steps 66.1 and 69.5 and rule 14.

**Files** `internal/build/`, `internal/e2e/`, `cmd/varemara/`, `cmd/varecheck/`, `docs/{GUIDE,AI_GUIDE,C-PERFORMANCE,RELEASES}.md`.

**Tasks** Compare default releases against the pinned optimized baseline. Proposed budgets are a geometric mean of median runtime ratios at most 0.95 across the fixed runtime workloads, no workload above 1.05 and a clean release build time at most 1.10 times baseline for each large fixture. Report optional LTO separately. Rerun the development budgets, record size and memory and track missed budgets separately. Under O59 the alpha switches after measurement and correctness checks. Keep the original performance targets open until met. Prepare the 0.22.0 alpha. Keep strict and checked modes on the existing path.

**Tests** Validate outputs before timing, check the comparison tool on synthetic passes, regressions and missing samples, and repeat the focused matrix in compiler builds and exported C projects. Compare within each target and toolchain separately. An optional optimization cannot stand in for the default.

**Proof** `70.4-release.txt` records the paired measurements, correctness results, ratios and resource costs with default options and with LTO where supported.

---

## M71: Checked C projects

### 71.1 Enforce strict C across unit boundaries

**Goal** Preserve the strict C subset and its documented exceptions in a multi-file program.

**Read** SPEC §§14, 16.5, 16.8, 21, 22.4 and 22.11, and `docs/qualification/SHAPES-c.md`.

**Files** `internal/cgen/`, `internal/build/`, `docs/qualification/` and strict C fixtures.

**Tasks** Apply every rule of §22.11 to all generated sources and headers. Check declarations, initialization, visibility, prototypes and representations across the link. Retain the agreed handling of foreign names and approved exceptions. Enable strict builds on the new path only after comparison.

**Tests** Compile focused fixtures with the complete strict flags on applicable toolchains. Include a shared global, a static helper, a foreign declaration seen by two packages, recursive types and data-only units. Test a conflicting prototype, a duplicate definition and missing declarations.

### 71.2 Teach the independent validator about C projects

**Goal** Let `varecheck` establish that the generated units together implement the lowered program.

**Read** SPEC §§16.8, 21, 22.2, 22.4–5 and 22.11, plus `docs/qualification/{LOWERED,SHAPES-c}.md`.

**Files** `docs/qualification/{LOWERED,SHAPES-c}.md`, `check/{lowered,c,faults,testbuild}/` and `cmd/varecheck/`.

**Tasks** Specify a versioned inventory, ownership and include rules, allowed headers, helper texts, source shapes and linkage. Derive expected definitions from the lowered input. Implement separate readers in `check/` without importing compiler code. Resolve cross-unit references, count each definition once and check initialization, data, entry points and calls. Retain the previous protocol until both sides change together.

**Tests** Use independent fixtures and deliberate faults in headers, helper text, data, include order, inventories, flags, symbols and calls between files. Reject missing, repeated and unexpected units even when the remaining files compile. Keep the validator import boundary test passing.

### 71.3 Validate the exact inputs of checked builds

**Goal** Tie the validation result to the C inputs actually compiled.

**Read** SPEC §§16.8, 21, 22.4–5, 22.9, 22.11–12 and step 71.2.

**Files** `internal/lower/`, `internal/cgen/checked*.go`, `internal/build/`, `cmd/{varemara,varecheck}/` and `check/testbuild/`.

**Tasks** Write and reread the agreed lowered representation and ordered project inventory. Generate only documented checked shapes. Bind validation and compilation to the same immutable input set. Verify version and contents, disable reuse and LTO, retain the checked mode's diagnostics and delete stale outputs after failure. List user C and assembly separately at the existing evidence boundary. Switch checked builds only when the new protocol succeeds.

**Tests** Compare bytes and ordered paths at the validator and compiler. Change a header or unit between stages, inject a stale result and use a wrong validator version. Each must fail closed. Exercise checked releases, sanitizers, `-keep`, threads and supported targets. Verify no object hit, fallback or stale executable.

**Proof** `71.3-checked.txt` shows an accepted multi-file build, a rejected changed input and the absence of an output after failure.

### 71.4 Complete the migration and retire the legacy writer

**Goal** Use one project layout for every C build and document the remaining evidence limits.

**Read** SPEC §§16, 18, 21, 22.1–5, 22.9, 22.11–14, 23 and 25.5, plus rule 14.

**Files** `internal/{build,cgen,e2e,testutil}/`, `check/`, `cmd/`, `scripts/`, `docs/qualification/`, `README.md` and `docs/{SPEC,GUIDE,AI_GUIDE,VALIDATION,C-PERFORMANCE,RELEASES}.md`.

**Tasks** Verify per-file manifests, debug paths, stack accounting and target packaging. Migrate remaining scripts, fixtures and evidence consumers that assume `program.c`, `crypto.c` or one stack report. Retire the old writer and transition protocol only after all modes use the inventory. Preserve historical proofs and requirement identifiers. Update help, examples, migration notes and platform status. Prepare the 0.23.0 alpha under rule 14.

**Tests** Compare two roots, job counts, cache states and file discovery orders. Check identical generated project bytes and manifests, correct stack reports, unchanged native builds and output parity on a focused set of host and cross-target programs and libraries. Recheck the offline edit and rebuild and both performance reports. List pending targets and deferred full checks explicitly.

**Proof** `71.4-project.txt` records matching inventories and per-file hashes for the relocated builds and the actual target and mode coverage. Follow rule 14 and the owner's stopping point before any further qualification or release.

### 71.5 Add C unions and check their header layouts

**Goal** Share a C union's storage between Varemara and C through a pointer.

**Read** SPEC §§4.5, 5, 7.1, 14, 21 and 22.4–5, and question 9.

**Tasks** Use `//vare:union` on a struct definition. Apply the C layout in both backends and in the independent lowered form reader. Generate a C union for checked projects as well as ordinary C builds. Compare its size and alignment with the declared C type when the package includes a header.

**Tests** Exercise overlapping fields, alignment in an enclosing struct, value copies, C writes and reads across a pointer, invalid declarations and a header with the wrong size or alignment. Reject changed layouts in the independent validator.

**Proof** `71.5-unions.txt` records the target and mode checks and the rejected header layouts.

---

## M72: Asynchronous TCP I/O

**Starting branch (O60).** Branch 72.1 from the published plan on `feat/async-http-plan` if it is still ahead of the integrated history. Otherwise use the integrated plan. Use one validation controller across worktrees and run focused tests independently. Before integration reconcile any intervening changes on `main`, check requirement and question numbers, and repeat affected checks under rule 14.

**Throughout M72 and M73.** Follow rules 9–14 and the library conventions above. Read SPEC §§8.4, 9.6, 10, 11, 12, 16.6, 17, 22.2, 23 and 28 and questions 2521–2523. Run focused tests on both backends, include `tsan` for threaded fixtures and exercise allocator failures and cleanup. Keep the standard library inventory, `PORT.md`, notices, route tests, outcome tests and embedded file list current as each package lands. Mark passing tests with `// covers:` and retire only the corresponding backend rows from `open.tsv`. Record unavailable targets and defer full validation under rule 14.

### 72.1 Separate socket attempts from waiting

**Goal** Share a single nonblocking attempt between synchronous calls and the future event loop.

**Read** Steps 20.1–20.5 and 26.4, `std/net/PORT.md` and `std/internal/netfd/PORT.md`.

**Files** `std/{runtime,internal/netfd,net}/`.

**Tasks** Extract accept, connect, receive and send attempts. Distinguish progress, interruption, would-block, stream EOF and system errors. Leave waiting, direction locks, deadline checks, descriptor ownership and tag conversion in the synchronous path.

**Tests** Force short transfers, failed connects, close during a wait and simultaneous read and write. Recheck zero-length datagrams, deadlines, cancellation, `written` and existing network outcomes.

### 72.2 Add the loop and completion queue

**Goal** Specify ownership and result delivery independently of the operating system (VR-3510, VR-3511, VR-3513).

**Files** `std/io/async/`, `std/internal/reactor/` and their tests.

**Tasks** Add the public loop, configuration, handles, operation IDs, completion batches and single-use `Check`. Document defaults, validation, allocator lifetime and the release of each slot. Reserve room for control operations. Drive the same queue with a test clock and scripted readiness and completion events.

**Tests** Vary batch size, including an empty destination. Inject stale generations, foreign IDs, duplicate notifications, a full queue, a wake before a wait and failed initialization at each allocation. Verify exact result counts and memory returned.

### 72.3 Serve TCP with the reference loop

**Goal** Run a complete accept, read, write and close cycle over `runtime.Poll` (VR-3512, VR-3514, VR-3515).

**Files** `std/{io/async,internal/reactor,internal/netfd,runtime}/` and `testdata/run/72.3-echo/`.

**Tasks** Implement TCP listeners and connects using numeric addresses. Poll sets of descriptors, retry pending operations on readiness and check the connection result. Keep partial write offsets. Implement managed and borrowed buffers, close ordering and draining on `Free`. Reject unsupported target configurations explicitly.

**Tests** Use loopback and an assigned port. Hold one peer idle while another finishes, split reads and writes, half-close, reconnect with slot reuse and exhaust connection capacity. Verify a refused submission yields no completion and a failed write preserves its byte count.

**Proof** `72.3-echo.txt` records the two peers, completion sequence per peer, echoed bytes and cleanup on native and C builds.

### 72.4 Wake the loop for cancellation and deadlines

**Goal** End a wait promptly without a periodic socket scan (VR-3516).

**Files** `std/{cancel,runtime,internal/reactor,io/async}/`.

**Tasks** Register and detach token notifications without racing `Source.Free`. Use a wake source the system wait observes and a deadline queue on the monotonic clock. Settle cancel, close and completion once. Separate cancellation of a collector from cancellation of submitted work.

**Tests** Use barriers and the test clock to vary parent cancellation, earlier deadlines, wake during registration, late success, concurrent close and deregistration. Include the case that cleanup must wait for the kernel after cancellation.

### 72.5 Continue routes and record completed operations

**Goal** Preserve the origin of work after its submitter returns (VR-3517).

**Read** Steps 9.6, 26.4 and 41.11 and SPEC §17.5.

**Files** `std/io/async/`, `std/internal/reactor/` and `testdata/run/72.5-routes/`.

**Tasks** Save and resume the place and context fields. Return tagged failures from `Check` exactly once. Record successful network work where it completes. Release retained places and errors on all exits, including abandoned batches.

**Tests** Submit from two routes with different trees and tokens, finish in reverse order and compare routes and metadata. Check EOF, partial write failure, cancelled work, disabled recording and `-no-fate`.

**Proof** `72.5-routes.txt` shows originating routes, counts, omitted payloads and allocation baselines after draining.

### 72.6 Multiplex sockets on Linux and Android

**Goal** Replace the descriptor scan with `epoll` while keeping the reference loop available for comparison.

**Files** `std/runtime/` and `std/internal/reactor/`, including target-specific ABI tests.

**Tasks** Implement level-triggered registration, batched readiness, wakeup and removal for the syscall and libc layers. Bound work per ready socket and disable write interest when idle.

**Tests** Compare the 72.2–72.5 cases with the reference loop. Exercise a continuously writable peer, simultaneous hangup and data, descriptor reuse and Android builds. Record actual execution separately from cross-compilation.

### 72.7 Multiplex sockets on Apple systems

**Goal** Deliver the same completions through `kqueue` on macOS and iOS.

**Files** `std/runtime/` and `std/internal/reactor/` for Darwin.

**Tasks** Map read, write, wake and removal events to loop operations. Check layouts against system headers and retain unread data on EOF.

**Tests** Repeat the common cases with split notifications, pending data on disconnect and close during registration. Check macOS and the iOS simulator separately.

### 72.8 Deliver completions on Windows

**Goal** Use IOCP and finish the system selection contract (VR-3518).

**Files** `std/{runtime,internal/reactor,io/async}/` and the target table in `std/README.md`.

**Tasks** Keep overlapped operation storage until the final notification. Reconcile immediate results with queued packets. Post wakeups and drain cancellation results. Document and test selection on every supported target.

**Tests** Repeat the common cases with more than 64 sockets, immediate success, delayed cancellation, wake during shutdown and reused handles. Distinguish Windows, Wine and build-only checks.

### 72.9 Compare Linux completion and readiness backends

**Goal** Select a Linux default from measurements without changing the caller's contract (VR-3519).

**Files** `std/{runtime,internal/reactor,io/async}/`, `examples/` and `docs/BENCHMARKS.md`.

**Tasks** Add optional `io_uring` submission and completion batches. Probe support before accepting work. Keep `epoll` available when rings are unavailable or restricted. Add a TCP echo example and document selection, resource costs and target limits.

**Tests** Compare operation results with the reference loop and `epoll`. Exercise missing support, queue saturation, separate cancellation notifications, delayed buffer release and shutdown. Measure idle and busy sockets, throughput, latency, CPU, peak memory and allocations under identical workloads.

**Proof** `72.9-loops.txt` records selected implementations, fallback, parity, measurement conditions and the default decision.

## M73: Asynchronous HTTP

**Prerequisites.** Complete M72 in order. Review steps 22.6–22.9, 26.6, 41.8 and 41.11, SPEC §§17.5–7, `std/net/http/PORT.md` and the corresponding sources and tests under `reference/go/src/net/http`. Keep the synchronous server as the default and compare the two paths with the same requests. Apply the checks listed at M72.

### 73.1 Register handlers that can fail

**Goal** Let a handler propagate a tagged error to a single application policy in either mode (VR-3524, VR-3525).

**Files** `std/net/http/`, `std/net/http/httptest/` and `examples/http/`.

**Tasks** Add `ServeMux.HandleCant` and `Server.ErrorHandler`. Preserve the registered function's lifetime, route and request context through middleware. Track final commitment. Handle a missing hook, failure after a flush and invocation of a mux outside a server.

**Tests** Exercise registration conflicts, captured variables, successful responses, route-based status selection, unsent headers, a generic 500, failure after commitment and the existing handler API. Verify the borrowed error is freed once and no diagnostic text reaches the client by default.

### 73.2 Serve HTTP/1.1 over the loop

**Goal** Make `Server.Async` an explicit choice and preserve HTTP message boundaries (VR-3520, VR-3521).

**Files** `std/net/http/`, `std/io/async/` and `testdata/run/73.2-http/`.

**Tasks** Add `AsyncConfig` and validate options before accepting connections. Drive one loop and one handler worker first. Adapt the existing HTTP parser and writer for partial input and output. Apply existing limits, deadlines, request-body limits and keep-alive rules. Document unsupported combinations and optional writer interfaces.

**Tests** Split request lines, headers, chunks and bodies at every byte. Compare status, framing and bytes for valid requests, malformed input, HEAD, 100 Continue, pipelining, early EOF and oversize bodies. Verify nil configuration keeps the synchronous, TLS and HTTP/2 paths. Reject incompatible opt-ins explicitly.

### 73.3 Separate handler work from socket waits

**Goal** Share a bounded set of handler threads across the I/O loops (VR-3522).

**Files** `std/net/http/` and `testdata/run/73.3-workers/`.

**Tasks** Distribute accepted connections once and keep each on its loop. Bound ready requests, response bytes and worker handoffs. Return completions to the owning loop and reserve capacity for shutdown. Enforce the server-wide connection limit. Account for the unbounded task list of `thread.Pool` if it is used.

**Tests** Hold one handler at a barrier and a different client idle. Show another request completes with a worker free. Fill the queues, pause a reader, disconnect a writer and release the barriers. Check progress, limits, response order, cancellation and ownership.

**Proof** `73.3-workers.txt` records thread and queue counts at capacity, progress with a blocked handler and cleanup.

### 73.4 Run short handlers on the loop

**Goal** Allow an explicit inline mode for nonblocking handlers (VR-3523).

**Files** `std/net/http/` and its handler tests.

**Tasks** Validate inline settings. Buffer the request within its limit, cap staged output and document how a write reports overflow. Keep response storage valid through completion. Describe which operations can block and how to select separate workers instead.

**Tests** Check exact and excessive limits, slow input and output, disconnect during a delayed write, reuse of temporary memory, conflicting settings and unavailable optional interfaces. Confirm no handler thread is started.

### 73.5 Drain the server and preserve HTTP outcomes

**Goal** Make cancellation, lifetime and recording consistent across all execution modes (VR-3526, VR-3527).

**Files** `std/net/http/`, `std/net/http/httptest/` and `testdata/run/73.5-drain/`.

**Tasks** Propagate the serving route, fate, allocator and child token. Coordinate `Shutdown`, `Close` and `Free` with handlers, queued requests, timers and pending writes. Record protocol outcomes once, separately from transport outcomes.

**Tests** Exercise a cancelled parent, shutdown deadline, disconnect during a handler, close from a handler and close during transmission. Assert full routes, absence of duplicate or sensitive metadata, no successful send after a failed write, all threads joined and all owned storage returned.

### 73.6 Document and measure the two HTTP paths

**Goal** Publish the supported API and measured costs of M72–M73.

**Files** `examples/http/`, `README.md`, `docs/{GUIDE,AI_GUIDE,BENCHMARKS,RELEASES}.md`, `std/README.md` and package documentation.

**Tasks** Show the same health, parameter and echo routes with the default server and with `Async`. Show a fallible handler and centralized error policy. Explain worker sizing, backpressure, inline limits and platform support. Compare like workloads before changing any default. Follow rule 14 for the 0.24.0 alpha. Defer full qualification until after M87.

**Tests** Compile and run the documented examples on both backends. Compare short requests, idle keep-alives, slow readers and blocking handlers. Record thread counts, throughput, latency distribution, peak memory and allocations with recording on and off. Check correctness under overload independently of speed.

**Proof** `73.6-http.txt` records matching responses, route and shutdown checks, measurement conditions and outstanding target checks.

---

### 73.7 Reduce the cost of HTTP/1 keep-alive requests

**Goal** Improve the existing server after M76, preserving the public API and the defaults.

**Read** SPEC §§8.4, 17.3–17.4, 17.6–17.7 and 21. Builds on 72.5 and 73.6.

**Tasks** Reuse request arena storage for header fields, scan line endings with SIMD, reduce walks during place capture, split cancellation locking across independent trees and reuse the formatted date within a second.

**Tests** Compare scalar and vector scans including every split of the terminator. Check header ownership, date changes, parent removal, notification reuse, resumed branches, recorded outcomes and error routes. Record the scanner measurements in `SIMD.md`.

---

### 73.8 Parse HTTP/1.1 requests in the async receive buffer

**Goal** Reduce per-field costs and immediate I/O overhead on the existing performance branch, with the same handler API.

**Read** SPEC §§8.4, 17.3–17.4 and 17.6–17.7. Builds on 73.7.

**Tasks** Parse a framed head directly, index common fields, borrow values for the request lifetime, validate HTTP fields as they are parsed and defer cancellation registration until a nonblocking transfer needs to wait.

**Tests** Compare the streaming and direct readers. Check duplicates, limits, fallback, body refills, workers, pipelines, cancellation races, errors and outcomes.

---

## M74: Native services for GUI libraries

**Prerequisites (O61).** Finish 73.6 first. Review SPEC §§11–14, 16.6, 17.1–5, 17.8–10, 21, 22.2, 23 and 28 and questions 2524–2526. Glutter is a consumer of these services. The steps below add reusable libraries and small test programs. Window protocols, bindings for graphics APIs and the toolkit itself belong to the consumer.

**Throughout M74–M76.** Follow rules 9–14 and the library conventions. Use [Glutter's dependency list](https://github.com/rm4n0s/glutter/blob/e3dca0ac84141962be314800bee554285dd0ab0b/go.mod) to identify upstream versions. For Go ports use `reference/go/src` and `portcheck`. For external ports pin the corresponding source and tests under `reference/`, record revision and licence and compare the selected API and fixtures with that revision. Keep these references out of the compiler's dependencies. Apply O28 and O29 with each port, including generated tables and test assets. Update `std/README.md`, the affected `PORT.md` files, the embedded list and the corresponding VL rules as files land.

**Checks for each step.** Test both applicable backends, including allocation failure and cleanup under the tracking allocator. Exercise routes, tags and outcomes with recording on and off. Check new byte and numeric loops against their generic versions under §17.4. Use `tsan` for threaded fixtures. Add `// covers:` only to tests that exercise the requirement and remove the matching rows of `open.tsv` as coverage lands. Record unavailable targets separately from passes. Preserve the existing synchronous and asynchronous networking tests when touching shared runtime paths.

### 74.1 Identify the current OS thread

**Goal** Let a host check that a callback ran on its owning thread (VR-3528).

**Files** `std/{thread,runtime}/`, `testdata/run/74.1-thread-id/`.

**Tasks** Add the comparable `thread.ID` and `thread.CurrentID()` on native hosted targets. Reuse the system layer for each target. Document the lifetime and possible reuse of an ID. Keep the query independent of the allocator and the recording tree.

**Tests** Compare repeated calls, simultaneous live workers held at a barrier and a C callback on the initiating thread. Compare identities without printing numeric IDs or relying on their values after exit.

### 74.2 Open and close a native library

**Goal** Resolve optional desktop dependencies at run time (VR-3529).

**Files** `std/{dynlib,runtime}/`, `internal/build/` and a test library built from source.

**Tasks** Implement `Open`, `Lookup` and `Close` on Linux, macOS and Windows. Use the existing C and system import paths. Match loader errors to distinct tags and document symbol ownership. Build the fixture in a temporary directory with an absolute path. Keep fixed §14.6 imports working independently.

**Tests** Open the same library twice, close one reference and resolve through the other. Exercise a missing file, relative path, embedded zero, unknown symbol, successful retry and cleanup on a partial failure. Check the recording of open and close.

### 74.3 Call loaded symbols and receive callbacks

**Goal** Exercise the full C calling convention at the binding boundary (VR-3530).

**Files** `examples/dynlib/`, `testdata/run/74.3-callback/`, `docs/GUIDE.md`.

**Tasks** Use the library from 74.2. Supply small typed C adapters for integer, floating-point, pointer and out-parameter calls. Register an exported callback with an opaque pointer to owned storage. Initialize the necessary context on entry. Show how to stop registration, wait for in-flight calls and release resources in order.

**Tests** Compare direct and loaded calls. Exercise synchronous re-entry, a callback on a foreign thread and unregistration during a call using barriers. Check the empty incoming context and the identity from 74.1. Run through C and the native backend linked with C.

**Proof** `74.3-callbacks.txt` records the tested targets, prototypes, results and callback teardown.

### 74.4 Map files and shared pixel storage

**Goal** Allow a font file or a shared pixel buffer to outlive its descriptor (VR-3531).

**Port from** `reference/go/src/syscall/` Unix mapping functions and tests.

**Files** `std/{syscall,runtime}/`, `testdata/run/74.4-mapping/`.

**Tasks** Add the Unix mapping subset and its flags. Separate a mapping's lifetime from allocator ownership. Specify access modes, empty ranges and error tags in the package. Record which targets supply each operation and list omissions under §17.1.

**Tests** Read after closing the descriptor, share writes between two views and compare a private mapping. Cover unaligned offsets, range overflow, partial unmap rejection and cleanup after an injected system failure. Count live mappings independently of allocator blocks.

### 74.5 Pass descriptors over Unix sockets

**Goal** Transfer a shared buffer to a peer without leaking descriptors (VR-3532).

**Port from** The Unix control-message and rights code and tests in `reference/go/src/syscall/`.

**Files** `std/{syscall,net,runtime}/`, `testdata/run/74.5-rights/`.

**Tasks** Add the control-message helpers, an owned receive path and cleanup of rejected transfers. Use `ReadMsgUnix` and `WriteMsgUnix` with the platform's alignment and close-on-exec rules. Keep the existing raw message API and its ownership contract.

**Tests** Transfer one and several descriptors, close the sender's copy and map the receiver's copy. Exercise malformed lengths, truncated control data, failure after partial acceptance and a peer closing. Assert descriptor counts and close-on-exec flags.

### 74.6 Wait for platform events and worker notifications

**Goal** Wake an owning thread when background work finishes (VR-3533, VR-3534).

**Files** `std/{syscall,runtime}/`, `testdata/run/74.6-events/`, `docs/GUIDE.md`.

**Tasks** Implement `syscall.Poll` over `runtime.Poll` and supply a nonblocking wake source with signal, drain and close operations. Review the system code from 72.6 and reuse wake and deadline handling where compatible. A platform descriptor stays with its caller. Avoid a second scheduler or a dependency on an HTTP server. Audit the tags and outcomes of 74.1–74.6.

**Tests** Force wake before sleep, simultaneous readiness, a burst of signals, interruption, timeout and shutdown with work queued. Feed the owner a buffer from 74.5. Verify deterministic delivery with barriers and a controlled clock, no stale descriptor use, no leaked mappings and no duplicate outcomes. Recheck TCP cancellation and close.

**Proof** `74.6-events.txt` shows wake delivery, ownership at shutdown and the corresponding recorded effects.

## M75: Assets, text and images

**Prerequisites.** Complete M74. Apply its common checks. Read SPEC §§4.5, 16.8, 17.9, 22.2, 24.4 and 25 and the port notes of `io/fs`, `image`, `image/draw` and `unicode`. The external source versions for this plan are `golang.org/x/image` v0.47.0 and `golang.org/x/text` v0.43.0. Record any version changes and rerun the source comparisons.

### 75.1 Select package assets

**Goal** Make embedded files explicit build inputs (VR-3535, VR-3536).

**Files** `internal/{lexer,parser,ast,types,build}/`, the matching `std/vare/` packages and `testdata/errors/`.

**Tasks** Recognize `//vare:embed` and check its placement. Resolve literal paths after target selection. Collect each declaration's inputs in a deterministic order, checking each path component and module boundary. Report the directive's source position for a bad path or declaration. Share selection with the tools.

**Tests** Check one file, multiple paths, missing files, duplicate names, invalid declarations, directories, absolute paths, traversal, symlinks, nested modules and an excluded target file referencing a missing asset. Test both the compiler and the Varemara front end.

### 75.2 Supply immutable data and a read-only file system

**Goal** Read binary data and related resources without an installed asset directory (VR-3537).

**Port from** `reference/go/src/embed/` and `reference/go/src/io/fs/`.

**Files** `std/embed/`, `internal/{lower,cgen,native,build}/`, `check/` and `testdata/run/75.2-assets/`.

**Tasks** Emit selected bytes as static data in both backends. Populate a string or the directory and file index of `embed.FS` before package initialization. Implement the `io/fs` interfaces, ownership and close rules. Include the input contents in cache keys when enabling emission. Keep the compiler's own `std/embed_gen.go` generation separate.

**Tests** Read empty data, zeros, non-UTF-8 bytes and nested files from an initializer and from the program. Compare sorted listings, reads at EOF and copies modified by one reader. Run with the source assets removed after building. Check empty fate trees and allocator cleanup.

### 75.3 Verify cached, checked and exported builds

**Goal** Rebuild when only an asset changes and keep exported projects independent (VR-3538).

**Files** `internal/build/`, `internal/cgen/`, `check/`, `docs/{GUIDE,AI_GUIDE}.md`, editor directives and cache tests.

**Tasks** Use the exact bytes hashed at selection for emission, including tests and dependencies. Carry asset data through the checked path and independent C projects. Document the directive and its explicit path rules.

**Tests** Change bytes without changing size or modification time. Check dependent test invalidation, deletion, identical builds from different roots and a change to an excluded file. Build the exported C project away from the inputs and compare all bytes with the original program.

**Proof** `75.3-assets.txt` reports cache hits and misses and compares native, C and independent C results.

### 75.4 Port fixed-point geometry

**Goal** Represent fractional pixel advances exactly (VR-3539).

**Port from** `x/image/math/fixed` and its tests.

**Files** `std/math/fixed/`.

**Tasks** Port `Int26_6`, its integer constructor, operations, points and rectangles. Document the width of intermediate products and boundary rounding.

**Tests** Compare raw results with the pinned implementation for positive and negative fractions, half pixels, bounds, overflow cases and repeated advances.

### 75.5 Port bidirectional text ordering

**Goal** Give a text shaper directional runs with usable source positions (VR-3540).

**Port from** `x/text/unicode/bidi`, its generator inputs and matching Unicode conformance data.

**Files** `std/unicode/bidi/`, the table generator and its reproducibility tests.

**Tasks** Port lookup, paragraph setup, direction, line ordering and run access. Match the repository's Unicode version and account for differences from the pinned source. Document source indices, allocation, reset and release.

**Tests** Cover Arabic and Hebrew mixed with Latin letters and numbers, isolates, paired brackets, combining marks, empty lines and multibyte offsets. Compare the supported conformance cases, report omissions and ensure table regeneration is deterministic.

### 75.6 Port seeded hashing

**Goal** Support identity keys and cache lookups (VR-3541).

**Port from** `reference/go/src/hash/maphash/` and the existing Varemara map hashing and equality code.

**Files** `std/hash/maphash/`, `std/runtime/` and tests of comparable keys.

**Tasks** Port the seeded and incremental APIs, including `Comparable`. Keep seeds local to the caller. Use the same equality rules as a Varemara map and document process-local results.

**Tests** Compare whole and split writes, reset, repeated keys, signed zero, nested structs, arrays and interface keys. Verify collision handling in a small consuming cache. Avoid golden values for randomized seeds.

### 75.7 Port reproducible animation randomness

**Goal** Reproduce the sample sequence of a seeded animation (VR-3542).

**Port from** `reference/go/src/math/rand/v2/`.

**Files** `std/math/rand/v2/`.

**Tasks** Port `PCG`, `NewPCG` and the seeded `Rand` operations. Specify who owns the generator and its source. Preserve existing `math/rand` sequences.

**Tests** Compare fixed seed pairs, reseeding, consecutive words and floating-point results with Go. Check independent interleaved generators and both word sizes.

### 75.8 Look up the current desktop user

**Goal** Discover user font directories from account information (VR-3543).

**Port from** `reference/go/src/os/user/` and its platform tests.

**Files** `std/os/user/`, `std/runtime/`.

**Tasks** Implement `Current` on Linux, macOS and Windows. Document account fields, ownership, missing information and supported targets. Keep font discovery policy in the consumer.

**Tests** Inject successful, missing and failed account lookups. Cover non-ASCII home directories and repeated release. Compare a live lookup on each available host without recording personal paths in proofs.

### 75.9 Scale images

**Goal** Resample an image into a destination rectangle (VR-3544).

**Port from** The scaling and interpolation code and tests in `x/image/draw`.

**Files** `std/image/draw/` and its compatibility tests.

**Tasks** Add the scaler interface and interpolation implementations including `CatmullRom`. Give scratch storage an explicit allocator. Keep the existing drawing operations and port comparison intact.

**Tests** Compare pixels for clipped bounds, nonzero origins, one-pixel dimensions, transparent edges, mixed color models, enlargement and reduction. Benchmark the generic and vector paths under §17.4.

### 75.10 Decode BMP images

**Goal** Establish common decoder checks and add bitmap support (first part of VR-3545).

**Port from** `x/image/bmp` and its test images.

**Files** `std/image/bmp/`, shared image decoder tests.

**Tasks** Register the decoder and configuration reader. Reuse the ownership and cleanup conventions of `image/png`. Establish a common comparison for configuration, color model, bounds and decoded pixels.

**Tests** Compare palettes, row padding, orientation and supported bit depths. Check short headers, impossible dimensions, truncated pixels and cleanup on errors through both direct and registered calls.

### 75.11 Decode WebP images

**Goal** Support the WebP variants decoded by the pinned package (second part of VR-3545).

**Port from** `x/image/webp` and the RIFF, VP8 and VP8L sources and tests it uses.

**Files** `std/image/webp/` and its internal dependencies.

**Tasks** Port the container and codec dependencies with their tests. Register the decoder. Document unsupported features and temporary allocations.

**Tests** Apply 75.10 to lossy, lossless and alpha images. Exercise odd chunk lengths, truncated streams, invalid back references and rejected features. Check cleanup at each failure.

### 75.12 Decode TIFF images and compare all formats

**Goal** Support TIFF configuration and decoding and finish VR-3545.

**Port from** `x/image/tiff` and its required reader and compression packages.

**Files** `std/image/tiff/`, internal dependencies and the common decoder tests.

**Tasks** Port the configuration and pixel paths and register the decoder. Reuse existing compression packages where behaviour matches. Check the three new formats together with GIF, JPEG and PNG.

**Tests** Apply 75.10 to both byte orders, strips, palettes and supported compression modes. Exercise bad offsets, oversized tables, short reads and truncated compressed data. Compare all six format registrations and allocation cleanup.

**Proof** `75.12-images.txt` records upstream revisions, fixture counts, decoded comparisons, omissions and measured SIMD decisions.

## M76: Host interfaces and integration

**Prerequisites.** Complete M75 and apply the common checks at M74. Read SPEC §§13.2, 14.6, 17.10 and 23 and review the browser and application library fixtures of steps 35.4–35.5, 46.4 and 52.3–52.4. Keep the existing desktop, mobile, browser and WASI target distinctions.

### 76.1 Access browser values from WebAssembly

**Goal** Make JavaScript properties, calls and byte arrays available on `js/wasm32` (VR-3546).

**Port from** `reference/go/src/syscall/js/` and its host-side test cases.

**Files** `std/syscall/js/`, `internal/build/`, the `varemara.js` host and WebAssembly fixtures.

**Tasks** Use the existing import mechanism for global access, values, methods and byte copies. Scope a handle table to each loaded module. Give owned values an explicit release operation and use generations to detect reuse. Map host errors to tags and document the supported subset.

**Tests** Exercise null, undefined, missing properties, receiver binding, a thrown exception, short byte arrays and memory growth between copies. Reject stale and foreign handles. Verify independent instances, ordinary `run` and `load` and unchanged WASI builds.

### 76.2 Register and retire browser callbacks

**Goal** Deliver an event and return control to the browser (VR-3547).

**Files** `std/syscall/js/`, the JavaScript host, browser fixtures and a minimal example.

**Tasks** Retain callback storage explicitly, pass a registration handle to the host and enter the module through an export. Retire registrations before releasing their captures. Support removal inside a callback and report errors at the host boundary.

**Tests** Dispatch an event, remove the listener during delivery and send a queued event after slot reuse. Exercise nested callbacks, module disposal and repeated registration. Check live handle counts after each cycle and test an actual browser event separately from simulated host calls.

### 76.3 Verify native application hosts

**Goal** Demonstrate event delivery across the existing application library boundary (VR-3548).

**Files** Native host fixtures under `testdata/`, `internal/build/` integration tests and `docs/GUIDE.md`.

**Tasks** Drive a small Varemara library from a C host. Pass a handle and event data through an export, copy borrowed bytes before returning and dispatch on the owner thread. Reuse the Android and iOS app fixtures for the same lifecycle. Keep platform UI bindings in the host.

**Tests** Compare callbacks on the owner and on a worker, delayed delivery after disposal, failure during registration and repeated startup and shutdown. Test direct linking without `dynlib` as well as a loaded desktop fixture. Distinguish cross-compilation, simulation and device execution in the record.

### 76.4 Demonstrate the library boundary and document support

**Goal** Verify that an independent GUI library can use the new services together.

**Files** A small consumer under `examples/`, automated integration fixtures, `std/README.md`, `docs/{GUIDE,AI_GUIDE,RELEASES}.md`.

**Tasks** Build a headless counter fixture with a persistent count and a temporary frame arena. Load an embedded icon, apply one synthetic activation, order a mixed-direction label, advance fixed-point positions and scale the icon into an offscreen image. Copy or retain any frame data still in use. Reuse the native and browser event fixtures to drive the same update. Publish the target and feature matrix, ownership rules and known gaps. Integrate the 0.25.0 alpha under rule 14 and continue development through M87.

**Tests** Assert the count changes once, compare run boundaries, coordinates and pixels, and reject events for a disposed counter. Repeat with a delayed consumer and check outstanding allocations, mappings, descriptors, registrations and host handles after teardown. Run the portable fixture on both backends and the browser fixture through C. Keep Glutter, a display server and a GPU out of the headless test dependencies.

**Proof** `76.4-hosts.txt` records each target actually run, comparisons, lifetime checks and remaining platform work.

---

---

## M77: Version flag and shared async operations

**Starting point.** Use the published plan on `feat/async-io-coverage` if it is ahead of the integrated history. Read SPEC §§16.1, 17.1–7, 17.11–18 and questions 2553–2557. M72, M73 including 73.7–73.8, and M74–M76 are the baseline. The CLI step is independent of the I/O work. Finish the common loop work needed for TLS before adding more transports.

**What changes**

| Area | Baseline at `8d650994` | Planned path |
|---|---|---|
| Compiler version | `version` also lists backends | One-line flags in 77.1 |
| TCP | Numeric addresses, accept, connect, read, write, close and adoption | Keep the fast path. Extend the same completion queue in M77 |
| TLS and HTTPS | Synchronous TLS. Async HTTP rejects TLS entry points | Incremental client and server TLS, HTTPS and test servers in M78 |
| HTTP/1 | Buffered requests and staged replies. The accept loop calls the listener synchronously | Loop-driven accepts in M78, streaming, flush and upgrades in M79 |
| HTTP/2 | Separate synchronous protocol implementation | Shared frame processing and async streams in M80 |
| Networking | DNS, service names, UDP, Unix and IP sockets use other paths | Endpoints and resolution in M81 |
| HTTP clients | `Client` and `Transport` can wait for network and body I/O | Async HTTP/1.1 and HTTP/2 clients in M82 |
| Files, directories and pipes | Callers can block even when a descriptor reports ready | Native operations or isolated jobs in M83 |
| Processes, system calls and events | Separate wait and notification mechanisms | Loop subscriptions and system adapters in M84 |
| Database | Connection waits and driver calls can block | Async pool, query and row operations in M85 |
| Indirect I/O and application hosts | Reader, writer, callback and host behaviour varies | Stream adapters, bounded jobs and host events in M86 |
| Other library calls | Memory operations and calls through user interfaces need different treatment | Inventory from 77.2, checked for completeness in M87 |

**Throughout M77–M87.** Follow rules 9–14. Begin each milestone with the preceding milestone's integrated code or, for a group sharing one product release, its verified branch tip. Read the corresponding SPEC section, package `PORT.md`, prior implementation records and pinned Go sources. Reuse existing implementations. Follow the notice, SIMD, embedding, `portcheck`, route and outcome rules. Keep synchronous behaviour as a regression suite. Update the inventory, examples and guides as each operation lands. Mark passing tests with `// covers:` and retire only the corresponding rows of `open.tsv`.

**Checks for each async step.** Run quick checks and focused native and C tests. Use scripted completions, a test clock and barriers for ordering. Include real loopback or local resources, allocator tracking and allocation failure. Cover saturation, cancellation before and after submission, close during work, stale completions and teardown. Check error routes, outcomes with recording on and off, and counts of live handles, threads, jobs and bytes. Use `tsan` on threaded fixtures. Record unavailable targets separately. Run focused measurements on the first usable path of each family and repeat after optimization. Keep cross-language benchmarks outside this repository. Defer full qualification under rule 14.

**At each version from 0.26 through 0.30 (owner request).** Benchmark the newly implemented paths against Go and Rust under equivalent conditions. Set the workload, correctness checks and primary metric before measuring. Profile and optimize toward beating Rust, then repeat the comparison on the final candidate. Report all outcomes to the owner, including ties and losses. Publish reproducible comparisons that beat Rust in `rm4n0s/varemara-versus-others` with sources, configurations, raw trials and rerun instructions. Keep each workload's full results together.

### 77.1 Print the compiler version with a flag

**Goal** Make the exact build version available to a shell script (VR-3584, SPEC §16.1, O65).

**Files** `cmd/varemara/{run,version}.go`, their tests, `README.md` and the guides.

**Tasks** Recognize `--version` and `-version` as the sole top-level argument. Share the first line of `varemara version` and the compiler version constant. Do not load a module, list targets or probe for tools. Keep `version`, `version -v`, `version -targets`, arguments after `run` and `varecheck -version` unchanged.

**Tests** Compare stdout byte for byte with the first line of `version`, including the timestamp of an alpha, the absence of a leading `v` on the number and exactly one newline. Exercise a plain version in a formatting fixture, a directory without a module, empty stderr, exit status, extra arguments, a failed output writer and both error routes. Verify a program can still receive `--version` as its own argument.

### 77.2 Inventory waiting operations and establish the baseline

**Goal** Give every existing blocking entry point an implementation path (VR-3549).

**Files** `std/README.md`, package `PORT.md` files, a new library I/O inventory and fixtures under `testdata/`.

**Tasks** Follow the call graph from exported APIs to system calls, locks, callback boundaries, timers and reader or writer methods. Group aliases by the operation that waits. Classify each target, record the proposed adapter and name the step and regression responsible. Start with `io/async`, `net`, `crypto/tls`, `net/http` and their consumers. Include application-supplied implementations and the remaining standard library. Distinguish memory-only work from latent I/O. Capture the current TCP and async HTTP fast paths for later comparisons.

**Tests** Include a direct socket, a reader hidden behind a decoder, a blocking callback and a memory-only reader. Confirm one silent peer leaves another able to progress. Record the current TLS rejection and the thread and buffer counts for idle keep-alives.

### 77.3 Share operation slots, completions and buffer budgets

**Goal** Reuse the TCP contract for operations with other result types (VR-3550).

**Files** `std/{io/async,internal/reactor,internal/netfd}/`.

**Tasks** Separate operation lifecycle from socket storage. Keep existing kind values and the layout expected by current callers. Give internal adapters a submission and completion interface without importing their packages into the loop. Add typed result destinations, cleanup for unclaimed results and finite per-loop and per-source budgets. Document defaults, accounting and which allocations are outside each limit. Preserve the direct TCP path and reserve space for cancellation and close.

**Tests** Interleave timers, sockets and a scripted provider in one batch. Reject foreign IDs, stale generations, double consumption and submissions over budget. Prove a ready source cannot starve the next one and that an unclaimed owned result is freed exactly once.

### 77.4 Run blocking work outside the loop

**Goal** Let an application or library submit bounded jobs without consuming an I/O thread (VR-3551).

**Files** `std/{io/async,thread,internal/reactor,cancel}/`.

**Tasks** Add an explicitly constructed pool with finite workers, queue length and byte budget. Reuse the thread implementation while bounding admission before retaining a function. Submit through a loop and return a normal ID. Capture the submitter's place, allocator, token and fate. Give workers independent temporary storage. Post a result, wake the loop and reclaim captures after the final use. Document pool sharing, shutdown order and the prohibition on waiting for a dependent job in the same saturated pool.

**Tests** Stall every worker in one pool and fill its queue. Complete a timer, a socket transfer and a job from another pool before releasing the barrier. Inject partial startup failure, close during execution and a late worker result. Count allocations, route frames and wakes.

### 77.5 Unify deadlines, cancellation and draining

**Goal** Keep the same terminal result rules for native operations and workers (VR-3552).

**Files** `std/{io/async,internal/reactor,cancel,time}/`.

**Tasks** Add one-shot timers, earliest-deadline waiting, cross-thread completion notices and cancellation transitions for queued, submitted, completing and consumed work. Include interrupted waits, clock changes, close reservations and a final drain. Keep borrowed memory until physical completion even when the caller has stopped waiting.

**Tests** Drive simultaneous expiration, wake, cancellation and success in each order. Compare deterministic traces across the reference driver and each available system backend. Check that failed submissions deliver nothing and accepted work delivers one result.

**Proof** `77.5-completions.txt` records saturation, progress, terminal counts, memory and thread teardown.

## M78: TLS and HTTPS

**Prerequisites.** M77, SPEC §17.12 and the existing TLS 1.2 and 1.3, HTTP/1 and certificate tests. Check `std/crypto/tls/PORT.md` and the pinned TLS client and server before changing any state transition.

### 78.1 Drive TLS records over an async stream

**Goal** Use TLS directly from either endpoint without HTTP (VR-3553).

**Files** `std/crypto/tls/{conn,tls}.vare`, async stream adapters, `std/io/async/` and TLS fixtures.

**Tasks** Separate the existing record codec from socket waits. Add client and server adapters with handshake, read, write and close operations using 77.3. Retain partial headers, ciphertext, pending plaintext and write offsets. Resume only the relevant direction. Keep protocol processing shared with synchronous TLS and preserve close alerts, EOF and truncation distinctions.

**Tests** Feed records split at each header boundary, coalesced records, empty input, short writes, concurrent directions and a peer closing mid-record. Compare plaintext and existing outcomes against the synchronous implementation for both TLS versions.

### 78.2 Resume handshakes and verification

**Goal** Keep stalled peers and slow application callbacks off the I/O loop (VR-3554).

**Files** `std/crypto/tls/handshake_*.vare`, `std/crypto/{tls,x509}/` and the job adapter.

**Tasks** Persist client and server handshake state across transport waits. Dispatch bounded certificate work and blocking callbacks through 77.4. Resume on the owner, preserving callback order, name checks, trust roots, client authentication, ALPN and the existing session policy. Carry one deadline through reads, writes and callbacks. Do not change cryptographic primitives or certificate policy.

**Tests** Compare with existing TLS fixtures and an independent local peer. Exercise a stalled hello, slow certificate selection, rejected names and roots, missing client certificate, version mismatch, cancellation at every wait and orderly close. Complete another connection while the first is stalled.

### 78.3 Serve HTTPS on the existing HTTP loops

**Goal** Make `Server.Async` usable with `ServeTLS` and `ListenAndServeTLS` (VR-3555).

**Files** `std/net/http/{server,async}.vare`, TLS configuration helpers and server tests.

**Tasks** Replace the blanket TLS rejection with transport and protocol validation. Allow explicit HTTP/1.1 selection and pass only enabled ALPN values to the cloned configuration. Feed decrypted bytes to the existing parser and staged output to the TLS writer. Preserve `Request.TLS`, handler cancellation, error hooks, idle deadlines and final write accounting. Keep plain and secure listeners distinct.

**Tests** Convert the former rejection cases to positive HTTPS and specific invalid-configuration regressions. Run both handler modes with fragmented bodies, pipelines, keep-alive, slow writes, wrong certificates, plaintext on the secure listener, callback errors and shutdown during a handshake. Check there is no fallback to plaintext and no handler call on handshake failure.

### 78.4 Move acceptance to the loop and exercise all server entry points

**Goal** Share admission and cleanup across plain and secure listeners (VR-3556).

**Files** `std/{io/async,net,net/http,net/http/httptest}/`, `examples/http/` and guides.

**Tasks** Support listener adoption and restore or release ownership on startup failure. Replace the blocking accept path for standard listeners. Integrate the library TLS listener, `httptest.StartTLS`, explicit custom adapters and bounded admission. Count handshakes against `MaxConns`. Document an HTTPS example using the same handler as the plain server.

**Tests** Serve plain and secure listeners together. Check listener closure, failed startup, full capacity, a silent peer, concurrent shutdown, certificate lifetime and reuse of a test server's trusted client. Compare cold handshakes and warm requests separately.

**Proof** `78.4-https.txt` records TLS versions, selected protocols, verified responses, stalled-peer progress, resource counts and comparable plain and secure measurements.

## M79: HTTP streaming

**Prerequisites.** M78, SPEC §17.13 and the current HTTP framing, transfer, controller and error-handler tests. Keep the existing buffered path available for short requests.

### 79.1 Stream request bodies

**Goal** Start consuming a body before its last byte arrives (VR-3557).

**Files** `std/net/http/{async,server,transfer,request}.vare` and body tests.

**Tasks** Add an opt-in streaming mode with independent decoded-size and buffered-byte limits. Share parsing for content length, chunk framing, trailers and continue responses. Lend bounded input to the consumer, pause reads when full and return capacity on consumption. Keep the handler's body separate from bytes of a pipelined request. Bound draining after a handler returns early.

**Tests** Hold the final chunk and verify the consumer has already read the first. Split delimiters, include trailers, truncate bodies, cancel a blocked read, exceed each limit and complete a second pipelined request without mixing bytes. Test failures before and after commitment.

### 79.2 Flush responses and support full duplex

**Goal** Deliver an event or reply before the handler or upload finishes (VR-3558).

**Files** `std/net/http/` response writers, `ResponseController`, async dispatch and examples.

**Tasks** Implement worker flush, read and write deadlines and full-duplex control over staged writes. Give event-driven handlers an explicit continuation API with bounded output and a cancellation callback. Keep ordinary inline handlers short. Retain bytes until the matching write completes and support a server-sent event example.

**Tests** Observe a flushed event while the handler is still running. Exchange request and response chunks in both directions. Check slow readers, pending flush cancellation, write failure, a disconnect during an idle event stream and error handling after the first flush. Verify that optional interface assertions match the selected mode.

### 79.3 Transfer upgraded connections

**Goal** Hand off HTTP/1 upgrades and CONNECT tunnels without losing buffered bytes (VR-3559).

**Files** `std/{net/http,crypto/tls,io/async,internal/netfd}/`.

**Tasks** Define the detach boundary, stop parser reads and retire readiness registrations and kernel requests. Transfer unread bytes, pending output, deadlines and TLS state together. Give the worker hijacker and async stream user one close owner. Reject takeover after conflicting work begins. Apply the per-stream tunnel contract to HTTP/2 in 80.3.

**Tests** Put the first tunnel bytes in the header packet. Test both transports, pending read-ahead, double takeover, failure before transfer, late completion and shutdown before and after transfer. Verify socket and allocator counts.

**Proof** `79.3-streams.txt` shows first-byte delivery, full duplex, bounded memory and handoff ownership.

## M80: HTTP/2

**Prerequisites.** M79, SPEC §17.13, steps 41.8–41.11 and `std/net/http/internal/http2/PORT.md`. Reuse the current frame, HPACK, flow control and protocol tests.

### 80.1 Drive HTTP/2 frames incrementally

**Goal** Select and run the existing HTTP/2 protocol on loop-owned connections (VR-3560).

**Files** `std/net/http/{http2,server,async}.vare`, `std/net/http/internal/http2/` and `std/internal/hpack/`.

**Tasks** Separate frame parsing and serialization from blocking reads. Handle the preface and settings exchange, fragmented headers, continuation frames, control frames and connection errors. Connect the engine to ALPN and explicit cleartext selection. Keep the negotiated protocol fixed and retain borrowed frame data through its last use.

**Tests** Run an independent HTTP/2 peer and the synchronous client against the loop server. Check HTTP/1-only, HTTP/2-only, mixed, cleartext and rejected selections. Split every frame header, vary settings, interrupt a header block and enforce declared size limits before allocation.

### 80.2 Schedule streams and manage flow control

**Goal** Keep available streams moving when another stream is slow (VR-3561).

**Files** `std/net/http/internal/http2/` scheduler, windows, pipes and server dispatch.

**Tasks** Budget work per connection and per stream. Prioritize required control frames, track both windows, restore credit on consumption and enforce limits on queued data and handlers. Preserve header compression ordering across stream scheduling. Connect the streaming writer from 79.2.

**Tests** Hold one stream at zero credit while another completes and the peer receives a control response. Repeat with a closed connection window, changed settings, full handler admission and a slow consumer. Verify strict memory bounds and ordered data.

### 80.3 Drain, reset and tunnel individual streams

**Goal** Isolate cancellation and failure without closing unrelated streams (VR-3562).

**Files** `std/net/http/{internal/http2,httptest}/`, HTTP/2 integration tests and guides.

**Tasks** Implement reset, GOAWAY, draining, per-stream deadlines, CONNECT and forced connection shutdown. Keep stream-scoped `Request.TLS` access, cancellation, error hooks and HTTP outcomes. Free all retained state before slot reuse.

**Tests** Reset one stream during an upload and keep its neighbours alive. Test streams on both sides of the GOAWAY boundary, an active tunnel, handshakes during shutdown, handler failures before and after headers and a failed final write.

**Proof** `80.3-http2.txt` shows multiplexed progress, window accounting, stream cancellation, shutdown and timings against the synchronous protocol.

## M81: Sockets and DNS

**Prerequisites.** M77–M80, SPEC §17.14, the address, socket and resolver ports in `std/net/` and the M72 system drivers. Preserve the existing import direction from `io/async` to `net`. Keep shared lower-level work under `std/internal/`.

### 81.1 Submit UDP operations

**Goal** Receive and send whole datagrams through the loop (VR-3563).

**Files** `std/{net,io/async,internal/netfd,internal/reactor,runtime}/`.

**Tasks** Share socket attempts with the UDP port. Add bind, connect, send, receive and address results for IPv4 and IPv6. Carry message flags, destination and source addresses and supported ancillary data. Exercise socket options including multicast without requiring an external network.

**Tests** Use loopback peers, empty packets, truncated buffers, bursts, a full queue, cancellation and close with both directions pending. Verify each send produces at most one packet and empty receives do not signal stream EOF.

### 81.2 Cover Unix sockets and other packet endpoints

**Goal** Extend the same ownership contract to local and IP sockets (VR-3564).

**Files** `std/{net,syscall,internal/netfd,io/async}/` and platform fixtures.

**Tasks** Add local stream, datagram, sequenced-packet and socket-pair adapters and the existing IP packet paths. Reuse address encoding, control-message parsing and descriptor passing. Handle stale paths, unlink policy, half-close, adoption and failed transfers. Include Unix listener support in the asynchronous HTTP server where a stream is available.

**Tests** Check exact message boundaries, unnamed peers, descriptor lifetime on truncation or cancellation, half-closed streams and HTTP requests over a local socket. Use scripted results for privileged facilities and report live target coverage separately.

### 81.3 Resolve names without blocking the loop

**Goal** Give every existing resolver operation an asynchronous path (VR-3565).

**Files** `std/net/` resolver and configuration code, `std/internal/dnsmessage/`, `std/io/async/`.

**Tasks** Share the hosts, services, DNS and address-selection logic. Use 81.1 for UDP and §17.6 for TCP. Bound system resolution and configuration file reads with 77.4. Respect custom resolver hooks and isolate cancellation for callers sharing a query. Preserve lookup ownership, error tags and outcomes.

**Tests** Use controlled local answers for forward and reverse lookups, service records, search order, missing names, truncation, TCP retry, malformed replies, timeouts and concurrent cancellation. Hold a system lookup and finish unrelated socket work.

### 81.4 Dial hostnames and configure listeners

**Goal** Combine resolution and connection setup into one operation (VR-3566).

**Files** `std/{net,io/async}/`, dialer and listener tests.

**Tasks** Reuse the dialer's family ordering, fallback delay, local binding, socket options and deadline splitting. Return a single winning connection. Close all other attempts, including simultaneous successes. Expose listener setup that can resolve a service name. Retain direct numeric submissions.

**Tests** Script both address families winning, a stalled first attempt, immediate refusal, total failure, local binding conflicts and cancellation between resolution and acceptance. Verify only one connection escapes and no descriptors remain on failure.

**Proof** `81.4-network.txt` records per-target endpoint support and deterministic resolver, dial and cleanup results.

## M82: HTTP clients

**Prerequisites.** M78–M81, SPEC §17.15 and the client and transport ports including `net/http/httptrace` and `net/http/cookiejar`.

### 82.1 Submit HTTP requests and stream responses

**Goal** Support client and transport calls without blocking a caller on socket I/O (VR-3567).

**Files** `std/net/http/{client,transport,request,response}.vare` and client tests.

**Tasks** Add the operations in §17.15 with explicit loop and result ownership. Share policy for redirects, cookies, proxies, TLS, compression, authentication and trace callbacks. Split header completion from body consumption. Keep the request and its body alive while an upload is in progress. Give blocking custom transports and readers a bounded adapter.

**Tests** Compare local HTTP and HTTPS GET, upload, redirect, cookies, compressed and chunked responses, proxies and failed verification. Pause after headers and read the body later. Test an early response during an upload and cancellation before and after header delivery.

### 82.2 Pool connections and multiplex client streams

**Goal** Reuse connections without replaying unsafe work (VR-3568).

**Files** `std/net/http/transport.vare`, `std/net/http/internal/http2/` and connection pool tests.

**Tasks** Bound per-host and total pending dials and idle connections. Couple reuse to body completion or safe drain. Use M80 for HTTP/2 streams. Apply existing replay checks, connection expiry and idle shutdown. Separate a caller's cancellation from shared work.

**Tests** Count accepted sockets for warm and cold requests. Exercise stale pooled connections, unread bodies, expired deadlines, reset streams, GOAWAY and a non-replayable upload. Check no duplicate writes and no leaked waiters.

### 82.3 Compose async requests inside handlers

**Goal** Demonstrate concurrent outbound calls and bounded forwarding (VR-3569).

**Files** `std/net/http/`, `std/net/http/httptest/`, `examples/http/` and the guides.

**Tasks** Use the continuation path from 79.2 to join two outbound operations, forward a stream and resume the response on the owning loop. Propagate disconnects, deadlines, tracing and handler error routes. Verify the public API handles an upstream and downstream sharing a loop.

**Tests** With one loop, pause one upstream while another request completes. Check a cancelled client, a slow downstream, partial failure, a late reply and overload. Compare outcomes with a synchronous handler under the same request sequence.

**Proof** `82.3-client.txt` compares HTTP/1.1 and HTTP/2 cold and pooled requests, outbound fan-out, cancellation and retained bytes.

## M83: Files and pipes

**Prerequisites.** M77, M81 and SPEC §17.16. Review `std/{os,io,io/fs,syscall}/PORT.md`, the file descriptor implementations and the M74 mapping rules. Keep the existing file APIs usable without a loop.

### 83.1 Submit file operations

**Goal** Prevent disk waits from holding up socket completions (VR-3570).

**Files** `std/{os,io/async,internal/reactor,runtime}/` and file tests.

**Tasks** Add owned file handles and open, read, write, positioned access, seek, stat, truncate, sync and close operations. Share synchronous file rules for append, position, permissions and error metadata. Use supported completion operations or explicitly bounded workers chosen before submission. Never issue an accepted write a second time on another backend.

**Tests** Compare contents, offsets, short counts and EOF with the synchronous paths. Race parallel positioned reads with a serialized writer, sync and close. Force delayed completion after cancellation, a full disk result and slot reuse. Complete a TCP echo while a file operation is stalled.

### 83.2 Cover directories, paths and filesystem interfaces

**Goal** Keep filesystem traversal and metadata work off the loop (VR-3571).

**Files** `std/{os,io/fs,path/filepath,embed,syscall}/` and filesystem fixtures.

**Tasks** Support bounded directory iteration, walk controls, links, path changes, temporary files, permissions and existing root and volume operations. Expose adapters for `fs.FS` and optional interfaces. Complete resident reads directly. Provide bounded work for mappings, synchronization and unmapping, and document when touching a mapped page can still block.

**Tests** Compare walks with the current port for skip, stop, errors, nested roots, symlinks and ordering. Exercise cancellation between batches, a directory removed mid-walk, an embedded resource, a custom slow filesystem and unmap while a view is borrowed.

### 83.3 Stream pipes, standard I/O and copies

**Goal** Transfer large inputs with bounded memory and fair progress (VR-3572).

**Files** `std/{io,io/async,bufio,os,net}/` and copy fixtures.

**Tasks** Adapt standard input and output, terminals, anonymous and named pipes, in-memory pipes and socket pairs. Implement a bounded pump between streams and files. Retain the unwritten suffix on short writes. Use the existing optimized copy paths only when their offset, wrapper and outcome semantics match.

**Tests** Exercise a full pipe, early reader close, zero-length I/O, a producer faster than its consumer, cancellation during a partial write and two crossed copies. Verify binary data, byte counts, EOF, wrapper callbacks, fixed buffer limits and no busy waiting.

**Proof** `83.3-files.txt` records file and pipe transfers, allocation bounds and concurrent TCP progress on each tested backend.

## M84: Processes and notifications

**Prerequisites.** M83 and SPEC §17.16. Review cancellation in §17.3, the process and signal ports, and the M74 owner-thread rules.

### 84.1 Start and reap subprocesses

**Goal** Drive commands, streams and process exit together (VR-3573).

**Files** `std/{os,os/exec,io/async,runtime}/` and a deterministic child process fixture.

**Tasks** Add start, wait, signal, run and bounded output operations. Preserve command lookup, environment, working directory and inherited descriptors. Start output drains before waiting, close input on completion and distinguish process exit from the last pipe EOF. Preserve cancellation and wait delay. Give the wait path capacity independent of stream pumps.

**Tests** Have a child fill both outputs before consuming input. Exercise launch failure, exit status, cancellation during start, timeout after exit, detached handles, excess output and duplicate waits. Check every owned child is reaped and no pipe remains open.

### 84.2 Wait for timers, signals, channels and native events

**Goal** Let a loop serve application events while I/O is pending (VR-3574).

**Files** `std/{time,cancel,os/signal,sync,thread,internal/reactor}/` and event fixtures.

**Tasks** Add registration, delivery and removal for timer resets, tickers, cancellation, signals, channel send and receive, thread completion and existing native event sources. Use the owner wake path, preserve source ordering and coalescing, and prevent delivery to recycled registrations. Ensure cancellation does not consume an unrelated channel value.

**Tests** Race registration with a ready source, cancel with delivery, close with removal and reuse with a late notification. Test channel ordering, stopped timers, a joined thread, signal restoration and an event burst during network traffic.

### 84.3 Integrate remaining host services

**Goal** Provide an explicit path for blocking platform calls and thread-affine work (VR-3575).

**Files** `std/{os/user,syscall,dynlib,crypto/rand,time,thread}/` and platform adapters.

**Tasks** Cover account and system lookups, time zone and trust store loading, platform randomness, dynamic library operations and the remaining system waits from 77.2. Select a bounded worker or the required host thread. Keep callbacks outside loop locks. Preserve the underlying permission, failure and ownership rules.

**Tests** Use controlled blocking providers, callback reentry, affinity checks and teardown with work pending. Distinguish cancellation before dispatch from completed side effects. Verify cleanup of handles and retained arguments.

**Proof** `84.3-host-waits.txt` records child exit, pipe draining, cancellation, event delivery and progress during a stalled system call.

## M85: Database I/O

**Prerequisites.** M77 and M84, SPEC §17.17, `std/database/sql/PORT.md`, `std/database/sql/driver/PORT.md` and the existing fake driver. Require no external database for deterministic tests.

### 85.1 Submit connection and query operations

**Goal** Start database work without waiting for pool admission or a blocking driver (VR-3576).

**Files** `std/database/sql/{sql,ctxutil}.vare`, `std/database/sql/driver/` and fake driver tests.

**Tasks** Add async connection acquisition, ping, prepare, exec and query operations for the existing DB, connection and statement APIs. Keep a single source of truth for connection limits and waiter ordering. Offer optional driver operations and a bounded adapter for existing implementations. Keep submitted arguments and statement state alive through completion.

**Tests** Compare both driver paths. Cancel during pool wait and active execution. Simulate a delayed connection, exhaustion, prepare failure, a closed statement and argument conversion errors. Verify a ready network operation can finish while the database queue is full.

### 85.2 Stream rows and preserve transaction affinity

**Goal** Deliver bounded row batches while preserving driver lifetimes (VR-3577).

**Files** `std/database/sql/` rows, scans, transactions and driver fixtures.

**Tasks** Add async begin, row reads, next result set, close, commit and rollback. Pin the connection and transaction state until completion. Define the expiration of borrowed row values, permit an owned copy, and release driver buffers on early close or cancellation.

**Tests** Exercise empty results, large rows, multiple result sets, a driver reusing its buffer, failed scans, a late row error, commit racing cancellation and rollback after partial execution. Count connections returned and released rows.

### 85.3 Drain driver operations safely

**Goal** Preserve the driver's retry and reset semantics under overload and shutdown (VR-3578).

**Files** `std/database/sql/{driver,internal}/`, the SQL pool and outcome fixtures.

**Tasks** Cover validation, reset, invalid connections, worker saturation, context-aware cancellation and final disposal. Reserve cancellation and cleanup capacity. Distinguish a known unstarted command from an operation whose effect is uncertain. Keep application data out of outcomes.

**Tests** Inject a disconnect before dispatch and after a write. Assert the exact execution count. Delay driver cancellation, exhaust workers, close the DB during a query and verify no in-use connection returns early. Check routes and recording with a distinctive test payload.

**Proof** `85.3-sql.txt` compares the two driver paths, pool bounds, row lifetimes, cancellation, retries and final resource counts.

## M86: Library consumers and hosts

**Prerequisites.** M77–M85, §17.17 and the native and WebAssembly host examples in M74–M76. Use the inventory from 77.2 to cover the remaining consumers.

### 86.1 Adapt readers, writers and CPU-intensive consumers

**Goal** Use existing packages with asynchronous input and output (VR-3579).

**Files** `std/{io,bufio,fmt,encoding,archive,compress,image,mime,text,html,log}/`, consumer fixtures and guides.

**Tasks** Provide streaming source and sink adapters and a bounded job path for synchronous codecs and user callbacks. Support incremental decode, encode, flush, early stop and close. Preserve ordered logging and explicit drain. Cover templates, multipart input, file serving, package loading and other indirect consumers in the inventory. Keep CPU tasks separate from I/O progress and respect borrowed buffers.

**Tests** Feed split JSON and CSV records, multipart parts, compressed archives and an image through slow streams. Cancel a template write, fail a log flush and run a decoder while a socket progresses. Compare output and errors with the direct API. Check retained bytes are bounded for streaming operations.

### 86.2 Integrate native and browser event loops

**Goal** Let a UI host drive the same work without surrendering its event thread (VR-3580).

**Files** `std/{io/async,internal/reactor,syscall/js}/`, native host fixtures and the browser bridge.

**Tasks** Expose bounded polling, the next wake deadline and a host wake hook. Route native callbacks and browser Promise completion to the owning loop. Provide host-backed timers, requests and streams where the host supplies them. Retain data across callback return and remove subscriptions during disposal. Keep single-threaded hosts free of thread and blocking wait dependencies.

**Tests** Run a headless native host and a browser fixture. Deliver network, timer and UI events in alternating order. Test callback removal during delivery, immediate and delayed host results, window closure and disposal with pending work. Assert no callback reaches freed application state.

### 86.3 Verify the platform matrix

**Goal** Expose the actual implementation used on each supported target (VR-3581).

**Files** `std/{io/async,internal/reactor,runtime}/`, `std/README.md`, host fixtures and the target guide.

**Tasks** Exercise the reference poll, Linux and Android readiness, Linux completion, Apple readiness and Windows completion backends. Cover native hosts, WASI, browser and freestanding boundaries. Select the execution path before submission, expose it for diagnostics and preserve explicit backend choices. For each absent native facility document the host adapter where available or the exact capability result.

**Tests** Force each available backend and simulate missing capabilities. Compare completion traces, deadline handling, cancellation and ownership. Distinguish builds, simulated completions and real executions in the matrix. Record missing hardware and toolchains separately.

**Proof** `86.3-platforms.txt` reports each tested operation family, chosen implementation, platform, execution status and teardown.

## M87: Async coverage and performance

**Prerequisites.** M77–M86 and §17.18. Use the baseline from 77.2 and review all remaining open requirements. This milestone verifies the integrations. It does not substitute for stable qualification under rule 14.

### 87.1 Make gaps visible as the library grows

**Goal** Keep the I/O inventory complete and usable (VR-3582).

**Files** The inventory, `cmd/portcheck/`, `std/README.md`, package `PORT.md` files, `docs/{GUIDE,AI_GUIDE}.md` and examples.

**Tasks** Cross-check exported operations and known blocking boundaries against the inventory. Require explicit review of callbacks, platform variants and transitive waits. Give each waiting family a tested example or shared adapter, a cancellation and lifetime contract, and a target matrix. Link memory-only entries to the reason they need no wait. Reconcile aliases, stale entries and new ports. Document the simplest path from a synchronous program to each async option.

**Tests** Add a fixture with an unclassified port, a missing adapter, a hidden callback wait, a memory-only helper and a removed operation. Require diagnostics on gaps and obsolete entries. Compile and run examples for each family and verify the closure of matching requirement rows.

### 87.2 Measure progress and performance under mixed loads

**Goal** Establish where each async path improves throughput, latency, CPU use or capacity (VR-3583).

**Files** Focused Varemara fixtures, implementation evidence and performance notes. Keep the Go and Rust comparison in `varemara-versus-others`.

**Tasks** Compare equivalent synchronous and async workloads with identical data, protocols, connection reuse, worker limits, CPU budgets and compiler settings. Include native builds and optimized GCC and Clang builds with LTO. Compare the prior async HTTP path for regressions. Use repeated runs with warm-up. Report median throughput, p50 and p99 latency, CPU time per completed operation, peak memory, allocations, thread count, failures and variance. Separate setup, cold and steady-state work. Retain fast paths only with evidence, explain regressions and report actual limits.

**Tests** Combine idle and active clients, small and large payloads, TLS handshakes, HTTP/2 streams, slow consumers, lookup delays, file copies, child output and SQL waits. With explicit barriers, prove unrelated work finishes before the stalled operation is released. Repeat shutdown and cancellation with recording enabled and disabled. Verify exact results, bounded resource counts, zero outstanding loans and no leaked processes. Keep timing thresholds out of correctness tests.

**Proof** `87.2-async.txt` records the workload commands, environment, baseline revisions, correctness checks, repeated measurements, remaining gaps and supported target matrix.

## M88: CLI help and performance follow-up

The owner requested these changes after M87. Keep full qualification on
hold. Use the same release line and keep cross-language benchmarks in
varemara-versus-others. Use the published workloads, identify costs and
keep measured improvements without weakening correctness or ownership.

### 88.1 Print help without starting a build

Implement VR-3585 in the dispatcher. Test the output, public commands,
extra arguments, failed writes and forwarding after the run separator.

### 88.2 Measure child process capture

Profile process creation, output collection, waiting and cleanup. Test
both streams, status, truncation and cancellation. Compare the same
short child against Go and Rust under the published CPU budget.

### 88.3 Measure parallel HTTP client requests

Trace the work and handoffs for a pair of small requests. Preserve limits,
request ordering, cancellation, connection reuse and errors. Rerun the
join benchmark and check the existing HTTP server paths.

### 88.4 Measure HTTPS setup and reuse

Separate connection admission, handshake, verification and steady-state
costs. Preserve cryptographic and protocol behavior. Test negotiation,
errors, repeated connections and shutdown. Repeat all three HTTPS cases.
Compare the final build and report any remaining gaps.

## M89: Remaining comparisons

Build on M88. Use the same programs, compiler modes, CPU placement and
checks as the published comparisons. Report losses as well as wins.
Keep the library dependency-free. Full qualification remains on hold.

### 89.1 Worker waits and process capture

Measure wake and transfer costs for a loop awaiting only jobs. Preserve
timeouts, cancellation and closed pipes. Compare file copies and process
capture with Go and Rust under the same CPU allocation.

### 89.2 HTTP joins

Reduce overhead of simultaneous outbound calls without serializing them.
Check errors, partial replies, cancellation and bounded capacity. Repeat
the HTTP join and UDP comparisons.

### 89.3 HTTP server CPU

Measure HTTP/1 and HTTP/2 application and system CPU time. Exercise
partial transfers, persistent connections, streaming and cancellation.
Compare small and larger requests, single and concurrent streams.

### 89.4 TLS and final comparisons

Keep the built-in implementation, negotiation and verification. Measure
fresh and reused connections against Rust and Go. Check compatibility,
authentication errors, stream ownership, shutdown and the final binaries.

## M90: Fresh TLS handshakes

### 90.1 Shared amd64 assembler

Extend the assembler in §14.3 for the integer instructions used by the
AWS-LC routines. Compare every accepted form with independent assemblers,
read the new golden entries and check rejection of invalid operands.
Leave compiler instruction selection and target requirements unchanged.

### 90.2 TLS on Linux amd64

Port the source of the AWS-LC X25519 and P-256 operations used by a
fresh handshake. Select them only on CPUs with the required features.
Keep the existing algorithms as fallbacks. Check aliases and outputs
against those fallbacks, test both backends and repeat the fresh HTTPS
comparison with Go and Rust under the same settings. Keep verification,
negotiation and session behavior intact. Add no linked libraries, binary
blobs or build dependencies.

## M91: Async performance follow-up

### 91.1 HTTP joins and worker dispatch

Measure concurrent outbound calls with the same origin and client load.
Check cancellation, body completion, partial failures, bounded admission,
worker wakeups and draining across multiple loops.

### 91.2 Fresh HTTPS

Measure fresh TLS 1.3 handshakes with verification enabled and no
resumption. Preserve the worker boundary, deadlines, cancellation and
authentication. Compare with Go and Rust under equal CPU limits.

### 91.3 Child process capture

Reduce time spent launching, monitoring and collecting a child with
separate stdout and stderr. Check pressure on both pipes, early exit,
status, cleanup, cancellation and truncation.

### 91.4 HTTP/2 CPU and comparisons

Measure CPU per request with one stream and eight streams over TLS.
Keep flow control, fair dispatch and connection teardown intact.
Recheck all four comparisons on the final build. Publish the trials
and reproduction commands in varemara-versus-others.
