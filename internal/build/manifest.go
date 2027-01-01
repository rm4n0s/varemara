package build

import (
	"bytes"
	"encoding/json"
	"maps"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/rm4n0s/errors"
)

// The manifest of a build (SPEC §22.12, -manifest): what a program was made of,
// each part with its hash. docs/qualification/README.md has the format. The
// fields of every struct stand in the order of their names in the file, so that
// the keys are sorted.

// A Manifest is the content of the file.
type Manifest struct {
	Checked   *ManifestCheck   `json:"checked,omitempty"`   // what the validator showed of a build with -checked
	Command   []string         `json:"command"`             // the command that builds the program again, in the directory of its module
	Generated []ManifestUnit   `json:"generated,omitempty"` // C project files, including unretained ones
	Inputs    []ManifestFile   `json:"inputs"`              // every file that the compiler read, by path
	Modules   []ManifestModule `json:"modules"`             // the modules that the program needs besides its own, by path
	Outputs   []ManifestFile   `json:"outputs"`             // every file that the build wrote, by path
	Target    string           `json:"target"`
	Tools     []ManifestTool   `json:"tools"` // the programs that the compiler started
	Compiler  ManifestCompiler `json:"varemara"`
}

// ManifestUnit describes one staged C project input and the translation
// options used to build it. A header has no independent compilation flags.
type ManifestUnit struct {
	Flags  []string `json:"flags,omitempty"`
	Path   string   `json:"path"`
	SHA256 string   `json:"sha256"`
}

// A ManifestFile is an input or an output. The path is the one from the directory
// of the module of the program; "std:runtime/panic.vare" for a file of the
// library, "example.org/units@v1.2.0:text/log.vare" for one of another module; and
// the last part alone for a file that lies elsewhere.
type ManifestFile struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

// A ManifestModule is a module that the program needs. One that a line replace
// takes from a directory, or that lies in the directory vendor, has that
// directory in place of a version; a replaced one has no hash, since vare.sum
// has none.
type ManifestModule struct {
	Dir     string `json:"dir,omitempty"`
	Path    string `json:"path"`
	SHA256  string `json:"sha256,omitempty"`
	Version string `json:"version,omitempty"`
}

// A ManifestTool is a program that the compiler started: the C compiler, or the
// validator.
type ManifestTool struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	SHA256  string `json:"sha256"`
	Version string `json:"version"` // the first line of what it says when it is asked for its version
}

// A ManifestCompiler is the compiler, as "varemara version -v" describes it.
type ManifestCompiler struct {
	Commit  string `json:"commit"`
	Go      string `json:"go"`
	Library string `json:"library"`
	SHA256  string `json:"sha256"`
	Version string `json:"version"`
}

// A ManifestCheck is what the validator showed of a build with -checked (SPEC
// §22.5).
type ManifestCheck struct {
	By        string   `json:"by"`                // the validator and its version
	Entries   int      `json:"entries"`           // the entries of the program
	Functions int      `json:"functions"`         // the functions that it showed equal to their lowered form
	NotShown  int      `json:"not_shown"`         // the functions and the tables that it did not: 0 in every program that was written
	Project   string   `json:"project,omitempty"` // digest returned for a checked C project
	Tables    int      `json:"tables"`            // the tables of data that it showed
	Taken     []string `json:"taken"`             // the files that are a part of the program as they were written
}

// manifest returns what the validator said, as a manifest has it.
func (v *Validation) manifest() *ManifestCheck {
	if v == nil {
		return nil
	}
	return &ManifestCheck{Project: v.Project, By: "varecheck " + v.Version, Entries: v.Entries, Functions: v.FunctionsShown,
		NotShown: v.Functions - v.FunctionsShown + v.Tables - v.TablesShown, Tables: v.TablesShown, Taken: append([]string{}, v.Taken...)}
}

// made collects what a build with Options.Manifest is made of. A nil one collects
// nothing.
type made struct {
	generated []ManifestUnit
	inputs    *inputs
	tools     []ManifestTool
	kept      []string // the files that -keep left
	root      string   // Options.ManifestRoot
}

// keep notes files that the build wrote for -keep.
func (m *made) keep(files ...string) {
	if m != nil {
		m.kept = append(m.kept, files...)
	}
}

// tool notes the program at file, which the build is about to start and which
// says its version when it gets the flag version. It fails with ManifestReadFailed
// when the file cannot be read.
func (m *made) tool(file, version string) error {
	if m == nil {
		return nil
	}
	content, err := os.ReadFile(file)
	if err != nil {
		return errors.NewErr(TagManifestReadFailed, err).SetMetadata("file", file)
	}
	// One that does not know the flag is named by its hash alone.
	ask := exec.Command(file, version)
	ask.Env = append(os.Environ(), "LC_ALL=C") // the language of the user is no input
	said, err := ask.Output()
	if err != nil {
		said = nil
	}
	line, _, _ := strings.Cut(string(said), "\n")
	shown := filepath.ToSlash(file)
	if home, err := os.UserHomeDir(); err == nil && home != "/" {
		if rest, ok := strings.CutPrefix(file, home+"/"); ok {
			shown = "~/" + filepath.ToSlash(rest)
		}
	}
	m.tools = append(m.tools, ManifestTool{Name: filepath.Base(file), Path: shown, SHA256: hashOf(content), Version: line})
	return nil
}

// listHeaders returns the flags with which a C compiler writes, beside the object
// file that it is asked for, which files it has read (made.headers).
func listHeaders(object string) []string {
	return []string{"-MMD", "-MF", object + headersExt}
}

// headersExt is the end of the name of that file.
const headersExt = ".d"

// headers notes the files that the C compiler has read for the object file, which
// it was asked for with the flags of listHeaders, but for those of the work
// directory: the C file and the headers that it includes, without those of the
// system. dir is the directory that the C compiler ran in. It fails with
// ManifestReadFailed.
func (m *made) headers(object, dir, work string) error {
	if m == nil {
		return nil
	}
	name := object + headersExt
	rule, err := os.ReadFile(name)
	if err != nil {
		return errors.NewErr(TagManifestReadFailed, err).SetMetadata("file", name)
	}
	for _, file := range dependencies(string(rule)) {
		if !filepath.IsAbs(file) {
			file = filepath.Join(dir, file)
		}
		if strings.HasPrefix(file, work+string(filepath.Separator)) {
			continue
		}
		content, err := os.ReadFile(file)
		if err != nil {
			return errors.NewErr(TagManifestReadFailed, err).SetMetadata("file", file)
		}
		m.inputs.file(file, content)
	}
	return nil
}

// dependencies returns the files that a rule of make names behind its colon, as
// gcc and clang write it: with a backslash in front of a blank and of "#", a
// dollar twice, and a backslash at the end of a line that goes on.
func dependencies(rule string) []string {
	rule = strings.ReplaceAll(rule, "\\\n", " ")
	_, rule, _ = strings.Cut(rule, ": ")
	var files []string
	var name strings.Builder
	end := func() {
		if name.Len() > 0 {
			files = append(files, name.String())
			name.Reset()
		}
	}
	for i := 0; i < len(rule); i++ {
		switch c := rule[i]; {
		case c == '\\' && i+1 < len(rule) && (rule[i+1] == ' ' || rule[i+1] == '#'),
			c == '$' && i+1 < len(rule) && rule[i+1] == '$':
			i++
			name.WriteByte(rule[i])
		case c == ' ' || c == '\n' || c == '\t':
			end()
		default:
			name.WriteByte(c)
		}
	}
	end()
	return files
}

// CC returns the name of the C compiler that a build started, or "".
func (r *Result) CC() string { return r.cc }

// InModule reports whether the file of a build with Options.Manifest lies in the
// directory of the module of the program.
func (r *Result) InModule(path string) bool {
	abs, err := filepath.Abs(path)
	if err != nil || r.made.inputs.mod == nil {
		return false
	}
	_, ok := below(r.made.inputs.mod.Dir, abs)
	return ok
}

// Named returns the name that the manifest of the build has for the file or the
// directory at path: its path from the directory of the module of the program (or
// from Options.ManifestRoot), or the last part of the path when it lies
// elsewhere.
func (r *Result) Named(path string) string {
	if r.made.root != "" {
		if rel, ok := below(r.made.root, path); ok {
			return rel
		}
	}
	return r.made.inputs.named(path)
}

// named is Result.Named for an input, which may lie in another module.
func (in *inputs) named(path string) string {
	abs, err := filepath.Abs(path)
	if err != nil {
		return filepath.Base(path)
	}
	// The directory of a module may lie in that of another, as vendor/ does: the
	// innermost has the file.
	name, inside := filepath.Base(abs), 0
	if in.mod != nil {
		if rel, ok := below(in.mod.Dir, abs); ok {
			name, inside = rel, len(in.mod.Dir)
		}
	}
	for _, m := range in.modules {
		rel, ok := below(m.Dir, abs)
		if !ok || rel == "." || len(m.Dir) <= inside {
			continue
		}
		inside = len(m.Dir)
		if name = m.Path + ":" + rel; !m.Replaced {
			name = m.Path + "@" + m.Version + ":" + rel
		}
	}
	return name
}

// below returns the path of file from the directory dir, with "/", when the file
// is the directory or lies in it.
func below(dir, file string) (string, bool) {
	rel, err := filepath.Rel(dir, file)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", false
	}
	return filepath.ToSlash(rel), true
}

// Manifest returns the manifest of the build that had the options and gave the
// result, with the command and the compiler given. The build had
// Options.Manifest. An output that is not there is left out with
// Options.ManifestRoot. It fails with ManifestReadFailed when one cannot be read.
func (r *Result) Manifest(opts Options, command []string, compiler ManifestCompiler) (*Manifest, error) {
	m := &Manifest{Generated: r.made.generated, Checked: r.Validation.manifest(), Command: command, Inputs: r.made.inputs.files(), Modules: r.made.inputs.needed(),
		Outputs: []ManifestFile{}, Target: opts.Target, Tools: r.made.tools, Compiler: compiler}
	if m.Target == "" {
		m.Target = runtime.GOOS + "/" + runtime.GOARCH
	}
	if m.Tools == nil {
		m.Tools = []ManifestTool{}
	}
	seen := map[string]bool{}
	for _, name := range append([]string{opts.Output}, r.made.kept...) {
		if seen[name] {
			continue
		}
		seen[name] = true
		content, err := os.ReadFile(name)
		if os.IsNotExist(err) && opts.ManifestRoot != "" {
			continue // the program has a mistake now, and nothing was written
		}
		if err != nil {
			return nil, errors.NewErr(TagManifestReadFailed, err).SetMetadata("file", name)
		}
		shown := r.Named(name)
		if rel, ok := below(opts.Keep, name); opts.Keep != "" && ok && name != opts.Output {
			shown = path.Join(r.Named(opts.Keep), rel)
		}
		m.Outputs = append(m.Outputs, ManifestFile{Path: shown, SHA256: hashOf(content)})
	}
	sortFiles(m.Outputs)
	return m, nil
}

func sortFiles(files []ManifestFile) {
	slices.SortFunc(files, func(a, b ManifestFile) int {
		if c := strings.Compare(a.Path, b.Path); c != 0 {
			return c
		}
		return strings.Compare(a.SHA256, b.SHA256)
	})
}

// files returns the files that were read, as the manifest has them.
func (in *inputs) files() []ManifestFile {
	list := slices.Clone(in.std)
	for _, i := range in.list {
		if i.Kind == inputFile || i.Kind == inputAsset {
			list = append(list, ManifestFile{Path: in.named(i.Path), SHA256: i.Sum})
		}
	}
	sortFiles(list)
	return slices.CompactFunc(list, func(a, b ManifestFile) bool { return a == b })
}

// needed returns the modules that the program needs, as the manifest has them.
func (in *inputs) needed() []ManifestModule {
	list := []ManifestModule{}
	if in.sum == nil {
		return list
	}
	for _, m := range in.modules {
		entry := ManifestModule{Path: m.Path}
		if m.Replaced || m.Vendored {
			entry.Dir = in.named(m.Dir)
		} else {
			entry.Version = m.Version
		}
		if !m.Replaced {
			entry.SHA256, _ = in.sum.Lookup(m.Path, m.Version)
		}
		list = append(list, entry)
	}
	return list
}

// stdFile notes a file of the library inside the compiler.
func (in *inputs) stdFile(name string, content []byte) {
	if in != nil {
		in.std = append(in.std, ManifestFile{Path: StdModule + ":" + name, SHA256: hashOf(content)})
	}
}

// Differences returns a line for each part of the build that is another one in
// now, a manifest of the same command, with the two hashes: the compiler, the
// tools, the inputs, the modules, and the outputs last, since they follow from
// the others. When the build of now did not come to its end, whole is false, and
// what now does not have is not told: the build did not come to it.
func (m *Manifest) Differences(now *Manifest, whole bool) []string {
	var lines []string
	compare := func(kind string, was, is map[string]string) {
		names := map[string]bool{}
		for name := range was {
			names[name] = true
		}
		for name := range is {
			names[name] = true
		}
		for _, name := range slices.Sorted(maps.Keys(names)) {
			a, b := was[name], is[name]
			if a == b || b == "" && !whole {
				continue
			}
			if a == "" {
				a = "none"
			}
			if b == "" {
				b = "none"
			}
			if name != "" {
				name = " " + name
			}
			lines = append(lines, "differs: "+kind+name+": "+a+" in the manifest, "+b+" now")
		}
	}
	hashes := func(files []ManifestFile) map[string]string {
		sums := map[string]string{}
		for _, f := range files {
			// Two files from elsewhere may have one name.
			sums[f.Path] = strings.TrimPrefix(sums[f.Path]+"+"+f.SHA256, "+")
		}
		return sums
	}
	tools := func(list []ManifestTool) map[string]string {
		sums := map[string]string{}
		for _, tool := range list {
			sums[tool.Name] = tool.SHA256
		}
		return sums
	}
	modules := func(list []ManifestModule) map[string]string {
		sums := map[string]string{}
		for _, mod := range list {
			sums[mod.Path] = strings.TrimSpace(mod.Version + mod.Dir + " " + mod.SHA256)
		}
		return sums
	}
	compare("compiler", map[string]string{"": m.Compiler.SHA256}, map[string]string{"": now.Compiler.SHA256})
	compare("tool", tools(m.Tools), tools(now.Tools))
	compare("input", hashes(m.Inputs), hashes(now.Inputs))
	units := func(list []ManifestUnit) (map[string]string, map[string]string) {
		sums, flags := map[string]string{}, map[string]string{}
		for _, u := range list {
			sums[u.Path] = u.SHA256
			if len(u.Flags) > 0 {
				// NUL separates arguments unambiguously, including flags
				// containing spaces. Report option changes independently.
				flags[u.Path] = hashOf([]byte(strings.Join(u.Flags, "\x00")))
			}
		}
		return sums, flags
	}
	oldFiles, oldFlags := units(m.Generated)
	newFiles, newFlags := units(now.Generated)
	compare("generated", oldFiles, newFiles)
	compare("flags", oldFlags, newFlags)
	compare("module", modules(m.Modules), modules(now.Modules))
	compare("output", hashes(m.Outputs), hashes(now.Outputs))
	return lines
}

// Format returns the file of the manifest: JSON with sorted keys, two blanks for
// each level, and a line feed at the end.
func (m *Manifest) Format() ([]byte, error) {
	var out bytes.Buffer
	enc := json.NewEncoder(&out)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(m); err != nil {
		return nil, errors.NewErr(TagManifestWriteFailed, err)
	}
	return out.Bytes(), nil
}

// WriteManifest writes the manifest to the file name. It fails with
// ManifestWriteFailed.
func WriteManifest(name string, m *Manifest) error {
	text, err := m.Format()
	if err != nil {
		return err
	}
	return writeText(TagManifestWriteFailed, name, text)
}

// ReadManifest reads the file name. It fails with ManifestReadFailed when it
// cannot be read, and with BadManifest when it is no manifest: other JSON, or one
// with a field that this compiler does not know.
func ReadManifest(name string) (*Manifest, error) {
	text, err := os.ReadFile(name)
	if err != nil {
		return nil, errors.NewErr(TagManifestReadFailed, err).SetMetadata("file", name)
	}
	m := &Manifest{}
	dec := json.NewDecoder(bytes.NewReader(text))
	dec.DisallowUnknownFields()
	if err := dec.Decode(m); err != nil {
		return nil, errors.NewErr(TagBadManifest, err).SetMetadata("file", name)
	}
	if dec.More() {
		return nil, errors.New(TagBadManifest, "the file is no manifest of a build: something stands behind it", "file", name)
	}
	if len(m.Command) < 2 || m.Command[0] != "build" {
		return nil, errors.New(TagBadManifest, "the file is no manifest of a build: it has no command that builds", "file", name)
	}
	return m, nil
}

const (
	// TagManifestReadFailed is the tag of the error of a file that a manifest
	// needs, or of a manifest, that cannot be read.
	TagManifestReadFailed = "ManifestReadFailed"
	// TagManifestWriteFailed is the tag of the error of WriteManifest.
	TagManifestWriteFailed = "ManifestWriteFailed"
	// TagBadManifest is the tag of the error of ReadManifest for a file that is
	// no manifest.
	TagBadManifest = "BadManifest"
)

// Normalize only the directories supplied by this build. Include paths
// for foreign sources refer to the package of that particular input.
func (d *cDriver) manifestUnits(jobs []cJob) []ManifestUnit {
	flags := map[string][]string{}
	for _, j := range jobs {
		f := slices.Clone(j.flags)
		for i, s := range f {
			switch {
			case s == prefixMap(d.work, "."):
				f[i] = prefixMap("<work>", ".")
			case i > 0 && f[i-1] == "-I":
				f[i] = "<package>"
			case strings.HasPrefix(s, "-ffile-prefix-map=") && j.unit.Include != "":
				f[i] = prefixMap("<package>", filepath.Dir(j.unit.Path))
			}
		}
		flags[j.unit.Path] = f
	}
	var units []ManifestUnit
	for _, p := range slices.Sorted(maps.Keys(d.tree.files)) {
		if p == checkedFile || p == "support/strict.list" {
			continue
		}
		units = append(units, ManifestUnit{Path: p, SHA256: hashOf([]byte(d.tree.files[p])), Flags: flags[p]})
	}
	return units
}
