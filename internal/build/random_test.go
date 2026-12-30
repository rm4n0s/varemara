package build

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/hosttest"
)

// TestFreestandingRandom: a program without an operating system that asks for
// random bytes supplies them itself. The one with its entry in assembly runs on
// Linux on x86-64, which the entry asks to end it.
func TestFreestandingRandom(t *testing.T) {
	const program = `
//vare:export
func kmain() int32 {
	var b [5]byte
	rand.Read(b[:])
	n, err := rand.Reader.Read(b[:2])
	if err != nil || n != 2 {
		return 1
	}
	return int32(b[0]) + 2*int32(b[1]) + 3*int32(b[4])
}
`
	const hook = `
var last byte

//vare:export vr_os_random
func random(p *byte, n uintptr) {
	for i := range n {
		last++
		*(*byte)(unsafe.Add(unsafe.Pointer(p), i)) = last
	}
}
`
	main := strings.Replace(freeHook, "main\n", "main\n\nimport (\n\t\"crypto/rand\"\n\t\"unsafe\"\n)\n", 1) + program
	entry := strings.Replace(entryAsm, "\tcall kmain\n", "\tcall vr_init\n\tcall kmain\n", 1)
	opts := Options{Backend: BackendNative, Target: TargetFreestanding, Entry: "_start", Base: 0x10000000}

	opts.Dir = asmProgram(t, map[string]string{"main.vare": main + hook, "entry_amd64.s": entry})
	opts.Output = filepath.Join(t.TempDir(), "kernel")
	res, err := Build(opts)
	if err != nil || res.Diags.Len() > 0 {
		t.Fatalf("%v\n%s", err, diagnostics(t, res.Set, res.Diags))
	}
	// 6 and 7 of the second call, 5 of the first.
	if !hosttest.RunsLinuxAMD64() {
		t.Log("the program with its entry is for Linux on x86-64, and is not run on this machine")
	} else if got := run(t, opts.Output); got != 6+2*7+3*5 {
		t.Errorf("the program ends with %d, want 35", got)
	}

	// The same with a start in C, which other machines run too, through C as well.
	runFree(t, asmProgram(t, map[string]string{"main.vare": main + hook}), `#include <stdint.h>
int32_t kmain(void);
void vr_init(void);
int main(void) {
	vr_init();
	return kmain();
}
`, nil, "", 6+2*7+3*5)

	main = strings.Replace(main, "\t\"unsafe\"\n", "", 1)
	opts.Dir = asmProgram(t, map[string]string{"main.vare": main, "entry_amd64.s": entry})
	res, err = Build(opts)
	if err != nil {
		t.Fatal(err)
	}
	want := "main.vare:1:9: freestanding: random bytes are asked for (crypto/rand) but vr_os_random is not supplied (SPEC §13.1)\n"
	if got := strings.ReplaceAll(diagnostics(t, res.Set, res.Diags), opts.Dir+"/", ""); got != want {
		t.Errorf("diagnostics:\n%swant:\n%s", got, want)
	}
}
