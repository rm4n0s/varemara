# SIMD in the library

The functions of the library that have a SIMD version ([SPEC §17.4](SPEC.md)), each measured against the code that was ported from Go, with gcc, clang and the native backend. `scripts/bench-simd.sh` writes the table.

A SIMD version stays only when it is at least 1.5 times as fast as the ported code from 64 bytes on, and not slower below. What was tried and did not get there is listed under the table, with its numbers.

## The table

Measured on: AMD Ryzen 9 6900HX with Radeon Graphics. Each number is the least of 7 runs of 100ms each. The load average was 32.04 29.64 29.92 at the start and 6.67 19.45 26.28 at the end. Sixteen processors were shared with test suites and other work, so the last digit of a row means nothing, and a difference of a tenth little.

| function | size | gcc: ported, ns | SIMD, ns | times as fast | clang: ported, ns | SIMD, ns | times as fast | native: ported, ns | SIMD, ns | times as fast |
|---|---|---|---|---|---|---|---|---|---|---|
| `internal/bytealg.IndexByte` | 8 | 12.31 | 12.30 | 1.00 | 5.363 | 5.828 | 0.92 | 24.00 | 23.51 | 1.02 |
| `internal/bytealg.IndexByte` | 16 | 14.88 | 16.91 | 0.88 | 9.344 | 5.546 | 1.68 | 38.38 | 19.21 | 2.00 |
| `internal/bytealg.IndexByte` | 32 | 19.72 | 17.23 | 1.14 | 14.25 | 6.160 | 2.31 | 66.61 | 23.27 | 2.86 |
| `internal/bytealg.IndexByte` | 64 | 36.96 | 17.84 | 2.07 | 32.11 | 6.771 | 4.74 | 134.9 | 38.75 | 3.48 |
| `internal/bytealg.IndexByte` | 1024 | 331.9 | 27.39 | 12.12 | 332.5 | 18.25 | 18.22 | 1894 | 217.5 | 8.71 |
| `internal/bytealg.IndexByte` | 65536 | 20214 | 663.5 | 30.47 | 20167 | 656.3 | 30.73 | 120609 | 12247 | 9.85 |
| `internal/bytealg.LastIndexByte` | 8 | 14.16 | 14.47 | 0.98 | 6.798 | 7.963 | 0.85 | 21.32 | 20.62 | 1.03 |
| `internal/bytealg.LastIndexByte` | 16 | 18.66 | 16.98 | 1.10 | 11.74 | 6.466 | 1.82 | 35.70 | 19.23 | 1.86 |
| `internal/bytealg.LastIndexByte` | 32 | 27.25 | 17.49 | 1.56 | 16.91 | 7.152 | 2.36 | 64.60 | 22.66 | 2.85 |
| `internal/bytealg.LastIndexByte` | 64 | 52.04 | 18.01 | 2.89 | 41.99 | 7.597 | 5.53 | 131.2 | 37.68 | 3.48 |
| `internal/bytealg.LastIndexByte` | 1024 | 568.7 | 27.61 | 20.60 | 485.1 | 18.64 | 26.02 | 1853 | 213.2 | 8.69 |
| `internal/bytealg.LastIndexByte` | 65536 | 35300 | 664.4 | 53.13 | 30295 | 658.5 | 46.01 | 117618 | 12165 | 9.67 |
| `internal/bytealg.Count` | 8 | 12.29 | 14.54 | 0.85 | 4.617 | 5.405 | 0.85 | 22.15 | 22.37 | 0.99 |
| `internal/bytealg.Count` | 16 | 18.84 | 21.88 | 0.86 | 7.682 | 7.548 | 1.02 | 34.78 | 29.75 | 1.17 |
| `internal/bytealg.Count` | 32 | 22.23 | 22.01 | 1.01 | 13.36 | 8.157 | 1.64 | 60.33 | 33.76 | 1.79 |
| `internal/bytealg.Count` | 64 | 28.99 | 21.92 | 1.32 | 26.39 | 7.611 | 3.47 | 122.5 | 53.58 | 2.29 |
| `internal/bytealg.Count` | 1024 | 232.3 | 40.07 | 5.80 | 400.2 | 19.14 | 20.91 | 1652 | 247.9 | 6.66 |
| `internal/bytealg.Count` | 65536 | 13891 | 683.1 | 20.34 | 24965 | 662.2 | 37.70 | 103939 | 12424 | 8.37 |
| `internal/bytealg.Compare` | differ-early | 15.09 | 19.76 | 0.76 | 10.16 | 8.626 | 1.18 | 52.25 | 18.63 | 2.80 |
| `internal/bytealg.Compare` | 8 | 16.94 | 15.26 | 1.11 | 10.34 | 8.790 | 1.18 | 52.14 | 34.42 | 1.51 |
| `internal/bytealg.Compare` | 16 | 23.14 | 16.64 | 1.39 | 16.98 | 7.998 | 2.12 | 91.56 | 34.03 | 2.69 |
| `internal/bytealg.Compare` | 32 | 35.41 | 19.16 | 1.85 | 29.49 | 10.68 | 2.76 | 175.6 | 49.54 | 3.54 |
| `internal/bytealg.Compare` | 64 | 67.41 | 18.50 | 3.64 | 54.05 | 10.07 | 5.37 | 328.7 | 50.42 | 6.52 |
| `internal/bytealg.Compare` | 1024 | 805.7 | 33.79 | 23.84 | 801.4 | 25.34 | 31.63 | 5030 | 72.79 | 69.10 |
| `internal/bytealg.Compare` | 65536 | 50410 | 1287 | 39.17 | 50572 | 1279 | 39.54 | 321275 | 1493 | 215.19 |
| `internal/bytealg.Compare` | differ-8 | 16.01 | 15.10 | 1.06 | 9.570 | 8.808 | 1.09 | 48.32 | 34.55 | 1.40 |
| `internal/bytealg.Compare` | differ-16 | 22.49 | 20.06 | 1.12 | 15.72 | 8.790 | 1.79 | 87.92 | 20.18 | 4.36 |
| `internal/bytealg.Compare` | differ-32 | 34.80 | 21.88 | 1.59 | 28.03 | 12.63 | 2.22 | 179.7 | 63.45 | 2.83 |
| `internal/bytealg.Compare` | differ-64 | 66.53 | 23.12 | 2.88 | 54.77 | 13.36 | 4.10 | 335.9 | 64.25 | 5.23 |
| `internal/bytealg.Compare` | differ-1024 | 805.1 | 52.42 | 15.36 | 800.8 | 39.75 | 20.15 | 5048 | 106.8 | 47.27 |
| `internal/bytealg.Compare` | differ-65536 | 50422 | 2555 | 19.73 | 50723 | 2544 | 19.94 | 322180 | 2921 | 110.30 |
| `internal/bytealg.Index` | 8 | 21.67 | 24.96 | 0.87 | 10.54 | 13.32 | 0.79 | 63.27 | 68.20 | 0.93 |
| `internal/bytealg.Index` | 32 | 33.02 | 25.64 | 1.29 | 22.90 | 16.62 | 1.38 | 124.9 | 75.76 | 1.65 |
| `internal/bytealg.Index` | 64 | 57.59 | 24.36 | 2.36 | 38.35 | 17.85 | 2.15 | 215.1 | 89.92 | 2.39 |
| `internal/bytealg.Index` | 1024 | 784.9 | 39.73 | 19.76 | 489.2 | 30.19 | 16.20 | 2703 | 454.5 | 5.95 |
| `internal/bytealg.Index` | 65536 | 46872 | 1334 | 35.14 | 30482 | 1201 | 25.38 | 168288 | 24256 | 6.94 |
| `internal/bytealg.Index` | often-64 | 115.3 | 139.2 | 0.83 | 108.0 | 129.6 | 0.83 | 388.4 | 567.5 | 0.68 |
| `internal/bytealg.Index` | often-1024 | 1303 | 1332 | 0.98 | 1597 | 1626 | 0.98 | 4985 | 5195 | 0.96 |
| `internal/bytealg.Index` | often-65536 | 80657 | 80689 | 1.00 | 100766 | 100764 | 1.00 | 314565 | 314927 | 1.00 |

A case is the number of bytes of the data. In the rows of `Compare` the two slices are the same, in `differ-N` they differ in their last byte, and in `differ-early` they are 1024 bytes that differ in the 9th. In the rows of `Index` the needle has 4 bytes and is at the end; in `often-N` its first and last byte match at every place of the data.

## Where a row is not 1.5 times as fast

From 64 bytes on:

- `Count` at 64 bytes with gcc: 1.32 (3.5 with clang, 2.3 natively, and 5.8 with gcc at 1024).
- `Compare`, `differ-early`: 0.76 with gcc and 1.18 with clang. Go's loop is done after 9 steps; the size of the data is not what it costs.
- `Index`, `often-N`: 0.68 to 1.00. Both end in the same search of Rabin and Karp, and the look with vectors before it is lost: at 64 bytes 20 to 180 ns, at 1024 and more 4 per cent or less.

Below 64 bytes a version must not be slower, and some rows are, by 0.5 to 5 ns. `IndexByte` of 8 and 16 bytes, `LastIndexByte` of 8 and `Count` of 8 and 16 are down to 0.85: what it costs to choose the version and to set up a single vector. `Index` of 8 bytes is down to 0.79: it has one more call, to `IndexGeneric`. The versions stay.

## With AVX2

From 64 bytes on (`Index`: from 64 places on) a processor with AVX2 takes the version with 32 bytes in a vector. The same benchmarks with that turned off, ns at 65536 bytes, SSE2 and AVX2:

| function | gcc | clang | native |
|---|---|---|---|
| `IndexByte` | 1291, 663 | 1593, 656 | 25130, 12247 |
| `LastIndexByte` | 1926, 664 | 1284, 658 | 25164, 12165 |
| `Count` | 1097, 683 | 1382, 662 | 23510, 12424 |
| `Index` | 6361, 1334 | 5901, 1201 | 22794, 24256 |

`Index` gains nothing natively, and `Count` with gcc nothing at 1024 bytes (32 ns with SSE2, 40 with AVX2).

## The runtime

A native program copies, clears and compares memory with the routines of `std/runtime/sys_linux_amd64.s`. `vr_memmove` and `vr_memzero` had the vectors of SSE2 already and did not change. `vr_memcmp`, which the comparison of strings is (`==`, `<`), compared 8 bytes at a time; from 16 bytes on it now compares 16 at once, 64 in a turn. Natively, ns for one comparison of two strings, the least of 7 runs:

| bytes | `==` of equal strings, before | after | `<` of strings that differ in the last byte, before | after |
|---|---|---|---|---|
| 8 | 17.0 | 16.9 | 18.3 | 18.4 |
| 16 | 17.7 | 17.1 | 18.6 | 17.2 |
| 31 | 20.0 | 17.5 | 18.3 | 17.5 |
| 64 | 19.0 | 17.9 | 21.2 | 20.1 |
| 1024 | 95.3 | 38.5 | 99.9 | 38.7 |
| 65536 | 5065 | 1441 | 5080 | 1446 |

A build through C takes these from the C library, which has its own vector code. A program without a system (`std/runtime/mem_freestanding.vare`) keeps its loops.

## `bytes` and `strings`

The versions of step 25.3, each against the function under its name with the suffix `Generic`. The benchmarks are in `std/bytes/simd_test.vare` and `std/strings/simd_test.vare`, and their data is what costs the loop the most: what is looked for is at the far end, or nowhere.

Measured on the same machine, the least of 5 runs of 8ms each, with a load average between 10 and 46.

| function | size | gcc: ported, ns | SIMD, ns | times as fast | clang: ported, ns | SIMD, ns | times as fast | native: ported, ns | SIMD, ns | times as fast |
|---|---|---|---|---|---|---|---|---|---|---|
| `bytes.IndexAny` | 8 | 37.83 | 43.86 | 0.86 | 25.86 | 28.42 | 0.91 | 164.4 | 171.6 | 0.96 |
| `bytes.IndexAny` | 64 | 41.86 | 23.95 | 1.75 | 53.82 | 24.12 | 2.23 | 523.3 | 106.1 | 4.93 |
| `bytes.IndexAny` | 1024 | 342.4 | 68.13 | 5.03 | 406.1 | 61.46 | 6.61 | 5889 | 394.8 | 14.92 |
| `bytes.IndexAny` | 65536 | 20231 | 2921 | 6.93 | 23620 | 2707 | 8.73 | 368655 | 18840 | 19.57 |
| `bytes.LastIndexAny` | 8 | 39.53 | 41.13 | 0.96 | 27.70 | 31.14 | 0.89 | 158.2 | 163.8 | 0.97 |
| `bytes.LastIndexAny` | 64 | 54.18 | 24.46 | 2.22 | 66.22 | 23.74 | 2.79 | 529.4 | 110.6 | 4.79 |
| `bytes.LastIndexAny` | 1024 | 625.8 | 66.94 | 9.35 | 662.9 | 55.99 | 11.84 | 6015 | 398.9 | 15.08 |
| `bytes.LastIndexAny` | 65536 | 36882 | 2737 | 13.48 | 40308 | 2350 | 17.15 | 374017 | 19470 | 19.21 |
| `bytes.LastIndex` | 8 | 27.71 | 33.63 | 0.82 | 26.21 | 26.38 | 0.99 | 90.57 | 96.33 | 0.94 |
| `bytes.LastIndex` | 64 | 94.35 | 26.87 | 3.51 | 123.9 | 24.76 | 5.00 | 366.2 | 74.06 | 4.94 |
| `bytes.LastIndex` | 1024 | 1277 | 63.47 | 20.12 | 1826 | 47.05 | 38.81 | 4918 | 432.8 | 11.36 |
| `bytes.LastIndex` | 65536 | 80675 | 2877 | 28.04 | 114842 | 1642 | 69.94 | 312377 | 24437 | 12.78 |
| `bytes.Split` | 8 | 76.41 | 85.91 | 0.89 | 50.60 | 59.66 | 0.85 | 229.8 | 227.9 | 1.01 |
| `bytes.Split` | 64 | 326.7 | 96.49 | 3.39 | 205.5 | 64.10 | 3.21 | 703.8 | 366.6 | 1.92 |
| `bytes.Split` | 1024 | 4693 | 516.8 | 9.08 | 2960 | 315.6 | 9.38 | 11106 | 2508 | 4.43 |
| `bytes.Split` | 65536 | 294500 | 28890 | 10.19 | 189752 | 16565 | 11.45 | 804304 | 251602 | 3.20 |
| `bytes.SplitLong` | 8 | 77.24 | 87.36 | 0.88 | 51.42 | 60.13 | 0.86 | 237.6 | 237.1 | 1.00 |
| `bytes.SplitLong` | 64 | 92.66 | 84.39 | 1.10 | 63.07 | 55.02 | 1.15 | 321.0 | 277.9 | 1.16 |
| `bytes.SplitLong` | 1024 | 120.1 | 134.0 | 0.90 | 84.67 | 96.51 | 0.88 | 702.1 | 728.1 | 0.96 |
| `bytes.SplitLong` | 65536 | 1411 | 1428 | 0.99 | 1377 | 1382 | 1.00 | 24887 | 24880 | 1.00 |
| `bytes.Fields` | 8 | 32.14 | 32.94 | 0.98 | 28.40 | 33.96 | 0.84 | 194.0 | 204.7 | 0.95 |
| `bytes.Fields` | 64 | 120.3 | 63.76 | 1.89 | 111.1 | 71.73 | 1.55 | 678.9 | 363.7 | 1.87 |
| `bytes.Fields` | 1024 | 1555 | 780.3 | 1.99 | 1401 | 651.2 | 2.15 | 8609 | 3652 | 2.36 |
| `bytes.Fields` | 65536 | 97343 | 47163 | 2.06 | 88049 | 39069 | 2.25 | 680270 | 365754 | 1.86 |
| `bytes.ToTitle` | 8 | 240.4 | 250.1 | 0.96 | 73.00 | 81.67 | 0.89 | 533.1 | 530.5 | 1.00 |
| `bytes.ToTitle` | 64 | 1722 | 83.41 | 20.65 | 467.9 | 57.32 | 8.16 | 3322 | 264.2 | 12.57 |
| `bytes.ToTitle` | 1024 | 27131 | 164.5 | 164.93 | 7124 | 148.3 | 48.04 | 51061 | 1384 | 36.89 |
| `bytes.ToTitle` | 65536 | 1735318 | 6956 | 249.47 | 472478 | 6318 | 74.78 | 3313495 | 113977 | 29.07 |
| `bytes.EqualFold` | 8 | 16.50 | 21.81 | 0.76 | 15.81 | 19.39 | 0.82 | 105.6 | 115.2 | 0.92 |
| `bytes.EqualFold` | 64 | 98.76 | 48.46 | 2.04 | 99.59 | 37.38 | 2.66 | 569.4 | 105.4 | 5.40 |
| `bytes.EqualFold` | 1024 | 1427 | 103.0 | 13.85 | 1427 | 86.83 | 16.43 | 8428 | 792.1 | 10.64 |
| `bytes.EqualFold` | 65536 | 90665 | 4147 | 21.86 | 90688 | 3820 | 23.74 | 540504 | 47160 | 11.46 |
| `bytes.Runes` | 8 | 46.84 | 44.82 | 1.05 | 34.72 | 39.60 | 0.88 | 279.4 | 291.8 | 0.96 |
| `bytes.Runes` | 64 | 200.2 | 84.50 | 2.37 | 189.3 | 78.54 | 2.41 | 1520 | 385.5 | 3.94 |
| `bytes.Runes` | 1024 | 2634 | 575.2 | 4.58 | 2595 | 842.8 | 3.08 | 22272 | 3425 | 6.50 |
| `bytes.Runes` | 65536 | 165567 | 33355 | 4.96 | 165310 | 50720 | 3.26 | 1561410 | 347810 | 4.49 |
| `bytes.RunesGreek` | 8 | 62.35 | 61.31 | 1.02 | 43.75 | 48.47 | 0.90 | 302.8 | 310.1 | 0.98 |
| `bytes.RunesGreek` | 64 | 303.8 | 145.3 | 2.09 | 270.4 | 147.6 | 1.83 | 1644 | 818.4 | 2.01 |
| `bytes.RunesGreek` | 1024 | 4498 | 1924 | 2.34 | 3888 | 2040 | 1.91 | 24294 | 10940 | 2.22 |
| `bytes.RunesGreek` | 65536 | 286322 | 119925 | 2.39 | 247497 | 128312 | 1.93 | 1688362 | 816400 | 2.07 |
| `strings.LastIndex` | 8 | 16.90 | 18.45 | 0.92 | 14.75 | 16.61 | 0.89 | 80.59 | 86.08 | 0.94 |
| `strings.LastIndex` | 64 | 100.2 | 26.16 | 3.83 | 94.12 | 23.11 | 4.07 | 349.1 | 87.81 | 3.98 |
| `strings.LastIndex` | 1024 | 1581 | 65.06 | 24.30 | 1575 | 50.23 | 31.36 | 4747 | 451.6 | 10.51 |
| `strings.LastIndex` | 65536 | 97465 | 2871 | 33.95 | 100711 | 1630 | 61.79 | 301848 | 24557 | 12.29 |
| `strings.Split` | 8 | 39.99 | 46.35 | 0.86 | 34.55 | 36.65 | 0.94 | 221.1 | 226.7 | 0.98 |
| `strings.Split` | 64 | 251.7 | 94.64 | 2.66 | 198.3 | 62.74 | 3.16 | 811.0 | 346.9 | 2.34 |
| `strings.Split` | 1024 | 3625 | 523.1 | 6.93 | 2991 | 300.0 | 9.97 | 12406 | 2249 | 5.52 |
| `strings.Split` | 65536 | 227962 | 28468 | 8.01 | 191742 | 15223 | 12.60 | 873019 | 204380 | 4.27 |
| `strings.SplitLong` | 8 | 39.97 | 45.90 | 0.87 | 34.51 | 36.77 | 0.94 | 221.2 | 228.0 | 0.97 |
| `strings.SplitLong` | 64 | 87.54 | 80.23 | 1.09 | 65.29 | 54.37 | 1.20 | 311.5 | 275.3 | 1.13 |
| `strings.SplitLong` | 1024 | 115.6 | 122.6 | 0.94 | 87.62 | 99.38 | 0.88 | 693.8 | 718.2 | 0.97 |
| `strings.SplitLong` | 65536 | 1411 | 1414 | 1.00 | 1378 | 1385 | 0.99 | 24857 | 24877 | 1.00 |
| `strings.Fields` | 8 | 28.75 | 29.27 | 0.98 | 28.62 | 30.23 | 0.95 | 197.6 | 197.4 | 1.00 |
| `strings.Fields` | 64 | 112.4 | 71.76 | 1.57 | 116.0 | 71.51 | 1.62 | 673.0 | 368.5 | 1.83 |
| `strings.Fields` | 1024 | 1430 | 656.3 | 2.18 | 1541 | 597.9 | 2.58 | 8335 | 3500 | 2.38 |
| `strings.Fields` | 65536 | 90908 | 39557 | 2.30 | 97366 | 35376 | 2.75 | 621108 | 311331 | 2.00 |
| `strings.ToUpper` | 8 | 56.51 | 57.50 | 0.98 | 41.08 | 43.06 | 0.95 | 323.2 | 331.3 | 0.98 |
| `strings.ToUpper` | 64 | 258.1 | 58.04 | 4.45 | 206.3 | 53.02 | 3.89 | 1492 | 233.6 | 6.39 |
| `strings.ToUpper` | 1024 | 3522 | 131.8 | 26.72 | 2901 | 141.5 | 20.50 | 20965 | 904.4 | 23.18 |
| `strings.ToUpper` | 65536 | 223662 | 5393 | 41.47 | 184160 | 4854 | 37.94 | 1380097 | 85244 | 16.19 |
| `strings.ToLower` | 8 | 56.88 | 57.29 | 0.99 | 41.08 | 42.90 | 0.96 | 325.9 | 337.1 | 0.97 |
| `strings.ToLower` | 64 | 256.6 | 57.94 | 4.43 | 208.2 | 53.45 | 3.90 | 1475 | 232.7 | 6.34 |
| `strings.ToLower` | 1024 | 3517 | 131.2 | 26.81 | 3021 | 143.3 | 21.08 | 21138 | 903.1 | 23.41 |
| `strings.ToLower` | 65536 | 223730 | 5369 | 41.67 | 194368 | 5258 | 36.97 | 1387974 | 85182 | 16.29 |
| `strings.ToTitle` | 8 | 75.61 | 76.28 | 0.99 | 77.00 | 76.90 | 1.00 | 480.2 | 475.1 | 1.01 |
| `strings.ToTitle` | 64 | 288.7 | 82.57 | 3.50 | 309.4 | 72.15 | 4.29 | 2084 | 293.3 | 7.11 |
| `strings.ToTitle` | 1024 | 3849 | 179.3 | 21.47 | 4246 | 182.0 | 23.33 | 29376 | 1395 | 21.06 |
| `strings.ToTitle` | 65536 | 243128 | 6964 | 34.91 | 278791 | 6269 | 44.47 | 1908864 | 114477 | 16.67 |
| `strings.EqualFold` | 8 | 15.09 | 16.30 | 0.93 | 14.45 | 15.98 | 0.90 | 98.57 | 103.4 | 0.95 |
| `strings.EqualFold` | 64 | 107.2 | 25.90 | 4.14 | 98.03 | 26.09 | 3.76 | 561.1 | 121.2 | 4.63 |
| `strings.EqualFold` | 1024 | 1584 | 78.10 | 20.28 | 1425 | 77.15 | 18.47 | 8414 | 814.6 | 10.33 |
| `strings.EqualFold` | 65536 | 101325 | 3817 | 26.55 | 90675 | 3812 | 23.79 | 545166 | 47533 | 11.47 |
| `strings.ByteStringReplacerWrite` | 8 | 31.43 | 34.66 | 0.91 | 28.49 | 29.73 | 0.96 | 104.6 | 103.3 | 1.01 |
| `strings.ByteStringReplacerWrite` | 64 | 108.2 | 52.54 | 2.06 | 58.98 | 33.57 | 1.76 | 272.9 | 154.8 | 1.76 |
| `strings.ByteStringReplacerWrite` | 1024 | 1650 | 472.6 | 3.49 | 873.6 | 444.6 | 1.96 | 4005 | 1937 | 2.07 |
| `strings.ByteStringReplacerWrite` | 65536 | 105338 | 28700 | 3.67 | 55638 | 28127 | 1.98 | 254202 | 121652 | 2.09 |
| `strings.GenericReplacerWrite` | 8 | 30.57 | 32.65 | 0.94 | 30.15 | 31.07 | 0.97 | 170.0 | 186.3 | 0.91 |
| `strings.GenericReplacerWrite` | 64 | 89.80 | 58.07 | 1.55 | 108.7 | 54.87 | 1.98 | 478.3 | 236.8 | 2.02 |
| `strings.GenericReplacerWrite` | 1024 | 1197 | 561.2 | 2.13 | 1499 | 518.3 | 2.89 | 6477 | 2029 | 3.19 |
| `strings.GenericReplacerWrite` | 65536 | 75288 | 33382 | 2.26 | 94538 | 31642 | 2.99 | 409894 | 119526 | 3.43 |
| `strings.IndexAny` | 8 | 61.03 | 66.22 | 0.92 | 91.50 | 113.2 | 0.81 | 478.9 | 495.6 | 0.97 |
| `strings.IndexAny` | 64 | 48.43 | 30.06 | 1.61 | 88.09 | 39.52 | 2.23 | 818.7 | 274.3 | 2.98 |
| `strings.IndexAny` | 1024 | 389.1 | 72.85 | 5.34 | 963.1 | 107.5 | 8.96 | 10561 | 756.4 | 13.96 |
| `strings.IndexAny` | 65536 | 23039 | 2931 | 7.86 | 55346 | 4607 | 12.01 | 667155 | 40150 | 16.62 |
| `strings.LastIndexAny` | 8 | 74.27 | 75.07 | 0.99 | 129.0 | 132.1 | 0.98 | 532.7 | 542.4 | 0.98 |
| `strings.LastIndexAny` | 64 | 54.59 | 28.38 | 1.92 | 132.1 | 41.39 | 3.19 | 815.9 | 197.9 | 4.12 |
| `strings.LastIndexAny` | 1024 | 651.9 | 69.70 | 9.35 | 1722 | 107.3 | 16.05 | 10390 | 789.0 | 13.17 |
| `strings.LastIndexAny` | 65536 | 40381 | 2936 | 13.75 | 106208 | 4423 | 24.01 | 651302 | 40690 | 16.01 |
| `bytes.ToUpper` | 8 | 28.34 | 30.60 | 0.93 | 25.46 | 30.02 | 0.85 | 196.2 | 201.0 | 0.98 |
| `bytes.ToUpper` | 64 | 107.1 | 106.1 | 1.01 | 61.35 | 65.85 | 0.93 | 745.2 | 747.6 | 1.00 |
| `bytes.ToUpper` | 128 | 194.1 | 55.94 | 3.47 | 115.4 | 54.14 | 2.13 | 1394 | 259.1 | 5.38 |
| `bytes.ToUpper` | 1024 | 1344 | 134.9 | 9.96 | 735.8 | 136.6 | 5.39 | 9489 | 914.6 | 10.38 |
| `bytes.ToUpper` | 65536 | 88991 | 5445 | 16.34 | 43345 | 4775 | 9.08 | 646181 | 85005 | 7.60 |
| `bytes.ToLower` | 8 | 27.76 | 29.46 | 0.94 | 24.52 | 28.59 | 0.86 | 198.5 | 219.0 | 0.91 |
| `bytes.ToLower` | 64 | 105.2 | 107.8 | 0.98 | 61.05 | 66.19 | 0.92 | 746.6 | 751.4 | 0.99 |
| `bytes.ToLower` | 128 | 198.1 | 55.72 | 3.56 | 116.9 | 54.46 | 2.15 | 1367 | 262.4 | 5.21 |
| `bytes.ToLower` | 1024 | 1357 | 144.2 | 9.41 | 715.0 | 133.4 | 5.36 | 9518 | 920.7 | 10.34 |
| `bytes.ToLower` | 65536 | 88952 | 5426 | 16.39 | 43255 | 4910 | 8.81 | 646156 | 84598 | 7.64 |

A function that has its version from a length on runs the ported code for less, after one comparison of the length: from 16 bytes `bytes.IndexAny` and `LastIndexAny`, `Runes`, and `strings.ToUpper`, `ToLower` and `ToTitle`; from 16 places `LastIndex`; from 32 bytes `strings.IndexAny` and `LastIndexAny`, and `EqualFold`; from 64 `Split`, `Fields`, `bytes.ToTitle` and the two writes of `Replacer`; from 128 `bytes.ToUpper` and `ToLower`, which with clang are 1.3 times as fast at 64 bytes.

### Where a row is not 1.5 times as fast

From 64 bytes on, one kind of row: `SplitLong`, data of 64 bytes and more with one separator (0.88 to 1.2). Parts that long are for the ported code, whose `Count` and `IndexByte` have vectors since step 25.2, so no more is to be had; what the version adds is a count and a call, 10 to 15 ns at 1024 bytes and nothing that shows at 65536. With separators every few bytes (`Split`) it is many times as fast.

`bytes.ToUpper` and `ToLower` begin at 128 bytes. At 64 they were measured 2 to 3 times as fast with gcc and natively, and 1.2 to 1.3 times with clang, whose ported loop is quick.

Below the length where a version begins, both columns run the ported code, after a comparison of the length. Most rows differ by 5 ns or less, some by up to 22: the comparison, one more call, what the compiler puts into the caller, and the noise of the machine.

### With AVX2

The loops of step 25.3 take 32 bytes in a vector on a processor with AVX2, from 64 bytes on (the search for a byte of a set in `IndexAny` and `LastIndexAny` from 128). How many times as fast that is as the same loop with 16 bytes, gcc, clang and native, at a load average of about 37:

| loop | 64 bytes | 1024 | 65536 |
|---|---|---|---|
| `ScanLetters` | 1.20, 1.74, 1.22 | 1.59, 1.57, 1.28 | 1.88, 1.99, 0.79 |
| `FlipCase` | 1.16, 1.17, 1.31 | 2.25, 1.71, 1.63 | 2.22, 2.04, 1.84 |
| `IndexNotFold` | 1.21, 1.26, 1.32 | 2.04, 2.01, 1.54 | 2.09, 2.19, 1.53 |
| `IndexNonASCII` | 1.03, 1.03, 1.28 | 1.82, 1.75, 1.64 | 1.62, 1.73, 1.77 |
| `CountFields` | 1.10, 1.09, 1.43 | 1.38, 1.61, 1.38 | 1.39, 1.60, 1.38 |
| `IndexInSet` | 1.01, 1.26, 1.34 | 2.00, 2.09, 1.60 | 2.46, 2.29, 1.62 |
| the same from the end | 0.90, 1.35, 1.24 | 2.05, 1.94, 1.51 | 2.38, 2.18, 1.19 |
| `LastIndex` | 1.05, 1.11, 0.76 | 1.72, 2.31, 0.96 | 1.77, 3.21, 0.94 |

`LastIndex` gains nothing natively, and `ScanLetters` loses there at 65536 bytes; both are faster through C, and are kept.

## Tried and not kept

Each was measured in a package of its own, the least of 5 runs, with a load average between 3 and 18.

**`Equal` with `simd`**, a vector at a time below 64 bytes and 64 or 128 in a turn from there, against the ported body, which is the runtime's comparison. ns, ported and vectors:

| bytes | gcc | clang | native |
|---|---|---|---|
| 16 | 14.7, 13.6 | 5.6, 5.3 | 33, 21 |
| 64 | 15.2, 18.5 | 5.9, 9.9 | 34, 45 |
| 1024 | 30, 33 | 21, 25 | 57, 277 |
| 65536 | 1283, 1292 | 1280, 1286 | 1463, 15962 |

**`Compare` with `simd` from end to end**, against the runtime's `==` and `<`. ns, vectors and runtime:

| data | gcc | clang | native |
|---|---|---|---|
| 1024 bytes, the same | 44, 30 | 33, 21 | 279, 61 |
| 65536 bytes, the same | 1297, 1282 | 1286, 1275 | 15233, 1456 |
| 1024 bytes, the last differs | 45, 48 | 36, 36 | 283, 95 |
| 65536 bytes, the last differs | 1307, 2549 | 1298, 2540 | 15259, 2902 |

The last row is the price of two passes: through C, long strings that differ at their end would be twice as fast with a version of their own.

**`Count` with the bits of the masks added by `bits.OnesCount64`**, 64 bytes a turn, against counters of 8 bits. ns, bits and counters:

| bytes | gcc | clang | native |
|---|---|---|---|
| 1024 | 77, 28 | 63, 23 | 623, 402 |
| 65536 | 3900, 1081 | 3787, 1384 | 39106, 23824 |

**Loads through unsafe pointers** in place of slices of the data, in `IndexByte` with 64 bytes a turn and SSE2. ns, pointers and slices:

| bytes | gcc | clang | native |
|---|---|---|---|
| 1024 | 26, 29 | 23, 28 | 454, 411 |
| 65536 | 978, 1284 | 1277, 1591 | 27832, 25284 |

Through C a pointer saves the check of each load, up to a quarter of the time on a processor without AVX2. The slices stay: they are checked, and natively they are no slower.

**Versions of step 25.3**, in the packages `bytes` and `strings` themselves, the least of 3 to 5 runs, with a load average of 33 to 38 at the start. ns, ported and vectors.

| function and data | bytes | gcc | clang | native |
|---|---|---|---|---|
| `bytes.TrimSpace`, a word with a space at each end | 16 | 13.4, 24.0 | 9.3, 12.6 | 58, 72 |
| `bytes.TrimSpace`, white space and one letter | 16 | 18.8, 36.6 | 17.1, 22.6 | 94, 169 |
| the same | 64 | 51.5, 48.5 | 59.5, 28.8 | 223, 159 |
| the same | 1024 | 501, 147 | 665, 123 | 2699, 652 |
| `bytes.TrimLeft` with `"+-"`, a run of the two and one letter | 16 | 34, 79 | 28, 63 | 345, 319 |
| the same | 64 | 65, 87 | 60, 69 | 1127, 318 |
| the same | 1024 | 654, 125 | 515, 109 | 16525, 612 |
| `strings.Runes`, ASCII | 16 | 36, 61 | 37, 36 | 206, 225 |
| `strings.Runes`, ASCII and Greek | 1024 | 1530, 1737 | 1843, 2215 | 10090, 11188 |
| `bytes.IndexRune` of `RuneError`, ASCII and Greek | 64 | 207, 196 | 204, 201 | 1063, 1001 |
| `strings.IndexRune` of `RuneError`, ASCII | 16 | 13.8, 19.5 | 16.9, 18.4 | 78, 66 |
| `Replacer`, single bytes for single bytes, `Replace` | 64 | 35.9, 29.0 | 34.4, 28.4 | 330, 240 |
| the same, `WriteString` | 64 | 66, 53 | 56, 33 | 293, 157 |
| `Replacer`, single bytes for strings, `Replace` | 1024 | 1011, 812 | 1312, 319 | 5975, 3248 |
| the same, every byte replaced | 64 | 170, 196 | 164, 178 | 858, 944 |
| `Replacer`, one string of 8 bytes (`stringFinder.next`) | 64 | 16.4, 25.6 | 16.6, 24.9 | 66, 82 |
| the same | 1024 | 496, 41 | 483, 38 | 997, 436 |

The versions of `TrimSpace` and of the `Trim` functions took vectors only where the first byte and the eighth, or the last and the eighth from the end, were cut off; what the usual call lost is the price of that look and of the two calls. `stringFinder.next` with `bytealg.IndexString` was many times as fast on long data, and not where the pattern is near the size of the data, where the skips of Boyer and Moore are done at once.

## Without a version

`IndexRabinKarp`, `LastIndexRabinKarp`, `hashStr` and `hashStrRev` of `internal/bytealg` are rolling hashes: each step needs the result of the one before. `same`, which looks at a place where the hashes are equal, was not tried: it runs once for a match, over a type that is a string or a slice.

Of `bytes` and `strings`: `IndexFunc`, `LastIndexFunc`, `ContainsFunc`, `FieldsFunc`, `TrimFunc`, `TrimLeftFunc` and `TrimRightFunc` call a function of the program for every rune, and `Map`, `ToUpperSpecial`, `ToLowerSpecial` and `ToTitleSpecial` call a mapping for every rune, which may change any of them (the `SpecialCase` of Turkish maps ASCII letters to others). Vectors do not shorten the calls. `IndexFunc` with `unicode.IsSpace` over 1024 bytes with no space takes 3181, 4594 and 29159 ns (gcc, clang, native), and a loop that does nothing but call the function for each byte 2215, 2863 and 12395 ns. `Split` on an empty separator makes a part for every rune.
