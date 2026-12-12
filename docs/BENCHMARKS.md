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

**What the numbers say.** The native backend builds the program of 10,000 functions 19 times as fast as `gcc -O0` and 60 times as fast as `gcc -O2`, and that of 50,000 functions 17 and 56 times as fast. Writing machine code, linking and writing the file are together a tenth of a build: the rest is the front end, above all checking and lowering, which run on one processor and which the C backend needs too. No stage takes more than half of the time. What it costs is the speed of the program: the one of 50,000 functions runs 3.5 times as long as that of `gcc -O0` and 6 times as long as that of `gcc -O2`. The times of the small programs are mostly the start of a process. Programs that do real work are measured in step 18.2.
