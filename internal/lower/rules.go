package lower

import "github.com/rm4n0s/varemara/internal/rewrite"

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
func (l *lowerer) toInt(x Expr) Expr { return l.toWord(IntType, x) }

// toUint returns the integer x as a uint: the same bits for an int, and
// the same value for a smaller type without a sign.
func (l *lowerer) toUint(x Expr) Expr { return l.toWord(UintType, x) }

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

// sub returns x - y for two ints.
func (l *lowerer) sub(x, y Expr) Expr {
	v := rewrite.Variant{T: RuleType(IntType)}
	cx, okx := x.(*Const)
	cy, oky := y.(*Const)
	if okx && oky {
		if d, ok := l.opts.Rules.Apply(rewrite.FoldSubtract, v, cx.Bits, cy.Bits); ok {
			return intConst(int64(d))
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
	count, ok := l.convertConst(UintType, c)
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
