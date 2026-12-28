//go:build !linux

package e2e

import (
	"os"
	"testing"
)

func openTerminal(t *testing.T) (*os.File, *os.File) {
	t.Helper()
	t.Skip("the Wine console test requires a Linux pseudo-terminal")
	return nil, nil
}
