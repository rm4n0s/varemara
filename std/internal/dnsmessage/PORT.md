# `internal/dnsmessage`, ported

Source: Go 1.27.3, `reference/go/src/vendor/golang.org/x/net/dns/dnsmessage/message.go`, BSD 3-Clause, see `third_party/go/LICENSE`. It is the package that Go's `net` has in its `vendor` directory; here only `net` imports it.

## Changed

- **The end of a section is no error.** `p.Question()`, `p.AnswerHeader()` and the others return `ok`, false after the last record, where Go has `ErrSectionDone`. `SkipQuestion`, `SkipAnswer` and the others return it alone.
- **One tag for all that is wrong with a message**: `wellFormed.Malformed`, with Go's text as the metadata `why`. Go nests the part of the message in front of it ("unpacking header: id: ...").
- **The parser allocates nothing.** The strings of a `TXTResource` and the options of an `OPTResource` are parts of the message, which `Next` returns one after the other; `UnknownResource.Data` is a part of it too.
- **The methods of a `Builder` do not fail.** The first thing that is wrong is what `Builder.Finish` fails with (`Unpackable`, with `why`). `TXTResource` and `OPTResource` take their strings and options as arguments.
- **Compression** remembers the places of 48 suffixes in the message in place of a map of strings. The bytes are those of Go's for a message with fewer.
- `NewName` returns `ok` in place of an error, and `Name.Bytes` is a view.

## Left out

| What | Why |
|---|---|
| `Message`, `Resource`, `ResourceBody`, `Message.Pack`, `Message.AppendPack`, `Message.Unpack`, `Parser.Answer`, `Parser.AllAnswers` and those of the other sections, `Parser.AllQuestions` | a message as a tree of blocks: nothing but tests uses it |
| `GoString` and `String` of the types | `fmt` shows the numbers |
| `SVCBResource`, `HTTPSResource` and their parameters (`svcb.go`) | `net` does not ask for them; `UnknownResource` has their bytes |
| `MustNewName` | `NewName` with `ok` |

## Memory

`NewBuilder(buf, h)` takes the array over and `Finish` gives it to the caller; it frees it when it fails. Nothing else allocates.

## SIMD

Nothing: a message has a few hundred bytes, and its names are read label by label.

## Tests

Go's copy comes without its tests. `TestPack` compares a message with one record of each kind with the bytes that Go's package writes for it; `TestDamaged` reads that message cut off at every place and with every byte changed; `TestOPTPastItsLength` reads an OPT record whose options run past its length.
