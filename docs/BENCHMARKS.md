# Measurements

## How long a build takes (step 14.7)

`scripts/bench-compile.sh` writes programs with `varemara dev gen-bench` and builds each in four ways. A program has the number of functions given, in ten packages: arithmetic, loops, structs, arrays, calls, errors and closures. Its `main` calls into every package and prints a sum, which is the same for every backend.

| functions | build | build time, ms | executable, KB | run time, ms | prints |
|---|---|---|---|---|---|
| 1000 | native, cold cache | 119.1 | 640 | 4.1 | `3676812541002171996` |
| 1000 | native, warm cache | 7.4 | 640 | 4.0 | `3676812541002171996` |
| 1000 | C, `gcc -O0` | 1840.1 | 1342 | 4.6 | `3676812541002171996` |
| 1000 | C, `gcc -O2` | 5863.3 | 568 | 4.5 | `3676812541002171996` |
| 10000 | native, cold cache | 951.7 | 6178 | 14.6 | `6939453045557162392` |
| 10000 | native, warm cache | 21.8 | 6178 | 12.3 | `6939453045557162392` |
| 10000 | C, `gcc -O0` | 17974.1 | 12963 | 7.3 | `6939453045557162392` |
| 10000 | C, `gcc -O2` | 57091.5 | 5450 | 4.8 | `6939453045557162392` |
| 50000 | native, cold cache | 5233.3 | 30931 | 53.2 | `2198833417820287608` |
| 50000 | native, warm cache | 80.7 | 30931 | 52.3 | `2198833417820287608` |
| 50000 | C, `gcc -O0` | 91558.9 | 65151 | 14.9 | `2198833417820287608` |
| 50000 | C, `gcc -O2` | 294042.7 | 27283 | 8.4 | `2198833417820287608` |

| stage of the native build, ms | 1000 functions | 10000 functions | 50000 functions |
|---|---|---|---|
| parse (with reading) | 15.2 | 69.2 | 310.4 |
| check | 33.4 | 266.5 | 1487.7 |
| routes | 14.2 | 107.1 | 513.8 |
| lower | 32.9 | 359.7 | 2185.3 |
| generate | 4.7 | 34.9 | 192.5 |
| link | 3.2 | 42.3 | 214.5 |
| write | 1.3 | 9.9 | 83.7 |
| total | 105.9 | 893.5 | 5006.1 |

**What was measured.** 2026-12-12, the compiler of step 14.7, an AMD Ryzen 9 6900HX with 16 threads and 61 GB of memory, Linux 7.3, gcc 16.2.1, Go 1.27.3. A row is the median of three builds, but the two of gcc for 50,000 functions, which are one build each. A stage is the median of five builds without the cache. "Warm cache" is a second build of a program that did not change: the compiler compares every file with what it read before and copies the program that it has.

**The processor of this machine saves power**: it runs at half its speed for the first seconds of work. The script therefore builds for some seconds before it measures. Without that the small programs take up to twice the time.

**Without debug information.** The tables of this section were measured before step 43.1, when `build` wrote none. `build` writes it by default now (SPEC §25.5), so the script passes `-no-debug` in this form (the stage table as well), and a run of it measures what these tables show; what the information costs is in the section "What debug information costs" below.

**What the numbers say.** The native backend builds the program of 10,000 functions 19 times as fast as `gcc -O0` and 60 times as fast as `gcc -O2`, and that of 50,000 functions 17 and 56 times as fast. Writing machine code, linking and writing the file are together a tenth of a build: the rest is the front end, above all checking and lowering, which run on one processor and which the C backend needs too. No stage takes more than half of the time. What it costs is the speed of the program: the one of 50,000 functions runs 3.5 times as long as that of `gcc -O0` and 6 times as long as that of `gcc -O2`. The times of the small programs are mostly the start of a process. Programs that do real work are measured below.

## How fast the programs run, and the builds of this repository (step 18.2)

`scripts/bench-run.sh` builds the programs of `testdata/bench` in three ways and runs them: `floats` writes a million numbers with `strconv` and reads them back, `game` is the game of `examples/outcomes` for 100,000 ticks, `ints` sorts a million integers, `maps` has a map with a million strings as keys, and `values` writes a large value as JSON and reads it back, twenty times.

| run time, ms | native | C, `gcc -O0` | C, `gcc -O2` |
|---|---|---|---|
| `floats` | 499 | 538 | 123 |
| `game` | 173 | 170 | 65 |
| `ints` | 478 | 440 | 102 |
| `maps` | 915 | 974 | 389 |
| `values` | 2106 | 2109 | 649 |

Then it builds everything that the repository has, without the cache, as many programs at a time as the machine has processors, and runs the tests of the library.

| time of all builds, s | native | C, `gcc -O0` | C, `gcc -O2` |
|---|---|---|---|
| the 317 programs of `testdata/run` | 5.6 | 16.2 | 44.9 |
| the 8 examples | 0.6 | 2.1 | 5.7 |
| `varemara test std/...`, the tests included | 13.9 | 29.8 | 49.8 |

**Without debug information.** These tables are of builds without it: they were measured before step 43.1, and `scripts/bench-run.sh` passes `-no-debug` to every `build`, so that a new run measures the same thing (`test` writes none).

**What was measured.** 2026-12-12, the compiler of step 18.2, on the machine of step 14.7. A run time is the shortest of five runs, with the start of the process in it; a build time is one build of everything. A second measurement gave the same within eight percent for the programs and within twelve for the builds, but for the eight examples with `gcc -O2`, which took 7.6 seconds there.

**What the numbers say.** A native program is as fast as one of `gcc -O0`, within nine percent either way: both keep every variable in memory and leave the code as it was written. The optimizer of gcc makes the same programs 2.3 to 4.7 times as fast, so `-release` is what a program is shipped with. For that the native build of everything takes a third of the time of `gcc -O0` and an eighth of the time of `gcc -O2`, and needs no C compiler. The tests of the library gain less, since running them is a part of the time: 14 seconds natively, 30 and 50 through gcc.

## What debug information costs (step 43.3)

`build` writes debug information and `run` and `test` do not (SPEC §25.5), so every build pays for it. `scripts/bench-compile.sh -debug` measures what it costs, for the programs of the first table of this document (`varemara dev gen-bench`, 1,000, 10,000 and 50,000 functions): it builds each program with `-no-debug` and with `-debug`, in turn (the order changes with every run, so that a change of the load of the machine hits both), each build from a cold cache, and writes, for each way of building, the size of the executable, and for the time of a build the median, the smallest and the largest of the runs. A time is the wall clock of the whole `varemara build` (for the C backend that is the C compiler too); the time of the processor (user and system, with every process that the build starts) is beside it, because the load of the machine changes it less; the peak of memory is that of the largest process; and the load average of the machine (one minute, `/proc/loadavg`) is read before each run. A row is called noisy when it has fewer than three runs, when the spread of the runs of either side is more than a fifth of its median, or when the runs without and the runs with debug information overlap, in which case the difference of the medians is a hint and no measurement. **This machine is shared**: the load average was between 4.6 and 49 during the first measurement, on 16 processors.

The commands, which are the measurements below, one after the other:

```
scripts/bench-compile.sh -debug                               # measurement 1: the three ways, 5 builds of each native way and 3 of each way through C
scripts/bench-compile.sh -debug -ways native -runs 15         # measurements 2, 3 and 4: the same command three times, one after the other
scripts/bench-compile.sh -debug -ways o0,o2 -c-runs 7 1000    # measurement 5
scripts/bench-compile.sh -debug -ways o0 -c-runs 5 10000      # measurement 6
```

### The size of the executable

The sizes do not depend on the load, and are the same in all six measurements.

| functions | build | without debug information, KB | with, KB | added, KB | added | of which in the sections `.debug_*`, KB |
|---|---|---|---|---|---|---|
| 1000 | native, cold cache | 649 | 897 | +247 | +38% | 247 |
| 1000 | C, `gcc -O0` | 765 | 1345 | +580 | +76% | 580 |
| 1000 | C, `gcc -O2` | 573 | 1908 | +1335 | +233% | 1334 |
| 10000 | native, cold cache | 6183 | 8499 | +2316 | +37% | 2315 |
| 10000 | C, `gcc -O0` | 7363 | 12967 | +5604 | +76% | 5603 |
| 10000 | C, `gcc -O2` | 5451 | 18007 | +12556 | +230% | 12556 |
| 50000 | native, cold cache | 30936 | 42590 | +11654 | +38% | 11653 |
| 50000 | C, `gcc -O0` | 36828 | 65155 | +28327 | +77% | 28326 |
| 50000 | C, `gcc -O2` | 27284 | 90171 | +62887 | +230% | 62886 |

And natively for `linux/arm64` (step 36.9, 2026-12-23, the same three programs with the compiler of that step; `-ways arm64`):

| functions | build | without debug information, KB | with, KB | added, KB | added | of which in the sections `.debug_*`, KB |
|---|---|---|---|---|---|---|
| 1000 | native for arm64, cold cache | 662 | 925 | +263 | +40% | 263 |
| 10000 | native for arm64, cold cache | 6349 | 8801 | +2452 | +39% | 2452 |
| 50000 | native for arm64, cold cache | 31768 | 44095 | +12327 | +39% | 12327 |

The code is 2% to 3% larger than for x86-64, and the table of frames has one register more to say.

The sections are not loaded: the segments that the system maps are the same size with and without them (`TestDebug` in `internal/build` compares them), so a program that runs uses the same memory and starts as fast; the cost is the file, and a program that is shipped is made smaller with `-no-debug` or with `strip`.

### The time of a native build

The native build, from a cold cache, `-no-debug` against `-debug`. Measurement 1 had five runs of each; measurements 2, 3 and 4 had fifteen (the loads of the machine are in the table below). The differences are of the medians; "processor" is the user and system time of the build.

| functions | measurement (runs) | wall without, ms: median (smallest to largest) | wall with, ms | wall, difference | processor without / with, ms | processor, difference | peak memory without / with, MB | load average before the runs | noisy |
|---|---|---|---|---|---|---|---|---|---|
| 1000 | 1 (5) | 397 (162 to 524) | 418 (163 to 513) | +5.3% | 520 / 570 | +9.6% | 73 / 75 | 4.98 to 6.34 | **yes**: spread 91%, ranges overlap |
| 1000 | 2 (15) | 205 (176 to 234) | 213 (188 to 247) | +3.9% | 500 / 520 | +4.0% | 68 / 67 | 13.12 to 13.87 | **yes**: spread 28%, ranges overlap |
| 1000 | 3 (15) | 278 (264 to 306) | 297 (255 to 328) | +6.8% | 520 / 550 | +5.8% | 73 / 73 | 15.90 to 15.99 | **yes**: spread 24%, ranges overlap |
| 1000 | 4 (15) | 268 (237 to 289) | 271 (244 to 303) | +1.1% | 530 / 550 | +3.8% | 72 / 71 | 12.24 to 13.98 | **yes**: spread 21%, ranges overlap |
| 10000 | 1 (5) | 1637 (1245 to 3315) | 2577 (1240 to 3834) | +57.4% | 2760 / 3199 | +15.9% | 302 / 334 | 6.93 to 11.90 | **yes**: spread 126%, ranges overlap |
| 10000 | 2 (15) | 1219 (1129 to 1349) | 1293 (1198 to 1466) | +6.1% | 2540 / 2740 | +7.9% | 302 / 303 | 11.84 to 13.12 | **yes**: spread 20%, ranges overlap |
| 10000 | 3 (15) | 1762 (1552 to 2113) | 1872 (1693 to 2301) | +6.2% | 2980 / 3160 | +6.0% | 302 / 322 | 15.57 to 18.02 | **yes**: spread 32%, ranges overlap |
| 10000 | 4 (15) | 1576 (1499 to 1778) | 1680 (1631 to 1914) | +6.6% | 2880 / 3159 | +9.7% | 301 / 306 | 13.93 to 14.30 | **yes**: ranges overlap |
| 50000 | 1 (5) | 13733 (13369 to 17546) | 15479 (14281 to 23817) | +12.7% | 17410 / 18630 | +7.0% | 1339 / 1550 | 28.41 to 32.55 | **yes**: spread 61%, ranges overlap |
| 50000 | 2 (15) | 6070 (5857 to 6248) | 6452 (6225 to 6688) | +6.3% | 12469 / 13309 | +6.7% | 1442 / 1505 | 5.64 to 11.38 | **yes**: ranges overlap |
| 50000 | 3 (15) | 9482 (8390 to 9980) | 9950 (9249 to 10836) | +4.9% | 15690 / 16599 | +5.8% | 1370 / 1520 | 16.71 to 19.87 | **yes**: ranges overlap |
| 50000 | 4 (15) | 7210 (6152 to 8071) | 7815 (6305 to 8759) | +8.4% | 14030 / 14920 | +6.3% | 1414 / 1442 | 12.36 to 15.03 | **yes**: spread 31%, ranges overlap |

### The time of a build through C

Through `gcc`, with `-g` for `-debug` (SPEC §25.5), at `-O0` and at `-O2` (`-release`). Measurement 1 had three runs of each way; 5 and 6 are shorter programs with more runs.

| functions | build | measurement (runs) | wall without, ms: median (smallest to largest) | wall with, ms | wall, difference | processor without / with, ms | processor, difference | peak memory without / with, MB | load average before the runs | noisy |
|---|---|---|---|---|---|---|---|---|---|---|
| 1000 | C, `gcc -O0` | 1 (3) | 2318 (2189 to 3478) | 3671 (1979 to 4105) | +58.4% | 2510 / 3620 | +44.2% | 124 / 134 | 6.34 to 8.95 | **yes**: spread 57%, ranges overlap |
| 1000 | C, `gcc -O0` | 5 (7) | 2046 (1825 to 2236) | 2089 (1993 to 2546) | +2.1% | 2290 / 2350 | +2.6% | 124 / 134 | 10.78 to 11.76 | **yes**: spread 26%, ranges overlap |
| 1000 | C, `gcc -O2` | 1 (3) | 6307 (6088 to 7070) | 7904 (7847 to 8316) | +25.3% | 6550 / 8139 | +24.3% | 184 / 248 | 6.83 to 8.95 | no |
| 1000 | C, `gcc -O2` | 5 (7) | 6587 (6280 to 7319) | 8288 (7682 to 9215) | +25.8% | 6820 / 8480 | +24.3% | 184 / 248 | 8.64 to 10.78 | no |
| 10000 | C, `gcc -O0` | 1 (3) | 20893 (19869 to 48802) | 31977 (31194 to 44975) | +53.1% | 21770 / 30390 | +39.6% | 875 / 931 | 15.27 to 43.26 | **yes**: spread 138%, ranges overlap |
| 10000 | C, `gcc -O0` | 6 (5) | 19809 (19193 to 20831) | 21383 (21058 to 23216) | +7.9% | 20939 / 22330 | +6.6% | 875 / 931 | 9.74 to 14.69 | no |
| 10000 | C, `gcc -O2` | 1 (3) | 116143 (74034 to 117640) | 143205 (138106 to 167354) | +23.3% | 105770 / 127080 | +20.1% | 862 / 1067 | 14.56 to 30.55 | **yes**: spread 37% |
| 50000 | C, `gcc -O0` | 1 (3) | 207829 (156505 to 236734) | 192343 (164752 to 245184) | -7.5% | 163450 / 179090 | +9.6% | 3043 / 3537 | 19.36 to 38.32 | **yes**: spread 41%, ranges overlap |
| 50000 | C, `gcc -O2` | 1 (3) | 812997 (530526 to 902494) | 989112 (538387 to 1243223) | +21.7% | 571880 / 678180 | +18.6% | 4426 / 5923 | 26.14 to 45.12 | **yes**: spread 71%, ranges overlap |

### The stages of a native build

`varemara build -timings` prints the time of each stage; the script runs it as often as the native way is built (without a cache), in turn, and takes the median of each stage. The program of the first line of each size is the one of 1,000 functions; the stages that debug information does not touch (parse, check, routes, link) are the same within the noise, and are left out here: the whole tables are the output of the script. The times of a stage are in milliseconds, without debug information, with, and the difference.

| functions | stage | measurement 2 | measurement 3 | measurement 4 |
|---|---|---|---|---|
| 1000 | lower | 44.9 → 45.1 (+0.2) | 68.5 → 74.2 (+5.7) | 45.8 → 44.5 (-1.3) |
| 1000 | generate | 3.9 → 9.1 (+5.2) | 10.3 → 12.5 (+2.2) | 6.0 → 8.8 (+2.8) |
| 1000 | write | 1.5 → 4.7 (+3.2) | 1.7 → 7.7 (+6.0) | 1.2 → 5.0 (+3.8) |
| 1000 | total | 151.3 → 159.8 (+8.5) | 262.6 → 274.0 (+11.4) | 162.8 → 170.8 (+8.0) |
| 10000 | lower | 410.0 → 419.1 (+9.1) | 570.6 → 617.3 (+46.7) | 394.2 → 401.3 (+7.1) |
| 10000 | generate | 43.5 → 81.6 (+38.1) | 75.0 → 135.3 (+60.3) | 48.5 → 81.7 (+33.2) |
| 10000 | write | 18.0 → 45.5 (+27.5) | 19.2 → 63.3 (+44.1) | 16.5 → 48.4 (+31.9) |
| 10000 | total | 1061.5 → 1139.0 (+77.5) | 1630.4 → 1736.8 (+106.4) | 1022.3 → 1100.5 (+78.2) |
| 50000 | lower | 2511.0 → 2785.1 (+274.1) | 3094.6 → 3171.7 (+77.1) | 2620.4 → 2715.4 (+95.0) |
| 50000 | generate | 286.7 → 522.2 (+235.5) | 344.8 → 580.9 (+236.1) | 280.8 → 513.3 (+232.5) |
| 50000 | write | 95.1 → 244.7 (+149.6) | 115.0 → 251.4 (+136.4) | 93.7 → 246.5 (+152.8) |
| 50000 | total | 6053.4 → 7702.8 (+1649.4) | 7622.5 → 8162.1 (+539.6) | 6328.3 → 6993.3 (+665.0) |

### What was measured

2026-12-17 and 2026-12-18, the compiler of step 43.3 (the code of step 43.2: this step changes the script and the tests), on the machine of step 14.7: an AMD Ryzen 9 6900HX with 16 threads and 61 GB of memory, Linux 7.3.8, gcc 16.2.1, Go 1.27.3, the governor `powersave` (the script builds for 10 seconds before it measures). Measurement 1 ran from 23:09 to 01:15 (7,550 seconds, most of it the builds of 50,000 functions with `gcc -O2`, which took 9 to 21 minutes each at that load), measurements 2, 3 and 4 followed it at 01:16, 01:26 and 01:37, 5 and 6 at 01:46 and 01:49. The load average of the machine, sampled every 20 seconds while a measurement ran, **on 16 processors that were shared with the tests of other sessions and with the measurement itself**:

| measurement | load average, smallest to largest | mean |
|---|---|---|
| 1 | 4.6 to 49.2 | 32.7 |
| 2 | 5.6 to 16.3 | 9.9 |
| 3 | 14.3 to 33.3 | 18.5 |
| 4, 5 and 6 | 8.8 to 15.6 | 12.1 |

### Which numbers are noisy

The script itself marks a row noisy (the last column), and these are what it marks and what I make of it:

- **Measurement 1, all of it but one row.** Eight of nine rows are noisy. The wall time of `gcc -O0` for 10,000 functions varies from 19.9 to 48.8 seconds for the same build; for 50,000 functions the build with debug information is 7.5% *faster* than the one without. The differences of the wall time of that measurement mean nothing, but for `gcc -O2` at 1,000 functions (+25%, with no verdict against it) and at 10,000 (+23%, with a spread of 37%), which the processor time and the repeat in measurement 5 confirm). Not even the processor time is to be trusted under that load: `gcc -O0` for 1,000 and 10,000 functions has +44% and +40% in it, and +2.6% and +6.6% in measurements 5 and 6. Its native rows with five runs are of no use either: +57% for 10,000 functions has a spread of 126%, and the three of 15 runs that came after it say +6%.
- **The native rows of measurements 2, 3 and 4 are all marked noisy**, because the smallest and the largest build of the two ways overlap (the builds of one way spread over 20% to 30% of their median, and the debug information is 4% to 8% of it). The medians of fifteen builds of three measurements agree with one another (the table above), and the three agree with the stages (below), but one of them alone is a hint: the difference of 1.1% for 1,000 functions in measurement 4 and the one of 6.8% in measurement 3 are the same quantity.
- **The absolute times are not comparable between measurements, only the differences are.** The native build of 10,000 functions has a median of 1,219, 1,762 and 1,576 ms in measurements 2, 3 and 4, with loads of 12, 17 and 14, and 952 ms in the table of step 14.7 on a machine with nothing else to do.
- **The stage times** have the same noise: `lower` for 50,000 functions is 274 ms longer in measurement 2 and 77 and 95 ms longer in 3 and 4, and the total of that stage table in measurement 2 (+1,649 ms) is no more to be believed than the wall times of the same measurement (+382 ms). `generate` and `write` are stable: +232 to +236 ms and +136 to +153 ms at 50,000 functions in all three.
- **The peak of memory** is the peak of the largest process, and the native one varies with when the garbage collector ran: +0% to +16% between the same two ways. The peak of `gcc -O2` is stable and is a real figure (+35%, +24% and +34% for 1,000, 10,000 and 50,000 functions).
- **The size of a file is exact**: it has no noise.
- **Not measured:** `clang`, `varemara run` and `varemara test` (which write none), a build from a warm cache (the key has the flag, so it is a copy of the file), the time of a build for arm64 (step 36.9 measured the sizes alone: the load of the machine was above 90 on 16 processors for the whole step; `scripts/bench-compile.sh -debug -ways native,arm64 -runs 15` measures it), and the time that the debugger takes.

### What the numbers say

- **The file.** The sections are 37% to 38% of a native executable, 237 to 253 bytes for each function of these programs, the same share for 1,000 and for 50,000 functions. Through `gcc` they are 76% to 77% at `-O0` and 230% to 233% at `-O2`: an optimized program has many more places to write down, and `-release` is how a program is shipped. They are not loaded, so the program uses the same memory and starts as fast.
- **The native build.** A build with debug information takes 4% to 8% more time of the wall and 4% to 10% more of the processor (the three measurements of fifteen builds; 1.1% for 1,000 functions in one wall time, and 9.7% of the processor for 10,000 in another). All of the extra is in two stages: `generate` takes 1.7 to 1.8 times as long (the notes of the lines, the frames and the variables) and `write` 2.2 to 2.6 times (the sections), 232 and 145 ms at 50,000 functions, together 7.5 microseconds for each function; `lower` takes a few percent more (the names and the types of the variables), but its noise is larger than that. The peak of memory is up to 11% higher in the measurements of fifteen builds.
- **The C build.** `gcc` takes 3% to 10% more processor time with `-g` at `-O0` (2.6% for 1,000 functions, 6.6% for 10,000; 9.6% for 50,000 in a noisy row), and 19% to 24% more at `-O2` (24.3%, 24.3%, 20.1% and 18.6%), and its peak of memory 24% to 35% more.
- **The choice of §25.5.** `build` writes the information and `run` and `test` do not. For the native backend the information costs 4% to 8% of a build that takes from 0.2 seconds (1,000 functions) to 6 to 10 seconds (50,000), and 38% of the file: a few hundredths of a second for a program of a thousand functions, which is why leaving it out of `run` and `test` saves little time and why writing it by default in `build` costs little. Through C with `-release` it costs a fifth of the time of the C compiler and a file three times as large, which is a reason to write `-no-debug` when a release is made (QUESTIONS 745).

## A native build for each processor (step 36.8)

`scripts/bench-compile.sh -targets -runs 5 1000 10000`: the generated program that the other tables here build, with 1,000 and with 10,000 functions, natively for each processor, without debug information and with an empty cache each time. The times are what the compiler used of the processor, the median of five builds, which came in turn; "machine code" is the stage of that name in `-timings`, on the wall. The last column is what the program prints, the one for arm64 in its emulator: it is the same.

| functions | for | time of the processor, ms | from, to | machine code, ms | executable, KB | prints |
|---|---|---|---|---|---|---|
| 1000 | `linux/amd64` | 690 | 659, 740 | 188.8 | 654 | `3676812541002171996` |
| 1000 | `linux/arm64` | 700 | 630, 760 | 110.0 | 666 | `3676812541002171996` |
| 10000 | `linux/amd64` | 3690 | 3650, 3719 | 1235.8 | 6192 | `6939453045557162392` |
| 10000 | `linux/arm64` | 3639 | 3620, 3890 | 1393.9 | 6353 | `6939453045557162392` |

**The machine had a load of 89 on 16 processors** while this was measured, so compare the two rows of one size with each other and nothing with the tables above. The stage of the machine code is on the wall and says little here. By the time of the processor a build for arm64 costs what one for x86-64 does: the difference is smaller than that between two builds of the same program. Its executable is 2% to 3% larger. How fast the programs run was not measured: there was no arm64 processor, and the times of an emulator say nothing about one.

## A native build for each processor (step 47.5)

`scripts/bench-compile.sh -targets -runs 5 1000 10000`: the generated program that the other tables here build, with 1,000 and with 10,000 functions, natively for each processor, without debug information and with an empty cache each time. The times are what the compiler used of the processor, the median of five builds, which came in turn; "machine code" is the stage of that name in `-timings`, on the wall. The last column is what the program prints, in its emulator for arm64 and RISC-V: it is the same for each.

| functions | for | time of the processor, ms | from, to | machine code, ms | executable, KB | prints |
|---|---|---|---|---|---|---|
| 1000 | `linux/amd64` | 710 | 700, 720 | 352.3 | 650 | `3676812541002171996` |
| 1000 | `linux/arm64` | 720 | 679, 740 | 370.5 | 666 | `3676812541002171996` |
| 1000 | `linux/riscv64` | 710 | 690, 730 | 200.5 | 714 | `3676812541002171996` |
| 10000 | `linux/amd64` | 3790 | 3740, 3880 | 1520.3 | 6192 | `6939453045557162392` |
| 10000 | `linux/arm64` | 3810 | 3720, 3830 | 994.6 | 6352 | `6939453045557162392` |
| 10000 | `linux/riscv64` | 3900 | 3820, 3920 | 1866.0 | 6772 | `6939453045557162392` |

**The machine had a load of 110 to 130 on 16 processors** while this was measured, so compare the rows of one size with each other and nothing with the tables above. The stage of the machine code is on the wall and says little here: it lies between 1.0 and 1.9 seconds for the same work. By the time of the processor the three are the same but for 3%: what a build takes is the front end and the library, and the generator for RISC-V is no slower than the first one. Its programs are the largest: 9% more than for x86-64, since a constant, an address and a comparison take more instructions.

## How long a build for Windows takes (step 49.4)

`scripts/bench-compile.sh -target windows/amd64 -runs 5 -c-runs 3 1000 10000` builds the programs of the first section for Windows natively, beside the native build for Linux, one after the other in each run, and through the gcc of MinGW-w64; every build is from a cold cache and without debug information.

| functions | build | runs | wall, ms: median (smallest to largest) | processor, ms | peak memory, MB | executable, KB | load average before the runs |
|---|---|---|---|---|---|---|---|
| 1000 | native, this machine | 5 | 5877 (1730 to 8794) | 679 | 83 | 649 | 142.09 to 147.95 |
| 1000 | native, `windows/amd64` | 5 | 7715 (5448 to 8755) | 700 | 84 | 618 | 142.74 to 147.46 |
| 1000 | C for `windows/amd64`, `-O0` | 3 | 50435 (40290 to 53778) | 4880 | 132 | 903 | 142.27 to 144.78 |
| 1000 | C for `windows/amd64`, `-O2` | 3 | 117457 (90260 to 139055) | 15890 | 197 | 706 | 119.21 to 156.25 |
| 10000 | native, this machine | 5 | 29020 (22042 to 31382) | 3750 | 314 | 6183 | 144.43 to 156.93 |
| 10000 | native, `windows/amd64` | 5 | 22690 (17485 to 34515) | 3730 | 298 | 5940 | 146.23 to 153.35 |
| 10000 | C for `windows/amd64`, `-O0` | 3 | 242768 (241487 to 246685) | 43519 | 876 | 7509 | 127.46 to 146.72 |

**What was measured.** 2026-12-23, the compiler of step 49.4 before it was joined with M29 to M46, on the machine of step 14.7, with gcc 16 of MinGW-w64, while many other programs ran: the load average was 120 to 157 on 16 processors. So the times of the wall say nothing but that the machine was busy; what can be compared is the time of the processor, and a shared machine makes that longer too. The build of 10,000 functions with `-O2` was not measured. No program was run.

**What the numbers say.** A native build for Windows takes the time of one for Linux: 700 and 679 ms of the processor for 1,000 functions, 3,730 and 3,750 for 10,000. The executable is 4% to 5% smaller. MinGW's gcc takes 7 times as long at `-O0` for 1,000 functions and 12 times for 10,000, and 23 times at `-O2` for 1,000.

## What `varemara routes` costs (steps 63.4 and 63.9)

`scripts/bench-routes.sh -runs 3` with the compiler of 0.8.12 after step 63.8, on the packages of `testdata/coverage/matrix`, on 16 processors (the load is that of each row). "test" is `varemara test` with a warm cache, where the program of the tests comes from the cache and the tests run; "-evidence" is the same with `-evidence FILE`, whose program is another one, cached in the same way; "program" is the size of the native program of the tests (`.text`, `.rodata`, `.data` from `-keep`) without and with evidence; "routes" is `varemara routes -json -html` with a warm cache. Each time is the median of three runs: wall, processor, peak of memory.

| package | load | test: wall, cpu, peak | -evidence: wall, cpu, peak | program | with evidence | stream | routes: wall, cpu, peak | JSON | page |
|---|---|---|---|---|---|---|---|---|---|
| small | 5.17 | 0.02 s, 0.01 s, 7 MB | 0.02 s, 0.01 s, 7 MB | 387300 B | 392324 B | 882 B | 0.33 s, 0.33 s, 48 MB | 3595 B | 10288 B |
| dense | 5.17 | 0.02 s, 0.01 s, 7 MB | 0.02 s, 0.01 s, 7 MB | 391980 B | 397580 B | 3446 B | 0.34 s, 0.33 s, 49 MB | 39052 B | 64855 B |
| recursive | 4.92 | 0.02 s, 0.01 s, 7 MB | 0.02 s, 0.01 s, 7 MB | 389444 B | 394732 B | 3105 B | 0.33 s, 0.33 s, 49 MB | 6784 B | 15156 B |
| threaded | 4.68 | 0.02 s, 0.01 s, 7 MB | 0.02 s, 0.01 s, 7 MB | 451116 B | 457124 B | 1834 B | 1.89 s, 1.88 s, 263 MB | 10122 B | 19986 B |

All four packages at once: 5.62 s on the wall, 9.50 s of processor and 369 MB with an empty cache, where the command builds the tool, the library and the programs of the tests first; 2.50 s, 2.49 s and 347 MB with the cache warm.

- **The evidence costs little to a run.** The probes add 5 to 6 KB to a program of 390 to 460 KB (1.3%), and a run of these tests is the same on the wall; the stream is 1 to 4 KB.
- **The command costs its analysis.** Most of `varemara routes` is the front end in Varemara loading the selected packages and the library. Since step 63.7 it also loads the program of the tests of each package, which has `testing` and what that imports: 48 MB for one small package where it was 21 MB. The threaded package imports `thread`, whose package and the packages below it are loaded and searched too.

**Packages of the library (step 63.9).** Each alone, with the default limit, `varemara routes -json` with a warm cache, at most 8 GB of memory, on the same machine (load 3 to 4). The peak is that of the largest process of the command.

| package | error routes: checked, ran, not run | outcome routes: checked, ran, not run | open | below them | not found | JSON | text | time | peak |
|---|---|---|---|---|---|---|---|---|---|
| `archive/zip` | 38, 10, 98 | 0, 0, 399 | 437 | 11 | 2 | 2.4 MB | 745 lines | 7.2 s | 500 MB |
| `archive/tar` | 20, 17, 62 | 0, 0, 64 | 110 | 21 | 7 | 0.4 MB | 266 lines | 4.8 s | 448 MB |
| `compress/flate` | 11, 0, 0 | 0, 0, 376 | 376 | 0 | 9 | 1.8 MB | 469 lines | 8.3 s | 340 MB |
| `encoding/json` | 22, 1, 9 | none | 1 | 1 | 27 | 0.1 MB | 186 lines | 16.3 s | 758 MB |
| `strings` | 12, 7, 13 | none | 21 | 9 | 0 | 0.1 MB | 91 lines | 7.7 s | 176 MB |
| `net/http` | 181, 101, 1677 | 5, 13, 133409 | 133176 | 327 | 51 | 1.6 GB | 146562 lines | 238 s | 5.7 GB |

"Open" are the routes that end at a call that several functions may stand behind, "below them" what the tests ran through such calls, "not found" the paths that ran and that no search found. The searches of `net/http` stopped at the limit for 13 functions, all for outcomes, and met 89 calls that nothing is known to stand behind; the other packages were searched whole. No function with a tag is unreached in any of the six: the ledger asks for a test of every tag. A second run of `net/http` found 2,066 error routes in place of 1,959, 8 more of them run: its tests have threads, and what a thread entered is known only when it failed there in that run. The other five gave the same bytes twice.

Before step 63.5, `archive/zip` had more than 400,000 routes, with the search of most functions stopped at its limit, a report of more than a gigabyte and a process of more than 8 GB, which ended the session of the machine. It had 545 routes after 63.9. What was left that a reader cannot use were the outcomes: 132,840 of the 135,386 routes of `net/http`, 395 of the 545 of `archive/zip` and 376 of the 387 of `compress/flate` said that a writer or a reader that was passed in may have an outcome there, and no test ran one (QUESTIONS 913).

**The same packages without those (step 63.10).** The owner's answer took them out. Measured the same way (load 6 to 9, so the times are not to be compared closely); "passed in" are the calls that the report names, whose outcomes are up to the caller.

| package | error routes: checked, ran, not run | outcome routes: checked, ran, not run | routes before | now | passed in | JSON | text | time | peak |
|---|---|---|---|---|---|---|---|---|---|
| `archive/zip` | 38, 10, 98 | 0, 0, 4 | 545 | 150 | 11 | 0.3 MB | 362 lines | 9.3 s | 498 MB |
| `archive/tar` | 20, 17, 62 | none | 163 | 99 | 7 | 0.3 MB | 204 lines | 6.3 s | 449 MB |
| `compress/flate` | 11, 0, 0 | none | 387 | 11 | 15 | 34 KB | 95 lines | 9.4 s | 338 MB |
| `encoding/json` | 22, 1, 9 | none | 32 | 32 | 0 | 0.1 MB | 186 lines | 18.3 s | 758 MB |
| `strings` | 12, 7, 13 | none | 32 | 32 | 0 | 0.1 MB | 91 lines | 8.4 s | 177 MB |
| `net/http` | 181, 103, 1682 | 5, 25, 11817 | 135,386 | 13,813 | 88 | 148 MB | 25253 lines | 162 s | 3.5 GB |

`net/http` keeps more than the 2,546 routes that 63.9 foresaw. Thirteen of its searches had stopped at the limit among the routes that are gone; all of them come to their end now, and find routes to outcomes that the source names, half of them through 28 functions or more. Its 43 calls that nothing is known to stand behind make the count of the outcomes partial still. What its tests ran behind a call of what is passed in is in the report for 23 such calls, and in no count.

## Building hello on Apple silicon (step 51.2)

On 2026-12-29 on an Apple M6 with macOS 27.2 and Apple clang 21.0.0, I timed a prebuilt compiler building `testdata/run/3.4-hello` with `-no-cache` and default debug information. Each row gives wall time from process start to exit. The three commands ran in rotation, once to warm up and then eleven times each. All 36 programs printed `hello`. Each command produced the same bytes across all twelve builds.

| Additional flags | Median | Range |
|---|---:|---:|
| `-backend native` | 27.15 ms | 26.62–28.14 ms |
| `-backend native -layer libc -cc clang` | 77.46 ms | 76.19–79.34 ms |
| `-backend c -cc clang` | 92.55 ms | 91.07–95.11 ms |

The first two rows use the same code generator. The first writes the executable and its signature directly. The second runs Apple's linker through clang and creates a debug bundle.

## Compile times on Apple silicon (step 51.5)

On 2026-12-29, `scripts/bench-compile.sh -runs 3 -c-runs 3 -warmup 10` ran on an Apple M6 with 24 GiB of memory, macOS 27.2 and Apple clang 21.0.0. The script warmed the processor for ten seconds, built each generated program with `-no-debug` and timed three builds and three executions per row. The table gives median wall times. Each size printed the same result in all four configurations.

| functions | build | build time, ms | executable, KB | run time, ms | prints |
|---|---|---|---|---|---|
| 1000 | native, cold cache | 62.1 | 717 | 10.5 | `3676812541002171996` |
| 1000 | native, warm cache | 17.0 | 717 | 5.1 | `3676812541002171996` |
| 1000 | C, `clang -O0` | 264.6 | 764 | 11.1 | `3676812541002171996` |
| 1000 | C, `clang -O2` | 1403.6 | 888 | 11.2 | `3676812541002171996` |
| 10000 | native, cold cache | 329.3 | 6489 | 13.3 | `6939453045557162392` |
| 10000 | native, warm cache | 19.6 | 6489 | 7.6 | `6939453045557162392` |
| 10000 | C, `clang -O0` | 2051.8 | 7067 | 13.3 | `6939453045557162392` |
| 10000 | C, `clang -O2` | 12687.9 | 8316 | 11.7 | `6939453045557162392` |
| 50000 | native, cold cache | 1788.5 | 32376 | 15.9 | `2198833417820287608` |
| 50000 | native, warm cache | 33.2 | 32376 | 16.2 | `2198833417820287608` |
| 50000 | C, `clang -O0` | 10503.2 | 35302 | 14.8 | `2198833417820287608` |
| 50000 | C, `clang -O2` | 68696.5 | 41797 | 10.5 | `2198833417820287608` |

| stage of the native build, ms | 1000 functions | 10000 functions | 50000 functions |
|---|---|---|---|
| parse | 12.3 | 30.0 | 101.2 |
| check | 16.1 | 96.1 | 439.7 |
| routes | 5.5 | 34.3 | 194.6 |
| lower | 11.7 | 123.9 | 808.5 |
| generate | 2.2 | 10.6 | 58.9 |
| link | 1.0 | 18.9 | 95.5 |
| write | 1.7 | 7.9 | 30.0 |
| total | 50.4 | 321.8 | 1728.5 |

The stage timings are from one additional uncached native build per size. They exclude process startup.

## TCP completion loops (step 72.9)

On 2027-01-01 the [loop comparison](implemented-proofs/72.9-loops.txt)
ran on Linux x86-64, kernel 7.4.0-458.vanilla.fc45.x86_64. One thread
served 64 clients on loopback. Each process checked 6,144 echoes of 64
bytes. Timing excluded connection setup and posting each batch's first
server reads. The idle test called Poll 1,000 times with 64 outstanding
reads. The busy test timed 96 batches of 64 round trips, including the
clients. The table gives the median of three unoptimized runs per driver,
rotating order, with recording off. CPU is the owner thread's time.

| Build | Driver | Idle ns/poll | Idle CPU ns/poll | Echoes/s | Batch p50 µs | Batch p99 µs | Busy CPU µs |
|---|---|---:|---:|---:|---:|---:|---:|
| Native | poll | 6720 | 6654 | 76352 | 830 | 1282 | 58711 |
| Native | epoll | 811 | 807 | 66984 | 941 | 1799 | 68407 |
| Native | io_uring | 463 | 463 | 78671 | 803 | 1236 | 55086 |
| C | poll | 5498 | 5478 | 76817 | 814 | 1384 | 57726 |
| C | epoll | 456 | 452 | 68300 | 927 | 1503 | 66716 |
| C | io_uring | 131 | 131 | 78738 | 784 | 1458 | 54342 |

A separate pass counted blocks and peak live bytes from the loop
allocator. Both builds measured 24,841 allocations and 328,520 peak
bytes for poll and 24,839 allocations and 324,416 peak bytes for each
other driver. All ended with zero live blocks and zero double frees.
These figures exclude sockets and kernel mappings. For this configuration
the ring also maps 512 submission entries of 64 bytes, the shared counters
and indices and 1,024 completion entries of 16 bytes.

The default tries io_uring for its lower idle and busy CPU use and higher
throughput on this workload. A C run had a p99 batch time of 2,195 µs
on the ring. Tail latency varies over 96 batches. Remeasure with the
application's concurrency and payloads. Above the ring limit or on a
restricted kernel the automatic driver uses epoll, which avoids polling
all idle sockets. Run `scripts/proof.sh 72.9-loops examples/async-echo -script=proof.sh`
on a Linux host with both drivers to repeat the comparison.

## HTTP servers (step 73.6)

The [proof](implemented-proofs/73.6-http.txt) contains all 32 comparisons for Linux amd64, native and GCC 16.2.1 without optimization. Four Python clients each issue 96 health requests on warmed HTTP/1.1 connections over loopback. Compare those alone, with 32 extra idle connections, with two clients pausing before reading 4 MiB each, or with two blocked handlers. Each server allows 64 connections. Async uses two loops and eight handler threads.

These native results have recording off. Timing columns give medians across three runs, including Python overhead. Thread counts cover the server process immediately before the burst. A separate run counts allocation and resize calls and peak live bytes through the server allocator over its lifetime, including startup and the extra connections. This excludes thread stacks, kernel buffers and allocations through other allocators.

| Workload | Mode | Threads | Requests/s | p50 µs | p99 µs | Calls | Peak bytes |
|---|---|---:|---:|---:|---:|---:|---:|
| Short | Default | 7 | 13,779 | 201 | 1,144 | 453 | 90,700 |
| Short | Async | 12 | 13,092 | 259 | 1,011 | 2,068 | 247,156 |
| Idle | Default | 39 | 9,130 | 376 | 1,146 | 933 | 806,220 |
| Idle | Async | 12 | 8,557 | 224 | 2,375 | 2,840 | 1,133,748 |
| Slow | Default | 9 | 8,990 | 333 | 1,780 | 483 | 135,796 |
| Slow | Async | 12 | 8,680 | 391 | 1,377 | 2,250 | 434,772 |
| Blocked | Default | 9 | 9,049 | 337 | 1,394 | 483 | 135,428 |
| Blocked | Async | 12 | 8,868 | 325 | 2,533 | 2,116 | 302,382 |

With recording enabled the native short runs reached 13,938 and 8,292 requests/s respectively, using 395,604 and 551,648 peak bytes including the recording tree. The corresponding C runs reached 13,847 and 13,051 requests/s. Timing varies at this scale. The consistent benefit in this experiment was a fixed thread count with many idle clients. The default remains unchanged. Separate checks verify a full queue returns 503, admitted requests complete during drain and all tracked blocks are freed.

## HTTP/1 keep-alive (step 73.7)

Median of five runs on Linux amd64, Ryzen AI Max+ 395. Each server used CPUs 0–3. Eight client threads on CPUs 8–15 sent one request at a time per connection over 64 loopback connections. Each run warmed up for one second. The 41-byte request had only Host and ran for five seconds. The 275-byte request had ten fields and ran for three seconds. Both fetched `GET /health` with a two-byte `OK` body.

| Server | 41 bytes, req/s | Change | p99 µs | 275 bytes, req/s | Change | p99 µs |
|---|---:|---:|---:|---:|---:|---:|
| Varemara Clang | 607,605 → 631,052 | +3.9% | 133 → 124 | 492,705 → 522,908 | +6.1% | 149 → 138 |
| Varemara GCC | 562,738 → 606,211 | +7.7% | 135 → 126 | 453,307 → 501,011 | +10.5% | 163 → 155 |
| Varemara native | 293,958 → 321,905 | +9.5% | 253 → 242 | 185,411 → 214,391 | +15.6% | 383 → 334 |
| Rust Hyper | 616,252 | — | 179 | 537,953 | — | 205 |
| Go net/http | 424,643 | — | 611 | 348,867 | — | 780 |

Arrows compare `0174437c` with `feat/http-performance`. Both ran four async loops with inline handlers. GCC 16.2.1 and Clang 23.1.8 used `-release -lto`. Native used its default flags. Go 1.27.3 used GOMAXPROCS=4. Rust 1.101.0 ran Hyper 1.13.1 on Tokio 1.55.1 with four workers in release mode.

The short request stays below the [SIMD threshold](SIMD.md#http1-header-boundaries-step-737). Clang and Hyper had overlapping throughput ranges. These results cover a small in-memory handler without TLS or storage access.

## Async HTTP/1.1 request parsing (step 73.8)

Median of five runs per configuration on Linux amd64, Ryzen AI Max+ 395. Arrows compare `c99c7688` with step 73.8 in the same experiment. CPU is server user plus kernel time per response. The p99 column gives latency after the change or for the reference server.

### 41 bytes, one header

| Server | Requests/s | Change | CPU µs | p99 µs |
|---|---:|---:|---:|---:|
| Varemara Clang | 599,083 → 652,534 | +8.9% | 4.02 → 3.60 | 119 |
| Varemara GCC | 582,983 → 632,437 | +8.5% | 4.25 → 3.78 | 119 |
| Varemara native | 317,218 → 360,902 | +13.8% | 9.69 → 8.19 | 201 |
| Rust Hyper | 605,153 | — | 3.31 | 180 |
| Go net/http | 414,638 | — | 6.00 | 622 |

### 275 bytes, ten headers

| Server | Requests/s | Change | CPU µs | p99 µs |
|---|---:|---:|---:|---:|
| Varemara Clang | 526,113 → 607,664 | +15.5% | 4.88 → 4.04 | 131 |
| Varemara GCC | 508,838 → 583,008 | +14.6% | 5.14 → 4.25 | 125 |
| Varemara native | 215,761 → 277,818 | +28.8% | 15.58 → 11.50 | 264 |
| Rust Hyper | 557,324 | — | 3.81 | 193 |
| Go net/http | 354,614 | — | 7.29 | 763 |

On ten headers Clang served 9.0% more requests/s than Hyper and used 5.9% more CPU per response. Across five runs Clang ranged from 599,706 to 630,863 requests/s and Hyper from 554,069 to 580,009.

### Header count and size

| Request | Clang before | Clang after | Rust Hyper | Go net/http |
|---|---:|---:|---:|---:|
| 275 bytes, two fields | 601,451 | 645,244 | 595,855 | 395,565 |
| 275 bytes, ten fields | 526,113 | 607,664 | 557,324 | 354,614 |
| 275 bytes, ten fields with five standard names replaced | 530,738 | 594,945 | 544,724 | 348,472 |
| 1,024 bytes, two fields | 581,254 | 636,671 | 581,440 | 350,631 |

The last table shows requests/s. The two-field requests use Host and a padded X-Trace value. The ten-field requests use Host, five other standard fields and four custom fields. Renaming five fields keeps the original lengths and values.

The servers used CPUs 0–3. Varemara ran four async loops with inline handlers. GCC 16.2.1 and Clang 23.1.8 used `-release -lto`. Native used its default flags. Go 1.27.3 ran with `GOMAXPROCS=4`. Rust 1.101.0 ran Hyper 1.13.1 on Tokio 1.55.1 with four workers in release mode.

Each trial started a new server. Eight client threads on CPUs 8–15 sent one `GET /health` at a time per connection over 64 persistent loopback connections. The client checked the 118-byte response including status 200, content length and the two-byte body. Each run warmed up for one second and measured three seconds. Trial order rotated across five rounds.

The 140 runs completed 214,494,050 timed exchanges. CPU covers the server process lifetime including startup, the probe, warm-up and drain, divided by all completed responses. Throughput and latency exclude warm-up and drain. Larger requests here have more header data. The test uses no request body, TLS or storage.
