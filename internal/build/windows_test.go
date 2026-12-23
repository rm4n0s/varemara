package build

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/asm"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/obj"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/types"
)

// mingw returns the gcc of MinGW, and skips the test without it.
func mingw(t *testing.T) Compiler {
	t.Helper()
	cc, err := (&Options{}).windowsCompiler("")
	if err != nil {
		t.Skip(err)
	}
	return cc
}

// TestWindowsCompiler: which C compiler a build for Windows calls, and what is wrong with another one.
// covers c: VR-3423
func TestWindowsCompiler(t *testing.T) {
	if hostTarget() == windowsTarget {
		t.Skip("this machine is the target")
	}
	mingw(t)
	target := targetOf(windowsTarget, "")
	t.Setenv("CC", "false") // it is one for this machine
	cc, err := (&Options{Sysroot: "/win"}).compiler(target)
	if err != nil || filepath.Base(cc.Path) != mingwCC || !slices.Equal(cc.Args, []string{"--sysroot=/win"}) {
		t.Errorf("the compiler is %v, %v", cc, err)
	}
	if _, err := exec.LookPath("clang"); err == nil {
		if cc, err = (&Options{CC: "clang"}).compiler(target); err != nil || !slices.Equal(cc.Args, []string{"--target=x86_64-w64-mingw32"}) {
			t.Errorf("clang is %v, %v", cc, err)
		}
	}
	build := func(o Options) error {
		o.Dir, o.Output, o.Target = "../../testdata/run/3.4-hello", filepath.Join(t.TempDir(), "app"), windowsTarget
		_, err := Build(o)
		return err
	}
	if _, err := exec.LookPath("gcc"); err == nil {
		wantError(t, build(Options{CC: "gcc"}), TagWrongCompiler, "Build->Options.compiler->Options.windowsCompiler->Compiler.writesFor.WrongCompiler")
	}
	wantError(t, build(Options{CC: "no-such-gcc"}), TagCCNotFound, "Build->Options.compiler->Options.windowsCompiler.CCNotFound")
	for _, o := range []Options{{Sanitize: true}, {Threads: true}, {Backend: BackendNative}, {Stack: true}, {StackLimit: 1 << 16}, {Profile: "safety"}} {
		wantError(t, build(o), TagNotImplemented, "Build.NotImplemented")
	}
}

// TestProgramOutput has the names of programs without -o.
// covers c: VR-3423
func TestProgramOutput(t *testing.T) {
	for target, want := range map[string]string{windowsTarget: "app.exe", crossTarget: "app", "linux/amd64": "app", TargetFreestanding: "app"} {
		if got := ProgramOutput("app", target); got != want {
			t.Errorf("%s: %s, want %s", target, got, want)
		}
	}
}

// TestLinkWindows: the program has the name that was asked for, with an ending and without, and a place for it that is taken is an error.
// covers c: VR-3423
func TestLinkWindows(t *testing.T) {
	cc := mingw(t)
	dir := t.TempDir()
	src := write(t, dir, "a.c", "int main(void) { return 0; }\n")
	for _, name := range []string{"app", "app.exe", "app.bin", "v1.2"} {
		if err := linkWindows(t.Context(), dir, cc, nil, []string{src}, filepath.Join(dir, name)); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil || !strings.HasPrefix(string(data), "MZ") {
			t.Errorf("%s: %d bytes, %v", name, len(data), err)
		}
	}
	names, _ := filepath.Glob(filepath.Join(dir, "*.exe"))
	if len(names) != 1 {
		t.Errorf("the programs with .exe are %v", names)
	}
	taken := filepath.Join(dir, "taken")
	if err := os.MkdirAll(filepath.Join(taken, "x"), 0o755); err != nil {
		t.Fatal(err)
	}
	meta := wantError(t, linkWindows(t.Context(), dir, cc, nil, []string{src}, taken), TagOutputWriteFailed, "linkWindows.OutputWriteFailed")
	if meta["file"] != taken {
		t.Errorf("the metadata is %v", meta)
	}
}

// TestLinkWindowsDirectory: the C compiler for Windows writes its temporary files into the work directory too.
func TestLinkWindowsDirectory(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "cc")
	if err := os.WriteFile(script, []byte("#!/bin/sh\nprintf %s \"$TMPDIR\" > told\nwhile [ $# -gt 1 ]; do [ \"$1\" = -o ] && echo made > \"$2\"; shift; done\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := linkWindows(t.Context(), dir, Compiler{Path: script}, nil, []string{"a.c"}, filepath.Join(dir, "a.exe")); err != nil {
		t.Fatal(err)
	}
	if told, err := os.ReadFile(filepath.Join(dir, "told")); err != nil || string(told) != dir {
		t.Errorf("TMPDIR is %q, want %q (%v)", told, dir, err)
	}
}

// TestWindowsFlags: the flags of the C compilers of Unix that Windows has not go, and the ones that MinGW needs come.
// covers c: VR-3423
func TestWindowsFlags(t *testing.T) {
	flags := []string{"-O2", "-pthread", "-g"}
	if got := strings.Join(windowsFlags(Compiler{Path: "/usr/bin/clang"}, flags), " "); got != "-O2 -g "+noErrnoMacro {
		t.Errorf("for clang: %s", got)
	}
	cc := mingw(t)
	want := "-O2 -g " + noErrnoMacro
	if takesFlag(cc, unalignedVectors) {
		want += " " + unalignedVectors
	}
	if got := strings.Join(windowsFlags(cc, flags), " "); got != want || strings.Join(flags, " ") != "-O2 -pthread -g" {
		t.Errorf("for gcc: %s, want %s", got, want)
	}
}

// TestImportFlags: what MinGW links for the functions with //vare:import.
// covers c: VR-3422
func TestImportFlags(t *testing.T) {
	prog := &lower.Program{Funcs: []*lower.Func{
		{Symbol: "a", Extern: "Sleep", Module: "kernel32.dll"}, {Symbol: "b", Extern: "WaitOnAddress", Module: "api-ms-win-core-synch-l1-2-0.dll"},
		{Symbol: "c", Extern: "vr_jump"}, {Symbol: "d", Extern: "PlaySoundW", Module: "winmm.dll"}, {Symbol: "e", Extern: "CloseHandle", Module: "kernel32.dll"}, {Symbol: "f"},
	}}
	if got := strings.Join(importFlags(prog), " "); got != "-lkernel32 -lsynchronization -lwinmm" {
		t.Errorf("the flags are %s", got)
	}
	// Every library of the table is one that MinGW has.
	cc := mingw(t)
	src := write(t, t.TempDir(), "a.c", "int main(void) { return 0; }\n")
	for library, flag := range importLibraries {
		if out, err := cc.command("-o", filepath.Join(t.TempDir(), "a.exe"), src, flag).CombinedOutput(); err != nil {
			t.Errorf("%s: MinGW has no %s: %s", library, flag, out)
		}
	}
}

// TestAssemblyText has the text of an assembled file for the compilers of Windows: each section under its name there,
// the labels where they stand, and the addresses as expressions. internal/e2e.TestWindows runs such a file.
// covers c: VR-3426
func TestAssemblyText(t *testing.T) {
	const text = ".global f\nf:\n\tcall g\n\tmov eax, dword [rel own + 4]\n\tret\n.rodata\n.align 8\ntable: .quad own + 4\n.data\nown: .long 1, 2\n.section .extra\n.byte 7\n.bss\n.zero 4\n.global room\nroom: .zero 12\n"
	file := source.NewSet().Add(&source.File{Name: "a_amd64.s", Content: []byte(text)})
	var diags source.Diagnostics
	object := asm.Assemble(file, &diags)
	if diags.Len() > 0 {
		t.Fatal(diags.List())
	}
	got := assemblyText(object)
	const want = `.globl f
.globl room
.text
f:
.byte 232
.long g-4 - .
.byte 139
.byte 5
.long vr_l_2+0 - .
.byte 195
.section .rdata,"dr"
.balign 8
vr_l_1:
.quad vr_l_2+4
.data
vr_l_2:
.byte 1
.byte 0
.byte 0
.byte 0
.byte 2
.byte 0
.byte 0
.byte 0
.section .extra,"dw"
.byte 7
.bss
.zero 4
room:
.zero 12
`
	if got != want {
		t.Errorf("the text is\n%s", got)
	}
	for _, name := range []string{"", "clang"} {
		cc, err := (&Options{CC: name}).windowsCompiler("")
		if err != nil {
			t.Skip(err)
		}
		dir := t.TempDir()
		files, err := writeAssemblyText(dir, []*asm.Object{object, object})
		if err != nil {
			t.Fatal(err)
		}
		if len(files) != 2 || files[0] == files[1] {
			t.Fatalf("the files are %v", files)
		}
		if out, err := cc.command("-c", "-o", filepath.Join(dir, "a.o"), files[0]).CombinedOutput(); err != nil {
			t.Errorf("%s: %v\n%s", cc.Path, err, out)
		}
	}
	_, err := writeAssemblyText(filepath.Join(t.TempDir(), "none"), []*asm.Object{object})
	wantError(t, err, obj.TagObjectWriteFailed, "writeAssemblyText.ObjectWriteFailed")
}

// windowsStructs are the structs of the runtime that Windows reads or writes, as kernelStructs.
var windowsStructs = []struct{ name, c, fields string }{
	{"filetime", "FILETIME", "low=dwLowDateTime high=dwHighDateTime"},
	{"systemInfo", "SYSTEM_INFO", "oemID=dwOemId pageSize=dwPageSize minimumApplicationAddress=lpMinimumApplicationAddress maximumApplicationAddress=lpMaximumApplicationAddress " +
		"activeProcessorMask=dwActiveProcessorMask numberOfProcessors=dwNumberOfProcessors processorType=dwProcessorType allocationGranularity=dwAllocationGranularity " +
		"processorLevel=wProcessorLevel processorRevision=wProcessorRevision"},
	{"SockaddrInet4", "struct sockaddr_in", "Family=sin_family Port=sin_port Addr=sin_addr Zero=sin_zero"},
	{"SockaddrInet6", "struct sockaddr_in6", "Family=sin6_family Port=sin6_port Flow=sin6_flowinfo Addr=sin6_addr Scope=sin6_scope_id"},
	{"SockaddrUnix", "struct sockaddr_un", "Family=sun_family Path=sun_path"},
}

// windowsConsts are the numbers of the layer for Windows whose names in its headers do not follow from their names there;
// the invented ones of consts_windows.vare have "".
var windowsConsts = map[string]string{
	"heapZeroMemory": "HEAP_ZERO_MEMORY", "memCommit": "MEM_COMMIT", "memReserve": "MEM_RESERVE", "memRelease": "MEM_RELEASE", "pageReadWrite": "PAGE_READWRITE",
	"forEver": "INFINITE",
	"ENOENT":  "ERROR_FILE_NOT_FOUND", "ENOTDIR": "ERROR_PATH_NOT_FOUND", "EACCES": "ERROR_ACCESS_DENIED", "EBADF": "ERROR_INVALID_HANDLE", "EPIPE": "ERROR_BROKEN_PIPE",
	"ENOTEMPTY": "ERROR_DIR_NOT_EMPTY", "EEXIST": "ERROR_ALREADY_EXISTS", "EAGAIN": "WSAEWOULDBLOCK",
	"applicationError": "1 << 29", // bit 29, which Windows leaves to programs
}

// TestWindowsNumbers compares what the runtime knows of Windows with the headers of MinGW: the size of each struct and
// the place of each field, the numbers of sockets and of errors, and the numbers of the calls of the layer.
// covers c: VR-3427
func TestWindowsNumbers(t *testing.T) {
	cc := mingw(t)
	set := source.NewSet()
	var diags source.Diagnostics
	pkgs, err := (&Config{Target: windowsTarget}).LoadProgram("../../testdata/run/3.4-hello", set, &diags)
	if err != nil || diags.Len() > 0 {
		t.Fatalf("%v\n%s", err, diagnostics(t, set, &diags))
	}
	scope := pkgs[slices.IndexFunc(pkgs, func(p *Package) bool { return p.Path == lower.RuntimePath })].Result.Pkg.Scope()
	want := map[string]string{}
	var body strings.Builder
	add := func(name, value, c string) {
		want[name] = value
		fmt.Fprintf(&body, "_Static_assert((long long)(%s) == %s, \"%s is %s in the runtime\");\n", c, value, name, value)
	}
	for _, name := range scope.Names() {
		c, ok := scope.Lookup(name).(*types.Const)
		if !ok {
			continue
		}
		inC := windowsConsts[name]
		// The errors of sockets, and what sockets are asked for.
		for _, prefix := range []string{"AF_", "SOCK_", "IPPROTO_", "SOL_", "SO_", "IP_", "IPV6_", "TCP_", "SOMAXCONN", "MSG_TRUNC", "MSG_CTRUNC"} {
			if strings.HasPrefix(name, prefix) {
				inC = name
			}
		}
		if strings.HasPrefix(name, "SHUT_") {
			inC = map[string]string{"SHUT_RD": "SD_RECEIVE", "SHUT_WR": "SD_SEND", "SHUT_RDWR": "SD_BOTH"}[name]
		}
		if strings.HasPrefix(name, "POLL") && name != "POLLRDHUP" {
			inC = name
		}
		if value := c.Val().ExactString(); inC == "" && len(value) == 5 && strings.HasPrefix(value, "10") && name[0] == 'E' {
			inC = "WSA" + name
		}
		if inC != "" {
			add(name, c.Val().ExactString(), inC)
		}
	}
	for name := range windowsConsts {
		if want[name] == "" {
			t.Errorf("the runtime has no constant %s", name)
		}
	}
	if len(want) < 70 {
		t.Errorf("%d numbers: the test does not find them", len(want))
	}
	for _, s := range windowsStructs {
		obj, _ := scope.Lookup(s.name).(*types.TypeName)
		if obj == nil {
			t.Errorf("the runtime has no struct %s", s.name)
			continue
		}
		layout := obj.Type().Underlying().(*types.Struct)
		offsets := types.Sizes64.Offsetsof(layout)
		add("sizeof:"+s.name, fmt.Sprint(types.Sizes64.Sizeof(obj.Type())), "sizeof("+s.c+")")
		fields := strings.Fields(s.fields)
		if len(fields) != layout.NumFields() {
			t.Errorf("%s has %d fields, and the test names %d", s.name, layout.NumFields(), len(fields))
			continue
		}
		for i, pair := range fields {
			field, inC, _ := strings.Cut(pair, "=")
			if layout.Field(i).Name() != field {
				t.Errorf("the field %d of %s is %s, want %s", i, s.name, layout.Field(i).Name(), field)
			}
			add(s.name+"."+field, fmt.Sprint(offsets[i]), "offsetof("+s.c+", "+inC+")")
		}
	}
	dir := t.TempDir()
	src := write(t, dir, "numbers.c", "#define _WIN32_WINNT 0x0A00\n#include <winsock2.h>\n#include <ws2tcpip.h>\n#include <afunix.h>\n#include <windows.h>\n#include <stddef.h>\n"+
		"#ifndef TCP_KEEPINTVL\n#define TCP_KEEPINTVL 17\n#endif\n#ifndef MSG_TRUNC // of <ws2def.h>, which MinGW has without them\n#define MSG_TRUNC 0x0100\n#define MSG_CTRUNC 0x0200\n#endif\n"+body.String())
	if out, err := cc.command("-c", "-o", filepath.Join(dir, "numbers.o"), src).CombinedOutput(); err != nil {
		t.Errorf("%v\n%s", err, out)
	}
	// A number that is another one is found.
	src = write(t, dir, "wrong.c", "#include <windows.h>\n_Static_assert((long long)(INFINITE) == 1, \"x\");\n")
	if err := cc.command("-c", "-o", filepath.Join(dir, "wrong.o"), src).Run(); err == nil {
		t.Error("the compiler does not say that a number is wrong")
	}
}

// TestWindowsJump asks for the C of a program for Windows that notes a place to jump
// back to: the function that does it is said to return twice, or the C compiler of an
// optimized build may take a value from where the second return does not find it.
// covers c: VR-3422
func TestWindowsJump(t *testing.T) {
	mingw(t)
	work := t.TempDir()
	keep := filepath.Join(work, "kept")
	res, err := Build(Options{Dir: "../../testdata/e2e/windows/layer", Output: filepath.Join(work, "layer.exe"), Backend: BackendC, Target: windowsTarget, Keep: keep})
	if err != nil || res.Diags.Len() != 0 {
		t.Fatalf("err %v, diagnostics:\n%s", err, diagnostics(t, res.Set, res.Diags))
	}
	code, err := os.ReadFile(filepath.Join(keep, "program.c"))
	if err != nil {
		t.Fatal(err)
	}
	want := "int32_t runtime_JumpSave(runtime_JumpBuf *buf) __asm__(\"vr_jump_save\") __attribute__((returns_twice));\n"
	if !strings.Contains(string(code), want) {
		t.Errorf("the C has no %q", want)
	}
}
