package profile

import (
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/types"
)

// The stack of a program (SPEC §22.9): the most that each of its entries can use. It is
// the longest path through the call graph, where every function costs its frame. The
// frames come from the backend that wrote the program.

// A Frame is the stack that one function takes.
type Frame struct {
	Size    int    // its frame, with the return address
	Pushed  int    // the most that its code pushes below the frame for a moment, while it calls nothing
	NoLimit string // why the size is not known, or ""
}

// Frames are what a backend says of the stack of the program that it wrote.
type Frames struct {
	Of     map[string]Frame // the frames of the functions, by their symbols
	Rest   *Frame           // the frame of a function that is not in Of, since its code was put into its callers; nil when each one is there
	Check  int              // what stands between a function whose check fails and the function of the runtime that ends the program
	Start  int              // what the code takes that starts the program, before it calls the first function
	Thread int              // the same for a thread
	From   string           // where the frames come from, for the report
}

// of returns the frame of the function with the symbol given.
func (f *Frames) of(symbol string) (Frame, bool) {
	if frame, ok := f.Of[symbol]; ok {
		return frame, true
	}
	if f.Rest != nil {
		return *f.Rest, true
	}
	return Frame{}, false
}

// A StackReport is what "varemara stack" prints.
type StackReport struct {
	Entries   []StackEntry
	Frames    string   // where the frames come from
	AsWritten []string // the functions without a body whose number the source has, in the order of their names
}

// A StackEntry is a function that something outside the program starts: the system, a
// thread, or C.
type StackEntry struct {
	Name    string // main, "thread sampler.run", or the name in C of an exported function
	Pos     source.Pos
	Bytes   int
	NoLimit string // why there is no number, or ""
	Path    string // the functions of the deepest path, as a route
}

// The functions of the runtime that a panic runs through (std/runtime/panic.vare).
// newPanic lets the first panic of the program pass, and stops every other one there;
// raise calls the handler and does not come back.
const (
	newPanic = lower.RuntimePath + ".newPanic"
	raise    = lower.RuntimePath + ".raise"
)

// A phase says what can still happen in a function.
type phase int

const (
	calm     phase = iota // no panic runs: a check that fails calls the handler
	panicked              // a panic runs: another one stops in newPanic
	stopping              // the second one is being stopped: its own checks are not counted, since nothing could stop them but the same function
)

// A need is the most stack that a function uses, with all that it calls.
type need struct {
	bytes   int
	noLimit string
	path    []*Node // the function and those below it on the deepest path
}

// deeper returns the need that is larger. One without a limit is larger than any other.
func deeper(a, b need) need {
	if a.noLimit != "" || b.noLimit == "" && a.bytes >= b.bytes {
		return a
	}
	return b
}

type stackKey struct {
	node  *Node
	phase phase
}

// A stacker works out the needs of the functions of a program.
type stacker struct {
	prog    Program
	graph   *Graph
	frames  Frames
	cyclic  map[*Node]bool
	written map[string]int   // the numbers of //vare:stack, by the name in C
	export  map[string]*Node // the functions that the program exports, by the name in C
	needs   map[stackKey]need
	used    map[*Node]bool // the functions whose number was taken as written
	quiet   map[string]bool
}

// Stack returns the report of the program, whose functions have the frames given. The
// program is lowered with lower.Options.Links.
func Stack(p Program, frames Frames) *StackReport {
	s := &stacker{
		prog: p, graph: NewGraph(p), frames: frames, cyclic: map[*Node]bool{}, written: writtenStacks(p.Packages),
		export: map[string]*Node{}, needs: map[stackKey]need{}, used: map[*Node]bool{}, quiet: map[string]bool{},
	}
	for _, group := range s.graph.Groups() {
		for _, n := range group {
			s.cyclic[n] = true
		}
	}
	for _, n := range s.graph.Nodes {
		if n.Func.Export != "" {
			s.export[n.Func.Export] = n
		}
	}
	s.declarations()
	report := &StackReport{Frames: frames.From, Entries: s.entries()}
	for n := range s.used {
		report.AsWritten = append(report.AsWritten, fmt.Sprintf("%s (//vare:stack %d)", n.Name, s.written[n.Func.Extern]))
	}
	slices.Sort(report.AsWritten)
	return report
}

// declarations notes which packages have functions that are no steps.
func (s *stacker) declarations() {
	eachFunc(s.prog.Packages, func(pkg Package, _ *ast.FuncDecl, fn *types.Func) {
		if fn.Pkg() != nil && fn.Pkg().NoStep() {
			s.quiet[pkg.Path] = true
		}
	})
	s.quiet[lower.RuntimePath] = true
}

// writtenStacks returns the numbers of the directives //vare:stack, by the name of the
// function in C: a program says with a declaration of its own what a function takes that
// the runtime declares and the program supplies in assembly (SPEC §13.1).
func writtenStacks(packages []Package) map[string]int {
	written := map[string]int{}
	eachFunc(packages, func(_ Package, _ *ast.FuncDecl, fn *types.Func) {
		if n, ok := fn.Stack(); ok {
			written[fn.Extern()] = max(n, written[fn.Extern()])
		}
	})
	return written
}

// eachFunc calls f for every function and method that the packages declare.
func eachFunc(packages []Package, f func(pkg Package, d *ast.FuncDecl, fn *types.Func)) {
	for _, pkg := range packages {
		if pkg.Info == nil {
			continue
		}
		for _, file := range pkg.Files {
			for _, decl := range file.Decls {
				if d, ok := decl.(*ast.FuncDecl); ok {
					if fn, ok := pkg.Info.Defs[d.Name].(*types.Func); ok {
						f(pkg, d, fn)
					}
				}
			}
		}
	}
}

// entries returns the entries of the program: main, the functions of the threads, and
// the exported functions, in the order of the source.
func (s *stacker) entries() []StackEntry {
	var list []StackEntry
	if start := s.graph.Node(s.prog.Lowered.Start); start != nil {
		e := s.entry("main", start, s.need(start, calm))
		e.Bytes += s.frames.Start
		for i, n := range s.need(start, calm).path {
			if n.Func.Name == "main.main" {
				e.Path = pathString(s.need(start, calm).path[i:]) // what the runtime does before main is no news
				e.Pos = n.Func.Pos
			}
		}
		list = append(list, e)
	}
	list = append(list, s.threads()...)
	for _, n := range s.graph.Nodes {
		if n.Func.Export == "" || strings.HasPrefix(n.Func.Name, lower.RuntimePath+".") && n.Func.Export != startExport {
			continue
		}
		list = append(list, s.entry(n.Func.Export, n, s.need(n, calm)))
	}
	return list
}

// startExport is the name in C of the function that a program without an operating
// system calls first (SPEC §13.1).
const startExport = "vr_init"

func (s *stacker) entry(name string, n *Node, need need) StackEntry {
	return StackEntry{Name: name, Pos: n.Func.Pos, Bytes: need.bytes, NoLimit: need.noLimit, Path: pathString(need.path)}
}

// need returns the most stack that the function uses in the phase.
func (s *stacker) need(n *Node, at phase) need {
	key := stackKey{n, at}
	if have, ok := s.needs[key]; ok {
		return have
	}
	got := s.work(n, at, func(_ *Call, to *Node) (need, bool) { return s.need(to, at), true })
	s.needs[key] = got
	return got
}

// work works out the need of the function: its frame, and below it the most of what it
// calls. below gives the need of one call, or false for one that is not counted.
func (s *stacker) work(n *Node, at phase, below func(call *Call, to *Node) (need, bool)) need {
	name := n.Func.Name
	if name == raise && at != calm {
		return need{path: []*Node{n}} // newPanic did not come back
	}
	if s.cyclic[n] {
		return need{noLimit: "recursion " + recursionOf(n), path: []*Node{n}}
	}
	if !n.Func.HasBody {
		return s.bodyless(n, at)
	}
	frame, ok := s.frames.of(n.Func.Symbol)
	if !ok {
		frame.NoLimit = "the backend did not say how much stack " + n.Name + " takes"
	}
	if frame.NoLimit != "" {
		return need{noLimit: frame.NoLimit, path: []*Node{n}}
	}
	inner := at
	if name == raise {
		inner = panicked
	}
	raises := false
	var most need
	for _, call := range n.Calls {
		if call.Stmt == nil {
			continue // a literal runs where its value is called
		}
		for _, to := range call.To {
			var one need
			switch {
			case to.Func.Name == callHandler:
				one = s.handler(to)
			case to.Func.Name == newPanic && inner == calm:
				one = s.need(to, panicked)
			case inner != at:
				one = s.need(to, inner)
			default:
				if one, ok = below(call, to); !ok {
					continue
				}
			}
			raises = raises || to.Func.Name == raise
			most = deeper(most, one)
		}
	}
	if s.checks(n) {
		switch {
		case inner == stopping:
		case inner == panicked || raises:
			// The panic that ran first is the one that the function began.
			most = deeper(most, s.again())
		default:
			check := s.need(s.graph.Node(s.prog.Lowered.Check), calm)
			check.bytes += s.frames.Check
			most = deeper(most, check)
		}
	}
	return need{
		bytes:   frame.Size + max(frame.Pushed, most.bytes),
		noLimit: most.noLimit,
		path:    append([]*Node{n}, most.path...),
	}
}

// recursionOf returns the shortest cycle through the function, or through the first one
// on it that is of the source.
func recursionOf(n *Node) string {
	for _, m := range cycle(n) {
		if !m.Func.Stub {
			return pathString(cycle(m))
		}
	}
	return n.Name
}

// bodyless returns the need of a function without a body: that of the function of the
// program that is exported under its name, what the backend says of one that it writes
// itself, or the number that the source gives.
func (s *stacker) bodyless(n *Node, at phase) need {
	if to := s.export[n.Func.Extern]; to != nil {
		return s.need(to, at)
	}
	if frame, ok := s.frames.Of[n.Func.Extern]; ok { // the backend writes it
		return need{bytes: frame.Size + frame.Pushed, noLimit: frame.NoLimit, path: []*Node{n}}
	}
	bytes, ok := s.written[n.Func.Extern]
	if !ok {
		return need{noLimit: n.Name + " has no body and no //vare:stack", path: []*Node{n}}
	}
	s.used[n] = true
	return need{bytes: returnAddress + bytes, path: []*Node{n}}
}

// returnAddress is what a call puts on the stack.
const returnAddress = 8

// handler returns the need of callHandler with the panic handler below it.
func (s *stacker) handler(call *Node) need {
	frame, _ := s.frames.of(call.Func.Symbol)
	path := []*Node{call}
	if s.graph.Handler == nil {
		return need{bytes: frame.Size, path: path}
	}
	below := s.need(s.graph.Handler, panicked)
	return need{bytes: frame.Size + max(frame.Pushed, below.bytes), noLimit: below.noLimit, path: append(path, below.path...)}
}

// again returns the need of a check that fails while a panic runs: the runtime stops the
// thread there.
func (s *stacker) again() need {
	check := s.graph.Node(s.prog.Lowered.Check)
	frame, _ := s.frames.of(check.Func.Symbol)
	frame.Size += s.frames.Check
	for _, n := range s.graph.Nodes {
		if n.Func.Name == newPanic {
			below := s.need(n, stopping)
			return need{bytes: frame.Size + max(frame.Pushed, below.bytes), noLimit: below.noLimit, path: append([]*Node{check}, below.path...)}
		}
	}
	return need{bytes: frame.Size, path: []*Node{check}}
}

// checks reports whether the function has a check of its own that can end the program.
// One without a context has none that reaches the runtime.
func (s *stacker) checks(n *Node) bool {
	return s.graph.Node(s.prog.Lowered.Check) != nil && n.Func.Context() != nil && lower.CanPanic(n.Func)
}

// threads returns the entries of the threads: every function of the program, or of a
// package of the library whose functions are steps, that the start of a thread calls
// through a value.
func (s *stacker) threads() []StackEntry {
	start := s.graph.Node(s.prog.Lowered.Thread)
	if start == nil {
		return nil
	}
	inside := func(n *Node) bool {
		at := ""
		for _, p := range s.prog.Packages {
			if len(p.Path) > len(at) && strings.HasPrefix(n.Func.Name, p.Path+".") {
				at = p.Path
			}
		}
		return s.quiet[at]
	}
	// The functions that the start of a thread runs itself, and those that it is
	// there for.
	before := map[*Node]bool{start: true}
	found := map[*Node]bool{}
	for queue := []*Node{start}; len(queue) > 0; queue = queue[1:] {
		for _, call := range queue[0].Calls {
			for _, to := range call.To {
				switch {
				case byValue(call) && !inside(to):
					found[to] = true
				case !before[to] && inside(to):
					before[to] = true
					queue = append(queue, to)
				}
			}
		}
	}
	var list []StackEntry
	for _, n := range s.graph.Nodes {
		if !found[n] {
			continue
		}
		// The deepest path of a thread that runs this one and none of the others.
		memo := map[*Node]need{}
		var one func(*Node) need
		one = func(m *Node) need {
			if have, ok := memo[m]; ok {
				return have
			}
			got := s.work(m, calm, func(call *Call, to *Node) (need, bool) {
				switch {
				case found[to] && byValue(call):
					return s.need(to, calm), to == n
				case before[to]:
					return one(to), true
				}
				return s.need(to, calm), true
			})
			memo[m] = got
			return got
		}
		most := one(start)
		e := s.entry("thread "+n.Name, n, most)
		e.Bytes += s.frames.Thread
		if i := slices.Index(most.path, n); i >= 0 {
			e.Path = pathString(most.path[i:])
		}
		list = append(list, e)
	}
	return list
}

// byValue reports whether the call is one of a function value.
func byValue(call *Call) bool {
	return call.Stmt != nil && strings.HasPrefix(call.Stmt.Through, lower.LinkFunc)
}

// Limit adds a diagnostic for each entry that can need more than the bytes given, or
// that has no limit.
func (r *StackReport) Limit(bytes int, diags *source.Diagnostics) {
	for _, e := range r.Entries {
		switch {
		case e.NoLimit != "":
			diags.Add(e.Pos, "-stack-limit %d: the stack of %s has no limit: %s", bytes, e.Name, e.NoLimit)
		case e.Bytes > bytes:
			diags.Add(e.Pos, "-stack-limit %d: %s can need %d bytes of the stack: %s", bytes, e.Name, e.Bytes, e.Path)
		}
	}
}

// Print writes the report. It fails with StackPrintFailed.
func (r *StackReport) Print(w io.Writer) error {
	var b strings.Builder
	width := len("entry")
	for _, e := range r.Entries {
		width = max(width, len(e.Name))
	}
	fmt.Fprintf(&b, "%-*s  %8s   deepest path\n", width, "entry", "bytes")
	for _, e := range r.Entries {
		if e.NoLimit != "" {
			fmt.Fprintf(&b, "%-*s  no limit: %s\n", width, e.Name, e.NoLimit)
			continue
		}
		fmt.Fprintf(&b, "%-*s  %8d   %s\n", width, e.Name, e.Bytes, e.Path)
	}
	fmt.Fprintf(&b, "frames: %s\n", r.Frames)
	if len(r.AsWritten) > 0 {
		fmt.Fprintf(&b, "taken as written: %s\n", strings.Join(r.AsWritten, ", "))
	}
	b.WriteString("not counted: what the system or the processor puts on the stack at the entry, at an interrupt and at a signal\n")
	if _, err := io.WriteString(w, b.String()); err != nil {
		return errors.NewErr(TagStackPrintFailed, err)
	}
	return nil
}

// TagStackPrintFailed is the tag of the error of a report that cannot be written.
const TagStackPrintFailed = "StackPrintFailed"
