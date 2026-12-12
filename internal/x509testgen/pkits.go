// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// What src/crypto/x509/pkits_test.go of Go 1.27.3 reads and which tests it runs.

package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/rm4n0s/errors"
)

// A pkitsTest is one of the tests in pkits.json.gz: the ones of sections 4.8 to 4.12 of
// the suite, which Go's TestNISTPKITSPolicy runs. The certificates and the vectors are
// public domain (see src/crypto/x509/testdata/nist-pkits/README.md in GOROOT).
type pkitsTest struct {
	Name                        string
	CertPath                    []string `json:",omitempty"`
	Certs                       []int    // the places of CertPath in the list of the certificates
	InitialPolicySet            []string
	InitialPolicyMappingInhibit bool
	InitialExplicitPolicy       bool
	InitialAnyPolicyInhibit     bool
	ShouldValidate              bool
}

// pkitsDir returns the folder of the PKITS vectors of the Go that runs.
func pkitsDir() (string, error) {
	root, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		return "", errors.NewErr(tagGorootNotFound, err)
	}
	return filepath.Join(strings.TrimSpace(string(root)), "src/crypto/x509/testdata/nist-pkits"), nil
}

// writePKITS writes the policy tests of the PKITS vectors in dir.
func writePKITS(dir string) error {
	text, err := os.ReadFile(filepath.Join(dir, "vectors.json"))
	if err != nil {
		return errors.NewErr(tagVectorsNotRead, err).SetMetadata("dir", dir)
	}
	var all []*pkitsTest
	if err := json.Unmarshal(text, &all); err != nil {
		return errors.NewErr(tagVectorsNotParsed, err).SetMetadata("dir", dir)
	}
	var certificates [][]byte
	var tests []*pkitsTest
	index := map[string]int{}
	for _, test := range all {
		if !pkitsPolicyTest(test.Name) {
			continue
		}
		for _, name := range test.CertPath {
			i, ok := index[name]
			if !ok {
				der, err := os.ReadFile(filepath.Join(dir, "certs", name))
				if err != nil {
					return errors.NewErr(tagCertificateNotRead, err).SetMetadata("test", test.Name, "certificate", name)
				}
				i = len(certificates)
				index[name] = i
				certificates = append(certificates, der)
			}
			test.Certs = append(test.Certs, i)
		}
		test.CertPath = nil
		tests = append(tests, test)
	}
	if len(tests) != 88 {
		return errors.New(tagPolicyTestCount, "PKITS does not have 88 tests of policies", "dir", dir, "tests", len(tests))
	}
	return writeJSON("pkits.json.gz", listOf("certificates", certificates), listOf("tests", tests))
}

// pkitsPolicyTest reports whether the test is one of the list in pkits_test.go.
func pkitsPolicyTest(name string) bool {
	for _, section := range []string{"4.8.", "4.9.", "4.10.", "4.11.", "4.12."} {
		if strings.HasPrefix(name, section) {
			return true
		}
	}
	return false
}

const (
	tagGorootNotFound     = "GorootNotFound"
	tagVectorsNotRead     = "VectorsNotRead"
	tagVectorsNotParsed   = "VectorsNotParsed"
	tagCertificateNotRead = "CertificateNotRead"
	tagPolicyTestCount    = "PolicyTestCount"
)
