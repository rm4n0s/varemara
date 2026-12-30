package lower

import (
	"github.com/rm4n0s/errors"
)

// The table of functions of a program that profiles itself (SPEC §25.6). The
// samples of a CPU profile are addresses, and the profile has to say which
// function each one is in, so a program that reaches runtime.ProfileStart has a
// row for every function that it was compiled with: its address, its name, the
// file and the line of its declaration. The descriptions of §21 have no address
// and are for steps only, so this table is a second one, made only when it is
// asked for: a program that does not reach the function has none, and is the
// same bytes as before.
//
// The compiler writes the bodies of runtime.profileFuncCount and
// runtime.profileFuncs, as it writes those of runtime.siteCount and
// runtime.sitePositions (site.go): the number of rows, and the address of a
// constant array with them. The rows are in the order of the functions of the
// program; the runtime sorts a copy by address when a profile starts, since the
// native backend writes the addresses (they are known when the program is
// linked) and the C compiler places the functions as it likes.

// profileRowType is the struct of one row of the table (runtime.ProfileFunc):
// the address of the code of the function, its name as the program writes it
// ("main.work"), the file as the program names it in a trace, and the line of
// the name.
func (l *lowerer) profileRowType() *Struct {
	st := &Struct{Name: l.unique(RuntimePath+"_profileFunc", "a row of the table of functions of a profile"), Fields: []Field{
		{"Addr", RawPtr}, {"Name", l.StringType}, {"File", l.StringType}, {"Line", l.IntType},
	}}
	l.prog.Types = append(l.prog.Types, st)
	return st
}

// writeProfileFuncs writes the bodies of runtime.profileFuncCount and
// runtime.profileFuncs when the program reaches either of them. It lists the
// functions that have code: not those of C or of assembly (Extern), which have
// no body here. What is not reached is not in the program, so it is not in the
// table.
func (l *lowerer) writeProfileFuncs() {
	count := l.bySymbol[RuntimePath+"_profileFuncCount"]
	table := l.bySymbol[RuntimePath+"_profileFuncs"]
	if count == nil || table == nil || !l.reached(count) && !l.reached(table) {
		return
	}
	for _, f := range []struct {
		fn   *Func
		want Type
	}{{count, l.IntType}, {table, RawPtr}} {
		if !Same(f.fn.Result, f.want) || len(f.fn.Params) != 1 {
			if l.err == nil {
				l.err = errors.New(TagRuntimeMismatch, "a function of the package runtime does not have the signature that the compiler writes it with",
					"function", f.fn.Name, "have", signatureString(f.fn.Result, paramTypes(f.fn.Params)), "want", signatureString(f.want, []Type{l.ContextPtr}))
			}
			return
		}
	}
	st := l.profileRowType()
	var elems []Static
	for _, f := range l.prog.Funcs {
		if f.Extern != "" || !f.HasBody && len(f.Body) == 0 {
			continue
		}
		at := l.set.Position(f.Pos)
		file := l.fileName(at.File)
		if !f.Pos.IsValid() {
			// A generated helper, such as equal(T), has no declaration
			// to attribute a sample to. Keep its line zero.
			file = "<generated>"
		}
		elems = append(elems, &StaticList{Typ: st, Elems: []Static{&FuncAddr{Fn: f}, l.stringStatic(f.Name), l.stringStatic(file), l.intConst(int64(at.Line))}})
	}
	arr := &Array{Len: int64(len(elems)), Elem: st}
	g := &Global{
		Symbol:   l.symbol(RuntimePath+"_profile_funcs", "the functions of the program, for a profile"),
		Type:     arr,
		ReadOnly: true,
		Init:     &StaticList{Typ: arr, Elems: elems},
	}
	l.prog.Globals = append(l.prog.Globals, g)
	count.Locals, table.Locals = nil, nil
	count.Body = []Stmt{&Return{At: count.Pos, Value: l.intConst(int64(len(elems)))}}
	table.Body = []Stmt{&Return{At: table.Pos, Value: &Convert{To: RawPtr, X: &AddrOf{X: &GlobalRef{Global: g}}}}}
}
