# `net/http`, ported in part: the messages and the client

Source: Go 1.27.3, `reference/go/src/net/http` (`header.go`, `request.go`, `response.go`, `cookie.go`, `clone.go`, `status.go`, `method.go`, `transfer.go`, the functions of `http.go`, `client.go`, `jar.go`, `transport.go` and `roundtrip.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

The package reads and writes the messages of HTTP/1.0 and HTTP/1.1, requests and responses with their headers, cookies, forms, bodies and trailers, and it has the client. It has no server yet. The sections from "Changed" to "Tests" are about the messages; the client has a section of its own behind them.

`go run ./cmd/portcheck net/http` is not silent yet. What it prints as missing belongs to one of these groups, and to no other:

| Step | What comes | Go's files |
|---|---|---|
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

## The client

### How it works

**The thread that calls `RoundTrip` does the work.** In Go each connection has two goroutines, one that reads and one that writes, and `RoundTrip` waits for them with `select`. The plan of this step asked for one thread that reads for each connection. This port has none, for three reasons. A `select` cannot wait for the token of `context.cancel`, which the sockets of `net` look at by themselves when the thread that waits has it. An idle connection would cost a thread. And the memory of a response would belong to two threads. So:

- The thread that calls `RoundTrip` writes the request and reads the header of the response. The thread that reads the `Body` reads from the connection.
- A request with a body of more than 4 KB, of unknown length, or with `Expect: 100-continue` is written by a thread of its own, since the server may answer before it has read all of it. `RoundTrip` may return while that thread still writes. It is joined when the body of the response is at its end or closed.
- When a connection is taken out of the pool, the system is asked whether the server has closed it or has sent something. Such a connection is closed, and another one is taken. In Go the reading goroutine sees that at once. Of a connection that a program made itself (`Dial`), and that is no `*net.TCPConn` or `*net.UnixConn`, nothing is known: there the request is sent again as below.
- The connections that are idle for `IdleConnTimeout` are closed by one timer for the `Transport`. Go has one for each connection.

**What is the same as in Go:** the pool with its limits (`MaxIdleConns`, `MaxIdleConnsPerHost`, `MaxConnsPerHost`) and its keys, when a connection is used again, when a request is sent again (the function `shouldRetryRequest`), the plain proxy and `CONNECT`, `Expect: 100-continue`, the 1xx responses, `101 Switching Protocols` with a `Body` that is an `io.ReadWriteCloser`, gzip, the limits for time and for the header, the redirects with their methods, bodies, headers, cookies and `Referer`.

### Changed

| Go | Here | Why |
|---|---|---|
| `RoundTrip(*Request) (*Response, error)` | `RoundTrip(req *Request, a mem.Allocator = context.allocator) *Response cant SkipAltProtocol` | new memory; `SkipAltProtocol` is the value `ErrSkipAltProtocol` |
| `func (c *Client) Do(req *Request) (*Response, error)`, `Get`, `Head`, `Post`, `PostForm` and the functions of the package with these names | the same with `a mem.Allocator = context.allocator`, and `cant` | new memory |
| `CheckRedirect func(req *Request, via []*Request) error` | `CheckRedirect func(req *Request, via []*Request) bool cant` | false is the value `ErrUseLastResponse` |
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
- **The time limit of a `Client`** is a token below the one that `context.cancel` has when `Do` is called. It ends with `cancel.Check.DeadlineExceeded`, also while the body is read. Without a limit, a `Read` of the body stops with the token of the thread that reads.
- **A request whose body was closed is sent with a new one** from `GetBody`. So a program can send one request twice. Without `GetBody` that fails with `CannotRewind`. Go sends the body that is closed.
- **`Close` of a body reads the rest of it** when that is small and comes within 50 ms, so that the connection can be used again. Go does it on another goroutine.
- **A request that waits for a connection takes the first that is free only when there are `MaxConnsPerHost`.** Otherwise it makes one, and waits for that. In Go the two race, and the loser is kept for later.
- **A pipe as the body of a request** (`io.Pipe`) is closed when the response has ended and nobody has written the rest of the request. Another body whose `Read` waits for ever keeps `Close` waiting, unless the `Read` looks at `context.cancel`.
- **A name that is not ASCII** is looked up and sent as Punycode. Go folds it to small letters first. See the question of step 22.6.
- A header that is nil is an empty one. Go refuses it (`http: nil Request.Header`).
- The responses with 1xx are counted into `MaxResponseHeaderBytes` together with the last one, as in Go without `httptrace`.

### Left out

| What | Why |
|---|---|
| `ErrUseLastResponse`, `ErrSkipAltProtocol` | a result of `CheckRedirect`, and a tag, see above |
| `Transport.CancelRequest` | deprecated in Go; the token of `context.cancel` does it |
| `ClientConn`, `Transport.NewClientConn` | a connection outside of the pool, for programs with a pool of their own for HTTP/2. A `Transport` with `MaxConnsPerHost` 1 is one for HTTP/1 |
| the fields `TLSNextProto`, `ForceAttemptHTTP2`, `HTTP2` of `Transport` | HTTP/2 |
| proxies with the scheme `socks5` | the plan has plain proxies and `CONNECT`; `RoundTrip` fails with `UnsupportedProxy` |
| `net/http/cookiejar`, `net/http/httptrace` | the interface `CookieJar` is here; the traces hang on a `context.Context` |

### What waits for TLS

There is no `crypto/tls` yet. A request for an `https` URL fails with `Transport.RoundTrip.NoTLS`, before a connection is made, unless `DialTLS` makes the connection. These places wait:

- `startTLS` in `transport.vare`, a variable that is nil now: it makes a TLS connection out of a `net.Conn`. `dialConn` calls it for an `https` URL, for an `https` proxy, and after `CONNECT`. The test `TestTransportProxyConnect` sets it. With `crypto/tls` it becomes a function, and the check for `NoTLS` goes.
- `quiet` and `breakOff` in `transport.vare` know the kinds of connections that can be asked and shut down. A TLS connection has to be one of them.
- the fields `Transport.TLSClientConfig`, `Response.TLS` and `Request.TLS`, and `ErrSchemeMismatch`, the error for a server that answers an `https` request without TLS.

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
| | its tags `NoTLS` and `UnsupportedProxy`: what is not here | `scheme` |
| the text of the status of a proxy that refuses `CONNECT` | the tag `ProxyRefused` of `Transport.connectProxy` | `status` |
| `http: read on closed response body`, `http: concurrent read on response body` | the tags `ReadAfterClose` and `ConcurrentRead` of `bodyEOFSignal.Read` and `gzipReader.Read`; `IsBodyReadAfterClose` | |
| `CloseWrite: feature not supported` | the tag `NotSupported` of `upgradedBody.CloseWrite` | |
| `errRequestCanceled`, `context.Canceled`, `context.DeadlineExceeded` | the tags of `cancel.Check` | |

### Memory

- `Client.Do` and `Transport.RoundTrip` allocate the response in `a`. `Response.Free` gives it back and ends what still belongs to the request. The request is freed after its response.
- The requests that the client makes (`Get`, `Post`, every redirect) belong to the response, with the responses that they followed. `Response.Request` is good until `Response.Free`.
- A request of the program is not changed. When the client has to add cookies or the user of the URL, it sends a copy with another header, which the response owns.
- The connections, their buffers and the thread that writes a body are memory of `Transport.Memory`. That thread has it as its `context.allocator`.
- A response with gzip has a decompressor of about 80 KB of `a` until its `Body` is closed.
- `Transport.Free` is called when every response was freed. `DefaultTransport` uses the heap and is never freed.

### SIMD

Nothing of its own. The bytes are looked at by `net/http`'s messages, `net/textproto` and `compress/flate`.

### Tests

A server in the test (`fakeserver_test.vare`) listens on the loopback address and writes the bytes that a test tells it, also wrong ones. What Go tests against its own server comes with that server, in step 22.8.

| Go's file | Ported here | The rest |
|---|---|---|
| `client_test.go` | 14 of 52: the tables of redirects, of `Referer` and of the headers that go along, the cookies, the password of a URL, the time limit | with the server in step 22.8, see there |
| `transport_test.go` | 19 of 149 with the names of Go's, and the two of `ProxyFromEnvironment` in `proxy_test.vare` | the same |
| `proxy_test.go` | 2 of 2 | |

50 tests in all, 37 of them Go's. The other 13 are of this port: what a request and a response cannot be, the tags with their routes, the cancelling at every place, many threads with one `Transport`, and who frees what. The tests pass under the thread sanitizer.

Compared once besides: a program with this client against a server of Go 1.27.3, with bodies of 3 MB, an answer before the body was read, gzip, the five kinds of redirects, a trailer, a 103 before a 204, and a body that came in pieces.
