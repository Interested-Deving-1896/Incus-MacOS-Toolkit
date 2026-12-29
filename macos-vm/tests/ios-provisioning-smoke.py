#!/usr/bin/env python3
"""Dependency-free safety checks for the declarative iOS Incus profile."""
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
PROFILE = ROOT / "ios" / "provisioning" / "incus-profile.yaml"
README = ROOT / "ios" / "provisioning" / "README.md"

profile = PROFILE.read_text(encoding="utf-8")
readme = README.read_text(encoding="utf-8")

required = [
    'limits.cpu: "4"',
    "limits.memory: 8GiB",
    'boot.autostart: "false"',
    'security.privileged: "false"',
    'security.nesting: "false"',
    "cloud-init.user-data: |",
    "qemu-system-arm",
    "qemu-utils",
    "build-essential",
    "clang",
    "lld",
    "python3-venv",
    "libglib2.0-dev",
    "libpixman-1-dev",
    "libslirp-dev",
    "libfdt-dev",
    "libncurses-dev",
    "ca-certificates",
    "network: incusbr0",
]
for token in required:
    assert token in profile, f"provisioning profile missing {token!r}"

for forbidden in (
    'security.privileged: "true"',
    'security.nesting: "true"',
    "/dev/kvm",
    "raw.lxc",
    "disk:",
    "proxy:",
    "cloud-init.ssh",
):
    assert forbidden not in profile, f"unsafe profile directive found: {forbidden}"

assert "does not apply the profile" in readme
assert "immutable fingerprint" in readme
assert "not yet a" in readme and "bit-for-bit reproducible" in readme
assert "Docker" in readme and "not used" in readme

print("iOS Incus provisioning safety smoke tests passed.")
