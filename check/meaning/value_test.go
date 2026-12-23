package meaning

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/check/lowered"
	"github.com/rm4n0s/varemara/check/x86"
)

// valueHead has something of each kind that a value can name. The function is of
// many variables; a test puts a statement behind it.
const valueHead = `varemara lowered 2
file 1 "main.vare"
type Context size 8 align 8 builtin {
	route ptr at 0
}
type Pair size 16 align 8 {
	small int8 at 0
	wide int64 at 8
}
type Nothing size 0 align 1 {
}
data @text "text"
global @g int64
global @p Pair
global @c int64 readonly extern "C_VALUE"
global @gone int64
func @plain "plain" () void
func @out "out" () void export "vr_out"
func @memcpy "memcpy" () void extern "memcpy"
func @f "f" (%c *Context, %i int64, %u uint64, %w int32, %v uint8, %b bool, %x float64, %y float32, %q *Pair, %r ptr, %a [4]Pair, %e *[4]Nothing, %n *Nothing) void {
	var %s Pair
	`

const valueTail = "\n}\nend 3 1 4 4\n"

// statement reads a statement of the function, and returns it with what it means:
// the local x lies at the address &x, and the name y of the program at @y. The
// program has no name gone.
func statement(t *testing.T, text string) (*lowered.Stmt, *Meaning) {
	t.Helper()
	p, err := lowered.Read([]byte(valueHead + text + valueTail))
	if err != nil {
		appErr, _ := errors.FromError(err)
		t.Fatalf("%s: %v: %v", text, err, appErr.Metadata)
	}
	terms := x86.NewTerms()
	at := map[string]*x86.Term{}
	place := func(name string) *x86.Term {
		if at[name] == nil {
			at[name] = terms.Start(name, 64)
		}
		return at[name]
	}
	m := &Meaning{T: terms,
		Local: func(v *lowered.Local) *x86.Term { return place("&" + v.Name) },
		Name:  func(name string) (*x86.Term, bool) { return place("@" + name), name != "gone" },
	}
	m.Reset(3)
	f := p.Function("f")
	return f.Body[0], m
}

func reads(m *Meaning) string {
	var list []string
	for x, seen := range m.Reads {
		list = append(list, fmt.Sprintf("%s after %d", m.T.Text(x), x.Num))
		if seen {
			list = append(list, "seen")
		}
	}
	slices.Sort(list)
	return strings.Join(list, ", ")
}

// TestValue compares the terms of values with what a person wrote down, and what
// is read from memory for them.
func TestValue(t *testing.T) {
	const (
		any     = 1 // with AnyCount
		unsized = 2 // with Unsized
	)
	for _, c := range []struct {
		value, want, reads string
		mode               int
	}{
		{"%i", "mem64[&i]", "mem64[&i] after 3", 0},
		{"%w", "signed32(mem32[&w])", "mem32[&w] after 3", 0},
		{"%v", "mem8[&v]", "mem8[&v] after 3", 0},
		{"%b", "mem8[&b]", "mem8[&b] after 3", 0},
		{"%y", "mem32[&y]", "mem32[&y] after 3", 0},
		{"@g", "mem64[@g]", "mem64[@g] after 3", 0},
		{"@c", "mem64[@C_VALUE]", "mem64[@C_VALUE] after 3", 0},
		{"%s.small", "signed8(mem8[&s])", "mem8[&s] after 3", 0},
		{"%s.wide", "mem64[(&s + 8)]", "mem64[(&s + 8)] after 3", 0},
		{"(*%q).wide", "mem64[(mem64[&q] + 8)]", "mem64[&q] after 3, mem64[(mem64[&q] + 8)] after 3", 0},
		{"%a[2].wide", "mem64[(&a + 40)]", "mem64[(&a + 40)] after 3", 0},
		{"%a[%i].wide", "mem64[((&a + (mem64[&i] * 16)) + 8)]", "mem64[&i] after 3, mem64[((&a + (mem64[&i] * 16)) + 8)] after 3", 0},

		{"&%i", "&i", "", 0},
		{"&@p.wide", "(@p + 8)", "", 0},
		{"&(*%q).wide", "(mem64[&q] + 8)", "mem64[&q] after 3", 0},
		{"&(*%e)[%i]", "(mem64[&e] + (mem64[&i] * 0))", "mem64[&e] after 3, mem64[&i] after 3", 0},
		{"&(*%e)[%i]", "mem64[&e]", "mem64[&e] after 3", unsized},
		{"&%a[%i]", "(&a + (mem64[&i] * 16))", "mem64[&i] after 3", unsized},
		{"fn(@plain)", "@plain", "", 0},
		{"fn(@out)", "@vr_out", "", 0},
		{"fn(@memcpy)", "@memcpy", "", 0},
		{"data(@text)", "@text", "", 0},

		{"-5", "-5", "", 0},
		{"-5:int8", "-5", "", 0},
		{"200:uint8", "200", "", 0},
		{"true", "1", "", 0},
		{"false", "0", "", 0},
		{"nil:ptr", "0", "", 0},
		{"1.5:float32", "0x3fc00000", "", 0},
		{"1.5:float64", "0x3ff8000000000000", "", 0},
		{"zero(int64)", "0", "", 0},
		{"cpufeatures", "what the processor has", "", 0},
		{"(cpufeatures + cpufeatures)", "low32((what the processor has + what the processor has))", "", 0},

		{"neg(%w)", "signed32(neg(signed32(mem32[&w])))", "mem32[&w] after 3", 0},
		{"neg(%x)", "(mem64[&x] ^ 0x8000000000000000)", "mem64[&x] after 3", 0},
		{"neg(%y)", "(mem32[&y] ^ 0x80000000)", "mem32[&y] after 3", 0},
		{"not(%b)", "(mem8[&b] ^ 1)", "mem8[&b] after 3", 0},
		{"compl(%v)", "low8(not(mem8[&v]))", "mem8[&v] after 3", 0},
		{"sqrt(%x)", "fsqrt64(mem64[&x])", "mem64[&x] after 3", 0},
		{"bitlen(%u)", "(((mem64[&u] == 0) ? -1 : highest(mem64[&u])) + 1)", "mem64[&u] after 3", 0},
		{"trailingzeros(%u)", "((mem64[&u] == 0) ? 64 : lowest(mem64[&u]))", "mem64[&u] after 3", 0},

		{"(%w + 1:int32)", "signed32((signed32(mem32[&w]) + 1))", "mem32[&w] after 3", 0},
		{"(%i &^ 1)", "(mem64[&i] & -2)", "mem64[&i] after 3", 0},
		{"(%u *high 3:uint64)", "mulhigh(mem64[&u], 3)", "mem64[&u] after 3", 0},
		{"(%q +ptr %i)", "(mem64[&q] + (mem64[&i] * 16))", "mem64[&i] after 3, mem64[&q] after 3", 0},
		{"(%q +ptr %i)", "(mem64[&q] + (mem64[&i] * 16))", "mem64[&i] after 3, mem64[&q] after 3", unsized},
		{"(%r +ptr %i)", "(mem64[&r] + (mem64[&i] * 1))", "mem64[&i] after 3, mem64[&r] after 3", unsized},
		{"(%r +ptr 5)", "(mem64[&r] + 5)", "mem64[&r] after 3", 0},
		{"(%n +ptr %i)", "(mem64[&n] + (mem64[&i] * 0))", "mem64[&i] after 3, mem64[&n] after 3", 0},
		{"(%n +ptr %i)", "mem64[&n]", "mem64[&n] after 3", unsized},
		{"(%x + 1.5:float64)", "fadd64(mem64[&x], 0x3ff8000000000000)", "mem64[&x] after 3", 0},
		{"(%y - 1.5:float32)", "fsub32(mem32[&y], 0x3fc00000)", "mem32[&y] after 3", 0},
		{"(%x * %x)", "fmul64(mem64[&x], mem64[&x])", "mem64[&x] after 3", 0},
		{"(%x / %x)", "fdiv64(mem64[&x], mem64[&x])", "mem64[&x] after 3", 0},
		{"(%i < 3)", "(3 below+greater|above+greater mem64[&i])", "mem64[&i] after 3", 0},
		{"(%u < 3:uint64)", "(3 above+less|above+greater mem64[&u])", "mem64[&u] after 3", 0},
		{"(%x < 0:float64)", "(0 > mem64[&x])", "mem64[&x] after 3", 0},

		{"(%u << %u)", "(mem64[&u] << mem64[&u])", "mem64[&u] after 3", 0},
		{"(%u <<? 64:uint64)", "0", "mem64[&u] after 3", 0},
		{"(%u << 64:uint64)", "(mem64[&u] << 64)", "mem64[&u] after 3", 0},
		{"(%u << 64:uint64)", "0", "mem64[&u] after 3", any},
		{"(%u <<? 63:uint64)", "(mem64[&u] << 63)", "mem64[&u] after 3", any},
		{"(%u >> 64:uint64)", "(mem64[&u] >> 64)", "mem64[&u] after 3", 0},
		{"(%u >> 64:uint64)", "0", "mem64[&u] after 3", any},
		{"(%i >> 64:uint64)", "(mem64[&i] >>s 64)", "mem64[&i] after 3", 0},
		{"(%i >> 64:uint64)", "(mem64[&i] >>s 63)", "mem64[&i] after 3", any},
		{"(%i >>? 5:uint64)", "(mem64[&i] >>s 5)", "mem64[&i] after 3", 0},

		{"convert(int8, %i)", "signed8(mem64[&i])", "mem64[&i] after 3", 0},
		{"convert(uint8, %w)", "low8(mem32[&w])", "mem32[&w] after 3", 0},
		{"convert(int8, %x)", "toint64(mem64[&x])", "mem64[&x] after 3", 0},
		{"convert(float64, %y)", "widen64(mem32[&y])", "mem32[&y] after 3", any},
		{"convert(float32, %x)", "narrow32(mem64[&x])", "mem64[&x] after 3", 0},
		{"convert(float64, %x)", "mem64[&x]", "mem64[&x] after 3", 0},
		{"convert(float32, %i)", "tofloat32(mem64[&i])", "mem64[&i] after 3", 0},
	} {
		s, m := statement(t, "return "+c.value)
		m.AnyCount, m.Unsized = c.mode == any, c.mode == unsized
		if got := m.T.Text(m.Value(s.Value)); got != c.want {
			t.Errorf("%s is %s, want %s", c.value, got, c.want)
		}
		if got := reads(m); got != c.reads {
			t.Errorf("%s reads %s, want %s", c.value, got, c.reads)
		}
		if m.Missing != "" {
			t.Errorf("%s: %s is missing", c.value, m.Missing)
		}
	}
	// A float that does not fit has a value in the one mode and none in the other.
	s, m := statement(t, "return convert(int8, %x)")
	exact := m.Value(s.Value)
	m.AnyCount = true
	wide := m.Value(s.Value)
	if saturated := m.Saturate(s.Value.Type, s.Value.X.Type, m.Value(s.Value.X)); wide != saturated || exact == saturated {
		t.Errorf("with AnyCount the conversion is %s", m.T.Text(wide))
	}
}

// TestMissing asks for a name that the program does not have.
func TestMissing(t *testing.T) {
	s, m := statement(t, "return @gone")
	m.Value(s.Value)
	if m.Missing != "gone" {
		t.Errorf("%q is missing", m.Missing)
	}
}

// TestAll is a struct or an array: zeros, or the bytes at an address.
func TestAll(t *testing.T) {
	for _, c := range []struct{ value, want string }{
		{"zero(Pair)", "true nothing 16"},
		{"%s", "false &s 16"},
		{"%a", "false &a 64"},
		{"(*%q)", "false mem64[&q] 16"},
	} {
		s, m := statement(t, "return "+c.value)
		w := m.All(s.Value)
		if got := fmt.Sprintf("%t %s %d", w.Zero, m.T.Text(w.Addr), w.Size); got != c.want {
			t.Errorf("%s is %s, want %s", c.value, got, c.want)
		}
	}
}

// TestDivided lists the divisions that a value needs, and forgets them with
// everything else.
func TestDivided(t *testing.T) {
	for _, c := range []struct {
		value, want string
		op          x86.TermOp
	}{
		{"(%i / 3)", "(mem64[&i] /s 3)", x86.SignedQuotient},
		{"(%i % 3)", "(mem64[&i] %s 3)", x86.SignedQuotient},
		{"(%u / 3:uint64)", "(mem64[&u] / 3)", x86.Quotient},
		{"(%u % 3:uint64)", "(mem64[&u] % 3)", x86.Quotient},
	} {
		s, m := statement(t, "return "+c.value)
		if len(m.Divisions) != 0 {
			t.Error("there are divisions before any value")
		}
		got := m.Value(s.Value)
		x := m.Value(s.Value.X)
		if want := []Division{{c.op, x, m.Num(3)}}; !slices.Equal(m.Divisions, want) {
			t.Errorf("%s has the divisions %v", c.value, m.Divisions)
		}
		// 3 is not -1, so no question is left.
		if text := m.T.Text(got); text != c.want {
			t.Errorf("%s is %s, want %s", c.value, text, c.want)
		}
	}
	s, m := statement(t, "return (cpufeatures == convert(uint32, (%u / %u)))")
	m.Value(s.Value)
	if m.Features == nil || len(m.Reads) != 1 || len(m.Divisions) != 1 {
		t.Fatalf("the value has %+v", m)
	}
	// It is a number of 32 bits: the highest of them may be set, and none above.
	if x := m.Features; m.T.Zero(4, x) != x || m.T.And(x, m.T.Num(1<<31-1)) == x {
		t.Errorf("what the processor has is taken for a number of %d bits", x.Bits)
	}
	m.Reset(7)
	if m.Features != nil || len(slices.Collect(maps.Keys(m.Reads))) != 0 || m.Divisions != nil || m.Changes != 7 {
		t.Errorf("behind Reset there is %+v", m)
	}
}

// TestContext finds the variable that holds the pointer to the context.
func TestContext(t *testing.T) {
	const types = "varemara lowered 2\nfile 1 \"x\"\ntype Context size 8 align 8 builtin {\n\troute ptr at 0\n}\ntype Other size 8 align 8 builtin {\n\troute ptr at 0\n}\n"
	for _, c := range []struct{ types, function, want string }{
		{types, "(%c *Context) void", "c"},
		{types, "(%x int64, %c *Context) void", ""},
		{types, "(%x int64, %c *Context) void context %c", "c"},
		{types, "(%c *Context, %d *Context) void context %d", "d"},
		{types, "(%c Context) void", ""},
		{types, "(%c **Context) void", ""},
		{types, "(%c *Other) void", ""},
		{types, "(%c *int64) void", ""},
		{types, "(%c ptr) void", ""},
		{types, "() void", ""},
		{strings.Replace(types, " builtin", "", 1), "(%c *Context) void", ""},
	} {
		p, err := lowered.Read([]byte(c.types + "func @f \"f\" " + c.function + " {\n}\nend 2 0 0 1\n"))
		if err != nil {
			appErr, _ := errors.FromError(err)
			t.Fatalf("%s: %v: %v", c.function, err, appErr.Metadata)
		}
		got := ""
		if v := Context(p.Function("f")); v != nil {
			got = v.Name
		}
		if got != c.want {
			t.Errorf("the context of %s is %q, want %q", c.function, got, c.want)
		}
	}
}
