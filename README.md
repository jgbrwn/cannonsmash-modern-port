# CannonSmash Modern

A lightweight, source-faithful desktop port of **CannonSmash**, written in Go with raylib-go. Original timing, physics, PenAttack controls and AI are separated from a modern, scalable 3D presentation.

> **Playable single-player development build:** choose original player styles, difficulty and 5/11/21-point matches. This is not yet a complete replacement for every original mode.

## What is implemented

- Original 100 Hz analytic ball flight, drag, side/top/backspin, table/net/floor collisions and target/serve solvers, with original `float` casts preserved inside `float64` calculations.
- Original swing timing, contact rules, automatic backswing and positioning assist, status/form penalties, shot error and keyboard placement.
- Original PenAttack, PenDrive and ShakeCut player mechanics, independently selectable for human and computer in **Match Setup** (`S`).
- Style-specific computer planning, prediction and movement, with all four difficulty parameter sets (including Tsuborish).
- Original service rotation, scoring and game endings for 5, 11 or 21 points.
- Original 20-part DAT player meshes, all eight 50-frame animation clips, source-derived leg IK and visual-only predicted body reach, with readable opaque materials by default.
- Modern procedural court, lightweight shader, ball trail and target marker, three cameras, scalable quality controls, pause/rematch and original PCM sound effects/score calls.
- Persistent per-user match/presentation settings, a dedicated options screen and safe recovery from invalid configuration.
- Headless deterministic simulation tests, multi-match soak coverage and real OpenGL frame benchmarks.

## Controls

| Input | Action |
|---|---|
| Mouse | Move the near-side player (original absolute-position velocity mapping) |
| Left mouse | Power-1 swing; toss with power 1 when serving |
| Middle mouse | Power-2 swing/toss |
| Right mouse | Power-3 swing; toss with power 3 when serving |
| `S` (menu) | Match setup: length, difficulty, player styles |
| `↑` / `↓`, `←` / `→` (menus) | Select and change setup options |
| Space | Cycle normal, backspin and sidespin serve before tossing |
| `1`–`0`, `Q`–`P`, `A`–`;`, `Z`–`/` | Set shot placement using the original keyboard grid: deep to short, with columns controlling direction |
| `Esc` / `P` | Pause/resume |
| `Enter` | Start/rematch; resume from pause |
| `Q` | Leave match / quit from menu |
| `C` | Cycle tactical, broadcast and original-inspired cameras |
| `T` | Toggle ball trail |
| `F1` | Simulation status overlay |
| `O` (menu) | Persistent graphics, sound, trail, camera and model options |
| `F2` | Cycle graphics quality |
| `F3` | Save a PNG screenshot |
| `F4` | Toggle original animated / procedural modern players |
| `F11` | Borderless fullscreen |
| `M` | Mute/unmute |

Mouse coordinates are converted into the original **800×600 input space at every resolution**. The pointer is also moved 1/16 toward screen center on each **100 Hz simulation tick**, exactly as in `Event::SetNextMousePointer`; this behavior is part of the original movement feel.

A swing is initiated by a mouse-button **press**, not release. During service, click once to toss and again when the ball falls into the strike window. The game deliberately retains the original assisted backswing and status/form system.

## Build and run

Requirements: Go 1.27+, a C compiler, and raylib's native desktop dependencies. The initial build downloads raylib-go; raylib itself is bundled by that module.

### Debian/Ubuntu

```sh
sudo apt install build-essential libgl1-mesa-dev libxi-dev libxcursor-dev \
  libxinerama-dev libxrandr-dev libxxf86vm-dev libasound2-dev \
  libdrm-dev libgbm-dev libudev-dev libwayland-dev libxkbcommon-dev wayland-protocols
go build -o build/csmash ./cmd/csmash
./build/csmash
```

Runtime shaders, fonts, sounds and models are embedded with `go:embed`; the executable can be launched from any working directory. Useful flags:

```sh
./build/csmash -width 960 -height 600 -fps 60
./build/csmash -mute                 # temporary mute, without changing preference
./build/csmash -demo                 # launch into a diagnostic match
./build/csmash -no-save              # defaults; never read/write settings
./build/csmash -mute -smoke-frames 10 -screenshot /tmp/csmash.png
```

Windows and macOS use the same Go entry point, but native CGo toolchains and platform packaging still need CI/release validation. Do not mistake the current Linux build for a completed cross-platform release.

## Settings and low-spec rendering

Audio defaults to **Enhanced**: distinct racket impacts, table/net sounds,
sequential score calls, subtle room ambience and an optional ambient music loop.
Choose **Original** in Options to retain the original sample playback. Separate
master, effects, voice and music/room buses are saved per user. See
[docs/AUDIO.md](docs/AUDIO.md) for asset generation and validation limits.

Settings use the platform per-user config directory (`$XDG_CONFIG_HOME` or
`~/.config` on Linux) under `cannonsmash-modern/settings.json`. Writes are
validated and atomic. A malformed or unsupported file falls back to defaults
without blocking play. `-settings PATH` is available for isolated testing;
`-no-save` bypasses loading and saving entirely.

**LOW** disables MSAA on the next launch and simplifies arena geometry, shadows,
trail and impact effects. **BALANCED** and **HIGH** retain MSAA and progressively
more presentation detail. None changes physics, input, AI or scoring. Measure a
complete rendered match with:

```sh
./build/csmash -mute -benchmark-quality 0 -benchmark-frames 300 -width 960 -height 640 -fps 1000
```

The opt-in benchmark discards 30 warmup frames, then prints mean/p50/p95/p99/max
frame milliseconds, actual MSAA state, fixed simulation ticks and event counts.
It is not a cross-platform certification: compare presets on the target machine.

## Verify

```sh
go test ./...
# Optional real OpenGL smoke test on a headless Linux machine:
sudo apt install xvfb xauth
xvfb-run -a -s '-screen 0 1280x800x24' env LIBGL_ALWAYS_SOFTWARE=1 \
  ./build/csmash -mute -smoke-frames 10 -screenshot /tmp/csmash.png
```

## Architecture

```text
cmd/csmash/          small executable entry point
internal/sim/        pure Go, fixed-step original simulation; no raylib imports
internal/app/        input sampling, fixed-step accumulator, screens, event routing
internal/render/     modern court, camera, players, HUD; simulation Z-up → raylib Y-up
internal/original/   validated original DAT/affine/quaternion loader and leg IK
internal/audio/      sequential voice queue, buses, original/enhanced playback
assets/              redistributable original assets and modern replacements
docs/                architecture, fidelity ledger, provenance
```

Rendering never advances physics. The visual `m_diff` reach is projected from a cloned ball, retained per view and decayed on simulation ticks; it cannot change collisions, AI or scoring. `internal/settings` contains only validated preferences and imports no renderer. The application accumulates wall time and executes at most twelve 10 ms steps per frame, dropping excess elapsed time after long stalls rather than entering a spiral of death. Simulation RNG is match-local and deterministic in Go; libc `rand()` sequences were platform-dependent and are not claimed to be reproduced exactly.

## Fidelity scope

The authoritative reference is `nan/cannonsmash` at commit `31262b4ae8d0ee9b6e08418250385a4f2850f69a` (CannonSmash 0.7.0). The TypeScript remake is not used as the physics authority. Original quirks such as center-point collision tests, delayed serve swings, status-derived point attribution, and the lack of a two-point requirement in five-point mode are intentionally documented rather than silently changed.

The long soak completes 81 games across all style pairings and match lengths (585,505 ticks), checks invariants/scoring/events and repeats deterministic replays. It exercises 3,592 rally hits, including 1,808 driven human returns and all four serve types. It complements—not replaces—recorded human play and original C++ differential traces.

The original 0.7.0 input code has no direct mouse-speed-to-power path. Earlier
0.4.5/0.4.6 releases did use hold-to-charge power, and the official tutorial
mentions drag spin despite no active drag consumer. See the sourced
[mouse investigation](docs/MOUSE-INVESTIGATION.md).

Still ahead: training/practice, smash replays, recorded human-input regressions, native releases and broader differential playtesting against a running original. LAN/internet play is a later phase and will use the isolated simulation/input boundary.

## License and provenance

CannonSmash was created by **Kanna Yoshihiro** and contributors. The original source carries **GPL-2.0-or-later** notices; this derivative port and bundled original assets are distributed under the same license. See [LICENSE](LICENSE), [NOTICE](NOTICE), and [docs/PROVENANCE.md](docs/PROVENANCE.md). The DejaVu fonts retain their separate license in `assets/fonts/LICENSE-DejaVu.txt`.
