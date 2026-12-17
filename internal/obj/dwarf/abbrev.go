package dwarf

import "encoding/binary"

// The numbers of the format, with the names that the standard gives them.
const (
	dwTagCompileUnit = 0x11
	dwTagSubprogram  = 0x2e

	dwChildrenNo  = 0
	dwChildrenYes = 1

	dwAtName     = 0x03
	dwAtStmtList = 0x10
	dwAtLowPC    = 0x11
	dwAtHighPC   = 0x12
	dwAtLanguage = 0x13
	dwAtProducer = 0x25
	dwAtDeclFile = 0x3a
	dwAtDeclLine = 0x3b
	dwFormAddr   = 0x01
	dwFormData1  = 0x0b
	dwFormData2  = 0x05
	dwFormString = 0x08
	dwFormUdata  = 0x0f
	dwFormSecOff = 0x17

	dwUtCompile = 0x01
)

// LanguageC11 is the language that the unit has: a debugger shows a program
// that has none of its own as C11, and the names of its types and its
// variables are written so that this reads well (SPEC §25.5).
const languageC11 = 0x1d

// An attrSpec is an attribute with its form in an abbreviation.
type attrSpec struct {
	attr, form uint64
}

// An abbrev says what an entry has: its tag, whether it has children, and its
// attributes in order.
type abbrev struct {
	tag      uint64
	children byte
	attrs    []attrSpec
}

// The abbreviations of the unit; the code of each is its place here plus 1.
var abbrevs = [...]abbrev{
	abbrevUnit - 1: {dwTagCompileUnit, dwChildrenYes, []attrSpec{
		{dwAtProducer, dwFormString},
		{dwAtLanguage, dwFormData1},
		{dwAtName, dwFormString},
		{dwAtStmtList, dwFormSecOff},
		{dwAtLowPC, dwFormAddr},
		{dwAtHighPC, dwFormUdata},
	}},
	abbrevFunc - 1: {dwTagSubprogram, dwChildrenNo, []attrSpec{
		{dwAtName, dwFormString},
		{dwAtDeclFile, dwFormUdata},
		{dwAtDeclLine, dwFormUdata},
		{dwAtLowPC, dwFormAddr},
		{dwAtHighPC, dwFormUdata},
	}},
	abbrevAnon - 1: {dwTagSubprogram, dwChildrenNo, []attrSpec{
		{dwAtName, dwFormString},
		{dwAtLowPC, dwFormAddr},
		{dwAtHighPC, dwFormUdata},
	}},
}

// The codes of the abbreviations.
const (
	abbrevUnit = 1 // the compile unit
	abbrevFunc = 2 // a function with its place in the source
	abbrevAnon = 3 // a function that the compiler wrote, with no place
)

// writeAbbrev returns the section .debug_abbrev.
func writeAbbrev() []byte {
	var b []byte
	for i, a := range abbrevs {
		b = appendULEB(b, uint64(i+1))
		b = appendULEB(b, a.tag)
		b = append(b, a.children)
		for _, s := range a.attrs {
			b = appendULEB(b, s.attr)
			b = appendULEB(b, s.form)
		}
		b = append(b, 0, 0)
	}
	return append(b, 0)
}

// appendULEB appends v in the format LEB128 without a sign.
func appendULEB(b []byte, v uint64) []byte {
	for {
		c := byte(v & 0x7f)
		v >>= 7
		if v == 0 {
			return append(b, c)
		}
		b = append(b, c|0x80)
	}
}

// appendSLEB appends v in the format LEB128 with a sign.
func appendSLEB(b []byte, v int64) []byte {
	for {
		c := byte(v & 0x7f)
		v >>= 7
		if v == 0 && c&0x40 == 0 || v == -1 && c&0x40 != 0 {
			return append(b, c)
		}
		b = append(b, c|0x80)
	}
}

// appendString appends a string with its zero byte.
func appendString(b []byte, s string) []byte {
	return append(append(b, s...), 0)
}

func appendU16(b []byte, v uint16) []byte { return binary.LittleEndian.AppendUint16(b, v) }
func appendU32(b []byte, v uint32) []byte { return binary.LittleEndian.AppendUint32(b, v) }
func appendU64(b []byte, v uint64) []byte { return binary.LittleEndian.AppendUint64(b, v) }
