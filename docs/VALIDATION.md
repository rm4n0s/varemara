# Validating a change

Run `go run ./cmd/varemara dev validate` with one mode from the repository root.
It starts `scripts/validate.py` with Python 3.11 or newer and uses the existing Go tests and qualification scripts.
The compiler installed for writing Varemara programs needs none of this machinery.

| Mode | Work |
| --- | --- |
| `-quick` | Format, vet, lint, build, scheduler tests, changed Go packages or tests, harness checks, a check that each Go package under `cmd`, `internal` and `check` has a statement coverage floor, a comparison of declared tests with the open requirements list, changed fixtures and two smoke tests. The hello program uses native, GCC, Clang and GCC sanitizers. On macOS, the host smoke tests use Apple clang and the hello program also runs with sanitizers. The time package also exercises WASI when available. |
| `-affected` | Follow Go imports including tests in reverse, run changed fixtures through their complete matrix and broaden to all fixtures when a shared input changes. Use this after changes to compiler semantics. |
| `-milestone` | All Go packages with the race detector, the host program and package matrix including both C compilers, optimized builds and sanitizers, changed targets, changed Go and standard library coverage and sampled mutations. Shared changes select all targets. |
| `-release` | Fresh complete race suite split into packages and matrix groups, all available targets, coverage and trace, full mutations and the other full evidence checks. Only explicit continuation can reuse a result on this exact commit. |
| `-status` | Print the last plan, completion counts, failed checks and the current log. |
| `-failed` | Retry failed checks of the last plan first. Use `-resume` afterwards to finish pending work. |
| `-resume` | Recalculate the previous selection and keys, reuse valid work and finish remaining checks. |

On darwin/arm64 the milestone compares standard library coverage with
`docs/qualification/coverage-floor-darwin-arm64.tsv`. The library selects
different files, system calls and SIMD implementations by target. The
default comparison in `scripts/coverage-std.sh` still uses the Linux
measurements. Both comparisons fail on a missing or missed floor.

Use `-plan` to print the commands and selection without running tests.
Development compares with HEAD by default. For committed changes use `-base <commit>`.
For `-milestone`, pass `-base <preceding milestone commit>`.
The default `main` may lag behind the preceding milestone during validation.
For a release, each shard must use the same commit, source modes, tools and
environment. The runner checks matching keys and recorded log digests on reuse.
It keeps the coverage test transcript and each emulator transcript after that
stage succeeds. Runtime coverage keeps individual completed profiles.
After interruption during a stage without its own checkpoints, the current stage
runs again. The runner checks the source tree again before recording overall success.
An ordinary development step requires quick checks and focused regressions.
A larger change can take hours even in affected mode. There is no time guarantee.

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
it compares object files. A separate skip for `host` or a run variant means
that program did not execute there. Review skips and missing tools before tagging. A pass has the scope of its mode.
Qualification still requires the step-specific proofs and checks in the implementation guide.

Each Go invocation uses `-race -count=1` and an outer timeout. A test has its
own copy of the prebuilt tools and a private native cache. Instrumented tools
are built separately. Strict C rules and clang-tidy share generated files
inside one run. Development host C checks can reuse an object after preprocessing
with the same compiler, sources, flags and headers. They relink and execute it.
Checked builds, cross builds and qualification omit the object cache.
The runner stores no compiler cache inside a release or in the Git index.

The release plan runs the distinct full evidence rows with `-only` and uses dedicated scripts for coverage and trace. The coverage helper and trace run together to share the instrumented transcript. The race suite
supplies the tests for checked, strict, Windows, WebAssembly, reproducibility,
stack, flow, anomalies and rewrite checks. The validator comparisons and
strict rules also run there. Keep the individual logs and evidence directories
together. A single row's summary describes only that invocation.
The standalone `scripts/evidence.sh -full` remains available for a self-contained
qualification directory.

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
ordering. The worker limit applies to the matrix, and compilers and
individual tests can start their own processes or threads.

For two trusted machines with matching checkouts, tools, environment and worker budgets,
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

Under [rule 14](IMPLEMENTATION.md#rules), publish the working branches before
milestone validation. After step checks and commits, push each branch with
`git push --no-follow-tags -u origin <branch>` and verify the remote tip.
Other developers can now start from that commit while validation runs.

Keep the tested checkout fixed. Use `-milestone -base <preceding milestone commit>`
for ordinary milestones or `-release` for full qualification. A fix changes the
tip, so push the fix branch and validate the new commit. Only after the
applicable checks pass on the exact commit may `main` advance and the step
and version tags be created and pushed.

The one-time commands for the earlier RISC-V and Windows commits are in
[step 65.1](IMPLEMENTATION.md#651-incremental-development-and-resumable-qualification).
