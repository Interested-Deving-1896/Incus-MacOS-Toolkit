# iOS platform and provider integration

## Status

This document defines the architecture and qualification boundary for adding iOS as a distinct platform lane. It does not claim that iOS is currently bootable through this toolkit or that a Corellium tenant has been connected.

The intended local execution direction is **Incus-native**. The upstream project name `Docker-eyeOS` is retained only as source provenance; its Docker-specific packaging and lifecycle are not part of the target runtime.

## Platform lanes

| Platform lane | Execution model | Status / boundary |
|---|---|---|
| macOS | Incus-managed QEMU VM in `macos-vm/` | Existing default VM path; preserve unchanged. |
| macOS / XNU | Optional ARM64 Linux-hosted XNU subsystem in `xnulinux/` | Experimental, separately licensed, host-native; not a generic Incus guest. |
| RavynOS | Independent RavynOS / FreeBSD-derived platform lane | Keep separate; share only provider-neutral contracts and evidence formats where appropriate. |
| PureDarwin | Independent Darwin-derived OS; upstream QEMU/XNU, bare-metal, and pdlinux-on-Linux execution models | New documented lane; see [PureDarwin integration](puredarwin-platform-integration.md). Toolkit build/runtime qualification is not yet performed. |
| iOS | Incus-managed local QEMU/XNU research workload | New lane; qualification and provider adapters are not production-ready. |

An operating-system target is not the same thing as a virtualization provider. Model platform identity, execution provider, and orchestration separately. Incus is the local lifecycle/orchestration layer where the workload is compatible; Corellium remains an independent remote iOS virtual-device provider. PureDarwin is a platform, while Corellium is not.

## Source provenance: Docker-eyeOS

References:

- Upstream source: [sickcodes/Docker-eyeOS](https://github.com/sickcodes/Docker-eyeOS)
- Maintained fork: [Interested-Deving-1896/Docker-eyeOS](https://github.com/Interested-Deving-1896/Docker-eyeOS)
- Underlying XNU/QEMU project: [alephsecurity/xnu-qemu-arm64](https://github.com/alephsecurity/xnu-qemu-arm64)
- Debugging tools: [alephsecurity/xnu-qemu-arm64-tools](https://github.com/alephsecurity/xnu-qemu-arm64-tools)

The source project documents an iPhone-oriented `xnu-qemu-arm64` research environment, QEMU AArch64, optional KVM acceleration, SSH access, and GDB kernel debugging. Its current repository includes Docker-specific packaging. That packaging is historical source material only: do not run its Dockerfile, invoke Docker commands, require a Docker daemon, or nest a Docker runtime inside Incus.

A GitHub comparison of `sickcodes/Docker-eyeOS:master` with `Interested-Deving-1896/Docker-eyeOS:master` reported `identical` (`ahead_by: 0`, `behind_by: 0`, no changed files), at commit `59cd670db5587fba6dffdd4401e65c81baf3948a`. The fork currently contributes no source delta. Both repositories expose GPL-3.0 license files. Keep upstream as the provenance origin and the user's fork as a synchronized maintenance location unless a future reviewed change creates a meaningful delta. Recheck the comparison before updating the source pin.

## Local execution: Incus-native iOS research workload

### Preferred model

Use an Incus-managed Linux **system container** as the initial local execution target for the QEMU/XNU toolchain. Provision it from a supported base image using reviewed, idempotent setup scripts and an Incus profile. Keep QEMU, XNU tooling, operator-supplied firmware inputs, writable disk images, and debug/network endpoints explicitly separated.

This removes the Docker runtime and the Dockerfile-based lifecycle from the design. The Incus instance owns creation, start/stop, resource limits, storage, networking, snapshots, and teardown. A system container shares the Linux host kernel; it does not turn iOS into a Linux container guest. QEMU remains the machine emulator executing the iOS/XNU research target.

Incus also supports consuming OCI application images from OCI registries. This is a valid optional packaging path for a later single-process runner if it is useful, but it is not a direct Dockerfile replacement and is not the default design for the initial multi-tool research environment. Incus consumes OCI images; it does not build them. If an OCI artifact is later justified, build it with a Docker-independent OCI builder (for example Buildah) and publish it to an OCI registry. Do not introduce Docker merely as an image builder.

### Incus profile and host preflight

Before any instance is launched, a read-only preflight must inspect:

- Host CPU architecture and supported AArch64 execution path.
- Incus version and availability of the required system-container and device configuration features.
- `/dev/kvm` availability and usable permissions; distinguish unavailable acceleration from unsupported emulation.
- Whether the operator has explicitly approved any KVM device exposure to the instance. Never enable privileged mode, nesting, or device passthrough automatically.
- Available RAM, disk space, storage-pool capacity, image locations, and network/port requirements.
- Required QEMU binaries, SSH/GDB options, and operator-supplied image presence and integrity metadata.
- Whether the workload can run without KVM; report emulation fallback and performance expectations rather than silently changing modes.

The default profile must be unprivileged, deny unnecessary host access, apply bounded CPU/memory/disk/network settings, and expose no host device unless separately approved. A dedicated opt-in profile may describe the minimum KVM device access after a security review; it must not be applied by default. Do not mount broad host paths or expose SSH/GDB beyond an operator-selected interface.

### Image and artifact handling

Do not automatically download, redistribute, or generate Apple firmware, IPSWs, proprietary restore images, or system disks. Require the operator to supply inputs they are legally entitled to use. Store them outside source control, validate supplied checksums where available, and keep them in dedicated Incus storage volumes or explicitly scoped mounts. Do not embed images, credentials, Apple account data, or secrets in the repository.

### Lifecycle and validation

The first implementation should provide offline configuration validation and a non-mutating host/Incus preflight. It must not launch an instance as a side effect of checking readiness. Runtime launch, KVM exposure, image attachment, network publication, and teardown should each be explicit operator actions with a recorded configuration and evidence trail.

Do not run iOS boot, KVM access, privileged/container-device tests, or kernel-debug sessions in ordinary CI. CI should validate schemas, scripts, generated Incus configuration, safe defaults, and mocked command responses only.

## Implemented CLI safety slice

The first executable slice is available through the existing `imt` command dispatcher:

- `imt ios help` describes the experimental lane.
- `imt ios profile` prints an unprivileged Incus profile to standard output. It does not install or apply the profile. The profile has no KVM device, privileged mode, nesting, or host-path mount.
- `imt ios preflight` performs read-only checks for host architecture, Incus client/daemon reachability, QEMU AArch64 availability, KVM presence/accessibility, host memory, and free space. It does not create, start, stop, delete, or modify an Incus instance and does not download images.

Offline smoke tests use a mocked Incus executable and assert that only `incus version` and `incus info` are called. A versioned provider contract and local Incus/Corellium fixtures now record requested/observed architecture, explicit capability states (`supported`, `unsupported`, `unknown`), requirements, provenance, and revision-bound evidence. The dedicated GitHub Actions workflow validates shell syntax, CLI safety, and the offline contract fixtures. The preflight is a readiness signal, not proof that the QEMU/XNU workload boots or that KVM acceleration works.


### Declarative toolchain provisioning

A reference profile is available at `macos-vm/ios/provisioning/incus-profile.yaml`.
It describes an Ubuntu 24.04 cloud system container with bounded CPU/memory,
an unprivileged/non-nested security posture, a managed Incus bridge NIC, and
cloud-init installation of QEMU AArch64 plus common development dependencies.
The profile is declarative only; the toolkit does not apply it or create an
instance. Operators must select and record an immutable image fingerprint,
confirm the storage pool/network, and review the package repository snapshot.
The package set is not yet version-locked and therefore is not bit-for-bit
reproducible. See the adjacent provisioning README for prerequisites and
qualification limits.

The profile intentionally exposes no KVM device, host path, published port,
SSH credentials, or privileged capability. It assumes software emulation.
It does not build QEMU or XNU, acquire Apple artifacts, or establish that the
XNU workload boots. A disposable ARM64 host qualification remains necessary.

## Provider: Corellium

References:

- Organization: [Corellium](https://github.com/corellium)
- Public API client repository: [corellium/corellium-api](https://github.com/corellium/corellium-api)
- API documentation: [Corellium API documentation](https://corellium.github.io/corellium-api/)

Corellium is a separate remote virtual-device service/provider. Its current official [SDK documentation](https://support.corellium.com/sdk/apis/) lists four API options: REST, JavaScript v1, JavaScript v2, and Python. The official [REST API guide](https://support.corellium.com/sdk/apis/rest) documents tenant-specific API documentation endpoints (including `/api/docs`) and API-key authentication. Endpoint shape depends on deployment: On-Premise, Business Cloud, and Solo Cloud have different base URLs. The tenant's own API documentation is therefore authoritative for the actual endpoint and supported operations.

GitHub marks the older `corellium/corellium-api` repository as archived. Treat it as a historical public reference, not the integration dependency or sole source of truth. Prefer the current vendor-documented REST API or a currently maintained SDK after verifying its release/version and compatibility against the target tenant. Do not disable TLS verification to accommodate custom certificates; install/trust the appliance certificate through the supported trust path.

### Adapter boundary

A future Corellium adapter should implement a provider-neutral interface for discovery, capability reporting, instance status, and explicitly requested lifecycle operations. The provider endpoint, tenant/project scope, authentication, quotas, device models, supported OS versions, snapshot behavior, and API version must be configured out-of-band.

Do not represent a Corellium device as a local Incus VM or container. Incus may coordinate an external-provider reference at a higher orchestration layer, but the remote device's lifecycle remains owned by Corellium. Provider errors, rate limits, asynchronous state transitions, and partial operations must remain visible rather than being flattened into Incus semantics.

Development must use offline fixtures and fake-provider tests. No live tenant calls, device creation/deletion, start/stop, snapshots, app installation, device mutation, or credential setup are part of this initial implementation slice. Store credentials only in an approved secret manager at a later, separately authorized stage; never commit them or print them in logs.

## Provider-neutral contract direction

Keep the initial contract declarative and capability-based. A future provider descriptor should include:

- `platform`: `ios`, `macos`, `ravynos`, `puredarwin`, or another separately qualified OS identity.
- `provider`: stable identifier such as `incus-qemu-xnu` or `corellium`; retain source provenance separately as `sickcodes/Docker-eyeOS`.
- `execution_model`: Incus system container running QEMU, optional Incus-managed OCI application container, remote virtual device, Incus VM, or host-native kernel runtime.
- `architecture`: requested and observed CPU architecture.
- `capabilities`: explicitly known booleans or versioned feature records (boot, console, SSH, GDB, snapshots, app automation, device sensors, etc.). Unknown must remain unknown, not be treated as supported.
- `requirements`: host features, Incus version, device access, resources, network, credentials, artifacts, and licensing constraints.
- `provenance`: upstream repository, fork repository if any, immutable revision, license evidence, and adapter version.
- `evidence`: timestamped preflight/test results with source and exact target revision; never treat a configured capability as proof that it works.

Do not add a parallel platform registry if a canonical toolkit registry is introduced elsewhere. Integrate through the project's accepted registry and workflow contracts when they exist.

## Qualification stages

1. **Source and license audit** — compare upstream and fork at immutable revisions; review the QEMU/XNU build inputs, licensing, and provenance file by file; verify the status of Corellium's supported API surface.
2. **Offline contracts and tests** — define schemas and deterministic capability evaluation. Cover unknown provider capability, unsupported architecture, missing KVM, missing operator artifacts, missing Incus features/permissions, and missing Corellium configuration without contacting external services.
3. **Incus configuration and read-only preflight** — generate and validate a safe Incus profile/configuration without launching instances, enabling privileged mode, passing through devices, or downloading artifacts.
4. **Opt-in local adapter** — implement the Incus/QEMU adapter disabled by default and gated by explicit operator configuration and capability checks.
5. **Runtime qualification** — test on a disposable supported ARM64 Linux host; qualify emulation and KVM modes separately and validate the exact Incus device/security model. Test Corellium only in an explicitly authorized tenant with disposable devices and documented vendor terms.
6. **Orchestration integration** — connect only through a tested provider-neutral orchestration contract. Preserve independent provider lifecycle and failure semantics.

## Non-goals and safety boundaries

- No claim of production iPhone simulation or physical-device equivalence.
- No activation-lock bypass, Apple account automation, unauthorized firmware acquisition, security-control bypass, or production-device mutation.
- No automatic privileged container launch, KVM passthrough, Corellium tenant access, device creation/deletion, or image download.
- No Docker daemon, Docker CLI, Docker Compose, Dockerfile execution, or nested Docker runtime in the target architecture.
- No credentials, proprietary images, or tenant identifiers in source control.
- No change to the existing macOS Incus/QEMU, xnulinux, or separate PureDarwin implementation paths.
- No merging of RavynOS into XNU or iOS implementation details.
- No CI job that boots iOS, accesses `/dev/kvm`, launches privileged containers, or contacts a Corellium tenant.

## Current qualification summary

| Area | Evidence-backed state |
|---|---|
| Existing macOS Incus/QEMU | Documented and retained; this proposal does not alter it. |
| xnulinux | Existing optional ARM64 host-native integration; unchanged. |
| RavynOS | Kept as a distinct lane; further integration requires its own source and runtime audit. |
| PureDarwin | Separate platform contract and upstream release research documented in [docs/puredarwin-platform-integration.md](puredarwin-platform-integration.md); no toolkit runtime qualification yet. |\n| PureDarwin | Separate platform contract and upstream release research documented in [docs/puredarwin-platform-integration.md](puredarwin-platform-integration.md); no toolkit runtime qualification yet. |
| Docker-eyeOS source | QEMU AArch64 and XNU research workflow documented; Docker-specific packaging is excluded from the target architecture. |
| Interested-Deving Docker-eyeOS fork | Identical to upstream at compared `master` refs; no source delta at the recorded comparison. |
| Incus OCI support | Incus can consume OCI application images; image construction is separate. This does not establish QEMU/KVM workload compatibility. |
| Incus-native iOS execution | Architecture defined; preflight, adapter, and runtime qualification remain outstanding. |
| Corellium API | Public Node.js API client repository is archived; current supported vendor interface must be confirmed. |
| Live Corellium integration | Not connected or tested. |

Until the qualification stages are completed, iOS support is an architecture and research integration in progress, not a supported runtime feature.
