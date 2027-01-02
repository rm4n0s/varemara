# `crypto/internal/subtle`, ported

Source: Go 1.27.3, `reference/go/src/crypto/internal/fips140/subtle` (`constant_time.go`, `xor.go`, `xor_generic.go`, and the test `constant_time_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

Ported from audited code; this port itself has not been audited.

The functions of `crypto/subtle` that work on slices, and `ConstantTimeLessOrEqBytes`, which is only here. Only the packages of the library can import it. `std/crypto/subtle/PORT.md` says what is constant in time, what changed in `XORBytes`, and has the list for SIMD.

## Changed

- `XORBytes` calls `xorBytesVector` for long slices and `xorBytesGeneric` otherwise, where Go calls `xorBytes`, which is assembly or generic by the processor.
- `xorBytesGeneric` takes the three slices, and Go's `xorBytes` the addresses of their first bytes, for its assembly. It takes words one after the other where Go makes slices of words.
- The two buffers of 8 bytes in `ConstantTimeLessOrEqBytes` are arrays, so it takes no memory.

On Linux amd64, `HasADXAndBMI2` gates the X25519 and P-256 assembly.
The Varemara probe checks CPUID leaf availability before reading both
bits in leaf 7, subleaf 0. The feature check also honors `cpu.Hide`
for BMI2. This check is independent of the data being processed.

## Left out

`supportsUnaligned`: a pointer to a word is at a multiple of its size here (SPEC §7.1). `xor_asm.go` and the assembly.

## Errors and their tags

None. The panics are those of `crypto/subtle`.

## Memory

No function takes memory.

## SIMD

See `std/crypto/subtle/PORT.md`. `simd_test.vare`, written for Varemara, compares each version with the ported code.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `constant_time_test.go` | 1 | 1 | |
