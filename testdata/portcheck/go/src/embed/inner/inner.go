// Package inner is the other package of the Go fixture of the embedding tests of
// cmd/portcheck: an interface with another interface in it.
package inner

// Flusher flushes.
type Flusher interface {
	Flush()
}

// Closer closes, and through Flusher it flushes.
type Closer interface {
	Flusher
	Close()
}
