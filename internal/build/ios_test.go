package build

import (
	"os/exec"
	"slices"
	"strings"
	"testing"
)

func TestIOSTargets(t *testing.T) {
	for _, tt := range []struct{ target, min, want string }{
		{TargetIOS, "", "-target arm64-apple-ios15.0"},
		{TargetSimulator, "16.2.1", "-target arm64-apple-ios16.2.1-simulator"},
		{TargetIOS, "14.9", ""}, {TargetSimulator, "bad", ""},
	} {
		target := targetOf(tt.target, "")
		flags, err := systemFlags(target, tt.min)
		if tt.want == "" {
			wantError(t, err, TagMinOSRefused, "systemFlags.MinOSRefused")
			continue
		}
		if err != nil || strings.Join(flags, " ") != tt.want {
			t.Errorf("%v: %v %v", tt, flags, err)
		}
		_, err = iosCompiler(t.Context(), target, missingXcode)
		wantError(t, err, TagNoXcode, "iosCompiler.NoXcode")
	}
}

func missingXcode(string) (string, error) { return "", exec.ErrNotFound }

func TestIOSSimulator(t *testing.T) {
	const id = "00000000-0000-0000-0000-000000000001"
	const other = "00000000-0000-0000-0000-000000000002"
	const first = "    iPhone A (" + id + ") (Shutdown)\n"
	for _, tt := range []struct{ list, want string }{
		{"iPad (" + other + ") (Booted)", ""},
		{first, id},
		{first + "    iPhone B (" + other + ") (Booted)", other},
		{first + "    iPhone B (" + other + ") (Booting)", other},
	} {
		if got, _ := iphone(tt.list); got != tt.want {
			t.Errorf("%s: got %s want %s", tt.list, got, tt.want)
		}
	}
	_, err := (&Options{Target: TargetSimulator}).FindRunner("", missingXcode)
	wantError(t, err, TagNoRunner, "Options.FindRunner->Options.simulator.NoRunner")
	env := []string{"HOME=host", "VAREMARA_UNRELATED=host", "VAREMARA_PRINT_FD=1", "VAREMARA_TEST_STACK=1024"}
	if got := (Runner{simulator: true}).ChildEnv(env); !slices.Equal(got, append(env, "SIMCTL_CHILD_VAREMARA_PRINT_FD=1", "SIMCTL_CHILD_VAREMARA_TEST_STACK=1024")) {
		t.Fatal(got)
	}
}
