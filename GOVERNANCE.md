# Governance

The `nais` branch of this repository is a read-only snapshot of the
[SR-IOV Network Device Plugin](https://github.com/k8snetworkplumbingwg/sriov-network-device-plugin),
published by NVIDIA. Decisions fall into two scopes.

## The upstream project

Design, code review and releases of the device plugin happen upstream, under
the upstream project's own process. Proposals and code changes go there; see
[CONTRIBUTING.md](CONTRIBUTING.md).

## This snapshot

The NVIDIA SDN team decides what each snapshot contains: the upstream commit it
is based on, the NVIDIA changes it carries (listed in
[CHANGELOG.md](CHANGELOG.md)), and the Helm chart, liveness checker and image
definitions. These decisions are made inside NVIDIA, not through a public
process, and the branch has no external maintainers.

- Snapshots are published as described in [RELEASE.md](RELEASE.md).
- Issues about a snapshot are triaged on a best-effort basis by the owner named
  in [CODEOWNERS](CODEOWNERS).
- Security reports are handled by NVIDIA PSIRT; see [SECURITY.md](SECURITY.md).
- Conduct reports go to the contact in [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md).

### Snapshot owner

The NVIDIA SDN team appoints the snapshot owner from its own members, and the
owner is named in [CODEOWNERS](CODEOWNERS). When ownership changes, the team
updates CODEOWNERS in the next snapshot and the previous owner is removed.
