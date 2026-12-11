package cgen

import _ "embed"

// prelude is the start of every C file that Generate writes: the headers,
// and the helpers for what C leaves undefined (SPEC §7.1).
//
//go:embed prelude.h
var prelude string

// Threads is a C file that is built with the C of a program that has a
// Thread (lower.Program): the start of a thread with pthreads and the
// sizes of a mutex and of a condition variable, which the layer to the
// system of the runtime asks for (SPEC §16.6). The program's own C does
// not include <pthread.h>. (The file here is threads.c.txt: a Go package
// without cgo has no .c files.)
//
//go:embed threads.c.txt
var Threads string
