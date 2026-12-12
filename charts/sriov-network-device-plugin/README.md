# sriov-device-plugin

-----------------------

![Version: 1.2.0-pr](https://img.shields.io/badge/Version-1.2.0--pr-informational?style=flat-square) ![Type: application](https://img.shields.io/badge/Type-application-informational?style=flat-square) ![AppVersion: 2026-12.commitID](https://img.shields.io/badge/AppVersion-2026--12.commitID-informational?style=flat-square)

**Homepage:** <https://github.com/Mellanox/sriov-network-device-plugin/tree/nais>

## Maintainers

| Name | Email | Url |
| ---- | ------ | --- |
| NVIDIA SDN Team |  | <https://github.com/Mellanox/sriov-network-device-plugin/tree/nais> |

## Source Code

* <https://github.com/Mellanox/sriov-network-device-plugin/tree/nais>

The SR-IOV network device plugin is Kubernetes device plugin for discovering and
advertising SR-IOV virtual functions (VFs) available on a Kubernetes host.

Some of the features of this plugin are:

```text
- Handles SR-IOV capable/not-capable devices (NICs and Accelerators alike)
- Supports devices with both Kernel and userspace (UIO and VFIO) drivers
- Allows resource grouping using "Selector"
- User configurable resourceName
- Detects Kubelet restarts and auto-re-register
- Detects Link status (for Linux network devices) and updates associated VFs health accordingly
- Extensible to support new device types with minimal effort if not already supported
- Works within virtual deployments of Kubernetes that do not have virtualized-iommu support (VFIO No-IOMMU support)
```

For more information see: https://github.com/Mellanox/sriov-network-device-plugin/tree/nais

Installation
-----------------------

Clone the `nais` branch of this repository and edit `charts/sriov-network-device-plugin/values.yaml` per
deployment requirements, then install the chart. You must supply the image registry,
repository and tag for an image you have built (see [BUILD.md](https://github.com/Mellanox/sriov-network-device-plugin/blob/nais/BUILD.md)).

```text
git clone -b nais https://github.com/Mellanox/sriov-network-device-plugin.git
cd sriov-network-device-plugin/charts/sriov-network-device-plugin
# modify values.yaml per deployment requirements
helm install sriov-device-plugin . -f values.yaml
```

Upgrading
-----------------------

To move the chart to a particular version follow steps in installation
section above and instead of running 'helm install' run 'helm upgrade'.

```text
helm upgrade sriov-device-plugin . -f values.yaml
```

To update a value for a chart that is already installed, update values.yaml
with required changes and then run

```text
helm upgrade sriov-device-plugin . -f values.yaml
```

PCI Device Configuration
-----------------------

The chart supports two methods for providing PCI device configuration:

### Method 1: Inline Configuration (Recommended)

Set `pciInfoInConfigMap: true` and define the `pciConfig` parameter directly in your values file:

```yaml
pciInfoInConfigMap: true
pciConfig:
  resourceList:
    - resourceName: "ib_pf"
      resourcePrefix: "nvidia.com"
      selectors:
        vendors: ["15b3"]
        devices: ["1021"]
        drivers: ["vfio-pci"]
```

This method is recommended for most deployments as it keeps all configuration in a single values file.

### Method 2: Host Path Configuration

Set `pciInfoInConfigMap: false` (default) and the plugin will read configuration from `/etc/pcidp/config.json` on the host.

Rollout Test Hook
-----------------------

With `testHook.enable: true`, the chart adds a `helm test` Job that checks the
`sriov-device-plugin` DaemonSet rollout. The test passes once at least
`testHook.dsExpectedThreshold` percent of the desired pods are up to date and
ready, and fails after `testHook.retryCount` checks, 10 seconds apart.

The Job's image must provide Python and the kubernetes Python client.
`images/Dockerfile.hook` builds one on the NVIDIA distroless Python image.
Build it from the repository root and push it to your registry:

```text
docker build -f images/Dockerfile.hook -t <registry>/sriov-network-device-plugin-hooks:0.0.1 .
docker push <registry>/sriov-network-device-plugin-hooks:0.0.1
```

Then enable the hook in your values file and run the test after installing or
upgrading:

```yaml
testHook:
  enable: true
  image: <registry>/sriov-network-device-plugin-hooks:0.0.1
```

```text
helm test sriov-device-plugin
```

The Job pulls its image with the same `imagePullSecretName` as the DaemonSet.

-------

## Values

<table>
	<thead>
		<th>Key</th>
		<th>Type</th>
		<th>Default</th>
		<th>Description</th>
	</thead>
	<tbody>
		<tr>
			<td>affinity</td>
			<td>object</td>
			<td><pre lang="json">
{
  "nodeAffinity": {
    "requiredDuringSchedulingIgnoredDuringExecution": {
      "nodeSelectorTerms": [
        {
          "matchExpressions": [
            {
              "key": "kubernetes.io/os",
              "operator": "In",
              "values": [
                "linux"
              ]
            }
          ]
        }
      ]
    }
  }
}
</pre>
</td>
			<td>set the affinity to select the nodes on which to run the device plugin pods on</td>
		</tr>
		<tr>
			<td>disableLivenessProbe</td>
			<td>bool</td>
			<td><pre lang="json">
false
</pre>
</td>
			<td>whether to disable the liveness probe</td>
		</tr>
		<tr>
			<td>dockerConfigSecret.auth</td>
			<td>string</td>
			<td><pre lang="">
""
</pre>
</td>
			<td>base64 encoded username:password credentials to pull all the device plugin pod's container images</td>
		</tr>
		<tr>
			<td>dockerConfigSecret.create</td>
			<td>bool</td>
			<td><pre lang="json">
false
</pre>
</td>
			<td>creates a k8s dockerconfigjson secret using the registry and auth information</td>
		</tr>
		<tr>
			<td>dockerConfigSecret.registry</td>
			<td>string</td>
			<td><pre lang="json">
""
</pre>
</td>
			<td>name of the container registry hosting the images</td>
		</tr>
		<tr>
			<td>global.imageRepositoryPrefix</td>
			<td>string</td>
			<td><pre lang="json">
""
</pre>
</td>
			<td>registry/project prepended to image.repository when it does not include a registry host</td>
		</tr>
		<tr>
			<td>image</td>
			<td>object</td>
			<td><pre lang="json">
{
  "repository": "sriov-dp",
  "sha256": "",
  "tag": ""
}
</pre>
</td>
			<td>sriov-device-plugin container image</td>
		</tr>
		<tr>
			<td>imagePullSecretName</td>
			<td>string</td>
			<td><pre lang="json">
""
</pre>
</td>
			<td>name of the secret used to pull container images</td>
		</tr>
		<tr>
			<td>namespace</td>
			<td>string</td>
			<td><pre lang="json">
"kube-system"
</pre>
</td>
			<td>namespace where all the device plugin's resources must be deployed</td>
		</tr>
		<tr>
			<td>pciConfig</td>
			<td>object</td>
			<td><pre lang="">
{}
</pre>
</td>
			<td>inline PCI device configuration (only used when pciInfoInConfigMap is true). If not specified, falls back to pci-config.json file</td>
		</tr>
		<tr>
			<td>pciInfoInConfigMap</td>
			<td>bool</td>
			<td><pre lang="json">
false
</pre>
</td>
			<td>specifies whether the config per the device plugin is captured in the configmap or the config is provided through a host-path volume</td>
		</tr>
		<tr>
			<td>testHook</td>
			<td>object</td>
			<td><pre lang="json">
{
  "affinity": {},
  "dsExpectedThreshold": 80,
  "enable": false,
  "image": "sriov-network-device-plugin-hooks:0.0.1",
  "retryCount": 10
}
</pre>
</td>
			<td>test hook that verifies the DaemonSet rollout</td>
		</tr>
		<tr>
			<td>testHook.affinity</td>
			<td>object</td>
			<td><pre lang="json">
{}
</pre>
</td>
			<td>affinity for the rollout-verify test Job pod</td>
		</tr>
		<tr>
			<td>testHook.dsExpectedThreshold</td>
			<td>int</td>
			<td><pre lang="json">
80
</pre>
</td>
			<td>percentage of desired pods that must be up-to-date and ready</td>
		</tr>
		<tr>
			<td>testHook.enable</td>
			<td>bool</td>
			<td><pre lang="json">
false
</pre>
</td>
			<td>deploy the rollout-verify test hook resources</td>
		</tr>
		<tr>
			<td>testHook.image</td>
			<td>string</td>
			<td><pre lang="json">
"sriov-network-device-plugin-hooks:0.0.1"
</pre>
</td>
			<td>image for the rollout-verify test Job; it must provide python and the kubernetes python client. Build one from images/Dockerfile.hook.</td>
		</tr>
		<tr>
			<td>testHook.retryCount</td>
			<td>int</td>
			<td><pre lang="json">
10
</pre>
</td>
			<td>number of checks, 10 seconds apart, before the test fails</td>
		</tr>
		<tr>
			<td>useImageDigest</td>
			<td>bool</td>
			<td><pre lang="json">
false
</pre>
</td>
			<td>whether to use image digest</td>
		</tr>
	</tbody>
</table>

