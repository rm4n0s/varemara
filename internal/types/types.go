package types

import (
	"strconv"
	"strings"
)

// A Type is a type of the language.
type Type interface {
	// Underlying returns the type without its name: the type itself for
	// every type but a Named one.
	Underlying() Type
	// String writes the type as the source writes it.
	String() string
}

// A BasicKind says which predeclared type a Basic is.
type BasicKind int

// The kinds of Basic types.
const (
	Invalid BasicKind = iota // the type of something that has a mistake

	Bool
	Int
	Int8
	Int16
	Int32
	Int64
	Uint
	Uint8
	Uint16
	Uint32
	Uint64
	Uintptr
	Float32
	Float64
	Complex64
	Complex128
	String

	// The types of constants that have no type yet.
	UntypedBool
	UntypedInt
	UntypedRune
	UntypedFloat
	UntypedComplex
	UntypedString
	UntypedNil

	// The types of SPEC §8 and §9. They are used from milestone M7 on.
	Error
	Tag
	Route
	Place

	// The type Pointer of the package unsafe (SPEC §14.4).
	UnsafePointer

	// Aliases.
	Byte = Uint8
	Rune = Int32
)

// A BasicInfo is a set of flags that describe a Basic type.
type BasicInfo int

// The properties of Basic types.
const (
	IsBoolean BasicInfo = 1 << iota
	IsInteger
	IsUnsigned
	IsFloat
	IsComplex
	IsString
	IsUntyped

	IsOrdered   = IsInteger | IsFloat | IsString
	IsNumeric   = IsInteger | IsFloat | IsComplex
	IsConstType = IsBoolean | IsNumeric | IsString
)

// A Basic is a predeclared type.
type Basic struct {
	kind BasicKind
	info BasicInfo
	name string
}

// Kind returns the kind of b.
func (b *Basic) Kind() BasicKind { return b.kind }

// Info returns the properties of b.
func (b *Basic) Info() BasicInfo { return b.info }

// Name returns the name of b.
func (b *Basic) Name() string { return b.name }

// Underlying returns b.
func (b *Basic) Underlying() Type { return b }

// String returns the name of b.
func (b *Basic) String() string { return b.name }

// Typ holds the predeclared types, indexed by their kind.
var Typ = [...]*Basic{
	Invalid: {Invalid, 0, "invalid type"},

	Bool:       {Bool, IsBoolean, "bool"},
	Int:        {Int, IsInteger, "int"},
	Int8:       {Int8, IsInteger, "int8"},
	Int16:      {Int16, IsInteger, "int16"},
	Int32:      {Int32, IsInteger, "int32"},
	Int64:      {Int64, IsInteger, "int64"},
	Uint:       {Uint, IsInteger | IsUnsigned, "uint"},
	Uint8:      {Uint8, IsInteger | IsUnsigned, "uint8"},
	Uint16:     {Uint16, IsInteger | IsUnsigned, "uint16"},
	Uint32:     {Uint32, IsInteger | IsUnsigned, "uint32"},
	Uint64:     {Uint64, IsInteger | IsUnsigned, "uint64"},
	Uintptr:    {Uintptr, IsInteger | IsUnsigned, "uintptr"},
	Float32:    {Float32, IsFloat, "float32"},
	Float64:    {Float64, IsFloat, "float64"},
	Complex64:  {Complex64, IsComplex, "complex64"},
	Complex128: {Complex128, IsComplex, "complex128"},
	String:     {String, IsString, "string"},

	UntypedBool:    {UntypedBool, IsBoolean | IsUntyped, "untyped bool"},
	UntypedInt:     {UntypedInt, IsInteger | IsUntyped, "untyped int"},
	UntypedRune:    {UntypedRune, IsInteger | IsUntyped, "untyped rune"},
	UntypedFloat:   {UntypedFloat, IsFloat | IsUntyped, "untyped float"},
	UntypedComplex: {UntypedComplex, IsComplex | IsUntyped, "untyped complex"},
	UntypedString:  {UntypedString, IsString | IsUntyped, "untyped string"},
	UntypedNil:     {UntypedNil, IsUntyped, "untyped nil"},

	Error: {Error, 0, "error"},
	Tag:   {Tag, 0, "tag"},
	Route: {Route, IsString, "route"},
	Place: {Place, 0, "place"},

	UnsafePointer: {UnsafePointer, 0, "unsafe.Pointer"},
}

// byteType and runeType are the types of the names byte and rune: they are
// identical to uint8 and int32 and keep their own name for messages.
var (
	byteType = &Basic{Byte, IsInteger | IsUnsigned, "byte"}
	runeType = &Basic{Rune, IsInteger, "rune"}
)

// A Named is a type that a type declaration gave a name.
type Named struct {
	obj        *TypeName
	rhs        Type // the type the declaration names, which may be a Named one; nil while it is being resolved
	underlying Type // the underlying type, worked out from rhs when first asked for
	methods    []*Func
	valid      typeValidity
	inst       *TypeInstance // for an instance of a generic type: its type arguments
	lazy       func()        // for an instance: makes its methods, at the first call of allMethods
}

// allMethods returns the methods of t. An instance of a generic type gets
// its methods at the first call.
func (t *Named) allMethods() []*Func {
	if f := t.lazy; f != nil {
		t.lazy = nil
		f()
	}
	return t.methods
}

// A typeValidity says whether a named type was found to contain itself.
type typeValidity uint8

const (
	typeUnchecked typeValidity = iota
	typeValid
	typeInvalid
)

// NewNamed returns the named type of obj with the given underlying type,
// which may be nil and set later, and sets it as the type of obj.
func NewNamed(obj *TypeName, underlying Type) *Named {
	t := &Named{obj: obj, rhs: underlying}
	if obj.typ == nil {
		obj.typ = t
	}
	return t
}

// Obj returns the name of t.
func (t *Named) Obj() *TypeName { return t.obj }

// Underlying returns the type that t was declared as, never a Named one.
// It is the invalid type while the declaration is being resolved.
func (t *Named) Underlying() Type {
	if t.underlying != nil {
		return t.underlying
	}
	// Follow the names: "type A B; type B int" gives A the type int. A
	// chain that comes back to itself has no underlying type; the checker
	// reports it as a recursive type.
	seen := []*Named{t}
	for u := t.rhs; ; {
		switch n := u.(type) {
		case nil:
			return Typ[Invalid] // a declaration that is not resolved yet
		case *Named:
			if n.underlying != nil {
				t.underlying = n.underlying
				return t.underlying
			}
			for _, s := range seen {
				if s == n {
					return Typ[Invalid]
				}
			}
			seen = append(seen, n)
			u = n.rhs
		default:
			t.underlying = u
			return u
		}
	}
}

// SetUnderlying sets the type that t names.
func (t *Named) SetUnderlying(u Type) { t.rhs, t.underlying = u, nil }

// NumMethods returns the number of methods declared for t.
func (t *Named) NumMethods() int { return len(t.allMethods()) }

// Method returns the i'th method of t, in the order of the source.
func (t *Named) Method(i int) *Func { return t.allMethods()[i] }

// AddMethod adds m to the methods of t.
func (t *Named) AddMethod(m *Func) { t.methods = append(t.methods, m) }

// String returns the name of t, with the name of its package when it has
// one.
func (t *Named) String() string { return TypeString(t, nil) }

// A Pointer is the type *T.
type Pointer struct{ base Type }

// NewPointer returns the type *base.
func NewPointer(base Type) *Pointer { return &Pointer{base} }

// Elem returns the type that p points to.
func (p *Pointer) Elem() Type { return p.base }

// Underlying returns p.
func (p *Pointer) Underlying() Type { return p }

// String writes p as the source does.
func (p *Pointer) String() string { return TypeString(p, nil) }

// An Array is the type [N]T.
type Array struct {
	len  int64
	elem Type
}

// NewArray returns the type [length]elem. A negative length stands for a
// length that could not be worked out.
func NewArray(elem Type, length int64) *Array { return &Array{length, elem} }

// Len returns the number of elements of a, or a negative number when it is
// not known.
func (a *Array) Len() int64 { return a.len }

// Elem returns the type of the elements of a.
func (a *Array) Elem() Type { return a.elem }

// Underlying returns a.
func (a *Array) Underlying() Type { return a }

// String writes a as the source does.
func (a *Array) String() string { return TypeString(a, nil) }

// A Slice is the type []T: a view of elements (SPEC §5).
type Slice struct{ elem Type }

// NewSlice returns the type []elem.
func NewSlice(elem Type) *Slice { return &Slice{elem} }

// Elem returns the type of the elements of s.
func (s *Slice) Elem() Type { return s.elem }

// Underlying returns s.
func (s *Slice) Underlying() Type { return s }

// String writes s as the source does.
func (s *Slice) String() string { return TypeString(s, nil) }

// A Dynamic is the type [dynamic]T: an array that grows (SPEC §5).
type Dynamic struct{ elem Type }

// NewDynamic returns the type [dynamic]elem.
func NewDynamic(elem Type) *Dynamic { return &Dynamic{elem} }

// Elem returns the type of the elements of d.
func (d *Dynamic) Elem() Type { return d.elem }

// Underlying returns d.
func (d *Dynamic) Underlying() Type { return d }

// String writes d as the source does.
func (d *Dynamic) String() string { return TypeString(d, nil) }

// A Map is the type map[K]V.
type Map struct{ key, elem Type }

// NewMap returns the type map[key]elem.
func NewMap(key, elem Type) *Map { return &Map{key, elem} }

// Key returns the type of the keys of m.
func (m *Map) Key() Type { return m.key }

// Elem returns the type of the values of m.
func (m *Map) Elem() Type { return m.elem }

// Underlying returns m.
func (m *Map) Underlying() Type { return m }

// String writes m as the source does.
func (m *Map) String() string { return TypeString(m, nil) }

// A Struct is a struct type.
type Struct struct {
	fields []*Var
	tags   []string // the tag of each field as written, with its quotes; nil when no field has one
	packed bool     // //vare:packed: no padding between the fields
	union  bool     // //vare:union: all fields start at offset zero
}

// NewStruct returns the struct type with the given fields. tags is nil or
// holds, for each field, its tag as written or "".
func NewStruct(fields []*Var, tags []string) *Struct {
	return &Struct{fields: fields, tags: tags}
}

// NumFields returns the number of fields of s.
func (s *Struct) NumFields() int { return len(s.fields) }

// Field returns the i'th field of s.
func (s *Struct) Field(i int) *Var { return s.fields[i] }

// Tag returns the tag of the i'th field of s as written, with its quotes,
// or "" when it has none.
func (s *Struct) Tag(i int) string {
	if i < len(s.tags) {
		return s.tags[i]
	}
	return ""
}

// Packed reports whether s has no padding between its fields.
func (s *Struct) Packed() bool { return s.packed }

// Union reports whether the fields of s overlap at offset zero.
func (s *Struct) Union() bool { return s.union }

// Underlying returns s.
func (s *Struct) Underlying() Type { return s }

// String writes s as the source does.
func (s *Struct) String() string { return TypeString(s, nil) }

// A Tuple is a list of variables: the parameters or the results of a
// function, or the values of a call with several results.
type Tuple struct{ vars []*Var }

// NewTuple returns the tuple of the given variables.
func NewTuple(vars ...*Var) *Tuple {
	if len(vars) == 0 {
		return nil
	}
	return &Tuple{vars}
}

// Len returns the number of variables of t. A nil tuple has none.
func (t *Tuple) Len() int {
	if t == nil {
		return 0
	}
	return len(t.vars)
}

// At returns the i'th variable of t.
func (t *Tuple) At(i int) *Var { return t.vars[i] }

// Underlying returns t.
func (t *Tuple) Underlying() Type { return t }

// String writes t as a parameter list.
func (t *Tuple) String() string { return TypeString(t, nil) }

// A Signature is the type of a function or of a method (SPEC §6).
type Signature struct {
	recv     *Var   // the receiver of a method, or nil
	params   *Tuple // the parameters, or nil
	results  *Tuple // the results, or nil
	variadic bool   // the last parameter is "...T"; its type here is []T
	defaults int    // how many of the last parameters have a default value
	cant     bool   // the function can fail
	tags     []string
	grows    []string
	scope    *Scope     // the scope of the parameters and of the body, when the checker made the type
	own      []*TagName // the tags that belong to the function with this signature (tag.go); no part of the type
}

// NewSignature returns a function type. For a variadic signature the type
// of the last parameter must be a slice.
func NewSignature(recv *Var, params, results *Tuple, variadic bool) *Signature {
	return &Signature{recv: recv, params: params, results: results, variadic: variadic}
}

// Recv returns the receiver of a method, or nil for a function.
func (s *Signature) Recv() *Var { return s.recv }

// Params returns the parameters of s, or nil.
func (s *Signature) Params() *Tuple { return s.params }

// Results returns the results of s, or nil.
func (s *Signature) Results() *Tuple { return s.results }

// Variadic reports whether the last parameter of s is "...T".
func (s *Signature) Variadic() bool { return s.variadic }

// Defaults returns how many of the last parameters of s have a default
// value (SPEC §6).
func (s *Signature) Defaults() int { return s.defaults }

// Cant reports whether a function of this type can fail (SPEC §9.1).
func (s *Signature) Cant() bool { return s.cant }

// Tags returns the names after cant: what the function itself can't do.
func (s *Signature) Tags() []string { return s.tags }

// Grows returns the names after grows: the outcomes the function grows.
func (s *Signature) Grows() []string { return s.grows }

// Underlying returns s.
func (s *Signature) Underlying() Type { return s }

// String writes s as the source does.
func (s *Signature) String() string { return TypeString(s, nil) }

// An Interface is an interface type: a set of methods (SPEC §5.1).
type Interface struct {
	methods    []*Func   // the methods written in the type
	embeddeds  []Type    // the interfaces written in the type
	comparable bool      // the predeclared constraint comparable
	unions     [][]*term // the lists of types written in the type: "int | ~string" (SPEC §5.3)
	implicit   bool      // the interface is a list of types written as a constraint: "[T ~int | ~string]"
}

// NewInterface returns the interface type with the given methods and
// embedded interfaces.
func NewInterface(methods []*Func, embeddeds []Type) *Interface {
	return &Interface{methods: methods, embeddeds: embeddeds}
}

// NumExplicitMethods returns the number of methods written in i.
func (i *Interface) NumExplicitMethods() int { return len(i.methods) }

// ExplicitMethod returns the n'th method written in i.
func (i *Interface) ExplicitMethod(n int) *Func { return i.methods[n] }

// NumEmbeddeds returns the number of interfaces written in i.
func (i *Interface) NumEmbeddeds() int { return len(i.embeddeds) }

// EmbeddedType returns the n'th interface written in i.
func (i *Interface) EmbeddedType(n int) Type { return i.embeddeds[n] }

// Empty reports whether i has no methods and no embedded interfaces: any.
func (i *Interface) Empty() bool {
	return !constraintOnly(i) && len(i.allMethods()) == 0
}

// Underlying returns i.
func (i *Interface) Underlying() Type { return i }

// String writes i as the source does.
func (i *Interface) String() string { return TypeString(i, nil) }

// A TypeParam is a type parameter of a function or of a type (SPEC §5.3).
// It is used from milestone M6 on.
type TypeParam struct {
	obj        *TypeName
	index      int
	constraint Type
}

// Obj returns the name of t.
func (t *TypeParam) Obj() *TypeName { return t.obj }

// Index returns the place of t in its type parameter list.
func (t *TypeParam) Index() int { return t.index }

// Constraint returns the constraint of t.
func (t *TypeParam) Constraint() Type { return t.constraint }

// Underlying returns t.
func (t *TypeParam) Underlying() Type { return t }

// String returns the name of t.
func (t *TypeParam) String() string { return t.obj.name }

// ----------------------------------------------------------------------------
// Writing types

// A Qualifier says how the package of a named type is written before its
// name: it returns the text to put before the period, or "" for none.
type Qualifier func(*Package) string

// TypeString writes t as the source writes it. A named type of a package
// gets the name of its package unless qf, when not nil, says otherwise.
func TypeString(t Type, qf Qualifier) string {
	var b typeWriter
	writeType(&b, t, qf, nil)
	return b.String()
}

// ReflectString writes t as Go's package reflect names a type, which is
// how a program that prints the type of a value names it (%T of fmt, and
// the description of a type in the runtime, SPEC §21): byte is uint8 and
// rune is int32, the empty interface is "interface {}", and a struct and
// an interface have spaces around their braces, "struct { a int }",
// "struct {}", a function type has no names of parameters,
// "func(int) string", the type arguments of an instance have no space after
// their commas, "Pair[int,string]", and the tag of a field is written as
// a quoted string. A type argument of another package is written with
// the name of its package, where Go's reflect writes its import path. What Go does not have is
// written as the source writes it.
func ReflectString(t Type, qf Qualifier) string {
	b := typeWriter{reflect: true}
	writeType(&b, t, qf, nil)
	return b.String()
}

// A typeWriter is the text of a type that is being written.
type typeWriter struct {
	strings.Builder
	reflect bool // with the names of Go's package reflect (ReflectString)
}

// writeType writes t to b. visited holds the struct and interface types
// being written, so that a type that contains itself ends.
func writeType(b *typeWriter, t Type, qf Qualifier, visited []Type) {
	for _, v := range visited {
		if v == t {
			b.WriteString("...")
			return
		}
	}
	switch t := t.(type) {
	case nil:
		b.WriteString("<nil>")
	case *Basic:
		switch {
		case b.reflect && t == byteType:
			b.WriteString(Typ[Uint8].name)
		case b.reflect && t == runeType:
			b.WriteString(Typ[Int32].name)
		default:
			b.WriteString(t.name)
		}
	case *Named:
		if t.obj.pkg != nil && t.obj.pkg.path == RuntimePath && (t.obj.name == "Allocator" || t.obj.name == "Arena") && (qf == nil || qf(t.obj.pkg) != "") {
			// The type of the allocators, and the arena that the
			// context starts with, are declared in the runtime and
			// have their names for programs in the package mem (SPEC
			// §11.4). The runtime itself calls them Allocator and
			// Arena.
			b.WriteString("mem.")
			b.WriteString(t.obj.name)
			break
		}
		writeQualified(b, t.obj, qf)
		if t.inst != nil {
			// An instance of a generic type, as it is written.
			b.WriteByte('[')
			for i, arg := range t.inst.TypeArgs {
				if i > 0 {
					b.WriteByte(',')
					if !b.reflect {
						b.WriteByte(' ')
					}
				}
				writeType(b, arg, qf, append(visited, t))
			}
			b.WriteByte(']')
		}
	case *TypeParam:
		b.WriteString(t.obj.name)
	case *Generic:
		b.WriteString("generic function ")
		b.WriteString(t.fn.name)
	case *GenericType:
		b.WriteString("generic type ")
		b.WriteString(t.obj.name)
	case *Pointer:
		b.WriteByte('*')
		writeType(b, t.base, qf, visited)
	case *Array:
		b.WriteByte('[')
		if t.len < 0 {
			b.WriteByte('?')
		} else {
			b.WriteString(strconv.FormatInt(t.len, 10))
		}
		b.WriteByte(']')
		writeType(b, t.elem, qf, visited)
	case *Slice:
		b.WriteString("[]")
		writeType(b, t.elem, qf, visited)
	case *Dynamic:
		b.WriteString("[dynamic]")
		writeType(b, t.elem, qf, visited)
	case *Map:
		b.WriteString("map[")
		writeType(b, t.key, qf, visited)
		b.WriteByte(']')
		writeType(b, t.elem, qf, visited)
	case *Struct:
		visited = append(visited, t)
		if b.reflect {
			b.WriteString("struct {")
			if len(t.fields) > 0 {
				b.WriteByte(' ')
			}
		} else {
			b.WriteString("struct{")
		}
		for i, f := range t.fields {
			if i > 0 {
				b.WriteString("; ")
			}
			if !f.embedded {
				b.WriteString(f.name)
				b.WriteByte(' ')
			}
			writeType(b, f.typ, qf, visited)
			if tag := t.Tag(i); tag != "" {
				b.WriteByte(' ')
				if text, err := strconv.Unquote(tag); b.reflect && err == nil {
					// The tag is kept as the source writes it.
					tag = strconv.Quote(text)
				}
				b.WriteString(tag)
			}
		}
		if b.reflect && len(t.fields) > 0 {
			b.WriteByte(' ')
		}
		b.WriteByte('}')
	case *Tuple:
		writeTuple(b, t, false, qf, visited)
	case *Signature:
		b.WriteString("func")
		writeSignature(b, t, qf, visited)
	case *Interface:
		if t.comparable {
			b.WriteString("comparable")
			return
		}
		if t.Empty() {
			if b.reflect {
				b.WriteString("interface {}")
				return
			}
			b.WriteString("any")
			return
		}
		if t.implicit && len(t.unions) == 1 {
			writeUnion(b, t.unions[0], qf, append(visited, t))
			return
		}
		visited = append(visited, t)
		if b.reflect {
			b.WriteString("interface { ")
		} else {
			b.WriteString("interface{")
		}
		first := true
		for _, e := range t.embeddeds {
			if !first {
				b.WriteString("; ")
			}
			first = false
			writeType(b, e, qf, visited)
		}
		for _, u := range t.unions {
			if !first {
				b.WriteString("; ")
			}
			first = false
			writeUnion(b, u, qf, visited)
		}
		for _, m := range t.methods {
			if !first {
				b.WriteString("; ")
			}
			first = false
			if b.reflect && !m.Exported() && m.pkg != nil {
				// Go's reflect names a method that is not exported with its
				// package: interface { main.a(); b() } is wrong, and
				// interface { main.a(); main.b() } is right.
				q := m.pkg.name
				if qf != nil {
					q = qf(m.pkg)
				}
				if q != "" {
					b.WriteString(q)
					b.WriteByte('.')
				}
			}
			b.WriteString(m.name)
			if sig, ok := m.typ.(*Signature); ok {
				writeSignature(b, sig, qf, visited)
			}
		}
		if b.reflect {
			b.WriteByte(' ')
		}
		b.WriteByte('}')
	default:
		b.WriteString(t.String())
	}
}

// writeQualified writes the name of obj, with its package before it when
// it has one and qf does not say otherwise.
func writeQualified(b *typeWriter, obj *TypeName, qf Qualifier) {
	if obj.pkg != nil {
		q := obj.pkg.name
		if qf != nil {
			q = qf(obj.pkg)
		}
		if q != "" {
			b.WriteString(q)
			b.WriteByte('.')
		}
	}
	b.WriteString(obj.name)
}

// writeTuple writes the variables of t in parentheses, the last one as
// "...T" when variadic.
func writeTuple(b *typeWriter, t *Tuple, variadic bool, qf Qualifier, visited []Type) {
	b.WriteByte('(')
	for i := 0; i < t.Len(); i++ {
		v := t.vars[i]
		if i > 0 {
			b.WriteString(", ")
		}
		if v.name != "" && !b.reflect {
			b.WriteString(v.name)
			b.WriteByte(' ')
		}
		typ := v.typ
		if variadic && i == t.Len()-1 {
			b.WriteString("...")
			if s, ok := typ.(*Slice); ok {
				typ = s.elem
			}
		}
		writeType(b, typ, qf, visited)
	}
	b.WriteByte(')')
}

// writeSignature writes what follows "func" or the name of a method.
func writeSignature(b *typeWriter, sig *Signature, qf Qualifier, visited []Type) {
	writeTuple(b, sig.params, sig.variadic, qf, visited)
	switch n := sig.results.Len(); {
	case n == 1 && sig.results.vars[0].name == "":
		b.WriteByte(' ')
		writeType(b, sig.results.vars[0].typ, qf, visited)
	case n > 0:
		b.WriteByte(' ')
		writeTuple(b, sig.results, false, qf, visited)
	}
	if sig.cant {
		b.WriteString(" cant")
		if len(sig.tags) > 0 {
			b.WriteByte(' ')
			b.WriteString(strings.Join(sig.tags, ", "))
		}
	}
	if len(sig.grows) > 0 {
		b.WriteString(" grows ")
		b.WriteString(strings.Join(sig.grows, ", "))
	}
}

// ----------------------------------------------------------------------------
// Comparing types

// Identical reports whether a and b are the same type (the rules of Go's
// specification, and SPEC §6: cant is part of a function type; the tags
// after cant and grows, the names of parameters and default values are
// not).
func Identical(a, b Type) bool {
	return identical(a, b, true)
}

// IdenticalIgnoreTags is Identical without the tags of struct fields,
// which a conversion does not look at (SPEC P34: as in Go).
func IdenticalIgnoreTags(a, b Type) bool {
	return identical(a, b, false)
}

// IdentityKey returns a string that two types that are Identical have in
// common, so that a table can be indexed by it and the types behind one key
// are compared with Identical: it is as coarse as is cheap (a type with a
// name is its name, the tags and the packages of fields are left out), and
// two types that are not identical may share it.
func IdentityKey(t Type) string {
	var b strings.Builder
	writeIdentityKey(&b, t)
	return b.String()
}

func writeIdentityKey(b *strings.Builder, t Type) {
	switch t := t.(type) {
	case *Basic:
		b.WriteByte('b')
		b.WriteString(strconv.Itoa(int(t.kind)))
	case *Named:
		b.WriteByte('n')
		b.WriteString(t.obj.name)
	case *Pointer:
		b.WriteByte('*')
		writeIdentityKey(b, t.base)
	case *Array:
		b.WriteByte('[')
		writeIdentityKey(b, t.elem)
	case *Slice:
		b.WriteString("[]")
		writeIdentityKey(b, t.elem)
	case *Dynamic:
		b.WriteString("[d]")
		writeIdentityKey(b, t.elem)
	case *Map:
		b.WriteString("m[")
		writeIdentityKey(b, t.key)
		b.WriteByte(']')
		writeIdentityKey(b, t.elem)
	case *Struct:
		b.WriteString("s{")
		for _, f := range t.fields {
			b.WriteString(f.name)
			if f.embedded {
				b.WriteByte('!')
			}
			b.WriteByte(' ')
			writeIdentityKey(b, f.typ)
			b.WriteByte(';')
		}
		b.WriteByte('}')
	case *Signature:
		b.WriteString("f(")
		if t.variadic {
			b.WriteByte('v')
		}
		if t.cant {
			b.WriteByte('c')
		}
		writeIdentityTuple(b, t.params)
		b.WriteByte(')')
		writeIdentityTuple(b, t.results)
	case *Tuple:
		writeIdentityTuple(b, t)
	case *Interface:
		b.WriteByte('i')
	default:
		b.WriteByte('?')
	}
}

func writeIdentityTuple(b *strings.Builder, t *Tuple) {
	for i := 0; i < t.Len(); i++ {
		writeIdentityKey(b, t.vars[i].typ)
		b.WriteByte(',')
	}
}

// identical is Identical; without tags, the tags of the fields of
// structs do not count.
func identical(a, b Type, tags bool) bool {
	if a == b {
		return true
	}
	switch a := a.(type) {
	case *Basic:
		// byte and uint8, rune and int32.
		if b, ok := b.(*Basic); ok {
			return a.kind == b.kind
		}
	case *Pointer:
		if b, ok := b.(*Pointer); ok {
			return identical(a.base, b.base, tags)
		}
	case *Array:
		if b, ok := b.(*Array); ok {
			// Two arrays of unknown length are taken as the same, so that
			// one mistake gives one diagnostic.
			return (a.len < 0 || b.len < 0 || a.len == b.len) && identical(a.elem, b.elem, tags)
		}
	case *Slice:
		if b, ok := b.(*Slice); ok {
			return identical(a.elem, b.elem, tags)
		}
	case *Dynamic:
		if b, ok := b.(*Dynamic); ok {
			return identical(a.elem, b.elem, tags)
		}
	case *Map:
		if b, ok := b.(*Map); ok {
			return identical(a.key, b.key, tags) && identical(a.elem, b.elem, tags)
		}
	case *Struct:
		// The same fields in the same order, with the same names, types
		// and tags, each embedded or not (SPEC §24.3). A lower-case name
		// of another package is another name.
		if b, ok := b.(*Struct); ok {
			if len(a.fields) != len(b.fields) || a.packed != b.packed || a.union != b.union {
				return false
			}
			for i, f := range a.fields {
				g := b.fields[i]
				if f.name != g.name || f.embedded != g.embedded || !f.Exported() && f.pkg != g.pkg || tags && a.Tag(i) != b.Tag(i) || !identical(f.typ, g.typ, tags) {
					return false
				}
			}
			return true
		}
	case *Tuple:
		if b, ok := b.(*Tuple); ok {
			if a.Len() != b.Len() {
				return false
			}
			for i := 0; i < a.Len(); i++ {
				if !identical(a.vars[i].typ, b.vars[i].typ, tags) {
					return false
				}
			}
			return true
		}
	case *Signature:
		if b, ok := b.(*Signature); ok {
			return a.variadic == b.variadic && a.cant == b.cant &&
				identical(a.params, b.params, tags) && identical(a.results, b.results, tags)
		}
	case *Interface:
		if b, ok := b.(*Interface); ok {
			return identicalInterfaces(a, b)
		}
	case *Named, *TypeParam, *Vector, *Mask:
		// Two different declarations are two types, and there is one
		// Vector for each vector type.
	}
	return false
}

// allMethods returns every method of t, those of its embedded interfaces
// included, each name once, in the order they are met.
func (i *Interface) allMethods() []*Func {
	var list []*Func
	seen := map[string]bool{}
	var visit func(t *Interface, path []*Interface)
	visit = func(t *Interface, path []*Interface) {
		for _, p := range path {
			if p == t {
				return
			}
		}
		path = append(path, t)
		for _, m := range t.methods {
			if !seen[m.id()] {
				seen[m.id()] = true
				list = append(list, m)
			}
		}
		for _, e := range t.embeddeds {
			if u, ok := e.Underlying().(*Interface); ok {
				visit(u, path)
			}
		}
	}
	visit(i, nil)
	return list
}

func identicalInterfaces(a, b *Interface) bool {
	if a.comparable != b.comparable {
		return false
	}
	// Lists of types: the same lists with the same terms, in order.
	au, bu := allUnions(a, nil, nil), allUnions(b, nil, nil)
	if len(au) != len(bu) {
		return false
	}
	for i := range au {
		if len(au[i]) != len(bu[i]) {
			return false
		}
		for k, tm := range au[i] {
			if tm.tilde != bu[i][k].tilde || !Identical(tm.typ, bu[i][k].typ) {
				return false
			}
		}
	}
	am, bm := a.allMethods(), b.allMethods()
	if len(am) != len(bm) {
		return false
	}
	byID := map[string]*Func{}
	for _, m := range am {
		byID[m.id()] = m
	}
	for _, m := range bm {
		other, ok := byID[m.id()]
		if !ok || !Identical(other.typ, m.typ) {
			return false
		}
	}
	return true
}

// isNamed reports whether t has a name: a predeclared type, a declared
// type or a type parameter.
func isNamed(t Type) bool {
	switch t.(type) {
	case *Basic, *Named, *TypeParam, *Vector, *Mask:
		return true
	}
	return false
}

// isVectorOrMask reports whether t is a vector or a mask of the package
// simd, or a type made of one.
func isVectorOrMask(t Type) bool {
	switch t.Underlying().(type) {
	case *Vector, *Mask:
		return true
	}
	return false
}

func isBasic(t Type, info BasicInfo) bool {
	b, ok := t.Underlying().(*Basic)
	return ok && b.info&info != 0
}

func isBoolean(t Type) bool { return isBasic(t, IsBoolean) }
func isNumeric(t Type) bool { return isBasic(t, IsNumeric) }
func isString(t Type) bool  { return isBasic(t, IsString) }
func isInteger(t Type) bool { return isBasic(t, IsInteger) }
func isComplex(t Type) bool { return isBasic(t, IsComplex) }

// isIntegerOrFloat reports whether t is an integer or a floating-point
// type: the types that convert to one another (SPEC §5).
func isIntegerOrFloat(t Type) bool { return isBasic(t, IsInteger|IsFloat) }

func isUnsigned(t Type) bool { return isBasic(t, IsUnsigned) }
func isConstType(t Type) bool {
	return isBasic(t, IsConstType)
}

// typeArgError is the type error where a type parameter stands for it,
// inside an instance of a generic function or type. It is the same type
// as error for everything but the life of an error (SPEC §9.6): generic
// code knows nothing of errors, so a value that it has through a type
// parameter is copied as it is, never moved and never freed.
var typeArgError = &Basic{Error, 0, "error"}

// typeArg returns the type that a type parameter stands for when its
// type argument is t.
func typeArg(t Type) Type {
	if t == Typ[Error] {
		return typeArgError
	}
	return t
}

// HoldsError reports whether a variable of the type t holds its error
// (SPEC §9.6): whether t is the type error itself, written so or taken
// from a value of it. A type parameter that stands for error, and a
// declared type made of error, are not: their values are copied.
func HoldsError(t Type) bool {
	return t == Typ[Error]
}

// CarriesError reports whether a value of the type t can have the error that
// was converted to it: t is error, or an interface.
func CarriesError(t Type) bool {
	if _, generic := t.(*TypeParam); generic || t == nil {
		return false
	}
	_, iface := t.Underlying().(*Interface)
	return iface || HoldsError(t)
}

// TakesError reports whether a parameter of the type t takes the error
// that a call gives it (SPEC §9.6): t is error through a type parameter.
// Generic code does not know that it has an error and may keep it, so
// the argument is handed over and not lent.
func TakesError(t Type) bool {
	return t == typeArgError
}

// isRoute reports whether t is the type route or a type made of it.
func isRoute(t Type) bool {
	b, ok := t.Underlying().(*Basic)
	return ok && b.kind == Route
}

// isUntyped reports whether t is the type of a constant without a type.
func isUntyped(t Type) bool {
	b, ok := t.(*Basic)
	return ok && b.info&IsUntyped != 0
}

// isTyped is the opposite of isUntyped.
func isTyped(t Type) bool { return !isUntyped(t) }

// isValid reports whether t is not the invalid type.
func isValid(t Type) bool { return t != Typ[Invalid] }

// Default returns the type that a constant of the untyped type t gets when
// nothing gives it one: int for an untyped int, and so on. Other types
// are returned as they are.
func Default(t Type) Type {
	if b, ok := t.(*Basic); ok {
		switch b.kind {
		case UntypedBool:
			return Typ[Bool]
		case UntypedInt:
			return Typ[Int]
		case UntypedRune:
			return runeType
		case UntypedFloat:
			return Typ[Float64]
		case UntypedComplex:
			return Typ[Complex128]
		case UntypedString:
			return Typ[String]
		}
	}
	return t
}
