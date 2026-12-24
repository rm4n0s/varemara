package native

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/rm4n0s/varemara/check/faults"
	"github.com/rm4n0s/varemara/check/lowered"
	"github.com/rm4n0s/varemara/check/meaning"
	"github.com/rm4n0s/varemara/check/testbuild"
	"github.com/rm4n0s/varemara/check/x86"
)

// everyFault asks TestFaults for all of the programs of cmd/mutants/programs.txt
// and every n-th fault. scripts/check-faults.sh sets it.
var everyFault = flag.Int("every-fault", 0, "change the code of the thirty test programs, and look at each `n`-th change (1: all, which takes hours)")

// faultKind keeps TestFaults to the changes of one kind.
var faultKind = flag.String("fault-kind", "", "make only the changes of this `kind`, one of faults.Kinds")

// faultList is the file for the changes that are not reported and make no difference.
var faultList = flag.String("fault-list", "", "write the changes that are not reported, and what they change, to this `file`")

// quickPrograms and quickFaults are what a run of all the tests looks at.
var quickPrograms = []string{"3.5-wrap", "5.2-defer"}

const quickFaults = 50

// TestFaults changes one instruction after the other in every function of test
// programs, the functions of the library included. The validator reports each
// change, but for those that make no difference. A function that several programs
// have is looked at once.
// covers: VR-1996
func TestFaults(t *testing.T) {
	testbuild.NeedNative(t)
	if *faultKind != "" && !slices.Contains(faults.Kinds(), *faultKind) {
		t.Fatalf("no change has the kind %q; the kinds are %q", *faultKind, faults.Kinds())
	}
	programs, every := quickPrograms, quickFaults
	if *everyFault > 0 {
		text, err := os.ReadFile(filepath.Join(testbuild.Root(t), "cmd", "mutants", "programs.txt"))
		if err != nil {
			t.Fatal(err)
		}
		programs, every = strings.Fields(string(text)), *everyFault
	}
	if testbuild.Race && *everyFault == 0 {
		every *= 10
	}
	type job struct {
		low *lowered.Program
		img *Image
		f   *lowered.Function
	}
	var (
		jobs     []job
		seen     = map[string]bool{}
		compiler = testbuild.Compiler(t)
		differs  = regexp.MustCompile(` !\d+(:\d+)+|\bstr_\d+`) // where a function stands, and the numbers of the constants
	)
	for _, name := range programs {
		dir := filepath.Join(testbuild.Root(t), "testdata", "run", name)
		b := testbuild.Build(t, compiler, dir, testbuild.Flags(t, dir, true)...)
		p, img := read(t, b.Lowered, b.Native)
		for _, f := range p.Functions {
			if key := differs.ReplaceAllString(lowered.Text(f), ""); f.HasBody && !seen[key] {
				seen[key] = true
				jobs = append(jobs, job{p, img, f})
			}
		}
	}

	var (
		mu          sync.Mutex
		wg          sync.WaitGroup
		next        = make(chan job)
		made, quiet = map[string]int{}, map[string]int{}
		missed      = map[string]int{} // not reported, and they make a difference
		list        []string           // for faultList
	)
	for range runtime.GOMAXPROCS(0) {
		wg.Go(func() {
			for j := range next {
				name := meaning.Symbol(j.f)
				code, _ := j.img.Bytes(name)
				addr, _ := j.img.Address(name)
				insts, err := x86.DecodeAll(code, addr)
				if err != nil {
					t.Errorf("%s: %v", j.f.Text, err)
					continue
				}
				for x := range faults.Every(every, code, addr, insts) {
					if *faultKind != "" && x.Kind != *faultKind {
						continue
					}
					shown := Function(j.low, j.img.With(name, x.Code), j.f).Shown
					wrong := shown && !sameWhenRun(j.low, j.img, j.f, code, x.Code, addr)
					if wrong {
						t.Errorf("%s: instruction %d, %s: `%s` became `%s`, which makes a difference, and the validator does not see it",
							j.f.Text, x.Index, x.Kind, x.Was, x.Is)
					}
					mu.Lock()
					made[x.Kind]++
					switch {
					case wrong:
						missed[x.Kind]++
					case shown:
						quiet[x.Kind]++
						if *faultList != "" {
							list = append(list, fmt.Sprintf("%s\t%s\t%s\t%d\t%s\n", x.Kind, x.Was, x.Is, x.Index, j.f.Text))
						}
					}
					mu.Unlock()
				}
			}
		})
	}
	for _, j := range jobs {
		next <- j
	}
	close(next)
	wg.Wait()

	if *faultList != "" {
		slices.Sort(list)
		if err := os.WriteFile(*faultList, []byte(strings.Join(list, "")), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	all, reported := 0, 0
	for _, k := range faults.Kinds() {
		t.Logf("%8d of %-24s %6d not reported, and they make no difference", made[k], k+",", quiet[k])
		if missed[k] > 0 {
			t.Logf("%8s    %-24s %6d not reported, and they make a difference", "", "", missed[k])
		}
		all, reported = all+made[k], reported+made[k]-quiet[k]-missed[k]
	}
	t.Logf("%d programs, %d functions, one change of %d: %d changes, %d reported", len(programs), len(jobs), every, all, reported)
	if len(jobs) == 0 || all == 0 {
		t.Error("nothing was changed")
	}
}
