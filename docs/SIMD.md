# SIMD in the library

The functions of the library that have a SIMD version ([SPEC §17.4](SPEC.md)), each measured against the code that was ported from Go, with gcc, clang and the native backend. `scripts/bench-simd.sh` writes the table.

A SIMD version stays only when it is at least 1.5 times as fast as the ported code from 64 bytes on, and not slower below. What was tried and did not get there is listed under the table, with its numbers.

There is none yet: the vectors come with milestone M24, and the first functions with step 25.2.
