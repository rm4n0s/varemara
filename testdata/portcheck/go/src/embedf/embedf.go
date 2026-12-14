// Package embedf is the Go fixture of the tests of cmd/portcheck for a type that embeds a
// type of another package: it has the methods of that type, Close and Flush.
package embedf

import "embed/inner"

// Conn closes and flushes through the interface of another package.
type Conn struct {
	inner.Closer
}
