# `net/netip`, ported

Source: Go 1.27.3, `reference/go/src/net/netip` (`netip.go`, `uint128.go`, and the tests `netip_test.go`, `netip_pkg_test.go`, `uint128_test.go`, `slow_test.go`, `fuzz_test.go` and `export_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

The package has an IP address that is a small value: `Addr`, `AddrPort` (an address and a port) and `Prefix` (an address and a number of bits). All of Go's package is here.

`go run ./cmd/portcheck net/netip` prints nothing for this package.

The files have Go's names (ending in `.vare`), Go's declarations in Go's order and Go's comments.

## Changed

**An `Addr` does not own its zone.** In Go the family and the zone of an address are one handle of the package `unique`, which keeps each zone of the program once and needs the garbage collector to drop it. Here the family is a number and the zone is a string that the `Addr` refers to: the part of the text behind the `%` for `ParseAddr`, and the string that was given for `WithZone`. The text must live as long as the address and its copies. Nearly no address has a zone, and one without refers to nothing. `==` compares the characters of the zones, so an `Addr` is still a key of a map. It has 40 bytes, Go's 24.

**The `Unmarshal` methods copy the zone**, since the message they read is gone afterwards: `UnmarshalText` and `UnmarshalBinary` take an allocator, the zone is memory of it, and `Addr.Free` and `AddrPort.Free`, which Go does not have, give it back. A second `Unmarshal` into the same value gives back the zone of the first. A `Prefix` has no zone and needs no `Free`.

| Go | Here | Why |
|---|---|---|
| `func ParseAddr(s string) (Addr, error)` | `func ParseAddr(s string) Addr cant InvalidAddr` | |
| `func ParseAddrPort(s string) (AddrPort, error)` | `func ParseAddrPort(s string) AddrPort cant InvalidAddrPort` | |
| `func ParsePrefix(s string) (Prefix, error)` | `func ParsePrefix(s string) Prefix cant InvalidPrefix` | |
| `func (ip Addr) Prefix(b int) (Prefix, error)` | `func (ip Addr) Prefix(b int) Prefix cant NegativeBits, TooManyBits` | |
| `func (ip Addr) String() string`, `StringExpanded`, and `String` of `AddrPort` and `Prefix` | the same with `a mem.Allocator = context.allocator` | new memory |
| `func (ip Addr) AsSlice() []byte` | `func (ip Addr) AsSlice(a mem.Allocator = context.allocator) []byte` | new memory |
| `AppendTo(b []byte) []byte` of the three types | `AppendTo(b [dynamic]byte) [dynamic]byte` | appends to a dynamic array |
| `AppendText(b []byte) ([]byte, error)`, `AppendBinary` | `AppendText(b [dynamic]byte) [dynamic]byte cant`, `AppendBinary` alike | the same; they never fail |
| `MarshalText() ([]byte, error)`, `MarshalBinary` | `MarshalText(a mem.Allocator = context.allocator) []byte cant`, `MarshalBinary` alike | new memory; they never fail |
| `func (ip *Addr) UnmarshalText(text []byte) error`, and of `AddrPort` | `func (ip *Addr) UnmarshalText(text []byte, a mem.Allocator = context.allocator) cant` | the zone is memory of `a` |
| `func (ip *Addr) UnmarshalBinary(b []byte) error`, and of `AddrPort` | `func (ip *Addr) UnmarshalBinary(b []byte, a mem.Allocator = context.allocator) cant InvalidLength` | the same |
| `UnmarshalText` and `UnmarshalBinary` of `Prefix` | the same with `_ mem.Allocator = context.allocator` | the form of the interfaces of `encoding`; they take no memory |
| | `func (ip *Addr) Free(a mem.Allocator = context.allocator)`, and of `AddrPort` | gives back the zone that an `Unmarshal` method copied |

- **An `Unmarshal` that fails leaves the value as it was.** Go's `UnmarshalText` sets it to the zero value.
- **The functions that parse return what is wrong as a value** (`parseAddr`, `parseAddrPort`, `parsePrefix`), and the exported ones fail with it, so that the tag is the one of the function that the program called.
- **The text of an address is measured before it is written** (`Addr.buffer`), so it is one block also with a long zone. Go has room for a zone of six bytes and grows.
- `Prefix.Masked`, `Prefix.Overlaps` use `Addr.masked`, the part of `Addr.Prefix` that cannot fail.

## Left out

Nothing.

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `parseAddrError` | the tag `InvalidAddr` of `ParseAddr` | `in`, `msg` and `at`, which are Go's fields: the text, what is wrong with it, and the part where the mistake is (empty when Go's text names none) |
| the errors of `ParseAddrPort` | the tag `InvalidAddrPort` of `ParseAddrPort` | `in`, `msg`, and `at`: the port when it is no number up to 65535 |
| `parsePrefixError` | the tag `InvalidPrefix` of `ParsePrefix` | `in`, `msg`, and `at`: what stands behind the slash when it is no number |
| the errors of `Addr.Prefix` | the tags `NegativeBits` and `TooManyBits` | `bits`; `TooManyBits` also `max`, the bits of the address |
| `errors.New("unexpected slice size")` | the tag `InvalidLength` of the three `UnmarshalBinary` | `length` |

A wrong address in a text with a port or a prefix is the error of `ParseAddr`, with the route `ParseAddrPort->ParseAddr.InvalidAddr` or `ParsePrefix->ParseAddr.InvalidAddr`. The texts of `msg` are Go's. `MustParseAddr`, `MustParseAddrPort` and `MustParsePrefix` panic with the whole text of Go's error.

## Memory

- `String`, `StringExpanded`, `MarshalText`, `MarshalBinary` and `AsSlice` allocate one block of `a`. A string is freed with `strings.Free(s, a)`, a slice with `free(b, a)`. `MarshalText` and `AsSlice` of the zero `Addr` are nil, and no memory.
- `AppendTo`, `AppendText` and `AppendBinary` grow the array that they are given.
- `UnmarshalText` and `UnmarshalBinary` of `Addr` and `AddrPort` allocate the zone when there is one; `Free` gives it back.
- `Addr.Zone` does not allocate: the string is the zone that the `Addr` refers to.
- Nothing else allocates (`TestNoAllocs`). The `MustParse` functions make the text of a panic in `context.temp`.

## SIMD

No function of the package is a loop over more than 16 bytes; the calculations are on two numbers of 64 bits. Go has no assembly for it.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `netip_test.go` | 35, 20 benchmarks | 35 | the benchmarks (`varemara test` has none yet) |
| `netip_pkg_test.go` | 8, 1 benchmark | 8 | the benchmark |
| `uint128_test.go` | 3 | 3 | |
| `fuzz_test.go` | 1 fuzz target | 1, with the corpus: `TestFuzzCorpus`; the comparison with `net.IP` is `TestNetipParsesAsIP` of the package `net`, since a test of `netip` cannot import `net` | |
| `inlining_test.go` | 1 | | `TestInlining` asks Go's compiler what it inlines |

Five tests are of this port, in `varemara_test.vare`: `TestParseTags` and `TestLengthTags` (every tag with its route and its metadata), `TestZoneOfText`, `TestUnmarshalOwnsZone` and `TestMemory` (every text and every slice is one block, and is given back). 52 tests in all.

What changed in the tests that were ported:

- The tests that write many texts run with `context.temp` as their allocator; `TestMemory` looks for what is not freed.
- What Go reads and writes as JSON is read and written with `UnmarshalText` and `MarshalText`.
- `TestAddrWellKnown` compares with the texts of the constants of `net`, not with the constants. `TestParseAddr` does not ask `net.ParseIP` too.
- `TestAddrLessCompare` and `TestPrefixMasking` use `==` where Go uses `reflect.DeepEqual`.
- The two cases of `TestAs4` that panic are the programs `testdata/run/20.3-panic-as4-zero` and `20.3-panic-as4-ipv6`.
- `TestAddrStringAllocs` expects one block for the zero `Addr`: the caller frees every string in the same way.

Programs under `testdata/run`: `20.3-netip`, whose lines are Go's but for the form of the errors, the two above, and `20.3-panic-must-parse`. Besides, the package was compared with Go's once, when it was ported: 40000 texts, right and damaged, through the three functions that parse and every method of what they return, with the whole text of every error: 143325 equal lines.
