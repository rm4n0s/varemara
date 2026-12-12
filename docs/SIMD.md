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

## Without a version

`IndexRabinKarp`, `LastIndexRabinKarp`, `hashStr` and `hashStrRev` of `internal/bytealg` are rolling hashes: each step needs the result of the one before. `same`, which looks at a place where the hashes are equal, was not tried: it runs once for a match, over a type that is a string or a slice.
