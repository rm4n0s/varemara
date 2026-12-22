// Package calc has functions whose tests miss two places.
package calc

// Clamp returns x, and at most limit.
func Clamp(x, limit int) int {
	if x > limit { // ">=" does the same: no test can see it
		return limit
	}
	return x
}

var calls int

// Double returns 2x.
func Double(x int) int {
	calls++ // no test looks at it
	return x * 2
}

// Most is the largest number of its type: one more does not compile.
const Most uint8 = 255
