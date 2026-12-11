// Package fake is a Go package for the tests of cmd/portcheck: it has a
// name of every kind that the command looks at.
package fake

// Limit is a constant.
const Limit = 10

// Default is a variable.
var Default = New()

// A Buffer holds bytes.
type Buffer struct{ data []byte }

// New returns an empty buffer.
func New() *Buffer { return &Buffer{} }

// String returns the bytes as a string: new memory.
func (b *Buffer) String() string { return string(b.data) }

// Bytes returns a view of the bytes.
func (b *Buffer) Bytes() []byte { return b.data }

// Len returns the number of bytes.
func (b *Buffer) Len() int { return len(b.data) }

// Clone returns a copy of the buffer.
func (b *Buffer) Clone() *Buffer { return &Buffer{data: append([]byte(nil), b.data...)} }

func (b *Buffer) reset() { b.data = b.data[:0] }

// Join joins the parts.
func Join(parts ...string) string {
	s := ""
	for _, p := range parts {
		s += p
	}
	return s
}

// Repeat returns s, n times.
func Repeat(s string, n int) string {
	out := ""
	for range n {
		out += s
	}
	return out
}

// Fields splits s at its spaces.
func Fields(s string) []string { return []string{s} }

// Append appends s to dst.
func Append(dst []byte, s string) []byte { return append(dst, s...) }

// Index returns a table.
func Index(words []string) map[string]int {
	m := make(map[string]int, len(words))
	for i, w := range words {
		m[w] = i
	}
	return m
}

// A Reader reads from a buffer.
type Reader struct{ b *Buffer }

// Read reads into p.
func (r *Reader) Read(p []byte) (int, error) { return copy(p, r.b.data), nil }

// Name returns the name of the reader.
func (r *Reader) Name() string { return "reader" }

// A Writer writes to a buffer.
type Writer struct{ b *Buffer }

// Write writes p.
func (w *Writer) Write(p []byte) (int, error) {
	w.b.reset()
	w.b.data = append(w.b.data, p...)
	return len(p), nil
}

func lower() int { return Limit }
