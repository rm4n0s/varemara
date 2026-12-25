package lowered

import (
	"fmt"
	"slices"
)

// Misfit is a statement whose parts do not fit together by their types.
type Misfit struct {
	Pos  Pos
	Text string // the line of the statement
	Why  string
}

// CheckTypes says which statements of the function do not have the types that
// the document asks for: the reader needs none of that to read a file, and the
// meaning of a statement stands on it.
func (f *Function) CheckTypes() []Misfit {
	c := &typeCheck{f: f}
	c.statements(f.Body)
	return c.list
}

type typeCheck struct {
	f      *Function
	list   []Misfit
	s      *Stmt
	labels []*Stmt
}

func (c *typeCheck) wrong(format string, args ...any) {
	c.list = append(c.list, Misfit{Pos: c.s.Pos, Text: c.s.String(), Why: fmt.Sprintf(format, args...)})
}

func (c *typeCheck) statements(list []*Stmt) {
	for _, s := range list {
		c.s = s
		c.statement(s)
	}
}

func (c *typeCheck) statement(s *Stmt) {
	c.value(s.Place)
	c.value(s.Value)
	for _, a := range s.Args {
		c.value(a)
	}
	switch s.Op {
	case Assign:
		c.same("the value", s.Value.Type, s.Place.Type)
	case Call:
		t := s.Value.Type
		if len(s.Args) != len(t.Params) {
			c.wrong("the call has %d values, and the function takes %d", len(s.Args), len(t.Params))
			return
		}
		for i, a := range s.Args {
			c.same(fmt.Sprintf("value %d", i+1), a.Type, t.Params[i])
		}
		if s.Place != nil {
			c.same("the result", t.Result, s.Place.Type)
			c.result(s)
		}
	case Atomic:
		c.atomic(s)
	case If:
		c.kind("the condition", s.Value, s.Value.Type.Kind == Bool)
		c.statements(s.Body)
		c.statements(s.Else)
	case Loop, Block:
		if slices.ContainsFunc(c.labels, func(l *Stmt) bool { return l.Word == s.Word }) {
			c.wrong("the label stands around itself")
		}
		c.labels = append(c.labels, s)
		c.statements(s.Body)
		c.labels = c.labels[:len(c.labels)-1]
	case Break:
		if !slices.ContainsFunc(c.labels, func(l *Stmt) bool { return l.Word == s.Word }) {
			c.wrong("no loop and no block around it has the label")
		}
	case Return:
		switch {
		case s.Value == nil && c.f.Result.Kind != Void:
			c.wrong("the function has a result")
		case s.Value != nil:
			c.same("the result", s.Value.Type, c.f.Result)
		}
	case Panic:
		if len(s.Args) > 3 {
			c.wrong("a panic has three values at most")
		}
		for _, a := range s.Args {
			c.kind("a value of a panic", a, a.Type.Integer())
		}
	}
}

// result demands that the result of a call or of an atomic operation goes to a
// variable of the function.
func (c *typeCheck) result(s *Stmt) {
	if s.Place.Op != LocalVar {
		c.wrong("the result goes to something else than a variable of the function")
	}
}

func (c *typeCheck) atomic(s *Stmt) {
	want := map[string]int{"load": 1, "registerload": 1, "cas": 3}[s.Word]
	if want == 0 {
		want = 2
	}
	if len(s.Args) != want {
		c.wrong("the operation has %d values, and takes %d", len(s.Args), want)
		return
	}
	at := s.Args[0].Type
	if at.Kind != Pointer || !at.Elem.scalar() {
		c.wrong("the operation is on what is no address of a number")
		return
	}
	for _, a := range s.Args[1:] {
		c.same("a value of the operation", a.Type, at.Elem)
	}
	if s.Place == nil {
		return
	}
	c.result(s)
	switch s.Word {
	case "cas":
		c.kind("the result", s.Place, s.Place.Type.Kind == Bool)
	case "store", "registerstore":
		c.wrong("the operation has no result")
	default:
		c.same("the result", at.Elem, s.Place.Type)
	}
}

// word is the kind of the numbers that count places: those of an `int` of the
// processor.
func (c *typeCheck) word() Kind {
	if c.f.Type.short {
		return Int32
	}
	return Int64
}

func (t *Type) scalar() bool { return !t.Aggregate() && t.Kind != Void }

func (c *typeCheck) same(what string, got, want *Type) {
	if !Same(got, want) {
		c.wrong("%s is of the type %s, and not %s", what, got, want)
	}
}

func (c *typeCheck) kind(what string, e *Expr, good bool) {
	if !good {
		c.wrong("%s is of the type %s", what, e.Type)
	}
}

// value looks at a value and at its parts.
func (c *typeCheck) value(e *Expr) {
	if e == nil {
		return
	}
	c.value(e.X)
	c.value(e.Y)
	switch e.Op {
	case Element:
		c.kind("an index", e.Y, e.Y.Type.Kind == c.word())
	case Unary:
		t := e.X.Type
		good := false
		switch e.Word {
		case "neg":
			good = t.Integer() || t.Float()
		case "not":
			good = t.Kind == Bool
		case "compl":
			good = t.Integer()
		case "sqrt":
			good = t.Kind == Float64
		default:
			good = t.Kind == Uint64
		}
		c.kind("what "+e.Word+" works on", e.X, good)
	case Binary:
		c.binary(e)
	case Convert:
		from, to := e.X.Type, e.Type
		good := from.scalar() && to.scalar()
		if from.Float() || to.Float() {
			good = good && (from.Float() || from.Integer()) && (to.Float() || to.Integer())
		}
		if e.Word != "" {
			good = good && (from.Address() || to.Address())
		}
		if !good {
			c.wrong("%s does not become %s", from, to)
		}
	case Saturate:
		if !e.X.Type.Float() || !e.Type.Integer() {
			c.wrong("%s does not become %s", e.X.Type, e.Type)
		}
	}
}

func (c *typeCheck) binary(e *Expr) {
	t := e.X.Type
	switch e.Word {
	case "+ptr":
		c.kind("what is no address", e.X, t.Kind == Ptr || t.Kind == Pointer)
		c.kind("a distance", e.Y, e.Y.Type.Kind == c.word())
		return
	case "<<", ">>", "<<?", ">>?":
		c.kind("what is shifted", e.X, t.Integer())
		c.kind("the count", e.Y, e.Y.Type.Kind == Uint64 || c.word() == Int32 && e.Y.Type.Kind == Uint32)
		return
	}
	c.same("the second value", e.Y.Type, t)
	good := t.Integer()
	switch e.Word {
	case "*high":
		good = t.Kind == Uint64
	case "+", "-", "*", "/":
		good = good || t.Float()
	case "&", "|", "^":
		good = good || t.Kind == Bool
	case "==", "!=":
		good = t.scalar()
	case "<", "<=", ">", ">=":
		good = good || t.Float() || t.Address()
	}
	c.kind("what "+e.Word+" works on", e.X, good)
}
