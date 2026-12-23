package lower

import (
	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/types"
)

// minMax lowers a call of min or max of values that are no constants: one
// variable that starts as the first argument and takes each of the others
// when that one is smaller, or larger (SPEC §4.4).
func (l *lowerer) minMax(e *ast.CallExpr, isMax bool) Expr {
	t := l.typeOf(e)
	var args []Expr
	if _, several := l.typeOf(e.Args[0]).(*types.Tuple); several {
		args = l.callResults(e.Args[0])
	} else {
		args = l.operands(e.Args, nil)
	}
	name := "min"
	if isMax {
		name = "max"
	}
	result := l.newLocal(name, args[0].Type())
	r := &LocalRef{Local: result}
	l.assign(r, args[0])
	for _, arg := range args[1:] {
		y := l.reuse(arg)
		x := Expr(&Load{X: r})
		// Whether y is below x for min, above it for max.
		a, b := y, x
		if isMax {
			a, b = x, y
		}
		if _, isFloat := x.Type().(*Float); isFloat {
			l.floatMinMax(r, y, a, b, isMax)
			continue
		}
		cond := l.compare(Lt, a, b, t)
		l.emit(&If{At: l.pos, Cond: cond, Then: []Stmt{&Assign{At: l.pos, Dst: r, Src: y}}})
	}
	result.Temp = true // not assigned again
	return &Load{X: r}
}

// floatMinMax puts into r the smaller, or the larger, of r and y, two
// floats; "a < b" says that y is the one. With a NaN on either side the
// result is a NaN, and of the two zeros min takes the negative one and
// max the positive one, which "<" does not tell apart.
func (l *lowerer) floatMinMax(r *LocalRef, y, a, b Expr, isMax bool) {
	x := Expr(&Load{X: r})
	// The sum of two zeros is negative only when both are: the larger one.
	// The smaller one is the same with the signs turned.
	zeros := Expr(&Binary{Op: Add, X: x, Y: y})
	if !isMax {
		zeros = &Unary{Op: Neg, X: &Binary{Op: Add, X: &Unary{Op: Neg, X: x}, Y: &Unary{Op: Neg, X: y}}}
	}
	set := func(v Expr) []Stmt { return []Stmt{&Assign{At: l.pos, Dst: r, Src: v}} }
	// Neither is below the other: they are equal, which matters for two
	// zeros only, or one of them is a NaN, and then so is their sum.
	neither := []Stmt{&If{
		At:   l.pos,
		Cond: &Binary{Op: Eq, X: x, Y: y},
		Then: []Stmt{&If{At: l.pos, Cond: &Binary{Op: Eq, X: x, Y: zero(x.Type())}, Then: set(zeros)}},
		Else: set(&Binary{Op: Add, X: x, Y: y}),
	}}
	l.emit(&If{
		At:   l.pos,
		Cond: &Binary{Op: Lt, X: a, Y: b},
		Then: set(y),
		Else: []Stmt{&If{At: l.pos, Cond: &Unary{Op: Not, X: &Binary{Op: Lt, X: b, Y: a}}, Then: neither}},
	})
}

// clearCall lowers "clear(x)": the runtime takes the keys out of a map, and
// the memory of the elements of a slice or of a dynamic array is zeroed,
// which is the zero value of every type (SPEC §21).
func (l *lowerer) clearCall(e *ast.CallExpr) {
	arg := e.Args[0]
	if mt := l.mapOf(arg); mt != nil {
		m := l.expr(arg)
		l.callRuntime(l.runtimeFunc("mapClear", nil, RawPtr, RawPtr), l.mapTypeAddr(mt), m)
		return
	}
	elem := viewElem(l.typeOf(arg))
	// A deferred clear of a dynamic array in a variable has its place from
	// the defer statement (defer.go).
	view, deferred := l.replayPlace[unparen(arg)]
	if !deferred {
		view = l.asPlace(l.expr(arg))
	}
	size := &Const{Typ: l.UintType, Bits: uint64(l.SizeOf(l.typ(elem)))}
	n := l.toUint(&Load{X: &FieldOf{X: view, Index: 1}})
	l.callRuntime(l.runtimeFunc("memZero", nil, RawPtr, l.UintType),
		&Load{X: &FieldOf{X: view, Index: 0}},
		&Binary{Op: Mul, X: n, Y: size})
}
