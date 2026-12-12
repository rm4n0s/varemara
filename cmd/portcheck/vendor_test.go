package main

import (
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
