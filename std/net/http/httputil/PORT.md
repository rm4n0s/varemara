# `net/http/httputil`, ported in part: the dumps

Source: Go 1.27.3, `reference/go/src/net/http/httputil` (`dump.go`, `httputil.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

`DumpRequest`, `DumpRequestOut` and `DumpResponse` give the bytes of a message as they stand on a connection, and `NewChunkedReader` and `NewChunkedWriter` are those of `net/http/internal`.

`go run ./cmd/portcheck net/http/httputil` is silent.

## Changed

| Go | Here | Why |
|---|---|---|
| `DumpRequest(req, body) ([]byte, error)`, `DumpRequestOut`, `DumpResponse` | `(…, body bool, a mem.Allocator = context.allocator) []byte cant` | the dump is new memory |
| `NewChunkedReader(r) io.Reader` | with `a`, and the reader is a value | see `net/http/internal` |

- **A dump that takes the body** leaves the message with another `Body` over the same bytes, as in Go. Those bytes are memory of the message (`Request.Allocator`, `Response.Allocator`), and go with it.
- **`DumpRequestOut`** runs a `Transport` over a connection that is none, as Go does: a thread reads what it writes and answers. What the two share is memory of the heap.

## Left out

| What | Why |
|---|---|
| `ReverseProxy`, `ReverseProxy.ServeHTTP`, `ProxyRequest`, `ProxyRequest.SetURL`, `ProxyRequest.SetXForwarded`, `NewSingleHostReverseProxy`, `BufferPool` (`reverseproxy.go`) | the plan has no step for the reverse proxy; this one ports `dump.go` |
| `ClientConn`, `ClientConn.Close`, `ClientConn.Do`, `ClientConn.Hijack`, `ClientConn.Pending`, `ClientConn.Read`, `ClientConn.Write`, `ServerConn`, `ServerConn.Close`, `ServerConn.Hijack`, `ServerConn.Pending`, `ServerConn.Read`, `ServerConn.Write`, `NewClientConn`, `NewProxyClientConn`, `NewServerConn`, `ErrPersistEOF`, `ErrClosed`, `ErrPipeline` (`persist.go`) | deprecated in Go: `Client` and `Server` do it |
| `ErrLineTooLong` | the tag `LineTooLong` of `Read` of the chunked reader |

## Errors and their tags

The errors of writing and reading a message are passed on. `failureToReadBody.Read.NoBody` stands for the body of a response that is dumped without it, and `emptyBody.Read.EOF` for a body of no bytes; no caller sees them.

## Memory

- A dump is memory of `a`: `free(b, a)`.
- `DumpRequestOut` takes a `Transport`, a connection, a thread and a pipe, and gives all of them back before it returns.

## SIMD

None: no function of this package looks at bytes in a loop of its own. The dumps are written by `net/http`, and searched with `bytes.Index`.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `dump_test.go` | 3 | 3 | the ten rows with an empty URL of `TestDumpRequest` are one; `TestDumpRequestOutIssue38352` has 100 rounds, not 1000 |
| `reverseproxy_test.go` | | 0 | the proxy is not here |

Besides these: `TestTransportEmptyMethod` of `transport_test.go` and `TestH12_AutoGzipWithDumpResponse` of `clientserver_test.go`, which use this package, and `TestDumpBodyErrors` of this port.
