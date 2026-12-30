package build

import (
	"bytes"
	"maps"
	"slices"
	"strings"
	"testing"
)

// covers c: VR-3502
func TestProjectManifest(t *testing.T) {
	var first *Manifest
	var kept map[string][]byte
	cache := t.TempDir()
	for _, tc := range []struct {
		jobs  int
		cache string
	}{{1, ""}, {4, cache}, {2, cache}} {
		o := driveC(t, treeInputs(t))
		o.Jobs, o.Cache, o.Manifest = tc.jobs, tc.cache, true
		r := runDriver(t, o)
		m, err := r.Manifest(o, []string{"build", "."}, ManifestCompiler{})
		if err != nil {
			t.Fatal(err)
		}
		files := keptProject(t, o.Keep)
		if len(m.Generated) != len(files) || len(files["main/main.c"]) == 0 || len(files["support/base.h"]) == 0 {
			t.Fatalf("%d generated files, kept %d", len(m.Generated), len(files))
		}
		prev := ""
		for _, u := range m.Generated {
			b, ok := files[u.Path]
			if !ok || prev >= u.Path || u.SHA256 != hashOf(b) || strings.HasSuffix(u.Path, ".c") != (len(u.Flags) > 0) {
				t.Errorf("wrong unit after %q: %+v", prev, u)
			}
			prev = u.Path
		}
		if first == nil {
			first, kept = m, files
			continue
		}
		if !maps.EqualFunc(kept, files, bytes.Equal) {
			t.Error("different project after relocation")
		}
		a, err := first.Format()
		if err != nil {
			t.Fatal(err)
		}
		b, err := m.Format()
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(a, b) {
			t.Fatalf("different manifest: %v", first.Differences(m, true))
		}
		m.Generated = slices.Clone(m.Generated)
		m.Generated[0].Flags = []string{"-DCHANGED"}
		if changes := first.Differences(m, true); len(changes) != 1 || !strings.HasPrefix(changes[0], "differs: flags "+m.Generated[0].Path+": ") {
			t.Errorf("expected a flags change alone, got %v", changes)
		}
	}
}
