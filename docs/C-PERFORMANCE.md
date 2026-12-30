# Measuring generated C

Step 66.1 pins the last compiler before the C project migration. Build that revision on a clean tree with `scripts/build.sh -o <reference>` and save the executable for use from the current tree. The driver checks the revision from `version -v` before timing it. Use the same host, Clang, SDK, target and CPU and memory budget for both compilers. Keep the system idle and use a separate output file for every run.

```sh
python3 -B scripts/bench_c.py --reference ./reference-compiler results.json
python3 -B scripts/bench_c.py --reference ./reference-compiler --candidate ./candidate comparison.json
python3 -B scripts/bench_c.py comparison.json
```

## Fixed inputs

All development measurements use `-backend c -cc clang -no-debug -timings`. The tiny case prints an integer. The two applications come from `examples/service` and `examples/http`. The driver checks exact output, including error routes and loopback TLS responses. Private edits change the response text, and layout edits add a word to `User` or `Stand`. Each edit starts from a warm original. A release adds `-release` and uses an empty cache. Cold means a new private Varemara cache, with the system file cache left alone. All edits happen in disposable copies.

The runtime comparisons use four prebuilt release executables. These sort a million integers (`ints`), populate and remove entries from a million-key map (`maps`), encode and parse JSON (`values`), and make forty million dependent calls across a package boundary (`calls`). Expected checksums were checked against the native backend on arm64. Measurements include process launch and the timeout wrapper. The driver rejects incorrect stdout, stderr or exit status. It records a digest of fixture paths and bytes and checks the sources again at the end.

## How to compare

Warm up once, then take at least seven samples. In comparisons the order of the two compilers alternates each round. The runs are serial to avoid competing for the same resources. Use the median and median absolute deviation (MAD). Investigate noisy measurements and repeat inconclusive comparisons before applying the proposed budgets in steps 69.5 and 70.4. Evaluate development, default release and optional LTO independently. Run the standalone CMake comparison once M68 supplies it.

Clang's `CC_PRINT_PROC_STAT` records process statistics in microseconds for compilation jobs and the link, excluding flag probes. The object column counts compilation jobs. The raw `driver_ms` includes the other driver work. Compilation totals can overlap on parallel builds. Wall time includes process startup and all stages. Peak memory is the maximum sampled sum of resident sizes of the command and its descendants. Sampling roughly every 25 ms can miss brief peaks and count shared pages more than once. Keep sampling enabled for both sides.

## Reference run

[Raw samples](c-baseline-66.1.json) and the [proof transcript](implemented-proofs/66.1-baseline.txt) identify the exact compiler, toolchain and fixture digest. This initial run has only the reference side. It establishes the comparison workload and makes no speedup claim.

On macOS 27.2 arm64 with Apple Clang 21.0.0, the median HTTP build took 2.746 s cold, 2.729 s unchanged, 2.738 s after a body edit and 2.729 s after the layout edit. The service took 346 ms cold and 346 ms unchanged. Both still compile the same number of units on every build. The HTTP release took 10.809 s with 1,159 MiB peak sampled RSS. Median runtimes in milliseconds were 67.92 for sorting, 85.30 for maps, 205.00 for JSON and 57.92 for cross-package calls.

## Incremental measurements

The per-file driver reports `write C`, `lookup C`, `compile C` and `link` as elapsed milliseconds. Generation includes staging, lookup includes dependency probes and restoration, and compilation includes cache publication. `C units N hits H misses M` counts object jobs with `N = H + M`. An unchanged build can have zero compilations and still link. The linker resolves implicit SDK libraries on each invocation, using the ordered object files, library arguments and flags of that build.

For these builds the raw fields `lookup_ms`, `driver_ms` and `link_wall_ms` record the last three wall times. `compile_ms` still sums the individual Clang jobs to allow comparison with the reference. The driver checks the number of compilations against misses, including zero, and requires one link. `units` and `hits` identify the amount of reuse.

## Development builds in 0.21.0-alpha.1

The [seven paired rounds](c-builds-69.5.json) on macOS arm64 used the pinned reference and the M69.5 working tree, built with `scripts/build.sh`. The [transcript](implemented-proofs/69.5-builds.txt) reports the host, compiler revisions, medians, MAD, object counts, sizes and sampled RSS. Use `--development` with both binaries to repeat the run. Each row runs the resulting program against its expected output. The uncached case uses `-no-cache` on the original input. We kept the original targets and made the per-source layout the alpha default under O59.

| Case | Reference ms | Per-file ms | Target ms | Result |
| --- | ---: | ---: | ---: | --- |
| Tiny cold | 117.9 | 273.5 | 217.9 | Open |
| Service cold | 520.9 | 907.8 | 468.9 | Open |
| Service unchanged | 531.7 | 124.1 | 132.9 | Met |
| Service body | 536.6 | 522.8 | 268.3 | Open |
| HTTP cold | 4105.2 | 3948.8 | 3694.7 | Open |
| HTTP unchanged | 4096.5 | 226.8 | 1024.1 | Met |
| HTTP body | 4071.0 | 1978.2 | 2035.5 | Met |

**What changed.** Initial measurements showed repeated parsing of the ARM SIMD header and compiler jobs for empty files. The driver now includes the NEON header only for the operations that need it. It still emits every source, indexes definitions by file and skips unnecessary empty objects on ordinary links. Clang compiled 20, 88 and 439 units respectively on the cold path. The peak sampled process-tree RSS was 1,188.6 MiB, below the 6,144 MiB allowance for 12 jobs at 512 MiB each.

An eligible unchanged hosted application rechecks its source and directory inputs, toolchain, SDK probes and object checksums, then links without redoing the front end. All unchanged applications compiled zero units. The private service edit compiled one. The HTTP edit changes a string to `"OK"`, already interned for the status package. Its three changed units include the status text and shared data. The layout edits recompiled three objects in each application. See `TestIncrementalC` for clean comparisons.

**Outstanding performance work.** Most small clean builds still pay for separate process starts and cache probes. Profiling should target Clang startup and SDK probing, and the front-end cost after a private edit. On the service, saving 87 of 88 compilations still leaves a 523 ms edit cycle. HTTP improves on clean builds but misses the original ten percent reduction. Keep each of the four open targets separate from release runtime results.

## Release profiling in step 70.3

On Darwin arm64, Apple Clang 21, the first experiment used the pinned reference and the M70.2 driver with the release path selected locally. For each binary we verified the checksum, warmed up once, then alternated execution order. These exploratory figures use 11 runtime samples and a single clean and unchanged build per case. The paired comparison in step 70.4 determines the budget results. The table gives wall milliseconds, maximum sampled clean-build MiB and executable bytes.

| Input | Mode | Clean | Unchanged | MiB | Bytes | Run median ± MAD |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| ints | Reference | 209 | 207 | 138 | 84016 | 60.04 ± 0.18 |
| ints | Per-file | 293 | 142 | 364 | 61280 | 61.39 ± 0.23 |
| ints | ThinLTO | 442 | 442 | 382 | 90176 | 52.64 ± 0.23 |
| maps | Reference | 239 | 238 | 147 | 86672 | 88.86 ± 1.86 |
| maps | Per-file | 305 | 171 | 412 | 78320 | 89.47 ± 1.22 |
| maps | ThinLTO | 449 | 450 | 400 | 106272 | 86.46 ± 2.75 |
| values | Reference | 981 | 940 | 257 | 359088 | 204.15 ± 1.65 |
| values | Per-file | 632 | 269 | 630 | 271248 | 213.41 ± 2.30 |
| values | ThinLTO | 767 | 779 | 606 | 299456 | 201.25 ± 2.86 |
| calls | Reference | 159 | 159 | 126 | 77216 | 57.83 ± 0.19 |
| calls | Per-file | 206 | 118 | 165 | 56352 | 58.09 ± 0.30 |
| calls | ThinLTO | 359 | 364 | 211 | 86768 | 57.55 ± 0.22 |

Using `otool -tvV` on the four programs showed an out-of-line branch to `Next` in the per-file loop. The original loop had the shift, XOR and multiply-add inline. The difference in elapsed time was small. The JSON binary had 18 direct call sites for `decodeState.alloc` and 11 for `runtime.memmove`. With ThinLTO only two direct allocation calls and no calls to that copy wrapper remained. These are counts of sites in the binary, not dynamic invocation counts. Inlining lets the optimizer see through some boundaries. Replacing potentially overlapping copies or promising that pointers cannot alias would break legal programs. `TestReleaseCalls` exercises a by-value aggregate when a callback and an alias cross a module boundary, generic function values and foreign function addresses.

A second experiment tried `-fomit-frame-pointer` on generated, unprotected release code without debug information or CPU profiling. This tested whether reducing call frame traffic helped. With 17 alternating runs after warm-up the change was mixed and small, and some binaries grew. We discarded it. We kept LTO optional because of the clean and unchanged build costs. There is no new rewrite or change to function ownership.

| Input | Clean ms | Unchanged ms | MiB | Bytes | Standard ms | Experiment ms |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| ints | 658 | 151 | 360 | 77792 | 61.54 | 62.00 |
| maps | 327 | 160 | 444 | 78320 | 89.66 | 91.07 |
| values | 609 | 268 | 655 | 287744 | 210.58 | 209.24 |
| calls | 214 | 133 | 133 | 56352 | 57.62 | 57.81 |

## Hosted releases in 0.22.0-alpha.1

The [seven paired rounds](c-release-70.4.json) used the same pinned compiler, fixture digest and Apple Clang 21 for all comparisons on this 12-core, 24 GiB Mac. The candidate was built with `scripts/build.sh` on the M70.4 branch. Add `--with-lto` to the comparison command to include the optional mode. The [transcript](implemented-proofs/70.4-release.txt) includes MAD, size, sampled RSS, compiler identities, program checks and moved CMake exports. Each runtime ratio divides the candidate median by the corresponding reference median. Lower is faster.

| Case | Reference ms | Default ms | Default ratio | ThinLTO ms | ThinLTO ratio | Maximum |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Service clean release | 863.44 | 784.65 | 90.87% | 920.01 | 106.55% | 110% |
| HTTP clean release | 10639.55 | 4035.25 | 37.93% | 6379.00 | 59.96% | 110% |
| Sort | 71.79 | 64.82 | 90.29% | 57.66 | 80.32% | 105% |
| Map | 85.17 | 86.42 | 101.47% | 84.29 | 98.97% | 105% |
| JSON | 202.75 | 216.88 | 106.97% | 207.76 | 102.47% | 105% |
| Calls | 57.80 | 58.35 | 100.94% | 59.35 | 102.68% | 105% |
| Runtime geometric mean | | | 99.73% | | 95.63% | 95% |

Both clean release budgets passed. HTTP shrank from 5,204,960 bytes to 4,027,264 by default and 4,184,320 with ThinLTO. Maximum sampled RSS was 1,286 MiB by default and 1,214 MiB with ThinLTO. The compiler's job statistics in the compile and link columns can exceed the elapsed time for parallel work, particularly inside the ThinLTO linker. Use the driver's `link_wall_ms` for elapsed link time. HTTP's median was 139 ms by default and 2,915 ms with ThinLTO. All ratios use elapsed wall time.

**Open release targets.** JSON exceeded the default per-workload limit. Both geometric means missed the target. ThinLTO remains optional, with its own costs and limitations. The moved CMake builds verify the same workloads separately and do not enter these ratios.

**Development rerun.** The unchanged HTTP build passed again at 159 ms against a 676 ms limit. The unchanged service was 86.63 ms against 86.54 ms, within the measured variability but still above budget. HTTP body edits took 1,422 ms against 1,358 ms. Keep both of these targets open alongside tiny cold (186 vs 173 ms), service cold (680 vs 310 ms), service body (352 vs 171 ms) and HTTP cold (3,078 vs 2,423 ms). Earlier rounds remain available above. The per-file alpha default follows O59.

## 0.23.0-alpha.1 migration check

Re-read both saved comparisons with `python3 -B scripts/bench_c.py docs/c-builds-69.5.json` and `python3 -B scripts/bench_c.py docs/c-release-70.4.json`. They measure their respective candidates. The migration check repeats the offline build and single-file edit separately. It supplies no new timing samples. All six development misses in the latest run, the default JSON limit and both runtime geometric means remain open under O59.
