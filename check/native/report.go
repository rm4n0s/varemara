package native

import (
	"runtime"
	"sync"

	"github.com/rm4n0s/varemara/check/lowered"
)

// Report is what the validator says of a program.
type Report struct {
	Functions []Verdict // in the order of the lowered form
}

// Check compares every function of the lowered form with its code. The functions
// do not depend on each other and are compared side by side.
func Check(low *lowered.Program, img *Image) *Report {
	r := &Report{Functions: make([]Verdict, len(low.Functions))}
	next := make(chan int)
	var wg sync.WaitGroup
	for range runtime.GOMAXPROCS(0) {
		wg.Go(func() {
			for i := range next {
				r.Functions[i] = Function(low, img, low.Functions[i])
			}
		})
	}
	for i := range low.Functions {
		next <- i
	}
	close(next)
	wg.Wait()
	return r
}

// Count says how many functions there are, how many of them are shown, and the
// names of those that are taken as written, which count as neither.
func (r *Report) Count() (all, shown int, taken []string) {
	for i := range r.Functions {
		switch v := &r.Functions[i]; {
		case v.Taken:
			taken = append(taken, symbol(v.Function))
		case v.Shown:
			all, shown = all+1, shown+1
		default:
			all++
		}
	}
	return all, shown, taken
}
