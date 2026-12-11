// Package destinycompat holds the test that Varemara and the Go package
// github.com/rm4n0s/destiny read each other's recordings (SPEC §10.3,
// docs/IMPLEMENTATION.md step 10.7).
//
// The Go package is not a dependency of the compiler: it lies under
// reference/destiny, which is not committed. The program in gen, a
// module of its own, is built against it and makes the recordings of
// testdata/vtest/10.7-compat, which are committed; the test here runs
// that program again when the reference is there, and is skipped when
// it is not.
package destinycompat
