// Package tools holds the tools of Varemara (SPEC §25): programs in Varemara,
// in the module tools, that the compiler carries inside itself as it carries
// the standard library. "varemara fmt" and the other commands that are tools
// build the package of the tool from these files the first time they are
// asked for and keep the program in the cache (step 42.1).
//
// FS names every file that the compiler carries, so it is in a written file: a
// step that adds, renames or removes a file of the tools runs "go generate
// ./tools".
package tools

//go:generate go run ../cmd/stdembed
