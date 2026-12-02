# Building

## Toolchain

- Go 1.27.3 (see `go.mod`)
- Docker (or a compatible runtime) to build the image
- Helm 3 and `helm-docs` to lint and regenerate the chart README
- `shellcheck` and `hadolint` for the script and Dockerfile checks

## Build the binaries

```bash
make build        # builds sriovdp and sriovdpchecker under build/
```

## Run the tests and linters

```bash
make test
make lint         # golangci-lint v2.15.0, installed into ./bin on first use
helm lint charts/sriov-network-device-plugin
```

## Run upstream's CI checks locally

The workflows in `.github/workflows` come from upstream and are not maintained
for this branch; if GitHub Actions runs them, their results are not checked.
These are the local equivalents of the jobs in upstream's
`.github/workflows/build-test-lint.yml`. Upstream's CI installs the `hwdata`
package (the PCI ID database) before running the tests. The coverage upload
and the SR-IOV operator e2e job need upstream's CI infrastructure and are not
reproduced here.

```bash
# Build, unit tests and lint
make build
make test-race
make lint

# go.mod and go.sum are tidy, and every module can be vendored
go mod tidy && git diff --exit-code -- go.mod go.sum
go mod vendor && rm -rf vendor

# Shell scripts and Dockerfile
git ls-files '*.sh' | xargs shellcheck -e SC3037
hadolint --ignore DL3018 images/Dockerfile
```

## Check the Helm chart and license headers

Upstream's CI does not run these. Run them after changing the chart or adding a
file that needs an SPDX header.

```bash
helm lint charts/sriov-network-device-plugin
helm template t charts/sriov-network-device-plugin \
  --set global.imageRepositoryPrefix=registry.example.com/sdn --set image.tag=v1 \
  --set testHook.enable=true > /dev/null
go install github.com/norwoodj/helm-docs/cmd/helm-docs@v1.14.2
"$(go env GOPATH)/bin/helm-docs" -c charts/sriov-network-device-plugin
git diff --exit-code -- charts/sriov-network-device-plugin
go install github.com/apache/skywalking-eyes/cmd/license-eye@v0.9.0
"$(go env GOPATH)/bin/license-eye" header check
```

## Build the container image

The runtime image is based on the public `nvcr.io/nvidia/distroless/go` image,
which has no shell. It runs `sriovdp` directly and is meant for the Helm chart;
the manifests in `deployments/` expect upstream's Alpine-based image and
`images/entrypoint.sh`. Supply your own registry and tag explicitly; there is
no default registry or tag.

```bash
make image TAG=<your-registry>/sriov-dp:<tag>
```

To deploy the image you built with the chart, set `image.repository` and
`image.tag`. The chart ships no default tag, so rendering fails until you
supply one. If `image.repository` does not start with a registry host, also
set `global.imageRepositoryPrefix`. To pin the image by digest instead, set
`useImageDigest` and `image.sha256`.

Hardware tests (real SR-IOV NICs, kernel modules such as `vfio-pci`) are not
part of the unit-test suite and need a host with the relevant devices.
