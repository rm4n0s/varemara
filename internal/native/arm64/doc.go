// Package arm64 turns instructions of arm64 processors into machine code: the
// native backend calls a method for each instruction, and the assembler (SPEC
// §14.3) gives a mnemonic with its operands to Buf.Encode.
package arm64
