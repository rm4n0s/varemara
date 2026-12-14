package types

import (
	"go/constant"
	"strings"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/source"
)

// Routes in the source (SPEC §8.6). A route literal, f4->f2->f1.Empty,
// is a constant of the type route: its text. The checker looks every
// name up: a step is a function or a method of the program, named as a
// route names it (§8.1), without its package; the last step may end with
// one of its tags. Where a route is expected, an expression that names
// one function, method or tag is a route of one step. Whether the
// program can take the route is checked later, on the whole program
// (step 7.7).

// A SourceRoute is a route that the source names.
type SourceRoute struct {
	Steps []string // the name of each step: "f4", "UserRepo.Save", "Outer.func1"
	Tag   string   // the name of the tag that ends it, or ""
}

// Text returns the route as an error or a leaf has it: the steps joined
// by "->", then "." and the tag.
func (r *SourceRoute) Text() string {
	text := strings.Join(r.Steps, "->")
	if r.Tag != "" {
		text += "." + r.Tag
	}
	return text
}

// addImport notes that the package imports q.
func (p *Package) addImport(q *Package) {
	for _, have := range p.imports {
		if have == q {
			return
		}
	}
	p.imports = append(p.imports, q)
}

// program returns the packages whose functions a route of this package
// can name: the package and every package that it imports, also through
// others, each once.
func (check *Checker) program() []*Package {
	if check.reach != nil {
		return check.reach
	}
	seen := map[*Package]bool{}
	var visit func(p *Package)
	visit = func(p *Package) {
		if p == nil || seen[p] {
			return
		}
		seen[p] = true
		check.reach = append(check.reach, p)
		for _, q := range p.imports {
			visit(q)
		}
	}
	visit(check.pkg)
	return check.reach
}

// stepFuncs returns the tags of every function of the program with the
// name given, those of its cant list and those of its grows list (the
// route of a leaf ends with an outcome), and reports whether there is
// one.
func (check *Checker) stepFuncs(name string) (tags []*TagName, found bool) {
	for _, p := range check.program() {
		if name == "init" {
			// The step of the functions init and of the values of the
			// variables (SPEC §8.1), which no object of a scope has.
			found = true
			for _, fn := range p.inits {
				if p == check.pkg {
					check.funcTags(fn) // resolves the declaration
				}
				tags = append(tags, fn.grows...)
			}
			continue
		}
		if fn, ok := p.scope.Lookup(name).(*Func); ok {
			found = true
			if p == check.pkg {
				tags = append(tags, check.funcTags(fn)...)
			} else {
				tags = append(tags, fn.tags...)
			}
			tags = append(tags, fn.grows...)
		}
	}
	return tags, found
}

// stepMethods returns the tags of every method with the name given of a
// type with the name typ, and reports whether the program has such a
// type, and such a method. An interface has no steps: its methods are
// those of the types that satisfy it.
func (check *Checker) stepMethods(typ, name string) (tags []*TagName, isType, found bool) {
	for _, p := range check.program() {
		tn, ok := p.scope.Lookup(typ).(*TypeName)
		if !ok {
			continue
		}
		if p == check.pkg && (tn.typ == nil || tn.color() != black) {
			check.objDecl(tn)
		}
		if g := tn.generic; g != nil {
			isType = true
			for _, m := range g.methods {
				if m.decl.Name.Name == name {
					found = true
					tags = append(tags, m.tags...)
					tags = append(tags, m.grows...)
				}
			}
			continue
		}
		named, _ := tn.typ.(*Named)
		if named == nil || tn.alias {
			continue
		}
		if _, isInterface := named.Underlying().(*Interface); isInterface {
			continue
		}
		isType = true
		if p == check.pkg {
			check.resolveMethods()
		}
		for _, m := range named.allMethods() {
			if m.name == name {
				found = true
				if p == check.pkg {
					tags = append(tags, check.funcTags(m)...)
				} else {
					tags = append(tags, m.tags...)
				}
				tags = append(tags, m.grows...)
			}
		}
	}
	return tags, isType, found
}

// lentTag reports whether a function of a package with //vare:nostep,
// among the packages that this one imports, has a tag or an outcome with
// the name given. Such a function is no step (SPEC §12.3): an error that
// it makes and a leaf that it grows have the route of its caller, so the
// name may end a route after the name of any function that calls it.
// Which functions do is known to the check of the whole program (SPEC
// §8.6), which looks at such a route again.
func (check *Checker) lentTag(name string) bool {
	has := func(f *Func) bool { return hasTag(f.tags, name) || hasTag(f.grows, name) }
	for _, p := range check.program() {
		if !p.noStep || p == check.pkg {
			continue
		}
		for _, obj := range p.scope.elems {
			switch obj := obj.(type) {
			case *Func:
				if has(obj) {
					return true
				}
			case *TypeName:
				if g := obj.generic; g != nil {
					for _, m := range g.methods {
						if hasTag(m.tags, name) || hasTag(m.grows, name) {
							return true
						}
					}
					continue
				}
				if named, _ := obj.typ.(*Named); named != nil && !obj.alias {
					for _, m := range named.allMethods() {
						if hasTag(m.tags, name) || hasTag(m.grows, name) {
							return true
						}
					}
				}
			}
		}
	}
	return false
}

// isLitName reports whether name is the name that a function literal
// has in a route: func1, func2 (SPEC §8.1).
func isLitName(name string) bool {
	digits := strings.TrimPrefix(name, "func")
	if digits == name || digits == "" || digits[0] == '0' {
		return false
	}
	for _, c := range digits {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

// hasTag reports whether one of tags has the name given.
func hasTag(tags []*TagName, name string) bool {
	for _, t := range tags {
		if t.name == name {
			return true
		}
	}
	return false
}

// routeStep checks the names of one step of a route literal, which is
// the last one when last is set, and returns the name of the step and
// the tag that ends it. It returns false after a diagnostic.
//
// One name is a function. Two are a method of a type, or a function
// literal of a function (Outer.func1), or, for the last step, a function
// and its tag. Three are a function literal of a method
// (Type.Method.func1), or, for the last step only, a method and its tag
// or a function literal of a function and its tag. Four, for the last
// step only, are a function literal of a method and its tag. The tags
// of a function literal are not looked up here.
func (check *Checker) routeStep(names []*ast.Ident, last bool) (step, tag string, ok bool) {
	first := names[0]
	funcTags, isFunc := check.stepFuncs(first.Name)
	var methodTags []*TagName
	var isType, isMethod bool
	if len(names) > 1 {
		methodTags, isType, isMethod = check.stepMethods(first.Name, names[1].Name)
	}
	if !isFunc && !isType && check.givesNames() {
		// A name that branch gives, when the program gives it (SPEC
		// §8.3): it may end with a tag of the function that gives it.
		switch {
		case len(names) == 1:
			return first.Name, "", true
		case len(names) == 2 && last:
			return first.Name, names[1].Name, true
		}
	}
	if !isFunc && !isType && (len(names) > 1 || !isFunc) {
		if _, typeOnly, _ := check.stepMethods(first.Name, ""); typeOnly && len(names) == 1 {
			check.errorf(first.Pos(), "%s is a type: a step of a route is a function, or Type.Method", first.Name)
			return "", "", false
		}
		check.errorf(first.Pos(), "undefined step %s: the program has no function and no type with that name", first.Name)
		return "", "", false
	}
	noTag := func(owner string, at *ast.Ident, tags []*TagName) {
		if len(tags) == 0 {
			check.errorf(at.Pos(), "%s has no tag %s: it has no tags of its own", owner, at.Name)
			return
		}
		var list, grown []string
		for _, t := range tags {
			switch {
			case t.outcome && (len(grown) == 0 || grown[len(grown)-1] != t.name):
				grown = append(grown, t.name)
			case !t.outcome && (len(list) == 0 || list[len(list)-1] != t.name):
				list = append(list, t.name)
			}
		}
		has := "its cant list has " + strings.Join(list, ", ")
		switch {
		case len(list) == 0:
			has = "its grows list has " + strings.Join(grown, ", ")
		case len(grown) > 0:
			has += ", and its grows list has " + strings.Join(grown, ", ")
		}
		check.errorf(at.Pos(), "%s has no tag %s: %s", owner, at.Name, has)
	}
	switch len(names) {
	case 1:
		return first.Name, "", true

	case 2:
		second := names[1]
		pair := first.Name + "." + second.Name
		switch {
		case isMethod:
			return pair, "", true
		case isFunc && isLitName(second.Name):
			return pair, "", true
		case isFunc && last:
			if hasTag(funcTags, second.Name) || check.lentTag(second.Name) {
				return first.Name, second.Name, true
			}
			noTag(first.Name, second, funcTags)
		case isFunc:
			check.errorf(second.Pos(), "%s is a function: only the last step of a route ends with a tag", first.Name)
		case last && check.givesNames():
			// A name that branch gives, which a type has too ("Guard"),
			// and a tag of the function that gives it.
			return first.Name, second.Name, true
		default:
			check.errorf(second.Pos(), "type %s has no method %s", first.Name, second.Name)
		}

	case 3:
		second, third := names[1], names[2]
		pair := first.Name + "." + second.Name
		switch {
		case isMethod && !last:
			return pair + "." + third.Name, "", true // a function literal: the parser let nothing else through
		case isMethod && (hasTag(methodTags, third.Name) || check.lentTag(third.Name)):
			return pair, third.Name, true
		case isMethod && isLitName(third.Name):
			return pair + "." + third.Name, "", true
		case isMethod:
			noTag(pair, third, methodTags)
		case isFunc && isLitName(second.Name):
			return pair, third.Name, true // the tag of a function literal
		case isFunc:
			check.errorf(second.Pos(), "%s is a function: after it stands one of its tags, or the name of a function literal in it (func1)", first.Name)
		default:
			check.errorf(second.Pos(), "type %s has no method %s", first.Name, second.Name)
		}

	case 4:
		// A function literal of a method and its tag, which the parser
		// lets through for the last step only.
		second, third := names[1], names[2]
		if isMethod {
			return first.Name + "." + second.Name + "." + third.Name, names[3].Name, true
		}
		check.errorf(second.Pos(), "type %s has no method %s", first.Name, second.Name)
	}
	return "", "", false
}

// routeLit checks a route literal (SPEC §8.6) and makes x the constant
// that it is.
func (check *Checker) routeLit(x *operand, e *ast.RouteLit) {
	x.mode = invalid
	x.expr = e
	r := &SourceRoute{}
	ok := true
	for i, s := range e.Steps {
		step, tag, fine := check.routeStep(s.Names, i == len(e.Steps)-1)
		if !fine {
			ok = false
			continue
		}
		r.Steps = append(r.Steps, step)
		r.Tag = tag
	}
	if !ok {
		return
	}
	check.info.Routes[e] = r
	x.mode = constant_
	x.typ = Typ[Route]
	x.val = constant.MakeString(r.Text())
}

// namedStep returns the route of one step that the expression e names
// (SPEC §8.6): a function, "f" or "pkg.f"; a method, "T.m" or "pkg.T.m";
// or one of the two with a tag. The package is not a part of the route.
// It returns nil when e is something else: a variable, a call.
func (check *Checker) namedStep(e ast.Expr) *SourceRoute {
	// The names, from the last to the first.
	var names []*ast.Ident
	rest := unparenExpr(e)
	for {
		sel, ok := rest.(*ast.SelectorExpr)
		if !ok {
			break
		}
		names = append(names, sel.Sel)
		rest = unparenExpr(sel.X)
	}
	id, ok := rest.(*ast.Ident)
	if !ok {
		return nil
	}
	names = append(names, id)
	for i, j := 0, len(names)-1; i < j; i, j = i+1, j-1 {
		names[i], names[j] = names[j], names[i]
	}

	// What the first name is where the expression stands: a variable
	// with the name of a function is a variable.
	pkg, scope := check.pkg, check.pkg.scope
	switch obj := check.lookup(names[0]).(type) {
	case *PkgName:
		if obj.imported == nil || len(names) < 2 {
			return nil
		}
		obj.used = true
		check.recordUse(names[0], obj)
		pkg, scope = obj.imported, obj.imported.scope
		names = names[1:]
	case *Func, *TypeName:
		if obj.Pkg() != check.pkg {
			return nil // a name of the universe
		}
	case *TagName:
		// One of the tags of the function around the expression.
		if len(names) != 1 {
			return nil
		}
		owner := obj.owner
		if owner == "" {
			return nil // of a function literal, whose name the checker does not make
		}
		check.recordUse(names[0], obj)
		return &SourceRoute{Steps: []string{owner}, Tag: obj.name}
	case nil:
		if names[0].Name != "init" {
			return nil
		}
	default:
		return nil
	}
	if names[0].Name == "init" {
		return check.initOutcome(pkg, names[1:])
	}

	var tags []*TagName
	r := &SourceRoute{}
	switch obj := scope.Lookup(names[0].Name).(type) {
	case *Func:
		if scope != check.pkg.scope && !obj.Exported() {
			return nil
		}
		r.Steps = []string{obj.name}
		tags = obj.tags
		if obj.pkg == check.pkg {
			tags = check.funcTags(obj)
		}
		tags = append(tags[:len(tags):len(tags)], obj.grows...)
		names = names[1:]
	case *TypeName:
		if len(names) < 2 || scope != check.pkg.scope && !obj.Exported() {
			return nil
		}
		methodTags, isMethod := check.methodOf(obj, names[1].Name)
		if !isMethod {
			return nil
		}
		// The step has the name that the type was declared with, also where
		// the source names it by an alias.
		typ := obj.name
		if named, isNamed := obj.typ.(*Named); isNamed && obj.alias {
			typ = named.obj.name
		}
		r.Steps = []string{typ + "." + names[1].Name}
		tags = methodTags
		names = names[2:]
	default:
		return nil
	}
	if len(names) > 0 && isLitName(names[0].Name) {
		// A function literal of the function: Outer.func1. Its tags
		// are not looked up here.
		r.Steps[0] += "." + names[0].Name
		names = names[1:]
		if len(names) == 1 {
			r.Tag = names[0].Name
			names = nil
		}
	}
	switch len(names) {
	case 0:
	case 1:
		if !hasTag(tags, names[0].Name) && !check.lentTag(names[0].Name) {
			return nil // the expression says what is wrong when it is checked as one
		}
		r.Tag = names[0].Name
	default:
		return nil
	}
	return r
}

// initOutcome returns the route "init.Name", of an outcome of a function
// init of pkg (SPEC §8.6), when rest is that name, and nil otherwise: the
// function alone is no route, since the program cannot name it. As for
// any function, a function literal of init is a step too, "init.func1"
// and "init.func1.Broken"; the literals are not looked up here.
func (check *Checker) initOutcome(pkg *Package, rest []*ast.Ident) *SourceRoute {
	switch {
	case len(rest) == 0 || len(rest) > 2:
		return nil
	case isLitName(rest[0].Name) && !check.initGrows(pkg, rest[0].Name):
		r := &SourceRoute{Steps: []string{"init." + rest[0].Name}}
		if len(rest) == 2 {
			r.Tag = rest[1].Name
		}
		return r
	case len(rest) == 1 && check.initGrows(pkg, rest[0].Name):
		return &SourceRoute{Steps: []string{"init"}, Tag: rest[0].Name}
	}
	return nil
}

// initGrows reports whether a function init of pkg has the outcome name.
func (check *Checker) initGrows(pkg *Package, name string) bool {
	for _, fn := range pkg.inits {
		if pkg == check.pkg {
			check.funcTags(fn) // resolves the declaration
		}
		if hasTag(fn.grows, name) {
			return true
		}
	}
	return false
}

// methodOf returns the tags of the method with the name given of the
// type tn, those of its cant list and then its outcomes, and reports
// whether the type has such a method.
func (check *Checker) methodOf(tn *TypeName, name string) ([]*TagName, bool) {
	if tn.pkg == check.pkg && (tn.typ == nil || tn.color() != black) {
		check.objDecl(tn)
	}
	if g := tn.generic; g != nil {
		for _, m := range g.methods {
			if m.decl.Name.Name == name {
				return append(m.tags[:len(m.tags):len(m.tags)], m.grows...), true
			}
		}
		return nil, false
	}
	named, _ := tn.typ.(*Named)
	if named == nil {
		return nil, false
	}
	if _, isInterface := named.Underlying().(*Interface); isInterface {
		return nil, false
	}
	// (An alias names a type that may be of another package.)
	own := named.obj.pkg == check.pkg
	if own {
		check.resolveMethods()
	}
	for _, m := range named.allMethods() {
		if m.name == name {
			tags := m.tags
			if own {
				tags = check.funcTags(m)
			}
			return append(tags[:len(tags):len(tags)], m.grows...), true
		}
	}
	return nil, false
}

// oneStepRoute makes x the route of one step that e names, where a route
// is expected, and reports whether e names one.
func (check *Checker) oneStepRoute(x *operand, e ast.Expr) bool {
	r := check.namedStep(e)
	if r == nil {
		return false
	}
	check.asRoute(x, e, r)
	return true
}

// asRoute makes x the constant that the route r, which e names, is.
func (check *Checker) asRoute(x *operand, e ast.Expr, r *SourceRoute) {
	check.info.Routes[e] = r
	x.mode = constant_
	x.typ = Typ[Route]
	x.val = constant.MakeString(r.Text())
	x.expr = e
	check.recordTypeAndValue(e, constant_, Typ[Route], x.val)
}

// errorCases checks the cases of one clause of a switch on the error x
// (SPEC §9.5): a tag, which the error has or not; a route, which the
// route of the error has or not; and nil. seen has the cases that the
// switch has already, with their positions.
func (check *Checker) errorCases(x *operand, cases []ast.Expr, seen map[string]source.Pos) {
	for _, e := range cases {
		var v operand
		key := ""
		// A name of a function or a method is a route of one step. A
		// name of a tag is the tag: the case asks the error for its
		// tag, which is exact, and not its route for a name.
		if r := check.namedStep(e); r != nil && (r.Tag == "" || isLitName(r.Steps[0][strings.LastIndex(r.Steps[0], ".")+1:])) {
			check.asRoute(&v, e, r)
		} else {
			check.expr(&v, e)
		}
		switch {
		case v.mode == invalid:
			continue
		case v.isNil():
			check.convertUntyped(&v, x.typ)
			key = "nil"
		case isRoute(v.typ):
			if v.mode == constant_ {
				key = "the route " + constant.StringVal(v.val)
			}
		case isTagType(v.typ):
			// One tag is one case; a tag and the route of one step
			// that names it are told apart, as they are tried.
			if sel, ok := unparenExpr(e).(*ast.SelectorExpr); ok {
				if t, isTag := check.info.Uses[sel.Sel].(*TagName); isTag {
					key = "the tag " + t.owner + "." + t.name + " of " + t.pkg.path
				}
			}
		case isErrorType(v.typ):
			check.errorf(v.Pos(), "invalid case %s in switch on %s (an error can only be compared to nil: compare err.Tag)", e, x.expr)
			continue
		case isString(v.typ):
			check.errorf(v.Pos(), "invalid case %s in switch on %s: a string is no route (a route is written without quotes, or converted: route(%s))", e, x.expr, e)
			continue
		default:
			check.errorf(v.Pos(), "invalid case %s in switch on %s: a case of a switch on an error is a tag, a route or nil", &v, x.expr)
			continue
		}
		if key == "" {
			continue
		}
		if at, twice := seen[key]; twice {
			check.errorf(e.Pos(), "duplicate case %s in switch on %s (first at %s)", e, x.expr, check.posString(at))
			continue
		}
		seen[key] = e.Pos()
	}
}
