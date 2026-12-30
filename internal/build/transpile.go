package build

import (
	"context"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"syscall"

	"github.com/rm4n0s/errors"
)

// Transpile exports a hosted C project into the new or empty directory
// named by Output. With lines the emitted code refers to the original source.
func Transpile(o Options, lines bool) (*Result, error) {
	target, err := ParseTarget(o.Target)
	if err != nil {
		return nil, err
	}
	if target.Layer != LayerLibc || target.ios() && o.Lib != LibStatic || o.Checked || o.Backend == BackendNative {
		return nil, errors.New(tagUnsupportedExport, "export requires a hosted C target (static library for iOS)", "target", target.String())
	}
	dest := filepath.Clean(o.Output)
	before, err := exportDestination(dest)
	if err != nil {
		return nil, err
	}
	o.Output = ""
	o.project = &cTree{lines: lines}
	res, err := Build(o)
	if err != nil || res.Diags.Len() != 0 {
		return res, err
	}
	if err := o.project.recipe(o); err != nil {
		return res, err
	}
	return res, o.project.publish(o.context(), dest, before)
}

// Lstat rejects a symlink even when it points at an empty directory.
func exportDestination(dest string) (fs.FileInfo, error) {
	info, err := os.Lstat(dest)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, errors.NewErr(tagExportInspect, err)
	}
	if info.IsDir() {
		entries, err := os.ReadDir(dest)
		if err != nil {
			return nil, errors.NewErr(tagExportInspect, err)
		}
		if len(entries) == 0 {
			return info, nil
		}
	}
	return nil, errors.New(tagExportOccupied, "export destination must be new or an empty directory", "directory", dest)
}

func (t *cTree) publish(ctx context.Context, dest string, before fs.FileInfo) (err error) {
	stage, e := os.MkdirTemp(filepath.Dir(dest), ".transpile-*")
	if e != nil {
		return errors.NewErr(tagExportStage, e)
	}
	defer func() {
		if err != nil {
			if cleanup := discardExport(stage); cleanup != nil {
				err = errors.Join(err, cleanup)
			}
		}
	}()
	for _, name := range slices.Sorted(maps.Keys(t.files)) {
		if err := goOn(ctx); err != nil {
			return err
		}
		local, e := filepath.Localize(name)
		if e != nil || name == "." {
			return errors.New(tagTreePath, "invalid project path", "path", name)
		}
		file := filepath.Join(stage, local)
		if e := os.MkdirAll(filepath.Dir(file), 0700); e != nil {
			return errors.NewErr(tagExportWrite, e)
		}
		if e := os.WriteFile(file, []byte(t.files[name]), 0600); e != nil {
			return errors.NewErr(tagExportWrite, e)
		}
	}
	now, e := exportDestination(dest)
	if e != nil {
		return e
	}
	if (now == nil) != (before == nil) || now != nil && !os.SameFile(now, before) {
		return errors.New(tagExportChanged, "export destination changed during generation", "directory", dest)
	}
	if err := goOn(ctx); err != nil {
		return err
	}
	return installExport(stage, dest, now != nil)
}

func discardExport(stage string) error {
	if err := os.RemoveAll(stage); err != nil {
		return errors.NewErr(tagExportCleanup, err)
	}
	return nil
}

func installExport(stage, dest string, empty bool) error {
	var e error
	// os.Rename rejects even an empty directory. POSIX rename can
	// replace it atomically and refuses a file, symlink or nonempty tree.
	if empty {
		e = syscall.Rename(stage, dest)
	} else {
		e = os.Rename(stage, dest)
	}
	if e != nil {
		return errors.NewErr(tagExportPublish, e).SetMetadata("directory", dest)
	}
	return nil
}

const (
	tagUnsupportedExport = "UnsupportedExport"
	tagExportInspect     = "ExportInspectFailed"
	tagExportOccupied    = "ExportOccupied"
	tagExportStage       = "ExportStageFailed"
	tagExportWrite       = "ExportWriteFailed"
	tagExportChanged     = "ExportChanged"
	tagExportPublish     = "ExportPublishFailed"
	tagExportCleanup     = "ExportCleanupFailed"
)
