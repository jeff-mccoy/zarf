// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2021-Present The Zarf Authors

// Package cmd contains the CLI commands for Zarf.
package cmd

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/AlecAivazis/survey/v2"
	goyaml "github.com/goccy/go-yaml"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"
	internalv1alpha1 "github.com/zarf-dev/zarf/src/internal/api/v1alpha1"
	"github.com/zarf-dev/zarf/src/pkg/helpers"
	"oras.land/oras-go/v2/registry"

	"github.com/zarf-dev/zarf/src/api"
	"github.com/zarf-dev/zarf/src/api/convert"
	"github.com/zarf-dev/zarf/src/api/v1alpha1"
	"github.com/zarf-dev/zarf/src/api/v1beta1"
	"github.com/zarf-dev/zarf/src/config"
	"github.com/zarf-dev/zarf/src/config/lang"
	"github.com/zarf-dev/zarf/src/internal/cli/selection"
	"github.com/zarf-dev/zarf/src/pkg/cluster"
	"github.com/zarf-dev/zarf/src/pkg/images"
	"github.com/zarf-dev/zarf/src/pkg/lint"
	"github.com/zarf-dev/zarf/src/pkg/logger"
	"github.com/zarf-dev/zarf/src/pkg/message"
	"github.com/zarf-dev/zarf/src/pkg/packager"
	"github.com/zarf-dev/zarf/src/pkg/packager/filters"
	"github.com/zarf-dev/zarf/src/pkg/packager/layout"
	"github.com/zarf-dev/zarf/src/pkg/signing"
	"github.com/zarf-dev/zarf/src/pkg/state"
	"github.com/zarf-dev/zarf/src/pkg/utils"
	"github.com/zarf-dev/zarf/src/pkg/zoci"
)

func newPackageCommand(architecture *architectureOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "package",
		Aliases: []string{"p"},
		Short:   lang.CmdPackageShort,
	}

	v := getViper()

	cmd.AddCommand(newPackageCreateCommand(v, architecture))
	cmd.AddCommand(newPackageDeployCommand(v, architecture))
	cmd.AddCommand(newPackageMirrorResourcesCommand(v, architecture))
	cmd.AddCommand(newPackageInspectCommand(v, architecture))
	cmd.AddCommand(newPackageRemoveCommand(v, architecture))
	cmd.AddCommand(newPackageListCommand())
	cmd.AddCommand(newPackagePublishCommand(v, architecture))
	cmd.AddCommand(newPackagePullCommand(v, architecture))
	cmd.AddCommand(newPackageSignCommand(v, architecture))
	cmd.AddCommand(newPackageVerifyCommand(v, architecture))

	return cmd
}

// flagGroupAnnotation is the pflag annotation key used to assign a flag to a named
// usage section. Flags carrying this annotation are rendered under their group title
// by the custom usage template instead of the default "Flags:" block.
const flagGroupAnnotation = "zarf_flag_group"

// signingFlagGroupTitle is the usage section title for package signing flags.
const signingFlagGroupTitle = "Signing Flags"

// verifyFlagGroupTitle is the usage section title for package verification flags.
const verifyFlagGroupTitle = "Verification Flags"

// annotateFlagGroup tags every flag in fs with the given usage-section title.
func annotateFlagGroup(fs *pflag.FlagSet, title string) {
	fs.VisitAll(func(f *pflag.Flag) {
		err := fs.SetAnnotation(f.Name, flagGroupAnnotation, []string{title})
		if err != nil {
			panic(err)
		}
	})
}

// packageVerifyFlags holds all package signature and keyless verification flags.
// Embed this in any command options struct that performs a package load operation.
// To add a new verification flag in the future, add the field here and register it
// in newVerifyFlagSet / newKeylessVerifyFlagSet, then update buildVerifyBlobOptions.
type packageVerifyFlags struct {
	publicKeyPath               string
	verify                      verifyMode
	certificateIdentity         string
	certificateIdentityRegexp   string
	certificateOIDCIssuer       string
	certificateOIDCIssuerRegexp string
	trustedRoot                 string
	insecureIgnoreTlog          bool
	useSignedTimestamps         bool
}

// packageSigningFlags holds signing configuration shared by package and component producers.
type packageSigningFlags struct {
	signingKeyPath     string
	signingKeyPassword string
	keyless            bool
	identityToken      string
	fulcioURL          string
	fulcioAuthFlow     string
	oidcIssuer         string
	oidcClientID       string
	rekorURL           string
	tlogUpload         bool
	tsaServerURL       string
}

type packageSigningViperKeys struct {
	signingKey, signingKeyPassword, keyless, identityToken, fulcioURL, fulcioAuthFlow, oidcIssuer, oidcClientID, rekorURL, tlogUpload, tsaServerURL string
}

func newSigningFlagSet(v *viper.Viper, f *packageSigningFlags, keys packageSigningViperKeys, signingKeyUsage, signingKeyPasswordUsage string) *pflag.FlagSet {
	fs := pflag.NewFlagSet("signing", pflag.ContinueOnError)
	fs.StringVar(&f.signingKeyPath, "signing-key", v.GetString(keys.signingKey), signingKeyUsage)
	fs.StringVar(&f.signingKeyPassword, "signing-key-pass", v.GetString(keys.signingKeyPassword), signingKeyPasswordUsage)
	fs.BoolVar(&f.keyless, "keyless", v.GetBool(keys.keyless), lang.CmdPackageSignFlagKeyless)
	fs.StringVar(&f.identityToken, "identity-token", v.GetString(keys.identityToken), lang.CmdPackageSignFlagIdentityToken)
	fs.StringVar(&f.fulcioURL, "fulcio-url", v.GetString(keys.fulcioURL), lang.CmdPackageSignFlagFulcioURL)
	fs.StringVar(&f.fulcioAuthFlow, "fulcio-auth-flow", v.GetString(keys.fulcioAuthFlow), lang.CmdPackageSignFlagFulcioAuthFlow)
	fs.StringVar(&f.oidcIssuer, "oidc-issuer", v.GetString(keys.oidcIssuer), lang.CmdPackageSignFlagOIDCIssuer)
	fs.StringVar(&f.oidcClientID, "oidc-client-id", v.GetString(keys.oidcClientID), lang.CmdPackageSignFlagOIDCClientID)
	fs.StringVar(&f.rekorURL, "rekor-url", v.GetString(keys.rekorURL), lang.CmdPackageSignFlagRekorURL)
	fs.BoolVar(&f.tlogUpload, "tlog-upload", v.GetBool(keys.tlogUpload), lang.CmdPackageSignFlagTlogUpload)
	fs.StringVar(&f.tsaServerURL, "tsa-server-url", v.GetString(keys.tsaServerURL), lang.CmdPackageSignFlagTSAServerURL)
	return fs
}

func (f *packageSigningFlags) buildSignBlobOptions(cmd *cobra.Command, v *viper.Viper, tlogUploadKey string, overwrite, skipConfirmation bool) *signing.SignBlobOptions {
	if !f.keyless && f.signingKeyPath == "" && f.identityToken == "" {
		return nil
	}

	opts := signing.DefaultSignBlobOptions()
	opts.Key = f.signingKeyPath
	opts.Password = f.signingKeyPassword
	opts.Fulcio.IdentityToken = f.identityToken
	opts.Fulcio.URL = f.fulcioURL
	opts.Fulcio.AuthFlow = f.fulcioAuthFlow
	opts.OIDC.Issuer = f.oidcIssuer
	opts.OIDC.ClientID = f.oidcClientID
	opts.Rekor.URL = f.rekorURL
	opts.TlogUpload = f.resolveTlogUpload(cmd, v, tlogUploadKey)
	opts.TSAServerURL = f.tsaServerURL
	opts.Overwrite = overwrite
	opts.SkipConfirmation = skipConfirmation
	return &opts
}

func (f *packageSigningFlags) buildSignManifestOptions(cmd *cobra.Command, v *viper.Viper, tlogUploadKey string, skipConfirmation bool) signing.SignManifestOptions {
	opts := signing.DefaultSignManifestOptions()
	opts.Key = f.signingKeyPath
	opts.Password = f.signingKeyPassword
	opts.IdentityToken = f.identityToken
	opts.FulcioURL = f.fulcioURL
	opts.FulcioAuthFlow = f.fulcioAuthFlow
	opts.OIDCIssuer = f.oidcIssuer
	opts.OIDCClientID = f.oidcClientID
	opts.RekorURL = f.rekorURL
	opts.TlogUpload = f.resolveTlogUpload(cmd, v, tlogUploadKey)
	opts.TSAServerURL = f.tsaServerURL
	opts.SkipConfirmation = skipConfirmation
	return opts
}

// resolveTlogUpload applies the safe keyless default and warns when the resulting
// signature has no timestamp anchor.
func (f *packageSigningFlags) resolveTlogUpload(cmd *cobra.Command, v *viper.Viper, tlogUploadKey string) bool {
	tlogExplicit := v.IsSet(tlogUploadKey)
	if cmd != nil {
		tlogExplicit = tlogExplicit || cmd.Flags().Changed("tlog-upload")
	}
	tlogUpload := f.tlogUpload
	if f.keyless && !tlogExplicit {
		tlogUpload = true
	}
	if f.keyless && !tlogUpload && f.tsaServerURL == "" {
		warnCtx := context.Background()
		if cmd != nil {
			warnCtx = cmd.Context()
		}
		logger.From(warnCtx).Warn(lang.CmdPackageSignNoTimestampAnchorWarn)
	}
	return tlogUpload
}

func (f *packageSigningFlags) validateSigningMode() error {
	if f.keyless && f.signingKeyPath != "" {
		return errors.New("--keyless cannot be used with --signing-key")
	}
	if !f.keyless && f.signingKeyPath == "" {
		return errors.New("--signing-key is required (or pass --keyless for Sigstore keyless flow)")
	}
	return nil
}

type packageCreateOptions struct {
	*architectureOptions
	confirm                 bool
	output                  string
	differentialPackagePath string
	setVariables            map[string]string
	sbomOutput              string
	skipSBOM                bool
	maxPackageSizeMB        int
	registryOverrides       []string
	flavor                  string
	ociConcurrency          int
	skipVersionCheck        bool
	withBuildMachineInfo    bool
	packageSigningFlags
	sourceRegistryTLS      registryTLSFiles
	destinationRegistryTLS registryTLSFiles
}

func newPackageCreateCommand(v *viper.Viper, architecture *architectureOptions) *cobra.Command {
	o := &packageCreateOptions{architectureOptions: architecture}

	cmd := &cobra.Command{
		Use:     "create [ PATH ]",
		Aliases: []string{"c"},
		Args:    cobra.MaximumNArgs(1),
		Short:   lang.CmdPackageCreateShort,
		Long:    lang.CmdPackageCreateLong,
		RunE: func(cmd *cobra.Command, args []string) error {
			return o.run(cmd, args)
		},
	}

	// Always require confirm flag (no viper)
	cmd.Flags().BoolVarP(&o.confirm, "confirm", "c", false, lang.CmdPackageCreateFlagConfirm)
	cmd.Flags().IntVar(&o.ociConcurrency, "oci-concurrency", v.GetInt(VPkgOCIConcurrency), lang.CmdPackageFlagConcurrency)

	cmd.Flags().StringVarP(&o.output, "output", "o", v.GetString(VPkgCreateOutput), lang.CmdPackageCreateFlagOutput)

	cmd.Flags().StringVar(&o.differentialPackagePath, "differential", v.GetString(VPkgCreateDifferential), lang.CmdPackageCreateFlagDifferential)
	cmd.Flags().StringToStringVar(&o.setVariables, "set", v.GetStringMapString(VPkgCreateSet), lang.CmdPackageCreateFlagSetPkgTmpl)
	cmd.Flags().StringVar(&o.sbomOutput, "sbom-out", v.GetString(VPkgCreateSbomOutput), lang.CmdPackageCreateFlagSbomOut)
	cmd.Flags().BoolVar(&o.skipSBOM, "skip-sbom", v.GetBool(VPkgCreateSkipSbom), lang.CmdPackageCreateFlagSkipSbom)
	cmd.Flags().IntVarP(&o.maxPackageSizeMB, "max-package-size", "m", v.GetInt(VPkgCreateMaxPackageSize), lang.CmdPackageCreateFlagMaxPackageSize)
	cmd.Flags().StringSliceVar(&o.registryOverrides, "registry-override", GetStringSlice(v, VPkgCreateRegistryOverride), lang.CmdPackageCreateFlagRegistryOverride)
	cmd.Flags().StringVarP(&o.flavor, "flavor", "f", v.GetString(VPkgCreateFlavor), lang.CmdPackageCreateFlagFlavor)
	cmd.Flags().BoolVar(&o.skipVersionCheck, "skip-version-check", false, "Ignore version requirements when deploying the package")
	_ = cmd.Flags().MarkHidden("skip-version-check")

	signingFlags := newSigningFlagSet(v, &o.packageSigningFlags, packageSigningViperKeys{
		signingKey:         VPkgCreateSigningKey,
		signingKeyPassword: VPkgCreateSigningKeyPassword,
		keyless:            VPkgCreateKeyless,
		identityToken:      VPkgCreateIdentityToken,
		fulcioURL:          VPkgCreateFulcioURL,
		fulcioAuthFlow:     VPkgCreateFulcioAuthFlow,
		oidcIssuer:         VPkgCreateOIDCIssuer,
		oidcClientID:       VPkgCreateOIDCClientID,
		rekorURL:           VPkgCreateRekorURL,
		tlogUpload:         VPkgCreateTlogUpload,
		tsaServerURL:       VPkgCreateTSAServerURL,
	}, lang.CmdPackageCreateFlagSigningKey, lang.CmdPackageCreateFlagSigningKeyPassword)
	annotateFlagGroup(signingFlags, signingFlagGroupTitle)
	cmd.Flags().AddFlagSet(signingFlags)

	cmd.Flags().BoolVar(&o.withBuildMachineInfo, "with-build-machine-info", v.GetBool(VPkgCreateWithBuildMachineInfo), lang.CmdPackageCreateFlagWithBuildMachineInfo)

	cmd.MarkFlagsMutuallyExclusive("keyless", "signing-key")

	addSourceRegistryTLSFlags(cmd, v, &o.sourceRegistryTLS)
	addDestinationRegistryTLSFlags(cmd, v, &o.destinationRegistryTLS)
	return cmd
}

// Converts registry overrides to a structured type.
// The result will be sorted in descending order.
// Descending order guarantees the longest prefix will be sorted toward the beginning.
//
// Input is of the following form:
// []string{"docker.io/library=docker.example.com", "docker.io=docker.example.com"}
func parseRegistryOverrides(overrides []string) ([]images.RegistryOverride, error) {
	result := make([]images.RegistryOverride, len(overrides))
	for i, mapping := range overrides {
		source, override, found := strings.Cut(mapping, "=")
		if !found {
			return nil, fmt.Errorf("registry override missing '=': %s", mapping)
		}

		if source == "" {
			return nil, fmt.Errorf("registry override missing source: %s", mapping)
		}

		if override == "" {
			return nil, fmt.Errorf("registry override missing value: %s", mapping)
		}

		if index := slices.IndexFunc(result, func(existing images.RegistryOverride) bool {
			return existing.Source == source
		}); index >= 0 {
			return nil, fmt.Errorf("registry override has duplicate source: existing index %d, new index %d, source %s", index, i, source)
		}

		result[i].Source = source
		result[i].Override = override
	}

	// We sort these now at parse time so they are handled correctly throughout execution.
	slices.SortFunc(result, func(a images.RegistryOverride, b images.RegistryOverride) int {
		return -strings.Compare(a.Source, b.Source)
	})

	return result, nil
}

func (o *packageCreateOptions) run(cmd *cobra.Command, args []string) error {
	ctx := cmd.Context()
	l := logger.From(ctx)
	basePath, err := setBaseDirectory(args)
	if err != nil {
		return err
	}

	v := getViper()
	signOpts := o.buildSignBlobOptions(cmd, v, VPkgCreateTlogUpload, false, o.confirm)
	if signOpts != nil {
		if err := o.validateSigningMode(); err != nil {
			return err
		}
	}

	o.setVariables = helpers.TransformAndMergeMap(v.GetStringMapString(VPkgCreateSet), o.setVariables, strings.ToUpper)
	overrides, err := parseRegistryOverrides(o.registryOverrides)
	if err != nil {
		return fmt.Errorf("error parsing registry override: %w", err)
	}
	l.Debug("parsed registry overrides", "overrides", overrides)

	cachePath, err := getCachePath(ctx)
	if err != nil {
		return err
	}
	sourceTLS, err := o.sourceRegistryTLS.readForPackageSource(o.differentialPackagePath)
	if err != nil {
		return fmt.Errorf("differential package: %w", err)
	}
	destinationTLS, err := o.destinationRegistryTLS.readForOCI(o.output)
	if err != nil {
		return fmt.Errorf("output registry: %w", err)
	}
	opt := packager.CreateOptions{
		SourceRegistryTLS:       sourceTLS,
		DestinationRegistryTLS:  destinationTLS,
		Architecture:            o.selectedArchitecture(),
		Flavor:                  o.flavor,
		RegistryOverrides:       overrides,
		SignBlobOptions:         signOpts,
		SetVariables:            o.setVariables,
		MaxPackageSizeMB:        o.maxPackageSizeMB,
		SBOMOut:                 o.sbomOutput,
		SkipSBOM:                o.skipSBOM,
		OCIConcurrency:          o.ociConcurrency,
		DifferentialPackagePath: o.differentialPackagePath,
		RemoteOptions:           defaultRemoteOptions(),
		CachePath:               cachePath,
		IsInteractive:           !o.confirm,
		SkipVersionCheck:        o.skipVersionCheck,
		WithBuildMachineInfo:    o.withBuildMachineInfo,
	}
	pkgPath, err := packager.Create(ctx, basePath, o.output, opt)
	// NOTE(mkcp): LintErrors are rendered with a table
	var lintErr *lint.LintError
	if errors.As(err, &lintErr) {
		PrintFindings(ctx, lintErr)
	}
	if err != nil {
		return fmt.Errorf("failed to create package: %w", err)
	}
	l.Debug("package created", "path", pkgPath)
	return nil
}

type packageDeployOptions struct {
	*architectureOptions
	valuesFiles                []string
	namespaceOverride          string
	confirm                    bool
	takeOwnership              bool
	connected                  bool
	forceConflicts             bool
	timeout                    time.Duration
	retries                    int
	setVariables               map[string]string
	setValues                  map[string]string
	optionalComponents         string
	shasum                     string
	skipValuesSchemaValidation bool
	skipArchitectureCheck      bool
	skipVersionCheck           bool
	ociConcurrency             int
	packageVerifyFlags
	sourceRegistryTLS registryTLSFiles
}

func newPackageDeployCommand(v *viper.Viper, architecture *architectureOptions) *cobra.Command {
	o := &packageDeployOptions{architectureOptions: architecture}

	cmd := &cobra.Command{
		Use:     "deploy [ PACKAGE_SOURCE ]",
		Aliases: []string{"d"},
		Short:   lang.CmdPackageDeployShort,
		Long:    lang.CmdPackageDeployLong,
		Example: lang.CmdPackageDeployExample,
		Args:    cobra.MaximumNArgs(1),
		PreRunE: o.preRunE,
		RunE:    o.run,
	}

	// Always require confirm flag (no viper)
	cmd.Flags().BoolVarP(&o.confirm, "confirm", "c", false, lang.CmdPackageDeployFlagConfirm)
	cmd.Flags().IntVar(&o.ociConcurrency, "oci-concurrency", v.GetInt(VPkgOCIConcurrency), lang.CmdPackageFlagConcurrency)

	// Always require take-ownership flag (no viper)
	cmd.Flags().BoolVar(&o.takeOwnership, "take-ownership", false, lang.CmdPackageDeployFlagTakeOwnership)
	cmd.Flags().BoolVar(&o.connected, "connected", v.GetBool(VPkgDeployConnected), lang.CmdPackageDeployFlagConnected)
	cmd.Flags().BoolVar(&o.forceConflicts, "force-conflicts", false, lang.CmdPackageDeployFlagForceConflicts)
	cmd.Flags().DurationVar(&o.timeout, "timeout", v.GetDuration(VPkgDeployTimeout), lang.CmdPackageDeployFlagTimeout)

	cmd.Flags().StringSliceVarP(&o.valuesFiles, "values", "v", GetStringSlice(v, VPkgDeployValues), lang.CmdPackageDeployFlagValuesFiles)
	cmd.Flags().IntVar(&o.retries, "retries", v.GetInt(VPkgRetries), lang.CmdPackageFlagRetries)
	cmd.Flags().StringToStringVar(&o.setVariables, "set-variables", v.GetStringMapString(VPkgDeploySet), lang.CmdPackageDeployFlagSetVariables)
	cmd.Flags().StringToStringVar(&o.setValues, "set-values", v.GetStringMapString(VPkgDeploySetValues), lang.CmdPackageDeployFlagSetValues)
	cmd.Flags().StringVar(&o.optionalComponents, "components", v.GetString(VPkgDeployComponents), lang.CmdPackageDeployFlagComponents)
	cmd.Flags().StringVar(&o.shasum, "shasum", v.GetString(VPkgDeployShasum), lang.CmdPackageDeployFlagShasum)
	cmd.Flags().StringVarP(&o.namespaceOverride, "namespace", "n", v.GetString(VPkgDeployNamespace), lang.CmdPackageDeployFlagNamespace)
	cmd.Flags().BoolVar(&o.skipValuesSchemaValidation, "skip-values-schema-validation", false, lang.CmdPackageDeployFlagSkipValuesSchema)
	cmd.Flags().BoolVar(&o.skipArchitectureCheck, "skip-architecture-check", false, lang.CmdPackageDeployFlagSkipArchitectureCheck)
	cmd.Flags().BoolVar(&o.skipVersionCheck, "skip-version-check", false, "Ignore version requirements when deploying the package")
	_ = cmd.Flags().MarkHidden("skip-version-check")
	addVerifyFlags(cmd, v, &o.packageVerifyFlags)
	addSourceRegistryTLSFlags(cmd, v, &o.sourceRegistryTLS)
	return cmd
}

func (o *packageDeployOptions) run(cmd *cobra.Command, args []string) (err error) {
	ctx := cmd.Context()
	packageSource, err := choosePackage(ctx, args)
	if err != nil {
		return err
	}

	v := getViper()

	// Merge variables
	o.setVariables = helpers.TransformAndMergeMap(
		v.GetStringMapString(VPkgDeploySet),
		o.setVariables,
		strings.ToUpper,
	)

	o.setValues = mergeMap(v.GetStringMapString(VPkgDeploySetValues), o.setValues)
	values, err := parseValues(ctx, o.valuesFiles, o.setValues)
	if err != nil {
		return err
	}

	cachePath, err := getCachePath(ctx)
	if err != nil {
		return err
	}

	connectivity := state.PackageConnectivityAirGap
	if o.connected {
		connectivity = state.PackageConnectivityConnected
	}

	optionalComponents, err := filters.NormalizeComponentSelectors(o.optionalComponents)
	if err != nil {
		return err
	}
	filter := filters.Empty()
	if o.confirm {
		filter = filters.Combine(
			filters.ByLocalOS(runtime.GOOS),
			filters.ForDeploy(optionalComponents),
		)
	}

	registryTLS, err := o.sourceRegistryTLS.readForPackageSource(packageSource)
	if err != nil {
		return err
	}

	loadOpt := packager.LoadOptions{
		Shasum:               o.shasum,
		VerifyBlobOptions:    o.buildVerifyBlobOptions(cmd, v),
		VerificationStrategy: o.verify.toStrategy(),
		Filter:               filter,
		Architecture:         o.selectedArchitecture(),
		OCIConcurrency:       o.ociConcurrency,
		RemoteOptions:        defaultRemoteOptions(),
		RegistryTLS:          registryTLS,
		CachePath:            cachePath,
		Connected:            o.connected,
	}
	pkgLayout, err := packager.LoadPackage(ctx, packageSource, loadOpt)
	if err != nil {
		return fmt.Errorf("unable to load package: %w", err)
	}
	defer func() {
		err = errors.Join(err, pkgLayout.Cleanup())
	}()

	deployOpts := packager.DeployOptions{
		Values:                     values,
		SetVariables:               o.setVariables,
		NamespaceOverride:          o.namespaceOverride,
		Connectivity:               connectivity,
		Source:                     packageSource,
		TakeOwnership:              o.takeOwnership,
		ForceConflicts:             o.forceConflicts,
		Timeout:                    o.timeout,
		Retries:                    o.retries,
		OCIConcurrency:             o.ociConcurrency,
		RemoteOptions:              defaultRemoteOptions(),
		IsInteractive:              !o.confirm,
		SkipValuesSchemaValidation: o.skipValuesSchemaValidation,
		SkipArchitectureCheck:      o.skipArchitectureCheck,
		SkipVersionCheck:           o.skipVersionCheck,
	}

	deployedComponents, err := deploy(ctx, pkgLayout, deployOpts, optionalComponents)
	if err != nil {
		return err
	}

	if pkgLayout.Definition().IsInitConfig() {
		return nil
	}
	connectStrings := state.ConnectStrings{}
	for _, comp := range deployedComponents {
		for _, chart := range comp.InstalledCharts {
			for k, v := range chart.ConnectStrings {
				connectStrings[k] = v
			}
		}
	}
	printConnectStringTable(connectStrings)
	return nil
}

func deploy(ctx context.Context, pkgLayout *layout.PackageLayout, opts packager.DeployOptions, optionalComponents string) ([]state.DeployedComponent, error) {
	if err := opts.Validate(pkgLayout.Definition()); err != nil {
		return nil, err
	}
	// Intentionally duplicate the deploy override logic here to allow us to render the updated package in confirm below.
	if opts.NamespaceOverride != "" {
		if err := pkgLayout.OverrideNamespace(opts.NamespaceOverride); err != nil {
			return nil, err
		}
	}
	if err := confirmDeploy(ctx, pkgLayout, opts.SetVariables, opts.IsInteractive, opts.Connectivity.IsConnected()); err != nil {
		return nil, err
	}
	if opts.IsInteractive {
		if optionalComponents == "" {
			pkg, err := filters.Apply(pkgLayout.Definition(), filters.ByLocalOS(runtime.GOOS))
			if err != nil {
				return nil, err
			}
			optionalComponents, err = selection.DeploymentSelectors(pkg)
			if err != nil {
				return nil, err
			}
		}
		if err := pkgLayout.Filter(filters.Combine(filters.ByLocalOS(runtime.GOOS), filters.ForDeploy(optionalComponents))); err != nil {
			return nil, err
		}
	}

	result, err := packager.Deploy(ctx, pkgLayout, opts)
	if err != nil {
		return nil, fmt.Errorf("failed to deploy package: %w", err)
	}

	return result.DeployedComponents, nil
}

func confirmDeploy(ctx context.Context, pkgLayout *layout.PackageLayout, setVariables map[string]string, isInteractive bool, connected bool) (err error) {
	l := logger.From(ctx)
	pkg := pkgLayout.Definition()

	displayPkg := pkg
	// Operate on temp package so IsSbomAble still works
	if connected || pkg.Metadata.YOLO {
		displayPkg.Components = slices.Clone(pkg.Components)
		displayPkg.RemoveImages()
		displayPkg.RemoveRepositories()
	}
	displayPackage, err := packageForDisplay(displayPkg)
	if err != nil {
		return err
	}
	err = utils.ColorPrintYAML(displayPackage, getPackageYAMLHints(pkg, setVariables), false)
	if err != nil {
		return fmt.Errorf("unable to print package definition: %w", err)
	}

	if len(pkg.Attachments) > 0 {
		l.Info("documentation available for this package - use 'zarf package inspect documentation' to view")
	}

	if pkg.IsSBOMAble() && !pkgLayout.ContainsSBOM() {
		l.Warn("this package does NOT contain an SBOM. If you require an SBOM, the package must be built without the --skip-sbom flag")
	}
	if pkgLayout.ContainsSBOM() && isInteractive {
		cwd, err := os.Getwd()
		if err != nil {
			return err
		}
		SBOMPath := filepath.Join(cwd, "zarf-sbom")
		err = pkgLayout.GetSBOM(ctx, SBOMPath, nil)
		if err != nil {
			return err
		}
		defer func() {
			err = errors.Join(err, os.RemoveAll(SBOMPath))
		}()
		l.Info("this package has SBOMs available for review in a temporary directory", "directory", SBOMPath)
	}

	if !isInteractive {
		return nil
	}

	prompt := &survey.Confirm{
		Message: "Deploy this Zarf package?",
	}
	var confirm bool
	if err := survey.AskOne(prompt, &confirm); err != nil || !confirm {
		return fmt.Errorf("deployment cancelled")
	}

	return nil
}

// packageForDisplay converts a package to its authored API version for user-facing serialization.
func packageForDisplay(pkg api.Package) (any, error) {
	switch pkg.GetAPIVersion() {
	case v1alpha1.APIVersion:
		return convert.PackageToV1alpha1(pkg), nil
	case v1beta1.APIVersion:
		return convert.PackageToV1beta1(pkg), nil
	default:
		return nil, fmt.Errorf("unsupported package apiVersion %q", pkg.GetAPIVersion())
	}
}

func getPackageYAMLHints(pkg api.Package, setVariables map[string]string) map[string]string {
	hints := map[string]string{}

	for _, variable := range pkg.Variables {
		value, present := setVariables[variable.Name]
		if !present {
			value = fmt.Sprintf("'%s' (default)", helpers.Truncate(variable.Default, 20, false))
		} else {
			value = fmt.Sprintf("'%s'", helpers.Truncate(value, 20, false))
		}
		if variable.Sensitive {
			value = "'**sanitized**'"
		}
		hints = utils.AddRootListHint(hints, "name", variable.Name, fmt.Sprintf("currently set to %s", value))
	}

	return hints
}

type packageMirrorResourcesOptions struct {
	*architectureOptions
	mirrorImages       bool
	mirrorRepos        bool
	confirm            bool
	shasum             string
	noImgChecksum      bool
	retries            int
	optionalComponents string
	gitServer          state.GitServerInfo
	registryInfo       state.RegistryInfo
	ociConcurrency     int
	packageVerifyFlags
	sourceRegistryTLS registryTLSFiles
}

func newPackageMirrorResourcesCommand(v *viper.Viper, architecture *architectureOptions) *cobra.Command {
	o := &packageMirrorResourcesOptions{architectureOptions: architecture}

	cmd := &cobra.Command{
		Use:     "mirror-resources [ PACKAGE_SOURCE ]",
		Aliases: []string{"mr"},
		Short:   lang.CmdPackageMirrorShort,
		Long:    lang.CmdPackageMirrorLong,
		Example: lang.CmdPackageMirrorExample,
		Args:    cobra.MaximumNArgs(1),
		PreRunE: o.preRunE,
		RunE:    o.run,
	}

	// Init package variable defaults that are non-zero values
	// NOTE: these are not in setDefaults so that zarf tools update-creds does not erroneously update values back to the default
	v.SetDefault(VInitGitPushUser, state.ZarfGitPushUser)
	v.SetDefault(VInitRegistryPushUser, state.ZarfRegistryPushUser)

	// Always require confirm flag (no viper)
	cmd.Flags().BoolVarP(&o.confirm, "confirm", "c", false, lang.CmdPackageDeployFlagConfirm)
	cmd.Flags().IntVar(&o.ociConcurrency, "oci-concurrency", v.GetInt(VPkgOCIConcurrency), lang.CmdPackageFlagConcurrency)

	cmd.Flags().StringVar(&o.shasum, "shasum", "", lang.CmdPackagePullFlagShasum)
	cmd.Flags().BoolVar(&o.noImgChecksum, "no-img-checksum", false, lang.CmdPackageMirrorFlagNoChecksum)

	addVerifyFlags(cmd, v, &o.packageVerifyFlags)

	cmd.Flags().IntVar(&o.retries, "retries", v.GetInt(VPkgRetries), lang.CmdPackageFlagRetries)
	cmd.Flags().StringVar(&o.optionalComponents, "components", v.GetString(VPkgDeployComponents), lang.CmdPackageMirrorFlagComponents)

	// Flags for using an external Git server
	cmd.Flags().StringVar(&o.gitServer.Address, "git-url", v.GetString(VInitGitURL), lang.CmdInitFlagGitURL)
	cmd.Flags().StringVar(&o.gitServer.PushUsername, "git-push-username", v.GetString(VInitGitPushUser), lang.CmdInitFlagGitPushUser)
	cmd.Flags().StringVar(&o.gitServer.PushPassword, "git-push-password", v.GetString(VInitGitPushPass), lang.CmdInitFlagGitPushPass)

	// Flags for using an external registry
	cmd.Flags().StringVar(&o.registryInfo.Address, "registry-url", v.GetString(VInitRegistryURL), lang.CmdInitFlagRegURL)
	cmd.Flags().StringVar(&o.registryInfo.PushUsername, "registry-push-username", v.GetString(VInitRegistryPushUser), lang.CmdInitFlagRegPushUser)
	cmd.Flags().StringVar(&o.registryInfo.PushPassword, "registry-push-password", v.GetString(VInitRegistryPushPass), lang.CmdInitFlagRegPushPass)

	// Flags for specifying which resources to mirror
	cmd.Flags().BoolVar(&o.mirrorImages, "images", false, "mirror only the images")
	cmd.Flags().BoolVar(&o.mirrorRepos, "repos", false, "mirror only the git repositories")
	cmd.MarkFlagsMutuallyExclusive("images", "repos")

	addSourceRegistryTLSFlags(cmd, v, &o.sourceRegistryTLS)
	return cmd
}

func (o *packageMirrorResourcesOptions) preRunE(cmd *cobra.Command, args []string) error {
	if err := o.packageVerifyFlags.preRunE(cmd, args); err != nil {
		return err
	}

	// post flag validation - perform both if neither were set
	if !o.mirrorImages && !o.mirrorRepos {
		o.mirrorImages = true
		o.mirrorRepos = true
	}
	return nil
}

func (o *packageMirrorResourcesOptions) run(cmd *cobra.Command, args []string) (err error) {
	ctx := cmd.Context()

	src, err := choosePackage(ctx, args)
	if err != nil {
		return err
	}
	filter := filters.Combine(
		filters.ByLocalOS(runtime.GOOS),
		filters.BySelectState(o.optionalComponents),
	)

	cachePath, err := getCachePath(ctx)
	if err != nil {
		return err
	}

	v := getViper()
	registryTLS, err := o.sourceRegistryTLS.readForPackageSource(src)
	if err != nil {
		return err
	}

	loadOpt := packager.LoadOptions{
		Shasum:               o.shasum,
		VerifyBlobOptions:    o.buildVerifyBlobOptions(cmd, v),
		VerificationStrategy: o.verify.toStrategy(),
		Filter:               filter,
		Architecture:         o.selectedArchitecture(),
		OCIConcurrency:       o.ociConcurrency,
		RemoteOptions:        defaultRemoteOptions(),
		RegistryTLS:          registryTLS,
		CachePath:            cachePath,
	}
	pkgLayout, err := packager.LoadPackage(ctx, src, loadOpt)
	if err != nil {
		return err
	}
	internalv1alpha1.WarnIfDeprecated(ctx, pkgLayout.Definition())
	defer func() {
		// Cleanup package files
		err = errors.Join(err, pkgLayout.Cleanup())
	}()

	images, repos := 0, 0
	// Let's count the images and repos in the package
	for _, component := range pkgLayout.Definition().Components {
		images += len(component.GetImages())
		repos += len(component.Repositories)
	}
	logger.From(ctx).Debug("package contains images and repos", "images", images, "repos", repos)

	// We don't yet know if the targets are internal or external
	c, _ := cluster.New(ctx) //nolint:errcheck

	if images == 0 && o.mirrorImages {
		logger.From(ctx).Warn("no images found in package to mirror")
	}

	if o.mirrorImages && images > 0 {
		logger.From(ctx).Info("mirroring images", "images", images)
		if o.registryInfo.Address == "" {
			// if empty flag & zarf state available - execute
			// otherwise return error
			if c == nil {
				return fmt.Errorf("no cluster connection detected - unable to obtain state")
			}
			state, err := c.LoadState(ctx)
			if err != nil {
				return fmt.Errorf("no registry URL provided and no zarf state found")
			}
			logger.From(ctx).Debug("no registry URL provided, using zarf state", "address", state.RegistryInfo.Address)
			o.registryInfo = state.RegistryInfo
		}
		mirrorOpt := packager.ImagePushOptions{
			Cluster:         c,
			NoImageChecksum: o.noImgChecksum,
			Retries:         o.retries,
			OCIConcurrency:  o.ociConcurrency,
			RemoteOptions:   defaultRemoteOptions(),
		}
		err = packager.PushImagesToRegistry(ctx, pkgLayout, o.registryInfo, mirrorOpt)
		if err != nil {
			return err
		}
	}

	if repos == 0 && o.mirrorRepos {
		logger.From(ctx).Warn("no git repositories found in package to mirror")
	}

	if o.mirrorRepos && repos > 0 {
		logger.From(ctx).Info("mirroring repos", "repos", repos)
		if o.gitServer.Address == "" {
			if c == nil {
				return fmt.Errorf("no cluster connection detected - unable to obtain state")
			}
			state, err := c.LoadState(ctx)
			if err != nil {
				return fmt.Errorf("no git URL provided and no zarf state found")
			}
			logger.From(ctx).Debug("no git URL provided, using zarf state", "address", state.GitServer.Address)
			o.gitServer = state.GitServer
		}

		mirrorOpt := packager.RepoPushOptions{
			Cluster: c,
			Retries: o.retries,
		}
		err = packager.PushReposToRepository(ctx, pkgLayout, o.gitServer, mirrorOpt)
		if err != nil {
			return err
		}
	}
	return nil
}

func newPackageInspectCommand(v *viper.Viper, architecture *architectureOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "inspect",
		Aliases: []string{"i"},
		Short:   lang.CmdPackageInspectShort,
		Args: func(_ *cobra.Command, args []string) error {
			if len(args) > 0 {
				return fmt.Errorf("'zarf package inspect' requires a subcommand; did you mean 'zarf package inspect definition %s'?", args[0])
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cmd.Help()
		},
	}

	cmd.AddCommand(newPackageInspectSBOMCommand(v, architecture))
	cmd.AddCommand(newPackageInspectImagesCommand(v, architecture))
	cmd.AddCommand(newPackageInspectManifestsCommand(v, architecture))
	cmd.AddCommand(newPackageInspectDefinitionCommand(v, architecture))
	cmd.AddCommand(newPackageInspectValuesFilesCommand(v, architecture))
	cmd.AddCommand(newPackageInspectDocumentationCommand(v, architecture))
	cmd.AddCommand(newPackageInspectDigestCommand(v, architecture))
	return cmd
}

type packageInspectDigestOptions struct {
	*architectureOptions
	namespaceOverride string
	sourceRegistryTLS registryTLSFiles
}

func newPackageInspectDigestCommand(v *viper.Viper, architecture *architectureOptions) *cobra.Command {
	o := &packageInspectDigestOptions{architectureOptions: architecture}
	cmd := &cobra.Command{
		Use:     "digest [ PACKAGE_SOURCE ]",
		Short:   "Outputs the SHA256 digest of the package's OCI manifest",
		Long:    "Outputs the SHA256 digest of the package's OCI manifest. For OCI sources the digest is resolved directly from the registry. For local tarballs the manifest is computed deterministically from the package contents.",
		Example: lang.CmdPackageInspectDigestExample,
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return o.run(cmd.Context(), args)
		},
	}
	cmd.Flags().StringVarP(&o.namespaceOverride, "namespace", "n", o.namespaceOverride, lang.CmdPackageInspectFlagNamespace)
	addSourceRegistryTLSFlags(cmd, v, &o.sourceRegistryTLS)
	return cmd
}

func (o *packageInspectDigestOptions) run(ctx context.Context, args []string) error {
	src, err := choosePackage(ctx, args)
	if err != nil {
		return err
	}

	registryTLS, err := o.sourceRegistryTLS.readForPackageSource(src)
	if err != nil {
		return err
	}

	opts := packager.PackageDigestOptions{
		Architecture:      o.selectedArchitecture(),
		RemoteOptions:     defaultRemoteOptions(),
		RegistryTLS:       registryTLS,
		NamespaceOverride: o.namespaceOverride,
	}

	// Cluster sources are deployed package names; connect to the cluster to retrieve the stored digest.
	if state.DeployedPackageNameRegex(src) {
		connectCtx, cancel := context.WithTimeout(ctx, cluster.DefaultTimeout)
		defer cancel()
		c, err := cluster.NewWithWait(connectCtx)
		if err != nil {
			return fmt.Errorf("unable to connect to the Kubernetes cluster: %w", err)
		}
		opts.Cluster = c
	}

	digest, err := packager.PackageDigest(ctx, src, opts)
	if err != nil {
		return err
	}

	fmt.Fprintln(OutputWriter, digest)
	return nil
}

type packageInspectValuesFilesOptions struct {
	*architectureOptions
	components                 string
	kubeVersion                string
	setVariables               map[string]string
	valuesFiles                []string
	setValues                  map[string]string
	skipValuesSchemaValidation bool
	outputWriter               io.Writer
	ociConcurrency             int
	packageVerifyFlags
	sourceRegistryTLS registryTLSFiles
}

func newPackageInspectValuesFilesOptions() *packageInspectValuesFilesOptions {
	return &packageInspectValuesFilesOptions{
		outputWriter: OutputWriter,
	}
}

func newPackageInspectValuesFilesCommand(v *viper.Viper, architecture *architectureOptions) *cobra.Command {
	o := newPackageInspectValuesFilesOptions()
	o.architectureOptions = architecture
	cmd := &cobra.Command{
		Use:     "values-files [ PACKAGE ]",
		Short:   "Creates, templates, and outputs the values-files to be sent to each chart",
		Long:    "Creates, templates, and outputs the values-files to be sent to each chart. Does not consider values files builtin to charts",
		Example: lang.CmdPackageInspectValuesFilesExample,
		Args:    cobra.MaximumNArgs(1),
		PreRunE: o.preRunE,
		RunE: func(cmd *cobra.Command, args []string) error {
			return o.run(cmd, args)
		},
	}

	cmd.Flags().IntVar(&o.ociConcurrency, "oci-concurrency", v.GetInt(VPkgOCIConcurrency), lang.CmdPackageFlagConcurrency)
	cmd.Flags().StringVar(&o.components, "components", "", "comma separated list of components to show values files for")
	cmd.Flags().StringVar(&o.kubeVersion, "kube-version", "", lang.CmdDevFlagKubeVersion)
	cmd.Flags().StringToStringVar(&o.setVariables, "set-variables", v.GetStringMapString(VPkgDeploySet), lang.CmdPackageDeployFlagSetVariables)
	cmd.Flags().StringSliceVarP(&o.valuesFiles, "values", "v", GetStringSlice(v, VPkgDeployValues), lang.CmdPackageDeployFlagValuesFiles)
	cmd.Flags().StringToStringVar(&o.setValues, "set-values", v.GetStringMapString(VPkgDeploySetValues), lang.CmdPackageDeployFlagSetValues)
	cmd.Flags().BoolVar(&o.skipValuesSchemaValidation, "skip-values-schema-validation", false, lang.CmdPackageDeployFlagSkipValuesSchema)
	addVerifyFlags(cmd, v, &o.packageVerifyFlags)
	addSourceRegistryTLSFlags(cmd, v, &o.sourceRegistryTLS)
	return cmd
}

func (o *packageInspectValuesFilesOptions) run(cmd *cobra.Command, args []string) (err error) {
	ctx := cmd.Context()
	src, err := choosePackage(ctx, args)
	if err != nil {
		return err
	}
	v := getViper()

	// Merge SetVariables and config variables.
	o.setVariables = helpers.TransformAndMergeMap(v.GetStringMapString(VPkgDeploySet), o.setVariables, strings.ToUpper)

	o.setValues = mergeMap(v.GetStringMapString(VPkgDeploySetValues), o.setValues)
	values, err := parseValues(ctx, o.valuesFiles, o.setValues)
	if err != nil {
		return err
	}

	cachePath, err := getCachePath(ctx)
	if err != nil {
		return err
	}

	registryTLS, err := o.sourceRegistryTLS.readForPackageSource(src)
	if err != nil {
		return err
	}

	loadOpts := packager.LoadOptions{
		Architecture:         o.selectedArchitecture(),
		VerifyBlobOptions:    o.buildVerifyBlobOptions(cmd, v),
		VerificationStrategy: o.verify.toStrategy(),
		LayerSelection:       &zoci.LayerSelection{IncludeComponents: true},
		Filter:               filters.BySelectState(o.components),
		OCIConcurrency:       o.ociConcurrency,
		RemoteOptions:        defaultRemoteOptions(),
		RegistryTLS:          registryTLS,
		CachePath:            cachePath,
	}
	pkgLayout, err := packager.LoadPackage(ctx, src, loadOpts)
	if err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, pkgLayout.Cleanup())
	}()

	resourceOpts := packager.InspectPackageResourcesOptions{
		SetVariables:               o.setVariables,
		Values:                     values,
		KubeVersion:                o.kubeVersion,
		IsInteractive:              true,
		SkipValuesSchemaValidation: o.skipValuesSchemaValidation,
		RemoteOptions:              defaultRemoteOptions(),
	}
	resources, err := packager.InspectPackageResources(ctx, pkgLayout, resourceOpts)
	if err != nil {
		return err
	}
	resources = slices.DeleteFunc(resources, func(r packager.Resource) bool {
		return r.ResourceType != packager.ValuesFileResource
	})
	if len(resources) == 0 {
		return fmt.Errorf("0 values files found")
	}
	for _, resource := range resources {
		fmt.Fprintf(o.outputWriter, "# associated chart: %s\n", resource.Name)
		fmt.Fprintf(o.outputWriter, "%s---\n", resource.Content)
	}
	return nil
}

type packageInspectManifestsOptions struct {
	*architectureOptions
	components                 string
	kubeVersion                string
	setVariables               map[string]string
	valuesFiles                []string
	setValues                  map[string]string
	skipValuesSchemaValidation bool
	outputWriter               io.Writer
	ociConcurrency             int
	packageVerifyFlags
	sourceRegistryTLS registryTLSFiles
}

func newPackageInspectManifestsOptions() *packageInspectManifestsOptions {
	return &packageInspectManifestsOptions{
		outputWriter: OutputWriter,
	}
}

func newPackageInspectManifestsCommand(v *viper.Viper, architecture *architectureOptions) *cobra.Command {
	o := newPackageInspectManifestsOptions()
	o.architectureOptions = architecture
	cmd := &cobra.Command{
		Use:     "manifests [ PACKAGE ]",
		Short:   "Template and output all manifests and charts in a package",
		Example: lang.CmdPackageInspectManifestsExample,
		Args:    cobra.MaximumNArgs(1),
		PreRunE: o.preRunE,
		RunE: func(cmd *cobra.Command, args []string) error {
			return o.run(cmd, args)
		},
	}

	cmd.Flags().IntVar(&o.ociConcurrency, "oci-concurrency", v.GetInt(VPkgOCIConcurrency), lang.CmdPackageFlagConcurrency)
	cmd.Flags().StringVar(&o.components, "components", "", "comma separated list of components to show manifests for")
	cmd.Flags().StringVar(&o.kubeVersion, "kube-version", "", lang.CmdDevFlagKubeVersion)
	cmd.Flags().StringToStringVar(&o.setVariables, "set-variables", v.GetStringMapString(VPkgDeploySet), lang.CmdPackageDeployFlagSetVariables)
	cmd.Flags().StringSliceVarP(&o.valuesFiles, "values", "v", GetStringSlice(v, VPkgDeployValues), lang.CmdPackageDeployFlagValuesFiles)
	cmd.Flags().StringToStringVar(&o.setValues, "set-values", v.GetStringMapString(VPkgDeploySetValues), lang.CmdPackageDeployFlagSetValues)
	cmd.Flags().BoolVar(&o.skipValuesSchemaValidation, "skip-values-schema-validation", false, lang.CmdPackageDeployFlagSkipValuesSchema)
	addVerifyFlags(cmd, v, &o.packageVerifyFlags)
	addSourceRegistryTLSFlags(cmd, v, &o.sourceRegistryTLS)
	return cmd
}

func (o *packageInspectManifestsOptions) run(cmd *cobra.Command, args []string) (err error) {
	ctx := cmd.Context()
	src, err := choosePackage(ctx, args)
	if err != nil {
		return err
	}
	v := getViper()

	// Merge SetVariables and config variables.
	o.setVariables = helpers.TransformAndMergeMap(v.GetStringMapString(VPkgDeploySet), o.setVariables, strings.ToUpper)

	o.setValues = mergeMap(v.GetStringMapString(VPkgDeploySetValues), o.setValues)
	values, err := parseValues(ctx, o.valuesFiles, o.setValues)
	if err != nil {
		return err
	}

	cachePath, err := getCachePath(ctx)
	if err != nil {
		return err
	}

	registryTLS, err := o.sourceRegistryTLS.readForPackageSource(src)
	if err != nil {
		return err
	}

	loadOpts := packager.LoadOptions{
		Architecture:         o.selectedArchitecture(),
		VerifyBlobOptions:    o.buildVerifyBlobOptions(cmd, v),
		VerificationStrategy: o.verify.toStrategy(),
		LayerSelection:       &zoci.LayerSelection{IncludeComponents: true},
		Filter:               filters.BySelectState(o.components),
		OCIConcurrency:       o.ociConcurrency,
		RemoteOptions:        defaultRemoteOptions(),
		RegistryTLS:          registryTLS,
		CachePath:            cachePath,
	}
	pkgLayout, err := packager.LoadPackage(ctx, src, loadOpts)
	if err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, pkgLayout.Cleanup())
	}()

	resourceOpts := packager.InspectPackageResourcesOptions{
		SetVariables:               o.setVariables,
		Values:                     values,
		KubeVersion:                o.kubeVersion,
		IsInteractive:              true,
		SkipValuesSchemaValidation: o.skipValuesSchemaValidation,
		RemoteOptions:              defaultRemoteOptions(),
	}

	resources, err := packager.InspectPackageResources(ctx, pkgLayout, resourceOpts)
	if err != nil {
		return err
	}
	resources = slices.DeleteFunc(resources, func(r packager.Resource) bool {
		return r.ResourceType == packager.ValuesFileResource
	})
	if len(resources) == 0 {
		return fmt.Errorf("0 manifests found")
	}
	for _, resource := range resources {
		fmt.Fprintf(o.outputWriter, "#type: %s\n", resource.ResourceType)
		// Helm charts already provide a comment on the source when templated
		if resource.ResourceType == packager.ManifestResource {
			fmt.Fprintf(o.outputWriter, "#source: %s\n", resource.Name)
		}
		fmt.Fprintf(o.outputWriter, "%s---\n", resource.Content)
	}
	return nil
}

// packageInspectSBOMOptions holds the command-line options for 'package inspect sbom' sub-command.
type packageInspectSBOMOptions struct {
	*architectureOptions
	keys           []string
	outputDir      string
	ociConcurrency int
	packageVerifyFlags
	sourceRegistryTLS registryTLSFiles
}

func newPackageInspectSBOMOptions() *packageInspectSBOMOptions {
	return &packageInspectSBOMOptions{
		outputDir: "",
	}
}

// newPackageInspectSBOMCommand creates the `package inspect sbom` sub-command.
func newPackageInspectSBOMCommand(v *viper.Viper, architecture *architectureOptions) *cobra.Command {
	o := newPackageInspectSBOMOptions()
	o.architectureOptions = architecture
	cmd := &cobra.Command{
		Use:     "sbom [ PACKAGE ]",
		Short:   "Output the package SBOM (Software Bill Of Materials) to the specified directory",
		Example: lang.CmdPackageInspectSBOMExample,
		Args:    cobra.MaximumNArgs(1),
		PreRunE: o.preRunE,
		RunE:    o.run,
	}

	cmd.Flags().IntVar(&o.ociConcurrency, "oci-concurrency", v.GetInt(VPkgOCIConcurrency), lang.CmdPackageFlagConcurrency)
	cmd.Flags().StringSliceVar(&o.keys, "keys", []string{}, "Comma-separated component names or image references for SBOMs to extract. "+
		"Key selection is supported only for v1beta1 packages.")
	cmd.Flags().StringVar(&o.outputDir, "output", o.outputDir, lang.CmdPackageCreateFlagSbomOut)
	addVerifyFlags(cmd, v, &o.packageVerifyFlags)
	addSourceRegistryTLSFlags(cmd, v, &o.sourceRegistryTLS)
	return cmd
}

// run performs the execution of 'package inspect sbom' sub-command.
func (o *packageInspectSBOMOptions) run(cmd *cobra.Command, args []string) (err error) {
	ctx := cmd.Context()
	src, err := choosePackage(ctx, args)
	if err != nil {
		return err
	}

	cachePath, err := getCachePath(ctx)
	if err != nil {
		return err
	}

	v := getViper()
	registryTLS, err := o.sourceRegistryTLS.readForPackageSource(src)
	if err != nil {
		return err
	}

	loadOpts := packager.LoadOptions{
		Architecture:         o.selectedArchitecture(),
		VerifyBlobOptions:    o.buildVerifyBlobOptions(cmd, v),
		VerificationStrategy: o.verify.toStrategy(),
		LayerSelection:       &zoci.LayerSelection{SBOMs: &zoci.SBOMSelection{Keys: o.keys}},
		Filter:               filters.Empty(),
		OCIConcurrency:       o.ociConcurrency,
		RemoteOptions:        defaultRemoteOptions(),
		RegistryTLS:          registryTLS,
		CachePath:            cachePath,
	}
	pkgLayout, err := packager.LoadPackage(ctx, src, loadOpts)
	if err != nil {
		return fmt.Errorf("unable to load the package: %w", err)
	}
	internalv1alpha1.WarnIfDeprecated(ctx, pkgLayout.Definition())

	defer func() {
		err = errors.Join(err, pkgLayout.Cleanup())
	}()

	if len(o.keys) > 0 && pkgLayout.Definition().GetAPIVersion() == v1alpha1.APIVersion {
		return fmt.Errorf("SBOM selection by key requires package API version v1beta1+")
	}
	// Sanitize path to avoid writing outside user directory in the case of malicious edited package definition
	outputPath := filepath.Join(o.outputDir, filepath.Base(pkgLayout.Definition().Metadata.Name))
	err = pkgLayout.GetSBOM(ctx, outputPath, o.keys)
	if err != nil {
		return fmt.Errorf("could not get SBOM: %w", err)
	}
	sbomPath, err := filepath.Abs(outputPath)
	if err != nil {
		logger.From(ctx).Warn("SBOM successfully extracted, couldn't get output path", "error", err)
		return nil
	}
	logger.From(ctx).Info("SBOM successfully extracted", "path", sbomPath)
	return nil
}

type packageInspectImagesOptions struct {
	*architectureOptions
	namespaceOverride string
	ociConcurrency    int
	packageVerifyFlags
	sourceRegistryTLS registryTLSFiles
}

func newPackageInspectImagesOptions() *packageInspectImagesOptions {
	return &packageInspectImagesOptions{}
}

func newPackageInspectImagesCommand(v *viper.Viper, architecture *architectureOptions) *cobra.Command {
	o := newPackageInspectImagesOptions()
	o.architectureOptions = architecture
	cmd := &cobra.Command{
		Use:     "images [ PACKAGE_SOURCE ]",
		Short:   "List all container images contained in the package",
		Example: lang.CmdPackageInspectImagesExample,
		Args:    cobra.MaximumNArgs(1),
		PreRunE: o.preRunE,
		RunE:    o.run,
	}

	cmd.Flags().IntVar(&o.ociConcurrency, "oci-concurrency", v.GetInt(VPkgOCIConcurrency), lang.CmdPackageFlagConcurrency)
	cmd.Flags().StringVarP(&o.namespaceOverride, "namespace", "n", o.namespaceOverride, lang.CmdPackageInspectFlagNamespace)
	addVerifyFlags(cmd, v, &o.packageVerifyFlags)
	addSourceRegistryTLSFlags(cmd, v, &o.sourceRegistryTLS)
	return cmd
}

func (o *packageInspectImagesOptions) run(cmd *cobra.Command, args []string) error {
	ctx := cmd.Context()

	src, err := choosePackage(ctx, args)
	if err != nil {
		return err
	}

	cachePath, err := getCachePath(ctx)
	if err != nil {
		return err
	}

	v := getViper()
	cluster, _ := cluster.New(ctx) //nolint: errcheck // package source may or may not be a cluster
	registryTLS, err := o.sourceRegistryTLS.readForPackageSource(src)
	if err != nil {
		return err
	}

	loadOpts := packager.LoadOptions{
		VerificationStrategy: o.verify.toStrategy(),
		Architecture:         o.selectedArchitecture(),
		Filter:               filters.Empty(),
		VerifyBlobOptions:    o.buildVerifyBlobOptions(cmd, v),
		OCIConcurrency:       o.ociConcurrency,
		RemoteOptions:        defaultRemoteOptions(),
		RegistryTLS:          registryTLS,
		CachePath:            cachePath,
	}
	pkg, err := packager.GetPackageFromSourceOrCluster(ctx, cluster, src, o.namespaceOverride, loadOpts)
	if err != nil {
		return fmt.Errorf("unable to load the package: %w", err)
	}
	internalv1alpha1.WarnIfDeprecated(ctx, pkg)

	images := make([]string, 0)
	for _, component := range pkg.Components {
		images = append(images, component.GetImages()...)
	}
	images = helpers.Unique(images)
	if len(images) == 0 {
		return fmt.Errorf("no images found in package")
	}

	for _, image := range images {
		fmt.Println("-", image)
	}
	return nil
}

type packageInspectDocumentationOptions struct {
	*architectureOptions
	keys           []string
	outputDir      string
	ociConcurrency int
	packageVerifyFlags
	sourceRegistryTLS registryTLSFiles
}

func newPackageInspectDocumentationOptions() *packageInspectDocumentationOptions {
	return &packageInspectDocumentationOptions{}
}

func newPackageInspectDocumentationCommand(v *viper.Viper, architecture *architectureOptions) *cobra.Command {
	o := newPackageInspectDocumentationOptions()
	o.architectureOptions = architecture
	cmd := &cobra.Command{
		Use:     "documentation [ PACKAGE_SOURCE ]",
		Aliases: []string{"attachments"},
		Short:   "Extract documentation files from the package",
		Example: lang.CmdPackageInspectDocumentationExample,
		Args:    cobra.MaximumNArgs(1),
		PreRunE: o.preRunE,
		RunE:    o.run,
	}

	cmd.Flags().IntVar(&o.ociConcurrency, "oci-concurrency", v.GetInt(VPkgOCIConcurrency), lang.CmdPackageFlagConcurrency)
	cmd.Flags().StringSliceVar(&o.keys, "keys", []string{}, "Comma-separated list of documentation keys to extract (e.g., 'configuration,changelog')")
	cmd.Flags().StringVar(&o.outputDir, "output", o.outputDir, "Directory to extract documentation to (created under '<package-name>-documentation' subdirectory)")
	addVerifyFlags(cmd, v, &o.packageVerifyFlags)
	addSourceRegistryTLSFlags(cmd, v, &o.sourceRegistryTLS)
	return cmd
}

func (o *packageInspectDocumentationOptions) run(cmd *cobra.Command, args []string) (err error) {
	ctx := cmd.Context()
	src, err := choosePackage(ctx, args)
	if err != nil {
		return err
	}
	cachePath, err := getCachePath(ctx)
	if err != nil {
		return err
	}

	v := getViper()
	registryTLS, err := o.sourceRegistryTLS.readForPackageSource(src)
	if err != nil {
		return err
	}

	loadOpts := packager.LoadOptions{
		VerificationStrategy: o.verify.toStrategy(),
		Architecture:         o.selectedArchitecture(),
		Filter:               filters.Empty(),
		VerifyBlobOptions:    o.buildVerifyBlobOptions(cmd, v),
		OCIConcurrency:       o.ociConcurrency,
		RemoteOptions:        defaultRemoteOptions(),
		RegistryTLS:          registryTLS,
		CachePath:            cachePath,
		LayerSelection:       &zoci.LayerSelection{Attachments: &zoci.AttachmentSelection{Keys: o.keys}},
	}
	pkgLayout, err := packager.LoadPackage(ctx, src, loadOpts)
	if err != nil {
		return fmt.Errorf("unable to load the package: %w", err)
	}
	internalv1alpha1.WarnIfDeprecated(ctx, pkgLayout.Definition())
	defer func() {
		err = errors.Join(err, pkgLayout.Cleanup())
	}()
	// Sanitize path to avoid writing outside user directory in the case of malicious edited package definition
	outputPath := filepath.Join(o.outputDir, fmt.Sprintf("%s-documentation", filepath.Base(pkgLayout.Definition().Metadata.Name)))
	return pkgLayout.GetAttachments(ctx, outputPath, o.keys)
}

type packageInspectDefinitionOptions struct {
	*architectureOptions
	namespaceOverride string
	ociConcurrency    int
	packageVerifyFlags
	sourceRegistryTLS registryTLSFiles
}

func newPackageInspectDefinitionOptions() *packageInspectDefinitionOptions {
	return &packageInspectDefinitionOptions{}
}

func newPackageInspectDefinitionCommand(v *viper.Viper, architecture *architectureOptions) *cobra.Command {
	o := newPackageInspectDefinitionOptions()
	o.architectureOptions = architecture
	cmd := &cobra.Command{
		Use:     "definition [ PACKAGE_SOURCE ]",
		Short:   "Displays the 'zarf.yaml' definition for the specified package",
		Example: lang.CmdPackageInspectDefinitionExample,
		Args:    cobra.MaximumNArgs(1),
		PreRunE: o.preRunE,
		RunE:    o.run,
	}

	cmd.Flags().IntVar(&o.ociConcurrency, "oci-concurrency", v.GetInt(VPkgOCIConcurrency), lang.CmdPackageFlagConcurrency)
	cmd.Flags().StringVarP(&o.namespaceOverride, "namespace", "n", o.namespaceOverride, lang.CmdPackageInspectFlagNamespace)
	addVerifyFlags(cmd, v, &o.packageVerifyFlags)
	addSourceRegistryTLSFlags(cmd, v, &o.sourceRegistryTLS)
	return cmd
}

func (o *packageInspectDefinitionOptions) run(cmd *cobra.Command, args []string) error {
	ctx := cmd.Context()

	src, err := choosePackage(ctx, args)
	if err != nil {
		return err
	}

	cachePath, err := getCachePath(ctx)
	if err != nil {
		return err
	}

	v := getViper()
	cluster, _ := cluster.New(ctx) //nolint: errcheck // package source may or may not be a cluster
	registryTLS, err := o.sourceRegistryTLS.readForPackageSource(src)
	if err != nil {
		return err
	}

	loadOpts := packager.LoadOptions{
		VerificationStrategy: o.verify.toStrategy(),
		Architecture:         o.selectedArchitecture(),
		Filter:               filters.Empty(),
		VerifyBlobOptions:    o.buildVerifyBlobOptions(cmd, v),
		OCIConcurrency:       o.ociConcurrency,
		RemoteOptions:        defaultRemoteOptions(),
		RegistryTLS:          registryTLS,
		CachePath:            cachePath,
	}
	pkg, err := packager.GetPackageFromSourceOrCluster(ctx, cluster, src, o.namespaceOverride, loadOpts)
	if err != nil {
		return fmt.Errorf("unable to load the package: %w", err)
	}
	internalv1alpha1.WarnIfDeprecated(ctx, pkg)

	displayPackage, err := packageForDisplay(pkg)
	if err != nil {
		return err
	}
	err = utils.ColorPrintYAML(displayPackage, nil, false)
	if err != nil {
		return err
	}
	return nil
}

type packageListOptions struct {
	outputFormat      outputFormat
	outputWriter      io.Writer
	cluster           *cluster.Cluster
	namespaceOverride string
}

func newPackageListOptions() *packageListOptions {
	return &packageListOptions{
		outputFormat: outputTable,
		// TODO accept output writer as a parameter to the root Zarf command and pass it through here
		outputWriter: OutputWriter,
	}
}

func newPackageListCommand() *cobra.Command {
	o := newPackageListOptions()

	cmd := &cobra.Command{
		Use:               "list [PACKAGE_NAME]",
		Aliases:           []string{"l", "ls"},
		Short:             lang.CmdPackageListShort,
		Args:              cobra.MaximumNArgs(1),
		ValidArgsFunction: getPackageCompletionArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			err := o.complete(ctx)
			if err != nil {
				return err
			}
			return o.run(ctx, args)
		},
	}

	cmd.Flags().VarP(&o.outputFormat, "output-format", "o", "Prints the output in the specified format. Valid options: table, json, yaml")
	cmd.Flags().StringVarP(&o.namespaceOverride, "namespace", "n", "", lang.CmdPackageListFlagNamespace)

	return cmd
}

func (o *packageListOptions) complete(ctx context.Context) error {
	timeoutCtx, cancel := context.WithTimeout(ctx, cluster.DefaultTimeout)
	defer cancel()
	c, err := cluster.NewWithWait(timeoutCtx)
	if err != nil {
		return err
	}
	o.cluster = c
	return nil
}

// packageListInfo represents the package information for output.
type packageListInfo struct {
	Package           string                    `json:"package"`
	NamespaceOverride string                    `json:"namespaceOverride"`
	Version           string                    `json:"version"`
	Connectivity      state.PackageConnectivity `json:"connectivity"`
	Components        []string                  `json:"components"`
}

func (o *packageListOptions) run(ctx context.Context, args []string) error {
	deployedZarfPackages, err := o.getDeployedPackages(ctx, args)
	if err != nil {
		return err
	}

	var packageList []packageListInfo
	for _, depPkg := range deployedZarfPackages {
		var components []string
		for _, component := range depPkg.DeployedComponents {
			components = append(components, component.Name)
		}
		pkg, err := depPkg.Definition()
		if err != nil {
			return err
		}
		if pkg.GetAPIVersion() == v1alpha1.APIVersion {
			attrs := []any{"package", depPkg.Name}
			if depPkg.NamespaceOverride != "" {
				attrs = append(attrs, "namespaceOverride", depPkg.NamespaceOverride)
			}
			logger.From(ctx).Warn(internalv1alpha1.DeprecationWarning, attrs...)
		}
		packageList = append(packageList, packageListInfo{
			Package:           depPkg.Name,
			NamespaceOverride: depPkg.NamespaceOverride,
			Version:           pkg.Metadata.Version,
			Connectivity:      depPkg.GetPackageConnectivity(),
			Components:        components,
		})
	}

	switch o.outputFormat {
	case outputJSON:
		output, err := json.MarshalIndent(packageList, "", "  ")
		if err != nil {
			return err
		}
		fmt.Fprintln(o.outputWriter, string(output))
	case outputYAML:
		output, err := goyaml.Marshal(packageList)
		if err != nil {
			return err
		}
		fmt.Fprint(o.outputWriter, string(output))
	case outputTable:
		header := []string{"Package", "Namespace Override", "Version", "Connectivity", "Components"}
		var packageData [][]string
		for _, info := range packageList {
			packageData = append(packageData, []string{
				info.Package, info.NamespaceOverride, info.Version, string(info.Connectivity), fmt.Sprintf("%v", info.Components),
			})
		}
		message.Table(o.outputWriter, header, packageData)
	default:
		return fmt.Errorf("unsupported output format: %s", o.outputFormat)
	}
	return nil
}

func (o *packageListOptions) getDeployedPackages(ctx context.Context, args []string) ([]state.DeployedPackage, error) {
	if len(args) == 0 {
		deployedZarfPackages, err := o.cluster.GetDeployedZarfPackages(ctx)
		if err != nil && len(deployedZarfPackages) == 0 {
			return nil, fmt.Errorf("unable to get the packages deployed to the cluster: %w", err)
		}
		if o.namespaceOverride != "" {
			filteredPackages := make([]state.DeployedPackage, 0, len(deployedZarfPackages))
			for _, deployedPackage := range deployedZarfPackages {
				if deployedPackage.NamespaceOverride == o.namespaceOverride {
					filteredPackages = append(filteredPackages, deployedPackage)
				}
			}
			return filteredPackages, nil
		}
		return deployedZarfPackages, nil
	}

	deployedPackage, err := o.cluster.GetDeployedPackage(ctx, args[0], state.WithPackageNamespaceOverride(o.namespaceOverride))
	if err != nil {
		return nil, fmt.Errorf("unable to get package %q deployed to the cluster: %w", args[0], err)
	}
	return []state.DeployedPackage{*deployedPackage}, nil
}

type packageRemoveOptions struct {
	*architectureOptions
	namespaceOverride  string
	confirm            bool
	optionalComponents string
	skipVersionCheck   bool
	ociConcurrency     int
	valuesFiles        []string
	setValues          map[string]string
	packageVerifyFlags
	sourceRegistryTLS registryTLSFiles
}

func newPackageRemoveCommand(v *viper.Viper, architecture *architectureOptions) *cobra.Command {
	o := &packageRemoveOptions{architectureOptions: architecture}

	cmd := &cobra.Command{
		Use:               "remove { PACKAGE_SOURCE | PACKAGE_NAME } --confirm",
		Aliases:           []string{"u", "rm"},
		Args:              cobra.MaximumNArgs(1),
		Short:             lang.CmdPackageRemoveShort,
		Long:              lang.CmdPackageRemoveLong,
		Example:           lang.CmdPackageRemoveExample,
		PreRunE:           o.preRunE,
		RunE:              o.run,
		ValidArgsFunction: getPackageCompletionArgs,
	}

	cmd.Flags().IntVar(&o.ociConcurrency, "oci-concurrency", v.GetInt(VPkgOCIConcurrency), lang.CmdPackageFlagConcurrency)
	cmd.Flags().BoolVarP(&o.confirm, "confirm", "c", false, lang.CmdPackageRemoveFlagConfirm)
	cmd.Flags().StringVar(&o.optionalComponents, "components", v.GetString(VPkgDeployComponents), lang.CmdPackageRemoveFlagComponents)
	cmd.Flags().StringVarP(&o.namespaceOverride, "namespace", "n", v.GetString(VPkgDeployNamespace), lang.CmdPackageRemoveFlagNamespace)
	cmd.Flags().BoolVar(&o.skipVersionCheck, "skip-version-check", false, "Ignore version requirements when removing the package")
	_ = cmd.Flags().MarkHidden("skip-version-check")
	cmd.Flags().StringSliceVarP(&o.valuesFiles, "values", "v", []string{}, lang.CmdPackageRemoveFlagValuesFiles)
	cmd.Flags().StringToStringVar(&o.setValues, "set-values", v.GetStringMapString(VPkgRemoveSetValues), lang.CmdPackageDeployFlagSetValues)
	addVerifyFlags(cmd, v, &o.packageVerifyFlags)
	addSourceRegistryTLSFlags(cmd, v, &o.sourceRegistryTLS)
	return cmd
}

func (o *packageRemoveOptions) run(cmd *cobra.Command, args []string) error {
	ctx := cmd.Context()
	componentSelectors, err := filters.ParseComponentSelectors(o.optionalComponents)
	if err != nil {
		return err
	}
	packageSource, err := choosePackage(ctx, args)
	if err != nil {
		return err
	}

	v := getViper()
	o.setValues = mergeMap(v.GetStringMapString(VPkgRemoveSetValues), o.setValues)
	vals, err := parseValues(ctx, o.valuesFiles, o.setValues)
	if err != nil {
		return err
	}

	filter := filters.Empty()
	cachePath, err := getCachePath(ctx)
	if err != nil {
		return err
	}

	c, _ := cluster.New(ctx) //nolint:errcheck
	registryTLS, err := o.sourceRegistryTLS.readForPackageSource(packageSource)
	if err != nil {
		return err
	}

	loadOpts := packager.LoadOptions{
		VerificationStrategy: o.verify.toStrategy(),
		Architecture:         o.selectedArchitecture(),
		Filter:               filter,
		VerifyBlobOptions:    o.buildVerifyBlobOptions(cmd, v),
		OCIConcurrency:       o.ociConcurrency,
		RemoteOptions:        defaultRemoteOptions(),
		RegistryTLS:          registryTLS,
		CachePath:            cachePath,
	}
	pkg, err := packager.GetPackageFromSourceOrCluster(ctx, c, packageSource, o.namespaceOverride, loadOpts)
	if err != nil {
		return fmt.Errorf("unable to load the package: %w", err)
	}
	removeOpt := packager.RemoveOptions{
		RemoveConfig: packager.RemoveConfig{
			NamespaceOverride:  o.namespaceOverride,
			ComponentSelectors: componentSelectors,
			Values:             vals,
		},
		Cluster:          c,
		Timeout:          config.ZarfDefaultTimeout,
		SkipVersionCheck: o.skipVersionCheck,
	}
	logger.From(ctx).Info("loaded package for removal", "name", pkg.Metadata.Name)
	displayPackage, err := packageForDisplay(pkg)
	if err != nil {
		return err
	}
	err = utils.ColorPrintYAML(displayPackage, nil, false)
	if err != nil {
		return fmt.Errorf("unable to print package definition: %w", err)
	}
	if !o.confirm {
		prompt := &survey.Confirm{
			Message: "Remove this Zarf package?",
		}
		var confirm bool
		if err := survey.AskOne(prompt, &confirm); err != nil || !confirm {
			return fmt.Errorf("package remove cancelled")
		}
	}

	err = packager.Remove(ctx, pkg, removeOpt)
	if err != nil {
		return err
	}
	return nil
}

type packagePublishOptions struct {
	*architectureOptions
	flavor               string
	retries              int
	ociConcurrency       int
	skipVersionCheck     bool
	withBuildMachineInfo bool
	tag                  string
	packageVerifyFlags
	sourceRegistryTLS      registryTLSFiles
	destinationRegistryTLS registryTLSFiles
}

func newPackagePublishCommand(v *viper.Viper, architecture *architectureOptions) *cobra.Command {
	o := &packagePublishOptions{architectureOptions: architecture}

	cmd := &cobra.Command{
		Use:     "publish { PACKAGE_SOURCE | SKELETON DIRECTORY } REPOSITORY",
		Aliases: []string{"push"},
		Short:   lang.CmdPackagePublishShort,
		Example: lang.CmdPackagePublishExample,
		Args:    cobra.ExactArgs(2),
		PreRunE: o.preRunE,
		RunE:    o.run,
	}

	cmd.Flags().IntVar(&o.ociConcurrency, "oci-concurrency", v.GetInt(VPkgOCIConcurrency), lang.CmdPackageFlagConcurrency)
	cmd.Flags().StringVarP(&o.flavor, "flavor", "f", v.GetString(VPkgCreateFlavor), lang.CmdPackagePublishFlagFlavor)
	cmd.Flags().IntVar(&o.retries, "retries", v.GetInt(VPkgPublishRetries), lang.CmdPackageFlagRetries)
	cmd.Flags().StringVarP(&o.tag, "tag", "t", "", lang.CmdPackagePublishFlagTag)
	cmd.Flags().BoolVar(&o.skipVersionCheck, "skip-version-check", false, "Ignore version requirements when publishing the package")
	_ = cmd.Flags().MarkHidden("skip-version-check")
	cmd.Flags().BoolVar(&o.withBuildMachineInfo, "with-build-machine-info", v.GetBool(VPkgPublishWithBuildMachineInfo), lang.CmdPackageCreateFlagWithBuildMachineInfo)
	addVerifyFlags(cmd, v, &o.packageVerifyFlags)
	addSourceRegistryTLSFlags(cmd, v, &o.sourceRegistryTLS)
	addDestinationRegistryTLSFlags(cmd, v, &o.destinationRegistryTLS)
	return cmd
}

func (o *packagePublishOptions) run(cmd *cobra.Command, args []string) error {
	packageSource := args[0]
	packageDestination := zoci.NormalizeOCISource(args[1])
	ctx := cmd.Context()
	l := logger.From(ctx)
	v := getViper()
	isSkeletonPackage := helpers.IsDir(packageSource)
	if !isSkeletonPackage {
		packageSource = zoci.NormalizeOCISource(packageSource)
	}

	if !helpers.IsOCIURL(packageDestination) {
		return errors.New("registry must be a valid OCI reference")
	}

	// Destination Repository
	parts := strings.Split(strings.TrimPrefix(packageDestination, helpers.OCIURLPrefix), "/")
	dstRef := registry.Reference{
		Registry:   parts[0],
		Repository: strings.Join(parts[1:], "/"),
	}
	err := dstRef.ValidateRegistry()
	if err != nil {
		return err
	}

	cachePath, err := getCachePath(ctx)
	if err != nil {
		return err
	}

	destinationTLS, err := o.destinationRegistryTLS.readForOCI(packageDestination)
	if err != nil {
		return fmt.Errorf("destination registry: %w", err)
	}

	// Skeleton package - call PublishSkeleton
	if isSkeletonPackage {
		skeletonOpts := packager.PublishSkeletonOptions{
			DestinationRegistryTLS: destinationTLS,
			Architecture:           o.selectedArchitecture(),
			OCIConcurrency:         o.ociConcurrency,
			Retries:                o.retries,
			RemoteOptions:          defaultRemoteOptions(),
			CachePath:              cachePath,
			Flavor:                 o.flavor,
			SkipVersionCheck:       o.skipVersionCheck,
			WithBuildMachineInfo:   o.withBuildMachineInfo,
			Tag:                    o.tag,
		}
		pkgRef, err := packager.PublishSkeleton(ctx, packageSource, dstRef, skeletonOpts)
		if err != nil {
			return err
		}
		// The skeleton is already published, so failing to show the example should not fail the command.
		if err := printSkeletonImportExample(ctx, pkgRef, zoci.RemoteClientOptions{
			RemoteOptions: skeletonOpts.RemoteOptions,
			RegistryTLS:   skeletonOpts.DestinationRegistryTLS,
		}); err != nil {
			l.Warn("unable to print the skeleton import example", "error", err)
		}
		return nil
	}

	if helpers.IsOCIURL(packageSource) {
		sourceTLS, err := o.sourceRegistryTLS.readForOCI(packageSource)
		if err != nil {
			return fmt.Errorf("source registry: %w", err)
		}
		ociOpts := packager.PublishFromOCIOptions{
			SourceRegistryTLS:      sourceTLS,
			DestinationRegistryTLS: destinationTLS,
			OCIConcurrency:         o.ociConcurrency,
			Architecture:           o.selectedArchitecture(),
			RemoteOptions:          defaultRemoteOptions(),
			Retries:                o.retries,
		}

		// source registry reference
		trimmed := strings.TrimPrefix(packageSource, helpers.OCIURLPrefix)
		srcRef, err := registry.ParseReference(trimmed)
		if err != nil {
			return err
		}

		// Grab the package name and append it to the ref.repository to ensure package name and tag/digest match
		srcRepoParts := strings.Split(srcRef.Repository, "/")
		srcPackageName := srcRepoParts[len(srcRepoParts)-1]

		dstRef.Repository = path.Join(dstRef.Repository, srcPackageName)
		dstRef.Reference = srcRef.Reference
		if o.tag != "" {
			dstRef.Reference = o.tag
		}

		return packager.PublishFromOCI(ctx, srcRef, dstRef, ociOpts)
	}

	// Establish default stance
	verificationStrategy := o.verify.toStrategy()

	loadOpt := packager.LoadOptions{
		VerifyBlobOptions:    o.buildVerifyBlobOptions(cmd, v),
		VerificationStrategy: verificationStrategy,
		Filter:               filters.Empty(),
		Architecture:         o.selectedArchitecture(),
		OCIConcurrency:       o.ociConcurrency,
		RemoteOptions:        defaultRemoteOptions(),
		CachePath:            cachePath,
	}
	pkgLayout, err := packager.LoadPackage(ctx, packageSource, loadOpt)
	if err != nil {
		return fmt.Errorf("unable to load package: %w", err)
	}
	defer func() {
		err = errors.Join(err, pkgLayout.Cleanup())
	}()

	publishPackageOpts := packager.PublishPackageOptions{
		OCIConcurrency: o.ociConcurrency,
		Retries:        o.retries,
		RemoteOptions:  defaultRemoteOptions(),
		RegistryTLS:    destinationTLS,
		Tag:            o.tag,
	}

	_, err = packager.PublishPackage(ctx, pkgLayout, dstRef, publishPackageOpts)
	return err
}

// printSkeletonImportExample prints components that import each component from the published skeleton.
// It reads the definition back from the registry so it matches what was published without resolving imports again.
func printSkeletonImportExample(ctx context.Context, pkgRef registry.Reference, remoteOpts zoci.RemoteClientOptions) error {
	l := logger.From(ctx)
	remote, err := zoci.NewRemote(ctx, pkgRef.String(), zoci.PlatformForSkeleton(), remoteOpts)
	if err != nil {
		return fmt.Errorf("unable to create remote for %s: %w", pkgRef, err)
	}
	pkg, err := remote.FetchZarfYAML(ctx)
	if err != nil {
		return fmt.Errorf("unable to fetch the published package definition: %w", err)
	}
	l.Info("skeleton packages contain metadata and local resources to allow for remote component imports")
	if err := utils.ColorPrintYAML(skeletonImportExample(pkg, pkgRef), nil, false); err != nil {
		return fmt.Errorf("unable to print the import example: %w", err)
	}
	l.Info("find more info on skeleton packages at https://docs.zarf.dev/faq/#what-is-a-skeleton-zarf-package")
	return nil
}

// skeletonImportExample returns components that import each component of pkg from the skeleton published at ref,
// converted to v1alpha1 for user-facing serialization. Skeletons are v1alpha1-only, so this does not branch on
// apiVersion like packageForDisplay.
func skeletonImportExample(pkg api.Package, ref registry.Reference) []v1alpha1.ZarfComponent {
	ex := api.Package{Components: make([]api.Component, 0, len(pkg.Components))}
	for _, c := range pkg.Components {
		ex.Components = append(ex.Components, api.Component{
			Name: fmt.Sprintf("import-%s", c.Name),
			Import: api.ComponentImport{
				Name:   c.Name,
				Remote: []api.ComponentImportRemote{{URL: helpers.OCIURLPrefix + ref.String()}},
			},
		})
	}
	return convert.PackageToV1alpha1(ex).Components
}

type packagePullOptions struct {
	*architectureOptions
	shasum          string
	outputDirectory string
	ociConcurrency  int
	packageVerifyFlags
	sourceRegistryTLS registryTLSFiles
}

func newPackagePullCommand(v *viper.Viper, architecture *architectureOptions) *cobra.Command {
	o := &packagePullOptions{architectureOptions: architecture}

	cmd := &cobra.Command{
		Use:     "pull PACKAGE_SOURCE",
		Short:   lang.CmdPackagePullShort,
		Example: lang.CmdPackagePullExample,
		Args:    cobra.ExactArgs(1),
		PreRunE: o.preRunE,
		RunE:    o.run,
	}

	cmd.Flags().IntVar(&o.ociConcurrency, "oci-concurrency", v.GetInt(VPkgOCIConcurrency), lang.CmdPackageFlagConcurrency)
	cmd.Flags().StringVar(&o.shasum, "shasum", "", lang.CmdPackagePullFlagShasum)
	cmd.Flags().StringVarP(&o.outputDirectory, "output-directory", "o", v.GetString(VPkgPullOutputDir), lang.CmdPackagePullFlagOutputDirectory)
	addVerifyFlags(cmd, v, &o.packageVerifyFlags)

	addSourceRegistryTLSFlags(cmd, v, &o.sourceRegistryTLS)
	return cmd
}

func (o *packagePullOptions) run(cmd *cobra.Command, args []string) error {
	srcURL := args[0]
	outputDir := o.outputDirectory
	ctx := cmd.Context()
	if outputDir == "" {
		wd, err := os.Getwd()
		if err != nil {
			return err
		}
		outputDir = wd
	}
	cachePath, err := getCachePath(ctx)
	if err != nil {
		return err
	}

	v := getViper()
	registryTLS, err := o.sourceRegistryTLS.readForPackageSource(srcURL)
	if err != nil {
		return err
	}

	packagePath, err := packager.Pull(ctx, srcURL, outputDir, packager.PullOptions{
		SHASum:               o.shasum,
		VerificationStrategy: o.verify.toStrategy(),
		VerifyBlobOptions:    o.buildVerifyBlobOptions(cmd, v),
		Architecture:         o.selectedArchitecture(),
		OCIConcurrency:       o.ociConcurrency,
		RemoteOptions:        defaultRemoteOptions(),
		RegistryTLS:          registryTLS,
		CachePath:            cachePath,
	})
	if err != nil {
		return err
	}
	logger.From(cmd.Context()).Info("package downloaded successful", "path", packagePath)
	return nil
}

type packageSignOptions struct {
	*architectureOptions
	overwrite      bool
	output         string
	ociConcurrency int
	retries        int
	confirm        bool
	packageSigningFlags
	packageVerifyFlags
	sourceRegistryTLS      registryTLSFiles
	destinationRegistryTLS registryTLSFiles
}

func newPackageSignCommand(v *viper.Viper, architecture *architectureOptions) *cobra.Command {
	o := &packageSignOptions{architectureOptions: architecture}

	cmd := &cobra.Command{
		Use:     "sign PACKAGE_SOURCE",
		Aliases: []string{"s"},
		Args:    cobra.ExactArgs(1),
		Short:   lang.CmdPackageSignShort,
		Long:    lang.CmdPackageSignLong,
		Example: lang.CmdPackageSignExample,
		RunE:    o.run,
	}

	signingFlags := newSigningFlagSet(v, &o.packageSigningFlags, packageSigningViperKeys{
		signingKey:         VPkgSignSigningKey,
		signingKeyPassword: VPkgSignSigningKeyPassword,
		keyless:            VPkgSignKeyless,
		identityToken:      VPkgSignIdentityToken,
		fulcioURL:          VPkgSignFulcioURL,
		fulcioAuthFlow:     VPkgSignFulcioAuthFlow,
		oidcIssuer:         VPkgSignOIDCIssuer,
		oidcClientID:       VPkgSignOIDCClientID,
		rekorURL:           VPkgSignRekorURL,
		tlogUpload:         VPkgSignTlogUpload,
		tsaServerURL:       VPkgSignTSAServerURL,
	}, lang.CmdPackageSignFlagSigningKey, lang.CmdPackageSignFlagSigningKeyPass)
	annotateFlagGroup(signingFlags, signingFlagGroupTitle)
	cmd.Flags().AddFlagSet(signingFlags)
	cmd.Flags().StringVarP(&o.output, "output", "o", v.GetString(VPkgSignOutput), lang.CmdPackageSignFlagOutput)
	cmd.Flags().BoolVar(&o.overwrite, "overwrite", v.GetBool(VPkgSignOverwrite), lang.CmdPackageSignFlagOverwrite)
	cmd.Flags().StringVarP(&o.publicKeyPath, "key", "k", v.GetString(VPkgPublicKey), lang.CmdPackageSignFlagKey)
	cmd.Flags().IntVar(&o.ociConcurrency, "oci-concurrency", v.GetInt(VPkgOCIConcurrency), lang.CmdPackageFlagConcurrency)
	cmd.Flags().IntVar(&o.retries, "retries", v.GetInt(VPkgRetries), lang.CmdPackageFlagRetries)
	o.verify = verifyModeIfPossible
	cmd.Flags().VarP(&o.verify, "verify", "", lang.CmdPackageFlagVerify)
	cmd.Flags().Lookup("verify").NoOptDefVal = string(verifyModeAlways)

	cmd.Flags().BoolVar(&o.confirm, "confirm", false, lang.CmdPackageSignFlagConfirm)
	cmd.Flags().AddFlagSet(newKeylessVerifyFlagSet(v, &o.packageVerifyFlags))
	markVerifyFlagsMutuallyExclusive(cmd)

	cmd.MarkFlagsMutuallyExclusive("keyless", "signing-key")

	addSourceRegistryTLSFlags(cmd, v, &o.sourceRegistryTLS)
	addDestinationRegistryTLSFlags(cmd, v, &o.destinationRegistryTLS)
	return cmd
}

func (o *packageSignOptions) run(cmd *cobra.Command, args []string) error {
	ctx := cmd.Context()
	l := logger.From(ctx)
	packageSource := zoci.NormalizeOCISource(args[0])

	if err := o.validateSigningMode(); err != nil {
		return err
	}

	// Determine output destination
	outputDest := o.output
	var publishTag string
	if outputDest == "" {
		if helpers.IsOCIURL(packageSource) {
			// For OCI sources, default to publishing back to the same OCI location
			// Extract the repository portion (without package name and tag) from source
			trimmed := strings.TrimPrefix(packageSource, helpers.OCIURLPrefix)
			srcRef, err := registry.ParseReference(trimmed)
			if err != nil {
				return fmt.Errorf("failed to parse source OCI reference: %w", err)
			}
			if srcRef.ValidateReferenceAsTag() == nil {
				publishTag = srcRef.Reference
			}

			// Extract repository path without the package name
			// e.g., "registry.com/namespace/package:tag" -> "registry.com/namespace"
			repoParts := strings.Split(srcRef.Repository, "/")
			if len(repoParts) > 1 {
				// Remove the last part (package name)
				repoPath := strings.Join(repoParts[:len(repoParts)-1], "/")
				outputDest = helpers.OCIURLPrefix + srcRef.Registry + "/" + repoPath
			} else {
				// Package is directly under registry (no namespace)
				outputDest = helpers.OCIURLPrefix + srcRef.Registry
			}
		} else {
			// For file sources, use the same directory as the source
			outputDest = filepath.Dir(packageSource)
		}
	}

	cachePath, err := getCachePath(ctx)
	if err != nil {
		return err
	}

	registryTLS, err := o.sourceRegistryTLS.readForOCI(packageSource)
	if err != nil {
		return fmt.Errorf("source registry: %w", err)
	}
	destinationTLS, err := o.destinationRegistryTLS.readForOCI(outputDest)
	if err != nil {
		return fmt.Errorf("destination registry: %w", err)
	}

	loadOpts := packager.LoadOptions{
		Filter:               filters.Empty(),
		Architecture:         o.selectedArchitecture(),
		OCIConcurrency:       o.ociConcurrency,
		RemoteOptions:        defaultRemoteOptions(),
		RegistryTLS:          registryTLS,
		CachePath:            cachePath,
		VerificationStrategy: layout.VerifyNever,
	}
	pkgLayout, err := packager.LoadPackage(ctx, packageSource, loadOpts)
	if err != nil {
		return fmt.Errorf("failed to load package for signing: %w", err)
	}
	internalv1alpha1.WarnIfDeprecated(ctx, pkgLayout.Definition())
	defer func() {
		if cleanupErr := pkgLayout.Cleanup(); cleanupErr != nil {
			l.Warn("failed to cleanup package layout", "error", cleanupErr)
		}
	}()

	signed := pkgLayout.IsSigned()

	// To prevent a warning for package not being signed - we'll only run verification when enforced
	if signed {
		if o.verify == verifyModeAlways {
			verifyOpts := o.buildVerifyBlobOptions(cmd, getViper())
			err = pkgLayout.VerifyPackageSignature(ctx, *verifyOpts)
			if err != nil {
				return err
			}
		}
		if !o.overwrite {
			return errors.New("package is already signed, use --overwrite to re-sign")
		}
	}

	if o.keyless {
		l.Info("signing package via Sigstore keyless flow")
		l.Debug("keyless signing endpoints", "fulcio", o.fulcioURL, "oidcIssuer", o.oidcIssuer, "rekor", o.rekorURL)
	} else {
		l.Info("signing package with provided key")
	}

	signOpts := o.buildSignBlobOptions(cmd, getViper(), VPkgSignTlogUpload, o.overwrite, o.confirm)
	if err := pkgLayout.SignPackage(ctx, signOpts); err != nil {
		return fmt.Errorf("failed to sign package: %w", err)
	}

	if helpers.IsOCIURL(outputDest) {
		var dstRef registry.Reference
		dstRef.Registry, dstRef.Repository, _ = strings.Cut(strings.TrimPrefix(outputDest, helpers.OCIURLPrefix), "/")
		if err := dstRef.ValidateRegistry(); err != nil {
			return fmt.Errorf("invalid destination OCI reference: %w", err)
		}
		l.Info("signing and publishing package to OCI registry", "destination", outputDest)
		_, err = packager.PublishPackage(ctx, pkgLayout, dstRef, packager.PublishPackageOptions{
			OCIConcurrency: o.ociConcurrency,
			Retries:        o.retries,
			RemoteOptions:  defaultRemoteOptions(),
			RegistryTLS:    destinationTLS,
			Tag:            publishTag,
		})
		return err
	}

	l.Info("archiving signed package to local directory", "directory", outputDest)
	signedPath, err := pkgLayout.Archive(ctx, outputDest, 0)
	if err != nil {
		return fmt.Errorf("failed to archive signed package: %w", err)
	}

	l.Info("package signed successfully", "path", signedPath)
	return nil
}

type packageVerifyOptions struct {
	*architectureOptions
	ociConcurrency int
	packageVerifyFlags
	sourceRegistryTLS registryTLSFiles
}

func newPackageVerifyCommand(v *viper.Viper, architecture *architectureOptions) *cobra.Command {
	o := &packageVerifyOptions{architectureOptions: architecture}

	cmd := &cobra.Command{
		Use:     "verify PACKAGE_SOURCE",
		Aliases: []string{"v"},
		Args:    cobra.ExactArgs(1),
		Short:   lang.CmdPackageVerifyShort,
		Long:    lang.CmdPackageVerifyLong,
		Example: lang.CmdPackageVerifyExample,
		RunE:    o.run,
	}

	cmd.Flags().IntVar(&o.ociConcurrency, "oci-concurrency", v.GetInt(VPkgOCIConcurrency), lang.CmdPackageFlagConcurrency)
	cmd.Flags().StringVarP(&o.publicKeyPath, "key", "k", v.GetString(VPkgPublicKey), lang.CmdPackageVerifyFlagKey)
	cmd.Flags().AddFlagSet(newKeylessVerifyFlagSet(v, &o.packageVerifyFlags))
	err := cmd.Flags().SetAnnotation("key", flagGroupAnnotation, []string{verifyFlagGroupTitle})
	if err != nil {
		panic(err)
	}
	markVerifyFlagsMutuallyExclusive(cmd)

	addSourceRegistryTLSFlags(cmd, v, &o.sourceRegistryTLS)
	return cmd
}

func (o *packageVerifyOptions) run(cmd *cobra.Command, args []string) error {
	ctx := cmd.Context()
	l := logger.From(ctx)
	packageSource := args[0]

	l.Info("verifying package", "source", packageSource)

	cachePath, err := getCachePath(ctx)
	if err != nil {
		return err
	}

	registryTLS, err := o.sourceRegistryTLS.readForPackageSource(packageSource)
	if err != nil {
		return err
	}

	loadOpts := packager.LoadOptions{
		VerifyBlobOptions:    o.buildVerifyBlobOptions(cmd, getViper()),
		VerificationStrategy: layout.VerifyAlways, // Always enforce strict verification
		Filter:               filters.Empty(),
		Architecture:         o.selectedArchitecture(),
		OCIConcurrency:       o.ociConcurrency,
		RemoteOptions:        defaultRemoteOptions(),
		RegistryTLS:          registryTLS,
		CachePath:            cachePath,
		LayerSelection:       &zoci.LayerSelection{},
	}

	pkgLayout, err := packager.LoadPackage(ctx, packageSource, loadOpts)
	if err != nil {
		return fmt.Errorf("package verification failed: %w", err)
	}
	internalv1alpha1.WarnIfDeprecated(ctx, pkgLayout.Definition())
	defer func() {
		if cleanupErr := pkgLayout.Cleanup(); cleanupErr != nil {
			l.Warn("failed to cleanup package", "error", cleanupErr)
		}
	}()

	// If we got here, all verification passed
	l.Info("checksum verification", "status", "PASSED")

	// Log signature verification status
	if pkgLayout.IsSigned() {
		// If signed and we got here, signature verification passed
		l.Info("signature verification", "status", "PASSED")
	}

	if !pkgLayout.IsSigned() {
		// Package is unsigned (allowed when no key provided)
		l.Warn("package is unsigned", "signed", false)
	}

	l.Info("verification complete", "status", "SUCCESS")
	return nil
}

func choosePackage(ctx context.Context, args []string) (string, error) {
	if len(args) > 0 {
		return args[0], nil
	}
	l := logger.From(ctx)
	var path string
	prompt := &survey.Input{
		Message: lang.CmdPackageChoose,
		Suggest: func(toComplete string) []string {
			tarPath := config.ZarfPackagePrefix + toComplete + "*.tar"
			files, err := filepath.Glob(tarPath)
			if err != nil {
				l.Debug("unable to glob", "tarPath", tarPath, "error", err)
			}

			zstPath := config.ZarfPackagePrefix + toComplete + "*.tar.zst"
			zstFiles, err := filepath.Glob(zstPath)
			if err != nil {
				l.Debug("unable to glob", "zstPath", zstPath, "error", err)
			}

			splitPath := config.ZarfPackagePrefix + toComplete + "*.part000"
			splitFiles, err := filepath.Glob(splitPath)
			if err != nil {
				l.Debug("unable to glob", "splitPath", splitPath, "error", err)
			}

			files = append(files, zstFiles...)
			files = append(files, splitFiles...)
			return files
		},
	}

	if err := survey.AskOne(prompt, &path, survey.WithValidator(survey.Required)); err != nil {
		return "", fmt.Errorf("package path selection canceled: %w", err)
	}

	return path, nil
}

func getPackageCompletionArgs(cmd *cobra.Command, _ []string, _ string) ([]string, cobra.ShellCompDirective) {
	var pkgCandidates []string

	c, err := cluster.New(cmd.Context())
	if err != nil {
		return pkgCandidates, cobra.ShellCompDirectiveDefault
	}

	ctx := cmd.Context()

	deployedZarfPackages, err := c.GetDeployedZarfPackages(ctx)
	if err != nil {
		logger.From(cmd.Context()).Debug("unable to get deployed zarf packages for package completion args", "error", err)
	}
	// Populate list of package names
	for _, pkg := range deployedZarfPackages {
		pkgCandidates = append(pkgCandidates, pkg.Name)
	}

	return pkgCandidates, cobra.ShellCompDirectiveDefault
}

// verifyMode is the value type for the --verify flag.
type verifyMode string

const (
	verifyModeNever      verifyMode = "never"
	verifyModeIfPossible verifyMode = "if-possible"
	verifyModeAlways     verifyMode = "always"
)

// Set implements pflag.Value.
func (m *verifyMode) Set(s string) error {
	switch verifyMode(s) {
	case verifyModeNever, verifyModeIfPossible, verifyModeAlways:
		*m = verifyMode(s)
	default:
		return fmt.Errorf("invalid --verify value %q (must be never, if-possible, or always)", s)
	}
	return nil
}

// String implements pflag.Value.
func (m verifyMode) String() string { return string(m) }

// Type implements pflag.Value.
func (m verifyMode) Type() string { return "verifyMode" }

// toStrategy converts the flag value to the layout.VerificationStrategy used internally.
func (m verifyMode) toStrategy() layout.VerificationStrategy {
	switch m {
	case verifyModeNever:
		return layout.VerifyNever
	case verifyModeAlways:
		return layout.VerifyAlways
	default:
		return layout.VerifyIfPossible
	}
}

// newKeylessVerifyFlagSet creates a pflag.FlagSet containing only the 7 keyless
// verification flags (certificate identity/issuer, trusted root, tlog, timestamps).
// Used by newVerifyFlagSet and directly by the sign command, which registers --key
// separately with a command-specific usage string.
func newKeylessVerifyFlagSet(v *viper.Viper, f *packageVerifyFlags) *pflag.FlagSet {
	fs := pflag.NewFlagSet("keyless-verify", pflag.ContinueOnError)

	fs.StringVar(&f.certificateIdentity, "certificate-identity",
		v.GetString(VPkgCertificateIdentity), lang.CmdPackageVerifyFlagCertificateIdentity)
	fs.StringVar(&f.certificateIdentityRegexp, "certificate-identity-regexp",
		v.GetString(VPkgCertificateIdentityRegexp), lang.CmdPackageVerifyFlagCertificateIdentityRegexp)
	fs.StringVar(&f.certificateOIDCIssuer, "certificate-oidc-issuer",
		v.GetString(VPkgCertificateOIDCIssuer), lang.CmdPackageVerifyFlagCertificateOIDCIssuer)
	fs.StringVar(&f.certificateOIDCIssuerRegexp, "certificate-oidc-issuer-regexp",
		v.GetString(VPkgCertificateOIDCIssuerRegexp), lang.CmdPackageVerifyFlagCertificateOIDCIssuerRegexp)
	fs.StringVar(&f.trustedRoot, "trusted-root",
		v.GetString(VPkgTrustedRoot), lang.CmdPackageVerifyFlagTrustedRoot)

	ignoreTlogDefault := true
	if v.IsSet(VPkgInsecureIgnoreTlog) {
		ignoreTlogDefault = v.GetBool(VPkgInsecureIgnoreTlog)
	}
	fs.BoolVar(&f.insecureIgnoreTlog, "insecure-ignore-tlog", ignoreTlogDefault,
		lang.CmdPackageVerifyFlagInsecureIgnoreTlog)
	fs.BoolVar(&f.useSignedTimestamps, "use-signed-timestamps",
		v.GetBool(VPkgUseSignedTimestamps), lang.CmdPackageVerifyFlagUseSignedTimestamps)

	annotateFlagGroup(fs, verifyFlagGroupTitle)
	return fs
}

// newVerifyFlagSet creates a pflag.FlagSet containing all package verification flags
func newVerifyFlagSet(v *viper.Viper, f *packageVerifyFlags) *pflag.FlagSet {
	fs := pflag.NewFlagSet("verify", pflag.ContinueOnError)

	fs.StringVarP(&f.publicKeyPath, "key", "k", v.GetString(VPkgPublicKey), lang.CmdPackageFlagFlagPublicKey)
	f.verify = verifyModeIfPossible
	fs.VarP(&f.verify, "verify", "", lang.CmdPackageFlagVerify)
	fs.Lookup("verify").NoOptDefVal = string(verifyModeAlways)

	fs.AddFlagSet(newKeylessVerifyFlagSet(v, f))
	annotateFlagGroup(fs, verifyFlagGroupTitle)
	return fs
}

// addVerifyFlags registers the full verification flag set on cmd and marks the
// key/keyless flags mutually exclusive. Use this for all commands that load packages.
// The sign and verify commands are exceptions — they register --key manually and use
// newKeylessVerifyFlagSet directly, then call markVerifyFlagsMutuallyExclusive themselves.
func addVerifyFlags(cmd *cobra.Command, v *viper.Viper, f *packageVerifyFlags) {
	cmd.Flags().AddFlagSet(newVerifyFlagSet(v, f))
	markVerifyFlagsMutuallyExclusive(cmd)
}

// markVerifyFlagsMutuallyExclusive registers --key vs keyless flag mutual exclusions on cmd.
// Must be called after cmd.Flags().AddFlagSet so all flags are present on the command.
func markVerifyFlagsMutuallyExclusive(cmd *cobra.Command) {
	cmd.MarkFlagsMutuallyExclusive("key", "certificate-identity")
	cmd.MarkFlagsMutuallyExclusive("key", "certificate-identity-regexp")
	cmd.MarkFlagsMutuallyExclusive("key", "certificate-oidc-issuer")
	cmd.MarkFlagsMutuallyExclusive("key", "certificate-oidc-issuer-regexp")
	cmd.MarkFlagsMutuallyExclusive("certificate-identity", "certificate-identity-regexp")
	cmd.MarkFlagsMutuallyExclusive("certificate-oidc-issuer", "certificate-oidc-issuer-regexp")
}

// buildVerifyBlobOptions builds signing.VerifyBlobOptions from the verification flags,
// applying the tlog auto-disable logic for keyless identity verification.
func (f *packageVerifyFlags) buildVerifyBlobOptions(cmd *cobra.Command, v *viper.Viper) *signing.VerifyBlobOptions {
	opts := signing.DefaultVerifyBlobOptions()
	opts.Key = f.publicKeyPath
	opts.CertVerify.CertIdentity = f.certificateIdentity
	opts.CertVerify.CertIdentityRegexp = f.certificateIdentityRegexp
	opts.CertVerify.CertOidcIssuer = f.certificateOIDCIssuer
	opts.CertVerify.CertOidcIssuerRegexp = f.certificateOIDCIssuerRegexp
	opts.CommonVerifyOptions.TrustedRootPath = f.trustedRoot
	opts.CommonVerifyOptions.UseSignedTimestamps = f.useSignedTimestamps
	opts.CommonVerifyOptions.IgnoreTlog = f.validateKeylessVerifyTlog(cmd, v)
	return &opts
}

// validateKeylessVerifyTlog requires tlog verification for keyless identities
// unless the user explicitly configured the insecure override.
func (f *packageVerifyFlags) validateKeylessVerifyTlog(cmd *cobra.Command, v *viper.Viper) bool {
	// When a keyless identity is provided, require tlog verification by default so the
	// inclusion proof establishes when the signature was made. Honor any explicit override.
	// cmd may be nil when run() is called directly (e.g. from tests); in that case only
	// the viper config path is checked for an explicit override.
	hasKeylessIdentity := f.certificateIdentity != "" || f.certificateIdentityRegexp != ""
	tlogExplicit := v.IsSet(VPkgInsecureIgnoreTlog)
	if cmd != nil {
		tlogExplicit = tlogExplicit || cmd.Flags().Changed("insecure-ignore-tlog")
	}
	if hasKeylessIdentity && !tlogExplicit {
		return false
	}
	return f.insecureIgnoreTlog
}

// preRunE is the cobra PreRunE handler for commands that embed packageVerifyFlags.
// It is promoted to embedding structs automatically, so no per-command wrapper is needed.
func (f *packageVerifyFlags) preRunE(cmd *cobra.Command, _ []string) error {
	v := getViper()
	// Apply viper default for --verify when the flag was not set on the CLI.
	if !cmd.Flags().Changed("verify") && v.IsSet(VPkgVerify) {
		if err := f.verify.Set(v.GetString(VPkgVerify)); err != nil {
			return fmt.Errorf("invalid package.verify config value %q: %w", v.GetString(VPkgVerify), err)
		}
	}
	return nil
}
