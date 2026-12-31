package c

import "strings"

// kind says what a type of C is. The integers with a sign and those without
// have the sizes that their names say; `uintptr_t` is the one of a word.
type kind uint8

const (
	voidKind kind = iota
	boolKind
	s8Kind
	s16Kind
	s32Kind
	s64Kind
	u8Kind
	u16Kind
	u32Kind
	u64Kind
	f32Kind
	f64Kind
	nullKind // the type of NULL, which is every address
	pointerKind
	structKind
	arrayKind    // of a field, and of constant bytes
	functionKind // the address of a function
)

// A ctype is a type of C.
type ctype struct {
	kind     kind
	elem     *ctype // of a pointer and an array
	count    int64  // of an array
	name     string // of a struct, and of a type of a function
	volatile bool
	atomic   bool
	union    bool
}

func (t *ctype) String() string {
	names := []string{"void", "bool", "int8_t", "int16_t", "int32_t", "int64_t", "uint8_t", "uint16_t", "uint32_t", "uint64_t", "float", "double", "the type of NULL"}
	text := t.name
	switch {
	case t.kind == pointerKind:
		text = t.elem.String()
		if !strings.HasSuffix(text, "*") {
			text += " "
		}
		text += "*"
	case t.kind == arrayKind:
		text = t.elem.String() + " []"
	case int(t.kind) < len(names):
		text = names[t.kind]
	case t.kind == functionKind && t.name == "":
		text = "function"
	}
	if t.atomic {
		text = "_Atomic(" + text + ")"
	}
	if t.volatile {
		text += " volatile"
	}
	return text
}

func (t *ctype) address() bool {
	return t.kind == nullKind || t.kind == pointerKind || t.kind == functionKind
}

func (t *ctype) float() bool { return t.kind == f32Kind || t.kind == f64Kind }

func (t *ctype) signed() bool { return t.kind >= s8Kind && t.kind <= s64Kind }

func (t *ctype) unsigned() bool { return t.kind >= u8Kind && t.kind <= u64Kind }

// size is the size in bytes of a type that is no struct, no array and no address
// (types.size).
func (t *ctype) size() int64 {
	switch t.kind {
	case boolKind, s8Kind, u8Kind:
		return 1
	case s16Kind, u16Kind:
		return 2
	case s32Kind, u32Kind, f32Kind:
		return 4
	default:
		return 8
	}
}

// sameType says whether two types are one, whatever may be done with their
// objects.
func sameType(a, b *ctype) bool {
	if a.kind != b.kind || a.name != b.name || a.count != b.count || a.atomic != b.atomic || a.volatile != b.volatile || a.union != b.union {
		return false
	}
	return a.elem == nil || sameType(a.elem, b.elem)
}

// A field is one of a struct.
type field struct {
	name  string
	typ   *ctype
	align int64 // of _Alignas, or 0
}

// A structure is a struct with the layout that the check behind it demands of
// the C compiler. One without a layout has the one byte `none`, and stands for a
// type without a size.
type structure struct {
	name    string
	line    int
	fields  []field
	packed  bool
	union   bool
	layout  bool
	size    int64
	align   int64
	offsets map[string]int64
}

// field is the field with the name, or nil.
func (s *structure) field(name string) *field {
	for i := range s.fields {
		if s.fields[i].name == name {
			return &s.fields[i]
		}
	}
	return nil
}

// A signature is what a function takes and gives.
type signature struct {
	params   []*ctype
	names    []string
	variadic bool
	result   *ctype
}

// A prototype is one of a function.
type prototype struct {
	name     string
	link     string // its name for the linker, when that is another one: C has no "$" in a name
	line     int
	static   bool
	noReturn bool
	hosted   *hosted // of a function of the host of a module, and of an instruction, or nil
	signature
}

// A variable is a declaration of one.
type variable struct {
	name     string
	line     int
	typ      *ctype
	static   bool
	extern   bool
	constant bool
	value    *initial // or nil
	more     []string // the lines of assembly behind it, which give it more names
}

// An initial is what a variable starts with: a value, or a list of them.
type initial struct {
	line  int
	value *expr
	bytes *string
	list  []*initial
}

// A function is the definition of one.
type function struct {
	prototype
	locals []*local
	body   []*stmt
	result string // of the last line, `return x;`, or ""
}

// A local is a variable of a function.
type local struct {
	name  string
	line  int
	typ   *ctype
	value *expr
}

type exprOp uint8

const (
	nameExpr   exprOp = iota
	numberExpr        // a number with its type, a truth value, NULL
	negExpr           // of a constant
	zeroExpr          // (T){0}
	castExpr
	addressExpr
	derefExpr
	fieldExpr
	indexExpr
	sumExpr
	nilExpr  // x == NULL, which only an `if` asks
	callExpr // of what stands in x, with the arguments
)

// An expr is an expression.
type expr struct {
	op   exprOp
	line int
	typ  *ctype // of a number, a cast and a zero
	text string // of a name and a field
	bits uint64 // of a number, extended to 64 bits
	x, y *expr
	args []*expr
}

type stmtOp uint8

const (
	assignStmt stmtOp = iota // place = value
	valueStmt                // a call whose result nobody keeps
	ifStmt
	whileStmt
	blockStmt
)

// A stmt is a statement.
type stmt struct {
	op      stmtOp
	line    int
	place   *expr
	value   *expr    // of an assignment and a call; the condition of an `if`
	flags   []string // of an `if` and a `while`: none of them is set
	asks    bool     // whether the condition is one on flags
	local   *local   // the variable at the start of a block, or nil
	body    []*stmt
	other   []*stmt
	hasElse bool
}
