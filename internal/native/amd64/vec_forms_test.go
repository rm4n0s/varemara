package amd64

import (
	"bytes"
	"slices"
	"strings"
	"testing"
)

// A vecCall is a call of a general method for vectors with some instruction.
type vecCall struct {
	method string
	call   func(b *Buf)
}

// vecCalls has every general method for the instruction, with m as the place in memory.
func vecCalls(op VecOp, l VecLen, m Mem) (plain, vex []vecCall) {
	return []vecCall{
		{"VecXX", func(b *Buf) { b.VecXX(op, X9, X1) }},
		{"VecXM", func(b *Buf) { b.VecXM(op, X9, m) }},
		{"VecXXI", func(b *Buf) { b.VecXXI(op, X9, X1, 5) }},
		{"VecXMI", func(b *Buf) { b.VecXMI(op, X9, m, 5) }},
		{"VecMX", func(b *Buf) { b.VecMX(op, m, X9) }},
		{"VecShiftI", func(b *Buf) { b.VecShiftI(op, X9, 5) }},
	}, []vecCall{
		{"VexXX", func(b *Buf) { b.VexXX(op, l, X9, X1) }},
		{"VexXM", func(b *Buf) { b.VexXM(op, l, X9, m) }},
		{"VexXXI", func(b *Buf) { b.VexXXI(op, l, X9, X1, 5) }},
		{"VexXMI", func(b *Buf) { b.VexXMI(op, l, X9, m, 5) }},
		{"VexXXX", func(b *Buf) { b.VexXXX(op, l, X9, X9, X1) }},
		{"VexXXM", func(b *Buf) { b.VexXXM(op, l, X9, X9, m) }},
		{"VexXXXI", func(b *Buf) { b.VexXXXI(op, l, X9, X9, X1, 5) }},
		{"VexXXMI", func(b *Buf) { b.VexXXMI(op, l, X9, X9, m, 5) }},
		{"VexMX", func(b *Buf) { b.VexMX(op, l, m, X9) }},
		{"VexShiftI", func(b *Buf) { b.VexShiftI(op, l, X9, X9, 5) }},
		{"VexMaskStore", func(b *Buf) { b.VexMaskStore(op, l, m, X1, X9) }},
	}
}

// inAVX makes f work on vectors of the length l in a function that may use AVX.
func inAVX(l VecLen, f func(b *Buf)) func(b *Buf) {
	return func(b *Buf) {
		b.SetAVX(true)
		b.SetVecLen(l)
		f(b)
	}
}

// TestVecMethodsAVX: in a function that may use AVX each general method writes what
// the one with a VEX prefix writes, with the destination as the first source where an
// instruction has two, and panics where that one does. TestVecMethods has compared
// those with Encode.
// covers: VR-1496
func TestVecMethodsAVX(t *testing.T) {
	count := 0
	for _, in := range vecTable {
		for _, l := range []VecLen{L128, L256} {
			for _, m := range []Mem{MemBI(R13, RCX, 4, -8), MemSym(1, -16)} {
				plain, vex := vecCalls(in.op, l, m)
				as := map[string]string{"VecXX": "VexXXX", "VecXM": "VexXXM", "VecXXI": "VexXXXI", "VecXMI": "VexXXMI", "VecMX": "VexMX", "VecShiftI": "VexShiftI"}
				if in.op&vecTwo != 0 {
					as["VecXX"], as["VecXM"], as["VecXXI"], as["VecXMI"] = "VexXX", "VexXM", "VexXXI", "VexXMI"
				}
				for _, c := range plain {
					got, panicked := try(inAVX(l, c.call))
					want, wantPanic := try(vex[slices.IndexFunc(vex, func(v vecCall) bool { return v.method == as[c.method] })].call)
					if c.method == "VecXX" && in.op&(vecTwo|vecMov) == vecTwo|vecMov {
						// A move between registers, which a move of one float is not.
						want = Buf{}
						y9, y1 := Operand(X9), Operand(X1)
						if l == L256 {
							y9, y1 = YReg(9), YReg(1)
						}
						wantPanic = in.op&vec256 == 0 || want.Encode("v"+in.name, y9, y1) != nil
					}
					if panicked != wantPanic {
						t.Errorf("%s of %s with length %d: panic %t, want %t", c.method, in.name, l, panicked, wantPanic)
					} else if !panicked && (!bytes.Equal(got.Code, want.Code) || !slices.Equal(got.Fixups, want.Fixups)) {
						t.Errorf("%s of %s with length %d: got %x %v, want %x %v", c.method, in.name, l, got.Code, got.Fixups, want.Code, want.Fixups)
					} else if !panicked {
						count++
					}
				}
			}
		}
	}
	if count < 1000 {
		t.Errorf("only %d instructions", count)
	}
}

// TestVecSymbol: the distance to a symbol is one from the end of the instruction,
// whatever stands behind the four bytes that are filled in.
func TestVecSymbol(t *testing.T) {
	count := 0
	check := func(method, name string, f func(b *Buf)) {
		b, panicked := try(f)
		if panicked || len(b.Fixups) == 0 {
			return
		}
		count++
		want := Fixup{Offset: b.Fixups[0].Offset, Kind: Rel32, Sym: 1, Addend: -16 - int64(len(b.Code)) + int64(b.Fixups[0].Offset)}
		if len(b.Fixups) != 1 || b.Fixups[0] != want {
			t.Errorf("%s of %s: %x has the places %v, want %v", method, name, b.Code, b.Fixups, want)
		}
	}
	for _, in := range vecTable {
		for _, l := range []VecLen{L128, L256} {
			plain, vex := vecCalls(in.op, l, MemSym(1, -16))
			for _, c := range plain {
				check(c.method, in.name, c.call)
				check(c.method, in.name, inAVX(l, c.call))
			}
			for _, c := range vex {
				check(c.method, in.name, c.call)
			}
		}
	}
	if count < 1000 {
		t.Errorf("only %d instructions", count)
	}
}

// TestVecOwnRefused: no general method writes an instruction that has a method of its
// own, since its operands are of another kind.
func TestVecOwnRefused(t *testing.T) {
	own := map[string]VecOp{
		"movd": opMovd, "pmovmskb": opPmovmskb, "movmskps": opMovmskps, "movmskpd": opMovmskpd, "pextrb": opPextrb, "pextrw": opPextrw,
		"pextrw to a register": opPextrwR, "pextrd": opPextrd, "pextrq": opPextrq, "extractps": opExtractps, "pinsrb": opPinsrb, "pinsrw": opPinsrw,
		"pinsrd": opPinsrd, "pinsrq": opPinsrq, "cvtsi2ss": opCvtsi2ss, "cvtsi2sd": opCvtsi2sd, "cvttss2si": opCvttss2si, "cvttsd2si": opCvttsd2si,
		"cvtss2si": opCvtss2si, "cvtsd2si": opCvtsd2si,
	}
	for _, in := range vecTable {
		if in.op&vecOwn != 0 {
			own[in.name] = in.op
		}
	}
	for name, op := range own {
		if op&vecOwn == 0 {
			t.Errorf("%s has the operands of the others", name)
		}
		// With another number of sources and of operands too.
		for _, op := range []VecOp{op, op | vecTwo, op | vecImm, op | vecTwo | vecImm, op &^ vecImm} {
			for _, l := range []VecLen{L128, L256} {
				plain, vex := vecCalls(op, l, MemB(RAX, 0))
				calls := vex
				for _, c := range plain {
					calls = append(calls, c, vecCall{c.method + " with AVX", inAVX(l, c.call)})
				}
				for _, c := range calls {
					if c.method == "VexMaskStore" || op >= vecDigit && strings.Contains(c.method, "ShiftI") {
						continue // which has its own list of instructions, and that of the shifts by bytes
					}
					if b, panicked := try(c.call); !panicked {
						t.Errorf("%s of %s writes %x", c.method, name, b.Code)
					}
				}
			}
		}
	}
}
