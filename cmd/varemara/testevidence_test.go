package main

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/cpu"
)

// evidenceData holds the packages of the streams of evidence (SPEC §28.3),
// one module.
const evidenceData = "../../testdata/coverage/evidence/"

// TestEvidenceErrors: a call of -evidence that cannot be answered ends with
// its route; one whose file or directory cannot be made ends there, after the build.
// covers: VR-2862
func TestEvidenceErrors(t *testing.T) {
	notADir := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(notADir, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name  string
		args  []string
		tag   string
		route string
	}{
		{"a limit without -evidence", []string{"test", "-evidence-limit", "5", evidenceData + "notests"}, tagBuildUsage, "dispatch->cmdTest->evidenceArgs.BuildUsage"},
		{"a limit that is no number", []string{"test", "-evidence", filepath.Join(t.TempDir(), "s"), "-evidence-limit", "many", evidenceData + "notests"}, tagEvidenceLimit, "dispatch->cmdTest->evidenceArgs.EvidenceLimit"},
		{"a limit below 0", []string{"test", "-evidence", filepath.Join(t.TempDir(), "s"), "-evidence-limit", "-1", evidenceData + "notests"}, tagEvidenceLimit, "dispatch->cmdTest->evidenceArgs.EvidenceLimit"},
		{"with -fuzz", []string{"test", "-evidence", filepath.Join(t.TempDir(), "s"), "-fuzz", "FuzzX", evidenceData + "notests"}, tagBuildUsage, "dispatch->cmdTest.BuildUsage"},
		{"a file in no directory", []string{"test", "-backend", hostBackend(), "-evidence", filepath.Join(t.TempDir(), "no", "such", "s"), evidenceData + "notests"}, tagEvidenceFile, "dispatch->cmdTest->testPackage->testReport->testReport.func1->runTests->Output.Create.EvidenceFile"},
		{"a directory below a file", []string{"test", "-backend", hostBackend(), "-evidence", filepath.Join(notADir, "streams"), evidenceData + "..."}, tagEvidenceDir, "dispatch->cmdTest->testPackages.EvidenceDir"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if slices.Contains(tt.args, "-backend") {
				needCC(t, tt.args)
				openCC(t) // the tests are built, and never run
			}
			var stdout, stderr bytes.Buffer
			code, err := dispatch(tt.args, &stdout, &stderr)
			appErr, ok := errors.FromError(err)
			if code != exitError || !ok || appErr.Tag != tt.tag || !appErr.HasRoute(tt.route) {
				t.Errorf("exit %d, %v", code, err)
				if ok {
					t.Logf("route %s", appErr.Route())
				}
			}
			if stdout.Len() != 0 {
				t.Errorf("tests were run: %q", stdout.String())
			}
		})
	}
}

// TestEvidenceBuildLine: the line build names the version, the target, the backend and the options that change the program, and no path.
// covers: VR-3036
func TestEvidenceBuildLine(t *testing.T) {
	host := " " + runtime.GOOS + "/" + runtime.GOARCH
	for _, tt := range []struct {
		opts build.Options
		want string
	}{
		{build.Options{Backend: build.BackendNative}, version + host + " native"},
		{build.Options{Backend: build.BackendC, CC: "/usr/bin/gcc", Sanitize: true}, version + host + " c sanitize"},
		{build.Options{Backend: build.BackendNative, Loader: build.Config{Tags: []string{"fast", "slow"}}}, version + host + " native tags=fast,slow"},
		{build.Options{Backend: build.BackendC, Release: true, NoSIMD: true, NoBoundsCheck: true}, version + host + " c release no-bounds-check no-simd"},
		{build.Options{Backend: build.BackendC, Threads: true, CPU: cpu.AVX2}, version + host + " c sanitize-threads cpu=avx2"},
		{build.Options{Target: build.TargetFreestanding, Backend: build.BackendNative}, version + " " + build.TargetFreestanding + " native"},
	} {
		if got := evidenceBuildLine(tt.opts); got != tt.want {
			t.Errorf("%+v: %q, want %q", tt.opts, got, tt.want)
		}
	}
}

// TestEvidenceFile: the file of a package in the directory of -evidence is its import path with "%" and "/" written out.
// covers: VR-2860
func TestEvidenceFile(t *testing.T) {
	for _, tt := range []struct{ path, want string }{
		{"example.org/evidence/basic", "example.org%2fevidence%2fbasic.evidence"},
		{"strings", "strings.evidence"},
		{"a/100%/b", "a%2f100%25%2fb.evidence"},
	} {
		if got := evidenceFile("dir", tt.path); got != filepath.Join("dir", tt.want) {
			t.Errorf("%s: %s, want %s", tt.path, got, tt.want)
		}
	}
}

// TestEvidenceRun: the stream of a run of one package is in the file, and the report on the standard output is that of the run without evidence.
// covers: VR-2923
func TestEvidenceRun(t *testing.T) {
	needHost(t, "-evidence", "s.evidence", evidenceData+"filtered")
	file := filepath.Join(t.TempDir(), "s.evidence")
	code, stdout, stderr := runCommand("test", "-backend", hostBackend(), "-run", "Kept", "-evidence", file, evidenceData+"filtered")
	plainCode, plainOut, plainErr := runCommand("test", "-backend", hostBackend(), "-run", "Kept", evidenceData+"filtered")
	if code != exitOK || code != plainCode || stdout != plainOut || stderr != plainErr {
		t.Fatalf("exit %d, %q, %q; without evidence exit %d, %q, %q", code, stdout, stderr, plainCode, plainOut, plainErr)
	}
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	want := "varemara-evidence 1\nbuild " + version + " " + runtime.GOOS + "/" + runtime.GOARCH + " " + hostBackend() + "\nsource "
	if !strings.HasPrefix(string(data), want) || !strings.HasSuffix(string(data), "filter Kept\nstart 1 0 0 TestKept\nstart 2 1 0 TestKept/one_case\nmark 2 in%20a%20case\nend 2 pass\nend 1 pass\ndropped 0\ndone\n") {
		t.Errorf("the stream is\n%s", data)
	}
}

// TestEvidenceStartFailed: a program of tests that cannot be started fails
// where it is started with the file of the stream, by its route, and leaves no file.
// covers: VR-2960
func TestEvidenceStartFailed(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "s.evidence")
	_, err := runTests(t.Context(), build.Runner{}, filepath.Join(dir, "none"), "", nil, nil, file, &bytes.Buffer{}, &bytes.Buffer{})
	appErr, ok := errors.FromError(err)
	if !ok || appErr.Tag != tagProgramStartFailed || !appErr.HasRoute("runTests->runProgramWith->start.ProgramStartFailed") {
		t.Errorf("err = %v", err)
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) > 0 {
		t.Errorf("the directory has %v, %v", entries, err)
	}
}
