package c

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/rm4n0s/errors"
	"github.com/rm4n0s/varemara/check/lowered"
)

const (
	tagBadProject = "BadCProject"
	typesPath     = "support/types.h"
	sharedPath    = "support/shared.h"
	headPath      = "support/base.h"
	entryPath     = "support/entry.c"
	metaPath      = "support/metadata.c"
	helpersPath   = "support/helpers.c"
	threadPath    = "support/threads.c"
)

type inventory struct {
	Version         int
	Lowered, Layout string
	Names           []string
	Files           []input
}

type input struct {
	Path, Sum string
	Flags     []string
}

func digest(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }

// ReadProject reads the exact staged files. The digest covers both
// lowered inputs, ordered compiler flags and every file of the project.
func ReadProject(low *lowered.Program, lowName, name string) (*Report, error) {
	data, err := os.ReadFile(lowName + ".units")
	if err != nil {
		return nil, errors.NewErr(TagFileUnreadable, err)
	}
	layout, err := lowered.ReadCLayout(low, data)
	if err != nil {
		return nil, err
	}
	raw, err := os.ReadFile(name)
	if err != nil {
		return nil, errors.NewErr(TagFileUnreadable, err)
	}
	var inv inventory
	if err := json.Unmarshal(raw, &inv); err != nil {
		return nil, errors.NewErr(tagBadProject, err)
	}
	canonical, err := json.Marshal(inv)
	if err != nil {
		return nil, errors.NewErr(tagBadProject, err)
	}
	if inv.Version != 1 || !bytes.Equal(canonical, raw) || inv.Layout != digest(data) || inv.Lowered != digest(lowered.Write(low)) || len(inv.Names) != len(low.Data)+len(low.Globals)+len(low.Functions) {
		return nil, errors.New(tagBadProject, "wrong project version, program, source layout or symbol count")
	}
	x := placement(low, layout, inv.Names)
	paths := slices.Sorted(maps.Keys(x.files))
	if len(paths) != len(inv.Files) {
		return nil, errors.New(tagBadProject, "incomplete C inventory")
	}
	root := os.DirFS(filepath.Dir(name))
	if err := fs.WalkDir(root, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if !d.Type().IsRegular() {
			return fs.ErrInvalid
		}
		if _, ok := x.files[path]; !ok && slices.Contains([]string{".c", ".h", ".s", ".o"}, strings.ToLower(filepath.Ext(path))) {
			return fs.ErrInvalid
		}
		return nil
	}); err != nil {
		return nil, errors.NewErr(tagBadProject, err).SetMetadata("detail", "unexpected project input")
	}
	for i, item := range inv.Files {
		if item.Path != paths[i] || !x.flags(item, layout.Release, low.Sanitizer) {
			return nil, errors.New(tagBadProject, "unexpected unit or flags", "file", item.Path)
		}
		text, err := fs.ReadFile(root, item.Path)
		if err != nil {
			return nil, errors.NewErr(TagFileUnreadable, err).SetMetadata("file", item.Path)
		}
		if digest(text) != item.Sum {
			return nil, errors.New(tagBadProject, "input digest differs", "file", item.Path)
		}
		x.files[item.Path] = string(text)
	}
	p, err := x.parse(low)
	if err != nil {
		return nil, err
	}
	r := p.check()
	r.Project = digest(raw)
	for file, s := range x.files {
		if !x.outside[file] {
			r.Lines += strings.Count(s, "\n")
		}
	}
	return r, nil
}

// The common options are ordered. Only the listed target and tool
// adjustments may accompany them. No forced include or macro definition
// can change the token stream behind the validator.
const requiredFlags = "-std=c11 -pedantic-errors -Wall -Wextra -Werror -Wconversion -Wsign-conversion -Wmissing-prototypes -fno-strict-aliasing -ffp-contract=off -fno-builtin -Wno-unknown-warning-option -Wno-infinite-recursion -Wno-dangling-pointer -Wno-type-limits -Wno-tautological-compare"

func (x *placementIndex) flags(in input, release bool, sanitizer string) bool {
	if strings.HasSuffix(in.Path, ".h") || x.outside[in.Path] {
		return len(in.Flags) == 0
	}
	prefix := strings.Fields(requiredFlags)
	if len(in.Flags) < len(prefix) || !slices.Equal(in.Flags[:len(prefix)], prefix) {
		return false
	}
	have := map[string]bool{}
	for _, flag := range in.Flags[len(prefix):] {
		switch flag {
		case "-fno-aggressive-loop-optimizations":
			if !release {
				return false
			}
		case "-D_CRT_ERRNO_DEFINED", "-fno-addrsig", "-Wa,-muse-unaligned-vector-move":
			if !strings.HasPrefix(x.target, "windows/") {
				return false
			}
		case "-ffreestanding", "-fno-stack-protector", "-mno-red-zone", "-fno-pic", "-fno-tree-loop-distribute-patterns":
			if x.target != "freestanding/amd64" {
				return false
			}
		case "-fno-ipa-icf", "-Wno-stringop-overflow", "-Wno-stringop-overread", "-Wno-array-bounds", "-Wno-nonnull", "-Wno-return-local-addr", "-Wno-return-stack-address",
			"-Wno-unused", "-Wno-unused-parameter", "-Wno-self-assign", "-fno-finite-loops", "-fno-inline-functions-called-once", "-fno-trapping-math", "-fno-optimize-crc",
			"-fno-lto", "-fno-tree-vectorize", "-fno-tree-slp-vectorize", "-fPIC", "-fno-common", "-pthread", "-fno-omit-frame-pointer", "-I.",
			"-O0", "-O1", "-O2", "-g1", "-fno-inline", "-fsanitize=address,undefined", "-fsanitize=thread", "-fno-sanitize-recover=all", "-fsanitize-trap=undefined", "-fstack-usage":
		default:
			return false
		}
		have[flag] = true
	}
	crypto := strings.HasPrefix(in.Path, "std/crypto/") || in.Path == helpersPath && have["-fno-lto"]
	if release && crypto && (!have["-fno-lto"] || !have["-fno-tree-vectorize"] || !have["-fno-tree-slp-vectorize"]) {
		return false
	}
	if x.target == "freestanding/amd64" && (!have["-ffreestanding"] || !have["-fno-stack-protector"] || !have["-mno-red-zone"] || !have["-fno-pic"]) {
		return false
	}
	return have["-I."] && have["-Wno-unused"] && have["-Wno-unused-parameter"] && have["-Wno-self-assign"] &&
		have["-fno-inline"] == (sanitizer == lowered.SanitizeAddress) &&
		have["-fsanitize=address,undefined"] == (sanitizer == lowered.SanitizeAddress) && have["-fsanitize=thread"] == (sanitizer == lowered.SanitizeThread) &&
		have["-O0"] == (!release && sanitizer == "") && have["-O1"] == (release && crypto || sanitizer != "") && have["-O2"] == (release && !crypto && sanitizer == "")
}
