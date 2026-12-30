//go:build !linux && !darwin

package build

// Without a measured budget, run a single compiler.
func hostMiB() int64 { return 0 }
