# `math/big`, ported

Source: Go 1.27.3, `reference/go/src/math/big` (`arith.go`, `arith_decl_pure.go`, `nat.go`, `natmul.go`, `natdiv.go`, `natconv.go`, `int.go`, `intconv.go`, `intmarsh.go`, `prime.go`, `rat.go`, `ratconv.go`, `ratmarsh.go`, `doc.go`, from `float.go` the types `RoundingMode` and `Accuracy` with their constants, `accuracy_string.go`, `roundingmode_string.go`, and the tests that the table at the end names), BSD 3-Clause, see `third_party/go/LICENSE`.

Integers (`Int`) and fractions (`Rat`) of any size. Go's third type, `Float`, is not here, as step 19.13 of the plan says.

`go run ./cmd/portcheck math/big` prints nothing for this package.

The results are Go's. The same random numbers went through the same program in Go and here, and the two outputs are equal, line by line: the arithmetic, the bit operations, the divisions in every mode, `GCD` with its two factors, `Exp`, `ModInverse`, `Sqrt`, `Jacobi`, `ProbablyPrime`, the text in every base, `Float64`, and the methods of `Rat`, with numbers of 1 to 2,500 words. `TestGoResults` keeps a part of it. The exceptions are below: two under "Results in the place of an operand", and the zero factor of `GCD`, which Go writes as this does but leaves with a sign.

## Changed

```go
x := big.NewInt(5)
defer x.Free()
var z big.Int
defer z.Free()
z.Mul(&x, &x)
```

| Go | Here | Why |
|---|---|---|
| `func NewInt(x int64) *Int` | `func NewInt(x int64, a mem.Allocator = context.allocator) Int` | a value, as a `bufio.Reader` and a `rand.Rand`: an `Int` is a few words, and only the words of its number are memory. With a pointer there would be two things to free |
| `func NewRat(a, b int64) *Rat` | `func NewRat(a, b int64, al mem.Allocator = context.allocator) Rat` | the same |
| | `func (x *Int) Free()`, `func (x *Rat) Free()` | new: they give the words back |
| `func (x *Int) String() string`, `Text(base int) string`, `Bytes() []byte`, `func (x *Rat) String() string`, `RatString() string`, `FloatString(prec int) string` | the same with `a mem.Allocator = context.allocator` as the last parameter | new memory |
| `func (x *Int) MarshalText() (text []byte, err error)`, `MarshalJSON`, `func (x *Rat) MarshalText` | `func (x *Int) MarshalText(a mem.Allocator = context.allocator) []byte`, and so on | new memory; they never fail, and fit the interfaces of `encoding` and `encoding/json` all the same (SPEC §6) |
| `func (x *Int) Append(buf []byte, base int) []byte` | `func (x *Int) Append(buf [dynamic]byte, base int) [dynamic]byte` | what is appended to is a dynamic array (SPEC §17.1) |
| `func (x *Int) AppendText(b []byte) (text []byte, err error)`, `func (x *Rat) AppendText` | `func (x *Int) AppendText(b [dynamic]byte) [dynamic]byte` | the same; it never fails |
| `func (z *Int) UnmarshalText(text []byte) error`, `UnmarshalJSON`, `func (z *Rat) UnmarshalText` | `func (z *Int) UnmarshalText(text []byte, a mem.Allocator = context.allocator) cant`, and so on | a number without words takes them from `a` |
| `func (z *Int) SetBits(abs []Word) *Int` keeps `abs` | the same signature; it copies `abs` | an `Int` owns its words |

**Who owns the words.** A `nat` is a `[dynamic]Word`. It remembers its allocator and grows through it, so a number stays with the allocator of `NewInt`, or, when it began as a zero value, with the `context.allocator` of the call that first needed memory, whichever operation sets it later. The methods of `nat` take the receiver's memory and give it back with the result (`z.abs = z.abs.add(x, y)`), as in Go. Their operands are views, `[]Word`, and may be the words of the receiver: `makeFor` makes `z` longer and moves such a view with it.

**One way for a result that is needed only for a while.** Go gives such a result to a `nat` of the `stack`, or lets the collector have it. Here the functions whose names end in `To` (`sumTo`, `subTo`, `lshTo`, `rshTo`, `mulTo`, `sqrTo` and so on) write into words that the caller made long enough. The methods of `nat` are those functions with `makeFor` before them.

**The `stack`** is a list of blocks of `context.temp` and not one slice that moves when it grows, since the numbers on it must not move. Each calculation says beforehand how much it will need (`reserve`), so that one block is enough. There is no pool of stacks. A method that calls others gives them its stack: that is what the small-letter twins `quoRem`, `rem`, `mod`, `div`, `gcd`, `modInverse` and `jacobi` are for.

**Results in the place of an operand.** Every method may have its receiver among its operands, as in Go (`alias_test.vare`). For a *second* result Go is not so careful, and here it is right:

- `DivMod(x, y, y)`: Go writes the remainder into `y` before it reads `y` for the last correction. `DivMod(-7, y, y)` with `y` = 3 gives (-1, 0) there and (-3, 2) here.
- `Divide(x, y, y, Floor)` has the same mistake in Go: (-3, 0) there and (-3, 2) here.
- `z.QuoRem(x, y, z)`: `z` gets the remainder, as in Go.

**A factor of `GCD` that is zero** has no sign. In Go `GCD(&x, nil, a, b)` leaves -0 in `x` when `a` is negative and `x` is zero (`a` = -4, `b` = 2): `x.Cmp` puts it below zero, and `And` with such an operand panics. `TestGCDZeroFactor` asks for 0.

**`Exp` with a negative `y`** for an `x` below 0 and an odd `y` gives what Go gives, which is wrong: `Exp(-2, -1, 7)` is 4 in Go and here, and (-2)**-1 mod 7 is 3. Go puts the sign of `x` on again after `ModInverse` has used it.

**`Rat.Denom` of a zero value.** Go returns a new `Int` with the value 1, which is not the denominator of the `Rat`, so that two threads may call `Denom` on one `Rat`. Here nobody would free it. `Denom` sets the denominator of the zero value to 1, as every `Set...` does, and returns a pointer to it. It is the one reading method that writes, and only to a `Rat` that nothing has set yet.

**No cache for the conversion to text.** Go keeps the powers of ten that `String` divides by, under a mutex, for the life of the program. Here each conversion makes its own on the stack, from 8 words (about 150 digits) on.

**`String` of an unknown `Accuracy` or `RoundingMode`** is the constant `Accuracy(?)` or `RoundingMode(?)`. Go puts the number in, which would be new memory.

**`ProbablyPrime`** makes its source of random numbers, which has 5 KB, only when a round draws a base. With n = 0 the one round has the base 2, and no source is made. The last loop of the Lucas test computes V(k)² + (n-2), then the remainder, where Go computes V(k)² - 2, which has no value for V(k) = 1.

**A nil `*Int`** is `<nil>` for `Text`, `String`, `Append` and `MarshalText`, and `null` for `MarshalJSON`, as in Go. In `fmt` a nil pointer is written by `fmt` itself.

**Nothing here is constant time**, as in Go. Go's two warnings are kept: the one at `Exp` (a modular exponentiation is not a cryptographically constant-time operation) and the one at `Int` (its methods may leak the value through side channels). Go has no constant-time variant in this package.

## Left out

| What | Why |
|---|---|
| `Float` with all its methods, `NewFloat`, `ParseFloat`, `ErrNaN`, `ErrNaN.Error`, `MaxExp`, `MinExp`, `MaxPrec` | the plan leaves `Float` out. `RoundingMode` and `Accuracy` are here, because `Int.Divide` and `Int.Float64` have them |
| `Float.Abs`, `Float.Acc`, `Float.Add`, `Float.Append`, `Float.AppendText`, `Float.Cmp`, `Float.Copy`, `Float.Float32`, `Float.Float64`, `Float.Format`, `Float.GobDecode`, `Float.GobEncode`, `Float.Int`, `Float.Int64`, `Float.IsInf`, `Float.IsInt`, `Float.MantExp`, `Float.MarshalText`, `Float.MinPrec`, `Float.Mode`, `Float.Mul`, `Float.Neg`, `Float.Parse`, `Float.Prec`, `Float.Quo`, `Float.Rat`, `Float.Scan`, `Float.Set`, `Float.SetFloat64`, `Float.SetInf`, `Float.SetInt`, `Float.SetInt64`, `Float.SetMantExp`, `Float.SetMode`, `Float.SetPrec`, `Float.SetRat`, `Float.SetString`, `Float.SetUint64`, `Float.Sign`, `Float.Signbit`, `Float.Sqrt`, `Float.String`, `Float.Sub`, `Float.Text`, `Float.Uint64`, `Float.UnmarshalText` | methods of `Float` |
| `Int.GobEncode`, `Int.GobDecode`, `Rat.GobEncode`, `Rat.GobDecode` | there is no `encoding/gob` |

Not ported because nothing but `Float` uses it: `decimal.go`, `ftoa.go`, `floatconv.go`, `floatmarsh.go`, `sqrt.go`. Not ported because it is for Go's assembly or its measurements: `arith_decl.go`, `arith_amd64.go`, `arithvec_s390x.go`, `internal/asmgen`, `calibrate_graph.go`.

## Errors and their tags

Go makes these errors with `errors.New` and `fmt.Errorf`, without names.

| Go | Here | Metadata |
|---|---|---|
| `number has no digits` (`errNoDigits`) | the tag `NoDigits` of `nat.scan` and of `scanExponent` | |
| `'_' must separate successive digits` (`errInvalSep`) | the tag `InvalSep` of `nat.scan` and of `scanExponent` | |
| `Int.Scan: invalid verb` | the tag `InvalidVerb` of `Int.Scan` | `verb` |
| `invalid rune %#U` | the tag `InvalidRune` of `byteReader.ReadByte` | `char` |
| `math/big: cannot unmarshal %q into a *big.Int` | the tag `CannotUnmarshal` of `Int.UnmarshalText`, also through `Int.UnmarshalJSON` | `text`, a view of the argument |
| `Rat.Scan: invalid verb` | the tag `InvalidVerb` of `Rat.Scan` | `verb` |
| `Rat.Scan: invalid syntax` | the tag `InvalidSyntax` of `Rat.Scan` | |
| `math/big: cannot unmarshal %q into a *big.Rat` | the tag `CannotUnmarshal` of `Rat.UnmarshalText` | `text`, a view of the argument |

`SetString` and `SetFloat64` say with `ok` and with nil that they could not, as in Go, and `ModInverse`, `ModSqrt` and `Exp` return nil when there is no result. The value of the receiver is then what Go's documentation says; a nil leaves it as it was.

Panics, with Go's texts: `division by zero`, `square root of negative number`, `math/big: buffer too small to fit value`, `negative n for ProbablyPrime`, `big: invalid 2nd argument to Int.Jacobi: need odd integer but got ...`, `invalid base`, and the others of the files. New: `math/big: number too large`, for a number whose size in bytes is no `int`.

## Memory

- `NewInt(x, a)` allocates the words of the number, from `a`; 0 takes none. `(*Int).Free()` gives them back to the allocator that they came from. After `Free` the number is 0, takes no memory, and can be used again.
- `NewRat(a, b, al)` allocates the words of the two numbers, and `(*Rat).Free()` gives them back.
- Every method that sets its receiver makes it longer when it must, through the receiver's allocator, and returns the receiver: nothing else is new. A number that is long enough does not grow.
- An `Int` that is assigned (`y = x`) is not a copy: both then have the same words, and one of the two is freed. `y.Set(&x)` copies.
- `Rat.Num` and `Rat.Denom` return pointers into the `Rat`. They are not freed.
- `Int.Text`, `Int.String`, `Rat.String`, `Rat.RatString` and `Rat.FloatString` allocate one string of `a`, freed with `strings.Free(s, a)`.
- `Int.Bytes`, `Int.MarshalText`, `Int.MarshalJSON` and `Rat.MarshalText` allocate one block of `a`, freed with `free(b, a)`.
- `Int.Bits` does not allocate: it returns a view of the words of the number, which ends when the number grows or is freed.
- `Int.FillBytes` does not allocate: it returns its argument.
- `Accuracy.String` does not allocate, and `RoundingMode.String` does not allocate: they return constants.
- What a calculation needs only while it runs comes from `context.temp` and is given back when the method returns. An arena does nothing when a block is freed, but it takes back what is cut off the block that it gave out last. So a stack cuts its block to nothing (`runtime.GiveBack`), and a program that calculates in a loop does not fill `context.temp`, though it never empties it (`TestTemp`). If a calculation takes more than one block because `reserve` was too small, an arena keeps the first until it is emptied; `TestTemp` finds no such method.
- `GCD`, `ModInverse`, `ModSqrt`, `MulRange`, `Binomial`, `Jacobi`, `Exp` with an even modulus, `ProbablyPrime` and the arithmetic of `Rat` have numbers that change their size on the way. Those are `Int`s of `context.allocator`, freed when the method returns.
- A method that panics frees nothing that a program could still see: a panic ends the program. A method that returns early (nil, `ok` false, a failure) has given back what it took, and the receiver still owns its words.

## SIMD

The functions over words, which Go has in assembly for every processor (`arith_386.s`, `arith_amd64.s`, `arith_arm.s`, `arith_arm64.s`, `arith_loong64.s`, `arith_mips64x.s`, `arith_mipsx.s`, `arith_ppc64x.s`, `arith_riscv64.s`, `arith_s390x.s`, `arith_wasm.s`, and `arithvec_s390x.s` with vectors). Go's assembly for amd64 has no vectors: it wins with the carry flag (`ADCQ`), with `MULQ` and with `ADCX`/`ADOX`.

- `addVV`, `subVV`: the carry goes from word to word. Vectors of 4 or 8 words add the lanes, compare for the carries, and pass these on with an addition of the mask, as `arithvec_s390x.s` does in its way.
- `addVW`, `subVW`: the carry ends mostly after one word, the rest is a copy.
- `lshVU`, `rshVU`: each word is made of two neighbours: two loads, two shifts and an or for 4 or 8 words at a time.
- `mulAddVWW`, `addMulVVWW`: the inner loops of `basicMul`, `basicSqr`, `montgomery`, `divBasic` and `karatsuba`, where most time goes. With AVX-512 IFMA, or with digits of 26 to 28 bits in lanes of 64, several products are made at once and the carries are passed on at the end. That is worth most for `montgomery`, which RSA uses: many words in a row with one factor.
- `divWVW`: one division after the other, each with the remainder of the one before: no vectors.
- `nat.and`, `nat.or`, `nat.xor`, `nat.andNot`, and the complement in `subMod2NTo`: one operation for each word, 4 or 8 at a time.
- `cmp` (from the top down) and `trailingZeroBits` (from the bottom up): a comparison of 4 or 8 words, then the place in the mask.
- `setBytes` and `bytesTo`: the bytes of each word in the other order, which is one shuffle for 2 to 8 words.
- `itoaTo` and `nat.scan` for the bases 2, 4, 8, 16 and 32: spreading and packing bits and a shuffle as a table of digits. For base 10 the division of one word into 19 digits can go over 8 digits at a time.
- `randomTo` takes its words from a `rand.Rand` one by one; the functions over primes and fractions are made of the ones above.

None of these has a version: `docs/SIMD.md` says why, with the numbers of the ones that were tried.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `alias_test.go` | 1 | 1 | |
| `arith_test.go` | 15, 11 benchmarks | 15 | the benchmarks, here and below: `varemara test` has none yet |
| `arith_amd64_test.go`, `arith_s390x_test.go` | 3 | | all: they choose between versions of Go's assembly |
| `hilbert_test.go` | 1, 1 benchmark | 1 | |
| `int_test.go` | 42, 17 benchmarks | 40 | `TestJacobiPanic` is the program `19.13-panic-jacobi`; `TestNewIntAllocs` (what Go's compiler keeps on the stack) |
| `intconv_test.go` | 6, 1 benchmark | 6 | |
| `intmarsh_test.go` | 7 | 4 | gob (2), and `TestIntXMLEncoding` (there is no `encoding/xml`) |
| `nat_test.go` | 21, 6 benchmarks | 21 | |
| `natconv_test.go` | 6, 5 benchmarks | 6 | the invalid base of `TestString` is the program `19.13-panic-base` |
| `prime_test.go` | 3, 1 benchmark | 3 | the negative number of rounds is the program `19.13-panic-prime` |
| `rat_test.go` | 20, 1 benchmark | 19 | `TestDenomRace`, see `Denom` above; the division by zero of `TestZeroRat` is the program `19.13-panic-rat` |
| `ratconv_test.go` | 10, 3 benchmarks | 10 | |
| `ratmarsh_test.go` | 6 | 2 | gob (3), XML (1) |
| `float_test.go`, `floatconv_test.go`, `floatmarsh_test.go`, `sqrt_test.go`, `decimal_test.go`, `bits_test.go` | 62 | | all: `Float` |
| `escape_test.go`, `link_test.go`, `calibrate_test.go`, `gcd_test.go` | 5, 15 benchmarks | | `TestEscape`, `TestMulAlloc`, `TestSqrAlloc` (what Go's compiler keeps on the stack; `TestNoMemory` asks the like), `TestLinkerGC`, `TestCalibrate` |
| `example_test.go`, `example_rat_test.go`, `floatexample_test.go` | 14 examples | | `varemara test` has no example tests. The program `19.13-big` has the six that are about `Int` and `Rat` |

Go's tests take many seconds here, where the word operations are no assembly. These have less to do than in Go:

- The loops of `arith_test.vare` over all sizes to 99 words end at 40 words (`testVV`, `testVWW`) and at 20 (`testVVWW`).
- `prodNN`, the products of `TestFunNN` and others: a number of 14,000 digits in place of 70,000, and one of 10,000 in place of 20,000.
- `TestNatDiv`: to 1,500 words and not to 10,000. `TestStringPowers`: to the power 130 and not 512. `TestSqrt`: to 2,000 and not 10,000.
- `TestProbablyPrime`: one round for the primes of more than 200 digits, and not 20. The tests of pseudoprimes look at every odd number to 30,000, and above that at the neighbours of the pseudoprimes, as Go's do when they are told to be short.
- `TestModSqrt`: the primes of at most 160 digits.
- `TestIssue45910`: exponents of 10,000 for the ones that Go accepts, and not 1,000,000.
- `setStringTests2` and the tables of `ratconv_test.vare`: the inputs that Go marks `long:` are skipped, as in Go without its flag `-long`, and two strings of thousands of digits are shorter.

`TestAliasing` makes its random numbers itself, in the way of Go's methods `Generate`, since there is no `testing/quick`.

Added: one test for each tag with its route (`TestScanErrors`, `TestRatScanErrors`, `TestIntUnmarshalErrors`, `TestRatUnmarshalErrors`, and the routes in `TestScanBase` and `TestScanExponent`), `TestMarshalInterfaces` and `TestIntJSONIn` (the interfaces of `encoding`, the allocator of the call, numbers that are parts of another value), `TestUnmarshalErrorAllocator` (the error of a number that reads itself is the caller's), and in `varemara_test.vare`:

- `TestGoResults`: results of a program in Go, the small ones written out, the larger ones as a checksum.
- `TestAllocators`: each operation with a number of one allocator under a context with another: the number stays with its own, and nothing is left in the other.
- `TestTemp`, `TestNoMemory`, `TestStack`, `TestZero`: what is left in `context.temp`, what is taken when a number is long enough, the blocks of a stack, and a number before `Set` and after `Free`.
- `TestUnchanged`: a method that returns nil leaves its receiver as it was. `TestAliasedResults`: the cases above.
- `TestRoundingNames`, `TestFloat64Edges`, `TestFloatStringRoundUp`, `TestGCDZeroFactor`.

The programs `testdata/run/19.13-*`: Go's examples and a small RSA, and six panics.
