# SPDX-License-Identifier: Apache-2.0
# SPDX-FileCopyrightText: 2021-Present The Zarf Authors

# Detect the system architecture, but allow override via make argument, e.g. "make test-e2e ARCH=arm64"
UNAME_M := $(shell uname -m)
ifeq ($(UNAME_M),x86_64)
	ARCH ?= amd64
else ifneq ($(filter $(UNAME_M),aarch64 arm64),)
	ARCH ?= arm64
else
	ARCH ?= amd64
endif
######################################################################################

# Figure out which Zarf binary we should use based on the operating system we are on
ZARF_BIN := ./build/zarf
GRYPE ?= grype
BUILD_CLI_FOR_SYSTEM := build-cli-linux-amd
ifeq ($(OS),Windows_NT)
	ZARF_BIN := $(addsuffix .exe,$(ZARF_BIN))
	BUILD_CLI_FOR_SYSTEM := build-cli-windows-amd
else
	UNAME_S := $(shell uname -s)
	UNAME_P := $(shell uname -p)
	ifeq ($(UNAME_S),Linux)
		ifneq ($(filter $(UNAME_M),aarch64 arm64),)
			ZARF_BIN := $(addsuffix -arm,$(ZARF_BIN))
			BUILD_CLI_FOR_SYSTEM = build-cli-linux-arm
		endif
	else ifeq ($(UNAME_S),Darwin)
		ZARF_BIN := $(addsuffix -mac,$(ZARF_BIN))
		ifeq ($(UNAME_P),i386)
			ZARF_BIN := $(addsuffix -intel,$(ZARF_BIN))
			BUILD_CLI_FOR_SYSTEM = build-cli-mac-intel
		endif
		ifeq ($(UNAME_P),arm)
			ZARF_BIN := $(addsuffix -apple,$(ZARF_BIN))
			BUILD_CLI_FOR_SYSTEM = build-cli-mac-apple
		endif
	endif
endif

CLI_VERSION ?= $(if $(shell git describe --tags),$(shell git describe --tags),"unset-development-only")
BUILD_ARGS := -s -w -X github.com/zarf-dev/zarf/src/config.CLIVersion=$(CLI_VERSION)
K8S_MODULES_VER=$(subst ., ,$(subst v,,$(shell go list -f '{{.Version}}' -m k8s.io/client-go)))
K8S_MODULES_MAJOR_VER=$(shell echo $$(($(firstword $(K8S_MODULES_VER)) + 1)))
K8S_MODULES_MINOR_VER=$(word 2,$(K8S_MODULES_VER))
K8S_MODULES_PATCH_VER=$(word 3,$(K8S_MODULES_VER))
K9S_VERSION=$(shell go list -f '{{.Version}}' -m github.com/derailed/k9s)
CRANE_VERSION=$(shell go list -f '{{.Version}}' -m github.com/google/go-containerregistry)
SYFT_VERSION=$(shell go list -f '{{.Version}}' -m github.com/anchore/syft)
ARCHIVES_VERSION=$(shell go list -f '{{.Version}}' -m github.com/mholt/archives)
HELM_VERSION=$(shell go list -f '{{.Version}}' -m helm.sh/helm/v4)

BUILD_ARGS += -X k8s.io/component-base/version.gitVersion=v$(K8S_MODULES_MAJOR_VER).$(K8S_MODULES_MINOR_VER).$(K8S_MODULES_PATCH_VER)
BUILD_ARGS += -X github.com/derailed/k9s/cmd.version=$(K9S_VERSION)
BUILD_ARGS += -X github.com/google/go-containerregistry/cmd/crane/cmd.Version=$(CRANE_VERSION)
BUILD_ARGS += -X github.com/zarf-dev/zarf/src/cmd.syftVersion=$(SYFT_VERSION)
BUILD_ARGS += -X github.com/zarf-dev/zarf/src/cmd.archivesVersion=$(ARCHIVES_VERSION)
BUILD_ARGS += -X helm.sh/helm/v4/internal/version.version=${HELM_VERSION}

GIT_SHA := $(if $(shell git rev-parse HEAD),$(shell git rev-parse HEAD),"")
BUILD_DATE := $(shell date -u +'%Y-%m-%dT%H:%M:%SZ')
BUILD_ARGS += -X k8s.io/component-base/version.gitCommit=$(GIT_SHA)
BUILD_ARGS += -X k8s.io/component-base/version.buildDate=$(BUILD_DATE)

.DEFAULT_GOAL := build

.PHONY: help
help: ## Display this help information
	@grep -E '^[a-zA-Z0-9_-]+:.*?## .*$$' $(MAKEFILE_LIST) \
		| sort | awk 'BEGIN {FS = ":.*?## "}; \
		{printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'

clean: ## Clean the build and dist directories
	rm -rf build
	rm -rf dist

destroy: ## Run `zarf destroy` on the current cluster
	$(ZARF_BIN) destroy --confirm --remove-components
	rm -fr build

# Note: the path to the main.go file is not used due to https://github.com/golang/go/issues/51831#issuecomment-1074188363
.PHONY: vendor
vendor: vendor/modules.txt ## Update vendored Go dependencies when module metadata changes

vendor/modules.txt: go.mod go.sum $(shell find src/internal/registryhelpers)
	go mod vendor

.PHONY: build
build: ## Build the Zarf CLI for the machines OS and architecture
	go mod tidy
	$(MAKE) vendor
	$(MAKE) $(BUILD_CLI_FOR_SYSTEM)

build-cli-linux-amd: ## Build the Zarf CLI for Linux on AMD64
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="$(BUILD_ARGS)" -o build/zarf .

build-cli-linux-arm: ## Build the Zarf CLI for Linux on ARM
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -ldflags="$(BUILD_ARGS)" -o build/zarf-arm .

build-cli-mac-intel: ## Build the Zarf CLI for macOS on AMD64
	GOOS=darwin GOARCH=amd64 go build -ldflags="$(BUILD_ARGS)" -o build/zarf-mac-intel .

build-cli-mac-apple: ## Build the Zarf CLI for macOS on ARM
	GOOS=darwin GOARCH=arm64 go build -ldflags="$(BUILD_ARGS)" -o build/zarf-mac-apple .

build-cli-windows-amd: ## Build the Zarf CLI for Windows on AMD64
	GOOS=windows GOARCH=amd64 go build -ldflags="$(BUILD_ARGS)" -o build/zarf.exe . ## Build the Zarf CLI for Windows on AMD64

build-cli-windows-arm: ## Build the Zarf CLI for Windows on ARM
	GOOS=windows GOARCH=arm64 go build -ldflags="$(BUILD_ARGS)" -o build/zarf-arm.exe . ## Build the Zarf CLI for Windows on ARM

build-cli-linux: build-cli-linux-amd build-cli-linux-arm ## Build the Zarf CLI for Linux on AMD64 and ARM

build-cli: build-cli-linux-amd build-cli-linux-arm build-cli-mac-intel build-cli-mac-apple build-cli-windows-amd build-cli-windows-arm ## Build the CLI

docs-and-schema: ## Generate the Zarf Documentation and Schema
	go generate ./src/pkg/schema
	ZARF_CONFIG=hack/empty-config.toml go run main.go internal gen-cli-docs
	cp src/pkg/schema/zarf.schema.json zarf.schema.json
	hack/cots/update-gitea.sh

init-package-with-agent: build build-local-agent-image init-package

# INTERNAL: a shim used to build the agent image only if needed on Windows using the `test` command
init-package-local-agent:
	@test "$(AGENT_IMAGE_TAG)" != "local" || $(MAKE) build-local-agent-image

build-local-agent-image: ## Build the Zarf agent image to be used in a locally built init package
	@ if [ "$(ARCH)" = "amd64" ] && [ ! -s ./build/zarf ]; then $(MAKE) build-cli-linux-amd; fi
	@ if [ "$(ARCH)" = "amd64" ]; then cp build/zarf build/zarf-linux-amd64; fi
	@ if [ "$(ARCH)" = "arm64" ] && [ ! -s ./build/zarf-arm ]; then $(MAKE) build-cli-linux-arm; fi
	@ if [ "$(ARCH)" = "arm64" ]; then cp build/zarf-arm build/zarf-linux-arm64; fi
	docker buildx build --load --platform linux/$(ARCH) --tag ghcr.io/zarf-dev/zarf/agent:local .
	@ if [ "$(ARCH)" = "amd64" ]; then rm build/zarf-linux-amd64; fi
	@ if [ "$(ARCH)" = "arm64" ]; then rm build/zarf-linux-arm64; fi

init-package: ## Create the zarf init package (must `brew install coreutils` on macOS and have `docker` first)
	@test -s $(ZARF_BIN) || $(MAKE)
	$(ZARF_BIN) package create -o build -a $(ARCH) --confirm packages/init/v1alpha1

# INTERNAL: used to build a release version of the init package with a specific agent image
release-init-package:
	$(ZARF_BIN) package create -o build -a $(ARCH) --set AGENT_IMAGE_TAG=$(AGENT_IMAGE_TAG) --confirm packages/init/v1alpha1

# Build-time image defaults for zarf dev template.
INIT_V1BETA1_TEMPLATE_VALUES ?= packages/init/v1beta1/template-values.yaml

.PHONY: template-init-package-v1beta1 init-package-v1beta1 release-init-package-v1beta1
template-init-package-v1beta1: ## Render the v1beta1 init package and publishable component definitions
	@test -s $(ZARF_BIN) || $(MAKE) $(BUILD_CLI_FOR_SYSTEM)
	@case "$(ARCH)" in amd64|arm64) ;; *) echo "v1beta1 init supports amd64 and arm64"; exit 1 ;; esac
	$(ZARF_BIN) dev template packages/init/v1beta1/agent/zarf.tpl.yaml --set-file "$(INIT_V1BETA1_TEMPLATE_VALUES)" \
		$(if $(AGENT_IMAGE_TAG),--set 'agent.image=ghcr.io/zarf-dev/zarf/agent:$(AGENT_IMAGE_TAG)' --set agent.source=registry)
	$(ZARF_BIN) dev template packages/init/v1beta1/git-server/zarf.tpl.yaml --set-file "$(INIT_V1BETA1_TEMPLATE_VALUES)"
	$(ZARF_BIN) dev template packages/init/v1beta1/injector/amd64.tpl.yaml
	$(ZARF_BIN) dev template packages/init/v1beta1/injector/arm64.tpl.yaml
	$(ZARF_BIN) dev template packages/init/v1beta1/k3s/common.tpl.yaml
	$(ZARF_BIN) dev template packages/init/v1beta1/k3s/amd64.tpl.yaml
	$(ZARF_BIN) dev template packages/init/v1beta1/k3s/arm64.tpl.yaml
	$(ZARF_BIN) dev template packages/init/v1beta1/registry/registry-base.tpl.yaml --set-file "$(INIT_V1BETA1_TEMPLATE_VALUES)"
	$(ZARF_BIN) dev template packages/init/v1beta1/registry/seed-registry.tpl.yaml
	$(ZARF_BIN) dev template packages/init/v1beta1/registry/zarf.tpl.yaml
	$(ZARF_BIN) dev template packages/init/v1beta1/zarf.tpl.yaml

init-package-v1beta1: ## Build the local agent and create the v1beta1 init package
	$(MAKE) $(sort $(BUILD_CLI_FOR_SYSTEM) $(if $(filter arm64,$(ARCH)),build-cli-linux-arm,build-cli-linux-amd))
	$(MAKE) build-local-agent-image
	$(MAKE) template-init-package-v1beta1
	$(ZARF_BIN) package create packages/init/v1beta1 -o build/v1beta1-init -a $(ARCH) --features=v1beta1=true

release-init-package-v1beta1: ## Create the v1beta1 init package with a released agent image
	@test -n "$(AGENT_IMAGE_TAG)" || { echo "Set AGENT_IMAGE_TAG to the released agent tag"; exit 1; }
	$(MAKE) template-init-package-v1beta1
	$(ZARF_BIN) package create packages/init/v1beta1 -o build/v1beta1-init -a $(ARCH) --features=v1beta1=true

## Build the Zarf CLI for all platforms aligned with the release process
## skipping validation here to allow for building with a dirty git state (IE development)
goreleaser-build:
	GORELEASER_CURRENT_TAG="$(CLI_VERSION)" \
	K8S_MODULES_VER="$(K8S_MODULES_VER)" \
	K8S_MODULES_MAJOR_VER="$(K8S_MODULES_MAJOR_VER)" \
	K8S_MODULES_MINOR_VER="$(K8S_MODULES_MINOR_VER)" \
	K8S_MODULES_PATCH_VER="$(K8S_MODULES_PATCH_VER)" \
	K9S_VERSION="$(K9S_VERSION)" \
	CRANE_VERSION="$(CRANE_VERSION)" \
	SYFT_VERSION="$(SYFT_VERSION)" \
	ARCHIVES_VERSION="$(ARCHIVES_VERSION)" \
	HELM_VERSION="$(HELM_VERSION)" \
	goreleaser build --clean --skip=validate

# INTERNAL: used to publish the init package
publish-init-package:
	$(ZARF_BIN) package publish build/zarf-init-$(ARCH)-$(CLI_VERSION).tar.zst oci://$(REPOSITORY_URL)
	$(ZARF_BIN) package publish packages/init/v1alpha1 oci://$(REPOSITORY_URL)

publish-init-package-v1beta1: ## Publish the built v1beta1 init package to an OCI registry
	$(ZARF_BIN) package publish "build/v1beta1-init/zarf-init-$(ARCH)-$(CLI_VERSION).tar.zst" "oci://$(REPOSITORY_URL)"

publish-init-components-v1beta1: template-init-package-v1beta1 ## Render and publish the v1beta1 init component configs to an OCI registry
	$(ZARF_BIN) component publish packages/init/v1beta1/agent/zarf.gen.yaml "oci://$(REPOSITORY_URL)" --features=v1beta1=true --keyless --confirm
	$(ZARF_BIN) component publish packages/init/v1beta1/git-server/zarf.gen.yaml "oci://$(REPOSITORY_URL)" --features=v1beta1=true --keyless --confirm
	$(ZARF_BIN) component publish packages/init/v1beta1/injector/amd64.gen.yaml "oci://$(REPOSITORY_URL)" --features=v1beta1=true --keyless --confirm
	$(ZARF_BIN) component publish packages/init/v1beta1/injector/arm64.gen.yaml "oci://$(REPOSITORY_URL)" --features=v1beta1=true --keyless --confirm
	$(ZARF_BIN) component publish packages/init/v1beta1/k3s/amd64.gen.yaml "oci://$(REPOSITORY_URL)" --features=v1beta1=true --keyless --confirm
	$(ZARF_BIN) component publish packages/init/v1beta1/k3s/arm64.gen.yaml "oci://$(REPOSITORY_URL)" --features=v1beta1=true --keyless --confirm
	$(ZARF_BIN) component publish packages/init/v1beta1/registry/registry-base.gen.yaml "oci://$(REPOSITORY_URL)" --features=v1beta1=true --keyless --confirm
	$(ZARF_BIN) component publish packages/init/v1beta1/registry/seed-registry.gen.yaml "oci://$(REPOSITORY_URL)" --features=v1beta1=true --keyless --confirm
	$(ZARF_BIN) component publish packages/init/v1beta1/registry/zarf.gen.yaml "oci://$(REPOSITORY_URL)" --features=v1beta1=true --keyless --confirm

build-examples: ## Build all of the example packages
	@test -s $(ZARF_BIN) || $(MAKE)

	@test -s ./build/zarf-package-dos-games-$(ARCH)-1.3.0.tar.zst || $(ZARF_BIN) package create examples/dos-games -o build -a $(ARCH)

	@test -s ./build/zarf-package-manifests-$(ARCH)-0.0.1.tar.zst || $(ZARF_BIN) package create examples/manifests -o build -a $(ARCH)

	@test -s ./build/zarf-package-component-actions-$(ARCH).tar.zst || $(ZARF_BIN) package create examples/component-actions -o build -a $(ARCH)

	@test -s ./build/zarf-package-kiwix-$(ARCH)-3.5.0.tar || $(ZARF_BIN) package create examples/kiwix -o build -a $(ARCH)

	@test -s ./build/zarf-package-git-data-$(ARCH)-0.0.1.tar.zst || $(ZARF_BIN) package create examples/git-data -o build -a $(ARCH)

	@test -s ./build/zarf-package-helm-charts-$(ARCH)-0.0.1.tar.zst || $(ZARF_BIN) package create examples/helm-charts -o build -a $(ARCH)

	@test -s ./build/zarf-package-podinfo-flux-$(ARCH).tar.zst || $(ZARF_BIN) package create examples/podinfo-flux -o build -a $(ARCH)

	@test -s ./build/zarf-package-argocd-$(ARCH).tar.zst || $(ZARF_BIN) package create examples/argocd -o build -a $(ARCH)

	@test -s ./build/zarf-package-values-templating-$(ARCH).tar.zst || $(ZARF_BIN) package create examples/values-templating -o build -a $(ARCH)

## NOTE: Requires an existing cluster or the env var APPLIANCE_MODE=true
.PHONY: test-e2e
test-e2e: test-e2e-without-cluster test-e2e-with-cluster  ## Run all of the core Zarf CLI E2E tests (builds any deps that aren't present)

.PHONY: test-e2e-with-cluster
test-e2e-with-cluster: ## Run all of the core Zarf CLI E2E tests that DO require a cluster
	@test -s ./build/zarf-init-$(ARCH)-$(CLI_VERSION).tar.zst || $(MAKE) init-package
	@test -s ./build/v1beta1-init/zarf-init-$(ARCH)-$(CLI_VERSION).tar.zst || $(MAKE) init-package-v1beta1
	cd src/test/e2e && go test ./main_test.go ./[2-9]*.go -failfast -v -timeout 35m

.PHONY: test-e2e-without-cluster
test-e2e-without-cluster: ## Run all of the core Zarf CLI E2E tests  that DO NOT require a cluster
	@test -s ./build/zarf-init-$(ARCH)-$(CLI_VERSION).tar.zst || $(MAKE) init-package
	cd src/test/e2e && go test ./main_test.go ./[01]* -failfast -v -timeout 35m

## NOTE: Requires an existing cluster
.PHONY: test-external
test-external: ## Run the Zarf CLI E2E tests for an external registry and cluster
	@test -s $(ZARF_BIN) || $(MAKE)
	@test -s ./build/zarf-init-$(ARCH)-$(CLI_VERSION).tar.zst || $(MAKE) init-package
	cd src/test/external && go test -failfast -v -timeout 30m

.PHONY: test-external-out-cluster
test-external-out-cluster: ## Run only the external out-of-cluster registry tests (registry on port 5001)
	@test -s $(ZARF_BIN) || $(MAKE)
	@test -s ./build/zarf-init-$(ARCH)-$(CLI_VERSION).tar.zst || $(MAKE) init-package
	cd src/test/external && go test -failfast -v -timeout 30m -run TestExtOurClusterTestSuite

.PHONY: test-proxy
test-proxy:
	@test -s $(ZARF_BIN) || $(MAKE)
	@test -s ./build/zarf-init-$(ARCH)-$(CLI_VERSION).tar.zst || $(MAKE) init-package
	cd src/test/proxy && go test -failfast -v -timeout 30m

## NOTE: Requires an existing cluster and
.PHONY: test-upgrade
test-upgrade: ## Run the Zarf CLI E2E tests for an external registry and cluster
	@test -s $(ZARF_BIN) || $(MAKE)
	[ -n "$(shell zarf version)" ] || (echo "Zarf must be installed prior to the upgrade test" && exit 1)
	[ -n "$(shell $(ZARF_BIN) package list 2>&1 | grep test-upgrade-package)" ] || (echo "Zarf must be initialized and have the 6.3.3 upgrade-test package installed prior to the upgrade test" && exit 1)
	@test -s "zarf-package-test-upgrade-package-amd64-6.3.4.tar.zst" || zarf package create src/test/upgrade/ --set PODINFO_VERSION=6.3.4 --confirm
	cd src/test/upgrade && go test -failfast -v -timeout 30m

.PHONY: test-unit
test-unit: ## Run unit tests
	CGO_ENABLED=1 go test -failfast -v -race -coverprofile=coverage.out -covermode=atomic -coverpkg="./src/..." $$(CGO_ENABLED=1 go list ./... | grep -v '^github.com/zarf-dev/zarf/src/test')

.PHONY: test-unit-quick
test-unit-quick: ## Run unit tests without the race detector or coverage
	go test -failfast -v $$(go list ./... | grep -v '^github.com/zarf-dev/zarf/src/test')

# INTERNAL: used to test that a dev has ran `make docs-and-schema` in their PR
test-docs-and-schema:
	$(MAKE) docs-and-schema
	hack/check-zarf-docs-and-schema.sh

scan-govulncheck: ## Scan source for vulnerabilities with reachable code paths using govulncheck (version pinned via go.mod tool directive)
	@test -d ./build || mkdir ./build
	go tool govulncheck -format sarif ./... > build/govulncheck.sarif

scan-grype: build ## Scan the Zarf binary for CVEs using grype + VEX suppression (must `brew install grype` first); fails on High+
	@test -d ./build || mkdir ./build
	$(GRYPE) file:$(ZARF_BIN) --config .grype.yaml --fail-on high \
		-o json=build/grype.json \
		-o sarif=build/grype.sarif \
		-o template=build/grype-summary.md --template hack/grype-summary.tmpl

vex-lint: ## Check for orphaned VEX statements in .vex/zarf.cli.openvex.json (requires: run scan-grype first)
	@test -f build/grype.json || (echo "ERROR: build/grype.json not found — run 'make scan-grype' first" && exit 1)
	hack/check-vex-orphans.sh

lint-go: ## Run golang-ci-lint to lint the go code (must `brew install golangci-lint` first)
	golangci-lint run

.PHONY: build-site
build-site: ## Install locked dependencies and build versioned documentation (requires Node.js)
	npm --prefix site ci
	npm --prefix site run build:versions

# Link checks rebuild the versioned site and use lychee 0.24.2.
LYCHEE ?= lychee
LYCHEE_FLAGS ?=
LYCHEE_FORMAT ?= markdown
TEST_EXTERNAL_URLS ?= false
LINK_REPORT_EXT = $(if $(filter markdown,$(LYCHEE_FORMAT)),md,$(LYCHEE_FORMAT))
LINK_SITE_URL = $(shell node -p 'require("node:url").pathToFileURL(process.cwd() + "/site/dist/").href')
LINK_CHECK_ARGS = $(LYCHEE_FLAGS) --config .lychee/common.toml --format $(LYCHEE_FORMAT) \
	--root-dir "$(CURDIR)/site/dist" \
	--remap '^https://docs\.zarf\.dev/ $(LINK_SITE_URL)' \
	--remap '^https://github\.com/defenseunicorns/zarf/ https://github.com/zarf-dev/zarf/'

.PHONY: test-links test-site-links test-md-links _link-test-inputs
test-links: ## Rebuild and check site and Markdown links; add TEST_EXTERNAL_URLS=true for HTTP checks
	$(MAKE) --keep-going test-site-links test-md-links

test-site-links: _link-test-inputs ## Rebuild and check site links; add TEST_EXTERNAL_URLS=true for HTTP checks
	$(MAKE) --keep-going _test-site-local $(if $(filter true,$(TEST_EXTERNAL_URLS)),_test-site-external _test-site-auth)

test-md-links: _link-test-inputs ## Rebuild and check Markdown links; add TEST_EXTERNAL_URLS=true for HTTP checks
	git ls-files -- ':(icase,glob)**/*.md' ':(exclude)vendor/**' ':(exclude)adr/**' ':(exclude)site/src/content/docs/**' > .lychee/results/markdown-inputs.txt
	test -s .lychee/results/markdown-inputs.txt
	$(MAKE) --keep-going _test-md-local _test-md-docs $(if $(filter true,$(TEST_EXTERNAL_URLS)),_test-md-external _test-md-auth)

_link-test-inputs: build-site
	@command -v $(LYCHEE) >/dev/null
	@test -s site/dist/index.html
	@mkdir -p .lychee/results

# Keep going through every phase so reports survive failures; make still fails.
.PHONY: _test-site-local _test-site-external _test-site-auth
_test-site-local _test-site-external _test-site-auth: SHELL := /bin/bash
_test-site-local:
	@echo "Checking site files and anchors..."
	@set -o pipefail; $(LYCHEE) $(LINK_CHECK_ARGS) --config .lychee/site.toml \
		--offline --include-fragments=anchor-only \
		-- 'site/dist/**/*.html' | tee .lychee/results/site-local.$(LINK_REPORT_EXT)

_test-site-external:
	@echo "Checking external site URLs (uncached requests may take several minutes)..."
	@set -o pipefail; $(LYCHEE) $(LINK_CHECK_ARGS) --config .lychee/external.toml \
		-- 'site/dist/**/*.html' | tee .lychee/results/site-external.$(LINK_REPORT_EXT)

_test-site-auth:
	@echo "Checking authentication-protected site URLs..."
	@set -o pipefail; $(LYCHEE) $(LINK_CHECK_ARGS) --config .lychee/external.toml --config .lychee/auth.toml \
		-- 'site/dist/**/*.html' | tee .lychee/results/site-auth.$(LINK_REPORT_EXT)

.PHONY: _test-md-local _test-md-docs _test-md-external _test-md-auth
_test-md-local _test-md-docs _test-md-external _test-md-auth: SHELL := /bin/bash
_test-md-local:
	@echo "Checking repository Markdown files and anchors..."
	@set -o pipefail; $(LYCHEE) $(LINK_CHECK_ARGS) --config .lychee/markdown.toml \
		--offline --include-fragments=anchor-only --exclude '^file://.*/site/dist(?:/|$$)' \
		--files-from .lychee/results/markdown-inputs.txt | tee .lychee/results/markdown-local.$(LINK_REPORT_EXT)

_test-md-docs:
	@echo "Checking Markdown links into the built documentation..."
	@set -o pipefail; $(LYCHEE) $(LINK_CHECK_ARGS) --config .lychee/site.toml \
		--offline --include-fragments=anchor-only --include '^file://.*/site/dist(?:/|$$)' --exclude '.*' \
		--files-from .lychee/results/markdown-inputs.txt | tee .lychee/results/markdown-site-local.$(LINK_REPORT_EXT)

_test-md-external:
	@echo "Checking external Markdown URLs (uncached requests may take several minutes)..."
	@set -o pipefail; $(LYCHEE) $(LINK_CHECK_ARGS) --config .lychee/external.toml \
		--files-from .lychee/results/markdown-inputs.txt | tee .lychee/results/markdown-external.$(LINK_REPORT_EXT)

_test-md-auth:
	@echo "Checking authentication-protected Markdown URLs..."
	@set -o pipefail; $(LYCHEE) $(LINK_CHECK_ARGS) --config .lychee/external.toml --config .lychee/auth.toml \
		--files-from .lychee/results/markdown-inputs.txt | tee .lychee/results/markdown-auth.$(LINK_REPORT_EXT)
