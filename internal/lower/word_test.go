package lower_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/types"
)

// TestWord32: with a word of 32 bits an int, a uint and a uintptr are numbers of
// 32 bits, and a number that is wider than an int is compared whole where it is an
// index, a bound or a length, and counts whole where it is the count of a shift.
//
// covers c: VR-3367 VR-3368
func TestWord32(t *testing.T) {
	for _, tt := range []struct {
		name, src string
		want      []string // for 32 bits
		same      []string // what a word of 64 bits has in their place
	}{
		{"the types", "func f(a int, b uint, c uintptr, d int64, e uint64) {}",
			[]string{"func p_f(ctx *Context, a int32, b uint32, c uint32, d int64, e uint64)"},
			[]string{"func p_f(ctx *Context, a int64, b uint64, c uint64, d int64, e uint64)"}},
		{"an int as an index", "func f(a []byte, i int) byte { return a[i] }",
			[]string{"if (convert(uint32, i) >= convert(uint32, a.len)) {", "panic IndexOutOfRange(i, a.len)"}, []string{"if (convert(uint64, i) >= convert(uint64, a.len)) {"}},
		{"an int64 as an index", "func f(a []byte, i int64) byte { return a[i] }",
			[]string{"t = convert(int32, i)", "if (convert(uint64, i) > 2147483647:uint64) {", "t = -2147483648:int32", "if (convert(uint32, t) >= convert(uint32, a.len)) {", "panic IndexOutOfRange(i, a.len)", "return *(convert(*uint8, a.data) +ptr t)"}, []string{"if (convert(uint64, i) >= convert(uint64, a.len)) {", "panic IndexOutOfRange(i, a.len)"}},
		{"a uint32 as an index", "func f(a []byte, i uint32) byte { return a[i] }",
			[]string{"t = convert(int32, i)", "if (convert(uint32, t) >= convert(uint32, a.len)) {", "panic IndexOutOfRange(convert(int64, i), a.len)"}, nil},
		{"a uint64 as a bound", "func f(s string, i uint64) string { return s[i:] }",
			[]string{"if (i > 2147483647:uint64) {", "t = -2147483648:int32", "if (convert(uint32, t) > convert(uint32, s.len)) {", "panic StringSliceOutOfRange(convert(int64, i), s.len, s.len)"}, nil},
		{"an int64 as a length", "func f(d [dynamic]int, i int64) [dynamic]int { d = d[:i]; return d }",
			[]string{"if (convert(uint64, i) > 2147483647:uint64) {", "t = -2147483648:int32", "if (convert(uint32, t) > convert(uint32, d.cap)) {", "panic SliceOutOfRange(0:int32, i, d.cap)"}, nil},
		{"the count of a shift", "func f(x int, a uint64, b int64, c uint8) int { return x<<a>>b<<c<<uint64(1<<32) }",
			[]string{"panic NegativeShift(b)", "return ((((x <<? a) >>? convert(uint64, b)) <<? convert(uint32, c)) <<? 4294967296:uint64)"}, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			src := "package p\n\n" + tt.src + "\n"
			for _, on := range []struct {
				sizes types.Sizes
				want  []string
			}{{types.Sizes32, tt.want}, {types.Sizes64, tt.same}} {
				got := lowerSource(t, src, lower.Options{Sizes: on.sizes})
				for _, want := range on.want {
					if !strings.Contains(got, want) {
						t.Errorf("for a word of %d bytes the lowered form has no\n%s\nit is\n%s", on.sizes.Word(), want, got)
					}
				}
			}
		})
	}
}

// TestLayouts: the types of the lowered form have the sizes of SPEC §21, for both
// words, which are those that the checker works with.
//
// covers c: VR-3364 VR-3365
func TestLayouts(t *testing.T) {
	for _, tt := range []struct {
		name   string
		of     func(z *lower.Layout) lower.Type
		typ    types.Type
		size64 int64
		size32 int64
	}{
		{"int", func(z *lower.Layout) lower.Type { return z.IntType }, types.Typ[types.Int], 8, 4},
		{"uintptr", func(z *lower.Layout) lower.Type { return z.UintType }, types.Typ[types.Uintptr], 8, 4},
		{"int64", func(z *lower.Layout) lower.Type { return lower.Int64Type }, types.Typ[types.Int64], 8, 8},
		{"a pointer", func(z *lower.Layout) lower.Type { return lower.RawPtr }, types.Typ[types.UnsafePointer], 8, 4},
		{"an error", func(z *lower.Layout) lower.Type { return lower.RawPtr }, types.Typ[types.Error], 8, 4},
		{"string", func(z *lower.Layout) lower.Type { return z.StringType }, types.Typ[types.String], 16, 8},
		{"a slice", func(z *lower.Layout) lower.Type { return z.SliceType }, types.NewSlice(types.Typ[types.Int64]), 24, 12},
		{"a dynamic array", func(z *lower.Layout) lower.Type { return z.DynamicType }, types.NewDynamic(types.Typ[types.Int64]), 40, 20},
		{"an interface", func(z *lower.Layout) lower.Type { return z.InterfaceType }, types.NewInterface(nil, nil), 16, 8},
		{"a function value", func(z *lower.Layout) lower.Type { return z.FuncValueType }, types.NewSignature(nil, nil, nil, false), 16, 8},
	} {
		for _, on := range []struct {
			layout *lower.Layout
			sizes  types.Sizes
			want   int64
		}{{lower.Layout64, types.Sizes64, tt.size64}, {lower.Layout32, types.Sizes32, tt.size32}} {
			align := min(on.want, on.sizes.Word())
			if tt.name == "int64" {
				align = 8
			}
			typ := tt.of(on.layout)
			if got := on.layout.SizeOf(typ); got != on.want || on.sizes.Sizeof(tt.typ) != on.want {
				t.Errorf("%s for a word of %d bytes: %d bytes in the lowered form and %d in the checker, want %d", tt.name, on.sizes.Word(), got, on.sizes.Sizeof(tt.typ), on.want)
			}
			if got := on.layout.AlignOf(typ); got != align || on.sizes.Alignof(tt.typ) != align {
				t.Errorf("%s for a word of %d bytes: a multiple of %d in the lowered form and of %d in the checker, want %d", tt.name, on.sizes.Word(), got, on.sizes.Alignof(tt.typ), align)
			}
		}
	}
	for sizes, want := range map[types.Sizes]*lower.Layout{{}: lower.Layout64, types.Sizes64: lower.Layout64, types.Sizes32: lower.Layout32} {
		if got := lower.LayoutOf(sizes); got != want {
			t.Errorf("the layout of %+v is the one of %d bytes", sizes, got.Word())
		}
	}
}

// TestNoWordAssumed: the lowering and the C backend, which know both words, use
// nothing that is there for a word of 64 bits alone (layout.go).
func TestNoWordAssumed(t *testing.T) {
	only64 := map[string]bool{}
	for _, name := range strings.Fields("IntType UintType StringType SliceType InterfaceType DynamicType FuncValueType FrameType ContextType ContextPtr BuiltinStructs Sizeof Alignof Offsetof") {
		only64[name] = true
	}
	for _, dir := range []string{".", "../cgen"} {
		files, err := filepath.Glob(filepath.Join(dir, "*.go"))
		if err != nil || len(files) == 0 {
			t.Fatalf("no files in %s: %v", dir, err)
		}
		for _, name := range files {
			if strings.HasSuffix(name, "_test.go") || name == "layout.go" {
				continue
			}
			set := token.NewFileSet()
			file, err := parser.ParseFile(set, name, nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			// In the package itself such a name is not selected from anything;
			// elsewhere it is selected from the package.
			selected := map[*ast.Ident]bool{}
			ast.Inspect(file, func(n ast.Node) bool {
				wrong := (*ast.Ident)(nil)
				switch n := n.(type) {
				case *ast.SelectorExpr:
					selected[n.Sel] = true
					if x, ok := n.X.(*ast.Ident); ok && x.Name == "lower" {
						wrong = n.Sel
					}
				case *ast.Ident:
					if dir == "." && !selected[n] {
						wrong = n
					}
				}
				if wrong != nil && only64[wrong.Name] {
					t.Errorf("%s: %s is that of a word of 64 bits", set.Position(wrong.Pos()), wrong.Name)
				}
				return true
			})
		}
	}
}
