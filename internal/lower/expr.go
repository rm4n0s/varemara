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
	case *VecLoad:
		return false
	case VecExpr:
		for _, y := range x.Operands() {
			if !stable(y) {
				return false
			}
		}
		return true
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
	case *VecElem:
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
	case *VecElem:
		return &VecElem{X: l.settlePlace(p.X), Index: l.settle(p.Index)}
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
// of len, cap, min, max and unsafe.Add.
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
		if f, _ := l.vectorFunc(call); f != nil && f.Pure() {
			return true // an operation on vectors
		}
		name, _ := unparen(call.Fun).(*ast.Ident)
		if q := l.qualified(call.Fun); q != nil {
			name = q
		}
		if name != nil {
			if b, ok := l.info.Uses[name].(*types.Builtin); ok {
				switch b.Name() {
				case "len", "cap", "min", "max", "Add", "FuncAddr":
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
	if values, ok := l.replay[e]; ok && len(values) == 1 {
		// An argument of a deferred call of a builtin: its value at
		// the defer statement (defer.go).
		return values[0]
	}
	tv := l.info.Types[e]
	if tv.Value != nil {
		if lt := l.typ(tv.Type); isComplex(lt) {
			return l.complexConst(lt, tv.Value)
		}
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
			return l.namedFunc(obj)
		case *types.TagName:
			return l.tagValue(obj) // a tag of the function, by its name
		}

	case *ast.FuncLit:
		return l.funcLit(e)

	case *ast.CompositeLit:
		return l.compositeLit(e)

	case *ast.SelectorExpr:
		if t, ok := l.info.Uses[e.Sel].(*types.TagName); ok {
			return l.tagValue(t) // "F.Tag"
		}
		if s := l.info.Selections[e]; s != nil && s.Method() != nil {
			if s.MethodExpr() {
				return l.methodExpr(e, s)
			}
			return l.methodValue(e, s)
		}
		if x := l.errorMember(e); x != nil {
			return x
		}
		return &Load{X: l.place(e)}

	case *ast.IndexExpr:
		if inst := l.instanceOf(e); inst != nil {
			return l.namedFunc(inst) // "f[T]" as a value
		}
		if l.mapOf(e.X) != nil {
			return l.mapRead(e, false)[0]
		}
		return &Load{X: l.place(e)}

	case *ast.StarExpr:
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
			return l.held(e, results[0])
		}

	case *ast.TryExpr:
		if call := tryCall(e); call != nil {
			if results := l.call(call); len(results) == 1 {
				return l.held(e, results[0])
			}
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
	if p, ok := l.captured[v]; ok {
		// A variable of a function around this function literal.
		return &Deref{Ptr: &Load{X: &LocalRef{Local: p}}}
	}
	if g, ok := l.globals[v]; ok {
		l.namedVars[g] = true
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
	l.debugVar(local, v, debugLocal)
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
		if p := l.contextPlace(e); p != nil {
			return p
		}
		sel := l.info.Selections[e]
		if sel == nil {
			break
		}
		return l.fieldPlace(e, sel)

	case *ast.IndexExpr:
		if l.mapOf(e.X) == nil {
			return l.indexPlace(e)
		}
		// An element of a map as a value: a copy of it.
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

	case *types.Vector:
		base := l.place(e.X)
		if later {
			base = l.settlePlace(base)
		}
		n := int64(t.Len())
		return l.vecElem(base, l.index(index, intConst(n), n))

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

	case *types.Slice, *types.Dynamic:
		// A dynamic array has its data and its length where a slice
		// has them.
		s := l.expr(e.X)
		if later {
			s = l.settle(s)
		}
		sp := l.asPlace(s)
		i := l.index(index, &Load{X: &FieldOf{X: sp, Index: 1}}, -1)
		return l.elemPlace(&Load{X: &FieldOf{X: sp, Index: 0}}, l.typ(viewElem(t)), i)

	case *types.Basic:
		if isString(t) {
			return l.stringIndex(e)
		}
	}
	l.bug(e.Pos(), e)
	return l.asPlace(zero(l.typ(l.typeOf(e))))
}

// elemPlace returns the place of the element i behind the pointer data,
// which points to elements of the type elem.
func (l *lowerer) elemPlace(data Expr, elem Type, i Expr) Place {
	ptr := l.pointer(&Ptr{Elem: elem}, data, WhyBlock)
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
	given := l.expr(e)
	kind := IndexOutOfRange
	if Same(given.Type(), UintType) {
		kind = UintOutOfRange
	}
	x := toInt(given)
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
		Then: []Stmt{&Panic{At: l.pos, Kind: kind, Args: []Expr{x, n}}},
	})
	return x
}

// sliceExpr lowers "x[low:high:max]" of an array that has an address, a
// pointer to an array, and a slice. The result is a view: nothing is
// copied.
func (l *lowerer) sliceExpr(e *ast.SliceExpr) Expr {
	if isString(l.typeOf(e.X)) {
		return l.stringSlice(e)
	}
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
	case *types.Slice, *types.Dynamic:
		s := l.expr(e.X)
		if later {
			s = l.settle(s)
		}
		sp := l.asPlace(s)
		data = &Load{X: &FieldOf{X: sp, Index: 0}}
		length = &Load{X: &FieldOf{X: sp, Index: 1}}
		capacity = &Load{X: &FieldOf{X: sp, Index: 2}}
		elem = viewElem(t)
	}
	if data == nil {
		l.bug(e.Pos(), e)
		return zero(l.typ(l.typeOf(e)))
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
		check := func(kind PanicKind, a, b Expr) {
			if cond != nil {
				l.emit(&If{At: l.pos, Cond: cond, Then: []Stmt{
					&Panic{At: l.pos, Kind: kind, Args: []Expr{a, b, capacity}},
				}})
			}
			cond = nil
		}
		if e.Max != nil {
			above(max, capacity)
			if e.High != nil {
				above(high, max)
			}
			check(MaxOutOfRange, high, max)
		} else if e.High != nil {
			above(high, max)
		}
		if e.Low != nil {
			above(low, high)
		}
		check(SliceOutOfRange, low, high)
	}

	// The view.
	view := l.newLocal("t", l.sliceOf(elem))
	view.Temp = true
	vp := &LocalRef{Local: view}
	if c, ok := low.(*Const); !ok || c.Bits != 0 {
		start := &Binary{Op: PtrAdd, X: l.pointer(&Ptr{Elem: l.typ(elem)}, data, WhyBlock), Y: low}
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
	case token.Sub, token.Xor:
		op := Neg
		if e.Op == token.Xor {
			op = Compl
		}
		x := l.expr(e.X)
		if vecOf(x.Type()) != nil {
			return l.vecUnary(op, x)
		}
		if isComplex(x.Type()) {
			return l.complexNeg(x)
		}
		return &Unary{Op: op, X: x}
	case token.Not:
		return &Unary{Op: Not, X: l.expr(e.X)}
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
	if vecOf(x.Type()) != nil {
		return l.vecArith(op, x, y)
	}
	if isComplex(x.Type()) {
		return l.complexArith(op, x, y)
	}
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
	// The outermost of them is a decision (SPEC §22.3, cover.go).
	root := l.inDecision == 0
	if root {
		if cond, ok := l.mcdcCondition(e); ok {
			return l.decision(e.Pos(), e.End(), cond)
		}
	}
	l.inDecision++
	defer func() { l.inDecision-- }()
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
	if root {
		return l.decision(e.Pos(), e.End(), &Load{X: place})
	}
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

	// A tag of an interface method on one side: is the other one of
	// those that it stands for (ifacetag.go)?
	for _, side := range [][2]ast.Expr{{e.X, e.Y}, {e.Y, e.X}} {
		if t := l.ifaceTag(side[0]); t != nil {
			in := l.tagIn(l.expr(side[1]), t)
			if op == Ne {
				return &Unary{Op: Not, X: in}
			}
			return in
		}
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
	if isComplex(x.Type()) {
		return l.complexCompare(op, x, y)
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
	if isComplex(from) && isComplex(to) {
		return l.complexTo(to, x)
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
			return l.pointer(to.(*Ptr), x, WhySource)
		case *Int:
			// unsafe.Pointer(n), for a uintptr n (SPEC §14.4).
			return &Convert{To: to, X: toUint(x), Why: WhySource}
		}
	case *Struct, *Array:
		// Two types with the same fields in the same places: the bytes
		// are read as the other type.
		if Sizeof(from) == Sizeof(to) {
			return &Load{X: &Deref{Ptr: &Convert{To: &Ptr{Elem: to}, X: &AddrOf{X: l.asPlace(x)}, Why: WhyBytes}}}
		}
	}
	l.bug(e.Pos(), e)
	return zero(to)
}

// builtin lowers a call of a predeclared function.
func (l *lowerer) builtin(e *ast.CallExpr, name string) []Expr {
	switch name {
	case "new", "make", "clone", "here", "free", "freeAll":
		// The memory operations of the builtin have its position (site.go).
		defer l.atSite(e)()
	}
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
		case *types.Map:
			return []Expr{l.callRuntime(l.runtimeFunc("mapLen", IntType, RawPtr), l.expr(arg))}
		case *types.Slice, *types.Dynamic:
			field := 1
			if name == "cap" {
				field = 2
			}
			return []Expr{&Load{X: &FieldOf{X: l.asPlace(l.expr(arg)), Index: field}}}
		case *types.Basic:
			if isString(t) {
				// The number of bytes: the second word.
				return []Expr{&Load{X: &FieldOf{X: l.asPlace(l.expr(arg)), Index: 1}}}
			}
		}

	case "new":
		return l.newValue(e)

	case "make":
		return l.makeSlice(e)

	case "clone":
		return l.cloneValue(e)

	case "here":
		return l.here(e)

	case "branch":
		l.branch(e)
		return nil

	case "free":
		l.free(e)
		return nil

	case "freeAll":
		l.freeAll(e)
		return nil

	case "delete":
		l.mapDelete(e)
		return nil

	case "copy":
		elem := viewElem(l.typeOf(e.Args[0]))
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

	case "min", "max":
		return []Expr{l.minMax(e, name == "max")}

	case "clear":
		l.clearCall(e)
		return nil

	case "complex", "real", "imag":
		return []Expr{l.complexBuiltin(e, name)}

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

	case "String":
		return []Expr{l.unsafeString(e)}

	case "StringData":
		// unsafe.StringData(s): the first word of the string.
		return []Expr{&Load{X: &FieldOf{X: l.asPlace(l.expr(e.Args[0])), Index: 0}}}

	case "Load":
		// unsafe.Load(p) is a statement of its own, also when nothing wants
		// the value.
		p := l.expr(e.Args[0])
		out := l.newLocal("register", p.Type().(*Ptr).Elem)
		l.emit(&Atomic{At: l.pos, Op: RegisterLoad, Dst: &LocalRef{Local: out}, Addr: p})
		return []Expr{&Load{X: &LocalRef{Local: out}}}

	case "Store":
		elem := l.typeOf(e.Args[0]).Underlying().(*types.Pointer).Elem()
		ops := l.operands(e.Args, []types.Type{nil, elem})
		l.emit(&Atomic{At: l.pos, Op: RegisterStore, Addr: ops[0], Args: ops[1:]})
		return nil

	case "FuncAddr":
		// unsafe.FuncAddr(f): the address of the code, which C calls.
		var name *ast.Ident
		switch a := unparen(e.Args[0]).(type) {
		case *ast.Ident:
			name = a
		case *ast.SelectorExpr:
			name = a.Sel
		}
		if obj, ok := l.info.Uses[name].(*types.Func); ok && l.funcs[obj] != nil {
			return []Expr{&Convert{To: RawPtr, X: &FuncAddr{Fn: l.reach(l.funcs[obj])}}}
		}

	case "Add":
		// unsafe.Add(p, n): the address n bytes after p; n may be
		// negative.
		ops := l.operands(e.Args, []types.Type{types.Typ[types.UnsafePointer], nil})
		bytes := &Convert{To: BytePtr, X: ops[0], Why: WhySource}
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
	if l.opts.Freestanding {
		name := "print"
		if line {
			name = "println"
		}
		l.diags.Add(e.Pos(), "%s is not available for freestanding: there is no standard error output (SPEC §13.1)", name)
		return
	}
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
				// The shortest text that reads back as the float of
				// its type: the package internal/strconv writes it.
				bits := lt.Bits
				if bits != 64 {
					x = &Convert{To: Float64Type, X: x}
				}
				l.callRuntime(l.floatPrinter(), x, intConst(int64(bits)))
				continue
			case *Struct:
				if isComplex(lt) {
					l.printComplex(x, lt)
					continue
				}
			}
			switch u.Kind() {
			case types.String, types.UntypedString, types.Route:
				l.callRuntime(l.runtimeFunc("printString", nil, StringType), x)
				continue
			case types.UnsafePointer:
				l.callRuntime(l.runtimeFunc("printPointer", nil, RawPtr), x)
				continue
			case types.Error:
				// Its route for this function and its message (SPEC §4.4).
				l.callRuntime(l.runtimeFunc("printError", nil, ErrorType), x)
				continue
			case types.Tag:
				l.callRuntime(l.runtimeFunc("printTag", nil, RawPtr), x)
				continue
			case types.Place:
				// Its route (SPEC §4.4).
				l.callRuntime(l.runtimeFunc("printPlace", nil, RawPtr), x)
				continue
			}
		case *types.Pointer, *types.Map:
			l.callRuntime(l.runtimeFunc("printPointer", nil, RawPtr), &Convert{To: RawPtr, X: x})
			continue
		case *types.Signature:
			// As Go's runtime writes a function value: its code.
			l.callRuntime(l.runtimeFunc("printPointer", nil, RawPtr), &Load{X: &FieldOf{X: l.asPlace(x), Index: 0}})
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
		case *types.Slice, *types.Dynamic:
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
		// The checker let through a value that print cannot write.
		l.bug(pos, e)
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
	if v := l.listLit(e, t); v != nil {
		return v
	}
	switch u := t.Underlying().(type) {
	case *types.Vector:
		return l.vecLit(e, u)
	case *types.Mask:
		return zero(l.typ(u)) // a mask has no other literal
	}
	local := l.newLocal("lit", l.typ(t))
	local.Temp = true
	place := &LocalRef{Local: local}
	l.fill(place, e, t)
	return &Load{X: place}
}

// listLit lowers the literal e of the type t when its elements are not in
// the value itself: a slice, a dynamic array or a map. It returns nil for a
// literal of a struct or an array.
func (l *lowerer) listLit(e *ast.CompositeLit, t types.Type) Expr {
	switch u := t.Underlying().(type) {
	case *types.Slice:
		return l.sliceLit(e)
	case *types.Dynamic:
		return l.dynamicLit(e)
	case *types.Map:
		return l.mapLit(e, u)
	}
	return nil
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
	if v := l.listLit(e, t); v != nil {
		hidden := l.hiddenPlace(lt)
		l.assign(hidden, v)
		return hidden
	}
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
		return zero(l.typ(l.typeOf(e)))
	}
	lt := l.typ(arr)
	built := l.newLocal("lit", lt)
	built.Temp = true
	l.fill(&LocalRef{Local: built}, e, arr)
	hidden := l.hiddenPlace(lt)
	l.assign(hidden, &Load{X: &LocalRef{Local: built}})

	view := l.newLocal("t", l.sliceOf(arr.Elem()))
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

	case *types.Vector:
		l.assign(dst, l.vecLit(e, u))
	case *types.Mask:
		// Zero, as dst is.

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
	l.assign(dst, l.moved(elt, t))
}

// fieldPlace returns the place of the field that the selector e names. The
// checker found the path of fields that it goes through (SPEC §24.3): the
// field of a struct that is embedded is a field of a field, and an embedded
// pointer is followed with a Deref on the way, so that the place of "x.f"
// is the one of "x.A.B.f" written out. The layout of an embedded field is
// the one of a field with a name, so the path needs nothing else.
func (l *lowerer) fieldPlace(e *ast.SelectorExpr, sel *types.Selection) Place {
	cur, typ := l.structPlace(e.X, sel.Recv())
	field, _ := l.followPath(cur, typ, sel.Path())
	return field
}

// isStructType reports whether the underlying type of t is a struct.
func isStructType(t types.Type) bool {
	_, ok := t.Underlying().(*types.Struct)
	return ok
}
