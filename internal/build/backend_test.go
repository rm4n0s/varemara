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
	native := runtime.GOOS+"/"+runtime.GOARCH == nativeTarget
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
	}
	for _, tt := range tests {
		if got := tt.opts.ChooseBackend(); got != tt.want {
			t.Errorf("%s: %s, want %s", tt.name, got, tt.want)
		}
	}
}
