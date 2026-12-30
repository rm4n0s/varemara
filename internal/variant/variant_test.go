package variant

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/rm4n0s/errors"
)

// TestRead reads the table of the repository, and tables that are wrong.
// covers: VR-3472
func TestRead(t *testing.T) {
	list, err := Read(filepath.Join("..", "..", filepath.FromSlash(File)))
	if err != nil {
		t.Fatal(err)
	}
	host := runtime.GOOS + "/" + runtime.GOARCH
	for _, want := range []Variant{{"native", Native, host}, {"gcc-sanitize", C, host}, {"native-windows", Native, "windows/amd64"}, {"native-riscv64", Native, "linux/riscv64"}, {"wasm", C, "wasip1/wasm32"}, {"clang-amd64", C, "darwin/amd64"}, {"native-libc-arm64", Native, "linux/arm64"}, {"android-static", C, "android/arm64"}} {
		if got, ok := Find(list, want.Name); !ok || got != want {
			t.Errorf("%s: %+v, %v", want.Name, got, ok)
		}
	}
	if v, ok := Find(list, "gcc-sanit"); ok {
		t.Errorf("found %+v", v)
	}
	for _, tt := range []struct{ name, text, tag string }{
		{"no header", "gcc\tc\tlinux/amd64\n", TagBadLine},
		{"no target", header + "\ngcc\tc\n", TagBadLine},
		{"a backend that is none", header + "\ngcc\tC\tlinux/amd64\n", TagBadLine},
		{"a target that is none", header + "\ngcc\tc\tlinux\n", TagBadLine},
		{"twice", header + "\ngcc\tc\tlinux/amd64\ngcc\tc\tlinux/arm64\n", TagTwice},
	} {
		file := filepath.Join(t.TempDir(), "variants.tsv")
		if err := os.WriteFile(file, []byte(tt.text), 0o644); err != nil {
			t.Fatal(err)
		}
		_, err := Read(file)
		wantTag(t, tt.name, err, tt.tag)
	}
	_, err = Read(filepath.Join(t.TempDir(), "none"))
	wantTag(t, "no file", err, TagReadFailed)
}

func wantTag(t *testing.T, name string, err error, tag string) {
	t.Helper()
	appErr, ok := errors.FromError(err)
	if !ok || !appErr.HasRoute("Read."+tag) {
		t.Errorf("%s: %v, want the route Read.%s", name, err, tag)
	}
}
