package source

import (
	"os"
	"sort"
	"unicode/utf8"

	"github.com/rm4n0s/errors"
)

// File is one source file: its name and its bytes.
type File struct {
	Name    string
	Content []byte

	base  int   // offset of the file's first byte in its Set
	lines []int // offsets of the starts of the lines, built on first use
}

// Base returns the offset of the file's first byte in the Set it was added
// to. A file that is in no Set has base 0.
func (f *File) Base() int { return f.base }

// Size returns the number of bytes of the file.
func (f *File) Size() int { return len(f.Content) }

// Pos returns the position of the byte at offset in the file. An offset
// outside the file is clamped to its start or its end.
func (f *File) Pos(offset int) Pos {
	if offset < 0 {
		offset = 0
	}
	if offset > len(f.Content) {
		offset = len(f.Content)
	}
	return Pos(f.base + offset + 1)
}

// Line returns the number of the line that p lies on, starting at 1. A
// position outside the file is clamped to its first or last line.
func (f *File) Line(p Pos) int {
	offset := int(p) - 1 - f.base
	if offset < 0 {
		offset = 0
	}
	if offset > len(f.Content) {
		offset = len(f.Content)
	}
	line, _ := f.position(offset)
	return line
}

// Column returns the column of p in its line, counted in bytes from 1. A
// position outside the file is clamped to its start or its end.
func (f *File) Column(p Pos) int {
	offset := int(p) - 1 - f.base
	if offset < 0 {
		offset = 0
	}
	if offset > len(f.Content) {
		offset = len(f.Content)
	}
	_, col := f.position(offset)
	return col
}

// lineStarts returns the offsets at which the lines of the file start.
func (f *File) lineStarts() []int {
	if f.lines == nil {
		f.lines = []int{0}
		for i, b := range f.Content {
			if b == '\n' {
				f.lines = append(f.lines, i+1)
			}
		}
	}
	return f.lines
}

// position returns the line and column of offset, both starting at 1. A
// column counts bytes.
func (f *File) position(offset int) (line, col int) {
	starts := f.lineStarts()
	i := sort.Search(len(starts), func(i int) bool { return starts[i] > offset }) - 1
	return i + 1, offset - starts[i] + 1
}

// ReadFile reads the file name. It fails with the tag SourceReadFailed when
// the file cannot be read and with SourceNotUTF8 when it is not valid UTF-8.
func ReadFile(name string) (*File, error) {
	content, err := os.ReadFile(name)
	if err != nil {
		return nil, errors.NewErr(TagSourceReadFailed, err).SetMetadata("file", name)
	}
	if !utf8.Valid(content) {
		return nil, errors.New(TagSourceNotUTF8, "source file is not valid UTF-8", "file", name)
	}
	return &File{Name: name, Content: content}, nil
}

const (
	// TagSourceReadFailed is the tag of the error that ReadFile returns when
	// the file cannot be read.
	TagSourceReadFailed = "SourceReadFailed"
	// TagSourceNotUTF8 is the tag of the error that ReadFile returns when
	// the file is not valid UTF-8.
	TagSourceNotUTF8 = "SourceNotUTF8"
)
