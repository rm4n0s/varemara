package types

import (
	"fmt"
	"go/constant"
	"sort"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/source"
)

// TestErrorCalls checks which calls of functions that can fail have
// their error as their last value, and what type each such call and each try has (SPEC §9.1).
// covers: VR-1422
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

// TestErrorHolders checks which variables hold their error (SPEC §9.6):
// the ones of the type error itself. A variable that has the type through
// a type parameter, in an instance of generic code or from its result,
// does not, and a parameter of such a type takes the error given to it.
func TestErrorHolders(t *testing.T) {
	const src = `package a

func broken() cant Broken { fail Broken("broken") }

type MyErr error

type Stack[T any] struct{ items [dynamic]T }

func (s *Stack[T]) Push(pushed T) { s.items = append(s.items, pushed) }

func (s *Stack[T]) Pop() T {
	popped := s.items[0]
	return popped
}

func use(lent error) {
	local := broken()
	var declared error
	clone := lent.Clone()
	var s Stack[error]
	s.Push(local)
	fromGeneric := s.Pop()
	var taken error = s.Pop()
	var named MyErr
	var ints Stack[int]
	ints.Push(1)
	n := ints.Pop()
	_, _, _, _, _, _ = declared, clone, fromGeneric, taken, named, n
}
`
	res, diags := checkSource(t, src)
	if len(diags) != 0 {
		t.Fatalf("diagnostics:\n%s", strings.Join(diags, "\n"))
	}
	// Each variable, by its name: the copies of the methods that the
	// instances are have their own.
	holds := map[string][]bool{}
	takes := map[string][]bool{}
	note := func(info *Info) {
		for id, obj := range info.Defs {
			if v, ok := obj.(*Var); ok && v.Type() != nil {
				holds[id.Name] = append(holds[id.Name], HoldsError(v.Type()))
				takes[id.Name] = append(takes[id.Name], TakesError(v.Type()))
			}
		}
	}
	note(res.Info)
	tests := []struct {
		name  string
		holds bool
	}{
		{"lent", true}, // its type is error: what it may do with it is the checker's matter
		{"local", true},
		{"declared", true},
		{"clone", true},
		{"taken", true},
		{"fromGeneric", false},
		{"named", false},
		{"n", false},
	}
	for _, tt := range tests {
		got := holds[tt.name]
		if len(got) != 1 || got[0] != tt.holds {
			t.Errorf("%s holds its error: %v, want [%v]", tt.name, got, tt.holds)
		}
	}
	// The parameter and the variable of the methods, once for int and
	// once for error: only the instance for error has them as errors,
	// and neither holds.
	for _, name := range []string{"pushed", "popped"} {
		errors := 0
		for i, h := range holds[name] {
			if h {
				t.Errorf("%s holds an error in an instance", name)
			}
			if takes[name][i] {
				errors++
			}
		}
		if errors != 1 {
			t.Errorf("%s has the type error through its type parameter in %d instances, want 1 (of %d)", name, errors, len(holds[name]))
		}
	}
}

// TestSourceRoutes checks the routes that a source names (SPEC §8.6): a
// route literal and the name of one function, method or tag where a
// route is expected. Each is a constant of the type route with the text
// that an error has.
func TestSourceRoutes(t *testing.T) {
	const src = `package a

type Repo struct{}

func (r *Repo) Save() cant Exists { fail Exists("exists") }

type Stack[T any] struct{ items []T }

func (s *Stack[T]) Pop() cant Empty { fail Empty("empty") }

func Find[T comparable](x T) cant Missing { fail Missing("missing") }

func create(r *Repo) cant NoName {
	inner := func() cant { try r.Save() }
	try inner()
	fail NoName("no name")
}

func use(err error) bool {
	var r route = create->Repo.Save.Exists
	r = create->create.func1->Repo.Save
	r = create
	r = Repo.Save
	r = Stack.Pop.Empty
	r = Find
	r = create.func1
	switch err {
	case create.NoName:
	case create, Find.Missing:
	}
	return err.HasRoute(Find->Stack.Pop) || err.HasRoute(Repo.Save.Exists) || err.HasRoute(r)
}
`
	res, diags := checkSource(t, src)
	if len(diags) != 0 {
		t.Fatalf("diagnostics:\n%s", strings.Join(diags, "\n"))
	}
	lineOf := func(pos source.Pos) int { return 1 + strings.Count(src[:int(pos)-1], "\n") }
	var got []string
	for e, r := range res.Info.Routes {
		tv := res.Info.Types[e]
		if tv.Value == nil || tv.Type != Typ[Route] || constant.StringVal(tv.Value) != r.Text() {
			t.Errorf("line %d: %s is not the constant route %q: %v %v", lineOf(e.Pos()), ExprString(e), r.Text(), tv.Type, tv.Value)
		}
		got = append(got, fmt.Sprintf("%d %s = %s (%d steps, tag %q)", lineOf(e.Pos()), ExprString(e), r.Text(), len(r.Steps), r.Tag))
	}
	sort.Strings(got)
	want := []string{
		`20 create->Repo.Save.Exists = create->Repo.Save.Exists (2 steps, tag "Exists")`,
		`21 create->create.func1->Repo.Save = create->create.func1->Repo.Save (3 steps, tag "")`,
		`22 create = create (1 steps, tag "")`,
		`23 Repo.Save = Repo.Save (1 steps, tag "")`,
		`24 Stack.Pop.Empty = Stack.Pop.Empty (1 steps, tag "Empty")`,
		`25 Find = Find (1 steps, tag "")`,
		`26 create.func1 = create.func1 (1 steps, tag "")`,
		// The two tags among the cases are tags, and no routes.
		`29 create = create (1 steps, tag "")`,
		`31 Find->Stack.Pop = Find->Stack.Pop (2 steps, tag "")`,
		`31 Repo.Save.Exists = Repo.Save.Exists (1 steps, tag "Exists")`,
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("routes:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// TestInterfaceTags checks the tags of interface methods (SPEC §9.2):
// each belongs to its interface and its method, the same tag whichever
// interface it is named through, and a tag of a function belongs to none.
// covers: VR-0457
func TestInterfaceTags(t *testing.T) {
	const src = `package a

type Reader interface {
	Read() int cant EOF
}

type ReadCloser interface {
	Reader
	Close() cant AlreadyClosed
}

type File struct{}

func (f *File) Read() int cant EOF { fail EOF("end") }

func use(err error) bool {
	return err.Tag == Reader.Read.EOF || err.Tag == ReadCloser.Read.EOF ||
		err.Tag == ReadCloser.Close.AlreadyClosed || err.Tag == File.Read.EOF
}
`
	res, diags := checkSource(t, src)
	if len(diags) != 0 {
		t.Fatalf("diagnostics:\n%s", strings.Join(diags, "\n"))
	}
	var reader, readCloser *Interface
	for id, obj := range res.Info.Defs {
		if tn, ok := obj.(*TypeName); ok {
			switch id.Name {
			case "Reader":
				reader, _ = tn.Type().Underlying().(*Interface)
			case "ReadCloser":
				readCloser, _ = tn.Type().Underlying().(*Interface)
			}
		}
	}
	lineOf := func(pos source.Pos) int { return 1 + strings.Count(src[:int(pos)-1], "\n") }
	seen := map[*TagName]bool{}
	var got []string
	for id, obj := range res.Info.Uses {
		tag, ok := obj.(*TagName)
		if !ok || lineOf(id.Pos()) < 17 {
			continue
		}
		iface, method := tag.Interface()
		of := "a function"
		switch iface {
		case reader:
			of = "Reader"
		case readCloser:
			of = "ReadCloser"
		}
		seen[tag] = true
		got = append(got, fmt.Sprintf("%d:%s of %s %s", lineOf(id.Pos()), tag.Name(), of, method))
	}
	sort.Strings(got)
	want := []string{
		"17:EOF of Reader Read",
		"17:EOF of Reader Read", // through ReadCloser: the method is Reader's
		"18:AlreadyClosed of ReadCloser Close",
		"18:EOF of a function ",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("tags:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if len(seen) != 3 {
		t.Errorf("%d different tags, want 3: Reader.Read.EOF is one tag, whichever interface names it", len(seen))
	}
}
