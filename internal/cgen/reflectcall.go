package cgen

import (
	"fmt"
	"strconv"

	"github.com/rm4n0s/varemara/internal/lower"
)

// The call that the library makes by the address of a function
// (runtime.CallFunc, SPEC §16.4, §24.6). The native backend has a piece of
// assembly for it; here C has no way to put the arguments of a call that
// is known only while the program runs where the calling convention wants
// them, so the file has one small function for each signature that a call
// through reflect may have (lower.Program.CallShapes), and one that chooses
// among them by the number that the description of a function type or of a
// method carries (runtime.ReflFunc.Shape and ReflMethod.Shape).

// The fields of runtime.CallFrame, in their order (std/runtime/call.vare).
const (
	frameFn = iota
	frameShape
	frameN
	frameWords
	frameClasses
	frameRet
	frameRetF
)

// callClass says how the C backend and the native one hand a value over
// in a call: in a word of the integer registers, in one of the float
// registers, by its address, or not at all (SPEC §16.4). It is the
// classification of the native backend, which the library knows by the kind
// of a type.
type callClass int

const (
	callNone  callClass = iota // a type of no bytes: nothing is passed
	callInt                    // a number, a truth value, a pointer, a function pointer
	callFloat                  // a float
	callMem                    // a struct, an array, a vector: the address of it
)

// classOfCall returns the class of a value of the type t.
func classOfCall(t lower.Type) callClass {
	switch t.(type) {
	case nil:
		return callNone
	case *lower.Int, *lower.Bool, *lower.Ptr, *lower.FuncPtr:
		return callInt
	case *lower.Float:
		return callFloat
	}
	if lower.Sizeof(t) == 0 {
		return callNone
	}
	return callMem
}

// reflectCall writes the definition of the function that makes the call of
// a frame, which the program declares as f (lower.ReflectCallExtern), and the
// functions that it chooses among. The file that has the bodies of the
// functions of the program has it; the other, in a release, only the
// declaration.
func (g *generator) reflectCall(f *lower.Func) {
	frame := g.frameStruct(f)
	field := func(i int) string { return g.fields[frame][i] }
	note := g.callNote()
	for i, shape := range g.prog.CallShapes {
		g.callShape(i, shape, frame)
	}
	g.printf("\n/* A call by the address of a function (SPEC §16.4): the words of the frame are its arguments. */\n")
	g.printf("%s%s {\n", g.reflectLinkage(f), g.signature(f))
	g.printf("    uint64_t *w = (uint64_t *)fr->%s;%s\n", field(frameWords), note)
	g.printf("    (void)w;\n")
	g.printf("    switch (fr->%s) {\n", field(frameShape))
	for i := range g.prog.CallShapes {
		g.printf("    case %d:\n        vr_rcall_%d((vr_ctx *)ctx, fr->%s, w, fr);%s\n        break;\n", i, i, field(frameFn), note)
	}
	if g.strict {
		// Every description has the number of one of them.
		g.printf("    default:\n        break;\n    }\n}\n")
		return
	}
	g.printf("    default:\n        __builtin_trap(); /* the library gave a number that no signature has */\n        break;\n    }\n}\n")
}

// callNote returns the comment for the lines that make pointers of the words of
// a frame, in strict C.
func (g *generator) callNote() string {
	if !g.strict {
		return ""
	}
	return fmt.Sprintf(" /* E-%d */", exceptionCall)
}

// reflectLinkage returns the linkage of the function f of reflectCall in strict
// C, where only the file that has it may call it.
func (g *generator) reflectLinkage(f *lower.Func) string {
	if !g.strict {
		return ""
	}
	return g.linkage(f)
}

// frameStruct returns the struct that the parameter fr of the function
// that makes the call points to: runtime.CallFrame.
func (g *generator) frameStruct(f *lower.Func) *lower.Struct {
	p, _ := f.Params[1].Type.(*lower.Ptr)
	st, _ := p.Elem.(*lower.Struct)
	return st
}

// callShape writes the function that calls the code of the signature shape
// with the words of the frame: the first word is the address for a result that
// the function returns by an address, when there is one, then the second
// argument of the function, the parameters, and the address of each result
// that is written through a pointer (SPEC §21).
func (g *generator) callShape(n int, shape *lower.FuncPtr, frame *lower.Struct) {
	field := func(i int) string { return g.fields[frame][i] }
	note := g.callNote()
	frameType := g.structs[frame]
	g.printf("\nstatic void vr_rcall_%d(vr_ctx *ctx, void *fn, uint64_t *w, %s *fr) {\n", n, frameType)
	g.printf("    (void)w;\n    (void)fr;\n")
	result := shape.Result
	rc := classOfCall(result)
	at := 0
	sret := ""
	if rc == callMem {
		sret = "w[0]"
		at = 1
	}
	var args []string
	for i, p := range shape.Params {
		name := "a" + strconv.Itoa(i)
		switch i {
		case 0:
			args = append(args, "ctx")
			continue
		case 1:
			args = append(args, "(void *)(uintptr_t)w["+strconv.Itoa(at)+"]")
			at++
			continue
		}
		switch classOfCall(p) {
		case callNone:
			args = append(args, "("+g.typeName(p)+")"+g.zeroValue(p))
		case callInt:
			word := "w[" + strconv.Itoa(at) + "]"
			switch p.(type) {
			case *lower.Ptr, *lower.FuncPtr:
				args = append(args, "("+g.typeName(p)+")(uintptr_t)"+word)
			case *lower.Bool:
				args = append(args, "(bool)(("+word+" & UINT64_C(0xff)) != UINT64_C(0))")
			default:
				text := "(" + g.typeName(p) + ")" + word
				if t, ok := p.(*lower.Int); ok && t.Signed && g.strict {
					text = g.signedWord(t, "uint64_t", word)
				}
				args = append(args, text)
			}
			at++
		case callFloat:
			if g.strict {
				args = append(args, fmt.Sprintf("*(%s *)(&w[%d])", g.typeName(p), at))
				at++
				continue
			}
			g.printf("    %s %s = %s;\n    (void)__builtin_memcpy(&%s, &w[%d], sizeof %s);\n", g.typeName(p), name, g.constant(&lower.Const{Typ: p}), name, at, name)
			args = append(args, name)
			at++
		case callMem:
			load := "*(" + g.typeName(p) + " *)(uintptr_t)w[" + strconv.Itoa(at) + "]"
			if wide(p) {
				load = "VR_PASS(" + g.typeName(p) + ", " + load + ")"
			}
			args = append(args, load)
			at++
		}
	}
	call := "((" + g.typeName(shape) + ")fn)(" + join(args) + ")"
	if g.strict {
		call = "((" + g.typeName(shape) + ")(uintptr_t)fn)(" + join(args) + ")"
	}
	switch rc {
	case callNone:
		if g.strict && result != nil {
			call = "(void)" + call
		}
		g.printf("    %s;%s\n", call, note)
	case callInt:
		conv := "(uint64_t)"
		switch result.(type) {
		case *lower.Ptr, *lower.FuncPtr:
			conv = "(uint64_t)(uintptr_t)"
		}
		g.printf("    fr->%s = %s%s;%s\n", field(frameRet), conv, call, note)
	case callFloat:
		if g.strict {
			g.printf("    uint64_t bits = UINT64_C(0);\n    *(%s *)(&bits) = %s;%s\n    fr->%s = bits;\n", g.typeName(result), call, note, field(frameRetF))
			break
		}
		g.printf("    %s r = %s;%s\n    uint64_t bits = UINT64_C(0);\n    (void)__builtin_memcpy(&bits, &r, sizeof r);\n    fr->%s = bits;\n", g.typeName(result), call, note, field(frameRetF))
	case callMem:
		if wide(result) {
			call = "VR_TAKE(" + g.typeName(result) + ", " + arg(call) + ")"
		}
		g.printf("    *(%s *)(uintptr_t)%s = %s;%s\n", g.typeName(result), sret, call, note)
	}
	g.printf("}\n")
}

// join writes the arguments of a call.
func join(args []string) string {
	out := ""
	for i, a := range args {
		if i > 0 {
			out += ", "
		}
		out += a
	}
	return out
}
