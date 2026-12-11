// Package std holds the standard library of Varemara: packages written in
// Varemara (.vare files), the runtime included (SPEC §16.6, §17). The
// compiler carries them inside itself and reads them from FS when a program
// imports one.
package std

import "embed"

// FS has the directory of every package of the standard library, by its
// import path: the files of the package "encoding/json" are in
// "encoding/json".
//
//go:embed *
var FS embed.FS
