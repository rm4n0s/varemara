package build

import (
	_ "embed" // the script adb.sh
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/rm4n0s/errors"
)

// A program for Android is started on a device, a phone or an emulator, through
// adb, the program of Android's SDK that talks to one (SPEC §23.5).

// adbScript copies the program to the device, runs it there, and gives back what
// it did.
//
//go:embed adb.sh
var adbScript string

// The variables of the environment that adbScript reads.
const (
	adbDirVariable   = "VAREMARA_ADB_DIR"
	adbFilesVariable = "VAREMARA_ADB_FILES"
	adbFD3Variable   = "VAREMARA_ADB_FD3"
)

// SerialVariable is the variable of the environment that names the device, as for
// adb itself; without it the first one that fits is taken.
const SerialVariable = "ANDROID_SERIAL"

// androidABIs is how Android names the processors.
var androidABIs = map[string]string{"arm64": "arm64-v8a", "amd64": "x86_64"}

// deviceRunner returns the runner for a program of the target, a system of
// Android: the first device of "adb devices" that runs programs for the processor
// and that has the version of the program or a later one. adb is the one that look
// finds, or that of the SDK. It fails with the tag NoDevice, whose message says
// why no device fits.
//
// A device whose own processor is another one, which runs the program through a
// translator of machine code (the emulator on x86-64), is an emulator of the
// processor for the program (emulatorVariable).
func (o *Options) deviceRunner(target Target, look func(string) (string, error)) (Runner, error) {
	adb, err := look("adb")
	if err != nil {
		adb, err = exec.LookPath(filepath.Join(os.Getenv(SDKVariable), "platform-tools", "adb"))
	}
	if err != nil {
		return Runner{}, errors.New(TagNoDevice, "a program for "+target.String()+" runs on a device, and the program adb of Android's SDK, which talks to one, is not installed", "target", target.String())
	}
	out, err := exec.Command(adb, "devices").Output()
	if err != nil {
		return Runner{}, errors.NewErrf(TagAdbFailed, "a program for %s runs on a device, and adb devices fails: %w", target, err).SetMetadata("adb", adb)
	}
	why, named := "there is no device in adb devices", os.Getenv(SerialVariable)
	if named != "" {
		why = "the device " + named + ", which " + SerialVariable + " names, is not in adb devices"
	}
	for _, serial := range deviceSerials(string(out), named) {
		out, err := exec.Command(adb, "-s", serial, "shell", "getprop ro.product.cpu.abilist; getprop ro.build.version.sdk").Output()
		lines := strings.Fields(string(out))
		if err != nil || len(lines) != 2 {
			why = "the device " + serial + " does not answer"
			continue
		}
		abis := strings.Split(lines[0], ",")
		if !slices.Contains(abis, androidABIs[target.Processor]) {
			why = "the device " + serial + " has another processor (" + lines[0] + ")"
			continue
		}
		if level, err := strconv.Atoi(lines[1]); err != nil || level < o.androidAPI() {
			why = "the device " + serial + " has the API level " + lines[1] + " of Android, and the program is for " + strconv.Itoa(o.androidAPI()) + " and later (-android-api)"
			continue
		}
		r := Runner{Command: []string{"/bin/sh", "-c", adbScript, "sh", adb, serial}, device: true}
		if abis[0] != androidABIs[target.Processor] {
			r.Env = []string{emulatorVariable + "=" + translatorName}
		}
		return r, nil
	}
	return Runner{}, errors.New(TagNoDevice, "a program for "+target.String()+" runs on a device: "+why, "target", target.String(), "adb", adb)
}

// translatorName is the name in emulatorVariable for a device that translates the
// machine code of the program.
const translatorName = "android-translator"

// deviceSerials returns the devices that are ready in what "adb devices" wrote, or
// the one named only, when only is not "".
func deviceSerials(text, only string) []string {
	var serials []string
	for _, line := range strings.Split(text, "\n") {
		words := strings.Fields(line)
		if len(words) == 2 && words[1] == "device" && (only == "" || words[0] == only) {
			serials = append(serials, words[0])
		}
	}
	return serials
}

// With returns the runner for a program that runs in the directory dir, "" for any,
// and that writes the files named, whose paths are arguments or variables of it.
// For a program on this machine that is nothing to say; a device gets the directory,
// and gives back the files. evidence says that the program writes into its file
// descriptor 3.
func (r Runner) With(dir string, evidence bool, files ...string) Runner {
	if r.simulator && dir != "" {
		if abs, err := filepath.Abs(dir); err == nil {
			r.Env = append(slices.Clone(r.Env), "SIMCTL_CHILD_VAREMARA_SIMULATOR_DIR="+abs, "SIMCTL_CHILD_TMPDIR="+os.TempDir())
		}
		return r
	}
	if !r.device {
		return r
	}
	r.Env = slices.Clone(r.Env)
	if dir != "" {
		if abs, err := filepath.Abs(dir); err == nil {
			dir = abs
		}
		r.Env = append(r.Env, adbDirVariable+"="+dir)
	}
	if len(files) > 0 {
		r.Env = append(r.Env, adbFilesVariable+"="+strings.Join(files, "\n"))
	}
	if evidence {
		r.Env = append(r.Env, adbFD3Variable+"=1")
	}
	return r
}

// Device returns the program adb and the name of the device that the runner starts
// programs on; "" for a runner of another kind.
func (r Runner) Device() (adb, serial string) {
	if !r.device {
		return "", ""
	}
	n := len(r.Command)
	return r.Command[n-2], r.Command[n-1]
}

const (
	// TagNoDevice is the tag of the error of Options.FindRunner when no device of
	// Android runs the program.
	TagNoDevice = "NoDevice"
	// TagAdbFailed is the tag of the error of Options.FindRunner when adb does not
	// say which devices there are.
	TagAdbFailed = "AdbFailed"
)
