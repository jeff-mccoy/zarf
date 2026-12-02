// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2021-Present The Zarf Authors

package zoci

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/zarf-dev/zarf/src/pkg/oci"
	"github.com/zarf-dev/zarf/src/pkg/pki"
	"github.com/zarf-dev/zarf/src/types"
	"oras.land/oras-go/v2/content"
	"oras.land/oras-go/v2/registry/remote/auth"
)

func TestNewRemoteTransportNegotiation(t *testing.T) {
	tests := []struct {
		name        string
		newServer   func(http.Handler) *httptest.Server
		remoteOpts  types.RemoteOptions
		expectError bool
		expectHTTP  bool
	}{
		{
			name:      "uses HTTP for a plaintext registry",
			newServer: httptest.NewServer,
			remoteOpts: types.RemoteOptions{
				PlainHTTP: true,
			},
			expectHTTP: true,
		},
		{
			name:      "retains HTTPS for a self-signed registry when TLS verification is skipped",
			newServer: httptest.NewTLSServer,
			remoteOpts: types.RemoteOptions{
				PlainHTTP:             true,
				InsecureSkipTLSVerify: true,
			},
		},
		{
			name:      "rejects an untrusted HTTPS registry instead of downgrading",
			newServer: httptest.NewTLSServer,
			remoteOpts: types.RemoteOptions{
				PlainHTTP: true,
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := tt.newServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusNoContent)
			}))
			t.Cleanup(server.Close)

			remote, err := NewRemote(context.Background(), "oci://"+strings.TrimPrefix(strings.TrimPrefix(server.URL, "https://"), "http://")+"/test:latest", oci.PlatformForArch("amd64"), RemoteClientOptions{
				RemoteOptions: tt.remoteOpts,
			})
			if tt.expectError {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
			require.Equal(t, tt.expectHTTP, remote.Repo().PlainHTTP)
		})
	}
}

func TestNewRemoteUsesCustomTransportForNegotiation(t *testing.T) {
	newServer := func(t *testing.T) *httptest.Server {
		t.Helper()
		server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		}))
		t.Cleanup(server.Close)
		return server
	}

	t.Run("trusted TLS configuration", func(t *testing.T) {
		server := newServer(t)
		transport, ok := server.Client().Transport.(*http.Transport)
		require.True(t, ok)

		remote, err := NewRemote(context.Background(), "oci://"+strings.TrimPrefix(server.URL, "https://")+"/test:latest", oci.PlatformForArch("amd64"), RemoteClientOptions{
			Transport: transport,
			RemoteOptions: types.RemoteOptions{
				PlainHTTP: true,
			},
		})
		require.NoError(t, err)
		require.False(t, remote.Repo().PlainHTTP)
	})

	t.Run("insecure TLS option", func(t *testing.T) {
		server := newServer(t)
		defaultTransport, ok := http.DefaultTransport.(*http.Transport)
		require.True(t, ok)
		transport := defaultTransport.Clone()

		remote, err := NewRemote(context.Background(), "oci://"+strings.TrimPrefix(server.URL, "https://")+"/test:latest", oci.PlatformForArch("amd64"), RemoteClientOptions{
			Transport: transport,
			RemoteOptions: types.RemoteOptions{
				PlainHTTP:             true,
				InsecureSkipTLSVerify: true,
			},
		})
		require.NoError(t, err)
		require.False(t, remote.Repo().PlainHTTP)
	})
}

func TestNewRemoteScopesRegistryTLSToRegistryOrigin(t *testing.T) {
	serverPKI, clientPKI, err := pki.GenerateMTLSCerts("registry", []string{"localhost"}, "localhost", "package-client")
	require.NoError(t, err)
	registryCert, err := tls.X509KeyPair(serverPKI.Cert, serverPKI.Key)
	require.NoError(t, err)
	clientCAs := x509.NewCertPool()
	require.True(t, clientCAs.AppendCertsFromPEM(clientPKI.CA))

	const blob = "package layer"
	desc := content.NewDescriptorFromBytes("application/octet-stream", []byte(blob))
	t.Run("explicit TLS requires HTTPS", func(t *testing.T) {
		registry := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, err := io.WriteString(w, blob)
			assert.NoError(t, err)
		}))
		t.Cleanup(registry.Close)
		remote, err := NewRemote(t.Context(), strings.TrimPrefix(registry.URL, "http://")+"/test:latest", oci.PlatformForArch("amd64"), RemoteClientOptions{
			RemoteOptions:  types.RemoteOptions{PlainHTTP: true},
			RegistryTLS:    &clientPKI,
			CredentialFunc: auth.StaticCredential("", auth.EmptyCredential),
		})
		require.NoError(t, err)
		_, err = content.FetchAll(t.Context(), remote.Repo(), desc)
		require.ErrorIs(t, err, http.ErrSchemeMismatch)
	})

	t.Run("registry TLS rejects HTTPS proxies", func(t *testing.T) {
		remote, err := NewRemote(t.Context(), "registry.example/test:latest", oci.PlatformForArch("amd64"), RemoteClientOptions{
			Transport:      &http.Transport{Proxy: http.ProxyURL(&url.URL{Scheme: "https", Host: "127.0.0.1:1"})},
			RegistryTLS:    &clientPKI,
			CredentialFunc: auth.StaticCredential("", auth.EmptyCredential),
		})
		require.NoError(t, err)
		_, err = content.FetchAll(t.Context(), remote.Repo(), desc)
		require.ErrorContains(t, err, "require a direct connection or a proxy without TLS")
	})

	for _, tt := range []struct {
		name                 string
		storagePlainHTTP     bool
		storageTrustedByBase bool
	}{
		{name: "redirect uses base trust and client identity policy", storageTrustedByBase: true},
		{name: "redirect cannot use the registry CA"},
		{name: "redirect to plaintext storage is blocked", storagePlainHTTP: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var storageRequests atomic.Int32
			storage := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				storageRequests.Add(1)
				if r.TLS != nil {
					assert.Empty(t, r.TLS.PeerCertificates)
				}
				_, err := io.WriteString(w, blob)
				assert.NoError(t, err)
			}))
			if tt.storagePlainHTTP {
				storage.Start()
			} else {
				storage.TLS = &tls.Config{MinVersion: tls.VersionTLS12, ClientAuth: tls.RequestClientCert}
				if !tt.storageTrustedByBase {
					storage.TLS.Certificates = []tls.Certificate{registryCert}
				}
				storage.StartTLS()
			}
			t.Cleanup(storage.Close)

			registry := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				http.Redirect(w, r, storage.URL, http.StatusTemporaryRedirect)
			}))
			registry.TLS = &tls.Config{
				MinVersion:   tls.VersionTLS12,
				Certificates: []tls.Certificate{registryCert},
				ClientAuth:   tls.RequireAndVerifyClientCert,
				ClientCAs:    clientCAs,
			}
			registry.StartTLS()
			t.Cleanup(registry.Close)

			baseRoots := x509.NewCertPool()
			if tt.storageTrustedByBase {
				baseRoots.AddCert(storage.Certificate())
			}
			base := &http.Transport{TLSClientConfig: &tls.Config{RootCAs: baseRoots, MinVersion: tls.VersionTLS12}}
			remote, err := NewRemote(t.Context(), strings.TrimPrefix(registry.URL, "https://")+"/test:latest", oci.PlatformForArch("amd64"), RemoteClientOptions{
				Transport:      base,
				RegistryTLS:    &clientPKI,
				CredentialFunc: auth.StaticCredential("", auth.EmptyCredential),
			})
			require.NoError(t, err)
			got, err := content.FetchAll(t.Context(), remote.Repo(), desc)
			if tt.storagePlainHTTP {
				require.ErrorContains(t, err, "registry TLS settings require HTTPS")
				require.Zero(t, storageRequests.Load())
				return
			}
			if !tt.storageTrustedByBase {
				var unknownAuthority x509.UnknownAuthorityError
				require.ErrorAs(t, err, &unknownAuthority)
				return
			}
			require.NoError(t, err)
			require.Equal(t, blob, string(got))
		})
	}
}
