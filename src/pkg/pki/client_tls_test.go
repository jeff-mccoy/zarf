// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2021-Present The Zarf Authors

package pki_test

import (
	"crypto/tls"
	"crypto/x509"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/zarf-dev/zarf/src/pkg/pki"
)

func TestTransportWithClientTLS(t *testing.T) {
	serverPKI, clientPKI, err := pki.GenerateMTLSCerts("test-ca", []string{"localhost"}, "localhost", "client")
	require.NoError(t, err)
	serverCert, err := tls.X509KeyPair(serverPKI.Cert, serverPKI.Key)
	require.NoError(t, err)
	roots := x509.NewCertPool()
	require.True(t, roots.AppendCertsFromPEM(serverPKI.CA))
	identity := pki.GeneratedPKI{Cert: clientPKI.Cert, Key: clientPKI.Key}
	trust := pki.GeneratedPKI{CA: clientPKI.CA}

	for _, tt := range []struct {
		name       string
		material   pki.GeneratedPKI
		clientAuth tls.ClientAuthType
		trusted    bool
		wantErr    bool
	}{
		{name: "mTLS with private CA", material: clientPKI, clientAuth: tls.RequireAndVerifyClientCert},
		{name: "mTLS with existing trust", material: identity, clientAuth: tls.RequireAndVerifyClientCert, trusted: true},
		{name: "private CA without client authentication", material: trust},
		{name: "existing trust without certificate flags", trusted: true},
		{name: "missing client identity", material: trust, clientAuth: tls.RequireAndVerifyClientCert, wantErr: true},
		{name: "untrusted server", material: identity, clientAuth: tls.RequireAndVerifyClientCert, wantErr: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				_, err := io.WriteString(w, "authenticated")
				assert.NoError(t, err)
			}))
			server.TLS = &tls.Config{Certificates: []tls.Certificate{serverCert}, ClientCAs: roots, ClientAuth: tt.clientAuth, MinVersion: tls.VersionTLS12}
			server.StartTLS()
			t.Cleanup(server.Close)
			var base *http.Transport
			if tt.trusted {
				base = &http.Transport{TLSClientConfig: &tls.Config{RootCAs: roots}}
			}
			transport, err := pki.TransportWithClientTLS(base, tt.material)
			require.NoError(t, err)
			t.Cleanup(transport.CloseIdleConnections)
			resp, err := (&http.Client{Transport: transport}).Get(server.URL)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			defer func() { require.NoError(t, resp.Body.Close()) }()
			body, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			require.Equal(t, "authenticated", string(body))
		})
	}
}

func TestTransportWithClientTLSInvalidConfiguration(t *testing.T) {
	invalidPEM := []byte("not a certificate")
	for _, material := range []pki.GeneratedPKI{
		{Cert: invalidPEM},
		{Key: invalidPEM},
		{CA: invalidPEM},
		{CA: []byte{}},
		{Cert: invalidPEM, Key: invalidPEM},
	} {
		_, err := pki.TransportWithClientTLS(nil, material)
		require.Error(t, err)
	}
}
