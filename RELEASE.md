# Releases

The `nais` branch holds point-in-time snapshots, not a continuous release
train.

| Item | Convention |
|---|---|
| Cadence | None fixed. A snapshot is published when NVIDIA releases a new chart version. |
| Chart version | Semantic version in `charts/sriov-network-device-plugin/Chart.yaml`; see [Chart version numbers](#chart-version-numbers). |
| Plugin build | `appVersion` in the same file identifies the image build. |
| Release notes | [CHANGELOG.md](CHANGELOG.md) and the chart's own `CHANGELOG.md`. |
| Support window | **Only the latest snapshot** receives fixes. Older snapshots are not patched. |
| Who cuts a release | The NVIDIA SDN team; no external party can cut one. Only source code is published. |

Files a release touches: `charts/sriov-network-device-plugin/Chart.yaml`
(`version`, `appVersion`), `charts/sriov-network-device-plugin/CHANGELOG.md`,
and the regenerated `charts/sriov-network-device-plugin/README.md`
(`helm-docs`).

This snapshot does not follow upstream's release cadence or backport window; it
is based on an older upstream commit (see the baseline in
[CHANGELOG.md](CHANGELOG.md)).

## Chart version numbers

From the release after 1.0.10, the chart `version` follows
[Semantic Versioning 2.0.0](https://semver.org/spec/v2.0.0.html):

- **Major:** a change that needs action on an existing installation, such as a
  removed or renamed value, or a changed default that alters what is deployed.
- **Minor:** a backwards-compatible addition, such as a new value or a new
  optional feature.
- **Patch:** fixes, dependency and CVE updates, and image rebuilds that need no
  change to existing values.

Releases up to 1.0.10 increased only the patch number, including releases that
added features or removed values; see the chart's
[CHANGELOG.md](charts/sriov-network-device-plugin/CHANGELOG.md). `appVersion`
is a build identifier, not a semantic version.
