package build

import (
	"context"
	"os"
	"runtime"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"

	"github.com/rm4n0s/errors"
)

// CWorkers returns the planning limit for a single C build. A package
// runner divides that allowance across concurrent packages.
func (o Options) CWorkers() int {
	ram := hostMiB()
	if limit := debug.SetMemoryLimit(-1); limit > 0 {
		ram = min(ram, limit>>20)
	}
	return memoryWorkers(runtime.GOMAXPROCS(0), ram, o.Jobs, os.Getenv("VAREMARA_C_JOBS"), os.Getenv("VAREMARA_C_MEMORY_MB"), o.LTO)
}

func workerLimit(cpus int, ram int64, jobs int, shared, memory string) int {
	// Leave a quarter of host memory to the system and front end. The
	// surrounding worker's allowance, when present, is a further ceiling.
	return memoryWorkers(cpus, ram, jobs, shared, memory, false)
}

func memoryWorkers(cpus int, ram int64, jobs int, shared, memory string, lto bool) int {
	budget := ram * 3 / 4
	if memory != "" {
		n, err := strconv.ParseInt(memory, 10, 64)
		if err != nil || n < 1 {
			return 1
		}
		budget = min(budget, n)
	}
	perJob := int64(512)
	if lto {
		perJob *= 2
	}
	count := min(cpus, int(budget/perJob))
	if shared != "" {
		n, err := strconv.Atoi(shared)
		if err != nil {
			return 1
		}
		count = min(count, n)
	}
	if jobs > 0 {
		count = min(count, jobs)
	}
	return max(count, 1)
}

// cOutput drains a subprocess without retaining more than one diagnostic.
type cOutput struct{ text strings.Builder }

func (w *cOutput) Write(p []byte) (int, error) {
	n := min(len(p), maxCCOutput+1-w.text.Len())
	if _, err := w.text.Write(p[:n]); err != nil {
		return 0, err
	}
	return len(p), nil
}
func (w *cOutput) String() string { return w.text.String() }

// runCJobs has no backlog. At most limit invocations have been submitted
// and have yet to report. After a failure only earlier inputs can affect
// the diagnostic, so let those finish and cancel later processes.
func runCJobs(ctx context.Context, count, limit int, run func(context.Context, int) error) error {
	type result struct {
		index int
		err   error
	}
	limit = min(max(1, limit), count)
	done := make(chan result, limit)
	active := map[int]context.CancelFunc{}
	next := 0
	first := count
	var failed []result
	for next < first || len(active) > 0 {
		for next < first && len(active) < limit && ctx.Err() == nil {
			i := next
			next++
			child, cancel := context.WithCancel(ctx)
			active[i] = cancel
			task := errors.Async(func() error { return run(child, i) })
			go func() { done <- result{i, task()} }()
		}
		if len(active) == 0 {
			break
		}
		r := <-done
		active[r.index]()
		delete(active, r.index)
		if r.err != nil && r.index < first {
			first = r.index
			failed = append(failed, r)
			for i, cancel := range active {
				if i > first {
					cancel()
				}
			}
		}
	}
	if err := goOn(ctx); err != nil {
		return err
	}
	if len(failed) == 0 {
		return nil
	}
	slices.Reverse(failed)
	errs := make([]error, len(failed))
	for i, r := range failed {
		errs[i] = r.err
	}
	// Higher-index failures depend on scheduling. Only the first error
	// in source order can be reported consistently at every job count.
	if all := errors.All(errors.Join(errs...)); len(all) > 0 {
		return all[0]
	}
	return errs[0]
}
