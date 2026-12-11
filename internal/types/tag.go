package types

import (
	"strings"

	"github.com/rm4n0s/varemara/internal/ast"
)

// Tags (SPEC §6, §9.2). The names after cant in a signature are tags:
// what the function itself can't do. A tag belongs to the one function
// that declares it. Inside that function it is used by its name, and
// outside by the name of the function and its own: f1.AccountIsEmpty,
// UserRepo.Save.UserAlreadyExists, repo.UserRepo.Save.UserAlreadyExists.
// It is a value of the type tag.

// A TagName is a tag that a signature declares after cant, or after
// grows (SPEC §10.1): an outcome.
type TagName struct {
	object
	owner   string       // the function it belongs to, as a route names it: "Save", "UserRepo.Save"; "" for a tag of a function literal
	lit     *ast.FuncLit // the function literal it belongs to, or nil
	outcome bool         // it stands after grows: a grow statement uses it, and no fail statement does
	failed  bool         // a fail statement makes an error with it, or a grow statement grows a leaf with it
	told    bool         // "declared and never used" was said

	// For a tag of a method of an interface (ifacetag.go): the interface
	// and the name of the method. Such a tag stands for the tags with
	// its name of the methods behind the interface.
	iface  *Interface
	method string
}

// Owner returns the function that the tag belongs to, as a route names
// it (SPEC §8.1): "Save", "UserRepo.Save". It is empty for a tag of a
// function literal, which Lit returns.
func (t *TagName) Owner() string { return t.owner }

// Lit returns the function literal that the tag belongs to, or nil.
func (t *TagName) Lit() *ast.FuncLit { return t.lit }

// Outcome reports whether the tag stands after grows: the tag of a leaf
// and not of an error (SPEC §10.1).
func (t *TagName) Outcome() bool { return t.outcome }

// String describes the tag for a message.
func (t *TagName) String() string { return "tag " + t.name }

// newTags makes the tags of the cant clause of a function whose name in
// a route is owner, or of the function literal lit. A name that stands
// twice was reported with the signature.
func (check *Checker) newTags(cant *ast.CantClause, pkg *Package, owner string, lit *ast.FuncLit) []*TagName {
	if cant == nil {
		return nil
	}
	var tags []*TagName
	seen := map[string]bool{}
	for _, id := range cant.Tags {
		if id.Name == "_" || seen[id.Name] {
			continue
		}
		seen[id.Name] = true
		t := &TagName{object: object{pos: id.Pos(), pkg: pkg, name: id.Name, typ: Typ[Tag], col: black}, owner: owner, lit: lit}
		tags = append(tags, t)
		check.recordDef(id, t)
	}
	return tags
}

// newOutcomes makes the tags of the grows clause of a function, as
// newTags makes those of its cant clause, which are tags. One name
// cannot stand in both lists: inside the function it is one thing.
func (check *Checker) newOutcomes(grows *ast.GrowsClause, pkg *Package, owner string, lit *ast.FuncLit, tags []*TagName) []*TagName {
	if grows == nil {
		return nil
	}
	var outcomes []*TagName
	seen := map[string]bool{}
	for _, id := range grows.Tags {
		if id.Name == "_" || seen[id.Name] {
			continue
		}
		seen[id.Name] = true
		if hasTag(tags, id.Name) {
			check.errorf(id.Pos(), "%s is listed after cant and after grows: an error and an outcome of one function have different names", id.Name)
			continue
		}
		t := &TagName{object: object{pos: id.Pos(), pkg: pkg, name: id.Name, typ: Typ[Tag], col: black}, owner: owner, lit: lit, outcome: true}
		outcomes = append(outcomes, t)
		check.recordDef(id, t)
	}
	return outcomes
}

// ownTags gives the function with the signature sig its tags, those
// after cant and those after grows: inside it each is used by its name,
// which no parameter and no result may have.
func (check *Checker) ownTags(sig *Signature, tags, outcomes []*TagName) {
	if len(outcomes) > 0 {
		tags = append(tags[:len(tags):len(tags)], outcomes...)
	}
	sig.own = tags
	if sig.scope == nil {
		return
	}
	for _, t := range tags {
		if alt := sig.scope.Insert(t); alt != nil {
			what := "a parameter"
			if sig.results != nil {
				for _, v := range sig.results.vars {
					if Object(v) == alt {
						what = "a result"
					}
				}
			}
			if _, isType := alt.(*TypeName); isType {
				what = "a type parameter"
			}
			check.errorf(t.pos, "the tag %s has the name of %s (declared at %s)", t.name, what, check.posString(alt.Pos()))
		}
	}
}

// stepName returns the name that a route gives the function or method
// declared by fdecl (SPEC §8.1): Func, or Type.Method without the star
// of a pointer receiver and without type parameters.
func stepName(fdecl *ast.FuncDecl) string {
	name := fdecl.Name.Name
	if fdecl.Recv == nil || len(fdecl.Recv.List) == 0 || fdecl.Recv.List[0].Type == nil {
		return name
	}
	base := unparenExpr(fdecl.Recv.List[0].Type)
	if star, ok := base.(*ast.StarExpr); ok {
		base = unparenExpr(star.X)
	}
	if idx, ok := base.(*ast.IndexExpr); ok {
		base = unparenExpr(idx.X)
	}
	if id, ok := base.(*ast.Ident); ok {
		return id.Name + "." + name
	}
	return name
}

// unusedTags reports the tags of a function that no fail statement of
// its body uses, and the outcomes that no grow statement uses: the
// signature promises what the function never does.
func (check *Checker) unusedTags(sig *Signature) {
	for _, t := range sig.own {
		if !t.failed && !t.told {
			t.told = true
			check.errorf(t.pos, "tag %s is declared and never used", t.name)
		}
	}
}

// tagOwner returns the tags of the function that e names, when e is the
// name of a function or of a method of a type: "f", "pkg.f", "T.m",
// "pkg.T.m": those after cant, and then its outcomes, those after grows.
// The third result is the name of the function for a message, and the
// last whether e names such a function at all.
func (check *Checker) tagOwner(e ast.Expr) (tags, outcomes []*TagName, name string, ok bool) {
	switch e := unparenExpr(e).(type) {
	case *ast.Ident:
		if fn, ok := check.lookup(e).(*Func); ok {
			check.usedFunc(e, fn)
			return check.funcTags(fn), fn.grows, fn.name, true
		}
	case *ast.SelectorExpr:
		// "pkg.f".
		if id, ok := unparenExpr(e.X).(*ast.Ident); ok {
			if pn, isPkg := check.lookup(id).(*PkgName); isPkg && pn.imported != nil {
				if fn, ok := pn.imported.scope.Lookup(e.Sel.Name).(*Func); ok && fn.Exported() {
					pn.used = true
					check.recordUse(id, pn)
					check.recordUse(e.Sel, fn)
					return check.funcTags(fn), fn.grows, pn.name + "." + fn.name, true
				}
			}
		}
		// "T.m" and "pkg.T.m".
		tn := check.typeNameOf(e.X)
		if tn == nil {
			return nil, nil, "", false
		}
		name = tn.name + "." + e.Sel.Name
		if g := tn.generic; g != nil {
			for _, m := range g.methods {
				if m.decl.Name.Name == e.Sel.Name && (tn.pkg == check.pkg || isExported(e.Sel.Name)) {
					return m.tags, m.grows, name, true
				}
			}
			return nil, nil, "", false
		}
		named, _ := tn.typ.(*Named)
		if named == nil {
			return nil, nil, "", false
		}
		if iface, ok := named.Underlying().(*Interface); ok {
			// "Reader.Read": a method of an interface, whose tags
			// stand for those of the methods behind it (ifacetag.go).
			for _, m := range iface.allMethods() {
				if m.name == e.Sel.Name && (m.pkg == check.pkg || m.Exported()) {
					for _, t := range m.tags {
						if t.owner == "" {
							t.owner = name
						}
					}
					return m.tags, nil, name, true
				}
			}
			return nil, nil, "", false
		}
		if tn.pkg == check.pkg {
			check.resolveMethods()
		}
		for _, m := range named.allMethods() {
			if m.name == e.Sel.Name && (m.pkg == check.pkg || m.Exported()) {
				return check.funcTags(m), m.grows, name, true
			}
		}
	}
	return nil, nil, "", false
}

// usedFunc notes that the identifier id names the function fn.
func (check *Checker) usedFunc(id *ast.Ident, fn *Func) {
	check.recordUse(id, fn)
	check.addDeclDep(fn)
}

// funcTags returns the tags of the declared function or method fn, whose
// signature is made first when it is not yet.
func (check *Checker) funcTags(fn *Func) []*TagName {
	if fn.typ == nil && fn.pkg == check.pkg {
		check.objDecl(fn)
	}
	return fn.tags
}

// typeNameOf returns the type name that e is, "T" or "pkg.T", or nil.
// Nothing is reported: the expression may be something else.
func (check *Checker) typeNameOf(e ast.Expr) *TypeName {
	switch e := unparenExpr(e).(type) {
	case *ast.Ident:
		tn, _ := check.lookup(e).(*TypeName)
		if tn != nil {
			if tn.pkg == check.pkg && (tn.typ == nil || tn.color() != black) {
				check.objDecl(tn)
			}
			check.recordUse(e, tn)
		}
		return tn
	case *ast.SelectorExpr:
		if id, ok := unparenExpr(e.X).(*ast.Ident); ok {
			if pn, isPkg := check.lookup(id).(*PkgName); isPkg && pn.imported != nil {
				if tn, ok := pn.imported.scope.Lookup(e.Sel.Name).(*TypeName); ok && tn.Exported() {
					pn.used = true
					check.recordUse(id, pn)
					check.recordUse(e.Sel, tn)
					return tn
				}
			}
		}
	}
	return nil
}

// tagSelector checks "F.Tag", where F names a function or a method that
// can fail: the value is the tag of that name. It reports whether e is
// such an expression; when it is not, nothing was said and e is checked
// as any selector.
func (check *Checker) tagSelector(x *operand, e *ast.SelectorExpr) bool {
	tags, outcomes, name, isFunc := check.tagOwner(e.X)
	if !isFunc {
		return false
	}
	for _, t := range append(tags[:len(tags):len(tags)], outcomes...) {
		if t.name == e.Sel.Name {
			check.recordUse(e.Sel, t)
			x.mode = value
			x.typ = Typ[Tag]
			if t.iface != nil {
				x.typ = typeIfaceTag // no value: ifacetag.go
			}
			x.expr = e
			return true
		}
	}
	if len(tags) == 0 && len(outcomes) == 0 {
		return false // a function without tags: e is said to be what it is
	}
	names := make([]string, len(tags))
	for i, t := range tags {
		names[i] = t.name
	}
	if len(outcomes) == 0 {
		check.errorf(e.Sel.Pos(), "%s has no tag %s: its cant list has %s", name, e.Sel.Name, strings.Join(names, ", "))
	} else {
		grown := make([]string, len(outcomes))
		for i, t := range outcomes {
			grown[i] = t.name
		}
		has := "its grows list has " + strings.Join(grown, ", ")
		if len(names) > 0 {
			has = "its cant list has " + strings.Join(names, ", ") + ", and " + has
		}
		check.errorf(e.Sel.Pos(), "%s has no tag %s: %s", name, e.Sel.Name, has)
	}
	x.mode = invalid
	x.expr = e
	return true
}

// tagMember checks "t.Name" and "t.Func" for a value t of the type tag
// (SPEC §9.3): the name of the tag, and the function it belongs to as a
// route names it. It reports whether sel is one of the two.
func (check *Checker) tagMember(x *operand, sel string) bool {
	if sel != "Name" && sel != "Func" {
		return false
	}
	x.mode = value
	x.typ = Typ[String]
	return true
}
