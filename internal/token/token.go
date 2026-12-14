package token

import "strconv"

// Kind is the kind of a token.
type Kind int

// The kinds of tokens.
const (
	Illegal Kind = iota
	EOF
	Comment
	Directive // a "//vare:" comment at the start of a line

	literalBegin
	Ident  // main
	Int    // 12345
	Float  // 123.45
	Imag   // 123.45i
	Rune   // 'a'
	String // "abc"
	literalEnd

	operatorBegin
	Add // +
	Sub // -
	Mul // *
	Quo // /
	Rem // %

	And    // &
	Or     // |
	Xor    // ^
	Shl    // <<
	Shr    // >>
	AndNot // &^

	AddAssign // +=
	SubAssign // -=
	MulAssign // *=
	QuoAssign // /=
	RemAssign // %=

	AndAssign    // &=
	OrAssign     // |=
	XorAssign    // ^=
	ShlAssign    // <<=
	ShrAssign    // >>=
	AndNotAssign // &^=

	LAnd  // &&
	LOr   // ||
	Inc   // ++
	Dec   // --
	Route // ->

	Eql    // ==
	Lss    // <
	Gtr    // >
	Assign // =
	Not    // !

	Neq      // !=
	Leq      // <=
	Geq      // >=
	Define   // :=
	Ellipsis // ...

	LParen // (
	LBrack // [
	LBrace // {
	Comma  // ,
	Period // .

	RParen    // )
	RBrack    // ]
	RBrace    // }
	Semicolon // ;
	Colon     // :
	Tilde     // ~
	operatorEnd

	keywordBegin
	Break
	Case
	Const
	Continue
	Default
	Defer
	Else
	Fallthrough
	For
	Func
	If
	Import
	Interface
	Map
	Package
	Range
	Return
	Struct
	Switch
	Type
	Var

	Cant
	Fail
	Try
	Grows
	Grow
	Resume
	Context
	keywordEnd
)

var names = [...]string{
	Illegal:   "ILLEGAL",
	EOF:       "EOF",
	Comment:   "COMMENT",
	Directive: "DIRECTIVE",

	Ident:  "IDENT",
	Int:    "INT",
	Float:  "FLOAT",
	Imag:   "IMAG",
	Rune:   "RUNE",
	String: "STRING",

	Add: "+",
	Sub: "-",
	Mul: "*",
	Quo: "/",
	Rem: "%",

	And:    "&",
	Or:     "|",
	Xor:    "^",
	Shl:    "<<",
	Shr:    ">>",
	AndNot: "&^",

	AddAssign: "+=",
	SubAssign: "-=",
	MulAssign: "*=",
	QuoAssign: "/=",
	RemAssign: "%=",

	AndAssign:    "&=",
	OrAssign:     "|=",
	XorAssign:    "^=",
	ShlAssign:    "<<=",
	ShrAssign:    ">>=",
	AndNotAssign: "&^=",

	LAnd:  "&&",
	LOr:   "||",
	Inc:   "++",
	Dec:   "--",
	Route: "->",

	Eql:    "==",
	Lss:    "<",
	Gtr:    ">",
	Assign: "=",
	Not:    "!",

	Neq:      "!=",
	Leq:      "<=",
	Geq:      ">=",
	Define:   ":=",
	Ellipsis: "...",

	LParen: "(",
	LBrack: "[",
	LBrace: "{",
	Comma:  ",",
	Period: ".",

	RParen:    ")",
	RBrack:    "]",
	RBrace:    "}",
	Semicolon: ";",
	Colon:     ":",
	Tilde:     "~",

	Break:       "break",
	Case:        "case",
	Const:       "const",
	Continue:    "continue",
	Default:     "default",
	Defer:       "defer",
	Else:        "else",
	Fallthrough: "fallthrough",
	For:         "for",
	Func:        "func",
	If:          "if",
	Import:      "import",
	Interface:   "interface",
	Map:         "map",
	Package:     "package",
	Range:       "range",
	Return:      "return",
	Struct:      "struct",
	Switch:      "switch",
	Type:        "type",
	Var:         "var",

	Cant:    "cant",
	Fail:    "fail",
	Try:     "try",
	Grows:   "grows",
	Grow:    "grow",
	Resume:  "resume",
	Context: "context",
}

// String returns the text of an operator or a keyword, and the name of any
// other kind ("IDENT", "EOF").
func (k Kind) String() string {
	if k >= 0 && int(k) < len(names) && names[k] != "" {
		return names[k]
	}
	return "token(" + strconv.Itoa(int(k)) + ")"
}

var keywords map[string]Kind

func init() {
	keywords = make(map[string]Kind, keywordEnd-keywordBegin-1)
	for k := keywordBegin + 1; k < keywordEnd; k++ {
		keywords[names[k]] = k
	}
}

// Lookup returns the keyword that ident is, or Ident. Go's go, chan, select
// and goto are identifiers.
func Lookup(ident string) Kind {
	if k, ok := keywords[ident]; ok {
		return k
	}
	return Ident
}

// Keywords returns the keywords in the order of their kinds.
func Keywords() []Kind {
	list := make([]Kind, 0, keywordEnd-keywordBegin-1)
	for k := keywordBegin + 1; k < keywordEnd; k++ {
		list = append(list, k)
	}
	return list
}

// Operators returns the operators and delimiters in the order of their
// kinds.
func Operators() []Kind {
	list := make([]Kind, 0, operatorEnd-operatorBegin-1)
	for k := operatorBegin + 1; k < operatorEnd; k++ {
		list = append(list, k)
	}
	return list
}

// IsLiteral reports whether k is an identifier or a literal.
func (k Kind) IsLiteral() bool { return literalBegin < k && k < literalEnd }

// IsOperator reports whether k is an operator or a delimiter.
func (k Kind) IsOperator() bool { return operatorBegin < k && k < operatorEnd }

// IsKeyword reports whether k is a keyword.
func (k Kind) IsKeyword() bool { return keywordBegin < k && k < keywordEnd }

// The precedences of binary operators, from the lowest that binds at all to
// the highest. A token that is not a binary operator has LowestPrec.
const (
	LowestPrec  = 0
	UnaryPrec   = 6
	HighestPrec = 7
)

// Precedence returns the precedence of k as a binary operator, from 1 (||)
// to 5 (* and its like), as in Go, or LowestPrec when k is not one.
func (k Kind) Precedence() int {
	switch k {
	case LOr:
		return 1
	case LAnd:
		return 2
	case Eql, Neq, Lss, Leq, Gtr, Geq:
		return 3
	case Add, Sub, Or, Xor:
		return 4
	case Mul, Quo, Rem, Shl, Shr, And, AndNot:
		return 5
	}
	return LowestPrec
}
