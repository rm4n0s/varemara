package build

import (
	"bytes"
	"debug/dwarf"
	"debug/pe"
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
// covers: VR-3451 VR-3458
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
	for _, o := range []Options{{Sanitize: true}, {Threads: true}, {Stack: true}, {StackLimit: 1 << 16}, {Profile: "safety"}, {Flow: filepath.Join(t.TempDir(), "flow.json")}} {
		wantError(t, build(o), TagNotImplemented, "Build.NotImplemented")
	}
	// The validator reads files of Linux alone; the native backend is the one of the target without a flag too.
	for _, backend := range []string{"", BackendNative} {
		err := build(Options{Backend: backend, Checked: true})
		wantError(t, err, TagNotImplemented, "Build->Options.checkNativeWindows.NotImplemented")
		if want := "the checked mode of the native backend knows programs for Linux on amd64 only; build through C (-backend c), which is checked on every target"; !strings.Contains(err.Error(), want) {
			t.Errorf("the message is %q", err)
		}
	}
}

// TestImportLibrary: the name of the import library of a shared library, which -l finds, and what is wrong with a place
// for it that is taken: nothing is written then.
// covers c: VR-3439
func TestImportLibrary(t *testing.T) {
	for output, want := range map[string]string{
		"tally.dll": "libtally.dll.a", "out/tally.dll": "out/libtally.dll.a", "libtally.dll": "libtally.dll.a", "tally.bin": "libtally.bin.dll.a",
	} {
		if got := importLibraryOf(filepath.FromSlash(output)); got != filepath.FromSlash(want) {
			t.Errorf("the import library of %s is %s, want %s", output, got, want)
		}
	}
	mingw(t)
	dir, out := t.TempDir(), t.TempDir()
	write(t, dir, "main.vare", "package main\n\n//vare:export one\nfunc one() int32 { return 1 }\n")
	taken := filepath.Join(out, "libone.dll.a")
	if err := os.Mkdir(taken, 0o755); err != nil {
		t.Fatal(err)
	}
	_, err := Build(Options{Dir: dir, Output: filepath.Join(out, "one.dll"), Target: windowsTarget, Lib: LibShared})
	if meta := wantError(t, err, TagOutputWriteFailed, "Build.OutputWriteFailed"); meta["file"] != taken {
		t.Errorf("the metadata is %v", meta)
	}
	if entries, err := os.ReadDir(out); err != nil || len(entries) != 1 {
		t.Errorf("the build left %v, %v", entries, err)
	}
}

// TestWithoutTimes: the time, the user and the group of each file of an archive go, and the rest stays; an odd size has a
// byte behind it that belongs to no file.
// covers c: VR-3439
func TestWithoutTimes(t *testing.T) {
	head := func(when, who string, size int) string {
		return fmt.Sprintf("%-16s%-12s%-6s%-6s%-8s%-10d`\n", "a.o/", when, who, who, "644", size)
	}
	for _, tt := range []struct{ name, data, want, tag string }{
		{"archive", archiveMagic + head("1798071915", "1003", 3) + "abc\n" + head("1798071916", "1004", 2) + "de",
			archiveMagic + head("0", "0", 3) + "abc\n" + head("0", "0", 2) + "de", ""},
		{"another file", "MZ 1798071915", "MZ 1798071915", ""},
		{"broken", archiveMagic + strings.Repeat("x", archiveHead), "", TagImportLibraryBroken},
		{"nothing", "", "", TagOutputWriteFailed},
	} {
		t.Run(tt.name, func(t *testing.T) {
			name := filepath.Join(t.TempDir(), "libtally.dll.a")
			if tt.data != "" {
				if err := os.WriteFile(name, []byte(tt.data), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			err := withoutTimes(name)
			if tt.tag != "" {
				if meta := wantError(t, err, tt.tag, "withoutTimes."+tt.tag); meta["file"] != name {
					t.Errorf("the metadata is %v", meta)
				}
				return
			}
			if got, reading := os.ReadFile(name); err != nil || reading != nil || string(got) != tt.want {
				t.Errorf("%v, %v, %q, want %q", err, reading, got, tt.want)
			}
		})
	}
}

// TestProgramOutput has the names of programs without -o.
// covers c: VR-3449
func TestProgramOutput(t *testing.T) {
	for target, want := range map[string]string{windowsTarget: "app.exe", crossTarget: "app", "linux/amd64": "app", TargetFreestanding: "app"} {
		if got := ProgramOutput("app", target); got != want {
			t.Errorf("%s: %s, want %s", target, got, want)
		}
	}
}

// TestLinkWindows: the program has the name that was asked for, with an ending and without, and a place for it that is taken is an error.
// covers c: VR-3449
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
// covers c: VR-3449
func TestWindowsFlags(t *testing.T) {
	flags := []string{"-O2", "-pthread", "-g"}
	if got := strings.Join(windowsFlags(Compiler{Path: "/usr/bin/clang"}, flags), " "); got != "-O2 -g "+noErrnoMacro+" "+noAddressSection {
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
// covers c: VR-3448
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

// TestWindowsAssembly: an assembled file reaches the linkers of Windows as an object file of that system, with each section
// under its name there. internal/e2e.TestWindows runs such a file, and internal/obj has the tests of the format.
// covers: VR-3426
func TestWindowsAssembly(t *testing.T) {
	const text = ".global f\nf:\n\tcall g\n\tmov eax, dword [rel own + 4]\n\tret\n.rodata\n.align 8\ntable: .quad own + 4\n.data\nown: .long 1, 2\n.section .extra\n.byte 7\n.bss\n.zero 4\n.global room\nroom: .zero 12\n"
	file := source.NewSet().Add(&source.File{Name: "a_amd64.s", Content: []byte(text)})
	var diags source.Diagnostics
	object := asm.Assemble(file, &diags)
	if diags.Len() > 0 {
		t.Fatal(diags.List())
	}
	files, err := writeAssembly(t.TempDir(), []*asm.Object{object, object}, Target{System: systemWindows})
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 2 || files[0] == files[1] {
		t.Fatalf("the files are %v", files)
	}
	f, err := pe.Open(files[1])
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	var sections, symbols []string
	for _, s := range f.Sections {
		sections = append(sections, fmt.Sprintf("%s:%d:%d", s.Name, s.Size, len(s.Relocs)))
	}
	for _, s := range f.Symbols {
		symbols = append(symbols, fmt.Sprintf("%s:%d:%d:%d", s.Name, s.SectionNumber, s.Value, s.StorageClass))
	}
	if got := strings.Join(sections, " "); got != ".text:12:2 .rdata:8:1 .data:8:0 .extra:1:0 .bss:16:0" {
		t.Errorf("the sections are %s", got)
	}
	slices.Sort(symbols)
	if got := strings.Join(symbols, " "); got != "f:1:0:2 g:0:0:2 own:3:0:3 room:5:4:2 table:2:0:3" {
		t.Errorf("the symbols are %s", got)
	}
	_, err = writeAssembly(filepath.Join(t.TempDir(), "none"), []*asm.Object{object}, Target{System: systemWindows})
	wantError(t, err, obj.TagObjectWriteFailed, "writeAssembly->writeObjectFile->WriteFile->Output.create.ObjectWriteFailed")
}

// peSection returns the bytes of a section of the program.
func peSection(t *testing.T, f *pe.File, name string) []byte {
	t.Helper()
	data, err := f.Section(name).Data()
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// TestNativeWindows builds programs for Windows on a machine without any other tool: twice the same bytes, for the console, with
// the functions of the system and with room for the stack. One with C, and one for which -layer libc asks, needs a C compiler.
// covers native-windows: VR-3449 VR-3452 VR-3453 VR-3455 VR-3456
func TestNativeWindows(t *testing.T) {
	t.Setenv("PATH", "")
	t.Setenv("CC", "")
	debug := false
	build := func(dir, layer string) ([]byte, error) {
		output := filepath.Join(t.TempDir(), "app.exe")
		opts := Options{Dir: "../../testdata/" + dir, Output: output, Target: windowsTarget, Debug: debug, Keep: filepath.Join(t.TempDir(), "kept")}
		opts.Loader.Layer = layer
		res, err := Build(opts)
		if err != nil {
			return nil, err
		}
		if res.Diags.Len() > 0 {
			t.Fatalf("%s: %s", dir, diagnostics(t, res.Set, res.Diags))
		}
		symbols, err := os.ReadFile(filepath.Join(opts.Keep, "symbols.txt"))
		if err != nil || !strings.Contains(string(symbols), " "+windowsEntry+"\n") {
			t.Errorf("%s: -keep has %d bytes of symbols (%v)", dir, len(symbols), err)
		}
		data, err := os.ReadFile(output)
		if err != nil {
			t.Fatal(err)
		}
		return data, nil
	}
	for _, dir := range []string{"run/3.4-hello", "run/9.2-threads", "e2e/windows/asm"} {
		data, err := build(dir, "")
		if err != nil {
			t.Fatal(err)
		}
		if again, err := build(dir, ""); err != nil || !slices.Equal(again, data) {
			t.Errorf("%s: the second build has other bytes (%v)", dir, err)
		}
		f, err := pe.NewFile(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		if h := f.OptionalHeader.(*pe.OptionalHeader64); h.SizeOfStackReserve != windowsStack || h.Subsystem != 3 {
			t.Errorf("%s: %d bytes for the stack, the subsystem %d", dir, h.SizeOfStackReserve, h.Subsystem)
		}
		names, err := f.ImportedSymbols()
		if err != nil || !slices.Contains(names, "WriteFile:kernel32.dll") || !slices.Contains(names, "GetCommandLineW:kernel32.dll") {
			t.Errorf("%s: the functions of the system are %v (%v)", dir, names, err)
		}
		// The same with what a debugger reads: the program names its files, and its code is the same.
		debug = true
		with, err := build(dir, "")
		debug = false
		if err != nil {
			t.Fatal(err)
		}
		g, err := pe.NewFile(bytes.NewReader(with))
		if err != nil {
			t.Fatal(err)
		}
		if a, b := peSection(t, f, ".text"), peSection(t, g, ".text"); !bytes.Equal(a, b) {
			t.Errorf("%s: the code is other code with debug information", dir)
		}
		if f.Section(".debug_info") != nil {
			t.Errorf("%s: there is debug information that nobody asked for", dir)
		}
		if d, err := g.DWARF(); err != nil {
			t.Errorf("%s: %v", dir, err)
		} else if unit, err := d.Reader().Next(); err != nil || unit == nil || !strings.HasSuffix(fmt.Sprint(unit.Val(dwarf.AttrName)), "main.vare") {
			t.Errorf("%s: the unit is %v (%v)", dir, unit, err)
		}
	}
	for _, tt := range []struct{ dir, layer string }{{"run/49.2-c-parameters", ""}, {"run/3.4-hello", LayerLibc}} {
		_, err := build(tt.dir, tt.layer)
		wantError(t, err, TagCCNotFound, "Build->Options.compiler->Options.windowsCompiler.CCNotFound")
	}
}

// windowsStructs are the structs of the runtime that Windows reads or writes, as kernelStructs. With a ~ in front of its
// name one has another size than in C, since it ends with a name of any length or is only read up to a field.
var windowsStructs = []struct{ name, c, fields string }{
	{"filetime", "FILETIME", "low=dwLowDateTime high=dwHighDateTime"},
	{"systemInfo", "SYSTEM_INFO", "oemID=dwOemId pageSize=dwPageSize minimumApplicationAddress=lpMinimumApplicationAddress maximumApplicationAddress=lpMaximumApplicationAddress " +
		"activeProcessorMask=dwActiveProcessorMask numberOfProcessors=dwNumberOfProcessors processorType=dwProcessorType allocationGranularity=dwAllocationGranularity " +
		"processorLevel=wProcessorLevel processorRevision=wProcessorRevision"},
	{"SockaddrInet4", "struct sockaddr_in", "Family=sin_family Port=sin_port Addr=sin_addr Zero=sin_zero"},
	{"SockaddrInet6", "struct sockaddr_in6", "Family=sin6_family Port=sin6_port Flow=sin6_flowinfo Addr=sin6_addr Scope=sin6_scope_id"},
	{"SockaddrUnix", "struct sockaddr_un", "Family=sun_family Path=sun_path"},
	{"securityAttributes", "SECURITY_ATTRIBUTES", "length=nLength descriptor=lpSecurityDescriptor inherit=bInheritHandle"},
	{"Overlapped", "OVERLAPPED", "internal=Internal internalHigh=InternalHigh offset=Offset offsetHigh=OffsetHigh event=hEvent"},
	{"fileInformation", "BY_HANDLE_FILE_INFORMATION", "attributes=dwFileAttributes created=ftCreationTime accessed=ftLastAccessTime written=ftLastWriteTime " +
		"volume=dwVolumeSerialNumber sizeHigh=nFileSizeHigh sizeLow=nFileSizeLow links=nNumberOfLinks indexHigh=nFileIndexHigh indexLow=nFileIndexLow"},
	{"findData", "WIN32_FIND_DATAW", "attributes=dwFileAttributes created=ftCreationTime accessed=ftLastAccessTime written=ftLastWriteTime " +
		"sizeHigh=nFileSizeHigh sizeLow=nFileSizeLow tag=dwReserved0 reserved=dwReserved1 name=cFileName alternate=cAlternateFileName"},
	{"attributeTag", "FILE_ATTRIBUTE_TAG_INFO", "attributes=FileAttributes tag=ReparseTag"},
	{"basicInformation", "FILE_BASIC_INFO", "created=CreationTime accessed=LastAccessTime written=LastWriteTime changed=ChangeTime attributes=FileAttributes"},
	{"unicodeString", "UNICODE_STRING", "length=Length maximum=MaximumLength buffer=Buffer"},
	{"objectAttributes", "OBJECT_ATTRIBUTES", "length=Length root=RootDirectory name=ObjectName attributes=Attributes descriptor=SecurityDescriptor quality=SecurityQualityOfService"},
	{"ioStatus", "IO_STATUS_BLOCK", "status=Status information=Information"},
	{"startupInfo", "STARTUPINFOEXW", "size=StartupInfo.cb reserved=StartupInfo.lpReserved desktop=StartupInfo.lpDesktop title=StartupInfo.lpTitle x=StartupInfo.dwX y=StartupInfo.dwY " +
		"width=StartupInfo.dwXSize height=StartupInfo.dwYSize columns=StartupInfo.dwXCountChars rows=StartupInfo.dwYCountChars fill=StartupInfo.dwFillAttribute flags=StartupInfo.dwFlags " +
		"show=StartupInfo.wShowWindow reservedLen=StartupInfo.cbReserved2 reserved2=StartupInfo.lpReserved2 streams=StartupInfo.hStdInput attributes=lpAttributeList"},
	{"processInformation", "PROCESS_INFORMATION", "process=hProcess thread=hThread pid=dwProcessId tid=dwThreadId"},
	{"wsaBuf", "WSABUF", "size=len data=buf"},
	{"wsaMsg", "WSAMSG", "name=name nameSize=namelen parts=lpBuffers count=dwBufferCount control=Control flags=dwFlags"},
	{"wsaPollFD", "WSAPOLLFD", "s=fd events=events revents=revents"},
	{"wsaSet", "fd_set", "count=fd_count sockets=fd_array"},
	{"adapterServer", "IP_ADAPTER_DNS_SERVER_ADDRESS", "length=Length reserved=Reserved next=Next addr=Address.lpSockaddr size=Address.iSockaddrLength"},
	{"renameInformation", "~FILE_RENAME_INFO", "flags=ReplaceIfExists root=RootDirectory length=FileNameLength name=FileName"},
	{"directoryEntry", "~FILE_FULL_DIR_INFO", "next=NextEntryOffset index=FileIndex created=CreationTime accessed=LastAccessTime written=LastWriteTime changed=ChangeTime " +
		"size=EndOfFile allocated=AllocationSize attributes=FileAttributes nameLength=FileNameLength tag=EaSize"},
	{"tokenPrivilege", "TOKEN_PRIVILEGES", "count=PrivilegeCount low=Privileges[0].Luid.LowPart high=Privileges[0].Luid.HighPart attributes=Privileges[0].Attributes"},
	{"adapterAddresses", "~IP_ADAPTER_ADDRESSES", "size=Length index=IfIndex next=Next name=AdapterName firstUnicast=FirstUnicastAddress firstAnycast=FirstAnycastAddress " +
		"firstMulticast=FirstMulticastAddress firstServer=FirstDnsServerAddress suffix=DnsSuffix description=Description friendlyName=FriendlyName physical=PhysicalAddress " +
		"physicalSize=PhysicalAddressLength flags=Flags mtu=Mtu kind=IfType status=OperStatus index6=Ipv6IfIndex zones=ZoneIndices firstPrefix=FirstPrefix transmitSpeed=TransmitLinkSpeed " +
		"receiveSpeed=ReceiveLinkSpeed firstWinsServer=FirstWinsServerAddress firstGateway=FirstGatewayAddress"},
}

// ownStructs are the structs of the files for Windows that Windows does not know, but for linkData: that is
// REPARSE_DATA_BUFFER, which is in a header for drivers.
var ownStructs = []string{"Iovec", "Msghdr", "PollFD", "Usage", "child", "direntHead", "ifreq", "linkData", "object", "restart", "utsname"}

// windowsConsts are the numbers of the layer for Windows whose names in its headers do not follow from their names there;
// the invented ones of consts_windows.vare have "".
var windowsConsts = map[string]string{
	"heapZeroMemory": "HEAP_ZERO_MEMORY", "memCommit": "MEM_COMMIT", "memReserve": "MEM_RESERVE", "memRelease": "MEM_RELEASE", "pageReadWrite": "PAGE_READWRITE",
	"forEver": "INFINITE",
	"ENOENT":  "ERROR_FILE_NOT_FOUND", "ENOTDIR": "ERROR_PATH_NOT_FOUND", "EACCES": "ERROR_ACCESS_DENIED", "EBADF": "ERROR_INVALID_HANDLE", "EPIPE": "ERROR_BROKEN_PIPE",
	"ENOTEMPTY": "ERROR_DIR_NOT_EMPTY", "EEXIST": "ERROR_ALREADY_EXISTS", "EAGAIN": "WSAEWOULDBLOCK",
	"applicationError": "1 << 29", // bit 29, which Windows leaves to programs
	"deleteAccess":     "DELETE", "fileBasicInfo": "FileBasicInfo", "fileEndOfFileInfo": "FileEndOfFileInfo", "fileAttributeTagInfo": "FileAttributeTagInfo",
	"statusFileIsADirectory": "(unsigned)STATUS_FILE_IS_A_DIRECTORY", "statusNotADirectory": "(unsigned)STATUS_NOT_A_DIRECTORY",
	"securityImpersonation":        "SecurityImpersonation",
	"fileAccessInformation":        "FileAccessInformation",
	"fileFullDirectoryInformation": "FileFullDirectoryInformation", "fileLinkInformation": "FileLinkInformation",
	"fileRenameInformation": "FileRenameInformation", "fileDispositionInformation": "FileDispositionInformation",
	"utf8Page":          "CP_UTF8",
	"accessSynchronize": "SYNCHRONIZE", "processQuery": "PROCESS_QUERY_INFORMATION", "waitObject0": "WAIT_OBJECT_0",
	"invalidParameter": "ERROR_INVALID_PARAMETER", "notEnoughMemory": "ERROR_NOT_ENOUGH_MEMORY",
	"extendedStartupInfo": "EXTENDED_STARTUPINFO_PRESENT", "useStdHandles": "STARTF_USESTDHANDLES", "attributeHandleList": "PROC_THREAD_ATTRIBUTE_HANDLE_LIST",
	"wsaFlagNoInherit": "WSA_FLAG_NO_HANDLE_INHERIT", "wsaFromProtocol": "FROM_PROTOCOL_INFO", "wsaNonblock": "(unsigned)FIONBIO",
	"wsaMessageSize": "WSAEMSGSIZE", "wsaShutDown": "WSAESHUTDOWN", "wsaExtension": "(unsigned)SIO_GET_EXTENSION_FUNCTION_POINTER",
	"wsaUDPConnReset": "(unsigned)SIO_UDP_CONNRESET", "wsaUDPNetReset": "(unsigned)SIO_UDP_NETRESET", "wsaTCPInitialRTO": "(unsigned)SIO_TCP_INITIAL_RTO",
	"noSynRetransmit": "TCP_INITIAL_RTO_NO_SYN_RETRANSMISSIONS", "unspecifiedRoundup": "TCP_INITIAL_RTO_UNSPECIFIED_RTT",
	"controlHead": "sizeof(WSACMSGHDR)",
}

// ownWindowsConsts are the numbers in lower case of the files for Windows that no header has under a name like theirs: those
// of this library, and a few that are in the headers for drivers alone (the later classes of NtSetInformationFile and their
// flags) or that the documentation gives and MinGW has not (GRND_, AT_FDCWD and MSG_NOSIGNAL are of Linux).
var ownWindowsConsts = []string{
	"atFdCwd", "blockHead", "dirBuffer", "direntHeadSize", "fewEntries", "fileDispositionDelete", "fileDispositionIgnoreReadonlyAttribute",
	"fileDispositionInformationEx", "fileDispositionPosixSemantics", "fileRenameInformationEx",
	"fileRenamePosixSemantics", "fileRenameReplaceIfExists", "grndInsecure", "grndNonblock", "invalidHandle", "leastEntry", "maxAlign", "mostDirent", "mostEntry", "msgNosignal", "maxPoll", "mostBytes", "mostSent",
	"consoleNote", "invalidSocket", "wsaVersion",
	// Varemara decides which signals to drop and when handlers stay installed.
	"profileStays", "signalDropped", "signalStays",
	"onDisk", "onSocket", "pathLimit", "profKnowsFrames", "shareAll", "signalNotifiable", "surr1", "surr2", "surr3", "ucAside", "ucFP", "ucPC", "ucSP", "unixStart",
}

// snakeCase returns the name of a constant as C writes it: fileShareRead is FILE_SHARE_READ.
func snakeCase(name string) string {
	var b strings.Builder
	for i, c := range name {
		if i > 0 && c >= 'A' && c <= 'Z' && (name[i-1] < 'A' || name[i-1] > 'Z') {
			b.WriteByte('_')
		}
		b.WriteRune(c)
	}
	return strings.ToUpper(b.String())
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
		// What a file for Windows has for itself has the name of the header in the way of Varemara.
		if inC == "" && name[0] >= 'a' && strings.Contains(set.File(c.Pos()).Name, "_windows") && !slices.Contains(ownWindowsConsts, name) {
			if inC = snakeCase(name); strings.HasPrefix(name, "status") {
				inC = "(unsigned)" + inC
			}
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
	for _, name := range scope.Names() {
		obj, ok := scope.Lookup(name).(*types.TypeName)
		if !ok || !strings.Contains(set.File(obj.Pos()).Name, "_windows") {
			continue
		}
		if _, isStruct := obj.Type().Underlying().(*types.Struct); isStruct && !slices.Contains(ownStructs, name) &&
			!slices.ContainsFunc(windowsStructs, func(s struct{ name, c, fields string }) bool { return s.name == name }) {
			t.Errorf("the struct %s is not compared with a header", name)
		}
	}
	for _, s := range windowsStructs {
		obj, _ := scope.Lookup(s.name).(*types.TypeName)
		if obj == nil {
			t.Errorf("the runtime has no struct %s", s.name)
			continue
		}
		layout := obj.Type().Underlying().(*types.Struct)
		offsets := types.Sizes64.Offsetsof(layout)
		inHeader := strings.TrimPrefix(s.c, "~")
		if inHeader == s.c {
			add("sizeof:"+s.name, fmt.Sprint(types.Sizes64.Sizeof(obj.Type())), "sizeof("+s.c+")")
		}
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
			add(s.name+"."+field, fmt.Sprint(offsets[i]), "offsetof("+inHeader+", "+inC+")")
		}
	}
	dir := t.TempDir()
	src := write(t, dir, "numbers.c", "#define _WIN32_WINNT 0x0A00\n#define WIN32_NO_STATUS\n#include <winsock2.h>\n#include <ws2tcpip.h>\n#include <mswsock.h>\n#include <mstcpip.h>\n#include <iphlpapi.h>\n#include <afunix.h>\n#include <windows.h>\n#include <winternl.h>\n#include <winioctl.h>\n#undef WIN32_NO_STATUS\n#include <ntstatus.h>\n#include <stddef.h>\n"+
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
// covers c: VR-3448
func TestWindowsJump(t *testing.T) {
	mingw(t)
	work := t.TempDir()
	keep := filepath.Join(work, "kept")
	res, err := Build(Options{Dir: "../../testdata/e2e/windows/layer", Output: filepath.Join(work, "layer.exe"), Backend: BackendC, Target: windowsTarget, Keep: keep, Release: true})
	if err != nil || res.Diags.Len() != 0 {
		t.Fatalf("err %v, diagnostics:\n%s", err, diagnostics(t, res.Set, res.Diags))
	}
	code := keptC(t, keep)
	want := "int32_t runtime_JumpSave(runtime_JumpBuf *buf) __asm__(\"vr_jump_save\") __attribute__((returns_twice));\n"
	if !strings.Contains(string(code), want) {
		t.Errorf("the C has no %q", want)
	}
}

// TestWindowsHeaderNames builds the tests of a package wint with a variable t, whose
// name in C would be wint_t: a type of MinGW's headers.
// covers c: VR-3449
func TestWindowsHeaderNames(t *testing.T) {
	mingw(t)
	dir := t.TempDir()
	for name, text := range map[string]string{
		"vare.mod":       "module wint\n",
		"wint.vare":      "package wint\n\nvar t = []int{1, 2, 3}\n\nfunc Next() int { t[0]++; return t[0] }\n",
		"wint_test.vare": "package wint\n\nimport \"testing\"\n\nfunc TestNext(t *testing.T) { t.Log(Next()) }\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o666); err != nil {
			t.Fatal(err)
		}
	}
	res, err := Build(Options{Dir: dir, Output: filepath.Join(t.TempDir(), "tests.exe"), Backend: BackendC, Target: windowsTarget, Test: true})
	if err != nil || res.Diags.Len() != 0 {
		t.Fatalf("err %v, diagnostics:\n%s", err, diagnostics(t, res.Set, res.Diags))
	}
}
