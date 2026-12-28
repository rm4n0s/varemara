package types

import (
	"strings"
	"testing"
)

// TestImportDirective checks "//vare:import <module> <name>" above a function
// (SPEC §14.6): for which targets it is, what it takes, and what it cannot
// stand above.
// covers: VR-3360 VR-3361 VR-3362 VR-3363
func TestImportDirective(t *testing.T) {
	tests := []struct {
		name, target, src string
		want              string // the diagnostic, which stands at the name of the function
		module, extern    string
	}{
		{"a library of Windows", "windows/amd64", "package p\n\n//vare:import kernel32.dll GetTickCount64\nfunc ticks() uint64\n", "", "kernel32.dll", "GetTickCount64"},
		{"a library with digits and points", "windows/amd64", "package p\n\n//vare:import api-ms-win-core-synch-l1-2-0.dll WakeByAddressAll\nfunc ticks(p *uint32)\n", "", "api-ms-win-core-synch-l1-2-0.dll", "WakeByAddressAll"},
		{"a module of WASI", "wasip1/wasm32", "package p\n\n//vare:import wasi_snapshot_preview1 fd_write\nfunc ticks(fd int32) int32\n", "", "wasi_snapshot_preview1", "fd_write"},
		{"a module of a web page", "js/wasm32", "package p\n\n//vare:import varemara now\nfunc ticks() float64\n", "", "varemara", "now"},
		{"another system", "linux/amd64", "package p\n\n//vare:import kernel32.dll GetTickCount64\nfunc ticks() uint64\n", "the function ticks has //vare:import, which is for a target of WebAssembly or of Windows: a function of C has //vare:extern (SPEC §14.6)", "", "ticks"},
		{"no target", "", "package p\n\n//vare:import varemara now\nfunc ticks() float64\n", "the function ticks has //vare:import, which is for a target of WebAssembly or of Windows: a function of C has //vare:extern (SPEC §14.6)", "", "ticks"},
		{"no module", "windows/amd64", "package p\n\n//vare:import GetTickCount64\nfunc ticks() uint64\n", "//vare:import takes a module and the name of the function in it; found 1 words", "", "ticks"},
		{"three words", "js/wasm32", "package p\n\n//vare:import varemara now then\nfunc ticks() uint64\n", "//vare:import takes a module and the name of the function in it; found 3 words", "", "ticks"},
		{"no library", "windows/amd64", "package p\n\n//vare:import kernel32 GetTickCount64\nfunc ticks() uint64\n", "//vare:import kernel32: a library of Windows has the name of its file, in small letters and with .dll, as in kernel32.dll", "", "ticks"},
		{"a capital letter", "windows/amd64", "package p\n\n//vare:import KERNEL32.dll GetTickCount64\nfunc ticks() uint64\n", "//vare:import KERNEL32.dll: a library of Windows has the name of its file, in small letters and with .dll, as in kernel32.dll", "", "ticks"},
		{"an ending alone", "windows/amd64", "package p\n\n//vare:import .dll GetTickCount64\nfunc ticks() uint64\n", "//vare:import .dll: a library of Windows has the name of its file, in small letters and with .dll, as in kernel32.dll", "", "ticks"},
		{"no name of C", "wasip1/wasm32", "package p\n\n//vare:import env a-b\nfunc ticks() uint64\n", "//vare:import env a-b: a-b is not a name of C", "", "ticks"},
		{"a body", "windows/amd64", "package p\n\n//vare:import kernel32.dll GetTickCount64\nfunc ticks() uint64 { return 1 }\n", "the function ticks has //vare:import and a body: a function of a module is written there, not here", "kernel32.dll", "GetTickCount64"},
		{"cant", "windows/amd64", "package p\n\n//vare:import kernel32.dll GetTickCount64\nfunc ticks() uint64 cant\n", "the //vare:import function ticks cannot fail: the function that calls it turns what the system reports into fail (SPEC §14.6)", "kernel32.dll", "GetTickCount64"},
		{"more arguments", "js/wasm32", "package p\n\n//vare:import varemara log\nfunc ticks(x ...int32)\n", "the //vare:import function ticks has a ... parameter: a function of a module has a fixed number of them (SPEC §14.6)", "varemara", "log"},
		{"a string", "js/wasm32", "package p\n\n//vare:import varemara log\nfunc ticks(s string)\n", "a parameter of the //vare:import function ticks has the type string: a function of C takes and returns only numbers and pointers (SPEC P23)", "varemara", "log"},
		{"two results", "windows/amd64", "package p\n\n//vare:import kernel32.dll GetTickCount64\nfunc ticks() (a, b int32)\n", "the //vare:import function ticks has 2 results: a function of C returns one value", "kernel32.dll", "GetTickCount64"},
		{"extern too", "windows/amd64", "package p\n\n//vare:import kernel32.dll GetTickCount64\n//vare:extern\nfunc ticks() uint64\n", "the function ticks has //vare:extern and //vare:import: it comes from one place", "", ""},
		{"export too", "windows/amd64", "package p\n\n//vare:import kernel32.dll GetTickCount64\n//vare:export\nfunc ticks() uint64\n", "the function ticks has //vare:import and //vare:export: it is written in one place", "kernel32.dll", "GetTickCount64"},
		{"a type parameter", "windows/amd64", "package p\n\n//vare:import kernel32.dll GetTickCount64\nfunc ticks[T any](x T)\n", "//vare:import is for a function without type parameters: a function of a module has one type", "", ""},
		{"a method", "windows/amd64", "package p\n\ntype T struct{}\n\n//vare:import kernel32.dll GetTickCount64\nfunc (T) ticks() uint64\n", "the method ticks cannot have //vare:import: a function of a module is no method", "", ""},
		{"init", "windows/amd64", "package p\n\n//vare:import kernel32.dll GetTickCount64\nfunc init() {}\n", "func init cannot have //vare:import", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, diags := checkConfig(t, &Config{Target: tt.target}, tt.src)
			got := ""
			for _, d := range diags {
				_, text, _ := strings.Cut(d, ": ")
				got += text
			}
			if got != tt.want {
				t.Errorf("diagnostics:\n%s\nwant:\n%s", strings.Join(diags, "\n"), tt.want)
			}
			fn, _ := res.Pkg.Scope().Lookup("ticks").(*Func)
			if fn == nil {
				return // a method, and init
			}
			if fn.Module() != tt.module || fn.Extern() != tt.extern {
				t.Errorf("the function is %q of %q, want %q of %q", fn.Extern(), fn.Module(), tt.extern, tt.module)
			}
		})
	}
}
