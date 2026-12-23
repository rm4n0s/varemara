package lower

import (
	"strings"

	"github.com/rm4n0s/errors"
)

// The atomic operations (SPEC §12.2). The package sync/atomic declares a
// function for each, AddInt32 or CompareAndSwapPointer, and the runtime
// has a few for itself, atomicLoadUint32. The compiler writes the body
// of each as one Atomic: what the function has in the source says what
// the operation does, and is gone.

// AtomicPath is the import path of the package whose functions are the
// atomic operations.
const AtomicPath = "sync/atomic"

// atomicOps has the operations by the start of the name of a function,
// the longer names first.
var atomicOps = []struct {
	name string
	op   AtomicOp
	args int // after the address
}{
	{"CompareAndSwap", AtomicCompareAndSwap, 2},
	{"Load", AtomicLoad, 0},
	{"Store", AtomicStore, 1},
	{"Swap", AtomicSwap, 1},
	{"Add", AtomicAdd, 1},
	{"And", AtomicAnd, 1},
	{"Or", AtomicOr, 1},
}

// atomicTypes has what the rest of the name says the operation is on;
// "Uintptr" is a word of the target.
var atomicTypes = map[string]Type{
	"Int32": Int32Type, "Int64": Int64Type, "Uint32": Uint32Type, "Uint64": Uint64Type, "Pointer": RawPtr,
}

// atomicFunc reports whether the function with the name given of the
// package with the path given is an atomic operation, and which: a
// function of sync/atomic that is named after an operation and a type,
// or a function of the runtime with "atomic" in front of such a name.
func (l *lowerer) atomicFunc(path, name string) (op AtomicOp, on Type, args int, ok bool) {
	switch path {
	case AtomicPath:
	case RuntimePath:
		rest := strings.TrimPrefix(name, "atomic")
		if rest == name {
			return 0, nil, 0, false
		}
		name = rest
	default:
		return 0, nil, 0, false
	}
	for _, o := range atomicOps {
		if rest := strings.TrimPrefix(name, o.name); rest != name {
			if rest == "Uintptr" {
				return o.op, l.UintType, o.args, true
			}
			if t := atomicTypes[rest]; t != nil {
				return o.op, t, o.args, true
			}
		}
	}
	return 0, nil, 0, false
}

// writeAtomic writes the body of the atomic operation that fn is: one
// Atomic on what its first parameter points to, with the other
// parameters, and the result. A function that does not have the
// parameters of its operation is a mistake of the library.
func (l *lowerer) writeAtomic(fn *Func, op AtomicOp, on Type, args int) {
	result := on
	switch op {
	case AtomicStore:
		result = nil
	case AtomicCompareAndSwap:
		result = BoolType
	}
	if op != AtomicLoad && op != AtomicStore && op != AtomicSwap && op != AtomicCompareAndSwap && Same(on, RawPtr) {
		on = nil // no arithmetic on a pointer
	}
	same := on != nil && len(fn.Params) == 2+args && Same(fn.Result, result)
	if same {
		ptr, isPtr := fn.Params[1].Type.(*Ptr)
		same = isPtr && Same(ptr.Elem, on)
		for i := 0; same && i < args; i++ {
			same = Same(fn.Params[2+i].Type, on)
		}
	}
	if !same {
		if l.err == nil {
			l.err = errors.New(TagAtomicMismatch, "an atomic operation of the library does not have the signature that the compiler writes it with",
				"function", fn.Name, "have", signatureString(fn.Result, paramTypes(fn.Params)))
		}
		return
	}
	s := &Atomic{At: fn.Pos, Op: op, Addr: &Load{X: &LocalRef{Local: fn.Params[1]}}}
	for i := 0; i < args; i++ {
		s.Args = append(s.Args, &Load{X: &LocalRef{Local: fn.Params[2+i]}})
	}
	fn.Locals = nil
	fn.Body = []Stmt{s}
	if l.opts.NilChecks {
		fn.Body = []Stmt{&NilCheck{At: fn.Pos, Ptr: s.Addr}, s}
	}
	if result == nil {
		fn.Body = append(fn.Body, &Return{At: fn.Pos})
		return
	}
	out := &Local{Name: "out", Type: result}
	fn.Locals = []*Local{out}
	s.Dst = &LocalRef{Local: out}
	fn.Body = append(fn.Body, &Return{At: fn.Pos, Value: &Load{X: &LocalRef{Local: out}}})
}

// TagAtomicMismatch is the tag of the error that Lower returns when a
// function of the library that is named as an atomic operation does not
// have the parameters and the result of that operation.
const TagAtomicMismatch = "AtomicMismatch"
