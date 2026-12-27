# Incus and libkrun integration architecture

## Decision

Treat libkrun as an **optional microVM execution engine alongside Incus**, not as an Incus VM driver or a replacement for Incus. Incus remains the authoritative lifecycle manager for Incus instances and continues to use its supported LXC/QEMU backends. libkrun runs only workloads explicitly selected for the separate microVM provider.

The toolkit may offer one user-facing orchestration layer that coordinates both systems, but it must preserve the distinction in status, identity, storage, networking, and lifecycle reporting. Do not label a libkrun process as an Incus instance unless Incus itself has created and manages that instance through a supported driver/API.

## What the current repositories provide

- `macos-vm/`: macOS VMs are created and managed through Incus; the profile contains QEMU-specific configuration, firmware and device assumptions.
- `linuxfs/vm/`: a QEMU-backed Linux microVM used by the Linux filesystem CLI. Its existing `vm.Provider` selects guest distributions and images. A separate contract scaffold now exists in `vm/backend.go`, but it is not wired to the QEMU lifecycle and does not add a selectable backend.
- `libkrun/libkrun`: an embedded VMM with C and Rust APIs. Current upstream documentation describes Linux/KVM on x86_64 and aarch64, Apple Hypervisor.framework on Apple Silicon, and Windows/WHPX as in development. The 2.0 API/ABI is not compatible with 1.x. The bundled guest kernel path requires libkrunfw ABI 6.
- `crun`: upstream documents an OCI runtime path that can run OCI workloads in libkrun microVMs. This is a possible separate integration route, not evidence of native Incus support.

## Integration topology

```text
                         imt control plane
                    (explicit backend selection)
                         /              \
                        /                \
             Incus adapter             libkrun adapter
                   |                         |
          Incus API / CLI              libkrun C/Rust API
                   |                         |
        Incus-managed instances       standalone microVMs
          LXC or QEMU as              KVM (Linux) /
          supported by Incus          Hypervisor.framework
                                      (Apple Silicon macOS)
```

The adapter boundary is orchestration, not virtualization nesting. A future Incus-native libkrun driver would require a separately designed and reviewed Incus extension or upstream driver; this repository must not pretend a wrapper around the Incus CLI creates such a driver.

## Existing LinuxFS behavior that must not be carried over unchanged

The current LinuxFS QEMU implementation has a materially broader host-resource contract than the proposed first libkrun prototype:

- `vm.Config.DevicePath` accepts a host block device or image path, and the current QEMU launch attaches it as a guest virtio block device.
- `vm.Config.ReadOnly` is a plain boolean whose zero value is writable; callers must not assume the current default is read-only.
- The QEMU user-network backend forwards a host SSH port (default `10022`) and accepts additional host-forward rules for share services.
- The VM lifecycle uses SSH/cloud-init readiness and host-side share workflows; these assumptions are coupled to the current QEMU implementation.

These features are not safe defaults for a first libkrun adapter. Do not simply translate the existing QEMU arguments or reuse the current configuration struct as a libkrun policy. Before implementation, define a backend-neutral, validated capability/configuration model that makes device access, write permission, filesystem shares, host forwarding and network exposure explicit. Defaults for a new libkrun backend must deny host block-device access, deny writable host-device access, expose no host paths or sockets, and create no inbound listener. Initial tests should use generated disposable image fixtures, not operator disks or physical devices.

The existing QEMU path must retain its current behavior until separately reviewed changes and regression tests are ready; this note does not authorize changing its defaults or host-device behavior.

## Recommended implementation stages

### Stage 0 — architecture and provenance (this document)

- Keep Incus/QEMU macOS VM behavior unchanged.
- Record the exact libkrun upstream, version, API/ABI, build options, platform matrix, license and transitive components before pinning or vendoring anything.
- Distinguish the candidate repository `libkrun/libkrun` from older documentation references to `containers/libkrun`; use the current upstream repository as the source of truth.
- Do not add a submodule, binary, dynamic library, or default runtime dependency in this stage.

### Stage 1 — provider-neutral LinuxFS VMM interface

Refactor only after tests characterize the current QEMU behavior. Introduce a hypervisor backend interface separate from the existing distro `Provider` interface. It should cover:

- capability/probe results (host OS, CPU architecture, accelerator and required device availability);
- validated VM configuration (vCPU, memory, boot source, block devices, shares and network policy);
- start, readiness, stop, exit status, logs and cleanup;
- backend identity and machine-readable capability/evidence reporting.

**Progress:** a contract-only scaffold is now present in `linuxfs/vm/backend.go`, with non-privileged validation tests for required resources, read-only boot images, capability-gated host resources, and deny-by-default network/forwarding. It is not yet connected to the QEMU implementation, does not select or launch any backend, and does not replace the existing privileged QEMU integration lane. Full QEMU characterization and adapter wiring remain outstanding.

Keep QEMU as the default and fallback. Add libkrun behind an explicit opt-in feature/build tag or separately packaged adapter. Never make a missing or unsupported libkrun installation silently fall back to a different isolation model.

### Stage 2 — libkrun prototype

Start with a disposable, unprivileged Linux guest and a read-only fixture. Pin a compatible libkrun 2.x release and matching libkrunfw ABI if using the bundled kernel. Build against the official headers/pkg-config metadata. Avoid copying upstream implementation code until license and provenance review is complete.

Initial device policy:
- no host root, home directory, Docker/Podman socket, Incus socket, SSH agent, credential directory or broad host filesystem export;
- no host block device or physical disk passthrough;
- read-only, narrowly scoped test input and a dedicated writable scratch overlay only;
- no TSI and no host Unix-socket forwarding in the first prototype;
- if networking is later enabled, use an explicitly configured virtio-net plus a separately managed proxy/network namespace, with no inbound listener by default;
- bounded CPU, memory, process, file descriptor and disk usage.

The VMM process must run with the least host privileges possible. A VM boundary does not restrict host resources exposed through devices; treat every shared path, socket, block device and network proxy as a host authority grant.

### Stage 3 — Incus coordination (not native driver support)

The toolkit may coordinate Incus and libkrun as sibling providers:
- Incus-owned instances are created, inspected, started, stopped and deleted only through the Incus API/CLI.
- libkrun workloads are created and controlled only through the libkrun adapter and its own state directory/service.
- The common CLI must expose the backend in every list/status result and must never confuse provider IDs or imply Incus owns libkrun process lifecycle.
- Shared labels, project names or metadata may correlate resources, but must not imply shared storage or ownership.
- Do not nest libkrun inside an Incus container or pass `/dev/kvm` through to a container as a default integration technique. Such a mode needs a separate threat model, host-specific qualification and explicit operator opt-in.

If strict Incus-native lifecycle is a hard requirement, first investigate an upstream Incus driver/extension proposal and its maintainability. Do not implement a private fake instance type.

### Stage 4 — qualification and rollout gates

Required evidence before marking the provider qualified:

1. Supported host/guest architecture matrix, kernel/KVM or Hypervisor.framework versions, and libkrun/libkrunfw exact revisions.
2. Reproducible build, dependency/license/SBOM review, API/ABI compatibility check and signed/hash-verified artifacts.
3. Tests for start, readiness, graceful shutdown, forced termination, crash cleanup, concurrent instances and resource exhaustion.
4. Storage tests proving the base image remains unchanged and read-only inputs cannot be modified.
5. Network isolation tests proving no listener or host route is exposed unless explicitly configured.
6. Host filesystem/socket boundary tests and negative tests for denied paths/devices.
7. Failure injection, malformed image/config tests, log redaction and bounded diagnostics.
8. A separate run on each supported host class; compile success alone is not runtime qualification.

Statuses must be explicit: `not-evaluated`, `candidate`, `qualified` or `rejected`. Unknown capabilities fail closed.

## Relationship to macOS VM and xnulinux

- Keep the existing macOS-on-QEMU Incus profile, SMC/OVMF assumptions and Apple guest disk lifecycle on the Incus/QEMU path. libkrun's documented primary guest OS is Linux; do not claim it can boot this macOS VM profile.
- Keep xnulinux as a host-native ARM64 Linux/XNU subsystem. libkrun is a separate VMM and does not host xnulinux's kernel modules.
- A Linux guest launched by libkrun may be useful for LinuxFS/BDFS tooling, but it is not automatically an Incus container or an xnulinux environment.

## Non-goals and safety boundaries

This design does not authorize live host configuration, KVM device passthrough, privileged/nested Incus containers, host security-policy changes, system service installation, production activation, firmware downloads, or use of operator system disks. No runtime is enabled by this document. Keep PRs draft until independent review and host qualification are complete.

## Upstream references

- [libkrun](https://github.com/libkrun/libkrun)
- [libkrun security model](https://github.com/libkrun/libkrun/blob/main/docs/security-model.md)
- [libkrun VM lifecycle and API migration](https://github.com/libkrun/libkrun/blob/main/docs/vm-lifecycle.md)
- [crun libkrun runtime documentation](https://github.com/containers/crun/blob/main/krun.1.md)
- [Incus documentation](https://linuxcontainers.org/incus/docs/main/)
