# `crypto/internal/bigmod`, ported

Source: Go 1.27.3, `reference/go/src/crypto/internal/fips140/bigmod` (`nat.go`, the test `nat_test.go` and its file `testdata/mod_inv_tests.txt`), BSD 3-Clause, see `third_party/go/LICENSE`.

Ported from audited code; this port itself has not been audited.

Numbers (`Nat`) and moduli (`Modulus`) for the packages under `crypto`: arithmetic modulo a number that takes the same time for every value of the same size. `crypto/internal/rsa` is made of it, and ECDSA will be. Every exported name of Go's package is here, with its name.

	m := try bigmod.NewModulus(modulus)
	defer m.Free()
	var x, y bigmod.Nat
	defer x.Free()
	defer y.Free()
	try x.SetBytes(text, &m)
	y.Exp(&x, exponent, &m)
	out := y.Bytes(&m)
	defer free(out)

## Constant time

What Go's comments promise, the source keeps: a function leaks the number of limbs of its numbers, and a `Modulus` the number of its bits. `Nat.Exp` leaks the length of the exponent, and not its value. The functions whose names end in `VarTime`, and `NewModulus` for an even number, leak more, as their comments say. There is no branch and no index that depends on the value of a number in the others: a choice is a mask, and a table is read from end to end.

It is not promised for what a C compiler makes of it (SPEC §16.5 says what is done about that). The machine code that gcc 16 and clang make of `addMulVVW`, `assign`, `addIf`, `subIf`, `cmpGeq`, `Equal`, `montgomeryMul`, `shiftIn` and `Exp` with `-O1` was read for this step: every conditional jump in it is the end of a loop, the check of a length, or a question about a size. gcc makes a `cmov` of the mask in `shiftIn`, which takes the same time for both answers. The multiplication of 64 bits takes the same time for every value on the processors that Varemara knows.

## Changed

| Go | Here | Why |
|---|---|---|
| `func NewNat() *Nat` | `func NewNat(a mem.Allocator = context.allocator) Nat` | a value that owns its limbs, as a `big.Int`; the zero value is a `Nat` too |
| `func NewModulus(b []byte) (*Modulus, error)` | `func NewModulus(b []byte, a mem.Allocator = context.allocator) Modulus cant` | the same |
| `func NewModulusProduct(a, b []byte) (*Modulus, error)` | `func NewModulusProduct(a, b []byte, al mem.Allocator = context.allocator) Modulus cant` | the same |
| `func (m *Modulus) Nat() *Nat` | `func (m *Modulus) Nat(a mem.Allocator = context.allocator) Nat` | the same |
| `func (x *Nat) Bytes(m *Modulus) []byte` | `func (x *Nat) Bytes(m *Modulus, a mem.Allocator = context.allocator) []byte` | new memory |
| `SetBytes`, `SetOverflowingBytes`, `GCDVarTime` return `(*Nat, error)` | `*Nat cant ...` | SPEC §17.1 |
| | `func (x *Nat) Free()`, `func (m *Modulus) Free()` | new: they give the limbs back |

- **No memory for a result that is needed for a moment.** Go subtracts the modulus from a copy and keeps the one or the other (`assign`). Here the carry says first which one it is, and then the modulus or zero is subtracted (`subIf`, and `addIf` for the other direction): two passes in place of three, and no copy. `IsMinusOne` compares x + 1 with the modulus.
- **What is needed for longer** is an array of the function for numbers of up to 2048 bits, as in Go, and a block of `context.allocator` for larger ones, which is freed before the function returns. The table of `Exp` is one block of 16 numbers, where Go has 16 arrays on the stack. Nothing comes from `context.temp`, where a secret would stay until the program empties it.
- **`addMulVVW` has the bodies of `bits.Mul` and `bits.Add`** in place of the calls. Natively that is four times as fast, since a call is most of the time there.
- **One loop for every size.** Go's `montgomeryMul` and `Mul` have three more copies of the loop, for 1024, 1536 and 2048 bits, which call `addMulVVW1024` and its sisters: these are assembly. Without assembly they are `addMulVVW` with a constant length (`nat_noasm.go`), which gives the same.

## Left out

- `nat_noasm.go` and `nat_asm.go` with `addMulVVW1024`, `addMulVVW1536`, `addMulVVW2048` (none of them is exported): see above.

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `input overflows the modulus` | the tag `OverflowsModulus` of `Nat.SetBytes` | |
| `input overflows the modulus size` | the tag `OverflowsSize` of `Nat.SetOverflowingBytes`, and `OverflowsModulus` of `Nat.SetBytes` | |
| `modulus must be > 1` | the tag `TooSmall` of `newModulus`, through `NewModulus` and `NewModulusProduct` | |
| `extendedGCD: a or m is zero` | the tag `Zero` of `extendedGCD`, through `Nat.GCDVarTime` | |
| `extendedGCD: both a and m are even` | the tag `BothEven` of `extendedGCD`, through `Nat.GCDVarTime` | |

The panics have Go's texts.

## Memory

- A `Nat` owns one block, its limbs, from the allocator of `NewNat`, or, for one that started as the zero value, from the `context.allocator` of the call that first needed memory. It takes a block when it gets its size, and another one only when it gets larger. `Nat.Free` gives it back. A `Nat` that is assigned (`y = x`) is no copy.
- A `Modulus` owns two blocks (one for an even number), and `Modulus.Free` gives them back. It is only read once it is made, so several threads can use one.
- `Nat.Bytes(m, a)` allocates one block of `a`, freed with `free(b, a)`.
- `Nat.Bits` does not allocate: it returns a view of the limbs.
- `Nat.Exp` takes one block of `context.allocator` while it runs, `InverseVarTime` and `GCDVarTime` six, and the others none for numbers of up to 2048 bits (`TestNoMemory`).

Free zeroes nothing, here as in Go: a secret stays in freed memory until something else is written there.

## SIMD

Go has assembly for the package on every processor: `nat_386.s`, `nat_amd64.s`, `nat_arm.s`, `nat_arm64.s`, `nat_loong64.s`, `nat_ppc64x.s`, `nat_riscv64.s`, `nat_s390x.s`, and `nat_wasm.go`. That for amd64 (`_asm/nat_amd64_asm.go` writes it) has no vectors: it unrolls the loop and uses `MULX`, `ADCX` and `ADOX`.

- `addMulVVW`: nearly all of the time of RSA. One `mul` for the product of two words, which a backend could write for `bits.Mul64`, gives four times the speed with no vectors at all. With AVX-512 IFMA (`VPMADD52LUQ`, `VPMADD52HUQ`) eight products are made at once, with limbs of 52 bits.
- `montgomeryMul`: with the limbs in a form of their own (52 bits with IFMA, 28 bits in lanes of 64 without it) the carries are passed on only at the end, so the loop over the rows is vectors too.
- `assign`, and the choice from the table in `Exp`: a mask over the limbs, 4 or 8 at a time.
- `Equal`, `IsZero`, `IsOne`, `IsMinusOne`: the xor of two numbers, and one question at the end.
- `add`, `sub`, `addIf`, `subIf`, `cmpGeq`, `rshift1`, `ShiftRightVarTime`: the carry goes from word to word, as in `math/big`.
- `shiftIn`: 64 rounds of a doubling and a subtraction; a Barrett reduction would serve `Mod` better than vectors.
- `setBytes`, `Bytes`: the bytes of each limb in the other order.

What became of each is in `docs/SIMD.md`, "Every function of the PORT.md files".

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `nat_test.go` | 20, 7 benchmarks | 19 | `TestAddMulVVWSized`, which compares the assembly; the benchmarks: `varemara test` has none yet |

`TestInverse` reads Go's file of vectors. The random numbers of `testing/quick` are made by `cryptotest.Rand`.

Added in `varemara_test.vare`: `TestAgainstBig` (every function against `math/big`, for moduli of 1 to 289 bytes, odd and even), `TestSmall` (every pair of numbers below 24), `TestModSizes` (sizes around the arrays on the stack), `TestErrors`, `TestNewModulusProduct`, `TestAllocators`, `TestNoMemory`.
