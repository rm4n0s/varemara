package e2e

import (
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/testutil"
)

// auditModule is a module of packages for the test of scripts/audit-std.sh (step
// 64.1): a package whose test fails before one whose test passes, one without
// tests, one whose test outlasts the limit of a command, one whose test takes more than
// the memory of a command and one that uses a thread, each a file of the package and a test, and the list of the files of
// an embedded library that the script compares the packages with.
var auditModule = map[string]string{
	"embed_gen.go":        "package std\n\n//go:embed a_fail/a.vare b_pass/b.vare big/a.vare hungry/h.vare\n//go:embed notests/n.vare slow/s.vare threads/t.vare\n",
	"big/a.vare":          "package big\n\n// One returns one.\nfunc One() int { return 1 }\n",
	"vare.mod":            "module example.org/aud\n",
	"a_fail/a.vare":       "package a_fail\n\n// One returns one.\nfunc One() int { return 1 }\n",
	"a_fail/a_test.vare":  "package a_fail\n\nimport \"testing\"\n\nfunc TestOne(t *testing.T) {\n\tif One() != 2 {\n\t\tt.Errorf(\"One is %d\", One())\n\t}\n}\n",
	"b_pass/b.vare":       "package b_pass\n\n// One returns one.\nfunc One() int { return 1 }\n",
	"b_pass/b_test.vare":  "package b_pass\n\nimport \"testing\"\n\nfunc TestOne(t *testing.T) {\n\tif One() != 1 {\n\t\tt.Errorf(\"One is %d\", One())\n\t}\n}\n",
	"hungry/h.vare":       "package hungry\n\n// One returns one.\nfunc One() int { return 1 }\n",
	"hungry/h_test.vare":  hungry,
	"notests/n.vare":      "package notests\n\n// One returns one.\nfunc One() int { return 1 }\n",
	"slow/s.vare":         "package slow\n\n// One returns one.\nfunc One() int { return 1 }\n",
	"slow/s_test.vare":    "package slow\n\nimport (\n\t\"testing\"\n\t\"time\"\n)\n\nfunc TestSlow(t *testing.T) {\n\ttime.Sleep(600 * time.Second)\n}\n",
	"threads/t.vare":      "package threads\n\n// One returns one.\nfunc One() int { return 1 }\n",
	"threads/t_test.vare": "package threads\n\nimport (\n\t\"testing\"\n\t\"thread\"\n)\n\nfunc TestThread(t *testing.T) {\n\tth, err := thread.Start(func() cant { _ = One() })\n\tif err != nil {\n\t\tt.Fatal(err)\n\t}\n\tif err := th.Join(); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\n",
}

// TestAuditUnlimited runs scripts/audit-std.sh as a machine without systemd-run has to,
// with -memory 0: the state of the packages built through C, one of them under the thread
// sanitizer, and no peak of memory. TestAuditScript has the rest.
func TestAuditUnlimited(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("clang"); err != nil {
		t.Skip("clang is not installed: scripts/audit-std.sh was not run")
	}
	compiler := testutil.BuildCompiler(t)
	tmp := t.TempDir()
	mod, out := filepath.Join(tmp, "mod"), filepath.Join(tmp, "out")
	files := map[string]string{"embed_gen.go": "package std\n\n//go:embed a_fail/a.vare b_pass/b.vare notests/n.vare threads/t.vare\n"}
	for name, text := range auditModule {
		switch dir, _, _ := strings.Cut(name, "/"); dir {
		case "vare.mod", "a_fail", "b_pass", "notests", "threads":
			files[name] = text
		}
	}
	for name, text := range files {
		path := filepath.Join(mod, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.Command("bash", "scripts/audit-std.sh", "-root", mod, "-out", out, "-modes", "clang,clang-tsan", "-timeout", "300", "-memory", "0", "-jobs", "2", "-varemara", compiler, "-gcc", filepath.Join(tmp, "no-gcc"))
	cmd.Dir, cmd.Env = "../..", testutil.CompilerEnv(compiler)
	text, err := cmd.CombinedOutput()
	if code := cmd.ProcessState.ExitCode(); code != 1 {
		t.Fatalf("exit code %d, want 1 (a failure, nothing missing): %v\n%s", code, err, text)
	}
	index := auditFile(t, filepath.Join(out, "index.tsv"))
	threads := "threads\tclang-tsan\tpass\t0\t"
	if strings.Contains(auditFile(t, filepath.Join(out, "env.txt")), "sanitizer tsan clang no") {
		threads = "threads\tclang-tsan\tunsupported\t"
	}
	for _, want := range []string{
		"a_fail\tclang\tfail\t1\t",
		"b_pass\tclang\tpass\t0\t",
		"b_pass\tclang-tsan\tskipped\t",
		"notests\tclang\tuntested\t",
		"threads\tclang\tpass\t0\t",
		threads,
	} {
		if !strings.Contains(index, want) {
			t.Errorf("index.tsv has no line with %q:\n%s", want, index)
		}
	}
	for _, line := range strings.Split(strings.TrimSuffix(index, "\n"), "\n") {
		if cells := strings.Split(line, "\t"); len(cells) < 6 || cells[5] != "-" {
			t.Errorf("a peak of memory that nothing measured: %q", line)
		}
	}
	if n := strings.Count(index, "\n"); n != 4*2 {
		t.Errorf("index.tsv has %d results, want 8 (4 packages, 2 modes)", n)
	}
	if issues := auditFile(t, filepath.Join(out, "issues.tsv")); !strings.HasPrefix(issues, "a_fail\tclang\tfail\ta_test.vare:7\t") || strings.Count(issues, "\n") != 1 {
		t.Errorf("issues.tsv:\n%s", issues)
	}
	if sets := auditFile(t, filepath.Join(out, "sets.txt")); sets != "" {
		t.Errorf("the packages found and those of the loader differ:\n%s", sets)
	}
}

// hungry is a package whose test takes 3 GB, for a limit of 1 GB.
const hungry = "package hungry\n\nimport \"testing\"\n\nfunc TestHungry(t *testing.T) {\n\tn := 0\n\tfor range 48 {\n\t\tb := make([]byte, 64<<20)\n\t\tfor i := 0; i < len(b); i += 4096 {\n\t\t\tb[i] = 1\n\t\t}\n\t\tn += len(b)\n\t}\n\tt.Log(n)\n}\n"

// TestAuditScript runs scripts/audit-std.sh on auditModule with gcc that is not
// there and a clang that cannot build with the thread sanitizer, and checks the
// state of each package in each mode, the record of the machine, the list of the
// issues, that the reconciliation fails when a result is taken away, and that a
// baseline is not written over.
func TestAuditScript(t *testing.T) {
	if _, err := exec.LookPath("clang"); err != nil {
		t.Skip("clang is not installed: scripts/audit-std.sh was not run")
	}
	if _, err := exec.LookPath("systemd-run"); err != nil {
		t.Skipf("scripts/audit-std.sh was not run: it limits the memory of a command with systemd-run, which is part of Linux alone and is not on this machine (%s)", runtime.GOOS)
	}
	if out, err := exec.Command("systemd-run", "--user", "--scope", "--quiet", "--collect", "-p", "MemoryMax=64M", "true").CombinedOutput(); err != nil {
		t.Skipf("scripts/audit-std.sh was not run: systemd-run cannot limit the memory of a command here: %v\n%s", err, out)
	}
	compiler := testutil.BuildCompiler(t)
	tmp := t.TempDir()
	mod := filepath.Join(tmp, "mod")
	// The package big has so many files that their names are more than a pipe
	// holds: ls waits for the reader, a grep -q that reads it ends at the first
	// line, ls dies of SIGPIPE, and with pipefail the package was taken for one
	// without sources.
	files := maps.Clone(auditModule)
	long := strings.Repeat("long", 48)
	for i := range 300 {
		files[fmt.Sprintf("big/z_%s_%03d_test.vare", long, i)] = "package big\n"
	}
	for name, text := range files {
		path := filepath.Join(mod, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// A clang that builds what clang builds, but not with the thread sanitizer.
	fake := filepath.Join(tmp, "clang-without-tsan")
	if err := os.WriteFile(fake, []byte("#!/bin/sh\ncase \"$*\" in *-fsanitize=thread*) exit 1 ;; esac\nexec clang \"$@\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	repo, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(tmp, "out")
	script := func(args ...string) (string, int) {
		cmd := exec.Command("bash", append([]string{"scripts/audit-std.sh", "-root", mod, "-out", out, "-modes", "native,gcc,clang-tsan,vet"}, args...)...)
		cmd.Dir, cmd.Env = repo, testutil.CompilerEnv(compiler)
		text, err := cmd.CombinedOutput()
		code := 0
		if err != nil {
			exit, ok := err.(*exec.ExitError)
			if !ok {
				t.Fatalf("audit-std.sh: %v\n%s", err, text)
			}
			code = exit.ExitCode()
		}
		return string(text), code
	}

	text, code := script("-timeout", "90", "-memory", "1", "-jobs", "4", "-varemara", compiler, "-gcc", filepath.Join(tmp, "no-gcc"), "-clang", fake)
	if code != 1 {
		t.Fatalf("exit code %d, want 1 (a failure, a timeout and one past its memory, nothing missing):\n%s", code, text)
	}
	index := auditFile(t, filepath.Join(out, "index.tsv"))
	for _, want := range []string{
		"a_fail\tnative\tfail\t1\t",
		"b_pass\tnative\tpass\t0\t",
		"notests\tnative\tuntested\t-\t0\t-\tthe package has no file _test.vare",
		"slow\tnative\ttimeout\t124\t",
		"hungry\tnative\tmemory\t",
		"hungry\tvet\tpass\t0\t",
		"threads\tnative\tpass\t0\t",
		"b_pass\tgcc\tunsupported\t-\t0\t-\tgcc is not on this machine",
		"threads\tclang-tsan\tunsupported\t-\t0\t-\tclang cannot build and run -fsanitize=thread",
		"b_pass\tclang-tsan\tskipped\t-\t0\t-\tthe package uses no threads",
		"notests\tvet\tpass\t0\t",
	} {
		if !strings.Contains(index, want) {
			t.Errorf("index.tsv has no line with %q:\n%s", want, index)
		}
	}
	if n := strings.Count(index, "\n"); n != 7*4 {
		t.Errorf("index.tsv has %d results, want 28 (7 packages, 4 modes)", n)
	}
	issues := auditFile(t, filepath.Join(out, "issues.tsv"))
	if !strings.Contains(issues, "a_fail\tnative\tfail\ta_test.vare:7\tnative/a_fail.log") || !strings.Contains(issues, "slow\tnative\ttimeout\t") || !strings.Contains(issues, "hungry\tnative\tmemory\t") || strings.Count(issues, "\n") != 3 {
		t.Errorf("issues.tsv:\n%s", issues)
	}
	env := auditFile(t, filepath.Join(out, "env.txt"))
	for _, want := range []string{"revision ", "compiler varemara", "host ", "sanitizer cc gcc no", "sanitizer tsan clang no", "sanitizer asan clang yes", "timeout 90 s", "memory 1 GB for each command", "jobs 4"} {
		if !strings.Contains(env, want) {
			t.Errorf("env.txt has no %q:\n%s", want, env)
		}
	}
	packages := auditFile(t, filepath.Join(out, "packages.tsv"))
	if !strings.Contains(packages, "threads\tyes\tyes\timport\t2\t") || !strings.Contains(packages, "notests\tno\tno\t\t1\t") {
		t.Errorf("packages.tsv:\n%s", packages)
	}
	if sets := auditFile(t, filepath.Join(out, "sets.txt")); sets != "" {
		t.Errorf("the packages found and those of the loader differ:\n%s", sets)
	}

	// A result taken away, and a package that the embedded library lacks: the
	// reconciliation names both and fails.
	embed := filepath.Join(mod, "embed_gen.go")
	if err := os.WriteFile(embed, []byte(strings.Replace(auditModule["embed_gen.go"], "notests/n.vare ", "", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(out, "vet", "b_pass.status")); err != nil {
		t.Fatal(err)
	}
	text, code = script("-reconcile-only")
	if code != 3 || !strings.Contains(text, "b_pass vet") || !strings.Contains(text, "a package with sources that is not embedded: notests") || strings.Contains(text, "big") || !strings.Contains(text, "vet                  pass 6 fail 0 timeout 0 memory 0 untested 0 skipped 0 unsupported 0 missing 1") {
		t.Errorf("reconcile-only without a result: exit code %d, want 3:\n%s", code, text)
	}
	// More commands at a time than the memory of the machine has room for.
	if text, code := script("-out", filepath.Join(tmp, "many"), "-varemara", compiler, "-memory", "1", "-jobs", "100000"); code != 2 || !strings.Contains(text, "100000 commands of 1 GB at a time are more than") {
		t.Errorf("too many commands: exit code %d, want 2:\n%s", code, text)
	}
	// An -out that is relative to the directory where the script is run: the
	// commands run in the directories of the packages, and still write their
	// results there. That directory is a repository of its own, so that the name
	// leads nowhere from the package.
	here := filepath.Join(tmp, "here")
	if err := os.MkdirAll(here, 0o755); err != nil {
		t.Fatal(err)
	}
	if text, err := exec.Command("git", "-C", here, "init", "-q").CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, text)
	}
	rel := exec.Command("bash", filepath.Join(repo, "scripts", "audit-std.sh"), "-root", mod, "-out", "relative", "-modes", "routes-native", "-only", "^b_pass$", "-varemara", compiler, "-memory", "1", "-jobs", "1")
	rel.Dir, rel.Env = here, testutil.CompilerEnv(compiler)
	if text, err := rel.CombinedOutput(); err != nil {
		t.Errorf("a relative -out: %v\n%s", err, text)
	}
	if index := auditFile(t, filepath.Join(here, "relative", "index.tsv")); !strings.Contains(index, "b_pass\troutes-native\tpass\t0\t") {
		t.Errorf("a relative -out: index.tsv:\n%s", index)
	}
	if _, err := os.Stat(filepath.Join(here, "relative", "routes-native", "b_pass.json")); err != nil {
		t.Errorf("a relative -out: no report: %v", err)
	}
	// The baseline is never written over.
	text, code = script("-varemara", compiler)
	if code != 2 || !strings.Contains(text, "a baseline is never written over") {
		t.Errorf("a second run into the same directory: exit code %d, want 2:\n%s", code, text)
	}
}

// auditFile returns the text of a file that the script wrote.
func auditFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// TestAuditTable runs scripts/audit-table.sh on the results of a run of three
// packages, and checks the row of each, that the routes of a later run take the
// place of those of the first, and that a result that is missing makes it fail.
func TestAuditTable(t *testing.T) {
	tmp := t.TempDir()
	first, later := filepath.Join(tmp, "first"), filepath.Join(tmp, "later")
	report := func(errs, outcomes string) string {
		return "{\n  \"schemaVersion\": 1,\n  \"summary\": {\n    \"errors\": {" + errs + "},\n    \"outcomes\": {" + outcomes + "},\n    \"main\": {\n      \"errors\": {\"checked\": 90}\n    }\n  },\n  \"routes\": [\n    {\"errors\": {\"checked\": 91}}\n  ]\n}\n"
	}
	// The fifth field of a/x and of none is empty, and so is the fourth of none.
	packages := "a/x\tyes\tyes\timport\t3\t\nnone\tno\tno\t\t1\t\nsad\tyes\tno\t\t2\ts_linux.vare \n"
	files := map[string]string{
		"first/packages.tsv": packages,
		"later/packages.tsv": packages,
		"first/index.tsv": "a/x\tnative\tpass\t0\t1\t1\tc\na/x\tgcc\tpass\t0\t1\t1\tc\na/x\tclang-tsan\tpass\t0\t1\t1\tc\na/x\tvet\tpass\t0\t1\t1\tc\na/x\tvet-ownership\tfail\t1\t1\t1\tc\n" +
			"none\tnative\tuntested\t-\t0\t-\tc\nnone\tgcc\tuntested\t-\t0\t-\tc\nnone\tclang-tsan\tskipped\t-\t0\t-\tc\nnone\tvet\tpass\t0\t1\t1\tc\n" +
			"sad\tnative\tpass\t0\t1\t1\tc\nsad\tgcc\tmemory\t137\t1\t1\tc\nsad\tclang-tsan\tskipped\t-\t0\t-\tc\nsad\tvet\tpass\t0\t1\t1\tc\n",
		"first/missing.txt":               "",
		"first/vet-ownership/a__x.log":    "a.vare:1:2: vet(missingownership): x\na.vare:2:2: vet(missingownership): y\n2 findings\n",
		"first/vet-ownership/none.log":    "",
		"first/vet-ownership/sad.log":     "",
		"first/routes-native/a__x.status": "a/x\troutes-native\tpass\t0\t1\t1\tc\n",
		"first/routes-native/a__x.json":   report("\"checked\": 1, \"ran\": 2, \"notRun\": 3, \"unreached\": 4", "\"checked\": 5, \"ran\": 6, \"notRun\": 7, \"unreached\": 8"),
		"first/routes-native/none.status": "none\troutes-native\tuntested\t-\t0\t-\tc\n",
		"first/routes-native/sad.status":  "sad\troutes-native\ttimeout\t124\t1\t1\tc\n",
		"later/routes-native/a__x.status": "a/x\troutes-native\tpass\t0\t1\t1\tc\n",
		"later/routes-native/a__x.json":   report("\"checked\": 11, \"ran\": 0, \"notRun\": 0, \"unreached\": 0", "\"checked\": 0, \"ran\": 0, \"notRun\": 12, \"unreached\": 0"),
		"later/routes-native/none.status": "none\troutes-native\tuntested\t-\t0\t-\tc\n",
		"later/routes-native/sad.status":  "sad\troutes-native\tfail\t2\t1\t1\tc\n",
	}
	for name, text := range files {
		path := filepath.Join(tmp, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	table := func(dirs ...string) (string, int) {
		cmd := exec.Command("bash", append([]string{"../../scripts/audit-table.sh"}, dirs...)...)
		text, err := cmd.CombinedOutput()
		if err != nil {
			exit, ok := err.(*exec.ExitError)
			if !ok {
				t.Fatalf("audit-table.sh: %v\n%s", err, text)
			}
			return string(text), exit.ExitCode()
		}
		return string(text), 0
	}
	const head = "| Package | Files | Tests | Threads | vet | Ownership | Errors | Outcomes | Not passed |\n|---|---|---|---|---|---|---|---|---|\n"
	const none = "| `none` | 1 | none | - | pass | 0 | - | - | - |\n"
	for _, tt := range []struct {
		name string
		dirs []string
		want string
	}{
		{"one run", []string{first}, head + "| `a/x` | 3 | 2/2 | pass | pass | 2 | 1/2/3/4 | 5/6/7/8 | - |\n" + none + "| `sad` | 2 | 1/2 | - | pass | 0 | ? | ? | gcc memory, routes-native timeout |\n"},
		{"the routes of a later run", []string{first, later}, head + "| `a/x` | 3 | 2/2 | pass | pass | 2 | 11/0/0/0 | 0/0/12/0 | - |\n" + none + "| `sad` | 2 | 1/2 | - | pass | 0 | ? | ? | gcc memory, routes-native fail |\n"},
	} {
		if got, code := table(tt.dirs...); got != tt.want || code != 0 {
			t.Errorf("%s: exit code %d, got:\n%s\nwant:\n%s", tt.name, code, got, tt.want)
		}
	}
	if err := os.WriteFile(filepath.Join(first, "missing.txt"), []byte("sad gcc-asan\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got, code := table(first); code != 1 || !strings.Contains(got, "no result: sad gcc-asan") {
		t.Errorf("a result that is missing: exit code %d, want 1:\n%s", code, got)
	}
	if got, code := table(); code != 2 || !strings.Contains(got, "audit-table.sh TESTS-DIR") {
		t.Errorf("no directory: exit code %d, want 2:\n%s", code, got)
	}
}
