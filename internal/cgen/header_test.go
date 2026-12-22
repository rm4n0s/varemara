package cgen

import "testing"

// TestHeader has the prototypes that need care: names that C does not take, names that are the same, and none.
// covers: VR-3310
func TestHeader(t *testing.T) {
	got := Header("./a*/b", []Prototype{
		{Name: "nothing"},
		{Name: "names", Result: "int32_t", Params: []Param{{"int32_t", "register"}, {"double", "register_"}, {"void *", "int"}, {"float *", "x"}, {"uint8_t", "_"}, {"uint8_t *", ""}, {"int64_t", "größe"}, {"int8_t", "main"}}},
		{Name: "pointer", Result: "void *", Params: []Param{{"uintptr_t", "vr_x"}}},
	}, []string{"-L/x", "-lz"})
	const want = `/* Written by the Varemara compiler from ./a*\/b. Do not edit. */
/* Link with: -L/x -lz */
#include <stdint.h>
void nothing(void);
int32_t names(int32_t register_, double register__, void *int_, float *x, uint8_t, uint8_t *, int64_t, int8_t main_);
void *pointer(uintptr_t n_vr_x);
`
	if got != want {
		t.Errorf("the header is\n%swant\n%s", got, want)
	}
	if plain := Header(".", nil, nil); plain != "/* Written by the Varemara compiler from .. Do not edit. */\n#include <stdint.h>\n" {
		t.Errorf("a header without functions is %q", plain)
	}
}
