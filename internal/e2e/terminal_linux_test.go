package e2e

import (
	"os"
	"strconv"
	"syscall"
	"testing"
	"unsafe"
)

// openTerminal returns the two sides of a new terminal of Linux: the one that shows it, and the one of its programs.
func openTerminal(t *testing.T) (terminal, other *os.File) {
	t.Helper()
	terminal, err := os.OpenFile("/dev/ptmx", os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		t.Skipf("no terminal: %v", err)
	}
	t.Cleanup(func() {
		if err := terminal.Close(); err != nil {
			t.Error(err)
		}
	})
	var locked, number int32
	ask := func(what uintptr, at *int32) {
		if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, terminal.Fd(), what, uintptr(unsafe.Pointer(at))); e != 0 {
			t.Fatal(e)
		}
	}
	ask(syscall.TIOCSPTLCK, &locked)
	ask(syscall.TIOCGPTN, &number)
	if other, err = os.OpenFile("/dev/pts/"+strconv.Itoa(int(number)), os.O_RDWR|syscall.O_NOCTTY, 0); err != nil {
		t.Fatal(err)
	}
	return terminal, other
}
