package cgen

import (
	"github.com/rm4n0s/varemara/internal/lower"
)

// The functions that never return (SPEC §22.11): strict C says it of each with
// C11's own word, _Noreturn, so that whoever reads the C, a person or a tool,
// does not look for what comes after a call.

// endsProgram has the functions of the C library, and of Windows, that do not come
// back.
var endsProgram = map[string]bool{"abort": true, "exit": true, "_exit": true}

// comesBack returns the word for a function that never returns, and nothing for
// any other.
func (g *generator) comesBack(f *lower.Func) string {
	if g.checked {
		return "" // a word that would have to be shown to be true
	}
	if g.never == nil {
		g.never = neverReturn(g.prog.Funcs, g.body)
	}
	if g.never[f] {
		return "_Noreturn "
	}
	return ""
}

// neverReturn returns the functions without a result whose every way ends in a
// panic, in a loop that nothing leaves, or in a call of another one of them. One
// with a result keeps its "return", which SC-3 asks for.
func neverReturn(funcs []*lower.Func, body func(*lower.Func) []lower.Stmt) map[*lower.Func]bool {
	never := map[*lower.Func]bool{}
	for _, f := range funcs {
		// The exit of a page is no function of C, and that of Windows one of a library.
		if !f.HasBody && (f.Module == "" && endsProgram[f.Extern] || f.Module == "kernel32.dll" && f.Extern == "ExitProcess") {
			never[f] = true
		}
	}
	for more := true; more; {
		more = false
		for _, f := range funcs {
			if f.Extern != "" || f.Result != nil || never[f] {
				continue
			}
			if _, ends := way(body(f), never); ends {
				never[f], more = true, true
			}
		}
	}
	return never
}

// way follows a list of statements: left has the labels that a Break of it may
// go to, with nil for a Return, and ends says that nothing comes out at the end
// of the list and no Return is on the way.
func way(list []lower.Stmt, never map[*lower.Func]bool) (left map[*lower.Label]bool, ends bool) {
	left = map[*lower.Label]bool{}
	join := func(inner []lower.Stmt) bool {
		labels, ends := way(inner, never)
		for l := range labels {
			left[l] = true
		}
		return ends
	}
	for _, s := range list {
		stops := false
		switch s := s.(type) {
		case *lower.Return:
			left[nil], stops = true, true
		case *lower.Break:
			left[s.Label], stops = true, true
		case *lower.Panic:
			stops = true
		case *lower.CallStmt:
			f, ok := s.Fn.(*lower.FuncAddr)
			stops = ok && never[f.Fn]
		case *lower.If:
			then, other := join(s.Then), join(s.Else)
			stops = then && other
		case *lower.Block:
			stops = join(s.Stmts) && !left[s.Label]
			delete(left, s.Label)
		case *lower.Loop:
			join(s.Body)
			stops = !left[s.Label]
			delete(left, s.Label)
		}
		if stops {
			return left, !left[nil]
		}
	}
	return left, false
}
