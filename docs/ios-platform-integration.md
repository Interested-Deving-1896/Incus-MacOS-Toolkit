# iOS platform and provider integration

## Status

This document defines the initial architecture and qualification boundary for adding iOS as a distinct platform lane. It does not claim that iOS is currently bootable through this toolkit, that Docker-eyeOS is a supported Incus guest, or that a Corellium tenant has been connected.

## Platform lanes

Incus-MacOS-Toolkit has distinct platform and execution concerns. Keep them explicit:

| Platform lane | Existing or proposed execution model | Status / boundary |
|---|---|---|
| macOS | Incus-managed QEMU VM in `macos-vm/` | Existing default VM path; preserve unchanged. |
| macOS / XNU | Optional ARM64 Linux-hosted XNU subsystem in `xnulinux/` | Experimental, separately licensed, host-native; not a generic Incus guest. |
| RavynOS | Independent RavynOS / FreeBSD-derived platform lane | Keep separate; share only provider-neutral contracts and evidence formats where appropriate. |
| iOS | Docker-eyeOS research backend and Corellium remote virtual-device backend | New lane; qualification and provider adapters are not yet production-ready. |

An operating-system target is not the same thing as a virtualization provider. Model platform identity, execution provider, and orchestration separately. Do not infer that Incus can natively manage every provider.

## Provider: Docker-eyeOS

References:

- Upstream: [sickcodes/Docker-eyeOS](https://github.com/sickcodes/Docker-eyeOS)
- Maintained fork: [Interested-Deving-1896/Docker-eyeOS](https://github.com/Interested-Deving-1896/Docker-eyeOS)
- Underlying XNU/QEMU project: [alephsecurity/xnu-qemu-arm64](https://github.com/alephsecurity/xnu-qemu-arm64)
- Debugging tools: [alephsecurity/xnu-qemu-arm64-tools](https://github.com/alephsecurity/xnu-qemu-arm64-tools)

The upstream README describes running an iPhone-oriented `xnu-qemu-arm64` environment in Docker, with QEMU AArch64, optional KVM acceleration, SSH access, and GDB kernel debugging. It documents a research workflow and disk-image inputs; it does not establish a supported general-purpose iOS simulator, a current Apple device compatibility matrix, or an Incus-native guest type.

A GitHub comparison of `sickcodes/Docker-eyeOS:master` with `Interested-Deving-1896/Docker-eyeOS:master` currently reports `identical` (`ahead_by: 0`, `behind_by: 0`, no changed files), at commit `59cd670db5587fba6dffdd4401e65c81baf3948a`. The fork therefore currently contributes no source delta over upstream and should not be treated as a separately enhanced implementation. Both repositories expose the GPL-3.0 license file. Keep the upstream as the provenance origin; retain the user's fork as a synchronized mirror/maintenance location unless a future reviewed change creates a meaningful delta. Recheck the comparison before updating the pin.

### Runtime model

Treat Docker-eyeOS as an explicitly selected containerized QEMU workload. Incus may host the Docker workload only when the host and Incus configuration expose the required virtualization capabilities safely. Do not assume nested KVM is available or performant.

Before offering a runtime command, a read-only preflight must inspect:

- Host CPU architecture and supported AArch64 execution path.
- `/dev/kvm` availability and usable KVM permissions; report unavailable acceleration distinctly from unsupported emulation.
- Whether Incus nesting/device passthrough is configured and supported; never enable privileged mode or device passthrough automatically.
- Available RAM, disk space, image locations, and filesystem capacity.
- Required container runtime, QEMU binaries, network ports, and display/debugging options.
- Operator-supplied image presence and integrity metadata.

Never automatically download, redistribute, or generate Apple firmware, IPSWs, proprietary restore images, or system disks. Require the operator to supply inputs they are legally entitled to use. Do not embed images, credentials, Apple account data, or secrets in the repository.

### Security and lifecycle

Treat the upstream example's privileged container and KVM device access as high-impact host privileges. The future adapter must default to no execution, least privilege, explicit host opt-in, bounded resource use, explicit port bindings, and a teardown plan. Do not mount broad host paths or expose SSH/GDB beyond the operator-selected interface. Do not run image creation, privileged containers, or kernel-debug sessions in CI.

## Provider: Corellium

References:

- Organization: [Corellium](https://github.com/corellium)
- Public API client repository: [corellium/corellium-api](https://github.com/corellium/corellium-api)
- API documentation: [Corellium API documentation](https://corellium.github.io/corellium-api/)

Corellium is a separate remote virtual-device service/provider. Its public JavaScript API client documents service authentication and project/instance operations, including device lifecycle, state, snapshots, console access, and automation interfaces. This is materially different from a local Docker/QEMU workload.

GitHub currently marks `corellium/corellium-api` as archived. Its package metadata describes a Node.js client for the Corellium service and VMs. Therefore, treat it as a useful public reference, not proof that this archived SDK is the currently supported integration surface. Before implementation, identify the currently supported API/client and version with Corellium's current documentation or vendor confirmation.

### Adapter boundary

A future Corellium adapter should implement a provider-neutral interface for discovery, capability reporting, instance status, and explicitly requested lifecycle operations. The provider endpoint, tenant/project scope, authentication, quotas, device models, supported OS versions, snapshot behavior, and API version must be configured out-of-band.

Do not represent a Corellium device as a local Incus VM or container. Incus may coordinate an external-provider reference at a higher orchestration layer, but the remote device's lifecycle remains owned by Corellium. Provider errors, rate limits, asynchronous state transitions, and partial operations must remain visible rather than being flattened into Incus semantics.

Development must use offline fixtures and fake-provider tests. No live tenant calls, device creation/deletion, start/stop, snapshots, app installation, device mutation, or credential setup are part of this initial documentation slice. Store credentials only in an approved secret manager at a later, separately authorized stage; never commit them or print them in logs.

## Provider-neutral contract direction

Keep the initial contract declarative and capability-based. A future provider descriptor should include:

- `platform`: `ios`, `macos`, or a separately named platform such as `ravynos`.
- `provider`: stable identifier such as `docker-eyeos` or `corellium`.
- `execution_model`: local containerized QEMU, remote virtual device, Incus VM, or host-native kernel runtime.
- `architecture`: requested and observed CPU architecture.
- `capabilities`: explicitly known booleans or versioned feature records (boot, console, SSH, GDB, snapshots, app automation, device sensors, etc.). Unknown must remain unknown, not be treated as supported.
- `requirements`: host features, device access, resources, network, credentials, artifacts, and licensing constraints.
- `provenance`: upstream repository, fork repository if any, immutable revision, license evidence, and adapter version.
- `evidence`: timestamped preflight/test results with source and exact target revision; never treat a configured capability as proof that it works.

Do not add a parallel platform registry if a canonical toolkit registry is introduced elsewhere. Integrate through the project's accepted registry and workflow contracts when they exist.

## Qualification stages

1. **Source and license audit** — compare Docker-eyeOS upstream and fork at immutable revisions; review licenses and provenance file by file; verify the status of Corellium's supported API surface.
2. **Offline contracts and tests** — define schemas and deterministic capability evaluation. Cover unknown provider capability, unsupported architecture, missing KVM, missing operator artifacts, missing permissions, and missing Corellium configuration without contacting external services.
3. **Read-only preflight** — add local host checks for Docker-eyeOS only after they can run without privileged access or artifact downloads. Corellium configuration validation must not authenticate or make network calls by default.
4. **Opt-in provider adapters** — implement separate adapters, each disabled by default and gated by explicit operator configuration and capability checks.
5. **Runtime qualification** — test Docker-eyeOS on a disposable supported ARM64 Linux host and validate the exact Incus nesting/device model; test Corellium only in an explicitly authorized tenant with disposable devices and documented vendor terms.
6. **Orchestration integration** — connect only through a tested provider-neutral orchestration contract. Preserve independent provider lifecycle and failure semantics.

## Non-goals and safety boundaries

- No claim of production iPhone simulation or physical-device equivalence.
- No activation-lock bypass, Apple account automation, unauthorized firmware acquisition, security-control bypass, or production-device mutation.
- No automatic privileged container launch, KVM passthrough, Corellium tenant access, device creation/deletion, or image download.
- No credentials, proprietary images, or tenant identifiers in source control.
- No change to the existing macOS Incus/QEMU or xnulinux paths.
- No merging of RavynOS into XNU or iOS implementation details.
- No CI job that boots iOS, accesses `/dev/kvm`, launches privileged containers, or contacts a Corellium tenant.

## Current qualification summary

| Area | Evidence-backed state |
|---|---|
| Existing macOS Incus/QEMU | Documented and retained; this proposal does not alter it. |
| xnulinux | Existing optional ARM64 host-native integration; unchanged. |
| RavynOS | Kept as a distinct lane; further integration requires its own source and runtime audit. |
| Docker-eyeOS upstream | README documents QEMU AArch64, Docker, KVM/GDB research workflow; runtime not tested by this toolkit. |
| Interested-Deving Docker-eyeOS fork | README currently matches the upstream project-level usage description; immutable source comparison still required. |
| Corellium API | Public Node.js API client repository is archived; current supported vendor interface must be confirmed. |
| Incus-hosted iOS execution | Not established. |
| Live Corellium integration | Not connected or tested. |

Until these stages are completed, iOS support is an architecture and research integration in progress, not a supported runtime feature.