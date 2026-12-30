package build

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/cgen"
)

func TestCPlanWarm(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows has a separate link step")
	}
	dir := t.TempDir()
	write(t, dir, "vare.mod", "module example.org/plan\n")
	write(t, dir, "main.vare", "package main\nfunc main(){println(42)}\n")
	o := driveC(t, dir)
	o.Keep, o.Cache = "", t.TempDir()
	run := func(want string, warm bool) {
		t.Helper()
		o.Timings = NewTimings()
		runDriver(t, o)
		runTreeProgram(t, o.Output, want)
		times := o.Timings
		parsed := slices.ContainsFunc(times.stages, func(s Stage) bool { return s.Name == StageParse })
		if parsed == warm || times.units == 0 || warm && (times.units != times.hits || times.stages[1].Name != StageLookupC || times.stages[1].Time == 0) {
			t.Fatalf("warm=%v hits %d of %d stages %v", warm, times.hits, times.units, times.stages)
		}
	}
	run("42\n", false)
	plan := o.units.planFile
	if readCPlan(plan) == nil {
		t.Fatal("missing plan", plan)
	}
	for _, tc := range []struct {
		name   string
		change func()
		want   string
	}{
		{"plan", func() { write(t, filepath.Dir(plan), filepath.Base(plan), "broken") }, "42\n"},
		{"object", func() {
			p := readCPlan(plan)
			if p == nil {
				t.Fatal("no plan")
			}
			write(t, filepath.Dir(plan), p.Units[0].Key, "broken")
		}, "42\n"},
		{"source", func() { write(t, dir, "main.vare", "package main\nfunc main(){println(43)}\n") }, "43\n"},
		{"addition", func() { write(t, dir, "init.vare", "package main\nfunc init(){println(7)}\n") }, "7\n43\n"},
		{"removal", func() {
			if err := os.Remove(filepath.Join(dir, "init.vare")); err != nil {
				t.Fatal(err)
			}
		}, "43\n"},
		{"environment", func() { t.Setenv("CPATH", t.TempDir()) }, "43\n"},
	} {
		t.Log(tc.name)
		tc.change()
		run(tc.want, false)
		run(tc.want, true)
	}
	o.Keep = t.TempDir()
	run("43\n", false)
	code, err := os.ReadFile(filepath.Join(o.Keep, "main/main.c"))
	if err != nil || !strings.Contains(string(code), "43") {
		t.Fatalf("stale retained source %s: %v", code, err)
	}
}

// A package initializer and its declarations read the same lazy source
// line table from different translation units.
func TestCParallelLines(t *testing.T) {
	dir := "../../examples/service"
	p, units, positions, opts := projectInputsFor(t, dir, "darwin/arm64")
	project, err := cgen.Plan(p, units, positions, opts)
	if err != nil {
		t.Fatal(err)
	}
	texts := make([]string, len(project.Units))
	if err := runCJobs(t.Context(), len(texts), 6, func(_ context.Context, i int) error {
		texts[i], _ = project.Render(project.Units[i].Path, true)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	for i, u := range project.Units {
		if text, _ := project.Render(u.Path, true); text != texts[i] {
			t.Fatalf("line table changed for %s", u.Path)
		}
	}
}
