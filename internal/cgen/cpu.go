package cgen

import (
	_ "embed"
	"fmt"

	"github.com/rm4n0s/varemara/internal/cpu"
)

// preludeCPU is the part of the prelude that asks the processor what it has
// (SPEC §5.4). It is in the files of the programs that have the package cpu.
//
//go:embed prelude_cpu.h
var preludeCPU string

// cpuFeatures is the function of preludeCPU that a program calls.
const cpuFeatures = "vr_cpu_features"

// targets has the two macros for the attributes of the functions with
// //vare:cpu: the one for another processor than that of the C compiler is
// nothing.
const targets = `
/* What some functions may use besides the instructions of every processor. */
#if defined(__x86_64__)
#define VR_X86(X) X
#else
#define VR_X86(X)
#endif
#if defined(__aarch64__)
#define VR_ARM64(X) X
#else
#define VR_ARM64(X)
#endif
`

// CPUCheck returns the file of C that ends a program whose processor lacks one
// of the features need, which the flag -cpu let the whole program use (SPEC
// §5.4). It is a file of its own, built without those instructions, and runs
// before the function main, where the first of them may stand.
func CPUCheck(need cpu.Features) string {
	names := ""
	for _, name := range need.Names() {
		bit, _ := cpu.Parse(name)
		names += fmt.Sprintf("    {UINT32_C(%d), %q},\n", uint32(bit), name)
	}
	return `/* The check of the flag -cpu (section 5.4). */
#include <stdbool.h>
#include <stdint.h>
#include <stdlib.h>
#include <string.h>
#include <unistd.h>

#define VR_HELPER __attribute__((unused)) static inline
` + preludeCPU + `
static const struct {
    uint32_t bit;
    const char *name;
} needed[] = {
` + names + `};

__attribute__((constructor)) static void vr_need_cpu(void) {
    const uint32_t have = vr_cpu_features();
    char line[256] = "this program needs a processor with ";
    bool missing = false;
    for (size_t i = 0; i < sizeof needed / sizeof needed[0]; i++) {
        if ((have & needed[i].bit) == 0) {
            if (missing) {
                strcat(line, ", ");
            }
            strcat(line, needed[i].name);
            missing = true;
        }
    }
    if (missing) {
        strcat(line, "\n");
        if (write(2, line, strlen(line)) < 0) {
            _exit(2);
        }
        _exit(2);
    }
}
`
}
