// Package embedv is the Go fixture of the tests of cmd/portcheck for an import whose
// package has a name that is not the last element of its path.
package embedv

import "embedv/rand/v2"

// Gen has the method of the source that it embeds.
type Gen struct {
	rand.Source
}
