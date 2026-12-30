package mod

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/rm4n0s/errors"
)

// UserCacheDir returns the cache directory of the user, $XDG_CACHE_HOME or
// ~/.cache (SPEC §16.2, §25.7), or "" when there is none. Go's function of
// this name has other places on macOS, where it does not read $XDG_CACHE_HOME,
// so the ones of Linux are looked up here.
func UserCacheDir() string { return userCacheDir(runtime.GOOS) }

// userCacheDir is UserCacheDir on the system given.
func userCacheDir(system string) string {
	if system != "darwin" {
		dir, err := os.UserCacheDir()
		if err != nil {
			return ""
		}
		return dir
	}
	if dir := os.Getenv("XDG_CACHE_HOME"); dir != "" {
		if !filepath.IsAbs(dir) {
			return "" // as in Go's function on Linux
		}
		return dir
	}
	home := os.Getenv("HOME")
	if home == "" {
		return ""
	}
	return filepath.Join(home, ".cache")
}

// CacheDir returns the directory of modules: "varemara/mod" in the cache
// directory of the user ($XDG_CACHE_HOME, or ~/.cache). A module at a version
// lies in ModuleDir of it. It fails with NoModuleDir when the machine has no cache
// directory for the user.
func CacheDir() (string, error) {
	dir := UserCacheDir()
	if dir == "" {
		return "", errors.New(TagNoModuleDir, "there is no cache directory of the user ($XDG_CACHE_HOME, or $HOME/.cache) for the modules")
	}
	return filepath.Join(dir, "varemara", "mod"), nil
}

// ModuleDir returns the directory of the module at path in the version, in the
// directory of modules root: <path>@<version>/.
func ModuleDir(root, path, version string) string {
	return filepath.Join(root, filepath.FromSlash(path)+"@"+version)
}

// MajorSuffix returns the part "/vN" at the end of a module path whose versions are N or more
// (SPEC §25.7), with N a number of 2 or more without a leading zero, and "" for a path without
// one.
func MajorSuffix(path string) string {
	i := strings.LastIndexByte(path, '/')
	if i < 0 {
		return ""
	}
	last := path[i+1:]
	if len(last) < 2 || last[0] != 'v' || last[1] < '1' || last[1] > '9' || last == "v1" {
		return ""
	}
	for j := 1; j < len(last); j++ {
		if last[j] < '0' || last[j] > '9' {
			return ""
		}
	}
	return path[i:]
}

// RepoPath returns the path of the repository that holds the module at path: the path without
// its part "/vN" (MajorSuffix), which is the version and no directory of the address.
func RepoPath(path string) string {
	return path[:len(path)-len(MajorSuffix(path))]
}

// PathForVersion returns the path that the module at path must have at the version (SPEC
// §25.7): the path of its repository with "/vN" behind it for a major version N of 2 or more,
// and without it for 0 and 1. A version that is none leaves the path as it is.
func PathForVersion(path, version string) string {
	major := Major(version)
	if major == "" {
		return path
	}
	if major == "v0" || major == "v1" {
		return RepoPath(path)
	}
	return RepoPath(path) + "/" + major
}

// TagNoModuleDir is the tag of the error of CacheDir.
const TagNoModuleDir = "NoModuleDir"
