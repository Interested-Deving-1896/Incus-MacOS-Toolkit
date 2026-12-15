#!/usr/bin/env python3
"""Dependency-free checks for the iOS provisioning qualification lock template."""
import json
import re
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
SCHEMA = ROOT / "ios" / "provisioning" / "qualification-lock.schema.json"
LOCK = ROOT / "ios" / "provisioning" / "qualification-lock.example.json"

schema = json.loads(SCHEMA.read_text(encoding="utf-8"))
lock = json.loads(LOCK.read_text(encoding="utf-8"))

assert schema["$schema"].endswith("/draft/2020-12/schema")
assert lock["schema_version"] == 1
assert lock["platform"] == "ios"
assert lock["provider"] == "incus-qemu-xnu"
assert lock["target"]["distribution"] == "ubuntu"
assert lock["target"]["release"] == "24.04"

# Unmeasured provenance stays explicitly empty; no guessed image, apt snapshot,
# package versions, source revisions, or QEMU version may be represented as fact.
assert lock["image"]["fingerprint"] is None
assert lock["package_source"]["snapshot_uri"] is None
assert lock["package_source"]["snapshot_date"] is None
assert lock["package_source"]["package_versions"] == {}
assert lock["toolchain"]["qemu_system_arm_version"] is None
assert lock["toolchain"]["qemu_binary_architecture"] == "unknown"
for key in ("xnu_revision", "qemu_revision"):
    assert lock["source"][key] is None
assert lock["qualification"]["status"] == "not-qualified"
assert lock["qualification"]["runtime_boot"] == "not-run"
assert lock["qualification"]["evidence_revision"] is None

# Schema guard: runtime-qualified evidence must be revision-bound and boot-passed.
gate = schema["allOf"][0]
assert gate["if"]["properties"]["qualification"]["properties"]["status"]["const"] == "runtime-qualified"
required_evidence = gate["then"]["properties"]
assert required_evidence["qualification"]["properties"]["runtime_boot"]["const"] == "passed"
assert required_evidence["qualification"]["properties"]["evidence_revision"]["pattern"] == "^[a-f0-9]{40}$"
assert required_evidence["image"]["properties"]["fingerprint"]["pattern"] == "^[a-f0-9]{64}$"
assert required_evidence["package_source"]["properties"]["package_versions"]["minProperties"] == 1
assert required_evidence["toolchain"]["properties"]["qemu_binary_architecture"]["const"] == "aarch64"
assert required_evidence["source"]["properties"]["xnu_revision"]["pattern"] == "^[a-f0-9]{40}$"
assert required_evidence["source"]["properties"]["qemu_revision"]["pattern"] == "^[a-f0-9]{40}$"

print("iOS qualification lock smoke tests passed (unqualified template remains fail-closed).")
