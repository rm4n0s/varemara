package cgen

import (
	"cmp"
	"io"
	"slices"
	"strings"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/source"
)

const (
	threadUnit   = "support/threads.c"
	entryUnit    = "support/entry.c"
	metadataUnit = "support/metadata.c"
	helpersUnit  = "support/helpers.c"
)

// Project is the definition and reference inventory for separate C compilation.
// All lookups use lowered identities. C spelling alone cannot distinguish
// aliases, generic instances or two declarations of the same external name.
type Project struct {
	restricted  map[string]bool
	parts       map[string]*lower.Program
	neon        map[string]bool
	checks      map[string]bool
	positions   map[*lower.Global]source.Pos
	occurrences map[*lower.Local]int
	Units       []Unit
	g           *generator
	owners      map[any]string
	uses        map[string]map[any]bool
	external    map[any]bool
	bodyTypes   map[string]map[lower.Type]bool
	consumers   map[any][]string
	read        map[*lower.Global]bool
}

// Owner returns the defining translation unit for a lowered function, global
// or block of constant data. An external declaration has no project definition.
func (p *Project) Owner(symbol any) string { return p.owners[symbol] }

// Plan assigns the lowered program to source units, leaving the initialization
// sequence in runtime.runMain intact. positions comes from lower.Options.GlobalPositions.
func Plan(prog *lower.Program, units []Unit, positions map[*lower.Global]source.Pos, opts Options) (*Project, error) {
	p := &Project{
		restricted:  map[string]bool{},
		parts:       map[string]*lower.Program{},
		neon:        map[string]bool{},
		checks:      map[string]bool{},
		positions:   positions,
		occurrences: map[*lower.Local]int{},
		Units:       slices.Clone(units),
		g:           newGenerator(io.Discard, prog, opts),
		owners:      make(map[any]string),
		uses:        make(map[string]map[any]bool),
		external:    make(map[any]bool),
		bodyTypes:   make(map[string]map[lower.Type]bool),
		consumers:   make(map[any][]string),
		read:        make(map[*lower.Global]bool),
	}
	byFile := map[int]string{}
	names := map[string]string{}
	for _, unit := range units {
		if unit.File != nil {
			byFile[unit.File.Base()] = unit.Path
			names[unit.File.Name] = unit.Source
		}
	}
	if opts.Set != nil {
		if !opts.Checked {
			p.g.set = opts.Set.Renamed(func(name string) string { return names[name] })
		}
		// Different units can refer to the same original file (for
		// example through a package initializer). Build lazy line
		// indexes here, before rendering the units concurrently.
		for _, f := range p.g.set.Files() {
			f.Line(f.Pos(0))
		}
	}
	home := func(pos source.Pos, fallback string) string {
		if !pos.IsValid() {
			return fallback
		}
		if opts.Set != nil {
			if f := opts.Set.File(pos); f != nil {
				return byFile[f.Base()]
			}
		}
		return ""
	}
	// Program order, rather than iteration over a map, determines which
	// invalid reference is diagnosed first.
	type definition struct {
		symbol     any
		name, file string
		foreign    bool
	}
	var defs []definition
	for _, d := range prog.Data {
		defs = append(defs, definition{d, d.Symbol, metadataUnit, false})
	}
	for _, v := range prog.Globals {
		defs = append(defs, definition{v, v.Symbol, home(positions[v], metadataUnit), v.Extern != ""})
		if isNamed(v) {
			p.external[v] = true
		}
	}
	for _, f := range prog.Funcs {
		defs = append(defs, definition{f, f.Symbol, home(f.Pos, helpersUnit), !f.HasBody})
		if f.Export != "" {
			p.external[f] = true
		}
	}
	symbols := map[string]bool{}
	for _, d := range defs {
		if symbols[d.name] {
			return nil, errors.New(tagRepeatedDefinition, "duplicate lowered symbol", "symbol", d.name)
		}
		symbols[d.name] = true
		if d.foreign {
			p.external[d.symbol] = true
			continue
		}
		if d.file == "" {
			return nil, errors.New(tagMissingDefinitionFile, "no C unit owns the declaration", "symbol", d.name)
		}
		p.owners[d.symbol] = d.file
	}

	// Reuse the C writer's expression walk, including references in static
	// data, address-taken functions and checks introduced by lowering.
	g := p.g
	g.project = p
	g.collect()
	if g.strict && !g.checked {
		// Compute this across the full call graph before projecting bodies.
		g.never = neverReturn(prog.Funcs, g.body)
	}
	if g.readable() {
		p.placeLiterals()
	}
	g.namesOf(opts.Names)
	for _, d := range defs {
		if !g.written(d.symbol) {
			continue
		}
		d.file = p.owners[d.symbol]
		if !d.foreign {
			unit := p.parts[d.file]
			if unit == nil {
				unit = new(lower.Program)
				*unit = *prog
				unit.Data, unit.Globals, unit.Funcs = nil, nil, nil
				p.parts[d.file] = unit
			}
			switch sym := d.symbol.(type) {
			case *lower.Data:
				unit.Data = append(unit.Data, sym)
			case *lower.Global:
				unit.Globals = append(unit.Globals, sym)
			case *lower.Func:
				unit.Funcs = append(unit.Funcs, sym)
			}
		}
		for _, ref := range g.names[d.symbol] {
			switch r := ref.(type) {
			case readGlobal:
				p.read[r.v] = true
				continue
			case panics:
				p.checks[d.file] = true
				continue
			}
			if _, ok := g.symbols[ref]; !ok {
				return nil, errors.New(tagMissingReference, "C unit refers to an absent symbol", "from", d.name)
			}
			p.use(d.file, ref)
		}
	}
	// A generated helper can be shared by ordinary and restricted
	// callers. Compile the shared object with the stricter policy.
	for _, u := range units {
		if strings.HasPrefix(u.Source, "std/crypto/") {
			p.restrict(u.Path)
		}
	}
	for _, f := range prog.Inits {
		if p.owners[f] == "" {
			return nil, errors.New(tagMissingInitializer, "initializer has no definition", "symbol", f.Symbol)
		}
	}
	for _, f := range []*lower.Func{prog.Start, prog.Thread, prog.AsanReport} {
		if f == nil || !g.written(f) {
			continue
		}
		if p.owners[f] == "" {
			return nil, errors.New(tagMissingEntry, "runtime entry has no definition", "symbol", f.Symbol)
		}
		p.use(entryUnit, f)
	}
	for _, f := range prog.Funcs {
		if g.written(f) && (f.Extern == lower.ReflectCallExtern || g.strict && (asanBodies[f.Extern] != "" || f.Extern == lower.InstallExtern)) {
			p.use(entryUnit, f)
		}
	}
	if prog.Check != nil && (g.checked || len(p.checks) > 0) {
		p.use(entryUnit, prog.Check)
	}
	support := map[string]string{threadUnit: "pthread adapter", entryUnit: "entry points and runtime adapters", metadataUnit: "shared constants and runtime tables", helpersUnit: "generated functions"}
	used := map[string]bool{threadUnit: prog.Thread != nil, entryUnit: opts.Module || opts.Checked || opts.Main || len(p.uses[entryUnit]) > 0}
	for _, file := range p.owners {
		used[file] = true
	}
	for file, purpose := range support {
		if used[file] {
			p.Units = append(p.Units, Unit{Path: file, Support: purpose})
		}
	}
	for _, unit := range p.parts {
		// Instances can be discovered after their callers.
		slices.SortStableFunc(unit.Funcs, func(a, b *lower.Func) int { return cmp.Compare(a.Pos, b.Pos) })
		slices.SortStableFunc(unit.Globals, func(a, b *lower.Global) int { return cmp.Compare(positions[a], positions[b]) })
	}
	slices.SortFunc(p.Units, func(a, b Unit) int { return strings.Compare(a.Path, b.Path) })
	return p, nil
}

// Restricted reports whether a release unit requires the optimization
// limits of the standard cryptographic library, including shared helpers.
func (p *Project) Restricted(file string) bool { return p.restricted[file] }

func (p *Project) restrict(file string) {
	if p.restricted[file] {
		return
	}
	p.restricted[file] = true
	for ref := range p.uses[file] {
		if _, ok := ref.(*lower.Func); ok && p.owners[ref] == helpersUnit {
			p.restrict(helpersUnit)
		}
	}
}

// Empty reports whether a generated source has no definitions or entry
// points. Keep its file in the project but no object is needed for linking.
func (p *Project) Empty(file string) bool {
	return p.parts[file] == nil && file != entryUnit && file != threadUnit
}

func (p *Project) use(file string, symbol any) {
	if p.g.strict {
		switch v := symbol.(type) {
		case *lower.Func:
			if v.Extern != "" {
				if f := p.g.externs[v.Extern]; f != nil && f.Export != "" {
					symbol = f
				}
			}
		case *lower.Global:
			if v.Extern != "" {
				symbol = p.g.externVars[v.Extern]
			}
		}
	}
	if p.uses[file] == nil {
		p.uses[file] = map[any]bool{}
	}
	if !p.uses[file][symbol] {
		p.consumers[symbol] = append(p.consumers[symbol], file)
	}
	p.uses[file][symbol] = true
	if p.owners[symbol] != file {
		p.external[symbol] = true
	}
}

const (
	tagRepeatedDefinition    = "RepeatedDefinition"
	tagMissingDefinitionFile = "MissingDefinitionFile"
	tagMissingReference      = "MissingReference"
	tagMissingInitializer    = "MissingInitializer"
	tagMissingEntry          = "MissingEntry"
)
