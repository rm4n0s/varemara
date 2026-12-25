package c

import (
	"fmt"
	"slices"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/check/lowered"

	_ "embed" // the head of a module
)

// A program for a word of 32 bits is a module of WebAssembly. What its C has besides
// that of every other program is the section "A module of WebAssembly" of SHAPES-c.md.

// moduleHead is what stands behind the head in the C of a module: the block
// `c-module` of SHAPES-c.md (TestHead compares the two).
//
//go:embed head_module.txt
var moduleHead string

// instructions are the functions of the lowered form that are an instruction of
// WebAssembly, by their names in C, with their bodies. %[1]s is the first parameter.
func instructions() map[string]string {
	return map[string]string{
		"vr_wasm_memory_grow": "return (uint32_t)__builtin_wasm_memory_grow(0, %[1]s);",
		"vr_wasm_memory_copy": "(void)__builtin_memmove(%[1]s, %[2]s, %[3]s);",
		"vr_wasm_memory_fill": "(void)__builtin_memset(%[1]s, %[2]s, %[3]s);",
	}
}

// A hosted is what the prototype of a function has that the host of a module gives, or
// that is an instruction.
type hosted struct {
	module, name string  // of a function of the host
	body         []token // of an instruction, without its braces, or nil
}

// inModule says whether a function without a body has a declaration of its own in the C
// of a module, with a name that no other file knows.
func (p *program) inModule(f *lowered.Function) bool {
	_, instruction := instructions()[f.Extern]
	return !f.HasBody && p.low.Word == 4 && (f.Module != "" || instruction)
}

// host reads the declaration of such a function, which starts with an attribute of
// clang.
func (p *parser) host() {
	line := p.at().line
	p.want("__attribute__", "(", "(")
	h := &hosted{}
	proto := &prototype{line: line, hosted: h}
	if p.has("unused") {
		p.want(")", ")", "static", "inline")
		proto.static = true
	} else {
		text := func() string {
			p.want("(")
			t := p.next()
			if t.kind != stringToken {
				p.set(errors.New(TagNotInSubset, "expected a string", "line", t.line, "found", t.text))
			}
			p.want(")")
			return t.text
		}
		p.want("import_module")
		h.module = text()
		p.want(",", "import_name")
		h.name = text()
		p.want(")", ")")
	}
	typ := p.typ()
	proto.name = p.name()
	proto.signature = p.parameters()
	proto.result = typ
	if proto.static {
		p.want("{")
		h.body = []token{} // and not nil
		for p.err == nil && !p.has("}") {
			if p.at().kind == endToken {
				p.want("}")
				break
			}
			h.body = append(h.body, p.next())
		}
	} else {
		p.want(";")
	}
	p.come(prototypePhase)
	p.f.prototypes = append(p.f.prototypes, proto)
}

// isHosted says why the declaration is not the one of the function of the lowered form,
// or "". Its types are compared here and not at a call alone, as those of a function of
// C are: the declaration is what the host reads.
func (p *program) isHosted(c *prototype, f *lowered.Function) string {
	h := c.hosted
	if h == nil {
		return "is not said to be of the host of the module, or an instruction"
	}
	of := &lowered.Type{Kind: lowered.Func, Result: f.Result}
	for _, v := range f.Params {
		of.Params = append(of.Params, v.Type)
	}
	if why := p.ts.signature(&c.signature, of); why != "" {
		return "has another type: " + why
	}
	if f.Module != "" {
		if h.body != nil || h.module != f.Module || h.name != f.Extern {
			return fmt.Sprintf("is %s of %s, and in the lowered form %s of %s", h.name, h.module, f.Extern, f.Module)
		}
		return ""
	}
	names := make([]any, len(c.names))
	for i, n := range c.names {
		names[i] = n
	}
	want, err := lex(fmt.Sprintf(instructions()[f.Extern], names...), 1)
	if err != nil || h.body == nil || !slices.EqualFunc(h.body, want[:len(want)-1], func(a, b token) bool { return a.kind == b.kind && a.text == b.text }) {
		return "is not the instruction " + f.Extern
	}
	return ""
}
