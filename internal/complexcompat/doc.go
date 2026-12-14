// Package complexcompat holds the test that the programs of testdata/run
// that work with complex numbers (SPEC §24.5) print what Go prints: the
// golden output of each is the output of the same program in Go, and the
// test runs it with the Go that is installed and compares. The bits of the
// results of + - * / and == of complex numbers are Go's, which is the point
// of step 39.2 (internal/lower/complex.go, std/runtime/complex.vare), and
// that fmt and strconv write them and read them as Go's do (step 39.3:
// 39.3-complex-fmt and 39.3-complex-parse). The bits of what math/cmplx
// gives are tested with internal/mathcompat.
package complexcompat
