package e2e

import (
	"bytes"
	"crypto/sha256"
	"debug/macho"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/testutil"
)

// script runs a script of the repository in dir with the arguments and returns
// its exit code and what it printed.
func script(t *testing.T, dir, name string, args ...string) (int, string) {
	t.Helper()
	cmd := exec.Command("timeout", append([]string{"-k", "10", "1800", filepath.Join(dir, "scripts", name)}, args...)...)
	cmd.Dir = "/"
	text, err := cmd.CombinedOutput()
	if cmd.ProcessState == nil {
		t.Fatal(err)
	}
	return cmd.ProcessState.ExitCode(), string(text)
}

// releaseVersion is the version that the compiler of the tree says that it has.
func releaseVersion(t *testing.T) string {
	t.Helper()
	source, err := os.ReadFile("../../cmd/varemara/run.go")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?m)^const version = "([0-9.]+)"$`).FindSubmatch(source)
	if m == nil {
		t.Fatal("cmd/varemara/run.go has no constant version")
	}
	return string(m[1])
}

// TestRelease: scripts/release.sh builds a release from a tag of a clone that the
// test makes, for this machine, Apple silicon and Windows, and writes checksums that
// sha256sum accepts, and scripts/release-verify.sh too.
// covers: VR-2105 VR-3273
func TestRelease(t *testing.T) {
	here := runtime.GOOS + "/" + runtime.GOARCH
	if !slices.Contains([]string{"linux/amd64", "linux/arm64", "darwin/arm64", "darwin/amd64"}, here) {
		t.Skipf("the test runs the release of this machine, and there is none for %s", here)
	}
	named := "-" + runtime.GOOS + "-" + runtime.GOARCH
	version := releaseVersion(t)
	repository, clone := testutil.Repository(t, "../.."), filepath.Join(t.TempDir(), "clone")
	testutil.Git(t, repository, "tag", "v"+version)
	testutil.Git(t, repository, "clone", "-q", ".", clone)
	targets := here + " windows/amd64"
	if here != "darwin/arm64" {
		targets += " darwin/arm64"
	}
	code, said := script(t, clone, "release.sh", "-targets", targets, version)
	if code != 0 {
		t.Fatalf("release.sh: exit code %d\n%s", code, said)
	}
	dir := filepath.Join(clone, "release", version)
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names, want []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	want = append(want, "SHA256SUMS")
	for _, command := range []string{"varemara", "varecheck"} {
		want = append(want, command+"-"+version+named, command+"-"+version+"-windows-amd64.exe")
		mac := command + "-" + version + "-darwin-arm64"
		if here != "darwin/arm64" {
			want = append(want, mac)
		}
		file, err := macho.Open(filepath.Join(dir, mac))
		if err != nil {
			t.Fatal(err)
		}
		if file.Type != macho.TypeExec || file.Cpu != macho.CpuArm64 {
			t.Errorf("%s: wrong Mach-O header %+v", mac, file.FileHeader)
		}
		if err := file.Close(); err != nil {
			t.Fatal(err)
		}
	}
	slices.Sort(want)
	if !slices.Equal(names, want) {
		t.Errorf("the release has %v, want %v", names, want)
	}
	if status := testutil.Git(t, clone, "status", "--porcelain"); status != "" {
		t.Errorf("the release leaves changes in the tree:\n%s", status)
	}
	sums := exec.Command("sha256sum", "-c", "SHA256SUMS")
	sums.Dir = dir
	if text, err := sums.CombinedOutput(); err != nil || strings.Count(string(text), ": OK\n") != len(want)-1 {
		t.Errorf("sha256sum -c: %v\n%s", err, text)
	}
	lines := versionLines(t, filepath.Join(dir, "varemara-"+version+named))
	if commit := testutil.Git(t, clone, "rev-parse", "HEAD"); lines["commit"] != commit+" (no changes)" {
		t.Errorf("the compiler of the release says commit: %s, want %s", lines["commit"], commit)
	}
	if says, err := exec.Command(filepath.Join(dir, "varecheck-"+version+named), "-version").Output(); err != nil || string(says) != "varecheck "+version+"\n" {
		t.Errorf("the validator of the release says %q (%v)", says, err)
	}
	head, err := os.ReadFile(filepath.Join(dir, "varemara-"+version+"-windows-amd64.exe"))
	if err != nil || !bytes.HasPrefix(head, []byte("MZ")) {
		t.Errorf("the file for Windows is no program of Windows (%v)", err)
	}

	code, said = script(t, clone, "release-verify.sh", dir)
	if code != 3 || !strings.Contains(said, "varemara-"+version+named+": OK\n") || !strings.HasSuffix(said, "not checked: the release has no signature (SHA256SUMS.sig)\n") {
		t.Errorf("release-verify.sh: exit code %d\n%s", code, said)
	}
}

// TestReleaseVerify: what scripts/release-verify.sh says of a directory with
// checksums. (A signature is not checked here: that needs one, and no test makes
// a key.)
// covers: VR-3275
func TestReleaseVerify(t *testing.T) {
	const signers = "# no key yet\n"
	tests := []struct {
		name  string
		files map[string]string // what lies in the directory besides SHA256SUMS
		sums  []string          // the files that SHA256SUMS has, each with the text "right"
		args  []string
		code  int
		want  string // the end of what the script prints
	}{
		{"right files", map[string]string{"a": "right", "b": "right"}, []string{"a", "b"}, nil, 3, "a: OK\nb: OK\nnot checked: the release has no signature (SHA256SUMS.sig)\n"},
		{"one of the targets", map[string]string{"a": "right"}, []string{"a", "b"}, nil, 3, "a: OK\nnot checked: the release has no signature (SHA256SUMS.sig)\n"},
		{"a signature and no key", map[string]string{"a": "right", "SHA256SUMS.sig": "text"}, []string{"a"}, nil, 3, "docs/release/allowed_signers has no public key\n"},
		{"a signature and a file without a key", map[string]string{"a": "right", "SHA256SUMS.sig": "text", "signers": signers}, []string{"a"}, []string{"-signers", "DIR/signers"}, 3, "not checked: DIR/signers has no public key\n"},
		{"a changed file", map[string]string{"a": "right", "b": "wrong"}, []string{"a", "b"}, nil, 1, "computed checksum did NOT match\n"},
		{"a changed file and a signature", map[string]string{"a": "wrong", "SHA256SUMS.sig": "text"}, []string{"a"}, nil, 1, "computed checksum did NOT match\n"},
		{"none of the files", nil, []string{"a"}, nil, 1, "no file was verified\n"},
		{"what is no list", map[string]string{"SHA256SUMS": "<html>\n"}, nil, nil, 1, "DIR/SHA256SUMS is not a list of SHA-256 hashes\n"},
		{"no checksums", map[string]string{"a": "right"}, nil, nil, 1, "DIR has no SHA256SUMS\n"},
		{"another flag", nil, []string{"a"}, []string{"-key", "a"}, 2, "usage: scripts/release-verify.sh <directory> [-signers <file>]\n"},
	}
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "docs", "release", "allowed_signers")); err == nil {
		t.Skip("the repository has a key now: the cases without one are for a repository that has none")
	}
	t.Setenv("LC_ALL", "C")
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			for name, text := range tt.files {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			var sums string
			for _, name := range tt.sums {
				sums += fmt.Sprintf("%x  %s\n", sha256.Sum256([]byte("right")), name)
			}
			if sums != "" {
				if err := os.WriteFile(filepath.Join(dir, "SHA256SUMS"), []byte(sums), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			args := []string{dir}
			for _, arg := range tt.args {
				args = append(args, strings.ReplaceAll(arg, "DIR", dir))
			}
			code, said := script(t, root, "release-verify.sh", args...)
			if code != tt.code || !strings.HasSuffix(said, strings.ReplaceAll(tt.want, "DIR", dir)) {
				t.Errorf("exit code %d, want %d\n%s\nwant the end\n%s", code, tt.code, said, tt.want)
			}
		})
	}
}

// TestReleaseRefused: what scripts/release.sh does not make a release of. The
// script that builds is one that writes a text in place of a program, so that
// the test takes no time.
// covers: VR-3273
func TestReleaseRefused(t *testing.T) {
	const build = `#!/bin/sh
while [ $# -gt 0 ]; do case $1 in -o) out=$2; shift ;; esac; shift; done
printf '#!/bin/sh\necho "varemara 1.2.3"\n%s\n' "$EXTRA" > "$out"
chmod +x "$out"
`
	release, err := os.ReadFile("../../scripts/release.sh")
	if err != nil {
		t.Fatal(err)
	}
	portable, err := os.ReadFile("../../scripts/portable.sh")
	if err != nil {
		t.Fatal(err)
	}
	repository := func(t *testing.T, build string) string {
		dir := t.TempDir()
		for name, text := range map[string]string{"scripts/release.sh": string(release), "scripts/portable.sh": string(portable), "scripts/build.sh": build, ".gitignore": "/release/\n"} {
			if err := os.MkdirAll(filepath.Join(dir, filepath.Dir(name)), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o755); err != nil {
				t.Fatal(err)
			}
		}
		testutil.Git(t, dir, "init", "-q")
		testutil.Git(t, dir, "add", "-A")
		testutil.Git(t, dir, "commit", "-q", "-m", "One")
		testutil.Git(t, dir, "tag", "v1.2.3")
		return dir
	}
	differs := strings.Replace(build, `"$EXTRA"`, `"# $0"`, 1)
	tests := []struct {
		name   string
		build  string
		change func(t *testing.T, dir string)
		args   []string
		code   int
		want   string
	}{
		{"nothing wrong", build, nil, []string{"1.2.3"}, 0, "release 1.2.3: 5 files, each built twice with the same bytes, in "},
		{"no version", build, nil, nil, 2, "usage: scripts/release.sh"},
		{"two versions", build, nil, []string{"1.2.3", "1.2.4"}, 2, "usage: scripts/release.sh"},
		{"a flag that is not known", build, nil, []string{"-sign", "1.2.3"}, 2, "usage: scripts/release.sh"},
		{"a version with a v", build, nil, []string{"v1.2.3"}, 1, "the version is written as 0.13.0, without a v"},
		{"no tag", build, nil, []string{"1.2.4"}, 1, "there is no tag v1.2.4"},
		{"a tag of another version", build, func(t *testing.T, dir string) { testutil.Git(t, dir, "tag", "v1.3.0") }, []string{"1.3.0"}, 1, `the compiler says "varemara 1.2.3", and the tag is v1.3.0`},
		{"a validator of another version", build, func(t *testing.T, dir string) {
			if err := os.MkdirAll(filepath.Join(dir, "cmd", "varecheck"), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "cmd", "varecheck", "main.go"), nil, 0o644); err != nil {
				t.Fatal(err)
			}
			testutil.Git(t, dir, "add", "-A")
			testutil.Git(t, dir, "commit", "-q", "-m", "Two")
			testutil.Git(t, dir, "tag", "-d", "v1.2.3")
			testutil.Git(t, dir, "tag", "v1.2.3")
		}, []string{"1.2.3"}, 1, `the validator says "varemara 1.2.3", and the tag is v1.2.3`},
		{"a commit behind the tag", build, func(t *testing.T, dir string) { testutil.Git(t, dir, "commit", "-q", "--allow-empty", "-m", "Two") }, []string{"1.2.3"}, 1, "the tree does not stand on the tag v1.2.3"},
		{"a file more", build, func(t *testing.T, dir string) {
			if err := os.WriteFile(filepath.Join(dir, "more"), nil, 0o644); err != nil {
				t.Fatal(err)
			}
		}, []string{"1.2.3"}, 1, "the tree has changes"},
		{"a release that is there", build, func(t *testing.T, dir string) {
			if err := os.MkdirAll(filepath.Join(dir, "release", "1.2.3"), 0o755); err != nil {
				t.Fatal(err)
			}
		}, []string{"1.2.3"}, 1, "release/1.2.3 is there already"},
		{"a build that is another one each time", differs, nil, []string{"1.2.3"}, 1, "is not the same when it is built twice: there is no release"},
		{"a build that fails", "#!/bin/sh\nexit 1\n", nil, []string{"1.2.3"}, 1, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := repository(t, tt.build)
			if tt.change != nil {
				tt.change(t, dir)
			}
			_, before := os.Stat(filepath.Join(dir, "release"))
			code, said := script(t, dir, "release.sh", tt.args...)
			if code != tt.code || !strings.Contains(said, tt.want) {
				t.Errorf("exit code %d, want %d\n%s\nwant %q", code, tt.code, said, tt.want)
			}
			if _, err := os.Stat(filepath.Join(dir, "release")); tt.code != 0 && fmt.Sprint(err) != fmt.Sprint(before) {
				t.Errorf("a release was written: %v", err)
			}
		})
	}
}

// TestReleaseSignRefuses: scripts/release-sign.sh takes the name of a public key
// alone and stops before it starts anything else. It is given no file of a key
// here, and no test runs it further.
// covers: VR-3274
func TestReleaseSignRefuses(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "SHA256SUMS"), []byte("0  file\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		args []string
		want string
	}{
		{nil, "usage: scripts/release-sign.sh"},
		{[]string{filepath.Join(dir, "key"), dir}, "is refused: name the public key, a file that ends in .pub"},
		{[]string{filepath.Join(dir, "key.pub.txt"), dir}, "is refused: name the public key, a file that ends in .pub"},
		{[]string{filepath.Join(dir, "SHA256SUMS"), dir}, "is refused: name the public key, a file that ends in .pub"},
	} {
		if code, said := script(t, root, "release-sign.sh", tt.args...); code != 2 || !strings.Contains(said, tt.want) {
			t.Errorf("release-sign.sh %v: exit code %d\n%s\nwant %q", tt.args, code, said, tt.want)
		}
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 1 {
		t.Errorf("the script has written something: %v (%v)", entries, err)
	}
}
