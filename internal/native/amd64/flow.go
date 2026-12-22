package amd64

import "github.com/rm4n0s/varemara/internal/lower"

// Where the calls and the loops of a function are in its code, for the file that a tool
// for times reads (SPEC §22.9).

// A Flow has the calls and the loops of one function, in the order of its code. The
// offsets count from the start of the function.
type Flow struct {
	Calls []FlowCall
	Loops []FlowLoop
}

// A FlowCall is one instruction that calls a function.
type FlowCall struct {
	At   int32       // where the instruction starts
	Stmt lower.Stmt  // the statement that it belongs to: a CallStmt, a Panic or a NilCheck; nil for a call that the backend writes for an operation
	Fn   *lower.Func // the function, or nil for one whose address the program works out
	Name string      // the name of a function that is none of the program
}

// A FlowLoop is a piece of code that is run again and again.
type FlowLoop struct {
	Stmt  *lower.Loop // the loop of the program, or nil for one that the backend writes for an operation
	Start int32       // where the instruction starts that the loop goes back to
	Back  []int32     // where the jumps back start
}

// A backJump is a jump to code that stands in front of it.
type backJump struct {
	at, to int32
}

// A tracker notes the flow of the function that is being written. A nil one notes
// nothing: only a build that writes the file asks.
type tracker struct {
	flow  Flow
	start int32 // where the function starts
	from  lower.Stmt
}

// begin starts a function, or starts it again.
func (t *tracker) begin(b *Buf) {
	b.track = t != nil
	b.backs = b.backs[:0]
	if t != nil {
		*t = tracker{start: int32(b.Len())}
	}
}

// statement says which statement the next call of call belongs to.
func (t *tracker) statement(s lower.Stmt) {
	if t != nil {
		t.from = s
	}
}

// call notes the call instruction that is written next.
func (t *tracker) call(b *Buf, fn *lower.Func) {
	if t != nil {
		t.flow.Calls = append(t.flow.Calls, FlowCall{At: int32(b.Len()) - t.start, Stmt: t.from, Fn: fn})
		t.from = nil
	}
}

// own notes the call of a function that is none of the program.
func (t *tracker) own(b *Buf, name string) {
	if t != nil {
		t.flow.Calls = append(t.flow.Calls, FlowCall{At: int32(b.Len()) - t.start, Name: name})
	}
}

// loop notes the start of a loop of the program, and returns what is to be called in front
// of its jump back.
func (t *tracker) loop(b *Buf, s *lower.Loop) (back func()) {
	if t == nil {
		return func() {}
	}
	i := len(t.flow.Loops)
	t.flow.Loops = append(t.flow.Loops, FlowLoop{Stmt: s, Start: int32(b.Len()) - t.start})
	return func() { t.flow.Loops[i].Back = []int32{int32(b.Len()) - t.start} }
}

// done returns the flow of the function that was written. A jump back that belongs to no
// loop of the program is one of a loop that the backend wrote.
func (t *tracker) done(b *Buf) Flow {
	if t == nil {
		return Flow{}
	}
	known := map[int32]bool{}
	for _, l := range t.flow.Loops {
		for _, at := range l.Back {
			known[at] = true
		}
	}
	own := map[int32]int{}
	for _, j := range b.backs {
		at, to := j.at-t.start, j.to-t.start
		if known[at] {
			continue
		}
		i, ok := own[to]
		if !ok {
			i = len(t.flow.Loops)
			own[to] = i
			t.flow.Loops = append(t.flow.Loops, FlowLoop{Start: to})
		}
		t.flow.Loops[i].Back = append(t.flow.Loops[i].Back, at)
	}
	return t.flow
}
