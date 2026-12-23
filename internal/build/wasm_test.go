package build

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestWasmCompiler: which C compiler a module is built with, with what, and what is
// wrong when there is none.
//
// covers c: VR-3372 VR-3373
func TestWasmCompiler(t *testing.T) {
	target := targetOf(TargetWasi, "")
	dir := t.TempDir()
	script := func(name, code string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte("#!/bin/sh\n"+code+"\n"), 0o700); err != nil {
			t.Fatal(err)
		}
		return path
	}
	// One that builds for wasm32 and has its linker, one without the linker, and one
	// for another processor.
	good := script("good", "case \"$*\" in *print-prog-name*) echo /llvm/wasm-ld;; esac")
	alone := script("alone", "case \"$*\" in *print-prog-name*) echo wasm-ld;; esac")
	other := script("other", "echo 'error: another processor' >&2; exit 1")

	// CC names a compiler for this machine.
	t.Setenv("CC", other)
	cc, err := (&Options{CC: good}).compiler(target)
	if err != nil || cc.Path != good || !cc.Module || !slices.Contains(cc.Args, "--target=wasm32") || !slices.Contains(cc.Args, "-nostdlib") {
		t.Errorf("the compiler is %+v, %v", cc, err)
	}
	if flags := ccFlags(cc, ModeRelease, false, false); slices.Contains(flags, "-pthread") {
		t.Errorf("a module has no threads: %v", flags)
	}

	hello := "../../testdata/run/3.4-hello"
	build := func(o Options) error {
		o.Dir, o.Output, o.Target = hello, filepath.Join(t.TempDir(), "app"), TargetWasi
		_, err := Build(o)
		return err
	}
	wantError(t, build(Options{CC: other}), TagWrongCompiler, "Build->Options.compiler->Options.wasmCompiler->Compiler.writesFor.WrongCompiler")
	wantError(t, build(Options{CC: filepath.Join(dir, "none")}), TagCCNotFound, "Options.wasmCompiler->FindCC.CCNotFound")
	for _, o := range []Options{{Sanitize: true}, {Threads: true}} {
		wantError(t, build(o), TagNotImplemented, "Build->Options.compiler->Options.wasmCompiler.NotImplemented")
	}
	wantError(t, build(Options{Checked: true}), TagNotImplemented, "Build.NotImplemented")
	t.Setenv("PATH", dir)
	meta := wantError(t, build(Options{CC: alone}), TagNoWasmLinker, "Build->Options.compiler->Options.wasmCompiler.NoWasmLinker")
	if meta["cc"] != alone {
		t.Errorf("the metadata is %v", meta)
	}
	// Without -cc it is clang, whatever CC names.
	clang := script("clang", "case \"$*\" in *print-prog-name*) echo /llvm/wasm-ld;; esac")
	if cc, err := (&Options{}).compiler(target); err != nil || cc.Path != clang {
		t.Errorf("without -cc the compiler is %+v, %v", cc, err)
	}
}

// TestWasmModule: what a module gets from its host and what it shows, and where its
// stack lies.
//
// covers c: VR-3372 VR-3360
func TestWasmModule(t *testing.T) {
	findWasmClang(t)
	if _, err := exec.LookPath(wasmLinker); err != nil {
		t.Skip("there is no wasm-ld on this machine")
	}
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("there is no node on this machine")
	}
	file := filepath.Join(t.TempDir(), "hello.wasm")
	res, err := Build(Options{Dir: "../../testdata/run/3.4-hello", Output: file, Target: TargetWasi, Release: true})
	if err != nil || res.Diags.Len() > 0 {
		t.Fatalf("%v, %d mistakes", err, res.Diags.Len())
	}
	const look = `const m = new WebAssembly.Module(require('node:fs').readFileSync(process.argv[1]));
for (const x of WebAssembly.Module.exports(m)) console.log(x.kind, x.name);
console.log(WebAssembly.Module.imports(m).map((x) => x.module + '.' + x.name).sort().join(' '));`
	out, err := exec.Command(node, "--eval", look, "--", file).CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if want := []string{"memory memory", "function _start"}; len(lines) != 3 || !slices.Equal(lines[:2], want) {
		t.Fatalf("the module shows\n%s\nwant %v and what it imports", out, want)
	}
	for _, name := range strings.Fields(lines[2]) {
		if !strings.HasPrefix(name, "wasi_snapshot_preview1.") {
			t.Errorf("the module wants %s, which is no function of WASI", name)
		}
	}
	for _, name := range []string{"fd_write", "proc_exit", "random_get"} {
		if !strings.Contains(lines[2], "."+name) {
			t.Errorf("the module does not want %s: %s", name, lines[2])
		}
	}
	// A program that writes one line opens no file.
	if strings.Contains(lines[2], "path_open") {
		t.Errorf("the module wants functions that it does not use: %s", lines[2])
	}
}
