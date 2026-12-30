package build

import (
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/rm4n0s/errors"
)

// A Runner is how a program is started that was built for a target (SPEC
// §23.5).
type Runner struct {
	Command   []string // what stands in front of the program and its arguments; nil when the program starts itself
	Env       []string // the variables that the command needs besides those of the compiler
	simulator bool     // simctl passes only prefixed variables
	device    bool     // the program runs on a device of Android, which has other files (With)

	// opens adds directories to what the command opens for a module of WebAssembly;
	// nil for a program that opens files itself.
	opens func(r *Runner, dirs []string)
}

// Opens returns the runner that lets the program open files below the directories too,
// given by their absolute paths: a module of WebAssembly can open none but those below
// the directories that its host names, and only the current one is among them always
// (SPEC §23.5). Of a program that opens files itself it is the runner as it was.
func (r Runner) Opens(dirs ...string) Runner {
	if r.opens == nil {
		return r
	}
	dirs = slices.DeleteFunc(slices.Clone(dirs), func(dir string) bool { return !filepath.IsAbs(dir) })
	r.Command, r.Env = slices.Clip(r.Command), slices.Clip(r.Env)
	r.opens(&r, dirs)
	return r
}

// emulators has the programs that run those of another processor or system, for
// each target: the first one that the machine has.
var emulators = map[string][]string{
	crossTarget:   {"qemu-aarch64-static", "qemu-aarch64"},
	riscvTarget:   {"qemu-riscv64-static", "qemu-riscv64"},
	windowsTarget: {"wine", "wine64"},
}

// emulatorPrefix is the variable in which QEMU gets the directory that has the
// shared libraries of a program.
const emulatorPrefix = "QEMU_LD_PREFIX"

// emulatorVariable tells a program the name of the emulator that it runs in: a test
// leaves out by it what only a real system does (SPEC §23.5).
const emulatorVariable = "VAREMARA_EMULATOR"

// FindRunner returns what starts the program of the build: command, the one of
// -exec, whose words have spaces between them; else nothing for the machine of
// the compiler; else a device for Android (NoDevice or AdbFailed), an emulator, or what runs a module of WebAssembly, which
// look finds as exec.LookPath does. It fails with the tag NoRunner when there is
// none, and with UnknownTarget.
func (o *Options) FindRunner(command string, look func(string) (string, error)) (Runner, error) {
	target, err := ParseTarget(o.Target)
	if err != nil {
		return Runner{}, err
	}
	if words := strings.Fields(command); len(words) > 0 {
		return Runner{Command: words}, nil
	}
	name := target.String()
	if target.ofHost() && (name == hostTarget() || target.Processor == "amd64") {
		// A Mac with an arm64 processor starts a program for x86-64 with Rosetta by itself.
		return Runner{}, nil
	}
	if name == TargetSimulator {
		return o.simulator(look)
	}
	if target.System == systemAndroid {
		return o.deviceRunner(target, look)
	}
	if name == TargetWasi {
		if r, ok := wasiRunner(look); ok {
			return r, nil
		}
	}
	if name == TargetPage {
		if r, ok := pageRunner(look); ok {
			return r, nil
		}
	}
	for _, emulator := range emulators[name] {
		path, err := look(emulator)
		if err != nil {
			continue
		}
		r := Runner{Command: []string{path}, Env: []string{emulatorVariable + "=" + emulator}}
		if sysroot := o.sysroot(target); sysroot != "" {
			r.Env = append(r.Env, emulatorPrefix+"="+sysroot)
		}
		return r, nil
	}
	return Runner{}, errors.New(TagNoRunner, "cannot run a program for "+name+" on this machine: give -exec", "target", name)
}

// Start returns the command that starts the program with the arguments.
func (r Runner) Start(program string, args ...string) *exec.Cmd {
	words := append(append(append([]string{}, r.Command...), program), args...)
	return exec.Command(words[0], words[1:]...)
}

// TagNoRunner is the tag of the error of Options.FindRunner for a target whose
// programs this machine cannot run.
const TagNoRunner = "NoRunner"
