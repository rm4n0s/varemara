package lower

import (
	"strconv"

	"github.com/rm4n0s/varemara/internal/types"
)

// What a call can reach (SPEC §22.8, SP-2): the lowered form of a call of a
// function value, or of a method of an interface, is a call by an address, and
// its type is the one of the machine, which has lost the names of the source.
// With Options.Links the lowering writes down, beside the program and without
// changing it, by which type of the source such a call was made
// (CallStmt.Through), which functions the program has as values of each of those
// types (Program.Values), and where a function was made from another one
// (Func.Stub, Func.Outer). The safety profile, the report of the stack and the
// file for timing tools read it (internal/profile).

// The keys of the functions that a description of a type holds (SPEC §21) and
// that the runtime calls by their address.
//
// The first two are those of the types that a value in an interface can have, the others
// those of every type, a key of a map among them. An interface type is no type of a value
// in an interface, so what compares two interfaces does not come back to itself by the
// function of such a type alone.
const (
	linkEqual    = "equal"
	linkHash     = "hash"
	linkKeyEqual = "key equal"
	linkKeyHash  = "key hash"
)

// LinkFunc is what the keys of the calls of a function value start with.
const LinkFunc = "func "

// linkedType is a type that has a number for the keys.
type linkedType struct {
	typ types.Type
	id  int
}

// linkKey returns the key of the type t, a function type or an interface type:
// two types that are identical have the same one, and no others.
func (l *lowerer) linkKey(kind string, t types.Type) string {
	bucket := types.IdentityKey(t)
	for _, have := range l.linkTypes[bucket] {
		if types.Identical(have.typ, t) {
			return kind + strconv.Itoa(have.id)
		}
	}
	if l.linkTypes == nil {
		l.linkTypes = map[string][]linkedType{}
	}
	l.linkCount++
	l.linkTypes[bucket] = append(l.linkTypes[bucket], linkedType{t, l.linkCount})
	return kind + strconv.Itoa(l.linkCount)
}

// funcLink returns the key of the calls of a value of the function type sig.
// The receiver of a method is no part of the type of its value.
func (l *lowerer) funcLink(sig *types.Signature) string {
	if !l.opts.Links {
		return ""
	}
	return l.linkKey(LinkFunc, sig.WithoutReceiver())
}

// methodLink returns the key of the calls of the method with the name given of
// a value of the interface type it.
func (l *lowerer) methodLink(it *types.Interface, name string) string {
	if !l.opts.Links {
		return ""
	}
	return l.linkKey("iface ", it) + "." + name
}

// link notes that the program has fn as a value that a call with the key
// reaches. A function is noted once.
func (l *lowerer) link(key string, fn *Func) {
	if !l.opts.Links || fn == nil {
		return
	}
	for _, have := range l.prog.Values[key] {
		if have == fn {
			return
		}
	}
	if l.prog.Values == nil {
		l.prog.Values = map[string][]*Func{}
	}
	l.prog.Values[key] = append(l.prog.Values[key], fn)
}

// linked returns the key given, or "" in a program without links.
func (l *lowerer) linked(key string) string {
	if !l.opts.Links {
		return ""
	}
	return key
}
