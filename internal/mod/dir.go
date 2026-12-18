package mod

import (
	"os"
	"path/filepath"

	"github.com/rm4n0s/errors"
)

// CacheDir returns the directory of modules: "varemara/mod" in the cache
// directory of the user ($XDG_CACHE_HOME, or ~/.cache). A module at a version
// lies in ModuleDir of it. It fails with NoModuleDir when the machine has no cache
// directory for the user.
func CacheDir() (string, error) {
	dir, err := os.UserCacheDir()
	if err != nil || dir == "" {
		return "", errors.New(TagNoModuleDir, "there is no cache directory of the user ($XDG_CACHE_HOME, or $HOME/.cache) for the modules")
	}
	return filepath.Join(dir, "varemara", "mod"), nil
}

// ModuleDir returns the directory of the module at path in the version, in the
// directory of modules root: <path>@<version>/.
func ModuleDir(root, path, version string) string {
	return filepath.Join(root, filepath.FromSlash(path)+"@"+version)
}

// TagNoModuleDir is the tag of the error of CacheDir.
const TagNoModuleDir = "NoModuleDir"
