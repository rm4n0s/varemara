// Package native shows that the code of the native backend does what the
// lowered form says, function by function (SPEC §22.5). It is written from
// docs/qualification/SHAPES-native.md and LOWERED.md. What it takes for granted
// is in docs/qualification/VALIDATION.md.
package native

import (
	"github.com/rm4n0s/varemara/check/lowered"
	"github.com/rm4n0s/varemara/check/x86"
)

// A word is what a function gets, or a call gives, in one register or in 8
// bytes of the stack: a number, or the address of a struct or an array.
type word struct {
	typ    *lowered.Type
	param  int  // the number of the parameter, or -1 for the address of the result
	float  bool // whether it goes to a register for floats
	reg    x86.Reg
	stack  int   // its number among those on the stack, from 0, or -1
	offset int64 // where the function keeps it: so many bytes below the frame pointer
}

// argumentRegisters are the registers for the words that are no floats, in
// their order.
func argumentRegisters() []x86.Reg {
	return []x86.Reg{x86.RDI, x86.RSI, x86.RDX, x86.RCX, x86.R8, x86.R9}
}

// words are the words of a call of a function of the type, in the order of the
// calling convention.
func words(t *lowered.Type) []word {
	var list []word
	result := t.Result.Aggregate() && t.Result.Size() > 0
	for i, p := range t.Params {
		if p.Size() > 0 {
			list = append(list, word{typ: p, param: i, float: p.Float()})
		}
		if i == 0 && result {
			list = append(list, word{typ: t.Result, param: -1})
		}
	}
	if len(t.Params) == 0 && result {
		list = append(list, word{typ: t.Result, param: -1})
	}
	ints, floats, stack := 0, 0, 0
	for i := range list {
		w := &list[i]
		w.stack = -1
		switch {
		case w.float && floats < 8:
			w.reg = x86.Reg(floats)
			floats++
		case !w.float && ints < len(argumentRegisters()):
			w.reg = argumentRegisters()[ints]
			ints++
		default:
			w.stack = stack
			stack++
		}
	}
	return list
}

// A frame says where everything of a function lies. Each place is a number of
// bytes from the frame pointer, which is below zero.
type frame struct {
	wide     bool // the frame starts at a multiple of 32
	words    []word
	params   []int64 // the place of each parameter
	vars     []int64 // the place of each variable
	wordsEnd int64   // the end of the words, downwards
	copies   int64   // the end of the copies of parameters
	end      int64   // the end of the variables: what a statement keeps lies below
	align    int64   // the largest alignment that something of it has
	result   int64   // where the address for the result is kept, or 0
}

// newFrame works out the frame of a function by the five sentences of the
// shapes document.
func newFrame(f *lowered.Function, wide bool) *frame {
	fr := &frame{wide: wide, words: words(f.Type), align: 1}
	at := int64(0)
	if wide {
		at = 8 // the first place keeps the stack pointer of the caller
	}
	place := func(size, align int64) int64 {
		at = (at + size + align - 1) / align * align
		fr.align = max(fr.align, align)
		return -at
	}
	fr.params = make([]int64, len(f.Params))
	next := 0
	// A parameter of no bytes lies where the words before it end.
	empty := func(before int) {
		for ; next < before; next++ {
			if p := f.Params[next].Type; p.Size() == 0 {
				fr.params[next] = place(0, p.Align())
			}
		}
	}
	for i := range fr.words {
		w := &fr.words[i]
		if w.param >= 0 {
			empty(w.param)
		} else {
			empty(min(1, len(f.Params)))
		}
		w.offset = place(8, 8)
		switch {
		case w.param < 0:
			fr.result = w.offset
		case !w.typ.Aggregate():
			fr.params[w.param] = w.offset
		}
	}
	empty(len(f.Params))
	fr.wordsEnd = -at
	for i, p := range f.Params {
		if p.Type.Aggregate() && p.Type.Size() > 0 {
			fr.params[i] = place(p.Type.Size(), p.Type.Align())
		}
	}
	fr.copies = -at
	for _, v := range f.Vars {
		fr.vars = append(fr.vars, place(v.Type.Size(), v.Type.Align()))
	}
	fr.end = -at
	return fr
}

// problem is what is wrong with the places of a frame, or "": two of them lie
// over each other, or one lies where its type cannot. The places are worked out
// here by a rule that makes none of it possible; this looks at the result and
// not at the rule.
func (fr *frame) problem(f *lowered.Function) string {
	type span struct{ lo, hi int64 }
	var spans []span
	bad := ""
	add := func(at int64, size, align int64) {
		if at >= 0 || at%align != 0 || at < fr.end {
			bad = "a place is outside the frame, or not at a multiple of its alignment"
		}
		if size > 0 {
			spans = append(spans, span{at, at + size})
		}
	}
	for _, w := range fr.words {
		add(w.offset, 8, 8)
	}
	for i, p := range f.Params {
		if p.Type.Aggregate() && p.Type.Size() > 0 {
			add(fr.params[i], p.Type.Size(), p.Type.Align())
		}
	}
	for i, v := range f.Vars {
		if v.Type.Size() > 0 {
			add(fr.vars[i], v.Type.Size(), v.Type.Align())
		}
	}
	// The places go downwards in this order, so each has to end where the one
	// before it starts, or below.
	top := int64(0)
	if fr.wide {
		top = -8
	}
	for _, s := range spans {
		if s.hi > top {
			bad = "two places of the frame lie over each other"
		}
		top = s.lo
	}
	if fr.align > 16 && !fr.wide {
		bad = "something in the frame needs a multiple of 32, and the frame does not start at one"
	}
	return bad
}
