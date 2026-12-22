package cgen

import (
	"regexp"
	"slices"
	"strings"

	"github.com/rm4n0s/varemara/internal/lower"
)

// Who uses what in strict C (SPEC §22.11, SC-9): a function or a variable is
// "static" when one file uses it, and one that nothing uses is not written,
// since the C compilers warn about it.

// note says that the function or variable being visited names s: a
// *lower.Func, a *lower.Global or a *lower.Data.
func (g *generator) note(s any) {
	if g.strict {
		g.names[g.user] = append(g.names[g.user], s)
	}
}

// A readGlobal stands among the names of a function for a variable that it
// reads, or whose address it takes. (It names the variable too.)
type readGlobal struct{ v *lower.Global }

// visitStore visits the place that a statement stores into. A variable of the
// program is named by that and not read.
func (g *generator) visitStore(p lower.Place) {
	for whole := p; ; {
		switch q := whole.(type) {
		case *lower.FieldOf:
			whole = q.X
			continue
		case *lower.IndexOf:
			g.visitExpr(q.Index)
			whole = q.X
			continue
		case *lower.GlobalRef:
			g.note(q.Global)
			return
		}
		g.visitPlace(p)
		return
	}
}

// unread reports whether nothing reads the variable v, which is a store at most
// (or nothing at all in C, for a variable without a size). A C compiler warns
// about one that is static, and leaves the store out: the memory that it kept
// would be lost to the sanitizer that looks for leaks. So it is volatile, and
// the functions that store into it name it (onlyStored).
func (g *generator) unread(v *lower.Global) bool {
	return g.usage != nil && v.Extern == "" && !v.ReadOnly && (!g.usage.read[v] || lower.Sizeof(v.Type) == 0)
}

// onlyStored returns the variables of the program that the function f stores
// into and that nothing reads.
func (g *generator) onlyStored(f *lower.Func) []*lower.Global {
	if g.usage == nil {
		return nil
	}
	var list []*lower.Global
	for _, s := range g.names[f] {
		v, ok := s.(*lower.Global)
		if ok && g.unread(v) && !slices.Contains(list, v) {
			list = append(list, v)
		}
	}
	return list
}

// usage is what the files of a program use of each other.
type usage struct {
	used     map[Part]map[any]bool  // what the functions and variables of a file name
	read     map[*lower.Global]bool // the variables that something reads
	external map[any]bool           // what a file defines and another one uses, or C does (//vare:export)
}

// home returns the file that has the definition of s.
func (g *generator) home(s any) Part {
	if f, ok := s.(*lower.Func); ok && g.part != Whole && IsCrypto(f) {
		return Crypto
	}
	if g.part == Whole {
		return Whole
	}
	return Main
}

// threadStart is the function of threads.c that starts a thread, which then
// calls vr_thread_main.
const threadStart = "vr_thread_start"

// threadMain stands for vr_thread_main in the walk of links.
type threadMain struct{}

// StrictThreads returns Threads with the functions that the program p asks for:
// one that no file uses is not written (SC-9).
func StrictThreads(p *lower.Program) string {
	wants := map[string]bool{}
	for _, f := range p.Funcs {
		wants[f.Extern] = true
	}
	var parts []string
	for _, part := range strings.Split(Threads, "\n\n") {
		var lines []string
		for _, line := range strings.Split(part, "\n") {
			name := threadsFunc.FindString(line)
			if name == "vr_thread_main" || name == "vr_thread_entry" {
				name = threadStart
			}
			if name != "" && !wants[name] {
				if strings.HasSuffix(line, "{") {
					lines = nil // a function, with the comment before it
					break
				}
				continue // a prototype
			}
			lines = append(lines, line)
		}
		if text := strings.Join(lines, "\n"); text != "" && !strings.HasSuffix(text, "*/") {
			parts = append(parts, text)
		}
	}
	return strings.TrimSuffix(strings.Join(parts, "\n\n"), "\n") + "\n"
}

// threadsFunc finds the function of Threads that a line is about.
var threadsFunc = regexp.MustCompile(`vr_(thread|sizeof)_[a-z]+`)

// links works out the usage of a whole program. A piece of one, without a start
// and without a function for C, has none: everything in it may be called.
func (g *generator) links() {
	type node struct {
		file Part
		s    any
	}
	var next []node
	u := &usage{used: map[Part]map[any]bool{Whole: {}, Main: {}, Crypto: {}}, read: map[*lower.Global]bool{}, external: map[any]bool{}}
	done := map[node]bool{}
	main := Whole
	if g.part != Whole {
		main = Main
	}
	// use says that the file names s, whose own names are looked at in the
	// file that defines it: in this one for a copy (copied).
	use := func(file Part, s any) {
		u.used[file][s] = true
		if f, ok := s.(*lower.Func); ok && f.Extern == threadStart && g.prog.Thread != nil {
			next = append(next, node{main, threadMain{}})
		}
		at := g.home(s)
		if f, ok := s.(*lower.Func); ok && file == Crypto && f.HasBody && f.Export == "" && isHelper(f) {
			at = Crypto
		} else if at != file {
			u.external[s] = true
		}
		if n := (node{at, s}); !done[n] {
			done[n] = true
			next = append(next, n)
		}
	}
	roots := 0
	for _, f := range g.prog.Funcs {
		if f.Export != "" {
			use(g.home(f), f)
			u.external[f] = true
			roots++
		}
	}
	if g.prog.Start == nil && roots == 0 {
		return
	}
	for _, f := range []*lower.Func{g.prog.Start, g.prog.AsanReport} {
		if f != nil {
			use(main, f)
		}
	}
	if g.prog.Check != nil {
		use(main, g.prog.Check) // by vr_panic, which each file has
		if g.part != Whole {
			use(Crypto, g.prog.Check)
		}
	}
	for len(next) > 0 {
		n := next[0]
		next = next[1:]
		if n.s == any(threadMain{}) {
			use(main, g.prog.Thread) // by vr_thread_main
			continue
		}
		for _, s := range g.names[n.s] {
			if r, ok := s.(readGlobal); ok {
				u.read[r.v] = true
				continue
			}
			use(n.file, s)
		}
	}
	g.usage = u
}

// written reports whether the file has the definition of s, a function with a
// body, a variable or constant bytes, when it is the one of this file.
func (g *generator) written(s any) bool {
	if g.usage == nil {
		return true
	}
	for _, used := range g.usage.used {
		if used[s] {
			f, ok := s.(*lower.Func)
			return !ok || !isHelper(f) || g.part == Whole || g.usage.used[g.part][s]
		}
	}
	return false
}

// named reports whether the file has to declare s: it uses it, or defines it.
func (g *generator) named(s any) bool {
	return g.usage == nil || g.usage.used[g.part][s] || g.home(s) == g.part && g.written(s)
}

// linkage returns "static " for what only this file uses.
func (g *generator) linkage(s any) string {
	if g.usage == nil || g.usage.external[s] {
		return ""
	}
	return "static "
}
