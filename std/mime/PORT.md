# `mime`, ported

Source: Go 1.27.3, `reference/go/src/mime` (`encodedword.go`, `grammar.go`, `mediatype.go`, `type.go`, `type_unix.go`, the tests and `testdata/`), BSD 3-Clause, see `third_party/go/LICENSE`.

The package knows the media types of file names, takes the values of `Content-Type` and `Content-Disposition` apart and puts them together, and writes and reads the encoded words of a header. All of Go's package is here but the error value `ErrInvalidMediaParameter`, which is a tag.

`go run ./cmd/portcheck mime` prints nothing for this package.

The files have Go's names (ending in `.vare`), Go's declarations in Go's order and Go's comments. The package has `//vare:hosted`: it reads the files of the system.

## Changed

**`ParseMediaType` returns one block.** The media type and all the keys and values of the parameters are one block of `a`: `strings.Free(mediatype, a)` gives them back, and `free(params)` the map. The media type is never empty, so it is always the start of the block.

**The tables of types are kept until the program ends.** They are maps on the heap behind one `sync.RWMutex`, and not three maps of the package `sync`. The texts in them are copies in an arena, each text once, and none of them is ever given back: so `TypeByExtension` returns a string that stays good and allocates nothing, as in Go. `AddExtensionType` with ever other texts takes ever more memory; in Go the collector takes back the ones that another call replaced.

| Go | Here | Why |
|---|---|---|
| `func ParseMediaType(v string) (mediatype string, params map[string]string, err error)` | `func ParseMediaType(v string, a mem.Allocator = context.allocator) (mediatype string, params map[string]string) cant NoMediaType, NoSlashAfterFirstToken, NoTokenAfterSlash, UnexpectedContentAfterMediaSubtype, InvalidMediaParameter, DuplicateParamName` | new memory; the tags are below |
| `func FormatMediaType(t string, param map[string]string) string` | the same with `a mem.Allocator = context.allocator` | new memory |
| `func ExtensionsByType(typ string) ([]string, error)` | `func ExtensionsByType(typ string, a mem.Allocator = context.allocator) []string cant` | new memory for the list |
| `func AddExtensionType(ext, typ string) error` | `func AddExtensionType(ext, typ string) cant MissingDot` | a tag |
| `func (e WordEncoder) Encode(charset, s string) string` | the same with `a mem.Allocator = context.allocator` | new memory in every case |
| `func (d *WordDecoder) Decode(word string) (string, error)`, `DecodeHeader` | `func (d *WordDecoder) Decode(word string, a mem.Allocator = context.allocator) string cant InvalidWord, InvalidHexByte, UnhandledCharset`, and `DecodeHeader` with the tag `UnhandledCharset` | new memory |
| `CharsetReader func(charset string, input io.Reader) (io.Reader, error)` | `CharsetReader func(charset string, input io.Reader) io.Reader cant` | nobody frees the reader that it returns, see its comment |

- The table of the built-in types is an array of constants, and not a map that the program fills when it starts. The first call of `TypeByExtension`, `ExtensionsByType` or `AddExtensionType` makes the maps and reads the files of the system, as in Go.
- **`ParseMediaType` gives no media type with an error.** Go returns it together with `ErrInvalidMediaParameter`; it is the metadata `mediatype` of that error here.
- The functions that parse return what is wrong as a value (`typeError`, `wrong`), and the exported ones fail with it.

On Windows the types come from the registry (`type_windows.vare`, Go's `type_windows.go`): the value `Content Type` of each key of `HKEY_CLASSES_ROOT` that begins with a dot, but `text/plain` for `.js`. `type_windows_test.vare` has what Go's `type_windows.go` gives the tests, and `TestTypesOfTheRegistry`, which writes keys below those of the user, reads the types from there and takes the keys away.

## Left out

| What | Why |
|---|---|
| `ErrInvalidMediaParameter` | the tag `InvalidMediaParameter` of `ParseMediaType` |
| `type_openbsd.go`, `type_freebsd.go`, `type_dragonfly.go`, `type_plan9.go` | other systems |

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `mime: no media type`, `mime: expected slash after first token`, `mime: expected token after slash`, `mime: unexpected content after media subtype` | the tags `NoMediaType`, `NoSlashAfterFirstToken`, `NoTokenAfterSlash` and `UnexpectedContentAfterMediaSubtype` of `ParseMediaType` | |
| `ErrInvalidMediaParameter` | its tag `InvalidMediaParameter` | `mediatype`, what Go returns with the error |
| `mime: duplicate parameter name` | its tag `DuplicateParamName` | `name` |
| `mime: extension %q missing leading dot` | the tag `MissingDot` of `AddExtensionType` | `ext` |
| `mime: invalid RFC 2047 encoded-word` | the tag `InvalidWord` of `WordDecoder.Decode` | |
| `mime: invalid hex byte %#02x` | its tag `InvalidHexByte` | `byte` |
| `mime: unhandled charset %q` | the tag `UnhandledCharset` of `WordDecoder.Decode` and of `WordDecoder.DecodeHeader` | `charset` |
| `base64.CorruptInputError` | the tag of `base64.Encoding.DecodeString`, passed on | `offset` |

## Memory

- `ParseMediaType` allocates one block for all the texts and the map. `FormatMediaType`, `WordEncoder.Encode`, `WordDecoder.Decode` and `DecodeHeader` allocate one string, freed with `strings.Free(s, a)`. Nothing stays allocated when a function fails.
- `ExtensionsByType` allocates the list, freed with `free(list, a)`; the strings in it belong to the package.
- `TypeByExtension` does not allocate: the text belongs to the package. (The first call of the three functions makes the tables, on the heap.)
- What a function needs only while it runs is in an array of 512 bytes on the stack (`scratch`), and in `context.temp` when it does not fit.

## SIMD

Go has no assembly for this package. These are loops over bytes, over texts that are short as a rule:

- **`isToken`, `isTSpecial` and `needsEncoding`** test each byte of a text against a set. Two tables of 16 entries, by the halves of the byte, give it for 16 or 32 bytes at once.
- **`qDecode` and `writeQString`** change single bytes and copy the others; a search for the next byte of the set and a copy would do the same.
- Base64 is the loop of `encoding/base64`.

What became of each is in `docs/SIMD.md`, "Every function of the PORT.md files".

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `encodedword_test.go` | 6, 3 benchmarks | 6 | the benchmarks (`varemara test` has none yet) |
| `mediatype_test.go` | 6, 2 benchmarks | 6 | the benchmarks |
| `type_test.go` | 7, 2 benchmarks | 7 | the benchmarks |
| `type_unix_test.go` | 1 | 1 | |
| `example_test.go` | 5 examples | | all: `varemara test` has no example tests. The program `20.9-mime` is made of them |

Three tests are of this port, in `varemara_test.vare`: `TestTags` (every tag with its route and its metadata), `TestMemory` (who owns what, under an allocator that counts) and `TestTypesStay`. 23 tests in all. The ported tests run under the leak check of the test runner: they free what the package makes. No test depends on the files of the system: as in Go, the tests put tables and files of their own in their place.

Programs under `testdata/run`: `20.9-mime`, whose lines are the ones of Go's examples for this package, `mime/quotedprintable` and `mime/multipart`. The package was also compared with Go's once, see `std/net/textproto/PORT.md`: of those texts 20536 were media types and 20204 encoded words.
