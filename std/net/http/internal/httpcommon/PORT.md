# `net/http/internal/httpcommon`, ported

Source: Go 1.27.3, `reference/go/src/net/http/internal/httpcommon/httpcommon.go` (generated in Go from `golang.org/x/net/internal/httpcommon`), BSD 3-Clause, see `third_party/go/LICENSE`. The tests are those of the module `golang.org/x/net` v0.50.0 (`internal/httpcommon/request_test.go`); Go's tree has none.

What HTTP/2 shares with HTTP/3: the headers of a request as they go on the wire (`EncodeHeaders`, `IsRequestGzip`, `LowerHeader`, `CanonicalHeader`, `CachedCanonicalHeader`) and the checks that a server makes of what it read (`NewServerRequest`). All of the package is here; `net/http/internal/http2` uses it.

`go run ./cmd/portcheck net/http/internal/httpcommon` prints nothing for this package.

## Changed

| Go | Here | Why |
|---|---|---|
| `type Request struct { ... Header, Trailer map[string][]string }`, `EncodeHeadersParam`, `ServerRequestParam`, `ServerRequestResult` | the same with `map[string][dynamic]string` (the type of `http.Header` and `textproto.MIMEHeader`) | `std/README.md`, rule 3 |
| `func EncodeHeaders(ctx context.Context, param EncodeHeadersParam, headerf func(name, value string)) (res EncodeHeadersResult, _ error)` | `func EncodeHeaders(param EncodeHeadersParam, headerf func(name, value string)) (res EncodeHeadersResult) cant NilURL, InvalidHost, InvalidProtocol, InvalidPath, RequestHeaderListSize` | no context: the trace is the field `EncodeHeadersParam.Trace`. The strings that `headerf` gets are views, good until it returns |
| `func LowerHeader(v string) (lower string, ascii bool)` | `func LowerHeader(v string, a mem.Allocator = context.allocator) (lower string, ascii bool)` | new memory in every case (`strings.Free(lower, a)`); the transport uses `lowerView`, which takes none |
| `func CanonicalHeader(v string) string` | `func CanonicalHeader(v string, a mem.Allocator = context.allocator) string` | new memory |
| `func CachedCanonicalHeader(v string) (string, bool)` | the same | the string is a constant |
| `func NewServerRequest(rp ServerRequestParam) ServerRequestResult` | `func NewServerRequest(rp ServerRequestParam, a mem.Allocator = context.allocator) ServerRequestResult` | `URL` is `url.URL.Free`'s, `Trailer` is a `textproto.MIMEHeader` that owns its keys (`.Free()`), and the joined `Cookie` header is a block of `a` that the header owns; `rp.Header` changes as in Go |
| `commonLowerHeader`, `commonCanonHeader` (maps built by `sync.Once`) | `commonCanon` and `commonLower`: arrays of `headerName`, sorted, in `common_headers.vare`, with a binary search | tables are data (`std/README.md`, rule 10) |
| `validateHeaders(hdrs) string`, the texts of its errors | `validateHeaders(hdrs, what string) cant InvalidName, InvalidValue` | each failure has its tag; `what` is `header` or `trailer` |
| `commaSeparatedTrailers(trailer) (string, error)` | `commaSeparatedTrailers(trailer) string cant InvalidTrailerKey` | the string is a block of `context.temp`, which `EncodeHeaders` gives back |
| | `lowerView(v string, scratch []byte) (string, bool)` | the lower case of a name without a new string: a name of the table, or the bytes in the scratch buffer (64 bytes; a longer name is a block of `context.temp`) |

`EncodeHeaders` takes what it needs from `context.temp` (the host with its Punycode, the path, the prefix that is cut off, the joined trailers, the canonical keys of the trailers) and gives it back before it returns, also when it fails (`TestMemory`).

## Left out

| What | Why |
|---|---|
| `TestNoNetHttp` of the module | it reads the imports with `go/build` |

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `Request.URL is nil` | the tag `NilURL` of `EncodeHeaders` | |
| `invalid Host header` | `InvalidHost` of `EncodeHeaders` | |
| `invalid :protocol header in non-CONNECT request` | `InvalidProtocol` of `EncodeHeaders` | |
| `invalid request :path %q from URL.Opaque = %q`, `invalid request :path %q` | `InvalidPath` of `EncodeHeaders` | `path`, `opaque` |
| `invalid Upgrade request header: %q`, `invalid Transfer-Encoding request header: %q`, `invalid Connection request header: %q` | `InvalidUpgrade`, `InvalidTransferEncoding`, `InvalidConnection` of `checkConnHeaders` | `value`, `count` |
| `invalid HTTP header name %q`, `invalid HTTP trailer name %q` | `InvalidName` of `validateHeaders` | `what`, `name` |
| `invalid HTTP header value for header %q`, the same for a trailer | `InvalidValue` of `validateHeaders` | `what`, `name` |
| `invalid Trailer key %q` | `InvalidTrailerKey` of `commaSeparatedTrailers` | `key` |
| `ErrRequestHeaderListSize` | `RequestHeaderListSize` of `EncodeHeaders` | `size`, `limit` |
| the error of `httpguts.PunycodeHostPort` | passed on (`InvalidLabel` of `idna.ToASCII`) | |
| `InvalidReason` of `NewServerRequest` | the same strings, in the result | |

## Memory

- `LowerHeader`, `CanonicalHeader` allocate one string of `a`; `EncodeHeaders` allocates from `context.temp` and frees (above); the strings it passes on are views.
- `NewServerRequest(rp, a)`: the URL (`URL.Free`, for a `CONNECT` a `url.URL` of `a` whose `Host` is a block of `a` too), the trailer (`textproto.MIMEHeader.Free`) and the joined `Cookie` header are memory of `a`, nothing when the request is refused. `TestNewServerRequest` and `TestNewServerRequestInvalid` count the blocks.
- `CachedCanonicalHeader` does not allocate: the string is a constant. `IsRequestGzip`, `lowerView` for a short name, `shouldSendReqContentLength`, `validPseudoPath`, `checkConnHeaders` do not allocate.

## SIMD

Go has no assembly for this package.

| Function | With vectors |
|---|---|
| `isASCIIPrint` | from 32 bytes, 16 at a time (`printPrefix16`: a comparison with the space and the tilde) |
| `lowerView` (for `asciiToLower`'s check and the lower case) | from 32 bytes, `lowerPrint16`: the check and the lower case in one pass, 16 bytes at a time into the scratch buffer |
| `asciiEqualFold` | none: two names of a few bytes; the first byte that differs ends the loop |
| `asciiToLower`, `LowerHeader` | the check is `isASCIIPrint`; the lower case is `strings.ToLower` |
| `searchHeaders` | none: a binary search over 57 names |
| `formatInt`, `shouldSendReqContentLength`, `commaSeparatedTrailers`, `NewServerRequest`'s loops | none: a few bytes, or a call of something that has a version (`strings`, `sort`) |

`docs/SIMD.md`, "`net/http/internal/httpcommon` (step 41.8)", has the numbers. `TestIsASCIIPrintSIMD` and `TestLowerViewSIMD` compare the versions with Go's loops (`simdtest`).

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `request_test.go` (v0.50.0) | 2 (`TestEncodeHeaders` with 38 cases, `TestEncodeHeaderErrors` with 15) | `TestEncodeHeaders` (in `package httpcommon_test`: `net/http` imports the package) | `TestEncodeHeaderErrors`: it compares the text of the error; the cases are in `TestEncodeHeadersTags` of `varemara_test.vare`, each with its tag and route |
| `httpcommon_test.go` | 1 | 0 | `TestNoNetHttp`, see above |

Own, in `varemara_test.vare` and `simd_test.vare`: every tag with its route and its metadata, the wire form of the headers (the cookie split, the user agent, the content length, the trace, the limit of the size to the byte), `LowerHeader` and `CanonicalHeader` with the tables checked against `textproto`, the memory of each function that allocates (a tracking allocator as `context.temp`), `NewServerRequest` for a good request, for a `CONNECT`, for `*` and for the four refusals, and the two versions with vectors against Go's loops.
