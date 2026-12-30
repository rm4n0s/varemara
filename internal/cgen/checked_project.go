package cgen

import (
	"github.com/rm4n0s/errors"
)

// CheckedNames lists the C spellings in lowered order for the independent
// reader. File ownership is derived separately from lowered positions.
func (p *Project) CheckedNames() []string {
	g := p.g
	var names []string
	for _, d := range g.prog.Data {
		names = append(names, g.symbols[d])
	}
	for _, v := range g.prog.Globals {
		names = append(names, g.symbols[v])
	}
	for _, f := range g.prog.Funcs {
		names = append(names, g.symbols[f])
	}
	return names
}

func (p *Project) checkedHeaders() map[string]string {
	const types = "support/types.h"
	const shared = "support/shared.h"
	head := CheckedHead()
	if p.g.module {
		head += preludeWasm
	}
	return map[string]string{
		baseHeader: guarded(baseHeader, head),
		types: guarded(types, p.g.render(func(w *generator) {
			w.printf("#include <support/base.h>\n")
			w.programTypes()
		})),
		shared: guarded(shared, p.g.render(func(w *generator) {
			w.printf("#include <support/types.h>\n%s;\n", panicPrototype)
			for _, f := range w.prog.Funcs {
				if p.external[f] {
					w.prototype(f)
				}
			}
			w.declareData()
		})),
	}
}

// CheckedSource renders the documented shapes, preserving every lowered
// operation even when no path from the program entry can reach it.
func (p *Project) CheckedSource(file string) (string, error) {
	if file == threadUnit {
		return StrictThreads(p.g.prog), nil
	}
	var writer *generator
	text := p.g.render(func(w *generator) {
		writer = w
		w.printf("#include <support/shared.h>\n")
		if file == entryUnit {
			w.projectEntry()
			return
		}
		unit := p.parts[file]
		if unit == nil {
			return
		}
		w.prog = unit
		for _, f := range unit.Funcs {
			if !p.external[f] {
				w.prototype(f)
			}
		}
		w.defineData()
		for _, f := range unit.Funcs {
			w.function(f)
		}
	})
	if writer.missing != "" {
		return "", errors.New(TagNoShape, "the checked mode of the C backend has no shape for a part of this program", "function", writer.missingIn, "construct", writer.missing)
	}
	return text, nil
}
