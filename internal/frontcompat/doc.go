// Package frontcompat holds the tests that compare the front end of the
// compiler, written in Go (internal/source, internal/token, internal/lexer and
// the packages after them), with the front end in Varemara (the packages
// std/vare/..., SPEC §25) over every source file of the repository: they must
// say the same, byte for byte.
//
// The Varemara side is the program of the module tools, tools/internal/dump,
// which "varemara dev tool dump" builds. A step that ports another package of
// the front end adds a subcommand of that program and a test here.
package frontcompat
