#!/usr/bin/env bash
set -euo pipefail

if [[ $# -ne 1 ]]; then
    printf 'Usage: %s BINARY\n' "$0" >&2
    exit 2
fi

binary="$1"
if [[ ! -x "$binary" ]]; then
    printf 'Executable not found: %s\n' "$binary" >&2
    exit 1
fi

output_directory="$(mktemp -d)"
trap 'rm -rf "$output_directory"' EXIT

./scripts/package-linux.sh "$binary" 0.0.0 "$output_directory"

if command -v dpkg-deb >/dev/null 2>&1; then
    deb="$output_directory/morse-trainer_0.0.0_amd64.deb"
    test -f "$deb"
    dpkg-deb -f "$deb" Package | grep -qx 'morse-trainer'
    dpkg-deb -f "$deb" Depends | grep -q 'libasound2'
    dpkg-deb -c "$deb" | grep -q './usr/bin/morse-trainer'
fi

if command -v rpm >/dev/null 2>&1 && compgen -G "$output_directory/*.rpm" >/dev/null; then
    rpm_file=("$output_directory"/*.rpm)
    rpm -qpR "${rpm_file[0]}" | grep -qx 'alsa-lib'
    rpm -qpl "${rpm_file[0]}" | grep -qx '/usr/bin/morse-trainer'
fi
