// Package docs holds the documents of the repository. Its tests compile
// the code in the ones that people learn the language from.
package docs

import (
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/hosttest"
	"github.com/rm4n0s/varemara/internal/testutil"
	"github.com/rm4n0s/varemara/std"
)

// documents are the files whose code is checked.
var documents = []string{"../README.md", "GUIDE.md", "AI_GUIDE.md"}

// A block is a piece of code of a document.
type block struct {
	where   string          // the document and the line of the code's first line
	marks   map[string]bool // what stands behind "vare" in its first line: fragment, wrong
	library string          // what the profile says of the library, a line for each diagnostic
	code    string
	prelude string // declarations that the reader does not see, see readBlocks
	asm     string // the assembly file of the program, when the document has one before it
	output  string // what the program prints, when the document says so
	runs    bool   // the document has an output for it
	header  string // of a library: the header that the compiler writes
	caller  string // of a library: the program in C that uses it
}

// outerModule is the module of a block that is marked outer: the package
// under test is the directory stack of it.
const outerModule = "example.org/kit"

// readBlocks returns the blocks of a document that start with ```vare.
// After "vare" may stand marks: "fragment" for statements, which the test
// puts in a function, "wrong" for code that must not compile, and "outer"
// for a test file of an outer test package (SPEC §15), whose package under
// test is the comment in front of it, and "profile" for a program whose vare.mod
// asks for the safety profile (SPEC §22.8). A
// comment of the document that starts with "<!-- vare" holds declarations
// that the next block needs and the reader can do without. A block
// ```output behind a block is what that program prints, a block ```library is what
// the profile says of the packages of the library that it uses, without the lines and
// columns, and a block ```asm in front of one is its assembly file. A block marked
// "lib" is built with -lib: a block ```h behind it is its header, a block ```c the
// program that uses it, and the output is that program's.
func readBlocks(t *testing.T, name string) []block {
	t.Helper()
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	var blocks []block
	prelude, asm := "", ""
	lines := strings.Split(string(data), "\n")
	for i := 0; i < len(lines); i++ {
		// until returns the lines up to the one that is end, and goes there.
		until := func(end string) string {
			start := i + 1
			for i++; i < len(lines) && lines[i] != end; i++ {
			}
			if i == len(lines) {
				t.Fatalf("%s:%d: no line %q ends this", name, start, end)
			}
			return strings.Join(lines[start:i], "\n") + "\n"
		}
		switch line := lines[i]; {
		case line == "<!-- vare":
			prelude = until("-->")
		case line == "```vare" || strings.HasPrefix(line, "```vare,"):
			b := block{where: name + ":" + strconv.Itoa(i+2), marks: map[string]bool{}, prelude: prelude, asm: asm}
			prelude, asm = "", ""
			for _, mark := range strings.Split(line, ",")[1:] {
				if mark != "fragment" && mark != "wrong" && mark != "outer" && mark != "profile" && mark != "lib" {
					t.Errorf("%s:%d: unknown mark %s", name, i+1, mark)
				}
				b.marks[mark] = true
			}
			b.code = until("```")
			blocks = append(blocks, b)
		case line == "```asm":
			asm = until("```")
		case line == "```h" && len(blocks) > 0 && blocks[len(blocks)-1].marks["lib"]:
			blocks[len(blocks)-1].header = until("```")
		case line == "```c" && len(blocks) > 0 && blocks[len(blocks)-1].marks["lib"] && !blocks[len(blocks)-1].runs:
			blocks[len(blocks)-1].caller = until("```")
		case line == "```output":
			if len(blocks) == 0 {
				t.Fatalf("%s:%d: an output without a program", name, i+1)
			}
			last := &blocks[len(blocks)-1]
			last.output, last.runs = until("```"), true
		case line == "```library":
			if len(blocks) == 0 || !blocks[len(blocks)-1].marks["profile"] {
				t.Fatalf("%s:%d: what the profile says of the library, without a program that asks for the profile", name, i+1)
			}
			blocks[len(blocks)-1].library = until("```")
		case strings.HasPrefix(line, "```"):
			until("```")
		}
	}
	return blocks
}

// libraryPaths returns the packages of the library by the name that a
// program uses them with.
func libraryPaths(t *testing.T) map[string]string {
	t.Helper()
	paths := map[string]string{}
	err := fs.WalkDir(std.FS, ".", func(file string, _ fs.DirEntry, err error) error {
		dir := path.Dir(file)
		// A program writes the import of "c" itself: too many variables
		// have the name. What is below a directory cmd is a program, which
		// nobody imports.
		if err == nil && path.Ext(file) == ".vare" && !strings.HasPrefix(dir, "internal") && dir != "c" && !strings.Contains(dir, "/cmd/") {
			// Two packages with one name (text/template and html/template) are
			// imported by no block that does not write its import: the name
			// stands for the empty path.
			if old, ok := paths[path.Base(dir)]; ok && old != dir {
				paths[path.Base(dir)] = ""
			} else {
				paths[path.Base(dir)] = dir
			}
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return paths
}

// program returns the source of the program that a block stands for. The
// first line of the source is the test's, so that the line n of the block
// is the line n+1 of the program.
func (b block) program(library map[string]string) string {
	if strings.HasPrefix(b.code, "package ") || strings.HasPrefix(b.code, "//vare:build ") {
		return "\n" + b.code
	}
	all := regexp.MustCompile(`//.*`).ReplaceAllString(b.code+b.prelude, "")
	var first strings.Builder
	first.WriteString("package main; ")
	var names []string
	for name := range library {
		if library[name] == "" {
			continue
		}
		used := regexp.MustCompile(`(^|[^\w."])` + name + `\.[A-Za-z]`)
		if used.MatchString(all) && !strings.Contains(all, `"`+library[name]+`"`) {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	for _, name := range names {
		first.WriteString("import " + strconv.Quote(library[name]) + "; ")
	}
	code := b.code
	if b.marks["fragment"] {
		first.WriteString("func example() cant {")
		code += "}\n"
	}
	text := first.String() + "\n" + code + b.prelude
	if !strings.Contains(text, "\nfunc main()") {
		text += "func main() {}\n"
	}
	return text
}

// TestCode checks every block of code of the documents: one that is marked
// wrong has a comment // ERROR "text" on each line that has a diagnostic,
// and no other block has a diagnostic. A block with an output is built and
// run.
func TestCode(t *testing.T) {
	library := libraryPaths(t)
	compiler := testutil.BuildCompiler(t)
	for _, name := range documents {
		blocks := readBlocks(t, name)
		if len(blocks) == 0 {
			t.Errorf("%s has no code", name)
		}
		for _, b := range blocks {
			t.Run(b.where, func(t *testing.T) {
				t.Parallel()
				dir := filepath.Join(t.TempDir(), "example")
				if b.marks["lib"] {
					dir = filepath.Join(filepath.Dir(dir), "tally") // the header names it
				}
				if err := os.Mkdir(dir, 0o755); err != nil {
					t.Fatal(err)
				}
				source, file := b.program(library), "main.vare"
				if b.marks["outer"] {
					// The block is a test file beside the package
					// that the comment in front of it declares.
					source, file = b.code, "stack_test.vare"
					for name, content := range map[string]string{"vare.mod": "module " + outerModule + "\n", "stack/stack.vare": b.prelude} {
						if err := os.MkdirAll(filepath.Join(dir, filepath.Dir(name)), 0o755); err != nil {
							t.Fatal(err)
						}
						if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
							t.Fatal(err)
						}
					}
					dir = filepath.Join(dir, "stack")
				}
				if err := os.WriteFile(filepath.Join(dir, file), []byte(source), 0o644); err != nil {
					t.Fatal(err)
				}
				if b.asm != "" {
					if err := os.WriteFile(filepath.Join(dir, "example_amd64.s"), []byte(b.asm), 0o644); err != nil {
						t.Fatal(err)
					}
				}
				if b.marks["profile"] {
					for name, content := range map[string]string{"vare.mod": "module example\n\nprofile safety\n", "library": b.library} {
						if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
							t.Fatal(err)
						}
					}
				}
				marks := testutil.ErrorCheck(t, dir)
				if wrong := b.marks["wrong"]; wrong != (marks > 0 || b.library != "") {
					t.Errorf("marked wrong: %t, and %d lines with an ERROR", wrong, marks)
				}
				if t.Failed() {
					t.Logf("the program:\n%s", source)
					return
				}
				if b.marks["lib"] {
					useLibrary(t, compiler, dir, b)
					return
				}
				if !b.runs {
					return
				}
				variants := testutil.Variants(t)
				if len(variants) == 0 {
					t.Skip("no C compiler is installed: gcc or clang is needed to run the program")
				}
				if b.asm != "" && runtime.GOARCH != "amd64" {
					t.Skipf("the program was checked and is not built: its assembly file is for x86-64, and this machine is %s", runtime.GOARCH)
				}
				if !hosttest.HasRuntime(t) {
					buildOpen(t, compiler, dir)
				}
				got := testutil.BuildAndRun(t, compiler, dir, variants[0])
				for _, diff := range testutil.Compare(testutil.Expectation{Output: []byte(b.output)}, got) {
					t.Error(diff)
				}
				// A program that frees something is also run under the address sanitizer: the
				// allocator of a native program takes the address of a variable without a
				// word, and that of the C library ends the program. So is one that makes memory
				// with reflect or a template, for the leak check: the documents say that a
				// test that forgets to give a block back fails, and what they show must not
				// forget one.
				if strings.Contains(b.code, "free(") || strings.Contains(b.code, "reflect.") || strings.Contains(b.code, "template.") {
					for _, v := range variants {
						if strings.HasSuffix(v.Name, "-sanitize") {
							got := testutil.BuildAndRun(t, compiler, dir, v)
							for _, diff := range testutil.Compare(testutil.Expectation{Output: []byte(b.output)}, got) {
								t.Errorf("%s: %s", v.Name, diff)
							}
							break
						}
					}
				}
			})
		}
	}
}

// openLimit is how many seconds a build of buildOpen may take, against a C compiler
// that hangs: the limit that internal/testutil has for the build of a program. The
// one with a server of TLS takes 13 s of a processor, and took more than 120 s on a
// Mac with a load average above 20.
const openLimit = 1800

// buildOpen builds the program in dir through a C compiler of hosttest.OpenCC,
// on a machine that compiles its C and cannot run it, before the test is skipped.
func buildOpen(t *testing.T, compiler, dir string) {
	t.Helper()
	cc := hosttest.OpenCC(t, testutil.AnyCC(t))
	cmd := testutil.Timed(t, openLimit, compiler, "build", "-no-debug", "-backend", "c", "-cc", cc, "-o", filepath.Join(t.TempDir(), "program"), dir)
	cmd.Env = testutil.CompilerEnv(compiler)
	out, err := cmd.CombinedOutput()
	switch {
	case err == nil:
	case cmd.ProcessState != nil && testutil.TimedOut(cmd.ProcessState):
		t.Fatalf("the build was ended after %d s\n%s", openLimit, out)
	default:
		t.Fatalf("%v\n%s", err, out)
	}
}

// useLibrary builds the block as a static and as a shared library, compares the
// header with the one of the document, and links the program in C with each.
func useLibrary(t *testing.T, compiler, dir string, b block) {
	t.Helper()
	if runtime.GOOS != "linux" {
		t.Skipf("a library is one for Linux (SPEC §23.3), and this machine is %s", runtime.GOOS)
	}
	cc, err := exec.LookPath("cc")
	if err != nil {
		t.Skip("there is no C compiler cc")
	}
	run := func(name string, args ...string) string {
		out, err := exec.Command(name, args...).CombinedOutput()
		if err != nil {
			t.Fatalf("%s %s: %v\n%s", filepath.Base(name), strings.Join(args, " "), err, out)
		}
		return string(out)
	}
	for kind, file := range map[string]string{"static": "libtally.a", "shared": "libtally.so"} {
		work := t.TempDir()
		library, source, program := filepath.Join(work, file), filepath.Join(work, "main.c"), filepath.Join(work, "main")
		run(compiler, "build", "-lib", kind, "-o", library, dir)
		header, err := os.ReadFile(filepath.Join(work, "tally.h"))
		if err != nil {
			t.Fatal(err)
		}
		if string(header) != b.header {
			t.Errorf("-lib %s: the header is\n%s", kind, header)
		}
		if err := os.WriteFile(source, []byte(b.caller), 0o644); err != nil {
			t.Fatal(err)
		}
		run(cc, "-o", program, source, library, "-Wl,-rpath,"+work, "-pthread")
		if got := run(program); got != b.output {
			t.Errorf("-lib %s: the program prints\n%s", kind, got)
		}
	}
}

// A libraryExample is a block of code in a comment of the library, with what
// a program needs around it.
type libraryExample struct {
	file   string // below std
	number int    // which block of the file it is, from 0
	before string // statements in front of it, in its function
	after  string // declarations of the program that it uses
	whole  bool   // it is a declaration and not statements
}

// commentBlocks returns the code in the comments of a file of the library:
// the lines that are indented behind //.
func commentBlocks(t *testing.T, name string) []string {
	t.Helper()
	data, err := fs.ReadFile(std.FS, name)
	if err != nil {
		t.Fatal(err)
	}
	var blocks []string
	code := ""
	for _, line := range strings.Split(string(data), "\n") {
		if rest, ok := strings.CutPrefix(line, "//\t"); ok {
			code += rest + "\n"
		} else if line != "//" || code == "" {
			if code != "" {
				blocks = append(blocks, code)
			}
			code = ""
		}
	}
	return blocks
}

// TestLibraryExamples checks the examples in the comments of the library
// that a program can be made of.
func TestLibraryExamples(t *testing.T) {
	const use = "func use(string) {}\n"
	examples := []libraryExample{
		{file: "os/file.vare", number: 0},
		{file: "os/file.vare", number: 1, before: "_, err := os.Open(\"file.go\")\n_, _ = "},
		{file: "os/file.vare", number: 2, before: "var file os.File\n"},
		{file: "os/exec/exec.vare", number: 0, after: use},
		{file: "os/exec/exec.vare", number: 1},
		{file: "os/exec/exec.vare", number: 2, after: use},
		{file: "os/exec/exec.vare", number: 3},
		{file: "sort/search.vare", number: 0, before: "data := []int{1}\n"},
		{file: "sort/search.vare", number: 1, whole: true},
		{file: "sort/search.vare", number: 2, before: "var x names\nvar target string\n",
			after: "type names struct{}\nfunc (names) Len() int { return 0 }\nfunc (names) At(int) string { return \"\" }\n"},
	}
	library := libraryPaths(t)
	for _, e := range examples {
		t.Run(e.file+"/"+strconv.Itoa(e.number), func(t *testing.T) {
			t.Parallel()
			blocks := commentBlocks(t, e.file)
			if e.number >= len(blocks) {
				t.Fatalf("%s has %d blocks of code", e.file, len(blocks))
			}
			b := block{code: e.before + blocks[e.number], prelude: e.after, marks: map[string]bool{"fragment": !e.whole}}
			dir := filepath.Join(t.TempDir(), "example")
			if err := os.Mkdir(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			source := b.program(library)
			if err := os.WriteFile(filepath.Join(dir, "main.vare"), []byte(source), 0o644); err != nil {
				t.Fatal(err)
			}
			testutil.ErrorCheck(t, dir)
			if t.Failed() {
				t.Logf("the program:\n%s", source)
			}
		})
	}
}
