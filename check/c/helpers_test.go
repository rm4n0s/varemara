package c

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"maps"
	"math"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/check/meaning"
	"github.com/rm4n0s/varemara/check/testbuild"
	"github.com/rm4n0s/varemara/check/x86"
)

// valuesOf are the limits of a type of C and random values, as 64 bits.
func valuesOf(k kind, rnd *rand.Rand) []uint64 {
	t := &ctype{kind: k}
	var list []uint64
	switch {
	case k == boolKind:
		return []uint64{0, 1}
	case t.float():
		for _, f := range []float64{0, math.Copysign(0, -1), 0.5, -0.5, 1, -1, 1.5, 2, 3, 4, 0.1, 126.9, 127, 128, -128.5, -129, 255, 256, 32767.5, 32768, 65535, 65536,
			1<<31 - 1, 1 << 31, -(1 << 31) - 1, 1<<32 - 1, 1 << 32, 1 << 53, 9223372036854774784, 1 << 63, -(1 << 63), 18446744073709549568, 1 << 64, 1e300, -1e300,
			math.Inf(1), math.Inf(-1), math.NaN(), math.SmallestNonzeroFloat64, 0x1p-1022, 0x1p-1030, math.MaxFloat64, rnd.Float64(), rnd.Float64() * 1e10, -rnd.Float64() * 1e19} {
			if k == f32Kind {
				list = append(list, uint64(math.Float32bits(float32(f))))
			} else {
				list = append(list, math.Float64bits(f))
			}
		}
		return list
	}
	bits := uint(8 * t.size())
	for _, n := range []uint64{0, 1, 2, 7, 8, 15, 16, 31, 32, 33, 63, 64, 65, 100, math.MaxUint64, math.MaxUint64 - 1, 1 << (bits - 1), 1<<(bits-1) - 1, 1<<(bits-1) + 1,
		0x5555555555555555, rnd.Uint64(), rnd.Uint64(), rnd.Uint64() >> 40} {
		n &= math.MaxUint64 >> (64 - bits)
		if t.signed() {
			n = uint64(int64(n<<(64-bits)) >> (64 - bits))
		}
		list = append(list, n)
	}
	slices.Sort(list)
	return slices.Compact(list)
}

// callAll is a C program behind the head: it reads the number of a function and
// two arguments, and writes what the function gives.
func callAll(names []string, all map[string]helper) string {
	var b strings.Builder
	b.WriteString("#include <stdio.h>\n#include <string.h>\nint main(void) {\n\tuint64_t in[3];\n\twhile (fread(in, 8, 3, stdin) == 3) {\n" +
		"\t\tuint64_t out = 0;\n\t\tdouble dx, dy, dr;\n\t\tfloat fx, fy, fr;\n\t\tmemcpy(&dx, &in[1], 8);\n\t\tmemcpy(&dy, &in[2], 8);\n\t\tmemcpy(&fx, &in[1], 4);\n\t\tmemcpy(&fy, &in[2], 4);\n\t\tswitch (in[0]) {\n")
	for i, name := range names {
		h := all[name]
		var args []string
		for j, k := range h.params {
			switch k {
			case f64Kind:
				args = append(args, "d"+"xy"[j:j+1])
			case f32Kind:
				args = append(args, "f"+"xy"[j:j+1])
			default:
				args = append(args, fmt.Sprintf("(%s)in[%d]", &ctype{kind: k}, j+1))
			}
		}
		call := fmt.Sprintf("%s(%s)", name, strings.Join(args, ", "))
		switch h.result {
		case f64Kind:
			call = "dr = " + call + "; memcpy(&out, &dr, 8)"
		case f32Kind:
			call = "fr = " + call + "; memcpy(&out, &fr, 4)"
		default:
			call = "out = (uint64_t)" + call
		}
		fmt.Fprintf(&b, "\t\tcase %d:\n\t\t\t%s;\n\t\t\tbreak;\n", i, call)
	}
	b.WriteString("\t\t}\n\t\tif (fwrite(&out, 8, 1, stdout) != 1) {\n\t\t\treturn 1;\n\t\t}\n\t}\n\treturn 0;\n}\n")
	return b.String()
}

// TestHelpers compares what the functions of the head give, built by a C
// compiler, with the terms that the validator has for them.
func TestHelpers(t *testing.T) {
	all := helpers(8)
	names := slices.Sorted(maps.Keys(all))
	rnd := rand.New(rand.NewPCG(30, 7))
	type call struct {
		name string
		args [2]uint64
	}
	var calls []call
	var in bytes.Buffer
	for i, name := range names {
		h := all[name]
		if !strings.Contains(head, " "+name+"(") {
			t.Errorf("the head has no function %s", name)
		}
		second := []uint64{0}
		if len(h.params) == 2 {
			second = valuesOf(h.params[1], rnd)
		}
		for _, x := range valuesOf(h.params[0], rnd) {
			for _, y := range second {
				word := strings.Split(name, "_")[1]
				if y == 0 && (word == "div" || word == "rem") && h.result != f32Kind && h.result != f64Kind {
					continue // the lowered form has checked it
				}
				calls = append(calls, call{name, [2]uint64{x, y}})
				for _, n := range []uint64{uint64(i), x, y} {
					in.Write(binary.LittleEndian.AppendUint64(nil, n))
				}
			}
		}
	}
	dir := t.TempDir()
	source := filepath.Join(dir, "all.c")
	if err := os.WriteFile(source, []byte(head+callAll(names, all)), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, compiler := range []string{"gcc", "clang"} {
		t.Run(compiler, func(t *testing.T) {
			testbuild.NeedTools(t, compiler)
			program := filepath.Join(dir, compiler)
			args := []string{"-std=c11", "-O2", "-fno-strict-aliasing", "-ffp-contract=off", "-fno-builtin", "-w", "-o", program, source}
			if out, err := exec.Command(compiler, args...).CombinedOutput(); err != nil {
				t.Fatalf("%v\n%s", err, out)
			}
			run := exec.Command(program)
			run.Stdin = bytes.NewReader(in.Bytes())
			out, err := run.Output()
			if err != nil || len(out) != 8*len(calls) {
				t.Fatalf("%v: %d bytes", err, len(out))
			}
			bad := 0
			for i, c := range calls {
				have := binary.LittleEndian.Uint64(out[8*i:])
				if want := work(all[c.name], c.args); have != want && !bothNaN(all[c.name].result, have, want) {
					if bad++; bad < 20 {
						t.Errorf("%s(%#x, %#x) is %#x, and the validator says %#x", c.name, c.args[0], c.args[1], have, want)
					}
				}
			}
			t.Logf("%d functions, %d calls", len(names), len(calls))
		})
	}
}

// work is what the term of a helper gives for the arguments.
func work(h helper, args [2]uint64) uint64 {
	t := x86.NewTerms()
	m := &meaning.Meaning{T: t}
	m.Reset(0)
	a, b := t.Start("x", 64), t.Start("y", 64)
	return x86.Value(h.do(m, []*x86.Term{a, b}[:len(h.params)]), func(leaf *x86.Term, _ uint64) uint64 {
		if leaf == a {
			return args[0]
		}
		return args[1]
	})
}

func bothNaN(k kind, x, y uint64) bool {
	switch k {
	case f64Kind:
		return math.IsNaN(math.Float64frombits(x)) && math.IsNaN(math.Float64frombits(y))
	case f32Kind:
		return math.IsNaN(float64(math.Float32frombits(uint32(x)))) && math.IsNaN(float64(math.Float32frombits(uint32(y))))
	}
	return false
}
