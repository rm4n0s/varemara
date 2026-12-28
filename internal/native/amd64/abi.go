package amd64

// An abi is a calling convention for numbers and pointers (SPEC §16.4): where the
// arguments of a call are, and what a function gives back as it was. The context is
// the first argument. The address for a large result comes next, then the parameters.
// A struct or an array is passed as the address of it. The result is in rax or xmm0 in
// each of them, and rbx, rbp and r12 to r15, which a function keeps, are never used but
// for rbp.
type abi struct {
	ints   []Reg // the registers for integers and pointers, in the order of the arguments
	floats int   // how many floats have a register, from xmm0 on

	// together says that an argument has the register of its number whatever its
	// class: the second one is in the second register, for integers or for floats.
	together bool
	// home is how many bytes the caller leaves free on the stack in front of the
	// arguments that are there, for the function to put its registers into.
	home int32

	keepsMoves bool   // a function keeps rsi and rdi, which the instructions that repeat use
	keptX      uint16 // the xmm registers that a function keeps, a bit for each
	spare      XReg   // the one that copy and zero move 16 bytes in
	// guarded says that the system makes the stack larger a page at a time, and only
	// when the next page is touched.
	guarded bool
}

// sysV is the convention of the System V ABI, which Linux has.
var sysV = abi{ints: []Reg{RDI, RSI, RDX, RCX, R8, R9}, floats: 8, spare: X15}

// page is the size of a page of the stack.
const page = 4096

// An argLoc is where an argument is when a function starts.
type argLoc struct {
	reg   Reg   // for classInt and classMem, or NoReg
	xreg  XReg  // for classFloat, when reg is NoReg and stack is below 0
	stack int32 // the offset in the area of the arguments on the stack, or -1
}

// An argWalk gives out the places of arguments, in their order.
type argWalk struct {
	abi          *abi
	ints, floats int
	stack        int32 // the bytes at the lower end of the stack that a call needs so far
}

// walk returns an argWalk for the arguments of one call.
func (a *abi) walk() argWalk { return argWalk{abi: a, stack: a.home} }

func (w *argWalk) next(c class) argLoc {
	n := &w.ints
	if c == classFloat && !w.abi.together {
		n = &w.floats
	}
	// Count only arguments placed in registers. A System V variadic call
	// uses w.floats for al even when further floats go on the stack.
	switch {
	case c == classFloat && *n < w.abi.floats:
		*n++
		return argLoc{reg: NoReg, xreg: XReg(*n - 1), stack: -1}
	case c != classFloat && *n < len(w.abi.ints):
		*n++
		return argLoc{reg: w.abi.ints[*n-1], stack: -1}
	}
	w.stack += 8
	return argLoc{reg: NoReg, stack: w.stack - 8}
}
