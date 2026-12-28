package native

import (
	"encoding/binary"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/asm"
	"github.com/rm4n0s/varemara/internal/cpu"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/obj"
)

// windowsExe are the options of an executable for Windows that starts at main_result.
var windowsExe = Options{Windows: true, Entry: "main_result", Exe: obj.ExeOptions{Windows: true}}

// importing returns the program of src, where a function with //vare:extern <library>_<name>
// is the function name of <library>.dll: the directive //vare:import needs the target.
func importing(t *testing.T, src string) *lower.Program {
	t.Helper()
	prog := lowered(t, src)
	for _, f := range prog.Funcs {
		if library, name, ok := strings.Cut(f.Extern, "_"); ok {
			f.Module, f.Extern = library+".dll", name
		}
	}
	return prog
}

// TestImports: the functions of the libraries of Windows in an executable: each is once in the
// table under its library, two libraries may have one with the same name, a call goes to the
// jump of its function, one that an assembly file has is not taken from the library, and an
// assembly file means the first one with a name.
// covers native-windows: VR-3453
func TestImports(t *testing.T) {
	prog := importing(t, `package main

//vare:extern user_Beep
func userBeep()

//vare:extern kernel_Sleep
func sleep()

//vare:extern kernel_Beep
func beep()

//vare:extern kernel_Sleep
func sleepToo()

//vare:extern kernel_Own
func own()

func result(i int) int {
	userBeep(); sleep(); beep(); sleepToo(); own()
	return i
}
`)
	opts := windowsExe
	img, err := Compile(prog, Objects{Program: []*asm.Object{assembled(t, "a.s", ".global Own\nOwn: ret\n.global other\nother: call Beep\n\tret\n")}}, opts)
	if err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprint(img.Imports); got != "[{kernel.dll [Beep Sleep]} {user.dll [Beep]}]" {
		t.Errorf("the table has %s", got)
	}
	layout := obj.LayoutOf(img, opts.Exe)
	at := map[uint64]string{} // what a call to the offset reaches
	for i, library := range img.Imports {
		for k, name := range library.Names {
			word := layout.Import(img, i, k)
			for off := 0; off+6 <= len(img.Text); off += 8 {
				jump := img.Text[off:]
				if jump[0] == 0xff && jump[1] == 0x25 && layout.Addr(obj.Text, uint64(off)+6)+uint64(int64(int32(binary.LittleEndian.Uint32(jump[2:])))) == word {
					at[uint64(off)] = library.Library + " " + name
				}
			}
		}
	}
	for _, s := range img.Symbols {
		if s.Name == "Own" {
			at[s.Offset] = "Own"
		}
	}
	if len(at) != 4 {
		t.Fatalf("the jumps are %v", at)
	}
	var calls []string
	for off := range img.Text[:len(img.Text)-5] {
		if img.Text[off] != 0xe8 {
			continue
		}
		if to := at[uint64(off)+5+uint64(int64(int32(binary.LittleEndian.Uint32(img.Text[off+1:]))))]; to != "" {
			calls = append(calls, to)
		}
	}
	if want := []string{"user.dll Beep", "kernel.dll Sleep", "kernel.dll Beep", "kernel.dll Sleep", "Own", "user.dll Beep"}; !slices.Equal(calls, want) {
		t.Errorf("the calls go to %q, want %q", calls, want)
	}
}

// TestWindowsExeErrors: what cannot be an executable for Windows.
// covers native-windows: VR-3452
func TestWindowsExeErrors(t *testing.T) {
	for name, tt := range map[string]struct {
		assembly, entry, route string
	}{
		"an address in 32 bits": {".data\n.long there\n.global there\nthere: .long 0\n", "main_result", "Compile->compile->linker.resolve.AddressTooLarge"},
		"no such name":          {".text\ncall nowhere\n", "main_result", "Compile->compile->linker.resolve.UndefinedSymbol"},
		"no such entry":         {".text\nret\n", "nowhere", "Compile->compile->linker.resolve.UndefinedSymbol"},
	} {
		opts := windowsExe
		opts.Entry = tt.entry
		_, err := Compile(lowered(t, "package main\n\nfunc result(i int) int { return i }\n"), Objects{Program: []*asm.Object{assembled(t, "a.s", tt.assembly)}}, opts)
		appErr, ok := errors.FromError(err)
		if !ok {
			t.Fatalf("%s: expected *errors.Error, got %T", name, err)
		}
		if !appErr.HasRoute(tt.route) {
			t.Errorf("%s: unexpected failure path: %s", name, appErr.Route())
		}
	}
}

// windowsStubs are the functions of kernel32.dll that the check of the processor calls, on
// Linux: they take their arguments as Windows does, and change every register that they may.
const windowsStubs = `
.text
.global GetStdHandle
GetStdHandle:
	mov eax, 13
	cmp ecx, -12
	je .change
	xor eax, eax
.change:
	mov ecx, -1
	mov edx, -1
	mov r8, -1
	mov r9, -1
	mov r10, -1
	mov r11, -1
	ret

.global WriteFile
WriteFile:
	push rsi
	push rdi
	mov eax, 1
	mov edi, 2
	mov rsi, rdx
	mov edx, r8d
	cmp ecx, 13                 // the handle, and no other thing to wait for
	jne .wrong
	cmp qword [rsp + 56], 0
	jne .wrong
	lea rax, [rsp + 8]          // two were pushed, and the address to return to
	test al, 15
	mov eax, 1
	jne .wrong
	syscall
	mov dword [r9], eax
.wrong:
	pop rdi
	pop rsi
	mov eax, 1
	mov ecx, -1
	mov edx, -1
	mov r8, -1
	mov r9, -1
	mov r10, -1
	mov r11, -1
	ret

.global ExitProcess
ExitProcess:
	mov edi, ecx
	mov eax, 231
	syscall
`

// TestWindowsCPU runs the start of a program for Windows that needs something of the
// processor (-cpu), with the functions of the system written for Linux.
// covers native-windows: VR-3454
func TestWindowsCPU(t *testing.T) {
	have, err := cpu.Host()
	if err != nil {
		t.Skip(err)
	}
	for _, tt := range []struct {
		name   string
		need   cpu.Features
		code   int
		stderr string
	}{
		{"needs what is there", have, 0, ""},
		{"needs what is not there", have | cpu.PMULL | cpu.SHA2, 2, "this program needs a processor with pmull, sha2\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			img := imageWith(t, asking(t), Objects{Runtime: []*asm.Object{assembled(t, "a.s", windowsStubs)}}, 1, Options{Windows: true, CPU: tt.need, NeedCPU: true})
			out, stderr, code := run(t, img)
			if code != tt.code || string(stderr) != tt.stderr {
				t.Fatalf("the program ended with %d and %q, want %d and %q", code, stderr, tt.code, tt.stderr)
			}
			if code == 0 && (len(out) != 8 || cpu.Features(binary.LittleEndian.Uint64(out)) != have) {
				t.Errorf("the program found %x, want %v", out, have)
			}
		})
	}
}
