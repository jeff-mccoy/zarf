// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2021-Present The Zarf Authors

package pki

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net/http"
)

// TransportWithClientTLS clones base and adds trust roots and a client identity.
// A nil base uses http.DefaultTransport. CA is optional. Cert and Key must be
// provided together. A nil field omits that input. The updated settings apply
// to every TLS handshake made by the returned transport.
func TransportWithClientTLS(base *http.Transport, material GeneratedPKI) (*http.Transport, error) {
	if (material.Cert == nil) != (material.Key == nil) {
		return nil, fmt.Errorf("client certificate and private key must be provided together")
	}
	if base == nil {
		var ok bool
		base, ok = http.DefaultTransport.(*http.Transport)
		if !ok {
			return nil, fmt.Errorf("default HTTP transport is not an http.Transport")
		}
	}
	hasTLSMaterial := material.CA != nil || material.Cert != nil
	if hasTLSMaterial && (base.DialTLSContext != nil || base.DialTLS != nil) { //nolint:staticcheck // A legacy TLS dialer also bypasses TLSClientConfig.
		return nil, fmt.Errorf("client TLS material cannot be combined with a custom TLS dialer")
	}
	transport := base.Clone()
	if transport.TLSClientConfig == nil {
		transport.TLSClientConfig = &tls.Config{}
	}
	if hasTLSMaterial {
		// Session resumption can carry TLS state from a handshake under the base policy.
		transport.TLSClientConfig.ClientSessionCache = nil
	}
	if material.CA != nil {
		roots := transport.TLSClientConfig.RootCAs
		if roots == nil {
			var err error
			roots, err = x509.SystemCertPool()
			if err != nil || roots == nil {
				roots = x509.NewCertPool()
			}
		} else {
			roots = roots.Clone()
		}
		if !roots.AppendCertsFromPEM(material.CA) {
			return nil, fmt.Errorf("CA bundle contains no valid certificates")
		}
		transport.TLSClientConfig.RootCAs = roots
	}
	if material.Cert != nil {
		cert, err := tls.X509KeyPair(material.Cert, material.Key)
		if err != nil {
			return nil, fmt.Errorf("unable to load client certificate and private key: %w", err)
		}
		transport.TLSClientConfig.Certificates = []tls.Certificate{cert}
		transport.TLSClientConfig.GetClientCertificate = nil
	}
	return transport, nil
}
