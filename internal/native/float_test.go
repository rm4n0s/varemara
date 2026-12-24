package native

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
)

// The floats at the edges: zeros, the smallest and the largest, halves, the
// limits of the integers, infinities and a NaN.
var floatEdges = []float64{0, math.Copysign(0, -1), 1, -1, 0.5, -0.5, 1.5, 2.5, 0.1, 3, -7.25, 1e10, -1e10, 16777217, 1e-310,
	math.SmallestNonzeroFloat64, math.MaxFloat64, -math.MaxFloat64, math.MaxFloat32, 127, 127.5, 128, -128, -128.5, -129, 255, 255.9, 256,
	32767.5, 65535.5, 2147483647, 2147483648, -2147483648, -2147483649, 4294967295, 4294967296, 1 << 62, 1 << 63, -1 << 63, 1 << 64,
	math.Nextafter(1<<63, 0), math.Nextafter(1<<64, 0), math.Inf(1), math.Inf(-1), math.NaN()}

// saturate is the conversion of SPEC §7.1, which Go leaves to the machine.
func saturate(x, low, high float64, min, max int64, cut func(float64) int64) int64 {
	switch {
	case x != x:
		return 0
	case x <= low:
		return min
	case x >= high:
		return max
	}
	return cut(x)
}

type float interface{ ~float32 | ~float64 }

// bits returns the bits of a float as its type holds them; every NaN is one.
func bits[T float](x T) int64 {
	if x != x {
		return -1
	}
	if f, ok := any(x).(float32); ok {
		return int64(math.Float32bits(f))
	}
	return int64(math.Float64bits(float64(x)))
}

func floatOps[T float](a, b float64) []int64 {
	x, y := T(a), T(b)
	truth := func(v bool) int64 {
		if v {
			return 1
		}
		return 0
	}
	d := float64(x)
	cut := func(v float64) int64 { return int64(v) }
	n := int64(math.Float64bits(b)) // an integer with many bits
	return []int64{
		bits(x + y), bits(x - y), bits(x * y), bits(x / y), bits(-x), bits(T(x*y) + x), bits((x + y) * (x - y)),
		truth(x == y), truth(x != y), truth(x < y), truth(x <= y), truth(x > y), truth(x >= y),
		truth(x == y), truth(x != y), truth(x < y), truth(x <= y), truth(x > y), truth(x >= y),
		bits(float32(x)), bits(float64(x)), bits(x + 1.5),
		saturate(d, -1<<7, 1<<7-1, -1<<7, 1<<7-1, cut), saturate(d, 0, 1<<8-1, 0, 1<<8-1, cut),
		saturate(d, -1<<15, 1<<15-1, -1<<15, 1<<15-1, cut), saturate(d, 0, 1<<16-1, 0, 1<<16-1, cut),
		saturate(d, -1<<31, 1<<31-1, -1<<31, 1<<31-1, cut), saturate(d, 0, 1<<32-1, 0, 1<<32-1, cut),
		saturate(d, -1<<63, 1<<63, -1<<63, 1<<63-1, cut), saturate(d, 0, 1<<64, 0, -1, func(v float64) int64 { return int64(uint64(v)) }),
		bits(T(n)), bits(T(uint64(n))), bits(T(int32(n))), bits(T(uint32(n))), bits(T(int8(n))), bits(T(uint16(n))),
		bits(T(math.Sqrt(float64(x)))),
	}
}

const floatSource = `
func branch(x, y F, k int) int64 {
	switch k {
	case 0: if x == y { return 1 }
	case 1: if x != y { return 1 }
	case 2: if x < y { return 1 }
	case 3: if x <= y { return 1 }
	case 4: if x > y { return 1 }
	case 5: if x >= y { return 1 }
	}
	return 0
}
func negated(x, y F, k int) int64 {
	switch k {
	case 0: if !(x == y) { return 0 }
	case 1: if !(x != y) { return 0 }
	case 2: if !(x < y) { return 0 }
	case 3: if !(x <= y) { return 0 }
	case 4: if !(x > y) { return 0 }
	case 5: if !(x >= y) { return 0 }
	}
	return 1
}
func truth(v bool) int64 {
	if v { return 1 }
	return 0
}
func bits64(x float64) int64 {
	if x != x { return -1 }
	return *(*int64)(unsafe.Pointer(&x))
}
func bits32(x float32) int64 {
	if x != x { return -1 }
	return int64(*(*uint32)(unsafe.Pointer(&x)))
}
func work(a, b float64, k int) int64 {
	x, y := F(a), F(b)
	n := *(*int64)(unsafe.Pointer(&b))
	switch k {
	case 0: return bitsF(x + y)
	case 1: return bitsF(x - y)
	case 2: return bitsF(x * y)
	case 3: return bitsF(x / y)
	case 4: return bitsF(-x)
	case 5: return bitsF(x*y + x)
	case 6: return bitsF((x + y) * (x - y))
	case 7: return truth(x == y)
	case 8: return truth(x != y)
	case 9: return truth(x < y)
	case 10: return truth(x <= y)
	case 11: return truth(x > y)
	case 12: return truth(x >= y)
	case 13, 14, 15, 16, 17, 18:
		v := branch(x, y, k-13)
		if negated(x, y, k-13) != v { return -1 }
		return v
	case 19: return bits32(float32(x))
	case 20: return bits64(float64(x))
	case 21: return bitsF(x + 1.5)
	case 22: return int64(int8(x))
	case 23: return int64(uint8(x))
	case 24: return int64(int16(x))
	case 25: return int64(uint16(x))
	case 26: return int64(int32(x))
	case 27: return int64(uint32(x))
	case 28: return int64(x)
	case 29: return int64(uint64(x))
	case 30: return bitsF(F(n))
	case 31: return bitsF(F(uint64(n)))
	case 32: return bitsF(F(int32(n)))
	case 33: return bitsF(F(uint32(n)))
	case 34: return bitsF(F(int8(n)))
	case 35: return bitsF(F(uint16(n)))
	}
	return 0
}
`

// TestFloats works out every operation on every pair of the edges for both
// types, and compares the bits with Go's.
// covers native-riscv64: VR-3413
func TestFloats(t *testing.T) {
	tests := []struct {
		name string
		want func(a, b float64) []int64
	}{{"float32", floatOps[float32]}, {"float64", floatOps[float64]}}
	var list []string
	for _, e := range floatEdges {
		list = append(list, fmt.Sprintf("%#x", math.Float64bits(e)))
	}
	const count = 36 // the square root is tested with the package math
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := strings.NewReplacer("bitsF(", "bits"+tt.name[5:]+"(", "F(", tt.name+"(", " F,", " "+tt.name+",").Replace(floatSource)
			src = "package main\n\nimport \"unsafe\"\n\nvar edges = [...]uint64{" + strings.Join(list, ", ") + "}\n" + src +
				"func edge(i int) float64 { return *(*float64)(unsafe.Pointer(&edges[i])) }\n" +
				fmt.Sprintf("func result(i int) int64 {\n\treturn work(edge(i/%d/%d), edge(i/%d%%%d), i%%%d)\n}\n", count, len(floatEdges), count, len(floatEdges), count)
			got := results(t, src, count*len(floatEdges)*len(floatEdges))
			bad := 0
			for i, a := range floatEdges {
				for j, b := range floatEdges {
					for k, want := range tt.want(a, b)[:count] {
						if g := got[(i*len(floatEdges)+j)*count+k]; g != want && bad < 20 {
							t.Errorf("operation %d of %g and %g is %#x, want %#x", k, a, b, uint64(g), uint64(want))
							bad++
						}
					}
				}
			}
		})
	}
}

// TestFloatCalls passes floats beside numbers, more of both than there are
// registers, and keeps them in structs, arrays and results.
func TestFloatCalls(t *testing.T) {
	src := `package main
type V struct{ x, y float32; z float64; n int8 }
func many(a float64, i int, b float32, c, d, e, f, g, h float64, j int, k float64, l float32, m, n, o int, p float64) float64 {
	return a + float64(i)*2 + float64(b)*3 + c*4 + d*5 + e*6 + f*7 + g*8 + h*9 + float64(j)*10 + k*11 + float64(l)*12 + float64(m+n+o)*13 + p*14
}
func scale(v V, by float32) V { v.x *= by; v.y *= by; v.z *= float64(by); return v }
func pair(x float64) (float64, float32) { return x * 2, float32(x) / 2 }
func pick(list []float64, i int) float64 { return list[i/2+i%2] }
var table = [3]float32{0.5, 1.5, 2.5}
var wide, small = 12.25, float32(0.75) // read and written at their own addresses
func result(i int) int {
	switch i {
	case 0: return int(many(1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1))
	case 1: return int(many(0.5, 0, 0, 0, 0, 0, 0, 0, 0.5, 0, 2, 1.5, 0, 0, 1, 0.25) * 8)
	case 2:
		v := scale(V{1.5, 2.5, 3.5, 7}, 2)
		return int(v.x)*1000 + int(v.y)*100 + int(v.z)*10 + int(v.n)
	case 3:
		a, b := pair(5)
		a, b = float64(b), float32(a)
		return int(a*100) + int(b)
	case 4:
		list := []float64{1, 2, 4, 8}
		list[i-1] += pick(list, 3) / pick(list, 1)
		return int(list[3])
	case 5:
		wide += float64(small)
		small = -small
		return int(wide*100) + int(small*4)
	}
	sum := float32(0)
	f := func(x float32) float32 { sum += x; return -sum }
	for k := range table { table[k] = f(table[k]) }
	return int(sum*10) + int(table[2]*2)
}
`
	want := []int64{1 + 2 + 3 + 4 + 5 + 6 + 7 + 8 + 9 + 10 + 11 + 12 + 39 + 14, (4 + 36 + 176 + 144 + 104 + 28), 3000 + 500 + 70 + 7, 250 + 10, 10, 1300 - 3, 45 - 9}
	if got := results(t, src, len(want)); !slices.Equal(got, want) {
		t.Errorf("got  %d\nwant %d", got, want)
	}
}
