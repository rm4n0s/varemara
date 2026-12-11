package types

import (
	"sort"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/source"
)

// TestErrorCalls checks which calls of functions that can fail have
// their error as their last value, and what type each such call and each
// try has (SPEC §9.1).
func TestErrorCalls(t *testing.T) {
	const src = `package a

func none() cant              {}
func one() int cant           { return 1 }
func two() (int, string) cant { return 1, "a" }
func plain() int              { return 1 }

var top, topErr = one()

func use() cant {
	v, err := one()
	a, b, err2 := two()
	err3 := none()
	_ = none()
	_, _ = one()
	c, err4 := 5, none()
	var d, err5 = one()
	var err6 error = none()
	v, err = one()
	try none()
	w := try one()
	x, y := try two()
	z := plain() + try one()
	f := one
	g, err7 := f()
	h := try f()
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = v, err, a, b, err2, err3, c, err4, d, err5, err6, w, x, y, z, g, err7
	_ = h
}
`
	res, diags := checkSource(t, src)
	if len(diags) != 0 {
		t.Fatalf("diagnostics:\n%s", strings.Join(diags, "\n"))
	}
	qf := func(*Package) string { return "" }
	// The file is the first of its set: a position is an offset from 1.
	lineOf := func(pos source.Pos) int { return 1 + strings.Count(src[:int(pos)-1], "\n") }
	var withError, tried []string
	for _, file := range res.Files() {
		ast.Inspect(file, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.CallExpr:
				sig, _ := res.Info.TypeOf(n.Fun).(*Signature)
				if sig == nil || !sig.Cant() {
					return true
				}
				if res.Info.ErrorCalls[n] {
					withError = append(withError, lineText(lineOf(n.Pos()), ExprString(n)+" "+TypeString(res.Info.TypeOf(n), qf)))
				}
			case *ast.TryExpr:
				typ := "nothing"
				if tv, ok := res.Info.Types[n]; ok && tv.Type != nil {
					typ = TypeString(tv.Type, qf)
				}
				tried = append(tried, lineText(lineOf(n.Pos()), ExprString(n)+" "+typ))
			}
			return true
		})
	}
	sort.Strings(withError)
	sort.Strings(tried)
	wantError := []string{
		"08 one() (int, error)",
		"11 one() (int, error)",
		"12 two() (int, string, error)",
		"13 none() error",
		"14 none() error",
		"15 one() (int, error)",
		"16 none() error",
		"17 one() (int, error)",
		"18 none() error",
		"19 one() (int, error)",
		"25 f() (int, error)",
	}
	wantTried := []string{
		"20 try none() ()",
		"21 try one() int",
		"22 try two() (int, string)",
		"23 try one() int",
		"26 try f() int",
	}
	if strings.Join(withError, "\n") != strings.Join(wantError, "\n") {
		t.Errorf("calls with their error:\n%s\nwant:\n%s", strings.Join(withError, "\n"), strings.Join(wantError, "\n"))
	}
	if strings.Join(tried, "\n") != strings.Join(wantTried, "\n") {
		t.Errorf("tries:\n%s\nwant:\n%s", strings.Join(tried, "\n"), strings.Join(wantTried, "\n"))
	}
}

// lineText puts a line number of two digits in front of text, so that a
// sorted list is in the order of the source.
func lineText(line int, text string) string {
	return string(rune('0'+line/10)) + string(rune('0'+line%10)) + " " + text
}

// TestTags checks the tags that signatures declare (SPEC §6, §9.2): each
// belongs to its function, instances of a generic function share the
// tags of the function, and every use of a tag, by its name inside the
// function or by its full name outside, is tied to that one object.
func TestTags(t *testing.T) {
	const src = `package a

type Repo struct{}

func (r *Repo) Save(n int) cant Exists, Invalid {
	if n > 0 {
		fail Exists("e")
	}
	fail Invalid("i")
}

func Find[T comparable](x T) cant Missing {
	fail Missing("m")
}

type Stack[T any] struct{}

func (s Stack[T]) Pop() cant Empty { fail Empty("e") }

func plain() {}

func use(err error) bool {
	_ = Find(1)
	_ = Find("s")
	_ = Stack[int]{}.Pop()
	_ = Stack[bool]{}.Pop()
	lit := func() cant Inner { fail Inner("i") }
	_ = lit()
	return err.Tag == Repo.Save.Exists || err.Tag == Find.Missing || err.Tag == Stack.Pop.Empty || err.Tag == Repo.Save.Invalid
}
`
	res, diags := checkSource(t, src)
	if len(diags) != 0 {
		t.Fatalf("diagnostics:\n%s", strings.Join(diags, "\n"))
	}
	// Every tag of the package, by what is said about it.
	byObject := map[*TagName]string{}
	for id, obj := range res.Info.Defs {
		if tag, ok := obj.(*TagName); ok {
			where := tag.Owner()
			if tag.Lit() != nil {
				where = "a literal"
			}
			byObject[tag] = id.Name + " of " + where
		}
	}
	var declared []string
	for _, text := range byObject {
		declared = append(declared, text)
	}
	sort.Strings(declared)
	want := "Empty of Stack.Pop\nExists of Repo.Save\nInner of a literal\nInvalid of Repo.Save\nMissing of Find"
	if got := strings.Join(declared, "\n"); got != want {
		t.Errorf("tags:\n%s\nwant:\n%s", got, want)
	}

	// The uses: each names a tag that is declared, whatever instance the
	// fail statement stands in.
	uses := map[string]int{}
	for id, obj := range res.Info.Uses {
		if tag, ok := obj.(*TagName); ok {
			if byObject[tag] == "" {
				t.Errorf("a use of %s names a tag that no signature declares", id.Name)
			}
			uses[id.Name]++
		}
	}
	// Exists: its fail and one comparison. Missing: the fail of two
	// instances and one comparison. Empty: the same for two instances of
	// the type. Invalid and Inner: a fail, and for Invalid a comparison.
	wantUses := map[string]int{"Exists": 2, "Missing": 3, "Empty": 3, "Invalid": 2, "Inner": 1}
	for name, n := range wantUses {
		if uses[name] != n {
			t.Errorf("%d uses of %s, want %d", uses[name], name, n)
		}
	}

	// A function has its tags in the order of its list, and an instance
	// those of its generic function.
	find := res.Pkg.Scope().Lookup("Find").(*Func)
	if len(find.Tags()) != 1 || find.Tags()[0].Name() != "Missing" || find.Tags()[0].Type() != Typ[Tag] {
		t.Errorf("the tags of Find: %v", find.Tags())
	}
	if len(find.Instances()) != 2 {
		t.Fatalf("%d instances of Find, want 2", len(find.Instances()))
	}
	for _, inst := range find.Instances() {
		if len(inst.Tags()) != 1 || inst.Tags()[0] != find.Tags()[0] {
			t.Errorf("an instance of Find has tags of its own")
		}
	}
	if plain := res.Pkg.Scope().Lookup("plain").(*Func); len(plain.Tags()) != 0 {
		t.Errorf("plain has tags: %v", plain.Tags())
	}
}
