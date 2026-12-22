package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	good := filepath.Join("..", "..", "check", "lowered", "testdata", "everything.low")
	bad := filepath.Join(t.TempDir(), "bad.low")
	text, err := os.ReadFile(good)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bad, bytes.Replace(text, []byte("return (%i &^ 1)"), []byte("return (%j &^ 1)"), 1), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name string
		args []string
		code int
		out  string
		err  string
	}{
		{"the version", []string{"-version"}, 0, "varecheck " + Version + "\n", ""},
		{"a file", []string{"-lowered", good}, 0, "5 functions, 4 tables of data, 1 entry\n", ""},
		{"a damaged file", []string{"-lowered", bad}, 2, "", bad + ": line 86: the function has no variable with the name: name j"},
		{"no such file", []string{"-lowered", bad + "x"}, 2, "", "no such file or directory"},
		{"nothing", nil, 2, "", "give -lowered <file>, or -version alone"},
		{"both", []string{"-version", "-lowered", good}, 2, "", "give -lowered <file>, or -version alone"},
		{"a file without its flag", []string{"-lowered", good, good}, 2, "", "give -lowered <file>, or -version alone"},
		{"an unknown flag", []string{"-raised", good}, 2, "", "flag provided but not defined: -raised"},
	} {
		t.Run(c.name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			code := run(c.args, &out, &errOut)
			if code != c.code || out.String() != c.out || !strings.Contains(errOut.String(), c.err) || (c.err == "") != (errOut.Len() == 0) {
				t.Errorf("exit code %d, output %q, error output %q", code, out.String(), errOut.String())
			}
		})
	}
}
