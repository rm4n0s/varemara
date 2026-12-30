package build

import (
	"slices"
	"testing"
)

// TestAndroidSharedFlags checks the linker arguments even on a host without the NDK.
// A comma in the basename must stay part of the soname.
// covers c: VR-3469
func TestAndroidSharedFlags(t *testing.T) {
	for _, tc := range []struct {
		target string
		want   []string
	}{
		{"android/arm64", []string{"-soname", "libx,y.so", "-z", "max-page-size=16384", "--as-needed"}},
		{"android/amd64", []string{"-soname", "libx,y.so", "-z", "max-page-size=16384", "--as-needed"}},
		{"linux/arm64", nil},
	} {
		got := sharedFlags(targetOf(tc.target, ""), "map,file", "out/libx,y.so")
		want := []string{"-shared", "-Xlinker", "--version-script=map,file"}
		for _, arg := range tc.want {
			want = append(want, "-Xlinker", arg)
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: linker flags %q, want %q", tc.target, got, want)
		}
	}
}
