// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2021-Present The Zarf Authors

package oci

import (
	"crypto/tls"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	ocispec "github.com/opencontainers/image-spec/specs-go/v1"
	"github.com/zarf-dev/zarf/src/pkg/helpers"
	"github.com/zarf-dev/zarf/src/pkg/pki"
	"oras.land/oras-go/v2/content"
	"oras.land/oras-go/v2/registry"
	"oras.land/oras-go/v2/registry/remote"
	"oras.land/oras-go/v2/registry/remote/auth"
	"oras.land/oras-go/v2/registry/remote/credentials"
	"oras.land/oras-go/v2/registry/remote/retry"
)

const (
	// MultiOS is the OS used for multi-platform packages
	MultiOS = "multi"
)

// OrasRemote is a wrapper around the Oras remote repository.
type OrasRemote struct {
	repo               *remote.Repository
	cache              content.Storage
	credentialFunc     auth.CredentialFunc
	root               *Manifest
	progTransport      *retry.Transport
	targetPlatform     *ocispec.Platform
	insecureSkipVerify *bool
	log                *slog.Logger
	retryPolicy        retry.Policy
	registryTLS        *pki.GeneratedPKI
}

// Modifier is a function that modifies an OrasRemote
type Modifier func(*OrasRemote)

// WithCredentialFunc sets fn as the source of registry credentials.
// If fn is nil, the Docker credential store is used instead.
func WithCredentialFunc(fn auth.CredentialFunc) Modifier {
	return func(o *OrasRemote) { o.credentialFunc = fn }
}

// WithPlainHTTP sets the plain HTTP flag for the remote
func WithPlainHTTP(plainHTTP bool) Modifier {
	return func(o *OrasRemote) { o.repo.PlainHTTP = plainHTTP }
}

// WithInsecureSkipVerify sets the insecure TLS flag for the remote.
// An explicit value takes precedence over WithTransport regardless of modifier order.
func WithInsecureSkipVerify(insecure bool) Modifier {
	return func(o *OrasRemote) {
		o.insecureSkipVerify = &insecure
		transport, ok := o.progTransport.Base.(*http.Transport)
		if ok {
			transport = transport.Clone()
			applyInsecureSkipVerify(transport, insecure)
			o.progTransport.Base = transport
			return
		}
		if o.log != nil {
			o.log.Warn("unable to set WithInsecureSkipVerify, base transport is not an http.Transport")
		}
	}
}

// WithTransport sets the HTTP transport for the remote.
func WithTransport(transport *http.Transport) Modifier {
	return func(o *OrasRemote) {
		if transport == nil {
			return
		}
		transport = transport.Clone()
		if o.insecureSkipVerify != nil {
			applyInsecureSkipVerify(transport, *o.insecureSkipVerify)
		}
		o.progTransport.Base = transport
	}
}

// WithRegistryTLS applies trust roots and a client identity to the registry's
// HTTPS origin. The client requires HTTPS for all requests and uses the base
// transport for other origins.
func WithRegistryTLS(opts *pki.GeneratedPKI) Modifier {
	return func(o *OrasRemote) { o.registryTLS = opts }
}

// WithUserAgent sets the user agent for the remote
func WithUserAgent(userAgent string) Modifier {
	return func(o *OrasRemote) {
		client, ok := o.repo.Client.(*auth.Client)
		if ok {
			client.SetUserAgent(userAgent)
			return
		}
		if o.log != nil {
			o.log.Warn("unable to set WithUserAgent, client is not an auth.Client")
		}
	}
}

// WithLogger sets the logger for the remote
func WithLogger(logger *slog.Logger) Modifier {
	return func(o *OrasRemote) { o.log = logger }
}

// WithCache sets the cache for the remote
func WithCache(cache content.Storage) Modifier {
	return func(o *OrasRemote) { o.cache = cache }
}

// WithRetryPolicy configures HTTP retries and resumable blob reads.
// Nil keeps default HTTP retries and disables read recovery.
//
// On policy-approved read failures, the returned reader automatically continues
// after the bytes already returned to the caller. If recovery fails or retries
// are exhausted, Read returns an error.
//
// Read recovery requires range-capable blobs and lasts only for one reader.
// Manifest bodies, destination uploads, and later processes are not resumed.
//
// The policy may be called concurrently. For read failures, the response is nil.
func WithRetryPolicy(policy retry.Policy) Modifier {
	return func(o *OrasRemote) {
		o.retryPolicy = policy
		o.progTransport.Policy = nil
		if policy != nil {
			o.progTransport.Policy = func() retry.Policy { return policy }
		}
	}
}

// PlatformForArch sets the target architecture for the remote
func PlatformForArch(arch string) ocispec.Platform {
	return ocispec.Platform{
		OS:           MultiOS,
		Architecture: arch,
	}
}

// NewOrasRemote returns an oras remote repository client and context for the given url.
//
// Registry credentials come from the Docker credential store by default.
// Use WithCredentialFunc to provide a different credential source.
func NewOrasRemote(url string, platform ocispec.Platform, modifiers ...Modifier) (*OrasRemote, error) {
	ref, err := registry.ParseReference(strings.TrimPrefix(url, helpers.OCIURLPrefix))
	if err != nil {
		return nil, fmt.Errorf("failed to parse OCI reference %q: %w", url, err)
	}
	defaultTransport, ok := http.DefaultTransport.(*http.Transport)
	if !ok {
		return nil, fmt.Errorf("http.DefaultTransport is not an *http.Transport, something mutated global net/http variables")
	}
	progTransport := retry.NewTransport(defaultTransport.Clone())
	client := &auth.Client{
		Client: &http.Client{Transport: progTransport},
		Header: http.Header{"User-Agent": {"oras-go"}},
		Cache:  auth.NewCache(),
	}
	o := &OrasRemote{
		repo:           &remote.Repository{Client: client},
		progTransport:  progTransport,
		targetPlatform: &platform,
		log:            slog.Default(),
	}
	for _, modifier := range modifiers {
		modifier(o)
	}
	if err := o.setRepository(ref); err != nil {
		return nil, err
	}
	if o.registryTLS != nil {
		if err := o.configureRegistryTLS(*o.registryTLS); err != nil {
			return nil, err
		}
		o.registryTLS = nil
	}
	return o, nil
}

// Repo gives you access to the underlying remote repository
func (o *OrasRemote) Repo() *remote.Repository {
	return o.repo
}

// Log gives you access to the OrasRemote logger
func (o *OrasRemote) Log() *slog.Logger {
	return o.log
}

// setRepository sets the repository for the remote as well as the auth client.
func (o *OrasRemote) setRepository(ref registry.Reference) error {
	o.root = nil

	// patch docker.io to registry-1.docker.io
	// this allows end users to use docker.io as an alias for registry-1.docker.io
	if ref.Registry == "docker.io" {
		ref.Registry = "registry-1.docker.io"
	}
	client, ok := o.repo.Client.(*auth.Client)
	if !ok {
		return fmt.Errorf("repository client is not an auth client")
	}
	o.repo.Reference = ref

	if o.credentialFunc != nil {
		client.Credential = o.credentialFunc
		return nil
	}

	credStore, err := credentials.NewStoreFromDocker(credentials.StoreOptions{})
	if err != nil {
		return fmt.Errorf("failed to get credentials: %w", err)
	}
	client.Credential = credentials.Credential(credStore)
	if o.log != nil {
		o.log.Debug("gathering credentials from default Docker config file", "credentialsConfigured", credStore.IsAuthConfigured())
	}

	return nil
}

// applyInsecureSkipVerify sets InsecureSkipVerify on the TLSClientConfig
func applyInsecureSkipVerify(transport *http.Transport, insecure bool) {
	if transport.TLSClientConfig == nil {
		transport.TLSClientConfig = &tls.Config{}
	}
	transport.TLSClientConfig.InsecureSkipVerify = insecure
}
