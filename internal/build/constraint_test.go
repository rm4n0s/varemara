// The cases of the grammar are those of Go, src/go/build/constraint/expr_test.go:
// Copyright 2020 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file (third_party/go/LICENSE).

package build

import (
	"go/build/constraint"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/rm4n0s/varemara/internal/source"
)

// lineTarget is a target in whose builds the words with a y in them are true.
var lineTarget = Target{System: "linux", Processor: "amd64", Layer: LayerLibc, Tags: []string{"y", "yes", "xy"}}

// TestBuildGrammar has Go's cases of the grammar: which expressions are read, how the operators bind, and what is wrong
// with the others, and where.
// covers: VR-2131
func TestBuildGrammar(t *testing.T) {
	const line = "//vare:build "
	for _, tt := range []struct {
		in   string
		want string // the expression with every operator in parentheses, or the message
		at   int    // where the mistake is
	}{
		{"x", "x", 0},
		{"x.y", "x.y", 0},
		{"x_y", "x_y", 0},
		{"αx", "αx", 0},
		{"go1.2", "go1.2", 0},
		{"x&&y", "(x&&y)", 0},
		{"x||y", "(x||y)", 0},
		{"(x)", "x", 0},
		{"x||y&&z", "(x||(y&&z))", 0},
		{"x&&y||z", "((x&&y)||z)", 0},
		{"x&&(y||z)", "(x&&(y||z))", 0},
		{"(x||y)&&z", "((x||y)&&z)", 0},
		{"!(x&&y)", "!(x&&y)", 0},
		{"x || y || z", "((x||y)||z)", 0},
		{" \t!x  ", "!x", 0},

		{"", "unexpected end of expression", 0},
		{"x && ", "unexpected end of expression", 4},
		{"x && (", "missing close paren", 6},
		{"x && ||", "unexpected token ||", 5},
		{"x && !", "unexpected end of expression", 6},
		{"x && !!", "double negation not allowed", 6},
		{"x !", "unexpected token !", 2},
		{"x && (y", "missing close paren", 5},
		{"x y", "unexpected token y", 2},
		{"αx²", "invalid syntax at ²", 3},
		{"x~", "invalid syntax at ~", 1},
		{"x &", "invalid syntax at &", 2},
		{"x &y", "invalid syntax at &", 2},
		{"x, y", "invalid syntax at ,", 1},
		{strings.Repeat("a || ", 1002), "build expression too large", 4997},
		{strings.Repeat("(a &&", 1002), "build expression too large", 2498},
	} {
		if _, wrong := lineTarget.belongs([]byte(line + tt.in + "\n\npackage p\n")); wrong != nil {
			if want := (lineMistake{len(line) + tt.at, "the line //vare:build: " + tt.want}); *wrong != want {
				t.Errorf("%.40q: %+v, want %+v", tt.in, *wrong, want)
			}
			continue
		}
		expr, err := constraint.Parse("//go:build " + strings.TrimSpace(tt.in))
		if err != nil {
			t.Errorf("%.40q: %v", tt.in, err)
			continue
		}
		if got := inParens(expr); got != tt.want {
			t.Errorf("%.40q: %s, want %s", tt.in, got, tt.want)
		}
	}
}

func inParens(x constraint.Expr) string {
	switch x := x.(type) {
	case *constraint.AndExpr:
		return "(" + inParens(x.X) + "&&" + inParens(x.Y) + ")"
	case *constraint.OrExpr:
		return "(" + inParens(x.X) + "||" + inParens(x.Y) + ")"
	case *constraint.NotExpr:
		return "!" + inParens(x.X)
	}
	return x.String()
}

// TestBelongs says which files belong to a build by their line, and where a line counts.
// covers: VR-2130 VR-3296 VR-3300
func TestBelongs(t *testing.T) {
	const twice = "a file has one line //vare:build: join the two expressions with && or || (SPEC §24.4)"
	const never = "the line //vare:build is true for no build, whatever its words are"
	many := func(n int) string { // false whatever its words are, with n words
		words := make([]string, n)
		for i := range words {
			words[i] = "a" + strings.Repeat("b", i)
		}
		return "!a && " + strings.Join(words, " && ")
	}
	for _, tt := range []struct {
		name, content string
		ok            bool
		wrong         lineMistake
	}{
		{"no line", "package p\n", true, lineMistake{}},
		{"an empty file", "", true, lineMistake{}},
		{"a line that is true", "//vare:build yes || no\n\npackage p\n", true, lineMistake{}},
		{"a line that is false", "//vare:build no\npackage p\n", false, lineMistake{}},
		{"below comments", "// One.\n\n/* two\n lines */ /**/\n\t//vare:build no\n// Package p.\npackage p\n", false, lineMistake{}},
		{"with the end of a line of Windows", "//vare:build no\r\npackage p\r\n", false, lineMistake{}},
		{"at the end of the file", "//vare:build no", false, lineMistake{}},
		{"below the package clause, where the parser reports it", "package p\n\n//vare:build no\nfunc f() {}\n", true, lineMistake{}},
		{"behind a word", "package p //vare:build no\n", true, lineMistake{}},
		{"in a comment of several lines", "/*\n//vare:build no\n*/\npackage p\n", true, lineMistake{}},
		{"in a comment that does not end", "/*\n//vare:build no\n", true, lineMistake{}},
		{"another word", "//vare:builds no\n//vare:build-no\npackage p\n", true, lineMistake{}},
		{"with a blank", "// vare:build no\npackage p\n", true, lineMistake{}},
		{"two lines", "//vare:build yes\n//vare:build yes\npackage p\n", false, lineMistake{17, twice}},
		{"a line without an expression", "// p\n//vare:build\npackage p\n", false, lineMistake{17, "the line //vare:build: unexpected end of expression"}},
		{"a mistake behind blanks", "//vare:build  \t yes yes\npackage p\n", false, lineMistake{20, "the line //vare:build: unexpected token yes"}},
		{"never", "// p\n//vare:build linux && !linux\npackage p\n", false, lineMistake{5, never}},
		{"never, with words of its own", "//vare:build !(a || !a)\npackage p\n", false, lineMistake{0, never}},
		{"never, with as many words as are tried", "//vare:build " + many(16) + "\npackage p\n", false, lineMistake{0, never}},
		{"never, with more words", "//vare:build " + many(17) + "\npackage p\n", false, lineMistake{}},
		{"two known words that are never true together", "//vare:build linux && darwin\npackage p\n", false, lineMistake{}},
	} {
		ok, wrong := lineTarget.belongs([]byte(tt.content))
		if ok != tt.ok || (wrong != nil) != (tt.wrong.text != "") || wrong != nil && *wrong != tt.wrong {
			t.Errorf("%s: %v, %+v; want %v, %+v", tt.name, ok, wrong, tt.ok, tt.wrong)
		}
	}
}

// TestKnownWords has the words that are true for each target.
// covers: VR-2132 VR-2133
func TestKnownWords(t *testing.T) {
	words := []string{"linux", "android", "darwin", "ios", "windows", "wasip1", "js", "unix", "amd64", "arm64", "riscv64", "wasm32",
		"libc", "sys", "hosted", "freestanding", "test", "wordsize32", "wordsize64", "mine", "other", "Linux", "ios-simulator"}
	for _, tt := range []struct {
		target Target
		want   string
	}{
		{targetOf("linux/amd64", LayerLibc), "linux unix amd64 libc hosted wordsize64"},
		{targetOf("linux/arm64", LayerSys), "linux unix arm64 sys hosted wordsize64"},
		{targetOf("linux/riscv64", LayerSys), "linux unix riscv64 sys hosted wordsize64"},
		{targetOf("android/arm64", LayerLibc), "linux android unix arm64 libc hosted wordsize64"},
		{targetOf("darwin/amd64", LayerLibc), "darwin unix amd64 libc hosted wordsize64"},
		{targetOf("ios/arm64", LayerLibc), "darwin ios unix arm64 libc hosted wordsize64"},
		{targetOf("ios-simulator/arm64", LayerLibc), "darwin ios unix arm64 libc hosted wordsize64"},
		{targetOf("windows/amd64", LayerLibc), "windows amd64 libc hosted wordsize64"},
		{targetOf("freestanding/amd64", ""), "amd64 freestanding wordsize64"},
		{targetOf("wasip1/wasm32", LayerSys), "wasip1 wasm32 sys hosted wordsize32"},
		{targetOf("js/wasm32", LayerSys), "js wasm32 sys hosted wordsize32"},
		{Target{System: "linux", Processor: "amd64", Layer: LayerSys, Tags: []string{"mine", "linux"}, Test: true}, "linux unix amd64 sys hosted test wordsize64 mine"},
	} {
		var got []string
		for _, word := range words {
			if tt.target.holds(word) {
				got = append(got, word)
			}
		}
		if s := strings.Join(got, " "); s != tt.want {
			t.Errorf("%s with the layer %s: %s, want %s", tt.target, tt.target.Layer, s, tt.want)
		}
	}
}

// TestParseTags reads the flag -tags.
// covers: VR-2133 VR-3297
func TestParseTags(t *testing.T) {
	for _, tt := range []struct{ list, want, wrong string }{
		{"", "", "none"},
		{"b,a,b", "a b", "none"},
		{"v1.2,naïve,x_y,386", "386 naïve v1.2 x_y", "none"},
		{"a,,b", "", ""},
		{"a, b", "", " b"},
		{"a-b", "", "a-b"},
		{"a,linux", "", "linux"},
		{"windows", "", "windows"},
		{"test", "", "test"},
	} {
		tags, err := ParseTags(tt.list)
		if tt.wrong != "none" {
			if meta := wantError(t, err, TagBadTags, "ParseTags.BadTags"); meta["word"] != tt.wrong {
				t.Errorf("%q: the word is %q, want %q", tt.list, meta["word"], tt.wrong)
			}
		} else if err != nil || strings.Join(tags, " ") != tt.want {
			t.Errorf("%q: %q, %v; want %q", tt.list, tags, err, tt.want)
		}
	}
}

// TestLinesAndNames checks which files a build takes, by the endings of the names and the lines together: a program, a
// package of its module, the tests, and the assembly.
// covers: VR-2134 VR-2132 VR-3298
func TestLinesAndNames(t *testing.T) {
	dir := t.TempDir()
	for name, line := range map[string]string{
		"a.vare":              "",
		"b_linux.vare":        "arm64 || fast",
		"c_linux_arm64.vare":  "!android",
		"d_darwin.vare":       "!ios",
		"e.vare":              "unix && !linux",
		"f.vare":              "freestanding",
		"g_hosted.vare":       "sys && fast",
		"h.vare":              "test",
		"i_test.vare":         "!android",
		"j_libc_android.vare": "android && linux && unix",
	} {
		if line != "" {
			line = "//vare:build " + line + "\n\n"
		}
		write(t, dir, name, line+"package p\n")
	}
	write(t, dir, "k_amd64.s", "// one\n//vare:build fast\n.text\n")
	for _, tt := range []struct {
		config Config
		tests  bool
		want   string
	}{
		{Config{Target: "linux/amd64"}, false, "a"},
		{Config{Target: "linux/amd64", Tags: []string{"fast"}}, false, "a b_linux k_amd64.s"},
		{Config{Target: "linux/amd64", Tags: []string{"fast"}, Layer: LayerSys}, false, "a b_linux g_hosted k_amd64.s"},
		{Config{Target: "linux/amd64"}, true, "a h i_test"},
		{Config{Target: "linux/arm64"}, false, "a b_linux c_linux_arm64"},
		{Config{Target: "android/arm64"}, true, "a b_linux h j_libc_android"},
		{Config{Target: "darwin/arm64"}, false, "a d_darwin e"},
		{Config{Target: "ios/arm64"}, false, "a e"},
		{Config{Target: "freestanding/amd64"}, false, "a f"},
	} {
		ld := &loader{target: tt.config.target(tt.tests)}
		files, err := ld.sources(dir, tt.tests)
		if err != nil || len(files.wrong) > 0 {
			t.Fatalf("%+v: %v, %v", tt.config, err, files.wrong)
		}
		var got []string
		for _, key := range slices.Concat(files.source, files.assembly) {
			got = append(got, strings.TrimSuffix(filepath.Base(key.name), SourceExt))
		}
		if s := strings.Join(got, " "); s != tt.want {
			t.Errorf("%s, layer %q, tags %q, tests %v: %s, want %s", tt.config.Target, tt.config.Layer, tt.config.Tags, tt.tests, s, tt.want)
		}
	}
}

// TestWrongLines has the diagnostics of the lines of a program: in its own package, in one of the library, and in an
// assembly file; and a file that is named itself, whose line does not count.
// covers: VR-3296 VR-3299
func TestWrongLines(t *testing.T) {
	dir := asmProgram(t, map[string]string{
		"main.vare":    "package main\n\nimport _ \"q\"\n\nvar x int = \"not checked\"\n\nfunc main() {}\n",
		"a.vare":       "// a\n//vare:build linux &&\n\npackage main\n",
		"b.vare":       "//vare:build linux && !linux\n\npackage other\n",
		"c_amd64.s":    "//vare:build amd64\n//vare:build linux\n",
		"d.vare":       "package main\n\n//vare:build linux\nfunc f() {}\n",
		"e_linux.vare": "//vare:build darwin\n\nthis is not read\n",
	})
	std := fstest.MapFS{"q/q.vare": {Data: []byte("package q\n")}, "q/r.vare": {Data: []byte("//vare:build !\npackage q\n")}}
	set := source.NewSet()
	var diags source.Diagnostics
	if _, err := (&Config{Std: std, Target: "linux/amd64"}).Load(dir, set, &diags); err != nil {
		t.Fatal(err)
	}
	want := `a.vare:2:22: the line //vare:build: unexpected end of expression
b.vare:1:1: the line //vare:build is true for no build, whatever its words are
c_amd64.s:2:1: a file has one line //vare:build: join the two expressions with && or || (SPEC §24.4)
d.vare:3:1: the line //vare:build is not before the package clause
std/q/r.vare:1:15: the line //vare:build: unexpected end of expression
`
	if got := strings.ReplaceAll(diagnostics(t, set, &diags), dir+"/", ""); got != want {
		t.Errorf("diagnostics:\n%swant:\n%s", got, want)
	}

	own := write(t, dir, "own_darwin.vare", "//vare:build android\n\npackage main\n\nfunc main() {}\n")
	set, diags = source.NewSet(), source.Diagnostics{}
	if pkgs, err := (&Config{Std: std}).Load(own, set, &diags); err != nil || diags.Len() > 0 || len(pkgs) != 1 || len(pkgs[0].Files) != 1 {
		t.Errorf("a file by its name: %v\n%s", err, diagnostics(t, set, &diags))
	}
}

// TestTagsInTheCache: a build with other tags is another program, and a change of a file that the line keeps out of the
// build is a change of an input. (VR-2135 has the manifest of a build too, which comes with step 32.3.)
func TestTagsInTheCache(t *testing.T) {
	nativeOnly(t)
	dir := asmProgram(t, map[string]string{
		"main.vare": "package main\n\nfunc main() { println(name) }\n",
		"a.vare":    "//vare:build fast\n\npackage main\n\nconst name = \"fast\"\n",
		"b.vare":    "//vare:build !fast\n\npackage main\n\nconst name = \"slow\"\n",
	})
	opts := Options{Dir: dir, Backend: BackendNative, Cache: filepath.Join(t.TempDir(), "cache")}
	slow, _ := cachedBuild(t, opts)
	opts.Loader.Tags = []string{"fast"}
	fast, cached := cachedBuild(t, opts)
	if cached || string(fast) == string(slow) {
		t.Errorf("the build with a tag comes from the cache (%v) or is the same", cached)
	}
	if _, cached = cachedBuild(t, opts); !cached {
		t.Errorf("the second build with the tag does not come from the cache")
	}
	write(t, dir, "b.vare", "//vare:build !fast || never\n\npackage main\n\nconst name = \"slow\"\n")
	if _, cached = cachedBuild(t, opts); cached {
		t.Errorf("a file that was kept out changed its line, and the build comes from the cache")
	}
}

// TestUnixFiles checks the build constraints of Unix sources. The suffix
// itself selects no platforms. Desktop services exclude mobile targets.
//
// covers: VR-3289
func TestUnixFiles(t *testing.T) {
	linux, darwin, free := targetOf("linux/arm64", ""), targetOf("darwin/arm64", ""), targetOf(TargetFreestanding, "")
	android := targetOf("android/arm64", "")
	ios, simulator := targetOf(TargetIOS, ""), targetOf(TargetSimulator, "")
	root := filepath.Join("..", "..", "std")
	files := 0
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := strings.TrimSuffix(strings.TrimSuffix(d.Name(), SourceExt), "_test")
		if d.IsDir() || !strings.HasSuffix(d.Name(), SourceExt) || !strings.HasSuffix(name, "_unix") {
			return nil
		}
		files++
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		// Mobile systems have their own zone data. Dynamic loading and
		// account lookup are desktop APIs (SPEC §§17.8–17.9).
		mobile := true
		switch filepath.ToSlash(rel) {
		case "time/zoneinfo_unix.vare", "time/zoneinfo_unix_test.vare",
			"dynlib/loader_unix.vare", "os/user/lookup_unix.vare":
			mobile = false
		}
		for _, tt := range []struct {
			target Target
			want   bool
		}{
			{linux, true}, {darwin, true}, {free, false},
			{android, mobile}, {ios, mobile}, {simulator, mobile},
		} {
			if ok, wrong := tt.target.belongs(content); ok != tt.want || wrong != nil {
				t.Errorf("%s belongs to a build for %s: %t, want %t (%v)", path, tt.target, ok, tt.want, wrong)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if files < 9 {
		t.Errorf("%d files: the test does not find them", files)
	}
}
