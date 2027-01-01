package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// TestGoPath: a package of golang.org/x/crypto is found in Go's copy of it,
// and only when Go has none of that name under crypto.
func TestGoPath(t *testing.T) {
	goDir := t.TempDir()
	vendor := filepath.Join(goDir, "vendor", "golang.org", "x", "crypto")
	for _, dir := range []string{
		filepath.Join(goDir, "crypto", "aes"),
		filepath.Join(vendor, "aes"),
		filepath.Join(vendor, "chacha20"),
	} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for path, want := range map[string]string{
		"crypto/aes":      filepath.Join(goDir, "crypto", "aes"),
		"crypto/chacha20": filepath.Join(vendor, "chacha20"),
		"crypto/none":     filepath.Join(goDir, "crypto", "none"),
		"chacha20":        filepath.Join(goDir, "chacha20"),
	} {
		if got := goPath(goDir, path); got != want {
			t.Errorf("goPath(%q) = %s, want %s", path, got, want)
		}
	}
}

// TestGoPathOfInnerPackage: an inner package of crypto that Go has in its
// cryptographic module is found there, before a vendored one of the same name,
// and one that Go has under crypto/internal itself stays there.
func TestGoPathOfInnerPackage(t *testing.T) {
	goDir := t.TempDir()
	internal := filepath.Join(goDir, "crypto", "internal")
	fips := filepath.Join(internal, "fips140")
	vendor := filepath.Join(goDir, "vendor", "golang.org", "x", "crypto", "internal")
	for _, dir := range []string{
		filepath.Join(internal, "rand"),
		filepath.Join(fips, "rand"),
		filepath.Join(fips, "aes", "gcm"),
		filepath.Join(fips, "alias"),
		filepath.Join(vendor, "alias"),
		filepath.Join(vendor, "poly1305"),
	} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, test := range []struct{ path, want string }{
		{"crypto/internal/rand", filepath.Join(internal, "rand")},
		{"crypto/internal/aes/gcm", filepath.Join(fips, "aes", "gcm")},
		{"crypto/internal/alias", filepath.Join(fips, "alias")},
		{"crypto/internal/poly1305", filepath.Join(vendor, "poly1305")},
		{"crypto/internal/none", filepath.Join(internal, "none")},
		{"crypto/aes", filepath.Join(goDir, "crypto", "aes")},
	} {
		if got := goPath(goDir, test.path); got != test.want {
			t.Errorf("goPath(%q) = %s, want %s", test.path, got, test.want)
		}
	}
}

// TestVendored runs the command on a package that Go has among its vendored
// ones only, as crypto/cryptobyte, with a test file that comes from the module
// of golang.org/x itself.
func TestVendored(t *testing.T) {
	root := t.TempDir()
	const head = "// Copyright 2017 The Go Authors. All rights reserved.\n// Use of this source code is governed by a BSD-style\n// license that can be found in the LICENSE file.\n"
	for path, text := range map[string]string{
		"src/vendor/golang.org/x/crypto/cb/cb.go": head + "\npackage cb\n\nfunc Here() {}\n\nfunc Away() {}\n",
		"std/crypto/cb/cb.vare":                   head + "//\n// Ported to Varemara from Go 1.27.3, src/vendor/golang.org/x/crypto/cb/cb.go.\n\npackage cb\n\nfunc Here() {}\n",
		"std/crypto/cb/cb_test.vare":              head + "//\n// Ported to Varemara from golang.org/x/crypto v0.59.0, cb/cb_test.go.\n\npackage cb\n",
	} {
		file := filepath.Join(root, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var stdout, stderr bytes.Buffer
	args := []string{"-go", filepath.Join(root, "src"), "-std", filepath.Join(root, "std"), "crypto/cb"}
	code := run(args, &stdout, &stderr)
	want := "missing: Away is neither in " + filepath.Join(root, "std", "crypto", "cb") + " nor named in its PORT.md\n"
	if code != exitFindings || stdout.String() != want || stderr.Len() != 0 {
		t.Errorf("exit code %d\n%s%swant:\n%s", code, stdout.String(), stderr.String(), want)
	}
}

// TestFixedSource verifies both a standard checkout and an explicit -go root.
func TestFixedSource(t *testing.T) {
	root := t.TempDir()
	for _, tc := range []struct{ base, want string }{
		{filepath.Join(root, "go", "src"), filepath.Join(root, "x-image", "math", "fixed")},
		{filepath.Join(root, "custom"), filepath.Join(root, "custom", "math", "fixed")},
	} {
		if err := os.MkdirAll(tc.want, 0o755); err != nil {
			t.Fatal(err)
		}
		if got := goPath(tc.base, "math/fixed"); got != tc.want {
			t.Errorf("%s: got %s want %s", tc.base, got, tc.want)
		}
	}
}
