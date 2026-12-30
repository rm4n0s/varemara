package build

import (
	"bytes"
	"context"
	"debug/elf"
	"debug/macho"
	"encoding/binary"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/source"
)

// A cDriver builds one lowered program directly from its source inventory.
// Everything in the work directory is private to this build. The optional
// retained directory is never used for include resolution or compilation.
type cDriver struct {
	checked  *checkedProject
	planFile string
	tree     cTree
	opts     Options
	cc       Compiler
	work     string
	ask      *stackAsk
	adapters map[string]cAdapter
	emitted  func(string)
}

type cAdapter struct {
	pkg   *Package
	lines map[int]source.Pos
}

type cJob struct {
	saved          *plannedUnit
	unit           cUnit
	flags          []string
	object         string
	key, cacheFile string
	hit            bool
}

func (d *cDriver) stage() error {
	for _, file := range slices.Sorted(maps.Keys(d.tree.files)) {
		if err := goOn(d.opts.context()); err != nil {
			return err
		}
		input := []byte(d.tree.files[file])
		name := filepath.Join(d.work, file)
		if err := os.MkdirAll(filepath.Dir(name), 0700); err != nil {
			return errors.NewErr(TagWorkDirFailed, err)
		}
		mode := os.FileMode(0600)
		if d.checked != nil {
			mode = 0400
		}
		if err := os.WriteFile(name, input, mode); err != nil {
			return errors.NewErr(TagCWriteFailed, err)
		}
		if d.opts.Keep != "" {
			name = filepath.Join(d.opts.Keep, file)
			if err := os.MkdirAll(filepath.Dir(name), 0755); err != nil {
				return errors.NewErr(TagCWriteFailed, err)
			}
			if err := writeText(TagCWriteFailed, name, input); err != nil {
				return err
			}
			d.opts.made.keep(name)
		}
	}
	return nil
}

// jobs keeps the spellings stable across moves. A source foo.c becomes
// objects/.../foo.c.o, distinct from foo.s and every other package's foo.c.
func (d *cDriver) jobs(profile bool) ([]cJob, []string, error) {
	o, cc := d.opts, d.cc
	mode := o.mode()
	link := o.ccFlags(cc, mode, o.Debug)
	if d.tree.target.System == systemFree {
		link = without(link, "-pthread")
		if takesFlag(cc, noLoopCalls) {
			link = append(link, noLoopCalls)
		}
	}
	if o.LTO {
		link = append(link, ltoFlag(d.tree.target))
		if hasFrameworks(d.tree.target) && o.Debug {
			link = append(link, forLinker("-object_path_lto", filepath.Join(d.work, "lto.o"))...)
		}
	}
	if d.tree.target.System == systemWindows {
		link = windowsFlags(cc, link)
	}
	stack := o.asksStack()
	var frames []string
	if stack || profile {
		frames = stackFlags(cc, "")
		if flag := bindFlag(d.tree.target); flag != "" && d.tree.target.System != systemFree {
			link = append(link, flag)
		}
	}
	if stack {
		if !takesFlag(cc, stackUsageFlag) {
			return nil, nil, errors.New(TagNoStackUsage, "the C compiler does not support "+stackUsageFlag, "cc", cc.Path)
		}
		frames = append(frames, stackUsageFlag)
	}
	var sanitize []string
	if o.Sanitize || o.Threads {
		sanitize = sanitizers(cc, mode)
	}
	var jobs []cJob
	for _, u := range d.tree.units {
		job := cJob{unit: u, object: filepath.Join(d.work, "objects", u.Path+".o")}
		if err := os.MkdirAll(filepath.Dir(job.object), 0700); err != nil {
			return nil, nil, errors.NewErr(TagWorkDirFailed, err)
		}
		flags := slices.Clone(u.Flags)
		// ccFlags probed the selected compiler once, before the loop.
		// Exported CMake checks the same optional flags at configure time.
		for _, f := range u.Optional {
			if slices.Contains(link, f) {
				flags = append(flags, f)
			}
		}
		if u.Kind != "assembly" {
			flags = append(flags, frames...)
			if len(sanitize) > 0 {
				flags = without(without(flags, "-O0"), "-g")
				if u.Kind == "generated" || u.Kind == "baseline" {
					flags = append(flags, "-O1")
					// Inlining a helper into a recursive caller puts the
					// helper's ASan red zones on every level (TestDeepJSON).
					if mode == ModeSanitize && u.Kind == "generated" {
						flags = append(flags, "-fno-inline")
					}
					if slices.Contains(link, noTrappingMath) {
						flags = append(flags, noTrappingMath)
					}
				}
				flags = append(flags, sanitize...)
			}
			if u.Include != "" {
				dir, err := filepath.Abs(u.Include)
				if err != nil {
					return nil, nil, errors.NewErr(TagWorkDirFailed, err)
				}
				flags = append(flags, "-I", dir, prefixMap(dir, filepath.Dir(u.Path)))
			}
			if u.Kind != "foreign" && u.Kind != "adapter" {
				flags = append(flags, "-I.")
			}
			if !o.Checked {
				flags = append(flags, prefixMap(d.work, "."))
			}
		}
		job.flags = flags
		jobs = append(jobs, job)
	}
	return jobs, link, nil
}

func (d *cDriver) compile(res *Result, profile bool) ([]string, []string, bool, error) {
	d.opts.Timings.start(StageLookupC)
	jobs, flags, err := d.jobs(profile)
	if err != nil {
		return nil, nil, false, err
	}
	if d.checked != nil {
		if err := d.inventory(jobs); err != nil {
			return nil, nil, false, err
		}
	}
	if d.opts.made != nil {
		d.opts.made.generated = d.manifestUnits(jobs)
	}
	if err := d.stage(); err != nil {
		return nil, nil, false, err
	}
	if d.checked != nil && !d.opts.Stack {
		shown, err := d.checked.hand.validate(d.opts, "-c", filepath.Join(d.work, checkedFile), res)
		if err != nil || !shown {
			return nil, nil, true, err
		}
		if err := d.verifyInputs(); err != nil {
			return nil, nil, false, err
		}
	}
	ctx := d.opts.context()
	cache := d.cache()
	if err := cache.preprocess(jobs, false); err != nil {
		return nil, nil, false, err
	}
	for i := range jobs {
		if err := goOn(ctx); err != nil {
			return nil, nil, false, err
		}
		cache.prepare(&jobs[i])
		if t := d.opts.Timings; t != nil {
			t.units++
			if jobs[i].hit {
				t.hits++
			}
		}
	}
	d.opts.Timings.start(StageCompileC)
	// Diagnose a bad header at its original directive before building the
	// program. Both the line map and the adapter came from the same emission.
	for _, j := range jobs {
		if j.unit.Kind == "adapter" {
			if !j.hit {
				if err := d.run(ctx, j, res.Diags); err != nil {
					return nil, nil, false, err
				}
			}
			if res.Diags.Len() > 0 {
				continue
			}
			pkg := d.adapters[j.unit.Path].pkg
			var include []string
			if j.unit.Include != "" {
				dir, err := filepath.Abs(j.unit.Include)
				if err != nil {
					return nil, nil, false, errors.NewErr(TagWorkDirFailed, err)
				}
				include = []string{"-I", dir}
			}
			if err := checkVariadic(ctx, d.cc, include, j.object+".variadic.c", pkg, res.Diags); err != nil {
				return nil, nil, false, err
			}
		}
	}
	if res.Diags.Len() > 0 {
		return nil, nil, true, nil
	}
	if err := runCJobs(ctx, len(jobs), d.opts.CWorkers(), func(jobCtx context.Context, i int) error {
		if jobs[i].unit.Kind == "adapter" || jobs[i].hit {
			return nil
		}
		return d.run(jobCtx, jobs[i], nil)
	}); err != nil {
		return nil, nil, false, err
	}
	if d.checked != nil && !d.opts.Stack {
		if err := d.verifyInputs(); err != nil {
			return nil, nil, false, err
		}
	}
	if profile {
		d.planFile = ""
	}
	return d.objects(jobs, flags, res, cache)
}

func (d *cDriver) run(ctx context.Context, j cJob, diags *source.Diagnostics) error {
	if err := goOn(ctx); err != nil {
		return err
	}
	flags := slices.Clone(j.flags)
	if d.opts.made != nil && j.unit.Kind != "assembly" {
		flags = append(flags, listHeaders(j.object)...)
	}
	cmd := d.cc.tool(ctx, append(flags, "-c", "-o", j.object, "./"+j.unit.Path)...)
	cmd.Dir = d.work
	cmd.Env = append(ccEnv(cmd, d.work), "LC_ALL=C")
	var output string
	var err error
	if diags != nil {
		output, err = toolSaid(ctx, cmd)
	} else {
		var log cOutput
		cmd.Stdout, cmd.Stderr = &log, &log
		err = runTool(ctx, cmd)
		output = log.String()
	}
	if stopped := goOn(ctx); stopped != nil {
		return stopped
	}
	if err != nil {
		if a, ok := d.adapters[j.unit.Path]; ok && glueDiagnostics(output, filepath.Base(j.unit.Path), a.lines, a.pkg, diags) {
			return nil
		}
		if len(output) > maxCCOutput {
			output = output[:maxCCOutput] + "\n[cut]"
		}
		return errors.NewErr(TagCCFailed, err).SetMetadata("cc", d.cc.Path, "file", j.unit.Path, "output", output)
	}
	if info, err := os.Stat(j.object); err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
		return errors.New(TagCCFailed, "the C compiler produced no object", "cc", d.cc.Path, "file", j.unit.Path)
	}
	return nil
}

func (d *cDriver) objects(jobs []cJob, flags []string, res *Result, cache *cCache) ([]string, []string, bool, error) {
	var objects []string
	stack := d.opts.asksStack()
	clang := stack && isClang(d.cc)
	used := map[string]stackUse{}
	for _, j := range jobs {
		objects = append(objects, j.object)
		if j.unit.Kind == "assembly" {
			continue
		}
		if err := d.opts.made.headers(j.object, d.work, d.work); err != nil {
			return nil, nil, false, err
		}
		if stack {
			text, err := os.ReadFile(j.stackFile())
			if os.IsNotExist(err) && clang && noMachineCode(j.object) {
				continue
			}
			if err != nil {
				return nil, nil, false, errors.NewErr(TagStackUsageUnread, err).SetMetadata("cc", d.cc.Path, "file", j.unit.Path)
			}
			if err := readStackUsage(text, clang, used); err != nil {
				return nil, nil, false, err
			}
		}
	}
	// Do not publish under the old identity if an external header changed
	// while the compiler was running. Generated inputs are private and fixed.
	if cache != nil {
		clear(cache.probes)
		if err := cache.preprocess(jobs, true); err != nil {
			return nil, nil, false, err
		}
	}
	for _, j := range jobs {
		if j.hit || j.cacheFile == "" {
			continue
		}
		if err := goOn(d.opts.context()); err != nil {
			return nil, nil, false, err
		}
		if cache.identify(j) == j.key {
			j.store(stack)
		}
	}
	if stack {
		// The linker flags omit the frame options used to compile each C unit.
		report := slices.Clone(flags)
		for _, j := range jobs {
			if j.unit.Kind == "assembly" {
				continue
			}
			for _, flag := range j.flags {
				if flag == noSameCode || flag == stackUsageFlag {
					report = append(report, flag)
				}
			}
			break
		}
		if d.ask.reportC(d.cc, used, report, res) {
			return nil, nil, true, nil
		}
	}
	if d.planFile != "" && cache != nil && !d.tree.profile && d.ask == nil {
		cache.savePlan(jobs)
	}
	return append(objects, d.tree.link...), flags, false, nil
}

// Clang emits no .su for a translation unit without code. Accept that
// absence only if the actual object contains no instructions.
func noMachineCode(file string) bool {
	data, err := os.ReadFile(file)
	if err != nil {
		return false
	}
	if body, ok := bytes.CutPrefix(data, []byte("\x00asm\x01\x00\x00\x00")); ok {
		return wasmDataObject(body)
	}
	if f, err := macho.NewFile(bytes.NewReader(data)); err == nil {
		for _, s := range f.Sections {
			// S_ATTR_PURE_INSTRUCTIONS and S_ATTR_SOME_INSTRUCTIONS.
			if s.Size != 0 && (s.Name == "__text" || s.Flags&0x80000400 != 0) {
				return false
			}
		}
		return f.Type == macho.TypeObj
	}
	if f, err := elf.NewFile(bytes.NewReader(data)); err == nil {
		for _, s := range f.Sections {
			if s.Size != 0 && s.Flags&elf.SHF_EXECINSTR != 0 {
				return false
			}
		}
		return f.Type == elf.ET_REL
	}
	return false
}

// wasmDataObject recognizes Clang's relocatable WebAssembly objects
// with linking metadata and neither a function nor a code section.
func wasmDataObject(body []byte) bool {
	linking := false
	for len(body) > 0 {
		id := body[0]
		size, n := binary.Uvarint(body[1:])
		if n <= 0 || n > 5 || size > uint64(len(body)-1-n) {
			return false
		}
		body = body[1+n:]
		switch id {
		case 3, 10: // function, code
			return false
		case 0: // custom section with a length-prefixed name
			if bytes.HasPrefix(body[:size], []byte("\x07linking\x02")) {
				linking = true
			}
		}
		body = body[size:]
	}
	return linking
}
