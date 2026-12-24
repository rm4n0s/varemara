package lower_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/lower"
)

// nilProgram has a function for each place that has a check, whose name ends in the
// number of its checks.
const nilProgram = `package main

type point struct {
	x, y int
}

func (p point) sum() int   { return p.x + p.y }
func (p *point) set(x int) {}

type pair struct {
	a, b *point
}

func load1(p *int) int           { return *p }
func store1(p *int)              { *p = 1 }
func add1(p *int)                { *p += 1 }
func field1(p *point) int        { return p.y }
func address1(p *point) *int     { return &p.y }
func index1(p *[4]int) int       { return p[1] }
func slice1(p *[4]int) []int     { return p[1:2] }
func two2(p, q *point) int       { return p.x + q.x }
func chain2(p *pair) int         { return p.a.x }
func method1(p *point) int       { return p.sum() }
func again2(p *int) int          { return *p + *p }
func each1(p *[4]int) (n int) {
	for _, x := range p {
		n += x
	}
	return
}

// What follows no pointer that could be nil has no check.
func pointer0(p *point)          { p.set(1) }
func compare0(p *point) bool     { return p == nil }
func copied0(p *point) *point    { q := p; return q }
func variable0() int             { p := point{1, 2}; p.set(3); return p.x + (&p).y + p.sum() }
func length0(p *[4]int) int      { return len(p) }
func indexes0(p *[4]int) (n int) {
	for i := range p {
		n += i
	}
	return
}
func empty0(p *[0]int) (n int) {
	for _, x := range p {
		n += x
	}
	return
}
func values0(s []int, t [2]int) int { return s[0] + t[1] }

func main() {
	n, p, a, z := 1, point{1, 2}, [4]int{}, [0]int{}
	println(load1(&n), field1(&p), *address1(&p), index1(&a), len(slice1(&a)), two2(&p, &p), chain2(&pair{&p, &p}), method1(&p), again2(&n), each1(&a))
	store1(&n)
	add1(&n)
	pointer0(&p)
	println(compare0(&p), copied0(&p) == &p, variable0(), length0(&a), indexes0(&a), empty0(&z), values0(a[:], [2]int{}))
}
`

// TestNilChecks: with the option every place that follows a pointer has one check in
// front of it, a place that follows none has none, and without the option the program
// has no check at all.
//
// covers: VR-3226
func TestNilChecks(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "main.vare"), []byte(nilProgram), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, asked := range []bool{false, true} {
		prog, _ := loadProgramWith(t, dir, lower.Options{NilChecks: asked})
		looked := 0
		for _, fn := range prog.Funcs {
			name, ok := strings.CutPrefix(fn.Name, "main.")
			last := name[len(name)-1]
			if !ok || last < '0' || last > '9' {
				continue
			}
			looked++
			var b bytes.Buffer
			if err := lower.Dump(&b, &lower.Program{Funcs: []*lower.Func{fn}}); err != nil {
				t.Fatal(err)
			}
			want := 0
			if asked {
				want = int(last - '0')
			}
			if got := strings.Count(b.String(), "notnil "); got != want {
				t.Errorf("NilChecks %t: %s has %d checks, want %d:\n%s", asked, name, got, want, b.String())
			}
		}
		if looked != 20 {
			t.Errorf("%d functions, want 20", looked)
		}
		var b bytes.Buffer
		if err := lower.Dump(&b, prog); err != nil {
			t.Fatal(err)
		}
		if got := strings.Contains(b.String(), "notnil "); got != asked {
			t.Errorf("NilChecks %t: the program has checks: %t", asked, got)
		}
	}
}
