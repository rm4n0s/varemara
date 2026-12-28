package lower

import (
	"go/constant"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/types"
)

// Strings (SPEC §5, §21): a string is the address of its bytes and their
// number. Everything here reads those two words; nothing is copied and
// nothing is allocated.

// isString reports whether t is a string type.
func isString(t types.Type) bool {
	b, ok := t.Underlying().(*types.Basic)
	return ok && b.Info()&types.IsString != 0
}

// constLen returns the number of bytes of the string e when e is a
// constant, and -1 otherwise.
func (l *lowerer) constLen(e ast.Expr) int64 {
	if v := l.info.Types[unparen(e)].Value; v != nil && v.Kind() == constant.String {
		return int64(len(constant.StringVal(v)))
	}
	return -1
}

// stringIndex lowers "s[i]" for a string s: the byte with the index i,
// which must be below the length.
func (l *lowerer) stringIndex(e *ast.IndexExpr) Place {
	index := e.Indices[0]
	s := l.expr(e.X)
	if l.mayCall(index) {
		s = l.settle(s)
	}
	sp := l.asPlace(s)
	i := l.index(index, &Load{X: &FieldOf{X: sp, Index: 1}}, l.constLen(e.X))
	return l.elemPlace(&Load{X: &FieldOf{X: sp, Index: 0}}, Uint8Type, i)
}

// stringSlice lowers "s[low:high]" for a string s: a string of the bytes
// from low to high, which are the bytes of s themselves.
func (l *lowerer) stringSlice(e *ast.SliceExpr) Expr {
	s := l.expr(e.X)
	if l.anyMayCall([]ast.Expr{e.Low, e.High}) {
		s = l.settle(s)
	}
	sp := l.asPlace(s)
	data := Expr(&Load{X: &FieldOf{X: sp, Index: 0}})
	length := Expr(&Load{X: &FieldOf{X: sp, Index: 1}})

	low, high := Expr(l.intConst(0)), length
	var lowShown, highShown Expr
	if e.Low != nil {
		low, lowShown = l.asBound(l.expr(e.Low))
		if !stable(low) && l.mayCall(e.High) {
			low = l.temp(low)
		}
	}
	if e.High != nil {
		high, highShown = l.asBound(l.expr(e.High))
	}

	// 0 <= low <= high <= len, each as one comparison without a sign. A
	// bound that is left out needs none, and neither do the constant
	// bounds of a constant string, which the checker compared.
	_, lowKnown := low.(*Const)
	_, highKnown := high.(*Const)
	compared := l.constLen(e.X) >= 0 && lowKnown && (highKnown || e.High == nil)
	if !l.opts.NoBoundsCheck && !compared {
		low, high, length = l.reuse(low), l.reuse(high), l.reuse(length)
		var cond Expr
		above := func(x, limit Expr) {
			if l.neverAbove(x) {
				return
			}
			over := Expr(&Binary{Op: Gt, X: l.toUint(x), Y: l.toUint(limit)})
			if cond == nil {
				cond = over
			} else {
				cond = &Binary{Op: Or, X: cond, Y: over}
			}
		}
		if e.High != nil {
			above(high, length)
		}
		if e.Low != nil {
			above(low, high)
		}
		if cond != nil {
			l.emit(&If{At: l.pos, Cond: cond, Then: []Stmt{
				&Panic{At: l.pos, Kind: StringSliceOutOfRange, Args: []Expr{orShown(low, lowShown), orShown(high, highShown), length}},
			}})
		}
	}

	view := l.newLocal("t", l.StringType)
	view.Temp = true
	vp := &LocalRef{Local: view}
	if !l.atStart(low) {
		data = &Binary{Op: PtrAdd, X: data, Y: low}
	}
	l.assign(&FieldOf{X: vp, Index: 0}, data)
	l.assign(&FieldOf{X: vp, Index: 1}, l.sub(high, low))
	return &Load{X: vp}
}

// rangeString lowers "for i, r := range s" over a string: i is the index
// of the first byte of every character and r the character, decoded
// from UTF-8. A byte below 0x80 is its own character; the runtime decodes
// the others, and gives U+FFFD and goes one byte on for bytes that are
// no UTF-8.
//
//	index = 0
//	loop L {
//		if index >= len { break L }
//		b = data[index]
//		if b < 0x80 { r = b; next = index + 1 } else { decodeRune(s, index, &r, &next) }
//		i, r of the program = index, r
//		...
//		index = next
//	}
func (l *lowerer) rangeString(s *ast.RangeStmt, label string) {
	pos := l.pos
	wantKey := s.Key != nil && !isBlank(s.Key)
	wantValue := s.Value != nil && !isBlank(s.Value)

	str := l.temp(l.expr(s.X))
	sp := l.asPlace(str)
	data := l.temp(&Load{X: &FieldOf{X: sp, Index: 0}})
	n := l.temp(&Load{X: &FieldOf{X: sp, Index: 1}})

	index := l.newLocal("index", l.IntType)
	next := l.newLocal("next", l.IntType)
	r := l.newLocal("rune", Int32Type)
	ip, np, rp := &LocalRef{Local: index}, &LocalRef{Local: next}, &LocalRef{Local: r}
	l.assign(ip, l.intConst(0))
	t := &target{name: label, loop: true, breakTo: l.newLabel()}
	t.breakTo.Used = true
	body := l.block(func() {
		l.emit(&If{At: pos, Cond: &Binary{Op: Ge, X: &Load{X: ip}, Y: n}, Then: []Stmt{&Break{At: pos, Label: t.breakTo}}})
		b := l.temp(&Load{X: l.elemPlace(data, Uint8Type, &Load{X: ip})})
		decode := l.block(func() {
			fn := l.runtimeFunc("decodeRune", nil, l.StringType, l.IntType, &Ptr{Elem: Int32Type}, &Ptr{Elem: l.IntType})
			l.callRuntime(fn, str, &Load{X: ip}, &AddrOf{X: rp}, &AddrOf{X: np})
		})
		l.emit(&If{
			At:   pos,
			Cond: &Binary{Op: Lt, X: b, Y: &Const{Typ: Uint8Type, Bits: 0x80}},
			Then: []Stmt{
				&Assign{At: pos, Dst: rp, Src: &Convert{To: Int32Type, X: b}},
				&Assign{At: pos, Dst: np, Src: &Binary{Op: Add, X: &Load{X: ip}, Y: l.intConst(1)}},
			},
			Else: decode,
		})
		var values [2]func() Expr
		if wantKey {
			values[0] = func() Expr { return &Load{X: ip} }
		}
		if wantValue {
			values[1] = func() Expr { return &Load{X: rp} }
		}
		l.rangeAssign(s, [2]types.Type{types.Typ[types.Int], types.Universe.Lookup("rune").Type()}, values)
		*l.cur = append(*l.cur, l.loopBody(t, s.Body)...)
		l.pos = pos
		l.assign(ip, &Load{X: np})
	})
	l.emit(&Loop{At: pos, Label: t.breakTo, Body: body})
}

// rangeInt lowers "for i := range n" over an integer n: i is every
// number from 0 to n-1, of the type of n. n is worked out once, and what
// the body does to i does not change how often it runs.
func (l *lowerer) rangeInt(s *ast.RangeStmt, label string) {
	pos := l.pos
	wantKey := s.Key != nil && !isBlank(s.Key)

	n := l.temp(l.expr(s.X))
	index := l.newLocal("index", n.Type())
	ip := &LocalRef{Local: index}
	l.assign(ip, zero(n.Type()))
	t := &target{name: label, loop: true, breakTo: l.newLabel()}
	t.breakTo.Used = true
	body := l.block(func() {
		l.emit(&If{At: pos, Cond: &Binary{Op: Ge, X: &Load{X: ip}, Y: n}, Then: []Stmt{&Break{At: pos, Label: t.breakTo}}})
		var values [2]func() Expr
		if wantKey {
			values[0] = func() Expr { return &Load{X: ip} }
		}
		l.rangeAssign(s, [2]types.Type{l.typeOf(s.X)}, values)
		*l.cur = append(*l.cur, l.loopBody(t, s.Body)...)
		l.pos = pos
		l.assign(ip, &Binary{Op: Add, X: &Load{X: ip}, Y: &Const{Typ: n.Type(), Bits: 1}})
	})
	loop := &Loop{At: pos, Label: t.breakTo, Body: body}
	if times, ok := l.constInt(s.X); ok {
		loop.Limit, loop.Limited = max(times, 0), true
	}
	l.emit(loop)
}

// unsafeString lowers unsafe.String(p, n): the string of the n bytes at
// p.
func (l *lowerer) unsafeString(e *ast.CallExpr) Expr {
	ops := l.operands(e.Args, nil)
	value := l.newLocal("t", l.StringType)
	value.Temp = true
	vp := &LocalRef{Local: value}
	n := l.toInt(ops[1])
	l.assign(&FieldOf{X: vp, Index: 0}, &Convert{To: BytePtr, X: ops[0], Why: WhySource})
	l.assign(&FieldOf{X: vp, Index: 1}, n)
	return &Load{X: vp}
}
