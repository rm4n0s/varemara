package build

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/rm4n0s/varemara/internal/cgen"
	"github.com/rm4n0s/varemara/internal/hosttest"
)

func gatherTree(t *testing.T, opts Options) *cTree {
	t.Helper()
	opts.project = &cTree{}
	res, err := Build(opts)
	if err != nil || res.Diags.Len() > 0 {
		t.Fatalf("%v %s", err, diagnostics(t, res.Set, res.Diags))
	}
	return opts.project
}

func treeInputs(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	put(t, root, map[string]string{
		"app/vare.mod": "module example.org/app\nrequire example.org/dep v1.0.0\nreplace example.org/dep => ../dep\n",
		"app/main.vare": `//vare:include "lib.h"
package main

import "example.org/dep"

//vare:extern transform
func transform(value int64) int64

func main() {
	println(dep.Label(), transform(40))
}
`,
		"app/lib.h":            "#include <stdint.h>\n#include \"inner/config.h\"\nint64_t transform(int64_t value);\n",
		"app/inner/config.h":   "#include \"amount.inc\"\n",
		"app/inner/amount.inc": "#define ADD 2\n",
		"app/lib.c":            "#include \"lib.h\"\nint64_t transform(int64_t value) { return value+ADD; }\n",
		"dep/vare.mod":         "module example.org/dep\n",
		"dep/value.vare":       "package dep\nfunc Label() string {return \"embedded-value\"}\n",
		"dep/LICENSE":          "Local dependency notice.\n",
	})
	return filepath.Join(root, "app")
}

// covers c: VR-3491
func TestCProjectInputs(t *testing.T) {
	for _, name := range []string{"foreign", "assembly"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := treeInputs(t)
			want := "embedded-value 42\n"
			if name == "assembly" {
				dir = "../../testdata/run/16.3-asm"
				b, err := os.ReadFile(dir + "/want.txt")
				if err != nil {
					t.Fatal(err)
				}
				want = string(b)
			}
			opts := Options{Dir: dir, Backend: BackendC, Output: filepath.Join(t.TempDir(), "old")}
			res, err := Build(opts)
			if err != nil || res.Diags.Len() != 0 {
				t.Fatalf("%v %s", err, diagnostics(t, res.Set, res.Diags))
			}
			runTreeProgram(t, opts.Output, want)
			tree := gatherTree(t, opts)
			for _, file := range []string{"notices/varemara/LICENSE", "notices/varemara/NOTICE", "notices/varemara/third_party/go/LICENSE", "support/metadata.c"} {
				if tree.files[file] == "" {
					t.Error("missing", file)
				}
			}
			switch name {
			case "foreign":
				for _, file := range []string{"deps/example.org/dep/local/value.c", "foreign/main/inner/config.h", "foreign/main/inner/amount.inc", "support/adapters/main/glue.c", "notices/deps/example.org/dep/local/LICENSE"} {
					if !tree.has(file) {
						t.Error("missing", file)
					}
				}
				if strings.Count(tree.files["deps/example.org/dep/local/value.c"], "embedded-value") != 1 ||
					strings.Contains(tree.files["support/metadata.c"], "embedded-value") {
					t.Error("the private literal must occur only in its owning dependency")
				}
			case "assembly":
				if !strings.Contains(tree.files["assembly/main/count_"+runtime.GOARCH+".s"], "count_calls:") {
					t.Error("missing editable assembly")
				}
			}
			for file, text := range tree.files {
				if filepath.IsAbs(file) || strings.Contains(text, dir) || strings.HasSuffix(file, ".o") || strings.HasSuffix(file, ".a") {
					t.Errorf("not portable: %s", file)
				}
			}
			buildTreeInputs(t, tree, want)
		})
	}
}

func runTreeProgram(t *testing.T, exe, want string) {
	t.Helper()
	cmd := hosttest.Timed(t, 15, exe)
	cmd.Env = append(os.Environ(), "VAREMARA_PRINT_FD=1")
	if out, err := cmd.CombinedOutput(); err != nil || string(out) != want {
		t.Fatalf("%v: %q, want %q", err, out, want)
	}
}

func buildTreeInputs(t *testing.T, tree *cTree, want string) {
	t.Helper()
	tmp := t.TempDir()
	put(t, tmp, tree.files)
	cc, err := FindCC("")
	if err != nil {
		t.Fatal(err)
	}
	var objects []string
	for _, u := range tree.units {
		object := u.Path + ".o"
		flags := cgen.Flags(false)
		switch u.Kind {
		case "adapter", "foreign":
			flags = []string{"-std=gnu11", "-I" + u.Include}
		case "assembly":
			flags = nil
		}
		c := hosttest.Timed(t, 30, cc, append(flags, "-I.", "-c", u.Path, "-o", object)...)
		c.Dir = tmp
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("%s: %v\n%s", u.Path, err, out)
		}
		objects = append(objects, object)
	}
	exe := filepath.Join(tmp, "app")
	c := hosttest.Timed(t, 60, cc, append(objects, "-pthread", "-lm", "-o", exe)...)
	c.Dir = tmp
	if out, err := c.CombinedOutput(); err != nil {
		t.Fatalf("link %v\n%s", err, out)
	}
	runTreeProgram(t, exe, want)
}

func TestCProjectInputErrors(t *testing.T) {
	tree := &cTree{}
	wantError(t, tree.moduleNotices(os.DirFS(filepath.Join(t.TempDir(), "absent")), "notices"), tagReadNoticeDir, "cTree.moduleNotices."+tagReadNoticeDir)
	wantError(t, tree.moduleNotices(failingFS{fstest.MapFS{"LICENSE": {}}}, "notices"), tagReadNoticeFile, "cTree.moduleNotices."+tagReadNoticeFile)
	if err := tree.add("a.c", ""); err != nil {
		t.Fatal(err)
	}
	wantError(t, tree.add("../b", ""), tagTreePath, "cTree.add."+tagTreePath)
	wantError(t, tree.add("A.c", ""), tagTreeCollision, "cTree.add."+tagTreeCollision)
	wantError(t, tree.notices(failingFS{fstest.MapFS{"LICENSE": {}}}), tagReadNotices, "cTree.notices."+tagReadNotices)
	for _, tc := range []struct{ name, tag, route string }{
		{"VARIABLE", tagTreeInclude, "cTree.includes"},
		{"\"../out\"", tagTreeEscape, "cTree.includes"},
		{"\"missing.h\"", tagReadProjectFile, "cTree.includes->cTree.local"},
	} {
		err := tree.includes(t.TempDir(), "foreign/main", "", "api.c", "#include "+tc.name)
		wantError(t, err, tc.tag, tc.route+"."+tc.tag)
	}
}
