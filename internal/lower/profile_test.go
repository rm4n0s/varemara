package lower_test

import (
	"testing"

	"github.com/rm4n0s/varemara/internal/lower"
)

// TestProfileTableWritten checks the two functions of the runtime whose bodies
// the compiler writes in a program that reaches runtime.ProfileStart
// (runtime.profileFuncCount and runtime.profileFuncs): the number of the
// functions of the program that have code, and a constant array with a row for
// each, the address of the function first. A program that does not profile has
// neither.
func TestProfileTableWritten(t *testing.T) {
	prog, _ := loadProgramWith(t, "../../testdata/lower/profile-table", lower.Options{})
	count, ok := constBody(funcByName(prog, "runtime_profileFuncCount"))
	if !ok {
		t.Fatalf("runtime.profileFuncCount has the body of the source: %v", funcByName(prog, "runtime_profileFuncCount"))
	}
	var table *lower.Global
	for _, g := range prog.Globals {
		if g.Symbol == "runtime_profile_funcs" {
			table = g
		}
	}
	if table == nil {
		t.Fatal("no table of the functions")
	}
	array, ok := table.Type.(*lower.Array)
	if !ok || uint64(array.Len) != count || !table.ReadOnly {
		t.Fatalf("the table is %v, read only %v: want an array of %d rows", table.Type, table.ReadOnly, count)
	}
	list, ok := table.Init.(*lower.StaticList)
	if !ok || uint64(len(list.Elems)) != count {
		t.Fatalf("the table has the value %v", table.Init)
	}

	// Every function that has code is a row, once, with its name, its file and
	// its line; no function of C or of assembly is.
	rows := map[*lower.Func]*lower.StaticList{}
	for i, elem := range list.Elems {
		row := elem.(*lower.StaticList)
		addr, ok := row.Elems[0].(*lower.FuncAddr)
		if !ok {
			t.Fatalf("row %d starts with %v, not the address of a function", i, row.Elems[0])
		}
		if rows[addr.Fn] != nil {
			t.Errorf("%s is in the table twice", addr.Fn.Name)
		}
		rows[addr.Fn] = row
	}
	want := 0
	for _, fn := range prog.Funcs {
		if fn.Extern != "" || !fn.HasBody && len(fn.Body) == 0 {
			if rows[fn] != nil {
				t.Errorf("%s has no code here and is in the table", fn.Name)
			}
			continue
		}
		want++
		row := rows[fn]
		if row == nil {
			t.Errorf("%s is not in the table", fn.Name)
			continue
		}
		if row.Elems[1] == nil || row.Elems[2] == nil && fn.Name == "main.work" {
			t.Errorf("%s: name %v, file %v", fn.Name, row.Elems[1], row.Elems[2])
		}
		if line := row.Elems[3].(*lower.Const).Bits; line == 0 && fn.Name == "main.work" {
			t.Errorf("%s has no line", fn.Name)
		}
	}
	if want != int(count) {
		t.Errorf("the table has %d rows, the program %d functions with code", count, want)
	}
	for _, name := range []string{"main_work", "main_main", "runtime_ProfileNote", "main_handler"} {
		if fn := funcByName(prog, name); fn == nil || rows[fn] == nil {
			t.Errorf("%s is not a row of the table", name)
		}
	}

	// Without a call of runtime.ProfileStart the functions are not reached and
	// no table is written.
	plain, _ := loadProgramWith(t, "../../testdata/lower/profile-plain", lower.Options{})
	if funcByName(plain, "runtime_profileFuncCount") != nil || funcByName(plain, "runtime_profileFuncs") != nil || funcByName(plain, "runtime_ProfileStart") != nil {
		t.Error("a program that does not profile has the functions of the table")
	}
	for _, g := range plain.Globals {
		if g.Symbol == "runtime_profile_funcs" {
			t.Error("a program that does not profile has the table")
		}
	}
}
