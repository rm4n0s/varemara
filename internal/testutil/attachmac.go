package testutil

import (
	"context"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"
)

// attachTime is how long atos may take for its first answer about a process. It
// takes less than a second when the system lets it read the process.
const attachTime = 10 * time.Second

// NoAttach says why no tool of this machine reads another process, or returns "".
// The sanitizers have no names of functions then, and sample has no stacks. On a
// Mac whose developer mode is off the system asks the user for a password first,
// and in a session that shows no window the tool waits for that without an end.
// It asks the machine once.
func NoAttach() string { return noAttach() }

var noAttach = sync.OnceValue(func() string {
	if !onMac {
		return ""
	}
	return attachProblem(ask("DevToolsSecurity", "-status"), func() bool {
		ctx, stop := context.WithTimeout(context.Background(), attachTime)
		defer stop()
		cmd := exec.CommandContext(ctx, "atos", "-p", strconv.Itoa(os.Getpid()), "0x1")
		cmd.WaitDelay = time.Second // what atos started may hold its output open
		_ = cmd.Run()               // only whether it answers counts: 0x1 has no name
		return ctx.Err() == nil
	})
})

// attachProblem is NoAttach for a Mac whose DevToolsSecurity says status. Only
// with the developer mode off is answers called, which reports whether atos ends
// when it is asked about a process: a user whom the system trusts already gets the
// answer there too. With the mode on, a tool that hangs is a failure to look at.
func attachProblem(status string, answers func() bool) string {
	if !strings.Contains(status, "disabled") || answers() {
		return ""
	}
	return "the developer mode of this Mac is off (DevToolsSecurity -status), and atos did not answer about a process in " +
		attachTime.String() + ": without the mode the system asks for a password before a tool reads another process (sudo DevToolsSecurity -enable turns it on)"
}

// symbolized returns options, a variable of a sanitizer, so that a report does not
// wait for the names of functions when why, the answer of NoAttach, says that no
// tool can give them. The report then has addresses, and the exit code is the same.
func symbolized(options, why string) string {
	if why == "" {
		return options
	}
	return options + ":symbolize=0"
}
