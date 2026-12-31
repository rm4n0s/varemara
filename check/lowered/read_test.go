package lowered

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"
)

func everything(t *testing.T) string {
	t.Helper()
	text, err := os.ReadFile(filepath.Join("testdata", "everything.low"))
	if err != nil {
		t.Fatal(err)
	}
	return string(text)
}

// TestReadBack reads a file that has every line and every value of the format,
// and writes it again.
func TestReadBack(t *testing.T) {
	text := everything(t)
	p, err := Read([]byte(text))
	if err != nil {
		appErr, _ := errors.FromError(err)
		t.Fatalf("%v: %v", err, appErr.Metadata)
	}
	if got := Write(p); !bytes.Equal(got, []byte(text)) {
		t.Errorf("written again, the file is\n%s", got)
	}
	f := p.Function("values")
	if f == nil || len(f.Params) != 7 || len(f.Vars) != 3 || f.Pos != (Pos{1, 30, 6}) {
		t.Fatalf("the function values was read as %+v", f)
	}
	if at := f.Body[1].Pos; at != (Pos{2, 31, 2}) {
		t.Errorf("the second statement stands at %+v", at)
	}
	if f := p.Function("handler"); f.Export != "on_event" || f.Context != f.Vars[0] || !f.Vars[1].Temp {
		t.Errorf("the function handler was read as %+v", f)
	}
	if f := p.Function("main_ticks"); f == nil || f.Extern != "GetTickCount64" || f.Module != "kernel32.dll" {
		t.Errorf("the function main_ticks was read as %+v", f)
	}
	if s := p.Struct("int8"); s == nil || s.Type == p.types["int8"] {
		t.Errorf("a struct with the name of a type of the format is %v", s)
	}
	if !Same(p.Struct("Lanes").Type, p.Struct("Lanes").Type) || Same(p.Struct("Slice[main_Pair]").Type, p.Struct("Dynamic[main_Pair]").Type) {
		t.Error("the types are not told apart")
	}

	open := strings.Replace(text, `extern "memcpy"`, `extern "memcpy" variadic 2`, 1)
	if p, err = Read([]byte(open)); err != nil {
		t.Fatal(err)
	}
	if f := p.Function("memcpy"); f.Variadic != 2 {
		t.Errorf("the function with a ... was read as %+v", f)
	}
	if got := Write(p); !bytes.Equal(got, []byte(open)) {
		t.Errorf("written again, the file with a ... is\n%s", got)
	}
}

// TestDocument reads the example of LOWERED.md, with the types of the runtime
// that it needs and leaves out.
// covers: VR-1984
func TestDocument(t *testing.T) {
	text, err := os.ReadFile(filepath.Join("..", "..", "docs", "qualification", "LOWERED.md"))
	if err != nil {
		t.Fatal(err)
	}
	_, block, found := strings.Cut(string(text), "```lowered\n")
	block, _, _ = strings.Cut(block, "```")
	if !found {
		t.Fatal("LOWERED.md has no block of the lowered form")
	}
	block = strings.Replace(block, "type main_Pair", "type Context size 8 align 8 builtin {\n\troute ptr at 0\n}\ntype main_Pair", 1)
	block = strings.Replace(block, "end 8", "end 2", 1)
	p, err := Read([]byte(block))
	if err != nil {
		appErr, _ := errors.FromError(err)
		t.Fatalf("%v: %v", err, appErr.Metadata)
	}
	if got := string(Write(p)); got != block {
		t.Errorf("written again, the example is\n%s", got)
	}
}

// TestDamage changes one place of the file with every form, and demands the
// error that tells what is wrong.
func TestDamage(t *testing.T) {
	text := everything(t)
	for _, c := range []struct {
		name     string
		old, new string
		route    string
		says     string
	}{
		{"another version", "varemara lowered 2", "varemara lowered 1", "Read.UnknownVersion",
			`the file does not start with the line "varemara lowered 2"; line varemara lowered 1`},
		{"a file of something else", "varemara lowered 2\n", "", "Read.UnknownVersion",
			`the file does not start with the line "varemara lowered 2"; line target "linux/amd64"`},
		{"two entries", "entry \"handler\"\n", "entry \"handler\"\nentry \"handler\"\n", "Read->reader.heads.WrongOrder",
			"a line entry may not stand here; behind entry; line 4"},
		{"an entry behind the files", "\ntype ", "\nentry \"handler\"\ntype ", "Read->reader.heads.WrongOrder",
			"a line entry may not stand here; behind file; line 10"},
		{"an address that is too large", "base 1844674407", "base 9844674407", "Read->reader.heads->reader.address.UnexpectedText",
			"expected a number; column 26; found 98446744073709547520; line 4"},
		{"an address with zeros in front", "base ", "base 0", "Read->reader.heads->reader.address.UnexpectedText",
			"expected a number; column 27; found 018446744073709547520; line 4"},
		{"two sanitizers", "sanitize \"thread\"\n", "sanitize \"thread\"\nsanitize \"address\"\n", "Read->reader.heads.WrongOrder",
			"a line sanitize may not stand here; behind sanitize; line 6"},
		{"an unknown sanitizer", "sanitize \"thread\"", "sanitize \"memory\"", "Read->reader.heads.UnknownName",
			"no sanitizer has the name; line 5; name memory"},
		{"a character outside ASCII", "hell", "hellö", "Read.NotASCII",
			"the file has a character that is not ASCII; offset 855"},
		{"no end of the last line", "end 8 2 9 6\n", "end 8 2 9 6", "Read.CutOff",
			"the last line of the file has no end"},
		{"no last line", "end 8 2 9 6\n", "", "Read.CutOff",
			"the file does not end with a line end; line 107"},
		{"a function without an end", "\treturn (%i &^ 1)\n}\n", "\treturn (%i &^ 1)\n", "Read->reader.heads->reader.function.CutOff",
			"the file ends in a function; name values"},
		{"a struct without an end", text[strings.Index(text, "\troute ptr at 0"):], "\troute ptr at 0\nend 1 0 0 0\n",
			"Read->reader.heads->reader.structType->reader.typ.UnknownName",
			"no type has the name; line 16; name 1"},
		{"a type too few", "end 8 2 9 6", "end 9 2 9 6", "Read->reader.heads.WrongCount",
			"the last line counts something else than the file has; counted 9; found 8; what types"},
		{"a function too few", "end 8 2 9 6", "end 8 2 9 7", "Read->reader.heads.WrongCount",
			"the last line counts something else than the file has; counted 7; found 6; what functions"},
		{"an unknown line", "shape func() void", "shapes func() void", "Read->reader.heads.UnknownLine",
			"the line starts with no word of the format; found shapes func() void; line 104"},
		{"an empty line", "init @handler\n", "init @handler\n\n", "Read->reader.heads.UnknownLine",
			"the line starts with no word of the format; found ; line 98"},
		{"a line out of order", "init @handler\n", "init @handler\nfile 3 \"x\"\n", "Read->reader.heads.WrongOrder",
			"a line file may not stand here; behind init; line 98"},
		{"two starts", "start @handler\n", "start @handler\nstart @handler\n", "Read->reader.heads.WrongOrder",
			"a line start may not stand here; behind start; line 100"},
		{"files out of order", "file 2", "file 3", "Read->reader.heads.WrongOrder",
			"the files are not numbered from 1; line 9; number 3"},
		{"a variable behind a statement", "\tvar %n int32\n\t%n = 0:int32 !31:2\n", "\t%u = 0:uint64\n\tvar %n int32\n", "Read->reader.heads->reader.function.WrongOrder",
			"a variable stands behind a statement; line 71; name n"},
		{"an if with two others", "\t} else {\n\t\tpanic", "\t} else {\n\t} else {\n\t\tpanic", "Read->reader.bodies->reader.statements->reader.statement.UnexpectedText",
			"an if has two parts at most; line 90"},
		{"a block with an else", "\t\t\t}\n\t\t}\n", "\t\t\t} else {\n\t\t}\n\t\t}\n", "reader.statement.UnexpectedText",
			"only an if has an else; line 87"},
		{"no space", "= (%p +ptr", "=(%p +ptr", "Read->reader.bodies->reader.statements->reader.statement->reader.want.UnexpectedText",
			`expected " = "; column 3; found  =(%p +ptr neg(%i)); line 80`},
		{"more behind the line", "return (%i &^ 1)", "return (%i &^ 1) 2", "reader.statement->reader.end->reader.done.UnexpectedText",
			"expected the end of the line; column 17; found  2; line 95"},
		{"no name", "break L1", "break ", "reader.statement->reader.name.UnexpectedText",
			"expected a name; column 7; found  !35:4; line 86"},
		{"a text without its end", `shape func() void`, "shape func() void\nsite \"x 1 2", "Read->reader.heads->reader.text.UnexpectedText",
			`expected a text in double quotes; column 6; found "x 1 2; line 105`},
		{"a number that is none", "size 9 align 1", "size nine align 1", "reader.structType->reader.count.UnexpectedText",
			"expected a number; column 21; found nine; line 21"},
		{"a number with zeros in front", "size 9 align 1", "size 09 align 1", "reader.structType->reader.count.UnexpectedText",
			"expected a number; column 19; found 09; line 21"},
		{"a function without its file", "{ !1:30:6", "{ !30:6", "reader.function->reader.pos->reader.want.UnexpectedText",
			`expected ":"; column 141; found ; line 67`},
		{"no operation", "(%i &^ 1)", "(%i &! 1)", "reader.value->reader.start->reader.binary.UnexpectedText",
			"expected the sign of an operation; column 12; found &! 1); line 95"},
		{"no value", "return (%i &^ 1)", "return sum(%i, 1)", "reader.value->reader.start.UnexpectedText",
			"expected a value; column 11; found sum(%i, 1); line 95"},
		{"a value that is missing", "%n = 0:int32 !31:2", "%n = ", "reader.value->reader.start.UnexpectedText",
			"the line ends where a value has to be; line 71"},
		{"a statement that is none", "%n = 0:int32 !31:2", "neg(%n) = 0:int32", "reader.statement.UnexpectedText",
			"a statement starts with no place and no word; found neg(%n) = 0:int32; line 71"},
		{"two types of one name", "type tight", "type main_Pair", "Read->reader.names.DuplicateName",
			"two structs have one name; line 21; name main_Pair"},
		{"two bytes of one name", `data @"\u03b8"`, "data @hello", "Read->reader.heads.DuplicateName",
			"two constant bytes have one name; line 43; name hello"},
		{"two variables of one name", "global @half", "global @count", "reader.heads->reader.global.DuplicateName",
			"two variables have one name; line 49; name count"},
		{"a ... in front of everything", `extern "memcpy"`, `extern "memcpy" variadic 0`, "reader.heads->reader.function.WrongNumber",
			"a function of C has its ... behind one of its parameters; line 54; variadic 0"},
		{"a ... behind a parameter that is not there", `extern "memcpy"`, `extern "memcpy" variadic 4`, "reader.heads->reader.function.WrongNumber",
			"a function of C has its ... behind one of its parameters; line 54; variadic 4"},
		{"two functions of one name", "func @memcpy", "func @runtime_check", "reader.heads->reader.function.DuplicateName",
			"two functions have one name; line 54; name runtime_check"},
		{"two locals of one name", "var %u uint64", "var %i uint64", "reader.function->reader.local.DuplicateName",
			"two variables of a function have one name; line 68; name i"},
		{"an unknown type", "var %u uint64", "var %u uint65", "reader.function->reader.typ.UnknownName",
			"no type has the name; line 68; name uint65"},
		{"an unknown function at the start", "start @handler", "start @main", "Read->reader.heads.UnknownName",
			"no function has the name; line 99; name main"},
		{"an unknown function", "fn(@memcpy)", "fn(@memcopy)", "reader.value->reader.start.UnknownName",
			"nothing has the name; line 60; name memcopy"},
		{"unknown bytes", "data(@hello)", "data(@hallo)", "Read->reader.starts->reader.startValue->reader.startValue->reader.value->reader.start.UnknownName",
			"nothing has the name; line 47; name hallo"},
		{"an unknown variable", "+ @limits.wide", "+ @limit.wide", "reader.value->reader.start.UnknownName",
			"no variable of the program has the name; line 72; name limit"},
		{"an unknown local", "(%i &^ 1)", "(%j &^ 1)", "reader.value->reader.start.UnknownName",
			"the function has no variable with the name; line 95; name j"},
		{"an unknown context", "context %ctx", "context %c", "reader.heads->reader.function.UnknownName",
			"the function has no variable with the name; line 56; name c"},
		{"a place of a panic that is none", "panic IndexOutOfRange(%i, 4)", "panic IndexOutOfRange(%i, 4) at 0", "reader.statement->reader.placeNumber.UnexpectedText",
			"the places of the panics are numbered from 1; line 90"},
		{"a number that is asked for nil", "panic IndexOutOfRange(%i, 4)", "notnil %i", "reader.statement->reader.notNil.WrongValue",
			"what is asked for nil is no address; line 90; type int64"},
		{"an unknown panic", "panic IndexOutOfRange", "panic IndexOutOfReach", "reader.statement.UnknownName",
			"no panic has the name; line 90; name IndexOutOfReach"},
		{"an unknown atomic operation", "atomic cas", "atomic nand", "reader.statement->reader.atomic.UnknownName",
			"no atomic operation has the name; line 81; name nand"},
		{"an unknown reason", "convert.source", "convert.sauce", "reader.start.UnknownName",
			"no conversion of an address has the reason; line 75; name sauce"},
		{"a field at a wrong offset", "wide int64 at 8", "wide int64 at 4", "Read->reader.heads->reader.layouts.WrongLayout",
			"a field is not where the ones before it end; expected 8; field wide; offset 4; type main_Pair"},
		{"a wrong size", "type main_Pair size 16", "type main_Pair size 12", "Read->reader.heads->reader.layouts.WrongLayout",
			"a struct does not have the size and the alignment of its fields; align 8; expected align 8; expected size 16; size 12; type main_Pair"},
		{"a wrong alignment", "type main_Pair size 16 align 8", "type main_Pair size 16 align 4", "Read->reader.heads->reader.layouts.WrongLayout",
			"a struct does not have the size and the alignment of its fields; align 4; expected align 8; expected size 16; size 16; type main_Pair"},
		{"a vector without its alignment", " vector [4]float32", "", "Read->reader.heads->reader.layouts.WrongLayout",
			"a struct does not have the size and the alignment of its fields; align 16; expected align 4; expected size 16; size 16; type Lanes"},
		{"no such field", "@limits.wide)", "@limits.broad)", "reader.value->reader.field.WrongPlace",
			"a struct has no such field; field broad; line 72; type main_Pair"},
		{"a field by a wrong index", "._~1", "._~2", "reader.value->reader.field.WrongPlace",
			`a struct has no such field; field _; line 74; type "int8"`},
		{"a field of a number", "(%i &^ 1)", "(%i.x &^ 1)", "reader.value->reader.field.WrongPlace",
			"a field stands behind something that is no struct; field x; line 95; type int64"},
		{"an element of a number", "(%i &^ 1)", "(%i[0] &^ 1)", "reader.value.WrongPlace",
			"an index stands behind something that is no array; line 95; type int64"},
		{"what a number points to", "(%i &^ 1)", "((*%i) &^ 1)", "reader.start.WrongPlace",
			"what is no pointer points to nothing; line 95; type int64"},
		{"the address of a value", "&(*%p).small", "&12", "reader.start.WrongPlace",
			"only a place has an address; line 75"},
		{"a number too large", "0:int32", "2147483648:int32", "reader.start->reader.number.WrongNumber",
			`strconv.ParseInt: parsing "2147483648": value out of range; line 71; number 2147483648; type int32`},
		{"a number below zero", "70:uint64", "-70:uint64", "reader.start->reader.number.WrongNumber",
			`strconv.ParseUint: parsing "-70": invalid syntax; line 78; number -70; type uint64`},
		{"a number of a struct", "70:uint64", "70:main_Pair", "reader.start->reader.number.WrongNumber",
			"a number is of a type that has none; line 78; type main_Pair"},
		{"bits that are none", "0x7ff8000000000001", "0x7ff800000000000g", "reader.start->reader.bits.WrongNumber",
			`strconv.ParseUint: parsing "7ff800000000000g": invalid syntax; line 77; number 7ff800000000000g`},
		{"nil of a number", "nil:ptr)", "nil:int64)", "reader.start.WrongValue",
			"nil is of no type but an address; line 59; type int64"},
		{"a call of a number", "call %g(", "call %i(", "reader.statement->reader.call.WrongValue",
			"what is called is not the address of a function; line 94; type int64"},
		{"a list that is too long", "-1:int8, 100)", "-1:int8, 100, 3)", "Read->reader.starts->reader.startValue.WrongValue",
			"a list has more values than its type has parts; line 44; type main_Pair"},
		{"a list that is too short", "-1:int8, 100)", "-1:int8)", "Read->reader.starts->reader.startValue.WrongValue",
			"a list has fewer values than its type has parts; line 44; type main_Pair"},
		{"a list for a union", "type main_Pair size 16 align 8 {\n\tsmall int8 at 0\n\twide int64 at 8", "type main_Pair size 8 align 8 union {\n\tsmall int8 at 0\n\twide int64 at 0",
			"Read->reader.starts->reader.startValue.WrongValue", "a union cannot start with a list of members; line 44; type main_Pair"},
		{"a start value of another type", "-1:int8, 100)", "-1:int16, 100)", "Read->reader.starts->reader.startValue->reader.startValue.WrongValue",
			"a start value has another type than its place; line 44; place int8; type int16"},
		{"a start value that is no constant", "= 0.5:float32", "= @half", "Read->reader.starts->reader.startValue.WrongValue",
			"a start value is not a constant; line 49"},
		{"a list of a number", "= 0.5:float32", "= list(int64)", "Read->reader.starts->reader.startValue.WrongValue",
			"a list is of a struct or an array; line 49; type int64"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if !strings.Contains(text, c.old) {
				t.Fatalf("the file does not have %q", c.old)
			}
			p, err := Read([]byte(strings.Replace(text, c.old, c.new, 1)))
			appErr, ok := errors.FromError(err)
			if !ok {
				t.Fatalf("expected *errors.Error, got %T, and the program %v", err, p != nil)
			}
			if !strings.HasSuffix(appErr.Route(), c.route) {
				t.Errorf("unexpected failure path: %s: %v %v", appErr.Route(), err, appErr.Metadata)
			}
			if got := said(err); got != c.says {
				t.Errorf("the error says\n%s\nand not\n%s", got, c.says)
			}
		})
	}
	_, err := ReadFile(filepath.Join(t.TempDir(), "nothing.low"))
	appErr, ok := errors.FromError(err)
	if !ok {
		t.Fatalf("expected *errors.Error, got %T", err)
	}
	if !appErr.HasRoute("ReadFile.FileUnreadable") {
		t.Errorf("unexpected failure path: %s", appErr.Route())
	}
}

// TestEveryLineCutOff leaves out each line of the file in turn, and cuts each
// line after each of its characters: the reader ends with a program or with an
// error, and does not crash.
func TestEveryLineCutOff(t *testing.T) {
	lines := strings.Split(strings.TrimSuffix(everything(t), "\n"), "\n")
	try := func(changed []string) {
		p, err := Read([]byte(strings.Join(changed, "\n") + "\n"))
		if (p == nil) == (err == nil) {
			t.Fatalf("the reader gave %v and %v", p != nil, err)
		}
	}
	for i := range lines {
		try(append(append([]string{}, lines[:i]...), lines[i+1:]...))
		changed := append([]string{}, lines...)
		for n := range len(lines[i]) {
			changed[i] = lines[i][:n]
			try(changed)
			changed[i] = lines[i][n:]
			try(changed)
		}
	}
}
