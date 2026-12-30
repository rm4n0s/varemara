package build

import (
	"context"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/rm4n0s/errors"
)

const (
	// TargetIOS builds for an iPhone or iPad.
	TargetIOS = "ios/arm64"
	// TargetSimulator builds for the iOS simulator on Apple silicon.
	TargetSimulator = "ios-simulator/arm64"
	oldestIOS       = 15
	// TagNoXcode means Xcode does not provide the requested tool or SDK.
	TagNoXcode = "NoXcode"
)

func (t Target) ios() bool { return t.System == "ios" || t.System == "ios-simulator" }

func (t Target) sdk() string {
	if t.System == "ios-simulator" {
		return "iphonesimulator"
	}
	return "iphoneos"
}

// iosCompiler resolves both paths in the same Xcode installation. A macOS
// sysroot inherited from the shell must never select the host headers.
func iosCompiler(ctx context.Context, target Target, look func(string) (string, error)) (Compiler, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	sdk := target.sdk()
	xcrun, err := look("xcrun")
	if err != nil {
		return Compiler{}, errors.NewErrf(TagNoXcode, "install Xcode with the %s SDK: %w", sdk, err)
	}
	var paths []string
	for _, query := range [][]string{{"--find", "clang"}, {"--show-sdk-path"}} {
		args := append([]string{"--sdk", sdk}, query...)
		out, err := exec.CommandContext(ctx, xcrun, args...).Output()
		if err != nil {
			return Compiler{}, errors.NewErrf(TagNoXcode, "Xcode needs the %s SDK and clang: %w", sdk, err)
		}
		path := strings.TrimSpace(string(out))
		if path == "" {
			return Compiler{}, errors.New(TagNoXcode, "Xcode returned no path", "sdk", sdk, "query", query)
		}
		paths = append(paths, path)
	}
	return Compiler{Path: paths[0], Args: []string{"-isysroot", paths[1]}}, nil
}

// The order in simctl's text list is the order in Xcode. Use an existing
// booted iPhone first. Address it by ID if booted would be ambiguous.
var iphoneLine = regexp.MustCompile(`(?m)^\s*iPhone[^\n]*?\(([0-9A-Fa-f-]{36})\) \((Booted|Shutdown|Booting)\)`)

func iphone(list string) (id, state string) {
	for _, match := range iphoneLine.FindAllStringSubmatch(list, -1) {
		if match[2] == "Booted" {
			return match[1], match[2]
		}
		if id == "" || state == "Shutdown" && match[2] == "Booting" {
			id, state = match[1], match[2]
		}
	}
	return id, state
}

const noSimulator = "Xcode needs an available iPhone simulator: xcrun simctl boot <iPhone-UDID>"

func (o *Options) simulator(look func(string) (string, error)) (Runner, error) {
	path, err := look("xcrun")
	if err != nil {
		return Runner{}, errors.NewErrf(TagNoRunner, "%s: %w", noSimulator, err)
	}
	ctx, cancel := context.WithTimeout(o.context(), 3*time.Minute)
	defer cancel()
	list, err := exec.CommandContext(ctx, path, "simctl", "list", "devices", "available").Output()
	if err != nil {
		return Runner{}, errors.NewErrf(TagNoRunner, "%s: %w", noSimulator, err)
	}
	id, state := iphone(string(list))
	if id == "" {
		return Runner{}, errors.New(TagNoRunner, noSimulator)
	}
	if state == "Shutdown" {
		if out, err := exec.CommandContext(ctx, path, "simctl", "boot", id).CombinedOutput(); err != nil {
			// A concurrent test may already have started this device.
			if !strings.Contains(string(out), "current state: Booted") {
				return Runner{}, errors.NewErrf(TagNoRunner, "%s: %w", noSimulator, err).SetMetadata("output", string(out))
			}
		}
	}
	if out, err := exec.CommandContext(ctx, path, "simctl", "bootstatus", id).CombinedOutput(); err != nil {
		return Runner{}, errors.NewErrf(TagNoRunner, "%s: %w", noSimulator, err).SetMetadata("output", string(out))
	}
	if state == "Booted" && strings.Count(string(list), "(Booted)") == 1 {
		id = "booted"
	}
	return Runner{Command: []string{path, "simctl", "spawn", id}, simulator: true}, nil
}

// ChildEnv passes the runtime and test variables through simctl. Keep
// simulator defaults for HOME, TMPDIR and the dynamic loader.
func (r Runner) ChildEnv(env []string) []string {
	if !r.simulator {
		return env
	}
	if env == nil {
		env = os.Environ()
	}
	child := slices.Clone(env)
	for _, entry := range env {
		name, _, _ := strings.Cut(entry, "=")
		switch name {
		case "VAREMARA", "VAREMARA_STD", "VAREMARA_RECORD", "VAREMARA_MOD_TEST_ROOT",
			"VAREMARA_FUZZ_WORKER", "VAREMARA_COVER_FILE", "VAREMARA_PRINT_FD", "VAREMARA_TEST_STACK", "TZ", "ZONEINFO":
			child = append(child, "SIMCTL_CHILD_"+entry)
		}
	}
	return child
}
