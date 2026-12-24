package types

import (
	"sort"

	"github.com/rm4n0s/varemara/internal/source"
)

// A Scope holds the objects declared in a part of the source, and points to
// the scope around it. The scopes are: the universe, a package, a file
// (its imports), a function, a block.
type Scope struct {
	parent   *Scope
	children []*Scope
	elems    map[string]Object
	pos, end source.Pos // the extent of the scope; NoPos for the universe and for a package
	comment  string     // what the scope is, for debugging
	isFunc   bool       // the scope of a function: its parameters and its body
}

// NewScope returns an empty scope inside parent, which may be nil.
func NewScope(parent *Scope, pos, end source.Pos, comment string) *Scope {
	s := &Scope{parent: parent, pos: pos, end: end, comment: comment}
	if parent != nil && parent != Universe {
		parent.children = append(parent.children, s)
	}
	return s
}

// Parent returns the scope around s, or nil for the universe.
func (s *Scope) Parent() *Scope { return s.parent }

// Len returns the number of objects declared in s.
func (s *Scope) Len() int { return len(s.elems) }

// Names returns the names declared in s, sorted.
func (s *Scope) Names() []string {
	names := make([]string, 0, len(s.elems))
	for name := range s.elems {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// NumChildren returns the number of scopes directly inside s.
func (s *Scope) NumChildren() int { return len(s.children) }

// Child returns the i'th scope directly inside s.
func (s *Scope) Child(i int) *Scope { return s.children[i] }

// Pos and End give the extent of the scope in the source.
func (s *Scope) Pos() source.Pos { return s.pos }

// End returns the position after the scope.
func (s *Scope) End() source.Pos { return s.end }

// IsFunc reports whether s is the scope of a function: its receiver, its
// parameters, its results and the names declared directly in its body. Its
// extent is that of the signature, not of the body.
func (s *Scope) IsFunc() bool { return s.isFunc }

// Lookup returns the object that name stands for in s itself, or nil.
func (s *Scope) Lookup(name string) Object { return s.elems[name] }

// typeParam returns the type parameter with the name that the function of the
// scope s has, or nil. The type parameters of a function, and those that the
// receiver of a method names, stand in a scope of their own around the one of
// the function; they are names of the block of the function all the same, as
// in Go, so that block declares none of them again.
func (s *Scope) typeParam(name string) Object {
	if !s.isFunc || s.parent == nil {
		return nil
	}
	if tn, ok := s.parent.elems[name].(*TypeName); ok && tn.tparam {
		return tn
	}
	return nil
}

// LookupParent looks for name in s and then in the scopes around it, and
// returns the scope it was found in with the object, or nil and nil. When
// pos is valid, an object of a function that is declared after pos is not
// seen: a name can be used only after its declaration there.
func (s *Scope) LookupParent(name string, pos source.Pos) (*Scope, Object) {
	for ; s != nil; s = s.parent {
		if obj := s.elems[name]; obj != nil && (!pos.IsValid() || obj.scopePos() <= pos) {
			return s, obj
		}
	}
	return nil, nil
}

// Insert declares obj in s. When s already has an object with that name,
// Insert returns it and changes nothing; otherwise it returns nil.
func (s *Scope) Insert(obj Object) Object {
	name := obj.Name()
	if alt := s.elems[name]; alt != nil {
		return alt
	}
	if s.elems == nil {
		s.elems = map[string]Object{}
	}
	s.elems[name] = obj
	if obj.Parent() == nil {
		obj.setParent(s)
	}
	return nil
}

// String describes the scope for debugging.
func (s *Scope) String() string { return s.comment + " scope" }

// A Package is a checked package.
type Package struct {
	path     string
	name     string
	std      bool // a package of the standard library (Config.Std)
	scope    *Scope
	imports  []*Package   // the packages that its files import, each once, in the order of the first import
	noStep   bool         // a file of it has //vare:nostep (SPEC §4.5)
	branches bool         // a function of it calls branch (SPEC §8.3)
	links    []CDirective // //vare:link (SPEC §14.2)
	includes []CDirective // //vare:include (SPEC §14.5)
	inits    []*Func      // its functions init, in the order of the source (SPEC §6)
	handler  *Func        // its function with //vare:panic (SPEC §22.10), or nil
}

// NewPackage returns a package with an empty scope.
func NewPackage(path, name string) *Package {
	return &Package{path: path, name: name, scope: NewScope(Universe, source.NoPos, source.NoPos, "package "+name)}
}

// Path returns the import path of the package.
func (p *Package) Path() string { return p.path }

// Name returns the name of the package.
func (p *Package) Name() string { return p.name }

// NoStep reports whether the functions of the package are no steps of a
// route (SPEC P30): a package of the standard library with //vare:nostep
// above its package clause.
func (p *Package) NoStep() bool { return p.noStep }

// PanicHandler returns the function of the package with //vare:panic (SPEC §22.10),
// which only the package main has, or nil.
func (p *Package) PanicHandler() *Func { return p.handler }

// Scope returns the scope of the package, with its package-level objects.
func (p *Package) Scope() *Scope { return p.scope }
