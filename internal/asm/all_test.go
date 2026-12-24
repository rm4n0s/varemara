package asm

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/native/amd64"
)

// TestAllForms writes every instruction that the encoder can write (amd64.Forms)
// in the syntax of SPEC §14.3, assembles it, and compares the bytes and the
// places that the linker fills in with those of the encoder, which are the ones of
// GNU as and of LLVM (internal/native/amd64, all_test.go).
// covers: VR-1998
func TestAllForms(t *testing.T) {
	for _, bits32 := range []bool{false, true} {
		mode := ".code64"
		if bits32 {
			mode = ".code32"
		}
		t.Run(mode, func(t *testing.T) {
			var buf amd64.Buf
			buf.SetBits32(bits32)
			var src strings.Builder
			src.WriteString(mode + "\n")
			starts := []int{}
			var lines []string
			for _, f := range amd64.Forms(bits32) {
				for _, ops := range f.Operands {
					starts, lines = append(starts, buf.Len()), append(lines, f.Text(ops))
					if err := buf.Encode(f.Mnemonic, ops...); err != nil {
						t.Fatal(err)
					}
				}
			}
			src.WriteString(strings.Join(lines, "\n") + "\n")
			o, msgs := assemble(t, "all.s", src.String())
			if o == nil {
				t.Fatalf("diagnostics:\n%.4000s", msgs)
			}
			if got := o.Sections[0].Data; !bytes.Equal(got, buf.Code) {
				for i, start := range starts {
					if end := append(starts, buf.Len())[i+1]; end > len(got) || !bytes.Equal(got[start:end], buf.Code[start:end]) {
						t.Fatalf("%s: got %x, want %x", lines[i], got[start:min(end, len(got))], buf.Code[start:end])
					}
				}
				t.Fatalf("%d bytes, want %d", len(got), buf.Len())
			}
			if len(o.Relocs) != len(buf.Fixups) {
				t.Fatalf("%d places for the linker, want %d", len(o.Relocs), len(buf.Fixups))
			}
			for i, r := range o.Relocs {
				f := buf.Fixups[i]
				if name := o.Symbols[r.Symbol].Name; int32(r.Offset) != f.Offset || name != fmt.Sprintf("sym%d", f.Sym) || r.Addend != f.Addend {
					t.Fatalf("the linker fills in %s%+d at %d, want sym%d%+d at %d", name, r.Addend, r.Offset, f.Sym, f.Addend, f.Offset)
				}
			}
			t.Logf("%d instructions", len(lines))
		})
	}
}
