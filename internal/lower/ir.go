package lower

import (
	"github.com/rm4n0s/varemara/internal/cpu"
	"github.com/rm4n0s/varemara/internal/source"
)

// Origin is what the validator has to know of a build besides its files
// (LOWERED.md). The backends do not read it.
type Origin struct {
	Target string // what the program runs on, as -target names it
	Entry  string // the name of -entry, or ""
	Base   uint64 // the address of -base, or 0

	// Sanitizer is SanitizeAddress for a build with -sanitize, SanitizeThread
	// for one with -sanitize-threads, or "".
	Sanitizer string

	Files []string // the assembly files and the C files that are a part of the program
}

// The sanitizers that a build through C can have, as the lowered form names them.
const (
	SanitizeAddress = "address"
	SanitizeThread  = "thread"
)

// A Program is a whole program in the lowered form: the plain operations
// that are left when everything special to Varemara is written out (SPEC
// §16.2). Both backends read it and nothing else.
type Program struct {
	Types   []*Struct // every struct type, the built-in ones first, each once
	Globals []*Global // the variables of the packages and the constant values with an address
	Funcs   []*Func   // every function that the start of the program reaches (SPEC §16.5), in the order of the source; of a piece without a start, every function
	Data    []*Data   // constant bytes, each content once
	Origin  Origin    // the build that the program is of, for the validator (SPEC §22.5)
	Inits   []*Func   // what the start calls, in this order: for each package the function that gives its variables their values, then its functions init

	// Start is the function rt0 of the runtime, which the entry of the
	// program calls with a zero context, the number of arguments and
	// their address; it never returns. For a library (Options.Library) it is
	// libraryStart, which returns. Check is the function of the
	// runtime that a Panic calls, with the context, the kind and three
	// ints, the Args and zeros. Both are nil in a program without the
	// package runtime: a piece of one, in a test.
	Start *Func
	Check *Func

	// Handler is the panic handler of the program (SPEC §22.10), its function
	// with //vare:panic, or nil: the runtime calls it (handler.go).
	Handler *Func

	// Allocator is, with Options.Links, what the keys of the calls of a method of a
	// mem.Allocator start with (CallStmt.Through): "<Allocator>.Alloc".
	Allocator string

	// Thread is the function threadMain of the runtime, which a new
	// thread starts in: the layer to the system calls it there with a
	// zero context and the address that the thread was started with
	// (SPEC §16.6). It is nil in a program that starts no thread.
	Thread *Func

	// AsanReport is the function asanExplain of the runtime, which the
	// callback of the address sanitizer calls with a zero context, the text of
	// the report, the address and the kind of the report (SPEC §27.4). It is
	// nil in a program without Options.Correlate.
	AsanReport *Func

	// CallShapes are the signatures of the calls that the program makes by
	// the address of a function, for the library (runtime.CallFunc,
	// SPEC §24.6): the type of the code that is called, with the context
	// first. The description of a function type and of a method carries
	// the index of its own, and the C backend writes one function for
	// each. Empty in a program that does not reach runtime.CallFunc.
	CallShapes []*FuncPtr

	// Sites is the table of the source positions of the memory operations
	// (SPEC §27.2), made only when Options.Sites is set, for the program of
	// a test that keeps a history: nil otherwise. The entry with the index
	// i has the number i+1, which is what Site of a CallStmt holds. The
	// first entry is the position that is unavailable (SiteUnavailable), so
	// a program with a table has at least that one. Each position is there
	// once.
	Sites []SitePos

	// Counters is the table of the counters of statements (SPEC §22.3,
	// cover.go), made only when Options.CoverFiles is set: the counter with
	// the index i is the word i of the array runtime.cover_counters, and
	// this is where its statements stand. Each place is there once.
	Counters []CoverPos

	// Renamed is what Options.ShortNames changed, in the order of the
	// symbols that it changed.
	Renamed []Renamed

	// Values has, with Options.Links and by the keys of CallStmt.Through, the
	// functions that such a call can reach (links.go).
	Values map[string][]*Func

	words *Layout
}

// Words returns the types of the program that depend on the size of a word.
func (p *Program) Words() *Layout {
	if p.words == nil {
		return Layout64
	}
	return p.words
}

// The values of CallStmt.Site (SPEC §27.2). A number above SiteUnavailable
// is the number of an entry of Program.Sites, and is the position of one
// memory operation of the source.
const (
	// NoSite is the call that carries no site: it is no memory operation of
	// the source, or the program has no table of sites, or the operation
	// is a helper of the runtime or of a package without steps, which has
	// no source operation of its own and works for the one that called it.
	NoSite = 0

	// SiteUnavailable is a memory operation of the source whose position
	// is not known: code that the compiler writes, with no position.
	SiteUnavailable = 1
)

// A SitePos is where a memory operation stands in the source, as a
// diagnostic names a position: the file as the program names it in a trace
// (Options.Files), the line and the column, both from 1. The position that
// is unavailable has no file and the line 0.
type SitePos struct {
	File string
	Line int
	Col  int
}

// SiteAt returns the position that the number id of a site stands for, and
// false for NoSite and for a number that the table does not have. The
// position of SiteUnavailable is returned, with true, as the zero SitePos.
func (p *Program) SiteAt(id int) (SitePos, bool) {
	if id < SiteUnavailable || id > len(p.Sites) {
		return SitePos{}, false
	}
	return p.Sites[id-1], true
}

// A Func is one function.
type Func struct {
	Symbol   string       // the name in the object file and in the C that is written
	Name     string       // the name for people: "main.add"
	Params   []*Local     // the context first (SPEC §21; not when Extern is set), then the parameters, then a pointer for each result when there are several
	Result   Type         // what the function returns, or nil
	Locals   []*Local     // the variables of the body, temporaries included; each starts as zero
	Body     []Stmt       // nil for a function whose body is somewhere else
	HasBody  bool         // the function is defined here, even when Body is empty
	Extern   string       // for a function of C or of assembly (SPEC §14.1): its name there; it has no context parameter and no body
	Variadic int          // with Extern: how many parameters stand before the "..." of the function in C (//vare:variadic, SPEC §14.1), or 0 when it has none
	Export   string       // for a function that C calls (SPEC §13.2): its name there; it has no context parameter and makes an empty one itself
	CPU      cpu.Features // //vare:cpu (SPEC §5.4): the instructions that the function may use besides those of every processor
	OwnCtx   *Local       // with Export: the variable that holds the pointer to that context
	Pos      source.Pos   // the position of its name
	Stub     bool         // the lowering wrote it around another function, whose name it has: for an Itab, or for a function as a value
	Outer    *Func        // with Options.Links, for the function of a function literal: the function that it is written in
	Module   string       // for a function with //vare:import (SPEC §14.6): the module or the library that has it under the name Extern
}

// Context returns the variable that holds the pointer to the context of the
// function, or nil for a function without one.
func (f *Func) Context() *Local {
	if f.OwnCtx != nil || len(f.Params) == 0 || f.Params[0].Type != Layout64.ContextPtr && f.Params[0].Type != Layout32.ContextPtr {
		return f.OwnCtx
	}
	return f.Params[0]
}

// A Local is a parameter or a variable of a function. Its name is unique
// in the function.
type Local struct {
	Name string
	Type Type
	Temp bool // made by the lowering, and not changed again once the statements that give it its value have run

	// Debug is what a debugger is told of a parameter or a variable that the
	// source declared. It is only made with Options.Debug, and no backend
	// writes anything of it but the debug information (SPEC §25.5).
	Debug *VarDebug
}

// A Global is a variable of the program that lives as long as it runs.
type Global struct {
	Symbol   string
	Type     Type
	Init     Static // the value it starts with, or nil for zero
	ReadOnly bool   // nothing assigns to it: the text of a string, for one
	Extern   string // for a constant of a C header (SPEC §14.5): the symbol of the glue file that has the value

	// Names are more names of its address, and EndNames names of the
	// address behind its last byte, that are global symbols of the program:
	// the counters of a freestanding program between vr_cover_start and
	// vr_cover_end (SPEC §22.3).
	Names, EndNames []string
}

// Data is a run of constant bytes with an address.
type Data struct {
	Symbol string
	Bytes  []byte
}

// A Static is a value that is known before the program runs, for the start
// of a Global: a *Const, a *DataAddr, a *FuncAddr, a *GlobalAddr, or a
// *StaticList for a struct or an array.
type Static interface {
	static()
}

// A StaticList is the start value of a struct or of an array: one value
// for each field or element, nil for a zero one.
type StaticList struct {
	Typ   Type
	Elems []Static
}

// A GlobalAddr is the address of a Global as a start value: the
// description of a type in an Itab, for one (SPEC §21).
type GlobalAddr struct {
	Global *Global
}

func (*Const) static()      {}
func (*DataAddr) static()   {}
func (*FuncAddr) static()   {}
func (*GlobalAddr) static() {}
func (*StaticList) static() {}

// A Stmt is a statement. Statements run in order; all that changes memory
// or can end the program is a statement.
type Stmt interface {
	Pos() source.Pos
	stmt()
}

// A Label names a Loop or a Block for the Break statements that leave it.
// Its name is unique in the function.
type Label struct {
	Name string
	Used bool // a Break names it
}

// Assign stores the value Src in the place Dst.
type Assign struct {
	At  source.Pos
	Dst Place
	Src Expr
}

// CallStmt calls the function Fn with Args and stores what it returns in
// Dst, which is nil when nothing is returned or wanted.
//
// Site is NoSite, or, in the program of a test that keeps a history, the
// number of the entry of Program.Sites that says which memory operation of
// the source this call is: the call of the runtime that a new, make, free
// or freeAll comes to, a call of a method of an allocator, the free of an
// error that nothing holds any more. The position is that of the operation
// where it was written, also for a deferred call and for the cleanup that
// a failing exit runs. It changes neither the call, nor what it is given,
// nor the order in which anything runs. The lowering delivers it (step
// 55.2, site.go): it writes the number into the word of the frame of the
// function before the call and NoSite after it, so a backend writes those
// statements as it writes any other and does nothing with this field.
//
// Through is "", or with Options.Links, for a call that is not one of a
// function by its name, the key of the functions that it can reach
// (Program.Values, links.go). No backend reads it.
type CallStmt struct {
	At      source.Pos
	Dst     Place
	Fn      Expr
	Args    []Expr
	Site    int
	Through string
}

// If runs Then when Cond is true, and Else otherwise.
type If struct {
	At   source.Pos
	Cond Expr
	Then []Stmt
	Else []Stmt
}

// Loop runs Body again and again, until a Break with its label.
//
// Limit is the most times that Body runs each time that the loop is entered, when Limited
// is set (looplimit.go). It is no part of what the program does, and the dump and the file
// of a program leave it out.
type Loop struct {
	At      source.Pos
	Label   *Label
	Body    []Stmt
	Limit   int64
	Limited bool
}

// Block runs Stmts once. A Break with its label goes on after the block.
type Block struct {
	At    source.Pos
	Label *Label
	Stmts []Stmt
}

// Break leaves the Loop or Block with the label, which encloses it.
type Break struct {
	At    source.Pos
	Label *Label
}

// Return ends the function, with Value when the function has a result.
type Return struct {
	At    source.Pos
	Value Expr
}

// Panic ends the program through the runtime. It does not return.
type Panic struct {
	At   source.Pos
	Kind PanicKind
	Args []Expr // what the message shows: for IndexOutOfRange the index and the length

	Place int // in a program with a panic handler the number of its line in the table of the runtime, from 1 (handler.go); else 0
}

// NilCheck ends the program, as the Panic of the kind NilPointer does, when the
// pointer Ptr is nil. It is only in a program that is lowered with
// Options.NilChecks (nilcheck.go).
type NilCheck struct {
	At  source.Pos
	Ptr Expr // a variable, a field of one or a constant

	Place int // that of the Panic
}

// Panic returns what the check does when the pointer is nil.
func (s *NilCheck) Panic() *Panic { return &Panic{At: s.At, Kind: NilPointer, Place: s.Place} }

// Atomic is one operation on the value that Addr points to, an integer
// or a pointer, which no other thread sees half done and which every
// thread sees in one order (SPEC §12.2). Load stores the value in Dst.
// Store writes Args[0]. Swap writes Args[0] and stores the value from
// before in Dst. Add adds Args[0] and stores the new value in Dst. And
// and Or combine the value with Args[0] and store the value from before
// in Dst. CompareAndSwap writes Args[1] when the value is Args[0], and
// stores in Dst, a Bool, whether it did. Dst is nil for Store and for
// RegisterStore.
type Atomic struct {
	At   source.Pos
	Op   AtomicOp
	Dst  Place
	Addr Expr
	Args []Expr
}

// An AtomicOp is what an Atomic does.
type AtomicOp int

// The atomic operations.
const (
	AtomicLoad AtomicOp = iota + 1
	AtomicStore
	AtomicSwap
	AtomicAdd
	AtomicAnd
	AtomicOr
	AtomicCompareAndSwap

	// RegisterLoad and RegisterStore are unsafe.Load and unsafe.Store (SPEC
	// §14.4): one ordinary instruction that reads or writes exactly the
	// bytes of the type, and that is never left out or moved over another
	// one. They are not atomic operations but for that.
	RegisterLoad
	RegisterStore
)

var atomicNames = [...]string{"", "load", "store", "swap", "add", "and", "or", "cas", "register load", "register store"}

// String returns the name of the operation.
func (op AtomicOp) String() string {
	if op > 0 && int(op) < len(atomicNames) {
		return atomicNames[op]
	}
	return "AtomicOp?"
}

// Pos returns the position in the source that the statement comes from.
func (s *Atomic) Pos() source.Pos { return s.At }

// Pos returns the position in the source that the statement comes from.
func (s *NilCheck) Pos() source.Pos { return s.At }

// Pos returns the position in the source that the statement comes from.
func (s *Assign) Pos() source.Pos { return s.At }

// Pos returns the position in the source that the statement comes from.
func (s *CallStmt) Pos() source.Pos { return s.At }

// Pos returns the position in the source that the statement comes from.
func (s *If) Pos() source.Pos { return s.At }

// Pos returns the position in the source that the statement comes from.
func (s *Loop) Pos() source.Pos { return s.At }

// Pos returns the position in the source that the statement comes from.
func (s *Block) Pos() source.Pos { return s.At }

// Pos returns the position in the source that the statement comes from.
func (s *Break) Pos() source.Pos { return s.At }

// Pos returns the position in the source that the statement comes from.
func (s *Return) Pos() source.Pos { return s.At }

// Pos returns the position in the source that the statement comes from.
func (s *Panic) Pos() source.Pos { return s.At }

func (*Assign) stmt()   {}
func (*CallStmt) stmt() {}
func (*If) stmt()       {}
func (*Loop) stmt()     {}
func (*Block) stmt()    {}
func (*Break) stmt()    {}
func (*Return) stmt()   {}
func (*Panic) stmt()    {}
func (*Atomic) stmt()   {}
func (*NilCheck) stmt() {}

// A PanicKind says which mistake of the program a Panic reports.
type PanicKind int

// The kinds of Panic.
const (
	DivideByZero          PanicKind = iota + 1 // an integer division or remainder by zero
	IndexOutOfRange                            // an index that is not in its array or slice; Args: the index, the length
	SliceOutOfRange                            // the bounds of a slice expression; Args: low, high, the capacity
	NegativeShift                              // a shift by a negative count; Args: the count
	Unreachable                                // a place that the program cannot get to: a mistake of the compiler when it does
	NilInterface                               // a call of a method of an interface that holds nothing
	NilFunc                                    // a call of a function value that is nil
	StringSliceOutOfRange                      // the bounds of a slice expression of a string; Args: low, high, the length
	UintOutOfRange                             // an index whose type is unsigned and that is above the largest int; Args: the index, the length
	MaxOutOfRange                              // the third bound of a slice expression; Args: high, the third bound, the capacity
	NilPointer                                 // a pointer that is nil is followed; in a program with Options.NilChecks alone
)

var panicNames = [...]string{
	DivideByZero:    "DivideByZero",
	IndexOutOfRange: "IndexOutOfRange",
	SliceOutOfRange: "SliceOutOfRange",
	NegativeShift:   "NegativeShift",
	Unreachable:     "Unreachable",
	NilInterface:    "NilInterface",
	NilFunc:         "NilFunc",

	StringSliceOutOfRange: "StringSliceOutOfRange",
	UintOutOfRange:        "UintOutOfRange",
	MaxOutOfRange:         "MaxOutOfRange",
	NilPointer:            "NilPointer",
}

// String returns the name of the kind.
func (k PanicKind) String() string {
	if k > 0 && int(k) < len(panicNames) {
		return panicNames[k]
	}
	return "PanicKind?"
}

// A Place is somewhere a value is stored: it can be read, assigned to, and
// its address taken.
type Place interface {
	Type() Type
	place()
}

// LocalRef is a local variable or a parameter.
type LocalRef struct {
	Local *Local
}

// GlobalRef is a global variable.
type GlobalRef struct {
	Global *Global
}

// Deref is what the pointer Ptr points to.
type Deref struct {
	Ptr Expr
}

// FieldOf is the field with the index Index of the struct in X.
type FieldOf struct {
	X     Place
	Index int
}

// IndexOf is the element Index of the array in X. The index lies in the
// array: the statements before checked it when it could be wrong.
type IndexOf struct {
	X     Place
	Index Expr
}

// Type returns the type of the value in the place.
func (p *LocalRef) Type() Type { return p.Local.Type }

// Type returns the type of the value in the place.
func (p *GlobalRef) Type() Type { return p.Global.Type }

// Type returns the type of the value in the place.
func (p *Deref) Type() Type { return p.Ptr.Type().(*Ptr).Elem }

// Type returns the type of the value in the place.
func (p *FieldOf) Type() Type { return p.X.Type().(*Struct).Fields[p.Index].Type }

// Type returns the type of the value in the place.
func (p *IndexOf) Type() Type { return p.X.Type().(*Array).Elem }

func (*LocalRef) place()  {}
func (*GlobalRef) place() {}
func (*Deref) place()     {}
func (*FieldOf) place()   {}
func (*IndexOf) place()   {}

// An Expr is a value. Working it out changes nothing and cannot end the
// program, so a backend may do the parts of one in any order.
type Expr interface {
	Type() Type
	expr()
}

// Const is a number, a truth value or the nil pointer.
type Const struct {
	Typ   Type
	Bits  uint64  // an integer as the low bits of its two's complement; 1 for true; 0 for nil
	Float float64 // the value when Typ is a Float
}

// Zero is the zero value of a type: every field and element is zero.
type Zero struct {
	Typ Type
}

// Load is the value in a place.
type Load struct {
	X Place
}

// AddrOf is the address of a place.
type AddrOf struct {
	X Place
}

// Unary is an operation on one value: Neg, Not, Compl, Sqrt, BitLen or
// TrailingZeros. The operand of the last two is a uint64 that is a constant or
// a variable, so that a backend may write it twice.
type Unary struct {
	Op Op
	X  Expr
}

// Binary is an operation on two values of one type (SPEC §7.1 says what
// each gives). A comparison gives a Bool. For Shl and Shr the count Y is a
// uint64 and Wide says that it may be the width of X or more. For PtrAdd,
// X is a pointer and Y a signed number of elements to move it by. Div and
// Rem of integers are never given a zero Y.
type Binary struct {
	Op   Op
	X, Y Expr
	Wide bool
}

// Convert is the value X as the type To: between integers of any width,
// between integers and floats, between floats, and between pointers.
// Saturating marks a float that becomes an integer and may not fit (SPEC
// §7.1: the nearest value, and 0 for NaN).
//
// Why says, of a conversion of a pointer to one of another type, what makes it
// one. The value does not depend on it: the C of -strict-c shows it (SPEC
// §22.11, SC-6).
type Convert struct {
	To         Type
	X          Expr
	Saturating bool
	Why        Why
}

// Why is the reason for which a pointer becomes one of another type.
type Why int

// The reasons (docs/qualification/strict-c/EXCEPTIONS.md).
const (
	WhyUnsaid    Why = iota // no reason was given
	WhyInterface            // what the data word of an interface points to, or the word itself; an Itab and the functions in it; the values that the functions Hash and Equal of a description get
	WhyFunction             // the code and the env of a function value
	WhyBlock                // memory for values of any type: from an allocator, in a map
	WhySource               // the program says so, with an unsafe.Pointer
	WhyRuntime              // what the compiler and the package runtime have different types for: a context, a frame, a table of constants
	WhyBytes                // the bytes of a value read as another type of the same size: two structs with the same fields, a vector, the bits of a float
	WhyArray                // the address of an array as the one of its first element
	WhyNothing              // the address of a part without a size, which strict C has no field for
)

// FuncAddr is the address of the code of a function.
type FuncAddr struct {
	Fn *Func
}

// DataAddr is the address of the first byte of constant bytes.
type DataAddr struct {
	Data *Data
}

// Type returns the type of the value.
func (e *Const) Type() Type { return e.Typ }

// Type returns the type of the value.
func (e *Zero) Type() Type { return e.Typ }

// Type returns the type of the value.
func (e *Load) Type() Type { return e.X.Type() }

// Type returns the type of the value.
func (e *AddrOf) Type() Type { return &Ptr{Elem: e.X.Type()} }

// Type returns the type of the value.
func (e *Unary) Type() Type { return e.X.Type() }

// Type returns the type of the value.
func (e *Binary) Type() Type {
	if e.Op.IsComparison() {
		return BoolType
	}
	return e.X.Type()
}

// Type returns the type of the value.
func (e *Convert) Type() Type { return e.To }

// Type returns the type of the value.
func (e *FuncAddr) Type() Type { return e.Fn.Type() }

// Type returns the type of the value.
func (e *DataAddr) Type() Type { return BytePtr }

func (*Const) expr()    {}
func (*Zero) expr()     {}
func (*Load) expr()     {}
func (*AddrOf) expr()   {}
func (*Unary) expr()    {}
func (*Binary) expr()   {}
func (*Convert) expr()  {}
func (*FuncAddr) expr() {}
func (*DataAddr) expr() {}

// An Op is the operation of a Unary or a Binary.
type Op int

// The operations.
const (
	Neg           Op = iota + 1 // -x
	Not                         // !x of a Bool
	Compl                       // ^x: every bit of an integer turned
	Sqrt                        // the square root of a float64, correctly rounded (intrinsic.go)
	BitLen                      // how many bits a uint64 needs, 0 for 0 (intrinsic.go)
	TrailingZeros               // how many bits of a uint64 are 0 below the lowest 1, 64 for 0

	Add
	Sub
	Mul
	Div // of integers: towards zero, and the smallest value by -1 is itself
	Rem // of integers: the sign of X, and 0 for the smallest value by -1
	And
	Or
	Xor
	AndNot
	Shl
	Shr // of a signed X: the sign fills the high bits
	Eq
	Ne
	Lt
	Le
	Gt
	Ge
	PtrAdd
	MulHigh // the upper 64 bits of the product of two uint64 (intrinsic.go)

	// Of vectors alone: the nearest value that the element can hold, in
	// place of one that wrapped around.
	AddSat
	SubSat
)

var opNames = [...]string{
	Neg: "-", Not: "!", Compl: "^", Sqrt: "sqrt ", BitLen: "bitlen ", TrailingZeros: "trailingzeros ",
	Add: "+", Sub: "-", Mul: "*", Div: "/", Rem: "%",
	And: "&", Or: "|", Xor: "^", AndNot: "&^", Shl: "<<", Shr: ">>",
	Eq: "==", Ne: "!=", Lt: "<", Le: "<=", Gt: ">", Ge: ">=",
	PtrAdd: "+ptr", MulHigh: "*high", AddSat: "+sat", SubSat: "-sat",
}

// String returns the operation as the dump writes it.
func (op Op) String() string {
	if op > 0 && int(op) < len(opNames) {
		return opNames[op]
	}
	return "op?"
}

// IsComparison reports whether the operation compares two values.
func (op Op) IsComparison() bool { return op >= Eq && op <= Ge }

// Type returns the type of a pointer to the code of the function.
func (f *Func) Type() Type {
	t := &FuncPtr{Result: f.Result}
	for _, p := range f.Params {
		t.Params = append(t.Params, p.Type)
	}
	return t
}
