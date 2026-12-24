package build

import (
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/profile"
	"github.com/rm4n0s/varemara/internal/source"
)

// The profile of a build (SPEC §22.8): the set of rules that the program asks for,
// and what internal/profile needs of the program to check them.

// profileOf returns the name of the set of rules that the program is checked for,
// or "" for none: the one of the options, or else the one of the line "profile" in
// the vare.mod of the program. The lines of the modules that the program needs do
// not count: a module does not choose the rules of the programs that use it.
func (o *Options) profileOf(pkgs []*Package) string {
	if o.Profile != "" {
		return o.Profile
	}
	if mod := pkgs[len(pkgs)-1].Mod; mod != nil && mod.File != nil {
		return mod.File.Profile
	}
	return ""
}

// profiled returns the program for the check of the rules.
func (o *Options) profiled(pkgs []*Package, prog *lower.Program, set *source.Set, freestanding bool) profile.Program {
	p := profile.Program{Lowered: prog, Set: set, Freestanding: freestanding}
	if mod := pkgs[len(pkgs)-1].Mod; mod != nil && mod.File != nil {
		p.Unsafe = mod.File.Unsafe
	}
	if o.Whole != "" {
		p.Unsafe = append(p.Unsafe, pkgs[len(pkgs)-1].Source) // for the package unsafe itself (CheckLibrary)
	}
	for _, pkg := range pkgs {
		one := profile.Package{Path: pkg.Path, Source: pkg.Source, Std: pkg.Std || pkg.Path == lower.RuntimePath, Files: pkg.Files}
		if pkg.Result != nil {
			one.Info = pkg.Result.Info
		}
		p.Packages = append(p.Packages, one)
	}
	return p
}

// tagChecksRemoved is the failure of Build for a program with a profile and
// Options.NoBoundsCheck: rule SP-5 keeps the checks of the program.
const tagChecksRemoved = "ChecksRemoved"
