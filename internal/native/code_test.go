package native

import (
	"slices"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/lower"
)

// TestCode runs small programs whose results are worked out by hand: the
// calls, the control flow and the values that do not fit a register.
func TestCode(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want []int64
	}{
		{"recursion", `
func fib(n int) int {
	if n < 2 { return n }
	return fib(n-1) + fib(n-2)
}
func result(i int) int { return fib(i + 15) }`, []int64{610, 987, 1597, 2584, 4181, 6765}},

		{"arguments", `
type Pair struct{ a, b int32 }
func many(a int, b int8, c uint16, p Pair, d bool, e uint8, f int32, g int64, q Pair, h, i, j int) int {
	n := 0
	if d { n = 1 }
	return a + int(b)*2 + int(c)*3 + int(p.a)*5 + int(p.b)*7 + n*11 + int(e)*13 + int(f)*17 + int(g)*19 + int(q.b)*23 + h*29 + i*31 + j*37
}
func result(i int) int {
	if i == 0 { return many(1, 1, 1, Pair{1, 1}, true, 1, 1, 1, Pair{1, 1}, 1, 1, 1) }
	if i == 1 { return many(0, -1, 0, Pair{0, 0}, false, 255, -2, 0, Pair{9, 0}, 0, 0, 0) }
	return many(i, 0, 0, Pair{}, i == 3, 0, 0, 0, Pair{0, int32(i)}, 0, 0, i+i*i)
}`, []int64{1 + 2 + 3 + 5 + 7 + 11 + 13 + 17 + 19 + 23 + 29 + 31 + 37, -2 + 255*13 - 34, 2 + 46 + 6*37}},

		{"loops", `
func result(n int) int {
	sum := 0
outer:
	for i := 0; i < 10; i++ {
		for j := range 10 {
			switch {
			case j == i: continue outer
			case i*j > n: break outer
			case j%2 == 0: continue
			}
			sum += i*10 + j
		}
	}
	return sum
}`, []int64{0, 0, 21, 21 + 31, 21 + 31, 21 + 31, 21 + 31 + 41}},

		// A struct of every size up to one that a repeated instruction
		// copies, with a guard at its end that a wrong copy would change.
		{"struct sizes", `
type S3 struct{ a [3]byte }
type S7 struct{ a [7]byte }
type S24 struct{ a [3]int64 }
type S31 struct{ a [31]byte }
type S300 struct{ a [300]byte }
func sum3(s S3) S3 { s.a[2] += s.a[0]; return s }
func sum7(s S7) S7 { s.a[6] += s.a[0]; return s }
func sum24(s S24) S24 { s.a[2] += s.a[0]; return s }
func sum31(s S31) S31 { s.a[30] += s.a[0]; return s }
func sum300(s S300) S300 { s.a[299] += s.a[0]; return s }
func result(i int) int {
	var guard struct { a S3; x byte; b S7; y byte; c S24; d S31; z byte; e S300; w byte }
	guard.x, guard.y, guard.z, guard.w = 1, 2, 3, 4
	guard.a.a[0], guard.b.a[0], guard.c.a[0], guard.d.a[0], guard.e.a[0] = 5, 6, 7, 8, 9
	guard.a.a[2], guard.b.a[6], guard.c.a[2], guard.d.a[30], guard.e.a[299] = 10, 20, 30, 40, 50
	old := guard
	guard.a = sum3(guard.a)
	guard.b = sum7(guard.b)
	guard.c = sum24(guard.c)
	guard.d = sum31(guard.d)
	guard.e = sum300(guard.e)
	switch i {
	case 0: return int(guard.a.a[2])
	case 1: return int(guard.b.a[6])
	case 2: return int(guard.c.a[2])
	case 3: return int(guard.d.a[30])
	case 4: return int(guard.e.a[299])
	case 5: return int(guard.x)*1000 + int(guard.y)*100 + int(guard.z)*10 + int(guard.w)
	case 6: return int(old.a.a[2]) + int(old.b.a[6]) + int(old.c.a[2]) + int(old.d.a[30]) + int(old.e.a[299])
	}
	guard = struct { a S3; x byte; b S7; y byte; c S24; d S31; z byte; e S300; w byte }{}
	if guard == struct { a S3; x byte; b S7; y byte; c S24; d S31; z byte; e S300; w byte }{} { return int(guard.w) }
	return -1
}`, []int64{15, 26, 37, 48, 59, 1234, 150, 0}},

		// What a function does to a large parameter its caller does not see,
		// and what the caller's pointer does meanwhile the function does not.
		{"large parameters", `
type Big struct{ a, b, c int }
var shared = Big{1, 2, 3}
func change(x Big) int { x.b = 100; return x.a + x.b + x.c }
func through(x Big) int { return change(x) + x.b }
func behind(x Big) int { shared.b = 50; return x.b }
func later(x Big, p *Big) int { p.c = 70; return x.c }
func result(i int) int {
	v := Big{1, 2, 3}
	switch i {
	case 0: return change(v)*10 + v.b
	case 1: return through(v)
	case 2: return behind(shared)*100 + shared.b
	case 3: return later(v, &v)*100 + v.c
	}
	v = swap(v)
	return v.a*100 + v.b*10 + v.c
}
func swap(x Big) Big { return Big{x.c, x.b, x.a} }`, []int64{1042, 106, 250, 370, 321}},

		{"arrays", `
type Cell struct{ x int8; y int; z [3]uint16 }
var grid [4][5]Cell
func result(i int) int {
	for a := range 4 {
		for b := range 5 {
			grid[a][b].x = int8(a - b)
			grid[a][b].y = a*10 + b
			grid[a][b].z[(a+b)%3] = uint16(a*1000 + b)
		}
	}
	local := grid[2]
	p := &grid[3]
	p[1].z[i%3]++
	row := grid[i%4][1:4]
	row[1].y += 1000
	switch i {
	case 0: return grid[0][2].y
	case 1: return int(grid[1][3].x)
	case 2: return int(local[4].z[0])
	case 3: return int(grid[3][1].z[0])
	case 4: return int(grid[3][1].z[1])
	case 5: return len(row)*100 + cap(row)
	}
	copied := grid
	copied[0][0].y = 77
	return copied[0][0].y*1000 + grid[0][0].y
}`, []int64{1002, -2, 2004, 2, 3002, 304, 77000}},

		{"pointers", `
type Node struct{ value int; next *Node }
func push(list **Node, n *Node) { n.next = *list; *list = n }
func result(i int) int {
	var list *Node
	var nodes [10]Node
	for k := range nodes {
		nodes[k].value = k * k
		if k%2 == i%2 { push(&list, &nodes[k]) }
	}
	sum := 0
	for n := list; n != nil; n = n.next { sum = sum*3 + n.value }
	return sum
}`, []int64{((64*3+36)*3+16)*3*3 + 4*3, (((81*3+49)*3+25)*3+9)*3 + 1}},

		{"function values", `
type Op func(a, b int) int
func add(a, b int) int { return a + b }
func sub(a, b int) int { return a - b }
var table = [...]Op{add, sub, func(a, b int) int { return a * b }}
func apply(f Op, a, b int) int { return f(a, b) }
func result(i int) int {
	n := i
	f := func(a, b int) int { n += a; return n * b }
	if i < 3 { return apply(table[i], 7, 5) }
	return apply(f, 2, 10) + n
}`, []int64{12, 2, 35, 55, 66}},

		{"conditions", `
func b(x int) bool { return x > 2 }
func result(i int) int {
	yes, no := i&1 != 0, i&2 != 0
	n := 0
	if yes && !no { n += 1 }
	if yes || no { n += 10 }
	if !(yes && no) { n += 100 }
	if yes == no { n += 1000 }
	if (yes || b(i)) && (no || !b(i)) { n += 10000 }
	v := yes != no && b(i+2)
	if v { n += 100000 }
	return n
}`, []int64{1100, 110111, 10 + 100 + 100000, 10 + 1000 + 10000}},

		{"several results", `
type T struct{ a [4]int }
func divmod(a, b int) (int, int) { return a / b, a % b }
func make4(n int) (T, int, bool) { return T{[4]int{n, n + 1, n + 2, n + 3}}, n * 2, n > 1 }
func result(i int) int {
	q, r := divmod(100, i+3)
	t, n, ok := make4(i)
	q, r = r, q
	sum := q*10000 + r*100 + t.a[3] + n
	if ok { sum = -sum }
	return sum
}`, []int64{1*10000 + 3300 + 3, 2500 + 4 + 2, -(2000 + 5 + 4)}},

		// The second and the third variable are read before anything is
		// written to them in some pass: they start as zero in each.
		{"zero", `
func result(i int) int {
	total := 0
	for k := range 3 {
		var a [40]int
		var s struct{ x int; y [3]byte }
		if k == i { a[39] = 5; s.y[2] = 7 }
		total += a[39] + int(s.y[2]) + s.x
		s.x = 100
		a[39] = 100
	}
	return total
}`, []int64{12, 12, 12, 0}},

		{"a large frame", `
func fill(n int) int {
	var a [100000]int
	for k := range a { a[k] = k + n }
	return a[99999] + a[0]
}
func result(i int) int { return fill(i) + fill(i+1) }`, []int64{2*99999 + 2, 2*99999 + 6}},

		// Large values behind more arguments than there are registers, and
		// from memory that the function that is called changes.
		{"large on the stack", `
type Big struct{ a [5]int }
var global Big
func many(a, b, c, d, e int, x Big, s string, y Big, p *Big) Big {
	p.a[4] = 1000
	global.a[0] = 2000
	y.a[1] = a + b + c + d + e
	x.a[0] += len(s) + y.a[1] + y.a[4]
	return x
}
func result(i int) int {
	v := Big{[5]int{1, 2, 3, 4, 5}}
	global = v
	r := many(1, 2, 3, 4, 5, v, "four", v, &v)
	if i == 1 { return v.a[4]*10 + v.a[0] }
	if i == 2 { r = many(0, 0, 0, 0, 0, global, "", global, &global); return r.a[0]*10000 + global.a[0] }
	return r.a[0]
}`, []int64{1 + 4 + 15 + 5, 10001, 2005*10000 + 2000}},

		// A call through an interface: the address of the method comes out of
		// the table of the type, and what the interface holds is an address.
		{"interfaces", `
type Shape interface { Area(scale int) int; Name() [3]string }
type Square struct{ side int }
type Rect struct{ w, h int; pad [4]int }
func (s *Square) Area(scale int) int { return s.side * s.side * scale }
func (s *Square) Name() [3]string { return [3]string{"s", "qu", "are"} }
func (r Rect) Area(scale int) int { r.w *= scale; return r.w * r.h }
func (r Rect) Name() [3]string { return [3]string{"rectangle", "", ""} }
func total(list []Shape) int {
	n := 0
	for _, s := range list {
		name := s.Name()
		n = n*1000 + s.Area(2)*10 + len(name[0]) + len(name[2])
	}
	return n
}
func kind(v any) int {
	switch v := v.(type) {
	case nil: return 0
	case int: return v
	case string: return len(v) * 100
	case Rect: return v.w
	case *Square: return v.Area(1)
	}
	return -1
}
func result(i int) int {
	sq := Square{3}
	r := Rect{w: 4, h: 5}
	switch i {
	case 0: return total([]Shape{&sq, r})
	case 1: return kind(7) + kind("abc") + kind(r) + kind(&sq) + kind(nil) + kind(int8(1))
	}
	var s Shape = r
	r.w = 100
	return s.Area(1)
}`, []int64{184*1000 + 409, 7 + 300 + 4 + 9 + 0 - 1, 20}},

		// A method value keeps its receiver, and a closure inside a closure
		// reaches the variables of both.
		{"closures", `
type Counter struct{ n int }
func (c *Counter) add(k int) int { c.n += k; return c.n }
func (c Counter) peek() int { return c.n }
func twice(f func(int) int, v int) int { f(v); return f(v) }
func result(i int) int {
	c := Counter{i}
	add, peek := c.add, c.peek
	sum := twice(add, 10)
	outer := 5
	f := func(a int) int {
		inner := a * 2
		g := func(b int) int { outer += b; inner += outer; return inner }
		return twice(g, 1)
	}
	return sum*1000 + f(3)*10 + outer + peek()*100000
}`, []int64{20000 + 190 + 7, 21000 + 190 + 7 + 100000}},

		{"packed", `
//vare:packed
type Head struct { a uint8; b uint32; c int16; d uint64 }
func result(i int) int {
	heads := [3]Head{{1, 2, -3, 4}, {5, 6, -7, 8}, {9, 10, -11, 12}}
	heads[i].b += 100
	h := heads[i]
	return int(h.a)*1000000 + int(h.b)*1000 + int(h.c)*10 + int(h.d)
}`, []int64{1000000 + 102000 - 30 + 4, 5000000 + 106000 - 70 + 8, 9000000 + 110000 - 110 + 12}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := results(t, "package main\n"+tt.src+"\n", len(tt.want)); !slices.Equal(got, tt.want) {
				t.Errorf("got  %d\nwant %d", got, tt.want)
			}
		})
	}
}

// TestErrors checks the errors of Compile by their routes.
func TestErrors(t *testing.T) {
	missing := &lower.Func{Symbol: "main_gone", Name: "main.gone"}
	// The frame would end where a number of 32 bits starts again.
	large := &lower.Program{Funcs: []*lower.Func{{Symbol: "start", Name: "main.start", HasBody: true,
		Locals: []*lower.Local{{Name: "a", Type: &lower.Array{Elem: lower.Uint8Type, Len: 4<<30 + 64}}}}}}
	tests := []struct {
		name    string
		prog    *lower.Program
		route   string
		checked bool
	}{
		{"no entry", &lower.Program{}, "Compile->compile->linker.resolve.UndefinedSymbol", false},
		{"no body", &lower.Program{Funcs: []*lower.Func{
			{Symbol: "start", Name: "main.start", HasBody: true, Body: []lower.Stmt{&lower.CallStmt{Fn: &lower.FuncAddr{Fn: missing}}}}, missing,
		}}, "Compile->compile->linker.resolve.UndefinedSymbol", false},
		{"a constant of C", &lower.Program{Globals: []*lower.Global{{Symbol: "g", Type: lower.IntType, Extern: "EOF"}}},
			"Compile->compile->linker.join->linker.global.NativeNotYet", false},
		{"a construct", &lower.Program{Funcs: []*lower.Func{
			{Symbol: "start", Name: "main.start", HasBody: true, Body: []lower.Stmt{&lower.Break{Label: &lower.Label{Name: "L"}}}},
		}}, "Compile->compile->linker.join->linker.code->linker.code.func1->unit.write->Gen.Func.NativeNotYet", false},
		{"a large frame", large, "unit.write->Gen.Func.NativeNotYet", false},
		{"a large frame in the checked mode", large, "unit.write->Gen.Func->shapes.function.NativeNotYet", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Compile(tt.prog, Objects{}, Options{Entry: "start", Checked: tt.checked})
			appErr, ok := errors.FromError(err)
			if !ok {
				t.Fatalf("expected *errors.Error, got %T", err)
			}
			if !appErr.HasRoute(tt.route) {
				t.Errorf("unexpected failure path: %s", appErr.Route())
			}
		})
	}
}
