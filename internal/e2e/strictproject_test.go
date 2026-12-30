package e2e

import (
	"path/filepath"
	"testing"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/testutil"
)

// TestStrictProjectRules applies the same token checks as TestStrictC
// on a small set of real, separately compiled projects during development.
func TestStrictProjectRules(t *testing.T) {
	exceptions, err := testutil.ReadExceptions(filepath.Join(strictDocs, "EXCEPTIONS.md"))
	if err != nil {
		t.Fatal(err)
	}
	hosted := map[string]bool{}
	for _, name := range exceptions.Library {
		hosted[name] = true
	}
	for _, name := range []string{"6.1-packages", "28.4-types", "17.2-callback", "50.2-linkname"} {
		t.Run(name, func(t *testing.T) {
			dir := filepath.Join(runDir, name)
			o := build.Options{Dir: dir, CC: strictCC(t), Backend: build.BackendC, StrictC: true, Keep: t.TempDir(), Output: filepath.Join(t.TempDir(), "app")}
			if res, err := build.Build(o); err != nil || res.Diags.Len() != 0 {
				t.Fatalf("%v %v", err, res.Diags)
			}
			files, err := testutil.ReadC(o.Keep)
			if err != nil {
				t.Fatal(err)
			}
			if len(files) < 3 {
				t.Fatal("missing source units")
			}
			own, err := ownExterns(dir)
			if err != nil {
				t.Fatal(err)
			}
			p := &strictProgram{files: files, library: testutil.Library{Own: own, Hosted: hosted}}
			checks := strictChecks()
			for i, f := range files {
				for rule, check := range checks {
					excused, _ := exceptions.Excused(f.Tokens, rule)
					for _, finding := range check(p, i) {
						if !excused[finding.Line] {
							t.Errorf("%s %s %v", f.Name, rule, finding)
						}
					}
				}
			}
		})
	}
}
