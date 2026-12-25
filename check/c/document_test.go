package c

import (
	"regexp"
	"testing"
)

// TestWrongDocument makes the changes of mistakes at every place of the C of the
// blocks of the document: TestWrongC without the compiler. The validator reports
// each, but for those that this test has a reason for.
// covers c: VR-1996
func TestWrongDocument(t *testing.T) {
	around, list := blocks(t)
	made, quiet := map[string]int{}, map[string]int{}
	for _, b := range list {
		low, text := whole(t, around, b)
		p, err := load(low, text)
		if err != nil {
			t.Fatal(err)
		}
		if r := p.check(); !r.Shown() {
			t.Fatalf("%s is not shown", b.name)
		}
		f := low.Function(b.name)
		if why := again(p, f, b.c); why != "" {
			t.Fatalf("%s is not shown again: %s", b.name, why)
		}
		for _, m := range mistakes() {
			pattern := regexp.MustCompile(m.pattern)
			for _, at := range pattern.FindAllStringSubmatchIndex(b.c, -1) {
				found := pattern.FindStringSubmatch(b.c[at[0]:at[1]])
				for _, now := range m.change(found) {
					if now == found[0] {
						continue
					}
					made[m.name]++
					if again(p, f, b.c[:at[0]]+now+b.c[at[1]:]) != "" {
						continue
					}
					quiet[m.name]++
					if !harmless(m.name, found[0], b.c[:at[0]]) {
						t.Errorf("%s: %s: %q became %q, and the validator does not see it", b.name, m.name, found[0], now)
					}
				}
			}
		}
	}
	for _, m := range mistakes() {
		t.Logf("%5d of %-32s %3d not reported, and they make no difference", made[m.name], m.name+",", quiet[m.name])
	}
}
