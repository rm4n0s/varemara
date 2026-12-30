package build

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/hosttest"
)

func driveC(t *testing.T, dir string) Options {
	t.Helper()
	root := t.TempDir()
	return Options{Dir: dir, CC: hosttest.OpenCC(t, "clang"), Backend: BackendC, Output: filepath.Join(root, "app"), Keep: filepath.Join(root, "kept"), units: &cDriver{}}
}

func runDriver(t *testing.T, o Options) *Result {
	t.Helper()
	res, err := Build(o)
	if err != nil || res.Diags.Len() != 0 {
		t.Fatalf("%v\n%s", err, diagnostics(t, res.Set, res.Diags))
	}
	return res
}

func inspectCC(t *testing.T, o *Options, script string) {
	t.Helper()
	t.Setenv("REAL_CC", o.CC)
	t.Setenv("RETAIN", o.Keep)
	o.CC = write(t, t.TempDir(), "clang", "#!/bin/sh\nset -eu\n"+script+"\nexec \"$REAL_CC\" \"$@\"\n")
	if err := os.Chmod(o.CC, 0700); err != nil {
		t.Fatal(err)
	}
}

// covers c: VR-3494
func TestCDriverInputs(t *testing.T) {
	dir := treeInputs(t)
	write(t, dir, "value.vare", "package main\nvar count int\n")
	o := driveC(t, dir)
	o.Manifest = true
	o.Debug = true
	seen := map[string]int{}
	o.units.emitted = func(file string) { seen[file]++ }
	record := filepath.Join(t.TempDir(), "link")
	t.Setenv("RECORD", record)
	inspectCC(t, &o, `
for arg in "$@"; do
 case "$arg" in
 ./*.c)
  cmp "$arg" "$RETAIN/$arg"
  if [ ! -e checked ]; then
   find . -name '*.h' -print | while IFS= read -r h;do cmp "$h" "$RETAIN/$h" || exit 1;done
   touch checked
  fi ;;

 esac
done
case " $* " in
 *" -c "*) ;;
 *) for arg in "$@"; do case "$arg" in */objects/*.o) echo "$arg" >>"$RECORD";; esac;done ;;
esac`)
	res := runDriver(t, o)
	runTreeProgram(t, o.Output, "embedded-value 42\n")
	data, err := os.ReadFile(record)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		_, file, ok := strings.Cut(line, "/objects/")
		if !ok {
			t.Fatalf("bad link input %s", line)
		}
		got = append(got, file)
	}
	var want []string
	values := 0
	for _, u := range o.units.tree.units {
		if u.Kind == "generated" && seen[u.Path] != 1 {
			t.Errorf("%s emitted %d times", u.Path, seen[u.Path])
		}
		if filepath.Base(u.Path) == "value.c" {
			values++
		}
		want = append(want, u.Path+".o")
	}
	if values != 2 || !slices.Equal(got, want) {
		t.Fatalf("same basename count %d, objects %v want %v", values, got, want)
	}
	m, err := res.Manifest(o, []string{"build"}, ManifestCompiler{})
	if err != nil {
		t.Fatal(err)
	}
	outputs := map[string]string{}
	for _, out := range m.Outputs {
		outputs[out.Path] = out.SHA256
	}
	for file, text := range o.units.tree.files {
		b, err := os.ReadFile(filepath.Join(o.Keep, file))
		if err != nil || string(b) != text || outputs["kept/"+file] != hashOf(b) {
			t.Fatalf("%s: kept or manifest mismatch, %v", file, err)
		}
	}
	if !strings.Contains(o.units.tree.files["main/main.c"], "#line") {
		t.Error("source mapping lost")
	}
}

func TestCDriverFailures(t *testing.T) {
	for _, test := range []string{"header", "compiler", "stack", "missing report", "keep"} {
		t.Run(test, func(t *testing.T) {
			o := driveC(t, treeInputs(t))
			switch test {
			case "header":
				write(t, o.Dir, "lib.h", "void transform(void);\n")
			case "compiler":
				inspectCC(t, &o, `case " $* " in *" ./support/metadata.c "*) exit 7;; esac`)
			case "keep":
				write(t, filepath.Dir(o.Keep), "kept", "occupied")
			case "missing report":
				o.Dir = "../../testdata/standalone/small"
				o.Stack = true
				inspectCC(t, &o, `case " $* " in
 *" ./main/value.c "*) "$REAL_CC" "$@"; unlink objects/main/value.c.su; exit 0;;
esac`)
			case "stack":
				o.Dir = "../../testdata/standalone/small"
				o.StackLimit = 1
			}
			res, err := Build(o)
			switch test {
			case "header":
				if err != nil || res.Diags.Len() == 0 || !strings.Contains(diagnostics(t, res.Set, res.Diags), "main.vare:") {
					t.Fatalf("header %v %s", err, diagnostics(t, res.Set, res.Diags))
				}
			case "compiler":
				wantError(t, err, TagCCFailed, "cDriver.run.CCFailed")
			case "keep":
				wantError(t, err, TagCWriteFailed, "cDriver.stage.CWriteFailed")
			case "missing report":
				meta := wantError(t, err, TagStackUsageUnread, "cDriver.objects.StackUsageUnread")
				if meta["file"] != "main/value.c" {
					t.Error(meta)
				}
			case "stack":
				if err != nil || res.Stack == nil || res.Diags.Len() == 0 {
					t.Fatalf("stack %v %s", err, diagnostics(t, res.Set, res.Diags))
				}
			}
			for _, file := range []string{o.Output, o.units.work} {
				if _, err := os.Stat(file); !os.IsNotExist(err) {
					t.Fatalf("left %s: %v", file, err)
				}
			}
		})
	}
}

func TestCDriverLibrary(t *testing.T) {
	o := driveC(t, "../../testdata/standalone/lib")
	o.Lib = LibStatic
	o.Output += ".a"
	runDriver(t, o)
	dir := filepath.Dir(o.Output)
	main := write(t, dir, "main.c", `#include "app.h"
#include <stdio.h>
int main(void) { printf("%lld\n", (long long)add(40)); return 0; }
`)
	exe := filepath.Join(dir, "client")
	if out, err := hosttest.Timed(t, 25, o.CC, main, o.Output, "-lm", "-pthread", "-o", exe).CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	runTreeProgram(t, exe, "42\n")
}

// TestSanitizerInlining keeps the stack policy specific to generated C in
// address sanitizer builds. The foreign source keeps its own optimization.
func TestSanitizerInlining(t *testing.T) {
	cc := Compiler{Path: hosttest.OpenCC(t, "clang")}
	for _, tt := range []struct {
		opts Options
		want bool
	}{
		{Options{Sanitize: true}, true},
		{Options{Threads: true}, false},
		{Options{Release: true}, false},
		{Options{}, false},
	} {
		t.Run(tt.opts.mode(), func(t *testing.T) {
			d := cDriver{opts: tt.opts, cc: cc, work: t.TempDir()}
			d.tree.units = []cUnit{{Kind: "generated", Path: "main/main.c"}, {Kind: "foreign", Path: "main/other.c"}}
			jobs, _, err := d.jobs(false)
			if err != nil {
				t.Fatal(err)
			}
			for _, job := range jobs {
				want := tt.want && job.unit.Kind == "generated"
				if slices.Contains(job.flags, "-fno-inline") != want {
					t.Errorf("%s: -fno-inline wanted %t, flags %v", job.unit.Path, want, job.flags)
				}
			}
		})
	}
}
