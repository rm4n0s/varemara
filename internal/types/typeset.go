package types

import (
	"strings"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/token"
)

// Lists of types in an interface (SPEC §5.3): "int | int64" and
// "~int | ~float64". Such an interface says which types may stand for a
// type parameter; it is a constraint only, and no value has it as its
// type. A type is in a list when one of the terms is that type, or, for a
// term with "~", the type that it is made of.

// A term is one type of a list: T or ~T.
type term struct {
	tilde bool
	typ   Type
}

// isUnion reports whether e is written as a list of types: with "|" or
// with "~".
func isUnion(e ast.Expr) bool {
	switch x := e.(type) {
	case *ast.BinaryExpr:
		return x.Op == token.Or
	case *ast.UnaryExpr:
		return x.Op == token.Tilde
	}
	return false
}

// union checks e, an element of an interface or a constraint that is a
// list of types, and returns its terms.
func (check *Checker) union(e ast.Expr) []*term {
	var terms []*term
	var parts []ast.Expr
	var split func(e ast.Expr)
	split = func(e ast.Expr) {
		if b, ok := e.(*ast.BinaryExpr); ok && b.Op == token.Or {
			split(b.X)
			split(b.Y)
			return
		}
		parts = append(parts, e)
	}
	split(e)

	for _, part := range parts {
		t := &term{}
		typeExpr := part
		if u, ok := part.(*ast.UnaryExpr); ok && u.Op == token.Tilde {
			t.tilde = true
			typeExpr = u.X
		}
		t.typ = check.typ(typeExpr)
		terms = append(terms, t)
		pos := typeExpr.Pos()
		single := len(parts) == 1
		check.later(func() {
			if !isValid(t.typ) {
				return
			}
			iface, isIface := t.typ.Underlying().(*Interface)
			switch {
			case t.tilde && isIface:
				check.errorf(pos, "invalid use of ~ (%s is an interface)", t.typ)
			case t.tilde && !Identical(t.typ, t.typ.Underlying()):
				check.errorf(pos, "invalid use of ~ (the underlying type of %s is %s)", t.typ, t.typ.Underlying())
			case isIface && !single && iface.comparable:
				check.errorf(pos, "cannot use comparable in a list of types")
			case isIface && !single && len(iface.allMethods()) > 0:
				check.errorf(pos, "cannot use %s in a list of types (%s has methods)", t.typ, t.typ)
			}
		})
	}
	return terms
}

// constraintOnly reports whether the interface is one that only a type
// parameter can have: comparable, or one with a list of types, itself or
// in an interface written in it.
func constraintOnly(i *Interface) bool {
	return needsComparable(i, nil) || len(allUnions(i, nil, nil)) > 0
}

// allUnions returns the lists of types of the interface and of the
// interfaces written in it: a type must be in every one of them.
func allUnions(i *Interface, seen []*Interface, list [][]*term) [][]*term {
	for _, s := range seen {
		if s == i {
			return list
		}
	}
	seen = append(seen, i)
	list = append(list, i.unions...)
	for _, e := range i.embeddeds {
		if inner, ok := e.Underlying().(*Interface); ok {
			list = allUnions(inner, seen, list)
		}
	}
	return list
}

// inUnion reports whether the type t is in the list of types.
func (check *Checker) inUnion(t Type, terms []*term) bool {
	for _, tm := range terms {
		if !isValid(tm.typ) {
			return true // reported where the list is written
		}
		if _, isIface := tm.typ.Underlying().(*Interface); isIface {
			if check.unsatisfied(t, tm.typ) == "" {
				return true
			}
			continue
		}
		if Identical(t, tm.typ) || tm.tilde && Identical(t.Underlying(), tm.typ) {
			return true
		}
	}
	return false
}

// notInUnion says why the type t is not in the list of types: which the
// list is, or that a "~" seems to be missing.
func (check *Checker) notInUnion(t Type, terms []*term) string {
	for _, tm := range terms {
		if !tm.tilde && isValid(tm.typ) && Identical(t.Underlying(), tm.typ) {
			return check.sprintf("possibly missing ~ for %s in %s", tm.typ, unionString(terms, check.qualifier))
		}
	}
	return check.sprintf("%s missing in %s", t, unionString(terms, check.qualifier))
}

// unionString writes a list of types as the source writes it.
func unionString(terms []*term, qf Qualifier) string {
	var b strings.Builder
	writeUnion(&b, terms, qf, nil)
	return b.String()
}

func writeUnion(b *strings.Builder, terms []*term, qf Qualifier, visited []Type) {
	for i, tm := range terms {
		if i > 0 {
			b.WriteString(" | ")
		}
		if tm.tilde {
			b.WriteByte('~')
		}
		writeType(b, tm.typ, qf, visited)
	}
}
