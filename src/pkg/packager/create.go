// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2021-Present The Zarf Authors

package packager

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"

	"github.com/zarf-dev/zarf/src/api"
	"github.com/zarf-dev/zarf/src/api/v1beta1"
	"github.com/zarf-dev/zarf/src/config"
	internalv1alpha1 "github.com/zarf-dev/zarf/src/internal/api/v1alpha1"
	"github.com/zarf-dev/zarf/src/pkg/cluster"
	"github.com/zarf-dev/zarf/src/pkg/feature"
	"github.com/zarf-dev/zarf/src/pkg/helpers"
	"github.com/zarf-dev/zarf/src/pkg/images"
	"github.com/zarf-dev/zarf/src/pkg/logger"
	"github.com/zarf-dev/zarf/src/pkg/oci"
	"github.com/zarf-dev/zarf/src/pkg/packager/assemble"
	"github.com/zarf-dev/zarf/src/pkg/packager/layout"
	"github.com/zarf-dev/zarf/src/pkg/packager/load"
	"github.com/zarf-dev/zarf/src/pkg/pki"
	"github.com/zarf-dev/zarf/src/pkg/signing"
	"github.com/zarf-dev/zarf/src/pkg/state"
	"github.com/zarf-dev/zarf/src/pkg/utils"
	"github.com/zarf-dev/zarf/src/pkg/zoci"
	"github.com/zarf-dev/zarf/src/types"
)

// CreateOptions are the optional parameters to create.
type CreateOptions struct {
	// Architecture overrides package metadata. Empty falls back to metadata, then the host.
	Architecture      string
	Flavor            string
	RegistryOverrides []images.RegistryOverride
	// A nil value leaves the package unsigned; a non-nil value requests signing.
	SignBlobOptions         *signing.SignBlobOptions
	SetVariables            map[string]string
	MaxPackageSizeMB        int
	SBOMOut                 string
	SkipSBOM                bool
	DifferentialPackagePath string
	OCIConcurrency          int
	CachePath               string
	WithBuildMachineInfo    bool
	// RemoteOptions configures transport policy for sources and the destination.
	types.RemoteOptions
	// SourceRegistryTLS configures TLS for the OCI differential package source.
	SourceRegistryTLS *pki.GeneratedPKI
	// DestinationRegistryTLS configures TLS for the output registry.
	DestinationRegistryTLS *pki.GeneratedPKI
	// IsInteractive decides if Zarf can interactively prompt users through the CLI
	IsInteractive bool
	// SkipVersionCheck skips version requirement validation
	SkipVersionCheck bool
}

// Create takes a path to a directory containing a ZarfPackageConfig and returns the path to the created package
func Create(ctx context.Context, packagePath string, output string, opts CreateOptions) (_ string, err error) {
	if opts.SkipSBOM && opts.SBOMOut != "" {
		return "", fmt.Errorf("cannot skip SBOM creation and specify an SBOM output directory")
	}

	opts.CachePath, err = utils.ResolveCachePath(opts.CachePath)
	if err != nil {
		return "", err
	}

	loadOpts := load.PackageOptions{
		DefinitionOptions: load.DefinitionOptions{
			Architecture:     opts.Architecture,
			Flavor:           opts.Flavor,
			SetVariables:     opts.SetVariables,
			CachePath:        opts.CachePath,
			IsInteractive:    opts.IsInteractive,
			SkipVersionCheck: opts.SkipVersionCheck,
			RemoteOptions:    opts.RemoteOptions,
		},
	}
	loaded, err := load.Package(ctx, packagePath, loadOpts)
	if err != nil {
		return "", err
	}
	defer func() {
		err = errors.Join(err, loaded.Close())
	}()
	pkg := loaded.Definition
	internalv1alpha1.WarnAuthorIfDeprecated(ctx, pkg)
	if pkg.GetAPIVersion() == v1beta1.APIVersion && !feature.IsEnabled(feature.V1Beta1) {
		return "", fmt.Errorf("creating a %s package requires the %q feature. Run again with --features=%s=true",
			v1beta1.APIVersion, feature.V1Beta1, feature.V1Beta1)
	}

	var differentialPkg api.Package
	if opts.DifferentialPackagePath != "" {
		pkgLayout, err := LoadPackage(ctx, opts.DifferentialPackagePath, LoadOptions{
			Architecture:   pkg.Metadata.Architecture,
			RemoteOptions:  opts.RemoteOptions,
			RegistryTLS:    opts.SourceRegistryTLS,
			LayerSelection: &zoci.LayerSelection{},
			OCIConcurrency: opts.OCIConcurrency,
			CachePath:      opts.CachePath,
		})
		if err != nil {
			return "", fmt.Errorf("failed to load differential package: %w", err)
		}
		if err := pkgLayout.Cleanup(); err != nil {
			return "", err
		}
		differentialPkg = pkgLayout.Definition()
	}

	assembleOpt := assemble.AssembleOptions{
		SkipSBOM:             opts.SkipSBOM,
		OCIConcurrency:       opts.OCIConcurrency,
		DifferentialPackage:  differentialPkg,
		Flavor:               opts.Flavor,
		RegistryOverrides:    opts.RegistryOverrides,
		SignBlobOptions:      opts.SignBlobOptions,
		CachePath:            opts.CachePath,
		WithBuildMachineInfo: opts.WithBuildMachineInfo,
		RemoteOptions:        opts.RemoteOptions,
	}
	pkgLayout, err := assemble.AssemblePackage(ctx, loaded, assembleOpt)
	if err != nil {
		return "", err
	}
	defer func() {
		err = errors.Join(err, pkgLayout.Cleanup())
	}()
	if err := validatePackageSecretSize(pkgLayout.Definition(), pkgLayout.Digest(), state.DeployConfig{}); err != nil {
		return "", err
	}

	var packageLocation string
	if helpers.IsOCIURL(output) {
		pkg := pkgLayout.Definition()
		ref, err := zoci.ReferenceFromMetadata(output, pkg)
		if err != nil {
			return "", err
		}
		remote, err := zoci.NewRemote(ctx, ref.String(), oci.PlatformForArch(pkg.Build.Architecture), zoci.RemoteClientOptions{
			RemoteOptions: opts.RemoteOptions,
			RegistryTLS:   opts.DestinationRegistryTLS,
		})
		if err != nil {
			return "", err
		}
		// Setting a default here for retries as the flag is less intuitive during create
		publishOptions := zoci.PublishOptions{
			Retries:        1,
			OCIConcurrency: opts.OCIConcurrency,
		}
		_, err = remote.PushPackage(ctx, pkgLayout, publishOptions)
		if err != nil {
			return "", err
		}
		packageLocation = ref.String()
	} else {
		packageLocation, err = pkgLayout.Archive(ctx, output, opts.MaxPackageSizeMB)
		if err != nil {
			return "", err
		}
	}

	if opts.SBOMOut != "" {
		// Sanitize path to avoid writing outside user directory in the case of malicious edited package definition
		err := pkgLayout.GetSBOM(ctx, filepath.Join(opts.SBOMOut, filepath.Base(pkgLayout.Definition().Metadata.Name)), nil)
		// Don't fail package create if the package doesn't have an sbom
		var noSBOMErr *layout.NoSBOMAvailableError
		if errors.As(err, &noSBOMErr) {
			logger.From(ctx).Error(fmt.Sprintf("SBOM not available in package: %s", err.Error()))
			return packageLocation, nil
		}
		if err != nil {
			return "", err
		}
	}
	return packageLocation, nil
}

// Check the compressed deployment record, including compatibility copies, component
// status, and saved overrides, before creating or deploying a package.
func validatePackageSecretSize(pkg api.Package, digest string, deployConfig state.DeployConfig) error {
	components := make([]state.DeployedComponent, 0, len(pkg.Components))
	for _, component := range pkg.Components {
		components = append(components, state.DeployedComponent{
			Name:               component.Name,
			Status:             state.ComponentStatusSucceeded, //nolint:staticcheck // Legacy status remains persisted for compatibility.
			ObservedGeneration: 1,
		})
	}
	deployed, err := state.NewDeployedPackage(pkg, digest, config.CLIVersion, components, 1, state.WithPackageNamespaceOverride(deployConfig.NamespaceOverride))
	if err != nil {
		return err
	}
	deployed.SetDeployConfig(deployConfig)
	return cluster.ValidateDeployedPackageSecretSize(*deployed)
}
