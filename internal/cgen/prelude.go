package cgen

import _ "embed"

// prelude is the start of every C file that Generate writes: the headers
// and the warnings that are off.
//
//go:embed prelude.h
var prelude string

// preludeInt has the helpers for what C leaves undefined (SPEC §7.1), as
// macros that write them for each type. Strict C has its own, written one by
// one (StrictHelpers).
//
//go:embed prelude_int.h
var preludeInt string

// prelude32 is what the C for a word of 32 bits has besides.
//
//go:embed prelude32.h
var prelude32 string

// preludeWasm has the function that clang calls by itself in a module of WebAssembly,
// and that is in no library there.
//
//go:embed prelude_wasm.h
var preludeWasm string

// Threads is a C file that is built with the C of a program that has a
// Thread (lower.Program): the start of a thread with pthreads and the
// sizes of a mutex and of a condition variable, which the layer to the
// system of the runtime asks for (SPEC §16.6). The program's own C does
// not include <pthread.h>. (The file here is threads.c.txt: a Go package
// without cgo has no .c files.)
//
//go:embed threads.c.txt
var Threads string
