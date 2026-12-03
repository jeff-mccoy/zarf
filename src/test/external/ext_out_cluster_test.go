// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2021-Present The Zarf Authors

// Package external provides a test for interacting with external resources
package external

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"github.com/zarf-dev/zarf/src/pkg/helpers"
	"github.com/zarf-dev/zarf/src/pkg/utils"
	"github.com/zarf-dev/zarf/src/pkg/utils/exec"
	"github.com/zarf-dev/zarf/src/test/testutil"
	repov1 "helm.sh/helm/v4/pkg/repo/v1"
)

// Docker/k3d networking constants
const (
	network        = "k3d-k3s-external-test"
	giteaIP        = "172.31.0.99"
	giteaHost      = "gitea.localhost"
	registryHost   = "registry.localhost"
	clusterName    = "zarf-external-test"
	giteaUser      = "git-user"
	registryUser   = "push-user"
	commonPassword = "superSecurePassword"
	registryPort   = "5001" // Port 5001 to avoid macOS port 5000 conflict
)

var outClusterCredentialArgs = []string{
	"--git-push-username=" + giteaUser,
	"--git-push-password=" + commonPassword,
	"--git-url=http://" + giteaHost + ":3000",
	"--registry-push-username=" + registryUser,
	"--registry-push-password=" + commonPassword,
	fmt.Sprintf("--registry-url=%s:%s/test", registryHost, registryPort)}

// Additional values needed for Argo CD in this test.
// It uses 'curloptResolve' to force-map 'gitea.localhost' for test environments
// where the system's libcurl/RFC 6761 implementation would otherwise ignore
const gitConfig = `
extraObjects:
  - apiVersion: v1
    kind: ConfigMap
    metadata:
      name: git-config-localhost-resolve
    data:
      gitconfig: |
        [http]
            curloptResolve = gitea.localhost:3000:172.31.0.99

repoServer:
  volumes:
    - name: gitconfig-volume
      configMap:
        name: git-config-localhost-resolve

  volumeMounts:
    - name: gitconfig-volume
      mountPath: /etc/gitconfig
      subPath: gitconfig
`

type ExtOutClusterTestSuite struct {
	suite.Suite
	*require.Assertions
}

func (suite *ExtOutClusterTestSuite) SetupSuite() {
	suite.Assertions = require.New(suite.T())

	// Teardown any leftovers from previous tests
	// NOTE(mkcp): We dogsled these errors because some of these commands will error if they don't cleanup a resource,
	//   which is ok. A better solution would be checking for none or unexpected kinds of errors.
	_ = exec.CmdWithPrint("k3d", "cluster", "delete", clusterName) //nolint:errcheck
	_ = exec.CmdWithPrint("docker", "rm", "-f", registryHost)      //nolint:errcheck
	_ = exec.CmdWithPrint("docker", "compose", "down")             //nolint:errcheck
	_ = exec.CmdWithPrint("docker", "network", "remove", network)  //nolint:errcheck

	// Start the registry and gitea via docker compose. The network is created by compose.
	// The registry service depends on
	// registry-init completing (htpasswd generation) before it starts.
	err := exec.CmdWithPrint("docker", "compose", "up", "-d")
	suite.NoError(err, "unable to start external services")

	// Wait for registry to be ready (uses credentials since auth is enabled)
	regCatalogURL := fmt.Sprintf("http://%s:%s@localhost:%s/v2/_catalog", registryUser, commonPassword, registryPort)
	registryArgs := []string{"exec", registryHost, "wget", "-q", "-O-", regCatalogURL}
	err = waitForCondition(suite.T(), 1, "docker", registryArgs, `{"repositories"`)
	suite.NoError(err, "registry failed to start")

	// Create a k3d cluster with the proper networking and aliases
	// Configure containerd to use the external registry on port 5001
	registryConfigPath := filepath.Join(suite.T().TempDir(), "registries.yaml")
	registryConfig := fmt.Sprintf(`mirrors:
  "%s:%s":
    endpoint:
      - http://%s:%s
`, registryHost, registryPort, registryHost, registryPort)
	err = os.WriteFile(registryConfigPath, []byte(registryConfig), 0600)
	suite.NoError(err, "unable to write registry config")

	err = exec.CmdWithPrint("k3d", "cluster", "create", clusterName,
		"--network", network,
		"--host-alias", giteaIP+":"+giteaHost,
		"--registry-config", registryConfigPath)
	suite.NoError(err, "unable to create the k3d cluster")

	// Wait for gitea to deploy properly
	giteaArgs := []string{"inspect", "-f", "{{.State.Health.Status}}", "gitea.localhost"}
	err = waitForCondition(suite.T(), 2, "docker", giteaArgs, "healthy")
	suite.NoError(err)
}

func (suite *ExtOutClusterTestSuite) TearDownSuite() {
	// Tear down all of that stuff we made for local runs
	err := exec.CmdWithPrint("k3d", "cluster", "delete", clusterName)
	suite.NoError(err, "unable to teardown cluster")

	err = exec.CmdWithPrint("docker", "compose", "down")
	suite.NoError(err, "unable to teardown external services")
}

func (suite *ExtOutClusterTestSuite) Test_0_Mirror() {
	// Use Zarf to mirror a package to the services (do this as test 0 so that the registry is unpolluted)
	t := suite.T()
	tmpdir := t.TempDir()
	err := exec.CmdWithPrint(zarfBinPath, "package", "create", "../../../examples/argocd", "-o", tmpdir, "--skip-sbom")
	suite.NoError(err)
	mirrorArgs := []string{"package", "mirror-resources", filepath.Join(tmpdir, fmt.Sprintf("zarf-package-argocd-%s.tar.zst", runtime.GOARCH)), "--confirm"}
	mirrorArgs = append(mirrorArgs, outClusterCredentialArgs...)
	err = exec.CmdWithPrint(zarfBinPath, mirrorArgs...)
	suite.NoError(err, "unable to mirror the package with zarf")

	// Check that the registry contains the images we want
	regCatalogURL := fmt.Sprintf("http://%s:%s@%s:%s/v2/_catalog", registryUser, commonPassword, registryHost, registryPort)
	respReg, err := http.Get(regCatalogURL)
	suite.NoError(err)
	regBody, err := io.ReadAll(respReg.Body)
	suite.NoError(err)
	fmt.Println(string(regBody))
	suite.Equal(200, respReg.StatusCode)
	suite.Contains(string(regBody), "stefanprodan/podinfo", "registry did not contain the expected image")
	suite.Contains(string(regBody), "stefanprodan/charts/podinfo", "registry did not contain the expected image")
	suite.Contains(string(regBody), "dhpup/oci-edge", "registry did not contain the expected image")

	// Check that the git server contains the repos we want
	gitRepoURL := fmt.Sprintf("http://%s:%s@%s:3000/api/v1/repos/search", giteaUser, commonPassword, giteaHost)
	respGit, err := http.Get(gitRepoURL)
	suite.NoError(err)
	gitBody, err := io.ReadAll(respGit.Body)
	suite.NoError(err)
	fmt.Println(string(gitBody))
	suite.Equal(200, respGit.StatusCode)
	suite.Contains(string(gitBody), "podinfo", "git server did not contain the expected repo")
}

func (suite *ExtOutClusterTestSuite) Test_1_Deploy() {
	// Use Zarf to initialize the cluster
	initArgs := []string{"init", "--confirm"}
	initArgs = append(initArgs, outClusterCredentialArgs...)
	err := exec.CmdWithPrint(zarfBinPath, initArgs...)
	suite.NoError(err, "unable to initialize the k8s server with zarf")
}

func (suite *ExtOutClusterTestSuite) Test_2_DeployGitOps() {
	// Deploy the flux example package
	temp := suite.T().TempDir()
	createPodInfoPackageWithInsecureSources(suite.T(), temp)
	deployArgs := []string{"package", "deploy", filepath.Join(temp, fmt.Sprintf("zarf-package-podinfo-flux-%s.tar.zst", runtime.GOARCH)), "--confirm"}
	err := exec.CmdWithPrint(zarfBinPath, deployArgs...)
	suite.NoError(err, "unable to deploy flux example package")

	err = exec.CmdWithPrint(zarfBinPath, "package", "create", "../../../examples/argocd", "-o", temp, "--skip-sbom")
	suite.NoError(err)

	testValuesPath := filepath.Join(temp, "test-values.yaml")
	err = os.WriteFile(testValuesPath, []byte(gitConfig), 0600)
	suite.NoError(err)

	deployArgs = []string{
		"package", "deploy",
		filepath.Join(temp, fmt.Sprintf("zarf-package-argocd-%s.tar.zst", runtime.GOARCH)),
		"--confirm",
		"--values", testValuesPath,
	}

	err = exec.CmdWithPrint(zarfBinPath, deployArgs...)
	suite.NoError(err)
}

func (suite *ExtOutClusterTestSuite) Test_3_AuthToPrivateHelmChart() {
	baseURL := fmt.Sprintf("http://%s:3000", giteaHost)
	envKey := "HELM_REPOSITORY_CONFIG"

	suite.createHelmChartInGitea(baseURL, giteaUser, commonPassword)
	suite.makeGiteaUserPrivate(baseURL, giteaUser, commonPassword)

	tempDir := suite.T().TempDir()
	repoPath := filepath.Join(tempDir, "repositories.yaml")
	err := os.Setenv(envKey, repoPath)
	suite.NoError(err)
	defer func() {
		suite.NoError(os.Unsetenv(envKey))
	}()

	packagePath := filepath.Join("..", "packages", "external-helm-auth")
	findImageArgs := []string{"dev", "find-images", packagePath, "--skip-cosign"}
	err = exec.CmdWithPrint(zarfBinPath, findImageArgs...)
	suite.Error(err, "Since auth has not been setup, this should fail")

	repoFile := repov1.NewFile()

	chartURL := fmt.Sprintf("%s/api/packages/%s/helm", baseURL, giteaUser)
	entry := &repov1.Entry{
		Name:     "temp_entry",
		Username: giteaUser,
		Password: commonPassword,
		URL:      chartURL,
	}
	repoFile.Add(entry)
	err = utils.WriteYaml(repoPath, repoFile, helpers.ReadWriteUser)
	suite.NoError(err)

	err = exec.CmdWithPrint(zarfBinPath, findImageArgs...)
	suite.NoError(err, "Unable to find images, helm auth likely failed")

	packageCreateArgs := []string{"package", "create", packagePath, fmt.Sprintf("--output=%s", tempDir), "--confirm"}
	err = exec.CmdWithPrint(zarfBinPath, packageCreateArgs...)
	suite.NoError(err, "Unable to create package, helm auth likely failed")
}

func (suite *ExtOutClusterTestSuite) Test_4_SubpathAgentTlsUpdate() {
	updateCredsArgs := []string{"tools", "update-creds", "agent", "--confirm"}

	err := exec.CmdWithPrint(zarfBinPath, updateCredsArgs...)
	suite.NoError(err, "Unable to find images, helm auth likely failed")
}

func (suite *ExtOutClusterTestSuite) Test_5_ReInitialize() {
	// Ensure that Zarf can re-initialize without having to re-enter existing flags for state
	initArgs := []string{"init", "--confirm"}
	err := exec.CmdWithPrint(zarfBinPath, initArgs...)
	suite.NoError(err, "unable to initialize the k8s server with zarf")
}

func (suite *ExtOutClusterTestSuite) createHelmChartInGitea(baseURL string, username string, password string) {
	suite.T().Helper()

	tempDir := suite.T().TempDir()
	podInfoVersion := "6.4.0"
	podinfoChartPath := filepath.Join("..", "..", "..", "examples", "helm-charts", "chart")
	err := exec.CmdWithPrint("helm", "package", podinfoChartPath, "--destination", tempDir)
	podinfoTarballPath := filepath.Join(tempDir, fmt.Sprintf("podinfo-%s.tgz", podInfoVersion))
	suite.NoError(err, "Unable to package chart")

	err = utils.DownloadToFile(testutil.TestContext(suite.T()), fmt.Sprintf("https://stefanprodan.github.io/podinfo/podinfo-%s.tgz", podInfoVersion), podinfoTarballPath)
	suite.NoError(err)
	url := fmt.Sprintf("%s/api/packages/%s/helm/api/charts", baseURL, username)

	file, err := os.Open(podinfoTarballPath)
	suite.NoError(err)
	defer func() {
		suite.NoError(file.Close(), "unable to close file")
	}()

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile("file", podinfoTarballPath)
	suite.NoError(err)
	_, err = io.Copy(part, file)
	suite.NoError(err)
	err = writer.Close()
	suite.NoError(err, "unable to close writer")

	req, err := http.NewRequest("POST", url, body)
	suite.NoError(err)

	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.SetBasicAuth(username, password)

	client := &http.Client{}
	resp, err := client.Do(req)
	suite.NoError(err)
	err = resp.Body.Close()
	suite.NoError(err, "unable to close response body")
}

func (suite *ExtOutClusterTestSuite) makeGiteaUserPrivate(baseURL string, username string, password string) {
	suite.T().Helper()

	url := fmt.Sprintf("%s/api/v1/admin/users/%s", baseURL, username)

	userOption := map[string]interface{}{
		"visibility": "private",
		"login_name": username,
	}

	jsonData, err := json.Marshal(userOption)
	suite.NoError(err)

	req, err := http.NewRequest(http.MethodPatch, url, bytes.NewBuffer(jsonData))
	suite.NoError(err)

	req.Header.Set("Content-Type", "application/json")
	req.SetBasicAuth(username, password)

	client := &http.Client{}
	resp, err := client.Do(req)
	suite.NoError(err)
	defer func() {
		suite.NoError(resp.Body.Close())
	}()
	_, err = io.ReadAll(resp.Body)
	suite.NoError(err)
}

func TestExtOurClusterTestSuite(t *testing.T) {
	suite.Run(t, new(ExtOutClusterTestSuite))
}
