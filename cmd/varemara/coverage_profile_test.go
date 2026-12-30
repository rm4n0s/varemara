package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/lower"
)

func requireCommandRoute(t *testing.T, err error, route string) {
	t.Helper()
	e, ok := errors.FromError(err)
	if !ok {
		t.Fatalf("want route %s, got %T: %v", route, err, err)
	}
	if !e.HasRoute(route) {
		t.Fatalf("got %s, want %s", e.Route(), route)
	}
}

// A run that wrote nothing must leave previous profiles intact. A successful
// run replaces only the files whose process numbers match the pattern.
func TestProcessProfiles(t *testing.T) {
	for _, tt := range []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{"no output", nil, []string{"part-7.cov"}},
		{"two writers", map[string]string{"part-12.cov": "A", "part-2.cov": "B"}, []string{"part-12.cov", "part-2.cov"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			t.Chdir(dir)
			const pattern = "part-%p.cov"
			keep := map[string]string{"part-x.cov": "unrelated", "part-7.cov.old": "copy", "other-1.cov": "other", "part-4294967296.cov": "too large"}
			putFiles(t, dir, keep)
			putFiles(t, dir, map[string]string{"part-7.cov": "old"})
			c, err := newCoverOutput(pattern)
			if err != nil {
				t.Fatal(err)
			}
			defer c.discard()
			if c.file() != filepath.Join(c.Temp, pattern) {
				t.Fatalf("temporary path %q", c.file())
			}
			putFiles(t, c.Temp, tt.files)
			if got := c.files(); len(got) != len(tt.files) {
				t.Fatalf("temporary files %v", got)
			}
			if err := c.commit(); err != nil {
				t.Fatal(err)
			}
			if got := coverFiles(pattern); !slices.Equal(got, tt.want) {
				t.Fatalf("profiles %v, want %v", got, tt.want)
			}
			for k, v := range tt.files {
				keep[k] = v
			}
			if len(tt.files) == 0 {
				keep["part-7.cov"] = "old"
			}
			for k, v := range keep {
				data, err := os.ReadFile(k)
				if err != nil || string(data) != v {
					t.Errorf("%s = %q, %v, want %q", k, data, err, v)
				}
			}
		})
	}
}

func TestProfilePaths(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	putFiles(t, dir, map[string]string{"single": "old", "busy-1/file": "occupied"})
	for _, tt := range []struct {
		name string
		want []string
	}{
		{"single", []string{"single"}}, {"missing", nil}, {"missing/multi-%p", nil},
	} {
		if got := coverFiles(tt.name); !slices.Equal(got, tt.want) {
			t.Errorf("%s: %v, want %v", tt.name, got, tt.want)
		}
	}
	single, err := newCoverOutput("single")
	if err != nil {
		t.Fatal(err)
	}
	defer single.discard()
	if got := single.files(); len(got) != 0 {
		t.Errorf("unwritten profile %v", got)
	}
	if err := single.commit(); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile("single"); err != nil || string(data) != "old" {
		t.Fatalf("previous profile %q: %v", data, err)
	}
	_, err = newCoverOutput("missing/part-%p")
	requireCommandRoute(t, err, "newCoverOutput.ProfileWriteFailed")
	multi, err := newCoverOutput("busy-%p")
	if err != nil {
		t.Fatal(err)
	}
	defer multi.discard()
	putFiles(t, multi.Temp, map[string]string{"busy-2": "new"})
	requireCommandRoute(t, multi.commit(), "coverOutput.commit.ProfileWriteFailed")
}

func TestMergeConditionProfiles(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	const places = "1.1,1.2;1.6,1.7"
	profile := func(bits int, ways string) string {
		return fmt.Sprintf("mode: mcdc\nshop/a.vare:1.1,1.7 1 1\nshop/a.vare:1.1,1.7 decision 1 1\nshop/a.vare:1.1,1.7 mcdc %d %s %s\nshop/a.vare:2.1,2.2 decision 0 1\n", bits, places, ways)
	}
	const ways = "F-:F;TF:F;TT:T"
	putFiles(t, dir, map[string]string{
		"vare.mod": "module shop\n", "a.vare": "a && b\nx\n",
		"left": profile(5, ways), "right": profile(2, ways), "different": profile(1, "TT:T;TF:F;F-:F"),
		"empty": "mode: statement\n", "none": profile(0, "-"),
		"switch": "mode: decision\nshop/a.vare:2.1,2.2 case 1.1 1\nshop/a.vare:3.1,3.2 nocase 1.1 1\n",
	})
	for _, tt := range []struct {
		names []string
		want  string
	}{
		{[]string{"left"}, "100.0% of statements, 50.0% of decisions, 33.3% of conditions (MC/DC)"},
		{[]string{"left", "right"}, "100.0% of statements, 50.0% of decisions, 66.7% of conditions (MC/DC)"},
		{[]string{"empty"}, "[no statements]"},
	} {
		got, err := coverLine(tt.names)
		if err != nil || got != "coverage: "+tt.want+"\n" {
			t.Errorf("%v: %q, %v, want %s", tt.names, got, err, tt.want)
		}
	}
	for _, tt := range []struct{ name, want string }{
		{"left", "shop/a.vare:1:6: condition 2 of 2 was not shown to decide alone: b\nshop/a.vare:2:1: decision was never true: x\n"},
		{"none", "shop/a.vare:1:1: not measured: 2 conditions\nshop/a.vare:2:1: decision was never true: x\n"},
	} {
		p, err := readCoverProfiles([]string{tt.name})
		if err != nil {
			t.Fatal(err)
		}
		var w bytes.Buffer
		if err := writeUncovered(&w, p); err != nil {
			t.Fatal(err)
		}
		if w.String() != tt.want {
			t.Errorf("%s: %q, want %q", tt.name, w.String(), tt.want)
		}
	}
	p, err := readCoverProfiles([]string{"switch"})
	if err != nil {
		t.Fatal(err)
	}
	s := sharesOf(p, func(coverBlock) bool { return true })
	if s.decisions != (coverShare{1, 1}) || s.conditions.String() != "100.0%" {
		t.Errorf("switch: %+v", s)
	}
	_, err = coverLine([]string{"left", "different"})
	requireCommandRoute(t, err, "coverLine->readCoverProfiles->coverProfile.add.CoverProfileMismatch")
	_, err = coverLine([]string{"missing"})
	requireCommandRoute(t, err, "coverLine->readCoverProfiles.CoverProfileRead")
}

func TestMalformedCounters(t *testing.T) {
	for _, record := range []string{"1", "0 0", "1 -1", "case 1.x 0", "mcdc 0 1.1 TT:T", "mcdc 0 1.1,x.2 T:T", "mcdc 0 1.1,1.2 F:?", "mcdc 0 1.1,1.2 " + strings.Repeat("T:T;", 64) + "T:T"} {
		if _, _, ok := parseCoverLine("a:1.1,1.2 " + record); ok {
			t.Errorf("accepted %q", record)
		}
	}
	for _, record := range []string{"decision 0 1", "mcdc 1 1.1,1.2;1.6,1.7 F-:F;TF:F;TT:T"} {
		p, err := parseCoverProfile("out", []byte("mode: mcdc\nstd/absent/x.vare:1.1,1.7 "+record+"\n"))
		if err != nil {
			t.Fatal(err)
		}
		requireCommandRoute(t, writeUncovered(new(bytes.Buffer), p), "writeUncovered->writeUncovered.func1->coverSource.CoverSourceNotFound")
	}
	if got := sourceText([]string{"x"}, coverBlock{Line: 2, EndLine: 2}); got != "?" {
		t.Errorf("stale source: %s", got)
	}
	first := coverBlock{EndCol: 2}
	if !first.less(coverBlock{EndCol: 3}) {
		t.Error("shorter block should come first")
	}
	for _, tt := range []struct {
		expr ast.Expr
		want string
	}{
		{&ast.StarExpr{X: &ast.IndexExpr{X: &ast.Ident{Name: "Set"}}}, "Set"}, {nil, "?"},
	} {
		if got := receiverName(tt.expr); got != tt.want {
			t.Errorf("receiver %q, want %q", got, tt.want)
		}
	}
}

// The raw table uses two adjacent counters for a decision, then one per
// case or condition mask. Check that the second count does not shift the rest.
func TestRawDecisionCounters(t *testing.T) {
	const file = "a.vare"
	const ways = "1.1,1.2;1.6,1.7 F-:F;TF:F;TT:T"
	words := func(numbers ...uint64) []byte {
		var b []byte
		for _, v := range numbers {
			b = binary.LittleEndian.AppendUint64(b, v)
		}
		return b
	}
	var table []byte
	for _, kind := range []uint64{uint64(lower.CoverTrue), 0, uint64(lower.CoverCase), uint64(lower.CoverNoCase), uint64(lower.CoverMCDC)} {
		table = append(table, words(3, uint64(len(file)), 1, 1, 1, 7, 0, kind, 2, 3, 4, uint64(len(ways)))...)
	}
	mem := map[uint64][]byte{1: table, 2: words(uint64(slices.Index(coverModes, "mcdc"))), 3: []byte(file), 4: []byte(ways)}
	read := func(addr, size uint64) ([]byte, bool) { b, ok := mem[addr]; return b, ok && uint64(len(b)) == size }
	at := map[string]uint64{lower.CoverTable: 1, lower.CoverMode: 2}
	counts := words(9, 8, 7, 6, 5)
	got, err := rawProfile(counts, at, read)
	want := "mode: mcdc\na.vare:1.1,1.7 decision 9 8\na.vare:1.1,1.7 case 2.3 7\na.vare:1.1,1.7 nocase 2.3 6\na.vare:1.1,1.7 mcdc 5 " + ways + "\n"
	if err != nil || got != want {
		t.Fatalf("profile %q, %v, want %q", got, err, want)
	}
	delete(mem, 3)
	_, err = rawProfile(counts, at, read)
	requireCommandRoute(t, err, "rawProfile.CoverRawAddress")
}
