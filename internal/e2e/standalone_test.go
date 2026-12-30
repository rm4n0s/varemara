package e2e

import (
	"os/exec"
	"runtime"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/testutil"
)

// covers c: VR-3493
func TestStandaloneExport(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("the offline fixture requires the macOS sandbox")
	}
	for _, tool := range []string{"cmake", "sandbox-exec", "clang", "timeout"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("offline build requires %s: %v", tool, err)
		}
	}
	compiler := testutil.BuildCompiler(t)
	for _, fixture := range []string{"small", "regexp", "lib"} {
		t.Run(fixture, func(t *testing.T) {
			cmd := testutil.Timed(t, 130, "scripts/standalone.sh", fixture)
			cmd.Dir = "../.."
			cmd.Env = append(testutil.CompilerEnv(compiler), "VAREMARA="+compiler)
			output, err := cmd.CombinedOutput()
			if err != nil || !strings.Contains(string(output), fixture+" matches original stdout, stderr and status 0") {
				t.Fatalf("%v\n%s", err, output)
			}
			t.Logf("%s", output)
		})
	}
}
