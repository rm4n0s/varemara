package obj

import (
	"bytes"
	"debug/pe"
	"encoding/binary"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"
)

// peOptions are the options of the executables of these tests.
var peOptions = ExeOptions{Windows: true, Stack: 8 << 20}

// peImage is a program for Windows with every section.
func peImage() *Image {
	return &Image{
		Text:   bytes.Repeat([]byte{0xcc}, 5000),
		ROData: []byte("constant"),
		Data:   []byte{1, 2, 3},
		BSS:    10000,
		Entry:  16,
		Imports: []Import{
			{Library: "kernel32.dll", Names: []string{"CloseHandle", "ExitProcess", "WriteFile"}},
			{Library: "ntdll.dll", Names: []string{"RtlMoveMemory"}},
			{Library: "ws2_32.dll", Names: []string{"WSAStartup", "bind"}},
		},
		Symbols: []Symbol{
			{Name: "start", Section: Text, Offset: 16, Size: 4}, {Name: "a_long_name", Section: ROData, Offset: 1}, {Name: "v", Section: Data, Offset: 2}, {Name: "zeros", Section: BSS, Offset: 64},
		},
	}
}

// peBytes returns the executable of the image.
func peBytes(t *testing.T, img *Image, opts ExeOptions) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := WritePE(&buf, img, opts); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// TestWritePE reads the executable back with Go's package: the headers, the sections in the
// file and in memory, the symbols, and the functions of the libraries, each at the address
// that the layout gives it.
// covers native-windows: VR-3452 VR-3453
func TestWritePE(t *testing.T) {
	img := peImage()
	data := peBytes(t, img, peOptions)
	if !bytes.Equal(data, peBytes(t, peImage(), peOptions)) {
		t.Error("two executables of the same image are not the same")
	}
	f, err := pe.NewFile(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	h := f.OptionalHeader.(*pe.OptionalHeader64)
	if f.Machine != pe.IMAGE_FILE_MACHINE_AMD64 || f.TimeDateStamp != 0 || f.Characteristics != 0x23 {
		t.Errorf("the header is %+v", f.FileHeader)
	}
	if h.ImageBase != WindowsBase || h.AddressOfEntryPoint != 0x1010 || h.Subsystem != 3 || h.DllCharacteristics != 0x8100 || h.SizeOfStackReserve != 8<<20 ||
		h.SizeOfStackCommit != 0x1000 || h.SizeOfHeapReserve != 0x100000 || h.SizeOfHeapCommit != 0x1000 || h.SizeOfHeaders != 1024 || h.SizeOfImage != 0x9000 || h.NumberOfRvaAndSizes != 16 {
		t.Errorf("the optional header is %+v", *h)
	}
	var sections []string
	for _, s := range f.Sections {
		if s.Offset%fileAlign != 0 || s.Size%fileAlign != 0 {
			t.Errorf("%s stands at %d with %d bytes", s.Name, s.Offset, s.Size)
		}
		sections = append(sections, fmt.Sprintf("%s %#x %d %d %#x", s.Name, s.VirtualAddress, s.VirtualSize, s.Size, s.Characteristics))
	}
	if want := []string{
		".text 0x1000 5000 5120 0x60000020", ".rdata 0x3000 8 512 0x40000040", ".data 0x4000 3 512 0xc0000040", ".bss 0x5000 10000 0 0xc0000080", ".idata 0x8000 " + fmt.Sprint(f.Sections[4].VirtualSize) + " 512 0xc0000040",
	}; !slices.Equal(sections, want) {
		t.Errorf("the sections are\n%s\nwant\n%s", strings.Join(sections, "\n"), strings.Join(want, "\n"))
	}
	for i, want := range [][]byte{img.Text, img.ROData, img.Data} {
		if got, err := f.Sections[i].Data(); err != nil || !bytes.HasPrefix(got, want) {
			t.Errorf("%s does not have its bytes (%v)", f.Sections[i].Name, err)
		}
	}
	var symbols []string
	for _, s := range f.Symbols {
		symbols = append(symbols, fmt.Sprintf("%s %d %d %d", s.Name, s.SectionNumber, s.Value, s.Type))
	}
	if want := []string{"start 1 16 32", "a_long_name 2 1 0", "v 3 2 0", "zeros 4 64 0"}; !slices.Equal(symbols, want) {
		t.Errorf("the symbols are %q", symbols)
	}

	names, err := f.ImportedSymbols()
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"CloseHandle:kernel32.dll", "ExitProcess:kernel32.dll", "WriteFile:kernel32.dll", "RtlMoveMemory:ntdll.dll", "WSAStartup:ws2_32.dll", "bind:ws2_32.dll"}; !slices.Equal(names, want) {
		t.Errorf("the functions of the libraries are %q", names)
	}
	// The word of each function has the place of its name until the system writes the address there.
	table, err := f.Sections[4].Data()
	if err != nil {
		t.Fatal(err)
	}
	layout := LayoutOf(img, peOptions)
	for i, lib := range img.Imports {
		for k, name := range lib.Names {
			at := layout.Import(img, i, k) - WindowsBase - uint64(f.Sections[4].VirtualAddress)
			word := binary.LittleEndian.Uint64(table[at:]) - uint64(f.Sections[4].VirtualAddress)
			if word%2 != 0 || !bytes.HasPrefix(table[word:], append(append([]byte{0, 0}, name...), 0)) {
				t.Errorf("the word of %s leads to %q", name, table[word:word+8])
			}
		}
	}
	if iat := h.DataDirectory[12]; iat.VirtualAddress != 0x8000 || iat.Size != 8*(4+2+3) {
		t.Errorf("the table of the addresses is %+v", iat)
	}
	if d := h.DataDirectory[1]; d.VirtualAddress != 0x8000+8*(4+2+3) || d.Size != 4*importEntrySize {
		t.Errorf("the table of the libraries is %+v", d)
	}
}

// TestWritePESections: what is empty is no section, which the system would refuse, and a base
// that the options name is the one of the file.
// covers native-windows: VR-3452
func TestWritePESections(t *testing.T) {
	img := &Image{Text: []byte{0xc3}, Data: []byte{1}, Symbols: []Symbol{{Name: "none", Section: ROData}, {Name: "one", Section: Data}}}
	opts := ExeOptions{Windows: true, Base: 0x200000}
	f, err := pe.NewFile(bytes.NewReader(peBytes(t, img, opts)))
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Sections) != 2 || f.Sections[0].Name != ".text" || f.Sections[1].Name != ".data" {
		t.Errorf("the sections are %v", f.Sections)
	}
	if h := f.OptionalHeader.(*pe.OptionalHeader64); h.ImageBase != opts.Base || h.DataDirectory[1].Size != 0 || h.DataDirectory[12].Size != 0 {
		t.Errorf("the header is %+v", *h)
	}
	if f.Symbols[0].SectionNumber != -1 || f.Symbols[1].SectionNumber != 2 {
		t.Errorf("the symbols are %+v and %+v", f.Symbols[0], f.Symbols[1])
	}
	if got := LayoutOf(img, opts).Addr(Data, 1); got != opts.Base+uint64(f.Sections[1].VirtualAddress)+1 {
		t.Errorf("the address is %#x", got)
	}
}

// TestReadPE has what llvm-readobj reads in the executable.
// covers native-windows: VR-3452 VR-3453
func TestReadPE(t *testing.T) {
	tool, err := exec.LookPath("llvm-readobj")
	if err != nil {
		t.Skip(err)
	}
	name := filepath.Join(t.TempDir(), "program.exe")
	if err := os.WriteFile(name, peBytes(t, peImage(), peOptions), 0o755); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command(tool, "--file-headers", "--sections", "--symbols", "--coff-imports", name).CombinedOutput()
	if err != nil || bytes.Contains(out, []byte("warning")) {
		t.Fatalf("%v\n%s", err, out)
	}
	text := regexp.MustCompile(`\s+`).ReplaceAllString(string(out), " ")
	for _, want := range []string{
		"Format: COFF-x86-64", "Subsystem: IMAGE_SUBSYSTEM_WINDOWS_CUI (0x3)",
		"IMAGE_FILE_EXECUTABLE_IMAGE (0x2) IMAGE_FILE_LARGE_ADDRESS_AWARE (0x20) IMAGE_FILE_RELOCS_STRIPPED (0x1) ]",
		"IMAGE_DLL_CHARACTERISTICS_NX_COMPAT (0x100) IMAGE_DLL_CHARACTERISTICS_TERMINAL_SERVER_AWARE (0x8000) ]",
		"Import { Name: kernel32.dll ImportLookupTableRVA: 0x80", "Symbol: CloseHandle (0) Symbol: ExitProcess (0) Symbol: WriteFile (0) }",
		"Import { Name: ws2_32.dll", "Symbol: WSAStartup (0) Symbol: bind (0) }", "Name: a_long_name Value: 1 Section: .rdata (2)",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("llvm-readobj does not read %q in\n%s", want, out)
		}
	}
}

// TestPENumbers compares the numbers that the file says of the stack and of the heap with
// those of a file that the linker of MinGW wrote.
// covers native-windows: VR-3452
func TestPENumbers(t *testing.T) {
	linkCOFF(t, coffSample(), "long long twice(long long n) { return n; }\nint main(void) { return 0; }\n", func(t *testing.T, f *pe.File) {
		h := f.OptionalHeader.(*pe.OptionalHeader64)
		if h.SizeOfStackCommit != windowsStackCommit || h.SizeOfHeapReserve != windowsHeapReserve || h.SizeOfHeapCommit != windowsHeapCommit || h.Subsystem != ntSubsystemConsole {
			t.Errorf("the linker writes %+v", *h)
		}
	})
}

// TestWritePEDebug: what a debugger reads stands behind the other sections, each on a page
// of its own, with the addresses of the program in it; the rest of the file in memory is
// the one of a program without. llvm-dwarfdump finds nothing wrong with it.
// covers native-windows: VR-3456
func TestWritePEDebug(t *testing.T) {
	img := peImage()
	plain, err := pe.NewFile(bytes.NewReader(peBytes(t, img, peOptions)))
	if err != nil {
		t.Fatal(err)
	}
	img.Debug = debugProgram()
	data := peBytes(t, img, peOptions)
	f, err := pe.NewFile(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Sections) != 9 || len(plain.Sections) != 5 {
		t.Fatalf("%d sections, and %d without debug information", len(f.Sections), len(plain.Sections))
	}
	end := pages(uint64(plain.Sections[4].VirtualAddress + plain.Sections[4].VirtualSize))
	for i, s := range f.Sections {
		if i < 5 {
			was := plain.Sections[i]
			if s.Name != was.Name || s.VirtualAddress != was.VirtualAddress || s.VirtualSize != was.VirtualSize || s.Characteristics != was.Characteristics {
				t.Errorf("%s is %+v, and %+v without debug information", s.Name, s.SectionHeader, was.SectionHeader)
			}
			continue
		}
		if want := []string{".debug_abbrev", ".debug_info", ".debug_line", ".debug_frame"}[i-5]; s.Name != want || s.Characteristics != 0x42000040 {
			t.Errorf("%s with the flags %#x stands where %s does", s.Name, s.Characteristics, want)
		}
		if uint64(s.VirtualAddress) != end || s.VirtualSize == 0 || s.Size < s.VirtualSize {
			t.Errorf("%s is %+v, and the section in front of it ends at %#x", s.Name, s.SectionHeader, end)
		}
		end = pages(end + uint64(s.VirtualSize))
	}
	if h := f.OptionalHeader.(*pe.OptionalHeader64); uint64(h.SizeOfImage) != end {
		t.Errorf("the program has %#x bytes in memory, want %#x", h.SizeOfImage, end)
	}
	if want := map[string][3]uint64{"main.add": {WindowsBase + 0x1000, 5, 3}, "main.use": {WindowsBase + 0x1008, 55, 7}}; !maps.Equal(functionsOf(t, f), want) {
		t.Errorf("the functions are %#x, want %#x", functionsOf(t, f), want)
	}
	if !bytes.Equal(data, peBytes(t, img, peOptions)) {
		t.Error("two executables of the same image are not the same")
	}
	tool, err := exec.LookPath("llvm-dwarfdump")
	if err != nil {
		t.Skip(err)
	}
	name := filepath.Join(t.TempDir(), "program.exe")
	if err := os.WriteFile(name, data, 0o755); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command(tool, "--verify", name).CombinedOutput(); err != nil || bytes.Contains(out, []byte("warning")) {
		t.Errorf("%v\n%s", err, out)
	}
}

// TestWritePEError has a writer that fails.
func TestWritePEError(t *testing.T) {
	err := WritePE(failingWriter{}, peImage(), peOptions)
	appErr, ok := errors.FromError(err)
	if !ok {
		t.Fatalf("expected *errors.Error, got %T", err)
	}
	if !appErr.HasRoute("WritePE.ExeWriteFailed") {
		t.Errorf("unexpected failure path: %s", appErr.Route())
	}
}
