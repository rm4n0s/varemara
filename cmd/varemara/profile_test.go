package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/rm4n0s/errors"
)

// TestProfileErrors: a profile that cannot be made is an error before the program
// runs, and one that cannot get its name is one behind it.
// covers: VR-3278
func TestProfileErrors(t *testing.T) {
	needNative(t)
	dir := t.TempDir()
	putFiles(t, dir, map[string]string{
		"vare.mod":       "module example.org/app\n",
		"main.vare":      "package main\n\nfunc main() { println(7) }\n",
		"main_test.vare": "package main\n\nimport \"testing\"\n\nfunc TestNothing(t *testing.T) {}\n",
		"taken/file":     "a directory with the name of the profile\n",
	})
	none := filepath.Join(dir, "none", "profile")
	taken := filepath.Join(dir, "taken")
	for _, tt := range []struct {
		name  string
		args  []string
		route string
	}{
		{"run", []string{"run", "-backend", "native", "-cover", "-coverprofile", none, dir}, "dispatch->cmdRun->newCoverOutput->newProfile->Output.Create.ProfileWriteFailed"},
		{"test", []string{"test", "-backend", "native", "-coverprofile", none, dir}, "dispatch->cmdTest->testPackage->newCoverOutput->newProfile->Output.Create.ProfileWriteFailed"},
		{"test -memprofile", []string{"test", "-backend", "native", "-memprofile", none, dir}, "dispatch->cmdTest->placeProfiles->newProfile->Output.Create.ProfileWriteFailed"},
		{"run, and a directory with the name", []string{"run", "-backend", "native", "-cover", "-coverprofile", taken, dir}, "dispatch->cmdRun->coverOutput.commit->commitProfile->Output.Commit.ProfileWriteFailed"},
		{"test -memprofile, and a directory with the name", []string{"test", "-backend", "native", "-memprofile", taken, dir}, "dispatch->cmdTest->commitProfiles->commitProfile->Output.Commit.ProfileWriteFailed"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			_, err := dispatch(tt.args, &stdout, &stderr)
			appErr, ok := errors.FromError(err)
			if !ok {
				t.Fatalf("expected *errors.Error, got %T: %v", err, err)
			}
			if !appErr.HasRoute(tt.route) {
				t.Errorf("unexpected failure path: %s", appErr.Route())
			}
			entries, err := os.ReadDir(dir)
			if err != nil || len(entries) != 4 {
				t.Errorf("the directory has %v (%v)", entries, err)
			}
		})
	}
}
