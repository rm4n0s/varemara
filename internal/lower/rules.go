package lower

import (
	"math"

	"github.com/rm4n0s/varemara/internal/rewrite"
)

// The places where the lowering asks the table of the rewrite rules (SPEC §22.6,
// docs/qualification/REWRITES.md): a check that a constant makes pointless is
// left out, and so is an operation with a constant that does nothing.

// RuleType returns the type that values of the type t have in the rules: a
// pointer is a number of 64 bits. For a struct, an array and a vector it is a
// type that no rule holds for.
func RuleType(t Type) rewrite.Type {
	switch t := t.(type) {
	case *Int:
		if t.Signed {
			return rewrite.Type{Kind: rewrite.Signed, Bits: uint8(t.Bits)}
		}
		return rewrite.Type{Kind: rewrite.Unsigned, Bits: uint8(t.Bits)}
	case *Float:
		return rewrite.Type{Kind: rewrite.Float, Bits: uint8(t.Bits)}
	case *Bool:
		return rewrite.Type{Kind: rewrite.Truth, Bits: 1}
	case *Ptr, *FuncPtr:
		return rewrite.Address
	}
	return rewrite.Type{}
}

// ruleOps are the comparisons as the rules name them.
var ruleOps = [...]rewrite.Op{Eq: rewrite.Eq, Ne: rewrite.Ne, Lt: rewrite.Lt, Le: rewrite.Le, Gt: rewrite.Gt, Ge: rewrite.Ge}

// Rule returns a comparison as the rules name it, and 0 for any other operation.
func (o Op) Rule() rewrite.Op {
	if o.IsComparison() {
		return ruleOps[o]
	}
	return 0
}

// folds returns the result of the comparison of two constants of the type t.
func (l *lowerer) folds(op Op, t Type, x, y uint64) (result, ok bool) {
	d, ok := l.opts.Rules.Apply(rewrite.FoldCompare, rewrite.Variant{T: RuleType(t), Cmp: op.Rule()}, x, y)
	return d != 0, ok
}

// neverAbove reports whether x is above no limit, as a number without a sign: it
// is the constant 0. ("x > limit" is "limit < x".)
func (l *lowerer) neverAbove(x Expr) bool {
	c, ok := x.(*Const)
	if !ok {
		return false
	}
	if _, ok := l.opts.Rules.Apply(rewrite.CompareMirrored, rewrite.Variant{T: rewrite.Address, Cmp: rewrite.Gt}, 0, 0); !ok {
		return false
	}
	above, ok := l.opts.Rules.Apply(rewrite.OrderBeyondLimits, rewrite.Variant{T: rewrite.Address, From: rewrite.Address, Cmp: rewrite.Lt}, c.Bits, 0)
	return ok && above == 0
}

// atStart reports whether the element with the index i stands where the first one
// does, so that nothing is added to the address.
func (l *lowerer) atStart(i Expr) bool {
	c, ok := i.(*Const)
	if ok {
		_, ok = l.opts.Rules.Apply(rewrite.OffsetZero, rewrite.Variant{T: rewrite.Address}, c.Bits, 0)
	}
	return ok
}

// convertConst returns the constant c as one of the type t, when both are
// integers.
func (l *lowerer) convertConst(t Type, c *Const) (*Const, bool) {
	d, ok := l.opts.Rules.Apply(rewrite.FoldConvert, rewrite.Variant{T: RuleType(t), From: RuleType(c.Typ)}, c.Bits, 0)
	return &Const{Typ: t, Bits: d}, ok
}

// toInt returns x as an int.
func (l *lowerer) toInt(x Expr) Expr { return l.toWord(l.IntType, x) }

// toUint returns the integer x as a uint: the same bits for an int, and
// the same value for a smaller type without a sign.
func (l *lowerer) toUint(x Expr) Expr { return l.toWord(l.UintType, x) }

// toWord returns the integer x as one of the integer type t.
func (l *lowerer) toWord(t Type, x Expr) Expr {
	if Same(x.Type(), t) {
		return x
	}
	if c, ok := x.(*Const); ok {
		if c, ok := l.convertConst(t, c); ok {
			return c
		}
	}
	return &Convert{To: t, X: x}
}

// asBound returns the integer x, an index, a bound or a length that the program
// gives, as an int. A number that no int holds, which only a type wider than int
// has (an int64 where an int has 32 bits), becomes the smallest int: every check
// of the lowering and of the runtime refuses that one, as it refuses the number.
// shown is what the message of a panic shows then, and nil when that is n.
func (l *lowerer) asBound(x Expr) (n, shown Expr) {
	t, ok := x.Type().(*Int)
	word := int(l.Word()) * 8
	if _, known := x.(*Const); known || !ok || t.Bits < word || t.Bits == word && (t.Signed || word == 64) {
		return l.toInt(x), nil
	}
	x = l.reuse(x)
	shown = l.toWord(Int64Type, x)
	if t.Bits == word {
		return l.toInt(x), shown // a large one is a negative int
	}
	local := l.newLocal("t", l.IntType)
	place := &LocalRef{Local: local}
	l.assign(place, l.toInt(x))
	l.emit(&If{
		At:   l.pos,
		Cond: &Binary{Op: Gt, X: l.toWord(Uint64Type, x), Y: &Const{Typ: Uint64Type, Bits: math.MaxInt32}},
		Then: []Stmt{&Assign{At: l.pos, Dst: place, Src: l.intConst(math.MinInt32)}},
	})
	local.Temp = true // not assigned again
	return &Load{X: place}, shown
}

// length returns the integer x, a length that the program gives to make, as an
// int to use several times (asBound).
func (l *lowerer) length(x Expr) Expr {
	n, _ := l.asBound(x)
	return l.reuse(n)
}

// orShown returns what the message of a panic shows of n, given what asBound said.
func orShown(n, shown Expr) Expr {
	if shown != nil {
		return shown
	}
	return n
}

// countType returns the type that the count of a shift has, for one of the type
// t: a uint, or a uint64 for a count that a uint does not hold.
func (l *lowerer) countType(t Type) Type {
	if t, ok := t.(*Int); ok && t.Bits == 64 {
		return Uint64Type
	}
	return l.UintType
}

// sub returns x - y for two ints.
func (l *lowerer) sub(x, y Expr) Expr {
	v := rewrite.Variant{T: RuleType(l.IntType)}
	cx, okx := x.(*Const)
	cy, oky := y.(*Const)
	if okx && oky {
		if d, ok := l.opts.Rules.Apply(rewrite.FoldSubtract, v, cx.Bits, cy.Bits); ok {
			return l.intConst(int64(d))
		}
	}
	if oky {
		if _, ok := l.opts.Rules.Apply(rewrite.SubtractZero, v, cy.Bits, 0); ok {
			return x
		}
	}
	return &Binary{Op: Sub, X: x, Y: y}
}

// shiftConst returns "x op c", a shift by a constant, without the check of the
// count, and without the care for a count of the width or more when it is
// smaller. The result is nil when a rule that it takes does not apply: then the
// shift is one like any other.
func (l *lowerer) shiftConst(op Op, x Expr, c *Const) Expr {
	if t, ok := c.Typ.(*Int); ok && t.Signed {
		if negative, ok := l.folds(Lt, c.Typ, c.Bits, 0); negative || !ok {
			return nil
		}
	}
	count, ok := l.convertConst(l.countType(c.Typ), c)
	if !ok {
		return nil
	}
	rule := rewrite.ShiftLeftPlain
	if op == Shr {
		rule = rewrite.ShiftRightPlain
	}
	_, below := l.opts.Rules.Apply(rule, rewrite.Variant{T: RuleType(x.Type())}, count.Bits, 0)
	return &Binary{Op: op, X: x, Y: count, Wide: !below}
}
