// Package rand is the package of the import path embedv/rand/v2 of the tests of cmd/portcheck:
// as math/rand/v2, its name is not the last element of the path.
package rand

// Source gives numbers.
type Source interface {
	Uint64() uint64
}
