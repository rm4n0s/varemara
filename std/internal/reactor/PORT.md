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
