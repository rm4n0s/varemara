package arm64

// onStack reserves one scalar argument. Apple packs fixed arguments at
// their natural alignment. Each argument after ... still has an eight-byte
// slot, as do all stacked arguments under the generic AAPCS64.
func (w *argWalk) onStack(size int32) argLoc {
	off := (w.stack + size - 1) & -size
	w.stack = off + size
	return argLoc{reg: NoReg, stack: off}
}
