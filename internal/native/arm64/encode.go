package arm64

import (
	"fmt"
	"math"
	"math/bits"
	"strings"

	"github.com/rm4n0s/errors"
)

// A form is one way in which a mnemonic takes its operands: the bits of the
// instruction that are always the same, and for each operand what it may be and
// where it goes.
type form struct {
	op   uint32
	args []arg
	// need is how many operands must be there; the ones behind it may be left
	// out.
	need int
}

// An arg puts one operand into the instruction. It returns what is wrong with
// the operand, or "" when nothing is.
type arg func(st *state, o Operand) string

// A state is an instruction while its operands are put into it.
type state struct {
	op   uint32
	b    *Buf
	w    Width // of the integer registers that have the width of the instruction, or 0
	f    Width // the same for the floats
	last Reg   // the register that was put in last, for a mod behind it
	lw   Width // and its width
	sp   bool  // a register before was sp
	// halved says that the last register is smaller than the instruction, so that
	// an extension must stand behind it.
	halved bool
	elem   uint32 // the power of two of the bytes of an element of the vectors
	fix    bool   // the operand is a symbol, which the linker fills in:
	kind   FixKind
	sym    Sym
	to     Label // or a label
}

// The operands, by their names in the table below. A name with a big R is a
// register with the width of the instruction, with X or W one of 64 or 32 bits;
// F is a float with the size of the instruction. The letter behind says the
// place: d and t the bits 0 to 4, n those from 5, a and t2 from 10, m from 16.
var argNames = map[string]arg{
	"Rd": reg(0, 0, false), "Rt": reg(0, 0, false), "Rn": reg(5, 0, false), "Rm": reg(16, 0, false), "Ra": reg(10, 0, false),
	"Rd|sp": reg(0, 0, true), "Rn|sp": reg(5, 0, true),
	"Xd": reg(0, W64, false), "Xn": reg(5, W64, false), "Xm": reg(16, W64, false), "Xa": reg(10, W64, false),
	"Xt": reg(0, W64, false), "Xt2": reg(10, W64, false),
	"Wd": reg(0, W32, false), "Wn": reg(5, W32, false), "Wm": reg(16, W32, false),
	"Wt": reg(0, W32, false), "Wt2": reg(10, W32, false), "Ws": reg(16, W32, false),
	"Rnm": twice, "Re": extended,

	"Fd": freg(0, 0), "Fn": freg(5, 0), "Fm": freg(16, 0),
	"Bt": freg(0, W8), "Ht": freg(0, W16), "St": freg(0, W32), "Dt": freg(0, W64), "Qt": freg(0, W128),
	"St2": freg(10, W32), "Dt2": freg(10, W64), "Qt2": freg(10, W128),
	"Sd": freg(0, W32), "Dd": freg(0, W64), "Sn": freg(5, W32), "Dn": freg(5, W64),

	"addimm": addImm, "lsl12": lsl12, "shift": shifted(ASR), "shiftror": shifted(ROR), "extend": extendMod,
	"mask": maskImm, "wide": wideImm, "halfword": halfword, "imm16": number(0, 1<<16-1, 5), "imm16@0": number(0, 1<<16-1, 0),
	"lslby": lslBy, "lsrby": number2(func(st *state, n uint32) uint32 { return n<<16 | (st.size()-1)<<10 }), "rorby": rorBy,
	"lsb": number2(func(_ *state, n uint32) uint32 { return n << 16 }), "imms": number2(func(_ *state, n uint32) uint32 { return n << 10 }),
	"backlsb": number2(func(st *state, n uint32) uint32 { return (st.size() - n) % st.size() << 16 }),
	"width":   fieldWidth(true), "backwidth": fieldWidth(false),
	"cond": condition(12, false), "notcond": condition(12, true),
	"nzcv": number(0, 15, 0), "imm5": number(0, 31, 16), "bit": bitNumber,
	"barrier": barrier, "float": floatImm, "zero": floatZero,
	"target": target, "call": toSymbol(Call26), "jump": toSymbol(Jump26), "page": page, "low": lowBits,
	"mem1": memory(0), "mem2": memory(1), "mem4": memory(2), "mem8": memory(3), "mem16": memory(4),
	"unscaled": unscaled, "pair4": pair(2), "pair8": pair(3), "pair16": pair(4), "base": baseOnly,
}

// table has the forms of every mnemonic, in the order in which they are tried: the
// mnemonic, the bits, and the operands; those in brackets may be left out. The
// bit 31 is set when the instruction has 64 bits, and in the instructions with
// an N the bit 22 too.
const table = `
mov      2a0003e0 Rd Rm
mov      11000000 Rd|sp Rn|sp
mov      00000000 Rd|sp wide
movz     52800000 Rd imm16 [halfword]
movn     12800000 Rd imm16 [halfword]
movk     72800000 Rd imm16 [halfword]
mvn      2a2003e0 Rd Rm [shiftror]

add      11000000 Rd|sp Rn|sp addimm [lsl12]
add      0b000000 Rd Rn Rm [shift]
add      0b200000 Rd|sp Rn|sp Re [extend]
add      91000000 Xd|sp Xn|sp low
adds     31000000 Rd Rn|sp addimm [lsl12]
adds     2b000000 Rd Rn Rm [shift]
adds     2b200000 Rd Rn|sp Re [extend]
sub      51000000 Rd|sp Rn|sp addimm [lsl12]
sub      4b000000 Rd Rn Rm [shift]
sub      4b200000 Rd|sp Rn|sp Re [extend]
subs     71000000 Rd Rn|sp addimm [lsl12]
subs     6b000000 Rd Rn Rm [shift]
subs     6b200000 Rd Rn|sp Re [extend]
cmp      7100001f Rn|sp addimm [lsl12]
cmp      6b00001f Rn Rm [shift]
cmp      6b20001f Rn|sp Re [extend]
cmn      3100001f Rn|sp addimm [lsl12]
cmn      2b00001f Rn Rm [shift]
cmn      2b20001f Rn|sp Re [extend]
neg      4b0003e0 Rd Rm [shift]
negs     6b0003e0 Rd Rm [shift]
adc      1a000000 Rd Rn Rm
adcs     3a000000 Rd Rn Rm
sbc      5a000000 Rd Rn Rm
sbcs     7a000000 Rd Rn Rm

and      12000000 Rd|sp Rn mask
and      0a000000 Rd Rn Rm [shiftror]
orr      32000000 Rd|sp Rn mask
orr      2a000000 Rd Rn Rm [shiftror]
eor      52000000 Rd|sp Rn mask
eor      4a000000 Rd Rn Rm [shiftror]
ands     72000000 Rd Rn mask
ands     6a000000 Rd Rn Rm [shiftror]
bic      0a200000 Rd Rn Rm [shiftror]
bics     6a200000 Rd Rn Rm [shiftror]
orn      2a200000 Rd Rn Rm [shiftror]
eon      4a200000 Rd Rn Rm [shiftror]
tst      7200001f Rn mask
tst      6a00001f Rn Rm [shiftror]

lsl      1ac02000 Rd Rn Rm
lsl    N 53000000 Rd Rn lslby
lsr      1ac02400 Rd Rn Rm
lsr    N 53000000 Rd Rn lsrby
asr      1ac02800 Rd Rn Rm
asr    N 13000000 Rd Rn lsrby
ror      1ac02c00 Rd Rn Rm
ror    N 13800000 Rd Rn rorby
ubfx   N 53000000 Rd Rn lsb width
sbfx   N 13000000 Rd Rn lsb width
bfxil  N 33000000 Rd Rn lsb width
ubfiz  N 53000000 Rd Rn backlsb backwidth
sbfiz  N 13000000 Rd Rn backlsb backwidth
bfi    N 33000000 Rd Rn backlsb backwidth
extr   N 13800000 Rd Rn Rm imms
uxtb     53001c00 Wd Wn
uxth     53003c00 Wd Wn
sxtb   N 13001c00 Rd Wn
sxth   N 13003c00 Rd Wn
sxtw     93407c00 Xd Wn
clz      5ac01000 Rd Rn
rbit     5ac00000 Rd Rn
rev16    5ac00400 Rd Rn
rev32    dac00800 Xd Xn
rev      5ac00800 Wd Wn
rev      dac00c00 Xd Xn

mul      1b007c00 Rd Rn Rm
mneg     1b00fc00 Rd Rn Rm
madd     1b000000 Rd Rn Rm Ra
msub     1b008000 Rd Rn Rm Ra
smull    9b207c00 Xd Wn Wm
umull    9ba07c00 Xd Wn Wm
smulh    9b407c00 Xd Xn Xm
umulh    9bc07c00 Xd Xn Xm
sdiv     1ac00c00 Rd Rn Rm
udiv     1ac00800 Rd Rn Rm

csel     1a800000 Rd Rn Rm cond
csinc    1a800400 Rd Rn Rm cond
csinv    5a800000 Rd Rn Rm cond
csneg    5a800400 Rd Rn Rm cond
cset     1a9f07e0 Rd notcond
csetm    5a9f03e0 Rd notcond
cinc     1a800400 Rd Rnm notcond
cinv     5a800000 Rd Rnm notcond
cneg     5a800400 Rd Rnm notcond
ccmp     7a400000 Rn Rm nzcv cond
ccmp     7a400800 Rn imm5 nzcv cond

b        14000000 target
b        14000000 jump
bl       94000000 target
bl       94000000 call
cbz      34000000 Rt target
cbnz     35000000 Rt target
tbz      36000000 Rt bit target
tbnz     37000000 Rt bit target
br       d61f0000 Xn
blr      d63f0000 Xn
ret      d65f0000 Xn
ret      d65f03c0
adr      10000000 Xd target
adrp     90000000 Xd page
svc      d4000001 imm16
brk      d4200000 imm16
udf      00000000 imm16@0
nop      d503201f
dmb      d50330bf barrier

ldr      b8400000 Wt mem4
ldr      f8400000 Xt mem8
ldr      3c400000 Bt mem1
ldr      7c400000 Ht mem2
ldr      bc400000 St mem4
ldr      fc400000 Dt mem8
ldr      3cc00000 Qt mem16
ldr      18000000 Wt target
ldr      58000000 Xt target
ldr      1c000000 St target
ldr      5c000000 Dt target
ldr      9c000000 Qt target
ldrb     38400000 Wt mem1
ldrh     78400000 Wt mem2
ldrsb    38c00000 Wt mem1
ldrsb    38800000 Xt mem1
ldrsh    78c00000 Wt mem2
ldrsh    78800000 Xt mem2
ldrsw    b8800000 Xt mem4
ldrsw    98000000 Xt target
str      b8000000 Wt mem4
str      f8000000 Xt mem8
str      3c000000 Bt mem1
str      7c000000 Ht mem2
str      bc000000 St mem4
str      fc000000 Dt mem8
str      3c800000 Qt mem16
strb     38000000 Wt mem1
strh     78000000 Wt mem2
ldur     b8400000 Wt unscaled
ldur     f8400000 Xt unscaled
ldur     3c400000 Bt unscaled
ldur     7c400000 Ht unscaled
ldur     bc400000 St unscaled
ldur     fc400000 Dt unscaled
ldur     3cc00000 Qt unscaled
ldurb    38400000 Wt unscaled
ldurh    78400000 Wt unscaled
ldursb   38c00000 Wt unscaled
ldursb   38800000 Xt unscaled
ldursh   78c00000 Wt unscaled
ldursh   78800000 Xt unscaled
ldursw   b8800000 Xt unscaled
stur     b8000000 Wt unscaled
stur     f8000000 Xt unscaled
stur     3c000000 Bt unscaled
stur     7c000000 Ht unscaled
stur     bc000000 St unscaled
stur     fc000000 Dt unscaled
stur     3c800000 Qt unscaled
sturb    38000000 Wt unscaled
sturh    78000000 Wt unscaled
ldp      28400000 Wt Wt2 pair4
ldp      a8400000 Xt Xt2 pair8
ldp      2c400000 St St2 pair4
ldp      6c400000 Dt Dt2 pair8
ldp      ac400000 Qt Qt2 pair16
ldpsw    68400000 Xt Xt2 pair4
stp      28000000 Wt Wt2 pair4
stp      a8000000 Xt Xt2 pair8
stp      2c000000 St St2 pair4
stp      6c000000 Dt Dt2 pair8
stp      ac000000 Qt Qt2 pair16

ldxr     885f7c00 Wt base
ldxr     c85f7c00 Xt base
ldxrb    085f7c00 Wt base
ldxrh    485f7c00 Wt base
ldaxr    885ffc00 Wt base
ldaxr    c85ffc00 Xt base
ldaxrb   085ffc00 Wt base
ldaxrh   485ffc00 Wt base
stxr     88007c00 Ws Wt base
stxr     c8007c00 Ws Xt base
stxrb    08007c00 Ws Wt base
stxrh    48007c00 Ws Wt base
stlxr    8800fc00 Ws Wt base
stlxr    c800fc00 Ws Xt base
stlxrb   0800fc00 Ws Wt base
stlxrh   4800fc00 Ws Wt base
ldar     88dffc00 Wt base
ldar     c8dffc00 Xt base
ldarb    08dffc00 Wt base
ldarh    48dffc00 Wt base
stlr     889ffc00 Wt base
stlr     c89ffc00 Xt base
stlrb    089ffc00 Wt base
stlrh    489ffc00 Wt base

fmov     1e204000 Fd Fn
fmov     1e201000 Fd float
fmov     1e260000 Wd Sn
fmov     9e660000 Xd Dn
fmov     1e270000 Sd Wn
fmov     9e670000 Dd Xn
fadd     1e202800 Fd Fn Fm
fsub     1e203800 Fd Fn Fm
fmul     1e200800 Fd Fn Fm
fdiv     1e201800 Fd Fn Fm
fneg     1e214000 Fd Fn
fabs     1e20c000 Fd Fn
fsqrt    1e21c000 Fd Fn
fcmp     1e202000 Fn Fm
fcmp     1e202008 Fn zero
fcsel    1e200c00 Fd Fn Fm cond
fcvt     1e22c000 Dd Sn
fcvt     1e624000 Sd Dn
fcvtzs   1e380000 Rd Fn
fcvtzu   1e390000 Rd Fn
scvtf    1e220000 Fd Rn
ucvtf    1e230000 Fd Rn
`

// instructions has the forms of every mnemonic.
var instructions = func() map[string][]form {
	argNames["Xd|sp"], argNames["Xn|sp"] = reg(0, W64, true), reg(5, W64, true)
	m := map[string][]form{}
	for line := range strings.Lines(table + tableNEON) {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		name, rest := fields[0], fields[1:]
		var f form
		alsoN := rest[0] == "N"
		if alsoN {
			rest = rest[1:]
		}
		if _, err := fmt.Sscanf(rest[0], "%x", &f.op); err != nil {
			panic(err)
		}
		for _, a := range rest[1:] {
			name, optional := strings.CutPrefix(a, "[")
			name = strings.TrimSuffix(name, "]")
			x := argNames[name]
			if x == nil {
				x = argNEON(name)
			}
			if x == nil {
				panic("arm64: no operand " + name)
			}
			if !optional {
				f.need++
			}
			f.args = append(f.args, x)
		}
		if alsoN {
			// The first register says the width, and with it both bits.
			first := f.args[0]
			f.args[0] = func(st *state, o Operand) string {
				msg := first(st, o)
				if st.w == W64 {
					st.op |= 1 << 22
				}
				return msg
			}
		}
		m[name] = append(m[name], f)
	}
	for name, c := range conditions {
		m["b."+name] = []form{{op: 0x54000000 | uint32(c), args: []arg{target}, need: 1}}
	}
	return m
}()

// IsInstruction reports whether Encode knows the mnemonic.
func IsInstruction(mnemonic string) bool { _, ok := instructions[mnemonic]; return ok }

// Encode writes the instruction that the assembler reads as the mnemonic and its
// operands, the destination first. Where the processor has several encodings of
// one instruction, Encode chooses the one that GNU as chooses.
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
		st := state{b: b}
		bad, why := forms[i].fill(&st, ops)
		if why == "" {
			b.put(&st)
			return 0, ""
		}
		switch {
		case bad > at || bad == at && general(msg):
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

// general reports whether a message says no more than which kind of operand a form
// has, so that what another form says of the operand is better.
func general(msg string) bool { return strings.Contains(msg, " is expected") }

// fill puts the operands into the instruction.
func (f *form) fill(st *state, ops []Operand) (int, string) {
	st.op = f.op
	for i, o := range ops {
		if i == len(f.args) {
			return i, "the instruction has one operand more than it takes"
		}
		if msg := f.args[i](st, o); msg != "" {
			return i, msg
		}
	}
	if len(ops) < f.need || st.halved {
		return len(ops), "an operand is missing"
	}
	return 0, ""
}

// put writes the finished instruction.
func (b *Buf) put(st *state) {
	switch {
	case st.fix:
		b.fix(st.op, st.kind, st.sym.Num, st.sym.Disp)
	case st.to != 0:
		b.toLabel(st.op, st.to)
	default:
		b.word(st.op)
	}
}

// kindName says what an operand is, for a diagnostic.
func kindName(o Operand) string {
	switch o := o.(type) {
	case GP:
		if o.Reg == SP {
			return "stack pointer"
		}
		return fmt.Sprintf("register of %d bits", o.Width*8)
	case FReg:
		return fmt.Sprintf("register %s", o)
	case VecReg, VecList:
		return "vector register"
	case Elem:
		return "element of a vector register"
	case Imm, Float:
		return "number " + strings.TrimPrefix(o.String(), "#")
	case Mod:
		return "shift or extension"
	case Cond:
		return "condition"
	case Barrier:
		return "barrier"
	case Mem:
		return "memory"
	}
	return "name"
}

// size returns the bits of the integer registers of the instruction.
func (st *state) size() uint32 { return uint32(st.w) * 8 }

// width takes the width of a register as that of the instruction, or compares it.
func (st *state) width(w Width) string {
	if st.w == 0 {
		st.w = w
		if w == W64 {
			st.op |= 1 << 31
		}
	}
	if st.w != w {
		return "the registers have different sizes"
	}
	return ""
}

// reg takes an integer register at the place given: with the width w, or that of
// the instruction when w is 0. With sp it takes the stack pointer and not the
// zero register, and without it the other way round.
func reg(at uint, w Width, sp bool) arg {
	return func(st *state, o Operand) string {
		g, ok := o.(GP)
		switch {
		case !ok:
			return "a register is expected"
		case g.Reg > SP || g.Width != W32 && g.Width != W64:
			return "there is no such register"
		case g.Reg == SP && !sp:
			return "the stack pointer cannot stand here"
		case g.Reg == XZR && sp:
			return "the zero register cannot stand here"
		case w != 0 && g.Width != w:
			return fmt.Sprintf("a register of %d bits is expected", w*8)
		}
		st.sp = st.sp || g.Reg == SP
		st.last, st.lw = g.Reg, g.Width
		st.op |= g.Reg.num() << at
		if w != 0 {
			return ""
		}
		return st.width(g.Width)
	}
}

// twice is a register that stands in two places.
func twice(st *state, o Operand) string {
	msg := reg(5, 0, false)(st, o)
	st.op |= st.last.num() << 16
	return msg
}

// extended is the register that is extended and shifted, before its mod. Without
// one it has the width of the instruction, and one of the registers before it is
// sp: otherwise the form with a shift is meant.
func extended(st *state, o Operand) string {
	g, ok := o.(GP)
	switch {
	case !ok:
		return "a register is expected"
	case g.Reg > XZR || g.Width != W32 && g.Width != W64:
		return "there is no such register"
	case g.Width > st.w:
		return "the registers have different sizes"
	}
	st.last, st.lw = g.Reg, g.Width
	st.halved = g.Width != st.w
	st.op |= g.Reg.num() << 16
	// What it is without a mod: all bits.
	st.op |= (UXTW.extension() + uint32(st.w/W64)) << 13
	return ""
}

// extendMod is the mod of an extended register.
func extendMod(st *state, o Operand) string {
	m, ok := o.(Mod)
	kind := m.Kind
	switch {
	case !ok:
		return "a shift or an extension is expected"
	case kind == LSL && !st.sp || kind != LSL && kind < UXTB || kind > SXTX:
		return "an extension is expected"
	case kind == LSL && st.w == W64:
		kind = UXTX
	case kind == LSL:
		kind = UXTW
	}
	st.halved = false
	if m.By > 4 {
		return "an extended register is shifted by 0 to 4 bits"
	}
	if wide := kind == UXTX || kind == SXTX; wide != (st.lw == W64) && (wide || st.w == W64) {
		return "the extension and the register have different sizes"
	}
	st.op = st.op&^(7<<13) | kind.extension()<<13 | uint32(m.By)<<10
	return ""
}

// freg takes a register for floats: with the width w, or that of the instruction
// when w is 0, which is 32 or 64 bits.
func freg(at uint, w Width) arg {
	return func(st *state, o Operand) string {
		f, ok := o.(FReg)
		switch {
		case !ok:
			return "a register for floats is expected"
		case f.Reg > 31:
			return "there is no such register"
		case w != 0 && f.Width != w || w == 0 && f.Width != W32 && f.Width != W64:
			return "the register has another size than the instruction takes"
		case w == 0 && st.f != 0 && st.f != f.Width:
			return "the registers have different sizes"
		}
		st.op |= uint32(f.Reg) << at
		if w == 0 && st.f == 0 && f.Width == W64 {
			st.op |= 1 << 22
		}
		if w == 0 {
			st.f = f.Width
		}
		return ""
	}
}

// integer returns the value of a number.
func integer(o Operand) (int64, string) {
	i, ok := o.(Imm)
	if !ok {
		return 0, "a number is expected"
	}
	return int64(i), ""
}

// number takes a number between low and high.
func number(low, high int64, at uint) arg {
	return func(st *state, o Operand) string {
		v, msg := integer(o)
		if msg == "" && (v < low || v > high) {
			msg = fmt.Sprintf("the number is from %d to %d", low, high)
		}
		if msg == "" {
			st.op |= uint32(v) << at
		}
		return msg
	}
}

// number2 takes a number of bits: from 0 to one less than the instruction has.
func number2(put func(st *state, n uint32) uint32) arg {
	return func(st *state, o Operand) string {
		v, msg := integer(o)
		if msg == "" && (v < 0 || v >= int64(st.size())) {
			msg = fmt.Sprintf("the number is from 0 to %d", st.size()-1)
		}
		if msg == "" {
			st.op |= put(st, uint32(v))
		}
		return msg
	}
}

// addImm takes the number of an add: 12 bits, or 12 bits with 12 zeros behind
// them. A negative one makes a subtraction of the addition, and the other way
// round.
func addImm(st *state, o Operand) string {
	v, msg := integer(o)
	if msg != "" {
		return msg
	}
	if v < 0 && v > -1<<24 {
		v = -v
		st.op ^= 1 << 30
	}
	bits, ok := AddNumber(v)
	if !ok {
		return "the number has 12 bits, or 12 bits with 12 zeros behind them"
	}
	st.op |= bits
	return ""
}

// AddNumber returns the bits of the number of an add or a sub, and false when it
// has none.
func AddNumber(v int64) (uint32, bool) {
	switch {
	case v >= 0 && v < 1<<12:
		return uint32(v) << 10, true
	case v >= 0 && v < 1<<24 && v&0xfff == 0:
		return 1<<22 | uint32(v>>12)<<10, true
	}
	return 0, false
}

// lsl12 is the shift behind such a number.
func lsl12(st *state, o Operand) string {
	m, ok := o.(Mod)
	if !ok || m.Kind != LSL || m.By != 0 && m.By != 12 {
		return "the number is shifted by lsl #0 or lsl #12"
	}
	if st.op&(1<<22) != 0 {
		return "the number has more than 12 bits"
	}
	st.op |= uint32(m.By) / 12 << 22
	return ""
}

// shifted is the shift of the register before it, of the kinds up to last.
func shifted(last ModKind) arg {
	return func(st *state, o Operand) string {
		m, ok := o.(Mod)
		if !ok || m.Kind > last {
			return "a shift is expected: lsl, lsr or asr, and in logic ror"
		}
		if uint32(m.By) >= st.size() {
			return fmt.Sprintf("a shift is by 0 to %d bits", st.size()-1)
		}
		st.op |= uint32(m.Kind)<<22 | uint32(m.By)<<10
		return ""
	}
}

// halfword says which 16 bits of the register the number of a movz goes to.
func halfword(st *state, o Operand) string {
	m, ok := o.(Mod)
	if !ok || m.Kind != LSL || m.By%16 != 0 || uint32(m.By) >= st.size() {
		return "the number is shifted by lsl #0 or #16, and in 64 bits by #32 or #48"
	}
	st.op |= uint32(m.By/16) << 21
	return ""
}

// inWidth returns the number as the bits of a register of the instruction, and
// false when it is none of its numbers, with or without a sign.
func (st *state) inWidth(v int64) (uint64, bool) {
	if st.w == W64 {
		return uint64(v), true
	}
	return uint64(uint32(v)), v >= math.MinInt32 && v <= math.MaxUint32
}

// maskImm takes the number of an operation on bits.
func maskImm(st *state, o Operand) string {
	v, msg := integer(o)
	if msg != "" {
		return msg
	}
	x, ok := st.inWidth(v)
	field := uint32(0)
	if ok {
		field, ok = MaskNumber(x, st.w)
	}
	if !ok {
		return "the bits of the number are no run of ones that repeats, which is all that the instruction can write"
	}
	st.op |= field
	return ""
}

// MaskNumber returns the bits of the number v of an operation on bits, and false
// when it has none. Such a number is made of equal pieces of 2, 4, 8, 16, 32 or
// 64 bits, and the ones of a piece stand side by side, when its two ends are
// taken to meet.
func MaskNumber(v uint64, w Width) (uint32, bool) {
	if w == W32 {
		v = v&math.MaxUint32 | v<<32
	}
	if v == 0 || v == math.MaxUint64 {
		return 0, false
	}
	size := 64
	for size > 2 {
		half := size / 2
		if mask := uint64(1)<<half - 1; v&mask != v>>half&mask {
			break
		}
		size = half
	}
	piece := v << (64 - size) >> (64 - size)
	ones := bits.OnesCount64(piece)
	start := bits.TrailingZeros64(piece)
	if piece&1 != 0 && piece>>(size-1) != 0 {
		// The run goes around the end: it starts behind the highest zero.
		start = bits.Len64(^piece << (64 - size) >> (64 - size))
	}
	run := uint64(1)<<ones - 1
	if rotated := (run<<start | run>>(size-start)) << (64 - size) >> (64 - size); rotated != piece {
		return 0, false
	}
	rotate := uint32(size-start) % uint32(size)
	field := rotate<<16 | (uint32(-2*size)&0x3f|uint32(ones-1))<<10
	if size == 64 {
		field |= 1 << 22
	}
	return field, true
}

// wideImm takes the number of a mov: any that one instruction makes.
func wideImm(st *state, o Operand) string {
	v, msg := integer(o)
	if msg != "" {
		return msg
	}
	x, ok := st.inWidth(v)
	if !ok {
		return "the number does not fit in the register"
	}
	op, ok := oneMove(x, st.w)
	if ok && st.sp && op&0x1f800000 != 0x12000000 {
		ok = false // to sp goes the number of an orr alone
		if field, is := MaskNumber(x, st.w); is {
			op, ok = 0x320003e0|field, true
		}
	}
	if !ok {
		return "no single instruction makes the number: write movz and movk, or load it"
	}
	st.op |= op
	return ""
}

// oneMove returns the instruction, without its register and the bit for its
// width, that makes the number x in one step: a movz, a movn, or an orr with the
// zero register.
func oneMove(x uint64, w Width) (uint32, bool) {
	all := uint64(math.MaxUint64)
	if w == W32 {
		all = math.MaxUint32
	}
	for i := range uint32(w) / 2 {
		if x&^(0xffff<<(16*i)) == 0 {
			return 0x52800000 | i<<21 | uint32(x>>(16*i))<<5, true
		}
	}
	for i := range uint32(w) / 2 {
		if y := ^x & all; y&^(0xffff<<(16*i)) == 0 {
			return 0x12800000 | i<<21 | uint32(y>>(16*i))<<5, true
		}
	}
	if field, ok := MaskNumber(x, w); ok {
		return 0x320003e0 | field, true
	}
	return 0, false
}

// lslBy is a shift to the left as a move of a field of bits.
func lslBy(st *state, o Operand) string {
	return number2(func(st *state, n uint32) uint32 {
		return (st.size()-n)%st.size()<<16 | (st.size()-1-n)<<10
	})(st, o)
}

// rorBy is a rotation: the bits of a register beside itself.
func rorBy(st *state, o Operand) string {
	return number2(func(st *state, n uint32) uint32 { return st.last.num()<<16 | n<<10 })(st, o)
}

// fieldWidth is the number of bits of a field that starts at the number before
// it: extracted from there, or put there.
func fieldWidth(extract bool) arg {
	return func(st *state, o Operand) string {
		v, msg := integer(o)
		if msg != "" {
			return msg
		}
		rotate := st.op >> 16 & 63
		low := rotate
		if !extract {
			low = (st.size() - rotate) % st.size()
		}
		if v < 1 || v > int64(st.size()-low) {
			return "the field has at least one bit, and ends in the register"
		}
		last := uint32(v) - 1
		if extract {
			last += low
		}
		st.op |= last << 10
		return ""
	}
}

// bitNumber is the number of the bit that a tbz looks at. It is in two places.
func bitNumber(st *state, o Operand) string {
	v, msg := integer(o)
	if msg != "" {
		return msg
	}
	if v < 0 || v >= int64(st.size()) {
		return fmt.Sprintf("the number is from 0 to %d", st.size()-1)
	}
	st.op = st.op&^(1<<31) | uint32(v)>>5<<31 | uint32(v)&31<<19
	return ""
}

// condition takes a condition, or its opposite, which al has not.
func condition(at uint, not bool) arg {
	return func(st *state, o Operand) string {
		c, ok := o.(Cond)
		if !ok || c > AL {
			return "a condition is expected"
		}
		if not {
			if c == AL {
				return "the condition al has no opposite"
			}
			c = c.Not()
		}
		st.op |= uint32(c) << at
		return ""
	}
}

func barrier(st *state, o Operand) string {
	x, ok := o.(Barrier)
	if !ok || x > 15 {
		return "a barrier is expected: ish, ishld, ishst or sy"
	}
	st.op |= uint32(x) << 8
	return ""
}

// floatImm is the float of an fmov.
func floatImm(st *state, o Operand) string {
	f, ok := o.(Float)
	if !ok {
		return "a float is expected"
	}
	x, ok := FloatNumber(float64(f))
	if !ok {
		return "the instruction has the floats of 16 to 31 sixteenths times a power of two from 1/8 to 16, and no others"
	}
	st.op |= x << 13
	return ""
}

// FloatNumber returns the eight bits of a float in an fmov, and false when it has
// none: the sign, three bits of an exponent from -3 to 4, and the four highest
// bits of the fraction.
func FloatNumber(f float64) (uint32, bool) {
	b := math.Float64bits(f)
	exp := int(b>>52&0x7ff) - 1023
	if b&(1<<48-1) != 0 || exp < -3 || exp > 4 {
		return 0, false
	}
	return uint32(b>>63)<<7 | (uint32(exp+3)&7^4)<<4 | uint32(b>>48)&15, true
}

// floatZero is the zero of an fcmp.
func floatZero(_ *state, o Operand) string {
	if f, ok := o.(Float); !ok || f != 0 || math.Signbit(float64(f)) {
		return "a register or #0.0 is expected"
	}
	return ""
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

// toSymbol is the target of a call or a jump that the linker fills in.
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

// page is the address whose page adrp gives, and lowBits the rest of it.
func page(st *state, o Operand) string { return toSymbol(Page21)(st, o) }

func lowBits(st *state, o Operand) string {
	s, ok := o.(Lo12)
	if !ok {
		return "a number or :lo12: with a name is expected"
	}
	st.fix, st.kind, st.sym = true, Add12, Sym(s)
	return ""
}

// address takes the memory operand and its base.
func address(st *state, o Operand) (Mem, string) {
	m, ok := o.(Mem)
	switch {
	case !ok:
		return m, "memory is expected"
	case m.Base == XZR || m.Base > SP:
		return m, "the base of an address is a register of 64 bits or sp"
	}
	st.op |= m.Base.num() << 5
	return m, ""
}

// memory is the address of a load or a store of 1<<scale bytes. The bits of the
// instruction are those of the form with a distance of 9 bits.
func memory(scale uint32) arg {
	return func(st *state, o Operand) string {
		m, msg := address(st, o)
		if msg != "" {
			return msg
		}
		switch {
		case m.Index != NoReg:
			if m.Mode != Offset || m.Disp != 0 || m.Sym >= 0 {
				return "an address has a distance or an index, not both"
			}
			return index(st, m, scale)
		case m.Sym >= 0:
			if m.Mode != Offset {
				return "an address with a name leaves its base as it is"
			}
			st.op |= 1 << 24
			st.fix, st.kind, st.sym = true, Mem8+FixKind(scale), Sym{m.Sym, m.Disp}
			return ""
		case m.Mode == Offset && m.Disp >= 0 && m.Disp&(1<<scale-1) == 0 && m.Disp>>scale < 1<<12:
			st.op |= 1<<24 | uint32(m.Disp>>scale)<<10
			return ""
		case !signedFits(m.Disp, 9) && m.Mode != Offset:
			return "the distance is from -256 to 255"
		case !signedFits(m.Disp, 9):
			return fmt.Sprintf("the distance is from -256 to 255, or a multiple of %d up to %d", 1<<scale, 4095<<scale)
		}
		st.op |= uint32(m.Disp) & 0x1ff << 12
		switch m.Mode {
		case Pre:
			st.op |= 3 << 10
		case Post:
			st.op |= 1 << 10
		}
		if m.Mode != Offset && st.moves(m.Base) {
			return changedBase
		}
		return ""
	}
}

// moves reports whether the instruction loads or stores the register that is the
// base of its address, as the first one that it names. The registers for floats
// are others, and so are sp and the zero register, which have one number.
func (st *state) moves(base Reg) bool {
	return base != SP && st.op&(1<<26) == 0 && st.op&31 == base.num()
}

// changedBase is what is wrong with an instruction that loads or stores the
// register that it changes: what it does then the processor does not say.
const changedBase = "the base of the address changes, so it cannot be a register that is loaded or stored"

// index is the address with a register as its index.
func index(st *state, m Mem, scale uint32) string {
	ext := UXTX
	switch m.Ext {
	case LSL:
	case UXTW, SXTW, SXTX:
		ext = m.Ext
	default:
		return "an index is extended with uxtw, sxtw or sxtx, or shifted with lsl"
	}
	if m.Index > XZR {
		return "the index is a register of 64 bits, or of 32 with uxtw or sxtw"
	}
	if m.Shift != 0 && uint32(m.Shift) != scale {
		return fmt.Sprintf("the index is shifted by 0 or %d bits", scale)
	}
	st.op |= 1<<21 | m.Index.num()<<16 | ext.extension()<<13 | 2<<10
	if m.Shift != 0 {
		st.op |= 1 << 12
	}
	return ""
}

// unscaled is an address with a distance of 9 bits, whatever the size.
func unscaled(st *state, o Operand) string {
	m, msg := address(st, o)
	if msg == "" && (m.Index != NoReg || m.Sym >= 0 || m.Mode != Offset || !signedFits(m.Disp, 9)) {
		msg = "the address is a register and a distance from -256 to 255"
	}
	st.op |= uint32(m.Disp) & 0x1ff << 12
	return msg
}

// pair is the address of a load or a store of two registers of 1<<scale bytes.
func pair(scale uint32) arg {
	return func(st *state, o Operand) string {
		m, msg := address(st, o)
		if msg == "" && (m.Index != NoReg || m.Sym >= 0 || m.Disp&(1<<scale-1) != 0 || !signedFits(m.Disp>>scale, 7)) {
			msg = fmt.Sprintf("the address is a register and a multiple of %d from %d to %d", 1<<scale, -64<<scale, 63<<scale)
		}
		st.op |= uint32(m.Disp>>scale) & 0x7f << 15
		switch m.Mode {
		case Offset:
			st.op |= 2 << 23
		case Pre:
			st.op |= 3 << 23
		case Post:
			st.op |= 1 << 23
		}
		second := st.op >> 10 & 31
		switch {
		case msg != "":
		case st.op&(1<<22) != 0 && second == st.op&31:
			msg = "the two registers that are loaded are the same"
		case m.Mode != Offset && (st.moves(m.Base) || m.Base != SP && st.op&(1<<26) == 0 && second == m.Base.num()):
			msg = changedBase
		}
		return msg
	}
}

// baseOnly is an address that is a register alone.
func baseOnly(st *state, o Operand) string {
	m, msg := address(st, o)
	if msg == "" && (m.Index != NoReg || m.Sym >= 0 || m.Mode != Offset || m.Disp != 0) {
		msg = "the address is a register alone"
	}
	if status := st.op >> 16 & 31; msg == "" && st.op&(3<<22) == 0 && (status == st.op&31 || status == m.Base.num() && m.Base != SP) {
		msg = "the register that says whether it was stored cannot be another one of the instruction"
	}
	return msg
}

const (
	// TagUnknownInstruction is the tag of the error of Encode for a mnemonic
	// that it does not know.
	TagUnknownInstruction = "UnknownInstruction"
	// TagBadOperand is the tag of the error of Encode for operands that the
	// instruction does not take.
	TagBadOperand = "BadOperand"
)
