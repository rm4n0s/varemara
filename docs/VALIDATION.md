# Validating a change

Run `go run ./cmd/varemara dev validate` with one mode from the repository root.
It starts `scripts/validate.py` with Python 3.11 or newer and uses the existing Go tests and qualification scripts.
The compiler installed for writing Varemara programs needs none of this machinery.

## During development

Run `go run ./cmd/varemara dev validate -quick` plus focused regressions and
step-specific proofs. For behaviour changes, preview the scope with
`go run ./cmd/varemara dev validate -affected -base <commit> -plan`.
Run only the relevant tests directly if the selection expands to the full suite.

Defer all full validation until every planned milestone is developed. This includes
`-milestone`, `-release`, repository-wide race tests, full coverage, evidence and
randomized campaigns, even when split across workers. Check `-status` before
`-failed` or `-resume`. During development, retry only focused plans.

## Available modes

| Mode | Work |
| --- | --- |
| `-quick` | Go formatting, `varemara fmt -l` for changed Varemara files, vet, lint, build, scheduler tests, changed Go packages or tests, harness checks, a check that each Go package under `cmd`, `internal` and `check` has a statement coverage floor, checks of the generated requirements list, the rules named by test programs and the open requirements list, changed fixtures and two smoke tests. The hello program uses native, GCC, Clang and GCC sanitizers. On macOS, the host smoke tests use Apple clang and the hello program also runs with sanitizers. The time package also exercises WASI when available. |
| `-affected` | Follow Go imports including tests in reverse, run changed fixtures through their complete matrix and broaden to all fixtures when a shared input changes. Preview the selection before running it. |
| `-milestone` | All Go packages with the race detector, the host program and package matrix including both C compilers, optimized builds and sanitizers, changed targets, changed Go and standard library coverage and sampled mutations. Shared changes select all targets. |
| `-release` | Fresh complete race suite split into packages and matrix groups, all available targets, coverage and trace, full mutations and the other full evidence checks. Only explicit continuation can reuse a result on this exact commit. |
| `-status` | Print the last plan, completion counts, failed checks and the current log. |
| `-failed` | Retry failed checks of the last plan first. Use `-resume` afterwards to finish pending work. |
| `-resume` | Recalculate the previous selection and keys, reuse valid work and finish remaining checks. |

When a change touches the exhaustive validator tests, quick mode selects `3.4-hello`, `6.1-packages` and `10.3-threads` from their subtests. The release plan retains the entire corpus.

The quick formatting check uses the same directories as `TestFmtOfTheRepository`.
It checks changed `.vare` files in `std`, `tools`, `examples`, `testdata/run` and
`testdata/vtest`. Diagnostic fixtures under `testdata/errors` can intentionally
contain invalid syntax.

On darwin/arm64 the milestone compares standard library coverage with
`docs/qualification/coverage-floor-darwin-arm64.tsv`. The library selects
different files, system calls and SIMD implementations by target. The
default comparison in `scripts/coverage-std.sh` still uses the Linux
measurements. Both comparisons fail on a missing or missed floor.

Use `-plan` to print the commands and selection without running tests.
Development compares with HEAD by default. For committed changes use `-base <commit>`.
If running `-milestone` after development, pass `-base <preceding milestone commit>`.
The default `main` may lag behind the preceding milestone during validation.
For a release, each shard must use the same commit, source modes, tools and
environment. The runner checks matching keys and recorded log digests on reuse.
It keeps the coverage test transcript and each emulator transcript after that
stage succeeds. Runtime coverage keeps individual completed profiles.
After interruption during a stage without its own checkpoints, the current stage
runs again. The runner checks the source tree again before recording overall success.
An ordinary development step requires quick checks and focused regressions.
A larger change can take hours even in affected mode. There is no time guarantee.

On Apple silicon the symbol, variable scope and breakpoint tests run without
launching a program in LLDB. With developer mode off, unattended runs skip
the live debugger test. For a session with interactive authorization use
`VAREMARA_TEST_LLDB=1 go test -race -count=1 -run '^TestDebugLLDB$' ./internal/e2e`.
This lets LLDB ask macOS for permission to launch the program. Finish the
authorization dialog before starting other checks that use `leaks`.

## How to read the results

The private directory `$(git rev-parse --absolute-git-dir)/validation` contains
`last.json`, `history.json`, raw logs, tool descriptions, results and shard reports.
The logs retain each Go case name, outcome, duration, skips and diagnostics.
Rerun the same plan with `-fresh` after changing an external input such as a sysroot,
system library, emulator configuration, CPU or reference checkout.
Keep the source tree fixed while a job runs. Stop it before editing.
Use Ctrl-C for an orderly stop. The runner saves passing variants and their log
checksums before it exits. A crash can require repeating the active queue.
During a matrix run, `-status` shows finished groups, finished variants and active
configurations from the live log. The completed count advances when the runner
has checked the results and saved their records.

Each result key includes a source digest, command, target selection, toolchain and environment.
Each matrix group additionally depends on its own fixtures. Changes to ordinary
sources conservatively invalidate all groups. Editing only a package's tests
leaves unrelated packages reusable. The runner never treats an old hand-written
log, a failed check or an availability skip as evidence of executing a variant.
On macOS, `build-linux-amd64` compares the bytes produced by the explicit
Linux target and a compiler told it runs on Linux. For a program with C files
it compares object files. Under Go coverage the Linux comparison compiler
uses private copies of the two packages that select the target. Go 1.27.3
instrumented their original files when given the ordinary source overlay
(QUESTIONS 1308). A separate skip for `host` or a run variant means
that program did not execute there. Review skips and missing tools before tagging. A pass has the scope of its mode.
Qualification still requires the step-specific proofs and checks in the implementation guide.

Each Go invocation uses `-race -count=1` and an outer timeout. A test has its
own copy of the prebuilt tools and a private native cache. Instrumented tools
are built separately. Strict C rules and clang-tidy share generated files
inside one run. Development host C checks can reuse an object after preprocessing
with the same compiler, sources, flags and headers. They relink and execute it.
The development wrapper only caches ordinary generated C compilation jobs with a work directory prefix map. User C, adapters, stack reports, LTO and instrumented jobs bypass it. Checked builds, cross builds and qualification omit the object cache.
The runner stores no compiler cache inside a release or in the Git index.

The release plan runs the distinct full evidence rows with `-only` and uses dedicated scripts for coverage and trace. The coverage helper and trace run together to share the instrumented transcript. The race suite
supplies the tests for checked, strict, Windows, WebAssembly, reproducibility,
stack, flow, anomalies and rewrite checks. The validator comparisons and
strict rules also run there. Keep the individual logs and evidence directories
together. A single row's summary describes only that invocation.
The standalone `scripts/evidence.sh -full` remains available for a self-contained
qualification directory.

### Reviewing mutation timeouts

`cmd/mutants` includes unreviewed timeouts in its raw count of killed mutants
and reports their number separately. Before accepting a timeout as a detection,
check that the unchanged program runs and the mutation reproduces the hang.
If unrelated programs also fail to start, preserve the log and leave the affected
results inconclusive. Once the host recovers, use `-again` with the same log
to retry slow and surviving cases. If launch failures affected other verdicts,
repeat those checks with a fresh log. See [SPEC §22.7](SPEC.md#227-random-programs-and-mutants).

## Scheduling

Use one controller per Git repository. The default worker count is half the
available processors, rounded down, with a minimum of one and a maximum of
eight. The default memory budget is 24 GiB. Each slot counts as 3 GiB when
planning concurrency. Actual memory depends on the tests and compiler flags.
The scheduler does not enforce a RAM limit. Use `-jobs 4 -memory-gb 12` to
limit a run to four workers. To run twelve, specify both `-jobs 12` and
`-memory-gb 36` on a machine with sufficient headroom.

Within a priority level the program and package matrices share one Go test
worker pool. A worker can take another configuration of the same package as
soon as it is free. Failed groups, smoke cases and changed fixtures have
priority. The queue also uses the previous run's durations. The controller
runs other commands and evidence stages separately.

Keep fixtures that share files, socket names or process state in the
serial list in `internal/e2e/matrix_test.go`. Wine configurations of one
program share a prefix and run in sequence. Cache replay stays inside the
same test as its initial build. Updating golden files keeps the original
ordering. The controller assigns `VAREMARA_C_JOBS=1` to each worker so nested C builds share the outer budget. Individual tests and programs can still start their own processes or threads.

For a separate C build, `-j N` and `VAREMARA_C_JOBS` cap concurrent C compilers. `VAREMARA_C_MEMORY_MB` limits the planning allowance in MiB. The planner uses at most three quarters of detected RAM, takes account of the Go memory limit and allows 512 MiB per job. At least one job runs. The operating system still manages actual allocations.

After development, for two trusted machines with matching checkouts, tools, environment and worker budgets,
run the following commands on separate machines and bring their reports together
in the same ignored exchange directory on the collecting machine.

```sh
go run ./cmd/varemara dev validate -release -jobs 4 -shard 1/2 -exchange evidence/workers
go run ./cmd/varemara dev validate -release -jobs 4 -shard 2/2 -exchange evidence/workers
go run ./cmd/varemara dev validate -release -jobs 4 -collect 2 -exchange evidence/workers
```

Archive logs from every worker. Work assignment is deterministic. Collection
requires exactly the expected successful checks for each index and the same
plan identity. Reports are unsigned local records.
No network service, remote execution or GitHub Actions are involved.

## Branch publication and integration

Under [rule 14](IMPLEMENTATION.md#rules), push each step or fix branch after
its focused checks and commit with `git push --no-follow-tags -u origin <branch>`.
Verify the remote tip. Continue from that commit while full validation is pending.
List any deferred checks and proofs in the step log.

After the milestone's quick and focused checks pass, fast-forward `main` and
push the step tags and the annotated `vX.Y.Z-alpha.N` tag under rule 14.
The alpha is experimental. Its release notes list the checks run and deferred.

After all planned milestones are developed, subject to owner instructions,
qualify a clean, published candidate with its final version set. Full validation
means `go run ./cmd/varemara dev validate -release` plus any deferred checks
and proofs it does not cover. This command runs tests and publishes nothing.
The separate `varemara build -release` requests an optimized build.
Only the exact fully validated candidate may receive a plain version tag.

The one-time commands for the earlier RISC-V and Windows commits are in
[step 65.1](IMPLEMENTATION.md#651-incremental-development-and-resumable-qualification).

## GitHub release assets

While the repository is private, keep releases source-only. Once it is public,
use this procedure for each new product version. If visibility is unknown,
hold the upload. Keep the existing repository visibility and publish versioned
downloads from a trusted machine.

1. Confirm the remote annotated version tag points to the intended commit.
   Build from a clean checkout of that tag on trusted machines. Package the
   compiler and matching validator for each supported host OS and architecture.
   Identify the host in each archive name. A compiler target can differ from
   the machine that runs the compiler.
2. Check the reported versions and run a small program on each host before
   publication. Include the licence and notices. Generate `SHA256SUMS` for
   the final archives. Keep generated files outside Git.
3. Create a [GitHub Release](https://docs.github.com/en/repositories/releasing-projects-on-github/about-releases)
   for the existing version tag. When using the [GitHub CLI](https://cli.github.com/manual/gh_release_create),
   use `--verify-tag` and mark each alpha with `--prerelease`. Include the
   tested platforms, missing builds, known limitations and validation status.
   Attach the archives and checksums. Never replace an existing asset silently.
4. Verify the published tag, pre-release status and downloaded checksums.
   Report the release link or any missing permissions or assets separately
   from the Git push. A successful push alone does not publish binaries.
