# Security Policy: SR-IOV Network Device Plugin

NVIDIA is dedicated to the security and trust of our software products and services,
including all source code repositories managed through our organization.

If you need to report a security issue, please use the appropriate contact points
outlined below. **Please do not report security vulnerabilities through GitHub
issues or pull requests.**

## Reporting a Vulnerability

To report a potential security vulnerability in the SR-IOV Network Device Plugin:

* **Web (preferred):** [NVIDIA Vulnerability Disclosure Program](https://www.nvidia.com/en-us/security/)
  The preferred method for reporting security concerns across all NVIDIA products.
* **E-Mail:** [psirt@nvidia.com](mailto:psirt@nvidia.com)
  - We encourage you to use the following PGP key for secure email communication:
    [NVIDIA public PGP Key](https://www.nvidia.com/en-us/security/pgp-key)

Report through NVIDIA PSIRT only, using one of the channels above. Do not
report through GitHub: not in a public issue, a pull request, or the
repository's Security tab.

Please include the following information:

- Product/project name and version or branch affected
- Type of vulnerability (e.g., privilege escalation, device mis-allocation, insecure socket access)
- Step-by-step instructions to reproduce the issue
- Proof-of-concept code or exploit (if available)
- Potential impact assessment

**Detailed reports help NVIDIA evaluate and address issues faster.**

NVIDIA's Product Security Incident Response Team (PSIRT) will acknowledge receipt,
validate severity, develop fixes, and publish security bulletins as appropriate.

## Supported Versions

Only the **latest published snapshot** on the `nais` branch (see
[RELEASE.md](RELEASE.md)) receives security fixes. Older snapshots are not
patched. Issues that also affect the upstream project should additionally be
reported to its maintainers through their own channel.

## Coordinated Disclosure

NVIDIA PSIRT acknowledges reports and follows its published disclosure policy
for validation, fix timelines and embargo; see
<https://www.nvidia.com/en-us/security/psirt-policies/>. Please keep details
private until a fix or bulletin is published.

The same policy covers credit. Security bulletins typically credit the reporter
of the vulnerability, and with the reporter's agreement NVIDIA PSIRT may also
list them on the
[NVIDIA Product Security Acknowledgements](https://www.nvidia.com/en-us/security/acknowledgements/)
page.

## Security Architecture & Context

The SR-IOV Network Device Plugin (`cmd/sriovdp`) is a Kubernetes device plugin that
discovers host PCI/network devices (SR-IOV VFs, PFs, auxiliary subfunctions, and
accelerators) and advertises them as extended resources to kubelet. It runs as a
root node DaemonSet (privileged in `deployments/sriovdp-daemonset.yaml`; the Helm
chart in `charts/sriov-network-device-plugin` does not set `privileged`) with
`hostNetwork: true` and hostPath mounts for kubelet sockets, logs, config, and CNI
device-info files.

This software operates at the **Service / privileged node agent** level. Its primary
security responsibility is to correctly discover, select, and allocate host networking
hardware into pods without exposing unintended devices or weakening host isolation.

**Repository Exposure Classification:** Public.
Basis: read-only snapshot published on the `nais` branch of a public repository,
<https://github.com/Mellanox/sriov-network-device-plugin/tree/nais>.

**Service Exposure Classification:** Public-Sensitive (high confidence).
Basis: privileged Kubernetes node DaemonSet with host access; allocates
PCI/VFIO/UIO network devices into workloads; distributed as source. See
[`.security-triage.yaml`](.security-triage.yaml).

Key security boundaries and interfaces:

- **Trusted operator input:** JSON resource pool config at `/etc/pcidp/config.json`
  (CLI `-config-file`), typically supplied via ConfigMap or hostPath. Parsed in
  `cmd/sriovdp/manager.go` (`readConfig` / `validConfigs`).
- **Host hardware truth:** PCI discovery via `ghw` (`discoverHostDevices`) and sysfs
  reads under `/sys/bus/pci` (`pkg/utils`, device providers in `pkg/netdevice`,
  `pkg/accelerator`, `pkg/auxnetdevice`).
- **Kubelet Device Plugin API:** Unix-domain gRPC servers in `pkg/resources/server.go`
  (`net.Listen("unix", ...)`) implementing `Allocate`, `ListAndWatch`, and plugin
  registration; sockets under `/var/lib/kubelet/plugins_registry` or the deprecated
  `/var/lib/kubelet/device-plugins` path. gRPC uses
  `insecure.NewCredentials()` (filesystem ACL trust model).
- **Workload exposure:** On allocate, `vfioInfoProvider` / `uioInfoProvider` return
  DeviceSpecs mounting `/dev/vfio/*` or UIO device nodes with `mrw` permissions into
  containers; env vars and mounts are returned to kubelet for the pod sandbox.
- **CNI handoff:** Device info files written under
  `/var/run/k8s.cni.cncf.io/devinfo/dp` via `pkg/netdevice/nadutils.go` for Multus/DANM
  and SR-IOV/host-device CNI consumers.
- **Auxiliary health check:** `cmd/sriovdpchecker` reads the same config and dials
  Unix sockets to verify plugin liveness (used as a container probe).

There is no application-level authentication, TLS, or RBAC inside the plugin; access
control is delegated to Kubernetes node isolation, kubelet, and host filesystem
permissions.

### Threat Model

The following scenarios represent the primary security concerns for this project
(including auxiliary/support code):

1. **Malicious or corrupted resource config:** An attacker who can modify
   `/etc/pcidp/config.json` (or the ConfigMap/hostPath that backs it) can change
   selectors in `readConfig` / device providers so that unintended PCI addresses,
   drivers, or vendors are advertised and later allocated to pods via `Allocate`.

2. **Unauthorized use of device-plugin Unix sockets:** Local processes with write
   access to kubelet plugin socket directories could interact with the unauthenticated
   gRPC endpoints in `pkg/resources/server.go` (`Allocate`, `ListAndWatch`) to
   observe device inventory or disrupt registration/health signaling.

3. **Excessive device exposure into pods:** Flawed selector filtering or allocation
   logic (`GetFilteredDevices`, `excludeAllocatedDevices`, `GetDeviceSpecs`) could
   grant a pod `mrw` access to VFIO/UIO device nodes belonging to another tenant or
   to a PF that should remain host-managed, enabling cross-pod network sniffing or
   DMA-related abuse of the NIC.

4. **VFIO No-IOMMU weakening isolation:** In virtual environments,
   `utils.GetVFIODeviceFile` adjusts paths when the IOMMU group name is
   `vfio-noiommu`. Workloads receiving those devices operate without IOMMU isolation,
   increasing the blast radius of a compromised container that obtains VFIO access.

5. **Compromise of the DaemonSet:** The plugin runs as root on every node, with host
   networking and hostPath mounts. The Helm chart does not set `privileged` and mounts
   all of `/var/lib/kubelet/`, `/var/log/sriovdp` and the CNI device-info directory.
   The manifests in `deployments/` run the container privileged and mount the kubelet
   `device-plugins` and `plugins_registry` directories, `/var/log`, the device-info
   directory and, for CDI, `/var/run/cdi`. A code-execution vulnerability in `sriovdp`
   (or a malicious image) yields broad host control, including kubelet socket and CNI
   device-info tampering.

6. **Tampering with CNI device-info files:** Writes via `StoreDeviceInfoFile` /
   `nadutils.SaveDeviceInfoFile` to `/var/run/k8s.cni.cncf.io/devinfo/dp` are trusted
   by CNI plugins. Unauthorized modification could cause incorrect VF plumbing,
   traffic redirection, or denial of networking for pods.

7. **Health-check / logging side channels:** `sriovdpchecker` dials plugin sockets and
   `manager.readConfig` logs the parsed resource list at info level, with
   `additionalInfo` values redacted. On a shared node,
   verbose logs or checker behavior could leak resource layout or aid local
   reconnaissance if log directories are broadly readable.

### Critical Security Assumptions

- Kubelet is trusted and is the only intended client of the device-plugin Unix
  sockets; filesystem permissions on `/var/lib/kubelet/plugins_registry` (and the
  deprecated device-plugins path) enforce that boundary.
- Resource configuration (`config.json`) is authored and distributed only by
  trusted cluster operators; the plugin validates structure and resource names but
  does not independently authorize which hardware may be shared with workloads.
- Host sysfs/PCI state and bound drivers (vfio-pci, UIO, kernel netdev) are set up
  correctly by operators before the plugin runs; the plugin does not bind/unbind
  drivers or create VFs/SFs (per README assumptions).
- When IOMMU is available, hardware IOMMU/MMU isolation for VFIO groups functions
  correctly; No-IOMMU mode is an operator-accepted deployment choice with weaker
  isolation.
- Downstream Multus/DANM and SR-IOV/host-device CNI plugins correctly consume
  allocation metadata and device-info files and do not escalate beyond the devices
  kubelet attached to the pod.
- Node-level Kubernetes controls (RBAC, PodSecurity, NetworkPolicy, admission) and
  host OS hardening constrain who can schedule privileged workloads or write to
  hostPath volumes used by this DaemonSet.
- Dependencies (`google.golang.org/grpc`, `k8s.io/kubelet` deviceplugin APIs,
  `ghw`, `sriovnet`, netlink helpers) are kept updated through the project's
  vulnerability scanning process.

## Deployment Assumptions

- Deployed as a per-node DaemonSet in production Kubernetes clusters (often
  `kube-system`, `system-node-critical`).
- Requires privileged (or equivalent) capability to discover PCI devices and expose
  VFIO/UIO device nodes.
- Not internet-facing; exposure is limited to the node and the kubelet control path.
- Image provenance and registry access controls are operator-managed
  (deployments may pull from private registries).

## Out of Scope

- Misconfiguration of SR-IOV VFs, driver binding, or resource selectors by cluster
  operators (the plugin reflects configured policy).
- Vulnerabilities solely in upstream kubelet, CNI plugins, or NIC firmware/drivers
  unless the plugin uniquely amplifies them.
- Reports that assume unrestricted local root on the node without a plugin-specific
  boundary bypass (the DaemonSet is intentionally privileged).
