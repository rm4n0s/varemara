package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"

	"github.com/rm4n0s/errors"
)

// ownPackage reports whether the table of the README.md of the library in
// stdDir says of the package with the import path that it is Varemara's
// own: its row has these words at the start of the column "From". A
// directory of packages without a README.md has none of its own.
func ownPackage(stdDir, path string) (bool, error) {
	data, err := os.ReadFile(filepath.Join(stdDir, "README.md"))
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, errors.NewErr(tagReadmeReadFailed, err).SetMetadata("dir", stdDir)
	}
	row := []byte("| `" + path + "` |")
	for _, line := range bytes.Split(data, []byte("\n")) {
		if !bytes.HasPrefix(line, row) {
			continue
		}
		// "", the package, the tier, where it is from, ...
		cells := strings.Split(string(line), "|")
		return len(cells) > 3 && strings.HasPrefix(strings.TrimSpace(cells[3]), "Varemara's own"), nil
	}
	return false, nil
}
