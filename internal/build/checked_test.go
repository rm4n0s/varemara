package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/lower"
)

// TestChecked: a build in the checked mode leaves the lowered form with -keep and
// nothing without it, does not touch the cache, neither to write nor to read,
// and fails with its tag where the file cannot be made (SPEC §22.4).
// covers: VR-1399 VR-1970 VR-1973 VR-3156
func TestChecked(t *testing.T) {
	nativeOnly(t)
	const dir = "../../testdata/run/3.4-hello"
	work := t.TempDir()
	temp := filepath.Join(work, "temp")
	if err := os.Mkdir(temp, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TMPDIR", temp)
	output, cache, keep := filepath.Join(work, "hello"), filepath.Join(work, "cache"), filepath.Join(work, "kept")
	checked := Options{Dir: dir, Output: output, Backend: BackendNative, Cache: cache, Checked: true, Debug: true}
	if _, err := Build(checked); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{cache, output + loweredSuffix} {
		if _, err := os.Stat(name); !os.IsNotExist(err) {
			t.Errorf("a build in the checked mode left %s (%v)", name, err)
		}
	}
	if left, err := os.ReadDir(temp); err != nil || len(left) > 0 {
		t.Errorf("the directory for temporary files has %v (%v)", left, err)
	}
	// The cache has the program of a build without the mode: it is not taken.
	plain := checked
	plain.Checked = false
	if _, err := Build(plain); err != nil {
		t.Fatal(err)
	}
	if res, err := Build(checked); err != nil || res.Cached {
		t.Errorf("the checked mode took the program from the cache (%v)", err)
	}
	checked.Keep = keep
	if _, err := Build(checked); err != nil {
		t.Fatal(err)
	}
	text, err := os.ReadFile(filepath.Join(keep, "hello.low"))
	if err != nil || !strings.HasPrefix(string(text), "varemara lowered 1\n") {
		t.Errorf("the lowered form that was kept starts with %.40q (%v)", text, err)
	}

	// What a backend gets is what the file has: here nothing stays in it.
	null := filepath.Join(work, "null")
	if err := os.Mkdir(null, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(os.DevNull, filepath.Join(null, "hello.low")); err != nil {
		t.Fatal(err)
	}
	checked.Keep = null
	_, err = Build(checked)
	wantError(t, err, lower.TagLoweredVersion, "Build->throughFile->ReadFile.LoweredVersion")

	// A directory has the name of the file, and a file that of the directory.
	if err := os.MkdirAll(filepath.Join(work, "other", "hello.low"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{filepath.Join(work, "other"), filepath.Join(output, "kept")} {
		checked.Keep = bad
		_, err := Build(checked)
		wantError(t, err, TagLoweredFileFailed, "Build->throughFile.LoweredFileFailed")
	}
}

// TestCheckedOptions: what the checked mode decides itself.
// covers: VR-1965 VR-1970 VR-1971
func TestCheckedOptions(t *testing.T) {
	for _, backend := range []string{BackendNative, BackendC} {
		o := Options{Backend: backend, Checked: true, Debug: true, Cache: "cache"}
		o.checkedOptions()
		if !o.NoSIMD || o.Debug || o.Cache != "" || o.StrictC != (backend == BackendC) {
			t.Errorf("%s: %+v", backend, o)
		}
	}
	o := Options{Backend: BackendC, Debug: true, Cache: "cache"}
	if o.checkedOptions(); o.NoSIMD || !o.Debug || o.Cache == "" || o.StrictC {
		t.Errorf("without the mode: %+v", o)
	}
}
