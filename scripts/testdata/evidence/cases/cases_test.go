// Package cases has a test of each kind for the test of scripts/evidence.sh
// (TestEvidenceScript of internal/e2e), which runs them by their names.
package cases

import "testing"

func TestPasses(t *testing.T) { t.Log("fine") }

func TestFails(t *testing.T) { t.Error("not fine") }

func TestSkipped(t *testing.T) { t.Skip("the tool z9 is not installed") }

func TestAllSkipped(t *testing.T) {
	for _, name := range []string{"one", "two"} {
		t.Run(name, func(t *testing.T) { t.Skip("the tool z9 is not installed") })
	}
}

func TestSomeSkipped(t *testing.T) {
	t.Run("one", func(t *testing.T) { t.Log("fine") })
	for _, name := range []string{"two", "three"} {
		t.Run(name, func(t *testing.T) { t.Skip("the tool z9 | z8 is not installed") })
	}
	t.Run("four", func(t *testing.T) { t.SkipNow() })
}
