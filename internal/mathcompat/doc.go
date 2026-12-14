// Package mathcompat holds the test that the package math of the
// standard library (std/math) gives the results of Go's package math to
// the last bit, and that its files are Go's files.
//
// Go has assembly for some functions on some processors (Exp and Log on
// amd64, for two), and what that assembly gives differs from Go's own
// Go code in the last bit here and there. The port is made from the Go
// code, so that is what it is compared with: the test copies the files
// of reference/go/src/math that are written in Go into a module of its
// own, without the branches to the assembly, builds the program
// testdata/run/11.6-bits against that copy with the Go that runs the
// tests, and compares what it prints with the golden output of that
// program, which the end-to-end tests compare with what the program
// prints when Varemara builds it. The compiler itself imports nothing
// of this.
//
// The same is done for std/math/cmplx (step 39.3): its files are Go's
// files, and the program testdata/run/39.3-cmplx-bits is built in Go
// against a copy of Go's packages math and math/cmplx without assembly.
package mathcompat
