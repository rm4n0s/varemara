package frontcompat

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/testutil"
)

// TestFmtOfTheRepository: "varemara fmt -l" over std, tools, examples and
// testdata/run and testdata/vtest prints nothing and ends with the exit code 0,
// so the repository is formatted (step 42.4). testdata/errors is left out: a file
// there may be wrong on purpose.
func TestFmtOfTheRepository(t *testing.T) {
	testutil.NeedRuntime(t)
	compiler := testutil.BuildCompiler(t)
	env := testutil.CompilerEnv(compiler)
	out, err := runWithin(repoLimit, env, repoRoot, compiler, "fmt", "-l", "std/...", "tools/...", "examples/...", "testdata/run/...", "testdata/vtest/...")
	if err != nil {
		t.Fatal(err)
	}
	if out.exit != 0 || len(out.stdout) != 0 || len(out.stderr) != 0 {
		t.Errorf("exit code %d, stdout:\n%s\nstderr:\n%s", out.exit, out.stdout, out.stderr)
	}
}

// TestFmtCommand: the command as a user runs it, with the compiler that
// testutil builds: the flags, the exit codes, the file that is written again, the
// file with a mistake that is left alone, and the recording.
func TestFmtCommand(t *testing.T) {
	testutil.NeedRuntime(t)
	compiler := testutil.BuildCompiler(t)
	env := testutil.CompilerEnv(compiler)
	dir := t.TempDir()
	messy := filepath.Join(dir, "messy.vare")
	broken := filepath.Join(dir, "broken.vare")
	const source = "package p\nfunc  f( a int )  int{\nreturn a+1}\n"
	const want = "package p\n\nfunc f(a int) int {\n\treturn a + 1\n}\n"
	write := func(path, text string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(messy, source)
	write(broken, "package p\nfunc ( {\n")
	fmtRun := func(env []string, args ...string) outcome {
		t.Helper()
		out, err := run(env, dir, compiler, append([]string{"fmt"}, args...)...)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}

	if out := fmtRun(env, "-l", "messy.vare"); out.exit != 1 || string(out.stdout) != "messy.vare\n" || len(out.stderr) != 0 {
		t.Errorf("-l: exit code %d, stdout %q, stderr %q", out.exit, out.stdout, out.stderr)
	}
	if out := fmtRun(env, "-d", "messy.vare"); out.exit != 1 || !strings.HasPrefix(string(out.stdout), "diff messy.vare.orig messy.vare\n--- messy.vare.orig\n+++ messy.vare\n@@ ") {
		t.Errorf("-d: exit code %d, stdout %q", out.exit, out.stdout)
	}
	if got, _ := os.ReadFile(messy); string(got) != source {
		t.Errorf("-l or -d changed the file")
	}
	if out := fmtRun(env, "broken.vare"); out.exit != 2 || !strings.HasPrefix(string(out.stderr), "broken.vare:2:") {
		t.Errorf("a file with a mistake: exit code %d, stderr %q", out.exit, out.stderr)
	}
	if got, _ := os.ReadFile(broken); string(got) != "package p\nfunc ( {\n" {
		t.Errorf("the file with a mistake was changed")
	}

	recording := filepath.Join(dir, "run.destiny")
	recEnv := append(append([]string{}, env...), "VAREMARA_RECORD="+recording)
	if out := fmtRun(recEnv, "messy.vare"); out.exit != 0 || len(out.stdout) != 0 || len(out.stderr) != 0 {
		t.Errorf("without a flag: exit code %d, stdout %q, stderr %q", out.exit, out.stdout, out.stderr)
	}
	if got, _ := os.ReadFile(messy); string(got) != want {
		t.Errorf("the file is:\n%s\nwant:\n%s", got, want)
	}
	if out := fmtRun(env, "-l", "messy.vare"); out.exit != 0 || len(out.stdout) != 0 {
		t.Errorf("-l after the file was written: exit code %d, stdout %q", out.exit, out.stdout)
	}
	// The recording is a file of the format of Tree.Dump: one line of JSON, with the
	// outcome Formatted by its name and no text of the file.
	data, err := os.ReadFile(recording)
	if err != nil {
		t.Fatalf("no recording: %v", err)
	}
	if !strings.Contains(string(data), "Formatted") || strings.Contains(string(data), "package p") || strings.Contains(string(data), "a+1") {
		t.Errorf("the recording is:\n%s", data)
	}
	// "varemara destiny" reads it: the leaf of the tool by its route, the size of
	// the text, and none of the writing of the recording.
	if out, err := run(env, dir, compiler, "destiny", recording); err != nil || out.exit != 0 ||
		!strings.Contains(string(out.stdout), "main->run->visit->formatFile->report.Formatted bytes=") ||
		strings.Contains(string(out.stdout), "run.destiny") {
		t.Errorf("varemara destiny: %v, exit code %d, stdout:\n%s\nstderr: %s", err, out.exit, out.stdout, out.stderr)
	}
	if out := fmtRun(env, "-l", "messy.vare"); out.exit != 0 {
		t.Errorf("the run without the variable: exit code %d", out.exit)
	}
	// A recording that cannot be written is one line, and the exit code is the tool's.
	unwritable := filepath.Join(dir, "no", "such", "run.destiny")
	badEnv := append(append([]string{}, env...), "VAREMARA_RECORD="+unwritable)
	if out := fmtRun(badEnv, "-l", "messy.vare"); out.exit != 0 || string(out.stderr) != "record: cannot write "+unwritable+"\n" {
		t.Errorf("a recording that cannot be written: exit code %d, stderr %q", out.exit, out.stderr)
	}
	write(messy, source)
	if out := fmtRun(badEnv, "-l", "messy.vare"); out.exit != 1 || string(out.stdout) != "messy.vare\n" || string(out.stderr) != "record: cannot write "+unwritable+"\n" {
		t.Errorf("a recording that cannot be written, a file that differs: exit code %d, stdout %q, stderr %q", out.exit, out.stdout, out.stderr)
	}
}
