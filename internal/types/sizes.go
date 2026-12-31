package types

import "github.com/rm4n0s/varemara/internal/source"

// Sizes says how large the values of a target are (SPEC §21): everything
// follows from the size of a word. A Sizes without one is that of a word of 64
// bits.
type Sizes struct {
	WordSize int64 // the bytes of a pointer, of an int, a uint and a uintptr
}

// The two words that a target can have.
var (
	Sizes64 = Sizes{WordSize: 8}
	Sizes32 = Sizes{WordSize: 4} // WebAssembly (SPEC §23.1)
)

// Word returns the number of bytes of a word.
func (z Sizes) Word() int64 {
	if z.WordSize == 0 {
		return Sizes64.WordSize
	}
	return z.WordSize
}

// MaxSize returns the number of bytes of the largest type (SPEC §5). For a word
// of 64 bits it is the limit that Go has. For one of 32 bits it is the largest
// int: the size of a value and the distance of two places in it are numbers of the
// type int there, and C knows no larger object.
func (z Sizes) MaxSize() int64 {
	if z.Word() == Sizes32.WordSize {
		return 1<<31 - 1
	}
	return 1 << 50
}

// Sizeof returns the number of bytes that a value of type t takes, its
// padding included: what unsafe.Sizeof gives. The layouts are those of
// SPEC §21 and, for a struct, those of C, so that the lowered form, both
// backends and C code agree with it. A type that is too large
// for a program, which the checker reports, has a size above MaxSize().
func (z Sizes) Sizeof(t Type) int64 {
	return (&sizes{word: z.Word()}).sizeof(t)
}

// Alignof returns the number that the address of a value of type t is a
// multiple of: what unsafe.Alignof gives.
func (z Sizes) Alignof(t Type) int64 {
	return (&sizes{word: z.Word()}).alignof(t)
}

// Offsetsof returns where each field of the struct type starts in a
// value of it: what unsafe.Offsetof gives.
func (z Sizes) Offsetsof(s *Struct) []int64 {
	return (&sizes{word: z.Word()}).offsetsof(s)
}

// sizes works out sizes. It remembers the named types it is inside, so
// that a type that holds itself by value, a mistake that the checker has
// reported, ends.
type sizes struct {
	word   int64
	inside []*Named
}

func (s *sizes) enter(t Type) bool {
	n, ok := t.(*Named)
	if !ok {
		return true
	}
	for _, in := range s.inside {
		if in == n {
			return false
		}
	}
	s.inside = append(s.inside, n)
	return true
}

func (s *sizes) leave(t Type) {
	if _, ok := t.(*Named); ok {
		s.inside = s.inside[:len(s.inside)-1]
	}
}

func (s *sizes) sizeof(t Type) int64 {
	if !s.enter(t) {
		return 0
	}
	defer s.leave(t)
	switch u := t.Underlying().(type) {
	case *Basic:
		return s.basicSize(u.kind)
	case *Pointer, *Map:
		return s.word
	case *Slice:
		return 3 * s.word // data, len, cap
	case *Dynamic:
		return 5 * s.word // data, len, cap and the allocator, an interface
	case *Interface, *Signature:
		return 2 * s.word // tab and data; code and env
	case *Array:
		if u.len <= 0 {
			return 0
		}
		elem := s.sizeof(u.elem)
		if elem > 0 && u.len > s.most()/elem {
			return s.most() + 1
		}
		return u.len * elem
	case *Vector:
		return int64(u.size())
	case *Mask:
		return int64(u.bits / 8 * u.n)
	case *Struct:
		return min(roundUp(s.layout(u, nil), s.alignof(u)), s.most()+1)
	}
	return 0
}

func (s *sizes) alignof(t Type) int64 {
	if !s.enter(t) {
		return 1
	}
	defer s.leave(t)
	switch u := t.Underlying().(type) {
	case *Basic:
		switch u.kind {
		case String, UntypedString, Route:
			return s.word
		case Complex64:
			return 4 // two float32
		case Complex128, UntypedComplex:
			return 8 // two float64
		}
		return max(s.basicSize(u.kind), 1)
	case *Pointer, *Map, *Slice, *Dynamic, *Interface, *Signature:
		return s.word
	case *Array:
		return s.alignof(u.elem)
	case *Vector, *Mask:
		return s.sizeof(u) // SPEC §5.4: its address is a multiple of its size
	case *Struct:
		align := int64(1)
		if u.packed {
			return align
		}
		for _, f := range u.fields {
			align = max(align, s.alignof(f.typ))
		}
		return align
	}
	return 1
}

func (s *sizes) offsetsof(u *Struct) []int64 {
	offsets := make([]int64, len(u.fields))
	s.layout(u, offsets)
	return offsets
}

// layout writes where each field starts into offsets, unless that is nil, and
// returns where the last one ends.
func (s *sizes) layout(u *Struct, offsets []int64) int64 {
	if u.union {
		clear(offsets)
		var size int64
		for _, field := range u.fields {
			size = max(size, s.sizeof(field.typ))
		}
		return size
	}
	var offset int64
	for i, f := range u.fields {
		if !u.packed {
			offset = roundUp(offset, s.alignof(f.typ))
		}
		if offsets != nil {
			offsets[i] = offset
		}
		offset = min(offset+s.sizeof(f.typ), s.most()+1)
	}
	return offset
}

// checkSize reports the type t, which the source writes at pos, when it is larger
// than the largest one of the target. A part of it that is too large itself is
// reported where the source writes that one.
func (check *Checker) checkSize(pos source.Pos, t Type) {
	z := check.conf.Sizes
	if z.Sizeof(t) <= z.MaxSize() {
		return
	}
	switch t := t.(type) {
	case *Array:
		if z.Sizeof(t.elem) > z.MaxSize() {
			return
		}
	case *Struct:
		for _, f := range t.fields {
			if z.Sizeof(f.typ) > z.MaxSize() {
				return
			}
		}
	}
	check.errorf(pos, "type %s is larger than the address space", t)
}

// basicSize returns the size of a predeclared type. A constant without a
// type has the size of its default type.
func (s *sizes) basicSize(kind BasicKind) int64 {
	switch kind {
	case Bool, UntypedBool, Int8, Uint8:
		return 1
	case Int16, Uint16:
		return 2
	case Int32, Uint32, Float32, UntypedRune:
		return 4
	case Int64, Uint64, Float64, UntypedFloat, Complex64:
		return 8
	case Complex128, UntypedComplex:
		return 16
	case String, UntypedString, Route:
		return 2 * s.word // data and len
	case Int, Uint, Uintptr, UntypedInt, Error, Tag, Place, UnsafePointer, UntypedNil:
		return s.word
	}
	return 0
}

// most returns the size of the largest type. One byte more stands for every size
// above it: no size, no distance of a field and no sum of a few of them comes near the
// end of an int64.
func (s *sizes) most() int64 { return Sizes{WordSize: s.word}.MaxSize() }

func roundUp(n, align int64) int64 {
	return (n + align - 1) / align * align
}
