# AGENTS.md

Repository guidance for Codex and other coding agents, adapted from [CLAUDE.md](CLAUDE.md). Read that file for the complete project conventions and Claude-specific workflow.

## Specification and scope

- [docs/SPEC.md](docs/SPEC.md) defines Varemara's behavior. Read the sections the task references before changing code. For backends, lowering, or the runtime, also read §21 on layouts.
- [docs/IMPLEMENTATION.md](docs/IMPLEMENTATION.md) defines the sequence, prerequisites, tests, and proofs for each step. Read its Rules and Conventions and the relevant prior entries in [docs/IMPLEMENTED.md](docs/IMPLEMENTED.md).
- Work on the requested task and branch. Use a separate `feat/step-<id>-<slug>` branch for each formal step unless the owner directs work to an integration branch. Keep to the current step and honor its prerequisites. Record unresolved design choices and blockers in [docs/QUESTIONS.md](docs/QUESTIONS.md) with the date, step, decision, rationale, and what would change under a different decision. Update the spec on the same branch when a decision changes it.
- Carry out Codex work directly when the owner assigns it to Codex. When the owner requests parallel workers, give each independent work, a separate worktree and branch, an agreed resource limit, and a distinct range for question entries. Claude model selection and reviews are documented in [CLAUDE.md](CLAUDE.md). Milestones use the standard checks in place of a review agent.
- Keep concurrent work intact. Fetch and inspect upstream before integrating updates. Verify the base before combining changes from other worktrees or machines.

## Compiler and standard library

- The compiler is in Go. `cmd/varemara/` is the CLI and `internal/` contains the front end, lowering, C and native backends, assembler, executable writers, and build orchestration. Keep `check/` and the compiler independent in both directions. The rules for the validator live in [docs/qualification](docs/qualification).
- Prefer the Go standard library and keep cgo out of the compiler. `github.com/rm4n0s/errors` is the approved external dependency. Handle or return errors, document exported identifiers, use table-driven tests, and avoid mutable package-level state.
- Read the matching version of the error dependency's full `AI_GUIDE.md` before changing code that creates, propagates, logs, or tests errors. Use the tagged constructors in the function that fails, tag outside errors once on entry, and pass internal errors through untouched as `error`. Use tag constants for matching and route assertions. Use `errors.Async` at goroutine submission when an error crosses that boundary and `errors.Join` for several failures. Log through `slog` using the `err` attribute. See [CLAUDE.md](CLAUDE.md) for constructor, metadata, sentinel, and route examples. Report user source mistakes as diagnostics with file, line, and column.
- Follow the spec when the backends disagree. The native backend prioritizes compile speed. The C backend supports optimized release builds.
- Use the pinned sources and test cases in `reference/` for the Go standard library and the behavior of `rm4n0s/errors` and `rm4n0s/destiny`. Keep `reference/` out of imports, vendoring, and commits. Record copied or ported material, its source, and its license in `NOTICE` and put license text under `third_party/` in the same step. Credit published methods implemented from scratch as such.
- For standard library ports, preserve Go names and behavior under SPEC §17.1. Audit allocation lifetimes with the tracking allocator, document omissions in the package's `PORT.md`, and run `go run ./cmd/portcheck <import path>`. Follow [std/README.md](std/README.md) and [std/PORT-TEMPLATE.md](std/PORT-TEMPLATE.md). Follow SPEC §17.4 for SIMD candidates, preserve the generic implementation, test it against the vector implementation, and retain the latter when measurements show a speedup.

## Checks and proof

- Run `go build ./...` for a compiler build. Run `git ls-files -co --exclude-standard '*.go' | xargs -r gofmt -l`, `go vet ./...`, `golangci-lint run`, and `go test -race ./...` before calling an implementation task finished. Scope formatting to repository files because `reference/` contains upstream Go code. Report any checks that failed or were skipped.
- Verify generated C with the repository's warning-as-error flags and applicable C compilers, plus its address and undefined-behavior sanitizer variants. Compare backend output and exit status where both backends apply. Read every changed golden file. Keep test cases within specified behavior. Preserve and explain platform skips, and mark threaded test programs or packages with `tsan` as required.
- Add a reproducing test for a fix. For new compiler failures, assert the unique tag and error route. When changing language behavior, check the associated examples and documentation, including the snippets tested by `docs/docs_test.go`.
- On macOS, use Apple clang and `pgrep -fl`. Follow [scripts/README.md](scripts/README.md) for shell portability. Perform M50–M52 on an Apple Silicon Mac with Xcode. Use `scripts/repro-compare.sh` with the Linux baseline at the recorded commit for M50.1.
- When a step calls for a proof, generate just the named transcripts with `scripts/proof.sh` and read each one. Record completed steps in `docs/IMPLEMENTED.md` after the required checks and proofs. For milestone publication, follow rule 14 in [docs/IMPLEMENTATION.md](docs/IMPLEMENTATION.md), including the full race suite on the final commit, a fast-forward merge, and annotated step and version tags.

## Repository boundaries

- Never commit directly to `main`, move or delete a tag, or add GitHub Actions. Use imperative commit subjects and link an issue when applicable.
- Regenerate `*_gen.go` with `go generate ./...`. Keep secrets, `.env` files, and build outputs out of commits. Generated outputs that are intentional fixtures belong under `testdata/`.
- Use `timeout -k` for test, proof, and check processes. Stop them when finished and verify that none remain.
- Keep filesystem inspection inside this project. The documented exceptions are pinned references, dependency source in the Go module cache, and system C headers, including the platform SDK headers required by the step. Ask the owner for any other file needed from outside the project.
