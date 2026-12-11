package types_test

import (
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/testutil"
)

// TestErrorFiles runs every program of testdata/errors, the programs that
// must not compile, and of testdata/check, programs that the checker must
// accept: those have no marks. A program is a file, or a directory when it
// needs several files.
func TestErrorFiles(t *testing.T) {
	for _, dir := range []string{"errors", "check"} {
		files, err := filepath.Glob("../../testdata/" + dir + "/*")
		if err != nil {
			t.Fatal(err)
		}
		if len(files) == 0 {
			t.Fatalf("no program in testdata/%s", dir)
		}
		for _, path := range files {
			t.Run(dir+"/"+filepath.Base(path), func(t *testing.T) {
				marks := testutil.ErrorCheck(t, path)
				if dir == "check" && marks != 0 {
					t.Errorf("%s has %d // ERROR marks: a file of testdata/check has none", path, marks)
				}
				if dir == "errors" && marks == 0 {
					t.Errorf("%s has no // ERROR mark", path)
				}
			})
		}
	}
}

// notYet matches the diagnostic of something that a later step implements.
var notYet = regexp.MustCompile(`: not implemented yet \(step (\d+\.\d+)\)$`)

// undefinedName matches the diagnostic of a name that is not declared.
var undefinedName = regexp.MustCompile(`^undefined: (\w+)$`)

// TestTour checks the examples of SPEC §3 (testdata/parser/tour-*.vare).
// The checker cannot accept them yet: each waits for the steps listed
// here. They are also the fragments that the specification shows, not
// whole programs: most use names they do not declare, and two leave a
// variable unused. Every diagnostic of a file must be "not implemented
// yet" with one of its steps, "undefined" with one of its names, or one
// of its other messages (a package that the standard library does not
// have yet is one); and every entry of the list must still be
// needed, so that a step that implements something takes its entry off
// the list.
func TestTour(t *testing.T) {
	tours := []struct {
		file      string
		steps     string // the steps the file waits for
		undefined string // the names it uses and does not declare
		other     string // what else it gets by being a fragment, with "|" between
	}{
		{"tour-3.1.vare", "", "", "package fmt not found: it is not in the module parser and not in the standard library|package math/rand not found: it is not in the module parser and not in the standard library"},
		// The route names two types that the example does not declare.
		{"tour-3.2.vare", "", "UserRepo User sqlite UserService testing newService withUser",
			"undefined step UserService: the program has no function and no type with that name|undefined step UserRepo: the program has no function and no type with that name"},
		{"tour-3.3.vare", "", "World Vec2 Orc mem NewWorld readInput", ""},
		{"tour-3.4.vare", "10.1 10.2", "World Input Orc node", ""},
		{"tour-3.5.vare", "9.1", "Service World event", "package thread not found: it is not in the module parser and not in the standard library"},
		{"tour-3.6.vare", "", "bootPool console halt sched keyboard vfs thread shell", ""},
		// The example shows the two forms of each call one under the
		// other, with the same variable.
		{"tour-3.7.vare", "", "Orc arena n strings name mem",
			"declared and not used: o|declared and not used: s|declared and not used: m|declared and not used: up|no new variables on left side of :="},
		{"tour-3.8.vare", "7.8", "File sysRead writeInt writeString Stringer", "declared and not used: n"},
		{"tour-3.9.vare", "", "World Vec2 sort dist", ""},
		{"tour-3.10.vare", "", "World Orc", ""},
	}
	found, err := filepath.Glob("../../testdata/parser/tour-*.vare")
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != len(tours) {
		t.Errorf("%d tour files, the list has %d", len(found), len(tours))
	}

	for _, tour := range tours {
		t.Run(tour.file, func(t *testing.T) {
			set, diags := testutil.Check(t, "../../testdata/parser/"+tour.file)
			steps := map[string]bool{}
			names := map[string]bool{}
			for _, s := range strings.Fields(tour.steps) {
				steps[s] = false
			}
			for _, n := range strings.Fields(tour.undefined) {
				names[n] = false
			}
			others := map[string]bool{}
			if tour.other != "" {
				for _, msg := range strings.Split(tour.other, "|") {
					others[msg] = false
				}
			}
			for _, d := range diags {
				if m := notYet.FindStringSubmatch(d.Msg); m != nil {
					if _, listed := steps[m[1]]; listed {
						steps[m[1]] = true
						continue
					}
				}
				if m := undefinedName.FindStringSubmatch(d.Msg); m != nil {
					if _, listed := names[m[1]]; listed {
						names[m[1]] = true
						continue
					}
				}
				if _, listed := others[d.Msg]; listed {
					others[d.Msg] = true
					continue
				}
				t.Errorf("%s: %s", set.Position(d.Pos), d.Msg)
			}
			var stale []string
			for s, seen := range steps {
				if !seen {
					stale = append(stale, "step "+s)
				}
			}
			for n, seen := range names {
				if !seen {
					stale = append(stale, "name "+n)
				}
			}
			for msg, seen := range others {
				if !seen {
					stale = append(stale, "\""+msg+"\"")
				}
			}
			sort.Strings(stale)
			if len(stale) > 0 {
				t.Errorf("the list has entries that no diagnostic needs any more: %s", strings.Join(stale, ", "))
			}
		})
	}
}
