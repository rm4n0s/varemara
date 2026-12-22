// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// Ported from Go 1.27.3, src/cmd/go/internal/mvs/mvs_test.go: the scenarios of
// the choice of versions (the blog scenario of research.swtch.com/vgo-mvs and the
// others) with their "build" lines, and the module requirements that they
// describe. The lines of upgrade, downgrade and req, which test the functions
// that were left out (mvs.go), are not here.

package mod

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

var mvsTests = `
# Scenario from blog.
name: blog
A: B1 C2
B1: D3
C1: D2
C2: D4
C3: D5
C4: G1
D2: E1
D3: E2
D4: E2 F1
D5: E2
G1: C4
A2: B1 C4 D4
build A:       A B1 C2 D4 E2 F1
build A2:     A2 B1 C4 D4 E2 F1 G1

name: trim
A: B1 C2
B1: D3
C2: B2
B2:
build A: A B2 C2 D3

# Cross-dependency between D and E.
# No matter how it arises, should get result of merging all build lists via max,
# which leads to including both D2 and E2.

name: cross1
A: B C
B: D1
C: D2
D1: E2
D2: E1
build A: A B C D2 E2

name: cross1V
A: B2 C D2 E1
B1:
B2: D1
C: D2
D1: E2
D2: E1
build A: A B2 C D2 E2

name: cross1U
A: B1 C
B1:
B2: D1
C: D2
D1: E2
D2: E1
build A:      A B1 C D2 E1

name: cross1R
A: B C
B: D2
C: D1
D1: E2
D2: E1
build A: A B C D2 E2

name: cross1X
A: B C
B: D1 E2
C: D2
D1: E2
D2: E1
build A: A B C D2 E2

name: cross2
A: B D2
B: D1
D1: E2
D2: E1
build A: A B D2 E2

name: cross2X
A: B D2
B: D1 E2
C: D2
D1: E2
D2: E1
build A: A B D2 E2

name: cross3
A: B D2 E1
B: D1
D1: E2
D2: E1
build A: A B D2 E2

name: cross3X
A: B D2 E1
B: D1 E2
D1: E2
D2: E1
build A: A B D2 E2

# Should not get E2 here, because B has been updated
# not to depend on D1 anymore.
name: cross4
A1: B1 D2
A2: B2 D2
B1: D1
B2: D2
D1: E2
D2: E1
build A1: A1 B1 D2 E2
build A2: A2 B2 D2 E1

# But the upgrade from A1 preserves the E2 dep explicitly.

name: cross5
A: D1
D1: E2
D2: E1
build A:       A D1 E2

name: cross6
A: D2
D1: E2
D2: E1
build A:      A D2 E1

name: cross7
A: B C
B: D1
C: E1
D1: E2
E1: D2
build A: A B C D2 E2

# golang.org/issue/31248:
# Even though we select X2, the requirement on I1
# via X1 should be preserved.
name: cross8
M: A1 B1
A1: X1
B1: X2
X1: I1
X2:
build M: M A1 B1 I1 X2

# Upgrade from B1 to B2 should not drop the transitive dep on D.
name: drop
A: B1 C1
B1: D1
B2:
C2:
D2:
build A:    A B1 C1 D1

name: simplify
A: B1 C1
B1: C2
C1: D1
C2:
build A: A B1 C2 D1

name: up1
A: B1 C1
B1:
B2:
B3:
B4:
B5.hidden:
C2:
C3:
build A:    A B1 C1

name: up2
A: B5.hidden C1
B1:
B2:
B3:
B4:
B5.hidden:
C2:
C3:
build A:    A B5.hidden C1

name: down1
A: B2
B1: C1
B2: C2
build A:        A B2 C2

name: down2
A: B2 E2
B1:
B2: C2 F2
C1:
D1:
C2: D2 E2
D2: B2
E2: D2
E1:
F1:
build A:        A B2 C2 D2 E2 F2

# https://research.swtch.com/vgo-mvs#algorithm_4:
# “[D]owngrades are constrained to only downgrade packages, not also upgrade
# them; if an upgrade before downgrade is needed, the user must ask for it
# explicitly.”
#
# Here, downgrading B2 to B1 upgrades C1 to C2, and C2 does not depend on D2.
# However, C2 would be an upgrade — not a downgrade — so B1 must also be
# rejected.
name: downcross1
A: B2 C1
B1: C2
B2: C1
C1: D2
C2:
D1:
D2:
build A:        A B2 C1 D2

# https://research.swtch.com/vgo-mvs#algorithm_4:
# “Unlike upgrades, downgrades must work by removing requirements, not adding
# them.”
#
# However, downgrading a requirement may introduce a new requirement on a
# previously-unrequired module. If each dependency's requirements are complete
# (“tidy”), that can't change the behavior of any other package whose version is
# not also being downgraded, so we should allow it.
name: downcross2
A: B2
B1: C1
B2: D2
C1:
D1:
D2:
build A:        A B2    D2

name: downcycle
A: A B2
B2: A
B1:
build A:        A B2

# Both B3 and C2 require D2.
# If we downgrade D to D1, then in isolation B3 would downgrade to B1,
# because B2 is hidden — B1 is the next-highest version that is not hidden.
# However, if we downgrade D, we will also downgrade C to C1.
# And C1 requires B2.hidden, and B2.hidden also meets our requirements:
# it is compatible with D1 and a strict downgrade from B3.
#
# Since neither the initial nor the final build list includes B1,
# and the nothing in the final downgraded build list requires E at all,
# no dependency on E1 (required by only B1) should be introduced.
#
name: downhiddenartifact
A: B3 C2
A1: B3
B1: E1
B2.hidden:
B3: D2
C1: B2.hidden
C2: D2
D1:
D2:
build A1: A1 B3 D2
build A: A B3 C2 D2

# Both B3 and C3 require D2.
# If we downgrade D to D1, then in isolation B3 would downgrade to B1,
# and C3 would downgrade to C1.
# But C1 requires B2.hidden, and B1 requires C2.hidden, so we can't
# downgrade to either of those without pulling the other back up a little.
#
# B2.hidden and C2.hidden are both compatible with D1, so that still
# meets our requirements — but then we're in an odd state in which
# B and C have both been downgraded to hidden versions, without any
# remaining requirements to explain how those hidden versions got there.
#
# TODO(bcmills): Would it be better to force downgrades to land on non-hidden
# versions?
# In this case, that would remove the dependencies on B and C entirely.
#
name: downhiddencross
A: B3 C3
B1: C2.hidden
B2.hidden:
B3: D2
C1: B2.hidden
C2.hidden:
C3: D2
D1:
D2:
build A: A B3 C3 D2

# golang.org/issue/25542.
name: noprev1
A: B4 C2
B2.hidden:
C2:
build A:               A B4        C2

name: noprev2
A: B4 C2
B2.hidden:
B1:
C2:
build A:               A B4        C2

name: noprev3
A: B4 C2
B3:
B2.hidden:
C2:
build A:               A B4        C2

# Cycles involving the target.

# The target must be the newest version of itself.
name: cycle1
A: B1
B1: A1
B2: A2
B3: A3
build A:      A B1

# golang.org/issue/29773:
# Requirements of older versions of the target
# must be carried over.
name: cycle2
A: B1
A1: C1
A2: D1
B1: A1
B2: A2
C1: A2
C2:
D2:
build A:    A B1 C1 D1

# Cycles with multiple possible solutions.
# (golang.org/issue/34086)
name: cycle3
M: A1 C2
A1: B1
B1: C1
B2: C2
C1:
C2: B2
build M: M A1 B2 C2

# Requirement minimization.

name: req1
A: B1 C1 D1 E1 F1
B1: C1 E1 F1

name: req2
A: G1 H1
G1: H1
H1: G1

name: req3
M: A1 B1
A1: X1
B1: X2
X1: I1
X2:

name: reqnone
M: Anone B1 D1 E1
B1: Cnone D1
E1: Fnone
build M: M B1 D1 E1

name: reqdup
M: A1 B1
A1: B1
B1:

name: reqcross
M: A1 B1 C1
A1: B1 C1
B1: C1
C1:
`

// covers: VR-2421
func TestBuildList(t *testing.T) {
	var (
		name string
		reqs reqsMap
		fns  []func(*testing.T)
	)
	flush := func() {
		if name != "" && len(fns) > 0 {
			t.Run(name, func(t *testing.T) {
				for _, fn := range fns {
					fn(t)
				}
			})
		}
	}
	m := func(s string) Version {
		return Version{Path: s[:1], Version: s[1:]}
	}
	ms := func(list []string) []Version {
		var mlist []Version
		for _, s := range list {
			mlist = append(mlist, m(s))
		}
		return mlist
	}
	checkList := func(t *testing.T, desc string, list []Version, err error, val string) {
		if err != nil {
			t.Fatalf("%s: %v", desc, err)
		}
		vs := ms(strings.Fields(val))
		if !reflect.DeepEqual(list, vs) {
			t.Errorf("%s = %v, want %v", desc, list, vs)
		}
	}

	builds := 0
	for _, line := range strings.Split(mvsTests, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "#") || line == "" {
			continue
		}
		i := strings.Index(line, ":")
		if i < 0 {
			t.Fatalf("missing colon: %q", line)
		}
		key := strings.TrimSpace(line[:i])
		val := strings.TrimSpace(line[i+1:])
		if key == "" {
			t.Fatalf("missing key: %q", line)
		}
		kf := strings.Fields(key)
		switch kf[0] {
		case "name":
			flush()
			reqs = make(reqsMap)
			fns = nil
			name = val
			continue
		case "build":
			if len(kf) != 2 {
				t.Fatalf("build takes one argument: %q", line)
			}
			builds++
			fns = append(fns, func(t *testing.T) {
				list, err := BuildList([]Version{m(kf[1])}, reqs)
				checkList(t, key, list, err, val)
			})
			continue
		}
		if len(kf) == 1 && 'A' <= key[0] && key[0] <= 'Z' {
			var rs []Version
			for _, f := range strings.Fields(val) {
				r := m(f)
				if reqs[r] == nil {
					reqs[r] = []Version{}
				}
				rs = append(rs, r)
			}
			reqs[m(key)] = rs
			continue
		}
		t.Fatalf("bad line: %q", line)
	}
	flush()
	if builds < 20 {
		t.Errorf("%d lines build were run, a scenario was lost", builds)
	}
}

type reqsMap map[Version][]Version

func (r reqsMap) Max(_, v1, v2 string) string {
	if v1 == "none" || v2 == "" {
		return v2
	}
	if v2 == "none" || v1 == "" {
		return v1
	}
	if v1 < v2 {
		return v2
	}
	return v1
}

func (r reqsMap) Required(m Version) ([]Version, error) {
	rr, ok := r[m]
	if !ok {
		return nil, fmt.Errorf("missing module: %v", m)
	}
	return rr, nil
}

// An error of Required stops the build list, and the one that is told is that of
// the module nearest to the target, untouched.
func TestBuildListError(t *testing.T) {
	reqs := reqsMap{
		{"A", "1"}: {{"B", "1"}, {"C", "1"}},
		{"B", "1"}: {{"D", "1"}},
		{"C", "1"}: {{"X", "1"}}, // X1 is not there
		{"D", "1"}: {{"Y", "1"}}, // nor is Y1
	}
	_, err := BuildList([]Version{{"A", "1"}}, reqs)
	if err == nil || err.Error() != "missing module: X@1" {
		t.Errorf("the error is %v, want the one of X1: its chain is the shorter", err)
	}
	reqs[Version{"C", "1"}] = []Version{}
	_, err = BuildList([]Version{{"A", "1"}}, reqs)
	if err == nil || err.Error() != "missing module: Y@1" {
		t.Errorf("the error is %v, want the one of Y1", err)
	}
}

// The graph pushes the requirements and finds the shortest path to a module.
func TestGraphFindPath(t *testing.T) {
	cmp := func(p, v1, v2 string) int {
		switch {
		case v1 == v2:
			return 0
		case v1 == "none":
			return -1
		case v2 == "none":
			return 1
		}
		return strings.Compare(v1, v2)
	}
	a, b, c, d := Version{"A", "1"}, Version{"B", "1"}, Version{"C", "1"}, Version{"D", "1"}
	g := NewGraph(cmp, []Version{a})
	g.Require(a, []Version{b, c})
	g.Require(b, []Version{d})
	g.Require(c, []Version{d})
	path := g.FindPath(func(m Version) bool { return m == d })
	if !reflect.DeepEqual(path, []Version{a, b, d}) {
		t.Errorf("the path is %v", path)
	}
	if g.FindPath(func(m Version) bool { return m.Path == "Z" }) != nil {
		t.Error("a path to a module that is not there")
	}
	if got := g.Selected("D"); got != "1" || g.Selected("Q") != "none" {
		t.Errorf("selected D %q, Q %q", got, g.Selected("Q"))
	}
	if reqs, ok := g.RequiredBy(b); !ok || len(reqs) != 1 {
		t.Errorf("RequiredBy(B) = %v, %v", reqs, ok)
	}
}
