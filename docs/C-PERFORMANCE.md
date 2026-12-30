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

Clang's `CC_PRINT_PROC_STAT` records elapsed microseconds for compilation jobs and the link, excluding flag probes. The object column counts compilation jobs. The raw `driver_ms` includes the other driver work. Compilation totals can overlap on parallel builds. Wall time includes process startup and all stages. Peak memory is the maximum sampled sum of resident sizes of the command and its descendants. Sampling roughly every 25 ms can miss brief peaks and count shared pages more than once. Keep sampling enabled for both sides.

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
