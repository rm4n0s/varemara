# CLAUDE.md

Guidance for Claude Code when working in this repository (Go, hosted on GitHub). The development process is the one of `rm4n0s/glutter`, adapted to a compiler.

## Project
Varemara is a programming language. Its compiler is written in Go and has two backends (SPEC §16.3): a native one that writes machine code and the executable itself, for everyday builds that must be very fast, and one that writes C for gcc or clang, for release builds and for targets the native one does not know. The C backend is built first; from then on the tests run every test program through both and compare. The language is as simple as Go, manages memory the way Odin does (an implicit context with allocators, `defer`, no garbage collector), and has the ideas of `github.com/rm4n0s/errors` and `github.com/rm4n0s/destiny` built in: tags, routes, metadata, and a route that continues on another thread. Its standard library is Go's, ported package by package (SPEC §17). Threads and channels are packages of that library, not part of the language.

**`docs/SPEC.md` is the source of truth.** Read the sections that cover a task before starting it. If the code and the spec disagree, or a task needs a decision the spec doesn't make, ask instead of guessing. When a decision changes, update the spec on the same branch.

The owner approved the design on 2026-12-11 and asked for the steps, which are in `docs/IMPLEMENTATION.md`. Section 2 of the spec marks what the owner decided (O) and what the spec proposed (P); a P decision stands unless the owner changes it.

## Commands
- Build: `go build ./...`
- Test: `go test -race ./...`
- Format, vet, lint: `git ls-files -co --exclude-standard '*.go' | xargs -r gofmt -l` (never `gofmt -l .`: `reference/` holds Go files that are not ours), `go vet ./...`, `golangci-lint run`
- The compiler's own commands (SPEC §16.1): `varemara build`, `run`, `test`, `cant <Func>`, `grows <Func>`, `version`, run during development as `go run ./cmd/varemara ...`
- On a Mac: `gcc` is clang, so the C compiler is `clang` alone; the scripts run with the tools of macOS (`scripts/README.md` has a table of what is different, and `go test ./scripts` refuses a script that uses what a Mac lacks); `pgrep -fl <name>` in place of `pgrep -a`, which prints no names there; `scripts/repro-compare.sh` compares the Linux programs that a compiler on a Mac writes with those of Linux (`-target linux/arm64`, the one that it writes there)

## Definition of done
Before reporting a task as finished, run `gofmt`, `go vet ./...`, `golangci-lint run` and `go test -race ./...`, and fix anything they report. Say so explicitly if any step was skipped or failed. Also:
- The C that the C backend writes builds without warnings with both `gcc` and `clang` (`-std=c11 -Wall -Wextra -Werror -Wno-overflow -Wno-type-limits -Wno-tautological-compare -fwrapv -fno-strict-aliasing -ffp-contract=off -fno-math-errno`)
- The test programs built through C run clean under the address and undefined-behaviour sanitizers (`-fsanitize=address,undefined`)
- From the first step of the native backend on (SPEC M11): every test program gives the same output and the same exit code with both backends
- Every new exported identifier has a doc comment
- Every changed golden file (generated C, program output) has been read, not just regenerated

## Layout
- `docs/SPEC.md` is the language and compiler specification
- `docs/IMPLEMENTATION.md` is the step-by-step plan; `docs/IMPLEMENTED.md` logs finished steps; `docs/implemented-proofs/` holds each step's proof transcripts
- `README.md`, `docs/GUIDE.md` (the language for somebody who knows Go) and `docs/AI_GUIDE.md` (the rules for AI coding assistants) are for people who write Varemara. `docs/docs_test.go` compiles every block of code in them, and runs the ones with an output: a change of the language changes them in the same step
- `reference/` (git-ignored) holds pinned copies of `rm4n0s/errors` and `rm4n0s/destiny`, whose behaviour the language reproduces, and of Go's source (`reference/go`), whose standard library is ported. Never import, vendor or commit it
- `third_party/go/LICENSE` and `NOTICE` carry Go's licence from the first ported file on (SPEC §17.1)
- Tests live next to the code (`foo_test.go`); golden files live in `testdata/` of their package
- `cmd/varemara/` is the command; `cmd/portcheck/` compares a package of `std` with the Go package that it is ported from (SPEC §17.1); `cmd/varesmith/` writes random programs, and `cmd/varereduce/` makes a program with a difference small, and `cmd/mutants/` changes the Go code of a backend one place at a time to see which changes the tests notice (SPEC §22.7). `internal/` holds the compiler (SPEC §16.3): `source`, `token`, `lexer`, `ast`, `parser` (the front end), `types` (names and types), `routes` (the call graph, the tag sets, the check of route literals), `lower` (the lowered form that both backends read), `rewrite` (the table of the rewrite rules with their proofs, SPEC §22.6; a place that replaces an operation because of a constant or of what stands beside it asks this table, and `docs/qualification/REWRITES.md` lists it), `cgen` (the C backend), `native` (the native backend, a package per processor), `asm` (the assembler), `obj` (object files and executables), `build` (packages, the cache, running the C compiler), `hosttest` (what the machine of the tests can do, for the packages that `testutil` imports: GNU `as` or clang in its place, running a program for Linux on x86-64; each skips the test with the reason; and `ToldLinux`, which on another machine still builds the native programs of the skipped tests), `testutil` (what the tests of several packages share: `ErrorCheck` for the programs that must not compile, `RunProgram` for the ones that run, `RunTests` for the packages with tests written in Varemara), `destinycompat` (the test that the Go package `rm4n0s/destiny` and Varemara read each other's recordings; its directory `gen` is a Go module of its own, built against `reference/destiny`, so the compiler does not depend on that package), `mathcompat` (the test that every file of `std/math` is Go's file and that its functions give the bits of Go's Go code: it builds `testdata/run/11.6-bits` in Go against a copy of `reference/go/src/math`), `complexcompat` (the test that the programs `testdata/run/39.2-complex-*` print what the same programs print in Go, which is where their golden output comes from), `e2e` (the tests that build and run every program of `testdata/run`, and that run `varemara test` on every package of `testdata/vtest` and on the packages of `std` that have tests, with the native backend unless the directory has a file `skip-native`, with gcc and clang, plain, sanitized and optimized, and under the thread sanitizer when the directory has a file `tsan`)
- `check/` and `cmd/varecheck/` are the validator (SPEC §22.5): `lowered` reads the file of the lowered form, `elf` executables and object files, `x86` decodes instructions and says what each does, `meaning` says what the operations of the lowered form do, `native` compares the native backend's code with it, `c` the C of the C backend, `faults` makes wrong code for the tests; `testbuild` is what its tests share. It is written from the documents under `docs/qualification/`, imports nothing of the compiler, and no package of the compiler imports it (`check/imports_test.go`)
- `std/` is the standard library in Varemara (`.vare` files), the runtime included (SPEC §16.6); it is embedded in the compiler. It is the module `std` (`std/vare.mod`): `go run ./cmd/varemara test std/<package>` runs the tests of a package of it (SPEC §15)
- `examples/` holds example programs
- `editors/` holds what an editor needs (SPEC §25.8): the grammar in the TextMate format and its test, the syntax file of Vim, and the configuration of Neovim, Helix and Emacs for `varemara lsp`
- `scripts/` holds the scripts, listed in `scripts/README.md`: `proof.sh` writes the proof of a step

## Go conventions
- Never ignore a returned error; handle it or return it
- Tests are table-driven
- No global mutable state. Package-level read-only values are fine and are never reassigned
- Prefer the standard library. Allowed dependency: `github.com/rm4n0s/errors`. Ask before adding any other
- No cgo in the compiler. It writes C and machine code; it never links C into itself
- What a Varemara program does is defined by the spec (SPEC §7.1), never by what a backend happens to do. When the two backends disagree, one of them is wrong; find out which from the spec, and never change a test to hide it
- The native backend is for speed of compiling: a change that makes programs faster and the compiler slower belongs to the C backend

## Port, don't invent
When `rm4n0s/errors` or `rm4n0s/destiny` has a behaviour (how a route is written, where it starts, how names are matched, what `Async`, `Fork`, `Branch` and `Here` do to a path, the tape, the format of a dump), the language keeps it. Read the library's `AI_GUIDE.md`, `SPEC.md` and tests under `reference/` and port the cases as tests. A difference from the libraries is a decision of the spec, with its reason.

**Whatever is copied gets a notice** (the owner's rule, 2026-12-11, SPEC O29): code that is copied or ported from anywhere (Go, the two libraries, the reference code of a paper, another project) is named in `NOTICE` with its source and licence, and the licence text goes under `third_party/`, in the same step. Code written anew after a published method is named too, as such.

**SIMD wherever a ported function can have it** (the owner's rule, 2026-12-11, SPEC O28 and §17.4): the `PORT.md` of every ported package has a section "SIMD" that lists each function whose work is a loop over bytes or numbers. Before the vectors exist (M24) that list is what M25 works from; from then on the SIMD version is written with the port. The ported body stays as `...Generic`, the two are compared by a test, and the SIMD version stays only when it is measured faster.

The same holds for the standard library: a package is ported from Go's source under `reference/go`, with Go's names, behaviour and tests, changed only by the conventions of SPEC §17.1 (the allocator as the last parameter, `cant` in place of an `error` result). Go's code never frees: review every ported function for what it allocates, and test it under the tracking allocator. What cannot be kept is left out and listed in the package's `PORT.md` with the reason. `go run ./cmd/portcheck <import path>` prints what a port lacks, and a step of the library is done only when it prints nothing; `std/README.md` has the conventions and the table of the packages, `std/PORT-TEMPLATE.md` the headings of a `PORT.md`.

## Error handling
The compiler itself uses `github.com/rm4n0s/errors` (v0.3.2) for all of its errors, the way its `AI_GUIDE.md` says. This is a requirement of the project owner: read the whole guide (it is in the module cache, `$(go env GOMODCACHE)/github.com/rm4n0s/errors@v0.3.2/AI_GUIDE.md`) before you write or change code that makes, returns, logs or tests an error, and again when the dependency version changes. Never use `fmt.Errorf`, and never import the standard library `errors` package under the name `errors`.

**Creating errors**
- New failure with a fixed message: `errors.New("Tag", "message", "key", value, ...)`. It always has a tag and a message
  - Tag: short PascalCase name of the thing the function cannot do, e.g. `UnexpectedToken`. Declare it as a constant next to the code that produces it (`const tagUnexpectedToken = "UnexpectedToken"` at the end of the file; exported as `TagX`, with a doc comment, when another package matches on it)
  - Trailing arguments are key/value metadata pairs with string keys, e.g. `"file", name, "line", line`. Give all of them in this one call; never chain `SetMetadata` after `errors.New`
- New failure with a formatted message: `errors.NewErrf("Tag", "format %s", arg)`
- Wrapping an error that comes from outside this module (the standard library, the C compiler that was run, any third-party package): `errors.NewErr("Tag", err)`, once, where it first appears. `NewErr` and `NewErrf` take no metadata: add it with one `.SetMetadata("key", value, "key2", value2)` call. `NewErr(tag, nil)` panics, so call it only inside `if err != nil`
- Call the constructor in the function that fails, never in a helper that builds and returns the error: the route is the call stack at the constructor, and a helper adds a frame that is not the failing function
- A sentinel for `errors.Is` is a struct literal, `&errors.Error{Tag: TagX}`. Never write `var ErrX = errors.New(...)` at package level: its route is `init`

**Propagating errors**
- Every error is tagged exactly once. If the error came from a function of this module, return it untouched: `return err`. Re-wrapping it would replace the Tag and the stack and break route tests
- Functions return the plain `error` interface, never `*errors.Error`
- `errors.FromError(err)` is a plain type assertion. It fails if something else wrapped the error, so don't wrap these errors with anything

**Goroutines**
- Work whose error leaves its goroutine is handed off through `errors.Async`, called before the `go` statement, never inside the goroutine. For a pool or a queue, call it where the job is submitted
- Errors of several goroutines are combined with `errors.Join` and read back with `errors.All(err)`

**Inspecting and logging errors**
- `appErr, ok := errors.FromError(err)`, then use `appErr.Tag`, `appErr.Metadata`, `appErr.Message`
- Branch on the tag constant or on `errors.Is(err, sentinel)`, never on a string literal, `Message` or `Error()`
- Log with `slog` and pass the error as the attribute `"err"`. Do not call `ToJson` or `json.Marshal` on an error to log it

**Testing errors**
- Every new failure case gets its own unique Tag and a test that asserts the route, not just that an error occurred:
  ```go
  appErr, ok := errors.FromError(err)
  if !ok {
      t.Fatalf("expected *errors.Error, got %T", err)
  }
  if !appErr.HasRoute("Parser.parseFunc->Parser.expect.UnexpectedToken") {
      t.Errorf("unexpected failure path: %s", appErr.Route())
  }
  ```
- `HasRoute` matches by substring: give the path from the entry function you call down to `.Tag`. Print `appErr.Route()` when an assertion fails

A mistake in a Varemara program (a syntax error, a type error) is not an error of the compiler: it is a diagnostic with a file, a line and a column, which the spec defines. A compiler error is something the compiler itself cannot do (read a file, run the C compiler).

## Git and GitHub
- Never commit or push directly to `main`; work on a branch named `feat/...` or `fix/...`
- **Exception:** if `docs/IMPLEMENTATION.md` lists steps, follow its Rules section for them. Each step is done on its own branch, one at a time, with its entry in `docs/IMPLEMENTED.md`; the next step starts from that branch. **A milestone is merged and pushed only when its last step is committed and the standard checks and the whole `go test -race ./...` pass on that commit** (the owner's rule of 2026-12-19, which ends the reviews of the rules of 2026-12-12 and 2026-12-16): see "Who does the work" below. Never commit work for a step directly on `main`
- **Tags:** after the merge of a finished milestone into the local `main`, tag the commit of each of its steps with an annotated tag `step-<id>` (e.g. `step-2.3`); a step counts as finished when the tag is on the local `main`. Never move or delete a tag. Every milestone has a version (`v0.0.1` for M0 and so on, listed in rule 14 of `docs/IMPLEMENTATION.md`): make its annotated tag on the last commit of the milestone and publish it with the milestone, without asking
- Commit messages: imperative mood, e.g. "Add the lexer"
- PRs: short description, link the issue (`Closes #123`), keep them small
- No `.github/` directory and no GitHub Actions workflows: never add them. The checks are run locally
- This machine pushes over SSH (`git@github.com:rm4n0s/varemara.git`). The `gh` CLI may not be logged in; do not depend on it

## Who does the work
The owner's rule of 2026-12-19: "From now on opus will work on the steps." It replaces the rules of 2026-12-12 and 2026-12-16 on agents and reviews.
- **The steps are done by Opus (Opus 5.5) in the session itself.** No agent is started to review a milestone, and no agent but the one of the next point implements a step or fixes a bug.
- **As many Opus agents as there is independent work for may work in parallel** (the owner's rule of 2026-12-23: "Go all out on agents, you can start as many parallel agents as you want"; it ends the limits of one to five agents of 2026-12-21 to 2026-12-23): Opus at high effort, each on work that does not depend on the session's or on the others' (a later milestone, a part of a step, a review of code that no other one reads), on a worktree and branches of its own. Each keeps the memory caps that the session gives it (all of them together stay below the memory of the machine), numbers its questions in `docs/QUESTIONS.md` from a range of its own, and commits on its branches; the session rebases them, runs the checks of the milestone, merges, tags and pushes.
- **One Fable agent reviews all the code and fixes the bugs that it finds** (the owner's rule of 2026-12-23: "Put one fable agent to review all the code and if there is any bugs fix them"): once, on a branch of its own above M30, each fix with a test that fails without it. The session takes its commits over, runs the checks and publishes them.
- **A milestone has no review agent.** When its last step is committed, run the standard checks and the whole `go test -race ./...` on that commit. A failure is fixed in a commit at the end of the milestone (`M58 fix: <imperative summary>`), with a test that fails without the fix, and the checks run again.
- **Only then:** merge the milestone into `main` by fast-forward, make the step tags and the version tag, and push the branches, `main` and the tags.
- While the whole run of a milestone goes on, the steps of the next one may be worked on, on branches above its last commit.

## Working through the steps
- Never stop to ask for confirmation, and never end a turn with a question such as "Should I start the next step?", until every step in `docs/IMPLEMENTATION.md` is finished (through the last one). After a step is finished (committed with its entry and its checks), report it briefly and start the next step in the same turn
- **Never stop for a question** (the owner's rule, 2026-12-11): write it to `docs/QUESTIONS.md` with the choice you made and why, and go on (`docs/IMPLEMENTATION.md`, rule 9). The owner reads that file and answers there or in a message; an answer that changes a choice is a fix step
- **Every finished milestone is published with its version tag once its checks and its whole run pass**, without asking (`docs/IMPLEMENTATION.md`, rule 14, has the list of versions)
- Steps are done one at a time, in the order of their ids, never several at once
- A request such as "publish to main" that is already satisfied gets a one-line answer, then work continues with the next step

## Don't
- Don't edit generated files (`*_gen.go`); regenerate them with `go generate ./...`
- Don't commit secrets or `.env` files
- Don't commit a compiled program, an object file or the C that the compiler wrote, except golden files under `testdata/`
- Don't leave processes running: every program started for a test, a proof or a check is stopped when it is no longer needed (run it under `timeout -k`), and `pgrep -a` shows nothing left before a task is reported done
- Never look for, list, open or read files outside this project folder. If something outside it is needed, ask the user to provide it. Exceptions: dependency source in the Go module cache, system C headers (`/usr/include`), and `reference/`

## Testing notes
- Every error Tag of the compiler has a route test
- The compiler is tested from end to end with programs under `testdata/`: each one is built with every backend that exists, run, and its output and exit code are compared with a golden file. A test program has no behaviour that the spec leaves undefined (SPEC §7.1) and nothing that depends on the timing of threads
- A package with tests in Varemara under `testdata/vtest` has `want.txt` (the report, byte for byte), or `want-fail` when its tests must fail (lines of the report, in their order); `want.exit` and `want.stderr` are as for a program that runs
- A test program or a package of tests that starts threads has a file `tsan`: it is also built with `-sanitize-threads` and must run without a report
- A fixed issue gets a test program that reproduces it
