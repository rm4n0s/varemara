package amd64

import (
	"bytes"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// try calls f on an empty buffer and reports whether it panicked.
func try(f func(b *Buf)) (b Buf, panicked bool) {
	defer func() { panicked = recover() != nil }()
	f(&b)
	return
}

// TestVecMethods calls the general methods for vectors with every VecOp: each
// writes what Encode writes for the same operands, and panics where Encode
// says that the instruction does not have them.
func TestVecMethods(t *testing.T) {
	m := MemBI(R13, RCX, 4, -8)
	const n = 5
	count := 0
	for i := range vecTable {
		in := &vecTable[i]
		op := in.op
		if in.form >= vecMask && in.form != vecXMM0 && in.form != vecIns128 && in.form != vecMasked {
			continue // TestVecOwnMethods has them
		}
		for _, mode := range []vecMode{{false, L128}, {true, L128}, {true, L256}} {
			l := mode.l
			name := in.name
			if mode.vex && op&vecSSE != 0 {
				name = "v" + name
			} else if !mode.vex && op&vecSSE == 0 {
				name = "-" // which Encode does not know
			}
			// args makes the operands from registers and what stands behind
			// them, as many vectors as the form has.
			args := func(ops ...Operand) []Operand {
				var a []arg
				for _, o := range ops {
					if _, ok := o.(Imm); !ok || op&vecImm == 0 {
						a = append(a, o.arg())
					}
				}
				for i, o := range ops {
					if x, ok := o.(XReg); ok && l == L256 && i != in.form.alwaysX(a) {
						ops[i] = YReg(x)
					}
				}
				return ops
			}
			mem := Ptr{0, m}
			if in.form == vecNarrow {
				mem.Size = in.memSize(l)
			}
			type call struct {
				method string
				call   func(b *Buf)
				ops    []Operand
			}
			calls := []call{
				{"VecXX", func(b *Buf) { b.VecXX(op, X9, X1) }, args(X9, X1)},
				{"VecXM", func(b *Buf) { b.VecXM(op, X9, m) }, args(X9, mem)},
				{"VecXXI", func(b *Buf) { b.VecXXI(op, X9, X1, n) }, args(X9, X1, Imm(n))},
				{"VecXMI", func(b *Buf) { b.VecXMI(op, X9, m, n) }, args(X9, mem, Imm(n))},
				{"VecMX", func(b *Buf) { b.VecMX(op, m, X9) }, args(mem, X9)},
				{"VecShiftI", func(b *Buf) { b.VecShiftI(op, X9, n) }, args(X9, Imm(n))},
			}
			if mode.vex {
				calls = []call{
					{"VexXX", func(b *Buf) { b.VexXX(op, l, X9, X1) }, args(X9, X1)},
					{"VexXM", func(b *Buf) { b.VexXM(op, l, X9, m) }, args(X9, mem)},
					{"VexXXI", func(b *Buf) { b.VexXXI(op, l, X9, X1, n) }, args(X9, X1, Imm(n))},
					{"VexXMI", func(b *Buf) { b.VexXMI(op, l, X9, m, n) }, args(X9, mem, Imm(n))},
					{"VexXXX", func(b *Buf) { b.VexXXX(op, l, X9, X1, X14) }, args(X9, X1, X14)},
					{"VexXXM", func(b *Buf) { b.VexXXM(op, l, X9, X1, m) }, args(X9, X1, mem)},
					{"VexXXXI", func(b *Buf) { b.VexXXXI(op, l, X9, X1, X14, n) }, args(X9, X1, X14, Imm(n))},
					{"VexXXMI", func(b *Buf) { b.VexXXMI(op, l, X9, X1, m, n) }, args(X9, X1, mem, Imm(n))},
					{"VexMX", func(b *Buf) { b.VexMX(op, l, m, X9) }, args(mem, X9)},
					{"VexShiftI", func(b *Buf) { b.VexShiftI(op, l, X9, X1, n) }, args(X9, X1, Imm(n))},
					{"VexMaskStore", func(b *Buf) { b.VexMaskStore(op, l, m, X1, X9) }, args(mem, X1, X9)},
				}
			}
			for _, c := range calls {
				got, panicked := try(c.call)
				var want Buf
				err := want.Encode(name, c.ops...)
				if c.method == "VexXX" && op&vecMov != 0 || c.method == "VexXXX" && in.form == vecMove1 {
					err = os.ErrInvalid // moves between registers are for VexMov
				}
				if shift := in.form == vecShift || in.form == vecShiftB; mode.vex && c.method[3:] == "XXI" && shift || c.method == "VexShiftI" && !shift {
					err = os.ErrInvalid // the operands are the same, but not the place of the registers
				}
				if panicked != (err != nil) {
					t.Errorf("%s: %s: panic %v, want %v", c.method, ins{name: name, ops: c.ops}, panicked, err)
				} else if !panicked && (!bytes.Equal(got.Code, want.Code) || !slices.Equal(got.Fixups, want.Fixups)) {
					t.Errorf("%s: got %x, want %s: %x", c.method, got.Code, ins{name: name, ops: c.ops}, want.Code)
				} else if !panicked {
					count++
				}
			}
		}
	}
	t.Logf("%d instructions", count)
}

// vecOwnCalls has the calls of the other methods of insts_simd.go.
func vecOwnCalls() []typedCall {
	return append(vecOwnCallsWith(MemBI(R13, RCX, 4, -8)), vecOwnCallsWith(MemSym(1, -16))...)
}

func vecOwnCallsWith(m Mem) []typedCall {
	sym := MemSym(2, 8)
	mem, symbol := Ptr{0, m}, Ptr{0, sym}
	var list []typedCall
	add := func(method string, call func(b *Buf), name string, ops ...Operand) {
		list = append(list, typedCall{method, call, in(name, ops...)})
	}
	for _, e := range []struct {
		w          Width
		mask, lane string
		reg        Width
	}{{W8, "pmovmskb", "b", W32}, {W16, "", "w", W32}, {W32, "movmskps", "d", W32}, {W64, "movmskpd", "q", W64}} {
		w := e.w
		if e.mask != "" {
			add("Movmsk", func(b *Buf) { b.Movmsk(w, R9, X1) }, e.mask, GP{R9, W32}, X1)
			add("VexMovmsk", func(b *Buf) { b.VexMovmsk(w, L128, R9, X1) }, "v"+e.mask, GP{R9, W32}, X1)
			add("VexMovmsk", func(b *Buf) { b.VexMovmsk(w, L256, RSI, X12) }, "v"+e.mask, GP{RSI, W32}, YReg(12))
		}
		add("Pextr", func(b *Buf) { b.Pextr(w, R9, X1, 1) }, "pextr"+e.lane, GP{R9, e.reg}, X1, Imm(1))
		add("PextrM", func(b *Buf) { b.PextrM(w, sym, X9, 1) }, "pextr"+e.lane, symbol, X9, Imm(1))
		add("Pinsr", func(b *Buf) { b.Pinsr(w, X1, R9, 1) }, "pinsr"+e.lane, X1, GP{R9, e.reg}, Imm(1))
		add("PinsrM", func(b *Buf) { b.PinsrM(w, X9, sym, 1) }, "pinsr"+e.lane, X9, symbol, Imm(1))
		add("VexPextr", func(b *Buf) { b.VexPextr(w, R9, X1, 1) }, "vpextr"+e.lane, GP{R9, e.reg}, X1, Imm(1))
		add("VexPextrM", func(b *Buf) { b.VexPextrM(w, sym, X9, 1) }, "vpextr"+e.lane, symbol, X9, Imm(1))
		add("VexPinsr", func(b *Buf) { b.VexPinsr(w, X1, X12, R9, 1) }, "vpinsr"+e.lane, X1, X12, GP{R9, e.reg}, Imm(1))
		add("VexPinsrM", func(b *Buf) { b.VexPinsrM(w, X9, X3, sym, 1) }, "vpinsr"+e.lane, X9, X3, symbol, Imm(1))
	}
	for _, w := range []Width{W32, W64} {
		mov, float := "vmovd", "ss"
		if w == W64 {
			mov, float = "vmovq", "sd"
		}
		add("VexMovdXR", func(b *Buf) { b.VexMovdXR(w, X9, RSI) }, mov, X9, GP{RSI, w})
		add("VexMovdRX", func(b *Buf) { b.VexMovdRX(w, RSI, X9) }, mov, GP{RSI, w}, X9)
		for _, iw := range []Width{W32, W64} {
			add("VexCvtIntFloat", func(b *Buf) { b.VexCvtIntFloat(w, X9, X2, iw, RSI) }, "vcvtsi2"+float, X9, X2, GP{RSI, iw})
			add("VexCvtFloatInt", func(b *Buf) { b.VexCvtFloatInt(w, iw, RSI, X9) }, "vcvtt"+float+"2si", GP{RSI, iw}, X9)
		}
	}
	for _, r := range [][2]XReg{{X1, X2}, {X1, X9}, {X9, X1}, {X9, X12}} {
		add("VexMov", func(b *Buf) { b.VexMov(L128, r[0], r[1]) }, "vmovaps", r[0], r[1])
		add("VexMov", func(b *Buf) { b.VexMov(L256, r[0], r[1]) }, "vmovaps", YReg(r[0]), YReg(r[1]))
	}
	for _, op := range []VecOp{VPBLENDVB, VBLENDVPS, VBLENDVPD} {
		name := nameOf(op)
		add("VexBlendv", func(b *Buf) { b.VexBlendv(op, L128, X1, X9, X3, X12) }, name, X1, X9, X3, X12)
		add("VexBlendv", func(b *Buf) { b.VexBlendv(op, L256, X1, X9, X13, X4) }, name, YReg(1), YReg(9), YReg(13), YReg(4))
		add("VexBlendvM", func(b *Buf) { b.VexBlendvM(op, L256, X1, X9, sym, X4) }, name, YReg(1), YReg(9), symbol, YReg(4))
	}
	for _, op := range []VecOp{VEXTRACTI128, VEXTRACTF128} {
		name := nameOf(op)
		add("VexExtract128", func(b *Buf) { b.VexExtract128(op, X9, X1, 1) }, name, X9, YReg(1), Imm(1))
		add("VexExtract128M", func(b *Buf) { b.VexExtract128M(op, m, X9, 0) }, name, mem, YReg(9), Imm(0))
	}
	add("Vzeroupper", (*Buf).Vzeroupper, "vzeroupper")
	return list
}

// TestTypedAVX: in a function that may use AVX, the methods for a float and for 16
// bytes write the newer form of the same instruction, which says the register that
// is changed a second time when it is read too.
// covers: VR-1474
func TestTypedAVX(t *testing.T) {
	count := 0
	for _, c := range typedCalls() {
		var old Buf
		c.call(&old)
		got := Buf{avx: true}
		c.call(&got)
		if bytes.Equal(got.Code, old.Code) {
			if slices.ContainsFunc(c.want.ops, func(o Operand) bool { _, ok := o.(XReg); return ok }) {
				t.Errorf("%s writes the old form of %s", c.method, c.want)
			}
			continue
		}
		count++
		var want Buf
		if err := want.Encode("v"+c.want.name, c.want.ops...); err != nil {
			want = Buf{}
			twice := c.want.ops[0]
			if c.method == "CvtFloat" {
				twice = c.want.ops[1] // it does not wait for what the target held
			}
			if err := want.Encode("v"+c.want.name, c.want.ops[0], twice, c.want.ops[1]); err != nil {
				t.Errorf("%s: %v", c.method, err)
				continue
			}
		}
		if !bytes.Equal(got.Code, want.Code) || !slices.Equal(got.Fixups, want.Fixups) {
			t.Errorf("%s: got %x %v, want v%s: %x %v", c.method, got.Code, got.Fixups, c.want, want.Code, want.Fixups)
		}
	}
	if count < 50 {
		t.Errorf("only %d instructions have a newer form", count)
	}
}

// nameOf returns the name of the instruction.
func nameOf(op VecOp) string {
	i := slices.IndexFunc(vecTable[:], func(in vecInst) bool { return in.op == op })
	return vecTable[i].name
}

// TestVecOwnMethods compares them with Encode, and looks for a method that no
// test calls and for a VecOp that vecTable lacks or has under another name.
func TestVecOwnMethods(t *testing.T) {
	covered := map[string]bool{}
	for _, c := range vecOwnCalls() {
		covered[c.method] = true
		var b Buf
		c.call(&b)
		code, fixups := c.want.encode(t)
		if !bytes.Equal(b.Code, code) || !slices.Equal(b.Fixups, fixups) {
			t.Errorf("%s: got %x %v, want %s: %x %v", c.method, b.Code, b.Fixups, c.want, code, fixups)
		}
	}
	read := func(name string) string {
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		return string(src)
	}
	src, test, table := read("insts_simd.go"), read("insts_simd_test.go"), read("encode_simd.go")
	for _, m := range regexp.MustCompile(`(?m)^func \(b \*Buf\) ([A-Z]\w*)\(`).FindAllStringSubmatch(src, -1) {
		if !covered[m[1]] && !strings.Contains(test, `{"`+m[1]+`", func`) {
			t.Errorf("no test calls %s", m[1])
		}
	}
	ops := regexp.MustCompile(`(?m)^\t([A-Z][A-Z0-9]+) += (?:vec|inSHA)`).FindAllStringSubmatch(src, -1)
	for _, m := range ops {
		if !strings.Contains(table, `{"`+strings.ToLower(m[1])+`", `+m[1]+`, `) {
			t.Errorf("vecTable lacks %s", m[1])
		}
	}
	if len(ops) < 200 {
		t.Errorf("found %d instructions in insts_simd.go", len(ops))
	}
}

// TestVecMisuse checks that the other mistakes of a code generator with
// vectors are a panic. TestVecMethods has those with the general methods.
func TestVecMisuse(t *testing.T) {
	tests := map[string]func(b *Buf){
		"Movmsk of 16 bits":        func(b *Buf) { b.Movmsk(W16, RAX, X1) },
		"VexMovmsk of 16 bits":     func(b *Buf) { b.VexMovmsk(W16, L128, RAX, X1) },
		"Pextr of 128 bits":        func(b *Buf) { b.Pextr(W128, RAX, X1, 0) },
		"Pextr of no width":        func(b *Buf) { b.Pextr(3, RAX, X1, 0) },
		"PinsrM of no width":       func(b *Buf) { b.PinsrM(0, X1, MemB(RAX, 0), 0) },
		"VexBlendv with PBLENDVB":  func(b *Buf) { b.VexBlendv(PBLENDVB, L128, X1, X2, X3, X4) },
		"VexExtract128 of VPERMQ":  func(b *Buf) { b.VexExtract128(VPERMQ, X1, X2, 0) },
		"VexMaskStore with MOVUPS": func(b *Buf) { b.VexMaskStore(MOVUPS, L128, MemB(RAX, 0), X1, X2) },
		"VecXX with a zero VecOp":  func(b *Buf) { b.VecXX(0, X1, X2) },
		"rsp as an index":          func(b *Buf) { b.VexXM(MOVUPS, L256, X1, MemBI(RAX, RSP, 1, 0)) },
	}
	for name, call := range tests {
		if _, panicked := try(call); !panicked {
			t.Errorf("%s: no panic", name)
		}
	}
}

// vectors writes 8 instructions like those of a loop over vectors.
func vectors(b *Buf) {
	src, dst := MemBI(RSI, RAX, 1, 0), MemBI(RDI, RAX, 1, 0)
	b.VecXM(MOVDQU, X0, src)
	b.VecXX(PADDD, X0, X1)
	b.VecXXI(PSHUFD, X2, X0, 0x1b)
	b.VecMX(MOVDQU, dst, X2)
	b.VexXXM(PADDD, L256, X0, X1, src)
	b.VexXXX(PSHUFB, L256, X0, X0, X2)
	b.VexShiftI(PSRLD, L256, X0, X0, 3)
	b.VexMX(MOVDQU, L256, dst, X0)
}

// TestVecNoAllocation checks that writing vectors into a buffer that has grown
// takes no memory, and that finding a mnemonic takes none.
func TestVecNoAllocation(t *testing.T) {
	var b Buf
	if n := testing.AllocsPerRun(100, func() { b.Reset(); vectors(&b) }); n != 0 {
		t.Errorf("%v allocations", n)
	}
	if n := testing.AllocsPerRun(100, func() { IsInstruction("vpunpckhqdq") }); n != 0 {
		t.Errorf("%v allocations to find a mnemonic", n)
	}
}

// BenchmarkVectors writes 100,000 instructions on vectors.
func BenchmarkVectors(b *testing.B) {
	var buf Buf
	for b.Loop() {
		buf.Reset()
		for range 12500 {
			vectors(&buf)
		}
	}
	b.SetBytes(int64(buf.Len()))
}

// TestSetAVX checks that the methods write the forms with a VEX prefix after
// SetAVX, where the destination is the first operand too.
func TestSetAVX(t *testing.T) {
	m := MemBI(R13, RCX, 4, -8)
	mem := Ptr{0, m}
	y1, y9 := YReg(1), YReg(9)
	rsi := func(w Width) Operand { return GP{RSI, w} }
	tests := []struct {
		l    VecLen
		call func(b *Buf)
		want ins
	}{
		{L128, func(b *Buf) { b.MovXX(X9, X1) }, in("vmovaps", X9, X1)},
		{L256, func(b *Buf) { b.MovXM(W32, X9, m) }, in("vmovss", X9, mem)}, // a float has no length
		{L128, func(b *Buf) { b.MovXM(W64, X9, m) }, in("vmovsd", X9, mem)},
		{L128, func(b *Buf) { b.MovMX(W64, m, X9) }, in("vmovsd", mem, X9)},
		{L256, func(b *Buf) { b.MovupsXM(X9, m) }, in("vmovups", X9, mem)},
		{L256, func(b *Buf) { b.MovupsMX(m, X9) }, in("vmovups", mem, X9)},
		{L128, func(b *Buf) { b.MovdXR(W64, X9, RSI) }, in("vmovq", X9, rsi(W64))},
		{L128, func(b *Buf) { b.MovdRX(W32, RSI, X9) }, in("vmovd", rsi(W32), X9)},
		{L128, func(b *Buf) { b.SSE(SSEMul, W32, X9, X1) }, in("vmulss", X9, X9, X1)},
		{L128, func(b *Buf) { b.SSEM(SSESqrt, W64, X9, m) }, in("vsqrtsd", X9, X9, mem)},
		{L128, func(b *Buf) { b.Ucomi(W64, X9, X1) }, in("vucomisd", X9, X1)},
		{L128, func(b *Buf) { b.CvtIntFloat(W64, X9, W64, RSI) }, in("vcvtsi2sd", X9, X9, rsi(W64))},
		{L128, func(b *Buf) { b.CvtFloatInt(W32, W64, RSI, X9) }, in("vcvttss2si", rsi(W64), X9)},
		{L128, func(b *Buf) { b.CvtFloat(W64, X9, X1) }, in("vcvtss2sd", X9, X1, X1)},
		{L128, func(b *Buf) { b.CvtFloat(W32, X9, X1) }, in("vcvtsd2ss", X9, X1, X1)},
		{L128, func(b *Buf) { b.XorX(X9, X1) }, in("vxorps", X9, X9, X1)},
		{L128, func(b *Buf) { b.XorpsM(X9, m) }, in("vxorps", X9, X9, mem)},
		{L128, func(b *Buf) { b.AndX(X9, X1) }, in("vandps", X9, X9, X1)},
		{L256, func(b *Buf) { b.VecXX(PADDD, X9, X1) }, in("vpaddd", y9, y9, y1)},
		{L128, func(b *Buf) { b.VecXX(PADDD, X9, X1) }, in("vpaddd", X9, X9, X1)},
		{L256, func(b *Buf) { b.VecXX(PABSD, X9, X1) }, in("vpabsd", y9, y1)},
		{L256, func(b *Buf) { b.VecXX(MOVDQU, X1, X9) }, in("vmovdqu", y1, y9)},
		{L256, func(b *Buf) { b.VecXM(PADDD, X9, m) }, in("vpaddd", y9, y9, mem)},
		{L256, func(b *Buf) { b.VecXM(MOVUPS, X9, m) }, in("vmovups", y9, mem)},
		{L256, func(b *Buf) { b.VecXXI(PSHUFD, X9, X1, 7) }, in("vpshufd", y9, y1, Imm(7))},
		{L256, func(b *Buf) { b.VecXXI(SHUFPS, X9, X1, 7) }, in("vshufps", y9, y9, y1, Imm(7))},
		{L256, func(b *Buf) { b.VecXMI(SHUFPS, X9, m, 7) }, in("vshufps", y9, y9, mem, Imm(7))},
		{L256, func(b *Buf) { b.VecMX(MOVUPS, m, X9) }, in("vmovups", mem, y9)},
		{L256, func(b *Buf) { b.VecShiftI(PSLLD, X9, 7) }, in("vpslld", y9, y9, Imm(7))},
		{L256, func(b *Buf) { b.Movmsk(W8, RSI, X9) }, in("vpmovmskb", rsi(W32), y9)},
	}
	for _, tt := range tests {
		var b Buf
		b.SetAVX(true)
		b.SetVecLen(tt.l)
		tt.call(&b)
		if code, _ := tt.want.encode(t); !bytes.Equal(b.Code, code) {
			t.Errorf("got %x, want %s: %x", b.Code, tt.want, code)
		}
	}
	for name, call := range map[string]func(b *Buf){
		"SHA1MSG1, which has no such form": func(b *Buf) { b.VecXX(SHA1MSG1, X1, X2) },
		"MOVSS between registers":          func(b *Buf) { b.VecXX(MOVSS, X1, X2) },
		"AESENC on 256 bits":               func(b *Buf) { b.SetVecLen(L256); b.VecXX(AESENC, X1, X2) },
	} {
		if _, panicked := try(func(b *Buf) { b.SetAVX(true); call(b) }); !panicked {
			t.Errorf("%s: no panic", name)
		}
	}
}
