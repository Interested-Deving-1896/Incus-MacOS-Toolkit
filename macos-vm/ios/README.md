# iOS provider contracts

This directory holds offline, declarative provider metadata. It does not launch
Incus instances, contact Corellium, download Apple artifacts, or claim that an
iOS/XNU workload has booted.

- `provider-contract.schema.json` defines the version-1 provider contract.
- `fixtures/incus-qemu-xnu.json` describes the local Incus system-container
  plus QEMU execution model.
- `fixtures/corellium.json` describes Corellium as a separate remote provider.
- `provisioning/incus-profile.yaml` is an operator-applied, unprivileged
  Ubuntu 24.04 toolchain profile; see `provisioning/README.md`.
- `provisioning/qualification-lock.schema.json` defines the machine-readable
  image/package/toolchain/source/evidence lock.
- `provisioning/qualification-lock.example.json` remains explicitly
  unqualified until populated with measured values and revision-bound evidence.

Capabilities use `supported`, `unsupported`, or `unknown`. Unknown must never
be promoted to supported merely because configuration exists. Evidence records
are tied to a target revision and distinguish offline tests from runtime boot
or live provider checks.

The Docker-eyeOS project is provenance only. No Dockerfile, Docker daemon,
Docker CLI, Compose, or nested Docker runtime is part of this directory.
Operator-supplied, legally held research artifacts remain outside source control.
