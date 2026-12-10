# Changelog – I am THE SWARM

🇵🇱 [Polski](CHANGELOG.md) · 🇨🇳 [中文](CHANGELOG.zh.md) · 🇮🇳 [हिन्दी](CHANGELOG.hi.md) · 🇪🇸 [Español](CHANGELOG.es.md) · 🇫🇷 [Français](CHANGELOG.fr.md) · 🇺🇦 [Українська](CHANGELOG.uk.md)

Newest changes first. The first section goes automatically into every GitHub release description.

## 2026-12-10 – Windows: installer and the panel in the browser
- **`setup.exe` installer** for Windows (x64, ARM64, x86): no administrator rights, Start menu shortcut, optional desktop shortcut and autostart, uninstall in Settings → Apps. Swarm data stays on the disk. The portable version (ZIP) is still available.
- **The swarm panel opens in the default browser** instead of a separate window. The app runs in the background as a tray icon: double-click opens the panel, right-click shows the menu.
- The Windows app no longer needs Microsoft Edge WebView2.
- Settings → Apps shows the current version also after an update from the swarm.
- Every release description includes the changelog and the list of commits since the previous release.

## 2026-12-10 – A faster swarm (beta 48)
- The scheduler assigns jobs about 24× faster (0.07 ms instead of 1.72 ms per round with 8 devices and 400 jobs).
- The web panel changes only what changed on refresh – tables don't jump, expanded items stay expanded.
- Faster assembly of long chat answers, ping checks ports in parallel, less work for accounts and status.
- Fixes: the status bar no longer covers the update bar; a concurrency bug in the chat removed.
- New tests: 3000 recorded scheduler situations and a performance benchmark.

## 2026-12-09 – The swarm focuses on AI (beta 47)
- Removed container services (Jellyfin, torrents, Home Assistant, AdGuard, Syncthing, Vaultwarden, Immich, Cloudflare tunnel) with Podman, Docker and cloudflared installation, and file shares (NAS).
- Kept: chat, models, model cluster, memory and fine-tuning, web search, API, AI tools, result files, website from GitHub, AI routines, network tools.
- The panel is fully translated into English, Spanish, French, Ukrainian, Chinese and Hindi.

## 2026-12-05 – Model loading, languages, swarm memory (beta 44)
- Loading a large model (e.g. from a USB drive) is visible on the Dashboard, in Events, Jobs and Chat; the swarm waits for it instead of moving the job.
- The chat can show the model's "thinking".
- Updates "without asking", switched on from the coordinator for each device.
- App language choice (detects the system language): Polish, English, Chinese, Hindi, Spanish, French, Ukrainian.
- Works with the screen off.
- Swarm memory (RAG) and preparing data for fine-tuning (LoRA) – without sensitive data; web search for models.

Older changes: README.md → „Nowości w 0.7.1”.
