// Package half has two functions, and its test calls one of them.
package half

// Double returns twice n.
func Double(n int) int {
	return 2 * n
}

// Triple returns three times n; no test calls it.
func Triple(n int) int {
	return 3 * n
}
