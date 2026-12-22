# xnulinux integration

## Purpose and relationship to the existing VM backend

Incus-MacOS-Toolkit supports two distinct macOS execution models:

- **Incus/QEMU VM (`macos-vm/`)**: a conventional virtual machine with its own virtual hardware and lifecycle managed through Incus.
- **xnulinux (`xnulinux/`)**: an ARM64 Linux-hosted XNU runtime. XNU runs as a hosted kernel module (`xnu.ko`) and uses the Foreign Kernel Interface (`fki.ko`) to access Linux-provided services.

The xnulinux repository is included as a Git submodule, not copied into this repository. This preserves upstream history and per-component licensing boundaries. Initialize it with:

```sh
git submodule update --init --recursive xnulinux
```

The parent repository pins the maintained fork at an immutable gitlink revision. Updating that pin is a reviewed dependency change, not an implicit fetch of the upstream default branch.

## Supported scope and prerequisites

Treat xnulinux as a **host-native ARM64 backend**, not as a general-purpose Incus guest type. The upstream project documents working configurations on an Apple Silicon Mac running an ARM64 Linux VM and on bare-metal NVIDIA DGX Spark. These are distinct hardware profiles and do not imply interchangeable GPU support.

The current reference requirements are:

- An ARM64 Linux host with Pointer Authentication (PAC / FEAT_PAuth), 4 KiB pages, and at least 16 GiB RAM, including the documented 8 GiB XNU memory reservation.
- A supported Linux kernel and matching kernel build headers for compiling `fki.ko` and `xnu.ko`.
- An operator-provided macOS installation/system disk and Apple-supplied components. Follow upstream's documented Mac/Xcode preparation workflow where required.
- GPU acceleration is device/backend-specific. The supported virtio-gpu Venus path and DGX Spark CPU-rendering path are not interchangeable; do not label CPU rendering as hardware acceleration.

Do not assume that xnulinux can be nested inside an Incus container or VM, or that it supports x86_64. The upstream portability model treats non-ARM64 architectures as research targets, not supported execution lanes. Do not automatically enable it on unsupported hosts. The existing Incus/QEMU path remains the default and independent fallback.

## Capability-driven host inventory and BDFS contract

The maintained xnulinux submodule includes a non-privileged host inventory helper:

```sh
python3 xnulinux/scripts/xnulinux-host-profile.py \
  --output /tmp/xnulinux-host-profile.json
```

It records host OS/distribution, kernel release and header location, CPU architecture/features, page size, memory, source revision, and inventory evidence. It does not load modules, reserve memory, change kernel settings, install packages, or prove that the host can build or boot XNU.

The emitted profile is deliberately `candidate`. Detection is not qualification. The helper requires or discovers a full 40-character source revision so evidence can be tied to the exact xnulinux checkout.

**BDFS owns the canonical host/device capability profile and qualification evidence contract.** xnulinux consumes that schema rather than creating a competing hardware inventory. Its `scripts/xnulinux/consume-bdfs-profile.py` validates a profile against the BDFS schema and binds it to the exact xnulinux source commit. Inventory mode accepts candidate profiles; build mode fails closed unless BDFS has independently qualified the profile and the ARM64 reference requirements (4 KiB pages, FEAT_PAuth, 16 GiB total RAM, 8 GiB XNU reservation, and matching kernel headers) are satisfied. This consumer is a gate, not a build executor.

The xnulinux repository's `Host Profile Preflight` workflow tests the inventory helper and profile consumer against the pinned BDFS schema. See the submodule's `docs/architecture-portability.md` and `docs/host-inventory-preflight.md` for ownership, architecture-expansion, and evidence requirements.

## Upstream build and runtime entry points

Run these only on a host satisfying the upstream prerequisites, and follow the upstream documentation for host-specific setup:

1. `xnulinux/scripts/vm-xnu-build.sh` — prepare the toolchain and build XNU.
2. `xnulinux/scripts/vm-xnu-rebuild.sh` — apply the hosted-kernel patches and build the kernel components.
3. `xnulinux/scripts/mk-macvm-disk.sh` — prepare a hosted system disk using the operator's own macOS installation.
4. `xnulinux/scripts/xnulinux-boot.sh` — build/load the modules and boot hosted macOS on the ARM64 Linux host.
5. `xnulinux/scripts/install-service.sh` — optionally install the upstream system service.

The toolkit's `make xnulinux-check` target verifies that the submodule is initialized and that the documented build/boot and capability-inventory entry points are present. It deliberately does not compile, insert, configure, or start kernel modules and does not run the upstream host-profile consumer (which requires the separately pinned BDFS schema and Python validator dependency).

## Integration boundaries

The integration is source/dependency, capability-contract, and documentation level:

- Keep `macos-vm/` and its Incus lifecycle unchanged.
- Keep xnulinux's build system, service management, kernel modules, and GPU bridge under upstream control.
- Keep BDFS as the canonical owner of host/device capability profiles and qualification evidence; xnulinux is a consumer.
- Do not make top-level `all`, `install`, or `test` targets build or load xnulinux modules implicitly.
- Do not share a system disk or mutable runtime state between the two backends.
- Any future common CLI must expose explicit backend selection and consume a revision-bound BDFS capability profile before proposing build or runtime operations. It must not imply that Incus manages the hosted XNU process unless a tested Incus integration is added.
- FSA may orchestrate dependency reconciliation and evidence freshness, but must not bypass repository authorization or protected workflow gates.

## Licensing and redistribution

The toolkit's top-level GPL-3.0 license must not be interpreted as relicensing the xnulinux submodule. Upstream documents separate licensing for its components, including GPL-2.0-only FKI/Linux pieces and APSL-2.0 XNU-side pieces, with additional BSD/MIT components. Preserve the submodule and its license files intact; review the exact upstream license for any file before copying, patching, packaging, or redistributing it.

Do not commit Apple binaries, trust caches, credentials, or operator macOS disk images. KPort/build packaging must treat Apple-supplied artifacts and operator disks as external prerequisites, not redistributable outputs.

## Validation

From a clone with submodules initialized:

```sh
make xnulinux-check
```

This is a checkout/integration smoke check only. The submodule's own CI exercises its host-profile unit tests and BDFS profile consumer. A real runtime validation must still record the host kernel, headers, PAC support, page size, memory carve-out, module build/load result, boot result, storage/network behavior, GPU backend, stress behavior, and clean shutdown against the exact source and host-profile revisions. No live XNU boot is performed by this toolkit check.
