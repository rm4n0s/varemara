// Package embedd is the Go fixture of the tests of cmd/portcheck for the interfaces
// that are embedded in an interface: their methods are those of the interface, at its depth.
package embedd

// Base has a method.
type Base interface {
	Name() string
}

// Mid has Size and, through Base, Name: both at the depth of Mid.
type Mid interface {
	Base
	Size() int
}

// Inner has a Name of its own.
type Inner struct{}

// Name names.
func (Inner) Name() string { return "" }

// Holder has the Name of Inner, one depth down.
type Holder struct{ Inner }

// Both embeds Mid and Holder. Name of Mid is at depth 1 and Name of Inner at depth 2:
// the nearer one is the method of Both.
type Both struct {
	Mid
	Holder
}
