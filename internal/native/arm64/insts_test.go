package arm64

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"math/bits"
	"math/rand/v2"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"
)

// A typedCall is a call of a method that writes one instruction, with the
// instruction as Encode takes it.
type typedCall struct {
	method string
	call   func(b *Buf)
	want   ins
}

// typedCalls has every method of insts.go, with each width and each choice in it.
func typedCalls() []typedCall {
	var list []typedCall
	add := func(method string, call func(b *Buf), name string, ops ...Operand) {
		list = append(list, typedCall{method, call, in(name, ops...)})
	}
	x := func(r Reg) Operand { return GP{r, W64} }
	ops3 := map[string]Op3{
		"add": ADD, "sub": SUB, "subs": SUBS, "and": AND, "orr": ORR, "eor": EOR, "bic": BIC,
		"mul": MUL, "sdiv": SDIV, "udiv": UDIV, "lsl": LSLV, "lsr": LSRV, "asr": ASRV,
	}
	for _, w := range []Width{W32, W64} {
		g := func(r Reg) Operand { return GP{r, w} }
		for name, op := range ops3 {
			add("RRR", func(b *Buf) { b.RRR(op, w, X1, X20, X30) }, name, g(X1), g(X20), g(X30))
			add("RRR", func(b *Buf) { b.RRR(op, w, XZR, XZR, X30) }, name, g(XZR), g(XZR), g(X30))
		}
		for name, op := range map[string]Op3{"add": ADD, "subs": SUBS, "and": AND, "bic": BIC} {
			for _, kind := range []ModKind{LSL, LSR, ASR} {
				add("RRRShift", func(b *Buf) { b.RRRShift(op, w, X1, X2, X3, kind, 31) }, name, g(X1), g(X2), g(X3), Mod{kind, 31})
			}
		}
		add("Mvn", func(b *Buf) { b.Mvn(w, X3, X21) }, "mvn", g(X3), g(X21))
		for _, v := range []int64{0, 1, 4095, 4096, 0xfff000} {
			add("AddI", func(b *Buf) { b.AddI(w, SP, X3, v) }, "add", g(SP), g(X3), Imm(v))
			add("AddI", func(b *Buf) { b.AddI(w, X3, SP, -v) }, "add", g(X3), g(SP), Imm(-v))
			add("CmpI", func(b *Buf) { b.CmpI(w, X3, v) }, "cmp", g(X3), Imm(v))
			add("CmpI", func(b *Buf) { b.CmpI(w, SP, v&^0xfff-4096) }, "cmp", g(SP), Imm(v&^0xfff-4096))
		}
		for name, op := range map[string]Op3{"and": AND, "orr": ORR, "eor": EOR} {
			for _, v := range []uint64{1, 0xff, 0x7fffffff, 0x80000001, 0xf0f0f0f0} {
				if w == W64 {
					v |= v << 32
				}
				add("LogicI", func(b *Buf) { b.LogicI(op, w, X4, X5, v) }, name, g(X4), g(X5), Imm(v))
			}
		}
		add("Msub", func(b *Buf) { b.Msub(w, X1, X2, X3, X4) }, "msub", g(X1), g(X2), g(X3), g(X4))
		add("Clz", func(b *Buf) { b.Clz(w, X1, X2) }, "clz", g(X1), g(X2))
		add("Rbit", func(b *Buf) { b.Rbit(w, X1, X2) }, "rbit", g(X1), g(X2))
		for _, by := range []uint8{0, 1, 31, uint8(w)*8 - 1} {
			add("ShiftI", func(b *Buf) { b.ShiftI(LSL, w, X1, X2, by) }, "lsl", g(X1), g(X2), Imm(by))
			add("ShiftI", func(b *Buf) { b.ShiftI(LSR, w, X1, X2, by) }, "lsr", g(X1), g(X2), Imm(by))
			add("ShiftI", func(b *Buf) { b.ShiftI(ASR, w, X1, X2, by) }, "asr", g(X1), g(X2), Imm(by))
		}
		add("CSel", func(b *Buf) { b.CSel(w, X1, X2, X3, LT) }, "csel", g(X1), g(X2), g(X3), LT)
	}
	add("MovR", func(b *Buf) { b.MovR(X1, X30) }, "mov", x(X1), x(X30))
	add("MovSP", func(b *Buf) { b.MovSP(FP, SP) }, "mov", x(FP), x(SP))
	add("MovSP", func(b *Buf) { b.MovSP(SP, FP) }, "mov", x(SP), x(FP))
	add("Umulh", func(b *Buf) { b.Umulh(X1, X2, X3) }, "umulh", x(X1), x(X2), x(X3))
	add("Rev", func(b *Buf) { b.Rev(X1, X2) }, "rev", x(X1), x(X2))
	for i, w := range []Width{W8, W16, W32} {
		add("Extend", func(b *Buf) { b.Extend(w, true, X1, X2) }, []string{"sxtb", "sxth", "sxtw"}[i], x(X1), GP{X2, W32})
		add("Extend", func(b *Buf) { b.Extend(w, false, X1, X2) }, []string{"uxtb", "uxth", "mov"}[i], GP{X1, W32}, GP{X2, W32})
	}
	for c := EQ; c < AL; c++ {
		add("CSet", func(b *Buf) { b.CSet(X7, c) }, "cset", GP{X7, W32}, c)
	}
	add("CallSym", func(b *Buf) { b.CallSym(7) }, "bl", Sym{7, 0})
	add("JumpSym", func(b *Buf) { b.JumpSym(7) }, "b", Sym{7, 0})
	add("CallR", func(b *Buf) { b.CallR(X16) }, "blr", x(X16))
	add("Ret", func(b *Buf) { b.Ret() }, "ret")
	add("Udf", func(b *Buf) { b.Udf() }, "udf", Imm(0))
	add("Nop", func(b *Buf) { b.Nop() }, "nop")
	add("Adrp", func(b *Buf) { b.Adrp(X1, 7, -8) }, "adrp", x(X1), Sym{7, -8})
	add("AddLow", func(b *Buf) { b.AddLow(X1, X2, 7, 8) }, "add", x(X1), x(X2), Lo12{7, 8})

	// The loads and the stores, with each kind of address.
	for _, w := range []Width{W8, W16, W32, W64, W128} {
		mems := []Mem{
			MemB(X9, 0), MemB(SP, int64(w)), MemB(X9, 4095*int64(w)), MemB(X9, -256), MemB(X9, 255), MemB(X9, -int64(w)), MemB(X9, 1),
			{Base: SP, Index: NoReg, Mode: Pre, Disp: -16, Sym: NoSym}, {Base: SP, Index: NoReg, Mode: Post, Disp: 16, Sym: NoSym},
			MemX(X9, X10, 0), MemX(SP, XZR, uint8(w.log())), MemSym(X9, 3, 16),
		}
		for _, m := range mems {
			if w >= W32 {
				add("FLdr", func(b *Buf) { b.FLdr(w, 31, m) }, "ldr", FReg{31, w}, m)
				add("FStr", func(b *Buf) { b.FStr(w, 31, m) }, "str", FReg{31, w}, m)
			}
			if w == W128 {
				continue
			}
			suffix, g := map[Width]string{W8: "b", W16: "h"}[w], GP{X4, max(w, W32)}
			add("Ldr", func(b *Buf) { b.Ldr(w, false, X4, m) }, "ldr"+suffix, g, m)
			add("Str", func(b *Buf) { b.Str(w, X4, m) }, "str"+suffix, g, m)
			if w == W64 {
				add("Ldr", func(b *Buf) { b.Ldr(w, true, X4, m) }, "ldr", g, m)
			} else {
				add("Ldr", func(b *Buf) { b.Ldr(w, true, X4, m) }, "ldrs"+map[Width]string{W8: "b", W16: "h", W32: "w"}[w], x(X4), m)
			}
		}
		if w == W128 {
			continue
		}
		suffix, g, status := map[Width]string{W8: "b", W16: "h"}[w], GP{X4, max(w, W32)}, GP{X5, W32}
		add("Ldaxr", func(b *Buf) { b.Ldaxr(w, X4, X6) }, "ldaxr"+suffix, g, MemB(X6, 0))
		add("Stlxr", func(b *Buf) { b.Stlxr(w, X5, X4, X6) }, "stlxr"+suffix, status, g, MemB(X6, 0))
		add("Ldar", func(b *Buf) { b.Ldar(w, X4, X6) }, "ldar"+suffix, g, MemB(X6, 0))
		add("Stlr", func(b *Buf) { b.Stlr(w, X4, X6) }, "stlr"+suffix, g, MemB(X6, 0))
	}
	for _, d := range []int64{0, -512, 496} {
		for _, mode := range []Mode{Offset, Pre, Post} {
			m := Mem{Base: SP, Index: NoReg, Mode: mode, Disp: d, Sym: NoSym}
			add("Ldp", func(b *Buf) { b.Ldp(FP, LR, m) }, "ldp", x(FP), x(LR), m)
			add("Stp", func(b *Buf) { b.Stp(FP, LR, m) }, "stp", x(FP), x(LR), m)
			add("FLdp", func(b *Buf) { b.FLdp(V16, V17, m) }, "ldp", FReg{V16, W128}, FReg{V17, W128}, m)
			add("FStp", func(b *Buf) { b.FStp(V16, V17, m) }, "stp", FReg{V16, W128}, FReg{V17, W128}, m)
		}
	}

	for _, w := range []Width{W32, W64} {
		f := func(r VReg) Operand { return FReg{r, w} }
		for name, op := range map[string]FOp{"fadd": FADD, "fsub": FSUB, "fmul": FMUL, "fdiv": FDIV} {
			add("FRRR", func(b *Buf) { b.FRRR(op, w, 1, 2, 31) }, name, f(1), f(2), f(31))
		}
		for name, op := range map[string]FOp{"fneg": FNEG, "fsqrt": FSQRT, "fmov": FMOV} {
			add("FRR", func(b *Buf) { b.FRR(op, w, 1, 31) }, name, f(1), f(31))
		}
		add("FMovI", func(b *Buf) { b.FMovI(w, 3, -0.125) }, "fmov", f(3), Float(-0.125))
		add("FMovFrom", func(b *Buf) { b.FMovFrom(w, 3, X9) }, "fmov", f(3), GP{X9, w})
		add("FMovTo", func(b *Buf) { b.FMovTo(w, X9, 3) }, "fmov", GP{X9, w}, f(3))
		add("FCmp", func(b *Buf) { b.FCmp(w, 3, 4) }, "fcmp", f(3), f(4))
		add("FCvt", func(b *Buf) { b.FCvt(w, 3, 4) }, "fcvt", f(3), FReg{4, W32 + W64 - w})
		for _, to := range []Width{W32, W64} {
			add("FToInt", func(b *Buf) { b.FToInt(to, true, w, X9, 4) }, "fcvtzs", GP{X9, to}, f(4))
			add("FToInt", func(b *Buf) { b.FToInt(to, false, w, X9, 4) }, "fcvtzu", GP{X9, to}, f(4))
			add("IntToF", func(b *Buf) { b.IntToF(w, 4, to, true, X9) }, "scvtf", f(4), GP{X9, to})
			add("IntToF", func(b *Buf) { b.IntToF(w, 4, to, false, X9) }, "ucvtf", f(4), GP{X9, to})
		}
	}
	return append(list, typedVectors()...)
}

// typedVectors has every method of insts_neon.go.
func typedVectors() []typedCall {
	var list []typedCall
	add := func(method string, call func(b *Buf), name string, ops ...Operand) {
		list = append(list, typedCall{method, call, in(name, ops...)})
	}
	v := func(r VReg, a Arrangement) Operand { return VecReg{r, a} }
	type sizes struct{ from, to uint8 }
	all, small, floats := sizes{0, 3}, sizes{0, 2}, sizes{2, 3}
	for name, op := range map[string]struct {
		op VOp
		sizes
	}{
		"add": {VADD, all}, "sub": {VSUB, all}, "mul": {VMUL, small}, "addp": {VADDP, all}, "cmeq": {CMEQ, all}, "cmgt": {CMGT, all},
		"cmge": {CMGE, all}, "cmhi": {CMHI, all}, "cmhs": {CMHS, all}, "sqadd": {SQADD, all}, "uqadd": {UQADD, all}, "sqsub": {SQSUB, all},
		"uqsub": {UQSUB, all}, "sshl": {SSHL, all}, "ushl": {USHL, all}, "and": {VAND, sizes{}}, "bic": {VBIC, sizes{}}, "orr": {VORR, sizes{}},
		"eor": {VEOR, sizes{}}, "bsl": {VBSL, sizes{}}, "zip1": {ZIP1, all}, "uzp1": {UZP1, all}, "fadd": {FVADD, floats}, "fsub": {FVSUB, floats},
		"fmul": {FVMUL, floats}, "fdiv": {FVDIV, floats}, "fcmeq": {FCMEQ, floats}, "fcmge": {FCMGE, floats}, "fcmgt": {FCMGT, floats},
	} {
		for size := op.from; size <= op.to; size++ {
			a := Arrangement(size)
			add("VRRR", func(b *Buf) { b.VRRR(op.op, size, 1, 2, 31) }, name, v(1, a), v(2, a), v(31, a))
		}
	}
	for name, op := range map[string]struct {
		op VOp
		sizes
	}{
		"mvn": {VMVN, sizes{}}, "neg": {VNEG, all}, "rev64": {REV64, small}, "fneg": {FVNEG, floats}, "fsqrt": {FVSQRT, floats}, "scvtf": {SCVTF, floats},
		"ucvtf": {UCVTF, floats}, "fcvtzs": {FCVTZS, floats}, "aese": {AESE, sizes{}}, "aesd": {AESD, sizes{}}, "aesmc": {AESMC, sizes{}}, "aesimc": {AESIMC, sizes{}},
	} {
		for size := op.from; size <= op.to; size++ {
			a := Arrangement(size)
			add("VRR", func(b *Buf) { b.VRR(op.op, size, 1, 31) }, name, v(1, a), v(31, a))
		}
	}
	for size := range uint8(4) {
		a, bits, w := Arrangement(size), uint8(8)<<size, Width(1)<<size
		g := GP{X30, max(w, W32)}
		last := uint8(16/w) - 1
		if size < 3 {
			wide, half := a+1, a+B8
			add("VRR", func(b *Buf) { b.VRR(ADDV, size, 1, 31) }, "addv", FReg{1, w}, v(31, a))
			add("VRRR", func(b *Buf) { b.VRRR(UMULL, size, 1, 2, 31) }, "umull", v(1, wide), v(2, half), v(31, half))
			for name, op := range map[string]VOp{"xtn": XTN, "sqxtn": SQXTN} {
				add("VRR", func(b *Buf) { b.VRR(op, size, 1, 31) }, name, v(1, half), v(31, wide))
				add("VRR", func(b *Buf) { b.VRR(op|upper, size, 1, 31) }, name+"2", v(1, a), v(31, wide))
			}
			for name, op := range map[string]VOp{"sshll": SSHLL, "ushll": USHLL} {
				add("VShiftI", func(b *Buf) { b.VShiftI(op, size, 1, 31, 0) }, name, v(1, wide), v(31, half), Imm(0))
				add("VShiftI", func(b *Buf) { b.VShiftI(op|upper, size, 1, 31, bits-1) }, name+"2", v(1, wide), v(31, a), Imm(bits-1))
			}
		}
		add("VShiftI", func(b *Buf) { b.VShiftI(VSHL, size, 1, 31, 0) }, "shl", v(1, a), v(31, a), Imm(0))
		add("VShiftI", func(b *Buf) { b.VShiftI(VSHL, size, 1, 31, bits-1) }, "shl", v(1, a), v(31, a), Imm(bits-1))
		for name, op := range map[string]VOp{"sshr": SSHR, "ushr": USHR} {
			add("VShiftI", func(b *Buf) { b.VShiftI(op, size, 1, 31, 1) }, name, v(1, a), v(31, a), Imm(1))
			add("VShiftI", func(b *Buf) { b.VShiftI(op, size, 1, 31, bits) }, name, v(1, a), v(31, a), Imm(bits))
		}
		add("VDup", func(b *Buf) { b.VDup(size, 1, X30) }, "dup", v(1, a), g)
		for _, i := range []uint8{0, last} {
			add("VDupElem", func(b *Buf) { b.VDupElem(size, 1, 31, i) }, "dup", v(1, a), Elem{31, w, i})
			add("VIns", func(b *Buf) { b.VIns(size, 1, i, X30) }, "ins", Elem{1, w, i}, g)
			add("VInsElem", func(b *Buf) { b.VInsElem(size, 1, i, 31, last-i) }, "ins", Elem{1, w, i}, Elem{31, w, last - i})
			add("VUmov", func(b *Buf) { b.VUmov(size, X30, 1, i) }, "umov", g, Elem{1, w, i})
		}
	}
	add("VRR", func(b *Buf) { b.VRR(FCVTL, 3, 1, 31) }, "fcvtl", v(1, D2), v(31, S2))
	add("VRR", func(b *Buf) { b.VRR(FCVTL|upper, 3, 1, 31) }, "fcvtl2", v(1, D2), v(31, S4))
	add("VRR", func(b *Buf) { b.VRR(FCVTN, 3, 1, 31) }, "fcvtn", v(1, S2), v(31, D2))
	add("VRR", func(b *Buf) { b.VRR(FCVTN|upper, 3, 1, 31) }, "fcvtn2", v(1, S4), v(31, D2))
	add("VRRR", func(b *Buf) { b.VRRR(PMULL, 0, 1, 2, 31) }, "pmull", v(1, Q1), v(2, D1), v(31, D1))
	add("VRRR", func(b *Buf) { b.VRRR(PMULL2, 0, 1, 2, 31) }, "pmull2", v(1, Q1), v(2, D2), v(31, D2))
	add("VMov", func(b *Buf) { b.VMov(1, 31) }, "orr", v(1, B16), v(31, B16), v(31, B16))
	for _, n := range []uint8{0, 1, 0x80, 0xa5, 0xff} {
		add("VMovI", func(b *Buf) { b.VMovI(31, n) }, "movi", v(31, B16), Imm(n))
	}
	add("VExt", func(b *Buf) { b.VExt(1, 2, 31, 15) }, "ext", v(1, B16), v(2, B16), v(31, B16), Imm(15))
	add("VTbl", func(b *Buf) { b.VTbl(1, 2, 1, 31) }, "tbl", v(1, B16), VecList{2, 1}, v(31, B16))
	add("VTbl", func(b *Buf) { b.VTbl(1, 31, 2, 3) }, "tbl", v(1, B16), VecList{31, 2}, v(3, B16))
	return list
}

// TestTypedMethods compares every method with Encode, whose bits are those of the
// assemblers.
func TestTypedMethods(t *testing.T) {
	covered := map[string]bool{}
	for _, c := range typedCalls() {
		covered[c.method] = true
		// The bytes before the instruction show that it changes no others.
		b := Buf{Code: []byte{1, 2, 3, 4}}
		c.call(&b)
		code, fixups := c.want.encode(t)
		for i := range fixups {
			fixups[i].Offset += 4
		}
		if b.Len() != 8 || binary.LittleEndian.Uint32(b.Code[4:]) != code || !slices.Equal(b.Fixups, fixups) {
			t.Errorf("%s: got %x %v, want %s: %08x %v", c.method, b.Code[4:], b.Fixups, c.want, code, fixups)
		}
	}
	var src []byte
	for _, name := range []string{"insts.go", "insts_neon.go"} {
		text, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		src = append(src, text...)
	}
	others := []string{"B", "BCond", "Cbz", "MovI", "Mov32", "Patch32"} // TestLabels, TestMovI and TestMov32 have them
	for _, m := range regexp.MustCompile(`(?m)^func \(b \*Buf\) ([A-Z]\w*)\(`).FindAllSubmatch(src, -1) {
		if name := string(m[1]); !covered[name] && !slices.Contains(others, name) {
			t.Errorf("no test calls %s", name)
		}
	}
}

// moved works out what the instructions leave in x3, for the ones that MovI writes.
func moved(t *testing.T, code []byte) uint64 {
	t.Helper()
	var x uint64
	for ; len(code) > 0; code = code[4:] {
		op := binary.LittleEndian.Uint32(code)
		half, at := uint64(op>>5&0xffff), op>>21&3*16
		mask := uint64(math.MaxUint32)
		if op>>31 != 0 {
			mask = math.MaxUint64
		}
		switch op & 0x7f800000 {
		case 0x52800000:
			x = half << at
		case 0x12800000:
			x = ^(half << at) & mask
		case 0x72800000:
			x = x&^(0xffff<<at) | half<<at
		case 0x32000000:
			x = decodeMask(op) & mask
			if op>>5&31 != 31 {
				t.Fatalf("%08x is an orr with another register than xzr", op)
			}
		default:
			t.Fatalf("%08x is no move of a number", op)
		}
		if op&31 != 3 {
			t.Fatalf("%08x writes another register", op)
		}
	}
	return x
}

// decodeMask returns the number of an operation on bits, by the words of the
// manual (DecodeBitMasks): S+1 ones, rotated right by R in a piece of a size that
// the bits above those of S say, repeated.
func decodeMask(op uint32) uint64 {
	n, r, s := op>>22&1, int(op>>16&63), op>>10&63
	size := 1 << (bits.Len32(n<<6|^s&63) - 1)
	ones := int(s)&(size-1) + 1
	r &= size - 1
	var v uint64
	for i := range 64 {
		if (i%size+r)%size < ones {
			v |= 1 << i
		}
	}
	return v
}

// TestMovI checks what each sequence leaves in the register and how many
// instructions it has.
func TestMovI(t *testing.T) {
	tests := map[int64]int{
		0: 1, 1: 1, -1: 1, 0xffff: 1, 0x10000: 1, 0x10001: 1, 0x12345: 2, -2: 1, -65536: 1, -65537: 1, 0x12345678: 2, 0x5555555555555555: 1,
		0xffffffff: 1, 0xfffffffe: 1, 0xffff1234: 1, 0x7fffffffffffffff: 1, -1 << 63: 1, 0x123400000000: 1, 0x1234_0000_5678: 2,
		0x1234_5678_9abc: 3, 0x1234_5678_9abc_def0: 4, -0x1234_5678: 2, -0x1234_5678_9abc: 3, 0x1234_ffff_ffff_5678: 2, 0x1234_ffff_0000_5678: 3,
		0x1234_0000_0000_ffff: 2, 0x1234_0000_ffff_0000: 2, // two pieces of zeros and one of ones
		0x1234_5678_ffff_1abc: 3,
	}
	check := func(v int64, want int) {
		t.Helper()
		var b Buf
		b.MovI(X3, v)
		if got := moved(t, b.Code); got != uint64(v) || want != 0 && b.Len() != 4*want || b.Len() > 16 {
			t.Errorf("%#x: %x makes %#x in %d instructions, want %d", v, b.Code, got, b.Len()/4, want)
		}
	}
	for v, want := range tests {
		check(v, want)
	}
	for _, v := range limits {
		check(v, 0)
	}
	r := rand.New(rand.NewPCG(1, 2))
	for range 20000 {
		check(int64(r.Uint64()>>r.IntN(64)), 0)
	}
}

// TestMov32 checks the move whose number is known later.
func TestMov32(t *testing.T) {
	var b Buf
	b.Nop()
	at := b.Mov32(X3, 0xffffffff)
	b.Patch32(at, 0x89abcdef)
	if got := moved(t, b.Code[4:]); at != 4 || b.Len() != 12 || got != 0x89abcdef {
		t.Errorf("%x at %d makes %#x", b.Code, at, got)
	}
}

// TestMaskNumber checks every number that the operations on bits have, and that
// they have no others.
func TestMaskNumber(t *testing.T) {
	for _, w := range []Width{W32, W64} {
		known := map[uint64]bool{}
		for size := 2; size <= int(w)*8; size *= 2 {
			for ones := 1; ones < size; ones++ {
				for rotate := range size {
					var v uint64
					for i := range int(w) * 8 {
						if (i%size+rotate)%size < ones {
							v |= 1 << i
						}
					}
					field, ok := MaskNumber(v, w)
					got := decodeMask(field)
					if w == W32 {
						got &= math.MaxUint32
						ok = ok && field&(1<<22) == 0
					}
					if !ok || got != v || field&^(1<<22|0xfff<<10) != 0 {
						t.Fatalf("%#x of %d bits: %#x, %v, which is %#x", v, w*8, field, ok, got)
					}
					known[v] = true
				}
			}
		}
		if want := map[Width]int{W32: 1302, W64: 5334}[w]; len(known) != want {
			t.Errorf("%d numbers of %d bits, want %d", len(known), w*8, want)
		}
		// One bit more or less makes no other number of the kind but the known.
		all := uint64(math.MaxUint64) >> (64 - 8*w)
		for v := range known {
			for i := range int(w) * 8 {
				x := v ^ 1<<i
				if _, ok := MaskNumber(x, w); ok != known[x] {
					t.Fatalf("%#x of %d bits: %v", x, w*8, ok)
				}
			}
		}
		for _, v := range []uint64{0, all} {
			if _, ok := MaskNumber(v, w); ok {
				t.Errorf("%#x of %d bits is one", v, w*8)
			}
		}
	}
}

// TestNumbersThatDoNotFit checks that the methods that report whether an
// instruction has a number write nothing when it has none.
func TestNumbersThatDoNotFit(t *testing.T) {
	var b Buf
	for _, v := range []int64{4097, -4097, 1 << 24, -1 << 24, math.MaxInt64, math.MinInt64} {
		if b.AddI(W64, X0, X1, v) || b.CmpI(W64, X0, v) || b.Len() != 0 {
			t.Errorf("%d is the number of an add: %x", v, b.Code)
		}
	}
	if b.LogicI(AND, W64, X0, X1, 5) || b.LogicI(AND, W32, X0, X1, 0xffffffff) || b.Len() != 0 {
		t.Errorf("5 is the number of an and: %x", b.Code)
	}
	for _, v := range []float64{0, 0.1, 32, 0.0625, 1.03125, math.Inf(1), math.NaN()} {
		if b.FMovI(W64, 0, v) || b.Len() != 0 {
			t.Errorf("%v is the number of an fmov: %x", v, b.Code)
		}
	}
	for _, tt := range []struct {
		w    Width
		disp int64
		want bool
	}{
		{W64, 0, true}, {W64, 32760, true}, {W64, 32768, false}, {W64, 256, true}, {W64, 257, false}, {W64, 255, true}, {W64, -256, true}, {W64, -257, false},
		{W8, 4095, true}, {W8, 4096, false}, {W16, 8190, true}, {W32, 16380, true}, {W32, 16382, false}, {W128, 65520, true}, {W128, 65536, false},
	} {
		if got := Reaches(tt.w, tt.disp); got != tt.want {
			t.Errorf("a move of %d bytes reaches %d: %v", tt.w, tt.disp, got)
		}
	}
}

// TestLabels checks the distances at the limits of each kind of jump, forwards and
// backwards, and that one more is too far.
func TestLabels(t *testing.T) {
	kinds := []struct {
		name string
		bits uint
		call func(b *Buf, l Label)
		op   uint32
		at   uint
	}{
		{"B", 26, func(b *Buf, l Label) { b.B(l) }, 0x14000000, 0},
		{"BCond", 19, func(b *Buf, l Label) { b.BCond(GT, l) }, 0x5400000c, 5},
		{"Cbz", 19, func(b *Buf, l Label) { b.Cbz(W64, X3, false, l) }, 0xb4000003, 5},
		{"Cbnz", 19, func(b *Buf, l Label) { b.Cbz(W32, X3, true, l) }, 0x35000003, 5},
		{"tbz", 14, func(b *Buf, l Label) { _ = b.Encode("tbz", GP{X3, W64}, Imm(33), l) }, 0xb6080003, 5},
		{"tbz of an even bit", 14, func(b *Buf, l Label) { _ = b.Encode("tbz", GP{X3, W64}, Imm(32), l) }, 0xb6000003, 5},
		{"adr", 19, func(b *Buf, l Label) { _ = b.Encode("adr", GP{X3, W64}, l) }, 0x10000003, 5},
	}
	for _, k := range kinds {
		t.Run(k.name, func(t *testing.T) {
			check := func(b *Buf, at int, words int, ok bool) {
				t.Helper()
				err := b.FinishLabels()
				if !ok {
					appErr, is := errors.FromError(err)
					if !is || !appErr.HasRoute("Buf.FinishLabels.LabelTooFar") {
						t.Errorf("a distance of %d: %v", words, err)
					}
					if err := b.FinishLabels(); err != nil {
						t.Errorf("the mistake stays: %v", err)
					}
					return
				}
				if err != nil {
					t.Fatal(err)
				}
				want := k.op | uint32(words)&(1<<k.bits-1)<<k.at
				if got := binary.LittleEndian.Uint32(b.Code[at:]); got != want {
					t.Errorf("a distance of %d: got %08x, want %08x", words, got, want)
				}
			}
			most := 1<<(k.bits-1) - 1
			for _, words := range []int{0, 1, 2, most, most + 1} {
				if words > 0 {
					var b Buf
					l := b.NewLabel()
					k.call(&b, l)
					b.Code = append(b.Code, make([]byte, 4*(words-1))...)
					b.Bind(l)
					check(&b, 0, words, words <= most)
				}
				var b Buf
				l := b.NewLabel()
				b.Bind(l)
				b.Code = append(b.Code, make([]byte, 4*(words+1))...)
				at := b.Len()
				k.call(&b, l)
				check(&b, at, -words-1, words <= most)
			}
		})
	}

	// Several jumps wait for several labels.
	var b Buf
	one, two := b.NewLabel(), b.NewLabel()
	b.B(one)
	b.B(two)
	b.B(one)
	b.Bind(two)
	b.B(two)
	b.Bind(one)
	b.B(one)
	if err := b.FinishLabels(); err != nil {
		t.Fatal(err)
	}
	for i, want := range []uint32{0x14000004, 0x14000002, 0x14000002, 0x14000000, 0x14000000} {
		if got := binary.LittleEndian.Uint32(b.Code[4*i:]); got != want {
			t.Errorf("jump %d: got %08x, want %08x", i, got, want)
		}
	}

	// A jump does not reach data between the instructions.
	l := b.NewLabel()
	b.B(l)
	b.Code = append(b.Code, 0)
	b.Bind(l)
	if err := b.FinishLabels(); err == nil {
		t.Error("a jump goes to a place that is no instruction")
	}

	// The address of such data is one that adr gives.
	b.Reset()
	l = b.NewLabel()
	if err := b.Encode("adr", GP{X3, W64}, l); err != nil {
		t.Fatal(err)
	}
	b.Code = append(b.Code, 0)
	b.Bind(l)
	if err := b.FinishLabels(); err != nil {
		t.Fatal(err)
	}
	if got := binary.LittleEndian.Uint32(b.Code); got != 0x30000023 {
		t.Errorf("adr of a place 5 bytes behind it: got %08x, want 30000023", got)
	}
}

// TestCond checks the opposites and the names.
func TestCond(t *testing.T) {
	want := "eq ne hs lo mi pl vs vc hi ls ge lt gt le"
	names := strings.Fields(want)
	for i, name := range names {
		if c := Cond(i); c.String() != name || c.Not().String() != names[i^1] {
			t.Errorf("%v and its opposite %v", c, c.Not())
		}
	}
	if AL.String() != "al" || Cond(15).String() != "Cond(15)" {
		t.Errorf("%v, %v", AL, Cond(15))
	}
}

// TestErrors checks what Encode says of operands that an instruction does not
// take, and which of them it blames.
// covers front: VR-3318
func TestErrors(t *testing.T) {
	var b Buf
	x, w := func(r Reg) Operand { return GP{r, W64} }, func(r Reg) Operand { return GP{r, W32} }
	d, s := func(r VReg) Operand { return FReg{r, W64} }, func(r VReg) Operand { return FReg{r, W32} }
	mode := func(base Reg, m Mode, disp int64) Operand {
		return Mem{Base: base, Index: NoReg, Mode: m, Disp: disp, Sym: NoSym}
	}
	tests := []struct {
		in      ins
		operand int
		text    string
	}{
		{in("add", x(X1), x(X2)), -1, "an operand is missing"},
		{in("add", x(X1)), -1, "missing"},
		{in("add", x(X1), x(X2), x(X3), Mod{LSL, 1}, Imm(1)), 4, "one operand more"},
		{in("mul", x(X1), w(X2), x(X3)), 1, "different sizes"},
		{in("mul", w(X1), w(X2), x(X3)), 2, "different sizes"},
		{in("add", w(X1), w(X2), x(X3)), 2, "different sizes"},
		{in("add", x(X1), x(X2), w(X3)), -1, "missing"},
		{in("add", x(X1), x(X2), x(SP)), 2, "takes no stack pointer here"},
		{in("add", x(X1), x(X2), d(3)), 2, "takes no register d3 here"},
		{in("add", x(X1), x(X2), Imm(4097)), 2, "12 bits with 12 zeros"},
		{in("cmp", x(SP), Imm(4097)), 1, "12 bits with 12 zeros"},
		{in("add", x(X1), x(X2), Imm(4096), Mod{LSL, 12}), 3, "more than 12 bits"},
		{in("add", x(X1), x(X2), Imm(1), Mod{LSL, 3}), 3, "lsl #0 or lsl #12"},
		{in("add", x(X1), x(X2), x(X3), Mod{ROR, 3}), 3, "takes no shift or extension here"},
		{in("add", w(X1), w(X2), w(X3), Mod{LSL, 32}), 3, "by 0 to 31 bits"},
		{in("add", x(X1), x(X2), w(X3), Mod{UXTB, 5}), 3, "0 to 4 bits"},
		{in("add", x(X1), x(X2), w(X3), Mod{SXTX, 1}), 3, "different sizes"},
		{in("add", x(X1), x(X2), x(X3), Mod{SXTB, 1}), 3, "different sizes"},
		{in("add", x(40), x(X2), x(X3)), 0, "no such register"},
		{in("add", w(X1), w(X2), Lo12{1, 0}), 2, "takes no name here"},
		{in("adds", x(SP), x(X2), Imm(1)), 0, "stack pointer cannot stand here"},
		{in("mul", x(SP), x(X2), x(X3)), 0, "stack pointer cannot stand here"},
		{in("umulh", w(X1), x(X2), x(X3)), 0, "a register of 64 bits is expected"},
		{in("umulh", Imm(1), x(X2), x(X3)), 0, "a register is expected"},
		{in("and", x(X1), x(X2), Imm(5)), 2, "no run of ones"},
		{in("tst", x(X2), Imm(5)), 1, "no run of ones"},
		{in("mov", x(X1), Imm(0x12345)), 1, "no single instruction"},
		{in("mov", w(X1), Imm(1<<32)), 1, "does not fit in the register"},
		{in("mov", x(SP), Imm(5)), 1, "no single instruction"},
		{in("movz", x(X1), Imm(65536)), 1, "from 0 to 65535"},
		{in("movz", x(X1), x(X2)), 1, "a number is expected"},
		{in("movz", w(X1), Imm(1), Mod{LSL, 32}), 2, "lsl #0 or #16"},
		{in("movk", x(X1), Imm(1), Mod{LSL, 8}), 2, "lsl #0 or #16"},
		{in("lsl", w(X1), w(X2), Imm(32)), 2, "from 0 to 31"},
		{in("lsr", x(X1), x(X2), Imm(-1)), 2, "from 0 to 63"},
		{in("extr", w(X1), w(X2), w(X3), Imm(32)), 3, "from 0 to 31"},
		{in("ubfx", x(X1), x(X2), Imm(60), Imm(5)), 3, "ends in the register"},
		{in("bfi", x(X1), x(X2), Imm(60), Imm(5)), 3, "ends in the register"},
		{in("bfi", x(X1), x(X2), Imm(6), Imm(0)), 3, "at least one bit"},
		{in("csel", x(X1), x(X2), x(X3), Imm(0)), 3, "a condition is expected"},
		{in("cset", x(X1), AL), 1, "al has no opposite"},
		{in("ccmp", x(X1), Imm(32), Imm(0), EQ), 1, "from 0 to 31"},
		{in("ccmp", x(X1), Imm(31), Imm(16), EQ), 2, "from 0 to 15"},
		{in("b", Imm(8)), 0, "takes no number 8"},
		{in("b.eq", Sym{1, 0}), 0, "a label of the same section is expected"},
		{in("tbz", w(X1), Imm(32), Label(1)), 1, "from 0 to 31"},
		{in("br", w(X1)), 0, "a register of 64 bits is expected"},
		{in("dmb", Imm(1)), 0, "a barrier is expected"},
		{in("dmb", Barrier(16)), 0, "a barrier is expected"},
		{in("ldr", w(X1), MemB(X2, 16384)), 1, "a multiple of 4 up to 16380"},
		{in("ldr", x(X1), MemB(X2, 257)), 1, "from -256 to 255"},
		{in("ldr", x(X1), MemB(XZR, 0)), 1, "the base of an address"},
		{in("ldr", x(X1), mode(X2, Pre, 256)), 1, "from -256 to 255"},
		{in("ldr", x(X1), mode(X1, Post, 8)), 1, "the base of the address changes"},
		{in("ldr", x(X1), MemX(X2, X3, 2)), 1, "shifted by 0 or 3 bits"},
		{in("ldr", x(X1), MemX(X2, SP, 0)), 1, "the index is a register"},
		{in("ldr", x(X1), Mem{Base: X2, Index: X3, Ext: UXTB, Sym: NoSym}), 1, "uxtw, sxtw or sxtx"},
		{in("ldr", x(X1), Mem{Base: X2, Index: X3, Disp: 8, Sym: NoSym}), 1, "not both"},
		{in("ldr", x(X1), Mem{Base: X2, Index: NoReg, Mode: Pre, Sym: 1}), 1, "leaves its base"},
		{in("ldr", x(X1), x(X2)), 1, "takes no register of 64 bits here"},
		{in("ldr", FReg{32, W64}, MemB(X2, 0)), 0, "no such register"},
		{in("ldrb", x(X1), MemB(X2, 0)), 0, "a register of 32 bits is expected"},
		{in("ldur", x(X1), MemB(X2, 256)), 1, "from -256 to 255"},
		{in("stp", x(X1), w(X2), MemB(X2, 0)), 1, "takes no register of 32 bits here"},
		{in("stp", x(X1), x(X2), MemB(X3, 512)), 2, "a multiple of 8 from -512 to 504"},
		{in("stp", x(X1), x(X2), MemB(X3, 4)), 2, "a multiple of 8"},
		// The first symbol of a file has the number 0.
		{in("ldr", x(X1), Mem{Base: X2, Index: X3, Sym: 0}), 1, "not both"},
		{in("ldr", x(X1), Mem{Base: X2, Index: NoReg, Mode: Pre, Sym: 0}), 1, "leaves its base"},
		{in("ldur", x(X1), MemSym(X2, 0, 0)), 1, "from -256 to 255"},
		{in("stp", x(X1), x(X2), MemSym(X3, 0, 0)), 2, "a multiple of 8 from -512 to 504"},
		{in("ldxr", x(X1), MemSym(X3, 0, 0)), 1, "a register alone"},
		{in("ldp", x(X1), x(X1), MemB(X3, 0)), 2, "the same"},
		{in("ldp", d(1), d(1), MemB(X3, 0)), 2, "the same"},
		{in("ldp", x(X1), x(X2), mode(X2, Post, 16)), 2, "the base of the address changes"},
		{in("stp", x(X2), x(X1), mode(X2, Pre, 16)), 2, "the base of the address changes"},
		{in("ldxr", x(X1), MemB(X3, 8)), 1, "a register alone"},
		{in("stxr", w(X1), x(X1), MemB(X3, 0)), 2, "cannot be another one"},
		{in("stlxr", w(X3), x(X1), MemB(X3, 0)), 2, "cannot be another one"},
		{in("stxr", x(X1), x(X2), MemB(X3, 0)), 0, "takes no register of 64 bits here"},
		{in("fadd", d(1), d(2), s(3)), 2, "different sizes"},
		{in("fadd", FReg{1, W128}, d(2), d(3)), 0, "another size"},
		{in("fadd", x(X1), d(2), d(3)), 0, "takes no register of 64 bits here"},
		{in("fdiv", d(1), d(2), VecReg{3, D2}), 2, "takes no vector register here"},
		{in("cmeq", VecReg{1, S2}, VecReg{2, S2}, VecReg{3, S2}), 0, "does not take the arrangement 2s"},
		{in("cmeq", VecReg{1, S4}, VecReg{2, D2}, VecReg{3, S4}), 1, "expected as 4s"},
		{in("cmeq", VecReg{1, S4}, VecReg{2, S4}, d(3)), 2, "a vector register is expected"},
		{in("cmeq", VecReg{32, S4}, VecReg{2, S4}, VecReg{3, S4}), 0, "no such register"},
		{in("umax", VecReg{1, D2}, VecReg{2, D2}, VecReg{3, D2}), 0, "does not take the arrangement 2d"},
		{in("fcmeq", VecReg{1, H8}, VecReg{2, H8}, VecReg{3, H8}), 0, "does not take the arrangement 8h"},
		{in("umull", VecReg{1, B16}, VecReg{2, B8}, VecReg{3, B8}), 0, "does not take the arrangement 16b"},
		{in("umull", VecReg{1, H8}, VecReg{2, B16}, VecReg{3, B8}), 1, "takes no vector register here"},
		{in("umull2", VecReg{1, H8}, VecReg{2, B8}, VecReg{3, B8}), 1, "expected as 16b"},
		{in("xtn", VecReg{1, B16}, VecReg{2, H8}), 0, "does not take the arrangement 16b"},
		{in("xtn2", VecReg{1, B16}, VecReg{2, S4}), 1, "expected as 8h"},
		{in("shl", VecReg{1, B16}, VecReg{2, B16}, Imm(8)), 2, "from 0 to 7"},
		{in("sshr", VecReg{1, D2}, VecReg{2, D2}, Imm(0)), 2, "from 1 to 64"},
		{in("ushr", VecReg{1, H8}, VecReg{2, H8}, Imm(17)), 2, "from 1 to 16"},
		{in("sshll", VecReg{1, D2}, VecReg{2, S2}, Imm(32)), 2, "from 0 to 31"},
		{in("addv", d(1), VecReg{2, D2}), 0, "8, 16 or 32 bits"},
		{in("addv", s(1), VecReg{2, H8}), 1, "expected as 4s"},
		{in("ins", Elem{1, W32, 4}, w(X2)), 0, "no such element"},
		{in("ins", Elem{1, W32, 1}, x(X2)), 1, "takes no register of 64 bits here"},
		{in("ins", Elem{1, W64, 1}, Elem{2, W32, 1}), 1, "the elements have different sizes"},
		{in("umov", w(X1), Elem{1, W64, 1}), 1, "another size"},
		{in("umov", x(X1), Elem{1, W32, 1}), 1, "another size"},
		{in("dup", VecReg{1, S4}, Elem{1, W16, 1}), 1, "the elements have different sizes"},
		{in("ext", VecReg{1, B16}, VecReg{2, B16}, VecReg{3, B16}, Imm(16)), 3, "from 0 to 15"},
		{in("tbl", VecReg{1, B16}, VecList{2, 3}, VecReg{3, B16}), 1, "one or two registers"},
		{in("tbl", VecReg{1, B16}, VecList{2, 0}, VecReg{3, B16}), 1, "one or two registers"},
		{in("tbl", VecReg{1, B16}, VecList{32, 1}, VecReg{3, B16}), 1, "one or two registers"},
		{in("tbl", VecReg{1, B16}, VecReg{2, B16}, VecReg{3, B16}), 1, "in braces are expected"},
		{in("umov", w(X1), Elem{32, W8, 0}), 1, "no such element"},
		{in("addv", FReg{32, W32}, VecReg{2, S4}), 0, "no such register"},
		{in("movi", VecReg{1, B16}, Imm(256)), 1, "from 0 to 255"},
		{in("fcvt", d(1), d(2)), 1, "another size"},
		{in("fmov", d(1), Float(0.1)), 1, "16 to 31 sixteenths"},
		{in("fmov", d(1), w(X2)), 1, "takes no register of 32 bits"},
		{in("fcmp", d(1), Float(1)), 1, "takes no number 1.0"},
		{in("ret", x(X1), x(X2)), 1, "one operand more"},
	}
	b.NewLabel()
	for _, tt := range tests {
		err := b.Encode(tt.in.name, tt.in.ops...)
		appErr, ok := errors.FromError(err)
		if !ok {
			t.Errorf("%s: expected *errors.Error, got %T", tt.in, err)
			continue
		}
		if !appErr.HasRoute("Buf.Encode.BadOperand") {
			t.Errorf("%s: unexpected failure path: %s", tt.in, appErr.Route())
		}
		if appErr.Metadata["operand"] != tt.operand || !strings.Contains(appErr.Message, tt.text) {
			t.Errorf("%s: operand %v: %s; want operand %d: %s", tt.in, appErr.Metadata["operand"], appErr.Message, tt.operand, tt.text)
		}
		if b.Len() != 0 || len(b.Fixups) != 0 {
			t.Fatalf("%s: the buffer is not as it was: %x", tt.in, b.Code)
		}
	}
	appErr, ok := errors.FromError(b.Encode("movabs", x(X1)))
	if !ok || !appErr.HasRoute("Buf.Encode.UnknownInstruction") {
		t.Errorf("movabs: got %v", appErr)
	}

	b.Nop()
	b.B(b.NewLabel())
	appErr, ok = errors.FromError(b.FinishLabels())
	if !ok || !appErr.HasRoute("Buf.FinishLabels.UnboundLabel") {
		t.Fatalf("FinishLabels: %v", appErr)
	}
	if appErr.Metadata["label"] != 2 || appErr.Metadata["offset"] != 4 {
		t.Errorf("metadata = %v", appErr.Metadata)
	}
	b.Reset()
	if err := b.FinishLabels(); err != nil || b.Len() != 0 {
		t.Errorf("after Reset: %v, %d bytes", err, b.Len())
	}
}

// TestBindTwice checks that a label that gets two places is a panic: a mistake of
// the code generator that would give a wrong program.
func TestBindTwice(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("no panic")
		}
	}()
	var b Buf
	l := b.NewLabel()
	b.Bind(l)
	b.Bind(l)
}

// TestApply checks the values and the limits of the kinds of fixups.
func TestApply(t *testing.T) {
	const here = 0x400000
	tests := []struct {
		kind          FixKind
		addend        int64
		place, target uint64
		want          uint64 // the bits, when it fits
		ok            bool
	}{
		{Abs64, 8, 0, 0x1122334455667700, 0x1122334455667708, true},
		{Abs32, 1, 0, 0x401000, 0x401001, true},
		{Abs32, 1, 0, math.MaxUint32, 0, false},
		{Call26, 0, here, here + 4, 1, true},
		{Call26, 0, here, here - 4, 1<<26 - 1, true},
		{Call26, 0, here, here + 1<<27 - 4, 1<<25 - 1, true},
		{Call26, 0, here, here + 1<<27, 0, false},
		{Jump26, 0, 1 << 30, 1<<30 - 1<<27, 1 << 25, true},
		{Jump26, 0, 1 << 30, 1<<30 - 1<<27 - 4, 0, false},
		{Jump26, 4, here, here, 1, true},
		{Jump26, 2, here, here, 0, false},
		{Page21, 0, here + 0xffc, here + 0xfff, 0, true},
		{Page21, 0, here + 0xffc, here + 0x1000, 1 << 29, true},
		{Page21, 1, here + 0xffc, here + 0xfff, 1 << 29, true},
		{Page21, 0, here, here + 0x7000, 3<<29 | 1<<5, true},
		{Page21, 0, here, here - 1, 3<<29 | (1<<19-1)<<5, true},
		{Page21, 0, 0, 1<<32 - 1, 3<<29 | (1<<18-1)<<5, true},
		{Page21, 0, 0, 1 << 32, 0, false},
		{Page21, 0, 1 << 32, 0, 1 << 23, true},
		{Page21, 0, 1<<32 + 0x1000, 0, 0, false},
		{Add12, 1, 0, here + 0xffe, 0xfff << 10, true},
		{Mem8, 0, 0, here + 0xfff, 0xfff << 10, true},
		{Mem16, 0, 0, here + 0xffe, 0x7ff << 10, true},
		{Mem16, 1, 0, here + 0xffe, 0, false},
		{Mem32, 0, 0, here + 0xffc, 0x3ff << 10, true},
		{Mem64, 0, 0, here + 0xff8, 0x1ff << 10, true},
		{Mem64, 4, 0, here, 0, false},
		{Mem128, 0, 0, here + 0xff0, 0xff << 10, true},
	}
	for _, tt := range tests {
		code := make([]byte, 16)
		f := Fixup{Offset: 4, Kind: tt.kind, Addend: tt.addend}
		ok := f.Apply(code, tt.place, tt.target)
		want := make([]byte, 16)
		if tt.ok {
			binary.LittleEndian.PutUint64(want[4:], tt.want)
		}
		if ok != tt.ok || !bytes.Equal(code, want) {
			t.Errorf("kind %d, %#x to %#x%+d: %v, %x, want %x", tt.kind, tt.place, tt.target, tt.addend, ok, code, want)
		}
	}
	if Abs64.Size() != 8 || Abs32.Size() != 4 || Page21.Size() != 4 {
		t.Error("wrong sizes")
	}
	// The other bits of the instruction stay.
	code := binary.LittleEndian.AppendUint32(nil, 0x9000001f)
	Fixup{Kind: Page21}.Apply(code, 0, 0x3000)
	if got := binary.LittleEndian.Uint32(code); got != 0xf000001f {
		t.Errorf("got %08x", got)
	}
}

// TestTexts checks what is printed of operands that no instruction has, or that are the
// first of their kind: they stand in the messages about a mistake in a file of assembly.
func TestTexts(t *testing.T) {
	for _, tt := range []struct {
		x    fmt.Stringer
		want string
	}{
		{MemSym(X1, 0, 8), "[x1, " + Lo12{0, 8}.String() + "]"},
		{ModKind(12), "ModKind(12)"},
		{GP{Reg(40), W64}, "Reg(40)"},
		{FReg{32, W64}, "VReg(32)"},
		{FReg{3, 3}, "VReg(3)"},
		{Arrangement(9), "Arrangement(9)"},
		{Label(7), "label7"},
	} {
		if got := tt.x.String(); got != tt.want {
			t.Errorf("%#v is %q, want %q", tt.x, got, tt.want)
		}
	}
}

// TestLookup checks that every register, condition, barrier and shift is found by
// the name it prints.
func TestLookup(t *testing.T) {
	for name, r := range registers {
		if got, ok := LookupReg(name); !ok || got != r || got.String() != name && name != "lr" && name != "fp" {
			t.Errorf("%s: got %v, %v", name, got, ok)
		}
	}
	if want := 2*33 + 2 + 5*32 + 9*32; len(registers) != want {
		t.Errorf("%d registers, want %d", len(registers), want)
	}
	for _, name := range []string{"", "X1", "x31", "w31", "r1", "d32", "v1", "zr", "x01", "v1.3s", "v32.4s", "v1.s"} {
		if r, ok := LookupReg(name); ok {
			t.Errorf("%q is the register %v", name, r)
		}
	}
	for name, want := range map[string]Operand{"eq": EQ, "cs": HS, "cc": LO, "al": AL, "ish": ISH, "ishst": ISHST, "ishld": ISHLD, "sy": SY} {
		if got, ok := LookupWord(name); !ok || got != want {
			t.Errorf("%s: got %v, %v", name, got, ok)
		}
	}
	if x, ok := LookupWord("nv"); ok {
		t.Errorf("nv is %v", x)
	}
	if e, ok := LookupElem("v31.h"); !ok || e != (Elem{31, W16, 0}) || len(elements) != 4*32 {
		t.Errorf("v31.h is %v, %v, and there are %d", e, ok, len(elements))
	}
	for k := LSL; k <= SXTX; k++ {
		if got, ok := LookupMod(k.String()); !ok || got != k {
			t.Errorf("%v: got %v, %v", k, got, ok)
		}
	}
	if x, ok := LookupMod("rrx"); ok {
		t.Errorf("rrx is %v", x)
	}
	if !IsInstruction("b.eq") || !IsInstruction("adrp") || IsInstruction("x1") {
		t.Error("IsInstruction is wrong")
	}
}

// function writes about 100 instructions like those of a compiled function.
func function(b *Buf) error {
	end := b.NewLabel()
	b.Stp(FP, LR, Mem{Base: SP, Index: NoReg, Mode: Pre, Disp: -96, Sym: NoSym})
	b.MovSP(FP, SP)
	for i := range int64(10) {
		l := b.NewLabel()
		b.Ldr(W64, false, X0, MemB(FP, 16+8*i))
		b.MovI(X1, i*1000)
		b.RRR(ADD, W64, X0, X0, X1)
		b.CmpI(W64, X0, 100)
		b.BCond(LT, l)
		b.CallSym(int32(i))
		b.Bind(l)
		b.Str(W64, X0, MemB(FP, 16+8*i))
	}
	b.B(end)
	b.Bind(end)
	b.Ldp(FP, LR, Mem{Base: SP, Index: NoReg, Mode: Post, Disp: 96, Sym: NoSym})
	b.Ret()
	return b.FinishLabels()
}

// TestNoAllocation checks that writing instructions into a buffer that has grown
// takes no memory.
func TestNoAllocation(t *testing.T) {
	var b Buf
	n := testing.AllocsPerRun(100, func() {
		b.Reset()
		if err := function(&b); err != nil {
			t.Fatal(err)
		}
	})
	if n != 0 {
		t.Errorf("%v allocations", n)
	}
}

// BenchmarkProgram writes 1000 functions, about 80,000 instructions.
func BenchmarkProgram(b *testing.B) {
	var buf Buf
	for b.Loop() {
		buf.Reset()
		for range 1000 {
			if err := function(&buf); err != nil {
				b.Fatal(err)
			}
		}
	}
}
