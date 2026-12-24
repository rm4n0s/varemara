package build

import (
	"testing"

	"github.com/rm4n0s/varemara/internal/hosttest"
)

// TestToldLinux runs the tests that nativeOnly skips on this machine.
func TestToldLinux(t *testing.T) {
	hosttest.ToldLinux(t, "nativeOnly", ".")
}
