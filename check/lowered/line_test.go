package lowered

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// TestMoreBehindEveryLine writes a word behind each line of the file with every form.
// The reader refuses the line and says what stands there. Two
// lines that open a part of a function end in another way: the reader looks for the
// end of the function first, does not see that they open something, and takes an
// earlier line for the end.
// covers: VR-1984
func TestMoreBehindEveryLine(t *testing.T) {
	lines := strings.Split(strings.TrimSuffix(everything(t), "\n"), "\n")
	others := map[string]string{
		"varemara lowered 2": `the file does not start with the line "varemara lowered 2"; line varemara lowered 2 x`,
		"block L2 {":         "the line starts with no word of the format; found notnil %p at 65536 !37:2; line 91",
		"} else {":           "the line starts with no word of the format; found notnil %p at 65536 !37:2; line 91",
	}
	for i, line := range lines {
		changed := append([]string{}, lines...)
		changed[i] += " x"
		want := others[strings.TrimLeft(line, "\t")]
		if want == "" {
			want = fmt.Sprintf("expected the end of the line; column %d; found  x; line %d", len(strings.TrimLeft(line, "\t"))+1, i+1)
		}
		p, err := Read([]byte(strings.Join(changed, "\n") + "\n"))
		if err == nil || p != nil {
			t.Errorf("%s x: a program", line)
		} else if got := said(err); got != want {
			t.Errorf("%s x:\n got %s\nwant %s", line, got, want)
		}
	}
}

// TestNotNil reads a line `notnil` and the question that it stands for: they are one
// statement, with the panic and the positions, but for the note that says which was written.
func TestNotNil(t *testing.T) {
	const text = `varemara lowered 2
file 1 "x"
func @f "f" (%p *int64) void {
	notnil %p at 5 !3:4
	if (%p == nil:*int64) { !3:4
		panic NilPointer() at 5 !3:4
	}
}
end 0 0 0 1
`
	p, err := Read([]byte(text))
	if err != nil {
		t.Fatal(said(err))
	}
	short, long := p.Function("f").Body[0], p.Function("f").Body[1]
	if !short.NotNil || long.NotNil {
		t.Errorf("the notes are %t and %t", short.NotNil, long.NotNil)
	}
	short.NotNil = false
	if !reflect.DeepEqual(short, long) {
		t.Errorf("the line is %+v with %+v, and the question %+v with %+v", short, short.Body[0], long, long.Body[0])
	}
}

// TestLines reads small programs, of which most have one mistake, and compares what
// the reader says.
// covers: VR-1984
func TestLines(t *testing.T) {
	const pair = "type P size 2 align 1 {\n\ta int8 at 0\n\tb int8 at 1\n}\n"
	in := func(statement string) string {
		return "file 1 \"x\"\n" + pair + "func @f \"f\" (%p P) void {\n" + statement + "\n}\nend 1 0 0 1\n"
	}
	for _, c := range []struct{ name, lines, want string }{
		{"the last character of ASCII", "written \"a\x7f\"\nend 0 0 0 0\n", ""},
		{"the first character behind ASCII", "written \"a\x80\"\nend 0 0 0 0\n", "the file has a character that is not ASCII; offset 29"},
		{"the largest number", "counter \"x\" 9223372036854775807 2 3 4\nend 0 0 0 0\n", ""},
		{"a number that is too large", "counter \"x\" 9223372036854775808 2 3 4\nend 0 0 0 0\n",
			"expected a number; column 32; found 9223372036854775808; line 2"},
		{"a struct without a name", "type { size 1 align 1 {\n}\nend 1 0 0 0\n", `expected a name; column 6; found { size 1 align 1 {; line 2`},
		{"a struct without a space", "type\"x\" size 1 align 1 {\n}\nend 1 0 0 0\n", `expected " "; column 5; found "x" size 1 align 1 {; line 2`},
		{"all 64 bits", "global @g uint64 = bits(0xffffffffffffffff, uint64)\nend 0 0 1 0\n", ""},
		{"65 bits", "global @g uint64 = bits(0x1ffffffffffffffff, uint64)\nend 0 0 1 0\n",
			`strconv.ParseUint: parsing "1ffffffffffffffff": value out of range; line 2; number 1ffffffffffffffff`},
		{"two signs", in("\t%p.b = (%p.a + - 1:int8)"), `strconv.ParseInt: parsing "-": invalid syntax; line 8; number -; type int64`},
		{"two reports", in("\treturn")[:len(in("\treturn"))-len("end 1 0 0 1\n")] + "asanreport @f\nasanreport @f\nend 1 0 0 1\n", "a line asanreport may not stand here; behind asanreport; line 11"},
		{"a field with its number", in("\t%p.b~1 = 1:int8"), ""},
		{"a field with the number of another", in("\t%p.b~0 = 1:int8"), "a struct has no such field; field b; line 8; type P"},
		{"a field with a number that is too large", in("\t%p.b~2 = 1:int8"), "a struct has no such field; field b; line 8; type P"},
		{"a line that starts with a position", in(" !1:2:3 {"), "expected a value; column 1; found  !1:2:3 {; line 8"},
		{"a parameter without its sign", "file 1 \"x\"\nfunc @f \"f\" (p int64) void\nend 0 0 0 1\n", `expected "%"; column 14; found p int64) void; line 3`},
		{"a parameter of a type that is not there", "file 1 \"x\"\nfunc @f \"f\" (%p Q) void\nend 0 0 0 1\n", "no type has the name; line 3; name Q"},
		{"a pointer to a type that is not there", "global @g *Q\nend 0 0 1 0\n", "no type has the name; line 2; name Q"},
		{"an array of a type that is not there", "global @g [2]Q\nend 0 0 1 0\n", "no type has the name; line 2; name Q"},
		{"a function that takes a type that is not there", "global @g func(Q, int64) void\nend 0 0 1 0\n", "no type has the name; line 2; name Q"},
		{"a function that gives a type that is not there", "global @g func(int64) Q\nend 0 0 1 0\n", "no type has the name; line 2; name Q"},
	} {
		p, err := Read([]byte("varemara lowered 2\n" + c.lines))
		got := ""
		if err != nil {
			got = said(err)
		}
		if got != c.want || (p == nil) != (err != nil) {
			t.Errorf("%s:\n got %s\nwant %s", c.name, got, c.want)
		}
	}
}

// TestSites compares the numbers of the sites: a statement without one has -1.
// covers: VR-1984
func TestSites(t *testing.T) {
	p := parse(t, "file 1 \"x\"\nfunc @f \"f\" () void {\n\tcall fn(@f)()\n\tcall fn(@f)() site 0\n\tcall fn(@f)() site 2\n\treturn\n}\n")
	want := []int{-1, 0, 2, -1}
	body := p.Function("f").Body
	if len(body) != len(want) {
		t.Fatalf("%d statements", len(body))
	}
	for i, s := range body {
		if s.Site != want[i] {
			t.Errorf("statement %d has the site %d, want %d", i, s.Site, want[i])
		}
	}
}
