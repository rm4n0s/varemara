package cgen

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/rm4n0s/varemara/internal/lower"
)

// Who uses what in strict C (SPEC §22.11, SC-9): a function or a variable is
// "static" when one file uses it, and one that nothing uses is not written,
// since the C compilers warn about it.

// note says that the function or variable being visited names s: a
// *lower.Func, a *lower.Global or a *lower.Data.
func (g *generator) note(s any) {
	if g.strict || g.project != nil {
		g.names[g.user] = append(g.names[g.user], s)
	}
}

// A readGlobal stands among the names of a function for a variable that it
// reads, or whose address it takes. (It names the variable too.)
type readGlobal struct{ v *lower.Global }

// visitStore visits the place that a statement stores into. A variable of the
// program is named by that and not read.
func (g *generator) visitStore(p lower.Place) {
	if g.project != nil && !g.strict {
		g.visitPlace(p)
		return
	}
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

// unread reports whether nothing reads the variable v, which is a store at
// most. A C compiler warns about one that is static, and leaves the store out:
// the memory that it kept would be lost to the sanitizer that looks for leaks.
// So it is volatile.
func (g *generator) unread(v *lower.Global) bool {
	return !g.checked && g.usage != nil && v.Extern == "" && !v.ReadOnly && !g.usage.read[v]
}

// panics stands among the names of a function that has a check: it calls
// vr_panic, which each file has for itself, and which calls the runtime.
type panics struct{}

// panics reports whether the file has the function vr_panic.
func (g *generator) panics() bool {
	return g.checked || g.usage == nil || g.usage.used[g.part][panics{}]
}

// usage is what the files of a program use of each other.
type usage struct {
	used     map[Part]map[any]bool  // what the functions and variables of a file name
	read     map[*lower.Global]bool // the variables that something reads
	external map[any]bool           // what a file defines and another one uses, or C does (//vare:export), or somebody by another name (lower.Global.Names)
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

// leastStack is the line of Threads with the least stack of a thread.
const leastStack = "const size_t least = (size_t)%d;"

// WithThreadStack returns text, which is Threads or what StrictThreads returns,
// for threads whose stack has room for size bytes at least, in place of 8 MB.
func WithThreadStack(text string, size int) string {
	return strings.Replace(text, fmt.Sprintf(leastStack, 8<<20), fmt.Sprintf(leastStack, size), 1)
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
	for _, v := range g.prog.Globals {
		if isNamed(v) {
			use(main, v)
			u.external[v], u.read[v] = true, true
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
			if s == any(panics{}) {
				u.used[n.file][s] = true
				if g.prog.Check != nil {
					use(n.file, g.prog.Check)
				}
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
	if g.usage == nil || g.checked {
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
	return g.checked || g.usage == nil || g.usage.used[g.part][s] || g.home(s) == g.part && g.written(s)
}

// isNamed reports whether others find the variable by names that the program does
// not use (exceptionNames), so that it is there and no C compiler takes it out.
func isNamed(v *lower.Global) bool { return len(v.Names)+len(v.EndNames) > 0 }

// linkage returns "static " for what only this file uses.
func (g *generator) linkage(s any) string {
	if g.project != nil && !g.project.external[s] {
		// Lowering may have replaced every call with an intrinsic.
		// Keep the source definition private even when no C use remains.
		if g.readable() && len(g.project.consumers[s]) == 0 {
			return "__attribute__((unused)) static "
		}
		return "static "
	}
	if g.project != nil || g.usage == nil || g.usage.external[s] {
		return ""
	}
	return "static "
}
