package amd64

import (
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/rewrite"
)

// The places of the generator that ask the table of the rewrite rules (SPEC
// §22.6, docs/qualification/REWRITES.md). Where a rule does not apply, the code is
// the one that the operation has for any operands, so a table that is off makes
// slower programs that do the same.

// The variants of the rules about addresses and about conditions.
var (
	address   = rewrite.Variant{T: rewrite.Address}
	condition = rewrite.Variant{T: rewrite.Type{Kind: rewrite.Truth, Bits: 1}}
)

// applies asks for a rule without a constant.
func (g *Gen) applies(r *rewrite.Rule, v rewrite.Variant) bool {
	_, ok := g.Rules.Apply(r, v, 0, 0)
	return ok
}

// ruled asks for a rule about an operation on the type t with the constant c,
// and returns the constant that the rule works out.
func (g *Gen) ruled(r *rewrite.Rule, t lower.Type, c uint64) (uint64, bool) {
	return g.Rules.Apply(r, rewrite.Variant{T: lower.RuleType(t)}, c, 0)
}

// distance returns how many bytes the element with the index in e lies behind
// the first one, for an index that is a constant.
func (g *Gen) distance(e lower.Expr, size int64) (int64, bool) {
	c, ok := e.(*lower.Const)
	if !ok {
		return 0, false
	}
	if _, ok := g.Rules.Apply(rewrite.OffsetZero, address, c.Bits, uint64(size)); ok {
		return 0, true
	}
	d, ok := g.Rules.Apply(rewrite.FoldOffset, address, uint64(constant(c)), uint64(size))
	return int64(d), ok
}

// shiftRight and shiftLeft shift all of r by a constant that is below 64, a rule
// says how far.
func (g *Gen) shiftRight(r Reg, by uint64) {
	if _, ok := g.Rules.Apply(rewrite.ShiftRightZero, address, by, 0); !ok {
		g.Buf.ShiftI(SHR, W64, r, uint8(by))
	}
}

func (g *Gen) shiftLeft(r Reg, by uint64) {
	if _, ok := g.Rules.Apply(rewrite.ShiftLeftZero, address, by, 0); !ok {
		g.Buf.ShiftI(SHL, W64, r, uint8(by))
	}
}
