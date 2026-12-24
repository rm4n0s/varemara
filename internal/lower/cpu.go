package lower

import (
	"go/constant"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/types"
)

// The package cpu (SPEC §5.4) says what the processor has. It keeps that in a
// variable, whose first value is what its function load returns: the
// compiler writes the body of load as one CPUFeatures.

// CPUPath is the import path of the package cpu.
const CPUPath = "cpu"

// cpuLoad is the function that asks, and cpuHas the one that a program calls.
const (
	cpuLoad = "load"
	cpuHas  = "Has"
)

// CPUFeatures is what the processor that the program runs on has: a number
// of 32 bits with the bits of cpu.Features.
type CPUFeatures struct{}

// Type returns the type of the value.
func (*CPUFeatures) Type() Type { return Uint32Type }

func (*CPUFeatures) expr() {}

// writeCPULoad writes the body of the function load of the package cpu.
func (l *lowerer) writeCPULoad(fn *Func) {
	if len(fn.Params) != 1 || !Same(fn.Result, Uint32Type) {
		if l.err == nil {
			l.err = errors.New(TagInstructionMismatch, "a function of the library that is one instruction does not have the signature that the compiler writes it with",
				"function", fn.Name, "have", signatureString(fn.Result, paramTypes(fn.Params)))
		}
		return
	}
	fn.Locals = nil
	fn.Body = []Stmt{&Return{At: fn.Pos, Value: &CPUFeatures{}}}
}

// assumed reports whether the call e of the function obj asks cpu.Has for
// what the program assumes anyway: it is the constant true then.
func (l *lowerer) assumed(e *ast.CallExpr, obj *types.Func) bool {
	if l.opts.CPU == 0 || obj == nil || obj.Pkg() == nil || obj.Pkg().Path() != CPUPath || obj.Name() != cpuHas || len(e.Args) != 1 {
		return false
	}
	v := l.info.Types[e.Args[0]].Value
	if v == nil {
		return false
	}
	asked, exact := constant.Uint64Val(constant.ToInt(v))
	return exact && asked&^uint64(l.opts.CPU) == 0
}

// simdEnabled is the function of the package simd that says whether vectors
// are more than loops over their elements.
const simdEnabled = "Enabled"

// isEnabled reports whether obj is simd.Enabled.
func isEnabled(obj *types.Func) bool {
	return obj != nil && obj.Pkg() != nil && obj.Pkg().Path() == types.SimdPath && obj.Name() == simdEnabled && obj.Signature().Recv() == nil
}

// enabled is what simd.Enabled answers in this program.
func (l *lowerer) enabled() *Const {
	c := &Const{Typ: BoolType, Bits: 1}
	if l.opts.NoSIMD {
		c.Bits = 0
	}
	return c
}

// writeEnabled writes the body of simd.Enabled.
func (l *lowerer) writeEnabled(fn *Func) {
	fn.Locals = nil
	fn.Body = []Stmt{&Return{At: fn.Pos, Value: l.enabled()}}
}

// known returns the value of the call e of the function obj when the options
// of the program decide it: simd.Enabled, runtime.EvidenceBuild,
// runtime.SealBuild, runtime.hasHandler, and what assumed says.
func (l *lowerer) known(e *ast.CallExpr, obj *types.Func) *Const {
	if isEnabled(obj) {
		return l.enabled()
	}
	if isEvidenceBuild(obj) {
		return l.evidenceConst()
	}
	if isSealBuild(obj) {
		return boolConst(l.opts.Seal)
	}
	if isHasHandler(obj) {
		return boolConst(l.prog.Handler != nil)
	}
	if l.assumed(e, obj) {
		return &Const{Typ: BoolType, Bits: 1}
	}
	return nil
}

// decided returns the side of the if statement s that runs, when its
// condition is one call that the options of the program decide. The other
// side is not lowered, so what it alone calls is not in the program.
func (l *lowerer) decided(s *ast.IfStmt) (side ast.Stmt, ok bool) {
	e, isCall := unparen(s.Cond).(*ast.CallExpr)
	if !isCall {
		return nil, false
	}
	name, _ := unparen(e.Fun).(*ast.Ident)
	if q := l.qualified(e.Fun); q != nil {
		name = q
	}
	if name == nil {
		return nil, false
	}
	obj, _ := l.info.Uses[name].(*types.Func)
	c := l.known(e, obj)
	switch {
	case c == nil:
		return nil, false
	case c.Bits != 0:
		return s.Body, true
	}
	return s.Else, true
}

// vecCrypto returns the result of an instruction for cryptography, or calls
// the function of the package simd that does the same with the operations
// that every processor has: with Options.NoSIMD, and in a function that may
// use no feature of this architecture that has the instruction. A feature of
// another kind of processor does nothing (SPEC §5.4): CLMul in a function
// with "//vare:cpu pmull" alone is the function of the package on x86-64.
func (l *lowerer) vecCrypto(f *types.VectorFunc, args []Expr) Expr {
	arch := l.opts.Arch
	if arch == "" {
		arch = "amd64"
	}
	if !l.opts.NoSIMD && (l.fn.CPU|l.opts.CPU)&f.Needs().On(arch) != 0 {
		in := &VecInstr{Name: f.Name(), Typ: vecOf(args[0].Type()), Args: args}
		if c, ok := args[len(args)-1].(*Const); ok {
			in.Args, in.Choice = args[:len(args)-1], int(c.Bits)
		}
		return in
	}
	fn := l.bySymbol[types.SimdPath+"_plain"+f.Name()]
	if fn == nil {
		if l.err == nil {
			l.err = errors.New(TagInstructionMismatch, "the package simd has no function for a processor without an instruction", "instruction", f.Name())
		}
		return zero(args[0].Type())
	}
	return l.callRuntime(l.reach(fn), args...)
}
