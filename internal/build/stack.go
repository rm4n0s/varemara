package build

import (
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/native"
	"github.com/rm4n0s/varemara/internal/profile"
)

// The stack of a program (SPEC §22.9): what "varemara stack" prints, and what
// -stack-limit holds a build to. The program is built as always, up to the point where
// the backend knows the frame of every function.

// asksStack reports whether the build has to know how much stack the program takes.
func (o *Options) asksStack() bool { return o.Stack || o.StackLimit > 0 }

// A stackAsk is a build that has to know it, or that writes the file of -flow. A nil one
// is any other build.
type stackAsk struct {
	program profile.Program // the program as it was lowered, with the calls that it can make
	opts    Options
	facts   native.Facts
	names   map[string]string // the symbols of the functions, by their names in C
	files   map[string]string // how the file of -flow names the files, by their names in the set
	object  string            // of a static library: the object that is in the archive
}

// cNames returns where the C backend writes the names of the functions, or nil.
func (a *stackAsk) cNames() map[string]string {
	if a == nil {
		return nil
	}
	return a.names
}

// native returns where the native backend writes what it knows, or nil.
func (a *stackAsk) native() *native.Facts {
	if a == nil {
		return nil
	}
	return &a.facts
}

// nativeFrames is where the frames of a native program come from.
const nativeFrames = "as the native backend writes them"

// nativeDone makes the report when the native backend has written the program, and
// reports whether the build ends here: nothing else was asked for, or the stack is
// larger than its limit.
func (a *stackAsk) nativeDone(res *Result) bool {
	if a == nil || !a.opts.asksStack() {
		return false
	}
	// The code in assembly that starts the program, or a thread, puts a Context on the
	// stack for the runtime.
	start := int(lower.Sizeof(lower.ContextType))
	from := nativeFrames
	if a.opts.Checked {
		from += ", in the checked mode"
	}
	frames := profile.Frames{Of: framesOf(&a.facts), Start: start, Thread: start, From: from}
	return a.done(profile.Stack(a.program, frames), res)
}

// framesOf returns the frames of the functions, by their symbols.
func framesOf(facts *native.Facts) map[string]profile.Frame {
	frames := map[string]profile.Frame{}
	for _, f := range facts.Funcs {
		frames[f.Func.Symbol] = profile.Frame{Size: int(f.Stack.Size), Pushed: int(f.Stack.Pushed)}
	}
	return frames
}

// done puts the report into the result, holds it to the limit, and reports whether the
// build ends here.
func (a *stackAsk) done(report *profile.StackReport, res *Result) bool {
	res.Stack = report
	if a.opts.StackLimit > 0 {
		report.Limit(a.opts.StackLimit, res.Diags)
	}
	return a.ended(res)
}

// ended reports whether the build ends with the report: nothing else was asked for, or
// the stack is larger than its limit. Then no program was written.
func (a *stackAsk) ended(res *Result) bool {
	return a != nil && (a.opts.Stack || res.Diags.Len() > 0)
}
