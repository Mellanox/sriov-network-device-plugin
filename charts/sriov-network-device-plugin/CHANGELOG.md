# 1.1.1

- fail an allocation request that asks for a device ID the resource pool does not
  have, instead of starting a container with none of the devices it asked for

# 1.1.0

- move `imageRepositoryPrefix` under `global`, so one prefix relocates the images of
  every chart in an umbrella

# 1.0.9

Collapses all releases up to 1.0.9.

- remove the `affinityTemplate` value; use `affinity` instead
- validate an inline `pciConfig` with values.schema.json; every resource must set `resourcePrefix`
- run /usr/bin/sriovdp and /usr/bin/sriovdpchecker, and mount only /var/log/sriovdp from the host
- add `testHook.image` and `testHook.affinity` values
- skip vfio-pci devices that share an IOMMU group with another VFIO-bound device
- redact additionalInfo values from logs
- do not let a stale terminate signal end ListAndWatch
- stop false liveness failures in sriovdpchecker
- bump grpc to v1.83.2 for CVE fixes
- bump Go to 1.27.3, x/net to v0.62.0, x/text to v0.43.0, and distroless to v4.1.8 for CVE fixes
- set allowPrivilegeEscalation to false in daemonset containers
- collapse per-usecase values files into the default values.yaml
- prefix Helm helper names so they do not collide in an umbrella chart
- Support IOMMUFD host dev by adding VFIO cdev node resolve
- enhancements to SR-IOV DP liveness probe
  - skip checks for resources without local PFs
- fix security vulnerabilities
- sriov-dp: Distroless container Image support
- make pciInfo ConfigMap configurable via values
- sriov-dp helm chart changes to support multiple zones
- fix the rollout-verify pods to not use kubernetes service cluster IP
- modified the helm tests to use hostNetwork Pods
- initial release of SR-IOV Network Device Plugin
