// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// Ported from Go 1.27.3, src/cmd/go/internal/mvs (mvs.go: BuildList, buildList;
// graph.go: Graph, NewGraph, Require, RequiredBy, Selected, BuildList, FindPath;
// the description of Reqs). Minimal Version Selection: see
// https://research.swtch.com/vgo-mvs. Changed: the module types are this
// package's (Version); the requirements of the modules are read one at a time,
// in order, not on ten threads, since they are read from the disk and the result
// is the same; an error of Reqs.Required is returned as it is, with its own tag,
// not wrapped in a BuildListError; and the functions that upgrade, downgrade and
// minimise a list (Req, Upgrade, UpgradeAll, Downgrade) are left out, with
// their tests: `varemara get` and `mod tidy` choose the versions that they write
// in the tool.

package mod

import (
	"fmt"
	"slices"
)

// A Version is a module at a version. The path of the module that a build is
// of has the version "" (it is higher than every other); a version "none" is
// lower than every other.
type Version struct {
	Path    string
	Version string
}

// String returns the path, and "@" and the version when there is one.
func (v Version) String() string {
	if v.Version == "" {
		return v.Path
	}
	return v.Path + "@" + v.Version
}

// A Reqs is the requirement graph on which Minimal Version Selection (MVS)
// operates.
//
// The version strings are opaque except for the special version "none". In
// particular, MVS does not assume that the version strings are semantic
// versions; instead, the Max method gives access to the comparison operation.
type Reqs interface {
	// Required returns the module versions explicitly required by m itself.
	// The caller must not modify the returned list.
	Required(m Version) ([]Version, error)

	// Max returns the maximum of v1 and v2 (it returns either v1 or v2)
	// in the module with path p.
	//
	// For all versions v, Max(v, "none") must be v,
	// and for the target passed as the first argument to MVS functions,
	// Max(target, v) must be target.
	//
	// Note that v1 < v2 can be written Max(v1, v2) != v1
	// and similarly v1 <= v2 can be written Max(v1, v2) == v2.
	Max(p, v1, v2 string) string
}

// BuildList returns the build list for the targets: the root vertices of a
// module requirement graph. For a build that is the module of the program,
// but this algorithm is not made for it: module paths and versions are treated
// as opaque values.
//
// reqs describes the module requirement graph and provides an opaque method
// for comparing versions.
//
// BuildList traverses the graph and returns a list containing the highest
// version for each visited module. The first elements of the returned list are
// the targets themselves; reqs.Max requires target.Version to compare higher
// than all other versions, so no other version can be selected. The remaining
// elements of the list are sorted by path.
//
// An error of reqs.Required stops the build list: the error that is returned is
// the one of the module that is the nearest to a target (the shortest chain of
// requirements), untouched, with its own tag.
func BuildList(targets []Version, reqs Reqs) ([]Version, error) {
	cmp := func(p, v1, v2 string) int {
		if reqs.Max(p, v1, v2) != v1 {
			return -1
		}
		if reqs.Max(p, v2, v1) != v2 {
			return 1
		}
		return 0
	}

	g := NewGraph(cmp, targets)
	errs := map[Version]error{} // (non-nil errors only)

	// Explore the graph, each module once, nearest first.
	queue := slices.Clone(targets)
	queued := map[Version]bool{}
	for _, t := range targets {
		queued[t] = true
	}
	for len(queue) > 0 {
		m := queue[0]
		queue = queue[1:]
		var required []Version
		var err error
		if m.Version != "none" {
			required, err = reqs.Required(m)
		}
		if err != nil {
			errs[m] = err
		}
		g.Require(m, required)
		for _, r := range required {
			if !queued[r] {
				queued[r] = true
				queue = append(queue, r)
			}
		}
	}

	// If there was an error, find the shortest path from the target to the
	// node where the error occurred, and report the error of that one.
	if len(errs) > 0 {
		errPath := g.FindPath(func(m Version) bool {
			return errs[m] != nil
		})
		if len(errPath) == 0 {
			panic("internal error: could not reconstruct path to module with error")
		}
		return nil, errs[errPath[len(errPath)-1]]
	}

	// The final list is the minimum version of each module found in the graph.
	list := g.BuildList()
	if vs := list[:len(targets)]; !slices.Equal(vs, targets) {
		panic(fmt.Sprintf("mistake: chose versions %+v instead of targets %+v", vs, targets))
	}
	return list, nil
}

// Graph implements an incremental version of the MVS algorithm, with the
// requirements pushed by the caller instead of pulled by the MVS traversal.
type Graph struct {
	cmp   func(p, v1, v2 string) int
	roots []Version

	required map[Version][]Version

	isRoot   map[Version]bool  // contains true for roots and false for reachable non-roots
	selected map[string]string // path → version
}

// NewGraph returns an incremental MVS graph containing only a set of root
// dependencies and using the given max function for version strings.
//
// The caller must ensure that the root slice is not modified while the Graph
// may be in use.
func NewGraph(cmp func(p, v1, v2 string) int, roots []Version) *Graph {
	g := &Graph{
		cmp:      cmp,
		roots:    slices.Clip(roots),
		required: make(map[Version][]Version),
		isRoot:   make(map[Version]bool),
		selected: make(map[string]string),
	}

	for _, m := range roots {
		g.isRoot[m] = true
		if g.cmp(m.Path, g.Selected(m.Path), m.Version) < 0 {
			g.selected[m.Path] = m.Version
		}
	}

	return g
}

// Require adds the information that module m requires all modules in reqs.
// The reqs slice must not be modified after it is passed to Require.
//
// m must be reachable by some existing chain of requirements from g's target,
// and Require must not have been called for it already.
//
// If any of the modules in reqs has the same path as g's target,
// the target must have higher precedence than the version in req.
func (g *Graph) Require(m Version, reqs []Version) {
	// To help catch disconnected-graph bugs, enforce that all required versions
	// are actually reachable from the roots (and therefore should affect the
	// selected versions of the modules they name).
	if _, reachable := g.isRoot[m]; !reachable {
		panic(fmt.Sprintf("%v is not reachable from any root", m))
	}

	// Truncate reqs to its capacity to avoid aliasing bugs if it is later
	// returned from RequiredBy and appended to.
	reqs = slices.Clip(reqs)

	if _, dup := g.required[m]; dup {
		panic(fmt.Sprintf("requirements of %v have already been set", m))
	}
	g.required[m] = reqs

	for _, dep := range reqs {
		// Mark dep reachable, regardless of whether it is selected.
		if _, ok := g.isRoot[dep]; !ok {
			g.isRoot[dep] = false
		}

		if g.cmp(dep.Path, g.Selected(dep.Path), dep.Version) < 0 {
			g.selected[dep.Path] = dep.Version
		}
	}
}

// RequiredBy returns the slice of requirements passed to Require for m, if any,
// with its capacity reduced to its length.
// If Require has not been called for m, RequiredBy(m) returns ok=false.
func (g *Graph) RequiredBy(m Version) (reqs []Version, ok bool) {
	reqs, ok = g.required[m]
	return reqs, ok
}

// Selected returns the selected version of the given module path.
//
// If no version is selected, Selected returns version "none".
func (g *Graph) Selected(path string) (version string) {
	v, ok := g.selected[path]
	if !ok {
		return "none"
	}
	return v
}

// BuildList returns the selected versions of all modules present in the Graph,
// beginning with the selected versions of each module path in the roots of g.
// The others follow, sorted by path.
func (g *Graph) BuildList() []Version {
	seenRoot := make(map[string]bool, len(g.roots))

	var list []Version
	for _, r := range g.roots {
		if seenRoot[r.Path] {
			// Multiple copies of the same root, with the same or different versions,
			// are a bit of a degenerate case: we will take the transitive
			// requirements of both roots into account, but only the higher one can
			// possibly be selected.
			continue
		}

		if v := g.Selected(r.Path); v != "none" {
			list = append(list, Version{Path: r.Path, Version: v})
		}
		seenRoot[r.Path] = true
	}
	uniqueRoots := list

	for path, version := range g.selected {
		if !seenRoot[path] {
			list = append(list, Version{Path: path, Version: version})
		}
	}
	rest := list[len(uniqueRoots):]
	slices.SortFunc(rest, func(a, b Version) int {
		if a.Path != b.Path {
			if a.Path < b.Path {
				return -1
			}
			return 1
		}
		return CompareVersions(a.Version, b.Version)
	})

	return list
}

// FindPath reports a shortest requirement path starting at one of the roots of
// the graph and ending at a module version m for which f(m) returns true, or
// nil if no such path exists.
func (g *Graph) FindPath(f func(Version) bool) []Version {
	// firstRequires[a] = b means that in a breadth-first traversal of the
	// requirement graph, the module version a was first required by b.
	firstRequires := make(map[Version]Version)

	queue := slices.Clone(g.roots)
	for _, m := range g.roots {
		firstRequires[m] = Version{}
	}

	for len(queue) > 0 {
		m := queue[0]
		queue = queue[1:]

		if f(m) {
			// Construct the path reversed (because we're starting from the far
			// endpoint), then reverse it.
			path := []Version{m}
			for {
				m = firstRequires[m]
				if m.Path == "" {
					break
				}
				path = append(path, m)
			}
			slices.Reverse(path)
			return path
		}

		reqs, _ := g.RequiredBy(m)
		for _, r := range reqs {
			if _, seen := firstRequires[r]; !seen {
				queue = append(queue, r)
				firstRequires[r] = m
			}
		}
	}

	return nil
}
