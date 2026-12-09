#!/usr/bin/env bash
set -euo pipefail

readonly REPOSITORY="tmasterson/morse-trainer"
readonly INSTALL_PATH="/usr/local/bin/morse-trainer"
version="${1:-latest}"

if [[ "$(uname -s)" != "Linux" ]]; then
    printf 'This installer supports Linux only.\n' >&2
    exit 1
fi

case "$(uname -m)" in
    x86_64|amd64)
        archive_name="morse-trainer-linux-amd64.tar.gz"
        ;;
    *)
        printf 'Unsupported Linux architecture: %s (only amd64 is packaged).\n' "$(uname -m)" >&2
        exit 1
        ;;
esac

run_as_root() {
    if [[ "${EUID}" -eq 0 ]]; then
        "$@"
    else
        if ! command -v sudo >/dev/null 2>&1; then
            printf 'This installer needs root privileges. Install sudo or run it as root.\n' >&2
            exit 1
        fi
        sudo "$@"
    fi
}

install_dependencies() {
    if command -v apt-get >/dev/null 2>&1; then
        run_as_root apt-get update
        run_as_root apt-get install --yes ca-certificates curl libasound2 tar
    elif command -v dnf >/dev/null 2>&1; then
        run_as_root dnf install --assumeyes ca-certificates curl alsa-lib tar
    elif command -v yum >/dev/null 2>&1; then
        run_as_root yum install --assumeyes ca-certificates curl alsa-lib tar
    elif command -v pacman >/dev/null 2>&1; then
        run_as_root pacman --sync --needed --noconfirm ca-certificates curl alsa-lib tar
    else
        printf 'Unsupported Linux package manager. Install ca-certificates, curl, ALSA runtime libraries, and tar manually.\n' >&2
        exit 1
    fi
}

if [[ "${version}" == "latest" ]]; then
    download_url="https://github.com/${REPOSITORY}/releases/latest/download/${archive_name}"
else
    download_url="https://github.com/${REPOSITORY}/releases/download/${version}/${archive_name}"
fi

install_dependencies

temporary_directory="$(mktemp -d)"
trap 'rm -rf "${temporary_directory}"' EXIT
archive_path="${temporary_directory}/${archive_name}"

printf 'Downloading Morse Trainer (%s)...\n' "${version}"
curl --fail --location --show-error --silent --output "${archive_path}" "${download_url}"
tar --extract --gzip --file "${archive_path}" --directory "${temporary_directory}"
run_as_root install --mode 0755 "${temporary_directory}/morse-trainer" "${INSTALL_PATH}"

printf 'Installed Morse Trainer to %s\n' "${INSTALL_PATH}"
