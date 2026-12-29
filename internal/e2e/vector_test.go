package e2e

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/cpu"
	"github.com/rm4n0s/varemara/internal/testutil"
)

// A vecKind is a type of the elements of a vector: the name in the package
// simd, and the one in the language.
type vecKind struct {
	name, elem  string
	bits        int
	float, sign bool
}

var vecKinds = []vecKind{
	{"I8", "int8", 8, false, true}, {"I16", "int16", 16, false, true}, {"I32", "int32", 32, false, true}, {"I64", "int64", 64, false, true},
	{"U8", "uint8", 8, false, false}, {"U16", "uint16", 16, false, false}, {"U32", "uint32", 32, false, false}, {"U64", "uint64", 64, false, false},
	{"F32", "float32", 32, true, true}, {"F64", "float64", 64, true, true},
}

// A vecProgram is the text of a program that does every operation on vectors
// by itself, each in a function of its own, on the same values.
type vecProgram struct {
	ops     strings.Builder // the calls of run_...
	runs    strings.Builder // the functions run_...
	written map[string]bool
}

// op adds the operation in expr, whose operands are x and y, vectors of the
// type in, and the number n. The result is a vector of the type out, or with
// an empty out something that uint64 converts.
func (p *vecProgram) op(in, out, name, expr string) {
	run := "run_" + in + "_" + out
	result, number := "simd."+out, "r"
	if out == "" {
		run, result = "run_"+in, "uint64"
		expr = "uint64(" + expr + ")"
	} else {
		number = "hash" + out + "(r)"
	}
	if !p.written[run] {
		p.written[run] = true
		pool := strings.ToLower(in[:strings.Index(in, "x")]) + "s"
		fmt.Fprintf(&p.runs, `
func %[1]s(name string, f func(x, y simd.%[2]s, n int) %[3]s) {
	sum := uint64(0)
	for i := 0; i < tries; i++ {
		r := f(simd.Load%[2]s(%[4]s[i:]), simd.Load%[2]s(%[4]s[(i*7+3)%%tries:]), counts[i%%len(counts)])
		sum = (sum ^ %[5]s) * 1099511628211
	}
	println("%[2]s", name, sum)
}
`, run, in, result, pool, number)
	}
	fmt.Fprintf(&p.ops, "\t%s(%q, func(x, y simd.%s, n int) %s { return %s })\n", run, name, in, result, expr)
}

// order writes the arguments of a Permute of n elements.
func order(n int, at func(i int) int) string {
	list := make([]string, n)
	for i := range list {
		list[i] = strconv.Itoa(at(i))
	}
	return "x.Permute(" + strings.Join(list, ", ") + ")"
}

// vectorProgram returns the program: every operation of SPEC §5.4 for every
// type that has it.
func vectorProgram() string {
	p := &vecProgram{written: map[string]bool{}}
	var head strings.Builder
	for _, size := range []int{128, 256} {
		for _, k := range vecKinds {
			count := size / k.bits
			v := k.name + "x" + strconv.Itoa(count)
			named := func(name string, n int) string { return name + "x" + strconv.Itoa(n) }
			same := func(name, expr string) { p.op(v, v, name, expr) }
			number := func(name, expr string) { p.op(v, "", name, expr) }

			fmt.Fprintf(&head, `
func hash%[1]s(v simd.%[1]s) uint64 {
	var list [%[2]d]%[3]s
	v.Store(list[:])
	sum := uint64(0)
	for _, e := range list {
		sum = (sum ^ bits%[4]s(e)) * 1099511628211
	}
	return sum
}
`, v, count, k.elem, k.name)

			for _, op := range []string{"+", "-", "*"} {
				same(op, "x "+op+" y")
			}
			same("neg", "-x")
			if k.float {
				same("/", "x / y")
				same("Sqrt", "x.Sqrt()")
			} else {
				for _, op := range []string{"&", "|", "^", "&^"} {
					same(op, "x "+op+" y")
				}
				same("not", "^x")
				same("<<", "x << n")
				same(">>", "x >> n")
				for _, c := range []int{0, 1, k.bits/2 - 1, k.bits - 1, k.bits, 300} {
					same("<<"+strconv.Itoa(c), "x << "+strconv.Itoa(c))
					same(">>"+strconv.Itoa(c), "x >> "+strconv.Itoa(c))
				}
			}
			if k.sign {
				same("Abs", "x.Abs()")
			}
			same("Min", "x.Min(y)")
			same("Max", "x.Max(y)")
			if !k.float && k.bits <= 16 {
				same("AddSat", "x.AddSat(y)")
				same("SubSat", "x.SubSat(y)")
			}
			for _, op := range []string{"Eq", "Ne", "Lt", "Le", "Gt", "Ge"} {
				number(op+".Bits", "x."+op+"(y).Bits()")
				same(op+".Select", "x."+op+"(y).Select(x, y)")
			}
			same("And.Or.Not", "x.Lt(y).And(x.Ne(y)).Or(x.Gt(y).Not()).Select(y, x)")
			number("Count", "x.Lt(y).Count()")
			number("Any", "b2i(x.Lt(y).Any())")
			number("All", "b2i(x.Lt(y).Any() || x.Ge(y).All())")
			for _, op := range []string{"Sum", "MinOf", "MaxOf"} {
				number(op, "bits"+k.name+"(x."+op+"())")
			}
			number("read", "bits"+k.name+"(x[n%"+strconv.Itoa(count)+"])")
			same("Splat", "simd.Splat"+v+"(y[1])")
			same("splat of a constant", "x + simd.Splat"+v+"(3)")
			same("literal of constants", "x + simd."+v+"{"+strings.TrimSuffix(strings.Repeat("1, 2, ", count/2), ", ")+"}")
			elems := make([]string, count)
			for i := range elems {
				elems[i] = fmt.Sprintf("%s[%d]", []string{"x", "y"}[i%2], count-1-i)
			}
			same("literal", "simd."+v+"{"+strings.Join(elems, ", ")+"}")

			same("Permute in turn", order(count, func(i int) int { return (i + 1) % count }))
			same("Permute half way", order(count, func(i int) int { return (i + count/2) % count }))
			same("Permute most of the way", order(count, func(i int) int { return (i + count - 1) % count }))
			same("Permute backwards", order(count, func(i int) int { return count - 1 - i }))
			same("Permute pairs", order(count, func(i int) int { return i ^ 1 }))
			same("Permute the first", order(count, func(int) int { return 0 }))
			same("Permute scattered", order(count, func(i int) int { return (i*i*5 + i*3 + 1) % count }))
			same("Permute by halves", order(count, func(i int) int { return i&^3%count | (i*3+1)%4%count }))
			if k.name == "U8" {
				same("Lookup", "x.Lookup(y)")
			}

			for _, to := range vecKinds {
				if to.bits*count == 128 || to.bits*count == 256 {
					if to.name != k.name {
						w := named(to.name, count)
						p.op(v, w, "To"+w, "x.To"+w+"()")
					}
				}
				if to.name != k.name {
					w := named(to.name, size/to.bits)
					p.op(v, w, "As"+w, "x.As"+w+"()")
				}
				if to.float == k.float && to.sign == k.sign && to.bits == 2*k.bits {
					w := named(to.name, count/2)
					p.op(v, w, "WidenLo", "x.WidenLo()")
					p.op(v, w, "WidenHi", "x.WidenHi()")
				}
				if to.float == k.float && to.sign == k.sign && 2*to.bits == k.bits {
					w := named(to.name, count*2)
					p.op(v, w, "Narrow", "x.Narrow(y)")
					p.op(v, w, "Narrow of one", "x.Narrow()")
					if !k.float {
						p.op(v, w, "NarrowSat", "x.NarrowSat(y)")
					}
				}
			}
			if size == 256 {
				half := named(k.name, count/2)
				p.op(v, half, "Lo", "x.Lo()")
				p.op(v, half, "Hi", "x.Hi()")
				same("Join", "simd.Join(y.Hi(), x.Lo())")
			}

			// A part of a vector from memory and to it, and an assignment to one
			// element.
			fmt.Fprintf(&head, `
func part%[1]s(x simd.%[1]s, n int) simd.%[1]s {
	var list [%[2]d + 2]%[3]s
	x.StorePart(list[1 : 1+n%%(%[2]d+1)])
	v := simd.LoadPart%[1]s(list[n%%3:])
	v[n%%%[2]d] = x[0]
	return v
}
`, v, count, k.elem)
			same("LoadPart and StorePart", "part"+v+"(x, n)")
		}
	}
	return `// Written by TestVectorOps.
package main

import (
	"math"
	"simd"
)

const tries = 1100

var counts = [...]int{0, 1, 2, 3, 5, 7, 8, 9, 13, 15, 16, 17, 24, 31, 32, 33, 47, 63, 64, 65, 255, 256, 1 << 32, 1 << 40, 1<<63 - 1}

var seed = uint64(88172645463325252)

func random() uint64 {
	seed ^= seed << 13
	seed ^= seed >> 7
	seed ^= seed << 17
	return seed
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}
` + vecPools() + head.String() + p.runs.String() + "\nfunc main() {\n\tfill()\n" + p.ops.String() + "}\n"
}

// vecPools writes the values that the operations get, and what makes a number
// of an element: every NaN is the same there, since the bits of one out of two
// are not given.
func vecPools() string {
	var s, fill strings.Builder
	fill.WriteString("\nfunc fill() {\n")
	for _, k := range vecKinds {
		pool := strings.ToLower(k.name) + "s"
		fmt.Fprintf(&s, "\nvar %s [tries + 64]%s\n", pool, k.elem)
		edges := "0, 1, 2, 3, 0x7F, 0x55"
		switch {
		case k.name == "F32":
			edges = "0, 1, -1, 0.5, -0.5, 2.5, 1e-45, -1e-45, 1.1754944e-38, 3.4028235e38, -3.4028235e38, 2147483520, 2147483648, -2147483648, -2147483904, 4294967040, 4294967296, 9.223372e18, 1.8446744e19, 127, 128, 255.5, 256, 32767.5, 32768, 65535, 65536, 16777217, 8388607.5"
		case k.name == "F64":
			edges = "0, 1, -1, 0.5, -0.5, 2.5, 5e-324, 2.2250738585072014e-308, 1.7976931348623157e308, -1.7976931348623157e308, 2147483647, 2147483647.5, 2147483648, -2147483648, -2147483648.5, -2147483649, 4294967295, 4294967295.5, 4294967296, 9223372036854774784, 9223372036854775808, 18446744073709549568, 18446744073709551616, -9223372036854775808, 1e300, 4503599627370497.5, 3.4028235677973366e38, 1.0000000596046448"
		case k.sign:
			edges += fmt.Sprintf(", -1, -2, %d, %d, %d, %d", int64(1)<<(k.bits-1)-1, int64(1)<<(k.bits-1)-2, -int64(1)<<(k.bits-1), -int64(1)<<(k.bits-1)+1)
		default:
			edges += fmt.Sprintf(", %d, %d, %d, %d", ^uint64(0)>>(64-k.bits), ^uint64(0)>>(64-k.bits)-1, uint64(1)<<(k.bits-1), uint64(1)<<(k.bits-1)-1)
		}
		fmt.Fprintf(&fill, "\tfor i, v := range [...]%s{%s} {\n\t\t%s[i*3] = v\n\t}\n", k.elem, edges, pool)
		if k.float {
			inf := fmt.Sprintf("\t%s[1], %s[4], %s[7], %s[10] = %s(math.Inf(1)), %s(math.Inf(-1)), %s(math.NaN()), %s(math.Copysign(0, -1))\n", pool, pool, pool, pool, k.elem, k.elem, k.elem, k.elem)
			fill.WriteString(inf)
			// Some with any bits, some near the numbers that integers have.
			bits := "math.Float32frombits(uint32(random()))"
			if k.bits == 64 {
				bits = "math.Float64frombits(random())"
			}
			fmt.Fprintf(&fill, `	for i := 100; i < len(%[1]s); i++ {
		switch i %% 4 {
		case 0:
			%[1]s[i] = %[3]s
		case 1:
			%[1]s[i] = %[2]s(int64(random())) / 4
		case 2:
			%[1]s[i] = %[2]s(int64(random())>>32) / 2
		case 3:
			%[1]s[i] = %[2]s(int64(random())>>47) / 8
		}
	}
`, pool, k.elem, bits)
			to := "uint64(math.Float32bits(e))"
			if k.bits == 64 {
				to = "math.Float64bits(e)"
			}
			fmt.Fprintf(&s, "\nfunc bits%s(e %s) uint64 {\n\tif e != e {\n\t\treturn 12345\n\t}\n\treturn %s\n}\n", k.name, k.elem, to)
			continue
		}
		// Some small ones too, which are equal now and then, and some that
		// differ in their lower halves alone.
		fmt.Fprintf(&fill, `	for i := 100; i < len(%[1]s); i++ {
		%[1]s[i] = %[2]s(random())
		switch i %% 5 {
		case 0:
			%[1]s[i] &= 3
		case 1, 2:
			%[1]s[i] &= 1<<%[3]d - 1
		}
	}
`, pool, k.elem, k.bits/2)
		fmt.Fprintf(&s, "\nfunc bits%s(e %s) uint64 { return uint64(e) }\n", k.name, k.elem)
	}
	fill.WriteString("}\n")
	return s.String() + fill.String()
}

// writeVectorProgram writes the program of vectorProgram into a directory of the
// test, which it returns.
func writeVectorProgram(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for name, text := range map[string]string{"vare.mod": "module ops\n", "main.vare": vectorProgram()} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// vectorCPUs are the features that have instructions of their own for some
// operations on vectors.
var vectorCPUs = []cpu.Features{cpu.SSSE3, cpu.SSE41, cpu.SSE42, cpu.AVX2}

// TestVectorOps compares every operation on vectors, each by itself, with the
// C backend: natively with the instructions of every processor, and with those
// that this one has, and for arm64 in the emulator. One program does all of them, on edge values and on
// 1000 random ones. On Apple silicon this includes the two native paths
// and clang with and without SIMD, in plain and release builds.
func TestVectorOps(t *testing.T) {
	testutil.NeedRuntime(t)
	cc := testutil.AnyCC(t)
	dir := writeVectorProgram(t)
	compiler := testutil.BuildCompiler(t)
	run := func(t *testing.T, v testutil.Variant) []string {
		got := testutil.BuildAndRun(t, compiler, dir, v)
		if got.Exit != 0 {
			t.Fatalf("the program ended with %d: %s", got.Exit, got.Stderr)
		}
		return strings.Split(string(got.Output), "\n")
	}
	want := run(t, testutil.Variant{Name: cc, Flags: []string{"-backend", "c", "-cc", cc}})
	if len(want) < 1000 {
		t.Errorf("the program did %d operations, want 1000 or more", len(want))
	}
	for _, v := range vectorVariants(t, cc) {
		t.Run(v.Name, func(t *testing.T) {
			t.Parallel()
			got := run(t, v)
			if len(got) != len(want) {
				t.Fatalf("%d lines, want %d", len(got), len(want))
			}
			for i := range want {
				if got[i] != want[i] {
					t.Errorf("got  %s\nwant %s", got[i], want[i])
				}
			}
		})
	}
}

// vectorVariants returns the ways in which TestVectorOps builds its program, to
// compare each with the plain build through the C compiler cc.
func vectorVariants(t *testing.T, cc string) []testutil.Variant {
	t.Helper()
	if !testutil.Native() {
		ways := []testutil.Variant{
			{Name: cc + "-nosimd", Flags: []string{"-backend", "c", "-cc", cc, "-no-simd"}},
			{Name: cc + "-release", Flags: []string{"-backend", "c", "-cc", cc, "-release"}},
			{Name: cc + "-release-nosimd", Flags: []string{"-backend", "c", "-cc", cc, "-release", "-no-simd"}},
		}
		if !testutil.NativeHost() {
			t.Log("the native backend writes no programs for this machine: the C backend is compared with itself")
			return ways
		}
		return append(ways,
			testutil.Variant{Name: "native", Flags: []string{"-backend", "native"}, Native: true},
			testutil.Variant{Name: "native-nosimd", Flags: []string{"-backend", "native", "-no-simd"}, Native: true})
	}
	list := []testutil.Variant{
		{Name: "native", Flags: []string{"-backend", "native"}},
		{Name: "native-nosimd", Flags: []string{"-backend", "native", "-no-simd"}},
	}
	have, err := cpu.Host()
	if err != nil {
		t.Log(err)
	}
	for _, f := range vectorCPUs {
		if !have.Has(f) {
			t.Logf("the processor has no %v: the operations are not done with it", f)
			continue
		}
		list = append(list, testutil.Variant{Name: "native-" + f.String(), Flags: []string{"-backend", "native", "-cpu", f.String()}})
	}
	for _, v := range testutil.NativeCrossVariants(t) {
		if v.Native {
			list = append(list, v) // the same operations with NEON (SPEC §16.4)
		}
	}
	return list
}

// TestCompilesVectorOps is TestCompiles for the program of TestVectorOps, where
// that cannot run: the C compiler of the machine takes the C of every operation on
// vectors, in every variant and as strict C.
func TestCompilesVectorOps(t *testing.T) {
	cc := noLinkCC(t, "TestVectorOps")
	variants := append(testutil.Variants(t), testutil.StrictVariants(t)...)
	dir := writeVectorProgram(t)
	compiler := testutil.BuildCompiler(t)
	for _, v := range variants {
		if v.Native || v.Name == "native-libc" {
			continue
		}
		t.Run(v.Name, func(t *testing.T) {
			t.Parallel()
			compileProgram(t, compiler, cc, dir, v.Flags...)
		})
	}
}

// TestLinuxVectorOps is TestLinuxPrograms and TestLinuxC for the program of
// TestVectorOps: the native backend writes every operation on vectors for Linux
// with the instructions of every processor, twice with the same bytes, and clang
// compiles the C of them for the same processors.
func TestLinuxVectorOps(t *testing.T) {
	if testutil.Native() {
		t.Skip("this machine runs the programs that the native backend writes: TestVectorOps builds all of these")
	}
	dir := writeVectorProgram(t)
	linux := testutil.BuildLinuxCompiler(t)
	ways := map[string][]string{"native": nil, "native-nosimd": {"-no-simd"}}
	for _, f := range vectorCPUs {
		ways["native-"+f.String()] = []string{"-cpu", f.String()}
	}
	for name, flags := range ways {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			buildLinuxTwice(t, linux, dir, flags...)
		})
	}
	t.Run("c", func(t *testing.T) {
		cc := writeLinuxCC(t)
		for name, flags := range ways {
			t.Run(strings.Replace(name, "native", "clang", 1), func(t *testing.T) {
				t.Parallel()
				buildLinuxC(t, linux, cc, dir, flags...)
			})
		}
	})
}
