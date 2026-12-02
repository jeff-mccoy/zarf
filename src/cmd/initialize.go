// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2021-Present The Zarf Authors

// Package cmd contains the CLI commands for Zarf.
package cmd

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/AlecAivazis/survey/v2"
	"github.com/zarf-dev/zarf/src/api"
	"github.com/zarf-dev/zarf/src/config"
	"github.com/zarf-dev/zarf/src/config/lang"
	"github.com/zarf-dev/zarf/src/pkg/cluster"
	"github.com/zarf-dev/zarf/src/pkg/helpers"
	"github.com/zarf-dev/zarf/src/pkg/logger"
	"github.com/zarf-dev/zarf/src/pkg/packager"
	"github.com/zarf-dev/zarf/src/pkg/packager/filters"
	"github.com/zarf-dev/zarf/src/pkg/pki"
	"github.com/zarf-dev/zarf/src/pkg/state"
	"github.com/zarf-dev/zarf/src/pkg/utils"
	kerrors "k8s.io/apimachinery/pkg/api/errors"

	"github.com/spf13/cobra"
)

const (
	initAPIVersionV1Alpha1 = "v1alpha1"
	initAPIVersionV1Beta1  = "v1beta1"
	initPackageRepository  = "ghcr.io/zarf-dev/packages"
)

type initOptions struct {
	*architectureOptions
	setVariables               map[string]string
	valuesFiles                []string
	setValues                  map[string]string
	optionalComponents         string
	skipValuesSchemaValidation bool
	gitServer                  state.GitServerInfo
	registryInfo               state.RegistryInfo
	injectorPort               int
	injectorImage              string
	takeOwnership              bool
	forceConflicts             bool
	timeout                    time.Duration
	retries                    int
	confirm                    bool
	ociConcurrency             int
	agentTLSCAPath             string
	agentTLSCertPath           string
	agentTLSKeyPath            string
	agentMutationPolicy        string
	packageVerifyFlags
	sourceRegistryTLS registryTLSFiles
}

func newInitCommand(architecture *architectureOptions) *cobra.Command {
	o := &initOptions{architectureOptions: architecture}

	cmd := &cobra.Command{
		Use:     "init [ PACKAGE_SOURCE ]",
		Aliases: []string{"i"},
		Short:   lang.CmdInitShort,
		Long:    lang.CmdInitLong,
		Example: lang.CmdInitExample,
		Args:    cobra.MaximumNArgs(1),
		PreRunE: o.preRunE,
		RunE:    o.run,
	}

	v := getViper()

	// Init package set variable flags
	cmd.Flags().StringToStringVar(&o.setVariables, "set-variables", v.GetStringMapString(VPkgDeploySet), lang.CmdInitFlagSetVariables)
	cmd.Flags().StringSliceVarP(&o.valuesFiles, "values", "v", GetStringSlice(v, VPkgDeployValues), lang.CmdPackageDeployFlagValuesFiles)
	cmd.Flags().StringToStringVar(&o.setValues, "set-values", v.GetStringMapString(VPkgDeploySetValues), lang.CmdPackageDeployFlagSetValues)

	// Continue to require --confirm flag for init command to avoid accidental deployments
	cmd.Flags().BoolVarP(&o.confirm, "confirm", "c", false, lang.CmdInitFlagConfirm)
	cmd.Flags().StringVar(&o.optionalComponents, "components", v.GetString(VInitComponents), lang.CmdInitFlagComponents)

	cmd.Flags().StringVar((*string)(&o.registryInfo.RegistryMode), "registry-mode", "",
		fmt.Sprintf("How to access the registry (valid values: %s, %s, %s). Proxy mode is an alpha feature", state.RegistryModeNodePort, state.RegistryModeProxy, state.RegistryModeExternal))
	cmd.Flags().IntVar(&o.injectorPort, "injector-port", v.GetInt(VInitInjectorPort),
		"The port that the injector will be exposed through. Affects the service nodeport in nodeport mode and pod hostport in proxy mode")
	cmd.Flags().StringVar(&o.injectorImage, "injector-image", v.GetString(VInitInjectorImage),
		"Image for the injector. Required in proxy mode unless a previous proxy injector image is saved in cluster state. This image must be available on every node")

	// Flags for using an external Git server
	cmd.Flags().StringVar(&o.gitServer.Address, "git-url", v.GetString(VInitGitURL), lang.CmdInitFlagGitURL)
	cmd.Flags().StringVar(&o.gitServer.PushUsername, "git-push-username", v.GetString(VInitGitPushUser), lang.CmdInitFlagGitPushUser)
	cmd.Flags().StringVar(&o.gitServer.PushPassword, "git-push-password", v.GetString(VInitGitPushPass), lang.CmdInitFlagGitPushPass)
	cmd.Flags().StringVar(&o.gitServer.PullUsername, "git-pull-username", v.GetString(VInitGitPullUser), lang.CmdInitFlagGitPullUser)
	cmd.Flags().StringVar(&o.gitServer.PullPassword, "git-pull-password", v.GetString(VInitGitPullPass), lang.CmdInitFlagGitPullPass)

	// Flags for using an external registry
	cmd.Flags().StringVar(&o.registryInfo.Address, "registry-url", v.GetString(VInitRegistryURL), lang.CmdInitFlagRegURL)
	registryPort := v.GetInt(VInitRegistryPort)
	if v.IsSet(VInitRegistryNodeport) {
		registryPort = v.GetInt(VInitRegistryNodeport)
	}
	cmd.Flags().IntVar(&o.registryInfo.Port, "registry-port", registryPort, lang.CmdInitFlagRegPort)
	cmd.Flags().StringVar(&o.registryInfo.PushUsername, "registry-push-username", v.GetString(VInitRegistryPushUser), lang.CmdInitFlagRegPushUser)
	cmd.Flags().StringVar(&o.registryInfo.PushPassword, "registry-push-password", v.GetString(VInitRegistryPushPass), lang.CmdInitFlagRegPushPass)
	cmd.Flags().StringVar(&o.registryInfo.PullUsername, "registry-pull-username", v.GetString(VInitRegistryPullUser), lang.CmdInitFlagRegPullUser)
	cmd.Flags().StringVar(&o.registryInfo.PullPassword, "registry-pull-password", v.GetString(VInitRegistryPullPass), lang.CmdInitFlagRegPullPass)
	cmd.Flags().StringVar(&o.registryInfo.Secret, "registry-secret", v.GetString(VInitRegistrySecret), lang.CmdInitFlagRegSecret)

	// Flags for providing user-managed agent TLS certificates
	cmd.Flags().StringVar(&o.agentTLSCAPath, "agent-tls-ca", v.GetString(VInitAgentTLSCA), "Path to a PEM-encoded CA certificate for the Zarf agent")
	cmd.Flags().StringVar(&o.agentTLSCertPath, "agent-tls-cert", v.GetString(VInitAgentTLSCert), "Path to a PEM-encoded TLS certificate for the Zarf agent")
	cmd.Flags().StringVar(&o.agentTLSKeyPath, "agent-tls-key", v.GetString(VInitAgentTLSKey), "Path to a PEM-encoded TLS private key for the Zarf agent")
	cmd.Flags().StringVar(&o.agentMutationPolicy, "agent-mutation-policy", v.GetString(VInitAgentMutationPolicy), `Controls agent mutation behavior: "all" mutates all resources by default, "labeled" mutates only resources labeled zarf.dev/agent: mutate`)

	// Flags that control how a deployment proceeds
	// Always require take-ownership flag (no viper)
	cmd.Flags().BoolVar(&o.takeOwnership, "take-ownership", false, lang.CmdPackageDeployFlagTakeOwnership)
	cmd.Flags().BoolVar(&o.forceConflicts, "force-conflicts", false, lang.CmdPackageDeployFlagForceConflicts)
	cmd.Flags().DurationVar(&o.timeout, "timeout", v.GetDuration(VPkgDeployTimeout), lang.CmdPackageDeployFlagTimeout)
	cmd.Flags().BoolVar(&o.skipValuesSchemaValidation, "skip-values-schema-validation", false, lang.CmdPackageDeployFlagSkipValuesSchema)

	cmd.Flags().IntVar(&o.retries, "retries", v.GetInt(VPkgRetries), lang.CmdPackageFlagRetries)
	cmd.Flags().IntVar(&o.ociConcurrency, "oci-concurrency", v.GetInt(VPkgOCIConcurrency), lang.CmdPackageFlagConcurrency)
	addVerifyFlags(cmd, v, &o.packageVerifyFlags)

	// Agent TLS flags must all be provided together
	cmd.MarkFlagsRequiredTogether("agent-tls-ca", "agent-tls-cert", "agent-tls-key")

	// If an external registry is used then don't allow users to configure the internal registry / injector
	cmd.MarkFlagsMutuallyExclusive("registry-url", "injector-port")
	cmd.MarkFlagsMutuallyExclusive("registry-url", "injector-image")
	cmd.MarkFlagsMutuallyExclusive("registry-url", "registry-port")
	cmd.MarkFlagsMutuallyExclusive("registry-url", "registry-secret")

	cmd.Flags().SortFlags = true

	addSourceRegistryTLSFlags(cmd, v, &o.sourceRegistryTLS)
	return cmd
}

func (o *initOptions) run(cmd *cobra.Command, args []string) error {
	ctx := cmd.Context()

	err := o.validateInitFlags()
	if err != nil {
		return fmt.Errorf("invalid command flags were provided: %w", err)
	}

	var agentTLS *pki.GeneratedPKI
	if o.agentTLSCAPath != "" {
		loadedTLS, err := loadAndValidateAgentTLS(o.agentTLSCAPath, o.agentTLSCertPath, o.agentTLSKeyPath)
		if err != nil {
			return fmt.Errorf("invalid agent TLS certificates: %w", err)
		}
		agentTLS = &loadedTLS
	}

	existingState, err := loadExistingState(ctx)
	if err != nil {
		return err
	}
	if err := validateExistingState(existingState, o.registryInfo, o.gitServer, agentTLS); err != nil {
		return err
	}
	registryMode := o.registryInfo.RegistryMode
	if existingState != nil {
		if registryMode == "" {
			registryMode = existingState.RegistryInfo.RegistryMode
		}
		if registryMode == state.RegistryModeProxy && o.injectorImage == "" && existingState.RegistryInfo.RegistryMode == state.RegistryModeProxy {
			o.injectorImage = existingState.InjectorInfo.Image
		}
	}
	if registryMode == state.RegistryModeProxy && o.injectorImage == "" {
		return fmt.Errorf("--injector-image is required for proxy registry mode when no previous proxy injector image is saved in cluster state")
	}

	if o.registryInfo.RegistryMode == "" && o.registryInfo.Address != "" {
		o.registryInfo.RegistryMode = state.RegistryModeExternal
	}

	packageSource := ""

	if len(args) > 0 {
		packageSource = args[0]
	} else {
		// Try to use an init-package in the executable directory if none exist in current working directory
		packageSource, err = o.findInitPackage(cmd.Context())
		if err != nil {
			return err
		}
	}

	v := getViper()
	o.setVariables = helpers.TransformAndMergeMap(
		v.GetStringMapString(VPkgDeploySet), o.setVariables, strings.ToUpper)
	o.setValues = mergeMap(v.GetStringMapString(VPkgDeploySetValues), o.setValues)
	values, err := parseValues(ctx, o.valuesFiles, o.setValues)
	if err != nil {
		return err
	}

	cachePath, err := getCachePath(ctx)
	if err != nil {
		return err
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
		VerifyBlobOptions:    o.buildVerifyBlobOptions(cmd, v),
		VerificationStrategy: o.verify.toStrategy(),
		Filter:               filter,
		Architecture:         o.selectedArchitecture(),
		CachePath:            cachePath,
		RemoteOptions:        defaultRemoteOptions(),
		RegistryTLS:          registryTLS,
	}
	pkgLayout, err := packager.LoadPackage(ctx, packageSource, loadOpt)
	if err != nil {
		return fmt.Errorf("unable to load package: %w", err)
	}
	if !pkgLayout.Definition().IsInitConfig() {
		return fmt.Errorf("zarf init can only deploy packages of kind \"%s\"", api.ZarfInitConfig)
	}
	defer func() {
		err = errors.Join(err, pkgLayout.Cleanup())
	}()

	opts := packager.DeployOptions{
		SetVariables:               o.setVariables,
		Values:                     values,
		Source:                     packageSource,
		GitServer:                  o.gitServer,
		RegistryInfo:               o.registryInfo,
		TakeOwnership:              o.takeOwnership,
		ForceConflicts:             o.forceConflicts,
		Timeout:                    o.timeout,
		Retries:                    o.retries,
		OCIConcurrency:             o.ociConcurrency,
		InjectorPort:               o.injectorPort,
		InjectorImage:              o.injectorImage,
		RemoteOptions:              defaultRemoteOptions(),
		IsInteractive:              !o.confirm,
		AgentTLS:                   agentTLS,
		AgentMutationPolicy:        state.MutationPolicy(o.agentMutationPolicy),
		SkipValuesSchemaValidation: o.skipValuesSchemaValidation,
	}
	_, err = deploy(ctx, pkgLayout, opts, optionalComponents)
	if err != nil {
		return err
	}

	logger.From(ctx).Info("init complete. To get credentials for Zarf deployed services run `zarf tools get-creds`")
	return nil
}

func (o *initOptions) findInitPackage(ctx context.Context) (string, error) {
	initPackageName := config.GetInitPackageName(o.selectedArchitecture())
	// First, look for the init package in the current working directory
	if !helpers.InvalidPath(initPackageName) {
		return initPackageName, nil
	}

	// Next, look for the init package in the executable directory
	binaryPath, err := utils.GetFinalExecutablePath()
	if err != nil {
		return "", err
	}
	executableDir := path.Dir(binaryPath)
	if !helpers.InvalidPath(filepath.Join(executableDir, initPackageName)) {
		return filepath.Join(executableDir, initPackageName), nil
	}

	// Create the cache directory if it doesn't exist
	absCachePath, err := getCachePath(ctx)
	if err != nil {
		return "", err
	}
	// Verify that we can write to the path
	if helpers.InvalidPath(absCachePath) {
		// Create the directory if the path is invalid
		err = helpers.CreateDirectory(absCachePath, helpers.ReadExecuteAllWriteUser)
		if err != nil {
			return "", fmt.Errorf("unable to create the cache directory %s: %w", absCachePath, err)
		}
	}

	// Next, look in the cache directory
	if !helpers.InvalidPath(filepath.Join(absCachePath, initPackageName)) {
		// join and return
		return filepath.Join(absCachePath, initPackageName), nil
	}

	if o.confirm {
		return "", lang.ErrInitNotFound
	}

	// Finally, if the init-package doesn't exist in the cache directory, suggest downloading it
	err = o.downloadInitPackage(ctx, absCachePath)
	if err != nil {
		return "", fmt.Errorf("failed to download the init package: %w", err)
	}
	return filepath.Join(absCachePath, initPackageName), nil
}

func getInitPackageURL(version, apiVersion string) (string, error) {
	switch apiVersion {
	case initAPIVersionV1Alpha1:
		return fmt.Sprintf("%s/init:%s", initPackageRepository, version), nil
	case initAPIVersionV1Beta1:
		return fmt.Sprintf("%s/%s/init:%s", initPackageRepository, apiVersion, version), nil
	default:
		return "", fmt.Errorf("unsupported init package API version %q: must be %s or %s", apiVersion, initAPIVersionV1Alpha1, initAPIVersionV1Beta1)
	}
}

func (o *initOptions) downloadInitPackage(ctx context.Context, cacheDirectory string) error {
	l := logger.From(ctx)
	url, err := getInitPackageURL(config.CLIVersion, initAPIVersionV1Beta1)
	if err != nil {
		return err
	}

	// Give the user the choice to download the init-package and note that this does require an internet connection
	l.Info("the init package was not found locally, but can be pulled in connected environments", "url", fmt.Sprintf("oci://%s", url))

	var confirmDownload bool
	prompt := &survey.Confirm{
		Message: lang.CmdInitPullConfirm,
	}
	if err := survey.AskOne(prompt, &confirmDownload); err != nil {
		return fmt.Errorf("confirm download canceled: %w", err)
	}

	// If the user wants to download the init-package, download it
	if confirmDownload {
		// Add the oci:// prefix
		url = fmt.Sprintf("oci://%s", url)

		cachePath, err := getCachePath(ctx)
		if err != nil {
			return err
		}

		pullOptions := packager.PullOptions{
			Architecture:   o.selectedArchitecture(),
			OCIConcurrency: o.ociConcurrency,
			CachePath:      cachePath,
		}

		_, err = packager.Pull(ctx, url, cacheDirectory, pullOptions)
		if err != nil {
			return fmt.Errorf("unable to download the init package: %w", err)
		}

		return nil
	}
	// Otherwise, exit and tell the user to manually download the init-package
	return errors.New(lang.CmdInitPullErrManual)
}

// loadExistingState returns nil when the cluster is unavailable or has not been initialized.
func loadExistingState(ctx context.Context) (*state.State, error) {
	c, err := cluster.New(ctx)
	// If there's no cluster available an init has not happened yet, or this is a custom init
	if err != nil {
		return nil, nil
	}
	s, err := c.LoadState(ctx)
	// If there is no state found this is the first init on this cluster
	if kerrors.IsNotFound(err) {
		return nil, nil
	}
	return s, err
}

// validateExistingState prevents changing service information after initialization.
func validateExistingState(s *state.State, registryInfo state.RegistryInfo, gitServer state.GitServerInfo, agentTLS *pki.GeneratedPKI) error {
	if s == nil {
		return nil
	}

	if helpers.IsNotZeroAndNotEqual(gitServer, s.GitServer) {
		return fmt.Errorf("cannot change git server information after initial init, to update run `zarf tools update-creds git`")
	}
	if state.CheckIfRegistryAddressOrCredsChanged(s.RegistryInfo, registryInfo) {
		return fmt.Errorf("cannot change registry information after initial init, to update run `zarf tools update-creds registry`")
	}
	if agentTLS != nil {
		if !bytes.Equal(agentTLS.CA, s.AgentInfo.TLS.CA) ||
			!bytes.Equal(agentTLS.Cert, s.AgentInfo.TLS.Cert) ||
			!bytes.Equal(agentTLS.Key, s.AgentInfo.TLS.Key) {
			return fmt.Errorf("cannot change agent TLS certificates after initial init, to update run `zarf tools update-creds agent`")
		}
	}
	return nil
}

// loadAndValidateAgentTLS reads agent TLS files from disk and validates them.
func loadAndValidateAgentTLS(caPath, certPath, keyPath string) (pki.GeneratedPKI, error) {
	ca, err := os.ReadFile(caPath)
	if err != nil {
		return pki.GeneratedPKI{}, fmt.Errorf("unable to read agent TLS CA: %w", err)
	}
	cert, err := os.ReadFile(certPath)
	if err != nil {
		return pki.GeneratedPKI{}, fmt.Errorf("unable to read agent TLS cert: %w", err)
	}
	key, err := os.ReadFile(keyPath)
	if err != nil {
		return pki.GeneratedPKI{}, fmt.Errorf("unable to read agent TLS key: %w", err)
	}
	if _, err := tls.X509KeyPair(cert, key); err != nil {
		return pki.GeneratedPKI{}, fmt.Errorf("agent TLS cert and key do not match: %w", err)
	}
	parsed, err := pki.ParseCertFromPEM(cert)
	if err != nil {
		return pki.GeneratedPKI{}, fmt.Errorf("failed to parse agent TLS certificate: %w", err)
	}
	caPool := x509.NewCertPool()
	if !caPool.AppendCertsFromPEM(ca) {
		return pki.GeneratedPKI{}, fmt.Errorf("failed to parse provided CA certificate")
	}
	if _, err := parsed.Verify(x509.VerifyOptions{
		Roots:   caPool,
		DNSName: state.ZarfAgentHost,
	}); err != nil {
		return pki.GeneratedPKI{}, fmt.Errorf("agent TLS certificate failed validation: %w", err)
	}
	return pki.GeneratedPKI{CA: ca, Cert: cert, Key: key}, nil
}

func (o *initOptions) validateInitFlags() error {
	// If 'git-url' is provided, make sure they provided values for the username and password of the push user
	if o.gitServer.Address != "" {
		if o.gitServer.PushUsername == "" || o.gitServer.PushPassword == "" {
			return fmt.Errorf(lang.CmdInitErrValidateGit)
		}
	}

	// If 'registry-url' is provided, make sure they provided values for the username and password of the push user
	if o.registryInfo.Address != "" {
		if o.registryInfo.PushUsername == "" || o.registryInfo.PushPassword == "" {
			return fmt.Errorf(lang.CmdInitErrValidateRegistry)
		}
	}

	if o.registryInfo.RegistryMode != "" {
		if o.registryInfo.RegistryMode != state.RegistryModeNodePort &&
			o.registryInfo.RegistryMode != state.RegistryModeProxy && o.registryInfo.RegistryMode != state.RegistryModeExternal {
			return fmt.Errorf("invalid registry mode %q, must be %q, %q, or %q", o.registryInfo.RegistryMode,
				state.RegistryModeNodePort, state.RegistryModeProxy, state.RegistryModeExternal)
		}
	}

	if o.registryInfo.RegistryMode == state.RegistryModeExternal && o.registryInfo.Address == "" {
		return fmt.Errorf("--registry-url is required when --registry-mode=external")
	}
	if o.registryInfo.RegistryMode != "" && o.registryInfo.RegistryMode != state.RegistryModeExternal && o.registryInfo.Address != "" {
		return fmt.Errorf("--registry-url cannot be used with --registry-mode=%s", o.registryInfo.RegistryMode)
	}

	switch state.MutationPolicy(o.agentMutationPolicy) {
	case state.MutationPolicyAll, state.MutationPolicyLabeled:
	default:
		return fmt.Errorf("invalid agent mutation policy %q, must be %q or %q", o.agentMutationPolicy,
			state.MutationPolicyAll, state.MutationPolicyLabeled)
	}

	return nil
}
