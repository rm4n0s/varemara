// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// Ported from golang.org/x/mod/semver (Go 1.27.3, src/cmd/vendor/golang.org/x/mod/semver/semver.go):
// the parts that decide what a version is and how two are ordered (the
// functions parseInt, parsePrerelease, comparePrerelease, nextIdent and their
// helpers are Go's). Changed: Varemara's versions are the tags of SPEC §25.7,
// vMAJOR.MINOR.PATCH with an optional part after "-", so the shorthands vMAJOR
// and vMAJOR.MINOR and the build metadata "+BUILD" are not versions here.

package mod

import (
	"slices"
	"strings"
)

// A parsedVersion is the parts of a version.
type parsedVersion struct {
	major      string
	minor      string
	patch      string
	prerelease string // with its "-"; "" for none
}

// IsVersion reports whether v is a version: "v", three numbers with "." between
// them and without a leading zero, and an optional "-" and dot-separated
// identifiers of letters, digits and "-" (a number among them without a leading
// zero).
func IsVersion(v string) bool {
	_, ok := parseVersion(v)
	return ok
}

// Major returns the major number of the version with its "v": "v2" for
// "v2.1.0". It is "" for a string that is no version.
func Major(v string) string {
	p, ok := parseVersion(v)
	if !ok {
		return ""
	}
	return v[:1+len(p.major)]
}

// Prerelease returns the part of the version after the patch number, with its
// "-": "-pre" for "v2.1.0-pre". It is "" for a version that has none and for a
// string that is no version.
func Prerelease(v string) string {
	p, ok := parseVersion(v)
	if !ok {
		return ""
	}
	return p.prerelease
}

// CompareVersions returns -1, 0 or +1 as v is lower than, as high as or higher
// than w in the order of versions: the numbers one by one, and a version with a
// part after "-" lower than the same without it. A string that is no version is
// lower than any version, and all of them are equal.
func CompareVersions(v, w string) int {
	pv, ok1 := parseVersion(v)
	pw, ok2 := parseVersion(w)
	if !ok1 && !ok2 {
		return 0
	}
	if !ok1 {
		return -1
	}
	if !ok2 {
		return +1
	}
	if c := compareInt(pv.major, pw.major); c != 0 {
		return c
	}
	if c := compareInt(pv.minor, pw.minor); c != 0 {
		return c
	}
	if c := compareInt(pv.patch, pw.patch); c != 0 {
		return c
	}
	return comparePrerelease(pv.prerelease, pw.prerelease)
}

// SortVersions sorts the versions in the order of CompareVersions, and equal
// ones by their text.
func SortVersions(list []string) {
	slices.SortFunc(list, func(a, b string) int {
		if c := CompareVersions(a, b); c != 0 {
			return c
		}
		return strings.Compare(a, b)
	})
}

func parseVersion(v string) (p parsedVersion, ok bool) {
	if v == "" || v[0] != 'v' {
		return
	}
	p.major, v, ok = parseInt(v[1:])
	if !ok {
		return
	}
	if v == "" || v[0] != '.' {
		return p, false
	}
	p.minor, v, ok = parseInt(v[1:])
	if !ok {
		return
	}
	if v == "" || v[0] != '.' {
		return p, false
	}
	p.patch, v, ok = parseInt(v[1:])
	if !ok {
		return
	}
	if len(v) > 0 && v[0] == '-' {
		p.prerelease, v, ok = parsePrerelease(v)
		if !ok {
			return
		}
	}
	if v != "" {
		return p, false
	}
	return p, true
}

func parseInt(v string) (t, rest string, ok bool) {
	if v == "" {
		return
	}
	if v[0] < '0' || '9' < v[0] {
		return
	}
	i := 1
	for i < len(v) && '0' <= v[i] && v[i] <= '9' {
		i++
	}
	if v[0] == '0' && i != 1 {
		return
	}
	return v[:i], v[i:], true
}

func parsePrerelease(v string) (t, rest string, ok bool) {
	// "A pre-release version MAY be denoted by appending a hyphen and
	// a series of dot separated identifiers immediately following the patch version.
	// Identifiers MUST comprise only ASCII alphanumerics and hyphen [0-9A-Za-z-].
	// Identifiers MUST NOT be empty. Numeric identifiers MUST NOT include leading zeroes."
	if v == "" || v[0] != '-' {
		return
	}
	i := 1
	start := 1
	for i < len(v) {
		if !isIdentChar(v[i]) && v[i] != '.' {
			return
		}
		if v[i] == '.' {
			if start == i || isBadNum(v[start:i]) {
				return
			}
			start = i + 1
		}
		i++
	}
	if start == i || isBadNum(v[start:i]) {
		return
	}
	return v[:i], v[i:], true
}

func isIdentChar(c byte) bool {
	return 'A' <= c && c <= 'Z' || 'a' <= c && c <= 'z' || '0' <= c && c <= '9' || c == '-'
}

func isBadNum(v string) bool {
	i := 0
	for i < len(v) && '0' <= v[i] && v[i] <= '9' {
		i++
	}
	return i == len(v) && i > 1 && v[0] == '0'
}

func isNum(v string) bool {
	i := 0
	for i < len(v) && '0' <= v[i] && v[i] <= '9' {
		i++
	}
	return i == len(v)
}

func compareInt(x, y string) int {
	if x == y {
		return 0
	}
	if len(x) < len(y) {
		return -1
	}
	if len(x) > len(y) {
		return +1
	}
	if x < y {
		return -1
	}
	return +1
}

func comparePrerelease(x, y string) int {
	// "When major, minor, and patch are equal, a pre-release version has
	// lower precedence than a normal version.
	// Example: 1.0.0-alpha < 1.0.0.
	// Precedence for two pre-release versions with the same major, minor,
	// and patch version MUST be determined by comparing each dot separated
	// identifier from left to right until a difference is found as follows:
	// identifiers consisting of only digits are compared numerically and
	// identifiers with letters or hyphens are compared lexically in ASCII
	// sort order. Numeric identifiers always have lower precedence than
	// non-numeric identifiers. A larger set of pre-release fields has a
	// higher precedence than a smaller set, if all of the preceding
	// identifiers are equal.
	// Example: 1.0.0-alpha < 1.0.0-alpha.1 < 1.0.0-alpha.beta <
	// 1.0.0-beta < 1.0.0-beta.2 < 1.0.0-beta.11 < 1.0.0-rc.1 < 1.0.0."
	if x == y {
		return 0
	}
	if x == "" {
		return +1
	}
	if y == "" {
		return -1
	}
	for x != "" && y != "" {
		x = x[1:] // skip - or .
		y = y[1:] // skip - or .
		var dx, dy string
		dx, x = nextIdent(x)
		dy, y = nextIdent(y)
		if dx != dy {
			ix := isNum(dx)
			iy := isNum(dy)
			if ix != iy {
				if ix {
					return -1
				}
				return +1
			}
			if ix {
				if len(dx) < len(dy) {
					return -1
				}
				if len(dx) > len(dy) {
					return +1
				}
			}
			if dx < dy {
				return -1
			}
			return +1
		}
	}
	if x == "" {
		return -1
	}
	return +1
}

func nextIdent(x string) (dx, rest string) {
	i := 0
	for i < len(x) && x[i] != '.' {
		i++
	}
	return x[:i], x[i:]
}
