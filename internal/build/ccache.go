package build

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Object entries are independent of the validation runner and of the
// native whole-program cache. Any I/O or identity failure means a miss.
const cObjectsDir = "c-objects-v1"

type cCache struct {
	driver    *cDriver
	dir, base string
	headers   map[string]string
	probes    map[string]string
}

func cacheDigest(parts ...string) string {
	var text strings.Builder
	for _, p := range parts {
		text.WriteString(strconv.Itoa(len(p)))
		text.WriteByte(':')
		text.WriteString(p)
	}
	return hashOf([]byte(text.String()))
}

func (d *cDriver) cache() *cCache {
	o := d.opts
	if o.Cache == "" || o.Checked || o.Manifest || o.made != nil {
		return nil
	}
	compiler, err := os.ReadFile(d.cc.Path)
	if err != nil {
		return nil
	}
	env := os.Environ()
	// The compiler gets a private scratch directory. Scheduling and the
	// statistics destination do not affect its translation.
	env = slices.DeleteFunc(env, func(v string) bool {
		name, _, _ := strings.Cut(v, "=")
		switch name {
		case "TMPDIR", "VAREMARA_C_JOBS", "VAREMARA_C_MEMORY_MB", "CC_PRINT_PROC_STAT", "CC_PRINT_PROC_STAT_FILE", "_", "SHLVL":
			return true
		}
		return false
	})
	slices.Sort(env)
	key := cacheDigest(cObjectsDir, d.cc.Path, hashOf(compiler), cacheDigest(d.cc.Args...), cacheDigest(env...), d.tree.target.String(), d.tree.target.Layer, o.mode(), strconv.FormatBool(o.LTO), o.Lib, o.MinOS, strconv.Itoa(o.AndroidAPI), o.Sysroot, o.NDK)
	dir := filepath.Join(o.Cache, cObjectsDir)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil
	}
	(&entry{dir: dir}).trim(time.Now())
	return &cCache{driver: d, base: key, dir: dir, headers: map[string]string{}, probes: map[string]string{}}
}

// generated follows only the writer's literal includes, which are found
// first under -I. The common base is the one boundary with the SDK.
// Anything else needs the compiler's own complete preprocessing pass.
func (c *cCache) generated(file string) string {
	if sum, ok := c.headers[file]; ok {
		return sum
	}
	c.headers[file] = "" // a cycle requires a full probe
	text, ok := c.driver.tree.files[file]
	if !ok || volatileInput(text) {
		return ""
	}
	parts := []string{file, hashOf([]byte(text))}
	for line := range strings.SplitSeq(text, "\n") {
		if !strings.HasPrefix(line, "#include") {
			continue
		}
		name, ok := strings.CutPrefix(line, "#include <")
		if !ok || !strings.HasSuffix(name, ">") {
			return ""
		}
		name = strings.TrimSuffix(name, ">")
		// The entry adapter repeats two standard includes already
		// provided by the base header before its first declaration.
		if file == "support/entry.c" && (name == "stdint.h" || name == "stddef.h") {
			continue
		}
		if name == "support/base.h" || name == "support/neon.h" {
			continue
		}
		digest := c.generated(name)
		if digest == "" {
			return ""
		}
		parts = append(parts, digest)
	}
	sum := cacheDigest(parts...)
	c.headers[file] = sum
	return sum
}

func volatileInput(text string) bool {
	return strings.Contains(text, "__TIME__") || strings.Contains(text, "__DATE__") || strings.Contains(text, "__TIMESTAMP__")
}

// probe asks the selected compiler to resolve includes today, including
// newly shadowed headers, built-ins and SDK configuration. It never writes
// an object. Hash the bytes as well as the preprocessor's chosen paths.
func (c *cCache) probe(flags []string, file string) string {
	d := c.driver
	ctx := d.opts.context()
	list := filepath.Join(d.work, cacheDigest(strings.ReplaceAll(strings.Join(flags, "\x00"), d.work, "<work>"), file)+".d")
	args := append(slices.Clone(flags), "-E", "-dD", "-v", "-MD", "-MF", list, "-Werror=date-time", "-x", "c", "./"+file)
	cmd := d.cc.tool(ctx, args...)
	cmd.Dir = d.work
	cmd.Env = append(ccEnv(cmd, d.work), "LC_ALL=C")
	output := sha256.New()
	var info bytes.Buffer
	cmd.Stdout, cmd.Stderr = output, &info
	if err := runTool(ctx, cmd); err != nil {
		return ""
	}
	rule, err := os.ReadFile(list)
	if err != nil {
		return ""
	}
	paths := dependencies(string(rule))
	if len(paths) == 0 {
		return ""
	}
	parts := []string{hex.EncodeToString(output.Sum(nil)), strings.ReplaceAll(info.String(), d.work, "<work>")}
	for _, p := range paths {
		if !filepath.IsAbs(p) {
			p = filepath.Join(d.work, p)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return ""
		}
		if rel, ok := below(d.work, p); ok {
			p = rel
		}
		parts = append(parts, p, hashOf(b))
	}
	return cacheDigest(parts...)
}

func (c *cCache) prepare(j *cJob) {
	j.key = c.identify(*j)
	if j.key == "" {
		return
	}
	j.cacheFile = filepath.Join(c.dir, j.key)
	j.hit = j.restore(c.driver.opts.asksStack())
}

func (c *cCache) identify(j cJob) string {
	// An LTO object can require a particular linker plugin. We have
	// no portable identity for that plugin, so never reuse its IR.
	if c == nil || j.unit.Kind == "assembly" || slices.Contains(j.flags, ltoFlag(c.driver.tree.target)) {
		return ""
	}
	source, body, policy := c.identity(j)
	if source == "" {
		return ""
	}
	id := cacheDigest(policy, source)
	probe, ok := c.probes[id]
	if !ok {
		probe = c.probe(j.flags, source)
		c.probes[id] = probe
	}
	if probe == "" {
		return ""
	}
	return cacheDigest(c.base, policy, j.unit.Path, j.unit.Kind, body, probe)
}

// A single rename publishes the digest, stack report and object together.
// The digest covers both the lookup identity and the complete payload.
func (j cJob) restore(stack bool) bool {
	info, err := os.Stat(j.cacheFile)
	if err != nil || !info.Mode().IsRegular() || time.Since(info.ModTime()) > cacheAge {
		return false
	}
	b, err := os.ReadFile(j.cacheFile)
	if err != nil || len(b) <= sha256.Size+8 {
		return false
	}
	payload := b[sha256.Size:]
	sum := sha256.Sum256(append([]byte(j.key), payload...))
	if !bytes.Equal(sum[:], b[:sha256.Size]) {
		return false
	}
	n := binary.LittleEndian.Uint64(payload)
	payload = payload[8:]
	if n >= uint64(len(payload)) || stack != (n > 0) {
		return false
	}
	if stack {
		if err := os.WriteFile(j.stackFile(), payload[:n], 0600); err != nil {
			return false
		}
	}
	if err := os.WriteFile(j.object, payload[n:], 0600); err != nil {
		return false
	}
	if time.Since(info.ModTime()) > cacheTrim {
		now := time.Now()
		if err := os.Chtimes(j.cacheFile, now, now); err != nil {
			return true
		} // read-only cache
	}
	return true
}

func (j cJob) stackFile() string { return strings.TrimSuffix(j.object, ".o") + ".su" }

func (j cJob) store(stack bool) {
	if j.cacheFile == "" || j.hit {
		return
	}
	var report []byte
	var err error
	if stack {
		report, err = os.ReadFile(j.stackFile())
		if err != nil || len(report) == 0 {
			return
		}
	}
	data, err := os.ReadFile(j.object)
	if err != nil || len(data) == 0 {
		return
	}
	payload := binary.LittleEndian.AppendUint64(nil, uint64(len(report)))
	payload = append(payload, report...)
	payload = append(payload, data...)
	sum := sha256.Sum256(append([]byte(j.key), payload...))
	if err := replaceFile(j.cacheFile, append(sum[:], payload...)); err != nil {
		return
	}
}

// identity separates the internally verified include graph from the
// input that needs preprocessing by the selected C toolchain.
func (c *cCache) identity(j cJob) (source, body, policy string) {
	text := c.driver.tree.files[j.unit.Path]
	if volatileInput(text) {
		return "", "", ""
	}
	flags := slices.Clone(j.flags)
	for i, f := range flags {
		if f == prefixMap(c.driver.work, ".") {
			flags[i] = prefixMap("<work>", ".")
		}
	}
	policy = cacheDigest(flags...)
	source = j.unit.Path

	if j.saved != nil {
		return j.saved.Probe, j.saved.Body, policy
	}
	if j.unit.Kind == "generated" {
		body = c.generated(source)
		if body != "" {
			source = "support/base.h"
			if strings.Contains(text, "#include <support/neon.h>") {
				source = "support/neon.h"
			}
		}
	}

	return source, body, policy
}

// preprocess runs each distinct SDK probe once and joins the workers
// before modifying the probe table. Failed probes force cache misses.
func (c *cCache) preprocess(jobs []cJob, changed bool) error {
	if c == nil {
		return nil
	}
	type request struct {
		source, id, result string
		flags              []string
	}
	var requests []request
	for _, j := range jobs {
		if j.unit.Kind == "assembly" || slices.Contains(j.flags, ltoFlag(c.driver.tree.target)) || changed && (j.hit || j.cacheFile == "") {
			continue
		}
		source, _, policy := c.identity(j)
		if source == "" {
			continue
		}
		id := cacheDigest(policy, source)
		if _, ok := c.probes[id]; ok {
			continue
		}
		c.probes[id] = ""
		requests = append(requests, request{source: source, id: id, flags: j.flags})
	}
	o := c.driver.opts
	if err := runCJobs(o.context(), len(requests), o.CWorkers(), func(_ context.Context, i int) error {
		r := &requests[i]
		r.result = c.probe(r.flags, r.source)
		return nil
	}); err != nil {
		return err
	}
	for _, r := range requests {
		c.probes[r.id] = r.result
	}
	return nil
}
