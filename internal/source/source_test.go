package source

import (
	"bytes"
	stdErrors "errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"
)

func TestPosition(t *testing.T) {
	set := NewSet()
	a := set.Add(&File{Name: "a.vare", Content: []byte("ab\ncd\r\nef")})
	empty := set.Add(&File{Name: "empty.vare"})
	b := set.Add(&File{Name: "b.vare", Content: []byte("x\n")})

	tests := []struct {
		name string
		pos  Pos
		want Position
	}{
		{"start of the first file", a.Pos(0), Position{"a.vare", 1, 1}},
		{"second byte", a.Pos(1), Position{"a.vare", 1, 2}},
		{"the newline belongs to its line", a.Pos(2), Position{"a.vare", 1, 3}},
		{"start of the second line", a.Pos(3), Position{"a.vare", 2, 1}},
		{"carriage return", a.Pos(5), Position{"a.vare", 2, 3}},
		{"after \\r\\n", a.Pos(7), Position{"a.vare", 3, 1}},
		{"last byte", a.Pos(8), Position{"a.vare", 3, 2}},
		{"end of the file", a.Pos(9), Position{"a.vare", 3, 3}},
		{"an offset beyond the end is clamped", a.Pos(99), Position{"a.vare", 3, 3}},
		{"a negative offset is clamped", a.Pos(-5), Position{"a.vare", 1, 1}},
		{"empty file", empty.Pos(0), Position{"empty.vare", 1, 1}},
		{"start of the third file", b.Pos(0), Position{"b.vare", 1, 1}},
		{"after the final newline", b.Pos(2), Position{"b.vare", 2, 1}},
		{"no position", NoPos, Position{}},
		{"outside every file", Pos(10_000), Position{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := set.Position(tt.pos); got != tt.want {
				t.Errorf("Position(%d) = %+v, want %+v", tt.pos, got, tt.want)
			}
		})
	}
}

func TestSetFileAndOffset(t *testing.T) {
	set := NewSet()
	if set.File(1) != nil || set.Offset(1) != -1 {
		t.Fatal("an empty set resolved a position")
	}
	a := set.Add(&File{Name: "a.vare", Content: []byte("abc")})
	b := set.Add(&File{Name: "b.vare", Content: []byte("de")})

	tests := []struct {
		name       string
		pos        Pos
		wantFile   *File
		wantOffset int
	}{
		{"first byte of a", a.Pos(0), a, 0},
		{"end of a", a.Pos(3), a, 3},
		{"first byte of b", b.Pos(0), b, 0},
		{"end of b", b.Pos(2), b, 2},
		{"no position", NoPos, nil, -1},
		{"outside", Pos(500), nil, -1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := set.File(tt.pos); got != tt.wantFile {
				t.Errorf("File = %v, want %v", got, tt.wantFile)
			}
			if got := set.Offset(tt.pos); got != tt.wantOffset {
				t.Errorf("Offset = %d, want %d", got, tt.wantOffset)
			}
		})
	}
	if len(set.Files()) != 2 || a.Base() != 0 || b.Base() != 4 || a.Size() != 3 {
		t.Errorf("files = %d, bases = %d, %d, size = %d", len(set.Files()), a.Base(), b.Base(), a.Size())
	}
}

func TestFileLine(t *testing.T) {
	set := NewSet()
	set.Add(&File{Name: "first.vare", Content: []byte("x\ny\n")})
	f := set.Add(&File{Name: "f.vare", Content: []byte("ab\ncd\n\nef")})
	tests := []struct {
		offset int
		want   int
	}{
		{0, 1}, {2, 1}, {3, 2}, {5, 2}, {6, 3}, {7, 4}, {9, 4},
	}
	for _, tt := range tests {
		if got := f.Line(f.Pos(tt.offset)); got != tt.want {
			t.Errorf("Line(offset %d) = %d, want %d", tt.offset, got, tt.want)
		}
	}
	if got := f.Line(NoPos); got != 1 {
		t.Errorf("Line(NoPos) = %d, want 1 (clamped)", got)
	}
	if got := f.Line(Pos(10_000)); got != 4 {
		t.Errorf("Line(beyond the end) = %d, want 4 (clamped)", got)
	}
}

// covers: VR-1230
func TestFileColumn(t *testing.T) {
	set := NewSet()
	set.Add(&File{Name: "first.vare", Content: []byte("x\ny\n")})
	f := set.Add(&File{Name: "f.vare", Content: []byte("ab\ncd\n\nef")})
	tests := []struct {
		offset int
		want   int
	}{
		{0, 1}, {1, 2}, {2, 3}, {3, 1}, {5, 3}, {6, 1}, {7, 1}, {8, 2}, {9, 3},
	}
	for _, tt := range tests {
		pos := f.Pos(tt.offset)
		if got := f.Column(pos); got != tt.want {
			t.Errorf("Column(offset %d) = %d, want %d", tt.offset, got, tt.want)
		}
		if p := set.Position(pos); p.Line != f.Line(pos) || p.Col != f.Column(pos) {
			t.Errorf("offset %d: Line and Column give %d:%d, the set gives %d:%d", tt.offset, f.Line(pos), f.Column(pos), p.Line, p.Col)
		}
	}
	if got := f.Column(NoPos); got != 1 {
		t.Errorf("Column(NoPos) = %d, want 1 (clamped)", got)
	}
	if got := f.Column(Pos(10_000)); got != 3 {
		t.Errorf("Column(beyond the end) = %d, want 3 (clamped)", got)
	}
}

func TestPositionString(t *testing.T) {
	tests := []struct {
		pos  Position
		want string
	}{
		{Position{"a.vare", 3, 7}, "a.vare:3:7"},
		{Position{}, "-"},
	}
	for _, tt := range tests {
		if got := tt.pos.String(); got != tt.want {
			t.Errorf("%+v.String() = %q, want %q", tt.pos, got, tt.want)
		}
	}
}

func TestDiagnosticsSortAndPrint(t *testing.T) {
	set := NewSet()
	b := set.Add(&File{Name: "b.vare", Content: []byte("one\ntwo\n")})
	a := set.Add(&File{Name: "a.vare", Content: []byte("one\ntwo\n")})

	var diags Diagnostics
	diags.Add(b.Pos(4), "second line of b")
	diags.Add(a.Pos(5), "z: later column of %s", "a")
	diags.Add(a.Pos(4), "y: same place, later message")
	diags.Add(a.Pos(4), "x: same place")
	diags.Add(a.Pos(0), "first line of a")
	diags.Add(a.Pos(4), "x: same place") // a duplicate, removed by Sort
	diags.Add(NoPos, "no position")

	diags.Sort(set)
	var out bytes.Buffer
	if err := diags.Print(&out, set); err != nil {
		t.Fatal(err)
	}
	want := strings.Join([]string{
		"-: no position",
		"a.vare:1:1: first line of a",
		"a.vare:2:1: x: same place",
		"a.vare:2:1: y: same place, later message",
		"a.vare:2:2: z: later column of a",
		"b.vare:2:1: second line of b",
		"",
	}, "\n")
	if out.String() != want {
		t.Errorf("Print wrote:\n%s\nwant:\n%s", out.String(), want)
	}
	if diags.Len() != 6 || len(diags.List()) != 6 {
		t.Errorf("Len = %d, want 6", diags.Len())
	}
}

func TestDiagnosticsAppendWithDisplayName(t *testing.T) {
	set := NewSet()
	file := set.Add(&File{Name: "source.vare", Content: []byte("a\nb")})
	for _, tt := range []struct{ file, want string }{
		{"", "source.vare"},
		{"std:sort/sort.vare", "std:sort/sort.vare"},
	} {
		t.Run(tt.want, func(t *testing.T) {
			var all, other Diagnostics
			all.Add(file.Pos(0), "first")
			other.AddIn(tt.file, file.Pos(2), "missing %s", "value")
			all.Append(&other)
			var out bytes.Buffer
			if err := all.Print(&out, set); err != nil {
				t.Fatal(err)
			}
			want := "source.vare:1:1: first\n" + tt.want + ":2:1: missing value\n"
			if out.String() != want {
				t.Errorf("Print = %q, want %q", out.String(), want)
			}
		})
	}
}

func TestDiagnosticsPrintLimit(t *testing.T) {
	set := NewSet()
	f := set.Add(&File{Name: "f.vare", Content: []byte(strings.Repeat("x\n", 100))})

	tests := []struct {
		count     int
		wantLines int
		wantLast  string
	}{
		{0, 0, ""},
		{MaxPrinted - 1, MaxPrinted - 1, fmt.Sprintf("f.vare:%d:1: mistake", MaxPrinted-1)},
		{MaxPrinted, MaxPrinted, fmt.Sprintf("f.vare:%d:1: mistake", MaxPrinted)},
		{MaxPrinted + 1, MaxPrinted + 1, "too many errors"},
		{MaxPrinted + 30, MaxPrinted + 1, "too many errors"},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprint(tt.count), func(t *testing.T) {
			var diags Diagnostics
			for i := range tt.count {
				diags.Add(f.Pos(2*i), "mistake")
			}
			var out bytes.Buffer
			if err := diags.Print(&out, set); err != nil {
				t.Fatal(err)
			}
			lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
			if out.Len() == 0 {
				lines = nil
			}
			if len(lines) != tt.wantLines {
				t.Fatalf("printed %d lines, want %d", len(lines), tt.wantLines)
			}
			if tt.wantLines > 0 && lines[len(lines)-1] != tt.wantLast {
				t.Errorf("last line = %q, want %q", lines[len(lines)-1], tt.wantLast)
			}
		})
	}
}

// failingWriter fails every write after the first ok ones.
type failingWriter struct{ ok int }

var errWrite = stdErrors.New("write failed")

func (w *failingWriter) Write(p []byte) (int, error) {
	if w.ok > 0 {
		w.ok--
		return len(p), nil
	}
	return 0, errWrite
}

func TestDiagnosticsPrintWriteFailed(t *testing.T) {
	set := NewSet()
	f := set.Add(&File{Name: "f.vare", Content: []byte(strings.Repeat("x\n", 100))})

	tests := []struct {
		name  string
		count int
		ok    int // writes that succeed before the failure
	}{
		{"the first diagnostic", 1, 0},
		{"the too-many-errors line", MaxPrinted + 1, MaxPrinted},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var diags Diagnostics
			for i := range tt.count {
				diags.Add(f.Pos(2*i), "mistake")
			}
			err := diags.Print(&failingWriter{ok: tt.ok}, set)
			appErr, ok := errors.FromError(err)
			if !ok {
				t.Fatalf("expected *errors.Error, got %T: %v", err, err)
			}
			if !appErr.HasRoute("Diagnostics.Print.DiagnosticsWriteFailed") {
				t.Errorf("unexpected failure path: %s", appErr.Route())
			}
			if !errors.Is(err, errWrite) {
				t.Errorf("the writer's error is not the cause: %v", err)
			}
		})
	}
}

// covers: VR-0001
func TestReadFile(t *testing.T) {
	dir := t.TempDir()
	good := filepath.Join(dir, "good.vare")
	bad := filepath.Join(dir, "bad.vare")
	missing := filepath.Join(dir, "missing.vare")
	if err := os.WriteFile(good, []byte("package main\n// καλημέρα\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bad, []byte("package main\n\xff\xfe\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	t.Run("a valid file", func(t *testing.T) {
		f, err := ReadFile(good)
		if err != nil {
			t.Fatal(err)
		}
		if f.Name != good || string(f.Content) != "package main\n// καλημέρα\n" {
			t.Errorf("file = %q %q", f.Name, f.Content)
		}
	})

	failures := []struct {
		name      string
		path      string
		wantTag   string
		wantRoute string
	}{
		{"a missing file", missing, TagSourceReadFailed, "ReadFile.SourceReadFailed"},
		{"a file that is not UTF-8", bad, TagSourceNotUTF8, "ReadFile.SourceNotUTF8"},
	}
	for _, tt := range failures {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ReadFile(tt.path)
			appErr, ok := errors.FromError(err)
			if !ok {
				t.Fatalf("expected *errors.Error, got %T: %v", err, err)
			}
			if appErr.Tag != tt.wantTag {
				t.Errorf("tag = %q, want %q", appErr.Tag, tt.wantTag)
			}
			if !appErr.HasRoute(tt.wantRoute) {
				t.Errorf("unexpected failure path: %s", appErr.Route())
			}
			if appErr.Metadata["file"] != tt.path {
				t.Errorf("metadata = %v", appErr.Metadata)
			}
		})
	}
}

// TestRenamed: the files of the other set have the names given, and a position
// is the same place in both.
func TestRenamed(t *testing.T) {
	set := NewSet()
	set.Add(&File{Name: "/home/a.vare", Content: []byte("one\ntwo\n")})
	second := set.Add(&File{Name: "/home/b.vare", Content: []byte("three\nfour\n")})
	other := set.Renamed(filepath.Base)
	for _, tt := range []struct {
		at        Pos
		was, want string
	}{
		{Pos(1), "/home/a.vare:1:1", "a.vare:1:1"},
		{second.Pos(8), "/home/b.vare:2:3", "b.vare:2:3"},
		{NoPos, "-", "-"},
	} {
		if was, got := set.Position(tt.at).String(), other.Position(tt.at).String(); was != tt.was || got != tt.want {
			t.Errorf("position %d is %s and %s, want %s and %s", tt.at, was, got, tt.was, tt.want)
		}
	}
	third := other.Add(&File{Name: "c.vare", Content: []byte("x")})
	if got := other.Position(third.Pos(0)).String(); got != "c.vare:1:1" || len(set.Files()) != 2 {
		t.Errorf("a file added to the other set is at %s, and the first set has %d files", got, len(set.Files()))
	}
}
