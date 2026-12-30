package build

import (
	"encoding/binary"
	"syscall"
)

func hostMiB() int64 {
	// Sysctl strips a trailing NUL even for binary data.
	raw, err := syscall.Sysctl("hw.memsize")
	if err != nil || len(raw) < 7 {
		return 0
	}
	var data [8]byte
	copy(data[:], raw)
	return int64(binary.NativeEndian.Uint64(data[:]) >> 20)
}
