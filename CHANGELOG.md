# Changelog

This changelog records the **delta of this snapshot against upstream**, not the
upstream project's own history.

- Upstream: https://github.com/k8snetworkplumbingwg/sriov-network-device-plugin
- Baseline: upstream `master` at commit `d9b3819fcfaa15d40b9cdfdc4ee0888d956c17a1`
(2025-12-16, "Merge pull request #686 from
k8snetworkplumbingwg/dependabot/github_actions/actions/upload-artifact-6").

Small fixes and internal refactoring are omitted. The Helm chart keeps its own
per-release notes in [charts/sriov-network-device-plugin/CHANGELOG.md](charts/sriov-network-device-plugin/CHANGELOG.md).

## Major Downstream Changes

- Add a top-level `skipTopology` option to the resource config, which overrides `excludeTopology`
on every resource, so one setting controls whether any pool advertises `TopologyInfo`.
- Add `sriovdpchecker`, a liveness-probe binary that checks each configured
resource's Unix socket exists and accepts connections. It skips a resource that
cannot have devices on the node: none of its `pfNames` is a local SR-IOV PF, or
no bound PCI device matches its `vendors`, `devices` and `drivers`. When a
resource has no `resourcePrefix`, run it with the same `-resource-prefix` as
`sriovdp`. `make build` and `images/Dockerfile` build and install it.
- The container image is based on `nvcr.io/nvidia/distroless/go`. It has no
shell and runs `sriovdp` directly, so it works with the Helm chart but not with
the manifests in `deployments/`.
- IOMMUFD support: a device bound to `vfio-pci` also gets its VFIO
cdev node (`/dev/vfio/devices/vfioN`) in the container, reported as
`cdev-mount` in the device's `vfio` info.
- A `vfio-pci` device is not advertised when another device in its IOMMU group
is bound to a VFIO driver, or when its group cannot be checked, because the
group's `/dev/vfio/<group>` node gives access to every device in the group.
`sriovdp` logs an error for each device it skips.
- Add the Helm chart, `charts/sriov-network-device-plugin`, which
deploys the plugin as a DaemonSet.
