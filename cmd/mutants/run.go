package main

import (
	"bytes"
	"context"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/rm4n0s/errors"
)

// A verdict is what came of a mutant.
type verdict string

const (
	killed   verdict = "killed"  // a test failed
	alive    verdict = "alive"   // every test passed
	slow     verdict = "slow"    // the tests did not end in time: it is killed, with a note
	notBuilt verdict = "no code" // it does not build, and is no mutant
)

// A runner runs the tests of mutants in copies of the module.
type runner struct {
	root     string        // the module
	packages []string      // the packages that change, from the root
	work     string        // where the copies are
	test     string        // the command
	limit    time.Duration // of the command; 0 for five times what it takes without a change
}

// copyModule copies the files of the module, but for the directories that no test
// needs. A link is made again.
func (r *runner) copyModule(to string) error {
	err := filepath.WalkDir(r.root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(r.root, path)
		if err != nil {
			return err
		}
		target := filepath.Join(to, rel)
		switch {
		case d.Name() == ".git" || path == r.work:
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		case d.IsDir():
			return os.MkdirAll(target, 0o755)
		case d.Type()&fs.ModeSymlink != 0:
			link, err := filepath.EvalSymlinks(path)
			if err != nil {
				return nil // it leads nowhere
			}
			return os.Symlink(link, target)
		case !d.Type().IsRegular():
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, info.Mode().Perm())
	})
	if err != nil {
		return errors.NewErr(tagCopyFailed, err).SetMetadata("root", r.root)
	}
	return nil
}

// fileVar is the variable of the environment that has the file of the change, from
// the root of the module, so that a command can start with the tests beside it.
const fileVar = "MUTANT_FILE"

// command runs a command in a directory and reports whether it ended with 0, and
// whether it did so in time. Everything that it started ends with it.
func command(ctx context.Context, dir, file string, limit time.Duration, name string, args ...string) (ok, inTime bool, output string) {
	if limit > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, limit)
		defer cancel()
	}
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	cmd.Env = append(cmd.Environ(), fileVar+"="+file)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = 10 * time.Second
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	err := cmd.Run()
	return err == nil, ctx.Err() == nil, out.String()
}

// build is the command that says whether a change is a mutant.
func (r *runner) build(ctx context.Context, dir string) bool {
	args := []string{"build"}
	for _, p := range r.packages {
		args = append(args, "./"+p)
	}
	ok, _, _ := command(ctx, dir, "", 0, "go", args...)
	return ok
}

// first runs the tests without a change: they have to pass, or every mutant would
// be killed. It sets the limit.
func (r *runner) first(ctx context.Context, dir string) error {
	if !r.build(ctx, dir) {
		return errors.New(tagNoBuild, "the packages do not build", "packages", strings.Join(r.packages, " "))
	}
	// The second time says how long they take when everything is built.
	var took time.Duration
	for range 2 {
		start := time.Now()
		if ok, _, out := command(ctx, dir, "", 0, "sh", "-c", r.test); !ok {
			if ctx.Err() != nil {
				return errors.NewErr(tagStopped, ctx.Err())
			}
			return errors.New(tagTestsFail, "the tests fail without a change", "command", r.test, "output", tail(out))
		}
		took = time.Since(start)
	}
	if r.limit == 0 {
		r.limit = 5*took + 10*time.Second
	}
	return nil
}

// tail returns the last lines of an output.
func tail(out string) string { return out[max(0, len(out)-2000):] }

// one runs the tests of a mutant in a copy, and puts the file back.
func (r *runner) one(ctx context.Context, dir string, m *mutant) (verdict, error) {
	path := filepath.Join(dir, filepath.FromSlash(m.file))
	src, err := os.ReadFile(path)
	if err != nil {
		return "", errors.NewErr(tagMutantReadFailed, err).SetMetadata("file", path)
	}
	if err := os.WriteFile(path, m.apply(src), 0o644); err != nil {
		return "", errors.NewErr(tagMutantWriteFailed, err).SetMetadata("file", path)
	}
	result := alive
	if !r.build(ctx, dir) {
		result = notBuilt
	} else if ok, inTime, _ := command(ctx, dir, m.file, r.limit, "sh", "-c", r.test); !inTime {
		result = slow
	} else if !ok {
		result = killed
	}
	if err := os.WriteFile(path, src, 0o644); err != nil {
		return "", errors.NewErr(tagMutantWriteFailed, err).SetMetadata("file", path)
	}
	if ctx.Err() != nil {
		return "", errors.NewErr(tagStopped, ctx.Err())
	}
	return result, nil
}

// run runs the mutants, several at once, each worker in a copy of its own, and
// gives each verdict to done, one at a time.
func (r *runner) run(ctx context.Context, mutants []*mutant, jobs int, done func(m *mutant, v verdict) error) error {
	if len(mutants) == 0 {
		return nil
	}
	jobs = min(jobs, len(mutants))
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var (
		mu     sync.Mutex
		failed error
		next   int
		wg     sync.WaitGroup
	)
	dirs := make([]string, jobs)
	for i := range dirs {
		dir, err := os.MkdirTemp(r.work, "copy")
		if err != nil {
			return errors.NewErr(tagCopyFailed, err).SetMetadata("root", r.root)
		}
		dirs[i] = dir
		defer func() { _ = os.RemoveAll(dir) }()
		if err := r.copyModule(dir); err != nil {
			return err
		}
	}
	if err := r.first(ctx, dirs[0]); err != nil {
		return err
	}
	fail := func(err error) {
		if failed == nil {
			failed = err
		}
		cancel()
	}
	for _, dir := range dirs {
		wg.Go(func() {
			for {
				mu.Lock()
				if failed != nil || next == len(mutants) {
					mu.Unlock()
					return
				}
				m := mutants[next]
				next++
				mu.Unlock()
				v, err := r.one(ctx, dir, m)
				mu.Lock()
				if err == nil {
					err = done(m, v)
				}
				if err != nil {
					fail(err)
				}
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	return failed
}

const (
	tagCopyFailed        = "CopyFailed"
	tagNoBuild           = "NoBuild"
	tagTestsFail         = "TestsFail"
	tagStopped           = "Stopped"
	tagMutantReadFailed  = "MutantReadFailed"
	tagMutantWriteFailed = "MutantWriteFailed"
)
