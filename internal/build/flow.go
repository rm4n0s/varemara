package build

import (
	"cmp"
	"debug/elf"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/native"
	"github.com/rm4n0s/varemara/internal/obj"
	"github.com/rm4n0s/varemara/internal/profile"
)

// The file of -flow (SPEC §22.9): what the compiler knows of the calls and the loops of a
// program, for a tool that works out times from the executable. The format is that of
// docs/qualification/FLOW.md. There is no time in it.

// flowVersion is the version of the format.
const flowVersion = 1

type flowFile struct {
	Version   int        `json:"flow"`
	Backend   string     `json:"backend"`
	Checked   bool       `json:"checked"`
	Addresses string     `json:"addresses"` // executable, object or none
	Cycles    [][]string `json:"cycles"`
	Functions []flowFunc `json:"functions"`
}

type flowFunc struct {
	Name     string     `json:"name"`
	Symbol   string     `json:"symbol"`
	External bool       `json:"external,omitempty"`
	Address  string     `json:"address,omitempty"`
	Size     int        `json:"size,omitempty"`
	File     string     `json:"file,omitempty"`
	Line     int        `json:"line,omitempty"`
	Calls    []flowCall `json:"calls,omitempty"`
	Loops    []flowLoop `json:"loops,omitempty"`
}

type flowCall struct {
	Kind    string   `json:"kind"`
	Address string   `json:"address,omitempty"`
	Line    int      `json:"line,omitempty"`
	To      []string `json:"to"`
	at      int
}

type flowLoop struct {
	Start string   `json:"start,omitempty"`
	Back  []string `json:"back,omitempty"`
	Line  int      `json:"line,omitempty"`
	Limit *int64   `json:"limit,omitempty"`
	at    int
}

// The kinds of a call.
const (
	flowByName      = "name"
	flowByValue     = "value"
	flowByInterface = "interface"
	flowByCheck     = "check"
	flowByBackend   = "backend"
)

// writeFlow writes the file of -flow for the program that was written, when there is one. It fails with
// FlowWriteFailed, and with FlowNoAddress when the output does not have a function where
// the backend wrote one.
func (a *stackAsk) writeFlow(res *Result) error {
	if a == nil || a.opts.Flow == "" || res.Diags.Len() > 0 || res.Validation != nil && !res.Validation.Shown() {
		return nil
	}
	f := &flowWriter{ask: a, graph: profile.NewGraph(a.program), symbols: map[*lower.Func]string{}}
	f.file = flowFile{Version: flowVersion, Backend: a.opts.Backend, Checked: a.opts.Checked, Addresses: "none", Cycles: [][]string{}}
	facts := map[string]native.FuncFacts{} // by the symbol of the lowered program
	for _, one := range a.facts.Funcs {
		facts[one.Func.Symbol] = one
	}
	f.names(facts)
	if len(facts) > 0 {
		if err := f.readAddresses(facts); err != nil {
			return err
		}
	}
	for _, group := range f.graph.Groups() {
		var names []string
		for _, n := range group {
			names = append(names, f.symbols[n.Func])
		}
		f.file.Cycles = append(f.file.Cycles, names)
	}
	for _, n := range f.graph.Nodes {
		f.file.Functions = append(f.file.Functions, f.function(n.Func, facts))
	}
	text, err := json.MarshalIndent(f.file, "", " ")
	if err != nil {
		return errors.NewErr(TagFlowWriteFailed, err).SetMetadata("file", a.opts.Flow)
	}
	if err := writeText(TagFlowWriteFailed, a.opts.Flow, append(text, '\n')); err != nil {
		return err
	}
	a.opts.made.keep(a.opts.Flow)
	return nil
}

type flowWriter struct {
	ask       *stackAsk
	graph     *profile.Graph
	file      flowFile
	symbols   map[*lower.Func]string // the names of the functions in the output
	addresses map[string]uint64      // where each function is, by its symbol in the output
}

// names notes the name that each function has in the output.
func (f *flowWriter) names(facts map[string]native.FuncFacts) {
	inC := map[string]string{}
	for name, symbol := range f.ask.names {
		if old, ok := inC[symbol]; !ok || name < old { // an exported function has two, and gets the one below
			inC[symbol] = name
		}
	}
	for _, fn := range f.ask.program.Lowered.Funcs {
		name := fn.Symbol
		if c := inC[fn.Symbol]; c != "" {
			name = c
		}
		if one, ok := facts[fn.Symbol]; ok {
			name = one.Symbol
		}
		if other := fn.Extern + fn.Export; other != "" {
			name = other
		}
		f.symbols[fn] = name
	}
}

// readAddresses finds the functions in the symbol table of the output. Two that have one
// name, which a file of C may bring, are told apart by the size.
func (f *flowWriter) readAddresses(facts map[string]native.FuncFacts) error {
	name := f.ask.opts.out.Temp // it has no name yet
	if f.ask.object != "" {
		name = f.ask.object // the output is an archive
	}
	out, err := elf.Open(name)
	if err != nil {
		return errors.NewErr(TagFlowNoAddress, err).SetMetadata("file", f.ask.opts.Output)
	}
	defer func() { _ = out.Close() }()
	symbols, err := out.Symbols()
	if err != nil {
		return errors.NewErr(TagFlowNoAddress, err).SetMetadata("file", f.ask.opts.Output)
	}
	f.file.Addresses = "executable"
	object := out.Type == elf.ET_REL
	if object {
		f.file.Addresses = "object"
	}
	sizes := map[string]int{}
	for _, one := range facts {
		sizes[one.Symbol] = one.Size
	}
	f.addresses = map[string]uint64{}
	for _, s := range symbols {
		if s.Section == elf.SHN_UNDEF || s.Name == "" {
			continue
		}
		if object && (int(s.Section) >= len(out.Sections) || out.Section(obj.Text.String()) != out.Sections[s.Section]) {
			continue // the name of a source file, or another section, whose addresses start at 0 as well: that of an assembly file
		}
		if size, ok := sizes[s.Name]; ok && uint64(size) != s.Size {
			continue
		}
		f.addresses[s.Name] = s.Value
	}
	for _, one := range facts {
		if _, ok := f.addresses[one.Symbol]; !ok {
			return errors.New(TagFlowNoAddress, "a function that the backend wrote is not in the symbol table of the program", "file", f.ask.opts.Output, "function", one.Symbol)
		}
	}
	return nil
}

// function describes one function. The calls and loops are those of the lowered program;
// what the native backend wrote says where each one is. A statement that the backend left
// out, since nothing reaches it, is left out here too.
func (f *flowWriter) function(fn *lower.Func, facts map[string]native.FuncFacts) flowFunc {
	pos := f.ask.program.Set.Position(fn.Pos)
	d := flowFunc{Name: fn.Name, Symbol: f.symbols[fn], External: !fn.HasBody, File: f.ask.files[pos.File], Line: pos.Line}
	if at, ok := f.addresses[d.Symbol]; ok {
		d.Address = address(at)
	}
	if !fn.HasBody {
		return d
	}
	stmts := statements(fn)
	one, isNative := facts[fn.Symbol]
	if !isNative {
		for _, s := range stmts {
			if call, ok := f.call(fn, s); ok {
				d.Calls = append(d.Calls, call)
			}
			if loop, ok := s.(*lower.Loop); ok {
				d.Loops = append(d.Loops, f.loop(loop))
			}
		}
		return d
	}
	base := f.addresses[d.Symbol]
	d.Size = one.Size
	// In the checked mode the backend had the program of the file, which has the same
	// statements in the same order.
	same := map[lower.Stmt]lower.Stmt{}
	for i, s := range statements(one.Func) {
		same[s] = stmts[i]
	}
	for _, c := range one.Flow.Calls {
		call := flowCall{Kind: flowByBackend, To: []string{c.Name}}
		if c.Stmt != nil {
			call, _ = f.call(fn, same[c.Stmt])
		}
		call.at, call.Address = int(c.At), address(base+uint64(c.At))
		d.Calls = append(d.Calls, call)
	}
	slices.SortStableFunc(d.Calls, func(a, b flowCall) int { return cmp.Compare(a.at, b.at) })
	for _, l := range one.Flow.Loops {
		var loop flowLoop
		if l.Stmt != nil {
			loop = f.loop(same[l.Stmt].(*lower.Loop))
		}
		loop.at, loop.Start = int(l.Start), address(base+uint64(l.Start))
		for _, at := range l.Back {
			loop.Back = append(loop.Back, address(base+uint64(at)))
		}
		d.Loops = append(d.Loops, loop)
	}
	slices.SortStableFunc(d.Loops, func(a, b flowLoop) int { return cmp.Compare(a.at, b.at) })
	return d
}

// statements returns the statements of the function that the file is about, in their
// order.
func statements(fn *lower.Func) []lower.Stmt {
	var list []lower.Stmt
	lower.EachStmt(fn.Body, func(s lower.Stmt) {
		switch s.(type) {
		case *lower.CallStmt, *lower.Panic, *lower.NilCheck, *lower.Loop:
			list = append(list, s)
		}
	})
	return list
}

// call describes the call that the statement makes, if it is one.
func (f *flowWriter) call(fn *lower.Func, s lower.Stmt) (flowCall, bool) {
	call := flowCall{Kind: flowByName, Line: f.ask.program.Set.Position(s.Pos()).Line, To: []string{}}
	switch s := s.(type) {
	case *lower.CallStmt:
		switch {
		case strings.HasPrefix(s.Through, lower.LinkFunc):
			call.Kind = flowByValue
		case s.Through != "":
			call.Kind = flowByInterface
		}
		for _, n := range f.graph.Targets(s) {
			call.To = append(call.To, f.symbols[n.Func])
		}
	case *lower.Panic, *lower.NilCheck:
		check := f.ask.program.Lowered.Check
		if check == nil || fn.Context() == nil {
			return call, false // the program stops there, without a call
		}
		call.Kind, call.To = flowByCheck, append(call.To, f.symbols[check])
	default:
		return call, false
	}
	return call, true
}

// loop describes a loop of the program.
func (f *flowWriter) loop(s *lower.Loop) flowLoop {
	loop := flowLoop{Line: f.ask.program.Set.Position(s.At).Line}
	if s.Limited {
		loop.Limit = &s.Limit
	}
	return loop
}

func address(at uint64) string { return fmt.Sprintf("%#x", at) }

const (
	// TagFlowWriteFailed is the tag of the error of Build when it cannot write the
	// file of Options.Flow.
	TagFlowWriteFailed = "FlowWriteFailed"
	// TagFlowNoAddress is the tag of the error of Build when it does not find the
	// functions of the program in what it wrote.
	TagFlowNoAddress = "FlowNoAddress"
)
