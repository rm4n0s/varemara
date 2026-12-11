package lower

import (
	"go/constant"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/token"
	"github.com/rm4n0s/varemara/internal/types"
)

// unparen takes the parentheses off e.
func unparen(e ast.Expr) ast.Expr {
	for {
		p, ok := e.(*ast.ParenExpr)
		if !ok {
			return e
		}
		e = p.X
	}
}

// typeOf returns the type that the checker gave e.
func (l *lowerer) typeOf(e ast.Expr) types.Type {
	return l.info.TypeOf(e)
}

// isNil reports whether e is the predeclared nil.
func (l *lowerer) isNil(e ast.Expr) bool {
	return l.info.Types[unparen(e)].IsNil()
}

// zero returns the zero value of t.
func zero(t Type) Expr {
	switch t.(type) {
	case *Int, *Bool, *Ptr, *FuncPtr:
		return &Const{Typ: t}
	case *Float:
		return &Const{Typ: t}
	}
	return &Zero{Typ: t}
}

// stable reports whether the value of x stays what it is whatever the
// statements after it do: it reads no variable that can change.
func stable(x Expr) bool {
	switch x := x.(type) {
	case *Const, *Zero, *FuncAddr, *DataAddr:
		return true
	case *Load:
		switch p := x.X.(type) {
		case *LocalRef:
			return p.Local.Temp
		case *GlobalRef:
			return p.Global.ReadOnly
		}
		return false
	case *AddrOf:
		return stablePlace(x.X)
	case *Unary:
		return stable(x.X)
	case *Binary:
		return stable(x.X) && stable(x.Y)
	case *Convert:
		return stable(x.X)
	}
	return false
}

// stablePlace reports whether p names the same memory whatever the
// statements after it do.
func stablePlace(p Place) bool {
	switch p := p.(type) {
	case *LocalRef, *GlobalRef:
		return true
	case *Deref:
		return stable(p.Ptr)
	case *FieldOf:
		return stablePlace(p.X)
	case *IndexOf:
		return stablePlace(p.X) && stable(p.Index)
	}
	return false
}

// settle returns x itself when it is stable, and a temporary with its
// value otherwise.
func (l *lowerer) settle(x Expr) Expr {
	if stable(x) {
		return x
	}
	return l.temp(x)
}

// reuse returns an expression for the value of x that is cheap to write
// more than once in the statements that follow at once: x itself when it
// is a constant or a variable, and a temporary otherwise.
func (l *lowerer) reuse(x Expr) Expr {
	switch x := x.(type) {
	case *Const:
		return x
	case *Load:
		if isVariable(x.X) {
			return x
		}
	}
	return l.temp(x)
}

// isVariable reports whether p is a variable or a field of one.
func isVariable(p Place) bool {
	switch p := p.(type) {
	case *LocalRef, *GlobalRef:
		return true
	case *FieldOf:
		return isVariable(p.X)
	}
	return false
}

// settlePlace returns a place for the memory that p names now: the
// pointers and indexes that p reads are put into temporaries (SPEC §7.1:
// the parts of an assignment are evaluated from left to right, so what
// comes later must not change where the assignment goes).
func (l *lowerer) settlePlace(p Place) Place {
	switch p := p.(type) {
	case *Deref:
		return &Deref{Ptr: l.settle(p.Ptr)}
	case *FieldOf:
		return &FieldOf{X: l.settlePlace(p.X), Index: p.Index}
	case *IndexOf:
		return &IndexOf{X: l.settlePlace(p.X), Index: l.settle(p.Index)}
	}
	return p
}

// asPlace returns a place that holds the value x.
func (l *lowerer) asPlace(x Expr) Place {
	if load, ok := x.(*Load); ok {
		return load.X
	}
	local := l.newLocal("t", x.Type())
	local.Temp = true
	l.assign(&LocalRef{Local: local}, x)
	return &LocalRef{Local: local}
}

// mayCall reports whether working out e can run code that changes a
// variable: it holds a call that is no conversion, no constant and none
// of len, cap and unsafe.Add.
func (l *lowerer) mayCall(e ast.Expr) bool {
	if e == nil {
		return false
	}
	found := false
	ast.Inspect(e, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || found {
			return !found
		}
		if l.info.Types[call.Fun].IsType() {
			return true
		}
		if l.info.Types[call].Value != nil {
			return false // a constant: unsafe.Sizeof(x), len of an array
		}
		name, _ := unparen(call.Fun).(*ast.Ident)
		if q := l.qualified(call.Fun); q != nil {
			name = q
		}
		if name != nil {
			if b, ok := l.info.Uses[name].(*types.Builtin); ok {
				switch b.Name() {
				case "len", "cap", "Add":
					return true // they run nothing but their arguments
				}
			}
		}
		found = true
		return false
	})
	return found
}

func (l *lowerer) anyMayCall(list []ast.Expr) bool {
	for _, e := range list {
		if l.mayCall(e) {
			return true
		}
	}
	return false
}

// operands lowers the expressions of list from left to right (SPEC §7.1):
// a value that a later expression could change is put into a temporary
// before that expression runs. want has the type that each value is for,
// which gives a nil its type; it may be nil or shorter than list.
func (l *lowerer) operands(list []ast.Expr, want []types.Type) []Expr {
	out := make([]Expr, len(list))
	for i, e := range list {
		var x Expr
		if i < len(want) && want[i] != nil {
			x = l.value(e, want[i])
		} else {
			x = l.expr(e)
		}
		if !stable(x) && l.anyMayCall(list[i+1:]) {
			x = l.temp(x)
		}
		out[i] = x
	}
	return out
}

// value lowers e as a value of the type want: nil becomes the zero value
// of that type, and a literal whose type is left out gets it.
func (l *lowerer) value(e ast.Expr, want types.Type) Expr {
	if l.isNil(e) {
		return zero(l.typ(want))
	}
	return l.flow(l.expr(e), l.typeOf(e), want)
}

// flowResults converts the results of the call e, a call of a function
// with several results, for places of the types want.
func (l *lowerer) flowResults(values []Expr, e ast.Expr, want []types.Type) []Expr {
	tuple, ok := l.typeOf(e).(*types.Tuple)
	if !ok {
		return values
	}
	for i := range values {
		if i < len(want) && i < tuple.Len() {
			values[i] = l.flow(values[i], tuple.At(i).Type(), want[i])
		}
	}
	return values
}

// expr lowers e to a value. What e does that is more than a value (a
// call, a check that can end the program) is emitted as statements, in
// the order of the source.
func (l *lowerer) expr(e ast.Expr) Expr {
	e = unparen(e)
	tv := l.info.Types[e]
	if tv.Value != nil {
		if c, ok := constValue(l.typ(tv.Type), tv.Value); ok {
			return c
		}
		if tv.Value.Kind() == constant.String {
			return &Load{X: &GlobalRef{Global: l.stringGlobal(constant.StringVal(tv.Value))}}
		}
	}

	// "pkg.Name" is the name itself, of another package.
	if name := l.qualified(e); name != nil {
		e = name
	}

	switch e := e.(type) {
	case *ast.Ident:
		switch obj := l.info.Uses[e].(type) {
		case *types.Var:
			return &Load{X: l.varPlace(obj)}
		case *types.Nil:
			return zero(l.typ(tv.Type))
		case *types.Func:
			l.notYet(e.Pos(), "a function as a value", "4.5")
			return zero(FuncValueType)
		}

	case *ast.CompositeLit:
		return l.compositeLit(e)

	case *ast.SelectorExpr:
		if s := l.info.Selections[e]; s != nil && s.Method() != nil {
			l.notYet(e.Sel.Pos(), "a method as a value", "4.5")
			return zero(FuncValueType)
		}
		return &Load{X: l.place(e)}

	case *ast.IndexExpr, *ast.StarExpr:
		return &Load{X: l.place(e)}

	case *ast.SliceExpr:
		return l.sliceExpr(e)

	case *ast.UnaryExpr:
		return l.unary(e)

	case *ast.BinaryExpr:
		return l.binary(e)

	case *ast.CallExpr:
		results := l.call(e)
		if len(results) == 1 {
			return results[0]
		}

	case *ast.TypeAssertExpr:
		return l.typeAssert(e, false)[0]
	}

	l.bug(e.Pos(), e)
	if tv.Type != nil {
		return zero(l.typ(tv.Type))
	}
	return zero(IntType)
}

// qualified returns the identifier Name of an expression "pkg.Name" that
// names something of another package, and nil for any other expression.
func (l *lowerer) qualified(e ast.Expr) *ast.Ident {
	sel, ok := unparen(e).(*ast.SelectorExpr)
	if !ok {
		return nil
	}
	pkg, ok := unparen(sel.X).(*ast.Ident)
	if !ok {
		return nil
	}
	if _, isPkg := l.info.Uses[pkg].(*types.PkgName); !isPkg {
		return nil
	}
	return sel.Sel
}

// bug reports a piece of the program that the lowering does not know
// though the checker accepted it.
func (l *lowerer) bug(pos source.Pos, node ast.Node) {
	l.diags.Add(pos, "the compiler cannot lower this (%T): this is a mistake of the compiler, not of the program", node)
}

// varPlace returns the place of a variable.
func (l *lowerer) varPlace(v *types.Var) Place {
	if local, ok := l.vars[v]; ok {
		return &LocalRef{Local: local}
	}
	if g, ok := l.globals[v]; ok {
		return &GlobalRef{Global: g}
	}
	// A variable whose declaration was not lowered: it gets its local
	// now, so that the rest of the function still stands.
	return &LocalRef{Local: l.localFor(v)}
}

// localFor returns the local of a variable of the function, and makes it
// at the first call.
func (l *lowerer) localFor(v *types.Var) *Local {
	if local, ok := l.vars[v]; ok {
		return local
	}
	local := l.newLocal(orName(v.Name(), "v"), l.typ(v.Type()))
	l.vars[v] = local
	return local
}

// place lowers e to the place it names. An expression that names no
// memory (the result of a call, a literal) gets a temporary for its value.
func (l *lowerer) place(e ast.Expr) Place {
	e = unparen(e)
	if name := l.qualified(e); name != nil {
		e = name
	}
	switch e := e.(type) {
	case *ast.Ident:
		if v, ok := l.info.Uses[e].(*types.Var); ok {
			return l.varPlace(v)
		}
		if v, ok := l.info.Defs[e].(*types.Var); ok {
			return l.varPlace(v)
		}

	case *ast.StarExpr:
		return &Deref{Ptr: l.expr(e.X)}

	case *ast.SelectorExpr:
		sel := l.info.Selections[e]
		if sel == nil {
			break
		}
		if sel.Indirect() {
			return &FieldOf{X: &Deref{Ptr: l.expr(e.X)}, Index: sel.Index()}
		}
		return &FieldOf{X: l.place(e.X), Index: sel.Index()}

	case *ast.IndexExpr:
		return l.indexPlace(e)
	}
	return l.asPlace(l.expr(e))
}

// indexPlace lowers "x[i]" for an array, a pointer to an array and a
// slice. The index is checked first.
func (l *lowerer) indexPlace(e *ast.IndexExpr) Place {
	index := e.Indices[0]
	later := l.mayCall(index)
	switch t := l.typeOf(e.X).Underlying().(type) {
	case *types.Array:
		base := l.place(e.X)
		if later {
			base = l.settlePlace(base)
		}
		return &IndexOf{X: base, Index: l.index(index, intConst(t.Len()), t.Len())}

	case *types.Pointer:
		arr, _ := t.Elem().Underlying().(*types.Array)
		if arr == nil {
			break
		}
		ptr := l.expr(e.X)
		if later {
			ptr = l.settle(ptr)
		}
		return &IndexOf{X: &Deref{Ptr: ptr}, Index: l.index(index, intConst(arr.Len()), arr.Len())}

	case *types.Slice:
		s := l.expr(e.X)
		if later {
			s = l.settle(s)
		}
		sp := l.asPlace(s)
		i := l.index(index, &Load{X: &FieldOf{X: sp, Index: 1}}, -1)
		return l.elemPlace(&Load{X: &FieldOf{X: sp, Index: 0}}, l.typ(t.Elem()), i)
	}
	l.bug(e.Pos(), e)
	return l.asPlace(zero(l.typ(l.typeOf(e))))
}

// elemPlace returns the place of the element i behind the pointer data,
// which points to elements of the type elem.
func (l *lowerer) elemPlace(data Expr, elem Type, i Expr) Place {
	ptr := Expr(&Convert{To: &Ptr{Elem: elem}, X: data})
	if c, ok := i.(*Const); !ok || c.Bits != 0 {
		ptr = &Binary{Op: PtrAdd, X: ptr, Y: i}
	}
	return &Deref{Ptr: ptr}
}

// toInt returns x as an int.
func toInt(x Expr) Expr {
	if Same(x.Type(), IntType) {
		return x
	}
	if c, ok := x.(*Const); ok {
		if t, ok := c.Typ.(*Int); ok {
			if t.Signed {
				return intConst(signExtend(c.Bits, t.Bits))
			}
			return intConst(int64(c.Bits))
		}
	}
	return &Convert{To: IntType, X: x}
}

// toUint returns the integer x as a uint: the same bits for an int, and
// the same value for a smaller type without a sign.
func toUint(x Expr) Expr {
	if Same(x.Type(), UintType) {
		return x
	}
	if c, ok := toInt(x).(*Const); ok {
		return &Const{Typ: UintType, Bits: c.Bits}
	}
	return &Convert{To: UintType, X: x}
}

// index lowers the index expression e of something with n elements and
// returns it as an int that lies in [0, n). length is n when the checker
// knew it (an array), so that a constant index needs no check; otherwise
// it is negative.
func (l *lowerer) index(e ast.Expr, n Expr, length int64) Expr {
	x := toInt(l.expr(e))
	if c, ok := x.(*Const); ok && length >= 0 && int64(c.Bits) >= 0 && int64(c.Bits) < length {
		return x
	}
	if l.opts.NoBoundsCheck {
		return x
	}
	x = l.reuse(x)
	// One comparison for both ends: a negative index is a large number
	// without a sign.
	l.emit(&If{
		At:   l.pos,
		Cond: &Binary{Op: Ge, X: toUint(x), Y: toUint(n)},
		Then: []Stmt{&Panic{At: l.pos, Kind: IndexOutOfRange, Args: []Expr{x, n}}},
	})
	return x
}

// sliceExpr lowers "x[low:high:max]" of an array that has an address, a
// pointer to an array, and a slice. The result is a view: nothing is
// copied.
func (l *lowerer) sliceExpr(e *ast.SliceExpr) Expr {
	later := l.anyMayCall([]ast.Expr{e.Low, e.High, e.Max})
	var data, length, capacity Expr
	var elem types.Type

	xt := l.typeOf(e.X).Underlying()
	if p, ok := xt.(*types.Pointer); ok {
		if arr, ok := p.Elem().Underlying().(*types.Array); ok {
			ptr := l.expr(e.X)
			if later {
				ptr = l.settle(ptr)
			}
			data = &Convert{To: RawPtr, X: ptr}
			length, capacity, elem = intConst(arr.Len()), intConst(arr.Len()), arr.Elem()
		}
	}
	switch t := xt.(type) {
	case *types.Array:
		base := l.place(e.X)
		if later {
			base = l.settlePlace(base)
		}
		data = &Convert{To: RawPtr, X: &AddrOf{X: base}}
		length, capacity, elem = intConst(t.Len()), intConst(t.Len()), t.Elem()
	case *types.Slice:
		s := l.expr(e.X)
		if later {
			s = l.settle(s)
		}
		sp := l.asPlace(s)
		data = &Load{X: &FieldOf{X: sp, Index: 0}}
		length = &Load{X: &FieldOf{X: sp, Index: 1}}
		capacity = &Load{X: &FieldOf{X: sp, Index: 2}}
		elem = t.Elem()
	}
	if data == nil {
		l.bug(e.Pos(), e)
		return zero(SliceType)
	}

	// The bounds, from left to right.
	bound := func(b ast.Expr, missing Expr, rest ...ast.Expr) Expr {
		if b == nil {
			return missing
		}
		x := toInt(l.expr(b))
		if !stable(x) && l.anyMayCall(rest) {
			x = l.temp(x)
		}
		return x
	}
	low := bound(e.Low, intConst(0), e.High, e.Max)
	high := bound(e.High, length, e.Max)
	max := bound(e.Max, capacity)

	// 0 <= low <= high <= max <= cap, each as one comparison without a
	// sign. A bound that is left out needs none, and neither do two
	// constants, which the checker compared.
	if !l.opts.NoBoundsCheck {
		low, high, max, capacity = l.reuse(low), l.reuse(high), l.reuse(max), l.reuse(capacity)
		var cond Expr
		above := func(x, limit Expr) {
			c, cx := x.(*Const)
			_, cl := limit.(*Const)
			if cx && (cl || c.Bits == 0) {
				return // compared by the checker, or zero, which is above nothing
			}
			over := Expr(&Binary{Op: Gt, X: toUint(x), Y: toUint(limit)})
			if cond == nil {
				cond = over
			} else {
				cond = &Binary{Op: Or, X: cond, Y: over}
			}
		}
		if e.Max != nil {
			above(max, capacity)
		}
		if e.High != nil {
			above(high, max)
		}
		if e.Low != nil {
			above(low, high)
		}
		if cond != nil {
			l.emit(&If{At: l.pos, Cond: cond, Then: []Stmt{
				&Panic{At: l.pos, Kind: SliceOutOfRange, Args: []Expr{low, high, capacity}},
			}})
		}
	}

	// The view.
	view := l.newLocal("t", SliceType)
	view.Temp = true
	vp := &LocalRef{Local: view}
	if c, ok := low.(*Const); !ok || c.Bits != 0 {
		start := &Binary{Op: PtrAdd, X: &Convert{To: &Ptr{Elem: l.typ(elem)}, X: data}, Y: low}
		data = &Convert{To: RawPtr, X: start}
	}
	l.assign(&FieldOf{X: vp, Index: 0}, data)
	l.assign(&FieldOf{X: vp, Index: 1}, sub(high, low))
	l.assign(&FieldOf{X: vp, Index: 2}, sub(max, low))
	return &Load{X: vp}
}

// sub returns x - y for two ints, worked out now when both are constants.
func sub(x, y Expr) Expr {
	cx, okx := x.(*Const)
	cy, oky := y.(*Const)
	switch {
	case okx && oky:
		return intConst(int64(cx.Bits) - int64(cy.Bits))
	case oky && cy.Bits == 0:
		return x
	}
	return &Binary{Op: Sub, X: x, Y: y}
}

// unary lowers an operation on one operand.
func (l *lowerer) unary(e *ast.UnaryExpr) Expr {
	switch e.Op {
	case token.And:
		if lit, ok := unparen(e.X).(*ast.CompositeLit); ok {
			return &AddrOf{X: l.hiddenVar(lit)}
		}
		return &AddrOf{X: l.place(e.X)}
	case token.Add:
		return l.expr(e.X)
	case token.Sub:
		return &Unary{Op: Neg, X: l.expr(e.X)}
	case token.Not:
		return &Unary{Op: Not, X: l.expr(e.X)}
	case token.Xor:
		return &Unary{Op: Compl, X: l.expr(e.X)}
	}
	l.bug(e.Pos(), e)
	return zero(l.typ(l.typeOf(e)))
}

var binaryOps = map[token.Kind]Op{
	token.Add: Add, token.Sub: Sub, token.Mul: Mul, token.Quo: Div, token.Rem: Rem,
	token.And: And, token.Or: Or, token.Xor: Xor, token.AndNot: AndNot,
	token.Shl: Shl, token.Shr: Shr,
	token.Eql: Eq, token.Neq: Ne, token.Lss: Lt, token.Leq: Le, token.Gtr: Gt, token.Geq: Ge,
}

// binary lowers an operation on two operands.
func (l *lowerer) binary(e *ast.BinaryExpr) Expr {
	switch e.Op {
	case token.LAnd, token.LOr:
		return l.shortCircuit(e)
	case token.Eql, token.Neq, token.Lss, token.Leq, token.Gtr, token.Geq:
		return l.comparison(e)
	}

	op, ok := binaryOps[e.Op]
	if !ok {
		l.bug(e.Pos(), e)
		return zero(l.typ(l.typeOf(e)))
	}
	x := l.expr(e.X)
	if !stable(x) && l.mayCall(e.Y) {
		x = l.temp(x)
	}
	y := l.expr(e.Y)
	return l.arith(op, x, y)
}

// arith returns "x op y" for an arithmetic operator, with the checks of
// SPEC §7.1 emitted before it.
func (l *lowerer) arith(op Op, x, y Expr) Expr {
	switch op {
	case Div, Rem:
		if _, isInt := x.Type().(*Int); !isInt {
			break
		}
		if c, ok := y.(*Const); ok && c.Bits != 0 {
			break // the checker refused a constant zero
		}
		y = l.reuse(y)
		l.emit(&If{
			At:   l.pos,
			Cond: &Binary{Op: Eq, X: y, Y: &Const{Typ: y.Type()}},
			Then: []Stmt{&Panic{At: l.pos, Kind: DivideByZero}},
		})
		// The division has its own statement: it is the operation that
		// the check belongs to.
		return l.temp(&Binary{Op: op, X: x, Y: y})

	case Shl, Shr:
		width := uint64(x.Type().(*Int).Bits)
		if c, ok := y.(*Const); ok {
			count := c.Bits
			if t := c.Typ.(*Int); t.Signed {
				count = uint64(signExtend(c.Bits, t.Bits)) // not negative: the checker refused that
			}
			return &Binary{Op: op, X: x, Y: &Const{Typ: UintType, Bits: count}, Wide: count >= width}
		}
		if t := y.Type().(*Int); t.Signed {
			y = l.reuse(y)
			l.emit(&If{
				At:   l.pos,
				Cond: &Binary{Op: Lt, X: y, Y: &Const{Typ: y.Type()}},
				Then: []Stmt{&Panic{At: l.pos, Kind: NegativeShift, Args: []Expr{toInt(y)}}},
			})
		}
		y = toUint(y)
		return &Binary{Op: op, X: x, Y: y, Wide: true}
	}
	return &Binary{Op: op, X: x, Y: y}
}

// shortCircuit lowers "x && y" and "x || y": y runs only when x does not
// decide the result.
func (l *lowerer) shortCircuit(e *ast.BinaryExpr) Expr {
	result := l.newLocal("t", BoolType)
	place := &LocalRef{Local: result}
	l.assign(place, l.expr(e.X))
	cond := Expr(&Load{X: place})
	if e.Op == token.LOr {
		cond = &Unary{Op: Not, X: cond}
	}
	pos := l.pos
	then := l.block(func() {
		l.assign(place, l.expr(e.Y))
	})
	l.emit(&If{At: pos, Cond: cond, Then: then})
	// The local is not assigned again after this statement.
	result.Temp = true
	return &Load{X: place}
}

// comparison lowers "x == y", "x < y" and the others.
func (l *lowerer) comparison(e *ast.BinaryExpr) Expr {
	op := binaryOps[e.Op]

	// A comparison with nil looks at the word that is zero for nil.
	if l.isNil(e.X) || l.isNil(e.Y) {
		other := e.X
		if l.isNil(e.X) {
			other = e.Y
		}
		if l.isNil(other) {
			return &Const{Typ: BoolType, Bits: boolBits(op == Eq)}
		}
		x := l.expr(other)
		if _, isStruct := x.Type().(*Struct); isStruct {
			// A slice, a dynamic array, an interface, a function value:
			// nil is a zero first word (SPEC §21).
			x = &Load{X: &FieldOf{X: l.asPlace(x), Index: 0}}
		}
		return &Binary{Op: op, X: x, Y: zero(x.Type())}
	}

	t := l.typeOf(e.X)
	x := l.expr(e.X)
	if !stable(x) && l.mayCall(e.Y) {
		x = l.temp(x)
	}
	y := l.expr(e.Y)
	if u := l.typeOf(e.Y); isInterface(t) || isInterface(u) {
		return l.compareInterfaces(op, x, t, y, u)
	}
	return l.compare(op, x, y, t)
}

func boolBits(b bool) uint64 {
	if b {
		return 1
	}
	return 0
}

// compare returns "x op y" for two values of the type t of the checker.
func (l *lowerer) compare(op Op, x, y Expr, t types.Type) Expr {
	if isInterface(t) {
		return l.compareInterfaces(op, x, t, y, t)
	}
	switch x.Type().(type) {
	case *Int, *Float, *Bool, *Ptr, *FuncPtr:
		return &Binary{Op: op, X: x, Y: y}
	}
	if b, ok := t.Underlying().(*types.Basic); ok && (b.Info()&types.IsString != 0 || b.Kind() == types.Route) {
		if op == Eq || op == Ne {
			eq := l.callRuntime(l.runtimeFunc("stringEqual", BoolType, StringType, StringType), x, y)
			if op == Ne {
				return &Unary{Op: Not, X: eq}
			}
			return eq
		}
		// The order of two strings: the runtime gives a number below,
		// equal to or above zero.
		order := l.callRuntime(l.runtimeFunc("stringCompare", IntType, StringType, StringType), x, y)
		return &Binary{Op: op, X: order, Y: intConst(0)}
	}
	eq := l.equal(l.asPlace(x), l.asPlace(y), t)
	if op == Ne {
		return &Unary{Op: Not, X: eq}
	}
	return eq
}

// equal returns whether the values in the places a and b, of the type t,
// are equal. The padding of a struct is not looked at (SPEC §7.1), and
// neither are fields with the name _.
func (l *lowerer) equal(a, b Place, t types.Type) Expr {
	switch u := t.Underlying().(type) {
	case *types.Struct:
		if holdsInterface(u) {
			// A comparison of two interfaces can end the program: the
			// fields are compared in order, and the first difference
			// ends the comparison (SPEC §7.1).
			result := l.newLocal("eq", BoolType)
			rp := &LocalRef{Local: result}
			l.assign(rp, &Const{Typ: BoolType, Bits: 1})
			label := l.newLabel()
			pos := l.pos
			fields := l.block(func() {
				for i := 0; i < u.NumFields(); i++ {
					f := u.Field(i)
					if f.Name() == "_" {
						continue
					}
					eq := l.equal(&FieldOf{X: a, Index: i}, &FieldOf{X: b, Index: i}, f.Type())
					label.Used = true
					l.emit(&If{At: pos, Cond: &Unary{Op: Not, X: eq}, Then: []Stmt{
						&Assign{At: pos, Dst: rp, Src: &Const{Typ: BoolType}},
						&Break{At: pos, Label: label},
					}})
				}
			})
			l.emit(&Block{At: pos, Label: label, Stmts: fields})
			result.Temp = true // not assigned again
			return &Load{X: rp}
		}
		var all Expr
		for i := 0; i < u.NumFields(); i++ {
			f := u.Field(i)
			if f.Name() == "_" {
				continue
			}
			eq := l.equal(&FieldOf{X: a, Index: i}, &FieldOf{X: b, Index: i}, f.Type())
			if all == nil {
				all = eq
			} else {
				all = &Binary{Op: And, X: all, Y: eq}
			}
		}
		if all == nil {
			return &Const{Typ: BoolType, Bits: 1}
		}
		return all

	case *types.Array:
		if u.Len() == 0 {
			return &Const{Typ: BoolType, Bits: 1}
		}
		// A loop over the elements that stops at the first difference.
		result := l.newLocal("eq", BoolType)
		rp := &LocalRef{Local: result}
		i := l.newLocal("i", IntType)
		ip := &LocalRef{Local: i}
		l.assign(rp, &Const{Typ: BoolType, Bits: 1})
		l.assign(ip, intConst(0))
		label := l.newLabel()
		label.Used = true
		pos := l.pos
		body := l.block(func() {
			l.emit(&If{At: pos, Cond: &Binary{Op: Ge, X: &Load{X: ip}, Y: intConst(u.Len())},
				Then: []Stmt{&Break{At: pos, Label: label}}})
			eq := l.equal(&IndexOf{X: a, Index: &Load{X: ip}}, &IndexOf{X: b, Index: &Load{X: ip}}, u.Elem())
			l.emit(&If{At: pos, Cond: &Unary{Op: Not, X: eq}, Then: []Stmt{
				&Assign{At: pos, Dst: rp, Src: &Const{Typ: BoolType}},
				&Break{At: pos, Label: label},
			}})
			l.assign(ip, &Binary{Op: Add, X: &Load{X: ip}, Y: intConst(1)})
		})
		l.emit(&Loop{At: pos, Label: label, Body: body})
		result.Temp = true // not assigned again
		return &Load{X: rp}
	}
	return l.compare(Eq, &Load{X: a}, &Load{X: b}, t)
}

// holdsInterface reports whether a value of type t has a value of an
// interface type in it: as a field or as an element, at any depth.
func holdsInterface(t types.Type) bool {
	switch u := t.Underlying().(type) {
	case *types.Interface:
		return true
	case *types.Struct:
		for i := 0; i < u.NumFields(); i++ {
			if u.Field(i).Name() != "_" && holdsInterface(u.Field(i).Type()) {
				return true
			}
		}
	case *types.Array:
		return holdsInterface(u.Elem())
	}
	return false
}

// callRuntime emits a call of a function of the runtime and returns its
// result, which is in a temporary.
func (l *lowerer) callRuntime(fn *Func, args ...Expr) Expr {
	all := append([]Expr{&Load{X: &LocalRef{Local: l.ctx}}}, args...)
	if fn.Result == nil {
		l.emit(&CallStmt{At: l.pos, Fn: &FuncAddr{Fn: fn}, Args: all})
		return nil
	}
	result := l.newLocal("t", fn.Result)
	result.Temp = true
	l.emit(&CallStmt{At: l.pos, Dst: &LocalRef{Local: result}, Fn: &FuncAddr{Fn: fn}, Args: all})
	return &Load{X: &LocalRef{Local: result}}
}

// call lowers a call expression and returns its values: none, one, or
// several for a function with several results.
func (l *lowerer) call(e *ast.CallExpr) []Expr {
	if l.info.Types[e.Fun].IsType() {
		return []Expr{l.conversion(e)}
	}
	name, _ := unparen(e.Fun).(*ast.Ident)
	if q := l.qualified(e.Fun); q != nil {
		name = q
	}
	if name != nil {
		if b, ok := l.info.Uses[name].(*types.Builtin); ok {
			return l.builtin(e, b.Name())
		}
	}
	var obj *types.Func
	if name != nil {
		obj, _ = l.info.Uses[name].(*types.Func)
	}
	// "x.m(...)": the receiver is the first argument, worked out before
	// the others.
	var recv, callee Expr
	extern := false
	if sel, ok := unparen(e.Fun).(*ast.SelectorExpr); ok {
		if s := l.info.Selections[sel]; s != nil && s.Method() != nil {
			obj = s.Method()
			if iface, ok := s.Recv().Underlying().(*types.Interface); ok {
				// A method of an interface: the function comes from
				// the Itab of the value.
				callee, recv = l.interfaceCallee(l.expr(sel.X), iface, obj, obj.Signature())
			} else if l.funcs[obj] != nil {
				recv = l.receiver(sel, s)
				if !stable(recv) && l.anyMayCall(e.Args) {
					recv = l.temp(recv)
				}
			}
		}
	}
	if fn := l.funcs[obj]; fn != nil && callee == nil {
		callee = &FuncAddr{Fn: fn}
		extern = fn.Extern != ""
	}
	if callee == nil {
		l.notYet(e.Pos(), "a call of a function value", "4.5")
		for _, a := range e.Args {
			l.expr(a)
		}
		return l.zeroResults(e)
	}
	sig := obj.Signature()

	// The arguments, from left to right. "f(g())" passes on the results
	// of g.
	var args []Expr
	if !extern {
		args = append(args, &Load{X: &LocalRef{Local: l.ctx}})
	}
	if recv != nil {
		args = append(args, recv)
	}
	var want []types.Type
	for i := 0; i < sig.Params().Len(); i++ {
		want = append(want, sig.Params().At(i).Type())
	}
	if len(e.Args) == 1 && sig.Params().Len() > 1 {
		args = append(args, l.flowResults(l.callResults(e.Args[0]), e.Args[0], want)...)
	} else {
		args = append(args, l.operands(e.Args, want)...)
	}

	call := &CallStmt{At: l.pos, Fn: callee, Args: args}
	var results []Expr
	switch n := sig.Results().Len(); {
	case n == 1:
		local := l.newLocal("t", l.typ(sig.Results().At(0).Type()))
		local.Temp = true
		call.Dst = &LocalRef{Local: local}
		results = []Expr{&Load{X: call.Dst}}
	case n > 1:
		// SPEC §21: the results are written through pointers.
		for i := 0; i < n; i++ {
			local := l.newLocal("t", l.typ(sig.Results().At(i).Type()))
			local.Temp = true
			call.Args = append(call.Args, &AddrOf{X: &LocalRef{Local: local}})
			results = append(results, &Load{X: &LocalRef{Local: local}})
		}
	}
	l.emit(call)
	return results
}

// receiver lowers the receiver of the method call "x.m(...)", whose
// selection is s (SPEC §6: as in Go). A method with a pointer receiver
// gets x itself when x is a pointer, and the address of x otherwise; a
// method with a value receiver gets what a pointer x points to, or x.
func (l *lowerer) receiver(sel *ast.SelectorExpr, s *types.Selection) Expr {
	_, wantsPointer := s.Method().Signature().Recv().Type().(*types.Pointer)
	switch {
	case wantsPointer && s.Indirect():
		return l.expr(sel.X)
	case wantsPointer:
		return &AddrOf{X: l.place(sel.X)}
	case s.Indirect():
		return &Load{X: &Deref{Ptr: l.expr(sel.X)}}
	}
	return l.expr(sel.X)
}

// callResults lowers e, an expression with several values, and returns
// them: a call of a function with several results, or the type assertion
// of "v, ok := x.(T)".
func (l *lowerer) callResults(e ast.Expr) []Expr {
	switch e := unparen(e).(type) {
	case *ast.CallExpr:
		return l.call(e)
	case *ast.TypeAssertExpr:
		// "v, ok := x.(T)".
		if _, pair := l.typeOf(e).(*types.Tuple); pair {
			return l.typeAssert(e, true)
		}
	}
	return []Expr{l.expr(e)}
}

// zeroResults returns zero values for the results of a call that could
// not be lowered.
func (l *lowerer) zeroResults(e *ast.CallExpr) []Expr {
	switch t := l.typeOf(e).(type) {
	case nil:
		return nil
	case *types.Tuple:
		var out []Expr
		for i := 0; i < t.Len(); i++ {
			out = append(out, zero(l.typ(t.At(i).Type())))
		}
		return out
	default:
		if l.info.Types[e].IsVoid() {
			return nil
		}
		return []Expr{zero(l.typ(t))}
	}
}

// conversion lowers "T(x)".
func (l *lowerer) conversion(e *ast.CallExpr) Expr {
	to := l.typ(l.typeOf(e))
	if len(e.Args) != 1 {
		l.bug(e.Pos(), e)
		return zero(to)
	}
	if target := l.typeOf(e); isInterface(target) {
		return l.value(e.Args[0], target)
	}
	if l.isNil(e.Args[0]) {
		return zero(to)
	}
	x := l.expr(e.Args[0])
	from := x.Type()
	if Same(from, to) {
		return x
	}
	switch to.(type) {
	case *Int:
		switch from.(type) {
		case *Int, *Ptr:
			// A pointer becomes a uintptr (SPEC §14.4).
			return &Convert{To: to, X: x}
		case *Float:
			return &Convert{To: to, X: x, Saturating: true}
		}
	case *Float:
		switch from.(type) {
		case *Int, *Float:
			return &Convert{To: to, X: x}
		}
	case *Ptr:
		switch from.(type) {
		case *Ptr:
			return &Convert{To: to, X: x}
		case *Int:
			// unsafe.Pointer(n), for a uintptr n (SPEC §14.4).
			return &Convert{To: to, X: toUint(x)}
		}
	case *Struct, *Array:
		// Two types with the same fields in the same places: the bytes
		// are read as the other type.
		if Sizeof(from) == Sizeof(to) {
			return &Load{X: &Deref{Ptr: &Convert{To: &Ptr{Elem: to}, X: &AddrOf{X: l.asPlace(x)}}}}
		}
	}
	l.bug(e.Pos(), e)
	return zero(to)
}

// builtin lowers a call of a predeclared function.
func (l *lowerer) builtin(e *ast.CallExpr, name string) []Expr {
	switch name {
	case "len", "cap":
		arg := e.Args[0]
		t := l.typeOf(arg).Underlying()
		if p, ok := t.(*types.Pointer); ok {
			t = p.Elem().Underlying()
		}
		switch t := t.(type) {
		case *types.Array:
			// The length is known; the argument still runs when it
			// calls something.
			if l.mayCall(arg) {
				l.expr(arg)
			}
			return []Expr{intConst(t.Len())}
		case *types.Slice:
			field := 1
			if name == "cap" {
				field = 2
			}
			return []Expr{&Load{X: &FieldOf{X: l.asPlace(l.expr(arg)), Index: field}}}
		}

	case "copy":
		elem := l.typeOf(e.Args[0]).Underlying().(*types.Slice).Elem()
		ops := l.operands(e.Args, nil)
		dst, src := l.asPlace(ops[0]), l.asPlace(ops[1])
		// The number of elements: the smaller length.
		n := l.newLocal("n", IntType)
		np := &LocalRef{Local: n}
		l.assign(np, &Load{X: &FieldOf{X: dst, Index: 1}})
		srcLen := &Load{X: &FieldOf{X: src, Index: 1}}
		l.emit(&If{At: l.pos, Cond: &Binary{Op: Lt, X: srcLen, Y: &Load{X: np}},
			Then: []Stmt{&Assign{At: l.pos, Dst: np, Src: srcLen}}})
		n.Temp = true // not assigned again
		count := Expr(&Load{X: np})
		size := &Const{Typ: UintType, Bits: uint64(Sizeof(l.typ(elem)))}
		// The two may lie over each other: the runtime copies in the
		// direction that keeps the bytes.
		move := l.runtimeFunc("memmove", nil, RawPtr, RawPtr, UintType)
		l.callRuntime(move,
			&Load{X: &FieldOf{X: dst, Index: 0}},
			&Load{X: &FieldOf{X: src, Index: 0}},
			&Binary{Op: Mul, X: toUint(count), Y: size})
		return []Expr{count}

	case "panic":
		// The runtime writes the message and ends the program. The
		// lowered form says that nothing comes after it.
		msg := l.expr(e.Args[0])
		l.callRuntime(l.runtimeFunc("panicMessage", nil, StringType), msg)
		l.emit(&Panic{At: l.pos, Kind: Unreachable})
		return nil

	case "print", "println":
		l.print(e, name == "println")
		return nil

	case "Sizeof", "Alignof", "Offsetof":
		// Constants of the package unsafe.
		if c, ok := l.constOf(e); ok {
			return []Expr{c}
		}

	case "Add":
		// unsafe.Add(p, n): the address n bytes after p; n may be
		// negative.
		ops := l.operands(e.Args, []types.Type{types.Typ[types.UnsafePointer], nil})
		bytes := &Convert{To: BytePtr, X: ops[0]}
		return []Expr{&Convert{To: RawPtr, X: &Binary{Op: PtrAdd, X: bytes, Y: toInt(ops[1])}}}
	}
	l.bug(e.Pos(), e)
	return l.zeroResults(e)
}

// print lowers a call of print or println (SPEC §4.4): the arguments are
// worked out from left to right, then each is written by the function of
// the runtime for its type. println puts a space between them and a new
// line after them.
func (l *lowerer) print(e *ast.CallExpr, line bool) {
	var values []Expr
	var kinds []types.Type
	if tuple, ok := firstType(l, e.Args).(*types.Tuple); ok && len(e.Args) == 1 {
		// "println(f())": the results of one call.
		values = l.callResults(e.Args[0])
		for i := 0; i < tuple.Len(); i++ {
			kinds = append(kinds, tuple.At(i).Type())
		}
	} else {
		values = l.operands(e.Args, nil)
		for _, arg := range e.Args {
			kinds = append(kinds, l.typeOf(arg))
		}
	}
	str := func(s string) {
		text := &Load{X: &GlobalRef{Global: l.stringGlobal(s)}}
		l.callRuntime(l.runtimeFunc("printString", nil, StringType), text)
	}
	for i, x := range values {
		if i > 0 && line {
			l.callRuntime(l.runtimeFunc("printSpace", nil))
		}
		t := kinds[i]
		pos := e.Args[min(i, len(e.Args)-1)].Pos()
		switch u := t.Underlying().(type) {
		case *types.Basic:
			switch lt := l.typ(u).(type) {
			case *Bool:
				l.callRuntime(l.runtimeFunc("printBool", nil, BoolType), x)
				continue
			case *Int:
				if lt.Signed {
					l.callRuntime(l.runtimeFunc("printInt", nil, IntType), toInt(x))
				} else {
					l.callRuntime(l.runtimeFunc("printUint", nil, UintType), toUint(x))
				}
				continue
			case *Float:
				if lt.Bits != 64 {
					x = &Convert{To: Float64Type, X: x}
				}
				l.callRuntime(l.runtimeFunc("printFloat", nil, Float64Type), x)
				continue
			}
			switch u.Kind() {
			case types.String, types.UntypedString:
				l.callRuntime(l.runtimeFunc("printString", nil, StringType), x)
				continue
			case types.UnsafePointer:
				l.callRuntime(l.runtimeFunc("printPointer", nil, RawPtr), x)
				continue
			}
		case *types.Pointer:
			l.callRuntime(l.runtimeFunc("printPointer", nil, RawPtr), &Convert{To: RawPtr, X: x})
			continue
		case *types.Interface:
			// As Go's runtime writes an interface: its two words.
			s := l.asPlace(x)
			str("(")
			l.callRuntime(l.runtimeFunc("printPointer", nil, RawPtr), &Load{X: &FieldOf{X: s, Index: 0}})
			str(",")
			l.callRuntime(l.runtimeFunc("printPointer", nil, RawPtr), &Load{X: &FieldOf{X: s, Index: 1}})
			str(")")
			continue
		case *types.Slice:
			// As Go's runtime writes a slice: [len/cap]address.
			// The functions of the runtime change nothing of the
			// program: the slice is read where it is.
			s := l.asPlace(x)
			str("[")
			l.callRuntime(l.runtimeFunc("printInt", nil, IntType), &Load{X: &FieldOf{X: s, Index: 1}})
			str("/")
			l.callRuntime(l.runtimeFunc("printInt", nil, IntType), &Load{X: &FieldOf{X: s, Index: 2}})
			str("]")
			l.callRuntime(l.runtimeFunc("printPointer", nil, RawPtr), &Load{X: &FieldOf{X: s, Index: 0}})
			continue
		}
		l.notYet(pos, "print of a value of type "+t.String(), printStep(t))
	}
	if line {
		l.callRuntime(l.runtimeFunc("printNewline", nil))
	}
}

// firstType returns the type of the first expression of list, or nil for
// an empty list.
func firstType(l *lowerer, list []ast.Expr) types.Type {
	if len(list) == 0 {
		return nil
	}
	return l.typeOf(list[0])
}

// printStep names the step of docs/IMPLEMENTATION.md that lets print
// write a value of type t.
func printStep(t types.Type) string {
	switch t.Underlying().(type) {
	case *types.Signature:
		return "4.5"
	case *types.Dynamic:
		return "5.3"
	case *types.Map:
		return "5.4"
	}
	return "7.2" // an error, a tag, a route, a place
}

// compositeLit lowers a composite literal as a value: it is built in a
// temporary of its own, so that its parts may read what it is assigned to
// ("p = Point{p.y, p.x}").
func (l *lowerer) compositeLit(e *ast.CompositeLit) Expr {
	t := l.typeOf(e)
	if p, ok := t.Underlying().(*types.Pointer); ok {
		// An element "{...}" of a literal whose elements are pointers
		// stands for "&T{...}".
		_ = p
		return &AddrOf{X: l.hiddenVar(e)}
	}
	if _, ok := t.Underlying().(*types.Slice); ok {
		return l.sliceLit(e)
	}
	local := l.newLocal("lit", l.typ(t))
	local.Temp = true
	place := &LocalRef{Local: local}
	l.fill(place, e, t)
	return &Load{X: place}
}

// hiddenVar builds the literal e and puts it into the variable that
// "&T{...}" gives the address of. The variable belongs to the function
// that writes the literal, or to the package for a literal outside a
// function (docs/QUESTIONS.md, by the reasoning of SPEC §11.3 and P29).
func (l *lowerer) hiddenVar(e *ast.CompositeLit) Place {
	t := l.typeOf(e)
	if p, ok := t.Underlying().(*types.Pointer); ok {
		t = p.Elem()
	}
	lt := l.typ(t)
	// The parts are worked out before the variable changes: they may
	// read it through a pointer from the last time around.
	built := l.newLocal("lit", lt)
	built.Temp = true
	l.fill(&LocalRef{Local: built}, e, t)
	hidden := l.hiddenPlace(lt)
	l.assign(hidden, &Load{X: &LocalRef{Local: built}})
	return hidden
}

// hiddenPlace makes a variable without a name that lives as long as the
// function, or as the program for a literal of a package-level value.
func (l *lowerer) hiddenPlace(t Type) Place {
	if l.sig != nil {
		return &LocalRef{Local: l.newLocal("hidden", t)}
	}
	g := &Global{Symbol: l.unique(l.prefix+"_hidden", "the hidden variable of a literal"), Type: t}
	l.prog.Globals = append(l.prog.Globals, g)
	return &GlobalRef{Global: g}
}

// sliceLit lowers a literal of a slice type: a view of a hidden array
// (types.Info.SliceLits).
func (l *lowerer) sliceLit(e *ast.CompositeLit) Expr {
	arr := l.info.SliceLits[e]
	if arr == nil {
		l.bug(e.Pos(), e)
		return zero(SliceType)
	}
	lt := l.typ(arr)
	built := l.newLocal("lit", lt)
	built.Temp = true
	l.fill(&LocalRef{Local: built}, e, arr)
	hidden := l.hiddenPlace(lt)
	l.assign(hidden, &Load{X: &LocalRef{Local: built}})

	view := l.newLocal("t", SliceType)
	view.Temp = true
	vp := &LocalRef{Local: view}
	l.assign(&FieldOf{X: vp, Index: 0}, &Convert{To: RawPtr, X: &AddrOf{X: hidden}})
	l.assign(&FieldOf{X: vp, Index: 1}, intConst(arr.Len()))
	l.assign(&FieldOf{X: vp, Index: 2}, intConst(arr.Len()))
	return &Load{X: vp}
}

// fill writes the literal e, of the struct or array type t, into dst,
// which nothing else can see yet.
func (l *lowerer) fill(dst Place, e *ast.CompositeLit, t types.Type) {
	l.assign(dst, zero(dst.Type()))
	l.fillParts(dst, e, t)
}

// fillParts writes the parts that the literal e gives into dst, which is
// zero.
func (l *lowerer) fillParts(dst Place, e *ast.CompositeLit, t types.Type) {
	switch u := t.Underlying().(type) {
	case *types.Struct:
		for i, elt := range e.Elts {
			index := i
			if kv, ok := elt.(*ast.KeyValueExpr); ok {
				elt = kv.Value
				index = -1
				if key, ok := kv.Key.(*ast.Ident); ok {
					for j := 0; j < u.NumFields(); j++ {
						if u.Field(j).Name() == key.Name {
							index = j
						}
					}
				}
			}
			if index < 0 || index >= u.NumFields() {
				l.bug(elt.Pos(), elt)
				continue
			}
			l.element(&FieldOf{X: dst, Index: index}, elt, u.Field(index).Type())
		}

	case *types.Array:
		index := int64(0)
		for _, elt := range e.Elts {
			if kv, ok := elt.(*ast.KeyValueExpr); ok {
				elt = kv.Value
				if c, ok := l.constOf(kv.Key); ok {
					index = int64(c.Bits)
				}
			}
			l.element(&IndexOf{X: dst, Index: intConst(index)}, elt, u.Elem())
			index++
		}

	default:
		l.bug(e.Pos(), e)
	}
}

// element writes the element elt of a literal into its place dst, of the
// type t. A literal inside a literal is written in place.
func (l *lowerer) element(dst Place, elt ast.Expr, t types.Type) {
	if inner, ok := unparen(elt).(*ast.CompositeLit); ok {
		switch t.Underlying().(type) {
		case *types.Struct, *types.Array:
			l.fillParts(dst, inner, t)
			return
		}
	}
	l.assign(dst, l.value(elt, t))
}
