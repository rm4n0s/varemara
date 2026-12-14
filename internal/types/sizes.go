package types

// WordSize is the size of a pointer in bytes on the targets of this
// version (SPEC P25).
const WordSize = 8

// Sizeof returns the number of bytes that a value of type t takes, its
// padding included: what unsafe.Sizeof gives. The layouts are those of
// SPEC §21 and, for a struct, those of C, so that the lowered form, both
// backends and C code agree with it.
func Sizeof(t Type) int64 {
	return (&sizes{}).sizeof(t)
}

// Alignof returns the number that the address of a value of type t is a
// multiple of: what unsafe.Alignof gives.
func Alignof(t Type) int64 {
	return (&sizes{}).alignof(t)
}

// Offsetsof returns where each field of the struct type starts in a
// value of it: what unsafe.Offsetof gives.
func Offsetsof(s *Struct) []int64 {
	return (&sizes{}).offsetsof(s)
}

// sizes works out sizes. It remembers the named types it is inside, so
// that a type that holds itself by value, a mistake that the checker has
// reported, ends.
type sizes struct {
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
		return basicSize(u.kind)
	case *Pointer, *Map:
		return WordSize
	case *Slice:
		return 3 * WordSize // data, len, cap
	case *Dynamic:
		return 5 * WordSize // data, len, cap and the allocator, an interface
	case *Interface, *Signature:
		return 2 * WordSize // tab and data; code and env
	case *Array:
		if u.len <= 0 {
			return 0
		}
		return u.len * s.sizeof(u.elem)
	case *Vector:
		return int64(u.size())
	case *Mask:
		return int64(u.bits / 8 * u.n)
	case *Struct:
		offsets := s.offsetsof(u)
		n := len(offsets)
		if n == 0 {
			return 0
		}
		return roundUp(offsets[n-1]+s.sizeof(u.fields[n-1].typ), s.alignof(u))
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
			return WordSize
		case Complex64:
			return 4 // two float32
		case Complex128, UntypedComplex:
			return 8 // two float64
		}
		return max(basicSize(u.kind), 1)
	case *Pointer, *Map, *Slice, *Dynamic, *Interface, *Signature:
		return WordSize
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
	var offset int64
	for i, f := range u.fields {
		if !u.packed {
			offset = roundUp(offset, s.alignof(f.typ))
		}
		offsets[i] = offset
		offset += s.sizeof(f.typ)
	}
	return offsets
}

// basicSize returns the size of a predeclared type. A constant without a
// type has the size of its default type.
func basicSize(kind BasicKind) int64 {
	switch kind {
	case Bool, UntypedBool, Int8, Uint8:
		return 1
	case Int16, Uint16:
		return 2
	case Int32, Uint32, Float32, UntypedRune:
		return 4
	case Int, Int64, Uint, Uint64, Uintptr, Float64, UntypedInt, UntypedFloat, Complex64:
		return 8
	case Complex128, UntypedComplex:
		return 16
	case String, UntypedString, Route:
		return 2 * WordSize // data and len
	case Error, Tag, Place, UnsafePointer, UntypedNil:
		return WordSize
	}
	return 0
}

func roundUp(n, align int64) int64 {
	return (n + align - 1) / align * align
}
