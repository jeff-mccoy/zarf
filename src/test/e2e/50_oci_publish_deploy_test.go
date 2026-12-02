// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2021-Present The Zarf Authors

// Package test provides e2e tests for Zarf.
package test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	_ "github.com/distribution/distribution/v3/registry/storage/driver/inmemory" // used for docker test registry
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"github.com/zarf-dev/zarf/src/pkg/pki"
	"github.com/zarf-dev/zarf/src/test/testutil"
	"oras.land/oras-go/v2/registry"
)

type PublishDeploySuiteTestSuite struct {
	suite.Suite
	*require.Assertions
	Reference   registry.Reference
	PackagesDir string
}

var badDeployRef = registry.Reference{
	Registry:   "localhost:5000",
	Repository: "zarf-test",
	Reference:  "bad-tag",
}

func (suite *PublishDeploySuiteTestSuite) SetupSuite() {
	suite.Assertions = require.New(suite.T())
	suite.PackagesDir = suite.T().TempDir()
	suite.Reference.Registry = testutil.SetupInMemoryRegistry(testutil.TestContext(suite.T()), suite.T(), 31889)
}

func (suite *PublishDeploySuiteTestSuite) TearDownSuite() {
	local := fmt.Sprintf("zarf-package-helm-charts-%s-0.0.1.tar.zst", e2e.Arch)
	e2e.CleanFiles(suite.T(), local)
}

func (suite *PublishDeploySuiteTestSuite) Test_0_Publish() {
	suite.T().Log("E2E: Package Publish oci://")

	privateKeyFlag := "--signing-key=src/test/packages/zarf-test.prv-key"
	publicKeyFlag := "--key=src/test/packages/zarf-test.pub"

	chartPackagePath := filepath.Join("examples", "helm-charts")
	stdOut, stdErr, err := e2e.Zarf(suite.T(), "package", "create", chartPackagePath, "-o", suite.PackagesDir, privateKeyFlag)
	suite.NoError(err, stdOut, stdErr)
	// Publish package.
	example := filepath.Join(suite.PackagesDir, fmt.Sprintf("zarf-package-helm-charts-%s-0.0.1.tar.zst", e2e.Arch))
	ref := suite.Reference.String()
	stdOut, stdErr, err = e2e.Zarf(suite.T(), "package", "publish", example, "oci://"+ref, "--plain-http")
	suite.NoError(err, stdOut, stdErr)
	stdOut, stdErr, err = e2e.Zarf(suite.T(), "package", "verify", "oci://"+ref+"/helm-charts:0.0.1", "--plain-http", publicKeyFlag)
	suite.NoError(err, stdOut, stdErr)

	// Publish w/ package missing `metadata.version` field.
	example = filepath.Join(suite.PackagesDir, fmt.Sprintf("zarf-package-component-actions-%s.tar.zst", e2e.Arch))
	_, stdErr, err = e2e.Zarf(suite.T(), "package", "publish", example, "oci://"+ref, "--plain-http")
	suite.Error(err, stdErr)

	// Inline publish package.
	stdOut, stdErr, err = e2e.Zarf(suite.T(), "package", "create", chartPackagePath, "-o", "oci://"+ref, "--plain-http", "--oci-concurrency=5")
	suite.NoError(err, stdOut, stdErr)

	// Inline publish flavor.
	chartPackagePath = filepath.Join("examples", "package-flavors")
	stdOut, stdErr, err = e2e.Zarf(suite.T(), "package", "create", chartPackagePath, "-o", "oci://"+ref, "--flavor", "oracle-cookie-crunch", "--plain-http", privateKeyFlag)
	suite.NoError(err, stdOut, stdErr)

	// Publish from OCI to OCI
	stdOut, stdErr, err = e2e.Zarf(suite.T(), "package", "publish", "oci://"+ref+"/package-flavors:1.0.0-oracle-cookie-crunch", "oci://"+ref+"/namespace/", "--plain-http")
	suite.NoError(err, stdOut, stdErr)

	// Inspect published flavor.
	stdOut, stdErr, err = e2e.Zarf(suite.T(), "package", "inspect", "definition", "oci://"+ref+"/namespace/package-flavors:1.0.0-oracle-cookie-crunch", "--plain-http", publicKeyFlag)
	suite.NoError(err, stdOut, stdErr)

	// Inspect the published package.
	stdOut, stdErr, err = e2e.Zarf(suite.T(), "package", "inspect", "definition", "oci://"+ref+"/helm-charts:0.0.1", "--plain-http")
	suite.NoError(err, stdOut, stdErr)

	// Copy an OCI package without its optional oci:// source or destination prefix. The source tag must be preserved.
	stdOut, stdErr, err = e2e.Zarf(suite.T(), "package", "publish", ref+"/helm-charts:0.0.1", ref+"/implicit-source", "--plain-http")
	suite.NoError(err, stdOut, stdErr)
	stdOut, stdErr, err = e2e.Zarf(suite.T(), "package", "inspect", "definition", "oci://"+ref+"/implicit-source/helm-charts:0.0.1", "--plain-http")
	suite.NoError(err, stdOut, stdErr)
}

func TestPublishPackageMTLS(t *testing.T) {
	ctx := testutil.TestContext(t)
	source, sourceTLS := testutil.SetupInMemoryRegistryMTLS(ctx, t)
	destination, destinationTLS := testutil.SetupInMemoryRegistryMTLS(ctx, t)
	sourceCA, sourceCert, sourceKey := writeRegistryTLSFiles(t, sourceTLS)
	destinationCA, destinationCert, destinationKey := writeRegistryTLSFiles(t, destinationTLS)
	cache := t.TempDir()

	sourceNamespace := "oci://" + source + "/packages"
	destinationNamespace := "oci://" + destination + "/packages"
	const packageRef = "/simple-package:0.0.1"
	stdout, stderr, err := e2e.Zarf(t, "package", "create", "src/test/packages/11-simple-package",
		"--output", sourceNamespace, "--cache", cache, "--skip-sbom", "--confirm",
		"--destination-tls-ca", sourceCA,
		"--destination-tls-cert", sourceCert,
		"--destination-tls-key", sourceKey)
	require.NoError(t, err, stdout, stderr)

	stdout, stderr, err = e2e.Zarf(t, "package", "publish", sourceNamespace+packageRef, destinationNamespace,
		"--cache", cache, "--plain-http",
		"--source-tls-ca", sourceCA,
		"--source-tls-cert", sourceCert,
		"--source-tls-key", sourceKey,
		"--destination-tls-ca", destinationCA,
		"--destination-tls-cert", destinationCert,
		"--destination-tls-key", destinationKey)
	require.NoError(t, err, stdout, stderr)

	stdout, stderr, err = e2e.Zarf(t, "package", "inspect", "definition", destinationNamespace+packageRef,
		"--cache", cache,
		"--source-tls-ca", destinationCA,
		"--source-tls-cert", destinationCert,
		"--source-tls-key", destinationKey)
	require.NoError(t, err, stdout, stderr)
	require.Contains(t, stdout, "name: simple-package")
}

func writeRegistryTLSFiles(t *testing.T, material pki.GeneratedPKI) (caFile, certFile, keyFile string) {
	t.Helper()
	dir := t.TempDir()
	caFile = filepath.Join(dir, "ca.pem")
	certFile = filepath.Join(dir, "client.pem")
	keyFile = filepath.Join(dir, "client-key.pem")
	require.NoError(t, os.WriteFile(caFile, material.CA, 0o600))
	require.NoError(t, os.WriteFile(certFile, material.Cert, 0o600))
	require.NoError(t, os.WriteFile(keyFile, material.Key, 0o600))
	return caFile, certFile, keyFile
}

func (suite *PublishDeploySuiteTestSuite) Test_1_Deploy() {
	suite.T().Log("E2E: Package Deploy oci://")

	// Build the fully qualified reference.
	suite.Reference.Repository = "helm-charts"
	suite.Reference.Reference = "0.0.1"
	ref := suite.Reference.String()

	// Deploy the package via OCI.
	stdOut, stdErr, err := e2e.Zarf(suite.T(), "package", "deploy", "oci://"+ref, "--plain-http", "--confirm")
	suite.NoError(err, stdOut, stdErr)

	// Remove the package via OCI.
	stdOut, stdErr, err = e2e.Zarf(suite.T(), "package", "remove", "oci://"+ref, "--plain-http", "--confirm")
	suite.NoError(err, stdOut, stdErr)

	// Test deploy w/ bad ref.
	_, stdErr, err = e2e.Zarf(suite.T(), "package", "deploy", "oci://"+badDeployRef.String(), "--plain-http", "--confirm")
	suite.Error(err, stdErr)
}

func (suite *PublishDeploySuiteTestSuite) Test_2_Pull_And_Deploy() {
	suite.T().Log("E2E: Package Pull oci:// && Package Deploy tarball")

	// Pull the package via OCI.
	stdOut, stdErr, err := e2e.Zarf(suite.T(), "package", "pull", "oci://"+suite.Reference.String(), "--plain-http")
	suite.NoError(err, stdOut, stdErr)

	local := fmt.Sprintf("zarf-package-helm-charts-%s-0.0.1.tar.zst", e2e.Arch)
	defer e2e.CleanFiles(suite.T(), local)
	// Verify the package was pulled.
	suite.FileExists(local)

	// Deploy the local package.
	stdOut, stdErr, err = e2e.Zarf(suite.T(), "package", "deploy", local, "--confirm")
	suite.NoError(err, stdOut, stdErr)
}

func TestPublishDeploySuite(t *testing.T) {
	suite.Run(t, new(PublishDeploySuiteTestSuite))
}
