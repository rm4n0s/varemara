package testutil

import (
	"slices"
	"strconv"
	"testing"
)

// checkFiles tokenizes files of C, a name and a text for each, and returns what
// check finds in the one with the index at.
func checkFiles(t *testing.T, srcs []string, at int, check func([]CFile, int) []Finding) []string {
	t.Helper()
	var files []CFile
	for i, src := range srcs {
		tokens, err := TokenizeC("a.c", []byte(src))
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, CFile{Name: strconv.Itoa(i) + ".c", Tokens: tokens})
	}
	var got []string
	for _, f := range check(files, at) {
		got = append(got, strconv.Itoa(f.Line)+": "+f.Text)
	}
	return got
}

// TestCheckDeclarations: SC-9 for the first of the files.
func TestCheckDeclarations(t *testing.T) {
	tests := []struct {
		name  string
		files []string
		want  []string
	}{
		{"static, with a start value", []string{"static int32_t n;\nstatic int32_t n = 3;\nstatic int32_t f(void);\nstatic int32_t f(void) { int32_t x = n; return x; }\nint main(void) { return f(); }"}, nil},
		{"no start value", []string{"static void f(void) {\nint32_t x;\nx = 1;\nuint8_t a[4];\n}"}, []string{"2: x has no start value", "4: a has no start value"}},
		{"a function for nobody", []string{"void f(void);\nvoid f(void) { }"}, []string{"2: f is not static, and no other file uses it"}},
		{"a variable for nobody", []string{"const uint8_t b[2] = {0};\nint32_t n = 1;"},
			[]string{"1: b is not static, and no other file uses it", "2: n is not static, and no other file uses it"}},
		{"another file uses them", []string{"void f(void);\nvoid f(void) { }\nint32_t n = 1;", "void f(void);\nextern int32_t n;"}, nil},
		{"another file has its own", []string{"void f(void);\nvoid f(void) { }", "static void f(void);\nstatic void f(void) { }"},
			[]string{"2: f is not static, and no other file uses it"}},
		{"used under another name", []string{"void hook(void *p) __asm__(\"vr_hook\");\nvoid vr_hook(void *p);\nvoid vr_hook(void *p) { }"}, nil},
		{"for C", []string{"void f(void) __asm__(\"kernel_main\"); /* exported */\nvoid f(void) { }"}, nil},
		{"for the sanitizer", []string{"const char *__asan_default_options(void);\nconst char *__asan_default_options(void) { return \"\"; }"}, nil},
		{"no prototype", []string{"void f(void) { }", "void f(void);"}, []string{"1: f has no prototype"}},
		{"defined twice", []string{"static int32_t n = 1;\nstatic int32_t n = 2;"}, []string{"2: n is defined twice"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := checkFiles(t, tt.files, 0, CheckDeclarations); !slices.Equal(got, tt.want) {
				t.Errorf("got  %q\nwant %q", got, tt.want)
			}
		})
	}
}

// TestCheckNames: SC-12 for the first of the files.
func TestCheckNames(t *testing.T) {
	tests := []struct {
		name  string
		files []string
		want  []string
	}{
		{"31 characters that differ at the end", []string{"static int32_t a234567890123456789012345678901;\nstatic int32_t a234567890123456789012345678902;"}, nil},
		{"32 characters that differ at the end", []string{"static int32_t a2345678901234567890123456789012;\nstatic int32_t a2345678901234567890123456789013;"},
			[]string{"2: a2345678901234567890123456789013 starts as a2345678901234567890123456789012"}},
		{"in another file", []string{"void a2345678901234567890123456789013(void);", "void a2345678901234567890123456789012(void);"},
			[]string{"1: a2345678901234567890123456789013 starts as a2345678901234567890123456789012"}},
		{"the name for the linker", []string{"void f(void) __asm__(\"a2345678901234567890123456789012\");\nvoid g(void) __asm__(\"a2345678901234567890123456789013\");"},
			[]string{"2: a2345678901234567890123456789013 starts as a2345678901234567890123456789012"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := checkFiles(t, tt.files, 0, CheckNames)
			slices.Sort(got)
			if got = slices.Compact(got); !slices.Equal(got, tt.want) {
				t.Errorf("got  %q\nwant %q", got, tt.want)
			}
		})
	}
}

// TestExcused: the lines that name an exception from a rule, and the numbers.
func TestExcused(t *testing.T) {
	list := &Exceptions{List: []Exception{{Number: 1, Rule: "SC-6"}, {Number: 2, Rule: "SC-8"}}}
	tokens, err := TokenizeC("a.c", []byte("a(); /* E-1 */\nb(); /* E-2 */\nc(); /* E-2 */ /* E-1 */\nd(); /* E-3 */\ne(); /* E-x */\nf(); /* no E-1 */\n"))
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		rule  string
		lines []int
	}{{"SC-6", []int{1, 3}}, {"SC-8", []int{2, 3}}, {"SC-7", nil}} {
		lines, numbers := list.Excused(tokens, tt.rule)
		var got []int
		for line := 1; line < 8; line++ {
			if lines[line] {
				got = append(got, line)
			}
		}
		if !slices.Equal(got, tt.lines) {
			t.Errorf("%s: the lines %v, want %v", tt.rule, got, tt.lines)
		}
		if len(numbers) != 2 || !numbers[1] || !numbers[2] {
			t.Errorf("%s: the numbers %v, want 1 and 2", tt.rule, numbers)
		}
	}
}
