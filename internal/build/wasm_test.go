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
	for _, checked := range []bool{false, true} {
		wantError(t, build(Options{Backend: BackendNative, Checked: checked, Validator: validatorOf(t, saysShown), Version: testVersion}), TagNotImplemented, "Build.NotImplemented")
	}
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

// TestWasmExports: a program shows its functions with //vare:export beside _start, for
// either host, and the build for a page leaves varemara.js beside the module.
//
// covers c: VR-3387 VR-3392
func TestWasmExports(t *testing.T) {
	findWasmClang(t)
	for _, name := range []string{wasmLinker, "node"} {
		if _, err := exec.LookPath(name); err != nil {
			t.Skipf("there is no %s on this machine", name)
		}
	}
	src := t.TempDir()
	text := "package main\n\n//vare:export twice\nfunc twice(n int32) int32 { return 2 * n }\n\nfunc main() { println(4) }\n"
	if err := os.WriteFile(filepath.Join(src, "main.vare"), []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	lib := t.TempDir()
	body, _, _ := strings.Cut(text, "func main()")
	if err := os.WriteFile(filepath.Join(lib, "main.vare"), []byte(body), 0644); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct{ target, shows, files, kind string }{
		{TargetWasi, "memory _start twice", "x.wasm", ""},
		{TargetPage, "memory _start vr_alloc vr_free twice", "varemara.js x.wasm", ""},
		{TargetWasi, "memory _initialize twice", "x.wasm", LibShared},
		{TargetPage, "memory _initialize vr_alloc vr_free twice", "varemara.js x.wasm", LibShared},
	} {
		dir := t.TempDir()
		source := src
		if tt.kind == LibShared {
			source = lib
		}
		res, err := Build(Options{Dir: source, Output: filepath.Join(dir, "x.wasm"), Target: tt.target, Lib: tt.kind, Release: true})
		if err != nil || res.Diags.Len() > 0 {
			t.Fatalf("%s: %v, %d mistakes", tt.target, err, res.Diags.Len())
		}
		const look = `const m = new WebAssembly.Module(require('node:fs').readFileSync(process.argv[1]));
console.log(WebAssembly.Module.exports(m).map((x) => x.name).join(' '));`
		out, err := exec.Command("node", "--eval", look, "--", filepath.Join(dir, "x.wasm")).CombinedOutput()
		if shows := strings.TrimSpace(string(out)); err != nil || shows != tt.shows {
			t.Errorf("%s: the module shows %s (%v), want %s", tt.target, shows, err, tt.shows)
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		var names []string
		for _, e := range entries {
			names = append(names, e.Name())
		}
		if got := strings.Join(names, " "); got != tt.files {
			t.Errorf("%s: the build leaves %s, want %s", tt.target, got, tt.files)
		}
	}

	// Where varemara.js cannot be written.
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "varemara.js"), 0o700); err != nil {
		t.Fatal(err)
	}
	_, err := Build(Options{Dir: src, Output: filepath.Join(dir, "x.wasm"), Target: TargetPage})
	meta := wantError(t, err, TagHostWriteFailed, "linkModule.HostWriteFailed")
	if meta["file"] != filepath.Join(dir, "varemara.js") {
		t.Errorf("the metadata is %v", meta)
	}
	for _, target := range []string{TargetWasi, TargetPage} {
		_, err := Build(Options{Dir: src, Output: filepath.Join(dir, "x.a"), Target: target, Lib: LibStatic})
		wantError(t, err, TagNotImplemented, "Build.NotImplemented")
	}
}

// TestPageValues runs the value bridge with both page entry points. The
// third build checks that the package adds no host imports to WASI.
//
// covers c: VR-3546 VL-0180
func TestPageValues(t *testing.T) {
	findWasmClang(t)
	for _, tool := range []string{wasmLinker, "node"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("missing %s", tool)
		}
	}
	source := filepath.Join("..", "..", "testdata", "e2e", "js-values")
	for _, tc := range []struct{ name, target, lib string }{
		{"program", TargetPage, ""}, {"library", TargetPage, LibShared}, {"program", TargetWasi, ""},
	} {
		t.Run(tc.target+"/"+tc.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			file := filepath.Join(dir, "lib.wasm")
			res, err := Build(Options{Dir: filepath.Join(source, tc.name), Target: tc.target, Output: file, Lib: tc.lib, Release: true})
			if err != nil {
				t.Fatal(err)
			}
			if res.Diags.Len() != 0 {
				t.Fatalf("%d diagnostics", res.Diags.Len())
			}
			var script, want string
			switch {
			case tc.target == TargetWasi:
				script = `import {readFile} from 'node:fs/promises';
const m = await WebAssembly.compile(await readFile('lib.wasm'));
if (WebAssembly.Module.imports(m).some(i => i.module === 'varemara')) throw Error('page import in WASI');`
			case tc.lib == "":
				script = `import {readFile} from 'node:fs/promises';
import {run} from './varemara.mjs';
process.exitCode = await run(await readFile('lib.wasm'));`
				want = "42\n"
			default:
				data, err := os.ReadFile(filepath.Join(source, "check.mjs"))
				if err != nil {
					t.Fatal(err)
				}
				script = string(data)
				want = "two modules, receiver binding, exceptions, byte views, memory growth, no live values\n"
			}
			if tc.target == TargetPage {
				if err := os.Rename(filepath.Join(dir, "varemara.js"), filepath.Join(dir, "varemara.mjs")); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.WriteFile(filepath.Join(dir, "check.mjs"), []byte(script), 0o600); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command("timeout", "-k", "3", "60", "node", "check.mjs")
			cmd.Dir = dir
			if out, err := cmd.CombinedOutput(); err != nil || string(out) != want {
				t.Fatalf("node %v, got %q, want %q", err, out, want)
			}
		})
	}
}

// covers c: VR-3547
func TestPageCallbacks(t *testing.T) {
	findWasmClang(t)
	for _, tool := range []string{wasmLinker, "node"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("missing %s", tool)
		}
	}
	source := filepath.Join("..", "..", "testdata", "e2e", "js-callback")
	example := filepath.Join("..", "..", "examples", "web-event")
	for _, tc := range []struct{ name, src, module, script, want string }{
		{"host", source, "lib.wasm", "check.mjs", "nested calls, failure, stale event, 100 cycles, no live blocks or references, disposal\n"},
		{"DOM", example, "event.wasm", "browser.mjs", "DOM click delivered once, second click ignored after removal\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			copyFile := func(src, dst string) {
				t.Helper()
				data, err := os.ReadFile(src)
				if err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dir, dst), data, 0600); err != nil {
					t.Fatal(err)
				}
			}
			args := []string{"-k", "3", "60", "node", tc.script}
			if tc.src == example {
				var browser string
				for _, name := range []string{"chromium-browser", "chromium", "google-chrome"} {
					if path, err := exec.LookPath(name); err == nil {
						browser = path
						break
					}
				}
				if browser == "" {
					t.Skip("no Chromium for DOM check")
				}
				args = append(args, browser)
				copyFile(filepath.Join(example, "index.html"), "index.html")
			}
			res, err := Build(Options{Dir: tc.src, Target: TargetPage, Output: filepath.Join(dir, tc.module), Lib: LibShared, Release: true})
			if err != nil {
				t.Fatal(err)
			}
			if res.Diags.Len() != 0 {
				t.Fatalf("%d diagnostics", res.Diags.Len())
			}
			if tc.src == source {
				copyFile(filepath.Join(dir, "varemara.js"), "varemara.mjs")
			}
			copyFile(filepath.Join(source, tc.script), tc.script)
			cmd := exec.Command("timeout", args...)
			cmd.Dir = dir
			if out, err := cmd.CombinedOutput(); err != nil || string(out) != tc.want {
				t.Fatalf("node %v, got %q, want %q", err, out, tc.want)
			}
		})
	}
}
