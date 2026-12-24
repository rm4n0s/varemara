package native

import (
	stdelf "debug/elf"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/check/elf"
	"github.com/rm4n0s/varemara/check/testbuild"
)

// TestFeatures compares the code of the function that asks what the processor has
// with SHAPES-native.md, and what the document calls its instructions with objdump.
// In a program a change of any instruction of it is reported: the lowered form has no
// function that it could be compared with.
func TestFeatures(t *testing.T) {
	text, err := os.ReadFile(filepath.Join(testbuild.Root(t), "docs", "qualification", "SHAPES-native.md"))
	if err != nil {
		t.Fatal(err)
	}
	_, block, _ := strings.Cut(string(text), "```cpu\n")
	if block, _, _ = strings.Cut(block, "```"); block != featuresText {
		t.Errorf("features.txt is not the block `cpu` of SHAPES-native.md:\n%s", block)
	}
	t.Run("the names of the instructions", func(t *testing.T) {
		testbuild.NeedTools(t, "objdump")
		insts := testbuild.ObjdumpCode(t, featuresCode())
		at := uint64(0)
		for line := range strings.Lines(featuresText) {
			if got := insts[at]; got != strings.TrimSpace(line[21:]) {
				t.Errorf("%#x: objdump reads %q, and the document has %q", at, got, line)
			}
			at += uint64(len(strings.Fields(line[:21])))
		}
	})
	t.Run("in a program", func(t *testing.T) {
		testbuild.NeedNative(t)
		b := testbuild.Build(t, testbuild.Compiler(t), filepath.Join("testdata", "features"))
		p, img := read(t, b.Lowered, b.Native)
		raw, err := os.ReadFile(b.Native)
		if err != nil {
			t.Fatal(err)
		}
		good := &edit{t, img.File, raw}
		if list := good.says(p, Options{}); len(list) > 0 {
			t.Fatalf("the program is not shown:\n%s", strings.Join(list, "\n"))
		}
		if len(wrongFeatures(&Image{File: &elf.File{}})) > 0 {
			t.Error("a file without the function has a wrong one")
		}
		if _, _, taken := Check(p, img, Options{}).Count(); slices.Contains(taken, featuresName) {
			t.Errorf("%s is taken as written", featuresName)
		}
		// Under another name, or without the function, there is nothing to compare its
		// code with: the call is then none that the lowered form has.
		names := section(img.File, ".strtab")
		e := &edit{t, img.File, slices.Clone(raw)}
		e.raw[int(names.Offset)+strings.Index(string(names.Bytes), featuresName)] = 'w'
		demand(t, e.says(p, Options{}), "and the lowered form does not: in `return cpufeatures`")
		e = &edit{t, img.File, slices.Clone(raw)}
		e.put(e.symbol(featuresName)+6, 2, uint64(stdelf.SHN_UNDEF))
		demand(t, e.says(p, Options{}), featuresName+" has other code than SHAPES-native.md gives it")
		at := 0
		for line := range strings.Lines(featuresText) {
			n := len(strings.Fields(line[:21]))
			e := &edit{t, img.File, slices.Clone(raw)}
			e.raw[e.at(featuresName, at+n-1)] ^= 1
			demand(t, e.says(p, Options{}), "vr_cpu_features has other code than SHAPES-native.md gives it")
			at += n
		}
	})
}
