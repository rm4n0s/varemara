# `net/http`, ported in part: the messages

Source: Go 1.27.3, `reference/go/src/net/http` (`header.go`, `request.go`, `response.go`, `cookie.go`, `clone.go`, `status.go`, `method.go`, `transfer.go`, and the functions of `http.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

The package reads and writes the messages of HTTP/1.0 and HTTP/1.1: requests and responses with their headers, cookies, forms, bodies and trailers. It has no client and no server yet. They come with the steps of the next table, and are built on these types.

`go run ./cmd/portcheck net/http` is not silent yet. What it prints as missing belongs to one of these groups, and to no other:

| Step | What comes | Go's files |
|---|---|---|
| 22.7 | the client, its redirects and its jar of cookies, the transport with its pool of connections and its proxies, the functions that send one request | `client.go`, `jar.go`, `transport.go`, `roundtrip.go`, `clientconn.go` |
| 22.8 | the server with its handlers, the multiplexer and the patterns with their path values, the control of a response, the limits of a body for a handler, the writing of a cookie to a response, the protection against requests of other origins | `server.go`, `pattern.go`, `mapping.go`, `routing_index.go`, `routing_tree.go`, `responsecontroller.go`, `csrf.go`, and the function of `cookie.go` and the one of `request.go` that take the writer of a response |
| 22.9 | files and directories, the type of a content, the transport for files, the packages `httptest` and `httputil` | `fs.go`, `sniff.go`, `filetransport.go` |

The fields `TLS` of the two messages come with `crypto/tls`. `Request.Pattern` comes with step 22.8.

## Changed

**Who owns what.** This is the largest difference. In Go a message is a web of blocks that the collector frees.

- A `Header` owns its keys and its values, as `textproto.MIMEHeader` and `url.Values` do. `Add` and `Set` copy them. `Header.Free` gives a header back, `Clone(a)` copies one.
- A `Request` and a `Response` own an arena. Everything that belongs to them is in it: the header, the strings, the URL, the trailer, the reader of the body, the forms. `ReadRequest`, `NewRequest` and `ReadResponse` make them, and one `Free` closes the body, removes the files of a form and gives everything back. `Body.Close` alone frees nothing.
- A `Request` that a program writes as a literal has no arena. It gets one at the first call that needs memory (`ParseForm`, `BasicAuth`, `FormValue`), from `context.allocator`, and the same `Free` gives it back. Its fields stay the program's.
- `Free` does not close a body again that `Write` closed. The `Close` of some types gives back their memory, and a second one is not allowed there.
- A server does not free the arena of a request. `Request.finish` ends the request, `Arena.Reset` empties the arena and keeps its first chunk, and `readRequest` reads the next request into it. Both functions are not exported. `TestReuseMemory` reads five requests like those of a browser, with their forms, and only the first one allocates. A chunk has 8 KB.

**Signatures.**

| Go | Here | Why |
|---|---|---|
| `type Header map[string][]string` | `type Header map[string][dynamic]string` | the lists grow |
| `func (h Header) Add(key, value string)`, `Set` | `func (h *Header) Add(key, value string)`, `Set` | they make the map when it is nil |
| `func (h Header) Clone() Header` | `func (h Header) Clone(a mem.Allocator = context.allocator) Header` | new memory |
| `func CanonicalHeaderKey(s string) string` | the same with `a mem.Allocator = context.allocator` | new memory |
| `func ReadRequest(b *bufio.Reader) (*Request, error)` | `func ReadRequest(b *bufio.Reader, a mem.Allocator = context.allocator) *Request cant EOF, UnexpectedEOF` | new memory |
| `func ReadResponse(r *bufio.Reader, req *Request) (*Response, error)` | `func ReadResponse(r *bufio.Reader, req *Request, a mem.Allocator = context.allocator) *Response cant UnexpectedEOF, MalformedResponse, MalformedStatusCode, MalformedVersion` | new memory |
| `func NewRequest(method, url string, body io.Reader) (*Request, error)` | `func NewRequest(method, url string, body io.Reader, a mem.Allocator = context.allocator) *Request cant InvalidMethod` | new memory |
| `func (r *Request) Clone(ctx context.Context) *Request` | `func (r *Request) Clone(a mem.Allocator = context.allocator) *Request` | there is no `context.Context`, and the copy is new memory |
| `GetBody func() (io.ReadCloser, error)` | `GetBody func(a mem.Allocator) io.ReadCloser cant` | the body is new memory, of the request that it is for |
| `func (r *Request) Cookies() []*Cookie`, `CookiesNamed`, `Cookie`, `func (r *Response) Cookies`, `func ParseCookie`, `ParseSetCookie` | the same with `a mem.Allocator = context.allocator` | the result is one block, see "Memory" |
| `func (r *Response) Location() (*url.URL, error)` | `func (r *Response) Location(a mem.Allocator = context.allocator) *url.URL cant NoLocation` | new memory |
| `func (r *Request) FormFile(key string) (multipart.File, *multipart.FileHeader, error)` | `func (r *Request) FormFile(key string, a mem.Allocator = context.allocator) (multipart.File, *multipart.FileHeader) cant HandledByReader, MissingFile` | the open file is new memory; the header belongs to the request |
| `func (c *Cookie) String() string` | the same with `a mem.Allocator = context.allocator` | new memory |
| | `func (h Header) Free()`, `func (r *Request) Free()`, `func (r *Response) Free()` | not in Go, where the collector frees |
| | `func IsLineTooLong(err error) bool`, `IsBodyReadAfterClose`, `IsMaxBytes` | these errors have tags of functions that are not exported |

**What behaves in another way.**

- **The first byte of a body of unknown length is waited for.** A `GET`, `HEAD`, `DELETE`, `OPTIONS`, `PROPFIND` or `SEARCH` usually has no body, and some servers do not understand one. So before it writes the header Go reads one byte of a body whose length nobody gave, in another goroutine, and goes on without it after 200 ms. Here `Write` reads the byte and waits for it. The bytes on the wire are the same for every body that answers in time. A program that writes to the body only after it has seen the response must say that there is a body: it sets `TransferEncoding` to `chunked`, or `ContentLength`. Then nothing is read first (`TestRequestWriteWaitsForBody`).
- **`Read` gives bytes or an error, never both.** Where a body in Go gives its last bytes together with `io.EOF`, the next `Read` here has the tag `EOF`. `onHitEOF` and the state of the connection know the end already with the last bytes, as in Go. An error in the trailer is the error of the `Read` after the last bytes, and of `Close` when nobody reads on.
- **A line of a chunk that is too long stays in the buffer.** `bufio.Reader.ReadSlice` takes nothing when it fails with `BufferFull`, and in Go it takes the whole buffer. The body is broken in both, and the connection is not used again.
- **A name of a host that is not ASCII** is written with the profile Punycode, as in Go, and needs no tables (`std/internal/idna/PORT.md`).
- **`User-Agent`** is `Go-http-client/1.1` still, when the program sets none: the bytes of a request are those of Go.
- A `Cookie` whose `Expires` names unknown zones can make at most 1000 of them in a program (`std/time/PORT.md`).
- `NewRequest` knows the length of a `*bytes.Buffer`, `*bytes.Reader` and `*strings.Reader`, as Go. A body that a program wrapped with `io.NopCloser` itself is not known to be in memory. The header is then flushed once more.
- The settings of `GODEBUG` are gone (`httpcookiemaxnum`, `httplaxcontentlength`, `multipartmaxheaders` and others). A header has at most 3000 cookies, and an empty `Content-Length` is an error.
- `TimeFormat` stands in `header.vare`. In Go it is in `server.go`.

## Left out

| What | Why |
|---|---|
| `Request.Context`, `Request.WithContext`, `NewRequestWithContext`, the field `Request.Cancel` | the token of `context.cancel` ends what waits |
| `Protocols`, `HTTP2Config`, `Pusher`, `PushOptions` | HTTP/2 and HTTP/3 are not ported |
| `ErrNoCookie`, `ErrNoLocation`, `ErrMissingFile`, `ErrNotMultipart`, `ErrMissingBoundary`, `ErrLineTooLong`, `ErrBodyReadAfterClose` | tags, see the next section |
| `ProtocolError`, `ErrNotSupported`, `ErrUnexpectedTrailer`, `ErrHeaderTooLong`, `ErrShortBody`, `ErrMissingContentLength` | deprecated in Go; nothing returns them, or the tags `NotMultipart` and `MissingBoundary` stand for them |
| the calls of `net/http/httptrace` in `Request.Write` | the traces hang on a `context.Context` |

## Errors and their tags

The text of an error is the one of Go. Where Go puts a value into the text, it is metadata here.

| Go | Here | Metadata |
|---|---|---|
| `io.EOF`, `io.ErrUnexpectedEOF` of `ReadRequest` | its tags `EOF` (there is no request) and `UnexpectedEOF` | |
| `malformed HTTP request %q`, `invalid method %q`, `malformed HTTP version %q`, `too many Host headers` | the tags `MalformedRequest`, `InvalidMethod`, `MalformedVersion`, `TooManyHosts` of `readRequest` | `line`; `method`; `version` |
| `errTooLarge` | the tag `HeaderTooLarge` of `readRequest` and `TrailerTooLarge` of `fixTrailer`, for the server | |
| `malformed HTTP response %q`, `malformed HTTP status code %q`, `malformed HTTP version %q`, `io.ErrUnexpectedEOF` of `ReadResponse` | its tags `MalformedResponse`, `MalformedStatusCode`, `MalformedVersion`, `UnexpectedEOF` | `line`; `status`; `version` |
| `message cannot contain multiple Content-Length headers; got %q` | the tag `MultipleContentLength` of `fixLength` | `first`, `other`: two values that differ |
| `bad Content-Length %q`, `invalid empty Content-Length %q` | the tags `BadContentLength`, `EmptyContentLength` of `parseContentLength` | `value` |
| `unsupported transfer encoding: %q`, `too many transfer encodings: %q` | the tags `UnsupportedTransferEncoding`, `TooManyTransferEncodings` of `transferReader.parseTransferEncoding` | `coding` |
| `bad trailer key %q` | the tag `BadTrailerKey` of `fixTrailer` | `key` |
| `io.EOF`, `http: invalid Read on closed Body` | the tags `EOF` and `ReadAfterClose` of `body.Read`; `IsBodyReadAfterClose` | |
| `io.ErrUnexpectedEOF` of a body | the tag `UnexpectedEOF` of `body.readLocked`, or the one of `internal.ChunkedReader.Read` | |
| `http: unexpected EOF reading trailer`, `http: suspiciously long trailer after chunked body` | the tags `UnexpectedEOF` and `TooLong` of `body.readTrailer` | |
| `header line too long` | the tag `LineTooLong` of `internal.ChunkedReader.Read`; `IsLineTooLong` | |
| `http: Request.ContentLength=%d with nil Body` | the tag `NilBody` of `transferWriter.request` | `length` |
| `http: ContentLength=%d with Body length %d` | the tag `WrongLength` of `transferWriter.writeBody` | `contentLength`, `length` |
| `net/http: invalid trailer field %s %q`, `invalid Trailer key %q` | the tags `InvalidTrailer` of `transferWriter.sanitize` and `InvalidTrailerKey` of `transferWriter.writeHeader` | `what`, `key`; `key` |
| `http: Request.Write on Request with no Host or URL set`, `http: invalid Host header`, `net/http: can't write control character in Request.URL` | the tags `MissingHost`, `InvalidHost`, `ControlCharacter` of `Request.writeMessage` | |
| `net/http: invalid method %q` | the tag `InvalidMethod` of `NewRequest` | `method` |
| `requestBodyReadError` | the parameter `fromBody` of `Request.write` | |
| `*MaxBytes` error of a limited body | the tag `TooLarge` of `maxBytesReader.Read`; `IsMaxBytes` | `limit` |
| `missing form body`, `http: POST too large` | the tags `MissingBody` and `TooLarge` of `Request.parsePostForm`; `MissingBody` also of `ParseMultipartForm` and `MultipartReader` | |
| `ErrNotMultipart`, `ErrMissingBoundary` | the tags `NotMultipart`, `MissingBoundary` of `Request.ParseMultipartForm` and `Request.MultipartReader` | |
| `http: multipart handled by MultipartReader`, `http: MultipartReader called twice`, `http: multipart handled by ParseMultipartForm` | the tags `HandledByReader` of `Request.ParseMultipartForm` and `Request.FormFile`, `CalledTwice` and `HandledByParse` of `Request.MultipartReader` | |
| `ErrMissingFile`, `ErrNoCookie`, `ErrNoLocation` | the tags `MissingFile` of `Request.FormFile`, `NoCookie` of `Request.Cookie`, `NoLocation` of `Response.Location` | |
| `http: blank cookie`, `http: '=' not found in cookie`, `http: invalid cookie name`, `http: invalid cookie value`, `http: number of cookies exceeded limit` | the tags `BlankCookie`, `EqualNotFound`, `InvalidName`, `InvalidValue` of `ParseCookie` and `ParseSetCookie`, and `TooManyCookies` of `ParseCookie` | |
| the errors of `Cookie.Valid` | its tags `NilCookie`, `InvalidName`, `InvalidExpires`, `InvalidValueByte`, `InvalidPathByte`, `InvalidDomain`, `PartitionedNotSecure` | |

Errors of `url.ParseRequestURI`, `url.Parse`, `textproto.Reader.ReadMIMEHeader`, `multipart` and of the reader or writer of the program are passed on.

## Memory

- `ReadRequest`, `NewRequest`, `Request.Clone` and `ReadResponse` allocate one message in an arena over `a`. `Free` gives it back. When they fail there is no memory left.
- `NewRequest` copies the method and the URL. The body stays the program's and must be there until the request was sent. `Clone` shares the body and the contents of the files with the request that it copies, so the copy is freed first.
- The forms with files are blocks of the allocator of the request, outside of its arena: their texts can be large, and an arena would keep every size that a growing buffer had. `Request.Free` frees them, and removes the files on the disk.
- `Request.Cookies`, `CookiesNamed`, `Cookie`, `Response.Cookies`, `ParseCookie` and `ParseSetCookie` return one block with the list, the cookies and their texts: `free(list, a)`, or `free(c, a)` for one cookie.
- `Cookie.String` and `CanonicalHeaderKey` allocate one string, freed with `strings.Free(s, a)`. `Response.Location` allocates a URL, freed with `URL.Free`.
- `Header.Get` does not allocate: the string belongs to the header.
- `Header.Values` does not allocate: the list belongs to the header.
- `Request.UserAgent` does not allocate, and `Request.Referer` does not allocate: the strings belong to the header.
- `Request.BasicAuth` does not allocate a result for the caller: the two strings are memory of the request.
- `Request.FormValue` does not allocate a result for the caller, and `Request.PostFormValue` does not allocate one: the string belongs to the form. The first call parses the form, into memory of the request.
- `StatusText` does not allocate: the texts are constants.
- `Request.Write` and `Response.Write` need a kilobyte on the stack, and `context.temp` for a header that is larger. A body is copied through 32 KB of the stack, where Go has a pool of buffers.

## SIMD

Go has no assembly for this package. These functions look at every byte:

| Function | What vectors would do |
|---|---|
| `internal/httpguts`, `ValidHeaderFieldName`, `ValidHeaderFieldValue`, `ValidHostHeader` | 16 or 32 bytes at once against a set, with a table of two shuffles; they run for every line of a header that is written |
| `validCookieValueByte` and `validCookiePathByte` over a text | the same |
| `stringContainsCTLByte` | a comparison with 0x20 and 0x7f |
| `newlineToSpace`, `hexEscapeNonASCII` | the search for the first byte that changes |
| the search for `;`, `=` and `,` in cookies and lists | done with `strings.IndexByte` already |

The ends of lines, the keys and the values of a header that is read are the work of `bufio` and `net/textproto`.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `readrequest_test.go` | 2 | 2 | |
| `requestwrite_test.go` | 4 | 4 | |
| `response_test.go` | 8 | 8 | the compressed case of `TestReadResponseCloseInMiddle` has random bytes, since `compress/gzip` is not here, and 100 chunks, not 1000 |
| `responsewrite_test.go` | 2 | 2 | |
| `header_test.go` | 6, 1 benchmark | 6 | the benchmark (`varemara test` has none yet) |
| `cookie_test.go` | 11, 3 benchmarks | 10 | the writing to the response of a server (step 22.8) |
| `transfer_test.go` | 6 | 6 | |
| `request_test.go` | 48, 8 benchmarks | 39 | what needs a client or a server: redirects, path values, the status of a handler, a round trip; and `TestWithContextNilURL`, `TestErrNotSupported` |
| `http_test.go` | 5, 2 benchmarks | 2 | two tests of the tree of Go, and the one of the protocols |

79 tests are Go's. 26 are of this port: 23 in `varemara_test.vare` (every tag with its route, the limits for a server, what tells one message from the next on a connection, the ends of a body, the waiting for a body, and who owns and frees what), `TestCookieLimit`, `TestParseSetCookieAttributes`, and `TestCloneNilURL` in place of `TestWithContextNilURL`. 105 tests in all. `gotext_test.vare` has no test: its functions put the text of Go's error together, which Go's tables compare. The program `testdata/run/22.6-messages` is a client and a server of a few lines over two pipes.

**Compared with Go.** A program in Go and one in Varemara read the same 102000 generated texts: 42% requests, 38% responses (to `GET`, `HEAD` and `CONNECT`), cookies, and URLs for `NewRequest`. A third of the messages were damaged: bytes deleted, changed and put in, lines doubled and swapped, the end cut off. From each text both read up to four messages one after the other with a buffer of 64 bytes, and wrote every field, the body, the trailer and the text of every error. They wrote each message again with `Write` and `WriteProxy`, and parsed its two forms. 15000 of the texts also ran with gcc and the sanitizers. After every text the tracking allocator had no block. All results were the same but for these, which are meant:

- the texts of `MultipleContentLength`, `TooManyTransferEncodings` and of a host that is no name do not have the list of values or the label in them; a wrong part of a form has no `multipart: NextPart:` in front;
- what a program reads *after* a chunk whose first line did not fit the buffer (see "Changed").
