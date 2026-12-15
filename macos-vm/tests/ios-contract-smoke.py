#!/usr/bin/env python3
"""Offline semantic smoke tests for the iOS provider contract and fixtures."""
import json
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
SCHEMA_PATH = ROOT / "ios" / "provider-contract.schema.json"
FIXTURE_DIR = ROOT / "ios" / "fixtures"

def load_json(path):
    with path.open(encoding="utf-8") as stream:
        return json.load(stream)

schema = load_json(SCHEMA_PATH)
assert schema["$schema"].endswith("/2020-12/schema")
assert schema["type"] == "object"
assert schema["additionalProperties"] is False

required = set(schema["required"])
expected_capabilities = {
    "boot", "console", "ssh", "gdb", "snapshots", "app_automation", "device_sensors"
}
capability_values = {"supported", "unsupported", "unknown"}
fixtures = sorted(FIXTURE_DIR.glob("*.json"))
assert {path.stem for path in fixtures} == {"incus-qemu-xnu", "corellium"}

for path in fixtures:
    item = load_json(path)
    assert required <= item.keys(), f"{path.name}: missing required top-level keys"
    assert item["schema_version"] == 1
    assert item["platform"] == "ios"
    assert set(item["capabilities"]) == expected_capabilities
    assert set(item["capabilities"].values()) <= capability_values
    assert set(item["architecture"]) == {"requested", "observed"}
    assert item["architecture"]["requested"] in {"aarch64", "x86_64", "unknown"}
    assert item["architecture"]["observed"] in {"aarch64", "x86_64", "unknown"}
    assert item["provider"] in {"incus-qemu-xnu", "corellium"}
    expected_model = (
        "incus-system-container-qemu"
        if item["provider"] == "incus-qemu-xnu"
        else "remote-virtual-device"
    )
    assert item["execution_model"] == expected_model
    assert isinstance(item["requirements"]["credentials_required"], bool)
    assert isinstance(item["evidence"], list)

# Unknown is deliberately not coerced into supported.
assert all(
    value == "unknown"
    for item in (load_json(path) for path in fixtures)
    for value in item["capabilities"].values()
)

print(f"iOS provider contract smoke tests passed ({len(fixtures)} fixtures).")
