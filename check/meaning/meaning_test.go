package meaning

import (
	"math/big"
	"math/rand/v2"
	"testing"

	"github.com/rm4n0s/varemara/check/lowered"
	"github.com/rm4n0s/varemara/check/x86"
)

// numberTypes are the types of integers of a program that has them all.
func numberTypes(t *testing.T) map[string]*lowered.Type {
	t.Helper()
	low := "varemara lowered 1\n"
	names := []string{"int8", "int16", "int32", "int64", "uint8", "uint16", "uint32", "uint64", "float32", "float64", "bool", "ptr"}
	for i, n := range names {
		low += "global @g" + string(rune('a'+i)) + " " + n + "\n"
	}
	low += "end 0 0 12 0\n"
	p, err := lowered.Read([]byte(low))
	if err != nil {
		t.Fatal(err)
	}
	types := map[string]*lowered.Type{}
	for _, g := range p.Globals {
		types[g.Type.String()] = g.Type
	}
	return types
}

func integerTypes() []string {
	return []string{"int8", "int16", "int32", "int64", "uint8", "uint16", "uint32", "uint64"}
}

// wrap is a whole number as a value of the type: what is left of it when it
// wraps around, as the 64 bits that a register holds.
func wrap(t *lowered.Type, n *big.Int) uint64 {
	bits := uint(8 * t.Size())
	mod := new(big.Int).Lsh(big.NewInt(1), bits)
	r := new(big.Int).Mod(n, mod)
	if t.Signed() && r.Bit(int(bits)-1) == 1 {
		r.Sub(r, mod)
	}
	return new(big.Int).And(r, new(big.Int).SetUint64(1<<64-1)).Uint64()
}

// whole64 is the number that a register with a value of the type stands for.
func whole64(t *lowered.Type, v uint64) *big.Int {
	if t.Signed() {
		return big.NewInt(int64(v))
	}
	return new(big.Int).SetUint64(v)
}

// valuesOf are the limits of an integer type and random values.
func valuesOf(t *lowered.Type, rnd *rand.Rand) []uint64 {
	var list []uint64
	for _, n := range []int64{0, 1, 2, 3, 7, 31, 32, 63, 64, 127, 128, 255, 256, 32767, 32768, 1<<31 - 1, 1 << 31, 1<<63 - 1, -1, -2, -127, -128, -1 << 63} {
		list = append(list, wrap(t, big.NewInt(n)))
	}
	for range 40 {
		list = append(list, wrap(t, new(big.Int).SetUint64(rnd.Uint64()>>rnd.IntN(64))))
	}
	return list
}

// try works out an operation of the lowered form on numbers.
func try(e func(m *Meaning, x, y *x86.Term) *x86.Term, x, y uint64) uint64 {
	t := x86.NewTerms()
	m := &Meaning{T: t}
	m.Reset(0)
	a, b := t.Start("x", 64), t.Start("y", 64)
	return x86.Value(e(m, a, b), func(leaf *x86.Term, _ uint64) uint64 {
		if leaf == a {
			return x
		}
		return y
	})
}

// TestIntegers works out every operation on two integers, for every type, and
// compares it with the same operation on whole numbers without a limit, wrapped
// around as SPEC §7.1 says.
func TestIntegers(t *testing.T) {
	types := numberTypes(t)
	rnd := rand.New(rand.NewPCG(30, 5))
	truth := func(b bool) *big.Int {
		if b {
			return big.NewInt(1)
		}
		return big.NewInt(0)
	}
	ops := map[string]func(x, y *big.Int) *big.Int{
		"+":  func(x, y *big.Int) *big.Int { return new(big.Int).Add(x, y) },
		"-":  func(x, y *big.Int) *big.Int { return new(big.Int).Sub(x, y) },
		"*":  func(x, y *big.Int) *big.Int { return new(big.Int).Mul(x, y) },
		"&":  func(x, y *big.Int) *big.Int { return new(big.Int).And(x, y) },
		"|":  func(x, y *big.Int) *big.Int { return new(big.Int).Or(x, y) },
		"^":  func(x, y *big.Int) *big.Int { return new(big.Int).Xor(x, y) },
		"&^": func(x, y *big.Int) *big.Int { return new(big.Int).AndNot(x, y) },
		"==": func(x, y *big.Int) *big.Int { return truth(x.Cmp(y) == 0) },
		"!=": func(x, y *big.Int) *big.Int { return truth(x.Cmp(y) != 0) },
		"<":  func(x, y *big.Int) *big.Int { return truth(x.Cmp(y) < 0) },
		"<=": func(x, y *big.Int) *big.Int { return truth(x.Cmp(y) <= 0) },
		">":  func(x, y *big.Int) *big.Int { return truth(x.Cmp(y) > 0) },
		">=": func(x, y *big.Int) *big.Int { return truth(x.Cmp(y) >= 0) },
	}
	for _, name := range integerTypes() {
		of := types[name]
		for word, op := range ops {
			result := of
			if lowered.Comparison(word) {
				result = types["bool"]
			}
			e := &lowered.Expr{Op: lowered.Binary, Word: word, Type: result, X: &lowered.Expr{Type: of}, Y: &lowered.Expr{Type: of}}
			for _, x := range valuesOf(of, rnd) {
				for _, y := range valuesOf(of, rnd) {
					got := try(func(m *Meaning, a, b *x86.Term) *x86.Term { return m.Binary(e, a, b) }, x, y)
					if want := wrap(result, op(whole64(of, x), whole64(of, y))); got != want {
						t.Fatalf("%s: %#x %s %#x is %#x, want %#x", name, x, word, y, got, want)
					}
				}
			}
		}
		for _, x := range valuesOf(of, rnd) {
			n := whole64(of, x)
			for word, want := range map[string]*big.Int{"neg": new(big.Int).Neg(n), "compl": new(big.Int).Not(n)} {
				got := try(func(m *Meaning, a, _ *x86.Term) *x86.Term { return m.OnOne(of, word, a) }, x, 0)
				if got != wrap(of, want) {
					t.Errorf("%s: %s(%#x) is %#x, want %#x", name, word, x, got, wrap(of, want))
				}
			}
			for _, to := range integerTypes() {
				got := try(func(m *Meaning, a, _ *x86.Term) *x86.Term { return m.Convert(types[to], of, a) }, x, 0)
				if want := wrap(types[to], n); got != want {
					t.Errorf("convert(%s, %#x) of %s is %#x, want %#x", to, x, name, got, want)
				}
			}
		}
	}
	high := &lowered.Expr{Op: lowered.Binary, Word: "*high", Type: types["uint64"], X: &lowered.Expr{Type: types["uint64"]}, Y: &lowered.Expr{Type: types["uint64"]}}
	for _, x := range valuesOf(types["uint64"], rnd) {
		for _, y := range valuesOf(types["uint64"], rnd) {
			want := new(big.Int).Mul(new(big.Int).SetUint64(x), new(big.Int).SetUint64(y))
			if got := try(func(m *Meaning, a, b *x86.Term) *x86.Term { return m.Binary(high, a, b) }, x, y); got != want.Rsh(want, 64).Uint64() {
				t.Fatalf("%#x *high %#x is %#x, want %#x", x, y, got, want)
			}
		}
	}
}
