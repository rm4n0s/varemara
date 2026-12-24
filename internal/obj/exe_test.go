package obj

import (
	"bytes"
	"debug/elf"
	"encoding/binary"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/hosttest"
)

// exit42 ends the program with the exit code 42.
//
//	mov eax, 60    the system call exit
//	mov edi, 42
//	syscall
var exit42 = []byte{0xb8, 60, 0, 0, 0, 0xbf, 42, 0, 0, 0, 0x0f, 0x05}

// writeExe writes the image into a file that can be run.
func writeExe(t *testing.T, img *Image, opts ExeOptions) string {
	t.Helper()
	var buf bytes.Buffer
	if err := WriteExecutable(&buf, img, opts); err != nil {
		t.Fatal(err)
	}
	name := filepath.Join(t.TempDir(), "program")
	if err := os.WriteFile(name, buf.Bytes(), 0o755); err != nil {
		t.Fatal(err)
	}
	return name
}

// runExe runs the program and returns what it wrote and its exit code.
func runExe(t *testing.T, name string) (string, int) {
	t.Helper()
	hosttest.LinuxAMD64(t, "the executable")
	cmd := exec.Command("timeout", "-k", "5", "10", name)
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	// Wait fails for every exit code but 0: the code is in the state.
	_ = cmd.Wait()
	return out.String(), cmd.ProcessState.ExitCode()
}

// hello writes text from the read-only data, adds 1 to a variable of the
// data and to one of the zeroed memory, and ends with the sum of the two.
func hello(opts ExeOptions) *Image {
	const text = "hello from .rodata\n"
	img := &Image{
		Text:   make([]byte, 73),
		ROData: []byte(text),
		Data:   []byte{39, 0, 0, 0},
		BSS:    1 << 20,
		Symbols: []Symbol{
			{Name: "start", Section: Text, Size: 73},
			{Name: "greeting", Section: ROData, Size: uint64(len(text))},
			{Name: "counter", Section: Data, Size: 4},
			{Name: "zeroed", Section: BSS, Offset: 1<<20 - 4, Size: 4},
		},
	}
	l := LayoutOf(img, opts)
	var code []byte
	imm := func(op []byte, v uint32) {
		code = binary.LittleEndian.AppendUint32(append(code, op...), v)
	}
	// rel ends an instruction with the distance from its end to a place.
	rel := func(op []byte, s Section, offset uint64, tail ...byte) {
		end := l.Addr(Text, uint64(len(code)+len(op)+4+len(tail)))
		imm(op, uint32(l.Addr(s, offset)-end))
		code = append(code, tail...)
	}
	imm([]byte{0xb8}, 1)                                      // mov eax, 1 (write)
	imm([]byte{0xbf}, 1)                                      // mov edi, 1
	rel([]byte{0x48, 0x8d, 0x35}, ROData, 0)                  // lea rsi, [rel greeting]
	imm([]byte{0xba}, uint32(len(text)))                      // mov edx, length
	code = append(code, 0x0f, 0x05)                           // syscall
	rel([]byte{0x83, 0x05}, Data, 0, 1)                       // add dword [rel counter], 1
	rel([]byte{0x83, 0x05}, BSS, 1<<20-4, 2)                  // add dword [rel zeroed], 2
	rel([]byte{0x8b, 0x3d}, Data, 0)                          // mov edi, [rel counter]
	rel([]byte{0x03, 0x3d}, BSS, 1<<20-4)                     // add edi, [rel zeroed]
	imm([]byte{0xb8}, 60)                                     // mov eax, 60 (exit)
	code = append(code, 0x0f, 0x05)                           // syscall
	copy(img.Text, bytes.Repeat([]byte{0xcc}, len(img.Text))) // int3 behind the code
	copy(img.Text, code)
	return img
}

func TestRunExecutable(t *testing.T) {
	tests := []struct {
		name string
		img  *Image
		opts ExeOptions
		want string
		code int
	}{
		{"exit", &Image{Text: exit42}, ExeOptions{}, "", 42},
		{"entry", &Image{Text: append([]byte{0xcc, 0xcc, 0xcc}, exit42...), Entry: 3}, ExeOptions{}, "", 42},
		{"sections", hello(ExeOptions{}), ExeOptions{}, "hello from .rodata\n", 42},
		{"base", hello(ExeOptions{Base: 0x10000000}), ExeOptions{Base: 0x10000000}, "hello from .rodata\n", 42},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, code := runExe(t, writeExe(t, tt.img, tt.opts))
			if out != tt.want || code != tt.code {
				t.Errorf("wrote %q and ended with %d, want %q and %d", out, code, tt.want, tt.code)
			}
		})
	}
}

// TestELF reads the file with Go's own reader: the segments, the sections
// and the symbols are where the layout says.
func TestELF(t *testing.T) {
	img := hello(ExeOptions{})
	f, err := elf.Open(writeExe(t, img, ExeOptions{}))
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := f.Close(); err != nil {
			t.Error(err)
		}
	}()
	l := LayoutOf(img, ExeOptions{})

	if f.Type != elf.ET_EXEC || f.Machine != elf.EM_X86_64 || f.Entry != l.Addr(Text, 0) {
		t.Errorf("the header is %v, %v, entry %#x", f.Type, f.Machine, f.Entry)
	}
	var flags []elf.ProgFlag
	for _, p := range f.Progs {
		if p.Type == elf.PT_LOAD {
			flags = append(flags, p.Flags)
			if p.Vaddr%PageSize != 0 || p.Off%PageSize != 0 {
				t.Errorf("a segment does not start on a page: address %#x, offset %#x", p.Vaddr, p.Off)
			}
		} else if p.Type != elf.PT_GNU_STACK || p.Flags&elf.PF_X != 0 {
			t.Errorf("unexpected segment %v", p.ProgHeader)
		}
	}
	if len(flags) != 3 || flags[0] != elf.PF_R|elf.PF_X || flags[1] != elf.PF_R || flags[2] != elf.PF_R|elf.PF_W {
		t.Errorf("the segments have the rights %v", flags)
	}

	for sec, want := range map[Section][]byte{Text: img.Text, ROData: img.ROData, Data: img.Data} {
		s := f.Section(sec.String())
		if s == nil {
			t.Fatalf("no section %v", sec)
		}
		got, err := s.Data()
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, want) || s.Addr != l.Addr(sec, 0) {
			t.Errorf("%v has %d bytes at %#x, want %d at %#x", sec, len(got), s.Addr, len(want), l.Addr(sec, 0))
		}
	}
	if s := f.Section(".bss"); s == nil || s.Size != img.BSS || s.Addr != l.Addr(BSS, 0) {
		t.Errorf("the section .bss is %+v", s)
	}

	symbols, err := f.Symbols()
	if err != nil {
		t.Fatal(err)
	}
	if len(symbols) != len(img.Symbols) {
		t.Fatalf("%d symbols, want %d", len(symbols), len(img.Symbols))
	}
	for i, want := range img.Symbols {
		got := symbols[i]
		if got.Name != want.Name || got.Value != l.Addr(want.Section, want.Offset) || got.Size != want.Size ||
			f.Sections[got.Section].Name != want.Section.String() {
			t.Errorf("symbol %d is %+v, want %+v", i, got, want)
		}
	}
}

// TestReadelf asks the tools of the system: they warn of what is wrong in a
// header and that Go's reader does not look at. A Mac has no readelf, and the
// llvm-objdump of Xcode reads the same tables.
func TestReadelf(t *testing.T) {
	args := []string{"readelf", "-hlS", "--syms"}
	if _, err := exec.LookPath("readelf"); err != nil {
		if err := exec.Command("xcrun", "-f", "llvm-objdump").Run(); err != nil {
			t.Skip("neither readelf nor the llvm-objdump of Xcode is installed")
		}
		args = []string{"xcrun", "llvm-objdump", "--all-headers", "--disassemble"}
	}
	for name, img := range map[string]*Image{"small": {Text: exit42}, "sections": hello(ExeOptions{})} {
		cmd := exec.Command(args[0], append(slices.Clone(args[1:]), writeExe(t, img, ExeOptions{}))...)
		cmd.Env = append(os.Environ(), "LC_ALL=C")
		out, err := cmd.CombinedOutput()
		if err != nil || strings.Contains(string(out), "arning") || strings.Contains(string(out), "rror") {
			t.Errorf("%s: %v\n%s", name, err, out)
		}
	}
}

// TestNotes has an image with notes, and with a table that needs a page.
func TestNotes(t *testing.T) {
	note := []byte{4, 0, 0, 0, 4, 0, 0, 0, 18, 0, 0, 0, 'X', 'e', 'n', 0, 0, 0, 0x10, 0}
	img := &Image{Text: exit42, ROData: append(slices.Clone(note), 1, 2, 3), Notes: uint64(len(note)), Data: []byte{1}, BSS: 8192, Align: 4096}
	name := writeExe(t, img, ExeOptions{Base: 0x100000})
	f, err := elf.Open(name)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	found := 0
	for _, p := range f.Progs {
		if p.Type != elf.PT_NOTE {
			continue
		}
		found++
		data := make([]byte, p.Filesz)
		if _, err := p.ReadAt(data, 0); err != nil || !bytes.Equal(data, note) || p.Align != 4 || p.Vaddr != LayoutOf(img, ExeOptions{Base: 0x100000}).Addr(ROData, 0) {
			t.Errorf("the segment of notes is %+v with % x (%v)", p.ProgHeader, data, err)
		}
	}
	if found != 1 {
		t.Errorf("%d segments of notes, want 1", found)
	}
	if bss := f.Section(".bss"); bss.Addr%PageSize != 0 {
		t.Errorf(".bss starts at %#x, want a page", bss.Addr)
	}
	t.Run("run", func(t *testing.T) {
		if _, code := runExe(t, name); code != 42 {
			t.Errorf("the program ends with %d, want 42", code)
		}
	})
}

// TestSectionNames has the names of the sections, and what a number that is none
// gives.
func TestSectionNames(t *testing.T) {
	for s, want := range []string{".text", ".rodata", ".data", ".bss", "Section?"} {
		if got := Section(s).String(); got != want {
			t.Errorf("section %d is %q, want %q", s, got, want)
		}
	}
}

// TestLayout checks the addresses for sections of sizes around a page.
func TestLayout(t *testing.T) {
	tests := []struct {
		name                         string
		text, rodata, data, bss      int
		wantROData, wantData, wantBS uint64
	}{
		{"empty", 0, 0, 0, 0, 0x401000, 0x401000, 0x401000},
		{"small", 1, 1, 1, 1, 0x402000, 0x403000, 0x403040},
		{"a page", 4096, 4096, 4096, 1, 0x402000, 0x403000, 0x404000},
		{"above a page", 4097, 4097, 4097, 1, 0x403000, 0x405000, 0x406040},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			img := &Image{Text: make([]byte, tt.text), ROData: make([]byte, tt.rodata), Data: make([]byte, tt.data), BSS: uint64(tt.bss)}
			l := LayoutOf(img, ExeOptions{})
			got := [...]uint64{l.Addr(Text, 0), l.Addr(ROData, 0), l.Addr(Data, 0), l.Addr(BSS, 0)}
			want := [...]uint64{0x401000, tt.wantROData, tt.wantData, tt.wantBS}
			if got != want {
				t.Errorf("the sections are at %#x, want %#x", got, want)
			}
		})
	}
	if s := Section(9).String(); s != "Section?" {
		t.Errorf("an unknown section is %q", s)
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestExeWriteFailed(t *testing.T) {
	err := WriteExecutable(failingWriter{}, &Image{Text: exit42}, ExeOptions{})
	appErr, ok := errors.FromError(err)
	if !ok {
		t.Fatalf("expected *errors.Error, got %T", err)
	}
	if !appErr.HasRoute("WriteExecutable.ExeWriteFailed") {
		t.Errorf("unexpected failure path: %s", appErr.Route())
	}
}
