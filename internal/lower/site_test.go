package lower_test

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/lower"
)

// siteCalls walks the statements of a function and returns, for each call
// that carries a site, one line: the function that is called (the name of
// the runtime function, or "method" for a call through an Itab), and the
// position of the site as "line:col".
func siteCalls(t *testing.T, prog *lower.Program, list []lower.Stmt, out *[]string) {
	t.Helper()
	for _, s := range list {
		switch s := s.(type) {
		case *lower.CallStmt:
			if s.Site == lower.NoSite {
				continue
			}
			callee := "method"
			if fa, ok := s.Fn.(*lower.FuncAddr); ok {
				callee = strings.TrimPrefix(fa.Fn.Symbol, lower.RuntimePath+"_")
			}
			at, ok := prog.SiteAt(s.Site)
			if !ok {
				t.Fatalf("%s has the site %d, which the table does not have", callee, s.Site)
			}
			*out = append(*out, fmt.Sprintf("%s %s", callee, sitePos(at)))
		case *lower.If:
			siteCalls(t, prog, s.Then, out)
			siteCalls(t, prog, s.Else, out)
		case *lower.Loop:
			siteCalls(t, prog, s.Body, out)
		case *lower.Block:
			siteCalls(t, prog, s.Stmts, out)
		}
	}
}

// sitePos writes a position as the report will: the base name of the file,
// the line and the column; "unavailable" for the position that is none.
func sitePos(p lower.SitePos) string {
	if p.Line == 0 {
		return "unavailable"
	}
	return fmt.Sprintf("%s:%d:%d", filepath.Base(p.File), p.Line, p.Col)
}

// sitesOf lowers testdata/lower/sites with the options and returns, for each
// function of its package main by its name without the package, the calls
// that carry a site in the order of the statements.
func sitesOf(t *testing.T, opts lower.Options) (*lower.Program, map[string][]string) {
	t.Helper()
	prog, _ := loadProgramWith(t, "../../testdata/lower/sites", opts)
	got := map[string][]string{}
	for _, fn := range prog.Funcs {
		if name, ok := strings.CutPrefix(fn.Symbol, "main_"); ok {
			var calls []string
			siteCalls(t, prog, fn.Body, &calls)
			got[name] = calls
		}
	}
	return prog, got
}

// TestSitePositions checks the position of every memory operation of
// testdata/lower/sites, in the order of the statements: where the operation
// stands, not where the function does; the column of each of two on one line;
// the inner call of a nested pair before the outer one; the deferred calls
// where they were written, at each of the three exits of exits; the free of
// an error where its variable is declared; and no site for a method that
// is called Free and is no allocator's.
func TestSitePositions(t *testing.T) {
	_, got := sitesOf(t, lower.Options{Sites: true})
	want := map[string][]string{
		"builtins": {
			"alloc main.vare:23:7", "makeSlice main.vare:24:7", "makeSlice main.vare:25:7", "mapMake main.vare:26:7",
			"dealloc main.vare:27:2", "dealloc main.vare:28:2", "freeDynamic main.vare:29:2", "mapFree main.vare:30:2",
			"freeAll main.vare:31:2",
		},
		"oneLine": {
			"alloc main.vare:36:10", "alloc main.vare:36:20", "dealloc main.vare:37:2", "dealloc main.vare:37:11",
		},
		"direct": {
			"method main.vare:43:7", "method main.vare:44:6", "method main.vare:45:9", "method main.vare:45:2",
			"method main.vare:45:26", "method main.vare:47:2",
		},
		"nested": {"makeSlice main.vare:52:7", "dealloc main.vare:52:2"},
		"exits": {
			"alloc main.vare:64:7", "method main.vare:66:7",
			// try fails(n): the failing exit.
			"method main.vare:67:8", "dealloc main.vare:65:8",
			// return, and then the end of the function through fail.
			"method main.vare:67:8", "dealloc main.vare:65:8",
			"method main.vare:67:8", "dealloc main.vare:65:8",
		},
		"kept":     {"freeError main.vare:79:2", "freeError main.vare:79:2"},
		"main":     {"freeError main.vare:92:2"},
		"explicit": {"freeError main.vare:102:2", "freeError main.vare:101:2"},
		"literals": {"mapMake main.vare:108:7", "makeSlice main.vare:109:7", "mapFree main.vare:110:2", "freeDynamic main.vare:111:2"},
		"fails":    nil,
		"note":     nil,
		"Bag_Free": nil,
	}
	for name, calls := range want {
		if strings.Join(got[name], "\n") != strings.Join(calls, "\n") {
			t.Errorf("%s: the sites are\n%s\nwant\n%s", name, strings.Join(got[name], "\n"), strings.Join(calls, "\n"))
		}
	}
	for name := range got {
		if _, known := want[name]; !known {
			t.Errorf("the function %s of the program is not in the table of the test", name)
		}
	}
}

// TestSiteTable checks the table: the position that is unavailable first,
// every position once, and no entry that no call has.
func TestSiteTable(t *testing.T) {
	prog, _ := sitesOf(t, lower.Options{Sites: true})
	if len(prog.Sites) == 0 || prog.Sites[lower.SiteUnavailable-1] != (lower.SitePos{}) {
		t.Fatalf("the first entry of the table is %v, want the position that is unavailable", prog.Sites)
	}
	seen := map[lower.SitePos]bool{}
	for _, at := range prog.Sites[1:] {
		if at.Line == 0 || at.Col == 0 || seen[at] {
			t.Errorf("the entry %v is unavailable or comes twice", at)
		}
		seen[at] = true
	}
	used := map[int]bool{}
	for _, fn := range prog.Funcs {
		walkCalls(fn.Body, func(c *lower.CallStmt) { used[c.Site] = true })
	}
	for id := 2; id <= len(prog.Sites); id++ {
		if !used[id] {
			t.Errorf("the site %d (%v) has no call", id, prog.Sites[id-1])
		}
	}
	if _, ok := prog.SiteAt(lower.NoSite); ok {
		t.Error("SiteAt(NoSite) has a position")
	}
	if _, ok := prog.SiteAt(len(prog.Sites) + 1); ok {
		t.Error("SiteAt past the table has a position")
	}
	if at, ok := prog.SiteAt(lower.SiteUnavailable); !ok || at.Line != 0 {
		t.Errorf("SiteAt(SiteUnavailable) = %v, %v", at, ok)
	}
}

// walkCalls calls f for every call statement of the list, in the blocks
// too.
func walkCalls(list []lower.Stmt, f func(*lower.CallStmt)) {
	for _, s := range list {
		switch s := s.(type) {
		case *lower.CallStmt:
			f(s)
		case *lower.If:
			walkCalls(s.Then, f)
			walkCalls(s.Else, f)
		case *lower.Loop:
			walkCalls(s.Body, f)
		case *lower.Block:
			walkCalls(s.Stmts, f)
		}
	}
}

// TestSitesOnlyWhenAsked checks that a program that is not lowered with
// Options.Sites has no table and no call with a site, and that the program of
// a test with it has none in the runtime and in the packages that have no
// steps, which are helpers of the operations of the program.
func TestSitesOnlyWhenAsked(t *testing.T) {
	plain, _ := sitesOf(t, lower.Options{})
	if plain.Sites != nil {
		t.Errorf("the table of a program without Sites is %v", plain.Sites)
	}
	for _, fn := range plain.Funcs {
		walkCalls(fn.Body, func(c *lower.CallStmt) {
			if c.Site != lower.NoSite {
				t.Errorf("%s: a call with the site %d in a program without Sites", fn.Symbol, c.Site)
			}
		})
	}
	var dump bytes.Buffer
	if err := lower.Dump(&dump, plain); err != nil {
		t.Fatal(err)
	}
	if siteMark.MatchString(dump.String()) {
		t.Error("the dump of a program without Sites has a site")
	}

	prog, _ := sitesOf(t, lower.Options{Sites: true})
	for _, fn := range prog.Funcs {
		if !strings.HasPrefix(fn.Symbol, lower.RuntimePath+"_") {
			continue
		}
		walkCalls(fn.Body, func(c *lower.CallStmt) {
			if c.Site != lower.NoSite {
				t.Errorf("%s of the runtime has a call with the site %d", fn.Symbol, c.Site)
			}
		})
	}
}

// siteMark is what the dump adds to a call with a site, and the lines of the
// table at its end.
var siteMark = regexp.MustCompile(`(?m)( site \d+$)|(^site \d+ .*\n)`)

// TestSitesChangeNothingElse lowers every program of testdata/lower with and
// without Sites, and takes the sites out of the dump of the first: what is
// left is the dump of the second to the byte. A site is a mark on a call; no
// statement is added, no operand changes and nothing moves.
func TestSitesChangeNothingElse(t *testing.T) {
	entries, err := os.ReadDir("../../testdata/lower")
	if err != nil {
		t.Fatal(err)
	}
	marked := 0
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		t.Run(entry.Name(), func(t *testing.T) {
			dir := filepath.Join("../../testdata/lower", entry.Name())
			dumps := make([]string, 2)
			for i, opts := range []lower.Options{{}, {Sites: true}} {
				prog, _ := loadProgramWith(t, dir, opts)
				var out bytes.Buffer
				if err := lower.Dump(&out, prog); err != nil {
					t.Fatal(err)
				}
				dumps[i] = out.String()
			}
			if siteMark.MatchString(dumps[0]) {
				t.Fatal("the dump without Sites has a site")
			}
			if siteMark.MatchString(dumps[1]) {
				marked++
			}
			if stripped := siteMark.ReplaceAllString(dumps[1], ""); stripped != dumps[0] {
				t.Error("with the sites taken out the dump is not the one without them")
			}
		})
	}
	if marked < 3 {
		t.Errorf("only %d programs have a site: the test does not look at enough", marked)
	}
}
