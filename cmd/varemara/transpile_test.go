package main

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// covers: VR-3479 VR-3490
func TestTranspileCommand(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	put := func(name, content string) {
		t.Helper()
		if err := os.WriteFile(name, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	read := func(name string) string {
		t.Helper()
		b, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	put("vare.mod", "module example.org/app\n")
	put("main.vare", "//vare:build green\n\npackage main\nfunc main() { println(42) }\n")
	target := runtime.GOOS + "/" + runtime.GOARCH
	for _, tt := range []struct {
		args string
		code int
		has  string
	}{
		{"-h", 0, "-keep"},
		{"--help", 0, "-line"},
		{"", 2, "cmdTranspile.TranspileUsage"},
		{"-o out x y", 2, "cmdTranspile.TranspileUsage"},
		{"-o out -checked", 2, "cmdTranspile.BuildUsage"},
		{"-o out -backend native", 2, "cmdTranspile.BuildUsage"},
		{"-o out -exec sh", 2, "cmdTranspile.BuildUsage"},
		{"-o out -lib object", 2, "-lib takes"},
		{"-o out -target freestanding/amd64", 2, "Transpile.UnsupportedExport"},
		{"-o out -tags green -target " + target + " -release -line -no-simd", 0, ""},
		{"-o out -tags green", 2, "export destination"},
		{"-o . -tags green", 2, "export destination"},
		{"-o clean -tags green .", 0, ""},
	} {
		var out, errs bytes.Buffer
		code := run(append([]string{"transpile"}, strings.Fields(tt.args)...), &out, &errs)
		if code != tt.code || !strings.Contains(out.String()+errs.String(), tt.has) {
			t.Fatalf("%s: code %d: %s%s", tt.args, code, &out, &errs)
		}
	}
	if !strings.Contains(read("out/main/main.c"), "#line") || strings.Contains(read("clean/main/main.c"), "#line") {
		t.Error("line mapping")
	}
	for _, key := range []string{target, `"release": true`, `"noSimd": true`} {
		if !strings.Contains(read("out/sources.json"), key) {
			t.Error(key)
		}
	}
	put("out/main/main.c", "edited")
	var buf bytes.Buffer
	if run([]string{"transpile", "-o", "out", "-tags", "green"}, &buf, &buf) != exitError || read("out/main/main.c") != "edited" {
		t.Fatal("overwrote edits")
	}
	put("main.vare", "package main\n\n//vare:export add\nfunc Add(n int64) int64 { return n+1 }\n")
	if err := os.Mkdir("lib", 0700); err != nil {
		t.Fatal(err)
	}
	if run([]string{"transpile", "-o", "lib", "-lib", "static", "."}, &buf, &buf) != exitOK || !strings.Contains(read("lib/include/program.h"), "add") {
		t.Fatal(buf.String())
	}
	put("main.vare", "package main\nfunc main(){ unknown() }\n")
	if run([]string{"transpile", "-o", "bad", "."}, &buf, &buf) != exitDiagnostics || !strings.Contains(buf.String(), "unknown") {
		t.Fatal(buf.String())
	}
	if _, err := os.Stat(filepath.Join(dir, "bad")); !os.IsNotExist(err) {
		t.Fatalf("published invalid program: %v", err)
	}
}
