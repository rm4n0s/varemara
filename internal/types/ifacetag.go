package types

import (
	"github.com/rm4n0s/varemara/internal/ast"
)

// Tags of interface methods (SPEC §9.2, O5). A method of an interface
// may list tags after cant: "Read(p []byte) int cant EOF". Such a tag,
// Reader.Read.EOF, belongs to no function: nothing fails with it. It
// stands for the tags with its name of the methods with the name of its
// method, of every type of the program that satisfies the interface. So
// it is no value: it is compared with a tag, and it is a case of a
// switch on an error, and both ask whether the tag of the error is one
// of those it stands for.

// typeIfaceTag is the type of an expression that names a tag of an
// interface method. It is the type tag for a comparison, and nothing can
// be assigned from it.
var typeIfaceTag = &Basic{Tag, 0, "tag"}

// Interface returns the interface that the tag belongs to when it is a
// tag of an interface method, and the name of that method; nil for a tag
// of a function.
func (t *TagName) Interface() (*Interface, string) { return t.iface, t.method }

// interfaceTags makes the tags of the method with the name given of the
// interface ityp, which is being made.
func (check *Checker) interfaceTags(cant *ast.CantClause, ityp *Interface, method string) []*TagName {
	tags := check.newTags(cant, check.pkg, "", nil)
	for _, t := range tags {
		t.iface = ityp
		t.method = method
	}
	return tags
}

// ifaceTagOf returns the tag of an interface method that x names, or
// nil.
func ifaceTagOf(x *operand) bool {
	return x.mode != invalid && x.typ == typeIfaceTag
}

// noIfaceTag reports the use of a tag of an interface method as a
// value, and reports whether x was one.
func (check *Checker) noIfaceTag(x *operand) bool {
	if !ifaceTagOf(x) {
		return false
	}
	check.errorf(x.Pos(), "%s is no value: the tag of an interface method stands for the tags of the methods behind the interface (compare it with a tag, or make it a case of a switch on an error)", x.expr)
	x.mode = invalid
	return true
}
