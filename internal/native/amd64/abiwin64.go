package amd64

// win64 is the calling convention of Windows on x86-64, as Microsoft describes it. The
// first four arguments are in registers, and each has a place of 8 bytes on the stack
// that the caller leaves free; a fifth one stands behind these 32 bytes. A function
// keeps rsi, rdi and xmm6 to xmm15 besides what it keeps on Linux. Of a ymm register it
// keeps the lower half alone.
var win64 = abi{
	ints: []Reg{RCX, RDX, R8, R9}, floats: 4, together: true, home: 32,
	keepsMoves: true, keptX: 0xffc0, spare: X5, guarded: true,
}

// ForWindows makes the generator write functions with the calling convention of
// Windows. The code of the checked mode has that of Linux alone.
func (g *Gen) ForWindows() { g.abi = &win64 }

// again reports whether the function has to be written once more, now that its code is
// known: a frame for vectors of 256 bits, xmm registers that the caller wants back and
// that are not kept yet, and a frame of a page or more, whose pages are touched. Each of
// them makes the frame only larger, so what was found out before stays true.
func (g *Gen) again() bool {
	if g.needWide {
		g.wide, g.needWide = true, false
		return true
	}
	missing := g.Buf.written & g.abi.keptX &^ g.keepX
	down := g.abi.guarded && !g.down && g.size >= page
	g.keepX |= missing
	g.down = g.down || down
	return missing != 0 || down
}

// keepXs stores the xmm registers that the function keeps, behind its prologue.
func (g *Gen) keepXs() {
	for x := X0; x <= X15; x++ {
		if g.keepX>>x&1 != 0 {
			g.keptAt[x] = g.alloc(16, 16)
			g.Buf.MovupsMX(MemB(RBP, g.keptAt[x]), x)
		}
	}
}

// returnXs gives them back.
func (g *Gen) returnXs() {
	for x := X0; x <= X15; x++ {
		if g.keepX>>x&1 != 0 {
			g.Buf.MovupsXM(x, MemB(RBP, g.keptAt[x]))
		}
	}
}

// goDown takes the frame from the stack page after page and reads a word of each, so
// that the system never meets an access behind the next page: it would end the program.
// The size stands in the first instruction, at the position returned; it is a page or
// more. It changes rax and the flags: every other register may hold an argument, or, r11,
// the old rsp.
func (g *Gen) goDown() (sizeAt int) {
	b := &g.Buf
	b.MovRI(RAX, 0x7fffffff)
	sizeAt = b.Len() - 4
	next := b.NewLabel()
	b.Bind(next)
	b.AluRI(SUB, W64, RSP, page)
	b.AluRM(CMP, W64, RAX, MemB(RSP, 0))
	b.AluRI(SUB, W64, RAX, page)
	b.AluRI(CMP, W64, RAX, page)
	b.Jcc(CondAE, next)
	// Less than a page is left: the next call touches the page that it ends in.
	b.AluRR(SUB, W64, RSP, RAX)
	return sizeAt
}
