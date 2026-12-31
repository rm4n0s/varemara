package scripts

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestProfileStdPlatforms(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("the profile table covers Linux and macOS")
	}
	const (
		linux = "SP-6 std:compress/gzip/gunzip.vare:179"
		mac   = "SP-3 std:c/c.vare:65"
		both  = linux + "<br>macOS " + mac
	)
	for _, tt := range []struct {
		name, platform, before, verdict, after string
		check                                  bool
		want                                   int
	}{
		{"check Linux", "linux", both, linux, both, true, 0},
		{"check macOS", "darwin", both, mac, both, true, 0},
		{"report a mismatch on macOS", "darwin", linux, mac, linux, true, 1},
		{"preserve macOS when writing Linux", "linux", both, "yes", "yes<br>macOS " + mac, false, 0},
		{"preserve Linux when writing macOS", "darwin", both, "yes", linux + "<br>macOS yes", false, 0},
		{"write the shared result once", "darwin", both, linux, linux, false, 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			readme := filepath.Join(dir, "README.md")
			table := func(profile string) string {
				return "| Package | Safety profile | Rule |\n| `net/http/cookiejar` | " + profile + " | `VL-0155`: rule |\n"
			}
			if err := os.WriteFile(readme, []byte(table(tt.before)), 0o644); err != nil {
				t.Fatal(err)
			}
			cc := filepath.Join(dir, "varemara")
			if err := os.WriteFile(cc, []byte(`#!/bin/sh
if [ "$1" = version ]; then printf 'native: %s\n' "$PROFILE_HOST"; exit; fi
[ "$1:$2" = dev:profile ] || exit 2
shift 2
for path; do printf '%s\t%s\n' "$path" "$PROFILE_VERDICT"; done
`), 0o755); err != nil {
				t.Fatal(err)
			}
			args := []string{"-platform", tt.platform, "-readme", readme}
			if tt.check {
				args = append(args, "-check")
			}
			cmd := exec.CommandContext(t.Context(), "./profile-std.sh", args...)
			cmd.Env = append(os.Environ(), "VAREMARA="+cc, "PROFILE_HOST="+runtime.GOOS+"/"+runtime.GOARCH, "PROFILE_VERDICT="+tt.verdict)
			out, err := cmd.CombinedOutput()
			if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != tt.want {
				t.Fatalf("profile-std.sh: %v\n%s", err, out)
			}
			if tt.want == 1 && !strings.Contains(string(out), "> | `net/http/cookiejar` | "+tt.verdict+" |") {
				t.Errorf("missing corrected row in %s", out)
			}
			got, err := os.ReadFile(readme)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != table(tt.after) {
				t.Errorf("table = %q, want %q", got, table(tt.after))
			}
		})
	}
}
