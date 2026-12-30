package testutil

import (
	"strings"
	"testing"
)

// TestAttachProblem: only a Mac whose developer mode is off and whose atos does not
// answer is one where no tool reads another process, and atos is not asked when
// the mode is on.
func TestAttachProblem(t *testing.T) {
	const on, off = "Developer mode is currently enabled.\n", "Developer mode is currently disabled.\n"
	for _, tt := range []struct {
		name, status         string
		answers, asked, none bool
	}{
		{"on", on, true, false, false},
		{"on, and atos hangs", on, false, false, false},
		{"off, and the user is trusted", off, true, true, false},
		{"off", off, false, true, true},
		{"no answer", "", false, false, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			asked := false
			why := attachProblem(tt.status, func() bool { asked = true; return tt.answers })
			if asked != tt.asked {
				t.Errorf("atos was asked: %t, want %t", asked, tt.asked)
			}
			if (why != "") != tt.none || tt.none && !strings.Contains(why, "DevToolsSecurity") {
				t.Errorf("the reason is %q, want one: %t", why, tt.none)
			}
		})
	}
	if why := NoAttach(); !onMac && why != "" {
		t.Errorf("this machine is no Mac, and it has the reason %q", why)
	}
}

func TestSymbolized(t *testing.T) {
	const options = "ASAN_OPTIONS=abort_on_error=0"
	if got := symbolized(options, ""); got != options {
		t.Errorf("with names: %q", got)
	}
	if got, want := symbolized(options, "no tool"), options+":symbolize=0"; got != want {
		t.Errorf("without names: %q, want %q", got, want)
	}
}
