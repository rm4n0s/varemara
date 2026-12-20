package routes

import (
	"go/constant"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/token"
	"github.com/rm4n0s/varemara/internal/types"
)

// A Package is one package of the program, checked.
type Package struct {
	Path  string
	Files []*ast.File
	Info  *types.Info

	// NoStep says that the functions of the package are no steps of a
	// route (SPEC P30): a package of the standard library with
	// //vare:nostep.
	NoStep bool
}

// RuntimePath is the import path of the package whose functions are no
// steps (SPEC §8.1).
const RuntimePath = "runtime"

// A Node is one function of the program: a declared function or method,
// a function literal, or what gives the variables of a package their
// values. A generic function is one node, whatever its type arguments.
type Node struct {
	Name   string     // as a route names it (SPEC §8.1): "f", "T.m", "Outer.func1"
	Pkg    string     // the import path of its package
	Pos    source.Pos // of its name, or of the keyword func of a literal
	Tags   []string   // the tags of its cant list
	Grows  []string   // the outcomes of its grows list (SPEC §10.1)
	NoStep string     // why a route never shows it, or "" for a step

	// Through says that the function is one of a package with
	// //vare:nostep (SPEC P30): a route goes through it without showing
	// it. What it calls stands directly below its callers, the tags
	// that it fails with end the routes of its callers, and a place
	// that it makes with here() is a place of its callers.
	Through bool

	calls    map[*Node]bool // the nodes that may stand directly below it in a route, beside those of sets
	sets     []*funcSet     // the types of the function values that it calls: every function of them may stand directly below it
	order    []*Node        // those of them that its body names, each once, in the order of the source (tree.go)
	names    []string       // the constant names that it gives its step with branch, in the order of the source
	callback bool           // a method that the runtime may call under any function: of an allocator
	anyName  bool           // it calls branch with a name that is not a constant: it may give any name
	here     bool           // it calls here(): what a resume block calls may stand below it (SPEC §8.4)
	lent     []string       // the tags of the functions that it calls and that are no steps (Through)
	lentOut  []string       // and their outcomes: a leaf that grows there has the route of this function
	passes   []*pass        // what it can pass an error on from, in the order of the source (tree.go)
	fails    []tagSite      // where its body fails with a tag of its cant list, in the order of the source (tree.go)
	growAt   []tagSite      // where its body grows an outcome of its grows list, in the order of the source (tree.go)

	at     map[*Node][]edgeSite    // the places in its body of each edge of calls, by the node below (route.go)
	setAt  map[*funcSet][]edgeSite // the places of its calls of function values, by their set
	lentBy map[string][]*Node      // for each outcome of lentOut, the functions with no step that declare it

	unresolved []unresolvedCall // the calls of its body through an interface or a function value that nothing stands behind (route.go)
	opens      []openCall       // the calls of its body that do not name their function (open.go)
	sure       map[*Node]bool   // the functions that its body names, or that a function with no step that it calls names (open.go)
	noCant     bool             // a declared function without cant: behind a method that can fail it adds nothing (tree.go)
}

// A pass is one thing that a function passes an error on from: a
// function that it calls under try, or whose error reaches a fail or a
// return. Behind a method of an interface and behind a function value
// stand the functions that the call may run.
type pass struct {
	to    *Node            // a function or a method that is called by its name
	iface *types.Interface // or a method of an interface
	name  string           // "Reader.Read" for it; the type for a function value
	sig   *types.Signature // or a function value

	// The call stands in a resume block: the error is passed on, and
	// its route is that of the place, not of the function (SPEC §8.4).
	resumed bool

	// sites are the calls of the body that pass the error on, in the
	// order of the source: each the position of the call (route.go).
	sites []source.Pos
}

// below notes that b may stand directly below n in a route, because the
// body of n names it at pos: a call, a function literal, a function as a
// value.
func (n *Node) below(b *Node, pos source.Pos, kind EdgeKind) {
	if !n.calls[b] {
		n.calls[b] = true
		n.order = append(n.order, b)
	}
	n.addSure(b)
	n.addAt(b, edgeSite{pos, kind})
}

// Calls reports whether b may stand directly below n in a route: n calls
// b, may call it through an interface or a function value, or uses it as
// a value.
func (n *Node) Calls(b *Node) bool {
	if n.calls[b] || b.callback {
		return true
	}
	for _, s := range n.sets {
		if s.has[b] {
			return true
		}
	}
	return false
}

// A Graph is the call graph of a program (SPEC §8.6).
type Graph struct {
	nodes  map[string]*Node   // by package and name
	noStep map[string]bool    // the packages with //vare:nostep, by import path
	byName map[string][]*Node // by name: a route has no packages
	list   []*Node            // in the order made

	funcs     map[*types.Func]*Node             // the declared functions and methods that are not generic
	decls     map[*ast.FuncDecl]*Node           // every declaration
	types     []types.Type                      // the types that can stand behind an interface: declared ones, instances, and the structs without a name that embed
	values    map[string][]*funcSet             // the functions that are used as values, by the shape of the type of each use
	iface     []ifaceCall                       // the calls of methods of interfaces, and their uses as values
	impl      map[ifaceMethod][]*Node           // what implementers returned, while types has implTypes types
	implOf    map[*types.Interface][]types.Type // the types that implement an interface, in the order of types, for as long as impl stands
	implTypes int
	namedIn   map[namedKey][]*Node     // the functions that each declaration names as values, by their type (open.go)
	infos     map[*types.Info]bool     // every Info that has a part of the program
	seen      map[*types.Func]bool     // the instances whose bodies were looked at
	alloc     *types.Interface         // the allocator of the runtime, or nil
	byType    map[*types.Named][]*Node // the methods of each type

	branches map[string][]*Node // the names that branch gives, each with the functions that give it
	anyNames []*Node            // the functions that call branch with a name that is not a constant

	// growthOnce works out reach and index for the searches of outcomes
	// once (tree.go: growth).
	growthOnce sync.Once
	reach      map[*Node]bool
	index      map[*Node]int

	// resumed is no function: it stands for every resume block of the
	// program. What is called in such a block is called under the route
	// of a place, and so below whoever called here() (SPEC §8.4, P9):
	// its calls become calls of those functions, and are none of the
	// function that the block stands in.
	resumed *Node
}

type ifaceCall struct {
	from   *Node
	iface  *types.Interface
	method string
	value  *funcSet // the method is used as a value of this type; or nil
	pos    source.Pos
	called string // "Reader.Read" for a call; empty for a use as a value
}

type ifaceMethod struct {
	iface  *types.Interface
	method string
}

// AddBranch notes that the function from calls branch (SPEC §8.3) with
// the constant name given, which is then the name of a step of it; an
// empty name stands for a name that is not a constant: the function may
// give any name.
func (g *Graph) AddBranch(from *Node, name string) {
	if name == "" {
		if !from.anyName {
			from.anyName = true
			g.anyNames = append(g.anyNames, from)
		}
		return
	}
	if g.branches == nil {
		g.branches = map[string][]*Node{}
	}
	g.branches[name] = append(g.branches[name], from)
	if !hasString(from.names, name) {
		from.names = append(from.names, name)
	}
}

// Nodes returns the functions with the name given, of every package.
func (g *Graph) Nodes(name string) []*Node { return g.byName[name] }

// Functions returns every function of the program, in the order they
// were made: that of the packages, and of the source of each. The slice
// belongs to the graph.
func (g *Graph) Functions() []*Node { return g.list }

// Infos returns every Info that holds a part of the program: those of
// the packages, and those of the instances of generic code that were
// made for another package.
func (g *Graph) Infos() []*types.Info {
	out := make([]*types.Info, 0, len(g.infos))
	for info := range g.infos {
		out = append(out, info)
	}
	return out
}

// node returns the node with the name given of the package, which it
// makes when it is new.
func (g *Graph) node(pkg, name string, pos source.Pos) *Node {
	key := pkg + "\x00" + name
	if n := g.nodes[key]; n != nil {
		return n
	}
	n := &Node{Name: name, Pkg: pkg, Pos: pos, calls: map[*Node]bool{}}
	if pkg == RuntimePath {
		n.NoStep = "a function of the runtime is no step"
	}
	if g.noStep[pkg] {
		n.NoStep = "a function of the package " + pkg + " is no step (SPEC §12.3)"
		n.Through = true
	}
	g.nodes[key] = n
	g.byName[name] = append(g.byName[name], n)
	g.list = append(g.list, n)
	return n
}

// stepName returns the name that a route has for the function that decl
// declares: "f", or "T.m" for a method, without the * of a pointer
// receiver and without type arguments.
func stepName(decl *ast.FuncDecl) string {
	if decl.Recv == nil || len(decl.Recv.List) == 0 {
		return decl.Name.Name
	}
	t := decl.Recv.List[0].Type
	for {
		switch x := t.(type) {
		case *ast.ParenExpr:
			t = x.X
			continue
		case *ast.StarExpr:
			t = x.X
			continue
		case *ast.IndexExpr:
			t = x.X
			continue
		case *ast.Ident:
			return x.Name + "." + decl.Name.Name
		}
		return decl.Name.Name
	}
}

// isGeneric reports whether decl declares a generic function, or a
// method of a generic type: its body is checked for each instance.
func isGeneric(decl *ast.FuncDecl) bool {
	if decl.TypeParams != nil && len(decl.TypeParams.List) > 0 {
		return true
	}
	if decl.Recv == nil || len(decl.Recv.List) == 0 {
		return false
	}
	t := decl.Recv.List[0].Type
	for {
		switch x := t.(type) {
		case *ast.ParenExpr:
			t = x.X
			continue
		case *ast.StarExpr:
			t = x.X
			continue
		case *ast.IndexExpr:
			return true
		}
		return false
	}
}

// Build makes the call graph of the program that the packages are.
func Build(pkgs []Package) *Graph {
	g := &Graph{
		nodes:  map[string]*Node{},
		noStep: map[string]bool{},
		byName: map[string][]*Node{},
		funcs:  map[*types.Func]*Node{},
		decls:  map[*ast.FuncDecl]*Node{},
		infos:  map[*types.Info]bool{},
		seen:   map[*types.Func]bool{},
		byType: map[*types.Named][]*Node{},
		values: map[string][]*funcSet{},

		resumed: &Node{Name: "resume", NoStep: "a resume block is no function", calls: map[*Node]bool{}},
	}

	for _, p := range pkgs {
		if p.NoStep {
			g.noStep[p.Path] = true
		}
	}

	// The nodes of every declaration first: a call may name a function
	// of a package that comes later.
	for _, p := range pkgs {
		g.infos[p.Info] = true
		for _, file := range p.Files {
			for _, d := range file.Decls {
				decl, ok := d.(*ast.FuncDecl)
				if !ok {
					continue
				}
				n := g.node(p.Path, stepName(decl), decl.Name.Pos())
				g.decls[decl] = n
				n.noCant = decl.Type != nil && decl.Type.Cant == nil
				if decl.Type != nil && decl.Type.Cant != nil {
					for _, t := range decl.Type.Cant.Tags {
						n.Tags = append(n.Tags, t.Name)
					}
				}
				if decl.Type != nil && decl.Type.Grows != nil {
					for _, t := range decl.Type.Grows.Tags {
						// Several functions init are one node: a name once.
						if !slices.Contains(n.Grows, t.Name) {
							n.Grows = append(n.Grows, t.Name)
						}
					}
				}
				if decl.Body == nil && n.NoStep == "" {
					n.NoStep = "a function of C or of assembly is no step"
				}
				if fn, ok := p.Info.Defs[decl.Name].(*types.Func); ok && !isGeneric(decl) {
					g.funcs[fn] = n
				}
			}
		}
		// The allocator of the runtime: its methods are called under
		// any function that allocates.
		if p.Path == RuntimePath {
			for id, obj := range p.Info.Defs {
				if tn, ok := obj.(*types.TypeName); ok && id.Name == "Allocator" {
					g.alloc, _ = tn.Type().Underlying().(*types.Interface)
				}
			}
		}
	}

	// The bodies.
	for _, p := range pkgs {
		init := g.node(p.Path, "init", source.NoPos)
		lits := 0
		// The functions init are the step of the values of the variables,
		// and their function literals are numbered behind those (§21).
		var inits []*ast.FuncDecl
		for _, file := range p.Files {
			for _, d := range file.Decls {
				switch decl := d.(type) {
				case *ast.FuncDecl:
					n := g.decls[decl]
					switch {
					case decl.Body == nil:
					case decl.Recv == nil && decl.Name.Name == "init":
						inits = append(inits, decl)
					case !isGeneric(decl):
						count := 0
						g.walk(decl.Body, decl.Type, p.Info, n, n, &count)
					default:
						if fn, ok := p.Info.Defs[decl.Name].(*types.Func); ok {
							for _, inst := range fn.Instances() {
								g.instance(inst)
							}
						}
					}
				case *ast.GenDecl:
					if decl.Tok == token.Var {
						g.walk(decl, nil, p.Info, init, init, &lits)
					}
				}
			}
		}
		for _, decl := range inits {
			g.walk(decl.Body, decl.Type, p.Info, init, init, &lits)
		}
		// The types of the package, and the instances of its generic
		// types with their methods, in the order of the source.
		var names []*types.TypeName
		for _, obj := range p.Info.Defs {
			if tn, ok := obj.(*types.TypeName); ok && !tn.IsAlias() {
				names = append(names, tn)
			}
		}
		sort.Slice(names, func(i, j int) bool { return names[i].Pos() < names[j].Pos() })
		for _, tn := range names {
			if tn.IsGeneric() {
				for _, named := range tn.Instances() {
					g.addType(named)
				}
				continue
			}
			if named, ok := tn.Type().(*types.Named); ok {
				g.addType(named)
			}
		}
		g.addStructs(p.Info)
	}

	g.resolve()
	return g
}

// addType notes the methods of a type that can stand behind an
// interface, and looks at the bodies of the methods of an instance.
func (g *Graph) addType(named *types.Named) {
	if _, isInterface := named.Underlying().(*types.Interface); isInterface {
		return
	}
	g.types = append(g.types, named)
	for i := 0; i < named.NumMethods(); i++ {
		m := named.Method(i)
		if n := g.funcNode(m); n != nil {
			g.byType[named] = append(g.byType[named], n)
		}
	}
}

// addStructs notes the struct types without a name that embed a field and
// that the package writes (SPEC §8.6, §24.3): such a type has the methods of
// its embedded fields, may be put into an interface, and is in no declaration.
// A type is noted once, however often it is written.
func (g *Graph) addStructs(info *types.Info) {
	var found []ast.Expr
	for e, tv := range info.Types {
		if st, ok := tv.Type.(*types.Struct); ok && tv.IsType() && embeds(st) {
			found = append(found, e)
		}
	}
	// In the order of the source, so that the graph does not depend on the
	// order of a map.
	sort.Slice(found, func(i, j int) bool { return found[i].Pos() < found[j].Pos() })
	for _, e := range found {
		st := info.Types[e].Type
		known := false
		for _, t := range g.types {
			if _, isStruct := t.(*types.Struct); isStruct && types.Identical(t, st) {
				known = true
				break
			}
		}
		if !known {
			g.types = append(g.types, st)
		}
	}
}

// embeds reports whether the struct type st has a field without a name.
func embeds(st *types.Struct) bool {
	for i := 0; i < st.NumFields(); i++ {
		if st.Field(i).Embedded() {
			return true
		}
	}
	return false
}

// funcNode returns the node of the function fn: of its declaration, or
// for an instance of the generic function or method that it is one of.
// The body of an instance is looked at when it is first met. It returns
// nil for a method of an interface.
func (g *Graph) funcNode(fn *types.Func) *Node {
	if fn == nil {
		return nil
	}
	if n := g.funcs[fn]; n != nil {
		return n
	}
	if fn.Instance() != nil {
		return g.instance(fn)
	}
	return nil
}

// instance returns the node of the generic function or method that fn
// is an instance of, and looks at the body of the instance: what a
// generic function calls is what its instances call.
func (g *Graph) instance(fn *types.Func) *Node {
	inst := fn.Instance()
	if inst == nil || inst.Decl == nil || fn.Pkg() == nil {
		return nil
	}
	n := g.nodes[fn.Pkg().Path()+"\x00"+stepName(inst.Decl)]
	if n == nil || g.seen[fn] {
		return n
	}
	g.seen[fn] = true
	if inst.Info != nil && inst.Decl.Body != nil {
		g.infos[inst.Info] = true
		count := 0
		g.walk(inst.Decl.Body, inst.Decl.Type, inst.Info, n, n, &count)
	}
	return n
}

// walk looks at what stands in node, a part of the function cur, with
// the types of info: the functions that it calls and that it uses as
// values. root is the declared function around it, which gives the
// function literals in it their names; lits counts them, in the order
// of the source. When node is the body of a function, typ is its type,
// and nil otherwise.
func (g *Graph) walk(node ast.Node, typ *ast.FuncType, info *types.Info, cur, root *Node, lits *int) {
	callees := map[ast.Node]bool{} // the names that stand where a call names its function
	// The function literals that are called where they stand, "defer
	// func() { ... }()", and give no error: nothing else can call one, so
	// it is no value, and the call runs nothing else.
	direct := map[*ast.FuncLit]bool{}
	flow := &passing{info: info}
	flow.results(typ)
	var resumes [][2]source.Pos // the blocks of the resume statements met so far
	inResume := func(pos source.Pos) bool {
		for _, r := range resumes {
			if r[0] <= pos && pos < r[1] {
				return true
			}
		}
		return false
	}
	defer func() { g.passOn(cur, flow) }()
	ast.Inspect(node, func(x ast.Node) bool {
		flow.look(x)
		switch x := x.(type) {
		case *ast.FuncLit:
			*lits++
			lit := g.node(root.Pkg, root.Name+".func"+strconv.Itoa(*lits), x.Pos())
			if sig, ok := info.TypeOf(x).(*types.Signature); ok {
				lit.Tags = sig.Tags()
				lit.Grows = sig.Grows()
				if !direct[x] {
					set := g.valuesOf(sig)
					set.add(lit)
					g.named(cur, lit, set)
				}
			}
			cur.below(lit, x.Pos(), EdgeLiteral)
			if direct[x] && inResume(x.Pos()) {
				// Called where it stands, in a block that resumes a place:
				// it runs under the place, as every call in the block does.
				g.resumed.below(lit, x.Pos(), EdgeLiteral)
			}
			g.walk(x.Type, nil, info, lit, root, lits)
			g.walk(x.Body, x.Type, info, lit, root, lits)
			return false

		case *ast.RouteLit:
			return false // names, and no uses

		case *ast.ResumeStmt:
			if x.Body != nil {
				resumes = append(resumes, [2]source.Pos{x.Body.Pos(), x.Body.End()})
			}

		case *ast.CallExpr:
			if id, ok := unparen(x.Fun).(*ast.Ident); ok {
				if b, isBuiltin := info.Uses[id].(*types.Builtin); isBuiltin && b.Name() == "here" {
					cur.here = true
				}
				if b, isBuiltin := info.Uses[id].(*types.Builtin); isBuiltin && b.Name() == "branch" && len(x.Args) == 1 {
					// A constant name is a step below this function;
					// another one may be any name.
					name := ""
					if tv := info.Types[x.Args[0]]; tv.Value != nil && tv.Value.Kind() == constant.String {
						name = constant.StringVal(tv.Value)
					}
					g.AddBranch(cur, name)
				}
			}
			if lit, ok := unparen(x.Fun).(*ast.FuncLit); ok && !mayPassOn(x, info) {
				// The literal stands below cur, as every literal does.
				direct[lit] = true
				return true
			}
			from := cur
			if inResume(x.Pos()) {
				from = g.resumed
			}
			g.call(x, info, from, callees, root.Pkg)

		case *ast.Ident:
			if callees[x] {
				return true
			}
			if _, isRoute := info.Routes[x]; isRoute {
				return true
			}
			if fn, ok := info.Uses[x].(*types.Func); ok {
				if inst := info.Instances[x]; inst != nil {
					fn = inst
				}
				g.used(cur, fn, info.TypeOf(x), x.Pos())
			}

		case *ast.SelectorExpr:
			if _, isRoute := info.Routes[x]; isRoute {
				return false
			}
			if callees[x] {
				callees[x.Sel] = true
				return true
			}
			if s := info.Selections[x]; s != nil && s.Method() != nil {
				// A method as a value: of a value, or of a type.
				callees[x.Sel] = true
				if iface, ok := s.Holder().Underlying().(*types.Interface); ok {
					g.usedInterface(cur, iface, s.Method().Name(), info.TypeOf(x), x.Pos())
				} else {
					g.used(cur, s.Method(), info.TypeOf(x), x.Pos())
				}
			}
		}
		return true
	})
}

// callee says what the call e calls: a function or a method by its
// name, a method of an interface, or a function value; nil for a
// conversion, a builtin, and a call that the checker gave no type. The
// names that stand where the call names its function are noted in
// callees, when it is not nil.
func (g *Graph) callee(e *ast.CallExpr, info *types.Info, callees map[ast.Node]bool) *pass {
	if tv, ok := info.Types[e.Fun]; ok && tv.IsType() {
		return nil // a conversion
	}
	note := func(n ast.Node) {
		if callees != nil {
			callees[n] = true
		}
	}
	fun := unparen(e.Fun)
	if idx, ok := fun.(*ast.IndexExpr); ok {
		// "f[int](x)".
		if inner := unparen(idx.X); isName(inner) {
			note(idx)
			fun = inner
		}
	}
	var fn *types.Func
	switch x := fun.(type) {
	case *ast.Ident:
		switch obj := info.Uses[x].(type) {
		case *types.Builtin:
			note(x)
			return nil
		case *types.Func:
			fn = obj
			if inst := info.Instances[x]; inst != nil {
				fn = inst
			}
		}
		if fn != nil {
			note(x)
		}
	case *ast.SelectorExpr:
		if s := info.Selections[x]; s != nil && s.Method() != nil {
			note(x)
			if iface, ok := s.Holder().Underlying().(*types.Interface); ok {
				name := "interface"
				recv := s.Holder()
				if p, isPtr := recv.(*types.Pointer); isPtr {
					recv = p.Elem()
				}
				if named, isNamed := recv.(*types.Named); isNamed {
					name = named.Obj().Name()
				}
				return &pass{iface: iface, name: name + "." + s.Method().Name()}
			}
			fn = s.Method()
		} else if obj, ok := info.Uses[x.Sel].(*types.Func); ok {
			// "pkg.f(x)".
			note(x)
			fn = obj
			if inst := info.Instances[x.Sel]; inst != nil {
				fn = inst
			}
		}
	}
	if fn != nil {
		if n := g.funcNode(fn); n != nil {
			return &pass{to: n}
		}
		return nil
	}
	// A function value: whatever has its type and is a value somewhere.
	if t := info.TypeOf(e.Fun); t != nil {
		if sig, ok := t.Underlying().(*types.Signature); ok {
			return &pass{sig: sig, name: types.TypeString(sig, nil)}
		}
	}
	return nil
}

// call notes what the call e of the function cur calls; pkg is the package
// that it stands in.
func (g *Graph) call(e *ast.CallExpr, info *types.Info, cur *Node, callees map[ast.Node]bool, pkg string) {
	c := g.callee(e, info, callees)
	switch {
	case c == nil:
	case c.to != nil:
		cur.below(c.to, e.Pos(), EdgeCall)
	case c.iface != nil:
		g.iface = append(g.iface, ifaceCall{from: cur, iface: c.iface, method: c.name[strings.LastIndex(c.name, ".")+1:], pos: e.Pos(), called: c.name})
		cur.addOpen(openCall{at: edgeSite{e.Pos(), EdgeInterface}, iface: c.iface, method: c.name[strings.LastIndex(c.name, ".")+1:], called: c.name, pkg: pkg})
	case c.sig != nil:
		set := g.valuesOf(c.sig)
		cur.reads(set)
		cur.addSetAt(set, edgeSite{e.Pos(), EdgeValue})
		cur.addOpen(openCall{at: edgeSite{e.Pos(), EdgeValue}, set: set, pkg: pkg})
	}
}

// used notes that the function cur uses fn as a value of the type t.
// Whoever gets the value may call it, also a function that is no step:
// in a route fn then stands below cur.
func (g *Graph) used(cur *Node, fn *types.Func, t types.Type, pos source.Pos) {
	n := g.funcNode(fn)
	if n == nil {
		return
	}
	cur.below(n, pos, EdgeValue)
	if s := g.valuesOfType(t); s != nil {
		s.add(n)
		g.named(cur, n, s)
	}
}

// usedInterface notes that cur uses the method of an interface as a
// value of the type t: every method that can stand behind it is used.
func (g *Graph) usedInterface(cur *Node, iface *types.Interface, method string, t types.Type, pos source.Pos) {
	g.iface = append(g.iface, ifaceCall{from: cur, iface: iface, method: method, value: g.valuesOfType(t), pos: pos})
}

// implementers returns the methods with the name given of the types
// that satisfy the interface, by themselves or through a pointer. A type
// that has the method through a field that it embeds (SPEC §24.3) has the
// method of that field: the small function of its Itab is no step. When the
// field is an interface, the methods behind that one are what the call may
// reach.
func (g *Graph) implementers(iface *types.Interface, method string) []*Node {
	if g.impl == nil || g.implTypes != len(g.types) {
		g.impl, g.implTypes = map[ifaceMethod][]*Node{}, len(g.types)
		g.implOf = map[*types.Interface][]types.Type{}
	}
	key := ifaceMethod{iface, method}
	if out, known := g.impl[key]; known {
		return out
	}
	out := g.collect(iface, method, map[ifaceMethod]bool{})
	g.impl[key] = out
	return out
}

// implementing returns the types, of those that can stand behind an
// interface, that satisfy iface, or the pointer to them does. It is asked for
// once for each method that a program calls through iface, so the answer is
// kept: a program with many types and a package that calls many methods
// through one interface (reflect.Type) spent most of its time here.
func (g *Graph) implementing(iface *types.Interface) []types.Type {
	if list, known := g.implOf[iface]; known {
		return list
	}
	var list []types.Type
	for _, typ := range g.types {
		if types.Implements(typ, iface) || types.Implements(types.NewPointer(typ), iface) {
			list = append(list, typ)
		}
	}
	if g.implOf != nil {
		g.implOf[iface] = list
	}
	return list
}

// collect collects the methods that implementers returns. seen holds the
// interfaces that are being looked at: a struct may embed the interface that
// it satisfies.
func (g *Graph) collect(iface *types.Interface, method string, seen map[ifaceMethod]bool) []*Node {
	key := ifaceMethod{iface, method}
	if seen[key] {
		return nil
	}
	seen[key] = true
	var want *types.Func
	for i := 0; i < iface.NumMethods(); i++ {
		if m := iface.Method(i); m.Name() == method {
			want = m
		}
	}
	var out []*Node
	for _, typ := range g.implementing(iface) {
		if want != nil {
			if p := types.LookupPromoted(types.NewPointer(typ), want); p != nil && len(p.Path) > 0 {
				if inner, held := p.Holder.Underlying().(*types.Interface); held {
					out = append(out, g.collect(inner, method, seen)...)
					continue
				}
				if n := g.funcNode(p.Method); n != nil {
					out = append(out, n)
				}
				continue
			}
		}
		// A struct without a name has no method of its own.
		named, ok := typ.(*types.Named)
		if !ok {
			continue
		}
		for i := 0; i < named.NumMethods(); i++ {
			if m := named.Method(i); m.Name() == method {
				if n := g.funcNode(m); n != nil {
					out = append(out, n)
				}
			}
		}
	}
	return out
}

// resolve turns the calls through interfaces into edges. Looking at a
// method may bring the body of an instance in, with calls and types of its
// own, so it goes on until nothing is new. The calls of function values have
// the sets that are filled here (Node.sets).
func (g *Graph) resolve() {
	for done, known := 0, 0; done < len(g.iface) || known != len(g.types); {
		// A new type may stand behind a call that was looked at before.
		known, done = len(g.types), len(g.iface)
		for _, c := range g.iface[:done] {
			for _, n := range g.implementers(c.iface, c.method) {
				c.from.calls[n] = true
				c.from.addAt(n, edgeSite{c.pos, EdgeInterface})
				if c.value != nil {
					c.value.add(n)
				}
			}
		}
	}

	// An open call in a resume block is one of the functions of its own
	// package that keep a place, as thread.Start keeps the place that
	// its thread resumes: a block of another package may resume any
	// place, and says nothing of this one (SPEC §28.9).
	for _, n := range g.list {
		if !n.here {
			continue
		}
		for _, o := range g.resumed.opens {
			if o.pkg == n.Pkg {
				o.at.kind = EdgeResume
				n.addOpen(o)
			}
		}
	}

	// A route goes through a function that is no step (Through): what
	// such a function calls is called by its callers, its tags end
	// their routes, and its place is theirs. A function that is no step
	// may call another one, so this is done until nothing changes.
	all := append([]*Node{g.resumed}, g.list...)
	for changed := true; changed; {
		changed = false
		for _, n := range all {
			for _, t := range n.through() {
				// The places of what t calls are those of the calls of t.
				via := n.sitesTo(t, EdgeThrough)
				if n.liftOpens(t, via) {
					changed = true
				}
				for b := range t.calls {
					if !n.calls[b] {
						n.calls[b] = true
						changed = true
					}
					if n.addAt(b, via...) {
						changed = true
					}
				}
				for _, s := range t.sets {
					if n.reads(s) {
						changed = true
					}
					if n.addSetAt(s, via...) {
						changed = true
					}
				}
				for _, tag := range t.Grows {
					if n.lend(tag, t) {
						changed = true
					}
				}
				for tag, lenders := range t.lentBy {
					for _, l := range lenders {
						if n.lend(tag, l) {
							changed = true
						}
					}
				}
				for _, tag := range append(append([]string(nil), t.Tags...), t.lent...) {
					if !hasString(n.lent, tag) {
						n.lent = append(n.lent, tag)
						changed = true
					}
				}
				for _, tag := range append(append([]string(nil), t.Grows...), t.lentOut...) {
					if !hasString(n.lentOut, tag) {
						n.lentOut = append(n.lentOut, tag)
						changed = true
					}
				}
				if t.here && !n.here && n != g.resumed {
					n.here = true
					changed = true
				}
			}
		}
	}

	// What a resume block calls stands below every function that keeps
	// a place.
	for _, n := range g.list {
		if n.here {
			for b := range g.resumed.calls {
				n.calls[b] = true
				n.addAt(b, g.resumed.sitesTo(b, EdgeResume)...)
			}
			for _, s := range g.resumed.sets {
				n.reads(s)
				n.addSetAt(s, kindOf(g.resumed.setAt[s], EdgeResume)...)
			}
			for b := range g.resumed.sure {
				n.addSure(b)
			}
		}
	}

	// The calls that nothing stands behind: a method of an interface
	// that no type has, a function value of a type that no function is
	// a value of.
	for _, c := range g.iface {
		if c.value == nil && len(g.implementers(c.iface, c.method)) == 0 {
			c.from.noteUnresolved(edgeSite{c.pos, EdgeInterface}, c.called)
		}
	}
	for _, n := range g.list {
		for _, s := range n.sets {
			if len(s.list) == 0 {
				for _, e := range n.setAt[s] {
					n.noteUnresolved(e, types.TypeString(s.sig, nil))
				}
			}
		}
	}

	// What the runtime calls under any function: the methods of the
	// allocators of the program.
	if g.alloc != nil {
		for i := 0; i < g.alloc.NumMethods(); i++ {
			for _, n := range g.implementers(g.alloc, g.alloc.Method(i).Name()) {
				n.callback = true
			}
		}
	}
}

// hasString reports whether list has s.
func hasString(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// unparen returns e without the parentheses around it.
func unparen(e ast.Expr) ast.Expr {
	for {
		p, ok := e.(*ast.ParenExpr)
		if !ok {
			return e
		}
		e = p.X
	}
}

// isName reports whether e is a name, with or without a package.
func isName(e ast.Expr) bool {
	switch e.(type) {
	case *ast.Ident, *ast.SelectorExpr:
		return true
	}
	return false
}
