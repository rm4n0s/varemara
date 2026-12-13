# `net/url`, ported

Source: Go 1.27.3, `reference/go/src/net/url` (`url.go`, `encoding_table.go`, and the test `url_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

The package parses URLs, writes them again, resolves one against another, and escapes and unescapes the parts of a URL and the parameters of a query. All of Go's package is here but the type `Error`.

`go run ./cmd/portcheck net/url` prints nothing for this package.

The files have Go's names (ending in `.vare`), Go's declarations in Go's order and Go's comments. `encoding_table.vare` is the table that Go's `gen_encoding_table.go` writes; the generator is not ported.

## Changed

**A `URL` is one block.** `Parse`, `ParseRequestURI`, `URL.Parse`, `ResolveReference`, `JoinPath` and `Clone` return a `*URL` that is one block of the allocator with the struct, its `Userinfo` and copies of all the texts (`URL.pack`), and `URL.Free` gives it back. In Go the texts are parts of the string that was parsed, and a copy of a URL shares them. Two fields that are not exported, `block` and `owner`, say where the memory is. They are empty in a URL that a program writes as a literal, and `Free` of that does nothing. A program can assign other strings to the fields, as in Go; those stay the program's. `==` of two URLs compares the two fields too.

**A `Values` owns its strings.** The keys and the values are copies in the memory that the map holds, and `Values.Free` gives everything back. `Set`, `Add` and `Del` take no allocator: they ask the map for its own (`internal/multimap`), so a map in an arena stays there. `Set`, `Add` and `AddQuery` have a pointer receiver, so that `v := url.Values{}; v.Set("a", "b")` works as in Go: an empty literal is a nil map here, and the first string makes the map, as an assignment to an element does.

**`AddQuery` is Go's unexported `parseQuery`.** Go's `ParseQuery` returns the parameters that are right and the first error together. A function here returns its results or an error, never both, so `ParseQuery` returns no map with an error. A program that wants both, as `http.Request.ParseForm` of step 21 will, calls `AddQuery` on a map of its own.

| Go | Here | Why |
|---|---|---|
| `func Parse(rawURL string) (*URL, error)`, `ParseRequestURI` | `func Parse(rawURL string, a mem.Allocator = context.allocator) *URL cant InvalidEscape, InvalidHost, InvalidURL`, and the other alike | one block; the tags are below |
| `func (u *URL) Parse(ref string) (*URL, error)` | `func (u *URL) Parse(ref string, a mem.Allocator = context.allocator) *URL cant` | the same; the error of `Parse` passes through |
| `func (u *URL) ResolveReference(ref *URL) *URL`, `Clone` | the same with `a mem.Allocator = context.allocator` | new memory |
| `func (u *URL) JoinPath(elem ...string) *URL` | the same, and `JoinPathIn(a mem.Allocator, elem ...string) *URL` | new memory |
| `func JoinPath(base string, elem ...string) (result string, err error)` | `func JoinPath(base string, elem ...string) string cant`, and `JoinPathIn(a mem.Allocator, base string, elem ...string) string cant InvalidEscape` | new memory |
| `func (u *URL) String() string`, `Redacted`, `EscapedPath`, `EscapedFragment`, `RequestURI`, and `String` of `Userinfo` | the same with `a mem.Allocator = context.allocator` | new memory in every case |
| `func QueryEscape(s string) string`, `PathEscape` | the same with `a mem.Allocator = context.allocator` | new memory in every case |
| `func QueryUnescape(s string) (string, error)`, `PathUnescape` | `func QueryUnescape(s string, a mem.Allocator = context.allocator) string cant InvalidEscape`, and the other alike | the same |
| `func User(username string) *Userinfo`, `UserPassword` | the same with `a mem.Allocator = context.allocator` | a block, freed with `free(u, a)`; the strings are the caller's |
| `func ParseQuery(query string) (Values, error)` | `func ParseQuery(query string, a mem.Allocator = context.allocator) Values cant` | new memory; no map with an error |
| | `func (v *Values) AddQuery(query string) cant InvalidEscape, InvalidSemicolon, TooManyParams` | see above |
| `func (u *URL) Query() Values` | `func (u *URL) Query(a mem.Allocator = context.allocator) Values` | new memory |
| `type Values map[string][]string` | `type Values map[string][dynamic]string` | `Add` appends |
| `func (v Values) Set(key, value string)`, `Add` | `func (v *Values) Set(key, value string)`, `Add` alike | see above |
| `func (vs Values) Clone() Values` | `func (vs Values) Clone(a mem.Allocator = context.allocator) Values` | new memory |
| `func (v Values) Encode() string` | `func (v Values) Encode(a mem.Allocator = context.allocator) string` | new memory |
| `func (u *URL) MarshalBinary() (text []byte, err error)` | `func (u *URL) MarshalBinary(a mem.Allocator = context.allocator) (text []byte) cant` | new memory; never fails |
| `func (u *URL) AppendBinary(b []byte) ([]byte, error)` | `func (u *URL) AppendBinary(b [dynamic]byte) [dynamic]byte cant` | appends to a dynamic array; never fails |
| `func (u *URL) UnmarshalBinary(text []byte) error` | `func (u *URL) UnmarshalBinary(text []byte, a mem.Allocator = context.allocator) cant` | the texts are a block of `a` |
| | `func (u *URL) Free()`, `func (vs Values) Free()` | not in Go, where the collector frees |

- **`UnmarshalBinary` into a URL that `Parse` returned is a panic.** Such a URL lies in its own block, which `UnmarshalBinary` would give back. Into a URL of the program (`var u url.URL`) it works again and again.
- **The functions that parse return what is wrong as a value** (`wrong`), and the exported ones fail with it, so that the tag is the one of the function that the program called.
- **Two switches of `GODEBUG` are gone**, as every other: `urlstrictcolons` (colons in the host of an http URL are always an error) and `urlmaxqueryparams` (a query has at most 10000 settings).
- `unescape` and `escape` return their argument when nothing changes, as in Go; the exported functions then make the copy.
- `badSetPath`, which lets other Go modules reach `setPath` with a compiler directive, is gone.

## Left out

| What | Why |
|---|---|
| `Error` with `Error.Error`, `Error.Unwrap`, `Error.Timeout` and `Error.Temporary` | an error is a tag with metadata; `Op` is always `parse` in this package, and `net/http` gives its own errors |
| `EscapeError` with `EscapeError.Error` | the tag `InvalidEscape` |
| `InvalidHostError` with `InvalidHostError.Error` | the tag `InvalidHost` |

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `*Error` around `EscapeError` | the tag `InvalidEscape` of `Parse` and of `ParseRequestURI` | `url` is `Error.URL`, `msg` the text of the error behind it, `at` the escape |
| `*Error` around `InvalidHostError`, and around the other errors of `parseHost` | the tag `InvalidHost` of the two | the same; `at` is the character, the port, or the text in the brackets that is no IPv6 address (`netip.ParseAddr` says what is wrong with it) |
| `*Error` around every other error | the tag `InvalidURL` of the two | `url`, `msg`, and an empty `at` |
| `EscapeError` of `QueryUnescape` and `PathUnescape` | the tag `InvalidEscape` of each | `escape` |
| the errors of `ParseQuery` | the tags `InvalidEscape`, `InvalidSemicolon` and `TooManyParams` of `Values.AddQuery`, with the route `ParseQuery->Values.AddQuery...` | `escape`; `setting`, the text between two ampersands; `limit` |
| the errors of `JoinPath` | those of `Parse`, and the tag `InvalidEscape` of `JoinPathIn` for an element | `escape` |

## Memory

- A `*URL` is one block of `a`, freed with `URL.Free`. Nothing stays allocated when a function fails.
- `String`, `Redacted`, `EscapedPath`, `EscapedFragment`, `RequestURI`, `Userinfo.String`, `QueryEscape`, `PathEscape`, `QueryUnescape`, `PathUnescape`, `JoinPath` and `Values.Encode` allocate one string of `a`, freed with `strings.Free(s, a)`; `MarshalBinary` a slice, freed with `free(b, a)`.
- `ParseQuery`, `Query` and `Values.Clone` allocate a map and everything in it from `a`; `Values.Free` gives it back.
- `URL.Hostname` does not allocate: the text is a part of `u.Host`.
- `URL.Port` does not allocate: the text is a part of `u.Host`.
- `Userinfo.Username` does not allocate: the text belongs to the `Userinfo`.
- `Userinfo.Password` does not allocate: the text belongs to the `Userinfo`.
- `Values.Get` does not allocate: the text belongs to the `Values`.
- What a function needs only while it runs is in an array of 256 bytes on the stack (`scratch`), and in `context.temp` when it does not fit.

## SIMD

Go has no assembly for this package. The versions with vectors are in `url_simd.vare`; each keeps Go's body in `url.vare` with the suffix `Generic`, which `-no-simd` and texts of less than 16 bytes run (`escape`: 128). The runs are found with `internal/bytescan`, by the method of Go's assembly for a search of a byte (`indexbyte_amd64.s`). Measured in `docs/SIMD.md`.

| Function | With vectors |
|---|---|
| `escape` | a text that is unreserved characters from end to end is returned at once; every other one goes to Go's loop |
| `validEncoded`, `validUserinfo` | the unreserved characters at the start are skipped, and Go's loop reads the rest |
| `unescape` | the runs without `%` and `+` are skipped and appended whole. A host and a zone, which have every byte checked and are short, go to Go's loop |
| `stringContainsCTLByte` | 16 or 32 bytes compared with the control characters at once |

The searches for `/`, `?`, `#`, `&` and `=` are functions of `strings`.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `url_test.go` | 29, 7 benchmarks | 26 | `TestURLErrorImplementsNetError` (the type `Error`), `TestGob` (`encoding/gob` is not in the library), `TestParseStrictIpv6` (a switch of `GODEBUG`), the benchmarks (`varemara test` has none yet) |
| `example_test.go` | 28 examples | | all: `varemara test` has no example tests. The program `20.8-url` is made of them |

Six tests are of this port, in `varemara_test.vare`: `TestParseTags` and `TestOtherTags` (every tag with its route and its metadata), `TestOneBlock`, `TestTexts`, `TestUnmarshalTwice` and `TestValuesMemory` (who owns what, under an allocator that counts). 32 tests, and three in `url_simd_test.vare` that compare the versions with vectors with Go's code through `testing/simdtest` (`TestEscapeSIMD`, `TestUnescapeSIMD`, `TestValidSIMD`); the file has their benchmarks: 35 tests in all.

What changed in the tests that were ported:

- They run with `context.temp` as their allocator; the six tests above look for what is not freed.
- `equal` and `equalValues` stand for `reflect.DeepEqual`, and `goText` puts Go's text of an error together from the metadata.
- `TestParseQuery` looks at the map of `AddQuery`, since `ParseQuery` has none with an error.
- `TestParseQueryLimits` has the three cases of five that set no `GODEBUG`.

Programs under `testdata/run`: `20.8-url`, whose lines are the ones of Go's examples, and `20.8-panic-unmarshal`. Besides, the package was compared with Go's once, when it was ported: 29940 texts, the ones of Go's tests and URLs put together at random, right and damaged, through every function, with the whole text of every error: 349498 equal lines.
