# `internal/idna`, ported in part

Source: Go 1.27.3, `reference/go/src/vendor/golang.org/x/net/idna` (`punycode.go` and the profile `Punycode` of `idna.go`), BSD 3-Clause, see `third_party/go/LICENSE`. It is a package that Go's standard library has in its `vendor` directory. Here only `internal/httpguts` imports it.

It writes the name of a host that is not ASCII with the letters of ASCII: `bücher.de` becomes `xn--bcher-kva.de`. `portcheck` does not know packages of the `vendor` directory, so it does not check this one.

**Why only a part.** `Request.Write` uses the profile `Punycode`, which changes each label that is not ASCII and nothing else. That profile needs no table. The client uses the profile `Lookup` too, which folds a name to small letters, puts it into the normal form NFC, and refuses characters that a name must not have. It needs the tables of `tables17.0.0.go` (300 KB of source), the trie over them, and the package `unicode/norm` of `golang.org/x/text` with tables of its own. Step 22.7 has to decide about it; the question is written down.

## Changed

- `idna.Punycode.ToASCII(s)` is the function `ToASCII(s, a)`. There is no type `Profile`.
- The decoder is not exported. It is there to check a label that starts with `xn--`, as Go does.

## Left out

| What | Why |
|---|---|
| `Profile`, `New`, `Option` and the options, `Lookup`, `Display`, `Registration` | they need the tables |
| `ToUnicode`, `Punycode.ToUnicode` | nothing in `net/http` shows a name |
| `UnicodeVersion` | there are no tables |

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `idna: invalid label %q` | the tag `InvalidLabel` of `ToASCII` | `label` |

## Memory

`ToASCII` allocates one string, freed with `strings.Free(s, a)`. When it fails there is no memory left.

## SIMD

Nothing: a label has at most some dozens of letters. The search for a byte that is not ASCII is the one of `net/http/internal/ascii`, `Is`.

## Tests

Go's copy in the `vendor` directory comes without its tests. They are from the module `golang.org/x/net` v0.62.0, which has the same licence.

| File of the module | Tests there | Ported | Left out |
|---|---|---|---|
| `idna/punycode_test.go` | 2 | 2 | |

One test is of this port, `TestToASCII`. 3 tests in all. The results for names of hosts were compared with the ones of Go's `Request.Write`, see `std/net/http/PORT.md`.
