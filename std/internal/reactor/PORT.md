# internal/reactor

Varemara's own storage for the loop in SPEC §17.6. A slot key belongs to a
single live table and a single generation. Only the owner thread changes
the free list. The table must stay at a fixed address.

## Memory

Init takes one allocation. Free returns it to the same allocator. Release
invalidates a key before the slot can be reused.

## SIMD

The free list links slots by index. No byte or numeric kernel is involved.

## Tests

TestSlots fills two tables, crosses their keys, frees a slot twice and
checks that the replacement survives a stale release.

## Outcomes

### Outcomes

| Function | Outcome | Values |
|---|---|---|

### Grows nothing

| Function | Calls | Why |
|---|---|---|
| `Signal.Open` | `runtime.Pipe`, `runtime.WakeFD` | creates private synchronization storage |
| `Signal.Wake` | `runtime.FileWrite` | posts one private wake word, coalescing further notifications |
| `Signal.TakeLoop` | `runtime.FileRead` | acknowledges a wake without transferring application data |
| `Signal.Close` | `runtime.FileClose` | releases the private signal descriptors |
| `Set.Open` | `runtime.EpollCreate`, `runtime.Kqueue` | creates a private readiness set |
| `Set.Change` | `runtime.EpollCtl`, `runtime.KqueueChange` | registers or removes interest in a descriptor |
| `Set.Wait` | `runtime.EpollWait`, `runtime.KqueueWait` | observes readiness only |
| `Set.Close` | `runtime.FileClose` | releases the private readiness descriptor |
| `Set.Event` | `runtime.KqueueID` | reads a registration identity from an event |

SetWake borrows a nonblocking host queue target until replacement. Signal
coalesces repeated posts and releases its mutex before notifying the host.
Removal waits for outstanding calls. See io/async TestEmbedWorker.

A loop uses Arm before sleeping and Disarm after the wait. WakeLoop and
WakeJob can then keep a wake in memory while the owner is active. Only
a wake exclusively from workers can skip checking posted cancellations.
TestWorkerWake checks both orders of sleeping and posting, coalescing and
a cancellation mixed with worker completions.

Signal uses one nonblocking eventfd on Linux when available. It uses
eight-byte messages on both the eventfd and the pipe fallback. Join
counts jobs atomically in memory. Its caller decides when to signal.
