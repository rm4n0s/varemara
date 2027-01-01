package scripts

import (
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
)

// releaseStep extracts a shell step from the Compile workflow for local testing.
func releaseStep(t *testing.T, name string) string {
	t.Helper()
	workflow := read(t, "../.github/workflows/compile.yml")
	_, step, found := strings.Cut(workflow, "- name: "+name+"\n")
	if !found {
		t.Fatalf("missing step %q", name)
	}
	step, _, _ = strings.Cut(step, "\n      - ")
	_, script, found := strings.Cut(step, "run: |\n")
	if !found {
		t.Fatalf("missing script for %q", name)
	}
	return strings.ReplaceAll("\n"+script, "\n          ", "\n")
}

// TestReleaseTagFormat runs the workflow's check without checking out a tag or uploading assets.
func TestReleaseTagFormat(t *testing.T) {
	script := releaseStep(t, "Check release tag format")
	for _, tt := range []struct {
		event, tag string
		valid      bool
	}{
		{"push", "v0.25.0", true},
		{"push", "v0.25.0-alpha.20270101235959", true},
		{"push", "v0.25.0-alpha.20280229000000", true},
		{"push", "v0.25.0-alpha.14", false},
		{"push", "v0.25.0-alpha.2027010100000", false},
		{"push", "v0.25.0-alpha.20270229000000", false},
		{"push", "v0.25.0-alpha.20270101240000", false},
		{"push", "v0.25.0-alpha.20270101235959x", false},
		{"workflow_dispatch", "v0.25.0-alpha.13", true},
		{"workflow_dispatch", "v0.25.0-alpha.20270102000000", true},
		{"workflow_dispatch", "v0.25.0-alpha.20271301000000", false},
	} {
		t.Run(tt.event+"/"+tt.tag, func(t *testing.T) {
			cmd := exec.Command("bash", "-e", "-c", script)
			cmd.Env = append(os.Environ(), "GITHUB_EVENT_NAME="+tt.event, "RELEASE_TAG="+tt.tag)
			out, err := cmd.CombinedOutput()
			if (err == nil) != tt.valid || (err != nil && !strings.Contains(string(out), "release tag")) {
				t.Fatalf("want valid=%t, got %v\n%s", tt.valid, err, out)
			}
		})
	}
}

// TestReleaseVisibility checks the arguments sent to gh without contacting GitHub.
func TestReleaseVisibility(t *testing.T) {
	script := releaseStep(t, "Publish the release and upload binaries")
	for _, tt := range []struct {
		tag   string
		alpha bool
	}{
		{"v0.25.0-alpha.20270101223330", true},
		{"v0.25.0", false},
	} {
		t.Run(tt.tag, func(t *testing.T) {
			cmd := exec.Command("bash", "-ec", "gh() { printf '%s\\n' \"$@\"; }\n"+script)
			cmd.Env = append(os.Environ(), "GITHUB_REPOSITORY=example/varemara", "RUNNER_TEMP="+t.TempDir(), "RELEASE_TAG="+tt.tag)
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("release step: %v\n%s", err, out)
			}
			args := strings.Split(string(out), "\n")
			if len(args) < 3 || !slices.Equal(args[:3], []string{"release", "create", tt.tag}) {
				t.Fatalf("unexpected gh arguments: %q", args)
			}
			// Supplying files to gh release create puts the release in draft during upload.
			upload := slices.Index(args, "upload")
			if upload < 4 || upload+1 >= len(args) || args[upload-1] != "release" || args[upload+1] != tt.tag {
				t.Fatalf("want a separate upload for %s, got %q", tt.tag, args)
			}
			for _, arg := range args[:upload] {
				if strings.HasSuffix(arg, ".tar.gz") || strings.HasSuffix(arg, "SHA256SUMS") {
					t.Errorf("asset passed to release create: %s", arg)
				}
			}
			for flag, want := range map[string]bool{
				"--verify-tag": true, "--prerelease": tt.alpha, "--latest=false": tt.alpha, "--draft": false,
			} {
				if slices.Contains(args, flag) != want {
					t.Errorf("want %s present=%t in %q", flag, want, args)
				}
			}
		})
	}
}
