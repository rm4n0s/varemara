package build

import (
	"runtime"
	"testing"
)

// TestChooseBackend: the backend of a build without -backend. -strict-c asks
// for the C that the C backend writes (SPEC §22.11), as the flags of the C
// compiler do; a -backend that is named is kept (the command refuses
// -strict-c with the native one).
// covers: VR-1377 VR-1400
func TestChooseBackend(t *testing.T) {
	machine := runtime.GOOS + "/" + runtime.GOARCH
	native := machine == nativeTarget || machine == macTarget
	host := BackendC
	if native {
		host = BackendNative
	}
	tests := []struct {
		name string
		opts Options
		want string
	}{
		{"nothing", Options{}, host},
		{"-release", Options{Release: true}, BackendC},
		{"-sanitize", Options{Sanitize: true}, BackendC},
		{"-strict-c", Options{StrictC: true}, BackendC},
		{"-strict-c with -backend c", Options{StrictC: true, Backend: BackendC}, BackendC},
		{"-backend native", Options{Backend: BackendNative}, BackendNative},
		{"Apple silicon", Options{Target: macTarget}, BackendNative},
		{"Apple silicon with -checked", Options{Target: macTarget, Checked: true}, BackendNative},
		{"Apple silicon release", Options{Target: macTarget, Release: true}, BackendC},
		{"Apple silicon clang", Options{Target: macTarget, CC: "clang"}, BackendC},
		{"Apple silicon strict", Options{Target: macTarget, StrictC: true}, BackendC},
		{"Apple silicon address sanitizer", Options{Target: macTarget, Sanitize: true}, BackendC},
		{"Apple silicon thread sanitizer", Options{Target: macTarget, Threads: true}, BackendC},
		{"Apple silicon C", Options{Target: macTarget, Backend: BackendC}, BackendC},
		{"Intel Mac", Options{Target: "darwin/amd64"}, BackendC},
		{"Windows", Options{Target: windowsTarget}, BackendNative},
		{"Windows with -checked", Options{Target: windowsTarget, Checked: true}, BackendNative},
		{"Windows with -release", Options{Target: windowsTarget, Release: true}, BackendC},
		{"Windows with -cc", Options{Target: windowsTarget, CC: "clang"}, BackendC},
		{"Windows with -backend c", Options{Target: windowsTarget, Backend: BackendC}, BackendC},
		{"arm64", Options{Target: crossTarget}, BackendC},
		{"freestanding", Options{Target: TargetFreestanding}, BackendNative},
	}
	for _, tt := range tests {
		if got := tt.opts.ChooseBackend(); got != tt.want {
			t.Errorf("%s: %s, want %s", tt.name, got, tt.want)
		}
	}
}
