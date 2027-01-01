package scripts

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// TestReleaseTagFormat runs the workflow's check without checking out a tag or uploading assets.
func TestReleaseTagFormat(t *testing.T) {
	workflow := read(t, "../.github/workflows/compile.yml")
	_, step, found := strings.Cut(workflow, "- name: Check release tag format\n")
	if !found {
		t.Fatal("missing release tag check")
	}
	step, _, _ = strings.Cut(step, "\n      - ")
	_, script, found := strings.Cut(step, "run: |\n")
	if !found {
		t.Fatal("missing release tag script")
	}
	script = strings.ReplaceAll("\n"+script, "\n          ", "\n")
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
