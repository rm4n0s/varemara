package obj

// relocsRISCV64 has the numbers of the relocations of the ELF supplement for
// RISC-V. A distance in 32 bits is there for data; no instruction has one. None
// says that a linker may shorten the code (R_RISCV_RELAX), so none does.
var relocsRISCV64 = [relocKindsEnd]uint64{
	RelocAbs32:     1,  // R_RISCV_32
	RelocAbs64:     2,  // R_RISCV_64
	RelocPairCall:  19, // R_RISCV_CALL_PLT
	RelocPC32:      57, // R_RISCV_32_PCREL
	relocPairUpper: 23, // R_RISCV_PCREL_HI20
	relocPairLoad:  24, // R_RISCV_PCREL_LO12_I
	relocPairStore: 25, // R_RISCV_PCREL_LO12_S
}

// pairName is the name of a symbol for an auipc in an object file.
const pairName = ".Lpcrel_hi"

// splitPairs returns the unit as the format has it: an address in two instructions,
// which is one place for us, is two there. The second one does not name what the
// address is of, but the auipc before it, from which the distance is; so each of
// these has a symbol of its own.
func splitPairs(u *Unit) *Unit {
	pairs := 0
	for _, r := range u.Relocs {
		if r.Kind == RelocPairLoad || r.Kind == RelocPairStore {
			pairs++
		}
	}
	if pairs == 0 {
		return u
	}
	out := *u
	out.Symbols = append(make([]UnitSymbol, 0, len(u.Symbols)+pairs), u.Symbols...)
	out.Relocs = make([]Reloc, 0, len(u.Relocs)+pairs)
	for _, r := range u.Relocs {
		second := relocPairLoad
		switch r.Kind {
		case RelocPairLoad:
		case RelocPairStore:
			second = relocPairStore
		default:
			out.Relocs = append(out.Relocs, r)
			continue
		}
		r.Kind = relocPairUpper
		out.Relocs = append(out.Relocs, r, Reloc{Section: r.Section, Offset: r.Offset + 4, Kind: second, Symbol: len(out.Symbols)})
		out.Symbols = append(out.Symbols, UnitSymbol{Name: pairName, Section: r.Section, Offset: r.Offset, place: true})
	}
	return &out
}
