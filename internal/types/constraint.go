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
	if unfinished(t, nil) {
		return t // what it is, an interface or not, is looked at later (satisfies)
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
// is then true, and what is wrong is still said at pos. The same holds for a
// constraint that is still being declared: an interface may have a method
// whose signature names an instance of a type that the interface constrains
// ("type Linker interface { Link(next *Chain[*Node]) }" with "type Chain[T
// Linker] struct").
func (check *Checker) satisfies(pos source.Pos, targ, constraint Type) bool {
	inst := check.inst
	compare := func() {
		check.inInstance(inst, func() {
			if cause := check.unsatisfied(targ, constraint); cause != "" {
				check.errorf(pos, "%s", cause)
			}
		})
	}
	if unfinished(constraint, nil) {
		// Behind what waits already: the lists of types of an interface
		// are sorted out then too (interfaceType).
		check.later(func() { check.later(compare) })
		return true
	}
	if iface, _ := constraint.Underlying().(*Interface); iface != nil && check.declaringMethod() && len(iface.methodSet()) > 0 {
		check.later(compare)
		return true
	}
	cause := check.unsatisfied(targ, constraint)
	if cause != "" {
		check.errorf(pos, "%s", cause)
	}
	return cause == ""
}

// unfinished reports whether the type t is one that is being declared, or an
// interface that is made of one: what satisfies it is known when the
// declarations of the package are resolved.
func unfinished(t Type, seen []Type) bool {
	for _, s := range seen {
		if s == t {
			return false
		}
	}
	seen = append(seen, t)
	switch t := t.(type) {
	case *Named:
		if t.underlying != nil {
			return unfinished(t.underlying, seen)
		}
		return t.rhs == nil || unfinished(t.rhs, seen)
	case *Interface:
		for _, e := range t.embeddeds {
			if unfinished(e, seen) {
				return true
			}
		}
		for _, u := range t.unions {
			for _, tm := range u {
				if unfinished(tm.typ, seen) {
					return true
				}
			}
		}
	}
	return false
}

// unsatisfied returns why the type argument targ cannot stand for a type
// parameter with the constraint given, or "" when it can.
func (check *Checker) unsatisfied(targ, constraint Type) string {
	iface, _ := constraint.Underlying().(*Interface)
	if iface == nil {
		if !isValid(constraint.Underlying()) {
			return "" // reported where it is declared
		}
		// "[T S]" with a type S that was being declared: the list of the one type.
		iface = &Interface{unions: [][]*term{{{typ: constraint}}}, implicit: true}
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
