// Package cryptocompat holds the test that the packages under std/crypto give the
// results of Go's: the program testdata/run/21.13-crypto written again in Go. The
// end-to-end tests compare the same golden file with what the program prints when
// Varemara builds it.
package cryptocompat

import (
	"bytes"
	"crypto"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/md5"
	"crypto/pbkdf2"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha3"
	"crypto/sha512"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var program = filepath.Join("..", "..", "testdata", "run", "21.13-crypto")

// result returns the value of a call that cannot fail for the inputs of the
// program.
func result[T any](t *testing.T) func(T, error) T {
	return func(v T, err error) T {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
}

// constant returns the number that a constant of the program holds, so that the
// key is in one place.
func constant(t *testing.T, src, name string) *big.Int {
	t.Helper()
	m := regexp.MustCompile(`(?s)\nconst ` + name + ` = (.*?)\n\n`).FindStringSubmatch(src)
	if m == nil {
		t.Fatalf("the program has no constant %s", name)
	}
	digits := strings.NewReplacer(`"`, "", "+", "", "\n", "", "\t", "", " ", "").Replace(m[1])
	n, ok := new(big.Int).SetString(digits, 16)
	if !ok {
		t.Fatalf("%s is no number: %s", name, digits)
	}
	return n
}

// fill writes the bytes of SplitMix64 from the seed given.
func fill(b []byte, seed uint64) {
	for i := range b {
		seed += 0x9e3779b97f4a7c15
		z := seed
		z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
		z = (z ^ (z >> 27)) * 0x94d049bb133111eb
		b[i] = byte((z ^ (z >> 31)) >> 56)
	}
}

func hashes(w *bytes.Buffer, m []byte) {
	fmt.Fprintf(w, "md5 %x\n", md5.Sum(m))
	fmt.Fprintf(w, "sha1 %x\n", sha1.Sum(m))
	fmt.Fprintf(w, "sha224 %x\n", sha256.Sum224(m))
	fmt.Fprintf(w, "sha256 %x\n", sha256.Sum256(m))
	fmt.Fprintf(w, "sha384 %x\n", sha512.Sum384(m))
	fmt.Fprintf(w, "sha512 %x\n", sha512.Sum512(m))
	fmt.Fprintf(w, "sha512/256 %x\n", sha512.Sum512_256(m))
	fmt.Fprintf(w, "sha3-256 %x\n", sha3.Sum256(m))
	fmt.Fprintf(w, "sha3-512 %x\n", sha3.Sum512(m))
	fmt.Fprintf(w, "shake128 %x\n", sha3.SumSHAKE128(m, 50))
}

func keys(t *testing.T, w *bytes.Buffer, m []byte) []byte {
	mac := hmac.New(sha512.New, m[:40])
	for i, c := range []ecdh.Curve{ecdh.X25519(), ecdh.P256(), ecdh.P384(), ecdh.P521()} {
		size := []int{32, 32, 48, 66}[i]
		var a, b [66]byte
		fill(a[:], uint64(100+i))
		fill(b[:], uint64(200+i))
		if size == 66 {
			a[0], b[0] = 0, 1
		}
		mine := result[*ecdh.PrivateKey](t)(c.NewPrivateKey(a[:size]))
		other := result[*ecdh.PrivateKey](t)(c.NewPrivateKey(b[:size]))
		secret := result[[]byte](t)(mine.ECDH(other.PublicKey()))
		same := result[[]byte](t)(other.ECDH(mine.PublicKey()))
		fmt.Fprintf(w, "%s %x %t\n", c, secret, hmac.Equal(secret, same))
		mac.Write(secret)
	}
	sum := mac.Sum(nil)
	fmt.Fprintf(w, "hmac %x\n", sum)

	derived := result[[]byte](t)(hkdf.Key(sha256.New, sum, m[:16], "step 21.13", 32))
	fmt.Fprintf(w, "hkdf %x\n", derived)
	slow := result[[]byte](t)(pbkdf2.Key(sha3.New256, "a password", derived, 100, 32))
	fmt.Fprintf(w, "pbkdf2 %x\n", slow)
	return slow
}

// seals writes what AES-GCM makes of the message, and whether it opens it. The
// standard library of Go does not export ChaCha20-Poly1305: see withoutChaCha.
func seals(t *testing.T, w *bytes.Buffer, key, m []byte) {
	nonce, data, text := m[:12], m[12:30], m[30:130]
	gcm := result[cipher.AEAD](t)(cipher.NewGCM(result[cipher.Block](t)(aes.NewCipher(key))))
	sealed := gcm.Seal(nil, nonce, text, data)
	fmt.Fprintf(w, "aes-256-gcm %x\n", sealed)
	opened := result[[]byte](t)(gcm.Open(nil, nonce, sealed, data))
	fmt.Fprintln(w, bytes.Equal(opened, text))
	sealed[50] ^= 1
	if _, err := gcm.Open(nil, nonce, sealed, data); err != nil {
		fmt.Fprintln(w, "refused")
	}
}

func signEd25519(w *bytes.Buffer, m []byte) {
	private := ed25519.NewKeyFromSeed(m[:32])
	public := private.Public().(ed25519.PublicKey)
	sig := ed25519.Sign(private, m)
	fmt.Fprintf(w, "ed25519 %x %x\n", []byte(public), sig)
	fmt.Fprintln(w, ed25519.Verify(public, m, sig), ed25519.Verify(public, m[1:], sig))
}

func signECDSA(t *testing.T, w *bytes.Buffer, digest []byte) {
	for i, c := range []elliptic.Curve{elliptic.P256(), elliptic.P384(), elliptic.P521()} {
		size := []int{32, 48, 66}[i]
		var d [66]byte
		fill(d[:], uint64(300+i))
		if size == 66 {
			d[0] = 0
		}
		key := result[*ecdsa.PrivateKey](t)(ecdsa.ParseRawPrivateKey(c, d[:size]))
		sig := result[[]byte](t)(key.Sign(nil, digest, crypto.SHA256))
		fmt.Fprintf(w, "ecdsa %s %x\n", c.Params().Name, sig)
		fmt.Fprintln(w, ecdsa.VerifyASN1(&key.PublicKey, digest, sig), ecdsa.VerifyASN1(&key.PublicKey, digest[1:], sig))
	}
}

func signRSA(t *testing.T, w *bytes.Buffer, src string, digest []byte) {
	key := &rsa.PrivateKey{
		PublicKey: rsa.PublicKey{N: constant(t, src, "modulus"), E: 65537},
		D:         constant(t, src, "exponent"),
		Primes:    []*big.Int{constant(t, src, "primeP"), constant(t, src, "primeQ")},
	}
	key.Precompute()
	if err := key.Validate(); err != nil {
		t.Fatal(err)
	}
	sig := result[[]byte](t)(rsa.SignPKCS1v15(nil, key, crypto.SHA256, digest))
	fmt.Fprintf(w, "rsa %x\n", sig)
	if err := rsa.VerifyPKCS1v15(&key.PublicKey, crypto.SHA256, digest, sig); err != nil {
		t.Fatal(err)
	}
	sig[7] ^= 1
	if err := rsa.VerifyPKCS1v15(&key.PublicKey, crypto.SHA256, digest, sig); err != nil {
		fmt.Fprintln(w, "refused")
	}
}

// withoutChaCha returns the golden file without its three lines about
// ChaCha20-Poly1305, which Go's standard library has no exported package for. The
// vectors of RFC 8439 in the tests of std/crypto/chacha20poly1305 check that
// package.
func withoutChaCha(t *testing.T, golden string) string {
	t.Helper()
	lines := regexp.MustCompile(`(?m)^chacha20-poly1305 [0-9a-f]+\ntrue\nrefused\n`)
	if n := len(lines.FindAllString(golden, -1)); n != 1 {
		t.Fatalf("the golden file has %d parts about ChaCha20-Poly1305, want 1", n)
	}
	return lines.ReplaceAllString(golden, "")
}

// TestCrypto compares what Go's packages give with the golden output of the
// program testdata/run/21.13-crypto.
func TestCrypto(t *testing.T) {
	src, err := os.ReadFile(filepath.Join(program, "main.vare"))
	if err != nil {
		t.Fatal(err)
	}
	golden, err := os.ReadFile(filepath.Join(program, "want.txt"))
	if err != nil {
		t.Fatal(err)
	}

	var message [1000]byte
	fill(message[:], 13)
	m := message[:]
	digest := sha256.Sum256(m)
	var w bytes.Buffer
	hashes(&w, m)
	seals(t, &w, keys(t, &w, m), m)
	signEd25519(&w, m)
	signECDSA(t, &w, digest[:])
	signRSA(t, &w, string(src), digest[:])

	if want := withoutChaCha(t, string(golden)); w.String() != want {
		t.Errorf("Go prints:\n%s\nand the golden file of the program has:\n%s", w.String(), want)
	}
}
