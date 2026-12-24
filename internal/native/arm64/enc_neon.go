package arm64

import (
	"fmt"
	"strconv"
	"strings"
)

// The instructions for vectors (NEON) and for cryptography. A vector register is
// written with how it is divided, v1.4s, and one element of it as v1.s[2].

// Arrangement says how many elements of which size an instruction works on.
type Arrangement uint8

// The arrangements of all 128 bits, by the size of an element, then those of the
// lower 64 bits, and the two of the carry-less product.
const (
	B16 Arrangement = iota
	H8
	S4
	D2
	B8
	H4
	S2
	D1
	Q1
)

// arrangements has the names of the arrangements.
var arrangements = [...]string{"16b", "8h", "4s", "2d", "8b", "4h", "2s", "1d", "1q"}

// String returns the name of the arrangement: 4s.
func (a Arrangement) String() string {
	if int(a) < len(arrangements) {
		return arrangements[a]
	}
	return "Arrangement(" + strconv.Itoa(int(a)) + ")"
}

// VecReg is a vector register with its arrangement: v1.4s is VecReg{V1, S4}.
type VecReg struct {
	Reg VReg
	Arr Arrangement
}

// Elem is one element of a vector register: v1.s[2] is Elem{V1, W32, 2}.
type Elem struct {
	Reg   VReg
	Width Width
	Index uint8
}

// VecList is one or two vector registers that follow each other, all their bytes:
// the table of tbl.
type VecList struct {
	Reg VReg // the first
	N   uint8
}

// String returns the name of the register with its arrangement.
func (v VecReg) String() string { return "v" + strconv.Itoa(int(v.Reg)) + "." + v.Arr.String() }

// String returns the element as v1.s[2].
func (e Elem) String() string {
	return fmt.Sprintf("v%d.%s[%d]", e.Reg, map[Width]string{W8: "b", W16: "h", W32: "s", W64: "d"}[e.Width], e.Index)
}

// String returns the registers in braces.
func (l VecList) String() string {
	var names []string
	for i := range VReg(l.N) {
		names = append(names, VecReg{(l.Reg + i) % 32, B16}.String())
	}
	return "{ " + strings.Join(names, ", ") + " }"
}

// LookupElem returns the element 0 of the vector register whose name stands before
// an index: v1.s.
func LookupElem(name string) (Elem, bool) {
	e, ok := elements[name]
	return e, ok
}

var elements = func() map[string]Elem {
	m := map[string]Elem{}
	for r := range VReg(32) {
		for _, w := range []Width{W8, W16, W32, W64} {
			e := Elem{Reg: r, Width: w}
			m[strings.TrimSuffix(e.String(), "[0]")] = e
		}
	}
	return m
}()

// tableNEON has the forms of the instructions for vectors, as table has the others.
// The first operand with an arrangement says the size of the elements, and those
// behind it have to go with it:
//
//	all, int, fp   16b 8h 4s 2d, the first three of them, or 4s and 2d
//	long           8h 4s 2d, for a result with elements twice as large
//	narrow, high   8b 4h 2s, or 16b 8h 4s, for one with elements half as large
//
// Behind them "same" is the arrangement of the first; "half" and "upper" have its
// elements before they grow, in 64 bits and in 128; and "twice" those before they
// shrink. With a ' the size is not in the bits 22 and 23, but in the number of a
// shift or of an element.
const tableNEON = `
add      4e208400 Vd:all Vn:same Vm:same
sub      6e208400 Vd:all Vn:same Vm:same
mul      4e209c00 Vd:int Vn:same Vm:same
addp     4e20bc00 Vd:all Vn:same Vm:same
cmeq     6e208c00 Vd:all Vn:same Vm:same
cmgt     4e203400 Vd:all Vn:same Vm:same
cmge     4e203c00 Vd:all Vn:same Vm:same
cmhi     6e203400 Vd:all Vn:same Vm:same
cmhs     6e203c00 Vd:all Vn:same Vm:same
smax     4e206400 Vd:int Vn:same Vm:same
smin     4e206c00 Vd:int Vn:same Vm:same
umax     6e206400 Vd:int Vn:same Vm:same
umin     6e206c00 Vd:int Vn:same Vm:same
sqadd    4e200c00 Vd:all Vn:same Vm:same
uqadd    6e200c00 Vd:all Vn:same Vm:same
sqsub    4e202c00 Vd:all Vn:same Vm:same
uqsub    6e202c00 Vd:all Vn:same Vm:same
sshl     4e204400 Vd:all Vn:same Vm:same
ushl     6e204400 Vd:all Vn:same Vm:same
and      4e201c00 Vd:16b Vn:16b Vm:16b
bic      4e601c00 Vd:16b Vn:16b Vm:16b
orr      4ea01c00 Vd:16b Vn:16b Vm:16b
orn      4ee01c00 Vd:16b Vn:16b Vm:16b
eor      6e201c00 Vd:16b Vn:16b Vm:16b
bsl      6e601c00 Vd:16b Vn:16b Vm:16b
bit      6ea01c00 Vd:16b Vn:16b Vm:16b
bif      6ee01c00 Vd:16b Vn:16b Vm:16b
mvn      6e205800 Vd:16b Vn:16b
neg      6e20b800 Vd:all Vn:same
abs      4e20b800 Vd:all Vn:same
cnt      4e205800 Vd:16b Vn:16b
rev64    4e200800 Vd:int Vn:same
rev32    6e200800 Vd:16b Vn:16b
rev32    6e600800 Vd:8h Vn:8h
rev16    4e201800 Vd:16b Vn:16b
addv     4e31b800 Bd:lane Vn:same
umull    2e20c000 Vd:long Vn:half Vm:half
umull2   6e20c000 Vd:long Vn:upper Vm:upper
smull    0e20c000 Vd:long Vn:half Vm:half
smull2   4e20c000 Vd:long Vn:upper Vm:upper
xtn      0e212800 Vd:narrow Vn:twice
xtn2     4e212800 Vd:high Vn:twice
sqxtn    0e214800 Vd:narrow Vn:twice
sqxtn2   4e214800 Vd:high Vn:twice
uqxtn    2e214800 Vd:narrow Vn:twice
uqxtn2   6e214800 Vd:high Vn:twice

shl      4f005400 Vd:all' Vn:same shl
sshr     4f000400 Vd:all' Vn:same shr
ushr     6f000400 Vd:all' Vn:same shr
sshll    0f00a400 Vd:long' Vn:half shl
sshll2   4f00a400 Vd:long' Vn:upper shl
ushll    2f00a400 Vd:long' Vn:half shl
ushll2   6f00a400 Vd:long' Vn:upper shl

zip1     4e003800 Vd:all Vn:same Vm:same
zip2     4e007800 Vd:all Vn:same Vm:same
uzp1     4e001800 Vd:all Vn:same Vm:same
uzp2     4e005800 Vd:all Vn:same Vm:same
trn1     4e002800 Vd:all Vn:same Vm:same
trn2     4e006800 Vd:all Vn:same Vm:same
ext      6e000000 Vd:16b Vn:16b Vm:16b from
tbl      4e000000 Vd:16b list Vm:16b
dup      4e000400 Vd:all' En
dup      4e000c00 Vd:all' Rlane
ins      4e001c00 Ed Rlane
ins      6e000400 Ed En4
umov     0e003c00 Wd En:int
umov     4e003c00 Xd En:d
movi     4f00e400 Vd:16b byte

fadd     4e20d400 Vd:fp Vn:same Vm:same
fsub     4ea0d400 Vd:fp Vn:same Vm:same
fmul     6e20dc00 Vd:fp Vn:same Vm:same
fdiv     6e20fc00 Vd:fp Vn:same Vm:same
faddp    6e20d400 Vd:fp Vn:same Vm:same
fcmeq    4e20e400 Vd:fp Vn:same Vm:same
fcmge    6e20e400 Vd:fp Vn:same Vm:same
fcmgt    6ea0e400 Vd:fp Vn:same Vm:same
fneg     6ea0f800 Vd:fp Vn:same
fabs     4ea0f800 Vd:fp Vn:same
fsqrt    6ea1f800 Vd:fp Vn:same
scvtf    4e21d800 Vd:fp Vn:same
ucvtf    6e21d800 Vd:fp Vn:same
fcvtzs   4ea1b800 Vd:fp Vn:same
fcvtzu   6ea1b800 Vd:fp Vn:same
fcvtl    0e617800 Vd:2d Vn:2s
fcvtl2   4e617800 Vd:2d Vn:4s
fcvtn    0e616800 Vd:2s Vn:2d
fcvtn2   4e616800 Vd:4s Vn:2d

aese     4e284800 Vd:16b Vn:16b
aesd     4e285800 Vd:16b Vn:16b
aesmc    4e286800 Vd:16b Vn:16b
aesimc   4e287800 Vd:16b Vn:16b
pmull    0ee0e000 Vd:1q Vn:1d Vm:1d
pmull2   4ee0e000 Vd:1q Vn:2d Vm:2d
sha1c    5e000000 Qt Sn Vm:4s
sha1p    5e001000 Qt Sn Vm:4s
sha1m    5e002000 Qt Sn Vm:4s
sha1su0  5e003000 Vd:4s Vn:4s Vm:4s
sha1h    5e280800 Sd Sn
sha1su1  5e281800 Vd:4s Vn:4s
sha256h  5e004000 Qt Qn Vm:4s
sha256h2 5e005000 Qt Qn Vm:4s
sha256su1 5e006000 Vd:4s Vn:4s Vm:4s
sha256su0 5e282800 Vd:4s Vn:4s
`

// argNEON returns the operand of tableNEON with the name, or nil.
func argNEON(name string) arg {
	switch name {
	case "Bd:lane":
		return laneResult
	case "shl":
		return vecShift(false)
	case "shr":
		return vecShift(true)
	case "from":
		return number(0, 15, 11)
	case "byte":
		return movByte
	case "list":
		return vecList
	case "Rlane":
		return laneReg
	case "Qn":
		return freg(5, W128)
	case "Ed":
		return elem(0, 16, 0, W64)
	case "En":
		return elem(5, 16, 0, W64)
	case "En4":
		return elem(5, 11, 0, W64)
	case "En:int":
		return elem(5, 16, 0, W32)
	case "En:d":
		return elem(5, 16, W64, W64)
	}
	at := strings.IndexByte("dnm", name[1])
	if name[0] != 'V' || at < 0 || name[2] != ':' {
		return nil
	}
	return vecReg([3]uint{0, 5, 16}[at], name[3:])
}

// vecReg takes a vector register at the place given, of the arrangement that what
// says (tableNEON).
func vecReg(at uint, what string) arg {
	what, hidden := strings.CutSuffix(what, "'")
	return func(st *state, o Operand) string {
		v, ok := o.(VecReg)
		if !ok {
			return "a vector register is expected"
		}
		if v.Reg > 31 || v.Arr > Q1 {
			return "there is no such register"
		}
		st.op |= uint32(v.Reg) << at
		size, whole := uint32(v.Arr)&3, v.Arr <= D2
		field := size
		switch what {
		case "all":
			ok = whole
		case "int":
			ok = whole && size < 3
		case "fp":
			ok, field = whole && size > 1, size&1
		case "long":
			ok, size, field = whole && size > 0, size-1, size-1
		case "narrow":
			ok = v.Arr >= B8 && v.Arr < D1
		case "high":
			ok = whole && size < 3
		default:
			var want Arrangement
			switch what {
			case "same", "upper":
				want = Arrangement(st.elem)
			case "half":
				want = Arrangement(st.elem) + B8
			case "twice":
				want = Arrangement(st.elem) + 1
			default:
				for a := B16; a <= Q1; a++ {
					if a.String() == what {
						want = a
					}
				}
			}
			if v.Arr != want {
				return "the register is expected as " + want.String()
			}
			return ""
		}
		if !ok {
			return "the instruction does not take the arrangement " + v.Arr.String()
		}
		st.elem = size
		if !hidden {
			st.op |= field << 22
		}
		return ""
	}
}

// laneResult takes the register for the sum of all elements, which says their size.
func laneResult(st *state, o Operand) string {
	f, ok := o.(FReg)
	if !ok || f.Width > W32 {
		return "a register of 8, 16 or 32 bits is expected"
	}
	if f.Reg > 31 {
		return "there is no such register"
	}
	st.elem = f.Width.log()
	st.op |= uint32(f.Reg) | f.Width.log()<<22
	return ""
}

// vecShift takes the number of bits of a shift: to the left from 0 to one less than
// an element has, and to the right from 1 to as many as it has.
func vecShift(right bool) arg {
	return func(st *state, o Operand) string {
		v, msg := integer(o)
		if msg != "" {
			return msg
		}
		n := int64(8) << st.elem
		low, high, field := int64(0), n-1, n+v
		if right {
			low, high, field = 1, n, 2*n-v
		}
		if v < low || v > high {
			return fmt.Sprintf("the number is from %d to %d", low, high)
		}
		st.op |= uint32(field) << 16
		return ""
	}
}

// movByte takes the byte that a movi puts into every byte of a register.
func movByte(st *state, o Operand) string {
	v, msg := integer(o)
	if msg == "" && (v < 0 || v > 255) {
		msg = "the number is from 0 to 255"
	}
	st.op |= uint32(v)>>5&7<<16 | uint32(v)&31<<5
	return msg
}

// vecList takes the table of a tbl.
func vecList(st *state, o Operand) string {
	l, ok := o.(VecList)
	if !ok {
		return "one or two vector registers in braces are expected"
	}
	if l.Reg > 31 || l.N < 1 || l.N > 2 {
		return "the instruction takes one or two registers in braces, which follow each other"
	}
	st.op |= uint32(l.Reg)<<5 | uint32(l.N-1)<<13
	return ""
}

// laneReg takes the integer register that goes into an element: of 64 bits for an
// element of 64 bits, and of 32 for the others.
func laneReg(st *state, o Operand) string {
	want := W32
	if st.elem == 3 {
		want = W64
	}
	st.op |= 1 << st.elem << 16
	return reg(5, want, false)(st, o)
}

// elem takes an element, whose register goes to the place given, and its index
// with its size behind the place index. An element has at least the size low, and
// at most high; the second of an instruction has the size of the first.
func elem(at, index uint, low, high Width) arg {
	return func(st *state, o Operand) string {
		e, ok := o.(Elem)
		if !ok {
			return "an element of a vector register is expected"
		}
		size := e.Width.log()
		switch {
		case e.Reg > 31 || e.Width > W64 || int(e.Index)*int(e.Width) >= 16:
			return "there is no such element"
		case e.Width < low || e.Width > high:
			return "the element has another size than the instruction takes"
		case at == 5 && low == 0 && high == W64 && size != st.elem:
			return "the elements have different sizes"
		}
		st.elem = size
		st.op |= uint32(e.Reg) << at
		if index == 11 {
			st.op |= uint32(e.Index) << size << 11
		} else {
			st.op |= (uint32(e.Index)<<1 | 1) << size << 16
		}
		return ""
	}
}
