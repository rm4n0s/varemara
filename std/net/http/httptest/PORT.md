# `net/http/httptest`, ported

Source: Go 1.27.3, `reference/go/src/net/http/httptest` (`httptest.go`, `recorder.go`, `server.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

A `ResponseWriter` that records what a handler writes, a request such as a server gets it, and a server on the loopback address, with or without TLS, with a client for it. The certificate of the TLS server is the one of `net/http/internal/testcert`, which is Go's.

`go run ./cmd/portcheck net/http/httptest` is silent.

## Changed

| Go | Here | Why |
|---|---|---|
| `NewRecorder()`, `NewRequest(method, target, body)`, `NewServer(handler)`, `NewTLSServer`, `NewUnstartedServer` | the same with `a mem.Allocator = context.allocator` | new memory |
| | `ResponseRecorder.Free()`, `Server.Free()` | not in Go, where the collector frees |
| `Write` of a `ResponseRecorder` returns `http.ErrBodyNotAllowed` | the tag `BodyNotAllowed` of `ResponseRecorder.Write` and `ResponseRecorder.WriteString` | |

- **The handler of a `Server` stays the program's**, and is called on other threads. A `Server` that the program fills in by itself (`Listener` and `Config`) takes `context.allocator` when it is started.
- **`Server.Close` waits for the connections**, as in Go. `Free` then ends the thread that accepts.
- **The client of a `Server`** sends `example.com` and its subdomains to the listener, with a `Dial` of its `Transport`, where Go sets `DialContext`.

## Left out

| What | Why |
|---|---|
| `NewTestServer` | it is closed by the `Cleanup` of a `testing.TB`, which `testing` does not have, and has a network in memory for `synctest` |
| `NewRequestWithContext` | the token of `context.cancel` is the context |
| the field `Server.EnableHTTP2` | HTTP/2 is not here |

## Memory

- `NewRequest` returns a `Request` that its `Free` gives back, as one of `http.ReadRequest`.
- A `ResponseRecorder` has an arena over `a` with its headers, its body and the `Response` of `Result`. `Free` gives it back; the `Response` is not freed by itself.
- A `Server`, the connections that it accepts and those of its client are memory of `a`, which must be safe for several threads. `Free` gives them back, after every response of the client was freed.

## SIMD

None: no function of this package looks at bytes or numbers in a loop of its own. The headers and bodies are the work of `net/http`, `bytes` and `strings`.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `httptest_test.go` | 2 | 2 | |
| `recorder_test.go` | 4 | 3 | `TestRecorderPanicsOnNonXXXStatusCode`: a panic ends the run |
| `server_test.go` | 9 | 5 | four tests of `NewTestServer` |

One test is of this port, in `server_test.vare`: `TestHandshakeBrokenOffByCloseIsNotPrinted`. The tests of `net/http`'s `transport_test.go` that use this package are in `std/net/http/transport_x_test.vare`. The tests run under the thread sanitizer too.
