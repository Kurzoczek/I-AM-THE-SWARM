#!/bin/sh
# I am THE SWARM – instalacja w katalogu domowym (dowolna dystrybucja Linuksa, bez sudo).
# Użycie: ./install.sh            – instaluje i uruchamia
#         ./install.sh --usun     – odinstalowuje (dane roju zostają w ~/.local/share/iamtheswarm)
set -e
SRC="$(cd "$(dirname "$0")" && pwd)"
LIB="$HOME/.local/lib/iamtheswarm"
APPS="$HOME/.local/share/applications"
UNIT="$HOME/.config/systemd/user"
if [ "$1" = "--usun" ]; then
  systemctl --user disable --now iamtheswarm.service 2>/dev/null || true
  pkill -f "$LIB/swarm-core" 2>/dev/null || true
  rm -rf "$LIB" "$APPS/iamtheswarm.desktop" "$UNIT/iamtheswarm.service" "$HOME/.config/autostart/iamtheswarm-tray.desktop"
  echo "Odinstalowano. Dane roju: ~/.local/share/iamtheswarm"; exit 0
fi
pkill -f "$LIB/swarm-core" 2>/dev/null || true
mkdir -p "$LIB" "$APPS" "$UNIT" "$HOME/.config/autostart"
cp -a "$SRC/." "$LIB/"
chmod 755 "$LIB/swarm-core" "$LIB/iamtheswarm-tray"
cat > "$UNIT/iamtheswarm.service" <<UNIT
[Unit]
Description=I am THE SWARM – rdzeń roju
After=network-online.target

[Service]
ExecStart=$LIB/swarm-core -autostart
Restart=always
RestartPreventExitStatus=64
RestartSec=3
# przy ponownym uruchomieniu (np. po aktualizacji) silnik modeli i usługi działają dalej –
# rdzeń sam je zamyka, gdy aplikacja jest zatrzymywana na dobre
KillMode=process

[Install]
WantedBy=default.target
UNIT
cat > "$APPS/iamtheswarm.desktop" <<DESK
[Desktop Entry]
Type=Application
Name=I am THE SWARM
Comment=Klaster obliczeniowy z Twoich urządzeń
Exec=xdg-open http://127.0.0.1:7700
Icon=$LIB/iamtheswarm.png
Categories=Network;
DESK
cat > "$HOME/.config/autostart/iamtheswarm-tray.desktop" <<DESK
[Desktop Entry]
Type=Application
Name=I am THE SWARM – ikona
Exec=$LIB/iamtheswarm-tray
Icon=$LIB/iamtheswarm.png
X-GNOME-Autostart-enabled=true
DESK
if command -v systemctl >/dev/null 2>&1 && systemctl --user show-environment >/dev/null 2>&1; then
  systemctl --user daemon-reload
  systemctl --user enable --now iamtheswarm.service
  systemctl --user restart iamtheswarm.service
else
  (nohup "$LIB/swarm-core" >/dev/null 2>&1 &)
  echo "Brak systemd użytkownika – dodaj $LIB/swarm-core do autostartu swojego środowiska."
fi
(nohup "$LIB/iamtheswarm-tray" >/dev/null 2>&1 &) || true
echo "Zainstalowano w $LIB. Panel: http://127.0.0.1:7700"
sleep 2; xdg-open http://127.0.0.1:7700 >/dev/null 2>&1 || true
