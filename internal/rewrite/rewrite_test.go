package rewrite

import (
	"context"
	"flag"
	"math"
	"math/bits"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

var update = flag.Bool("update", false, "write the files of the directory smt")

// few is the number of cases up to which a variant is proved with every value of
// its holes.
const few = 1 << 21

// cases returns how many values the holes of a rule have together, without d,
// which c and s decide, up to few+1.
func cases(r *Rule, v Variant) uint64 {
	total := 0
	for _, h := range r.holes() {
		if h.name != "d" {
			total += int((&env{v: v}).typeOf(h.class).Bits)
		}
	}
	return min(uint64(1)<<min(total, 40), few+1)
}

// byEveryValue reports whether each variant of the rule has few cases.
func byEveryValue(r *Rule) bool {
	return !slices.ContainsFunc(r.Variants(), func(v Variant) bool { return cases(r, v) > few })
}

func smtFile(r *Rule) string { return filepath.Join("smt", r.Name+".smt2") }

// checkCase checks the rule for one value of each hole, and reports whether the
// rule applied to it.
func checkCase(t *testing.T, r *Rule, e env) bool {
	t.Helper()
	d, ok := Table{}.Apply(r, e.v, e.c, e.s)
	if !ok {
		return false
	}
	e.d = d
	if r.Given != nil {
		if given, ok := e.eval(r.Given); !ok || given.bits == 0 {
			return false
		}
	}
	from, ok := e.eval(r.From)
	if !ok {
		t.Fatalf("%s, %v: the left side has no value for %+v", r.Name, e.v, e)
	}
	if to, ok := e.eval(r.To); !ok || to != from {
		t.Fatalf("%s, %v: %v is %+v, and %v is %+v (%v), for %+v", r.Name, e.v, r.From, from, r.To, to, ok, e)
	}
	return true
}

// TestEveryValue checks each variant of a rule that has few cases with every one
// of them, and the others with the values at the limits of the types: what Apply
// allows, the two sides agree on.
// covers: VR-2000
func TestEveryValue(t *testing.T) {
	for _, r := range All() {
		t.Run(r.Name, func(t *testing.T) {
			t.Parallel()
			if len(r.Variants()) == 0 {
				t.Fatal("the rule holds for nothing")
			}
			for _, v := range r.Variants() {
				var holes []*Node
				for _, h := range r.holes() {
					if h.name != "d" {
						holes = append(holes, h)
					}
				}
				all := cases(r, v) <= few
				applied := false
				var try func(e env, rest []*Node)
				try = func(e env, rest []*Node) {
					if len(rest) == 0 {
						applied = checkCase(t, r, e) || applied
						return
					}
					typ := e.typeOf(rest[0].class)
					if all {
						for n := range uint64(1) << typ.Bits {
							*e.slot(rest[0].name) = n
							try(e, rest[1:])
						}
						return
					}
					for _, n := range edges(typ) {
						*e.slot(rest[0].name) = n
						try(e, rest[1:])
					}
				}
				try(env{v: v}, holes)
				if !applied {
					t.Errorf("%v: the rule applies to no value", v)
				}
			}
		})
	}
}

// edges returns the values of a type where something may change: 0, the powers of
// two, the limits, and what lies beside them.
func edges(t Type) []uint64 {
	if t.Kind == Float {
		var list []uint64
		for _, f := range []float64{0, math.Copysign(0, -1), 1, 0.1, -2.5, 1 << 60, 1e300, 1e-300, math.Inf(1), math.NaN()} {
			if t.Bits == 32 {
				list = append(list, uint64(math.Float32bits(float32(f))))
			} else {
				list = append(list, math.Float64bits(f), math.Float64bits(float64(float32(f))))
			}
		}
		return list
	}
	var list []uint64
	for i := range t.Bits {
		for _, n := range []uint64{1<<i - 1, 1 << i, -(1 << i)} {
			list = append(list, n&t.mask())
		}
	}
	slices.Sort(list)
	return slices.Compact(list)
}

// TestFiles checks that the files of the directory smt are the ones that the
// rules write, and that there is one for each rule with many cases.
// covers: VR-3158
func TestFiles(t *testing.T) {
	want := map[string]bool{}
	for _, r := range All() {
		if byEveryValue(r) {
			continue
		}
		path := smtFile(r)
		want[path] = true
		if *update {
			if err := os.WriteFile(path, []byte(r.SMT()), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		if data, err := os.ReadFile(path); err != nil || string(data) != r.SMT() {
			t.Errorf("%s is not what the rule writes (go test ./internal/rewrite -update): %v", path, err)
		}
	}
	files, err := filepath.Glob("smt/*")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range files {
		if !want[path] {
			t.Errorf("%s belongs to no rule", path)
		}
	}
}

// solve runs z3 on a file and returns its answers.
func solve(t *testing.T, z3, path string) []string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	out, err := exec.CommandContext(ctx, z3, "-T:240", path).CombinedOutput()
	if err != nil {
		t.Errorf("%s: %v", path, err)
	}
	return strings.Fields(string(out))
}

// TestSolver lets z3 answer the questions of every file. Without z3 it names the
// rules that are not proved on this machine.
// covers: VR-2000
func TestSolver(t *testing.T) {
	z3, err := exec.LookPath("z3")
	if err != nil {
		var names []string
		for _, r := range All() {
			if !byEveryValue(r) {
				names = append(names, r.Name)
			}
		}
		t.Skipf("z3 is not installed: these rules are not proved on this machine: %s", strings.Join(names, ", "))
	}
	for _, r := range All() {
		if byEveryValue(r) {
			continue
		}
		t.Run(r.Name, func(t *testing.T) {
			t.Parallel()
			answers := solve(t, z3, smtFile(r))
			if want := strings.Count(r.SMT(), "(check-sat)"); len(answers) != want {
				t.Fatalf("%d answers to %d questions: %q", len(answers), want, answers)
			}
			for i, a := range answers {
				if a != "unsat" {
					t.Errorf("question %d: %s", i+1, a)
				}
			}
		})
	}
}

// TestSolverSays checks that a rule that is wrong is not proved: each of these is
// one of the table with a condition taken out or a side changed.
func TestSolverSays(t *testing.T) {
	z3, err := exec.LookPath("z3")
	if err != nil {
		t.Skip("z3 is not installed")
	}
	tests := []struct {
		name string
		rule Rule
	}{
		{"a division by -1", Rule{Name: "r", From: DividePlain.From, To: DividePlain.To, When: bin(Ne, c, zero), Holds: isSigned}},
		{"a shift by the width", Rule{Name: "r", From: ShiftLeftPlain.From, To: ShiftLeftPlain.To, When: bin(Le, count, bitsOfT), Holds: isInts}},
		{"a signed quotient", Rule{Name: "r", From: DividePower.From, To: DividePower.To, When: DividePower.When, pairs: eachPower, Holds: isSigned}},
		{"an opposite of floats", Rule{Name: "r", From: NotCompare.From, To: NotCompare.To, Holds: func(v Variant) bool { return v == Variant{T: Type{Float, 64}, Cmp: Lt} }}},
		{"values left out", Rule{Name: "r", From: MultiplyPower.From, To: MultiplyPower.To, When: MultiplyPower.When, pairs: func(Variant) [][2]uint64 { return [][2]uint64{{1, 0}, {2, 1}} }, Holds: isInts}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "r.smt2")
			if err := os.WriteFile(path, []byte(tt.rule.SMT()), 0o644); err != nil {
				t.Fatal(err)
			}
			if answers := solve(t, z3, path); !slices.Contains(answers, "sat") {
				t.Errorf("z3 finds no value for which the sides differ: %q", answers)
			}
		})
	}
}

// TestEveryRuleHasItsProof checks that each rule is proved in one of the two
// ways, and that REWRITES.md has it under its name, with its two sides.
// covers: VR-1922 VR-2000 VR-2001
func TestEveryRuleHasItsProof(t *testing.T) {
	data, err := os.ReadFile("../../docs/qualification/REWRITES.md")
	if err != nil {
		t.Fatal(err)
	}
	headings := map[string]string{}
	for _, part := range strings.Split(string(data), "\n### ")[1:] {
		name, text, _ := strings.Cut(part, "\n")
		text, _, _ = strings.Cut(text, "\n## ")
		headings[name] = text
	}
	for _, r := range All() {
		text, ok := headings[r.Name]
		if !ok {
			t.Errorf("REWRITES.md has no heading %s", r.Name)
			continue
		}
		delete(headings, r.Name)
		lines := []string{"    " + r.From.String(), "    " + r.To.String()}
		if r.When != nil {
			lines = append(lines, "    when "+r.When.String())
		}
		if r.Given != nil {
			lines = append(lines, "    given "+r.Given.String())
		}
		if want := strings.Join(lines, "\n") + "\n"; !strings.Contains(text, want) {
			t.Errorf("REWRITES.md does not have this under %s:\n%s", r.Name, want)
		}
		proof := "Proof: every value."
		if !byEveryValue(r) {
			proof = "Proof: `smt/" + r.Name + ".smt2`."
			if _, err := os.Stat(smtFile(r)); err != nil {
				t.Errorf("%s has neither few cases nor a file: %v", r.Name, err)
			}
		}
		if !strings.Contains(text, proof) {
			t.Errorf("REWRITES.md does not have this under %s: %s", r.Name, proof)
		}
	}
	for name := range headings {
		t.Errorf("REWRITES.md has a rule %s, which the table has not", name)
	}
}

// TestApply checks what the table answers.
func TestApply(t *testing.T) {
	int8Type, uint32Type := Type{Signed, 8}, Type{Unsigned, 32}
	tests := []struct {
		name string
		rule *Rule
		v    Variant
		c, s uint64
		d    uint64
		ok   bool
	}{
		{"times 8", MultiplyPower, Variant{T: uint32Type}, 8, 0, 3, true},
		{"times 1", MultiplyPower, Variant{T: uint32Type}, 1, 0, 0, true},
		{"times 6", MultiplyPower, Variant{T: uint32Type}, 6, 0, 0, false},
		{"times 0", MultiplyPower, Variant{T: uint32Type}, 0, 0, 0, false},
		{"times the least int8", MultiplyPower, Variant{T: int8Type}, 1<<64 - 1<<7, 0, 7, true},
		{"by 16", DividePower, Variant{T: uint32Type}, 16, 0, 4, true},
		{"an int8 by 16", DividePower, Variant{T: int8Type}, 16, 0, 0, false},
		{"rest of 16", RemainderPower, Variant{T: uint32Type}, 16, 0, 15, true},
		{"by -1", DividePlain, Variant{T: int8Type}, math.MaxUint64, 0, 0, false},
		{"by 255", DividePlain, Variant{T: Type{Signed, 16}}, 255, 0, 0, true},
		{"3 == 0", FoldCompare, Variant{T: int8Type, Cmp: Eq}, 3, 0, 0, true},
		{"-1 < 0", FoldCompare, Variant{T: int8Type, Cmp: Lt}, 255, 0, 1, true},
		{"uint8 < 256", OrderBeyondLimits, Variant{uint32Type, Type{Unsigned, 8}, Lt}, 256, 0, 1, true},
		{"uint8 < 255", OrderBeyondLimits, Variant{uint32Type, Type{Unsigned, 8}, Lt}, 255, 0, 0, false},
		{"int8 != 128", EqualBeyondLimits, Variant{Type{Signed, 32}, int8Type, Ne}, 128, 0, 1, true},
		{"float32 == 0.1", EqualTooExact, Variant{Type{Float, 64}, Type{Float, 32}, Eq}, math.Float64bits(0.1), 0, 0, true},
		{"float32 == 0.5", EqualTooExact, Variant{Type{Float, 64}, Type{Float, 32}, Eq}, math.Float64bits(0.5), 0, 0, false},
		{"not of two uint8", NotCompare, Variant{T: Type{Unsigned, 8}, Cmp: Lt}, 0, 0, 0, true},
		{"not of two floats", NotCompare, Variant{T: Type{Float, 64}, Cmp: Lt}, 0, 0, 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var used []*Rule
			table := Table{Used: func(r *Rule) { used = append(used, r) }}
			if d, ok := table.Apply(tt.rule, tt.v, tt.c, tt.s); d != tt.d || ok != tt.ok {
				t.Errorf("Apply gives %d, %v; want %d, %v", d, ok, tt.d, tt.ok)
			}
			if tt.ok != slices.Equal(used, []*Rule{tt.rule}) {
				t.Errorf("%d rules were used", len(used))
			}
			used, table.Off = nil, true
			if _, ok := table.Apply(tt.rule, tt.v, tt.c, tt.s); ok || len(used) > 0 {
				t.Errorf("a table that is off applies the rule")
			}
		})
	}
}

// TestLog2 checks the function that the rules about powers of two start from.
func TestLog2(t *testing.T) {
	for i := range 64 {
		if n := log2(1 << i); n != uint64(i) || bits.OnesCount64(1<<n) != 1 {
			t.Errorf("log2(1<<%d) is %d", i, n)
		}
	}
	if n := log2(0); n != 0 {
		t.Errorf("log2(0) is %d", n)
	}
}
