package c

import (
	"fmt"
	"os"
	"strings"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/check/lowered"
	"github.com/rm4n0s/varemara/check/meaning"
	"github.com/rm4n0s/varemara/check/x86"

	_ "embed" // the head of the C files
)

// TagFileUnreadable is the tag of the error for a file that cannot be read.
const TagFileUnreadable = "FileUnreadable"

// head is what every C file starts with: the block `c-head` of SHAPES-c.md
// (TestHead compares the two).
//
//go:embed head.txt
var head string

// panicName is the function that every `panic` calls.
const panicName = "vr_panic"

// A program is a C file with the lowered form that it was written from.
type program struct {
	shared     map[string]bool // linkage independently derived for a checked project
	low        *lowered.Program
	f          *file
	ts         *types
	helpers    map[string]helper
	prototypes map[string]*prototype // by the name in C
	variables  map[string]*variable
	symbols    map[string]string // what a name of C is called in the lowered form
}

// A Table is what the validator says of constant bytes or of a variable.
type Table struct {
	Name  string
	Shown bool
	Why   string
}

// Report is what the validator says of a C file.
type Report struct {
	Project   string    // digest of the complete checked inventory, if any
	Functions []Verdict // in the order of the lowered form
	Tables    []Table

	// The start of the program: 1, or 0 for a program that is entered through its
	// exported functions.
	Entries, EntriesShown int

	Problems []string // what is wrong with the file as a whole

	outside []string // values of C
}

// ReadFile reads the C file with the name and compares it with the lowered form.
func ReadFile(low *lowered.Program, name string) (*Report, error) {
	text, err := os.ReadFile(name)
	if err != nil {
		return nil, errors.NewErr(TagFileUnreadable, err).SetMetadata("file", name)
	}
	return Check(low, string(text))
}

// Check compares the text of a C file with the lowered form. The error is that
// of a file that is not in the subset of SHAPES-c.md.
func Check(low *lowered.Program, text string) (*Report, error) {
	p, err := load(low, text)
	if err != nil {
		return nil, err
	}
	return p.check(), nil
}

// load parses the text of a C file.
func load(low *lowered.Program, text string) (*program, error) {
	head := head
	if low.Word == 4 {
		head += moduleHead
	}
	rest, ok := strings.CutPrefix(text, head)
	if !ok {
		line := 1
		for i := 0; i < len(text) && i < len(head) && text[i] == head[i]; i++ {
			if text[i] == '\n' {
				line++
			}
		}
		return nil, errors.New(TagNotInSubset, "the file does not start with the text of SHAPES-c.md", "line", line)
	}
	tokens, err := lex(rest, 1+strings.Count(head, "\n"))
	if err != nil {
		return nil, err
	}
	f, err := parse(tokens, low.Sanitizer, low.Word)
	if err != nil {
		return nil, err
	}
	return newProgram(low, f), nil
}

func newProgram(low *lowered.Program, f *file) *program {
	return &program{low: low, f: f, helpers: helpers(low.Word), ts: &types{f: f, pairs: map[string]*lowered.Type{}, address: lowered.Address(low.Word)},
		prototypes: map[string]*prototype{}, variables: map[string]*variable{}, symbols: map[string]string{}}
}

// say adds something that is wrong with the file.
func (r *Report) say(format string, args ...any) {
	r.Problems = append(r.Problems, fmt.Sprintf(format, args...))
}

func (p *program) check() *Report {
	r := &Report{}
	p.nameFunctions(r)
	p.nameVariables(r)
	if len(r.Problems) > 0 {
		// The names do not fit: nothing can be compared.
		for _, f := range p.low.Functions {
			r.Functions = append(r.Functions, Verdict{Function: f, Taken: !f.HasBody, Why: "the names of the C file are not those of the lowered form"})
		}
		r.Entries = 1
		return r
	}
	bodies := map[string]*function{}
	for _, f := range p.f.bodies {
		if bodies[f.name] != nil {
			r.say("line %d: %s has two bodies", f.line, f.name)
		}
		bodies[f.name] = f
	}
	names := map[string]string{}
	for name, symbol := range p.symbols {
		names[symbol] = name
	}
	for _, f := range p.low.Functions {
		if !f.HasBody {
			r.Functions = append(r.Functions, Verdict{Function: f, Taken: true})
			continue
		}
		name := names[meaning.Symbol(f)]
		body := bodies[name]
		delete(bodies, name)
		if body == nil {
			r.Functions = append(r.Functions, Verdict{Function: f, Why: "the C has no body for it"})
			continue
		}
		if why := agree(p.prototypes[name], &body.prototype); why != "" {
			r.Functions = append(r.Functions, Verdict{Function: f, Line: body.line, Why: why})
			continue
		}
		r.Functions = append(r.Functions, p.compare(f, body))
	}
	r.Tables = p.tables(r)
	p.parts(r, bodies)
	for _, f := range p.f.bodies {
		if bodies[f.name] == f {
			r.say("line %d: the lowered form has no function for %s", f.line, f.name)
		}
	}
	return r
}

// agree says why a prototype and a definition are not of one function, or "".
func agree(a, b *prototype) string {
	same := a.static == b.static && a.noReturn == b.noReturn && len(a.params) == len(b.params) && sameType(a.result, b.result)
	for i := range a.params {
		same = same && i < len(b.params) && sameType(a.params[i], b.params[i])
	}
	if !same {
		return "the function has another type than its prototype"
	}
	return ""
}

// nameFunctions pairs the prototypes with the functions of the lowered form, in
// their order. Several functions of the lowered form may be one function of C;
// it has one prototype then.
func (p *program) nameFunctions(r *Report) {
	list := p.f.prototypes
	if len(list) > 0 && list[0].name == panicName {
		p.prototypes[panicName] = list[0]
		list = list[1:]
	} else {
		r.say("the file has no prototype of %s", panicName)
	}
	seen, exported := map[string]bool{}, map[string]bool{}
	fixed := map[string]int{} // how many parameters stand in front of the "..." of a function of C
	for _, f := range p.low.Functions {
		exported[f.Export] = true
		if n := fixed[f.Extern]; f.Variadic > 0 && (n == 0 || f.Variadic < n) {
			fixed[f.Extern] = f.Variadic
		}
	}
	for _, f := range p.low.Functions {
		symbol, inModule := meaning.Symbol(f), p.inModule(f)
		linked := symbol // what the linker knows it by
		if f.Module != "" && !inModule {
			// A function of a library of Windows has its own name in C. The linker cannot
			// tell two of one name apart, so a call of the second one is not shown.
			linked = f.Extern
		}
		if !inModule && (seen[linked] || !f.HasBody && exported[linked]) {
			continue // its prototype stands where the other one is
		}
		seen[linked] = true
		if len(list) == 0 {
			r.say("the file has no prototype for %s", linked)
			return
		}
		c := list[0]
		list = list[1:]
		switch {
		case p.prototypes[c.name] != nil:
			r.say("line %d: two functions have the name %s", c.line, c.name)
		case inModule || c.hosted != nil:
			if why := p.isHosted(c, f); why != "" {
				r.say("line %d: %s %s", c.line, c.name, why)
			}
		case c.link != "" && !linkMatches(c, linked):
			r.say("line %d: %s is called %s in the lowered form, and other files know it by that name", c.line, c.link, linked)
		case (!f.HasBody || f.Export != "") && c.link == "" && c.name != linked:
			r.say("line %d: %s is called %s in the lowered form, and other files know it by that name", c.line, c.name, linked)
		case fixed[f.Extern] > 0 && f.Extern != "" && (!c.variadic || len(c.params) != fixed[f.Extern]):
			r.say("line %d: the ... of %s begins behind %d parameters in the lowered form", c.line, c.name, fixed[f.Extern])
		case !f.HasBody:
			// The first use says the types of a function of C. They are compared
			// at every call.
		case c.static != (f.Export == "" && !p.shared[c.name]):
			r.say("line %d: %s can be called from outside, or cannot, and the lowered form says otherwise", c.line, c.name)
		}
		p.prototypes[c.name] = c
		p.symbols[c.name] = symbol
	}
	for _, c := range list {
		r.say("line %d: the lowered form has no function for the prototype of %s", c.line, c.name)
	}
}

// linked says whether the name for the linker of a prototype is the one of a
// function of C whose name C cannot write, as it has a "$" (SPEC §14.1). macOS
// has a "_" in front of every name of C, which this name has to say itself.
func linkMatches(c *prototype, symbol string) bool {
	return strings.Contains(symbol, "$") && (c.link == symbol || c.link == "_"+symbol) && !c.static
}

// evaluator is one with the names of the file. The function symbol gives the
// address of a name of the lowered form.
func (p *program) evaluator(m *meaning.Meaning, symbol func(name string) (*x86.Term, bool)) *evaluator {
	m.Reset(0)
	return &evaluator{
		ts: p.ts, m: m, helpers: p.helpers,
		find: func(name string) (object, bool) {
			v := p.variables[name]
			if v == nil {
				return object{}, false
			}
			at, ok := symbol(p.symbols[name])
			return object{v.typ, at}, ok
		},
		code: func(name string) (*x86.Term, bool) {
			if p.prototypes[name] == nil || name == panicName {
				return nil, false
			}
			return symbol(p.symbols[name])
		},
	}
}
