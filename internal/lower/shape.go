package lower

import (
	"reflect"
	"strconv"
	"strings"
	"unicode"

	"github.com/rm4n0s/varemara/internal/types"
)

// The shape of a type (SPEC P17, §21): what a pointer points to, the
// element of an array, a slice, a dynamic array and a map, the fields of a
// struct, and the number of methods of an interface, written as constant data that the field Shape of the
// description of the type points to. A program that reaches a function of
// a package which walks values gets one for every type that it puts into
// an interface, and for every type that such a type is made of. A program
// that reaches none has none, also when it has such a package: destiny
// imports encoding/json for the values of its tape, and a program that
// only grows leaves calls nothing of it.

// ShapePaths has the packages of the standard library that walk values
// by the shapes of their types. A program that reaches a function of one
// of them gets the shapes.
var ShapePaths = map[string]bool{"encoding/binary": true, "encoding/json": true, "fmt": true}

// PointerPaths has those of them that also look for the methods that a
// type has through a pointer, when they have the address of a value: Go
// asks reflect.PointerTo(t) for them. The interface types that a function
// of such a package asserts to are the ones that linkPointer looks at.
var PointerPaths = map[string]bool{"encoding/json": true}

// The fields of a runtime.Shape and of a runtime.ShapeField.
const (
	shapeElem = iota
	shapeKey
	shapeLen
	shapeMap
	shapeFieldList
	shapePtr
	shapeParts
)

const (
	fieldName = iota
	fieldKey
	fieldOffset
	fieldTyp
	fieldFlags
	fieldParts
)

// The flags of a runtime.ShapeField. The runtime has the same numbers
// (std/runtime/shape.vare).
const (
	FieldExported  = 1 << iota // the name starts with an upper-case letter
	FieldSkip                  // JSON has no such field
	FieldOmitEmpty             // the tag has the option omitempty
	FieldOmitZero              // the tag has the option omitzero
	FieldQuoted                // the tag has the option string, and the type is one the option is for
)

// shapeType and shapeFieldType are runtime.Shape and runtime.ShapeField.
func (l *lowerer) shapeType() *Struct {
	return l.runtimeStruct("Shape", []Field{
		{"Elem", RawPtr}, {"Key", RawPtr}, {"Len", IntType}, {"Map", RawPtr}, {"Fields", SliceType}, {"Ptr", RawPtr},
	})
}

func (l *lowerer) shapeFieldType() *Struct {
	return l.runtimeStruct("ShapeField", []Field{
		{"Name", StringType}, {"Key", StringType}, {"Offset", UintType}, {"Typ", RawPtr}, {"Flags", Uint8Type},
	})
}

// shapeStep writes the shape of every type that needs one and has none
// yet: the types that an interface holds, and the types that those are
// made of. It reports whether it wrote one. The key type of a map of a
// shape gets its functions Hash and Equal from the step that follows.
func (l *lowerer) shapeStep() bool {
	if !l.shapes {
		return false
	}
	made := false
	// A shape adds the descriptions of what the type is made of to the
	// end of the list: the loop reaches them.
	for i := 0; i < len(l.iface.descs); i++ {
		d := l.iface.descs[i]
		if d.shaped || !d.held && !d.part {
			continue
		}
		d.shaped = true
		l.writeShape(d)
		made = true
	}
	// A package that walks a value hands what the value is made of to
	// the methods that show it, as the value of an interface (fmt with
	// a Stringer in a field, in an element, behind a pointer): so a type
	// that a held type is made of is held too, and gets its Itabs. A
	// field that is not exported is not handed to anybody, as in Go.
	for again := true; again; {
		again = false
		for _, d := range l.iface.descs {
			if !d.held {
				continue
			}
			for _, part := range d.open {
				if !part.held {
					part.held = true
					again, made = true, true
				}
			}
		}
	}
	return made
}

// partOf returns the address of the description of the type t, which a
// type with a shape is made of: it gets its own shape.
func (l *lowerer) partOf(t types.Type) Static {
	d := l.typeDesc(t)
	d.part = true
	return &GlobalAddr{Global: d.global}
}

// openPartOf is partOf for a part of the type of whole that a package
// which walks values may hand on as a value: everything but a field of a
// struct that is not exported (shapeStep).
func (l *lowerer) openPartOf(whole *typeDesc, t types.Type) Static {
	s := l.partOf(t)
	whole.open = append(whole.open, l.typeDesc(t))
	return s
}

// shapeElems returns the parts of the shape of the type of d, which the
// first call makes and stores in the description.
func (l *lowerer) shapeElems(d *typeDesc) []Static {
	if d.shape == nil {
		st := l.shapeType()
		d.shape = &StaticList{Typ: st, Elems: make([]Static, shapeParts)}
		g := &Global{Symbol: d.global.Symbol + "_shape", Type: st, Init: d.shape, ReadOnly: true}
		l.symbols[g.Symbol] = "the shape of a type"
		l.prog.Globals = append(l.prog.Globals, g)
		d.global.Init.(*StaticList).Elems[typeShape] = &GlobalAddr{Global: g}
	}
	return d.shape.Elems
}

// linkPointer stores in the shape of the type T of d the description of
// *T, when *T satisfies an interface that a package of PointerPaths
// asserts to and T does not: a method with a pointer receiver is found
// from the address of a value then, also when the program never puts a *T
// into an interface. It reports whether it stored one. The description of
// *T counts as held, so it gets its Itabs.
func (l *lowerer) linkPointer(d *typeDesc) bool {
	if d.linked || len(l.iface.pointed) == 0 {
		return false
	}
	if _, named := d.typ.(*types.Named); !named {
		return false // it has no methods
	}
	if kind := kindOf(d.typ); kind == KindPointer || kind == KindInterface {
		return false // neither has a pointer to it
	}
	ptr := types.NewPointer(d.typ)
	for _, target := range l.iface.pointed {
		iface := target.Underlying().(*types.Interface)
		if types.Implements(ptr, iface) && !types.Implements(d.typ, iface) {
			d.linked = true
			pd := l.typeDesc(ptr)
			pd.held = true
			l.shapeElems(d)[shapePtr] = &GlobalAddr{Global: pd.global}
			return true
		}
	}
	return false
}

// writeShape writes the shape of the type of d, when the type is made of
// other types or is an interface with methods.
func (l *lowerer) writeShape(d *typeDesc) {
	switch u := d.typ.Underlying().(type) {
	case *types.Pointer:
		l.shapeElems(d)[shapeElem] = l.openPartOf(d, u.Elem())
	case *types.Array:
		l.shapeElems(d)[shapeElem] = l.openPartOf(d, u.Elem())
		l.shapeElems(d)[shapeLen] = intConst(u.Len())
	case *types.Vector:
		l.shapeElems(d)[shapeElem] = l.openPartOf(d, u.Elem())
		l.shapeElems(d)[shapeLen] = intConst(int64(u.Len()))
	case *types.Mask:
		l.shapeElems(d)[shapeElem] = l.openPartOf(d, u.Elem())
		l.shapeElems(d)[shapeLen] = intConst(int64(u.Len()))
	case *types.Slice:
		l.shapeElems(d)[shapeElem] = l.openPartOf(d, u.Elem())
	case *types.Dynamic:
		l.shapeElems(d)[shapeElem] = l.openPartOf(d, u.Elem())
	case *types.Map:
		l.shapeElems(d)[shapeKey] = l.openPartOf(d, u.Key())
		l.shapeElems(d)[shapeElem] = l.openPartOf(d, u.Elem())
		l.shapeElems(d)[shapeMap] = &GlobalAddr{Global: l.mapDescOf(u).global}
	case *types.Struct:
		elems := l.shapeElems(d)
		if u.NumFields() > 0 {
			elems[shapeFieldList] = l.shapeFields(d, u)
		}
	case *types.Interface:
		if n := u.NumMethods(); n > 0 {
			l.shapeElems(d)[shapeLen] = intConst(int64(n))
		}
	}
	// A number, a string, a function: the kind says it all.
}

// shapeFields writes the table of the fields of the struct type u, the
// type of d, and returns the slice of it.
func (l *lowerer) shapeFields(d *typeDesc, u *types.Struct) Static {
	ft := l.shapeFieldType()
	n := u.NumFields()
	arr := &Array{Len: int64(n), Elem: ft}
	list := &StaticList{Typ: arr}
	offsets := types.Offsetsof(u)
	keys := JSONFields(u)
	for i := 0; i < n; i++ {
		f := u.Field(i)
		elems := make([]Static, fieldParts)
		elems[fieldName] = l.stringStatic(f.Name())
		elems[fieldKey] = l.stringStatic(keys[i].Key)
		elems[fieldOffset] = &Const{Typ: UintType, Bits: uint64(offsets[i])}
		if f.Exported() {
			elems[fieldTyp] = l.openPartOf(d, f.Type())
		} else {
			elems[fieldTyp] = l.partOf(f.Type())
		}
		elems[fieldFlags] = &Const{Typ: Uint8Type, Bits: uint64(keys[i].Flags)}
		list.Elems = append(list.Elems, &StaticList{Typ: ft, Elems: elems})
	}
	table := &Global{Symbol: d.global.Symbol + "_fields", Type: arr, Init: list, ReadOnly: true}
	l.symbols[table.Symbol] = "the fields of a type"
	l.prog.Globals = append(l.prog.Globals, table)
	count := intConst(int64(n))
	return &StaticList{Typ: SliceType, Elems: []Static{&GlobalAddr{Global: table}, count, count}}
}

// A JSONField says how encoding/json names one field of a struct.
type JSONField struct {
	Key   string // the name in JSON
	Flags int    // FieldExported and the others
}

// JSONFields returns, for every field of the struct type u, its name in
// JSON and its flags, by the rules of Go's encoding/json for a struct
// without embedded fields: a field that is not exported has no place in
// JSON, nor has one with the tag `json:"-"`; the name is the one of the
// tag when the tag has a name that is valid, and the name of the field
// otherwise; of two fields with one name the one whose name comes from
// its tag stays, and none of them when both or neither do.
func JSONFields(u *types.Struct) []JSONField {
	n := u.NumFields()
	fields := make([]JSONField, n)
	tagged := make([]bool, n)
	for i := 0; i < n; i++ {
		f := u.Field(i)
		fields[i].Key = f.Name()
		if !f.Exported() {
			fields[i].Flags = FieldSkip
			continue
		}
		fields[i].Flags = FieldExported
		tag := ""
		if written := u.Tag(i); written != "" {
			if text, err := strconv.Unquote(written); err == nil {
				tag = reflect.StructTag(text).Get("json")
			}
		}
		if tag == "-" {
			fields[i].Flags |= FieldSkip
			continue
		}
		name, options, _ := strings.Cut(tag, ",")
		if validJSONName(name) {
			fields[i].Key = name
			tagged[i] = true
		}
		for options != "" {
			var option string
			option, options, _ = strings.Cut(options, ",")
			switch option {
			case "omitempty":
				fields[i].Flags |= FieldOmitEmpty
			case "omitzero":
				fields[i].Flags |= FieldOmitZero
			case "string":
				if quotable(f.Type()) {
					fields[i].Flags |= FieldQuoted
				}
			}
		}
	}
	// Two fields with one name.
	for i := 0; i < n; i++ {
		if fields[i].Flags&FieldSkip != 0 {
			continue
		}
		same := []int{i}
		for j := i + 1; j < n; j++ {
			if fields[j].Flags&FieldSkip == 0 && fields[j].Key == fields[i].Key {
				same = append(same, j)
			}
		}
		if len(same) == 1 {
			continue
		}
		winner, winners := -1, 0
		for _, j := range same {
			if tagged[j] {
				winner = j
				winners++
			}
		}
		for _, j := range same {
			if winners != 1 || j != winner {
				fields[j].Flags |= FieldSkip
			}
		}
	}
	return fields
}

// validJSONName reports whether a name in a tag is one that Go's
// encoding/json takes (isValidTag of its encode.go).
func validJSONName(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		switch {
		case strings.ContainsRune("!#$%&()*+-./:;<=>?@[]^_{|}~ ", c):
			// Backslash and quote chars are reserved, but
			// otherwise any punctuation chars are allowed
			// in a tag name.
		case !unicode.IsLetter(c) && !unicode.IsDigit(c):
			return false
		}
	}
	return true
}

// quotable reports whether the option string of a tag is for a field of
// the type t: a string, a number, a bool, or a pointer without a name to
// one of them.
func quotable(t types.Type) bool {
	if p, ok := t.(*types.Pointer); ok {
		t = p.Elem()
	}
	switch kindOf(t) {
	case KindBool, KindInt, KindInt8, KindInt16, KindInt32, KindInt64,
		KindUint, KindUint8, KindUint16, KindUint32, KindUint64, KindUintptr,
		KindFloat32, KindFloat64, KindString:
		return true
	}
	return false
}
