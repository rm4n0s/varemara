// Package cpu has the features of processors that SPEC §5.4 names: the
// instructions that only some processors of a target have. The checker, the
// lowering, the backends and the package cpu of the library use the same
// numbers.
package cpu

import (
	"os"
	"runtime"
	"strings"

	"github.com/rm4n0s/errors"
)

// Features is a set of features, one bit for each. The bits are those of
// the constants of std/cpu.
type Features uint32

// The features of x86-64, then those of arm64. AES is one of both.
const (
	SSSE3 Features = 1 << iota
	SSE41
	SSE42
	AVX
	AVX2
	BMI2
	AES
	PCLMUL
	SHA
	NEON
	PMULL
	SHA2
)

// table has every feature in the order of the bits.
var table = [...]struct {
	name    string   // how //vare:cpu and -cpu write it; "" for one that every processor of its target has
	system  string   // how Linux names it in /proc/cpuinfo
	amd64   bool     // a processor for x86-64 can have it
	arm64   bool     // a processor for arm64 can have it
	implies Features // what a processor with it has too
}{
	{name: "ssse3", system: "ssse3", amd64: true},
	{name: "sse4.1", system: "sse4_1", amd64: true, implies: SSSE3},
	{name: "sse4.2", system: "sse4_2", amd64: true, implies: SSE41 | SSSE3},
	{name: "avx", system: "avx", amd64: true, implies: SSE42 | SSE41 | SSSE3},
	{name: "avx2", system: "avx2", amd64: true, implies: AVX | SSE42 | SSE41 | SSSE3},
	{name: "bmi2", system: "bmi2", amd64: true},
	{name: "aes", system: "aes", amd64: true, arm64: true},
	{name: "pclmul", system: "pclmulqdq", amd64: true},
	{name: "sha", system: "sha_ni", amd64: true},
	{name: "", system: "asimd", arm64: true},
	{name: "pmull", system: "pmull", arm64: true},
	{name: "sha2", system: "sha2", arm64: true},
}

// Parse returns the features of a list with commas between the names, and
// the names in it that are none.
func Parse(list string) (Features, []string) {
	var f Features
	var unknown []string
	for _, name := range strings.Split(list, ",") {
		name = strings.TrimSpace(name)
		found := false
		for i, e := range table {
			if e.name == name && name != "" {
				f |= 1 << i
				found = true
			}
		}
		if !found {
			unknown = append(unknown, name)
		}
	}
	return f, unknown
}

// Known returns the names of every feature, for a message.
func Known() string { return (^Features(0)).String() }

// String returns the names with commas between them, in the order of the
// bits.
func (f Features) String() string { return strings.Join(f.Names(), ", ") }

// Names returns the names of the features.
func (f Features) Names() []string {
	var names []string
	for i, e := range table {
		if f&(1<<i) != 0 && e.name != "" {
			names = append(names, e.name)
		}
	}
	return names
}

// All returns f with everything that a processor with f has too: the
// instructions of AVX2 come with those of AVX and of SSE 4.
func (f Features) All() Features {
	all := f
	for i, e := range table {
		if f&(1<<i) != 0 {
			all |= e.implies
		}
	}
	return all
}

// Has reports whether f has all of g.
func (f Features) Has(g Features) bool { return f&g == g }

// On returns those of f that a processor of the architecture can have, by its
// name in Go.
func (f Features) On(arch string) Features {
	var on Features
	for i, e := range table {
		if arch == "amd64" && e.amd64 || arch == "arm64" && e.arm64 {
			on |= f & (1 << i)
		}
	}
	return on
}

// cpuinfo is where Linux says what the processor has, less what the system
// does not allow: without the saving of the ymm registers it names no avx.
const cpuinfo = "/proc/cpuinfo"

// Host returns the features of the processor that the compiler runs on. It
// fails with the tag HostUnknown on a system that does not say it.
func Host() (Features, error) { return host(cpuinfo, runtime.GOARCH) }

// host reads the features of a processor of the architecture given from the
// file.
func host(file, arch string) (Features, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return 0, errors.NewErr(TagHostUnknown, err).SetMetadata("file", file)
	}
	return parseInfo(string(data)).On(arch), nil
}

// parseInfo returns the features of the first processor of the file.
func parseInfo(text string) Features {
	var f Features
	for line := range strings.Lines(text) {
		key, value, _ := strings.Cut(line, ":")
		if key = strings.TrimSpace(key); key != "flags" && key != "Features" {
			continue
		}
		for _, word := range strings.Fields(value) {
			for i, e := range table {
				if e.system == word {
					f |= 1 << i
				}
			}
		}
		break
	}
	return f
}

// TagHostUnknown is the tag of the error of Host when the system does not say
// what the processor has.
const TagHostUnknown = "HostUnknown"
