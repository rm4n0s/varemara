// Package deep has a loop that a change makes endless.
package deep

// Sum adds the numbers below n.
func Sum(n int) int {
	s := 0
	for i := 0; i < n; i++ {
		s += i
	}
	return s
}
