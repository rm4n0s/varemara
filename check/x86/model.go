package x86

// Flag is one of the flags that a condition asks for.
type Flag uint8

// The flags.
const (
	CF Flag = iota // a carry, or below
	PF             // an even number of ones in the lowest byte
	ZF             // zero, or equal
	SF             // the sign
	OF             // an overflow of numbers with a sign
	numFlags
)

// State is what the registers and the flags hold. Of a register for floats it
// has the lower 64 bits: no shape reads the upper ones.
type State struct {
	T     *Terms
	Regs  [16]*Term
	Float [16]*Term
	Flags [numFlags]*Term
}

// AtomicOp is an operation on memory that no other thread sees half done.
type AtomicOp uint8

// The atomic operations.
const (
	AtomicSwap AtomicOp = iota // stores the value
	AtomicAdd                  // stores the sum
	AtomicCAS                  // stores the value when the one there is the expected one
)

// World is the memory, and what else an instruction can touch besides the
// registers. An address is a term. Whoever runs the instructions decides what
// each of these means, and keeps what is wrong with it.
type World interface {
	// Load gives the bytes at the address, with zeros above them.
	Load(addr *Term, size int) *Term
	// Store writes the lowest bytes of the value.
	Store(addr, value *Term, size int)
	// Atomic does an atomic operation, and gives the bytes that were there, with
	// zeros above them.
	Atomic(op AtomicOp, addr, value, expected *Term, size int) *Term
	// Copy copies count bytes, one after the other, upwards.
	Copy(to, from, count *Term)
	// Fill stores the lowest byte of the value count times.
	Fill(to, value, count *Term)
	// Divide hears of a division, which the processor refuses when the divisor
	// is 0, or when the result has no place: with a sign the smallest number by
	// -1. op is Quotient or SignedQuotient.
	Divide(op TermOp, x, by *Term)
	// Wrong hears of something that an instruction of the shapes never does.
	Wrong(why string)
}

// Condition is the condition of a jump, a set or a cmov as a truth value.
func (s *State) Condition(c Cond) *Term {
	t := s.T
	var v *Term
	switch c &^ 1 {
	case B:
		v = s.Flags[CF]
	case E:
		v = s.Flags[ZF]
	case BE:
		v = t.Or(s.Flags[CF], s.Flags[ZF])
	case S:
		v = s.Flags[SF]
	case P:
		v = s.Flags[PF]
	case L:
		v = t.Xor(s.Flags[SF], s.Flags[OF])
	default:
		v = t.Or(s.Flags[ZF], t.Xor(s.Flags[SF], s.Flags[OF]))
	}
	if c&1 != 0 {
		return t.Xor(v, t.Num(1))
	}
	return v
}

// Address is the address of an operand in memory.
func (s *State) Address(a Arg) *Term {
	if a.Rel {
		return s.T.Num(uint64(a.Imm))
	}
	return s.T.Add(s.Regs[a.Reg], s.T.Num(uint64(a.Imm)))
}

// get reads an operand: all 64 bits of a register, of which the instruction
// takes the lowest ones, a number, or the bytes at an address.
func (s *State) get(a Arg, w World) *Term {
	switch a.Kind {
	case Register:
		return s.Regs[a.Reg]
	case XMM:
		return s.Float[a.Reg]
	case Immediate:
		return s.T.Num(uint64(a.Imm))
	default:
		return w.Load(s.Address(a), a.Size)
	}
}

// set writes a register or memory: 4 bytes in a register make the upper ones
// zero, 1 and 2 leave them, and those of a register for floats leave them too.
func (s *State) set(a Arg, value *Term, w World) {
	switch {
	case a.Kind == Memory:
		w.Store(s.Address(a), value, a.Size)
	case a.Kind == XMM && a.Size == 8:
		s.Float[a.Reg] = value
	case a.Kind == XMM:
		s.Float[a.Reg] = s.T.Join(a.Size, s.Float[a.Reg], value)
	case a.Size == 8:
		s.Regs[a.Reg] = value
	case a.Size == 4:
		s.Regs[a.Reg] = s.T.Zero(4, value)
	default:
		s.Regs[a.Reg] = s.T.Join(a.Size, s.Regs[a.Reg], value)
	}
}

func (s *State) undefinedFlags() {
	for i := range s.Flags {
		s.Flags[i] = s.T.Undefined()
	}
}

// resultFlags sets the three flags that follow from a result.
func (s *State) resultFlags(result *Term) {
	zero := s.T.Num(0)
	s.Flags[ZF] = s.T.Compare(Same, result, zero)
	s.Flags[SF] = s.T.Compare(Less, result, zero)
	s.Flags[PF] = s.T.Flag(EvenBits, result, nil)
}

// subFlags sets the flags of x - y.
func (s *State) subFlags(x, y *Term) {
	t := s.T
	s.Flags[CF] = t.Compare(Below, x, y)
	s.Flags[ZF] = t.Compare(Same, x, y)
	s.Flags[SF] = t.Flag(SubSign, x, y)
	s.Flags[OF] = t.Flag(SubOver, x, y)
	s.Flags[PF] = t.Flag(EvenBits, t.Sub(x, y), nil)
}

// logicFlags sets the flags of an operation on bits.
func (s *State) logicFlags(result *Term) {
	s.resultFlags(result)
	s.Flags[CF], s.Flags[OF] = s.T.Num(0), s.T.Num(0)
}

// Step does what the instruction does, and says whether it was one that goes on
// to the next instruction. A jump, a call, a return and ud2 change nothing here.
func (s *State) Step(i *Inst, w World) bool {
	t := s.T
	arg := func(n int) *Term { return s.get(i.Args[n], w) }
	switch i.Op {
	case Jcc, Jmp, Call, Ret, Ud2:
		return false
	case Mov, Movsd:
		s.set(i.Args[0], arg(1), w)
	case Movzx:
		s.set(i.Args[0], t.Zero(i.Args[1].Size, arg(1)), w)
	case Movsx, Movsxd:
		s.set(i.Args[0], t.Sign(i.Args[1].Size, arg(1)), w)
	case Lea:
		s.set(i.Args[0], s.Address(i.Args[1]), w)
	case Push:
		value := arg(0)
		s.Regs[RSP] = t.Sub(s.Regs[RSP], t.Num(8))
		w.Store(s.Regs[RSP], value, 8)
	case Pop:
		value := w.Load(s.Regs[RSP], 8)
		s.Regs[RSP] = t.Add(s.Regs[RSP], t.Num(8))
		s.set(i.Args[0], value, w)
	case Leave:
		s.Regs[RSP] = t.Add(s.Regs[RBP], t.Num(8))
		s.Regs[RBP] = w.Load(s.Regs[RBP], 8)
	case Add:
		x, y := arg(0), arg(1)
		sum := t.Add(x, y)
		s.resultFlags(sum)
		s.Flags[CF] = t.Compare(Below, sum, x)
		s.Flags[OF] = t.Flag(AddOver, x, y)
		s.set(i.Args[0], sum, w)
	case Sub:
		x, y := arg(0), arg(1)
		s.subFlags(x, y)
		s.set(i.Args[0], t.Sub(x, y), w)
	case Sbb:
		// The flags of this one are not in the model: nothing asks for them.
		x, y := arg(0), arg(1)
		less := t.Sub(t.Sub(x, y), s.Flags[CF])
		s.undefinedFlags()
		s.set(i.Args[0], less, w)
	case Cmp:
		s.subFlags(arg(0), arg(1))
	case And, Or, Xor, Test:
		x, y := arg(0), arg(1)
		var v *Term
		switch i.Op {
		case Or:
			v = t.Or(x, y)
		case Xor:
			v = t.Xor(x, y)
		default:
			v = t.And(x, y)
		}
		s.logicFlags(v)
		if i.Op != Test {
			s.set(i.Args[0], v, w)
		}
	case Neg:
		s.set(i.Args[0], t.Neg(arg(0)), w)
		s.undefinedFlags()
	case Not:
		s.set(i.Args[0], t.Not(arg(0)), w)
	case Mul:
		x, y := s.Regs[RAX], arg(0)
		s.Regs[RAX], s.Regs[RDX] = t.Mul(x, y), t.MulHigh(x, y)
		s.undefinedFlags()
	case Imul:
		s.set(i.Args[0], t.Mul(arg(0), arg(1)), w)
		s.undefinedFlags()
	case Cqo:
		s.Regs[RDX] = t.Shift(ShiftSign, s.Regs[RAX], t.Num(63))
	case Div, Idiv:
		s.divide(i, arg(0), w)
	case Shl, Shr, Sar:
		op := map[Op]TermOp{Shl: ShiftLeft, Shr: ShiftRight, Sar: ShiftSign}[i.Op]
		s.set(i.Args[0], t.Shift(op, arg(0), arg(1)), w)
		s.undefinedFlags()
	case Bsf, Bsr:
		x := arg(1)
		op := LowestBit
		if i.Op == Bsr {
			op = HighestBit
		}
		zero := t.Compare(Same, x, t.Num(0))
		s.set(i.Args[0], t.Choose(zero, t.Undefined(), t.Bit(op, x)), w)
		s.undefinedFlags()
		s.Flags[ZF] = zero
	case Cmov:
		s.set(i.Args[0], t.Choose(s.Condition(i.Cond), arg(1), arg(0)), w)
	case Set:
		s.set(i.Args[0], s.Condition(i.Cond), w)
	case RepMovsb, RepStosb:
		count := s.Regs[RCX]
		if i.Op == RepMovsb {
			w.Copy(s.Regs[RDI], s.Regs[RSI], count)
			s.Regs[RSI] = t.Add(s.Regs[RSI], count)
		} else {
			w.Fill(s.Regs[RDI], s.Regs[RAX], count)
		}
		s.Regs[RDI] = t.Add(s.Regs[RDI], count)
		s.Regs[RCX] = t.Num(0)
	case Xchg:
		a := i.Args[0]
		s.set(i.Args[1], w.Atomic(AtomicSwap, s.Address(a), arg(1), nil, a.Size), w)
	case LockXadd:
		a := i.Args[0]
		s.set(i.Args[1], w.Atomic(AtomicAdd, s.Address(a), arg(1), nil, a.Size), w)
		s.undefinedFlags()
	case LockCmpxchg:
		a := i.Args[0]
		expected := t.Zero(a.Size, s.Regs[RAX])
		old := w.Atomic(AtomicCAS, s.Address(a), arg(1), expected, a.Size)
		s.undefinedFlags()
		s.Flags[ZF] = t.Compare(Same, old, expected)
		// The register has the bytes that were there in both cases. What lies
		// above 4 of them depends on whether they were the expected ones.
		if a.Size == 4 {
			s.Regs[RAX] = t.Join(4, t.Undefined(), old)
		} else {
			s.set(Arg{Kind: Register, Reg: RAX, Size: a.Size}, old, w)
		}
	default:
		s.stepFloat(i, w)
	}
	return true
}

// divide is div or idiv. The shapes divide a number of 64 bits: the upper half
// of the one of 128 bits is 0, or the sign.
func (s *State) divide(i *Inst, by *Term, w World) {
	t := s.T
	x, high := s.Regs[RAX], s.Regs[RDX]
	quotient, remainder := Quotient, Remainder
	if i.Op == Idiv {
		quotient, remainder = SignedQuotient, SignedRemainder
		if high != t.Shift(ShiftSign, x, t.Num(63)) {
			w.Wrong("the upper half of what idiv divides is not the sign of the lower one")
		}
	} else if high != t.Num(0) {
		w.Wrong("the upper half of what div divides is not zero")
	}
	w.Divide(quotient, x, by)
	s.Regs[RAX], s.Regs[RDX] = t.Divide(quotient, x, by), t.Divide(remainder, x, by)
	s.undefinedFlags()
}

func (s *State) stepFloat(i *Inst, w World) {
	t := s.T
	to := i.Args[0]
	switch i.Op {
	case Movq:
		s.set(to, s.get(i.Args[1], w), w)
	case Movd:
		s.set(to, s.get(i.Args[1], w), w)
	case Ucomisd, Ucomiss:
		x, y := s.get(to, w), s.get(i.Args[1], w)
		s.Flags[CF] = t.CompareF(to.Size, FloatLess|FloatUnordered, x, y)
		s.Flags[ZF] = t.CompareF(to.Size, FloatSame|FloatUnordered, x, y)
		s.Flags[PF] = t.CompareF(to.Size, FloatUnordered, x, y)
		s.Flags[SF], s.Flags[OF] = t.Num(0), t.Num(0)
	case Sqrtsd:
		s.set(to, t.Float(RootF, 8, s.get(i.Args[1], w), nil), w)
	case Cvtss2sd:
		s.set(to, t.Float(WidenF, 8, s.get(i.Args[1], w), nil), w)
	case Cvtsd2ss:
		s.set(to, t.Float(NarrowF, 4, s.get(i.Args[1], w), nil), w)
	case Cvtsi2sd, Cvtsi2ss:
		s.set(to, t.Float(FromInt, to.Size, s.get(i.Args[1], w), nil), w)
	case Cvttsd2si:
		s.set(to, t.Float(ToInt, 8, s.get(i.Args[1], w), nil), w)
	default:
		ops := map[Op]TermOp{Addsd: AddF, Addss: AddF, Subsd: SubF, Subss: SubF, Mulsd: MulF, Mulss: MulF, Divsd: DivF, Divss: DivF}
		op, ok := ops[i.Op]
		if !ok {
			w.Wrong("the model has no " + i.Op.String())
			return
		}
		s.set(to, t.Float(op, to.Size, s.get(to, w), s.get(i.Args[1], w)), w)
	}
}
