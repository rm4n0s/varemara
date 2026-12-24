package listed

import (
	"fmt"

	"github.com/rm4n0s/varemara/internal/lower"
)

// Moves returns functions that copy and clear values, that have arguments in registers and
// on the stack, and that call others. One generator writes them, one after the other, so
// that what it keeps of a function shows in the next.
func Moves() []*lower.Func {
	local := func(name string, typ lower.Type) *lower.Local { return &lower.Local{Name: name, Type: typ} }
	load := func(l *lower.Local) lower.Expr { return &lower.Load{X: &lower.LocalRef{Local: l}} }
	set := func(l *lower.Local, x lower.Expr) lower.Stmt {
		return &lower.Assign{Dst: &lower.LocalRef{Local: l}, Src: x}
	}
	through := func(p *lower.Local) lower.Place { return &lower.Deref{Ptr: load(p)} }
	bytes := func(n int64) lower.Type { return &lower.Array{Len: n, Elem: lower.Int8Type} }
	lanes := func(name string, n int) *lower.Struct {
		return &lower.Struct{Name: name, Vec: &lower.Vec{Elem: lower.Float64Type, N: n}, Fields: []lower.Field{{Name: "e", Type: &lower.Array{Len: int64(n), Elem: lower.Float64Type}}}}
	}
	aligned32, aligned16 := lanes("main_Lanes4", 4), lanes("main_Lanes2", 2)
	empty := &lower.Struct{Name: "main_Empty"}

	// moves copies and clears a value of the type through two pointers.
	moves := func(name string, typ lower.Type) *lower.Func {
		to, from, own := local("to", &lower.Ptr{Elem: typ}), local("from", &lower.Ptr{Elem: typ}), local("own", typ)
		return &lower.Func{Symbol: name, Name: "main." + name, HasBody: true, Params: []*lower.Local{local("ctx", lower.ContextPtr), to, from}, Locals: []*lower.Local{own},
			Body: []lower.Stmt{set(own, &lower.Load{X: through(from)}), &lower.Assign{Dst: through(to), Src: load(own)}, &lower.Assign{Dst: through(from), Src: &lower.Zero{Typ: typ}}, &lower.Return{}}}
	}
	// sums has more arguments than registers for them, a struct in memory among
	// them, and a condition, so that its labels are made twice when its frame
	// turns out to be a wide one.
	sums := func(name string, typ lower.Type) *lower.Func {
		f := &lower.Func{Symbol: name, Name: "main." + name, HasBody: true, Result: typ, Params: []*lower.Local{local("ctx", lower.ContextPtr)}}
		for i := range 6 {
			f.Params = append(f.Params, local(fmt.Sprintf("p%d", i), lower.Int64Type))
		}
		v, none, n := local("v", typ), local("none", empty), local("n", lower.Int64Type)
		w := local("w", typ)
		f.Params = append(f.Params, none, v)
		f.Locals = []*lower.Local{n, w}
		f.Body = []lower.Stmt{
			set(n, &lower.Binary{Op: lower.Add, X: load(f.Params[1]), Y: load(f.Params[6])}),
			&lower.If{Cond: &lower.Binary{Op: lower.Eq, X: load(n), Y: load(f.Params[5])}, Then: []lower.Stmt{&lower.Return{Value: &lower.Zero{Typ: typ}}}},
			set(w, load(v)),
			&lower.Return{Value: load(w)},
		}
		return f
	}
	// calls calls a function that returns a struct in memory with n arguments, the
	// first of them the context.
	calls := func(n int) *lower.Func {
		ctx, v := local("ctx", lower.ContextPtr), local("v", aligned16)
		callee := &lower.Func{Symbol: fmt.Sprintf("takes%d", n), Result: aligned16, Params: []*lower.Local{ctx}}
		args := []lower.Expr{load(ctx)}
		for i := range n - 1 {
			callee.Params = append(callee.Params, local(fmt.Sprintf("p%d", i), lower.Int64Type))
			args = append(args, &lower.Const{Typ: lower.Int64Type, Bits: uint64(i + 1)})
		}
		return &lower.Func{Symbol: fmt.Sprintf("call%d", n), Name: "main.call", HasBody: true, Params: []*lower.Local{ctx}, Locals: []*lower.Local{v},
			Body: []lower.Stmt{&lower.CallStmt{Dst: &lower.LocalRef{Local: v}, Fn: &lower.FuncAddr{Fn: callee}, Args: args}, &lower.Return{}}}
	}
	x := local("x", lower.Int64Type)
	// The address of a parameter without a size is one too.
	odd, none := local("odd", bytes(3)), local("none", empty)
	nowhere := &lower.Func{Symbol: "nowhere", Name: "main.nowhere", HasBody: true, Result: &lower.Ptr{Elem: empty}, Params: []*lower.Local{local("ctx", lower.ContextPtr), odd, none},
		Body: []lower.Stmt{&lower.Return{Value: &lower.AddrOf{X: &lower.LocalRef{Local: none}}}}}
	return []*lower.Func{
		moves("move63", bytes(63)), moves("move64", bytes(64)), moves("move65", bytes(65)),
		{Symbol: "same", Name: "main.same", HasBody: true, Result: lower.Int64Type, Params: []*lower.Local{local("ctx", lower.ContextPtr), local("none", empty), x}, Body: []lower.Stmt{&lower.Return{Value: load(x)}}},
		nowhere, calls(1), calls(2), calls(3), sums("sum16", aligned16), sums("sum32", aligned32),
		moves("after", bytes(3)),
	}
}
