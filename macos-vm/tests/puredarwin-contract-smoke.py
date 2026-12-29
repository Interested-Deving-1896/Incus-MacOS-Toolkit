#!/usr/bin/env python3
"""Dependency-free semantic checks for the PureDarwin metadata contract."""
import json
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
CONTRACT = ROOT / "puredarwin" / "provider-contract.schema.json"
FIXTURE = ROOT / "puredarwin" / "fixtures" / "release-2026.12.json"

def load(path):
    with path.open(encoding="utf-8") as stream:
        return json.load(stream)

schema = load(CONTRACT)
item = load(FIXTURE)
assert schema["$schema"].endswith("/2020-12/schema")
assert schema["additionalProperties"] is False
assert item["schema_version"] == 1
assert item["platform"] == "puredarwin"
assert item["source"]["repository"] == "https://github.com/PureDarwin/PureDarwin"
assert len(item["source"]["revision"]) == 40
assert item["source"]["build_system"] == "nix"
assert item["release"]["darwin_version"] == "25.5.0"
assert item["release"]["xnu_source"] == "XNU 12377"
assert item["runtime"]["model"] == "qemu-xnu-vm"
assert item["runtime"]["orchestrator"] == "upstream-runner"
assert item["licensing"]["model"] == "mixed-component-licenses"
assert set(item["capabilities"].values()) == {"unknown"}
assert item["requirements"]["operator_image"] is True
assert item["requirements"]["kvm"] == "optional"

# Keep the three architectures distinct: XNU/QEMU, bare metal, and pdlinux.
models = set(schema["properties"]["runtime"]["properties"]["model"]["enum"])
assert models == {"qemu-xnu-vm", "bare-metal-xnu", "pdlinux-linux-kernel"}
assert "pdlinux-linux-kernel" != "qemu-xnu-vm"
assert schema["properties"]["runtime"]["properties"]["orchestrator"]["enum"] == [
    "upstream-runner", "incus-proposed", "operator-managed", "host-native"
]

print("PureDarwin contract smoke tests passed.")
