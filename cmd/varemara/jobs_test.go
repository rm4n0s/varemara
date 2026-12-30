package main

import (
	"github.com/rm4n0s/errors"
	"testing"
)

// covers: VR-3480
func TestCJobFlag(t *testing.T) {
	for _, command := range []string{"build", "run", "test"} {
		for _, value := range []string{"3", "0", "-2", "ten", "", "100000000000000000000000"} {
			o, _, err := buildFlags(command, []string{"-backend", "c", "-j", value, "."})
			if value == "3" {
				if err != nil || o.Jobs != 3 {
					t.Fatalf("%s -j 3: %d %v", command, o.Jobs, err)
				}
				continue
			}
			e, ok := errors.FromError(err)
			if !ok || e.Tag != tagCJobs || !e.HasRoute("buildFlags.BadCJobCount") {
				t.Fatalf("%s -j %q: %#v", command, value, err)
			}
		}
	}
}
