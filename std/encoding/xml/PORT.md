# `encoding/xml`, ported

Source: Go 1.27.3, `reference/go/src/encoding/xml` (`xml.go`, `marshal.go`, `read.go`, `typeinfo.go`, and the tests `xml_test.go`, `marshal_test.go`, `read_test.go`, `atom_test.go`, `example_marshaling_test.go`, `example_test.go` and `example_text_marshaling_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

XML to and from the values of a program, and a parser of XML tokens, with name spaces. All of Go's package is here but the four error types (they are tags). The values are walked with `reflect`, as Go's are (step 41.3 of milestone M41, over the `reflect` of M40 and the embedded structs of M38).

`go run ./cmd/portcheck encoding/xml` prints nothing for this package.

## Changed

| Go | Here | Why |
|---|---|---|
| `func NewDecoder(r io.Reader) *Decoder` | `func NewDecoder(r io.Reader, a mem.Allocator = context.allocator) *Decoder` | the decoder and its buffers are memory of `a` |
| `func NewTokenDecoder(t TokenReader) *Decoder` | `func NewTokenDecoder(t TokenReader, a mem.Allocator = context.allocator) *Decoder` | the same, unless `t` is a `*Decoder` |
| | `func (d *Decoder) Free()`, `func (enc *Encoder) Free()`, `func FreeToken(t Token, a mem.Allocator)`, `func Free(v any, a mem.Allocator)` | not in Go, where the collector frees |
| `func (d *Decoder) Token() (Token, error)` | `func (d *Decoder) Token(a mem.Allocator = context.allocator) Token cant EOF` | the token is one block of `a` (see "Memory") |
| `func (d *Decoder) RawToken() (Token, error)` | `func (d *Decoder) RawToken(a mem.Allocator = context.allocator) Token cant EOF, InUnmarshalXML` | the same |
| `func CopyToken(t Token) Token` | `func CopyToken(t Token, a mem.Allocator = context.allocator) Token` | a copy is one block of `a`, with the strings of the token too: it outlives the decoder |
| `func (e StartElement) Copy() StartElement`, `CharData.Copy`, `Comment.Copy`, `ProcInst.Copy`, `Directive.Copy` | the same with `a mem.Allocator = context.allocator` last | new memory |
| `type TokenReader interface { Token() (Token, error) }` | `type TokenReader interface { Token(a mem.Allocator = context.allocator) Token cant EOF }` | the memory of the token is `a`; the end of the stream is the failure `EOF` |
| `CharsetReader func(charset string, input io.Reader) (io.Reader, error)` | `CharsetReader func(charset string, input io.Reader) io.Reader cant` | Go wraps its error as `xml: opening charset %q: %w`; here it is passed on as it is |
| `func Marshal(v any) ([]byte, error)` | `func Marshal(v any, a mem.Allocator = context.allocator) []byte cant` | the result is one block of `a` |
| `func MarshalIndent(v any, prefix, indent string) ([]byte, error)` | `func MarshalIndent(v any, prefix, indent string, a mem.Allocator = context.allocator) []byte cant` | the same |
| `func NewEncoder(w io.Writer) *Encoder` | `func NewEncoder(w io.Writer, a mem.Allocator = context.allocator) *Encoder` | the encoder and its buffer are memory of `a` |
| `func (enc *Encoder) Encode(v any) error`, `EncodeElement`, `EncodeToken`, `Flush`, `Close` | the same with `cant` in place of the result `error` | |
| `func EscapeText(w io.Writer, s []byte) error` | `func EscapeText(w io.Writer, s []byte) cant` | the failure is that of the writer |
| `func Unmarshal(data []byte, v any) error` | `func Unmarshal(data []byte, v any, a mem.Allocator = context.allocator) cant` | what it stores is memory of `a` |
| `func (d *Decoder) Decode(v any) error`, `DecodeElement(v any, start *StartElement) error` | `Decode(v any, a mem.Allocator = context.allocator) cant`, `DecodeElement(v any, start *StartElement, a mem.Allocator = context.allocator) cant NotAPointer, NilPointer, EOF` | the same |
| `func (d *Decoder) Skip() error` | `func (d *Decoder) Skip() cant` | |
| `type Marshaler interface { MarshalXML(e *Encoder, start StartElement) error }` | `MarshalXML(e *Encoder, start StartElement) cant` | |
| `type MarshalerAttr interface { MarshalXMLAttr(name Name) (Attr, error) }` | `MarshalXMLAttr(name Name, a mem.Allocator = context.allocator) Attr cant` | the `Value` of the attribute is memory of `a`, which the encoder gives back; the strings of its name are the method's own |
| `type Unmarshaler interface { UnmarshalXML(d *Decoder, start StartElement) error }` | `UnmarshalXML(d *Decoder, start StartElement, a mem.Allocator = context.allocator) cant` | what the value keeps is memory of `a`: the method hands it on to `d.DecodeElement(&x, &start, a)`. The `start` that it is given is a copy of its own |
| `type UnmarshalerAttr interface { UnmarshalXMLAttr(attr Attr) error }` | `UnmarshalXMLAttr(attr Attr, a mem.Allocator = context.allocator) cant` | the same |
| `encoding.TextMarshaler` and `TextUnmarshaler` | as in `encoding` of this library (`MarshalText(a) []byte cant`, `UnmarshalText(text []byte, a) cant`) | |
| `var HTMLEntity map[string]string`, `var HTMLAutoClose []string` | the same | |

How the package works, where that is not as in Go:

- **Reflection.** The values are walked with `reflect`, as in Go: the fields of a struct and their tags, `Interface`-free reads (`reflect.TypeAssert`, which asks for the methods of a value without copying it), `Set` and `New` for what is decoded. A program that imports `encoding/xml` carries the descriptions that `reflect` reads, as `text/template` does (SPEC §21, "What reflect reads"): see `docs/GUIDE.md` for the size.
- **The cache of types is an arena of each `Encoder` and `Decoder`.** Go keeps the `typeInfo` of each type in a `sync.Map` for as long as the program runs. Here no package has memory that nobody frees: each `Encoder` and each `Decoder` has an arena and a map in it that hold the `typeInfo`, the fields, their index paths, their parents and the tags that they read, and `Free` gives it back. `Marshal` and `Unmarshal` make an `Encoder` and a `Decoder`, so they read the types again at each call. A program that marshals many values keeps the `Encoder`.
- **Embedded structs** (M38) are Go's: the fields of an embedded struct, or of a pointer to one, are fields of the struct that holds it, and a name that two of them have is settled by the depth (the shallower wins; two at one depth are the failure `TagPath`, with the two fields and their tags). Marshaling skips the fields behind a nil embedded pointer; unmarshaling makes the pointer (`reflect.New` from the allocator `a`) when an element for one of its fields comes. An embedded struct that is not exported has its exported fields; an embedded pointer to one cannot be set, as in Go. The tests of both are in `varemara_test.vare` (`TestEmbedded...`).
- **A token that the decoder reads lies in memory that the next token replaces** (`scratch`, an arena of the decoder that is emptied by each read). `Token` and `RawToken` pack it into one block of the allocator that they are given. Everything that the decoder keeps from one token to the next is copied: the names of the open elements and of the name spaces are kept once each (`interner`, `memory.vare`, an arena: the memory of the decoder grows with the number of different names, not of elements), the URL of a name space is a block that is given back when the name space is closed.
- **The `start` of `UnmarshalXML` is a copy.** A method that is given a `StartElement` may read more tokens before it uses it, which would replace the memory of the one that the decoder read. The copy is a block of the decoder, given back when the method returns.
- **No `goto`.** Go's `rawToken` jumps back with `goto HandleB` to treat the byte after a `<` that does not begin a comment; here the label is a loop and the jump is `continue HandleB`.
- **`[]byte("...")` constants are strings** (`escQuot`, `begComment`, ...), which are written through a view of their bytes (`bytesOf`).
- **The printer never fails in a `Write`.** Go's `printer` keeps the error of the writer in `p.err` and returns it from every `Write` after it. A function that can fail has its error unused when its caller is the printer itself, so `Write`, `WriteString` and `WriteByte` of the printer keep a copy of the error and `cachedWriteError` (which Go has too) fails with it, where Go's callers look at the error of a write. The writes after a failure do nothing, as in Go; the first error reaches the caller of `Encode`, `EncodeToken` or `Close` as it does in Go, from the same `cachedWriteError` of Go's code.
- **`StartElement.Attr` is a `[]Attr`**, a view. A `MarshalXML` that adds an attribute makes a new slice (Go appends to the one that it got).
- **The depth of `Unmarshal` is 200** (the tag `Depth`, QUESTIONS 399), not Go's 10000: the frame of `unmarshal` is about 4.3 KB natively, and about 15 KB through an `UnmarshalXML` that calls `DecodeElement`, so that 10000 levels do not fit the stack of a thread under every backend and the sanitizers. For a module of WebAssembly, whose engine has about 1 MB for calls, it is 60 (`depth_wasm32.vare`), where Go has `maxUnmarshalDepthWasm` of 5000. `TestDepth` has three quarters of the limit, which decode, and five quarters, which fail.

## Left out

| What | Why |
|---|---|
| `SyntaxError`, with `SyntaxError.Error` | the tag `Syntax` of `Decoder.syntaxError` (next section) |
| `UnmarshalError`, with `UnmarshalError.Error` | the tags of `Decoder.unmarshal` and `copyValue`: `ElementType`, `ElementSpace`, `Depth`, `UnknownType` and `CannotUnmarshal` |
| `UnsupportedTypeError`, with `UnsupportedTypeError.Error` | the tag `Unsupported` of `printer.marshalValue` and `printer.marshalSimple` |
| `TagPathError`, with `TagPathError.Error` | the tag `TagPath` of `addFieldInfo` |
| `tinfoMap`, the `sync.Map` of `typeinfo.go` | an arena of each `Encoder` and `Decoder`, see above |
| `maxUnmarshalDepthWasm` | see above |

## Errors and their tags

A failure has the tag that is named after Go's error, in the function that makes it (the route ends in `Function.Tag`; a function that only passes an error on lists none). A message is a constant: Go's text is the message and the metadata together. `HasRoute(Decoder.syntaxError.Syntax)` finds a syntax error from any function that reads.

| Go | Here | Metadata |
|---|---|---|
| `SyntaxError{Msg, Line}` | `Syntax` of `Decoder.syntaxError`, message `XML syntax error`; Go's text is `XML syntax error on line <line>: <msg>` | `msg`, `line` |
| `io.EOF` of `Token`, `RawToken`, of a `TokenReader` | `EOF` of `Decoder.Token` and `Decoder.RawToken`; the end of the element of an `UnmarshalXML` is `EOF` of `Decoder.eofError` | |
| `io.EOF` of `Decode`, `DecodeElement`, `Unmarshal` | `EOF` of `Decoder.DecodeElement` | |
| `xml: unsupported version "2.0"; only version 1.0 is supported` | `Version` of `Decoder.versionError` | `version` |
| `xml: encoding "x" declared but Decoder.CharsetReader is nil` | `Charset` of `Decoder.charsetError` | `encoding` |
| the error of `CharsetReader`, wrapped as `xml: opening charset "x": %w` | the error of the function, as it is | |
| `errRawToken` | `InUnmarshalXML` of `Decoder.RawToken` | |
| `errors.New("non-pointer passed to Unmarshal")`, `errors.New("nil pointer passed to Unmarshal")` | `NotAPointer`, `NilPointer` of `Decoder.DecodeElement` | |
| `UnmarshalError("expected element type <a> but have <b>")` | `ElementType` of `Decoder.unmarshal` | `want`, `have` |
| `UnmarshalError("expected element <a> in name space x but have y")` | `ElementSpace` of `Decoder.unmarshal` | `name`, `want`, `have` |
| `errUnmarshalDepth` | `Depth` of `Decoder.unmarshal` | |
| `errors.New("unknown type " + t)` | `UnknownType` of `Decoder.unmarshal` | `typeName` |
| `errors.New("cannot unmarshal into " + t)` | `CannotUnmarshal` of `copyValue` | `typeName` |
| the `*strconv.NumError` of a number | passed on: `strconv.ParseInt.Syntax`, `ParseUint`, `ParseFloat`, `ParseBool` | those of `strconv` |
| `xml: %s.UnmarshalXML did not consume entire <%s> element` | `NotConsumed` of `Decoder.unmarshalInterface` | `typeName`, `element` |
| the error of an `UnmarshalXML`, `UnmarshalXMLAttr`, `UnmarshalText`, `MarshalXML`, `MarshalXMLAttr`, `MarshalText` | that error, as it is | |
| `TagPathError{Struct, Field1, Tag1, Field2, Tag2}` | `TagPath` of `addFieldInfo` | `typeName`, `field1`, `tag1`, `field2`, `tag2` |
| `xml: invalid tag in field %s of type %s: %q` | `InvalidTag` of `structFieldInfo` | `field`, `typeName`, `tag` |
| `xml: namespace without name in field ...` | `NoName` of `structFieldInfo` | `field`, `typeName`, `tag` |
| `xml: trailing '>' in field %s of type %s` | `TrailingGT` of `structFieldInfo` | `field`, `typeName` |
| `xml: %s chain not valid with %s flag` | `ChainFlag` of `structFieldInfo` | `chain`, `flags` |
| `xml: name %q in tag of %s.%s conflicts with name %q in %s.XMLName` | `NameConflict` of `structFieldInfo` | `name`, `typeName`, `field`, `xmlName`, `fieldType` |
| `UnsupportedTypeError{Type}` | `Unsupported` of `printer.marshalValue` and of `printer.marshalSimple` | `typeName` |
| `xml: EncodeElement of StartElement with missing name` | `NoStartName` of `printer.marshalValue` | |
| nothing: Go has no limit on the depth of `Marshal` | `Depth` of `printer.marshalValue` and of `printer.marshalAttr` | |
| `xml: %s.MarshalXML wrote invalid XML: <%s> not closed` | `NotClosed` of `printer.marshalInterface` | `typeName`, `tag` |
| `xml: start tag with no name`, `xml: end tag with no name` | `NoName` of `printer.writeStart`, of `printer.writeEnd` | |
| `xml: end tag </%s> without start tag` | `NoStart` of `printer.writeEnd` | `name` |
| `xml: end tag </%s> does not match start tag <%s>` | `Mismatch` of `printer.writeEnd` | `name`, `start` |
| `xml: end tag </%s> in namespace %s does not match start tag <%s> in namespace %s` | `MismatchSpace` of `printer.writeEnd` | `name`, `space`, `start`, `startSpace` |
| `xml: EncodeToken of Comment containing --> marker` | `InvalidComment` of `Encoder.EncodeToken` | |
| `xml: EncodeToken of ProcInst xml target only valid for xml declaration, first token encoded` | `ProcInstXML` of `Encoder.EncodeToken` | |
| `xml: EncodeToken of ProcInst with invalid Target` | `InvalidTarget` of `Encoder.EncodeToken` | `target` |
| `xml: EncodeToken of ProcInst containing ?> marker` | `InvalidInst` of `Encoder.EncodeToken` | |
| `xml: EncodeToken of Directive containing wrong < or > markers` | `InvalidDirective` of `Encoder.EncodeToken` | |
| `xml: EncodeToken of invalid token type` | `InvalidToken` of `Encoder.EncodeToken` | |
| `xml: bad type for comment field of %s` | `BadComment` of `printer.marshalStruct` | `typeName` |
| `xml: comments must not contain "--"` | `DashDash` of `printer.marshalStruct` | |
| `unclosed tag <%s>` | `Unclosed` of `printer.Close` | `tag` |
| `use of closed Encoder` | `Closed` of `printer.cachedWriteError` | |
| an error of the reader or of the writer | passed on; a writer that fails is also kept by the printer (a copy) and every later `Encode` fails with it | |

- **The depth of `Marshal` is 500 values** (the tag `Depth`, QUESTIONS 457; 125 in a module of WebAssembly), where Go has no limit and relies on its stack that grows (to 1 GB, and then a fatal error). A struct, a slice or an array, the value that a pointer or an interface holds, and a slice of slices in an attribute each count one while they are written, through `Marshal`, `Encode`, `EncodeElement` and the `MarshalXML` methods of the program (they go through the same printer); a nil value counts none. A chain of 10000 values was a segmentation fault; the weakest build (clang over C without optimization) passed 1400 pointers or 950 slices of structs (1900 values), so 500 is a third of the first, and leaves room for the frames of the methods of a program. It writes back what `Unmarshal` reads (200 elements are 402 values of a slice of structs). `TestMarshalDepth` has the value at the limit, over it, and 20 times over it (where the stack ended before), for pointers, slices of structs, slices of slices (also as an attribute) and a `MarshalXML` that encodes its child, in every build of the matrix.

The names of types in the metadata (`typeName`) are those of `reflect.Type.String`: `map[string]int`, `main.T`.

## Memory

- `NewDecoder(r, a)` allocates the decoder (one block of `a`), the buffer, the stack of open elements (a block for each level, kept for reuse), the name spaces that are open, an arena for the names that it met and one for the token that it is reading, the cache of types, and a `bufio.Reader` when `r` is not an `io.ByteReader`. `Free` gives all of it back and does not touch the reader. `NewTokenDecoder(t, a)` is the same without the reader; when `t` is a `*Decoder` it is that decoder and takes nothing.
- `Token(a)` and `RawToken(a)` allocate the token: one block of `a` (a start element: the struct, the attributes and the bytes of all the strings; an end element and a processing instruction: the struct and the bytes of their strings; the other tokens: the slice). The bytes of `CharData`, `Comment`, `Directive` and `ProcInst.Inst` are the decoder's and are good until the next call. `FreeToken(t, a)` gives the block back; it does nothing for a token that is not one of the six types. `CopyToken(t, a)` is a block with the bytes in it too.
- `StartElement.Copy(a)` makes the block of the attributes (free it with `free(e.Attr, a)`); `CharData.Copy(a)`, `Comment.Copy(a)`, `Directive.Copy(a)` and `ProcInst.Copy(a)` the bytes.
- `Unmarshal(data, v, a)`, `Decode(v, a)` and `DecodeElement(v, start, a)` take every string, `[]byte`, slice and pointed-to value that they store from `a`, and give back to `a` what they replace (a string, a `[]byte`, the block of a slice that grew). `Free(&v, a)` gives all of it back and leaves the value zero: the exported fields and the embedded structs, not a field with the tag `-`, a map, a function or an interface. The value is therefore zero when `Unmarshal` starts, or holds memory of that allocator; a value with parts of another kind (a constant string as a default) is unmarshaled with an arena as `a`. A type with `UnmarshalXML`, `UnmarshalXMLAttr` or `UnmarshalText` took memory that only it knows: `Free` calls its method `Free(a)` or `Free()` when it has one.
- **What a failed `Unmarshal` leaves** (M41 review): the value holds everything that was stored before the failure, as it does after a success, and every part of it is reachable from the value, so `Free(&v, a)` gives back everything that `Unmarshal` took from `a` and a tracking allocator shows no block left. Go leaves the element of a slice that failed past the length of the slice, for the collector; here that is a leak that no `Free` can find, so the element is given back by the rules of `Free` (a type with `UnmarshalXML`, `UnmarshalXMLAttr` or `UnmarshalText` through its method `Free`) and made zero, and the slice has the length that it had before the element (the room of the slice stays, and `Free` gives it back). A pointer that `Unmarshal` allocated is linked into the value when it is made, so a failure after it leaves nothing outside. The text, the comments and the raw XML that are collected for an element, the copy of the start element that an `UnmarshalXML` gets, and the buffer of the raw XML belong to the call or to the decoder and are given back when the function returns or when `Unmarshal` frees the decoder (with `Decode` and `DecodeElement` the decoder is the caller's: `d.Free()`). A method of the program that fails must leave its value in a state that its `Free` can give back (zero, or what it kept); `Unmarshal` does not look into it. The error is the caller's, held by the variable that has it. A name (`Name`, `XMLName`) or an attribute (`Attr`) that is stored again, because the element or the attribute comes twice, gives back what it replaces, as strings and byte slices do. `TestUnmarshalFailureLeavesNothing` has the table: 19 targets (a slice of structs and of pointers, nested slices, a map, an interface, embedded structs with and without pointers, `,any`, `,any,attr`, `,attr`, `,chardata`, `,comment`, `,innerxml`, the three kinds of method of the program) by every place of every document that is cut short there, has a bad entity, a byte that is not UTF-8 or an end tag that does not match put there; `TestUnmarshalFailureDepth` has the limit of depth, 150 levels with an error at the bottom and a megabyte of attribute; all of them count the blocks left after `Free`.
- `Unmarshal` reads `data` through a reader of its own (`sliceReader`) and copies nothing of it; the decoder is made and freed inside the call.
- `Marshal(v, a)` and `MarshalIndent(v, prefix, indent, a)` allocate the result: one block of `a`, which the caller frees with `free(b, a)`. Everything else that they take is given back before they return, also when they fail.
- `NewEncoder(w, a)` allocates the encoder (one block of `a`), its buffer (4096 bytes), the cache of types and the names of the open elements. `Free` gives them back, without flushing: call `Flush` or `Close` first. `Encode`, `EncodeElement` and `EncodeToken` keep nothing of what they are given: the names of the open elements and the prefixes of name spaces are copies.
- What a `MarshalXML` is given as `start` (its attributes) is the encoder's, good until the method returns; the `Value` of the attribute that a `MarshalXMLAttr` returns, and the bytes of a `MarshalText`, are blocks of the allocator that the encoder passes (`a` of the `Encoder`), which it gives back after it has written them.
- `Skip`, `InputOffset`, `InputPos` and `EscapeText` do not allocate (`EscapeText` through a writer: what the writer does).

## SIMD

Go's package has no assembly. The versions with vectors work on the runs of plain bytes, which are found with `internal/bytescan` (`XMLRun`, `XMLTextRun`, `XMLDataRun`, `XMLCharRun` and `XMLNameRun`, 16 bytes at once, 32 with AVX2 once a run has gone on), by the method of Go's assembly for a search of a byte (`indexbyte_amd64.s`). The decoder reads through a window of the input (`xml_simd.vare`: `sliceReader`, `Decoder.window` and `Decoder.consume`), so that a run is looked for in memory and not through `ReadByte`. The window exists where the reader shows the bytes that it has read: a `bufio.Reader` (the decoder's own or the program's) and the reader of `Unmarshal` (`sliceReader`). Over another `io.ByteReader` (a `strings.Reader`, a `bytes.Reader`) the decoder reads one byte at a time as Go does, and the versions are not used for the decoding (QUESTIONS 404); the encoder's escaping is not tied to a reader. A version is inside the function that has it, behind `simd.Enabled()` and a length, and takes the run only after the first bytes, so that a text full of special bytes costs a comparison more for a byte and no call. The ported body is what is left when the run is empty or short. The Generic copies are in `simd_test.vare` (`textGeneric`, `readNameGeneric`, `escapeTextGeneric`, `escapeStringGeneric`, `isNameGeneric`): they are the reference of the tests that compare the two on random and on constructed texts, and the other half of every benchmark pair of `bench_simd_test.vare`. A function that only chose between two costs a frame, which changes the route of an error and the stack of a recursion under the sanitizers.

| Function | With vectors |
|---|---|
| `Decoder.text` (the text of `CharData`, of an attribute value and of a comment) | the runs without `<`, `&`, `]`, `>`, the carriage return, the newline and the quote of the value are skipped (`XMLDataRun`), and the runs of one-byte characters that need no check of the character range (`XMLCharRun`) |
| `Decoder.readName` | the run of the bytes of a name is skipped (`XMLNameRun`) |
| `isName`, `isNameString` | the run of the bytes of a name is skipped |
| `escapeText` (behind `EscapeText`, `Encoder.EscapeText` of the printer, the text and the attributes of `Marshal`) and `printer.EscapeString` | the runs of printable ASCII without `"`, `'`, `&`, `<` and `>` are written at once (`XMLRun`, and `XMLTextRun` where the newline stays) |
| `Decoder.rawToken`, `Decoder.space`, `Decoder.getc`, `Decoder.ungetc`, `Decoder.attrval`, `Decoder.nsname`, `Decoder.name` | none: single bytes and branches of the state of the decoder; the loops of them are the ones above |
| `emitCDATA`, `procInst` | none: a search for `]]>` and for a quote in a few bytes, through `bytes.Index` and `strings.Index`, which have versions |
| `fieldInfo.value`, `structFieldInfo`, `addFieldInfo`, `typeCache` | none: they look through the fields of a type, not the bytes of a text |
| `printer.marshalStruct`, `printer.marshalValue`, `Decoder.unmarshal` | none: the walk of values through `reflect` |

Measured in `docs/SIMD.md` (`encoding/xml`), with gcc, clang and the native backend, each against its Generic copy, the least of 3 runs of 300 ms. `EscapeText` of 64 bytes is 5.7, 5.3 and 17.4 times as fast, of 1024 bytes 31.6, 25.8 and 56.3 times, and of text with a special byte in every few it is 1.4 to 1.7 times as fast through C and 3.9 to 4.2 through the native backend; `EscapeString` is 2.1 to 3.1 times as fast at 64 bytes and 11 to 58 at 1024 and more; `DecodeText` 3.3 to 4.0 at 64 bytes and 29 to 77 at 1024 and more; `ReadName` 3.0 to 3.1 at 64 bytes and 8.7 to 34 at 1024 and more; `IsName` 16.7 to 20 at 64 bytes and 44 to 67 at 1024 and more. At 8 bytes no version is called (the run is begun at 16), and the ratios of 0.89 to 1.10 there are the noise of the measure; the rows of "often-N" are texts with a byte to escape in every 16, where the runs are short, and `EscapeText` is below 1.5 through C there at 64 bytes (1.38 and 1.47): the runs are shorter than 64 bytes, which the rule does not count. `-no-simd` makes the functions run the ported loops, and the tests of the package run with it in the variant of the end-to-end tests that has it.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `xml_test.go` | 42 (1 benchmark) | 42 (1) | |
| `read_test.go` | 23 | 23 | |
| `marshal_test.go` | 18 (2 benchmarks) | 18 (2) | the row of `marshalErrorTests` that has a `chan bool` (no `chan` type, SPEC P15) |
| `atom_test.go` | data of the tests | all, in `atom_test.vare` | |
| `example_test.go`, `example_marshaling_test.go`, `example_text_marshaling_test.go` | 5 examples | 5 (`example_test.vare`, `package xml_test`) | |

All 83 tests, the 3 benchmarks and the 5 examples of Go are here. The changes that the conventions make to the test files: an allocator is the last argument of every call and the tests use `context.allocator` where Go has no argument (`Unmarshal(data, &v, a)`); a value that a call returns in memory of the allocator (a `Marshal` result, a `Token`, a value that `Unmarshal` filled) is freed with `free`, `FreeToken` or `Free`; `[]byte(s)` and `string(b)` are `strings.Bytes` and `strings.FromBytes`; `fmt.Sprintf`-built texts are `strings.Concat`; the errors that Go compares with `reflect.DeepEqual` and `errors.As` are compared by their tags and metadata. `TestUnmarshalFeed`, `TestMarshalFeed` and the rest use `Feed`, `Entry`, `Link`, `Person` and `Text` of `read_test.vare`, and the tests of `marshal_test.vare` use `MyInt`. `TestCVE202228131` expects the tag `Depth` (route `Decoder.unmarshal.Depth`). `TestCVE202230633` (17 million open elements) takes its memory from `mem.Heap()`, because the tracking allocator of a test keeps a record for every block, which is more than the test may take, and gives all of it back.

Added, in `varemara_test.vare` (20 tests): the token as one block and what outlives the decoder (`TestTokenIsOneBlock`, `TestTokenOutlivesTheDecoder`), `Marshal` as one block (`TestMarshalIsOneBlock`), `Free` of a decoded value, the second `Unmarshal` over a value that holds what the first stored, and `Free` after a failure (`TestUnmarshalFree`, `TestUnmarshalAgainOverWhatItStored`, `TestUnmarshalFailureThenFree`, and, from the review of M41, `TestUnmarshalFailureLeavesNothing`, `TestUnmarshalFailureState`, `TestUnmarshalFailureDepth`, `TestUnmarshalDuplicateNames`, and `TestMarshalDepth` for the limit of `Marshal`), embedded structs with and without pointers and their names (`TestEmbeddedStructs`, `TestEmbeddedNames`), two threads that each have their own decoder (`TestParallel`), a document of 20000 lines (`TestHuge`) and the limit of depth (`TestDepth`), the tags with their routes and metadata (`TestTagsOfTheDecoder`, `TestTagsOfTheTypes`, `TestTagsOfTheEncoder`), and the reader of `Unmarshal` (`TestSliceReader`). In `simd_test.vare` (5 tests): the five versions against their Generic copies. 108 tests in all: 83 of Go's and 25 of the port, with 13 benchmarks (3 of Go's and the 10 of the pairs of `bench_simd_test.vare`), and the 5 examples.
