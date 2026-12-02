// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2021-Present The Zarf Authors

package packager

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/zarf-dev/zarf/src/api"
	"github.com/zarf-dev/zarf/src/config"
	"github.com/zarf-dev/zarf/src/internal/checksum"
	"github.com/zarf-dev/zarf/src/internal/split"
	"github.com/zarf-dev/zarf/src/pkg/cluster"
	"github.com/zarf-dev/zarf/src/pkg/helpers"
	"github.com/zarf-dev/zarf/src/pkg/packager/filters"
	"github.com/zarf-dev/zarf/src/pkg/packager/layout"
	"github.com/zarf-dev/zarf/src/pkg/pki"
	"github.com/zarf-dev/zarf/src/pkg/signing"
	"github.com/zarf-dev/zarf/src/pkg/state"
	"github.com/zarf-dev/zarf/src/pkg/utils"
	"github.com/zarf-dev/zarf/src/pkg/zoci"
	"github.com/zarf-dev/zarf/src/types"
)

// LoadOptions are the options for LoadPackage.
type LoadOptions struct {
	Shasum string
	// Architecture selects the target architecture for OCI sources.
	// Empty uses the host architecture. Ignored for local archives.
	Architecture      string
	VerifyBlobOptions *signing.VerifyBlobOptions
	Filter            filters.ComponentFilterStrategy
	Output            string
	// number of layers to pull in parallel
	OCIConcurrency int
	// LayerSelection specifies which optional package resources to pull from OCI.
	// A nil value selects every resource while an empty value selects only the metadata resources.
	LayerSelection *zoci.LayerSelection
	// CachePath is used to cache layers from OCI package pulls
	CachePath string
	// Connected skips pulling image layers from OCI sources
	Connected bool
	// Only applicable to OCI + HTTP
	types.RemoteOptions
	// RegistryTLS configures TLS for an OCI package source.
	RegistryTLS *pki.GeneratedPKI
	// VerificationStrategy for explicit definition
	layout.VerificationStrategy
}

// LoadPackage fetches, verifies, and loads a Zarf package from the specified source.
func LoadPackage(ctx context.Context, source string, opts LoadOptions) (_ *layout.PackageLayout, err error) {
	if source == "" {
		return nil, fmt.Errorf("must provide a package source")
	}
	source = zoci.NormalizeOCISource(source)
	if opts.Filter == nil {
		opts.Filter = filters.Empty()
	}

	opts.CachePath, err = utils.ResolveCachePath(opts.CachePath)
	if err != nil {
		return nil, err
	}

	srcType, err := identifySource(source)
	if err != nil {
		return nil, err
	}

	// Prepare a temp workspace
	tmpDir, err := utils.MakeTempDir(config.CommonOptions.TempDirectory)
	if err != nil {
		return nil, err
	}
	defer func() {
		err = errors.Join(err, os.RemoveAll(tmpDir))
	}()

	tmpPath := filepath.Join(tmpDir, "data.tar.zst")
	switch srcType {
	case "oci":
		arch := helpers.ResolveArch(opts.Architecture)
		ociOpts := pullOCIOptions{
			Source:               source,
			VerifyBlobOptions:    opts.VerifyBlobOptions,
			VerificationStrategy: opts.VerificationStrategy,
			Shasum:               opts.Shasum,
			Architecture:         arch,
			Filter:               opts.Filter,
			LayerSelection:       opts.LayerSelection,
			OCIConcurrency:       opts.OCIConcurrency,
			Connected:            opts.Connected,
			RemoteClientOptions: zoci.RemoteClientOptions{
				CachePath:     opts.CachePath,
				RemoteOptions: opts.RemoteOptions,
				RegistryTLS:   opts.RegistryTLS,
			},
		}
		pkgLayout, err := pullOCI(ctx, ociOpts)
		if err != nil {
			return nil, err
		}
		if opts.Output != "" {
			_, err := pkgLayout.Archive(ctx, opts.Output, 0)
			if err != nil {
				return nil, err
			}
		}
		return pkgLayout, nil
	case "http", "https":
		tmpPath, err = pullHTTP(ctx, source, tmpDir, opts.Shasum, opts.InsecureSkipTLSVerify)
		if err != nil {
			return nil, err
		}
	case "split":
		// If there is not already a target output, then output to the same directory so the split file can become a single tar
		if opts.Output == "" {
			opts.Output = filepath.Dir(source)
		}
		err := split.ReassembleFile(source, tmpPath)
		if err != nil {
			return nil, err
		}
	case "tarball":
		tmpPath = source
	default:
		err := fmt.Errorf("cannot fetch or locate tarball for unsupported source type %s", srcType)
		return nil, err
	}

	// Verify checksum if provided
	if opts.Shasum != "" {
		if err := checksum.VerifyFile(tmpPath, api.ChecksumSHA256, opts.Shasum); err != nil {
			return nil, fmt.Errorf("SHA256 mismatch for %s: %w", tmpPath, err)
		}
	}

	layoutOpts := layout.PackageLayoutOptions{
		VerifyBlobOptions:    opts.VerifyBlobOptions,
		VerificationStrategy: opts.VerificationStrategy,
		Filter:               opts.Filter,
	}
	pkgLayout, err := layout.LoadFromTar(ctx, tmpPath, layoutOpts)
	if err != nil {
		return nil, err
	}

	if opts.Output != "" {
		filename, err := pkgLayout.FileName()
		if err != nil {
			return nil, err
		}
		tarPath := filepath.Join(opts.Output, filename)
		err = os.Remove(tarPath)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
		dstFile, err := os.Create(tarPath)
		if err != nil {
			return nil, err
		}
		defer func() {
			err = errors.Join(err, dstFile.Close())
		}()
		srcFile, err := os.Open(tmpPath)
		if err != nil {
			return nil, err
		}
		defer func() {
			err = errors.Join(err, srcFile.Close())
		}()
		_, err = io.Copy(dstFile, srcFile)
		if err != nil {
			return nil, err
		}
	}

	return pkgLayout, nil
}

// identifySource returns the source type for the given source string.
func identifySource(src string) (string, error) {
	if parsed, err := url.Parse(src); err == nil && parsed.Scheme != "" && parsed.Host != "" {
		return parsed.Scheme, nil
	}
	if strings.HasSuffix(src, ".tar.zst") || strings.HasSuffix(src, ".tar") {
		return "tarball", nil
	}
	if strings.Contains(src, ".part000") {
		return "split", nil
	}
	// match deployed package names: lowercase, digits, hyphens
	if state.DeployedPackageNameRegex(src) {
		return "cluster", nil
	}
	return "", fmt.Errorf("unknown source %s. Did you forget the scheme (e.g. (oci://) or file extension (e.g. .tar.zst)?", src)
}

// GetPackageFromSourceOrCluster retrieves a package definition from a source or cluster.
func GetPackageFromSourceOrCluster(ctx context.Context, cluster *cluster.Cluster, src string, namespaceOverride string, opts LoadOptions) (_ api.Package, err error) {
	if opts.Filter == nil {
		opts.Filter = filters.Empty()
	}
	src = zoci.NormalizeOCISource(src)
	srcType, err := identifySource(src)
	if err != nil {
		return api.Package{}, err
	}
	if srcType == "cluster" {
		if cluster == nil {
			return api.Package{}, fmt.Errorf("cannot get Zarf package from Kubernetes without configuration")
		}
		depPkg, err := cluster.GetDeployedPackage(ctx, src, state.WithPackageNamespaceOverride(namespaceOverride))
		if err != nil {
			return api.Package{}, err
		}
		definition, err := depPkg.Definition()
		if err != nil {
			return api.Package{}, err
		}
		definition, err = filters.Apply(definition, opts.Filter)
		if err != nil {
			return api.Package{}, err
		}
		return definition, nil
	}
	// This function only returns the ZarfPackageConfig so it only needs metadata.
	opts.LayerSelection = &zoci.LayerSelection{}
	pkgLayout, err := LoadPackage(ctx, src, opts)
	if err != nil {
		return api.Package{}, err
	}
	defer func() {
		err = errors.Join(err, pkgLayout.Cleanup())
	}()
	return pkgLayout.Definition(), nil
}
