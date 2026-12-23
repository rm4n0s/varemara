package x86

import (
	"bytes"
	"fmt"
	"hash/crc32"
	"os"
	"path/filepath"
	"testing"
)

// TestAccepted decodes every number of an instruction with every byte behind it and
// every set of bytes in front, and compares what is an instruction of the model with
// testdata/accepted.txt: how many of the 256 are (of 7 behind a byte in front too many), which one is the first, and where
// its number and its registers stand, with a checksum of all of their texts. A
// decoder that takes one more, or one less, or reads one in another way, has another
// line there. That the texts are right is what TestEveryStart shows with objdump.
// covers native: VR-1996
func TestAccepted(t *testing.T) {
	tail := []byte{0x24, 0x11, 0x22, 0x33, 0x44, 0x55, 0x66, 0x77, 0x08}
	var out bytes.Buffer
	var all, some []int // of the bytes behind the number
	for b := range 256 {
		if all = append(all, b); b%37 == 0 {
			some = append(some, b)
		}
	}
	for _, prefixes := range []string{"", "\x66", "\xf2", "\xf3", "\xf0", "\x66\xf2", "\x66\xf3", "\x66\xf0", "\xf2\xf3", "\xf2\xf0", "\xf3\xf0", "\xf0\x66", "\x66\xf2\xf3", "\x66\x66", "\xf0\xf0"} {
		for _, rex := range []string{"", "\x48", "\x40", "\x41", "\x42", "\x44", "\x4f", "\x48\x48"} {
			behind := all
			if len(prefixes) > 1 || len(rex) > 1 {
				behind = some
			}
			for n := range 512 {
				front := prefixes + rex
				if n >= 256 {
					front += "\x0f"
				}
				front += string([]byte{byte(n)})
				count, lengths, numbers, registers := 0, 0, 0, 0
				var first *Inst
				texts := crc32.NewIEEE()
				for _, b := range behind {
					code := append(append([]byte(front), byte(b)), tail...)
					d := decoder{code: code}
					if !d.decode() {
						continue
					}
					inst, err := Decode(code, 0)
					if err != nil {
						t.Fatalf("% x: %v", code, err)
					}
					for short := range inst.Len {
						if d := (decoder{code: code[:short]}); d.decode() {
							t.Errorf("% x is an instruction, and the first %d bytes of it are one", code[:inst.Len], short)
						}
					}
					if _, err := fmt.Fprintln(texts, inst.String(), inst.ImmLen, inst.ImmAt, inst.RegsAt); err != nil {
						t.Fatal(err)
					}
					if first == nil {
						first = &inst
					}
					count, lengths, numbers, registers = count+1, lengths+inst.Len, numbers+inst.ImmLen*inst.ImmAt, registers+inst.RegsAt
				}
				if count > 0 {
					fmt.Fprintf(&out, "% x: %d, %d bytes, numbers %d, registers %d, texts %08x; %s, %d bytes, %d at %d, registers at %d\n", front, count, lengths, numbers, registers, texts.Sum32(),
						first, first.Len, first.ImmLen, first.ImmAt, first.RegsAt)
				}
			}
		}
	}
	name := filepath.Join("testdata", "accepted.txt")
	want, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(out.Bytes(), want) {
		return
	}
	have, lines := bytes.Split(out.Bytes(), []byte("\n")), bytes.Split(want, []byte("\n"))
	for i := range max(len(have), len(lines)) {
		if i >= len(have) || i >= len(lines) || !bytes.Equal(have[i], lines[i]) {
			t.Errorf("line %d of %s is another one: the decoder gives\n%s", i+1, name, bytes.Join(have[min(i, len(have)):], []byte("\n")))
			return
		}
	}
}
