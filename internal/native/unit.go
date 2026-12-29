package native

import (
	"sync"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/native/amd64"
	"github.com/rm4n0s/varemara/internal/native/arm64"
	"github.com/rm4n0s/varemara/internal/native/fix"
	"github.com/rm4n0s/varemara/internal/native/riscv64"
	"github.com/rm4n0s/varemara/internal/native/walk"
	"github.com/rm4n0s/varemara/internal/obj"
)

// unitFuncs is the number of functions of a unit. A unit is small enough that
// the workers end at about the same time, and large enough that handing it
// out costs nothing beside writing its code.
const unitFuncs = 64

// A generator writes the code of functions, one after the other: that of a
// processor.
type generator interface {
	// begin starts with no code. The notes, for a debugger, may be nil.
	begin(notes *walk.Notes)
	// next goes on at the next multiple of codeAlign: what lies between two
	// functions is never run.
	next()
	Func(f *lower.Func) error
	// made returns the code so far, and what it refers to.
	made() ([]byte, []fix.Fixup)
	// facts returns how much stack the function takes that was written last, and
	// where its calls and loops are when somebody asks (Options.Facts).
	facts() (walk.Frame, walk.Flow)
}

type genAMD64 struct{ *amd64.Gen }

func (g genAMD64) begin(notes *walk.Notes) { g.Buf, g.Notes = amd64.Buf{}, notes }

func (g genAMD64) next() {
	for g.Buf.Len()%codeAlign != 0 {
		g.Buf.Int3()
	}
}

func (g genAMD64) made() ([]byte, []fix.Fixup) { return g.Buf.Code, g.Buf.Fixups }

func (g genAMD64) facts() (walk.Frame, walk.Flow) { return g.Stack, g.Flow }

type genARM64 struct{ *arm64.Gen }

func (g genARM64) begin(notes *walk.Notes) { g.Buf, g.Notes = arm64.Buf{}, notes }

func (g genARM64) next() {
	for g.Buf.Len()%codeAlign != 0 {
		g.Buf.Udf()
	}
}

func (g genARM64) made() ([]byte, []fix.Fixup) { return g.Buf.Code, g.Buf.Fixups }

func (g genARM64) facts() (walk.Frame, walk.Flow) { return g.Stack, g.Flow }

type genRISCV64 struct{ *riscv64.Gen }

func (g genRISCV64) begin(notes *walk.Notes) { g.Buf, g.Notes = riscv64.Buf{}, notes }

func (g genRISCV64) next() {
	for g.Buf.Len()%codeAlign != 0 {
		g.Buf.Unimp()
	}
}

func (g genRISCV64) made() ([]byte, []fix.Fixup) { return g.Buf.Code, g.Buf.Fixups }

func (g genRISCV64) facts() (walk.Frame, walk.Flow) { return g.Stack, g.Flow }

// generator returns a generator for the processor of the program.
func (l *linker) generator(p *lower.Program) generator {
	if l.arm64 {
		g := arm64.NewGen(l, p.Check)
		g.Darwin = l.darwin
		g.Rules, g.Track = l.rules, l.facts != nil
		if l.darwin {
			g.FeaturesStack = featuresStackDarwin
		} else if l.unit {
			g.FeaturesStack = featuresStackC
		}
		return genARM64{g}
	}
	if l.riscv64 {
		g := riscv64.NewGen(l, p.Check)
		g.Rules, g.Track = l.rules, l.facts != nil
		return genRISCV64{g}
	}
	g := amd64.NewGen(l, p.Check, l.cpu)
	g.Checked, g.Rules, g.Track = l.checked, l.rules, l.facts != nil
	if l.windows {
		g.ForWindows()
	}
	return genAMD64{g}
}

// A unit is the code of some functions that follow each other in the program.
// It is written without a look at the others, so that the units of a program
// are written at the same time (SPEC §16.4).
type unit struct {
	funcs  []*lower.Func
	starts []int // where the code of each function starts and ends in code
	ends   []int
	stacks []walk.Frame // how much stack each takes
	flows  []walk.Flow  // where the calls and loops of each are, when somebody asks
	code   []byte
	fixups []fix.Fixup
	// With debug information: what the generator noted, and how much of it
	// belongs to each function (the end of each).
	notes     *walk.Notes
	lineEnds  []int
	frameEnds []int
	varEnds   []int
}

// write generates the code of the unit.
func (u *unit) write(g generator, debug bool) error {
	if debug {
		u.notes = &walk.Notes{}
	}
	g.begin(u.notes)
	at := func() int {
		code, _ := g.made()
		return len(code)
	}
	for _, f := range u.funcs {
		g.next()
		u.starts = append(u.starts, at())
		if err := g.Func(f); err != nil {
			return err
		}
		u.ends = append(u.ends, at())
		stack, flow := g.facts()
		u.stacks, u.flows = append(u.stacks, stack), append(u.flows, flow)
		if debug {
			u.lineEnds = append(u.lineEnds, len(u.notes.Lines))
			u.frameEnds = append(u.frameEnds, len(u.notes.Frame))
			u.varEnds = append(u.varEnds, len(u.notes.Vars))
		}
	}
	u.code, u.fixups = g.made()
	return nil
}

// code writes the functions into the section of the code, with the number of
// workers given. How the functions are divided into units, and the order of
// the units, have nothing to do with the workers: the bytes are the same for
// every number of them.
func (l *linker) code(p *lower.Program, workers int) error {
	var units []*unit
	for _, f := range p.Funcs {
		if !f.HasBody {
			continue
		}
		if n := len(units); n == 0 || len(units[n-1].funcs) == unitFuncs {
			units = append(units, &unit{})
		}
		u := units[len(units)-1]
		u.funcs = append(u.funcs, f)
	}

	// A worker is a generator: a unit waits until one is free.
	workers = min(workers, len(units))
	free := make(chan generator, workers)
	for range workers {
		free <- l.generator(p)
	}
	errs := make([]error, len(units))
	var wg sync.WaitGroup
	for i, u := range units {
		work := errors.Async(func() error {
			g := <-free
			defer func() { free <- g }()
			return u.write(g, l.debug != nil)
		})
		wg.Go(func() { errs[i] = work() })
	}
	wg.Wait()

	size := len(l.img.Text) + codeAlign
	for i, u := range units {
		// The first mistake of the program, whichever worker met one first.
		if errs[i] != nil {
			return errs[i]
		}
		size += len(u.code) + codeAlign
	}
	text := append(make([]byte, 0, size), l.img.Text...)
	for _, u := range units {
		for len(text)%codeAlign != 0 {
			text = append(text, l.filler())
		}
		at := len(text)
		text = append(text, u.code...)
		for i, f := range u.funcs {
			l.define(f, at+u.starts[i], at+u.ends[i])
			if l.facts != nil {
				l.facts.Funcs = append(l.facts.Funcs, FuncFacts{Func: f, Symbol: l.symbols[l.ids[f]].name, Size: u.ends[i] - u.starts[i], Stack: u.stacks[i], Flow: u.flows[i]})
			}
			if l.debug != nil {
				l.note(u, i, f, at)
			}
		}
		for _, f := range u.fixups {
			l.fixups[obj.Text] = append(l.fixups[obj.Text], fixup{uint64(at), f})
		}
	}
	l.img.Text = text
	return nil
}

// filler is the byte between two units: on x86-64 the instruction int3, and on
// arm64 a part of udf. RISC-V has no instruction of zeros either. All of them stop
// the program.
func (l *linker) filler() byte {
	if l.arm64 || l.riscv64 {
		return 0
	}
	return 0xcc
}
