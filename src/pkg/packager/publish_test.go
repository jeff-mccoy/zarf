// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2021-Present The Zarf Authors

package packager

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	goyaml "github.com/goccy/go-yaml"
	"github.com/stretchr/testify/require"
	"github.com/zarf-dev/zarf/src/api"
	"github.com/zarf-dev/zarf/src/api/convert"
	"github.com/zarf-dev/zarf/src/api/v1alpha1"
	"github.com/zarf-dev/zarf/src/pkg/oci"
	"github.com/zarf-dev/zarf/src/pkg/ocischeme"
	"github.com/zarf-dev/zarf/src/pkg/packager/filters"
	"github.com/zarf-dev/zarf/src/pkg/packager/layout"
	"github.com/zarf-dev/zarf/src/pkg/signing"
	"github.com/zarf-dev/zarf/src/pkg/zoci"
	"github.com/zarf-dev/zarf/src/test/testutil"
	"github.com/zarf-dev/zarf/src/types"
	"oras.land/oras-go/v2"
	"oras.land/oras-go/v2/errdef"
	"oras.land/oras-go/v2/registry"
	"oras.land/oras-go/v2/registry/remote"
)

func defaultTestRemoteOptions() types.RemoteOptions {
	return types.RemoteOptions{
		PlainHTTP: true,
	}
}

func pullFromRemote(ctx context.Context, t *testing.T, packageRef string, architecture string, publicKeyPath string, cachePath string, remoteOptions types.RemoteOptions) *layout.PackageLayout {
	t.Helper()

	verifyOpts := signing.DefaultVerifyBlobOptions()
	verifyOpts.Key = publicKeyPath

	// Generate tmpdir and pull published package from local registry
	pullOCIOpts := pullOCIOptions{
		Source:            packageRef,
		Architecture:      architecture,
		Filter:            filters.Empty(),
		VerifyBlobOptions: &verifyOpts,
		RemoteClientOptions: zoci.RemoteClientOptions{
			CachePath:     cachePath,
			RemoteOptions: remoteOptions,
		},
	}
	pkgLayout, err := pullOCI(ctx, pullOCIOpts)
	require.NoError(t, err)

	return pkgLayout
}

func createRegistry(ctx context.Context, t *testing.T) registry.Reference {
	return registry.Reference{
		Registry:   testutil.SetupInMemoryRegistryDynamic(ctx, t),
		Repository: "my-namespace",
	}
}

func TestPublishError(t *testing.T) {
	ctx := context.Background()

	registryURL := testutil.SetupInMemoryRegistryDynamic(ctx, t)
	defaultRef := registry.Reference{
		Registry:   registryURL,
		Repository: "my-namespace",
	}

	tt := []struct {
		name          string
		packageLayout *layout.PackageLayout
		ref           registry.Reference
		opts          PublishPackageOptions
		expectErr     error
	}{
		{
			name:      "Test empty publish opts",
			opts:      PublishPackageOptions{},
			expectErr: errors.New("invalid registry"),
		},
		{
			name:          "Test empty path",
			packageLayout: nil,
			ref:           defaultRef,
			opts:          PublishPackageOptions{},
			expectErr:     errors.New("package layout must be specified"),
		},
	}

	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			_, err := PublishPackage(context.Background(), tc.packageLayout, tc.ref, tc.opts)
			require.ErrorContains(t, err, tc.expectErr.Error())
		})
	}
}

func TestPublishFromOCIValidation(t *testing.T) {
	ctx := context.Background()

	tt := []struct {
		name      string
		src       registry.Reference
		dst       registry.Reference
		opts      PublishFromOCIOptions
		expectErr error
	}{
		{
			name: "errors if src is not a valid ref",
			src: registry.Reference{
				Registry:   "example.com",
				Repository: "my-namespace",
			},
			dst:       registry.Reference{},
			opts:      PublishFromOCIOptions{},
			expectErr: errdef.ErrInvalidReference,
		},
		{
			name: "errors if dst is not a valid ref",
			src: registry.Reference{
				Registry:   "example.com",
				Repository: "my-namespace",
			},
			dst:       registry.Reference{},
			opts:      PublishFromOCIOptions{},
			expectErr: errdef.ErrInvalidReference,
		},
		{
			name: "errors if src's repo name is not the same as dst's",
			src: registry.Reference{
				Registry:   "example.com",
				Repository: "my-namespace",
			},
			dst: registry.Reference{
				Registry:   "example.com",
				Repository: "my-other-namespace",
			},
			opts:      PublishFromOCIOptions{},
			expectErr: errors.New("source and destination repositories must have the same name"),
		},
	}

	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			err := PublishFromOCI(ctx, tc.src, tc.dst, tc.opts)
			if tc.expectErr != nil {
				require.ErrorContains(t, err, tc.expectErr.Error())
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestPublishSkeleton(t *testing.T) {
	tt := []struct {
		name        string
		path        string
		opts        PublishSkeletonOptions
		expectedTag string
	}{
		{
			name: "Publish skeleton package",
			path: "testdata/skeleton",
			opts: PublishSkeletonOptions{
				RemoteOptions: defaultTestRemoteOptions(),
			},
			expectedTag: "0.0.1",
		},
		{
			name: "Publish skeleton package with tag",
			path: "testdata/skeleton",
			opts: PublishSkeletonOptions{
				RemoteOptions: defaultTestRemoteOptions(),
				Tag:           "latest",
			},
			expectedTag: "latest",
		},
	}

	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			ctx := testutil.TestContext(t)
			registryRef := createRegistry(ctx, t)

			// Publish test package
			ref, err := PublishSkeleton(ctx, tc.path, registryRef, tc.opts)
			require.NoError(t, err)
			require.Equal(t, tc.expectedTag, ref.Reference)

			// Read and unmarshall expected
			data, err := os.ReadFile(filepath.Join(tc.path, layout.ZarfYAML))
			require.NoError(t, err)
			var expectedPkg v1alpha1.ZarfPackage
			err = goyaml.Unmarshal(data, &expectedPkg)
			require.NoError(t, err)
			expectedPkg = convert.PackageToV1alpha1(convert.PackageFromV1alpha1(expectedPkg))
			// This verifies that publish deletes the manifest that is auto created by oras
			require.NoFileExists(t, expectedPkg.Metadata.Name)

			rmt, err := zoci.NewRemote(ctx, ref.String(), zoci.PlatformForSkeleton(), zoci.RemoteClientOptions{
				RemoteOptions: types.RemoteOptions{PlainHTTP: true},
			})
			require.NoError(t, err)

			// Fetch from remote and compare
			pkg, err := rmt.FetchZarfYAML(ctx)
			require.NoError(t, err)

			// HACK(mkcp): Match necessary fields to establish equality
			pkg.Build = api.BuildData{}
			pkg.Build.AggregateChecksum = ""
			expected := convert.PackageFromV1alpha1(expectedPkg)
			expected.Build = api.BuildData{}
			expected.Metadata.Architecture = "skeleton"

			// NOTE(mkcp): In future schema version move ZarfPackage.Metadata.AggregateChecksum
			// to ZarfPackage.Build.AggregateChecksum. See ADR #26
			require.Equal(t, expected, pkg)
		})
	}
}

func TestPublishPackage(t *testing.T) {
	tt := []struct {
		name        string
		path        string
		opts        PublishPackageOptions
		expectedTag string
	}{
		{
			name: "Publish package",
			path: filepath.Join("testdata", "load-package", "compressed", "zarf-package-test-amd64-0.0.1.tar.zst"),
			opts: PublishPackageOptions{
				RemoteOptions: defaultTestRemoteOptions(),
			},
			expectedTag: "0.0.1",
		},
		{
			name: "Publish package with specified tag different from version",
			path: filepath.Join("testdata", "load-package", "compressed", "zarf-package-test-amd64-0.0.1.tar.zst"),
			opts: PublishPackageOptions{
				RemoteOptions: defaultTestRemoteOptions(),
				Tag:           "latest",
			},
			expectedTag: "latest",
		},
	}

	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			ctx := testutil.TestContext(t)
			registryRef := createRegistry(ctx, t)

			// We want to pull the package and sure the content is the same as the local package
			layoutExpected, err := layout.LoadFromTar(ctx, tc.path, layout.PackageLayoutOptions{Filter: filters.Empty()})
			require.NoError(t, err)

			// Publish test package
			packageRef, err := PublishPackage(ctx, layoutExpected, registryRef, tc.opts)
			require.NoError(t, err)
			require.Equal(t, tc.expectedTag, packageRef.Reference)

			expectedPkg := layoutExpected.Definition()
			expectedPkg.Build = api.BuildData{}

			layoutActual := pullFromRemote(ctx, t, packageRef.String(), "amd64", "", t.TempDir(), defaultTestRemoteOptions())
			actualPkg := layoutActual.Definition()
			actualPkg.Build = api.BuildData{}
			require.Equal(t, expectedPkg, actualPkg, "Uploaded package is not identical to downloaded package")
		})
	}
}

func TestPublishPackageDirectoryNameCollision(t *testing.T) {
	tt := []struct {
		name string
		path string
		opts PublishPackageOptions
	}{
		{
			name: "Publish package from directory with subdir matching package name",
			path: filepath.Join("testdata", "load-package", "compressed", "zarf-package-test-amd64-0.0.1.tar.zst"),
			opts: PublishPackageOptions{
				RemoteOptions: defaultTestRemoteOptions(),
			},
		},
	}

	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			ctx := testutil.TestContext(t)
			registryRef := createRegistry(ctx, t)

			// We want to pull the package and sure the content is the same as the local package
			layoutExpected, err := layout.LoadFromTar(ctx, tc.path, layout.PackageLayoutOptions{Filter: filters.Empty()})
			require.NoError(t, err)

			// Create a temporary directory to use as working directory and
			// create a subdir with same name as the package to test name collision
			// https://github.com/zarf-dev/zarf/issues/4148
			tmpDir := t.TempDir()
			collisionDir := filepath.Join(tmpDir, "test")
			err = os.Mkdir(collisionDir, 0o755)
			require.NoError(t, err)

			// Save original working directory to restore after test
			origDir, err := os.Getwd()
			require.NoError(t, err)

			// Change to temp directory
			err = os.Chdir(tmpDir)
			require.NoError(t, err)

			// Ensure we restore the original directory
			t.Cleanup(func() {
				require.NoError(t, os.Chdir(origDir))
			})

			// Publish test package
			packageRef, err := PublishPackage(ctx, layoutExpected, registryRef, tc.opts)
			require.NoError(t, err)

			expectedPkg := layoutExpected.Definition()
			expectedPkg.Build = api.BuildData{}

			layoutActual := pullFromRemote(ctx, t, packageRef.String(), "amd64", "", t.TempDir(), defaultTestRemoteOptions())
			actualPkg := layoutActual.Definition()
			actualPkg.Build = api.BuildData{}
			require.Equal(t, expectedPkg, actualPkg, "Uploaded package is not identical to downloaded package")
		})
	}
}

func TestPublishPackageDeterministic(t *testing.T) {
	tt := []struct {
		name string
		path string
		opts PublishPackageOptions
	}{
		{
			name: "Publish package",
			path: filepath.Join("testdata", "load-package", "compressed", "zarf-package-test-amd64-0.0.1.tar.zst"),
			opts: PublishPackageOptions{
				RemoteOptions: defaultTestRemoteOptions(),
			},
		},
	}

	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			ctx := testutil.TestContext(t)
			registryRef := createRegistry(ctx, t)

			// We want to pull the package and sure the content is the same as the local package
			layoutExpected, err := layout.LoadFromTar(ctx, tc.path, layout.PackageLayoutOptions{Filter: filters.Empty()})
			require.NoError(t, err)

			// Publish test package
			packageRef, err := PublishPackage(ctx, layoutExpected, registryRef, tc.opts)
			require.NoError(t, err)

			// Attempt to get the digest
			platform := oci.PlatformForArch(layoutExpected.Definition().Build.Architecture)
			remote, err := zoci.NewRemote(ctx, packageRef.String(), platform, zoci.RemoteClientOptions{
				RemoteOptions: tc.opts.RemoteOptions,
			})
			require.NoError(t, err)
			desc, err := remote.ResolveRoot(ctx)
			require.NoError(t, err)
			expectedDigest := desc.Digest.String()

			// Re-publish the package to ensure the digest does not change
			_, err = PublishPackage(ctx, layoutExpected, registryRef, tc.opts)
			require.NoError(t, err)
			// Publish creates a local oci manifest file using the package name, which gets deleted
			require.NoFileExists(t, layoutExpected.Definition().Metadata.Name)

			latestDesc, err := remote.ResolveRoot(ctx)
			require.NoError(t, err)

			require.Equal(t, expectedDigest, latestDesc.Digest.String(), "Original digest is not the same as the latest")
		})
	}
}

func TestPublishCopySHA(t *testing.T) {
	tt := []struct {
		name             string
		packageToPublish string
		opts             PublishPackageOptions
	}{
		{
			name:             "Publish package",
			packageToPublish: filepath.Join("testdata", "load-package", "compressed", "zarf-package-test-amd64-0.0.1.tar.zst"),
			opts: PublishPackageOptions{
				RemoteOptions:  defaultTestRemoteOptions(),
				OCIConcurrency: 3,
			},
		},
	}

	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			ctx := testutil.TestContext(t)
			registryRef := createRegistry(ctx, t)

			// We want to pull the package and sure the content is the same as the local package
			layoutExpected, err := layout.LoadFromTar(ctx, tc.packageToPublish, layout.PackageLayoutOptions{})
			require.NoError(t, err)

			// Publish test package
			srcRef, err := PublishPackage(ctx, layoutExpected, registryRef, tc.opts)
			require.NoError(t, err)

			// Setup destination registry
			dstRegistryRef := createRegistry(ctx, t)

			// This gets the test package digest from the first package publish
			localRepo := &remote.Repository{PlainHTTP: true}
			localRepo.Reference = srcRef
			indexDesc, err := oras.Resolve(ctx, localRepo, srcRef.String(), oras.ResolveOptions{})
			require.NoError(t, err)
			src := fmt.Sprintf("%s@%s", srcRef, indexDesc.Digest)
			srcRefWithDigest, err := registry.ParseReference(src)
			require.NoError(t, err)

			dst := fmt.Sprintf("%s/%s", dstRegistryRef.String(), "test:0.0.1")
			dstRef, err := registry.ParseReference(dst)
			require.NoError(t, err)

			opts := PublishFromOCIOptions{
				RemoteOptions:  tc.opts.RemoteOptions,
				Architecture:   layoutExpected.Definition().Build.Architecture,
				OCIConcurrency: tc.opts.OCIConcurrency,
			}

			// Publish test package to the destination registry
			err = PublishFromOCI(ctx, srcRefWithDigest, dstRef, opts)
			require.NoError(t, err)

			// This verifies that publish deletes the manifest that is auto created by oras
			require.NoFileExists(t, layoutExpected.Definition().Metadata.Name)

			pkgRefSha := fmt.Sprintf("%s@%s", dstRef.String(), indexDesc.Digest)

			layoutActual := pullFromRemote(ctx, t, pkgRefSha, layoutExpected.Definition().Build.Architecture, "", t.TempDir(), defaultTestRemoteOptions())
			require.Equal(t, layoutExpected.Definition(), layoutActual.Definition(), "Uploaded package is not identical to downloaded package")
		})
	}
}

func TestPublishFromOCITransportNegotiation(t *testing.T) {
	const (
		username = "source-user"
		password = "source-password"
	)

	ctx := testutil.TestContext(t)
	sourceAddress := testutil.SetupInMemoryRegistryTLSAuth(ctx, t, username, password)
	destinationAddress := testutil.SetupInMemoryRegistryDynamic(ctx, t)
	setDockerConfig(t, map[string]bool{sourceAddress: true}, username, password)

	layoutExpected, err := layout.LoadFromTar(ctx, filepath.Join("testdata", "load-package", "compressed", "zarf-package-test-amd64-0.0.1.tar.zst"), layout.PackageLayoutOptions{})
	require.NoError(t, err)

	sourceRef, err := PublishPackage(ctx, layoutExpected, registry.Reference{
		Registry:   sourceAddress,
		Repository: "my-namespace",
	}, PublishPackageOptions{
		RemoteOptions: types.RemoteOptions{InsecureSkipTLSVerify: true},
	})
	require.NoError(t, err)

	destinationRef := registry.Reference{
		Registry:   destinationAddress,
		Repository: sourceRef.Repository,
		Reference:  sourceRef.Reference,
	}
	remoteOptions := types.RemoteOptions{
		PlainHTTP:             true,
		InsecureSkipTLSVerify: true,
	}
	require.NoError(t, PublishFromOCI(ctx, sourceRef, destinationRef, PublishFromOCIOptions{
		Architecture:  layoutExpected.Definition().Build.Architecture,
		RemoteOptions: remoteOptions,
	}))

	layoutActual := pullFromRemote(ctx, t, destinationRef.String(), layoutExpected.Definition().Build.Architecture, "", t.TempDir(), types.RemoteOptions{PlainHTTP: true})
	require.Equal(t, layoutExpected.Definition(), layoutActual.Definition(), "copied package must retain metadata and layers")
}

func TestPublishFromOCIWithPlainHTTPSourceAndMTLSDestination(t *testing.T) {
	ctx := ocischeme.WithNegotiator(testutil.TestContext(t), ocischeme.New(ocischeme.Options{}))
	source := createRegistry(ctx, t)
	destination, destinationTLS := testutil.SetupInMemoryRegistryMTLS(ctx, t)
	pkg, err := layout.LoadFromTar(ctx, filepath.Join("testdata", "load-package", "compressed", "zarf-package-test-amd64-0.0.1.tar.zst"), layout.PackageLayoutOptions{})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, pkg.Cleanup()) })

	remoteOptions := types.RemoteOptions{PlainHTTP: true}
	sourceRef, err := PublishPackage(ctx, pkg, source, PublishPackageOptions{RemoteOptions: remoteOptions})
	require.NoError(t, err)
	destinationRef := sourceRef
	destinationRef.Registry = destination
	opts := PublishFromOCIOptions{
		Architecture:  pkg.Definition().Build.Architecture,
		RemoteOptions: remoteOptions,
	}
	require.ErrorContains(t, PublishFromOCI(ctx, sourceRef, destinationRef, opts), "could not instantiate destination remote")

	opts.DestinationRegistryTLS = &destinationTLS
	require.NoError(t, PublishFromOCI(ctx, sourceRef, destinationRef, opts))
	copied, err := LoadPackage(ctx, "oci://"+destinationRef.String(), LoadOptions{
		Architecture: opts.Architecture,
		RegistryTLS:  &destinationTLS,
		CachePath:    t.TempDir(),
	})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, copied.Cleanup()) })
	require.Equal(t, pkg.Definition(), copied.Definition())
}

func TestSignOCITransportNegotiation(t *testing.T) {
	const (
		username = "source-user"
		password = "source-password"
	)

	ctx := testutil.TestContext(t)
	sourceAddress := testutil.SetupInMemoryRegistryDynamic(ctx, t)
	destinationAddress := testutil.SetupInMemoryRegistryTLSAuth(ctx, t, username, password)
	setDockerConfig(t, map[string]bool{destinationAddress: true}, username, password)

	layoutExpected, err := layout.LoadFromTar(ctx, filepath.Join("testdata", "load-package", "compressed", "zarf-package-test-amd64-0.0.1.tar.zst"), layout.PackageLayoutOptions{})
	require.NoError(t, err)

	sourceRef, err := PublishPackage(ctx, layoutExpected, registry.Reference{
		Registry:   sourceAddress,
		Repository: "my-namespace",
	}, PublishPackageOptions{
		RemoteOptions: types.RemoteOptions{PlainHTTP: true},
	})
	require.NoError(t, err)

	remoteOptions := types.RemoteOptions{
		PlainHTTP:             true,
		InsecureSkipTLSVerify: true,
	}
	packagePath, err := Pull(ctx, sourceRef.String(), t.TempDir(), PullOptions{
		Architecture:  layoutExpected.Definition().Build.Architecture,
		RemoteOptions: remoteOptions,
		CachePath:     t.TempDir(),
	})
	require.NoError(t, err)

	sourceLayout, err := LoadPackage(ctx, packagePath, LoadOptions{
		Architecture: layoutExpected.Definition().Build.Architecture,
		Filter:       filters.Empty(),
		CachePath:    t.TempDir(),
	})
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, sourceLayout.Cleanup())
	})

	signOpts := signing.DefaultSignBlobOptions()
	signOpts.Key = filepath.Join("testdata", "publish", "cosign.key")
	signOpts.Password = "password"
	require.NoError(t, sourceLayout.SignPackage(ctx, &signOpts))

	destinationRef, err := PublishPackage(ctx, sourceLayout, registry.Reference{
		Registry:   destinationAddress,
		Repository: sourceRef.Repository,
	}, PublishPackageOptions{
		RemoteOptions: remoteOptions,
	})
	require.NoError(t, err)

	layoutActual := pullFromRemote(ctx, t, destinationRef.String(), layoutExpected.Definition().Build.Architecture, filepath.Join("testdata", "publish", "cosign.pub"), t.TempDir(), types.RemoteOptions{
		InsecureSkipTLSVerify: true,
	})
	require.Equal(t, sourceLayout.Definition(), layoutActual.Definition(), "signed package must retain metadata and layers")
	require.FileExists(t, filepath.Join(layoutActual.DirPath(), layout.Bundle))
}

func setDockerConfig(t *testing.T, registryAddresses map[string]bool, username, password string) {
	t.Helper()

	auths := map[string]map[string]string{}
	for registryAddress, includeCredentials := range registryAddresses {
		if includeCredentials {
			auths[registryAddress] = map[string]string{
				"auth": base64.StdEncoding.EncodeToString([]byte(fmt.Sprintf("%s:%s", username, password))),
			}
		}
	}
	config, err := json.Marshal(map[string]any{"auths": auths})
	require.NoError(t, err)

	dockerConfig := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dockerConfig, "config.json"), config, 0o600))
	t.Setenv("DOCKER_CONFIG", dockerConfig)
}

func TestPullOCIConnectedExcludesImages(t *testing.T) {
	ctx := testutil.TestContext(t)
	registryRef := createRegistry(ctx, t)

	tarPath := filepath.Join("testdata", "load-package", "compressed", "zarf-package-test-amd64-0.0.1.tar.zst")
	layoutExpected, err := layout.LoadFromTar(ctx, tarPath, layout.PackageLayoutOptions{Filter: filters.Empty()})
	require.NoError(t, err)

	packageRef, err := PublishPackage(ctx, layoutExpected, registryRef, PublishPackageOptions{
		RemoteOptions: defaultTestRemoteOptions(),
	})
	require.NoError(t, err)

	// Pull with Connected=true — image layers should be excluded
	pkgLayout, err := pullOCI(ctx, pullOCIOptions{
		Source:       packageRef.String(),
		Architecture: "amd64",
		Filter:       filters.Empty(),
		Connected:    true,
		RemoteClientOptions: zoci.RemoteClientOptions{
			CachePath:     t.TempDir(),
			RemoteOptions: defaultTestRemoteOptions(),
		},
	})
	require.NoError(t, err)
	defer func() {
		require.NoError(t, pkgLayout.Cleanup())
	}()

	_, err = os.Stat(pkgLayout.GetImageDirPath())
	require.ErrorIs(t, err, os.ErrNotExist, "images directory should not exist when pulled with Connected=true")

	// Pull without Connected — image layers should be present
	pkgLayoutFull, err := pullOCI(ctx, pullOCIOptions{
		Source:       packageRef.String(),
		Architecture: "amd64",
		Filter:       filters.Empty(),
		Connected:    false,
		RemoteClientOptions: zoci.RemoteClientOptions{
			CachePath:     t.TempDir(),
			RemoteOptions: defaultTestRemoteOptions(),
		},
	})
	require.NoError(t, err)
	defer func() {
		require.NoError(t, pkgLayoutFull.Cleanup())
	}()

	_, err = os.Stat(pkgLayoutFull.GetImageDirPath())
	require.NoError(t, err, "images directory should exist when pulled without Connected")
}

func TestPublishCopyTag(t *testing.T) {
	tt := []struct {
		name             string
		packageToPublish string
		opts             PublishPackageOptions
		dstTag           string
	}{
		{
			name:             "Publish package",
			packageToPublish: filepath.Join("testdata", "load-package", "compressed", "zarf-package-test-amd64-0.0.1.tar.zst"),
			opts: PublishPackageOptions{
				RemoteOptions:  defaultTestRemoteOptions(),
				OCIConcurrency: 3,
			},
			dstTag: "0.0.1",
		},
		{
			name:             "Publish package with tag override",
			packageToPublish: filepath.Join("testdata", "load-package", "compressed", "zarf-package-test-amd64-0.0.1.tar.zst"),
			opts: PublishPackageOptions{
				RemoteOptions:  defaultTestRemoteOptions(),
				OCIConcurrency: 3,
			},
			dstTag: "latest",
		},
	}

	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			ctx := testutil.TestContext(t)
			registryRef := createRegistry(ctx, t)

			// We want to pull the package and sure the content is the same as the local package
			layoutExpected, err := layout.LoadFromTar(ctx, tc.packageToPublish, layout.PackageLayoutOptions{})
			require.NoError(t, err)

			// Publish test package
			srcRef, err := PublishPackage(ctx, layoutExpected, registryRef, tc.opts)
			require.NoError(t, err)

			dstRegistryRef := createRegistry(ctx, t)

			dst := fmt.Sprintf("%s/%s:%s", dstRegistryRef.String(), "test", tc.dstTag)
			dstRegistry, err := registry.ParseReference(dst)
			require.NoError(t, err)

			opts := PublishFromOCIOptions{
				RemoteOptions:  tc.opts.RemoteOptions,
				Architecture:   layoutExpected.Definition().Build.Architecture,
				OCIConcurrency: tc.opts.OCIConcurrency,
			}

			// Publish test package
			err = PublishFromOCI(ctx, srcRef, dstRegistry, opts)
			require.NoError(t, err)

			// This verifies that publish deletes the manifest that is auto created by oras
			require.NoFileExists(t, layoutExpected.Definition().Metadata.Name)

			require.Equal(t, tc.dstTag, dstRegistry.Reference)

			layoutActual := pullFromRemote(ctx, t, dstRegistry.String(), layoutExpected.Definition().Build.Architecture, "", t.TempDir(), defaultTestRemoteOptions())

			require.Equal(t, layoutExpected.Definition(), layoutActual.Definition(), "Uploaded package is not identical to downloaded package")
		})
	}
}
