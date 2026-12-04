#!/bin/sh
# I am THE SWARM (macOS) – uruchamia rdzeń roju jako agenta użytkownika (launchd) i otwiera panel.
RES="$(cd "$(dirname "$0")/../Resources" && pwd)"
AGENT="$HOME/Library/LaunchAgents/pl.iamtheswarm.core.plist"
PANEL="http://127.0.0.1:7700"
if ! curl -s -m 2 "$PANEL/api/hello" >/dev/null 2>&1; then
  mkdir -p "$HOME/Library/LaunchAgents" "$HOME/Library/Logs"
  cat > "$AGENT" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
  <key>Label</key><string>pl.iamtheswarm.core</string>
  <key>ProgramArguments</key><array><string>/bin/sh</string><string>$RES/swarm-run.sh</string></array>
  <key>RunAtLoad</key><true/>
  <key>KeepAlive</key><dict><key>SuccessfulExit</key><false/></dict>
  <key>AbandonProcessGroup</key><true/>
  <key>StandardOutPath</key><string>$HOME/Library/Logs/IamTheSwarm.log</string>
  <key>StandardErrorPath</key><string>$HOME/Library/Logs/IamTheSwarm.log</string>
</dict></plist>
PLIST
  launchctl bootout "gui/$(id -u)/pl.iamtheswarm.core" 2>/dev/null
  launchctl bootstrap "gui/$(id -u)" "$AGENT" 2>/dev/null || launchctl load -w "$AGENT"
  i=0; while [ $i -lt 20 ] && ! curl -s -m 1 "$PANEL/api/hello" >/dev/null 2>&1; do sleep 0.5; i=$((i+1)); done
fi
open "$PANEL"
