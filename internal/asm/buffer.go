package asm

import (
	"github.com/rm4n0s/varemara/internal/native/amd64"
	"github.com/rm4n0s/varemara/internal/native/arm64"
	"github.com/rm4n0s/varemara/internal/native/fix"
	"github.com/rm4n0s/varemara/internal/native/riscv64"
)

// A buffer has the bytes of a section: the encoder of the processor, with what the
// directives need of it.
type buffer interface {
	// parts returns the bytes and the places that wait for an address.
	parts() (*[]byte, *[]fix.Fixup)
	newLabel() int32
	// bind gives the label the place of the next byte. It reports false when a
	// jump that waited for it is too short for the distance.
	bind(label int32) bool
	// nops adds n bytes of instructions that do nothing.
	nops(n int)
}

// newBuffer returns an empty buffer for the processor.
func (a *assembler) newBuffer() buffer {
	switch a.processor {
	case ARM64:
		return &bufARM64{}
	case RISCV64:
		return &bufRISCV64{}
	}
	return &bufAMD64{}
}

type bufAMD64 struct{ amd64.Buf }

func (b *bufAMD64) parts() (*[]byte, *[]fix.Fixup) { return &b.Code, &b.Fixups }
func (b *bufAMD64) newLabel() int32                { return int32(b.NewLabel()) }
func (b *bufAMD64) bind(l int32) bool              { b.Bind(amd64.Label(l)); return true }
func (b *bufAMD64) nops(n int)                     { b.Nop(n) }

type bufARM64 struct{ arm64.Buf }

func (b *bufARM64) parts() (*[]byte, *[]fix.Fixup) { return &b.Code, &b.Fixups }
func (b *bufARM64) newLabel() int32                { return int32(b.NewLabel()) }

func (b *bufARM64) bind(l int32) bool {
	b.Bind(arm64.Label(l))
	reached := !b.TooFar
	b.TooFar = false
	return reached
}

// nops adds zeros up to a multiple of 4, where instructions stand, and then
// instructions.
func (b *bufARM64) nops(n int) {
	for ; n%4 != 0; n-- {
		b.Code = append(b.Code, 0)
	}
	for ; n > 0; n -= 4 {
		b.Nop()
	}
}

type bufRISCV64 struct{ riscv64.Buf }

func (b *bufRISCV64) parts() (*[]byte, *[]fix.Fixup) { return &b.Code, &b.Fixups }
func (b *bufRISCV64) newLabel() int32                { return int32(b.NewLabel()) }

func (b *bufRISCV64) bind(l int32) bool {
	b.Bind(riscv64.Label(l))
	reached := !b.TooFar
	b.TooFar = false
	return reached
}

// nops adds zeros up to a multiple of 4, where instructions stand, and then
// instructions.
func (b *bufRISCV64) nops(n int) {
	for ; n%4 != 0; n-- {
		b.Code = append(b.Code, 0)
	}
	for ; n > 0; n -= 4 {
		b.Nop()
	}
}
