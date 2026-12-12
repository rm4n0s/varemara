package cpu

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"
)

// TestParse checks the lists of //vare:cpu and -cpu.
func TestParse(t *testing.T) {
	tests := []struct {
		list    string
		want    Features
		unknown []string
	}{
		{"avx2", AVX2, nil},
		{"sse4.1,sse4.2 , ssse3", SSE41 | SSE42 | SSSE3, nil},
		{"avx,bmi2,aes,pclmul,sha,pmull,sha2", AVX | BMI2 | AES | PCLMUL | SHA | PMULL | SHA2, nil},
		{"avx2,neon,fma", AVX2, []string{"neon", "fma"}},
		{"", 0, []string{""}},
		{"avx2,", AVX2, []string{""}},
		{"AVX2", 0, []string{"AVX2"}},
	}
	for _, tt := range tests {
		if got, unknown := Parse(tt.list); got != tt.want || !slices.Equal(unknown, tt.unknown) {
			t.Errorf("Parse(%q) = %v, %q, want %v, %q", tt.list, got, unknown, tt.want, tt.unknown)
		}
	}
	const all = "ssse3, sse4.1, sse4.2, avx, avx2, bmi2, aes, pclmul, sha, pmull, sha2"
	if got := Known(); got != all {
		t.Errorf("Known() = %q, want %q", got, all)
	}
}

// TestSets checks what comes with a feature, and which processors have it.
func TestSets(t *testing.T) {
	if got, want := AVX2.All(), SSSE3|SSE41|SSE42|AVX|AVX2; got != want {
		t.Errorf("AVX2.All() = %v, want %v", got, want)
	}
	if got := AES.All(); got != AES {
		t.Errorf("AES.All() = %v", got)
	}
	all := ^Features(0)
	if got, want := all.On("amd64"), SSSE3|SSE41|SSE42|AVX|AVX2|BMI2|AES|PCLMUL|SHA; got != want {
		t.Errorf("On(amd64) = %v, want %v", got, want)
	}
	if got, want := all.On("arm64"), AES|NEON|PMULL|SHA2; got != want {
		t.Errorf("On(arm64) = %v, want %v", got, want)
	}
	if got := all.On("riscv64"); got != 0 {
		t.Errorf("On(riscv64) = %v", got)
	}
	if !AVX2.All().Has(AVX|SSSE3) || AVX.Has(AVX|AVX2) {
		t.Error("Has does not ask for every feature")
	}
}

// TestHost checks how the features of the machine are read.
func TestHost(t *testing.T) {
	write := func(text string) string {
		name := filepath.Join(t.TempDir(), "cpuinfo")
		if err := os.WriteFile(name, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		return name
	}
	tests := []struct {
		name, text, arch string
		want             Features
	}{
		{"x86-64", "processor\t: 0\nflags\t\t: fpu sse2 ssse3 sse4_1 sse4_2 avx avx2 aes pclmulqdq sha_ni bmi2\n\nprocessor\t: 1\nflags\t\t:\n",
			"amd64", (^Features(0)).On("amd64")},
		{"an older one", "flags : fpu sse2 ssse3\n", "amd64", SSSE3},
		{"arm64", "processor\t: 0\nFeatures\t: fp asimd evtstrm aes pmull sha1 sha2 crc32\n", "arm64", NEON | AES | PMULL | SHA2},
		{"nothing", "", "amd64", 0},
	}
	for _, tt := range tests {
		got, err := host(write(tt.text), tt.arch)
		if err != nil || got != tt.want {
			t.Errorf("%s: %v, %v, want %v", tt.name, got, err, tt.want)
		}
	}

	_, err := host(filepath.Join(t.TempDir(), "none"), "amd64")
	if appErr, ok := errors.FromError(err); !ok || appErr.Route() != "host."+TagHostUnknown {
		t.Errorf("without the file: %v, want the route host.%s", err, TagHostUnknown)
	}
	if runtime.GOOS == "linux" {
		if _, err := Host(); err != nil {
			t.Error(err)
		}
	}
}

// TestLibrary compares the constants of the package cpu of the library with
// the bits here: the compiler and a program speak of the same features.
func TestLibrary(t *testing.T) {
	text, err := os.ReadFile("../../std/cpu/cpu.vare")
	if err != nil {
		t.Fatal(err)
	}
	_, list, _ := strings.Cut(string(text), "const (\n")
	list, _, _ = strings.Cut(list, "\n)")
	var names []string
	for _, m := range regexp.MustCompile(`(?m)^\t([A-Z][A-Z0-9]*)`).FindAllStringSubmatch(list, -1) {
		names = append(names, m[1])
	}
	if len(names) != len(table) {
		t.Fatalf("the library has %d features, want %d: %v", len(names), len(table), names)
	}
	for i, name := range names {
		want := strings.ToUpper(strings.ReplaceAll(table[i].name, ".", ""))
		if want == "" {
			want = "NEON"
		}
		if name != want {
			t.Errorf("the bit %d is %s in the library and %s here", i, name, want)
		}
	}
}
