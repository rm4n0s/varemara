// Command x509testgen writes the certificates that the tests of crypto/x509 need and
// that Varemara's port cannot make: it reads and verifies certificates and does not sign
// them. Go's own tests make them when they run.
//
// Run it in the root of the repository:
//
//	go run ./internal/x509testgen
//
// It uses Go's standard library only and writes, to std/crypto/x509/testdata:
//
//   - chains.json.gz: the chains of name_constraints_test.go and verify_test.go, with what
//     Go says of each of them;
//   - parse.json.gz: single certificates and revocation lists, with Go's error when one
//     does not parse;
//   - pkits.json.gz: the part of the NIST PKI Testing suite that is about policies, from
//     the files in GOROOT.
//
// The keys are made from their names and the signatures without random numbers, so that
// the output is the same each time.
package main

import (
	"bytes"
	"compress/gzip"
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math/big"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const outputDir = "std/crypto/x509/testdata"

// The times of all certificates here, and the one for which they are verified.
var (
	notBefore = time.Unix(1000, 0)
	notAfter  = time.Unix(2000, 0)
	verifyAt  = time.Unix(1500, 0)
)

func main() {
	log.SetFlags(0)
	log.SetPrefix("x509testgen: ")
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	o := &output{index: map[string]int{}}
	for _, chains := range []func(*output) error{nameConstraintChains, pathBuildingChains, ekuChains, pathologicalChains} {
		if err := chains(o); err != nil {
			return err
		}
	}
	if err := writeJSON("chains.json.gz", listOf("certificates", o.certificates), listOf("chains", o.chains)); err != nil {
		return err
	}
	parse, err := parseCases()
	if err != nil {
		return err
	}
	if err := writeJSON("parse.json.gz", listOf("cases", parse.cases)); err != nil {
		return err
	}
	return writePKITS()
}

// writeJSON writes lists as a JSON object with one element in each line, and as gzip when
// the name says so.
func writeJSON(name string, lists ...list) error {
	var b bytes.Buffer
	for i, l := range lists {
		b.WriteString([]string{"{\n", ",\n"}[min(i, 1)])
		fmt.Fprintf(&b, "%q: [\n", l.name)
		for j, v := range l.elements {
			line, err := json.Marshal(v)
			if err != nil {
				return err
			}
			b.Write(line)
			b.WriteString([]string{",\n", "\n"}[(j+1)/len(l.elements)])
		}
		b.WriteString("]")
	}
	b.WriteString("\n}\n")
	text := b.Bytes()
	if strings.HasSuffix(name, ".gz") {
		var b bytes.Buffer
		w, _ := gzip.NewWriterLevel(&b, gzip.BestCompression)
		if _, err := w.Write(text); err != nil {
			return err
		}
		if err := w.Close(); err != nil {
			return err
		}
		text = b.Bytes()
	}
	return os.WriteFile(filepath.Join(outputDir, name), text, 0o644)
}

// A list is one of the lists in a file.
type list struct {
	name     string
	elements []any
}

func listOf[T any](name string, elements []T) list {
	l := list{name: name}
	for _, v := range elements {
		l.elements = append(l.elements, v)
	}
	return l
}

// An output is the content of chains.json.gz. The numbers of a chain are places in the list
// of the certificates, each of which is there once.
type output struct {
	certificates [][]byte
	chains       []*chainCase
	index        map[string]int // of the certificates
}

// A chainCase is one call of Verify.
type chainCase struct {
	Test          string   `json:"test"` // the function of Go's tests
	Name          string   `json:"name"`
	Roots         []int    `json:"roots"`
	Intermediates []int    `json:"intermediates,omitempty"`
	Leaf          int      `json:"leaf"`
	Usages        []int    `json:"usages,omitempty"`
	Refuses       string   `json:"refuses,omitempty"` // the common name that the constraint of the root refuses
	Want          string   `json:"want,omitempty"`    // Go's error, "" for none
	Chains        []string `json:"chains,omitempty"`  // the subjects of the chains that Go returns, sorted

	roots, intermediates []*x509.Certificate
	leaf                 *x509.Certificate
	usages               []x509.ExtKeyUsage
	wantPart             string   // what Go's test wants to see in the error
	wantChains           []string // and the chains it wants, when it says which
}

// add verifies the chain with Go, checks that the result is the one that Go's test wants
// and adds it to the output.
func (o *output) add(c *chainCase) error {
	roots, intermediates := x509.NewCertPool(), x509.NewCertPool()
	c.Roots = []int{}
	for _, cert := range c.roots {
		c.Roots = append(c.Roots, o.certificate(cert))
		roots.AddCertWithConstraint(cert, func(chain []*x509.Certificate) error {
			for _, cert := range chain {
				if c.Refuses != "" && cert.Subject.CommonName == c.Refuses {
					return errors.New("bad")
				}
			}
			return nil
		})
	}
	for _, cert := range c.intermediates {
		c.Intermediates = append(c.Intermediates, o.certificate(cert))
		intermediates.AddCert(cert)
	}
	c.Leaf = o.certificate(c.leaf)
	for _, usage := range c.usages {
		c.Usages = append(c.Usages, int(usage))
	}

	chains, err := c.leaf.Verify(x509.VerifyOptions{Roots: roots, Intermediates: intermediates, CurrentTime: verifyAt, KeyUsages: c.usages})
	if err != nil {
		c.Want = err.Error()
	}
	if (err == nil) != (c.wantPart == "") || !strings.Contains(c.Want, c.wantPart) {
		return fmt.Errorf("%s: %s: got error %q, want %q", c.Test, c.Name, c.Want, c.wantPart)
	}
	for _, chain := range chains {
		var names []string
		for _, cert := range chain {
			names = append(names, cert.Subject.String())
		}
		c.Chains = append(c.Chains, strings.Join(names, " -> "))
	}
	slices.Sort(c.Chains)
	if c.wantChains != nil && !slices.Equal(c.Chains, c.wantChains) {
		return fmt.Errorf("%s: %s: got chains %q, want %q", c.Test, c.Name, c.Chains, c.wantChains)
	}
	o.chains = append(o.chains, c)
	return nil
}

func (o *output) certificate(c *x509.Certificate) int {
	i, ok := o.index[string(c.Raw)]
	if !ok {
		i = len(o.certificates)
		o.index[string(c.Raw)] = i
		o.certificates = append(o.certificates, c.Raw)
	}
	return i
}

// keyOf returns the Ed25519 key with the name.
func keyOf(name string) ed25519.PrivateKey {
	seed := sha256.Sum256([]byte("varemara x509testgen " + name))
	return ed25519.NewKeyFromSeed(seed[:])
}

// ecdsaKeyOf returns the ECDSA key with the name.
func ecdsaKeyOf(curve elliptic.Curve, name string) deterministic {
	d := sha256.Sum256([]byte("varemara x509testgen " + name))
	key, err := ecdsa.ParseRawPrivateKey(curve, d[:(curve.Params().BitSize+7)/8])
	if err != nil {
		log.Fatal(err)
	}
	return deterministic{key}
}

// A deterministic signer makes the same signature each time.
type deterministic struct{ crypto.Signer }

func (d deterministic) Sign(_ io.Reader, digest []byte, opts crypto.SignerOpts) ([]byte, error) {
	return d.Signer.Sign(nil, digest, opts)
}

func caTemplate(name string) *x509.Certificate {
	return &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: name},
		NotBefore:             notBefore,
		NotAfter:              notAfter,
		KeyUsage:              x509.KeyUsageCertSign,
		BasicConstraintsValid: true,
		IsCA:                  true,
	}
}

func leafTemplate(name string) *x509.Certificate {
	return &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: name},
		NotBefore:    notBefore,
		NotAfter:     notAfter,
		DNSNames:     []string{"localhost"},
	}
}

// makeCert makes a certificate for key, signed by parentKey, or by key itself for a nil
// parent.
func makeCert(template *x509.Certificate, key ed25519.PrivateKey, parent *x509.Certificate, parentKey ed25519.PrivateKey) (*x509.Certificate, error) {
	if parent == nil {
		parent, parentKey = template, key
	}
	der, err := x509.CreateCertificate(rand.Reader, template, parent, key.Public(), parentKey)
	if err != nil {
		return nil, err
	}
	return x509.ParseCertificate(der)
}
