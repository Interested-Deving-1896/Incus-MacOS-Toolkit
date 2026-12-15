# Incus iOS/XNU toolchain profile

This directory contains a conservative, operator-applied provisioning profile and
an explicit qualification-lock template for the local iOS/XNU research lane.

## Scope

`incus-profile.yaml` describes an Ubuntu 24.04 cloud system container with a
bounded CPU/memory allocation and a baseline QEMU AArch64 development toolchain.
Cloud-init installs distribution packages only after an operator deliberately
creates an instance using an image and this profile.

The profile is not a complete or qualified XNU build environment. It does not
fetch XNU, build QEMU, fetch Apple firmware/IPSW files, create users or SSH
credentials, publish ports, mount host paths, expose KVM, enable privileged mode,
or enable nesting. QEMU's availability does not establish that the XNU target
boots or that the host supports the required emulation/performance.

## Operator prerequisites

Before applying this profile:

1. Review the profile and package list for the target distribution and release.
2. Select an Ubuntu 24.04 cloud image from a trusted Incus image source and pin
   its immutable fingerprint in the operator's deployment record. Do not rely
   on a mutable alias for reproducible qualification.
3. Confirm that the Incus storage pool and the `incusbr0` network exist, or
   edit the profile to use operator-approved local resources.
4. Confirm package availability for the selected image architecture and record
   the package repository snapshot/date. The profile currently uses normal
   distribution repositories, so package versions are not yet locked.
5. Review network egress and resource limits. No inbound SSH/GDB port is opened
   by this profile.

The toolkit intentionally does not apply the profile, select an image, create,
start, stop, or delete an instance. Those lifecycle actions remain explicit
operator operations and are not part of ordinary CI.

## Qualification lock

- `qualification-lock.schema.json` defines a machine-readable record for the
  image fingerprint, apt snapshot, exact package versions, QEMU version and
  architecture, XNU/QEMU source revisions, and runtime evidence.
- `qualification-lock.example.json` is deliberately unqualified: unknown
  values remain null or empty and runtime boot remains `not-run`.
- A record may claim `runtime-qualified` only with a passed boot result and a
  40-character evidence revision. The schema does not make an empty template
  evidence of reproducibility or a successful boot.

Populate a copy only from observed values on a disposable, supported ARM64
Linux/Incus host. Do not invent a cloud-image fingerprint, package snapshot,
package versions, source revisions, or runtime result.

## Reproducibility status

The profile makes the initial package set declarative, but it is not yet a
bit-for-bit reproducible build: the image fingerprint and apt repository
snapshot are operator inputs, and package versions are not pinned. A later
qualification step must lock those inputs, verify the QEMU version and binary
architecture, and produce revision-bound evidence from a disposable ARM64
Linux/Incus host.

## Runtime boundary

- Incus owns the system-container lifecycle.
- QEMU runs inside the system container; the container is not an iOS guest.
- No KVM device is configured. Software emulation is the only assumed mode.
- KVM acceleration requires a separate security review and explicit authorization.
- Corellium remains a separate remote provider and is not contacted by this profile.
- Docker CLI, daemon, Compose, Dockerfiles, and nested Docker are not used.
- Apple proprietary artifacts must be supplied by the operator with lawful access;
  they are never downloaded or stored by this provisioning profile.


A `runtime-qualified` record must include passed boot evidence tied to a 40-character commit SHA, an immutable image fingerprint, a dated package snapshot with exact package versions, an observed AArch64 QEMU toolchain version, and pinned XNU/QEMU source revisions.
