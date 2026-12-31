package lower_test

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/source"
)

// fileOf returns the program as a file.
func fileOf(t *testing.T, p *lower.Program, set *source.Set) string {
	t.Helper()
	var out bytes.Buffer
	if err := lower.WriteFile(&out, p, set); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

// readFile reads a file that has to be right.
func readFile(t *testing.T, text string) (*lower.Program, *source.Set) {
	t.Helper()
	p, set, err := lower.ReadFile("a.low", strings.NewReader(text))
	if appErr, ok := errors.FromError(err); ok {
		n, _ := appErr.Metadata["line"].(int)
		t.Fatalf("%v: %v\n%s", err, appErr.Metadata, strings.Split(text, "\n")[max(n-1, 0)])
	}
	return p, set
}

func textOf(t *testing.T, p *lower.Program) string {
	t.Helper()
	var out bytes.Buffer
	if err := lower.Dump(&out, p); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

// TestFile writes every program of testdata/lower, reads it back and writes it
// again: the two files are the same, the dumps are the same, and so is the line
// of every statement.
func TestFile(t *testing.T) {
	paths, err := filepath.Glob("../../testdata/lower/*.vare")
	if err != nil || len(paths) == 0 {
		t.Fatalf("no file in testdata/lower (%v)", err)
	}
	for name, opts := range map[string]lower.Options{
		"native": {NoSIMD: true}, "strict": {NoSIMD: true, TypedSlices: true, ShortNames: true},
	} {
		for _, path := range paths {
			t.Run(name+"/"+filepath.Base(path), func(t *testing.T) {
				set := source.NewSet()
				prog, _ := lowerIn(t, set, path, opts)
				first := fileOf(t, prog, set)
				read, readSet := readFile(t, first)
				if second := fileOf(t, read, readSet); second != first {
					t.Errorf("read and written again, the file is another one: %s", fileDifference(first, second))
				}
				if got, want := textOf(t, read), textOf(t, prog); got != want {
					t.Errorf("the program that was read is another one: %s", fileDifference(want, got))
				}
			})
		}
	}
}

func fileDifference(a, b string) string {
	x, y := strings.Split(a, "\n"), strings.Split(b, "\n")
	for i := range min(len(x), len(y)) {
		if x[i] != y[i] {
			return fmt.Sprintf("line %d\n%s\n%s", i+1, x[i], y[i])
		}
	}
	return fmt.Sprintf("%d and %d lines", len(x), len(y))
}

// oddSource has the constants and the names that a file writes in its own way.
const oddSource = `package main

type Pad struct { _ int8; _ int16; x int32; _ int64 }
type Loop struct { next *Loop; list []Loop }

var pads = [2]Pad{{x: -7}, {x: 9}}
var text = "a\"b\n\x00\xffé"
var numbers = [...]int8{-128, 127}

func floats(zero float64) (float64, float32, float64, float64) {
	return 1e-320, 0.1, 1.0 / 3, -zero * 1.5
}
func limits() (int64, uint64, int8, uint8, uint32) {
	return -1 << 63, 1<<64 - 1, -128, 255, 1<<32 - 1
}
func pad(p *Pad, i int) int32 { pads[i] = *p; return pads[i&1].x + p.x }
func loops(n int) (sum int) {
	for i := range n {
		if i%3 == 0 { continue }
		for { if sum > 100 { return sum }; sum += i<<uint(n); break }
	}
	return sum
}
func nothing(l *Loop, f func(int) *Loop) bool { return l == nil && f(1) == nil && text != "" }
func shift(x int32, n uint) uint8 { return uint8(x>>n) ^ uint8(numbers[n&1]) }
`

func oddFile(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "a.vare")
	if err := os.WriteFile(path, []byte(oddSource), 0o600); err != nil {
		t.Fatal(err)
	}
	set := source.NewSet()
	prog, _ := lowerIn(t, set, path, lower.Options{NoSIMD: true})
	return fileOf(t, prog, set)
}

// TestFileOdd: the constants at the limits of their types, bytes that are no
// text, fields without a name and types that are made of themselves.
func TestFileOdd(t *testing.T) {
	text := oddFile(t)
	for _, want := range []string{
		"varemara lowered 2\nfile 1 ", "-9223372036854775808", "18446744073709551615:uint64", "-128:int8", "1e-320:float64",
		`"a\"b\n\x00\xff\u00e9"`, "\t_0 int8 at 0\n\t_1 int16 at 2\n\tx int32 at 4\n\t_2 int64 at 8\n", "type main_Pad size 16 align 8 {",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the file does not have %q", want)
		}
	}
	p, set := readFile(t, text)
	if again := fileOf(t, p, set); again != text {
		t.Errorf("read and written again, the file is another one: %s", fileDifference(text, again))
	}
}

// TestFileTwice: a set that has a file twice, as the one of a test has, and
// another one behind it.
func TestFileTwice(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.vare")
	if err := os.WriteFile(path, []byte(oddSource), 0o600); err != nil {
		t.Fatal(err)
	}
	set := source.NewSet()
	for _, name := range []string{"one.vare", "one.vare"} {
		set.Add(&source.File{Name: name, Content: []byte("package one\n")})
	}
	prog, _ := lowerIn(t, set, path, lower.Options{NoSIMD: true})
	text := fileOf(t, prog, set)
	if want := "\nfile 1 \"one.vare\"\nfile 2 \"" + path + "\"\ntype "; !strings.Contains(text, want) {
		t.Errorf("the file does not have %q", want)
	}
	read, readSet := readFile(t, text)
	if again := fileOf(t, read, readSet); again != text {
		t.Errorf("read and written again, the file is another one: %s", fileDifference(text, again))
	}
}

// TestFileByHand: what no source has yet: names with other characters, a NaN,
// an address that is a number, a field that has the name of another one, and a
// function of C with a "...".
// covers: VR-0056
func TestFileByHand(t *testing.T) {
	const text = "varemara lowered 2\ntarget \"freestanding/amd64\"\nentry \"start\"\nbase 18446744073709547520\nsanitize \"address\"\nwritten \"std/\\u03b8.s\"\nwritten \"main/a.c\"\nfile 1 \"odd \\\"name\\\".vare\"\n" + contextTypes + `type "int8" size 16 align 8 {
	_ int64 at 0
	_ bool at 8
}
data @"a b" "\x00"
global @g [2]"int8" readonly name "g start" name "g2" endname "g\\u03b8" = list([2]"int8", list("int8", 5, _), _)
func @"f.g" "main.f" (%"x y" *"int8", %t int32 temp) func(int64) void { !1:3:4
	var %c float32
	%c = bits(0x7ff8000000000001, float32) !5:6
	(*%"x y")._~1 = (%t <<? 16:uint64)
	(*%"x y")._ = convert.source(int64, bits(0x10, *uint8))
	return nil:func(int64) void !9:1
}
func @printf "main.printf" (%format *uint8, %x int64) int32 extern "printf" variadic 1 !1:2:6
func @"p.now" "main.now" (%x ptr) uint64 extern "GetTickCount64" import "kernel32.dll"
init @"f.g"
shape func(ptr, *Context) void
end 4 1 1 3
`
	p, set := readFile(t, text)
	if again := fileOf(t, p, set); again != text {
		t.Errorf("read and written again, the file is another one: %s", fileDifference(text, again))
	}
	if fn := p.Funcs[2]; fn.Extern != "GetTickCount64" || fn.Module != "kernel32.dll" {
		t.Errorf("the function of a library is %q of %q", fn.Extern, fn.Module)
	}
	if dump := textOf(t, p); !strings.Contains(dump, `extern "GetTickCount64" import "kernel32.dll"`) {
		t.Errorf("the dump does not have the library of the function:\n%s", dump)
	}
	at := set.Position(p.Funcs[0].Body[0].Pos())
	if at.File != `odd "name".vare` || at.Line != 5 || at.Col != 6 {
		t.Errorf("the first statement is at %+v", at)
	}
}

// contextTypes are the structs of the runtime that a pointer to a context names.
const contextTypes = `type Frame size 16 align 8 builtin {
	parent *Frame at 0
	fn ptr at 8
}
type Interface size 16 align 8 builtin {
	tab ptr at 0
	data ptr at 8
}
type Context size 80 align 8 builtin {
	route *Frame at 0
	fateRoot *Frame at 8
	allocator Interface at 16
	temp Interface at 32
	fate ptr at 48
	cancel ptr at 56
	caller ptr at 64
	test ptr at 72
}
`

// TestReadFileErrors: each way in which a file can be wrong has its error, with
// the line. The file is that of a small program, with one text in it replaced.
func TestReadFileErrors(t *testing.T) {
	text := oddFile(t)
	for _, tt := range []struct {
		name, old, new string
		route          string
	}{
		{"another version", "lowered 2\n", "lowered 1\n", "ReadFile.LoweredVersion"},
		{"no last line", "end 9 1 4 7\n", "", "ReadFile->fileReader.program->fileReader.next.LoweredCut"},
		{"another number of types", "end 9 ", "end 8 ", "ReadFile->fileReader.program->fileReader.finish.LoweredCut"},
		{"something behind the last line", "end 9 1 4 7\n", "end 9 1 4 7\ninit @main_pad\n", "fileReader.finish.LoweredCut"},
		{"an open function", "\treturn %t !24:49\n}\n", "\treturn %t !24:49\n", "fileReader.function->fileReader.stmts->fileReader.stmt.BadLoweredLine"},
		{"a word that is none", "\ndata @", "\ndate @", "fileReader.program.BadLoweredLine"},
		{"more behind a line", "@str_2 String readonly", "@str_2 String readonly 1", "fileReader.program.BadLoweredLine"},
		{"more behind a statement", "%index = 0 !18:2", "%index = 0 0 !18:2", "fileReader.function->fileReader.stmts.BadLoweredLine"},
		{"more behind a variable", "var %sum int64", "var %sum int64 int64", "fileReader.function.BadLoweredLine"},
		{"more behind a brace", "loop L3 { !20:3", "loop L3 { 1 !20:3", "fileReader.stmt->fileReader.inner.BadLoweredLine"},
		{"an address that is no number", "\nfile 1 ", "\nbase 0x10\nfile 1 ", "ReadFile->fileReader.program->fileReader.origin.BadLoweredLine"},
		{"an entry without quotes", "\nfile 1 ", "\nentry main\nfile 1 ", "ReadFile->fileReader.program->fileReader.origin.BadLoweredLine"},
		{"an unknown sanitizer", "\nfile 1 ", "\nsanitize \"memory\"\nfile 1 ", "ReadFile->fileReader.program->fileReader.origin.BadLoweredLine"},
		{"a file without a name", `file 1 "`, `file 1 `, "ReadFile->fileReader.positions.BadLoweredLine"},
		{"a file that is not there", "%index = 0 !18:2", "%index = 0 !7:18:2", "fileReader.positions.UnknownLoweredName"},
		{"a file that is too large", "%index = 0 !18:2", "%index = 0 !18:2000000000", "fileReader.positions.BadLoweredLine"},
		{"no name", "data @str_1_data", "data @ str_1_data", ""},
		{"no name of a type", "type main_Pad", "type [2]", "ReadFile->fileReader.names->fileReader.name.BadLoweredLine"},
		{"two types", "type main_Loop", "type main_Pad", "ReadFile->fileReader.names.DuplicateLoweredName"},
		{"two variables", "var %t_1 bool", "var %t bool", "fileReader.function->fileReader.local.DuplicateLoweredName"},
		{"two labels", "block L2 {", "block L1 {", "fileReader.stmt->fileReader.label.DuplicateLoweredName"},
		{"a type that is not there", "%p *main_Pad", "%p *main_Pod", "fileReader.typeOf->fileReader.typeOf.UnknownLoweredName"},
		{"a size", "type main_Pad size 16", "type main_Pad size 24", "fileReader.finish->fileReader.checkLayouts.BadLoweredLayout"},
		{"an alignment", "type main_Pad size 16 align 8", "type main_Pad size 16 align 4", "fileReader.checkLayouts.BadLoweredLayout"},
		{"an offset", "x int32 at 4", "x int32 at 8", "fileReader.checkLayouts.BadLoweredLayout"},
		{"a type that holds itself", "next *main_Loop at 0", "next [1]main_Loop at 0", "fileReader.checkLayouts.BadLoweredLayout"},
		{"a type of the runtime", "\tfn ptr at 8", "\tfn int64 at 8", "fileReader.program->fileReader.structType.BadLoweredLayout"},
		{"void", "x int32 at 4", "x void at 4", "fileReader.structType->fileReader.noType.BadLoweredLine"},
		{"a number", "size 16 align 8 {", "size big align 8 {", "fileReader.structType->fileReader.number.BadLoweredLine"},
		{"a text", `data @str_1_data "`, `data @str_1_data `, "fileReader.bytes->fileReader.quoted.BadLoweredLine"},
		{"a start value", "-7:int32, _", "%x, _", "fileReader.expr->fileReader.place.UnknownLoweredName"},
		{"a start value that is worked out", "-7:int32, _", "neg(7:int32), _", "fileReader.static.BadLoweredLine"},
		{"a union initializer list",
			"type main_Pad size 16 align 8 {\n\t_0 int8 at 0\n\t_1 int16 at 2\n\tx int32 at 4\n\t_2 int64 at 8",
			"type main_Pad size 8 align 8 union {\n\t_0 int8 at 0\n\t_1 int16 at 0\n\tx int32 at 0\n\t_2 int64 at 0",
			"fileReader.staticList->fileReader.list->fileReader.staticList.func1.BadLoweredLine"},
		{"a variable that is not there", "%sum = (%sum", "%sun = (%sum", "fileReader.stmt->fileReader.place.UnknownLoweredName"},
		{"a global that is not there", "@main_pads[%i] =", "@main_pad[%i] =", "fileReader.stmt->fileReader.place.UnknownLoweredName"},
		{"constant bytes that are not there", "data(@str_1_data)", "data(@str_1)", "fileReader.expr->fileReader.operation.UnknownLoweredName"},
		{"a function that is not there", "fn(@runtime_stringEqual)", "fn(@runtime_stringEquals)", "fileReader.operation->fileReader.function1.UnknownLoweredName"},
		{"a label that is not there", "break L3", "break L4", "fileReader.stmt.UnknownLoweredName"},
		{"a panic that is not there", "panic NilFunc", "panic NilFun", "fileReader.stmt.UnknownLoweredName"},
		{"the place of a panic", "panic NilFunc()", "panic NilFunc() at 8388607", ""},
		{"a place that is none", "panic NilFunc()", "panic NilFunc() at 0", "fileReader.stmt->fileReader.placeNumber.BadLoweredLine"},
		{"a place that is too large", "panic NilFunc()", "panic NilFunc() at 8388608", "fileReader.stmt->fileReader.placeNumber.BadLoweredLine"},
		{"an operation that is not there", "(%i % 3)", "(%i mod 3)", "fileReader.binary.UnknownLoweredName"},
		{"a reason that is not there", "convert.function(", "convert.because(", "fileReader.operation->fileReader.convert.UnknownLoweredName"},
		{"a statement that is not there", "\treturn !11:2", "\tgoto !11:2", "fileReader.stmts->fileReader.stmt.BadLoweredLine"},
		{"a value that is not there", "not(%t_5)", "nut(%t_5)", "fileReader.expr->fileReader.operation.BadLoweredLine"},
		{"no value", "%t = %n !18:2", "%t = !18:2", "fileReader.stmt->fileReader.expr.BadLoweredLine"},
		{"a parenthesis", "%index = (%index + 1)", "%index = (%index + 1", "fileReader.binary->fileReader.expect.BadLoweredLine"},
		{"a number that is too large", "-128:int8 !14:2", "-129:int8 !14:2", "fileReader.expr->fileReader.constant.BadLoweredLine"},
		{"a number of a type that has none", "-128:int8 !14:2", "-128:bool !14:2", "fileReader.expr->fileReader.constant.BadLoweredLine"},
		{"a field that is not there", "%f.env", "%f.environment", "fileReader.place->fileReader.field.BadLoweredPlace"},
		{"an element of a number", "@main_pads[%i] =", "%i[%i] =", "fileReader.place->fileReader.element.BadLoweredPlace"},
		{"what a number points to", "(*%result0) = 1e-320", "(*%zero) = 1e-320", "fileReader.stmt->fileReader.place.BadLoweredPlace"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if !strings.Contains(text, tt.old) {
				t.Fatalf("the file does not have %q", tt.old)
			}
			_, _, err := lower.ReadFile("a.low", strings.NewReader(strings.Replace(text, tt.old, tt.new, 1)))
			if tt.route == "" {
				if err != nil {
					t.Error(err)
				}
				return
			}
			appErr, ok := errors.FromError(err)
			if !ok {
				t.Fatalf("expected *errors.Error, got %T", err)
			}
			if !appErr.HasRoute(tt.route) {
				t.Errorf("unexpected failure path: %s (%v)", appErr.Route(), appErr.Metadata)
			}
			if appErr.Metadata["file"] != "a.low" {
				t.Errorf("the error names no file: %v", appErr.Metadata)
			}
		})
	}
}

// TestReadFileVariadic: the "..." of a function of C stands behind one of the
// parameters that the function has, and only a function of C has one.
// covers: VR-0056
func TestReadFileVariadic(t *testing.T) {
	const function = "varemara lowered 2\nfunc @open \"main.open\" (%%path *uint8, %%flags int32) int32%s\nend 0 0 0 1\n"
	for _, tt := range []struct {
		behind string
		want   int    // Func.Variadic
		route  string // or the error
	}{
		{` extern "open"`, 0, ""},
		{` extern "open" variadic 1`, 1, ""},
		{` extern "open" variadic 2`, 2, ""},
		{` extern "open" variadic 0`, 0, "ReadFile->fileReader.program->fileReader.function.BadLoweredLine"},
		{` extern "open" variadic 3`, 0, "ReadFile->fileReader.program->fileReader.function.BadLoweredLine"},
		{` extern "open" variadic`, 0, "fileReader.function->fileReader.number.BadLoweredLine"},
		{` variadic 1`, 0, "ReadFile->fileReader.program.BadLoweredLine"},
	} {
		t.Run(tt.behind, func(t *testing.T) {
			text := fmt.Sprintf(function, tt.behind)
			if tt.route == "" {
				p, set := readFile(t, text)
				if got := p.Funcs[0].Variadic; got != tt.want {
					t.Errorf("Variadic is %d, want %d", got, tt.want)
				}
				if again := fileOf(t, p, set); again != text {
					t.Errorf("read and written again, the file is another one: %s", fileDifference(text, again))
				}
				return
			}
			_, _, err := lower.ReadFile("a.low", strings.NewReader(text))
			appErr, ok := errors.FromError(err)
			if !ok {
				t.Fatalf("expected *errors.Error, got %T", err)
			}
			if !appErr.HasRoute(tt.route) {
				t.Errorf("unexpected failure path: %s (%v)", appErr.Route(), appErr.Metadata)
			}
		})
	}
}

type badReader struct{}

func (badReader) Read([]byte) (int, error) { return 0, os.ErrClosed }

type badWriter struct{}

func (badWriter) Write([]byte) (int, error) { return 0, os.ErrClosed }

// TestFileFails: a reader and a writer that fail, and a program with vectors.
// covers: VR-1966
func TestFileFails(t *testing.T) {
	vectors := &lower.Program{Globals: []*lower.Global{{Symbol: "v", Type: &lower.Vec{Elem: lower.Int32Type, N: 4}}}}
	_, _, read := lower.ReadFile("a.low", badReader{})
	for route, err := range map[string]error{
		"ReadFile.LoweredReadFailed":   read,
		"WriteFile.LoweredWriteFailed": lower.WriteFile(badWriter{}, &lower.Program{}, source.NewSet()),
		"WriteFile.NotLowered":         lower.WriteFile(&bytes.Buffer{}, vectors, source.NewSet()),
	} {
		if appErr, ok := errors.FromError(err); !ok || !appErr.HasRoute(route) {
			t.Errorf("want %s, got %v", route, err)
		}
	}
}

// TestReadFileDamaged: whatever is taken out of a file or put into it, reading
// it ends, with a program or with an error of ReadFile.
func TestReadFileDamaged(t *testing.T) {
	text := oddFile(t)
	random := rand.New(rand.NewPCG(1, 2))
	pieces := []string{"", "(", ")", "*", "%", "@", "&", "\"", "{", "}", "\n", "!1:1:1", " ", ",", "[", "]", ".", "~3", "-", "9999999999999999999", "void", "func(", "main_Loop", "ptr", "zero(", "bits(0x1, "}
	failed := 0
	for range 20000 {
		i := random.IntN(len(text))
		j := min(i+random.IntN(12), len(text))
		damaged := text[:i] + pieces[random.IntN(len(pieces))] + text[j:]
		p, _, err := lower.ReadFile("a.low", strings.NewReader(damaged))
		if err == nil && p == nil {
			t.Fatal("neither a program nor an error")
		}
		if err != nil {
			failed++
			if _, ok := errors.FromError(err); !ok {
				t.Fatalf("expected *errors.Error, got %T", err)
			}
		}
	}
	if failed < 10000 {
		t.Errorf("only %d of 20000 damaged files are errors", failed)
	}
}

const document = "../../docs/qualification/LOWERED.md"

// block returns the block of the document with the kind given.
func block(t *testing.T, text, kind string) string {
	t.Helper()
	_, rest, ok := strings.Cut(text, "\n```"+kind+"\n")
	body, _, closed := strings.Cut(rest, "```\n")
	if !ok || !closed {
		t.Fatalf("LOWERED.md has no block of the kind %q", kind)
	}
	return body
}

// TestLoweredDocument: the example of LOWERED.md is the file of its program,
// and the document has every word that a file may have.
// covers: VR-1920 VR-1973
func TestLoweredDocument(t *testing.T) {
	data, err := os.ReadFile(document)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	path := filepath.Join(t.TempDir(), "main.vare")
	if err := os.WriteFile(path, []byte(block(t, text, "vare")), 0o600); err != nil {
		t.Fatal(err)
	}
	set := source.NewSet()
	prog, _ := lowerIn(t, set, path, lower.Options{NoSIMD: true})
	file := strings.Replace(fileOf(t, prog, set), path, "main.vare", 1)
	head, rest, _ := strings.Cut(file, "type String ")
	_, rest, _ = strings.Cut(rest, "type main_Pair ")
	if got, want := block(t, text, "lowered"), head+"type main_Pair "+rest; got != want {
		t.Errorf("the example of LOWERED.md is not the file of its program: %s\nthe file:\n%s", fileDifference(want, got), want)
	}
	for _, word := range lower.FileWords() {
		if !strings.Contains(text, "`"+word+"`") && !strings.Contains(text, "`"+word+" ") {
			t.Errorf("LOWERED.md does not say what %q is", word)
		}
	}
}
