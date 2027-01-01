package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/source"
)

const data = "../../testdata/portcheck/"

// TestPortcheck runs the command on a fake pair of packages: a Go
// package with a name of every kind, and two ports of it, one with mistakes and one without.
// covers: VR-1681
func TestPortcheck(t *testing.T) {
	tests := []struct {
		name     string
		std      string
		wantCode int
		want     []string // the lines that are printed, in their order
		flags    []string
	}{
		{
			"a port with two names missing and a function that allocates without saying so",
			"std",
			exitFindings,
			[]string{
				// A test file that was copied and does not say from where.
				"header: " + filepath.Join(data, "std", "fake", "copied_test.vare") + ` has the copyright comment of Go and no line "Ported to Varemara from Go <version>, <path>." after it`,
				// Fields is a name of a test file only, and no line of PORT.md has it.
				"missing: Fields is neither in " + filepath.Join(data, "std", "fake") + " nor named in its PORT.md",
				`allocates: Repeat returns a string in Go, and here it has no parameter of the type mem.Allocator and no "does not allocate" note in PORT.md`,
				// A type that is not named is missing with each of its methods.
				"missing: Writer is neither in " + filepath.Join(data, "std", "fake") + " nor named in its PORT.md",
				"missing: Writer.Write is neither in " + filepath.Join(data, "std", "fake") + " nor named in its PORT.md",
			},
			nil,
		},
		{"a port that is done", "std-done", exitOK, nil, nil},
		// The row of std/README.md says that the package is no port.
		{"a package of its own with a name of Go's", "own", exitOK, nil, nil},
		{"the count of a package of its own", "own", exitOK, []string{"fake: Varemara's own, compared with nothing"}, []string{"-count"}},
		// 18 names: 11 are here, Buffer.Clone and the three of Reader are named, Fields and the two of Writer are not.
		{"the count of a port with names missing", "std", exitOK, []string{"fake: 18 exported names in Go, 11 here, 4 named in PORT.md, 3 missing"}, []string{"-count"}},
		{"the count of a port that is done", "std-done", exitOK, []string{"fake: 18 exported names in Go, 12 here, 6 named in PORT.md, 0 missing"}, []string{"-count"}},
		{
			"a build tag adds a file of the Go package, and its name is missing",
			"std-done",
			exitFindings,
			[]string{"missing: Experimental is neither in " + filepath.Join(data, "std-done", "fake") + " nor named in its PORT.md"},
			[]string{"-tags", "other,experiment"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			args := append(append([]string{"-go", data + "go/src", "-std", data + tt.std}, tt.flags...), "fake")
			code := run(args, &stdout, &stderr)
			if code != tt.wantCode || stderr.Len() != 0 {
				t.Fatalf("exit code %d, want %d; stderr:\n%s", code, tt.wantCode, stderr.String())
			}
			want := ""
			if len(tt.want) > 0 {
				want = strings.Join(tt.want, "\n") + "\n"
			}
			if stdout.String() != want {
				t.Errorf("output:\n%swant:\n%s", stdout.String(), want)
			}
		})
	}
}

// TestPortcheckNames checks what the command takes for the names of the
// two packages: what is exported, without the test files and without
// the files of another system; what of a function is new memory, and
// what takes an allocator.
func TestPortcheckNames(t *testing.T) {
	goNames, err := goPackage(filepath.Join(data, "go", "src"), filepath.Join(data, "go", "src", "fake"), nil)
	if err != nil {
		t.Fatal(err)
	}
	wantGo := map[string]string{
		"Limit": "", "Default": "", "Buffer": "", "New": "", "Buffer.String": "a string", "Buffer.Bytes": "a slice",
		"Buffer.Len": "", "Buffer.Clone": "", "Join": "a string", "Repeat": "a string", "Fields": "a slice",
		"Append": "a slice", "Index": "a map", "Reader": "", "Reader.Read": "", "Reader.Name": "a string",
		"Writer": "", "Writer.Write": "",
	}
	if len(goNames) != len(wantGo) {
		t.Errorf("the Go package has %d exported names, want %d", len(goNames), len(wantGo))
	}
	for n, allocates := range wantGo {
		got, ok := goNames[n]
		if !ok {
			t.Errorf("the Go package has no name %s", n)
		} else if got.allocates != allocates {
			t.Errorf("%s returns %q, want %q", n, got.allocates, allocates)
		}
	}

	// A build tag adds the files that ask for it.
	tagged, err := goPackage(filepath.Join(data, "go", "src"), filepath.Join(data, "go", "src", "fake"), []string{"experiment"})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := tagged["Experimental"]; !ok || len(tagged) != len(wantGo)+1 {
		t.Errorf("with the tag experiment the Go package has %d names, want %d and Experimental among them", len(tagged), len(wantGo)+1)
	}

	set := source.NewSet()
	var diags source.Diagnostics
	names, unnamed, _, err := varePackage(filepath.Join(data, "std", "fake"), set, &diags)
	if err != nil || diags.Len() != 0 {
		t.Fatalf("err %v, %d diagnostics", err, diags.Len())
	}
	if len(unnamed) != 1 || unnamed[0] != filepath.Join(data, "std", "fake", "copied_test.vare") {
		t.Errorf("the files that do not name their source: %v", unnamed)
	}
	wantVare := map[string]name{
		"Limit": {}, "Default": {}, "Buffer": {}, "New": {allocator: true},
		"Buffer.String": {allocates: "a string", allocator: true}, "Buffer.Bytes": {allocates: "a slice"}, "Buffer.Len": {},
		"Join": {allocates: "a string", variadic: true}, "JoinIn": {allocates: "a string", allocator: true, variadic: true},
		"Repeat": {allocates: "a string"}, "Append": {}, "Index": {allocates: "a map", allocator: true},
	}
	if len(names) != len(wantVare) {
		t.Errorf("the package of Varemara has %d exported names, want %d", len(names), len(wantVare))
	}
	for n, want := range wantVare {
		if got, ok := names[n]; !ok {
			t.Errorf("the package of Varemara has no name %s", n)
		} else if got != want {
			t.Errorf("%s: %+v, want %+v", n, got, want)
		}
	}
}

// TestPortcheckEmbedded checks the methods that a type of Go has through an
// embedded field (step 38.4): they are names of the type, and the port has them
// when its type embeds the same field, or has the method written out.
func TestPortcheckEmbedded(t *testing.T) {
	bad := filepath.Join(data, "std-embed-bad", "embed")
	missing := func(n string) string {
		return "missing: " + n + " is neither in " + bad + " nor named in its PORT.md"
	}
	tests := []struct {
		name     string
		std      string
		wantCode int
		want     []string
		flags    []string
	}{
		{"a port with the same embedded fields", "std-embed", exitOK, nil, nil},
		{
			"a port that lacks what Go's types have through embedded fields",
			"std-embed-bad",
			exitFindings,
			[]string{
				missing("Conn.Close"), missing("Conn.Flush"), missing("Conn.Ping"),
				missing("Deep.Read"), missing("Deep.Write"), missing("ReadWriter.Write"), missing("Shadow.Reset"),
			},
			nil,
		},
		{"the count of a port that has them", "std-embed", exitOK, []string{"embed: 22 exported names in Go, 22 here, 0 named in PORT.md, 0 missing"}, []string{"-count"}},
		{"the count of a port that lacks them", "std-embed-bad", exitOK, []string{"embed: 22 exported names in Go, 15 here, 0 named in PORT.md, 7 missing"}, []string{"-count"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			args := append(append([]string{"-go", data + "go/src", "-std", data + tt.std}, tt.flags...), "embed")
			code := run(args, &stdout, &stderr)
			if code != tt.wantCode || stderr.Len() != 0 {
				t.Fatalf("exit code %d, want %d; stderr:\n%s", code, tt.wantCode, stderr.String())
			}
			want := ""
			if len(tt.want) > 0 {
				want = strings.Join(tt.want, "\n") + "\n"
			}
			if stdout.String() != want {
				t.Errorf("output:\n%swant:\n%s", stdout.String(), want)
			}
		})
	}
}

// TestGoPromotedMethods checks which methods the command gives a type of Go
// through its embedded fields, and the field that each comes through: those of a
// type of the package, of an interface of another package (with the interfaces
// in it), of a type that is not exported; the nearest wins, two of one depth are
// none, a method of the type hides the one of an embedded field.
func TestGoPromotedMethods(t *testing.T) {
	root := filepath.Join(data, "go", "src")
	names, err := goPackage(root, filepath.Join(root, "embed"), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{ // the method, and the field it comes through ("" for one of the type)
		"Reader.Read": "", "Reader.Reset": "", "Writer.Write": "", "Writer.Reset": "",
		"ReadWriter.Read": "Reader", "ReadWriter.Write": "Writer",
		"Header.Describe": "", "Conn.Describe": "Header", "Conn.Close": "Closer", "Conn.Flush": "Closer", "Conn.Ping": "hidden",
		"Shadow.Read": "", "Shadow.Reset": "Reader", "Deep.Read": "ReadWriter", "Deep.Write": "ReadWriter",
	}
	for n, via := range want {
		got, ok := names[n]
		if !ok {
			t.Errorf("the Go package has no name %s", n)
		} else if got.via != via {
			t.Errorf("%s comes through %q, want %q", n, got.via, via)
		}
	}
	for _, n := range []string{"ReadWriter.Reset", "Deep.Reset", "Conn.quiet", "Conn.Name"} {
		if _, ok := names[n]; ok {
			t.Errorf("the Go package has the name %s", n)
		}
	}
	if len(names) != 22 {
		t.Errorf("the Go package has %d names, want 22", len(names))
	}
}

// TestPortcheckEmbeddedForeign checks the methods that a type of Go has through an
// embedded field whose type is of another package: the port has one only when the type
// of the same field in the port of that package has it, and a package without a port
// has none. An import is called by the name of its package clause (embedv/rand/v2 is
// rand).
func TestPortcheckEmbeddedForeign(t *testing.T) {
	tests := []struct {
		name  string
		std   string
		pkg   string
		want  []string
		flags []string
	}{
		{
			"a port whose embedded type of another package lacks a method of Go's",
			"std-embed-foreign", "embedf",
			[]string{"missing: Conn.Flush is neither in " + filepath.Join(data, "std-embed-foreign", "embedf") + " nor named in its PORT.md"},
			nil,
		},
		{
			"the count of it", "std-embed-foreign", "embedf",
			[]string{"embedf: 3 exported names in Go, 2 here, 0 named in PORT.md, 1 missing"}, []string{"-count"},
		},
		{
			"the count when the package of the embedded type has no port", "std-embed-noport", "embedf",
			[]string{"embedf: 3 exported names in Go, 1 here, 0 named in PORT.md, 2 missing"}, []string{"-count"},
		},
		{
			"the count with a version in the import path", "std-embed-v2", "embedv",
			[]string{"embedv: 2 exported names in Go, 2 here, 0 named in PORT.md, 0 missing"}, []string{"-count"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			args := append(append([]string{"-go", data + "go/src", "-std", data + tt.std}, tt.flags...), tt.pkg)
			code := run(args, &stdout, &stderr)
			want, wantCode := strings.Join(tt.want, "\n")+"\n", exitOK
			if len(tt.flags) == 0 {
				wantCode = exitFindings
			}
			if code != wantCode || stderr.Len() != 0 {
				t.Fatalf("exit code %d, want %d; stderr:\n%s", code, wantCode, stderr.String())
			}
			if stdout.String() != want {
				t.Errorf("output:\n%swant:\n%s", stdout.String(), want)
			}
		})
	}
}

// TestGoPromotedThroughInterfaces: the methods of an interface in an interface are
// those of the interface, at its depth. Mid has Name through Base, so the Name of Mid is
// at the depth 1 of Both and wins over the Name of Inner at depth 2; with a version
// in the import path, the name of the import is the one of the package clause.
func TestGoPromotedThroughInterfaces(t *testing.T) {
	root := filepath.Join(data, "go", "src")
	tests := []struct {
		pkg  string
		want map[string]string // the method, and the field it comes through
	}{
		{"embedd", map[string]string{"Both.Name": "Mid", "Both.Size": "Mid", "Holder.Name": "Inner"}},
		{"embedv", map[string]string{"Gen.Uint64": "Source"}},
	}
	for _, tt := range tests {
		t.Run(tt.pkg, func(t *testing.T) {
			names, err := goPackage(root, filepath.Join(root, tt.pkg), nil)
			if err != nil {
				t.Fatal(err)
			}
			for n, via := range tt.want {
				got, ok := names[n]
				if !ok {
					t.Errorf("the Go package has no name %s", n)
				} else if got.via != via {
					t.Errorf("%s comes through %q, want %q", n, got.via, via)
				}
			}
		})
	}
}

// failingWriter is a writer that always fails.
type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, os.ErrClosed }

// TestPortcheckErrors checks the errors that the command can end with,
// by their routes.
func TestPortcheckErrors(t *testing.T) {
	broken := t.TempDir()
	if err := os.MkdirAll(filepath.Join(broken, "fake"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(broken, "fake", "fake.vare"), []byte("package fake\n\nfunc Open( {\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	empty := t.TempDir()
	if err := os.MkdirAll(filepath.Join(empty, "fake"), 0o755); err != nil {
		t.Fatal(err)
	}
	badGo := t.TempDir()
	if err := os.MkdirAll(filepath.Join(badGo, "fake"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(badGo, "fake", "fake.go"), []byte("package fake\n\nfunc Open( {\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// A type that embeds one of a package that cannot be read: the file of the package
	// has a syntax error, or its package clause has one.
	embedsBroken := func(file string) string {
		root := t.TempDir()
		for name, text := range map[string]string{
			"top/top.go":   "package top\n\nimport \"lost\"\n\ntype T struct{ lost.X }\n",
			"lost/lost.go": file,
		} {
			if err := os.MkdirAll(filepath.Join(root, filepath.Dir(name)), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(root, name), []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		return root
	}
	brokenBody := embedsBroken("package lost\n\nfunc Open( {\n")
	brokenClause := embedsBroken("package\n")
	portDir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(portDir, "fake", "PORT.md"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(portDir, "fake", "fake.vare"), []byte("package fake\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	readmeDir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(readmeDir, "README.md"), 0o755); err != nil {
		t.Fatal(err)
	}

	goSrc := data + "go/src"
	tests := []struct {
		name      string
		args      []string
		stdout    interface{ Write([]byte) (int, error) }
		wantTag   string
		wantRoute string
		wantMeta  map[string]any
	}{
		{"no package is named", []string{"-go", goSrc}, &bytes.Buffer{}, tagUsage, "check.PortcheckUsage", nil},
		{"two packages are named", []string{"fake", "bytes"}, &bytes.Buffer{}, tagUsage, "check.PortcheckUsage", nil},
		{"a flag that does not exist", []string{"-fix", "fake"}, &bytes.Buffer{}, tagUsage, "check.PortcheckUsage", nil},
		{"no such Go package", []string{"-go", goSrc, "-std", data + "std", "nothing"}, &bytes.Buffer{}, tagGoPackageReadFailed, "check->goPackage->goReader.read.GoPackageReadFailed", map[string]any{"dir": filepath.Join(goSrc, "nothing")}},
		{"a Go package without a file", []string{"-go", empty, "-std", data + "std", "fake"}, &bytes.Buffer{}, tagGoPackageReadFailed, "check->goPackage->goReader.read.GoPackageReadFailed", nil},
		{"a Go file with a syntax error", []string{"-go", badGo, "-std", data + "std", "fake"}, &bytes.Buffer{}, tagGoPackageReadFailed, "check->goPackage->goReader.read.GoPackageReadFailed", map[string]any{"file": "fake.go"}},
		{"an embedded type of a Go package that cannot be read", []string{"-go", brokenBody, "-std", data + "std", "top"}, &bytes.Buffer{}, tagGoPackageReadFailed, "check->goPackage->goReader.promoted->goReader.promoted.func1->goReader.importPath->goReader.read.GoPackageReadFailed", map[string]any{"file": "lost.go"}},
		{"an import whose package clause cannot be read", []string{"-go", brokenClause, "-std", data + "std", "top"}, &bytes.Buffer{}, tagGoPackageReadFailed, "check->goPackage->goReader.read->goPkg.addFile->goPkg.addType->goEmbeddedField->goImports.resolve->goReader.packageName.GoPackageReadFailed", map[string]any{"file": "lost.go"}},
		{"no such package of Varemara", []string{"-go", goSrc, "-std", filepath.Join(empty, "none"), "fake"}, &bytes.Buffer{}, tagPackageReadFailed, "check->varePackage.PackageReadFailed", nil},
		{"a package of Varemara without a file", []string{"-go", goSrc, "-std", empty, "fake"}, &bytes.Buffer{}, tagPackageReadFailed, "check->varePackage.PackageReadFailed", nil},
		{"a package of Varemara with a syntax error", []string{"-go", goSrc, "-std", broken, "fake"}, &bytes.Buffer{}, tagPackageHasMistakes, "check.PackageHasMistakes", nil},
		{"a PORT.md that cannot be read", []string{"-go", goSrc, "-std", portDir, "fake"}, &bytes.Buffer{}, tagPortFileReadFailed, "check.PortFileReadFailed", nil},
		{"the findings cannot be written", []string{"-go", goSrc, "-std", data + "std", "fake"}, failingWriter{}, tagOutputWriteFailed, "check.OutputWriteFailed", nil},
		{"the README of the library cannot be read", []string{"-go", goSrc, "-std", readmeDir, "fake"}, &bytes.Buffer{}, tagReadmeReadFailed, "check->ownPackage.ReadmeReadFailed", nil},
		{"the count of a package of its own cannot be written", []string{"-std", data + "own", "-count", "fake"}, failingWriter{}, tagOutputWriteFailed, "check.OutputWriteFailed", nil},
		{"the count cannot be written", []string{"-go", goSrc, "-std", data + "std", "-count", "fake"}, failingWriter{}, tagOutputWriteFailed, "check.OutputWriteFailed", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stderr bytes.Buffer
			code, err := check(tt.args, tt.stdout, &stderr)
			if code != exitError {
				t.Errorf("exit code = %d, want %d", code, exitError)
			}
			appErr, isApp := errors.FromError(err)
			if !isApp {
				t.Fatalf("expected *errors.Error, got %T: %v", err, err)
			}
			if appErr.Tag != tt.wantTag {
				t.Errorf("tag = %q, want %q", appErr.Tag, tt.wantTag)
			}
			if !appErr.HasRoute(tt.wantRoute) {
				t.Errorf("unexpected failure path: %s", appErr.Route())
			}
			for k, v := range tt.wantMeta {
				if appErr.Metadata[k] != v {
					t.Errorf("metadata[%q] = %v, want %v", k, appErr.Metadata[k], v)
				}
			}
		})
	}

	t.Run("an error is printed with its route, and the exit code is 2", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run([]string{"-go", goSrc, "-std", data + "std", "nothing"}, &stdout, &stderr)
		if code != exitError || stdout.Len() != 0 ||
			!strings.Contains(stderr.String(), "portcheck: ") || !strings.Contains(stderr.String(), "  route: check->goPackage->goReader.read.GoPackageReadFailed\n") {
			t.Errorf("exit code %d, stdout %q, stderr:\n%s", code, stdout.String(), stderr.String())
		}
	})
}

// TestPortedPackages runs the command on the packages of the standard
// library whose port is done, with Go's source under reference/go: it
// prints nothing for any of them. A step of the library adds its
// package here. A package that is ported in part (io, until step 11.10)
// is not in the list: the command names what it still lacks.
func TestPortedPackages(t *testing.T) {
	goSrc := filepath.Join("..", "..", "reference", "go", "src")
	if _, err := os.Stat(goSrc); err != nil {
		t.Skip("reference/go is not here (scripts/fetch-reference.sh fetches it): Go's packages cannot be read")
	}
	std := filepath.Join("..", "..", "std")
	for _, pkg := range []string{"sync", "sync/atomic", "encoding/json", "internal/strconv", "unicode/utf8", "unicode", "unicode/utf16", "math/bits", "math", "math/cmplx", "cmp", "slices", "maps", "strconv", "io", "internal/bytealg", "bytes", "internal/stringslite", "strings", "sort", "bufio", "os", "path", "internal/filepathlite", "path/filepath", "time", "internal/fmtsort", "fmt", "log", "flag", "math/rand", "container/heap", "container/list", "container/ring", "hash", "hash/crc32", "hash/crc64", "hash/adler32", "hash/fnv", "internal/byteorder", "internal/testhash", "encoding/binary", "encoding/hex", "encoding/base64", "encoding/base32", "encoding", "encoding/csv", "regexp/syntax", "regexp", "compress/flate", "compress/gzip", "compress/zlib", "compress/bzip2", "compress/lzw", "io/fs", "testing/fstest", "archive/tar", "archive/zip", "os/exec", "text/tabwriter", "math/big", "net/netip", "net/url", "net/textproto", "mime", "mime/quotedprintable", "mime/multipart", "crypto", "crypto/subtle", "crypto/sha256", "crypto/sha512", "crypto/sha1", "crypto/md5", "crypto/sha3", "crypto/hmac", "crypto/hkdf", "crypto/pbkdf2", "crypto/aes", "crypto/cipher", "crypto/chacha20", "crypto/chacha20poly1305", "crypto/rand", "crypto/ecdh", "crypto/ed25519", "crypto/rsa", "crypto/cryptobyte", "crypto/cryptobyte/asn1", "encoding/pem", "encoding/asn1", "crypto/ecdsa", "crypto/elliptic", "crypto/x509", "crypto/x509/pkix", "crypto/tls", "net/http/internal", "net/http/internal/ascii", "net/http", "net/http/httptest", "net/http/httputil", "net/http/internal/testcert", "log/slog", "testing/slogtest", "html", "database/sql", "database/sql/driver", "database/sql/internal", "testing/quick", "text/template/parse", "text/template", "html/template", "encoding/xml", "image", "image/color", "image/color/palette", "image/draw", "image/internal/imageutil", "image/png", "image/gif", "image/jpeg", "os/signal", "net/http/cookiejar", "net/http/httptrace", "net/http/internal/httpsfv", "net/http/internal/httpcommon", "net/http/internal/http2", "vare/load"} {
		t.Run(pkg, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run([]string{"-go", goSrc, "-std", std, pkg}, &stdout, &stderr)
			if code != exitOK || stdout.Len() != 0 || stderr.Len() != 0 {
				t.Errorf("exit code %d\n%s%s", code, stdout.String(), stderr.String())
			}
		})
	}
}
