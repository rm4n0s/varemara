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
	if s := p.Struct("int8"); s == nil || s.Type == p.types["int8"] {
		t.Errorf("a struct with the name of a type of the format is %v", s)
	}
	if !Same(p.Struct("Lanes").Type, p.Struct("Lanes").Type) || Same(p.Struct("Slice[main_Pair]").Type, p.Struct("Dynamic[main_Pair]").Type) {
		t.Error("the types are not told apart")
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
	}{
		{"another version", "varemara lowered 2", "varemara lowered 1", "Read.UnknownVersion"},
		{"a file of something else", "varemara lowered 2\n", "", "Read.UnknownVersion"},
		{"two entries", "entry \"handler\"\n", "entry \"handler\"\nentry \"handler\"\n", "Read->reader.heads.WrongOrder"},
		{"an entry behind the files", "\ntype ", "\nentry \"handler\"\ntype ", "Read->reader.heads.WrongOrder"},
		{"an address that is too large", "base 1844674407", "base 9844674407", "Read->reader.heads->reader.address.UnexpectedText"},
		{"an address with zeros in front", "base ", "base 0", "Read->reader.heads->reader.address.UnexpectedText"},
		{"two sanitizers", "sanitize \"thread\"\n", "sanitize \"thread\"\nsanitize \"address\"\n", "Read->reader.heads.WrongOrder"},
		{"an unknown sanitizer", "sanitize \"thread\"", "sanitize \"memory\"", "Read->reader.heads.UnknownName"},
		{"a character outside ASCII", "hell", "hellö", "Read.NotASCII"},
		{"no end of the last line", "end 8 2 9 5\n", "end 8 2 9 5", "Read.CutOff"},
		{"no last line", "end 8 2 9 5\n", "", "Read.CutOff"},
		{"a function without an end", "\treturn (%i &^ 1)\n}\n", "\treturn (%i &^ 1)\n", "Read->reader.heads->reader.function.CutOff"},
		{"a struct without an end", text[strings.Index(text, "\troute ptr at 0"):], "\troute ptr at 0\nend 1 0 0 0\n",
			"Read->reader.heads->reader.structType->reader.typ.UnknownName"},
		{"a type too few", "end 8 2 9 5", "end 9 2 9 5", "Read->reader.heads.WrongCount"},
		{"a function too few", "end 8 2 9 5", "end 8 2 9 6", "Read->reader.heads.WrongCount"},
		{"an unknown line", "shape func() void", "shapes func() void", "Read->reader.heads.UnknownLine"},
		{"an empty line", "init @handler\n", "init @handler\n\n", "Read->reader.heads.UnknownLine"},
		{"a line out of order", "init @handler\n", "init @handler\nfile 3 \"x\"\n", "Read->reader.heads.WrongOrder"},
		{"two starts", "start @handler\n", "start @handler\nstart @handler\n", "Read->reader.heads.WrongOrder"},
		{"files out of order", "file 2", "file 3", "Read->reader.heads.WrongOrder"},
		{"a variable behind a statement", "\tvar %n int32\n\t%n = 0:int32 !31:2\n", "\t%u = 0:uint64\n\tvar %n int32\n", "Read->reader.heads->reader.function.WrongOrder"},
		{"an if with two others", "\t} else {\n\t\tpanic", "\t} else {\n\t} else {\n\t\tpanic", "Read->reader.bodies->reader.statements->reader.statement.UnexpectedText"},
		{"a block with an else", "\t\t\t}\n\t\t}\n", "\t\t\t} else {\n\t\t}\n\t\t}\n", "reader.statement.UnexpectedText"},
		{"no space", "= (%p +ptr", "=(%p +ptr", "Read->reader.bodies->reader.statements->reader.statement->reader.want.UnexpectedText"},
		{"more behind the line", "return (%i &^ 1)", "return (%i &^ 1) 2", "reader.statement->reader.end->reader.done.UnexpectedText"},
		{"no name", "break L1", "break ", "reader.statement->reader.name.UnexpectedText"},
		{"a text without its end", `shape func() void`, "shape func() void\nsite \"x 1 2", "Read->reader.heads->reader.text.UnexpectedText"},
		{"a number that is none", "size 9 align 1", "size nine align 1", "reader.structType->reader.count.UnexpectedText"},
		{"a number with zeros in front", "size 9 align 1", "size 09 align 1", "reader.structType->reader.count.UnexpectedText"},
		{"a function without its file", "{ !1:30:6", "{ !30:6", "reader.function->reader.pos->reader.want.UnexpectedText"},
		{"no operation", "(%i &^ 1)", "(%i &! 1)", "reader.value->reader.start->reader.binary.UnexpectedText"},
		{"no value", "return (%i &^ 1)", "return sum(%i, 1)", "reader.value->reader.start.UnexpectedText"},
		{"a value that is missing", "%n = 0:int32 !31:2", "%n = ", "reader.value->reader.start.UnexpectedText"},
		{"a statement that is none", "%n = 0:int32 !31:2", "neg(%n) = 0:int32", "reader.statement.UnexpectedText"},
		{"two types of one name", "type tight", "type main_Pair", "Read->reader.names.DuplicateName"},
		{"two bytes of one name", `data @"\u03b8"`, "data @hello", "Read->reader.heads.DuplicateName"},
		{"two variables of one name", "global @half", "global @count", "reader.heads->reader.global.DuplicateName"},
		{"two functions of one name", "func @memcpy", "func @runtime_check", "reader.heads->reader.function.DuplicateName"},
		{"two locals of one name", "var %u uint64", "var %i uint64", "reader.function->reader.local.DuplicateName"},
		{"an unknown type", "var %u uint64", "var %u uint65", "reader.function->reader.typ.UnknownName"},
		{"an unknown function at the start", "start @handler", "start @main", "Read->reader.heads.UnknownName"},
		{"an unknown function", "fn(@memcpy)", "fn(@memcopy)", "reader.value->reader.start.UnknownName"},
		{"unknown bytes", "data(@hello)", "data(@hallo)", "Read->reader.starts->reader.startValue->reader.startValue->reader.value->reader.start.UnknownName"},
		{"an unknown variable", "+ @limits.wide", "+ @limit.wide", "reader.value->reader.start.UnknownName"},
		{"an unknown local", "(%i &^ 1)", "(%j &^ 1)", "reader.value->reader.start.UnknownName"},
		{"an unknown context", "context %ctx", "context %c", "reader.heads->reader.function.UnknownName"},
		{"an unknown panic", "panic IndexOutOfRange", "panic IndexOutOfReach", "reader.statement.UnknownName"},
		{"an unknown atomic operation", "atomic cas", "atomic nand", "reader.statement->reader.atomic.UnknownName"},
		{"an unknown reason", "convert.source", "convert.sauce", "reader.start.UnknownName"},
		{"a field at a wrong offset", "wide int64 at 8", "wide int64 at 4", "Read->reader.heads->reader.layouts.WrongLayout"},
		{"a wrong size", "type main_Pair size 16", "type main_Pair size 12", "Read->reader.heads->reader.layouts.WrongLayout"},
		{"a wrong alignment", "type main_Pair size 16 align 8", "type main_Pair size 16 align 4", "Read->reader.heads->reader.layouts.WrongLayout"},
		{"a vector without its alignment", " vector [4]float32", "", "Read->reader.heads->reader.layouts.WrongLayout"},
		{"no such field", "@limits.wide)", "@limits.broad)", "reader.value->reader.field.WrongPlace"},
		{"a field by a wrong index", "._~1", "._~2", "reader.value->reader.field.WrongPlace"},
		{"a field of a number", "(%i &^ 1)", "(%i.x &^ 1)", "reader.value->reader.field.WrongPlace"},
		{"an element of a number", "(%i &^ 1)", "(%i[0] &^ 1)", "reader.value.WrongPlace"},
		{"what a number points to", "(%i &^ 1)", "((*%i) &^ 1)", "reader.start.WrongPlace"},
		{"the address of a value", "&(*%p).small", "&12", "reader.start.WrongPlace"},
		{"a number too large", "0:int32", "2147483648:int32", "reader.start->reader.number.WrongNumber"},
		{"a number below zero", "70:uint64", "-70:uint64", "reader.start->reader.number.WrongNumber"},
		{"a number of a struct", "70:uint64", "70:main_Pair", "reader.start->reader.number.WrongNumber"},
		{"bits that are none", "0x7ff8000000000001", "0x7ff800000000000g", "reader.start->reader.bits.WrongNumber"},
		{"nil of a number", "nil:ptr)", "nil:int64)", "reader.start.WrongValue"},
		{"a call of a number", "call %g(", "call %i(", "reader.statement->reader.call.WrongValue"},
		{"a list that is too long", "-1:int8, 100)", "-1:int8, 100, 3)", "Read->reader.starts->reader.startValue.WrongValue"},
		{"a list that is too short", "-1:int8, 100)", "-1:int8)", "Read->reader.starts->reader.startValue.WrongValue"},
		{"a start value of another type", "-1:int8, 100)", "-1:int16, 100)", "Read->reader.starts->reader.startValue->reader.startValue.WrongValue"},
		{"a start value that is no constant", "= 0.5:float32", "= @half", "Read->reader.starts->reader.startValue.WrongValue"},
		{"a list of a number", "= 0.5:float32", "= list(int64)", "Read->reader.starts->reader.startValue.WrongValue"},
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
