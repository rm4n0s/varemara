package cgen_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/cgen"
	"github.com/rm4n0s/varemara/internal/lower"
)

// TestLinkName: a function of C with a "$" in its name (SPEC §14.1) is declared
// with that name for the linker in every kind of C. In strict C, where any other
// function has its own name, it has one that nothing of the program can have:
// one for all its declarations, and another one than a function whose name has
// a "_" there.
func TestLinkName(t *testing.T) {
	const src = `package main

//vare:extern a$b
func one(x int32) int32

//vare:extern a$b
func again(x int32) int32

//vare:extern a_b
func other(x int32) int32

//vare:extern a_b$
//vare:variadic 1
func last(x int32, y int64) int32

//vare:export run
func run(vr_c1_a_b int32) int32 { return one(vr_c1_a_b) + again(2) + other(3) + last(4, 5) }
`
	path := filepath.Join(t.TempDir(), "a.vare")
	if err := os.WriteFile(path, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	strict := []string{
		"\nint32_t vr_c1_a_b(int32_t x) __asm__(\"_a$b\"); /* E-22 */\n",
		"\nint32_t a_b(int32_t x);\n",
		"\nint32_t vr_c2_a_b_(int32_t x, ...) __asm__(\"_a_b$\"); /* E-22 */\n",
		"vr_c1_a_b(n_vr_c1_a_b)",
		"vr_c1_a_b((int32_t)2)",
	}
	for _, tt := range []struct {
		strict, checked bool
		want            []string
	}{
		{false, false, []string{
			"\nint32_t main_one(int32_t x) __asm__(\"_a$b\");\n",
			"\nint32_t main_again(int32_t x) __asm__(\"_a$b\");\n",
			"\nint32_t main_other(int32_t x) __asm__(\"_a_b\");\n",
			"\nint32_t main_last(int32_t x, ...) __asm__(\"_a_b$\");\n",
		}},
		{true, false, strict},
		{true, true, strict},
	} {
		code := generateAs(t, path, false, cgen.Options{StrictC: tt.strict, Checked: tt.checked, SymbolPrefix: "_"}, lower.Options{TypedSlices: tt.strict, NoSIMD: tt.checked})
		for _, want := range tt.want {
			if strings.Count(code, want) != 1 {
				t.Errorf("strict %v, checked %v: the C has %d times %q, want 1", tt.strict, tt.checked, strings.Count(code, want), want)
			}
		}
		if t.Failed() {
			t.Log(code[strings.Index(code, "/* Functions. */"):])
		}
	}
}

// TestLinkNameDirectory reads the first name of a directory with the functions
// that macOS has for an Intel processor under names with a "$" alone: the
// functions without it fill in the struct of old programs, where the name
// stands elsewhere.
func TestLinkNameDirectory(t *testing.T) {
	if !runsIntel(t) {
		t.Skip("no Mac with Apple's processor that runs programs for the one of Intel")
	}
	const vare = `package main

import "unsafe"

//vare:extern
//vare:variadic 2
func open(path *byte, flags int32) int32

//vare:extern fdopendir$INODE64
func fdopendir(fd int32) unsafe.Pointer

//vare:extern readdir$INODE64
func readdir(dir unsafe.Pointer) unsafe.Pointer

//vare:export first
func first(path *byte) unsafe.Pointer { return readdir(fdopendir(open(path, 0))) }
`
	const mainC = `#include <dirent.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
_Noreturn void vr_panic(void);
_Noreturn void vr_panic(void) { abort(); } /* the runtime, which is not here */
void *first(uint8_t *path);
int main(void) {
    struct dirent *entry = first((uint8_t *)"/");
    printf("%s %d\n", entry->d_name, entry->d_namlen);
    return 0;
}
`
	runWithC(t, vare, mainC, [][]string{{"-O0", "-arch", "x86_64"}, {"-O2", "-arch", "x86_64"}}, ". 1\n")
}
