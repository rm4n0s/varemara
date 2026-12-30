package testutil

import (
	"strings"
	"testing"
)

func TestCompilerJobBudget(t *testing.T) {
	for _, tt := range []struct{ parent, want string }{{"", "1"}, {"1", "1"}, {"3", "3"}} {
		t.Setenv("VAREMARA_C_JOBS", tt.parent)
		result := ""
		for _, entry := range CompilerEnv("compiler") {
			if text, ok := strings.CutPrefix(entry, "VAREMARA_C_JOBS="); ok {
				result = text
			}
		}
		if result != tt.want {
			t.Errorf("budget %q: %q, want %q", tt.parent, result, tt.want)
		}
	}
}
