package main

import (
	"os/exec"
	"testing"

	"github.com/rm4n0s/varemara/internal/hosttest"
)

// covers: VR-3500
func TestCPerformanceReport(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("Python 3.11 or later is required for the C comparison")
	}
	cmd := hosttest.Timed(t, 30, "python3", "-B", "scripts/bench_c_test.py")
	cmd.Dir = "../.."
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("C comparison tests: %v\n%s", err, out)
	}
}
