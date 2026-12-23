package x86

import (
	"encoding/binary"

	"github.com/rm4n0s/errors"
)

// TagNotInModel is the tag of the error for bytes that are no instruction of the
// shapes document.
const TagNotInModel = "NotInModel"

// Decode reads the instruction at the start of the code, which stands at the
// address.
func Decode(code []byte, addr uint64) (Inst, error) {
	d := decoder{code: code, inst: Inst{Addr: addr}}
	if !d.decode() {
		return Inst{}, errors.New(TagNotInModel, "the instruction is not in the model",
			"address", addr, "bytes", append([]byte{}, code[:min(len(code), 15)]...))
	}
	d.inst.Len = d.i
	// A distance counts from the end of the instruction.
	for n := range d.inst.Args {
		if a := &d.inst.Args[n]; a.Rel || a.Kind == Code {
			a.Imm += int64(d.inst.Next())
		}
	}
	return d.inst, nil
}

// DecodeAll reads all instructions of the code of a function, from its first
// byte to its last one.
func DecodeAll(code []byte, addr uint64) ([]Inst, error) {
	var list []Inst
	for len(code) > 0 {
		inst, err := Decode(code, addr)
		if err != nil {
			return list, err
		}
		list = append(list, inst)
		code = code[inst.Len:]
		addr += uint64(inst.Len)
	}
	return list, nil
}

type decoder struct {
	code []byte
	i    int
	inst Inst

	opsize, repne, rep, lock bool // the bytes 66, f2, f3 and f0 in front
	rex                      byte // the byte 40 to 4f in front, or 0
}

func (d *decoder) next() (byte, bool) {
	if d.i >= len(d.code) {
		return 0, false
	}
	d.i++
	return d.code[d.i-1], true
}

func (d *decoder) wide() bool { return d.rex&8 != 0 }

// plain says that no byte in front of the instruction changes it, but for one
// that asks for a register from r8 on, or for 64 bits.
func (d *decoder) plain() bool { return !d.opsize && !d.repne && !d.rep && !d.lock }

// size is the size of the operands of an instruction that has all four: one
// byte when its lowest bit is 0. A byte 66 in front of one that does not have 16
// bits is of no use, and in no shape: the size is 0 then.
func (d *decoder) size(op byte) int {
	switch {
	case d.opsize && (op&1 == 0 || d.wide()):
		return 0
	case op&1 == 0:
		return 1
	case d.wide():
		return 8
	case d.opsize:
		return 2
	default:
		return 4
	}
}

func (d *decoder) set(op Op, args ...Arg) bool {
	d.inst.Op, d.inst.Args = op, args
	return true
}

// number reads a number with a sign of 1, 2, 4 or 8 bytes.
func (d *decoder) number(size int) (int64, bool) {
	if len(d.code)-d.i < size {
		return 0, false
	}
	b := d.code[d.i:]
	d.inst.ImmAt, d.inst.ImmLen = d.i, size
	d.i += size
	switch size {
	case 1:
		return int64(int8(b[0])), true
	case 2:
		return int64(int16(binary.LittleEndian.Uint16(b))), true
	case 4:
		return int64(int32(binary.LittleEndian.Uint32(b))), true
	default:
		return int64(binary.LittleEndian.Uint64(b)), true
	}
}

func (d *decoder) immediate(size int) (Arg, bool) {
	n, ok := d.number(size)
	return Arg{Kind: Immediate, Size: size, Imm: n}, ok
}

func (d *decoder) target(size int) (Arg, bool) {
	n, ok := d.number(size)
	return Arg{Kind: Code, Size: 8, Imm: n}, ok
}

// modrm reads the byte that names two operands, and what belongs to it: the
// second one is a register or lies in memory, and has the size. The first one is
// the number of a register, or a part of the instruction.
func (d *decoder) modrm(size int) (reg Reg, rm Arg, ok bool) {
	b, ok := d.next()
	if !ok {
		return 0, Arg{}, false
	}
	d.inst.RegsAt = d.i - 1
	reg = Reg(b >> 3 & 7)
	if d.rex&4 != 0 {
		reg += 8
	}
	base := Reg(b & 7)
	mod := b >> 6
	if mod == 3 {
		if d.rex&1 != 0 {
			base += 8
		}
		return reg, Arg{Kind: Register, Size: size, Reg: base}, true
	}
	if d.rex&2 != 0 {
		return 0, Arg{}, false // no address of the shapes has an index
	}
	rm = Arg{Kind: Memory, Size: size}
	if base == RSP {
		// The address stands in a byte of its own: rsp or r12 without an index.
		sib, ok := d.next()
		if !ok || sib != 0x24 {
			return 0, Arg{}, false
		}
	}
	disp := [3]int{0, 1, 4}[mod]
	if mod == 0 && base == RBP {
		rm.Rel, disp = true, 4
	} else {
		if d.rex&1 != 0 {
			base += 8
		}
		rm.Reg = base
	}
	if disp > 0 {
		if rm.Imm, ok = d.number(disp); !ok {
			return 0, Arg{}, false
		}
	}
	return reg, rm, true
}

// low says whether a register can be named in one byte: without a byte 40 to 4f
// in front, the numbers 4 to 7 are other bytes (ah, ch, dh and bh), which no
// shape has.
func (d *decoder) low(a Arg) bool {
	return a.Kind != Register || a.Size != 1 || a.Reg < RSP || d.rex != 0
}

// registerArg is a register as an operand.
func registerArg(r Reg, size int) Arg { return Arg{Kind: Register, Size: size, Reg: r} }

func xmm(a Arg) Arg {
	if a.Kind == Register {
		a.Kind = XMM
	}
	return a
}

func (d *decoder) decode() bool {
	for {
		b, ok := d.next()
		if !ok {
			return false
		}
		var seen *bool
		switch b {
		case 0x66:
			seen = &d.opsize
		case 0xf2:
			seen = &d.repne
		case 0xf3:
			seen = &d.rep
		case 0xf0:
			seen = &d.lock
		}
		if seen != nil {
			if *seen {
				return false
			}
			*seen = true
			continue
		}
		if b&0xf0 == 0x40 {
			d.rex = b
			if b, ok = d.next(); !ok || b&0xf0 == 0x40 {
				return false
			}
		}
		if d.repne && d.rep {
			return false
		}
		if b == 0x0f {
			if b, ok = d.next(); !ok {
				return false
			}
			return d.two(b)
		}
		return d.one(b)
	}
}

// one decodes an instruction whose number has one byte.
func (d *decoder) one(op byte) bool {
	low := Reg(op & 7)
	if d.rex&1 != 0 {
		low += 8
	}
	if (op == 0xa4 || op == 0xaa) && d.rep && !d.opsize && !d.lock && d.rex == 0 {
		if op == 0xa4 {
			return d.set(RepMovsb)
		}
		return d.set(RepStosb)
	}
	if d.repne || d.rep || d.lock {
		return false
	}
	if d.opsize && op&^3 != 0x88 && op != 0xc7 && op != 0x87 {
		return false
	}
	switch {
	case op&0xc7 == 0x01: // add, or, sbb, and, sub, xor, cmp: a register to a register
		return d.arithmetic(op)
	case op&^7 == 0x50 && !d.wide():
		return d.set(Push, registerArg(low, 8))
	case op&^7 == 0x58 && !d.wide():
		return d.set(Pop, registerArg(low, 8))
	case op&^7 == 0xb8:
		size := d.size(1)
		n, ok := d.number(size)
		if size == 4 {
			n = int64(uint32(n))
		}
		return ok && d.set(Mov, registerArg(low, size), Arg{Kind: Immediate, Size: size, Imm: n})
	case op&0xf0 == 0x70:
		return d.jump(Cond(op&15), 1)
	case op&^3 == 0x88:
		size := d.size(op)
		reg, rm, ok := d.modrm(size)
		r := registerArg(reg, size)
		if !ok || size == 0 || !d.low(r) || !d.low(rm) {
			return false
		}
		if op&2 != 0 {
			return d.set(Mov, r, rm)
		}
		return d.set(Mov, rm, r)
	}
	switch op {
	case 0x63:
		reg, rm, ok := d.modrm(4)
		return ok && d.wide() && d.set(Movsxd, registerArg(reg, 8), rm)
	case 0x83, 0x81:
		reg, rm, ok := d.modrm(8)
		if !ok || !d.wide() || rm.Kind != Register {
			return false
		}
		size := 4
		if op == 0x83 {
			size = 1
		}
		n, ok := d.immediate(size)
		o := group[reg&7]
		return ok && o != numOps && d.set(o, rm, n)
	case 0x85:
		reg, rm, ok := d.modrm(8)
		return ok && d.wide() && rm.Kind == Register && d.set(Test, rm, registerArg(reg, 8))
	case 0x86, 0x87:
		size := d.size(op)
		reg, rm, ok := d.modrm(size)
		r := registerArg(reg, size)
		return ok && size != 0 && rm.Kind == Memory && d.low(r) && d.set(Xchg, rm, r)
	case 0x8d:
		reg, rm, ok := d.modrm(0)
		return ok && d.wide() && rm.Kind == Memory && d.set(Lea, registerArg(reg, 8), rm)
	case 0x99:
		return d.rex == 0x48 && d.set(Cqo)
	case 0xc3:
		return d.rex == 0 && d.set(Ret)
	case 0xc6, 0xc7:
		size := d.size(op)
		reg, rm, ok := d.modrm(size)
		if !ok || size == 0 || reg&7 != 0 || rm.Rel || rm.Kind == Register && size != 8 {
			return false
		}
		n, ok := d.immediate(min(size, 4))
		return ok && d.set(Mov, rm, n)
	case 0xc9:
		return d.rex == 0 && d.set(Leave)
	case 0xd1, 0xd3:
		reg, rm, ok := d.modrm(8)
		o := shifts[reg&7]
		count := registerArg(RCX, 1)
		if op == 0xd1 {
			count = Arg{Kind: Immediate, Size: 1, Imm: 1}
		}
		return ok && o != numOps && d.wide() && rm.Kind == Register && d.set(o, rm, count)
	case 0xe8:
		to, ok := d.target(4)
		return ok && d.rex == 0 && d.set(Call, to)
	case 0xe9, 0xeb:
		size := 4
		if op == 0xeb {
			size = 1
		}
		to, ok := d.target(size)
		return ok && d.rex == 0 && d.set(Jmp, to)
	case 0xf7:
		reg, rm, ok := d.modrm(8)
		o := onOne[reg&7]
		return ok && o != numOps && d.wide() && rm.Kind == Register && d.set(o, rm)
	case 0xff:
		reg, rm, ok := d.modrm(8)
		return ok && reg&7 == 2 && rm.Kind == Register && !d.wide() && d.set(Call, rm)
	}
	return false
}

// The instructions that share a number and differ by three bits: numOps stands
// for one that is in no shape. They are never changed.
var (
	group  = [...]Op{Add, Or, numOps, Sbb, And, Sub, Xor, Cmp}
	shifts = [...]Op{numOps, numOps, numOps, numOps, Shl, Shr, numOps, Sar}
	// The numbers 50 to 5f behind 0f, for one float32 and for one float64.
	onFloats = [...][16]Op{
		{numOps, numOps, numOps, numOps, numOps, numOps, numOps, numOps, Addss, Mulss, Cvtss2sd, numOps, Subss, numOps, Divss, numOps},
		{numOps, Sqrtsd, numOps, numOps, numOps, numOps, numOps, numOps, Addsd, Mulsd, Cvtsd2ss, numOps, Subsd, numOps, Divsd, numOps},
	}
	onOne = [...]Op{numOps, numOps, Not, Neg, Mul, numOps, Div, Idiv}
)

func (d *decoder) arithmetic(op byte) bool {
	reg, rm, ok := d.modrm(8)
	o := group[op>>3&7]
	return ok && o != numOps && d.wide() && rm.Kind == Register && d.set(o, rm, registerArg(reg, 8))
}

// jump is a jump on a condition. The two for an overflow and the one for a
// number that is not below zero are in no shape.
func (d *decoder) jump(c Cond, size int) bool {
	to, ok := d.target(size)
	if !ok || d.rex != 0 || !known(c) {
		return false
	}
	d.inst.Cond = c
	return d.set(Jcc, to)
}

func known(c Cond) bool { return c >= B && c != 9 }

// two decodes an instruction whose number has the byte 0f in front.
func (d *decoder) two(op byte) bool {
	if d.lock {
		if op&^1 != 0xc0 && op&^1 != 0xb0 || d.rep || d.repne {
			return false
		}
		size := d.size(op)
		reg, rm, ok := d.modrm(size)
		r := registerArg(reg, size)
		o := LockXadd
		if op&^1 == 0xb0 {
			o = LockCmpxchg
		}
		return ok && size != 0 && rm.Kind == Memory && d.low(r) && d.set(o, rm, r)
	}
	if d.plain() {
		if ok, is := d.integers(op); is {
			return ok
		}
	}
	return d.floats(op)
}

// integers decodes the instructions of two for integers, and says whether the
// number is one of theirs.
func (d *decoder) integers(op byte) (ok, is bool) {
	switch {
	case op == 0x0b:
		return d.rex == 0 && d.set(Ud2), true
	case op&0xf0 == 0x40:
		reg, rm, ok := d.modrm(8)
		d.inst.Cond = Cond(op & 15)
		return ok && d.wide() && rm.Kind == Register && known(d.inst.Cond) && d.set(Cmov, registerArg(reg, 8), rm), true
	case op&0xf0 == 0x80:
		return d.jump(Cond(op&15), 4), true
	case op&0xf0 == 0x90:
		_, rm, ok := d.modrm(1)
		d.inst.Cond = Cond(op & 15)
		return ok && rm.Kind == Register && d.low(rm) && known(d.inst.Cond) && d.set(Set, rm), true
	case op == 0xaf, op == 0xbc, op == 0xbd:
		reg, rm, ok := d.modrm(8)
		o := Imul
		switch op {
		case 0xbc:
			o = Bsf
		case 0xbd:
			o = Bsr
		}
		return ok && d.wide() && rm.Kind == Register && d.set(o, registerArg(reg, 8), rm), true
	case op == 0xb6, op == 0xb7, op == 0xbe, op == 0xbf:
		reg, rm, ok := d.modrm(1 + int(op&1))
		if !ok || !d.low(rm) || d.wide() != (op&8 != 0) {
			return false, true
		}
		if d.wide() {
			return d.set(Movsx, registerArg(reg, 8), rm), true
		}
		return d.set(Movzx, registerArg(reg, 4), rm), true
	}
	return false, false
}

// floats decodes the instructions for numbers of IEEE 754.
func (d *decoder) floats(op byte) bool {
	switch {
	case d.opsize && !d.repne && !d.rep && (op == 0x6e || op == 0x7e):
		size, o := 4, Movd
		if d.wide() {
			size, o = 8, Movq
		}
		reg, rm, ok := d.modrm(size)
		x := Arg{Kind: XMM, Size: size, Reg: reg}
		if !ok || rm.Kind != Register {
			return false
		}
		if op == 0x6e {
			return d.wide() && d.set(o, x, rm) // no shape moves 32 bits this way
		}
		return d.set(o, rm, x)
	case d.repne && !d.opsize && !d.wide() && (op == 0x10 || op == 0x11):
		reg, rm, ok := d.modrm(8)
		x := Arg{Kind: XMM, Size: 8, Reg: reg}
		if !ok || rm.Kind != Memory {
			return false
		}
		if op == 0x10 {
			return d.set(Movsd, x, rm)
		}
		return d.set(Movsd, rm, x)
	case !d.repne && !d.rep && !d.wide() && op == 0x2e:
		size, o := 4, Ucomiss
		if d.opsize {
			size, o = 8, Ucomisd
		}
		reg, rm, ok := d.modrm(size)
		return ok && rm.Kind == Register && d.set(o, Arg{Kind: XMM, Size: size, Reg: reg}, xmm(rm))
	}
	if d.opsize || d.repne == d.rep {
		return false
	}
	size := 4
	if d.repne {
		size = 8
	}
	if op == 0x2a || op == 0x2c {
		reg, rm, ok := d.modrm(8)
		if !ok || !d.wide() || rm.Kind != Register {
			return false
		}
		if op == 0x2a {
			o := Cvtsi2ss
			if d.repne {
				o = Cvtsi2sd
			}
			return d.set(o, Arg{Kind: XMM, Size: size, Reg: reg}, rm)
		}
		return d.repne && d.set(Cvttsd2si, registerArg(reg, 8), xmm(rm))
	}
	o := numOps
	if op >= 0x50 && op < 0x60 {
		o = onFloats[0][op-0x50]
		if d.repne {
			o = onFloats[1][op-0x50]
		}
	}
	reg, rm, ok := d.modrm(size)
	to := size
	switch o {
	case Cvtss2sd:
		to = 8
	case Cvtsd2ss:
		to = 4
	}
	return o != numOps && ok && !d.wide() && rm.Kind == Register && d.set(o, Arg{Kind: XMM, Size: to, Reg: reg}, xmm(rm))
}
