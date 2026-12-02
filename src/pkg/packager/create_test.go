// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2021-Present The Zarf Authors

package packager

import (
	"encoding/base64"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	ocispec "github.com/opencontainers/image-spec/specs-go/v1"
	"github.com/stretchr/testify/require"
	"github.com/zarf-dev/zarf/src/api/v1alpha1"
	"github.com/zarf-dev/zarf/src/api/v1beta1"
	"github.com/zarf-dev/zarf/src/pkg/packager/layout"
	"github.com/zarf-dev/zarf/src/pkg/signing"
	"github.com/zarf-dev/zarf/src/test/testutil"
)

// Use deterministic high-entropy text to exercise compressed Secret limits.
func deploymentStateText(size int) string {
	rng := rand.New(rand.NewPCG(1, 2))
	data := make([]byte, size)
	for i := range data {
		data[i] = byte(rng.Uint32())
	}
	return base64.StdEncoding.EncodeToString(data)
}

func TestPackageCreateSecretSize(t *testing.T) {
	t.Parallel()
	large := deploymentStateText(1_100_000)
	medium := deploymentStateText(600_000)
	for _, tt := range []struct {
		name        string
		apiVersion  string
		description string
		values      string
		wantError   bool
	}{
		{name: "implicit-alpha-compressed-over-limit", description: large, wantError: true},
		{name: "alpha-compressed-below-limit", apiVersion: v1alpha1.APIVersion, description: medium},
		{name: "alpha-large-compressible-definition", apiVersion: v1alpha1.APIVersion, description: strings.Repeat("a", 2_000_000)},
		{name: "alpha-compressed-over-limit", apiVersion: v1alpha1.APIVersion, description: large, wantError: true},
		{name: "alpha-compressible-json-escaping", apiVersion: v1alpha1.APIVersion, description: strings.Repeat("&", 180_000)},
		{name: "beta-large-compressible-definition", apiVersion: v1beta1.APIVersion, description: strings.Repeat("a", 2_000_000)},
		// The beta definition fits alone, but its alpha compatibility copy pushes the compressed Secret over the limit.
		{name: "beta-compatibility-copy-exceeds-limit", apiVersion: v1beta1.APIVersion, description: medium, wantError: true},
		{name: "package-default-values-are-not-saved", apiVersion: v1beta1.APIVersion, values: large},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctx := testutil.TestContext(t)
			packageDir := t.TempDir()
			outputDir := t.TempDir()
			definition := fmt.Sprintf(`kind: ZarfPackageConfig
metadata:
  name: secret-size
  description: %q
components:
  - name: empty
`, tt.description)
			if tt.apiVersion != "" {
				definition = "apiVersion: " + tt.apiVersion + "\n" + definition
			}
			if tt.values != "" {
				definition += "values:\n  files:\n    - values.yaml\n"
				require.NoError(t, os.WriteFile(filepath.Join(packageDir, "values.yaml"), []byte("input: "+tt.values+"\n"), 0o600))
			}
			require.NoError(t, os.WriteFile(filepath.Join(packageDir, layout.ZarfYAML), []byte(definition), 0o600))
			packagePath, err := Create(ctx, packageDir, outputDir, CreateOptions{
				CachePath: t.TempDir(),
				SkipSBOM:  true,
			})
			if tt.wantError {
				require.ErrorContains(t, err, "1048576-byte Secret data limit")
				require.Empty(t, packagePath)
				entries, err := os.ReadDir(outputDir)
				require.NoError(t, err)
				require.Empty(t, entries)
				return
			}
			require.NoError(t, err)
			pkgLayout, err := layout.LoadFromTar(ctx, packagePath, layout.PackageLayoutOptions{VerificationStrategy: layout.VerifyNever})
			require.NoError(t, err)
			t.Cleanup(func() { require.NoError(t, pkgLayout.Cleanup()) })
			require.Equal(t, tt.description, pkgLayout.Definition().Metadata.Description)
		})
	}
}

func TestCreateDifferentialUsesRequestedArchitecture(t *testing.T) {
	target := "arm64"
	if runtime.GOARCH == target {
		target = "amd64"
	}
	ctx := testutil.TestContext(t)
	reg := createRegistry(ctx, t)
	image := reg.Registry + "/images:1"
	testutil.PushMultiArchIndex(ctx, t, reg.Registry+"/images", "1", []ocispec.Platform{
		{OS: "linux", Architecture: "amd64"}, {OS: "linux", Architecture: "arm64"},
	})
	source := t.TempDir()
	baseline := fmt.Sprintf(`kind: ZarfPackageConfig
metadata:
  name: baseline
  version: 0.0.1
components:
  - name: empty
  - name: images
    only:
      cluster:
        architecture: %s
    images:
      - %s
`, target, image)
	require.NoError(t, os.WriteFile(filepath.Join(source, layout.ZarfYAML), []byte(baseline), 0o600))
	var ref string
	for _, arch := range []string{"amd64", "arm64"} {
		var err error
		ref, err = Create(ctx, source, "oci://"+reg.String(), CreateOptions{Architecture: arch, CachePath: t.TempDir(), SkipSBOM: true, RemoteOptions: defaultTestRemoteOptions()})
		require.NoError(t, err)
	}
	updated := fmt.Sprintf(`kind: ZarfPackageConfig
metadata:
  name: baseline
  version: 0.0.2
components:
  - name: images
    images:
      - %s
`, image)
	require.NoError(t, os.WriteFile(filepath.Join(source, layout.ZarfYAML), []byte(updated), 0o600))
	path, err := Create(ctx, source, t.TempDir(), CreateOptions{Architecture: target, DifferentialPackagePath: "oci://" + ref, CachePath: t.TempDir(), SkipSBOM: true, RemoteOptions: defaultTestRemoteOptions()})
	require.NoError(t, err)
	pkgLayout, err := layout.LoadFromTar(ctx, path, layout.PackageLayoutOptions{})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, pkgLayout.Cleanup()) })
	pkg := pkgLayout.Definition()
	require.Equal(t, target, pkg.Metadata.Architecture)
	require.Equal(t, target, pkg.Build.Architecture)
	require.NotNil(t, pkg.Build.Differential)
	require.Equal(t, "0.0.1", pkg.Build.Differential.FromVersion)
	require.Len(t, pkg.Components, 1)
	require.Empty(t, pkg.Components[0].Images, "the target baseline already contains this image; the other baseline does not")
}

func TestPackageCreatePreservesV1alpha1MetadataAnnotationCollisions(t *testing.T) {
	ctx := testutil.TestContext(t)
	packageDir := t.TempDir()
	definition := `kind: ZarfPackageConfig
metadata:
  name: metadata-collisions
  architecture: amd64
  url: field-url
  image: field-image
  authors: field-authors
  documentation: field-documentation
  source: field-source
  vendor: field-vendor
  annotations:
    url: annotation-url
    image: annotation-image
    authors: annotation-authors
    documentation: annotation-documentation
    source: annotation-source
    vendor: annotation-vendor
components:
- name: empty
`
	require.NoError(t, os.WriteFile(filepath.Join(packageDir, layout.ZarfYAML), []byte(definition), 0o600))

	packagePath, err := Create(ctx, packageDir, t.TempDir(), CreateOptions{
		CachePath: t.TempDir(),
		SkipSBOM:  true,
	})
	require.NoError(t, err)

	pkgLayout, err := layout.LoadFromTar(ctx, packagePath, layout.PackageLayoutOptions{VerificationStrategy: layout.VerifyNever})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, pkgLayout.Cleanup()) })

	metadata := pkgLayout.Definition().Metadata
	require.Equal(t, "field-url", metadata.URL)
	require.Equal(t, "field-image", metadata.Image)
	require.Equal(t, "field-authors", metadata.Authors)
	require.Equal(t, "field-documentation", metadata.Documentation)
	require.Equal(t, "field-source", metadata.Source)
	require.Equal(t, "field-vendor", metadata.Vendor)
	require.Equal(t, map[string]string{
		"url":           "annotation-url",
		"image":         "annotation-image",
		"authors":       "annotation-authors",
		"documentation": "annotation-documentation",
		"source":        "annotation-source",
		"vendor":        "annotation-vendor",
	}, metadata.Annotations)
}

func TestPackageCreatePublishArch(t *testing.T) {
	ctx := testutil.TestContext(t)
	tests := []struct {
		name         string
		path         string
		expectedArch string
	}{
		{
			name:         "should use pkg.metadata.architecture when global arch not set",
			path:         filepath.Join("testdata", "create", "create-publish-arch"),
			expectedArch: "amd64",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reg := createRegistry(ctx, t)
			packageSource, err := Create(ctx, tt.path, fmt.Sprintf("oci://%s", reg.String()), CreateOptions{
				RemoteOptions: defaultTestRemoteOptions(),
			})
			require.NoError(t, err)
			layout := pullFromRemote(ctx, t, packageSource, tt.expectedArch, "", t.TempDir(), defaultTestRemoteOptions())
			require.Equal(t, tt.expectedArch, layout.Definition().Metadata.Architecture)
		})
	}
}

func TestPackageCreateSignsArchiveAndOCIOutputs(t *testing.T) {
	ctx := testutil.TestContext(t)
	signOpts := signing.DefaultSignBlobOptions()
	signOpts.Key = filepath.Join("testdata", "publish", "cosign.key")
	signOpts.Password = "password"
	publicKeyPath := filepath.Join("testdata", "publish", "cosign.pub")
	source := filepath.Join("testdata", "create", "create-publish-arch")

	t.Run("archive", func(t *testing.T) {
		packagePath, err := Create(ctx, source, t.TempDir(), CreateOptions{
			CachePath:       t.TempDir(),
			SignBlobOptions: &signOpts,
		})
		require.NoError(t, err)

		verifyOpts := signing.DefaultVerifyBlobOptions()
		verifyOpts.Key = publicKeyPath
		pkgLayout, err := layout.LoadFromTar(ctx, packagePath, layout.PackageLayoutOptions{
			VerificationStrategy: layout.VerifyAlways,
			VerifyBlobOptions:    &verifyOpts,
		})
		require.NoError(t, err)
		t.Cleanup(func() { require.NoError(t, pkgLayout.Cleanup()) })
		require.True(t, pkgLayout.IsSigned())
		require.FileExists(t, filepath.Join(pkgLayout.DirPath(), layout.Bundle))
	})

	t.Run("OCI", func(t *testing.T) {
		registryRef := createRegistry(ctx, t)
		packageRef, err := Create(ctx, source, fmt.Sprintf("oci://%s", registryRef.String()), CreateOptions{
			CachePath:       t.TempDir(),
			RemoteOptions:   defaultTestRemoteOptions(),
			SignBlobOptions: &signOpts,
		})
		require.NoError(t, err)

		pkgLayout := pullFromRemote(ctx, t, packageRef, "amd64", publicKeyPath, t.TempDir(), defaultTestRemoteOptions())
		t.Cleanup(func() { require.NoError(t, pkgLayout.Cleanup()) })
		require.True(t, pkgLayout.IsSigned())
		require.FileExists(t, filepath.Join(pkgLayout.DirPath(), layout.Bundle))
	})
}

func TestPackageCreateDifferentialOCIPackage(t *testing.T) {
	ctx := testutil.TestContext(t)
	tests := []struct {
		name           string
		newPackagePath string
		oldPackagePath string
	}{
		{
			name:           "differential package builds from an mTLS registry",
			oldPackagePath: filepath.Join("testdata", "create", "differential", "older-version"),
			newPackagePath: filepath.Join("testdata", "create", "differential"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			registry, registryTLS := testutil.SetupInMemoryRegistryMTLS(ctx, t)
			packageSource, err := Create(ctx, tt.oldPackagePath, "oci://"+registry+"/packages", CreateOptions{
				DestinationRegistryTLS: &registryTLS,
				CachePath:              t.TempDir(),
			})
			require.NoError(t, err)
			tmpdir := t.TempDir()
			newPackageSource, err := Create(ctx, tt.newPackagePath, tmpdir, CreateOptions{
				DifferentialPackagePath: "oci://" + packageSource,
				SourceRegistryTLS:       &registryTLS,
				CachePath:               t.TempDir(),
			})
			require.NoError(t, err)
			require.Equal(t, filepath.Join(tmpdir, "zarf-package-differential-test-amd64-0.0.1-differential-0.0.2.tar.zst"), newPackageSource)
		})
	}
}
