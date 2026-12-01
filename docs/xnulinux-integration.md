# xnulinux integration

## Purpose and relationship to the existing VM backend

Incus-MacOS-Toolkit supports two distinct macOS execution models:

- **Incus/QEMU VM (`macos-vm/`)**: a conventional virtual machine with its own virtual hardware and lifecycle managed through Incus.
- **xnulinux (`xnulinux/`)**: an optional ARM64 Linux-hosted XNU runtime. XNU is built as a hosted kernel module (`xnu.ko`) and uses the Foreign Kernel Interface (`fki.ko`) to access Linux-provided services.

The xnulinux repository is included as a Git submodule, not copied into this repository. This preserves upstream history and its per-component licensing boundaries. Initialize it with:

```sh
git submodule update --init --recursive xnulinux
```

## Supported scope and prerequisites

Treat xnulinux as an **experimental, host-native ARM64 backend**, not as a general-purpose Incus guest type.

The upstream project currently documents these requirements and constraints:

- An ARM64 Linux host with Pointer Authentication (PAC / FEAT_PAuth), 4 KiB pages, and at least 16 GiB RAM (8 GiB reserved for hosted XNU).
- A supported Linux kernel and matching kernel build headers for compiling `fki.ko` and `xnu.ko`.
- A separate Mac with Xcode for creating the macOS system disk and building the optional GPU components.
- A macOS installation/system disk supplied by the operator. This repository does not distribute Apple binaries or a macOS disk.
- GPU acceleration is platform/backend dependent. The upstream README documents CPU rendering on its DGX Spark setup and a virtio-gpu Venus path on a supported Apple Silicon Linux VM.

Do not assume that xnulinux can be nested inside an Incus container or VM, or that it supports x86_64. Do not automatically enable it on unsupported hosts. The existing Incus/QEMU path remains the default and independent fallback.

## Upstream build and runtime entry points

Run these only on a host satisfying the upstream prerequisites, and follow the upstream documentation for host-specific setup:

1. `xnulinux/scripts/vm-xnu-build.sh` — prepare the toolchain and build XNU.
2. `xnulinux/scripts/vm-xnu-rebuild.sh` — apply the hosted-kernel patches and build the kernel components.
3. `xnulinux/scripts/mk-macvm-disk.sh` — prepare a hosted system disk on the Mac using the operator's own macOS installation.
4. `xnulinux/scripts/xnulinux-boot.sh` — build/load the modules and boot hosted macOS on the ARM64 Linux host.
5. `xnulinux/scripts/install-service.sh` — optionally install the upstream system service.

The toolkit's `make xnulinux-check` target only verifies that the submodule is initialized and the documented build/boot scripts are present. It deliberately does not compile, insert, configure, or start kernel modules.

## Integration boundaries

The initial integration is source/dependency and documentation level:

- Keep `macos-vm/` and its Incus lifecycle unchanged.
- Keep xnulinux's build system, service management, kernel modules, and GPU bridge under upstream control.
- Do not make the top-level `all`, `install`, or `test` targets build or load xnulinux modules implicitly.
- Do not share a system disk or mutable runtime state between the two backends.
- Any future common CLI must expose explicit backend selection and perform host capability checks before execution. It must not imply that Incus manages the hosted XNU process unless a tested Incus integration is added.

## Licensing and redistribution

The toolkit's top-level GPL-3.0 license must not be interpreted as relicensing the xnulinux submodule. Upstream documents separate licensing for its components, including GPL-2.0-only FKI/Linux pieces and APSL-2.0 XNU-side pieces, with additional BSD/MIT components. Preserve the submodule and its license files intact; review the exact upstream license for any file before copying, patching, packaging, or redistributing it.

## Validation

From a clone with submodules initialized:

```sh
make xnulinux-check
```

This is a checkout/integration smoke check only. A real runtime validation must be performed separately on each supported ARM64 host and must record the host kernel, headers, PAC support, page size, memory carve-out, module build/load result, boot result, storage/network behavior, GPU backend, and clean shutdown. No live XNU boot is performed by this toolkit check.
