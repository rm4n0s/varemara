package types

import (
	"strings"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/source"
)

// Generic functions (SPEC §5.3, P28, P31). A function with type
// parameters is parsed and kept. It is checked once for every set of type
// arguments that the program uses it with: the checker makes a copy of
// the declaration, binds each type parameter to its argument, and checks
// the copy as it checks any function. Such a copy is an instance.

// A Generic is the type of a function with type parameters that has not
// been given its type arguments: "Max" before "Max[int]". No value has
// this type; the name can only be given type arguments.
type Generic struct {
	fn *Func
}

// Underlying returns the type itself.
func (g *Generic) Underlying() Type { return g }

// String writes the type as a message shows it.
func (g *Generic) String() string { return TypeString(g, nil) }

// Func returns the function that the type is the type of.
func (g *Generic) Func() *Func { return g.fn }

// generic is what a function with type parameters keeps for its
// instances.
type generic struct {
	decl      *ast.FuncDecl // the declaration, as parsed
	info      *declInfo     // the declaration among those of its package
	file      *Scope        // the scope of the file with the declaration
	names     []*ast.Ident  // the type parameters, in order
	instances []*Func       // the instances so far, in the order of their first use
	reported  map[instDiag]bool
}

// An instDiag is a diagnostic inside an instance: the same one is shown
// once, whichever instance has it first.
type instDiag struct {
	pos source.Pos
	msg string
}

// An Instance is a generic function with its type arguments: the copy of
// the declaration that was checked with them, and what the checker found
// out about it.
type Instance struct {
	Origin   *Func         // the generic function
	TypeArgs []Type        // one for each type parameter
	Decl     *ast.FuncDecl // the copy of the declaration
	Info     *Info         // the types of the copy: of the package of Origin when the instance was made there

	constraints []Type     // the constraint of each type parameter, with the type arguments in place
	depth       int        // how many instances deep the use that made this one stands
	usedAt      source.Pos // the first use
}

// IsGeneric reports whether the function has type parameters and is no
// instance: it can only be given type arguments.
func (f *Func) IsGeneric() bool { return f.generic != nil }

// TypeParams returns the names of the type parameters of a generic
// function, in order.
func (f *Func) TypeParams() []string {
	if f.generic == nil {
		return nil
	}
	names := make([]string, len(f.generic.names))
	for i, id := range f.generic.names {
		names[i] = id.Name
	}
	return names
}

// Instance returns what makes the function an instance of a generic one,
// or nil for a function that is none.
func (f *Func) Instance() *Instance { return f.inst }

// Instances returns the instances of a generic function that the checker
// has made, in the order of their first use.
func (f *Func) Instances() []*Func {
	if f.generic == nil {
		return nil
	}
	return f.generic.instances
}

// instanceName writes an instance as a program writes it: "Max[int]".
func instanceName(inst *Func, qf Qualifier) string {
	var b strings.Builder
	b.WriteString(inst.name)
	b.WriteByte('[')
	for i, t := range inst.inst.TypeArgs {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString(TypeString(t, qf))
	}
	b.WriteByte(']')
	return b.String()
}

// genericDecl resolves the declaration of a function with type
// parameters: the names are kept, and nothing else of it is checked until
// it is used with type arguments (P31).
func (check *Checker) genericDecl(obj *Func, d *declInfo) {
	fdecl := d.fdecl
	g := &generic{decl: fdecl, info: d, file: d.file, reported: map[instDiag]bool{}}
	seen := map[string]bool{}
	for _, field := range fdecl.TypeParams.List {
		for _, name := range field.Names {
			switch {
			case name.Name == "_":
				check.errorf(name.Pos(), "a type parameter needs a name: _ cannot be given a type argument")
			case seen[name.Name]:
				check.errorf(name.Pos(), "%s redeclared in the type parameters of %s", name.Name, obj.name)
			}
			seen[name.Name] = true
			g.names = append(g.names, name)
		}
		if len(field.Names) == 0 {
			// "[int]": a constraint without a name.
			check.errorf(field.Pos(), "a type parameter needs a name before its constraint")
		}
	}
	obj.generic = g
	obj.typ = &Generic{fn: obj}
	if dir := directive(d.directives, "extern"); dir != nil {
		check.errorf(fdecl.Name.Pos(), "//vare:extern is for a function without type parameters: a function of C has one type")
	} else if fdecl.Body == nil {
		check.errorf(fdecl.Name.Pos(), "missing function body")
	}

	// The body is not checked here, so a package that it names would
	// count as imported and not used when nothing in this package uses
	// the function.
	ast.Inspect(fdecl, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && d.file != nil {
			if pn, isPkg := d.file.Lookup(id.Name).(*PkgName); isPkg {
				pn.used = true
			}
		}
		return true
	})
}
