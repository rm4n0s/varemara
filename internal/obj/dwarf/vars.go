package dwarf

import (
	"cmp"
	"slices"
)

// A Var is a parameter or a variable of a function that the source declared.
type Var struct {
	Name string
	Type *Type
	// Param says that it is a parameter, which a debugger lists with the
	// arguments of the function.
	Param bool
	// Off is where it lives, from the register of the frame (rbp, x29 on arm64, or s0 on RISC-V). A variable has a place in the frame for
	// the whole run of the function (SPEC §16.4). Indirect says that the place
	// holds the address of the value, as for a parameter that is a struct.
	Off      int64
	Indirect bool
	// Wide says that the frame is aligned to 32 bytes (SPEC §16.4): that register is
	// then the only way to its places. Otherwise a debugger finds them from the
	// address of the frame, which the table of frames gives for every address
	// of the function, also in its prologue and in its epilogue, where the register is
	// not yet or no more the one of the function.
	Wide bool
	// Low and High are the first byte of the code where the name is visible
	// and the one behind its last, as offsets into the section .text, or both
	// 0 for the whole function.
	Low, High uint64
}

// A block is the vars of one lexical block, with the blocks inside it.
type block struct {
	low, high uint64
	vars      []Var
	inner     []*block
}

// blocksOf puts the variables that have a range into blocks that hold each
// other: a name that is visible from here to the end of its scope holds the
// ones declared behind it. Variables with the same range share a block; a
// range that would cross another is cut to what is inside it.
func blocksOf(vars []Var) []*block {
	ranged := make([]Var, 0, len(vars))
	for _, v := range vars {
		if v.High > v.Low {
			ranged = append(ranged, v)
		}
	}
	slices.SortStableFunc(ranged, func(a, b Var) int {
		if c := cmp.Compare(a.Low, b.Low); c != 0 {
			return c
		}
		return cmp.Compare(b.High, a.High)
	})
	var roots []*block
	var stack []*block
	for _, v := range ranged {
		for len(stack) > 0 && stack[len(stack)-1].high <= v.Low {
			stack = stack[:len(stack)-1]
		}
		if n := len(stack); n > 0 {
			v.High = min(v.High, stack[n-1].high)
		}
		if n := len(stack); n > 0 && stack[n-1].low == v.Low && stack[n-1].high == v.High {
			stack[n-1].vars = append(stack[n-1].vars, v)
			continue
		}
		b := &block{low: v.Low, high: v.High, vars: []Var{v}}
		if n := len(stack); n > 0 {
			stack[n-1].inner = append(stack[n-1].inner, b)
		} else {
			roots = append(roots, b)
		}
		stack = append(stack, b)
	}
	return roots
}

// A frameBase says where the places of a frame are counted from: the register of the
// frame, and how far the address of the frame lies above it.
type frameBase struct {
	reg   uint64
	above int64
}

// appendVars appends the entries of the variables of a function: its
// parameters, the variables that are visible everywhere, and the blocks.
func appendVars(b []byte, s *Section, vars []Var, base frameBase, offs map[*Type]uint32) []byte {
	for _, v := range vars {
		if v.Param {
			b = appendVar(b, abbrevParam, v, base, offs)
		}
	}
	for _, v := range vars {
		if !v.Param && v.High <= v.Low {
			b = appendVar(b, abbrevVar, v, base, offs)
		}
	}
	for _, blk := range blocksOf(vars) {
		b = appendBlock(b, s, blk, base, offs)
	}
	return b
}

func appendBlock(b []byte, s *Section, blk *block, base frameBase, offs map[*Type]uint32) []byte {
	b = appendULEB(b, abbrevBlock)
	s.Relocs = append(s.Relocs, Reloc{Offset: uint64(len(b)), Size: 8, Target: ToText})
	b = appendU64(b, blk.low)
	b = appendULEB(b, blk.high-blk.low)
	for _, v := range blk.vars {
		b = appendVar(b, abbrevVar, v, base, offs)
	}
	for _, in := range blk.inner {
		b = appendBlock(b, s, in, base, offs)
	}
	return append(b, 0)
}

// appendVar appends the entry of a variable: its name, its type and the
// expression that says where it lives.
func appendVar(b []byte, abbrev int, v Var, base frameBase, offs map[*Type]uint32) []byte {
	b = appendULEB(b, uint64(abbrev))
	b = appendString(b, v.Name)
	b = appendU32(b, offs[v.Type])
	var loc []byte
	if v.Wide {
		loc = append(loc, dwOpBreg0+byte(base.reg))
		loc = appendSLEB(loc, v.Off)
	} else {
		// The frame base is the address of the frame.
		loc = append(loc, dwOpFbreg)
		loc = appendSLEB(loc, v.Off-base.above)
	}
	if v.Indirect {
		loc = append(loc, dwOpDeref)
	}
	b = appendULEB(b, uint64(len(loc)))
	return append(b, loc...)
}
