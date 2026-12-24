package amd64

import (
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/native/walk"
)

// What the generators of all processors share (package walk), under the names of
// this one.

type (
	// Symbols is walk.Symbols.
	Symbols = walk.Symbols
	// Notes is walk.Notes.
	Notes = walk.Notes

	class = walk.Class
)

const (
	// FeaturesFunc is walk.FeaturesFunc.
	FeaturesFunc = walk.FeaturesFunc
	// TagNativeNotYet is walk.TagNativeNotYet.
	TagNativeNotYet = walk.TagNativeNotYet

	classNone  = walk.ClassNone
	classInt   = walk.ClassInt   // in rax
	classFloat = walk.ClassFloat // in xmm0
	classMem   = walk.ClassMem

	farthest = walk.Farthest
)

func classOf(t lower.Type) class      { return walk.ClassOf(t) }
func signed(t lower.Type) bool        { return walk.Signed(t) }
func constant(c *lower.Const) int64   { return walk.Constant(c) }
func keeps(from, to lower.Type) bool  { return walk.Keeps(from, to) }
func floatBits(c *lower.Const) int64  { return walk.FloatBits(c) }
func isNear(p lower.Place) bool       { return walk.IsNear(p) }
func root(p lower.Place) *lower.Local { return walk.Root(p) }
