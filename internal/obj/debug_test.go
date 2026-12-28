package obj

import (
	"debug/dwarf"
	"debug/elf"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"

	"github.com/rm4n0s/varemara/internal/hosttest"
	vdwarf "github.com/rm4n0s/varemara/internal/obj/dwarf"
)

// debugProgram says that the code of the sample has two functions, add at 0
// and use at 8, with two lines each.
func debugProgram() *vdwarf.Program {
	return &vdwarf.Program{
		Producer: "varemara test", Name: "m/main.vare", Files: []string{"m/main.vare"},
		Funcs: []vdwarf.Func{
			{
				Name: "main.add", File: 0, Line: 3, Low: 0, High: 5,
				Lines: []vdwarf.Line{{Off: 0, File: 0, Line: 3}, {Off: 2, File: 0, Line: 4, BodyStart: true}},
				Frame: []vdwarf.FrameChange{{Off: 0, Rule: vdwarf.RuleEntry}},
			},
			{
				Name: "main.use", File: 0, Line: 7, Low: 8, High: 63,
				Lines: []vdwarf.Line{{Off: 8, File: 0, Line: 7}, {Off: 9, File: 0, Line: 8, BodyStart: true}, {Off: 53, File: 0, Line: 9}},
				Frame: []vdwarf.FrameChange{{Off: 8, Rule: vdwarf.RuleEntry}, {Off: 9, Rule: vdwarf.RulePushed}},
			},
		},
	}
}

// functionsOf returns the functions that the debug information of the file
// has, by name, with their lines. The file is one of Linux or one of Windows.
func functionsOf(t *testing.T, f interface{ DWARF() (*dwarf.Data, error) }) map[string][3]uint64 {
	t.Helper()
	d, err := f.DWARF()
	if err != nil {
		t.Fatal(err)
	}
	r := d.Reader()
	unit, err := r.Next()
	if err != nil || unit == nil {
		t.Fatalf("no unit: %v", err)
	}
	if unit.Val(dwarf.AttrName) != "m/main.vare" {
		t.Errorf("unit name %v", unit.Val(dwarf.AttrName))
	}
	lines, err := d.LineReader(unit)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string][3]uint64{}
	for {
		e, err := r.Next()
		if err != nil || e == nil {
			break
		}
		if e.Tag != dwarf.TagSubprogram {
			continue
		}
		low := e.Val(dwarf.AttrLowpc).(uint64)
		var at dwarf.LineEntry
		if err := lines.SeekPC(low, &at); err != nil {
			t.Errorf("%v: no line for %#x: %v", e.Val(dwarf.AttrName), low, err)
		}
		out[e.Val(dwarf.AttrName).(string)] = [3]uint64{low, uint64(e.Val(dwarf.AttrHighpc).(int64)), uint64(at.Line)}
	}
	// The table of lines is read to its end.
	var e dwarf.LineEntry
	for {
		if err := lines.Next(&e); err == io.EOF {
			break
		} else if err != nil {
			t.Fatal(err)
		}
	}
	return out
}

// TestExecutableDebug writes an executable with debug information and reads
// it back with Go's packages: the addresses are those of the image.
func TestExecutableDebug(t *testing.T) {
	img := hello(ExeOptions{})
	img.Debug = &vdwarf.Program{
		Producer: "varemara test", Name: "m/main.vare", Files: []string{"m/main.vare"},
		Funcs: []vdwarf.Func{{
			Name: "start", File: 0, Line: 5, Low: 0, High: 73,
			Lines: []vdwarf.Line{{Off: 0, File: 0, Line: 5}, {Off: 10, File: 0, Line: 6, BodyStart: true}},
			Frame: []vdwarf.FrameChange{{Off: 0, Rule: vdwarf.RuleEntry}},
		}},
	}
	name := writeExe(t, img, ExeOptions{})
	f, err := elf.Open(name)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	got := functionsOf(t, f)
	text := LayoutOf(img, ExeOptions{}).Addr(Text, 0)
	if want := [3]uint64{text, 73, 5}; got["start"] != want {
		t.Errorf("start = %#x, want %#x", got["start"], want)
	}
	for _, s := range []string{".debug_abbrev", ".debug_info", ".debug_line", ".debug_frame"} {
		sec := f.Section(s)
		if sec == nil || sec.Type != elf.SHT_PROGBITS || sec.Flags != 0 || sec.Addr != 0 {
			t.Errorf("section %s: %+v", s, sec)
		}
	}
	// The program still runs, and without debug information the file has no
	// such section.
	t.Run("run", func(t *testing.T) {
		if out, code := runExe(t, name); out != "hello from .rodata\n" || code != 42 {
			t.Errorf("wrote %q and ended with %d", out, code)
		}
	})
	plain, err := elf.Open(writeExe(t, hello(ExeOptions{}), ExeOptions{}))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = plain.Close() }()
	for _, s := range plain.Sections {
		if len(s.Name) > 6 && s.Name[:7] == ".debug_" {
			t.Errorf("a file without debug information has %s", s.Name)
		}
	}
	// The same image gives the same bytes.
	a, b := writeExe(t, img, ExeOptions{}), writeExe(t, img, ExeOptions{})
	x, _ := os.ReadFile(a)
	y, _ := os.ReadFile(b)
	if !slices.Equal(x, y) {
		t.Error("two executables of one image differ")
	}
}

// TestObjectDebug links an object file with debug information with a main of
// C, and reads the linked program: the linker has put the addresses in.
func TestObjectDebug(t *testing.T) {
	u := sample()
	u.AddDebug(debugProgram(), 0)
	object := writeUnit(t, u)

	f, err := elf.Open(object)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{".debug_abbrev", ".debug_info", ".debug_line", ".debug_frame", ".rela.debug_info", ".rela.debug_line", ".rela.debug_frame"} {
		sec := f.Section(s)
		if sec == nil || sec.Flags&elf.SHF_ALLOC != 0 {
			t.Errorf("section %s: %+v", s, sec)
		}
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	hosttest.LinuxAMD64(t, "the object file that a C compiler links here")
	const c = `
long add(long a, long b);
long use(void);
extern long counter;
long twice(long n) { return 2 * n; }
int main(void) {
	if (add(40, 2) != 42) return 1;
	if (use() != 40 + 10 + 5 + 100 + 14) return 2;
	counter = 50;
	return use() == 50 + 10 + 10 + 100 + 14 ? 42 : 3;
}
`
	src := filepath.Join(t.TempDir(), "main.c")
	if err := os.WriteFile(src, []byte(c), 0o644); err != nil {
		t.Fatal(err)
	}
	linked := false
	for _, cc := range []string{"gcc", "clang"} {
		if _, err := exec.LookPath(cc); err != nil {
			continue
		}
		linked = true
		for _, mode := range []string{"-pie", "-no-pie"} {
			name := filepath.Join(t.TempDir(), "program")
			// The C of main has no debug information, as the C of the
			// compiler's glue has none.
			if out, err := exec.Command(cc, "-fPIE", mode, "-o", name, src, object).CombinedOutput(); err != nil {
				t.Errorf("%s %s: %v\n%s", cc, mode, err, out)
				continue
			}
			if _, code := runExe(t, name); code != 42 {
				t.Errorf("%s %s: the program ends with %d", cc, mode, code)
			}
			p, err := elf.Open(name)
			if err != nil {
				t.Fatal(err)
			}
			got := functionsOf(t, p)
			symbols, err := p.Symbols()
			if err != nil {
				t.Fatal(err)
			}
			for _, s := range symbols {
				for fn, name := range map[string]string{"add": "main.add", "use": "main.use"} {
					if s.Name != fn {
						continue
					}
					// A position-independent program has its addresses
					// from 0 in the file; both agree.
					if got[name][0] != s.Value {
						t.Errorf("%s %s: %s is at %#x in the debug information and %#x in the symbols", cc, mode, name, got[name][0], s.Value)
					}
				}
			}
			if got["main.use"][2] != 7 || got["main.add"][2] != 3 {
				t.Errorf("%s %s: lines %v", cc, mode, got)
			}
			if err := p.Close(); err != nil {
				t.Fatal(err)
			}
		}
	}
	if !linked {
		t.Skip("no C compiler is installed")
	}
}
