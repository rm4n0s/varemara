# io/async

Varemara's own completion loop (SPEC §17.6). Step 72.2 supplies the queue.
The loop has no worker threads. Keep one owner for every call except Wake.
Wake can coalesce and survives a signal just before Wait. Poll never sleeps.
Collect into a nonempty slice and call Check once on each entry before
overwriting it. A copy of an entry shares the same right to consume it.

## Memory

New allocates from its last argument, by default context.allocator. Keep
that allocator alive and stop all callers of Wake before Free. Free discards
unclaimed results, including those handed to callers but still unchecked.
Handles, IDs and completions expire with the loop.

Zero settings select 256 connections, 1024 ordinary operations and 4096
bytes per buffer. The limits are 2^20 connections, 2^20 operations and
1 GiB per buffer. An ordinary operation occupies a slot until Check.
There is separate space for a close per handle. Wake uses no slot.

## Errors and their tags

New rejects out-of-range settings with InvalidConfig and reports allocation
failure with NoMemory. Poll and Wait reject an empty destination with
EmptyBatch. Wait failures leave pending operations intact. Check propagates
the operation error or reports Consumed for a missing or spent result.
An invalid handle or a full queue rejects submission with InvalidHandle
or QueueFull and creates no result.

## Outcomes

### Outcomes

| Function | Outcome | Values |
|---|---|---|

### Grows nothing

| Function | Calls | Why |
|---|---|---|
| `Loop.Wake` | `runtime.Wake` | signals the owner without transferring data |
| `Loop.Wait` | `runtime.Wait` | waits on the loop's own state |

## SIMD

No numeric or byte kernels. Collection follows a ring of operation IDs.

## Tests

The tests use a scripted driver, a logical clock, a thread signalling Wake
and allocation failure at every construction site.
