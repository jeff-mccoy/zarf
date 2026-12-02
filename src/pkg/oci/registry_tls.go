// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2021-Present The Zarf Authors

package oci

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"

	"github.com/zarf-dev/zarf/src/pkg/pki"
)

func (o *OrasRemote) configureRegistryTLS(material pki.GeneratedPKI) error {
	base, ok := o.progTransport.Base.(*http.Transport)
	if !ok {
		return fmt.Errorf("registry TLS settings require an HTTP transport")
	}
	registryTransport, err := pki.TransportWithClientTLS(base, material)
	if err != nil {
		return fmt.Errorf("unable to configure TLS for registry %q: %w", o.repo.Reference.Host(), err)
	}
	if selectProxy := registryTransport.Proxy; selectProxy != nil {
		registryTransport.Proxy = func(req *http.Request) (*url.URL, error) {
			proxyURL, err := selectProxy(req)
			if err == nil && proxyURL != nil && strings.EqualFold(proxyURL.Scheme, "https") {
				// net/http shares TLSClientConfig between an HTTPS proxy and the registry.
				return nil, fmt.Errorf("registry TLS settings for %q require a direct connection or a proxy without TLS", req.URL.Host)
			}
			return proxyURL, err
		}
	}
	registryURL := &url.URL{Scheme: "https", Host: o.repo.Reference.Host()}
	o.progTransport.Base = registryOriginTransport{
		authority: httpsAuthority(registryURL),
		registry:  registryTransport,
		base:      base,
	}
	o.repo.PlainHTTP = false
	return nil
}

// registryOriginTransport requires HTTPS and selects TLS policy per request,
// including redirected requests and requests to a bearer-token service.
type registryOriginTransport struct {
	authority string
	registry  *http.Transport
	base      *http.Transport
}

func (t registryOriginTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.URL.Scheme != "https" {
		err := fmt.Errorf("registry TLS settings require HTTPS, got scheme %q", req.URL.Scheme)
		if req.Body != nil {
			return nil, errors.Join(err, req.Body.Close())
		}
		return nil, err
	}
	if httpsAuthority(req.URL) == t.authority {
		return t.registry.RoundTrip(req)
	}
	return t.base.RoundTrip(req)
}

func httpsAuthority(u *url.URL) string {
	port := u.Port()
	if port == "" {
		port = "443"
	}
	return net.JoinHostPort(strings.ToLower(u.Hostname()), port)
}
