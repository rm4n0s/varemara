// Package lexer has the name of a package of SPEC P47, and its test runs all
// of it.
package lexer

// Upper says whether b is a capital letter.
func Upper(b byte) bool {
	return b >= 'A' && b <= 'Z'
}
