package lower

import (
	"strconv"
	"strings"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/token"
)

// MC/DC (-covermode mcdc, SPEC §22.3, step 27.10). A condition is an operand
// of && or || that has none of the two in it; a decision without them has one,
// itself. For a decision of two to six conditions the program keeps a word of
// 64 bits, a counter of the kind CoverMCDC: a bit for each way through the
// decision, which is the conditions that were evaluated with their values.
// Evaluating the decision sets the bit of the way taken, by an atomic or. The
// ways are listed in the order in which the conditions are evaluated from left
// to right, at every condition the way with false before the way with true,
// and the way at place i of the list has the bit i: six conditions never give
// more than 64 ways. The list, with the places of the conditions, is the text
// of the counter in the table (CoverPos.Text), from where the runtime writes it
// into the profile, so that "varemara cover" reads it and does not work it out
// again. A decision of one condition has no word: its two counters say whether
// its condition is covered. A decision of more than six conditions is not
// measured: it has a counter of the kind CoverMCDC that is never set, whose
// text has its conditions and "-" for the ways.

// MaxConditions is the most conditions that a decision with a word has: the coverage
// of the conditions of a larger one is not measured.
const MaxConditions = 6

// Conditions returns the conditions of the decision e, from left to right: e alone
// when it has no && and no ||.
func Conditions(e ast.Expr) []ast.Expr {
	switch x := unparen(e).(type) {
	case *ast.BinaryExpr:
		if x.Op == token.LAnd || x.Op == token.LOr {
			return append(Conditions(x.X), Conditions(x.Y)...)
		}
	case *ast.UnaryExpr:
		if x.Op == token.Not && hasLogical(x.X) {
			return Conditions(x.X)
		}
	}
	return []ast.Expr{e}
}

// hasLogical reports whether e is an && or an || behind parentheses and !.
func hasLogical(e ast.Expr) bool {
	switch x := unparen(e).(type) {
	case *ast.BinaryExpr:
		return x.Op == token.LAnd || x.Op == token.LOr
	case *ast.UnaryExpr:
		return x.Op == token.Not && hasLogical(x.X)
	}
	return false
}

// An mcdcStep is one condition that a way evaluated, and its value.
type mcdcStep struct {
	cond  int
	value bool
}

// An mcdcWay is a way through a decision: the conditions that it evaluated in
// their order, and the result.
type mcdcWay struct {
	steps  []mcdcStep
	result bool
}

// mcdcWays lists the ways through e, whose conditions have the numbers of
// index, in the order of the word: from left to right, false before true.
func mcdcWays(e ast.Expr, index map[ast.Expr]int) []mcdcWay {
	switch x := unparen(e).(type) {
	case *ast.BinaryExpr:
		if x.Op == token.LAnd || x.Op == token.LOr {
			var ways []mcdcWay
			decides := x.Op == token.LOr // the value of X that ends the evaluation
			for _, a := range mcdcWays(x.X, index) {
				if a.result == decides {
					ways = append(ways, a)
					continue
				}
				for _, b := range mcdcWays(x.Y, index) {
					steps := append(append([]mcdcStep{}, a.steps...), b.steps...)
					ways = append(ways, mcdcWay{steps: steps, result: b.result})
				}
			}
			return ways
		}
	case *ast.UnaryExpr:
		if x.Op == token.Not && hasLogical(x.X) {
			ways := mcdcWays(x.X, index)
			for i := range ways {
				ways[i].result = !ways[i].result
			}
			return ways
		}
	}
	i := index[e]
	return []mcdcWay{{steps: []mcdcStep{{i, false}}, result: false}, {steps: []mcdcStep{{i, true}}, result: true}}
}

// mcdcWeights returns, for each condition, how far the number of the way moves
// when the condition is true: the number of ways that, with what was evaluated
// before it, go on from it being false. That number does not depend on what
// was evaluated before: what is evaluated after a condition depends only on
// the condition and its value. The number of the way taken is the sum over the
// conditions that were true.
func mcdcWeights(ways []mcdcWay, n int) []int {
	weights := make([]int, n)
	for _, w := range ways {
		for k, s := range w.steps {
			if s.value {
				continue
			}
			count := 0
			for _, v := range ways {
				if len(v.steps) > k && sameSteps(v.steps[:k+1], w.steps[:k+1]) {
					count++
				}
			}
			weights[s.cond] = count
		}
	}
	return weights
}

// sameSteps reports whether two lists of steps are the same.
func sameSteps(a, b []mcdcStep) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// mcdcText is the text of the counter of a decision: the places of its
// conditions, "<line>.<col>,<line>.<col>" separated by ";", a space, and its
// ways separated by ";", each the value of every condition ("T", "F", or "-"
// when it was not evaluated), ":" and the result; or "-" for a decision that
// is not measured.
func (l *lowerer) mcdcText(leaves []ast.Expr, ways []mcdcWay) string {
	var conds []string
	for _, c := range leaves {
		a, b := l.set.Position(c.Pos()), l.set.Position(c.End())
		conds = append(conds, strconv.Itoa(a.Line)+"."+strconv.Itoa(a.Col)+","+strconv.Itoa(b.Line)+"."+strconv.Itoa(b.Col))
	}
	if ways == nil {
		return strings.Join(conds, ";") + " -"
	}
	var list []string
	for _, w := range ways {
		values := []byte(strings.Repeat("-", len(leaves)))
		for _, s := range w.steps {
			values[s.cond] = "FT"[boolBits(s.value)]
		}
		list = append(list, string(values)+":"+string("FT"[boolBits(w.result)]))
	}
	return strings.Join(conds, ";") + " " + strings.Join(list, ";")
}

// An mcdcDecision is a decision whose ways are being recorded while it is
// lowered: the weight of each of its conditions, and the variable with the bit
// of the way taken so far.
type mcdcDecision struct {
	index   map[ast.Expr]int
	weights []int
	bit     *Local
}

// mcdcCondition lowers the decision e of a program in the mode mcdc, with the
// counter of its word when it has two to six conditions, and returns its
// value, which decision then counts. ok is false when the program is in
// another mode or the file is not counted: the caller lowers e as it would.
func (l *lowerer) mcdcCondition(e ast.Expr) (cond Expr, ok bool) {
	if !l.mcdcOn() {
		return nil, false
	}
	pos, counted := l.coverPlace(e.Pos(), e.End())
	if !counted {
		return nil, false
	}
	leaves := Conditions(e)
	if len(leaves) == 1 {
		return nil, false
	}
	pos.Kind = CoverMCDC
	index := map[ast.Expr]int{}
	for i, c := range leaves {
		index[c] = i
	}
	if len(leaves) > MaxConditions {
		pos.Text = l.mcdcText(leaves, nil)
		l.addCounter(pos)
		return nil, false
	}
	ways := mcdcWays(e, index)
	pos.Text = l.mcdcText(leaves, ways)
	id := l.addCounter(pos)
	d := &mcdcDecision{index: index, weights: mcdcWeights(ways, len(leaves)), bit: l.newLocal("way", Uint64Type)}
	bit := &LocalRef{Local: d.bit}
	l.assign(bit, &Const{Typ: Uint64Type, Bits: 1})
	l.inDecision++
	cond = l.mcdcExpr(e, d)
	l.inDecision--
	at := l.pos
	l.emit(l.counterStmt(at, id, AtomicOr, &Load{X: bit}))
	return cond, true
}

// mcdcExpr lowers e, a part of a decision whose ways are recorded: an && or
// an || as shortCircuit does, and a condition into a variable, after which a
// true moves the bit of the way by the weight of the condition.
func (l *lowerer) mcdcExpr(e ast.Expr, d *mcdcDecision) Expr {
	switch x := unparen(e).(type) {
	case *ast.BinaryExpr:
		if x.Op == token.LAnd || x.Op == token.LOr {
			result := l.newLocal("t", BoolType)
			place := &LocalRef{Local: result}
			l.assign(place, l.mcdcExpr(x.X, d))
			cond := Expr(&Load{X: place})
			if x.Op == token.LOr {
				cond = &Unary{Op: Not, X: cond}
			}
			pos := l.pos
			then := l.block(func() {
				l.assign(place, l.mcdcExpr(x.Y, d))
			})
			l.emit(&If{At: pos, Cond: cond, Then: then})
			result.Temp = true
			return &Load{X: place}
		}
	case *ast.UnaryExpr:
		if x.Op == token.Not && hasLogical(x.X) {
			return &Unary{Op: Not, X: l.mcdcExpr(x.X, d)}
		}
	}
	i := d.index[e]
	v := l.newLocal("c", BoolType)
	ref := &LocalRef{Local: v}
	l.assign(ref, l.expr(e))
	v.Temp = true
	bit := &LocalRef{Local: d.bit}
	// The bit moves by the weight: it is multiplied by 2 to its power.
	l.emit(&If{At: l.pos, Cond: &Load{X: ref}, Then: []Stmt{
		&Assign{At: l.pos, Dst: bit, Src: &Binary{Op: Mul, X: &Load{X: bit}, Y: &Const{Typ: Uint64Type, Bits: 1 << uint(d.weights[i])}}},
	}})
	return &Load{X: ref}
}
