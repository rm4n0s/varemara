# `net/http`, ported in part: the messages, the client, the server and the files

Source: Go 1.27.3, `reference/go/src/net/http` (`header.go`, `request.go`, `response.go`, `cookie.go`, `clone.go`, `status.go`, `method.go`, `transfer.go`, the functions of `http.go`, `client.go`, `jar.go`, `transport.go`, `roundtrip.go`, `server.go`, `pattern.go`, `mapping.go`, `routing_index.go`, `routing_tree.go`, `responsecontroller.go`, `csrf.go`, `fs.go`, `filetransport.go` and the function of `sniff.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

The package reads and writes the messages of HTTP/1.0 and HTTP/1.1, requests and responses with their headers, cookies, forms, bodies and trailers, it has the client and the server, both also with TLS, and it serves files. The sections from "Changed" to "Tests" are about the messages; the client, the server and the files have sections of their own behind them.

`go run ./cmd/portcheck net/http` is silent. HTTP/2 is here (`http2.go` and the places where Go chooses the protocol; the section "HTTP/2"), Async listeners support cleartext HTTP/2 by prior knowledge. HTTP/1 upgrade to h2c and HTTP/3 are absent. `servemux121.go`, the multiplexer of before Go 1.22, is not ported: there is no `GODEBUG` that asks for it.

The packages `net/http/httptest`, `net/http/httputil` and `net/http/internal` have a `PORT.md` of their own. `net/http/internal/testcert` is the certificate of Go's tests with its key, which `httptest` serves with.

## Changed

**Who owns what.** This is the largest difference. In Go a message is a web of blocks that the collector frees.

- A standalone `Header` owns its keys and its values, as `textproto.MIMEHeader` and `url.Values` do. `Add` and `Set` copy them. `Header.Free` gives a header back, `Clone(a)` copies one.
- A `Request` and a `Response` own an arena. Everything that belongs to them is in it: the header, the strings, the URL, the trailer, the reader of the body, the forms. `ReadRequest`, `NewRequest` and `ReadResponse` make them, and one `Free` closes the body, removes the files of a form and gives everything back. `Body.Close` alone frees nothing.
- A `Request` that a program writes as a literal has no arena. It gets one at the first call that needs memory (`ParseForm`, `BasicAuth`, `FormValue`), from `context.allocator`, and the same `Free` gives it back. Its fields stay the program's.
- `Free` does not close a body again that `Write` closed. The `Close` of some types gives back their memory, and a second one is not allowed there.
- The async HTTP/1.1 server reads into the unused end of the receive buffer. `wireHead` stores Host separately, recognizes common field names and tracks first occurrences with a bit set. Values borrow the buffer until the request ends. The handler gets the usual mutable Header. Individual arena frees do nothing and a clone copies the strings. A body refill parks the header buffer and carries the unread prefix forward. The streaming parser handles folded lines, other protocol versions, malformed fields and limit errors.
- HTTP/1 connections keep one formatted date for the current Unix second. An explicit Date header or its suppression still takes precedence.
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
| `Protocols.UnencryptedHTTP2` selects prior knowledge on async servers only, and `Protocols` has no HTTP/3 | HTTP/1 upgrade and HTTP/3 remain outside the port |
| `ErrNoCookie`, `ErrNoLocation`, `ErrMissingFile`, `ErrNotMultipart`, `ErrMissingBoundary`, `ErrLineTooLong`, `ErrBodyReadAfterClose` | tags, see the next section |
| `ProtocolError`, `ErrNotSupported`, `ErrUnexpectedTrailer`, `ErrHeaderTooLong`, `ErrShortBody`, `ErrMissingContentLength` | deprecated in Go; nothing returns them, or the tags `NotMultipart` and `MissingBoundary` stand for them |
| the calls of `net/http/httptrace` in `Request.Write` (`WroteHeaderField`, `WroteHeaders`, `Wait100Continue`) | the hooks of the `Transport` that are wired are in "The client"; the writing of a request does not call them for HTTP/1 |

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
- `Request.Allocator` and `Response.Allocator`, which Go does not have, give the arena of the message, for what has to last as long as it: `httptest` and `httputil` put a body there.
- `Header.Values` does not allocate: the list belongs to the header.
- `Request.UserAgent` does not allocate, and `Request.Referer` does not allocate: the strings belong to the header.
- `Request.BasicAuth` does not allocate a result for the caller: the two strings are memory of the request.
- `Request.FormValue` does not allocate a result for the caller, and `Request.PostFormValue` does not allocate one: the string belongs to the form. The first call parses the form, into memory of the request.
- `StatusText` does not allocate: the texts are constants.
- `Request.Write` and `Response.Write` need a kilobyte on the stack, and `context.temp` for a header that is larger. A body is copied through 32 KB of the stack, where Go has a pool of buffers.

## Outcomes

A tree that records (SPEC §10.4) gets a leaf for each step of the protocol (SPEC §17.5): a request that was sent or received, a response, a redirect. The connections below are on the tree through `net` and `crypto/tls`, with their bytes.

**The client.** `Sent` grows in `Transport.RoundTrip` when the request is written, before the response is read, so a request that no response came for has its `Sent` and no `Received`. A request with a body of more than 4 KB, of unknown length or with `Expect: 100-continue` is written by a thread of its own, and one whose writing broke off may be answered all the same: their `Sent` grows when the response is there, and they have none when no response comes. A request that is tried again on another connection was sent again, and has a `Sent` for each attempt that was written. `Received` grows when `RoundTrip` has the response; a status that says failure is a response like any other. A `RoundTripper` of another protocol (`RegisterProtocol`, `NewFileTransport`) has neither.

**The server.** `Received` and `Sent` grow in `conn.serve`, which the thread of a connection runs, around the handler: the outcomes of a handler stand under `conn.serve`, between the two. A request that the server answers itself (400, 431, 501, 503 for a server that is full, 417 for an `Expect` that it does not know) has neither. A connection that a handler has hijacked, and a response that could not be written, have no `Sent`. The thread of a connection records with the tree of the function that called `Serve`, and its routes start there, `Server.Serve->Server.newConn->conn.serve`. `Server.Free` waits for these threads, and a tree may be freed behind it; `Close` and `Shutdown` do not wait (SPEC §17.5). A client may have its response before the thread of the server has grown `Sent`: ask the tree behind `Server.Free`.

**No value is content.** `host` and `path` are those of the URL, without its query, its user and its password; never a header, a cookie or a body. A path is as the program or the client wrote it, decoded: what a program puts into a path is in the tree.

### Outcomes

| Function | Outcome | Values |
|---|---|---|
| `Transport.RoundTrip` | `Reused` | none. A connection was taken from the pool for the request that follows |
| `Transport.RoundTrip` | `Sent` | `method`, "GET" for an empty one; `host`: `URL.Host`, not the field `Host` of the request, which is a header; `path`: `URL.Path` |
| `Transport.RoundTrip` | `Received` | `status`; `bytes`: the `ContentLength` of the response, -1 when it names none |
| `Client.Do` | `Redirected` | `status` of the response that sends the client on; `host`, `path`: where it goes on. A redirect that `CheckRedirect` does not follow, or that is one too many, has no leaf |
| `asyncWire.handle` | `Received` | method, path and remote address, as in conn.serve |
| `asyncWire.sent` | `Sent` | status and body bytes after the last successful write |
| `loopHTTP2.Sent` | `Sent` | status and body bytes after the final transport write |
| `Server.Serve` | `Serving` | `address`: of the listener |
| `conn.serve` | `Received` | `method`; `path`: `URL.Path`; `remote`: the address of the client |
| `conn.serve` | `Sent` | `status`; `bytes`: of the body that the handler wrote, without the header and the framing of chunks; 0 for a `HEAD` |
| `http2Handler.ServeHTTP` | `Received` | as `conn.serve`: a stream of an HTTP/2 connection, on the thread of its handler |
| `http2Handler.ServeHTTP` | `Sent` | as `conn.serve`; the response was written to the stream (a handler whose write failed has none) |

### Grows nothing

| Function | Calls | Why |
|---|---|---|
| `connReader.Read` | `runtime.Nanotime` | it reads a clock. The connection below grows what was read |
| `bodyEOFSignal.Close` | `runtime.WaitFor` | it waits for a word of the program |

## Fallible handlers

A final status, a write or a flush commits the response. HTTP/1 informational responses other than 101 allow a later status. Before commitment the mux drops unsent headers and calls the server policy, or sends a generic 500. A committed failure ends the HTTP/1 connection without a terminating chunk or resets the HTTP/2 stream. TimeoutHandler can still discard a staged response. No failed transfer grows Sent.

A standalone mux uses the same generic fallback. A recorder or middleware can expose `Committed() bool` or `Unwrap() ResponseWriter`. For another standalone writer the mux observes writes and preserves Flusher when available. It cannot close a caller-owned connection or detect output written before the call without these interfaces.

## SIMD

Go has no assembly for this package. These functions look at every byte:

| Function | With vectors |
|---|---|
| `internal/httpguts`, `ValidHeaderFieldName`, `ValidHeaderFieldValue`, `ValidHostHeader` | in the `PORT.md` of that package |
| `stringContainsCTLByte` | from 64 bytes on, `bytescan.CTLFreeRun` passes the start without a control character (step 25.10) |
| `hexEscapeNonASCII` | from 64 bytes on, a string that is ASCII from end to end is seen as such with `bytealg.IndexNonASCII` (step 25.10) |
| `newlineToSpace` | looks with `strings.IndexByte` |
| `validCookieValueByte` and `validCookiePathByte` over a text | none: `sanitizeOrWarn` is given them and calls one for every byte |
| the search for `;`, `=` and `,` in cookies and lists | done with `strings.IndexByte` |

`simd_test.vare` compares the versions with Go's loops; the numbers are in `docs/SIMD.md`. The ends of lines, the keys and the values of a header that is read are the work of `bufio` and `net/textproto`.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `readrequest_test.go` | 2 | 2 | |
| `requestwrite_test.go` | 4 | 4 | |
| `response_test.go` | 8 | 8 | the compressed case of `TestReadResponseCloseInMiddle` has random bytes, since `compress/gzip` is not here, and 100 chunks, not 1000 |
| `responsewrite_test.go` | 2 | 2 | |
| `header_test.go` | 6, 1 benchmark | 6 | the benchmark (`varemara test` has none yet) |
| `cookie_test.go` | 11, 3 benchmarks | 11 | the benchmarks |
| `transfer_test.go` | 6 | 6 | |
| `request_test.go` | 48, 8 benchmarks | 45 | `TestRequestClonePathValue` (`TestPathValueAndPattern` and `TestSetPathValue` clone); `TestWithContextNilURL`, `TestErrNotSupported` |
| `http_test.go` | 5, 2 benchmarks | 2 | two tests of the tree of Go, and the one of the protocols |

86 tests are Go's. 26 are of this port: 23 in `varemara_test.vare` (every tag with its route, the limits for a server, what tells one message from the next on a connection, the ends of a body, the waiting for a body, and who owns and frees what), `TestCookieLimit`, `TestParseSetCookieAttributes`, and `TestCloneNilURL` in place of `TestWithContextNilURL`. 114 tests in all, of which 2 are of the versions with vectors (`simd_test.vare`). `gotext_test.vare` has no test: its functions put the text of Go's error together, which Go's tables compare. The 4 tests of `varemara_outcomes_test.vare` are not from Go: a server and a client record, with a redirect, with requests that fail, with a large body and a `HEAD`, and over TLS, and ask the tree for the routes and the values; the dump of the first has no query, user, password, header, cookie or body. The program `testdata/run/22.6-messages` is a client and a server of a few lines over two pipes.

**Compared with Go.** Once, with programs that are not kept: a program in Go and one in Varemara read the same 102000 generated texts: 42% requests, 38% responses (to `GET`, `HEAD` and `CONNECT`), cookies, and URLs for `NewRequest`. A third of the messages were damaged: bytes deleted, changed and put in, lines doubled and swapped, the end cut off. From each text both read up to four messages one after the other with a buffer of 64 bytes, and wrote every field, the body, the trailer and the text of every error. They wrote each message again with `Write` and `WriteProxy`, and parsed its two forms. 15000 of the texts also ran with gcc and the sanitizers. After every text the tracking allocator had no block. All results were the same but for these, which are meant:

- the texts of `MultipleContentLength`, `TooManyTransferEncodings` and of a host that is no name do not have the list of values or the label in them; a wrong part of a form has no `multipart: NextPart:` in front;
- what a program reads *after* a chunk whose first line did not fit the buffer (see "Changed").

## The client

### How it works

**The thread that calls `RoundTrip` does the work.** In Go each connection has two goroutines, one that reads and one that writes, and `RoundTrip` waits for them with `select`. The plan of this step asked for one thread that reads for each connection. This port has none, for three reasons. A `select` cannot wait for the token of `context.cancel`, which the sockets of `net` look at by themselves when the thread that waits has it. An idle connection would cost a thread. And the memory of a response would belong to two threads. So, but for the connections of a program's own dialer (below):

- The thread that calls `RoundTrip` writes the request and reads the header of the response. The thread that reads the `Body` reads from the connection.
- A request with a body of more than 4 KB, of unknown length, or with `Expect: 100-continue` is written by a thread of its own, since the server may answer before it has read all of it. `RoundTrip` may return while that thread still writes. It is joined when the body of the response is at its end or closed.
- When a connection is given back to the pool and when it is taken out of it, the system is asked whether the server has closed it or has sent something, and every layer of `crypto/tls` whether it has read bytes that no `Read` has returned (`tls.Conn.Buffered`, not in Go: what was read ahead shows at no socket). Such a connection is closed, and another one is taken, so that no request gets for its answer what was sent beyond another one. In Go the reading goroutine sees that at once, and logs a line for a response that nobody asked for; here nothing is logged. A TLS connection that has been sent only a late NewSessionTicket or KeyUpdate is closed too, since nobody has read it to tell them from a response; Go goes on with it. It costs a connection.
- A connection that the system cannot be asked about (of `Dial` or `DialTLS`, and no `*net.TCPConn`, `*net.UnixConn` or TLS over one of them: a wrapper that counts bytes, a `net.Pipe`, a tunnel) is read by a thread of its own while it is idle, as Go's goroutine reads it. The next request waits for that thread to have the first byte, and `context.cancel` breaks the connection off meanwhile. Such a connection costs a thread while it is idle, and its `Close` has to end a `Read` that waits, as `net.Conn` says: else `CloseIdleConnections` and `Transport.Free` wait for it. A request that follows within a millisecond waits for the rest of it, so that the thread has seen a second response that came with the first one; a thread that has not run by then sees it too late, as Go's goroutine can. The thread records on no tree of outcomes, since the request that started it may be over.
- The connections that are idle for `IdleConnTimeout` are closed by one timer for the `Transport`. Go has one for each connection.

- **TLS.** A request for an `https` URL, also through a proxy, is sent over `crypto/tls`, with a copy of `Transport.TLSClientConfig` for each connection: the `Config` of the program is not changed. The handshake is under a token for `TLSHandshakeTimeout`. A connection of `DialTLS` that is a `*tls.Conn` is shaken hands with here; another one that has a method `ConnectionState` gives `Response.TLS` what that returns.

**What is the same as in Go:** the pool with its limits (`MaxIdleConns`, `MaxIdleConnsPerHost`, `MaxConnsPerHost`) and its keys, when a connection is used again, when a request is sent again (the function `shouldRetryRequest`), the plain proxy and `CONNECT`, `Expect: 100-continue`, the 1xx responses, `101 Switching Protocols` with a `Body` that is an `io.ReadWriteCloser`, gzip, the limits for time and for the header, the redirects with their methods, bodies, headers, cookies and `Referer`.

### Changed

| Go | Here | Why |
|---|---|---|
| `RoundTrip(*Request) (*Response, error)` | `RoundTrip(req *Request, a mem.Allocator = context.allocator) *Response cant SkipAltProtocol` | new memory; `SkipAltProtocol` is the value `ErrSkipAltProtocol` |
| `func (c *Client) Do(req *Request) (*Response, error)`, `Get`, `Head`, `Post`, `PostForm` and the functions of the package with these names | the same with `a mem.Allocator = context.allocator`, and `cant` | new memory |
| `CheckRedirect func(req *Request, via []*Request) error` | `CheckRedirect func(req *Request, via []*Request) bool cant` | false is the value `ErrUseLastResponse` |
| the ALPN of a request is what `TLSClientConfig.NextProtos` has, and `h2` where the `Transport` speaks HTTP/2 | the same: `h2` is added when HTTP/2 is on (see "HTTP/2"), and a `Transport` that is not allowed it takes it out of a copy of the `Config` | a `Config` that is shared by the connections of a name is shared by their TLS sessions until `Transport.Free` |
| `Cookies(u *url.URL) []*Cookie` of `CookieJar` | `Cookies(u *url.URL, a mem.Allocator = context.allocator) []*Cookie` | new memory |
| `DialContext func(ctx context.Context, network, addr string) (net.Conn, error)`, `Dial` | `Dial func(network, addr string, a mem.Allocator) net.Conn cant` | the token is in the context; the connection is memory of the `Transport` |
| `DialTLSContext`, `DialTLS` | `DialTLS func(network, addr string, a mem.Allocator) net.Conn cant` | the same |
| `Proxy func(*Request) (*url.URL, error)` | `Proxy func(*Request) *url.URL cant` | the URL is not freed |
| `OnProxyConnectResponse func(ctx, proxyURL, connectReq, connectRes) error` | the same without `ctx`, and `cant` | |
| `GetProxyConnectHeader func(ctx, proxyURL, target) (Header, error)` | `func(proxyURL *url.URL, target string, a mem.Allocator) Header cant` | the `Transport` frees the header |
| `func ProxyURL(fixedURL *url.URL) func(*Request) (*url.URL, error)` | `func ProxyURL(fixedURL *url.URL, a mem.Allocator = context.allocator) func(*Request) *url.URL cant` | a clone of a function, which `free` gives back |
| `func (t *Transport) Clone() *Transport` | the same with `a` | new memory |
| | the field `Transport.Memory` | where the connections come from; the heap when it is nil. They outlive the request, so the allocator of the request is the wrong one |
| | `func (t *Transport) Free()` | not in Go, where the collector frees |

- **A function gives a response or an error.** Go returns the last response beside the error when `CheckRedirect` fails. Here it is freed.
- **The errors are not wrapped in a `*url.Error`.** The route says what was done. `net.IsTimeout` asks for a timeout.
- **The time limit of a `Client`** is a token below the one that `context.cancel` has when `Do` is called. It ends with `cancel.Check.DeadlineExceeded`, also while the body is read. Without a limit, a `Read` of the body stops with the token of the thread that reads. A `Read` of the body looks at that token before it reads, not only when it has to wait: a body whose bytes are always there would never end. So a body that has come whole and is not read yet fails too, where Go gives the bytes that it has.
- **A request whose body was closed is sent with a new one** from `GetBody`. So a program can send one request twice. Without `GetBody` that fails with `CannotRewind`. Go sends the body that is closed.
- **`Close` of a body reads the rest of it** when that is small and comes within 50 ms, so that the connection can be used again. Go does it on another goroutine.
- **A request that waits for a connection takes the first that is free only when there are `MaxConnsPerHost`.** Otherwise it makes one, and waits for that. In Go the two race, and the loser is kept for later.
- **A pipe as the body of a request** (`io.Pipe`) is closed when the response has ended and nobody has written the rest of the request. Another body whose `Read` waits for ever keeps `Close` waiting, unless the `Read` looks at `context.cancel`.
- **A name that is not ASCII** is looked up and sent as Punycode. Go folds it to small letters first. See the question of step 22.6.
- **The response of a connection with TLS keeps the connection's memory** until `Response.Free`: `Response.TLS` points into it.
- **A body that `Close` finds in the middle of a `Read`** of another thread is waited for up to 50 ms; then the connection is broken off.
- A header that is nil is an empty one. Go refuses it (`http: nil Request.Header`).
- The responses with 1xx are counted into `MaxResponseHeaderBytes` together with the last one, as in Go without `httptrace`.

### Left out

| What | Why |
|---|---|
| `ErrUseLastResponse`, `ErrSkipAltProtocol` | a result of `CheckRedirect`, and a tag, see above |
| `Transport.CancelRequest` | deprecated in Go; the token of `context.cancel` does it |
| `ClientConn`, `Transport.NewClientConn` | a connection outside of the pool, for programs with a pool of their own for HTTP/2. A `Transport` with `MaxConnsPerHost` 1 is one for HTTP/1 |
| the entries of `Transport.TLSNextProto` other than `h2` | the `Transport` does not call them. `TLSNextProto["h2"]` is the signal that HTTP/2 is on, as in Go, and its value is never called |
| proxies with the scheme `socks5` | the plan has plain proxies and `CONNECT`; `RoundTrip` fails with `UnsupportedProxy` |
| the hooks `DNSStart`, `DNSDone`, `PutIdleConn`, `Got100Continue`, `Got1xxResponse`, `Wait100Continue`, `WroteHeaderField`, `WroteHeaders` of `httptrace.ClientTrace` for HTTP/1 | `Request.Trace` is a field, not a value of the context. `GetConn`, `GotConn`, `GotFirstResponseByte`, `WroteRequest`, `ConnectStart`, `ConnectDone`, `TLSHandshakeStart`, `TLSHandshakeDone` are called for HTTP/1; for HTTP/2 the transport of the package calls `GetConn`, `GotConn`, `GotFirstResponseByte`, `Got100Continue`, `Got1xxResponse`, `WroteHeaderField`, `WroteHeaders`, `Wait100Continue`, `WroteRequest`. The DNS ones need the hooks of package `net` |
| `net/http/cookiejar` | a package of its own (step 41.7); the interface `CookieJar` is here |

### Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `http: nil Request.URL`, `http: Request.RequestURI can't be set in client requests`, `stopped after 10 redirects` | the tags `NilURL`, `HasRequestURI`, `TooManyRedirects` of `Client.Do`; `NilURL` also of `Transport.RoundTrip` | `n` |
| `RoundTripper implementation (%T) returned a *Response with content length %d but a nil Body` | the tag `NilBody` of `Client.send` | `length` |
| `net/http: invalid header %s`, `net/http: invalid trailer %s`, `unsupported protocol scheme`, `net/http: invalid method %q`, `http: no Host in request URL` | the tags `InvalidHeader`, `InvalidTrailer`, `UnsupportedScheme`, `InvalidMethod`, `NoHost` of `Transport.RoundTrip` | `what`, `key`; `scheme`; `method` |
| `errCannotRewind` | its tag `CannotRewind` | |
| `errServerClosedIdle`, `io.EOF` behind a `transportReadFromServerError` | its tag `ServerClosed` | |
| `net/http: server response headers exceeded %d bytes; aborted` | its tag `HeaderTooLarge` | `limit` |
| `net/http: timeout awaiting response headers` | its tag `Timeout` | `ms` |
| | its tag `UnsupportedProxy`: what is not here | `scheme` |
| `ErrSchemeMismatch` | the tag `SchemeMismatch` of `Client.send` | |
| `net/http: TLS handshake timeout` | the tag `Timeout` of `Transport.addTLS`; `net.IsTimeout` holds for it | |
| the text of the status of a proxy that refuses `CONNECT` | the tag `ProxyRefused` of `Transport.connectProxy` | `status` |
| `http: read on closed response body`, `http: concurrent read on response body` | the tags `ReadAfterClose` and `ConcurrentRead` of `bodyEOFSignal.Read` and `gzipReader.Read`; `IsBodyReadAfterClose` | |
| `CloseWrite: feature not supported` | the tag `NotSupported` of `upgradedBody.CloseWrite` | |
| `errRequestCanceled`, `context.Canceled`, `context.DeadlineExceeded` | the tags of `cancel.Check` | |

### Memory

- `Client.Do` and `Transport.RoundTrip` allocate the response in `a`. `Response.Free` gives it back and ends what still belongs to the request. The request is freed after its response.
- The requests that the client makes (`Get`, `Post`, every redirect) belong to the response, with the responses that they followed. `Response.Request` is good until `Response.Free`.
- A request of the program is not changed. When the client has to add cookies or the user of the URL, it sends a copy with another header, which the response owns.
- The connections, their buffers and the thread that writes a body are memory of `Transport.Memory`. That thread has it as its `context.allocator`.
- A connection with TLS has a copy of the `Config` besides. It and the `ConnectionState` go with the connection, when its last response was freed.
- A response with gzip has a decompressor of about 80 KB of `a` until its `Body` is closed.
- `Transport.Free` is called when every response was freed. `DefaultTransport` uses the heap and is never freed.

### SIMD

Nothing of its own. The bytes are looked at by `net/http`'s messages, `net/textproto` and `compress/flate`.

### Tests

Two servers are used. The one of `fakeserver_test.vare` writes the bytes that a test tells it, also wrong ones. The one of this package, started by `testserver_test.vare`, stands where Go's tests use `httptest`. A test inside the package cannot import a package that imports it, so the tests of `transport_test.go` that use `httptest` or `httputil` are of the package `http_test`, as Go's, in `transport_x_test.vare`.

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `client_test.go` | 52 | 46 | 3 are about `context.Context` (`TestClientCancel` and `TestClientTimeout` try the token); `TestClientErrorWithRequestURI` (`TestClientErrors` tries the tag); `TestStripPasswordFromError` (an error has no URL); `TestProbeZeroLengthBody` (the first byte of a body is waited for) |
| `transport_test.go` | 149 | 136: 70 in `transport_test.vare` and `proxy_test.vare`, 54 in `transport_x_test.vare`, 12 in `http2_test.vare` and `http2_transport_test.vare` (the nine `TestTransportAutomaticHTTP2*` are the one test `TestTransportAutomaticHTTP2`) | the 13 of the next table |
| `proxy_test.go` | 2 | 2 | |

The tests of `transport_test.go` that are not ported, each with its reason:

| Tests | Why |
|---|---|
| `TestTransportTraceGotConnH2IdleConns` | it puts a connection of HTTP/2 into the pool with a hook of Go's tests (`PutIdleTestConnH2`); `TestRequestTraceHooks` asks for `GotConn` over HTTP/2 and its `Reused` instead |
| `TestNoCrashReturningTransportAltConn` | it registers the protocol `foo` in `TLSNextProto`, which the `Transport` does not call |
| `TestIssue61474` | Go skips it ("test is too large") |
| `TestTransportEventTrace`, `TestTransportEventTrace_NoHooks`, `TestTransportEventTraceTLSVerify`, `TestTransportEventTraceRealDNS`, `TestTLSHandshakeTrace`, `TestTransportDoesNotLimitDelivered1xxResponses` | they are about hooks that the `Transport` does not call for HTTP/1 (DNS, `Got1xxResponse`, `PutIdleConn`, `Wait100Continue`, `WroteHeaders`), or about the order of all of them. `TestRequestTraceHooks` tries the ones that are wired, and `TestDontCacheBrokenHTTP2Conn` `TLSHandshakeDone` |
| `TestSOCKS5Proxy` | SOCKS is not here |
| `TestTransportSocketLateBinding`, `TestTransportIdleConnRacesRequest` | a request dials by itself here: no dial goes on after its request has a connection |
| `TestIs408` | it tries the function by which Go's reading goroutine knows a `408` on an idle connection; no thread reads those here (`TestTransportIgnores408` tries what a program sees) |

How the ported ones differ from Go's: what Go runs for HTTP/1, HTTPS and HTTP/2 runs for all three (`bothH2` in `transport_x_test.vare`, 24 tests; the tests of `transport_test.vare` run HTTP/1 only, as noted in "HTTP/2"). `Request.Cancel`, the method `CancelRequest` and the contexts are all the token of `context.cancel`. Where Go has hooks of its tests (the connections that are idle, the time limit of a `CONNECT`, the end of a reading goroutine), the test looks at the fields of the `Transport`, holds the server back or cancels a token. `TestTransportNoReuseAfterEarlyResponse` and the two tests of the draining of a body send the end from another thread, since `Close` waits for it. `TestTransportFlushesBodyChunks` and the tests of `Expect: 100-continue` use a server on the loopback address. `TestTransportRejectsAlphaPort`, `TestTransportDialPreservesNetOpProxyError` and `TestMissingStatusNoPanic` look at tags, not at texts and types of errors. `TestTransportRequestWriteRoundTrip` does not count `ReadFrom`, which there is not. `TestTLSServerClosesConnection` tries 5 times, `TestTransportReuseConnEmptyResponseBody` 10, `TestTransportPersistConnContextLeakMaxConnsPerHost` has 32 threads, and `TestErrorWriteLoopRace` 100 rounds.

Besides these, `TestClientRequestFormats`, `TestDefaultClient`, `TestClientCancel`, `TestClientErrors`, `TestRedirectCopiesNoAddedHeader`, `TestTransportAltProtoCannotRewind`, `TestBodyCloseDuringLastRead` and nine more tests in `transport_test.vare` are of this port: what a request and a response cannot be, the tags with their routes, the cancelling at every place, many threads with one `Transport`, and who frees what. The tests pass under the thread sanitizer.

Compared once besides, when the client was ported, with programs that are not kept: a program with this client against a server of Go 1.27.3, with bodies of 3 MB, an answer before the body was read, gzip, the five kinds of redirects, a trailer, a 103 before a 204, and a body that came in pieces.

## The server

### Asynchronous HTTP

A non-nil `Server.Async` selects loop-driven HTTP/1 over TCP or Unix streams with optional TLS. Use
ServeTLS, ListenAndServeTLS or Serve with a standard TLS listener to
enable HTTPS. A plain TCP listener stays plain. The server clones TLS
configuration and restricts ALPN to the enabled protocols, including configurations
selected by a callback. It starts a shared handshake pool with at least
two workers and otherwise one per loop. Unverified connections never
reach the handler. Handshake failures go to the server log.

Serve accepts standard TCP, Unix stream and TLS listeners. For a custom listener
implement AsyncListener. AsyncTCP returns a TCP listener for direct loop
admission or nil for one blocking Accept on the Serve thread. Each accepted
socket must be a TCPConn or a Unix stream. MaxConns includes handshakes. ServeTLS needs
a stream listener or adapter and ListenAndServeTLS requires a certificate source,
otherwise they report AsyncTLS. Incompatible protocol and transport selections, custom
protocol handlers, unlimited MaxConns or a limit over 2^20, negative
counts and a negative body limit fail with InvalidAsync.

HTTP/1 is the async default. Explicit Protocols selects HTTP/2 over TLS,
cleartext HTTP/2 with prior knowledge or a mix with HTTP/1. With nil
Protocols, a non-nil HTTP2 configuration also enables HTTP/2 over TLS.
The loop fixes the protocol once and keeps one read and one write in
flight. The ordinary HTTP/2 framer and HPACK tables see complete frames.
A header sequence has an encoded wire limit of twice the header list
limit plus one maximum frame, including continuation frame headers.

An async HTTP/2 stream shares the server worker limit. Use enough workers
for concurrent blocking callbacks. A worker can Flush and wait for the
peer to grant credit. An inline response can queue up to MaxResponseBytes
of DATA. Inline callbacks cannot block on Flush or Push. BodyWindow
bounds stream credit. Exceeding MaxBodyBytes cancels the stream.

Workers selects 1 to 256 loops and defaults to one. HandlerWorkers selects 1 to 1024 separate threads and defaults to the loop count. Each TCP connection stays on one loop, assigned round robin among loops with room. MaxConns is shared across listeners and loops.

A fixed set of threads drains one FIFO. Count running and waiting requests together against HandlerWorkers plus MaxQueuedRequests (default one waiting place per thread, maximum 2^20 extra). Reject excess HTTP/1 work with 503 and excess HTTP/2 streams with REFUSED_STREAM. There is no thread.Pool task list. Each connection lends one queue link for admission, handler dispatch or return. Returns never need a place in the request queue. Server.AsyncStats reports actual thread, handler, queue and connection counts.

MaxResponseBytes limits the wire bytes staged per worker response (default 64 KiB, maximum 1 GiB), in addition to the existing HTTP and connection buffers. On a full stage the handler waits for the owning loop to complete its write before reusing storage. Another handler can run on a free worker. A slow client can tie up a worker, so set WriteTimeout. The limit excludes application allocations and small protocol errors sent directly by a loop.

The loop scans complete header lines with bytes.IndexByte, frames one body at a time and retains any pipelined bytes until the last response write completes. The shared chunk parser checks length and overhead. Only payload bytes count toward MaxBodyBytes. With separate workers zero means no application limit, so set a positive limit for untrusted input. By default the server buffers the body before dispatch and sends 100 Continue for an expected body after validating the declared size. A truncated message closes without dispatch. Malformed chunks receive 400 and oversize bodies receive 413. ReadHeaderTimeout, ReadTimeout, IdleTimeout and WriteTimeout set absolute deadlines on loop operations.

Worker handlers support Flusher and ResponseController flush, deadlines and full duplex. Use BodyWindow to exchange bytes while the upload is still in progress. Flush waits for the staged bytes to reach the transport. Workers also support Hijacker. HTTP/1 push is unavailable. The loop retains staged output until completion. Its buffers and each connection's request and response arenas use Server.Memory. Server.Free joins the threads and releases these resources.

### Streaming uploads

Set AsyncConfig.BodyWindow to a positive number of bytes, at most 1 GiB.
The window bounds unread payload. The loop can read smaller amounts. Headers,
chunk framing, trailers and the TLS record buffers have separate limits.
MaxBodyBytes still bounds the sum of decoded bytes. The parser accepts an
expected upload only after checking its declared size.

The worker starts with the header and pulls windows through Request.Body.
Body.Close interrupts a pending read. Reading through EOF makes trailers
available and permits connection reuse. Returning before the body is
complete closes the connection after the response. No drain waits for a
slow sender. After a response is committed a framing or size error aborts
the reply. Earlier errors select 400, 408 or 413.

For inline streaming set Server.Handler to an AsyncBodyHandler. ConsumeBody
borrows each slice until it returns. ServeHTTP runs at EOF with the trailers
and the completed body. A consumer failure goes to Server.ErrorHandler.
Both callbacks run on the loop and must return without blocking.

### Cancellation, shutdown and recording

Each HTTP/1 request has a child token of its connection. During a separate handler the owner can read ahead one loop buffer to notice EOF. The handler token is cancelled on EOF. A client that closed its sending side may still receive the reply. A pipelined read stays separate from the borrowed request body and cannot be recycled until the read completion arrives. Once that buffer fills, later disconnect detection can wait until the connection progresses. Inline handlers must return to the loop before it can process another socket event.

Shutdown closes listeners, stops assembling incomplete requests and drains admitted work and writes. A shutdown deadline ends that wait. Close cancels connections, including queued requests, without waiting for a running handler. Free waits for ownership to return, including pending operations and timers, then joins threads and releases loops. A handler can call Close. Call Free only after leaving the handler.

Async handlers resume the accepted connection's serving route with the saved recording tree, Server.Memory and request token. The single Received precedes handler effects. Sent follows successful completion of the final response write. The socket layer records transport effects separately. Aborted responses and failed transfers have no Sent.

### HTTP/1 takeover

Workers call ResponseController.Hijack. It drains staged output and waits
for read-ahead to retire. Read buffered input through the returned reader
before leaving the handler. Free the TCP or TLS connection exactly once.
A streaming request must reach EOF before takeover.

Inline handlers call Takeover before writing a status or registering a
continuation. A nil result leaves the connection with HTTP. On success
return immediately and transfer the Tunnel to its destination loop.
Consume Buffered before reading the transport. Adopt returns a TCP handle
or a TLS adapter. On failure the tunnel still owns the connection. Free
the tunnel after consuming Buffered. Use its deadlines on the destination
loop and keep the allocator alive through final close.

### Inline handlers

Set AsyncConfig.Inline for handlers that finish without waiting. Leave HandlerWorkers and MaxQueuedRequests at zero. No handler thread or work queue runs. Blocking on file or network I/O, a lock, a channel, a timer or another request delays all connections on that loop. Leave Inline false for blocking work. Inline writers expose only the three required ResponseWriter methods.

ContinueResponse transfers explicit state from an inline HTTP/1 handler to
the server. Return immediately on success. Each Next receives a fresh writer
and a borrowed request. MaxResponseBytes applies to each callback. The loop
waits for the write and then the requested delay before resuming. Release
runs once on the loop, including on failure or cancellation. A failed
registration leaves state with the caller. After a flush an error ends the
connection without sending another status. See examples/http/events.vare.

By default the loop buffers the whole request. A zero MaxBodyBytes selects 1 MiB. MaxResponseBytes limits the cumulative body accepted by Write in one callback and defaults to 64 KiB. An excessive write fails with ResponseTooLarge before it accepts any part of that call or commits a new status. A handler can still write a smaller reply. Framing and serialized headers have a separate allowance of 64 KiB plus 1/128 of the body limit. If framing exceeds the total allowance the connection ends without a successful Sent. The loop retains its copy of the output after temporary handler storage is cleared, until the terminal write completion.

### How the default server works

- **A thread for each connection.** `Serve` starts one for every connection that it accepts, and the thread reads a request, calls the handler and writes the answer, one request after the other. `MaxConns` (not in Go, 1024 when it is 0) says how many there may be. An idle connection counts, and so does one that sends nothing. So that such connections lock no client out, which in Go they cannot, a server that is full and has accepted one more breaks off the one that has waited longest without a request for a second or more (idle, silent, or with a part of a header), or else one whose request has had no byte of its body for five seconds. A connection whose handler works or writes is left alone, and when all are such the new client waits, as do the ones behind it in the queue of the listener. A client that does not read its answer keeps its place until `WriteTimeout`.
- **One thread looks whether the clients are still there.** In Go a goroutine reads each connection while its handler runs. Here one thread of the server asks the system every 100 ms, for the connections whose handler runs and whose request has come whole, whether the client has closed its side. It can ask a `*net.TCPConn` and a `*net.UnixConn`. Of a connection of another kind it learns this only when a read or a write fails.
- **The memory of a connection is used again.** Each has two arenas, one for the request and one for the response, which are emptied after every request. They are two because a `TimeoutHandler` has two threads.
- **In a handler** `context.cancel` is a token below the one that the caller of `Serve` had, `context.temp` is emptied after the request, and `context.allocator` is `Server.Memory`, the heap when it is nil. What a handler takes from it, it frees.

### Changed

| Go | Here | Why |
|---|---|---|
| `Header() Header` of `ResponseWriter` | `Header() *Header` | `Add` and `Set` make the map when it is nil |
| `Write([]byte) (int, error)` of `ResponseWriter` | `Write(b []byte) int cant BodyNotAllowed, ContentLength, Hijacked, HandlerTimeout, ResponseTooLarge` | a `ResponseWriter` of a program declares no other tags |
| `Hijack() (net.Conn, *bufio.ReadWriter, error)` | `Hijack() (rwc net.Conn, buf bufio.ReadWriter) cant Hijacked` | `buf` is a value, and good until the handler returns. Who took the connection frees it |
| `Serve`, `ListenAndServe` and their forms with TLS return an `error` | they are `cant`: they always fail | |
| `ServeTLS` adds `h2` and `http/1.1` to `NextProtos` of a copy of `TLSConfig` | the same, by `Server.Protocols` (`adjustNextProtos`) | The certificates of `certFile` and `keyFile` and the copy are memory of the server, which `Free` gives back |
| `Shutdown(ctx)` | `Shutdown() cant` | the token of `context.cancel` ends the waiting |
| | `ServeMux.HandleCant(pattern, f)`, `Server.ErrorHandler` | §17.7. The mux clones a fallible function like a HandlerFunc. The server borrows the policy until Free and the policy borrows each error for one call. |
| `ServeMux.Handle(pattern, handler)` | the same, `//vare:caller` | a conflict names the lines of the two calls. Of a `HandlerFunc` the multiplexer keeps a clone; another handler stays the caller's |
| `NewServeMux()` | `NewServeMux(a mem.Allocator = context.allocator)`, and `Free` | new memory |
| `StripPrefix`, `RedirectHandler`, `TimeoutHandler`, `MaxBytesHandler`, `AllowQuerySemicolons`, `CrossOriginProtection.Handler` return a `Handler` | they return a pointer, and have the parameter `a` | the handler is new memory, which `free(x, a)` gives back |
| `MaxBytesReader(w, r, n)` returns an `io.ReadCloser` | a pointer, with the parameter `a` | the same |
| `NewResponseController(rw)` returns a pointer | a value | nothing is allocated |
| `NewCrossOriginProtection()`, `Check(req) error` | with `a`, and `Free`; `Check(req) cant CrossOrigin, CrossOriginFromOldBrowser` | |
| | the fields `Server.MaxConns` and `Server.Memory`, `DefaultMaxConns` | see above |
| | `func (s *Server) Free()` | not in Go, where the collector frees. It closes the server, waits for the handlers and gives back the memory |

**What behaves in another way.**

- **A panic in a handler ends the program.** Go recovers, logs it and closes the connection.
- **The token of a handler is the one of its connection.** It is done when the client has gone away or sends no more, when a read or a write of the connection fails, and when the server is closed. Go cancels the context of a request also when its handler returns; here a handler joins the threads that it started before it returns. It is noticed up to 200 ms late, not at once.
- **The token of the server ends no write of the response.** A client may close its side and read on, and it gets the whole answer, as in Go. A token that the handler made and put into `context.cancel` ends a write that waits, as it ends every other call that waits; in Go a context does not end a write of a response.
- **`TimeoutHandler`** runs the handler on a thread of its own. The answer of a handler that is too slow is sent at once, but the connection is free for the next request only when the handler has returned, since it uses the request. In Go the handler goes on alone. A handler that returns when its time is over gets the answer 503; in Go either answer can come then.
- **The functions of `RegisterOnShutdown`** run one after the other. In Go each has a goroutine.
- **`Shutdown` and a connection of HTTP/2 that is just beginning.** A connection whose handshake ends while `Shutdown` runs is told to end as the others are. Go tells only those that it knows at that moment, and its `Shutdown` waits until the client of such a connection goes away.
- **`Close`** breaks the connections off and their threads close them, so it does not wait for them, and `Shutdown` does not wait for the threads of the connections that it closes: both may be called in a handler, on such a thread. `Free` waits for all of them, and is what a program calls before the `Server`, its `Memory` or a tree of outcomes goes (SPEC §17.5).
- **A message of the log about a wrong call of a handler** (`superfluous response.WriteHeader call`) names the line of the function that made it, not the line of the call.
- A response has no `ReadFrom`: `io.Copy` of a file goes through `Write`, and not through `sendfile`.

### Left out

| What | Why |
|---|---|
| `CloseNotifier` | deprecated in Go; `context.cancel` |
| `ErrAbortHandler` | there is no `recover`. A handler that breaks off its answer takes the connection with `Hijacker` |
| `ServerContextKey`, `LocalAddrContextKey`, the fields `BaseContext` and `ConnContext` of `Server` | a token has no values |
| `ErrBodyNotAllowed`, `ErrHijacked`, `ErrContentLength`, `ErrHandlerTimeout`, `ErrServerClosed`, `ErrWriteAfterFlush` | tags, see the next section; Go uses the last one nowhere |
| `MaxBytesError`, `MaxBytesError.Error` | the tag `TooLarge` of `maxBytesReader.Read`, and `IsMaxBytes` |

### Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `ErrServerClosed` | the tag `ServerClosed` of `Server.Serve` | |
| `ErrBodyNotAllowed`, `ErrContentLength`, `ErrHijacked` | the tags `BodyNotAllowed`, `ContentLength`, `Hijacked` of `response.Write`; `Hijacked` also of `response.Hijack` | `length` of `ContentLength` |
| `ErrHandlerTimeout` | the tag `HandlerTimeout` of `timeoutWriter.Write` | |
| `errTooLarge`, `statusError` | the tags `TooLarge`, `VersionNotSupported`, `BadRequest` of `conn.readRequest`, for the status that the client gets | `code` |
| `http: invalid Read on closed Body` of a body that expects `100 Continue` | the tag `ReadAfterClose` of `expectContinueReader.Read` | |
| the panics of `Handle`: `http: invalid pattern`, `http: nil handler`, a conflict, what is wrong with a pattern | a panic too, with Go's text. Its parts are the tags `InvalidPattern`, `NilHandler`, `Conflict` of `ServeMux.registerErr` and, of `parsePattern`, `EmptyPattern`, `InvalidMethod`, `MissingSlash`, `HostWithWildcard`, `UncleanPath`, `BadWildcardStart`, `BadWildcardEnd`, `DollarNotAtEnd`, `MultiNotAtEnd`, `EmptyWildcard`, `BadWildcardName`, `DuplicateWildcardName` | `pattern`, `other`, `why`; `offset`, `method`, `name` |
| `ErrNotSupported` of a `ResponseController` | the tags `NotSupported` of its methods | |
| the errors of `AddTrustedOrigin` and `Check` of `CrossOriginProtection` | the tags `NoScheme`, `NoHost`, `NotAnOrigin`; `CrossOrigin`, `CrossOriginFromOldBrowser` | `origin` |
| the errors of `tls.LoadX509KeyPair` from `ServeTLS` | passed on | |
| `context.Canceled` of `Serve` and `Shutdown` | the tags of `cancel.Check` | |

### Memory

- A connection takes from `Server.Memory`: its state, the two buffers of 4 KB and the one of 2 KB of the response, the two arenas, its token and its address. All of it goes when the connection ends.
- The `Request` of a handler, everything in it, and the header of its response are memory of the connection. A handler copies what it keeps.
- `Server.Free` gives back what the `Server` has. The handler stays the caller's.
- `NewServeMux`, `Handle` and `HandleFunc` keep the patterns and the clones of the functions in an arena, which `ServeMux.Free` gives back. `DefaultServeMux` uses the heap and is never freed.
- `ServeMux.Handler` does not allocate a result that the caller frees: the pattern is the multiplexer's, and a handler that redirects is memory of the request.
- `Request.PathValue` does not allocate: the string is memory of the request. `SetPathValue` copies.
- `DetectContentType` does not allocate, and `ConnState.String` does not allocate: the texts are constants.
- `TimeoutHandler` collects the answer of its handler in memory, and frees it when the request is over.

### SIMD

Go has no assembly for these files.

| Function | What vectors would do |
|---|---|
| `internal`, `textSig.match` | 16 or 32 of the first 512 bytes at once, compared with the ranges of the bytes of binary data; it runs for every answer without a `Content-Type` |
| `htmlEscape` | the search for the first of five bytes |
| `wireHead.parse`, `wireKey` | Line and colon searches use `bytes.IndexByte`. Value checks use `httpguts.ValidHeaderFieldValue` with vectors from 64 bytes. Token checks and case after a hyphen share one scalar pass over short names, as in `internal/httpguts`. |
| `headerEnd` | scan 16 bytes at a time for newlines from 64 unread bytes on, retaining the incomplete line across reads. The message parser still validates each field. See step 73.7 in `docs/SIMD.md`. |
| `maskedSig.match`, `numLeadingCRorLF` | nothing: a few bytes |

The paths of the patterns and requests are searched with `strings.IndexByte` already, and the lines and headers of a request are the work of the messages.

### Tests

The tests of Go use `httptest`, which imports this package; here `testserver_test.vare` has a server on the loopback address, with and without TLS, a `ResponseWriter` that keeps what is written, and a connection made of a text.

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `serve_test.go` | 175 | 151, in `serve_test.vare`, `serveconn_test.vare` and `http2_test.vare` (the four `TestAutomaticHTTP2_Serve_*` are the one test `TestAutomaticHTTP2Serve`); 29 of them run for HTTP/2 too ("HTTP/2") | 5 are about HTTP/2: the three `TestAutomaticHTTP2_ListenAndServe*` (they listen on a port that the test cannot choose), `TestServerUnencryptedHTTP2HeaderTimeout` (h2c), `TestWriteDeadlineEnforcedPerStream` (it retries with longer times, which is timing; `TestH2ResponseWriterTags` tries the deadline of a stream); 5 are about panics, 4 about values of a `context.Context`; `TestServerRequestContextCancel_ServeHTTPDone` (see "Changed"); `TestServerRequestContextCancel_ConnClose` (the tests of `CloseNotifier` try it); `TestTimeoutHandlerContextCanceled` and `TestTimeoutHandlerRaceHeaderTimeout` (cases of `TestTimeoutHandler`); 2 are of `ReadFrom`; `TestCloseNotifierChanLeak`; 3 about reading after `100 Continue`, which Go skips too |
| `clientserver_test.go` | 50 | 42; 18 of them are rows of `TestH12` and `TestH12_RequestContentLength`, and `TestH12_AutoGzipWithDumpResponse` is of the package `http_test`, in `clientserver_x_test.vare` | what is about panics, the collector and `ReverseProxy`; `TestBidiStreamReverseProxy`, `TestH12_WebSocketUpgrade`, `TestTransportDiscardsUnneededConns` and `TestNewClientServerTest` (the last tries Go's test server, which is `testserver_test.vare` here) |
| `server_test.go` | 7 | 7 | |
| `pattern_test.go` | 9 | 9 | |
| `routing_tree_test.go`, `routing_index_test.go`, `mapping_test.go` | 4, 1, 2 | all | the benchmarks |
| `responsecontroller_test.go` | 9 | 9: `TestIssue58237` is in `http2_test.vare` | |
| `csrf_test.go` | 7 | 7 | |
| `sniff_test.go` | 5 | 5 | |

In `serveconn_test.vare` eleven tests are of this port: the limit of the connections, the tags with their routes, the functions of the package, what `HandleFunc` clones, a client that closes its side and reads on, what stays to whoever took a connection, and a refused request whose body never comes. `varemara_conns_test.vare`, also of this port, has the connections of the client and of the server: a response that nobody asked for, over every kind of connection; a body that never ends; which call of a `Server` ends its threads; a full server; and that what the idle timer of a `Transport` closes is on no tree (the function of the timer has the tree of an old request, so `closeOldConns` stops the recording, SPEC §17.5).

## HTTP/2

The protocol is `net/http/internal/http2` (its `PORT.md`); `http2.go` of Go is `http2.vare` here, with the places of `server.go` and `transport.go` that choose by the name that ALPN agreed on. Everything is as in Go unless a row below says so. Go's code of the choice is kept in its shape: `onceSetNextProtoDefaults` of the `Server` and of the `Transport`, `Protocols`, `TLSNextProto["h2"]` as the signal that HTTP/2 is on, `ForceAttemptHTTP2`.

### How it works

- **Server.** `Serve` and `ServeTLS` configure HTTP/2 once (`setupHTTP2_Serve`, `setupHTTP2_ServeTLS`) when `Server.Protocols` has `HTTP2` (the default), `TLSNextProto` is nil or has `h2`, and the `TLSConfig` has no `NextProtos` without `h2`. `ServeTLS` offers `h2` and then `http/1.1`. `conn.serve` hands a connection whose handshake chose `h2` to `http2.Server.ServeConn` on the thread of the connection: **one connection toward `MaxConns`**, whatever the streams are (the streams are bounded by `MaxConcurrentStreams`, 250 by default, of `Server.HTTP2`). A handler of a stream is on a thread of its own, with a request that `http2Handler.ServeHTTP` makes (`Proto` "HTTP/2.0", `TLS`, `RemoteAddr`, the trailers, `Body`), and its `ResponseWriter` is the `http2ResponseWriter`: `Flusher` (`Flush`, `FlushError`), `Pusher`, the `SetReadDeadline` and `SetWriteDeadline` of `ResponseController` (per stream), `EnableFullDuplex`. `Hijacker` is not there, as in Go. `Server.ConnState` is called: `StateNew` and `StateActive` at the start (no `StateIdle`: the connection serves all the time), `StateClosed` at the end. `Close`, `Shutdown` and `Free` of the `Server` end the connections of HTTP/2: `Shutdown` sends GOAWAY and waits for the streams that are open; `Close` and `Free` close them and join their threads.
- **Transport.** `RoundTrip` first asks the pool of HTTP/2 (`http2.Transport.RoundTrip`, as the RoundTripper that Go registers for `https`), which skips (`SkipAltProtocol`) when it has no connection for the request. The `Transport` then dials as for HTTP/1; when the handshake chose `h2` the connection goes to the pool with `AddConn` and the request goes there; when it chose `http/1.1` the connection is a `persistConn`. `Transport.Protocols`, `ForceAttemptHTTP2` and `HTTP2` (a `*HTTP2Config`) are as in Go (`ForceAttemptHTTP2` is true for `DefaultTransport`; a `Transport` with `Dial`, `DialTLS` or a `TLSClientConfig` does not speak HTTP/2 unless `ForceAttemptHTTP2`). `Response.Proto` is "HTTP/2.0", `Response.TLS` is the state of the connection. `Request.Trace` goes to the transport of HTTP/2. The token of `context.cancel` is `ClientRequest.Cancel`. `MaxConnsPerHost` counts connections of HTTP/1: a connection of HTTP/2 does not take a place, and a request that waited for a place goes to the pool when the host speaks HTTP/2. `CloseIdleConnections` and `Transport.Free` close the connections of HTTP/2, and `Free` frees their pool.
- **The shared TLS session.** While HTTP/2 is on, the connections to one name share one copy of the TLS `Config` (`Transport.secured`), so that sessions can be resumed; the copies are given back by `Free`. When it is off each connection has its own copy, as before.

### Memory and threads

- The connections, their buffers and the threads are memory of `Server.Memory` and `Transport.Memory`. Each request and each response of the server is an arena, freed after the handler returns. A response of the client is an arena of the allocator of the call.
- **Who frees what (client).** The caller closes the `Body`, then `Response.Free` gives back the arena, and the `ClientResponse` of the pool with it (`Response.h2`); `Transport.Free` is last. A `Request` that was sent must live until the body was closed.
- A connection of HTTP/2 has a thread that reads, one that writes, one for each running request (of the client) or each running handler (of the server), and short ones; they are all joined by `Free` or by the end of the connection.
- `Response.TLS` of a response of HTTP/2 points into the connection of the pool, which is not given back before `Response.Free`, also when it is closed and out of the pool.

### Changed

| Go | Here | Why |
|---|---|---|
| `Pusher.Push(target string, opts *PushOptions) error` | `Push(target string, opts *PushOptions) cant NotSupported` | the tag also for a client that does not take pushes (every `Transport` of Go and of this port) |
| the `http2.Transport` that a `Transport` makes by itself | `Transport.h2`, freed by `Transport.Free` | there is no finalizer |
| the `ResponseWriter` of HTTP/2 passes `*http.Header` as a map | the `Header` map is the same value (`unsafe` conversion in `http2ResponseWriter.Header`) | no copy, and one place that keeps the two types in step |
| `Write` of the `ResponseWriter` of HTTP/2 returns the errors `ErrBodyNotAllowed`, `ErrContentLength` and an error of the deadline | `Write cant BodyNotAllowed, ContentLength, Timeout` of `http2ResponseWriter` | the tags of `response.Write` (`BodyNotAllowed`, `ContentLength`), and `Timeout` for a write that passed the deadline of the stream |

### Left out

| What | Why |
|---|---|
| Synchronous cleartext HTTP/2 and HTTP/1 upgrade | Only async listeners implement prior knowledge |
| HTTP/3 | not planned |
| `Transport.NewClientConn` and `ClientConn` of Go 1.27 | a connection outside the pool; `http2.ClientConn` has them, `net/http` does not offer them |
| `CloseNotifier` of the response of HTTP/2 | as for HTTP/1 |
| `http.ErrAbortHandler` | as for HTTP/1: there is no `recover`. Question 5 |
| the hooks `DNSStart`, `DNSDone`, `PutIdleConn` | see "The client", "Left out" |

### Tests

Go runs most of the tests of the client and the server for HTTP/1, HTTP/1 over TLS and HTTP/2 (`run(t, f)` and `testMode`). `testserver_test.vare` has the same: `run(t, f, modes...)` (by default `http1Mode` and `http2Mode`; `https1Mode` where Go lists it), `newServerMode` and `prepareServerMode`. **116 tests run for HTTP/2 as well as for HTTP/1** (Go runs 176 of the ones that are ported for HTTP/2; the other 60 are the ones below). 35 of the 116 also run for HTTP/1 over TLS. By file: `client_test.vare` 13, `clientserver_test.vare` 15, `fs_test.vare` 18, `request_test.vare` 2, `responsecontroller_test.vare` 4, `serve_test.vare` 6, `serveconn_test.vare` 23, `sniff_test.vare` 4, `transport_test.vare` 7 and `transport_x_test.vare` 24. They found the bugs of this part: the ones that the notes of `internal/http2/PORT.md` ("The glue") list, and the waiters of `MaxConnsPerHost` that dialed again instead of using the connection of HTTP/2. A test that talks to the fake HTTP/1 server (`newFake`), that writes the bytes of a message (`raw`, `dial`) or that hijacks stays HTTP/1: it tries the wire of HTTP/1, where Go's tests run it with `http1Mode` only too (`TestWriteHeaderNoCodeCheck`, `TestEarlyHintsRequest`, `TestResponseControllerHijack`, `TestResponseControllerSetPastReadDeadline`, `TestResponseControllerSetFutureReadDeadline`, `TestWrappedResponseController`, `TestIdentityResponse`, `TestTLSHandshakeTimeout`, `TestTLSServer`, `TestTLSServerRejectHTTPRequests`, `TestRequestHeaderValueCountLimit`, `TestRequestTrailerHeaderValueCountLimit`, `TestClientWriteShutdown`, `TestServerReadTimeout`, `TestServerCancelsReadTimeoutWhenIdle`) or are the 35 tests of the client (`TestClient*`, the redirects, the cookie jar, the time limit) whose server is the fake one: Go runs them over HTTP/2 too, and they are not run twice here. The tests of the kinds that differ for HTTP/2 were changed by hand: `Test304Responses` and `TestHandlerWritesTooMuch` ask for the tag of either writer; `TestChunkedResponseHeaders` skips the check of `Transfer-Encoding` for HTTP/2; `TestRequestLimit` and `TestResponseBodyReadAfterClose` accept any error for HTTP/2; `TestTransportUserAgent` expects `Go-http-client/2.0`; `TestTransportLimits1xxResponses` and `TestTransportPersistConnLeakShortBody` allow HTTP/2 to answer before the error of the body; `TestTransportResponseHeaderLength` is skipped for HTTP/2, as in Go; `TestServeTLS` expects `h2`.

The files that are of this port, and not Go's:

| File | Tests | What they try |
|---|---|---|
| `http2_test.vare` | 9 | the choice by ALPN in five combinations (`TestH2ChoiceOfProtocol`), the tags of the `http2ResponseWriter` (`BodyNotAllowed`, `ContentLength`, `Push`, `Timeout`), the `RoundTripper` that skips, `TestTransportAutomaticHTTP2`, `TestAutomaticHTTP2Serve`, `TestServerHTTP2Disabled`, `TestIssue58237`, a server that is freed at once |
| `http2_e2e_test.vare` | 15 | over TCP and TLS: 8 threads of 50 requests with bodies of 0 to 200 KB, checked byte by byte; a response with `Flush`; trailers both ways; `Expect: 100-continue`; the cancelling by a token; `CloseIdleConnections`; bodies that are not read; the limit of streams; a server that closes in the middle of a body; `Shutdown` with open streams; 2000 requests one after the other with the tracking allocators (no growth); `MaxConnsPerHost`; clients that send garbage, a wrong preface, frames that are too large or wrong, and an idle connection at `Shutdown`; server push, with a client that allows it |
| `http2_transport_test.vare` | 15 | the tests of `transport_test.go` of the package `http2` that need `net/http` (12 of the 48 that part 3 left, and the three of `transport_test.go` of `net/http` for connections of HTTP/2: `TestDontCacheBrokenHTTP2Conn`, `TestIdleConnH2Crash` and `TestTransportDecrementConnWhenIdleConnRemoved`) |
| `http2_trace_test.vare` | 2 | `Request.Trace` over HTTP/1 and HTTP/2: `GetConn`, `GotConn` (`Reused`, `WasIdle`), `GotFirstResponseByte`, `WroteRequest`; and that the hooks follow a redirect and a user in the URL (`TestRequestTraceFollows`) |
| `curl_test.vare` | 6 | `curl --http2 -k` against a server of this package: GET, POST, two URLs on one connection, 1 MB both ways, a trailer, and the fallback to HTTP/1.1; skipped when `curl` is not there or has no HTTP/2 |

Of the 48 tests that part 3 left (`internal/http2/PORT.md`), the ones ported by name are `TestH2TransportReusesConns`, `...Path`, `...Body`, `...FullDuplex`, `...DisableKeepAlives`, `...DisableKeepAlivesConcurrency`, `...RequestsLowServerLimit`, `...NoRaceOnRequestObjectAfterRequestComplete`, `...ResponseWithoutConsumingBody` (`TestTransportResponseAndResetWithoutConsumingBodyRace`), `...FrameBufferReuse`, `...ConnectRequest`, and `TestH2IdleConnTimeout` (of `TestIdleConnTimeout`). Not ported:

| Tests | Why |
|---|---|
| `TestTransportExternal`, `TestTransportH2c` | the network of the internet; h2c |
| `TestTransport`, `TestTransportGetGotConnHooks_HTTP2Transport`, `TestTransportGetGotConnHooks_Client` | `TestH2Basic` and `TestRequestTraceHooks` try the same with this API (the hooks of Go's tests of `GetConn` are not here) |
| `TestTransportFailureErrorForHTTP1Response` | Go skips it: the test is racy |
| `TestTransportAbortClosesPipes` | `TestH2ServerClosesInTheMiddleOfBody` |
| `TestTransportDoubleCloseOnWriteError`, `TestTransportRoundtripCloseOnWriteError`, `TestTransportBodyRewindRace`, `TestRoundTripDoesntConsumeRequestBodyEarly`, `TestTransportPingWriteBlocks`, `TestTransportSlowWrites`, `TestTransportSlowClose`, `TestTransportCancelDataResponseRace` | they need a connection whose writes the test controls, or a server that is slow on a schedule, with the pool of `net/http` in between; not ported |
| `TestTransportBodyReadErrorType` | it needs `panic` of a body |
| `TestTransportDialTLSContext`, `TestDialRaceResumesDial`, `TestIssue66763Race`, `TestIssue67671`, `TestTransportTLSNextProtoConnImmediateFailureUnused` | they use the hooks of the dials of Go's pool (`SetPendingDialHooks`, `TLSNextProto` of a protocol of its own) |
| `TestTransportRetryAfterGOAWAYNoRetry`, `...Retry`, `...SecondRequest`, `TestTransportConnBecomesUnresponsive`, `TestTransportBlockingRequestWrite`, `TestTransportGoAwayWithNoConns`, `TestTransportUnusedConn*` | a second connection that Go's `Transport` dials under the control of the test (`newTestTransport`); the cases that the package decides are `TestTransportRetryAfterGoAwayNoConnection` and others of part 3 |

`TestIssue61474` of Go is skipped by Go.

### Questions that this part leaves

1. **HTTP/2 without TLS (h2c).** Async servers accept prior knowledge. Synchronous servers and the client retain the TLS default.
2. **`Response.TLS` of HTTP/2** points into the connection of the pool, which the response keeps until it is freed. Recommended: keep.
3. **The TLS sessions of a name are shared** until `Transport.Free` while HTTP/2 is on. Recommended: keep.
4. **A connection of HTTP/2 is never evicted** when `MaxConns` is reached (the server counts it as serving), and is not closed except by `Close`, `Shutdown` or an idle timeout. Recommended: keep.
5. **`ErrAbortHandler` and `panic`** of a handler of HTTP/2: not there, as for HTTP/1.
6. **`Transport.TLSNextProto` entries other than `h2`** are not called. Recommended: keep.
7. **The size of `examples/http`** grows by about 1.1 MB, see "Size". Recommended: keep: HTTP/2 is on by default for TLS.

### Size

`examples/http` (the server and its client over TLS) is 4,935,952 bytes with the native backend on `main`, and 6,044,400 with HTTP/2 (+1,108,448, +22.5%); with `-cc gcc -release` 4,105,712 and 5,170,616 (+1,064,904, +25.9%). Programs that do not import `net/http` are byte-identical to `main` (compared for `challenge`, `closures`, `generics`, `threads`, `service`, `memory`, `simd-sum`, native and `-cc gcc -release`).

What could keep the package out of a program: the compiler links by reachability, and `Server.Serve`, `ServeTLS`, `Transport.RoundTrip` and `conn.serve` reach `http2` by plain calls, as Go's do; a program that serves or fetches over TLS needs it, and a program that only uses `http.Get` of an `http://` URL reaches it too, since the code does not know the scheme. A registration (a function value that the package `net/http/internal/http2` sets in its `init`, and that `net/http` calls when it is not nil) would let programs that do not import it skip the 1.1 MB, but then nobody imports it: HTTP/2 would be off by default, where Go's is on for TLS. The same holds for an `init` in a package that `net/http` imports (it is reachable). So no cheap way was found that keeps HTTP/2 on by default; it would need a compiler that links the package only where `https` or `ServeTLS` can be reached (a call-graph decision on constant arguments, which it does not make). Question 7.

## The files

### How it works

`FileServer`, `ServeFile`, `ServeFileFS` and `ServeContent` are Go's: the ranges, the conditional requests, the redirects, the list of a directory and the type from the name or the first 512 bytes. `NewFileTransport` serves a `FileSystem` for URLs of the scheme `file`: `RoundTrip` runs the handler on a thread of its own, which writes into an `io.Pipe` that the `Body` of the response reads.

### Changed

| Go | Here | Why |
|---|---|---|
| `Open(name string) (File, error)` of `FileSystem` | `Open(name string, a mem.Allocator = context.allocator) File cant` | the file is memory of `a`, which its `Close` gives back |
| `Readdir(count int) ([]fs.FileInfo, error)` of `File` | `Readdir(count int, a mem.Allocator = context.allocator) []fs.FileInfo cant EOF` | new memory: the list and its names are one block. Go returns the end beside the last files, here the call after them has it (`TestFSReaddirInPieces`) |
| the file of `Dir.Open` is an `*os.File` | a type that wraps an `os.File` | `os.File` is a value, and its `Readdir` takes no allocator |
| `FS(fsys fs.FS) FileSystem` | it returns a value; the address of the variable that holds it is the `FileSystem` | an interface that is kept holds a pointer |
| `FileServer(root)`, `FileServerFS(root)`, `NewFileTransport(fsys)`, `NewFileTransportFS(fsys)` | with `a mem.Allocator = context.allocator`, and pointers as results | `free(x, a)` gives them back. A `Dir` is copied into the handler; another `FileSystem` stays the program's |
| `ServeContent` writes the parts of a request for several ranges through an `io.Pipe` from a goroutine | it writes them to the `ResponseWriter` | the length is counted before, as in Go, so there is nothing to hand over |
| the errors `fs.ErrNotExist` and `fs.ErrPermission` | a tag `NotExist` or `Permission` of any function: they give 404 and 403 | |

- **`GODEBUG` is not read**: `httpservecontentkeepheaders` and `httpservecontentmaxranges` have their defaults.
- **A file goes through `Write`**, not through `sendfile`: a response has no `ReadFrom`.
- **The handler of a `file` URL has the heap** as `context.allocator`: the allocator of the request need not be safe for two threads.

### Errors and their tags

| Go | Here |
|---|---|
| `fs.ErrNotExist` for a name that goes through a file (`mapOpenError`) | the tag `NotExist` of `Dir.Open` and of `ioFS.Open` |
| `http: invalid or unsafe file path` | the tag `InvalidPath` of `Dir.Open` |
| `errMissingSeek`, `errMissingReadDir` | the tags `MissingSeek` of `ioFile.Seek`, `MissingReadDir` of `ioFile.ReadDir` and `ioFile.Readdir` |
| `seeker can't seek` | the tag `CannotSeek` of `seekSize` |
| `invalid range`, `errNoOverlap` | the tags `InvalidRange` and `NoOverlap` of `parseRange` |
| `http: read on closed response body` of a `file` response | the tag `ReadAfterClose` of `populateResponse.Read` |

### Memory

- What a request for a file needs is `context.temp` of the handler, but for the open file, which is memory of `context.allocator` and is closed when the request has been served.
- The `RoundTripper` of files is one block; a response of it is memory of `a` with a pipe in the heap, and `Response.Free` ends the thread and gives both back.

### SIMD

Go has no assembly for these files.

| Function | What vectors would do |
|---|---|
| `containsDotDot` | the search for `/` and `\\` at once, 16 or 32 bytes at a time |
| `scanETag` | the search for the first byte that is none of an ETag |
| `parseRange`, `hasNonDirectory` | nothing: the separators are found with `strings.Cut`, and the paths are short |

`dirList` escapes the names with `htmlEscape`, which is in the table of the server.

### Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `fs_test.go` | 38 | 36 | `TestLinuxSendfile` and its helper: there is no `sendfile` |
| `range_test.go` | 2 | 2 | the rows of `TestParseRangeLimit` for `GODEBUG` |
| `filetransport_test.go` | 2 | 2 | |

Four tests are of this port: `TestDirOpenInvalidPath`, `TestFSReaddirInPieces`, `TestFSWithoutSeek` and `TestFileTransportClose`. `TestDirJoin` uses a file that it makes, where Go's reads `/etc/hosts`; `TestEmptyDirOpenCWD` and `TestServeFileFromCWD` open `fs_test.vare`. The files of `testdata` are Go's.

### Async HTTP/2 stream lifetime

Received remains on http2Handler.ServeHTTP. Sent on loopHTTP2.Sent
requires the handler result and terminal transport completion. An
unwritten response has no Sent. A CONNECT worker borrows one stream,
flushes acceptance and exchanges data through the body and writer.
Inline mode refuses open CONNECT streams. Shutdown drains streams within
the GOAWAY boundary. Close cancels open streams and their pending I/O.

### Async client operations

Client.DoAsync and Transport.RoundTripAsync use an explicit bounded
worker pool for the existing protocol engines and callbacks, including
blocking custom round trippers. Supply a thread-safe allocator and
retain the request, its body and any callbacks through the checked close.
HTTP/1 can still use the transport's upload thread for concurrent writes.
HTTP/2 uses the existing shared connection reader. A waiting transaction
or body read occupies a pool worker. Use a separate pool for HTTP work.

Check the header completion before inspecting AsyncResponse.Response.
Only ReadAsync and CloseAsync may operate on the body. ReadAsync reports
N and preserves the reader's error including EOF. A cancelled read ends
the request. Submit CloseAsync even after cancellation. Retry a refused
close or use Free for synchronous teardown after the operation is checked.
Never free Response separately. These adapters introduce no SIMD loops.

### Connection admission

MaxPendingDials and MaxPendingDialsPerHost cap simultaneous dial attempts.
MaxWaitersPerHost caps requests waiting behind MaxConnsPerHost. Zero adds
no limit. Async waits also leave one worker for body progress. An excess
attempt reports QueueFull. These limits apply before the next dial, including
retries, using the existing proxy-aware connection key.

A checked body close uses the usual safe drain or drops the HTTP/1 socket.
HTTP/2 keeps its stream reservations and reset and GOAWAY handling. A
positive MaxIdleConns is shared with the HTTP/2 pool. Once calls have
ended, check CloseIdleConnectionsAsync before freeing the transport.

### Handler composition

ContinueRequests and ForwardResponse extend inline HTTP/1 continuations.
Register once before writing. Success transfers the requests and clones
the callback. Keep captures and backing storage alive. Use nonblocking
body cleanup for requests which could be rejected before the worker runs.
Each job uses Client.Do and occupies one pool worker until its reply is
complete. Join defaults to 64 KiB per reply, at most eight replies and
64 MiB total. The first failure cancels siblings. HandleCant sees it on
the loop after all workers return. A disconnect suppresses the callback.
ForwardResponse relays status and content type and reframes the body,
waiting for each chunk to flush. A partial failure closes the connection.

ContinueRequests groups notifications for successful jobs on the same
loop. It may stop reading once the transport has consumed a fixed-length
body. Custom response bodies still need EOF. TestClientAsyncGzipWire
checks the direct Accept-Encoding field and buffered GET against the
ordinary header writer, including proxy requests.
