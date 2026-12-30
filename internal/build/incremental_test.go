package build

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// covers c: VR-3497
func TestIncrementalC(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "vare.mod", "module example.org/edits\n")
	write(t, dir, "main.vare", "package main\nfunc main(){println(label(), get().value)}\n")
	write(t, dir, "item.vare", "package main\ntype Item struct {value int}\nfunc get() Item {return Item{value: 42}}\n")
	label := func(dir, s string) {
		write(t, dir, "label.vare", fmt.Sprintf("package main\nfunc label() string {return %q}\n", s))
	}
	label(dir, "original response")
	o := driveC(t, dir)
	o.Cache = t.TempDir()
	record := filepath.Join(t.TempDir(), "record")
	t.Setenv("LOG", record)
	inspectCC(t, &o, `case " $* " in
 *" -c "*) for arg in "$@"; do case "$arg" in ./*.c) echo "$arg" >>"$LOG";; esac;done ;;
 *" -o "*) echo link >>"$LOG";;
 esac`)
	build := func(t *testing.T, want string) []string {
		t.Helper()
		write(t, filepath.Dir(record), "record", "")
		o.Timings = NewTimings()
		runDriver(t, o)
		runTreeProgram(t, o.Output, want+" 42\n")
		b, err := os.ReadFile(record)
		if err != nil {
			t.Fatal(err)
		}
		files := strings.Fields(string(b))
		if len(files) == 0 || files[len(files)-1] != "link" {
			t.Fatalf("missing link %s", b)
		}
		files = files[:len(files)-1]
		slices.Sort(files)
		var timings strings.Builder
		if err := o.Timings.Print(&timings); err != nil {
			t.Fatal(err)
		}
		last := -1
		n := len(o.units.tree.units)
		for _, line := range []string{"write C", "lookup C", "compile C", "link", fmt.Sprintf("C units %d hits %d misses %d", n, n-len(files), len(files)), "total"} {
			idx := strings.Index(timings.String(), line)
			if idx <= last {
				t.Fatalf("missing or out of order %s in %s, jobs %v", line, timings.String(), files)
			}
			last = idx
		}
		return files
	}
	cold := build(t, "original response")
	if len(cold) < 4 {
		t.Fatalf("cold inputs %v", cold)
	}
	changed := "edited result"
	for _, tc := range []struct {
		name, want string
		edit       func()
		files      []string
	}{
		{"warm", "original response", func() {}, nil},
		{"body", changed, func() { label(dir, changed) }, []string{"./main/label.c"}},
		{"layout", changed, func() {
			write(t, dir, "item.vare", "package main\ntype Item struct {pad int; value int}\nfunc get() Item {return Item{value: 42}}\n")
		}, []string{"./main/item.c", "./main/main.c"}},
		{"addition", changed, func() { write(t, dir, "start.vare", "package main\nfunc init(){println(73)}\n") }, nil},
		{"deletion", changed, func() {
			if err := os.Remove(filepath.Join(dir, "start.vare")); err != nil {
				t.Fatal(err)
			}
		}, nil},
		{"link", changed, func() { o.Output = filepath.Join(t.TempDir(), "second") }, nil},
		{"application", "other app", func() {
			o.Dir = t.TempDir()
			write(t, o.Dir, "vare.mod", "module example.org/another\n")
			write(t, o.Dir, "main.vare", "package main\nfunc main(){println(label(), 42)}\n")
			label(o.Dir, "other app")
		}, nil},
	} {
		t.Log(tc.name)
		tc.edit()
		if tc.name == "addition" {
			tc.want = "73\n" + tc.want
		}
		got := build(t, tc.want)
		switch tc.name {
		case "addition":
			if !slices.Contains(got, "./main/start.c") {
				t.Errorf("missing added file %v", got)
			}
		case "application":
			if !slices.Contains(got, "./main/main.c") || len(got) >= len(cold)/2 {
				t.Errorf("unshared runtime %v", got)
			}
		default:
			if !slices.Equal(got, tc.files) {
				t.Errorf("compiled %v, want %v", got, tc.files)
			}
		}
		clean := o
		clean.Cache, clean.Keep, clean.Timings = "", "", nil
		clean.units = &cDriver{}
		clean.Output = filepath.Join(t.TempDir(), filepath.Base(o.Output))
		runDriver(t, clean)
		runTreeProgram(t, clean.Output, tc.want+" 42\n")
	}
}
