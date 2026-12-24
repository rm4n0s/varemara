package walk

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

// A BackJump is a jump at the offset At to code that stands in front of it.
type BackJump struct {
	At, To int32
}

// A Tracker notes the flow of the function that a generator is writing. A nil one notes
// nothing: only a build that writes the file asks. What its methods are told as at is the
// position in the buffer of the generator.
type Tracker struct {
	flow  Flow
	start int32 // where the function starts
	from  lower.Stmt
}

// Begin starts a function, or starts it again.
func (t *Tracker) Begin(at int) {
	if t != nil {
		*t = Tracker{start: int32(at)}
	}
}

// Statement says which statement the next call of Call belongs to.
func (t *Tracker) Statement(s lower.Stmt) {
	if t != nil {
		t.from = s
	}
}

// Call notes the call instruction that is written next.
func (t *Tracker) Call(at int, fn *lower.Func) {
	if t != nil {
		t.flow.Calls = append(t.flow.Calls, FlowCall{At: int32(at) - t.start, Stmt: t.from, Fn: fn})
		t.from = nil
	}
}

// Own notes the call of a function that is none of the program.
func (t *Tracker) Own(at int, name string) {
	if t != nil {
		t.flow.Calls = append(t.flow.Calls, FlowCall{At: int32(at) - t.start, Name: name})
	}
}

// Loop notes the start of a loop of the program. Back is called with what it returns, in
// front of the jump back of that loop.
func (t *Tracker) Loop(at int, s *lower.Loop) (loop int) {
	if t == nil {
		return 0
	}
	t.flow.Loops = append(t.flow.Loops, FlowLoop{Stmt: s, Start: int32(at) - t.start})
	return len(t.flow.Loops) - 1
}

// Back is described with Loop.
func (t *Tracker) Back(at, loop int) {
	if t != nil {
		t.flow.Loops[loop].Back = []int32{int32(at) - t.start}
	}
}

// Done returns the flow of the function that was written, whose jumps back are given. One
// that belongs to no loop of the program is one of a loop that the backend wrote.
func (t *Tracker) Done(backs []BackJump) Flow {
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
	for _, j := range backs {
		at, to := j.At-t.start, j.To-t.start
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

// A Frame is the stack that one function takes (SPEC §22.9).
type Frame struct {
	Size   int32 // what a call of it takes: from the return address, where the processor puts that on the stack, to the lower end of the frame
	Pushed int32 // the most that the code pushes below it for a moment; no call of another function stands inside
}
