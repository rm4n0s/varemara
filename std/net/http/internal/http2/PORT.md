# `net/http/internal/http2`, ported

Source: Go 1.27.3, `reference/go/src/net/http/internal/http2` (the package that net/http uses for HTTP/2; in Go it is bundled from `golang.org/x/net/http2`), BSD 3-Clause, see `third_party/go/LICENSE`. The files have Go's names (ending in `.vare`), Go's declarations in Go's order and Go's comments.

HTTP/2 (RFC 9113, with RFC 9218 priorities): the frames and the `Framer` that reads and writes them, flow control, the pipe and the buffer of a stream's body, the writers of frames and the write schedulers, and the types that net/http and this package share (`api.go`). **This file was written in parts** (step 41.8): part 1 is the base layer (`errors`, `ascii`, `config`, `ciphers`, `flow`, `http2`, `databuffer`, `pipe`, `frame`, `write`, `writesched`, `writesched_roundrobin`, `writesched_priority_rfc9218`, `api`); part 2 is the server (`server.vare`); part 3 is the client, the low-level Transport and the pool (`transport.vare`, `client_conn_pool.vare`); net/http's use of the package is part 4 (`std/net/http/http2.vare`, see "The glue" at the end). Every section has the parts in it, the later ones under the headings "Server (part 2)" and "Client (part 3)" or in the lines that name them. **The glue that part 4 needs is in the last section, "The glue (for part 4)".**

`go run ./cmd/portcheck net/http/internal/http2` prints nothing: the package is whole.

## Changed

Two things differ in every function alike, beyond the conventions of SPEC §17.1 (`std/README.md`):

**A function returns its results or fails, never both** (SPEC §9.1). Go's `ReadFrame`, `ReadFrameHeader` and `readMetaFrame` return a frame or a header beside an error (the frame says which stream was responsible); here the error has the metadata `streamID` (and `length` and `frameType` for the header). Go's `Read` of the pipe returns bytes or an error.

**Everything that a `Framer` gives out is a view** (the memory model of step 41.8): a frame, the bytes of a `DataFrame`, the fragment of a header block, the settings, the strings and the slice of the fields of a `MetaHeadersFrame`, `PriorityUpdateFrame.Priority`, `Framer.ErrorDetail`: all of them are good until the next call that reads a frame. Whoever keeps something copies it.

| Go | Here | Why |
|---|---|---|
| `func NewFramer(w io.Writer, r io.Reader) *Framer` | `func NewFramer(w io.Writer, r io.Reader, a mem.Allocator = context.allocator) *Framer`, and `func (fr *Framer) Free()` | the Framer owns its buffers, the frames it reads and the memory of the fields of a header block |
| `func (fr *Framer) ReadFrame() (Frame, error)`, `ReadFrameHeader() (FrameHeader, error)`, `ReadFrameForHeader(fh) (Frame, error)` | `ReadFrame() Frame cant`, `ReadFrameHeader() FrameHeader cant FrameTooLarge`, `ReadFrameForHeader(fh) Frame cant` | see above |
| `func ReadFrameHeader(r io.Reader) (FrameHeader, error)` | `func ReadFrameHeader(r io.Reader) FrameHeader cant` | |
| every `WriteXxx(...) error` of the Framer | `WriteXxx(...) cant` with the tags of "Errors" | |
| `func (f *Framer) WriteSettings(settings ...Setting) error` | the same, without defaults for `...` (it uses nothing) | |
| `func (fr *Framer) ErrorDetail() error` | `func (fr *Framer) ErrorDetail() string` | an error is a tag that a `fail` makes; the text of Go's error is the string |
| `func (fr *Framer) SetReuseFrames()` | the same, and it does nothing | a Framer has one frame of each type (`framerFrames`), which every `ReadFrame` reads into: frames are always reused. Go reuses only the `DataFrame` and only when asked |
| `frameCache`, `getReadBuf`, `fhBytes` (pool), `frameParsers` and `typeFrameParser` | `Framer.frames`, `Framer.readBuf`, an array of the function, and the switch `Framer.parseFrame` | a function that fails with its own tags cannot be an element of an array of functions; the parsers are methods of the Framer (`parseDataFrame`, ...) which write into its frames |
| `func (f *DataFrame) Data() []byte` and the other accessors | the same | a view, "does not allocate" |
| `func (fh FrameHeader) String() string`, `FrameType.String`, `Setting.String`, `SettingID.String`, `ErrCode.String`, `FrameWriteRequest.String` | the same with `a mem.Allocator = context.allocator` as the last parameter | new memory in every case, `strings.Free(s, a)`; `fmt` calls them with its own |
| `func (s Setting) Valid() error` | `func (s Setting) Valid() cant ConnectionError` | |
| `func (f *SettingsFrame) ForeachSetting(fn func(Setting) error) error` | `func (f *SettingsFrame) ForeachSetting(fn func(Setting) cant) cant` | |
| `func (f *SettingsFrame) HasDuplicates() bool` | the same | above 9 settings it uses a bit for each of the 65536 ids, in the memory of the function (8 KB), where Go has a map |
| `func summarizeFrame(f Frame) string` | `func summarizeFrame(f Frame, a mem.Allocator = context.allocator) string` | |
| `func httpCodeString(code int) string` | `func httpCodeString(code int, scratch *[20]byte) string` | writes the digits into the caller's array and makes no string: it is on the path of every response |
| `type closeWaiter chan struct{}` | `type closeWaiter struct{ ch *sync.Chan[struct{}] }` with `Init(a)`, `Close`, `Wait` and `Free` | |
| `type bufferedWriter` over a `bufio.Writer` from `bufWriterPool` | the same with a `bufio.Writer` that it makes at the first `Write` and frees at `Flush`; `newBufferedWriter(conn, timeout, a)` and `Free` | the pool is replaced by an owned buffer; the writer `bw` writes to is a field of the block (`bufferedWriter.tw`), since `bufio` keeps its address |
| `var sorterPool`, `type sorter` | `type sorter` with `Keys(h)` and `Free()` | the array is the sorter's, and `encodeHeaders` frees it |
| `var clientPreface = []byte(ClientPreface)` | `var clientPreface = [24]byte{...}` | a conversion of a string is not made at run time |
| `type pipe` with `err`, `breakErr error` and `donec chan struct{}` | `err`, `breakErr` are a `pipeClose` (how it was closed, and a copy of the error), `donec` is a `*sync.Chan[struct{}]`, the pipe owns its buffer (`pipeBuffer` has `Free`) | see "Errors" and "Memory" |
| `func (p *pipe) CloseWithError(err error)` with `io.EOF` | `CloseWithError(err)` for an error, `CloseEOF()` for `io.EOF`; the same for `BreakWithError`/`BreakEOF` and `closeWithErrorAndCode`/`closeEOFAndCode`; `Err()` returns a copy (nil for the end), and `Closed()` tells whether and how | the end of the data is the tag `EOF` of `pipe.Read`, not a value |
| `func (p *pipe) Done() <-chan struct{}` | `func (p *pipe) Done() *sync.Chan[struct{}]` | a channel of the pipe, closed when the pipe is |
| `type dataBuffer` with `getDataBufferChunk` from five `sync.Pool`s | the same, with chunks of the same five sizes that are blocks of the allocator, given back as they are read; `newDataBuffer(expected, a)`, `Free()`; `Read` and `Write` have Go's results minus the error that cannot happen | |
| `type writeFramer interface { writeFrame; staysWithinBuffer }` | adds `release(a mem.Allocator)`; every writer is a pointer to a block of the allocator of the connection (`new(writeData, a)`), and `release` gives it back | Go's writers are values in an interface, and garbage; the schedulers keep them in queues, so each is a block |
| `type writeSettings []Setting`, `func (se StreamError) writeFrame` | `type writeSettings struct{ s [dynamic]Setting }` with `newWriteSettings(a, settings...)`; the request to reset a stream is `type writeRSTStream struct{ StreamID; Code }` | `StreamError` is a tag, not a type; the list is owned |
| `writePingAck{pf *PingFrame}` | `writePingAck{data [8]byte}` | the frame is a view of the Framer and is gone at the next `ReadFrame`; the ack may be written later |
| `type WriteScheduler interface` | adds `Free()`; `newRoundRobinWriteScheduler(a)` and `newPriorityWriteSchedulerRFC9218(a)` take the allocator of the connection; `Free` releases the writers of the frames that are still queued | |
| `FrameWriteRequest.done chan error` | `done *sync.Chan[error]` (a channel with room for 1); `replyToWriter(err)` sends a copy that the receiver frees (nil for none), and no longer sets `wr.write = nil`; `release(a)` gives the writer back | an error that goes through a channel is a clone |
| `func (wr FrameWriteRequest) Consume(n int32)` | the same; the two frames that it returns are new writers of `stream.sc`'s allocator, and `writeQueue.consume(n, a)` releases the writer that they replace | |
| `writeQueuePool []*writeQueue` | `struct{ qs [dynamic]*writeQueue; alloc }` with `get`, `put` (which releases the frames of the queue) and `free` | |
| `func configFromTransport(h2 *Transport) Config` | `func configFromTransport(t1 TransportConfig) Config` | it only reads `h2.t1`; the type `Transport` comes with part 3 |
| `ClientRequest.Context`, `.Cancel <-chan struct{}` | `Cancel *cancel.Token` (nil for none) and `Trace *httptrace.ClientTrace` | there is no `context.Context` |
| `ClientRequest.GetBody func() (io.ReadCloser, error)` | `GetBody func(a mem.Allocator) io.ReadCloser cant` | |
| `ServerRequest.Context` | `ServerRequest.Cancel *cancel.Token` | |
| `ClientResponse`, `ServerRequest` | each owns an arena (`memory`) with its strings, headers and URL, `Allocator()` and `Free()` | the body is not in it: the stream owns that |
| `ClientRequest.Clone()` | `Clone(a mem.Allocator = context.allocator) *ClientRequest` | new memory |
| `ServerConfig.ErrorLog() *log.Logger` | the same: net/http's server logs through a `*log.Logger` too | |

**The tables are constant data** (`std/README.md`, rule 10): the map `errCodeName` is the array `errCodeNames` and `errCodeName(e)`, `settingName` a switch, `flagName` (a map of maps) a switch, `frameNames` an array (as in Go: the types `0xa` to `0xf` have the name `""` there, and `UNKNOWN_FRAME_TYPE_n` after 0x10), `stateName` an array.

`ciphers.vare` is Go's file without a change but the header: the constants of the IANA list and `isBadCipher`.

### Server (part 2)

`server.vare` is `server.go` in Go's order, with Go's names and comments. What the threads, the memory and the errors of this port change is in the lines below, and not repeated for each function:

- **A goroutine is a thread**, and a channel is a `sync.Chan` or the one mailbox `serveQueue` (below, "Design notes"). `serverConn` has three threads of its own (the serve loop, which is the thread of `ServeConn`, the reader `readFrames` and the writer `writeFrameAsync`) and one thread for each running handler.
- **A request lives until its handler returns.** The `ServerRequest`, its header, URL and body, the `responseWriter` and everything that the handler made with `context.allocator` of the stream are memory of the stream's arena (`stream.arena`), which the serve loop destroys when the stream is closed, its handler has returned and no frame of it is being written. Go's tests that read the body or use the request after the handler has exited (`read_after_handler_exit` of `TestServerResetStreamUnreadBody`) have no counterpart.
- **Every function that can fail has `cant`**, with the tags of "Errors and their tags"; a function of Go that returns an error beside a value returns the value or fails.

| Go | Here | Why |
|---|---|---|
| `func (s *Server) ServeConn(c net.Conn, opts *ServeConnOpts)` | the same | the connection is the caller's: `ServeConn` closes it, the caller frees it |
| `type ServeConnOpts struct { Context, BaseConfig, Handler, UpgradeRequest, Settings, SawClientPreface }` | `{ BaseConfig, Handler, SawClientPreface }` | the token of `context.cancel` of the thread that calls `ServeConn` is the context of the connection; the h2c upgrade (`UpgradeRequest`, `Settings`) is left out |
| `func ConfigureServer(s *http.Server, conf *Server) error` | `func (s *Server) Configure(conf ServerConfig, tcfg *tls.Config) cant MissingRequiredCipher` | this package does not import net/http: net/http (part 4) passes its `TLSConfig`; the pools of error channels are not here |
| `func (s *Server) Free()` | an addition | the table of the connections; no connection may be served any more |
| `func (s *Server) GracefulShutdown()` | new; Go calls `sc.startGracefulShutdown` from `http.Server.Shutdown` | there is no `http.Server` here. A connection that `ServeConn` puts into the table after the call is told too; in Go it is not, and `http.Server.Shutdown` waits until its client goes away |
| `Handler`, `ResponseWriter` | `Handler.ServeHTTP(*ResponseWriter, *ServerRequest)`; `ResponseWriter` is the struct `responseWriter` (it implements `Flush`, `FlushError`, `Push`, `SetReadDeadline`, `SetWriteDeadline`, `EnableFullDuplex`, `Header() *Header`, `WriteHeader`, `Write`, `WriteString`, `Abort`) | no interface to type-assert: Go's `http.Flusher`, `http.Pusher`, `http.CloseNotifier` and `http.ResponseController` are methods of the struct |
| `Write(p []byte) (int, error)`, `WriteString` | `Write(p) (n int) cant`, `WriteString(s) (n int) cant`, with `BodyNotAllowed` and `ContentLength` of `write`, and the error of the connection or the stream passed on | |
| `CloseNotify() <-chan bool`, `Request.Context()` | `ServerRequest.Cancel`, a `*cancel.Token`: done when the stream is reset, the client goes away or the handler returns | there are no contexts in the language |
| `Push(target string, opts *PushOptions) error` | `Push(target, method string, header Header) cant RecursivePush, InvalidTarget, SchemeMismatch, NoHost, PseudoHeader, ForbiddenHeader, BadMethod` and the helpers `IsRecursivePush`, `IsPushLimitReached`, `IsNotSupported` (Go's `ErrRecursivePush`, `ErrPushLimitReached` and `http.ErrNotSupported`) | |
| `panic(http.ErrAbortHandler)` | `ResponseWriter.Abort()`, and the handler returns | there is no `recover`; the answer is broken off and the stream gets RST_STREAM(INTERNAL_ERROR) |
| `Request.Body` (`*requestBody`) | `requestBody.Read(p) (n int) cant EOF` (the end is the tag `EOF`; other errors are passed on) and `Close()` | |
| `prefaceTimeout`, `firstSettingsTimeout`, `goAwayTimeout` (constants and a variable) | all three are variables | the tests of this port shorten them |
| `serverConn.testHookOnPanic`, `sc.testHookCh`, `TestServeConn(c, opts, newf)`, `sc.TestStreamExists`, `TestStreamState`, `TestFlowControlConsumed`, `TestHPACKEncoder`, `TestFramerMaxHeaderStringLen`, `TestStartGracefulShutdown` (`export_test.go`) | `serverConn.hooks` (an interface `serverHooks` with `beforeFree` and `overrideTLS`), `serveConn(c, opts, newf)` as Go's `TestServeConn`; the tester asks the state of the serve loop with `onServe`, a function that the serve loop runs | the tests are in the package itself |
| `(sc *serverConn) sendServeMsg(...)`, `serveMsgCh`, `wantWriteFrameCh`, `wroteFrameCh`, `bodyReadCh`, `readFrameCh`, `readFrameErrCh`, `doneServing` | `serveQueue` (one mailbox of `serveMsg`s, FIFO, with `push`, `pop`, `close`, `drain`), `closeWaiter` | Go's `select` over several channels gives no order; one queue does, and a thread that sends to it never blocks |
| `startPushRequest.done chan error`, `writeData` `done` channels | `sync.Chan[error]` of capacity 1, owned by the sender; a sender that is released before the answer abandons its channel to the stream (`stream.abandon`) | the answer of the serve loop is never lost and never sent to a freed channel |
| `http.Header` of `Header()` | `Header() *Header` | the map is the stream's, `Header` is `textproto.MIMEHeader` |

### Client (part 3)

`transport.vare` is `transport.go` and `client_conn_pool.vare` is `client_conn_pool.go`, in Go's order, with Go's names and comments. Go 1.27's package is the low-level one: `Transport` is what net/http's transport uses for the connections that it hands over (`NewClientConn`, `AddConn`), and its pool never dials (`noDialClientConnPool`). What the threads, the memory and the errors of this port change is in the lines below, and not repeated for each function:

- **A goroutine is a thread, a channel is a flag.** The reader of a connection (`readLoop`) is a thread. Go's `go cs.doRequest(...)` is a thread that starts when the headers of the request are written: **the header phase of `roundTrip` (the wait for a free stream, the encoding, the write of the HEADERS) runs on the thread of the caller**, the rest of the request (the body, the wait for the 100, the wait for the end of the stream, the cleanup) on the thread of the request. A ping, the GOAWAY of a closing connection, the close of a request body and the dial of the pool each have a short thread too (`bgSet`): they are joined when the connection is given back.
- **Go's `sync.Cond` and the channels `cs.abort`, `donec`, `peerClosed`, `respHeaderRecv`, `on100`, `reqBodyClosed`, `readerDone`, `seenSettingsChan` are flags under `cc.mu` and one futex word `cc.gen`.** `broadcast()` changes the word and wakes; `waitLocked(tok, deadline)` lets go of `cc.mu`, waits for the word and takes it back. A `cancel.Token` is poll-only and cannot wake a futex, so a thread that waits and has a token wakes every `cancelPollInterval` (25 ms; a variable) to look at it, as net/http's transport does with 50 ms. A deadline (`ResponseHeaderTimeout`, the 100-continue wait) is the deadline of the wait.
- **`context.Context` is `ClientRequest.Cancel`, a `*cancel.Token`** (nil for none). A request whose token is done fails with the error of `cancel.Check` (`Cancelled`, `DeadlineExceeded`). `ClientConn.Shutdown(ctx)` and `Ping(ctx)` take a token.
- **The request is the caller's, the response is its own.** `ClientConn.RoundTrip(req) *ClientResponse cant`: the response has an arena (`ClientResponse.Free()` gives back the header, the body, the trailers (`ClientRequest.ResTrailer`) and the gzip reader), and the caller closes `Body` before it frees it. The stream (`clientStream`) is a block that is held by the caller, by the thread of the request, by the reader while it works on a frame and by an open body (`holds`; the last `unhold` gives it back): Go leaves it to the collector. `ClientRequest` has no `clientStream` field (Go has it to save an allocation).
- **Connections are given back lazily.** A `ClientConn` is freed by `Transport.reap` when it is closed, its reader has ended, nothing holds a stream, a reservation, a response that is not freed (its `TLS` points into the connection; `pins`), whoever made the connection or got it from the pool and still works with it (`pins` too: `newClientConn` and `GetClientConn` return a connection that is pinned) or the `NetHTTPClientConn` (`reapable`); `reap` runs at the entry points that a user's thread calls (`RoundTrip`, `RoundTripOpt`, `CloseIdleConnections`, `AddConn`, `NewClientConn`), never from the reader or a timer thread, which the connection waits for. `Transport.Free()` closes and frees all that is left.
- **Closures that outlive their frame** are cloned (`clone`) by the call that keeps them: the internal state hook, the `readFn` of a stream that copies the trailers; the timers (`idleTimer`, `pingTimer`, `unusedTimer`, the force-close timer) run methods made in small functions (`newIdleTimer`, ...).
- **Every function that can fail has `cant`**; Go's errors that are values (`errClientConnClosed`, ...) are functions that make the error (`errClientConnClosed()`), so the route starts at the one that fails. A function of Go that returns a response and an error returns the response or fails.

| Go | Here | Why |
|---|---|---|
| `func (t *Transport) NewClientConn(c net.Conn, internalStateHook func()) (NetHTTPClientConn, error)` | `NewClientConn(c, internalStateHook) NetHTTPClientConn cant`; the transport is made by `NewTransport(t1 TransportConfig, a mem.Allocator = context.allocator) *Transport`, freed by `Free()` | no `http.Transport` here (part 4 passes its `TransportConfig`) |
| `type Transport struct { t1 *http.Transport; connPoolOnce; connPoolOrDef; transportTestHooks }` | `{ t1 TransportConfig; connPool noDialClientConnPool; alloc; Dialer ConnDialer; mu; conns }` | `t1` is the interface of `api.vare`; **`Dialer` is new**: the connection that `clientConnPool` dials (Go's `Transport.DialTLS`/`DialTLSContext` of x/net's Transport, which Go 1.27's package no longer has) |
| `func (cc *ClientConn) RoundTrip(req *http.Request) (*http.Response, error)` | `RoundTrip(req *ClientRequest) *ClientResponse cant` | `ClientRequest` and `ClientResponse` are the types of `api.vare` |
| `func (t *Transport) RoundTripOpt(req, opt RoundTripOpt) (*http.Response, error)`, `RoundTrip` | the same, `cant UnsupportedScheme`; a failure of the pool is `NoCachedConn` (`IsNoCachedConn(err)`) | `ErrNoCachedConn` is a tag |
| the delay of a retry, `time.Second * backoff` | `retryBackoffUnit * backoff`, a variable | the tests shorten it |
| `ClientConn.Shutdown(ctx)`, `Ping(ctx)` | `Shutdown(tok)`, `Ping(tok)` | tokens, see above |
| `ClientConn.Close() error`, `NetHTTPClientConn.Close()` | `Close() cant` | |
| `NetHTTPClientConn` | a value (`{cc}`) with `RoundTrip`, `Close`, `Err`, `Reserve`, `Release`, `Available`, `InFlight`, `Ping` and **`Free()`**, which gives the connection back to the transport (it is `reapable` after that) | ownership |
| `GoAwayError` | the tag `GoAway` of `errGoAway`, with `lastStreamID`, `errCode`, `debugData`; `IsGoAwayError(err) (lastStreamID, code, debugData, ok)` | |
| `ErrNoCachedConn`, `errClientConnUnusable`, ... | tags, see "Errors and their tags" | |
| `ClientConn.TestSetNetConn`, `TestNewClientConn`, `TestSetNewClientConnHook`, `TestPeerMaxHeaderTableSize`, `TestHPACKEncoder`, `transportTestHooks` (`export_test.go`) | the interface `clientConnHooks` (`onStream`), the tests are in the package and read the fields | |
| `ClientConn.writeHeader` in a closure with `cc.hbuf`; `bufWriterPool`, `bufioReaderPool`, `frameBufferPool`, `errorChanPool`, `sync.Pool`s | the buffers are owned by the connection (`bufferedWriter`, `bufio.Reader`, `hbuf`) and freed with it | |
| **A GOAWAY of a connection error** | **sent and flushed** (a thread writes it, and the connection waits for it at most 250 ms); Go writes it into the buffer of the connection and closes without flushing, so it never reaches the peer (`TestTransportWindowUpdateBeyondLimit` expects no frame; here it expects the GOAWAY, then the close) | RFC 9113 6.8 asks for it; a deviation that costs a frame |
| `ClientConn.Ping` writes the PING on the caller's goroutine | the write is on a thread (`startPingWriter`) and a `pingCall` is counted by the caller and the thread | the write can block, and a token must still end the wait |

**Retries.** `Transport.RoundTripOpt` retries as Go does (`shouldRetryRequest`, `canRetryError`, up to 7 times, backoff from the second retry), on the connections of the pool. When the pool has no other connection the retry fails with `NoCachedConn`, which net/http answers by dialing (part 4).

## Left out

| What | Why |
|---|---|
| `gotrack.go` (`DebugGoroutines`, `goroutineLock`, `serveG.check`, ...) and `gotrack_test.go` | it asserts that functions run on the goroutine that they are meant to: there are no goroutine ids. The threads of a connection are joined by its owner |
| `StreamError.As`, `reflect` use of `errors.go` | `errors.As` is not here (rule 6); a stream error is the tag `StreamError` |
| `ConnectionError`, `StreamError`, `goAwayFlowError`, `connError`, `pseudoHeaderError`, `duplicatePseudoHeaderError`, `headerFieldNameError`, `headerFieldValueError`, `errMixPseudoHeaderTypes`, `errPseudoAfterRegular`, `errStreamID`, `errDepStreamID`, `errPadLength`, `errPadBytes`, `errReadEmpty`, `errClosedPipeWrite`, `errUninitializedPipeWrite`, `ErrFrameTooLarge`, `errFromPeer` | tags, or `headerProblem`, or a constant: see "Errors and their tags" |
| `ErrAbortHandler`, `ErrBodyNotAllowed`, `ErrNotSupported`, `ErrSkipAltProtocol` (api.go) | tags of the functions that make them (`responseWriter.Write`, the transport); there is no `ErrAbortHandler`: no `recover`, so a handler cannot be stopped by a panic. `net/http` has `Hijacker` for it |
| `LocalAddrContextKey` (api.go) | a request has no context to put a value in; `ServerRequest` has `RemoteAddr` and the connection has the local address |
| `httpError`, `errTimeout` | the tag `Timeout` of the transport's function that waits for the headers (part 3) |
| `bufWriterPool`, `fhBytes`, `dataChunkPools`, `sorterPool`, `frameCache`, `getReadBuf` | the pools are owned buffers, see above |
| `streamEnder`, `headersEnder`, `headersOrContinuation` | kept: `headersOrContinuation` is used by `readMetaFrame` |
| `connectionStater` | kept (api of part 3) |
| `config_test.go` (4 tests), `connframes_test.go`, `netconn_test.go`, `clientconn_test.go`, `synctest_test.go`, `export_test.go`, `server_internal_test.go`, `server_push_test.go`, `server_test.go`, `transport_*_test.go` | the first four tests, and the test infrastructure of the others, are built on `testing/synctest` (a fake clock and fake network of goroutines), which is not ported; the settings they check (`TestConfigServerSettings`, `TestConfigTransportSettings`, `TestConfigPingTimeout*`) are checked by `TestConfigDefaults` and `TestConfigFromServerAndTransport` here for the configuration, and the rest by the tests of parts 2 and 3 with real connections |
| `TestNoUnicodeStrings` (`http2_test.go`) | it reads the Go source files of the package from the disk and looks for calls of `strings.ToLower` and the like; the library is embedded in the compiler. The check holds by reading: the only Unicode-aware calls are in `ascii.vare` (`strings.ToLower` after `isASCIIPrint`), as in Go |
| `waitErrCondition`, `equalError`, `Must`, `condSkipFailingTest`, the flags `-known_failing` and `-verboseh2` of `http2_test.go` | not used by the tests of this part; `waitCondition` and `SetForTest` are in `http2_test.vare` for the next parts |
| `transport.go`, `client_conn_pool.go`, and their exported names | part 3: here, see "Client (part 3)" |
| **Client (part 3):** `transport.go`'s `Transport.DialTLS`, `DialTLSContext`, `TLSClientConfig`, `ConnPool`, `TLSClientConfig`, `AllowHTTP`, `DisableCompression`, `MaxHeaderListSize`, `StrictMaxConcurrentStreams`, `ReadIdleTimeout`, `PingTimeout`, `WriteByteTimeout`, `CountError` fields and `ConfigureTransport(s)`, `ConfigureTransports` | Go 1.27's package has none of them: its `Transport` is configured by net/http's (`t1`, `TransportConfig`), which is part 4's |
| `ClientConnPool`, `clientConnPool`'s `dialOnMiss` path as seen from net/http | kept (`clientConnPool.GetClientConn` dials through `Transport.Dialer`, tested), but net/http's `Transport` uses `noDialClientConnPool` as in Go, which never does |
| `(*http.Transport).dial`, `tlsConn` handshake of `dialTLS`'s context `ctx` | the dial is `tls.Dialer.Dial` (with ALPN h2) under the token of `context.cancel`; `Transport.Dialer` is for the tests and for part 4's own dial |
| `http2.Transport.RoundTripOpt`'s `http.Request.Cancel` channel, `Request.Context` | `ClientRequest.Cancel` |
| `errReqBodyTooLong`'s `ErrReqBodyTooLong`, `ErrRequestHeaderListSize`, `ErrResponseHeaderListSize`, `ErrNoCachedConn`, `ErrClientConnForceClosed`, `ErrClientConnNotEstablished`, `ErrConnectionUnavailable`, `ErrExtendedConnectNotSupported` | tags (see "Errors and their tags"); `errResponseHeaderListSize` is a constant: the `cause` of the stream error |
| `gzipReader.fs.ErrClosed`, `os.ErrDeadlineExceeded` | the tags `Closed` (`errBodyClosed`) and `Timeout` |
| `traceFirstResponseByte`, ... `httptrace` | kept: the hooks of `httptrace.ClientTrace` are called as in Go (`GotConn`, `GetConn`, `WroteHeaders`, `Wait100Continue`, `WroteRequest`, `GotFirstResponseByte`, `Got1xxResponse`, `Got100Continue`) |
| `transport_test.go`: 48 of its 160 tests | see "Tests": the ones that need net/http's `Transport`, `Client` or `Server`, the `synctest` bubble of `newTestTransport` (a second connection that the pool dials), or are benchmarks |
| **Server (part 2):** `ServeConnOpts.Context`, `UpgradeRequest`, `Settings`, `upgradeRequest` and the h2c upgrade of `serveConn` | an unencrypted connection with the HTTP/1.1 `Upgrade` is a matter of net/http (part 4): it reads the request, and calls `ServeConn` with `SawClientPreface` |
| `ErrAbortHandler`'s `recover` in `runHandler`, `handlerPanicRST`'s `debug.Stack` and `sc.logf("http2: panic serving ...")` | no `recover` (`Abort` is the way out); `handlerPanicRST` is kept for `Abort` |
| `closeNotifier`, `responseWriter.CloseNotify`, `http.Hijacker`, `http.ResponseController`'s `Unwrap` | the token `ServerRequest.Cancel`; there is no hijack of an HTTP/2 stream |
| `serveG`, `sc.serveG.check()`, `testHookCh`, `debugServerConnections`, `sc.testHookOnPanic` | see `gotrack.go`; the test hooks are `serverHooks` |
| `errChanPool`, `writeDataPool`, `sync.Pool`s of the server | the channels and writers are owned blocks (`new(T, sc.alloc)`, `release`) |
| `(*Server).ServeConn`'s `http2.Server.MaxHandlers`, `MaxConcurrentStreams`, `MaxReadFrameSize`, ... fields | they are `Config` (`config.vare`), as in Go 1.27's package |
| `server_test.go`: `TestServer_Advertises_Common_Cipher` | it runs a net/http server and a net/http transport over TLS with a fake network; the check that Go's defaults include the required cipher is the one of `Server.Configure` (`TestServerServeNoBannedCiphers`); the connection with a good TLS 1.2 cipher is `TestServer_TLSGoodCipher` |
| `server_test.go`: `TestServerRFC9218PrioritySmallPayload` | it checks that, in the current implementation, frames of ten streams that write one byte at a time in a loop are written equally often (within 1 %) when a client reads one byte at a time from a synchronized fake network; the scheduler's choice depends on how fast the handler threads come back, and on real threads it is not deterministic. The behaviour of the three cases of RFC 9218 (priority, ignored behind a proxy, client unaware) is `TestServerRFC9218Priority`, `...IgnoredWhenProxied`, `...Aware`, with 1 MiB responses |
| `server_test.go` tests that use `synctest.Wait`/`st.advance` to move the clock (idle timeout, ping, write byte timeout) | ported with the real clock and timeouts of 200 to 400 ms: `TestServerIdleTimeout`, `TestServerIdleTimeout_AfterRequest`, `TestServerPingSent`, `TestServerPingResponded`, `TestServerWriteByteTimeout`; the second tries again with a longer timeout when a loaded machine let it end before the request was there |
| `server_test.go`: the hook `SetTestHookOnPanic` of `TestServer_NoCrash_HandlerClose_Then_ClientClose` | there is no `recover`: a panic of the serve loop ends the program, which the test would show; the sequence of frames is Go's |
| `server_test.go`: `testServerResponse` uses `http.ResponseWriter` | the handlers are functions of `*ResponseWriter` and `*ServerRequest`; errors that a handler finds are noted with `serverTester.errorf` and shown by the test, since the T is the test thread's |

## Errors and their tags

A function fails only with its own tags, so a name of Go's error that several functions return is a tag of each (`parseDataFrame.ConnectionError`, `parseSettingsFrame.ConnectionError`, ...); `err.Tag.Name` is the same for all, and the helpers ask by it.

| Go | Here | Metadata |
|---|---|---|
| `ConnectionError(code)` | the tag `ConnectionError` of `Setting.Valid`, `Framer.checkFrameOrder`, the parsers (`Framer.parseDataFrame`, `parseHeadersFrame`, `parsePriorityFrame`, `parseRSTStreamFrame`, `parseSettingsFrame`, `parsePushPromise`, `parsePingFrame`, `parseGoAwayFrame`, `parseWindowUpdateFrame`, `parseContinuationFrame`, `parsePriorityUpdateFrame`) and `Framer.readMetaFrame`; `IsConnectionError(err) (ErrCode, bool)` | `code` (the ErrCode); `reason` where Go's `connError` had one (the text that `Framer.ErrorDetail` returns); `streamID`, `length`, `frameType` for the frame header of `checkFrameOrder`; `streamID` for `readMetaFrame`, where Go returns the frame |
| `connError{code, reason}` | the same tag, with `reason`; `Framer.readFrameForHeader` copies the reason into `errDetail` and passes the error on | |
| `StreamError{StreamID, Code, Cause}` | the tag `StreamError` of `Framer.parseWindowUpdateFrame`, `parseHeadersFrame` and `readMetaFrame`; `IsStreamError(err) (streamID, code, cause, ok)` | `streamID`, `code`, `cause` (the text of Go's cause, `""` for none) |
| `errFromPeer` | the constant `errFromPeer = "received from peer"`, the `cause` of a stream error that the peer sent | |
| `goAwayFlowError` | `IsGoAwayFlow(err)`: the tag `GoAwayFlow` of the server's function that finds the overflow (part 2) | |
| `ErrFrameTooLarge` | the tag `FrameTooLarge` of `Framer.ReadFrameHeader` and of `Framer.endWrite`; `IsFrameTooLarge(err)` | `streamID`, `length`, `frameType`, `looksHTTP1` (true for the header that "HTTP/1.1 " makes: Go says so in the text of its error) for the read; `length` for the write |
| `io.ErrShortWrite` of `endWrite` | the tag `ShortWrite` of `Framer.endWrite` | `written`, `length` |
| the error of the writer of `endWrite` | passed on | |
| `io.ErrUnexpectedEOF` of `readByte`, `readUint32` | the tags `UnexpectedEOF` of `readByte` and of `readUint32`, which the parsers of DATA, HEADERS and PUSH_PROMISE pass on (Go returns the error as it is, not a connection error: the server closes without GOAWAY) | |
| `io.ErrUnexpectedEOF` of the payload read | `UnexpectedEOF` of `io.ReadFull`, passed on; a frame whose read ends before its first byte fails with the tag `EOF` of the reader | |
| `errStreamID` | the tag `StreamID` of `Framer.startWriteDataPadded`, `WriteHeaders`, `WritePriority`, `WritePriorityUpdate`, `WriteRSTStream`, `WriteContinuation`, `WritePushPromise` | `streamID` |
| `errDepStreamID` | the tag `DepStreamID` of `Framer.WriteHeaders` and `WritePriority` | `streamID` |
| `errPadLength`, `errPadBytes` | the tags `PadLength` (metadata `length`) and `PadBytes` of `Framer.startWriteDataPadded` | |
| `errors.New("illegal window increment value")` | the tag `IllegalWindowIncrement` of `Framer.WriteWindowUpdate` | `increment` |
| `errors.New("illegal use of AllowIllegalReads with ReadMetaHeaders")` | the tag `IllegalReads` of `Framer.readMetaFrame` | |
| `pseudoHeaderError`, `duplicatePseudoHeaderError`, `headerFieldNameError`, `headerFieldValueError`, `errMixPseudoHeaderTypes`, `errPseudoAfterRegular` | the values of `headerProblem`; their text (Go's `Error()`) is the `cause` of the `StreamError` of `readMetaFrame` and `Framer.ErrorDetail` | |
| `errReadEmpty` | the tag `ReadEmpty` of `dataBuffer.Read` | |
| `errClosedPipeWrite`, `errUninitializedPipeWrite` | the tags `ClosedPipeWrite` and `UninitializedPipeWrite` of `pipe.Write` | |
| `io.EOF` of the pipe | the tag `EOF` of `pipe.Read` (it stands for `io.Reader.Read.EOF`); any other error that closed the pipe is returned as a copy | |

### Server (part 2)

Each of these is the tag of one function, and has a route test (`TestOwnErrorValues`, `TestOwnProcessErrorRoutes`, `TestOwnRoutesOfBlankConn`, `TestOwnBodyReadRoutes`, `TestOwnWriteRoutes`, the tests of the push and of `Server.Configure`).

| Go | Here | Metadata |
|---|---|---|
| `errClientDisconnected`, `errClosedBody`, `errHandlerComplete`, `errStreamClosed`, `errHandlerPanicked`, `errStreamCause`/`StreamError{..., Cause: err}` | the tags `ClientDisconnected`, `ClosedBody`, `HandlerComplete`, `StreamClosed`, `HandlerPanicked` of `errClientDisconnected()` and the like, `StreamCause` (`cause`: the text of the error that closed the stream) and `StreamError` of `errStreamError` | |
| `ConnectionError(code)` in `processFrame`, `processPing`, `processWindowUpdate`, `processResetStream`, `processSettings`, `processSetting`, `processSettingInitialWindowSize`, `processData`, `processHeaders`, `stream.processTrailerHeaders`, `scheduleHandler` | the tag `ConnectionError` of each | `code` |
| `StreamError{...}` in `processFrame`, `processWindowUpdate`, `processData`, `processHeaders`, `stream.processTrailerHeaders`, `checkPriority`, `processPriorityUpdate`, `newWriterAndRequest`, `newWriterAndRequestNoBody` | the tag `StreamError` of each | `streamID`, `code`, `cause` |
| `goAwayFlowError{}` | the tag `GoAwayFlow` of `processWindowUpdate`; `IsGoAwayFlow` | |
| `errors.New("http2: TLSConfig.CipherSuites is missing ...")` | the tag `MissingRequiredCipher` of `Server.Configure` | |
| `errPrefaceTimeout`/`errors.New("timeout waiting for client preface")`, `fmt.Errorf("bogus greeting %q", ...)` | the tags `PrefaceTimeout` and `BadPreface` of `readPreface` | |
| `fmt.Errorf("sender tried to send more than declared Content-Length of %d bytes", n)`, `errors.New("request declared a Content-Length of ...")` | the tags `ContentLengthExceeded` (`declared`) of `errBodyTooLong` and `ContentLengthShort` (`declared`, `wrote`) of `errBodyTooShort`, which a handler reads from the body | |
| `os.ErrDeadlineExceeded` | the tag `DeadlineExceeded` of `errDeadlineExceeded`, which a read of the body gets when `SetReadDeadline` has passed | |
| `io.EOF` of `requestBody.Read` | the tag `EOF` of `requestBody.Read` | |
| `ErrBodyNotAllowed`, `errors.New("http2: handler wrote more than declared Content-Length")` | the tags `BodyNotAllowed` and `ContentLength` (`declared`, `wrote`) of `responseWriter.write` | |
| `ErrRecursivePush`, `errors.New("...")` of `Push` | the tags `RecursivePush`, `InvalidTarget` (`target`), `SchemeMismatch` (`scheme`, `want`), `NoHost`, `PseudoHeader` (`name`), `ForbiddenHeader` (`name`), `BadMethod` (`method`) of `responseWriter.Push`; `ConnectionHeader` and `InvalidTE` of `checkValidHTTP2RequestHeaders`, which `Push` passes on | |
| `http.ErrNotSupported`, `ErrPushLimitReached` | the tags `NotSupported` of `errNotSupported` (push disabled by the client) and of `allocatePromisedID` (push turned off before the PUSH_PROMISE was written), `PushLimitReached` of `allocatePromisedID`; `IsNotSupported`, `IsPushLimitReached` | |
| the errors of the connection when a handler writes | the `ClientDisconnected` or `StreamClosed` of the functions above, and the error of the connection (`Closed`, `Reset`, `Timeout`) passed on | |

A `StreamError` is not terminal (`terminalReadFrameError`); every other error of `ReadFrame` is. `Framer.countError` gets the tokens of Go's `countError` (`frame_data_stream_0`, ...) before each failure, as in Go; `TestParseErrors` asks for each.

### Client (part 3)

Each of these is the tag of one function (a function lists only its own), and has a route test (`TestTransportErrorRoutes` for the ones that are made inside the connection and end in its state, and the tests named in the last column for the others: a route that has more than one step is written with the first step, `clientStream.writeRequestRest->clientStream.writeRequestBody.ReqBodyTooLong`).

| Go | Here (tag, function) | Metadata | Test |
|---|---|---|---|
| `ErrNoCachedConn` (`noCachedConnError`) | `NoCachedConn`, `clientConnPool.getClientConn`; `IsNoCachedConn(err)` | | `TestTransportNoCachedConn`, `TestPoolAddConn` |
| unsupported scheme (`fmt.Errorf("http2: unsupported scheme")`) | `UnsupportedScheme`, `Transport.RoundTripOpt` | `scheme` | `TestTransportUnsupportedScheme` |
| `errClientConnClosed`, `errClientConnUnusable`, `errClientConnNotEstablished`, `errClientConnGotGoAway`, `ErrClientConnForceClosed` | `ClientConnClosed`, `ClientConnUnusable`, `ClientConnNotEstablished`, `ClientConnGotGoAway`, `ClientConnForceClosed`, of the functions `errClientConnClosed()`... (they are what `canRetryError` and the retry loop ask by `err.Tag.Name`) | | `TestTransportErrorRoutes`, `TestTransportRequestOnUsedConnectionThatCannotBeReused`, `TestTransportRequestOnConnectionNeverUsedThatIsClosed`, `TestTransportCloseEndsRequests`, `TestTransportGoAwayRetriesLaterStreams` |
| `errors.New("cannot retry err...")` | `CannotRetry`, `shouldRetryRequest` | `cause` | `TestShouldRetryRequest` |
| `errors.New("http2: unexpected ALPN protocol %q; want %q")` | `UnexpectedProtocol`, `Transport.dialTLS` | `got`, `want` | `TestPoolDialUnexpectedProtocol` |
| `errClosingConn`, `errConnLost`... (`closeForError`'s errors) | `ClosingConnection` (`code`), `ConnectionLost` | | `TestTransportErrorRoutes` (`TestTransportCloseAfterLostPing` for the second) |
| `errExtendedConnectNotSupported`, `errRequestCanceled`, `errStopReqBodyWrite` | `ExtendedConnectNotSupported`, `RequestCanceled`, `StopReqBodyWrite` | | `TestTransportExtendedConnectNotSupported`, `TestTransportErrorRoutes` |
| `errTimeout`/`timeoutError` of the response header timeout | `Timeout`, `clientStream.writeRequestRest` | | `TestTransportResponseHeaderTimeout` |
| `ErrReqBodyTooLong` | `ReqBodyTooLong`, `clientStream.writeRequestBody` | | `TestTransportReqBodyTooLong` |
| `ConnectionError(code)` | `ConnectionError`, `connError` (`code`) | | `TestTransportConnectionErrorEndsRequests` |
| `ErrRequestHeaderListSize` | `RequestHeaderListSize`, `ClientConn.encodeTrailers` (the headers: `httpcommon`'s tag, passed on) | `size`, `limit` | `TestTransportRequestTrailerHeaderListSize` |
| `GoAwayError` | `GoAway`, `errGoAway`; `IsGoAwayError` | `lastStreamID`, `errCode`, `debugData` | `TestTransportErrorRoutes`, `TestTransportUsesGoAwayDebugError_*` |
| `errClientConnGotGoAway`, `errGoAwayReceived`... of `processGoAway` | `GoAwayReceived` (`errCode`) | | `TestTransportGoAwayReceivedFirstStream` |
| `io.ErrUnexpectedEOF` of the reader's cleanup | `UnexpectedEOF` | | `TestTransportBodyCutOffByClose` |
| `errStopReadLoop` | `StopReadLoop` | | `TestTransportErrorRoutes` (it ends the reader quietly) |
| `errResponseHeaderListSize` | the `cause` of a `StreamError` | | `TestTransportChecksResponseHeaderListSize` |
| `errReplyTooLong`... ("server replied with more than declared Content-Length") | `ReplyTooLong` | | `TestTransportReplyTooLong` |
| `errClosedResponseBody` | `ClosedResponseBody`, the Read of a closed body | | `TestTransportReadClosedBody` |
| `noBody`'s `io.EOF`, `missingBody`'s `io.ErrUnexpectedEOF` | `EOF` of `endedBody.Read` (a body that has none to read), `UnexpectedEOF` (a response with a Content-Length and no data) | | `TestTransportEndedBodyReadsEOF`, `TestTransportContentLengthWithoutBody` |
| `errConcurrentReadOnResBody`, `fs.ErrClosed` of `gzipReader` | `ConcurrentRead`, `Closed` | | `TestTransportErrorRoutes`, `TestTransportGzipBody`, `TestGzipReader_ReadAfterClose` |
| `errors.New("connection closed")`, `"connection is unavailable"` of `NetHTTPClientConn` | `ConnectionClosed`, `ConnectionUnavailable` | | `TestTransportConnectionStates` |
| (new) a thread could not be started | `StartFailed` | | `TestTransportErrorRoutes` |
| (passed on) a stream error, a token's error, a body's error | the tags of `StreamError`, `Cancelled`/`DeadlineExceeded`, the tag of the body | | `TestTransportHostileRSTStream*`, `TestTransportTimeoutServerHangs`, `TestTransportBodyReadError_*` |

The helpers ask by the name of the tag, as in part 2: `IsNoCachedConn`, `IsGoAwayError`, `IsStreamError` (part 1), `IsConnectionError`.

## Memory

- `NewFramer(w, r, a)` allocates the Framer, with its read buffer, its write buffer, the array of the fields and (at the first header block) an arena of 8 KB chunks for their strings, all of `a`; `Free()` gives all of it back, with the debug Framer that a logging Framer makes (`TestFramerFree`: 0 blocks, 0 double frees after frames of all types). The reader, the writer and `ReadMetaHeaders` are the caller's.
- A frame is one of the structs of the Framer; its bytes are views of the read buffer; `PriorityUpdateFrame.Priority` and `Framer.ErrorDetail` too. The fields of a `MetaHeadersFrame` and their strings are copies, in the arena that the next `ReadFrame` empties (`TestFramerMemoryIsReused`: the same blocks and bytes after 10 and after 1000 header blocks). The hpack decoder gives views that are good until its function returns; `readMetaFrame` copies each field that it keeps.
- **Hostile input.** The payload of a frame is read in pieces of 64 KB, so a header that claims 16 MB makes no buffer of 16 MB (`TestFrameSizeLimit`); a frame over `SetMaxReadFrameSize` is refused before its payload. A header block over `MaxHeaderListSize` is not decoded: a fragment of more than twice what the two budgets leave is a connection error before any field is made (100,000 references of a field of the static table: `TestMetaHPACKBombRefused`, under 3 bytes of memory for each byte of the block); a block under that limit is decoded to the limit and truncated (`TestMetaHPACKBombTruncated`: 33 fields of 60 bytes for a limit of 2000, and nothing grows with the block); the count of the values is limited too (`MaxHeaderValueCount`); after an invalid field the next CONTINUATION frame closes the connection (`TestMetaContinuationFlood`).
- `dataBuffer`: the chunks are blocks of `alloc` of the size classes 1, 2, 4, 8 and 16 KB, taken when the data is written and given back when it has been read; `Free` gives back the rest (and the block of the buffer when `newDataBuffer` made it). `TestDataBufferFree` counts the blocks.
- `pipe`: it owns its buffer (`setBuffer(b)` takes it; a break or the end of the reading gives it back at once; a buffer that is set on a closed pipe is freed), the copies of the errors that closed it and its channel `Done`. `Free` gives back all of it and may be called again; no thread may be in a method of the pipe. `CloseWithError(err)` keeps a copy of `err`, which is lent; a `Read` that fails with that error returns another copy, which its caller frees.
- `bufferedWriter`: the 4 KB buffer is a block of `alloc` taken at the first `Write` and given back at `Flush` (as Go puts the `bufio.Writer` back into its pool), so an idle connection holds none; `Free` gives back the buffer, the error and the block.
- `sorter`: the keys array is the sorter's; `encodeHeaders` frees it before it returns. `encodeHeaders` lowers each name into a block of `context.allocator` and frees it in the same iteration.
- `writeFramer`s are blocks of the allocator of the connection; `FrameWriteRequest.release(a)` gives one back, and so do `writeQueue.consume` for the writer that a split replaced, `writeQueuePool.put` (`CloseStream`) for the frames that were discarded, and `WriteScheduler.Free` for those that are still queued. What a writer only points to (the bytes of a DATA frame, a response header, a push URL) is the sender's, who waits for `done`. `TestSchedulersManyStreams` (1000 streams with frames, closed in part, then a `Free` with frames queued) and the tests of Go end with 0 blocks and 0 double frees.
- `ClientResponse` and `ServerRequest` own an arena: `Free()` destroys it. The body is not in it.
- `DataFrame.Data` does not allocate: it is a view of the Framer's memory, good until the next `ReadFrame`.
- `HeadersFrame.HeaderBlockFragment` does not allocate: it is a view of the Framer's memory, good until the next `ReadFrame`.
- `ContinuationFrame.HeaderBlockFragment` does not allocate: it is a view of the Framer's memory, good until the next `ReadFrame`.
- `PushPromiseFrame.HeaderBlockFragment` does not allocate: it is a view of the Framer's memory, good until the next `ReadFrame`.
- `GoAwayFrame.DebugData` does not allocate: it is a view of the Framer's memory, good until the next `ReadFrame`.
- `UnknownFrame.Payload` does not allocate: it is a view of the Framer's memory, good until the next `ReadFrame`.
- `MetaHeadersFrame.PseudoValue` does not allocate: it is a view of the Framer's memory, good until the next `ReadFrame`.
- `MetaHeadersFrame.PseudoFields` does not allocate: it is a view of the Framer's memory, good until the next `ReadFrame`.
- `MetaHeadersFrame.RegularFields` does not allocate: it is a view of the Framer's memory, good until the next `ReadFrame`.
- `SettingsFrame.Setting` and `Value`, `Framer.Write...` (they write into the write buffer, which grows when a frame needs it), `validWireHeaderFieldName`, `isASCIIPrint`, `asciiEqualFold`, `httpCodeString` and the `inflow`/`outflow` methods take no memory of their own.

### Server (part 2)

- **`serveConn`** takes `context.allocator` for everything that outlives a call and `context.temp` (an arena of the connection) for what a call needs; `serverConn.free()` is the end of `serveConn` whichever way the serve loop ended (a `defer`), in this order: the hook of the tests, `stopped`, the timers, the streams that are open (closed with `ClientDisconnected`), the connection (`Close`, which wakes the reader and the writer), the queue (`close`), the writer thread (job channel closed and joined), the reader thread (joined), `drain` of the messages that are left (each message gives back what it owns), the handlers (joined), the streams, the scheduler, the framer, the encoder, the buffers. `TestOwnManyConnections` (60 connections, closed in three ways), the tests of Go and the runner's check of leaks end with 0 blocks.
- **A stream** has an arena of 4 KB chunks (`stream.arena`): the request, its strings and its header, the URL, the answer's header and its snapshot, the cloned trailers and what the handler makes with `context.allocator`... are in it; `stream.arena.Destroy()` is the only free. The pieces that the serve loop and the writer thread use after the handler (the writer blocks of frames, the done channels) are `sc.alloc` blocks. A stream is given back by `maybeFreeStream` when it is closed, the handler has returned (`handlerFinished`) and no frame of it is being written (`writingStream`, and `pinned` for `wroteFrame`, which `closeStream` calls while it still holds the stream: a use after free that the sanitizer found).
- **A handler writes** with `rws.bw`, a 4 KB `bufio.Writer` over `chunkWriter`; the bytes go to the scheduler as a `writeData` that points to the handler's buffer; the handler waits for `done`, so the buffer is the handler's again when `Write` returns (`TestServerWriteDoesNotRetainBufferAfterReturn` and `...AfterServerClose` write into it at once after `Write` returns, under the thread sanitizer). A handler that is released while a write of its stream waits for the network abandons the channel (`stream.abandon`), and the stream frees it.
- **Hostile peers** (tests in `server_own_test.vare` and Go's): at most `maxQueuedControlFrames` (10000) control frames wait for the writer, then the connection is closed (`TestServer_MaxQueuedControlFrames`; a SETTINGS flood makes no queue: the answer is one flag, as in Go, `TestOwnSettingsFlood`); more than `4 * MaxConcurrentStreams` streams that wait for a handler and were reset make a GOAWAY ENHANCE_YOUR_CALM (`TestOwnTooManyEarlyResets`, `TestServerMaxHandlerGoroutines`); a header list over `MaxHeaderBytes` is not kept (431), a CONTINUATION flood closes the connection (`TestServerContinuationFlood`, `TestOwnContinuationFloodWithoutLimitSet`), an HPACK bomb of a 3000-byte field referred to 3000 times is answered with 431 (`TestOwnHPACKBomb`); a connection window or a stream window pushed over 2^31-1 is a GOAWAY or a RST_STREAM FLOW_CONTROL_ERROR (`TestOwnWindowUpdateOverflowOnWire`); frames larger than `MaxReadFrameSize` close the connection; a client that never reads is cut by `WriteByteTimeout` (`TestOwnClientNeverReads`); the canonical header cache is limited to 2 KB (`TestCanonicalHeaderCacheGrowth`); truncated input at every cut of a frame (`TestOwnTruncatedInput`); unknown frames are ignored (`TestOwnUnknownFrames`); a bad preface and no preface close the connection (`TestOwnInvalidPrefaceOnWire`, `TestOwnPrefaceTimeoutOnWire`); GOAWAY of the client in the middle of a stream (`TestOwnGoAwayMidStream`).
- The `FrameWriteRequest` writers (`writeData`, `writeResHeaders`, `writePushPromise`, ...) are blocks of `sc.alloc` that `release(sc.alloc)` gives back after the write or when the scheduler discards them; `replyToWriter(err)` sends a clone of the error and panics if the channel of the request has no room (a channel with no room would block the serve loop).

### Client (part 3)

- **`NewTransport(t1, a)`** allocates the transport and its pool (`a`, safe for several threads); `Free()` closes every connection, joins their threads and gives back all. No request may run, and every `Body` must have been closed. `Transport.Dialer` is not owned.
- **A `ClientConn`** (made by `NewClientConn`, `AddConn` or the pool's dial) owns its `net.Conn` (closed and freed by `destroy`), the Framer, the HPACK encoder and decoder, the `bufio` reader, the `bufferedWriter`, `hbuf`, the maps `streams` and `pings`, `readerErr`, `goAwayDebug`, the `tlsState` and the internal state hook (a clone), its timers and its threads. **`NewClientConn(c, hook)` and `AddConn(scheme, authority, c)` take `c`**: when `NewClientConn` fails, `c` is closed and still the caller's to free; `AddConn` closes and frees `c` when it fails or when the pool does not need the connection (it has one that can take requests).
- **`ClientConn.RoundTrip(req)`** reads `req` until the thread of the request has finished with it (its Body, its Header, its Trailer): that is when `Body.Close()` of the response has returned, or the response has ended, when it has no body that holds the stream, or `RoundTrip` has failed. The caller frees the request after that. The thread says when it is in something of the request (`enterRequest`, `leaveRequest`: a Read of the body, the encoding of the trailers, a hook of `Trace`), and `cancelRequest` lets nobody in any more and waits until everybody is out. **A Read of the body has to end when the body is closed**, as that of a pipe or of a connection does: otherwise the close of the response waits for it (Go leaves the reader behind, and its memory to the collector). `RoundTrip` allocates the response in an arena (`res.Allocator()`), which `ClientResponse.Free()` frees: the header map, the strings, the trailer (`ResTrailer`), the body (`transportResponseBody`, `endedBody`, `gzipReader`).
- **A `clientStream`** is a block of `cc.alloc` with its pipe (`bufPipe`, `dataBuffer` chunks that `Free` returns), its abort error, its read error and its trailer; it is given back by the last `unhold`. `cc.liveStreams` counts the blocks that are not given back: `reapable` waits for zero.
- **Errors are single-holder:** the error that a stream keeps (`abortErr`, `readErr`) is a clone; each reader of it gets its own clone, which the caller of `Read` or `RoundTrip` owns.
- **`Ping(tok)`** counts a `pingCall` (refcounted by the caller and by the thread that writes the PING); a PING that is never answered ends at `destroy`.
- **A dial** (`getStartDialLocked`) is a `dialCall` with a thread, refcounted by the requests that wait for it; the connection that it makes belongs to the transport.
- **The test harness** (`transport_harness_test.vare`) owns the request bodies that a test makes (`tc.newRequestBody()`, `tc.stringBody(s)`) and frees them in `testClient.Close()` after the transport: the request body is closed by a thread of the connection, so a test must not free it before the connection is closed. Every test of this part runs under the tracking allocator.
- **Hostile servers.** A DATA frame that exceeds the stream or connection window causes `FLOW_CONTROL_ERROR` (`TestTransportHostileDataOverWindow` fills the stream window, waits for a PING acknowledgement and sends one more byte); a header block over `MaxHeaderListSize` (the default is 10 MB: `TestTransportChecksResponseHeaderListSize`) is read through the decoder without building the list, and the stream is reset; the HPACK and CONTINUATION limits are those of the Framer (part 1). A response body is a `dataBuffer` that is as big as the window of the stream at most (`MaxReceiveBufferPerStream`, 4 MB by default).

## SIMD

Go has no assembly for this package. The loops over bytes, with what was done (`simd.vare`, tested against Go's loops with `simdtest` in `simd_test.vare`; the vector loops run from 32 bytes, 16 bytes at a time, the last 16 bytes read again for the end; below 32 bytes the loop of Go runs):

| Function | With vectors |
|---|---|
| `isASCIIPrint` (and so `asciiToLower`, whose other work is `strings.ToLower`) | `printPrefix16`: a comparison with the space and the tilde |
| `validWireHeaderFieldName` | `validWire16`: the ranges of the characters of a token that are not capital letters (8 ranges of byte values, 12 comparisons for each 16 bytes) |
| `asciiEqualFold` | `equalFold16`: the capital letters of both vectors are made small by a mask, then compared |
| the zero check of the padding of `startWriteDataPadded` (`allZero`) | `allZero16`, from 16 bytes: a padding is 255 bytes at most |
| the copy of data (`append` of `DATA`, the payload read) | none: `copy` and `append` are the runtime's `memmove` |
| `HasDuplicates`, `readByte`, `readUint32`, the checks of `checkFrameOrder` | none: a few numbers, or a loop over fewer than 10 settings |
| the loops of `dataBuffer.Read` and `Write` | none: `copy` |
| `inflow`/`outflow`, the writers, the schedulers | none: counters and linked lists |

Measured with `-bench` (`-benchtime 100ms`, the load of the machine was 8 to 9, so read the ratios, not the times): MB/s of the version with vectors and of Go's loop. Every version is **kept**: it is faster from 64 bytes on, and for 8 bytes both run the same loop (the difference is noise, and the call of `httpguts.IsTokenRune` that the port's `validWireHeaderFieldName` keeps and the local copy in the benchmark does not).

| Function | bytes | native: vectors / Go | gcc `-release`: vectors / Go |
|---|---|---|---|
| `isASCIIPrint` | 8 | 109 / 114 | 353 / 583 |
| | 64 | 709 / 129 | 1764 / 1082 |
| | 1024 | 1350 / 161 | 7167 / 1403 |
| | 65536 | 1629 / 164 | 8645 / 1421 |
| `validWireHeaderFieldName` | 8 | 55 / 27 | 472 / 147 |
| | 64 | 275 / 30 | 1072 / 172 |
| | 1024 | 380 / 24 | 1376 / 183 |
| | 65536 | 378 / 30 | 1299 / 176 |
| `asciiEqualFold` | 8 | 40 / 38 | 279 / 330 |
| | 64 | 414 / 45 | 1925 / 375 |
| | 1024 | 720 / 44 | 2644 / 430 |
| | 65536 | 772 / 44 | 2902 / 452 |
| `allZero` (the padding) | 8 | 165 / 186 | 534 / 663 |
| | 64 | 987 / 344 | 3590 / 963 |
| | 1024 | 2033 / 390 | 8388 / 1237 |
| | 65536 | 2511 / 386 | 9282 / 1222 |

The benchmarks are `BenchmarkIsASCIIPrint`/`...Generic`, `BenchmarkValidWireHeaderFieldName`/`...Generic`, `BenchmarkASCIIEqualFold`/`...Generic` and `BenchmarkAllZero`/`...Generic`, sizes 8, 64, 1024 and 65536.

### Server (part 2)

The candidates of the server were looked at one by one; none needs vector code of its own, and none was written:

| Function | What was found |
|---|---|
| cookie joining (`httpcommon.NewServerRequest`, which `newWriterAndRequestNoBody` calls) | the join is `strings.Join` (`memmove`) of a few values; the check of the header bytes is in `httpcommon` (`simd.vare` there, step 41.5) |
| header value validation (`httpguts.ValidHeaderFieldValue`, called by `encodeHeaders` and the framer for every value) | has vectors from 64 bytes (step 25.10); the numbers are in `docs/SIMD.md` (gcc `-release`: 64 bytes 4.2 times Go's loop, 1024 bytes 7.4 times, 65536 bytes 8.0 times; native: 1.0 to 6 times; 8 bytes 0.8) |
| `writeChunk`, `responseWriter.write` and the copy in `writeDataFromHandler` | a `copy` or an `append` (`memmove`) of the bytes of the handler into the 4 KB buffer, and from it into the frame: the runtime's `memmove` is the vector copy; no loop over bytes. The sniffing (`DetectContentType`) is `net/http/internal` (`textSig` at 256 bytes in `docs/SIMD.md`) |
| `foreachHeaderElement`, `describeBadHeaders`, `checkValidHTTP2RequestHeaders`, `canonicalHeader` | loops over a handful of elements or over a header name of a few bytes (`canonicalHeader` is `CanonicalMIMEHeaderKey`, and caches) |
| `requestBody`, `pipe`, `dataBuffer` | `copy` |

The loops over the bytes of the frames and of the names are those of part 1 (`simd.vare`). No benchmark of the server was written: its work is calls of the functions above (whose numbers are those of their packages) and the hand-over between threads, which vector code does not change.

### Client (part 3)

The candidates of the client were looked at one by one; none needs vector code of its own, and none was written:

| Function | What was found |
|---|---|
| the encoding of the request headers (`encodeRequestHeaders`, `httpcommon.EncodeHeaders`, `ClientConn.writeHeader`, `encodeTrailers`) | loops over a handful of fields; the byte loops that they call are those of part 1 and of `internal/httpguts` (`ValidHeaderFieldValue`, `ValidHeaderFieldName`, which have vectors from 64 bytes) |
| `transportResponseBody.Read`, `dataBuffer` copy, `bufferedWriter.Write`, the scratch buffer of `writeRequestBody` | `copy` (`memmove`) |
| `handleResponse` (`Content-Length`, `connHeaders`, `strconv.ParseUint` of the length), `isConnectionCloseRequest`, `HeaderValuesContainsToken` | loops over a few short values |
| `gzipReader` | `compress/gzip` (its own port: its checksum loops are in that package) |
| `authorityAddr`, `canonicalAuthority`, `idna.ToASCII` | one short host name |
| the PING data (`[8]byte`), flow-control counters | eight bytes |

No benchmark of the client was written: its work is the hand-over between threads and the calls of the functions above, whose numbers are those of their packages.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `ascii_test.go` | 2 | 2 (`TestASCIIEqualFold`, `TestIsASCIIPrint`; the strings with the Kelvin sign are written as `K`) | |
| `ciphers_test.go` | 2 | 2 | |
| `config_test.go` | 4 | 0 | all four use `synctest` and a server or transport tester; see "Left out" |
| `databuffer_test.go` | 3 | 3 (the chunks are compared one by one, since `reflect.DeepEqual` of the lists is the same) | |
| `errors_test.go` | 1 | 1 | |
| `flow_test.go` | 7 | 7 | |
| `frame_test.go` | 33 | 33 (the frames are compared with `reflect.DeepEqual`, as Go does; `TestMetaFrameHeader` compares the fields by hand, and the errors by their tags and routes; `TestTypeFrameParser` asks of `parseFrame` what Go asks of the table; `TestSetReuseFrames`, `TestSetReuseFramesMoreThanOnce` and `TestNoSetReuseFrames` ask that the Framer's frame is always the same) | |
| `http2_test.go` | 3 | 2 (`TestSettingString`, `TestSorterPoolAllocs`) | `TestNoUnicodeStrings` |
| `pipe_test.go` | 7 | 7 (`io.EOF` is `CloseEOF`, the errors `a` and `b` are the tags of the function `fake`) | |
| `writesched_test.go` | 4 | 4 | |
| `writesched_roundrobin_test.go` | 1 | 1 | |
| `writesched_priority_rfc9218_test.go` | 5 | 5 | |
| `writesched_benchmarks_test.go` | 7 benchmarks | 7 (`for range b.N`, there is no `b.Loop`) | |
| `server_test.go` | 146 | 144 (`TestServerResetStreamUnreadBody` is four tests, one for each of its subtests: 147 functions in the files named below) | `TestServer_Advertises_Common_Cipher`, `TestServerRFC9218PrioritySmallPayload`: see "Left out" |
| `server_push_test.go` | 13 | 13 | |
| `server_internal_test.go` | 2 | 2 | |
| `transport_test.go` | 160 (the 36 of `TestTransportResPattern_c*h*d*t*` among them) | 112 (the ResPattern ones are one test with 36 subtests, `TestTransportResPattern`; `TestTransportCloseRequestBody` and `TestTransportCloseResponseBodyWhileRequestBodyHangs` are `TestTransportCloseRequestBody_200`/`_401`) | 48: see below |
| `transport_internal_test.go` | 6 | 6 (`TestActualContentLength`, `TestGzipReader_DoubleReadCrash`, `TestGzipReader_ReadAfterClose`, `TestAuthorityAddr`, `TestTransportUsesGetBodyWhenPresent`, `TestClientConnTooIdle`) | |
| `clientconn_test.go` | 1 | 1 (`TestTestClientConn`) | the infrastructure is `transport_harness_test.vare` (below) |
| `connframes_test.go`, `netconn_test.go`, `synctest_test.go`, `export_test.go`, `gotrack_test.go` | infrastructure | 0 | `synctest`, goroutine ids and the exports of the unexported names that the tests of the package `http2_test` use: the tests here are in the package itself |

Of Go's 71 tests of the files of part 1, 67 are ported; of the 161 tests of the files of part 2, 159; of the 167 of part 3 (`transport_test.go`, `transport_internal_test.go`, `clientconn_test.go`), 119. The tests of this port, all under the tracking allocator where they own memory, and each tag with a route test (`varemara test` asks for all of them):

- `varemara_test.vare`: `TestParseErrors` (26 frames that each parser refuses, with the route, the code, the reason, the stream and the token of `countError`), `TestParseShortFields`, `TestTruncatedFramesFailAtEveryByte` (11 frames cut at every byte), `TestFrameSizeLimit`, `TestZeroLengthFrames`, `TestPaddingCases`, `TestWriteErrors` (every check of the arguments of a `Write`, and `AllowIllegalWrites`), `TestEndWriteErrors`, `TestWriteDebugLog`, `TestSummarizeFrame`.
- `varemara_hostile_test.vare`: the HPACK bombs (`TestMetaHPACKBombRefused`, `TestMetaHPACKBombTruncated`), `TestMetaValueCountLimit`, `TestMetaContinuationFlood`, `TestMetaCompressionErrors`, `TestMetaIllegalReads`, `TestFramerMemoryIsReused`, `TestFramerFree`.
- `varemara_misc_test.vare`: names and strings (`TestErrCodeNames`, `TestStringsAreNewMemory`, `TestSettingValid`, `TestErrorHelpers`, `TestHeaderProblemDescribe`, `TestValidWireHeaderFieldName`, `TestHTTPCodeString`, `TestBodyAllowedAndUint31`, `TestClientPreface`, `TestStreamStateNames`), `TestCloseWaiter`, `TestSorterKeys`, `TestBufferedWriter` and `TestWriteWithByteTimeout` (over `net.Pipe`), the configuration (`TestConfigDefaults`, `TestConfigFromServerAndTransport`), flow control (`TestConnOutflow`, `TestOutflowFlowErrorBlocksSending`, `TestInflowLimits`), the pipe with threads (`TestPipeReadWaitsForWrite`, `TestPipeCloseWakesReader`, `TestPipeOwnsItsBuffer`, `TestPipeReadFn`), and the writers (`TestWriters`, `TestWriteResHeaders`, `TestWritePushPromiseWriter`: every writer against a Framer, the splitting of a block of more than 16 KB into CONTINUATION frames, the keys of the trailers, the headers that are skipped).
- `writesched_test.vare`: Go's tests, `TestSchedulersManyStreams`, `TestSchedulerCloseStreamReleasesFrames`, `TestReplyToWriter`, `TestFrameWriteRequestString`.
- `databuffer_test.vare`: `TestDataBufferReadEmpty`, `TestDataBufferFree`, `TestDataBufferFreeUnread`, `TestDataBufferChunkSizes`; `ascii_test.vare`: `TestASCIIToLower`.
- **Server (part 2).** `server_harness_test.vare` is the test harness: the server on one end of a `net.Pipe`, the client's `Framer` on the other (with an asynchronous writer, since a pipe has no buffer), `serverTester` with Go's methods (`greet`, `wantHeaders`, `wantData`, `wantRSTStream`, `wantGoAway`, `wantSettingsAck`, `wantIdle`, `nextHandlerCall`, `streamState`, `wantConnFlowControlConsumed`, ...), and `onServe`, which runs a function on the serve loop. Ported tests: `server_test.vare` (62), `server_response_test.vare` (15), `server_conn_test.vare` (20), `server_flow_test.vare` (19), `server_more_test.vare` (31), `server_push_test.vare` (13), `server_internal_test.vare` (2). The tests of Go that use a fake clock use the real clock with short timeouts, those that use a transport the frames of a client (`TestExpect100ContinueAfterHandlerWrites`, `TestUnreadFlowControlReturned_Server`, `TestIssue20704Race`, `TestServerWritesUndeclaredTrailers`, `TestServerWriteDoesNotRetainBuffer*`), those that read `http.Request` fields the fields of `ServerRequest`.
- **Own tests of the server** (`server_own_test.vare`, 28, and `TestServer_TLSGoodCipher`): `TestOwnErrorValues` (the route of every error that is a value, and the `Is` helpers), `TestOwnReadPrefaceBad`, `...Timeout`, `...Good`, `TestOwnInvalidPrefaceOnWire`, `TestOwnPrefaceTimeoutOnWire`, `TestOwnShutdownBeforeTheConnectionIsKnown`, `TestOwnProcessErrorRoutes` (22 frames that the serve loop is given with the route of the error of each `process...` function), `TestOwnRoutesOfBlankConn`, `TestOwnWindowUpdateOverflowOnWire`, `TestOwnWindowUpdateZeroOnWire`, `TestOwnBodyReadRoutes`, `TestOwnBodyReadClientDisconnected`, `TestOwnWriteRoutes`, `TestOwnWriteAfterReset`, `TestOwnAbort`, `TestOwnReadDeadline`, `TestOwnReadDeadlinePastAndFuture`, `TestOwnWriteDeadline`, `TestOwnGoAwayMidStream`, `TestOwnSettingsFlood`, `TestOwnUnknownFrames`, `TestOwnHPACKBomb`, `TestOwnContinuationFloodWithoutLimitSet`, `TestOwnTruncatedInput`, `TestOwnTooManyEarlyResets`, `TestOwnClientNeverReads`, `TestOwnManyConnections`.
- `simd_test.vare`: `TestIsASCIIPrintSIMD`, `TestValidWireHeaderFieldNameSIMD` (every byte value at every place of a name), `TestASCIIEqualFoldSIMD`, `TestAllZeroSIMD`, and the eight benchmarks.

**Client (part 3).** `transport_harness_test.vare` and `transport_fakenet_test.vare` are the harness: `testClient` is Go's `testClientConn` (a `ClientConn` over a **fake network** of two buffered ends that a test reads and writes frames of: `greet`, `wantHeaders`, `wantData`, `wantRSTStream`, `wantGoAway`, `wantSettings`, `wantWindowUpdate`, `wantClosed`, `wantIdle`, `writeResponse`, `writeData`, `writeGoAway`, ..., and `testRoundTrip`, `testRequestBody`, `stringBody`), `newTestClientPool` (the same with the connection in the pool of the Transport, and the requests through `Transport.RoundTripOpt`, which retries), and `clientServer` (`transport_e2e_test.vare`: the real server of part 2 behind the client, over the same network, for the tests of whole requests). **No `synctest`:** Go's `synctest.Wait()` is `wantIdle()` (the client answers a PING after everything that it wrote before), and a wait for a timeout (idle, ping, response header) is real time of 20 to 300 ms, never asserted as a duration. The tests that follow Go's by name are in `transport_test.vare` and `transport_more_test.vare`.

Not ported of `transport_test.go` (48), by the reason: **they need net/http** (`http.Client`, `http.Transport`, `newTestServer`, `newTransport`): `TestTransportExternal`, `TestIdleConnTimeout`, `TestTransportH2c`, `TestTransport`, `TestTransportFailureErrorForHTTP1Response`, `TestTransportReusesConns`, `TestTransportGetGotConnHooks_HTTP2Transport`, `TestTransportGetGotConnHooks_Client`, `TestTransportAbortClosesPipes`, `TestTransportPath`, `TestTransportBody`, `TestTransportFullDuplex`, `TestTransportConnectRequest`, `TestTransportDoubleCloseOnWriteError`, `TestTransportDisableKeepAlives`, `TestTransportDisableKeepAlives_Concurrency`, `TestTransportBodyReadErrorType`, `TestRoundTripDoesntConsumeRequestBodyEarly`, `TestTransportCancelDataResponseRace`, `TestTransportNoRaceOnRequestObjectAfterRequestComplete`, `TestTransportPingWriteBlocks`, `TestTransportRequestsLowServerLimit`, `TestTransportResponseAndResetWithoutConsumingBodyRace`, `TestTransportRoundtripCloseOnWriteError`, `TestTransportBodyRewindRace`, `TestTransportFrameBufferReuse`, `TestTransportSlowWrites`, `TestTransportSlowClose`, `TestTransportDialTLSContext`, `TestDialRaceResumesDial`, `TestIssue66763Race`, `TestIssue67671`, `TestTransportTLSNextProtoConnImmediateFailureUnused`; **they need a second connection that net/http's `Transport` dials** (`newTestTransport` and `tt.getConn()`): `TestTransportRetryAfterGOAWAYNoRetry`, `...Retry`, `...SecondRequest`, `TestTransportConnBecomesUnresponsive`, `TestTransportBlockingRequestWrite`, `TestTransportGoAwayWithNoConns`, `TestTransportUnusedConnOK`, `TestTransportUnusedConnImmediateFailureUsed`, `TestTransportUnusedConnIdleTimoutBeforeUse` (the cases that this package can decide, a GOAWAY and a refused stream, are `TestTransportRetryAfterGoAwayNoConnection`, `TestTransportRetryAfterRefusedStream`, `TestTransportRetryHasLimit`, `TestTransportNoRetryOnStreamProtocolError`, `TestTransportNoRetryAfterGoAwayError`; the rest is part 4's); `TestTransportBodyDoubleEndStream` (its body returns a byte and `io.EOF` in one call: a `Read` here returns bytes or an error), `TestTransportRequestPathPseudo` (the path pseudo-header is `httpcommon`'s, which has the test), `TestTransportNewClientConnCloseOnWriteError` (skipped in Go), the three `TestExtendedConnect*` (skipped in Go: net/http does not support `:protocol`; the case "the server does not support it" is `TestTransportExtendedConnectNotSupported`).

The 112 ported tests (78 functions) run with the real clock and over the fake network; the ones whose waits were Go's virtual time (the ping tests, `TestTransportCloseAfterLostPing`, the response header timeout, `TestTransportWriteByteTimeout`) use timeouts of 20 to 300 ms.

Own tests of the client (49: `transport_routes_test.vare` 41, `transport_e2e_test.vare` 4, and in `transport_more_test.vare` `TestTransportRetryAfterGoAwayNoConnection`, `TestTransportNoRetryAfterGoAwayError`, `TestTransportResponseKeepsConnection`, `transport_test.vare` `TestShouldRetryRequest`): `TestTransportErrorRoutes` (every tag that is made inside the connection), `TestTransportErrorIdentity`, the routes of the others (`TestTransportUnsupportedScheme`, `...NoCachedConn`, `...ReqBodyTooLong`, `...ResponseHeaderTimeout`, `...RequestTrailerHeaderListSize`, `...ReplyTooLong`, `...BodyCutOffByClose`, `...ReadClosedBody`, `...EndedBodyReadsEOF`, `...GoAwayReceivedFirstStream`, `...GoAwayRetriesLaterStreams`, `...ExtendedConnectNotSupported`, `...ConnectionErrorEndsRequests`, `...CloseEndsRequests`, `...ConnectionStates`, ...), the pool with a dialer (`TestPoolDialAndReuse`, `TestPoolDialUnexpectedProtocol`, `TestPoolAddConn`, `TestPoolConnectionCloseRequestDials`, `TestPoolRetriesTheDialOfAnother`), who holds a new connection (`TestNewConnectionIsPinned`), gzip (`TestTransportGzipBody`, `TestTransportGzipBodyCorrupt`), and **the hostile server** (`TestTransportHostile*`: DATA over the window, DATA on a stream that was never opened and on one that is over, a response on an idle connection, a Content-Length that is not kept, RST_STREAM before the response and in the middle of the body, `MAX_CONCURRENT_STREAMS` 0 (the request waits and goes on when the server allows), a server that never answers (the token), a header value over the limit of the decoder, a flood of PINGs (one ACK each), an unasked SETTINGS ACK, a PUSH_PROMISE, a first frame that is not SETTINGS). The end-to-end tests (`TestTransportBasic`, `TestTransportBodies` (bodies of 0 to 1 MiB), `TestTransportResponseBigBody` (3 MiB), `TestTransportTrailers`) run the client against the server of part 2.

**Run on** (all of the package, the 314 tests of the server too, and the client tests): `varemara test std/net/http/internal/http2` with the native backend, `-cc gcc -release`, `-sanitize`, `-cc clang -sanitize-threads` and `-no-simd`: all five green, with no leak and every tag marked (`varemara test` fails on both). Each client test was also run several times in a row and three runs at the same time under load, without a failure. The test functions of the client: 131 (85 are Go's, 46 are own).

## Design notes

- **Frames from the Framer.** One struct of each type lives in the Framer; `ReadFrame` fills the one of the type and returns its address in the `Frame` interface. That makes `SetReuseFrames` the only mode, and a frame that is kept past the next `ReadFrame` a use after its change. The server reads in a thread that waits for the serving thread to finish with a frame (Go's `gate`), so this holds; the transport reads and processes in one thread.
- **Why `release` on the writers.** A write request goes from the thread of a handler through the scheduler to the thread of the connection. The block of its writer must be given back by whoever ends its life: `Pop`'s caller (after writing), `CloseStream` (for the frames of a closed stream) or `Free`. Parts 2 and 3 allocate every writer with `new(T, sc.alloc)` and call `wr.release(sc.alloc)` after the write.
- **Errors of the pipe.** Go's `pipe.err` can be `io.EOF`, `errClosedBody`, `errClientDisconnected`, or a `fmt.Errorf`. Here the end is `CloseEOF()`; any other cause is an error that the caller has made (by calling a function that fails with a tag of its own: there is no other way to make one) and lends to `CloseWithError`.
- **`stream`, `serverConn` and `responseWriter`** in `server.vare` have only the fields that this part's code and tests need (`stream`: `sc`, `id`, `flow`, `inflow`, `state`; `serverConn`: `alloc`, `maxFrameSize`, and `allocator()`); `transport.vare` has the two constants that `config.vare` reads. Parts 2 and 3 complete them in Go's order.
- **`api.vare`** has no `clientStream` field in `ClientRequest` (Go includes it to save an allocation); the stream is a block of its own in part 3 (`ClientConn.newClientStream`): the holders of a stream outlive the request.
- The package does not import `net/http`: `ServerConfig`, `TransportConfig`, `Handler`, `ResponseWriter` (= `responseWriter`), `ClientRequest`, `ClientResponse`, `ServerRequest`, `PushOptions` and `ConnState` are what net/http uses (part 4).
- **Server (part 2): the threads.** `serveConn` is the serve loop, on the thread of the caller. `readFrames` is a thread that reads a frame, pushes it to the queue and waits for `readGate`, which the serve loop sends when it is done with the frame (a frame is a view of the Framer). `writeFrameAsync` is a thread that takes `writeJob`s from a channel (one at a time: the serve loop starts a write only when none is running) and pushes `msgWroteFrame`. A handler runs on a thread of its own, started by `startHandler` up to `MaxConcurrentStreams` at a time (the others wait in `unstartedHandlers`); it talks to the serve loop only by `serveQueue` messages, and waits for the answer on a `sync.Chan` of capacity 1. **All of the state of `serverConn` and of the streams belongs to the serve loop**; the handler's thread touches only its own request, writer and arena, and what the serve loop sent it.
- **`serveQueue`** is one FIFO of `serveMsg`s, with a mutex and a condition; `push` never blocks and fails when the queue is closed (the sender then keeps what it owns). It replaces Go's channels and the `select` of `serverConn.serve`; the order of the messages is the order of the pushes of a thread, so a handler's `SetReadDeadline` message is processed before the message that says that the handler is done (a closure that works on the stream is run before the stream can be freed).
- **Closures that outlive their frame** (the timers, the functions sent to the serve loop, the test hooks) are cloned by the call that keeps them (`time.AfterFunc`, `sendServeFunc`), and a closure that is made inside another closure that is itself run as a clone cannot be cloned again: `stream.newReadTimer` and `newWriteTimer` make the timer functions in a frame of their own. The test hooks of a connection are an interface (`serverHooks`) and not closures, for the same reason.
- **The write path.** Go's `startFrameWrite`/`wroteFrame`/`scheduleFrameWrite` are as in Go; the frames that fit in the 4 KB buffer are written on the serve loop, the others on the writer thread; a DATA frame is encoded on the serve loop (`startWriteDataPadded`) and written by the thread (`endWrite`), as Go does for issue 58446. The buffer is flushed when no frame is ready (`flushFrameWriter`).
- **Teardown** cannot wait for a handler that waits for the network: `serverConn.free()` closes the connection first, then the queue and the streams, so every wait of a handler ends (the `cw` of its stream is closed, `doneServing` is closed) and the threads are joined.
- **The tester** (`server_harness_test.vare`) must not touch `sc` once the serving is over: the hook `beforeFree` closes a channel under a lock that `onServe` holds while it sends its function, and `onServe` gives -1 after that.
- **Flaky or timing:** no test of this part is known to fail; those with the real clock (`TestServerIdleTimeout*`, `TestServerPing*`, `TestServerWriteByteTimeout`, `TestOwnClientNeverReads`, `TestOwnReadDeadlinePastAndFuture`, `TestOwnWriteDeadline`) wait for timeouts of 30 to 400 ms and read with a deadline of 20 s; the three tests of the priority scheduler (`TestServerRFC9218Priority*`) sleep 200 ms for the handlers to queue their writes, and depend on the handler threads being scheduled within that time (a heavily loaded machine may fail them; they passed in every run). `TestServer_MaxQueuedControlFrames` waits up to 300 s for the server to hang up, where Go's asks a virtual clock: the limit is only against a server that hangs, since the pings took 33 s on a loaded machine. **One run of the whole package with `-cc gcc` ran into the time limit of 25 minutes** (a load of 25 on the machine; the process was idle, not busy; which test was not found, since that run had no `-v`); the 12 runs of gcc, the 12 of native, those of clang, `-no-simd`, `-sanitize` and `-sanitize-threads` that followed passed, each in one to three minutes. The cause is not known: if it comes back, run the package with `-v`, and look at the last `=== RUN`.

- **Client (part 3): the threads.** A `ClientConn` has the reader (`readLoop`, started by `newClientConn`, joined by `destroy`), the threads of its requests (`startRequest`: one from the end of the headers to the end of the request), and the short ones of `bgSet` (`startCloseReqBody`, `startGoAwayWriter`, `startPingWriter`, the dials of the pool): a thread that is done marks its record, the next `bgAdd` joins the finished ones, `destroy` joins all. **No thread of a connection frees the connection**: the reader and the timers only mark (`readerExited`); `reap` and `Free` run on a user's thread, so a thread never joins itself. The reader, and the threads that write a PING or a GOAWAY, record on no tree (`context.fate` is nil in them): they may outlive the call that started them, and a program frees the tree of a request when the request is done (step 64.4, `TestConnectionOutlivesTheTree` of `net/http`).
- **Locks.** `reqHeaderBusy` (Go's `reqHeaderMu`, a one-element channel) is a flag of `mu`; the order of Go's is kept: `wmu` before `mu`, and `reqHeaderBusy` before `wmu`. A thread that waits for the connection holds neither (`waitLocked`).
- **The stream's lifetime** is the one of its holders, not of the connection (`holds`): the caller of `RoundTrip`, the thread of the request, the reader (`streamByID` pins it while it works on a frame, so `forgetStreamID` of another thread cannot free it), a thread that closes the request body, and an open response body. A response whose request body is still being written hands the caller's hold to its `endedBody`; a bodiless response that has a Content-Length hands it to `endedBody{missing}` too (found by the tests: it leaked).
- **Waits with a token.** `cc.gen` is a futex word: every change that a waiter looks at (a flag, the flow control, the settings, the end of a stream) calls `broadcast()`. The token cannot wake it, so the wait ends at the next poll. A test that cancels a token sees the effect within 25 ms; `cancelPollInterval` is a variable.
- **Teardown order of `ClientConn.destroy`:** close the `net.Conn` (every wait ends), join the reader (its cleanup can still start the unused-connection timer), free the timers (`Free` waits for a function that runs), join the other threads, free the framer, the coders, the buffers, the streams, the pings, the connection and the connection itself.
- **Whether to dial again for a request that waited for the dial of another.** Go's `shouldRetryDial` asks the context of the request that made the call. That request may be over here and its token freed, so the thread that dials notes whether the token was done before it says that the dial is (`dialCall.over`).
- **The body of a request that is aborted under `cc.mu`** is closed by a thread of its own, as in Go. When there is no thread to be had, `closeReqBodyLocked` puts the stream on a list, and `unlockAndCloseBodies`, with which every caller lets go of the lock, closes the bodies then: the lock is never let go of while the caller goes through the streams (`TestNoThreadForTheBodies`).
- **`reap` and the pool.** The pool holds connections by key; `MarkDead` and the reader's cleanup take a connection out; a connection that is in the pool or has a reservation or a `NetHTTPClientConn` that is not freed is not `reapable`.
- **Tests that start threads** (the whole package does): `std/net/http/internal/http2` needs the `threadPackages` entry and the file `tsan` (part 2's question 11); the entry of `threadPackages` (`internal/e2e/vtest_test.go`) is there. The tests wait with `waitCondition` or the frames, and read with deadlines of 20 s, never with a fixed sleep for an event (the sleeps are the ones that *are* the test: a timeout that must pass, `TestTransportPingWhenReadingPingDisabled`).
- **Flaky or timing (client):** none is known; those with a real timeout are `TestTransportResponseHeaderTimeout*` (50 and 100 ms), `TestTransportCloseAfterLostPing` (50 ms), `TestTransportPingWhenReadingMultiplePings` (100 ms), `TestTransportPingWhenReadingPingDisabled` (300 ms), `TestTransportWriteByteTimeout` (20 ms). Each fails only by a wait that should end and does not, never by a race of order.

## Open questions

net/http's use of the package (step 41.8, part 4): see "The glue" at the end of this file. Every exported name of Go's package is here or in "Left out".

Open questions, with the choice made, for `docs/QUESTIONS.md`:

1. **A `pipe` closed with the end of the data** is `CloseEOF()` and the reader's tag `EOF`; Go passes `io.EOF` to `CloseWithError`. Recommended: keep, and have part 2 call `CloseEOF` where Go passes `io.EOF`.
2. **`writeFramer.release(a)`**, the allocator of the writers (that of `stream.sc`), and `WriteScheduler.Free()` are additions to Go's interfaces. Recommended: keep.
3. **A short DATA/HEADERS/PUSH_PROMISE frame** (a padding byte or a priority missing) fails with `UnexpectedEOF`, as Go returns `io.ErrUnexpectedEOF`: the connection is closed without a GOAWAY. RFC 9113 asks for a connection error FRAME_SIZE_ERROR. Recommended: keep Go's behaviour for the port; `docs/QUESTIONS.md` may ask whether to send the GOAWAY.
4. **`ReadFrame` and the stream of a frame in error**: the metadata `streamID` replaces the frame that Go returns beside the error (`readMetaFrame`'s three connection errors, the header of `ReadFrameHeader`). Recommended: keep; part 2 reads `err.Int("streamID")` where `serverConn.serve` reads `res.f`.
5. **No `testing/synctest`**: `config_test.go` and the test infrastructure are left out. Recommended: the coordinator decides how parts 2 and 3 test the timers (real threads and loopback, as the brief says).

Part 2 (the server), open questions, with the choice made:

6. **The request is valid until the handler returns.** Go keeps the request and its body alive for as long as a reference exists, and `TestServerResetStreamUnreadBody` reads the body after the handler has exited. Here the stream's arena is destroyed when the stream is closed and the handler has returned. Recommended: keep (the arena is what makes the stream cost one free), and say so in net/http's documentation of the server (part 4).
7. **One thread for each running handler**, up to `MaxConcurrentStreams` (250 by default) for each connection, plus three for the connection. Recommended: keep; a handler pool would need a hand-over that Go's goroutines do not have.
8. **`ResponseWriter.Abort()` instead of `panic(http.ErrAbortHandler)`**: there is no `recover`. Recommended: keep; net/http (part 4) maps `http.ErrAbortHandler`.
9. **Real timeouts in the tests of the clock** (idle, ping, write byte): about 0.2 to 0.4 s each instead of Go's virtual time. Recommended: keep; a clock that can be advanced for the tests would be a change of `std/time`.
10. **`prefaceTimeout`, `firstSettingsTimeout`, `goAwayTimeout` are variables**: tests change them (`TestOwnReadPrefaceTimeout` changes `prefaceTimeout`). Recommended: keep.
11. **The `threadPackages` entry and a `tsan` file** are needed for `std/net/http/internal/http2` (its tests start threads, the handlers and the connection): the coordinator adds them.
12. **`TestServerRFC9218PrioritySmallPayload` is left out**: its check of the exact distribution of frames is a property of the scheduler on a synchronous fake network. Recommended: keep it out, or port it when `std/time` has a fake clock and `net.Pipe` a read buffer size.
13. **A SETTINGS flood** is answered with one acknowledgement flag, as in Go: the acknowledgements are not queued one by one (RFC 9113 asks for one for each SETTINGS; Go's TODO says the same). Recommended: keep Go's behaviour.

Part 3 (the client), open questions, with the choice made:

14. **A GOAWAY of a connection error is sent** (flushed by a thread, 250 ms at most), where Go writes it into a buffer that is never flushed. Recommended: keep (RFC 9113 asks for it); `TestTransportWindowUpdateBeyondLimit` shows it.
15. **`Transport.Dialer`** is an addition so that `clientConnPool.GetClientConn` (which net/http never calls: its transport uses `noDialClientConnPool`) can be tested; and `retryBackoffUnit` and `cancelPollInterval` are variables for the tests. Recommended: keep.
16. **Polling for tokens.** A `cancel.Token` cannot wake a futex, so each wait with a token wakes every 25 ms. A token that is done ends a request within 25 ms (Go: at once). Recommended: keep; a token that can wake a waiter would be a change of `std/cancel`.
17. **A thread for each request** (from the end of the headers to the end of the request), plus the reader: as Go's goroutines. Recommended: keep; the first part of the request (waiting for a slot, encoding, writing the HEADERS) is on the caller's thread.
18. **`ClientResponse.Free()` and `Body.Close()` are the caller's both**, in this order, before `Transport.Free()`. A `Transport.Free()` with an open body or a running request is a use after free. Recommended: keep; net/http (part 4) frees a response when it has handed the body on and closed it.
19. **`transport_test.go`: 48 of 160 tests are left out** (the ones that need net/http, or a second connection that net/http dials: see "Tests"). Recommended: part 4 ports them in `net/http`'s tests, where `http.Client`, `Transport` and `httptest.Server` exist.
20. **Lazy giving back of connections** (`reap`): a closed connection and its memory stay until the next call that a user's thread makes on the transport, or `Free`. Recommended: keep; a connection is a few KB plus its buffers (`MaxReceiveBufferPerStream`'s `dataBuffer` is freed with the stream).

## The glue (for part 4)

What net/http (step 41.8, part 4) needs from this package, and how it uses it. In Go 1.27 net/http's `Transport` makes the HTTP/2 transport itself (`transportFromH1Transport`) and never lets its pool dial: it dials, negotiates ALPN, and hands the connection over.

**Constructors and the configuration.**

```
t1 := ... // net/http's Transport, implementing http2.TransportConfig:
//   MaxHeaderListSize() int64; MaxResponseHeaderBytes() int64; DisableCompression() bool
//   DisableKeepAlives() bool; ExpectContinueTimeout() time.Duration
//   ResponseHeaderTimeout() time.Duration; IdleConnTimeout() time.Duration
//   HTTP2Config() http2.Config   // net/http's HTTP2Config, copied field by field: the zero value is the default
h2t := http2.NewTransport(t1, allocator) // once for each net/http Transport; nil t1 is allowed (all defaults)
defer h2t.Free()                         // when the Transport is dropped: closes and frees every connection
http2.NoBody = <net/http's NoBody>       // the package variable (api.vare): the body that means "none"
```

`NewTransport` does not start a thread. `Free()` closes every connection, joins their threads and frees everything; no request may run and no response body may be open then.

**Handing over an `h2` connection (`*tls.Conn`).** After the TLS handshake of a dial, when `ConnectionState().NegotiatedProtocol == "h2"` (`http2.NextProtoTLS`):

```
err := h2t.AddConn(scheme, authority, tlsConn) // scheme "https" or "http" (h2c), authority "host" or "host:port"
```

`AddConn` takes `tlsConn`: it makes the `ClientConn` (writes the preface and SETTINGS, starts the reader) and puts it in the pool under the key `host:port` (`authorityAddr`: port 443/80 by scheme when none). When the pool already has a connection for that key that can take requests, it closes and frees `tlsConn` and returns no error (net/http then uses the pooled one). It fails (and has closed and freed `tlsConn`) only when it cannot make the connection. The connection is `ClientConn`'s: net/http does not use `tlsConn` any more. The other way in, for net/http's `ClientConn` API (a connection that net/http keeps itself, outside the pool): `nc, err := h2t.NewClientConn(tlsConn, internalStateHook)` returns a `NetHTTPClientConn` with `RoundTrip`, `Close`, `Err`, `Reserve`, `Release`, `Available`, `InFlight`, `Ping(tok)` and `Free()` (**net/http calls `Free()` when the connection is closed and it has forgotten it**; the transport then gives it back at its next `reap`); `internalStateHook` (may be nil) is called, on any thread, when the state changes, and is cloned by the call; `NewClientConn` sets the strict limit of streams (a request waits at the limit instead of failing): `tlsConn` is still the caller's when it fails.

**Asking the pool for a connection.** net/http calls `h2t.RoundTripOpt(req, http2.RoundTripOpt{OnlyCachedConn: true})` (or `h2t.RoundTrip(req)`; with the pool of this package, which never dials, they are the same) **for every request that may go over HTTP/2** (its scheme is `https`, or `http` with prior knowledge). When the pool has no connection that can take the request it fails with the tag `NoCachedConn`: **`http2.IsNoCachedConn(err)` is Go's `err == http2.ErrNoCachedConn`**, and net/http then dials, and calls `AddConn`, and asks again. It fails with `UnsupportedScheme` for a scheme that is not `http` or `https`. Any other error is the request's (`IsGoAwayError`, `IsStreamError`, `IsConnectionError`, the tags of "Errors and their tags"; **a request that the transport could retry has been retried already**: up to 7 times on the connections that the pool has, with the backoff of Go). (`RoundTripOpt.OnlyCachedConn` changes nothing with this pool, as in Go: the pool of net/http's transport never dials. A request with `Connection: close` is sent on a pooled connection like any other, as in Go: the single-use rule is for the connections that the pool dials itself, which net/http's does not.)

```
req := &http2.ClientRequest{Cancel: tok, Trace: trace, Method: m, URL: u, Header: h, Trailer: tr,
    Body: body, Host: host, GetBody: getBody, ContentLength: n, Close: closeAfter, ResTrailer: &respTrailer}
res, err := h2t.RoundTripOpt(req, http2.RoundTripOpt{OnlyCachedConn: true})
```

`Cancel` is the token of the request (net/http's context: a token that is done gives the request `Cancelled` or `DeadlineExceeded`); `GetBody(a)` makes a new body in memory of `a`, which the transport closes; `ResTrailer` is where the trailers of the response are copied when the body is read to its end (they are memory of the response). The request and everything that it points to are the caller's, and are read **until the response body is closed** (or, for a response with no body, until `RoundTrip` returns, after the request thread has ended): the caller frees the request after that. The response (`*ClientResponse`) is owned by the caller: read `StatusCode`, `Header`, `Body`, `Trailer`..., close `Body`, then `res.Free()`; `res.Allocator()` is the memory of its texts. A `Body.Read` after the end gives the tag `EOF` (`err.Tag.Name == "EOF"`), a read after `Body.Close()` `ClosedResponseBody`.

**Closing idle connections.** `h2t.CloseIdleConnections()` (net/http's `Transport.CloseIdleConnections`): closes the connections that have no stream and no reservation, and gives back the ones that have ended. `h2t.IdleConnStrsForTesting()` is Go's `IdleConnStrsForTesting` (the keys of the pool; the caller frees the array). A connection also closes itself: after `IdleConnTimeout()` with no stream (`onIdleTimeout`), on a GOAWAY, and when the server closes it; it is then out of the pool and `reap`ped.

**Reservations and states (net/http's `ClientConn`/`ConnPool`).** `ClientConn.ReserveNewRequest()` / `CanTakeNewRequest()` / `State()` (`ClientConnState`), `SetDoNotReuse()`, `Shutdown(tok)` (graceful: GOAWAY, then waits for the streams; the token ends the wait, not the connection), `Close()` (immediate: running requests fail with `ClientConnForceClosed`), `Ping(tok)`; the same through `NetHTTPClientConn`. `ClientConn.RoundTrip(req)` (the connection chosen by the caller) fails with `ClientConnUnusable`, `ClientConnNotEstablished` or `ClientConnGotGoAway` for a connection that cannot take it: those are the errors that make a caller go to another connection (`canRetryError`).

**Threads and memory that net/http must know.** The transport starts threads (a reader for each connection, one for each running request, short ones for pings, GOAWAY and closing request bodies), all joined by `Free` of the transport; a `ClientConn` is not safe to free from its own threads. Every call is safe for several threads. The allocator of `NewTransport` must be safe for several threads, since the threads of the connections allocate with it.

**What part 4 maps.** `http.Transport.TLSNextProto["h2"]` and the `Protocols` (HTTP2, UnencryptedHTTP2) decide whether net/http hands a connection to `AddConn` at all; `http.Transport`'s `HTTP2 *HTTP2Config` becomes `TransportConfig.HTTP2Config()`; `ConnectionStateContextKey` and `NewConnContextKey` are net/http's (not here); the client's `http.Response` is made from `ClientResponse` (status line from `StatusCode`, `Status` has the number only: net/http adds the text), `Response.Uncompressed` from `Uncompressed`, `Response.TLS` from `TLS`.

## The glue

Part 4 (step 41.8) wired the package into net/http (`std/net/http/http2.vare`, its "HTTP/2" section) and found four bugs in `transport.vare`; they are fixed here:

1. **The thread of a request marked itself finished before it released its hold** (`startRequest`, `startCloseReqBody`): `cs.unhold()` takes `cc.mu`, and a thread that joins the finished ones in `bgSet.add` holds `cc.mu`, so a join waited for a thread that waited for the lock. The order is now `unhold`, then `bgFinish`. Found by the parallel tests of net/http (`TestH2ParallelRequests`, `TestH2CancelByToken`).
2. **`awaitOpenSlotForStreamLocked` counted the reservations** of the pool (`currentRequestCountLocked`) against `MaxConcurrentStreams`. With `StrictMaxConcurrentRequests` and a pool that reserves a connection before it sends, more requests than the limit at once never got a slot: each reservation held one, and none was ever sent. Go's function has the same expression and so the same deadlock (an upstream bug; Go's test `TestTransportRequestsStallAtServerLimit` does not use the pool). Now only the streams and the resets that are pending count. Test: `TestH2ConcurrentStreamsLimit` in `std/net/http/http2_e2e_test.vare` (a server with `MaxConcurrentStreams` 2, a strict client and more requests than that) hangs without it.
3. **A response that arrived while `RoundTrip` was failing was never freed** (the abort branch waited without the lock, and the reader set `cs.res` meanwhile). `roundTrip` takes it with `takeStrayLocked` when it sets `callerGone` and frees it. Found by `TestTransportPersistConnLeakShortBody` in http2 mode (a leak of the response's arena).
4. **`transportResponseBody.Close` returned while the thread that closes the request body was still running.** The caller frees the request when `Close` returns (the ownership rule), and a request body can be memory that goes with it: `TestTransportAndServerSharedBodyRace` passes the body of a server's request on as the body of a client request, and under `-sanitize` the thread closed the body after the handler had returned and its stream was freed. `Close` now waits (`cs.cancelRequest()`, which Go calls on the error path of `RoundTrip`) until the body is closed.
5. **The thread of a request could still be in a Read of the body that was closed** (found by the whole run of M63, in the same test: the thread waited for the lock of a body that the server had freed, and so did `Transport.Free`, for ever). With a token that is done, `Close` and `RoundTrip` do not wait for the end of the stream, and 4 waited for the Close of the body and not for a Read beside it; the same held for the trailers (`inTrailers` was set and nobody asked for it) and for the hooks. The close of a response without a body, and the failures of `RoundTrip` for a stream that was aborted, did not wait at all. All of them now wait for `cancelRequest`, which waits for both. Test: `TestTransportLeavesRequestBody`.
6. **A complete response could be lost when starting the request thread failed.** A server may finish a response and stop the upload with `RST_STREAM(NO_ERROR)`. The reader can then use the last thread to close the upload before `RoundTrip` starts the writer. With a complete response and that reset, the caller finishes cleanup and hands back the response. `TestResponseBeforeRequestThread` holds the caller in `WroteHeaders` until the upload closes.

The tests of Go's `transport_test.go` that needed net/http are in `std/net/http` (`http2_transport_test.vare` and the tests of the two modes), see its `PORT.md`.

### Loop-owned server connections

StartAsync shares connection setup, TLS checks, initial settings, the
serve switch, flow control, Framer and HPACK with ServeConn. The caller
supplies only in-memory reads and writes. Input scans each nine-byte
header once before admitting a whole frame or continuation sequence.
Each declared frame length is checked before waiting for its payload.
The aggregate encoded header block including framing may use at most
twice the header list limit plus one maximum frame. Written retires a
staged frame and its stream reference on transport completion. Drain
cancels the streams and waits across turns for handler returns.

Loop connections budget 32 input units per turn and 64 messages per
poll. The RFC 9218 scheduler rotates within each urgency and incremental
class after each frame. Control traffic keeps priority. The connection
owner alone encodes headers. An inline callback transfers its DATA
into stream memory before returning. Batch pins up to 16 ready responses
until the transport write completes. Each connection can reuse up to
eight cleared arenas and detached response buffers. Workers use the
listener's bounded queue and wait for writer acknowledgements between
chunks of at most 16 KiB. A positive BodyWindow caps stream receive
credit. The consumer returns that credit on Read or after ConsumeBody.

A terminal transport completion and handler return may arrive in either
order. The loop records a successful reply once both have arrived.
An inline read timeout posts the stream ID to the owner, which checks
that the request still awaits its body. A reset retires the stream while
outstanding writes keep their storage pinned.

TrimIdle applies optional limits from the embedding HTTP transport after
the last stream retires or an HTTP/1 socket becomes idle. It only inspects
connection state under the pool and connection locks. Active and reserved
streams and initial handoffs remain eligible. No numeric scan is involved.
