package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/rm4n0s/varemara/internal/testutil"
)

var update = flag.Bool("update", false, "rewrite the golden file")

// TestGolden checks that a seed gives the program that it gave on another
// machine.
func TestGolden(t *testing.T) {
	const path = "testdata/seed-7.vare"
	got := generate(7, 30, false)
	if got != generate(7, 30, false) {
		t.Fatal("the same seed gives two programs")
	}
	if *update {
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Errorf("the seed 7 gives another program than %s:\n%s", path, got)
	}
	if generate(8, 30, false) == got {
		t.Error("the seeds 7 and 8 give one program")
	}
}

// TestSource checks the first numbers of SplitMix64 for the seed 0, as its
// authors give them.
func TestSource(t *testing.T) {
	s := source{}
	for i, want := range []uint64{0xe220a8397b1dcdaf, 0x6e789e6aa1b965f4, 0x06c45d188009454f} {
		if got := s.next(); got != want {
			t.Errorf("number %d is %#x, want %#x", i, got, want)
		}
	}
}

// compile builds a program natively. A mistake that the compiler finds is one of the
// generator.
func compile(t *testing.T, compiler, file, bin string) {
	t.Helper()
	if out, err := exec.Command(compiler, "build", "-backend", "native", "-no-cache", "-o", bin, file).CombinedOutput(); err != nil {
		t.Fatalf("the program is not valid: %v\n%s", err, out)
	}
}

// result is what a program printed and how it ended.
func result(t *testing.T, name string, args ...string) (string, int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		t.Fatalf("%s runs for more than 10 seconds", name)
	}
	if _, isExit := err.(*exec.ExitError); err != nil && !isExit {
		t.Fatal(err)
	}
	return string(out), cmd.ProcessState.ExitCode()
}

// TestPrograms builds and runs the programs of 500 seeds: each one is valid, ends,
// and does the same twice. So do 60 large ones, whose functions call each other in
// loops: they end soon because the generator counts what a call costs.
func TestPrograms(t *testing.T) {
	compiler := testutil.BuildCompiler(t)
	for _, tt := range []struct {
		size  int
		seeds uint64
	}{{100, 500}, {1000, 60}} {
		for seed := range tt.seeds {
			t.Run(fmt.Sprintf("%d/%d", tt.size, seed), func(t *testing.T) {
				t.Parallel()
				testProgram(t, compiler, generate(seed, tt.size, false))
			})
		}
	}
}

func testProgram(t *testing.T, compiler, text string) {
	t.Helper()
	dir := t.TempDir()
	file, bin := filepath.Join(dir, "main.vare"), filepath.Join(dir, "program")
	if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	compile(t, compiler, file, bin)
	out, code := result(t, bin)
	if again, code2 := result(t, bin); again != out || code2 != code {
		t.Errorf("the program does two things")
	}
	switch {
	case code == 0 && strings.Contains("\n"+out, "\ncheck "):
	case code == 2 && strings.Contains(out, "panic: "):
	default:
		t.Errorf("the program ends with %d:\n%s", code, out)
	}
}

// TestGo runs programs in Go too, which means the same by them: the two compilers
// have nothing in common. A panic ends the comparison, since its text is another
// one.
func TestGo(t *testing.T) {
	compiler := testutil.BuildCompiler(t)
	for seed := range uint64(60) {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			text := []byte(generate(seed, 100, true))
			for _, name := range []string{"main.vare", "main.go"} {
				if err := os.WriteFile(filepath.Join(dir, name), text, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			ours, theirs := filepath.Join(dir, "ours"), filepath.Join(dir, "theirs")
			compile(t, compiler, filepath.Join(dir, "main.vare"), ours)
			if out, err := exec.Command("go", "build", "-o", theirs, filepath.Join(dir, "main.go")).CombinedOutput(); err != nil {
				t.Fatalf("%v\n%s", err, out)
			}
			got, code := result(t, ours)
			want, code2 := result(t, theirs)
			got, _, _ = strings.Cut(got, "panic: ")
			want, _, _ = strings.Cut(want, "panic: ")
			if got != want || code != code2 {
				t.Errorf("the program prints\n%sand in Go\n%s(%d and %d)", got, want, code, code2)
			}
		})
	}
}

// TestKinds checks that the generator reaches what it is made for.
func TestKinds(t *testing.T) {
	var all strings.Builder
	for seed := range uint64(300) {
		all.WriteString(generate(seed, 100, false))
	}
	text := all.String()
	for _, want := range []string{
		"int8(", "int16(", "int32(", "int64(", "uint8(", "uint16(", "uint32(", "uint64(", "-9223372036854775808", "18446744073709551615",
		" + ", " - ", " * ", " / ", " % ", " & ", " | ", " ^ ", " &^ ", " << ", " >> ", "min(", "max(", "&& ", "|| ", "!v",
		" == ", " != ", " < ", " <= ", " > ", " >= ", "++\n", "--\n", " += ", " -= ", " *= ", " /= ", " %= ", " &= ", " |= ", " ^= ", " &^= ", " <<= ", " >>= ",
		"for range ", " := range ", "break\n", "continue\n", "break L", "continue L", "} else if ", "} else {", "switch {", "switch v", "switch (", "default:",
		"type S1 struct", "S1{", "]int{", "const C", ") (", "return ", "\t{\n",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("300 programs have no %q", want)
		}
	}
}

// TestSize checks that a program has about as many statements as it was asked
// for, and that most of them are not in one that never runs.
func TestSize(t *testing.T) {
	for _, size := range []int{1, 20, 100, 400} {
		lines := 0
		for seed := range uint64(40) {
			lines += strings.Count(generate(seed, size, false), "\n")
		}
		if per := lines / 40; per < size || per > 60+12*size {
			t.Errorf("a program of the size %d has %d lines", size, per)
		}
	}
}
