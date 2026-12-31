package dwarf

// A TypeKind is what a Type is.
type TypeKind uint8

// The kinds of a Type.
const (
	_ TypeKind = iota
	// TypeBool is a truth value of Size bytes.
	TypeBool
	// TypeInt is a signed integer of Size bytes.
	TypeInt
	// TypeUint is an unsigned integer of Size bytes.
	TypeUint
	// TypeFloat is a float of Size bytes.
	TypeFloat
	// TypePointer is a pointer to Elem, or to nothing when Elem is nil.
	TypePointer
	// TypeStruct is a struct with Members.
	TypeStruct
	// TypeArray is Len elements of Elem.
	TypeArray
	// TypeTypedef is a type with a name of its own, which is Elem.
	TypeTypedef
	// TypeUnion is a C-layout union with overlapping members.
	TypeUnion
)

// A Type is the type of a variable, as a debugger shows it (SPEC §25.5). The
// same pointer stands for the same type: the section has one entry for it, and
// a type that holds itself through a pointer is a cycle of Types.
type Type struct {
	Kind TypeKind
	// Name is the type as the source writes it. A pointer and an array need
	// none: the debugger writes them.
	Name    string
	Size    int64
	Elem    *Type
	Len     int64
	Members []Member
}

// A Member is a field of a struct, at its offset.
type Member struct {
	Name string
	Type *Type
	Off  int64
}

// collectTypes returns every type that the variables of the functions have or
// reach, each once, in the order in which they are first met: the same order
// for the same program.
func collectTypes(funcs []Func) []*Type {
	var list []*Type
	seen := map[*Type]bool{}
	var walk func(t *Type)
	walk = func(t *Type) {
		if t == nil || seen[t] {
			return
		}
		seen[t] = true
		list = append(list, t)
		walk(t.Elem)
		for _, m := range t.Members {
			walk(m.Type)
		}
	}
	for _, f := range funcs {
		for _, v := range f.Vars {
			walk(v.Type)
		}
	}
	return list
}

// appendTypes appends the entries of the types, and sets where each one stands.
func appendTypes(b []byte, types []*Type, offs map[*Type]uint32) []byte {
	for _, t := range types {
		offs[t] = uint32(len(b))
		b = appendType(b, t, offs)
	}
	return b
}

// appendType appends the entry of t, and for a struct and an array the
// entries inside it. offs has where the entry of each type stands, from the
// start of the unit: the entries that are not written yet have 0, which is
// what the first of the two passes sees (the length of an entry does not
// depend on it).
func appendType(b []byte, t *Type, offs map[*Type]uint32) []byte {
	ref := func(t *Type) []byte { return appendU32(nil, offs[t]) }
	switch t.Kind {
	case TypeBool, TypeInt, TypeUint, TypeFloat:
		enc := byte(dwAteSigned)
		switch t.Kind {
		case TypeBool:
			enc = dwAteBoolean
		case TypeUint:
			enc = dwAteUnsigned
		case TypeFloat:
			enc = dwAteFloat
		}
		b = appendULEB(b, abbrevBase)
		b = appendString(b, t.Name)
		return append(b, enc, byte(t.Size))
	case TypePointer:
		if t.Elem == nil {
			b = appendULEB(b, abbrevPointerVoid)
			return append(b, byte(t.Size))
		}
		b = appendULEB(b, abbrevPointer)
		b = append(b, byte(t.Size))
		return append(b, ref(t.Elem)...)
	case TypeStruct, TypeUnion:
		if len(t.Members) == 0 {
			b = appendULEB(b, abbrevStructEmpty)
			b = appendString(b, t.Name)
			return appendULEB(b, uint64(t.Size))
		}
		code := uint64(abbrevStruct)
		if t.Kind == TypeUnion {
			code = abbrevUnion
		}
		b = appendULEB(b, code)
		b = appendString(b, t.Name)
		b = appendULEB(b, uint64(t.Size))
		for _, m := range t.Members {
			b = appendULEB(b, abbrevMember)
			b = appendString(b, m.Name)
			b = append(b, ref(m.Type)...)
			b = appendULEB(b, uint64(m.Off))
		}
		return append(b, 0)
	case TypeArray:
		b = appendULEB(b, abbrevArray)
		b = append(b, ref(t.Elem)...)
		b = appendULEB(b, abbrevSubrange)
		b = appendULEB(b, uint64(t.Len))
		return append(b, 0)
	}
	// A TypeTypedef.
	b = appendULEB(b, abbrevTypedef)
	b = appendString(b, t.Name)
	return append(b, ref(t.Elem)...)
}
