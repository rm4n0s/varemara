package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"
)

// covers: VR-3582
func TestAsyncInventory(t *testing.T) {
	var out, stderr bytes.Buffer
	if code := run([]string{"-std", "../../std", "-async"}, &out, &stderr); code != exitOK {
		t.Fatalf("async inventory (%d): %s%s", code, out.String(), stderr.String())
	}
}

func asyncFixture(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for path, body := range files {
		name := filepath.Join(dir, path)
		if err := os.MkdirAll(filepath.Dir(name), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// covers: VR-3582
func TestAsyncGaps(t *testing.T) {
	dir := asyncFixture(t, map[string]string{
		"port/port.vare": `package port
import other "hidden"
type Alias = other.Reader
func Relay() { helper() }
func helper() { other.Delay() }
func Count(n int) int { return n+1 }
func Block() { Wait() }
`,
		"hidden/host_windows.vare": `package hidden
type Reader interface { Read() }
func Delay() { call(func(){}) }
func call(f func()) { f() }
`,
		"hidden/host_linux.vare": `package hidden
func Delay() {}
`,
		"io/async/job.vare": `package async
type Pool struct{}
func (p *Pool) Submit() {}
`,
		"new/port.vare":        "package fresh\nfunc Open() {}\n",
		"new/ignore_test.vare": "not parsed",
	})
	rows, err := asyncSurface(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct{ name, want string }{
		{"port.Alias", "callback,stream,alias,via"}, {"port.Count", "-"}, {"port.Relay", "callback,via"}, {"hidden.Delay", "callback,variant,via"}, {"hidden.Reader.Read", "callback,stream,variant"},
	} {
		if got := rows[test.name]; got != test.want {
			t.Errorf("%s = %q, want %q", test.name, got, test.want)
		}
	}
	var out, stderr bytes.Buffer
	if code := run([]string{"-async-list", "-std", dir}, &out, &stderr); code != exitOK {
		t.Fatal(stderr.String())
	}
	manifest := strings.ReplaceAll(out.String(), "\t?\n", "\tworker\n")
	manifest = strings.ReplaceAll(manifest, "port.Count\t-\tworker", "port.Count\t-\tdirect")
	if code, report := compareAsync(rows, manifest, false); code != exitOK {
		t.Fatal(report)
	}
	for _, tt := range []struct{ old, next, want string }{
		{"new.Open\t-\tworker\n", "", "new.Open unclassified"},
		{"port.Relay\tcallback,via\tworker", "port.Relay\tcallback,via\tdirect", "callback requires"},
		{"port.Block\twait\tworker", "port.Block\twait\tstream", "adapter absent"},
		{"port.Relay\tcallback,via\tworker", "port.Relay\t-\tdirect", "review changed"},
		{"port.Count\t-\tdirect", "port.Count\t-\tmissing", "missing adapter"},
		{"port.Count\t-\tdirect", "port.Gone\t-\tdirect", "obsolete operation"},
		{"@hidden\t" + rows["@hidden"], "@hidden\told", "@hidden review changed"},
		{"port.Count\t-\tdirect", "bad", "invalid or duplicate"},
	} {
		code, report := compareAsync(rows, strings.Replace(manifest, tt.old, tt.next, 1), false)
		if code != exitFindings || !strings.Contains(report, tt.want) {
			t.Errorf("want %s, got %d %q", tt.want, code, report)
		}
	}
}

// covers: VR-3582
func TestAsyncRoutes(t *testing.T) {
	for _, test := range []struct {
		dir   string
		list  bool
		out   io.Writer
		route string
	}{
		{filepath.Join(t.TempDir(), "absent"), true, io.Discard, "checkAsync->asyncSurface.PackageReadFailed"},
		{asyncFixture(t, map[string]string{"x/x.vare": "bad"}), true, io.Discard, "checkAsync->asyncSurface.PackageHasMistakes"},
		{t.TempDir(), false, io.Discard, "checkAsync.PortFileReadFailed"},
		{asyncFixture(t, map[string]string{"x/x.vare": "package x\nfunc F(){}\n"}), true, failingWriter{}, "checkAsync.OutputWriteFailed"},
	} {
		code, err := checkAsync(test.dir, test.list, test.out)
		if app, ok := errors.FromError(err); !ok || code != exitError {
			t.Errorf("%s: %v", test.route, err)
		} else if !app.HasRoute(test.route) {
			t.Errorf("got %s, want %s", app.Route(), test.route)
		}
	}
}
