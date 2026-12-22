package main

import (
	"flag"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/rm4n0s/errors"
)

// benchArgs returns the arguments for the program of the tests that the
// flags -bench and -benchtime ask for (SPEC §15): the pattern, the time of a
// benchmark in nanoseconds or the number of its runs with an x behind it, and
// what the report says about the machine, which the command knows and the
// package testing does not. There are none without -bench.
func benchArgs(fs *flag.FlagSet) ([]string, error) {
	pattern, length := fs.Lookup("bench").Value.String(), fs.Lookup("benchtime").Value.String()
	if pattern == "" {
		if length != "" {
			return nil, errors.New(tagBuildUsage, "-benchtime is for the benchmarks of -bench", "command", "test")
		}
		return nil, nil
	}
	args := []string{"-bench", pattern, "-bench-procs", strconv.Itoa(runtime.NumCPU()), "-bench-host", benchHost(fs.Lookup("target").Value.String())}
	if length == "" {
		return args, nil
	}
	if times, ok := strings.CutSuffix(length, "x"); ok {
		n, err := strconv.ParseInt(times, 10, 32)
		if err != nil || n <= 0 {
			return nil, errors.New(tagBuildUsage, "-benchtime is a time, 2s, or a number of runs above 0, 100x", "command", "test", "benchtime", length)
		}
		return append(args, "-benchtime", strconv.FormatInt(n, 10)+"x"), nil
	}
	d, err := time.ParseDuration(length)
	if err != nil || d <= 0 {
		return nil, errors.New(tagBuildUsage, "-benchtime is a time, 2s, or a number of runs above 0, 100x", "command", "test", "benchtime", length)
	}
	return append(args, "-benchtime", strconv.FormatInt(d.Nanoseconds(), 10)), nil
}

// benchHost returns the lines of Go's report that say on what a benchmark
// ran: the target, which is this machine when it is "", and the processor when
// it is this machine's.
func benchHost(target string) string {
	this := runtime.GOOS + "/" + runtime.GOARCH
	if target == "" {
		target = this
	}
	system, processor, _ := strings.Cut(target, "/")
	host := "goos: " + system + "\ngoarch: " + processor + "\n"
	if target != this {
		return host
	}
	info, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		return host // another system: its report has no name of a processor
	}
	for line := range strings.Lines(string(info)) {
		if key, name, ok := strings.Cut(line, ":"); ok && strings.TrimSpace(key) == "model name" {
			return host + "cpu: " + strings.TrimSpace(name) + "\n"
		}
	}
	return host
}
