package e2e

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/testutil"
)

// pageDir holds the program of TestPage, and webDir the example with a page.
const (
	pageDir = "../../testdata/e2e/page"
	webDir  = "../../examples/web"
)

// pageCompiler returns the compiler, and skips the test on a machine that cannot build
// a module for a page or has no node, which takes the place of the browser.
func pageCompiler(t *testing.T) string {
	t.Helper()
	for _, name := range []string{"clang", "wasm-ld", "node"} {
		if _, err := exec.LookPath(name); err != nil {
			t.Skipf("%s is not installed", name)
		}
	}
	return testutil.BuildCompiler(t)
}

// under runs the command under a time limit in the directory given, and returns its two
// outputs and its exit code.
func under(t *testing.T, compiler, dir, name string, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	cmd := exec.Command("timeout", append([]string{"-k", "5", "600", name}, args...)...)
	cmd.Dir = dir
	cmd.Env = append(testutil.CompilerEnv(compiler), "VAREMARA="+compiler)
	var out, errOut strings.Builder
	cmd.Stdout, cmd.Stderr = &out, &errOut
	_ = cmd.Run()
	return out.String(), errOut.String(), cmd.ProcessState.ExitCode()
}

// TestPage runs a program for a web page under node, with the command run: what the page
// gives it, and what it does not have.
//
// covers c: VR-3387 VR-3388 VR-3389 VR-3393
func TestPage(t *testing.T) {
	compiler := pageCompiler(t)
	dir, err := filepath.Abs(pageDir)
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile(filepath.Join(pageDir, "want.txt"))
	if err != nil {
		t.Fatal(err)
	}
	for _, more := range [][]string{nil, {"-release"}, {"-strict-c"}} {
		t.Run(strings.Join(append([]string{"run"}, more...), " "), func(t *testing.T) {
			out, errOut, code := under(t, compiler, t.TempDir(), compiler, append(append([]string{"run", "-target", "js/wasm32"}, more...), dir)...)
			if out != string(want) || code != 2 {
				t.Errorf("exit code %d, the output is\n%s\nwant\n%s", code, out, want)
			}
			if !strings.HasPrefix(errOut, "to the standard error output\npanic: ") {
				t.Errorf("the standard error output is %q", errOut)
			}
		})
	}
}

// webScript does what the page of the example does, and more.
const webScript = `import { load } from './varemara.mjs';
import { readFile } from 'node:fs/promises';
const said = [];
const lib = await load(await readFile('words.wasm'), { write: (fd, b) => { said.push(fd + ' ' + new TextDecoder().decode(b)); } });
console.log(Object.keys(lib).sort().join(' '));
const report = (text) => {
  const { p, n } = lib.bytes(text);
  const at = lib.words_report(p, n);
  const got = lib.text(at, lib.words_report_len());
  lib.vr_free(p);
  return got;
};
console.log(report('Größe, größe: a word, a WORD, and größe.'));
console.log(JSON.stringify(report('')));
let last = '';
const before = lib.memory.buffer.byteLength;
for (let i = 0; i < 300; i++) last = report('one two '.repeat(5000));
console.log(last, lib.memory.buffer.byteLength - before < 1 << 20);
const again = await load(await readFile('words.wasm'));
console.log(again.words_report_len(), lib.words_report_len(), said.length);
`

// TestWebExample builds the library of the example as its script does, and calls its
// functions from a script in the place of the page.
//
// covers c: VR-3387 VR-3390 VR-3391
func TestWebExample(t *testing.T) {
	compiler := pageCompiler(t)
	dir := t.TempDir()
	script, err := filepath.Abs(filepath.Join(webDir, "run.sh"))
	if err != nil {
		t.Fatal(err)
	}
	if out, errOut, code := under(t, compiler, dir, script, "-build", dir); code != 0 || out+errOut != "" {
		t.Fatalf("exit code %d: %s%s", code, out, errOut)
	}
	files, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, f := range files {
		names = append(names, f.Name())
	}
	if got := strings.Join(names, " "); got != "index.html varemara.js words.wasm" {
		t.Errorf("the build leaves %s", got)
	}
	// Under a name that says to every version of node what it is.
	if err := os.Rename(filepath.Join(dir, "varemara.js"), filepath.Join(dir, "varemara.mjs")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "test.mjs"), []byte(webScript), 0o600); err != nil {
		t.Fatal(err)
	}
	const want = `bytes memory text vr_alloc vr_free words_report words_report_len
8 words, 4 different
3  größe
2  a
2  word
1  and

"0 words, 0 different\n"
10000 words, 2 different
5000  one
5000  two
 true
0 45 0
`
	if out, errOut, code := under(t, compiler, dir, "node", "test.mjs"); out != want || errOut != "" || code != 0 {
		t.Errorf("exit code %d, %s, the script says\n%s\nwant\n%s", code, errOut, out, want)
	}
}

// TestPageFaults: a function of a library that panics throws an error with the exit code
// in the page, and what it said before is there; a library with a start that panics
// throws it when it is loaded; a program whose stack overflows throws too.
//
// covers c: VR-3389 VR-3391
func TestPageFaults(t *testing.T) {
	compiler := pageCompiler(t)
	dir := t.TempDir()
	write := func(name, text string) string {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		return filepath.Dir(path)
	}
	build := func(name, text string, more ...string) {
		src := write(name+"/main.vare", text)
		args := append(append([]string{"build", "-target", "js/wasm32"}, more...), "-o", filepath.Join(dir, name+".wasm"), src)
		if out, errOut, code := under(t, compiler, dir, compiler, args...); code != 0 {
			t.Fatalf("%s: exit code %d: %s%s", name, code, out, errOut)
		}
	}
	build("at", "package main\n\nvar list [3]int32\n\n//vare:export at\nfunc at(i int32) int32 {\n\tprint(\"look \")\n\treturn list[i]\n}\n", "-lib", "shared")
	build("start", "package main\n\nvar none *int\n\nfunc init() { println(\"start\", list(0)) }\n\nfunc list(i int) int { return []int{}[i] }\n\n//vare:export nothing\nfunc nothing() {}\n", "-lib", "shared")
	build("deep", "package main\n\nvar at int\n\nfunc down(n int) int {\n\tvar room [64]int\n\troom[n%64] = n\n\treturn down(n+1) + room[at%64]\n}\n\nfunc main() { println(down(0)) }\n")
	if err := os.Rename(filepath.Join(dir, "varemara.js"), filepath.Join(dir, "varemara.mjs")); err != nil {
		t.Fatal(err)
	}
	write("test.mjs", `import { load, run } from './varemara.mjs';
import { readFile } from 'node:fs/promises';
let said = '';
const write = (fd, b) => { said += new TextDecoder().decode(b); };
const thrown = async (what) => {
  said = '';
  try { return 'returned ' + await what(); } catch (e) { return [e.name, e.code, JSON.stringify(said)].join(' '); }
};
const lib = await load(await readFile('at.wasm'), { write });
console.log(lib.at(2), await thrown(() => lib.at(3)));
console.log(await thrown(async () => load(await readFile('start.wasm'), { write })));
console.log((await thrown(async () => run(await readFile('deep.wasm'), { write }))).split(' ')[0] !== 'returned');
`)
	const want = `0 Exit 2 "look panic: index out of range [3] with length 3\nroute: at\n"
Exit 2 "panic: index out of range [0] with length 0\nroute: init->list\n"
true
`
	if out, errOut, code := under(t, compiler, dir, "node", "test.mjs"); out != want || errOut != "" || code != 0 {
		t.Errorf("exit code %d, %s, the script says\n%s\nwant\n%s", code, errOut, out, want)
	}
}
