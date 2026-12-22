package native

import (
	"sync"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/native/amd64"
	"github.com/rm4n0s/varemara/internal/obj"
)

// unitFuncs is the number of functions of a unit. A unit is small enough that
// the workers end at about the same time, and large enough that handing it
// out costs nothing beside writing its code.
const unitFuncs = 64

// A unit is the code of some functions that follow each other in the program.
// It is written without a look at the others, so that the units of a program
// are written at the same time (SPEC §16.4).
type unit struct {
	funcs  []*lower.Func
	starts []int // where the code of each function starts and ends in buf
	ends   []int
	stacks []amd64.Frame // how much stack each takes
	flows  []amd64.Flow  // where the calls and loops of each are, when somebody asks
	buf    amd64.Buf
	// With debug information: what the generator noted, and how much of it
	// belongs to each function (the end of each).
	notes     *amd64.Notes
	lineEnds  []int
	frameEnds []int
	varEnds   []int
}

// write generates the code of the unit.
func (u *unit) write(g *amd64.Gen, debug bool) error {
	g.Buf = amd64.Buf{}
	g.Notes = nil
	if debug {
		g.Notes = &amd64.Notes{}
		u.notes = g.Notes
	}
	for _, f := range u.funcs {
		// What lies between two functions is never run.
		for g.Buf.Len()%codeAlign != 0 {
			g.Buf.Int3()
		}
		u.starts = append(u.starts, g.Buf.Len())
		if err := g.Func(f); err != nil {
			return err
		}
		u.ends = append(u.ends, g.Buf.Len())
		u.stacks = append(u.stacks, g.Stack)
		if g.Track {
			u.flows = append(u.flows, g.Flow)
		}
		if debug {
			u.lineEnds = append(u.lineEnds, len(g.Notes.Lines))
			u.frameEnds = append(u.frameEnds, len(g.Notes.Frame))
			u.varEnds = append(u.varEnds, len(g.Notes.Vars))
		}
	}
	u.buf = g.Buf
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
	free := make(chan *amd64.Gen, workers)
	for range workers {
		g := amd64.NewGen(l, p.Check, l.cpu)
		g.Checked, g.Rules, g.Track = l.checked, l.rules, l.facts != nil
		free <- g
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
		size += len(u.buf.Code) + codeAlign
	}
	text := append(make([]byte, 0, size), l.img.Text...)
	for _, u := range units {
		for len(text)%codeAlign != 0 {
			text = append(text, int3)
		}
		at := len(text)
		text = append(text, u.buf.Code...)
		for i, f := range u.funcs {
			l.define(f, at+u.starts[i], at+u.ends[i])
			if l.facts != nil {
				l.facts.Funcs = append(l.facts.Funcs, FuncFacts{Func: f, Symbol: l.symbols[l.ids[f]].name, Size: u.ends[i] - u.starts[i], Stack: u.stacks[i], Flow: u.flows[i]})
			}
			if l.debug != nil {
				l.note(u, i, f, at)
			}
		}
		for _, f := range u.buf.Fixups {
			l.fixups[obj.Text] = append(l.fixups[obj.Text], fixup{uint64(at), f})
		}
	}
	l.img.Text = text
	return nil
}

// int3 is the instruction that stops the program: it fills the bytes between
// two functions.
const int3 = 0xcc
