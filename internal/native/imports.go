package native

import (
	"slices"
	"strings"

	"github.com/rm4n0s/varemara/internal/obj"
)

// The functions of Windows DLLs (//vare:import, SPEC §14.6) or libSystem
// on macOS, in an executable that the compiler writes itself. The system
// writes the address of each into a word of the program. A call goes to an instruction
// that jumps where the word says, as in a program that a linker made, so the code of a
// call is the same as for any other function, and so is the address of the function.

// An imported is one of them.
type imported struct {
	module, name    string
	id              int32
	at              uint64 // the place of its jump in the code; 0 when an assembly file has the function
	library, number int    // its place in Image.Imports
}

// jumpIndirect is the instruction that jumps to the address in a word, whose distance is
// still open.
var jumpIndirect = []byte{0xff, 0x25, 0, 0, 0, 0}

// imported returns the number of the symbol for the function of the library, which has one
// however often the program declares it. The first function with the name is the one that
// assembly files mean by it.
func (l *linker) imported(module, name string) int32 {
	for _, i := range l.imports {
		if i.module == module && i.name == name {
			return i.id
		}
	}
	id := int32(len(l.symbols))
	l.symbols = append(l.symbols, symbol{name: name})
	if _, known := l.names[name]; !known {
		l.names[name] = id
	}
	l.imports = append(l.imports, imported{module: module, name: name, id: id})
	return id
}

// importAll puts the jumps behind the code, and the functions into the table of the
// program: the libraries and the functions of each in the order of their names.
func (l *linker) importAll() {
	slices.SortStableFunc(l.imports, func(a, b imported) int {
		if a.module != b.module {
			return strings.Compare(a.module, b.module)
		}
		return strings.Compare(a.name, b.name)
	})
	jump := jumpIndirect
	if l.darwin {
		// adrp x16; ldr x16; br x16. resolve fills in the page
		// and the load once it knows the address of the table.
		jump = []byte{0x10, 0, 0, 0x90, 0, 0, 0, 0, 0, 2, 0x1f, 0xd6}
	}
	for n := range l.imports {
		i := &l.imports[n]
		if l.symbols[i.id].defined {
			continue
		}
		if last := len(l.img.Imports) - 1; last < 0 || l.img.Imports[last].Library != i.module {
			l.img.Imports = append(l.img.Imports, obj.Import{Library: i.module})
		}
		i.library = len(l.img.Imports) - 1
		of := &l.img.Imports[i.library]
		i.number = len(of.Names)
		of.Names = append(of.Names, i.name)
		for len(l.img.Text)%8 != 0 {
			l.img.Text = append(l.img.Text, l.filler())
		}
		i.at = uint64(len(l.img.Text))
		l.img.Text = append(l.img.Text, jump...)
		s := &l.symbols[i.id]
		s.section, s.offset, s.size, s.defined = obj.Text, i.at, uint64(len(jump)), true
	}
}
