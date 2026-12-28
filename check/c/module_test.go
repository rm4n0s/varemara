package c

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/check/lowered"
	"github.com/rm4n0s/varemara/check/testbuild"
)

// TestModuleHead compares what the validator demands behind the head of a module with
// the block of the document.
// covers c: VR-3395
func TestModuleHead(t *testing.T) {
	if blocks := fenced(document(t), "c-module"); len(blocks) != 1 || blocks[0] != moduleHead {
		t.Error("check/c/head_module.txt is not the block c-module of SHAPES-c.md")
	}
}

// hosts are the functions in the blocks `c-host` of the document: the line of the
// lowered form, and its C.
func hosts(t *testing.T) (list [][2]string) {
	t.Helper()
	for _, text := range fenced(document(t), "c-host") {
		for _, part := range strings.Split("\n"+text, "\nfunc ")[1:] {
			line, c, _ := strings.Cut(part, "\n")
			list = append(list, [2]string{"func " + line, c})
		}
	}
	return list
}

// TestHosts compares the functions of the host and the instructions of the document
// with their lowered form, and then with one place changed in the C.
// covers c: VR-3395
func TestHosts(t *testing.T) {
	list := hosts(t)
	if len(list) != 1+len(instructions()) {
		t.Fatalf("the document has %d functions in the blocks c-host", len(list))
	}
	check := func(line, c string) string {
		low, err := lowered.Read([]byte("varemara lowered 2\nword 32\nfile 1 \"main.vare\"\n" + line + "\nend 0 0 0 1\n"))
		if err != nil {
			appErr, _ := errors.FromError(err)
			t.Fatalf("%s: %v: %v", line, err, appErr.Metadata)
		}
		p, err := load(low, head+moduleHead+c)
		if err != nil {
			return err.Error()
		}
		r := &Report{}
		p.nameFunctions(r)
		const another = "the file has no prototype of vr_panic" // which every program has, and these few lines have not
		return strings.Join(slices.DeleteFunc(r.Problems, func(s string) bool { return s == another }), "\n")
	}
	mistakes := [][2]string{
		{`import_module("varemara")`, `import_module("env")`}, {`import_name("write")`, `import_name("read")`},
		{"import_module(", "import_name("}, {", import_name(\"write\")", ""}, {"int32_t fd", "int64_t fd"}, {"uint8_t *p", "int8_t *p"}, {"uint32_t n)", "int32_t n)"}, {"void main_put", "int32_t main_put"},
		{"(uint32_t)__", "(uint8_t)__"}, {"_grow(0, n)", "_grow(1, n)"}, {"_grow(0, n)", "_grow(0, 1)"},
		{"dst, src, n)", "src, dst, n)"}, {"move(dst, src, n);", "move(dst, src, n); (void)0;"}, {"(void)__builtin_memmove", "(void)__builtin_memcpy"},
		{"(p, c, n)", "(p, 0, n)"}, {"; /* E-22 */\n}", ";"}, {"static inline", "static"}, {"unused", "noinline"},
	}
	made := make([]bool, len(mistakes))
	for _, f := range list {
		if why := check(f[0], f[1]); why != "" {
			t.Errorf("%s: %s", f[0], why)
		}
		if why := check(f[0], regexp.MustCompile(`__attribute__\(\(.*\)\) (?:static inline )?`).ReplaceAllString(f[1], "")); why == "" {
			t.Errorf("%s: a function without its attribute is shown", f[0])
		}
		for i, m := range mistakes {
			if strings.Contains(f[1], m[0]) {
				made[i] = true
				if check(f[0], strings.Replace(f[1], m[0], m[1], 1)) == "" {
					t.Errorf("%s: %q became %q, and the validator does not see it", f[0], m[0], m[1])
				}
			}
		}
	}
	if i := slices.Index(made, false); i >= 0 {
		t.Errorf("no block has the text %q", mistakes[i][0])
	}
	// A function that the lowered form does not say to be of a host is none in the C, and
	// an instruction is not a function that another file has.
	host := list[0]
	for _, c := range []struct{ line, c, why string }{
		{strings.Replace(host[0], ` import "varemara"`, "", 1), host[1], "is not the instruction write"},
		{strings.Replace(host[0], ` extern "write" import "varemara"`, ` extern "vr_wasm_memory_grow"`, 1), host[1], "is not the instruction vr_wasm_memory_grow"},
		{list[1][0], "uint32_t vr_wasm_memory_grow(uint32_t n);\n", "is not said to be of the host of the module, or an instruction"},
	} {
		if why := check(c.line, c.c); !strings.Contains(why, c.why) {
			t.Errorf("%s: %q, and not %q", c.line, why, c.why)
		}
	}
}

// TestModule compares the C of a whole module, as it is and with one place changed.
// covers c: VR-3395
func TestModule(t *testing.T) {
	testbuild.NeedTools(t, "clang", "wasm-ld")
	b := testbuild.Build(t, testbuild.Compiler(t), filepath.Join("..", "native", "testdata", "straight"), "-backend", "c", "-target", "wasip1/wasm32")
	file, err := os.ReadFile(b.Lowered)
	if err != nil {
		t.Fatal(err)
	}
	text, err := os.ReadFile(filepath.Join(b.Dir, "program.c"))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ name, lowOld, lowNow, old, now, why, route string }{
		{name: "as it is"},
		{name: "a main", old: "\nvoid _start(void) {", now: "\nint main(void) {\n    return 0;\n}\nvoid _start(void) {", route: "NotInSubset"},
		{name: "another start", old: "\nvoid _start(void);", now: "\nvoid _begin(void);", why: "_start"},
		{name: "another product", old: "a * b_high + a_high * b;", now: "a * b_high;", route: "Check->load.NotInSubset"},
		{name: "another host", old: `import_module("wasi_snapshot_preview1"), import_name("fd_write")`, now: `import_module("env"), import_name("fd_write")`,
			why: "is fd_write of env, and in the lowered form fd_write of wasi_snapshot_preview1"},
		{name: "another function of the host", old: `import_name("fd_write")`, now: `import_name("fd_read")`,
			why: "is fd_read of wasi_snapshot_preview1, and in the lowered form fd_write of wasi_snapshot_preview1"},
		{name: "a lowered form that does not say 32 bits", lowOld: "word 32\n", route: "Read->reader.heads->reader.layouts.WrongLayout"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if c.old != "" && strings.Count(string(text), c.old) != 1 {
				t.Fatalf("the C has %q %d times", c.old, strings.Count(string(text), c.old))
			}
			low, err := lowered.Read([]byte(strings.Replace(string(file), c.lowOld, c.lowNow, 1)))
			var r *Report
			if err == nil {
				r, err = Check(low, strings.Replace(string(text), c.old, c.now, 1))
			}
			if err != nil {
				appErr, ok := errors.FromError(err)
				if !ok {
					t.Fatalf("expected *errors.Error, got %T", err)
				}
				if c.route == "" || !appErr.HasRoute(c.route) {
					t.Errorf("unexpected failure path: %s: %v %v", appErr.Route(), err, appErr.Metadata)
				}
				return
			}
			var all []string
			for i := range r.Functions {
				if v := &r.Functions[i]; !v.Shown && !v.Taken {
					all = append(all, fmt.Sprintf("%s: %s", v.Function.Text, v.String()))
				}
			}
			if got := strings.Join(append(all, r.Problems...), "\n"); r.Shown() != (c.why == "") || !strings.Contains(got, c.why) || c.route != "" {
				t.Errorf("no message has %q: %q", c.why, got)
			}
		})
	}
}

// TestWordKinds: `uintptr_t`, and what the head's functions for addresses take, are of
// the size of a word.
func TestWordKinds(t *testing.T) {
	for word, want := range map[int64]kind{4: u32Kind, 8: u64Kind} {
		if got := baseTypes(word)["uintptr_t"]; got != want {
			t.Errorf("a word of %d bytes: uintptr_t is of the kind %v, want %v", word, got, want)
		}
		of := 0
		for name, h := range helpers(word) {
			if strings.HasSuffix(name, "_ptr") {
				of++
				if h.params[0] != want {
					t.Errorf("a word of %d bytes: %s takes the kind %v, want %v", word, name, h.params[0], want)
				}
			}
		}
		if of == 0 {
			t.Error("no function of the head is for addresses")
		}
	}
}
