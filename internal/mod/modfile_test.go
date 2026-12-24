package mod

import (
	"reflect"
	"strings"
	"testing"
)

// covers: VR-0008
func TestParseModFile(t *testing.T) {
	for _, tt := range []struct {
		name string
		src  string
		want File
	}{
		{"module only", "module example.org/brake\n", File{Module: "example.org/brake"}},
		{"comments", "// the brake\n\nmodule   example.org/brake // the path\n", File{Module: "example.org/brake"}},
		{"no newline", "module m", File{Module: "m"}},
		{"one require", "module m\nrequire github.com/rm4n0s/units v1.2.0\n", File{Module: "m", Require: []Require{{"github.com/rm4n0s/units", "v1.2.0", 2}}}},
		{"block", "module m\n\nrequire (\n\ta.org/x v1.0.0 // first\n\t// nothing\n\tb.org/y v0.3.1-rc.1\n)\n", File{Module: "m", Require: []Require{{"a.org/x", "v1.0.0", 4}, {"b.org/y", "v0.3.1-rc.1", 6}}}},
		{"two blocks", "module m\nrequire (\n a v1.0.0\n)\nrequire b v1.0.0\n", File{Module: "m", Require: []Require{{"a", "v1.0.0", 3}, {"b", "v1.0.0", 5}}}},
		{"replace", "module m\nreplace a.org/x => ../x\nreplace (\n\tb.org/y => /abs/y\n\tc.org/z => vendor-ish/z\n)\n", File{Module: "m", Replace: []Replace{{"a.org/x", "../x", 2}, {"b.org/y", "/abs/y", 4}, {"c.org/z", "vendor-ish/z", 5}}}},
		{"safety", "module m\nunsafe a.org/x b.org/y\nunsafe c.org/z\nprofile safety\n", File{Module: "m", Unsafe: []string{"a.org/x", "b.org/y", "c.org/z"}, Profile: "safety"}},
		{"everything", "module m\nrequire a v1.0.0\nreplace a => ./a\nunsafe unsafe-user\nprofile safety\n", File{Module: "m", Require: []Require{{"a", "v1.0.0", 2}}, Replace: []Replace{{"a", "./a", 3}}, Unsafe: []string{"unsafe-user"}, Profile: "safety"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, errs := ParseModFile([]byte(tt.src))
			if len(errs) != 0 {
				t.Fatalf("errors: %v", errs)
			}
			if !reflect.DeepEqual(*got, tt.want) {
				t.Errorf("got %+v\nwant %+v", *got, tt.want)
			}
		})
	}
}

// Every line that is wrong is told with its line, and the rest of the file is read.
// covers: VR-0009 VR-0012
func TestParseModFileErrors(t *testing.T) {
	for _, tt := range []struct {
		name string
		src  string
		want []string // "line: message", the message cut
	}{
		{"empty", "\n// nothing\n", []string{"1: no module line"}},
		{"unknown directive", "modul wrong\n", []string{"1: unknown directive modul: expected module, require, replace, unsafe or profile"}},
		{"module words", "module a b\n", []string{"1: the line module has one path"}},
		{"module twice", "module one\nmodule two\n", []string{"2: a second module line: a vare.mod has one"}},
		{"module path", "module a/../b\n", []string{"1: invalid module path a/../b"}},
		{"module space", "module has space/../x\n", []string{"1: the line module has one path"}},
		{"require words", "module m\nrequire a\n", []string{"2: the line require has a module and a version"}},
		{"require version", "module m\nrequire a 1.0.0\nrequire b v1.0\nrequire c v1.0.0+x\n", []string{"2: invalid version 1.0.0", "3: invalid version v1.0", "4: invalid version v1.0.0+x"}},
		{"require path", "module m\nrequire a/../b v1.0.0\n", []string{"2: invalid module path a/../b"}},
		{"require twice", "module m\nrequire a v1.0.0\nrequire a v1.1.0\n", []string{"3: the module a is required twice"}},
		{"major", "module m\nrequire a v2.0.0\nrequire b/v2 v1.0.0\nrequire c/v3 v2.1.0\nrequire d/v2 v2.0.0\nrequire e/v1 v1.0.0\n", []string{
			"2: the version v2.0.0 of a needs the path a/v2: a module of version 2 or more ends its path with /v2, /v3 and so on",
			"3: the version v1.0.0 of b/v2 needs the path b:", "4: the version v2.1.0 of c/v3 needs the path c/v2:"}},
		{"replace shape", "module m\nreplace a ../a\nreplace b => \nreplace c => d e\n", []string{"2: the line replace has a module and a directory", "3: the line replace", "4: the line replace"}},
		{"replace twice", "module m\nreplace a => x\nreplace a => y\n", []string{"3: the module a is replaced twice"}},
		{"unsafe empty", "module m\nunsafe\nunsafe a b/../c\n", []string{"2: the line unsafe has import paths", "3: invalid import path b/../c"}},
		{"profile", "module m\nprofile\nprofile Safety\nprofile safety\nprofile safety\nprofile safety-2\n", []string{"2: the line profile has a name", "3: unknown profile Safety: there is safety", "5: a second profile line", "6: unknown profile safety-2: there is safety"}},
		{"open block", "module m\nrequire (\n\ta v1.0.0\n", []string{"2: the block require ( is not closed"}},
		{"unknown in block", "module m\nrequire (\n\ta\n)\n", []string{"3: the line require has a module and a version"}},
		{"stray paren", "module m\n)\n", []string{"2: unknown directive )"}},
		{"several", "frob\nmodule m\nrequire\n", []string{"1: unknown directive frob", "3: the line require"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, errs := ParseModFile([]byte(tt.src))
			var got []string
			for _, e := range errs {
				got = append(got, e.Error())
			}
			if len(got) != len(tt.want) {
				t.Fatalf("errors %q, want %q", got, tt.want)
			}
			for i := range got {
				if !strings.HasPrefix(got[i], tt.want[i]) {
					t.Errorf("error %d is %q, want it to start with %q", i, got[i], tt.want[i])
				}
			}
		})
	}
}

// The offset of an error is where its line starts.
func TestParseModFileOffsets(t *testing.T) {
	_, errs := ParseModFile([]byte("module m\n\nfrob x\nmodule\n"))
	if len(errs) != 2 || errs[0].Offset != 10 || errs[1].Offset != 17 || errs[0].Line != 3 || errs[1].Line != 4 {
		t.Errorf("errors %+v", errs)
	}
}

// What is written is read as the same: the profile lines are kept, the order of the lines too, a single require is a line and several are a block.
// covers: VR-0011
func TestModFileFormat(t *testing.T) {
	src := "// comment\nmodule example.org/brake\nrequire (\n\tb.org/y v0.3.1-rc.1\n\ta.org/x v1.0.0\n)\nreplace a.org/x => ../x\nunsafe a.org/x b.org/y\nunsafe c.org/z\nprofile safety\n"
	f, errs := ParseModFile([]byte(src))
	if len(errs) != 0 {
		t.Fatal(errs)
	}
	text := string(f.Format())
	want := "module example.org/brake\n\nrequire (\n\tb.org/y v0.3.1-rc.1\n\ta.org/x v1.0.0\n)\n\nreplace a.org/x => ../x\n\nunsafe a.org/x b.org/y c.org/z\n\nprofile safety\n"
	if text != want {
		t.Errorf("written:\n%s\nwant:\n%s", text, want)
	}
	g, errs := ParseModFile([]byte(text))
	if len(errs) != 0 {
		t.Fatal(errs)
	}
	// The lines move, and nothing else changes.
	for _, m := range []*File{f, g} {
		for i := range m.Require {
			m.Require[i].Line = 0
		}
		for i := range m.Replace {
			m.Replace[i].Line = 0
		}
	}
	if !reflect.DeepEqual(f, g) {
		t.Errorf("read again: %+v, was %+v", g, f)
	}
	if again := string(g.Format()); again != text {
		t.Errorf("written twice:\n%s", again)
	}
	one, _ := ParseModFile([]byte("module m\nrequire (\n\ta v1.0.0\n)\nreplace (\n\tb => c\n)\n"))
	if got, want := string(one.Format()), "module m\n\nrequire a v1.0.0\n\nreplace b => c\n"; got != want {
		t.Errorf("written:\n%s\nwant:\n%s", got, want)
	}
	if dir, ok := one.Replacement("b"); !ok || dir != "c" {
		t.Errorf("Replacement(b) = %q, %v", dir, ok)
	}
	if _, ok := one.Replacement("a"); ok {
		t.Error("a is not replaced")
	}
}

func TestValidPath(t *testing.T) {
	for p, ok := range map[string]bool{"a": true, "github.com/rm4n0s/units": true, "a/v2": true, "a_b/c-d/e~f": true, "": false, "a//b": false, "/a": false, "a/": false, "a/./b": false, "a/../b": false, "a b": false, "a:b": false, "é/ü": true} {
		if got := ValidPath(p); got != ok {
			t.Errorf("ValidPath(%q) = %v, want %v", p, got, ok)
		}
	}
}
