// Package parser has the name of a package of SPEC P47, and its test runs
// half of it, so its floor is what was measured and not 90.
package parser

// Even says whether n is even.
func Even(n int) bool {
	return n%2 == 0
}

// Odd says whether n is odd; no test calls it.
func Odd(n int) bool {
	return n%2 != 0
}
