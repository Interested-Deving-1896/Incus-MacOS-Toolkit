# PureDarwin platform integration

## Purpose and identity

PureDarwin is a distinct, community-developed operating system built from Apple's open-source Darwin releases. It is not Apple's macOS distribution, not RavynOS, not iOS, and not a virtualization provider. Keep its source tree, release cadence, licensing inventory, build pipeline, desktop, hardware targets, and qualification evidence independent.

Upstream:
- Repository: https://github.com/PureDarwin/PureDarwin
- Website and downloads: https://puredarwin.org/
- 2026.12 announcement: https://puredarwin.org/news/PureDarwin-2026-12-A-Fresh-Start.html
- 2026.12 release notes: https://puredarwin.org/handbook/release-notes/2026.12.html
- Handbook and roadmap: https://puredarwin.org/handbook/

The 2026.12 release (December 13, 2026) is built from upstream commit 24f00589e84cc911d6961633c03e34043744c4e5, uses Darwin 25.5.0 / XNU 12377, and reports macOS 26.5 to applications that query the compatibility version. That compatibility report must not be mistaken for Apple's macOS distribution or a guarantee that arbitrary macOS software works.

## Execution models: keep them distinct

| Model | Kernel / execution | Integration boundary | Current qualification in this toolkit |
|---|---|---|---|
| PureDarwin on QEMU | PureDarwin/XNU guest, QEMU machine emulation | Upstream Nix runner is the reference path; an Incus VM adapter is a future opt-in integration, not yet implemented | Upstream documents x86_64 QEMU boot and an ARM64 virt shell image; toolkit integration unqualified |
| PureDarwin on hardware | PureDarwin/XNU on supported physical hardware | Operator-managed bare-metal boot only; no toolkit disk-writing automation | Upstream reports x86_64 PCs and selected ARM64 hardware including ThinkPad X13s; support varies by board |
| pdlinux | PureDarwin userland/frameworks on the Linux kernel, with its own Mach service/runtime | Separate host-native Linux-kernel execution lane; any container packaging is a future experiment | Upstream describes the architecture and application demonstrations; no toolkit runtime qualification |
| xnulinux | XNU kernel hosted alongside/on Linux using its own kernel integration | Existing independent xnulinux/ subsystem | Preserve its separate source, build, hardware, and license requirements |

Do not describe pdlinux as XNU-on-Linux. Upstream explicitly distinguishes pdlinux (Darwin system/userland hosted on Linux), Brackish (a different compatibility approach), Darling (userspace XNU work), and xnulinux (XNU attached to Linux). Keep these projects separate and record their own revisions and licenses.

## Release and target facts

The 2026.12 release notes identify:
- x86_64 PCs/laptops as the main release target, with full, Wayland, minimal, and NVIDIA image flavours.
- x86_64 QEMU virtual machines, with upstream Nix runners nix run .#vm or .#kvm.
- ARM64 QEMU virt as a minimal shell image, not a desktop-qualified ARM64 VM.
- Lenovo ThinkPad X13s (ARM64) as a real-hardware target with Argon desktop and Wi-Fi.
- Orange Pi Zero 3/4, Jetson TX1, and other boards at varying bring-up maturity; do not promote a board to supported merely because code or a partial boot exists.

Images are fully installed disk images, not installers. The upstream release publishes checksums and a signed SHA256SUMS; verify the release signature and image checksum before any operator boot. Never infer that an upstream checksum is a toolkit-generated or toolkit-verified result.

The upstream build uses Nix. The 2026.12 announcement says the build no longer requires a supplied proprietary macOS SDK; it assembles its SDK from open-source headers in the tree plus project-maintained reconstructed headers/stubs. Preserve upstream's build instructions and do not introduce an Apple SDK download dependency.

## Toolkit integration plan

1. **Source and licensing inventory (offline first):** pin upstream repository and immutable commit; inspect submodules, LICENSES/, NOTICE, source archives, and component-level licensing. PureDarwin combines work from Apple open-source releases and multiple upstream projects; do not label the entire tree with a single SPDX license without a supported audit.
2. **Release/image metadata:** track release name, Darwin/XNU version, upstream commit, architecture, image flavour, published checksum, signature-verification state, and retrieval provenance. Keep downloaded images and unpacked disks outside Git.
3. **Nix build discovery:** record Nix version, flake inputs/lock, build target, host architecture, and build result. Start with upstream targets; do not rewrite or vendor the build system.
4. **QEMU qualification:** use disposable copies of operator-obtained verified images. Qualify x86_64 QEMU separately from ARM64 virt; distinguish KVM acceleration from software emulation. Do not assume the iOS QEMU setup is reusable for PureDarwin.
5. **Incus adapter (future, opt-in):** assess whether an Incus VM can import/boot the exact upstream disk image and reproduce the upstream machine/firmware/device configuration. PureDarwin is a VM guest, not an Incus system container. No automatic instance creation, image download, KVM passthrough, or host-device exposure is part of this documentation/contract slice.
6. **pdlinux research (separate):** assess the Linux-hosted runtime independently, with its own Linux kernel, architecture, filesystem, namespace/security, and application compatibility evidence. Do not call it an Incus container until a real supported packaging/runtime contract is demonstrated.
7. **Hardware qualification:** use a disposable machine and explicit operator approval for any disk writes. Record exact board/SoC, firmware, boot medium, device tree/ACPI, GPU/network/audio capabilities, and test revision.
8. **Orchestration:** expose provider-neutral status/evidence only after each adapter has deterministic offline tests. Keep lifecycle and failure semantics of QEMU, bare metal, pdlinux, Incus, and xnulinux distinct.

## Image integrity and safety

Follow the upstream release verification instructions:
- Verify SHA256SUMS.sig with the upstream release signing key / allowed-signers material.
- Verify each downloaded image against its published SHA-256.
- Preserve the original filename and embedded source commit; reject dirty or mismatched artifacts.
- Keep a clean master image and boot a disposable copy because the upstream QEMU runner writes to the image.
- Treat unstable Hydra builds as unsigned development artifacts, not release-equivalent images.

This toolkit must not silently download, redistribute, rewrite, or flash PureDarwin images. Do not use dd or write to a physical disk automatically. Do not inject credentials or secrets into images or source control. Do not bypass Secure Boot or claim it is a complete security boundary; the upstream release notes describe limitations in the 2026.12 implementation.

## License and attribution

PureDarwin's repository includes LICENSES/, NOTICE, and project-specific license documents. The release provides source archives for GPL/LGPL components. Audit and retain notices for each imported or redistributed component, including dependencies and driver code. PureDarwin's own contribution, upstream-derived code, and third-party components must remain distinguishable. No code is copied or vendored by this integration.

## Status

This change adds documentation and an offline metadata contract only. It does not build PureDarwin, download images, boot QEMU, create an Incus VM, run pdlinux, flash hardware, or qualify any target. Runtime capabilities remain unknown until tested against a pinned image and toolkit revision with retained evidence.
