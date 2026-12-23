package cgen_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/cgen"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/types"
)

// TestHostFunctions: a function of the host of a module is declared with clang's
// attributes, and one that is an instruction of WebAssembly has its body in the C;
// strict C says which exception each is.
//
// covers c: VR-3380 VR-3362
func TestHostFunctions(t *testing.T) {
	const src = `package main

import "unsafe"

//vare:import wasi_snapshot_preview1 fd_close
func hostClose(fd int32) int32

//vare:extern vr_wasm_memory_grow
func memoryGrow(pages uintptr) uintptr

//vare:extern vr_wasm_memory_fill
func memoryFill(p unsafe.Pointer, c int32, n uintptr)

func use(p unsafe.Pointer) int32 {
	memoryFill(p, 0, memoryGrow(1))
	return hostClose(3)
}
`
	path := filepath.Join(t.TempDir(), "a.vare")
	if err := os.WriteFile(path, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, strict := range []bool{false, true} {
		code := generateFor(t, types.Config{Target: "wasip1/wasm32", Sizes: types.Sizes32}, path, false,
			cgen.Options{StrictC: strict, Module: true}, lower.Options{TypedSlices: strict, Sizes: types.Sizes32})
		note := ""
		if strict {
			note = " /* E-22 */"
		}
		for _, want := range []string{
			"\n__attribute__((import_module(\"wasi_snapshot_preview1\"), import_name(\"fd_close\"))) int32_t ",
			"\n__attribute__((unused)) static inline uint32_t ",
			"return (uint32_t)__builtin_wasm_memory_grow(0, ",
			"(void)__builtin_memset(",
		} {
			line := ""
			if at := strings.Index(code, want); at >= 0 {
				line, _, _ = strings.Cut(code[at+1:], "\n")
			}
			if line == "" || !strings.HasSuffix(line, note) || !strict && strings.Contains(line, "E-22") {
				t.Errorf("strict %t: the line of %q is %q", strict, want, line)
			}
		}
		if t.Failed() {
			t.Log(code[strings.Index(code, "/* Functions. */"):])
		}
	}
}

// TestModuleShapes: what the checked mode writes for a module besides what it writes for
// every program is what SHAPES-c.md says: the text behind the head, and a declaration for
// each function of the host and for each instruction.
//
// covers c: VR-3395
func TestModuleShapes(t *testing.T) {
	const src = `package main

import "unsafe"

//vare:import varemara write
func put(fd int32, p *byte, n int32)

//vare:extern vr_wasm_memory_grow
func longer(n uint32) uint32

//vare:extern vr_wasm_memory_copy
func move(dst, src unsafe.Pointer, n uint32)

//vare:extern vr_wasm_memory_fill
func fill(p unsafe.Pointer, c int32, n uint32)

func use(p *byte) {
	put(1, p, 1)
	move(unsafe.Pointer(p), unsafe.Pointer(p), longer(1))
	fill(unsafe.Pointer(p), 0, 1)
}
`
	document, err := os.ReadFile(shapesDocument)
	if err != nil {
		t.Fatal(err)
	}
	fenced := func(word string) (list []string) {
		for _, part := range strings.Split(string(document), "```"+word+"\n")[1:] {
			block, _, _ := strings.Cut(part, "```")
			list = append(list, block)
		}
		return list
	}
	path := filepath.Join(t.TempDir(), "a.vare")
	if err := os.WriteFile(path, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	code := generateFor(t, types.Config{Target: "wasip1/wasm32", Sizes: types.Sizes32}, path, false,
		cgen.Options{StrictC: true, Checked: true, Module: true}, lower.Options{TypedSlices: true, Sizes: types.Sizes32})
	if head := fenced("c-module"); len(head) != 1 || !strings.HasPrefix(code, cgen.CheckedHead()+head[0]) {
		t.Errorf("the file does not start with the head and the block c-module of %s", shapesDocument)
	}
	have := strings.ReplaceAll(strings.ReplaceAll(code, "main_longer", "grow"), "main_", "") // grow is a word of the language
	functions := 0
	for _, block := range fenced("c-host") {
		for _, part := range strings.Split("\n"+block, "\nfunc ")[1:] {
			functions++
			line, want, _ := strings.Cut(part, "\n")
			want = strings.ReplaceAll(want, "main_", "")
			if !strings.Contains(have, "\n"+strings.TrimSuffix(want, "\n")+"\n") {
				t.Errorf("%s: the checked mode does not write\n%s", line, want)
			}
		}
	}
	if functions != 4 {
		t.Errorf("the document has %d functions in the blocks c-host", functions)
	}
	if t.Failed() {
		t.Log(strings.TrimPrefix(code, cgen.CheckedHead()))
	}
}

// TestLibraryFunctionsOfWindows: in a program for Windows a function with //vare:import is an
// ordinary function of C, without the attributes of a module, and the one that ends the
// program does not come back.
func TestLibraryFunctionsOfWindows(t *testing.T) {
	const src = `package main

//vare:import kernel32.dll GetLastError
func lastError() uint32

//vare:import kernel32.dll ExitProcess
func exitProcess(code uint32)

func use() { exitProcess(lastError()) }
`
	path := filepath.Join(t.TempDir(), "a.vare")
	if err := os.WriteFile(path, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, strict := range []bool{false, true} {
		code := generateFor(t, types.Config{Target: "windows/amd64"}, path, false, cgen.Options{StrictC: strict}, lower.Options{TypedSlices: strict})
		if !strings.Contains(code, "GetLastError") || strings.Contains(code, "import_module") || strict && !strings.Contains(code, "_Noreturn void main_use(") {
			t.Errorf("strict %t:\n%s", strict, code[strings.Index(code, "/* Functions. */"):])
		}
	}
}
