# Sidecar7

A lightweight Go + Raylib (`raylib-go`) desktop companion widget built for retro, tiling, and stacking X11/Wayland desktop sessions—including Window Maker (`~/GNUstep/Library/WindowMaker/autostart`), Linux, FreeBSD, and OpenBSD.

Sidecar7 pairs a `300×390` floating companion window (or `64×64` mini-dock tile) with local `llama.cpp` (`qwen3.5`) integration, client-side 2D/3D avatars, retro themes, audio/tracker playback, mesh & server watchers, BBS door mini-games, and vibe-coding guardrails.

> **AI Assistance Disclosure:** This codebase was developed through iterative vibe coding with AI assistance. All avatars, checkpoints, notes, and configurations remain client-side with no external telemetry or protocol bloat.

---

## Features

* **Client-Side 2D & 3D Avatars:** Built-in low-poly 3D cyber-bot rig with expression-reactive visor, antenna, and animated limbs, plus drag-and-drop or `/avatar` loading for `.glb`/`.gltf`/`.obj` models and 2D sprite sheets. See [`AVATARS.md`](AVATARS.md) for the full creation guide.
* **Retro Themes & `64×64` Mini-Dock:** Switch between `cyber97`, beveled `nextstep`, `amber` CRT, and `vfd` green themes, with optional `00:00–03:00` night glitch mode (`/night`), an 8-bar audio visualizer (`/viz`), and corner snap / dock hotkeys (`1`–`4`).
* **Local LLM Workbench:** Connects to `llama-server` (`http://127.0.0.1:8080/v1/chat/completions`, default model `qwen3.5`) with live `/llm` endpoint/model switching, `/slots` busy telemetry, `/read` webpage summaries, `/patch` file edits (`.bak` backup), `/fix` error diagnosis, and `/recall` search across `memory.json`, `notes.md`, and active project docs.
* **Vibe-Coding & Workspace Tools:**
  * `/proj` — Register, switch, delete, or open a terminal inside named project directories (`add`, `switch`, `del`, `open`, `list`, `off`).
  * `/cp` — Save timestamped file or project checkpoints (`~/.sidecar7/checkpoints/`), list snapshots, and restore cleanly.
  * `/vet` — Run `go vet` and compile checks on the active project or file, with `/vet fix` or `/fix` LLM explanations.
  * `/git` — Live `GIT <branch>*<dirty>` stage badge, `/git diff` LLM summaries, and `/git msg` one-line commit message drafting straight to clipboard.
  * `/crumb` — Quick timestamped session breadcrumbs in `~/.sidecar7/crumbs.log`.
  * `/pack` — Bundle active project context, recent breadcrumbs, last vet diagnostic, and standing constraints into the clipboard.
* **Telemetry, Media & BBS Doors:** Supports `wttr.in` weather (`/weather`), Reticulum (`rnstatus`) / Meshtastic (`meshtastic --info`) mesh monitoring (`/mesh`), VektorWeb relay status marquee (`/relay`), internet radio and tracker/chip module playback (`/radio`, `/mod`), `/snap` screen capture + OCR/vision explain, regex triggers (`~/.sidecar7/triggers.json`), shell/Lua/Python micro-widgets (`~/.sidecar7/widgets/`), and `/door` (`buckshot` shell odds counter and `hack` 4-hex key cracker).
* **Local IPC & Webhook:** Listens on Unix socket `~/.sidecar7/sidecar7.sock`, FIFO pipe `~/.sidecar7/sidecar7.pipe`, and HTTP `127.0.0.1:8765`.

---

## Build & Run

### Prerequisites
* Go 1.21+
* C compiler + X11/OpenGL development headers required by `raylib-go` (e.g. `libgl1-mesa-dev libx11-dev libxcursor-dev libxrandr-dev libxinerama-dev libxi-dev` on Debian, or `raylib`/`xorg` headers on FreeBSD/OpenBSD).
* Optional runtime tools: `llama-server` (`llama.cpp`), `mpv` / `openmpt123`, `tesseract`, `scrot` / `maim` / `grim`+`slurp`, `xclip` / `wl-copy`, `espeak-ng` / `spd-say`, `rnstatus` / `meshtastic`.

### Compile
```sh
chmod +x build.sh
./build.sh
./sidecar7
