package riscv64

import (
	"fmt"
	"strings"

	"github.com/rm4n0s/errors"
)

// A form is one way in which a mnemonic takes its operands: the bits of the
// instruction that are always the same, and for each operand what it may be and
// where it goes. A form with an address that the linker fills in has two
// instructions, an auipc and the one behind it.
type form struct {
	op, second uint32
	args       []arg
	// need is how many operands must be there; the ones behind it may be left
	// out.
	need int
}

// An arg puts one operand into the instruction. It returns what is wrong with
// the operand, or "" when nothing is.
type arg func(st *state, o Operand) string

// A state is an instruction while its operands are put into it.
type state struct {
	op, second uint32 // second is 0 for one instruction
	fix        bool   // the operand is a symbol, which the linker fills in:
	kind       FixKind
	sym        Sym
	to         Label // or a label
	zero       bool  // the address of a name goes through the zero register
	stored     Reg   // the register that a store with an address of its own stores, or Zero
	number     int64 // of a li, whose register is in op
	li         bool
}

// The operands, by their names in the table below. d, n, m and a are the places of
// the registers: the bits from 7, 15, 20 and 27. F is a register for floats. The
// ones that start with "a" and a place stand in the second instruction.
var argNames = map[string]arg{
	"d": reg(7), "n": reg(15), "m": reg(20),
	"Fd": freg(7), "Fn": freg(15), "Fm": freg(20), "Fa": freg(27),
	"Fnm": func(st *state, o Operand) string { return first(freg(15)(st, o), freg(20)(st, o)) },
	"ad":  addressed, "am": stored, "aFd": second(freg(7)), "aFm": second(freg(20)), "temp": temporary,
	"imm12": imm12, "upper": upper, "bits5": count(31), "bits6": count(63), "any": anyNumber,
	"mem": memory(false), "memto": memory(true), "base": baseOnly, "rel": relative(PairI), "relto": relative(PairS),
	"address": address, "function": callee, "near": target, "far": target,
	"before": access(24), "behind": access(20), "rm": rounding,
}

// table has the forms of every mnemonic, in the order in which they are tried: the
// mnemonic, the bits, those of the second instruction behind a +, and the
// operands; those in brackets may be left out.
const table = `
lui           00000037          d upper
auipc         00000017          d upper
addi          00000013          d n imm12
slti          00002013          d n imm12
sltiu         00003013          d n imm12
xori          00004013          d n imm12
ori           00006013          d n imm12
andi          00007013          d n imm12
slli          00001013          d n bits6
srli          00005013          d n bits6
srai          40005013          d n bits6
addiw         0000001b          d n imm12
slliw         0000101b          d n bits5
srliw         0000501b          d n bits5
sraiw         4000501b          d n bits5

add           00000033          d n m
sub           40000033          d n m
sll           00001033          d n m
slt           00002033          d n m
sltu          00003033          d n m
xor           00004033          d n m
srl           00005033          d n m
sra           40005033          d n m
or            00006033          d n m
and           00007033          d n m
addw          0000003b          d n m
subw          4000003b          d n m
sllw          0000103b          d n m
srlw          0000503b          d n m
sraw          4000503b          d n m
mul           02000033          d n m
mulh          02001033          d n m
mulhsu        02002033          d n m
mulhu         02003033          d n m
div           02004033          d n m
divu          02005033          d n m
rem           02006033          d n m
remu          02007033          d n m
mulw          0200003b          d n m
divw          0200403b          d n m
divuw         0200503b          d n m
remw          0200603b          d n m
remuw         0200703b          d n m

li            00000000          d any
la            00000017+00000013 ad address
mv            00000013          d n
not           fff04013          d n
neg           40000033          d m
negw          4000003b          d m
sext.w        0000001b          d n
zext.b        0ff07013          d n
seqz          00103013          d n
snez          00003033          d m
sltz          00002033          d n
sgtz          00002033          d m
nop           00000013

beq           00000063          n m near
bne           00001063          n m near
blt           00004063          n m near
bge           00005063          n m near
bltu          00006063          n m near
bgeu          00007063          n m near
bgt           00004063          m n near
ble           00005063          m n near
bgtu          00006063          m n near
bleu          00007063          m n near
beqz          00000063          n near
bnez          00001063          n near
bltz          00004063          n near
bgez          00005063          n near
bgtz          00004063          m near
blez          00005063          m near
j             0000006f          far
jal           000000ef          far
jal           0000006f          d far
jalr          00000067          d n imm12
jalr          000000e7          n
jr            00000067          n
ret           00008067
call          00000097+000080e7 function
tail          00000317+00030067 function
ecall         00000073
ebreak        00100073
unimp         c0001073
fence         0000000f          before behind
fence         0ff0000f
fence.tso     8330000f
fence.i       0000100f

lb            00000003          d mem
lb            00000017+00000003 ad rel
lh            00001003          d mem
lh            00000017+00001003 ad rel
lw            00002003          d mem
lw            00000017+00002003 ad rel
ld            00003003          d mem
ld            00000017+00003003 ad rel
lbu           00004003          d mem
lbu           00000017+00004003 ad rel
lhu           00005003          d mem
lhu           00000017+00005003 ad rel
lwu           00006003          d mem
lwu           00000017+00006003 ad rel
sb            00000023          m memto
sb            00000017+00000023 am relto temp
sh            00001023          m memto
sh            00000017+00001023 am relto temp
sw            00002023          m memto
sw            00000017+00002023 am relto temp
sd            00003023          m memto
sd            00000017+00003023 am relto temp
flw           00002007          Fd mem
flw           00000017+00002007 aFd rel temp
fld           00003007          Fd mem
fld           00000017+00003007 aFd rel temp
fsw           00002027          Fm memto
fsw           00000017+00002027 aFm relto temp
fsd           00003027          Fm memto
fsd           00000017+00003027 aFm relto temp

lr.w          1000202f          d base
lr.w.aq       1400202f          d base
lr.w.aqrl     1600202f          d base
sc.w          1800202f          d m base
sc.w.rl       1a00202f          d m base
sc.w.aqrl     1e00202f          d m base
amoswap.w     0800202f          d m base
amoswap.w.aq  0c00202f          d m base
amoswap.w.rl  0a00202f          d m base
amoswap.w.aqrl 0e00202f          d m base
amoadd.w      0000202f          d m base
amoadd.w.aq   0400202f          d m base
amoadd.w.rl   0200202f          d m base
amoadd.w.aqrl 0600202f          d m base
amoxor.w      2000202f          d m base
amoxor.w.aq   2400202f          d m base
amoxor.w.rl   2200202f          d m base
amoxor.w.aqrl 2600202f          d m base
amoand.w      6000202f          d m base
amoand.w.aq   6400202f          d m base
amoand.w.rl   6200202f          d m base
amoand.w.aqrl 6600202f          d m base
amoor.w       4000202f          d m base
amoor.w.aq    4400202f          d m base
amoor.w.rl    4200202f          d m base
amoor.w.aqrl  4600202f          d m base
amomin.w      8000202f          d m base
amomin.w.aq   8400202f          d m base
amomin.w.rl   8200202f          d m base
amomin.w.aqrl 8600202f          d m base
amomax.w      a000202f          d m base
amomax.w.aq   a400202f          d m base
amomax.w.rl   a200202f          d m base
amomax.w.aqrl a600202f          d m base
amominu.w     c000202f          d m base
amominu.w.aq  c400202f          d m base
amominu.w.rl  c200202f          d m base
amominu.w.aqrl c600202f          d m base
amomaxu.w     e000202f          d m base
amomaxu.w.aq  e400202f          d m base
amomaxu.w.rl  e200202f          d m base
amomaxu.w.aqrl e600202f          d m base
lr.d          1000302f          d base
lr.d.aq       1400302f          d base
lr.d.aqrl     1600302f          d base
sc.d          1800302f          d m base
sc.d.rl       1a00302f          d m base
sc.d.aqrl     1e00302f          d m base
amoswap.d     0800302f          d m base
amoswap.d.aq  0c00302f          d m base
amoswap.d.rl  0a00302f          d m base
amoswap.d.aqrl 0e00302f          d m base
amoadd.d      0000302f          d m base
amoadd.d.aq   0400302f          d m base
amoadd.d.rl   0200302f          d m base
amoadd.d.aqrl 0600302f          d m base
amoxor.d      2000302f          d m base
amoxor.d.aq   2400302f          d m base
amoxor.d.rl   2200302f          d m base
amoxor.d.aqrl 2600302f          d m base
amoand.d      6000302f          d m base
amoand.d.aq   6400302f          d m base
amoand.d.rl   6200302f          d m base
amoand.d.aqrl 6600302f          d m base
amoor.d       4000302f          d m base
amoor.d.aq    4400302f          d m base
amoor.d.rl    4200302f          d m base
amoor.d.aqrl  4600302f          d m base
amomin.d      8000302f          d m base
amomin.d.aq   8400302f          d m base
amomin.d.rl   8200302f          d m base
amomin.d.aqrl 8600302f          d m base
amomax.d      a000302f          d m base
amomax.d.aq   a400302f          d m base
amomax.d.rl   a200302f          d m base
amomax.d.aqrl a600302f          d m base
amominu.d     c000302f          d m base
amominu.d.aq  c400302f          d m base
amominu.d.rl  c200302f          d m base
amominu.d.aqrl c600302f          d m base
amomaxu.d     e000302f          d m base
amomaxu.d.aq  e400302f          d m base
amomaxu.d.rl  e200302f          d m base
amomaxu.d.aqrl e600302f          d m base

fadd.s        00007053          Fd Fn Fm [rm]
fsub.s        08007053          Fd Fn Fm [rm]
fmul.s        10007053          Fd Fn Fm [rm]
fdiv.s        18007053          Fd Fn Fm [rm]
fsqrt.s       58007053          Fd Fn [rm]
fmadd.s       00007043          Fd Fn Fm Fa [rm]
fmsub.s       00007047          Fd Fn Fm Fa [rm]
fnmsub.s      0000704b          Fd Fn Fm Fa [rm]
fnmadd.s      0000704f          Fd Fn Fm Fa [rm]
fsgnj.s       20000053          Fd Fn Fm
fsgnjn.s      20001053          Fd Fn Fm
fsgnjx.s      20002053          Fd Fn Fm
fmv.s         20000053          Fd Fnm
fneg.s        20001053          Fd Fnm
fabs.s        20002053          Fd Fnm
fmin.s        28000053          Fd Fn Fm
fmax.s        28001053          Fd Fn Fm
fle.s         a0000053          d Fn Fm
flt.s         a0001053          d Fn Fm
feq.s         a0002053          d Fn Fm
fge.s         a0000053          d Fm Fn
fgt.s         a0001053          d Fm Fn
fclass.s      e0001053          d Fn
fcvt.w.s      c0007053          d Fn [rm]
fcvt.wu.s     c0107053          d Fn [rm]
fcvt.l.s      c0207053          d Fn [rm]
fcvt.lu.s     c0307053          d Fn [rm]
fcvt.s.w      d0007053          Fd n [rm]
fcvt.s.wu     d0107053          Fd n [rm]
fcvt.s.l      d0207053          Fd n [rm]
fcvt.s.lu     d0307053          Fd n [rm]
fadd.d        02007053          Fd Fn Fm [rm]
fsub.d        0a007053          Fd Fn Fm [rm]
fmul.d        12007053          Fd Fn Fm [rm]
fdiv.d        1a007053          Fd Fn Fm [rm]
fsqrt.d       5a007053          Fd Fn [rm]
fmadd.d       02007043          Fd Fn Fm Fa [rm]
fmsub.d       02007047          Fd Fn Fm Fa [rm]
fnmsub.d      0200704b          Fd Fn Fm Fa [rm]
fnmadd.d      0200704f          Fd Fn Fm Fa [rm]
fsgnj.d       22000053          Fd Fn Fm
fsgnjn.d      22001053          Fd Fn Fm
fsgnjx.d      22002053          Fd Fn Fm
fmv.d         22000053          Fd Fnm
fneg.d        22001053          Fd Fnm
fabs.d        22002053          Fd Fnm
fmin.d        2a000053          Fd Fn Fm
fmax.d        2a001053          Fd Fn Fm
fle.d         a2000053          d Fn Fm
flt.d         a2001053          d Fn Fm
feq.d         a2002053          d Fn Fm
fge.d         a2000053          d Fm Fn
fgt.d         a2001053          d Fm Fn
fclass.d      e2001053          d Fn
fcvt.w.d      c2007053          d Fn [rm]
fcvt.wu.d     c2107053          d Fn [rm]
fcvt.l.d      c2207053          d Fn [rm]
fcvt.lu.d     c2307053          d Fn [rm]
fcvt.d.w      d2000053          Fd n
fcvt.d.wu     d2100053          Fd n
fcvt.d.l      d2207053          Fd n [rm]
fcvt.d.lu     d2307053          Fd n [rm]
fcvt.s.d      40107053          Fd Fn [rm]
fcvt.d.s      42000053          Fd Fn
fmv.x.w       e0000053          d Fn
fmv.w.x       f0000053          Fd n
fmv.x.d       e2000053          d Fn
fmv.d.x       f2000053          Fd n
`

// instructions has the forms of every mnemonic.
var instructions = func() map[string][]form {
	m := map[string][]form{}
	for line := range strings.Lines(table) {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		var f form
		one, two, _ := strings.Cut(fields[1], "+")
		for _, x := range []struct {
			text string
			to   *uint32
		}{{one, &f.op}, {two, &f.second}} {
			if x.text == "" {
				continue
			}
			if _, err := fmt.Sscanf(x.text, "%x", x.to); err != nil {
				panic(err)
			}
		}
		for _, a := range fields[2:] {
			name, optional := strings.CutPrefix(a, "[")
			x := argNames[strings.TrimSuffix(name, "]")]
			if x == nil {
				panic("riscv64: no operand " + name)
			}
			if !optional {
				f.need++
			}
			f.args = append(f.args, x)
		}
		m[fields[0]] = append(m[fields[0]], f)
	}
	return m
}()

// IsInstruction reports whether Encode knows the mnemonic.
func IsInstruction(mnemonic string) bool { _, ok := instructions[mnemonic]; return ok }

// TakesLabel reports whether the instruction is a jump to a label, in place of a
// call or an address that the linker fills in.
func TakesLabel(mnemonic string) bool {
	return mnemonic[0] == 'b' || mnemonic == "j" || mnemonic == "jal"
}

// Encode writes the instruction that the assembler reads as the mnemonic and its
// operands, the destination first and the register that is stored first. A li is as
// many instructions as its number needs, and an address that the linker fills in
// takes two.
//
// It fails with the tag UnknownInstruction for a mnemonic that it does not know,
// and with BadOperand when the instruction does not take these operands; the
// metadata "operand" is the position of the wrong one, from 0, or -1 when they
// are wrong together. After an error the buffer is as it was.
func (b *Buf) Encode(mnemonic string, ops ...Operand) error {
	forms, ok := instructions[mnemonic]
	if !ok {
		return errors.New(TagUnknownInstruction, "unknown instruction "+mnemonic, "mnemonic", mnemonic)
	}
	if at, msg := b.encode(forms, ops); msg != "" {
		if at == len(ops) {
			at = -1
		}
		return errors.New(TagBadOperand, mnemonic+": "+msg, "mnemonic", mnemonic, "operand", at)
	}
	return nil
}

// encode writes the instruction in the first of the forms that takes the
// operands. When none does, it returns the operand that the form that came
// furthest did not take, and why: len(ops) is one that is missing.
func (b *Buf) encode(forms []form, ops []Operand) (at int, msg string) {
	at = -1
	for i := range forms {
		var st state
		bad, why := forms[i].fill(&st, ops)
		if why == "" {
			b.put(&st)
			return 0, ""
		}
		switch {
		case bad > at || bad == at && (general(msg) && why != tooMany || msg == tooMany):
			at, msg = bad, why
		case bad == at && why != msg && bad < len(ops) && !general(why):
			msg = "the instruction takes no " + kindName(ops[bad]) + " here"
		}
	}
	if at < len(ops) && general(msg) && len(forms) > 1 {
		msg = "the instruction takes no " + kindName(ops[at]) + " here"
	}
	return at, msg
}

// tooMany is the message of a form that is too short.
const tooMany = "the instruction has one operand more than it takes"

// general reports whether a message says no more than which kind of operand a form
// has, so that what another form says of the operand is better.
func general(msg string) bool { return strings.Contains(msg, " is expected") }

// fill puts the operands into the instruction.
func (f *form) fill(st *state, ops []Operand) (int, string) {
	st.op, st.second = f.op, f.second
	for i, o := range ops {
		if i == len(f.args) {
			return i, tooMany
		}
		if msg := f.args[i](st, o); msg != "" {
			return i, msg
		}
	}
	if len(ops) < f.need {
		return len(ops), "an operand is missing"
	}
	return 0, ""
}

// put writes the finished instruction.
func (b *Buf) put(st *state) {
	switch {
	case st.li:
		b.MovI(Reg(st.op>>7), st.number)
	case st.fix:
		b.pair(st.op, st.second, st.kind, st.sym.Num, st.sym.Disp)
	case st.to != 0:
		b.toLabel(st.to, st.op)
	default:
		b.word(st.op)
	}
}

// kindName says what an operand is, for a diagnostic.
func kindName(o Operand) string {
	switch o := o.(type) {
	case Reg:
		return "register " + o.String()
	case FReg:
		return "register for floats"
	case Imm:
		return "number " + o.String()
	case Mem:
		if o.Sym >= 0 {
			return "memory at a name"
		}
		return "memory"
	case Rounding:
		return "way to round"
	case Access:
		return "set of accesses"
	}
	return "name"
}

// first returns the first message that is one.
func first(msgs ...string) string {
	for _, msg := range msgs {
		if msg != "" {
			return msg
		}
	}
	return ""
}

// reg takes an integer register at the place given.
func reg(at uint) arg {
	return func(st *state, o Operand) string {
		r, ok := o.(Reg)
		switch {
		case !ok:
			return "an integer register is expected"
		case r > T6:
			return "there is no such register"
		}
		st.op |= uint32(r) << at
		return ""
	}
}

// freg takes a register for floats at the place given.
func freg(at uint) arg {
	return func(st *state, o Operand) string {
		r, ok := o.(FReg)
		switch {
		case !ok:
			return "a register for floats is expected"
		case r > FT11:
			return "there is no such register"
		}
		st.op |= uint32(r) << at
		return ""
	}
}

// second takes an operand of the second instruction.
func second(x arg) arg {
	return func(st *state, o Operand) string {
		st.op, st.second = st.second, st.op
		msg := x(st, o)
		st.op, st.second = st.second, st.op
		return msg
	}
}

// through takes the register that has the upper part of an address between the two
// instructions.
func through(st *state, o Operand) string { return first(reg(7)(st, o), second(reg(15))(st, o)) }

// noAddress is what is wrong with the zero register there, which forgets it.
const noAddress = "the address goes through the register, and zero holds none"

// addressed is the register of an address, or of what is loaded there, which the
// address goes through. The operand behind it says whether there is one, and refuses
// the zero register.
func addressed(st *state, o Operand) string {
	st.zero = o == Zero
	return first(through(st, o), second(reg(7))(st, o))
}

// stored is a register that is stored at a name.
func stored(st *state, o Operand) string {
	msg := second(reg(20))(st, o)
	if msg == "" {
		st.stored = o.(Reg)
	}
	return msg
}

// temporary is the register that the address goes through where the instruction
// loads no integer register.
func temporary(st *state, o Operand) string {
	msg := through(st, o)
	if msg == "" && o == Zero {
		msg = noAddress
	}
	if msg == "" && o == st.stored {
		msg = "the address goes through the register, which is stored: name another one"
	}
	return msg
}

// integer returns the number of an operand.
func integer(o Operand) (int64, string) {
	i, ok := o.(Imm)
	if !ok {
		return 0, "a number is expected"
	}
	return int64(i), ""
}

// imm12 is a number with 12 bits and a sign.
func imm12(st *state, o Operand) string {
	v, msg := integer(o)
	if msg == "" && !Small(v) {
		msg = "the number is from -2048 to 2047"
	}
	st.op |= uint32(v) & 0xfff << 20
	return msg
}

// upper is the number of a lui and an auipc: the upper 20 bits.
func upper(st *state, o Operand) string {
	v, msg := integer(o)
	if msg == "" && (v < 0 || v > 1<<20-1) {
		msg = "the number has 20 bits, from 0 to 1048575"
	}
	st.op |= uint32(v) << 12
	return msg
}

// count is the number of bits of a shift.
func count(most int64) arg {
	return func(st *state, o Operand) string {
		v, msg := integer(o)
		if msg == "" && (v < 0 || v > most) {
			msg = fmt.Sprintf("a shift is by 0 to %d bits", most)
		}
		st.op |= uint32(v) << 20
		return msg
	}
}

// anyNumber is the number of a li.
func anyNumber(st *state, o Operand) string {
	v, msg := integer(o)
	st.li, st.number = true, v
	return msg
}

// memory is the address of a load, or of a store, which has the two halves of the
// number in other places.
func memory(store bool) arg {
	return func(st *state, o Operand) string {
		m, ok := o.(Mem)
		switch {
		case !ok:
			return "memory is expected"
		case m.Sym >= 0:
			return "a register with an address is expected"
		case m.Base > T6:
			return "there is no such register"
		case !Small(m.Disp):
			return "the distance is from -2048 to 2047"
		}
		st.op |= uint32(m.Base) << 15
		if store {
			st.op |= storeBits(m.Disp)
		} else {
			st.op |= uint32(m.Disp) & 0xfff << 20
		}
		return ""
	}
}

// storeBits returns the 12 bits of the distance of a store in their places.
func storeBits(d int64) uint32 { return uint32(d)>>5&0x7f<<25 | uint32(d)&31<<7 }

// baseOnly is an address that is a register alone.
func baseOnly(st *state, o Operand) string {
	msg := memory(false)(st, o)
	if m, ok := o.(Mem); ok && msg == "" && m.Disp != 0 {
		msg = "the address is a register alone"
	}
	return msg
}

// relative is the memory at a name.
func relative(kind FixKind) arg {
	return func(st *state, o Operand) string {
		m, ok := o.(Mem)
		if !ok || m.Sym < 0 {
			return "the memory at a name is expected"
		}
		if st.zero {
			return noAddress
		}
		return toSymbol(kind)(st, Sym{m.Sym, m.Disp})
	}
}

// toSymbol is an address that the linker fills in.
func toSymbol(kind FixKind) arg {
	return func(st *state, o Operand) string {
		s, ok := o.(Sym)
		if !ok {
			return "a name is expected"
		}
		st.fix, st.kind, st.sym = true, kind, s
		return ""
	}
}

// address is the name whose address a la gives.
func address(st *state, o Operand) string {
	msg := toSymbol(PairI)(st, o)
	if msg == "" && st.zero {
		msg = noAddress
	}
	return msg
}

// callee is the name that a call goes to.
func callee(st *state, o Operand) string {
	if s, ok := o.(Sym); ok && s.Disp != 0 {
		return "a call goes to a name, without a distance"
	}
	return toSymbol(PairCall)(st, o)
}

// target is a label.
func target(st *state, o Operand) string {
	l, ok := o.(Label)
	if !ok {
		return "a label of the same section is expected"
	}
	st.to = l
	return ""
}

// access is what a fence orders before it, or behind it.
func access(at uint) arg {
	return func(st *state, o Operand) string {
		a, ok := o.(Access)
		if !ok || a == 0 || a > 15 {
			return "a set of accesses is expected: the letters i, o, r and w, in this order"
		}
		st.op |= uint32(a) << at
		return ""
	}
}

// rounding is the way to round, in place of DYN.
func rounding(st *state, o Operand) string {
	r, ok := o.(Rounding)
	if !ok || r > DYN || r > RMM && r < DYN {
		return "a way to round is expected: rne, rtz, rdn, rup, rmm or dyn"
	}
	st.op = st.op&^(7<<12) | uint32(r)<<12
	return ""
}

const (
	// TagUnknownInstruction is the tag of the error of Encode for a mnemonic
	// that it does not know.
	TagUnknownInstruction = "UnknownInstruction"
	// TagBadOperand is the tag of the error of Encode for operands that the
	// instruction does not take.
	TagBadOperand = "BadOperand"
)
