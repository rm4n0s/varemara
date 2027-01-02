# Where library calls wait

Use this inventory at the operation boundary. A method accepting an interface
inherits the waits of the implementation supplied by its caller. For example,
`json.Decoder.Decode` calls through `refill` to `Reader.Read`. With a
`strings.Reader` over resident data this path stays in memory. A pipe or user
callback may wait indefinitely. The decoder owns its buffer in both cases.
Keep the input, callback captures and result alive until the call finishes.

## Choosing a path

Find the exact package and name in [ASYNC.tsv](ASYNC.tsv). The last
column selects a family in this table. It describes the safe composition
when that boundary can wait. A row for a type, constant or alias groups
the operations that use it. It does not require scheduling the declaration.
On native hosts, use the [target matrix](#platforms-863) for every row.
On browser hosts return control to the JavaScript event thread. A worker
pool requires a threaded host. On WASI and bare targets keep to resident
work or a supported host API.

| Family | Start with | What to cancel and keep alive | Runnable example or test |
|---|---|---|---|
| direct, resident | The original method on resident data | No external wait. Includes reads from a byte slice and writes to a builder. Assumes a nonblocking allocator. | 77.2-indirect |
| loop | Loop.Submit or the existing async operation | Cancel the ID. Keep the provider until Check. | 77.5-completions |
| worker | Pool.Submit for an arbitrary call or callback | Interrupt at the provider. Keep all captures until Check. Never hand off a lock without its protected work. | 77.5-completions |
| stream | Pool.Consume or Produce for a codec or sink | Interrupt a stalled endpoint. Retain the codec and window through Check. | TestConsumer in io/async |
| copy | Pool.Copy, Read, Write | Interrupt both ends, then check before reusing the buffer. | 83.3-files |
| socket, packet | Loop.Connect, Listen, ListenUDP, ReadPacket | Cancel by ID. Lend packet, address and data through Check. | 81.4-network |
| lookup | Pool.Lookup, Dial or Listen | Keep the resolver and destination through Check. Free owned answers. | 81.4-network |
| tls | AsyncConn.Handshake and transfers | Retain session, callbacks and record buffers while draining. | 78.4-https |
| server | Server.Async and Serve | Choose worker handlers for waits. Shut down and join before freeing the server. | 79.3-streams, 80.3-http2 |
| client | Client.DoAsync, AsyncResponse | Cancel the request, close the body, drain results and release the response. | 82.3-client |
| file | Pool.OpenFile, File methods, Pool.Submit for path callbacks | Keep paths, descriptors and views live until checked. | 83.3-files |
| process | Pool.StartProcess, Child, os/exec async methods | Interrupt owned children explicitly, drain pipes and reap. | TestProcessRaw in io/async |
| event | Loop.After, Channel, ThreadDone, Host.Dispatch | Cancel the registration. Retain case storage and observe completed transfers. | TestEvent and TestHost in io/async |
| service | Pool.CurrentUser, LoadLocation, SystemCertPool, Random or Submit | Preserve provider state through Check. Use Host for thread affinity. | 84.3-host-waits |
| sql | sql.NewWorkers, DB.ExecAsync and Rows.ReadAsync | Retain parameters until checked. Borrow row data only inside the visitor. Drain before shutdown. | 85.3-sql and TestAsync in database/sql |
| browser | js.EventLoop.Promise, Listen, Fetch or Read | Disconnect registrations, release delivered values, then dispose. | examples/async-host/browser/check.sh |

Run a numbered example with `varemara run testdata/run/77.2-indirect`,
substituting its directory name. Run a test group with
`varemara test -run TestConsumer std/io/async`. When a method has no
specialized adapter, submit the entire transaction to a dedicated pool
and keep dependent work off that pool. Do the same for any user-supplied
implementation whose waits you cannot exclude.

## Reviewing changes

Run `go run ./cmd/portcheck -async` at the repository root.
Use `-async-list` to print the current surface with unclassified rows.
Review the diff, choose each family and update only the affected rows.
The command checks adapter declarations and reports missing, duplicate,
changed and obsolete rows. An @ row records a package review, including
private functions, assembly and target-specific files. Its stamp changes
even for comment edits. Refresh it after reviewing the package changes.

The middle column records conservative syntax signals. Callback includes
function types and interfaces. Stream, wait and host flag possible I/O,
synchronization and platform calls. Via means a helper or imported name
carried a signal. Alias marks a type alias. Variant includes file suffixes,
build constraints and multiple declarations. A dash means no detected
signal. The analysis unions same-name methods and all target variants.
It cannot infer all dynamic calls or prove a provider never blocks. Check
method values, embedded types, captured state and callbacks manually.
For example, a resident strings.Reader can stay on the owner while a
decoder reading an arbitrary io.Reader must allow for blocking.
The `host` signal on the edwards25519 field product comes from an
assembly declaration. The routine works entirely on caller memory,
without system calls or callbacks, so the arithmetic stays resident.
The same applies to the Linux amd64 X25519 and P-256 arithmetic. The
instructions read caller memory, fixed tables and CPU feature flags.
The scanner also sees P-256 through the other curves' shared method
names. Their field arithmetic still runs in memory. An async TLS
handshake continues to use the worker pool for CPU work.

## Baseline at 1aba68bb

| Boundary | Current path | Planned adapter and regression |
|---|---|---|
| `io/async.Loop` numeric TCP accept, connect, transfer and close | Native completion or readiness. One owner calls Wait and Check | 77.3 mixed operations, 77.5 cancellation |
| `net.TCPListener.Accept`, `net.Dial`, stream reads and writes | Synchronous socket waits. Use the loop or move an idle TCP connection with Adopt | 78.4 listener admission, 81.4 staggered dials |
| `crypto/tls.Conn` handshake, records and shutdown | Reads and writes on the underlying Conn. Verification can call application code or platform services | 78.1 split records, 78.2 delayed callback |
| `net/http.Server` and `httptest.Server` | Plain HTTP/1 async sockets after synchronous accept. TLS entry points reject async configuration | 78.3 HTTPS, 78.4 test server |
| Handlers, request bodies, response writers, file serving | Buffered async requests, bounded write staging, separate or inline handlers. Optional writer operations use the synchronous server | 79.1 early body, 79.2 flush, 79.3 takeover, 83.3 copy |
| HTTP/2 frames, streams and control traffic | Internal protocol threads, flow control windows and pipes | 80.1 negotiation, 80.2 stalled stream, 80.3 reset |
| UDP, Unix and IP sockets, socket pairs and ancillary data | Loop packet or stream operations, including ancillary data on Unix | 81.1 empty packets, 81.2 descriptor transfer |
| Resolver, hosts, services, address selection, DNS queries | Pool.Lookup on bounded workers with UDP and TCP on the owner loop | 81.3 shared cancellation, 81.4 late winner |
| HTTP Client, Transport, proxies, redirects, cookies, traces and custom RoundTripper | DoAsync and RoundTripAsync on an explicit HTTP pool, then ReadAsync and CloseAsync | 82.1 response headers, 82.2 pool, 82.3 forwarding |
| `os.File`, path operations, offset and positioned access, flush and close | Pool.OpenFile and File operations on bounded workers | TestFileDelayed |
| `io/fs`, `filepath`, directories, roots, links, mappings, temporary files | Pool.ReadFile, WithFile, WalkDir, Submit, File.ReadDir and Unix Mapping. Embedded reads are resident | TestFileResident, TestFileTree and TestFileMapping |
| Stdin, stdout, stderr, pipes, terminals, `net.Pipe`, `io.Pipe` and Copy | Pool.Read, Write and Copy with explicit interruption | TestStreamFullPipe and TestStreamCrossed |
| Process, `os/exec.Cmd`, child streams and exit | Pool.StartProcess, Child, SignalProcess and async Cmd methods | TestAsyncCapture, TestProcessRaw |
| Sleep, timers, tickers, cancellation, signals, channels, thread joins and native events | Loop.After, OnCancel, Channel, ThreadDone and Linux Pool.PollDescriptors | TestTimerRaces and TestEvent* |
| `sync` locks, Once, conditions, wait groups and pool waits | Contention or application function. Keep lock ownership on one thread | 77.4 saturated workers, 84.3 affinity |
| System user, time zones, environment discovery, trust stores, entropy, syscall, dynlib and FFI | Pool.CurrentUser, LoadLocation, SystemCertPool, Random, WithLibrary, Submit or Host.Submit | TestHost and 84.3-host-waits |
| SQL DB, Conn, Stmt, Tx, Rows, Scanner and driver methods | sql.NewWorkers, DB and Conn submissions, Rows.ReadAsync, Tx and Stmt methods | TestAsync and 85.3-sql |
| `bufio`, formatters, codecs, archives, compression, images, multipart, textproto, templates, logging, profiling, destiny dumps and package tools | Pool.Consume, Produce, Drain and dedicated Pool.Submit calls | TestConsumerFormats, TestConsumerProgress and TestConsumerLogging |
| Browser values and callbacks, GUI event sources | Loop.Poll with SetWake and NextTimeout, js.EventLoop | TestEmbed and examples/async-host |
| Other memory operations, including arithmetic, hashes, byte scans and data structures | Direct with resident inputs. Comparators, custom allocators and user callbacks inherit their own waits | 77.2 resident decode, 86.1 CPU jobs |

## Host selection and lifetime

On Linux the TCP loop tries io_uring and can choose epoll at initialization.
Android uses epoll, Darwin uses kqueue and Windows uses IOCP. Poll is the
reference path. The current WebAssembly loop reports Unsupported. Use host
callbacks for browser events. Freestanding programs depend on their host.
A platform lacking a facility retains the port's capability error. The
worker path is for hosted targets with threads. Never start a second operation
on another path after accepting one.

For TCP, cancel by ID or token and keep storage through Check. A blocking
callback needs its own interruption policy. A timeout alone does not end a
buffer loan. Use a worker for a call that can wait, including a callback
whose behaviour is unknown. The owner must be able to run the operation
that wakes that worker.

## Reproducing the baseline

Run `varemara run ./testdata/run/77.2-indirect` to exercise a blocked
decoder, resident decode, a silent peer and a ready peer together.
`varemara test std/io/async` checks the TCP paths. Use
`varemara test -run TestAsync std/net/http` for the HTTP baseline.
The zero async HTTP configuration has one loop and one handler worker
shared across all keep-alives. Inline has one loop and no handler worker.
Each idle connection keeps its request and response arenas and reusable
wire buffers. The read reserves 4096 bytes at a time and the per-connection
read-ahead buffer is allocated on demand. An idle peer occupies no handler.
Record measured costs separately for the selected backend and workload.

## Running a blocking callback

Create an `async.NewPool(async.PoolConfig{Workers: 2, Queue: 8})` for
a class of blocking calls. Call `pool.Submit(loop, callback, bytes)` on
the loop owner. A callback has type `func() cant`. Keep its inputs and
destination alive until the returned ID reaches Check. The result uses
ProviderDone. The loop can still collect sockets when all workers wait.
See [pool lifetime and limits](io/async/PORT.md#blocking-work).

## One-shot waits

Use `loop.After(d)` to submit a one-shot timer and consume TimerDone
through Check. It shares the ordinary operation limit. Cancellation
keeps the result slot reserved through Check. A job that has already
started can still access its buffers until it returns, even if an earlier
timer has fired. See `testdata/run/77.5-completions` for the combined
worker, socket and timer example.

## Negotiated TLS sessions

For an idle, negotiated TCP session use `tls.Adopt(loop, conn)`.
The adapter takes ownership on success. Its Read, Write and Close
return IDs. Keep both the session and its submitted storage alive
through Check. See [TLS records](crypto/tls/PORT.md#asynchronous-records).

## New TLS streams

Use `tls.AsyncClient(loop, handle, config, pool)` or
`tls.AsyncServer(loop, handle, config, pool)` with an idle connected
handle. Submit Handshake and check the returned ID. Do not start
application traffic if Check fails. The handshake uses workers for
protocol processing, certificate verification and callbacks. Network
waits stay on the loop. See [handshake lifetime](crypto/tls/PORT.md#asynchronous-handshakes).

## HTTPS servers

With Server.Async enabled, use ServeTLS or ListenAndServeTLS for HTTPS.
The server owns a bounded pool for handshake work. Handler workers and
inline handlers use the same request parser and receive Request.TLS.

Standard TCP and TLS listeners and httptest.StartTLS use a listener loop.
An http.AsyncListener returns a TCP listener from AsyncTCP to use the loop.
Returning nil explicitly selects one blocking accept per Serve thread.
MaxConns includes handshakes across all listeners.

## Streaming HTTP requests

Set AsyncConfig.BodyWindow to a positive byte count to start a worker
before the last request byte arrives. Inline handlers implement
AsyncBodyHandler to receive borrowed windows. See the [upload contract](net/http/PORT.md#streaming-uploads).

### Response streaming (79.2)

HTTP/1 workers can flush staged bytes, set deadlines and enable full duplex
through ResponseController on TCP and TLS. Inline handlers transfer owned
state with ContinueResponse. While waiting for the next event the loop watches
the peer and a timer. Release signals whether the stream ended early.

### Connection takeover (79.3)

HTTP/1 workers can wait for Hijack. Inline handlers can transfer an idle
connection with Takeover and Tunnel.Adopt. Pending reads retire before
handoff. Buffered input precedes bytes on the new transport. Established
TLS state follows the connection. The receiver takes responsibility for
closing it once.

### HTTP/2 frames (80.1)

An async server can select HTTP/2 on TLS using ALPN or on a plain TCP
listener with prior knowledge. The connection owner reads and writes
incrementally and runs the same frame and header compression code as
the synchronous server. Pending handler and timer messages wake the loop.

### HTTP/2 streams (80.2)

HTTP/1 requests and HTTP/2 streams share the configured worker queue.
An HTTP/2 stream that cannot enter it receives REFUSED_STREAM. Each
blocking handler occupies a worker, including while it waits on peer
credit. Size HandlerWorkers for the number of simultaneous blocking
callbacks. Control frames run on the connection owner even at capacity.
Inline handlers have bounded output and can consume request spans with
BodyWindow. Use workers for flushing, pushing and full duplex.

### HTTP/2 lifetime (80.3)

Use ResponseController.Flush on a worker to accept CONNECT. The request
and response carry the tunnel until the handler returns. A reset or
deadline affects that stream. Shutdown sends GOAWAY, drains accepted
streams and rejects later work. Close interrupts all remaining workers.
A send requires both a completed handler and a successful terminal write.

### UDP (81.1)

Use ListenUDP to bind, DialUDP to choose a default peer or AdoptUDP to
transfer a configured net.UDPConn. Submit one Packet per operation.
ReadPacket and WritePacket preserve boundaries, including empty messages.
Check the completion before reusing data, control bytes or addresses.

### Local sockets and IP packets (81.2)

Use SocketPair for connected handles or move a net.UnixConn with AdoptUnix.
Use ConnectUnix for a named stream or sequenced-packet peer. A Unix stream
listener works directly with Server.Async, including ServeTLS. Use Packet
for messages and control bytes. Check before reading Path or taking received
descriptors. Keep the Packet in place while using its received path.
ListenIP exposes raw IP packets subject to host permissions.

### Names and services (81.3)

Submit a Query with Pool.Lookup on a dedicated resolver pool. Keep the
resolver, query strings and empty Answer alive through Check. Call Answer.Free
on success. DNS uses a private child operation and one connection on the
same loop. A resolver worker waits for the exchange and handles files,
system calls and custom hooks. Keep driving the loop until the lookups have
retired or free the loop before closing this pool.

### Dialing and listening (81.4)

Use Pool.Dial for a TCP hostname and service. Check before using the
returned Handle. Configure local binding, deadlines and control callbacks
with net.Dialer. Pool.Listen returns a net.Listener for AdoptListener or
Server.Serve. Preserve each configuration and destination until Check.

### Outbound HTTP (82.1)

Use a dedicated async.Pool for Client.DoAsync or Transport.RoundTripAsync.
Pass the loop, pool, request and an empty http.AsyncResponse. After Check,
inspect Response and call ReadAsync with one buffer at a time. Use N and
Check on each completion. CloseAsync ends the loan of the request and its
body once checked. Keep the original token and any hooks alive through
close. A paused response holds no worker between body operations.

### HTTP client pooling (82.2)

Reuse a Transport. Limit dials with MaxPendingDials and
MaxPendingDialsPerHost, and queued waits with MaxWaitersPerHost.
A request can report QueueFull if waiting for an existing connection
would occupy the last worker. Read or close the held response first.
Use CloseIdleConnectionsAsync for both protocols.

### Outbound HTTP from inline handlers (82.3)

ContinueRequests joins up to eight owned requests on an inline HTTP/1
server. Use a shared client and a separate bounded pool. Only the callback
may borrow the ordered replies. ForwardResponse relays one stream, waiting
on a worker after each chunk. A rejected registration leaves the requests
with the caller. A peer disconnect cancels accepted jobs. The loop drains
their completions before releasing request storage. For streaming uploads
from the incoming body, use a worker handler and pass its Body to NewRequest.

### File operations (83.1)

Use Pool.OpenFile with an empty async.File. Keep the handle in place
until close. Each read, write, seek, stat, truncate, sync and close
returns an operation ID. Check it before reusing a buffer or destination.
Only positioned reads can overlap. Busy leaves the operation unsubmitted.
The worker uses os.File once, including append checks and short writes.
A cancelled operation may have changed the file. Check N and IsOpen
before deciding how to continue. Close all owned files before Loop.Free.

### Filesystems and mappings (83.2)

Use File.ReadDir for bounded batches. Pool.WalkDir preserves the lexical
order and skip and stop rules of fs.WalkDir. It reads a directory at a
time to sort it. Pool.ReadFile completes an embed.FS read on the loop.
For other files it uses a worker. Pool.WithFile opens, lends and closes a
file on the worker, including implementations with optional interfaces.

Submit existing os.Root methods, fs.Sub, fs.Glob, os.CreateTemp, link,
permission, filepath and volume calls through Pool.Submit. Keep the root
and input paths alive until Check. Return owned results or close them
inside the job. Cancellation cannot undo a rename or a change to a file.

On Unix, Pool.Map borrows an open descriptor through Check. A Mapping
survives closing it. Use Mapping.Borrow with an empty View, then submit
page access to a worker when faults could block. After Check, Release the
view on the owner. Wait for all loans before Sync or Unmap. Sync waits
for shared pages to reach the backing file. Private changes stay private.

### Pipes and streams (83.3)

Use Pool.Read and Write for stdin, stdout, stderr, terminals, open named
pipes, anonymous pipes, io.Pipe, net.Pipe and buffered readers or writers.
For a socket pair owned by a loop use Loop.Read, Write and CloseWrite.
Pool.Copy uses one caller buffer and a worker. File.CopyTo and CopyFrom
hold the shared offset through Check. Flush a buffered writer by submitting
its Flush method. Close the output half only after its last write.

Reserve enough workers for both ends of a blocking transfer. Pass a safe
nonblocking interrupt, such as closing an io.Pipe reader, to unblock a
stalled call on cancellation. Otherwise cancellation waits for the current
call to return. Always check the byte count before deciding to retry.

### Processes (84.1)

For command lookup on a worker, use exec.CommandAsync. Inspect Cmd.Err
after Check. Use RunAsync or OutputAsync, or StartAsync followed by
WaitAsync. Capture drains both output pipes even beyond the caller's
buffers. ProcessState distinguishes an exit code from late pipe cleanup.
The command uses independent pumps. Close any explicit stdin pipe when
finished writing. Keep the start token alive through the final wait.
Check NeedsWait after a cancelled submission and always free the Cmd.

Use Pool.StartProcess for raw launches. Wait once on the Child or Detach
and assume responsibility for the process. A raw wait can remain blocked
until physical exit after cancellation. Reserve independent pool capacity
for Child.Signal or Pool.SignalProcess when another worker waits for exit.

### Application events (84.2)

Register a SendCase or RecvCase with Loop.Channel. Keep the case storage
and channel alive through Check. A receive on timer.C or ticker.C follows
Stop and Reset. An os/signal subscription keeps its usual coalescing.
Call signal.Stop before freeing its channel. A cancelled wait leaves
the source in place. A completed rendezvous keeps its value even if
cancellation arrives before collection. Sending on a closed channel
reports ClosedChannel. A closed receive writes the usual zero and false.

Loop.ThreadDone borrows the thread. After Check, Join it to retrieve
its result or Detach it. Loop.OnCancel reports cancellation or deadline
expiry through Check. These registrations use the owner's wake signal.
On Linux, Pool.PollDescriptors borrows one worker per group and a private
wake descriptor until physical completion. Group related sources together.

### Host services (84.3)

Use Pool.CurrentUser and Pool.SystemCertPool with empty destinations.
Free successful snapshots. Borrow the time zone name, library path,
random buffer and callback data through Check. LoadLocation returns a
process-lifetime location. WithLibrary closes after the callback returns.
For discovery such as os.Hostname or a synchronous syscall, put the entire
borrow, call and cleanup inside Pool.Submit. A blocked worker retires only
after the call returns. Cancellation cannot reverse a completed effect.

Bind a Host on the required OS thread with Init. Supply its nonblocking
wake target and drive Dispatch from that thread. It runs up to the caller's
limit outside queue locks. Keep lock acquisition, use and release inside
the same callback. Keep potentially blocking calls off the network owner.
Stop submitters, Close the Host on its thread and collect every accepted
result before releasing it. The loop may withdraw queued work directly.

For repeated subprocesses, exec.NewAsyncPumps reserves four threads.
Use its Output method for one command at a time and Free after the last
Check. A separate worker waits for exit. Disjoint buffers accept pipe
reads directly. Overlapping buffers share the serialized copy path.

### Database operations (85.1)

Use a separate worker pool for database submissions. SetMaxOpenConns still
bounds physical connections. A full worker queue refuses admission with
QueueFull. An accepted operation can wait for a connection without delaying
network readiness. Keep query arguments and output storage alive until Check.
A cancelled call can have effects if the driver already executed the request.
The optional driver interfaces start an operation without waiting and collect
it on the same worker. This keeps argument conversion and connection locking
identical across both paths.

### SQL lifetimes (85.2)

Check BeginAsync before using the pinned Tx, then submit one operation at
a time. Keep parent cancellation sources and all borrowed destinations
alive. For single rows, check NextAsync and Scan when N is one. For
batches, ReadAsync visits rows on a worker and counts the accepted prefix.
Copy borrowed data inside the callback. Use NextResultSetAsync between
sets. Finish the stream before committing. Release every Rows and Tx with
Free after its last Check, including after cancellation.

### SQL shutdown (85.3)

Use sql.NewWorkers to reserve independent capacity for discards and control.
Pass Queries for normal work and Control for closing and rollback. Reserve
loop slots for control messages. Cancel queued or active IDs, collect their
results and close streams before releasing their owners. A blocking driver
still has to return before the operation can retire. Close the DB and collect
every completion before freeing pools. Closing admission wakes waiters.

### Streaming consumers (86.1)

Pass an existing decoder to Pool.Consume or an encoder to Pool.Produce.
The worker owns the callback for one submission. Use StreamOptions.Window to
limit each read and write. Short writes resume at the accepted prefix.
Retained charges borrowed data in addition to the window. A codec's internal
allocations still need its own limits. Bound decoded sizes separately.

| Consumer | Where to run it | Completion and lifetime |
|---|---|---|
| bufio, fmt, JSON, CSV, textproto, multipart | Consume or Produce | Create the reader inside the callback. Keep it through the last record. Return to stop early. |
| Compression, archive and image codecs | A dedicated pool for Consume or Produce | Close nested writers inside out. Keep the stream borrowed through Check. |
| Text and HTML templates, formatters | Produce | Execute on the worker. Use Interrupt to unblock stalled output. |
| log and slog handlers, tracing, profiling and destiny dumps | One FIFO worker per ordered sink | Submit whole records. Use output methods that return errors. Drain submits a flush after the records. Check every ID. |
| HTTP file serving, package loaders, parsers reading files | HTTP worker handlers for ServeFile or FileServer, dedicated Pool.Submit for package walks and loads | Preserve ordinary range handling and filesystem access checks. Release open resources in the worker. |
| Memory-only transforms, custom CPU-heavy callbacks | Direct API or a separate compute pool with Submit | Keep the I/O pool available to drain dependencies. |

Flush is attempted after a successful callback. Close runs after every
started callback even on failure. The first failure wins. On queued
cancellation the callback may never start. Retain ownership of endpoints.
An interrupt must wake a blocked call without waiting for the worker.

### Embedding (86.2)

On native hosts call Loop.Poll with a small completion array after
submission and on every host frame, posted notification and deadline.
SetWake accepts a thread-safe nonblocking queue post. Never call back
into the loop from that post. NextTimeout reports timer milliseconds,
zero for queued work and -1 for no timer. Socket readiness still depends
on driving the network backend. SetWake(nil) retires prior posts.

On js/wasm32 use syscall/js.EventLoop on the browser thread. Init sets
the maximum number of pending and queued registrations. Promise, Fetch,
Read, After and Listen each return a one-shot ticket. Post another host
turn from EventWake and return. Poll moves owned event values to the
caller. Release each, then Free the queue before disposing the module.
Cancellation disconnects callbacks. Use AbortSignal or the reader's
cancel method to interrupt a transport the caller owns.

### Platforms (86.3)

Call `l.Path(family)` on the owner before submission. Unknown names
report `unsupported`. This describes dispatch. The operation still
checks permissions, queue limits, addresses and provider availability.
For example, raw IP generally needs privileges. Specify a backend in
Config to require it. Only automatic selection can fall back at New.

| Family | Implementation on a hosted native target |
|---|---|
| tcp, udp, ip | Backend name below. TLS and HTTP servers compose this socket path with bounded verification and handler work. |
| unix | Same driver on Unix. Unsupported on Windows. |
| descriptors, mapping | Worker for Linux descriptor groups and Unix mappings respectively. Absent elsewhere. |
| timer | Loop deadline. Use channel for a time.Timer channel. |
| channel, thread, wake | Callback registration. Use Host.Dispatch on the owner thread for native UI work. |
| resolver, http-client, file, process, service, sql, stream, callback | Explicit bounded worker. Use separate pools for independent blocking providers. Host restrictions still apply, including iOS process creation. |
| memory | Direct, including with a nil loop. |
| browser | Unsupported on native hosts. Callback on js/wasm32 even with a nil loop. |

| Target | Socket implementation | 86.3 evidence |
|---|---|---|
| Linux amd64 | io_uring completion, epoll readiness, poll reference | Live TCP, deadline and cancellation on all three with native, GCC and Clang. Scripted waits and forced ring rejection separately. |
| Linux arm64 and riscv64 | Same selection | No target sysroots or execution hardware here. |
| Windows amd64 | IOCP completion or poll | Cross-built and executed under Wine on both drivers. Native Windows untested. |
| Android arm64 | epoll or poll | Cross-built. No device run. |
| macOS, iOS and simulator | kqueue or poll | Apple SDKs and hardware unavailable. |
| WASI preview 1 | New reports Unsupported | Node WASI executed the rejection and direct path. No threaded pool. |
| js/wasm32 | New reports Unsupported | Node and headless Chromium ran syscall/js.EventLoop. Return to the host between callbacks. |
| freestanding | Hosted imports rejected at compile time | Compiler diagnostic checked. Use board facilities and resident data. |

See the [transcript](../docs/implemented-proofs/86.3-platforms.txt).
Keep loans through Check or final browser delivery. Teardown must drain
outstanding work before releasing storage.

## Progress and cost (87.2)

The [mixed example](../testdata/run/87.2-async/main.vare) holds a SQL
driver, resolver and consumer behind explicit barriers, fills a queue
and keeps a peer silent. TCP, file, timer and child completions share the
same loop. The HTTPS server drives its own loop. Each run checks body
bytes, cancellations and teardown with recording on and off.

[Measurements](../docs/implemented-proofs/87.2-async.txt) on Linux
amd64 use two CPUs shared by client and server, five runs, 64 warmups
and 4,096 timed exchanges per run. These are medians with Clang
`-release -lto`. The client sends one request at a time.

| Workload | Sync/s | Async/s | Prior async/s at 1aba68bb |
|---|---:|---:|---:|
| HTTP/1.1, 32 bytes and six idle peers | 96,575 | 93,834 | 92,527 |
| HTTP/1.1, 32 KiB and six idle peers | 60,409 | 65,167 | 63,794 |
| HTTP/2 over TLS, 32 bytes | 22,696 | 47,563 | unavailable |
| SQL driver returning immediately | 5,520,863 | 296,538 | unavailable |
| 64 KiB memory read and verification | 817,739 | 218,934 | unavailable |

With idle peers, HTTP/1 used three threads in inline mode and ten in
synchronous mode. For tiny responses, dispatch and completion work
outweighed the savings on this Clang build. The server allocator saw
three requests per exchange versus one synchronously. The current
HTTP/1 medians exceeded the old async path on all three builds. Some
differences are close to the observed variance. Peak process RSS grew,
especially with the larger native executable. RSS includes client and
server code, buffers and runtime. It does not isolate per-connection
storage.

The no-wait driver and resident reader show the cost of a worker handoff.
Choose the direct API when all calls finish in memory. Use the bounded
worker to keep other operations moving when a provider can stall. The
fake driver measures dispatch cost only. Real database service times,
other hosts and concurrent client workloads need separate measurements.
