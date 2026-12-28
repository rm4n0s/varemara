package testutil

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// timedOutExit is the exit code that a run that was stopped at its time limit
// is given: the one that timeout(1) gives, which the harness used before it
// had a watchdog of its own.
const timedOutExit = 124

// maxStuckReport is how many bytes of the report of a hung run go to the failure
// message: the stacks of the groups of threads that are the same come first.
const maxStuckReport = 24 << 10

// gdbTime is how long the stacks of a hung program may take to be read.
const gdbTime = 120 * time.Second

// pollEvery is how often runWithin looks whether the test program has started.
const pollEvery = time.Second

// runWithin runs cmd, which must be started with Setpgid, and waits for it. A
// "varemara test" has two parts that take very different times: the compiler
// builds the program of the tests (a package of half a million lines of C takes
// 190 s alone with gcc and a sanitizer, and three times that under a load of 50),
// then the program runs. The limit that detects a hang is that of the run, so
// the clock of runLimit starts when the test program exists as a process below
// cmd (at most pollEvery late), and not when cmd starts; the build has the limit
// buildLimit, which is there against a compiler that hangs. A run that is still
// going at either limit is a hang, or slower than its limit; the harness cannot
// tell which from the exit code of timeout(1), so the report says which part it
// was in and what the processes below cmd were doing at that moment: for a
// program of tests the state, the system call and the stack of each thread (gdb
// or eu-stack, whichever is installed; watchdogmac.go has what a Mac says in
// their place), which names the test and the wait. The
// group of the processes is then killed. It returns the exit code, and "" or the
// report; the error is that cmd cannot be started.
func runWithin(cmd *exec.Cmd, buildLimit, runLimit time.Duration) (exit int, report string, err error) {
	if err := cmd.Start(); err != nil {
		return -1, "", err
	}
	done := make(chan struct{})
	go func() {
		_ = cmd.Wait() // the state of the process is what is looked at
		close(done)
	}()
	pid := cmd.Process.Pid
	building := time.NewTimer(buildLimit)
	defer building.Stop()
	poll := time.NewTicker(pollEvery)
	defer poll.Stop()
	var running <-chan time.Time // the end of the run, once the program is there
	limit, what := buildLimit, "building the program"
	for stop := false; !stop; {
		select {
		case <-done:
			return cmd.ProcessState.ExitCode(), "", nil
		case <-poll.C:
			if running == nil && len(programDirs(pid)) > 0 {
				building.Stop()
				timer := time.NewTimer(runLimit)
				defer timer.Stop()
				running, limit, what = timer.C, runLimit, "running the program"
			}
		case <-building.C:
			if running == nil {
				stop = true
			}
		case <-running:
			stop = true
		}
	}
	report = stuckReport(pid, limit, what)
	dirs := programDirs(pid) // the processes are gone after the kill
	_ = syscall.Kill(-pid, syscall.SIGKILL)
	<-done
	for _, dir := range dirs {
		_ = os.RemoveAll(dir)
	}
	return timedOutExit, report, nil
}

// A process is what the harness reads about one in /proc, or on a Mac asks ps
// for.
type process struct {
	pid, ppid int
	state     string
	exe       string
}

// childIDs reads the children of each thread, since any thread may
// have started a child. Older kernels need the full scan below.
func childIDs(root int) ([]int, bool) {
	queue := []int{root}
	seen := map[int]bool{root: true}
	for i := 0; i < len(queue); i++ {
		base := "/proc/" + strconv.Itoa(queue[i]) + "/task/"
		threads, err := os.ReadDir(base)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, false
		}
		for _, thread := range threads {
			children, err := os.ReadFile(base + thread.Name() + "/children")
			if err != nil {
				return nil, false
			}
			for _, child := range strings.Fields(string(children)) {
				id, err := strconv.Atoi(child)
				if err != nil {
					return nil, false
				}
				if !seen[id] {
					queue = append(queue, id)
					seen[id] = true
				}
			}
		}
	}
	return queue[1:], true
}

// processes reads process details only for potential descendants of root.
func processes(root int) []process {
	if onMac {
		return macProcesses()
	}
	var ids []int
	var ok bool
	if root > 0 {
		ids, ok = childIDs(root)
	}
	if !ok {
		entries, err := os.ReadDir("/proc")
		if err != nil {
			return nil
		}
		for _, e := range entries {
			if pid, err := strconv.Atoi(e.Name()); err == nil {
				ids = append(ids, pid)
			}
		}
	}
	var list []process
	for _, pid := range ids {
		name := strconv.Itoa(pid)
		stat, err := os.ReadFile("/proc/" + name + "/stat")
		if err != nil {
			continue
		}
		// "pid (comm) S ppid ...": comm may hold spaces and brackets.
		at := bytes.LastIndexByte(stat, ')')
		if at < 0 {
			continue
		}
		fields := strings.Fields(string(stat[at+1:]))
		if len(fields) < 2 {
			continue
		}
		ppid, err := strconv.Atoi(fields[1])
		if err != nil {
			continue
		}
		p := process{pid: pid, ppid: ppid, state: fields[0]}
		p.exe, _ = os.Readlink("/proc/" + name + "/exe")
		if cmdline, err := os.ReadFile("/proc/" + name + "/cmdline"); err == nil {
			args := strings.Split(strings.TrimRight(string(cmdline), "\x00"), "\x00")
			p.exe = emulatedProgram(p.exe, args)
		}
		list = append(list, p)
	}
	return list
}

// commandLine returns the arguments of pid with a space between them, and ""
// when it is gone.
func commandLine(pid int) string {
	if onMac {
		return strings.TrimSpace(ask("ps", "-wwo", "args=", "-p", strconv.Itoa(pid)))
	}
	line, err := os.ReadFile(fmt.Sprintf("/proc/%d/cmdline", pid))
	if err != nil {
		return ""
	}
	return strings.ReplaceAll(strings.TrimRight(string(line), "\x00"), "\x00", " ")
}

// machineLoad returns the load of the machine as the system says it, with the
// end of the line, and "" when it does not.
func machineLoad() string {
	if onMac {
		return ask("sysctl", "-n", "vm.loadavg")
	}
	load, err := os.ReadFile("/proc/loadavg")
	if err != nil {
		return ""
	}
	return string(load)
}

// emulatedProgram returns the program of tests that the process with the executable
// exe and the arguments args runs when exe is an emulator (SPEC §23.5), and exe for
// every other process: the time of the run counts from there too, not as the build.
func emulatedProgram(exe string, args []string) string {
	if !strings.HasPrefix(filepath.Base(exe), "qemu-") {
		return exe
	}
	for _, arg := range args[1:] {
		if isTestProgram(process{exe: arg}) {
			return arg
		}
	}
	return exe
}

// below returns the processes that have root as an ancestor, root excluded.
func below(root int) []process {
	all := processes(root)
	parent := make(map[int]int, len(all))
	for _, p := range all {
		parent[p.pid] = p.ppid
	}
	var list []process
	for _, p := range all {
		for q, steps := p.ppid, 0; q > 1 && steps < 64; q, steps = parent[q], steps+1 {
			if q == root {
				list = append(list, p)
				break
			}
		}
	}
	sort.Slice(list, func(i, j int) bool { return list[i].pid < list[j].pid })
	return list
}

// isTestProgram reports whether p is the program that "varemara test" builds and
// runs ("<work directory varemara-test-*>/tests").
func isTestProgram(p process) bool {
	return filepath.Base(p.exe) == "tests" && strings.Contains(filepath.Base(filepath.Dir(p.exe)), "varemara-test-")
}

// programDirs returns the work directories of the test programs below root.
func programDirs(root int) []string {
	var dirs []string
	for _, p := range below(root) {
		if isTestProgram(p) {
			dirs = append(dirs, filepath.Dir(p.exe))
		}
	}
	return dirs
}

// stuckReport says what the processes below root are doing.
func stuckReport(root int, limit time.Duration, what string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "varemara test was still %s after %v; the harness stopped it (QUESTIONS 570, 680).\n", what, limit)
	if load := machineLoad(); load != "" {
		fmt.Fprintf(&b, "Load of the machine (1, 5, 15 minutes, and on Linux running/all, last pid): %s", load)
	}
	b.WriteString("Processes at that moment:\n")
	found := false
	for _, p := range below(root) {
		if isTestProgram(p) {
			found = true
			fmt.Fprintf(&b, "  test program %d (%s), %s, threads:\n", p.pid, p.state, cpuTime(p.pid))
			b.WriteString(threadStates(p.pid))
			b.WriteString(stacks(p.pid))
			continue
		}
		args := commandLine(p.pid)
		if len(args) > 160 {
			args = args[:160] + "..."
		}
		fmt.Fprintf(&b, "  %d (%s) %s\n", p.pid, p.state, args)
	}
	if !found {
		b.WriteString("  no test program: the build had not ended, so this is a slow build or a hang of the compiler, not of a test\n")
	}
	s := b.String()
	if len(s) > maxStuckReport {
		s = s[:maxStuckReport] + "\n...\n"
	}
	return s
}

// cpuTime says how much processor time pid has used and how long it has lived: a
// run that is only slow has used much of it, one that waits for ever has used little.
func cpuTime(pid int) string {
	if onMac {
		return macTimes(ask("ps", "-o", "utime=,time=,etime=", "-p", strconv.Itoa(pid)))
	}
	stat, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	if err != nil {
		return "no times"
	}
	at := bytes.LastIndexByte(stat, ')')
	if at < 0 {
		return "no times"
	}
	fields := strings.Fields(string(stat[at+1:]))
	if len(fields) < 20 {
		return "no times"
	}
	const tick = 100.0 // USER_HZ
	num := func(i int) float64 {
		n, _ := strconv.ParseFloat(fields[i], 64)
		return n
	}
	user, system, started := num(11)/tick, num(12)/tick, num(19)/tick
	lived := "?"
	if up, err := os.ReadFile("/proc/uptime"); err == nil {
		if f := strings.Fields(string(up)); len(f) > 0 {
			if n, err := strconv.ParseFloat(f[0], 64); err == nil {
				lived = fmt.Sprintf("%.1f", n-started)
			}
		}
	}
	return timesText(user, system, lived)
}

// timesText is what cpuTime says: seconds of the processor, and the seconds
// that the process has lived.
func timesText(user, system float64, lived string) string {
	return fmt.Sprintf("%.1f s of user time and %.1f s of system time in %s s", user, system, lived)
}

// threadStates counts the threads of pid by what they wait in: their state and the
// system call of the kernel that they sleep in (wchan).
func threadStates(pid int) string {
	if onMac {
		return macThreadStates(ask("ps", "-M", "-p", strconv.Itoa(pid)))
	}
	tasks, err := os.ReadDir(fmt.Sprintf("/proc/%d/task", pid))
	if err != nil {
		return ""
	}
	count := map[string]int{}
	for _, task := range tasks {
		base := fmt.Sprintf("/proc/%d/task/%s/", pid, task.Name())
		stat, err := os.ReadFile(base + "stat")
		if err != nil {
			continue
		}
		at := bytes.LastIndexByte(stat, ')')
		if at < 0 || at+2 >= len(stat) {
			continue
		}
		state := string(stat[at+2 : at+3])
		wchan, _ := os.ReadFile(base + "wchan")
		count[state+" "+string(wchan)]++
	}
	return statesText(len(tasks), count)
}

// statesText is what threadStates says: how many threads there are, and how many
// of them are in each state.
func statesText(threads int, count map[string]int) string {
	keys := make([]string, 0, len(count))
	for k := range count {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	fmt.Fprintf(&b, "    %d threads\n", threads)
	for _, k := range keys {
		fmt.Fprintf(&b, "    %5d  state and wait: %s\n", count[k], k)
	}
	return b.String()
}

var (
	frameAddress  = regexp.MustCompile(`(?m)^(#\d+)\s+0x[0-9a-f]+ in `)
	threadHeading = regexp.MustCompile(`(?m)^Thread \d+ .*$`)
)

// stacks returns the stacks of all the threads of pid, with the threads whose
// stacks are the same together, from gdb, or from eu-stack when gdb is not
// installed; "" when neither is, or when none of them may attach.
func stacks(pid int) string {
	limit := gdbTime
	if onMac {
		limit = sampleTime
	}
	ctx, stop := context.WithTimeout(context.Background(), limit)
	defer stop()
	var out []byte
	var err error
	switch {
	case onMac && have("sample"):
		if why := NoAttach(); why != "" {
			return "    (the stacks could not be read: " + why + ")\n"
		}
		return macStacks(ctx, pid)
	case have("gdb"):
		out, err = exec.CommandContext(ctx, "gdb", "-p", strconv.Itoa(pid), "-batch",
			"-ex", "set pagination off", "-ex", "thread apply all bt 40").CombinedOutput()
	case have("eu-stack"):
		out, err = exec.CommandContext(ctx, "eu-stack", "-p", strconv.Itoa(pid)).CombinedOutput()
	case onMac:
		return "    (sample is not installed: no stacks)\n"
	default:
		return "    (neither gdb nor eu-stack is installed: no stacks)\n"
	}
	if err != nil && len(out) == 0 {
		return fmt.Sprintf("    (the stacks could not be read: %v)\n", err)
	}
	return groupStacks(string(out))
}

func have(program string) bool {
	_, err := exec.LookPath(program)
	return err == nil
}

// groupStacks puts the threads of a dump of gdb or eu-stack that have the same
// stack together: "N threads" and the stack once, the largest group first.
func groupStacks(dump string) string {
	dump = frameAddress.ReplaceAllString(dump, "$1 ")
	var blocks []string
	if threadHeading.MatchString(dump) {
		locs := threadHeading.FindAllStringIndex(dump, -1)
		for i, loc := range locs {
			end := len(dump)
			if i+1 < len(locs) {
				end = locs[i+1][0]
			}
			blocks = append(blocks, dump[loc[1]:end])
		}
	} else {
		blocks = strings.Split(dump, "\nTID ")
	}
	return groupBlocks(blocks)
}

// groupBlocks is groupStacks for a dump that is already one text for each
// thread.
func groupBlocks(blocks []string) string {
	groups := map[string]int{}
	for _, block := range blocks {
		groups[strings.TrimSpace(block)]++
	}
	keys := make([]string, 0, len(groups))
	for k := range groups {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if groups[keys[i]] != groups[keys[j]] {
			return groups[keys[i]] > groups[keys[j]]
		}
		return keys[i] < keys[j]
	})
	var b strings.Builder
	for _, k := range keys {
		fmt.Fprintf(&b, "    --- %d thread(s) with this stack:\n", groups[k])
		for _, line := range strings.Split(k, "\n") {
			b.WriteString("    ")
			b.WriteString(line)
			b.WriteByte('\n')
		}
	}
	return b.String()
}
