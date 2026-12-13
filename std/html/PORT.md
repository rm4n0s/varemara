# `html`, ported

Source: Go 1.27.3, `reference/go/src/html` (`escape.go`, `entity.go` and their tests), BSD 3-Clause, see `third_party/go/LICENSE`.

The package escapes the five characters that HTML gives a meaning, and unescapes the 2229 named entities of HTML5 and the numeric ones. All of Go's package is here; `html/template` is a package of its own, which is not in the library.

`go run ./cmd/portcheck html` prints nothing for this package.

The files have Go's names (ending in `.vare`) and Go's comments.

## Changed

| Go | Here | Why |
|---|---|---|
| `func EscapeString(s string) string`, `UnescapeString` | the same with `a mem.Allocator = context.allocator` | new memory in every case: Go returns `s` itself when nothing changes |

- **The entities are constant data.** Go makes two maps when the first text is unescaped. Here `entity` and `entity2` are arrays in the order of the bytes of the names, and `findEntity` and `findEntity2` search them by halves, with at most 12 comparisons. Nothing is made when the program starts, and no lock is needed. Go's unexported `entityMaps` is gone.
- `EscapeString` counts first how long the result is and then writes it, in place of a `strings.Replacer`, which the library does not have.
- `unescapeEntity` is Go's, with the same cursors into one buffer. It does not take the maps.
- The two entities that Go leaves out, `&nLt;` and `&nGt;`, are left out here too: what they stand for is longer than their names.

## Left out

Nothing.

## Errors and their tags

None: both functions always succeed, as in Go.

## Memory

- `EscapeString` allocates one string of `a` with the size of the result.
- `UnescapeString` allocates one string of `a` with the size of its argument, of which the result is the start. No entity is shorter than what it stands for.
- Both are freed with `strings.Free(s, a)`. An empty text takes nothing.

## SIMD

Go has no assembly for this package.

| Function | With vectors |
|---|---|
| `EscapeString` (`escape_simd.vare`) | both passes, the one that counts and the one that writes, skip the runs without one of the five characters, found 16 or 32 bytes at once with `internal/bytescan`; `escapeStringGeneric` is Go's body, which a text of less than 128 bytes runs |
| `UnescapeString` | none of its own: it searches for `&` with `strings.IndexByte`, which has vectors (step 25.2) |

The method is the one of Go's assembly for a search of a byte (`indexbyte_amd64.s`): a comparison of a whole vector and the bits of its mask. Measured in `docs/SIMD.md`.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `entity_test.go` | 1 | 1 | |
| `escape_test.go` | 2, 6 benchmarks | 2 | the benchmarks (`varemara test` has none yet) |
| `fuzz_test.go` | 1 fuzz test | 1 | it is `TestEscapeUnescape` in `varemara_test.vare`, over 20000 texts put together at random |
| `example_test.go` | 2 examples | | all: `varemara test` has no example tests. The program `23.2-html` is made of them |

`TestEntityLength` also looks at the order of the two tables. Two tests are of this port, in `varemara_test.vare`: `TestEveryEntity` and `TestMemory`. 6 tests, and `TestEscapeStringSIMD` (`escape_simd_test.vare`), which compares the version with vectors with Go's code through `testing/simdtest`; the file has its benchmarks: 7 tests in all.

Besides, the package was compared with Go's once, when it was ported: 97062 texts, with each entity in eight places, with and without its semicolon, cut at every byte and in small and large letters, the numeric entities around every limit, and texts put together at random: the same lines as Go's.
