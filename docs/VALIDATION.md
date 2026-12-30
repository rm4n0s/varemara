# Validating a change

Run `go run ./cmd/varemara dev validate` with one mode from the repository root.
It starts `scripts/validate.py` with Python 3.11 or newer and uses the existing Go tests and qualification scripts.
The compiler installed for writing Varemara programs needs none of this machinery.

| Mode | Work |
| --- | --- |
| `-quick` | Format, vet, lint, build, scheduler tests, changed Go packages or tests, harness checks, changed fixtures and two smoke tests. The hello program uses native, GCC, Clang and GCC sanitizers. On macOS, the host smoke tests use Apple clang and the hello program also runs with sanitizers. The time package also exercises WASI when available. |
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
A milestone defaults to the local main. Use the actual preceding milestone as the base.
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
Use Ctrl-C for an orderly stop. The last active chunk can require repeating after a crash.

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

Use one controller per Git repository. The default uses half the available
processors up to eight parallel test cases. `-jobs 4 -memory-gb 12` budgets
three GiB per slot. This estimate does not enforce a memory limit.
The controller runs one chunk at a time, prioritizing previous failures,
smoke cases, changed work and longer tests. Go runs independent cases inside a chunk.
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

## M47 through M49

Set `runner` to the absolute path of this checkout’s `scripts/validate.py`
before changing to the earlier clean worktrees that predate the command. From the M47 tip run
`python3 -I "$runner" -milestone -batch 47` and from M48 run
`python3 -I "$runner" -milestone -batch 48`. These exercise the RISC-V
backend and emulator, then Windows C programs, packages and libraries under Wine.
Run `-release` once at the combined M49 tip including step 65.1. Confirm
fast-forward ancestry and all three records before publishing in order.
The two focused commits have narrower independent coverage than the combined tip.
The final release owns the full evidence and coverage checks. Never relabel
an interrupted run as a successful gate.
