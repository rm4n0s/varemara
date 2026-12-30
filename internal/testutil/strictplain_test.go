package testutil

import (
	"slices"
	"testing"
)

// TestCheckPlain: SC-1 and SC-8 for a file.
func TestCheckPlain(t *testing.T) {
	alone := func(check func([]CToken) []Finding) func([]CFile, int) []Finding {
		return func(files []CFile, i int) []Finding { return check(files[i].Tokens) }
	}
	plain, lines := alone(CheckPlain), alone(CheckPreprocessor)
	tests := []struct {
		name  string
		check func([]CFile, int) []Finding
		src   string
		want  []string
	}{
		{"SC-1: right", plain, "#include <stdint.h>\nstatic _Noreturn void f(void);\n_Static_assert(sizeof(_Atomic(int32_t)) == 4, \"__builtin_trap\");\nint32_t *__errno_location(void);", nil},
		{"SC-1: an attribute", plain, "struct __attribute__((packed)) a {\nint32_t b;\n};", []string{"1: __attribute__ is no word of C11"}},
		{"SC-1: a builtin", plain, "static void f(void) {\n__builtin_trap();\n}", []string{"2: __builtin_trap is no word of C11"}},
		{"SC-1: a type", plain, "static __int128 a = 0;\nstatic typeof(a) b = 0;", []string{"1: __int128 is no word of C11", "2: typeof is no word of C11"}},
		{"SC-1: another name for the linker", plain, "int32_t f(int32_t x) __asm__(\"f$2\");", []string{"1: __asm__ is no word of C11"}},
		{"SC-1: assembly", plain, "static void f(void) {\nasm(\"hlt\");\n__asm__(\"hlt\");\n}", []string{"2: asm is no word of C11", "3: __asm__ is no word of C11"}},
		{"SC-1: a pragma", plain, "#pragma GCC diagnostic ignored \"-Wall\"\nstatic int32_t a = 1;", []string{"1: #pragma GCC diagnostic ignored \"-Wall\""}},
		{"SC-1: a function that returns twice", plain, "\nint32_t _setjmp(void *p);", []string{"2: _setjmp returns twice"}},

		{"SC-8: right", lines, "#include <stdatomic.h>\n#line 4 \"a.vare\"\n#line 5\nint32_t a;", nil},
		{"SC-8: another header", lines, "#include <stdint.h>\n#include <math.h>\n#include \"stdint.h\"", []string{"2: #include <math.h>", "3: #include \"stdint.h\""}},
		{"SC-8: a macro and a question", lines, "#define A 1\n#if A\nint32_t a;\n#endif", []string{"1: #define A 1", "2: #if A", "4: #endif"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := checkFiles(t, []string{tt.src}, 0, tt.check); !slices.Equal(got, tt.want) {
				t.Errorf("got  %q\nwant %q", got, tt.want)
			}
		})
	}
}

// TestCheckLibrary: SC-11 for the first of the files.
func TestCheckLibrary(t *testing.T) {
	hosted := Library{Hosted: map[string]bool{"write": true, "pthread_attr_init": true}, Own: map[string]bool{"cos": true}}
	tests := []struct {
		name  string
		lib   Library
		files []string
		want  []string
	}{
		{"listed, its own, and of the library", hosted, []string{"int64_t write(int32_t fd);\ndouble cos(double x);\nvoid vr_thread_start(void);\nvoid __asan_poison(void);"}, nil},
		{"not listed", hosted, []string{"\nint32_t read(int32_t fd);"}, []string{"2: read is a function that nothing lists"}},
		{"defined in the file", hosted, []string{"static void read(void);\nstatic void read(void) { }"}, nil},
		{"defined in the other file", hosted, []string{"void read(void);", "void read(void);\nvoid read(void) { }"}, nil},
		{"of a header", hosted, []string{"static void f(void) {\n(void)pthread_attr_init(NULL);\n(void)pthread_attr_destroy(NULL);\n}"}, []string{"3: pthread_attr_destroy is a function that nothing lists"}},
		{"freestanding", Library{}, []string{"int64_t write(int32_t fd);\nvoid vr_os_panic(void);"}, []string{"1: write is a function that nothing lists"}},
		{"an object is no function", Library{}, []string{"extern const double M_PI;"}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := checkFiles(t, tt.files, 0, func(files []CFile, i int) []Finding { return CheckLibrary(files, i, tt.lib) })
			if !slices.Equal(got, tt.want) {
				t.Errorf("got  %q\nwant %q", got, tt.want)
			}
		})
	}
}
