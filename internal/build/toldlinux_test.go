package build

import (
	"testing"

	"github.com/rm4n0s/varemara/internal/hosttest"
)

// TestToldLinux runs the tests that nativeOnly skips on this machine, and those of
// hostBackends, which has the C backend alone here, also by runTestProgram.
func TestToldLinux(t *testing.T) {
	hosttest.ToldLinux(t, []string{"nativeOnly", "hostBackends", "runTestProgram"}, ".")
}
