package destinycompat

import (
	"bytes"
	"context"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var update = flag.Bool("update", false, "write the golden files of testdata again")

// gen runs the program of the directory gen with the arguments given,
// and returns what it printed. The Go package that it is built against
// is the one of reference/destiny, and nothing is fetched.
func gen(t *testing.T, args ...string) []byte {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", append([]string{"run", "."}, args...)...)
	cmd.Dir = "gen"
	cmd.Env = append(os.Environ(), "GOFLAGS=-mod=mod", "GOPROXY=off")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go run . %s: %v\n%s", strings.Join(args, " "), err, stderr.String())
	}
	return out
}

// golden compares got with the file of testdata, or writes the file
// with -update.
func golden(t *testing.T, name string, got []byte) {
	t.Helper()
	path := filepath.Join("testdata", name)
	if *update {
		if err := os.WriteFile(path, got, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("%s:\n%s\nwant:\n%s", name, got, want)
	}
}

// TestRecordings checks both directions with the Go package itself. The
// recordings that are committed are the ones that the Go package
// writes, and the answers that the tests in Varemara expect of them are
// the ones that the Go package gives. And the recording that a Varemara
// program writes (testdata/run/10.7-recording, whose golden output the
// end-to-end tests compare) is loaded by the Go package, with the
// routes, the ticks, the counts and the drawing that it should have.
// The same holds for a recording with a tape (step 10.8): go-walk.destiny
// is the Go package's, and testdata/run/10.8-tape writes the same walk
// in Varemara, whose takes, start values and inputs the Go package
// reads as it reads its own. And for a tree as JSON by one call (step
// 26.8), testdata/run/26.8-tree-json: the Go package reads the line that
// tree.Json writes, and the lines of the Go package that the program
// reads with TreeFromJson and writes again mean the same to it.
func TestRecordings(t *testing.T) {
	root := filepath.Join("..", "..")
	if _, err := os.Stat(filepath.Join(root, "reference", "destiny", "go.mod")); err != nil {
		t.Skip("reference/destiny is not here (scripts/fetch-reference.sh fetches it): the Go package cannot be asked")
	}
	compat := filepath.Join(root, "testdata", "vtest", "10.7-compat")
	abs := func(path string) string {
		full, err := filepath.Abs(path)
		if err != nil {
			t.Fatal(err)
		}
		return full
	}

	t.Run("the Go package writes the recordings that are committed", func(t *testing.T) {
		dir := t.TempDir()
		gen(t, "make", dir)
		for _, name := range []string{"go-game.destiny", "go-zoo.destiny", "go-walk.destiny", "recordings_test.vare"} {
			got, err := os.ReadFile(filepath.Join(dir, name))
			if err != nil {
				t.Fatal(err)
			}
			want, err := os.ReadFile(filepath.Join(compat, name))
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got, want) {
				t.Errorf("%s is not what the Go package writes now: run \"go run . make ../../../testdata/vtest/10.7-compat\" in internal/destinycompat/gen and read the difference", name)
			}
		}
	})

	t.Run("Varemara expects the answers of the Go package", func(t *testing.T) {
		tests, err := os.ReadFile(filepath.Join(compat, "compat_test.vare"))
		if err != nil {
			t.Fatal(err)
		}
		game := gen(t, "read", abs(filepath.Join(compat, "go-game.destiny")))
		golden(t, "go-game.txt", game)
		// The whole answer, to the letter.
		if !bytes.Contains(tests, game) {
			t.Errorf("compat_test.vare does not expect what the Go package answers for go-game.destiny:\n%s", game)
		}
		zoo := gen(t, "read", abs(filepath.Join(compat, "go-zoo.destiny")))
		golden(t, "go-zoo.txt", zoo)
		// Every line but the three that differ, which testdata/vtest/10.7-compat/PORT.md names.
		differ := []string{"by big: ", "by small: ", "    └── [Escaped] "}
		lines := 0
		for _, line := range strings.Split(strings.TrimSuffix(string(zoo), "\n"), "\n") {
			skip := false
			for _, prefix := range differ {
				skip = skip || strings.HasPrefix(line, prefix)
			}
			if skip {
				continue
			}
			lines++
			if !bytes.Contains(tests, []byte(line+"\n")) {
				t.Errorf("compat_test.vare does not expect the line %q of what the Go package answers for go-zoo.destiny", line)
			}
		}
		if want := strings.Count(string(zoo), "\n") - len(differ); lines != want {
			t.Errorf("%d lines of the answer for go-zoo.destiny were compared, want %d", lines, want)
		}
	})

	t.Run("Varemara expects the answers of the Go package for a tape", func(t *testing.T) {
		tests, err := os.ReadFile(filepath.Join(compat, "compat_test.vare"))
		if err != nil {
			t.Fatal(err)
		}
		walk := gen(t, "read", abs(filepath.Join(compat, "go-walk.destiny")))
		golden(t, "go-walk.txt", walk)
		if !bytes.Contains(walk, []byte("\ntake 2: ticks 14 to 21, start {")) {
			t.Errorf("the Go package reads no third take from go-walk.destiny:\n%s", walk)
		}
		// The whole answer, to the letter: the takes, their start values and every input.
		if !bytes.Contains(tests, walk) {
			t.Errorf("compat_test.vare does not expect what the Go package answers for go-walk.destiny:\n%s", walk)
		}
	})

	t.Run("the Go package reads what Varemara writes", func(t *testing.T) {
		got := gen(t, "read", abs(filepath.Join(root, "testdata", "run", "10.7-recording", "want.txt")))
		golden(t, "varemara.txt", got)
	})

	t.Run("the Go package reads the tape that Varemara writes", func(t *testing.T) {
		got := gen(t, "read", abs(filepath.Join(root, "testdata", "run", "10.8-tape", "want.txt")))
		golden(t, "varemara-tape.txt", got)
		// The program is the walk of go-walk.destiny, so the tape that
		// the Go package reads from it is the one of its own recording:
		// every line from the first take on.
		walk, err := os.ReadFile(filepath.Join("testdata", "go-walk.txt"))
		if err != nil {
			t.Fatal(err)
		}
		tape := func(answer []byte) []byte {
			at := bytes.Index(answer, []byte("\ntake 0: "))
			if at < 0 {
				t.Fatalf("an answer without takes:\n%s", answer)
			}
			return answer[at:]
		}
		if !bytes.Equal(tape(got), tape(walk)) {
			t.Errorf("the tape of the recording of Varemara:%s\nwant that of the Go package:%s", tape(got), tape(walk))
		}
	})

	t.Run("the Go package reads a tree as JSON, and Varemara one of the Go package", func(t *testing.T) {
		program := filepath.Join(root, "testdata", "run", "26.8-tree-json")
		out, err := os.ReadFile(filepath.Join(program, "want.txt"))
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(string(out), "\n")
		// after returns the n lines of the output that follow the heading.
		after := func(heading string, n int) []string {
			for i, line := range lines {
				if line == heading && i+n < len(lines) {
					return lines[i+1 : i+1+n]
				}
			}
			t.Fatalf("the output of the program has no %d lines after %q", n, heading)
			return nil
		}
		read := func(line string) []byte {
			path := filepath.Join(t.TempDir(), "line.destiny")
			if err := os.WriteFile(path, []byte(line+"\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			return gen(t, "read", path)
		}
		golden(t, "varemara-json.txt", read(after("== the tree", 1)[0]))

		given, err := os.ReadFile(filepath.Join(program, "go_lines.vare"))
		if err != nil {
			t.Fatal(err)
		}
		names := []string{"go-zoo.destiny", "go-walk.destiny"}
		ours := after("== the lines of the Go package, written by Varemara", len(names))
		for i, name := range names {
			recording, err := os.ReadFile(filepath.Join(compat, name))
			if err != nil {
				t.Fatal(err)
			}
			line, _, _ := strings.Cut(string(recording), "\n")
			if !bytes.Contains(given, []byte("`"+line+"`")) {
				t.Errorf("go_lines.vare does not have the first line of %s", name)
			}
			if theirs, again := read(line), read(ours[i]); !bytes.Equal(again, theirs) {
				t.Errorf("the line of %s that Varemara read and wrote again:\n%s\nwant what the Go package reads from its own:\n%s", name, again, theirs)
			}
		}
	})
}
