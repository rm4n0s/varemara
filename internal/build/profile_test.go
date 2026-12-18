package build

import (
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/lower"
)

// TestProfilesFlag: only a program that reaches runtime.ProfileStart is built
// with the frame pointer by the C compiler (step 43.4, SPEC §25.6): the walk of
// the handler of the profile needs it, and every other program has the flags
// that it had.
func TestProfilesFlag(t *testing.T) {
	plain := &lower.Program{Funcs: []*lower.Func{{Symbol: "main_main"}, {Symbol: lower.RuntimePath + "_rt0"}}}
	if profiles(plain) {
		t.Error("a program that does not reach ProfileStart is built with the frame pointer")
	}
	profiling := &lower.Program{Funcs: append(slices.Clone(plain.Funcs), &lower.Func{Symbol: lower.RuntimePath + "_ProfileStart"})}
	if !profiles(profiling) {
		t.Error("a program that reaches ProfileStart is built without the frame pointer")
	}
	if framePointerFlag != "-fno-omit-frame-pointer" {
		t.Errorf("the flag is %q", framePointerFlag)
	}
	for _, mode := range []string{ModePlain, ModeRelease} {
		if slices.Contains(CCFlags("gcc", mode), framePointerFlag) {
			t.Errorf("the flags of a plain build in the mode %s have the frame pointer", mode)
		}
	}
}

// TestCacheCPUProfile: the program of a test that can write a CPU profile is
// another program than the one of the same tests without it; the key of every
// other build is what it was.
func TestCacheCPUProfile(t *testing.T) {
	const id = "id"
	test, profile := Options{Test: true}, Options{Test: true}
	profile.Loader.Profile = true
	if entryName(test, "app", id) == entryName(profile, "app", id) {
		t.Error("the test with the profile has the entry of the test without it")
	}
	// The flag is for the program of a test: nothing else changes with it.
	build, buildProfile := Options{}, Options{}
	buildProfile.Loader.Profile = true
	if entryName(build, "app", id) != entryName(buildProfile, "app", id) {
		t.Error("a build that is no test has another entry with Loader.Profile")
	}
}

// TestTestMainProfile: the package main of a test program has the functions that
// start and stop the profile, and gives them to testing, only when it is asked
// to (Config.Profile); and it is the same text as before otherwise.
func TestTestMainProfile(t *testing.T) {
	none, one := testNames{}, testNames{tests: []string{"TestA"}}
	for _, tt := range []struct {
		name         string
		inside       testNames
		withProfile  bool
		wantStart    bool
		wantImported []string
	}{
		{"no tests, without", none, false, false, nil},
		{"no tests, with", none, true, true, []string{`profos "os"`, `profpprof "runtime/pprof"`}},
		{"tests, without", one, false, false, nil},
		{"tests, with", one, true, true, []string{`profos "os"`, `profpprof "runtime/pprof"`}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			text := string(testMain("pkg", tt.inside, testNames{}, false, tt.withProfile))
			if got := strings.Contains(text, "testing.SetCPUProfile(startCPUProfile, stopCPUProfile)"); got != tt.wantStart {
				t.Errorf("calls SetCPUProfile: %v, want %v\n%s", got, tt.wantStart, text)
			}
			if got := strings.Contains(text, "func startCPUProfile(path string) string"); got != tt.wantStart {
				t.Errorf("defines startCPUProfile: %v, want %v", got, tt.wantStart)
			}
			for _, want := range tt.wantImported {
				if !strings.Contains(text, want) {
					t.Errorf("does not import %s\n%s", want, text)
				}
			}
			if !tt.wantStart && (strings.Contains(text, "pprof") || strings.Contains(text, "profos")) {
				t.Errorf("a program without the profile mentions it:\n%s", text)
			}
		})
	}
}
