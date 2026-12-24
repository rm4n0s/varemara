// Package std holds the standard library of Varemara: packages written in
// Varemara (.vare files), the runtime included (SPEC §16.6, §17). The
// compiler carries them inside itself and reads them from FS when a program
// imports one.
//
// FS names every file that the compiler carries (SPEC §16.7), so it is in a
// written file: a step that adds, renames or removes a file of the library
// runs "go generate ./std".
package std

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"slices"
	"strconv"

	"github.com/rm4n0s/errors"
)

//go:generate go run ../cmd/stdembed

// Hash returns the hash of a library, FS for the one that the compiler carries
// (SPEC §22.12), in hexadecimal: the SHA-256 of, for each file in the order of its
// path, byte by byte, the path, a zero byte, the number of its bytes in decimal
// digits, a zero byte, and its bytes. It fails with LibraryUnreadable.
func Hash(library fs.FS) (string, error) {
	var names []string
	err := fs.WalkDir(library, ".", func(name string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			names = append(names, name)
		}
		return err
	})
	if err != nil {
		return "", errors.NewErr(TagLibraryUnreadable, err)
	}
	// The order of a walk is that of the names in each directory: "a/b" comes
	// before "a-c" there, and behind it here.
	slices.Sort(names)
	h := sha256.New()
	for _, name := range names {
		content, err := fs.ReadFile(library, name)
		if err != nil {
			return "", errors.NewErr(TagLibraryUnreadable, err).SetMetadata("file", name)
		}
		h.Write([]byte(name + "\x00" + strconv.Itoa(len(content)) + "\x00"))
		h.Write(content)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// TagLibraryUnreadable is the tag of the error of Hash when a file or a directory
// of the library cannot be read.
const TagLibraryUnreadable = "LibraryUnreadable"
