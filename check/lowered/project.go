package lowered

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"strings"

	"github.com/rm4n0s/errors"
)

// CLayout is the versioned source selection accompanying a checked .low
// file. File numbers refer to the lowered position table. Zero denotes a
// generated object without a declaration in Varemara.
type CLayout struct {
	Version int
	Release bool
	Sources []CSource
	Globals []int
	Other   []string
}

// CSource pairs a selected input with its C path.
type CSource struct {
	Path string
	File int
}

const tagBadCLayout = "BadCLayout"

// ReadCLayout checks the sidecar independently of the generated inventory.
func ReadCLayout(p *Program, data []byte) (*CLayout, error) {
	var c CLayout
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, errors.NewErr(tagBadCLayout, err)
	}
	canonical, err := json.Marshal(c)
	if err != nil {
		return nil, errors.NewErr(tagBadCLayout, err)
	}
	if !bytes.Equal(canonical, data) || c.Version != 1 || len(c.Globals) != len(p.Globals) || len(c.Sources) == 0 {
		return nil, errors.New(tagBadCLayout, "invalid checked source layout")
	}
	have := map[int]bool{0: true}
	prior := ""
	for _, src := range c.Sources {
		dir, _, _ := strings.Cut(src.Path, "/")
		if !fs.ValidPath(src.Path) || strings.Contains(src.Path, "\\") || src.Path <= prior || !strings.HasSuffix(src.Path, ".c") ||
			dir != "main" && dir != "std" && dir != "deps" && src.Path != "support/test.c" ||
			src.File <= 0 || src.File > len(p.Files) || have[src.File] {
			return nil, errors.New(tagBadCLayout, "invalid source unit", "unit", src.Path)
		}
		have[src.File] = true
		prior = src.Path
	}
	for _, n := range c.Globals {
		if !have[n] {
			return nil, errors.New(tagBadCLayout, "global outside selected sources", "file", n)
		}
	}
	for _, f := range p.Functions {
		if f.HasBody && !have[f.Pos.File] {
			return nil, errors.New(tagBadCLayout, "function outside selected sources", "function", f.Name)
		}
	}
	prior = ""
	for _, name := range c.Other {
		if name <= prior || !fs.ValidPath(name) || strings.Contains(name, "\\") ||
			!strings.HasPrefix(name, "foreign/") && !strings.HasPrefix(name, "assembly/") && !strings.HasPrefix(name, "support/adapters/") && !strings.HasPrefix(name, "support/assembly/") && name != "support/android_log.c" {
			return nil, errors.New(tagBadCLayout, "invalid external input", "file", name)
		}
		prior = name
	}
	return &c, nil
}
