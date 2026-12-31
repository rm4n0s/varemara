package cgen

import (
	"fmt"
	"maps"
	"math"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/rewrite"
)

// Plain C11 (SPEC §22.11, SC-1): what gcc and clang know beside it, and what
// they warn about, is taken out of the lowered form before the rest of the
// backend sees it.
//
//   - C11 has no type without a size. A struct without fields and an array
//     without elements are structs with one byte in C, for a variable, a
//     parameter and what a pointer points to. No value of one is ever read or
//     written, and none is a field or an element: nothing of the layout of SPEC
//     §21 changes.
//   - A comparison whose result does not depend on the program ("u >= 0") is
//     that result, a variable is not assigned to itself, and nothing is asked
//     twice in a row or for the same answer (plainIf).
//   - A program does not ask what the processor has: no line of strict C is
//     written for one, so the answer is that there is nothing.

// plain returns the body of f as strict C writes it. f is not changed.
func plain(f *lower.Func, rules rewrite.Table, words *lower.Layout) []lower.Stmt {
	return plainer{rules, words}.plainStmts(f.Body)
}

// A plainer takes out what strict C does not have. Where that is one piece of
// code for another it asks the table of the rules (SPEC §22.6).
type plainer struct {
	rules rewrite.Table
	words *lower.Layout
}

// applies asks for a rule about any value, without a constant.
func (r plainer) applies(rule *rewrite.Rule, v rewrite.Variant) bool {
	_, ok := r.rules.Apply(rule, v, 0, 0)
	return ok
}

// nothing reports whether a value of the type t has no size.
func nothing(t lower.Type) bool { return t != nil && lower.Empty(t) }

func (r plainer) plainStmts(in []lower.Stmt) []lower.Stmt {
	var out []lower.Stmt
	for _, s := range in {
		if s := r.plainStmt(s); s != nil {
			out = append(out, s)
		}
	}
	return out
}

// plainStmt returns the statement s, or nil for one that does nothing.
func (r plainer) plainStmt(s lower.Stmt) lower.Stmt {
	switch s := s.(type) {
	case *lower.Assign:
		if nothing(s.Dst.Type()) {
			return nil
		}
		c := &lower.Assign{At: s.At, Dst: r.plainPlace(s.Dst), Src: r.plainExpr(s.Src)}
		if from, ok := c.Src.(*lower.Load); ok && samePlace(c.Dst, from.X) && r.applies(rewrite.AssignItself, anything) {
			return nil
		}
		return c
	case *lower.CallStmt:
		c := *s
		if s.Dst != nil {
			c.Dst = r.plainPlace(s.Dst)
			if nothing(s.Dst.Type()) {
				c.Dst = nil
			}
		}
		c.Fn, c.Args = r.plainExpr(s.Fn), r.plainExprs(s.Args)
		return &c
	case *lower.Atomic:
		c := *s
		if s.Dst != nil {
			c.Dst = r.plainPlace(s.Dst)
		}
		c.Addr, c.Args = r.plainExpr(s.Addr), r.plainExprs(s.Args)
		return &c
	case *lower.NilCheck:
		return &lower.NilCheck{At: s.At, Ptr: r.plainExpr(s.Ptr), Place: s.Place}
	case *lower.If:
		return r.plainIf(&lower.If{At: s.At, Cond: r.plainExpr(s.Cond), Then: r.plainStmts(s.Then), Else: r.plainStmts(s.Else)})
	case *lower.Loop:
		return &lower.Loop{At: s.At, Label: s.Label, Body: r.plainStmts(s.Body)}
	case *lower.Block:
		return &lower.Block{At: s.At, Label: s.Label, Stmts: r.plainStmts(s.Stmts)}
	case *lower.Return:
		if s.Value == nil {
			return s
		}
		return &lower.Return{At: s.At, Value: r.plainExpr(s.Value)}
	case *lower.Panic:
		return &lower.Panic{At: s.At, Kind: s.Kind, Args: r.plainExprs(s.Args), Place: s.Place}
	}
	return s
}

// plainIf returns the statement c without what "min(x, 0)" and "max(x, 0)" ask
// for nothing: the same question again, and one with the same answer to both.
func (r plainer) plainIf(c *lower.If) lower.Stmt {
	if len(c.Then) == 1 {
		if again, ok := c.Then[0].(*lower.If); ok && again.Else == nil && sameNode(reflect.ValueOf(&c.Cond), reflect.ValueOf(&again.Cond)) &&
			r.applies(rewrite.IfTwice, condition) {
			c.Then = again.Then
		}
	}
	if len(c.Then) == 1 && len(c.Else) == 1 && ofVariables(c.Cond) && sameNode(reflect.ValueOf(&c.Then[0]), reflect.ValueOf(&c.Else[0])) &&
		r.applies(rewrite.IfSame, condition) {
		return c.Then[0]
	}
	return c
}

// ofVariables reports whether e compares variables of the function and constants
// only, so that nothing is lost when it is not asked.
func ofVariables(e lower.Expr) bool {
	switch e := e.(type) {
	case *lower.Const:
		return true
	case *lower.Binary:
		return e.Op.IsComparison() && ofVariables(e.X) && ofVariables(e.Y)
	case *lower.Load:
		_, ok := e.X.(*lower.LocalRef)
		return ok
	}
	return false
}

func (r plainer) plainPlace(p lower.Place) lower.Place {
	switch p := p.(type) {
	case *lower.Deref:
		return &lower.Deref{Ptr: r.plainExpr(p.Ptr)}
	case *lower.FieldOf:
		return &lower.FieldOf{X: r.plainPlace(p.X), Index: p.Index}
	case *lower.IndexOf:
		return &lower.IndexOf{X: r.plainPlace(p.X), Index: r.plainExpr(p.Index)}
	}
	return p
}

func (r plainer) plainExprs(in []lower.Expr) []lower.Expr {
	out := make([]lower.Expr, len(in))
	for i, e := range in {
		out[i] = r.plainExpr(e)
	}
	return out
}

func (r plainer) plainExpr(e lower.Expr) lower.Expr {
	if t := e.Type(); nothing(t) {
		return &lower.Zero{Typ: t}
	}
	switch e := e.(type) {
	case *lower.Load:
		return &lower.Load{X: r.plainPlace(e.X)}
	case *lower.AddrOf:
		return r.plainAddress(e.X)
	case *lower.Unary:
		return &lower.Unary{Op: e.Op, X: r.plainExpr(e.X)}
	case *lower.Binary:
		return r.plainBinary(e)
	case *lower.Convert:
		c := *e
		c.X = r.plainExpr(e.X)
		return &c
	case *lower.CPUFeatures:
		return &lower.Const{Typ: e.Type()}
	}
	return e
}

// plainAddress returns the address of a place. A field or an element without a
// size is not there in C: its address is worked out from the one of what it is
// a part of.
func (r plainer) plainAddress(p lower.Place) lower.Expr {
	t := p.Type()
	if at, ok := p.(*lower.Deref); ok && r.applies(rewrite.AddressOfPlace, anything) {
		return r.plainExpr(at.Ptr)
	}
	if !nothing(t) {
		return &lower.AddrOf{X: r.plainPlace(p)}
	}
	var whole lower.Place
	at := int64(0)
	switch p := p.(type) {
	case *lower.FieldOf:
		whole = p.X
		if st, ok := p.X.Type().(*lower.Struct); ok {
			at = r.words.OffsetOf(st, p.Index)
		}
	case *lower.IndexOf:
		whole = p.X
	default:
		return &lower.AddrOf{X: p}
	}
	x := r.plainAddress(whole)
	if at != 0 {
		x = &lower.Binary{Op: lower.PtrAdd, X: &lower.Convert{To: lower.BytePtr, X: x, Why: lower.WhyNothing}, Y: &lower.Const{Typ: lower.Int64Type, Bits: uint64(at)}}
	}
	return &lower.Convert{To: &lower.Ptr{Elem: t}, X: x, Why: lower.WhyNothing}
}

// plainBinary returns an operation on two values, or its result where a C
// compiler sees it too and warns.
func (r plainer) plainBinary(e *lower.Binary) lower.Expr {
	c := &lower.Binary{Op: e.Op, X: r.plainExpr(e.X), Y: r.plainExpr(e.Y), Wide: e.Wide}
	if ptr, ok := e.X.Type().(*lower.Ptr); ok && e.Op == lower.PtrAdd && nothing(ptr.Elem) {
		if _, ok := r.rules.Apply(rewrite.OffsetOfNothing, anything, 0, 0); ok {
			return c.X // the elements all stand in one place
		}
	}
	if result, ok := r.foregone(c); ok {
		value := &lower.Const{Typ: lower.BoolType}
		if result {
			value.Bits = 1
		}
		return value
	}
	return c
}

// The variants of the rules about anything and about a condition.
var (
	anything  = rewrite.Variant{T: rewrite.Address}
	condition = rewrite.Variant{T: rewrite.Type{Kind: rewrite.Truth, Bits: 1}}
)

// foregone returns the result of a comparison that has the same one for every
// value that its variables may have, and false for any other operation.
func (r plainer) foregone(e *lower.Binary) (result, ok bool) {
	if !e.Op.IsComparison() {
		return false, false
	}
	x, y := e.X, e.Y
	v := rewrite.Variant{T: lower.RuleType(x.Type()), Cmp: e.Op.Rule()}
	if _, isConst := x.(*lower.Const); isConst {
		if !r.applies(rewrite.CompareMirrored, v) {
			return false, false
		}
		x, y = y, x
		v.Cmp = rewrite.Mirrored(v.Cmp)
	}
	apply := func(rule *rewrite.Rule, c uint64) (bool, bool) {
		d, ok := r.rules.Apply(rule, v, c, 0)
		return d != 0, ok
	}
	constant, isConst := y.(*lower.Const)
	if v.T.Kind == rewrite.Float {
		// A float32 that became a float64, and a number that no float32 is.
		from, isConvert := x.(*lower.Convert)
		if !isConst || !isConvert {
			return false, false
		}
		v.From = lower.RuleType(from.X.Type())
		return apply(rewrite.EqualTooExact, math.Float64bits(constant.Float))
	}
	if !isConst {
		if !sameNode(reflect.ValueOf(x), reflect.ValueOf(y)) {
			return false, false
		}
		return apply(rewrite.CompareItself, 0)
	}
	if isAddress(x) {
		return apply(rewrite.AddressNotNil, constant.Bits)
	}
	if _, isInt := constant.Typ.(*lower.Int); !isInt {
		return false, false
	}
	v.From = origin(x)
	if result, ok := apply(rewrite.OrderBeyondLimits, constant.Bits); ok {
		return result, true
	}
	return apply(rewrite.EqualBeyondLimits, constant.Bits)
}

// origin returns the type that the integer e had before it was converted to
// types that have all the numbers of that one, as far as a C compiler looks: a
// number of a smaller type lies in the limits of that type.
func origin(e lower.Expr) rewrite.Type {
	t := lower.RuleType(e.Type())
	if from, ok := e.(*lower.Convert); ok && !from.Saturating {
		if _, isInt := from.X.Type().(*lower.Int); isInt {
			if u := origin(from.X); t.Holds(u) {
				return u
			}
		}
	}
	return t
}

// wasUnsigned reports whether the integer e was one without a sign before it was
// converted.
func wasUnsigned(e lower.Expr) bool {
	_, ok := e.Type().(*lower.Int)
	return ok && origin(e).Kind == rewrite.Unsigned
}

// isAddress reports whether e is the address of a variable or of a function,
// which is never nil.
func isAddress(e lower.Expr) bool {
	switch e := e.(type) {
	case *lower.FuncAddr, *lower.DataAddr:
		return true
	case *lower.Convert:
		_, isPtr := e.To.(*lower.Ptr)
		return isPtr && isAddress(e.X)
	case *lower.AddrOf:
		p := e.X
		for {
			switch q := p.(type) {
			case *lower.FieldOf:
				p = q.X
			case *lower.IndexOf:
				p = q.X
			case *lower.LocalRef, *lower.GlobalRef:
				return true
			default:
				return false
			}
		}
	}
	return false
}

// samePlace reports whether p and q are the same place, written the same way.
func samePlace(p, q lower.Place) bool {
	return sameNode(reflect.ValueOf(p), reflect.ValueOf(q))
}

// body returns the body of f that the file has.
func (g *generator) body(f *lower.Func) []lower.Stmt {
	if !g.strict || g.checked {
		return f.Body
	}
	body, ok := g.bodies[f]
	if !ok {
		body = plain(f, g.rules, g.words)
		g.bodies[f] = body
	}
	return body
}

// strictTypeDef writes the definition of a struct, or of the wrapper of an
// array, in strict C, and the check of its layout. What has no size is left
// out; its alignment goes to the field behind it, or to the whole when there is
// none.
func (g *generator) strictTypeDef(t lower.Type) {
	name := g.typeName(t)
	layout := fmt.Sprintf("sizeof(%s) == %d && _Alignof(%s) == %d", name, g.words.SizeOf(t), name, g.words.AlignOf(t))
	var fields []string
	comment, packed := "", ""
	switch t := t.(type) {
	case *lower.Struct:
		if t.Union {
			fields = append(fields, fmt.Sprintf("uint8_t vr_union_bytes[%d]", g.words.SizeOf(t)))
		}
		if t.Packed {
			packed = "__attribute__((packed)) "
			comment = fmt.Sprintf(" /* E-%d */", exceptionPacked)
		}
		asked, given := int64(1), int64(1) // the alignment that the fields left out had, and that the others have
		for i, f := range t.Fields {
			align := g.words.AlignOf(f.Type)
			if nothing(f.Type) {
				asked = max(asked, align)
				continue
			}
			decl := g.decl(f.Type, g.fields[t][i])
			if asked > align && !t.Packed {
				decl = fmt.Sprintf("_Alignas(%d) %s", asked, decl)
				align = asked
			}
			asked, given = 1, max(given, align)
			fields = append(fields, decl)
			layout += fmt.Sprintf(" && offsetof(%s, %s) == %d", name, g.fields[t][i], g.words.OffsetOf(t, i))
		}
		if whole := g.words.AlignOf(t); whole > given && len(fields) > 0 && !t.Packed {
			// The elements of a vector, or a last field without a size.
			fields[0] = fmt.Sprintf("_Alignas(%d) %s", whole, strings.TrimPrefix(fields[0], fmt.Sprintf("_Alignas(%d) ", whole)))
		}
	case *lower.Array:
		comment = " /* " + t.String() + " */"
		if !nothing(t.Elem) {
			fields = []string{fmt.Sprintf("%s[%d]", g.decl(t.Elem, "a"), max(t.Len, 1))}
		}
	}
	if len(fields) == 0 {
		fields = []string{"uint8_t none"}
	}
	g.printf("\n%s %s%s {%s\n    %s;\n};\n", aggregateTag(t), packed, name, comment, strings.Join(fields, ";\n    "))
	if !nothing(t) {
		g.printf("_Static_assert(%s, \"the layout of %s\");\n", layout, name)
	}
}

// A function of C that takes any number of arguments after the first few is
// declared so. //vare:variadic says how many the first few are (SPEC §14.1);
// this is the number for the ones that a program is likely to declare without
// it. A name that a program may give to a function of its own, such as warn and
// err, is not here: that one has no "...". The function shm_open has one on
// macOS alone, and elsewhere it is called in the same way with one.
var variadic = map[string]int{
	"open": 2, "openat": 3, "fcntl": 2, "ioctl": 2, "prctl": 1, "syscall": 1, "execl": 2, "execlp": 2, "execle": 2,
	"sem_open": 2, "shm_open": 2, "mq_open": 2, "semctl": 3, "mremap": 4, "ulimit": 1, "syslog": 2, "makecontext": 3,
	"printf": 1, "fprintf": 2, "dprintf": 2, "sprintf": 2, "snprintf": 3, "asprintf": 2, "scanf": 1, "fscanf": 2, "sscanf": 2,
	"wprintf": 1, "fwprintf": 2, "swprintf": 3, "wscanf": 1, "fwscanf": 2, "swscanf": 2, "strfmon": 3,
}

// foreign works out the one declaration of each function of C and of assembly
// (SPEC §14.1). It has its own name in strict C, and packages may declare it
// each in their own way: a parameter that is a pointer to two types is a "void
// *", and any other one has the type that the first declaration gives it. The
// calls through the others convert what they give and get (call). A function
// that the program itself defines under the name (//vare:export) is declared as
// it is defined. Which of them have a "..." is part of the declaration (opened).
func (g *generator) foreign() {
	defined := map[string]bool{}
	for _, f := range g.prog.Funcs {
		if f.Export != "" && g.named(f) {
			g.externs[f.Export] = f
			defined[f.Export] = true
		}
	}
	for _, f := range g.prog.Funcs {
		if f.Extern == "" || !g.named(f) || defined[f.Extern] || g.fromHost(f) {
			continue
		}
		first := g.externs[f.Extern]
		if first == nil {
			g.externs[f.Extern] = f
			continue
		}
		merged := *first
		merged.Params = nil
		for i, p := range first.Params {
			if i == len(f.Params) {
				break
			}
			merged.Params = append(merged.Params, &lower.Local{Name: p.Name, Type: commonPointer(p.Type, f.Params[i].Type)})
		}
		merged.Result = commonPointer(first.Result, f.Result)
		g.symbols[&merged] = g.symbols[f]
		g.externs[f.Extern] = &merged
	}
	g.opened()
}

// commonPointer returns t, or a pointer without a type when t and u are
// pointers to two types.
func commonPointer(t, u lower.Type) lower.Type {
	_, isPtr := t.(*lower.Ptr)
	_, isPtr2 := u.(*lower.Ptr)
	if isPtr && isPtr2 && !lower.Same(t, u) {
		return lower.RawPtr
	}
	return t
}

// opened works out which functions of C take any number of arguments, and how
// many parameters stand before their "...": what a declaration says with
// //vare:variadic, the least when several say it, or else what the table says,
// or else as many as every declaration has, when one has more than another.
func (g *generator) opened() {
	said := map[string]int{}
	for _, f := range g.prog.Funcs {
		if n := said[f.Extern]; f.Variadic > 0 && g.named(f) && (n == 0 || f.Variadic < n) {
			said[f.Extern] = f.Variadic
		}
	}
	for name, decl := range g.externs {
		fixed := said[name]
		if fixed == 0 {
			fixed = variadic[name]
		}
		for _, other := range g.prog.Funcs {
			if fixed == 0 && other.Extern == name && len(other.Params) > len(decl.Params) {
				fixed = len(decl.Params)
			}
		}
		if fixed > 0 && fixed <= len(decl.Params) && !decl.HasBody {
			g.open[name] = fixed
		}
	}
}

// foreignDecl writes the declaration of the function of C with the name given,
// without the semicolon.
func (g *generator) foreignDecl(name string) string {
	c := *g.externs[name]
	c.Variadic = g.open[name]
	g.symbols[&c] = g.symbols[g.externs[name]]
	return g.signature(&c)
}

// foreignCall returns the arguments of a call of f, a function of C, as its
// declaration has them, and the type of what the call returns. An argument
// behind the "..." keeps the type that the caller's own declaration gives it.
func (g *generator) foreignCall(f *lower.Func, args []lower.Expr) ([]lower.Expr, lower.Type) {
	decl := g.externs[f.Extern]
	if decl == nil || decl == f {
		return args, f.Result
	}
	fixed := len(decl.Params)
	if n := g.open[f.Extern]; n > 0 {
		fixed = n
	}
	out := make([]lower.Expr, len(args))
	for i, a := range args {
		if i < fixed && !lower.Same(decl.Params[i].Type, a.Type()) {
			a = &lower.Convert{To: decl.Params[i].Type, X: a, Why: lower.WhySource}
		}
		out[i] = a
	}
	return out, decl.Result
}

// exceptions of strict C that are no conversion of a pointer: the numbers of
// their entries in EXCEPTIONS.md.
const (
	exceptionAtomic = 10 // an atomic operation
	exceptionPacked = 12 // //vare:packed
	exceptionJump   = 13 // setjmp
	exceptionNames  = 21 // more names of a variable
	exceptionHost   = 22 // a function of the host of a module
	exceptionShown  = 23 // a function that a shared library of Windows shows
	exceptionWord   = 17 // the address of a function as a pointer to an object
	exceptionLink   = 24 // a function whose name for the linker is no name of C
)

// functionWord writes x, whose lowered type is from, as a value of the type to
// when one is the address of a function and the other the one of an object, and
// false for any other two. C11 has no conversion between them; it has one of
// each to a number and back, and leaves to the compiler what that gives.
func (g *generator) functionWord(to, from lower.Type, x string) (string, bool) {
	_, toFunc := to.(*lower.FuncPtr)
	_, fromFunc := from.(*lower.FuncPtr)
	_, toPtr := to.(*lower.Ptr)
	_, fromPtr := from.(*lower.Ptr)
	switch {
	case toPtr && fromFunc:
		g.excused[exceptionWord] = true
	case toFunc && fromPtr:
	default:
		return "", false
	}
	return "(" + g.typeName(to) + ")(uintptr_t)" + x, true
}

// strictAtomic writes an atomic operation as C11 has it, in <stdatomic.h>: on
// an object of an atomic type, which the memory of the program is taken for.
// The file asserts that the two have the same size and alignment.
func (g *generator) strictAtomic(s *lower.Atomic) {
	elem := s.Addr.Type().(*lower.Ptr).Elem
	name := g.typeName(elem)
	if _, isPtr := elem.(*lower.Ptr); isPtr {
		g.atomics["void *"] = true // every pointer to an object is like it on the targets
	} else {
		g.atomics[name] = true
	}
	call := func(fn string, args ...string) string {
		g.excused[exceptionAtomic] = true
		at := "(_Atomic(" + name + ") *)" + g.expr(s.Addr)
		return fn + "(" + strings.Join(append([]string{at}, args...), ", ") + ")"
	}
	store := func(value string) {
		if s.Dst == nil {
			g.linef("(void)%s;", value)
			return
		}
		g.linef("%s = %s;", unwrap(g.place(s.Dst)), value)
	}
	arg := func(i int) string { return g.value(s.Args[i]) }
	switch s.Op {
	case lower.AtomicLoad:
		store(call("atomic_load"))
	case lower.AtomicStore:
		g.linef("%s;", call("atomic_store", arg(0)))
	case lower.AtomicSwap:
		store(call("atomic_exchange", arg(0)))
	case lower.AtomicAnd:
		store(call("atomic_fetch_and", arg(0)))
	case lower.AtomicOr:
		store(call("atomic_fetch_or", arg(0)))
	case lower.AtomicAdd:
		// C11 gives the number from before.
		t := elem.(*lower.Int)
		before := call("atomic_fetch_add", arg(0))
		if s.Dst == nil {
			store(before)
		} else if t.Signed {
			store(g.strictHelper("add", t, before, arg(0)))
		} else {
			store(before + " + " + g.expr(s.Args[0]))
		}
	case lower.AtomicCompareAndSwap:
		// The function takes the address of the value that is expected, and
		// writes there what it found.
		g.linef("{")
		g.depth++
		g.linef("%s = %s;", g.decl(elem, "vr_old"), arg(0))
		store(call("atomic_compare_exchange_strong", "&vr_old", arg(1)))
		g.depth--
		g.linef("}")
	}
}

// strictHead starts a file of strict C: the headers of C11 that it uses, and
// the flags that it is built with and that change what C11 leaves open.
func strictHead(atomics map[string]bool) string {
	head := `/*
 * Written by the Varemara compiler with -strict-c. Do not edit.
 *
 * C11 that keeps the rules SC-1 to SC-12 of the Varemara specification
 * (section 22.11). A line that does not keep one ends with the number of
 * the reason in EXCEPTIONS.md. So do the flags that say what C11 leaves
 * open or to the compiler:
 */
`
	head += flagLines(strictFlags)
	head += "#include <stdbool.h>\n#include <stddef.h>\n#include <stdint.h>\n"
	if len(atomics) > 0 {
		head += "#include <stdatomic.h>\n\n/* An atomic object is like any other of its type. */\n"
	}
	for _, name := range slices.Sorted(maps.Keys(atomics)) {
		head += atomicLayout(name)
	}
	return head
}

// flagLines writes the comments about flags at the start of a file.
func flagLines(flags []strictFlag) string {
	text := ""
	for _, f := range flags {
		text += fmt.Sprintf("/* %s */ /* E-%d */\n", f.flag, f.exception)
	}
	return text
}

// atomicLayout writes the check that an atomic object of the C type name is like
// any other.
func atomicLayout(name string) string {
	return fmt.Sprintf("_Static_assert(sizeof(_Atomic(%[1]s)) == sizeof(%[1]s) && _Alignof(_Atomic(%[1]s)) == _Alignof(%[1]s), \"the layout of an atomic object\");\n", name)
}

// StrictWarnings returns the flags that turn off, for strict C, the warnings
// that are about what a program does and not about its C (exception E-19): a
// function that calls itself on every path, a step of the route that stays where
// a function ends the program, and a comparison whose result the C compiler finds
// out where the rules for comparisons (foregone) do not see it. With the optimizer there are the ones
// about what it finds on one path of the program, whether or not that path is
// ever taken. clang does not know them all; gcc says nothing about one that it
// does not know.
func StrictWarnings(optimized bool) []string {
	list := []string{"-Wno-unknown-warning-option", "-Wno-infinite-recursion", "-Wno-dangling-pointer", "-Wno-type-limits", "-Wno-tautological-compare"}
	if optimized {
		list = append(list, "-Wno-stringop-overflow", "-Wno-stringop-overread", "-Wno-array-bounds", "-Wno-nonnull", "-Wno-return-local-addr", "-Wno-return-stack-address")
	}
	return list
}

// A strictFlag is a flag of the C compiler with its entry in EXCEPTIONS.md.
type strictFlag struct {
	flag      string
	exception int
}

// strictFlags are the flags of strict C that change what a C compiler makes of
// a program that C11 allows, with their entries in EXCEPTIONS.md.
var strictFlags = []strictFlag{
	{"-fno-strict-aliasing -fno-finite-loops", 14},
	{"-ffp-contract=off", 15},
	{"-fno-builtin", 16},
	{"-Wno-infinite-recursion -Wno-dangling-pointer -Wno-type-limits -Wno-tautological-compare, and with the optimizer what it warns of", 19},
}

// longestString is the number of characters in a string literal that C11
// promises to take (5.2.4.1), without its 0. Both compilers warn about more.
const longestString = 4095

// byteList writes bytes as the start values of an array, sixteen in a line.
func (g *generator) byteList(b []byte) string {
	var s strings.Builder
	s.WriteString("{")
	for i, c := range b {
		if i > 0 {
			s.WriteString(",")
		}
		if i%16 == 0 {
			s.WriteString("\n   ")
		}
		s.WriteString(" " + g.constant(&lower.Const{Typ: lower.Uint8Type, Bits: uint64(c)}))
	}
	s.WriteString("\n}")
	return s.String()
}

// foreignNames gives the functions and the constants of C their own names,
// before anything else of the file gets one. A function of C with a "$" in its
// name (SPEC §14.1), which C11 has in no name, gets one that starts like the
// names of the compiler, so that nothing of the program has it.
func (g *generator) foreignNames() {
	spelled := map[string]string{} // the names in C of the ones with a "$"
	for _, f := range g.prog.Funcs {
		if name := f.Extern + f.Export; name != "" && !g.fromHost(f) { // a function has one of the two
			if strings.Contains(name, "$") {
				if spelled[name] == "" {
					spelled[name] = "vr_c" + strconv.Itoa(len(spelled)+1) + "_" + strings.ReplaceAll(name, "$", "_")
				}
				name = spelled[name]
			}
			g.symbols[f] = g.global.add0(name)
		}
	}
	g.externVars = map[string]*lower.Global{}
	for _, v := range g.prog.Globals {
		if v.Extern == "" {
			continue
		}
		g.symbols[v] = g.global.add0(v.Extern)
		if g.externVars[v.Extern] == nil {
			g.externVars[v.Extern] = v
		}
	}
}

// foreignFunc writes the prototype of f, a function of C or one for C, when it
// is the first one of its name.
func (g *generator) foreignFunc(f *lower.Func) {
	switch {
	case f.Export != "":
		// Another file calls it, which the compiler does not see.
		note, word := "exported", g.export(f)
		if word != "" {
			note += fmt.Sprintf(", E-%d", exceptionShown)
		}
		g.printf("%s%s; /* %s */\n", word, g.signature(f), note)
		return
	case f.Extern == lower.ReflectCallExtern || asanBodies[f.Extern] != "" || f.Extern == lower.InstallExtern:
		g.printf("%s%s;\n", g.linkage(f), g.signature(f)) // defined below
		return
	case g.declared[f.Extern] || g.externs[f.Extern] == nil || g.externs[f.Extern].Export != "":
		return
	}
	g.declared[f.Extern] = true
	link, note := "", ""
	switch {
	case returnsTwice[f.Extern]:
		note = fmt.Sprintf(" /* E-%d */", exceptionJump)
	case strings.Contains(f.Extern, "$"):
		link = " __asm__(" + g.linkName(f.Extern) + ")"
		note = fmt.Sprintf(" /* E-%d */", exceptionLink)
	}
	g.printf("%s%s%s;%s\n", g.comesBack(f), g.foreignDecl(f.Extern), link, note)
}

// returned writes call, whose C type is from, as a value of the type to.
func (g *generator) returned(to, from lower.Type, call string) string {
	switch to := to.(type) {
	case *lower.Ptr:
		if to.Elem != nil {
			g.excused[exceptionOf[lower.WhySource]] = true
		}
	case *lower.Int:
		if to.Signed {
			return g.signedWord(to, g.typeName(from), call)
		}
	}
	return "(" + g.typeName(to) + ")" + call
}

// strictSanitizerOptions is asanOptions for strict C, which is written for the
// one sanitizer that it is built with.
func strictSanitizerOptions(s Sanitizer) string {
	name := map[Sanitizer]string{Address: "asan", Thread: "tsan"}[s]
	if name == "" {
		return ""
	}
	return fmt.Sprintf(`
/* With the sanitizer: no memory is nil, not the end of the program. */
const char *__%[1]s_default_options(void);
const char *__%[1]s_default_options(void) {
    return "allocator_may_return_null=1";
}
`, name)
}
