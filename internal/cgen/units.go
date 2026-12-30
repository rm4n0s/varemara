package cgen

import (
	"slices"
	"strings"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/source"
)

// Unit is one selected source in a C project. File holds its position range
// even when no function or variable in the file survives lowering. Foreign C
// units have a disk input instead. Neither host path belongs in project text.
type Unit struct {
	Origins *Origins
	Package string
	File    *source.File
	Foreign string
	Support string // purpose for a compiler-synthesized unit
	Source  string // original module-relative identity
	Path    string // portable C destination
}

// ProjectPaths makes the unit destinations portable and sorts the units by
// destination. Input paths use slash separators and must be relative.
func ProjectPaths(units []Unit) error {
	// Find case conflicts among siblings before encoding. The order in
	// which the loader found the two spellings cannot pick a winner.
	spelling := make(map[string]string)
	for _, unit := range units {
		parent := ""
		for _, component := range strings.Split(unit.Path, "/") {
			if component == "" || component == "." || component == ".." || strings.ContainsAny(component, "\\\x00") {
				return errors.New(tagInvalidUnitPath, "invalid C project path", "path", unit.Path)
			}
			key := parent + strings.ToLower(component)
			if prev, ok := spelling[key]; ok && prev != component {
				spelling[key] = ""
			} else {
				spelling[key] = component
			}
			parent += component + "/"
		}
	}
	for i := range units {
		parts := strings.Split(units[i].Path, "/")
		parent := ""
		for j, component := range parts {
			key := parent + strings.ToLower(component)
			parts[j] = portableComponent(component, spelling[key] == "")
			parent += component + "/"
		}
		units[i].Path = strings.Join(parts, "/")
	}
	slices.SortFunc(units, func(a, b Unit) int { return strings.Compare(a.Path, b.Path) })
	seen := make(map[string]bool)
	for _, u := range units {
		// In sorted order a file at a directory prefix comes first.
		for i := 0; i < len(u.Path); i++ {
			if u.Path[i] == '/' && seen[u.Path[:i]] {
				return errors.New(tagUnitDirectoryClash, "C project file is also a directory", "path", u.Path[:i])
			}
		}
		if seen[u.Path] {
			return errors.New(tagDuplicateUnit, "two sources have the same C project path", "path", u.Path)
		}
		seen[u.Path] = true
	}
	return nil
}

// Percent-encode bytes outside the portable filename alphabet, including
// percent itself. Keep ordinary mixed-case names readable unless two siblings
// differ only in case. Encoding non-ASCII also avoids Unicode normalization.
func portableComponent(name string, fold bool) string {
	const hex = "0123456789ABCDEF"
	base, _, _ := strings.Cut(name, ".")
	base = strings.ToLower(base)
	device := base == "con" || base == "prn" || base == "aux" || base == "nul" ||
		len(base) == 4 && (base[:3] == "com" || base[:3] == "lpt") && base[3] >= '1' && base[3] <= '9'
	var b strings.Builder
	for i := 0; i < len(name); i++ {
		c := name[i]
		plain := c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c >= 'A' && c <= 'Z' && !fold ||
			c == '-' || c == '_' || c == '.' && i < len(name)-1
		if plain && (i != 0 || !device) {
			b.WriteByte(c)
		} else {
			b.WriteByte('%')
			b.WriteByte(hex[c>>4])
			b.WriteByte(hex[c&15])
		}
	}
	return b.String()
}

const (
	tagInvalidUnitPath    = "InvalidUnitPath"
	tagDuplicateUnit      = "DuplicateUnit"
	tagUnitDirectoryClash = "UnitDirectoryClash"
)
