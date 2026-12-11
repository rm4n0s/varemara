package cgen

import _ "embed"

// prelude is the start of every C file that Generate writes: the headers,
// and the helpers for what C leaves undefined (SPEC §7.1).
//
//go:embed prelude.h
var prelude string
