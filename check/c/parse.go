package c

import (
	"math"
	"strconv"
	"strings"

	"github.com/rm4n0s/errors"
)

// A file is what stands behind the head of a C file.
type file struct {
	types      map[string]*ctype // all names of types
	structs    map[string]*structure
	functions  map[string]*signature // the types of functions
	prototypes []*prototype
	variables  []*variable
	bodies     []*function
	parts      []part
}

// A part is a function that the grammar does not have: its text is a fixed one,
// or follows from the lowered form by a rule of its own (parts.go).
type part struct {
	name       string
	line       int
	definition bool
	tokens     []token
}

// A phase is a part of the file. They come in this order.
type phase uint8

const (
	typePhase phase = iota
	structPhase
	prototypePhase
	variablePhase
	functionPhase
	partPhase
)

// baseTypes are the types that the head brings, for a word of so many bytes.
func baseTypes(word int64) map[string]kind {
	return map[string]kind{
		"void": voidKind, "bool": boolKind, "float": f32Kind, "double": f64Kind, "uintptr_t": wordKind(word),
		"int8_t": s8Kind, "int16_t": s16Kind, "int32_t": s32Kind, "int64_t": s64Kind,
		"uint8_t": u8Kind, "uint16_t": u16Kind, "uint32_t": u32Kind, "uint64_t": u64Kind,
	}
}

// wordKind is the kind of `uintptr_t` for a word of so many bytes.
func wordKind(word int64) kind {
	if word == 4 {
		return u32Kind
	}
	return u64Kind
}

type parser struct {
	list   []token
	i      int
	err    error // the first one
	types  map[string]*ctype
	hidden map[string]bool // names of a function that are not types there
	f      *file
	phase  phase

	sanitizer string // that of the build, or ""
	word      int64  // how many bytes an address has
}

func (p *parser) set(err error) {
	if p.err == nil {
		p.err = err
		p.i = len(p.list) - 1
	}
}

func (p *parser) at() *token { return &p.list[p.i] }

func (p *parser) next() token {
	t := p.list[p.i]
	if p.i < len(p.list)-1 {
		p.i++
	}
	return t
}

// peek is the text of the sign or the name that stands so far ahead, or "". One
// asks only behind a token that is not the end.
func (p *parser) peek(ahead int) string {
	if t := &p.list[p.i+ahead]; t.kind == signToken || t.kind == nameToken {
		return t.text
	}
	return ""
}

// has goes over the sign or the name if it is the next one.
func (p *parser) has(text string) bool {
	if p.peek(0) != text {
		return false
	}
	p.next()
	return true
}

func (p *parser) want(texts ...string) {
	for _, text := range texts {
		if !p.has(text) {
			p.set(errors.New(TagNotInSubset, "expected "+strconv.Quote(text), "line", p.at().line, "found", p.at().text))
			return
		}
	}
}

// words are the names of C that no part of the program can have.
var words = map[string]bool{
	"if": true, "else": true, "while": true, "return": true, "static": true, "extern": true, "const": true, "volatile": true,
	"struct": true, "typedef": true, "true": true, "false": true, "NULL": true, "INT64_MIN": true, "INT64_C": true, "UINT64_C": true,
	"sizeof": true, "for": true, "do": true, "switch": true, "case": true, "default": true, "goto": true, "break": true,
	"continue": true, "union": true, "enum": true, "_Alignas": true, "_Alignof": true, "_Atomic": true, "_Static_assert": true, "_Noreturn": true,
	"offsetof": true, "auto": true, "register": true, "restrict": true, "inline": true, "int": true, "char": true, "short": true,
	"long": true, "signed": true, "unsigned": true, "_Bool": true, "_Complex": true, "_Generic": true, "_Thread_local": true, "_Imaginary": true,
}

func (p *parser) name() string {
	t := p.at()
	if t.kind != nameToken || words[t.text] {
		p.set(errors.New(TagNotInSubset, "expected a name", "line", t.line, "found", t.text))
		return ""
	}
	return p.next().text
}

// parse reads the tokens behind the head, of a build with the sanitizer or with
// none, for a word of so many bytes.
func parse(list []token, sanitizer string, word int64) (*file, error) {
	p := &parser{list: list, sanitizer: sanitizer, word: word, types: map[string]*ctype{}, f: &file{structs: map[string]*structure{}, functions: map[string]*signature{}}}
	p.f.types = p.types
	for name, k := range baseTypes(word) {
		p.types[name] = &ctype{kind: k}
	}
	for p.at().kind != endToken {
		p.declaration()
	}
	if p.err != nil {
		return nil, p.err
	}
	return p.f, nil
}

// come says that something of the phase stands here.
func (p *parser) come(at phase) {
	if at < p.phase {
		p.set(errors.New(TagNotInSubset, "a part of the file stands behind one that comes after it", "line", p.at().line, "found", p.at().text))
	}
	p.phase = at
}

func (p *parser) declaration() {
	switch p.peek(0) {
	case "typedef":
		p.come(typePhase)
		p.typedef()
		return
	case "struct", "union":
		p.come(structPhase)
		p.structure()
		return
	case "__attribute__":
		if p.word == 4 {
			p.host()
			return
		}
	}
	if name, line, end := p.special(); name != "" {
		p.come(partPhase)
		tokens := p.list[p.i:end]
		p.i = end
		p.f.parts = append(p.f.parts, part{name, line, tokens[len(tokens)-1].text == "}", tokens})
		return
	}
	line := p.at().line
	static, extern := p.has("static"), p.has("extern")
	noReturn, constant := p.has("_Noreturn"), p.has("const")
	typ := p.typ()
	name := p.name()
	if p.peek(0) == "(" {
		if extern || constant {
			p.set(errors.New(TagNotInSubset, "a function has a word that the grammar does not have", "line", line, "found", name))
		}
		proto := prototype{name: name, line: line, static: static, noReturn: noReturn, signature: p.parameters()}
		proto.result = typ
		if p.peek(0) == "{" {
			p.definition(proto)
			return
		}
		if p.has("__asm__") {
			p.want("(")
			if t := p.next(); t.kind != stringToken || t.text == "" {
				p.set(errors.New(TagNotInSubset, "expected a string", "line", t.line, "found", t.text))
			} else {
				proto.link = t.text
			}
			p.want(")")
		}
		p.want(";")
		p.come(prototypePhase)
		p.f.prototypes = append(p.f.prototypes, &proto)
		return
	}
	if noReturn || static && extern {
		p.set(errors.New(TagNotInSubset, "a variable has a word that the grammar does not have", "line", line, "found", name))
	}
	p.come(variablePhase)
	v := &variable{name: name, line: line, typ: typ, static: static, extern: extern, constant: constant}
	if p.has("[") {
		v.typ = &ctype{kind: arrayKind, elem: typ, count: p.count()}
		p.want("]")
	}
	if p.has("=") {
		v.value = p.initial()
	}
	p.want(";")
	for p.has("__asm__") {
		p.want("(")
		if t := p.next(); t.kind != stringToken {
			p.set(errors.New(TagNotInSubset, "expected a string", "line", t.line, "found", t.text))
		} else {
			v.more = append(v.more, t.text)
		}
		p.want(")", ";")
	}
	p.f.variables = append(p.f.variables, v)
}

// special finds a function that the grammar does not have, by its name, and
// where it ends.
func (p *parser) special() (name string, line, end int) {
	i := p.i
	for ; p.list[i].kind == nameToken || p.list[i].text == "*"; i++ {
	}
	if i == p.i || p.list[i].kind != signToken || p.list[i].text != "(" || !isPart(p.list[i-1].text, p.sanitizer) {
		return "", 0, 0
	}
	name, line = p.list[i-1].text, p.list[i-1].line
	depth := 0
	for ; p.list[i].kind != endToken; i++ {
		if p.list[i].kind != signToken {
			continue
		}
		switch p.list[i].text {
		case "{":
			depth++
		case "}":
			if depth--; depth <= 0 {
				return name, line, i + 1
			}
		case ";":
			if depth == 0 && p.phase >= functionPhase {
				return name, line, i + 1
			}
			if depth == 0 {
				return "", 0, 0 // the prototype of one that the lowered form has, in front of the functions
			}
		}
	}
	return "", 0, 0
}

func (p *parser) typedef() {
	p.want("typedef")
	union := p.has("union")
	if union || p.has("struct") {
		name := p.name()
		if again := p.name(); again != name || p.types[name] != nil {
			p.set(errors.New(TagNotInSubset, "a type has two names, or a name two types", "line", p.at().line, "found", name))
		}
		p.want(";")
		p.types[name] = &ctype{kind: structKind, name: name, union: union}
		return
	}
	s := &signature{result: p.typ()}
	p.want("(", "*")
	name := p.name()
	p.want(")", "(")
	if p.peek(0) == "void" && p.peek(1) == ")" {
		p.next()
	} else {
		for {
			s.params = append(s.params, p.typ())
			if !p.has(",") {
				break
			}
		}
	}
	p.want(")", ";")
	if p.types[name] != nil {
		p.set(errors.New(TagNotInSubset, "a name has two types", "line", p.at().line, "found", name))
	}
	p.types[name] = &ctype{kind: functionKind, name: name}
	p.f.functions[name] = s
}

// isType says whether a type starts at the token.
func (p *parser) isType(ahead int) bool {
	text := p.peek(ahead)
	return p.types[text] != nil && !p.hidden[text] || text == "_Atomic"
}

// typ reads a type with its stars.
func (p *parser) typ() *ctype {
	var t *ctype
	switch {
	case p.has("_Atomic"):
		p.want("(")
		inner := *p.typ()
		p.want(")")
		inner.atomic = true
		t = &inner
	case p.isType(0):
		t = p.types[p.next().text]
	default:
		p.set(errors.New(TagNotInSubset, "expected a type", "line", p.at().line, "found", p.at().text))
		return &ctype{}
	}
	for {
		switch {
		case p.has("*"):
			t = &ctype{kind: pointerKind, elem: t}
		case p.has("volatile"):
			c := *t
			c.volatile = true
			t = &c
		default:
			return t
		}
	}
}

func (p *parser) count() int64 {
	t := p.next()
	n, err := strconv.ParseInt(t.text, 10, 64)
	if t.kind != numberToken || err != nil {
		p.set(errors.New(TagNotInSubset, "expected a number", "line", t.line, "found", t.text))
	}
	return n
}

func (p *parser) structure() {
	union := p.has("union")
	if !union {
		p.want("struct")
	}
	s := &structure{union: union, packed: p.packed(), line: p.at().line, offsets: map[string]int64{}}
	s.name = p.name()
	if t := p.types[s.name]; t == nil || t.kind != structKind || t.union != union || p.f.structs[s.name] != nil {
		p.set(errors.New(TagNotInSubset, "a struct has no typedef, or two bodies", "line", s.line, "found", s.name))
	}
	p.f.structs[s.name] = s
	p.want("{")
	for p.err == nil && p.peek(0) != "}" {
		var f field
		if p.has("_Alignas") {
			p.want("(")
			f.align = p.count()
			p.want(")")
		}
		f.typ = p.typ()
		f.name = p.name()
		if p.has("[") {
			f.typ = &ctype{kind: arrayKind, elem: f.typ, count: p.count()}
			p.want("]")
		}
		p.want(";")
		if s.field(f.name) != nil {
			p.set(errors.New(TagNotInSubset, "two fields have one name", "line", p.at().line, "found", f.name))
		}
		s.fields = append(s.fields, f)
	}
	p.want("}", ";")
	if p.peek(0) == "_Static_assert" {
		p.layout(s)
	}
}

func (p *parser) packed() bool {
	if !p.has("__attribute__") {
		return false
	}
	p.want("(", "(", "packed", ")", ")")
	return true
}

// layout reads what the C compiler has to give the struct: its size, its
// alignment, and the offset of every field.
func (p *parser) layout(s *structure) {
	p.want("_Static_assert", "(", "sizeof", "(", s.name, ")", "==")
	s.size = p.count()
	p.want("&&", "_Alignof", "(", s.name, ")", "==")
	s.align = p.count()
	for p.has("&&") {
		p.want("offsetof", "(", s.name, ",")
		name := p.name()
		p.want(")", "==")
		s.offsets[name] = p.count()
	}
	p.want(",")
	if t := p.next(); t.kind != stringToken {
		p.set(errors.New(TagNotInSubset, "expected a string", "line", t.line, "found", t.text))
	}
	p.want(")", ";")
	s.layout = true
}

// parameters reads what stands in the parentheses behind the name of a
// function.
func (p *parser) parameters() signature {
	var s signature
	p.want("(")
	if p.peek(0) == "void" && p.peek(1) == ")" {
		p.next()
		p.next()
		return s
	}
	for {
		if len(s.params) > 0 && p.has("...") {
			s.variadic = true
			break
		}
		s.params = append(s.params, p.typ())
		s.names = append(s.names, p.name())
		if !p.has(",") {
			break
		}
	}
	p.want(")")
	return s
}

func (p *parser) initial() *initial {
	v := &initial{line: p.at().line}
	switch {
	case p.at().kind == stringToken:
		text := p.next().text
		v.bytes = &text
	case p.has("{"):
		for {
			v.list = append(v.list, p.initial())
			if !p.has(",") {
				break
			}
		}
		p.want("}")
	default:
		v.value = p.expression()
	}
	return v
}

func (p *parser) definition(proto prototype) {
	p.come(functionPhase)
	if proto.name == panicName && proto.static {
		p.phase = prototypePhase // only the single-file grammar places variables here
	}
	f := &function{prototype: proto}
	p.hidden = map[string]bool{}
	for _, name := range proto.names {
		p.hide(name)
	}
	p.want("{")
	for p.isType(0) || p.peek(0) == "volatile" {
		f.locals = append(f.locals, p.local())
	}
	f.body = p.statements()
	if p.has("return") {
		f.result = p.name()
		p.want(";")
	}
	p.want("}")
	p.hidden = nil
	p.f.bodies = append(p.f.bodies, f)
}

// hide makes the name one of the function.
func (p *parser) hide(name string) {
	if p.hidden[name] {
		p.set(errors.New(TagNotInSubset, "two variables of a function have one name", "line", p.at().line, "found", name))
	}
	p.hidden[name] = true
}

func (p *parser) local() *local {
	before := p.has("volatile")
	v := &local{line: p.at().line, typ: p.typ()}
	if before {
		c := *v.typ
		c.volatile = true
		v.typ = &c
	}
	v.name = p.name()
	p.hide(v.name)
	p.want("=")
	if p.peek(0) == "{" {
		p.want("{")
		if t := p.next(); t.text != "0" {
			p.set(errors.New(TagNotInSubset, "expected 0", "line", t.line, "found", t.text))
		}
		p.want("}")
		v.value = &expr{op: zeroExpr, line: v.line, typ: v.typ}
	} else {
		v.value = p.expression()
	}
	p.want(";")
	return v
}

// statements reads statements up to a `}` or a `return`.
func (p *parser) statements() []*stmt {
	list := []*stmt{}
	for p.err == nil && p.peek(0) != "}" && p.peek(0) != "return" {
		list = append(list, p.statement())
	}
	return list
}

func (p *parser) statement() *stmt {
	s := &stmt{line: p.at().line}
	switch {
	case p.has("{"):
		s.op = blockStmt
		if p.isType(0) {
			s.local = p.local()
		}
		s.body = p.statements()
		if s.local != nil {
			delete(p.hidden, s.local.name)
		}
		p.want("}")
	case p.has("if"):
		s.op = ifStmt
		p.want("(")
		if p.peek(0) == "!" {
			s.flags, s.asks = p.unset(), true
		} else {
			s.value = p.expression()
			if line := p.at().line; p.has("==") {
				p.want("NULL")
				s.value = &expr{op: nilExpr, line: line, x: s.value}
			}
		}
		p.want(")", "{")
		s.body = p.statements()
		p.want("}")
		if p.has("else") {
			s.hasElse = true
			p.want("{")
			s.other = p.statements()
			p.want("}")
		}
	case p.has("while"):
		s.op = whileStmt
		p.want("(")
		if !p.has("true") {
			s.flags, s.asks = p.unset(), true
		}
		p.want(")", "{")
		s.body = p.statements()
		p.want("}")
	default:
		e := p.expression()
		if p.has("=") {
			s.op, s.place, s.value = assignStmt, e, p.expression()
		} else {
			s.op, s.value = valueStmt, e
		}
		p.want(";")
	}
	return s
}

// unset reads a question whether none of some flags is set.
func (p *parser) unset() []string {
	var flags []string
	p.want("!", "(")
	for {
		flags = append(flags, p.name())
		if !p.has("||") {
			break
		}
	}
	p.want(")")
	return flags
}

// expression reads a value or a place, and a sum of two.
func (p *parser) expression() *expr {
	x := p.unary()
	if line := p.at().line; p.has("+") {
		return &expr{op: sumExpr, line: line, x: x, y: p.unary()}
	}
	return x
}

func (p *parser) unary() *expr {
	line := p.at().line
	switch {
	case p.has("&"):
		return &expr{op: addressExpr, line: line, x: p.unary()}
	case p.has("*"):
		return &expr{op: derefExpr, line: line, x: p.unary()}
	case p.has("-"):
		return &expr{op: negExpr, line: line, x: p.unary()}
	case p.peek(0) == "(" && p.isType(1):
		p.want("(")
		t := p.typ()
		p.want(")")
		if !p.has("{") {
			return &expr{op: castExpr, line: line, typ: t, x: p.unary()}
		}
		if z := p.next(); z.text != "0" {
			p.set(errors.New(TagNotInSubset, "expected 0", "line", z.line, "found", z.text))
		}
		p.want("}")
		return &expr{op: zeroExpr, line: line, typ: t}
	}
	return p.postfix(p.primary())
}

func (p *parser) postfix(x *expr) *expr {
	for {
		line := p.at().line
		switch {
		case p.has("."):
			x = &expr{op: fieldExpr, line: line, x: x, text: p.name()}
		case p.has("["):
			x = &expr{op: indexExpr, line: line, x: x, y: p.expression()}
			p.want("]")
		case p.has("("):
			call := &expr{op: callExpr, line: line, x: x}
			for p.peek(0) != ")" || len(call.args) > 0 {
				call.args = append(call.args, p.expression())
				if !p.has(",") {
					break
				}
			}
			p.want(")")
			x = call
		default:
			return x // also behind an error: the end of the file is no sign
		}
	}
}

func (p *parser) primary() *expr {
	t := p.at()
	e := &expr{op: numberExpr, line: t.line}
	switch {
	case p.has("("):
		x := p.expression()
		p.want(")")
		return x
	case t.kind == numberToken:
		return p.number()
	case p.has("true"):
		e.typ, e.bits = &ctype{kind: boolKind}, 1
	case p.has("false"):
		e.typ = &ctype{kind: boolKind}
	case p.has("NULL"):
		e.typ = &ctype{kind: nullKind}
	case p.has("INT64_MIN"):
		e.typ, e.bits = &ctype{kind: s64Kind}, 1<<63
	case p.has("INT64_C"):
		e.typ, e.bits = &ctype{kind: s64Kind}, p.digits(63)
	case p.has("UINT64_C"):
		e.typ, e.bits = &ctype{kind: u64Kind}, p.digits(64)
	default:
		return &expr{op: nameExpr, line: t.line, text: p.name()}
	}
	return e
}

// digits reads a number in parentheses that fits into so many bits.
func (p *parser) digits(bits int) uint64 {
	p.want("(")
	t := p.next()
	n, err := strconv.ParseUint(t.text, 0, bits)
	if t.kind != numberToken || err != nil || len(t.text) > 1 && t.text[0] == '0' && t.text[1] != 'x' {
		p.set(errors.New(TagNotInSubset, "a number does not fit into its type", "line", t.line, "found", t.text))
	}
	p.want(")")
	return n
}

// number reads a number that says its type itself: an int or a long in decimal digits, or
// a float in hexadecimal ones.
func (p *parser) number() *expr {
	t := p.next()
	e := &expr{op: numberExpr, line: t.line}
	if strings.HasPrefix(t.text, "0x") && strings.Contains(t.text, "p") {
		text, single := strings.CutSuffix(t.text, "f")
		f, err := strconv.ParseFloat(text, 64)
		e.typ, e.bits = &ctype{kind: f64Kind}, math.Float64bits(f)
		if single {
			e.typ, e.bits = &ctype{kind: f32Kind}, uint64(math.Float32bits(float32(f)))
		}
		if err != nil || single && float64(float32(f)) != f {
			p.set(errors.New(TagNotInSubset, "a float is not one of its type", "line", t.line, "found", t.text))
		}
		return e
	}
	n, err := strconv.ParseInt(t.text, 10, 64)
	if err != nil || len(t.text) > 1 && t.text[0] == '0' {
		p.set(errors.New(TagNotInSubset, "a number without a type does not fit into a long", "line", t.line, "found", t.text))
	}
	e.typ, e.bits = &ctype{kind: s32Kind}, uint64(n)
	if n > math.MaxInt32 {
		e.typ = &ctype{kind: s64Kind} // a long, which int64_t is
	}
	return e
}
