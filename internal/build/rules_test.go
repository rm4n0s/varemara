package build

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/rm4n0s/varemara/internal/hosttest"
	"github.com/rm4n0s/varemara/internal/rewrite"
)

// rulesProgram is the test program that has every operation with a rule.
const rulesProgram = "../../testdata/run/29.5-rules"

// used builds the program with the options and returns the rules that applied and
// the path of the program.
func used(t *testing.T, opts Options, off bool) (map[*rewrite.Rule]bool, string) {
	t.Helper()
	var lock sync.Mutex
	rules := map[*rewrite.Rule]bool{}
	opts.Dir, opts.Output = rulesProgram, filepath.Join(t.TempDir(), "rules")
	if opts.Checked {
		opts.Validator, opts.Version = validatorOf(t, saysShown), testVersion
	}
	opts.Rules = rewrite.Table{Off: off, Used: func(r *rewrite.Rule) {
		lock.Lock()
		defer lock.Unlock()
		rules[r] = true
	}}
	res, err := Build(opts)
	if err != nil {
		t.Fatal(err)
	}
	if res.Diags.Len() > 0 {
		t.Fatal(diagnostics(t, res.Set, res.Diags))
	}
	return rules, opts.Output
}

// ofLowering are the rules that the lowering uses, which the checked mode has too.
var ofLowering = []*rewrite.Rule{
	rewrite.FoldCompare, rewrite.FoldConvert, rewrite.FoldSubtract, rewrite.SubtractZero, rewrite.OffsetZero,
	rewrite.ShiftLeftPlain, rewrite.ShiftRightPlain, rewrite.CompareMirrored, rewrite.OrderBeyondLimits,
}

// TestRules builds a program with every operation that a rule is about: each rule
// is used by one backend or the other, those of the lowering alone in the checked
// mode, none with a table that is off, and the program prints the same every time. (Strict C needs its
// rules: a C compiler warns about what they take out.)
// covers: VR-2002 VR-3159
func TestRules(t *testing.T) {
	nativeOnly(t)
	hosttest.SetOpenCC(t)
	data, err := os.ReadFile(filepath.Join(rulesProgram, "want.txt"))
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		opts Options
		off  bool
		want []*rewrite.Rule // those that may be used, or nil for all
	}{
		{"native", Options{Backend: BackendNative}, false, nil},
		{"native without rules", Options{Backend: BackendNative}, true, []*rewrite.Rule{}},
		{"native, checked", Options{Backend: BackendNative, Checked: true}, false, ofLowering},
		{"strict C", Options{Backend: BackendC, StrictC: true}, false, nil},
		{"C without rules", Options{Backend: BackendC}, true, []*rewrite.Rule{}},
		{"C, checked", Options{Backend: BackendC, Checked: true}, false, ofLowering},
	}
	all := map[*rewrite.Rule]bool{}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.opts.Backend == BackendC {
				if _, err := FindCC(""); err != nil {
					t.Skip("no C compiler is installed")
				}
			}
			rules, program := used(t, tt.opts, tt.off)
			for r := range rules {
				all[r] = true
				if tt.want != nil && !slices.Contains(tt.want, r) {
					t.Errorf("the rule %s was used", r.Name)
				}
			}
			needRun(t, tt.opts.Backend)
			ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
			defer cancel()
			out, err := exec.CommandContext(ctx, program).Output()
			if err != nil {
				t.Fatal(err)
			}
			if string(out) != string(data) {
				t.Errorf("the program prints\n%s\nwant\n%s", out, data)
			}
		})
	}
	var missing []string
	for _, r := range rewrite.All() {
		if !all[r] {
			missing = append(missing, r.Name)
		}
	}
	if len(missing) > 0 {
		slices.Sort(missing)
		t.Errorf("no backend uses these rules: %s", strings.Join(missing, ", "))
	}
}
