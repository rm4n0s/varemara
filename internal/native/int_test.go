package native

import (
	"fmt"
	"strings"
	"testing"
)

// The numbers at the edges of every width.
var edges = []int64{0, 1, -1, 2, 3, 7, -7, 100, 127, 128, -128, -129, 255, 256, 32767, 32768, -32768, 65535, 65536,
	1<<31 - 1, 1 << 31, -1 << 31, 1<<32 - 1, 1 << 32, 1<<62 + 12345, 1<<63 - 1, -1 << 63, 0x0123456789abcdef}

type integer interface {
	~int8 | ~int16 | ~int32 | ~int64 | ~uint8 | ~uint16 | ~uint32 | ~uint64
}

// ops works every operation out in Go, whose rules for integers are those of
// SPEC §7.1.
func ops[T integer](a, b int64) []int64 {
	x, y := T(a), T(b)
	n := uint64(b) & 127 // counts below, at and above every width
	far := uint64(70)
	truth := func(v bool) int64 {
		if v {
			return 1
		}
		return 0
	}
	list := []int64{
		int64(x + y), int64(x - y), int64(x * y), int64(x & y), int64(x | y), int64(x ^ y), int64(x &^ y),
		int64(-x), int64(^x), int64(x << n), int64(x >> n), int64(x << 3), int64(x >> 3), int64(x << far), int64(x >> far),
		truth(x == y), truth(x != y), truth(x < y), truth(x <= y), truth(x > y), truth(x >= y), truth(x < 5), truth(x >= 0),
		int64(x + 100), int64(x - 1), int64(x * 10), int64(x * 8), int64(x & 15), int64(100 - x),
		int64(x / 3), int64(x % 3), int64(x / 8), int64(x % 8),
		int64(int8(x)), int64(uint8(x)), int64(int16(x)), int64(uint16(x)), int64(int32(x)), int64(uint32(x)), int64(uint64(x)),
	}
	if y != 0 {
		list = append(list, int64(x/y), int64(x%y))
	} else {
		list = append(list, 0, 0)
	}
	return list
}

// opsSource is the same in Varemara.
const opsSource = `
func ops_T(a, b int64, k int) int64 {
	x, y := T(a), T(b)
	n := uint64(b) & 127
	switch k {
	case 0: return int64(x + y)
	case 1: return int64(x - y)
	case 2: return int64(x * y)
	case 3: return int64(x & y)
	case 4: return int64(x | y)
	case 5: return int64(x ^ y)
	case 6: return int64(x &^ y)
	case 7: return int64(-x)
	case 8: return int64(^x)
	case 9: return int64(x << n)
	case 10: return int64(x >> n)
	case 11: return int64(x << 3)
	case 12: return int64(x >> 3)
	case 13: return int64(x << 70)
	case 14: return int64(x >> 70)
	case 15: return truth(x == y)
	case 16: return truth(x != y)
	case 17: return truth(x < y)
	case 18: return truth(x <= y)
	case 19: return truth(x > y)
	case 20: return truth(x >= y)
	case 21: return truth(x < 5)
	case 22: return truth(x >= 0)
	case 23: return int64(x + 100)
	case 24: return int64(x - 1)
	case 25: return int64(x * 10)
	case 26: return int64(x * 8)
	case 27: return int64(x & 15)
	case 28: return int64(100 - x)
	case 29: return int64(x / 3)
	case 30: return int64(x % 3)
	case 31: return int64(x / 8)
	case 32: return int64(x % 8)
	case 33: return int64(int8(x))
	case 34: return int64(uint8(x))
	case 35: return int64(int16(x))
	case 36: return int64(uint16(x))
	case 37: return int64(int32(x))
	case 38: return int64(uint32(x))
	case 39: return int64(uint64(x))
	}
	if y == 0 { return 0 }
	if k == 40 { return int64(x / y) }
	return int64(x % y)
}
`

const opCount = 42

// TestIntegers works out every operation on every pair of edges, for every
// integer type, and compares the results with Go's.
// covers native-arm64: VR-3336 VR-3339
// covers native-riscv64: VR-3413
func TestIntegers(t *testing.T) {
	tests := []struct {
		name string
		want func(a, b int64) []int64
	}{
		{"int8", ops[int8]}, {"int16", ops[int16]}, {"int32", ops[int32]}, {"int64", ops[int64]},
		{"uint8", ops[uint8]}, {"uint16", ops[uint16]}, {"uint32", ops[uint32]}, {"uint64", ops[uint64]},
	}
	var list []string
	for _, e := range edges {
		list = append(list, fmt.Sprint(e))
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := "package main\n\nvar edges = [...]int64{" + strings.Join(list, ", ") + "}\n" +
				"func truth(v bool) int64 {\n\tif v {\n\t\treturn 1\n\t}\n\treturn 0\n}\n" +
				strings.ReplaceAll(strings.ReplaceAll(opsSource, "ops_T", "work"), "T(", tt.name+"(") +
				fmt.Sprintf("func result(i int) int64 {\n\treturn work(edges[i/%d/%d], edges[i/%d%%%d], i%%%d)\n}\n", opCount, len(edges), opCount, len(edges), opCount)
			got := results(t, src, opCount*len(edges)*len(edges))
			bad := 0
			for i, a := range edges {
				for j, b := range edges {
					for k, want := range tt.want(a, b) {
						if g := got[(i*len(edges)+j)*opCount+k]; g != want && bad < 20 {
							t.Errorf("operation %d of %d and %d is %d, want %d", k, a, b, g, want)
							bad++
						}
					}
				}
			}
		})
	}
}
