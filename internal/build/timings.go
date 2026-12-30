package build

import (
	"fmt"
	"io"
	"time"

	"github.com/rm4n0s/errors"
)

// The stages of a build (SPEC §16.2), in the order in which it comes to them.
const (
	StageCache    = "cache"     // looking for the program in the cache
	StageParse    = "parse"     // reading the files and parsing them; they are parsed side by side
	StageCheck    = "check"     // names and types
	StageRoutes   = "routes"    // the call graph, and the check of the route literals
	StageLower    = "lower"     // the lowered form
	StageGenerate = "generate"  // native: the code of the functions, written side by side
	StageLink     = "link"      // native layout or final C link
	StageWrite    = "write"     // native: the executable, and the entry of the cache
	StageWriteC   = "write C"   // C: the text of the program
	StageValidate = "validate"  // -checked: the validator
	StageLookupC  = "lookup C"  // C: dependency checks and object lookup
	StageCompileC = "compile C" // C: the C compiler
)

// Timings measures the stages of a build (-timings). A nil Timings measures
// nothing.
type Timings struct {
	units, hits int
	stages      []Stage
	current     int // the stage that runs: an index of stages, or -1
	since       time.Time
}

// A Stage is the time that a build spent in one stage.
type Stage struct {
	Name string
	Time time.Duration
}

// NewTimings returns a Timings without a stage.
func NewTimings() *Timings { return &Timings{current: -1} }

// start ends the stage that runs and starts the one with the name given. A
// stage that was there before goes on.
func (t *Timings) start(name string) {
	if t == nil {
		return
	}
	t.stop()
	t.since = time.Now()
	for i, s := range t.stages {
		if s.Name == name {
			t.current = i
			return
		}
	}
	t.current = len(t.stages)
	t.stages = append(t.stages, Stage{Name: name})
}

// stop ends the stage that runs.
func (t *Timings) stop() {
	if t == nil || t.current < 0 {
		return
	}
	t.stages[t.current].Time += time.Since(t.since)
	t.current = -1
}

// Stages returns the stages that the build came to, in their order.
func (t *Timings) Stages() []Stage { return t.stages }

// Print writes a line for each stage, with its time in milliseconds, and one
// for them all. It fails with the tag TimingsWriteFailed.
func (t *Timings) Print(w io.Writer) error {
	var total time.Duration
	for _, s := range append(t.stages[:len(t.stages):len(t.stages)], Stage{Name: "total"}) {
		total += s.Time
		if s.Name == "total" {
			if t.units > 0 {
				if _, err := fmt.Fprintf(w, "C units %d hits %d misses %d\n", t.units, t.hits, t.units-t.hits); err != nil {
					return errors.NewErr(TagTimingsWriteFailed, err)
				}
			}
			s.Time = total
		}
		if _, err := fmt.Fprintf(w, "%-10s %9.1f ms\n", s.Name, float64(s.Time.Microseconds())/1000); err != nil {
			return errors.NewErr(TagTimingsWriteFailed, err)
		}
	}
	return nil
}

// TagTimingsWriteFailed is the tag of the error of Timings.Print.
const TagTimingsWriteFailed = "TimingsWriteFailed"
