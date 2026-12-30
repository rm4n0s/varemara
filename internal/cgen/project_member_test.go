package cgen

import (
	"testing"

	"github.com/rm4n0s/varemara/internal/lower"
)

func TestCProjectFieldBase(t *testing.T) {
	item := &lower.Struct{Name: "Item", Fields: []lower.Field{{Name: "count", Type: lower.Int64Type}}}
	ptr := &lower.Ptr{Elem: item}
	param := &lower.Local{Name: "p", Type: ptr}
	base := &lower.Load{X: &lower.LocalRef{Local: param}}
	g := generator{words: lower.Layout64, project: &Project{}, locals: map[*lower.Local]string{param: "p"}, fields: map[*lower.Struct][]string{item: {"count"}}, structs: map[*lower.Struct]string{item: "Item"}}
	for _, tc := range []struct {
		expr lower.Expr
		want string
	}{
		{base, "p->count"},
		{&lower.Convert{To: ptr, X: &lower.Convert{To: &lower.Ptr{}, X: base}}, "((Item *)(void *)p)->count"},
	} {
		field := &lower.FieldOf{X: &lower.Deref{Ptr: tc.expr}}
		if got := g.place(field); got != tc.want {
			t.Errorf("member access %q, want %q", got, tc.want)
		}
	}
}
