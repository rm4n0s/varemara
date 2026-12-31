package build

import (
	"context"
	stderrors "errors"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara"
	"github.com/rm4n0s/varemara/internal/asm"
	"github.com/rm4n0s/varemara/internal/cgen"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/source"
)

// A cTree owns the exact bytes that leave the compiler. Disk names are
// used only while gathering inputs and never as identities in the tree.
type cTree struct {
	files                  map[string]string
	names                  map[string]string
	units                  []cUnit
	headers                map[string]bool
	link                   []string
	target                 Target
	lines                  bool
	profile                bool
	libraryHeader, exports string
}

type cUnit struct {
	Restricted bool        `json:"restricted,omitempty"`
	Path       string      `json:"path"`
	Source     string      `json:"source,omitempty"`
	Kind       string      `json:"kind"`
	Purpose    string      `json:"purpose,omitempty"`
	Include    string      `json:"include,omitempty"`
	Flags      []string    `json:"flags,omitempty"`
	Optional   []string    `json:"optionalFlags,omitempty"`
	Spans      []cgen.Span `json:"spans,omitempty"`
}

func (t *cTree) add(name, text string) error {
	if !fs.ValidPath(name) || name == "." || strings.ContainsAny(name, "\\\x00\r\n") {
		return errors.New(tagTreePath, "invalid project path", "path", name)
	}
	if t.files == nil {
		t.files = map[string]string{}
		t.names = map[string]string{}
	}
	for part := name; part != "."; part = path.Dir(part) {
		key := strings.ToLower(part)
		if prev, ok := t.names[key]; ok && (prev != part || part == name || t.has(part)) {
			return errors.New(tagTreeCollision, "conflicting project files", "path", name, "other", prev)
		}
		t.names[key] = part
	}
	t.files[name] = text
	return nil
}

func (t *cTree) has(name string) bool { _, ok := t.files[name]; return ok }

func (t *cTree) notices(notices fs.FS) error {
	err := fs.WalkDir(notices, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := fs.ReadFile(notices, name)
		if err != nil {
			return err
		}
		return t.add("notices/varemara/"+name, string(b))
	})
	if err != nil {
		if _, ok := errors.FromError(err); ok {
			return err
		}
		return errors.NewErr(tagReadNotices, err)
	}
	return nil
}

func (t *cTree) collect(opts Options, pkgs []*Package, prog *lower.Program, positions map[*lower.Global]source.Pos, added libraryObjects, res *Result, target Target) error {
	t.target = target
	dialect := asm.SourceELF
	switch {
	case hasFrameworks(target):
		dialect = asm.SourceMachO
	case target.System == systemWindows:
		dialect = asm.SourceCOFF
	}
	t.headers = map[string]bool{}
	inputs, err := CProjectSources(pkgs, res.Set)
	if err != nil {
		return err
	}
	cfg := cgen.Options{StrictC: opts.StrictC, Main: prog.Start != nil, Set: res.Set, CPU: opts.CPU.All(), Rules: opts.Rules, SymbolPrefix: symbolPrefix(target), Library: opts.Lib != "", Module: target.isWasm(), Sanitizer: sanitizerOf[opts.mode()]}
	if opts.units != nil {
		cfg.Names = opts.units.ask.cNames()
		if c := opts.units.checked; c != nil {
			if err := c.bind(opts, prog, inputs, positions); err != nil {
				return err
			}
			cfg.Set, cfg.Checked = c.set, true
		}
	}
	if target.System == systemWindows {
		cfg.Windows, cfg.Taken = true, windowsNames
		if opts.Lib == LibShared {
			for _, f := range exportedFuncs(pkgs) {
				cfg.Shown = append(cfg.Shown, f.Export())
			}
		}
	}
	p, err := cgen.Plan(prog, inputs, positions, cfg)
	if err != nil {
		return err
	}
	if opts.Checked {
		opts.units.checked.names = p.CheckedNames()
	}
	h := p.Headers()
	for _, file := range slices.Sorted(maps.Keys(h)) {
		if err := t.add(file, h[file]); err != nil {
			return err
		}
	}
	// Rendering reads a frozen definition inventory. Keep publication,
	// diagnostics and callbacks in source order regardless of job count.
	type rendered struct {
		text  string
		spans []cgen.Span
	}
	sources := make([]rendered, len(p.Units))
	if err := runCJobs(opts.context(), len(sources), opts.CWorkers(), func(_ context.Context, i int) error {
		u := p.Units[i]
		if u.Foreign == "" {
			if opts.Checked {
				text, err := p.CheckedSource(u.Path)
				sources[i].text = text
				return err
			}
			sources[i].text, sources[i].spans = p.Render(u.Path, t.lines)
		}
		return nil
	}); err != nil {
		return err
	}
	if opts.StrictC && opts.Keep != "" {
		// The rule reader only examines compiler-generated inputs.
		paths := slices.Sorted(maps.Keys(h))
		for _, u := range p.Units {
			if u.Foreign == "" {
				paths = append(paths, u.Path)
			}
		}
		slices.Sort(paths)
		if err := t.add("support/strict.list", strings.Join(paths, "\n")+"\n"); err != nil {
			return err
		}
	}
	dirs := map[string]string{}
	for i, u := range p.Units {
		if err := goOn(opts.context()); err != nil {
			return err
		}
		unit := cUnit{Path: u.Path, Source: u.Source, Kind: "generated", Purpose: u.Support, Restricted: opts.Release && p.Restricted(u.Path)}
		if u.Foreign != "" {
			unit.Kind = "foreign"
			unit.Include = path.Dir(u.Path)
			root := filepath.Dir(u.Foreign)
			if opts.units != nil {
				data, err := os.ReadFile(u.Foreign)
				if err != nil {
					return errors.NewErr(tagReadProjectFile, err).SetMetadata("file", u.Foreign)
				}
				if err := t.add(u.Path, string(data)); err != nil {
					return err
				}
				if opts.made != nil {
					opts.made.inputs.file(u.Foreign, data)
				}
				unit.Include = root
			} else if err := t.local(root, unit.Include, filepath.Base(u.Foreign), u.Path); err != nil {
				return err
			}
		} else {
			if u.File != nil && u.Support == "" {
				dirs[u.Package] = path.Dir(u.Path)
			}
			if opts.units != nil && opts.units.emitted != nil {
				opts.units.emitted(u.Path)
			}
			text, spans := sources[i].text, sources[i].spans
			unit.Spans = spans
			if u.Path == "support/threads.c" && hasFrameworks(target) {
				if size := darwinStackSize(opts.Sanitize, opts.StrictC || opts.Checked || len(prog.Counters) != 0); size != 0 {
					text = cgen.WithThreadStack(text, size)
				}
			}
			if err := t.add(unit.Path, text); err != nil {
				return err
			}
			if opts.units != nil && !opts.Checked && opts.made == nil && p.Empty(u.Path) {
				continue
			}
		}
		t.units = append(t.units, unit)
	}
	seen := map[string]bool{}
	for _, pkg := range pkgs {
		if pkg.outerOf != nil {
			continue
		}
		dir := dirs[pkg.Path]
		if root, ok := sourceDir(pkg); ok && opts.units == nil {
			dest := dir
			if pkg.Module != "" {
				for range strings.Count(strings.TrimPrefix(pkg.Source, pkg.Module), "/") {
					root = filepath.Dir(root)
					dest = path.Dir(dest)
				}
			}
			if !seen[dest] {
				seen[dest] = true
				if err := t.moduleNotices(os.DirFS(root), "notices/"+dest); err != nil {
					return err
				}
			}
		}
		if pkg.Result != nil && len(pkg.Result.Pkg.Includes()) != 0 {
			text, lines := glueFile(pkg)
			file := "support/adapters/" + dir + "/glue.c"
			include := "foreign/" + dir
			if err := t.add(file, text); err != nil {
				return err
			}
			if opts.units != nil {
				opts.units.adapters[file] = cAdapter{pkg, lines}
				include, _ = sourceDir(pkg)
			} else if err := t.includes(pkg.Dir, include, "", file, text); err != nil {
				return err
			}
			t.units = append(t.units, cUnit{Path: file, Kind: "adapter", Include: include, Purpose: "C declarations for " + pkg.Source})
		}
		for _, o := range pkg.Assembly {
			name := filepath.Base(o.Source.Name)
			file := "assembly/" + dir + "/" + name
			if err := t.add(file, o.ToolSource(dialect, res.Diags)); err != nil {
				return err
			}
			t.units = append(t.units, cUnit{Path: file, Source: path.Join(pkg.Source, name), Kind: "assembly"})
		}
	}
	for _, o := range added.calls {
		file := "support/assembly/" + filepath.Base(o.Source.Name)
		if err := t.add(file, o.ToolSource(dialect, res.Diags)); err != nil {
			return err
		}
		t.units = append(t.units, cUnit{Path: file, Source: o.Source.Name, Kind: "assembly", Purpose: "runtime adapter"})
	}
	link, err := linkFlags(pkgs, res.Set, hasFrameworks(target))
	if err != nil {
		return err
	}
	for _, flag := range link {
		// Library search directories are locations on the exporting host.
		// Resolve the named library on the machine which builds the tree.
		if opts.units != nil || !strings.HasPrefix(flag, "-L") {
			t.link = append(t.link, flag)
		}
	}
	slices.SortFunc(t.units, func(a, b cUnit) int { return strings.Compare(a.Path, b.Path) })
	t.profile = profiles(prog)
	if target.System == systemWindows {
		t.link = append(t.link, importFlags(prog)...)
	}
	if target.System == systemAndroid {
		name := ""
		if opts.Lib == LibShared {
			name = "program"
			if opts.units != nil {
				name = strings.TrimSuffix(filepath.Base(headerOf(opts.Output)), ".h")
			}
			t.link = append(t.link, "-llog")
		}
		const file = "support/android_log.c"
		if err := t.add(file, androidLog(name)); err != nil {
			return err
		}
		t.units = append(t.units, cUnit{Path: file, Kind: "generated", Purpose: "Android log output"})
	}
	if opts.units != nil {
		return t.prepareUnits(opts)
	}
	if opts.Lib != "" {
		funcs := exportedFuncs(pkgs)
		link := t.link
		if opts.Lib == LibShared {
			link = nil
		}
		t.libraryHeader = cgen.Header(pkgs[len(pkgs)-1].Source, prototypes(funcs), link)
		t.exports = exportNames(target, funcs)
	}
	return t.notices(varemara.Notices)
}

func (t *cTree) moduleNotices(root fs.FS, dest string) error {
	entries, err := fs.ReadDir(root, ".")
	if err != nil {
		return errors.NewErr(tagReadNoticeDir, err).SetMetadata("dir", dest)
	}
	for _, d := range entries {
		if !d.Type().IsRegular() {
			continue
		}
		base, _, _ := strings.Cut(strings.ToUpper(d.Name()), ".")
		switch base {
		case "COPYING", "LICENSE", "LICENCE", "NOTICE", "AUTHORS", "COPYRIGHT":
			file := d.Name()
			b, err := fs.ReadFile(root, file)
			if err != nil {
				return errors.NewErr(tagReadNoticeFile, err).SetMetadata("file", file)
			}
			if err := t.add(path.Join(dest, d.Name()), string(b)); err != nil {
				return err
			}
		}
	}
	return nil
}

// Read quoted includes relative to the including file, then the package
// root (the -I of buildGlue). An angle include supplied by the package
// takes precedence over a header of the SDK.
var cInclude = regexp.MustCompile(`(?m)^[ \t]*#[ \t]*(?:include|import)[ \t]*([^\r\n]*)`)

func (t *cTree) includes(root, prefix, rel, name, text string) error {
	text = strings.ReplaceAll(strings.ReplaceAll(text, "\\\r\n", ""), "\\\n", "")
	for _, m := range cInclude.FindAllStringSubmatchIndex(text, -1) {
		line := 1 + strings.Count(text[:m[0]], "\n")
		arg := text[m[2]:m[3]]
		open, close := "\"", "\""
		if strings.HasPrefix(arg, "<") {
			open, close = "<", ">"
		}
		raw, literal := strings.CutPrefix(arg, open)
		input, _, ok := strings.Cut(raw, close)
		if !literal || !ok || input == "" || path.IsAbs(input) || strings.ContainsAny(input, "\\\x00") {
			return errors.New(tagTreeInclude, "cannot represent this C include", "file", name, "line", line, "include", arg)
		}
		from := input
		if open == "\"" {
			from = path.Join(path.Dir(rel), input)
		}
		if !fs.ValidPath(from) || from == "." {
			return errors.New(tagTreeEscape, "C include leaves the package", "file", name, "line", line, "include", input)
		}
		if _, err := os.Lstat(filepath.Join(root, from)); os.IsNotExist(err) {
			if open == "<" {
				t.headers[input] = true
				continue
			}
			if fs.ValidPath(input) {
				from = input
			}
		}
		dst := path.Join(prefix, from)
		if !t.has(dst) {
			if err := t.local(root, prefix, from, dst); err != nil {
				return err
			}
		}
	}
	return nil
}

func (t *cTree) local(root, prefix, rel, name string) error {
	// Read through a rooted FS. An included symlink cannot escape the
	// package, and a circular include is copied only once.
	var b []byte
	r, err := os.OpenRoot(root)
	if err == nil {
		b, err = r.ReadFile(filepath.FromSlash(rel))
		err = stderrors.Join(err, r.Close())
	}
	if err != nil {
		return errors.NewErr(tagReadProjectFile, err).SetMetadata("file", name)
	}
	text := string(b)
	if err := t.add(name, text); err != nil {
		return err
	}
	return t.includes(root, prefix, rel, name, text)
}

const (
	tagTreePath        = "InvalidTreePath"
	tagTreeCollision   = "ProjectFileCollision"
	tagTreeInclude     = "UnsupportedProjectInclude"
	tagTreeEscape      = "ProjectIncludeEscape"
	tagReadProjectFile = "ProjectInputUnreadable"
	tagReadNoticeDir   = "ModuleNoticeDirUnreadable"
	tagReadNoticeFile  = "ModuleNoticeUnreadable"
	tagReadNotices     = "ProjectNoticesUnreadable"
)
