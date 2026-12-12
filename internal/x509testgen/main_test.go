package main

import (
	"compress/gzip"
	"crypto"
	"crypto/x509"
	"math/big"
	"os"
	"path/filepath"
	"testing"

	"github.com/rm4n0s/errors"
)

// A failingWriter takes that many calls of Write and fails in the next one.
type failingWriter struct{ left int }

func (w *failingWriter) Write(p []byte) (int, error) {
	if w.left == 0 {
		return 0, os.ErrClosed
	}
	w.left--
	return len(p), nil
}

// folder returns a new folder with the files.
func folder(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, text := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestFailures(t *testing.T) {
	defer func(dir string) { outputDir = dir }(outputDir)
	outputDir = filepath.Join(t.TempDir(), "missing")
	issued := func() *chainCase {
		root, err := makeCert(caTemplate("Root"), keyOf("Root"), nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		leaf, err := makeCert(leafTemplate("Leaf"), keyOf("Leaf"), root, keyOf("Root"))
		if err != nil {
			t.Fatal(err)
		}
		return &chainCase{Test: "T", Name: "n", roots: []*x509.Certificate{root}, leaf: leaf}
	}
	list := &x509.RevocationList{Number: big.NewInt(1), ThisUpdate: notBefore, NextUpdate: notAfter}
	signer := func() crypto.Signer { return keyOf("Root") }

	tests := []struct {
		name  string
		run   func() error
		tag   string
		route string
	}{
		{"an IP that is none", func() error {
			return addSANs(leafSpec{sans: []string{"ip:x"}}, &x509.Certificate{})
		}, tagIPNotParsed, "addSANs.IPNotParsed"},
		{"an IP of broken hex", func() error {
			return addSANs(leafSpec{sans: []string{"invalidip:zz"}}, &x509.Certificate{})
		}, tagHexIPNotParsed, "addSANs.HexIPNotParsed"},
		{"a broken URI", func() error {
			return addSANs(leafSpec{sans: []string{"uri::"}}, &x509.Certificate{})
		}, tagURINotParsed, "addSANs.URINotParsed"},
		{"a name of an unknown type", func() error {
			_, err := constraintsLeafCert(leafSpec{sans: []string{"x:y"}}, nil, nil)
			return err
		}, tagNameTypeUnknown, "constraintsLeafCert->addSANs.NameTypeUnknown"},
		{"a broken CIDR", func() error {
			return addConstraintsToTemplate(constraintsSpec{ok: []string{"ip:x"}}, &x509.Certificate{})
		}, tagCIDRNotParsed, "CIDRNotParsed"},
		{"an unknown constraint", func() error {
			_, err := constraintsCACert(constraintsSpec{bad: []string{"x:y"}}, "Root", nil, nil)
			return err
		}, tagConstraintUnknown, "ConstraintUnknown"},
		{"an unknown EKU", func() error {
			return addConstraintsToTemplate(constraintsSpec{ekus: []string{"x"}}, &x509.Certificate{})
		}, tagEKUUnknown, "addConstraintsToTemplate->parseEKUs.EKUUnknown"},
		{"a public key that is none", func() error {
			_, err := signCertificate(caTemplate("Root"), caTemplate("Root"), 1, keyOf("Root"))
			return err
		}, tagCertificateNotMade, "signCertificate.CertificateNotMade"},
		{"a certificate that does not parse", func() error {
			template := caTemplate("Root")
			template.PermittedDNSDomains = []string{"foo.com."}
			_, err := makeCert(template, keyOf("Root"), nil, nil)
			return err
		}, tagCertificateNotParsed, "makeCert.CertificateNotParsed"},
		{"an issuer that may not sign lists", func() error {
			_, err := signRevocationList(list, caTemplate("Root"), signer())
			return err
		}, tagRevocationListNotMade, "signRevocationList.RevocationListNotMade"},
		{"a chain without the error that is wanted", func() error {
			c := issued()
			c.wantPart = "expired"
			return (&output{index: map[string]int{}}).add(c)
		}, tagChainErrorDiffers, "add.ChainErrorDiffers"},
		{"other chains than are wanted", func() error {
			c := issued()
			c.wantChains = []string{"CN=Other"}
			return (&output{index: map[string]int{}}).add(c)
		}, tagChainsDiffer, "add.ChainsDiffer"},
		{"another error of the parser", func() error {
			return (&parseOutput{}).add("empty", nil, "")
		}, tagParseErrorDiffers, "add.ParseErrorDiffers"},
		{"a value that JSON cannot have", func() error {
			return writeJSON("x.json", listOf("l", []chan int{nil}))
		}, tagValueNotEncoded, "writeJSON.ValueNotEncoded"},
		{"a folder that is not there", func() error {
			return writeJSON("x.json.gz", listOf("l", []int{1}))
		}, tagFileNotWritten, "writeJSON.FileNotWritten"},
		{"a level that gzip does not have", func() error {
			return compress(&failingWriter{}, gzip.BestCompression+1, nil)
		}, tagGzipLevelRefused, "compress.GzipLevelRefused"},
		{"gzip that cannot be written", func() error {
			return compress(&failingWriter{}, gzip.BestCompression, []byte("x"))
		}, tagGzipNotWritten, "compress.GzipNotWritten"},
		{"gzip that cannot be closed", func() error {
			return compress(&failingWriter{left: 1}, gzip.BestCompression, []byte("x"))
		}, tagGzipNotClosed, "compress.GzipNotClosed"},
		{"no Go", func() error {
			t.Setenv("PATH", "")
			_, err := pkitsDir()
			return err
		}, tagGorootNotFound, "pkitsDir.GorootNotFound"},
		{"no vectors", func() error {
			return writePKITS(folder(t, nil))
		}, tagVectorsNotRead, "writePKITS.VectorsNotRead"},
		{"broken vectors", func() error {
			return writePKITS(folder(t, map[string]string{"vectors.json": "x"}))
		}, tagVectorsNotParsed, "writePKITS.VectorsNotParsed"},
		{"a certificate of the vectors that is not there", func() error {
			return writePKITS(folder(t, map[string]string{"vectors.json": `[{"Name": "4.8.1", "CertPath": ["x.crt"]}]`}))
		}, tagCertificateNotRead, "writePKITS.CertificateNotRead"},
		{"too few tests of policies", func() error {
			return writePKITS(folder(t, map[string]string{"vectors.json": "[]"}))
		}, tagPolicyTestCount, "writePKITS.PolicyTestCount"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.run()
			appErr, ok := errors.FromError(err)
			if !ok {
				t.Fatalf("expected *errors.Error, got %T: %v", err, err)
			}
			if appErr.Tag != tt.tag {
				t.Errorf("tag = %q, want %q", appErr.Tag, tt.tag)
			}
			if !appErr.HasRoute(tt.route) {
				t.Errorf("unexpected failure path: %s", appErr.Route())
			}
		})
	}
}
