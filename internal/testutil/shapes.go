package testutil

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"math"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/source"
)

// A Shape is a block of SHAPES-native.md or of SHAPES-c.md (SPEC §22.4): a
// function in the format of LOWERED.md, and what the checked mode writes for it.
type Shape struct {
	Line     int // of the document
	Function string
	Code     string // "" for a function that has nothing beside it
}

// ReadShapes returns the blocks of the document at path, whose code is in blocks
// of the language given, and the block "around" with the types and the names that
// they use.
func ReadShapes(t testing.TB, path, language string) (around string, shapes []Shape) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	kind, text, start := "", "", 0
	for i, line := range strings.Split(string(data), "\n") {
		switch {
		case kind == "" && strings.HasPrefix(line, "```"):
			kind, text, start = line[3:], "", i+1
		case line != "```":
			text += line + "\n"
		case kind == "around":
			around, kind = text, ""
		case kind == "lowered":
			shapes, kind = append(shapes, Shape{Line: start, Function: text}), ""
		case kind == language:
			if len(shapes) == 0 || shapes[len(shapes)-1].Code != "" {
				t.Fatalf("%s:%d: a block of %s without a function", path, start, language)
			}
			shapes[len(shapes)-1].Code, kind = text, ""
		default:
			kind = ""
		}
	}
	if len(shapes) < 50 {
		t.Fatalf("%s has %d shapes", path, len(shapes))
	}
	return around, shapes
}

// Program returns the program with the function of the shape, its last one, and
// with what is around it.
func (s Shape) Program(t testing.TB, around string) *lower.Program {
	t.Helper()
	var types bytes.Buffer
	if err := lower.WriteFile(&types, &lower.Program{Types: lower.BuiltinStructs()}, source.NewSet()); err != nil {
		t.Fatal(err)
	}
	head := types.String()[:strings.LastIndex(types.String(), "end ")]
	text := head + around + s.Function
	var counts []string
	for _, word := range []string{"type ", "data ", "global ", "func "} {
		counts = append(counts, fmt.Sprint(strings.Count("\n"+text, "\n"+word)))
	}
	prog, _, err := lower.ReadFile("shape", strings.NewReader(text+"end "+strings.Join(counts, " ")+"\n"))
	if appErr, ok := errors.FromError(err); ok {
		t.Fatalf("line %d of the document: %v: %v", s.Line, err, appErr.Metadata)
	}
	return prog
}

// CheckShapesAreAll checks that every kind of statement, place and value that
// declarations, the file ir.go of the package lower, declares is in the function
// of a shape, and every operation.
func CheckShapesAreAll(t testing.TB, declarations, around string, shapes []Shape) {
	t.Helper()
	parsed, err := parser.ParseFile(token.NewFileSet(), declarations, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var want []string
	for _, d := range parsed.Decls {
		// The method that makes a type a statement, a place or a value.
		f, ok := d.(*ast.FuncDecl)
		if !ok || f.Recv == nil || !slices.Contains([]string{"stmt", "place", "expr"}, f.Name.Name) {
			continue
		}
		if star, ok := f.Recv.List[0].Type.(*ast.StarExpr); ok {
			want = append(want, "*lower."+star.X.(*ast.Ident).Name)
		}
	}
	if len(want) < 20 {
		t.Fatalf("%s declares only %q", declarations, want)
	}
	for op := lower.Op(1); op.String() != lower.Op(0).String(); op++ {
		if op != lower.AddSat && op != lower.SubSat { // of vectors alone, which the checked mode has not
			want = append(want, operation(op))
		}
	}
	for op := lower.AtomicOp(1); op.String() != lower.AtomicOp(0).String(); op++ {
		want = append(want, "atomic "+op.String())
	}
	got := map[string]bool{}
	for _, s := range shapes {
		prog := s.Program(t, around)
		collect(reflect.ValueOf(prog.Funcs[len(prog.Funcs)-1].Body), got)
	}
	for _, name := range want {
		if !got[name] {
			t.Errorf("no block of the document has the %s", name)
		}
	}
}

// operation names an operation. Two of them are written alike.
func operation(op lower.Op) string { return fmt.Sprintf("operation %d (%v)", op, op) }

// collect notes what the statements and values in v are.
func collect(v reflect.Value, got map[string]bool) {
	switch v.Kind() {
	case reflect.Interface:
		collect(v.Elem(), got)
	case reflect.Slice:
		for i := range v.Len() {
			collect(v.Index(i), got)
		}
	case reflect.Pointer:
		if v.IsNil() {
			return
		}
		switch x := v.Interface().(type) {
		case lower.Stmt, lower.Place, lower.Expr:
			got[v.Type().String()] = true
			switch x := x.(type) {
			case *lower.Unary:
				got[operation(x.Op)] = true
			case *lower.Binary:
				got[operation(x.Op)] = true
			case *lower.Atomic:
				got["atomic "+x.Op.String()] = true
			}
			for i := range v.Elem().NumField() {
				collect(v.Elem().Field(i), got)
			}
		}
	}
}

// A ShapeConstant is a constant in place of a parameter of the function of a
// shape.
type ShapeConstant struct {
	Shape  Shape // with the function that has the constant, and the code of the one that has the parameter
	Param  int   // the number of the parameter, from 0, among those with a size
	Name   string
	Type   string  // of the parameter, as LOWERED.md writes it
	Bits   uint64  // of the constant, as a register holds it: an integer is extended to 64 bits
	Float  float64 // the value of a float
	Uses   int     // how often the function has it
	Number string  // the constant as LOWERED.md writes it
}

var (
	numberParam = regexp.MustCompile(`%(\w+) (u?int\d+|float\d+|bool)[,)]`)
	param       = regexp.MustCompile(`%\w+ `)

	// nothingParam is a parameter of the type of "around" that has no size.
	nothingParam = regexp.MustCompile(`%\w+ Nothing\b`)
)

// Constants returns the function of the shape with a constant in place of each
// parameter that is a number or a truth value and that the function reads: 0, 1,
// -1, 2, a higher power of two, and the limits of its type.
func (s Shape) Constants(t testing.TB) []ShapeConstant {
	t.Helper()
	head, body, _ := strings.Cut(s.Function, "\n")
	params := param.FindAllString(nothingParam.ReplaceAllString(head, ""), -1)
	var list []ShapeConstant
	for _, m := range numberParam.FindAllStringSubmatch(head, -1) {
		c := ShapeConstant{Name: m[1], Type: m[2], Param: slices.Index(params, "%"+m[1]+" ")}
		// A place that something is stored in, and one whose address is taken, stay.
		use := regexp.MustCompile(`(^|[^&\w])%` + m[1] + `\b( =)?`)
		if c.Uses = len(use.FindAllString(body, -1)); c.Uses == 0 || strings.Contains(body, "&%"+m[1]) || strings.Contains(body, "%"+m[1]+" =") {
			continue
		}
		add := func(number string, bits uint64, float float64) {
			c.Number, c.Bits, c.Float = number, bits, float
			c.Shape = Shape{Line: s.Line, Code: s.Code, Function: head + "\n" + use.ReplaceAllString(body, "${1}"+number)}
			list = append(list, c)
		}
		if m[2] == "bool" {
			add("false", 0, 0)
			add("true", 1, 0)
			continue
		}
		size, err := strconv.Atoi(strings.TrimLeft(m[2], "uintfloa"))
		if err != nil {
			t.Fatal(err)
		}
		if strings.HasPrefix(m[2], "float") {
			for _, f := range []float64{0, 1, -1, 2, 1 << 20, math.MaxFloat32, -math.MaxFloat32} {
				bits := math.Float64bits(f)
				if size == 32 {
					bits = uint64(math.Float32bits(float32(f)))
				}
				number := strconv.FormatFloat(f, 'g', -1, 64)
				if !strings.ContainsAny(number, ".e") {
					number += ".0"
				}
				add(number+":"+m[2], bits, f)
			}
			continue
		}
		numbers := []string{"0", "1", "2", fmt.Sprint(uint64(1) << (size - 2))}
		if m[2][0] == 'u' {
			numbers = append(numbers, fmt.Sprint(uint64(math.MaxUint64)>>(64-size)))
		} else {
			numbers = append(numbers, "-1", fmt.Sprint(int64(math.MinInt64)>>(64-size)), fmt.Sprint(int64(math.MaxInt64)>>(64-size)))
		}
		for _, n := range numbers {
			bits, err := strconv.ParseUint(n, 10, 64)
			if n[0] == '-' {
				var v int64
				v, err = strconv.ParseInt(n, 10, 64)
				bits = uint64(v)
			}
			if err != nil {
				t.Fatal(err)
			}
			if m[2] != "int64" {
				n += ":" + m[2]
			}
			add(n, bits, 0)
		}
	}
	return list
}
