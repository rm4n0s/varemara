package c

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/check/lowered"
	"github.com/rm4n0s/varemara/check/testbuild"
)

// document is the text of SHAPES-c.md.
func document(t *testing.T) string {
	t.Helper()
	text, err := os.ReadFile(filepath.Join(testbuild.Root(t), "docs", "qualification", "SHAPES-c.md"))
	if err != nil {
		t.Fatal(err)
	}
	return string(text)
}

// fenced are the blocks of the document that start with the word.
func fenced(text, word string) []string {
	var list []string
	for _, part := range strings.Split(text, "```"+word+"\n")[1:] {
		block, _, _ := strings.Cut(part, "```")
		list = append(list, block)
	}
	return list
}

// TestHead compares the head that the validator demands with the one of the
// document.
// covers c: VR-1992
func TestHead(t *testing.T) {
	if blocks := fenced(document(t), "c-head"); len(blocks) != 1 || blocks[0] != head {
		t.Error("check/c/head.txt is not the block c-head of SHAPES-c.md")
	}
}

// TestParts compares the texts of parts.go with those of the document.
func TestParts(t *testing.T) {
	text := document(t)
	var want []string
	for _, block := range append(fenced(text, "c-part"), fenced(text, "c-text")...) {
		want = append(want, tokens(t, block))
	}
	named := strings.NewReplacer("CHECK", "runtime_check", "THREAD", "runtime_threadStart", "START", "runtime_rt0")
	number := &ctype{kind: s32Kind}
	void := &ctype{kind: pointerKind, elem: &ctype{kind: voidKind}}
	ts := &types{f: &file{structs: map[string]*structure{"Pair": {layout: true}}}}
	call := callText("vr_rcall_0", "vr_fn_1", &signature{result: &ctype{kind: f64Kind},
		params: []*ctype{void, void, {kind: structKind, name: "Pair"}, number, {kind: boolKind}}}, ts)
	_, thread, _ := strings.Cut(threadText, "\n") // without the prototype
	ofSanitizer := strings.NewReplacer("REPORT", "runtime_asanExplain", "OPTIONS", sanitizerNames()[lowered.SanitizeAddress][0])
	for _, have := range []string{panicText, installText + poisonText, thread, mainText, poisonAddressText, ofSanitizer.Replace(installAddressText), ofSanitizer.Replace(optionsText)} {
		if have = tokens(t, named.Replace(have)); !slices.Contains(want, have) {
			t.Errorf("SHAPES-c.md has no block with the text\n%s", have)
		}
	}
	if have := tokens(t, call); !slices.ContainsFunc(want, func(s string) bool { return strings.HasPrefix(s, have) }) {
		t.Errorf("SHAPES-c.md has no block with the text\n%s", have)
	}
}

func tokens(t *testing.T, text string) string {
	t.Helper()
	list, err := lex(text, 1)
	if err != nil {
		t.Fatal(err)
	}
	var words []string
	for _, x := range list {
		words = append(words, x.text)
	}
	return strings.Join(words, " ")
}

// A writer writes the C of the types that a block of the document uses, so that
// the block becomes a whole file. It is written from the document, like the
// validator, and only for the types of those blocks.
type writer struct {
	arrays, functions []*lowered.Type
	names, structs    strings.Builder
	done              map[string]bool
}

func (w *writer) typ(x *lowered.Type) string {
	base := map[lowered.Kind]string{lowered.Void: "void", lowered.Bool: "bool", lowered.Float32: "float", lowered.Float64: "double", lowered.Ptr: "void *",
		lowered.Int8: "int8_t", lowered.Int16: "int16_t", lowered.Int32: "int32_t", lowered.Int64: "int64_t",
		lowered.Uint8: "uint8_t", lowered.Uint16: "uint16_t", lowered.Uint32: "uint32_t", lowered.Uint64: "uint64_t"}
	place := func(list *[]*lowered.Type) (int, bool) {
		for i, y := range *list {
			if lowered.Same(x, y) {
				return i + 1, true
			}
		}
		*list = append(*list, x)
		return len(*list), false
	}
	switch x.Kind {
	case lowered.Pointer:
		return w.typ(x.Elem) + " *"
	case lowered.Func:
		n, have := place(&w.functions)
		name := fmt.Sprintf("vr_fn_%d", n)
		if !have {
			var params []string
			for _, p := range x.Params {
				params = append(params, w.typ(p))
			}
			fmt.Fprintf(&w.names, "typedef %s (*%s)(%s);\n", w.typ(x.Result), name, strings.Join(params, ", "))
		}
		return name
	case lowered.Array:
		n, have := place(&w.arrays)
		name := fmt.Sprintf("vr_array_%d", n)
		if !have {
			w.body(name, x, fmt.Sprintf("%s a[%d];", w.typ(x.Elem), x.Len), "")
		}
		return name
	case lowered.Struct:
		name := x.Struct.Name
		if name == "Context" {
			name = "vr_ctx"
		}
		if !w.done[name] {
			w.done[name] = true
			fields, offsets := "", ""
			for _, f := range x.Struct.Fields {
				if f.Type.Size() == 0 {
					continue // the C has no such field
				}
				fields += w.typ(f.Type) + " " + f.Name + "; "
				offsets += fmt.Sprintf(" && offsetof(%s, %s) == %d", name, f.Name, f.Offset)
			}
			w.body(name, x, fields, offsets)
		}
		return name
	}
	return base[x.Kind]
}

func (w *writer) body(name string, x *lowered.Type, fields, offsets string) {
	fmt.Fprintf(&w.names, "typedef struct %s %s;\n", name, name)
	if x.Size() == 0 {
		fmt.Fprintf(&w.structs, "struct %s { uint8_t none; };\n", name)
		return
	}
	fmt.Fprintf(&w.structs, "struct %s { %s };\n_Static_assert(sizeof(%s) == %d && _Alignof(%s) == %d%s, \"the layout\");\n",
		name, fields, name, x.Size(), name, x.Align(), offsets)
}

// A block is one of the document: a function of the lowered form and its C.
type block struct{ name, low, c string }

func blocks(t *testing.T) (around string, list []block) {
	t.Helper()
	text := document(t)
	name := regexp.MustCompile(`func @(\w+)`)
	low, c := fenced(text, "lowered"), fenced(text, "c")
	if len(low) != len(c) {
		t.Fatalf("the document has %d functions of the lowered form and %d of C", len(low), len(c))
	}
	for i := range low {
		list = append(list, block{name.FindStringSubmatch(low[i])[1], low[i], c[i]})
	}
	return fenced(text, "around")[0], list
}

// whole makes a lowered program and a C file of one block.
func whole(t *testing.T, around string, b block) (*lowered.Program, string) {
	t.Helper()
	declared, check, _ := strings.Cut(around, "\ncheck ")
	low := "varemara lowered 2\nfile 1 \"shapes\"\ntype Context size 8 align 8 builtin {\n\troute ptr at 0\n}\n" + declared + "\n" + b.low
	count := func(word string) int { return strings.Count("\n"+low, "\n"+word+" ") }
	low += "check " + check + fmt.Sprintf("end %d %d %d %d\n", count("type"), count("data"), count("global"), count("func"))
	p, err := lowered.Read([]byte(low))
	if err != nil {
		appErr, _ := errors.FromError(err)
		t.Fatalf("%v: %v", err, appErr.Metadata)
	}
	w := &writer{done: map[string]bool{}}
	for _, name := range []string{"Context", "Pair", "Large", "Lanes", "Nothing"} {
		w.typ(p.Struct(name).Type)
	}
	var protos strings.Builder
	proto := func(result *lowered.Type, name string, params []*lowered.Local, static string) {
		var list []string
		for _, v := range params {
			list = append(list, w.typ(v.Type)+" "+v.Name)
		}
		if len(list) == 0 {
			list = []string{"void"}
		}
		fmt.Fprintf(&protos, "%s%s %s(%s);\n", static, w.typ(result), name, strings.Join(list, ", "))
	}
	f := p.Function(b.name)
	for _, v := range append(slices.Clone(f.Params), f.Vars...) {
		w.typ(v.Type)
	}
	w.typ(f.Result)
	for _, other := range p.Functions[:len(p.Functions)-1] {
		proto(other.Result, other.Name, other.Params, "")
	}
	defined, _, _ := strings.Cut(b.c, " {")
	fmt.Fprintf(&protos, "%s;\n", defined)
	text := head + w.names.String() + w.structs.String() +
		"static _Noreturn void vr_panic(vr_ctx *ctx, int32_t kind, int64_t a, int64_t b, int64_t c);\n" + protos.String() +
		strings.Replace(panicText, "CHECK", "runtime_check", 1) + "\n" +
		"static const uint8_t text[5] = \"text\";\nstatic int64_t number = INT64_C(0);\nstatic Pair pair = {0};\n" + b.c
	return p, text
}

// TestShapes compares the function of every block of the document with the C
// beside it: the document and the validator say the same, without the compiler
// between them.
// covers: VR-1964 VR-1984
func TestShapes(t *testing.T) {
	around, list := blocks(t)
	for _, b := range list {
		p, text := whole(t, around, b)
		r, err := Check(p, text)
		if err != nil {
			appErr, _ := errors.FromError(err)
			t.Errorf("%s: %v: %v", b.name, err, appErr.Metadata)
			continue
		}
		if !r.Shown() {
			t.Errorf("%s: %s %v", b.name, r.Functions[len(r.Functions)-1].String(), r.Problems)
		}
	}
	t.Logf("%d blocks", len(list))
}
