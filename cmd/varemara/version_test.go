package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"regexp"
	"runtime"
	"runtime/debug"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/std"
)

// TestVersionVerbose: what "varemara version -v" says of a compiler that was not
// built by scripts/build.sh, which the program of this test is.
// (internal/e2e.TestBuildScript has one that was.)
// covers: VR-1364 VR-3268
func TestVersionVerbose(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"version", "-v"}, &stdout, &stderr); code != exitOK || stderr.Len() > 0 {
		t.Fatalf("exit code %d, stderr %q", code, stderr.String())
	}
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(self)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(content)
	library, err := std.Hash(std.FS)
	if err != nil {
		t.Fatal(err)
	}
	machine := runtime.GOOS + "/" + runtime.GOARCH
	want := regexp.MustCompile(`^varemara ` + regexp.QuoteMeta(version) + `
commit: unknown \(not built by scripts/build\.sh\)
built with: ` + regexp.QuoteMeta(runtime.Version()+" "+machine) + `(, \S+)*
this file: sha256 ` + hex.EncodeToString(sum[:]) + `
library: sha256 ` + library + ` \(std, inside the compiler\)
backends and their targets:
  native: ` + wantNativeTargets() + `
  c \(through gcc or clang\): ` + machine + `, freestanding/amd64
$`)
	if !want.MatchString(stdout.String()) {
		t.Errorf("version -v says\n%s\nwant\n%s", stdout.String(), want)
	}
}

// TestVersionUsage: the command has one flag and takes no argument.
func TestVersionUsage(t *testing.T) {
	for _, args := range [][]string{{"version", "-x"}, {"version", "v"}, {"version", "-v", "-v"}} {
		_, err := dispatch(args, failingWriter{}, failingWriter{})
		appErr, ok := errors.FromError(err)
		if !ok {
			t.Fatalf("%v: expected *errors.Error, got %T: %v", args, err, err)
		}
		if !appErr.HasRoute("dispatch->cmdVersion.VersionUsage") {
			t.Errorf("%v: unexpected failure path: %s", args, appErr.Route())
		}
	}
}

// TestStamp: the two lines of "version -v" that come from how the compiler was
// built.
// covers: VR-3268
func TestStamp(t *testing.T) {
	info := func(settings ...debug.BuildSetting) *debug.BuildInfo {
		return &debug.BuildInfo{GoVersion: "go1.27.3", Settings: append([]debug.BuildSetting{{Key: "-buildmode", Value: "exe"}, {Key: "-compiler", Value: "gc"}}, settings...)}
	}
	script := []debug.BuildSetting{{Key: "-trimpath", Value: "true"}, {Key: "CGO_ENABLED", Value: "0"}, {Key: "GOARCH", Value: "arm64"}, {Key: "GOOS", Value: "linux"}, {Key: "GOARM64", Value: "v8.0"}}
	tests := []struct {
		name            string
		stamp           stamp
		commit, builder string
	}{
		{"the script", stamp{"scripts/build.sh", "3f2c", "no", info(script...)}, "3f2c (no changes)", "go1.27.3 linux/arm64, -trimpath, CGO_ENABLED=0"},
		{"the script, with a changed file", stamp{"scripts/build.sh", "3f2c", "yes", info(script...)}, "3f2c (with changes)", "go1.27.3 linux/arm64, -trimpath, CGO_ENABLED=0"},
		{"the script, without a repository", stamp{"scripts/build.sh", "", "", info(script...)}, "unknown (not built in a git repository)", "go1.27.3 linux/arm64, -trimpath, CGO_ENABLED=0"},
		{"the script, with flags for the compiler of Go", stamp{"scripts/build.sh", "3f2c", "no", info(append([]debug.BuildSetting{{Key: "-gcflags", Value: "all=-N -l"}}, script...)...)}, "3f2c (no changes)", "go1.27.3 linux/arm64, -trimpath, -gcflags=all=-N -l, CGO_ENABLED=0"},
		{"go build", stamp{"", "3f2c", "no", info(debug.BuildSetting{Key: "CGO_ENABLED", Value: "1"}, debug.BuildSetting{Key: "CGO_CFLAGS", Value: ""}, debug.BuildSetting{Key: "GOARCH", Value: "amd64"}, debug.BuildSetting{Key: "GOOS", Value: "linux"}, debug.BuildSetting{Key: "GOAMD64", Value: "v3"}, debug.BuildSetting{Key: "vcs.modified", Value: "true"})}, "unknown (not built by scripts/build.sh)", "go1.27.3 linux/amd64, CGO_ENABLED=1, GOAMD64=v3"},
		{"no information", stamp{}, "unknown (not built by scripts/build.sh)", runtime.Version() + " " + runtime.GOOS + "/" + runtime.GOARCH},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.stamp.revision(); got != tt.commit {
				t.Errorf("commit: %q, want %q", got, tt.commit)
			}
			if got := tt.stamp.toolchain(); got != tt.builder {
				t.Errorf("built with: %q, want %q", got, tt.builder)
			}
		})
	}
}

func wantNativeTargets() string {
	mac := ""
	if runtime.GOOS == "darwin" {
		mac = "darwin/arm64, "
	}
	return "linux/amd64, linux/arm64, " + mac + "windows/amd64, linux/riscv64, freestanding/amd64"
}
