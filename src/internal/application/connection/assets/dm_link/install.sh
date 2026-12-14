#!/usr/bin/env bash
# Connection package launcher for a Raspberry Pi (DM Link side).
#
# The installer itself ships inside the software zip next to this file, so it
# always matches the version it installs. This script only unpacks that zip
# and hands over. All arguments are passed through, for example:
#   sudo ./install.sh                     (menu)
#   sudo ./install.sh --install all --yes
#   sudo ./install.sh --status
set -euo pipefail

here="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
prefix="[mavlink-device-agent-package]"

die() {
  printf '%s ERROR: %s\n' "${prefix}" "$*" >&2
  exit 1
}

if [[ "${EUID}" -ne 0 ]]; then
  command -v sudo >/dev/null 2>&1 || die "root required; run this script as root"
  exec sudo -- bash "${here}/$(basename -- "${BASH_SOURCE[0]}")" "$@"
fi

zips=()
for f in "${here}"/mavlink-device-agent-*.zip; do
  [[ -f "${f}" ]] && zips+=("${f}")
done
if [[ ${#zips[@]} -eq 0 ]]; then
  die "no mavlink-device-agent-*.zip next to this script. The package was created before any agent software was uploaded to Management; upload it and create the package again."
fi
if [[ ${#zips[@]} -gt 1 ]]; then
  die "expected exactly one mavlink-device-agent-*.zip in ${here}; found ${#zips[@]}"
fi
zip_path="${zips[0]}"

work="$(mktemp -d "${TMPDIR:-/tmp}/mavlink-device-agent-package.XXXXXX")"
cleanup() {
  # Never let a failed cleanup replace the installer's exit status.
  case "${work}" in
    */mavlink-device-agent-package.*) rm -rf -- "${work}" || true ;;
  esac
}
trap cleanup EXIT

# unzip is not part of Raspberry Pi OS Lite; python3 always is.
if command -v unzip >/dev/null 2>&1; then
  unzip -q "${zip_path}" -d "${work}" || die "failed to extract $(basename -- "${zip_path}")"
elif command -v python3 >/dev/null 2>&1; then
  python3 -m zipfile -e "${zip_path}" "${work}" || die "failed to extract $(basename -- "${zip_path}")"
else
  die "need unzip or python3 to extract $(basename -- "${zip_path}")"
fi

installer="${work}/installer/install.sh"
if [[ ! -f "${installer}" ]]; then
  die "$(basename -- "${zip_path}") has no installer/install.sh. It is an agent package older than 0.2.0; upload a current agent package to Management and create the package again."
fi

# Not exec: the temp directory must be removed after the installer returns.
set +e
bash "${installer}" --package-dir "${here}" "$@"
code=$?
set -e
exit "${code}"
