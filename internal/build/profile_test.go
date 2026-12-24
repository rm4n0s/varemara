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
		withProfile  profileKind
		wantStart    bool
		wantImported []string
	}{
		{"no tests, without", none, 0, false, nil},
		{"no tests, with", none, profileCPU, true, []string{`profos "os"`, `profpprof "runtime/pprof"`}},
		{"tests, without", one, 0, false, nil},
		{"tests, with", one, profileCPU, true, []string{`profos "os"`, `profpprof "runtime/pprof"`}},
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

// TestCacheMemProfile: the program of a test that can write a memory profile is
// another program than the one without it and than the one with the CPU profile
// (step 43.5); the key of every other build is what it was.
func TestCacheMemProfile(t *testing.T) {
	const id = "id"
	plain, cpu, memory, both := Options{Test: true}, Options{Test: true}, Options{Test: true}, Options{Test: true}
	cpu.Loader.Profile = true
	memory.Loader.MemProfile = true
	both.Loader.Profile, both.Loader.MemProfile = true, true
	seen := map[string]string{}
	for name, opts := range map[string]Options{"plain": plain, "cpu": cpu, "mem": memory, "both": both} {
		key := entryName(opts, "app", id)
		if other, ok := seen[key]; ok {
			t.Errorf("%s and %s have the entry %s", name, other, key)
		}
		seen[key] = name
	}
	build, buildMem := Options{}, Options{}
	buildMem.Loader.MemProfile = true
	if entryName(build, "app", id) != entryName(buildMem, "app", id) {
		t.Error("a build that is no test has another entry with Loader.MemProfile")
	}
}

// TestTestMainMemProfile: the package main of a test program gives testing the
// function that writes the memory profile only when it is asked to, and has the
// functions of the CPU profile only for the CPU profile: a program that writes the memory that the tests left does not start a timer.
// covers: VR-2404 VR-2408
func TestTestMainMemProfile(t *testing.T) {
	one := testNames{tests: []string{"TestA"}}
	for _, tt := range []struct {
		name         string
		inside       testNames
		kind         profileKind
		cpu, mem     bool
		wantImported bool
	}{
		{"none", one, 0, false, false, false},
		{"cpu", one, profileCPU, true, false, true},
		{"mem", one, profileMem, false, true, true},
		{"both", one, profileCPU | profileMem, true, true, true},
		{"mem, no tests", testNames{}, profileMem, false, true, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			text := string(testMain("pkg", tt.inside, testNames{}, false, tt.kind))
			if got := strings.Contains(text, "testing.SetCPUProfile(") || strings.Contains(text, "StartCPUProfile"); got != tt.cpu {
				t.Errorf("has the CPU profile: %v, want %v\n%s", got, tt.cpu, text)
			}
			if got := strings.Contains(text, "testing.SetMemProfile(writeMemProfile)") && strings.Contains(text, "func writeMemProfile(path string, blocks []testing.HeapBlock) string"); got != tt.mem {
				t.Errorf("has the memory profile: %v, want %v\n%s", got, tt.mem, text)
			}
			if got := strings.Contains(text, `profpprof "runtime/pprof"`) && strings.Contains(text, `profos "os"`); got != tt.wantImported {
				t.Errorf("imports the packages: %v, want %v\n%s", got, tt.wantImported, text)
			}
		})
	}
}

// TestProfileKinds: Config says which profiles a program has, and only when the
// packages that write them were loaded.
func TestProfileKinds(t *testing.T) {
	for _, tt := range []struct {
		cfg    Config
		loaded bool
		want   profileKind
	}{
		{Config{}, true, 0},
		{Config{Profile: true}, true, profileCPU},
		{Config{MemProfile: true}, true, profileMem},
		{Config{Profile: true, MemProfile: true}, true, profileCPU | profileMem},
		{Config{Profile: true, MemProfile: true}, false, 0},
	} {
		if got := tt.cfg.profileKinds(tt.loaded); got != tt.want {
			t.Errorf("%+v loaded %v: %d, want %d", tt.cfg, tt.loaded, got, tt.want)
		}
	}
}

// TestCFileFramePointer: the C files of a package keep the frame pointer when
// the program reaches runtime.ProfileStart, in every mode, and are as they were
// when it does not (the review of M43, finding 8).
func TestCFileFramePointer(t *testing.T) {
	for _, mode := range []string{ModePlain, ModeRelease, ModeSanitize, ModeThreads} {
		with := slices.Contains(cFileFlags(Compiler{Path: "gcc"}, mode, false, true), framePointerFlag)
		without := slices.Contains(cFileFlags(Compiler{Path: "gcc"}, mode, false, false), framePointerFlag)
		wantWithout := mode == ModeSanitize || mode == ModeThreads // the sanitizers keep it anyway
		if !with || without != wantWithout {
			t.Errorf("%s: %s is in the flags of a program that profiles: %v, in those of one that does not: %v (want true and %v)", mode, framePointerFlag, with, without, wantWithout)
		}
	}
}
