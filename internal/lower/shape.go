package lower

import (
	"cmp"
	"reflect"
	"slices"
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
	shapeJSON
	shapeParts
)

const (
	fieldName = iota
	fieldKey
	fieldOffset
	fieldTyp
	fieldFlags
	fieldVia
	fieldParts
)

const (
	viaName = iota
	viaOffset
	viaTyp
	viaFlags
	viaParts
)

// The flags of a runtime.ShapeField. The runtime has the same numbers
// (std/runtime/shape.vare).
const (
	FieldExported  = 1 << iota // the name starts with an upper-case letter
	FieldSkip                  // JSON has no such field
	FieldOmitEmpty             // the tag has the option omitempty
	FieldOmitZero              // the tag has the option omitzero
	FieldQuoted                // the tag has the option string, and the type is one the option is for
	FieldEmbedded              // the field has no name in the source: it is the name of its type (SPEC §24.3)
)

// shapeType and shapeFieldType are runtime.Shape and runtime.ShapeField.
func (l *lowerer) shapeType() *Struct {
	return l.runtimeStruct("Shape", []Field{
		{"Elem", RawPtr}, {"Key", RawPtr}, {"Len", l.IntType}, {"Map", RawPtr}, {"Fields", l.SliceType}, {"Ptr", RawPtr}, {"JSON", l.SliceType},
	})
}

func (l *lowerer) shapeFieldType() *Struct {
	return l.runtimeStruct("ShapeField", []Field{
		{"Name", l.StringType}, {"Key", l.StringType}, {"Offset", l.UintType}, {"Typ", RawPtr}, {"Flags", Uint8Type}, {"Via", l.SliceType},
	})
}

// shapeViaType is runtime.ShapeVia.
func (l *lowerer) shapeViaType() *Struct {
	return l.runtimeStruct("ShapeVia", []Field{
		{"Name", l.StringType}, {"Offset", l.UintType}, {"Typ", RawPtr}, {"Flags", Uint8Type},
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
		d.shapeGlobal = g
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
	if !hasMethods(d.typ) {
		return false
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

// hasMethods reports whether the type t may have methods: it has a name, or
// it is a struct without a name that embeds a type, which has the methods of
// the field (SPEC §24.3).
func hasMethods(t types.Type) bool {
	if _, named := t.(*types.Named); named {
		return true
	}
	st, isStruct := t.(*types.Struct)
	return isStruct && hasEmbedded(st)
}

// writeShape writes the shape of the type of d, when the type is made of
// other types or is an interface with methods.
func (l *lowerer) writeShape(d *typeDesc) {
	switch u := d.typ.Underlying().(type) {
	case *types.Pointer:
		l.shapeElems(d)[shapeElem] = l.openPartOf(d, u.Elem())
	case *types.Array:
		l.shapeElems(d)[shapeElem] = l.openPartOf(d, u.Elem())
		l.shapeElems(d)[shapeLen] = l.intConst(u.Len())
	case *types.Vector:
		l.shapeElems(d)[shapeElem] = l.openPartOf(d, u.Elem())
		l.shapeElems(d)[shapeLen] = l.intConst(int64(u.Len()))
	case *types.Mask:
		l.shapeElems(d)[shapeElem] = l.openPartOf(d, u.Elem())
		l.shapeElems(d)[shapeLen] = l.intConst(int64(u.Len()))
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
			var flat []FlatField
			if hasEmbedded(u) {
				flat = JSONFlat(d.typ)
			}
			elems[shapeFieldList] = l.shapeFields(d, u, flat)
			if hasEmbedded(u) {
				elems[shapeJSON] = l.shapeJSON(d, u, flat)
			}
		}
	case *types.Interface:
		if n := u.NumMethods(); n > 0 {
			l.shapeElems(d)[shapeLen] = l.intConst(int64(n))
		}
	}
	// A number, a string, a function: the kind says it all.
}

// shapeFields writes the table of the fields of the struct type u, the
// type of d, and returns the slice of it. The fields that encoding/json
// writes from the fields of the embedded structs of u are flat; they are
// nil for a struct without an embedded field.
func (l *lowerer) shapeFields(d *typeDesc, u *types.Struct, flat []FlatField) Static {
	ft := l.shapeFieldType()
	n := u.NumFields()
	arr := &Array{Len: int64(n), Elem: ft}
	list := &StaticList{Typ: arr}
	offsets := l.Offsetsof(u)
	var keys []JSONField
	if hasEmbedded(u) {
		keys = directFields(u, flat)
	} else {
		keys = JSONFields(u)
	}
	for i := 0; i < n; i++ {
		f := u.Field(i)
		elems := make([]Static, fieldParts)
		elems[fieldName] = l.stringStatic(f.Name())
		elems[fieldKey] = l.stringStatic(keys[i].Key)
		elems[fieldOffset] = &Const{Typ: l.UintType, Bits: uint64(offsets[i])}
		if f.Exported() {
			elems[fieldTyp] = l.openPartOf(d, f.Type())
		} else {
			elems[fieldTyp] = l.partOf(f.Type())
		}
		elems[fieldFlags] = &Const{Typ: Uint8Type, Bits: uint64(keys[i].Flags)}
		list.Elems = append(list.Elems, &StaticList{Typ: ft, Elems: elems})
	}
	return l.fieldTable(d, "_fields", arr, list, n)
}

// fieldTable stores a table of fields as a global with the name of d and
// the suffix, and returns the slice of its n elements.
func (l *lowerer) fieldTable(d *typeDesc, suffix string, arr *Array, list *StaticList, n int) Static {
	table := &Global{Symbol: d.global.Symbol + suffix, Type: arr, Init: list, ReadOnly: true}
	l.symbols[table.Symbol] = "the fields of a type"
	l.prog.Globals = append(l.prog.Globals, table)
	count := l.intConst(int64(n))
	return &StaticList{Typ: l.SliceType, Elems: []Static{&GlobalAddr{Global: table}, count, count}}
}

// shapeJSON writes the table of the fields that encoding/json writes for
// the struct type u, the type of d, which has embedded fields: the fields
// of u and of the structs that it embeds, each with the embedded fields
// that lead to it (SPEC §21). When no field is left, the table has one
// entry that JSON skips, so that it is not the table of a struct without
// embedded fields, which is the one of its fields.
func (l *lowerer) shapeJSON(d *typeDesc, u *types.Struct, flat []FlatField) Static {
	ft := l.shapeFieldType()
	via := l.shapeViaType()
	list := &StaticList{}
	for k, f := range flat {
		holder := f.Structs[len(f.Structs)-1]
		sf := holder.Field(f.Index[len(f.Index)-1])
		elems := make([]Static, fieldParts)
		elems[fieldName] = l.stringStatic(sf.Name())
		elems[fieldKey] = l.stringStatic(f.Key)
		elems[fieldOffset] = &Const{Typ: l.UintType, Bits: uint64(l.Offsetsof(holder)[f.Index[len(f.Index)-1]])}
		if sf.Exported() {
			elems[fieldTyp] = l.openPartOf(d, sf.Type())
		} else {
			elems[fieldTyp] = l.partOf(sf.Type())
		}
		elems[fieldFlags] = &Const{Typ: Uint8Type, Bits: uint64(f.Flags)}
		if steps := len(f.Index) - 1; steps > 0 {
			varr := &Array{Len: int64(steps), Elem: via}
			vlist := &StaticList{Typ: varr}
			for j := 0; j < steps; j++ {
				step := f.Structs[j].Field(f.Index[j])
				flags := FieldEmbedded
				if step.Exported() {
					flags |= FieldExported
				}
				vlist.Elems = append(vlist.Elems, &StaticList{Typ: via, Elems: []Static{
					viaName:   l.stringStatic(step.Name()),
					viaOffset: &Const{Typ: l.UintType, Bits: uint64(l.Offsetsof(f.Structs[j])[f.Index[j]])},
					viaTyp:    l.partOf(step.Type()),
					viaFlags:  &Const{Typ: Uint8Type, Bits: uint64(flags)},
				}})
			}
			table := &Global{Symbol: d.global.Symbol + "_via" + strconv.Itoa(k), Type: varr, Init: vlist, ReadOnly: true}
			l.symbols[table.Symbol] = "the embedded fields that lead to a field"
			l.prog.Globals = append(l.prog.Globals, table)
			count := l.intConst(int64(steps))
			elems[fieldVia] = &StaticList{Typ: l.SliceType, Elems: []Static{&GlobalAddr{Global: table}, count, count}}
		}
		list.Elems = append(list.Elems, &StaticList{Typ: ft, Elems: elems})
	}
	if len(flat) == 0 {
		elems := make([]Static, fieldParts)
		for i := 0; i < u.NumFields(); i++ {
			if f := u.Field(i); f.Embedded() {
				elems[fieldName] = l.stringStatic(f.Name())
				elems[fieldKey] = l.stringStatic(f.Name())
				elems[fieldOffset] = &Const{Typ: l.UintType, Bits: uint64(l.Offsetsof(u)[i])}
				elems[fieldTyp] = l.partOf(f.Type())
				break
			}
		}
		elems[fieldFlags] = &Const{Typ: Uint8Type, Bits: uint64(FieldSkip | FieldEmbedded)}
		list.Elems = append(list.Elems, &StaticList{Typ: ft, Elems: elems})
	}
	arr := &Array{Len: int64(len(list.Elems)), Elem: ft}
	list.Typ = arr
	return l.fieldTable(d, "_json", arr, list, len(list.Elems))
}

// hasEmbedded reports whether a field of the struct type u is embedded.
func hasEmbedded(u *types.Struct) bool {
	for i := 0; i < u.NumFields(); i++ {
		if u.Field(i).Embedded() {
			return true
		}
	}
	return false
}

// A JSONField says how encoding/json names one field of a struct.
type JSONField struct {
	Key   string // the name in JSON
	Flags int    // FieldExported and the others
}

// jsonTag returns the part of the tag of the field i of u that
// encoding/json reads.
func jsonTag(u *types.Struct, i int) string {
	if written := u.Tag(i); written != "" {
		if text, err := strconv.Unquote(written); err == nil {
			return reflect.StructTag(text).Get("json")
		}
	}
	return ""
}

// jsonOptions adds the flags of the options of a tag to flags, for a
// field of the type t.
func jsonOptions(flags int, options string, t types.Type) int {
	for options != "" {
		var option string
		option, options, _ = strings.Cut(options, ",")
		switch option {
		case "omitempty":
			flags |= FieldOmitEmpty
		case "omitzero":
			flags |= FieldOmitZero
		case "string":
			if quotable(t) {
				flags |= FieldQuoted
			}
		}
	}
	return flags
}

// JSONFields returns, for every field of the struct type u, its name in
// JSON and its flags, by the rules of Go's encoding/json for a struct
// without embedded fields: a field that is not exported has no place in
// JSON, nor has one with the tag `json:"-"`; the name is the one of the
// tag when the tag has a name that is valid, and the name of the field
// otherwise; of two fields with one name the one whose name comes from
// its tag stays, and none of them when both or neither do. A struct with
// embedded fields has JSONFlat and the fields that directFields tells.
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
		tag := jsonTag(u, i)
		if tag == "-" {
			fields[i].Flags |= FieldSkip
			continue
		}
		name, options, _ := strings.Cut(tag, ",")
		if validJSONName(name) {
			fields[i].Key = name
			tagged[i] = true
		}
		fields[i].Flags = jsonOptions(fields[i].Flags, options, f.Type())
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

// A FlatField is a field that encoding/json writes for a struct that has
// embedded fields: a field of the struct itself, or one that it has from an
// embedded struct, at any depth (Go's typeFields).
type FlatField struct {
	JSONField
	// Index is the path to the field: the number of the embedded field to go
	// through at each level, and the number of the field itself last.
	Index []int
	// Structs has the struct that the field of each number of Index is in.
	Structs []*types.Struct
	tagged  bool // the name comes from the tag
}

// JSONFlat returns the fields that encoding/json writes and reads for the
// struct type typ, which has embedded fields, in the order of their paths:
// Go's typeFields. A name that fields of several depths have belongs to the
// one that is nearest; of those of one depth the one whose name comes from
// its tag, and none when there are several or none of them; an embedded
// struct without a name in its tag has its fields in place of itself, and
// an embedded field that is not exported and no struct has none.
func JSONFlat(typ types.Type) []FlatField {
	type queued struct {
		typ     types.Type
		index   []int
		structs []*types.Struct
	}
	type counted struct {
		typ types.Type
		n   int
	}
	same := func(list []counted, t types.Type) int {
		for i := range list {
			if types.Identical(list[i].typ, t) {
				return i
			}
		}
		return -1
	}
	var current []queued
	next := []queued{{typ: typ}}
	var count, nextCount []counted // how often a type was queued at the level before
	var visited []types.Type
	var fields []FlatField
	for len(next) > 0 {
		current, next = next, nil
		count, nextCount = nextCount, nil
		for _, f := range current {
			seen := false
			for _, v := range visited {
				seen = seen || types.Identical(v, f.typ)
			}
			if seen {
				continue
			}
			visited = append(visited, f.typ)
			u := f.typ.Underlying().(*types.Struct)
			structs := append(slices.Clone(f.structs), u)
			// Scan f.typ for fields to include.
			for i := 0; i < u.NumFields(); i++ {
				sf := u.Field(i)
				if sf.Embedded() {
					t := sf.Type()
					if p, ok := t.(*types.Pointer); ok {
						t = p.Elem()
					}
					if _, isStruct := t.Underlying().(*types.Struct); !sf.Exported() && !isStruct {
						// Ignore embedded fields of unexported non-struct types.
						continue
					}
					// Do not ignore embedded fields of unexported struct types
					// since they may have exported fields.
				} else if !sf.Exported() {
					// Ignore unexported non-embedded fields.
					continue
				}
				tag := jsonTag(u, i)
				if tag == "-" {
					continue
				}
				name, options, _ := strings.Cut(tag, ",")
				if !validJSONName(name) {
					name = ""
				}
				index := append(slices.Clone(f.index), i)

				ft := sf.Type()
				if p, ok := ft.(*types.Pointer); ok {
					// Follow pointer.
					ft = p.Elem()
				}
				_, isStruct := ft.Underlying().(*types.Struct)

				// Record found field and index sequence.
				if name != "" || !sf.Embedded() || !isStruct {
					field := FlatField{Index: index, Structs: structs, tagged: name != ""}
					field.Key = name
					if name == "" {
						field.Key = sf.Name()
					}
					if sf.Exported() {
						field.Flags = FieldExported
					}
					field.Flags = jsonOptions(field.Flags, options, sf.Type())
					fields = append(fields, field)
					if k := same(count, f.typ); k >= 0 && count[k].n > 1 {
						// If there were multiple instances, add a second,
						// so that the annihilation code will see a duplicate.
						// It only cares about the distinction between 1 and 2,
						// so don't bother generating any more copies.
						fields = append(fields, field)
					}
					continue
				}

				// Record new anonymous struct to explore in next round.
				k := same(nextCount, ft)
				if k < 0 {
					nextCount = append(nextCount, counted{ft, 0})
					k = len(nextCount) - 1
				}
				nextCount[k].n++
				if nextCount[k].n == 1 {
					next = append(next, queued{typ: ft, index: index, structs: structs})
				}
			}
		}
	}

	// Sort the fields by name, breaking ties with depth, then with "name
	// came from json tag", then with the index sequence.
	slices.SortStableFunc(fields, func(a, b FlatField) int {
		if c := cmp.Compare(a.Key, b.Key); c != 0 {
			return c
		}
		if c := cmp.Compare(len(a.Index), len(b.Index)); c != 0 {
			return c
		}
		if a.tagged != b.tagged {
			if a.tagged {
				return -1
			}
			return +1
		}
		return slices.Compare(a.Index, b.Index)
	})

	// Delete all fields that are hidden by the Go rules for embedded fields,
	// except that fields with JSON tags are promoted: loop over the names,
	// and for each choose the one dominant field that survives.
	out := fields[:0]
	for advance, i := 0, 0; i < len(fields); i += advance {
		fi := fields[i]
		for advance = 1; i+advance < len(fields); advance++ {
			if fields[i+advance].Key != fi.Key {
				break
			}
		}
		if advance == 1 { // Only one field with this name
			out = append(out, fi)
			continue
		}
		// The first field is the dominant one, unless two are at the top
		// level, both tagged or neither.
		if first, second := fields[i], fields[i+1]; len(first.Index) == len(second.Index) && first.tagged == second.tagged {
			continue
		}
		out = append(out, fi)
	}
	fields = out
	slices.SortFunc(fields, func(a, b FlatField) int { return slices.Compare(a.Index, b.Index) })
	return fields
}

// directFields returns, for every field of the struct type u, which has
// embedded fields, what the table of its fields says: the name and the
// flags of the field in JSON, as flat has it, FieldSkip for a field that
// JSON has not (a field that is not exported, one with the tag `json:"-"`,
// one whose name another field has), FieldEmbedded for an embedded field.
// An embedded struct that JSON writes in place of itself has no FieldSkip,
// since what is behind it is part of the value that JSON reads and writes.
func directFields(u *types.Struct, flat []FlatField) []JSONField {
	fields := make([]JSONField, u.NumFields())
	for i := range fields {
		f := u.Field(i)
		fields[i].Key = f.Name()
		if f.Exported() {
			fields[i].Flags = FieldExported
		}
		if f.Embedded() {
			fields[i].Flags |= FieldEmbedded
		}
		found := false
		for _, ff := range flat {
			if len(ff.Index) == 1 && ff.Index[0] == i {
				fields[i].Key = ff.Key
				fields[i].Flags |= ff.Flags
				found = true
			}
		}
		if found {
			continue
		}
		if f.Embedded() {
			t := f.Type()
			if p, ok := t.(*types.Pointer); ok {
				t = p.Elem()
			}
			_, isStruct := t.Underlying().(*types.Struct)
			if jsonTag(u, i) != "-" && isStruct {
				continue // its fields are in the list of JSON
			}
		}
		fields[i].Flags |= FieldSkip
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
