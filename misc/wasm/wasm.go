// Package wasm holds the file of JavaScript that a page needs for a module of the
// target js/wasm32 (SPEC §23.1). The compiler carries it and writes it beside the
// module.
package wasm

import _ "embed"

// HostName is the name of the file.
const HostName = "varemara.js"

// Host is the file: a module of JavaScript with the functions run and load.
//
//go:embed varemara.js
var Host string
