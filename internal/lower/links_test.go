package lower_test

import (
	"bytes"
	"testing"

	"github.com/rm4n0s/varemara/internal/lower"
)

// TestLinksChangeNothing: the program with Options.Links is the one without it, byte
// for byte in the dump; only the keys are more.
func TestLinksChangeNothing(t *testing.T) {
	for _, dir := range []string{"../../examples/interfaces", "../../testdata/run/40.5-call-methods"} {
		text := func(opts lower.Options) string {
			prog, _ := loadProgramWith(t, dir, opts)
			if (len(prog.Values) > 0) != opts.Links {
				t.Errorf("%s: %d keys with Links %v", dir, len(prog.Values), opts.Links)
			}
			var b bytes.Buffer
			if err := lower.Dump(&b, prog); err != nil {
				t.Fatal(err)
			}
			return b.String()
		}
		if text(lower.Options{}) != text(lower.Options{Links: true}) {
			t.Errorf("%s: the program with the option is another one", dir)
		}
	}
}
