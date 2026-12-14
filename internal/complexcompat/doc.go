// Package complexcompat holds the test that the programs of testdata/run
// that work with complex numbers (SPEC §24.5) print what Go prints: the
// golden output of each is the output of the same program in Go, and the
// test runs it with the Go that is installed and compares. The bits of the
// results of + - * / and == of complex numbers are Go's, which is the point
// of step 39.2 (internal/lower/complex.go, std/runtime/complex.vare).
package complexcompat
