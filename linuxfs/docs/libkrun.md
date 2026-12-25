# libkrun

[libkrun](https://github.com/libkrun/libkrun) is an embedded virtual machine
monitor (VMM) with C and Rust APIs. An application configures a guest payload,
virtual CPUs, memory and virtio devices, then runs and controls the VM through
the library. It is a separate execution engine; it is not an Incus VM driver.

## Current status in linuxfs

**Not implemented.** QEMU is the only supported LinuxFS hypervisor backend.
The existing `vm.Provider` interface selects guest distributions and their
images/cloud-init configuration. It does not abstract QEMU or other VMMs.

A backend-neutral contract scaffold now exists in `vm/backend.go`, separate
from the distro `Provider`. It defines backend identity, capability probing,
guest lifecycle methods, and a deny-by-default launch configuration validator.
Unit tests cover unavailable backends, required resources, read-only boot
images, and denied network/share/device/port-forward capabilities.

This is contract groundwork only: the interface is not wired into the current
QEMU lifecycle, there is no concrete libkrun backend, and no backend selection
or runtime behavior has changed. QEMU remains the only supported hypervisor.

## Upstream platform and API notes

The current upstream repository is [libkrun/libkrun](https://github.com/libkrun/libkrun).
Its README documents:
- Linux hosts on x86_64 and aarch64 using KVM (riscv64 is experimental);
- Apple Silicon macOS hosts using Hypervisor.framework;
- Windows/WHPX support as in development;
- Linux as the primary guest OS, with experimental FreeBSD guest support;
- virtio block, filesystem, networking, console, vsock and other optional devices.

**libkrun 2.0 breaks API and ABI compatibility with 1.x.** Pin an exact
compatible release and build against its matching headers. The bundled guest
kernel requires libkrunfw ABI 6; an external kernel or firmware has a separate
boot and compatibility contract. Do not assume a library upgrade is ABI-safe.

## Security

A VM boundary does not constrain host resources that the VMM exposes through
devices. In particular, virtio-fs exports and TSI/vsock networking operate with
the host VMM process's permissions and network context.

Any future backend must use least-privilege host identity and resource limits,
narrow path allowlists, read-only test inputs, and explicit network policy.
Do not expose host credentials, sockets, home directories, broad mounts or
physical block devices by default. Begin without TSI or host socket forwarding.

## Incus relationship

Incus remains the supported lifecycle manager for the toolkit's macOS VMs,
using Incus's QEMU VM path. libkrun is a candidate sibling microVM provider
for Linux workloads; the toolkit may coordinate both through a provider-neutral
CLI, but that does not make libkrun instances Incus-managed instances.

A true Incus-native libkrun backend would require a separately designed,
reviewed Incus extension or upstream driver. Do not simulate Incus ownership
by wrapping libkrun commands or by nesting a KVM-enabled workload in an Incus
container without a separate threat model and host qualification.

## Adding libkrun support

A future implementation should:
1. Wire the new backend contract to a separately characterized QEMU adapter.
2. Preserve QEMU as the default and explicit fallback.
3. Add a pinned, opt-in libkrun adapter using the official C or Rust API.
4. Test lifecycle, cleanup, storage immutability, device/path denial,
   network isolation, resource limits and supported host matrices.
5. Record exact upstream revisions, API/ABI, libkrunfw ABI, licenses,
   build evidence and runtime qualification.

No libkrun dependency, binary, system service or host configuration is
installed by this change.
