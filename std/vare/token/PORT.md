# `vare/token`, ported

Source: `internal/token` of this repository (the compiler's Go package: `doc.go`, `token.go` and its test `token_test.go`), step 42.1. It is a port of the project's own code, not of Go's library: there is no package of Go to compare with, so `cmd/portcheck` has nothing to say about it (`std/README.md`). What holds it to the original is `internal/frontcompat` (below).

The kinds of tokens of Varemara and what is asked of them: `Kind` and its constants in the order of the compiler, `String`, `Lookup`, `Keywords`, `Operators`, `IsLiteral`, `IsOperator`, `IsKeyword`, `Precedence`, and the precedences `LowestPrec`, `UnaryPrec` and `HighestPrec`. All of it is here, with the same names, in the same order and with the same texts. The tools of the front end in Varemara (`vare/scanner`, `vare/parser`, and the tools of `tools/`, SPEC §25) stand on it.

**What holds the two to each other.** The Go test `internal/frontcompat.TestTokens` runs `varemara dev tokens` and `dump tokens` (the program `tools/internal/dump`, which reads a file with `vare/scanner`) over every `.vare` file of `std`, `tools`, `examples` and `testdata`: the same bytes on the standard output and on the standard error output, and the same exit code. The kinds and their texts are on every line of it.

## Changed

| Go | Here | Why |
|---|---|---|
| `func (k Kind) String() string` | `func (k Kind) String(a mem.Allocator = context.allocator) string` | the text of a kind that has no name, `token(10000)`, is new memory. The texts of the others are constants. `fmt` calls a `String` that takes an allocator with a memory of its own (`std/fmt`), so `%v`, `%s` and `%q` of a kind print as they do in Go |
| `func Keywords() []Kind`, `func Operators() []Kind` | `Keywords(a mem.Allocator = context.allocator) []Kind`, the same for `Operators` | new memory: the caller frees the list with `free(list, a)` |
| `var keywords map[string]Kind`, built by `init`, and `Lookup` that reads it | `keyword(ident string) Kind` (a `switch`) and `Lookup` that calls it | a package of the library has no table that is built when a program starts (`std/README.md`, rule 10) |

## Left out

Nothing: every name of `internal/token` is here.

## Errors and their tags

None: no function of the package fails.

## Memory

- `Kind.String(a)` allocates, but for a kind that has no name; the text is then a block of `a`, which the caller frees with `strings.Free(s, a)`. `Kind.String` of a kind with a name returns a constant that is no memory of anybody: freeing it is a bad free. A caller that does not know which kind it has gives `context.temp`, which is emptied by the outermost loop.
- `Keywords(a)` and `Operators(a)` allocate the list, which the caller frees with `free(list, a)`.
- `Lookup`, `IsLiteral`, `IsOperator`, `IsKeyword` and `Precedence` do not allocate.
- The tests run under the tracking allocator: no leak, no double free.

## SIMD

None: the package has no function whose work is a loop over bytes or numbers. `Lookup` compares a text with 28 constants, which is a `switch`; `Keywords` and `Operators` make a list of 28 and 51 numbers, once for each call, which no program calls in a loop.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `token_test.go` | 4 | 4: `TestKeywords`, `TestLookupIdentifiers`, `TestOperators`, `TestOtherKinds` | |

Changes of the port: the lists are freed with `defer free(list)`, the text of a kind is asked with `String(context.temp)`, which a test never frees, and a map of Go's test (`seen`) is made with `make` and freed.

Added, in `varemara_test.vare` (4 tests): `TestStringOfAKindWithoutAName` (the allocator rule of `String`, under a tracking allocator), `TestListsAreNewMemory`, `TestPrinting` (`fmt` prints a kind with its text through `String(a)`) and `TestLookupIsTheListOfKeywords` (`Lookup` of the text of every keyword and of no operator). 8 tests in all.
