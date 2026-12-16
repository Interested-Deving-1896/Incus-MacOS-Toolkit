#!/usr/bin/env bash
# SPDX-License-Identifier: GPL-3.0-or-later
set -euo pipefail

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cli="${repo_root}/macos-vm/cli/imt.sh"
tmp="$(mktemp -d)"
trap 'rm -rf "${tmp}"' EXIT

mkdir -p "${tmp}/bin"
cat > "${tmp}/bin/incus" <<'MOCK'
#!/usr/bin/env bash
printf '%s\n' "$*" >> "${IMT_TEST_INCUS_LOG}"
case "${1:-}" in
  version) echo "6.0 (mock)" ;;
  info) exit 0 ;;
  *) echo "unexpected Incus command: $*" >&2; exit 90 ;;
esac
MOCK
cat > "${tmp}/bin/qemu-system-aarch64" <<'MOCK'
#!/usr/bin/env bash
exit 0
MOCK
chmod +x "${tmp}/bin/incus" "${tmp}/bin/qemu-system-aarch64"

export IMT_CONFIG_FILE=/dev/null
export IMT_STORAGE_POOL=default
export IMT_TEST_INCUS_LOG="${tmp}/incus.log"
export PATH="${tmp}/bin:/usr/bin:/bin"

bash -n "${cli}"
bash "${cli}" help >"${tmp}/help.out"
grep -q 'ios         Inspect the experimental Incus-native iOS/XNU research lane' "${tmp}/help.out"
bash "${cli}" completion bash >"${tmp}/bash-completion"
grep -q 'profile preflight help' "${tmp}/bash-completion"
bash "${cli}" completion zsh >"${tmp}/zsh-completion"
grep -q "ios) _values 'subcommand' profile preflight help" "${tmp}/zsh-completion"
bash "${cli}" completion fish >"${tmp}/fish-completion"
grep -q "__fish_seen_subcommand_from ios" "${tmp}/fish-completion"
profile="$(bash "${cli}" ios profile)"
grep -q 'security.privileged: "false"' <<<"${profile}"
grep -q 'security.nesting: "false"' <<<"${profile}"
grep -q 'limits.memory: "8GiB"' <<<"${profile}"
! grep -q '/dev/kvm' <<<"${profile}"
! grep -q 'security.privileged: "true"' <<<"${profile}"

bash "${cli}" ios preflight >"${tmp}/preflight.out"
grep -q 'Docker runtime: excluded' "${tmp}/preflight.out"
grep -q 'KVM device exposure: disabled' "${tmp}/preflight.out"
grep -q 'Incus daemon is reachable' "${tmp}/preflight.out"
grep -q '^version$' "${IMT_TEST_INCUS_LOG}"
grep -q '^info$' "${IMT_TEST_INCUS_LOG}"
! grep -Eq 'launch|init|start|stop|delete|profile' "${IMT_TEST_INCUS_LOG}"

echo "iOS CLI smoke tests passed (profile generation + read-only preflight)."
