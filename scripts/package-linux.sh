#!/usr/bin/env bash
set -euo pipefail

if [[ $# -ne 3 ]]; then
    printf 'Usage: %s BINARY VERSION OUTPUT_DIR\n' "$0" >&2
    exit 2
fi

binary="$1"
version="$2"
output_directory="$3"

if [[ ! -x "$binary" ]]; then
    printf 'Executable not found: %s\n' "$binary" >&2
    exit 1
fi

binary="$(realpath "$binary")"
mkdir -p "$output_directory"
temporary_directories=()
packages_built=0
cleanup() {
    for directory in "${temporary_directories[@]}"; do
        rm -rf "$directory"
    done
}
trap cleanup EXIT

if command -v dpkg-deb >/dev/null 2>&1; then
    deb_root="$(mktemp -d)"
    temporary_directories+=("$deb_root")
    mkdir -p "$deb_root/DEBIAN" "$deb_root/usr/bin"
    install --mode 0755 "$binary" "$deb_root/usr/bin/morse-trainer"
    mkdir -p "$deb_root/debian"
    printf 'Source: morse-trainer\n\nPackage: morse-trainer\nArchitecture: any\nDescription: Morse trainer\n' >"$deb_root/debian/control"
    dependencies="$(cd "$deb_root" && dpkg-shlibdeps -O -e usr/bin/morse-trainer)"
    rm -rf "$deb_root/debian"
    cat >"$deb_root/DEBIAN/control" <<EOF
Package: morse-trainer
Version: ${version}
Section: sound
Priority: optional
Architecture: amd64
Depends: ${dependencies#shlibs:Depends=}
Maintainer: Tom Masterson <kd7cyu@gmail.com>
Description: Cross-platform terminal Morse trainer
 Learn Morse characters, listen to QSOs, and practice copying them.
EOF
    dpkg-deb --build --root-owner-group "$deb_root" \
        "$output_directory/morse-trainer_${version}_amd64.deb"
    packages_built=$((packages_built + 1))
fi

if command -v rpmbuild >/dev/null 2>&1; then
    rpm_root="$(mktemp -d)"
    temporary_directories+=("$rpm_root")
    mkdir -p "$rpm_root/BUILD" "$rpm_root/RPMS" "$rpm_root/SOURCES" \
        "$rpm_root/SPECS" "$rpm_root/SRPMS"
    install --mode 0755 "$binary" "$rpm_root/SOURCES/morse-trainer"
    sed -e "s/@VERSION@/${version}/g" \
        packaging/rpm/morse-trainer.spec >"$rpm_root/SPECS/morse-trainer.spec"
    rpmbuild --define "_topdir $rpm_root" -bb "$rpm_root/SPECS/morse-trainer.spec"
    find "$rpm_root/RPMS" -type f -name '*.rpm' -exec cp {} "$output_directory/" \;
    packages_built=$((packages_built + 1))
fi

if (( packages_built == 0 )); then
    printf 'Neither dpkg-deb nor rpmbuild is available.\n' >&2
    exit 1
fi
