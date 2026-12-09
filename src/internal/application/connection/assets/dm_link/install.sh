#!/usr/bin/env bash
# Install / manage mavlink-device-agent from a dm_link connection package folder.
set -euo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"

SERVICE_NAME="mavlink-device-agent"
UNIT_NAME="${SERVICE_NAME}.service"
INSTALL_ROOT="/etc/mavlink-device-agent"
CERTS_DIR="${INSTALL_ROOT}/certs"
CONFIG_PATH="${INSTALL_ROOT}/agent.yaml"
AGENT_USER="mavlink-agent"
AGENT_ZIP_GLOB="mavlink-device-agent-*.zip"
CHECKSUM_FILE="checksum.sha256"
AGENT_YAML="agent.yaml"
CA_PEM="ca.pem"
CLIENT_PEM="client.pem"
CLIENT_KEY="client.key"
LOG_PREFIX="[mavlink-device-agent-install]"
# Must be global: EXIT traps must not rely on function-locals under `set -u`.
INSTALL_TMPDIR=""

c_reset="" c_info="" c_ok="" c_warn="" c_err="" c_dbg=""
if [[ -t 2 ]]; then
  c_reset=$'\033[0m'
  c_info=$'\033[36m'
  c_ok=$'\033[32m'
  c_warn=$'\033[33m'
  c_err=$'\033[31m'
  c_dbg=$'\033[90m'
fi

log() {
  local level="$1"
  shift
  local color="${c_info}"
  case "${level}" in
    SUCCESS) color="${c_ok}" ;;
    WARNING) color="${c_warn}" ;;
    ERROR) color="${c_err}" ;;
    DEBUG) color="${c_dbg}" ;;
  esac
  printf '%s%s [%s]%s %s\n' "${color}" "${LOG_PREFIX}" "${level}" "${c_reset}" "$*" >&2
}

die() {
  log ERROR "$*"
  exit 1
}

require_root() {
  if [[ "${EUID}" -ne 0 ]]; then
    die "root required; re-run with: sudo ${BASH_SOURCE[0]}"
  fi
}

require_cmd() {
  local name="$1"
  if ! command -v "${name}" >/dev/null 2>&1; then
    die "required command not found: ${name}"
  fi
}

require_tools() {
  local cmd
  for cmd in unzip sha256sum openssl dpkg systemctl python3; do
    require_cmd "${cmd}"
  done
  if ! python3 -c 'import yaml' >/dev/null 2>&1; then
    die "python3 module 'yaml' not found (install python3-yaml)"
  fi
}

unit_exists() {
  systemctl cat "${UNIT_NAME}" >/dev/null 2>&1
}

service_running() {
  systemctl is-active --quiet "${SERVICE_NAME}" 2>/dev/null
}

require_unit() {
  if ! unit_exists; then
    die "systemd unit ${UNIT_NAME} not found; run Install first"
  fi
}

path_in_script_dir() {
  printf '%s/%s' "${SCRIPT_DIR}" "$1"
}

find_agent_zip() {
  local matches=()
  local f
  shopt -s nullglob
  for f in "${SCRIPT_DIR}"/${AGENT_ZIP_GLOB}; do
    matches+=("${f}")
  done
  shopt -u nullglob
  if [[ "${#matches[@]}" -eq 0 ]]; then
    die "missing agent archive matching ${AGENT_ZIP_GLOB} in ${SCRIPT_DIR}"
  fi
  if [[ "${#matches[@]}" -gt 1 ]]; then
    die "expected exactly one agent archive (${AGENT_ZIP_GLOB}); found ${#matches[@]}"
  fi
  printf '%s' "${matches[0]}"
}

require_input_files() {
  local missing=()
  local name
  for name in "${CHECKSUM_FILE}" "${AGENT_YAML}" "${CA_PEM}" "${CLIENT_PEM}" "${CLIENT_KEY}"; do
    if [[ ! -f "$(path_in_script_dir "${name}")" ]]; then
      missing+=("${name}")
    fi
  done
  local zip_path
  zip_path="$(find_agent_zip)" || return 1
  if [[ ! -r "${zip_path}" ]]; then
    missing+=("$(basename "${zip_path}")")
  fi
  if [[ "${#missing[@]}" -gt 0 ]]; then
    die "missing required input file(s): ${missing[*]}"
  fi
  printf '%s' "${zip_path}"
}

read_expected_checksum() {
  local path="$1"
  local raw
  # Bare 64-hex or sha256sum-style "hash  filename": take first field.
  raw="$(awk 'NF { print $1; exit }' "${path}" | tr -d ' \t\r\n')"
  if [[ ! "${raw}" =~ ^[0-9a-fA-F]{64}$ ]]; then
    die "${CHECKSUM_FILE}: expected 64 hex chars (SHA-256)"
  fi
  printf '%s' "$(printf '%s' "${raw}" | tr 'A-F' 'a-f')"
}

validate_zip() {
  local zip_path="$1"
  log INFO "validating zip archive: $(basename "${zip_path}")"
  if [[ ! -r "${zip_path}" ]]; then
    die "zip not readable: ${zip_path}"
  fi
  if ! unzip -t "${zip_path}" >/dev/null; then
    die "zip integrity check failed (unzip -t): $(basename "${zip_path}")"
  fi
  log SUCCESS "zip integrity ok"
}

validate_checksum() {
  local zip_path="$1"
  local checksum_path
  checksum_path="$(path_in_script_dir "${CHECKSUM_FILE}")"
  log INFO "validating checksum against ${CHECKSUM_FILE}"
  local expected actual
  expected="$(read_expected_checksum "${checksum_path}")"
  actual="$(sha256sum "${zip_path}" | awk '{ print $1 }')"
  if [[ "${actual}" != "${expected}" ]]; then
    die "checksum mismatch: expected ${expected}, got ${actual}"
  fi
  log SUCCESS "checksum ok"
}

validate_yaml() {
  local yaml_path="${1:-}"
  if [[ -z "${yaml_path}" ]]; then
    yaml_path="$(path_in_script_dir "${AGENT_YAML}")"
  fi
  log INFO "validating ${yaml_path}"
  python3 - "${yaml_path}" <<'PY'
import sys
import yaml

path = sys.argv[1]
try:
    with open(path, "r", encoding="utf-8") as fh:
        doc = yaml.safe_load(fh)
except Exception as exc:
    print(f"agent.yaml: invalid syntax: {exc}", file=sys.stderr)
    sys.exit(1)

if not isinstance(doc, dict):
    print("agent.yaml: root must be a mapping", file=sys.stderr)
    sys.exit(1)

def require_str(key):
    val = doc.get(key)
    if not isinstance(val, str) or not val.strip():
        print(f"agent.yaml: {key}: required non-empty string", file=sys.stderr)
        sys.exit(1)
    return val.strip()

def split_host_port(field, value):
    if value.count(":") < 1:
        print(f"agent.yaml: {field}: must be host:port", file=sys.stderr)
        sys.exit(1)
    host, sep, port = value.rpartition(":")
    if not sep or not host or not port:
        print(f"agent.yaml: {field}: must be host:port", file=sys.stderr)
        sys.exit(1)
    return host, port

for key in ("router", "server_name", "ca_file", "cert_file", "key_file", "id"):
    require_str(key)

router_host, _ = split_host_port("router", doc["router"].strip())
# bracket IPv6 host:port is allowed as host:port with colons inside []
if router_host.startswith("[") and not router_host.endswith("]"):
    print("agent.yaml: router: invalid host:port", file=sys.stderr)
    sys.exit(1)

link = doc.get("link")
if not isinstance(link, dict):
    print("agent.yaml: link: required mapping", file=sys.stderr)
    sys.exit(1)

mode = link.get("mode")
if not isinstance(mode, str) or not mode.strip():
    print("agent.yaml: link.mode: required non-empty string", file=sys.stderr)
    sys.exit(1)
mode = mode.strip()

if mode == "serial":
    device = link.get("device")
    if not isinstance(device, str) or not device.strip():
        print("agent.yaml: link.device: required non-empty string for serial", file=sys.stderr)
        sys.exit(1)
    baud = link.get("baud")
    if not isinstance(baud, int) or isinstance(baud, bool) or baud <= 0:
        print("agent.yaml: link.baud: required integer > 0 for serial", file=sys.stderr)
        sys.exit(1)
elif mode == "udp":
    address = link.get("address")
    if not isinstance(address, str) or not address.strip():
        print("agent.yaml: link.address: required non-empty string for udp", file=sys.stderr)
        sys.exit(1)
    ahost, _ = split_host_port("link.address", address.strip())
    udp_mode = link.get("udp_mode")
    if udp_mode not in ("client", "server"):
        print("agent.yaml: link.udp_mode: must be 'client' or 'server'", file=sys.stderr)
        sys.exit(1)
    if udp_mode == "server":
        loopback = {"127.0.0.1", "localhost", "::1"}
        host_check = ahost[1:-1] if ahost.startswith("[") and ahost.endswith("]") else ahost
        if host_check not in loopback:
            print("agent.yaml: link.address: udp server requires loopback host", file=sys.stderr)
            sys.exit(1)
else:
    print(f"agent.yaml: link.mode: unsupported value {mode!r} (serial|udp)", file=sys.stderr)
    sys.exit(1)

# identifier is optional Management metadata; ignore unless present and null-only nonsense
if "identifier" in doc and doc["identifier"] is None:
    print("agent.yaml: identifier: must not be null when present", file=sys.stderr)
    sys.exit(1)
PY
  log SUCCESS "agent.yaml ok"
}

openssl_cert_dates_ok() {
  local path="$1"
  local label="$2"
  if ! openssl x509 -in "${path}" -noout >/dev/null 2>&1; then
    die "${label}: not a valid X.509 PEM certificate"
  fi
  local now end_epoch start_epoch
  now="$(date +%s)"
  # Prefer -checkend when available; also enforce NotBefore.
  if ! openssl x509 -in "${path}" -noout -checkend 0 >/dev/null 2>&1; then
    die "${label}: certificate is expired or not yet valid"
  fi
  start_epoch="$(openssl x509 -in "${path}" -noout -startdate 2>/dev/null | sed 's/^notBefore=//' | xargs -I{} date -d '{}' +%s 2>/dev/null || true)"
  if [[ -n "${start_epoch}" && "${now}" -lt "${start_epoch}" ]]; then
    die "${label}: certificate not yet valid (NotBefore in the future)"
  fi
  end_epoch="$(openssl x509 -in "${path}" -noout -enddate 2>/dev/null | sed 's/^notAfter=//' | xargs -I{} date -d '{}' +%s 2>/dev/null || true)"
  if [[ -n "${end_epoch}" && "${now}" -gt "${end_epoch}" ]]; then
    die "${label}: certificate expired (NotAfter in the past)"
  fi
}

validate_certificates() {
  local ca client_pem client_key
  ca="$(path_in_script_dir "${CA_PEM}")"
  client_pem="$(path_in_script_dir "${CLIENT_PEM}")"
  client_key="$(path_in_script_dir "${CLIENT_KEY}")"
  log INFO "validating certificates"

  openssl_cert_dates_ok "${ca}" "${CA_PEM}"
  openssl_cert_dates_ok "${client_pem}" "${CLIENT_PEM}"

  if [[ ! -s "${client_key}" ]]; then
    die "${CLIENT_KEY}: empty or missing"
  fi
  if ! openssl pkey -in "${client_key}" -noout >/dev/null 2>&1 \
    && ! openssl rsa -in "${client_key}" -check -noout >/dev/null 2>&1 \
    && ! openssl ec -in "${client_key}" -check -noout >/dev/null 2>&1; then
    die "${CLIENT_KEY}: not a valid PEM private key"
  fi

  local cert_pub key_pub
  cert_pub="$(openssl x509 -in "${client_pem}" -pubkey -noout 2>/dev/null || true)"
  key_pub="$(openssl pkey -in "${client_key}" -pubout 2>/dev/null || true)"
  if [[ -z "${cert_pub}" || -z "${key_pub}" ]]; then
    die "unable to extract public keys for ${CLIENT_PEM}/${CLIENT_KEY} match check"
  fi
  if [[ "${cert_pub}" != "${key_pub}" ]]; then
    die "${CLIENT_PEM} public key does not match ${CLIENT_KEY}"
  fi

  log SUCCESS "certificates ok"
}

validate_all() {
  require_tools
  local zip_path
  zip_path="$(require_input_files)"
  validate_zip "${zip_path}"
  validate_checksum "${zip_path}"
  validate_yaml
  validate_certificates
  printf '%s' "${zip_path}"
}

list_serial_devices() {
  local matches=()
  local f
  shopt -s nullglob
  for f in /dev/ttyACM* /dev/ttyUSB*; do
    if [[ -e "${f}" ]]; then
      matches+=("${f}")
    fi
  done
  shopt -u nullglob
  if [[ "${#matches[@]}" -gt 0 ]]; then
    printf '%s\n' "${matches[@]}"
  fi
}

list_serial_by_id() {
  local links=()
  local f
  shopt -s nullglob
  for f in /dev/serial/by-id/*; do
    if [[ -e "${f}" ]]; then
      links+=("${f}")
    fi
  done
  shopt -u nullglob
  if [[ "${#links[@]}" -gt 0 ]]; then
    printf '%s\n' "${links[@]}"
  fi
}

usb_device_base() {
  local name="${1##*/}"
  printf '%s' "${name%-if[0-9][0-9]}"
}

# One USB device may expose several CDC interfaces (e.g. Pixhawk: -if00 MAVLink, -if02 console).
# Pick the -if00 interface of that device; stable by-id path survives ttyACM renumbering.
select_serial_by_id() {
  local links=("$@")
  local link base first_base=""
  for link in "${links[@]}"; do
    base="$(usb_device_base "${link}")"
    if [[ -z "${first_base}" ]]; then
      first_base="${base}"
    elif [[ "${base}" != "${first_base}" ]]; then
      die "multiple serial devices found: ${links[*]}; disconnect extras or leave exactly one, then retry"
    fi
  done

  if [[ "${#links[@]}" -eq 1 ]]; then
    if [[ "${links[0]}" =~ -if(0[1-9]|[1-9][0-9])$ ]]; then
      die "device ${first_base} exposes only ${links[0]}; its MAVLink interface -if00 is missing, reconnect the flight controller and retry"
    fi
    printf '%s' "${links[0]}"
    return 0
  fi
  for link in "${links[@]}"; do
    if [[ "${link}" == *-if00 ]]; then
      printf '%s' "${link}"
      return 0
    fi
  done
  die "device ${first_base} exposes ${#links[@]} serial interfaces without -if00: ${links[*]}; unplug the extra USB serial ports and retry"
}

detect_serial_device() {
  local links=()
  local devices=()
  local line

  while IFS= read -r line; do
    [[ -n "${line}" ]] || continue
    links+=("${line}")
  done < <(list_serial_by_id)
  if [[ "${#links[@]}" -gt 0 ]]; then
    log DEBUG "serial by-id links: ${links[*]}"
    select_serial_by_id "${links[@]}"
    return 0
  fi

  while IFS= read -r line; do
    [[ -n "${line}" ]] || continue
    devices+=("${line}")
  done < <(list_serial_devices)

  if [[ "${#devices[@]}" -eq 0 ]]; then
    die "no serial device found under /dev/serial/by-id, /dev/ttyACM* or /dev/ttyUSB*; connect the flight controller and retry"
  fi
  if [[ "${#devices[@]}" -gt 1 ]]; then
    die "multiple serial devices found: ${devices[*]}; disconnect extras or leave exactly one, then retry"
  fi
  printf '%s' "${devices[0]}"
}

fix_agent_yaml_owner() {
  local yaml_path="$1"
  if id -u "${AGENT_USER}" >/dev/null 2>&1; then
    chown "${AGENT_USER}:${AGENT_USER}" "${yaml_path}"
  else
    chown root:root "${yaml_path}"
  fi
  chmod 0640 "${yaml_path}"
}

# Detect the serial device (by-id preferred), keep link.baud from yaml, rewrite mode/device/baud.
resolve_serial_and_rewrite_agent_yaml() {
  local yaml_path="${1:-}"
  if [[ -z "${yaml_path}" ]]; then
    yaml_path="$(path_in_script_dir "${AGENT_YAML}")"
  fi
  if [[ ! -f "${yaml_path}" ]]; then
    die "agent yaml not found: ${yaml_path}"
  fi
  require_cmd python3
  if ! python3 -c 'import yaml' >/dev/null 2>&1; then
    die "python3 module 'yaml' not found (install python3-yaml)"
  fi

  log INFO "resolving serial device from OS into ${yaml_path}"

  local detected
  detected="$(detect_serial_device)"
  local baud
  baud="$(
    python3 - "${yaml_path}" <<'PY'
import sys
import yaml

path = sys.argv[1]
try:
    with open(path, "r", encoding="utf-8") as fh:
        doc = yaml.safe_load(fh)
except Exception as exc:
    print(f"agent.yaml: invalid syntax: {exc}", file=sys.stderr)
    sys.exit(1)

if not isinstance(doc, dict):
    print("agent.yaml: root must be a mapping", file=sys.stderr)
    sys.exit(1)

link = doc.get("link")
if not isinstance(link, dict):
    print("agent.yaml: link: required mapping", file=sys.stderr)
    sys.exit(1)

baud = link.get("baud")
if not isinstance(baud, int) or isinstance(baud, bool) or baud <= 0:
    print("agent.yaml: link.baud: required integer > 0", file=sys.stderr)
    sys.exit(1)

print(baud)
PY
  )" || die "failed to read link.baud from ${yaml_path}"

  if ! python3 - "${yaml_path}" "${detected}" "${baud}" <<'PY'
import sys
import yaml

path, device, baud_s = sys.argv[1], sys.argv[2], sys.argv[3]
try:
    baud = int(baud_s)
except ValueError:
    print("agent.yaml: link.baud: required integer > 0", file=sys.stderr)
    sys.exit(1)
if baud <= 0:
    print("agent.yaml: link.baud: required integer > 0", file=sys.stderr)
    sys.exit(1)

try:
    with open(path, "r", encoding="utf-8") as fh:
        doc = yaml.safe_load(fh)
except Exception as exc:
    print(f"agent.yaml: invalid syntax: {exc}", file=sys.stderr)
    sys.exit(1)

if not isinstance(doc, dict):
    print("agent.yaml: root must be a mapping", file=sys.stderr)
    sys.exit(1)

link = doc.get("link")
if not isinstance(link, dict):
    link = {}
link["mode"] = "serial"
link["device"] = device
link["baud"] = baud
doc["link"] = link

try:
    with open(path, "w", encoding="utf-8") as fh:
        yaml.safe_dump(doc, fh, default_flow_style=False, sort_keys=False, allow_unicode=True)
except Exception as exc:
    print(f"agent.yaml: failed to rewrite: {exc}", file=sys.stderr)
    sys.exit(1)
PY
  then
    die "failed to rewrite ${yaml_path} with detected serial device"
  fi

  validate_yaml "${yaml_path}"
  # Installed runtime config must stay readable by the agent user.
  if [[ "${yaml_path}" == "${CONFIG_PATH}" ]]; then
    fix_agent_yaml_owner "${yaml_path}"
  fi
  log SUCCESS "serial configured device=${detected} baud=${baud} path=${yaml_path}"
}

log_extracted_tree() {
  local dir="$1"
  local listing
  listing="$(find "${dir}" -mindepth 1 2>/dev/null | sed "s|^${dir}/||" | sort | head -n 50 || true)"
  if [[ -z "${listing}" ]]; then
    log WARNING "extract directory is empty: ${dir}"
    return 0
  fi
  log WARNING "extracted contents (first 50 paths):"
  while IFS= read -r line; do
    [[ -n "${line}" ]] || continue
    log WARNING "  ${line}"
  done <<<"${listing}"
}

# Prints the absolute .deb path on success. Returns non-zero on failure (does not exit).
find_deb_in_dir() {
  local dir="$1"
  local matches=()
  local f
  while IFS= read -r -d '' f; do
    # Ignore macOS resource-fork noise if present.
    case "${f}" in
      */__MACOSX/*|*/._*) continue ;;
    esac
    matches+=("${f}")
  done < <(find "${dir}" -type f -name '*.deb' -print0 2>/dev/null)

  if [[ "${#matches[@]}" -eq 0 ]]; then
    log_extracted_tree "${dir}"
    return 1
  fi
  if [[ "${#matches[@]}" -gt 1 ]]; then
    log ERROR "expected exactly one .deb inside agent zip; found ${#matches[@]}: ${matches[*]}"
    return 1
  fi
  printf '%s' "${matches[0]}"
}

install_certs_and_config() {
  log INFO "installing certs to ${CERTS_DIR}"
  mkdir -p "${CERTS_DIR}"
  install -m 0640 "$(path_in_script_dir "${CA_PEM}")" "${CERTS_DIR}/${CA_PEM}"
  install -m 0640 "$(path_in_script_dir "${CLIENT_PEM}")" "${CERTS_DIR}/${CLIENT_PEM}"
  install -m 0640 "$(path_in_script_dir "${CLIENT_KEY}")" "${CERTS_DIR}/${CLIENT_KEY}"
  chown -R "${AGENT_USER}:${AGENT_USER}" "${CERTS_DIR}"
  chmod 0750 "${CERTS_DIR}"
  chmod 0640 "${CERTS_DIR}"/*

  log INFO "installing ${AGENT_YAML} to ${CONFIG_PATH}"
  install -m 0640 "$(path_in_script_dir "${AGENT_YAML}")" "${CONFIG_PATH}"
  if id -u "${AGENT_USER}" >/dev/null 2>&1; then
    chown "${AGENT_USER}:${AGENT_USER}" "${CONFIG_PATH}"
  else
    chown root:root "${CONFIG_PATH}"
  fi
  chmod 0640 "${CONFIG_PATH}"
}

do_install() {
  require_root
  log INFO "starting Install"
  if service_running; then
    die "service ${SERVICE_NAME} is active (running); Stop it before Install"
  fi

  local zip_path
  zip_path="$(validate_all)"

  # Final device comes from the Pi OS; package yaml only carries config defaults.
  resolve_serial_and_rewrite_agent_yaml

  cleanup_install_tmp() {
    if [[ -n "${INSTALL_TMPDIR}" && -d "${INSTALL_TMPDIR}" ]]; then
      rm -rf "${INSTALL_TMPDIR}"
    fi
    INSTALL_TMPDIR=""
  }
  trap cleanup_install_tmp EXIT

  INSTALL_TMPDIR="$(mktemp -d /tmp/mavlink-device-agent-install.XXXXXX)"
  log INFO "extracting $(basename "${zip_path}") into ${INSTALL_TMPDIR}"
  if ! unzip -q "${zip_path}" -d "${INSTALL_TMPDIR}"; then
    die "failed to extract $(basename "${zip_path}")"
  fi

  local deb=""
  if ! deb="$(find_deb_in_dir "${INSTALL_TMPDIR}")"; then
    die "no .deb found inside $(basename "${zip_path}") after extract; upload a zip that contains exactly one .deb"
  fi
  log INFO "installing package: $(basename "${deb}")"
  if ! dpkg -i "${deb}"; then
    die "dpkg -i failed for $(basename "${deb}")"
  fi

  install_certs_and_config

  log INFO "reloading systemd and starting ${SERVICE_NAME}"
  systemctl daemon-reload || true
  systemctl enable "${SERVICE_NAME}" >/dev/null 2>&1 || true
  if ! systemctl start "${SERVICE_NAME}"; then
    die "systemctl start ${SERVICE_NAME} failed; see: journalctl -u ${SERVICE_NAME} -xe"
  fi
  if ! systemctl is-active --quiet "${SERVICE_NAME}"; then
    die "service ${SERVICE_NAME} is not active after start; see: journalctl -u ${SERVICE_NAME} -xe"
  fi
  systemctl --no-pager --full status "${SERVICE_NAME}" | head -n 20 || true
  log SUCCESS "Install complete"
  trap - EXIT
  cleanup_install_tmp
}

do_restart() {
  require_root
  require_unit
  if [[ ! -f "${CONFIG_PATH}" ]]; then
    die "installed config missing: ${CONFIG_PATH}; run Install first"
  fi
  # Re-detect serial on every Restart so device path stays correct after replug/renumber.
  resolve_serial_and_rewrite_agent_yaml "${CONFIG_PATH}"
  log INFO "restarting ${SERVICE_NAME}"
  if ! systemctl restart "${SERVICE_NAME}"; then
    die "systemctl restart ${SERVICE_NAME} failed; see: journalctl -u ${SERVICE_NAME} -xe"
  fi
  systemctl --no-pager --full status "${SERVICE_NAME}" | head -n 20 || true
  log SUCCESS "restart complete"
}

do_stop() {
  require_root
  require_unit
  log INFO "stopping ${SERVICE_NAME}"
  systemctl stop "${SERVICE_NAME}"
  log SUCCESS "stop complete"
}

do_logs() {
  require_unit
  log INFO "following journal for ${SERVICE_NAME} (Ctrl+C to return)"
  journalctl -u "${SERVICE_NAME}" -f || true
}

confirm_stop_and_remove() {
  cat <<EOF >&2

WARNING: StopAndRemove will:
  - stop and disable ${SERVICE_NAME}
  - purge the ${SERVICE_NAME} Debian package (dpkg --purge)
  - delete ${INSTALL_ROOT} (agent.yaml, certs, and related config)
  - delete package inputs next to this script:
      ${AGENT_YAML}, ${CA_PEM}, ${CLIENT_PEM}, ${CLIENT_KEY},
      ${CHECKSUM_FILE}, ${AGENT_ZIP_GLOB}

install.sh itself is kept. This cannot be undone.
EOF
  local answer
  read -r -p "Type YES to confirm StopAndRemove: " answer || true
  if [[ "${answer}" != "YES" ]]; then
    log WARNING "StopAndRemove cancelled"
    return 1
  fi
  return 0
}

remove_package_inputs() {
  log INFO "removing package input files from ${SCRIPT_DIR}"
  local name path
  for name in "${AGENT_YAML}" "${CA_PEM}" "${CLIENT_PEM}" "${CLIENT_KEY}" "${CHECKSUM_FILE}"; do
    path="$(path_in_script_dir "${name}")"
    if [[ -e "${path}" ]]; then
      rm -f "${path}"
      log INFO "removed ${name}"
    fi
  done
  local f
  shopt -s nullglob
  for f in "${SCRIPT_DIR}"/${AGENT_ZIP_GLOB}; do
    rm -f "${f}"
    log INFO "removed $(basename "${f}")"
  done
  shopt -u nullglob
}

package_known_to_dpkg() {
  dpkg-query -W "${SERVICE_NAME}" >/dev/null 2>&1
}

do_stop_and_remove() {
  require_root
  if ! confirm_stop_and_remove; then
    return 0
  fi

  log INFO "starting StopAndRemove"

  if unit_exists || service_running; then
    log INFO "stopping ${SERVICE_NAME}"
    systemctl stop "${SERVICE_NAME}" >/dev/null 2>&1 || true
    systemctl disable "${SERVICE_NAME}" >/dev/null 2>&1 || true
  else
    log WARNING "systemd unit ${UNIT_NAME} not found; continuing cleanup"
  fi

  if package_known_to_dpkg; then
    log INFO "purging package ${SERVICE_NAME}"
    if ! dpkg --purge "${SERVICE_NAME}"; then
      die "dpkg --purge ${SERVICE_NAME} failed"
    fi
  else
    log WARNING "package ${SERVICE_NAME} is not installed; skipping dpkg purge"
  fi

  if [[ -e "${INSTALL_ROOT}" ]]; then
    log INFO "removing ${INSTALL_ROOT}"
    rm -rf "${INSTALL_ROOT}"
  else
    log WARNING "${INSTALL_ROOT} already absent"
  fi

  remove_package_inputs

  systemctl daemon-reload >/dev/null 2>&1 || true
  log SUCCESS "StopAndRemove complete"
}

print_menu() {
  cat <<EOF >&2

${SERVICE_NAME} package menu
  1) Install
  2) Restart
  3) Logs
  4) Stop
  5) StopAndRemove
  6) Exit
EOF
}

main() {
  cd "${SCRIPT_DIR}"
  log INFO "script directory: ${SCRIPT_DIR}"
  while true; do
    print_menu
    local choice
    read -r -p "Select [1-6]: " choice || true
    case "${choice}" in
      1) do_install ;;
      2) do_restart ;;
      3) do_logs ;;
      4) do_stop ;;
      5) do_stop_and_remove ;;
      6) log INFO "exit"; exit 0 ;;
      *) log WARNING "invalid choice: ${choice:-}" ;;
    esac
  done
}

main "$@"
