# External macOS, XNU, and Linux compatibility component assimilation

## Purpose and policy

This catalog evaluates the requested repositories as candidate dependencies, references, or research inputs for Incus-MacOS-Toolkit and xnulinux. It is an architecture/provenance record, not an instruction to clone and execute every project.

Preserve each project as an independently versioned upstream repository. Prefer immutable reviewed references and small adapters over copying source or adding every project as a recursive submodule. Every adopted component needs an exact revision, source/license provenance, target platform and architecture, build/test evidence, and an owning subsystem.

The Incus/QEMU macOS VM, host-native xnulinux, and a future macOS-native compatibility environment are distinct execution models. Incus does not manage xnulinux host kernel modules. A Linux compatibility layer running as ordinary macOS processes is not a Linux VM and is not xnulinux.

## Candidate disposition

| Repository | Observed purpose | Recommended disposition |
|---|---|---|
| [macos-linux-compat-headers](https://github.com/Interested-Deving-1896/macos-linux-compat-headers) | FreeBSD-derived Linux compatibility headers for porting apps to macOS | Selective compile-time reference; audit provenance, namespace collisions and per-file licenses before use. Toolkit compat layer. |
| [MachDump](https://github.com/Interested-Deving-1896/MachDump) | Small C Mach-O header dumper; README says x86/x86_64 and omits ARM64/FAT | Diagnostic prototype; add bounds checks and arm64/arm64e/universal tests before support. |
| [AppleALC-Scrub](https://github.com/Interested-Deving-1896/AppleALC-Scrub) | Dynamically reroutes AppleHDA layouts | Optional host-specific audio research; require OS/codec/layout/license evidence. No automatic patching. |
| [UFSonMacOS](https://github.com/Interested-Deving-1896/UFSonMacOS) | Attempt to port FreeBSD UFS to macOS | Filesystem research only until correctness, recovery, read-only mode, fuzzing and licensing pass. |
| [MacRootKit](https://github.com/Interested-Deving-1896/MacRootKit) | Research toolkit whose description advertises kernel R/W, hooks, fuzzing and injection | Quarantined security reference. Do not build, load, package or expose kernel-write/injection primitives in normal paths. |
| [KextRW](https://github.com/Interested-Deving-1896/KextRW) | KEXT exposing virtual/physical kernel R/W, allocation and call primitives | Quarantined; no build/load integration or privileged profile. |
| [macOS-rootkit](https://github.com/Interested-Deving-1896/macOS-rootkit) | Rootkit scaffold describing DKOM hiding, launchd unlinking, privilege escalation, injection and log cleaning | Exclude executable integration; threat-model/detection reference only. |
| [apple_internal_sdk](https://github.com/Interested-Deving-1896/apple_internal_sdk) | Guessed/reverse-engineered private Apple SDK headers | Research-only. Never present guessed declarations as stable/public ABI; isolate and verify lawful public sources. |
| [hyfervisor](https://github.com/Interested-Deving-1896/hyfervisor) | Apple Silicon macOS live-kernel debugger / VM tooling; README documents AMFI/security changes | Separate host research tool. Do not automate SIP/AMFI, recovery or boot-argument changes. |
| [IOKernelRW](https://github.com/Interested-Deving-1896/IOKernelRW) | KEXT exposing virtual and physical kernel memory R/W | Quarantined; no build/load or privileged workflow integration. |
| [tinyhook](https://github.com/Interested-Deving-1896/tinyhook) | macOS/iOS inline, symbol and Objective-C hooking | Optional isolated instrumentation reference; no hooking/injection in normal workloads. |
| [inspector](https://github.com/Interested-Deving-1896/inspector) | Apple Silicon KEXT/client exposing kernel R/W/call and debugger bridge | Quarantined; no default build, load, network exposure or debugger backend. |
| [libkrun](https://github.com/libkrun/libkrun) | Embedded VMM using KVM on Linux and Hypervisor.framework on Apple Silicon macOS | High-value optional VMM candidate, not a current dependency. Evaluate as a separate provider; not an xnulinux host mechanism. |
| [libbsdmalloc](https://github.com/Interested-Deving-1896/libbsdmalloc) | BSD malloc/free compatibility wrappers over exported XNU allocator KPI | Candidate kext build dependency; validate XNU/KDK versions, symbols, allocator semantics and dual BSD/MIT notices. |
| [libsbuf](https://github.com/Interested-Deving-1896/libsbuf) | Kernel sbuf safe string-buffer API, depending on libbsdmalloc | Candidate low-level library; review allocator dependency, APSL/BSD licensing, bounds behavior and tests. |
| [libkext](https://github.com/Interested-Deving-1896/libkext) | Utility library for third-party macOS KEXTs | Candidate development library; review lifecycle, allocation, symbols and version compatibility. Not assumed portable to xnulinux. |
| [libcpuft](https://github.com/Interested-Deving-1896/libcpuft) | Kernel CPU identification/feature helpers for x86_64 and ARM64 | Capability-probe reference. BDFS remains canonical owner of normalized host/device profiles. |
| [MacKernelSDK](https://github.com/Interested-Deving-1896/MacKernelSDK) | macOS kernel headers/compatibility support targeting Sequoia-era XNU | Reference SDK candidate; pin release, map kernel versions and compare against matching KDK. |
| [llvm-project](https://github.com/Interested-Deving-1896/llvm-project) | Swift project's LLVM/Clang fork and release branch | Toolchain provenance candidate; not a generic XNU compiler drop-in. Evaluate branch policy against Apple/Xcode requirements. |
| [macOSdb](https://github.com/Interested-Deving-1896/macOSdb) | Catalog of components shipped across macOS/Xcode releases; scans local IPSW/Xcode archives | Useful read-only compatibility metadata. No automated firmware downloads. Preserve AGPL code vs CC-BY data distinction. |
| [procfs-ext](https://github.com/Interested-Deving-1896/procfs-ext) | Native macOS /proc KEXT and Linux-compatibility layer | Separate optional macOS subsystem; no automatic mount/load. Review kernel support, SIP requirements and privacy exposure. |
| [fhs](https://github.com/Interested-Deving-1896/fhs) | Native Linux-style filesystem hierarchy on macOS | Optional userspace compatibility module; avoid global root mutations; start user-owned/isolated. |
| [native_abi](https://github.com/Interested-Deving-1896/native_abi) | Experimental Linux ELF syscall translation on macOS using Hypervisor.framework | Research-only separate macOS-native compatibility lane; not a VM, container or xnulinux. |

## Architecture mapping

### Incus-MacOS-Toolkit

1. Keep Incus/QEMU as the explicit VM lifecycle backend.
2. Place Mach-O parsing, compatibility headers and macOS/Xcode release metadata behind unprivileged tools in compat or a diagnostics package.
3. Evaluate libkrun behind a provider-neutral VMM interface. Do not replace Incus or claim compatibility until host/guest matrix and security review pass.
4. Keep UFS/FHS experiments separate from production storage paths. Begin with read-only offline image tests.
5. Treat AppleALC-Scrub and hardware components as optional host-specific integrations.
6. Keep KEXT/private-SDK work in a separately gated macOS development profile.

### xnulinux

xnulinux is an ARM64 Linux-hosted XNU subsystem with its own hosted-kernel/FKI design. Most macOS KEXT repositories here are not drop-in xnulinux modules: they target Apple's native XNU KEXT/KPI environment, KDK headers, entitlements and macOS security policy. Do not add them to xnulinux module build/load paths.

Potentially reusable material is limited to algorithms, data definitions, test vectors or capability facts after porting and license review. libcpuft may inform BDFS capability detection. Allocator/string libraries are relevant only if a concrete compatible consumer and ABI mapping are demonstrated. libkrun is a separate VMM option and does not host xnulinux's kernel module.

### Shared dependency and evidence contract

BDFS remains the canonical owner of host/device capability profiles and qualification evidence. Each adopted component must record repository URL, immutable revision, upstream/fork relationship, license/NOTICE obligations, supported OS/architecture/kernel/API range, privileges/entitlements/device access, threat model, tests and environment, and exact evidence revision.

Use explicit status values: not-evaluated, reference-only, candidate, qualified or rejected. Unknown is not supported. A source checkout, successful compile or static smoke test is not runtime qualification.

## Security and operational gates

- No rootkit, stealth, log-cleaning, privilege-escalation, process-hiding, arbitrary kernel write/call, physical-memory write or injection feature may be built, loaded, packaged or exposed by default.
- No automatic SIP/AMFI reduction, recoveryOS action, boot-argument change, KEXT approval, kernel module load or host security-policy mutation.
- No broad host mounts, privileged Incus container, KVM/device passthrough or network debugger listener without a separately reviewed, explicitly opted-in lab profile.
- Run untrusted parsers against disposable, non-privileged inputs; add malformed-file fuzzing and resource limits.
- Never download or redistribute Apple firmware, IPSWs, proprietary SDKs, system disks, trust caches or credentials. Require operator-provided lawful inputs and verify hashes where available.
- Preserve upstream licenses, notices, provenance and copyleft obligations. The toolkit license does not relicense submodules or external components.

## Staged implementation

1. Catalog/provenance (this change).
2. Low-risk diagnostics: independent Mach-O parser with arm64/FAT support, bounds checks and malformed-input tests; read-only macOSdb metadata.
3. Toolchain compatibility: MacKernelSDK/KDK and LLVM/Clang matrices; compile-only compatibility-header checks.
4. Provider evaluation: libkrun adapter prototype behind explicit feature flag, with no automatic host/device access.
5. Optional compatibility subsystems: FHS/procfs/native_abi and filesystem/audio work independently with opt-in, read-only defaults.
6. Kernel library qualification only when a concrete consumer exists and ABI/license/test evidence is complete.
7. Keep security research isolated; use threat-model references and defensive fixtures only.

## Validation status

This is a repository-level architecture assessment based on public descriptions and README documentation. No candidate was cloned, built, tested, fuzzed, ported, loaded or runtime-qualified. No submodules or executable dependencies are added. Security-sensitive projects are intentionally not integrated as executable components.
