# Changelog – I am THE SWARM

🇵🇱 [Polski](CHANGELOG.md) · 🇨🇳 [中文](CHANGELOG.zh.md) · 🇮🇳 [हिन्दी](CHANGELOG.hi.md) · 🇪🇸 [Español](CHANGELOG.es.md) · 🇫🇷 [Français](CHANGELOG.fr.md) · 🇺🇦 [Українська](CHANGELOG.uk.md)

Newest changes first. The first section goes automatically into every GitHub release description.

## 2026-12-28 – Source and release privacy
- Removed personal account identifiers from source, UI and installer metadata. The updater resolves the project by its stable repository ID and still verifies the source and SHA-256 of downloaded files.
- Added source and distribution file checks before publication. Historical release notes are available in the [archive](docs/RELEASE-HISTORY.md).

## 2026-12-19 – Model folders and tool imports
- Models and Devices share one default model store. Switching folders moves no files. Search and download folders remain independent.
- Improved Unicode paths and ZIP/JSON validation. Added copy verification, name conflict details and moves for individual Whisper GGML models from the previous store.
- **Check each model’s previous folder after importing or moving it.** Import keeps the original by design. A move can leave the source in place, for example after a name conflict. Verify the new model is complete and works before deleting anything. **Planned fix:** automatically check for and clearly report files left in the previous folder.

## 2026-12-10 – Quality, updates, logging (senior review)
- **Tests gate releases:** CI runs `go vet` and tests (with the race detector) before building – a failing test no longer reaches devices. Added a security scan (govulncheck, staticcheck, gosec).
- **Safer updates:** ed25519 signing independent of GitHub (verified before install; enabled with a key – see docs/AKTUALIZACJE.md), staged rollout with a “canary” (one bad build can’t cascade across the swarm) and a rollback to the previous version when a new one crash-loops.
- **Precise logging:** the “everything” level logs every request (who, result, size, time) and a full trace on a crash; secrets (keys, passwords) are masked. Set the level in the device settings.
- **Data format version:** config and swarm state carry a format number and migrations – different versions in the swarm won’t misread each other’s data.
- **Code tidy-up:** the auth model is written down and tested; the panel script moved out of `index.html` into its own file (2745 → 190 lines), with no behaviour change. Notes: docs/UWIERZYTELNIANIE.md, docs/ZAKRES.md.

## 2026-12-10 – Security, download list, update progress, failure resilience
- **Critical vulnerability fixed:** a website opened in a browser on a swarm device could send commands to the panel (CSRF) and run any program, or read the swarm key (DNS rebinding). Requests from other sites are now blocked, and “this device” rights work only at 127.0.0.1/localhost.
- HTML/SVG files opened in the preview are isolated – they cannot access the panel.
- Changing tool programs, folders, engine paths and the website requires the administrator role (an operator can no longer run any program).
- Panel security headers, stronger login, server timeouts, hidden website files no longer served. Report (Polish): [docs/AUDYT-BEZPIECZENSTWA.md](docs/AUDYT-BEZPIECZENSTWA.md).
- **Download list in the Models tab:** ✕ next to every finished entry and “🧹 Clear finished” – remove just the entry or the entry together with the downloaded file. Finished entries hide by themselves (setting: after 1 h, 24 h, 7 days or never); failed ones stay until you remove them.
- **Device update progress:** a bar for the whole queue, a bar for every device and the steps (download → jobs → installation → restart).
- **50 simulated failures** (crashing engine, cut-off network, coordinator failure, damaged files, interrupted download…) – fixed errors:
  - an answer cut off by a crashing engine or with no valid data is no longer reported as finished – the job resumes on another device;
  - an unknown model no longer hangs the request – the swarm uses the “auto” model at once (strict mode: error 404);
  - a damaged settings file does not block the start – the app goes back to the last good copy;
  - logging in through a device that is not the coordinator sometimes logged out at once – now the session works immediately, and the attempt limit counts the real client address;
  - a device removed from the swarm while running comes back by itself instead of staying outside;
  - the same file is no longer downloaded several times at once, and pulling a model no longer waits forever;
  - out-of-range settings (e.g. RAM 500 %, negative thread count) are corrected.
- Built with Go 1.26 (security fixes); **macOS 12 or newer**.

## 2026-12-10 – Panel: wrapping descriptions
- Long descriptions, badges and status labels (e.g. “paused: battery…”, “forced limits · eased by…”) wrap to the next line instead of going outside the card; buttons fit on narrow screens.
- The “⚠ forced limits” badge and the note about easing are translated into all panel languages, with correct plural forms for the number of steps.

## 2026-12-10 – Faster answers
- **tok/s meter**: every answer and the job details show how many tokens per second the model generated (and how fast it read the prompt).
- **8-bit context memory** (q8_0 KV cache with flash attention): half the RAM per conversation, faster long conversations and a bigger context in the same memory. Selectable in the device settings: 8 bits (default), 16 or 4 bits.
- **The next question does not re-read the whole conversation** – the engine reuses the part already processed (prompt cache).
- **Speculative decoding**: when the device has a small model of the same family (e.g. Qwen2.5 0.5B next to Qwen2.5 7B), it suggests a few words ahead and the big model checks them at once. The swarm picks it by itself (compatible vocabulary, enough memory); the answer shows how many suggestions hit. Can be turned off in the settings.
- **Safe fallback**: if the engine rejects one of the speed-ups, the model is started again without it.
- **Threads only on fast cores** on phones and CPUs with performance and efficiency cores.
- **MoE models** in the catalog: Qwen3 30B A3B Instruct 2507, gpt-oss 20B, LFM2.5 8B A1B – the knowledge of a big model at the speed of a small one. “MoE” badge in the model list.
- **Draft models** in the catalog: Qwen2.5 0.5B and Llama 3.2 1B.
- **“auto” skips models that are too slow**: when there is a faster choice, the swarm does not pick a model that would give less than 2 tok/s on a device (e.g. it picks a MoE over a big dense model).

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
