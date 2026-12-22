package build

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/obj"
	"github.com/rm4n0s/varemara/internal/source"
)

// The checked mode (SPEC §22.4, -checked): the lowered form is handed over as a
// file, and what a backend writes is made of that file and of nothing else that
// the front end knows.

// loweredSuffix is the end of the name of that file, behind the name of the
// program.
const loweredSuffix = ".low"

// checkedOptions sets what the checked mode asks of the other options: no
// vectors, strict C, no debug information, and no cache. (That a backend uses no
// rewrite rule there is its own affair: cgen.Options and native.Options.)
func (o *Options) checkedOptions() {
	if o.Checked {
		o.NoSIMD, o.Debug, o.Cache = true, false, ""
		o.StrictC = o.Backend == BackendC
	}
}

// askValidator asks the validator for its version, and demands that of the
// compiler. It fails with ValidatorMissing when there is none that can be
// started, with WrongValidator for one of another version, and with the tags of
// made.tool.
func (o *Options) askValidator() error {
	// Its file, wherever the path of the user has it, for the manifest.
	file, err := exec.LookPath(o.Validator)
	if err == nil {
		file, err = filepath.Abs(file)
	}
	var out []byte
	if err == nil {
		out, err = exec.Command(file, "-version").Output()
	}
	if err != nil {
		removeProgram(o.Output) // what an earlier build left would pass for a checked program
		return errors.NewErrf(TagValidatorMissing, "-checked needs the validator varecheck beside the compiler, or the one that -validator names (go build -o <file> ./cmd/varecheck makes it): %w", err).SetMetadata("validator", o.Validator)
	}
	if got, want := strings.TrimSpace(string(out)), "varecheck "+o.Version; got != want {
		removeProgram(o.Output)
		return errors.New(TagWrongValidator, "the validator is not that of this version of the compiler: it says "+strconv.Quote(got)+" and not "+strconv.Quote(want), "validator", o.Validator)
	}
	return o.made.tool(file, "-version")
}

// origin is what the validator has to know of the build besides the two files:
// what was asked for, and the files of the program that no backend writes from
// the lowered form, by the names of written, which writtenNames made. A file that
// the compiler itself puts beside the program is named behind compilerPrefix. It
// fails with the tags of cFiles.
func (o *Options) origin(pkgs []*Package, prog *lower.Program, written *source.Set, isNative, withC bool) (lower.Origin, error) {
	from := lower.Origin{Target: o.Target, Entry: o.Entry, Base: o.Base}
	switch o.mode() {
	case ModeSanitize:
		from.Sanitizer = lower.SanitizeAddress
	case ModeThreads:
		from.Sanitizer = lower.SanitizeThread
	}
	if from.Target == "" {
		from.Target = runtime.GOOS + "/" + runtime.GOARCH
	}
	for _, f := range written.Files() {
		if strings.HasSuffix(f.Name, asmExt) {
			from.Files = append(from.Files, f.Name)
		}
	}
	if !withC {
		return from, nil
	}
	files, err := cFiles(pkgs)
	if err != nil {
		return from, err
	}
	own := ownModule(pkgs)
	for _, name := range files {
		for _, p := range pkgs {
			if dir, ok := sourceDir(p); ok && dir == filepath.Dir(name) {
				from.Files = append(from.Files, path.Join(placeOf(p, own), filepath.Base(name)))
				break
			}
		}
	}
	for _, p := range pkgs {
		if p.Result != nil && len(p.Result.Pkg.Includes()) > 0 {
			from.Files = append(from.Files, compilerPrefix+lower.GluePrefix(p.Path)+"_glue.c")
		}
	}
	if isNative {
		from.Files = append(from.Files, compilerPrefix+"start.c")
	}
	if prog.Thread != nil {
		from.Files = append(from.Files, compilerPrefix+"threads.c")
	}
	return from, nil
}

// compilerPrefix stands in the lowered form before the name of a file that the
// compiler wrote itself and that no package has. The names of the others are
// places in a module (debugNames), and `start.c` may be one of them.
const compilerPrefix = "compiler:"

// handedOver is the file with the lowered form of a program, which lies there
// until the build ends.
type handedOver struct {
	file string
	work string // the directory to take away, or ""
}

// close takes the file away when it was not asked for with -keep.
func (h *handedOver) close() {
	if h.work != "" {
		_ = os.RemoveAll(h.work)
	}
}

// throughFile writes the program into a file, in the directory of -keep or in
// one that it makes, and returns the file with the program that it has and the
// set of its positions.
//
// It fails with LoweredFileFailed when the file cannot be made or opened, and
// with the tags of lower.WriteFile and lower.ReadFile.
func throughFile(opts Options, prog *lower.Program, set *source.Set) (_ *handedOver, _ *lower.Program, _ *source.Set, err error) {
	h := &handedOver{}
	defer func() {
		if err != nil {
			h.close()
		}
	}()
	dir := opts.Keep
	if dir == "" {
		if h.work, err = os.MkdirTemp(opts.TempDir, "varemara-checked-"); err != nil {
			return nil, nil, nil, errors.NewErr(TagLoweredFileFailed, err)
		}
		dir = h.work
	} else if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, nil, nil, errors.NewErr(TagLoweredFileFailed, err).SetMetadata("dir", dir)
	}
	h.file = filepath.Join(dir, filepath.Base(opts.Output)+loweredSuffix)
	if opts.Keep != "" {
		opts.made.keep(h.file)
	}
	out, err := os.Create(h.file)
	if err != nil {
		return nil, nil, nil, errors.NewErr(TagLoweredFileFailed, err).SetMetadata("file", h.file)
	}
	if err := lower.WriteFile(out, prog, set); err != nil {
		_ = out.Close()
		return nil, nil, nil, err
	}
	if err := out.Close(); err != nil {
		return nil, nil, nil, errors.NewErr(TagLoweredFileFailed, err).SetMetadata("file", h.file)
	}
	in, err := os.Open(h.file)
	if err != nil {
		return nil, nil, nil, errors.NewErr(TagLoweredFileFailed, err).SetMetadata("file", h.file)
	}
	defer func() { _ = in.Close() }()
	read, positions, err := lower.ReadFile(h.file, in)
	if err != nil {
		return nil, nil, nil, err
	}
	return h, read, positions, nil
}

// uncheckedSuffix is the end of the name of a native program until the
// validator has seen it, so that no file has the name of the program that was
// not checked.
const uncheckedSuffix = ".unchecked"

// nativeProgram writes a native program that no C compiler links, compares it
// with its lowered form, and gives it its name when everything is shown. When ask ends
// the build there is no program to compare.
//
// It fails with the tags of write and of validate, and with obj.TagExeWriteFailed
// when the program cannot get its name.
func (h *handedOver) nativeProgram(opts Options, write func(Options) error, ask *stackAsk, res *Result) error {
	name := opts.Output
	opts.Output += uncheckedSuffix
	defer func() { _ = os.Remove(opts.Output) }()
	if err := write(opts); err != nil || ask.ended(res) {
		return err
	}
	last := opts
	last.Output = name
	if shown, err := h.validate(last, "-native", opts.Output, res); err != nil || !shown {
		return err
	}
	if err := os.Rename(opts.Output, name); err != nil {
		return errors.NewErr(obj.TagExeWriteFailed, err).SetMetadata("file", name)
	}
	return nil
}

// removeProgram removes the program with the name of the output, which an
// earlier build left or this one wrote. A directory is neither: os.Remove
// would take an empty one away.
func removeProgram(name string) {
	if info, err := os.Lstat(name); err == nil && !info.IsDir() {
		_ = os.Remove(name)
	}
}

// Validation is what the validator said of a program (SPEC §22.5).
type Validation struct {
	Version        string   `json:"version"` // of the validator
	Functions      int      `json:"functions"`
	FunctionsShown int      `json:"functionsShown"`
	Tables         int      `json:"tables"`
	TablesShown    int      `json:"tablesShown"`
	Entries        int      `json:"entries"`
	Taken          []string `json:"taken"` // the files that are a part of the program as they were written

	// Messages say what is not shown, a line for each. There are none in a
	// program that was written.
	Messages []string `json:"-"`

	// Linker is the C compiler that linked a native program, which the
	// validator did not see, or "".
	Linker string `json:"-"`
}

// Shown says whether everything is, so that the program was written.
func (v *Validation) Shown() bool { return len(v.Messages) == 0 }

// validate starts the validator with the file that a backend wrote, behind the
// flag what, keeps what it says in res, and reports whether it shows
// everything. When it does not, or fails, no file has the name of the output.
//
// It fails with ValidatorFailed when the validator ends with another code than 0
// and 1, or says something that does not fit its code.
func (h *handedOver) validate(opts Options, what, file string, res *Result) (bool, error) {
	opts.Timings.start(StageValidate)
	cmd := exec.Command(opts.Validator, "-json", "-lowered", h.file, what, file)
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	err := cmd.Run()
	code := cmd.ProcessState.ExitCode() // -1 when it did not start or a signal ended it
	lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
	v := &Validation{Messages: lines[:len(lines)-1], Linker: res.linkedBy}
	all := false
	if code == 0 || code == 1 {
		if err = json.Unmarshal([]byte(lines[len(lines)-1]), v); err == nil {
			all = v.Version == opts.Version && v.FunctionsShown == v.Functions && v.TablesShown == v.Tables && v.Shown()
		}
	}
	if err != nil || all != (code == 0) || v.Shown() != (code == 0) {
		removeProgram(opts.Output)
		return false, errors.New(TagValidatorFailed, "the validator failed: no file was written", "validator", opts.Validator, "exit code", code, "output", strings.TrimSpace(out.String()+errOut.String()))
	}
	res.Validation = v
	if code == 1 {
		removeProgram(opts.Output)
	}
	return code == 0, nil
}

const (
	// TagLoweredFileFailed is the tag of the error of Build when the file with
	// the lowered form of a build with -checked cannot be made or opened.
	TagLoweredFileFailed = "LoweredFileFailed"
	// TagValidatorMissing is the tag of the error of Build with -checked when
	// the validator cannot be started.
	TagValidatorMissing = "ValidatorMissing"
	// TagWrongValidator is the tag of the error of Build with -checked for a
	// validator of another version than the compiler.
	TagWrongValidator = "WrongValidator"
	// TagValidatorFailed is the tag of the error of Build with -checked when the
	// validator ends without a result.
	TagValidatorFailed = "ValidatorFailed"
)
