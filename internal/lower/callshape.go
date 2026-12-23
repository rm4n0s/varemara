package lower

import (
	"github.com/rm4n0s/varemara/internal/types"
)

// The signatures of a call through reflect (SPEC §16.4, §24.6). The C backend
// has no function that makes a call with the words of a frame: it writes one
// small function for each signature that the program may call, and the
// description of a function type and of a method carries the number of its
// signature (runtime.ReflFunc.Shape and ReflMethod.Shape). The native backend
// has one piece of assembly for all of them and ignores the numbers.

// ReflectCallExtern is the name of the function of C or of assembly that
// makes the call for runtime.CallFunc (std/runtime/call.vare): call_amd64.s
// natively, and a function that the C backend writes. A program that has
// it in its functions calls through reflect.
const ReflectCallExtern = "vr_reflect_call"

// The functions of C that mark a range of memory for the address sanitizer
// (runtime.Poison, Unpoison and Sanitized, std/runtime/poison_libc.vare): the C
// backend writes them, with the calls of the sanitizer in a build that has it
// and with nothing in the others (SPEC §27.4).
const (
	PoisonExtern    = "vr_asan_poison"
	UnpoisonExtern  = "vr_asan_unpoison"
	SanitizedExtern = "vr_asan_active"
	// InstallExtern sets the callback of the reports of the address
	// sanitizer that calls Program.AsanReport (SPEC §27.4); it does nothing in a
	// program without that function and in a build without the sanitizer.
	InstallExtern = "vr_asan_install"
)

// callShape returns the number of the signature sig among the signatures that
// a call through reflect has, and adds it when it is new. Two signatures that
// lower to the same function are one.
func (l *lowerer) callShape(sig *types.Signature) uint64 {
	t := l.valueType(sig)
	key := t.String()
	if id, ok := l.callShapeIDs[key]; ok {
		return uint64(id)
	}
	if l.callShapeIDs == nil {
		l.callShapeIDs = map[string]int{}
	}
	id := len(l.callShapes)
	l.callShapeIDs[key] = id
	l.callShapes = append(l.callShapes, t)
	return uint64(id)
}

// finishCallShapes gives the function types and the methods that have a
// function their number, in a program that reaches runtime.CallFunc. It is
// done when the descriptions are, so that no signature is left out.
func (l *lowerer) finishCallShapes() {
	if !l.reflectCalls {
		return
	}
	for _, d := range l.iface.descs {
		if d.funcSig != nil {
			if id := l.callShape(d.funcSig); id != 0 {
				d.funcElems[rfuncShape] = &Const{Typ: l.UintType, Bits: id}
			}
		}
		for _, m := range d.methods {
			if m.sig == nil {
				continue
			}
			if id := l.callShape(m.sig); id != 0 {
				m.elems[methodShape] = &Const{Typ: l.UintType, Bits: id}
			}
		}
	}
	l.prog.CallShapes = l.callShapes
}
