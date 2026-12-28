package lower

import (
	"strings"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/types"
)

// Steps (SPEC §8.1, §8.2, §21). Every function that is compiled from
// Varemara is a step of the route while it runs: it has a description
// that the program holds once, and a frame on its stack that points to
// the description and to the frame of its caller. The address of the
// frame is in the context from the start of the function to its end.
//
// No step, and so without a frame: a function of the package runtime or
// of a package of the standard library with //vare:nostep (SPEC P30), a
// function of C, and the small functions that the lowering writes around
// others (for an Itab, for a function used as a value, to compare and to
// hash). A piece of a program without the package runtime, in a
// test, has no steps at all: nothing there reads a route.

// The fields of a Frame and the one of the Context that holds the frame
// of the innermost step.
const (
	frameParent  = 0
	frameFn      = 1
	contextRoute = 0
)

// funcDescType returns the lowered struct of runtime.FuncDesc: the one of
// the package runtime when the program has it, which must have the
// fields of SPEC §21, and a struct with the same layout otherwise (a
// piece of a program, in a test).
func (l *lowerer) funcDescType() *Struct {
	if l.descType != nil {
		return l.descType
	}
	want := []Field{{"Name", l.StringType}, {"Pkg", l.StringType}, {"File", l.StringType}, {"Line", l.IntType}}
	if l.runtimePkg != nil {
		if obj, ok := l.runtimePkg.Scope().Lookup("FuncDesc").(*types.TypeName); ok {
			if st, ok := l.typ(obj.Type()).(*Struct); ok {
				same := len(st.Fields) == len(want)
				for i := 0; same && i < len(want); i++ {
					same = st.Fields[i].Name == want[i].Name && Same(st.Fields[i].Type, want[i].Type)
				}
				if same {
					l.descType = st
					return st
				}
			}
		}
		if l.err == nil {
			l.err = errors.New(TagRuntimeMismatch, "the type FuncDesc of the package runtime does not have the fields that the compiler writes (SPEC §21)",
				"type", RuntimePath+".FuncDesc")
		}
	}
	st := &Struct{Name: l.unique(RuntimePath+"_FuncDesc", "the description of a step"), Fields: want}
	l.prog.Types = append(l.prog.Types, st)
	l.descType = st
	return st
}

// fileName returns the name that the program has for the file that the
// set calls name (Options.Files).
func (l *lowerer) fileName(name string) string {
	if as, ok := l.opts.Files[name]; ok {
		return as
	}
	return name
}

// stepDesc makes the description of the step that fn is: its name as a
// route has it (SPEC §8.1: Func, Type.Method, Outer.func1, without the
// package and without type arguments), the path of its package, and the
// file and the line of its name.
func (l *lowerer) stepDesc(fn *Func) *Global {
	st := l.funcDescType()
	name := strings.TrimPrefix(fn.Name, l.path+".")
	at := l.set.Position(fn.Pos)
	at.File = l.fileName(at.File)
	g := &Global{
		Symbol:   l.symbol(fn.Symbol+"_step", "the step "+fn.Name),
		Type:     st,
		ReadOnly: true,
		Init: &StaticList{Typ: st, Elems: []Static{
			l.stringStatic(name), l.stringStatic(l.path), l.stringStatic(at.File), l.intConst(int64(at.Line)),
		}},
	}
	l.prog.Globals = append(l.prog.Globals, g)
	return g
}

// pushFrame makes the function being lowered a step, at its start: its
// frame, a hidden variable, gets the frame of the caller from the
// context and the description of the function, and the context gets the
// address of the frame. It comes before the function copies the context
// (ownContext), so that the copy has the frame too.
func (l *lowerer) pushFrame() {
	if l.noStep[l.path] || !l.hasRuntime {
		// The runtime is no step, and neither is a package with
		// //vare:nostep (SPEC P30); and a piece of a program without
		// the runtime, in a test, has nothing that reads a route.
		return
	}
	desc := l.step()
	var frame *Local
	if l.preFrame != nil {
		frame = l.preFrame
		l.fn.Locals = append(l.fn.Locals, frame)
		l.preFrame = nil
	} else if l.opts.Sites {
		frame = l.newLocal("frame", l.siteFrameType())
	} else {
		frame = l.newLocal("frame", l.FrameType)
	}
	l.frame = frame
	route := &FieldOf{X: &Deref{Ptr: &Load{X: &LocalRef{Local: l.ctx}}}, Index: contextRoute}
	l.assign(&FieldOf{X: l.framePlace(), Index: frameParent}, &Load{X: route})
	l.assign(&FieldOf{X: l.framePlace(), Index: frameFn}, &Convert{To: RawPtr, X: &AddrOf{X: &GlobalRef{Global: desc}}})
	l.assign(route, &AddrOf{X: l.framePlace()})
	if l.opts.Sites {
		l.noSite = &Assign{At: l.pos, Dst: l.siteWord(), Src: l.intConst(int64(NoSite))}
		l.emit(l.noSite)
	}
}

// framePlace returns the Frame of the function being lowered, which is its
// frame variable, or the first field of it when the variable has the word of
// a site after the Frame (site.go). The function must be a step.
func (l *lowerer) framePlace() Place {
	if l.opts.Sites {
		return &FieldOf{X: &LocalRef{Local: l.frame}, Index: 0}
	}
	return &LocalRef{Local: l.frame}
}

// popFrame takes the step of the function being lowered off the route,
// on a way out: the context that the function was given gets the frame
// of the caller back, also when the function works on a copy of it.
func (l *lowerer) popFrame() {
	if l.frame == nil {
		return
	}
	ctx := l.ctx
	if l.given != nil {
		ctx = l.given
	}
	route := &FieldOf{X: &Deref{Ptr: &Load{X: &LocalRef{Local: ctx}}}, Index: contextRoute}
	l.assign(route, &Load{X: &FieldOf{X: l.framePlace(), Index: frameParent}})
}

// ret ends the function being lowered, with value when it has a result:
// the step is taken off the route, and the function returns. The
// deferred calls have run. Working out value cannot end the program (it
// is an Expr), so the route still has the step wherever a panic can be.
func (l *lowerer) ret(at source.Pos, value Expr) {
	if value == nil && l.sig != nil && l.sig.Cant() {
		// A function that can fail returns its error: none (SPEC §21).
		value = zero(ErrorType)
	} else if l.opts.Evidence && l.frame != nil && l.sig != nil && l.sig.Cant() {
		// The error leaves the function here, after its deferred calls,
		// while its step is still on the route (evidence.go).
		value = l.settle(value)
		l.evidenceExit(value)
	}
	l.popFrame()
	l.emit(&Return{At: at, Value: value})
}

// writeCurrentContext writes the body of runtime.currentContext, which
// returns the context that it was given: the address that its caller
// has, as a pointer to the Context of the runtime. What the function
// has in the source is gone.
func (l *lowerer) writeCurrentContext() {
	fn := l.bySymbol[RuntimePath+"_currentContext"]
	if fn == nil || !l.reached(fn) {
		return // a runtime, or a program, that reads no route
	}
	if _, isPtr := fn.Result.(*Ptr); !isPtr || len(fn.Params) != 1 {
		if l.err == nil {
			l.err = errors.New(TagRuntimeMismatch, "a function of the package runtime does not have the signature that the compiler writes it with",
				"function", fn.Name, "have", signatureString(fn.Result, paramTypes(fn.Params)), "want", "func(*Context) *Context")
		}
		return
	}
	fn.Locals = nil
	fn.Body = []Stmt{
		&Return{At: fn.Pos, Value: &Convert{To: fn.Result, X: &Load{X: &LocalRef{Local: fn.Params[0]}}, Why: WhyRuntime}},
	}
}
