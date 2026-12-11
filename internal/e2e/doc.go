// Package e2e tests the compiler from end to end: its tests build every
// program under testdata/run of the repository with the command varemara,
// run it, and compare what it writes and its exit code with the files
// beside it (docs/IMPLEMENTATION.md, "Conventions of this guide").
package e2e
