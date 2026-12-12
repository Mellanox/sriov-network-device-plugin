#
# Credit:
#   This makefile was adapted from: https://github.com/vincentbernat/hellogopher/blob/feature/glide/Makefile
#
# Go environment
export GOPATH?=$(shell go env GOPATH)
BINDIR=$(CURDIR)/bin
# Build info
BINARY_NAME=sriovdp
BINARY_NAME_CHECKER=sriovdpchecker
BUILDDIR=$(CURDIR)/build
PKGS = $(or $(PKG),$(shell go list ./... | grep -v ".*/mocks"))
# Test artifacts and settings
TIMEOUT = 15
COVERAGE_DIR = $(CURDIR)/test/coverage
COVERAGE_MODE = atomic
COVERAGE_PROFILE = $(COVERAGE_DIR)/cover.out
# Docker image
DOCKERFILE?=$(CURDIR)/images/Dockerfile
TAG?=ghcr.io/k8snetworkplumbingwg/sriov-network-device-plugin
# Image and chart for `make helm`
IMAGE_REGISTRY ?= localhost
# With BUILD=1, a comma-separated platform list builds a multi-platform image with buildx.
PLATFORMS ?=
# Computed once per make run so the image build and the packaged chart agree.
ifeq ($(origin IMAGE_TAG),undefined)
IMAGE_TAG := $(shell git rev-parse --short=8 HEAD)
endif
CHART := charts/sriov-network-device-plugin
CHART_IMAGE := $(IMAGE_REGISTRY)/$(shell awk '/^  repository:/ {print $$2; exit}' $(CHART)/values.yaml):$(IMAGE_TAG)
# Output directory for the chart packaged by `make helm`.
HELM_OUTPUT_DIR ?= build/helm
# Staging directory, unique per make process so concurrent packaging runs do not share it.
HELM_STAGE_DIR := build/helm-stage-$(shell echo $$PPID)
# Docker arguments - To pass proxy for Docker invoke it as 'make image HTTP_POXY=http://192.168.0.1:8080'
DOCKERARGS=
ifdef HTTP_PROXY
	DOCKERARGS += --build-arg http_proxy=$(HTTP_PROXY)
endif
ifdef HTTPS_PROXY
	DOCKERARGS += --build-arg https_proxy=$(HTTPS_PROXY)
endif

GO_BUILD_OPTS ?=
GO_LDFLAGS ?=
GO_FLAGS ?=
GO_TAGS ?=-tags no_openssl

ifdef STATIC
	GO_BUILD_OPTS+= CGO_ENABLED=0
	GO_LDFLAGS+= -extldflags \"-static\"
	GO_FLAGS+= -a
endif

V = 0
Q = $(if $(filter 1,$V),,@)

.PHONY: all
all: lint build test

.PHONY: create-dirs
create-dirs: $(BINDIR) $(BUILDDIR) $(COVERAGE_DIR)

$(BINDIR) $(BUILDDIR) $(COVERAGE_DIR): ; $(info Creating directory $@...)
	$Q mkdir -p $@

.PHONY: build
build: | $(BUILDDIR) ; $(info Building $(BINARY_NAME) $(BINARY_NAME_CHECKER)...) @ ## Build SR-IOV Network device plugin
	$Q cd $(CURDIR)/cmd/$(BINARY_NAME) && $(GO_BUILD_OPTS) go build -ldflags '$(GO_LDFLAGS)' $(GO_FLAGS) -o $(BUILDDIR)/$(BINARY_NAME) $(GO_TAGS) -v
	$Q cd $(CURDIR)/cmd/$(BINARY_NAME_CHECKER) && $(GO_BUILD_OPTS) go build -ldflags '$(GO_LDFLAGS)' $(GO_FLAGS) -o $(BUILDDIR)/$(BINARY_NAME_CHECKER) $(GO_TAGS) -v
	$(info Done!)

GOLANGCI_LINT = $(BINDIR)/golangci-lint
GOLANGCI_LINT_VERSION ?= v2.15.0
$(GOLANGCI_LINT): | $(BINDIR) ; $(info  installing golangci-lint...)
	$Q[ -f $(GOLANGCI_LINT) ] || { \
	set -e ;\
	curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/HEAD/install.sh | sh -s -- -b $(shell dirname $(GOLANGCI_LINT)) $(GOLANGCI_LINT_VERSION) ;\
	}

MOCKERY = $(BINDIR)/mockery
$(MOCKERY): | $(BINDIR) ; $(info  installing mockery...)
	$(call go-install-tool,$(MOCKERY),github.com/vektra/mockery/v2@latest)

YQ = $(BINDIR)/yq
YQ_VERSION ?= v4.54.3
$(YQ): | $(BINDIR) ; $(info  installing yq...)
	$(call go-install-tool,$(YQ),github.com/mikefarah/yq/v4@$(YQ_VERSION))

TEST_TARGETS := test-default test-verbose test-race
.PHONY: $(TEST_TARGETS) test
test-verbose: ARGS=-v            ## Run tests in verbose mode with coverage reporting
test-race:    ARGS=-race         ## Run tests with race detector
$(TEST_TARGETS): NAME=$(MAKECMDGOALS:test-%=%)
$(TEST_TARGETS): test
test: ; $(info  running $(NAME:%=% )tests...) @ ## Run tests
	$Q go test -timeout $(TIMEOUT)s $(ARGS) $(PKGS)

.PHONY: test-coverage
test-coverage: | $(COVERAGE_DIR) ; $(info  Running coverage tests...) @ ## Run coverage tests
	$Q go test -timeout 30s -cover -covermode=$(COVERAGE_MODE) -coverprofile=$(COVERAGE_PROFILE) $(PKGS)

.PHONY: lint
lint: $(GOLANGCI_LINT) ; $(info  Running golangci-lint linter...) @ ## Run golangci-lint linter
	$Q $(GOLANGCI_LINT) run

.PHONY: lint-fix
lint-fix: $(GOLANGCI_LINT) ; $(info  Running golangci-lint linter with --fix...) @ ## Run golangci-lint linter with --fix to fix lint issues
	$Q $(GOLANGCI_LINT) run --fix

.PHONY: deps-update
deps-update: ; $(info  Updating dependencies...) @ ## Update dependencies
	$Q go mod tidy

.PHONY: image
image: ; $(info Building Docker image...) @ ## Build SR-IOV Network device plugin docker image
	$Q docker build -t $(TAG) -f $(DOCKERFILE)  $(CURDIR) $(DOCKERARGS)

.PHONY: helm
# Package the chart with global.imageRepositoryPrefix=$(IMAGE_REGISTRY),
# image.tag=$(IMAGE_TAG) and no image digest as defaults. The image is not
# built unless BUILD=1 is set, and it is never pushed. With BUILD=1, PLATFORMS
# (e.g. linux/amd64,linux/arm64) builds a multi-platform image with buildx
# instead of a host-architecture one. The chart in the source tree is not
# modified.
helm: | $(YQ) ; @ ## Package the Helm chart for IMAGE_REGISTRY/IMAGE_TAG (BUILD=1 also builds the image)
ifeq ($(BUILD),1)
ifeq ($(PLATFORMS),)
	$Q $(MAKE) image TAG=$(CHART_IMAGE)
else
	@docker info -f '{{ .DriverStatus }}' | grep -q io.containerd.snapshotter \
		|| { echo "PLATFORMS=$(PLATFORMS) needs Docker's containerd image store to load a multi-platform image; enable it and retry"; exit 1; }
	$Q docker buildx build --platform $(PLATFORMS) --load -t $(CHART_IMAGE) -f $(DOCKERFILE) $(CURDIR) $(DOCKERARGS)
endif
endif
	@rm -rf $(HELM_STAGE_DIR) && mkdir -p $(HELM_STAGE_DIR) $(HELM_OUTPUT_DIR)
	cp -R $(CHART) $(HELM_STAGE_DIR)/
	IMAGE_REGISTRY='$(IMAGE_REGISTRY)' IMAGE_TAG='$(IMAGE_TAG)' $(YQ) -i \
		'.global.imageRepositoryPrefix = strenv(IMAGE_REGISTRY) | .image.tag = strenv(IMAGE_TAG) | .image.tag style="double" | .image.sha256 = "" | .useImageDigest = false' \
		$(HELM_STAGE_DIR)/$(notdir $(CHART))/values.yaml
	@helm template $(HELM_STAGE_DIR)/$(notdir $(CHART)) \
		| grep -qE 'image: "?$(CHART_IMAGE)"?$$' \
		|| { echo "packaged chart does not use $(CHART_IMAGE)"; exit 1; }
	helm package $(HELM_STAGE_DIR)/$(notdir $(CHART)) -d $(HELM_OUTPUT_DIR)
	@rm -rf $(HELM_STAGE_DIR)
	@echo "Chart uses image $(CHART_IMAGE)"

.PHONY: clean
clean: ; $(info  Cleaning...) @ ## Cleanup everything
	@go clean --modcache --cache --testcache
	@rm -rf $(BUILDDIR)
	@rm -rf $(BINDIR)
	@rm -rf test/

.PHONY: generate-mocks
generate-mocks: | $(MOCKERY) ; $(info generating mocks...) @ ## Generate mocks
	$Q $(MOCKERY) --name=".*" --dir=pkg/types --output=pkg/types/mocks --recursive=false --log-level=debug
	$Q $(MOCKERY) --name=".*" --dir=pkg/utils --output=pkg/utils/mocks --recursive=false --log-level=debug
	$Q $(MOCKERY) --name=".*" --dir=pkg/cdi --output=pkg/cdi/mocks --recursive=false --log-level=debug

.PHONY: help
help: ; @ ## Display this help message
	@grep -E '^[ a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-15s\033[0m %s\n", $$1, $$2}'


# go-install-tool will 'go install' any package $2 and install it to $1.
define go-install-tool
$Q[ -f $(1) ] || { \
set -e ;\
echo "Downloading $(2)" ;\
GOBIN=$(BINDIR) go install $(2) ;\
}
endef
