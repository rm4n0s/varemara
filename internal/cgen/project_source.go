package cgen

import (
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
	return p.g.render(func(w *generator) {
		w.set = nil
		unit := *w.prog
		unit.Data, unit.Globals, unit.Funcs = nil, nil, nil
		for _, d := range w.prog.Data {
			if p.Owner(d) == file {
				unit.Data = append(unit.Data, d)
			}
		}
		for _, v := range w.prog.Globals {
			if p.Owner(v) == file {
				unit.Globals = append(unit.Globals, v)
			}
		}
		for _, f := range w.prog.Funcs {
			if p.Owner(f) == file {
				unit.Funcs = append(unit.Funcs, f)
			}
		}
		w.prog = &unit
		w.printf("#include <%s>\n", privateHeader(file))
		first := true
		for _, f := range unit.Funcs {
			if !p.external[f] {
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
	})
}
