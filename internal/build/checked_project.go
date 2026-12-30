package build

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"

	"github.com/rm4n0s/errors"
	"github.com/rm4n0s/varemara/internal/cgen"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/source"
)

// See LOWERED.md and SHAPES-c.md. The reader under check/ implements
// both formats independently. Field order is part of the encoding.
type checkedLayout struct {
	Version int
	Release bool
	Sources []checkedSource
	Globals []int
	Other   []string
}

type checkedSource struct {
	Path string
	File int
}

type checkedInventory struct {
	Version         int
	Lowered, Layout string
	Names           []string
	Files           []checkedInput
}

type checkedInput struct {
	Path, Sum string
	Flags     []string
}

type checkedProject struct {
	hand   *handedOver
	set    *source.Set
	layout checkedLayout
	raw    []byte
	names  []string
}

// The lowered position table numbers distinct module-relative names, in
// order of first appearance. A package under test can occur twice.
func (c *checkedProject) selectFiles(prog *lower.Program, set *source.Set, positions map[*lower.Global]source.Pos, units []cgen.Unit, pkgs []*Package, added libraryObjects, target Target, release bool) {
	l := &c.layout
	l.Version, l.Release = 1, release
	files := map[string]int{}
	for _, f := range set.Files() {
		if files[f.Name] == 0 {
			files[f.Name] = len(files) + 1
		}
	}
	dirs := map[string]string{}
	for _, u := range units {
		if u.Foreign != "" {
			l.Other = append(l.Other, u.Path)
			continue
		}
		f := set.File(u.File.Pos(0))
		l.Sources = append(l.Sources, checkedSource{u.Path, files[f.Name]})
		if u.Support == "" {
			dirs[u.Package] = path.Dir(u.Path)
		}
	}
	for _, v := range prog.Globals {
		n := 0
		if f := set.File(positions[v]); f != nil {
			n = files[f.Name]
		}
		l.Globals = append(l.Globals, n)
	}
	for _, pkg := range pkgs {
		if pkg.outerOf != nil {
			continue
		}
		dir := dirs[pkg.Path]
		if pkg.Result != nil && len(pkg.Result.Pkg.Includes()) != 0 {
			l.Other = append(l.Other, "support/adapters/"+dir+"/glue.c")
		}
		for _, o := range pkg.Assembly {
			l.Other = append(l.Other, "assembly/"+dir+"/"+filepath.Base(o.Source.Name))
		}
	}
	for _, o := range added.calls {
		l.Other = append(l.Other, "support/assembly/"+filepath.Base(o.Source.Name))
	}
	if target.System == systemAndroid {
		l.Other = append(l.Other, "support/android_log.c")
	}
	slices.Sort(l.Other)
}

// Rebind every declaration to the reread program. Neither the old pointers
// nor the original byte offsets have any meaning after the handoff.
func (c *checkedProject) bind(opts Options, prog *lower.Program, inputs []cgen.Unit, positions map[*lower.Global]source.Pos) error {
	data, err := json.Marshal(c.layout)
	if err != nil {
		return errors.NewErr(TagLoweredFileFailed, err)
	}
	name := c.hand.file + ".units"
	if err := writeText(TagLoweredFileFailed, name, data); err != nil {
		return err
	}
	if opts.Keep != "" {
		opts.made.keep(name)
	}
	raw, err := os.ReadFile(name)
	if err != nil {
		return errors.NewErr(TagLoweredFileFailed, err)
	}
	if !bytes.Equal(raw, data) {
		return errors.New(TagLoweredFileFailed, "changed checked source layout", "file", name)
	}
	c.raw = raw
	c.layout = checkedLayout{}
	if err := json.Unmarshal(raw, &c.layout); err != nil {
		return errors.NewErr(TagLoweredFileFailed, err)
	}
	files := c.set.Files()
	if len(c.layout.Globals) != len(prog.Globals) {
		return errors.New(TagLoweredFileFailed, "wrong number of global variable locations")
	}
	selected := map[string]*source.File{}
	for _, s := range c.layout.Sources {
		if s.File <= 0 || s.File > len(files) {
			return errors.New(TagLoweredFileFailed, "invalid source location", "path", s.Path)
		}
		selected[s.Path] = files[s.File-1]
	}
	for i := range inputs {
		inputs[i].File = selected[inputs[i].Path]
		inputs[i].Origins = nil
	}
	clear(positions)
	for i, n := range c.layout.Globals {
		if n < 0 || n > len(files) {
			return errors.New(TagLoweredFileFailed, "invalid global location", "index", i)
		}
		if n != 0 {
			positions[prog.Globals[i]] = files[n-1].Pos(0)
		}
	}
	return nil
}

const checkedFile = "project.json"

func (d *cDriver) inventory(jobs []cJob) error {
	c := d.checked
	inv := checkedInventory{Version: 1, Lowered: hashOf(c.hand.low), Layout: hashOf(c.raw), Names: c.names}
	flags := map[string][]string{}
	for _, j := range jobs {
		if j.unit.Kind == "generated" && !slices.Contains(c.layout.Other, j.unit.Path) {
			flags[j.unit.Path] = j.flags
		}
	}
	for _, p := range slices.Sorted(maps.Keys(d.tree.files)) {
		if p == "support/strict.list" {
			continue
		}
		inv.Files = append(inv.Files, checkedInput{p, hashOf([]byte(d.tree.files[p])), flags[p]})
	}
	data, err := json.Marshal(inv)
	if err != nil {
		return errors.NewErr(TagCWriteFailed, err)
	}
	c.hand.digest = hashOf(data)
	return d.tree.add(checkedFile, string(data))
}

// Verify both handoff files and every staged input before and after the
// tool invocations. Never read a retained copy as a compilation input.
func (d *cDriver) verifyInputs() error {
	c := d.checked
	root := os.DirFS(d.work)
	err := fs.WalkDir(root, ".", func(name string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if e.IsDir() {
			if name == "objects" {
				return fs.SkipDir
			}
			return nil
		}
		if !e.Type().IsRegular() || !d.tree.has(name) {
			return fs.ErrInvalid
		}
		return nil
	})
	if err != nil {
		return errors.NewErr(tagCheckedInputChanged, err).SetMetadata("dir", d.work)
	}
	check := func(file string, want []byte) bool {
		s, err := os.Lstat(file)
		if err != nil || !s.Mode().IsRegular() {
			return false
		}
		got, err := os.ReadFile(file)
		return err == nil && bytes.Equal(got, want)
	}
	if !check(c.hand.file, c.hand.low) || !check(c.hand.file+".units", c.raw) {
		return errors.New(tagCheckedInputChanged, "the lowered inputs changed during validation", "file", c.hand.file)
	}
	for _, p := range slices.Sorted(maps.Keys(d.tree.files)) {
		if !check(filepath.Join(d.work, p), []byte(d.tree.files[p])) {
			return errors.New(tagCheckedInputChanged, "a checked C input changed before linking", "file", p)
		}
	}
	return nil
}

const tagCheckedInputChanged = "CheckedInputChanged"
