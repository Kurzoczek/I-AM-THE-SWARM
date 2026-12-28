#!/usr/bin/env bash
# Użycie: scripts/build-rpm.sh <swarm-core dla Linuksa> <x86_64|aarch64> <wersja> [folder z llama.cpp]
# Paczka dla Fedory, openSUSE, RHEL i pochodnych (wymaga rpmbuild).
set -euo pipefail
BIN="$1"; ARCH="$2"; VER="${3:-0.0.0}"; LLAMA="${4:-}"
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
TOP="$(mktemp -d)"; STAGE="$TOP/stage"
"$ROOT/scripts/stage-linux.sh" "$BIN" "$STAGE" "$LLAMA"
mkdir -p "$TOP/SPECS" "$TOP/RPMS"
{
cat <<SPEC
Name: iamtheswarm
Version: ${VER}
Release: 1
Summary: I am THE SWARM – klaster obliczeniowy z Twoich urządzeń
License: LicenseRef-I-am-THE-SWARM
URL: https://github.com/repositories/1481436638
AutoReqProv: no
Recommends: python3-pyqt6
%global debug_package %{nil}
%global __os_install_post %{nil}
%define _build_id_links none

%description
Łączy komputery i telefony w sieci Wi-Fi w jeden rój: rozdziela zadania
(czat LLM, obrazy, mowa, muzyka, usługi), przenosi pracę przy awarii urządzenia.

%install
cp -a ${STAGE}/. %{buildroot}/

%files
/usr/lib/iamtheswarm
/usr/bin/iamtheswarm
/usr/bin/iamtheswarm-tray
/etc/xdg/autostart/iamtheswarm-tray.desktop
/usr/share/applications/iamtheswarm.desktop
/usr/lib/systemd/user/iamtheswarm.service
/usr/lib/systemd/system/iamtheswarm-update.path
/usr/lib/systemd/system/iamtheswarm-update.service
/usr/share/icons/hicolor/256x256/apps/iamtheswarm.png

%post
SPEC
sed '1d' "$ROOT/linux/postinst"
echo
echo "%preun"
echo 'if [ "$1" = 0 ]; then set -- remove; fi'
sed '1d' "$ROOT/linux/prerm"
} > "$TOP/SPECS/iamtheswarm.spec"
rpmbuild --define "_topdir $TOP" --target "$ARCH" -bb "$TOP/SPECS/iamtheswarm.spec" >/dev/null
mkdir -p "$ROOT/dist"
cp "$TOP"/RPMS/*/*.rpm "$ROOT/dist/"
ls "$TOP"/RPMS/*/
