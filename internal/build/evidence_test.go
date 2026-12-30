package build

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/hosttest"
	"github.com/rm4n0s/varemara/internal/source"
)

// evidencePackage is a package of the streams of evidence (SPEC §28.3).
const evidencePackage = "../../testdata/coverage/evidence/basic"

// TestCacheEvidence builds the program of a test with and without the
// evidence, one after the other and again: each is a build of its own, so
// that the second kind never finds the entry of the first, and each is
// served from the cache the second time. Each program runs with a file as
// its file descriptor 3: the one with evidence writes its stream there, the
// one without writes nothing, and both print the same report.
func TestCacheEvidence(t *testing.T) {
	nativeOnly(t)
	cache := t.TempDir()
	run := func(name string, ev *Evidence, wantCached bool) (report, stream string) {
		t.Helper()
		opts := Options{Dir: evidencePackage, Test: true, Cache: cache, Output: filepath.Join(t.TempDir(), "tests")}
		opts.Loader.Evidence = ev
		res, err := Build(opts)
		if err != nil {
			t.Fatal(err)
		}
		if res.Diags.Len() > 0 {
			t.Fatalf("diagnostics:\n%s", diagnostics(t, res.Set, res.Diags))
		}
		if res.Cached != wantCached {
			t.Errorf("%s: from the cache %v, want %v", name, res.Cached, wantCached)
		}
		if !hosttest.RunsLinuxAMD64() {
			return "", ""
		}
		file := filepath.Join(t.TempDir(), "fd3")
		f, err := os.Create(file)
		if err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(opts.Output)
		cmd.Dir = evidencePackage
		cmd.ExtraFiles = []*os.File{f}
		out, err := cmd.Output()
		if exit, ok := err.(*exec.ExitError); err != nil && (!ok || exit.ExitCode() != 1) {
			t.Fatalf("%s: %v", name, err)
		}
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		return string(out), string(data)
	}
	ev := &Evidence{Limit: 100, Build: "0.0.0 linux/amd64 native"}
	steps := []struct {
		name       string
		ev         *Evidence
		wantCached bool
	}{
		{"plain, the first time", nil, false},
		{"with evidence, the first time: no entry of the plain one", ev, false},
		{"plain again", nil, true},
		{"with evidence again", ev, true},
		{"with another limit: another program", &Evidence{Limit: 3, Build: ev.Build}, false},
	}
	var reports []string
	for _, s := range steps {
		report, stream := run(s.name, s.ev, s.wantCached)
		if !hosttest.RunsLinuxAMD64() {
			continue
		}
		reports = append(reports, report)
		switch {
		case s.ev == nil && stream != "":
			t.Errorf("%s: the program without evidence wrote %q", s.name, stream)
		case s.ev != nil && (!strings.HasPrefix(stream, "varemara-evidence 1\nbuild "+s.ev.Build+"\nsource ") || !strings.HasSuffix(stream, "\ndone\n")):
			t.Errorf("%s: the stream is\n%s", s.name, stream)
		}
		if s.ev != nil && s.ev.Limit == 3 && !strings.Contains(stream, "\ndropped 7\n") {
			t.Errorf("%s: the limit 3 drops 7 of the 10 records:\n%s", s.name, stream)
		}
		if report != reports[0] {
			t.Errorf("%s: the report is\n%s--- want\n%s", s.name, report, reports[0])
		}
	}
	id := "id"
	if entryName(Options{Test: true}, "app", id) == entryName(Options{Test: true, Loader: Config{Evidence: ev}}, "app", id) {
		t.Error("the test with evidence has the entry of the test without it")
	}
	hosttest.LinuxAMD64(t, "the program, which was built and not run,")
}

// TestEvidenceMain: the call of testing.SetEvidence stands first in main, with the limit, the line build and the line source, whose digest is that of the
// files of the package that are no test files, by their names and their bytes:
// a test file changes nothing, a byte of a file changes it, and so does a name.
// covers: VR-2866
func TestEvidenceMain(t *testing.T) {
	ev := &Evidence{Limit: 7, Build: "1.2.3 linux/amd64 c release"}
	main := []byte("package main\n\nimport \"testing\"\n\nfunc main() {\n\ttesting.Main(\"p\", nil)\n}\n")
	source := func(files map[string]string) string {
		t.Helper()
		set := source.NewSet()
		var list []*ast.File
		for name, content := range files {
			f := set.Add(&source.File{Name: filepath.Join("dir", name), Content: []byte(content)})
			list = append(list, &ast.File{FileStart: f.Pos(0)})
		}
		got := string(withEvidence(main, ev, list, set))
		m := regexp.MustCompile(`(?s)^package main\n\nimport "testing"\n\nfunc main\(\) \{\n\ttesting\.SetEvidence\(7, "build 1\.2\.3 linux/amd64 c release\\nsource ([0-9a-f]{64})\\n"\)\n\ttesting\.Main\("p", nil\)\n\}\n$`).FindStringSubmatch(got)
		if m == nil {
			t.Fatalf("the package main is\n%s", got)
		}
		return m[1]
	}
	one := source(map[string]string{"a.vare": "package p\n", "b.vare": "package p\nvar X int\n"})
	for _, tt := range []struct {
		name  string
		files map[string]string
		same  bool
	}{
		{"the same files", map[string]string{"b.vare": "package p\nvar X int\n", "a.vare": "package p\n"}, true},
		{"with a test file", map[string]string{"a.vare": "package p\n", "b.vare": "package p\nvar X int\n", "a_test.vare": "package p\n"}, true},
		{"a byte changed", map[string]string{"a.vare": "package p\n", "b.vare": "package p\nvar Y int\n"}, false},
		{"a name changed", map[string]string{"a.vare": "package p\n", "c.vare": "package p\nvar X int\n"}, false},
		{"the bytes moved between files", map[string]string{"a.vare": "package p\npackage p\n", "b.vare": "var X int\n"}, false},
	} {
		if got := source(tt.files); (got == one) != tt.same {
			t.Errorf("%s: the digest %s, that of the first files %s", tt.name, got, one)
		}
	}
}
