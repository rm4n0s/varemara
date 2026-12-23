package lower

import "testing"

// TestEmptyArraySlice: the slice of an array without elements does not take
// the address of the first one, which is not there.
func TestEmptyArraySlice(t *testing.T) {
	for _, tt := range []struct {
		name string
		n    int64
		want bool // the address of the element 0
	}{{"no elements", 0, false}, {"two elements", 2, true}} {
		t.Run(tt.name, func(t *testing.T) {
			array := &AddrOf{X: &LocalRef{Local: &Local{Name: "a", Type: &Array{Len: tt.n, Elem: Int32Type}}}}
			got := (&lowerer{Layout: Layout64}).pointerTo(&Ptr{Elem: Int32Type}, array, WhyArray)
			at, ok := got.(*AddrOf)
			if ok {
				_, ok = at.X.(*IndexOf)
			}
			if ok != tt.want {
				t.Errorf("the pointer is a %T, of an element: %v, want %v", got, ok, tt.want)
			}
		})
	}
}
