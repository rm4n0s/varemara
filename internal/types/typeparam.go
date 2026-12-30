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

// An instCtx is the instance that the checker is inside of: a copy of a
// generic function, of a generic type, or of a method of one. A
// diagnostic there ends with its name and where it was first used.
type instCtx struct {
	name     func(qf Qualifier) string // "Max[int]", "Stack[int]", "Stack[int].Push"
	usedAt   source.Pos                // the first use
	depth    int                       // how many instances deep that use stands
	outer    *instCtx                  // the instance that this one was first used in, or nil
	reported map[instDiag]bool         // the diagnostics shown so far, for all instances of one generic declaration
}

// An Instance is a generic function with its type arguments, or a method
// of a generic type with the type arguments of the type: the copy of the
// declaration that was checked with them, and what the checker found out
// about it.
type Instance struct {
	Origin   *Func         // the generic function; nil for a method
	Recv     *Named        // for a method: the instance of the generic type that it is a method of
	TypeArgs []Type        // one for each type parameter, of the function or of the type
	Decl     *ast.FuncDecl // the copy of the declaration
	Info     *Info         // the types of the copy: of the package of the declaration when the instance was made there

	constraints []Type   // the constraint of each type parameter, with the type arguments in place
	ctx         *instCtx // for diagnostics inside the copy
	file        *Scope   // for a method: the scope of the file with its declaration
	decl        *declInfo
	queued      bool // for a method: its body is checked, or waits to be
}

// Checked reports whether the body of the copy was checked, or waits to be. That of
// a method of a generic type is, once something names the method.
func (inst *Instance) Checked() bool { return inst.Recv == nil || inst.queued }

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

// instanceName writes an instance as a program writes it: "Max[int]",
// and "Stack[int].Push" for a method.
func instanceName(inst *Func, qf Qualifier) string {
	if inst.inst.Recv != nil {
		return TypeString(inst.inst.Recv, qf) + "." + inst.name
	}
	return inst.name + typeArgsString(inst.inst.TypeArgs, qf)
}

// typeArgsString writes type arguments in their brackets: "[int, string]".
func typeArgsString(targs []Type, qf Qualifier) string {
	var b strings.Builder
	b.WriteByte('[')
	for i, t := range targs {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString(TypeString(t, qf))
	}
	b.WriteByte(']')
	return b.String()
}

// paramsAgain reports the receiver, the parameters and the results of the
// declaration fdecl that have the name of one of its type parameters, tparams:
// those are names of the block of the function, as the parameters are, and a
// block has a name once ("func f[a any](a a)", as in Go).
func (check *Checker) paramsAgain(fdecl *ast.FuncDecl, tparams []*ast.Ident) {
	for _, list := range []*ast.FieldList{fdecl.Recv, fdecl.Type.Params, fdecl.Type.Results} {
		if list == nil {
			continue
		}
		for _, field := range list.List {
			for _, name := range field.Names {
				if name.Name == "_" {
					continue
				}
				for _, first := range tparams {
					if first.Name == name.Name {
						check.errorf(name.Pos(), "%s redeclared in this block (the other declaration is at %s)", name.Name, check.posString(first.Pos()))
						break
					}
				}
			}
		}
	}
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
	check.paramsAgain(fdecl, g.names)
	obj.generic = g
	obj.typ = &Generic{fn: obj}
	// The tags belong to the generic function: every instance has them.
	obj.tags = check.newTags(fdecl.Type.Cant, obj.pkg, stepName(fdecl), nil)
	obj.grows = check.newOutcomes(fdecl.Type.Grows, obj.pkg, stepName(fdecl), nil, obj.tags)
	if dir := directive(d.directives, "extern"); dir != nil {
		check.errorf(fdecl.Name.Pos(), "//vare:extern is for a function without type parameters: a function of C has one type")
	} else if directive(d.directives, "import") != nil {
		check.errorf(fdecl.Name.Pos(), "//vare:import is for a function without type parameters: a function of a module has one type")
	} else if fdecl.Body == nil {
		check.errorf(fdecl.Name.Pos(), "missing function body")
	}
	if directive(d.directives, "variadic") != nil {
		check.errorf(fdecl.Name.Pos(), "//vare:variadic is for a function without type parameters: a function of C has one type")
	}
	if directive(d.directives, "caller") != nil {
		check.errorf(fdecl.Name.Pos(), "//vare:caller is for a function without type parameters")
	}
	for _, name := range []string{"startup", "panic", "noreturn", "stack"} {
		if directive(d.directives, name) != nil {
			check.errorf(fdecl.Name.Pos(), "//vare:%s is for a function without type parameters", name)
		}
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
