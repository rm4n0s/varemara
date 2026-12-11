# `fake`, ported

Source: the Go package `fake` of the tests of `cmd/portcheck`.

## Left out

- `Buffer.Clone`: a buffer is copied with `clone`.
- `Reader`: reading comes with a later step.
- `Writer`, with `Writer.Write`: writing comes with a later step.

## Memory

- `Buffer.String`, `Join` and `Index` allocate.
- `Buffer.Bytes` does not allocate: it is a view of the buffer.
