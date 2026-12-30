package build

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// covers c: VR-3496
func TestCObjectReuse(t *testing.T) {
	o := driveC(t, treeInputs(t))
	var err error
	if o.Cache, err = LocalCache(o.Dir); err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(t.TempDir(), "compile")
	t.Setenv("LOG", log)
	inspectCC(t, &o, `case " $* " in
 *" -c "*) for arg in "$@"; do case "$arg" in ./*.c) echo "$arg" >>"$LOG";; esac;done ;;
 esac`)
	build := func(want string) []string {
		t.Helper()
		if err := os.WriteFile(log, nil, 0600); err != nil {
			t.Fatal(err)
		}
		runDriver(t, o)
		runTreeProgram(t, o.Output, want)
		b, err := os.ReadFile(log)
		if err != nil {
			t.Fatal(err)
		}
		files := strings.Fields(string(b))
		slices.Sort(files)
		t.Logf("compiled %d units", len(files))
		return files
	}
	const original = "embedded-value 42\n"
	cold := build(original)
	if len(cold) < 5 {
		t.Fatal("missing cold compilations", cold)
	}
	if warm := build(original); len(warm) != 0 {
		t.Fatalf("warm compilation: %v", warm[:min(6, len(warm))])
	}
	write(t, filepath.Join(o.Dir, "inner"), "amount.inc", "#define ADD 9\n")
	const changed = "embedded-value 49\n"
	if miss := build(changed); len(miss) != 2 || !strings.Contains(miss[0], "lib.c") || !strings.Contains(miss[1], "glue.c") {
		t.Fatalf("header misses %v", miss)
	}
	for _, change := range []string{"environment", "compiler", "debug", "disabled", "unwritable"} {
		switch change {
		case "environment":
			t.Setenv("CPATH", t.TempDir())
		case "compiler":
			data, err := os.ReadFile(o.CC)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(o.CC, append(data, []byte("\n# second compiler\n")...), 0700); err != nil {
				t.Fatal(err)
			}
		case "debug":
			o.Debug = true
		case "disabled":
			o.Cache = ""
		case "unwritable":
			o.Cache = write(t, t.TempDir(), "file", "read only")
		}
		if misses := build(changed); !slices.Equal(cold, misses) {
			t.Fatalf("%s: %d of %d compiled", change, len(misses), len(cold))
		}
	}
	dir, err := LocalCache(o.Dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := CleanCache(dir); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, cObjectsDir)); !os.IsNotExist(err) {
		t.Fatal(err)
	}
}

func TestCObjectStorage(t *testing.T) {
	root := t.TempDir()
	j := cJob{key: "sample", cacheFile: filepath.Join(root, "entry"), object: write(t, root, "a.c.o", "object")}
	j.store(true)
	if j.restore(true) {
		t.Fatal("used missing stack information")
	}
	write(t, root, "a.c.su", "frame")
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() { j.store(true) })
	}
	wg.Wait()
	out := j
	out.object = filepath.Join(root, "b.c.o")
	if !out.restore(true) || out.restore(false) {
		t.Fatal("wrong stack mode")
	}
	for path, want := range map[string]string{out.object: "object", out.stackFile(): "frame"} {
		got, err := os.ReadFile(path)
		if err != nil || string(got) != want {
			t.Fatalf("%s: %v %s", path, err, got)
		}
	}
	old := time.Now().Add(-2 * cacheAge)
	if err := os.Chtimes(j.cacheFile, old, old); err != nil {
		t.Fatal(err)
	}
	if out.restore(true) {
		t.Fatal("expired hit")
	}
	j.store(true)
	b, err := os.ReadFile(j.cacheFile)
	if err != nil {
		t.Fatal(err)
	}
	b[len(b)-1] ^= 1
	if err := os.WriteFile(j.cacheFile, b, 0600); err != nil {
		t.Fatal(err)
	}
	if out.restore(true) {
		t.Fatal("corrupt hit")
	}
	j.store(true)
	out.key = "other"
	if out.restore(true) {
		t.Fatal("wrong identity")
	}
}

func TestCObjectInputs(t *testing.T) {
	o := driveC(t, ".")
	o.Cache = t.TempDir()
	cc, err := FindCC(o.CC)
	if err != nil {
		t.Fatal(err)
	}
	d := &cDriver{work: t.TempDir(), cc: Compiler{Path: cc}, opts: o}
	d.tree.target = targetOf(hostTarget(), "")
	d.tree.files = map[string]string{"app.c": "#include <choice.h>\nint f(void){return VALUE;}\n"}
	write(t, d.work, "app.c", d.tree.files["app.c"])
	a, b := t.TempDir(), t.TempDir()
	write(t, b, "choice.h", "#define VALUE 11\n")
	key := func(dir, other string, extra ...string) string {
		t.Helper()
		j := cJob{unit: cUnit{Path: "app.c", Kind: "foreign"}, flags: append([]string{"-I", dir, "-I", other}, extra...)}
		d.cache().prepare(&j)
		return j.key
	}
	first := key(a, b)
	if first == "" || key(a, b) != first {
		t.Fatal("no stable key")
	}
	write(t, a, "choice.h", "#define VALUE 22\n")
	next := key(a, b)
	if first == next || key(b, a) == next {
		t.Fatal("missed earlier candidate or changed search order")
	}
	for _, flag := range []string{"-fsanitize=address", "-O2", "-DCPU_TEST=1"} {
		if k := key(a, b, flag); k == "" || k == next {
			t.Error(flag, k)
		}
	}
	d.opts.Sysroot = "different SDK"
	if key(a, b) == next {
		t.Fatal("sdk")
	}
	d.tree.files["app.c"] = "const char *v=__TIME__;"
	if key(a, b) != "" {
		t.Fatal("nondeterministic source")
	}
	d.opts.Checked = true
	if d.cache() != nil {
		t.Fatal("checked hit")
	}
	d.opts.Checked = false
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	d.opts.Context = ctx
	d.tree.files["app.c"] = "int value;"
	if key(a, b) != "" {
		t.Fatal("cancelled entry")
	}
}

func TestCObjectLibraryAndStack(t *testing.T) {
	for _, kind := range []string{"library", "stack"} {
		t.Run(kind, func(t *testing.T) {
			o := driveC(t, "../../testdata/standalone/small")
			if kind == "library" {
				o.Lib = LibStatic
				o.Output += ".a"
				o.Dir = "../../testdata/standalone/lib"
			} else {
				o.Stack = true
			}
			o.Cache = t.TempDir()
			log := filepath.Join(t.TempDir(), "compile")
			t.Setenv("LOG", log)
			inspectCC(t, &o, `case " $* " in
 *" -c "*" ./main/"*) echo compiled >>"$LOG";;
esac`)
			runDriver(t, o)
			runDriver(t, o)
			data, err := os.ReadFile(log)
			if err != nil {
				t.Fatal(err)
			}
			want := 1
			if kind == "stack" {
				want = 2
			}
			if strings.Count(string(data), "compiled") != want {
				t.Fatalf("expected %d compilations of app units over two runs, saw %s", want, data)
			}
		})
	}
}
