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
		"main":     {"freeError main.vare:92:2", "freeError main.vare:92:19"},
		"explicit": {"freeError main.vare:102:2", "freeError main.vare:101:2"},
		"literals": {"mapMake main.vare:108:7", "makeSlice main.vare:109:7", "mapFree main.vare:110:2", "freeDynamic main.vare:111:2"},
		"fails":    nil,
		"note":     nil,
		"size":     nil,
		// the initializer of the package: its frame is there before the operation.
		"init": {"alloc main.vare:132:11"},
		// try size(): the failing exit frees err at 118:2, its statement, not at the make (122:7).
		"operand":  {"freeError main.vare:118:2", "freeError main.vare:118:2", "makeSlice main.vare:122:7", "dealloc main.vare:123:2", "freeError main.vare:118:2"},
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

// TestSiteTable checks the table: the position that is unavailable first, every position once, and no entry that no call has.
// covers: VR-2545 VR-2547 VR-2560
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

// siteStores are what Sites adds to a function that is a step: the word of
// the site that is written before a call and after it, and the frame that
// has the word (step 55.2).
var siteStores = regexp.MustCompile(`(?m)^\s*frame\.site = \d+\n`)

// withoutSites takes out of the dump of a program lowered with Sites what the
// option adds, and nothing else.
func withoutSites(dump string) string {
	dump = siteMark.ReplaceAllString(dump, "")
	dump = siteStores.ReplaceAllString(dump, "")
	dump = regexp.MustCompile(`var frame runtime_siteFrame(_\d+)?\b`).ReplaceAllString(dump, "var frame Frame")
	dump = regexp.MustCompile(`(?m)^type runtime_siteFrame(_\d+)? struct \{\n(\t.*\n)*\}\n\n`).ReplaceAllString(dump, "")
	dump = strings.ReplaceAll(dump, "frame.frame", "frame")
	return dump
}

// TestSitesChangeNothingElse lowers every program of testdata/lower with and
// without Sites, and takes what Sites adds out of the dump of the first: the
// marks of the calls, the stores of the numbers in the frames, and the frame
// that has the word. What is left is the dump of the second to the byte: no
// other statement is added, no operand changes and nothing moves.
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
			if strings.Contains(dumps[1], "runtime_site_positions") {
				// It has the table, with the data of its texts and the
				// bodies of the two functions that the compiler writes:
				// TestSiteTableWritten looks at them.
				return
			}
			if siteMark.MatchString(dumps[1]) {
				marked++
			}
			if stripped := withoutSites(dumps[1]); stripped != dumps[0] {
				t.Errorf("with the sites taken out the dump is not the one without them:\n%s", firstDifference(stripped, dumps[0]))
			}
		})
	}
	if marked < 3 {
		t.Errorf("only %d programs have a site: the test does not look at enough", marked)
	}
}

// firstDifference returns the first line in which two dumps differ, with the
// one before it.
func firstDifference(a, b string) string {
	x, y := strings.Split(a, "\n"), strings.Split(b, "\n")
	for i := 0; i < len(x) && i < len(y); i++ {
		if x[i] != y[i] {
			from := max(i-1, 0)
			return fmt.Sprintf("line %d:\n  with: %s\n  without: %s", i+1, strings.Join(x[from:i+1], " | "), strings.Join(y[from:i+1], " | "))
		}
	}
	return fmt.Sprintf("one dump is longer: %d and %d lines", len(x), len(y))
}

// funcByName returns the function of the program with the symbol.
func funcByName(prog *lower.Program, symbol string) *lower.Func {
	for _, fn := range prog.Funcs {
		if fn.Symbol == symbol {
			return fn
		}
	}
	return nil
}

// constBody returns the value that a function returns when its body is one
// return of a constant, and false for any other body.
func constBody(fn *lower.Func) (uint64, bool) {
	if fn == nil || len(fn.Body) != 1 {
		return 0, false
	}
	ret, ok := fn.Body[0].(*lower.Return)
	if !ok {
		return 0, false
	}
	c, ok := ret.Value.(*lower.Const)
	if !ok {
		return 0, false
	}
	return c.Bits, true
}

// TestSiteTableWritten checks the two functions of the runtime whose bodies
// the compiler writes in the program of a test that keeps a history
// (runtime.siteCount and runtime.sitePositions): the count of the entries of
// Program.Sites, and a constant array with one entry for each, the first of
// them the position that is unavailable. A program that is lowered without
// the option keeps the bodies of the source and has no array.
func TestSiteTableWritten(t *testing.T) {
	const dir = "../../testdata/lower/sites-table"
	plain, _ := loadProgramWith(t, dir, lower.Options{})
	if bits, ok := constBody(funcByName(plain, "runtime_siteCount")); !ok || bits != 0 {
		t.Errorf("without Sites runtime.siteCount returns %d, %v: want the 0 of the source", bits, ok)
	}
	for _, g := range plain.Globals {
		if g.Symbol == "runtime_site_positions" {
			t.Error("a program without Sites has the table of the positions")
		}
	}

	prog, _ := loadProgramWith(t, dir, lower.Options{Sites: true})
	if len(prog.Sites) != 3 {
		t.Fatalf("the table has %d entries: want the unavailable one, the new and the free of the program: %v", len(prog.Sites), prog.Sites)
	}
	bits, ok := constBody(funcByName(prog, "runtime_siteCount"))
	if !ok || int(bits) != len(prog.Sites) {
		t.Errorf("runtime.siteCount returns %d, %v: want %d", bits, ok, len(prog.Sites))
	}
	var table *lower.Global
	for _, g := range prog.Globals {
		if g.Symbol == "runtime_site_positions" {
			table = g
		}
	}
	if table == nil {
		t.Fatal("no table of the positions")
	}
	array, ok := table.Type.(*lower.Array)
	if !ok || int(array.Len) != len(prog.Sites) || !table.ReadOnly {
		t.Fatalf("the table is %v, read only %v: want an array of %d entries", table.Type, table.ReadOnly, len(prog.Sites))
	}
	list, ok := table.Init.(*lower.StaticList)
	if !ok || len(list.Elems) != len(prog.Sites) {
		t.Fatalf("the table has the value %v", table.Init)
	}
	for i, elem := range list.Elems {
		entry := elem.(*lower.StaticList)
		line, col := entry.Elems[1].(*lower.Const), entry.Elems[2].(*lower.Const)
		want := prog.Sites[i]
		if int(line.Bits) != want.Line || int(col.Bits) != want.Col || (want.File == "") != (entry.Elems[0] == nil) {
			t.Errorf("entry %d of the table is %v, want %v", i, entry.Elems, want)
		}
	}
	if list.Elems[0].(*lower.StaticList).Elems[1].(*lower.Const).Bits != 0 {
		t.Error("the first entry of the table is not the position that is unavailable")
	}
}

// siteStoreOf returns, for the function with the symbol, the list of its
// statements as one word each: "site=N" for a store of N into the word of
// the frame, "call" for a call that has a site, "other" for any other
// statement.
func siteStoreOf(t *testing.T, prog *lower.Program, symbol string) []string {
	t.Helper()
	fn := funcByName(prog, symbol)
	if fn == nil {
		t.Fatalf("no function %s", symbol)
	}
	var out []string
	for _, s := range fn.Body {
		switch s := s.(type) {
		case *lower.CallStmt:
			if s.Site != lower.NoSite {
				out = append(out, fmt.Sprintf("call %d", s.Site))
			} else {
				out = append(out, "other")
			}
		case *lower.Assign:
			if f, ok := s.Dst.(*lower.FieldOf); ok && f.Index == 1 {
				if l, ok := f.X.(*lower.LocalRef); ok && l.Local.Name == "frame" {
					if c, ok := s.Src.(*lower.Const); ok {
						out = append(out, fmt.Sprintf("site=%d", c.Bits))
						continue
					}
				}
			}
			out = append(out, "other")
		default:
			out = append(out, "other")
		}
	}
	return out
}

// TestSiteStoresInit checks that the function that starts a package delivers
// the site of its operations as any function does (M55 review): the frame
// is there when the operation is written, so the call is between the store
// of its number and the one of NoSite, and the frame does not start with a
// store that the first one replaces.
func TestSiteStoresInit(t *testing.T) {
	prog, _ := loadProgramWith(t, "../../testdata/lower/sites", lower.Options{Sites: true})
	words := siteStoreOf(t, prog, "main_init")
	got := strings.Join(words, " ")
	calls := 0
	for i, w := range words {
		id, ok := strings.CutPrefix(w, "call ")
		if !ok {
			continue
		}
		calls++
		if i == 0 || i+1 >= len(words) || words[i-1] != "site="+id || words[i+1] != "site=0" {
			t.Errorf("the call %s of main_init is not between the stores of its number and of NoSite: %s", id, got)
		}
	}
	if calls != 1 {
		t.Errorf("main_init has %d calls with a site, want 1: %s", calls, got)
	}
	if strings.Contains(got, "site=0 site=") {
		t.Errorf("the frame of main_init starts with a store that the next one replaces: %s", got)
	}
}

// TestSiteStores checks what delivers a site: the number of the call is
// stored into the word of the frame of the function right before the call, and
// the store of NoSite after it. Two calls in a row share one store of NoSite
// between them; the word starts as NoSite; and a program without Sites has
// no such store, and its frame is the Frame of the runtime.
func TestSiteStores(t *testing.T) {
	prog, _ := loadProgramWith(t, "../../testdata/lower/sites", lower.Options{Sites: true})
	words := siteStoreOf(t, prog, "main_oneLine")
	got := strings.Join(words, " ")
	// Every call that has a site comes right after the store of its number,
	// and the next statement stores NoSite or the number of the next call.
	calls := 0
	for i, w := range words {
		id, ok := strings.CutPrefix(w, "call ")
		if !ok {
			continue
		}
		calls++
		if i == 0 || i+1 >= len(words) || words[i-1] != "site="+id || !strings.HasPrefix(words[i+1], "site=") {
			t.Errorf("the call %s is not between the stores of its number and of the next: %s", id, got)
		}
	}
	if calls != 4 {
		t.Errorf("main_oneLine has %d calls with a site, want 4: %s", calls, got)
	}
	// The last call of a run of them is followed by the store of NoSite.
	for i := 0; i+1 < len(words); i++ {
		if strings.HasPrefix(words[i], "call ") && !strings.HasPrefix(words[i+1], "site=") {
			t.Errorf("a call is not followed by a store: %s", got)
		}
		if words[i] == "site=0" && words[i+1] == "site=0" {
			t.Errorf("two stores of NoSite in a row: %s", got)
		}
	}
	if !strings.Contains(got, "call 15 site=0") || !strings.Contains(got, "call 17 site=0") {
		t.Errorf("the word is not NoSite after the last call of a run: %s", got)
	}
	// A function that has no operation starts its word as NoSite all the same:
	// the frame is a variable of the stack, whose bytes are whatever was there.
	if note := strings.Join(siteStoreOf(t, prog, "main_note"), " "); !strings.Contains(note, "site=0") {
		t.Errorf("main_note does not start the word of its frame as NoSite: %s", note)
	}
	plain, _ := loadProgramWith(t, "../../testdata/lower/sites", lower.Options{})
	for _, w := range siteStoreOf(t, plain, "main_oneLine") {
		if strings.HasPrefix(w, "site=") || strings.HasPrefix(w, "call ") {
			t.Errorf("a program without Sites has the statement %q", w)
		}
	}
}
