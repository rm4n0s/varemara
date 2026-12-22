package amd64

// How much stack a function uses (SPEC §22.9): what its prologue takes, and what the
// code behind it pushes for a moment.

// wordSize is how many bytes a push takes.
const wordSize = 8

// A depth follows what the code that is being written has on the stack below the frame:
// what it has now, and the most that it had. A push and its pop stand around the code of
// one value, whatever jumps are inside, so following the code in the order in which it is
// written gives the depth that it has when it runs.
type depth struct {
	now, most int32
}

// push notes n bytes that go on the stack.
func (d *depth) push(n int32) {
	d.now += n
	d.most = max(d.most, d.now)
}

// call notes that a function without a frame, which itself takes n bytes, is called
// from here.
func (d *depth) call(n int32) {
	d.push(wordSize + n)
	d.now -= wordSize + n
}

// A Frame is the stack that one function takes.
type Frame struct {
	Size   int32 // from the return address, which is a part of it, to the lower end of the frame
	Pushed int32 // the most that the code pushes below it for a moment; no call of another function stands inside
}

// featuresPushes is what the function FeaturesFunc takes, its return address left out.
const featuresPushes = 8

// alignLoss is the most that a function with a wide frame loses when it makes rbp a
// multiple of 32.
const alignLoss = 16

// frameOf returns the frame of a function whose prologue takes size bytes below rbp.
func (d *depth) frameOf(size int32, wide bool) Frame {
	f := Frame{Size: 2*wordSize + size, Pushed: d.most} // the return address and the old rbp
	if wide {
		f.Size += alignLoss
	}
	return f
}
