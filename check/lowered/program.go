// Package lowered reads the lowered form of a program from its file, and writes
// it back. The format is docs/qualification/LOWERED.md, and this package was
// written from that document alone: it is a part of the validator (SPEC §22.5),
// which shares no code with the compiler that wrote the file.
package lowered

import "slices"

// Kind says what a type is.
type Kind uint8

// The kinds of types.
const (
	Void Kind = iota
	Int8
	Int16
	Int32
	Int64
	Uint8
	Uint16
	Uint32
	Uint64
	Float32
	Float64
	Bool
	Ptr
	Pointer
	Array
	Func
	Struct
)

// Type is a type. Two types of one Program are the same type when they are the
// same pointer, or when both are slices or dynamic arrays of strict C whose
// elements are the same type (Same).
type Type struct {
	Kind   Kind
	Elem   *Type       // of a Pointer and an Array
	Len    int64       // of an Array
	Params []*Type     // of a Func
	Result *Type       // of a Func
	Struct *StructType // of a Struct
	text   string
	short  bool // an address of 32 bits
}

// String is the type as the file writes it.
func (t *Type) String() string { return t.text }

// Size is how many bytes a value of the type has.
func (t *Type) Size() int64 {
	switch t.Kind {
	case Void:
		return 0
	case Int8, Uint8, Bool:
		return 1
	case Int16, Uint16:
		return 2
	case Int32, Uint32, Float32:
		return 4
	case Array:
		return t.Len * t.Elem.Size()
	case Struct:
		return t.Struct.Size
	default:
		if t.short {
			return 4
		}
		return 8
	}
}

// Address is the type of an address of anything that has so many bytes, 8 or 4.
func Address(size int64) *Type { return &Type{Kind: Ptr, text: "ptr", short: size == 4} }

// Align is the alignment of the type in bytes.
func (t *Type) Align() int64 {
	switch t.Kind {
	case Void:
		return 1
	case Array:
		return t.Elem.Align()
	case Struct:
		return t.Struct.Align
	default:
		return t.Size()
	}
}

// Signed says whether the type is an integer with a sign.
func (t *Type) Signed() bool { return t.Kind >= Int8 && t.Kind <= Int64 }

// Integer says whether the type is an integer.
func (t *Type) Integer() bool { return t.Kind >= Int8 && t.Kind <= Uint64 }

// Float says whether the type is a number of IEEE 754.
func (t *Type) Float() bool { return t.Kind == Float32 || t.Kind == Float64 }

// Address says whether a value of the type is an address.
func (t *Type) Address() bool { return t.Kind == Ptr || t.Kind == Pointer || t.Kind == Func }

// Aggregate says whether a value of the type is a struct or an array, which is
// passed by its address.
func (t *Type) Aggregate() bool { return t.Kind == Struct || t.Kind == Array }

// Same says whether two types are one type.
func Same(a, b *Type) bool { return same(a, b, nil) }

// same is Same for types that may be parts of themselves: a slice whose elements
// are such slices. The pairs that are being compared count as the same; if they
// are not, another part of them says so.
func same(a, b *Type, open [][2]*Type) bool {
	if a == b {
		return true
	}
	if a.Kind != b.Kind {
		return false
	}
	switch a.Kind {
	case Pointer:
		return same(a.Elem, b.Elem, open)
	case Array:
		return a.Len == b.Len && same(a.Elem, b.Elem, open)
	case Func:
		if len(a.Params) != len(b.Params) || !same(a.Result, b.Result, open) {
			return false
		}
		for i := range a.Params {
			if !same(a.Params[i], b.Params[i], open) {
				return false
			}
		}
		return true
	case Struct:
		x, y := a.Struct, b.Struct
		if x.Of == nil || y.Of == nil || x.Dynamic != y.Dynamic {
			return false
		}
		pair := [2]*Type{a, b}
		return slices.Contains(open, pair) || same(x.Of, y.Of, append(slices.Clone(open), pair))
	default:
		return false
	}
}

// StructType is a struct of the file.
type StructType struct {
	Name    string
	Size    int64
	Align   int64
	Builtin bool
	Packed  bool
	Union   bool  // whether the fields overlap at offset zero
	Vector  *Type // the array of the elements of a vector, or nil
	Of      *Type // the elements of a slice or a dynamic array of strict C, or nil
	Dynamic bool  // whether Of is of a dynamic array
	Fields  []Field
	Type    *Type
}

// Field is a field of a struct.
type Field struct {
	Name   string
	Type   *Type
	Offset int64
}

// File is a source file, for the positions.
type File struct {
	Number int
	Name   string
}

// Pos is a position in a source file. The zero Pos is none.
type Pos struct {
	File, Line, Column int
}

// Data is constant bytes.
type Data struct {
	Name  string
	Bytes string
}

// Global is a variable of the program, or a constant value with an address.
type Global struct {
	Name     string
	Type     *Type
	ReadOnly bool
	Extern   string   // the symbol of a constant of a header of C
	Names    []string // more names of its address, which other files see
	EndNames []string // names of the address behind its last byte
	Value    *Expr    // what it starts with, or nil for bytes that are all 0
}

// Local is a parameter or a variable of a function.
type Local struct {
	Name  string
	Type  *Type
	Param bool
	Temp  bool
	Index int // its place among the parameters, or among the variables
}

// Function is a function of the program.
type Function struct {
	Name     string // its symbol
	Text     string // its name for people
	Params   []*Local
	Vars     []*Local
	Result   *Type
	Type     *Type // func(...) of the parameters and the result
	Extern   string
	Variadic int    // of a function of C with a "...": how many parameters stand in front of it; else 0
	Module   string // the module or the library that has the function Extern (//vare:import)
	Export   string
	CPU      string
	Context  *Local
	Pos      Pos
	HasBody  bool
	Body     []*Stmt
	names    map[string]*Local
	bodyLine int
}

// StmtOp says what a statement does.
type StmtOp uint8

// The statements.
const (
	Assign StmtOp = iota
	Call
	Atomic
	If
	Loop
	Block
	Break
	Return
	Panic
)

// Stmt is a statement.
type Stmt struct {
	Op     StmtOp
	Pos    Pos
	Place  *Expr   // where the result goes: of Assign, and of a Call or an Atomic that keeps it
	Value  *Expr   // of Assign, If and Return; the callee of Call
	Args   []*Expr // of Call and Panic, and of Atomic with the address first
	Word   string  // of Atomic, the operation; of Panic, the kind; of Loop, Block and Break, the label
	Site   int     // of Call: its entry of the sites, from 0, or -1
	Body   []*Stmt // of If, Loop and Block
	Else   []*Stmt // of If
	IsElse bool    // of If: whether the file has an else
	NotNil bool    // of If: the file has the line "notnil", which is this if with a panic in it
	At     int     // of Panic: the number behind "at", or 0
}

// Number is what a panic gives to the function of the line "check": the number of its
// kind, and 256 times that of its place.
func (s *Stmt) Number() int { return slices.Index(PanicKinds(), s.Word) + 1 + 256*s.At }

// Op says what an expression is.
type Op uint8

// The expressions. The first five are places.
const (
	LocalVar Op = iota
	GlobalVar
	Deref
	FieldOf
	Element
	AddressOf
	Const    // a number, a truth value, an address that is a number, nil
	Zero     // zero(T)
	FuncAddr // fn(@x)
	DataAddr // data(@x)
	Unary    // an operation on one value
	Binary   // an operation on two values
	Convert
	Saturate
	CPUFeatures
	List // a start value of a struct or an array
)

// Form says how the file writes a constant.
type Form uint8

// The forms of a constant.
const (
	Number Form = iota // 12, 12:uint8, 1.5:float32
	Truth              // true, false
	Nil                // nil:T
	Bits               // bits(0x..., T)
)

// Expr is a place or a value.
type Expr struct {
	Op     Op
	Type   *Type
	X, Y   *Expr
	Local  *Local
	Global *Global
	Func   *Function
	Data   *Data
	Field  int    // the index of the field
	Word   string // the operation of Unary and Binary; the reason of Convert, or ""
	Bits   uint64 // of Const: an integer as 64 bits, a float as those of a float64
	Form   Form
	List   []*Expr // nil for an entry whose bytes are 0
}

// IsPlace says whether the expression is a place.
func (e *Expr) IsPlace() bool { return e.Op <= Element }

// Site is an entry of the table of the memory operations of a test.
type Site struct {
	Text         string
	Line, Column int
}

// Counter is what a counter of statements counts.
type Counter struct {
	Text                             string
	Line, Column, EndLine, EndColumn int
}

// Renamed is a symbol that strict C shortened.
type Renamed struct {
	New, Old string
}

// The sanitizers that a line `sanitize` can name.
const (
	SanitizeAddress = "address"
	SanitizeThread  = "thread"
)

// Program is a whole lowered program.
type Program struct {
	Word    int64    // how many bytes an address has: 8, or 4 for a processor whose word has 32 bits
	Target  string   // what the program was built for
	Entry   string   // the name of -entry, where an executable of a freestanding program starts, or ""
	Base    uint64   // the address of -base, or 0
	Written []string // the assembly files and the C files that are a part of the program

	// Sanitizer is SanitizeAddress or SanitizeThread for a build with one, or "".
	Sanitizer string

	Files      []File
	Types      []*StructType
	Data       []*Data
	Globals    []*Global
	Functions  []*Function
	Inits      []*Function
	Start      *Function
	Check      *Function
	Thread     *Function
	AsanReport *Function
	Shapes     []*Type
	Sites      []Site
	Counters   []Counter
	Renamed    []Renamed

	types     map[string]*Type
	structs   map[string]*StructType
	data      map[string]*Data
	globals   map[string]*Global
	functions map[string]*Function
}

// Function returns the function with the symbol, or nil.
func (p *Program) Function(name string) *Function { return p.functions[name] }

// Global returns the variable with the symbol, or nil.
func (p *Program) Global(name string) *Global { return p.globals[name] }

// Struct returns the struct with the name, or nil.
func (p *Program) Struct(name string) *StructType { return p.structs[name] }

// PanicKinds are the kinds of panic in the order of their numbers, from 1.
func PanicKinds() []string {
	return []string{"DivideByZero", "IndexOutOfRange", "SliceOutOfRange", "NegativeShift", "Unreachable",
		"NilInterface", "NilFunc", "StringSliceOutOfRange", "UintOutOfRange", "MaxOutOfRange", "NilPointer"}
}
