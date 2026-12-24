//go:build !race

package testbuild

// Race says whether the tests run under the race detector, where they do less.
const Race = false
