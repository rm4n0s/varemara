package source

import (
	"fmt"
	"sort"
)

// Pos is a position in a Set: a compact value that a Set turns into a file
// name, a line and a column. The zero value, NoPos, is no position.
type Pos int32

// NoPos is the position of something that has none.
const NoPos Pos = 0

// IsValid reports whether p is a position.
func (p Pos) IsValid() bool { return p != NoPos }

// Position is a position as people read it. Line and Col start at 1; Col
// counts bytes.
type Position struct {
	File string
	Line int
	Col  int
}

// IsValid reports whether the position has a line.
func (p Position) IsValid() bool { return p.Line > 0 }

// String returns "file:line:col", or "-" for no position.
func (p Position) String() string {
	if !p.IsValid() {
		return "-"
	}
	return fmt.Sprintf("%s:%d:%d", p.File, p.Line, p.Col)
}

// Set holds the files of one compilation and gives each a range of
// positions.
type Set struct {
	files []*File
	next  int // base of the next file
}

// NewSet returns an empty set.
func NewSet() *Set { return &Set{} }

// Add puts f into the set and returns it. A file is added to one set, once.
func (s *Set) Add(f *File) *File {
	f.base = s.next
	// One more than the size, so that the position after the last byte
	// (the end of the file) belongs to this file.
	s.next += len(f.Content) + 1
	s.files = append(s.files, f)
	return f
}

// Files returns the files of the set in the order they were added.
func (s *Set) Files() []*File { return s.files }

// Renamed returns a set with the same files under other names: name gives the
// name of each. A position of s is the same place in it.
func (s *Set) Renamed(name func(string) string) *Set {
	out := &Set{next: s.next, files: make([]*File, len(s.files))}
	for i, f := range s.files {
		out.files[i] = &File{Name: name(f.Name), Content: f.Content, base: f.base}
	}
	return out
}

// File returns the file that p lies in, or nil.
func (s *Set) File(p Pos) *File {
	if !p.IsValid() {
		return nil
	}
	offset := int(p) - 1
	i := sort.Search(len(s.files), func(i int) bool { return s.files[i].base > offset }) - 1
	if i < 0 {
		return nil
	}
	f := s.files[i]
	if offset > f.base+len(f.Content) {
		return nil
	}
	return f
}

// Offset returns the offset of p in its file, or -1.
func (s *Set) Offset(p Pos) int {
	f := s.File(p)
	if f == nil {
		return -1
	}
	return int(p) - 1 - f.base
}

// Position turns p into a file name, a line and a column. It returns the
// zero Position for NoPos and for a position outside every file.
func (s *Set) Position(p Pos) Position {
	f := s.File(p)
	if f == nil {
		return Position{}
	}
	line, col := f.position(int(p) - 1 - f.base)
	return Position{File: f.Name, Line: line, Col: col}
}
