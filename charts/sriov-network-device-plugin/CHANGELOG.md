# v1.0.9
- bump grpc to v1.83.2 for CVE fixes
- update golang.org/x/text to 0.39.0 for CVE fixes
- set allowPrivilegeEscalation to false in daemonset containers
- collapse per-usecase values files into the default values.yaml
- prefix Helm helper names so they do not collide in an umbrella chart
- bump Go to 1.26.10, x/net to v0.60.0, and distroless to v4.1.6 for CVE fixes

# v1.0.8
- Support IOMMUFD host dev by adding VFIO cdev node resolve

# v1.0.7
- enhancements to SR-IOV DP liveness probe
  - skip checks for resources without local PFs
- fix security vulnerabilities

# v1.0.6
- created a new per-usecase values file to discover IB devices
- modified a per-usecase values file to discover ETH devices
  - added section for VF/VFIO devices for pods/vms
  - added section for management port VFs

# v1.0.5
- fix image tag in a per-usecase values file

# v1.0.4
- sriov-dp: Distroless container Image support
- make pciInfo ConfigMap configurable via values

# v1.0.3
- sriov-dp helm chart changes to support multiple zones

# v1.0.2
- fix the rollout-verify pods to not use kubernetes service cluster IP

# v1.0.1
- modified the helm tests to use hostNetwork Pods

# v1.0.0
- initial release of SR-IOV Network Device Plugin
