package build

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/rm4n0s/varemara/internal/obj"
)

// A warm plan skips the front end for an unchanged hosted application.
// It holds no executable or object bytes. Revalidate every loader input,
// SDK probe, object key and checksum, then run the ordinary link.
type cPlan struct {
	Inputs []input
	Units  []plannedUnit
	Files  map[string]string
	Link   []string
}

type plannedUnit struct {
	Path, Body, Key string
	Probe           string
}

func (o *Options) cPlanFile(dir string, target Target) string {
	if o.Cache == "" || o.Keep != "" || o.Manifest || o.Lib != "" || o.Checked || o.StrictC ||
		o.Release || o.Test || o.Library || o.Counters || o.Flow != "" || o.Profile != "" ||
		o.asksStack() || o.CheckOnly || o.Whole != "" || o.Loader.Std != nil || o.Loader.word32 ||
		o.Rules.Off || o.Rules.Used != nil || o.units.emitted != nil ||
		!target.ofHost() || target.System == systemWindows {
		return ""
	}
	id := compilerID()
	if id == "" {
		return ""
	}
	name := entryName(*o, dir, id)
	if name == "" {
		return ""
	}
	return filepath.Join(o.Cache, cObjectsDir, cacheDigest("plan-v1", name, o.Loader.Layer, o.Loader.ModDir, o.mode())+".plan")
}

func (c *cCache) savePlan(jobs []cJob) {
	d := c.driver
	in := d.opts.Loader.inputs
	if in == nil || in.bad || len(in.list) == 0 {
		return
	}
	plan := cPlan{Inputs: in.list, Files: map[string]string{}, Link: d.tree.link}
	for _, j := range jobs {
		if j.unit.Kind != "generated" || j.key == "" {
			return
		}
		source, body, _ := c.identity(j)
		switch source {
		case "support/neon.h", "support/base.h", "support/threads.c":
			plan.Files[source] = d.tree.files[source]
		default:
			return
		}
		plan.Units = append(plan.Units, plannedUnit{j.unit.Path, body, j.key, source})
	}
	plan.Files["support/base.h"] = d.tree.files["support/base.h"]
	b, err := json.Marshal(plan)
	if err != nil {
		return
	}
	if err := replaceFile(d.planFile, append([]byte(cacheDigest(d.planFile, string(b))), b...)); err != nil {
		return
	}
}

func readCPlan(path string) *cPlan {
	b, err := os.ReadFile(path)
	if err != nil || len(b) <= 64 || cacheDigest(path, string(b[64:])) != string(b[:64]) {
		return nil
	}
	var plan cPlan
	if err := json.Unmarshal(b[64:], &plan); err != nil || len(plan.Inputs) == 0 || len(plan.Units) == 0 {
		return nil
	}
	for _, in := range plan.Inputs {
		if !in.same() {
			return nil
		}
	}
	for name := range plan.Files {
		switch name {
		case "support/neon.h", "support/base.h", "support/threads.c":
		default:
			return nil
		}
	}
	for _, u := range plan.Units {
		if !fs.ValidPath(u.Probe) || !fs.ValidPath(u.Path) || !strings.HasSuffix(u.Path, ".c") || !filepath.IsLocal(u.Path) || len(u.Key) != 64 {
			return nil
		}
	}
	return &plan
}

func (o *Options) relink(target Target, system []string, res *Result) (bool, error) {
	start := time.Now()
	plan := readCPlan(o.units.planFile)
	if plan == nil {
		return false, nil
	}
	cc, err := o.compiler(target)
	if err != nil {
		return false, err
	}
	cc.Args = append(cc.Args, system...)
	work, err := os.MkdirTemp("", "varemara-relink-")
	if err != nil {
		return false, nil
	}
	defer func() {
		if err := os.RemoveAll(work); err != nil {
			return
		}
	}()
	dir, err := filepath.Abs(work)
	if err != nil {
		return false, nil
	}
	if hasFrameworks(target) {
		if dir, err = realDir(dir); err != nil {
			return false, err
		}
	}
	d := &cDriver{opts: *o, cc: cc, work: dir, tree: cTree{files: plan.Files, target: target}}
	cache := d.cache()
	if cache == nil {
		return false, nil
	}
	if err := d.stage(); err != nil {
		return false, nil
	}
	for _, u := range plan.Units {
		unit := cUnit{Path: u.Path, Kind: "generated"}
		unit.Flags, unit.Optional = d.tree.policy(*o, unit)
		d.tree.units = append(d.tree.units, unit)
	}
	jobs, flags, err := d.jobs(false)
	if err != nil {
		return false, err
	}
	for i := range jobs {
		jobs[i].saved = &plan.Units[i]
	}
	if err := cache.preprocess(jobs, false); err != nil {
		return false, err
	}
	var objects []string
	for i, j := range jobs {
		j.key = cache.identify(j)
		if j.key != plan.Units[i].Key {
			return false, nil
		}
		j.cacheFile = filepath.Join(cache.dir, j.key)
		if !j.restore(false) {
			return false, nil
		}
		objects = append(objects, j.object)
	}
	res.cc = filepath.Base(cc.Path)
	if t := o.Timings; t != nil {
		t.start(StageWriteC)
		t.start(StageLookupC)
		t.stages[t.current].Time += t.since.Sub(start)
		t.units += len(objects)
		t.hits += len(objects)
		t.start(StageCompileC)
		t.start(StageLink)
	}
	srcs := append(objects, plan.Link...)
	symbols, err := o.linkHosted(cc, target, dir, flags, srcs, false)
	defer symbols.discard()
	if err != nil {
		return false, err
	}
	if err := o.finish(obj.TagExeWriteFailed); err != nil {
		return false, err
	}
	return true, symbols.commit()
}
