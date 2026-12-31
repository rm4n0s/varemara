package cgen

import (
	"bufio"
	"crypto/sha256"
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/rm4n0s/varemara/internal/lower"
)

// Headers are keyed by project-relative paths. Only symbols with a user in
// another unit or an exported name enter a package header. File-local
// prototypes belong in the C file so a header can stand on its own.
type projectHeader struct {
	include      map[string]bool
	forward      map[string]lower.Type
	layout       map[string]lower.Type
	declarations []any
}

func newProjectHeader() *projectHeader {
	return &projectHeader{include: map[string]bool{}, forward: map[string]lower.Type{}, layout: map[string]lower.Type{}}
}

func packageHeader(file string) string {
	dir := path.Dir(file)
	return dir + "/" + path.Base(dir) + ".h"
}

func privateHeader(file string) string {
	return "support/private/" + strings.TrimSuffix(file, ".c") + ".h"
}

func (p *Project) bodyType(user any, t lower.Type) {
	file := p.owners[user]
	if p.bodyTypes[file] == nil {
		p.bodyTypes[file] = map[lower.Type]bool{}
	}
	p.bodyTypes[file][t] = true
}

// need follows by-value edges to complete definitions. A pointer edge
// terminates at the tag, even for a mutually recursive pair.
func (h *projectHeader) need(g *generator, t lower.Type, full bool) {
	switch x := t.(type) {
	case *lower.Ptr:
		h.need(g, x.Elem, false)
	case *lower.Array, *lower.Struct, *lower.FuncPtr:
		name := g.typeName(t)
		if _, fn := t.(*lower.FuncPtr); !fn {
			h.forward[name] = t
			if !full {
				return
			}
		}
		if h.layout[name] != nil {
			return
		}
		h.layout[name] = t
		h.dependencies(g, t)
	}
}

func (h *projectHeader) dependencies(g *generator, t lower.Type) {
	switch x := t.(type) {
	case *lower.Struct:
		for _, field := range x.Fields {
			h.need(g, field.Type, true)
		}
	case *lower.Array:
		h.need(g, x.Elem, true)
	case *lower.FuncPtr:
		h.need(g, x.Result, false)
		for _, param := range x.Params {
			h.need(g, param, false)
		}
	}
}

func (h *projectHeader) signature(g *generator, s any, full bool) {
	switch x := s.(type) {
	case *lower.Func:
		h.need(g, x.Result, full)
		for _, param := range x.Params {
			h.need(g, param.Type, full)
		}
	case *lower.Global:
		h.need(g, x.Type, full)
	}
}

// Headers returns the guarded C project headers, including the private
// dependencies of each source unit. Compile with the project root on the
// include path. The external ABI header of a library remains separate.
func (p *Project) Headers() map[string]string {
	if p.g.checked {
		return p.checkedHeaders()
	}
	g := p.g
	headers := map[string]*projectHeader{}
	get := func(name string) *projectHeader {
		if headers[name] == nil {
			headers[name] = newProjectHeader()
		}
		return headers[name]
	}
	for _, u := range p.Units {
		if u.Foreign != "" || u.Path == threadUnit {
			continue
		}
		get(packageHeader(u.Path))
		h := get(privateHeader(u.Path))
		for t := range p.bodyTypes[u.Path] {
			h.need(g, t, true)
		}
		if p.checks[u.Path] {
			h.need(g, g.words.ContextType, false)
		}
		if u.Path == entryUnit {
			for _, f := range g.prog.Funcs {
				if f.Extern == lower.ReflectCallExtern {
					h.need(g, g.frameStruct(f), true)
				}
			}
			h.need(g, g.words.ContextType, true)
			for _, shape := range g.prog.CallShapes {
				h.need(g, shape, true)
				h.need(g, shape.Result, true)
				for _, param := range shape.Params {
					h.need(g, param, true)
				}
			}
		}
		for ref := range p.uses[u.Path] {
			if owner := p.owners[ref]; owner != "" && owner != u.Path && !strings.HasPrefix(owner, "support/") {
				h.include[packageHeader(owner)] = true
				h.signature(g, ref, true)
			}
		}
	}
	// Process symbols in program order. Shared compiler tables and foreign
	// names have no package interface. Declare just the ones each file uses.
	declare := func(sym any) {
		if !g.written(sym) && len(p.consumers[sym]) == 0 {
			return
		}
		file := p.owners[sym]
		if file != "" {
			local := get(privateHeader(file))
			local.signature(g, sym, true)
			if f, ok := sym.(*lower.Func); ok {
				for _, v := range f.Locals {
					local.need(g, v.Type, true)
				}
			}
			if !p.external[sym] {
				return
			}
			if !strings.HasPrefix(file, "support/") {
				name := packageHeader(file)
				local.include[name] = true
				// C permits incomplete aggregate types in prototypes.
				// Only actual users and definitions need the layout.
				h := get(name)
				h.signature(g, sym, false)
				h.declarations = append(h.declarations, sym)
				return
			}
		}
		for _, user := range p.consumers[sym] {
			if user == file {
				continue
			}
			h := get(privateHeader(user))
			h.signature(g, sym, true)
			h.declarations = append(h.declarations, sym)
		}
	}
	for _, d := range g.prog.Data {
		declare(d)
	}
	for _, v := range g.prog.Globals {
		declare(v)
	}
	for _, f := range g.prog.Funcs {
		declare(f)
	}
	p.shareLayouts(headers)
	// Compute the dependency order once. Each header then sorts only its
	// own layouts instead of scanning the full program type list.
	rank := make(map[string]int, len(g.fnOrder)+len(g.order))
	for _, t := range g.fnOrder {
		rank[g.typeName(t)] = len(rank)
	}
	for _, t := range g.order {
		rank[g.typeName(t)] = len(rank)
	}
	result := map[string]string{}
	result[baseHeader] = guarded(baseHeader, g.projectPrelude())
	if len(p.neon) > 0 {
		result["support/neon.h"] = guarded("support/neon.h", "#include <support/base.h>\n#if defined(__aarch64__)\n#include <arm_neon.h>\n#endif\n")
	}
	for name, h := range headers {
		result[name] = guarded(name, g.render(func(w *generator) { h.write(w, rank) }))
	}
	return result
}

// shareLayouts emits each definition once. All consumers of a layout also
// need its by-value dependencies. Grouping by the exact set of consumers
// therefore gives acyclic includes, even when packages refer to one another.
func (p *Project) shareLayouts(headers map[string]*projectHeader) {
	users := map[string][]string{}
	for _, file := range slices.Sorted(maps.Keys(headers)) {
		for name := range headers[file].layout {
			users[name] = append(users[name], file)
		}
	}
	groups := map[string]string{}
	for _, name := range slices.Sorted(maps.Keys(users)) {
		files := users[name]
		if len(files) < 2 {
			continue
		}
		key := strings.Join(files, "\n")
		dest := groups[key]
		if dest == "" {
			dest = fmt.Sprintf("support/types/%.64s_%x.h", name, shortID(name))
			groups[key] = dest
			headers[dest] = newProjectHeader()
		}
		h := headers[dest]
		t := headers[files[0]].layout[name]
		h.layout[name] = t
		if _, fn := t.(*lower.FuncPtr); !fn {
			h.forward[name] = t
		}
		for _, file := range files {
			delete(headers[file].layout, name)
			headers[file].include[dest] = true
		}
	}
	for _, dest := range groups {
		header := headers[dest]
		needs := newProjectHeader()
		for _, t := range header.layout {
			needs.dependencies(p.g, t)
		}
		maps.Copy(header.forward, needs.forward)
		for name := range needs.layout {
			if header.layout[name] != nil {
				continue
			}
			other := groups[strings.Join(users[name], "\n")]
			header.include[other] = true
		}
	}
}

const baseHeader = "support/base.h"

func shortID(name string) []byte {
	hash := sha256.Sum256([]byte(name))
	return hash[:8]
}

func guarded(name, body string) string {
	guard := fmt.Sprintf("VR_HEADER_%X", shortID(name))
	return "#ifndef " + guard + "\n#define " + guard + "\n" + body + "\n#endif\n"
}

func (g *generator) projectPrelude() string {
	if g.strict {
		return strictHead(nil)
	}
	text := strings.Replace(prelude, "Written by the Varemara compiler. Do not edit.", "C support for this project.", 1) + preludeInt
	if g.vectors || slices.ContainsFunc(g.prog.Types, func(s *lower.Struct) bool { return s.Vec != nil }) {
		text += psabi
	}
	if g.vectors {
		if g.readable() {
			// Only the lookup and instruction macros use NEON intrinsics.
			text += strings.Replace(preludeSimd, "#include <arm_neon.h>\n", "", 1)
		} else {
			text += preludeSimd
		}
	}
	if slices.ContainsFunc(g.prog.Funcs, func(f *lower.Func) bool { return f.CPU != 0 }) {
		text += targets
	}
	if g.asksCPU {
		text += preludeCPU
	}
	if g.words.Word() != 8 {
		text += prelude32
	}
	return text
}

func (g *generator) render(body func(*generator)) string {
	var out strings.Builder
	w := *g
	if w.strict {
		w.declared = map[string]bool{}
		w.excused = map[int]bool{}
		w.atomics = map[string]bool{}
		w.helpers = map[string]bool{}
	}
	w.w = bufio.NewWriter(&out)
	body(&w)
	if err := w.w.Flush(); err != nil {
		panic(err)
	} // strings.Builder never fails
	return out.String()
}

func (h *projectHeader) write(g *generator, rank map[string]int) {
	g.printf("#include <%s>\n", baseHeader)
	for _, name := range slices.Sorted(maps.Keys(h.include)) {
		g.printf("#include <%s>\n", name)
	}
	for _, name := range slices.Sorted(maps.Keys(h.forward)) {
		g.printf("typedef %s %s %s;\n", aggregateTag(h.forward[name]), name, name)
	}
	layouts := slices.SortedFunc(maps.Keys(h.layout), func(a, b string) int { return rank[a] - rank[b] })
	for _, name := range layouts {
		if fn, ok := h.layout[name].(*lower.FuncPtr); ok {
			g.functionType(fn)
		} else {
			g.typeDef(h.layout[name])
		}
	}
	for _, decl := range h.declarations {
		switch x := decl.(type) {
		case *lower.Func:
			g.prototype(x)
		case *lower.Global:
			if x.Extern != "" {
				g.global0(x)
			} else {
				g.printf("extern %s;\n", g.globalDecl(x))
			}
		case *lower.Data:
			g.printf("extern const uint8_t %s[%d];\n", g.symbols[x], len(x.Bytes)+1)
		}
	}
}
