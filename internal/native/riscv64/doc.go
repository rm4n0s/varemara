// Package riscv64 turns instructions of RISC-V processors of 64 bits into machine
// code: the native backend calls a method for each instruction, and the assembler
// (SPEC §14.3) gives a mnemonic with its operands to Buf.Encode. Every instruction
// has 32 bits: none of the short ones is written.
package riscv64
