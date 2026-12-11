package types

import (
	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/source"
)

// Outcomes (SPEC §10). "grow Tag(key: value, ...)" adds a leaf to the
// tree that context.fate holds, with one of the outcomes of the function
// it stands in: a tag of its grows list. The tree is a type of the
// package destiny of the standard library, which a package that grows
// or names context.fate has without importing it (the builder sees to
// that).

// DestinyPath is the import path of the package destiny, which has the
// type of the tree that context.fate points to.
const DestinyPath = "destiny"

// growStmt checks a grow statement.
func (check *Checker) growStmt(s *ast.GrowStmt) {
	call := s.Call
	if call == nil {
		return // the parser said what is wrong
	}
	sig := check.sig
	var tag *TagName
	outcomes := 0
	if sig != nil {
		for _, t := range sig.own {
			if !t.outcome {
				if t.name == call.Tag.Name {
					check.errorf(call.Tag.Pos(), "grow: %s is in the cant list of %s: grow adds an outcome, a tag of the grows list", call.Tag.Name, check.funcName())
					check.recordUse(call.Tag, t)
					outcomes = -1
					break
				}
				continue
			}
			outcomes++
			if t.name == call.Tag.Name {
				tag = t
			}
		}
	}
	switch {
	case tag != nil:
		tag.failed = true
		check.recordUse(call.Tag, tag)
	case outcomes < 0:
	case outcomes == 0:
		check.errorf(call.Tag.Pos(), "grow: %s is not in a grows list: the function that grows an outcome declares it, func f() grows %s (SPEC §10.1)", call.Tag.Name, call.Tag.Name)
	default:
		check.errorf(call.Tag.Pos(), "grow: %s is not in the grows list of %s", call.Tag.Name, check.funcName())
	}
	check.metaPairs(call.Pairs)
}

// fateType returns the type of context.fate: a pointer to the type Tree
// of the package destiny. It returns nil, after a diagnostic at pos, for
// a package that was checked without that package.
func (check *Checker) fateType(pos source.Pos) Type {
	pkg := check.conf.Imports[DestinyPath]
	if check.pkg.path == DestinyPath {
		pkg = check.pkg
	}
	var obj *TypeName
	if pkg != nil {
		obj, _ = pkg.scope.Lookup("Tree").(*TypeName)
	}
	if obj == nil {
		check.errorf(pos, "context.fate needs the package %s of the standard library, which this package is checked without", DestinyPath)
		return nil
	}
	if obj.typ == nil || obj.color() != black {
		check.objDecl(obj) // the package destiny itself, before the type is resolved
	}
	if obj.typ == nil || !isValid(obj.typ) {
		return nil
	}
	check.addDeclDep(obj)
	return &Pointer{base: obj.typ}
}
