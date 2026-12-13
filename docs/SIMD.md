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
| `strings.ByteStringReplacerWrite` | 8 | 30.24 | 32.48 | 0.93 | 28.03 | 29.16 | 0.96 | 99.74 | 107.2 | 0.93 |
| `strings.ByteStringReplacerWrite` | 64 | 68.29 | 69.65 | 0.98 | 58.61 | 53.55 | 1.09 | 263.9 | 276.1 | 0.96 |
| `strings.ByteStringReplacerWrite` | 128 | 132.2 | 81.79 | 1.62 | 120.2 | 79.02 | 1.52 | 516.6 | 279.2 | 1.85 |
| `strings.ByteStringReplacerWrite` | 1024 | 1032 | 476.1 | 2.17 | 871.0 | 470.0 | 1.85 | 3972 | 1919 | 2.07 |
| `strings.ByteStringReplacerWrite` | 65536 | 65555 | 28837 | 2.27 | 55273 | 28587 | 1.93 | 253401 | 119460 | 2.12 |
| `strings.GenericReplacerWrite` | 8 | 31.16 | 32.10 | 0.97 | 30.45 | 31.61 | 0.96 | 173.4 | 183.5 | 0.94 |
| `strings.GenericReplacerWrite` | 64 | 107.7 | 54.40 | 1.98 | 108.8 | 54.10 | 2.01 | 486.2 | 241.8 | 2.01 |
| `strings.GenericReplacerWrite` | 1024 | 1487 | 556.1 | 2.67 | 1493 | 520.8 | 2.87 | 6454 | 2239 | 2.88 |
| `strings.GenericReplacerWrite` | 65536 | 93830 | 33432 | 2.81 | 94241 | 31474 | 2.99 | 406703 | 134183 | 3.03 |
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

A function that has its version from a length on runs the ported code for less, after one comparison of the length: from 16 bytes `bytes.IndexAny` and `LastIndexAny`, `Runes`, and `strings.ToUpper`, `ToLower` and `ToTitle`; from 16 places `LastIndex`; from 32 bytes `strings.IndexAny` and `LastIndexAny`, and `EqualFold`; from 64 `Split`, `Fields`, `bytes.ToTitle` and `WriteString` of the `Replacer` of several strings; from 128 `bytes.ToUpper` and `ToLower`, which with clang are 1.3 times as fast at 64 bytes, and `WriteString` of the `Replacer` with single bytes for strings (below).

### Where a row is not 1.5 times as fast

From 64 bytes on, one kind of row: `SplitLong`, data of 64 bytes and more with one separator (0.88 to 1.2). Parts that long are for the ported code, whose `Count` and `IndexByte` have vectors since step 25.2, so no more is to be had; what the version adds is a count and a call, 10 to 15 ns at 1024 bytes and nothing that shows at 65536. With separators every few bytes (`Split`) it is many times as fast.

Both writes of `Replacer` had their loop with vectors in a function of its own, which the route of an error of the writer then named: the loops that call the writer now stand in `WriteString` itself, so that a program has the same routes in every build. So written, the one with single bytes for strings was 1.1 times as fast at 64 bytes with clang (it was 1.8 before), and it begins at 128. Their rows were measured again, the least of 7 runs of 30ms each at a load average of about 2 to 12.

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

## `unicode/utf8` and `unicode/utf16`

The versions of step 25.4, each against the function under its name with the suffix `Generic`, and `ToValidUTF8` of `bytes` and `strings`, which copies at once what `utf8.Valid` accepts. The data of `utf8` is ASCII, Greek words with spaces (`Greek`) and Han characters (`Han`); that of `utf16` is ASCII, or has a pair in every eight words or runes (`Pairs`). The sizes are bytes of the data: half as many words for `Decode`, a quarter as many runes for `Encode`.

Measured on the same machine, the least of 7 runs of 6ms each at a load average of 36 to 41; the rows of `ToValidUTF8` the least of 5 runs at a load average of 3 to 6.

| function | size | gcc: ported, ns | SIMD, ns | times as fast | clang: ported, ns | SIMD, ns | times as fast | native: ported, ns | SIMD, ns | times as fast |
|---|---|---|---|---|---|---|---|---|---|---|
| `unicode/utf8.Valid` | 8 | 12.61 | 30.66 | 0.41 | 11.86 | 12.56 | 0.94 | 120.3 | 127.6 | 0.94 |
| `unicode/utf8.Valid` | 64 | 83.93 | 105.0 | 0.80 | 82.61 | 81.94 | 1.01 | 224.3 | 272.2 | 0.82 |
| `unicode/utf8.Valid` | 128 | 164.6 | 41.07 | 4.01 | 164.3 | 8.334 | 19.71 | 328.9 | 94.15 | 3.49 |
| `unicode/utf8.Valid` | 1024 | 1306 | 50.73 | 25.74 | 1312 | 23.43 | 56.00 | 1806 | 243.5 | 7.42 |
| `unicode/utf8.Valid` | 65536 | 83703 | 772.9 | 108.30 | 84336 | 649.4 | 129.87 | 107985 | 13437 | 8.04 |
| `unicode/utf8.ValidGreek` | 8 | 20.83 | 24.50 | 0.85 | 12.98 | 13.65 | 0.95 | 126.0 | 132.7 | 0.95 |
| `unicode/utf8.ValidGreek` | 64 | 176.4 | 159.0 | 1.11 | 116.6 | 117.0 | 1.00 | 873.2 | 889.1 | 0.98 |
| `unicode/utf8.ValidGreek` | 128 | 376.6 | 71.85 | 5.24 | 264.4 | 27.27 | 9.70 | 1751 | 337.8 | 5.18 |
| `unicode/utf8.ValidGreek` | 1024 | 3115 | 202.9 | 15.35 | 2226 | 88.24 | 25.23 | 13802 | 1374 | 10.05 |
| `unicode/utf8.ValidGreek` | 65536 | 158069 | 6570 | 24.06 | 143783 | 3819 | 37.65 | 883613 | 75169 | 11.76 |
| `unicode/utf8.ValidHan` | 8 | 11.62 | 23.22 | 0.50 | 12.35 | 12.39 | 1.00 | 108.5 | 116.3 | 0.93 |
| `unicode/utf8.ValidHan` | 64 | 57.55 | 60.12 | 0.96 | 51.65 | 52.58 | 0.98 | 770.7 | 720.6 | 1.07 |
| `unicode/utf8.ValidHan` | 128 | 108.8 | 71.46 | 1.52 | 104.9 | 27.40 | 3.83 | 1414 | 337.6 | 4.19 |
| `unicode/utf8.ValidHan` | 1024 | 756.6 | 170.9 | 4.43 | 748.1 | 86.55 | 8.64 | 11047 | 1371 | 8.06 |
| `unicode/utf8.ValidHan` | 65536 | 48682 | 4570 | 10.65 | 47093 | 3713 | 12.68 | 735807 | 75053 | 9.80 |
| `unicode/utf8.ValidString` | 8 | 13.24 | 18.62 | 0.71 | 10.47 | 11.06 | 0.95 | 126.1 | 131.4 | 0.96 |
| `unicode/utf8.ValidString` | 64 | 28.60 | 33.94 | 0.84 | 26.45 | 26.45 | 1.00 | 233.1 | 234.3 | 0.99 |
| `unicode/utf8.ValidString` | 128 | 43.47 | 31.34 | 1.39 | 44.89 | 16.42 | 2.73 | 333.1 | 100.5 | 3.31 |
| `unicode/utf8.ValidString` | 1024 | 285.7 | 43.05 | 6.64 | 303.1 | 29.23 | 10.37 | 1740 | 259.6 | 6.70 |
| `unicode/utf8.ValidString` | 65536 | 17285 | 695.5 | 24.85 | 18913 | 656.6 | 28.80 | 102977 | 13422 | 7.67 |
| `unicode/utf8.RuneCount` | 8 | 6.785 | 8.191 | 0.83 | 6.636 | 7.034 | 0.94 | 23.13 | 25.88 | 0.89 |
| `unicode/utf8.RuneCount` | 64 | 31.71 | 36.25 | 0.87 | 25.04 | 25.43 | 0.98 | 132.2 | 135.3 | 0.98 |
| `unicode/utf8.RuneCount` | 128 | 51.36 | 24.23 | 2.12 | 52.89 | 9.860 | 5.36 | 267.1 | 76.30 | 3.50 |
| `unicode/utf8.RuneCount` | 1024 | 536.9 | 33.96 | 15.81 | 328.2 | 22.63 | 14.50 | 1896 | 233.7 | 8.11 |
| `unicode/utf8.RuneCount` | 65536 | 23736 | 666.8 | 35.60 | 20141 | 649.5 | 31.01 | 123043 | 13440 | 9.15 |
| `unicode/utf8.RuneCountGreek` | 8 | 15.40 | 22.47 | 0.69 | 13.52 | 15.37 | 0.88 | 101.9 | 104.1 | 0.98 |
| `unicode/utf8.RuneCountGreek` | 64 | 83.45 | 88.71 | 0.94 | 73.58 | 80.87 | 0.91 | 602.3 | 606.7 | 0.99 |
| `unicode/utf8.RuneCountGreek` | 128 | 227.9 | 78.41 | 2.91 | 147.8 | 39.13 | 3.78 | 1190 | 373.2 | 3.19 |
| `unicode/utf8.RuneCountGreek` | 1024 | 1127 | 185.7 | 6.07 | 1097 | 102.6 | 10.69 | 9190 | 1371 | 6.70 |
| `unicode/utf8.RuneCountGreek` | 65536 | 72895 | 6720 | 10.85 | 72276 | 4091 | 17.67 | 589992 | 74847 | 7.88 |
| `unicode/utf8.RuneCountHan` | 8 | 13.30 | 14.90 | 0.89 | 11.78 | 13.31 | 0.89 | 93.38 | 93.93 | 0.99 |
| `unicode/utf8.RuneCountHan` | 64 | 75.05 | 85.69 | 0.88 | 75.31 | 77.54 | 0.97 | 649.3 | 648.3 | 1.00 |
| `unicode/utf8.RuneCountHan` | 128 | 155.6 | 76.30 | 2.04 | 155.5 | 39.17 | 3.97 | 1252 | 374.9 | 3.34 |
| `unicode/utf8.RuneCountHan` | 1024 | 1127 | 204.5 | 5.51 | 1169 | 101.5 | 11.52 | 9752 | 1362 | 7.16 |
| `unicode/utf8.RuneCountHan` | 65536 | 71652 | 5545 | 12.92 | 76750 | 4087 | 18.78 | 628878 | 74834 | 8.40 |
| `unicode/utf8.RuneCountInString` | 8 | 13.93 | 14.25 | 0.98 | 14.08 | 20.15 | 0.70 | 104.0 | 105.7 | 0.98 |
| `unicode/utf8.RuneCountInString` | 64 | 75.83 | 76.43 | 0.99 | 81.22 | 74.11 | 1.10 | 604.2 | 609.4 | 0.99 |
| `unicode/utf8.RuneCountInString` | 128 | 152.9 | 88.01 | 1.74 | 164.2 | 44.37 | 3.70 | 1182 | 413.2 | 2.86 |
| `unicode/utf8.RuneCountInString` | 1024 | 1090 | 242.8 | 4.49 | 1477 | 124.9 | 11.83 | 9184 | 1389 | 6.61 |
| `unicode/utf8.RuneCountInString` | 65536 | 71776 | 5413 | 13.26 | 79811 | 4093 | 19.50 | 589714 | 74972 | 7.87 |
| `unicode/utf16.Decode` | 8 | 45.65 | 43.36 | 1.05 | 27.22 | 33.54 | 0.81 | 149.5 | 155.1 | 0.96 |
| `unicode/utf16.Decode` | 64 | 90.14 | 87.28 | 1.03 | 89.15 | 94.56 | 0.94 | 497.7 | 471.9 | 1.05 |
| `unicode/utf16.Decode` | 128 | 129.5 | 78.25 | 1.65 | 142.2 | 59.24 | 2.40 | 826.1 | 213.9 | 3.86 |
| `unicode/utf16.Decode` | 1024 | 710.0 | 191.3 | 3.71 | 947.7 | 157.2 | 6.03 | 5755 | 659.6 | 8.72 |
| `unicode/utf16.Decode` | 65536 | 42090 | 7765 | 5.42 | 54579 | 6923 | 7.88 | 437286 | 103068 | 4.24 |
| `unicode/utf16.DecodePairs` | 8 | 45.78 | 43.26 | 1.06 | 27.10 | 30.90 | 0.88 | 152.0 | 155.0 | 0.98 |
| `unicode/utf16.DecodePairs` | 64 | 76.35 | 73.48 | 1.04 | 76.72 | 79.47 | 0.97 | 512.6 | 521.8 | 0.98 |
| `unicode/utf16.DecodePairs` | 128 | 129.8 | 144.5 | 0.90 | 147.9 | 157.2 | 0.94 | 925.5 | 958.2 | 0.97 |
| `unicode/utf16.DecodePairs` | 1024 | 728.9 | 739.6 | 0.99 | 974.3 | 978.3 | 1.00 | 6545 | 6631 | 0.99 |
| `unicode/utf16.DecodePairs` | 65536 | 43201 | 44532 | 0.97 | 59371 | 59392 | 1.00 | 478991 | 478067 | 1.00 |
| `unicode/utf16.Encode` | 8 | 37.92 | 35.91 | 1.06 | 17.53 | 22.37 | 0.78 | 134.1 | 140.0 | 0.96 |
| `unicode/utf16.Encode` | 64 | 56.89 | 52.40 | 1.09 | 34.78 | 38.61 | 0.90 | 294.9 | 350.8 | 0.84 |
| `unicode/utf16.Encode` | 128 | 81.25 | 72.96 | 1.11 | 54.69 | 57.97 | 0.94 | 452.2 | 481.8 | 0.94 |
| `unicode/utf16.Encode` | 1024 | 470.4 | 212.5 | 2.21 | 329.8 | 94.39 | 3.49 | 2657 | 744.3 | 3.57 |
| `unicode/utf16.Encode` | 65536 | 24154 | 9884 | 2.44 | 19853 | 3677 | 5.40 | 161102 | 36521 | 4.41 |
| `unicode/utf16.EncodePairs` | 8 | 37.87 | 36.89 | 1.03 | 18.46 | 22.32 | 0.83 | 134.4 | 147.0 | 0.91 |
| `unicode/utf16.EncodePairs` | 64 | 54.15 | 51.50 | 1.05 | 36.48 | 40.27 | 0.91 | 328.4 | 333.4 | 0.99 |
| `unicode/utf16.EncodePairs` | 128 | 77.70 | 74.55 | 1.04 | 58.07 | 65.51 | 0.89 | 529.4 | 535.6 | 0.99 |
| `unicode/utf16.EncodePairs` | 1024 | 439.4 | 450.9 | 0.97 | 363.7 | 376.6 | 0.97 | 3430 | 3360 | 1.02 |
| `unicode/utf16.EncodePairs` | 65536 | 25360 | 24440 | 1.04 | 21957 | 21916 | 1.00 | 293153 | 231333 | 1.27 |
| `bytes.ToValidUTF8` | 8 | 56.73 | 48.69 | 1.17 | 38.43 | 46.58 | 0.83 | 175.8 | 180.5 | 0.97 |
| `bytes.ToValidUTF8` | 64 | 211.7 | 39.00 | 5.43 | 113.7 | 44.19 | 2.57 | 389.1 | 182.0 | 2.14 |
| `bytes.ToValidUTF8` | 128 | 387.8 | 44.42 | 8.73 | 200.0 | 49.12 | 4.07 | 629.6 | 193.9 | 3.25 |
| `bytes.ToValidUTF8` | 1024 | 2877 | 81.99 | 35.09 | 1411 | 102.9 | 13.71 | 4024 | 377.6 | 10.66 |
| `bytes.ToValidUTF8` | 65536 | 182060 | 3571 | 50.98 | 90474 | 4776 | 18.94 | 289849 | 53534 | 5.41 |
| `bytes.ToValidUTF8Greek` | 8 | 75.74 | 69.66 | 1.09 | 45.26 | 58.11 | 0.78 | 202.7 | 211.5 | 0.96 |
| `bytes.ToValidUTF8Greek` | 64 | 373.9 | 370.0 | 1.01 | 191.6 | 215.6 | 0.89 | 633.7 | 691.2 | 0.92 |
| `bytes.ToValidUTF8Greek` | 128 | 715.4 | 693.4 | 1.03 | 358.7 | 389.2 | 0.92 | 1126 | 1189 | 0.95 |
| `bytes.ToValidUTF8Greek` | 1024 | 5482 | 211.9 | 25.87 | 2696 | 151.3 | 17.82 | 8013 | 1573 | 5.09 |
| `bytes.ToValidUTF8Greek` | 65536 | 349123 | 6577 | 53.08 | 171543 | 5739 | 29.89 | 545880 | 120262 | 4.54 |
| `strings.ToValidUTF8` | 8 | 33.98 | 35.09 | 0.97 | 24.62 | 26.14 | 0.94 | 226.7 | 235.6 | 0.96 |
| `strings.ToValidUTF8` | 64 | 60.43 | 66.58 | 0.91 | 65.50 | 67.03 | 0.98 | 391.5 | 388.9 | 1.01 |
| `strings.ToValidUTF8` | 128 | 80.63 | 41.53 | 1.94 | 106.4 | 38.92 | 2.73 | 596.0 | 203.6 | 2.93 |
| `strings.ToValidUTF8` | 1024 | 369.1 | 81.27 | 4.54 | 663.9 | 93.86 | 7.07 | 3225 | 391.1 | 8.25 |
| `strings.ToValidUTF8` | 65536 | 22082 | 3842 | 5.75 | 42415 | 4788 | 8.86 | 235829 | 53642 | 4.40 |
| `strings.ToValidUTF8Greek` | 8 | 36.68 | 37.50 | 0.98 | 27.98 | 30.01 | 0.93 | 241.9 | 247.1 | 0.98 |
| `strings.ToValidUTF8Greek` | 64 | 69.78 | 75.18 | 0.93 | 70.64 | 72.26 | 0.98 | 519.3 | 517.5 | 1.00 |
| `strings.ToValidUTF8Greek` | 128 | 117.5 | 142.4 | 0.83 | 127.0 | 141.8 | 0.90 | 832.3 | 877.2 | 0.95 |
| `strings.ToValidUTF8Greek` | 1024 | 680.6 | 210.9 | 3.23 | 841.5 | 141.2 | 5.96 | 5026 | 1571 | 3.20 |
| `strings.ToValidUTF8Greek` | 65536 | 42228 | 6583 | 6.41 | 54799 | 5791 | 9.46 | 350141 | 120226 | 2.91 |

`Valid`, `ValidString`, `RuneCount` and `RuneCountInString` begin at 128 bytes. Data that is not ASCII is checked with vectors when 128 bytes or more are left behind the ASCII at its start, and with 32 bytes in a vector from 256. `Decode` begins at 64 words (128 bytes), `Encode` at 128 runes (512 bytes), `bytes.ToValidUTF8` at 64 bytes and that of `strings` at 128.

### Where a row is not 1.5 times as fast

From 128 bytes on, one row of a version that takes vectors: `ValidString` of 128 bytes through gcc, 1.39 in this run, and 2.15 at a load average of 3.

Where a version has not begun, or leaves the data to the ported code, both columns run the same code: `utf8` below 128 bytes, `Decode` below 128 bytes, `Encode` below 512, `strings.ToValidUTF8` below 128 and `bytes.ToValidUTF8` below 64, and `DecodePairs` and `EncodePairs`, whose first block has a pair. Those rows differ by the comparisons before the ported code and by one more call. Through gcc that call costs `utf8.Valid` and `ValidString` 8 to 14 ns at a load average of 3, and up to 22 at 38: the body that gcc put into the caller is now behind the function with Go's name (`docs/QUESTIONS.md`). clang and the native backend show little of it.

### With AVX2

How many times as fast 32 bytes in a vector are as 16, gcc, clang and native, at a load average of 30 to 47:

| loop | 64 bytes | 1024 | 65536 |
|---|---|---|---|
| the look for ASCII (128 bytes in the first column) | 1.17, 0.88, 1.55 | 1.50, 1.14, 1.80 | 1.50, 1.31, 1.87 |
| `Valid`, Greek and Han | 0.40, 0.61, 1.05 | 1.06, 1.52, 1.20 | 1.69, 1.80, 1.22 |
| `RuneCount`, Greek | 0.44, 0.88, 1.05 | 1.16, 1.51, 1.24 | 1.93, 1.83, 1.29 |
| `Encode` | 0.96, 0.95, 1.65 | 1.20, 1.74, 1.88 | 1.27, 2.02, 1.87 |
| `Decode` | 1.47, 1.03, 1.33 | 3.37, 1.59, 1.83 | 3.87, 1.84, 1.90 |

That is why 32 bytes are taken only for long data: the check of UTF-8 from 256 bytes, the look for ASCII from 1024. `Encode` and `Decode` take them from where they begin.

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

**Versions of step 25.4**, the least of 3 to 7 runs. ns, ported and vectors.

| what was tried | bytes of data | gcc | clang | native |
|---|---|---|---|---|
| `utf8.Valid` from 64 bytes, ASCII (kept from 128) | 64 | 83, 24 | 82, 6 | 226, 59 |
| the same, Greek | 64 | 126, 154 | 116, 132 | 871, 921 |
| the same, Han | 64 | 59, 85 | 51, 65 | 724, 758 |
| three lookups for short data that is not ASCII, `ValidGreek` | 16 | 19, 65 | 19, 36 | 225, 152 |
| the same | 32 | 53, 66 | 50, 38 | 444, 206 |
| `utf16.Encode` from 16 runes, ASCII | 64 | 52, 70 | 35, 40 | 285, 217 |
| `utf16.Decode` with vectors in every block of 8 that has no surrogate, a pair in every 8 words | 65536 | 43363, 69895 | 60803, 43113 | 481347, 352538 |
| `utf16.Encode` the same, a pair in every 8 runes | 1024 | 431, 497 | 362, 576 | 3296, 3726 |
| `utf16.Encode` narrowing with `Narrow` of `simd` | 1024 | 413, 1062 | 330, 118 | 2643, 1413 |

The pairs rows are why `Encode` and `Decode` take vectors for the run at the start only. `Narrow` to 16 bytes puts two vectors together in memory through gcc, and the runes are narrowed by moving their lower halves within a vector. Of 64 bytes of ASCII, `utf8` is 3 to 13 times as fast with vectors; they begin at 128 because whether data is ASCII is not known before it is looked at.

## Without a version

`IndexRabinKarp`, `LastIndexRabinKarp`, `hashStr` and `hashStrRev` of `internal/bytealg` are rolling hashes: each step needs the result of the one before. `same`, which looks at a place where the hashes are equal, was not tried: it runs once for a match, over a type that is a string or a slice.

Of `bytes` and `strings`: `IndexFunc`, `LastIndexFunc`, `ContainsFunc`, `FieldsFunc`, `TrimFunc`, `TrimLeftFunc` and `TrimRightFunc` call a function of the program for every rune, and `Map`, `ToUpperSpecial`, `ToLowerSpecial` and `ToTitleSpecial` call a mapping for every rune, which may change any of them (the `SpecialCase` of Turkish maps ASCII letters to others). Vectors do not shorten the calls. `IndexFunc` with `unicode.IsSpace` over 1024 bytes with no space takes 3181, 4594 and 29159 ns (gcc, clang, native), and a loop that does nothing but call the function for each byte 2215, 2863 and 12395 ns. `Split` on an empty separator makes a part for every rune.

## Finding what must be escaped (step 25.5)

`strconv`, `encoding/json`, `internal/jsonwire`, `html` and `net/url` look for the first byte of a text that they cannot take as it is. The searches are in `internal/bytescan`, whose `PORT.md` has the set of bytes of each: 16 bytes are compared at once, and 32 with AVX2 once a run has gone on for 32. A function that uses them handles single bytes itself and asks for a run only after 16 plain bytes, or when the text begins with them, so that a text full of escapes costs one comparison more for a byte and no call.

Measured on: AMD Ryzen 9 6900HX with Radeon Graphics, sixteen processors shared with test suites and other work. Each number is the least of 8 runs of 3ms each, of programs built once for each compiler and run one after the other. The load average of the last minute was between 2.5 and 3.3 at the starts of the packages; that of the last fifteen was 16 to 18.

A case is the number of bytes of the text. A case of `often-N` has a byte that ends a run in every few.

| function | size | gcc: ported, ns | SIMD, ns | times as fast | clang: ported, ns | SIMD, ns | times as fast | native: ported, ns | SIMD, ns | times as fast |
|---|---|---|---|---|---|---|---|---|---|---|
| `strconv.AppendQuote` | 8 | 288.1 | 54.83 | 5.25 | 210.6 | 23.39 | 9.00 | 427 | 116.1 | 3.68 |
| `strconv.AppendQuote` | 64 | 2014 | 61.84 | 32.57 | 1488 | 36.25 | 41.05 | 3107 | 138.4 | 22.45 |
| `strconv.AppendQuote` | 1024 | 3.157e+04 | 114.7 | 275.24 | 2.334e+04 | 84.83 | 275.14 | 4.888e+04 | 393.7 | 124.16 |
| `strconv.AppendQuote` | 65536 | 2.025e+06 | 3161 | 640.62 | 1.501e+06 | 3126 | 480.17 | 3.198e+06 | 3.636e+04 | 87.95 |
| `strconv.AppendQuote` | often-64 | 1984 | 555.2 | 3.57 | 1449 | 592.1 | 2.45 | 3280 | 1515 | 2.17 |
| `strconv.AppendQuote` | often-1024 | 3.102e+04 | 7989 | 3.88 | 2.266e+04 | 9090 | 2.49 | 5.189e+04 | 2.269e+04 | 2.29 |
| `strconv.CanBackquote` | 8 | 28.26 | 11.37 | 2.49 | 17.81 | 13.21 | 1.35 | 154.1 | 76.32 | 2.02 |
| `strconv.CanBackquote` | 64 | 206.1 | 23.47 | 8.78 | 126.5 | 19.56 | 6.47 | 1134 | 102.9 | 11.02 |
| `strconv.CanBackquote` | 1024 | 3154 | 59.69 | 52.84 | 1895 | 53.85 | 35.19 | 1.773e+04 | 320.1 | 55.39 |
| `strconv.CanBackquote` | 65536 | 2.013e+05 | 1935 | 104.03 | 1.208e+05 | 1929 | 62.62 | 1.132e+06 | 1.378e+04 | 82.15 |
| `strconv.Unquote` | 8 | 52.57 | 56.86 | 0.92 | 53.95 | 55.92 | 0.96 | 383.7 | 402.3 | 0.95 |
| `strconv.Unquote` | 64 | 362.6 | 172.7 | 2.10 | 419.4 | 177.8 | 2.36 | 2224 | 1063 | 2.09 |
| `strconv.Unquote` | 1024 | 5131 | 256.2 | 20.03 | 6058 | 260.5 | 23.26 | 3.16e+04 | 1537 | 20.56 |
| `strconv.Unquote` | 65536 | 3.274e+05 | 4977 | 65.78 | 3.846e+05 | 4972 | 77.35 | 2.051e+06 | 7.209e+04 | 28.45 |
| `strconv.Unquote` | often-64 | 285.7 | 323.9 | 0.88 | 341.3 | 370.6 | 0.92 | 1864 | 2225 | 0.84 |
| `strconv.Unquote` | often-1024 | 3749 | 4274 | 0.88 | 4727 | 5198 | 0.91 | 2.552e+04 | 3.129e+04 | 0.82 |
| `html.EscapeString` | 8 | 41.17 | 42.46 | 0.97 | 22.77 | 25.59 | 0.89 | 264.4 | 292.9 | 0.90 |
| `html.EscapeString` | 64 | 164.6 | 36.09 | 4.56 | 43.24 | 41.34 | 1.05 | 970.8 | 282.2 | 3.44 |
| `html.EscapeString` | 1024 | 2320 | 93.98 | 24.69 | 447.5 | 88.28 | 5.07 | 1.302e+04 | 541.3 | 24.05 |
| `html.EscapeString` | 65536 | 1.482e+05 | 3876 | 38.24 | 2.839e+04 | 3846 | 7.38 | 8.674e+05 | 5.859e+04 | 14.80 |
| `html.EscapeString` | often-64 | 403 | 473.4 | 0.85 | 132.5 | 159.6 | 0.83 | 2157 | 2171 | 0.99 |
| `html.EscapeString` | often-1024 | 6153 | 7199 | 0.85 | 1797 | 2280 | 0.79 | 3.205e+04 | 3.22e+04 | 1.00 |
| `net/url.Escape` | 8 | 10.14 | 11.38 | 0.89 | 8.295 | 9.223 | 0.90 | 86.44 | 93.69 | 0.92 |
| `net/url.Escape` | 64 | 50.08 | 29.73 | 1.68 | 26.41 | 23.72 | 1.11 | 447.6 | 122.4 | 3.66 |
| `net/url.Escape` | 1024 | 639.5 | 98.41 | 6.50 | 326.2 | 68.87 | 4.74 | 6496 | 367.2 | 17.69 |
| `net/url.Escape` | 65536 | 4.023e+04 | 4081 | 9.86 | 2.019e+04 | 2560 | 7.89 | 4.158e+05 | 1.628e+04 | 25.54 |
| `net/url.Escape` | often-64 | 136.4 | 154.8 | 0.88 | 116.7 | 125.9 | 0.93 | 1313 | 1398 | 0.94 |
| `net/url.Escape` | often-1024 | 1825 | 1842 | 0.99 | 1500 | 1514 | 0.99 | 1.832e+04 | 1.84e+04 | 1.00 |
| `net/url.Unescape` | 8 | 16 | 21.63 | 0.74 | 14.76 | 15.38 | 0.96 | 80.97 | 94.74 | 0.85 |
| `net/url.Unescape` | 64 | 73.72 | 40.31 | 1.83 | 72.89 | 22.03 | 3.31 | 364.8 | 128.2 | 2.85 |
| `net/url.Unescape` | 1024 | 958.1 | 72.12 | 13.28 | 957.1 | 53.05 | 18.04 | 5108 | 291.3 | 17.54 |
| `net/url.Unescape` | 65536 | 6.039e+04 | 1748 | 34.55 | 6.041e+04 | 1620 | 37.29 | 3.247e+05 | 9811 | 33.10 |
| `net/url.Unescape` | often-64 | 124.7 | 153.7 | 0.81 | 132.8 | 160 | 0.83 | 934.4 | 867.8 | 1.08 |
| `net/url.Unescape` | often-1024 | 794.2 | 793 | 1.00 | 734.7 | 868.9 | 0.85 | 6407 | 4586 | 1.40 |
| `net/url.ValidEncoded` | 8 | 13.83 | 14.27 | 0.97 | 12.91 | 10.46 | 1.23 | 128.8 | 134 | 0.96 |
| `net/url.ValidEncoded` | 64 | 86.23 | 28.49 | 3.03 | 85.35 | 22.93 | 3.72 | 844.8 | 128.9 | 6.55 |
| `net/url.ValidEncoded` | 1024 | 1320 | 96.68 | 13.65 | 1319 | 67.54 | 19.53 | 1.316e+04 | 370.1 | 35.56 |
| `net/url.ValidEncoded` | 65536 | 8.395e+04 | 4102 | 20.47 | 8.392e+04 | 2561 | 32.77 | 8.416e+05 | 1.632e+04 | 51.57 |
| `net/url.ValidEncoded` | often-64 | 80.99 | 90.05 | 0.90 | 79.15 | 73.39 | 1.08 | 774.3 | 839.9 | 0.92 |
| `net/url.ValidEncoded` | often-1024 | 1143 | 1151 | 0.99 | 1140 | 919.6 | 1.24 | 1.202e+04 | 1.193e+04 | 1.01 |
| `net/url.ValidUserinfo` | 8 | 10.77 | 10.56 | 1.02 | 12.3 | 12.31 | 1.00 | 73 | 78.33 | 0.93 |
| `net/url.ValidUserinfo` | 64 | 52.43 | 29.37 | 1.79 | 66.67 | 23.95 | 2.78 | 443.7 | 129.7 | 3.42 |
| `net/url.ValidUserinfo` | 1024 | 804 | 97.71 | 8.23 | 979.9 | 69.16 | 14.17 | 6860 | 371.7 | 18.46 |
| `net/url.ValidUserinfo` | 65536 | 4.961e+04 | 4087 | 12.14 | 6.213e+04 | 2565 | 24.22 | 4.39e+05 | 1.629e+04 | 26.95 |
| `net/url.ValidUserinfo` | often-64 | 66.61 | 78.23 | 0.85 | 70.77 | 83.21 | 0.85 | 525.2 | 607.1 | 0.87 |
| `net/url.ValidUserinfo` | often-1024 | 894.2 | 912.1 | 0.98 | 1050 | 1063 | 0.99 | 8047 | 8145 | 0.99 |
| `net/url.StringContainsCTLByte` | 8 | 7.075 | 7.478 | 0.95 | 4.927 | 8.29 | 0.59 | 44.64 | 48.48 | 0.92 |
| `net/url.StringContainsCTLByte` | 64 | 39.31 | 21.38 | 1.84 | 30.7 | 17.22 | 1.78 | 240.3 | 89.45 | 2.69 |
| `net/url.StringContainsCTLByte` | 1024 | 481.5 | 55.22 | 8.72 | 479.9 | 49.28 | 9.74 | 3485 | 244.7 | 14.24 |
| `net/url.StringContainsCTLByte` | 65536 | 3.023e+04 | 1928 | 15.68 | 3.019e+04 | 1612 | 18.73 | 2.227e+05 | 9752 | 22.84 |
| `net/url.StringContainsCTLByte` | often-64 | 39.32 | 21.36 | 1.84 | 30.71 | 17.3 | 1.78 | 239.9 | 89.25 | 2.69 |
| `net/url.StringContainsCTLByte` | often-1024 | 481.4 | 55.16 | 8.73 | 480.1 | 49.28 | 9.74 | 3500 | 245.8 | 14.24 |
| `internal/jsonwire.AppendEscaped` | 8 | 50.3 | 37.79 | 1.33 | 21.23 | 21.51 | 0.99 | 133.7 | 138.4 | 0.97 |
| `internal/jsonwire.AppendEscaped` | 64 | 171.5 | 55 | 3.12 | 72.21 | 37.51 | 1.93 | 819.5 | 126.1 | 6.50 |
| `internal/jsonwire.AppendEscaped` | 1024 | 2250 | 116.5 | 19.31 | 1042 | 84.88 | 12.28 | 1.257e+04 | 371.1 | 33.87 |
| `internal/jsonwire.AppendEscaped` | 65536 | 1.422e+05 | 3775 | 37.67 | 6.55e+04 | 3130 | 20.93 | 8.137e+05 | 1.6e+04 | 50.86 |
| `internal/jsonwire.AppendEscaped` | often-64 | 214.8 | 251 | 0.86 | 158.6 | 191.7 | 0.83 | 1101 | 1169 | 0.94 |
| `internal/jsonwire.AppendEscaped` | often-1024 | 3087 | 3504 | 0.88 | 2502 | 2821 | 0.89 | 1.708e+04 | 1.756e+04 | 0.97 |
| `internal/jsonwire.AppendPlain` | 8 | 52.83 | 52.97 | 1.00 | 23.96 | 24.32 | 0.99 | 86.5 | 93.23 | 0.93 |
| `internal/jsonwire.AppendPlain` | 64 | 190.8 | 54.56 | 3.50 | 77.49 | 36.9 | 2.10 | 390.9 | 125.5 | 3.11 |
| `internal/jsonwire.AppendPlain` | 1024 | 2565 | 105.2 | 24.38 | 976.9 | 84.62 | 11.54 | 5544 | 332.6 | 16.67 |
| `internal/jsonwire.AppendPlain` | 65536 | 1.624e+05 | 3145 | 51.64 | 6.16e+04 | 3125 | 19.71 | 3.592e+05 | 1.352e+04 | 26.57 |
| `internal/jsonwire.AppendPlain` | often-64 | 241.2 | 256 | 0.94 | 159.4 | 194.1 | 0.82 | 634.5 | 743.8 | 0.85 |
| `internal/jsonwire.AppendPlain` | often-1024 | 3384 | 3429 | 0.99 | 2369 | 2776 | 0.85 | 9527 | 9879 | 0.96 |
| `internal/jsonwire.Unquote` | 8 | 20.32 | 21.12 | 0.96 | 13.85 | 15.38 | 0.90 | 60.17 | 65.34 | 0.92 |
| `internal/jsonwire.Unquote` | 64 | 105.3 | 57.87 | 1.82 | 99.89 | 46.47 | 2.15 | 328.5 | 200.9 | 1.64 |
| `internal/jsonwire.Unquote` | 1024 | 1581 | 107.8 | 14.67 | 1581 | 96.16 | 16.44 | 4780 | 424.5 | 11.26 |
| `internal/jsonwire.Unquote` | 65536 | 1.008e+05 | 3152 | 31.98 | 1.007e+05 | 3131 | 32.16 | 3.092e+05 | 1.374e+04 | 22.50 |
| `internal/jsonwire.Unquote` | often-64 | 87.53 | 95.05 | 0.92 | 81.4 | 93.86 | 0.87 | 330 | 361.1 | 0.91 |
| `internal/jsonwire.Unquote` | often-1024 | 1348 | 1315 | 1.03 | 1267 | 1481 | 0.86 | 4792 | 5311 | 0.90 |
| `encoding/json.ScanWhile` | 8 | 36.34 | 43.06 | 0.84 | 36.89 | 33.35 | 1.11 | 260.3 | 186.9 | 1.39 |
| `encoding/json.ScanWhile` | 64 | 163.8 | 45.66 | 3.59 | 182.2 | 34.69 | 5.25 | 1277 | 208.8 | 6.12 |
| `encoding/json.ScanWhile` | 1024 | 2227 | 81.57 | 27.30 | 2541 | 73.05 | 34.78 | 1.843e+04 | 410.8 | 44.86 |
| `encoding/json.ScanWhile` | 65536 | 1.409e+05 | 1968 | 71.60 | 1.611e+05 | 1961 | 82.15 | 1.17e+06 | 1.288e+04 | 90.84 |
| `encoding/json.ScanWhileIndented` | - | 4578 | 3995 | 1.15 | 5063 | 4017 | 1.26 | 2.166e+04 | 1.886e+04 | 1.15 |
| `encoding/json.Peek` | 8 | 11.98 | 16.31 | 0.73 | 10.76 | 13.83 | 0.78 | 101.1 | 111.5 | 0.91 |
| `encoding/json.Peek` | 64 | 62.71 | 31.74 | 1.98 | 70.33 | 27.79 | 2.53 | 665.3 | 210.5 | 3.16 |
| `encoding/json.Peek` | 1024 | 800.3 | 72.74 | 11.00 | 955.4 | 63.82 | 14.97 | 1.019e+04 | 413.5 | 24.64 |
| `encoding/json.Peek` | 65536 | 5.035e+04 | 1953 | 25.78 | 6.039e+04 | 1942 | 31.10 | 6.54e+05 | 1.291e+04 | 50.66 |
| `encoding/json.NonSpace` | 8 | 16.32 | 15.98 | 1.02 | 7.069 | 9.221 | 0.77 | 87.3 | 91.36 | 0.96 |
| `encoding/json.NonSpace` | 64 | 70.93 | 24.33 | 2.92 | 50.4 | 9.536 | 5.29 | 593 | 78.78 | 7.53 |
| `encoding/json.NonSpace` | 1024 | 956.3 | 59.18 | 16.16 | 640.4 | 46.66 | 13.72 | 9213 | 280.6 | 32.83 |
| `encoding/json.NonSpace` | 65536 | 6.039e+04 | 1936 | 31.19 | 4.026e+04 | 1922 | 20.95 | 5.867e+05 | 1.285e+04 | 45.66 |
| `encoding/json.StringEnd` | 8 | 13.26 | 16.67 | 0.80 | 6.149 | 7.378 | 0.83 | 26.71 | 27.22 | 0.98 |
| `encoding/json.StringEnd` | 64 | 55 | 37.32 | 1.47 | 41.5 | 20.6 | 2.01 | 200.3 | 104.7 | 1.91 |
| `encoding/json.StringEnd` | 1024 | 644.6 | 70.78 | 9.11 | 640.4 | 52.05 | 12.30 | 2948 | 258.9 | 11.39 |
| `encoding/json.StringEnd` | 65536 | 4.031e+04 | 1750 | 23.03 | 4.026e+04 | 1317 | 30.57 | 1.881e+05 | 9769 | 19.25 |
| `encoding/json.DecodeUnquote` | 8 | 26.55 | 27.83 | 0.95 | 14.32 | 14.78 | 0.97 | 69.34 | 71.38 | 0.97 |
| `encoding/json.DecodeUnquote` | 64 | 85.41 | 43.42 | 1.97 | 78.06 | 29.51 | 2.65 | 305.6 | 113.5 | 2.69 |
| `encoding/json.DecodeUnquote` | 1024 | 969.8 | 77.56 | 12.50 | 961.5 | 62.59 | 15.36 | 4296 | 307.7 | 13.96 |
| `encoding/json.DecodeUnquote` | 65536 | 6.046e+04 | 1951 | 30.99 | 6.039e+04 | 1934 | 31.23 | 2.759e+05 | 1.21e+04 | 22.80 |
| `encoding/json.AppendHTMLEscape` | 8 | 17.86 | 22.18 | 0.81 | 12.97 | 14.75 | 0.88 | 84.12 | 66.18 | 1.27 |
| `encoding/json.AppendHTMLEscape` | 64 | 63.67 | 39.64 | 1.61 | 60.6 | 23.89 | 2.54 | 498.4 | 94.11 | 5.30 |
| `encoding/json.AppendHTMLEscape` | 1024 | 665.2 | 87.33 | 7.62 | 803.1 | 71.17 | 11.28 | 7493 | 310.7 | 24.12 |
| `encoding/json.AppendHTMLEscape` | 65536 | 4.157e+04 | 3297 | 12.61 | 5.172e+04 | 3277 | 15.78 | 4.809e+05 | 1.328e+04 | 36.21 |
| `encoding/json.AppendHTMLEscape` | often-64 | 164.2 | 201.2 | 0.82 | 139 | 165.7 | 0.84 | 886.2 | 795.9 | 1.11 |
| `encoding/json.AppendHTMLEscape` | often-1024 | 2526 | 2709 | 0.93 | 2054 | 2319 | 0.89 | 1.39e+04 | 1.162e+04 | 1.20 |
| `encoding/json.EqualFold` | 8 | 18.73 | 19.96 | 0.94 | 15.66 | 17.5 | 0.89 | 133.2 | 138.3 | 0.96 |
| `encoding/json.EqualFold` | 64 | 134.3 | 15.67 | 8.57 | 102.9 | 13.52 | 7.61 | 828 | 114.6 | 7.23 |
| `encoding/json.EqualFold` | 1024 | 2002 | 144.7 | 13.84 | 1479 | 129.8 | 11.39 | 1.256e+04 | 805.8 | 15.59 |
| `encoding/json.EqualFold` | 65536 | 1.275e+05 | 8827 | 14.44 | 9.393e+04 | 7566 | 12.41 | 8.147e+05 | 4.668e+04 | 17.45 |
| `internal/bytescan.QuotedRun` | 8 | 15.15 | 18.19 | 0.83 | 6.465 | 7.549 | 0.86 | 55.8 | 54.79 | 1.02 |
| `internal/bytescan.QuotedRun` | 64 | 66.07 | 23.57 | 2.80 | 40.88 | 9.834 | 4.16 | 369.7 | 74.28 | 4.98 |
| `internal/bytescan.QuotedRun` | 1024 | 950.6 | 57.6 | 16.50 | 641.3 | 46.52 | 13.79 | 5672 | 280.5 | 20.22 |
| `internal/bytescan.QuotedRun` | 65536 | 6.037e+04 | 1931 | 31.26 | 4.027e+04 | 1918 | 21.00 | 3.635e+05 | 1.272e+04 | 28.58 |
| `internal/bytescan.BackquoteRun` | 8 | 14.77 | 15.06 | 0.98 | 9.524 | 10.42 | 0.91 | 48.53 | 49.29 | 0.98 |
| `internal/bytescan.BackquoteRun` | 64 | 55.94 | 20.73 | 2.70 | 60.87 | 10.45 | 5.82 | 326.5 | 68.95 | 4.74 |
| `internal/bytescan.BackquoteRun` | 1024 | 646 | 55.23 | 11.70 | 798.7 | 51.04 | 15.65 | 4992 | 271.5 | 18.39 |
| `internal/bytescan.BackquoteRun` | 65536 | 4.03e+04 | 1927 | 20.91 | 5.032e+04 | 2544 | 19.78 | 3.203e+05 | 1.276e+04 | 25.10 |
| `internal/bytescan.JSONRun` | 8 | 15.22 | 14.83 | 1.03 | 7.378 | 7.077 | 1.04 | 50.88 | 50.85 | 1.00 |
| `internal/bytescan.JSONRun` | 64 | 55.9 | 19.83 | 2.82 | 42.71 | 9.22 | 4.63 | 344.6 | 65.56 | 5.26 |
| `internal/bytescan.JSONRun` | 1024 | 645.5 | 52.89 | 12.20 | 640 | 45.33 | 14.12 | 5253 | 255.9 | 20.53 |
| `internal/bytescan.JSONRun` | 65536 | 4.027e+04 | 1923 | 20.94 | 4.028e+04 | 1916 | 21.02 | 3.382e+05 | 1.204e+04 | 28.09 |
| `internal/bytescan.JSONHTMLRun` | 8 | 14.4 | 14.28 | 1.01 | 6.454 | 7.071 | 0.91 | 74.54 | 75.85 | 0.98 |
| `internal/bytescan.JSONHTMLRun` | 64 | 67.61 | 21.41 | 3.16 | 46.74 | 10.46 | 4.47 | 536 | 76.28 | 7.03 |
| `internal/bytescan.JSONHTMLRun` | 1024 | 951.8 | 65.54 | 14.52 | 604.7 | 49.3 | 12.27 | 8374 | 299.5 | 27.96 |
| `internal/bytescan.JSONHTMLRun` | 65536 | 6.041e+04 | 2558 | 23.62 | 3.763e+04 | 1923 | 19.57 | 5.36e+05 | 1.436e+04 | 37.33 |
| `internal/bytescan.HTMLRun` | 8 | 14.23 | 12.96 | 1.10 | 8.297 | 6.556 | 1.27 | 59.93 | 60.83 | 0.99 |
| `internal/bytescan.HTMLRun` | 64 | 50.09 | 19.73 | 2.54 | 48.26 | 10.45 | 4.62 | 415.8 | 69.95 | 5.94 |
| `internal/bytescan.HTMLRun` | 1024 | 639.7 | 53.89 | 11.87 | 637.7 | 47.12 | 13.53 | 6430 | 278.2 | 23.11 |
| `internal/bytescan.HTMLRun` | 65536 | 4.03e+04 | 1926 | 20.92 | 4.025e+04 | 1920 | 20.96 | 4.118e+05 | 1.276e+04 | 32.27 |
| `internal/bytescan.MarkRun` | 8 | 15.23 | 15.08 | 1.01 | 7.371 | 8.299 | 0.89 | 50.88 | 51.38 | 0.99 |
| `internal/bytescan.MarkRun` | 64 | 55.93 | 19.86 | 2.82 | 47.63 | 9.84 | 4.84 | 344.8 | 68.39 | 5.04 |
| `internal/bytescan.MarkRun` | 1024 | 645.5 | 53.02 | 12.17 | 637 | 44.65 | 14.27 | 5297 | 264.5 | 20.03 |
| `internal/bytescan.MarkRun` | 65536 | 4.028e+04 | 1924 | 20.94 | 4.024e+04 | 1917 | 20.99 | 3.392e+05 | 1.178e+04 | 28.79 |
| `internal/bytescan.SpaceRun` | 8 | 14.09 | 13.44 | 1.05 | 5.297 | 6.041 | 0.88 | 45.09 | 47.55 | 0.95 |
| `internal/bytescan.SpaceRun` | 64 | 49.17 | 20.29 | 2.42 | 31.06 | 9.536 | 3.26 | 302.1 | 70.89 | 4.26 |
| `internal/bytescan.SpaceRun` | 1024 | 638.6 | 55.58 | 11.49 | 482.7 | 46.41 | 10.40 | 4610 | 271.8 | 16.96 |
| `internal/bytescan.SpaceRun` | 65536 | 4.025e+04 | 1927 | 20.89 | 3.021e+04 | 1918 | 15.75 | 2.973e+05 | 1.267e+04 | 23.46 |
| `internal/bytescan.QuoteRun` | 8 | 12.91 | 13.23 | 0.98 | 5.254 | 7.991 | 0.66 | 31 | 32.45 | 0.96 |
| `internal/bytescan.QuoteRun` | 64 | 46 | 18.37 | 2.50 | 31.05 | 9.224 | 3.37 | 191.6 | 59.43 | 3.22 |
| `internal/bytescan.QuoteRun` | 1024 | 488 | 51.77 | 9.43 | 482.7 | 42.26 | 11.42 | 2837 | 221.6 | 12.80 |
| `internal/bytescan.QuoteRun` | 65536 | 3.022e+04 | 1748 | 17.29 | 3.021e+04 | 1602 | 18.86 | 1.804e+05 | 9737 | 18.53 |
| `internal/bytescan.UnreservedRun` | 8 | 13.47 | 13.46 | 1.00 | 9.222 | 10.92 | 0.84 | 77.13 | 78.9 | 0.98 |
| `internal/bytescan.UnreservedRun` | 64 | 48.94 | 23.56 | 2.08 | 70.39 | 11.99 | 5.87 | 550.4 | 85.16 | 6.46 |
| `internal/bytescan.UnreservedRun` | 1024 | 598.5 | 93 | 6.44 | 954.9 | 58.57 | 16.30 | 8574 | 341 | 25.14 |
| `internal/bytescan.UnreservedRun` | 65536 | 3.72e+04 | 4083 | 9.11 | 6.04e+04 | 2551 | 23.68 | 5.515e+05 | 1.598e+04 | 34.51 |
| `internal/bytescan.CTLFreeRun` | 8 | 12.93 | 13.24 | 0.98 | 5.272 | 5.991 | 0.88 | 31.09 | 33.35 | 0.93 |
| `internal/bytescan.CTLFreeRun` | 64 | 48.26 | 19.67 | 2.45 | 31.07 | 9.23 | 3.37 | 191 | 58.77 | 3.25 |
| `internal/bytescan.CTLFreeRun` | 1024 | 637.7 | 53.04 | 12.02 | 482.6 | 42.22 | 11.43 | 2803 | 227.3 | 12.33 |
| `internal/bytescan.CTLFreeRun` | 65536 | 4.028e+04 | 1922 | 20.96 | 3.021e+04 | 1602 | 18.86 | 1.803e+05 | 1.058e+04 | 17.04 |
| `internal/bytescan.PercentRun` | 8 | 12.92 | 13.24 | 0.98 | 5.268 | 5.999 | 0.88 | 30.95 | 32.47 | 0.95 |
| `internal/bytescan.PercentRun` | 64 | 46.39 | 18.37 | 2.53 | 31.04 | 8.916 | 3.48 | 190.7 | 58.71 | 3.25 |
| `internal/bytescan.PercentRun` | 1024 | 488 | 51.91 | 9.40 | 482.7 | 42.19 | 11.44 | 2822 | 226.2 | 12.48 |
| `internal/bytescan.PercentRun` | 65536 | 3.023e+04 | 1750 | 17.27 | 3.021e+04 | 1601 | 18.87 | 1.808e+05 | 1.038e+04 | 17.42 |

### Where a row of step 25.5 is not 1.5 times as fast

From 64 bytes on, in data with long runs:

- `html.EscapeString` at 64 bytes with clang: 1.05 (4.6 with gcc, 3.4 natively, and 5.1 with clang at 1024). The result is new memory in both, and with clang Go's two loops read 64 bytes in about the time of the two searches.
- `url.escape` (the rows of `Escape`) at 64 bytes with clang: 1.11 (1.7 with gcc, 3.7 natively, 4.7 with clang at 1024): Go's loop is fast there too.
- `stringEnd` of `encoding/json` at 64 bytes with gcc: 1.47 (2.0 with clang, 1.9 natively).
- `ScanWhileIndented`, the white space of a whole indented document: 1.15 to 1.26. Its runs are a few bytes long. The rows of `ScanWhile` are one run.

In the cases `often-N`, where a byte that ends a run stands in every few, most versions are as fast as Go's loop or slower, down to 0.79: there is nothing to skip, and the version pays one comparison more for a byte. `AppendQuote` and `StringContainsCTLByte` are faster there too.

In the cases of 8 bytes, which the loops read, a version must not be slower, and many are, most by 0.3 to 7 ns for a call with gcc and clang: `url.unescape` is down to 0.74, `Peek` to 0.73, `NonSpace` to 0.77, `StringEnd` to 0.80, `StringContainsCTLByte` to 0.59 with clang (3 ns), `bytescan.QuoteRun` to 0.66 (3 ns). Natively some differ by more: 29 ns of 290 for `EscapeString`, 19 ns of 400 for `Unquote`, 14 ns for `unescape`.

The versions stay. `docs/QUESTIONS.md` has the question.

### Step 25.5: tried and not kept

Each was measured in the package itself or in a package of its own, the least of several runs, with the loads that the machine had then, 3 to 35. The figures are times as fast as the ported code, with gcc, clang and the native backend. 64 and 1024 are bytes of the document.

**The loops of `encoding/json` that step the scanner over a document**, with the runs of white space and the insides of strings skipped. `pretty` is an indented document of short strings, `compact` the same without white space, `long` one long string:

| data | `checkValid` | `appendCompact` | `appendIndent` | `skip` | `countArray` |
|---|---|---|---|---|---|
| pretty-64 | 3.3, 4.7, 4.3 | | | | 0.65, 0.51, 0.63 |
| pretty-1024 | 0.92, 1.24, 0.95 | 1.09, 1.21, 1.11 | 1.01, 1.27, 1.02 | 0.92, 1.20, 1.06 | 0.75, 0.61, 0.70 |
| compact-64 | 0.84, 1.03, 0.72 | | | | |
| compact-1024 | 0.87, 1.11, 0.74 | 1.02, 1.03, 0.85 | 0.96, 1.12, 0.89 | 0.77, 1.03, 0.81 | 0.86, 0.80, 0.90 |
| long-64 | 3.6, 7.2, 3.5 | | | | |
| long-1024 | 27, 51, 24 | 3.2, 2.8, 7.2 | 20, 29, 27 | | |

`countArray` over an array of numbers was 0.2 to 0.3 times as fast: its elements are a few bytes apart. `readValue` steps the scanner as `checkValid` does and was not measured by itself (`docs/QUESTIONS.md`).

**`jsonwire.AppendString` without the escapes of HTML**: 1.08, 1.03, 1.43 at 64 bytes and 3.3, 2.7, 5.0 at 1024, and 0.73, 0.69, 0.76 for a text of 64 bytes with much to escape.

**`numberEnd` of `encoding/json`**, 16 digits a byte at a time and then vectors: 0.87, 0.96, 0.87 at 8 bytes, 1.23, 2.18, 1.80 at 64 and 4.0, 5.2, 6.8 at 1024.

**`strconv.unquoteChar`**, the hexadecimal digits of one escape turned into a number at once: 0.50, 0.44, 1.35 for 4 digits and 0.66, 0.75, 2.55 for 8.

**`strconv.bsearch`**, the last 16 candidates compared at once: 0.66, 0.88, 0.91.

### Step 25.5: without a version

`isZeroValue` of `encoding/json` cannot compare the memory of an array or a struct: padding may hold anything, and an empty string has a pointer. `UnescapeString` of `html` and the searches of `net/url` for `/`, `?`, `#`, `&` and `=` are calls of `strings`, which has vectors (step 25.2).

## `encoding/hex` and `encoding/base64` (step 25.6)

Measured on the same processor as the table above, at another time and under another load: the test program of each compiler was built once and run 100 times, 4ms a benchmark, the three in turns, and each number is the least. The load is in the line above the table. A case of a decoding is the number of characters; `lines-N` has them in lines of 76 with `\r\n`, as in a mail.

`encoding/hex`: Each number is the least of 100 runs of 4ms each. The load average was 32.75 32.66 30.68 at the start and 46.37 39.47 33.64 at the end. `encoding/base64`: Each number is the least of 100 runs of 4ms each. The load average was 39.64 36.91 31.80 at the start and 32.75 32.66 30.68 at the end.

| function | size | gcc: ported, ns | SIMD, ns | times as fast | clang: ported, ns | SIMD, ns | times as fast | native: ported, ns | SIMD, ns | times as fast |
|---|---|---|---|---|---|---|---|---|---|---|
| `encoding/hex.Encode` | 8 | 25.72 | 26.71 | 0.96 | 17.86 | 20.91 | 0.85 | 85.00 | 89.76 | 0.95 |
| `encoding/hex.Encode` | 16 | 38.76 | 33.15 | 1.17 | 31.64 | 21.78 | 1.45 | 155.9 | 94.47 | 1.65 |
| `encoding/hex.Encode` | 32 | 67.38 | 32.98 | 2.04 | 58.59 | 21.17 | 2.77 | 310.6 | 102.9 | 3.02 |
| `encoding/hex.Encode` | 64 | 126.5 | 44.31 | 2.85 | 111.8 | 26.72 | 4.18 | 604.8 | 135.8 | 4.45 |
| `encoding/hex.Encode` | 1024 | 1867 | 127.6 | 14.63 | 1669 | 124.5 | 13.41 | 9755 | 1063 | 9.18 |
| `encoding/hex.Encode` | 65536 | 122195 | 6429 | 19.01 | 107605 | 7084 | 15.19 | 674773 | 65875 | 10.24 |
| `encoding/hex.Decode` | 8 | 21.43 | 21.50 | 1.00 | 17.52 | 19.40 | 0.90 | 64.03 | 60.24 | 1.06 |
| `encoding/hex.Decode` | 16 | 28.60 | 28.39 | 1.01 | 26.39 | 28.82 | 0.92 | 112.7 | 103.5 | 1.09 |
| `encoding/hex.Decode` | 32 | 50.30 | 42.42 | 1.19 | 48.57 | 49.28 | 0.99 | 212.1 | 188.8 | 1.12 |
| `encoding/hex.Decode` | 64 | 93.32 | 45.78 | 2.04 | 89.20 | 30.52 | 2.92 | 404.5 | 128.3 | 3.15 |
| `encoding/hex.Decode` | 1024 | 1294 | 206.1 | 6.28 | 1282 | 111.9 | 11.46 | 6077 | 1195 | 5.09 |
| `encoding/hex.Decode` | 65536 | 80709 | 10758 | 7.50 | 80809 | 5365 | 15.06 | 423771 | 75348 | 5.62 |
| `encoding/hex.Dump` | 8 | 537.4 | 541.6 | 0.99 | 517.4 | 544.0 | 0.95 | 1403 | 1410 | 1.00 |
| `encoding/hex.Dump` | 16 | 659.2 | 98.20 | 6.71 | 644.2 | 70.47 | 9.14 | 1748 | 389.3 | 4.49 |
| `encoding/hex.Dump` | 32 | 1256 | 136.1 | 9.23 | 1262 | 90.70 | 13.91 | 3158 | 531.9 | 5.94 |
| `encoding/hex.Dump` | 64 | 2514 | 229.1 | 10.97 | 2503 | 130.0 | 19.25 | 5840 | 806.2 | 7.24 |
| `encoding/hex.Dump` | 1024 | 36144 | 2787 | 12.97 | 39274 | 1378 | 28.50 | 91032 | 8425 | 10.80 |
| `encoding/hex.Dump` | 65536 | 2300512 | 170923 | 13.46 | 2502772 | 88098 | 28.41 | 5921014 | 792828 | 7.47 |
| `encoding/base64.Encode` | 8 | 19.23 | 19.38 | 0.99 | 12.89 | 13.80 | 0.93 | 66.21 | 69.28 | 0.96 |
| `encoding/base64.Encode` | 16 | 25.65 | 25.09 | 1.02 | 17.81 | 18.94 | 0.94 | 130.1 | 134.4 | 0.97 |
| `encoding/base64.Encode` | 32 | 34.80 | 28.58 | 1.22 | 26.31 | 21.90 | 1.20 | 238.6 | 180.3 | 1.32 |
| `encoding/base64.Encode` | 64 | 55.53 | 35.89 | 1.55 | 43.49 | 25.73 | 1.69 | 475.1 | 209.0 | 2.27 |
| `encoding/base64.Encode` | 1024 | 650.9 | 104.0 | 6.26 | 564.8 | 99.24 | 5.69 | 7409 | 960.3 | 7.72 |
| `encoding/base64.Encode` | 65536 | 40643 | 5091 | 7.98 | 36211 | 5083 | 7.12 | 480928 | 55783 | 8.62 |
| `encoding/base64.Decode` | 8 | 52.53 | 53.39 | 0.98 | 29.38 | 30.62 | 0.96 | 110.2 | 110.5 | 1.00 |
| `encoding/base64.Decode` | 16 | 64.60 | 66.55 | 0.97 | 35.91 | 37.06 | 0.97 | 167.0 | 171.8 | 0.97 |
| `encoding/base64.Decode` | 32 | 92.35 | 48.69 | 1.90 | 48.32 | 30.22 | 1.60 | 283.4 | 189.3 | 1.50 |
| `encoding/base64.Decode` | 64 | 148.5 | 65.02 | 2.28 | 71.91 | 38.33 | 1.88 | 505.6 | 269.3 | 1.88 |
| `encoding/base64.Decode` | 1024 | 1833 | 290.0 | 6.32 | 815.9 | 160.5 | 5.08 | 7206 | 1700 | 4.24 |
| `encoding/base64.Decode` | 65536 | 115434 | 14713 | 7.85 | 50388 | 8108 | 6.21 | 461491 | 98383 | 4.69 |
| `encoding/base64.Decode` | lines-1024 | 1949 | 890.8 | 2.19 | 969.0 | 598.3 | 1.62 | 7813 | 3936 | 1.99 |
| `encoding/base64.Decode` | lines-65536 | 122487 | 50746 | 2.41 | 59738 | 34297 | 1.74 | 497377 | 236257 | 2.11 |
| `encoding/base64.StripNewlines` | 8 | 13.82 | 14.14 | 0.98 | 7.989 | 7.681 | 1.04 | 37.91 | 37.70 | 1.01 |
| `encoding/base64.StripNewlines` | 16 | 18.76 | 16.70 | 1.12 | 13.83 | 6.145 | 2.25 | 63.49 | 18.58 | 3.42 |
| `encoding/base64.StripNewlines` | 32 | 28.57 | 18.09 | 1.58 | 23.67 | 7.066 | 3.35 | 115.1 | 23.56 | 4.89 |
| `encoding/base64.StripNewlines` | 64 | 55.62 | 18.90 | 2.94 | 51.08 | 9.218 | 5.54 | 223.9 | 33.93 | 6.60 |
| `encoding/base64.StripNewlines` | 1024 | 645.1 | 93.24 | 6.92 | 640.7 | 89.09 | 7.19 | 3305 | 349.6 | 9.45 |
| `encoding/base64.StripNewlines` | 65536 | 40272 | 5056 | 7.97 | 40262 | 5046 | 7.98 | 212119 | 21157 | 10.03 |
| `encoding/base64.StripNewlines` | lines-1024 | 916.9 | 279.3 | 3.28 | 1021 | 182.0 | 5.61 | 4588 | 1499 | 3.06 |
| `encoding/base64.StripNewlines` | lines-65536 | 57897 | 16872 | 3.43 | 66674 | 11982 | 5.56 | 298350 | 94940 | 3.14 |

- Below 64 bytes a version is at most 3 ns slower than the ported code, under loads of 30 to 46: the worst rows are `hex.Encode` of 8 bytes with clang (0.85), the decoding of 8 and 16 characters of hex with clang (0.90, 0.92) and `base64.Encoding.Encode` of 8 bytes with clang (0.93). The loop is the same there; what costs is the start of a function that has both ways in it. The functions reach this with Go's loop written a second time for short data (`docs/QUESTIONS.md`).
- `base64.Encoding.Encode` of 64 bytes with gcc is at the limit: 1.55 here, and 1.33 to 1.66 in other runs, lower when the processor is shared with more work. The vectors take 60 of the bytes; what is left of the time is the call, the constants and the look at the alphabet. A version with AVX2 from 64 bytes on was no better (1.46 and 1.42 side by side). It stays, since it is 5 to 8 times as fast from 1024 bytes on (`docs/QUESTIONS.md`).
- `Dump` gains in two ways: a line is made whole in the memory of the result, where Go's code gives a writer 3 to 5 bytes at a time, and the 16 bytes of a line go through vectors. A version that makes whole lines one byte at a time was 7.5 to 8.9 times as fast as Go's through gcc, 9.9 to 11.2 through clang and 2.3 to 2.5 natively; with vectors it is 12 to 17, 18 to 29 and 6.6 to 9.5 (load 10 to 12).
- With SSSE3 and without AVX2 (the version turned off in the source), ns at 65536, without and with (load 25 to 30):

| function | gcc | clang | native |
|---|---|---|---|
| `hex.Encode` | 15137, 4030 | 15413, 3205 | 112426, 42822 |
| the decoding of hex (SSE2 and AVX2) | 16688, 8911 | 12143, 3311 | 110371, 64744 |
| `base64.Encoding.Encode` | 24835, 8867 | 20815, 9916 | 139955, 76741 |
| `base64.Encoding.Decode` | 55129, 25887 | 31975, 13939 | 259320, 143833 |
| the same, in lines of 76 | 75874, 85846 | 57739, 56996 | 336973, 352721 |

### Tried and not kept

**Encoding base64 with SSE2 alone.** Without a shuffle of bytes the bytes of each group of 3 are moved with two loads, shifts and masks. It did not reach 1.5 times Go's loop at 64 bytes with any of the three, so it was deleted: a processor without SSSE3 encodes with Go's loop. ns, Go's loop and vectors (load 50):

| bytes | gcc | clang | native |
|---|---|---|---|
| 32 | 58.9, 120 | 46.3, 71.7 | 332, 314 |
| 64 | 125, 112 | 81.9, 102 | 631, 534 |
| 1024 | 1214, 1137 | 1139, 725 | 9646, 5538 |
| 65536 | 80621, 66713 | 71759, 40810 | 639124, 343918 |

**AVX2 for short data of base64.** `encodeAVX2` and `decodeAVX2` of `encoding/base64` start at 128 bytes and characters: below, the version with 16 bytes in a vector is as fast or faster, since setting up the constants is most of the time. In lines of 76 characters the turns of 32 characters end at every line, and the version with AVX2 gains nothing there.

### Without a version

`dumper.Write` of `encoding/hex` writes 3 to 5 bytes to its writer for each byte of data, and a writer sees each of these writes: between two of them the work is one byte, which no vector can do faster. Its time is that of the ported `Dump` in the table, 35 ns for a byte through gcc and 90 natively (load 40), nearly all of it in the writes. `Dump`, which has the memory itself, has a version.

### Decoding base64 without SSSE3

`decodeSSE2` is for a processor without a shuffle and passes by less than the others (the other two versions turned off in the source, load 18), ns for Go's loop and vectors:

| characters | gcc | clang | native |
|---|---|---|---|
| 32 | 92.1, 55.3 | 48.1, 38.0 | 292, 207 |
| 64 | 148, 78.2 | 72.6, 47.5 | 519, 347 |
| 1024 | 1791, 720 | 816, 337 | 7260, 4367 |
| 65536 | 115513, 43663 | 50451, 19421 | 460623, 275320 |

## Sums and searches over numbers (step 25.7)

`hash/adler32` adds 16 or 32 bytes at once. `slices` has no body of its own for one type argument, so a generic function asks what its element type is: its size and, for a type of 1 byte, whether it is an integer or a bool, which for a named type it asks of the runtime (`runtime.TypeOf` of a zero value). The versions with vectors are for elements of 1 byte, from 64 on. For every other type, and for shorter slices, Go's loop runs.

Measured on: AMD Ryzen 9 6900HX with Radeon Graphics, sixteen processors shared with test suites and other work. Each number is the least of 12 runs of 3ms each, of programs built once for each compiler and run one after the other. The load average of the last minute was between 34 and 42 while they ran.

A case is the number of bytes of the slice. `Index` searches for a value that is not there, `Equal` and `Compare` get equal slices, `IsSorted` a sorted one, and `Compact` one without repeats.

| function | size | gcc: ported, ns | SIMD, ns | times as fast | clang: ported, ns | SIMD, ns | times as fast | native: ported, ns | SIMD, ns | times as fast |
|---|---|---|---|---|---|---|---|---|---|---|
| `slices.IndexUint8` | 8 | 15.46 | 19.25 | 0.80 | 9.711 | 11.35 | 0.86 | 43.64 | 43.01 | 1.01 |
| `slices.IndexUint8` | 64 | 59.64 | 28.88 | 2.07 | 51.83 | 16.57 | 3.13 | 239.9 | 83.94 | 2.86 |
| `slices.IndexUint8` | 1024 | 747.1 | 41.28 | 18.10 | 753.6 | 31.42 | 23.98 | 3402 | 301.8 | 11.27 |
| `slices.IndexUint8` | 65536 | 4.882e+04 | 1069 | 45.67 | 4.836e+04 | 1115 | 43.37 | 2.196e+05 | 1.516e+04 | 14.49 |
| `slices.IndexNamed` | 8 | 14.86 | 20.15 | 0.74 | 9.698 | 11.51 | 0.84 | 42.98 | 44.57 | 0.96 |
| `slices.IndexNamed` | 64 | 57.19 | 27.96 | 2.05 | 51.36 | 19.99 | 2.57 | 255.2 | 99.15 | 2.57 |
| `slices.IndexNamed` | 1024 | 751.3 | 41.01 | 18.32 | 706.1 | 31.7 | 22.27 | 3973 | 323 | 12.30 |
| `slices.IndexNamed` | 65536 | 4.728e+04 | 1131 | 41.80 | 4.627e+04 | 1125 | 41.13 | 2.557e+05 | 1.531e+04 | 16.70 |
| `slices.CompareUint8` | 8 | 19.44 | 23.25 | 0.84 | 15.39 | 22.86 | 0.67 | 236.8 | 257.2 | 0.92 |
| `slices.CompareUint8` | 64 | 79.73 | 35.01 | 2.28 | 77.59 | 25.92 | 2.99 | 1777 | 138.7 | 12.81 |
| `slices.CompareUint8` | 1024 | 1061 | 54.4 | 19.50 | 1093 | 44.86 | 24.36 | 2.897e+04 | 427.2 | 67.81 |
| `slices.CompareUint8` | 65536 | 6.745e+04 | 1642 | 41.08 | 6.638e+04 | 1558 | 42.61 | 2.003e+06 | 2.497e+04 | 80.22 |
| `slices.IsSortedUint8` | 8 | 21.18 | 23.21 | 0.91 | 15.3 | 16.02 | 0.96 | 180.1 | 182.3 | 0.99 |
| `slices.IsSortedUint8` | 64 | 70.09 | 25.96 | 2.70 | 100.5 | 19.49 | 5.16 | 1414 | 123.7 | 11.43 |
| `slices.IsSortedUint8` | 1024 | 869.6 | 63.23 | 13.75 | 1548 | 40.06 | 38.64 | 2.218e+04 | 626.9 | 35.38 |
| `slices.IsSortedUint8` | 65536 | 5.505e+04 | 2693 | 20.44 | 1.005e+05 | 2452 | 40.99 | 1.402e+06 | 3.658e+04 | 38.33 |
| `slices.IsSortedInt8` | 8 | 22.8 | 21.15 | 1.08 | 12.12 | 17.12 | 0.71 | 173.5 | 175.8 | 0.99 |
| `slices.IsSortedInt8` | 64 | 84.39 | 25.93 | 3.25 | 60.76 | 17.2 | 3.53 | 1280 | 120.7 | 10.60 |
| `slices.IsSortedInt8` | 1024 | 1127 | 61.97 | 18.19 | 914 | 51.04 | 17.91 | 2.186e+04 | 626.1 | 34.91 |
| `slices.IsSortedInt8` | 65536 | 6.821e+04 | 2784 | 24.50 | 5.469e+04 | 2680 | 20.41 | 1.394e+06 | 3.586e+04 | 38.87 |
| `slices.EqualUint8` | 8 | 21.15 | 22.07 | 0.96 | 15.81 | 11.04 | 1.43 | 50.77 | 61.29 | 0.83 |
| `slices.EqualUint8` | 64 | 104.1 | 25.94 | 4.01 | 99.65 | 9.141 | 10.90 | 326.6 | 82.79 | 3.94 |
| `slices.EqualUint8` | 1024 | 1477 | 43.84 | 33.69 | 1509 | 26.23 | 57.53 | 4842 | 117.5 | 41.21 |
| `slices.EqualUint8` | 65536 | 9.104e+04 | 1637 | 55.61 | 9.528e+04 | 1622 | 58.74 | 3.36e+05 | 3009 | 111.67 |
| `slices.CompactUint8` | 8 | 27.05 | 34.68 | 0.78 | 11.78 | 12.95 | 0.91 | 50.12 | 70.74 | 0.71 |
| `slices.CompactUint8` | 64 | 108.9 | 36.74 | 2.96 | 52.1 | 18.79 | 2.77 | 356.5 | 116.9 | 3.05 |
| `slices.CompactUint8` | 1024 | 1571 | 57.88 | 27.14 | 744.7 | 49.58 | 15.02 | 5207 | 526.3 | 9.89 |
| `slices.CompactUint8` | 65536 | 9.959e+04 | 2078 | 47.93 | 4.726e+04 | 2120 | 22.29 | 3.539e+05 | 2.983e+04 | 11.86 |
| `slices.ReverseUint8` | 8 | 20.38 | 18.76 | 1.09 | 11.46 | 14.87 | 0.77 | 53.28 | 49.92 | 1.07 |
| `slices.ReverseUint8` | 64 | 61.54 | 24.74 | 2.49 | 51.14 | 16.8 | 3.04 | 309.3 | 59.85 | 5.17 |
| `slices.ReverseUint8` | 1024 | 972 | 53.41 | 18.20 | 978.8 | 44.82 | 21.84 | 4835 | 450.2 | 10.74 |
| `slices.ReverseUint8` | 65536 | 6.186e+04 | 2658 | 23.27 | 6.317e+04 | 2346 | 26.93 | 3.384e+05 | 2.655e+04 | 12.75 |
| `hash/adler32.Checksum` | 8 | 19.22 | 23.8 | 0.81 | 13.11 | 19.72 | 0.66 | 56.98 | 69.21 | 0.82 |
| `hash/adler32.Checksum` | 64 | 43.39 | 25.58 | 1.70 | 36.41 | 24.11 | 1.51 | 330.2 | 134 | 2.46 |
| `hash/adler32.Checksum` | 1024 | 464.6 | 118.9 | 3.91 | 452.3 | 79.66 | 5.68 | 5148 | 689.6 | 7.47 |
| `hash/adler32.Checksum` | 65536 | 2.783e+04 | 5592 | 4.98 | 3.053e+04 | 4124 | 7.40 | 3.826e+05 | 3.709e+04 | 10.32 |

### Where a row of step 25.7 is not 1.5 times as fast

From 64 bytes on there is none: every version is 1.5 times as fast or more with all three compilers.

In the cases of 8 bytes, which run Go's loop, many versions are slower than the ported code, since what chooses them is in front of the loop and the function is no longer small enough to be written into its caller: `CompactUint8` 0.71, `CompareUint8` 0.67 (clang), `Checksum` 0.66 (clang), `IndexNamed` 0.74, `IsSortedInt8` 0.71 (clang), `ReverseUint8` 0.77 (clang), `IndexUint8` 0.80, `EqualUint8` 0.83. With gcc and clang that is up to 8 ns for a call, natively up to 21 ns under the load of these runs. The versions stay. `docs/QUESTIONS.md` has the question.

`IndexNamed` searches a slice of a named type of 1 byte. Its kind is asked of the runtime, which gcc and clang work out when they build the program and which natively costs 15 to 40 ns a call.

### Step 25.7: tried and not kept

Each of these loops was not 1.5 times as fast at 64 bytes with one compiler or more: every loop for elements wider than 1 byte, and `Min` and `Max` of 1 byte too. The rows of `Index`, `Equal` and `Compare` for int16, int32 and int were measured in `slices` itself, with a load average between 5 and 22; the others in a package of their own, against Go's loop over the same type, the least of 7 runs with a load average of about 4. The figures are times as fast. `Min` and `Max` of 1 byte are far faster than Go's loop with gcc and natively, but not with clang, which finds vectors in Go's loop by itself.

| function and element | 64 bytes: gcc, clang, native | 1024 bytes: gcc, clang, native |
|---|---|---|
| `Index`, int16 | 0.96, 1.86, 1.25 | 5.32, 9.66, 4.52 |
| `Equal`, int16 | 0.98, 4.06, 1.50 | 7.54, 15.52, 15.56 |
| `Equal`, int32 | 0.73, 1.44, 0.85 | 3.89, 4.39, 7.96 |
| `Equal`, int | 0.56, 1.02, 0.52 | 1.85, 2.53, 4.14 |
| `Compare`, int16 | 0.97, 1.06, 5.00 | 7.31, 9.32, 27.76 |
| `Compare`, int32 | 0.64, 0.61, 2.50 | 3.83, 4.83, 13.66 |
| `Index`, uint32 | 0.85, 0.39, 1.05 | 6.34, 3.26, 1.46 |
| `Index`, uint64 | 0.30, 0.19, 0.62 | 1.81, 1.28, 0.73 |
| `Index`, float32 | 0.75, 0.77, 1.08 | 6.19, 6.17, 1.41 |
| `Index`, float64 | 0.43, 0.37, 0.65 | 3.27, 3.21, 0.76 |
| `Compare`, float32 | 1.31, 0.52, 0.99 | 4.90, 3.60, 1.74 |
| `Compare`, float64 | 0.99, 0.28, 0.56 | 2.69, 1.89, 0.86 |
| `Min`, int8 | 1.97, 0.61, 8.64 | 15.32, 1.68, 33.78 |
| `Min`, uint8 | 2.74, 0.47, 8.63 | 16.53, 0.73, 34.40 |
| `Min`, int16 | 1.32, 0.29, 4.85 | 8.69, 0.59, 18.26 |
| `Min`, uint16 | 1.24, 0.37, 4.57 | 9.19, 0.97, 17.27 |
| `Min`, int32 | 0.69, 0.41, 2.73 | 5.22, 4.87, 9.14 |
| `Min`, uint32 | 0.93, 0.27, 2.56 | 5.25, 1.65, 8.81 |
| `Min`, int64 | 0.36, 0.17, 1.22 | 2.82, 2.27, 4.20 |
| `Min`, uint64 | 0.47, 0.13, 1.21 | 2.53, 0.83, 4.14 |
| `Min`, float32 | 0.74, 0.56, 2.32 | 4.04, 5.40, 8.11 |
| `Min`, float64 | 0.67, 0.32, 1.33 | 2.17, 2.96, 4.20 |
| `Max`, int8 | 2.09, 0.59, 13.84 | 15.25, 1.63, 38.46 |
| `Max`, uint8 | 2.73, 0.47, 13.33 | 16.29, 0.72, 36.59 |
| `Max`, int16 | 1.37, 0.33, 7.15 | 8.65, 0.57, 19.72 |
| `Max`, uint16 | 1.58, 0.33, 7.21 | 9.31, 0.82, 19.39 |
| `Max`, int32 | 0.86, 0.41, 4.00 | 5.96, 3.84, 11.15 |
| `Max`, uint32 | 0.94, 0.27, 3.67 | 5.19, 1.65, 10.06 |
| `Max`, int64 | 0.39, 0.18, 1.84 | 2.89, 1.80, 6.14 |
| `Max`, uint64 | 0.47, 0.16, 1.83 | 2.56, 1.27, 6.09 |
| `Max`, float32 | 1.10, 1.03, 3.44 | 4.67, 7.08, 9.78 |
| `Max`, float64 | 0.85, 0.54, 1.82 | 3.16, 4.91, 5.58 |
| `IsSorted`, int16 | 1.86, 0.97, 3.93 | 6.21, 5.32, 5.88 |
| `IsSorted`, uint16 | 1.71, 0.95, 4.10 | 5.87, 4.53, 5.78 |
| `IsSorted`, int32 | 1.24, 0.51, 2.47 | 3.28, 2.73, 2.99 |
| `IsSorted`, uint32 | 1.15, 0.49, 2.25 | 3.15, 2.34, 2.86 |
| `IsSorted`, int64 | 0.77, 0.21, 1.08 | 1.05, 0.76, 1.41 |
| `IsSorted`, uint64 | 0.82, 0.21, 0.98 | 1.07, 0.83, 1.39 |
| `IsSorted`, float32 | 1.35, 0.65, 1.99 | 2.89, 2.56, 2.74 |
| `IsSorted`, float64 | 1.06, 0.32, 1.03 | 1.56, 1.33, 1.35 |
| `Compact`, 2 bytes | 1.41, 0.71, 1.63 | 6.83, 3.60, 2.07 |
| `Compact`, 4 bytes | 1.00, 0.36, 0.92 | 3.53, 1.90, 1.08 |
| `Compact`, 8 bytes | 0.74, 0.18, 0.42 | 1.58, 0.86, 0.55 |
| `Compact`, float32 | 1.13, 0.68, 0.86 | 3.68, 3.63, 1.11 |
| `Compact`, float64 | 0.94, 0.31, 0.43 | 2.01, 1.87, 0.56 |
| `Reverse`, 1 byte without AVX2 | 1.15, 1.55, 2.92 | 2.22, 7.15, 3.59 |
| `Reverse`, 2 bytes | 1.01, 0.70, 2.43 | 1.55, 6.55, 3.29 |
| `Reverse`, 4 bytes | 1.09, 0.38, 1.21 | 2.86, 2.20, 1.50 |
| `Reverse`, 8 bytes | 0.97, 0.24, 0.72 | 1.57, 1.09, 0.80 |

Three other loops for `update` of `hash/adler32` were measured with gcc at 64 bytes: with the columns weighted in 32 bits, 1.34 times as fast; with chunks of 16 blocks weighted in 16 bits without adding the columns of two neighbours first, 1.42; and the loop that stayed, in a function of its own, 1.18, against 1.47 for the same loop written into `update`, in one run of both.

**`Sort` for numbers** has no loop with vectors. What sorting networks would replace is the insertion sort of the parts of at most 12 elements. Sorting 1024 and 65536 random ints in parts of 12, and nothing else, takes 28 and 25 per cent of the time of `Sort` with gcc, 28 and 17 with clang, and 17 and 12 natively: networks that cost nothing would make `Sort` 1.4 times as fast at most.

`BinarySearch` looks at one element at each step, and `Repeat` is `copy` calls, which are `memmove` of the runtime: neither has a loop for vectors. `hasMagic` of `hash/adler32` compares four bytes.

## `compress/flate` (step 25.8)

Measured on the same processor as above, at another time and under another load, in the way of step 25.6: the test program of each compiler was built once and the three were run in turns. Each number is the least of 50 runs of 3ms each. The load average was 18.74 32.19 34.47 at the start and 38.21 33.74 34.65 at the end.

A case of `matchLen` is the number of bytes that are the same; `differ-N` are 258 bytes that differ at place N, the usual call. A case of `bulkHash4` and of the tables that are moved down is bytes. A case of `bitLength` and `canEncodeLen` is symbols. `canReuse` and `EstimatedBits` have the tables of a block, whose sizes are fixed.

| function | size | gcc: ported, ns | SIMD, ns | times as fast | clang: ported, ns | SIMD, ns | times as fast | native: ported, ns | SIMD, ns | times as fast |
|---|---|---|---|---|---|---|---|---|---|---|
| `compress/flate.matchLen` | differ-3 | 40.19 | 19.79 | 2.03 | 7.369 | 8.322 | 0.89 | 56.99 | 59.68 | 0.95 |
| `compress/flate.matchLen` | differ-20 | 79.97 | 19.72 | 4.06 | 7.729 | 7.381 | 1.05 | 144.3 | 87.43 | 1.65 |
| `compress/flate.matchLen` | 8 | 39.47 | 19.68 | 2.01 | 7.366 | 6.461 | 1.14 | 72.70 | 81.41 | 0.89 |
| `compress/flate.matchLen` | 16 | 59.61 | 38.06 | 1.57 | 7.072 | 11.03 | 0.64 | 117.8 | 122.8 | 0.96 |
| `compress/flate.matchLen` | 32 | 98.35 | 19.71 | 4.99 | 9.548 | 7.028 | 1.36 | 203.2 | 82.32 | 2.47 |
| `compress/flate.matchLen` | 64 | 179.6 | 20.09 | 8.94 | 14.51 | 7.995 | 1.81 | 377.4 | 94.85 | 3.98 |
| `compress/flate.matchLen` | 258 | 658.7 | 38.27 | 17.21 | 44.93 | 25.74 | 1.75 | 1390 | 154.2 | 9.01 |
| `compress/flate.matchLen` | 1024 | 2575 | 54.43 | 47.31 | 168.5 | 42.62 | 3.95 | 5393 | 282.6 | 19.08 |
| `compress/flate.matchLen` | 65536 | 163636 | 1658 | 98.69 | 13075 | 1590 | 8.22 | 348234 | 11239 | 30.98 |
| `compress/flate.bulkHash4` | 8 | 20.48 | 24.15 | 0.85 | 8.593 | 11.96 | 0.72 | 62.53 | 62.67 | 1.00 |
| `compress/flate.bulkHash4` | 16 | 28.01 | 29.62 | 0.95 | 17.12 | 19.99 | 0.86 | 119.6 | 118.8 | 1.01 |
| `compress/flate.bulkHash4` | 32 | 43.49 | 41.82 | 1.04 | 30.77 | 25.59 | 1.20 | 230.9 | 129.9 | 1.78 |
| `compress/flate.bulkHash4` | 64 | 75.65 | 54.85 | 1.38 | 62.67 | 41.90 | 1.50 | 451.9 | 197.8 | 2.28 |
| `compress/flate.bulkHash4` | 258 | 272.4 | 71.68 | 3.80 | 263.0 | 59.77 | 4.40 | 1784 | 425.1 | 4.20 |
| `compress/flate.bulkHash4` | 1024 | 1045 | 147.3 | 7.09 | 1033 | 123.0 | 8.40 | 7020 | 1274 | 5.51 |
| `compress/flate.bulkHash4` | 65536 | 66212 | 7097 | 9.33 | 66133 | 5492 | 12.04 | 470922 | 80887 | 5.82 |
| `compress/flate.bitLength` | 19 | 23.63 | 24.13 | 0.98 | 14.92 | 14.70 | 1.01 | 132.5 | 137.2 | 0.97 |
| `compress/flate.bitLength` | 30 | 28.82 | 29.06 | 0.99 | 22.66 | 22.36 | 1.01 | 199.1 | 203.3 | 0.98 |
| `compress/flate.bitLength` | 128 | 93.83 | 60.24 | 1.56 | 95.53 | 35.71 | 2.68 | 790.5 | 235.1 | 3.36 |
| `compress/flate.bitLength` | 286 | 190.2 | 115.8 | 1.64 | 203.4 | 74.81 | 2.72 | 1739 | 510.6 | 3.41 |
| `compress/flate.canEncodeLen` | 19 | 26.30 | 26.64 | 0.99 | 16.85 | 17.59 | 0.96 | 180.5 | 185.7 | 0.97 |
| `compress/flate.canEncodeLen` | 30 | 33.61 | 33.79 | 0.99 | 26.56 | 25.44 | 1.04 | 273.5 | 277.7 | 0.98 |
| `compress/flate.canEncodeLen` | 128 | 107.1 | 66.30 | 1.62 | 103.8 | 50.71 | 2.05 | 1104 | 317.0 | 3.48 |
| `compress/flate.canEncodeLen` | 286 | 221.5 | 131.3 | 1.69 | 216.9 | 108.9 | 1.99 | 2432 | 683.7 | 3.56 |
| `compress/flate.canReuse` | tables | 210.1 | 83.58 | 2.51 | 146.2 | 36.58 | 4.00 | 1867 | 538.9 | 3.46 |
| `compress/flate.tokens.EstimatedBits` | tables | 824.6 | 450.3 | 1.83 | 753.4 | 420.2 | 1.79 | 12793 | 4535 | 2.82 |
| `compress/flate.shiftTable` | 64 | 21.35 | 25.09 | 0.85 | 5.266 | 8.540 | 0.62 | 83.14 | 86.77 | 0.96 |
| `compress/flate.shiftTable` | 1024 | 149.6 | 155.3 | 0.96 | 26.46 | 31.05 | 0.85 | 1107 | 1119 | 0.99 |
| `compress/flate.shiftTable` | 4096 | 546.2 | 90.96 | 6.00 | 101.2 | 63.09 | 1.60 | 4358 | 1101 | 3.96 |
| `compress/flate.shiftTable` | 65536 | 8769 | 1377 | 6.37 | 1502 | 1336 | 1.12 | 70930 | 17269 | 4.11 |
| `compress/flate.shiftTable` | 131072 | 17399 | 2727 | 6.38 | 2984 | 2651 | 1.13 | 144672 | 34991 | 4.13 |
| `compress/flate.shiftPairTable` | 64 | 22.32 | 26.15 | 0.85 | 6.214 | 9.033 | 0.69 | 67.73 | 69.74 | 0.97 |
| `compress/flate.shiftPairTable` | 1024 | 111.5 | 114.4 | 0.97 | 47.20 | 51.91 | 0.91 | 882.1 | 903.8 | 0.98 |
| `compress/flate.shiftPairTable` | 4096 | 382.5 | 388.0 | 0.99 | 177.9 | 190.7 | 0.93 | 3576 | 3591 | 1.00 |
| `compress/flate.shiftPairTable` | 65536 | 5974 | 1199 | 4.98 | 2724 | 1120 | 2.43 | 56731 | 21165 | 2.68 |
| `compress/flate.shiftPairTable` | 131072 | 11875 | 2367 | 5.02 | 5431 | 2319 | 2.34 | 115857 | 43186 | 2.68 |
| `compress/flate.shiftChain` | 64 | 24.98 | 27.76 | 0.90 | 5.026 | 8.722 | 0.58 | 112.7 | 117.3 | 0.96 |
| `compress/flate.shiftChain` | 1024 | 172.5 | 175.8 | 0.98 | 26.14 | 30.76 | 0.85 | 1506 | 1511 | 1.00 |
| `compress/flate.shiftChain` | 4096 | 644.7 | 72.09 | 8.94 | 101.0 | 58.13 | 1.74 | 5941 | 881.5 | 6.74 |
| `compress/flate.shiftChain` | 65536 | 10140 | 1196 | 8.48 | 1552 | 1214 | 1.28 | 96415 | 13818 | 6.98 |
| `compress/flate.shiftChain` | 131072 | 20208 | 1576 | 12.82 | 3070 | 1594 | 1.93 | 197572 | 28025 | 7.05 |

A whole `Writer`, which is what the versions are for: 200000 bytes of text (sixteen words and some other bytes), ms, with `-no-simd` and with the vectors, the least of 15 runs of 100ms, load 25 to 35. `-no-simd` turns off the vectors of every package, and of this one almost all the time is its own.

| level | gcc | clang | native |
|---|---|---|---|
| -2 (Huffman only) | 1.42, 1.41 | 0.63, 0.61 | 6.06, 5.88 |
| 1 | 2.58, 1.94 | 1.40, 1.36 | 8.48, 7.73 |
| 6 | 7.45, 5.56 | 3.08, 3.05 | 19.4, 18.1 |
| 9 | 57.7, 50.0 | 45.9, 47.3 | 143, 131 |

What the rows say:

- `matchLen` below 64 bytes is slower than the ported code in some rows, through clang by at most 4 ns (7 become 11 for 16 bytes) and natively by at most 9 (73 become 81 for 8 bytes, which is met only at the end of a block; `differ-3`, the usual call, goes from 57 to 60). The first 8 bytes are compared as before; what costs is the size of the function.
- `bulkHash4` of 64 bytes through gcc is 1.38 here and 1.5 to 1.9 in other runs. Below 32 bytes the callers take `bulkHash4Generic`, so the 8 and 16 byte rows are not what a program does: they are the price of one more call in the benchmark, up to 4 ns.
- `bitLength` and `canEncodeLen` take the vectors from 128 symbols, which only the table of the literals has (257 to 286). At 64 symbols `canEncodeLen` was 1.3 to 1.4 times as fast through gcc and clang and `bitLength` 1.5 through gcc, and at 32 neither was more than 1.1 times as fast through gcc. The tables of the offsets (30) and of the code lengths (19) take the ported loop.
- The tables are moved down with vectors from 1024 entries on, and a compressor has 32768 and more. Shorter ones take the ported loop, after one test that costs up to 4 ns.
- **Where the rule is missed.** Through clang, which makes vectors of the ported loop itself, `shiftTable` is 1.1 times as fast at the size of the tables and `shiftChain` 1.3 to 1.9; `shiftPairTable` 2.3. Through gcc they are 5 to 13 times as fast and natively 2.7 to 7, so they stay (`docs/QUESTIONS.md`). All three run rarely: the tables of the levels 1 to 6 are moved once in 2 GB of input, the chains of the levels 7 to 9 once in 256 MB.

With AVX2 and without it (turned off in the source), ns at 65536 bytes, without and with. The load was 44 in the run without and 19 in the run with.

| function | gcc | clang | native |
|---|---|---|---|
| `matchLen` | 6660, 1642 | 7406, 1597 | 34624, 11337 |
| `bulkHash4` | 15592, 7133 | 15640, 6113 | 172994, 81385 |
| `shiftTable` | 3094, 1378 | 2983, 1327 | 39899, 17063 |
| `shiftPairTable` | 5322, 1193 | 5679, 1153 | 47097, 21220 |
| `shiftChain` | 2810, 1203 | 3415, 1220 | 37462, 13770 |

`canReuse`, `bitLength`, `canEncodeLen` and `EstimatedBits` have no version with AVX2: they run once in a block over at most 286 counts.

`bulkHash4AVX2` first made its vector of 32 bytes with `simd.Join` of two loads of 16. Through gcc that was no faster than the ported loop (60810 against 66315 ns at 65536 bytes): `Join` goes through memory there, and the load of 32 bytes waits for the two stores. It now takes one load and a permute.

### Tried and not kept

ns, ported and vectors, with a load average of 32 to 36.

**The copy of a match** in `writeCopy` and `tryWriteCopy`, 16 bytes at a time for a distance of 16 or more, against the built-in `copy`. A case is the length at a distance of 4096; `near-N` has a distance of 16.

| case | gcc | clang | native |
|---|---|---|---|
| 8 | 6.75, 8.90 | 7.06, 8.60 | 21.7, 26.9 |
| 64 | 6.45, 12.0 | 6.76, 11.4 | 22.3, 45.1 |
| 1024 | 13.8, 75.5 | 14.1, 73.3 | 41.4, 378 |
| near-64 | 14.5, 12.9 | 14.7, 12.5 | 53.6, 45.2 |
| near-1024 | 32.2, 179 | 32.8, 178 | 124, 379 |

**`histogram`** with four tables that vectors add up, so that equal bytes do not wait for each other. A case is bytes of text; `run-N` is one byte again and again.

| case | gcc | clang | native |
|---|---|---|---|
| 64 | 47.7, 87.4 | 41.6, 83.2 | 202, 735 |
| 1024 | 546, 770 | 660, 757 | 3022, 5742 |
| 65536 | 42881, 47151 | 41414, 46478 | 188706, 343936 |
| run-65536 | 131964, 40619 | 136354, 40064 | 197412, 344350 |

It is 3 times as fast for a run of one byte and slower for text, and natively slower for both.

**`extraBitSize`**, 8 counts at a time against a table of 32-bit numbers: gcc 17.8, 33.0; clang 24.0, 15.6; native 170, 110.

**The look for a stored block** in `writeBlockHuff`, with vectors of two 64-bit floats: gcc 366, 251; clang 424, 170; native 1193, 1234. It runs once in a block and takes a part in a thousand of its time or less.

**`bitLengthRaw`**, the bits that the bytes of a match need as literals: one look-up in a table of 256 lengths for every byte, where `Lookup` has 16. The version looked each 16 bytes up in 16 rows and kept what the upper half of a byte chose. A case is bytes; load 12 to 38. At the levels 7 to 9 it is called with the 4 to 258 bytes of a match.

| case | gcc | clang | native |
|---|---|---|---|
| 8 | 20.9, 317 | 16.8, 83.2 | 118, 2682 |
| 64 | 84.9, 1822 | 102, 1526 | 699, 4851 |
| 1024 | 1105, 23658 | 1595, 23743 | 11039, 39754 |

## Cryptography and `hash/crc32` (step 25.9)

The versions of step 25.9, each against the ported code. The benchmarks are in the `simd_test.vare` of each package. Where the version is chosen at each call by what the processor has, the column "ported" is the same function with the instructions hidden (`cpu.Hide`), which is what a processor without them runs.

Measured on: AMD Ryzen 9 6900HX with Radeon Graphics, sixteen processors shared with test suites and other work. Each number is the least of 5 runs of 30ms each or more. The load average of the last minute was between 1 and 44 while they ran; the rows near the mark were measured again below 10.

| function | size | gcc: ported, ns | SIMD, ns | times as fast | clang: ported, ns | SIMD, ns | times as fast | native: ported, ns | SIMD, ns | times as fast |
|---|---|---|---|---|---|---|---|---|---|---|
| `crypto/internal/subtle.ConstantTimeCompare` | 8 | 17.67 | 17.80 | 0.99 | 10.19 | 7.590 | 1.34 | 40.29 | 40.95 | 0.98 |
| `crypto/internal/subtle.ConstantTimeCompare` | 64 | 42.08 | 24.21 | 1.74 | 32.34 | 9.574 | 3.38 | 228.9 | 77.73 | 2.94 |
| `crypto/internal/subtle.ConstantTimeCompare` | 512 | 240.8 | 36.30 | 6.63 | 237.7 | 25.35 | 9.38 | 1713 | 247.2 | 6.93 |
| `crypto/internal/subtle.ConstantTimeCompare` | 1024 | 466.9 | 53.56 | 8.72 | 469.7 | 42.42 | 11.07 | 3403 | 441.6 | 7.71 |
| `crypto/internal/subtle.ConstantTimeCompare` | 65536 | 28264 | 2231 | 12.67 | 28663 | 2221 | 12.91 | 233718 | 25474 | 9.17 |
| `crypto/internal/subtle.ConstantTimeCopy` | 8 | 17.79 | 18.63 | 0.95 | 8.842 | 8.985 | 0.98 | 44.21 | 46.43 | 0.95 |
| `crypto/internal/subtle.ConstantTimeCopy` | 64 | 57.30 | 23.79 | 2.41 | 52.46 | 9.225 | 5.69 | 302.6 | 76.49 | 3.96 |
| `crypto/internal/subtle.ConstantTimeCopy` | 512 | 337.2 | 38.15 | 8.84 | 329.4 | 31.15 | 10.57 | 2303 | 294.0 | 7.83 |
| `crypto/internal/subtle.ConstantTimeCopy` | 1024 | 656.5 | 58.59 | 11.20 | 646.1 | 61.41 | 10.52 | 4593 | 525.7 | 8.74 |
| `crypto/internal/subtle.ConstantTimeCopy` | 65536 | 40915 | 2549 | 16.05 | 40952 | 3162 | 12.95 | 294950 | 29499 | 10.00 |
| `crypto/internal/poly1305.Sum` | 8 | 74.60 | 75.59 | 0.99 | 61.93 | 61.80 | 1.00 | 448.5 | 448.3 | 1.00 |
| `crypto/internal/poly1305.Sum` | 64 | 139.9 | 140.3 | 1.00 | 102.8 | 102.8 | 1.00 | 1032 | 1034 | 1.00 |
| `crypto/internal/poly1305.Sum` | 256 | 377.0 | 377.3 | 1.00 | 265.2 | 265.1 | 1.00 | 3502 | 3511 | 1.00 |
| `crypto/internal/poly1305.Sum` | 512 | 695.0 | 443.8 | 1.57 | 481.5 | 280.2 | 1.72 | 6799 | 1110 | 6.13 |
| `crypto/internal/poly1305.Sum` | 1024 | 2620 | 862.8 | 3.04 | 1507 | 702.9 | 2.14 | 18047 | 2203 | 8.19 |
| `crypto/internal/poly1305.Sum` | 65536 | 176249 | 35668 | 4.94 | 103836 | 35337 | 2.94 | 1173681 | 99037 | 11.85 |
| `crypto/internal/aes.Encrypt` | 16 | 85.64 | 35.03 | 2.44 | 71.38 | 32.47 | 2.20 | 527.4 | 98.99 | 5.33 |
| `crypto/internal/aes.Encrypt` | 64 | 325.8 | 130.5 | 2.50 | 272.1 | 117.2 | 2.32 | 2101 | 366.0 | 5.74 |
| `crypto/internal/aes.Encrypt` | 1024 | 5127 | 2022 | 2.54 | 4291 | 1817 | 2.36 | 33083 | 5692 | 5.81 |
| `crypto/internal/aes.Encrypt` | 65536 | 328158 | 131628 | 2.49 | 274266 | 116440 | 2.36 | 2147918 | 363967 | 5.90 |
| `crypto/internal/aes.Decrypt` | 16 | 85.91 | 35.28 | 2.44 | 73.86 | 32.06 | 2.30 | 511.3 | 99.70 | 5.13 |
| `crypto/internal/aes.Decrypt` | 64 | 325.0 | 130.1 | 2.50 | 281.7 | 116.8 | 2.41 | 2017 | 372.8 | 5.41 |
| `crypto/internal/aes.Decrypt` | 1024 | 5122 | 2015 | 2.54 | 4442 | 1816 | 2.45 | 31997 | 5828 | 5.49 |
| `crypto/internal/aes.Decrypt` | 65536 | 327554 | 130058 | 2.52 | 285161 | 116100 | 2.46 | 2059463 | 372083 | 5.53 |
| `crypto/internal/aes.CTR` | 16 | 235.1 | 122.2 | 1.92 | 149.6 | 75.75 | 1.97 | 940.7 | 407.1 | 2.31 |
| `crypto/internal/aes.CTR` | 64 | 526.1 | 160.2 | 3.28 | 347.8 | 76.64 | 4.54 | 2598 | 504.6 | 5.15 |
| `crypto/internal/aes.CTR` | 1024 | 6805 | 927.4 | 7.34 | 4615 | 335.2 | 13.77 | 36499 | 3852 | 9.48 |
| `crypto/internal/aes.CTR` | 65536 | 428631 | 54505 | 7.86 | 292059 | 18570 | 15.73 | 2326043 | 233503 | 9.96 |
| `crypto/internal/aes.CBCEncrypt` | 16 | 220.3 | 122.0 | 1.81 | 172.1 | 97.88 | 1.76 | 819.7 | 297.4 | 2.76 |
| `crypto/internal/aes.CBCEncrypt` | 64 | 574.8 | 161.4 | 3.56 | 438.5 | 136.9 | 3.20 | 2613 | 459.2 | 5.69 |
| `crypto/internal/aes.CBCEncrypt` | 1024 | 7702 | 936.1 | 8.23 | 5745 | 911.7 | 6.30 | 38044 | 3669 | 10.37 |
| `crypto/internal/aes.CBCEncrypt` | 65536 | 485328 | 53135 | 9.13 | 363210 | 53023 | 6.85 | 2422343 | 218709 | 11.08 |
| `crypto/internal/aes.CBCDecrypt` | 16 | 216.6 | 122.5 | 1.77 | 170.7 | 95.71 | 1.78 | 819.3 | 306.5 | 2.67 |
| `crypto/internal/aes.CBCDecrypt` | 64 | 576.2 | 124.3 | 4.64 | 443.6 | 97.01 | 4.57 | 2595 | 329.2 | 7.88 |
| `crypto/internal/aes.CBCDecrypt` | 1024 | 7770 | 246.3 | 31.55 | 5898 | 200.5 | 29.42 | 37706 | 1296 | 29.09 |
| `crypto/internal/aes.CBCDecrypt` | 65536 | 491911 | 8273 | 59.46 | 372685 | 7355 | 50.67 | 2402280 | 65761 | 36.53 |
| `crypto/internal/aes.ExpandKey` | AES-128 | 236.2 | 187.6 | 1.26 | 236.8 | 186.7 | 1.27 | 1505 | 960.6 | 1.57 |
| `crypto/internal/aes.ExpandKey` | AES-256 | 294.4 | 214.7 | 1.37 | 384.3 | 312.8 | 1.23 | 1937 | 1185 | 1.63 |
| `crypto/internal/aes/gcm.GHASH` | 8 | 122.1 | 52.76 | 2.31 | 125.2 | 49.18 | 2.55 | 510.1 | 153.1 | 3.33 |
| `crypto/internal/aes/gcm.GHASH` | 64 | 382.2 | 72.16 | 5.30 | 384.1 | 55.64 | 6.90 | 1354 | 290.1 | 4.67 |
| `crypto/internal/aes/gcm.GHASH` | 1024 | 5399 | 288.1 | 18.74 | 5220 | 265.1 | 19.69 | 18143 | 1641 | 11.06 |
| `crypto/internal/aes/gcm.GHASH` | 65536 | 341161 | 15210 | 22.43 | 330043 | 14543 | 22.69 | 1142543 | 89976 | 12.70 |
| `crypto/internal/aes/gcm.Seal` | 8 | 685.6 | 287.7 | 2.38 | 585.9 | 235.9 | 2.48 | 3395 | 1041 | 3.26 |
| `crypto/internal/aes/gcm.Seal` | 64 | 1344 | 323.9 | 4.15 | 1111 | 250.5 | 4.44 | 6641 | 1324 | 5.02 |
| `crypto/internal/aes/gcm.Seal` | 1024 | 14272 | 633.9 | 22.51 | 11366 | 559.6 | 20.31 | 67152 | 3637 | 18.46 |
| `crypto/internal/aes/gcm.Seal` | 65536 | 887101 | 23428 | 37.86 | 699700 | 22249 | 31.45 | 4134135 | 168867 | 24.48 |
| `hash/crc32.IEEE` | 8 | 34.79 | 34.97 | 0.99 | 33.93 | 33.95 | 1.00 | 65.79 | 66.17 | 0.99 |
| `hash/crc32.IEEE` | 64 | 136.4 | 33.64 | 4.05 | 60.94 | 36.74 | 1.66 | 273.0 | 136.8 | 2.00 |
| `hash/crc32.IEEE` | 1024 | 1767 | 91.86 | 19.24 | 498.1 | 95.84 | 5.20 | 3396 | 655.5 | 5.18 |
| `hash/crc32.IEEE` | 65536 | 111350 | 5064 | 21.99 | 29947 | 5071 | 5.91 | 212939 | 35172 | 6.05 |
| `hash/crc32.Castagnoli` | 8 | 43.52 | 43.59 | 1.00 | 37.02 | 37.02 | 1.00 | 72.68 | 72.34 | 1.00 |
| `hash/crc32.Castagnoli` | 64 | 145.4 | 43.36 | 3.35 | 64.26 | 40.61 | 1.58 | 274.8 | 143.1 | 1.92 |
| `hash/crc32.Castagnoli` | 1024 | 1784 | 101.8 | 17.52 | 501.6 | 98.41 | 5.10 | 3422 | 650.1 | 5.26 |
| `hash/crc32.Castagnoli` | 65536 | 111990 | 5081 | 22.04 | 29922 | 5072 | 5.90 | 213120 | 35123 | 6.07 |
| `crypto/sha1.Sum` | 8 | 231.6 | 92.38 | 2.51 | 225.3 | 91.16 | 2.47 | 1326 | 350.5 | 3.78 |
| `crypto/sha1.Sum` | 64 | 418.8 | 139.5 | 3.00 | 395.6 | 134.9 | 2.93 | 2418 | 463.0 | 5.22 |
| `crypto/sha1.Sum` | 1024 | 3112 | 698.1 | 4.46 | 2922 | 693.0 | 4.22 | 18736 | 2316 | 8.09 |
| `crypto/sha1.Sum` | 65536 | 183786 | 38307 | 4.80 | 172437 | 38179 | 4.52 | 1113850 | 126289 | 8.82 |
| `crypto/sha256.Sum256` | 8 | 386.9 | 140.1 | 2.76 | 339.6 | 115.0 | 2.95 | 1746 | 552.6 | 3.16 |
| `crypto/sha256.Sum256` | 64 | 683.7 | 188.0 | 3.64 | 608.8 | 156.9 | 3.88 | 3136 | 703.0 | 4.46 |
| `crypto/sha256.Sum256` | 1024 | 5082 | 784.7 | 6.48 | 4650 | 753.7 | 6.17 | 23958 | 3278 | 7.31 |
| `crypto/sha256.Sum256` | 65536 | 299490 | 40870 | 7.33 | 275249 | 40817 | 6.74 | 1423562 | 174032 | 8.18 |
| `crypto/internal/subtle.XORBytes` | 8 | 57.35 | 56.95 | 1.01 | 19.86 | 20.27 | 0.98 | 95.29 | 107.7 | 0.88 |
| `crypto/internal/subtle.XORBytes` | 64 | 62.42 | 62.58 | 1.00 | 31.17 | 30.05 | 1.04 | 180.3 | 190.4 | 0.95 |
| `crypto/internal/subtle.XORBytes` | 512 | 103.2 | 103.4 | 1.00 | 81.84 | 81.53 | 1.00 | 812.6 | 823.1 | 0.99 |
| `crypto/internal/subtle.XORBytes` | 1024 | 159.0 | 93.53 | 1.70 | 146.5 | 57.53 | 2.55 | 1521 | 653.4 | 2.33 |
| `crypto/internal/subtle.XORBytes` | 65536 | 6371 | 2663 | 2.39 | 7599 | 2657 | 2.86 | 96332 | 34795 | 2.77 |
| `crypto/chacha20.XORKeyStream` | 8 | 517.6 | 525.1 | 0.99 | 146.0 | 147.8 | 0.99 | 1664 | 1665 | 1.00 |
| `crypto/chacha20.XORKeyStream` | 64 | 514.2 | 521.5 | 0.99 | 143.0 | 144.6 | 0.99 | 1638 | 1647 | 0.99 |
| `crypto/chacha20.XORKeyStream` | 128 | 991.7 | 998.1 | 0.99 | 268.2 | 269.4 | 1.00 | 3199 | 3190 | 1.00 |
| `crypto/chacha20.XORKeyStream` | 192 | 1470 | 1475 | 1.00 | 394.3 | 396.0 | 1.00 | 4746 | 4736 | 1.00 |
| `crypto/chacha20.XORKeyStream` | 256 | 1951 | 302.2 | 6.46 | 518.5 | 243.6 | 2.13 | 6305 | 2853 | 2.21 |
| `crypto/chacha20.XORKeyStream` | 512 | 3863 | 370.2 | 10.43 | 1022 | 221.6 | 4.61 | 12511 | 2123 | 5.89 |
| `crypto/chacha20.XORKeyStream` | 1024 | 7694 | 597.3 | 12.88 | 2030 | 401.0 | 5.06 | 24896 | 4090 | 6.09 |
| `crypto/chacha20.XORKeyStream` | 65536 | 489231 | 29093 | 16.82 | 129040 | 23009 | 5.61 | 1587747 | 252108 | 6.30 |

A case is the number of bytes. `ExpandKey` has the size of the key in its place, and the rows of AES count whole blocks.

The lengths from which a version is taken; below, the ported code runs: `XORBytes` 1024, `ConstantTimeCompare` and `ConstantTimeCopy` 32, ChaCha20 256, Poly1305 512, GHASH and AES from one block, `hash/crc32` 64.

### Where a row of step 25.9 is not 1.5 times as fast

From 64 bytes on, no row of a version that has begun is below the mark. Below 64 bytes, and below the length where a version begins, both columns run the ported code after a comparison: they differ by the noise of the runs, but `XORBytes` natively at 8 bytes, which is 12 ns of 95 slower, and `ConstantTimeCopy`, 1 to 2 ns.

- `XORBytes` begins at 1024 bytes. gcc makes vectors of the ported loop of words itself: with 16 bytes at a time the version was 1.0 to 1.2 times as fast at 64 and 128 bytes and 1.5 at 256 (gcc, 20.6 and 17.3 ns, 24.2 and 19.9, 35.8 and 23.6), and at 256 with the checks of `XORBytes` around both 1.2. With the checks around both it was 1.41 times as fast at 512 bytes through gcc (104 and 74 ns, measured twice), and 1.7 at 1024.
- ChaCha20 has one block at 64 bytes and nothing to do side by side. At 192 bytes, three blocks made with a fourth that is thrown away were 1.47 times as fast with clang (394 and 267 ns), and 4.5 and 1.6 with gcc and natively.
- Poly1305 first works out r², r³ and r⁴: at 256 bytes it was 1.1 times as fast through gcc and 1.4 through clang (379 and 341 ns, 266 and 190).

`ExpandKey` is 1.2 to 1.6 times as fast. Its keys are of 16 to 32 bytes, below the 64 of the rule, and the version is what makes the schedule constant in time.

### Step 25.9: with AVX2

ChaCha20 takes 8 blocks from 512 bytes on. ns for 65536 bytes, four blocks and eight: gcc 93959, 29493; clang 51317, 23015; native 693073, 253102 (load 7).

Poly1305 has its version with AVX2 only. The loop of four lanes in two vectors of 16 bytes, without it, was measured on its own against `updateGeneric`, ns for 1024 and 65536 bytes (load 9):

| | gcc | clang | native |
|---|---|---|---|
| ported | 1457, 93129 | 791.6, 50592 | 13119, 840644 |
| two vectors of SSE2 | 922.8, 50240 | 711.0, 45123 | 1673, 105704 |
| AVX2 | 472.9, 23013 | 389.4, 24409 | 1474, 93358 |

With SSE2 it is 1.1 times as fast through clang, so there is none.

`XORBytes` had a version with 32 bytes in a vector too: through gcc it was slower than 16 at 64 and 1024 bytes (97.9 and 20.7 ns, 117.5 and 50.9) and gained little at 65536 (2474 and 2440), so it was deleted.

`crypto/internal/sha256` asks nothing of AVX2: with the SHA instructions it works in vectors of 16 bytes.

### Step 25.9: tried and not kept

**The schedule of SHA-512 with vectors**, 2 words at a time (SSSE3) or 4 (AVX2), and the rounds as ported. ns, ported and vectors (load 1 to 9):

| bytes | gcc | clang | native |
|---|---|---|---|
| 128, SSSE3 | 415.3, 421.6 | 362.5, 344.7 | 1897, 1796 |
| 65536, SSSE3 | 207996, 213240 | 180425, 169524 | 940460, 852993 |
| 128, AVX2 | 415.8, 374.4 | 363.1, 383.0 | 1893, 1602 |
| 65536, AVX2 | 208422, 182252 | 180318, 194146 | 940647, 765070 |

The rounds alone, with the words given, are 1.6 to 2.0 times as fast as the whole (65536 bytes: gcc 219671 and 113691, clang 179993 and 110318, native 939267 and 464542), so half of the time is the schedule, and vectors did not make it much faster: two words need two words that were just made, and the rotations are two shifts and an or.

**The quarter round of ChaCha20 as a function** of four vectors: through gcc the version with AVX2 was then slower than the one with SSE2 (65536 bytes: 107634 and 93959), and natively both were 2.5 to 3 times slower than written out.

### Step 25.9: without a version

- **SHA-1 and SHA-256 without the SHA instructions** run the ported code. A schedule with vectors as Go's AVX2 versions have it was not written: the schedule of SHA-512, which is the same work on words twice as wide, gave at most 1.23 times.
- **MD5** (`crypto/md5`): each of its 64 steps needs the one before, and there is no schedule. Vectors help only several digests at once, which the package has no function for.
- **The permutation of SHA-3** (`keccakF1600Generic`): its 25 words of 64 bits are each rotated by a count of their own, and `simd` shifts all elements of a vector by one count. Four states at once would gain, which the package has no function for.
- **`ConstantTimeLessOrEqBytes`**: the borrow of a subtraction goes from each word to the next.
- **`simpleUpdate` of `hash/crc32`**, for other polynomials than IEEE and Castagnoli: it is given a table and not the constants of the folding, which would be made at each call, some 1,000 steps of a shift register, the work of 1,000 bytes of the ported loop. `simplePopulateTable` and `slicingPopulateTable` run once for a table; `hasMagic` compares 4 bytes.
