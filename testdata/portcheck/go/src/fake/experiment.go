//go:build experiment

package fake

// Experimental is in a build with the tag experiment.
func Experimental() int { return Limit }
