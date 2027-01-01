# SIMD in the library

The functions of the library that have a SIMD version ([SPEC §17.4](SPEC.md)), each measured against the code that was ported from Go, with gcc, clang and the native backend. `scripts/bench-simd.sh` writes the table.

**All numbers in this document are of x86-64.** On arm64 the versions run with NEON, natively and through C, from the same lengths, and the tests compare each with the ported code there too. Nothing was measured there: the machine of step 36.7 has no arm64 processor, and the times of an emulator say nothing. Whether a version begins at another length there, or stays at all, is open ([QUESTIONS](QUESTIONS.md), 1409).

The versions have a cost that is not in the tables, in the time and the size of a build: a program that imports `fmt` and `strings` compiles in 0.31 s natively where it took 0.28 s before them, and in 3.72 s with gcc and `-release` where it took 2.76 s; its native executable has 369 KB where it had 288.

A SIMD version stays only when it is at least 1.5 times as fast as the ported code from 64 bytes on, and not slower below. What was tried and did not get there is listed under the table, with its numbers.

## What step 25.10 measured again

Step 25.10 measured every row of this document again but those of cryptography and `hash/crc32`, which step 25.9 measured at a low load. The program of tests of each package was built once with each compiler, on an AMD Ryzen 9 6900HX with Radeon Graphics of sixteen processors, and the three were run in turns; each number is the least of 7 runs of 20ms. Other work ran on the machine: the load average of the last minute was 43 at the start of the first round and between 1.2 and 1.7 in the last three, so that every row has runs on a quiet machine. The rows that decided something were measured again, 7 to 15 runs each, at a load of 1 to 4. A load that a section below names is that of measurements beside the tables, which were not made again.

### What the rule changed

The older measurements were made under loads up to 40 and more. At a low load these did not reach the rule, and where a version starts was moved, or the version deleted. The figures are times as fast as the ported code, with gcc, clang and the native backend, at the length that decided.

| function | began at | begins at now | what decided |
|---|---|---|---|
| `Count` of `internal/bytealg` | 16 bytes | 256 | gcc: 0.86 at 16 bytes, 1.31 at 64, 1.28 at 128 |
| `utf8.ValidString` | 128 bytes | 256 | gcc: 1.42 at 128 |
| `escape` of `net/url` | 16 bytes | 256 | gcc: 1.06 at 64 bytes, 1.11 at 128 |
| `html.EscapeString` | any length | 128 | clang: 1.49 at 64 |
| `strings.Fields` | 64 bytes | 128 | clang: 1.48 at 64 |
| `bulkHash4` of `compress/flate` | 32 bytes | 128 | gcc: 1.42 at 64 |
| `update` of `hash/adler32` | 64 bytes | 128 | gcc: 1.46 |
| `decode` of `encoding/hex` | 64 characters | 128 | gcc: 1.42 |
| `stringEnd` of `encoding/json` | after 8 bytes | after 7 | gcc: 1.49 for a string of 64 bytes, 1.50 now |
| `shiftTable` of `compress/flate` | 1024 entries | deleted | clang: 1.43 at the sizes of the tables |
| `shiftChain` of `compress/flate` | 1024 entries | deleted | clang: 1.37 to 1.59 at 65536 bytes, 1.41 to 2.36 at 131072, by where the table lies |

Versions of step 25.10 itself:

| function | began at | begins at now | what decided |
|---|---|---|---|
| `Encode` of `encoding/base32` | 64 bytes | 128 | gcc: 1.34 |
| `update` of `hash/crc64` | 64 bytes | 128 | clang: 1.29, native: 1.37 |
| `removeSpacesAndTabs` of `encoding/pem` | 64 bytes | 128 | gcc: 1.37 |
| `match` of `textSig`, `net/http/internal` | 128 bytes | 256 | gcc: 1.49 |
| the header value of `net/textproto` | 64 bytes | 128 | gcc: 1.45 |
| `QuoteMeta` of `regexp` | 64 bytes | 128 | clang: 1.42 |
| `BitString.RightAlign` of `encoding/asn1` | 64 bytes | deleted | clang: 0.43 |
| `Read` of the `Reader` of `mime/quotedprintable` | runs of 16 bytes | deleted | gcc: 1.23, clang: 1.20 at 64 |

### What is still below the mark

- `Compare` of 1024 bytes and more that differ in the 9th (`differ-early`): 0.76 with gcc. Go's loop is done after 9 steps.
- `Index` where the first and the last byte of the needle match at every place (`often-N`): 0.68 to 1.00, the same search of Rabin and Karp after a look that is lost.
- `ScanWhileIndented` of `encoding/json`, the white space of a whole indented document: 1.16, 1.22 and 1.18. It is many runs of a few bytes. The rule counts the bytes of a run here: a run of 64 bytes and more is 1.5 times as fast and more (the rows of `ScanWhile`), and no run is slower.
- The cases `often-N` of step 25.5 and `SplitLong`, data full of what ends a run or without it: there is nothing to skip.
- `ToValidUTF8` of text that is not ASCII (`Greek`), 0.83 to 0.94 at 64 and 128 bytes, and `utf16` with pairs: the look for ASCII is lost.
- `Read` of the `DotReader` of `net/textproto` natively, at 128 bytes of lines of 76: 1.37 (1.51 and 1.53 through C; 1.9 to 2.2 at 256).

### Short calls, against 0.5.1

What a call on a few bytes costs a program: public functions as they are now and as they were in 0.5.1, the release before the vectors, each built with the compiler of its time. ns for one call, the least of 10 runs in turns through gcc and clang and of 2 natively, at a load average of 16 to 33, so that single figures can be a few ns off and two that differ by less than that are the same. Measured after the review of M25.

| function | data, bytes | gcc: 0.5.1, now | clang: 0.5.1, now | native: 0.5.1, now |
|---|---|---|---|---|
| `bytes.IndexByte` | found at 3 of 64 | 3.6, 3.2 | 4.0, 2.2 | 16.8, 12.9 |
| `strings.IndexByte` | found at 3 of 64 | 4.0, 6.4 | 4.0, 2.7 | 19.5, 18.1 |
| `strings.Index` | one byte, found at 3 of 64 | 11.5, 11.4 | 4.4, 8.7 | 33.2, 33.8 |
| `strings.Cut` | found at 3 of 64 | 11.3, 13.1 | 5.7, 9.2 | 51.4, 54.2 |
| `bytes.IndexByte` | found at 12 of 64 | 8.4, 3.1 | 10.1, 2.3 | 33.1, 12.9 |
| `strings.IndexByte` | found at 12 of 64 | 10.1, 6.7 | 9.7, 2.9 | 36.8, 18.2 |
| `strings.Index` | one byte, found at 12 of 64 | 18.1, 12.0 | 9.9, 8.5 | 50.0, 33.8 |
| `strings.Cut` | found at 12 of 64 | 17.8, 13.2 | 10.7, 8.8 | 68.3, 54.2 |
| `bytes.IndexByte` | 16, not found | 14.5, 3.9 | 11.1, 3.0 | 39.6, 12.0 |
| `strings.IndexByte` | 64, not found | 50.5, 13.0 | 26.0, 11.7 | 141, 54.4 |
| `strings.Index` | 32, not found | 31.2, 25.8 | 32.6, 23.2 | 89.0, 66.4 |
| `bytes.Index` | 16, not found | 21.7, 50.8 | 31.3, 34.9 | 58.2, 68.7 |
| `bytes.EqualFold` | 16 | 34.8, 38.8 | 36.6, 34.5 | 74.7, 80.5 |
| `bytes.EqualFold` | 32 | 62.4, 65.5 | 64.7, 58.4 | 136, 139 |
| `bytes.EqualFold` | 64 | 125, 34.2 | 124, 33.8 | 242, 139 |
| `strings.EqualFold` | 64 | 116, 22.1 | 121, 20.7 | 209, 116 |
| `adler32.Checksum` | 8 | 13.9, 13.9 | 6.1, 8.0 | 38.3, 38.4 |
| `adler32.Checksum` | 64 | 34.0, 36.7 | 34.0, 33.5 | 256, 256 |
| `slices.Compare` | 8 | 10.6, 15.0 | 5.0, 9.8 | 153, 152 |
| `bytes.Split` | 8 | 65.0, 87.8 | 57.7, 60.2 | 169, 151 |
| `strings.Split` | 16 | 95.7, 106 | 64.3, 80.5 | 274, 274 |
| `strings.Split` | 32 | 162, 141 | 116, 117 | 481, 481 |
| `bytes.ToUpper` | 8 | 43.4, 41.5 | 32.0, 33.5 | 139, 146 |
| `bytes.Fields` | 8 | 47.0, 45.6 | 45.8, 44.0 | 143, 142 |
| `bytes.ToValidUTF8` | 8 | 45.4, 48.1 | 33.4, 38.6 | 110, 115 |
| `utf16.Encode` and `Decode` | 8 | 100, 101 | 92.8, 103 | 296, 316 |
| `strconv.Unquote` | 16 | 106, 58.8 | 99.0, 74.1 | 373, 322 |
| `url.QueryUnescape` | 16 | 99.2, 102 | 106, 113 | 332, 301 |
| `hex.EncodeToString` | 8 | 36.0, 36.4 | 28.9, 34.9 | 119, 120 |

**Slower than in 0.5.1, by more than the noise:**

- `bytes.Index` of fewer places than a vector has (16 bytes and a needle of 2): through gcc 22 to 51 ns, natively 58 to 69, through clang 31 to 35. 0.5.1 had the loop in `bytes.Index`; now the ported search is two calls away, with two slices to pass.
- `bytes.Split` of 8 bytes through gcc, 65 to 88 ns.
- `slices.Compare` of 8 bytes, 11 to 15 ns through gcc and 5 to 10 through clang.
- `strings.Split` of 16 bytes, 96 to 106 ns through gcc and 64 to 81 through clang.
- Through clang: `strings.Index` of one byte and `strings.Cut` that find at 3 (4.4 to 8.7 and 5.7 to 9.2 ns), `utf16.Encode` and `Decode` of 8 (93 to 103), `hex.EncodeToString` of 8 bytes (29 to 35) and `bytes.ToValidUTF8` of 8 (33 to 39).
- `bytes.EqualFold` of 16 bytes through gcc, 35 to 39 ns.

A search for a byte compares its first 16 bytes before it calls anything, and the functions of longer data take a string (`std/internal/bytealg/indexbyte.vare`). Until the review of M25 a search that found its byte early took 7 ns through gcc and clang on a slice and 18 to 25 ns on a string, mostly a wait of the processor for a slice that had just been written to memory.

For the functions that are slower, no length where a version begins takes the cost away: the function has to choose, the ported code is then one call away, and a C compiler no longer writes a function that has grown into its caller. `utf8.Valid`, `ValidString` and `RuneCount` were not slower when step 25.10 measured them (17.5 and 17.0 ns, 14.5 and 14.5, 15.4 and 15.8 through gcc for 8 bytes): where a table below shows them slower than the function with the suffix `Generic`, that is how a C compiler writes that one into the benchmark. `docs/QUESTIONS.md` has the question.

## The table

Measured again in step 25.10 (see "What step 25.10 measured again"). The review of M25 measured again the rows of `IndexByte`, `LastIndexByte`, `Compare` and `Index` of `internal/bytealg`, and further down those of `hash/adler32` and of `EqualFold` of `bytes` and `strings`, whose code it changed, and added the rows `IndexByteFound` and `IndexByteStringFound`, a byte found at 3 and at 12 of 64: the least of 7 runs of 20ms, at a load average of about 20, so their times are higher than those of the rows around them; how many times as fast one is than the other is what to compare.

| function | size | gcc: ported, ns | SIMD, ns | times as fast | clang: ported, ns | SIMD, ns | times as fast | native: ported, ns | SIMD, ns | times as fast |
|---|---|---|---|---|---|---|---|---|---|---|
| `internal/bytealg.IndexByte` | 8 | 14.31 | 14.06 | 1.02 | 10.53 | 10.93 | 0.96 | 35.79 | 41.16 | 0.87 |
| `internal/bytealg.IndexByte` | 16 | 18.78 | 15.23 | 1.23 | 18.14 | 6.767 | 2.68 | 56.90 | 20.88 | 2.73 |
| `internal/bytealg.IndexByte` | 32 | 29.38 | 18.59 | 1.58 | 29.77 | 15.08 | 1.97 | 99.15 | 87.71 | 1.13 |
| `internal/bytealg.IndexByte` | 64 | 60.36 | 19.86 | 3.04 | 62.42 | 18.52 | 3.37 | 197.5 | 95.58 | 2.07 |
| `internal/bytealg.IndexByte` | 128 | 105.6 | 20.19 | 5.23 | 105.5 | 18.09 | 5.83 | 370.7 | 108.8 | 3.41 |
| `internal/bytealg.IndexByte` | 256 | 200.9 | 20.94 | 9.59 | 189.8 | 19.76 | 9.61 | 722.0 | 138.5 | 5.21 |
| `internal/bytealg.IndexByte` | 1024 | 763.1 | 35.63 | 21.42 | 733.4 | 30.79 | 23.82 | 2820 | 310.3 | 9.09 |
| `internal/bytealg.IndexByte` | 65536 | 46105 | 1340 | 34.41 | 47263 | 1041 | 45.40 | 177968 | 15049 | 11.83 |
| `internal/bytealg.IndexByteFound` | 3-of-64 | 13.19 | 15.04 | 0.88 | 6.559 | 6.078 | 1.08 | 25.45 | 20.19 | 1.26 |
| `internal/bytealg.IndexByteFound` | 12-of-64 | 15.97 | 14.99 | 1.07 | 13.61 | 6.082 | 2.24 | 50.48 | 20.02 | 2.52 |
| `internal/bytealg.IndexByteStringFound` | 3-of-64 | 12.93 | 16.62 | 0.78 | 6.071 | 6.163 | 0.99 | 41.79 | 45.68 | 0.91 |
| `internal/bytealg.IndexByteStringFound` | 12-of-64 | 16.46 | 16.59 | 0.99 | 12.45 | 6.042 | 2.06 | 78.99 | 45.52 | 1.74 |
| `internal/bytealg.LastIndexByte` | 8 | 17.01 | 17.48 | 0.97 | 12.76 | 17.97 | 0.71 | 32.40 | 36.26 | 0.89 |
| `internal/bytealg.LastIndexByte` | 16 | 24.27 | 16.16 | 1.50 | 20.47 | 7.052 | 2.90 | 53.84 | 25.98 | 2.07 |
| `internal/bytealg.LastIndexByte` | 32 | 37.63 | 19.24 | 1.96 | 33.09 | 15.28 | 2.17 | 97.24 | 106.0 | 0.92 |
| `internal/bytealg.LastIndexByte` | 64 | 65.37 | 19.74 | 3.31 | 79.08 | 19.49 | 4.06 | 193.8 | 104.2 | 1.86 |
| `internal/bytealg.LastIndexByte` | 128 | 169.5 | 20.85 | 8.13 | 199.4 | 18.78 | 10.62 | 364.2 | 115.9 | 3.14 |
| `internal/bytealg.LastIndexByte` | 256 | 334.6 | 21.64 | 15.46 | 368.7 | 21.63 | 17.05 | 702.7 | 144.1 | 4.88 |
| `internal/bytealg.LastIndexByte` | 1024 | 1105 | 33.63 | 32.86 | 1370 | 32.93 | 41.60 | 2743 | 315.7 | 8.69 |
| `internal/bytealg.LastIndexByte` | 65536 | 55728 | 1026 | 54.32 | 55128 | 1231 | 44.78 | 181995 | 14755 | 12.33 |
| `internal/bytealg.Count` | 8 | 12.26 | 13.15 | 0.93 | 4.924 | 5.232 | 0.94 | 22.17 | 22.39 | 0.99 |
| `internal/bytealg.Count` | 16 | 18.85 | 19.19 | 0.98 | 7.524 | 7.660 | 0.98 | 34.86 | 34.41 | 1.01 |
| `internal/bytealg.Count` | 32 | 22.24 | 22.45 | 0.99 | 13.34 | 13.34 | 1.00 | 60.38 | 58.46 | 1.03 |
| `internal/bytealg.Count` | 64 | 29.03 | 29.42 | 0.99 | 26.14 | 27.04 | 0.97 | 122.1 | 117.3 | 1.04 |
| `internal/bytealg.Count` | 128 | 42.55 | 42.76 | 1.00 | 50.02 | 50.59 | 0.99 | 223.3 | 216.0 | 1.03 |
| `internal/bytealg.Count` | 256 | 69.70 | 32.49 | 2.15 | 100.5 | 10.48 | 9.59 | 426.1 | 108.3 | 3.93 |
| `internal/bytealg.Count` | 1024 | 232.2 | 40.35 | 5.75 | 398.5 | 18.68 | 21.33 | 1642 | 252.8 | 6.50 |
| `internal/bytealg.Count` | 65536 | 13884 | 683.8 | 20.30 | 24906 | 660.9 | 37.68 | 103946 | 12432 | 8.36 |
| `internal/bytealg.Compare` | differ-early | 23.46 | 19.90 | 1.18 | 21.69 | 12.93 | 1.68 | 78.27 | 96.28 | 0.81 |
| `internal/bytealg.Compare` | 8 | 22.87 | 20.68 | 1.11 | 20.11 | 15.75 | 1.28 | 73.92 | 52.49 | 1.41 |
| `internal/bytealg.Compare` | 16 | 35.59 | 16.14 | 2.21 | 33.45 | 12.17 | 2.75 | 130.1 | 114.5 | 1.14 |
| `internal/bytealg.Compare` | 32 | 62.92 | 18.73 | 3.36 | 60.09 | 16.89 | 3.56 | 253.6 | 115.9 | 2.19 |
| `internal/bytealg.Compare` | 64 | 122.3 | 19.30 | 6.34 | 119.2 | 18.01 | 6.62 | 479.7 | 115.3 | 4.16 |
| `internal/bytealg.Compare` | 128 | 234.6 | 20.85 | 11.25 | 225.6 | 19.18 | 11.76 | 909.6 | 115.8 | 7.85 |
| `internal/bytealg.Compare` | 256 | 457.9 | 23.27 | 19.68 | 445.2 | 21.68 | 20.54 | 1834 | 121.4 | 15.11 |
| `internal/bytealg.Compare` | 1024 | 1796 | 35.71 | 50.29 | 1693 | 31.90 | 53.07 | 7139 | 149.8 | 47.66 |
| `internal/bytealg.Compare` | 65536 | 109936 | 1605 | 68.50 | 109365 | 1617 | 67.63 | 448258 | 2364 | 189.62 |
| `internal/bytealg.Compare` | differ-8 | 21.76 | 20.17 | 1.08 | 19.97 | 15.24 | 1.31 | 71.60 | 52.39 | 1.37 |
| `internal/bytealg.Compare` | differ-16 | 32.99 | 19.64 | 1.68 | 34.50 | 11.22 | 3.07 | 127.0 | 97.67 | 1.30 |
| `internal/bytealg.Compare` | differ-32 | 58.37 | 23.92 | 2.44 | 60.75 | 23.27 | 2.61 | 260.5 | 133.9 | 1.95 |
| `internal/bytealg.Compare` | differ-64 | 116.5 | 26.05 | 4.47 | 119.9 | 23.96 | 5.00 | 474.4 | 140.0 | 3.39 |
| `internal/bytealg.Compare` | differ-1024 | 1735 | 62.51 | 27.76 | 1764 | 55.18 | 31.97 | 7472 | 206.3 | 36.22 |
| `internal/bytealg.Compare` | differ-65536 | 215.5 | 28.27 | 7.62 | 219.6 | 26.57 | 8.26 | 871.1 | 143.8 | 6.06 |
| `internal/bytealg.Index` | 8 | 28.62 | 32.59 | 0.88 | 21.52 | 26.10 | 0.82 | 106.8 | 109.1 | 0.98 |
| `internal/bytealg.Index` | 32 | 51.00 | 29.16 | 1.75 | 45.05 | 26.89 | 1.68 | 203.2 | 138.0 | 1.47 |
| `internal/bytealg.Index` | 64 | 85.62 | 35.75 | 2.39 | 75.82 | 33.79 | 2.24 | 337.1 | 155.4 | 2.17 |
| `internal/bytealg.Index` | 1024 | 1156 | 60.53 | 19.10 | 998.1 | 59.76 | 16.70 | 4443 | 584.1 | 7.61 |
| `internal/bytealg.Index` | 65536 | 68095 | 2210 | 30.81 | 61796 | 2549 | 24.24 | 279899 | 29466 | 9.50 |
| `internal/bytealg.Index` | often-64 | 144.2 | 187.4 | 0.77 | 144.5 | 174.7 | 0.83 | 666.2 | 913.1 | 0.73 |
| `internal/bytealg.Index` | often-1024 | 1858 | 1830 | 1.02 | 1833 | 1849 | 0.99 | 9060 | 9908 | 0.91 |
| `internal/bytealg.Index` | often-65536 | 112785 | 109813 | 1.03 | 113465 | 112949 | 1.00 | 567151 | 585749 | 0.97 |

A case is the number of bytes of the data. In the rows of `Compare` the two slices are the same, in `differ-N` they differ in their last byte, and in `differ-early` they are 1024 bytes that differ in the 9th. In the rows of `Index` the needle has 4 bytes and is at the end; in `often-N` its first and last byte match at every place of the data.

## Where a row is not 1.5 times as fast

From 64 bytes on, where a version has begun:

- `Compare`, `differ-early`: 0.76 with gcc and 1.18 with clang. Go's loop is done after 9 steps; the size of the data is not what it costs.
- `Index`, `often-N`: 0.68 to 1.00. Both end in the same search of Rabin and Karp, and the look with vectors before it is lost.

`Count` begins at 256 bytes: with gcc it is 1.3 times as fast at 64 and 128. Its loop for 16 to 63 bytes, which gathered the bits of the equal bytes, is deleted. That gives up 2 to 5 times with clang and natively between 32 and 255 bytes.

Below 64 bytes some rows are slower than the ported code by a few ns: what it costs to choose the version and to set up a single vector ("Short calls" above).

## With AVX2

From 64 bytes on (`Index`: from 64 places on) a processor with AVX2 takes the version with 32 bytes in a vector. The same benchmarks with that turned off, ns at 65536 bytes, SSE2 and AVX2:

| function | gcc | clang | native |
|---|---|---|---|
| `IndexByte` | 1291, 663 | 1593, 656 | 25130, 12247 |
| `LastIndexByte` | 1926, 664 | 1284, 658 | 25164, 12165 |
| `Count` | 1097, 683 | 1382, 662 | 23510, 12424 |
| `Index` | 6361, 1334 | 5901, 1201 | 22794, 24256 |

`Index` gains nothing natively: by these numbers `indexAVX2` is not faster there than the search with SSE2 (24256 and 22794 ns), and it is kept for the builds through C. `Count` with gcc gains nothing at 1024 bytes (32 ns with SSE2, 40 with AVX2).

## The runtime

A native program copies, clears and compares memory with the routines of `std/runtime/sys_sys_linux_amd64.s`. `vr_memmove` and `vr_memzero` had the vectors of SSE2 already and did not change. `vr_memcmp`, which the comparison of strings is (`==`, `<`), compared 8 bytes at a time; from 16 bytes on it now compares 16 at once, 64 in a turn. Natively, ns for one comparison of two strings, the least of 7 runs:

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

Measured again in step 25.10 (see "What step 25.10 measured again").

| function | size | gcc: ported, ns | SIMD, ns | times as fast | clang: ported, ns | SIMD, ns | times as fast | native: ported, ns | SIMD, ns | times as fast |
|---|---|---|---|---|---|---|---|---|---|---|
| `bytes.IndexAny` | 8 | 36.00 | 39.62 | 0.91 | 26.14 | 28.51 | 0.92 | 155.4 | 166.5 | 0.93 |
| `bytes.IndexAny` | 16 | 24.74 | 19.90 | 1.24 | 33.74 | 21.53 | 1.57 | 238.8 | 71.58 | 3.34 |
| `bytes.IndexAny` | 32 | 31.15 | 21.15 | 1.47 | 42.59 | 22.32 | 1.91 | 326.8 | 81.14 | 4.03 |
| `bytes.IndexAny` | 64 | 41.70 | 23.91 | 1.74 | 62.93 | 23.98 | 2.62 | 513.6 | 100.1 | 5.13 |
| `bytes.IndexAny` | 128 | 66.73 | 29.65 | 2.25 | 106.0 | 25.41 | 4.17 | 868.3 | 118.6 | 7.32 |
| `bytes.IndexAny` | 1024 | 342.2 | 68.03 | 5.03 | 658.0 | 61.61 | 10.68 | 5867 | 393.3 | 14.92 |
| `bytes.IndexAny` | 65536 | 20247 | 2913 | 6.95 | 40328 | 2732 | 14.76 | 366854 | 18847 | 19.46 |
| `bytes.LastIndexAny` | 8 | 38.18 | 40.61 | 0.94 | 30.78 | 33.12 | 0.93 | 154.5 | 162.1 | 0.95 |
| `bytes.LastIndexAny` | 16 | 28.96 | 20.14 | 1.44 | 36.05 | 21.74 | 1.66 | 235.9 | 91.38 | 2.58 |
| `bytes.LastIndexAny` | 32 | 36.65 | 22.64 | 1.62 | 44.83 | 23.01 | 1.95 | 341.1 | 101.2 | 3.37 |
| `bytes.LastIndexAny` | 64 | 54.24 | 24.44 | 2.22 | 63.76 | 24.66 | 2.59 | 536.5 | 124.4 | 4.31 |
| `bytes.LastIndexAny` | 128 | 99.77 | 31.86 | 3.13 | 110.8 | 25.34 | 4.37 | 908.2 | 124.3 | 7.31 |
| `bytes.LastIndexAny` | 1024 | 583.4 | 66.78 | 8.74 | 660.5 | 57.77 | 11.43 | 6027 | 402.4 | 14.98 |
| `bytes.LastIndexAny` | 65536 | 36962 | 2737 | 13.50 | 40342 | 2551 | 15.81 | 372889 | 19539 | 19.08 |
| `bytes.LastIndex` | 8 | 27.70 | 33.72 | 0.82 | 26.21 | 26.35 | 0.99 | 90.07 | 96.71 | 0.93 |
| `bytes.LastIndex` | 16 | 35.54 | 41.97 | 0.85 | 38.58 | 38.63 | 1.00 | 136.0 | 143.6 | 0.95 |
| `bytes.LastIndex` | 32 | 56.88 | 24.23 | 2.35 | 63.37 | 23.38 | 2.71 | 209.4 | 58.82 | 3.56 |
| `bytes.LastIndex` | 64 | 101.2 | 26.81 | 3.77 | 113.0 | 24.61 | 4.59 | 359.1 | 72.12 | 4.98 |
| `bytes.LastIndex` | 128 | 190.8 | 26.99 | 7.07 | 211.4 | 23.80 | 8.88 | 650.3 | 94.37 | 6.89 |
| `bytes.LastIndex` | 1024 | 1430 | 60.63 | 23.59 | 1588 | 47.18 | 33.66 | 4749 | 436.0 | 10.89 |
| `bytes.LastIndex` | 65536 | 90763 | 2565 | 35.39 | 100791 | 1646 | 61.23 | 299536 | 24472 | 12.24 |
| `bytes.Split` | 8 | 71.38 | 81.37 | 0.88 | 55.17 | 64.56 | 0.85 | 228.9 | 231.0 | 0.99 |
| `bytes.Split` | 16 | 113.9 | 124.4 | 0.92 | 77.50 | 88.13 | 0.88 | 294.1 | 295.4 | 1.00 |
| `bytes.Split` | 32 | 186.0 | 195.7 | 0.95 | 124.0 | 136.1 | 0.91 | 428.5 | 429.0 | 1.00 |
| `bytes.Split` | 64 | 327.8 | 96.45 | 3.40 | 221.1 | 78.66 | 2.81 | 731.8 | 402.3 | 1.82 |
| `bytes.Split` | 128 | 622.7 | 138.1 | 4.51 | 419.8 | 116.8 | 3.59 | 1456 | 647.1 | 2.25 |
| `bytes.Split` | 1024 | 4606 | 515.8 | 8.93 | 2984 | 315.1 | 9.47 | 10875 | 2512 | 4.33 |
| `bytes.Split` | 65536 | 294309 | 28738 | 10.24 | 191139 | 16903 | 11.31 | 792137 | 248885 | 3.18 |
| `bytes.SplitLong` | 8 | 71.65 | 81.33 | 0.88 | 55.19 | 64.36 | 0.86 | 229.0 | 233.1 | 0.98 |
| `bytes.SplitLong` | 16 | 86.36 | 94.88 | 0.91 | 60.57 | 71.41 | 0.85 | 241.6 | 249.1 | 0.97 |
| `bytes.SplitLong` | 32 | 88.97 | 97.84 | 0.91 | 64.46 | 77.37 | 0.83 | 272.0 | 274.8 | 0.99 |
| `bytes.SplitLong` | 64 | 96.28 | 84.25 | 1.14 | 78.08 | 68.15 | 1.15 | 370.9 | 338.1 | 1.10 |
| `bytes.SplitLong` | 128 | 113.4 | 120.6 | 0.94 | 104.0 | 114.4 | 0.91 | 476.8 | 496.4 | 0.96 |
| `bytes.SplitLong` | 1024 | 118.9 | 125.1 | 0.95 | 85.23 | 96.98 | 0.88 | 708.3 | 716.5 | 0.99 |
| `bytes.SplitLong` | 65536 | 1410 | 1418 | 0.99 | 1373 | 1383 | 0.99 | 25432 | 25183 | 1.01 |
| `bytes.Fields` | 8 | 32.04 | 32.91 | 0.97 | 28.47 | 34.75 | 0.82 | 204.9 | 203.2 | 1.01 |
| `bytes.Fields` | 16 | 43.69 | 44.67 | 0.98 | 40.18 | 45.28 | 0.89 | 272.0 | 282.8 | 0.96 |
| `bytes.Fields` | 32 | 68.63 | 68.86 | 1.00 | 62.41 | 68.48 | 0.91 | 410.5 | 418.4 | 0.98 |
| `bytes.Fields` | 64 | 119.9 | 62.31 | 1.92 | 109.8 | 70.15 | 1.57 | 688.8 | 368.6 | 1.87 |
| `bytes.Fields` | 128 | 223.9 | 94.13 | 2.38 | 194.3 | 102.7 | 1.89 | 1242 | 573.4 | 2.17 |
| `bytes.Fields` | 1024 | 1552 | 782.6 | 1.98 | 1411 | 669.8 | 2.11 | 8712 | 3727 | 2.34 |
| `bytes.Fields` | 65536 | 97238 | 47063 | 2.07 | 87611 | 39883 | 2.20 | 688718 | 370521 | 1.86 |
| `bytes.ToTitle` | 8 | 236.9 | 250.6 | 0.95 | 72.44 | 81.27 | 0.89 | 518.9 | 524.9 | 0.99 |
| `bytes.ToTitle` | 16 | 451.1 | 463.2 | 0.97 | 128.2 | 137.3 | 0.93 | 907.9 | 916.4 | 0.99 |
| `bytes.ToTitle` | 32 | 874.5 | 887.2 | 0.99 | 238.1 | 251.9 | 0.95 | 1687 | 1683 | 1.00 |
| `bytes.ToTitle` | 64 | 1721 | 89.23 | 19.29 | 468.4 | 59.18 | 7.91 | 3227 | 264.8 | 12.19 |
| `bytes.ToTitle` | 128 | 3417 | 86.39 | 39.55 | 913.8 | 64.04 | 14.27 | 6319 | 333.2 | 18.96 |
| `bytes.ToTitle` | 1024 | 27197 | 168.2 | 161.69 | 7134 | 145.9 | 48.90 | 49609 | 1355 | 36.61 |
| `bytes.ToTitle` | 65536 | 1738143 | 7576 | 229.43 | 465983 | 6606 | 70.54 | 3209048 | 113347 | 28.31 |
| `bytes.EqualFold` | 8 | 16.30 | 22.59 | 0.72 | 15.79 | 19.07 | 0.83 | 107.5 | 123.7 | 0.87 |
| `bytes.EqualFold` | 16 | 27.37 | 33.44 | 0.82 | 26.45 | 29.84 | 0.89 | 184.7 | 195.4 | 0.95 |
| `bytes.EqualFold` | 32 | 49.85 | 45.31 | 1.10 | 52.93 | 33.26 | 1.59 | 306.7 | 91.34 | 3.36 |
| `bytes.EqualFold` | 64 | 99.28 | 30.46 | 3.26 | 99.59 | 19.57 | 5.09 | 625.5 | 147.1 | 4.25 |
| `bytes.EqualFold` | 128 | 187.9 | 33.20 | 5.66 | 188.0 | 22.92 | 8.20 | 1208 | 192.2 | 6.29 |
| `bytes.EqualFold` | 1024 | 1427 | 93.44 | 15.27 | 1426 | 72.86 | 19.57 | 9383 | 802.4 | 11.69 |
| `bytes.EqualFold` | 65536 | 90618 | 4440 | 20.41 | 90672 | 3803 | 23.84 | 600079 | 45044 | 13.32 |
| `bytes.Runes` | 8 | 55.51 | 54.05 | 1.03 | 36.97 | 42.19 | 0.88 | 295.3 | 293.3 | 1.01 |
| `bytes.Runes` | 16 | 73.24 | 66.98 | 1.09 | 60.28 | 46.37 | 1.30 | 465.9 | 224.4 | 2.08 |
| `bytes.Runes` | 32 | 113.9 | 75.68 | 1.51 | 103.1 | 54.34 | 1.90 | 831.5 | 286.2 | 2.91 |
| `bytes.Runes` | 64 | 199.0 | 99.38 | 2.00 | 163.7 | 70.20 | 2.33 | 1538 | 406.7 | 3.78 |
| `bytes.Runes` | 128 | 316.1 | 99.44 | 3.18 | 274.9 | 65.89 | 4.17 | 2753 | 437.4 | 6.29 |
| `bytes.Runes` | 1024 | 1996 | 303.4 | 6.58 | 1986 | 231.4 | 8.58 | 20649 | 1787 | 11.56 |
| `bytes.Runes` | 65536 | 133269 | 14975 | 8.90 | 146323 | 11046 | 13.25 | 1454949 | 236516 | 6.15 |
| `bytes.RunesGreek` | 8 | 67.51 | 67.93 | 0.99 | 46.40 | 50.76 | 0.91 | 310.8 | 310.5 | 1.00 |
| `bytes.RunesGreek` | 16 | 103.7 | 71.06 | 1.46 | 80.61 | 57.68 | 1.40 | 499.0 | 334.9 | 1.49 |
| `bytes.RunesGreek` | 32 | 167.0 | 99.08 | 1.69 | 144.6 | 90.65 | 1.60 | 870.6 | 498.9 | 1.75 |
| `bytes.RunesGreek` | 64 | 301.9 | 149.1 | 2.02 | 276.5 | 157.1 | 1.76 | 1615 | 800.7 | 2.02 |
| `bytes.RunesGreek` | 128 | 549.4 | 257.2 | 2.14 | 475.6 | 260.2 | 1.83 | 2899 | 1302 | 2.23 |
| `bytes.RunesGreek` | 1024 | 3817 | 1477 | 2.58 | 3563 | 1500 | 2.38 | 20502 | 7880 | 2.60 |
| `bytes.RunesGreek` | 65536 | 237107 | 94559 | 2.51 | 235947 | 88060 | 2.68 | 1422538 | 601219 | 2.37 |
| `strings.LastIndex` | 8 | 16.70 | 18.13 | 0.92 | 15.01 | 16.85 | 0.89 | 80.27 | 85.72 | 0.94 |
| `strings.LastIndex` | 16 | 24.94 | 26.20 | 0.95 | 25.62 | 26.84 | 0.95 | 126.5 | 132.9 | 0.95 |
| `strings.LastIndex` | 32 | 47.04 | 24.48 | 1.92 | 44.82 | 22.23 | 2.02 | 199.4 | 74.50 | 2.68 |
| `strings.LastIndex` | 64 | 96.06 | 25.45 | 3.77 | 94.07 | 22.96 | 4.10 | 350.5 | 88.10 | 3.98 |
| `strings.LastIndex` | 128 | 172.8 | 28.57 | 6.05 | 199.6 | 23.16 | 8.62 | 641.8 | 107.8 | 5.95 |
| `strings.LastIndex` | 1024 | 1275 | 60.74 | 20.99 | 1579 | 46.58 | 33.90 | 4742 | 443.5 | 10.69 |
| `strings.LastIndex` | 65536 | 80586 | 2567 | 31.39 | 100789 | 1644 | 61.31 | 300385 | 24505 | 12.26 |
| `strings.Split` | 8 | 40.01 | 46.02 | 0.87 | 33.25 | 35.97 | 0.92 | 224.8 | 224.2 | 1.00 |
| `strings.Split` | 16 | 66.19 | 73.56 | 0.90 | 55.96 | 58.30 | 0.96 | 310.6 | 311.7 | 1.00 |
| `strings.Split` | 32 | 131.1 | 139.0 | 0.94 | 103.7 | 108.0 | 0.96 | 486.3 | 490.1 | 0.99 |
| `strings.Split` | 64 | 257.1 | 99.05 | 2.60 | 203.4 | 63.11 | 3.22 | 870.9 | 394.1 | 2.21 |
| `strings.Split` | 128 | 515.1 | 141.8 | 3.63 | 400.0 | 100.3 | 3.99 | 1802 | 622.7 | 2.89 |
| `strings.Split` | 1024 | 3563 | 522.2 | 6.82 | 2988 | 293.4 | 10.18 | 12741 | 2268 | 5.62 |
| `strings.Split` | 65536 | 226723 | 28349 | 8.00 | 191010 | 15261 | 12.52 | 871528 | 202817 | 4.30 |
| `strings.SplitLong` | 8 | 40.01 | 45.73 | 0.87 | 32.96 | 35.93 | 0.92 | 223.7 | 224.1 | 1.00 |
| `strings.SplitLong` | 16 | 58.89 | 67.24 | 0.88 | 47.77 | 53.03 | 0.90 | 255.6 | 254.8 | 1.00 |
| `strings.SplitLong` | 32 | 72.46 | 80.27 | 0.90 | 53.63 | 60.56 | 0.89 | 280.9 | 279.8 | 1.00 |
| `strings.SplitLong` | 64 | 99.52 | 87.72 | 1.13 | 66.53 | 53.18 | 1.25 | 361.2 | 334.6 | 1.08 |
| `strings.SplitLong` | 128 | 139.0 | 114.5 | 1.21 | 92.21 | 100.4 | 0.92 | 466.3 | 502.9 | 0.93 |
| `strings.SplitLong` | 1024 | 116.2 | 120.5 | 0.96 | 89.26 | 100.7 | 0.89 | 709.5 | 738.7 | 0.96 |
| `strings.SplitLong` | 65536 | 1407 | 1415 | 0.99 | 1379 | 1388 | 0.99 | 24991 | 25065 | 1.00 |
| `strings.Fields` | 8 | 29.02 | 29.53 | 0.98 | 27.38 | 29.96 | 0.91 | 195.9 | 203.8 | 0.96 |
| `strings.Fields` | 16 | 38.28 | 38.92 | 0.98 | 38.11 | 40.21 | 0.95 | 259.3 | 266.2 | 0.97 |
| `strings.Fields` | 32 | 61.40 | 60.94 | 1.01 | 63.57 | 66.16 | 0.96 | 398.0 | 396.1 | 1.00 |
| `strings.Fields` | 64 | 111.0 | 111.3 | 1.00 | 114.7 | 118.2 | 0.97 | 662.5 | 659.3 | 1.00 |
| `strings.Fields` | 128 | 205.8 | 101.2 | 2.03 | 207.0 | 101.9 | 2.03 | 1174 | 555.3 | 2.11 |
| `strings.Fields` | 1024 | 1429 | 653.2 | 2.19 | 1538 | 611.5 | 2.52 | 8317 | 3570 | 2.33 |
| `strings.Fields` | 65536 | 89700 | 38435 | 2.33 | 96894 | 35684 | 2.72 | 618682 | 309862 | 2.00 |
| `strings.ToUpper` | 8 | 55.73 | 56.67 | 0.98 | 39.90 | 41.79 | 0.95 | 338.8 | 344.0 | 0.98 |
| `strings.ToUpper` | 16 | 83.70 | 54.13 | 1.55 | 63.94 | 45.13 | 1.42 | 505.7 | 200.2 | 2.53 |
| `strings.ToUpper` | 32 | 148.6 | 57.59 | 2.58 | 114.4 | 47.78 | 2.39 | 830.2 | 210.2 | 3.95 |
| `strings.ToUpper` | 64 | 256.1 | 58.54 | 4.37 | 208.5 | 53.98 | 3.86 | 1453 | 235.5 | 6.17 |
| `strings.ToUpper` | 128 | 473.6 | 62.26 | 7.61 | 401.7 | 60.22 | 6.67 | 2739 | 284.1 | 9.64 |
| `strings.ToUpper` | 1024 | 3514 | 131.6 | 26.70 | 3016 | 142.3 | 21.19 | 20616 | 898.9 | 22.93 |
| `strings.ToUpper` | 65536 | 222903 | 5351 | 41.66 | 192507 | 4701 | 40.95 | 1352084 | 84621 | 15.98 |
| `strings.ToLower` | 8 | 55.59 | 56.66 | 0.98 | 40.76 | 42.50 | 0.96 | 336.1 | 340.6 | 0.99 |
| `strings.ToLower` | 16 | 83.79 | 54.24 | 1.54 | 64.20 | 45.10 | 1.42 | 504.5 | 200.6 | 2.51 |
| `strings.ToLower` | 32 | 138.6 | 57.09 | 2.43 | 115.4 | 47.75 | 2.42 | 829.6 | 210.9 | 3.93 |
| `strings.ToLower` | 64 | 257.0 | 58.39 | 4.40 | 208.9 | 54.06 | 3.86 | 1482 | 233.6 | 6.34 |
| `strings.ToLower` | 128 | 474.2 | 62.52 | 7.58 | 400.1 | 60.24 | 6.64 | 2763 | 283.1 | 9.76 |
| `strings.ToLower` | 1024 | 3511 | 132.2 | 26.56 | 2989 | 143.5 | 20.83 | 20867 | 898.9 | 23.21 |
| `strings.ToLower` | 65536 | 222844 | 5348 | 41.67 | 191109 | 4707 | 40.60 | 1363716 | 84141 | 16.21 |
| `strings.ToTitle` | 8 | 74.91 | 75.85 | 0.99 | 76.15 | 76.56 | 0.99 | 465.3 | 470.9 | 0.99 |
| `strings.ToTitle` | 16 | 103.4 | 78.76 | 1.31 | 110.9 | 61.88 | 1.79 | 692.7 | 249.8 | 2.77 |
| `strings.ToTitle` | 32 | 162.2 | 82.85 | 1.96 | 173.8 | 66.93 | 2.60 | 1161 | 264.3 | 4.39 |
| `strings.ToTitle` | 64 | 288.0 | 85.35 | 3.37 | 307.1 | 73.14 | 4.20 | 2094 | 302.9 | 6.91 |
| `strings.ToTitle` | 128 | 526.3 | 90.54 | 5.81 | 576.2 | 81.93 | 7.03 | 3931 | 376.1 | 10.45 |
| `strings.ToTitle` | 1024 | 3843 | 180.0 | 21.35 | 4295 | 182.8 | 23.50 | 29758 | 1388 | 21.44 |
| `strings.ToTitle` | 65536 | 242962 | 6964 | 34.89 | 281839 | 6122 | 46.04 | 1935809 | 113589 | 17.04 |
| `strings.EqualFold` | 8 | 14.13 | 15.06 | 0.94 | 14.75 | 15.98 | 0.92 | 101.5 | 108.7 | 0.93 |
| `strings.EqualFold` | 16 | 25.19 | 26.13 | 0.96 | 25.80 | 27.04 | 0.95 | 176.6 | 185.7 | 0.95 |
| `strings.EqualFold` | 32 | 47.32 | 48.23 | 0.98 | 47.93 | 49.14 | 0.98 | 325.6 | 335.0 | 0.97 |
| `strings.EqualFold` | 64 | 98.08 | 13.84 | 7.09 | 98.33 | 13.53 | 7.27 | 616.8 | 123.7 | 4.99 |
| `strings.EqualFold` | 128 | 186.5 | 17.53 | 10.64 | 186.8 | 17.22 | 10.85 | 1199 | 170.2 | 7.04 |
| `strings.EqualFold` | 1024 | 1425 | 69.20 | 20.59 | 1425 | 68.89 | 20.69 | 9382 | 780.9 | 12.01 |
| `strings.EqualFold` | 65536 | 90619 | 3799 | 23.85 | 90605 | 3795 | 23.87 | 599468 | 44900 | 13.35 |
| `strings.ByteStringReplacerWrite` | 8 | 30.39 | 32.54 | 0.93 | 28.11 | 29.12 | 0.97 | 99.05 | 105.5 | 0.94 |
| `strings.ByteStringReplacerWrite` | 16 | 32.54 | 34.02 | 0.96 | 30.20 | 30.52 | 0.99 | 122.9 | 129.4 | 0.95 |
| `strings.ByteStringReplacerWrite` | 32 | 40.69 | 42.58 | 0.96 | 34.34 | 39.62 | 0.87 | 170.3 | 178.8 | 0.95 |
| `strings.ByteStringReplacerWrite` | 64 | 68.28 | 69.88 | 0.98 | 58.45 | 65.67 | 0.89 | 273.5 | 274.8 | 1.00 |
| `strings.ByteStringReplacerWrite` | 128 | 132.9 | 81.52 | 1.63 | 126.6 | 79.16 | 1.60 | 531.1 | 272.6 | 1.95 |
| `strings.ByteStringReplacerWrite` | 1024 | 1033 | 477.3 | 2.16 | 880.2 | 483.7 | 1.82 | 4095 | 1938 | 2.11 |
| `strings.ByteStringReplacerWrite` | 65536 | 65592 | 28953 | 2.27 | 55850 | 28573 | 1.95 | 260564 | 120233 | 2.17 |
| `strings.GenericReplacerWrite` | 8 | 31.09 | 32.16 | 0.97 | 31.41 | 31.36 | 1.00 | 170.4 | 180.1 | 0.95 |
| `strings.GenericReplacerWrite` | 16 | 41.76 | 40.40 | 1.03 | 41.29 | 40.32 | 1.02 | 214.3 | 224.4 | 0.95 |
| `strings.GenericReplacerWrite` | 32 | 61.29 | 55.23 | 1.11 | 62.04 | 67.43 | 0.92 | 310.3 | 319.7 | 0.97 |
| `strings.GenericReplacerWrite` | 64 | 107.7 | 55.06 | 1.96 | 107.4 | 54.07 | 1.99 | 485.7 | 236.5 | 2.05 |
| `strings.GenericReplacerWrite` | 128 | 206.8 | 87.96 | 2.35 | 207.2 | 84.59 | 2.45 | 902.6 | 367.0 | 2.46 |
| `strings.GenericReplacerWrite` | 1024 | 1489 | 556.0 | 2.68 | 1484 | 507.1 | 2.93 | 6561 | 2207 | 2.97 |
| `strings.GenericReplacerWrite` | 65536 | 93891 | 33480 | 2.80 | 93629 | 30404 | 3.08 | 413675 | 133287 | 3.10 |
| `strings.IndexAny` | 8 | 58.47 | 62.58 | 0.93 | 44.26 | 46.76 | 0.95 | 288.7 | 295.7 | 0.98 |
| `strings.IndexAny` | 16 | 23.07 | 24.37 | 0.95 | 24.52 | 26.90 | 0.91 | 202.7 | 235.3 | 0.86 |
| `strings.IndexAny` | 32 | 31.09 | 27.41 | 1.13 | 32.22 | 27.39 | 1.18 | 291.0 | 91.31 | 3.19 |
| `strings.IndexAny` | 64 | 49.61 | 29.69 | 1.67 | 52.45 | 28.88 | 1.82 | 484.5 | 110.5 | 4.38 |
| `strings.IndexAny` | 128 | 68.00 | 35.93 | 1.89 | 85.44 | 30.36 | 2.81 | 851.8 | 127.5 | 6.68 |
| `strings.IndexAny` | 1024 | 356.5 | 72.29 | 4.93 | 498.6 | 67.83 | 7.35 | 5994 | 405.3 | 14.79 |
| `strings.IndexAny` | 65536 | 21164 | 2922 | 7.24 | 30305 | 2735 | 11.08 | 380219 | 19025 | 19.99 |
| `strings.LastIndexAny` | 8 | 73.83 | 73.88 | 1.00 | 62.40 | 63.93 | 0.98 | 318.8 | 325.5 | 0.98 |
| `strings.LastIndexAny` | 16 | 24.37 | 25.67 | 0.95 | 26.87 | 28.18 | 0.95 | 197.4 | 201.6 | 0.98 |
| `strings.LastIndexAny` | 32 | 34.55 | 25.72 | 1.34 | 36.65 | 28.02 | 1.31 | 301.0 | 99.17 | 3.04 |
| `strings.LastIndexAny` | 64 | 54.19 | 28.14 | 1.93 | 59.15 | 29.72 | 1.99 | 483.4 | 120.0 | 4.03 |
| `strings.LastIndexAny` | 128 | 98.29 | 34.98 | 2.81 | 102.0 | 30.46 | 3.35 | 840.5 | 129.5 | 6.49 |
| `strings.LastIndexAny` | 1024 | 649.3 | 69.61 | 9.33 | 653.6 | 59.52 | 10.98 | 5833 | 407.3 | 14.32 |
| `strings.LastIndexAny` | 65536 | 40329 | 2639 | 15.28 | 40319 | 2380 | 16.94 | 367684 | 19539 | 18.82 |
| `bytes.ToUpper` | 8 | 27.94 | 28.39 | 0.98 | 23.89 | 28.57 | 0.84 | 197.9 | 201.4 | 0.98 |
| `bytes.ToUpper` | 16 | 37.64 | 37.97 | 0.99 | 30.96 | 34.64 | 0.89 | 270.4 | 274.4 | 0.99 |
| `bytes.ToUpper` | 32 | 57.82 | 57.89 | 1.00 | 40.05 | 44.85 | 0.89 | 427.4 | 431.7 | 0.99 |
| `bytes.ToUpper` | 64 | 103.7 | 104.5 | 0.99 | 60.94 | 64.70 | 0.94 | 720.1 | 724.9 | 0.99 |
| `bytes.ToUpper` | 128 | 191.5 | 55.26 | 3.47 | 113.7 | 53.31 | 2.13 | 1302 | 251.1 | 5.19 |
| `bytes.ToUpper` | 1024 | 1318 | 118.8 | 11.09 | 701.5 | 114.2 | 6.14 | 9415 | 881.6 | 10.68 |
| `bytes.ToUpper` | 65536 | 88533 | 5634 | 15.71 | 43554 | 4896 | 8.90 | 638965 | 84023 | 7.60 |
| `bytes.ToLower` | 8 | 28.02 | 28.44 | 0.99 | 24.09 | 28.64 | 0.84 | 196.5 | 203.0 | 0.97 |
| `bytes.ToLower` | 16 | 38.27 | 39.00 | 0.98 | 30.94 | 34.38 | 0.90 | 269.1 | 276.1 | 0.97 |
| `bytes.ToLower` | 32 | 58.52 | 58.57 | 1.00 | 40.21 | 44.88 | 0.90 | 427.2 | 430.6 | 0.99 |
| `bytes.ToLower` | 64 | 104.5 | 103.8 | 1.01 | 61.09 | 65.28 | 0.94 | 719.8 | 731.3 | 0.98 |
| `bytes.ToLower` | 128 | 191.7 | 55.50 | 3.45 | 113.9 | 53.32 | 2.14 | 1305 | 257.0 | 5.08 |
| `bytes.ToLower` | 1024 | 1317 | 118.6 | 11.10 | 701.9 | 114.3 | 6.14 | 9454 | 882.8 | 10.71 |
| `bytes.ToLower` | 65536 | 88447 | 5656 | 15.64 | 43572 | 5079 | 8.58 | 640492 | 83914 | 7.63 |

A function that has its version from a length on runs the ported code for less, after one comparison of the length: from 16 bytes `bytes.IndexAny` and `LastIndexAny`, `Runes`, and `strings.ToUpper`, `ToLower` and `ToTitle`; from 16 places `LastIndex`; from 32 bytes `strings.IndexAny` and `LastIndexAny`; from 64 `EqualFold` (from 32 before the review of M25), `Split`, `Fields`, `bytes.ToTitle` and `WriteString` of the `Replacer` of several strings; from 128 `bytes.ToUpper` and `ToLower`, which with clang are 1.3 times as fast at 64 bytes, and `WriteString` of the `Replacer` with single bytes for strings (below).

### Where a row is not 1.5 times as fast

From 64 bytes on, one kind of row: `SplitLong`, data of 64 bytes and more with one separator (0.83 to 1.25). Parts that long are for the ported code, whose `Count` and `IndexByte` have vectors since step 25.2, so no more is to be had; what the version adds is a count and a call, 10 to 15 ns at 1024 bytes and nothing that shows at 65536. With separators every few bytes (`Split`) it is many times as fast.

Both writes of `Replacer` had their loop with vectors in a function of its own, which the route of an error of the writer then named: the loops that call the writer now stand in `WriteString` itself, so that a program has the same routes in every build. So written, the one with single bytes for strings was 1.1 times as fast at 64 bytes with clang (it was 1.8 before), and it begins at 128. Their rows were measured again, the least of 7 runs of 30ms each at a load average of about 2 to 12.

`strings.Fields` begins at 128 bytes: at 64 it was 1.48 times as fast with clang. `bytes.ToUpper` and `ToLower` begin at 128 bytes. At 64 they were measured 2 to 3 times as fast with gcc and natively, and 1.2 to 1.3 times with clang, whose ported loop is quick.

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

Measured again in step 25.10 (see "What step 25.10 measured again").

| function | size | gcc: ported, ns | SIMD, ns | times as fast | clang: ported, ns | SIMD, ns | times as fast | native: ported, ns | SIMD, ns | times as fast |
|---|---|---|---|---|---|---|---|---|---|---|
| `unicode/utf8.Valid` | 8 | 12.51 | 21.01 | 0.60 | 11.64 | 12.44 | 0.94 | 120.1 | 126.6 | 0.95 |
| `unicode/utf8.Valid` | 16 | 22.93 | 35.15 | 0.65 | 20.93 | 20.19 | 1.04 | 141.5 | 149.6 | 0.95 |
| `unicode/utf8.Valid` | 32 | 43.45 | 55.54 | 0.78 | 40.06 | 40.32 | 0.99 | 172.3 | 179.7 | 0.96 |
| `unicode/utf8.Valid` | 64 | 83.89 | 95.61 | 0.88 | 82.46 | 81.95 | 1.01 | 225.3 | 231.4 | 0.97 |
| `unicode/utf8.Valid` | 128 | 164.9 | 35.57 | 4.64 | 163.9 | 7.817 | 20.97 | 330.3 | 86.40 | 3.82 |
| `unicode/utf8.Valid` | 256 | 325.4 | 36.98 | 8.80 | 327.3 | 10.21 | 32.06 | 540.8 | 135.8 | 3.98 |
| `unicode/utf8.Valid` | 1024 | 1289 | 44.98 | 28.66 | 1313 | 22.47 | 58.43 | 1811 | 241.9 | 7.49 |
| `unicode/utf8.Valid` | 65536 | 82734 | 674.0 | 122.75 | 84222 | 649.7 | 129.63 | 107538 | 13235 | 8.13 |
| `unicode/utf8.ValidGreek` | 8 | 12.31 | 23.93 | 0.51 | 12.85 | 13.23 | 0.97 | 121.9 | 130.7 | 0.93 |
| `unicode/utf8.ValidGreek` | 16 | 19.15 | 27.33 | 0.70 | 18.17 | 18.78 | 0.97 | 221.7 | 231.3 | 0.96 |
| `unicode/utf8.ValidGreek` | 32 | 53.35 | 66.99 | 0.80 | 50.88 | 50.07 | 1.02 | 443.6 | 452.9 | 0.98 |
| `unicode/utf8.ValidGreek` | 64 | 125.8 | 137.7 | 0.91 | 116.8 | 117.0 | 1.00 | 871.0 | 883.4 | 0.99 |
| `unicode/utf8.ValidGreek` | 128 | 290.2 | 69.64 | 4.17 | 264.8 | 26.95 | 9.83 | 1753 | 337.3 | 5.20 |
| `unicode/utf8.ValidGreek` | 256 | 595.4 | 116.3 | 5.12 | 543.8 | 40.00 | 13.59 | 3463 | 439.5 | 7.88 |
| `unicode/utf8.ValidGreek` | 1024 | 2447 | 171.6 | 14.26 | 2226 | 86.06 | 25.87 | 13793 | 1320 | 10.45 |
| `unicode/utf8.ValidGreek` | 65536 | 158051 | 4571 | 34.58 | 143549 | 3717 | 38.62 | 879182 | 75078 | 11.71 |
| `unicode/utf8.ValidHan` | 8 | 11.42 | 23.16 | 0.49 | 12.02 | 12.29 | 0.98 | 108.9 | 114.6 | 0.95 |
| `unicode/utf8.ValidHan` | 16 | 17.24 | 26.87 | 0.64 | 16.93 | 17.55 | 0.96 | 189.8 | 195.3 | 0.97 |
| `unicode/utf8.ValidHan` | 32 | 28.93 | 36.85 | 0.79 | 28.31 | 28.92 | 0.98 | 361.5 | 366.5 | 0.99 |
| `unicode/utf8.ValidHan` | 64 | 51.73 | 67.58 | 0.77 | 51.41 | 52.00 | 0.99 | 720.2 | 723.0 | 1.00 |
| `unicode/utf8.ValidHan` | 128 | 105.6 | 69.83 | 1.51 | 104.6 | 27.19 | 3.85 | 1389 | 333.5 | 4.16 |
| `unicode/utf8.ValidHan` | 256 | 196.6 | 116.4 | 1.69 | 196.0 | 39.86 | 4.92 | 2733 | 441.1 | 6.20 |
| `unicode/utf8.ValidHan` | 1024 | 748.1 | 171.7 | 4.36 | 747.2 | 86.05 | 8.68 | 10813 | 1320 | 8.19 |
| `unicode/utf8.ValidHan` | 65536 | 47033 | 4578 | 10.27 | 47015 | 3717 | 12.65 | 688954 | 75177 | 9.16 |
| `unicode/utf8.ValidString` | 8 | 12.92 | 13.54 | 0.95 | 9.537 | 10.38 | 0.92 | 125.9 | 132.4 | 0.95 |
| `unicode/utf8.ValidString` | 16 | 14.46 | 15.09 | 0.96 | 12.31 | 12.30 | 1.00 | 148.9 | 155.9 | 0.96 |
| `unicode/utf8.ValidString` | 32 | 18.78 | 19.39 | 0.97 | 16.92 | 16.92 | 1.00 | 177.9 | 185.3 | 0.96 |
| `unicode/utf8.ValidString` | 64 | 26.77 | 27.38 | 0.98 | 26.15 | 26.14 | 1.00 | 228.2 | 236.0 | 0.97 |
| `unicode/utf8.ValidString` | 128 | 43.41 | 44.01 | 0.99 | 44.61 | 44.63 | 1.00 | 330.5 | 337.9 | 0.98 |
| `unicode/utf8.ValidString` | 256 | 77.58 | 31.86 | 2.44 | 81.44 | 17.61 | 4.62 | 533.2 | 150.7 | 3.54 |
| `unicode/utf8.ValidString` | 1024 | 281.2 | 40.66 | 6.92 | 302.7 | 28.65 | 10.57 | 1759 | 259.6 | 6.78 |
| `unicode/utf8.ValidString` | 65536 | 17017 | 669.3 | 25.43 | 18898 | 654.9 | 28.86 | 104023 | 13244 | 7.85 |
| `unicode/utf8.RuneCount` | 8 | 6.041 | 7.793 | 0.78 | 7.691 | 6.487 | 1.19 | 24.13 | 27.86 | 0.87 |
| `unicode/utf8.RuneCount` | 16 | 9.442 | 10.47 | 0.90 | 12.61 | 9.828 | 1.28 | 39.58 | 43.53 | 0.91 |
| `unicode/utf8.RuneCount` | 32 | 15.44 | 16.96 | 0.91 | 23.40 | 16.12 | 1.45 | 70.79 | 74.36 | 0.95 |
| `unicode/utf8.RuneCount` | 64 | 33.13 | 35.81 | 0.93 | 43.06 | 24.92 | 1.73 | 139.9 | 144.4 | 0.97 |
| `unicode/utf8.RuneCount` | 128 | 52.34 | 23.98 | 2.18 | 86.72 | 9.713 | 8.93 | 263.2 | 73.73 | 3.57 |
| `unicode/utf8.RuneCount` | 256 | 91.72 | 25.71 | 3.57 | 165.3 | 11.46 | 14.42 | 512.9 | 122.3 | 4.19 |
| `unicode/utf8.RuneCount` | 1024 | 327.8 | 33.67 | 9.74 | 637.7 | 22.93 | 27.81 | 2005 | 231.1 | 8.68 |
| `unicode/utf8.RuneCount` | 65536 | 20166 | 660.8 | 30.52 | 40286 | 648.5 | 62.12 | 127620 | 13207 | 9.66 |
| `unicode/utf8.RuneCountGreek` | 8 | 14.77 | 16.31 | 0.91 | 12.64 | 14.01 | 0.90 | 103.8 | 103.3 | 1.00 |
| `unicode/utf8.RuneCountGreek` | 16 | 21.85 | 23.08 | 0.95 | 20.94 | 22.46 | 0.93 | 166.9 | 167.0 | 1.00 |
| `unicode/utf8.RuneCountGreek` | 32 | 41.25 | 42.47 | 0.97 | 40.64 | 42.15 | 0.96 | 315.6 | 317.0 | 1.00 |
| `unicode/utf8.RuneCountGreek` | 64 | 78.10 | 79.34 | 0.98 | 79.06 | 80.58 | 0.98 | 604.1 | 606.9 | 1.00 |
| `unicode/utf8.RuneCountGreek` | 128 | 154.5 | 68.24 | 2.26 | 159.6 | 37.57 | 4.25 | 1189 | 356.6 | 3.33 |
| `unicode/utf8.RuneCountGreek` | 256 | 296.7 | 123.7 | 2.40 | 307.9 | 51.66 | 5.96 | 2351 | 471.3 | 4.99 |
| `unicode/utf8.RuneCountGreek` | 1024 | 1153 | 185.8 | 6.21 | 1204 | 101.6 | 11.85 | 9350 | 1391 | 6.72 |
| `unicode/utf8.RuneCountGreek` | 65536 | 72935 | 5267 | 13.85 | 79207 | 4096 | 19.34 | 595115 | 75016 | 7.93 |
| `unicode/utf8.RuneCountHan` | 8 | 12.93 | 14.78 | 0.87 | 12.33 | 11.70 | 1.05 | 95.73 | 93.60 | 1.02 |
| `unicode/utf8.RuneCountHan` | 16 | 21.85 | 23.69 | 0.92 | 21.83 | 21.54 | 1.01 | 186.8 | 186.2 | 1.00 |
| `unicode/utf8.RuneCountHan` | 32 | 37.54 | 39.40 | 0.95 | 39.42 | 39.43 | 1.00 | 341.4 | 342.3 | 1.00 |
| `unicode/utf8.RuneCountHan` | 64 | 71.02 | 72.93 | 0.97 | 76.19 | 76.38 | 1.00 | 678.4 | 687.6 | 0.99 |
| `unicode/utf8.RuneCountHan` | 128 | 143.0 | 68.72 | 2.08 | 154.7 | 37.77 | 4.10 | 1327 | 358.3 | 3.70 |
| `unicode/utf8.RuneCountHan` | 256 | 275.2 | 123.4 | 2.23 | 298.6 | 52.13 | 5.73 | 2644 | 471.8 | 5.60 |
| `unicode/utf8.RuneCountHan` | 1024 | 1062 | 184.1 | 5.77 | 1165 | 101.9 | 11.43 | 10500 | 1390 | 7.55 |
| `unicode/utf8.RuneCountHan` | 65536 | 67194 | 5272 | 12.75 | 73884 | 4094 | 18.05 | 671258 | 75253 | 8.92 |
| `unicode/utf8.RuneCountInString` | 8 | 13.84 | 14.15 | 0.98 | 12.32 | 13.54 | 0.91 | 103.9 | 105.3 | 0.99 |
| `unicode/utf8.RuneCountInString` | 16 | 20.93 | 21.25 | 0.98 | 19.71 | 21.54 | 0.92 | 167.3 | 170.0 | 0.98 |
| `unicode/utf8.RuneCountInString` | 32 | 40.33 | 41.36 | 0.98 | 38.46 | 40.94 | 0.94 | 318.1 | 318.3 | 1.00 |
| `unicode/utf8.RuneCountInString` | 64 | 77.24 | 77.51 | 1.00 | 72.35 | 79.44 | 0.91 | 608.2 | 608.4 | 1.00 |
| `unicode/utf8.RuneCountInString` | 128 | 153.6 | 75.29 | 2.04 | 145.2 | 44.29 | 3.28 | 1192 | 390.9 | 3.05 |
| `unicode/utf8.RuneCountInString` | 256 | 295.7 | 129.1 | 2.29 | 281.0 | 58.23 | 4.83 | 2355 | 523.7 | 4.50 |
| `unicode/utf8.RuneCountInString` | 1024 | 1151 | 192.1 | 5.99 | 1095 | 110.0 | 9.95 | 9344 | 1409 | 6.63 |
| `unicode/utf8.RuneCountInString` | 65536 | 72942 | 5281 | 13.81 | 72284 | 4094 | 17.66 | 595561 | 75168 | 7.92 |
| `unicode/utf16.Decode` | 8 | 44.85 | 43.11 | 1.04 | 27.15 | 32.07 | 0.85 | 150.0 | 158.3 | 0.95 |
| `unicode/utf16.Decode` | 16 | 48.48 | 45.57 | 1.06 | 33.07 | 36.97 | 0.89 | 193.0 | 200.2 | 0.96 |
| `unicode/utf16.Decode` | 32 | 57.12 | 54.49 | 1.05 | 44.99 | 49.14 | 0.92 | 280.2 | 288.4 | 0.97 |
| `unicode/utf16.Decode` | 64 | 90.33 | 87.44 | 1.03 | 95.75 | 101.3 | 0.95 | 478.3 | 481.8 | 0.99 |
| `unicode/utf16.Decode` | 128 | 130.7 | 76.69 | 1.70 | 152.2 | 57.78 | 2.63 | 833.3 | 214.8 | 3.88 |
| `unicode/utf16.Decode` | 1024 | 709.3 | 185.8 | 3.82 | 1013 | 161.4 | 6.28 | 5819 | 643.2 | 9.05 |
| `unicode/utf16.Decode` | 65536 | 41725 | 7550 | 5.53 | 61927 | 7161 | 8.65 | 437207 | 102464 | 4.27 |
| `unicode/utf16.DecodePairs` | 8 | 44.92 | 42.89 | 1.05 | 27.18 | 31.05 | 0.88 | 150.3 | 157.6 | 0.95 |
| `unicode/utf16.DecodePairs` | 16 | 48.33 | 45.90 | 1.05 | 32.81 | 36.72 | 0.89 | 207.2 | 213.6 | 0.97 |
| `unicode/utf16.DecodePairs` | 32 | 57.08 | 54.46 | 1.05 | 43.60 | 47.46 | 0.92 | 308.4 | 312.8 | 0.99 |
| `unicode/utf16.DecodePairs` | 64 | 75.02 | 72.13 | 1.04 | 74.25 | 78.56 | 0.95 | 520.8 | 527.0 | 0.99 |
| `unicode/utf16.DecodePairs` | 128 | 124.3 | 137.0 | 0.91 | 143.3 | 149.0 | 0.96 | 932.0 | 960.7 | 0.97 |
| `unicode/utf16.DecodePairs` | 1024 | 721.7 | 733.9 | 0.98 | 986.5 | 993.6 | 0.99 | 6599 | 6613 | 1.00 |
| `unicode/utf16.DecodePairs` | 65536 | 42819 | 42825 | 1.00 | 60475 | 60433 | 1.00 | 479994 | 479614 | 1.00 |
| `unicode/utf16.Encode` | 8 | 37.08 | 35.26 | 1.05 | 17.86 | 22.17 | 0.81 | 139.4 | 143.6 | 0.97 |
| `unicode/utf16.Encode` | 16 | 38.32 | 35.86 | 1.07 | 20.07 | 25.00 | 0.80 | 168.1 | 171.4 | 0.98 |
| `unicode/utf16.Encode` | 32 | 40.90 | 38.54 | 1.06 | 25.21 | 29.42 | 0.86 | 210.9 | 214.6 | 0.98 |
| `unicode/utf16.Encode` | 64 | 53.00 | 51.20 | 1.04 | 34.56 | 38.80 | 0.89 | 293.3 | 295.2 | 0.99 |
| `unicode/utf16.Encode` | 128 | 74.07 | 73.54 | 1.01 | 53.56 | 57.72 | 0.93 | 453.7 | 450.7 | 1.01 |
| `unicode/utf16.Encode` | 1024 | 411.3 | 208.9 | 1.97 | 330.7 | 95.43 | 3.47 | 2661 | 732.2 | 3.63 |
| `unicode/utf16.Encode` | 65536 | 23374 | 9653 | 2.42 | 19880 | 3699 | 5.37 | 160491 | 36542 | 4.39 |
| `unicode/utf16.EncodePairs` | 8 | 37.06 | 36.96 | 1.00 | 17.88 | 22.26 | 0.80 | 140.8 | 143.2 | 0.98 |
| `unicode/utf16.EncodePairs` | 16 | 38.39 | 35.66 | 1.08 | 20.02 | 25.40 | 0.79 | 168.5 | 172.4 | 0.98 |
| `unicode/utf16.EncodePairs` | 32 | 41.11 | 40.64 | 1.01 | 26.07 | 30.09 | 0.87 | 229.2 | 232.1 | 0.99 |
| `unicode/utf16.EncodePairs` | 64 | 54.16 | 51.36 | 1.05 | 36.36 | 40.91 | 0.89 | 332.9 | 334.5 | 1.00 |
| `unicode/utf16.EncodePairs` | 128 | 76.89 | 74.06 | 1.04 | 56.48 | 61.55 | 0.92 | 539.0 | 542.8 | 0.99 |
| `unicode/utf16.EncodePairs` | 1024 | 434.7 | 434.6 | 1.00 | 360.1 | 376.4 | 0.96 | 3349 | 3363 | 1.00 |
| `unicode/utf16.EncodePairs` | 65536 | 25028 | 24153 | 1.04 | 21789 | 21811 | 1.00 | 232356 | 232772 | 1.00 |
| `bytes.ToValidUTF8` | 8 | 56.47 | 47.91 | 1.18 | 38.69 | 46.04 | 0.84 | 174.7 | 182.6 | 0.96 |
| `bytes.ToValidUTF8` | 16 | 77.78 | 72.73 | 1.07 | 50.97 | 57.42 | 0.89 | 202.6 | 213.4 | 0.95 |
| `bytes.ToValidUTF8` | 32 | 122.9 | 114.7 | 1.07 | 70.37 | 79.53 | 0.88 | 264.5 | 269.5 | 0.98 |
| `bytes.ToValidUTF8` | 64 | 211.5 | 38.86 | 5.44 | 114.3 | 43.54 | 2.63 | 384.1 | 182.1 | 2.11 |
| `bytes.ToValidUTF8` | 128 | 389.1 | 44.40 | 8.76 | 201.1 | 49.29 | 4.08 | 613.4 | 196.9 | 3.12 |
| `bytes.ToValidUTF8` | 1024 | 2879 | 82.24 | 35.01 | 1404 | 103.0 | 13.63 | 3865 | 374.5 | 10.32 |
| `bytes.ToValidUTF8` | 65536 | 182348 | 3572 | 51.05 | 88307 | 4799 | 18.40 | 280108 | 52923 | 5.29 |
| `bytes.ToValidUTF8Greek` | 8 | 73.69 | 70.61 | 1.04 | 45.62 | 58.58 | 0.78 | 204.9 | 213.6 | 0.96 |
| `bytes.ToValidUTF8Greek` | 16 | 113.4 | 112.7 | 1.01 | 72.75 | 80.01 | 0.91 | 273.6 | 280.9 | 0.97 |
| `bytes.ToValidUTF8Greek` | 32 | 194.1 | 198.6 | 0.98 | 110.4 | 123.8 | 0.89 | 402.3 | 409.4 | 0.98 |
| `bytes.ToValidUTF8Greek` | 64 | 357.4 | 383.7 | 0.93 | 195.0 | 221.1 | 0.88 | 648.2 | 705.8 | 0.92 |
| `bytes.ToValidUTF8Greek` | 128 | 677.3 | 724.9 | 0.93 | 368.2 | 395.6 | 0.93 | 1145 | 1207 | 0.95 |
| `bytes.ToValidUTF8Greek` | 1024 | 5382 | 224.9 | 23.93 | 2777 | 152.1 | 18.26 | 8151 | 1601 | 5.09 |
| `bytes.ToValidUTF8Greek` | 65536 | 327576 | 6678 | 49.05 | 175629 | 5783 | 30.37 | 552945 | 121037 | 4.57 |
| `strings.ToValidUTF8` | 8 | 32.62 | 33.68 | 0.97 | 23.73 | 25.86 | 0.92 | 222.0 | 230.8 | 0.96 |
| `strings.ToValidUTF8` | 16 | 34.85 | 36.06 | 0.97 | 28.00 | 29.87 | 0.94 | 246.4 | 253.8 | 0.97 |
| `strings.ToValidUTF8` | 32 | 39.40 | 41.62 | 0.95 | 37.50 | 39.44 | 0.95 | 295.1 | 303.6 | 0.97 |
| `strings.ToValidUTF8` | 64 | 57.55 | 65.32 | 0.88 | 63.96 | 66.32 | 0.96 | 392.3 | 398.1 | 0.99 |
| `strings.ToValidUTF8` | 128 | 79.51 | 41.77 | 1.90 | 104.9 | 38.88 | 2.70 | 602.3 | 214.9 | 2.80 |
| `strings.ToValidUTF8` | 1024 | 369.9 | 81.73 | 4.53 | 665.4 | 93.72 | 7.10 | 3183 | 375.2 | 8.48 |
| `strings.ToValidUTF8` | 65536 | 22117 | 3569 | 6.20 | 42384 | 4658 | 9.10 | 232786 | 53100 | 4.38 |
| `strings.ToValidUTF8Greek` | 8 | 34.79 | 36.07 | 0.96 | 27.08 | 28.31 | 0.96 | 244.3 | 247.1 | 0.99 |
| `strings.ToValidUTF8Greek` | 16 | 39.10 | 40.74 | 0.96 | 38.51 | 33.73 | 1.14 | 283.4 | 287.1 | 0.99 |
| `strings.ToValidUTF8Greek` | 32 | 49.56 | 52.56 | 0.94 | 48.50 | 46.45 | 1.04 | 366.0 | 362.5 | 1.01 |
| `strings.ToValidUTF8Greek` | 64 | 68.66 | 73.49 | 0.93 | 73.84 | 70.35 | 1.05 | 506.8 | 517.7 | 0.98 |
| `strings.ToValidUTF8Greek` | 128 | 116.2 | 141.1 | 0.82 | 128.1 | 136.5 | 0.94 | 801.2 | 877.5 | 0.91 |
| `strings.ToValidUTF8Greek` | 1024 | 681.3 | 221.4 | 3.08 | 800.7 | 143.1 | 5.60 | 4950 | 1587 | 3.12 |
| `strings.ToValidUTF8Greek` | 65536 | 42281 | 6681 | 6.33 | 50896 | 5754 | 8.85 | 344876 | 119640 | 2.88 |

`Valid`, `ValidString`, `RuneCount` and `RuneCountInString` begin at 128 bytes. Data that is not ASCII is checked with vectors when 128 bytes or more are left behind the ASCII at its start, and with 32 bytes in a vector from 256. `Decode` begins at 64 words (128 bytes), `Encode` at 128 runes (512 bytes), `bytes.ToValidUTF8` at 64 bytes and that of `strings` at 128.

### Where a row is not 1.5 times as fast

From where a version has begun there is none. `ValidString` begins at 256 bytes: at 128 it was 1.42 times as fast through gcc.

Where a version has not begun, or leaves the data to the ported code, both columns run the same code: `Valid` and `RuneCount` below 128 bytes, `ValidString` below 256, `Decode` below 128, `Encode` below 512, `strings.ToValidUTF8` below 128 and `bytes.ToValidUTF8` below 64, and `DecodePairs` and `EncodePairs`, whose first block has a pair. Those rows differ by the comparisons before the ported code and by one more call. Some rows of `Valid` through gcc are 8 to 14 ns apart; a program is not slower than it was before the vectors ("Short calls" at the top).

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

Measured again in step 25.10 (see "What step 25.10 measured again").

A case is the number of bytes of the text. A case of `often-N` has a byte that ends a run in every few.

| function | size | gcc: ported, ns | SIMD, ns | times as fast | clang: ported, ns | SIMD, ns | times as fast | native: ported, ns | SIMD, ns | times as fast |
|---|---|---|---|---|---|---|---|---|---|---|
| `strconv.AppendQuote` | 8 | 288.1 | 55.31 | 5.21 | 211.4 | 23.45 | 9.01 | 433.3 | 124.9 | 3.47 |
| `strconv.AppendQuote` | 64 | 2012 | 62.21 | 32.34 | 1495 | 37.39 | 39.98 | 3141 | 153.4 | 20.48 |
| `strconv.AppendQuote` | 1024 | 31593 | 114.5 | 275.92 | 23373 | 85.23 | 274.23 | 49211 | 394.7 | 124.68 |
| `strconv.AppendQuote` | 65536 | 2025348 | 3155 | 641.95 | 1504113 | 3129 | 480.70 | 3169342 | 35754 | 88.64 |
| `strconv.AppendQuote` | often-64 | 1981 | 558.1 | 3.55 | 1454 | 593.3 | 2.45 | 3275 | 1506 | 2.17 |
| `strconv.AppendQuote` | often-1024 | 31088 | 7999 | 3.89 | 22820 | 9078 | 2.51 | 51575 | 21951 | 2.35 |
| `strconv.CanBackquote` | 8 | 28.27 | 11.87 | 2.38 | 18.14 | 13.53 | 1.34 | 155.1 | 76.02 | 2.04 |
| `strconv.CanBackquote` | 64 | 206.2 | 23.58 | 8.74 | 126.7 | 18.77 | 6.75 | 1148 | 103.1 | 11.13 |
| `strconv.CanBackquote` | 1024 | 3158 | 59.89 | 52.73 | 1898 | 53.75 | 35.31 | 17854 | 320.0 | 55.79 |
| `strconv.CanBackquote` | 65536 | 201538 | 1937 | 104.05 | 120862 | 1931 | 62.59 | 1145744 | 13851 | 82.72 |
| `strconv.Unquote` | 8 | 50.17 | 55.11 | 0.91 | 53.97 | 56.31 | 0.96 | 382.9 | 415.5 | 0.92 |
| `strconv.Unquote` | 64 | 355.4 | 172.4 | 2.06 | 419.6 | 179.2 | 2.34 | 2185 | 1071 | 2.04 |
| `strconv.Unquote` | 1024 | 5127 | 256.5 | 19.99 | 6066 | 261.9 | 23.16 | 31120 | 1575 | 19.76 |
| `strconv.Unquote` | 65536 | 327509 | 4992 | 65.61 | 384578 | 4968 | 77.41 | 2021582 | 71312 | 28.35 |
| `strconv.Unquote` | often-64 | 285.0 | 321.7 | 0.89 | 340.8 | 371.4 | 0.92 | 1824 | 2261 | 0.81 |
| `strconv.Unquote` | often-1024 | 3818 | 4276 | 0.89 | 4737 | 5204 | 0.91 | 25034 | 32126 | 0.78 |
| `html.EscapeString` | 8 | 41.22 | 44.44 | 0.93 | 22.47 | 23.40 | 0.96 | 266.7 | 279.0 | 0.96 |
| `html.EscapeString` | 64 | 175.5 | 163.6 | 1.07 | 42.34 | 43.64 | 0.97 | 954.6 | 971.2 | 0.98 |
| `html.EscapeString` | 128 | 335.6 | 53.51 | 6.27 | 68.81 | 45.70 | 1.51 | 1729 | 301.9 | 5.73 |
| `html.EscapeString` | 1024 | 2510 | 92.40 | 27.16 | 418.4 | 85.62 | 4.89 | 12594 | 532.1 | 23.67 |
| `html.EscapeString` | 65536 | 160283 | 3875 | 41.36 | 26581 | 3856 | 6.89 | 838075 | 57288 | 14.63 |
| `html.EscapeString` | often-64 | 406.1 | 407.8 | 1.00 | 131.7 | 134.7 | 0.98 | 2195 | 2230 | 0.98 |
| `html.EscapeString` | often-1024 | 6181 | 6766 | 0.91 | 1822 | 2689 | 0.68 | 33004 | 32631 | 1.01 |
| `net/url.Escape` | 8 | 8.888 | 10.03 | 0.89 | 8.605 | 9.241 | 0.93 | 85.14 | 94.51 | 0.90 |
| `net/url.Escape` | 64 | 31.39 | 32.64 | 0.96 | 26.75 | 27.05 | 0.99 | 446.8 | 454.9 | 0.98 |
| `net/url.Escape` | 128 | 51.25 | 52.30 | 0.98 | 51.33 | 51.64 | 0.99 | 850.4 | 857.5 | 0.99 |
| `net/url.Escape` | 256 | 90.58 | 51.30 | 1.77 | 90.68 | 41.99 | 2.16 | 1658 | 184.0 | 9.01 |
| `net/url.Escape` | 1024 | 326.9 | 98.73 | 3.31 | 326.7 | 69.59 | 4.69 | 6510 | 371.3 | 17.53 |
| `net/url.Escape` | 65536 | 20646 | 4078 | 5.06 | 20185 | 2565 | 7.87 | 413664 | 16277 | 25.41 |
| `net/url.Escape` | often-64 | 123.5 | 124.2 | 0.99 | 117.8 | 123.5 | 0.95 | 1306 | 1308 | 1.00 |
| `net/url.Escape` | often-1024 | 1581 | 1622 | 0.97 | 1508 | 1524 | 0.99 | 18453 | 18554 | 0.99 |
| `net/url.Unescape` | 8 | 17.24 | 21.59 | 0.80 | 14.77 | 15.69 | 0.94 | 80.66 | 93.66 | 0.86 |
| `net/url.Unescape` | 64 | 74.72 | 40.43 | 1.85 | 72.03 | 21.84 | 3.30 | 371.1 | 122.0 | 3.04 |
| `net/url.Unescape` | 128 | 133.9 | 55.88 | 2.40 | 131.1 | 34.58 | 3.79 | 692.6 | 142.2 | 4.87 |
| `net/url.Unescape` | 256 | 251.8 | 56.89 | 4.43 | 249.2 | 36.39 | 6.85 | 1339 | 169.2 | 7.91 |
| `net/url.Unescape` | 1024 | 960.6 | 72.21 | 13.30 | 957.1 | 51.50 | 18.58 | 5211 | 286.3 | 18.20 |
| `net/url.Unescape` | 65536 | 60470 | 1758 | 34.40 | 60402 | 1933 | 31.25 | 330439 | 9838 | 33.59 |
| `net/url.Unescape` | often-64 | 124.6 | 137.7 | 0.90 | 142.4 | 159.5 | 0.89 | 964.8 | 912.7 | 1.06 |
| `net/url.Unescape` | often-1024 | 789.5 | 658.8 | 1.20 | 733.2 | 868.8 | 0.84 | 6472 | 4572 | 1.42 |
| `net/url.ValidEncoded` | 8 | 11.68 | 12.00 | 0.97 | 10.45 | 10.45 | 1.00 | 136.0 | 140.2 | 0.97 |
| `net/url.ValidEncoded` | 64 | 67.79 | 28.48 | 2.38 | 68.22 | 23.01 | 2.96 | 906.4 | 128.8 | 7.04 |
| `net/url.ValidEncoded` | 128 | 139.3 | 44.61 | 3.12 | 138.3 | 38.60 | 3.58 | 1784 | 149.7 | 11.92 |
| `net/url.ValidEncoded` | 256 | 266.2 | 49.73 | 5.35 | 268.8 | 41.45 | 6.48 | 3540 | 187.1 | 18.92 |
| `net/url.ValidEncoded` | 1024 | 1035 | 97.03 | 10.67 | 1034 | 68.91 | 15.01 | 14097 | 371.7 | 37.93 |
| `net/url.ValidEncoded` | 65536 | 65019 | 4103 | 15.85 | 65203 | 2561 | 25.46 | 899230 | 16291 | 55.20 |
| `net/url.ValidEncoded` | often-64 | 67.36 | 78.63 | 0.86 | 70.51 | 74.18 | 0.95 | 844.0 | 904.2 | 0.93 |
| `net/url.ValidEncoded` | often-1024 | 919.0 | 937.0 | 0.98 | 921.7 | 931.7 | 0.99 | 13001 | 13094 | 0.99 |
| `net/url.ValidUserinfo` | 8 | 13.83 | 10.77 | 1.28 | 12.30 | 12.91 | 0.95 | 75.39 | 78.92 | 0.96 |
| `net/url.ValidUserinfo` | 64 | 68.36 | 29.45 | 2.32 | 67.75 | 24.00 | 2.82 | 484.7 | 130.7 | 3.71 |
| `net/url.ValidUserinfo` | 128 | 134.9 | 45.05 | 2.99 | 135.3 | 38.77 | 3.49 | 933.0 | 150.4 | 6.20 |
| `net/url.ValidUserinfo` | 256 | 260.0 | 51.25 | 5.07 | 263.0 | 42.70 | 6.16 | 1873 | 187.8 | 9.97 |
| `net/url.ValidUserinfo` | 1024 | 1007 | 98.05 | 10.27 | 996.9 | 69.76 | 14.29 | 7387 | 371.4 | 19.89 |
| `net/url.ValidUserinfo` | 65536 | 63848 | 3994 | 15.99 | 64509 | 2565 | 25.15 | 470175 | 16289 | 28.86 |
| `net/url.ValidUserinfo` | often-64 | 67.57 | 78.12 | 0.86 | 80.29 | 83.42 | 0.96 | 526.9 | 609.1 | 0.87 |
| `net/url.ValidUserinfo` | often-1024 | 894.0 | 913.0 | 0.98 | 1143 | 1063 | 1.08 | 8097 | 8156 | 0.99 |
| `net/url.StringContainsCTLByte` | 8 | 7.093 | 7.149 | 0.99 | 7.069 | 7.991 | 0.88 | 46.31 | 49.92 | 0.93 |
| `net/url.StringContainsCTLByte` | 64 | 40.91 | 21.41 | 1.91 | 42.43 | 16.92 | 2.51 | 247.9 | 90.40 | 2.74 |
| `net/url.StringContainsCTLByte` | 128 | 69.51 | 36.10 | 1.93 | 86.67 | 30.29 | 2.86 | 468.3 | 106.9 | 4.38 |
| `net/url.StringContainsCTLByte` | 256 | 128.6 | 40.30 | 3.19 | 165.4 | 33.12 | 4.99 | 903.7 | 133.5 | 6.77 |
| `net/url.StringContainsCTLByte` | 1024 | 482.9 | 55.31 | 8.73 | 637.6 | 48.97 | 13.02 | 3528 | 246.7 | 14.30 |
| `net/url.StringContainsCTLByte` | 65536 | 30276 | 1932 | 15.67 | 40311 | 1615 | 24.96 | 225722 | 9733 | 23.19 |
| `net/url.StringContainsCTLByte` | often-64 | 39.96 | 21.43 | 1.86 | 42.44 | 16.99 | 2.50 | 245.2 | 90.26 | 2.72 |
| `net/url.StringContainsCTLByte` | often-1024 | 482.6 | 55.35 | 8.72 | 637.4 | 48.94 | 13.02 | 3524 | 247.5 | 14.24 |
| `internal/jsonwire.AppendEscaped` | 8 | 50.04 | 37.74 | 1.33 | 21.22 | 21.59 | 0.98 | 134.4 | 138.7 | 0.97 |
| `internal/jsonwire.AppendEscaped` | 64 | 171.5 | 55.20 | 3.11 | 86.43 | 37.24 | 2.32 | 824.5 | 126.5 | 6.52 |
| `internal/jsonwire.AppendEscaped` | 1024 | 2253 | 116.0 | 19.42 | 1429 | 88.87 | 16.08 | 12577 | 370.0 | 33.99 |
| `internal/jsonwire.AppendEscaped` | 65536 | 142355 | 3785 | 37.61 | 91678 | 3756 | 24.41 | 806198 | 15824 | 50.95 |
| `internal/jsonwire.AppendEscaped` | often-64 | 211.5 | 241.8 | 0.87 | 173.8 | 214.7 | 0.81 | 1084 | 1157 | 0.94 |
| `internal/jsonwire.AppendEscaped` | often-1024 | 2980 | 3349 | 0.89 | 2771 | 3236 | 0.86 | 16884 | 17375 | 0.97 |
| `internal/jsonwire.AppendPlain` | 8 | 52.60 | 52.49 | 1.00 | 24.00 | 24.29 | 0.99 | 86.22 | 93.58 | 0.92 |
| `internal/jsonwire.AppendPlain` | 64 | 190.7 | 54.58 | 3.49 | 81.05 | 36.88 | 2.20 | 390.9 | 128.2 | 3.05 |
| `internal/jsonwire.AppendPlain` | 1024 | 2568 | 105.5 | 24.34 | 976.1 | 83.40 | 11.70 | 5554 | 334.6 | 16.60 |
| `internal/jsonwire.AppendPlain` | 65536 | 162669 | 3146 | 51.71 | 61582 | 3130 | 19.67 | 355242 | 13390 | 26.53 |
| `internal/jsonwire.AppendPlain` | often-64 | 241.8 | 256.3 | 0.94 | 159.5 | 198.4 | 0.80 | 649.1 | 758.4 | 0.86 |
| `internal/jsonwire.AppendPlain` | often-1024 | 3402 | 3433 | 0.99 | 2371 | 2855 | 0.83 | 9802 | 9917 | 0.99 |
| `internal/jsonwire.Unquote` | 8 | 20.36 | 21.12 | 0.96 | 13.54 | 15.99 | 0.85 | 61.50 | 65.27 | 0.94 |
| `internal/jsonwire.Unquote` | 64 | 105.7 | 58.36 | 1.81 | 99.78 | 47.16 | 2.12 | 329.1 | 202.8 | 1.62 |
| `internal/jsonwire.Unquote` | 1024 | 1582 | 107.0 | 14.79 | 1582 | 97.00 | 16.31 | 4784 | 425.1 | 11.25 |
| `internal/jsonwire.Unquote` | 65536 | 100833 | 3151 | 32.00 | 100839 | 3132 | 32.20 | 305289 | 13590 | 22.46 |
| `internal/jsonwire.Unquote` | often-64 | 88.70 | 97.30 | 0.91 | 81.19 | 102.3 | 0.79 | 330.8 | 361.5 | 0.92 |
| `internal/jsonwire.Unquote` | often-1024 | 1372 | 1317 | 1.04 | 1269 | 1504 | 0.84 | 4839 | 5292 | 0.91 |
| `encoding/json.ScanWhile` | 8 | 36.02 | 43.16 | 0.83 | 39.68 | 33.00 | 1.20 | 269.4 | 183.4 | 1.47 |
| `encoding/json.ScanWhile` | 64 | 163.8 | 45.38 | 3.61 | 202.6 | 34.74 | 5.83 | 1294 | 209.6 | 6.17 |
| `encoding/json.ScanWhile` | 128 | 301.9 | 60.40 | 5.00 | 379.4 | 48.42 | 7.84 | 2466 | 221.5 | 11.13 |
| `encoding/json.ScanWhile` | 1024 | 2230 | 81.65 | 27.31 | 2859 | 72.91 | 39.21 | 18741 | 417.5 | 44.89 |
| `encoding/json.ScanWhile` | 65536 | 141029 | 1970 | 71.59 | 181345 | 1962 | 92.43 | 1200683 | 13896 | 86.40 |
| `encoding/json.ScanWhileIndented` | - | 4636 | 3987 | 1.16 | 4716 | 3863 | 1.22 | 22318 | 18908 | 1.18 |
| `encoding/json.Peek` | 8 | 13.21 | 16.62 | 0.79 | 10.76 | 13.82 | 0.78 | 103.6 | 114.9 | 0.90 |
| `encoding/json.Peek` | 64 | 72.24 | 31.78 | 2.27 | 70.12 | 27.99 | 2.51 | 683.1 | 219.0 | 3.12 |
| `encoding/json.Peek` | 128 | 131.3 | 47.14 | 2.79 | 129.2 | 42.20 | 3.06 | 1327 | 232.7 | 5.70 |
| `encoding/json.Peek` | 1024 | 957.7 | 72.47 | 13.22 | 955.3 | 63.68 | 15.00 | 10364 | 429.9 | 24.11 |
| `encoding/json.Peek` | 65536 | 60488 | 1953 | 30.97 | 60450 | 1944 | 31.10 | 661602 | 13906 | 47.58 |
| `encoding/json.NonSpace` | 8 | 15.83 | 16.11 | 0.98 | 7.074 | 9.632 | 0.73 | 87.59 | 88.97 | 0.98 |
| `encoding/json.NonSpace` | 64 | 66.29 | 24.34 | 2.72 | 50.73 | 10.15 | 5.00 | 597.5 | 77.77 | 7.68 |
| `encoding/json.NonSpace` | 128 | 115.6 | 37.83 | 3.06 | 90.19 | 20.13 | 4.48 | 1171 | 97.88 | 11.96 |
| `encoding/json.NonSpace` | 1024 | 804.5 | 59.57 | 13.51 | 640.9 | 47.16 | 13.59 | 9242 | 291.0 | 31.76 |
| `encoding/json.NonSpace` | 65536 | 50392 | 1936 | 26.03 | 40293 | 1921 | 20.98 | 589712 | 13719 | 42.99 |
| `encoding/json.StringEnd` | 8 | 13.23 | 16.94 | 0.78 | 6.156 | 7.852 | 0.78 | 27.29 | 27.67 | 0.99 |
| `encoding/json.StringEnd` | 64 | 55.95 | 37.40 | 1.50 | 40.64 | 19.69 | 2.06 | 200.0 | 103.7 | 1.93 |
| `encoding/json.StringEnd` | 128 | 94.46 | 51.69 | 1.83 | 89.22 | 34.21 | 2.61 | 381.3 | 116.8 | 3.26 |
| `encoding/json.StringEnd` | 1024 | 645.2 | 70.73 | 9.12 | 641.1 | 53.26 | 12.04 | 2937 | 261.9 | 11.21 |
| `encoding/json.StringEnd` | 65536 | 40332 | 1956 | 20.62 | 40420 | 1782 | 22.68 | 186847 | 10457 | 17.87 |
| `encoding/json.DecodeUnquote` | 8 | 26.50 | 27.76 | 0.95 | 14.27 | 14.74 | 0.97 | 66.71 | 72.89 | 0.92 |
| `encoding/json.DecodeUnquote` | 64 | 98.65 | 43.24 | 2.28 | 74.78 | 29.28 | 2.55 | 305.0 | 111.6 | 2.73 |
| `encoding/json.DecodeUnquote` | 128 | 177.3 | 57.54 | 3.08 | 133.8 | 42.54 | 3.15 | 570.0 | 130.4 | 4.37 |
| `encoding/json.DecodeUnquote` | 1024 | 1279 | 77.72 | 16.46 | 960.4 | 62.73 | 15.31 | 4314 | 285.8 | 15.09 |
| `encoding/json.DecodeUnquote` | 65536 | 80620 | 1954 | 41.26 | 60400 | 1937 | 31.18 | 274819 | 10860 | 25.31 |
| `encoding/json.AppendHTMLEscape` | 8 | 17.85 | 22.31 | 0.80 | 15.95 | 18.16 | 0.88 | 83.61 | 67.26 | 1.24 |
| `encoding/json.AppendHTMLEscape` | 64 | 63.82 | 39.93 | 1.60 | 77.94 | 24.46 | 3.19 | 466.3 | 94.20 | 4.95 |
| `encoding/json.AppendHTMLEscape` | 1024 | 665.6 | 88.37 | 7.53 | 1058 | 71.43 | 14.81 | 6779 | 315.2 | 21.51 |
| `encoding/json.AppendHTMLEscape` | 65536 | 41620 | 3283 | 12.68 | 67897 | 3288 | 20.65 | 434781 | 13488 | 32.23 |
| `encoding/json.AppendHTMLEscape` | often-64 | 164.3 | 201.4 | 0.82 | 144.8 | 177.2 | 0.82 | 881.4 | 798.5 | 1.10 |
| `encoding/json.AppendHTMLEscape` | often-1024 | 2452 | 2786 | 0.88 | 2166 | 2583 | 0.84 | 13821 | 11632 | 1.19 |
| `encoding/json.EqualFold` | 8 | 18.75 | 20.91 | 0.90 | 15.38 | 17.84 | 0.86 | 133.0 | 137.5 | 0.97 |
| `encoding/json.EqualFold` | 64 | 134.3 | 16.00 | 8.39 | 103.0 | 14.16 | 7.27 | 825.3 | 114.3 | 7.22 |
| `encoding/json.EqualFold` | 128 | 258.0 | 24.62 | 10.48 | 194.6 | 21.53 | 9.04 | 1603 | 159.3 | 10.06 |
| `encoding/json.EqualFold` | 1024 | 2004 | 145.2 | 13.80 | 1480 | 130.5 | 11.34 | 12536 | 802.7 | 15.62 |
| `encoding/json.EqualFold` | 65536 | 130700 | 8838 | 14.79 | 94026 | 7579 | 12.41 | 802864 | 46566 | 17.24 |
| `internal/bytescan.QuotedRun` | 8 | 15.18 | 18.24 | 0.83 | 6.457 | 7.835 | 0.82 | 55.84 | 54.91 | 1.02 |
| `internal/bytescan.QuotedRun` | 64 | 56.03 | 23.56 | 2.38 | 40.88 | 9.851 | 4.15 | 368.7 | 74.59 | 4.94 |
| `internal/bytescan.QuotedRun` | 1024 | 646.0 | 57.49 | 11.24 | 642.2 | 46.72 | 13.75 | 5628 | 288.8 | 19.49 |
| `internal/bytescan.QuotedRun` | 65536 | 40287 | 1934 | 20.83 | 40313 | 1921 | 20.99 | 363303 | 13319 | 27.28 |
| `internal/bytescan.BackquoteRun` | 8 | 15.08 | 14.95 | 1.01 | 9.540 | 10.01 | 0.95 | 50.21 | 49.54 | 1.01 |
| `internal/bytescan.BackquoteRun` | 64 | 56.00 | 20.74 | 2.70 | 60.25 | 9.849 | 6.12 | 345.8 | 69.84 | 4.95 |
| `internal/bytescan.BackquoteRun` | 1024 | 645.9 | 55.53 | 11.63 | 796.5 | 48.45 | 16.44 | 5297 | 299.8 | 17.67 |
| `internal/bytescan.BackquoteRun` | 65536 | 40315 | 1929 | 20.90 | 50417 | 1921 | 26.25 | 337961 | 13706 | 24.66 |
| `internal/bytescan.JSONRun` | 8 | 15.11 | 15.07 | 1.00 | 7.385 | 7.155 | 1.03 | 52.22 | 51.32 | 1.02 |
| `internal/bytescan.JSONRun` | 64 | 56.29 | 19.34 | 2.91 | 42.77 | 8.922 | 4.79 | 360.7 | 65.26 | 5.53 |
| `internal/bytescan.JSONRun` | 1024 | 645.9 | 52.70 | 12.26 | 641.0 | 45.90 | 13.97 | 5561 | 237.4 | 23.42 |
| `internal/bytescan.JSONRun` | 65536 | 40287 | 1926 | 20.92 | 40323 | 1916 | 21.05 | 356139 | 10755 | 33.11 |
| `internal/bytescan.JSONHTMLRun` | 8 | 14.46 | 14.23 | 1.02 | 5.649 | 6.804 | 0.83 | 75.28 | 76.38 | 0.99 |
| `internal/bytescan.JSONHTMLRun` | 64 | 68.25 | 21.46 | 3.18 | 45.59 | 9.865 | 4.62 | 541.7 | 76.06 | 7.12 |
| `internal/bytescan.JSONHTMLRun` | 1024 | 954.3 | 65.18 | 14.64 | 594.9 | 49.44 | 12.03 | 8379 | 294.0 | 28.50 |
| `internal/bytescan.JSONHTMLRun` | 65536 | 60406 | 2561 | 23.59 | 37684 | 1923 | 19.60 | 535699 | 13845 | 38.69 |
| `internal/bytescan.HTMLRun` | 8 | 14.00 | 12.99 | 1.08 | 6.087 | 6.819 | 0.89 | 59.55 | 61.13 | 0.97 |
| `internal/bytescan.HTMLRun` | 64 | 50.22 | 19.96 | 2.52 | 32.40 | 9.264 | 3.50 | 413.8 | 69.96 | 5.91 |
| `internal/bytescan.HTMLRun` | 1024 | 640.4 | 53.76 | 11.91 | 327.3 | 47.35 | 6.91 | 6432 | 271.7 | 23.67 |
| `internal/bytescan.HTMLRun` | 65536 | 40285 | 1927 | 20.91 | 20164 | 1921 | 10.50 | 410607 | 12148 | 33.80 |
| `internal/bytescan.MarkRun` | 8 | 15.10 | 15.10 | 1.00 | 7.689 | 7.689 | 1.00 | 52.16 | 51.79 | 1.01 |
| `internal/bytescan.MarkRun` | 64 | 55.74 | 20.10 | 2.77 | 47.95 | 9.533 | 5.03 | 367.1 | 68.10 | 5.39 |
| `internal/bytescan.MarkRun` | 1024 | 645.9 | 52.83 | 12.23 | 637.8 | 45.75 | 13.94 | 5582 | 268.9 | 20.76 |
| `internal/bytescan.MarkRun` | 65536 | 40309 | 1925 | 20.94 | 40346 | 1918 | 21.04 | 356314 | 11981 | 29.74 |
| `internal/bytescan.SpaceRun` | 8 | 14.07 | 13.43 | 1.05 | 5.314 | 5.902 | 0.90 | 46.22 | 46.17 | 1.00 |
| `internal/bytescan.SpaceRun` | 64 | 51.97 | 20.36 | 2.55 | 31.06 | 9.234 | 3.36 | 316.6 | 70.45 | 4.49 |
| `internal/bytescan.SpaceRun` | 1024 | 640.3 | 55.77 | 11.48 | 483.4 | 47.25 | 10.23 | 4878 | 285.6 | 17.08 |
| `internal/bytescan.SpaceRun` | 65536 | 40293 | 1928 | 20.90 | 30241 | 1919 | 15.76 | 310787 | 13718 | 22.66 |
| `internal/bytescan.QuoteRun` | 8 | 12.93 | 13.23 | 0.98 | 5.367 | 5.944 | 0.90 | 31.06 | 32.31 | 0.96 |
| `internal/bytescan.QuoteRun` | 64 | 45.92 | 18.43 | 2.49 | 31.08 | 8.003 | 3.88 | 192.3 | 58.67 | 3.28 |
| `internal/bytescan.QuoteRun` | 1024 | 488.8 | 52.13 | 9.38 | 483.4 | 40.45 | 11.95 | 2839 | 226.9 | 12.51 |
| `internal/bytescan.QuoteRun` | 65536 | 30225 | 1750 | 17.27 | 30230 | 1500 | 20.15 | 179940 | 10389 | 17.32 |
| `internal/bytescan.UnreservedRun` | 8 | 13.47 | 13.76 | 0.98 | 9.235 | 10.77 | 0.86 | 76.97 | 79.09 | 0.97 |
| `internal/bytescan.UnreservedRun` | 64 | 48.37 | 23.60 | 2.05 | 70.74 | 12.00 | 5.89 | 551.1 | 85.45 | 6.45 |
| `internal/bytescan.UnreservedRun` | 1024 | 591.0 | 92.70 | 6.38 | 956.2 | 59.80 | 15.99 | 8612 | 336.8 | 25.57 |
| `internal/bytescan.UnreservedRun` | 65536 | 37210 | 4130 | 9.01 | 60450 | 2553 | 23.68 | 550709 | 16150 | 34.10 |
| `internal/bytescan.CTLFreeRun` | 8 | 12.92 | 13.23 | 0.98 | 5.316 | 7.397 | 0.72 | 31.16 | 32.33 | 0.96 |
| `internal/bytescan.CTLFreeRun` | 64 | 46.03 | 19.81 | 2.32 | 31.07 | 8.236 | 3.77 | 192.0 | 58.57 | 3.28 |
| `internal/bytescan.CTLFreeRun` | 1024 | 488.5 | 53.03 | 9.21 | 483.4 | 42.59 | 11.35 | 2816 | 218.8 | 12.87 |
| `internal/bytescan.CTLFreeRun` | 65536 | 30242 | 1924 | 15.72 | 30216 | 1603 | 18.85 | 180227 | 9763 | 18.46 |
| `internal/bytescan.PercentRun` | 8 | 12.94 | 13.24 | 0.98 | 7.387 | 5.934 | 1.24 | 31.01 | 32.87 | 0.94 |
| `internal/bytescan.PercentRun` | 64 | 45.93 | 18.46 | 2.49 | 42.77 | 8.617 | 4.96 | 191.1 | 59.78 | 3.20 |
| `internal/bytescan.PercentRun` | 1024 | 488.8 | 51.65 | 9.46 | 636.7 | 40.44 | 15.74 | 2826 | 220.1 | 12.84 |
| `internal/bytescan.PercentRun` | 65536 | 30228 | 1751 | 17.26 | 40280 | 1295 | 31.10 | 181163 | 9691 | 18.69 |

### Where a row of step 25.5 is not 1.5 times as fast

From where a version has begun, in data with long runs, none but `ScanWhileIndented`, the white space of a whole indented document (1.16 to 1.22): its runs are a few bytes long, and the rows of `ScanWhile` are one run.

`html.EscapeString` begins at 128 bytes and `url.escape` at 256: below, one compiler or more did not reach 1.5 times. That gives up 3 to 6 times at 64 bytes with gcc and natively. `stringEnd` of `encoding/json` reads 7 bytes by its loop before it asks for a run (8 before), with which a string of 64 bytes is 1.50 times as fast through gcc and not 1.49; a string of 8 bytes is 4 ns slower than the ported code through gcc, as it was.

In the cases `often-N`, where a byte that ends a run stands in every few, most versions are as fast as Go's loop or slower, down to 0.7: there is nothing to skip, and the version pays one comparison more for a byte.

In the cases of 8 bytes, which the loops read, many versions are slower by 2 to 5 ns through C.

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

Measured again in step 25.10 (see "What step 25.10 measured again"). A case of a decoding is the number of characters; `lines-N` has them in lines of 76 with `\r\n`, as in a mail.

| function | size | gcc: ported, ns | SIMD, ns | times as fast | clang: ported, ns | SIMD, ns | times as fast | native: ported, ns | SIMD, ns | times as fast |
|---|---|---|---|---|---|---|---|---|---|---|
| `encoding/hex.Encode` | 8 | 17.91 | 18.12 | 0.99 | 10.89 | 12.07 | 0.90 | 59.29 | 63.07 | 0.94 |
| `encoding/hex.Encode` | 16 | 25.50 | 24.69 | 1.03 | 17.71 | 11.60 | 1.53 | 108.8 | 63.11 | 1.72 |
| `encoding/hex.Encode` | 32 | 39.64 | 25.12 | 1.58 | 32.06 | 11.78 | 2.72 | 208.1 | 66.39 | 3.13 |
| `encoding/hex.Encode` | 64 | 67.30 | 33.57 | 2.00 | 61.02 | 16.44 | 3.71 | 415.1 | 85.04 | 4.88 |
| `encoding/hex.Encode` | 128 | 130.1 | 28.27 | 4.60 | 126.4 | 15.48 | 8.17 | 813.1 | 130.6 | 6.23 |
| `encoding/hex.Encode` | 1024 | 956.5 | 76.24 | 12.55 | 952.8 | 58.21 | 16.37 | 6425 | 708.1 | 9.07 |
| `encoding/hex.Encode` | 65536 | 60609 | 3983 | 15.22 | 60552 | 3201 | 18.92 | 413707 | 41157 | 10.05 |
| `encoding/hex.Decode` | 8 | 15.99 | 16.22 | 0.99 | 9.502 | 9.737 | 0.98 | 44.51 | 40.72 | 1.09 |
| `encoding/hex.Decode` | 16 | 19.86 | 19.39 | 1.02 | 13.43 | 13.94 | 0.96 | 78.69 | 70.55 | 1.12 |
| `encoding/hex.Decode` | 32 | 29.14 | 28.49 | 1.02 | 21.48 | 22.09 | 0.97 | 146.3 | 129.8 | 1.13 |
| `encoding/hex.Decode` | 64 | 46.68 | 45.37 | 1.03 | 37.60 | 38.26 | 0.98 | 291.7 | 258.1 | 1.13 |
| `encoding/hex.Decode` | 128 | 85.88 | 41.43 | 2.07 | 78.28 | 24.43 | 3.20 | 563.9 | 158.3 | 3.56 |
| `encoding/hex.Decode` | 1024 | 573.9 | 162.7 | 3.53 | 534.1 | 66.71 | 8.01 | 4364 | 1039 | 4.20 |
| `encoding/hex.Decode` | 65536 | 35873 | 8889 | 4.04 | 33377 | 3306 | 10.10 | 278591 | 64699 | 4.31 |
| `encoding/hex.Dump` | 8 | 437.0 | 439.5 | 0.99 | 448.5 | 451.8 | 0.99 | 917.7 | 922.8 | 0.99 |
| `encoding/hex.Dump` | 16 | 551.9 | 72.70 | 7.59 | 559.2 | 47.25 | 11.83 | 1149 | 265.9 | 4.32 |
| `encoding/hex.Dump` | 32 | 1059 | 100.1 | 10.58 | 1088 | 66.89 | 16.27 | 2104 | 369.8 | 5.69 |
| `encoding/hex.Dump` | 64 | 2073 | 156.8 | 13.22 | 2139 | 99.67 | 21.46 | 4036 | 574.0 | 7.03 |
| `encoding/hex.Dump` | 128 | 4124 | 272.4 | 15.14 | 4238 | 168.9 | 25.09 | 7884 | 970.5 | 8.12 |
| `encoding/hex.Dump` | 1024 | 32461 | 1904 | 17.05 | 33766 | 1144 | 29.52 | 62334 | 6496 | 9.60 |
| `encoding/hex.Dump` | 65536 | 2086542 | 121463 | 17.18 | 2176294 | 72527 | 30.01 | 4154468 | 578458 | 7.18 |
| `encoding/base64.Encode` | 8 | 20.05 | 19.93 | 1.01 | 13.25 | 14.11 | 0.94 | 67.11 | 71.41 | 0.94 |
| `encoding/base64.Encode` | 16 | 26.51 | 26.16 | 1.01 | 17.97 | 19.17 | 0.94 | 131.4 | 136.3 | 0.96 |
| `encoding/base64.Encode` | 32 | 36.11 | 28.73 | 1.26 | 26.48 | 22.19 | 1.19 | 240.2 | 181.3 | 1.32 |
| `encoding/base64.Encode` | 64 | 56.32 | 36.07 | 1.56 | 44.69 | 26.81 | 1.67 | 482.2 | 211.0 | 2.29 |
| `encoding/base64.Encode` | 1024 | 652.5 | 104.1 | 6.27 | 573.3 | 99.68 | 5.75 | 7453 | 981.7 | 7.59 |
| `encoding/base64.Encode` | 65536 | 40664 | 5090 | 7.99 | 36172 | 5083 | 7.12 | 477116 | 54406 | 8.77 |
| `encoding/base64.Decode` | 8 | 53.64 | 53.63 | 1.00 | 29.60 | 30.75 | 0.96 | 116.1 | 114.9 | 1.01 |
| `encoding/base64.Decode` | 16 | 65.49 | 66.81 | 0.98 | 35.58 | 36.90 | 0.96 | 175.8 | 174.3 | 1.01 |
| `encoding/base64.Decode` | 32 | 92.70 | 49.00 | 1.89 | 48.11 | 30.48 | 1.58 | 290.3 | 200.8 | 1.45 |
| `encoding/base64.Decode` | 64 | 149.0 | 65.55 | 2.27 | 72.76 | 38.52 | 1.89 | 513.8 | 281.5 | 1.83 |
| `encoding/base64.Decode` | 1024 | 1844 | 296.1 | 6.23 | 816.1 | 167.6 | 4.87 | 7221 | 1695 | 4.26 |
| `encoding/base64.Decode` | 65536 | 115742 | 14781 | 7.83 | 50414 | 8173 | 6.17 | 456940 | 97425 | 4.69 |
| `encoding/base64.Decode` | lines-1024 | 1982 | 903.5 | 2.19 | 956.6 | 601.5 | 1.59 | 7855 | 4013 | 1.96 |
| `encoding/base64.Decode` | lines-65536 | 123715 | 52108 | 2.37 | 58821 | 34079 | 1.73 | 497438 | 240283 | 2.07 |
| `encoding/base64.StripNewlines` | 8 | 13.85 | 14.16 | 0.98 | 7.387 | 7.384 | 1.00 | 35.68 | 35.65 | 1.00 |
| `encoding/base64.StripNewlines` | 16 | 18.78 | 16.72 | 1.12 | 12.62 | 6.458 | 1.95 | 61.44 | 17.72 | 3.47 |
| `encoding/base64.StripNewlines` | 32 | 28.61 | 18.11 | 1.58 | 22.46 | 7.694 | 2.92 | 112.4 | 22.77 | 4.94 |
| `encoding/base64.StripNewlines` | 64 | 55.69 | 18.99 | 2.93 | 51.69 | 10.15 | 5.09 | 223.0 | 33.04 | 6.75 |
| `encoding/base64.StripNewlines` | 1024 | 646.8 | 93.40 | 6.93 | 641.8 | 89.88 | 7.14 | 3298 | 350.1 | 9.42 |
| `encoding/base64.StripNewlines` | 65536 | 40313 | 5062 | 7.96 | 40322 | 5054 | 7.98 | 210238 | 21150 | 9.94 |
| `encoding/base64.StripNewlines` | lines-1024 | 924.1 | 285.8 | 3.23 | 900.8 | 200.8 | 4.49 | 4620 | 1525 | 3.03 |
| `encoding/base64.StripNewlines` | lines-65536 | 58316 | 17051 | 3.42 | 66451 | 12990 | 5.12 | 299013 | 94563 | 3.16 |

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

`hash/adler32` adds 16 or 32 bytes at once. `slices` has no body of its own for one type argument, so a generic function asks what its element type is: its size and, for a type of 1 byte, whether it is an integer or a bool, which for a named type it asks of the runtime (`runtime.TypeOf` of a zero value). The versions with vectors are for elements of 1 byte, from 64 on (`hash/adler32`: from 128 bytes). For every other type, and for shorter slices, Go's loop runs.

Measured again in step 25.10 (see "What step 25.10 measured again").

A case is the number of bytes of the slice. `Index` searches for a value that is not there, `Equal` and `Compare` get equal slices, `IsSorted` a sorted one, and `Compact` one without repeats.

| function | size | gcc: ported, ns | SIMD, ns | times as fast | clang: ported, ns | SIMD, ns | times as fast | native: ported, ns | SIMD, ns | times as fast |
|---|---|---|---|---|---|---|---|---|---|---|
| `slices.IndexUint8` | 8 | 12.78 | 15.72 | 0.81 | 4.779 | 5.540 | 0.86 | 26.55 | 26.91 | 0.99 |
| `slices.IndexUint8` | 64 | 37.58 | 23.42 | 1.60 | 22.79 | 9.540 | 2.39 | 153.4 | 50.37 | 3.05 |
| `slices.IndexUint8` | 1024 | 333.3 | 33.54 | 9.94 | 327.6 | 20.94 | 15.64 | 2213 | 228.2 | 9.70 |
| `slices.IndexUint8` | 65536 | 20170 | 688.1 | 29.31 | 20146 | 659.4 | 30.55 | 140687 | 12191 | 11.54 |
| `slices.IndexNamed` | 8 | 12.64 | 15.71 | 0.80 | 4.640 | 5.465 | 0.85 | 26.17 | 27.40 | 0.96 |
| `slices.IndexNamed` | 64 | 36.40 | 23.49 | 1.55 | 22.45 | 9.058 | 2.48 | 146.4 | 61.02 | 2.40 |
| `slices.IndexNamed` | 1024 | 332.0 | 33.55 | 9.90 | 327.9 | 20.92 | 15.67 | 2094 | 237.2 | 8.83 |
| `slices.IndexNamed` | 65536 | 20157 | 688.0 | 29.30 | 20195 | 659.6 | 30.62 | 133236 | 12177 | 10.94 |
| `slices.CompareUint8` | 8 | 14.36 | 18.15 | 0.79 | 8.307 | 12.65 | 0.66 | 157.1 | 157.6 | 1.00 |
| `slices.CompareUint8` | 64 | 49.45 | 29.83 | 1.66 | 42.74 | 20.18 | 2.12 | 1166 | 86.00 | 13.56 |
| `slices.CompareUint8` | 1024 | 646.7 | 45.61 | 14.18 | 641.5 | 33.55 | 19.12 | 18179 | 288.9 | 62.92 |
| `slices.CompareUint8` | 65536 | 40274 | 1297 | 31.05 | 40330 | 1287 | 31.34 | 1262246 | 17141 | 73.64 |
| `slices.IsSortedUint8` | 8 | 17.07 | 17.07 | 1.00 | 8.279 | 9.523 | 0.87 | 107.9 | 110.2 | 0.98 |
| `slices.IsSortedUint8` | 64 | 51.49 | 22.24 | 2.32 | 43.04 | 9.338 | 4.61 | 822.9 | 79.92 | 10.30 |
| `slices.IsSortedUint8` | 1024 | 649.5 | 40.07 | 16.21 | 637.9 | 27.27 | 23.39 | 12982 | 517.2 | 25.10 |
| `slices.IsSortedUint8` | 65536 | 40289 | 1607 | 25.07 | 40291 | 1337 | 30.14 | 839351 | 30227 | 27.77 |
| `slices.IsSortedInt8` | 8 | 17.10 | 16.97 | 1.01 | 7.766 | 9.648 | 0.80 | 113.7 | 110.8 | 1.03 |
| `slices.IsSortedInt8` | 64 | 51.51 | 21.48 | 2.40 | 33.02 | 9.235 | 3.58 | 846.2 | 79.98 | 10.58 |
| `slices.IsSortedInt8` | 1024 | 650.0 | 38.78 | 16.76 | 483.6 | 25.93 | 18.65 | 13421 | 502.3 | 26.72 |
| `slices.IsSortedInt8` | 65536 | 40339 | 1605 | 25.13 | 30227 | 1281 | 23.60 | 852794 | 30117 | 28.32 |
| `slices.EqualUint8` | 8 | 16.53 | 16.33 | 1.01 | 7.078 | 7.282 | 0.97 | 37.28 | 37.65 | 0.99 |
| `slices.EqualUint8` | 64 | 50.59 | 21.17 | 2.39 | 42.47 | 5.852 | 7.26 | 213.1 | 51.00 | 4.18 |
| `slices.EqualUint8` | 1024 | 640.3 | 36.35 | 17.61 | 636.9 | 20.97 | 30.37 | 3097 | 75.84 | 40.84 |
| `slices.EqualUint8` | 65536 | 40288 | 1289 | 31.26 | 40300 | 1276 | 31.58 | 207019 | 1864 | 111.06 |
| `slices.CompactUint8` | 8 | 23.86 | 29.39 | 0.81 | 6.790 | 7.544 | 0.90 | 32.15 | 42.58 | 0.76 |
| `slices.CompactUint8` | 64 | 49.62 | 30.19 | 1.64 | 24.88 | 10.34 | 2.41 | 222.6 | 82.40 | 2.70 |
| `slices.CompactUint8` | 1024 | 498.4 | 46.20 | 10.79 | 328.3 | 27.13 | 12.10 | 3349 | 429.7 | 7.79 |
| `slices.CompactUint8` | 65536 | 30235 | 1390 | 21.75 | 20629 | 1306 | 15.80 | 213570 | 24482 | 8.72 |
| `slices.ReverseUint8` | 8 | 15.50 | 15.23 | 1.02 | 7.915 | 10.22 | 0.77 | 34.33 | 34.33 | 1.00 |
| `slices.ReverseUint8` | 64 | 62.45 | 20.54 | 3.04 | 52.98 | 9.607 | 5.51 | 211.6 | 40.30 | 5.25 |
| `slices.ReverseUint8` | 1024 | 775.4 | 39.28 | 19.74 | 753.1 | 26.26 | 28.68 | 3257 | 279.5 | 11.65 |
| `slices.ReverseUint8` | 65536 | 50025 | 1503 | 33.28 | 49366 | 1492 | 33.09 | 208486 | 16651 | 12.52 |
| `hash/adler32.Checksum` | 8 | 18.59 | 24.26 | 0.77 | 13.26 | 9.968 | 1.33 | 56.29 | 58.78 | 0.96 |
| `hash/adler32.Checksum` | 64 | 41.28 | 45.56 | 0.91 | 37.82 | 37.11 | 1.02 | 322.2 | 330.8 | 0.97 |
| `hash/adler32.Checksum` | 128 | 70.38 | 39.95 | 1.76 | 65.92 | 36.79 | 1.79 | 627.0 | 204.3 | 3.07 |
| `hash/adler32.Checksum` | 1024 | 446.3 | 123.5 | 3.61 | 477.2 | 81.97 | 5.82 | 4805 | 669.2 | 7.18 |
| `hash/adler32.Checksum` | 65536 | 27342 | 5681 | 4.81 | 29474 | 3772 | 7.81 | 381849 | 36924 | 10.34 |

### Where a row of step 25.7 is not 1.5 times as fast

From 64 bytes on there is none: every version is 1.5 times as fast or more with all three compilers.

In the cases of 8 bytes, which run Go's loop, many versions are slower than the ported code, by 2 to 5 ns with gcc and clang and up to 11 natively: what chooses them is in front of the loop. `update` of `hash/adler32` begins at 128 bytes (64 before): at 64 it was 1.46 times as fast through gcc. The versions stay. `docs/QUESTIONS.md` has the question.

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

Measured again in step 25.10 (see "What step 25.10 measured again").

A case of `matchLen` is the number of bytes that are the same; `differ-N` are 258 bytes that differ at place N, the usual call. A case of `bulkHash4` and of the tables that are moved down is bytes. A case of `bitLength` and `canEncodeLen` is symbols. `canReuse` and `EstimatedBits` have the tables of a block, whose sizes are fixed.

| function | size | gcc: ported, ns | SIMD, ns | times as fast | clang: ported, ns | SIMD, ns | times as fast | native: ported, ns | SIMD, ns | times as fast |
|---|---|---|---|---|---|---|---|---|---|---|
| `compress/flate.matchLen` | differ-3 | 37.82 | 20.12 | 1.88 | 7.383 | 8.315 | 0.89 | 57.49 | 59.40 | 0.97 |
| `compress/flate.matchLen` | differ-20 | 77.52 | 19.81 | 3.91 | 7.823 | 7.318 | 1.07 | 142.5 | 87.78 | 1.62 |
| `compress/flate.matchLen` | 8 | 37.51 | 19.71 | 1.90 | 7.381 | 8.618 | 0.86 | 73.12 | 81.44 | 0.90 |
| `compress/flate.matchLen` | 16 | 57.23 | 38.13 | 1.50 | 7.086 | 10.95 | 0.65 | 116.1 | 124.3 | 0.93 |
| `compress/flate.matchLen` | 32 | 97.11 | 19.86 | 4.89 | 9.547 | 6.602 | 1.45 | 200.9 | 77.33 | 2.60 |
| `compress/flate.matchLen` | 64 | 177.7 | 20.38 | 8.72 | 14.47 | 8.315 | 1.74 | 363.7 | 95.36 | 3.81 |
| `compress/flate.matchLen` | 258 | 659.3 | 37.28 | 17.69 | 44.97 | 25.61 | 1.76 | 1340 | 152.4 | 8.79 |
| `compress/flate.matchLen` | 1024 | 2579 | 54.05 | 47.72 | 168.0 | 42.97 | 3.91 | 5236 | 292.8 | 17.88 |
| `compress/flate.matchLen` | 65536 | 164388 | 1622 | 101.35 | 11764 | 1587 | 7.41 | 332128 | 12053 | 27.56 |
| `compress/flate.bulkHash4` | 8 | 19.07 | 22.55 | 0.85 | 8.592 | 11.50 | 0.75 | 61.43 | 62.60 | 0.98 |
| `compress/flate.bulkHash4` | 16 | 26.72 | 30.11 | 0.89 | 16.46 | 20.25 | 0.81 | 117.9 | 118.3 | 1.00 |
| `compress/flate.bulkHash4` | 32 | 42.97 | 46.27 | 0.93 | 30.76 | 36.43 | 0.84 | 227.2 | 227.0 | 1.00 |
| `compress/flate.bulkHash4` | 64 | 75.48 | 79.38 | 0.95 | 62.89 | 68.82 | 0.91 | 450.8 | 444.6 | 1.01 |
| `compress/flate.bulkHash4` | 128 | 140.6 | 58.38 | 2.41 | 132.3 | 47.29 | 2.80 | 886.5 | 272.3 | 3.26 |
| `compress/flate.bulkHash4` | 258 | 273.1 | 69.35 | 3.94 | 263.4 | 59.31 | 4.44 | 1769 | 426.7 | 4.15 |
| `compress/flate.bulkHash4` | 1024 | 1046 | 147.3 | 7.10 | 1034 | 119.3 | 8.67 | 6998 | 1319 | 5.31 |
| `compress/flate.bulkHash4` | 65536 | 66297 | 7135 | 9.29 | 66003 | 5986 | 11.03 | 444433 | 79046 | 5.62 |
| `compress/flate.bitLength` | 19 | 23.68 | 24.08 | 0.98 | 14.95 | 16.01 | 0.93 | 132.9 | 138.0 | 0.96 |
| `compress/flate.bitLength` | 30 | 29.10 | 29.16 | 1.00 | 22.47 | 23.44 | 0.96 | 197.5 | 202.7 | 0.97 |
| `compress/flate.bitLength` | 128 | 93.91 | 60.52 | 1.55 | 94.86 | 35.40 | 2.68 | 776.0 | 236.8 | 3.28 |
| `compress/flate.bitLength` | 286 | 190.7 | 115.6 | 1.65 | 204.2 | 74.45 | 2.74 | 1702 | 516.6 | 3.29 |
| `compress/flate.canEncodeLen` | 19 | 26.41 | 26.68 | 0.99 | 16.66 | 19.12 | 0.87 | 177.6 | 182.6 | 0.97 |
| `compress/flate.canEncodeLen` | 30 | 33.63 | 33.92 | 0.99 | 25.17 | 28.78 | 0.87 | 269.4 | 275.1 | 0.98 |
| `compress/flate.canEncodeLen` | 128 | 107.1 | 66.19 | 1.62 | 103.6 | 50.78 | 2.04 | 1095 | 310.2 | 3.53 |
| `compress/flate.canEncodeLen` | 286 | 222.8 | 131.2 | 1.70 | 217.0 | 108.9 | 1.99 | 2422 | 676.4 | 3.58 |
| `compress/flate.canReuse` | tables | 218.2 | 83.69 | 2.61 | 145.6 | 36.69 | 3.97 | 1851 | 536.1 | 3.45 |
| `compress/flate.tokens.EstimatedBits` | tables | 826.4 | 451.9 | 1.83 | 753.3 | 419.5 | 1.80 | 12496 | 4477 | 2.79 |
| `compress/flate.shiftPairTable` | 64 | 19.63 | 25.06 | 0.78 | 5.455 | 8.313 | 0.66 | 64.91 | 67.78 | 0.96 |
| `compress/flate.shiftPairTable` | 1024 | 112.3 | 117.0 | 0.96 | 49.66 | 51.22 | 0.97 | 877.8 | 881.7 | 1.00 |
| `compress/flate.shiftPairTable` | 4096 | 380.6 | 390.4 | 0.97 | 175.7 | 188.2 | 0.93 | 3478 | 3480 | 1.00 |
| `compress/flate.shiftPairTable` | 65536 | 5972 | 1152 | 5.18 | 2723 | 1130 | 2.41 | 55956 | 20967 | 2.67 |
| `compress/flate.shiftPairTable` | 131072 | 11892 | 2254 | 5.28 | 5433 | 2252 | 2.41 | 111776 | 42159 | 2.65 |
| `compress/flate.shiftPrevTable` | 64 | 21.34 | 26.89 | 0.79 | 4.407 | 7.257 | 0.61 | 65.23 | 73.32 | 0.89 |
| `compress/flate.shiftPrevTable` | 1024 | 135.1 | 140.4 | 0.96 | 28.63 | 31.13 | 0.92 | 878.8 | 881.9 | 1.00 |
| `compress/flate.shiftPrevTable` | 4096 | 484.1 | 486.9 | 0.99 | 113.5 | 116.3 | 0.98 | 3479 | 3505 | 0.99 |
| `compress/flate.shiftPrevTable` | 65536 | 7560 | 923.6 | 8.19 | 1700 | 916.6 | 1.85 | 55839 | 16778 | 3.33 |
| `compress/flate.shiftPrevTable` | 131072 | 15070 | 1809 | 8.33 | 3388 | 1812 | 1.87 | 111879 | 33574 | 3.33 |

A whole `Writer`, which is what the versions are for: 200000 bytes of text (sixteen words and some other bytes), ms, with `-no-simd` and with the vectors, the least of 15 runs of 100ms, load 25 to 35. `-no-simd` turns off the vectors of every package, and of this one almost all the time is its own.

| level | gcc | clang | native |
|---|---|---|---|
| -2 (Huffman only) | 1.42, 1.41 | 0.63, 0.61 | 6.06, 5.88 |
| 1 | 2.58, 1.94 | 1.40, 1.36 | 8.48, 7.73 |
| 6 | 7.45, 5.56 | 3.08, 3.05 | 19.4, 18.1 |
| 9 | 57.7, 50.0 | 45.9, 47.3 | 143, 131 |

What the rows say:

- `matchLen` below 64 bytes is slower than the ported code in some rows, through clang by at most 4 ns (7 become 11 for 16 bytes) and natively by at most 9 (73 become 81 for 8 bytes, which is met only at the end of a block; `differ-3`, the usual call, goes from 57 to 60). The first 8 bytes are compared as before; what costs is the size of the function.
- `bulkHash4` begins at 128 bytes: at 64 it was 1.42 times as fast through gcc. Below 128 the callers take `bulkHash4Generic`, so the rows below are that loop, and what the compiler makes of the benchmark around it.
- `bitLength` and `canEncodeLen` take the vectors from 128 symbols, which only the table of the literals has (257 to 286). At 64 symbols `canEncodeLen` was 1.3 to 1.4 times as fast through gcc and clang and `bitLength` 1.5 through gcc, and at 32 neither was more than 1.1 times as fast through gcc. The tables of the offsets (30) and of the code lengths (19) take the ported loop.
- The tables of the levels 3, 5 and 6 (`shiftPrevTable`, `shiftPairTable`) are moved down with vectors from 1024 entries on, and a compressor has 32768 and more: 1.9 to 8 times as fast. Shorter ones take the ported loop, after one test that costs up to 4 ns.
- `shiftTable` and `shiftChain` have no version. clang makes vectors of the two ported loops itself, and at the sizes of the tables the versions were not 1.5 times as fast ("Step 25.10: tried and not kept").

With AVX2 and without it (turned off in the source), ns at 65536 bytes, without and with. The load was 44 in the run without and 19 in the run with.

| function | gcc | clang | native |
|---|---|---|---|
| `matchLen` | 6660, 1642 | 7406, 1597 | 34624, 11337 |
| `bulkHash4` | 15592, 7133 | 15640, 6113 | 172994, 81385 |
| `shiftPairTable` | 5322, 1193 | 5679, 1153 | 47097, 21220 |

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

## The rest of the library (step 25.10)

The versions that no step before had named: step 25.10 went through the functions that the `PORT.md` files list. Each is measured against the ported loop. The benchmarks are in the `simd_test.vare` of each package.

Measured again in step 25.10 (see "What step 25.10 measured again").

A case is the number of bytes. The cases `Dense` have a byte that needs something in every 8, and `ShortLines` and `ShortCells` lines and cells of a few bytes, which take the ported loop: there both columns are the same.

| function | size | gcc: ported, ns | SIMD, ns | times as fast | clang: ported, ns | SIMD, ns | times as fast | native: ported, ns | SIMD, ns | times as fast |
|---|---|---|---|---|---|---|---|---|---|---|
| `archive/tar.ComputeChecksum` | 512 | 480.3 | 34.85 | 13.78 | 244.0 | 29.92 | 8.16 | 1476 | 256.1 | 5.76 |
| `archive/tar.IsASCII` | 8 | 8.605 | 9.533 | 0.90 | 12.30 | 10.46 | 1.18 | 45.15 | 49.11 | 0.92 |
| `archive/tar.IsASCII` | 64 | 48.28 | 25.08 | 1.93 | 82.06 | 23.96 | 3.42 | 298.5 | 71.54 | 4.17 |
| `archive/tar.IsASCII` | 1024 | 638.3 | 65.48 | 9.75 | 1267 | 75.17 | 16.86 | 4528 | 390.3 | 11.60 |
| `archive/tar.IsASCII` | 65536 | 40319 | 2563 | 15.73 | 80643 | 3508 | 22.99 | 290577 | 20826 | 13.95 |
| `archive/zip.FindSignatureInBlock` | 8 | 17.84 | 18.27 | 0.98 | 10.03 | 11.38 | 0.88 | 50.15 | 51.07 | 0.98 |
| `archive/zip.FindSignatureInBlock` | 64 | 58.94 | 62.22 | 0.95 | 46.90 | 52.00 | 0.90 | 287.5 | 285.1 | 1.01 |
| `archive/zip.FindSignatureInBlock` | 128 | 98.07 | 47.73 | 2.05 | 76.96 | 33.68 | 2.29 | 541.1 | 170.9 | 3.17 |
| `archive/zip.FindSignatureInBlock` | 1024 | 649.0 | 85.50 | 7.59 | 510.4 | 56.26 | 9.07 | 4161 | 504.3 | 8.25 |
| `archive/zip.FindSignatureInBlock` | 65536 | 40372 | 2889 | 13.97 | 37862 | 1832 | 20.67 | 266153 | 24527 | 10.85 |
| `archive/zip.DetectUTF8` | 8 | 28.59 | 28.28 | 1.01 | 15.37 | 15.37 | 1.00 | 147.7 | 147.9 | 1.00 |
| `archive/zip.DetectUTF8` | 64 | 206.0 | 10.46 | 19.69 | 100.0 | 7.696 | 12.99 | 1106 | 43.36 | 25.51 |
| `archive/zip.DetectUTF8` | 128 | 402.8 | 14.16 | 28.45 | 189.8 | 11.39 | 16.66 | 2190 | 56.86 | 38.52 |
| `archive/zip.DetectUTF8` | 1024 | 3158 | 65.85 | 47.96 | 1442 | 68.98 | 20.90 | 17397 | 277.7 | 62.65 |
| `archive/zip.DetectUTF8` | 65536 | 201571 | 3795 | 53.11 | 92062 | 3792 | 24.28 | 1112754 | 15801 | 70.42 |
| `compress/bzip2.UpdateCRC` | 8 | 10.38 | 11.58 | 0.90 | 9.234 | 10.22 | 0.90 | 32.75 | 59.38 | 0.55 |
| `compress/bzip2.UpdateCRC` | 64 | 148.8 | 84.75 | 1.76 | 145.8 | 70.81 | 2.06 | 240.5 | 150.8 | 1.59 |
| `compress/bzip2.UpdateCRC` | 1024 | 2806 | 132.5 | 21.18 | 2807 | 130.4 | 21.53 | 3804 | 424.7 | 8.96 |
| `compress/bzip2.UpdateCRC` | 65536 | 181273 | 5133 | 35.32 | 181751 | 5139 | 35.37 | 243527 | 19065 | 12.77 |
| `compress/lzw.IndexAbove` | 8 | 12.42 | 12.73 | 0.98 | 4.426 | 5.777 | 0.77 | 24.35 | 33.69 | 0.72 |
| `compress/lzw.IndexAbove` | 64 | 35.69 | 15.21 | 2.35 | 23.35 | 5.847 | 3.99 | 129.3 | 44.60 | 2.90 |
| `compress/lzw.IndexAbove` | 1024 | 331.2 | 45.44 | 7.29 | 326.5 | 28.93 | 11.29 | 1801 | 300.3 | 6.00 |
| `compress/lzw.IndexAbove` | 65536 | 20180 | 2227 | 9.06 | 20165 | 1587 | 12.71 | 114048 | 17186 | 6.64 |
| `encoding/base32.Encode` | 8 | 18.21 | 18.22 | 1.00 | 18.07 | 18.15 | 1.00 | 65.70 | 65.30 | 1.01 |
| `encoding/base32.Encode` | 64 | 48.41 | 48.58 | 1.00 | 53.20 | 53.18 | 1.00 | 396.1 | 397.7 | 1.00 |
| `encoding/base32.Encode` | 128 | 85.80 | 48.78 | 1.76 | 95.06 | 44.66 | 2.13 | 801.5 | 265.3 | 3.02 |
| `encoding/base32.Encode` | 256 | 158.5 | 76.05 | 2.08 | 177.9 | 67.77 | 2.63 | 1576 | 437.5 | 3.60 |
| `encoding/base32.Encode` | 1024 | 606.4 | 243.4 | 2.49 | 680.0 | 216.9 | 3.14 | 6150 | 1490 | 4.13 |
| `encoding/base32.Encode` | 65536 | 37733 | 14189 | 2.66 | 42324 | 12159 | 3.48 | 395121 | 87610 | 4.51 |
| `encoding/base32.Decode` | 8 | 26.36 | 25.67 | 1.03 | 18.41 | 18.52 | 0.99 | 118.0 | 118.1 | 1.00 |
| `encoding/base32.Decode` | 64 | 96.21 | 35.39 | 2.72 | 74.29 | 27.12 | 2.74 | 803.5 | 202.1 | 3.98 |
| `encoding/base32.Decode` | 128 | 174.2 | 47.55 | 3.66 | 138.3 | 37.27 | 3.71 | 1582 | 317.0 | 4.99 |
| `encoding/base32.Decode` | 256 | 329.5 | 72.38 | 4.55 | 272.7 | 58.20 | 4.69 | 3126 | 546.4 | 5.72 |
| `encoding/base32.Decode` | 1024 | 1268 | 223.2 | 5.68 | 1040 | 189.3 | 5.49 | 12445 | 1924 | 6.47 |
| `encoding/base32.Decode` | 65536 | 80047 | 12781 | 6.26 | 65763 | 10763 | 6.11 | 796262 | 117995 | 6.75 |
| `encoding/base32.HasNewlines` | 8 | 16.62 | 16.62 | 1.00 | 7.188 | 7.156 | 1.00 | 34.98 | 34.35 | 1.02 |
| `encoding/base32.HasNewlines` | 64 | 50.11 | 21.94 | 2.28 | 33.35 | 8.315 | 4.01 | 200.5 | 62.41 | 3.21 |
| `encoding/base32.HasNewlines` | 128 | 80.43 | 24.11 | 3.34 | 72.92 | 12.44 | 5.86 | 380.3 | 91.49 | 4.16 |
| `encoding/base32.HasNewlines` | 256 | 138.9 | 26.79 | 5.18 | 131.9 | 15.70 | 8.40 | 747.2 | 146.0 | 5.12 |
| `encoding/base32.HasNewlines` | 1024 | 492.8 | 62.25 | 7.92 | 486.3 | 45.23 | 10.75 | 2916 | 476.8 | 6.12 |
| `encoding/base32.HasNewlines` | 65536 | 30263 | 3173 | 9.54 | 30227 | 2533 | 11.93 | 186137 | 28346 | 6.57 |
| `encoding/base32.StripNewlines` | 8 | 17.15 | 17.09 | 1.00 | 11.06 | 11.07 | 1.00 | 43.66 | 44.15 | 0.99 |
| `encoding/base32.StripNewlines` | 64 | 58.70 | 23.79 | 2.47 | 55.46 | 14.35 | 3.86 | 258.6 | 62.55 | 4.13 |
| `encoding/base32.StripNewlines` | 128 | 105.8 | 37.73 | 2.80 | 100.9 | 27.10 | 3.72 | 513.0 | 167.6 | 3.06 |
| `encoding/base32.StripNewlines` | 256 | 202.0 | 77.68 | 2.60 | 194.7 | 51.46 | 3.78 | 1011 | 376.3 | 2.69 |
| `encoding/base32.StripNewlines` | 1024 | 759.9 | 301.3 | 2.52 | 816.0 | 184.5 | 4.42 | 3994 | 1491 | 2.68 |
| `encoding/base32.StripNewlines` | 65536 | 47821 | 18729 | 2.55 | 46975 | 10952 | 4.29 | 259871 | 96031 | 2.71 |
| `encoding/binary.DecodeValues` | 8 | 55.27 | 57.38 | 0.96 | 38.00 | 38.55 | 0.99 | 200.2 | 201.6 | 0.99 |
| `encoding/binary.DecodeValues` | 64 | 216.2 | 52.65 | 4.11 | 185.9 | 30.23 | 6.15 | 431.1 | 195.7 | 2.20 |
| `encoding/binary.DecodeValues` | 1024 | 2802 | 99.26 | 28.23 | 2699 | 68.16 | 39.60 | 4163 | 605.7 | 6.87 |
| `encoding/binary.DecodeValues` | 65536 | 176517 | 3227 | 54.70 | 171441 | 2574 | 66.60 | 254307 | 27071 | 9.39 |
| `encoding/csv.FieldNeedsQuotes` | 8 | 7.680 | 8.931 | 0.86 | 7.071 | 7.697 | 0.92 | 60.38 | 66.45 | 0.91 |
| `encoding/csv.FieldNeedsQuotes` | 64 | 47.96 | 10.77 | 4.45 | 46.77 | 8.000 | 5.85 | 427.6 | 59.92 | 7.14 |
| `encoding/csv.FieldNeedsQuotes` | 1024 | 638.2 | 75.39 | 8.47 | 636.9 | 78.16 | 8.15 | 6705 | 370.1 | 18.12 |
| `encoding/csv.FieldNeedsQuotes` | 65536 | 40330 | 4424 | 9.12 | 40319 | 4421 | 9.12 | 424472 | 20906 | 20.30 |
| `encoding/pem.RemoveSpacesAndTabs` | 8 | 13.42 | 14.25 | 0.94 | 8.028 | 9.222 | 0.87 | 40.98 | 44.82 | 0.91 |
| `encoding/pem.RemoveSpacesAndTabs` | 64 | 55.99 | 56.99 | 0.98 | 51.02 | 52.32 | 0.98 | 279.3 | 260.0 | 1.07 |
| `encoding/pem.RemoveSpacesAndTabs` | 128 | 96.54 | 47.94 | 2.01 | 99.48 | 31.86 | 3.12 | 541.7 | 239.0 | 2.27 |
| `encoding/pem.RemoveSpacesAndTabs` | 1024 | 740.6 | 313.1 | 2.37 | 831.9 | 186.9 | 4.45 | 4096 | 1567 | 2.61 |
| `encoding/pem.RemoveSpacesAndTabs` | 65536 | 47652 | 18729 | 2.54 | 47083 | 10750 | 4.38 | 261713 | 97054 | 2.70 |
| `fmt.Hex` | 8 | 133.4 | 136.8 | 0.98 | 129.1 | 131.1 | 0.98 | 771.1 | 773.2 | 1.00 |
| `fmt.Hex` | 64 | 418.5 | 129.5 | 3.23 | 395.4 | 104.3 | 3.79 | 1912 | 771.1 | 2.48 |
| `fmt.Hex` | 1024 | 6218 | 1802 | 3.45 | 5894 | 1443 | 4.08 | 23078 | 4878 | 4.73 |
| `fmt.Hex` | 65536 | 421536 | 142120 | 2.97 | 401556 | 117214 | 3.43 | 1519953 | 356441 | 4.26 |
| `hash/crc64.Checksum` | 8 | 30.45 | 30.56 | 1.00 | 30.29 | 30.30 | 1.00 | 73.17 | 73.26 | 1.00 |
| `hash/crc64.Checksum` | 64 | 238.8 | 240.3 | 0.99 | 135.7 | 135.7 | 1.00 | 711.1 | 707.9 | 1.00 |
| `hash/crc64.Checksum` | 128 | 355.5 | 153.3 | 2.32 | 174.1 | 109.0 | 1.60 | 969.3 | 539.7 | 1.80 |
| `hash/crc64.Checksum` | 1024 | 1983 | 209.4 | 9.47 | 685.5 | 167.3 | 4.10 | 4379 | 800.4 | 5.47 |
| `hash/crc64.Checksum` | 65536 | 119250 | 5193 | 22.96 | 37682 | 5158 | 7.31 | 249235 | 19131 | 13.03 |
| `internal/httpguts.ValidHeaderFieldValue` | 8 | 6.624 | 8.001 | 0.83 | 7.377 | 9.524 | 0.77 | 76.77 | 77.04 | 1.00 |
| `internal/httpguts.ValidHeaderFieldValue` | 64 | 39.72 | 9.536 | 4.17 | 46.79 | 7.860 | 5.95 | 523.0 | 39.58 | 13.21 |
| `internal/httpguts.ValidHeaderFieldValue` | 1024 | 483.0 | 64.93 | 7.44 | 637.2 | 68.91 | 9.25 | 8052 | 256.0 | 31.45 |
| `internal/httpguts.ValidHeaderFieldValue` | 65536 | 30238 | 3794 | 7.97 | 40310 | 3793 | 10.63 | 515731 | 14544 | 35.46 |
| `log/slog.NeedsQuoting` | 8 | 9.529 | 9.539 | 1.00 | 12.00 | 11.99 | 1.00 | 51.43 | 50.66 | 1.02 |
| `log/slog.NeedsQuoting` | 64 | 50.11 | 11.70 | 4.28 | 63.62 | 8.923 | 7.13 | 359.8 | 49.95 | 7.20 |
| `log/slog.NeedsQuoting` | 1024 | 640.5 | 76.34 | 8.39 | 955.2 | 70.20 | 13.61 | 5500 | 314.1 | 17.51 |
| `log/slog.NeedsQuoting` | 65536 | 40314 | 4427 | 9.11 | 60444 | 3795 | 15.93 | 351194 | 17712 | 19.83 |
| `mime/quotedprintable.Writer` | 8 | 67.46 | 69.47 | 0.97 | 52.18 | 51.22 | 1.02 | 177.7 | 182.2 | 0.98 |
| `mime/quotedprintable.Writer` | 64 | 221.7 | 221.3 | 1.00 | 211.1 | 211.2 | 1.00 | 850.3 | 852.7 | 1.00 |
| `mime/quotedprintable.Writer` | 96 | 330.4 | 191.9 | 1.72 | 322.6 | 165.5 | 1.95 | 1292 | 654.7 | 1.97 |
| `mime/quotedprintable.Writer` | 128 | 416.8 | 252.9 | 1.65 | 411.5 | 227.9 | 1.81 | 1671 | 892.6 | 1.87 |
| `mime/quotedprintable.Writer` | 1024 | 3037 | 1211 | 2.51 | 3089 | 1181 | 2.62 | 12888 | 4643 | 2.78 |
| `mime/quotedprintable.Writer` | 65536 | 191687 | 70579 | 2.72 | 196968 | 69431 | 2.84 | 826330 | 274719 | 3.01 |
| `mime/quotedprintable.WriterDense` | 8 | 67.61 | 68.20 | 0.99 | 52.68 | 52.56 | 1.00 | 186.6 | 186.8 | 1.00 |
| `mime/quotedprintable.WriterDense` | 64 | 256.0 | 256.9 | 1.00 | 266.1 | 265.5 | 1.00 | 1106 | 1108 | 1.00 |
| `mime/quotedprintable.WriterDense` | 96 | 352.3 | 352.6 | 1.00 | 370.8 | 373.8 | 0.99 | 1595 | 1601 | 1.00 |
| `mime/quotedprintable.WriterDense` | 128 | 465.6 | 469.9 | 0.99 | 497.3 | 502.2 | 0.99 | 2137 | 2141 | 1.00 |
| `mime/quotedprintable.WriterDense` | 1024 | 3444 | 3454 | 1.00 | 3698 | 3707 | 1.00 | 16684 | 16683 | 1.00 |
| `mime/quotedprintable.WriterDense` | 65536 | 219971 | 219132 | 1.00 | 239239 | 238773 | 1.00 | 1066787 | 1068433 | 1.00 |
| `net/http.StringContainsCTLByte` | 8 | 9.220 | 8.639 | 1.07 | 6.745 | 9.832 | 0.69 | 35.05 | 36.03 | 0.97 |
| `net/http.StringContainsCTLByte` | 64 | 48.86 | 24.85 | 1.97 | 41.16 | 18.02 | 2.28 | 235.0 | 79.95 | 2.94 |
| `net/http.StringContainsCTLByte` | 1024 | 638.9 | 58.66 | 10.89 | 636.2 | 49.69 | 12.80 | 3524 | 235.6 | 14.96 |
| `net/http.StringContainsCTLByte` | 65536 | 40270 | 1934 | 20.82 | 40277 | 1613 | 24.97 | 224541 | 9871 | 22.75 |
| `net/http.HexEscapeNonASCII` | 8 | 7.268 | 8.617 | 0.84 | 7.378 | 7.385 | 1.00 | 25.40 | 27.24 | 0.93 |
| `net/http.HexEscapeNonASCII` | 64 | 33.46 | 20.02 | 1.67 | 34.66 | 20.17 | 1.72 | 137.1 | 41.52 | 3.30 |
| `net/http.HexEscapeNonASCII` | 1024 | 325.4 | 45.64 | 7.13 | 537.3 | 60.56 | 8.87 | 1920 | 174.0 | 11.03 |
| `net/http.HexEscapeNonASCII` | 65536 | 20181 | 1919 | 10.52 | 34044 | 2860 | 11.90 | 122015 | 8879 | 13.74 |
| `net/http/internal.TextSig` | 8 | 13.24 | 16.47 | 0.80 | 9.544 | 12.09 | 0.79 | 57.38 | 58.32 | 0.98 |
| `net/http/internal.TextSig` | 64 | 36.75 | 41.42 | 0.89 | 61.20 | 55.79 | 1.10 | 343.2 | 324.9 | 1.06 |
| `net/http/internal.TextSig` | 128 | 56.36 | 63.05 | 0.89 | 126.0 | 114.6 | 1.10 | 665.4 | 632.8 | 1.05 |
| `net/http/internal.TextSig` | 256 | 95.64 | 51.53 | 1.86 | 244.4 | 28.35 | 8.62 | 1327 | 165.3 | 8.03 |
| `net/http/internal.TextSig` | 512 | 174.5 | 80.83 | 2.16 | 480.5 | 50.48 | 9.52 | 2616 | 288.4 | 9.07 |
| `net/textproto.DotWriter` | 8 | 61.00 | 62.22 | 0.98 | 66.18 | 66.34 | 1.00 | 243.8 | 247.5 | 0.99 |
| `net/textproto.DotWriter` | 64 | 310.8 | 309.5 | 1.00 | 330.8 | 333.3 | 0.99 | 1226 | 1261 | 0.97 |
| `net/textproto.DotWriter` | 128 | 597.5 | 391.7 | 1.53 | 633.9 | 393.4 | 1.61 | 2342 | 1472 | 1.59 |
| `net/textproto.DotWriter` | 256 | 1172 | 517.8 | 2.26 | 1240 | 516.3 | 2.40 | 4571 | 1835 | 2.49 |
| `net/textproto.DotWriter` | 1024 | 4592 | 1725 | 2.66 | 4864 | 1722 | 2.82 | 17970 | 6019 | 2.99 |
| `net/textproto.DotWriter` | 65536 | 292325 | 101814 | 2.87 | 310033 | 102549 | 3.02 | 1138066 | 352797 | 3.23 |
| `net/textproto.DotWriterShortLines` | 8 | 54.82 | 54.83 | 1.00 | 59.99 | 59.81 | 1.00 | 226.0 | 226.4 | 1.00 |
| `net/textproto.DotWriterShortLines` | 64 | 309.9 | 310.0 | 1.00 | 323.0 | 322.6 | 1.00 | 1198 | 1196 | 1.00 |
| `net/textproto.DotWriterShortLines` | 128 | 592.8 | 592.5 | 1.00 | 615.8 | 615.8 | 1.00 | 2305 | 2290 | 1.01 |
| `net/textproto.DotWriterShortLines` | 256 | 1158 | 1159 | 1.00 | 1202 | 1200 | 1.00 | 4494 | 4480 | 1.00 |
| `net/textproto.DotWriterShortLines` | 1024 | 4553 | 4553 | 1.00 | 4717 | 4710 | 1.00 | 17626 | 17630 | 1.00 |
| `net/textproto.DotWriterShortLines` | 65536 | 289863 | 289835 | 1.00 | 299985 | 299708 | 1.00 | 1120763 | 1129548 | 0.99 |
| `net/textproto.DotReader` | 8 | 174.0 | 173.5 | 1.00 | 175.1 | 176.0 | 0.99 | 721.4 | 720.4 | 1.00 |
| `net/textproto.DotReader` | 64 | 503.2 | 502.1 | 1.00 | 478.6 | 482.7 | 0.99 | 1596 | 1649 | 0.97 |
| `net/textproto.DotReader` | 128 | 860.7 | 568.4 | 1.51 | 851.9 | 557.2 | 1.53 | 2616 | 1905 | 1.37 |
| `net/textproto.DotReader` | 256 | 1541 | 700.1 | 2.20 | 1514 | 693.6 | 2.18 | 4626 | 2386 | 1.94 |
| `net/textproto.DotReader` | 1024 | 5661 | 2035 | 2.78 | 5643 | 2069 | 2.73 | 16623 | 6880 | 2.42 |
| `net/textproto.DotReader` | 65536 | 356563 | 119288 | 2.99 | 351656 | 121107 | 2.90 | 1049263 | 413426 | 2.54 |
| `net/textproto.DotReaderShortLines` | 8 | 175.1 | 174.5 | 1.00 | 175.9 | 175.2 | 1.00 | 702.9 | 704.5 | 1.00 |
| `net/textproto.DotReaderShortLines` | 64 | 512.8 | 509.3 | 1.01 | 479.4 | 478.0 | 1.00 | 1604 | 1592 | 1.01 |
| `net/textproto.DotReaderShortLines` | 128 | 862.5 | 862.1 | 1.00 | 814.1 | 807.0 | 1.01 | 2589 | 2591 | 1.00 |
| `net/textproto.DotReaderShortLines` | 256 | 1565 | 1566 | 1.00 | 1459 | 1461 | 1.00 | 4590 | 4621 | 0.99 |
| `net/textproto.DotReaderShortLines` | 1024 | 5744 | 5751 | 1.00 | 5388 | 5394 | 1.00 | 16588 | 16543 | 1.00 |
| `net/textproto.DotReaderShortLines` | 65536 | 359651 | 359578 | 1.00 | 337122 | 336772 | 1.00 | 1043295 | 1043262 | 1.00 |
| `net/textproto.ValidHeaderValue` | 8 | 15.56 | 30.59 | 0.51 | 11.44 | 13.23 | 0.86 | 63.47 | 71.71 | 0.89 |
| `net/textproto.ValidHeaderValue` | 64 | 56.57 | 75.22 | 0.75 | 74.86 | 73.54 | 1.02 | 401.5 | 414.0 | 0.97 |
| `net/textproto.ValidHeaderValue` | 128 | 94.68 | 42.02 | 2.25 | 155.1 | 12.02 | 12.90 | 773.9 | 57.16 | 13.54 |
| `net/textproto.ValidHeaderValue` | 256 | 173.0 | 47.02 | 3.68 | 296.9 | 18.46 | 16.08 | 1530 | 93.89 | 16.30 |
| `net/textproto.ValidHeaderValue` | 1024 | 644.9 | 90.44 | 7.13 | 1166 | 68.64 | 16.99 | 6069 | 319.2 | 19.01 |
| `net/textproto.ValidHeaderValue` | 65536 | 40316 | 3821 | 10.55 | 74477 | 3793 | 19.64 | 385112 | 18763 | 20.53 |
| `regexp.MetaPrefix` | 8 | 8.306 | 9.379 | 0.89 | 7.996 | 7.987 | 1.00 | 73.18 | 78.32 | 0.93 |
| `regexp.MetaPrefix` | 64 | 58.25 | 32.10 | 1.81 | 54.96 | 38.59 | 1.42 | 506.7 | 179.5 | 2.82 |
| `regexp.MetaPrefix` | 128 | 106.8 | 39.57 | 2.70 | 98.92 | 39.71 | 2.49 | 986.7 | 194.2 | 5.08 |
| `regexp.MetaPrefix` | 1024 | 795.5 | 75.50 | 10.54 | 720.2 | 72.87 | 9.88 | 7703 | 465.6 | 16.54 |
| `regexp.MetaPrefix` | 65536 | 50392 | 2894 | 17.41 | 45557 | 2763 | 16.49 | 492120 | 18914 | 26.02 |
| `text/tabwriter.Write` | 8 | 184.6 | 185.8 | 0.99 | 166.9 | 169.2 | 0.99 | 528.5 | 532.4 | 0.99 |
| `text/tabwriter.Write` | 64 | 307.6 | 308.1 | 1.00 | 305.6 | 305.0 | 1.00 | 1040 | 1040 | 1.00 |
| `text/tabwriter.Write` | 128 | 420.8 | 266.3 | 1.58 | 445.2 | 247.3 | 1.80 | 1611 | 952.5 | 1.69 |
| `text/tabwriter.Write` | 1024 | 1810 | 350.1 | 5.17 | 2094 | 317.6 | 6.59 | 7910 | 1672 | 4.73 |
| `text/tabwriter.Write` | 65536 | 104359 | 8377 | 12.46 | 124642 | 8349 | 14.93 | 465995 | 52560 | 8.87 |
| `text/tabwriter.WriteShortCells` | 8 | 185.7 | 185.1 | 1.00 | 167.5 | 166.3 | 1.01 | 527.4 | 529.1 | 1.00 |
| `text/tabwriter.WriteShortCells` | 64 | 896.6 | 886.9 | 1.01 | 796.0 | 797.6 | 1.00 | 2774 | 2785 | 1.00 |
| `text/tabwriter.WriteShortCells` | 128 | 1758 | 1753 | 1.00 | 1564 | 1557 | 1.00 | 5312 | 5301 | 1.00 |
| `text/tabwriter.WriteShortCells` | 1024 | 13866 | 13844 | 1.00 | 12259 | 12204 | 1.00 | 39066 | 39084 | 1.00 |
| `text/tabwriter.WriteShortCells` | 65536 | 947987 | 954752 | 0.99 | 808885 | 811410 | 1.00 | 2529851 | 2536661 | 1.00 |

### Where a row of step 25.10 is not 1.5 times as fast

Where a version has begun, only `DotReader` natively at 128 bytes (1.37), and the cases `Dense` and `Short`, which are the ported loop. A version begins: in `archive/zip` at 128 bytes for `findSignatureInBlock` and 64 for `detectUTF8`; `bzip2`'s CRC at 64; `lzw`'s check at 32; `base32`'s `Encode` at 128 and its decoding and new lines at 64; `binary` at 64; `csv` at 64; `pem` at 128; `crc64` at 128; `fmt` at 64; `httpguts` and `slog` at 64; `net/http` at 64; `textSig` at 256; `textproto` with 16 bytes of a line behind it and 64 ahead, and a header value at 128; `quotedprintable` and `tabwriter` with 16 bytes behind and 64 ahead; `regexp` at 128. Below, both columns run the ported code after a comparison; a row of 8 bytes can be a few ns apart, and `ValidHeaderValue` of 8 and 64 bytes and `RemoveSpacesAndTabs` of 8 through gcc up to 19 ns, by what gcc makes of the two loops of the benchmark.

### Step 25.10: tried and not kept

ns, the ported loop and the version with vectors, gcc, clang and the native backend. The versions of the first five entries were written in a package of their own, against the ported loop over the same data, and measured with the rows of the tables above (load 1 to 4).

**The shifts, the logic and the comparison of `math/big`** (`lshVU`, `and`, `cmp`), two words or four in a vector. A case is bytes.

| case | gcc | clang | native |
|---|---|---|---|
| `lshVU`, 64 | 23.8, 21.7 | 14.3, 14.8 | 42.2, 59.4 |
| `lshVU`, 256 | 41.5, 27.3 | 28.5, 19.7 | 145, 123 |
| `lshVU`, 1024 | 136, 53.6 | 94.4, 40.7 | 564, 377 |
| `and`, 64 | 16.1, 15.8 | 11.0, 8.69 | 38.8, 52.2 |
| `and`, 1024 | 91.8, 86.6 | 31.8, 64.0 | 527, 591 |
| `cmp`, 64 | 19.2, 31.6 | 13.6, 18.2 | 38.8, 56.0 |
| `cmp`, 1024 | 99.6, 83.0 | 95.4, 54.0 | 474, 514 |

The shift does not reach 1.5 times natively up to 1024 bytes, which is a number of 8192 bits. gcc and clang make vectors of the loop of `and` themselves, and natively two words in a vector are slower than two words. A comparison of numbers ends at the first word that differs, which is the first for almost all. `addVV` and the others that pass a carry were not tried.

**A choice by a mask** of the words of two numbers (`bigmod`, `nistec`, `edwards25519`), with a condition that is not known. A case is bytes.

| case | gcc | clang | native |
|---|---|---|---|
| 64 | 14.5, 28.7 | 13.4, 10.6 | 51.9, 74.4 |
| 256 | 26.7, 39.9 | 15.1, 25.2 | 180, 204 |
| 1024 | 93.5, 98.9 | 37.2, 84.3 | 698, 727 |

**The seed of `math/rand`**, 607 steps of its generator, 4 at once: gcc 1301, 1227; clang 1291, 689; native 3437, 4317.

**The linear search of `unicode.is16`**, 4 ranges of 6 bytes gathered into vectors with shuffles: gcc 14.5, 217; clang 6.45, 183; native 52.9, 377. The ranges would have to lie otherwise in memory, which is Go's table.

**The bools that `encoding/binary` decodes**, 16 bytes at once with the smaller of each byte and 1. Encoding is a `copy` already.

| bytes | gcc | clang | native |
|---|---|---|---|
| 64 | 39.7, 11.7 | 21.2, 6.94 | 191, 31.2 |
| 1024 | 482, 62.8 | 40.3, 70.8 | 2888, 434 |
| 65536 | 37115, 3794 | 1874, 3798 | 183844, 27807 |

clang makes vectors of 32 bytes of the ported loop itself.

The next ones were written in their packages and measured there.

**`BitString.RightAlign` of `encoding/asn1`**, two loads a byte apart, two shifts and an or (load 1 to 4):

| bytes | gcc | clang | native |
|---|---|---|---|
| 64 | 91.8, 43.3 | 19.7, 45.9 | 535, 245 |
| 1024 | 1144, 146 | 79.7, 145 | 6983, 915 |
| 65536 | 71239, 7244 | 5692, 6818 | 493912, 83911 |

clang makes vectors of the ported loop itself.

**The `Reader` of `mime/quotedprintable`**, the rest of a long line at once. It reads a line of at most 76 characters at a time, which bounds what there is to gain (load 1 to 4; a case is the bytes of the text):

| bytes | gcc | clang | native |
|---|---|---|---|
| 64 | 750, 608 | 609, 508 | 4044, 2758 |
| 1024 | 6664, 4545 | 3916, 2761 | 38940, 21648 |
| 65536 | 396064, 263910 | 221917, 149266 | 2374363, 1267845 |

**`shiftTable` and `shiftChain` of `compress/flate`** had versions since step 25.8. clang makes vectors of the ported loops, and at the sizes of the tables the versions were not 1.5 times as fast, so they are deleted. `shiftTable` (load 1 to 4):

| bytes | gcc | clang | native |
|---|---|---|---|
| 4096 | 549, 91.3 | 127, 61.6 | 4269, 1099 |
| 65536 | 8711, 1371 | 1901, 1323 | 68375, 17039 |
| 131072 | 17375, 2713 | 3791, 2654 | 137313, 34083 |

`shiftChain`, in two runs of the same programs at a load of 1 to 4. Where the table lies in memory moves the time of the version with 32 bytes in a vector:

| bytes | gcc | clang | native |
|---|---|---|---|
| 65536 | 10149, 1199 | 1640, 1197 | 98010, 14047 |
| 131072 | 20234, 1576 | 3213, 1599 | 196381, 28102 |
| 131072 again | 20224, 2467 | 3407, 2420 | 196420, 27063 |

**The move and the clearing of the elements of a channel** (`move` and `clearBytes` of `sync`), as `mem.Copy` and `mem.Zero`: the clearing in the tables of `compress/lzw` and in `regexp` is the same loop. ns for 64 bytes, the loop and the routine of `mem` (load 25):

| | gcc | clang | native |
|---|---|---|---|
| move | 35.8, 7.1 | 3.1, 5.4 | 127, 16 |
| clear | 6.0, 6.9 | 5.5, 5.9 | 104, 14 |

The C compilers make vectors of these loops, and clang turns the copy into the moves of its size; only the native backend would gain.

**The run of one byte in `readBlock` of `compress/bzip2`**, written with a fill: at 64 bytes 1.1 times as fast through gcc, 0.8 through clang, which makes vectors of the loop itself, and 1.2 natively.

## `text/template` (step 41.1)

Step 41.1 wrote no version and said that the loops of `HTMLEscape` and `JSEscape` were the candidates (QUESTIONS 396 names the same for `html/template`). The review of M41 wrote them. `HTMLEscape` and `JSEscape` walk the bytes of a text, look for the few that are written another way and copy the rest; each now asks `internal/bytescan` for the end of the run of plain bytes (`TemplateHTMLRun`, `TemplateJSRun`: 16 bytes at a time, the set of bytes in its `PORT.md`) once at least 16 bytes are left, and the byte that ends the run is handled by Go's code, so the output is the same for every input. `JSEscapeString` asks whether any byte is special at all with `TemplateJSRun` in place of `strings.IndexFunc(s, jsIsSpecial)`, which calls a function for each rune. The ported loops are the `...Generic` functions of `simd_test.vare`, which the tests of comparison and the benchmark pairs use.

ns for one call, the least of 3 runs of 300ms, run by `scripts/bench-simd.sh` at a load average of 18.69 18.83 18.52 at the start and 19.64 19.49 18.95 at the end, on an AMD Ryzen 9 6900HX. A case is the number of bytes of a text that has no byte to escape; `everyN-SIZE` is a text of SIZE bytes with a `<` in every N bytes. `HTMLEscape` and `JSEscape` write to a `strings.Builder` of the temporary arena, which is emptied after each call; `JSEscapeString` allocates its result there too.

| function | size | gcc: ported, ns | SIMD, ns | times as fast | clang: ported, ns | SIMD, ns | times as fast | native: ported, ns | SIMD, ns | times as fast |
|---|---|---|---|---|---|---|---|---|---|---|
| `text/template.HTMLEscape` | 8 | 81.88 | 91.17 | 0.90 | 66.30 | 72.43 | 0.92 | 340.9 | 368.2 | 0.93 |
| `text/template.HTMLEscape` | 16 | 94.10 | 96.62 | 0.97 | 82.64 | 72.75 | 1.14 | 452.8 | 325.8 | 1.39 |
| `text/template.HTMLEscape` | 64 | 168.3 | 103.4 | 1.63 | 180.2 | 73.41 | 2.45 | 1096 | 371.0 | 2.95 |
| `text/template.HTMLEscape` | 1024 | 1743 | 293.7 | 5.93 | 2195 | 268.6 | 8.17 | 13693 | 1300 | 10.53 |
| `text/template.HTMLEscape` | 65536 | 106691 | 13478 | 7.92 | 141312 | 13298 | 10.63 | 847484 | 59335 | 14.28 |
| `text/template.HTMLEscape` | every64-64 | 219.1 | 160.2 | 1.37 | 240.2 | 128.5 | 1.87 | 1269 | 576.0 | 2.20 |
| `text/template.HTMLEscape` | every64-1024 | 2805 | 1361 | 2.06 | 3205 | 1094 | 2.93 | 16072 | 5075 | 3.17 |
| `text/template.HTMLEscape` | every64-65536 | 176428 | 83510 | 2.11 | 200496 | 70553 | 2.84 | 1083090 | 359077 | 3.02 |
| `text/template.HTMLEscape` | every16-64 | 389.9 | 388.3 | 1.00 | 351.3 | 315.0 | 1.12 | 1819 | 1334 | 1.36 |
| `text/template.HTMLEscape` | every16-1024 | 4979 | 4613 | 1.08 | 4807 | 3848 | 1.25 | 22907 | 15796 | 1.45 |
| `text/template.HTMLEscape` | every16-65536 | 306087 | 284063 | 1.08 | 286814 | 243169 | 1.18 | 1489739 | 1053791 | 1.41 |
| `text/template.JSEscape` | 8 | 116.6 | 115.7 | 1.01 | 65.04 | 80.80 | 0.80 | 384.7 | 396.0 | 0.97 |
| `text/template.JSEscape` | 16 | 160.3 | 111.0 | 1.44 | 75.15 | 81.13 | 0.93 | 521.6 | 349.2 | 1.49 |
| `text/template.JSEscape` | 64 | 422.9 | 120.2 | 3.52 | 150.6 | 88.00 | 1.71 | 1291 | 399.1 | 3.23 |
| `text/template.JSEscape` | 1024 | 5705 | 368.3 | 15.49 | 1843 | 312.3 | 5.90 | 16712 | 1460 | 11.45 |
| `text/template.JSEscape` | 65536 | 362798 | 18366 | 19.75 | 116781 | 15031 | 7.77 | 1046087 | 67952 | 15.39 |
| `text/template.JSEscape` | every64-64 | 480.0 | 177.9 | 2.70 | 200.5 | 137.5 | 1.46 | 1484 | 613.6 | 2.42 |
| `text/template.JSEscape` | every64-1024 | 6530 | 1518 | 4.30 | 2701 | 1254 | 2.15 | 19559 | 5479 | 3.57 |
| `text/template.JSEscape` | every64-65536 | 423842 | 89449 | 4.74 | 169993 | 73782 | 2.30 | 1281055 | 386088 | 3.32 |
| `text/template.JSEscape` | every16-64 | 637.8 | 409.7 | 1.56 | 348.3 | 332.3 | 1.05 | 2043 | 1432 | 1.43 |
| `text/template.JSEscape` | every16-1024 | 8744 | 4750 | 1.84 | 4571 | 3986 | 1.15 | 25690 | 17147 | 1.50 |
| `text/template.JSEscape` | every16-65536 | 535385 | 294194 | 1.82 | 288335 | 246313 | 1.17 | 1707884 | 1109971 | 1.54 |
| `text/template.JSEscapeString` | 8 | 78.69 | 59.48 | 1.32 | 51.24 | 61.36 | 0.84 | 396.2 | 332.5 | 1.19 |
| `text/template.JSEscapeString` | 16 | 110.3 | 59.55 | 1.85 | 69.05 | 53.72 | 1.29 | 597.3 | 288.9 | 2.07 |
| `text/template.JSEscapeString` | 64 | 344.6 | 70.58 | 4.88 | 164.3 | 64.28 | 2.56 | 1787 | 335.7 | 5.32 |
| `text/template.JSEscapeString` | 1024 | 4948 | 327.1 | 15.13 | 2160 | 277.0 | 7.80 | 25322 | 1401 | 18.07 |
| `text/template.JSEscapeString` | 65536 | 316483 | 18317 | 17.28 | 134260 | 15116 | 8.88 | 1614703 | 68052 | 23.73 |
| `text/template.JSEscapeString` | every64-64 | 798.7 | 228.9 | 3.49 | 373.6 | 189.5 | 1.97 | 3284 | 920.1 | 3.57 |
| `text/template.JSEscapeString` | every64-1024 | 7018 | 1599 | 4.39 | 2889 | 1334 | 2.17 | 21097 | 5927 | 3.56 |
| `text/template.JSEscapeString` | every64-65536 | 441477 | 108633 | 4.06 | 193499 | 93612 | 2.07 | 1358850 | 451119 | 3.01 |
| `text/template.JSEscapeString` | every16-64 | 723.0 | 450.3 | 1.61 | 397.0 | 374.5 | 1.06 | 2612 | 1678 | 1.56 |
| `text/template.JSEscapeString` | every16-1024 | 8897 | 4809 | 1.85 | 4692 | 4070 | 1.15 | 27061 | 17401 | 1.56 |
| `text/template.JSEscapeString` | every16-65536 | 587836 | 325692 | 1.80 | 318203 | 279309 | 1.14 | 1781385 | 1207060 | 1.48 |

The rows of `internal/bytescan` of the same step, the two run functions alone (the load average was 19.64 19.49 18.95 at the start and 18.73 18.99 18.98 at the end):

| function | size | gcc: ported, ns | SIMD, ns | times as fast | clang: ported, ns | SIMD, ns | times as fast | native: ported, ns | SIMD, ns | times as fast |
|---|---|---|---|---|---|---|---|---|---|---|
| `internal/bytescan.TemplateHTMLRun` | 8 | 26.63 | 16.27 | 1.64 | 13.34 | 19.11 | 0.70 | 109.7 | 114.2 | 0.96 |
| `internal/bytescan.TemplateHTMLRun` | 64 | 189.4 | 25.87 | 7.32 | 56.63 | 18.16 | 3.12 | 777.7 | 122.2 | 6.36 |
| `internal/bytescan.TemplateHTMLRun` | 1024 | 2780 | 177.2 | 15.69 | 728.0 | 178.8 | 4.07 | 12098 | 937.0 | 12.91 |
| `internal/bytescan.TemplateHTMLRun` | 65536 | 183969 | 10317 | 17.83 | 45757 | 10015 | 4.57 | 797864 | 55455 | 14.39 |
| `internal/bytescan.TemplateJSRun` | 8 | 27.36 | 22.71 | 1.20 | 19.44 | 21.08 | 0.92 | 135.0 | 141.1 | 0.96 |
| `internal/bytescan.TemplateJSRun` | 64 | 184.1 | 34.47 | 5.34 | 134.8 | 26.49 | 5.09 | 994.9 | 138.9 | 7.16 |
| `internal/bytescan.TemplateJSRun` | 1024 | 2775 | 246.9 | 11.24 | 2105 | 225.0 | 9.36 | 15448 | 1085 | 14.24 |
| `internal/bytescan.TemplateJSRun` | 65536 | 178097 | 15162 | 11.75 | 133843 | 12634 | 10.59 | 1032203 | 64409 | 16.03 |

### Where a row of step 41.1 is not 1.5 times as fast

- The rows of 8 bytes: a text of fewer than 16 bytes runs Go's loop on both sides, so 0.80 to 1.85 there is the noise of the measure and the one comparison of the length that comes before the loop.
- A byte to escape in every 16 bytes (`every16-N`): a run is looked for after each escape, and it is one vector long; what is left is the writes of the escapes. `HTMLEscape` is 1.00 to 1.08 with gcc, 1.12 to 1.25 with clang and 1.36 to 1.45 natively; `JSEscape` 1.56 to 1.84, 1.05 to 1.17 and 1.43 to 1.54; `JSEscapeString` 1.61 to 1.85, 1.06 to 1.15 and 1.48 to 1.56.
- With a byte to escape in every 64 bytes: `HTMLEscape` is 1.37 to 2.11 (gcc), 1.87 to 2.93 (clang) and 2.20 to 3.17 (native); `JSEscape` 2.70 to 4.74, 1.46 to 2.30 and 2.42 to 3.57; `JSEscapeString` 3.49 to 4.39, 1.97 to 2.17 and 3.01 to 3.57. For a text without such a byte, from 64 bytes: `HTMLEscape` 1.63 to 7.92, 2.45 to 10.63 and 2.95 to 14.28; `JSEscape` 3.52 to 19.75, 1.71 to 7.77 and 3.23 to 15.39; `JSEscapeString` 4.88 to 17.28, 2.56 to 8.88 and 5.32 to 23.73.
- Every row of 64 bytes and more is at least 1.0 with all three backends.

### Step 41.1: tried and not kept

`HTMLEscapeString` asks `strings.ContainsAny(s, "'\"&<>\000")` before it allocates, and `strings.ContainsAny` has a version with vectors (a set of six bytes, with AVX2 for a long text). A first version of the step asked `TemplateHTMLRun(s) == len(s)` in its place. It was faster for 16 to 64 bytes and slower from 1024: one run of 200ms at a load average of 18 to 19, ns for one call of a text with no byte to escape (the allocation of the copy of the result is in both):

| function | size | gcc: ported, ns | SIMD, ns | times as fast | clang: ported, ns | SIMD, ns | times as fast | native: ported, ns | SIMD, ns | times as fast |
|---|---|---|---|---|---|---|---|---|---|---|
| `text/template.HTMLEscapeString` | 8 | 178.6 | 178.8 | 1.00 | 141.9 | 161.6 | 0.88 | 769.8 | 802.2 | 0.96 |
| `text/template.HTMLEscapeString` | 16 | 93.8 | 58.8 | 1.60 | 81.1 | 46.5 | 1.74 | 554.8 | 294.6 | 1.88 |
| `text/template.HTMLEscapeString` | 64 | 83.4 | 65.1 | 1.28 | 75.2 | 52.2 | 1.44 | 392.5 | 350.0 | 1.12 |
| `text/template.HTMLEscapeString` | 1024 | 188.2 | 252.6 | 0.75 | 180.3 | 246.5 | 0.73 | 1140 | 1318 | 0.86 |
| `text/template.HTMLEscapeString` | 65536 | 7916 | 13304 | 0.60 | 7486 | 15613 | 0.48 | 43372 | 58502 | 0.74 |

The version of `HTMLEscapeString` and its benchmark pair are deleted; `strings.ContainsAny` stays. (The loop of `HTMLEscape` itself, which `HTMLEscapeString` calls when there is a byte to escape, has its version above.) The rows are those of a benchmark that is not in the tree any more; the table keeps them for the record, and `docs/simd_test.go` asks for no row of them.

### Step 41.1: without a version

`URLQueryEscaper` is `url.QueryEscape`, which has its own version (step 25.5). The evaluation of a template (the walk of the tree, the lookup of a field, the calls of functions through `reflect`) is no loop over bytes or numbers.

## `html/template` (step 41.2)

Step 41.2 wrote no version (QUESTIONS 396); the review of M41 wrote them. An escaper walks the text of a value and writes a replacement for the few bytes or runes that a table names; the long runs between those are what the vectors skip. Each takes the end of a run from a function of `internal/bytescan` (16 bytes at once, the sets in its `PORT.md`) from a text of 16 bytes on, and the byte that ends the run is handled by the same code as in Go, so the output is the same for every input (`simd_test.vare` compares each function with Go's loop, and the escapers were also run against Go's `html/template` over 1,873,704 outputs, QUESTIONS 467). The ported loops are the `...Generic` functions of `simd_test.vare`, which the tests of comparison and the benchmark pairs use.

- `htmlReplacer` (behind `htmlEscaper`, `attrEscaper`, `rcdataEscaper` and `htmlNospaceEscaper`): the run is the bytes that no rune of the table replaces, `HTMLAttrRun` and `HTMLAttrNormRun` for the tables of text and of quoted values (a byte of 0x80 and above is plain there), `HTMLNospaceRun` and `HTMLNospaceNormRun` for those of unquoted values, where every byte of 0x80 and above ends a run (U+FDD0 to U+FDEF, U+FFF0 to U+FFFF and a byte that is no rune are replaced there). `htmlRunOf` takes the run by the address of the table (`template_simd.vare`); a table that is not one of the four takes Go's loop.
- `replace` (behind `jsStrEscaper`, `jsRegexpEscaper` and `jsTmplLitEscaper`): `JSStrRun`, `JSStrNormRun`, `JSTmplRun` and `JSRegexpRun`; the control characters and 0xe2, the first byte of U+2028 and U+2029, end a run.
- `cssEscaper`: `CSSRun`.
- `processURLOnto` (behind `urlEscaper`, `urlNormalizer` and `srcsetFilterAndEscaper`): from 16 bytes it is `processURLOntoRuns`, whose runs are `UnreservedRun` (escaping) and `URLNormRun` (normalizing); a shorter text takes Go's loop. `filterSrcsetElement` finds the end of the URL of an element of a srcset with `HTMLNonSpaceRun` and checks its image metadata with `HTMLSpaceAlnumRun`, for an element of 16 bytes and more.
- `escapeLineSeparators`, the scan of `jsValEscaper` for U+2028 and U+2029: both begin with the byte 0xe2, which no other byte of a rune of UTF-8 is, so `bytes.IndexByte` (a version of its own) skips what cannot be one. `containsSpecialScriptTag` and `escapeSpecialScriptTags` search for the `<` that a match starts with in the same way.

ns for one call, the least of 3 runs of 300ms, run by `scripts/bench-simd.sh` at a load average of 2.13 2.96 6.30 at the start and 14.16 11.18 8.44 at the end, on an AMD Ryzen 9 6900HX. A case is the number of bytes of a text that has no byte to escape; `everyN-SIZE` is a text of SIZE bytes with a byte to escape in every N bytes (a `<`; `\u2028` for `EscapeLineSeparators`, `<script` for `EscapeSpecialScriptTags`, `<b` for `ContainsSpecialScriptTag`, `, ` for `Srcset`); `wide-SIZE` is a text with a three-byte rune in every 16 bytes. The pairs: `HTMLReplacer` is `htmlReplacer` with the table of text (`HTMLReplacerNospace`: with the one of unquoted values), `Replace` is `replace` with `jsStrReplacementTable` (`ReplaceRegexp`: with `jsRegexpReplacementTable`), `CSSEscaperRuns` is `cssEscaper`, `ProcessURLOnto` is `processURLOnto` that escapes (`ProcessURLOntoNorm`: that normalizes), `Srcset` is `srcsetFilterAndEscaper`.

| function | size | gcc: ported, ns | SIMD, ns | times as fast | clang: ported, ns | SIMD, ns | times as fast | native: ported, ns | SIMD, ns | times as fast |
|---|---|---|---|---|---|---|---|---|---|---|
| `html/template.HTMLReplacer` | 8 | 37.43 | 40.65 | 0.92 | 22.38 | 28.24 | 0.79 | 151.8 | 156.9 | 0.97 |
| `html/template.HTMLReplacer` | 16 | 64.50 | 37.53 | 1.72 | 36.96 | 27.25 | 1.36 | 274.4 | 110.7 | 2.48 |
| `html/template.HTMLReplacer` | 64 | 246.1 | 40.78 | 6.03 | 133.8 | 29.74 | 4.50 | 1001 | 142.2 | 7.04 |
| `html/template.HTMLReplacer` | 1024 | 3824 | 134.5 | 28.43 | 2057 | 108.0 | 19.05 | 15454 | 809.3 | 19.10 |
| `html/template.HTMLReplacer` | 65536 | 241751 | 6375 | 37.92 | 130244 | 5090 | 25.59 | 990877 | 45675 | 21.69 |
| `html/template.HTMLReplacer` | every64-64 | 285.9 | 79.93 | 3.58 | 164.1 | 61.61 | 2.66 | 1161 | 338.1 | 3.43 |
| `html/template.HTMLReplacer` | every64-1024 | 4304 | 706.0 | 6.10 | 2449 | 592.8 | 4.13 | 16778 | 3016 | 5.56 |
| `html/template.HTMLReplacer` | every64-65536 | 275274 | 45426 | 6.06 | 156478 | 38213 | 4.09 | 1107909 | 225186 | 4.92 |
| `html/template.HTMLReplacer` | every16-64 | 337.8 | 179.6 | 1.88 | 186.9 | 144.3 | 1.30 | 1279 | 717.2 | 1.78 |
| `html/template.HTMLReplacer` | every16-1024 | 5007 | 2369 | 2.11 | 2769 | 1966 | 1.41 | 18847 | 9157 | 2.06 |
| `html/template.HTMLReplacer` | every16-65536 | 321469 | 151515 | 2.12 | 181296 | 127899 | 1.42 | 1243197 | 635290 | 1.96 |
| `html/template.HTMLReplacer` | wide-64 | 221.2 | 40.93 | 5.40 | 127.5 | 29.71 | 4.29 | 961.0 | 142.9 | 6.72 |
| `html/template.HTMLReplacer` | wide-1024 | 3618 | 134.7 | 26.86 | 2139 | 107.8 | 19.84 | 14608 | 818.0 | 17.86 |
| `html/template.HTMLReplacerNospace` | 8 | 38.08 | 38.45 | 0.99 | 24.38 | 26.48 | 0.92 | 187.1 | 211.2 | 0.89 |
| `html/template.HTMLReplacerNospace` | 16 | 65.64 | 39.22 | 1.67 | 40.94 | 30.97 | 1.32 | 336.1 | 147.9 | 2.27 |
| `html/template.HTMLReplacerNospace` | 64 | 236.1 | 49.78 | 4.74 | 138.8 | 36.63 | 3.79 | 1277 | 194.4 | 6.57 |
| `html/template.HTMLReplacerNospace` | 1024 | 3829 | 290.6 | 13.18 | 2106 | 173.8 | 12.12 | 19214 | 1421 | 13.52 |
| `html/template.HTMLReplacerNospace` | 65536 | 245004 | 16447 | 14.90 | 134134 | 8874 | 15.12 | 1211999 | 75077 | 16.14 |
| `html/template.HTMLReplacerNospace` | every64-64 | 275.7 | 86.10 | 3.20 | 169.0 | 67.83 | 2.49 | 1382 | 405.9 | 3.40 |
| `html/template.HTMLReplacerNospace` | every64-1024 | 4197 | 852.4 | 4.92 | 2470 | 685.8 | 3.60 | 20187 | 4390 | 4.60 |
| `html/template.HTMLReplacerNospace` | every64-65536 | 270662 | 54365 | 4.98 | 159366 | 45991 | 3.47 | 1322494 | 291507 | 4.54 |
| `html/template.HTMLReplacerNospace` | every16-64 | 336.7 | 186.8 | 1.80 | 199.7 | 158.8 | 1.26 | 1509 | 857.3 | 1.76 |
| `html/template.HTMLReplacerNospace` | every16-1024 | 5050 | 2561 | 1.97 | 2789 | 2227 | 1.25 | 22072 | 11063 | 2.00 |
| `html/template.HTMLReplacerNospace` | every16-65536 | 328376 | 166088 | 1.98 | 179093 | 145403 | 1.23 | 1482999 | 827916 | 1.79 |
| `html/template.HTMLReplacerNospace` | wide-64 | 226.7 | 162.5 | 1.40 | 144.7 | 127.3 | 1.14 | 1170 | 827.3 | 1.41 |
| `html/template.HTMLReplacerNospace` | wide-1024 | 3572 | 2012 | 1.78 | 2230 | 1921 | 1.16 | 18042 | 9333 | 1.93 |
| `html/template.Replace` | 8 | 36.64 | 39.46 | 0.93 | 24.71 | 24.83 | 1.00 | 175.6 | 188.0 | 0.93 |
| `html/template.Replace` | 16 | 67.10 | 31.01 | 2.16 | 42.24 | 29.59 | 1.43 | 344.2 | 130.2 | 2.64 |
| `html/template.Replace` | 64 | 251.1 | 42.12 | 5.96 | 152.8 | 34.31 | 4.45 | 1430 | 188.3 | 7.59 |
| `html/template.Replace` | 1024 | 3919 | 265.0 | 14.79 | 2357 | 151.2 | 15.59 | 22258 | 1432 | 15.54 |
| `html/template.Replace` | 65536 | 250396 | 15240 | 16.43 | 163514 | 7641 | 21.40 | 1437630 | 84305 | 17.05 |
| `html/template.Replace` | every64-64 | 293.2 | 78.37 | 3.74 | 188.7 | 66.89 | 2.82 | 1626 | 389.4 | 4.18 |
| `html/template.Replace` | every64-1024 | 4374 | 788.7 | 5.55 | 2806 | 674.4 | 4.16 | 23708 | 4028 | 5.89 |
| `html/template.Replace` | every64-65536 | 283628 | 53451 | 5.31 | 182642 | 46994 | 3.89 | 1565733 | 286620 | 5.46 |
| `html/template.Replace` | every16-64 | 344.8 | 178.1 | 1.94 | 228.4 | 162.2 | 1.41 | 1780 | 835.0 | 2.13 |
| `html/template.Replace` | every16-1024 | 5155 | 2540 | 2.03 | 3225 | 2249 | 1.43 | 26966 | 11109 | 2.43 |
| `html/template.Replace` | every16-65536 | 328556 | 163785 | 2.01 | 207192 | 147329 | 1.41 | 1817442 | 762492 | 2.38 |
| `html/template.ReplaceRegexp` | 8 | 38.43 | 42.80 | 0.90 | 25.49 | 28.14 | 0.91 | 231.8 | 243.3 | 0.95 |
| `html/template.ReplaceRegexp` | 16 | 67.77 | 34.73 | 1.95 | 43.60 | 32.47 | 1.34 | 446.0 | 137.4 | 3.25 |
| `html/template.ReplaceRegexp` | 64 | 250.2 | 56.02 | 4.47 | 154.1 | 41.25 | 3.74 | 1673 | 198.9 | 8.41 |
| `html/template.ReplaceRegexp` | 1024 | 3842 | 422.5 | 9.09 | 2290 | 235.5 | 9.72 | 26539 | 1494 | 17.76 |
| `html/template.ReplaceRegexp` | 65536 | 243608 | 24675 | 9.87 | 144651 | 12661 | 11.42 | 1675774 | 88204 | 19.00 |
| `html/template.ReplaceRegexp` | every64-64 | 293.8 | 91.76 | 3.20 | 188.8 | 75.69 | 2.49 | 1851 | 412.7 | 4.49 |
| `html/template.ReplaceRegexp` | every64-1024 | 4265 | 1028 | 4.15 | 2743 | 739.4 | 3.71 | 27576 | 4117 | 6.70 |
| `html/template.ReplaceRegexp` | every64-65536 | 275612 | 64585 | 4.27 | 168994 | 47754 | 3.54 | 1792134 | 296777 | 6.04 |
| `html/template.ReplaceRegexp` | every16-64 | 352.2 | 184.5 | 1.91 | 228.2 | 172.2 | 1.33 | 2053 | 871.9 | 2.35 |
| `html/template.ReplaceRegexp` | every16-1024 | 4946 | 2757 | 1.79 | 3073 | 2350 | 1.31 | 30221 | 11716 | 2.58 |
| `html/template.ReplaceRegexp` | every16-65536 | 318018 | 172341 | 1.85 | 200027 | 151344 | 1.32 | 1982594 | 796256 | 2.49 |
| `html/template.CSSEscaperRuns` | 8 | 54.67 | 53.77 | 1.02 | 38.42 | 39.82 | 0.96 | 340.6 | 365.6 | 0.93 |
| `html/template.CSSEscaperRuns` | 16 | 87.58 | 50.42 | 1.74 | 49.86 | 44.90 | 1.11 | 521.4 | 247.8 | 2.10 |
| `html/template.CSSEscaperRuns` | 64 | 282.4 | 69.13 | 4.09 | 131.1 | 51.94 | 2.52 | 1669 | 327.2 | 5.10 |
| `html/template.CSSEscaperRuns` | 1024 | 4122 | 425.8 | 9.68 | 1625 | 222.4 | 7.31 | 23062 | 1965 | 11.74 |
| `html/template.CSSEscaperRuns` | 65536 | 262270 | 24255 | 10.81 | 101683 | 11423 | 8.90 | 1450162 | 112824 | 12.85 |
| `html/template.CSSEscaperRuns` | every64-64 | 327.5 | 107.3 | 3.05 | 168.7 | 84.37 | 2.00 | 1803 | 560.1 | 3.22 |
| `html/template.CSSEscaperRuns` | every64-1024 | 4686 | 985.9 | 4.75 | 2097 | 722.5 | 2.90 | 24815 | 5140 | 4.83 |
| `html/template.CSSEscaperRuns` | every64-65536 | 298003 | 61687 | 4.83 | 127140 | 47407 | 2.68 | 1621749 | 356015 | 4.56 |
| `html/template.CSSEscaperRuns` | every16-64 | 385.8 | 204.3 | 1.89 | 197.8 | 176.2 | 1.12 | 2192 | 1150 | 1.91 |
| `html/template.CSSEscaperRuns` | every16-1024 | 5660 | 2603 | 2.17 | 2683 | 2221 | 1.21 | 34287 | 14600 | 2.35 |
| `html/template.CSSEscaperRuns` | every16-65536 | 361133 | 166191 | 2.17 | 172689 | 142881 | 1.21 | 1907130 | 970086 | 1.97 |
| `html/template.ProcessURLOnto` | 8 | 44.83 | 38.97 | 1.15 | 55.96 | 51.07 | 1.10 | 256.5 | 328.0 | 0.78 |
| `html/template.ProcessURLOnto` | 16 | 53.17 | 50.70 | 1.05 | 68.64 | 47.11 | 1.46 | 487.6 | 247.0 | 1.97 |
| `html/template.ProcessURLOnto` | 64 | 113.5 | 58.76 | 1.93 | 208.8 | 56.92 | 3.67 | 1589 | 307.0 | 5.18 |
| `html/template.ProcessURLOnto` | 1024 | 1364 | 161.5 | 8.45 | 3196 | 151.3 | 21.12 | 17539 | 662.1 | 26.49 |
| `html/template.ProcessURLOnto` | 65536 | 86655 | 6799 | 12.75 | 189126 | 5330 | 35.48 | 1184174 | 24709 | 47.92 |
| `html/template.ProcessURLOnto` | every64-64 | 117.4 | 70.77 | 1.66 | 252.4 | 79.40 | 3.18 | 1335 | 383.5 | 3.48 |
| `html/template.ProcessURLOnto` | every64-1024 | 1720 | 1014 | 1.70 | 3699 | 924.7 | 4.00 | 24485 | 4127 | 5.93 |
| `html/template.ProcessURLOnto` | every64-65536 | 118108 | 65395 | 1.81 | 236714 | 62837 | 3.77 | 1399457 | 305584 | 4.58 |
| `html/template.ProcessURLOnto` | every16-64 | 179.2 | 189.7 | 0.94 | 303.1 | 178.9 | 1.69 | 1519 | 1022 | 1.49 |
| `html/template.ProcessURLOnto` | every16-1024 | 2482 | 2707 | 0.92 | 5074 | 2466 | 2.06 | 26656 | 13982 | 1.91 |
| `html/template.ProcessURLOnto` | every16-65536 | 155273 | 170665 | 0.91 | 291850 | 165745 | 1.76 | 1516732 | 967489 | 1.57 |
| `html/template.ProcessURLOntoNorm` | 8 | 40.00 | 40.77 | 0.98 | 59.23 | 59.02 | 1.00 | 296.2 | 246.1 | 1.20 |
| `html/template.ProcessURLOntoNorm` | 16 | 50.02 | 50.70 | 0.99 | 71.41 | 55.36 | 1.29 | 438.8 | 313.8 | 1.40 |
| `html/template.ProcessURLOntoNorm` | 64 | 109.4 | 68.15 | 1.61 | 270.9 | 75.91 | 3.57 | 1299 | 412.6 | 3.15 |
| `html/template.ProcessURLOntoNorm` | 1024 | 1255 | 426.1 | 2.95 | 3937 | 390.5 | 10.08 | 18439 | 2350 | 7.85 |
| `html/template.ProcessURLOntoNorm` | 65536 | 80237 | 25393 | 3.16 | 186123 | 18192 | 10.23 | 1027567 | 126222 | 8.14 |
| `html/template.ProcessURLOntoNorm` | every64-64 | 118.5 | 79.33 | 1.49 | 243.8 | 78.19 | 3.12 | 1411 | 540.6 | 2.61 |
| `html/template.ProcessURLOntoNorm` | every64-1024 | 1625 | 905.4 | 1.79 | 3689 | 868.8 | 4.25 | 18420 | 7238 | 2.54 |
| `html/template.ProcessURLOntoNorm` | every64-65536 | 109137 | 59059 | 1.85 | 291019 | 59136 | 4.92 | 1250764 | 470126 | 2.66 |
| `html/template.ProcessURLOntoNorm` | every16-64 | 164.4 | 180.2 | 0.91 | 195.5 | 209.0 | 0.94 | 1536 | 1415 | 1.09 |
| `html/template.ProcessURLOntoNorm` | every16-1024 | 2463 | 2599 | 0.95 | 4771 | 2755 | 1.73 | 25793 | 19569 | 1.32 |
| `html/template.ProcessURLOntoNorm` | every16-65536 | 152270 | 167735 | 0.91 | 315279 | 173268 | 1.82 | 1507988 | 1305932 | 1.15 |
| `html/template.EscapeLineSeparators` | 8 | 29.43 | 17.44 | 1.69 | 37.36 | 23.77 | 1.57 | 228.6 | 82.60 | 2.77 |
| `html/template.EscapeLineSeparators` | 16 | 45.72 | 23.01 | 1.99 | 62.52 | 32.14 | 1.95 | 428.4 | 116.2 | 3.69 |
| `html/template.EscapeLineSeparators` | 64 | 147.4 | 41.35 | 3.56 | 185.3 | 33.78 | 5.49 | 1633 | 184.1 | 8.87 |
| `html/template.EscapeLineSeparators` | 1024 | 2038 | 48.45 | 42.06 | 2307 | 55.51 | 41.56 | 24234 | 399.3 | 60.69 |
| `html/template.EscapeLineSeparators` | 65536 | 129624 | 772.2 | 167.86 | 176005 | 845.1 | 208.27 | 1631742 | 13598 | 120.00 |
| `html/template.EscapeLineSeparators` | every64-64 | 140.8 | 40.88 | 3.44 | 163.8 | 36.24 | 4.52 | 1592 | 180.1 | 8.84 |
| `html/template.EscapeLineSeparators` | every64-1024 | 2411 | 1065 | 2.26 | 3464 | 1103 | 3.14 | 25164 | 4075 | 6.18 |
| `html/template.EscapeLineSeparators` | every64-65536 | 160194 | 66944 | 2.39 | 183607 | 58429 | 3.14 | 1658861 | 314812 | 5.27 |
| `html/template.EscapeLineSeparators` | every16-64 | 225.9 | 163.8 | 1.38 | 252.4 | 183.5 | 1.38 | 1875 | 683.7 | 2.74 |
| `html/template.EscapeLineSeparators` | every16-1024 | 3418 | 2873 | 1.19 | 5260 | 3054 | 1.72 | 26243 | 9848 | 2.66 |
| `html/template.EscapeLineSeparators` | every16-65536 | 221530 | 176547 | 1.25 | 298918 | 194179 | 1.54 | 1773074 | 716822 | 2.47 |
| `html/template.ContainsSpecialScriptTag` | 8 | 134.1 | 31.35 | 4.28 | 85.74 | 16.02 | 5.35 | 94.03 | 59.75 | 1.57 |
| `html/template.ContainsSpecialScriptTag` | 16 | 249.8 | 31.19 | 8.01 | 167.2 | 15.41 | 10.85 | 153.8 | 44.91 | 3.42 |
| `html/template.ContainsSpecialScriptTag` | 64 | 944.2 | 34.43 | 27.42 | 656.8 | 18.68 | 35.16 | 497.9 | 95.11 | 5.23 |
| `html/template.ContainsSpecialScriptTag` | 1024 | 14836 | 43.56 | 340.59 | 10401 | 27.95 | 372.13 | 7052 | 278.8 | 25.29 |
| `html/template.ContainsSpecialScriptTag` | 65536 | 947760 | 680.3 | 1393.15 | 665414 | 663.4 | 1003.04 | 445547 | 12110 | 36.79 |
| `html/template.ContainsSpecialScriptTag` | every64-64 | 946.8 | 34.55 | 27.40 | 655.7 | 18.77 | 34.93 | 483.1 | 99.13 | 4.87 |
| `html/template.ContainsSpecialScriptTag` | every64-1024 | 15732 | 1238 | 12.71 | 11055 | 826.6 | 13.37 | 9540 | 3796 | 2.51 |
| `html/template.ContainsSpecialScriptTag` | every64-65536 | 1005942 | 82221 | 12.23 | 713050 | 55460 | 12.86 | 619870 | 244682 | 2.53 |
| `html/template.ContainsSpecialScriptTag` | every16-64 | 1093 | 265.2 | 4.12 | 770.2 | 158.2 | 4.87 | 957.8 | 608.0 | 1.58 |
| `html/template.ContainsSpecialScriptTag` | every16-1024 | 17990 | 5042 | 3.57 | 12652 | 3002 | 4.21 | 16854 | 11373 | 1.48 |
| `html/template.ContainsSpecialScriptTag` | every16-65536 | 1140364 | 323085 | 3.53 | 809747 | 193456 | 4.19 | 1102588 | 735966 | 1.50 |
| `html/template.EscapeSpecialScriptTags` | 8 | 149.2 | 47.37 | 3.15 | 102.6 | 21.70 | 4.73 | 179.5 | 146.8 | 1.22 |
| `html/template.EscapeSpecialScriptTags` | 16 | 265.0 | 47.45 | 5.58 | 187.6 | 19.82 | 9.47 | 237.2 | 129.5 | 1.83 |
| `html/template.EscapeSpecialScriptTags` | 64 | 963.3 | 51.79 | 18.60 | 691.2 | 24.37 | 28.36 | 577.3 | 178.9 | 3.23 |
| `html/template.EscapeSpecialScriptTags` | 1024 | 14876 | 85.70 | 173.58 | 10760 | 52.37 | 205.46 | 7323 | 414.0 | 17.69 |
| `html/template.EscapeSpecialScriptTags` | 65536 | 950529 | 2771 | 343.03 | 687639 | 2713 | 253.46 | 458180 | 14317 | 32.00 |
| `html/template.EscapeSpecialScriptTags` | every64-64 | 963.2 | 51.90 | 18.56 | 693.3 | 24.37 | 28.45 | 582.0 | 178.7 | 3.26 |
| `html/template.EscapeSpecialScriptTags` | every64-1024 | 14416 | 1226 | 11.76 | 10393 | 801.9 | 12.96 | 9881 | 4508 | 2.19 |
| `html/template.EscapeSpecialScriptTags` | every64-65536 | 920042 | 81601 | 11.27 | 664316 | 56669 | 11.72 | 673052 | 333878 | 2.02 |
| `html/template.EscapeSpecialScriptTags` | every16-64 | 855.3 | 279.9 | 3.06 | 612.0 | 169.5 | 3.61 | 1141 | 867.5 | 1.32 |
| `html/template.EscapeSpecialScriptTags` | every16-1024 | 12167 | 4765 | 2.55 | 8714 | 2964 | 2.94 | 17449 | 13911 | 1.25 |
| `html/template.EscapeSpecialScriptTags` | every16-65536 | 779506 | 306911 | 2.54 | 555047 | 190759 | 2.91 | 1158726 | 942359 | 1.23 |
| `html/template.Srcset` | 8 | 109.6 | 96.95 | 1.13 | 134.3 | 123.4 | 1.09 | 809.2 | 804.1 | 1.01 |
| `html/template.Srcset` | 16 | 134.0 | 118.1 | 1.13 | 135.4 | 116.9 | 1.16 | 933.3 | 782.7 | 1.19 |
| `html/template.Srcset` | 64 | 275.5 | 203.6 | 1.35 | 426.4 | 178.2 | 2.39 | 2398 | 1072 | 2.24 |
| `html/template.Srcset` | 1024 | 2589 | 1085 | 2.39 | 5446 | 1196 | 4.55 | 30168 | 5242 | 5.76 |
| `html/template.Srcset` | 65536 | 155529 | 59807 | 2.60 | 299696 | 69643 | 4.30 | 1861769 | 284760 | 6.54 |
| `html/template.Srcset` | every64-64 | 286.2 | 188.1 | 1.52 | 428.6 | 223.9 | 1.91 | 2318 | 1021 | 2.27 |
| `html/template.Srcset` | every64-1024 | 3902 | 2737 | 1.43 | 6798 | 2770 | 2.45 | 32546 | 14927 | 2.18 |
| `html/template.Srcset` | every64-65536 | 254053 | 169024 | 1.50 | 455139 | 156874 | 2.90 | 1956108 | 923355 | 2.12 |
| `html/template.Srcset` | every16-64 | 473.8 | 455.3 | 1.04 | 681.2 | 612.0 | 1.11 | 3293 | 3300 | 1.00 |
| `html/template.Srcset` | every16-1024 | 8434 | 7633 | 1.10 | 9563 | 8923 | 1.07 | 51987 | 42903 | 1.21 |
| `html/template.Srcset` | every16-65536 | 499042 | 482561 | 1.03 | 583196 | 607610 | 0.96 | 2852209 | 3112846 | 0.92 |

The rows of `internal/bytescan` of the same step, the run functions alone (the load average was 19.64 19.49 18.95 at the start and 18.73 18.99 18.98 at the end):

| function | size | gcc: ported, ns | SIMD, ns | times as fast | clang: ported, ns | SIMD, ns | times as fast | native: ported, ns | SIMD, ns | times as fast |
|---|---|---|---|---|---|---|---|---|---|---|
| `internal/bytescan.HTMLAttrRun` | 8 | 20.87 | 16.35 | 1.28 | 12.13 | 13.08 | 0.93 | 124.3 | 127.8 | 0.97 |
| `internal/bytescan.HTMLAttrRun` | 64 | 142.4 | 32.36 | 4.40 | 56.10 | 22.72 | 2.47 | 879.0 | 133.9 | 6.56 |
| `internal/bytescan.HTMLAttrRun` | 1024 | 2104 | 219.0 | 9.61 | 714.7 | 189.1 | 3.78 | 14055 | 1078 | 13.04 |
| `internal/bytescan.HTMLAttrRun` | 65536 | 132681 | 12407 | 10.69 | 42221 | 10827 | 3.90 | 910968 | 64593 | 14.10 |
| `internal/bytescan.HTMLAttrNormRun` | 8 | 27.40 | 15.97 | 1.72 | 11.72 | 14.00 | 0.84 | 109.7 | 113.2 | 0.97 |
| `internal/bytescan.HTMLAttrNormRun` | 64 | 191.9 | 26.22 | 7.32 | 56.18 | 21.80 | 2.58 | 776.5 | 133.4 | 5.82 |
| `internal/bytescan.HTMLAttrNormRun` | 1024 | 2851 | 181.4 | 15.72 | 700.0 | 181.0 | 3.87 | 12160 | 1068 | 11.39 |
| `internal/bytescan.HTMLAttrNormRun` | 65536 | 185379 | 10446 | 17.75 | 43100 | 10356 | 4.16 | 802846 | 64033 | 12.54 |
| `internal/bytescan.HTMLNospaceRun` | 8 | 27.43 | 29.05 | 0.94 | 17.14 | 18.89 | 0.91 | 203.1 | 207.2 | 0.98 |
| `internal/bytescan.HTMLNospaceRun` | 64 | 167.8 | 52.12 | 3.22 | 104.2 | 29.93 | 3.48 | 1516 | 188.9 | 8.03 |
| `internal/bytescan.HTMLNospaceRun` | 1024 | 2486 | 529.7 | 4.69 | 1487 | 304.6 | 4.88 | 24221 | 1669 | 14.51 |
| `internal/bytescan.HTMLNospaceRun` | 65536 | 156617 | 31280 | 5.01 | 95201 | 18344 | 5.19 | 1626018 | 101645 | 16.00 |
| `internal/bytescan.HTMLNospaceNormRun` | 8 | 28.18 | 27.04 | 1.04 | 14.95 | 15.60 | 0.96 | 193.3 | 197.7 | 0.98 |
| `internal/bytescan.HTMLNospaceNormRun` | 64 | 187.1 | 48.11 | 3.89 | 97.40 | 30.20 | 3.23 | 1440 | 185.3 | 7.77 |
| `internal/bytescan.HTMLNospaceNormRun` | 1024 | 2789 | 458.8 | 6.08 | 1359 | 304.3 | 4.47 | 22742 | 1662 | 13.68 |
| `internal/bytescan.HTMLNospaceNormRun` | 65536 | 177252 | 27121 | 6.54 | 88193 | 17880 | 4.93 | 1558102 | 100636 | 15.48 |
| `internal/bytescan.JSStrRun` | 8 | 27.05 | 19.69 | 1.37 | 14.35 | 20.67 | 0.69 | 175.6 | 180.1 | 0.98 |
| `internal/bytescan.JSStrRun` | 64 | 186.7 | 53.36 | 3.50 | 97.64 | 29.33 | 3.33 | 1311 | 190.1 | 6.90 |
| `internal/bytescan.JSStrRun` | 1024 | 2791 | 495.0 | 5.64 | 1396 | 283.6 | 4.92 | 20753 | 1774 | 11.70 |
| `internal/bytescan.JSStrRun` | 65536 | 179774 | 30016 | 5.99 | 89217 | 15712 | 5.68 | 1423085 | 107603 | 13.23 |
| `internal/bytescan.JSStrNormRun` | 8 | 27.49 | 19.43 | 1.41 | 14.43 | 22.31 | 0.65 | 165.5 | 168.5 | 0.98 |
| `internal/bytescan.JSStrNormRun` | 64 | 182.4 | 49.86 | 3.66 | 98.15 | 28.09 | 3.49 | 1215 | 176.0 | 6.90 |
| `internal/bytescan.JSStrNormRun` | 1024 | 2793 | 438.0 | 6.38 | 1382 | 256.2 | 5.39 | 18849 | 1566 | 12.04 |
| `internal/bytescan.JSStrNormRun` | 65536 | 179917 | 26920 | 6.68 | 87588 | 15172 | 5.77 | 1283260 | 95249 | 13.47 |
| `internal/bytescan.JSTmplRun` | 8 | 28.15 | 29.29 | 0.96 | 20.04 | 21.54 | 0.93 | 215.0 | 220.6 | 0.97 |
| `internal/bytescan.JSTmplRun` | 64 | 179.6 | 66.05 | 2.72 | 190.7 | 33.38 | 5.71 | 1617 | 231.8 | 6.98 |
| `internal/bytescan.JSTmplRun` | 1024 | 2812 | 649.5 | 4.33 | 2361 | 339.4 | 6.96 | 25466 | 2315 | 11.00 |
| `internal/bytescan.JSTmplRun` | 65536 | 178464 | 40551 | 4.40 | 142095 | 20246 | 7.02 | 1680743 | 141614 | 11.87 |
| `internal/bytescan.JSRegexpRun` | 8 | 34.04 | 42.58 | 0.80 | 14.24 | 18.71 | 0.76 | 234.6 | 230.6 | 1.02 |
| `internal/bytescan.JSRegexpRun` | 64 | 205.5 | 77.06 | 2.67 | 80.78 | 38.96 | 2.07 | 1740 | 223.7 | 7.78 |
| `internal/bytescan.JSRegexpRun` | 1024 | 3078 | 761.9 | 4.04 | 1558 | 420.2 | 3.71 | 27806 | 2124 | 13.09 |
| `internal/bytescan.JSRegexpRun` | 65536 | 193913 | 45719 | 4.24 | 80950 | 25817 | 3.14 | 1881162 | 132181 | 14.23 |
| `internal/bytescan.CSSRun` | 8 | 46.46 | 46.28 | 1.00 | 19.52 | 21.03 | 0.93 | 243.7 | 243.3 | 1.00 |
| `internal/bytescan.CSSRun` | 64 | 312.3 | 78.15 | 4.00 | 136.3 | 36.90 | 3.69 | 1819 | 247.8 | 7.34 |
| `internal/bytescan.CSSRun` | 1024 | 4820 | 760.4 | 6.34 | 2128 | 391.7 | 5.43 | 29351 | 2382 | 12.32 |
| `internal/bytescan.CSSRun` | 65536 | 304790 | 46025 | 6.62 | 139301 | 23205 | 6.00 | 1959735 | 146180 | 13.41 |
| `internal/bytescan.URLNormRun` | 8 | 15.80 | 17.54 | 0.90 | 31.19 | 31.25 | 1.00 | 431.2 | 427.4 | 1.01 |
| `internal/bytescan.URLNormRun` | 64 | 96.58 | 64.91 | 1.49 | 219.4 | 38.93 | 5.64 | 3194 | 285.3 | 11.20 |
| `internal/bytescan.URLNormRun` | 1024 | 1200 | 685.3 | 1.75 | 3282 | 374.8 | 8.76 | 52533 | 2183 | 24.06 |
| `internal/bytescan.URLNormRun` | 65536 | 58350 | 42400 | 1.38 | 214295 | 22388 | 9.57 | 3693222 | 130161 | 28.37 |
| `internal/bytescan.HTMLNonSpaceRun` | 8 | 16.49 | 15.84 | 1.04 | 16.90 | 20.08 | 0.84 | 97.57 | 102.2 | 0.95 |
| `internal/bytescan.HTMLNonSpaceRun` | 64 | 98.72 | 27.04 | 3.65 | 102.8 | 17.74 | 5.79 | 663.8 | 112.3 | 5.91 |
| `internal/bytescan.HTMLNonSpaceRun` | 1024 | 1404 | 177.4 | 7.91 | 1530 | 174.3 | 8.78 | 10635 | 895.4 | 11.88 |
| `internal/bytescan.HTMLNonSpaceRun` | 65536 | 89688 | 10320 | 8.69 | 95417 | 10029 | 9.51 | 727607 | 52305 | 13.91 |
| `internal/bytescan.HTMLSpaceAlnumRun` | 8 | 26.30 | 34.71 | 0.76 | 17.51 | 17.65 | 0.99 | 145.8 | 154.3 | 0.94 |
| `internal/bytescan.HTMLSpaceAlnumRun` | 64 | 153.2 | 47.20 | 3.25 | 111.0 | 28.63 | 3.88 | 1060 | 159.5 | 6.65 |
| `internal/bytescan.HTMLSpaceAlnumRun` | 1024 | 2229 | 417.4 | 5.34 | 1571 | 261.7 | 6.00 | 16691 | 1353 | 12.34 |
| `internal/bytescan.HTMLSpaceAlnumRun` | 65536 | 144470 | 25090 | 5.76 | 99748 | 15761 | 6.33 | 1119592 | 80511 | 13.91 |

The rows of `ProcessURLOnto`, `ProcessURLOntoNorm`, `Srcset` and `EscapeLineSeparators` are of a second run of those pairs alone (`scripts/bench-simd.sh -bench`, a load average of 9.93 at the start and 13.58 at the end), made after the first run, whose load average was 2.13 at the start and 14.16 at the end, because `EscapeLineSeparators` and `processURLOnto` had been changed (below).

### Where a row of step 41.2 is not 1.5 times as fast

- The rows of 8 bytes (0.78 to 1.20 for the eight pairs of the first six lines of the table): a text of fewer than 16 bytes runs Go's loop on both sides (`htmlReplacer`, `replace`, `cssEscaper`) or goes to Go's body of the function (`processURLOnto`), so what the rows show is the test of the length and the noise of the measure; the version starts to be called at 16 bytes.
- `every16-N`, a byte to escape in every 16 bytes: the runs are one vector long, and the work that is left is the writing of the escapes. `htmlReplacer` is 1.88 to 2.12 with gcc, 1.30 to 1.42 with clang and 1.78 to 2.06 natively; `replace` 1.94 to 2.03 with gcc, 1.41 to 1.43 with clang and 2.13 to 2.43 natively; `cssEscaper` 1.89 to 2.17 with gcc, 1.12 to 1.21 with clang and 1.91 to 2.35 natively.
- Everything from 64 bytes on with no byte to escape, or one in 64, is 1.35 to over 1000 times as fast with every backend, but for the rows below (the over 1000 are `bytes.IndexByte` against Go's loop over single bytes, with a text of 65536 bytes).
- **`processURLOnto` with gcc, a byte to escape in every 16** (`ProcessURLOnto`: 0.94, 0.92 and 0.91 at 64, 1024 and 65536 bytes; `ProcessURLOntoNorm`: 0.91, 0.95 and 0.91; with clang `ProcessURLOntoNorm` of 64 bytes 0.94): gcc compiles Go's `switch` into a loop of about 1.8 ns for a byte (113 ns for 64 bytes without a byte to escape), so the 16 bytes between two escapes cost about as much as the call of the search for the end of the run. The ranges of `ProcessURLOnto` and of `ProcessURLOntoNorm` (the first number of each pair is for `ProcessURLOnto`): a byte to escape in every 16 bytes: gcc 0.91 to 0.94 and 0.91 to 0.95, clang 1.69 to 2.06 and 0.94 to 1.82, native 1.49 to 1.91 and 1.09 to 1.32; in every 64: gcc 1.66 to 1.81 and 1.49 to 1.85, clang 3.18 to 4.00 and 3.12 to 4.92, native 3.48 to 5.93 and 2.54 to 2.66; none: gcc 1.93 to 12.75 and 1.61 to 3.16, clang 3.67 to 35.48 and 3.57 to 10.23, native 5.18 to 47.92 and 3.15 to 8.14. The rows named above stay, and are in the section "Kept rows below 1.0". Two other forms were slower (below).
- `Srcset` of elements of 14 bytes (`every16`): an element shorter than 16 bytes runs Go's loops on both sides, so 0.96 (clang) and 0.92 (native) at 65536 bytes are the noise of the measure and the two comparisons of the length that come before each loop (the same row is 1.03 with gcc and 1.00 to 1.21 at the other sizes). From 64 bytes without a comma: 1.35 to 2.60 with gcc, 2.39 to 4.55 with clang and 2.24 to 6.54 natively; with a comma in every 64: 1.43 to 1.52 with gcc, 1.91 to 2.90 with clang and 2.12 to 2.27 natively.
- `EscapeLineSeparators` with one 3-byte rune in every 16 bytes is 1.19 to 1.38 with gcc, 1.38 to 1.72 with clang and 2.47 to 2.74 natively. A first form asked `bytes.IndexByte` after each rune and was 0.91 and 0.93 with gcc at 1024 and 65536 bytes; the function now looks for the 0xe2 by hand in the first 16 bytes and asks the search for the rest.
- `ContainsSpecialScriptTag` and `EscapeSpecialScriptTags`, with a `<` that is no match in every 16 bytes (the test of a match, `specialScriptTagLen`, is the same code in both, and `bytes.IndexByte` finds the next `<`): `ContainsSpecialScriptTag` is 3.53 to 4.12 with gcc, 4.19 to 4.87 with clang and 1.48 to 1.58 natively, `EscapeSpecialScriptTags` 2.54 to 3.06 with gcc, 2.91 to 3.61 with clang and 1.23 to 1.32 natively.

### Step 41.2: tried and not kept

Three forms of `processURLOnto` and `srcsetFilterAndEscaper` were written; the table of this section has the third.

**The first form** put the test for a run (`simd.Enabled() && n-i >= bytescan.Lead`) inside Go's loop of `processURLOnto`, for every byte, and `srcsetFilterAndEscaper` looked for the next comma with `strings.IndexByte` once an element had gone on for 16 bytes. The check of every byte cost gcc 20 to 25% for a short URL (0.76 to 0.78 times as fast for 8 bytes), and a srcset of elements of 14 bytes was 0.78 to 0.89 times as fast with every backend. The function is now two: `processURLOnto` is Go's body for a text of fewer than 16 bytes and sends a longer one to `processURLOntoRuns`, and the comma is no longer searched for with vectors (the elements of a srcset are told apart with Go's loop; the vectors are for the URL and the metadata of an element). The rows of the first form (a load average of 18.17 18.17 16.75 at the start and 18.58 18.81 18.51 at the end; the rows of `Srcset` are the ones that decided):

| function | size | gcc: ported, ns | SIMD, ns | times as fast | clang: ported, ns | SIMD, ns | times as fast | native: ported, ns | SIMD, ns | times as fast |
|---|---|---|---|---|---|---|---|---|---|---|
| `html/template.ProcessURLOnto` | 8 | 71.19 | 91.26 | 0.78 | 74.51 | 80.00 | 0.93 | 378.2 | 442.7 | 0.85 |
| `html/template.ProcessURLOnto` | 16 | 90.13 | 80.04 | 1.13 | 94.16 | 64.00 | 1.47 | 595.0 | 302.5 | 1.97 |
| `html/template.ProcessURLOnto` | 64 | 210.0 | 95.79 | 2.19 | 291.5 | 77.34 | 3.77 | 1865 | 355.7 | 5.24 |
| `html/template.ProcessURLOnto` | 1024 | 2655 | 244.7 | 10.85 | 4152 | 191.9 | 21.64 | 26661 | 903.6 | 29.51 |
| `html/template.ProcessURLOnto` | 65536 | 166305 | 10499 | 15.84 | 249342 | 7911 | 31.52 | 1668814 | 33711 | 49.50 |
| `html/template.ProcessURLOnto` | every64-64 | 233.7 | 116.8 | 2.00 | 296.0 | 94.51 | 3.13 | 1952 | 504.6 | 3.87 |
| `html/template.ProcessURLOnto` | every64-1024 | 3175 | 1303 | 2.44 | 4416 | 1096 | 4.03 | 28792 | 5586 | 5.15 |
| `html/template.ProcessURLOnto` | every64-65536 | 210181 | 87008 | 2.42 | 308626 | 71262 | 4.33 | 1908619 | 412771 | 4.62 |
| `html/template.ProcessURLOnto` | every16-64 | 310.5 | 273.9 | 1.13 | 323.2 | 218.3 | 1.48 | 2336 | 1249 | 1.87 |
| `html/template.ProcessURLOnto` | every16-1024 | 4560 | 3720 | 1.23 | 5827 | 2816 | 2.07 | 34177 | 17097 | 2.00 |
| `html/template.ProcessURLOnto` | every16-65536 | 286340 | 239775 | 1.19 | 342089 | 179611 | 1.90 | 2273542 | 1195088 | 1.90 |
| `html/template.ProcessURLOntoNorm` | 8 | 69.00 | 90.19 | 0.77 | 70.17 | 79.90 | 0.88 | 372.7 | 445.3 | 0.84 |
| `html/template.ProcessURLOntoNorm` | 16 | 89.88 | 88.06 | 1.02 | 89.84 | 73.89 | 1.22 | 597.6 | 402.0 | 1.49 |
| `html/template.ProcessURLOntoNorm` | 64 | 212.0 | 120.1 | 1.77 | 285.8 | 95.67 | 2.99 | 1868 | 510.4 | 3.66 |
| `html/template.ProcessURLOntoNorm` | 1024 | 2570 | 774.9 | 3.32 | 4170 | 456.6 | 9.13 | 26648 | 2544 | 10.47 |
| `html/template.ProcessURLOntoNorm` | 65536 | 167628 | 45473 | 3.69 | 264810 | 24944 | 10.62 | 1662481 | 135372 | 12.28 |
| `html/template.ProcessURLOntoNorm` | every64-64 | 232.8 | 138.6 | 1.68 | 278.2 | 110.4 | 2.52 | 1926 | 635.9 | 3.03 |
| `html/template.ProcessURLOntoNorm` | every64-1024 | 3259 | 1574 | 2.07 | 4317 | 1175 | 3.67 | 28265 | 7826 | 3.61 |
| `html/template.ProcessURLOntoNorm` | every64-65536 | 207882 | 101615 | 2.05 | 283953 | 74711 | 3.80 | 1882750 | 558805 | 3.37 |
| `html/template.ProcessURLOntoNorm` | every16-64 | 313.6 | 296.3 | 1.06 | 316.5 | 245.8 | 1.29 | 2351 | 1633 | 1.44 |
| `html/template.ProcessURLOntoNorm` | every16-1024 | 4538 | 4041 | 1.12 | 5617 | 3313 | 1.70 | 35113 | 24016 | 1.46 |
| `html/template.ProcessURLOntoNorm` | every16-65536 | 300238 | 260538 | 1.15 | 358927 | 208585 | 1.72 | 2293924 | 1590580 | 1.44 |
| `html/template.Srcset` | 8 | 191.1 | 220.3 | 0.87 | 170.5 | 193.3 | 0.88 | 959.7 | 1037 | 0.93 |
| `html/template.Srcset` | 16 | 225.1 | 238.7 | 0.94 | 196.7 | 204.7 | 0.96 | 1269 | 1019 | 1.25 |
| `html/template.Srcset` | 64 | 484.6 | 322.6 | 1.50 | 569.7 | 254.1 | 2.24 | 3297 | 1349 | 2.44 |
| `html/template.Srcset` | 1024 | 5188 | 1197 | 4.33 | 7011 | 819.6 | 8.55 | 41421 | 4721 | 8.77 |
| `html/template.Srcset` | 65536 | 317683 | 59380 | 5.35 | 357215 | 37713 | 9.47 | 2624514 | 219506 | 11.96 |
| `html/template.Srcset` | every64-64 | 486.0 | 317.7 | 1.53 | 564.0 | 263.2 | 2.14 | 3323 | 1339 | 2.48 |
| `html/template.Srcset` | every64-1024 | 7281 | 4372 | 1.67 | 8059 | 3302 | 2.44 | 48422 | 17922 | 2.70 |
| `html/template.Srcset` | every64-65536 | 464223 | 279317 | 1.66 | 528885 | 206658 | 2.56 | 3021197 | 1206617 | 2.50 |
| `html/template.Srcset` | every16-64 | 811.8 | 1047 | 0.78 | 737.9 | 875.9 | 0.84 | 4091 | 4820 | 0.85 |
| `html/template.Srcset` | every16-1024 | 13021 | 16739 | 0.78 | 12016 | 13957 | 0.86 | 60855 | 68586 | 0.89 |
| `html/template.Srcset` | every16-65536 | 810697 | 1044746 | 0.78 | 765252 | 884788 | 0.86 | 3907066 | 4383724 | 0.89 |

**The second form** of `processURLOntoRuns` took 16 bytes by hand after the start and after each byte that it escapes, and asked for a run when the stretch ended, so that a text with a byte to escape every few bytes would never ask. It was slower in every row where a byte is escaped every 16 (gcc 0.63 to 0.83; a load average of 12.04 11.89 10.49 at the start and 16.68 15.23 12.58 at the end) and for 64 bytes of clean text (gcc 1.40 where the third form is 1.93), so it was replaced by the third. (`min` and the loop with a bound that the body changes cost gcc more than the check of each byte.)

| function | size | gcc: ported, ns | SIMD, ns | times as fast | clang: ported, ns | SIMD, ns | times as fast | native: ported, ns | SIMD, ns | times as fast |
|---|---|---|---|---|---|---|---|---|---|---|
| `html/template.ProcessURLOnto` | 8 | 42.95 | 44.43 | 0.97 | 45.29 | 47.71 | 0.95 | 392.1 | 372.1 | 1.05 |
| `html/template.ProcessURLOnto` | 16 | 51.35 | 65.07 | 0.79 | 63.84 | 67.59 | 0.94 | 568.5 | 704.1 | 0.81 |
| `html/template.ProcessURLOnto` | 64 | 115.2 | 82.42 | 1.40 | 231.9 | 79.36 | 2.92 | 2089 | 881.2 | 2.37 |
| `html/template.ProcessURLOnto` | 1024 | 1418 | 179.4 | 7.90 | 3008 | 151.3 | 19.88 | 30436 | 1549 | 19.65 |
| `html/template.ProcessURLOnto` | 65536 | 89442 | 6649 | 13.45 | 186918 | 5736 | 32.59 | 1773321 | 31914 | 55.57 |
| `html/template.ProcessURLOnto` | every64-64 | 123.8 | 95.30 | 1.30 | 318.7 | 86.00 | 3.71 | 2155 | 1041 | 2.07 |
| `html/template.ProcessURLOnto` | every64-1024 | 1790 | 1304 | 1.37 | 4894 | 1248 | 3.92 | 31449 | 14749 | 2.13 |
| `html/template.ProcessURLOnto` | every64-65536 | 113840 | 89218 | 1.28 | 316003 | 88195 | 3.58 | 1973443 | 966418 | 2.04 |
| `html/template.ProcessURLOnto` | every16-64 | 188.3 | 227.1 | 0.83 | 328.7 | 224.0 | 1.47 | 2554 | 2813 | 0.91 |
| `html/template.ProcessURLOnto` | every16-1024 | 2688 | 3272 | 0.82 | 6441 | 4468 | 1.44 | 37665 | 42458 | 0.89 |
| `html/template.ProcessURLOnto` | every16-65536 | 169504 | 215154 | 0.79 | 383873 | 274330 | 1.40 | 2182834 | 2732338 | 0.80 |
| `html/template.ProcessURLOntoNorm` | 8 | 43.18 | 41.15 | 1.05 | 78.93 | 82.34 | 0.96 | 375.6 | 389.1 | 0.97 |
| `html/template.ProcessURLOntoNorm` | 16 | 52.47 | 62.19 | 0.84 | 106.6 | 103.2 | 1.03 | 632.7 | 747.3 | 0.85 |
| `html/template.ProcessURLOntoNorm` | 64 | 106.4 | 89.03 | 1.20 | 314.2 | 141.3 | 2.22 | 1995 | 989.9 | 2.02 |
| `html/template.ProcessURLOntoNorm` | 1024 | 1330 | 487.3 | 2.73 | 4746 | 542.7 | 8.75 | 30753 | 3130 | 9.83 |
| `html/template.ProcessURLOntoNorm` | 65536 | 92378 | 27121 | 3.41 | 262132 | 26911 | 9.74 | 1921402 | 135355 | 14.20 |
| `html/template.ProcessURLOntoNorm` | every64-64 | 125.3 | 104.8 | 1.20 | 329.7 | 167.1 | 1.97 | 2161 | 1227 | 1.76 |
| `html/template.ProcessURLOntoNorm` | every64-1024 | 1738 | 1258 | 1.38 | 4968 | 2036 | 2.44 | 32545 | 16825 | 1.93 |
| `html/template.ProcessURLOntoNorm` | every64-65536 | 116568 | 85486 | 1.36 | 347158 | 139422 | 2.49 | 2094526 | 1065891 | 1.97 |
| `html/template.ProcessURLOntoNorm` | every16-64 | 167.4 | 213.4 | 0.78 | 363.2 | 333.9 | 1.09 | 2519 | 2815 | 0.89 |
| `html/template.ProcessURLOntoNorm` | every16-1024 | 2563 | 3224 | 0.79 | 6581 | 6312 | 1.04 | 38065 | 44144 | 0.86 |
| `html/template.ProcessURLOntoNorm` | every16-65536 | 160398 | 253606 | 0.63 | 393413 | 354580 | 1.11 | 2483558 | 2847808 | 0.87 |

The rows are those of benchmarks of earlier forms of the code; the table keeps them for the record, and `docs/simd_test.go` asks for no row of them.

### Step 41.2: without a version

`decodeCSS` (it looks for each backslash with `bytes.IndexByte`, which has a version, and decodes the escape: one rune at a time), `stripTags` (it walks the transition functions, whose scans are `bytes.IndexAny`, `bytes.Index` and `bytes.IndexByte`), `htmlNameFilter` (the name of an attribute or of an element, a few bytes; `strings.ToLower` has a version, and the rest is a lookup in a map), `isHTMLSpace` and `isHTMLSpaceOrASCIIAlnum` (single-byte tests), the transition functions and their helpers (`tText`, `tTag`, `tAttr`, `tURL`, `tJS`, `tCSS` and the like: a walk of the text of a template, once for each template, with `bytes.IndexAny` and `bytes.Index` for the scans) and the escapers that return a constant (`commentEscaper`). The reviewer's judgement is confirmed for these: no input of theirs is long in a program that runs templates, and none has a loop over a long text of bytes that is not a call of a function with a version; `htmlNameFilter` over a name of 1024 bytes was not measured, since no attribute has one.

## `encoding/xml` (step 41.3)

`encoding/xml` looks for the end of a run of plain bytes in the places where Go steps over one byte at a time: the text of the decoder (`Decoder.text`, with its check that every character is one of XML), the names (`readName`, `isName`, `isNameString`) and the escaping of the encoder (`escapeText`, `EscapeString`). The searches are five functions of `internal/bytescan` (`XMLRun`, `XMLTextRun`, `XMLDataRun`, `XMLCharRun`, `XMLNameRun`; their sets are in its `PORT.md`), 16 bytes at once and 32 with AVX2 once a run has gone on. The decoder reads a window of its input in memory (`sliceReader`, `Decoder.window`) so that a run is looked for in the bytes and not through `ReadByte`. This holds where the reader shows what it has read (a `bufio.Reader`, and the reader of `Unmarshal`); over a `strings.Reader` or a `bytes.Reader` the decoder reads a byte at a time, and the rows of `DecodeText` and `ReadName` are of the first kind. Each function of the package has its version inside its own body, behind `simd.Enabled()` and a length, and a run is asked for only after the first bytes, so a text full of special bytes costs a comparison more for a byte and no call. The ported bodies are the `...Generic` functions of `simd_test.vare`, which the benchmarks of each pair and the tests of comparison use.

ns for one call, the least of 3 runs of 300ms, run by `scripts/bench-simd.sh` at a load average of 3 to 7, on an AMD Ryzen 9 6900HX. A case is the number of bytes of the text; a case of `often-N` has a byte that must be escaped in every 16.

| function | size | gcc: ported, ns | SIMD, ns | times as fast | clang: ported, ns | SIMD, ns | times as fast | native: ported, ns | SIMD, ns | times as fast |
|---|---|---|---|---|---|---|---|---|---|---|
| `encoding/xml.EscapeText` | 8 | 45.87 | 49.04 | 0.94 | 42.68 | 47.83 | 0.89 | 351.4 | 364.7 | 0.96 |
| `encoding/xml.EscapeText` | 64 | 280.4 | 49.52 | 5.66 | 216.1 | 40.84 | 5.29 | 2463 | 141.6 | 17.39 |
| `encoding/xml.EscapeText` | often-64 | 378.3 | 257.4 | 1.47 | 313.7 | 226.5 | 1.38 | 2737 | 705.3 | 3.88 |
| `encoding/xml.EscapeText` | 1024 | 4785 | 151.3 | 31.63 | 3194 | 123.8 | 25.80 | 38606 | 685.9 | 56.29 |
| `encoding/xml.EscapeText` | often-1024 | 6305 | 3744 | 1.68 | 5121 | 3341 | 1.53 | 42666 | 10234 | 4.17 |
| `encoding/xml.EscapeText` | 65536 | 307271 | 7546 | 40.72 | 203250 | 6290 | 32.31 | 2468557 | 35801 | 68.95 |
| `encoding/xml.EscapeString` | 8 | 223.0 | 220.0 | 1.01 | 174.9 | 175.4 | 1.00 | 1084 | 1126 | 0.96 |
| `encoding/xml.EscapeString` | 64 | 546.0 | 192.2 | 2.84 | 343.5 | 166.2 | 2.07 | 2839 | 908.2 | 3.13 |
| `encoding/xml.EscapeString` | often-64 | 658.4 | 339.5 | 1.94 | 431.0 | 297.7 | 1.45 | 3273 | 1599 | 2.05 |
| `encoding/xml.EscapeString` | 1024 | 7110 | 321.5 | 22.12 | 3077 | 276.7 | 11.12 | 32429 | 1481 | 21.90 |
| `encoding/xml.EscapeString` | often-1024 | 8729 | 2435 | 3.58 | 4142 | 2295 | 1.80 | 39446 | 12845 | 3.07 |
| `encoding/xml.EscapeString` | 65536 | 445931 | 7718 | 57.78 | 189054 | 6474 | 29.20 | 2021015 | 36613 | 55.20 |
| `encoding/xml.DecodeText` | 8 | 115.5 | 115.5 | 1.00 | 137.6 | 133.0 | 1.03 | 668.9 | 610.2 | 1.10 |
| `encoding/xml.DecodeText` | 64 | 805.6 | 245.1 | 3.29 | 954.1 | 283.8 | 3.36 | 4435 | 1116 | 3.97 |
| `encoding/xml.DecodeText` | 1024 | 12327 | 418.5 | 29.46 | 14689 | 454.9 | 32.29 | 68829 | 2281 | 30.17 |
| `encoding/xml.DecodeText` | 65536 | 799935 | 12788 | 62.55 | 944819 | 12217 | 77.34 | 4396945 | 77783 | 56.53 |
| `encoding/xml.ReadName` | 8 | 130.6 | 133.0 | 0.98 | 138.0 | 143.8 | 0.96 | 529.0 | 553.4 | 0.96 |
| `encoding/xml.ReadName` | 64 | 957.1 | 315.3 | 3.04 | 1032 | 327.2 | 3.15 | 3700 | 1181 | 3.13 |
| `encoding/xml.ReadName` | 1024 | 14847 | 1713 | 8.67 | 16005 | 1613 | 9.92 | 58186 | 2783 | 20.91 |
| `encoding/xml.ReadName` | 65536 | 954360 | 91674 | 10.41 | 1046226 | 85816 | 12.19 | 3712721 | 108286 | 34.29 |
| `encoding/xml.IsName` | 8 | 68.31 | 68.37 | 1.00 | 60.07 | 59.69 | 1.01 | 363.3 | 366.9 | 0.99 |
| `encoding/xml.IsName` | 64 | 584.9 | 34.99 | 16.72 | 485.9 | 24.24 | 20.05 | 3088 | 169.3 | 18.24 |
| `encoding/xml.IsName` | 1024 | 9687 | 219.6 | 44.11 | 7952 | 141.0 | 56.40 | 50553 | 1078 | 46.90 |
| `encoding/xml.IsName` | 65536 | 622388 | 12655 | 49.18 | 509722 | 7600 | 67.07 | 3260256 | 62097 | 52.50 |

The rows of `internal/bytescan` of the same step, the run functions alone:

| function | size | gcc: ported, ns | SIMD, ns | times as fast | clang: ported, ns | SIMD, ns | times as fast | native: ported, ns | SIMD, ns | times as fast |
|---|---|---|---|---|---|---|---|---|---|---|
| `internal/bytescan.XMLRun` | 8 | 14.49 | 14.43 | 1.00 | 7.089 | 6.993 | 1.01 | 75.24 | 114.6 | 0.66 |
| `internal/bytescan.XMLRun` | 64 | 67.71 | 20.71 | 3.27 | 47.14 | 9.240 | 5.10 | 549.2 | 74.30 | 7.39 |
| `internal/bytescan.XMLRun` | 1024 | 954.6 | 108.9 | 8.77 | 638.3 | 89.10 | 7.16 | 8420 | 586.6 | 14.35 |
| `internal/bytescan.XMLRun` | 65536 | 60533 | 6334 | 9.56 | 40302 | 5058 | 7.97 | 537083 | 34355 | 15.63 |
| `internal/bytescan.XMLTextRun` | 8 | 15.12 | 14.81 | 1.02 | 11.40 | 12.67 | 0.90 | 80.89 | 120.5 | 0.67 |
| `internal/bytescan.XMLTextRun` | 64 | 67.80 | 21.94 | 3.09 | 80.34 | 12.63 | 6.36 | 585.6 | 83.09 | 7.05 |
| `internal/bytescan.XMLTextRun` | 1024 | 954.2 | 130.3 | 7.32 | 1270 | 101.4 | 12.52 | 9152 | 747.7 | 12.24 |
| `internal/bytescan.XMLTextRun` | 65536 | 60617 | 7603 | 7.97 | 80753 | 5697 | 14.17 | 590276 | 45257 | 13.04 |
| `internal/bytescan.XMLDataRun` | 8 | 19.12 | 17.46 | 1.10 | 6.468 | 9.647 | 0.67 | 80.23 | 121.3 | 0.66 |
| `internal/bytescan.XMLDataRun` | 64 | 74.90 | 24.32 | 3.08 | 46.81 | 13.56 | 3.45 | 559.3 | 98.69 | 5.67 |
| `internal/bytescan.XMLDataRun` | 1024 | 961.6 | 114.2 | 8.42 | 638.5 | 111.8 | 5.71 | 8619 | 831.5 | 10.37 |
| `internal/bytescan.XMLDataRun` | 65536 | 60542 | 6337 | 9.55 | 40370 | 6328 | 6.38 | 550229 | 49857 | 11.04 |
| `internal/bytescan.XMLCharRun` | 8 | 12.93 | 13.59 | 0.95 | 6.067 | 8.087 | 0.75 | 56.16 | 83.66 | 0.67 |
| `internal/bytescan.XMLCharRun` | 64 | 46.20 | 20.57 | 2.25 | 31.72 | 8.256 | 3.84 | 394.1 | 69.37 | 5.68 |
| `internal/bytescan.XMLCharRun` | 1024 | 490.7 | 88.10 | 5.57 | 327.0 | 78.86 | 4.15 | 6063 | 499.4 | 12.14 |
| `internal/bytescan.XMLCharRun` | 65536 | 30298 | 5070 | 5.98 | 20207 | 4427 | 4.56 | 388281 | 28964 | 13.41 |
| `internal/bytescan.XMLNameRun` | 8 | 15.43 | 14.18 | 1.09 | 9.240 | 10.17 | 0.91 | 96.05 | 136.2 | 0.71 |
| `internal/bytescan.XMLNameRun` | 64 | 69.31 | 26.75 | 2.59 | 70.20 | 14.17 | 4.95 | 702.4 | 115.1 | 6.10 |
| `internal/bytescan.XMLNameRun` | 1024 | 956.1 | 210.2 | 4.55 | 956.3 | 130.6 | 7.32 | 10991 | 1023 | 10.74 |
| `internal/bytescan.XMLNameRun` | 65536 | 60548 | 12643 | 4.79 | 60520 | 7585 | 7.98 | 703720 | 61975 | 11.35 |

### Where a row of step 41.3 is not 1.5 times as fast

- `EscapeText` and `EscapeString` of `often-64` (1.38 to 1.94 with C, 2.05 to 3.88 natively) and `often-1024` (1.53 to 3.58 with C): there is a byte to escape in every 16, so the runs are as short as the first run that is looked for. `EscapeText` of `often-64` is 1.47 (gcc) and 1.38 (clang). The text is written the same way as without a version; the cost that remains is the writing of the escape.
- The rows of 8 bytes: a function of the package asks for a run only from 16 bytes on, so a text of 8 bytes does not go through a version, and 0.89 to 1.10 there is the noise of the measure (the native rows of `internal/bytescan` at 8 bytes, 0.66 to 0.71, are of the run functions called alone; they are not called below 16).

### Step 41.3: without a version

`Decoder.rawToken`, `space`, `getc`, `ungetc`, `attrval`, `nsname` and `name` step over single bytes and the state of the decoder; what is a run in them is in the functions above. `emitCDATA` and `procInst` search for `]]>` and for a quote in a few bytes with `bytes.Index` and `strings.Index`, which have versions. `fieldInfo.value`, `structFieldInfo`, `addFieldInfo` and the cache of types look through the fields of a type; `marshalStruct`, `marshalValue` and `unmarshal` walk values through `reflect`.

## `image`, `image/draw` and `image/internal/imageutil` (step 41.4)

Go has no assembly for these three packages. The loops over the bytes of pixels have a version with vectors, written with the port: each function keeps Go's body as `...Generic` (or as the function `...RowGeneric` for a row), and the tests of `simd_test.vare` of each package compare the two.

- `image`: `Opaque` scans each row of the pixels of `RGBA`, `NRGBA`, `RGBA64`, `NRGBA64`, `Alpha`, `Alpha16` and `NYCbCrA` for a byte that is not 0xff (`opaqueRow4`, `opaqueRow8`, `opaqueRow1`): the bytes that are not alpha are made 0xff, 16 bytes are compared at once, four vectors before each test. From 128 bytes of a row on (32 for the alpha planes).
- `image/draw`: the rows of the fast paths of `Draw` and `DrawMask`, `fillOverRow`, `fillSrcRow`, `copyOverRow`, `nrgbaOverRow`, `nrgbaSrcRow`, `grayRow`, `cmykRow`, and `fillByteRow` for the fill of a `Paletted` image. A blend of a destination and a source of 8 bits for each channel works on 16 bits (8 numbers of a vector, 2 pixels) where Go works on 32: Go's `d*(m-sa)*0x101/0xffff` is `floor(257*q/255)` of `q = d*(0xff-sa8)`, which `q16` computes as `k = (q+1+(q>>8))>>8`, `r = q-(k<<8)+k`, `q + 2k + (r>>7)`; a sum above 16 bits wraps, and Go keeps the low 8 bits of it. The identity was checked for every value of `d` and `sa8` (65536 pairs, `TestQ16`), and the blends for every value of the source, the destination and the alpha (`TestEveryByte`), each against Go's loop.
- `image/internal/imageutil`: `DrawYCbCr` converts 16 pixels at a time (`ycbcrRow`, `ycbcrRowHalf`) for the ratios 444, 440, 422 and 420, from 32 pixels of a row on; the ratios 411 and 410, and a source at a column below 0, take Go's loops. Every value of Y, Cb and Cr was checked against the formula of Go (`TestEveryYCbCr`).

ns for one call, the least of 3 runs of 300ms, run by `scripts/bench-simd.sh` on an AMD Ryzen 9 6900HX (the load average was 11.5 at the start and 1.8 at the end; the run took 799 s and its peak was 346 MB; the rows of `image/internal/imageutil` are of a second run of that package alone, at a load average of 2 to 5, after `DrawYCbCr` was made a function of three lines that calls `drawYCbCrRows`). The size is the number of bytes of a row of the destination (of `RGBA`, or of the pixels that `Opaque` scans; for the alpha planes the bytes of the plane). A row of 8 bytes is below where any of the versions starts, and so is a row of 64 bytes for `Opaque` (128), `drawGray` (128) and `DrawYCbCr` (128): those rows run the same loop twice, and 0.9 to 1.1 there is the noise of the measure. For `DrawYCbCr` it is not noise (see below).

| function | size | gcc: ported, ns | SIMD, ns | times as fast | clang: ported, ns | SIMD, ns | times as fast | native: ported, ns | SIMD, ns | times as fast |
|---|---|---|---|---|---|---|---|---|---|---|
| `image.OpaqueRow4` | 8 | 10.79 | 10.82 | 1.00 | 3.246 | 3.396 | 0.96 | 10.23 | 11.39 | 0.90 |
| `image.OpaqueRow4` | 64 | 16.96 | 16.66 | 1.02 | 12.29 | 12.63 | 0.97 | 39.12 | 34.61 | 1.13 |
| `image.OpaqueRow4` | 1024 | 167.9 | 48.42 | 3.47 | 166.5 | 31.41 | 5.30 | 442.9 | 276.4 | 1.60 |
| `image.OpaqueRow4` | 65536 | 10091 | 2228 | 4.53 | 10101 | 1595 | 6.33 | 27021 | 15993 | 1.69 |
| `image.OpaqueRow8` | 8 | 11.12 | 11.13 | 1.00 | 3.309 | 3.399 | 0.97 | 11.06 | 11.78 | 0.94 |
| `image.OpaqueRow8` | 64 | 15.13 | 15.41 | 0.98 | 10.17 | 10.47 | 0.97 | 43.34 | 41.55 | 1.04 |
| `image.OpaqueRow8` | 1024 | 114.8 | 48.82 | 2.35 | 130.0 | 32.04 | 4.06 | 558.0 | 275.2 | 2.03 |
| `image.OpaqueRow8` | 65536 | 6321 | 2230 | 2.83 | 7581 | 1594 | 4.76 | 34383 | 15919 | 2.16 |
| `image.OpaqueRow1` | 8 | 13.08 | 13.01 | 1.01 | 7.068 | 8.007 | 0.88 | 20.06 | 21.01 | 0.95 |
| `image.OpaqueRow1` | 64 | 36.71 | 17.89 | 2.05 | 42.04 | 6.817 | 6.17 | 108.3 | 38.35 | 2.82 |
| `image.OpaqueRow1` | 1024 | 332.5 | 48.48 | 6.86 | 639.0 | 31.88 | 20.04 | 1481 | 275.9 | 5.37 |
| `image.OpaqueRow1` | 65536 | 20211 | 2230 | 9.06 | 40323 | 1595 | 25.28 | 94183 | 15949 | 5.91 |
| `image/draw.FillOverRow` | 8 | 20.98 | 21.09 | 0.99 | 12.68 | 12.82 | 0.99 | 25.61 | 32.22 | 0.79 |
| `image/draw.FillOverRow` | 64 | 68.50 | 39.86 | 1.72 | 65.18 | 18.20 | 3.58 | 146.7 | 130.8 | 1.12 |
| `image/draw.FillOverRow` | 1024 | 882.3 | 224.6 | 3.93 | 956.3 | 192.5 | 4.97 | 2235 | 1569 | 1.42 |
| `image/draw.FillOverRow` | 65536 | 55548 | 12696 | 4.38 | 60506 | 12001 | 5.04 | 142491 | 99866 | 1.43 |
| `image/draw.FillSrcRow` | 8 | 14.47 | 14.80 | 0.98 | 7.412 | 7.651 | 0.97 | 21.59 | 22.74 | 0.95 |
| `image/draw.FillSrcRow` | 64 | 27.25 | 14.50 | 1.88 | 21.40 | 8.002 | 2.67 | 134.0 | 24.69 | 5.43 |
| `image/draw.FillSrcRow` | 1024 | 256.6 | 45.63 | 5.62 | 267.7 | 36.05 | 7.43 | 2090 | 166.6 | 12.55 |
| `image/draw.FillSrcRow` | 65536 | 15152 | 2541 | 5.96 | 16323 | 1914 | 8.53 | 133760 | 9867 | 13.56 |
| `image/draw.CopyOverRow` | 8 | 20.76 | 20.38 | 1.02 | 14.75 | 15.24 | 0.97 | 86.41 | 90.44 | 0.96 |
| `image/draw.CopyOverRow` | 64 | 73.04 | 47.79 | 1.53 | 83.69 | 36.29 | 2.31 | 624.2 | 205.1 | 3.04 |
| `image/draw.CopyOverRow` | 1024 | 960.5 | 308.3 | 3.12 | 1284 | 277.1 | 4.63 | 9877 | 2851 | 3.46 |
| `image/draw.CopyOverRow` | 65536 | 60557 | 17822 | 3.40 | 83133 | 16213 | 5.13 | 626221 | 180532 | 3.47 |
| `image/draw.NRGBAOverRow` | 8 | 22.01 | 21.35 | 1.03 | 16.90 | 17.00 | 0.99 | 92.88 | 103.1 | 0.90 |
| `image/draw.NRGBAOverRow` | 64 | 104.2 | 57.70 | 1.81 | 89.77 | 48.26 | 1.86 | 702.7 | 389.7 | 1.80 |
| `image/draw.NRGBAOverRow` | 1024 | 1513 | 491.8 | 3.08 | 1358 | 475.3 | 2.86 | 11177 | 5601 | 2.00 |
| `image/draw.NRGBAOverRow` | 65536 | 95969 | 29692 | 3.23 | 85799 | 28930 | 2.97 | 737947 | 356497 | 2.07 |
| `image/draw.NRGBASrcRow` | 8 | 15.47 | 16.43 | 0.94 | 8.142 | 11.64 | 0.70 | 90.18 | 88.01 | 1.02 |
| `image/draw.NRGBASrcRow` | 64 | 50.65 | 48.69 | 1.04 | 55.48 | 37.62 | 1.47 | 672.8 | 201.7 | 3.34 |
| `image/draw.NRGBASrcRow` | 1024 | 720.9 | 301.0 | 2.40 | 881.0 | 277.5 | 3.17 | 9592 | 2584 | 3.71 |
| `image/draw.NRGBASrcRow` | 65536 | 45410 | 17252 | 2.63 | 55511 | 16204 | 3.43 | 629773 | 163043 | 3.86 |
| `image/draw.GrayRow` | 8 | 15.47 | 16.01 | 0.97 | 5.617 | 9.142 | 0.61 | 44.98 | 49.49 | 0.91 |
| `image/draw.GrayRow` | 64 | 23.72 | 24.28 | 0.98 | 18.22 | 21.88 | 0.83 | 297.7 | 289.1 | 1.03 |
| `image/draw.GrayRow` | 1024 | 250.0 | 76.93 | 3.25 | 245.2 | 78.77 | 3.11 | 4752 | 482.5 | 9.85 |
| `image/draw.GrayRow` | 65536 | 15131 | 3504 | 4.32 | 15143 | 3822 | 3.96 | 323656 | 28378 | 11.41 |
| `image/draw.CMYKRow` | 8 | 16.41 | 16.61 | 0.99 | 13.65 | 14.13 | 0.97 | 64.10 | 73.61 | 0.87 |
| `image/draw.CMYKRow` | 64 | 58.58 | 47.39 | 1.24 | 66.29 | 34.94 | 1.90 | 482.4 | 186.6 | 2.59 |
| `image/draw.CMYKRow` | 1024 | 800.5 | 292.6 | 2.74 | 984.7 | 260.4 | 3.78 | 7661 | 2355 | 3.25 |
| `image/draw.CMYKRow` | 65536 | 50467 | 16740 | 3.01 | 62480 | 15241 | 4.10 | 489817 | 148163 | 3.31 |
| `image/draw.FillByteRow` | 8 | 11.72 | 14.92 | 0.79 | 4.928 | 6.084 | 0.81 | 25.67 | 24.48 | 1.05 |
| `image/draw.FillByteRow` | 64 | 19.71 | 14.19 | 1.39 | 4.622 | 5.707 | 0.81 | 151.8 | 24.73 | 6.14 |
| `image/draw.FillByteRow` | 1024 | 173.4 | 42.25 | 4.10 | 20.73 | 33.75 | 0.61 | 2195 | 176.1 | 12.46 |
| `image/draw.FillByteRow` | 65536 | 10158 | 1919 | 5.29 | 660.5 | 1912 | 0.35 | 139594 | 9981 | 13.99 |
| `image/internal/imageutil.DrawYCbCr444` | 8 | 14.83 | 22.60 | 0.66 | 16.19 | 20.34 | 0.80 | 85.47 | 91.86 | 0.93 |
| `image/internal/imageutil.DrawYCbCr444` | 64 | 66.74 | 73.22 | 0.91 | 67.90 | 71.85 | 0.95 | 419.1 | 418.3 | 1.00 |
| `image/internal/imageutil.DrawYCbCr444` | 1024 | 957.4 | 696.5 | 1.37 | 961.2 | 479.5 | 2.00 | 6026 | 1755 | 3.43 |
| `image/internal/imageutil.DrawYCbCr444` | 65536 | 60567 | 42114 | 1.44 | 60810 | 29555 | 2.06 | 541554 | 107400 | 5.04 |
| `image/internal/imageutil.DrawYCbCr420` | 8 | 17.30 | 24.95 | 0.69 | 17.13 | 20.39 | 0.84 | 95.41 | 101.4 | 0.94 |
| `image/internal/imageutil.DrawYCbCr420` | 64 | 80.39 | 88.83 | 0.90 | 82.00 | 84.82 | 0.97 | 462.1 | 476.9 | 0.97 |
| `image/internal/imageutil.DrawYCbCr420` | 1024 | 1210 | 774.7 | 1.56 | 1194 | 495.3 | 2.41 | 6769 | 2355 | 2.87 |
| `image/internal/imageutil.DrawYCbCr420` | 65536 | 75837 | 48588 | 1.56 | 75597 | 30183 | 2.50 | 567225 | 145306 | 3.90 |


### Where a row of step 41.4 is not 1.5 times as fast

- The rows below where a version starts (8 bytes for all of them; 64 bytes for `OpaqueRow4`, `OpaqueRow8`, `GrayRow` and `DrawYCbCr`) run the same loop on both sides: 0.9 to 1.1 is noise. They are not a loss. `DrawYCbCr` at 8 and 64 bytes is the one that costs a call more than Go's function (0.66 to 0.91 with gcc, 0.80 to 0.97 with clang, 0.93 to 1.00 natively): a row of fewer than 32 pixels goes through `DrawYCbCr` to `drawYCbCrGeneric`. Making `DrawYCbCr` a function of three lines, which calls `drawYCbCrRows` for the long rows, took the native cost of that call from 0.74 to 0.93 and left gcc where it was, 7 ns for a call with 11 words of arguments.
- `DrawYCbCr` through gcc: 444 is 1.37 to 1.44 and 420 is 1.56 (clang 2.0 to 2.5, native 2.9 to 5.0). The cause was not looked for. The version stays: it is faster with every backend at every size from 1024 bytes on, and the native backend, which everyday builds use, has the most.
- `FillOverRow` natively: 1.42 and 1.43 at 1024 and 65536 bytes (1.12 at 64; gcc 1.72 to 4.38, clang 3.58 to 5.04). The cause was not looked for.
- `FillByteRow` with clang: 0.81 at 8 and 64 bytes, 0.61 at 1024 and 0.35 at 65536. clang turns Go's loop into a call of `memset` (660 ns for 64 KB, 100 GB/s), which 16 bytes at a time cannot match; gcc is 1.39 to 5.29 and the native backend 6.1 to 14 (Go's loop stays a loop there). The version stays: the native backend and gcc have it faster, and the loss through clang is for the one fill that clang can make into `memset`. A fix would be a call of `memset` for a fill of one byte, which `mem` has no function for (`mem.Zero` is the only one); not made in this step.
- `NRGBASrcRow` at 64 bytes: gcc 1.04, clang 1.47, native 3.3; `CMYKRow` at 64 bytes: gcc 1.24 (clang 1.90, native 2.59); `CopyOverRow` at 64 bytes: gcc 1.53. These rows have 16 pixels, and the loop has few steps before the end of the row.

### Step 41.4: tried and not kept

The first versions of the blends worked on 32 bits (one pixel for each vector of four numbers, the division by 0xff and by 0xffff with `divM` by shifts). They were 0.4 to 1.0 times as fast as Go's loops with gcc and clang, and natively 0.44 to 0.47 for `FillOverRow` (first measure, one run of 150ms, at a load average of 9 to 15). They were replaced by the 16-bit `q16` ones above.

The three functions with an alpha mask need the 32 bits: the products of the mask are of 16 bits that do not divide by 0xff (`ma|ma<<8`, with an alpha that has no 8-bit form), so their version took four pixels for each vector of four numbers for each channel, with the division by 0xffff by shifts. It was slower than Go's loops at every size with every backend but clang at 65536 bytes (0.97): their versions were deleted and Go's `drawGlyphOver`, `drawGrayMaskOver` and `drawRGBAMaskOver` stay as the port has them. ns for one call, one run of 150ms, at a load average of 9 to 15, the same machine:

| function | size | gcc: ported, ns | SIMD, ns | times as fast | clang: ported, ns | SIMD, ns | times as fast | native: ported, ns | SIMD, ns | times as fast |
|---|---|---|---|---|---|---|---|---|---|---|
| `image/draw.GlyphOverRow` | 8 | 21.34 | 38.96 | 0.55 | 18.02 | 23.51 | 0.77 | 68.83 | 75.29 | 0.91 |
| `image/draw.GlyphOverRow` | 64 | 75.00 | 176.6 | 0.42 | 77.25 | 128.8 | 0.60 | 403.9 | 771.1 | 0.52 |
| `image/draw.GlyphOverRow` | 1024 | 1337 | 2152 | 0.62 | 1426 | 1550 | 0.92 | 6958 | 11689 | 0.60 |
| `image/draw.GlyphOverRow` | 65536 | 90154 | 134174 | 0.67 | 93728 | 96647 | 0.97 | 458263 | 747339 | 0.61 |
| `image/draw.RGBAMaskOverRow` | 8 | 31.03 | 49.25 | 0.63 | 21.22 | 25.18 | 0.84 | 61.57 | 77.02 | 0.80 |
| `image/draw.RGBAMaskOverRow` | 64 | 156.1 | 246.9 | 0.63 | 119.4 | 151.8 | 0.79 | 444.2 | 874.7 | 0.51 |
| `image/draw.RGBAMaskOverRow` | 1024 | 2286 | 3123 | 0.73 | 1813 | 1922 | 0.94 | 7113 | 13146 | 0.54 |
| `image/draw.RGBAMaskOverRow` | 65536 | 147475 | 199833 | 0.74 | 118016 | 122876 | 0.96 | 491861 | 840613 | 0.59 |
| `image/draw.GrayMaskOverRow` | 8 | 23.11 | 40.78 | 0.57 | 16.96 | 19.78 | 0.86 | 55.64 | 67.94 | 0.82 |
| `image/draw.GrayMaskOverRow` | 64 | 96.20 | 245.5 | 0.39 | 69.37 | 122.3 | 0.57 | 400.6 | 921.1 | 0.43 |
| `image/draw.GrayMaskOverRow` | 1024 | 1336 | 3059 | 0.44 | 993.4 | 1495 | 0.66 | 6357 | 13940 | 0.46 |
| `image/draw.GrayMaskOverRow` | 65536 | 84415 | 188458 | 0.45 | 61689 | 93892 | 0.66 | 439373 | 889208 | 0.49 |

The rows are those of benchmarks that are not in the tree any more; the table keeps them for the record, and `docs/simd_test.go` asks for no row of them.

No version with 256 bits (AVX2) was written for these packages: the blends are bound by the shuffles and the arithmetic of 16 bits, and a row of an image is seldom long; it is a question for a later step (QUESTIONS 410).

### Step 41.4: without a version

`drawPaletted` (the search of the nearest color of a palette for each pixel; QUESTIONS 411), `drawRGBA64ImageMaskOver` and `drawRGBA` (every pixel is read through the interface of the source), `Paletted.Opaque` (a scatter of bytes into a table of flags), `Palette.Index` and `Palette.Convert` (each color of the palette behind an interface), the `New` functions (the pixels are `mem.Zero`) and everything of `image/color` and `image/color/palette`.

## `image/png` (step 41.5)

Go has no assembly for this package. The loops over the bytes of a row have versions with vectors, written with the port in `filters.vare` and `rows.vare`; each keeps Go's loop as a `...Generic` function (`filterPaethGeneric` is in `paeth.vare`, Go's file), and `simd_test.vare` compares the two on every length and every size of a pixel. The versions that use `Lookup` carry `//vare:cpu ssse3` and are chosen by `hasSSSE3` (`cpu.Has(cpu.SSSE3)`); without it they take Go's loop.

- `filterUp`: 16 bytes at a time, four vectors in each turn, from 32 bytes of a row.
- `filterSub`: a prefix sum over the pixels of the row. A vector holds 16/`bytesPerPixel` pixels and adds itself shifted by 1, 2, 4 and 8 pixels (`Lookup` with the table `subIndex`, made once), then the last pixel of the vector before it. The load of the next vector is made before the store of this one, so the chain that the sum cannot avoid is only the last pixel. The first version built the table for every call and was 0.04 to 0.3 times as fast.
- `filterPaeth`, for pixels of 3, 4, 6 and 8 bytes: the bytes of a pixel are the lanes of a vector of 16 bits, one pixel at a time with the pixel before it kept in a register, and the predictor `a`, `b` or `c` is chosen with masks. A first version loaded and stored each pixel with `LoadPart` and `StorePart` and was slower than Go's loop; the vector loads are of 16 bytes and the stores of the 3 to 8 bytes of the pixel, byte by byte.
- `rowTC8`, `rowGA8`, `rowTC16`, `rowGA16` (the decoder): the bytes of the pixels of a row shuffled with `Lookup` and joined to the 0xff of the alpha that the format does not have, 4 or 2 pixels at a time (`expand`); from 8 pixels. `rowGray16` and `rowTCA16`: the bytes of the file are the bytes that `SetGray16` and `SetNRGBA64` store, so the version is `copy`, where Go's loops call `Set` for each pixel (the rows 30 to 700 times as fast are that: a copy against a call for each pixel).
- `rgbaToRGB` (the encoder, `cbTC8`): the three bytes of each pixel of an `*image.RGBA` or `*image.NRGBA`, 4 pixels at a time with `Lookup` (`shrink`); from 32 bytes.

Not kept, with the numbers under "Step 41.5: tried and not kept": `filterAverage` (a recurrence on the pixel before, 0.98 to 1.04 times as fast), the five filtered rows of the encoder's `filter` (0.36 to 0.91), and `rgbaToNRGBA` with floats of 32 bits (0.69 to 1.14 with gcc and natively, 1.7 with clang).

ns for one call, the least of 3 runs of 300ms, run by `scripts/bench-simd.sh -benchtime 300ms -count 3 std/image/png` on an AMD Ryzen 9 6900HX (the load average was 4.1 at the start and 13.8 at the end, other steps were running; the run took 632 s and its peak was 373 MB). A size is the bytes of a row (`FilterSub3`, `FilterAverage3` and `FilterPaeth3`: pixels of 3 bytes, `FilterSub1`: of 1 byte; the others of 4; `RowTC8` and the other rows of the decoder: the bytes that the image stores).

| function | size | gcc: ported, ns | SIMD, ns | times as fast | clang: ported, ns | SIMD, ns | times as fast | native: ported, ns | SIMD, ns | times as fast |
|---|---|---|---|---|---|---|---|---|---|---|
| `image/png.FilterUp` | 8 | 15.53 | 16.03 | 0.97 | 7.978 | 12.12 | 0.66 | 38.04 | 57.21 | 0.66 |
| `image/png.FilterUp` | 64 | 30.51 | 16.53 | 1.85 | 15.87 | 9.428 | 1.68 | 181.6 | 54.69 | 3.32 |
| `image/png.FilterUp` | 1024 | 362.7 | 68.05 | 5.33 | 33.91 | 52.53 | 0.65 | 3622 | 631.1 | 5.74 |
| `image/png.FilterUp` | 65536 | 22685 | 3815 | 5.95 | 1809 | 2855 | 0.63 | 236896 | 38705 | 6.12 |
| `image/png.FilterSub` | 8 | 14.50 | 17.77 | 0.82 | 3.107 | 4.035 | 0.77 | 25.41 | 31.61 | 0.80 |
| `image/png.FilterSub` | 64 | 42.42 | 44.07 | 0.96 | 6.802 | 24.19 | 0.28 | 192.6 | 133.9 | 1.44 |
| `image/png.FilterSub` | 1024 | 648.6 | 130.8 | 4.96 | 86.36 | 120.8 | 0.71 | 4219 | 752.7 | 5.61 |
| `image/png.FilterSub` | 65536 | 41370 | 6970 | 5.94 | 5052 | 6325 | 0.80 | 273466 | 41998 | 6.51 |
| `image/png.FilterSub3` | 8 | 18.92 | 21.50 | 0.88 | 4.586 | 5.712 | 0.80 | 29.53 | 36.25 | 0.81 |
| `image/png.FilterSub3` | 64 | 46.82 | 33.96 | 1.38 | 26.33 | 27.15 | 0.97 | 196.6 | 146.2 | 1.34 |
| `image/png.FilterSub3` | 1024 | 708.9 | 154.7 | 4.58 | 668.5 | 127.6 | 5.24 | 4225 | 925.2 | 4.57 |
| `image/png.FilterSub3` | 65536 | 41403 | 8182 | 5.06 | 44074 | 6815 | 6.47 | 274717 | 52678 | 5.22 |
| `image/png.FilterSub1` | 8 | 28.13 | 30.77 | 0.91 | 5.697 | 7.314 | 0.78 | 38.17 | 44.75 | 0.85 |
| `image/png.FilterSub1` | 64 | 115.4 | 55.25 | 2.09 | 19.24 | 44.06 | 0.44 | 214.2 | 144.4 | 1.48 |
| `image/png.FilterSub1` | 1024 | 2345 | 169.9 | 13.80 | 322.7 | 141.3 | 2.28 | 4272 | 922.4 | 4.63 |
| `image/png.FilterSub1` | 65536 | 139437 | 8561 | 16.29 | 20537 | 6970 | 2.95 | 277201 | 52902 | 5.24 |
| `image/png.FilterAverage` | 8 | 18.94 | 19.37 | 0.98 | 16.76 | 17.07 | 0.98 | 44.19 | 47.83 | 0.92 |
| `image/png.FilterAverage` | 64 | 61.65 | 59.35 | 1.04 | 59.43 | 59.66 | 1.00 | 254.4 | 259.2 | 0.98 |
| `image/png.FilterAverage` | 1024 | 928.8 | 895.6 | 1.04 | 998.4 | 998.5 | 1.00 | 5359 | 5331 | 1.01 |
| `image/png.FilterAverage` | 65536 | 58114 | 58077 | 1.00 | 62564 | 62594 | 1.00 | 348313 | 345826 | 1.01 |
| `image/png.FilterAverage3` | 8 | 20.62 | 20.69 | 1.00 | 18.01 | 18.38 | 0.98 | 45.96 | 49.49 | 0.93 |
| `image/png.FilterAverage3` | 64 | 67.53 | 66.97 | 1.01 | 62.02 | 61.86 | 1.00 | 264.6 | 267.3 | 0.99 |
| `image/png.FilterAverage3` | 1024 | 1109 | 1118 | 0.99 | 1121 | 1115 | 1.01 | 5349 | 5401 | 0.99 |
| `image/png.FilterAverage3` | 65536 | 63582 | 63844 | 1.00 | 70565 | 70532 | 1.00 | 345961 | 348876 | 0.99 |
| `image/png.FilterPaeth` | 8 | 28.12 | 31.21 | 0.90 | 20.46 | 26.75 | 0.76 | 209.6 | 215.6 | 0.97 |
| `image/png.FilterPaeth` | 64 | 279.3 | 126.6 | 2.21 | 193.1 | 105.4 | 1.83 | 1531 | 724.6 | 2.11 |
| `image/png.FilterPaeth` | 1024 | 6117 | 1462 | 4.18 | 4161 | 1449 | 2.87 | 32492 | 9325 | 3.48 |
| `image/png.FilterPaeth` | 65536 | 406549 | 90854 | 4.47 | 274667 | 91187 | 3.01 | 2129159 | 586959 | 3.63 |
| `image/png.FilterPaeth3` | 8 | 38.66 | 38.92 | 0.99 | 22.66 | 27.63 | 0.82 | 223.3 | 229.3 | 0.97 |
| `image/png.FilterPaeth3` | 64 | 285.8 | 152.0 | 1.88 | 188.0 | 119.6 | 1.57 | 1528 | 852.9 | 1.79 |
| `image/png.FilterPaeth3` | 1024 | 6090 | 1729 | 3.52 | 4288 | 1719 | 2.49 | 32411 | 11258 | 2.88 |
| `image/png.FilterPaeth3` | 65536 | 398234 | 107995 | 3.69 | 276404 | 107746 | 2.57 | 2119704 | 708871 | 2.99 |
| `image/png.RowTC8` | 8 | 16.11 | 20.17 | 0.80 | 9.485 | 12.01 | 0.79 | 30.85 | 37.67 | 0.82 |
| `image/png.RowTC8` | 64 | 35.20 | 31.63 | 1.11 | 30.85 | 24.93 | 1.24 | 184.3 | 94.05 | 1.96 |
| `image/png.RowTC8` | 1024 | 411.0 | 124.1 | 3.31 | 409.0 | 112.4 | 3.64 | 2820 | 566.9 | 4.97 |
| `image/png.RowTC8` | 65536 | 25220 | 6346 | 3.97 | 25212 | 5086 | 4.96 | 188117 | 32398 | 5.81 |
| `image/png.RowGA8` | 8 | 24.01 | 24.95 | 0.96 | 8.004 | 13.48 | 0.59 | 114.9 | 115.8 | 0.99 |
| `image/png.RowGA8` | 64 | 74.25 | 43.59 | 1.70 | 33.85 | 32.09 | 1.05 | 684.6 | 245.3 | 2.79 |
| `image/png.RowGA8` | 1024 | 950.2 | 143.4 | 6.63 | 482.6 | 118.2 | 4.08 | 10567 | 713.0 | 14.82 |
| `image/png.RowGA8` | 65536 | 60070 | 6359 | 9.45 | 30243 | 5089 | 5.94 | 687344 | 31701 | 21.68 |
| `image/png.RowTC16` | 8 | 21.32 | 23.28 | 0.92 | 12.79 | 16.07 | 0.80 | 81.95 | 87.68 | 0.93 |
| `image/png.RowTC16` | 64 | 75.20 | 44.10 | 1.71 | 51.93 | 33.05 | 1.57 | 486.8 | 198.6 | 2.45 |
| `image/png.RowTC16` | 1024 | 1078 | 140.2 | 7.69 | 724.9 | 121.8 | 5.95 | 7322 | 674.1 | 10.86 |
| `image/png.RowTC16` | 65536 | 68221 | 6360 | 10.73 | 45746 | 5092 | 8.98 | 464930 | 32136 | 14.47 |
| `image/png.RowGA16` | 8 | 21.51 | 23.25 | 0.93 | 12.35 | 15.33 | 0.81 | 77.76 | 86.19 | 0.90 |
| `image/png.RowGA16` | 64 | 72.26 | 43.24 | 1.67 | 50.34 | 32.26 | 1.56 | 449.9 | 186.0 | 2.42 |
| `image/png.RowGA16` | 1024 | 1039 | 139.7 | 7.44 | 703.1 | 120.6 | 5.83 | 6749 | 659.4 | 10.24 |
| `image/png.RowGA16` | 65536 | 65663 | 6360 | 10.32 | 44650 | 5091 | 8.77 | 433493 | 32051 | 13.53 |
| `image/png.RowTCA16` | 8 | 21.43 | 19.48 | 1.10 | 13.89 | 7.523 | 1.85 | 83.70 | 44.73 | 1.87 |
| `image/png.RowTCA16` | 64 | 72.46 | 19.39 | 3.74 | 59.60 | 7.094 | 8.40 | 501.9 | 46.51 | 10.79 |
| `image/png.RowTCA16` | 1024 | 1039 | 35.47 | 29.29 | 844.2 | 18.22 | 46.33 | 7634 | 65.81 | 116.00 |
| `image/png.RowTCA16` | 65536 | 65687 | 1324 | 49.61 | 53261 | 1309 | 40.69 | 494686 | 1367 | 361.88 |
| `image/png.RowGray16` | 8 | 33.83 | 19.70 | 1.72 | 9.436 | 6.471 | 1.46 | 145.6 | 45.23 | 3.22 |
| `image/png.RowGray16` | 64 | 147.4 | 19.23 | 7.67 | 52.85 | 5.760 | 9.18 | 993.6 | 45.65 | 21.77 |
| `image/png.RowGray16` | 1024 | 2102 | 35.41 | 59.36 | 801.8 | 18.09 | 44.32 | 15428 | 65.66 | 234.97 |
| `image/png.RowGray16` | 65536 | 133576 | 1324 | 100.89 | 51169 | 1310 | 39.06 | 988395 | 1365 | 724.10 |
| `image/png.RgbaToRGB` | 8 | 19.40 | 33.96 | 0.57 | 14.14 | 24.78 | 0.57 | 29.32 | 38.08 | 0.77 |
| `image/png.RgbaToRGB` | 64 | 42.73 | 43.94 | 0.97 | 40.46 | 36.46 | 1.11 | 213.7 | 105.4 | 2.03 |
| `image/png.RgbaToRGB` | 1024 | 490.4 | 129.8 | 3.78 | 489.5 | 116.1 | 4.22 | 3320 | 697.2 | 4.76 |
| `image/png.RgbaToRGB` | 65536 | 30277 | 5939 | 5.10 | 30273 | 5125 | 5.91 | 215741 | 39917 | 5.40 |

### Where a row of step 41.5 is not 1.5 times as fast

- `FilterAverage` and `FilterAverage3` (1.00 to 1.04 everywhere): there is **no version** of `filterAverage`; the benchmark pair is kept to show that both sides are Go's loop (the numbers of the version that was tried are below).
- `FilterUp` with clang: 0.65 at 1024 and 0.63 at 65536 bytes, 1.68 at 64. clang runs Go's loop at about 30 GB/s (34 ns for 1024 bytes), faster than 16 bytes at a time through the interface of the vectors; the cause was not looked for. gcc is 1.85 to 5.95 and the native backend, which everyday builds use, 3.3 to 6.1. The version stays for the same reason as `FillByteRow` of step 41.4: the backends that do not vectorize are the ones that need it.
- `FilterSub` with clang: 0.28 at 64, 0.71 and 0.80 from 1024 (gcc 0.96 at 64, 4.96 and 5.94 from 1024; native 1.44, 5.61, 6.51); `FilterSub1` with clang 0.44 at 64 (2.28 and 2.95 from 1024). clang's loop for these sizes is much faster than gcc's (86 ns for 1024 bytes against 649; the cause was not looked for). `FilterSub3` is 1.34 to 1.38 at 64 bytes (gcc and native), 0.97 with clang, and 4.6 to 6.5 from 1024.
- `FilterPaeth3` at 64 bytes: 1.88 with gcc, 1.57 with clang, 1.79 natively; `FilterPaeth` 2.21, 1.83, 2.11. They pass the limit; from 1024 bytes they are 2.5 to 4.5 times as fast.
- `RowTC8` at 64 bytes: 1.11 with gcc, 1.24 with clang (1.96 natively; 3.3 to 5.8 from 1024); `RowGA8` with clang 1.05 at 64 bytes (gcc 1.70, native 2.79; 4.1 to 21.7 from 1024); `RgbaToRGB` 0.97 with gcc and 1.11 with clang at 64 bytes (natively 2.03; 3.8 to 5.9 from 1024). The version is used from 32 bytes (`RgbaToRGB`) or 8 pixels, and at 64 bytes a row is two or three turns of its loop and the call, the prologue and the table cost about what the C compilers' own loops cost.
- The rows of 8 bytes: the same loop on both sides, with the test of the length and a call more (0.57 to 1.10; `RgbaToRGB` is the lowest, 0.57 with gcc and clang, 0.77 natively, 10 to 15 ns more than Go's loop).
- `RowTCA16`, `RowGray16`: 1.1 to 725 times as fast; the version is `copy`, and the ported loop calls `Set` for each pixel, so the ratio says what that call costs, not what vectors give.

### Step 41.5: tried and not kept

The three that follow were written, measured and deleted, and the benchmarks that measured them are not in the tree. The numbers are of a first run (100ms, count 1, load 4 to 6): a row of a gradient with noise, size in bytes of a row.

- `filterAverage`: the bytes of a pixel in the lanes of a vector of 16 bits, with the pixel before it in a register (as `filterPaeth`). It was 0.8 to 1.06 times as fast as Go's loop with gcc, clang and natively at every size: the division by two of the sum of the pixel before and the one above is cheap, and the chain from one pixel to the next is the same as Go's, so the vectors did not shorten it.
- The encoder's `filter` (the sums of the five filtered rows, made whole by the versions of the filters and then summed, in place of Go's loop that stops a row as soon as its sum is not less than the best so far): 0.36 to 0.91 times as fast.
- `rgbaToNRGBA` (the division of a color by its alpha, `c*0xffff/a`, then `>>8`) with floats of 32 bits: exact for every one of the 65536 pairs of a byte and an alpha (checked against Go's integer division), but 0.69 to 1.14 times as fast with gcc and natively and 1.27 to 1.74 with clang from 64 bytes: below the limit.

| function | size | gcc: ported, ns | SIMD, ns | times as fast | clang: ported, ns | SIMD, ns | times as fast | native: ported, ns | SIMD, ns | times as fast |
|---|---|---|---|---|---|---|---|---|---|---|
| `image/png.Filter` | 8 | 40.62 | 47.93 | 0.85 | 51.18 | 54.87 | 0.93 | 357.7 | 364.2 | 0.98 |
| `image/png.Filter` | 64 | 87.69 | 232.1 | 0.38 | 84.41 | 232.7 | 0.36 | 691.9 | 1418 | 0.49 |
| `image/png.Filter` | 1024 | 1277 | 2442 | 0.52 | 945.7 | 2523 | 0.37 | 8260 | 9820 | 0.84 |
| `image/png.Filter` | 65536 | 80729 | 151080 | 0.53 | 58648 | 156367 | 0.38 | 518754 | 568884 | 0.91 |
| `image/png.Filter3` | 1024 | 1275 | 2038 | 0.63 | 947.6 | 2130 | 0.44 | 8216 | 9878 | 0.83 |
| `image/png.Filter3` | 65536 | 80646 | 123873 | 0.65 | 60230 | 129164 | 0.47 | 510244 | 569708 | 0.90 |
| `image/png.Filter1` | 1024 | 1272 | 2487 | 0.51 | 953.8 | 2609 | 0.37 | 8194 | 9893 | 0.83 |
| `image/png.Filter1` | 65536 | 80704 | 151176 | 0.53 | 60043 | 157820 | 0.38 | 519106 | 570172 | 0.91 |
| `image/png.RgbaToNRGBA` | 8 | 31.78 | 46.35 | 0.69 | 26.63 | 36.37 | 0.73 | 56.57 | 63.15 | 0.90 |
| `image/png.RgbaToNRGBA` | 64 | 108.9 | 126.1 | 0.86 | 104.0 | 81.66 | 1.27 | 363.0 | 391.3 | 0.93 |
| `image/png.RgbaToNRGBA` | 1024 | 1426 | 1397 | 1.02 | 1422 | 839.9 | 1.69 | 6293 | 5749 | 1.09 |
| `image/png.RgbaToNRGBA` | 65536 | 91720 | 87017 | 1.05 | 90007 | 51661 | 1.74 | 417221 | 365373 | 1.14 |

The rows are those of benchmarks that are not in the tree any more; the table keeps them for the record, and `docs/simd_test.go` asks for no row of them.

No version with 256 bits (AVX2) was written for this package: the filters are bound by the chain from one pixel to the next and the rows by shuffles of 16 bytes, and a row of a PNG is seldom long (QUESTIONS 417).

### Step 41.5: without a version

The bits of a pixel of 1, 2 and 4 bits (`cbG1`, `cbG2`, `cbG4`, `cbP1`, `cbP2`, `cbP4`, and the expanding in the decoder: a loop with a store for each pixel; a table of 256 entries of 8 pixels would be the version, not written and not measured), the conversions with a transparent color (`useTransparent`), the generic paths of the encoder (`m.At(x, y)`: a call through an interface for each pixel), `paeth`, `abs` and `abs8` (one number). The checksums are those of `hash/crc32` and `hash/adler32`, which have their versions.

## `image/gif` (step 41.5)

Go has no assembly for this package. One loop over the bytes of the pixels has a version with vectors, written with the port: `pixelsBelow` (`reader_simd.vare`), the check at the end of `readImageDescriptor` that every color index of a frame is inside its palette. It takes the maximum of the bytes of the frame 16 at a time (four vectors before each step, the last 16 bytes read again where they overlap, which a maximum allows) and compares that one number with the length of the palette; it is used from 32 pixels on and for a palette of 1 to 255 colors (a palette of 256 has no index outside it, and Go does not check). Go's loop is `pixelsBelowGeneric`, which `simd_test.vare` compares it with at every length 0 to 257 at 64 offsets and with every limit and every value of a pixel (`TestPixelsBelowAgainstGeneric`, `TestPixelsBelowEveryByte`). Go's loop stops at the first pixel that is outside; this one reads the whole frame (a frame that is wrong is an error, and rare).

ns for one call, the least of 3 runs of 300ms, run by `scripts/bench-simd.sh -benchtime 300ms -count 3 std/image/gif` on an AMD Ryzen 9 6900HX (the load average was 2.76 at the start and 3.37 at the end; the run took 143 s and its peak was 357 MB). The first version, with the loop inside the function that has the vectors, was 0.62 times as fast as Go's loop natively at 8 pixels (0.77 with clang); the vector body is a function of its own (`maxBelow`) now, so that a short frame does not pay for its frame (0.74 to 0.98 at 8 pixels, which is the test of the length and a call more than Go's function, the same loop).

| function | size | gcc: ported, ns | SIMD, ns | times as fast | clang: ported, ns | SIMD, ns | times as fast | native: ported, ns | SIMD, ns | times as fast |
|---|---|---|---|---|---|---|---|---|---|---|
| `image/gif.PixelsBelow` | 8 | 12.95 | 13.15 | 0.98 | 5.705 | 7.688 | 0.74 | 20.95 | 24.63 | 0.85 |
| `image/gif.PixelsBelow` | 64 | 36.80 | 20.64 | 1.78 | 33.69 | 7.141 | 4.72 | 113.4 | 79.70 | 1.42 |
| `image/gif.PixelsBelow` | 1024 | 335.1 | 41.78 | 8.02 | 498.0 | 29.79 | 16.72 | 1599 | 337.3 | 4.74 |
| `image/gif.PixelsBelow` | 65536 | 20177 | 1601 | 12.60 | 30251 | 1383 | 21.87 | 101537 | 17605 | 5.77 |

### Where a row of step 41.5 is not 1.5 times as fast

- 8 pixels (0.74 to 0.98): below where the vectors start (32), the loop of Go is written out in `pixelsBelow`, which costs the test of the length and a call more than Go's function in the benchmark. Real frames have thousands of pixels.
- 64 pixels natively: 1.42 (gcc 1.78, clang 4.72). The row is two vectors and the loop has few steps; the version is 4.7 to 21.9 times as fast at 1024 pixels and more, with every backend.

## `image/jpeg` (step 41.5)

Go has no assembly for this package. The loops over the numbers of a block and over the bytes of a row have versions with vectors, written with the port; each keeps Go's body as a `...Generic` function (a dispatcher with Go's name calls the version when `simd.Enabled()`), and `simd_test.vare` compares every version with its loop bit for bit.

- `idct`, `fdct` (`dct_simd.vare`): the two passes of the 8x8 DCTs of Go 1.27 (Loeffler, in fixed point) with vectors of four 32-bit numbers: each pass takes four columns (rows) of a half of the block at once, the butterflies are the same sums and products with the same constants and the same rounding as Go's (`ks*(x0+x1)` with `kcos*(x0+x1) + (ksin-kcos)*x1` and `kcos*(x0+x1) - (kcos+ksin)*x0`, for the rotation of Go's `dctBox`), and the 4x4 transposes between the passes are done in registers (`Permute` and a `Select` by a lane mask). 20000 blocks each, with the extremes and 16-bit values, are bit for bit (`TestIDCTAgainstGeneric`, `TestFDCTAgainstGeneric`). A version with vectors of eight numbers (`I32x8`) was slower than Go's loop with gcc (a 256-bit vector goes through memory, and gcc lowers it badly without AVX) and was rewritten with four. ns for ten blocks.
- `dequantize`, `storeBlock` (`scan_simd.vare`): the multiplication of the 64 coefficients by the quantization table (kept also in natural order, `quantNat`, which `processDQT` fills beside Go's table in zig-zag order: sixteen products of four) and the level shift with the cut to 0 and 255 of `reconstructBlock` (a row of eight samples as two vectors of four, `Max`, `Min`, `Narrow` twice, one store of 8 bytes).
- `grayToY`, `rgbaToYCbCr`, `yCbCrToYCbCr`, `scale`, `quantize` (`writer_simd.vare`): the conversions of the encoder for a block that is whole in the image (an edge block repeats the last row and column and takes Go's loop), `rgbaToYCbCr` with `color.RGBToYCbCr`'s sums and products on four pixels at once and the cut of Cb and Cr that its branches make as `Max` and `Min` (every value of every channel was checked, `TestRGBAToYCbCrAllColors`), `yCbCrToYCbCr` for the ratios 444 and 440 (and 422 and 420 from an even column of a rectangle that does not start below 0, where a byte of chroma is made two with `Permute`), `scale` with the sums of two rows and of the two columns of a pair, and `quantize`, the 64 divisions of `writeBlock` by `8*quant` made before the Huffman loop and no more one at a time: the quotient of two numbers below 2^24 with floats of 32 bits (`(|a| + d/2) / d` cut) is exact, because the quotient of floats is the nearest one and a quotient that is not a whole number is farther from the next whole number than the rounding goes (the coefficients here are below 2^17 and the divisors 8 to 2040; every divisor was checked at and next to every place where the rounding changes, `TestScaleAndQuantizeAgainstGeneric`).
- `rgbRow`, `cmykRow`, `blackRow` (`reader_simd.vare`): the rows of `convertToRGB` (a ratio of 1), of `applyBlack` for four planes of one size and for YCbCrK (the fourth byte of each pixel); 16 pixels at a time, the bytes of four vectors widened to 32 bits and put together with shifts (`pack16`), from 16 pixels. `blackRow` reads the 16 bytes of four pixels of `dst`, replaces the fourth byte of each with a quarter of the widened complements (`<<24` of a `U32x4`) and writes them back; the four steps are written one after the other, with no array of vectors and no loop over it (see "Step 41.5: tried and not kept").
- Not written: the Huffman decoding and the Huffman writing (each code depends on the bits that the one before it took), `toYCbCr` for another type of image (a call through an interface for each pixel), the ratios 411 and 410 in `yCbCrToYCbCr`, and a ratio of 2 or more in `convertToRGB` and of planes that are subsampled in `applyBlack` (Go's loops).

ns for one call (`FDCT` and `IDCT`: ten blocks, Go's benchmarks `BenchmarkFDCT` and `BenchmarkIDCT` against `BenchmarkFDCTGeneric`, `BenchmarkIDCTGeneric`), the least of 3 runs of 300ms, run by `scripts/bench-simd.sh -benchtime 300ms -count 3 std/image/jpeg` on an AMD Ryzen 9 6900HX (the load average was 3.23 at the start and 5.76 at the end, other steps were running; the run took 275 s and its peak was 349 MB; the rows of `BlackRow` are of a second run of the same command after the review of M41, at a load average of 6.37 at the start and 11.40 at the end: 298 s, peak 356 MB). A function of a block has the case `block` (`YCbCrToYCbCr`: the ratio), a row has the number of pixels of 4 bytes: 8 is below where the versions start (16 pixels) and runs Go's loop after a test.

| function | size | gcc: ported, ns | SIMD, ns | times as fast | clang: ported, ns | SIMD, ns | times as fast | native: ported, ns | SIMD, ns | times as fast |
|---|---|---|---|---|---|---|---|---|---|---|
| `image/jpeg.FDCT` |  | 933.0 | 728.7 | 1.28 | 864.1 | 669.9 | 1.29 | 22040 | 5465 | 4.03 |
| `image/jpeg.IDCT` |  | 948.3 | 752.5 | 1.26 | 845.1 | 708.2 | 1.19 | 21942 | 5251 | 4.18 |
| `image/jpeg.Dequantize` | block | 40.85 | 13.77 | 2.97 | 32.53 | 12.74 | 2.55 | 201.9 | 120.9 | 1.67 |
| `image/jpeg.StoreBlock` | block | 47.66 | 23.86 | 2.00 | 43.56 | 5.160 | 8.44 | 322.9 | 152.6 | 2.12 |
| `image/jpeg.GrayToY` | block | 58.14 | 16.45 | 3.53 | 47.33 | 16.21 | 2.92 | 575.5 | 230.1 | 2.50 |
| `image/jpeg.RGBAToYCbCr` | block | 403.6 | 142.6 | 2.83 | 275.7 | 66.28 | 4.16 | 2388 | 556.7 | 4.29 |
| `image/jpeg.YCbCrToYCbCr` | 444 | 241.8 | 50.37 | 4.80 | 219.6 | 57.68 | 3.81 | 1387 | 667.3 | 2.08 |
| `image/jpeg.YCbCrToYCbCr` | 420 | 264.2 | 77.60 | 3.40 | 295.6 | 53.81 | 5.49 | 1364 | 739.1 | 1.85 |
| `image/jpeg.Scale` | block | 64.31 | 23.44 | 2.74 | 41.43 | 13.56 | 3.06 | 526.8 | 309.2 | 1.70 |
| `image/jpeg.Quantize` | block | 120.0 | 65.72 | 1.83 | 118.2 | 48.93 | 2.42 | 506.2 | 282.7 | 1.79 |
| `image/jpeg.RGBRow` | 8 | 17.99 | 18.11 | 0.99 | 17.49 | 19.55 | 0.89 | 91.83 | 95.85 | 0.96 |
| `image/jpeg.RGBRow` | 64 | 94.73 | 82.23 | 1.15 | 87.96 | 33.91 | 2.59 | 654.5 | 177.0 | 3.70 |
| `image/jpeg.RGBRow` | 1024 | 1275 | 838.9 | 1.52 | 1273 | 317.3 | 4.01 | 10226 | 2248 | 4.55 |
| `image/jpeg.RGBRow` | 65536 | 80845 | 53467 | 1.51 | 81266 | 19288 | 4.21 | 658746 | 143492 | 4.59 |
| `image/jpeg.CMYKRow` | 8 | 21.38 | 22.14 | 0.97 | 21.40 | 24.03 | 0.89 | 97.73 | 102.9 | 0.95 |
| `image/jpeg.CMYKRow` | 64 | 112.5 | 86.58 | 1.30 | 121.6 | 42.37 | 2.87 | 696.1 | 192.9 | 3.61 |
| `image/jpeg.CMYKRow` | 1024 | 1588 | 845.7 | 1.88 | 1746 | 398.7 | 4.38 | 10963 | 2433 | 4.51 |
| `image/jpeg.CMYKRow` | 65536 | 101195 | 53425 | 1.89 | 111285 | 24379 | 4.56 | 708020 | 154522 | 4.58 |
| `image/jpeg.BlackRow` | 8 | 10.70 | 11.68 | 0.92 | 8.011 | 9.186 | 0.87 | 52.46 | 54.64 | 0.96 |
| `image/jpeg.BlackRow` | 64 | 54.89 | 29.13 | 1.88 | 44.80 | 18.16 | 2.47 | 313.3 | 216.8 | 1.45 |
| `image/jpeg.BlackRow` | 1024 | 657.9 | 194.6 | 3.38 | 649.5 | 177.2 | 3.67 | 4687 | 2787 | 1.68 |
| `image/jpeg.BlackRow` | 65536 | 41687 | 11631 | 3.58 | 40815 | 10439 | 3.91 | 302129 | 171328 | 1.76 |

### Where a row of step 41.5 is not 1.5 times as fast

- `FDCT` and `IDCT` through gcc and clang: 1.28 and 1.26 (gcc), 1.29 and 1.19 (clang); natively 4.03 and 4.18. The C compilers schedule Go's loops over the eight columns of a pass well, and the vectors cost the products by constants and the transposes in registers; the native backend does not, and has the most (everyday builds). The versions stay: they are faster with every backend. The cause was not looked for further.
- `RGBRow` through gcc: 1.15 at 64 pixels, 1.52 and 1.51 from 1024; `CMYKRow` 1.30 at 64, 1.88 from 1024 (clang 2.6 to 4.6 from 64, native 3.6 to 4.6 for the first two): gcc makes Go's loops over the bytes of the planes into code that is already close to what a version with vectors does.
- `BlackRow` (the review of M41, finding 5): the first version was 0.73, 0.74 and 0.68 times as fast as Go's loop natively at 64, 1024 and 65536 pixels (gcc 1.4 to 2.2, clang 2.6 to 3.3), which the rule of §17.4 does not allow. The cause was the loop `for j, w := range [4]simd.U32x4{...}` that wrote the four quarters: natively it builds the array of four vectors in the frame and reads each one back. The four steps written one after the other are 1.45, 1.68 and 1.76 natively and 1.88 to 3.58 with gcc and 2.47 to 3.91 with clang; the rows above are of the second run (below), the other rows of the table are of the first. Every size from 64 pixels is above 1.0 with all three backends, so the version stays.
- The rows of 8 pixels are the same loop on both sides (0.84 to 1.0 is the noise, and the cost of a test of the length).

### Step 41.5: tried and not kept

- `pack16` with `Lookup` (a table of indexes for each channel and quarter, `Lookup` for each, then `|`) in place of the widening: `RGBRow` and `CMYKRow` at 64 pixels 0.115 times as fast with gcc (829 ns against 95.5 for Go's loop), 0.13 with clang, 0.5 natively (1316 against 653), and 0.1 to 0.5 at the larger sizes; deleted, the widening version is in the tree.
- `blackRow` (finding 5 of the review of M41), natively, one run of 300ms at a load average of 10, ns for one call, Go's loop against the version (times as fast), at 64, 1024 and 65536 pixels: with the array of four vectors and `range` over it (the first version, 0.73 to 0.68 in the table, 0.57, 0.53 and 0.54 in this run: 540 against 310, 8143 against 4304, 505260 against 275309); the four steps unrolled but the bytes spread with `Lookup` (`s0` to `s3`, an index of 0x80 gives 0) in place of the widening: 0.61, 0.62 and 0.60 (516 against 317, 7756 against 4810, 485668 against 290919), because `Lookup` is no instruction of the processor without `ssse3`, and the native backend does it as a loop over the 16 bytes; the unrolled widening version is the one in the tree.
- `idct` and `fdct` with `I32x8` (the two halves of a pass at once): slower than Go's loop with gcc; deleted, the version of four numbers is in the tree.

## `net/http/cookiejar` (step 41.7)

Measured on: AMD Ryzen 9 6900HX with Radeon Graphics. Each number is the least of 5 runs of 200ms each. The load average was 11.12 12.82 12.23 at the start and 12.52 13.83 13.22 at the end.

Three versions, each against the ported code (`BenchmarkX` and `BenchmarkXGeneric`, the least of 5 runs of 200ms; the sizes are the bytes of a host name or of a label). `IsASCII` is `isASCII` against Go's `ascii.Is` (the check of `toASCII`, from 64 bytes: `bytealg.IndexNonASCII`), `DigitsAndDots` is the check of `isIP` and `secureMatch` (from 16 bytes, 16 bytes at a time) against its loop, and `Encode` is `encode` (from 64 bytes, `encodeRuns`: the runs of ASCII passed at once) against Go's body, a label that is ASCII but for its last rune. A real host is under 64 bytes, so the rows from 1024 bytes are what a very long name costs.

| function | size | gcc: ported, ns | SIMD, ns | times as fast | clang: ported, ns | SIMD, ns | times as fast | native: ported, ns | SIMD, ns | times as fast |
|---|---|---|---|---|---|---|---|---|---|---|
| `net/http/cookiejar.IsASCII` | 8 | 6.636 | 8.208 | 0.81 | 6.521 | 7.881 | 0.83 | 28.99 | 30.19 | 0.96 |
| `net/http/cookiejar.IsASCII` | 64 | 36.85 | 20.23 | 1.82 | 41.02 | 21.57 | 1.90 | 179.0 | 53.26 | 3.36 |
| `net/http/cookiejar.IsASCII` | 1024 | 442.2 | 53.80 | 8.22 | 679.7 | 64.74 | 10.50 | 2370 | 222.1 | 10.67 |
| `net/http/cookiejar.IsASCII` | 65536 | 26732 | 2602 | 10.27 | 42410 | 2989 | 14.19 | 168011 | 11712 | 14.35 |
| `net/http/cookiejar.DigitsAndDots` | 8 | 6.904 | 7.987 | 0.86 | 9.630 | 10.23 | 0.94 | 57.52 | 56.08 | 1.03 |
| `net/http/cookiejar.DigitsAndDots` | 64 | 66.24 | 11.76 | 5.63 | 63.95 | 9.733 | 6.57 | 379.1 | 61.38 | 6.18 |
| `net/http/cookiejar.DigitsAndDots` | 1024 | 942.3 | 97.49 | 9.67 | 1057 | 113.7 | 9.30 | 5831 | 364.4 | 16.00 |
| `net/http/cookiejar.DigitsAndDots` | 65536 | 53801 | 5690 | 9.46 | 66285 | 5599 | 11.84 | 373153 | 20290 | 18.39 |
| `net/http/cookiejar.Encode` | 8 | 86.41 | 82.33 | 1.05 | 78.02 | 76.93 | 1.01 | 521.3 | 538.5 | 0.97 |
| `net/http/cookiejar.Encode` | 64 | 276.2 | 155.1 | 1.78 | 339.4 | 175.5 | 1.93 | 1490 | 709.5 | 2.10 |
| `net/http/cookiejar.Encode` | 1024 | 3832 | 373.7 | 10.25 | 4652 | 412.5 | 11.28 | 18160 | 1372 | 13.24 |
| `net/http/cookiejar.Encode` | 65536 | 241857 | 11111 | 21.77 | 287928 | 12216 | 23.57 | 1172436 | 87066 | 13.47 |

### Where a row of step 41.7 is not 1.5 times as fast

- The rows of 8 bytes, where no version is called: `IsASCII` 0.81 and 0.83 through gcc and clang, 0.96 natively, `DigitsAndDots` 0.86 and 0.94 through gcc and clang, `Encode` 0.97 to 1.05. The code that runs is Go's loop in both; the difference is the comparison of the length that comes before it (1.3 ns of 6.6 for gcc), measured at a load average of 11 to 13. Both functions were written with the loop in their own body, and the long path as a call, since a call of a function that holds the loop was 1.2 times slower at 8 bytes natively. `Encode` at 64 bytes is 1.78 (gcc), 1.93 (clang) and 2.10 (native); `IsASCII` at 64 bytes 1.82, 1.90 and 3.36.
- Nothing is deleted: every version is at least 1.5 times as fast from 64 bytes with all three backends, and `DigitsAndDots` from 64 bytes is 5.6 to 6.6.

### Step 41.7: without a version

`canonicalHost` (its loops are `ascii.ToLower`'s, which `net/http/internal/ascii` answers for), `hasPort`, `jarKey`, `defaultPath` and `isLocalhost` (single-byte counts and searches that `strings` has versions of), `hasDotSuffix`, `entry.domainMatch` and `entry.pathMatch` (a comparison of the end or the start of two strings), `entry.id`, `Jar.own`, `textBlock.own` and `newCookieList` (copies of a few dozen bytes) and the loops of `Jar.cookies` and `Jar.setCookies` over the entries of one key (a few string comparisons for each entry, then a sort that `slices` has).

## HTTP/2 (step 41.8): `net/http/internal/httpsfv`, `httpcommon` and `http2`, and `internal/hpack`

Measured on: AMD Ryzen 9 6900HX with Radeon Graphics. Each number is the least of 3 runs of 100ms each. The load average was 26.11 28.20 35.20 at the start and 38.61 40.01 37.22 at the end. (`scripts/bench-simd.sh -benchtime 100ms -count 3`; the machine was shared with other sessions, so every number is noisy and the least of three runs is taken.)

Seven versions, each against the ported code (`BenchmarkX` and `BenchmarkXGeneric`, the sizes are bytes). `httpsfv.ConsumeString` is `consumeString` (from 16 bytes after a plain one, `bytescan.QuotedRun`: 16 or 32 bytes at a time) against Go's loop, over a string of that many letters; `IsASCIIPrint` is `isASCIIPrint` of `httpcommon` and of `http2` (from 32 bytes: a comparison with the space and the tilde, 16 bytes at a time); `LowerView` is `lowerView` of `httpcommon` (the check and the lower case of a header name in one pass, from 32 bytes, into the scratch buffer of 64 bytes, so its rows end at 64) against the same function with Go's loops, both with the search in the table of the common names; `ValidWireHeaderFieldName` is `validWireHeaderFieldName` of `http2` (from 8 bytes: a lower-case token, by ranges and a few single bytes), `ASCIIEqualFold` is `asciiEqualFold` of `http2` (two names, 16 bytes at a time) and `AllZero` is `allZero` of `http2` (the check of the padding of a frame).

| function | size | gcc: ported, ns | SIMD, ns | times as fast | clang: ported, ns | SIMD, ns | times as fast | native: ported, ns | SIMD, ns | times as fast |
|---|---|---|---|---|---|---|---|---|---|---|
| `net/http/internal/httpsfv.ConsumeString` | 8 | 33.84 | 47.32 | 0.72 | 22.70 | 29.13 | 0.78 | 193.0 | 198.1 | 0.97 |
| `net/http/internal/httpsfv.ConsumeString` | 64 | 170.3 | 54.52 | 3.12 | 121.5 | 43.63 | 2.78 | 1192 | 251.0 | 4.75 |
| `net/http/internal/httpsfv.ConsumeString` | 1024 | 2531 | 119.9 | 21.11 | 1591 | 110.8 | 14.36 | 17755 | 644.0 | 27.57 |
| `net/http/internal/httpsfv.ConsumeString` | 65536 | 156319 | 4360 | 35.85 | 101813 | 3900 | 26.11 | 1141153 | 25109 | 45.45 |
| `net/http/internal/httpcommon.IsASCIIPrint` | 8 | 13.38 | 15.48 | 0.86 | 10.01 | 19.40 | 0.52 | 66.68 | 72.52 | 0.92 |
| `net/http/internal/httpcommon.IsASCIIPrint` | 16 | 18.25 | 22.96 | 0.79 | 20.42 | 31.64 | 0.65 | 120.0 | 129.1 | 0.93 |
| `net/http/internal/httpcommon.IsASCIIPrint` | 32 | 30.75 | 25.38 | 1.21 | 40.68 | 19.50 | 2.09 | 222.2 | 70.05 | 3.17 |
| `net/http/internal/httpcommon.IsASCIIPrint` | 64 | 61.13 | 28.85 | 2.12 | 68.89 | 21.64 | 3.18 | 408.5 | 94.50 | 4.32 |
| `net/http/internal/httpcommon.IsASCIIPrint` | 1024 | 718.6 | 202.4 | 3.55 | 1071 | 169.1 | 6.33 | 6368 | 644.9 | 9.87 |
| `net/http/internal/httpcommon.IsASCIIPrint` | 65536 | 45970 | 10707 | 4.29 | 68337 | 7095 | 9.63 | 368121 | 37043 | 9.94 |
| `net/http/internal/httpcommon.LowerView` | 8 | 118.3 | 124.4 | 0.95 | 123.1 | 120.8 | 1.02 | 411.8 | 441.5 | 0.93 |
| `net/http/internal/httpcommon.LowerView` | 16 | 151.3 | 158.4 | 0.96 | 156.0 | 139.8 | 1.12 | 687.6 | 621.3 | 1.11 |
| `net/http/internal/httpcommon.LowerView` | 32 | 226.1 | 152.6 | 1.48 | 215.7 | 155.6 | 1.39 | 1017 | 459.5 | 2.21 |
| `net/http/internal/httpcommon.LowerView` | 64 | 378.3 | 225.0 | 1.68 | 298.5 | 217.0 | 1.38 | 1740 | 597.4 | 2.91 |
| `net/http/internal/http2.IsASCIIPrint` | 8 | 12.00 | 14.91 | 0.80 | 15.03 | 16.16 | 0.93 | 65.72 | 75.19 | 0.87 |
| `net/http/internal/http2.IsASCIIPrint` | 64 | 50.29 | 26.21 | 1.92 | 102.2 | 21.22 | 4.82 | 399.5 | 96.88 | 4.12 |
| `net/http/internal/http2.IsASCIIPrint` | 1024 | 609.7 | 158.2 | 3.85 | 1620 | 169.4 | 9.56 | 5935 | 602.2 | 9.86 |
| `net/http/internal/http2.IsASCIIPrint` | 65536 | 42063 | 10310 | 4.08 | 103044 | 6831 | 15.08 | 385779 | 36930 | 10.45 |
| `net/http/internal/http2.ValidWireHeaderFieldName` | 8 | 47.20 | 18.83 | 2.51 | 40.50 | 17.21 | 2.35 | 303.8 | 135.4 | 2.24 |
| `net/http/internal/http2.ValidWireHeaderFieldName` | 64 | 287.0 | 64.44 | 4.45 | 296.6 | 33.33 | 8.90 | 2199 | 199.9 | 11.00 |
| `net/http/internal/http2.ValidWireHeaderFieldName` | 1024 | 4825 | 814.2 | 5.93 | 4685 | 347.0 | 13.50 | 32491 | 2691 | 12.07 |
| `net/http/internal/http2.ValidWireHeaderFieldName` | 65536 | 339210 | 48724 | 6.96 | 305324 | 20336 | 15.01 | 1960589 | 169433 | 11.57 |
| `net/http/internal/http2.ASCIIEqualFold` | 8 | 23.10 | 26.12 | 0.88 | 26.17 | 24.23 | 1.08 | 207.7 | 198.5 | 1.05 |
| `net/http/internal/http2.ASCIIEqualFold` | 64 | 153.0 | 28.11 | 5.44 | 177.6 | 28.08 | 6.32 | 1444 | 149.4 | 9.67 |
| `net/http/internal/http2.ASCIIEqualFold` | 1024 | 1996 | 323.8 | 6.16 | 2486 | 314.6 | 7.90 | 23256 | 1406 | 16.54 |
| `net/http/internal/http2.ASCIIEqualFold` | 65536 | 128800 | 19624 | 6.56 | 156672 | 18539 | 8.45 | 1434948 | 84440 | 16.99 |
| `net/http/internal/http2.AllZero` | 8 | 10.98 | 12.19 | 0.90 | 11.52 | 13.68 | 0.84 | 45.05 | 44.04 | 1.02 |
| `net/http/internal/http2.AllZero` | 64 | 54.81 | 18.19 | 3.01 | 68.02 | 17.89 | 3.80 | 189.2 | 54.66 | 3.46 |
| `net/http/internal/http2.AllZero` | 1024 | 749.6 | 107.4 | 6.98 | 1073 | 174.0 | 6.17 | 2605 | 400.0 | 6.51 |
| `net/http/internal/http2.AllZero` | 65536 | 44272 | 6657 | 6.65 | 62610 | 10019 | 6.25 | 159789 | 24234 | 6.59 |

### Where a row of step 41.8 is not 1.5 times as fast

- The rows of 8 bytes where a version does not run (the gate is `simd.Enabled() && len >= 32` for `IsASCIIPrint` and `LowerView`, 16 for `ConsumeString`): 0.52 to 1.05; the code that runs is Go's loop, behind one comparison of the length; the load average was 26 to 40.
- `IsASCIIPrint` at 16 bytes of `httpcommon` (0.65 to 0.93) is below the gate of 32 and measures the same comparison; at 32 it is 1.21 (gcc) to 3.17 (native), and from 64 bytes it is 2.1 to 4.3 through gcc.
- `LowerView` at 32 bytes is 1.48 (gcc), 1.39 (clang) and 2.21 (native); at 64, 1.68, 1.38 and 2.91: the search in the table of the names costs the same in both.
- `ValidWireHeaderFieldName`, `ASCIIEqualFold` and `AllZero` are 2.2 to 17 times as fast from 64 bytes, and `ValidWireHeaderFieldName` is 2.2 to 2.5 times as fast already at 8 bytes.
- Nothing of this step is deleted but the version of `internal/hpack`, below.

### `HuffmanEncodeLength` (`internal/hpack`): written, measured and deleted

The sum of the lengths of the codes of 16 bytes at a time: six tables of 16 lengths (one for each high nibble of a printable byte), `Lookup` of each, a selection by the nibble, and the sums with `WidenLo` and `WidenHi` into a `U16x8`, with a block that has a byte that is not printable left to the loop. Measured natively and with gcc (`-release`), 100 ms, one run, at a load average of 8 to 13: the loop of Go against the version, in ns (times as fast):

| size | gcc: loop | SIMD | times as fast | native: loop | SIMD | times as fast |
|---|---|---|---|---|---|---|
| 8 | 6.085 | 6.615 | 0.92 | 30.28 | 35.27 | 0.86 |
| 32 | 14.85 | 187.1 | 0.079 | 101.1 | 353.1 | 0.29 |
| 64 | 30.41 | 332.6 | 0.091 | 213.4 | 592.9 | 0.36 |
| 1024 | 385.5 | 5218 | 0.074 | 3025 | 8512 | 0.36 |
| 65536 | 26459 | 353000 | 0.075 | 190156 | 548941 | 0.35 |

`Lookup` is no instruction of the processor here (as for `pack16` of step 41.5), and Go's loop is a table load and an add for each byte, which gcc makes 2.5 GB/s. The version and its test are deleted; the numbers stay here.

### Step 41.8: without a version

`AppendHuffmanString` (the codes have 5 to 30 bits, each is put behind the one before: one shift and one or for each byte), `huffmanDecode` (the length of the code that starts at a byte is known when the one before is decoded; the loop is one read of a table for each byte), `readVarInt`, `readString`, `appendVarInt`, `appendHpackString`, `searchTable` and `staticSearch` (a few bytes, a comparison of strings, or a binary search over 61 entries), `consumeToken`, `consumeKey`, `consumeByteSequence`, `consumeDisplayString`, `consumeIntegerOrDecimal` and `countLeftWhitespace` of `httpsfv` (the parameters of the header `Priority` have a few bytes, and no run of `bytescan` has their classes), the loops of `ParseByteSequence` and `ParseDisplayString` (a copy of the bytes that the first scan did not decode), `searchHeaders`, `formatInt`, `commaSeparatedTrailers` and `shouldSendReqContentLength` of `httpcommon`, and in `http2` the frame readers and writers (`readByte`, `readUint32`, `Read`, `Write`, `write`, `writeHeader`, the copies of data are `copy`), `encodeHeaders`, `encodeRequestHeaders`, `encodeTrailers`, `writeChunk`, `writeDataFromHandler`, `startWriteDataPadded`, `writeRequestBody`, `foreachHeaderElement`, `canonicalHeader`, `checkValidHTTP2RequestHeaders`, `describeBadHeaders`, `HasDuplicates` (each a loop over the few headers of a request, with a call of something that has a version, or a copy), `checkFrameOrder`, `isConnectionCloseRequest`, `authorityAddr`, `handleResponse` and `newWriterAndRequestNoBody`.

## `vare/scanner` (step 42.1)

Measured on: AMD Ryzen 9 6900HX with Radeon Graphics. Each number is the least of 5 runs of 200ms each. The load average was 4.46 5.35 9.44 at the start and 4.55 4.53 7.35 at the end.

The functions of the lexer that read a run of bytes, and the table of lines of a file, each against the loop of the port, which is the same function with the vectors left out (`BenchmarkX` and `BenchmarkXGeneric`, the least of 5 runs of 200ms; the field `scalar` of the lexer is what leaves them out, and `lineStartsGeneric` of the tests is the loop of the compiler's Go code for the lines). The size is the bytes of the run: an identifier, a stretch of spaces and tabs, a comment (of `//`, and of `/*` with its end), a string and a raw string literal (the text of a sentence, the raw one with a newline in every 22 bytes), the digits of a decimal and of a hexadecimal number, and the bytes of a file whose lines are 37 bytes. The lexer reads the first 16 characters of a run one at a time and asks for the rest then (`lead`), so below 17 bytes no version is called and a row is 1.0 and the noise of the measure; `File.lineStarts` takes the vectors from 512 bytes (`lineVectors`), and the rows below that are the loop on both sides.

| function | size | gcc: ported, ns | SIMD, ns | times as fast | clang: ported, ns | SIMD, ns | times as fast | native: ported, ns | SIMD, ns | times as fast |
|---|---|---|---|---|---|---|---|---|---|---|
| `vare/scanner.ScanIdentifier` | 8 | 44.62 | 44.61 | 1.00 | 54.17 | 54.13 | 1.00 | 294.6 | 294.4 | 1.00 |
| `vare/scanner.ScanIdentifier` | 64 | 296.6 | 94.70 | 3.13 | 341.0 | 97.05 | 3.51 | 2144 | 659.5 | 3.25 |
| `vare/scanner.ScanIdentifier` | 1024 | 4506 | 151.8 | 29.68 | 5656 | 143.3 | 39.47 | 34142 | 884.6 | 38.60 |
| `vare/scanner.ScanIdentifier` | 65536 | 287730 | 2658 | 108.25 | 364828 | 2652 | 137.57 | 2181634 | 13682 | 159.45 |
| `vare/scanner.SkipWhitespace` | 8 | 27.69 | 26.19 | 1.06 | 38.78 | 38.65 | 1.00 | 134.6 | 134.8 | 1.00 |
| `vare/scanner.SkipWhitespace` | 64 | 192.9 | 66.28 | 2.91 | 284.3 | 82.67 | 3.44 | 1112 | 337.0 | 3.30 |
| `vare/scanner.SkipWhitespace` | 1024 | 3149 | 109.1 | 28.86 | 4717 | 121.8 | 38.73 | 18010 | 564.1 | 31.93 |
| `vare/scanner.SkipWhitespace` | 65536 | 203180 | 1990 | 102.10 | 303792 | 2013 | 150.92 | 1153795 | 14040 | 82.18 |
| `vare/scanner.ScanLineComment` | 8 | 29.76 | 29.84 | 1.00 | 41.80 | 41.80 | 1.00 | 154.6 | 156.5 | 0.99 |
| `vare/scanner.ScanLineComment` | 64 | 198.2 | 74.20 | 2.67 | 275.3 | 85.86 | 3.21 | 986.6 | 335.2 | 2.94 |
| `vare/scanner.ScanLineComment` | 1024 | 3152 | 111.2 | 28.35 | 4656 | 119.8 | 38.86 | 15374 | 526.4 | 29.21 |
| `vare/scanner.ScanLineComment` | 65536 | 203129 | 2001 | 101.51 | 303652 | 1391 | 218.30 | 982134 | 11247 | 87.32 |
| `vare/scanner.ScanBlockComment` | 8 | 26.98 | 27.05 | 1.00 | 45.17 | 45.13 | 1.00 | 121.5 | 121.4 | 1.00 |
| `vare/scanner.ScanBlockComment` | 64 | 203.0 | 79.72 | 2.55 | 283.7 | 91.47 | 3.10 | 951.0 | 329.2 | 2.89 |
| `vare/scanner.ScanBlockComment` | 1024 | 3153 | 114.9 | 27.44 | 4714 | 130.5 | 36.12 | 14968 | 517.8 | 28.91 |
| `vare/scanner.ScanBlockComment` | 65536 | 201453 | 2000 | 100.73 | 303766 | 1397 | 217.44 | 958756 | 11005 | 87.12 |
| `vare/scanner.ScanString` | 8 | 29.24 | 29.20 | 1.00 | 45.10 | 44.91 | 1.00 | 131.6 | 131.9 | 1.00 |
| `vare/scanner.ScanString` | 64 | 205.2 | 73.17 | 2.80 | 261.1 | 84.36 | 3.10 | 1016 | 355.0 | 2.86 |
| `vare/scanner.ScanString` | 1024 | 3158 | 127.7 | 24.73 | 4675 | 124.6 | 37.52 | 16063 | 594.0 | 27.04 |
| `vare/scanner.ScanString` | 65536 | 201564 | 2632 | 76.58 | 303907 | 2009 | 151.27 | 1021835 | 14552 | 70.22 |
| `vare/scanner.ScanRawString` | 8 | 27.82 | 27.78 | 1.00 | 38.21 | 38.23 | 1.00 | 118.4 | 118.3 | 1.00 |
| `vare/scanner.ScanRawString` | 64 | 187.9 | 70.09 | 2.68 | 265.5 | 84.64 | 3.14 | 886.1 | 312.9 | 2.83 |
| `vare/scanner.ScanRawString` | 1024 | 2850 | 125.0 | 22.80 | 4121 | 122.6 | 33.61 | 14177 | 518.4 | 27.35 |
| `vare/scanner.ScanRawString` | 65536 | 189222 | 2628 | 72.00 | 303316 | 2009 | 150.98 | 907564 | 12503 | 72.59 |
| `vare/scanner.Digits` | 8 | 32.63 | 32.63 | 1.00 | 43.39 | 43.38 | 1.00 | 199.0 | 199.5 | 1.00 |
| `vare/scanner.Digits` | 64 | 226.1 | 102.1 | 2.21 | 305.2 | 131.0 | 2.33 | 1479 | 554.4 | 2.67 |
| `vare/scanner.Digits` | 1024 | 3473 | 157.0 | 22.12 | 4736 | 159.9 | 29.62 | 22969 | 977.1 | 23.51 |
| `vare/scanner.Digits` | 65536 | 221628 | 2706 | 81.90 | 302293 | 2729 | 110.77 | 1464497 | 23636 | 61.96 |
| `vare/scanner.HexDigits` | 8 | 32.31 | 32.32 | 1.00 | 43.41 | 43.46 | 1.00 | 196.6 | 197.2 | 1.00 |
| `vare/scanner.HexDigits` | 64 | 268.8 | 105.1 | 2.56 | 292.0 | 131.3 | 2.22 | 1776 | 629.8 | 2.82 |
| `vare/scanner.HexDigits` | 1024 | 4327 | 170.5 | 25.38 | 4427 | 167.2 | 26.48 | 28532 | 1077 | 26.49 |
| `vare/scanner.HexDigits` | 65536 | 277186 | 3318 | 83.54 | 283256 | 2999 | 94.45 | 1827687 | 25972 | 70.37 |
| `vare/scanner.LineStarts` | 8 | 327.2 | 333.6 | 0.98 | 322.1 | 328.9 | 0.98 | 407.6 | 427.1 | 0.95 |
| `vare/scanner.LineStarts` | 64 | 344.0 | 344.0 | 1.00 | 351.9 | 353.9 | 0.99 | 494.9 | 513.7 | 0.96 |
| `vare/scanner.LineStarts` | 128 | 368.5 | 375.5 | 0.98 | 392.2 | 393.8 | 1.00 | 608.0 | 630.3 | 0.96 |
| `vare/scanner.LineStarts` | 256 | 407.7 | 419.6 | 0.97 | 465.6 | 469.6 | 0.99 | 816.7 | 842.9 | 0.97 |
| `vare/scanner.LineStarts` | 512 | 559.4 | 370.6 | 1.51 | 610.3 | 366.7 | 1.66 | 1237 | 573.0 | 2.16 |
| `vare/scanner.LineStarts` | 1024 | 675.2 | 426.0 | 1.58 | 905.0 | 437.3 | 2.07 | 2065 | 731.5 | 2.82 |
| `vare/scanner.LineStarts` | 65536 | 32062 | 15693 | 2.04 | 46227 | 17097 | 2.70 | 117160 | 30328 | 3.86 |

The runs that the lexer calls, each against its loop (`internal/bytescan`, as in the tables of step 25.5). The set of each is in its `PORT.md`.

| function | size | gcc: ported, ns | SIMD, ns | times as fast | clang: ported, ns | SIMD, ns | times as fast | native: ported, ns | SIMD, ns | times as fast |
|---|---|---|---|---|---|---|---|---|---|---|
| `internal/bytescan.IdentRun` | 8 | 12.98 | 13.55 | 0.96 | 8.219 | 9.057 | 0.91 | 59.06 | 57.79 | 1.02 |
| `internal/bytescan.IdentRun` | 64 | 49.86 | 23.40 | 2.13 | 51.82 | 11.38 | 4.55 | 395.8 | 77.08 | 5.13 |
| `internal/bytescan.IdentRun` | 1024 | 640.2 | 70.76 | 9.05 | 642.8 | 54.51 | 11.79 | 6128 | 290.2 | 21.12 |
| `internal/bytescan.IdentRun` | 65536 | 40411 | 2570 | 15.72 | 40361 | 2240 | 18.02 | 391710 | 13119 | 29.86 |
| `internal/bytescan.LineCommentRun` | 8 | 12.92 | 13.26 | 0.97 | 5.594 | 6.346 | 0.88 | 41.11 | 42.23 | 0.97 |
| `internal/bytescan.LineCommentRun` | 64 | 45.90 | 20.95 | 2.19 | 31.39 | 8.307 | 3.78 | 272.8 | 62.69 | 4.35 |
| `internal/bytescan.LineCommentRun` | 1024 | 488.5 | 56.72 | 8.61 | 483.3 | 42.15 | 11.47 | 4102 | 238.4 | 17.21 |
| `internal/bytescan.LineCommentRun` | 65536 | 30268 | 1933 | 15.66 | 30303 | 1913 | 15.84 | 261992 | 10710 | 24.46 |
| `internal/bytescan.BlockCommentRun` | 8 | 12.93 | 13.24 | 0.98 | 6.466 | 6.312 | 1.02 | 41.26 | 45.00 | 0.92 |
| `internal/bytescan.BlockCommentRun` | 64 | 46.13 | 20.94 | 2.20 | 41.86 | 8.175 | 5.12 | 270.7 | 64.00 | 4.23 |
| `internal/bytescan.BlockCommentRun` | 1024 | 490.1 | 56.87 | 8.62 | 638.2 | 40.73 | 15.67 | 4123 | 244.0 | 16.90 |
| `internal/bytescan.BlockCommentRun` | 65536 | 30251 | 1936 | 15.63 | 40301 | 1903 | 21.18 | 261896 | 10962 | 23.89 |
| `internal/bytescan.RawStringRun` | 8 | 15.11 | 15.08 | 1.00 | 7.098 | 7.389 | 0.96 | 53.39 | 51.51 | 1.04 |
| `internal/bytescan.RawStringRun` | 64 | 66.50 | 22.57 | 2.95 | 41.81 | 9.234 | 4.53 | 347.4 | 68.12 | 5.10 |
| `internal/bytescan.RawStringRun` | 1024 | 952.1 | 65.19 | 14.61 | 641.1 | 45.72 | 14.02 | 5291 | 264.4 | 20.01 |
| `internal/bytescan.RawStringRun` | 65536 | 60570 | 2559 | 23.67 | 40315 | 1918 | 21.02 | 337855 | 12017 | 28.11 |
| `internal/bytescan.StringRun` | 8 | 15.38 | 18.48 | 0.83 | 8.002 | 8.923 | 0.90 | 63.25 | 65.26 | 0.97 |
| `internal/bytescan.StringRun` | 64 | 69.24 | 26.33 | 2.63 | 51.05 | 10.16 | 5.02 | 423.0 | 78.85 | 5.36 |
| `internal/bytescan.StringRun` | 1024 | 956.2 | 74.03 | 12.92 | 798.5 | 45.57 | 17.52 | 6526 | 306.2 | 21.31 |
| `internal/bytescan.StringRun` | 65536 | 60573 | 2569 | 23.58 | 50689 | 1922 | 26.37 | 414531 | 14050 | 29.50 |
| `internal/bytescan.DigitRun` | 8 | 12.97 | 15.11 | 0.86 | 8.621 | 9.704 | 0.89 | 38.91 | 39.89 | 0.98 |
| `internal/bytescan.DigitRun` | 64 | 47.34 | 20.34 | 2.33 | 43.25 | 9.030 | 4.79 | 253.7 | 63.73 | 3.98 |
| `internal/bytescan.DigitRun` | 1024 | 637.4 | 56.31 | 11.32 | 643.6 | 45.44 | 14.16 | 3831 | 233.9 | 16.38 |
| `internal/bytescan.DigitRun` | 65536 | 40400 | 1930 | 20.93 | 40329 | 1918 | 21.03 | 243755 | 9885 | 24.66 |
| `internal/bytescan.HexDigitRun` | 8 | 13.00 | 13.39 | 0.97 | 6.294 | 6.828 | 0.92 | 58.99 | 57.69 | 1.02 |
| `internal/bytescan.HexDigitRun` | 64 | 45.77 | 23.64 | 1.94 | 36.34 | 10.76 | 3.38 | 427.1 | 76.01 | 5.62 |
| `internal/bytescan.HexDigitRun` | 1024 | 688.0 | 70.56 | 9.75 | 549.7 | 55.08 | 9.98 | 6600 | 298.5 | 22.11 |
| `internal/bytescan.HexDigitRun` | 65536 | 44212 | 2570 | 17.20 | 34066 | 2240 | 15.21 | 423310 | 13405 | 31.58 |
| `internal/bytescan.BlankRun` | 8 | 12.83 | 12.63 | 1.02 | 5.541 | 6.771 | 0.82 | 38.01 | 39.01 | 0.97 |
| `internal/bytescan.BlankRun` | 64 | 41.23 | 19.38 | 2.13 | 31.39 | 8.435 | 3.72 | 251.4 | 68.16 | 3.69 |
| `internal/bytescan.BlankRun` | 1024 | 637.5 | 53.42 | 11.93 | 483.5 | 47.43 | 10.19 | 3819 | 265.2 | 14.40 |
| `internal/bytescan.BlankRun` | 65536 | 40338 | 1928 | 20.92 | 30222 | 1919 | 15.75 | 245704 | 11933 | 20.59 |

### Where a row of step 42.1 is not 1.5 times as fast

- The rows of 8 bytes, where no version is called: the lexer is 0.99 to 1.06, `File.lineStarts` 0.95 to 0.98 (and the rows of 64 to 256 bytes 0.96 to 1.00, below `lineVectors`: the loop on both sides and the test of the length). The runs of `bytescan` called alone at 8 bytes are 0.82 to 1.04, the call and the test of the length before the same loop (`StringRun` with gcc 0.83: 15.4 and 18.5 ns; `DigitRun` 0.86 and 0.89 with gcc and clang): nothing in the lexer calls a run below 16 bytes.
- `HexDigitRun` at 64 bytes with gcc is 1.94, and `LineStarts` with gcc is 1.51 at 512 bytes and 1.58 at 1024: the lowest rows from where a version starts. Every other row is 2.13 and more, and the functions of the lexer are 62 to 218 times as fast at 65536 bytes.
- Nothing is deleted: every version that stays is faster than its loop from where it starts with all three backends.

### Step 42.1: tried and not kept

`File.lineStarts` with `bytes.Count` and a `bytes.IndexByte` for each line (a file with lines of 37 bytes, the least of 3 runs of 200ms at a load average of 3 to 5): the vectors are called from 64 bytes on, and the lines are found one after the other with the search of a byte.

| function | size | gcc: ported, ns | SIMD, ns | times as fast | clang: ported, ns | SIMD, ns | times as fast | native: ported, ns | SIMD, ns | times as fast |
|---|---|---|---|---|---|---|---|---|---|---|
| `vare/scanner.LineStarts` (first version) | 8 | 336.2 | 341.6 | 0.98 | 325.2 | 331.8 | 0.98 | 404.9 | 432.9 | 0.94 |
| `vare/scanner.LineStarts` (first version) | 64 | 346.1 | 89.26 | 3.88 | 360.7 | 67.10 | 5.38 | 502.6 | 375.2 | 1.34 |
| `vare/scanner.LineStarts` (first version) | 1024 | 685.6 | 687.2 | 1.00 | 980.1 | 404.0 | 2.43 | 2075 | 2859 | 0.73 |
| `vare/scanner.LineStarts` (first version) | 65536 | 32661 | 40658 | 0.80 | 52273 | 24145 | 2.16 | 119242 | 170918 | 0.70 |

It was slower than the loop from 1024 bytes on with gcc and natively (0.73 to 1.00), since a call of a search costs more than 37 bytes of the loop, and was deleted. The version that stays takes the mask of the newlines of 16 bytes and appends the offsets of its bits, with no call for each line.

### Step 42.1: without a version

What `PORT.md` of `vare/scanner` lists without one, and why: `scanRune` (a rune literal has one character: a run of 16 is a mistake), `scanNumber`, `invalidSep` and `scanEscape` (a few bytes each; the long digits are `digits`), the digits of a number of base 2 or 8 (each digit is compared with the limit of its base, so a run of digits is no run), `startsLine` (the spaces and tabs before a directive), `commentsEndLine` (a look ahead over comments that `scanComment` reads again), `next`, `Next` and `switch2`, `switch3`, `switch4` (a character at a time), `Sort` and `Print` of the diagnostics, `position` and `File` of the set (binary searches), and `ReadFile` (its check is `utf8.Valid`).

### Step 42.5, part A: without a version

What `PORT.md` of `vare/types` and of `vare/types/internal/constant` list without one, and why: `writeType`, `writeIdentityKey`, `identical` and `Sizeof` (the nodes of a type, each reached by a pointer: nothing to compute on a run of them, and a type has a few levels), `Scope.Names` (a sort of the names of a table, `sort.Strings`), `ExprString` (a tree), `basicSize`, `roundUp` and `Offsetsof` (the fields of one struct, a few), `Bytes` and `MakeFromBytes` of the constants (the words of an integer, one byte of a word at a time: at most a few words, and the numbers are Go's results) and `stringVal.string` (`strings.Join` of the library). The float of `internal/constant` is a number of at most 512 bits whose work is the `Lsh`, `Rsh`, `Mul` and `QuoRem` of `math/big`, which have their own versions where they pay. No part of either runs over a long run of bytes.

### Step 42.5, part B: without a version

What `PORT.md` of `vare/types` lists without one, and why: `collectObjects`, `packageObjects`, `objDecl`, `typInternal`, `structType`, `collectParams`, `validType`, `isComparable` and `initOrder` (the declarations, the fields and the nodes of a type, a pointer and a lookup in a map at a time, and a heap of the graph of initialization: no run of bytes or numbers to compute on), `isHeader` and `isCName` (the few bytes of a name or a header, one `ContainsAny` of the library for the characters that a header may not have) and `representableConst` (the words of one constant). The checking of declarations is a walk over a tree and over tables, with a pointer in each step; nothing of it runs over a long run of bytes, so no row of a table is added, and nothing was deleted for being slower.


### Step 42.6, part A: without a version

What `PORT.md` of `vare/types` lists without one, and why: `binary`, `comparison`, `shift`, `matchTypes`, `implicitTypeAndValue` and `updateExprType` (an operation on one or two operands, a constant of `internal/constant` that is one number), `compositeLit`, `indexedElts`, `structLit` and `mapLit` (the elements of a literal, one at a time, each with its own check and its own message), `callFunc`, `argList`, `exprList` and `defaultArgs` (the arguments of one call), `builtinCall` and the builtins (`min`, `max`, `len`, `copy` of the types: a few operands), `lookupMember` (the fields of a struct and the types that it embeds, depth by depth: a name compared with a name), `namedStep` and `routeStep` (the few names of a route), `commaOk`, `takeError` and `errlife` (one expression), and the conversion of a constant (`string(65)` encodes one rune). The checking of expressions is a walk over a tree with a lookup in a table or a list of a few elements at each node; nothing of it runs over a long run of bytes or numbers, so no row of a table is added, and nothing was deleted for being slower.

### Step 42.6, part B: without a version

What `PORT.md` of `vare/types` lists without one, and why: `stmtList`, `stmt`, `switchStmt`, `caseValues`, `typeSwitchStmt`, `caseTypes`, `isTerminatingList`, `hasBreakList`, `usage` and `collectUnused` (the statements of a body and the variables of a scope, one at a time), `branchStmt` and `labeledStmt` (the few labels of a function), `returnStmt`, `failStmt`, `growStmt` and `metaPairs` (the pairs of one statement), `funcLit`, `returnedClosures` and `returnedInterface` (one literal or one value). The checking of statements is a walk over a tree with a lookup in a table or a list of a few elements at each node; nothing of it runs over a long run of bytes or numbers, so no row of a table is added, and nothing was deleted for being slower.

### Step 42.7, part A: without a version

What `PORT.md` of `vare/types` lists without one, and why: `addMethod`, `receiver`, `resolveMethods`, `methodSelector` (the methods of a package and one selector), `implements`, `missingMethod`, `interfaceMethods`, `Implements`, `LookupMethod` (the methods of an interface or of a type: a name against a name), `importDecl`, `importConflicts`, `unusedImports` and `qualified` (the imports of a package and one name of one), `cpuDecl`, `externDecl`, `exportDecl`, `callerDecl`, `funcAddr`, `parseCPU` and `knownCPU` (the words of one directive: at most a dozen names), `ExportedMethods`, `MethodSet` and `WithReceiver` (the methods of one type, sorted: the lists are a few elements). The checking of methods, interfaces, imports and directives is a lookup of a name in a list of a few elements, one declaration at a time; nothing of it runs over a long run of bytes or numbers, so no row of a table is added, and nothing was deleted for being slower.

### Step 42.7, part B: without a version

What `PORT.md` of `vare/types` lists without one, and why: `genericDecl`, `instanceName`, `typeArgsString`, `genericTypeDecl`, `genericReceiver`, `markImports`, `typeArgs`, `genericTypeOf`, `instanceType`, `typeInstance`, `instanceMethods`, `useMethod`, `useMethods`, `instantiate`, `instanceOf`, `genericBody`, `inInstance`, `tooDeep`, `inferRest` (the declarations and the uses of a generic function or type, one at a time: a list of the few type parameters and arguments), `genericCall`, `paramsOfDecl`, `infer`, `untypedRank`, `bind`, `unify`, `core`, `coreOf`, `allKnown` and `typeOf` of the inference (a type expression laid over a type: a walk over a few nodes), `union`, `unionParts`, `inUnion`, `notInUnion`, `constraintType`, `satisfies` and `unsatisfied` (the terms of a constraint: a few), `newVectors`, `vectorNamed`, `vectorOf`, `resized`, `methodOp`, `vectorMethod`, `convertsTo`, `conversionMethod`, `maskMethod`, `declareVectors` (the 20 vector types and the 8 masks of the package `simd`, once, and the name of a method), `needsFeature`, `choice`, `vectorSelector`, `vectorCall`, `permuteIndex`, `vectorPair`, `vectorLit`, `vectorUnary`, `vectorBinary` and `vectorMethodOf` (the check of an operation on a vector: a few operands; a vector of the program is a type of the checker, not data). Nothing of the checking of generics, constraints and vectors runs over a long run of bytes or numbers, so no row of a table is added, and nothing was deleted for being slower.

### Step 42.7, part C: without a version

What `PORT.md` of `vare/load` lists without one, and why: `validImportPath` (the characters of an import path: a name has a few dozen bytes), `modulePath` (the lines of a `vare.mod` of a few lines), `readEndings` and `Target.wants` (the last words of a file name against eleven endings), `Target.belongs` (it looks for the line `//vare:build` with `bytes.Contains`, which has a version), `buildLines` and `exprParser` (the comments at the head of a file and the characters of one line), `loader.sources` and `parseStd` (the entries of a directory, one system call at a time), `internalRule` (the elements of an import path), `Package.TypeLines` (the nodes of a tree, and a sort of positions with `sort.SliceStable`, the library's), `cycle` and `display` (one line of text each). The scanner and the parser that read the files have their versions ("`vare/scanner` (step 42.1)" above).

### Step 42.11: without a version

What `PORT.md` of `testing/fuzzhost` lists without one, and why: `Marshal`, `Unmarshal` and `parseValue` go over the lines of one file of an input and over the bytes of one argument to quote or unquote them (tens of bytes; the arguments of a fuzz function are small), and `corpusFiles` over the entries of a directory, one system call at a time. `tools/fuzz` changes an input by a few bytes (`mutateBytes`, `splice`, `randomBytes`: a range of a byte string of tens of bytes, copied once), makes it small (`shrinkBytes`: ranges of the same string), reads the answers of the worker a line at a time, and `runtime.CoverReached` counts the counters that are not zero, once for each input of a worker: one atomic load for each counter of the program (a counter for each run of statements of the package under test: tens for the fixtures of `testdata/fuzzrun`, thousands for a large package). **It is the one candidate of this step, and it has no version**: it is in the runtime (SPEC §16.6), which imports `unsafe` and nothing else of the library, and a counter is added to by atomic operations of other threads, which a load of a vector of words does not promise to see word by word; the loop is left as a loop, and a version for step M25 would be written outside the runtime or with a load that the memory model allows, and kept only when measured faster. It was not measured: a native run of the fixture `42.11-panic` does about 32,000 inputs a second with its counters (QUESTIONS 717). `std/testing/worker.vare` does the same for the bytes of an input (`readFull`, `hexInto`, `escape`, which write a line of tens of bytes). No row of a table is added; nothing was deleted for being slower.

### Step 44.2: without a version

What `PORT.md` of `vare/mod` lists without one, and why: `parseInt`, `parsePrerelease`, `isBadNum`, `isNum`, `compareInt`, `comparePrerelease` and `nextIdent` (the bytes of one version, a dozen), `ValidPath` and `validName` (one path or name), `validHash` (64 digits), `File.Format`, `Sum.Format`, `put` and `appendString` (a few lines of a file of a few lines), `collect` (the entries of a directory, one system call at a time) and `HashDir` (it hashes each file with `crypto/sha256`, which has its own versions). `tools/mod` goes over the list of modules of a build and the lines of `vare.sum`. No row of a table is added; nothing was deleted for being slower.

### Step 42.10: without a version

What `PORT.md` of `vare/doc` lists without one, and why: `Text` (the lines of one comment), `exportedFields` and `baseName` (the fields and the nodes of one declaration), `hasPrefix` (two prefixes), `Names` and `Has` (the names of one package). `tools/doc` goes over the text of a declaration to put a link on each name (`linker.link`, `bracketed`) and over a few lines to indent a comment; a page is a few hundred lines. No row of a table is added; nothing was deleted for being slower.

### Step 42.9: without a version

What `varemara vet` has that goes over bytes, and why none has a version (`tools/vet/README.md`): `validTag` and `lookupTag` (the bytes of the tag of one field: a few dozen), `directiveOf` and the parsing of a format in `checkFormat` (one constant text of the source of a call, a few dozen bytes), `signatureText` and `fieldsText` (the parameters of one method), and the walks of the checks over the nodes of a tree, a pointer at a time. `listDir` of `vare/load` goes over the entries of a directory, one system call at a time. No row of a table is added; nothing was deleted for being slower.

### Step 42.8: without a version

What `PORT.md` of `vare/routes` lists without one, and why: `hasString` (a list of a few tags), `shape` (a few bytes for each parameter of a type), `unparen` and `isName` (one node), `stepName` and `isGeneric` (the receiver of one declaration), `searchBudget` (two multiplications); the loops of the package go over the nodes of a graph, a pointer and a lookup in a map at a time.

## `vare/ast` and `vare/parser` (step 42.2)

Measured on: AMD Ryzen 9 6900HX with Radeon Graphics. Each number is the least of 5 runs of 200ms each. The load average was 24.54 26.06 25.13 at the start and 27.00 25.79 25.14 at the end (the machine was shared with other sessions; the least of five runs keeps most of it out, and the rows are 15 times as fast and more, so the load does not change what they say).

The parser is a loop over tokens, which `vare/scanner` makes with the vectors of step 42.1, and the tree is walked pointer by pointer: the two packages have one loop over bytes, the indentation of a line of `Dump`. Go writes it as `strings.Repeat("  ", depth)`; the port is the loop that writes two spaces for each level (`writeIndentGeneric`, which a build with `-no-simd` and a line of fewer than 64 bytes of indentation run), and `writeIndent` writes the bytes from a block of 64 spaces, 32 levels at a time, from 64 bytes on (the block is copied by the library's own vector moves). The size is the bytes of the indentation (a tree 32 levels deep has 64); the parser accepts no tree deeper than 2000 levels (4,000 bytes). The row of 8 bytes is the loop on both sides, and what it shows is the cost of the test that decides (`2*depth >= 64 && simd.Enabled()`), at most 8 ns for a line, 0.73 with gcc and 1.01 and 0.94 with the others.

| function | size | gcc: ported, ns | SIMD, ns | times as fast | clang: ported, ns | SIMD, ns | times as fast | native: ported, ns | SIMD, ns | times as fast |
|---|---|---|---|---|---|---|---|---|---|---|
| `vare/ast.Indent` | 8 | 20.78 | 28.32 | 0.73 | 26.09 | 25.86 | 1.01 | 82.22 | 87.37 | 0.94 |
| `vare/ast.Indent` | 64 | 156.7 | 10.49 | 14.94 | 214.6 | 6.563 | 32.70 | 554.6 | 36.27 | 15.29 |
| `vare/ast.Indent` | 1024 | 2531 | 122.3 | 20.70 | 3154 | 90.73 | 34.76 | 8563 | 330.1 | 25.94 |
| `vare/ast.Indent` | 4000 | 9855 | 467.2 | 21.09 | 12481 | 369.6 | 33.77 | 33068 | 1189 | 27.81 |

A first form of the function called `writeIndentGeneric` below 64 bytes instead of having the loop in its own body, and the row of 8 bytes was 0.84, 0.70 and 1.25 (the call, and the load at 25 to 29); the loop was put into the body and the row is the one above. Every other function of the two packages is without a version, with its reason in the `PORT.md` of the package and in the list below.

## `vare/printer` (step 42.3)

Measured on: AMD Ryzen 9 6900HX with Radeon Graphics. Each number is the least of 5 runs of 200ms each. The load average was 4.32 3.91 6.57 at the start and 6.50 4.61 6.31 at the end. (The machine was shared with other sessions; the least of five runs keeps most of it out, and the rows from 256 bytes are 2.1 times as fast and more.)

The printer is a loop over nodes, which it writes token by token through one function, and a state machine over the text that it made. It has one loop over bytes that runs for everything that it writes, and that has a version: `writeString` asks, for every token, comment and literal, how many line breaks the text has and where the last one is (`breaks`), and the trimmer asks the same of the text that it passes on when `nodeSize` measures a node (`hasBreak`). Go writes it as one loop; the port keeps it (`breaksGeneric`), which a build with `-no-simd` and a string of fewer than 256 bytes run, and `breaks` counts the breaks with `strings.Count` and finds the last with `strings.LastIndexByte` from 256 bytes on, and `hasBreak` asks `bytes.IndexByte` twice. The size is the bytes of the string, which is the text of a comment or a literal with a line break after each 100 bytes. A first form began at 64 bytes and was 0.42, 0.77 and 0.79 times as fast there (two or four calls cost more than 64 iterations of the loop), so it starts at 256 (the row of "Where a version starts"); the rows of 8 and 64 bytes are the loop on both sides and show the cost of the test that decides (0.72 to 0.98).

| function | size | gcc: ported, ns | SIMD, ns | times as fast | clang: ported, ns | SIMD, ns | times as fast | native: ported, ns | SIMD, ns | times as fast |
|---|---|---|---|---|---|---|---|---|---|---|
| `vare/printer.Breaks` | 8 | 6.764 | 8.913 | 0.76 | 5.537 | 7.682 | 0.72 | 32.72 | 37.93 | 0.86 |
| `vare/printer.Breaks` | 64 | 41.21 | 43.35 | 0.95 | 35.66 | 37.80 | 0.94 | 221.6 | 227.1 | 0.98 |
| `vare/printer.Breaks` | 256 | 165.2 | 38.89 | 4.25 | 144.5 | 31.12 | 4.64 | 892.9 | 415.9 | 2.15 |
| `vare/printer.Breaks` | 1024 | 637.1 | 55.60 | 11.46 | 557.7 | 50.41 | 11.06 | 3528 | 837.7 | 4.21 |
| `vare/printer.Breaks` | 65536 | 40321 | 1834 | 21.99 | 35265 | 1852 | 19.04 | 224361 | 36722 | 6.11 |

## HTTP/1 header boundaries (step 73.7)

Linux amd64, AMD Ryzen AI Max+ 395. `varemara test -run HeaderEnd -bench HeaderEnd std/net/http` used 16-byte field lines ending in a blank line. The C builds used `-release` and 500 ms per case, native used 200 ms. Times are ns per scan. Below 64 bytes both columns use the original loop, with a dispatch check on the default path.

| Function | Bytes | GCC generic | Default | Ratio | Clang generic | Default | Ratio | Native generic | Default | Ratio |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `net/http.HeaderEnd` | 8 | 25.97 | 29.65 | 0.88 | 19.47 | 21.21 | 0.92 | 25.92 | 28.31 | 0.92 |
| `net/http.HeaderEnd` | 64 | 61.62 | 15.01 | 4.11 | 52.33 | 9.794 | 5.34 | 52.17 | 31.53 | 1.65 |
| `net/http.HeaderEnd` | 1024 | 736.2 | 112.5 | 6.54 | 700.7 | 123.4 | 5.68 | 588.7 | 368.4 | 1.60 |
| `net/http.HeaderEnd` | 65536 | 45687 | 6111 | 7.48 | 43143 | 6923 | 6.23 | 35934 | 22572 | 1.59 |

## Kept rows below 1.0 (milestone 41)

The owner's rule (SPEC §17.4) is that a version that is not faster than the ported loop is deleted. `TestSIMDKeptRowsAreFaster` of `docs/simd_test.go` reads the tables of the steps of M41 above (not the ones of the versions that were deleted) and fails for a row of 64 bytes or more, or of a kind of data, that has a ratio below 1.0 with any of gcc, clang and the native backend, unless this section says why it stays. A line that names a row that is not below 1.0 any more fails too, so that the list cannot grow stale. The older steps (25 and before) are not read: their rows below 1.0 are the ones of `docs/QUESTIONS.md` 223.

Why a row stays and is not made a choice of the backend: a program is lowered once, and the C that is written is the same for gcc and for clang (`-cc` only chooses which of them builds it), so a function cannot take its loop with one and its vectors with the other: `simd.Enabled()` is a constant of `-no-simd` alone, and the lowerer has no option that names the C compiler (`docs/QUESTIONS.md` 466). From 1024 bytes on each of these versions is faster with the other two backends, by 4.1 to 14 times; at 64 bytes the rows below 1.0 are the ones of two or three turns of the loop, which are within the noise of the measure but for clang's `FilterSub` and `FilterSub1`.

### Where a version starts

A row below this size runs Go's loop on both sides and measures the call and the test of the length. Every other version starts at 64 bytes or below (the rule's limit). `none`: the function has no version, and the benchmark pair is two copies of Go's loop.

| function | starts at |
|---|---|
| `image.OpaqueRow4` | 128 |
| `image.OpaqueRow8` | 128 |
| `image/draw.GrayRow` | 128 |
| `image/internal/imageutil.DrawYCbCr444` | 128 |
| `image/internal/imageutil.DrawYCbCr420` | 128 |
| `image/png.FilterAverage` | none |
| `image/png.FilterAverage3` | none |
| `vare/scanner.LineStarts` | 512 |
| `vare/printer.Breaks` | 256 |

### Rows below 1.0 that stay

| function | backend | sizes | why |
|---|---|---|---|
| `image/draw.FillByteRow` | clang | 64, 1024, 65536 | clang turns Go's fill into a call of `memset` (0.81, 0.61, 0.35); gcc is 1.39 to 5.29 and native 6.1 to 14 |
| `image/png.FilterUp` | clang | 1024, 65536 | clang vectorizes Go's loop itself (0.65, 0.63); gcc is 5.3 to 6.0, native 5.7 to 6.1 |
| `image/png.FilterSub` | gcc | 64 | 0.96, the noise of a row of two vectors; 4.96 and 5.94 from 1024 |
| `image/png.FilterSub` | clang | 64, 1024, 65536 | clang's loop is 7 times faster than gcc's (0.28, 0.71, 0.80); gcc is 4.96 to 5.94 from 1024, native 5.6 to 6.5 |
| `image/png.FilterSub3` | clang | 64 | 0.97, noise; 1.34 to 1.38 with gcc and native, 4.6 to 6.5 from 1024 |
| `image/png.FilterSub1` | clang | 64 | 0.44; clang is 2.28 and 2.95 from 1024, gcc 2.09 and native 1.48 at 64 |
| `image/png.RgbaToRGB` | gcc | 64 | 0.97, noise: two or three turns of the loop and the call; 3.78 and 5.10 from 1024 |
| `html/template.ProcessURLOnto` | gcc | every16-64, every16-1024, every16-65536 | 0.94, 0.92, 0.91: a byte to escape in every 16 bytes, where gcc's loop costs about as much as the call of the search; 1.40 to 2.06 with clang and natively, and 1.6 to 12.8 with gcc without such bytes ("Where a row of step 41.2 is not 1.5 times as fast") |
| `html/template.ProcessURLOntoNorm` | gcc | every16-64, every16-1024, every16-65536 | 0.91, 0.95, 0.91: the same; 1.04 to 1.82 with clang (but 0.94 at 64) and 1.09 to 1.32 natively |
| `html/template.ProcessURLOntoNorm` | clang | every16-64 | 0.94: the same, a text of four such bytes; 1.73 and 1.82 from 1024 |
| `html/template.Srcset` | clang | every16-65536 | 0.96, noise: an element of 14 bytes runs Go's loops on both sides; 1.07 to 1.11 at the other sizes |
| `html/template.Srcset` | native | every16-65536 | 0.92, noise: the same; 1.00 and 1.21 at the other sizes |

## Every function of the PORT.md files

The section "SIMD" of each `std/<package>/PORT.md` lists the functions whose work is a loop over bytes or numbers. Each of them is answered here: it has a version, whose numbers are a row of the tables; or it is one call of something that has one; or it has none, for the reason given. `go test ./docs` fails for a function that is missing here.

### `archive/tar`

- `computeChecksum`, `isASCII`: versions (step 25.10, the tables).
- `readHeader`: the look for a byte above 127 in a block is `bytealg.IndexNonASCII`. `readGNUSparseMap1x0` counts its new lines with `bytealg.Count`. `hasNUL` is `strings.Contains`.

### `archive/zip`

- `findSignatureInBlock` (`bytes.LastIndex`, from 128 bytes) and `detectUTF8`: versions (step 25.10, the tables).

### `bufio`

- `ReadSlice`, `ReadLine`, `ReadBytes`, `ReadString` and `ScanLines` look for their byte with `bytes.IndexByte`. `Read`, `Write`, `WriteString` and `fill` are `copy`.
- `ScanWords` and its `isSpace`: none. They decode a rune a turn and stop at the first space, and a word of a text has some 5 bytes, far below the 64 of the rule. `ScanRunes` and `ScanBytes` take one rune or byte a call.

### `bytes`

- Versions (steps 25.2 to 25.4, the tables): `IndexByte`, `LastIndexByte`, `Count`, `Compare`, `Index`, `LastIndex`, `IndexAny`, `ContainsAny`, `LastIndexAny`, `Split`, `SplitN`, `SplitAfter`, `SplitAfterN`, `Fields`, `ToUpper`, `ToLower`, `ToTitle`, `EqualFold`, `ToValidUTF8`, `Runes`; and `Contains`, `Cut`, `CutLast` and `Replace` through these.
- `Equal`, `HasPrefix`, `HasSuffix`, `CutPrefix`, `CutSuffix`, `TrimPrefix` and `TrimSuffix` are the comparison of the runtime ("Tried and not kept", `Equal`).
- None, with numbers in "Tried and not kept": `Trim`, `TrimLeft`, `TrimRight`, `TrimSpace`, `IndexRune` of `utf8.RuneError`. None, "Without a version": `Map`, `ToUpperSpecial`, `ToLowerSpecial`, `ToTitleSpecial`, `IndexFunc`, `LastIndexFunc`, `ContainsFunc`, `FieldsFunc`, `TrimFunc`, `TrimLeftFunc`, `TrimRightFunc`.
- `Repeat`, `Join`, `Clone`, `ReadBytes` and `ReadString` are `copy` and `IndexByte`.

### `cmp`

- `Compare`, `Less` and `Or`: none. They look at the two values, or the few, that they are given.

### `compress/bzip2`

- `updateCRC` (`updateCRCGeneric` is the ported loop): a version (step 25.10, the tables). `readBlock` calls `Decode` of the move-to-front list, which is a `copy` of at most 255 bytes.
- The run in `readBlock`: none, tried ("Step 25.10: tried and not kept"). `inverseBWT` and `readFromBlock`: none. They follow an index through the block, and each step needs the one before.

### `compress/flate`

- Versions (step 25.8, the tables): `matchLen`, `bulkHash4` (and `bulkHash4Generic`, its loop), `bitLength`, `canEncodeLen`, `canReuse`, `EstimatedBits`, `shiftPairTable` and `shiftPrevTable`, which `encode` calls. `shiftTable`, and `shiftChain` of `fillDeflate`: none, tried ("Step 25.10: tried and not kept").
- None, "Tried and not kept" of step 25.8: `histogram`, `histogramSplit`, `bitLengthRaw`, `extraBitSize`, `writeCopy`, `tryWriteCopy`, and the look for a stored block in `writeBlockHuff`. `writeTokens`, `huffSym` and the rest of `writeBlockHuff` put bits together one code after the other. `clear` is `mem.Zero`.

### `compress/gzip`

- `readString` and `writeString`: none. The first reads a name a byte a call, and there is no slice to look at; the second looks at the runes of a name or a comment that a program gives, a few dozen bytes, once for a file.

### `compress/lzw`

- `encode`, and so `Write`: the check of the bytes against `litWidth` has a version, `indexAbove` for `indexAboveGeneric` (step 25.10, the tables).
- The clearing of the table in `incHi` and `Reset`: none, the loop that `sync.clearBytes` is ("Step 25.10: tried and not kept"). `decode` follows a chain a code at a time.

### `crypto/chacha20`

- `XORKeyStream` (`xorKeyStreamBlocks`, `xorKeyStreamBlocksGeneric`, `addXor`): versions (step 25.9, `xorBlocks4` and `xorBlocks8`). `SetCounter` sets one number.

### `crypto/cryptobyte`

- `AddBytes` is `copy`.

### `crypto/hmac`

- `New`: none. Its two blocks under two keys would need a hash of several messages at once, which no package has; with the instructions for SHA one block takes some 50 ns.

### `crypto/internal/aes`

- Versions (step 25.9, the tables): `encryptBlockGeneric` (`encryptBlockAES`), `decryptBlockGeneric` (`decryptBlockAES`), `ctrBlocksGeneric` (`ctrBlocksAES`), `cryptBlocksEncGeneric` (`cryptBlocksEncAES`), `cryptBlocksDecGeneric` (`cryptBlocksDecAES`), `expandKeyGeneric` (`expandKeyAES`) and `GCMCounterCrypt`.

### `crypto/internal/aes/gcm`

- Versions (step 25.9, the tables): `ghash` (`ghashCLMul` for `ghashGeneric`, with its `ghashBlock` and `ghashMul`), `seal` and `open` (`sealGeneric`, `openGeneric`, with `gcmCounterCrypt` for `gcmCounterCryptGeneric`).

### `crypto/internal/bigmod`

- None for any of them. `addMulVVW` and `montgomeryMul` need products of 64 bits with 128 of result, which `simd` does not have (nor the 52-bit ones of AVX-512 IFMA). `add`, `addIf`, `sub`, `subIf`, `cmpGeq`, `rshift1`, `ShiftRightVarTime`, `shiftIn` and `Mod` pass a carry from word to word.
- `assign`, the choice in `Exp`, `Equal`, `IsZero`, `IsOne` and `IsMinusOne` are loops over at most 64 words with a mask: "a choice by a mask" in "Step 25.10: tried and not kept". `setBytes` and `Bytes` turn the bytes of 32 to 64 words about, once for a key or a message of RSA, a part in some thousand of its time.

### `crypto/internal/edwards25519`

- `Add`, `AddAffine` and `Double`: none, four products at once need AVX-512 IFMA or a form of the numbers that Go does not have. `SelectInto`: none, "a choice by a mask" in "Step 25.10: tried and not kept".

### `crypto/internal/edwards25519/field`

- `feMulGeneric`, `feSquare`, `feSquareN`: none, one product is a chain of carries. `Select` and `Swap` are of 40 bytes, below the 64 of the rule.

### `crypto/internal/nistec`

- `Add`: none, the arithmetic of the field needs products of 64 bits with a carry. `Select`: none, "a choice by a mask" in "Step 25.10: tried and not kept".

### `crypto/internal/poly1305`

- `updateGeneric`: a version (step 25.9, `updateAVX2`), which `update` chooses and `write` calls.

### `crypto/internal/rsa`

- `mgf1XOR`: none. It xors one hash, of 20 to 64 bytes, into the text a turn.

### `crypto/internal/sha3`

- `keccakF1600Generic`: none ("Step 25.9: without a version"). `writeGeneric` xors with `subtle.XORBytes`.

### `crypto/md5`

- `blockGeneric`: none ("Step 25.9: without a version").

### `crypto/pbkdf2`

- `Key`: none. A key of one block is one chain of hashes, and the xor beside it is of at most 64 bytes; several blocks at once need a hash of several messages, which no package has.

### `crypto/rand`

- `Prime`: none of its own: `math/big`.

### `crypto/sha1`

- `blockGeneric`: a version with the SHA instructions (step 25.9, `blockSHANI`); none without them ("Step 25.9: without a version").

### `crypto/subtle`

- `XORBytes`, `ConstantTimeCompare`, `ConstantTimeCopy`: versions (step 25.9, the tables).

### `crypto/tls`

- `decrypt` looks for the padding, a loop that ends at the first byte that is not zero: one step for nearly every record. `illegalClientHelloChange` goes over short lists. None.

### `crypto/x509`

- `isPrintable`, `isIA5String`, `parseASN1String`, `domainNameValid`, `validHostname`, `equalASCII`, `dnsCompare`, `dnsHasSuffix` and `parseRFC2821Mailbox`: none. They read names of a certificate: RFC 5280 bounds its attributes at 64 characters (128 for an address of mail) and DNS a label at 63 bytes and a name at 253, and the names of hosts are some 20. The rule counts from 64 bytes on.

### `crypto/x509/pkix`

- `appendEscaped`: none, a value of a name is at most 64 characters (RFC 5280).

### `destiny`

- `token` and `read` of a recording pass the insides of strings with `bytescan.QuoteRun`; `sameBytes` is the comparison of the runtime (`bytealg.Equal`). `str`, `path`, `value` and `appendNumber` are `jsonwire` and `internal/strconv`. `copyValue`, `arenaBytes`, `part` and `tape` copy with `copy`.
- None for the others, which run in tests of a program: `Routes`, `TaggedIn`, `sameValue`, `endsRoute` and `keyIs` compare short names; `draw`, `metadata` and `sortRoutes` sort and place a few entries; `hashSteps` is FNV-1a, each step of which needs the one before; `sortInts`, `searchInts` and `Around` sort and search ticks by halves; `neverGrown` looks through a list of the tags of a program; `skip` and `number` of the reader and `Input` decide at each byte of a short value. `HasRoute` is the matching of the runtime.
- `overTree`, `count`, `checkMetadata` and `checkFrames` of a tree or a leaf as JSON: none, they walk the members through `member`, `element` and `skip`, which pass the insides of strings with `bytescan.QuoteRun`, and have no loop over bytes of their own.

### `destiny/cmd/destiny`

- `byCount`: none, it sorts names.

### `encoding/asn1`

- `RightAlign`: none, tried ("Step 25.10: tried and not kept"): clang makes vectors of the ported loop itself. The bit strings of certificates have no padding bits, so it is a copy there.

### `encoding/base32`

- `Encode`, `decode`, `hasNewlines`, `stripNewlines`: versions (step 25.10, the tables), which `AppendEncode`, `EncodeToString`, `Write`, `Decode`, `DecodeString` and `AppendDecode` go through. The decoding of an alphabet other than `StdEncoding` and `HexEncoding` is Go's loop.

### `encoding/base64`

- Versions (step 25.6, the tables): `Encode` (`encodeGeneric`, `encodeSSSE3`, `encodeAVX2`), `decode` (`decodeGeneric`, `decodeSSE2`, `decodeSSSE3`, `decodeAVX2`), and the filter of new lines of `Read` (`stripNewlinesGeneric`, `stripNewlines16`). `decodeQuantum` is the turn of Go's loop that the versions leave a block with something else to. `AppendEncode`, `EncodeToString`, `Write`, `Decode`, `DecodeString`, `AppendDecode` and `Strict` go through them.

### `encoding/binary`

- `values`: a version for the orders of the package, from 64 bytes on (step 25.10, the tables). Bools: none ("Step 25.10: tried and not kept"). `Uvarint` and `ReadUvarint` read one number of at most 10 bytes.

### `encoding/csv`

- `fieldNeedsQuotes`: a version (step 25.10, the tables). `Write` looks with `strings.IndexAny` and `readRecord` with `bytes.IndexByte` and `IndexRune`.

### `encoding/hex`

- Versions (step 25.6, the tables): `Encode` (`encodeGeneric`, `encodeSSE2`, `encodeSSSE3`, `encodeAVX2`), `decode` (`decodeGeneric`, `decode16`, `decodeAVX2`) and `Dump` (`dumpGeneric`, `dumpVector`, `toChar`), which `AppendEncode`, `EncodeToString`, `Decode`, `DecodeString`, `AppendDecode` and `Read` go through. `Write` of a `Dumper`: none ("Without a version" of step 25.6).

### `encoding/json`

- Versions (step 25.5, the tables): `unquote`, `stringEnd`, `scanWhile`, `peek`, `nonSpace`, `appendHTMLEscape`, `equalFold`; `appendString` with the escapes of HTML through `internal/jsonwire`.
- None ("Step 25.5: tried and not kept"): `checkValid`, `readValue`, `skip`, `appendCompact`, `appendIndent`, `countArray`, `numberEnd`, `appendString` without the escapes. `isZeroValue` cannot compare memory. `Valid` and `Decode` are these; `Free` is `mem.Zero`.

### `encoding/pem`

- `removeSpacesAndTabs`: a version from 128 bytes on (step 25.10, the tables). The rest is `encoding/base64` and the searches of `bytes`.

### `encoding/xml`

- Versions (step 41.3, the tables): `Decoder.text` (`text`), `readName`, `isName`, `isNameString`, `escapeText` and `printer.EscapeString`, with `window`, `consume` and the `ReadByte` of the `sliceReader`, which hand the decoder its input in memory for the runs, which `EscapeText`, `Encoder.EscapeText`, `Marshal`, `MarshalIndent`, `Encoder.Encode`, `Encoder.EncodeToken`, `Decoder.Token`, `Decoder.RawToken` and `Unmarshal` go through.
- None ("Step 41.3: without a version"): `rawToken`, `space`, `getc`, `ungetc`, `attrval`, `nsname`, `name`, `emitCDATA`, `procInst`, `value`, `structFieldInfo`, `addFieldInfo`, `marshalStruct`, `marshalValue`, `unmarshal`. `Skip`, `InputOffset` and `InputPos` are not loops.

### `errors`

- `FromJson`: the runs of a string without a quote and a backslash are found with `bytescan.QuoteRun`, and the strings are unescaped by `jsonwire.Unquote`; both have versions.
- `skip` and `keyIs`: none. `skip` decides at each token of a text what comes behind it, and `keyIs` compares a key of at most eleven letters.

### `flag`

- `UnquoteUsage`: none. It looks for two back quotes in the usage text of one flag, when the help is printed.

### `fmt`

- `fmtSbx` (`%x` without spaces): a version from 64 bytes on, `writeHex` (step 25.10, the tables).
- `fmtInteger` writes at most 64 digits one at a time. `writePadding` fills the width that was asked for, the loop of "a run of one number" in "Step 25.10: tried and not kept". `truncate`, `truncateString`, `pad` and `padString` count with `utf8.RuneCount`.

### `hash/adler32`

- `update`, under `Checksum` and `Write` (`updateGeneric`): versions (step 25.7, the tables). `hasMagic` compares 4 bytes.

### `hash/crc32`

- `slicingUpdate`, under `archUpdateIEEE` and Castagnoli: versions (step 25.9, `foldCLMUL`). `simpleUpdate`, `simplePopulateTable`, `slicingPopulateTable`: none ("Step 25.9: without a version"). `hasMagic` compares 4 bytes.

### `hash/crc64`

- `update` for ISO and ECMA: a version in the place of `slicingUpdate`, `foldUpdate` (step 25.10, the tables). Another polynomial has no constants and takes the ported loop. `populateTable` and `makeSlicingBy8Table` run once for a table; `hasMagic` compares 4 bytes.

### `hash/fnv`

- `Write` and `hasMagic`: none. Each step of the hash needs the one before, and `hasMagic` compares 4 bytes.

### `hash/maphash`

`Bytes`, `String`, `Hash.Write` and `Hash.WriteString` use the runtime
string mixer. Each 128-byte block takes the previous result as its
seed. No independent blocks can be processed together. The runtime
handles copying a partial block.

### `html`

- `EscapeString` (`escapeStringGeneric`): a version (step 25.5, the tables). `UnescapeString` searches with `strings.IndexByte`.

### `html/template`

- Versions (step 41.2, written in the review of M41; the tables of "`html/template` (step 41.2)"): `htmlReplacer` (behind `htmlEscaper`, `attrEscaper`, `rcdataEscaper` and `htmlNospaceEscaper`; the run of its table is chosen by `htmlRunOf`), `replace` (behind `jsStrEscaper`, `jsRegexpEscaper` and `jsTmplLitEscaper`; `jsRunOf`) and `cssEscaper`; `processURLOnto` (behind `urlEscaper`, `urlNormalizer` and `srcsetFilterAndEscaper`; from 16 bytes it is `processURLOntoRuns`) and `filterSrcsetElement` (the end of the URL and the check of the metadata of an element of a srcset); `escapeLineSeparators` (the scan of `jsValEscaper` for U+2028 and U+2029), `containsSpecialScriptTag` and `escapeSpecialScriptTags` (a search for the `<` that a match starts with).
- `decodeCSS` looks for each backslash with `bytes.IndexByte`, which has a version, and the rest of what it does is one escape at a time. `stripTags` walks the transition functions, whose scans are `bytes.IndexAny`, `bytes.Index` and `bytes.IndexByte`. `htmlNameFilter` is applied to the name of an attribute or of an element, a few bytes, and its `strings.ToLower` has a version. `isHTMLSpace` and `isHTMLSpaceOrASCIIAlnum` are single-byte tests; the loops of `filterSrcsetElement` that call them have the versions above (the check of 16 bytes and more). The scans of the transition functions use `bytes.IndexAny` and `bytes.Index`, which have their versions or are Go's.

### `image`

- Versions (step 41.4, the tables): `Opaque` of `RGBA`, `NRGBA`, `RGBA64`, `NRGBA64`, `Alpha`, `Alpha16` and `NYCbCrA` through `opaqueRow4`, `opaqueRow8`, `opaqueRow1` and `allFF16`, with `opaqueGeneric`, `opaqueRow4Generic`, `opaqueRow8Generic` and `opaqueRow1Generic` as Go's loops. `Opaque` of `Gray`, `Gray16`, `CMYK` and `YCbCr` is `true`.
- None ("Step 41.4: without a version"): `Paletted.Opaque`, `Decode`, `DecodeConfig`, `sniff` and `match` (a few bytes of a magic).
- Not loops over pixels: `Set`, `SetRGBA64`, `At`, `RGBA64At` and the other methods of one pixel, `Rectangle.At`, `Rectangle.RGBA64At`, `Uniform.At`, `Uniform.RGBA64At`, `pixelBufferLength`, `mul3NonNeg`, `add2NonNeg`, `yCbCrSize`. `NewRGBA` and the other `New` functions get zeroed memory from the allocator (`mem.Zero`).

### `image/bmp`

Step 75.10 keeps `unpack` for output rows of 64 bytes or more at depths 1, 2, 4 and 8. The reference `unpackGeneric` also handles the tail. Row24 and Row32 permuted BGR and BGRA inputs. Keep `bgrGeneric` and `bgraGeneric` alone because the speed at 64 bytes fell below 1.5 times the port.

Measured on: AMD Ryzen 9 6900HX with Radeon Graphics. Each number is the least of 1 runs of 200ms each. The load average was 0.49 1.71 1.81 at the start and 0.79 1.68 1.80 at the end.

| function | size | gcc: ported, ns | SIMD, ns | times as fast | clang: ported, ns | SIMD, ns | times as fast | native: ported, ns | SIMD, ns | times as fast |
|---|---|---|---|---|---|---|---|---|---|---|
| `image/bmp.Row1` | 64 | 67.44 | 38.34 | 1.76 | 71.10 | 18.22 | 3.90 | 212.9 | 121.7 | 1.75 |
| `image/bmp.Row1` | 1024 | 922.3 | 382.9 | 2.41 | 1008 | 221.8 | 4.54 | 3128 | 1840 | 1.70 |
| `image/bmp.Row2` | 64 | 67.22 | 25.35 | 2.65 | 70.79 | 20.60 | 3.44 | 206.5 | 110.4 | 1.87 |
| `image/bmp.Row2` | 1024 | 920.2 | 276.6 | 3.33 | 1008 | 262.5 | 3.84 | 3130 | 1648 | 1.90 |
| `image/bmp.Row4` | 64 | 66.88 | 24.39 | 2.74 | 69.34 | 18.69 | 3.71 | 208.1 | 92.82 | 2.24 |
| `image/bmp.Row4` | 1024 | 919.4 | 287.4 | 3.20 | 1017 | 236.3 | 4.30 | 3159 | 1382 | 2.29 |
| `image/bmp.Row8` | 64 | 66.58 | 18.28 | 3.64 | 69.62 | 11.37 | 6.12 | 213.3 | 66.84 | 3.19 |
| `image/bmp.Row8` | 1024 | 921.8 | 69.82 | 13.20 | 1009 | 76.47 | 13.19 | 3250 | 961.6 | 3.38 |
| `image/bmp.Row24` | 64 | 24.62 | 29.93 | 0.82 | 22.21 | 22.77 | 0.98 | 125.9 | 110.3 | 1.14 |
| `image/bmp.Row24` | 1024 | 326.6 | 230.2 | 1.42 | 325.1 | 85.28 | 3.81 | 1964 | 1501 | 1.31 |
| `image/bmp.Row32` | 64 | 14.58 | 29.06 | 0.50 | 12.48 | 8.974 | 1.39 | 72.43 | 77.34 | 0.94 |
| `image/bmp.Row32` | 1024 | 167.5 | 250.4 | 0.67 | 166.9 | 48.23 | 3.46 | 1080 | 1192 | 0.91 |

### `image/tiff`

Step 75.12 keeps `gray` at 1 and 8 bits per sample and `words` for
16-bit samples, with `grayGeneric` and `wordsGeneric` on tails. The
fax packing trial reversed each group of eight lanes and used the high
bit mask. Keep `highBitsGeneric` alone because native reached 0.90
times the reference speed at 1024 bytes.

Measured on: AMD Ryzen 9 6900HX with Radeon Graphics. Each number is the least of 1 runs of 200ms each. The load average was 0.15 1.03 1.41 at the start and 1.33 1.27 1.48 at the end.

| function | size | gcc: ported, ns | SIMD, ns | times as fast | clang: ported, ns | SIMD, ns | times as fast | native: ported, ns | SIMD, ns | times as fast |
|---|---|---|---|---|---|---|---|---|---|---|
| `image/tiff.Gray1` | 64 | 189.0 | 22.66 | 8.34 | 192.8 | 14.78 | 13.04 | 541.3 | 108.5 | 4.99 |
| `image/tiff.Gray1` | 1024 | 2909 | 283.0 | 10.28 | 2944 | 193.1 | 15.25 | 8228 | 1720 | 4.78 |
| `image/tiff.Gray8` | 64 | 236.0 | 9.820 | 24.03 | 255.9 | 5.283 | 48.44 | 732.5 | 51.43 | 14.24 |
| `image/tiff.Gray8` | 1024 | 3654 | 33.30 | 109.73 | 3877 | 31.05 | 124.86 | 11131 | 740.2 | 15.04 |
| `image/tiff.Words` | 64 | 38.09 | 9.336 | 4.08 | 35.63 | 9.375 | 3.80 | 273.5 | 91.03 | 3.00 |
| `image/tiff.Words` | 1024 | 540.4 | 37.10 | 14.57 | 535.3 | 46.83 | 11.43 | 4334 | 1493 | 2.90 |
| `image/tiff.Fax` | 64 | 20.48 | 21.70 | 0.94 | 10.98 | 7.942 | 1.38 | 120.4 | 111.7 | 1.08 |
| `image/tiff.Fax` | 1024 | 226.6 | 257.3 | 0.88 | 114.3 | 65.49 | 1.75 | 1584 | 1764 | 0.90 |

### `image/webp`

Step 75.11 keeps `extractAlpha` from 64 output bytes with
`extractAlphaGeneric` on tails. The vertical filter `addAboveGeneric`
reached only 1.01 times the scalar speed on 1024 bytes with Clang.
`inverseSubtractGreenGeneric` reached 1.40 times on native. Both stay
scalar. These are the measurements after avoiding empty scalar tails.

Measured on: AMD Ryzen 9 6900HX with Radeon Graphics. Each number is the least of 1 runs of 200ms each. The load average was 0.61 1.00 1.39 at the start and 2.55 1.42 1.53 at the end.

| function | size | gcc: ported, ns | SIMD, ns | times as fast | clang: ported, ns | SIMD, ns | times as fast | native: ported, ns | SIMD, ns | times as fast |
|---|---|---|---|---|---|---|---|---|---|---|
| `image/webp.Alpha` | 64 | 25.32 | 11.23 | 2.25 | 17.23 | 7.558 | 2.28 | 155.2 | 76.77 | 2.02 |
| `image/webp.Alpha` | 1024 | 272.2 | 102.9 | 2.65 | 222.1 | 86.24 | 2.58 | 2380 | 1194 | 1.99 |
| `image/webp.Vertical` | 64 | 22.24 | 10.13 | 2.20 | 16.68 | 4.672 | 3.57 | 176.0 | 54.30 | 3.24 |
| `image/webp.Vertical` | 1024 | 242.6 | 29.67 | 8.18 | 29.92 | 29.72 | 1.01 | 2719 | 838.6 | 3.24 |
| `image/webp.Green` | 64 | 15.87 | 10.84 | 1.46 | 10.69 | 5.586 | 1.91 | 77.76 | 50.97 | 1.53 |
| `image/webp.Green` | 1024 | 160.4 | 30.63 | 5.24 | 127.7 | 28.82 | 4.43 | 1230 | 879.1 | 1.40 |

### `image/color`

- None ("Step 41.4: without a version"): `Palette.Index`, `Palette.Convert` and `Palette.Free` loop over the colors of a palette, each behind an interface; `RGBToYCbCr`, `YCbCrToRGB`, `RGBToCMYK`, `CMYKToRGB`, the methods `RGBA()` of `YCbCr`, `NYCbCrA` and `CMYK`, `ToRGBA` and the other conversions, and `sqDiff` are the arithmetic of one pixel. The rows that use their formulas have versions in `image/draw` and `image/internal/imageutil`.

### `image/color/palette`

- Nothing is a loop: the package is two tables.

### `image/draw`

- Step 75.9 compared `scaleYGeneric` with a four-lane float64 multiply and sum across RGBA. Relative speed (GCC/Clang/native) was 0.59/0.96/0.69 at 64 bytes, 0.42/0.98/0.73 at 128, 0.20/1.01/0.91 at 512, and 0.10/1.03/1.10 at 4096. Ryzen 9 6900HX, 200 ms. Keep the ported loop.

- Versions (step 41.4, the tables): `drawFillOver` (`fillOverRow`), `drawFillSrc` (`fillSrcRow`), `drawCopyOver` (`copyOverRow`), `drawNRGBAOver` (`nrgbaOverRow`), `drawNRGBASrc` (`nrgbaSrcRow`), `drawGray` (`grayRow`), `drawCMYK` (`cmykRow`) and the fill of a `Paletted` image by `DrawMask` (`fillByteRow`); each has its loop as `...RowGeneric` and Go's function as `...Generic` (`drawCopyOverGeneric` for a copy whose source is before the destination in the same image, which takes Go's loop). `q16` is the division by 0xff of the blends.
- Tried and deleted ("Step 41.4: tried and not kept"): `drawGlyphOver`, `drawGrayMaskOver`, `drawRGBAMaskOver`.
- None ("Step 41.4: without a version"): `drawCopySrc` is `copy`; `drawRGBA64ImageMaskOver` and `drawRGBA` read every pixel through an interface; `drawPaletted` searches a palette for each pixel (QUESTIONS 411). `clip`, `processBackward`, `Draw`, `DrawMask`, `clamp` and `sqDiff` are a few numbers.

### `image/gif`

- Versions (step 41.5, the table): `pixelsBelow`, the check of the color indexes of a frame in `readImageDescriptor`, with `maxBelow` as the body with vectors and `pixelsBelowGeneric` as Go's loop.
- None (step 41.5): `uninterlace` copies a row at a time with `copy`; `readColorTable` makes a block for each color of the palette, and `encodeColorTable` and `encoder.writeImageBlock` (the search for a transparent color) call `RGBA` of each color of a palette of 256 at most through an interface; `colorTablesMatch` is `bytes.Equal`, which has its vectors; `blockWriter.WriteByte`, `blockWriter.Write`, `blockReader.ReadByte` and `blockReader.Read` take the bytes of the LZW codes one at a time as `compress/lzw` does (its loops are in that package); `Encode` calls `Palette.Index` and an interface for each pixel of an image that is no `*image.Paletted` (the drawing is `image/draw`); `log2` is a few bits.

### `image/internal/imageutil`

- Versions (step 41.4, the tables): `DrawYCbCr` for the ratios 444, 440, 422 and 420 through `drawYCbCrRows`, `ycbcrRow` and `ycbcrRowHalf`, with `convert16` and `pixels4`, and `ycbcrScalar` for the pixels that do not fill 16; Go's function is `drawYCbCrGeneric`.

### `image/jpeg`

- Versions (step 41.5, the table): `idct` and `fdct` (`idctSIMD`, `fdctSIMD`, with Go's loops as `idctGeneric` and `fdctGeneric`), `dequantize` (`dequantizeSIMD`, `dequantizeGeneric`), `storeBlock` (`storeBlockSIMD`, `storeBlockGeneric`; it is the end of `reconstructBlock`), `grayToY`, `rgbaToYCbCr`, `yCbCrToYCbCr`, `scale` (`scaleSIMD`, `scaleGeneric`), `quantize` (`quantizeSIMD`, `quantizeGeneric`; used by `Encode` for each block), and the rows `rgbRow` (`convertToRGB`), `cmykRow` and `blackRow` (`applyBlack`), with `pack16`.
- Tried and deleted ("Step 41.5: tried and not kept"): `pack16` with `Lookup`, and `idct` and `fdct` with `I32x8`.
- None (step 41.5): the Huffman decoder (`decodeHuffman`, `decodeBit`, `decodeBits`, `receiveExtend`, `ensureNBits`), the bit reader (`fill`, `readByteStuffedByte`, `readByte`), `processSOS`, `refine`, `refineNonZeroes`, `reconstructProgressiveImage`, `findRST`, and the encoder's `emit`, `emitHuff`, `emitHuffRLE` and the loop of `writeBlock`: each step depends on the bits that the one before it took, so they are serial; `toYCbCr` for another type of image calls an interface for each pixel; `makeImg`, `ensureImg`, `processDQT`, `processDHT`, `processSOF`, `readFull`, `ignore`, `huffmanLUT.init`, `writeDQT` and `writeDHT` are loops over a few bytes of a header or tables of at most 256 bytes, once for each image; `div` and `bitCount` are one number.

### `image/png`

- Versions (step 41.5, the table): `filterUp`, `filterSub` (with `subIndex`), `filterPaeth` for pixels of 3, 4, 6 and 8 bytes, `rowTC8`, `rowGA8`, `rowTC16`, `rowGA16` (through `expand`), `rowGray16` and `rowTCA16` (a `copy`), and `rgbaToRGB` (through `shrink`); Go's loops are `filterUpGeneric`, `filterSubGeneric`, `filterPaethGeneric`, `rowTC8Generic` and the other `...Generic` of the rows, and `rgbaToRGBGeneric`. `hasSSSE3` chooses the versions that use `Lookup`.
- Tried and deleted ("Step 41.5: tried and not kept"): `filterAverage` (a version of the pixel in the lanes of 16 bits, 0.8 to 1.06; `filterAverageGeneric` is the function that stays), `filter` of the encoder (the five rows whole, 0.36 to 0.91) and `rgbaToNRGBA` (floats of 32 bits, 0.69 to 1.14 with gcc and natively).
- None ("Step 41.5: without a version"): `cbG1`, `cbG2`, `cbG4` and the palette ones, `cbP1`, `cbP2`, `cbP4` (a loop with a store for each pixel); `useTransparent`; the generic paths of the encoder (a call through an interface for each pixel); `paeth`, `abs` and `abs8` are one number; `crc32` and `adler32` are the versions of `hash/crc32` and `hash/adler32`.

### `internal/bytealg`

- Versions (steps 25.2 and 25.3, the tables): `IndexByte`, `IndexByteString`, `LastIndexByte`, `LastIndexByteString`, `Count`, `CountString`, `Compare`, `CompareString`, `Index`, `IndexString`. The loops with vectors of `bytes` and `strings` are here: `LastIndex`, `LastIndexString`, `IndexAnyOf`, `LastIndexAnyOf`, `IndexInSet`, `SetBits`, `ScanLetters`, `FlipCase`, `IndexNotFold`, `IndexNonASCII`, `WidenASCII`, `SpaceBits`, `CountFields`, `ByteBits`.
- None: `Equal` ("Tried and not kept"), and `compare` which is the runtime's comparison; `IndexRabinKarp`, `LastIndexRabinKarp`, `hashStr` and `hashStrRev` are rolling hashes; `same` compares where the hashes are equal.

### `internal/bytescan`

- `QuotedRun`, `BackquoteRun`, `JSONRun`, `JSONHTMLRun`, `HTMLRun`, `MarkRun`, `SpaceRun`, `QuoteRun`, `UnreservedRun`, `CTLFreeRun`, `PercentRun`: versions (step 25.5, the tables). `XMLRun`, `XMLTextRun`, `XMLDataRun`, `XMLCharRun`, `XMLNameRun`: versions (step 41.3, the tables). `HTMLAttrRun`, `HTMLAttrNormRun`, `HTMLNospaceRun`, `HTMLNospaceNormRun`, `JSStrRun`, `JSStrNormRun`, `JSTmplRun`, `JSRegexpRun`, `CSSRun`, `URLNormRun`, `HTMLNonSpaceRun`, `HTMLSpaceAlnumRun` (the review of M41, the tables of step 41.2) and `TemplateHTMLRun`, `TemplateJSRun` (the review of M41, the tables of step 41.1): versions. `IdentRun`, `LineCommentRun`, `BlockCommentRun`, `RawStringRun`, `StringRun`, `DigitRun`, `HexDigitRun`, `BlankRun`: versions (step 42.1, the tables of "`vare/scanner` (step 42.1)").

### `internal/errjson`

- `write`, `text`, `value`: the strings are written by `jsonwire.AppendString` and `jsonwire.AppendEscaped`, which have versions.
- `float`, `names`, `literal`: none, they look through the digits of a number and the name of a function.

### `internal/filepathlite`

- `localize` looks with `bytealg.IndexByteString`. `replaceStringByte` (`ToSlash`, `FromSlash`) replaces nothing here, since the separator is the slash. `Clean`, `Split`, `Ext`, `Base`: none, they decide at each byte of a path.

### `internal/httpguts`

- `ValidHeaderFieldValue`: a version from 64 bytes on (step 25.10, the tables). `ValidHeaderFieldName` and `ValidHostHeader`: none, a name of a header and of a host is some 20 bytes, below the 64 of the rule.

### `internal/jsonwire`

- `AppendEscaped`, `AppendString`, `AppendPlain`, `Unquote`: versions (step 25.5, the tables).

### `internal/strconv`

- None: these read and write one number, and the rule counts from 64 bytes on. A `uint64` has at most 20 decimal digits and 64 binary ones (`formatBase10`, `formatBits`, `fmtX`, `underscoreOK`, `commonPrefixLenIgnoreCase`), a number of a text is some 20 bytes (`readFloat`, `set`), and the digits that are written are 17 at most (`fmtEFG`, `setDigits`, `trim`, `digitZero`, `prefixIsLessThan`, `Assign`, `RoundedInteger`). `leftShift` and `rightShift` pass a carry from digit to digit.
- `AppendComplex`, `ParseComplex` (step 39.3): none; each writes or reads the two parts of one number with the float functions above.

### `internal/stringslite`

- `IndexByte` and `Index` are `internal/bytealg`; `HasPrefix`, `HasSuffix` the comparison of the runtime; `Clone` is `copy`.

### `io`

- `MultiWriterIn`, `Read` and `Write`: none, a call for each reader or writer. The bytes are moved by `copy`.

### `io/fs`

- `ValidPath`: `utf8.ValidString` has its version; the loop beside it goes from slash to slash through a path.

### `log`

- `formatHeader` writes a few digits.

### `log/slog`

- `needsQuoting`: a version from 64 bytes on (step 25.10, the tables).

### `maps`

- `Keys` and `Values`: none, one entry of the runtime's map at a time.

### `math`

- None: each takes one number, or two or three, and there is no loop over numbers: `Abs`, `Acos`, `Asin`, `Atan`, `Atan2`, `Cbrt`, `Ceil`, `Copysign`, `Cos`, `Dim`, `Erf`, `Erfc`, `Exp`, `Exp2`, `Expm1`, `FMA`, `Float64bits`, `Floor`, `Hypot`, `Log`, `Log10`, `Log1p`, `Max`, `Min`, `Modf`, `Pow`, `Round`, `RoundToEven`, `Signbit`, `Sin`, `Sqrt`, `Tan`, `Trunc`.

### `math/big`

- None. `addVV`, `subVV`, `addVW`, `subVW` and `subMod2NTo` pass a carry from word to word; `addMulVVWW`, `mulAddVWW`, `basicMul`, `basicSqr`, `montgomery`, `divBasic`, `karatsuba` and `divWVW` need products and quotients of 64 bits, which vectors do not have. `lshVU`, `rshVU`, `and`, `andNot`, `or`, `xor`, `cmp` and `trailingZeroBits` were tried ("Step 25.10: tried and not kept"); `clearWords` is the clearing tried there too.
- `setBytes`, `bytesTo`, `itoaTo` and `scan` convert a number once for a text or a key, and most of the time of the text ones is the division by the base. `randomTo` takes a word a call from the generator.

### `math/bits`

- None: each works on one word or two, and what a processor has for them is one instruction, not a vector: `Add*`, `Sub*`, `Mul*`, `Div*`, `LeadingZeros*`, `TrailingZeros*`, `Len*`, `OnesCount*`, `Reverse*`, `ReverseBytes*`, `RotateLeft*`.

### `math/cmplx`

- `tanSeries` (step 39.3): none; the terms of a Taylor series, each of which depends on the one before it, and it stops when they no longer matter. Every other function takes one complex number, or two, and has no loop.

### `math/rand`

- `Seed`, and so `NewSource`: none, tried ("Step 25.10: tried and not kept"). `Uint64` adds two numbers and gives one; `Read` and `read` take the bytes of one such number at a time, so vectors would need numbers made ahead, which Go's source does not have. `Perm` and `Shuffle` swap a pair a turn; `ExpFloat64` and `NormFloat64` give one number.

### `math/rand/v2`

- `Rand.Perm` with four consecutive indices per iteration before the serial `Rand.Shuffle` measured 1.00/0.85/1.04 times the port at 64 bytes, 1.01/0.86/0.99 at 512 and 1.01/0.85/0.99 at 4096 (GCC/Clang/native, Ryzen 9 6900HX, 200 ms). Keep the scalar loop.

### `mime`

- `isToken`, `isTSpecial`, `needsEncoding`, `qDecode`, `writeQString`: none. They read a parameter of a header or an encoded word, which RFC 2047 bounds at 75 bytes; the usual one has some 10.

### `mime/quotedprintable`

- `Write` of the `Writer` (with its `write`): a version for runs of bytes that stay as they are (step 25.10, the tables). `Read` of the `Reader`: none, tried ("Step 25.10: tried and not kept").

### `net/http`

- `wireHead.parse` uses `bytes.IndexByte` and `httpguts.ValidHeaderFieldValue`. `wireKey` checks each short name while tracking case after a hyphen (step 73.8).
- `headerEnd` compares newline masks from 64 unread bytes on and falls back to `headerEndGeneric` for the tail (step 73.7).

- `stringContainsCTLByte` and `hexEscapeNonASCII`: versions from 64 bytes on (step 25.10, the tables). `newlineToSpace` looks with `strings.IndexByte`. `validCookieValueByte` and `validCookiePathByte` are functions that `sanitizeOrWarn` is given and calls for every byte.

### `net/http/cookiejar`

- `encode`: a version from 64 bytes on (`encodeRuns`, step 41.7, the table). `toASCII`: `isASCII` from 64 bytes on. `isIP`, `mayBeIP`, `secureMatch`: `digitsAndDots`, from 16 bytes on.
- `canonicalHost`, `hasPort`, `jarKey`, `defaultPath`, `isLocalhost`, `hasDotSuffix`, `entry.domainMatch`, `entry.pathMatch`, `entry.id`, `Jar.own`, `textBlock.own`, `newCookieList`, `Jar.cookies`, `Jar.setCookies`: none, each is a call of something that has a version (`strings`, `bytealg`, `copy`) or a few comparisons of strings (see "Step 41.7: without a version").

### `internal/hpack`

- `HuffmanEncodeLength`: a version was written, measured and deleted (step 41.8, "`HuffmanEncodeLength` (`internal/hpack`)"): 0.075 to 0.36 times as fast from 32 bytes.
- `AppendHuffmanString`, `huffmanDecode`, `readVarInt`, `readString`, `appendVarInt`, `appendHpackString`, `searchTable`, `staticSearch`: none, each for its reason (see "Step 41.8: without a version").

### `net/http/internal/httpsfv`

- `consumeString`: a version from 16 bytes (`bytescan.QuotedRun`, step 41.8, the table).
- `consumeToken`, `consumeKey`, `consumeByteSequence`, `consumeDisplayString`, `consumeIntegerOrDecimal`, `countLeftWhitespace`, `decOctetHex`, `ParseByteSequence`, `ParseDisplayString`: none (see "Step 41.8: without a version").

### `net/http/internal/httpcommon`

- `isASCIIPrint`: a version from 32 bytes (`printPrefix16`). `lowerView`: a version from 32 bytes (`lowerPrint16`). Both in the table of step 41.8.
- `asciiEqualFold`, `asciiToLower`, `LowerHeader`, `searchHeaders`, `formatInt`, `commaSeparatedTrailers`, `shouldSendReqContentLength`, `NewServerRequest`: none (`asciiToLower` and `LowerHeader` call `isASCIIPrint` and `strings.ToLower`; the others are in "Step 41.8: without a version").

### `net/http/internal/http2`

- `isASCIIPrint` (with `printPrefix16`), `validWireHeaderFieldName` (with `validWire16`), `asciiEqualFold` (with `equalFold16`), `allZero` (with `allZero16`): versions, in the table of step 41.8.
- `asciiToLower`, `readByte`, `readUint32`, `Read`, `Write`, `write`, `writeHeader`, `encodeHeaders`, `encodeRequestHeaders`, `encodeTrailers`, `writeChunk`, `writeDataFromHandler`, `startWriteDataPadded`, `writeRequestBody`, `foreachHeaderElement`, `canonicalHeader`, `checkValidHTTP2RequestHeaders`, `describeBadHeaders`, `HasDuplicates`, `checkFrameOrder`, `isConnectionCloseRequest`, `authorityAddr`, `handleResponse`, `newWriterAndRequestNoBody`: none (see "Step 41.8: without a version").

### `net/http/internal`

- `match` of `textSig`: a version from 256 bytes on (step 25.10, the tables). The other signatures compare a few bytes.

### `net/http/internal/ascii`

- `EqualFold`, `Is`, `IsPrint`: none, they read a token of `net/http`, a few bytes.

### `net/textproto`

- `Read` of the `DotReader` and `Write` of the `DotWriter`: versions for long lines (step 25.10, the tables). `validHeaderValueByte` over a value: a version from 128 bytes on. `isHeaderKey` and `isCanonical`: none, a key of a header is some 15 bytes.

### `net/url`

- `escape`, `unescape`, `validEncoded`, `validUserinfo`, `stringContainsCTLByte`: versions (step 25.5, the tables).

### `os`

- `cpath` and `rootCpath`: none, they look for a zero byte in the name of a file, a few dozen bytes, before a call of the system (101 ns natively and 12 ns through C for a name of 15 bytes, beside 3795 ns for the call, step 41.10).
- `splitPathInRoot` (step 41.10): none, measured: it cuts a name at its slashes, 1003 ns natively and 173 ns through gcc `-release` for `a/b/c/d/e/f/g/h`, with the block of parts that it takes from the heap, where the `openat` that each part needs takes 3795 ns; the parts are 1 to 8 bytes, where a call of `IndexByte` costs more than the loop. No vector version was written, so none was deleted. `equalParts` and `joinParts` work on a few parts, `Getwd` and `RemoveAll` on the entries of a directory (a call of the system for each): none.

### `os/signal`

- none: the package has no loop over bytes or numbers whose work a vector would do (step 41.6). The signals of a burst are bits of three words, taken with three exchanges, and the loops over the 65 numbers of signals test single bits.

### `path`

- `Split`, `Base` and `Match` look with `bytealg`. `Clean` and `Ext`: none, they decide at each byte of a path.

### `path/filepath`

- `Rel`, `Match` and `hasMeta` use `bytealg` and `strings`, and walk the rest of a path or a pattern with a decision at each byte.

### `reflect`

- `Lookup` (of `StructTag`): none. It scans the bytes of a tag for a space, a colon and a quote, and a tag is a few words: a version would be below the 64 bytes of the rule. `implements` and `FieldByNameFunc`: none. They compare the lists of the methods and of the fields of a type, which are a few names, one after the other.
- `isZero` (of `Value.IsZero`, for an array of numbers that have no padding, a loop over the bytes in Go): it is `bytealg.Count(b, 0) == len(b)`, the function that has the vectors, so no copy of it is written and the test of a 16 MB array reads it (step 40.3). The rest of value.go and map.go that reads decides once for each value, or calls for each element (Equal of an array, IsZero of an array of floats, whose zero has two patterns).
- Setting and making (step 40.4): `Copy`, `Append`, `AppendSlice`, `Clear`, `Grow` and `SetZero` move or zero a block with `mem.Copy` and `mem.Zero`, which have the vectors, so no copy of them is written. `DeepEqual` (`deepValueEqual`) of two `[]byte` is `bytealg.Equal`; the other slices of numbers are compared one element after the other (`Index` and `Int` of each), where a vector compare would be a function of its own that this step does not measure. `Swapper` (`swapBytes`) swaps a word at a time when it can: an element is a few words, and vectors would not pay for it (below the 64 bytes of the rule). `Convert` of a number is one operation.
- Calling (step 40.5): none. A call moves one word for each argument (the assembly of `std/runtime/call_amd64.s` copies the words that go to the stack in a loop of a few words, and the C functions of the signatures one word at a time), and a vector argument is passed by its address. A version with vectors would not pay for it.

### `regexp`

- `QuoteMeta` (with `special`): a version of its first search from 128 bytes on (step 25.10, the tables). `index` is `strings.Index` and `bytes.Index`. The clearing in `reset`: none, the loop that `sync.clearBytes` is ("Step 25.10: tried and not kept").

### `regexp/syntax`

- `checkUTF8` asks `utf8.ValidString` first. `MatchRunePos` searches 4 ranges one after the other, 32 bytes, and more by halves. `Equal` is `slices.Equal`. `appendRange`, `cleanClass`, `negateClass`: each range depends on the one before. `isCanonicalName` compares a short name.

### `slices`

- Versions for elements of 1 byte (step 25.7, the tables): `Index`, `Contains`, `Equal`, `Compare`, `IsSorted`, `Compact`, `Reverse`. None ("Step 25.7: tried and not kept"): `Min`, `Max`, `Sort`, and wider elements. `Repeat`, `Insert`, `Delete`, `Replace` and `Clone` are `copy`; `BinarySearch` looks at one element a step; `IndexFunc`, `SortFunc` and `CompactFunc` call a function of the program for each.

### `sort`

- `Ints`, `Float64s`, `Strings`: `slices.Sort`. `insertionSort` calls a method or a function for every comparison. None.

### `strconv`

- Versions (step 25.5, the tables): `appendQuotedWith`, under `Quote`, `AppendQuote`, `QuoteToASCII` and `QuoteToGraphic`; `CanBackquote`; `unquote`, under `Unquote` and `QuotedPrefix`. `index` and `contains` are `bytealg`.
- None ("Step 25.5: tried and not kept"): `unquoteChar`, and `bsearch` under `IsPrint` and `IsGraphic`.

### `strings`

- Versions (steps 25.2 to 25.4, the tables): `IndexByte`, `LastIndexByte`, `Count`, `Compare`, `Index`, `LastIndex`, `IndexAny`, `ContainsAny`, `LastIndexAny`, `Split`, `SplitN`, `SplitAfter`, `SplitAfterN`, `Fields`, `ToUpper`, `ToLower`, `ToTitle`, `EqualFold`, `ToValidUTF8`, and `WriteString` of two kinds of `Replacer`; `Contains`, `Cut`, `CutLast` and `Replace` through these.
- `HasPrefix`, `HasSuffix`, `CutPrefix`, `CutSuffix`, `TrimPrefix` and `TrimSuffix` are the comparison of the runtime. None, with numbers in "Tried and not kept": `Trim`, `TrimLeft`, `TrimRight`, `TrimSpace`, `IndexRune` of `utf8.RuneError`, `Runes`, `next` of `stringFinder`. None, "Without a version": `Map`, `ToUpperSpecial`, `ToLowerSpecial`, `ToTitleSpecial`, `IndexFunc`, `LastIndexFunc`, `ContainsFunc`, `FieldsFunc`, `TrimFunc`, `TrimLeftFunc`, `TrimRightFunc`.
- `Repeat`, `Join`, `Concat`, `Clone`, `Bytes` and `FromBytes` are `copy`.

### `sync`

- `move` and `clearBytes` of a channel: none, tried ("Step 25.10: tried and not kept").

### `testing/quick`

- None (step 40.6). `sizedValue` makes the elements of one value, at most 49 of them, each by a call that draws random numbers and sets a `Value`; `Check` and `CheckEqual` call the function under test once for each iteration. Nothing is a loop over many bytes or numbers that a vector could do at once.

### `text/tabwriter`

- `split`, the body of `Write`: a version for the rest of a long cell (step 25.10, the tables). The cell is copied by `append`, and `updateWidth` counts it with `utf8.RuneCount`.

### `text/template`

- Versions (step 41.1, written in the review of M41; the tables of "`text/template` (step 41.1)"): `HTMLEscape` (and `HTMLEscapeString`, which calls it when there is a byte to escape), `JSEscape`, and `JSEscapeString` (`jsIsPlain`: whether any byte is special at all). The check of `HTMLEscapeString` for a byte to escape is `strings.ContainsAny`, which has its version; a version of that check with `TemplateHTMLRun` was written, measured and deleted ("Step 41.1: tried and not kept"). `URLQueryEscaper` is `url.QueryEscape`, which has its own version (step 25.5). The evaluation of a template is a walk of a tree and the calls of functions through `reflect`: no loop over bytes or numbers.

### `text/template/parse`

- None (step 41.1). The lexer's loops look at one rune at a time and branch on it (`lexSpace`, `lexIdentifier`, `lexFieldOrVariable`, `scanNumber` with `accept` and `acceptRun`, `lexChar`, `lexQuote`, `lexRawQuote`); `lexText`, `lexComment` and `ignore` look for a delimiter with `strings.Index` and count lines with `strings.Count`, which have their versions.

### `syscall`

`putRights` and `getRights` convert four descriptors at a time starting at
64 payload bytes. Short messages use the ported loop. Step 74.5 measured
both directions with `scripts/bench-simd.sh -benchtime 200ms std/syscall`.

Measured on: AMD Ryzen 9 6900HX with Radeon Graphics. Each number is the least of 1 runs of 200ms each. The load average was 0.28 0.65 1.67 at the start and 0.39 0.67 1.66 at the end.

| function | size | gcc: ported, ns | SIMD, ns | times as fast | clang: ported, ns | SIMD, ns | times as fast | native: ported, ns | SIMD, ns | times as fast |
|---|---|---|---|---|---|---|---|---|---|---|
| `syscall.PutRights` | 64 | 125.3 | 23.55 | 5.32 | 114.0 | 7.365 | 15.48 | 135.1 | 57.72 | 2.34 |
| `syscall.PutRights` | 512 | 936.7 | 50.41 | 18.58 | 880.6 | 33.55 | 26.25 | 1015 | 388.2 | 2.61 |
| `syscall.GetRights` | 64 | 123.2 | 22.62 | 5.45 | 112.2 | 8.369 | 13.41 | 131.0 | 52.72 | 2.48 |
| `syscall.GetRights` | 512 | 901.6 | 50.37 | 17.90 | 906.6 | 40.22 | 22.54 | 948.2 | 331.9 | 2.86 |

### `time`

- `byteString` looks with `bytealg.IndexByte`.

### `unicode`

- `is16` and `is32`, behind `Is`, `In`, `IsOneOf` and the `Is...` questions: none, tried ("Step 25.10: tried and not kept"). `IsUpper`, `IsLower`, `IsLetter`, `IsDigit`, `IsNumber`, `IsSpace`, `IsControl`, `IsPunct`, `IsSymbol`, `IsMark`, `IsGraphic` and `IsPrint` read one byte of a table for a rune of Latin-1.
- `lookupCaseRange`, under `To`, `ToUpper`, `ToLower` and `ToTitle`, and `SimpleFold` search a table by halves.

### `unicode/bidi`

`paragraphSize` skips 16 printable ASCII bytes at a time for inputs of
64 bytes or more, then resumes the generic UTF-8 scan at a rune boundary.
`Paragraph.SetStringIn`, `Run.Bytes` and `AppendReverse` process variable-width
sequences. `reverse` uses each rune's bracket property. `firstStrong`,
`explicitLevels`, `resolve`, `sequence` and `paired` follow isolate links
or depend on preceding direction and nesting. `Paragraph.order` writes
variable-length run records. `Paragraph.RunAt` uses binary search.
The step 75.5 measurements below cover the ASCII scan alone.

Measured on: AMD Ryzen 9 6900HX with Radeon Graphics. Each number is the least of 1 runs of 200ms each. The load average was 2.16 1.38 1.84 at the start and 1.98 1.37 1.83 at the end.

| function | size | gcc: ported, ns | SIMD, ns | times as fast | clang: ported, ns | SIMD, ns | times as fast | native: ported, ns | SIMD, ns | times as fast |
|---|---|---|---|---|---|---|---|---|---|---|
| `unicode/bidi.ParagraphSize` | 64 | 248.3 | 3.394 | 73.16 | 262.5 | 3.945 | 66.54 | 934.1 | 19.58 | 47.71 |
| `unicode/bidi.ParagraphSize` | 512 | 1942 | 14.10 | 137.73 | 2046 | 15.61 | 131.07 | 7358 | 71.74 | 102.56 |
| `unicode/bidi.ParagraphSize` | 4096 | 15637 | 108.4 | 144.25 | 16315 | 129.2 | 126.28 | 58882 | 440.6 | 133.64 |

### `unicode/utf16`

- `Encode`, `Decode`: versions (step 25.4, the tables). `EncodeRune`, `DecodeRune`, `AppendRune`, `RuneLen`, `IsSurrogate` look at one rune.

### `unicode/utf8`

- `Valid`, `ValidString`, `RuneCount`, `RuneCountInString`: versions (step 25.4, the tables). `DecodeLastRune` and `DecodeLastRuneInString` go back at most 4 bytes; `FullRune`, `DecodeRune`, `EncodeRune`, `AppendRune`, `RuneLen`, `RuneStart`, `ValidRune` look at one rune.

### `vare/ast`

- Version (step 42.2, "`vare/ast` and `vare/parser` (step 42.2)"): `writeIndent`, from 64 bytes of indentation, against `writeIndentGeneric`, the loop of the port; `Dump` and `DumpPositions` write the indentation of each line with it.
- None: `writeInt` (the digits of a line and a column, up to six), `writeFirstLine` (one `strings.IndexByte`, which has a version), `write` and `writeStep` (a few strings, a copy for each), `describe` (a `switch`), `children`, `addIdents`, `addExprs`, `addStmts` and `addDirectives` (a loop over a list of pointers that appends each: nothing to compute on the elements, and a list has a few), `Walk` and `Inspect` (a recursion), `Clone`, `cloneNode` and `cloneSlice` (the copy of a list of pointers is a call for each element, which allocates), `FieldList.NumFields` (a sum over the length of lists of names, behind pointers), `Pos`, `End` and `(*File).End` (single reads).

### `vare/printer`

- Versions (step 42.3, "`vare/printer` (step 42.3)"): `breaks` against `breaksGeneric`, from 256 bytes (`writeString` asks it for every token, comment and literal that it writes, and has no loop of its own now), and `hasBreak` against `hasBreakGeneric`, from 256 bytes, which asks `bytes.IndexByte` twice and has the same shape (it has no pair of its own: the question that it asks is the first half of the one that `breaks` answers).
- None: `writeIndent` (the tabs of a line: a line has a few levels, and the loop appends one byte for each), `writeByte` (one byte repeated at most twice), `isBlank`, `commonPrefix`, `trimRight` and `stripCommonPrefix` (the lines of a `/*` comment, a few bytes of white space at the start of each), `identListSize` (the runes of the names of one field, 30 at most), `Write` (the state machine of the trimmer, which decides for each byte where it is and passes runs on; the runs are the text of tokens, which is short), `exprList`, `parameters`, `fieldList` and `stmtList` (loops over the nodes of a list, each printed by a call), `keepTypeColumn` and `walkBinary` (loops over specs and over the operands of an expression), `lineComment`, `withDirectives`, `appendAll` and `commentBetween` (a binary search or a loop over comment groups), `SortImports` and `lineStarts` (the imports of a file, a few dozen, and one pass over the bytes of the file for the table of its lines, once, for a file that has a block of imports to sort: the table of `scanner.File` has vectors but is not exported), `normalizedNumber` (the text of one literal), `log2ish` and `exp2ish` (one number).

### `vare/parser`

- None: `consumeComment` (the newlines of a block comment are counted by `strings.Count`, which has a version), `directive` (`strings.Cut` and `strings.TrimSpace` of one comment), `isLitName` (the digits of `func1`, at most a few bytes), `parseIdentList`, `parseExprList`, `parseTagList`, `parseParameterList`, `parseStmtList` and `skipStmt` (loops over tokens, each entry parsed one at a time), `advance` (a loop over tokens that stops at a set), `listGoesOn` and `atComma` (a comparison), `metaPairs` and `hasPair` (the arguments of a `fail` or a `grow`, a few), `appendTo` and `grown` (the growth of a list: the copy is the `Resize` of the allocator, a `memmove`), `reportTypeGuards` and `dropTypeGuard` (a list of the guards that were not taken out, nearly always empty) and `unparen` (nested parentheses).

### `vare/scanner`

- Versions (step 42.1, the tables of "`vare/scanner` (step 42.1)"): `Lexer.scanIdentifier` (`bytescan.IdentRun`), `Lexer.skipWhitespace` (`bytescan.SpaceRun`, `bytescan.BlankRun`), `Lexer.scanComment` (`bytescan.LineCommentRun`, `bytescan.BlockCommentRun`), `Lexer.scanString` (`bytescan.StringRun`), `Lexer.scanRawString` (`bytescan.RawStringRun`), `Lexer.digits` with `Lexer.skipDigits` (`bytescan.DigitRun`, `bytescan.HexDigitRun`, and `bytes.Count` for the separators that were skipped), `File.lineStarts` with `File.lineStartsVectors` (from 512 bytes). Each asks for the rest of a run after 16 characters of it.
- None: `Lexer.scanRune`, `Lexer.scanNumber`, `invalidSep`, `Lexer.scanEscape`, `Lexer.startsLine`, `Lexer.commentsEndLine`, `Lexer.next`, `Lexer.switch2`, `Lexer.switch3`, `Lexer.switch4`, `Lexer.Next`, `Diagnostics.Sort`, `Diagnostics.Print`, `File.position`, `Set.File` and `ReadFile`: the reasons are in "Step 42.1: without a version" above.

### `testing/fuzzhost`

- None (step 42.11; "Step 42.11: without a version" above): `Marshal`, `Unmarshal`, `parseValue` and `corpusFiles`. Of the other code of the step, which is no port: `mutateBytes`, `splice`, `randomBytes` and `shrinkBytes` of `tools/fuzz`, `readFull`, `hexInto` and `escape` of `testing`, and `runtime.CoverReached`, the one that could have a version for M25.

### `vare/doc`

- None (step 42.10; "Step 42.10: without a version" above): `Text` (the lines of one comment), `exportedFields` and `baseName` (the fields and the nodes of one declaration), `hasPrefix` (two prefixes), `Names` and `Has` (the names of one package).

### `vare/mod`

- None (step 44.2; "Step 44.2: without a version" above): `parseInt`, `parsePrerelease`, `isBadNum`, `isNum`, `compareInt`, `comparePrerelease`, `nextIdent`, `ValidPath`, `validName`, `validHash`, `File.Format`, `Sum.Format`, `put`, `appendString`, `collect` and `HashDir`.

### `vare/routes`

- None (step 42.8; "Step 42.8: without a version" above): `hasString` (a list of a few tags), `shape` (a few bytes for each parameter of a type), `unparen` and `isName` (one node), `stepName` and `isGeneric` (the receiver of one declaration), `searchBudget` (two multiplications); the loops of the package go over the nodes of a graph, a pointer and a lookup in a map at a time.

### `vare/token`

- None: `Lookup` compares a text with 28 constants (a `switch`), and `Keywords` and `Operators` make a list of 28 and 48 numbers once for each call.

### `vare/load`

- None (step 42.7, part C; "Step 42.7, part C: without a version" above; `listDir` of step 42.9 is one more of the loops over the entries of a directory): `validImportPath` (the characters of an import path: a name has a few dozen bytes), `modulePath` (the lines of a `vare.mod` of a few lines), `readEndings` and `Target.wants` (the last words of a file name against eleven endings), `Target.belongs` (it looks for the line `//vare:build` with `bytes.Contains`, which has a version), `buildLines` and `exprParser` (the comments at the head of a file and the characters of one line), `loader.sources`, `parseStd` and `listDir` (the entries of a directory, one system call at a time), `internalRule` (the elements of an import path), `Package.TypeLines` (the nodes of a tree, and a sort of positions with `sort.SliceStable`, the library's), `cycle` and `display` (one line of text each).

### `vare/types`

- None (step 42.5, part A; "Step 42.5, part A: without a version" above): `writeType`, `writeIdentityKey`, `identical` and `Sizeof` go over the nodes of a type, a pointer at a time; `Scope.Names` goes over the names of a table and sorts them (`sort.Strings`, the library's); `ExprString` goes over a tree; `basicSize`, `roundUp` and `Offsetsof` go over the few fields of a struct.
- None (step 42.5, part B): `collectObjects`, `packageObjects`, `objDecl`, `typInternal`, `structType`, `collectParams`, `validType`, `isComparable` and `initOrder` go over the declarations, the fields and the nodes of a type, a pointer and a lookup in a map at a time; `isHeader` and `isCName` over the few bytes of a name; `representableConst` over the words of one constant. A loop of the checker is a loop over a tree or a table, never over a run of bytes or numbers.
- None (step 42.6, part A; "Step 42.6, part A: without a version" above): `binary`, `comparison`, `shift`, `matchTypes`, `implicitTypeAndValue`, `updateExprType`, `compositeLit`, `indexedElts`, `structLit`, `mapLit`, `callFunc`, `argList`, `exprList`, `defaultArgs`, `builtinCall`, `lookupMember`, `namedStep`, `routeStep`, `commaOk`, `takeError` and `errlife` go over an expression, its operands, the elements of a literal or the arguments of a call, one at a time, with a lookup in a table or a list of a few elements at each.
- None (step 42.6, part B; "Step 42.6, part B: without a version" above): `stmtList`, `stmt`, `switchStmt`, `caseValues`, `typeSwitchStmt`, `caseTypes`, `isTerminatingList`, `hasBreakList`, `usage`, `collectUnused`, `branchStmt`, `labeledStmt`, `returnStmt`, `failStmt`, `growStmt`, `metaPairs`, `funcLit`, `returnedClosures` and `returnedInterface` go over the statements of a body, the cases of a switch, the variables of a scope or the pairs of one statement.
- None (step 42.7, part A; "Step 42.7, part A: without a version" above): `addMethod`, `receiver`, `resolveMethods`, `methodSelector` (the methods of a package and one selector), `implements`, `missingMethod`, `interfaceMethods`, `Implements`, `LookupMethod` (the methods of an interface or of a type: a name against a name), `importDecl`, `importConflicts`, `unusedImports` and `qualified` (the imports of a package and one name of one), `cpuDecl`, `externDecl`, `exportDecl`, `callerDecl`, `funcAddr`, `parseCPU` and `knownCPU` (the words of one directive: at most a dozen names), `ExportedMethods`, `MethodSet` and `WithReceiver` (the methods of one type, sorted: the lists are a few elements).
- None (step 42.7, part B; "Step 42.7, part B: without a version" above): `genericDecl`, `instanceName`, `typeArgsString`, `genericTypeDecl`, `genericReceiver`, `markImports`, `typeArgs`, `genericTypeOf`, `instanceType`, `typeInstance`, `instanceMethods`, `useMethod`, `useMethods`, `instantiate`, `instanceOf`, `genericBody`, `inInstance`, `tooDeep`, `inferRest` (the declarations and the uses of a generic function or type, one at a time: a list of the few type parameters and arguments), `genericCall`, `paramsOfDecl`, `infer`, `untypedRank`, `bind`, `unify`, `core`, `coreOf`, `allKnown` and `typeOf` of the inference (a type expression laid over a type: a walk over a few nodes), `union`, `unionParts`, `inUnion`, `notInUnion`, `constraintType`, `satisfies` and `unsatisfied` (the terms of a constraint: a few), `newVectors`, `vectorNamed`, `vectorOf`, `resized`, `methodOp`, `vectorMethod`, `convertsTo`, `conversionMethod`, `maskMethod`, `declareVectors` (the 20 vector types and the 8 masks of the package `simd`, once, and the name of a method), `needsFeature`, `choice`, `vectorSelector`, `vectorCall`, `permuteIndex`, `vectorPair`, `vectorLit`, `vectorUnary`, `vectorBinary` and `vectorMethodOf` (the check of an operation on a vector: a few operands; a vector of the program is a type of the checker, not data).

### `vare/types/internal/constant`

- None (step 42.5, part A): `Bytes` and `MakeFromBytes` go over the words of an integer, one byte of a word at a time, at most a few words; `stringVal.string` is one `strings.Join`, which has a version; the arithmetic is that of `math/big`, which has its own.
