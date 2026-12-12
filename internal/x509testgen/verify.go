// Copyright 2017 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// From Go 1.27.3, src/crypto/x509/verify_test.go.

package main

import (
	"crypto/x509"
	"encoding/asn1"
	"fmt"
	"math/big"
)

const (
	leaf = iota
	intermediate
)

type trustGraphEdge struct {
	Issuer         string
	Subject        string
	Type           int
	MutateTemplate func(*x509.Certificate)
}

type rootDescription struct {
	Subject        string
	MutateTemplate func(*x509.Certificate)
	Refuses        string // the constraint of the root refuses a chain with this name
}

type trustGraphDescription struct {
	Roots []rootDescription
	Leaf  string
	Graph []trustGraphEdge
}

// pathBuildingChains makes the chains of TestPathBuilding.
func pathBuildingChains(o *output) error {
	tests := []struct {
		name           string
		graph          trustGraphDescription
		expectedChains []string
		expectedErr    string
	}{
		{
			// Build the following graph from RFC 4158, figure 7 (note that in this graph edges represent
			// certificates where the parent is the issuer and the child is the subject.) For the certificate
			// C->B, use an unsupported x509.ExtKeyUsage (in this case x509.ExtKeyUsageCodeSigning) which invalidates
			// the path Trust Anchor -> C -> B -> EE. The remaining valid paths should be:
			//   * Trust Anchor -> A -> B -> EE
			//   * Trust Anchor -> C -> A -> B -> EE
			//
			//     +---------+
			//     |  Trust  |
			//     | Anchor  |
			//     +---------+
			//      |       |
			//      v       v
			//   +---+    +---+
			//   | A |<-->| C |
			//   +---+    +---+
			//    |         |
			//    |  +---+  |
			//    +->| B |<-+
			//       +---+
			//         |
			//         v
			//       +----+
			//       | EE |
			//       +----+
			name: "bad EKU",
			graph: trustGraphDescription{
				Roots: []rootDescription{{Subject: "root"}},
				Leaf:  "leaf",
				Graph: []trustGraphEdge{
					{
						Issuer:  "root",
						Subject: "inter a",
						Type:    intermediate,
					},
					{
						Issuer:  "root",
						Subject: "inter c",
						Type:    intermediate,
					},
					{
						Issuer:  "inter c",
						Subject: "inter a",
						Type:    intermediate,
					},
					{
						Issuer:  "inter a",
						Subject: "inter c",
						Type:    intermediate,
					},
					{
						Issuer:  "inter c",
						Subject: "inter b",
						Type:    intermediate,
						MutateTemplate: func(t *x509.Certificate) {
							t.ExtKeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageCodeSigning}
						},
					},
					{
						Issuer:  "inter a",
						Subject: "inter b",
						Type:    intermediate,
					},
					{
						Issuer:  "inter b",
						Subject: "leaf",
						Type:    leaf,
					},
				},
			},
			expectedChains: []string{
				"CN=leaf -> CN=inter b -> CN=inter a -> CN=inter c -> CN=root",
				"CN=leaf -> CN=inter b -> CN=inter a -> CN=root",
			},
		},
		{
			// Build the following graph from RFC 4158, figure 7 (note that in this graph edges represent
			// certificates where the parent is the issuer and the child is the subject.) For the certificate
			// C->B, use a unconstrained SAN which invalidates the path Trust Anchor -> C -> B -> EE. The
			// remaining valid paths should be:
			//   * Trust Anchor -> A -> B -> EE
			//   * Trust Anchor -> C -> A -> B -> EE
			//
			//     +---------+
			//     |  Trust  |
			//     | Anchor  |
			//     +---------+
			//      |       |
			//      v       v
			//   +---+    +---+
			//   | A |<-->| C |
			//   +---+    +---+
			//    |         |
			//    |  +---+  |
			//    +->| B |<-+
			//       +---+
			//         |
			//         v
			//       +----+
			//       | EE |
			//       +----+
			name: "bad EKU",
			graph: trustGraphDescription{
				Roots: []rootDescription{{Subject: "root"}},
				Leaf:  "leaf",
				Graph: []trustGraphEdge{
					{
						Issuer:  "root",
						Subject: "inter a",
						Type:    intermediate,
					},
					{
						Issuer:  "root",
						Subject: "inter c",
						Type:    intermediate,
					},
					{
						Issuer:  "inter c",
						Subject: "inter a",
						Type:    intermediate,
					},
					{
						Issuer:  "inter a",
						Subject: "inter c",
						Type:    intermediate,
					},
					{
						Issuer:  "inter c",
						Subject: "inter b",
						Type:    intermediate,
						MutateTemplate: func(t *x509.Certificate) {
							t.PermittedDNSDomains = []string{"good"}
							t.DNSNames = []string{"bad"}
						},
					},
					{
						Issuer:  "inter a",
						Subject: "inter b",
						Type:    intermediate,
					},
					{
						Issuer:  "inter b",
						Subject: "leaf",
						Type:    leaf,
					},
				},
			},
			expectedChains: []string{
				"CN=leaf -> CN=inter b -> CN=inter a -> CN=inter c -> CN=root",
				"CN=leaf -> CN=inter b -> CN=inter a -> CN=root",
			},
		},
		{
			// Build the following graph, we should find both paths:
			//   * Trust Anchor -> A -> C -> EE
			//   * Trust Anchor -> A -> B -> C -> EE
			//
			//	       +---------+
			//	       |  Trust  |
			//	       | Anchor  |
			//	       +---------+
			//	            |
			//	            v
			//	          +---+
			//	          | A |
			//	          +---+
			//	           | |
			//	           | +----+
			//	           |      v
			//	           |    +---+
			//	           |    | B |
			//	           |    +---+
			//	           |      |
			//	           |  +---v
			//	           v  v
			//            +---+
			//            | C |
			//            +---+
			//              |
			//              v
			//            +----+
			//            | EE |
			//            +----+
			name: "all paths",
			graph: trustGraphDescription{
				Roots: []rootDescription{{Subject: "root"}},
				Leaf:  "leaf",
				Graph: []trustGraphEdge{
					{
						Issuer:  "root",
						Subject: "inter a",
						Type:    intermediate,
					},
					{
						Issuer:  "inter a",
						Subject: "inter b",
						Type:    intermediate,
					},
					{
						Issuer:  "inter a",
						Subject: "inter c",
						Type:    intermediate,
					},
					{
						Issuer:  "inter b",
						Subject: "inter c",
						Type:    intermediate,
					},
					{
						Issuer:  "inter c",
						Subject: "leaf",
						Type:    leaf,
					},
				},
			},
			expectedChains: []string{
				"CN=leaf -> CN=inter c -> CN=inter a -> CN=root",
				"CN=leaf -> CN=inter c -> CN=inter b -> CN=inter a -> CN=root",
			},
		},
		{
			// Build the following graph, which contains a cross-signature loop
			// (A and C cross sign each other). Paths that include the A -> C -> A
			// (and vice versa) loop should be ignored, resulting in the paths:
			//   * Trust Anchor -> A -> B -> EE
			//   * Trust Anchor -> C -> B -> EE
			//   * Trust Anchor -> A -> C -> B -> EE
			//   * Trust Anchor -> C -> A -> B -> EE
			//
			//     +---------+
			//     |  Trust  |
			//     | Anchor  |
			//     +---------+
			//      |       |
			//      v       v
			//   +---+    +---+
			//   | A |<-->| C |
			//   +---+    +---+
			//    |         |
			//    |  +---+  |
			//    +->| B |<-+
			//       +---+
			//         |
			//         v
			//       +----+
			//       | EE |
			//       +----+
			name: "ignore cross-sig loops",
			graph: trustGraphDescription{
				Roots: []rootDescription{{Subject: "root"}},
				Leaf:  "leaf",
				Graph: []trustGraphEdge{
					{
						Issuer:  "root",
						Subject: "inter a",
						Type:    intermediate,
					},
					{
						Issuer:  "root",
						Subject: "inter c",
						Type:    intermediate,
					},
					{
						Issuer:  "inter c",
						Subject: "inter a",
						Type:    intermediate,
					},
					{
						Issuer:  "inter a",
						Subject: "inter c",
						Type:    intermediate,
					},
					{
						Issuer:  "inter c",
						Subject: "inter b",
						Type:    intermediate,
					},
					{
						Issuer:  "inter a",
						Subject: "inter b",
						Type:    intermediate,
					},
					{
						Issuer:  "inter b",
						Subject: "leaf",
						Type:    leaf,
					},
				},
			},
			expectedChains: []string{
				"CN=leaf -> CN=inter b -> CN=inter a -> CN=inter c -> CN=root",
				"CN=leaf -> CN=inter b -> CN=inter a -> CN=root",
				"CN=leaf -> CN=inter b -> CN=inter c -> CN=inter a -> CN=root",
				"CN=leaf -> CN=inter b -> CN=inter c -> CN=root",
			},
		},
		{
			// Build a simple two node graph, where the leaf is directly issued from
			// the root and both certificates have matching subject and public key, but
			// the leaf has SANs.
			name: "leaf with same subject, key, as parent but with SAN",
			graph: trustGraphDescription{
				Roots: []rootDescription{{Subject: "root"}},
				Leaf:  "root",
				Graph: []trustGraphEdge{
					{
						Issuer:  "root",
						Subject: "root",
						Type:    leaf,
						MutateTemplate: func(c *x509.Certificate) {
							c.DNSNames = []string{"localhost"}
						},
					},
				},
			},
			expectedChains: []string{
				"CN=root -> CN=root",
			},
		},
		{
			// Build a basic graph with two paths from leaf to root, but the path passing
			// through C should be ignored, because it has invalid EKU nesting.
			name: "ignore invalid EKU path",
			graph: trustGraphDescription{
				Roots: []rootDescription{{Subject: "root"}},
				Leaf:  "leaf",
				Graph: []trustGraphEdge{
					{
						Issuer:  "root",
						Subject: "inter a",
						Type:    intermediate,
					},
					{
						Issuer:  "root",
						Subject: "inter c",
						Type:    intermediate,
					},
					{
						Issuer:  "inter c",
						Subject: "inter b",
						Type:    intermediate,
						MutateTemplate: func(t *x509.Certificate) {
							t.ExtKeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageCodeSigning}
						},
					},
					{
						Issuer:  "inter a",
						Subject: "inter b",
						Type:    intermediate,
						MutateTemplate: func(t *x509.Certificate) {
							t.ExtKeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}
						},
					},
					{
						Issuer:  "inter b",
						Subject: "leaf",
						Type:    leaf,
						MutateTemplate: func(t *x509.Certificate) {
							t.ExtKeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}
						},
					},
				},
			},
			expectedChains: []string{
				"CN=leaf -> CN=inter b -> CN=inter a -> CN=root",
			},
		},
		{
			// A name constraint on the root should apply to any names that appear
			// on the intermediate, meaning there is no valid chain.
			name: "constrained root, invalid intermediate",
			graph: trustGraphDescription{
				Roots: []rootDescription{
					{
						Subject: "root",
						MutateTemplate: func(t *x509.Certificate) {
							t.PermittedDNSDomains = []string{"example.com"}
						},
					},
				},
				Leaf: "leaf",
				Graph: []trustGraphEdge{
					{
						Issuer:  "root",
						Subject: "inter",
						Type:    intermediate,
						MutateTemplate: func(t *x509.Certificate) {
							t.DNSNames = []string{"beep.com"}
						},
					},
					{
						Issuer:  "inter",
						Subject: "leaf",
						Type:    leaf,
						MutateTemplate: func(t *x509.Certificate) {
							t.DNSNames = []string{"www.example.com"}
						},
					},
				},
			},
			expectedErr: "x509: a root or intermediate certificate is not authorized to sign for this name: DNS name \"beep.com\" is not permitted by any constraint",
		},
		{
			// A name constraint on the intermediate does not apply to the intermediate
			// itself, so this is a valid chain.
			name: "constrained intermediate, non-matching SAN",
			graph: trustGraphDescription{
				Roots: []rootDescription{{Subject: "root"}},
				Leaf:  "leaf",
				Graph: []trustGraphEdge{
					{
						Issuer:  "root",
						Subject: "inter",
						Type:    intermediate,
						MutateTemplate: func(t *x509.Certificate) {
							t.DNSNames = []string{"beep.com"}
							t.PermittedDNSDomains = []string{"example.com"}
						},
					},
					{
						Issuer:  "inter",
						Subject: "leaf",
						Type:    leaf,
						MutateTemplate: func(t *x509.Certificate) {
							t.DNSNames = []string{"www.example.com"}
						},
					},
				},
			},
			expectedChains: []string{"CN=leaf -> CN=inter -> CN=root"},
		},
		{
			// A code constraint on the root, applying to one of two intermediates in the graph, should
			// result in only one valid chain.
			name: "code constrained root, two paths, one valid",
			graph: trustGraphDescription{
				Roots: []rootDescription{{Subject: "root", Refuses: "inter a"}},
				Leaf:  "leaf",
				Graph: []trustGraphEdge{
					{
						Issuer:  "root",
						Subject: "inter a",
						Type:    intermediate,
					},
					{
						Issuer:  "root",
						Subject: "inter b",
						Type:    intermediate,
					},
					{
						Issuer:  "inter a",
						Subject: "inter c",
						Type:    intermediate,
					},
					{
						Issuer:  "inter b",
						Subject: "inter c",
						Type:    intermediate,
					},
					{
						Issuer:  "inter c",
						Subject: "leaf",
						Type:    leaf,
					},
				},
			},
			expectedChains: []string{"CN=leaf -> CN=inter c -> CN=inter b -> CN=root"},
		},
		{
			// A code constraint on the root, applying to the only path, should result in an error.
			name: "code constrained root, one invalid path",
			graph: trustGraphDescription{
				Roots: []rootDescription{{Subject: "root", Refuses: "leaf"}},
				Leaf:  "leaf",
				Graph: []trustGraphEdge{
					{
						Issuer:  "root",
						Subject: "inter",
						Type:    intermediate,
					},
					{
						Issuer:  "inter",
						Subject: "leaf",
						Type:    leaf,
					},
				},
			},
			expectedErr: "x509: certificate signed by unknown authority (possibly because of \"bad\" while trying to verify candidate authority certificate \"root\")",
		},
	}

	for _, tc := range tests {
		c := &chainCase{Test: "TestPathBuilding", Name: tc.name, wantPart: tc.expectedErr, wantChains: tc.expectedChains}
		certs := map[string]*x509.Certificate{}
		for _, r := range tc.graph.Roots {
			template := caTemplate(r.Subject)
			if r.MutateTemplate != nil {
				r.MutateTemplate(template)
			}
			root, err := makeCert(template, keyOf(r.Subject), nil, nil)
			if err != nil {
				return err
			}
			c.Refuses = r.Refuses
			c.roots = append(c.roots, root)
			certs[r.Subject] = root
		}
		for _, e := range tc.graph.Graph {
			template := caTemplate(e.Subject)
			if e.Type == leaf {
				template = leafTemplate(e.Subject)
			}
			if e.MutateTemplate != nil {
				e.MutateTemplate(template)
			}
			cert, err := makeCert(template, keyOf(e.Subject), certs[e.Issuer], keyOf(e.Issuer))
			if err != nil {
				return err
			}
			certs[e.Subject] = cert
			if e.Subject == tc.graph.Leaf {
				c.leaf = cert
			} else {
				c.intermediates = append(c.intermediates, cert)
			}
		}
		if err := o.add(c); err != nil {
			return err
		}
	}
	return nil
}

// ekuChains makes the chains of TestEKUEnforcement and TestVerifyEKURootAsLeaf.
func ekuChains(o *output) error {
	type ekuDescs struct {
		EKUs    []x509.ExtKeyUsage
		Unknown []asn1.ObjectIdentifier
	}
	tests := []struct {
		name       string
		root       ekuDescs
		inters     []ekuDescs
		leaf       ekuDescs
		verifyEKUs []x509.ExtKeyUsage
		err        string
	}{
		{
			name:       "valid, full chain",
			root:       ekuDescs{EKUs: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}},
			inters:     []ekuDescs{{EKUs: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}},
			leaf:       ekuDescs{EKUs: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}},
			verifyEKUs: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		},
		{
			name:       "valid, only leaf has EKU",
			root:       ekuDescs{},
			inters:     []ekuDescs{{}},
			leaf:       ekuDescs{EKUs: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}},
			verifyEKUs: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		},
		{
			name:       "invalid, serverAuth not nested",
			root:       ekuDescs{EKUs: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}},
			inters:     []ekuDescs{{EKUs: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth}}},
			leaf:       ekuDescs{EKUs: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth}},
			verifyEKUs: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
			err:        "x509: certificate specifies an incompatible key usage",
		},
		{
			name:       "valid, two EKUs, one path",
			root:       ekuDescs{EKUs: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}},
			inters:     []ekuDescs{{EKUs: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth}}},
			leaf:       ekuDescs{EKUs: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth}},
			verifyEKUs: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth},
		},
		{
			name: "invalid, ladder",
			root: ekuDescs{EKUs: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}},
			inters: []ekuDescs{
				{EKUs: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth}},
				{EKUs: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}},
				{EKUs: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth}},
				{EKUs: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}},
			},
			leaf:       ekuDescs{EKUs: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}},
			verifyEKUs: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth},
			err:        "x509: certificate specifies an incompatible key usage",
		},
		{
			name:       "valid, intermediate has no EKU",
			root:       ekuDescs{EKUs: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}},
			inters:     []ekuDescs{{}},
			leaf:       ekuDescs{EKUs: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}},
			verifyEKUs: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		},
		{
			name:       "invalid, intermediate has no EKU and no nested path",
			root:       ekuDescs{EKUs: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}},
			inters:     []ekuDescs{{}},
			leaf:       ekuDescs{EKUs: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}},
			verifyEKUs: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth},
			err:        "x509: certificate specifies an incompatible key usage",
		},
		{
			name:       "invalid, intermediate has unknown EKU",
			root:       ekuDescs{EKUs: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}},
			inters:     []ekuDescs{{Unknown: []asn1.ObjectIdentifier{{1, 2, 3}}}},
			leaf:       ekuDescs{EKUs: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}},
			verifyEKUs: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
			err:        "x509: certificate specifies an incompatible key usage",
		},
	}

	for _, tc := range tests {
		c := &chainCase{Test: "TestEKUEnforcement", Name: tc.name, usages: tc.verifyEKUs, wantPart: tc.err}
		template := caTemplate("root")
		template.ExtKeyUsage, template.UnknownExtKeyUsage = tc.root.EKUs, tc.root.Unknown
		parent, err := makeCert(template, keyOf("eku"), nil, nil)
		if err != nil {
			return err
		}
		c.roots = append(c.roots, parent)
		for i, inter := range tc.inters {
			template := caTemplate(fmt.Sprintf("inter %d", i))
			template.ExtKeyUsage, template.UnknownExtKeyUsage = inter.EKUs, inter.Unknown
			if parent, err = makeCert(template, keyOf("eku"), parent, keyOf("eku")); err != nil {
				return err
			}
			c.intermediates = append(c.intermediates, parent)
		}
		template = caTemplate("leaf")
		template.ExtKeyUsage, template.UnknownExtKeyUsage = tc.leaf.EKUs, tc.leaf.Unknown
		if c.leaf, err = makeCert(template, keyOf("eku"), parent, keyOf("eku")); err != nil {
			return err
		}
		if err := o.add(c); err != nil {
			return err
		}
	}

	server, client, anyUsage := []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}, []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}, []x509.ExtKeyUsage{x509.ExtKeyUsageAny}
	for _, tc := range []struct {
		rootEKUs   []x509.ExtKeyUsage
		verifyEKUs []x509.ExtKeyUsage
		err        string
	}{
		{verifyEKUs: server},
		{rootEKUs: server},
		{rootEKUs: server, verifyEKUs: server},
		{rootEKUs: server, verifyEKUs: anyUsage},
		{rootEKUs: anyUsage, verifyEKUs: server},
		{rootEKUs: client, verifyEKUs: server, err: "incompatible key usage"},
	} {
		template := leafTemplate("root")
		template.ExtKeyUsage = tc.rootEKUs
		root, err := makeCert(template, keyOf("eku"), nil, nil)
		if err != nil {
			return err
		}
		name := fmt.Sprintf("root EKUs %d, verify EKUs %d", tc.rootEKUs, tc.verifyEKUs)
		if err := o.add(&chainCase{Test: "TestVerifyEKURootAsLeaf", Name: name, usages: tc.verifyEKUs, wantPart: tc.err,
			roots: []*x509.Certificate{root}, leaf: root}); err != nil {
			return err
		}
	}
	return nil
}

// pathologicalChains makes the chains of TestPathologicalChains. Go's test has 100
// intermediates in each; these are enough for more than 100 signatures in the last case,
// which is the only one of the four that reaches the limit.
func pathologicalChains(o *output) error {
	// Test four pathological cases, where the intermediates in the chain have
	// the same/different subjects and the same/different keys.
	for _, test := range []struct {
		sameSubject bool
		sameKey     bool
		wantErr     string
	}{
		{sameSubject: false, sameKey: false, wantErr: "unknown authority"},
		{sameSubject: true, sameKey: false, wantErr: "unknown authority"},
		{sameSubject: false, sameKey: true, wantErr: "unknown authority"},
		{sameSubject: true, sameKey: true, wantErr: "limit reached"},
	} {
		c := &chainCase{Test: "TestPathologicalChains", Name: fmt.Sprintf("sameSubject=%t,sameKey=%t", test.sameSubject, test.sameKey), wantPart: test.wantErr}
		var parent *x509.Certificate
		var parentKey = keyOf("none")
		for i := range 6 {
			name, key := "Intermediate CA", "one"
			if !test.sameSubject {
				name += fmt.Sprintf(" #%d", i)
			}
			if !test.sameKey {
				key = fmt.Sprintf("key %d", i)
			}
			template := caTemplate(name)
			template.SerialNumber = big.NewInt(int64(i + 1))
			template.DNSNames = []string{fmt.Sprintf("san%d", i)}
			template.ExtKeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}
			cert, err := makeCert(template, keyOf(key), parent, parentKey)
			if err != nil {
				return err
			}
			parent, parentKey = cert, keyOf(key)
			c.intermediates = append(c.intermediates, cert)
		}
		var err error
		if c.leaf, err = makeCert(leafTemplate("Leaf"), keyOf("leaf"), parent, parentKey); err != nil {
			return err
		}
		if err := o.add(c); err != nil {
			return err
		}
	}
	return nil
}
