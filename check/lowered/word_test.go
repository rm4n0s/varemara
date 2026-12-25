package lowered

import (
	"strings"
	"testing"

	"github.com/rm4n0s/errors"
)

// shortWords is a program for a processor whose word has 32 bits: two addresses
// stand 4 bytes apart, and what counts places is an int32.
const shortWords = `varemara lowered 2
word 32
target "wasip1/wasm32"
file 1 "main.vare"
type Pair size 16 align 8 {
	at ptr at 0
	next *Pair at 4
	wide int64 at 8
}
func @f "f" (%i int32, %u uint32, %n uint64, %w int64, %v ptr, %a [4]*Pair) void {
	return
}
end 1 0 0 1
`

// TestWord reads a program for a word of 32 bits and writes it again.
// covers: VR-3395
func TestWord(t *testing.T) {
	p, err := Read([]byte(shortWords))
	if err != nil {
		appErr, _ := errors.FromError(err)
		t.Fatalf("%v: %v", err, appErr.Metadata)
	}
	if got := string(Write(p)); got != shortWords {
		t.Errorf("written again, the file is\n%s", got)
	}
	f := p.Function("f")
	if at, list := f.Params[4].Type, f.Params[5].Type; p.Word != 4 || at.Size() != 4 || at.Align() != 4 || list.Size() != 16 {
		t.Errorf("a word has %d bytes, an address %d at %d, and four of them %d", p.Word, at.Size(), at.Align(), list.Size())
	}
	if long, short := Address(8), Address(4); long.Size() != 8 || short.Size() != 4 || short.Align() != 4 {
		t.Errorf("an address has %d bytes, and a short one %d", long.Size(), short.Size())
	}
}

// TestWordDamage reads files that say something wrong of the word, or have the
// layouts of the other one.
func TestWordDamage(t *testing.T) {
	for _, c := range []struct{ name, old, now, route string }{
		{"another word", "word 32", "word 16", "Read->reader.heads->reader.want.UnexpectedText"},
		{"the word behind the target", "word 32\ntarget \"wasip1/wasm32\"\n", "target \"wasip1/wasm32\"\nword 32\n", "Read->reader.heads.WrongOrder"},
		{"the word twice", "word 32\n", "word 32\nword 32\n", "Read->reader.heads.WrongOrder"},
		{"the layout of a word of 64 bits", "word 32\n", "", "Read->reader.heads->reader.layouts.WrongLayout"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, err := Read([]byte(strings.Replace(shortWords, c.old, c.now, 1)))
			appErr, ok := errors.FromError(err)
			if !ok {
				t.Fatalf("expected *errors.Error, got %T", err)
			}
			if !appErr.HasRoute(c.route) {
				t.Errorf("unexpected failure path: %s", appErr.Route())
			}
		})
	}
}

// TestWordTypes gives the check of types one statement at a time.
func TestWordTypes(t *testing.T) {
	for _, c := range []struct{ line, why string }{
		{"%v = (%v +ptr %i)", ""},
		{"%v = (%v +ptr %w)", "a distance is of the type int64"},
		{"%v = convert(ptr, %a[%i])", ""},
		{"%v = convert(ptr, %a[%w])", "an index is of the type int64"},
		{"%i = (%i << %u)", ""},
		{"%i = (%i << %n)", ""},
		{"%i = (%i << %i)", "the count is of the type int32"},
	} {
		p, err := Read([]byte(strings.Replace(shortWords, "\treturn\n", "\t"+c.line+"\n\treturn\n", 1)))
		if err != nil {
			appErr, _ := errors.FromError(err)
			t.Fatalf("%s: %v: %v", c.line, err, appErr.Metadata)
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
