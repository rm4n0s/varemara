package lower

import (
	"strconv"

	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/types"
)

// What a debugger is told of the variables of a function (SPEC §25.5, step
// 43.2). The lowered form has no names of the source and its types are the
// ones of a machine: a slice has no element and a map is a pointer. With
// Options.Debug the lowering keeps what a debugger needs beside each variable
// that the source declared, and nothing else of the program changes: no
// statement, no local, no type of the program is added or moved by it.

// A DebugKind is what a DebugType is.
type DebugKind uint8

// The kinds of a DebugType.
const (
	DebugBool    DebugKind = iota + 1 // a truth value in one byte
	DebugInt                          // a signed integer of Size bytes
	DebugUint                         // an unsigned integer of Size bytes
	DebugFloat                        // a float of Size bytes
	DebugPointer                      // a pointer to Elem, or to nothing when Elem is nil
	DebugStruct                       // Fields, each at its offset
	DebugArray                        // Len elements of Elem
	DebugTypedef                      // a type with a name of its own, which is Elem
	DebugUnion                        // Fields, all at offset zero
)

// A DebugType is a type of the source as a debugger shows it: with its name,
// and with the structs that SPEC §21 gives to a string, a slice, a dynamic
// array, an interface, a map, an error and a function value. A type is made
// once, so that two variables of one type point to one DebugType.
type DebugType struct {
	Kind   DebugKind
	Name   string // as the source writes the type: main.Point, []int, map[string]int
	Size   int64
	Align  int64
	Elem   *DebugType
	Len    int64        // of an array
	Fields []DebugField // of a struct
}

// A DebugField is a member of a struct of a DebugType.
type DebugField struct {
	Name string
	Type *DebugType
	Off  int64
}

// A VarDebug is what a debugger is told of a parameter or a variable that the
// source declared.
type VarDebug struct {
	Name  string // as the source writes it
	Type  *DebugType
	Param bool // a parameter or the receiver, and no result
	// From and To are the place in the source where the name is visible: from
	// the end of its declaration to the end of its block. Both are NoPos for a
	// parameter and a named result, which are visible in the whole function.
	From, To source.Pos
}

// debugState is what the lowering keeps of the types that it described.
type debugState struct {
	byName map[string]*DebugType       // a type that is no type with a name, by what the source calls it
	named  map[*types.Named]*DebugType // a type with a name, by the type
	basic  map[string]*DebugType
	rt     map[string]*DebugType // the types of the runtime that the printers read
	recs   []debugRec            // the variables noted so far
}

// The kinds of a variable that a debugger is told of.
const (
	debugLocal  = iota // declared in the body: visible from its declaration to the end of its block
	debugParam         // a parameter or the receiver
	debugResult        // a named result
)

// debugVar notes for the debugger the local of the parameter or variable v,
// when the lowering is asked to (Options.Debug).
func (l *lowerer) debugVar(local *Local, v *types.Var, kind int) {
	if !l.opts.Debug || v == nil || v.Name() == "" || v.Name() == "_" || local.Debug != nil {
		return
	}
	d := &VarDebug{Name: v.Name(), Param: kind == debugParam}
	if kind == debugLocal {
		if scope := v.Parent(); scope != nil && v.ScopeStart().IsValid() && scope.End().IsValid() {
			d.From, d.To = v.ScopeStart(), scope.End()
			if scope.IsFunc() {
				// The scope of a function ends where its signature does, and
				// the names of its body are visible to the end of the body:
				// finishFunc knows where that is.
				d.To = bodyEnd
			}
		}
	}
	local.Debug = d
	l.dbg.recs = append(l.dbg.recs, debugRec{d, v})
}

// A debugRec is a variable whose type is described when the program is
// lowered: describing a type asks for the lowered type, which may be one that
// nothing else of the program uses, and the program must not change for it.
type debugRec struct {
	debug *VarDebug
	v     *types.Var
}

// finishDebug gives every variable that was noted its type. The structs that
// this makes for types that nothing else uses are not a part of the program.
func (l *lowerer) finishDebug() {
	if !l.opts.Debug {
		return
	}
	n := len(l.prog.Types)
	for _, r := range l.dbg.recs {
		r.debug.Type = l.debugType(r.v.Type())
	}
	l.prog.Types = l.prog.Types[:n]
}

// bodyEnd stands for the end of the body of the function in VarDebug.To until
// the body is lowered (finishFunc).
const bodyEnd source.Pos = -1

// debugBody gives the names that are visible to the end of the body of the
// function being lowered their end, which is the end of body.
func (l *lowerer) debugBody(end source.Pos) {
	if !l.opts.Debug {
		return
	}
	for _, local := range l.fn.Locals {
		if d := local.Debug; d != nil && d.To == bodyEnd {
			d.To = end
		}
	}
}

// debugBasic returns a type of a machine, once.
func (l *lowerer) debugBasic(kind DebugKind, name string, size int64) *DebugType {
	if l.dbg.basic == nil {
		l.dbg.basic = map[string]*DebugType{}
	}
	if t := l.dbg.basic[name]; t != nil {
		return t
	}
	t := &DebugType{Kind: kind, Name: name, Size: size, Align: size}
	l.dbg.basic[name] = t
	return t
}

// debugStruct makes a struct from members that lie one behind the other, with
// the padding of C.
func debugStruct(name string, members ...DebugField) *DebugType {
	t := &DebugType{Kind: DebugStruct, Name: name, Align: 1}
	var off int64
	for _, m := range members {
		a := max(m.Type.Align, 1)
		off = (off + a - 1) / a * a
		t.Fields = append(t.Fields, DebugField{Name: m.Name, Type: m.Type, Off: off})
		off += m.Type.Size
		t.Align = max(t.Align, a)
	}
	t.Size = (off + t.Align - 1) / t.Align * t.Align
	return t
}

func (l *lowerer) debugPointer(elem *DebugType) *DebugType {
	return &DebugType{Kind: DebugPointer, Size: l.Word(), Align: l.Word(), Elem: elem}
}

// debugRuntime returns the description of a struct of the runtime that the
// printers of a debugger read, by its name: what SPEC §21 gives it, as far as
// they read it.
func (l *lowerer) debugRuntime(name string) *DebugType {
	if t := l.dbg.rt[name]; t != nil {
		return t
	}
	if l.dbg.rt == nil {
		l.dbg.rt = map[string]*DebugType{}
	}
	word := l.debugBasic(DebugInt, "int", 8)
	uword := l.debugBasic(DebugUint, "uintptr", 8)
	str := l.debugType(types.Typ[types.String])
	var t *DebugType
	switch name {
	case "runtime.Tag":
		t = debugStruct(name, DebugField{Name: "Name", Type: str}, DebugField{Name: "Func", Type: str}, DebugField{Name: "Pkg", Type: str})
	case "runtime.Site":
		t = debugStruct(name,
			DebugField{Name: "Tag", Type: l.debugPointer(l.debugRuntime("runtime.Tag"))},
			DebugField{Name: "Message", Type: str}, DebugField{Name: "File", Type: str},
			DebugField{Name: "Line", Type: word}, DebugField{Name: "Fn", Type: l.debugPointer(nil)})
	case "runtime.ErrorRecord":
		t = debugStruct(name,
			DebugField{Name: "Site", Type: l.debugPointer(l.debugRuntime("runtime.Site"))},
			DebugField{Name: "Alloc", Type: l.debugInterface("mem.Allocator")},
			DebugField{Name: "NSteps", Type: word}, DebugField{Name: "NMeta", Type: word})
	case "runtime.Type":
		// The first fields of the description of a type, which is all that
		// the printers read: its name.
		t = debugStruct(name, DebugField{Name: "Name", Type: str}, DebugField{Name: "Size", Type: uword}, DebugField{Name: "Align", Type: uword})
	case "runtime.Itab":
		typ := l.debugPointer(l.debugRuntime("runtime.Type"))
		t = debugStruct(name, DebugField{Name: "Iface", Type: typ}, DebugField{Name: "Typ", Type: typ})
	}
	if t == nil {
		return nil
	}
	l.dbg.rt[name] = t
	return t
}

// debugInterface returns the struct of an interface value: the table of the
// methods and the data (SPEC §21).
func (l *lowerer) debugInterface(name string) *DebugType {
	return debugStruct(name,
		DebugField{Name: "tab", Type: l.debugPointer(l.debugRuntime("runtime.Itab"))},
		DebugField{Name: "data", Type: l.debugPointer(nil)})
}

// debugType returns the description of the type t of the source.
func (l *lowerer) debugType(t types.Type) *DebugType {
	name := types.TypeString(t, packageName)
	if named, ok := t.(*types.Named); ok {
		if d := l.dbg.named[named]; d != nil {
			return d
		}
		return l.debugNamed(named, name)
	}
	if d := l.dbg.byName[name]; d != nil {
		return d
	}
	if l.dbg.byName == nil {
		l.dbg.byName = map[string]*DebugType{}
	}
	d := l.debugMake(t, name)
	l.dbg.byName[name] = d
	return d
}

// debugNamed describes a type with a name.
func (l *lowerer) debugNamed(t *types.Named, name string) *DebugType {
	if l.dbg.named == nil {
		l.dbg.named = map[*types.Named]*DebugType{}
	}
	lowered := l.typ(t)
	if st, ok := t.Underlying().(*types.Struct); ok {
		// The struct is registered before its fields are made, since they may
		// point back to it.
		d := &DebugType{Kind: DebugStruct, Name: name, Size: l.SizeOf(lowered), Align: l.AlignOf(lowered)}
		l.dbg.named[t] = d
		l.debugFields(d, st, lowered)
		return d
	}
	d := &DebugType{Kind: DebugTypedef, Name: name, Size: l.SizeOf(lowered), Align: l.AlignOf(lowered)}
	l.dbg.named[t] = d
	d.Elem = l.debugType(t.Underlying())
	return d
}

// debugFields gives the struct d the members of the struct type st, which the
// lowered struct has at its offsets.
func (l *lowerer) debugFields(d *DebugType, st *types.Struct, lowered Type) {
	ls, ok := lowered.(*Struct)
	if !ok || len(ls.Fields) != st.NumFields() {
		return
	}
	if ls.Union {
		d.Kind = DebugUnion
	}
	for i := 0; i < st.NumFields(); i++ {
		f := st.Field(i)
		d.Fields = append(d.Fields, DebugField{Name: ls.Fields[i].Name, Type: l.debugType(f.Type()), Off: l.OffsetOf(ls, i)})
	}
}

// debugMake describes a type that has no name of its own.
func (l *lowerer) debugMake(t types.Type, name string) *DebugType {
	word := l.debugBasic(DebugInt, "int", 8)
	switch t := t.(type) {
	case *types.Basic:
		return l.debugBasicType(t)
	case *types.Pointer:
		d := &DebugType{Kind: DebugPointer, Name: name, Size: l.Word(), Align: l.Word()}
		l.dbg.byName[name] = d // a pointer to a type that holds the pointer
		d.Elem = l.debugType(t.Elem())
		return d
	case *types.Array:
		elem := l.debugType(t.Elem())
		return &DebugType{Kind: DebugArray, Name: name, Size: elem.Size * t.Len(), Align: elem.Align, Elem: elem, Len: t.Len()}
	case *types.Slice:
		return debugStruct(name,
			DebugField{Name: "data", Type: l.debugPointer(l.debugType(t.Elem()))},
			DebugField{Name: "len", Type: word}, DebugField{Name: "cap", Type: word})
	case *types.Dynamic:
		return debugStruct(name,
			DebugField{Name: "data", Type: l.debugPointer(l.debugType(t.Elem()))},
			DebugField{Name: "len", Type: word}, DebugField{Name: "cap", Type: word},
			DebugField{Name: "alloc", Type: l.debugInterface("mem.Allocator")})
	case *types.Map:
		return l.debugMap(t, name)
	case *types.Interface:
		return l.debugInterface(name)
	case *types.Signature:
		return debugStruct(name, DebugField{Name: "code", Type: l.debugPointer(nil)}, DebugField{Name: "env", Type: l.debugPointer(nil)})
	case *types.Struct:
		lowered := l.typ(t)
		d := &DebugType{Kind: DebugStruct, Name: name, Size: l.SizeOf(lowered), Align: l.AlignOf(lowered)}
		l.dbg.byName[name] = d
		l.debugFields(d, t, lowered)
		return d
	case *types.Vector:
		elem := l.debugType(t.Elem())
		return &DebugType{Kind: DebugArray, Name: name, Size: elem.Size * int64(t.Len()), Align: elem.Size * int64(t.Len()), Elem: elem, Len: int64(t.Len())}
	case *types.Mask:
		elem := l.debugBasic(DebugUint, "uint"+strconv.Itoa(t.Bits()), int64(t.Bits()/8))
		return &DebugType{Kind: DebugArray, Name: name, Size: elem.Size * int64(t.Len()), Align: elem.Size * int64(t.Len()), Elem: elem, Len: int64(t.Len())}
	}
	return l.debugPointer(nil)
}

// debugMap describes a map: one pointer to the header of the map, which has
// the fields of a runtime.Map (SPEC §21), and whose entries are described
// too, so that a printer can walk them: the number of the entry, the key and
// the value.
func (l *lowerer) debugMap(t *types.Map, name string) *DebugType {
	word := l.debugBasic(DebugInt, "int", 8)
	key, elem := l.debugType(t.Key()), l.debugType(t.Elem())
	keyOff, elemOff, size, align := l.MapEntry(l.typ(t.Key()), l.typ(t.Elem()))
	entry := &DebugType{Kind: DebugStruct, Name: name + ".entry", Size: size, Align: align, Fields: []DebugField{
		{Name: "seq", Type: l.debugBasic(DebugUint, "uint64", 8), Off: 0},
		{Name: "key", Type: key, Off: keyOff},
		{Name: "value", Type: elem, Off: elemOff},
	}}
	header := debugStruct(name+".header",
		DebugField{Name: "alloc", Type: l.debugInterface("mem.Allocator")},
		DebugField{Name: "index", Type: l.debugPointer(nil)},
		DebugField{Name: "entries", Type: l.debugPointer(entry)},
		DebugField{Name: "slots", Type: word}, DebugField{Name: "cap", Type: word},
		DebugField{Name: "used", Type: word}, DebugField{Name: "live", Type: word},
		DebugField{Name: "seq", Type: l.debugBasic(DebugUint, "uint64", 8)},
		DebugField{Name: "rebuilds", Type: word})
	return debugStruct(name, DebugField{Name: "m", Type: l.debugPointer(header)})
}

// debugBasicType describes a predeclared type.
func (l *lowerer) debugBasicType(t *types.Basic) *DebugType {
	switch t.Kind() {
	case types.Bool, types.UntypedBool:
		return l.debugBasic(DebugBool, "bool", 1)
	case types.Int, types.UntypedInt:
		return l.debugBasic(DebugInt, "int", 8)
	case types.Int8:
		return l.debugBasic(DebugInt, "int8", 1)
	case types.Int16:
		return l.debugBasic(DebugInt, "int16", 2)
	case types.Int32, types.UntypedRune:
		return l.debugBasic(DebugInt, "int32", 4)
	case types.Int64:
		return l.debugBasic(DebugInt, "int64", 8)
	case types.Uint:
		return l.debugBasic(DebugUint, "uint", 8)
	case types.Uintptr:
		return l.debugBasic(DebugUint, "uintptr", 8)
	case types.Uint8:
		return l.debugBasic(DebugUint, "uint8", 1)
	case types.Uint16:
		return l.debugBasic(DebugUint, "uint16", 2)
	case types.Uint32:
		return l.debugBasic(DebugUint, "uint32", 4)
	case types.Uint64:
		return l.debugBasic(DebugUint, "uint64", 8)
	case types.Float32:
		return l.debugBasic(DebugFloat, "float32", 4)
	case types.Float64, types.UntypedFloat:
		return l.debugBasic(DebugFloat, "float64", 8)
	case types.Complex64:
		f := l.debugBasic(DebugFloat, "float32", 4)
		return debugStruct("complex64", DebugField{Name: "re", Type: f}, DebugField{Name: "im", Type: f})
	case types.Complex128, types.UntypedComplex:
		f := l.debugBasic(DebugFloat, "float64", 8)
		return debugStruct("complex128", DebugField{Name: "re", Type: f}, DebugField{Name: "im", Type: f})
	case types.String, types.UntypedString:
		return debugStruct("string",
			DebugField{Name: "data", Type: l.debugPointer(l.debugBasic(DebugUint, "uint8", 1))},
			DebugField{Name: "len", Type: l.debugBasic(DebugInt, "int", 8)})
	case types.Route:
		str := l.debugBasicType(types.Typ[types.String])
		return &DebugType{Kind: DebugTypedef, Name: "route", Size: str.Size, Align: str.Align, Elem: str}
	case types.Error:
		// One pointer, to an ErrorRecord, or to a Site with its lowest bit set
		// (SPEC §21).
		return debugStruct("error", DebugField{Name: "rec", Type: l.debugPointer(l.debugRuntime("runtime.ErrorRecord"))})
	case types.Tag:
		return &DebugType{Kind: DebugTypedef, Name: "tag", Size: l.Word(), Align: l.Word(), Elem: l.debugPointer(l.debugRuntime("runtime.Tag"))}
	case types.Place, types.UnsafePointer:
		return &DebugType{Kind: DebugTypedef, Name: t.Name(), Size: l.Word(), Align: l.Word(), Elem: l.debugPointer(nil)}
	}
	return l.debugPointer(nil)
}
