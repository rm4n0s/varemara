package types

import (
	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/source"
)

// Constraints (SPEC §5.3): what a type argument must be. For now a
// constraint is any, comparable, or an interface with methods; a list of
// types comes with step 6.2.

// constraintType checks e, the constraint of a type parameter, with the
// type arguments in place, and returns the interface that it is, or nil
// after a diagnostic. A list of types written as the constraint itself,
// "[T ~int | ~float64]", is the interface with that list.
func (check *Checker) constraintType(e ast.Expr) Type {
	if e == nil {
		return nil
	}
	if isUnion(e) {
		return &Interface{unions: [][]*term{check.union(e)}, implicit: true}
	}
	t := check.typ(e)
	if !isValid(t) {
		return nil
	}
	if _, ok := t.Underlying().(*Interface); !ok {
		// "[T int]": the list of the one type.
		return &Interface{unions: [][]*term{{{typ: t}}}, implicit: true}
	}
	return t
}

// satisfies reports whether the type argument targ can stand for a type
// parameter with the constraint given, and says at pos why not.
//
// Inside the signature of a method, a constraint with methods is compared
// later, when every method of the package has its signature: the type
// argument may have the very method that is being declared. The answer
// is then true, and what is wrong is still said at pos.
func (check *Checker) satisfies(pos source.Pos, targ, constraint Type) bool {
	if iface, _ := constraint.Underlying().(*Interface); iface != nil && check.declaringMethod() && len(iface.methodSet()) > 0 {
		check.later(func() {
			if cause := check.unsatisfied(targ, constraint); cause != "" {
				check.errorf(pos, "%s", cause)
			}
		})
		return true
	}
	cause := check.unsatisfied(targ, constraint)
	if cause != "" {
		check.errorf(pos, "%s", cause)
	}
	return cause == ""
}

// unsatisfied returns why the type argument targ cannot stand for a type
// parameter with the constraint given, or "" when it can.
func (check *Checker) unsatisfied(targ, constraint Type) string {
	iface, _ := constraint.Underlying().(*Interface)
	if iface == nil {
		return ""
	}
	if needsComparable(iface, nil) && !Comparable(targ) {
		return check.sprintf("%s does not satisfy comparable (%s)", targ, check.incomparableCause(targ))
	}
	for _, terms := range allUnions(iface, nil, nil) {
		if !check.inUnion(targ, terms) {
			return check.sprintf("%s does not satisfy %s (%s)", targ, constraint, check.notInUnion(targ, terms))
		}
	}
	check.resolveMethods()
	if cause := missingMethod(targ, iface, check.qualifier); cause != "" {
		return check.sprintf("%s does not satisfy %s (%s)", targ, constraint, cause)
	}
	return ""
}

// needsComparable reports whether the interface is comparable or has it
// among the interfaces written in it.
func needsComparable(i *Interface, seen []*Interface) bool {
	if i.comparable {
		return true
	}
	for _, s := range seen {
		if s == i {
			return false
		}
	}
	seen = append(seen, i)
	for _, e := range i.embeddeds {
		if inner, ok := e.Underlying().(*Interface); ok && needsComparable(inner, seen) {
			return true
		}
	}
	return false
}
