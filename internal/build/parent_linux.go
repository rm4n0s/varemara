package build

import "syscall"

// endWithParent makes the system end the tool when the compiler is ended in a way
// that it cannot answer: whoever ends the group of the compiler does not reach the
// tool, which has its own. The system looks at the thread that started the tool, so
// runTool keeps it.
func endWithParent(attr *syscall.SysProcAttr) { attr.Pdeathsig = syscall.SIGKILL }
