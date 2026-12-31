package dwarf

import "encoding/binary"

// The numbers of the format, with the names that the standard gives them.
const (
	dwTagArray        = 0x01
	dwTagFormalParam  = 0x05
	dwTagLexicalBlock = 0x0b
	dwTagMember       = 0x0d
	dwTagPointer      = 0x0f
	dwTagCompileUnit  = 0x11
	dwTagStruct       = 0x13
	dwTagTypedef      = 0x16
	dwTagUnion        = 0x17
	dwTagSubrange     = 0x21
	dwTagBase         = 0x24
	dwTagSubprogram   = 0x2e
	dwTagVariable     = 0x34

	dwChildrenNo  = 0
	dwChildrenYes = 1

	dwAtLocation  = 0x02
	dwAtName      = 0x03
	dwAtCompDir   = 0x1b
	dwAtByteSize  = 0x0b
	dwAtStmtList  = 0x10
	dwAtLowPC     = 0x11
	dwAtHighPC    = 0x12
	dwAtLanguage  = 0x13
	dwAtProducer  = 0x25
	dwAtCount     = 0x37
	dwAtMemberLoc = 0x38
	dwAtDeclFile  = 0x3a
	dwAtDeclLine  = 0x3b
	dwAtEncoding  = 0x3e
	dwAtFrameBase = 0x40
	dwAtType      = 0x49
	dwFormAddr    = 0x01
	dwFormData1   = 0x0b
	dwFormString  = 0x08
	dwFormUdata   = 0x0f
	dwFormSecOff  = 0x17
	dwFormRef4    = 0x13
	dwFormExprloc = 0x18

	// The encodings of a base type.
	dwAteBoolean  = 0x02
	dwAteFloat    = 0x04
	dwAteSigned   = 0x05
	dwAteUnsigned = 0x07

	// The operations of the expressions that say where a variable is.
	dwOpDeref        = 0x06
	dwOpBreg0        = 0x70 // the register 0 plus a number; the others follow
	dwOpFbreg        = 0x91 // the frame base plus a number
	dwOpCallFrameCFA = 0x9c // the address of the frame of the caller (SPEC §16.4)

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
	abbrevFuncVars - 1: {dwTagSubprogram, dwChildrenYes, []attrSpec{
		{dwAtName, dwFormString},
		{dwAtDeclFile, dwFormUdata},
		{dwAtDeclLine, dwFormUdata},
		{dwAtLowPC, dwFormAddr},
		{dwAtHighPC, dwFormUdata},
		{dwAtFrameBase, dwFormExprloc},
	}},
	abbrevBase - 1: {dwTagBase, dwChildrenNo, []attrSpec{
		{dwAtName, dwFormString},
		{dwAtEncoding, dwFormData1},
		{dwAtByteSize, dwFormData1},
	}},
	abbrevPointer - 1: {dwTagPointer, dwChildrenNo, []attrSpec{
		{dwAtByteSize, dwFormData1},
		{dwAtType, dwFormRef4},
	}},
	abbrevPointerVoid - 1: {dwTagPointer, dwChildrenNo, []attrSpec{
		{dwAtByteSize, dwFormData1},
	}},
	abbrevStruct - 1: {dwTagStruct, dwChildrenYes, []attrSpec{
		{dwAtName, dwFormString},
		{dwAtByteSize, dwFormUdata},
	}},
	abbrevMember - 1: {dwTagMember, dwChildrenNo, []attrSpec{
		{dwAtName, dwFormString},
		{dwAtType, dwFormRef4},
		{dwAtMemberLoc, dwFormUdata},
	}},
	abbrevArray - 1: {dwTagArray, dwChildrenYes, []attrSpec{
		{dwAtType, dwFormRef4},
	}},
	abbrevSubrange - 1: {dwTagSubrange, dwChildrenNo, []attrSpec{
		{dwAtCount, dwFormUdata},
	}},
	abbrevTypedef - 1: {dwTagTypedef, dwChildrenNo, []attrSpec{
		{dwAtName, dwFormString},
		{dwAtType, dwFormRef4},
	}},
	abbrevParam - 1: {dwTagFormalParam, dwChildrenNo, []attrSpec{
		{dwAtName, dwFormString},
		{dwAtType, dwFormRef4},
		{dwAtLocation, dwFormExprloc},
	}},
	abbrevVar - 1: {dwTagVariable, dwChildrenNo, []attrSpec{
		{dwAtName, dwFormString},
		{dwAtType, dwFormRef4},
		{dwAtLocation, dwFormExprloc},
	}},
	abbrevBlock - 1: {dwTagLexicalBlock, dwChildrenYes, []attrSpec{
		{dwAtLowPC, dwFormAddr},
		{dwAtHighPC, dwFormUdata},
	}},
	abbrevStructEmpty - 1: {dwTagStruct, dwChildrenNo, []attrSpec{
		{dwAtName, dwFormString},
		{dwAtByteSize, dwFormUdata},
	}},
	abbrevUnion - 1: {dwTagUnion, dwChildrenYes, []attrSpec{
		{dwAtName, dwFormString},
		{dwAtByteSize, dwFormUdata},
	}},
}

// The codes of the abbreviations.
const (
	abbrevUnit = 1 // the compile unit
	abbrevFunc = 2 // a function with its place in the source
	abbrevAnon = 3 // a function that the compiler wrote, with no place

	abbrevFuncVars    = 4  // a function with its place and with parameters or variables
	abbrevBase        = 5  // a number or a truth value
	abbrevPointer     = 6  // a pointer to a type
	abbrevPointerVoid = 7  // a pointer to nothing
	abbrevStruct      = 8  // a struct, with its members
	abbrevMember      = 9  // a member of a struct
	abbrevArray       = 10 // an array, with its subrange
	abbrevSubrange    = 11 // the number of elements of an array
	abbrevTypedef     = 12 // a type with a name of its own
	abbrevParam       = 13 // a parameter of a function
	abbrevVar         = 14 // a variable of a function
	abbrevBlock       = 15 // a block of a function, with the variables that are visible in it
	abbrevStructEmpty = 16 // a struct without members
	abbrevUnion       = 17 // a union with its members
)

// writeAbbrev returns the section .debug_abbrev.
func writeAbbrev(darwin, unions bool) []byte {
	var b []byte
	for i, a := range abbrevs {
		if i+1 == abbrevUnion && !unions {
			continue
		}
		b = appendULEB(b, uint64(i+1))
		b = appendULEB(b, a.tag)
		b = append(b, a.children)
		if darwin && i+1 == abbrevUnit {
			b = append(b, dwAtCompDir, dwFormString)
		}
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

// appendRoom appends the place of a length of 4 bytes, which fillRoom writes when
// what it counts is there.
func appendRoom(b []byte) []byte { return append(b, make([]byte, 4)...) }

// fillRoom writes the number of the bytes behind the place at.
func fillRoom(b []byte, at int) {
	rest := b[at+4:]
	binary.LittleEndian.PutUint32(b[at:], uint32(len(rest)))
}
