package cgen

import (
	"strconv"
	"strings"

	"github.com/rm4n0s/varemara/internal/lower"
)

// aggregateTag identifies the C definition used for an aggregate type.
func aggregateTag(t lower.Type) string {
	if st, ok := t.(*lower.Struct); ok && st.Union {
		return "union"
	}
	return "struct"
}

// builtinNames has the C names of the built-in structs of SPEC §21.
var builtinNames = map[string]string{
	"String":    "vr_string",
	"Slice":     "vr_slice",
	"Interface": "vr_iface",
	"Dynamic":   "vr_dynamic",
	"FuncValue": "vr_func",
	"Frame":     "vr_frame",
	"Context":   "vr_ctx",
}

// reserved has the names that a C file of this backend cannot give to a
// variable, a field or a function: the keywords of C11, and what the
// headers of the prelude define.
var reserved = wordSet(
	"auto", "break", "case", "char", "const", "continue", "default", "do", "double", "else", "enum",
	"extern", "float", "for", "goto", "if", "inline", "int", "long", "register", "restrict", "return",
	"short", "signed", "sizeof", "static", "struct", "switch", "typedef", "union", "unsigned", "void",
	"volatile", "while", "_Alignas", "_Alignof", "_Atomic", "_Bool", "_Complex", "_Generic",
	"_Imaginary", "_Noreturn", "_Static_assert", "_Thread_local",
	"bool", "true", "false", "NULL", "offsetof", "size_t", "ptrdiff_t", "wchar_t", "max_align_t",
	"int8_t", "int16_t", "int32_t", "int64_t", "uint8_t", "uint16_t", "uint32_t", "uint64_t",
	"intptr_t", "uintptr_t", "intmax_t", "uintmax_t", "asm", "typeof", "main",
)

func wordSet(words ...string) map[string]bool {
	set := map[string]bool{}
	for _, w := range words {
		set[w] = true
	}
	return set
}

// reservedPrefixes start the names of the prelude (vr_, VR_), the macros
// of <stdint.h> (INT8_MIN, UINT64_C) and the names of the C compiler.
var reservedPrefixes = []string{"vr_", "VR_", "INT", "UINT", "__"}

func hasReservedPrefix(name string) bool {
	for _, prefix := range reservedPrefixes {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}

// isReserved reports whether a C file of this backend uses name itself.
func isReserved(name string) bool {
	return reserved[name] || hasReservedPrefix(name)
}

// names gives C names to the names of one scope of the program: the name
// itself where C allows it and nothing else of the scope has it. A word
// of C gets "_" at its end; a name that starts like the names of the
// prelude or of the compiler gets "n_" in front, where "_" at the end
// would change nothing; a name that is taken gets "_" at its end until it
// is free.
type names struct {
	used  map[string]bool
	outer map[string]*lower.Func // names of the file that the scope may not hide, or nil
}

func newNames() *names {
	return &names{used: map[string]bool{}}
}

func (n *names) add(name string) string {
	switch {
	case reserved[name]:
		name += "_"
	case hasReservedPrefix(name):
		name = "n_" + name
	}
	for n.used[name] || n.outer[name] != nil {
		name += "_"
	}
	n.used[name] = true
	return name
}

// typeName returns the C type for t. A struct and an array have a typedef
// with their name; an array is wrapped in a struct, so that it is a value
// as in Varemara.
func (g *generator) typeName(t lower.Type) string {
	switch t := t.(type) {
	case nil:
		return "void"
	case *lower.Int:
		name := "int" + strconv.Itoa(t.Bits) + "_t"
		if !t.Signed {
			name = "u" + name
		}
		return name
	case *lower.Float:
		if t.Bits == 32 {
			return "float"
		}
		return "double"
	case *lower.Bool:
		return "bool"
	case *lower.Ptr:
		if t.Elem == nil {
			return "void *"
		}
		elem := g.typeName(t.Elem)
		if elem[len(elem)-1] == '*' {
			return elem + "*"
		}
		return elem + " *"
	case *lower.Struct:
		return g.structs[t]
	case *lower.Array:
		return g.arrays[t.String()].name
	case *lower.Vec:
		return vecName(t)
	case *lower.FuncPtr:
		return g.funcPtrs[t.String()]
	}
	return "void"
}

// decl returns the declaration of something with the C name given and the
// type t: "int64_t x", "main_Point *p".
func (g *generator) decl(t lower.Type, name string) string {
	typ := g.typeName(t)
	if typ[len(typ)-1] == '*' {
		return typ + name
	}
	return typ + " " + name
}
