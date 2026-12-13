// Package errorscompat holds the test that Varemara and the Go package
// github.com/rm4n0s/errors read each other's errors as JSON (SPEC §9.8,
// docs/IMPLEMENTATION.md step 26.7).
//
// The compiler uses that package, and this test asks another copy of it:
// the one under reference/errors, which is the one that the language
// reproduces and which is not committed. The program in gen, a module of
// its own, is built against it. It writes the errors of
// testdata/run/26.7-compat/go_errors.vare, which is committed, and it
// reads what that program writes; the test here runs it when the
// reference is there, and is skipped when it is not.
package errorscompat
