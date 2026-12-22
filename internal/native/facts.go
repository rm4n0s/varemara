package native

import (
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/native/amd64"
)

// Facts are what the backend knows of the machine code that it wrote, for the report of
// the stack and the file for timing tools (SPEC §22.9).
type Facts struct {
	Funcs []FuncFacts // the functions of the program that have a body, in their order
}

// FuncFacts are the facts of one function.
type FuncFacts struct {
	Func   *lower.Func
	Symbol string
	Size   int // of its code, in bytes
	Stack  amd64.Frame
	Flow   amd64.Flow // where its calls and loops are
}
