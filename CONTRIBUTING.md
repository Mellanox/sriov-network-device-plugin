# Contributing to the `nais` branch

**The `nais` branch is a read-only snapshot and does not accept pull requests.**
There are three routes:

1. **To contribute a change**, send it to the
   [upstream project](https://github.com/k8snetworkplumbingwg/sriov-network-device-plugin).

   Changes accepted upstream can reach a later snapshot when it is rebased onto
   a newer upstream commit.
2. **To report a problem with this snapshot**, including the Helm chart and the
   NVIDIA changes listed in [CHANGELOG.md](CHANGELOG.md), open an
   [issue](https://github.com/Mellanox/sriov-network-device-plugin/issues).

   If you attach a patch, sign off its commits with `git commit -s`, which
   certifies the [Developer Certificate of Origin](https://developercertificate.org/).
3. **To report a security vulnerability**, follow [SECURITY.md](SECURITY.md).

   Never use a public issue or pull request.

Participation is governed by the [Code of Conduct](CODE_OF_CONDUCT.md).

## Contributing upstream

See upstream [CONTRIBUTING.md](https://github.com/k8snetworkplumbingwg/sriov-network-device-plugin/blob/master/CONTRIBUTING.md).

## Review on this branch

There is no pull request review here. Issues are triaged on a best-effort basis
by the owner named in [CODEOWNERS](CODEOWNERS), and NVIDIA's own changes are
reviewed inside NVIDIA before a snapshot is published (see
[GOVERNANCE.md](GOVERNANCE.md)).

## Building and testing locally

To build this snapshot and run the same checks as upstream's CI before you open
an issue, see [BUILD.md](BUILD.md).
