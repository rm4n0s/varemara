package e2e

import (
	"bytes"
	"os"
	"runtime"
	"testing"

	"github.com/rm4n0s/varemara/internal/testutil"
)

// TestIOSApp compares what the Swift screen prints with the checked-in
// transcript. build.sh manages its own installation and temporary project.
func TestIOSApp(t *testing.T) {
	if runtime.GOOS != "darwin" || runtime.GOARCH != "arm64" {
		t.Skip("requires Xcode on an Apple silicon Mac")
	}
	devices, err := testutil.Timed(t, 30, "xcrun", "simctl", "list", "devices", "available").CombinedOutput()
	if err != nil || !bytes.Contains(devices, []byte("iPhone")) {
		t.Skipf("Xcode needs an iPhone simulator: %v %s", err, devices)
	}
	compiler := testutil.BuildCompiler(t)
	cmd := testutil.Timed(t, 1500, "../../examples/ios/build.sh")
	cmd.Env = append(os.Environ(), "VAREMARA="+compiler)
	out, err := cmd.CombinedOutput()
	if err != nil || bytes.Contains(out, []byte("unable to open object file")) {
		t.Fatalf("iPhone app: %v\n%s", err, out)
	}
	t.Logf("%s", out)
}
