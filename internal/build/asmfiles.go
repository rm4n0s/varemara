package build

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/asm"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/native"
	"github.com/rm4n0s/varemara/internal/obj"
	"github.com/rm4n0s/varemara/internal/types"
)

// The assembly files of a package (SPEC §14.3): the files of its directory
// that end in _amd64.s. They are assembled when the package is loaded. A
// native program without C has their bytes in it; any other build gives them
// to the C compiler as object files.

// asmExt is the ending of an assembly file, and asmSuffix the one that says
// for which processor it is: the only one that the assembler knows.
const (
	asmExt    = ".s"
	asmSuffix = "_amd64" + asmExt
)

// wantedAsm reports whether the assembly file with the name given belongs to
// a build with the loader's layer to the system. One with a name that says
// nothing of the processor is wanted too: it is a mistake (assemble).
func (ld *loader) wantedAsm(name string) bool {
	if isHidden(name) {
		return false
	}
	base, ok := strings.CutSuffix(name, asmSuffix)
	if !ok {
		return filepath.Ext(name) == asmExt
	}
	return ld.ofLayer(base)
}

// assemble assembles the files of a package. A mistake in one is a
// diagnostic.
func (ld *loader) assemble(files []fileKey) ([]*asm.Object, error) {
	var objects []*asm.Object
	for _, key := range files {
		file, err := ld.read(key)
		if err != nil {
			return nil, err
		}
		ld.set.Add(file)
		if !strings.HasSuffix(key.name, asmSuffix) {
			ld.diags.Add(file.Pos(0), "the name of an assembly file says for which processor it is: %s does not end in %s", filepath.Base(key.name), asmSuffix)
			continue
		}
		objects = append(objects, asm.Assemble(file, ld.diags))
	}
	return objects, nil
}

// Assembled returns the names that the assembly files of the package define
// for other files, with .global.
func (p *Package) Assembled() map[string]bool {
	names := map[string]bool{}
	for _, o := range p.Assembly {
		for _, s := range o.Symbols {
			if s.Global && s.Section != asm.Undefined {
				names[s.Name] = true
			}
		}
	}
	return names
}

// checkAssembly reports a function that is declared with //vare:extern and
// has a label in an assembly file of its package that no other file sees.
func checkAssembly(p *Package, res *Result) {
	if len(p.Assembly) == 0 || p.Result == nil || p.Result.Pkg == nil {
		return
	}
	labels := map[string]bool{}
	for _, o := range p.Assembly {
		for _, s := range o.Symbols {
			if !s.Global && s.Section != asm.Undefined {
				labels[s.Name] = true
			}
		}
	}
	defined := p.Assembled()
	scope := p.Result.Pkg.Scope()
	for _, name := range scope.Names() {
		if fn, ok := scope.Lookup(name).(*types.Func); ok && fn.Extern() != "" && labels[fn.Extern()] && !defined[fn.Extern()] {
			res.Diags.Add(fn.Pos(), "the assembly file has the label %s without .global %s: no other file can use it", fn.Extern(), fn.Extern())
		}
	}
}

// checkCalled reports a function of the program that an assembly file names
// without its //vare:export. Through C such a name would be found, since
// every function is one of C there; natively it is not.
func checkCalled(pkgs []*Package, prog *lower.Program, res *Result) {
	needed := map[string]bool{}
	for _, p := range pkgs {
		for _, o := range p.Assembly {
			for _, s := range o.Symbols {
				if s.Section == asm.Undefined {
					needed[s.Name] = true
				}
			}
		}
	}
	for _, f := range prog.Funcs {
		if f.Extern == "" && f.Export == "" && needed[f.Symbol] {
			res.Diags.Add(f.Pos, "an assembly file uses the name %s, which is no name for other files: give the function //vare:export and its own name there (SPEC §13.2)", f.Symbol)
		}
	}
}

// writeAssembly writes the assembly files of the packages, and the objects
// that the runtime adds, as object files into the directory work, and returns
// them. They are for macOS when mac is set, and otherwise ELF files. It fails with
// obj.TagObjectWriteFailed, and with obj.TagNotInMachO.
func writeAssembly(work string, mac bool, pkgs []*Package, extra ...*asm.Object) ([]string, error) {
	writeObject := obj.WriteObject
	if mac {
		writeObject = obj.WriteMachO
	}
	var names []string
	var all []*asm.Object
	for _, p := range pkgs {
		all = append(all, p.Assembly...)
	}
	all = append(all, extra...)
	for _, o := range all {
		name := filepath.Join(work, "asm"+strconv.Itoa(len(names))+".o")
		file, err := os.Create(name)
		if err != nil {
			return nil, errors.NewErr(obj.TagObjectWriteFailed, err).SetMetadata("file", name)
		}
		if err := writeObject(file, native.AsmUnit(o)); err != nil {
			_ = file.Close()
			return nil, err
		}
		if err := file.Close(); err != nil {
			return nil, errors.NewErr(obj.TagObjectWriteFailed, err).SetMetadata("file", name)
		}
		names = append(names, name)
	}
	return names, nil
}
