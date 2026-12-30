// Package varemara carries the distribution notices for standalone exports.
package varemara

import "embed"

// Notices contains the compiler and library licences even after installation.
//
//go:embed LICENSE NOTICE third_party/*/LICENSE
var Notices embed.FS
