package lowered

import (
	"fmt"
	"maps"
	"slices"
	"testing"

	"github.com/rm4n0s/errors"
)

// said is an error with everything that it knows, in one line.
func said(err error) string {
	appErr, ok := errors.FromError(err)
	if !ok {
		return fmt.Sprint(err)
	}
	s := appErr.Error()
	for _, k := range slices.Sorted(maps.Keys(appErr.Metadata)) {
		s += fmt.Sprintf("; %s %v", k, appErr.Metadata[k])
	}
	return s
}

// TestInsideOfAValue cuts a line off inside of a value that an operation on one
// value has: what is said is the first mistake, and nothing asks for the value that
// is not there.
// covers: VR-1984
func TestInsideOfAValue(t *testing.T) {
	for _, c := range []struct{ value, want string }{
		{"%", "expected a name; column 11; found ; line 4"},
		{"@", "expected a name; column 11; found ; line 4"},
		{"@x", "no variable of the program has the name; line 4; name x"},
		{"&", "the line ends where a value has to be; line 4"},
		{"&1", "only a place has an address; line 4"},
		{"(", "the line ends where a value has to be; line 4"},
		{"(*", "the line ends where a value has to be; line 4"},
		{"(*1)", "what is no pointer points to nothing; line 4; type int64"},
		{"fn(", `expected "@"; column 13; found ; line 4`},
		{"fn(@", "expected a name; column 14; found ; line 4"},
		{"fn(@x)", "nothing has the name; line 4; name x"},
		{"data(@x)", "nothing has the name; line 4; name x"},
		{"nil:", "expected a name; column 14; found ; line 4"},
		{"bits(", `expected "(0x"; column 14; found (; line 4`},
		{"zero(", "expected a name; column 15; found ; line 4"},
		{"convert(", "expected a name; column 18; found ; line 4"},
		{"sqrt(", "the line ends where a value has to be; line 4"},
		{"%a[", "the line ends where a value has to be; line 4"},
		{"%a[1]", "an index stands behind something that is no array; line 4; type int64"},
		{"neg", `expected "("; column 13; found ; line 4`},
		{"neg)", `expected "("; column 13; found ); line 4`},
		{"some(1)", "expected a value; column 14; found some(1); line 4"},
		{"%a.", "expected a name; column 13; found ; line 4"},
		{"%a.b~", "expected a number; column 15; found ; line 4"},
		{"%a.b", "a field stands behind something that is no struct; field b; line 4; type int64"},
		{"1:", "expected a name; column 12; found ; line 4"},
		{"", "the line ends where a value has to be; line 4"},
	} {
		text := "varemara lowered 2\nfile 1 \"x\"\nfunc @f \"f\" (%a int64) void {\n\t%a = neg(" + c.value + "\n}\nend 0 0 0 1\n"
		p, err := Read([]byte(text))
		if err == nil || p != nil {
			t.Errorf("%q: a program", c.value)
			continue
		}
		if got := said(err); got != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.value, got, c.want)
		}
	}
}
