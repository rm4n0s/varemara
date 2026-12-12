// Copyright 2009 and 2011 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// The certificates and lists of the tests of Go 1.27.3, src/crypto/x509/x509_test.go and
// parser_test.go, and damaged ones that are written for this program.

package main

import (
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/pem"
	"fmt"
	"math"
	"math/big"
	"net"
	"net/url"
	"slices"
	"strings"
	"time"
)

// A parseCase is the encoding of one certificate, or of one revocation list when its name
// begins with "crl ", with Go's error when it does not parse.
type parseCase struct {
	Name string `json:"name"`
	DER  []byte `json:"der"`
	Want string `json:"want,omitempty"`
}

type parseOutput struct{ cases []*parseCase }

// add parses der with Go and adds it. Go's error must contain want, and "" is none.
func (o *parseOutput) add(name string, der []byte, want string) error {
	var err error
	if strings.HasPrefix(name, "crl ") {
		_, err = x509.ParseRevocationList(der)
	} else {
		_, err = x509.ParseCertificate(der)
	}
	c := &parseCase{Name: name, DER: der}
	if err != nil {
		c.Want = err.Error()
	}
	if (err == nil) != (want == "") || !strings.Contains(c.Want, want) {
		return fmt.Errorf("%s: got error %q, want %q", name, c.Want, want)
	}
	o.cases = append(o.cases, c)
	return nil
}

func parseCases() (*parseOutput, error) {
	o := &parseOutput{}
	for _, cases := range []func(*parseOutput) error{createdCertificates, signedCertificates, createdLists, damagedExtensions, damagedCertificates, damagedKeys, damagedLists} {
		if err := cases(o); err != nil {
			return nil, err
		}
	}
	return o, nil
}

// createdCertificates are certificates that Go's x509_test.go makes to parse them.
func createdCertificates(o *parseOutput) error {
	ed := keyOf("parse")
	ec := ecdsaKeyOf(elliptic.P256(), "parse")
	create := func(name string, template *x509.Certificate, want string) error {
		der, err := x509.CreateCertificate(rand.Reader, template, template, ed.Public(), ed)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		return o.add(name, der, want)
	}
	dates := func(template x509.Certificate) *x509.Certificate {
		template.SerialNumber = big.NewInt(1)
		template.NotBefore, template.NotAfter = time.Unix(1000, 0), time.Unix(100000, 0)
		return &template
	}

	// TestCreateSelfSignedCertificate
	mustCIDR := func(s string) *net.IPNet {
		_, n, err := net.ParseCIDR(s)
		if err != nil {
			panic(err)
		}
		return n
	}
	foo, err := url.Parse("https://foo.com/wibble#foo")
	if err != nil {
		return err
	}
	longOID, err := x509.OIDFromInts([]uint64{1, 2, 3, math.MaxUint32, math.MaxUint64})
	if err != nil {
		return err
	}
	full := x509.Certificate{
		Subject: pkix.Name{
			CommonName:   "test.example.com",
			Organization: []string{"Σ Acme Co"},
			Country:      []string{"US"},
			ExtraNames: []pkix.AttributeTypeAndValue{
				{Type: []int{2, 5, 4, 42}, Value: "Gopher"},
				// This should override the Country, above.
				{Type: []int{2, 5, 4, 6}, Value: "NL"},
			},
		},
		SubjectKeyId:            []byte{1, 2, 3, 4},
		KeyUsage:                x509.KeyUsageCertSign,
		ExtKeyUsage:             []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth, x509.ExtKeyUsageServerAuth},
		UnknownExtKeyUsage:      []asn1.ObjectIdentifier{{1, 2, 3}, {2, 59, 1}},
		BasicConstraintsValid:   true,
		IsCA:                    true,
		OCSPServer:              []string{"http://ocsp.example.com"},
		IssuingCertificateURL:   []string{"http://crt.example.com/ca1.crt"},
		DNSNames:                []string{"test.example.com"},
		EmailAddresses:          []string{"gopher@golang.org"},
		IPAddresses:             []net.IP{net.IPv4(127, 0, 0, 1).To4(), net.ParseIP("2001:4860:0:2001::68")},
		URIs:                    []*url.URL{foo},
		Policies:                []x509.OID{longOID},
		PermittedDNSDomains:     []string{".example.com", "example.com"},
		ExcludedDNSDomains:      []string{"bar.example.com"},
		PermittedIPRanges:       []*net.IPNet{mustCIDR("192.168.1.1/16"), mustCIDR("1.2.3.4/8")},
		ExcludedIPRanges:        []*net.IPNet{mustCIDR("2001:db8::/48")},
		PermittedEmailAddresses: []string{"foo@example.com"},
		ExcludedEmailAddresses:  []string{".example.com", "example.com"},
		PermittedURIDomains:     []string{".bar.com", "bar.com"},
		ExcludedURIDomains:      []string{".bar2.com", "bar2.com"},
		CRLDistributionPoints:   []string{"http://crl1.example.com/ca1.crl", "http://crl2.example.com/ca1.crl"},
		ExtraExtensions: []pkix.Extension{
			{Id: []int{1, 2, 3, 4}, Value: []byte("extra extension")},
			// This extension should override the SubjectKeyId, above.
			{Id: []int{2, 5, 29, 14}, Value: []byte{0x04, 0x04, 4, 3, 2, 1}},
		},
	}
	if err := create("self-signed Ed25519", dates(full), ""); err != nil {
		return err
	}
	template := dates(full)
	template.SignatureAlgorithm = x509.ECDSAWithSHA256
	der, err := x509.CreateCertificate(rand.Reader, template, template, ec.Public(), ec)
	if err != nil {
		return err
	}
	if err := o.add("self-signed ECDSA", der, ""); err != nil {
		return err
	}
	template.SignatureAlgorithm = x509.ECDSAWithSHA384
	if der, err = x509.CreateCertificate(rand.Reader, template, template, ed.Public(), ec); err != nil {
		return err
	}
	if err := o.add("Ed25519 key signed by ECDSA", der, ""); err != nil {
		return err
	}

	weird := []string{"baredomain", "baredomain.", strings.Repeat("a", 255), strings.Repeat("a", 65) + ".com"}
	policy := func(ints ...uint64) []x509.OID {
		oid, err := x509.OIDFromInts(ints)
		if err != nil {
			panic(err)
		}
		return []x509.OID{oid}
	}
	ca := func(maxPathLen int, zero bool) *x509.Certificate {
		return dates(x509.Certificate{BasicConstraintsValid: true, IsCA: true, MaxPathLen: maxPathLen, MaxPathLenZero: zero})
	}
	critical := func(id ...int) *x509.Certificate {
		return dates(x509.Certificate{ExtraExtensions: []pkix.Extension{{Id: id, Critical: true, Value: []byte{1, 2, 3}}}})
	}
	for _, c := range []struct {
		name     string
		template *x509.Certificate
		want     string
	}{
		// TestMaxPathLenNotCA and TestMaxPathLen
		{"max path len, not CA", dates(x509.Certificate{BasicConstraintsValid: true}), ""},
		{"max path len, no basic constraints", dates(x509.Certificate{}), ""},
		{"max path len, none", ca(0, false), ""},
		{"max path len, 1", ca(1, false), ""},
		{"max path len, 0", ca(0, true), ""},
		// TestEmptySubject
		{"empty subject", dates(x509.Certificate{DNSNames: []string{"example.com"}}), ""},
		// TestRoundtripWeirdSANs
		{"weird SANs", dates(x509.Certificate{EmailAddresses: weird, DNSNames: weird}), ""},
		// TestCertificateOIDPoliciesGODEBUG and TestCertificatePolicies
		{"policy 1.2.3", dates(x509.Certificate{Policies: policy(1, 2, 3)}), ""},
		{"policy 1.2.4294967296", dates(x509.Certificate{Policies: policy(1, 2, math.MaxUint32+1)}), ""},
		// TestRejectCriticalAKI, TestRejectCriticalAIA and TestRejectCriticalSKI
		{"critical AKI", critical(2, 5, 29, 35), "authority key identifier incorrectly marked critical"},
		{"critical AIA", critical(1, 3, 6, 1, 5, 5, 7, 1, 1), "authority info access incorrectly marked critical"},
		{"critical SKI", critical(2, 5, 29, 14), "subject key identifier incorrectly marked critical"},
		// TestIPv4MappedIPsSANCreate
		{"IPv4-mapped SAN", dates(x509.Certificate{IPAddresses: []net.IP{net.ParseIP("::ffff:192.0.2.1")}}), ""},
	} {
		if err := create(c.name, c.template, c.want); err != nil {
			return err
		}
	}

	// TestBadNamesInConstraints and TestBadNamesInSANs
	for _, name := range []string{"dns:foo.com.", "email:abc@foo.com.", "email:foo.com.", "uri:example.com.", "uri:1.2.3.4", "uri:ffff::1"} {
		template := dates(x509.Certificate{})
		if err := addConstraintsToTemplate(constraintsSpec{ok: []string{name}}, template); err != nil {
			return err
		}
		if err := create("bad constraint "+name, template, "failed to parse "); err != nil {
			return err
		}
	}
	for _, name := range []string{"uri:https://example.com./dsf", "invalidip:0102", "invalidip:0102030405"} {
		template := dates(x509.Certificate{})
		if err := addSANs(leafSpec{sans: []string{name}}, template); err != nil {
			return err
		}
		if err := create("bad SAN "+name, template, "cannot parse "); err != nil {
			return err
		}
	}
	return nil
}

// rsaKeyPEM is pemPrivateKey of Go's x509_test.go.
const rsaKeyPEM = `-----BEGIN RSA TESTING KEY-----
MIICXAIBAAKBgQCxoeCUW5KJxNPxMp+KmCxKLc1Zv9Ny+4CFqcUXVUYH69L3mQ7v
IWrJ9GBfcaA7BPQqUlWxWM+OCEQZH1EZNIuqRMNQVuIGCbz5UQ8w6tS0gcgdeGX7
J7jgCQ4RK3F/PuCM38QBLaHx988qG8NMc6VKErBjctCXFHQt14lerd5KpQIDAQAB
AoGAYrf6Hbk+mT5AI33k2Jt1kcweodBP7UkExkPxeuQzRVe0KVJw0EkcFhywKpr1
V5eLMrILWcJnpyHE5slWwtFHBG6a5fLaNtsBBtcAIfqTQ0Vfj5c6SzVaJv0Z5rOd
7gQF6isy3t3w9IF3We9wXQKzT6q5ypPGdm6fciKQ8RnzREkCQQDZwppKATqQ41/R
vhSj90fFifrGE6aVKC1hgSpxGQa4oIdsYYHwMzyhBmWW9Xv/R+fPyr8ZwPxp2c12
33QwOLPLAkEA0NNUb+z4ebVVHyvSwF5jhfJxigim+s49KuzJ1+A2RaSApGyBZiwS
rWvWkB471POAKUYt5ykIWVZ83zcceQiNTwJBAMJUFQZX5GDqWFc/zwGoKkeR49Yi
MTXIvf7Wmv6E++eFcnT461FlGAUHRV+bQQXGsItR/opIG7mGogIkVXa3E1MCQARX
AAA7eoZ9AEHflUeuLn9QJI/r0hyQQLEtrpwv6rDT1GCWaLII5HJ6NUFVf4TTcqxo
6vdM4QGKTJoO+SaCyP0CQFdpcxSAuzpFcKv0IlJ8XzS/cy+mweCMwyJ1PFEc4FX6
wg/HcAJWY60xZTJDFN+Qfx8ZQvBEin6c2/h+zZi5IVY=
-----END RSA TESTING KEY-----
`

// signedCertificates are the certificates of two more tests: a chain whose certificates are
// signed with ECDSA (TestCertificateChainSignedByECDSA), and a certificate and a revocation
// list that are signed with SHA-1 (TestDisableSHA1ForCertOnly).
func signedCertificates(o *parseOutput) error {
	caKey, leafKey := ecdsaKeyOf(elliptic.P256(), "X"), ecdsaKeyOf(elliptic.P256(), "leaf")
	ca := caTemplate("X")
	der, err := x509.CreateCertificate(rand.Reader, ca, ca, caKey.Public(), caKey)
	if err != nil {
		return err
	}
	if err := o.add("ECDSA X", der, ""); err != nil {
		return err
	}
	if der, err = x509.CreateCertificate(rand.Reader, leafTemplate("leaf"), ca, leafKey.Public(), caKey); err != nil {
		return err
	}
	if err := o.add("ECDSA leaf of X", der, ""); err != nil {
		return err
	}

	block, _ := pem.Decode([]byte(strings.ReplaceAll(rsaKeyPEM, "TESTING KEY", "PRIVATE KEY")))
	rsaKey, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		return err
	}
	ca = caTemplate("SHA-1")
	ca.SignatureAlgorithm = x509.SHA1WithRSA
	ca.KeyUsage |= x509.KeyUsageCRLSign
	ca.SubjectKeyId = []byte{1}
	if der, err = x509.CreateCertificate(rand.Reader, ca, ca, rsaKey.Public(), rsaKey); err != nil {
		return err
	}
	if err := o.add("SHA-1", der, ""); err != nil {
		return err
	}
	if der, err = x509.CreateRevocationList(rand.Reader, &x509.RevocationList{
		SignatureAlgorithm: x509.SHA1WithRSA,
		Number:             big.NewInt(1),
		ThisUpdate:         notBefore,
		NextUpdate:         notAfter,
	}, ca, rsaKey); err != nil {
		return err
	}
	return o.add("crl SHA-1", der, "")
}

// createdLists are revocation lists that Go's x509_test.go makes.
func createdLists(o *parseOutput) error {
	ed := keyOf("parse")
	ec := ecdsaKeyOf(elliptic.P256(), "parse")
	hour := func(n time.Duration) time.Time { return time.Time{}.Add(n * time.Hour) }
	issuer := &x509.Certificate{KeyUsage: x509.KeyUsageCRLSign, Subject: pkix.Name{CommonName: "testing"}, SubjectKeyId: []byte{1, 2, 3}}
	extra := []pkix.Extension{{Id: []int{2, 5, 29, 99}, Value: []byte{5, 0}}}
	list := func(entry x509.RevocationListEntry) *x509.RevocationList {
		entry.SerialNumber, entry.RevocationTime = big.NewInt(2), hour(1)
		return &x509.RevocationList{RevokedCertificateEntries: []x509.RevocationListEntry{entry}, Number: big.NewInt(5), ThisUpdate: hour(24), NextUpdate: hour(48)}
	}
	extended := list(x509.RevocationListEntry{})
	extended.ExtraExtensions = extra
	empty := list(x509.RevocationListEntry{})
	empty.RevokedCertificateEntries = nil
	for _, c := range []struct {
		name     string
		template *x509.RevocationList
		ecdsa    bool
	}{
		{"valid", list(x509.RevocationListEntry{}), true},
		{"valid, reason code", list(x509.RevocationListEntry{ReasonCode: 1}), false},
		{"valid, extra entry extension", list(x509.RevocationListEntry{ExtraExtensions: extra}), false},
		{"valid, Ed25519 key", list(x509.RevocationListEntry{}), false},
		{"valid, extra extension", extended, false},
		{"valid, empty list", empty, false},
	} {
		var der []byte
		var err error
		if c.ecdsa {
			der, err = x509.CreateRevocationList(rand.Reader, c.template, issuer, ec)
		} else {
			der, err = x509.CreateRevocationList(rand.Reader, c.template, issuer, ed)
		}
		if err != nil {
			return err
		}
		if err := o.add("crl "+c.name, der, ""); err != nil {
			return err
		}
	}
	return nil
}

// tlv returns the DER of a value with the tag.
func tlv(tag byte, contents ...[]byte) []byte {
	content := slices.Concat(contents...)
	out := []byte{tag}
	switch n := len(content); {
	case n < 0x80:
		out = append(out, byte(n))
	case n < 0x100:
		out = append(out, 0x81, byte(n))
	default:
		out = append(out, 0x82, byte(n>>8), byte(n))
	}
	return append(out, content...)
}

func seq(contents ...[]byte) []byte { return tlv(0x30, contents...) }

func oid(ids ...int) []byte {
	b, err := asn1.Marshal(asn1.ObjectIdentifier(ids))
	if err != nil {
		panic(err)
	}
	return b
}

// name returns an RDNSequence with a common name whose value is v.
func name(v []byte) []byte { return seq(tlv(0x31, seq(oid(2, 5, 4, 3), v))) }

// extension returns the DER of an extension.
func extension(value []byte, id ...int) []byte { return seq(oid(id...), tlv(4, value)) }

var null = []byte{5, 0}

// parts are the elements of a certificate; nil ones are not there.
type parts struct {
	version, serial, ai, issuer, validity, subject, spki, issuerID, subjectID, extensions []byte

	outerAI, signature []byte
	tbs, all           []byte // in place of the rest, when they are there
}

func goodParts() *parts {
	ai := seq(oid(1, 3, 101, 112))
	return &parts{
		version:   tlv(0xa0, []byte{2, 1, 2}),
		serial:    []byte{2, 1, 1},
		ai:        ai,
		issuer:    name(tlv(12, []byte("a"))),
		validity:  seq(tlv(23, []byte("700101000000Z")), tlv(24, []byte("20500101000000Z"))),
		subject:   name(tlv(19, []byte("b"))),
		spki:      seq(ai, tlv(3, []byte{0}, keyOf("parse").Public().(ed25519.PublicKey))),
		outerAI:   ai,
		signature: tlv(3, make([]byte, 5)),
	}
}

func (p *parts) der() []byte {
	if p.all != nil {
		return p.all
	}
	tbs := p.tbs
	if tbs == nil {
		tbs = seq(p.version, p.serial, p.ai, p.issuer, p.validity, p.subject, p.spki, p.issuerID, p.subjectID, p.extensions)
	}
	return seq(tbs, p.outerAI, p.signature)
}

// damagedCertificates have each error that a certificate without extensions can have.
func damagedCertificates(o *parseOutput) error {
	broken := []byte{0x30, 5, 0}
	ext := func(contents ...[]byte) []byte { return tlv(0xa3, seq(contents...)) }
	rdn := func(tag byte, s string) []byte { return name(tlv(tag, []byte(s))) }
	for _, c := range []struct {
		name   string
		damage func(p *parts)
		want   string
	}{
		{"good", func(p *parts) {}, ""},
		{"version 1", func(p *parts) { p.version = nil }, ""},
		{"unique IDs", func(p *parts) { p.issuerID, p.subjectID = tlv(0x81, []byte{0, 1}), tlv(0x82, []byte{0, 2}) }, ""},
		{"empty", func(p *parts) { p.all = []byte{} }, "malformed certificate"},
		{"no certificate", func(p *parts) { p.all = []byte{2, 1, 1} }, "malformed certificate"},
		{"cut off", func(p *parts) { p.all = []byte{0x30, 3, 0x30} }, "malformed certificate"},
		{"no tbs", func(p *parts) { p.tbs = []byte{2, 1, 1} }, "malformed tbs certificate"},
		{"version is no integer", func(p *parts) { p.version = tlv(0xa0, null) }, "malformed version"},
		{"negative version", func(p *parts) { p.version = tlv(0xa0, []byte{2, 1, 0xff}) }, "malformed version"},
		{"version 4", func(p *parts) { p.version = tlv(0xa0, []byte{2, 1, 3}) }, "invalid version"},
		{"no serial number", func(p *parts) { p.serial = nil }, "malformed serial number"},
		{"negative serial number", func(p *parts) { p.serial = []byte{2, 1, 0xff} }, "negative serial number"},
		{"no algorithm", func(p *parts) { p.ai = null }, "malformed signature algorithm identifier"},
		{"no outer algorithm", func(p *parts) { p.outerAI = null }, "malformed algorithm identifier"},
		{"other outer algorithm", func(p *parts) { p.outerAI = seq(oid(1, 3, 101, 113)) }, "don't match"},
		{"algorithm without OID", func(p *parts) { p.ai = seq(null); p.outerAI = p.ai }, "malformed OID"},
		{"algorithm with broken parameters", func(p *parts) { p.ai = seq(oid(1, 3, 101, 112), broken); p.outerAI = p.ai }, "malformed parameters"},
		{"no issuer", func(p *parts) { p.issuer = null }, "malformed issuer"},
		{"issuer without SET", func(p *parts) { p.issuer = seq(null) }, "invalid RDNSequence"},
		{"issuer without attribute", func(p *parts) { p.issuer = seq(tlv(0x31, null)) }, "invalid attribute"},
		{"issuer without type", func(p *parts) { p.issuer = seq(tlv(0x31, seq(null))) }, "invalid attribute type"},
		{"issuer without value", func(p *parts) { p.issuer = seq(tlv(0x31, seq(oid(2, 5, 4, 3)))) }, "invalid attribute value"},
		{"broken PrintableString", func(p *parts) { p.issuer = rdn(19, "@") }, "invalid PrintableString"},
		{"broken UTF8String", func(p *parts) { p.issuer = rdn(12, "\xff") }, "invalid UTF-8 string"},
		{"BMPString", func(p *parts) { p.issuer = rdn(30, "\x00a\x26\x3a\x00\x00") }, ""},
		{"odd BMPString", func(p *parts) { p.issuer = rdn(30, "a") }, "invalid BMPString"},
		{"surrogate in a BMPString", func(p *parts) { p.issuer = rdn(30, "\xd8\x3d\xde\x00") }, "invalid BMPString"},
		{"broken IA5String", func(p *parts) { p.issuer = rdn(22, "\xff") }, "invalid IA5String"},
		{"broken NumericString", func(p *parts) { p.issuer = rdn(18, "a") }, "invalid NumericString"},
		{"T61String", func(p *parts) { p.issuer = rdn(20, "ab") }, ""},
		{"broken INTEGER", func(p *parts) { p.issuer = name([]byte{2, 0}) }, "invalid ASN.1 integer"},
		{"broken BIT STRING", func(p *parts) { p.issuer = name([]byte{3, 0}) }, "invalid ASN.1 BIT STRING"},
		{"broken OBJECT IDENTIFIER", func(p *parts) { p.issuer = name([]byte{6, 0}) }, "invalid ASN.1 OBJECT IDENTIFIER"},
		{"broken BOOLEAN", func(p *parts) { p.issuer = name([]byte{1, 1, 2}) }, "invalid ASN.1 BOOLEAN"},
		{"broken time", func(p *parts) { p.issuer = name([]byte{23, 1, 2}) }, "malformed UTCTime"},
		{"no validity", func(p *parts) { p.validity = null }, "malformed validity"},
		{"broken UTCTime", func(p *parts) { p.validity = seq(tlv(23, []byte("7001")), null) }, "malformed UTCTime"},
		{"broken GeneralizedTime", func(p *parts) { p.validity = seq(tlv(24, []byte("7001")), null) }, "malformed GeneralizedTime"},
		{"another time", func(p *parts) { p.validity = seq(null, null) }, "unsupported time format"},
		{"no subject", func(p *parts) { p.subject = null }, "malformed issuer"},
		{"no spki", func(p *parts) { p.spki = null }, "malformed spki"},
		{"spki without algorithm", func(p *parts) { p.spki = seq(null) }, "malformed public key algorithm identifier"},
		{"spki without key", func(p *parts) { p.spki = seq(p.ai) }, "malformed subjectPublicKey"},
		{"broken issuerUniqueID", func(p *parts) { p.issuerID = []byte{0x81, 5} }, "malformed"},
		{"broken subjectUniqueID", func(p *parts) { p.issuerID = []byte{0x82, 5} }, "malformed"},
		{"broken extensions", func(p *parts) { p.extensions = tlv(0xa3, null) }, "malformed extensions"},
		{"extension is no SEQUENCE", func(p *parts) { p.extensions = ext(null) }, "malformed extension"},
		{"extension without OID", func(p *parts) { p.extensions = ext(seq(null)) }, "malformed extension OID field"},
		{"extension with broken critical", func(p *parts) { p.extensions = ext(seq(oid(1, 2, 3), []byte{1, 1, 2})) }, "malformed extension critical field"},
		{"extension without value", func(p *parts) { p.extensions = ext(seq(oid(1, 2, 3))) }, "malformed extension value field"},
		{"duplicate extension", func(p *parts) { e := extension(null, 1, 2, 3); p.extensions = ext(e, e) }, "duplicate extension"},
		{"no signature", func(p *parts) { p.signature = nil }, "malformed signature"},
		{"trailing data", func(p *parts) { p.all = append(p.der(), 0) }, "trailing data"},
	} {
		p := goodParts()
		c.damage(p)
		if err := o.add(c.name, p.der(), c.want); err != nil {
			return err
		}
	}
	return nil
}

// damagedExtensions have each error that an extension can have.
func damagedExtensions(o *parseOutput) error {
	for _, c := range []struct {
		name  string
		id    []int
		value []byte
		want  string
	}{
		{"key usage", []int{2, 5, 29, 15}, null, "invalid key usage"},
		{"basic constraints", []int{2, 5, 29, 19}, null, "invalid basic constraints"},
		{"basic constraints, BOOLEAN", []int{2, 5, 29, 19}, seq([]byte{1, 1, 2}), "invalid basic constraints"},
		{"basic constraints, large", []int{2, 5, 29, 19}, seq([]byte{1, 1, 0xff}, []byte{2, 9, 1, 0, 0, 0, 0, 0, 0, 0, 0}), "invalid basic constraints"},
		{"SAN", []int{2, 5, 29, 17}, null, "invalid subject alternative names"},
		{"SAN, name", []int{2, 5, 29, 17}, seq([]byte{0x82, 5}), "invalid subject alternative name"},
		{"SAN, email", []int{2, 5, 29, 17}, seq(tlv(0x81, []byte{0xff})), "rfc822Name is malformed"},
		{"SAN, DNS name", []int{2, 5, 29, 17}, seq(tlv(0x82, []byte{0xff})), "dNSName is malformed"},
		{"SAN, URI", []int{2, 5, 29, 17}, seq(tlv(0x86, []byte{0xff})), "uniformResourceIdentifier is malformed"},
		{"SAN, broken URI", []int{2, 5, 29, 17}, seq(tlv(0x86, []byte("http://a b"))), "cannot parse URI"},
		{"name constraints", []int{2, 5, 29, 30}, null, "invalid NameConstraints extension"},
		{"name constraints, empty", []int{2, 5, 29, 30}, seq(), "empty name constraints extension"},
		{"name constraints, subtree", []int{2, 5, 29, 30}, seq(tlv(0xa0, null)), "invalid NameConstraints extension"},
		{"name constraints, DNS name", []int{2, 5, 29, 30}, seq(tlv(0xa0, seq(tlv(0x82, []byte{0xff})))), "invalid constraint value"},
		{"name constraints, email", []int{2, 5, 29, 30}, seq(tlv(0xa0, seq(tlv(0x81, []byte{0xff})))), "invalid constraint value"},
		{"name constraints, URI", []int{2, 5, 29, 30}, seq(tlv(0xa0, seq(tlv(0x86, []byte{0xff})))), "invalid constraint value"},
		{"name constraints, IP length", []int{2, 5, 29, 30}, seq(tlv(0xa0, seq(tlv(0x87, []byte{1, 2})))), "value of length 2"},
		{"name constraints, IP mask", []int{2, 5, 29, 30}, seq(tlv(0xa0, seq(tlv(0x87, []byte{1, 2, 3, 4, 255, 0, 255, 0})))), "invalid mask"},
		{"CRL distribution points", []int{2, 5, 29, 31}, null, "invalid CRL distribution points"},
		{"CRL distribution points, point", []int{2, 5, 29, 31}, seq(null), "invalid CRL distribution point"},
		{"CRL distribution points, name", []int{2, 5, 29, 31}, seq(seq([]byte{0xa0, 5})), "invalid CRL distribution point"},
		{"CRL distribution points, full name", []int{2, 5, 29, 31}, seq(seq(tlv(0xa0, null))), "invalid CRL distribution point"},
		{"CRL distribution points, URI", []int{2, 5, 29, 31}, seq(seq(tlv(0xa0, tlv(0xa0, []byte{0x86, 5})))), "invalid CRL distribution point"},
		{"authority key identifier", []int{2, 5, 29, 35}, null, "invalid authority key identifier"},
		{"authority key identifier, ID", []int{2, 5, 29, 35}, seq([]byte{0x80, 5}), "invalid authority key identifier"},
		{"policy constraints", []int{2, 5, 29, 36}, null, "invalid policy constraints extension"},
		{"policy constraints, requireExplicitPolicy", []int{2, 5, 29, 36}, seq(tlv(0x80)), "invalid policy constraints extension"},
		{"policy constraints, large requireExplicitPolicy", []int{2, 5, 29, 36}, seq(tlv(0x80, []byte{1, 0, 0, 0, 0, 0, 0, 0, 0})), "invalid policy constraints extension"},
		{"policy constraints, inhibitPolicyMapping", []int{2, 5, 29, 36}, seq(tlv(0x81)), "invalid policy constraints extension"},
		{"extended key usages", []int{2, 5, 29, 37}, null, "invalid extended key usages"},
		{"extended key usages, usage", []int{2, 5, 29, 37}, seq(null), "invalid extended key usages"},
		{"subject key identifier", []int{2, 5, 29, 14}, null, "invalid subject key identifier"},
		{"certificate policies", []int{2, 5, 29, 32}, null, "invalid certificate policies"},
		{"certificate policies, policy", []int{2, 5, 29, 32}, seq(null), "invalid certificate policies"},
		{"certificate policies, OID", []int{2, 5, 29, 32}, seq(seq(null)), "invalid certificate policies"},
		{"certificate policies, twice", []int{2, 5, 29, 32}, seq(seq(oid(1, 2, 3)), seq(oid(1, 2, 3))), "invalid certificate policies"},
		{"policy mappings", []int{2, 5, 29, 33}, null, "invalid policy mappings extension"},
		{"policy mappings, mapping", []int{2, 5, 29, 33}, seq(seq(oid(1, 2, 3))), "invalid policy mappings extension"},
		{"inhibit any policy", []int{2, 5, 29, 54}, null, "invalid inhibit any policy extension"},
		{"authority info access", []int{1, 3, 6, 1, 5, 5, 7, 1, 1}, null, "invalid authority info access"},
		{"authority info access, description", []int{1, 3, 6, 1, 5, 5, 7, 1, 1}, seq(null), "invalid authority info access"},
		{"authority info access, method", []int{1, 3, 6, 1, 5, 5, 7, 1, 1}, seq(seq(null)), "invalid authority info access"},
		{"authority info access, location", []int{1, 3, 6, 1, 5, 5, 7, 1, 1}, seq(seq(oid(1, 2, 3), []byte{0x86, 5})), "invalid authority info access"},
	} {
		p := goodParts()
		p.extensions = tlv(0xa3, seq(extension(c.value, c.id...)))
		if err := o.add("extension "+c.name, p.der(), c.want); err != nil {
			return err
		}
	}
	return nil
}

// damagedKeys have each error that the public key of a certificate can have.
func damagedKeys(o *parseOutput) error {
	rsa, ec := oid(1, 2, 840, 113549, 1, 1, 1), oid(1, 2, 840, 10045, 2, 1)
	ed, x25519, dsa := oid(1, 3, 101, 112), oid(1, 3, 101, 110), oid(1, 2, 840, 10040, 4, 1)
	p256 := oid(1, 2, 840, 10045, 3, 1, 7)
	point, err := ecdsaKeyOf(elliptic.P256(), "parse").Public().(*ecdsa.PublicKey).Bytes()
	if err != nil {
		return err
	}
	point[len(point)-1] ^= 1
	one, minus := []byte{2, 1, 1}, []byte{2, 1, 0xff}
	params := seq([]byte{2, 1, 23}, []byte{2, 1, 11}, []byte{2, 1, 4})
	for _, c := range []struct {
		name string
		ai   []byte
		key  []byte
		want string
	}{
		{"RSA without NULL", seq(rsa), seq(one, one), "missing NULL"},
		{"RSA", seq(rsa, null), null, "invalid RSA public key"},
		{"RSA, modulus", seq(rsa, null), seq(null), "invalid RSA modulus"},
		{"RSA, exponent", seq(rsa, null), seq(one, null), "invalid RSA public exponent"},
		{"RSA, negative modulus", seq(rsa, null), seq(minus, one), "modulus is not a positive number"},
		{"RSA, negative exponent", seq(rsa, null), seq(one, minus), "exponent is not a positive number"},
		{"ECDSA, parameters", seq(ec, null), nil, "invalid ECDSA parameters"},
		{"ECDSA, curve", seq(ec, oid(1, 2, 3)), nil, "unsupported elliptic curve"},
		{"ECDSA, point", seq(ec, p256), point, "not on curve"},
		{"Ed25519, parameters", seq(ed, null), make([]byte, 32), "illegal parameters"},
		{"Ed25519, size", seq(ed), make([]byte, 31), "wrong Ed25519 public key size"},
		{"DSA", seq(dsa, params), one, ""},
		{"DSA, key", seq(dsa, params), null, "invalid DSA public key"},
		{"DSA, parameters", seq(dsa, null), one, "invalid DSA parameters"},
		{"DSA, negative", seq(dsa, params), minus, "zero or negative DSA parameter"},
		{"X25519", seq(x25519), make([]byte, 32), ""},
	} {
		p := goodParts()
		p.spki = seq(c.ai, tlv(3, []byte{0}, c.key))
		if err := o.add("key "+c.name, p.der(), c.want); err != nil {
			return err
		}
	}

	// The certificate of dsaSelfSignedCNX in verify_test.go: subject and issuer are X, the
	// key is a DSA key and the signature nothing.
	p := goodParts()
	p.version, p.issuer, p.subject = nil, name(tlv(19, []byte("X"))), name(tlv(19, []byte("X")))
	p.ai = seq(oid(2, 16, 840, 1, 101, 3, 4, 3, 2))
	p.outerAI = p.ai
	p.spki = seq(seq(dsa, params), tlv(3, []byte{0, 2, 1, 8}))
	return o.add("DSA self-signed X", p.der(), "")
}

// damagedLists have each error that a revocation list can have.
func damagedLists(o *parseOutput) error {
	ai := seq(oid(1, 3, 101, 112))
	now := tlv(23, []byte("700101000000Z"))
	issuer := name(tlv(19, []byte("a")))
	signature := tlv(3, make([]byte, 5))
	version := []byte{2, 1, 1}
	list := func(tbs ...[]byte) []byte { return seq(seq(tbs...), ai, signature) }
	extensions := func(contents ...[]byte) []byte { return tlv(0xa0, seq(contents...)) }
	revoked := func(entry ...[]byte) []byte { return list(version, ai, issuer, now, now, seq(entry...)) }
	serial := []byte{2, 1, 7}
	for _, c := range []struct {
		name string
		der  []byte
		want string
	}{
		{"good", list(version, ai, issuer, now, now, extensions(extension([]byte{2, 1, 3}, 2, 5, 29, 20))), ""},
		{"no list", []byte{2, 1, 1}, "malformed crl"},
		{"cut off", []byte{0x30, 3, 0x30}, "malformed crl"},
		{"no tbs", seq(null), "malformed tbs crl"},
		{"no version", list(ai, issuer, now), "unsupported crl version"},
		{"large version", list(tlv(2, []byte{1, 0, 0, 0, 0, 0, 0, 0, 0}), ai), "malformed crl"},
		{"version 1", list([]byte{2, 1, 0}, ai), "unsupported crl version: 0"},
		{"no algorithm", list(version, null), "malformed signature algorithm identifier"},
		{"no outer algorithm", seq(seq(version, ai), null), "malformed algorithm identifier"},
		{"other outer algorithm", seq(seq(version, ai), seq(oid(1, 2, 3))), "don't match"},
		{"no signature", seq(seq(version, ai), ai), "malformed signature"},
		{"no issuer", list(version, ai), "malformed issuer"},
		{"no time", list(version, ai, issuer, null), "unsupported time format"},
		{"broken next time", list(version, ai, issuer, now, tlv(23)), "malformed UTCTime"},
		{"broken revoked list", list(version, ai, issuer, now, now, []byte{0x30, 5}), "malformed"},
		{"entry is no SEQUENCE", revoked(null), "malformed crl"},
		{"entry without serial number", revoked(seq(null)), "malformed serial number"},
		{"entry without time", revoked(seq(serial, null)), "unsupported time format"},
		{"entry with broken extensions", revoked(seq(serial, now, []byte{0x30, 5})), "malformed"},
		{"entry with broken extension", revoked(seq(serial, now, seq(null))), "malformed extension"},
		{"entry with broken reason", revoked(seq(serial, now, seq(extension(null, 2, 5, 29, 21)))), "malformed reasonCode extension"},
		{"broken extensions", list(version, ai, issuer, now, now, tlv(0xa0, null)), "malformed extensions"},
		{"extension is no SEQUENCE", list(version, ai, issuer, now, now, extensions(null)), "malformed extension"},
		{"broken number", list(version, ai, issuer, now, now, extensions(extension(null, 2, 5, 29, 20))), "malformed crl number"},
		{"broken key identifier", list(version, ai, issuer, now, now, extensions(extension(null, 2, 5, 29, 35))), "invalid authority key identifier"},
	} {
		if err := o.add("crl "+c.name, c.der, c.want); err != nil {
			return err
		}
	}
	return nil
}
