package native

import (
	stdelf "debug/elf"
	"encoding/binary"
	"math"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/check/elf"
)

// TagNotLinked is the tag of the error for an object file with a relocation
// that no shape has.
const TagNotLinked = "NotLinked"

// Image is a program with the address of every name. That of an executable is in
// the file. An object file is linked here, in memory: every section and every
// name that it leaves open gets a place of its own, and every place that the
// linker fills in is filled in. So a use of a name is in both cases the address
// of that name, and a wrong one is another number.
type Image struct {
	File  *elf.File
	names map[string]uint64
	bytes map[*elf.Section][]byte
	base  map[*elf.Section]uint64
	other map[string][]byte
}

// With is the same program with other bytes for one name, for the tests with
// wrong code.
func (m *Image) With(name string, code []byte) *Image {
	other := *m
	other.other = map[string][]byte{name: code}
	return &other
}

// NewImage links an object file, or takes an executable as it is.
func NewImage(f *elf.File) (*Image, error) {
	m := &Image{File: f, names: map[string]uint64{}, bytes: map[*elf.Section][]byte{}, base: map[*elf.Section]uint64{}}
	next := uint64(0x400000)
	place := func(size, align uint64) uint64 {
		align = max(align, 1)
		next = (next + align - 1) / align * align
		at := next
		next += size + 64 // so that the end of one is not the start of the next
		return at
	}
	for _, s := range f.Sections {
		m.bytes[s], m.base[s] = s.Bytes, s.Addr
		if f.Object && s.Flags&stdelf.SHF_ALLOC != 0 {
			m.base[s] = place(s.Size, s.Align)
		}
	}
	for _, s := range f.Symbols {
		if s.Kind == stdelf.STT_FILE || s.Name == "" {
			continue
		}
		at := s.Value
		switch {
		case !s.Defined:
			at = place(16, 16)
		case f.Object && s.Section != nil:
			at += m.base[s.Section]
		}
		if have := f.Symbol(s.Name); have == s {
			m.names[s.Name] = at
		}
	}
	if !f.Object {
		return m, nil
	}
	for _, s := range f.Sections {
		if len(s.Relocs) == 0 || s.Flags&stdelf.SHF_ALLOC == 0 {
			continue
		}
		if err := m.fill(s); err != nil {
			return nil, err
		}
	}
	return m, nil
}

// fill fills in what a linker fills in in the section.
func (m *Image) fill(s *elf.Section) error {
	code := append([]byte{}, s.Bytes...)
	m.bytes[s] = code
	for _, r := range s.Relocs {
		to, ok := m.names[r.Symbol.Name]
		if !ok && r.Symbol.Kind == stdelf.STT_SECTION {
			to, ok = m.base[r.Symbol.Section], true
		}
		v := int64(to) + r.Addend
		size := 4
		fits := false
		switch r.Type {
		case stdelf.R_X86_64_64:
			size, fits = 8, true
		case stdelf.R_X86_64_PC32, stdelf.R_X86_64_PLT32:
			v -= int64(m.base[s] + r.Offset)
			fits = v >= math.MinInt32 && v <= math.MaxInt32
		case stdelf.R_X86_64_32:
			fits = v >= 0 && v <= math.MaxUint32
		case stdelf.R_X86_64_32S:
			fits = v >= math.MinInt32 && v <= math.MaxInt32
		}
		if !ok || !fits || r.Offset+uint64(size) > uint64(len(code)) {
			return errors.New(TagNotLinked, "a relocation is of a kind that no shape has, or leads nowhere",
				"section", s.Name, "offset", r.Offset, "type", r.Type.String(), "symbol", r.Symbol.Name)
		}
		if size == 8 {
			binary.LittleEndian.PutUint64(code[r.Offset:], uint64(v))
		} else {
			binary.LittleEndian.PutUint32(code[r.Offset:], uint32(v))
		}
	}
	return nil
}

// Address is where the name lies.
func (m *Image) Address(name string) (uint64, bool) {
	at, ok := m.names[name]
	return at, ok
}

// Bytes are the bytes of what a name stands for, linked.
func (m *Image) Bytes(name string) ([]byte, bool) {
	if b, ok := m.other[name]; ok {
		return b, true
	}
	s := m.File.Symbol(name)
	if s == nil || s.Section == nil {
		return nil, false
	}
	b := m.bytes[s.Section]
	at := s.Value - s.Section.Addr
	if b == nil || s.Value < s.Section.Addr || at > uint64(len(b)) || s.Size > uint64(len(b))-at {
		return nil, false
	}
	return b[at : at+s.Size], true
}
