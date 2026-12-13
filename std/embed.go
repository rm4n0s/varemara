// Package std holds the standard library of Varemara: packages written in
// Varemara (.vare files), the runtime included (SPEC §16.6, §17). The
// compiler carries them inside itself and reads them from FS when a program
// imports one.
//
// FS names every file that the compiler carries (SPEC §16.7), so it is in a
// written file: a step that adds, renames or removes a file of the library
// runs "go generate ./std".
package std

//go:generate go run ../cmd/stdembed
