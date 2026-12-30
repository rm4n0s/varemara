package cgen

import (
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/rm4n0s/varemara/internal/lower"
)

func (g *generator) readable() bool {
	return g.project != nil && !g.strict && !g.checked
}

// localNames binds the source declarations first. In particular a generated
// temporary must never take the name of a later source variable.
func (g *generator) localNames(f *lower.Func) map[*lower.Local]string {
	names := make(map[*lower.Local]string, len(f.Params)+len(f.Locals))
	scope := newNames()
	if !g.readable() {
		if g.strict {
			scope.outer = g.externs
		}
		for _, list := range [][]*lower.Local{f.Params, f.Locals} {
			for _, l := range list {
				names[l] = scope.add(l.Name)
			}
		}
		return names
	}
	for _, s := range g.names[f] {
		scope.used[g.symbols[s]] = true
	}
	next := map[string]int{}
	bind := func(l *lower.Local, name string) {
		if name == "" || name == "_" {
			name = "unused"
		}
		if len(name) > 1 && name[0] == '_' && name[1] >= 'A' && name[1] <= 'Z' {
			name = "n" + name
		}
		base := name
		if reserved[name] {
			base += "_"
		} else if hasReservedPrefix(name) {
			base = "n_" + name
		}
		name = base
		for scope.used[name] || g.global.used[name] && g.isTypeName(name) {
			next[base]++
			name = base + "_" + strconv.Itoa(1+next[base])
		}
		scope.used[name] = true
		names[l] = name
	}
	for _, list := range [][]*lower.Local{f.Params, f.Locals} {
		for _, l := range list {
			if l.Debug != nil && l.Debug.Name != "_" {
				bind(l, l.Debug.Name)
			}
		}
	}
	roles := map[*lower.Local]string{}
	lower.EachStmt(f.Body, func(s lower.Stmt) {
		if c, ok := s.(*lower.CallStmt); ok {
			if d, ok := c.Dst.(*lower.LocalRef); ok {
				roles[d.Local] = "callResult"
			}
		}
	})
	for _, list := range [][]*lower.Local{f.Params, f.Locals} {
		for _, l := range list {
			if names[l] != "" {
				continue
			}
			name := l.Name
			base := strings.TrimRight(name, "0123456789")
			switch {
			case roles[l] != "":
				name = roles[l]
			case base == "t" || base == "t_" || l.Temp:
				name = "value"
				switch l.Type.(type) {
				case *lower.Ptr:
					name = "address"
				case *lower.Bool:
					name = "condition"
				}
			case base == "sel" || base == "sel_":
				name = "selection"
			case base == "res" || base == "res_":
				name = "result"
			}
			bind(l, name)
		}
	}
	return names
}

func (g *generator) isTypeName(name string) bool {
	for _, typ := range g.structs {
		if typ == name {
			return true
		}
	}
	return false
}

// Source writes the declarations, data and bodies belonging to file, in
// program order within each group. The shared lowered program is immutable.
func (p *Project) Source(file string) string {
	text, _ := p.Render(file, false)
	return text
}

// Render writes a source unit and its line map. With lines the compiler
// and debugger see module-relative file names through C line directives.
func (p *Project) Render(file string, lines bool) (string, []Span) {
	if file == threadUnit {
		if p.g.strict {
			return StrictThreads(p.g.prog), nil
		}
		return strings.Replace(Threads, "Written by the Varemara compiler. Do not edit.", "Thread support for this project.", 1), nil
	}
	m := &sourceMap{seen: map[int]bool{}, printed: map[int]bool{}}
	for _, u := range p.Units {
		if u.Path == file {
			m.unit = u
			break
		}
	}
	var helpers, atomics map[string]bool
	text := p.g.render(func(w *generator) {
		helpers, atomics = w.helpers, w.atomics
		if !lines {
			w.set = nil
		}
		if w.readable() {
			w.mapping = m
			if o := m.unit.Origins; o != nil {
				for _, s := range o.preface {
					w.comment(s)
				}
			}
		}
		unit := p.parts[file]
		if unit == nil {
			unit = &lower.Program{}
		}
		w.prog = unit
		if p.neon[file] {
			w.printf("#include <support/neon.h>\n")
		}
		w.printf("#include <%s>\n", privateHeader(file))
		if file == entryUnit {
			w.prog = p.g.prog
			w.projectEntry()
			return
		}
		if p.checks[file] {
			w.printf("\n%s;\n", panicPrototype)
		}
		first := true
		for _, f := range unit.Funcs {
			// Support files have no package header for shared functions.
			if !p.external[f] || strings.HasPrefix(file, "support/") {
				if first {
					w.printf("\n")
					first = false
				}
				w.prototype(f)
			}
		}
		if len(unit.Data)+len(unit.Globals) > 0 {
			w.printf("\n")
			w.defineData()
		}
		for _, f := range unit.Funcs {
			w.function(f)
		}
		// Types, imports and optimized-out declarations may have no
		// executable line in the file. Keep their notes in source order.
		if o := m.unit.Origins; w.mapping != nil && o != nil {
			for i, node := range o.nodes {
				if !m.printed[i] {
					for _, c := range node.comments {
						w.comment(c)
					}
				}
			}
		}
	})
	if p.g.strict {
		// These helpers have internal linkage. Only the unit's own uses
		// and their transitive arithmetic dependencies belong in its head.
		head := strictHead(atomics)
		if len(helpers) > 0 {
			head += StrictHelpers(slices.Collect(maps.Keys(helpers))...)
		}
		text = head + text
	}
	return text, m.spans
}

const panicPrototype = "_Noreturn void vr_panic(vr_ctx *ctx, int32_t kind, int64_t a, int64_t b, int64_t c)"

// projectEntry defines each runtime adapter once. The declaration of an
// adapter used by a Varemara function lives with the other imports of that file.
func (g *generator) projectEntry() {
	if g.module {
		g.printf("%s", preludeWasm)
	}
	if g.prog.Check != nil && (g.checked || len(g.project.checks) > 0) {
		end := "__builtin_trap();"
		if g.strict {
			if !g.checked {
				g.printf("%s;\n", panicPrototype)
			}
			end = "while (true) {\n    }"
		}
		g.printf("\n%s {\n    %s(ctx, kind, a, b, c);\n    %s\n}\n", panicPrototype, g.symbols[g.prog.Check], end)
	}
	for _, f := range g.prog.Funcs {
		if f.Extern == lower.ReflectCallExtern && g.written(f) {
			g.reflectCall(f)
		}
	}
	g.asanHooks()
	if g.main {
		g.thread()
		g.start()
	}
}
