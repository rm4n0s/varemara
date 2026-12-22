package mod

import (
	"slices"
	"testing"
)

// covers: VR-0014
func TestIsVersion(t *testing.T) {
	for _, tt := range []struct {
		v  string
		ok bool
	}{
		{"v0.0.0", true}, {"v1.2.3", true}, {"v10.20.30", true}, {"v1.2.3-pre", true}, {"v1.2.3-pre.1", true}, {"v1.2.3-0.alpha-1", true},
		{"", false}, {"1.2.3", false}, {"v1", false}, {"v1.2", false}, {"v1.2.3.4", false}, {"v01.2.3", false}, {"v1.02.3", false},
		{"v1.2.03", false}, {"v1.2.3-", false}, {"v1.2.3-pre..1", false}, {"v1.2.3-01", false}, {"v1.2.3+build", false}, {"v1.2.3-pre+build", false},
		{"v1.2.3-pre_1", false}, {"V1.2.3", false}, {"v-1.2.3", false}, {"v1.2.x", false}, {" v1.2.3", false},
	} {
		if got := IsVersion(tt.v); got != tt.ok {
			t.Errorf("IsVersion(%q) = %v, want %v", tt.v, got, tt.ok)
		}
	}
}

func TestMajorPrerelease(t *testing.T) {
	for _, tt := range []struct{ v, major, pre string }{
		{"v2.1.0", "v2", ""}, {"v10.0.0-rc.1", "v10", "-rc.1"}, {"v0.1.2", "v0", ""}, {"nope", "", ""},
	} {
		if got := Major(tt.v); got != tt.major {
			t.Errorf("Major(%q) = %q, want %q", tt.v, got, tt.major)
		}
		if got := Prerelease(tt.v); got != tt.pre {
			t.Errorf("Prerelease(%q) = %q, want %q", tt.v, got, tt.pre)
		}
	}
}

// The order of the examples of the semantic versioning document, and of Go's tests of golang.org/x/mod/semver (the parts that hold for these versions).
// covers: VR-0015
func TestCompareVersions(t *testing.T) {
	// Each version is lower than the one after it.
	ascending := []string{
		"v0.0.0", "v0.0.1", "v0.1.0", "v0.1.1", "v1.0.0-alpha", "v1.0.0-alpha.1", "v1.0.0-alpha.beta", "v1.0.0-beta", "v1.0.0-beta.2",
		"v1.0.0-beta.11", "v1.0.0-rc.1", "v1.0.0", "v1.0.1", "v1.1.0", "v1.9.0", "v1.10.0", "v2.0.0", "v10.0.0",
	}
	for i, v := range ascending {
		for j, w := range ascending {
			want := 0
			switch {
			case i < j:
				want = -1
			case i > j:
				want = 1
			}
			if got := CompareVersions(v, w); got != want {
				t.Errorf("CompareVersions(%q, %q) = %d, want %d", v, w, got, want)
			}
		}
	}
	for _, tt := range []struct {
		v, w string
		want int
	}{
		{"x", "v1.0.0", -1}, {"v1.0.0", "x", 1}, {"x", "y", 0}, {"v1.2", "v1.2.0", -1}, {"", "v0.0.0", -1},
		{"v1.0.0-1", "v1.0.0-a", -1}, {"v1.0.0-9", "v1.0.0-10", -1}, {"v1.0.0-a", "v1.0.0-a.0", -1},
	} {
		if got := CompareVersions(tt.v, tt.w); got != tt.want {
			t.Errorf("CompareVersions(%q, %q) = %d, want %d", tt.v, tt.w, got, tt.want)
		}
	}
}

func TestSortVersions(t *testing.T) {
	list := []string{"v1.10.0", "v1.2.0", "v1.2.0-rc.1", "v2.0.0", "v1.2.0-beta", "bad", "v0.9.9"}
	SortVersions(list)
	want := []string{"bad", "v0.9.9", "v1.2.0-beta", "v1.2.0-rc.1", "v1.2.0", "v1.10.0", "v2.0.0"}
	if !slices.Equal(list, want) {
		t.Errorf("sorted: %v", list)
	}
}
