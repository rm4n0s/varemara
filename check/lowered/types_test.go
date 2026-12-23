package lowered

import (
	"strings"
	"testing"

	"github.com/rm4n0s/errors"
)

// TestTypes gives the check one statement at a time, with parts that fit and
// with parts that do not.
func TestTypes(t *testing.T) {
	const head = `varemara lowered 2
file 1 "main.vare"
type Pair size 16 align 8 {
	small int8 at 0
	wide int64 at 8
}
global @g int64
func @other "other" (%x int64, %p Pair) int8
func @f "f" (%i int64, %u uint64, %w int32, %b bool, %x float64, %y float32, %p *Pair, %q *int64, %v ptr, %a [4]int8) int64 {
	var %t int8
	var %s Pair
	`
	const tail = `
	return 0
}
end 1 0 1 2
`
	for _, c := range []struct{ line, why string }{
		{"%i = (%i + 1)", ""},
		{"%i = (%w + 1:int32)", "the value is of the type int32, and not int64"},
		{"%s = zero(Pair)", ""},
		{"%s = (*%p)", ""},
		{"@g = %s.wide", ""},
		{"@g = %u", "the value is of the type uint64, and not int64"},
		{"%v = %p", "the value is of the type *Pair, and not ptr"},
		{"%t = call fn(@other)(1, %s)", ""},
		{"%t = call fn(@other)(1)", "the call has 1 values, and the function takes 2"},
		{"%t = call fn(@other)(%u, %s)", "value 1 is of the type uint64, and not int64"},
		{"%i = call fn(@other)(1, %s)", "the result is of the type int8, and not int64"},
		{"(*%p).small = call fn(@other)(1, %s)", "the result goes to something else than a variable of the function"},
		{"%i = atomic load(%q)", ""},
		{"%i = atomic add(%q, 1)", ""},
		{"%b = atomic cas(%q, 1, 2)", ""},
		{"%i = atomic cas(%q, 1, 2)", "the result is of the type int64"},
		{"%i = atomic store(%q, 1)", "the operation has no result"},
		{"atomic swap(%q)", "the operation has 1 values, and takes 2"},
		{"atomic swap(%q, %u)", "a value of the operation is of the type uint64, and not int64"},
		{"atomic swap(%p, %s)", "the operation is on what is no address of a number"},
		{"atomic swap(%v, 1)", "the operation is on what is no address of a number"},
		{"@g = atomic load(%q)", "the result goes to something else than a variable of the function"},
		{"%w = atomic load(%q)", "the result is of the type int64, and not int32"},
		{"if %b {\n\t}", ""},
		{"if %i {\n\t}", "the condition is of the type int64"},
		{"if %b {\n\t} else {\n\t%i = %u\n\t}", "the value is of the type uint64, and not int64"},
		{"loop L {\n\tblock M {\n\tbreak L\n\t}\n\t}", ""},
		{"loop L {\n\t}\n\tbreak L", "no loop and no block around it has the label"},
		{"loop L {\n\tblock L {\n\t}\n\t}", "the label stands around itself"},
		{"%a[%u] = 1:int8", "an index is of the type uint64"},
		{"if %b {\n\t%i = %u\n\t}", "the value is of the type uint64, and not int64"},
		{"loop L {\n\t%i = %u\n\t}", "the value is of the type uint64, and not int64"},
		{"%i = ((%i + %u) + 1)", "the second value is of the type uint64, and not int64"},
		{"%i = (1 + (%i + %u))", "the second value is of the type uint64, and not int64"},
		{"%i = not((%i + %u))", "the second value is of the type uint64, and not int64; what not works on is of the type int64"},
		{"return %u", "the result is of the type uint64, and not int64"},
		{"return", "the function has a result"},
		{"panic Unreachable(%i, %u, %w)", ""},
		{"panic Unreachable(1, 2, 3, 4)", "a panic has three values at most"},
		{"panic Unreachable(%x)", "a value of a panic is of the type float64"},
		{"panic Unreachable(1) at 3", ""},
		{"notnil %p", ""},
		{"notnil %q at 12", ""},
		{"%t = %a[%i]", ""},
		{"%t = %a[%u]", "an index is of the type uint64"},
		{"%x = neg(%x)", ""},
		{"%b = neg(%b)", "what neg works on is of the type bool"},
		{"%i = not(%i)", "what not works on is of the type int64"},
		{"%x = compl(%x)", "what compl works on is of the type float64"},
		{"%y = sqrt(%y)", "what sqrt works on is of the type float32"},
		{"%i = bitlen(%i)", "what bitlen works on is of the type int64"},
		{"%i = (%i + %u)", "the second value is of the type uint64, and not int64"},
		{"%x = (%x + %x)", ""},
		{"%x = (%x % %x)", "what % works on is of the type float64"},
		{"%b = (%b & true)", ""},
		{"%b = (%b + true)", "what + works on is of the type bool"},
		{"%i = (%i *high %i)", "what *high works on is of the type int64"},
		{"%i = (%i << %u)", ""},
		{"%i = (%i << %i)", "the count is of the type int64"},
		{"%x = (%x << %u)", "what is shifted is of the type float64"},
		{"%v = (%v +ptr %i)", ""},
		{"%v = (%v +ptr %u)", "a distance is of the type uint64"},
		{"%i = (%i +ptr %i)", "what is no address is of the type int64"},
		{"%b = (%p == nil:*Pair)", ""},
		{"%b = (%s == %s)", "what == works on is of the type Pair"},
		{"%b = (%b < true)", "what < works on is of the type bool"},
		{"%v = convert(ptr, %p)", ""},
		{"%u = convert.source(uint64, %p)", ""},
		{"%i = convert.source(int64, %u)", "uint64 does not become int64"},
		{"%x = convert(float64, %p)", "*Pair does not become float64"},
		{"%i = convert(int64, %s)", "Pair does not become int64"},
		{"%i = saturate(int64, %y)", ""},
		{"%i = saturate(int64, %u)", "uint64 does not become int64"},
		{"%x = saturate(float64, %x)", "float64 does not become float64"},
	} {
		p, err := Read([]byte(head + c.line + tail))
		if err != nil {
			appErr, _ := errors.FromError(err)
			t.Errorf("%s: %v: %v", c.line, err, appErr.Metadata)
			continue
		}
		var why []string
		for _, m := range p.Function("f").CheckTypes() {
			why = append(why, m.Why)
		}
		if got := strings.Join(why, "; "); got != c.why {
			t.Errorf("%s: %q, want %q", c.line, got, c.why)
		}
	}
}
