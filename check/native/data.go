package native

import (
	stdelf "debug/elf"
	"encoding/binary"
	"fmt"
	"math"

	"github.com/rm4n0s/varemara/check/lowered"
	"github.com/rm4n0s/varemara/check/meaning"
)

// A Table is what the validator says of constant bytes or of a variable: of the
// bytes that the file has for it.
type Table struct {
	Name  string
	Shown bool
	Why   string
}

// tables compares the bytes of every name of the lowered form that is no
// function: constant bytes, and the start value of each variable under the
// layouts of the lowered form.
func tables(low *lowered.Program, img *Image) []Table {
	var list []Table
	for _, d := range low.Data {
		list = append(list, table(img, d.Name, []byte(d.Bytes), true, 1))
	}
	for _, g := range low.Globals {
		if g.Extern != "" {
			continue // of C
		}
		b := make([]byte, g.Type.Size())
		why := ""
		if g.Value != nil {
			why = encode(img, b, g.Value)
		}
		t := table(img, g.Name, b, g.ReadOnly, g.Type.Align())
		if why != "" {
			t.Shown, t.Why = false, why
		}
		list = append(list, t)
	}
	return list
}

// table compares the bytes of one name.
func table(img *Image, name string, want []byte, readOnly bool, align int64) Table {
	t := Table{Name: name}
	s := img.File.Symbol(name)
	at, _ := img.Address(name)
	switch {
	case s == nil || s.Section == nil:
		t.Why = "the file has no such name"
		return t
	case s.Size != uint64(len(want)):
		t.Why = fmt.Sprintf("it has %d bytes, and the lowered form %d", s.Size, len(want))
		return t
	case at%uint64(max(align, 1)) != 0:
		t.Why = fmt.Sprintf("it lies at %#x, which is no multiple of %d", at, align)
		return t
	case s.Section.Flags&stdelf.SHF_ALLOC == 0 || s.Section.Flags&stdelf.SHF_EXECINSTR != 0:
		t.Why = "it lies in the section " + s.Section.Name
		return t
	case readOnly && s.Section.Flags&stdelf.SHF_WRITE != 0 && (!img.File.Object || s.Section.Name != ".data.rel.ro"):
		t.Why = "nothing may write to it, and it lies in the section " + s.Section.Name
		return t
	case !readOnly && s.Section.Flags&stdelf.SHF_WRITE == 0:
		t.Why = "the program may write to it, and it lies in the section " + s.Section.Name
		return t
	}
	have, ok := img.Bytes(name)
	if !ok {
		if s.Section.Type != stdelf.SHT_NOBITS || at-img.base[s.Section]+s.Size > s.Section.Size {
			t.Why = "it lies behind the end of its section"
			return t
		}
		have = make([]byte, len(want)) // the system makes it zero
	}
	for i := range want {
		if have[i] != want[i] {
			t.Why = fmt.Sprintf("byte %d is %#02x, and in the lowered form %#02x", i, have[i], want[i])
			return t
		}
	}
	t.Shown = true
	return t
}

// encode writes a start value into the bytes of its place, as the processor
// reads them: the lowest byte first. It returns what is wrong, or "".
func encode(img *Image, b []byte, e *lowered.Expr) string {
	address := func(name string) string {
		at, ok := img.Address(name)
		if !ok {
			return "the file has no name " + name
		}
		binary.LittleEndian.PutUint64(b, at)
		return ""
	}
	switch e.Op {
	case lowered.List:
		size := int64(0)
		if e.Type.Kind == lowered.Array {
			size = e.Type.Elem.Size()
		}
		for i, part := range e.List {
			if part == nil {
				continue
			}
			at, end := int64(i)*size, int64(i+1)*size
			if e.Type.Kind == lowered.Struct {
				f := e.Type.Struct.Fields[i]
				at, end = f.Offset, f.Offset+f.Type.Size()
			}
			if why := encode(img, b[at:end], part); why != "" {
				return why
			}
		}
	case lowered.Zero:
	case lowered.FuncAddr:
		return address(meaning.Symbol(e.Func))
	case lowered.DataAddr:
		return address(e.Data.Name)
	case lowered.AddressOf:
		if e.X.Global.Extern != "" {
			return address(e.X.Global.Extern)
		}
		return address(e.X.Global.Name)
	default:
		n := e.Bits
		if e.Type.Kind == lowered.Float32 {
			n = uint64(math.Float32bits(float32(math.Float64frombits(n))))
		}
		var word [8]byte
		binary.LittleEndian.PutUint64(word[:], n)
		copy(b, word[:e.Type.Size()])
	}
	return ""
}
