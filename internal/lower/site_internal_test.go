package lower

import (
	"testing"

	"github.com/rm4n0s/varemara/internal/source"
)

// TestSiteOf checks the numbers that a position gets: a position that the set
// does not know is unavailable, the same position is the same number, a
// package without steps (the runtime and the others that work for the
// operation of a program) has none, and with no table nothing has one.
func TestSiteOf(t *testing.T) {
	set := source.NewSet()
	file := set.Add(&source.File{Name: "lib/a.vare", Content: []byte("one\n\ttwo\n")})
	first := file.Pos(0)
	second := file.Pos(5)

	newLowerer := func(sites bool) *lowerer {
		l := &lowerer{prog: &Program{}, set: set, opts: Options{Sites: sites, Files: map[string]string{"lib/a.vare": "pkg/a.vare"}}, noStep: map[string]bool{RuntimePath: true}, path: "pkg"}
		if sites {
			l.prog.Sites = []SitePos{{}}
		}
		return l
	}

	l := newLowerer(true)
	if got := l.siteOf(source.NoPos); got != SiteUnavailable {
		t.Errorf("siteOf(NoPos) = %d, want SiteUnavailable", got)
	}
	if got := l.siteOf(source.Pos(1000)); got != SiteUnavailable {
		t.Errorf("siteOf(a position outside the files) = %d, want SiteUnavailable", got)
	}
	a, b := l.siteOf(first), l.siteOf(second)
	if a == NoSite || b == NoSite || a == SiteUnavailable || b == SiteUnavailable || a == b {
		t.Fatalf("siteOf gave %d and %d for two positions", a, b)
	}
	if again := l.siteOf(first); again != a {
		t.Errorf("the same position is %d and then %d", a, again)
	}
	if at, _ := l.prog.SiteAt(a); at != (SitePos{File: "pkg/a.vare", Line: 1, Col: 1}) {
		t.Errorf("the first position is %v", at)
	}
	if at, _ := l.prog.SiteAt(b); at != (SitePos{File: "pkg/a.vare", Line: 2, Col: 2}) {
		t.Errorf("the second position is %v", at)
	}
	if len(l.prog.Sites) != 3 {
		t.Errorf("the table has %d entries, want 3", len(l.prog.Sites))
	}
	l.path = RuntimePath
	if got := l.siteOf(first); got != NoSite {
		t.Errorf("siteOf in the runtime = %d, want NoSite", got)
	}
	l = newLowerer(false)
	if got := l.siteOf(first); got != NoSite || l.prog.Sites != nil {
		t.Errorf("siteOf without Sites = %d, table %v", got, l.prog.Sites)
	}
}
