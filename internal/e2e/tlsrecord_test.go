package e2e

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/rm4n0s/varemara/internal/testutil"
)

// TestRecordingOfHandshake holds crypto/tls to SPEC §17.5, "Values": the
// dump of a tree that records handshakes of TLS 1.3 and 1.2 has their
// outcomes, and none of the bytes of the private key of the server, of the
// secrets of the sessions, of the random numbers or of the certificates.
func TestRecordingOfHandshake(t *testing.T) {
	testutil.NeedRuntime(t)
	compiler := testutil.BuildCompiler(t)
	program := filepath.Join("testdata", "26.5-tls-record")
	backends := []string{"native"}
	if ccs := testutil.CCs(t); len(ccs) > 0 {
		backends = append(backends, ccs[0])
	}
	for _, backend := range backends {
		t.Run(backend, func(t *testing.T) {
			flags := []string{"-backend", "native"}
			if backend == "native" {
				testutil.NeedNative(t)
			} else {
				flags = []string{"-backend", "c", "-cc", backend}
			}
			dir := t.TempDir()
			secret := writeCertificates(t, dir)

			binary := filepath.Join(t.TempDir(), "program")
			build := exec.Command(compiler, append(append([]string{"build", "-o", binary}, flags...), program)...)
			build.Env = testutil.CompilerEnv(compiler)
			if out, err := build.CombinedOutput(); err != nil {
				t.Fatalf("varemara build: %v\n%s", err, out)
			}
			if out, err := exec.Command("timeout", "-k", "5", "60", binary, dir).CombinedOutput(); err != nil {
				t.Fatalf("the program: %v\n%s", err, out)
			}

			dump, err := os.ReadFile(filepath.Join(dir, "dump.json"))
			if err != nil {
				t.Fatal(err)
			}
			// What the search finds: the leaves are there, and a value of one.
			if n := bytes.Count(dump, []byte(`"Tag":"Done"`)); n != 4 {
				t.Errorf("%d leaves Done, want 4: two connections with two sides\n%s", n, dump)
			}
			for _, want := range []string{`"Tag":"Verified"`, `"Tag":"Shut"`, `"1.2"`, `"1.3"`} {
				if !bytes.Contains(dump, []byte(want)) {
					t.Errorf("the dump has no %s", want)
				}
			}
			if !contains(dump, []byte("tls.test")) {
				t.Error("the search does not find the name that the client asked for")
			}

			secrets := append([]namedBytes{}, secret...)
			secrets = append(secrets, keyLogSecrets(t, filepath.Join(dir, "keys.log"))...)
			for _, s := range secrets {
				if contains(dump, s.bytes) {
					t.Errorf("the dump has bytes of %s", s.name)
				}
			}
		})
	}
}

// namedBytes is something that must not be in a recording.
type namedBytes struct {
	name  string
	bytes []byte
}

// writeCertificates makes a root and a certificate of a server for
// "tls.test" that it has signed, writes root.pem, cert.pem and key.pem into
// dir, and returns the bytes of the key and of the certificates.
func writeCertificates(t *testing.T, dir string) []namedBytes {
	t.Helper()
	newKey := func() *ecdsa.PrivateKey {
		key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		return key
	}
	certificate := func(template, parent *x509.Certificate, public, signer *ecdsa.PrivateKey) []byte {
		der, err := x509.CreateCertificate(rand.Reader, template, parent, &public.PublicKey, signer)
		if err != nil {
			t.Fatal(err)
		}
		return der
	}
	write := func(name, kind string, der []byte) {
		data := pem.EncodeToMemory(&pem.Block{Type: kind, Bytes: der})
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}

	rootKey, key := newKey(), newKey()
	root := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "root of the test"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		IsCA:                  true,
		KeyUsage:              x509.KeyUsageCertSign,
		BasicConstraintsValid: true,
	}
	leaf := &x509.Certificate{
		SerialNumber: big.NewInt(2),
		Subject:      pkix.Name{CommonName: "server of the test"},
		NotBefore:    root.NotBefore,
		NotAfter:     root.NotAfter,
		DNSNames:     []string{"tls.test"},
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		KeyUsage:     x509.KeyUsageDigitalSignature,
	}
	rootDER := certificate(root, root, rootKey, rootKey)
	leafDER := certificate(leaf, root, key, rootKey)
	keyDER, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	scalar, err := key.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	write("root.pem", "CERTIFICATE", rootDER)
	write("cert.pem", "CERTIFICATE", leafDER)
	write("key.pem", "PRIVATE KEY", keyDER)
	// The signatures at the ends of the certificates are what is theirs
	// alone: the names at their beginnings are values of leaves.
	return []namedBytes{
		{"the private key of the server", scalar},
		{"the certificate of the server", leafDER[len(leafDER)-48:]},
		{"the root certificate", rootDER[len(rootDER)-48:]},
	}
}

// keyLogSecrets returns the random numbers and the secrets of the key log at
// path, which has those of TLS 1.3 and of TLS 1.2.
func keyLogSecrets(t *testing.T, path string) []namedBytes {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var list []namedBytes
	labels := map[string]int{}
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		fields := strings.Fields(line)
		if len(fields) != 3 {
			t.Fatalf("the key log has the line %q", line)
		}
		labels[fields[0]]++
		for i, what := range []string{"the random number of ", "the secret "} {
			b, err := hex.DecodeString(fields[i+1])
			if err != nil {
				t.Fatal(err)
			}
			list = append(list, namedBytes{what + fields[0], b})
		}
	}
	for _, label := range []string{"CLIENT_HANDSHAKE_TRAFFIC_SECRET", "SERVER_HANDSHAKE_TRAFFIC_SECRET", "CLIENT_TRAFFIC_SECRET_0", "SERVER_TRAFFIC_SECRET_0", "CLIENT_RANDOM"} {
		if labels[label] == 0 {
			t.Errorf("the key log has no %s:\n%s", label, data)
		}
	}
	return list
}

// contains reports whether text has a run of 8 bytes of secret, in one of the
// forms in which bytes get into a text: as they are, in hexadecimal digits of
// either case, in base64 with either alphabet, or as a list of numbers.
func contains(text, secret []byte) bool {
	const window = 8
	for at := 0; at+window <= len(secret); at++ {
		part := secret[at : at+window]
		numbers := make([]string, len(part))
		for i, b := range part {
			numbers[i] = strconv.Itoa(int(b))
		}
		digits := hex.EncodeToString(part)
		forms := []string{
			string(part),
			digits,
			strings.ToUpper(digits),
			strings.Join(numbers, ","),
			strings.Join(numbers, " "),
			// 6 bytes are 8 characters of base64 whatever follows, and every
			// third place of secret begins a group.
			base64.StdEncoding.EncodeToString(part[:6]),
			base64.URLEncoding.EncodeToString(part[:6]),
		}
		for _, form := range forms {
			if bytes.Contains(text, []byte(form)) {
				return true
			}
		}
	}
	return false
}
