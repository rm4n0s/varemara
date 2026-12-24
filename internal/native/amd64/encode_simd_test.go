package amd64

import (
	"encoding/hex"
	"flag"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"
)

var randomForms = flag.Int("random", 20, "how many random instructions TestVecRandom makes of every form of every vector instruction")

// vecMode is one of the ways to write an instruction on vectors.
type vecMode struct {
	vex bool
	l   VecLen
}

// modes returns those that the instruction has.
func (in *vecInst) modes() []vecMode {
	var list []vecMode
	if in.op&vecSSE != 0 {
		list = append(list, vecMode{false, L128})
	}
	if in.op&vec128 != 0 {
		list = append(list, vecMode{true, L128})
	}
	if in.op&vec256 != 0 {
		list = append(list, vecMode{true, L256})
	}
	return list
}

// mnemonic returns the name of the instruction in that mode.
func (in *vecInst) mnemonic(m vecMode) string {
	if m.vex && in.op&vecSSE != 0 {
		return "v" + in.name
	}
	return in.name
}

// chooser gives the operands of an instruction. The argument of reg is the
// position of the operand.
type chooser struct {
	reg   func(i int) uint8
	mem   func() Mem
	num   func() uint8
	sized func() bool // whether the size of the memory is written
}

// shapesOf returns the instruction in that mode with every shape of operands
// that it has.
func shapesOf(in *vecInst, m vecMode, c chooser) []ins {
	var list []ins
	add := func(ops ...Operand) {
		if in.op&vecImm != 0 {
			ops = append(ops, Imm(int64(c.num())&in.mostNumber(m.vex)))
		}
		list = append(list, ins{name: in.mnemonic(m), ops: ops})
	}
	x := func(i int) Operand { return XReg(c.reg(i)) }
	v := func(i int) Operand {
		if m.l == L256 {
			return YReg(c.reg(i))
		}
		return XReg(c.reg(i))
	}
	r := func(i int, w Width) Operand { return GP{Reg(c.reg(i)), w} }
	mem := func() Operand {
		p := Ptr{in.memSize(m.l), c.mem()}
		if !c.sized() && (in.form != vecNarrow || !m.vex) {
			p.Size = 0
		}
		return p
	}
	// with puts the operand of the VEX prefix behind the first one.
	with := func(first, middle Operand, last ...Operand) {
		if m.vex {
			last = slices.Insert(last, 0, middle)
		}
		add(slices.Insert(last, 0, first)...)
	}
	switch in.form {
	case vecBin:
		if in.op&vecMem == 0 {
			with(v(0), v(1), v(2))
		}
		if in.op&vecReg == 0 {
			with(v(0), v(1), mem())
		}
	case vecUn, vecWiden, vecNarrow, vecSplat:
		dst, src := v(0), v(1)
		if in.form == vecNarrow {
			dst = x(0)
		} else if in.form != vecUn {
			src = x(1)
		}
		if in.op&vecMem == 0 {
			add(dst, src)
		}
		add(dst, mem())
	case vecShift:
		with(v(0), v(1), x(2))
		with(v(0), v(1), mem())
		with(v(0), v(1), Imm(c.num()))
	case vecShiftB:
		with(v(0), v(1), Imm(c.num()))
	case vecMove:
		add(v(0), v(1))
		add(v(0), mem())
		add(mem(), v(0))
	case vecMove1:
		with(x(0), x(1), x(2))
		add(x(0), mem())
		add(mem(), x(0))
	case vecHalf:
		with(x(0), x(1), mem())
		add(mem(), x(0))
	case vecMask:
		add(r(0, W32), v(1))
	case vecExtract, vecInsert:
		w := W32
		if in.op&vecW != 0 {
			w = W64
		}
		if in.form == vecExtract {
			add(r(0, w), x(1))
			add(mem(), x(1))
			break
		}
		with(x(0), x(1), r(2, w))
		with(x(0), x(1), mem())
	case vecXMM0:
		add(x(0), x(1))
		add(x(0), mem())
		add(x(0), x(1), X0)
		add(x(0), mem(), X0)
	case vecBlendv:
		add(v(0), v(1), v(2), v(3))
		add(v(0), v(1), mem(), v(3))
	case vecIns128:
		add(v(0), v(1), x(2))
		add(v(0), v(1), mem())
	case vecExt128:
		add(x(0), v(1))
		add(mem(), v(1))
	case vecMasked:
		add(v(0), v(1), mem())
		add(mem(), v(0), v(1))
	case vecMovd:
		w := Width(in.size)
		add(x(0), r(1, w))
		add(r(0, w), x(1))
		add(x(0), mem())
		add(mem(), x(0))
		if w == W64 {
			add(x(0), x(1))
		}
	case vecFromInt:
		for _, w := range []Width{W32, W64} {
			with(x(0), x(1), r(2, w))
			with(x(0), x(1), Ptr{w, c.mem()})
		}
	case vecToInt:
		for _, w := range []Width{W32, W64} {
			add(r(0, w), x(1))
			add(r(0, w), mem())
		}
	}
	return list
}

// vecInstruction returns the instruction of vecTable with that name.
func vecInstruction(t *testing.T, name string) *vecInst {
	in, _, ok := findVec(name)
	if !ok {
		t.Fatalf("there is no %s", name)
	}
	return in
}

// vecMems are the shapes of memory: every register as a base and as an index,
// the special cases, the three lengths of a displacement, and a symbol.
func vecMems() []Mem {
	var list []Mem
	for r := RAX; r <= R15; r++ {
		for _, d := range []int32{0, 127, -129} {
			list = append(list, MemB(r, d))
		}
		if r != RSP {
			list = append(list, MemBI(R15-r, r, 1<<(r&3), int32(r)*20), MemBI(NoReg, r, 8, 4))
		}
	}
	return append(list, MemB(NoReg, 4096), MemSym(7, 0), MemSym(7, -12))
}

// vecTableIns returns the instructions of enc_simd.golden.
func vecTableIns(t *testing.T) []ins {
	var list []ins
	// Every instruction in every mode with every shape. The registers and the
	// memory change from one to the next, with steps that bring every register
	// to every place.
	k := 0
	mems := []Mem{
		MemB(RCX, 16), MemBI(R9, RAX, 4, -8), MemSym(3, 8), MemB(RSP, 0), MemBI(RDX, R12, 2, 1000), MemB(R13, 0),
		MemB(R8, 512), MemBI(NoReg, RSI, 8, 64), MemSym(4, 0),
	}
	c := chooser{
		reg:   func(i int) uint8 { return uint8([4]int{k, 3*k + 5, 5*k + 9, 7*k + 2}[i] & 15) },
		mem:   func() Mem { return mems[k%len(mems)] },
		num:   func() uint8 { return uint8(k * 37) },
		sized: func() bool { return k&2 == 0 },
	}
	for i := range vecTable {
		for _, m := range vecTable[i].modes() {
			list = append(list, shapesOf(&vecTable[i], m, c)...)
			k++
		}
	}
	// Every register in every place, with the opcodes in each of the three
	// places and the number behind them, where the length of the VEX prefix
	// and the place of the fourth bits differ.
	for _, name := range []string{"paddd", "pshufb", "movdqa", "palignr"} {
		in := vecInstruction(t, name)
		for _, m := range in.modes() {
			for place := range 3 {
				for r := range uint8(16) {
					c := c
					c.num = func() uint8 { return 4 }
					c.reg = func(i int) uint8 {
						if i == place {
							return r
						}
						return uint8(i + 1)
					}
					if (in.op&vecTwo != 0 || !m.vex) && place == 2 || !m.vex && in.op&vecTwo == 0 && place == 1 {
						continue // the instruction has no such place
					}
					list = append(list, shapesOf(in, m, c)[0])
				}
			}
		}
	}
	for r := range uint8(16) {
		list = append(list, in("vpblendvb", XReg(1), XReg(2), XReg(3), XReg(r)), in("vpblendvb", YReg(9), YReg(2), Ptr{0, MemB(RBX, 0)}, YReg(r)),
			in("movd", X1, GP{Reg(r), W32}), in("vmovq", GP{Reg(r), W64}, X1), in("pmovmskb", GP{Reg(r), W32}, X1), in("vpinsrw", X1, X2, GP{Reg(r), W32}, Imm(3)))
	}
	// Every shape of memory behind each of the prefixes.
	for i, m := range vecMems() {
		p, x, y := Ptr{0, m}, XReg(i&15), YReg(i&15)
		list = append(list, in("movdqu", x, p), in("vmovdqu", p, y), in("vpmulld", x, X3, p))
		switch i % 3 {
		case 0:
			list = append(list, in("pshufb", x, p), in("vpalignr", y, YReg(4), p, Imm(5)))
		case 1:
			list = append(list, in("pinsrd", x, p, Imm(3)), in("vpermq", y, p, Imm(0x1b)))
		case 2:
			list = append(list, in("pextrq", p, x, Imm(1)), in("vaddsd", x, X9, p))
		}
	}
	for n := range Imm(8) {
		list = append(list, in("cmpps", X1, X2, n), in("vcmppd", YReg(1), YReg(2), YReg(3), n+24))
	}
	return list
}

// TestEncodeSIMDGolden compares the instructions on vectors with the golden
// file, which -update makes from the output of GNU as.
func TestEncodeSIMDGolden(t *testing.T) {
	list := vecTableIns(t)
	if len(list) < 600 {
		t.Errorf("the table has %d instructions, want 600 or more", len(list))
	}
	golden(t, "enc_simd.golden", list)
}

// TestAgainstGNUSIMD compares more of them with GNU as: the products of the
// registers, and of the registers and the shapes of memory.
func TestAgainstGNUSIMD(t *testing.T) {
	if testing.Short() {
		t.Skip("-short: the golden files have the bytes")
	}
	list := vecTableIns(t)
	mems := vecMems()
	for _, name := range []string{"paddd", "pshufb", "palignr", "movaps", "movsd", "movq", "psllw", "pmovsxbw", "cvtpd2ps", "vpermq", "vpsllvq", "vpblendvb", "pextrw", "pinsrq", "cvtsi2sd", "cvttss2si"} {
		in := vecInstruction(t, name)
		for _, m := range in.modes() {
			for k := range 4096 {
				if k >= 256 && (!m.vex || in.op&vecTwo != 0) {
					break
				}
				list = append(list, shapesOf(in, m, chooser{
					reg:   func(i int) uint8 { return uint8([4]int{k, k >> 4, k >> 8, k >> 2}[i] & 15) },
					mem:   func() Mem { return mems[(k>>4*31+k)%len(mems)] },
					num:   func() uint8 { return uint8(k) },
					sized: func() bool { return k&1 == 0 },
				})...)
			}
		}
	}
	against(t, list)
}

// TestVecRandom compares instructions with random operands with GNU as: every
// form of every instruction, as many times as -random says.
func TestVecRandom(t *testing.T) {
	rnd := rand.New(rand.NewPCG(24, 6))
	disps := []int32{0, 0, 1, -1, 127, 128, -128, -129, 1 << 20, -1 << 31, 1<<31 - 1}
	c := chooser{
		reg:   func(int) uint8 { return uint8(rnd.IntN(16)) },
		num:   func() uint8 { return uint8(rnd.IntN(256)) },
		sized: func() bool { return rnd.IntN(2) == 0 },
		mem: func() Mem {
			d := disps[rnd.IntN(len(disps))]
			base, index := Reg(rnd.IntN(16)), Reg(rnd.IntN(16))
			if index == RSP {
				index = NoReg
			}
			switch rnd.IntN(8) {
			case 0:
				return MemSym(int32(rnd.IntN(5)), d>>8)
			case 1:
				base = NoReg
			case 2, 3, 4:
				return MemB(base, d)
			}
			return MemBI(base, index, 1<<rnd.IntN(4), d)
		},
	}
	var list []ins
	for range *randomForms {
		for i := range vecTable {
			for _, m := range vecTable[i].modes() {
				list = append(list, shapesOf(&vecTable[i], m, c)...)
			}
		}
	}
	against(t, list)
}

// TestVecTable checks the order of the table, that no name is there or in
// instructions twice, and the way from a name to its instruction.
func TestVecTable(t *testing.T) {
	for i := range vecTable {
		in := &vecTable[i]
		if i > 0 && vecTable[i-1].name >= in.name {
			t.Errorf("%s stands before %s", vecTable[i-1].name, in.name)
		}
		for _, m := range in.modes() {
			name := in.mnemonic(m)
			got, vex, ok := findVec(name)
			if !ok || got != in || vex != m.vex || !IsInstruction(name) || IsBranch(name) {
				t.Errorf("%s: found %v, vex %v, %v", name, got, vex, ok)
			}
			if _, ok := instructions[name]; ok {
				t.Errorf("%s is in both tables", name)
			}
		}
	}
	for _, name := range []string{"", "v", "vpadd", "permq", "vvpermq", "vsha1msg1", "pblendd", "vmov", "vadd", "zzz"} {
		if _, _, ok := findVec(name); ok || IsInstruction(name) {
			t.Errorf("%q is an instruction", name)
		}
	}
}

// TestMovqForm: of the two forms that move 64 bits between xmm registers, the VEX
// prefix has the one that is a byte shorter, as the assembler of GNU does.
// covers: VR-1496
func TestMovqForm(t *testing.T) {
	for _, tt := range []struct {
		to, from XReg
		want     string
	}{
		{1, 7, "c5fa7ecf"}, {1, 8, "c579d6c1"}, {7, 8, "c579d6c7"}, {8, 8, "c4417a7ec0"}, {8, 7, "c57a7ec7"},
	} {
		var b Buf
		if err := b.Encode("vmovq", tt.to, tt.from); err != nil {
			t.Fatal(err)
		}
		if got := hex.EncodeToString(b.Code); got != tt.want {
			t.Errorf("vmovq xmm%d, xmm%d is %s, want %s", tt.to, tt.from, got, tt.want)
		}
	}
}

// TestVecErrors checks what Encode says about wrong operands of the
// instructions on vectors.
func TestVecErrors(t *testing.T) {
	var b Buf
	mem := func(w Width) Operand { return Ptr{w, MemB(RAX, 0)} }
	eax, rax := GP{RAX, W32}, GP{RAX, W64}
	y1, y2 := YReg(1), YReg(2)
	tests := []struct {
		in      ins
		operand int
		text    string
	}{
		{in("paddd", y1, y2), 0, "needs the instruction vpaddd"},
		{in("paddd", X1, X2, X3), -1, "no form"},
		{in("paddd", X1), -1, "no form"},
		{in("paddd"), -1, "no form"},
		{in("paddd", X1, eax), -1, "no form"},
		{in("paddd", mem(0), X1), -1, "no form"},
		{in("paddd", X1, mem(W64)), 1, "has 16 bytes: xmmword"},
		{in("paddd", X1, Ptr{3, MemB(RAX, 0)}), 1, "1, 2, 4, 8, 16 or 32"},
		{in("paddd", X1, XReg(16)), 1, "no such register"},
		{in("vpaddd", X1, X2), -1, "no form"},
		{in("vpaddd", X1, X2, X3, X4), -1, "no form"},
		{in("vpaddd", X1, X2, X3, X4, X5), 4, "more than four"},
		{in("vpaddd", y1, y2, X3), 2, "different sizes"},
		{in("vpaddd", X1, y2, y2), 1, "different sizes"},
		{in("vpaddd", y1, y2, YReg(16)), 2, "no such register"},
		{in("vpaddd", y1, y2, mem(W128)), 2, "has 32 bytes: ymmword"},
		{in("vpaddd", y1, mem(0), y2), -1, "no form"},
		{in("vaddsd", y1, y1, y2), 0, "no ymm registers"},
		{in("sha1msg1", y1, y1), 0, "no ymm registers"},
		{in("vpermd", X1, X2, X3), -1, "only a form with ymm"},
		{in("vbroadcastsd", X1, X2), -1, "only a form with ymm"},
		{in("pshufd", X1, X2), -1, "a number as its last"},
		{in("pshufd"), -1, "a number as its last"},
		{in("pshufd", Imm(1)), -1, "no form"},
		{in("pshufd", X1, X2, Imm(256)), 2, "from 0 to 255"},
		{in("pshufd", X1, X2, Imm(-1)), 2, "from 0 to 255"},
		{in("cmpps", X1, X2, Imm(8)), 2, "from 0 to 7"},
		{in("vcmpsd", X1, X2, X3, Imm(32)), 3, "from 0 to 31"},
		{in("psllw", X1, Imm(256)), 1, "from 0 to 255"},
		{in("vpslldq", y1, y2, Imm(-1)), 2, "from 0 to 255"},
		{in("pslldq", X1, X2), -1, "no form"},
		{in("pslldq", X1, mem(W64)), 1, "has 16 bytes: xmmword"},
		{in("psrldq", X1, mem(W64)), 1, "has 16 bytes: xmmword"},
		{in("vpsllw", y1, y2, y2), 2, "is an xmm register"},
		{in("vpsllw", y1, y2, mem(W256)), 2, "has 16 bytes"},
		{in("vpmovzxbw", y1, y2), 1, "is an xmm register"},
		{in("vpmovzxbw", y1, mem(W64)), 1, "has 16 bytes"},
		{in("vcvtpd2ps", y1, X2), 0, "is an xmm register"},
		{in("vcvtpd2ps", X1, mem(0)), 1, "write xmmword or ymmword"},
		{in("vcvtpd2ps", X1, mem(W64)), 1, "an xmmword or a ymmword"},
		{in("movhlps", X1, mem(0)), 1, "takes no memory"},
		{in("movhlps", X1, mem(W64)), 1, "has 16 bytes: xmmword"},
		{in("movlhps", X1, mem(W64)), 1, "has 16 bytes: xmmword"},
		{in("movhps", X1, X2), 1, "is memory"},
		{in("vmovhps", X1, X2, X3), 2, "is memory"},
		{in("vmovhps", X1, mem(0)), -1, "no form"},
		{in("vbroadcasti128", y1, X2), 1, "is memory"},
		{in("movdqa", mem(W128), mem(W128)), -1, "no form"},
		{in("vmovdqa", y1, X2), 1, "different sizes"},
		{in("vmovss", X1, X2), -1, "three operands"},
		{in("vmovss", X1, X2, mem(0)), -1, "two operands"},
		{in("pmovmskb", rax, X1), 0, "32 bits"},
		{in("pmovmskb", eax, mem(0)), -1, "no form"},
		{in("pmovmskb", eax, mem(W64)), 1, "has no size"},
		{in("movmskpd", eax, mem(W64)), 1, "has no size"},
		{in("movmskps", eax, mem(W64)), 1, "has no size"},
		{in("pextrb", GP{RAX, W8}, X1, Imm(1)), 0, "32 bits"},
		{in("pextrq", eax, X1, Imm(1)), 0, "64 bits"},
		{in("pextrd", X1, eax, Imm(1)), -1, "no form"},
		{in("pinsrd", X1, rax, Imm(1)), 1, "32 bits"},
		{in("pinsrd", X1, X2, Imm(1)), -1, "no form"},
		{in("vpinsrd", X1, eax, Imm(1)), -1, "no form"},
		{in("pblendvb", X1, X2, X3), 2, "always xmm0"},
		{in("pblendvb", X1, X2, mem(0)), -1, "no form"},
		{in("vpblendvb", X1, X2, X3), -1, "no form"},
		{in("vpblendvb", y1, y2, y2, X3), 3, "different sizes"},
		{in("vinserti128", y1, y2, y2, Imm(1)), 2, "is an xmm register"},
		{in("vinserti128", y1, y2, Imm(1)), 1, "is an xmm register"},
		{in("vinserti128", y1, X2, Imm(1)), -1, "no form"},
		{in("vextracti128", y1, y2, Imm(1)), 0, "is an xmm register"},
		{in("vextracti128", X1, X2, Imm(1)), -1, "only a form with ymm"},
		{in("vextracti128", X1, mem(0), Imm(1)), -1, "only a form with ymm"},
		{in("vpmaskmovd", y1, y2, y2), -1, "no form"},
		{in("vcvtsi2sd", X1, rax), -1, "no form"},
		{in("vcvtsi2sd", X1, X2, mem(0)), 2, "write dword or qword"},
		{in("cvtsi2sd", X1, mem(W16)), 1, "32 or 64 bits"},
		{in("vmovd", X1, rax), 1, "movq is for 64"},
		{in("aesenc", X1, mem(W256)), 1, "has 16 bytes"},
		{in("mov", eax, mem(W128)), 1, "1, 2, 4 or 8"},
		{in("inc", mem(W256)), 0, "1, 2, 4 or 8"},
		{in("mov", eax, y1), -1, "no form"},
		{in("lock paddd", mem(0), X1), -1, "cannot be locked"},
		{in("popcnt", GP{RAX, W8}, GP{RAX, W8}), 0, "no form with 8 bits"},
		{in("vzeroupper", y1), -1, "no operands"},
		{in32("vpaddd", X1, X2, X3), -1, "32-bit code"},
	}
	for _, tt := range tests {
		b.SetBits32(tt.in.bits32)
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
}

// FuzzVec gives every instruction on vectors operands of any kind: Encode
// writes the instruction or fails, and never panics.
func FuzzVec(f *testing.F) {
	f.Add(uint16(3), false, []byte{1, 2, 3, 4})
	f.Add(uint16(200), true, []byte{0x13, 0x25, 0x47, 0x81})
	f.Fuzz(func(t *testing.T, n uint16, vex bool, kinds []byte) {
		in := &vecTable[int(n)%len(vecTable)]
		name := in.name
		if vex {
			name = "v" + name
		}
		var ops []Operand
		for _, k := range kinds[:min(len(kinds), 6)] {
			r := k >> 3
			switch k & 7 {
			case 0, 1:
				ops = append(ops, XReg(r&15))
			case 2, 3:
				ops = append(ops, YReg(r&15))
			case 4:
				ops = append(ops, GP{Reg(r & 15), widths[r>>3&3]})
			case 5:
				ops = append(ops, Imm(r))
			case 6:
				ops = append(ops, Ptr{Width(r), MemB(Reg(r&15), int32(r)-4)})
			case 7:
				ops = append(ops, Ptr{0, MemBI(Reg(r&15), RCX, 2, int32(r)*9)})
			}
		}
		var b Buf
		err := b.Encode(name, ops...)
		if (err == nil) != (b.Len() > 0) {
			t.Errorf("%s: %v, %d bytes", ins{name: name, ops: ops}, err, b.Len())
		}
	})
}
