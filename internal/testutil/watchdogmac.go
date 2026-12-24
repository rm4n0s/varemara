package testutil

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// A Mac has no /proc: what the watchdog reads there on Linux it asks the
// commands of the system for, which are part of every macOS: ps, sysctl and
// sample. The functions that read what they say run on every system, so their
// tests do too.

// onMac says that the commands of macOS stand in for /proc.
const onMac = runtime.GOOS == "darwin"

// askTime is how long a command of the system may take to answer.
const askTime = 20 * time.Second

// ask returns what a command of the system writes, and "" when it fails, as ps
// does for a process that has ended.
func ask(name string, args ...string) string {
	ctx, stop := context.WithTimeout(context.Background(), askTime)
	defer stop()
	out, err := exec.CommandContext(ctx, name, args...).Output()
	if err != nil {
		return ""
	}
	return string(out)
}

// macProcesses is processes on a Mac.
func macProcesses() []process {
	return parseProcesses(ask("ps", "-axwwo", "pid=,ppid=,state=,comm="))
}

// parseProcesses reads the lines "pid ppid state executable" of ps. The
// executable is the rest of the line: its path may have spaces.
func parseProcesses(text string) []process {
	var list []process
	for _, line := range strings.Split(text, "\n") {
		fields := processLine.FindStringSubmatch(line)
		if fields == nil {
			continue
		}
		pid, errPid := strconv.Atoi(fields[1])
		ppid, errParent := strconv.Atoi(fields[2])
		if errPid != nil || errParent != nil {
			continue
		}
		list = append(list, process{pid: pid, ppid: ppid, state: fields[3], exe: fields[4]})
	}
	return list
}

var processLine = regexp.MustCompile(`^\s*(\d+)\s+(\d+)\s+(\S+)\s+(.*\S)\s*$`)

// macTimes reads the user time, the time of both kinds and the time since the
// start that ps says of a process.
func macTimes(text string) string {
	fields := strings.Fields(text)
	if len(fields) != 3 {
		return "no times"
	}
	var seconds [3]float64
	for i, field := range fields {
		var ok bool
		if seconds[i], ok = parseClock(field); !ok {
			return "no times"
		}
	}
	return timesText(seconds[0], max(0, seconds[1]-seconds[0]), strconv.FormatFloat(seconds[2], 'f', 1, 64))
}

// parseClock reads a time of ps, "[[days-]hours:]minutes:seconds", in seconds.
func parseClock(text string) (seconds float64, ok bool) {
	days, clock, hasDays := strings.Cut(text, "-")
	if !hasDays {
		days, clock = "0", text
	}
	total, err := strconv.ParseFloat(days, 64)
	if err != nil {
		return 0, false
	}
	parts := strings.Split(clock, ":")
	if len(parts) < 2 || len(parts) > 3 {
		return 0, false
	}
	if len(parts) == 2 {
		parts = append([]string{"0"}, parts...)
	}
	for i, unit := range []float64{24, 60, 60} {
		n, err := strconv.ParseFloat(parts[i], 64)
		if err != nil {
			return 0, false
		}
		total = total*unit + n
	}
	return total, true
}

// macThreadStates counts the threads that "ps -M" lists by their states. It does
// not say what a thread waits in: the stacks do.
func macThreadStates(text string) string {
	count := map[string]int{}
	threads := 0
	for _, line := range strings.Split(text, "\n") {
		if state := threadLine.FindStringSubmatch(line); state != nil {
			threads++
			count[state[1]+" (what it waits in is in the stacks)"]++
		}
	}
	if threads == 0 {
		return ""
	}
	return statesText(threads, count)
}

// threadLine finds the state of a thread in a line of "ps -M": it stands behind
// the share of the processor. The heading has no number there.
var threadLine = regexp.MustCompile(`^.*?\s\d+[.,]\d\s+([A-Z]\S*)\s`)

// sampleTime is how long sample may take: it looks for a second, and then reads the
// symbols. It is far below gdbTime because the service of the system that sample
// asks for them can hang for every program, and the rest of the report waits.
const sampleTime = 30 * time.Second

// macStacks is stacks on a Mac: sample looks at the threads for a second.
func macStacks(ctx context.Context, pid int) string {
	dir, err := os.MkdirTemp("", "varemara-sample-")
	if err != nil {
		return fmt.Sprintf("    (the stacks could not be read: %v)\n", err)
	}
	defer func() { _ = os.RemoveAll(dir) }()
	file := filepath.Join(dir, "sample.txt")
	cmd := exec.CommandContext(ctx, "sample", strconv.Itoa(pid), "1", "10", "-mayDie", "-file", file)
	cmd.WaitDelay = time.Second // what sample started may hold its output open
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		return "    (the stacks could not be read: sample did not answer in time)\n"
	}
	if err != nil {
		return fmt.Sprintf("    (the stacks could not be read: %v)\n%s", err, out)
	}
	text, err := os.ReadFile(file)
	if err != nil {
		return fmt.Sprintf("    (the stacks could not be read: %v)\n", err)
	}
	return groupBlocks(sampleBlocks(string(text)))
}

var (
	sampleThread  = regexp.MustCompile(`(?m)^ {4}\d+ Thread_.*$`)
	sampleCount   = regexp.MustCompile(`(?m)^([ +!:|]*)\d+ `)
	sampleAddress = regexp.MustCompile(`(?m)(  load address 0x[0-9a-f]+ \+ 0x[0-9a-f]+| \+ [\d,.]+)?  \[0x[0-9a-f,.x]+\]`)
)

// sampleBlocks returns the call graph of each thread in a report of sample,
// without what differs between threads that do the same: the name of the thread,
// how often it was seen, and the addresses.
func sampleBlocks(report string) []string {
	_, graph, found := strings.Cut(report, "Call graph:\n")
	if !found {
		return nil
	}
	graph, _, _ = strings.Cut(graph, "\n\n") // the sums of all threads follow
	var blocks []string
	locs := sampleThread.FindAllStringIndex(graph, -1)
	for i, loc := range locs {
		end := len(graph)
		if i+1 < len(locs) {
			end = locs[i+1][0]
		}
		block := sampleCount.ReplaceAllStringFunc(graph[loc[1]:end], func(head string) string {
			return strings.Repeat(" ", strings.IndexAny(head, "0123456789"))
		})
		blocks = append(blocks, sampleAddress.ReplaceAllString(block, ""))
	}
	return blocks
}
