package build

import (
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// TestParseTarget reads the names of -target.
// covers: VR-1375 VR-3292
func TestParseTarget(t *testing.T) {
	for _, name := range Targets() {
		got, err := ParseTarget(name)
		if err != nil {
			t.Fatal(err)
		}
		layer := LayerLibc
		switch name {
		case TargetFreestanding:
			layer = LayerFreestanding
		case TargetWasi, TargetPage:
			layer = LayerSys // the functions of the host
		}
		if got.String() != name || got.Layer != layer {
			t.Errorf("%s: %+v", name, got)
		}
	}
	host, err := ParseTarget("")
	if err != nil || host.String() != hostTarget() {
		t.Errorf("no target: %+v, %v", host, err)
	}
	for _, name := range []string{"plan9/mips", "linux", "arm64", "linux/arm64/x", "Linux/amd64", "windows/arm64"} {
		_, err := ParseTarget(name)
		meta := wantError(t, err, TagUnknownTarget, "ParseTarget.UnknownTarget")
		if list, _ := meta["targets"].(string); meta["target"] != name || !strings.HasPrefix(list, "linux/amd64, linux/arm64, android/arm64, ") {
			t.Errorf("%s: the metadata is %v", name, meta)
		}
	}
}

// TestTargetsThatAreNotBuilt: a target of the list that this version does not build for.
// covers: VR-3292
func TestTargetsThatAreNotBuilt(t *testing.T) {
	for _, tt := range []struct{ target, backend string }{
		{"android/amd64", BackendNative}, {TargetIOS, BackendNative}, {TargetWasi, BackendNative}, {TargetPage, BackendNative},
	} {
		_, err := Build(Options{Dir: "../../testdata/run/3.4-hello", Output: filepath.Join(t.TempDir(), "app"), Target: tt.target, Backend: tt.backend})
		if meta := wantError(t, err, TagNotImplemented, "Build.NotImplemented"); meta["target"] != tt.target {
			t.Errorf("%s: the metadata is %v", tt.target, meta)
		}
	}
}

// TestTargetLines has the lines of "varemara version -targets" on machines with other programs.
// covers: VR-3293
func TestTargetLines(t *testing.T) {
	const mac = `darwin/arm64: needs a Mac with Apple's clang
darwin/amd64: needs a Mac with Apple's clang
`
	noAndroid(t)
	const others = `android/arm64: native, needs the NDK (ANDROID_NDK_HOME) for C and libraries
android/amd64: needs the NDK (ANDROID_NDK_HOME)
` + mac + `ios/arm64: needs a Mac with Xcode
ios-simulator/arm64: needs a Mac with Xcode
`
	const noWindows = "windows/amd64: native, needs the gcc of MinGW-w64 (x86_64-w64-mingw32-gcc) for a build through C\n"
	tests := []struct {
		name  string
		there []string
		want  string
	}{
		{"every compiler", []string{"gcc", "clang", "aarch64-linux-gnu-gcc", "x86_64-linux-gnu-gcc", "wasm-ld", "x86_64-w64-mingw32-gcc"},
			"linux/amd64: native, through C (gcc, clang)\nlinux/arm64: native, through C (aarch64-linux-gnu-gcc with -cc, clang with -sysroot)\n" + others + "windows/amd64: native, through C (x86_64-w64-mingw32-gcc)\nwasip1/wasm32: through C (clang with wasm-ld)\njs/wasm32: through C (clang with wasm-ld)\nlinux/riscv64: native, through C (clang with -sysroot)\nfreestanding/amd64: native, through C (gcc, clang)\n"},
		{"clang alone", []string{"clang"},
			"linux/amd64: native, through C (clang)\nlinux/arm64: native, through C (clang with -sysroot)\n" + others + noWindows + "wasip1/wasm32: needs clang and wasm-ld\njs/wasm32: needs clang and wasm-ld\nlinux/riscv64: native, through C (clang with -sysroot)\nfreestanding/amd64: native, through C (clang)\n"},
		{"none", nil,
			"linux/amd64: native, needs a C compiler (gcc or clang) for a build through C\nlinux/arm64: native, needs clang, or a cross compiler (aarch64-linux-gnu-gcc) for a build through C\n" + others + noWindows + "wasip1/wasm32: needs clang and wasm-ld\njs/wasm32: needs clang and wasm-ld\nlinux/riscv64: native, needs clang, or a cross compiler (riscv64-linux-gnu-gcc) for a build through C\nfreestanding/amd64: native, needs a C compiler (gcc or clang) for a build through C\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if runtime.GOOS == "darwin" && len(tt.there) > 0 { // whose clang builds for both processors
				found := "clang"
				if slices.Contains(tt.there, "gcc") {
					found = "gcc, clang"
				}
				tt.want = strings.ReplaceAll(tt.want, mac, "darwin/arm64: through C ("+found+")\ndarwin/amd64: through C ("+found+")\n")
			}
			if hostTarget() != nativeTarget {
				amd := "needs clang, or a cross compiler (x86_64-linux-gnu-gcc) for a build through C"
				if slices.Contains(tt.there, "x86_64-linux-gnu-gcc") {
					amd = "through C (x86_64-linux-gnu-gcc with -cc, clang with -sysroot)"
				} else if slices.Contains(tt.there, "clang") {
					amd = "through C (clang with -sysroot)"
				}
				_, others, _ := strings.Cut(tt.want, "\n")
				tt.want = "linux/amd64: native, " + amd + "\n" + others
			}
			tt.want = strings.Replace(tt.want, "darwin/arm64: ", "darwin/arm64: native, ", 1)
			lines := TargetLines(lookIn(tt.there...))
			if got := strings.Join(lines, "\n") + "\n"; got != tt.want {
				t.Errorf("the lines are\n%swant\n%s", got, tt.want)
			}
		})
	}
	t.Setenv(NDKVariable, fakeNDK(t, t.TempDir(), "28"))
	if lines := TargetLines(lookIn()); lines[2] != "android/arm64: native, through C (clang of the NDK)" || lines[3] != "android/amd64: through C (clang of the NDK)" {
		t.Errorf("with the NDK the lines are %q", lines[2:4])
	}
}
