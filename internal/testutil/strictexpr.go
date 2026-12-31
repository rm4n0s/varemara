package testutil

import (
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// The checks of strict C that need the type of every expression (SPEC §22.11,
// SC-2, SC-6 and SC-7). A small reader of C goes through the declarations and the
// functions of a file and works the types out as C11 does. It knows the C that
// the backend writes, not all of C: what it does not know is a finding of
// CheckConversions, so that nothing passes unread.

// CheckArithmetic is SC-2: outside the helper functions for it there is no
// "+", "-", "*", "/", "%", "<<" or ">>" on signed numbers. A number below 32
// bits is one in any case: C widens it to an int. Nor is there a cast to a signed
// type of a number that may not fit, which C11 leaves to the compiler (an
// integer) or does not define (a float).
func CheckArithmetic(tokens []CToken) []Finding {
	return onCode(tokens, func(code []CToken) []Finding { return readTypes(code).arithmetic })
}

// CheckConversions is SC-7: no number becomes one of another kind or size, or
// a truth value, where the C does not say it: in an assignment, an argument, a
// return, a comparison or an operation with two sides. The widening of a number
// below 32 bits to an int is no finding of its own, but its result has to be
// brought back with a cast.
func CheckConversions(tokens []CToken) []Finding {
	return onCode(tokens, func(code []CToken) []Finding { return readTypes(code).conversions })
}

// CheckPointers is SC-6: no pointer becomes one to another type, where the C
// says so with a cast and where it does not. A pointer may become a "void *",
// which C11 defines for every object and which forgets a type and claims none;
// what makes a pointer with a type of that, or of a number, is a finding.
func CheckPointers(tokens []CToken) []Finding {
	return onCode(tokens, func(code []CToken) []Finding { return readTypes(code).pointers })
}

// arithmeticHelpers are the names of the helper functions that CheckArithmetic
// passes over: in them the arithmetic is written once, and a test runs each of
// them with every number of 8 bits and the limits of the others.
var arithmeticHelpers = regexp.MustCompile(`^vr_(s|(add|sub|mul|neg|div|rem|shl|shr|float_to)_[su])(8|16|32|64)$`)

type cKind int

const (
	cUnknown cKind = iota // a finding has said so
	cVoid
	cBool
	cInt
	cFloat
	cPtr
	cArray
	cFunction
	cStruct
	cUnion
)

// A cType is a type of C.
type cType struct {
	kind   cKind
	bits   int // of cInt and cFloat
	signed bool
	elem   *cType // what a pointer points to, the element of an array, the result of a function
	params []*cType
	name   string // of a struct or union
	small  *cType // of an int that C widened: the type that its value still fits
	atomic bool   // _Atomic(type)
	open   bool   // a function that takes more arguments than its params
}

func (t *cType) number() bool { return t.kind == cInt || t.kind == cFloat }

func (t *cType) String() string {
	switch t.kind {
	case cVoid:
		return "void"
	case cBool:
		return "bool"
	case cInt:
		if t.signed {
			return "int" + strconv.Itoa(t.bits) + "_t"
		}
		return "uint" + strconv.Itoa(t.bits) + "_t"
	case cFloat:
		if t.bits == 32 {
			return "float"
		}
		return "double"
	case cPtr, cArray, cFunction:
		return "a pointer"
	case cStruct, cUnion:
		return t.name
	}
	return "?"
}

var (
	unknownType = &cType{}
	voidType    = &cType{kind: cVoid}
	boolType    = &cType{kind: cBool}
	floatType   = &cType{kind: cFloat, bits: 32}
	doubleType  = &cType{kind: cFloat, bits: 64}
	int32Type   = intType(true, 32)
	int64Type   = intType(true, 64)
	uint32Type  = intType(false, 32)
	uint64Type  = intType(false, 64)
	pointerType = &cType{kind: cPtr, elem: voidType}
	nullType    = &cType{kind: cPtr, elem: voidType} // the one of NULL, which is every pointer
)

func intType(signed bool, bits int) *cType { return &cType{kind: cInt, bits: bits, signed: signed} }

// cTypeNames are the types that a file has from the headers, and those of C
// with one word. "int" is int32_t on every target.
var cTypeNames = map[string]*cType{
	"void": voidType, "bool": boolType, "_Bool": boolType, "float": floatType, "double": doubleType,
	"char": intType(true, 8), "int": int32Type,
	"int8_t": intType(true, 8), "int16_t": intType(true, 16), "int32_t": int32Type, "int64_t": int64Type,
	"uint8_t": intType(false, 8), "uint16_t": intType(false, 16), "uint32_t": uint32Type, "uint64_t": uint64Type,
	"size_t": uint64Type, "uintptr_t": uint64Type, "intptr_t": int64Type, "ptrdiff_t": int64Type,
	"pthread_attr_t": {kind: cStruct, name: "pthread_attr_t"}, "pthread_t": {kind: cStruct, name: "pthread_t"},
	"pthread_mutex_t": {kind: cStruct, name: "pthread_mutex_t"}, "pthread_cond_t": {kind: cStruct, name: "pthread_cond_t"},
}

// cNames are the constants and functions that a file has from the headers and
// from the C compiler.
var cNames = map[string]*cType{
	"true": boolType, "false": boolType, "NULL": nullType,
	"INT8_MIN": int32Type, "INT8_MAX": int32Type, "INT16_MIN": int32Type, "INT16_MAX": int32Type, "UINT8_MAX": int32Type, "UINT16_MAX": int32Type,
	"INT32_MIN": int32Type, "INT32_MAX": int32Type, "UINT32_MAX": uint32Type,
	"INT64_MIN": int64Type, "INT64_MAX": int64Type, "UINT64_MAX": uint64Type, "UINTPTR_MAX": uint64Type,
	"PTHREAD_CREATE_DETACHED": int32Type,

	"pthread_attr_init":           {kind: cFunction, elem: int32Type, params: []*cType{pointerType}},
	"pthread_attr_setdetachstate": {kind: cFunction, elem: int32Type, params: []*cType{pointerType, int32Type}},
	"pthread_attr_getstacksize":   {kind: cFunction, elem: int32Type, params: []*cType{pointerType, pointerType}},
	"pthread_attr_setstacksize":   {kind: cFunction, elem: int32Type, params: []*cType{pointerType, uint64Type}},
	"pthread_attr_destroy":        {kind: cFunction, elem: int32Type, params: []*cType{pointerType}},
	"pthread_create":              {kind: cFunction, elem: int32Type, params: []*cType{pointerType, pointerType, pointerType, pointerType}},

	// The instructions for the memory of a module of WebAssembly, where a size has 32 bits.
	"__builtin_wasm_memory_grow": {kind: cFunction, elem: uint32Type, params: []*cType{int32Type, uint32Type}},
	"__builtin_memmove":          {kind: cFunction, elem: pointerType, params: []*cType{pointerType, pointerType, uint32Type}},
	"__builtin_memset":           {kind: cFunction, elem: pointerType, params: []*cType{pointerType, int32Type, uint32Type}},
}

// WasmInstructions are the functions of clang that the C of a module of WebAssembly
// calls (E-22): each is an instruction, and none is a function of a library (SC-11).
func WasmInstructions() []string {
	return []string{"__builtin_wasm_memory_grow", "__builtin_memmove", "__builtin_memset"}
}

// cConstants are the macros of <stdint.h> that give a number its type.
var cConstants = map[string]*cType{
	"INT32_C": int32Type, "INT64_C": int64Type, "UINT32_C": uint32Type, "UINT64_C": uint64Type,
}

// cQualifiers are the words before and in a type that change nothing here.
var cQualifiers = map[string]bool{
	"const": true, "volatile": true, "restrict": true, "static": true, "extern": true, "inline": true, "register": true, "_Noreturn": true,
}

// A typeReader reads the code of one file.
type typeReader struct {
	code     []CToken
	i        int
	typedefs map[string]*cType
	fields   map[string]map[string]*cType // of each struct, by its name
	scopes   []map[string]*cType          // the names, the file first
	fn       string                       // the function being read
	result   *cType                       // what it returns

	declared []declaration // of functions and variables, in the order of the file
	wrote    bool          // the expression being read stores something

	arithmetic, conversions, pointers []Finding
	unset, dropped                    []Finding
}

// readTypes reads code, a file without its comments and directives.
func readTypes(code []CToken) *typeReader {
	r := &typeReader{typedefs: map[string]*cType{}, fields: map[string]map[string]*cType{}, scopes: []map[string]*cType{{}}}
	if len(code) == 1 && code[0].Kind == CNumber {
		return r // the text of a macro that is a number: a flag for #if
	}
	r.code = code
	for r.i < len(code) {
		at := r.i
		r.external()
		if r.i == at {
			r.unread()
			r.i++
		}
	}
	return r
}

func (r *typeReader) text() string { return r.ahead(0) }

func (r *typeReader) ahead(n int) string {
	if r.i+n < len(r.code) {
		return r.code[r.i+n].Text
	}
	return ""
}

func (r *typeReader) line() int {
	return r.code[min(r.i, len(r.code)-1)].Line
}

// accept passes over the token text when it is the next one.
func (r *typeReader) accept(text string) bool {
	if r.text() != text {
		return false
	}
	r.i++
	return true
}

// expect passes over the token text; another one is C that the reader does
// not know.
func (r *typeReader) expect(text string) {
	if !r.accept(text) {
		r.unread()
		// Go on after the statement.
		for r.i < len(r.code) && r.text() != ";" && r.text() != "}" {
			r.skipGroup()
		}
	}
}

func (r *typeReader) unread() {
	r.convert(r.line(), "C that the check cannot read, at "+strconv.Quote(r.text()))
}

// skipGroup passes over one token, or over everything in its brackets.
func (r *typeReader) skipGroup() {
	switch r.text() {
	case "(", "{", "[":
		r.i = matching(r.code, r.i)
	}
	r.i++
}

func (r *typeReader) convert(line int, text string) {
	r.conversions = append(r.conversions, Finding{line, text})
}

// extras passes over the attributes of gcc and clang, which only an exception
// has (CheckPlain).
func (r *typeReader) extras() {
	for r.accept("__attribute__") {
		r.skipGroup()
	}
}

// lookup returns the type of a name, and nil for one that is not declared.
func (r *typeReader) lookup(name string) *cType {
	for _, scope := range slices.Backward(r.scopes) {
		if t := scope[name]; t != nil {
			return t
		}
	}
	return cNames[name]
}

// isType reports whether the token at n from here starts a type.
func (r *typeReader) isType(n int) bool {
	text := r.ahead(n)
	if cQualifiers[text] || text == "_Atomic" || text == "struct" || text == "union" || text == "unsigned" || text == "long" || text == "signed" || text == "short" {
		return true
	}
	for _, scope := range r.scopes[1:] {
		if scope[text] != nil {
			return false
		}
	}
	return cTypeNames[text] != nil || r.typedefs[text] != nil
}

// external reads a declaration or a function of the file.
func (r *typeReader) external() {
	switch r.text() {
	case ";":
		r.i++
		return
	case "_Static_assert":
		r.i++
		r.skipGroup()
		r.expect(";")
		return
	case "__asm__":
		// One more name of a variable, which is an exception (CheckPlain).
		r.i++
		r.skipGroup()
		r.expect(";")
		return
	}
	first := r.i
	isTypedef := r.accept("typedef")
	base := r.specifier()
	if base == nil {
		return
	}
	if r.accept(";") {
		return
	}
	for {
		name, params, wrap := r.declarator()
		t := wrap(base)
		if isTypedef {
			r.typedefs[name] = t
		} else {
			r.scopes[0][name] = t
			d := declaration{name: name, line: r.code[first].Line, function: t.kind == cFunction}
			extern := false
			for _, w := range r.code[first:r.i] {
				d.static = d.static || w.Text == "static"
				extern = extern || w.Text == "extern"
			}
			// A variable without a start value is one that is defined with 0
			// or, when it is static, declared for a definition below.
			d.defined = r.text() == "{" || !d.function && !extern && r.text() == "="
			r.declared = append(r.declared, d)
		}
		if t.kind == cFunction && r.text() == "{" {
			scope := map[string]*cType{}
			for i, p := range params {
				scope[p] = t.params[i]
			}
			r.fn, r.result = name, t.elem
			r.scopes = append(r.scopes, scope)
			r.block()
			r.scopes = r.scopes[:1]
			r.fn = ""
			return
		}
		if t.kind == cFunction && r.accept("__asm__") {
			r.skipGroup() // its name for the linker, which is an exception (CheckPlain)
		}
		r.start(t)
		if !r.accept(",") {
			break
		}
	}
	r.expect(";")
}

// start reads the start value of a variable of the type t, if there is one.
// The values of a list in braces are not looked at: they are constants, and a
// C compiler warns about one that does not fit.
func (r *typeReader) start(t *cType) {
	line := r.line()
	if !r.accept("=") {
		return
	}
	if r.text() == "{" {
		r.skipGroup()
		return
	}
	if x := r.assignment(); t.kind != cArray { // an array has a string
		r.assign(line, t, x)
	}
}

// specifier reads the words before a declarator, and returns nil when there is
// no type.
func (r *typeReader) specifier() *cType {
	var t *cType
	unsigned, long, signed := false, false, false
	for r.i < len(r.code) {
		text := r.text()
		switch {
		case cQualifiers[text]:
			r.i++
		case text == "_Alignas":
			r.i++
			r.skipGroup()
		case t == nil && text == "_Atomic":
			r.i += 2
			of := *r.typeName()
			of.atomic = true
			t = &of
			r.expect(")")
		case text == "__attribute__":
			r.extras()
		case text == "unsigned":
			unsigned = true
			r.i++
		case text == "signed":
			signed = true
			r.i++
		case text == "long":
			long = true
			r.i++
		case t == nil && text == "struct":
			t = r.aggregate(cStruct)
		case t == nil && text == "union":
			t = r.aggregate(cUnion)
		case t == nil && !unsigned && !long && r.typedefs[text] != nil:
			t = r.typedefs[text]
			r.i++
		case t == nil && cTypeNames[text] != nil:
			t = cTypeNames[text]
			r.i++
		default:
			switch {
			case long && (t == nil || t == int32Type):
				return intType(!unsigned, 64)
			case unsigned && t == nil:
				return uint32Type
			case unsigned:
				return intType(false, t.bits)
			case signed && t == nil:
				return int32Type
			}
			return t
		}
	}
	return t
}

// aggregate reads a struct or union tag and its fields, when they are there.
func (r *typeReader) aggregate(kind cKind) *cType {
	r.i++
	r.extras()
	name := r.text()
	r.i++
	t := &cType{kind: kind, name: name}
	if !r.accept("{") {
		return t
	}
	fields := map[string]*cType{}
	for r.i < len(r.code) && !r.accept("}") {
		at := r.i
		base := r.specifier()
		if base != nil {
			field, _, wrap := r.declarator()
			fields[field] = wrap(base)
		}
		r.expect(";")
		if r.i == at {
			r.i++
		}
	}
	r.fields[name] = fields
	return t
}

// declarator reads a declarator, or the part of one that a type without a name
// has. It returns the name, the names of the parameters of a function, and
// what makes the whole type of the one before it.
func (r *typeReader) declarator() (name string, params []string, wrap func(*cType) *cType) {
	if r.accept("*") {
		for cQualifiers[r.text()] {
			r.i++
		}
		name, params, inner := r.declarator()
		return name, params, func(t *cType) *cType { return inner(&cType{kind: cPtr, elem: t}) }
	}
	inner := func(t *cType) *cType { return t }
	if r.text() == "(" && r.ahead(1) == "*" {
		r.i++
		name, params, inner = r.declarator()
		r.expect(")")
	} else if r.i < len(r.code) && r.code[r.i].Kind == CIdent {
		name = r.text()
		r.i++
	}
	var suffixes []func(*cType) *cType
	for {
		if r.text() == "[" {
			r.skipGroup()
			suffixes = append(suffixes, func(t *cType) *cType { return &cType{kind: cArray, elem: t} })
			continue
		}
		if !r.accept("(") {
			break
		}
		var types []*cType
		var names []string
		more := false
		for r.i < len(r.code) && !r.accept(")") {
			at := r.i
			if r.accept("...") {
				more = true
			} else if base := r.specifier(); base != nil {
				p, _, w := r.declarator()
				if t := w(base); t.kind != cVoid {
					types, names = append(types, t), append(names, p)
				}
			}
			r.accept(",")
			if r.i == at {
				r.unread()
				r.i++
			}
		}
		if params == nil {
			params = names
		}
		suffixes = append(suffixes, func(t *cType) *cType { return &cType{kind: cFunction, elem: t, params: types, open: more} })
	}
	return name, params, func(t *cType) *cType {
		for _, s := range slices.Backward(suffixes) {
			t = s(t)
		}
		return inner(t)
	}
}

// block reads the statements between two braces.
func (r *typeReader) block() {
	r.expect("{")
	r.scopes = append(r.scopes, map[string]*cType{})
	for r.i < len(r.code) && r.text() != "}" {
		at := r.i
		r.statement()
		if r.i == at {
			r.unread()
			r.i++
		}
	}
	r.scopes = r.scopes[:len(r.scopes)-1]
	r.i++
}

func (r *typeReader) statement() {
	line := r.line()
	switch text := r.text(); text {
	case ";":
		r.i++
	case "{":
		r.block()
	case "if", "while", "switch":
		r.i++
		r.expect("(")
		if x := r.expression(); text != "switch" {
			r.condition(line, x)
		}
		r.expect(")")
		r.statement()
		if text == "if" && r.accept("else") {
			r.statement()
		}
	case "case":
		r.i++
		r.expression()
		r.expect(":")
	case "default":
		r.i++
		r.expect(":")
	case "break", "continue":
		r.i++
		r.expect(";")
	case "return":
		r.i++
		if r.text() != ";" {
			r.assign(line, r.result, r.expression())
		}
		r.expect(";")
	default:
		if !r.isType(0) {
			r.wrote = false
			if t := r.expression(); !r.wrote && t.kind != cVoid && t.kind != cUnknown {
				r.dropped = append(r.dropped, Finding{line, "a result of the type " + t.full() + " is dropped"})
			}
			r.expect(";")
			return
		}
		base := r.specifier()
		if base == nil {
			return
		}
		for {
			name, _, wrap := r.declarator()
			t := wrap(base)
			r.scopes[len(r.scopes)-1][name] = t
			if r.text() != "=" {
				r.unset = append(r.unset, Finding{line, name + " has no start value"})
			}
			r.start(t)
			if !r.accept(",") {
				break
			}
		}
		r.expect(";")
	}
}

// sameNumber reports whether a and b are the same type, as far as numbers and
// truth values go.
func sameNumber(a, b *cType) bool {
	return a.kind == b.kind && (!a.number() || a.bits == b.bits && (a.kind == cFloat || a.signed == b.signed))
}

// scalar reports whether t is a number or a truth value.
func scalar(t *cType) bool { return t.number() || t.kind == cBool }

// assign checks that a value of the type from becomes one of the type to
// without a conversion of a number.
func (r *typeReader) assign(line int, to, from *cType) {
	r.pointer(line, to, from)
	if to.kind == cUnknown || from.kind == cUnknown || !scalar(to) && !scalar(from) || sameNumber(to, from) {
		return
	}
	r.convert(line, from.String()+" becomes "+to.String()+" without a cast")
}

// condition checks that a condition is a truth value.
func (r *typeReader) condition(line int, x *cType) {
	if x.kind != cBool && x.kind != cUnknown {
		r.convert(line, x.String()+" is a condition")
	}
}

// expression reads an expression and returns its type.
func (r *typeReader) expression() *cType {
	t := r.assignment()
	for r.accept(",") {
		t = r.assignment()
	}
	return t
}

func (r *typeReader) assignment() *cType {
	t := r.conditional()
	line, op := r.line(), r.text()
	switch op {
	case "=":
		r.i++
		r.assign(line, t, r.assignment())
		r.wrote = true
	case "+=", "-=", "*=", "/=", "%=", "&=", "|=", "^=", "<<=", ">>=":
		r.i++
		r.assign(line, t, r.operation(line, strings.TrimSuffix(op, "="), t, r.assignment()))
		r.wrote = true
	}
	return t
}

func (r *typeReader) conditional() *cType {
	line := r.line()
	t := r.binary(1)
	if !r.accept("?") {
		return t
	}
	r.condition(line, t)
	x := r.expression()
	r.expect(":")
	y := r.conditional()
	r.sides(line, "?:", x, y)
	if x.kind == cPtr && x.elem.kind == cVoid {
		return y
	}
	if x.kind == cBool {
		return x // C makes an int of it, with 0 or 1: it is as good as one of "=="
	}
	return promote(x)
}

// cBinary has the precedence of the operators with two sides.
var cBinary = map[string]int{
	"||": 1, "&&": 2, "|": 3, "^": 4, "&": 5, "==": 6, "!=": 6, "<": 7, "<=": 7, ">": 7, ">=": 7,
	"<<": 8, ">>": 8, "+": 9, "-": 9, "*": 10, "/": 10, "%": 10,
}

func (r *typeReader) binary(least int) *cType {
	x := r.unary()
	for {
		op, line := r.text(), r.line()
		level := cBinary[op]
		if level < least || level == 0 {
			return x
		}
		r.i++
		x = r.operation(line, op, x, r.binary(level+1))
	}
}

// promote returns the type that C gives a number before an operation.
func promote(t *cType) *cType {
	if t.kind == cBool || t.kind == cInt && t.bits < 32 {
		return int32Type
	}
	return t
}

// widened returns the type of an operation on the bits of a number of the type
// t, whose result fits t again.
func widened(t *cType) *cType {
	p := promote(t)
	if t.small == nil && p != t && t.kind == cInt {
		return &cType{kind: cInt, bits: 32, signed: true, small: t}
	}
	return p
}

// cast checks a cast of x to the type t.
func (r *typeReader) cast(line int, t, x *cType) {
	r.pointer(line, t, x)
	if t.kind != cInt || !t.signed || arithmeticHelpers.MatchString(r.fn) {
		return
	}
	if x.small != nil {
		x = x.small
	}
	if x.kind == cUnknown || x.kind == cBool || x.kind == cInt && (x.bits < t.bits || x.bits == t.bits && x.signed) {
		return
	}
	r.arithmetic = append(r.arithmetic, Finding{line, "a cast of " + x.String() + " to " + t.String() + " in " + r.fn})
}

// pointer checks a pointer x, or what becomes one, where one of the type t is
// wanted.
func (r *typeReader) pointer(line int, t, x *cType) {
	if x.kind == cArray {
		x = &cType{kind: cPtr, elem: x.elem}
	}
	if x.kind == cFunction {
		x = &cType{kind: cPtr, elem: x}
	}
	if t.kind != cPtr || x.kind == cUnknown || x == nullType || sameType(t, x) || t.elem.kind == cVoid && x.kind == cPtr {
		return
	}
	r.pointers = append(r.pointers, Finding{line, x.full() + " becomes " + t.full()})
}

// sameType reports whether a and b are the same type.
func sameType(a, b *cType) bool {
	if a.kind != b.kind || a.atomic != b.atomic {
		return false
	}
	switch a.kind {
	case cInt, cFloat:
		return sameNumber(a, b)
	case cStruct, cUnion:
		return a.name == b.name
	case cPtr, cArray:
		return sameType(a.elem, b.elem)
	case cFunction:
		return sameType(a.elem, b.elem) && slices.EqualFunc(a.params, b.params, sameType)
	}
	return true
}

// full returns the type with what a pointer points to.
func (t *cType) full() string {
	switch {
	case t.kind == cPtr && t.elem.kind == cPtr:
		return t.elem.full() + "*"
	case t.kind == cPtr && t.elem.kind == cFunction:
		return "a function pointer"
	case t.kind == cPtr:
		return t.elem.full() + " *"
	case t.atomic:
		return "an atomic " + t.String()
	}
	return t.String()
}

// constant reports whether a number stands here, with a sign or without one,
// or the name of one.
func (r *typeReader) constant() bool {
	n := 0
	for r.ahead(n) == "-" {
		n++
	}
	return r.i+n < len(r.code) && r.code[r.i+n].Kind == CNumber || cConstants[r.ahead(n)] != nil || strings.HasPrefix(r.ahead(n), "INT")
}

// sides checks that the two sides of an operation have the same type.
func (r *typeReader) sides(line int, op string, x, y *cType) {
	if x.kind == cUnknown || y.kind == cUnknown || !scalar(x) && !scalar(y) || sameNumber(x, y) {
		return
	}
	r.convert(line, x.String()+" "+op+" "+y.String())
}

// signedArithmetic notes an operation of C on signed numbers.
func (r *typeReader) signedArithmetic(line int, op string, t *cType) {
	if p := promote(t); p.kind == cInt && p.signed && !arithmeticHelpers.MatchString(r.fn) {
		r.arithmetic = append(r.arithmetic, Finding{line, op + " on " + t.String() + " in " + r.fn})
	}
}

// operation returns the type of x op y.
func (r *typeReader) operation(line int, op string, x, y *cType) *cType {
	switch op {
	case "||", "&&":
		r.condition(line, x)
		r.condition(line, y)
		return boolType
	case "==", "!=", "<", "<=", ">", ">=":
		r.sides(line, op, x, y)
		return boolType
	case "<<", ">>":
		r.signedArithmetic(line, op, x)
		if y.kind != cInt && y.kind != cUnknown {
			r.convert(line, "a shift by "+y.String())
		}
		return promote(x)
	case "&", "|", "^":
		r.sides(line, op, x, y)
		if !sameNumber(x, y) {
			return promote(x)
		}
		return widened(x)
	}
	// The address of an element: a pointer and an integer.
	if x.kind == cPtr || x.kind == cArray {
		if y.kind == cPtr || y.kind == cArray {
			return int64Type
		}
		return &cType{kind: cPtr, elem: x.elem}
	}
	r.sides(line, op, x, y)
	r.signedArithmetic(line, op, x)
	return promote(x)
}

func (r *typeReader) unary() *cType {
	line := r.line()
	switch op := r.text(); op {
	case "!":
		r.i++
		r.condition(line, r.unary())
		return boolType
	case "~":
		r.i++
		return widened(r.unary())
	case "-", "+":
		r.i++
		// A negative constant is one.
		constant := r.constant()
		x := r.unary()
		if !constant && x.kind != cUnknown {
			r.signedArithmetic(line, op, x)
		}
		return promote(x)
	case "++", "--":
		r.i++
		x := r.unary()
		r.signedArithmetic(line, op, x)
		r.wrote = true
		return x
	case "*":
		r.i++
		x := r.unary()
		if x.elem == nil {
			if x.kind != cUnknown {
				r.convert(line, "the check cannot tell what is behind "+x.String())
			}
			return unknownType
		}
		return x.elem
	case "&":
		r.i++
		return &cType{kind: cPtr, elem: r.unary()}
	case "sizeof", "_Alignof":
		r.i++
		if r.text() == "(" {
			r.skipGroup()
		} else {
			r.unary()
		}
		return uint64Type
	case "(":
		if !r.isType(1) {
			break
		}
		r.i++
		t := r.typeName()
		r.expect(")")
		if r.text() == "{" {
			r.skipGroup()
			return r.postfix(t)
		}
		constant := r.constant()
		if x := r.unary(); !constant {
			r.cast(line, t, x)
		}
		return t
	}
	return r.postfix(r.primary())
}

// typeName reads the type of a cast.
func (r *typeReader) typeName() *cType {
	base := r.specifier()
	if base == nil {
		return unknownType
	}
	_, _, wrap := r.declarator()
	return wrap(base)
}

func (r *typeReader) primary() *cType {
	if r.i >= len(r.code) {
		return unknownType
	}
	tok := r.code[r.i]
	switch {
	case tok.Text == "(":
		r.i++
		t := r.expression()
		r.expect(")")
		return t
	case tok.Kind == CNumber:
		r.i++
		return numberType(tok.Text)
	case tok.Kind == CString:
		for r.i < len(r.code) && r.code[r.i].Kind == CString {
			r.i++
		}
		return &cType{kind: cPtr, elem: cTypeNames["char"]}
	case cConstants[tok.Text] != nil && r.ahead(1) == "(":
		r.i++
		r.skipGroup()
		return cConstants[tok.Text]
	case tok.Text == "offsetof":
		r.i++
		r.skipGroup()
		return uint64Type
	case strings.HasPrefix(tok.Text, "atomic_") && r.ahead(1) == "(":
		return r.atomic()
	case tok.Kind == CIdent:
		r.i++
		if t := r.lookup(tok.Text); t != nil {
			return t
		}
		r.convert(tok.Line, "the check does not know the name "+tok.Text)
	}
	return unknownType
}

// atomic reads a call of a function of <stdatomic.h>, whose types follow from
// what the first argument points to: an object of an atomic type.
func (r *typeReader) atomic() *cType {
	line, name := r.line(), r.text()
	r.i++
	r.expect("(")
	elem := &cType{}
	if p := r.assignment(); p.elem != nil {
		if !p.elem.atomic {
			r.convert(line, name+" of an object that is not atomic")
		}
		*elem = *p.elem
		elem.atomic = false
	}
	var args []*cType
	for r.accept(",") {
		args = append(args, r.assignment())
	}
	r.expect(")")
	want := map[string]int{"atomic_load": 0, "atomic_store": 1, "atomic_exchange": 1, "atomic_fetch_add": 1, "atomic_fetch_and": 1, "atomic_fetch_or": 1, "atomic_compare_exchange_strong": 2}
	if n, known := want[name]; !known || n != len(args) {
		r.convert(line, "the check does not know the name "+name)
		return unknownType
	}
	switch name {
	case "atomic_store":
		r.assign(line, elem, args[0])
		return voidType
	case "atomic_compare_exchange_strong":
		r.assign(line, &cType{kind: cPtr, elem: elem}, args[0])
		r.assign(line, elem, args[1])
		return boolType
	case "atomic_load":
	default:
		r.assign(line, elem, args[0])
	}
	return elem
}

// postfix reads what follows an operand of the type t.
func (r *typeReader) postfix(t *cType) *cType {
	for {
		line := r.line()
		switch r.text() {
		case "[":
			r.i++
			r.expression()
			r.expect("]")
			if t.elem == nil {
				return unknownType
			}
			t = t.elem
		case ".", "->":
			r.i++
			name := r.text()
			r.i++
			if t.kind == cPtr {
				t = t.elem
			}
			field := r.fields[t.name][name]
			if field == nil {
				if t.kind != cUnknown {
					r.convert(line, "the check does not know the field "+name+" of "+t.String())
				}
				field = unknownType
			}
			t = field
		case "(":
			t = r.call(line, t)
		case "++", "--":
			r.i++
			r.signedArithmetic(line, "++", t)
			r.wrote = true
		default:
			return t
		}
	}
}

// call reads the arguments of a call of a function of the type t, and returns
// the type of its result.
func (r *typeReader) call(line int, t *cType) *cType {
	r.i++
	if t.kind == cPtr {
		t = t.elem
	}
	var args []*cType
	for r.i < len(r.code) && !r.accept(")") {
		at := r.i
		args = append(args, r.assignment())
		r.accept(",")
		if r.i == at {
			r.unread()
			r.i++
		}
	}
	if t.kind != cFunction {
		if t.kind != cUnknown {
			r.convert(line, "the check does not know the function of a call")
		}
		return unknownType
	}
	if len(args) != len(t.params) && (!t.open || len(args) < len(t.params)) {
		r.convert(line, "a call with "+strconv.Itoa(len(args))+" arguments of a function with "+strconv.Itoa(len(t.params)))
		return t.elem
	}
	for i, p := range t.params {
		r.assign(line, p, args[i])
	}
	for _, a := range args[len(t.params):] {
		if a == nullType {
			// It may be a 0, which no parameter makes a pointer here.
			r.convert(line, "NULL behind the ... of a function without a cast")
		}
	}
	return t.elem
}

// numberType returns the type that C11 gives a number (6.4.4.1, 6.4.4.2).
func numberType(text string) *cType {
	lower := strings.ToLower(text)
	hex := strings.HasPrefix(lower, "0x")
	if strings.Contains(lower, ".") || hex && strings.Contains(lower, "p") || !hex && strings.Contains(lower, "e") {
		if strings.HasSuffix(lower, "f") {
			return floatType
		}
		return doubleType
	}
	digits := strings.TrimRight(lower, "ul")
	suffix := lower[len(digits):]
	v, err := strconv.ParseUint(digits, 0, 64)
	if err != nil {
		return unknownType
	}
	unsigned, long := strings.Contains(suffix, "u"), strings.Contains(suffix, "l")
	switch {
	case !long && !unsigned && v <= math.MaxInt32:
		return int32Type
	case !long && (unsigned || hex) && v <= math.MaxUint32:
		return uint32Type
	case !unsigned && v <= math.MaxInt64:
		return int64Type
	}
	return uint64Type
}
