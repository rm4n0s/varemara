package build

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/rm4n0s/errors"
)

// A build for Android (SPEC §23.1): the clang of Android's NDK, which knows the
// headers and the libraries of every version of the system.

const (
	// NDKVariable is the variable of the environment with the directory of the
	// NDK, for a build without -ndk.
	NDKVariable = "ANDROID_NDK_HOME"
	// SDKVariable is the variable with the directory of Android's SDK, which has
	// the NDKs in its directory ndk, and adb in platform-tools.
	SDKVariable = "ANDROID_HOME"
	// DefaultAndroidAPI is the oldest version of Android that a program runs on
	// without -android-api, as an API level: Android 9 (SPEC P52).
	DefaultAndroidAPI = 28
)

// systemAndroid is the system of the targets of Android.
const systemAndroid = "android"

// androidTriples is how clang names the processors of Android; the level stands
// behind it.
var androidTriples = map[string]string{"arm64": "aarch64-linux-android", "amd64": "x86_64-linux-android"}

// processorMacros is what every C compiler for the processor defines.
var processorMacros = map[string]string{"arm64": "__aarch64__", "amd64": "__x86_64__"}

// androidAPI returns the API level that the program is built for.
func (o *Options) androidAPI() int {
	if o.AndroidAPI == 0 {
		return DefaultAndroidAPI
	}
	return o.AndroidAPI
}

// findNDK returns the directory of the NDK: the one of -ndk, else that of
// NDKVariable, else the one with the highest version in the directory ndk of the
// SDK (SDKVariable); "" when none of the three names one.
func (o *Options) findNDK() string {
	if o.NDK != "" {
		return o.NDK
	}
	if dir := os.Getenv(NDKVariable); dir != "" {
		return dir
	}
	sdk := os.Getenv(SDKVariable)
	if sdk == "" {
		return ""
	}
	entries, err := os.ReadDir(filepath.Join(sdk, "ndk"))
	if err != nil {
		return ""
	}
	newest := ""
	for _, e := range entries {
		if e.IsDir() && ndkVersion(e.Name()) != nil && (newest == "" || slices.Compare(ndkVersion(e.Name()), ndkVersion(newest)) > 0) {
			newest = e.Name()
		}
	}
	if newest == "" {
		return ""
	}
	return filepath.Join(sdk, "ndk", newest)
}

// ndkVersion returns the numbers of a version such as 30.0.16248370, which is the
// name of a directory of an NDK; nil for another name.
func ndkVersion(name string) []int {
	var version []int
	for _, part := range strings.Split(name, ".") {
		n, err := strconv.Atoi(part)
		if err != nil {
			return nil
		}
		version = append(version, n)
	}
	return version
}

// ndkTools returns the directory with the programs of the NDK in dir: the NDK
// has one for the system that it runs on; "" when it has no clang there.
func ndkTools(dir string) string {
	found, err := filepath.Glob(filepath.Join(dir, "toolchains", "llvm", "prebuilt", "*", "bin", "clang"))
	if err != nil || len(found) == 0 {
		return ""
	}
	return filepath.Dir(found[0])
}

// androidCompiler returns the C compiler of a build for the target, a system of
// Android: the clang of the NDK, with the target and its level; or the command of
// -cc, when that is not clang, which has to know both itself. It fails with the
// tag NoNDK when nothing names an NDK, with WrongNDK for a directory that is
// none, with UnknownAndroidAPI for a level that the
// NDK does not have, and with CCNotFound and WrongCompiler.
func (o *Options) androidCompiler(target Target) (Compiler, error) {
	if o.CC != "" && o.CC != "clang" {
		path, err := FindCC(o.CC)
		if err != nil {
			return Compiler{}, err
		}
		cc := Compiler{Path: path}
		if out, err := cc.probe(target); err != nil {
			return Compiler{}, errors.NewErrf(TagWrongCompiler, "the C compiler does not build for %s: leave -cc out for the one of the NDK, or give it the command of one that does: %w", target, err).
				SetMetadata("cc", path, "output", string(out))
		}
		return cc, nil
	}
	dir, err := fromHere(o.findNDK())
	if err != nil {
		return Compiler{}, err
	}
	if dir == "" {
		return Compiler{}, errors.New(TagNoNDK, "a program for "+target.String()+" needs Android's NDK: name its directory with -ndk or in the variable "+
			NDKVariable+", or the directory of the SDK that has it in the variable "+SDKVariable, "target", target.String())
	}
	tools := ndkTools(dir)
	if tools == "" {
		return Compiler{}, errors.New(TagWrongNDK, "the directory is not that of Android's NDK: it has no clang (toolchains/llvm/prebuilt/<system>/bin/clang)", "target", target.String(), "ndk", dir)
	}
	triple := androidTriples[target.Processor]
	levels := ndkLevels(filepath.Join(filepath.Dir(tools), "sysroot", "usr", "lib", triple))
	if api := o.androidAPI(); !slices.Contains(levels, api) {
		var names []string
		for _, level := range levels {
			names = append(names, strconv.Itoa(level))
		}
		return Compiler{}, errors.New(TagUnknownAndroidAPI, "the NDK has no files for this version of Android: -android-api takes one of "+strings.Join(names, ", "), "target", target.String(), "android-api", api, "ndk", dir)
	}
	return Compiler{Path: filepath.Join(tools, "clang"), Args: []string{"--target=" + triple + strconv.Itoa(o.androidAPI())}}, nil
}

// CompilerPath returns the path of the C compiler that a build with the options
// calls. It fails as Build does without one.
func (o *Options) CompilerPath() (string, error) {
	target, err := ParseTarget(o.Target)
	if err != nil {
		return "", err
	}
	cc, err := o.compiler(target)
	return cc.Path, err
}

// ndkLevels returns the API levels that the NDK has libraries for, from the
// lowest: the names of the directories in dir that are numbers.
func ndkLevels(dir string) []int {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil // no level: the caller says that the one asked for is not there
	}
	var levels []int
	for _, e := range entries {
		if n, err := strconv.Atoi(e.Name()); err == nil && e.IsDir() {
			levels = append(levels, n)
		}
	}
	slices.Sort(levels)
	return levels
}

// logFile is the file of C with what the runtime asks of the log of Android
// (std/runtime/print_libc_android.vare).
const logFile = "log.c"

// androidLog returns the text of logFile: the functions of a shared library, whose
// print goes to the log of the system under the name given (SPEC §23.3), and with ""
// those of a program or of a static library, which have a standard error output;
// they are weak, since a program may have two static libraries.
func androidLog(name string) string {
	text := "/* Written by the Varemara compiler. Do not edit. */\nconst char *vr_log_name(void);\nvoid vr_log_line(const char *text);\n\n"
	if name == "" {
		return text + "__attribute__((weak)) const char *vr_log_name(void) {\n    return (const char *)0;\n}\n\n__attribute__((weak)) void vr_log_line(const char *text) {\n    (void)text;\n}\n"
	}
	return "#include <android/log.h>\n" + text + "const char *vr_log_name(void) {\n    return " + strconv.QuoteToASCII(name) + ";\n}\n\n" +
		"void vr_log_line(const char *text) {\n    (void)__android_log_write(ANDROID_LOG_ERROR, vr_log_name(), text);\n}\n"
}

// writeAndroidLog writes logFile for the build into work, and into the directory
// of -keep, and returns what the C compiler gets: the file and, for a shared
// library, the library of the log.
func (o *Options) writeAndroidLog(work string) ([]string, error) {
	name := ""
	if o.Lib == LibShared {
		name = strings.TrimSuffix(filepath.Base(headerOf(o.Output)), ".h")
	}
	text := []byte(androidLog(name))
	src := filepath.Join(work, logFile)
	for _, dir := range []string{o.Keep, work} {
		if dir == "" {
			continue
		}
		if err := writeText(TagCWriteFailed, filepath.Join(dir, logFile), text); err != nil {
			return nil, err
		}
	}
	if o.Keep != "" {
		o.made.keep(filepath.Join(o.Keep, logFile))
	}
	if name == "" {
		return []string{src}, nil
	}
	return []string{src, "-llog"}, nil
}

const (
	// TagNoNDK is the tag of the error of Build for Android without its NDK.
	TagNoNDK = "NoNDK"
	// TagWrongNDK is the tag of the error of Build for a directory that is said to
	// be that of the NDK and has no C compiler.
	TagWrongNDK = "WrongNDK"
	// TagUnknownAndroidAPI is the tag of the error of Build for an -android-api
	// that the NDK has no files for.
	TagUnknownAndroidAPI = "UnknownAndroidAPI"
)
