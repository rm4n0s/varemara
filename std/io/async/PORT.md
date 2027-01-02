# io/async

See [where library calls wait](../../ASYNC.md) for current paths and planned adapters.

Varemara's own completion loop (SPEC §17.6). The reference driver
uses runtime.Poll on nonblocking sockets. Select it with Backend "poll".
An empty Backend tries "io_uring" on Linux with "epoll" as fallback.
Android selects "epoll", macOS and iOS "kqueue" and Windows "iocp".
Loop.Backend reports the selection. Each readiness driver batches up to 128 notifications, coalesces registration
changes and makes at most one attempt per direction per socket per batch.
It watches writes only while connecting or sending. Separate read and
write filters can notify together. Hangup still allows buffered data to be
read before EOF. WebAssembly has no TCP sockets and New
reports Unsupported there. No DNS lookup is performed. Listen and Connect
take numeric IPv4 or unzoned IPv6 addresses with numeric ports and a
network of tcp, tcp4 or tcp6. LocalAddr returns the assigned address.
The loop has no worker threads. Keep one owner for every call except Wake and Cancel.
Wake can coalesce and survives a signal just before Wait. Poll never sleeps.
Collect into a nonempty slice and call Check once on each entry before
overwriting it. A copy of an entry shares the same right to consume it.

## Memory

Loop.Adopt moves an idle net.TCPConn into the loop without another network effect. On success free the original connection and set deadlines by token. QueueFull and Closed preserve ownership.

New allocates from its last argument, by default context.allocator. Keep
that allocator alive and stop all callers of Wake and Cancel before Free. Free discards
unclaimed results, including those handed to callers but still unchecked.
Handles, IDs and completions expire with the loop.

Zero settings select 256 connections, 1024 ordinary operations and 4096
bytes per buffer. The limits are 2^20 connections, 2^20 operations and
1 GiB per buffer. An ordinary operation occupies a slot until Check.
There is separate space for a close per handle. Wake uses no slot.
MaxConnections bounds active and connecting streams. The same number
of slots is available separately for listeners. A pending accept waits
for capacity. A closing socket releases its slot when its close result
is checked. Buffer lazily allocates one slice per stream from the loop
allocator and lends it until close. Keep borrowed slices alive and
untouched until completion. A read and write may proceed together with
disjoint slices. Free closes remaining sockets before releasing storage.

The loop saves a place from its own allocator on each submission. Failure
to save it returns NoMemory and rolls back the reservation. Keep the
submitting allocator, token source and fate alive through completion and
the allocator alive until any returned error has been released. The loop
restores the saved fields when completing work, retaining the current
thread's temporary arena. Check transfers a saved failure exactly once.

## Cancellation

Reads and writes keep the submission place even on immediate completion.
The owner checks the token before trying a nonblocking transfer. A transfer
that needs to wait registers its control slot, notification and deadline
before returning its ID. Registration observes cancellation during the
attempt. A read submitted to a completion driver registers before submission.

Each operation keeps the submitting token. Its source must outlive the
operation. Cancel(id) returns true when a request to stop was posted.
A successful transfer can still win the race. Wait for the terminal result
before reusing the buffer. Wait observes the collecting token separately
and leaves submissions pending if that token stops. The earlier of the
collecting deadline and the first queued deadline bounds the system wait.
Without a deadline, the wake descriptor or a posted packet interrupts an
indefinite wait.

## Linux

The loop probes io_uring before accepting operations. It needs one shared
mapping for the two queues, lossless completions, fast poll and support
for accept, connect, receive, send, poll and asynchronous cancellation.
It needs two submission entries per ordinary slot for the operation and
its cancellation, rounded up to a power of two with a minimum of eight.
The maximum is 32,768 entries, or 16,384 ordinary slots. The mappings and
kernel memory are additional to the loop allocator. A setup failure or a
larger configuration selects epoll automatically. An explicit "io_uring"
request instead reports Unsupported. No live operation changes drivers.

The owner batches submission on Poll and Wait, and collects up to 128
kernel results per pass. A nonblocking write that finishes immediately
needs no ring entry. A would-block response arms a one-shot poll on that
ring. The queue descriptor and wake pipe share the system wait. Only the
original operation's terminal packet ends the buffer loan. Cancellation
has a separate notification, also drained on Free. As on Windows, an
accept occupies a stream slot while submitted.

## Windows

The loop binds sockets to its own completion port. AcceptEx reserves the
next stream slot while the system owns its socket. ConnectEx binds an
unspecified local address first. A nonblocking write can return immediately.
The rest of a short write is sent in bounded overlapped transfers.
Overlapped calls that succeed immediately still enqueue a packet. Keep the
operation, descriptor, addresses and borrowed buffer through that packet.
CancelIoEx requests cancellation. Only dequeuing the operation finishes
it. A read and write may finish in either order. The close result always
follows both. Free drains the port before releasing its storage.

## Errors and their tags

New rejects out-of-range settings with InvalidConfig and reports allocation
failure with NoMemory. Poll and Wait reject an empty destination with
EmptyBatch. Wait failures leave pending operations intact. Check propagates
the operation error or reports Consumed for a missing or spent result.
An invalid handle or a full queue rejects submission with InvalidHandle
or QueueFull and creates no result. Check reports Cancelled or DeadlineExceeded
for stopped operations and includes written for writes. Busy rejects a second accept, read
or write in the same direction. InvalidBacklog, InvalidAddress, NotListener
and NotConnected reject incompatible parameters. A system failure gives
Failed with errno. A failed system wait gives WaitFailed. End of stream
gives EOF and an interrupted operation gives Closed. A failed write carries
written, including the prefix sent before close.

## Outcomes

### Outcomes

| Function | Outcome | Values |
|---|---|---|
| `Loop.Listen` | `Listening` | `network`, assigned `address` |
| `Loop.ListenUDP` | `Listening` | network and assigned local address |
| `Loop.DialUDP` | `Dialed` | network and remote address |
| `dialOp.Advance` | `Dialed` | network and selected address on a successful connection |
| `operation.record` | `Dialed` | `network`, peer `address` |
| `operation.record` | `Accepted` | `local`, `remote` |
| `operation.record` | `Read` | `remote`, `bytes` for a nonempty read |
| `operation.record` | `Written` | `remote`, `bytes` for a complete nonempty write |
| `operation.record` | `Shut` | `address` for a listener or `local`, `remote` for a stream |

### Grows nothing

| Function | Calls | Why |
|---|---|---|
| `New` | `runtime.Poll` | installs the clock and wait function without doing any I/O |

## SIMD

No numeric or byte kernels. Collection follows a ring of operation IDs.

## Tests

The tests use a scripted driver, a logical clock, a thread signalling Wake
and allocation failure at every construction site.

## Adapter submissions

Use Loop.Submit for an operation with a typed result. Its Provider holds
the destination and any scratch storage. Do one nonblocking step per
Advance and call Wake when more work becomes possible. The loop gives
every pending provider one turn before sleeping and services sockets
even when providers return immediate results. Outside Advance only Wake and Cancel may
reenter the loop. Stop requests cancellation. Retire only after the
last physical user has stopped, reporting any partial count in N.
Check calls Release(true) on success and Release(false) on error.
Free stops all pending providers before calling Release(false) on
every unclaimed provider, including collected but unchecked results.

Declare the maximum retained bytes of input, output and adapter buffer
storage at submission. The loop charges this amount through Check or
Free. MaxRetained is 64 MiB in total. Share a Budget to impose smaller
byte and operation limits per source. A nil Budget or a zero field uses
the corresponding loop limit. Admission failure returns QueueFull without
calling the provider. A nil provider or a negative size or bound gives
InvalidProvider. Adapter, route and loop metadata, worker stacks, caller
data outside the loan and TCP buffers are separate. MaxOperations still
bounds the combined queue, with separate reservations for socket close.

## Blocking work

NewPool starts one worker by default. Set Workers for parallelism and
Queue for extra slots. The sum limits all accepted jobs through Check,
including running jobs and unclaimed results. MaxBytes defaults to
64 MiB across loops. Submit charges both limits before cloning the
function. Include referenced storage in the declared size. Worker stacks,
temporary arenas, route and scheduling metadata are separate.

A pool may serve several loop owners. Keep the allocator thread-safe
and use separate pools for independent sources of long waits. A job
inherits the caller's route, allocator and fate. It gets a child token
and a private temporary arena that is reset after each call. Never wait
for another job that needs the same saturated pool. Submit returns
InvalidJob for a missing function or loop or a negative size, QueueFull
at capacity, NoMemory on allocation failure and Closed after Close.

Stop submissions before Close. It drains admitted work and joins the
threads. To interrupt instead, cancel jobs and collect their results or
free the loops first. A call that ignores cancellation must return before
its storage can be reused. Free the pool after every result has been
checked or discarded. A plain loop starts no threads.

## One-shot timers

Loop.After takes a duration and returns an ordinary ID. TimerDone carries
a zero handle and count. A nonpositive duration is due on the next turn.
A token deadline that comes first or ties the timer gives DeadlineExceeded.
A stop observed before expiry gives Cancelled. Once a result is queued,
Cancel cannot change it. Wait rounds the nearest monotonic deadline up
to the driver's millisecond resolution and recomputes it after interruption.

## Protocol adapters

Operations submitted inside Advance are private children. Reserve room
for both parent and child in MaxOperations. Take the child result by ID
and call Check once. Only the outer completion appears in the public
batch. Again requests another turn after a transport pass. Use it only
when local work can continue. Retire every child before reporting the
parent result. RemoteAddr reads the numeric TCP peer without lookup and
IsEOF recognizes a TCP end of stream.

## Listener admission and private waits

AdoptListener owns one listener on a two-descriptor poll loop. It moves the
accepted descriptor into a TCPConn with the original TCP settings. Close on
the old listener stops admission. Free the Acceptor before the old listener.
Failed adoption leaves the listener with its owner.

A provider waiting exclusively for a child can call Loop.WaitFor from Advance.
The owner skips the provider until the child finishes. Stop still has to
interrupt outstanding work. Take and Check consume the result as usual.

### Detaching a TCP stream

TryDetach requires an idle connected stream with all completions checked.
It removes active readiness filters before releasing the slot. For IOCP it
uses runtime.Dup to obtain a new socket handle before closing the original.
The returned TCPConn uses the loop allocator. Keep that allocator alive.

### Datagram operations

ListenUDP and DialUDP use numeric endpoints. DialUDP sets a default peer
without exchanging packets. AdoptUDP transfers an idle net.UDPConn and its
socket options, including multicast memberships. Free the old wrapper.

ReadPacket and WritePacket use the existing read and write completion kinds.
Supply a separate Packet for every outstanding operation and keep its Data
and Control slices valid through Check. A receive sets Addr, Scope, Flags
and ControlBytes. A send takes a destination on a bound socket or the zero
Addr on a connected socket. An empty packet is a successful transfer.
A short send fails with its count. No unsent suffix is retried.

Readiness drivers share netfd message attempts. Linux io_uring posts a
one-shot readiness request when the first attempt would block. IOCP keeps
its WSAMSG and address lengths through the final completion. These calls
forward bytes without scanning or transforming payloads.

### Local sockets and IP packets

Use SocketPair for two connected handles, ConnectUnix for a local stream
or sequenced-packet connection, AdoptUnix for an idle net.UnixConn and
AdoptListener for a Unix listener. The original listener still controls
unlinking. TryDetachUnix requires an idle socket that can leave its driver.
CloseRead and CloseWrite affect only one direction.

ReadPacket and WritePacket also carry Unix control data. Include a payload
byte on streams. Set Path for an unconnected sender. On receive it borrows
storage in Packet through reuse. After Check, take responsibility for
all received descriptors or call net.CloseUnixRights on the control bytes.
Truncated control data and unchecked rights are discarded by the loop.
ListenIP requires a numeric local IP and a protocol number. The payload
and permission requirements follow the host. No SIMD loops were added.

### Resolver pool

Pool.Lookup accepts one Query for each net.Resolver operation. For example,
use Kind "NetIP", Network "ip4" and Name "example.org" and read Answer.NetIP
after Check. Keep the configuration and names alive and use a thread-safe
allocator. Answer.Free releases all returned fields. A failed submission
leaves the destination untouched. An unchecked result is freed during drain.

Dedicate a pool to resolution. Each active lookup occupies a worker through
its last exchange. It posts UDP or TCP commands to the submitting loop,
which needs a spare operation and connection. The 4096-byte window holds
a complete question or UDP reply. TCP replies are read in pieces. An
explicit resolver Dial runs on the worker. Equal queries have independent
lifetimes and do not coalesce. Drive or drain before Pool.Close.

Pool.Submit accepts an optional JobResult. Its Release method runs on the
loop owner at Check or drain after the worker retires. It must not block.
The adapters reuse the resolver and copy primitives without new SIMD loops.

### Dial and listen

Pool.Dial returns a connected TCP Handle through the destination at Check.
Give it a net.Dialer with the desired resolver, local address, deadlines,
control and keepalive settings. Zero delay starts a second family after
300 ms. A negative delay disables racing. Allow two connections and four
operation slots. Close losers before reporting the winner. Failure keeps
the first address error, including the platform errno when available.

Pool.Listen uses net.ListenConfig, returning a net.Listener at Check.
AdoptListener transfers admission. Keep the arguments and pool allocator
alive through the last use of the listener. As for Lookup, drive or drain
the loop before closing the pool. Numeric Loop.Connect and Loop.Listen
remain available without a pool. No byte or numeric scan was added.

JobControl extends JobResult with an owner-side interrupt, a transfer
count and a worker-side discard when cancellation overtakes success.
Discard retains the original slot, byte reservation and borrowed arguments.
Finish or drain controlled jobs before closing their pool.

Use TryPark and Unpark around waits for other work in the same pool.
TryPark refuses to commit the last worker to such a wait.

### Files

Pool.OpenFile and File borrow a worker for one os.File operation at a
time. Parallel ReadAt calls borrow independent storage. A held offset
or pending close reports Busy to other calls. Cancellation waits for
a running syscall to retire. N includes a partial write even on error.
An open which loses to cancellation closes the late descriptor.
A queued close can be cancelled before it reaches the worker. Check
IsOpen after consuming the result. FileInfo borrows the name until close.

### Filesystem adapters

ReadFile completes embed.FS directly. Use WithFile for optional file
interfaces on a worker and WalkDir for ordered visits. Keep callback
captures and file systems alive until Check. File.ReadDir bounds each
batch to 1 through 65536 entries. Submit arbitrary root, path and volume
operations to the same explicit pool. Unix Mapping uses syscall.Mmap
and Munmap and the runtime's synchronous msync on workers. An outstanding
View prevents unmap. Page faults may still block any code touching a view.

### Stream transfers

Pool.Read, Write and Copy adapt blocking streams and buffered I/O.
File.CopyTo and CopyFrom reserve a file until Check. A copy drains the
unwritten suffix before reading another chunk. The caller supplies one
nonempty buffer. Optional transfer methods can bypass that bound, so the
pump calls Read and Write directly. Stop callbacks run on the loop and
must not wait. Without one a borrowed blocking call must return on its own.

### Raw processes

Pool.StartProcess borrows the launch arguments through Check. Child owns
a live process and can hand off that obligation through Detach. A raw
Wait does not kill the process. Give SignalProcess separate capacity.
Use os/exec for automatic stream pumps, cancellation and wait delay.

### Event sources

Channel, OnCancel and ThreadDone share the loop's cancellation and
completion slots. PollDescriptors uses Linux syscall.Poll with a private
wake descriptor for the whole group. TestEvent covers registration,
rendezvous, reset, delivery, removal, slot reuse and network progress.

### Host services

Host reuses the bounded submission queue on an existing OS thread.
Pool provides CurrentUser, SystemCertPool, LoadLocation, Random and
WithLibrary. Each calls the existing platform implementation. The host
tests cover wrong-thread dispatch, callback reentry, teardown, side
effects, errors, account identity and release after a failed symbol user.

### Independent disposal

NewPoolWithCleanup adds a dedicated thread for late-result disposal.
The original operation owns the admission slot through Check. A blocked
regular worker can therefore depend on an earlier result being discarded.
TestAsyncLateDiscard in database/sql holds the last connection this way.

### Stream consumers

Pool.Consume and Produce cap each underlying transfer and charge the
declared retention. A caller supplies the codec, interrupt, optional flush
and close. Pool.Drain is a FIFO flush on a one-worker pool. TestConsumer
covers split records, compressed tar and PNG round trips, short writes,
logging and flush errors, template cancellation and unrelated TCP progress.
No byte loop was added. The codec and underlying stream move the data.

### Host dispatch

Poll uses caller-supplied batch storage. SetWake schedules the owner when
a coalesced notification arrives. NextTimeout reports queued work and timer
deadlines. Drive socket readiness every frame. TestEmbed covers native
deadlines, worker posts, bounded polling, target replacement and removal.

## Diagnostics

Loop.Path exposes the preselected driver or adapter by family. It is
allocation-free and has no wait. See the [host and operation matrix](../../ASYNC.md#platforms-863).

### Worker completion and wakeups

The final worker access publishes the job result with an atomic store.
The worker then signals only the owning loop. A lock on that loop lets
Free and host target changes wait for the worker's last notification.
Cancelled jobs requiring a discard return to the shared queue under its
lock. TestPoolSharedOwners checks delivery and teardown across four loops.

Workers wait on individual conditions under the pool lock. Submission
wakes one idle worker and closing wakes all remaining workers. Workers
and jobs each queue in arrival order. Only internal joins may group
successful wakeups. Cancellation and failed jobs still notify the owner.
TestPoolJoinCancellation checks removal of a queued sibling.

Linux loops without a deadline can submit and wait in one io_uring
enter call. One outstanding poll on the loop signal persists across
unrelated completions. It has a reserved identity outside the operation
indices. Drain its result and any cancellation packet before unmapping.
A full submission queue is flushed before adding another entry. Timed
waits continue polling both descriptors. TestRingWakeRearm posts repeated
wakes alongside a pending receive and cancels that receive.
