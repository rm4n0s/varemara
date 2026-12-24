# `net/http/httptrace`, ported in part

Source: Go 1.27.3, `reference/go/src/net/http/httptrace` (`trace.go`, and the tests `trace_test.go` and `example_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

The hooks that the client calls at the stages of a request: `ClientTrace` with its hooks, `GotConnInfo`, `WroteRequestInfo`, `DNSStartInfo` and `DNSDoneInfo`. Go hangs a trace on the `context.Context` of a request; here there is no such type, and a trace is the field `Trace` of `net/http.Request` (step 41.8, QUESTIONS 439). The transport of HTTP/2 calls the hooks. The transport of HTTP/1 calls `GetConn`, `GotConn`, `GotFirstResponseByte`, `WroteRequest`, `ConnectStart`, `ConnectDone`, `TLSHandshakeStart` and `TLSHandshakeDone` (`TestRequestTraceHooks` and `TestDontCacheBrokenHTTP2Conn` in `net/http`); the other hooks are in `net/http/PORT.md`, "Left out".

`go run ./cmd/portcheck net/http/httptrace` prints nothing for this package.

## Changed

| Go | Here | Why |
|---|---|---|
| `func WithClientTrace(ctx context.Context, trace *ClientTrace) context.Context` | `func WithClientTrace(parent *ClientTrace, trace *ClientTrace) *ClientTrace` | there are no contexts: `parent` is the trace that `ctx` would have (nil for none), and the result is `trace` itself, composed as Go composes it |
| | `func (t *ClientTrace) Free()` | a hook that is made of two (`compose...`) is a closure that takes memory, a clone; `Free` gives them back. Go has no such method |
| `compose0to0[F func()](f1, f2 F) F` and the four others | `compose0to0(f1, f2 func()) (func(), bool)` and the others, generic in the types of the arguments only | the second result says that a clone was made |
| `ClientTrace` | the same with the field `composed`, which is not exported | the bits of the hooks that are clones |

A trace is composed once: a second `WithClientTrace` for the same trace panics. The hooks of the program are the program's: a function literal in a field is good while the function that made it is, and one that is kept longer is a clone that the program frees (`std/README.md`); `Free` gives back only the clones that `compose` made, and they call the hooks of `trace` and of `parent`, which have to live as long as the composed trace.

## Left out

| What | Why |
|---|---|
| `ContextClientTrace`, `clientEventContextKey` | there are no contexts. The field `Request.Trace` is the trace of a request |
| the part of `WithClientTrace` that puts `nettrace.Trace` into the context (`internal/nettrace`) | package `net` here has no such hooks: the hooks `DNSStart` and `DNSDone` are fields that nothing calls (`ConnectStart` and `ConnectDone` are called by the `Transport` of `net/http` around its own dial). Both `net.Dialer` and the resolver would have to call them (QUESTIONS 439) |
| `example_test.go` (`Example`) | it needs `Transport.RoundTrip` of HTTP/1 to call the hooks, and `context.WithValue` |

## Errors and their tags

None: the package has no function that fails. The hooks `Got1xxResponse` and `WroteRequestInfo.Err` carry the errors of the program and of the transport.

## Memory

`WithClientTrace` allocates one clone for each hook that both traces have, and `Free` gives them back; a trace without a second trace takes no memory.

## SIMD

The package has no loop over bytes or numbers.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `trace_test.go` | 2 | 2 | |
| `example_test.go` | 1 example | 0 | see above |

The tests of this port, in `varemara_test.vare`: all 16 hooks composed in order and their clones given back (`TestComposeEveryHook`), a hook that only the old trace has is not a clone (`TestComposeTakesTheOld`), the error of the hook that is not returned is freed (`TestComposeDropsAnError`), `hasNetHooks`.
