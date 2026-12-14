// Package embed is the Go fixture of the embedding tests of cmd/portcheck: types
// that get methods through embedded fields.
package embed

import "embed/inner"

// Reader reads.
type Reader struct{}

// Read reads.
func (*Reader) Read(p []byte) int { return len(p) }

// Reset resets, as the Reset of Writer does.
func (*Reader) Reset() {}

// Writer writes.
type Writer struct{}

// Write writes.
func (*Writer) Write(p []byte) int { return len(p) }

// Reset resets, as the Reset of Reader does.
func (*Writer) Reset() {}

// ReadWriter has the methods of both, and no Reset: two of one depth are no method.
type ReadWriter struct {
	*Reader
	*Writer
}

// Header has a method.
type Header struct{ Name string }

// Describe describes.
func (Header) Describe() int { return 0 }

// Conn has the methods of a type of this package, of an interface of another package
// (with the one it embeds), and of one that is not exported.
type Conn struct {
	Header
	inner.Closer
	hidden
}

type hidden struct{}

// Ping is promoted to Conn.
func (hidden) Ping() {}

func (hidden) quiet() {}

// Shadow has a Read of its own, which hides the one of Reader.
type Shadow struct{ Reader }

// Read reads.
func (*Shadow) Read(p []byte) int { return 0 }

// Deep has the methods of ReadWriter, which it has from Reader and Writer.
type Deep struct{ ReadWriter }
