# CannonSmash Modern

**A faithful, lightweight desktop revival of the classic open-source 3D table-tennis game.**

CannonSmash Modern preserves the timing, physics, assisted mouse controls,
player styles and computer opponents of the pinned **CannonSmash 0.7.0** source,
while replacing the obsolete windowing/UI stack with a small **Go + raylib-go** application.
**0.6.6 Classic is the default compatibility preview**; the pinned 0.7.0 rules are selectable in Match Setup and the last choice is remembered.
The simulation and presentation are separate: better graphics and sound do
not quietly change how the game plays.

> **Early single-player preview.** Play against the computer with original
> player styles, match lengths and difficulty levels. Training/replays,
> networking and broader release playtesting are still ahead. See the
> [roadmap](ROADMAP.md) for completed work and what comes next.

![A rally in CannonSmash Modern](docs/screenshots/match.png)

## Play

**[Download v0.1.0-preview.2](https://github.com/jgbrwn/cannonsmash-modern-port/releases/tag/v0.1.0-preview.2)**

- [Windows 10/11 x64](https://github.com/jgbrwn/cannonsmash-modern-port/releases/download/v0.1.0-preview.2/cannonsmash-modern-v0.1.0-preview.2-windows-amd64.zip) — unzip and run `csmash.exe`.
- [macOS 13+ Apple Silicon](https://github.com/jgbrwn/cannonsmash-modern-port/releases/download/v0.1.0-preview.2/cannonsmash-modern-v0.1.0-preview.2-macos-arm64.zip) — unzip and open `CannonSmash Modern.app`.
- [Linux x64](https://github.com/jgbrwn/cannonsmash-modern-port/releases/download/v0.1.0-preview.2/cannonsmash-modern-v0.1.0-preview.2-linux-amd64.tar.gz) — extract and run `./csmash`.
- [SHA-256 checksums](https://github.com/jgbrwn/cannonsmash-modern-port/releases/download/v0.1.0-preview.2/SHA256SUMS) for the native packages and exact tagged source.

Each published package includes all game assets, startup instructions, licenses
and notices. You do **not** need Go, the original game or an asset download.
Choose **LOW** in Options for underpowered graphics hardware.

Preview 2 archives were downloaded and checksum-verified; the published Linux
binary also passed an isolated OpenGL launch test. These are CI-built preview
binaries, not signed store releases. macOS builds
are currently arm64 and unnotarized; see [release requirements and
troubleshooting](docs/RELEASES.md). Windows/macOS runtime feedback is
especially useful. Linux receives a real OpenGL smoke test in CI.

## Why this port?

The goal is not to reinvent CannonSmash as a different sports game. It is to
make the original desktop experience pleasant to run and build today:

- **Faithful by default:** port the original C++ mechanics before improving
  anything. Preserve deliberate and accidental gameplay quirks that affect play.
- **Lightweight:** no editor runtime, heavyweight engine, network service or
  external asset installation. Assets are embedded in one executable.
- **Modern presentation:** clean scalable court/HUD, three cameras, original
  animated models, quality presets, enhanced audio and persistent settings.
- **Verifiable:** deterministic fixed-step tests, original-source citations,
  long-match soak coverage, real rendered benchmarks and native CI packages.
- **Cross-platform:** native desktop OpenGL on Windows, macOS and Linux.
  Single-player first; LAN/internet play is a later phase.

## Implemented

- Original **100 Hz** analytic ball flight, drag, spin, table/net/floor
  collisions and target/serve solvers, with original `float` casts preserved
  inside `float64` calculations.
- Original swing timing, contact rules, automatic backswing/position assist,
  form/status penalties, shot error and keyboard placement.
- **PenAttack, PenDrive and ShakeCut** mechanics, independently selectable for
  human and computer in Match Setup (`S`).
- Style-specific computer planning, prediction and movement across four
  difficulty parameter sets, including Tsuborish.
- Original service rotation, scoring and game endings for **5/11/21 points**.
- Default **0.6.6 Classic (compatibility preview):** separate scalar-spin Euler
  flight/collisions, old return/serve solvers, old status/error rules and all
  three old CPU styles. The 0.7.0 snapshot remains available and regression-protected; see
  [the full Classic audit](docs/CLASSIC-066.md) for scope and remaining proof.
- Cursor hidden only during focused play, restored in menus/pause; borderless
  fullscreen from Options or `F11`; first-person camera for new installations.
  Native Windows, macOS and Linux icons are included in release packages.
- Original 20-part DAT player meshes, eight 50-frame animation clips,
  source-derived leg IK and visual-only predicted body reach.
- Modern court/HUD, scalable quality, trail/target indicators, three cameras,
  pause/rematch and fullscreen.
- **Enhanced or Original audio:** distinct impacts, table/net sounds,
  non-overlapping score calls, independent room and music volume controls. Music defaults to an audible 60%;
  set Music Volume above 0% and use Enhanced audio (Original has no music).
- Atomic, validated per-user settings and safe recovery from bad config files.

![Default Classic ruleset and match setup](docs/screenshots/match-setup.png)

## Controls

| Input | Action |
|---|---|
| Mouse | Move your player using the original absolute-position velocity mapping |
| Left mouse | Backhand-style swing; low toss when serving |
| Middle mouse | Cut/varied swing; medium toss when serving |
| Right mouse | Forehand-style swing; high toss when serving |
| Click again while serving | Strike the tossed ball |
| `1`–`0`, `Q`–`P`, `A`–`;`, `Z`–`/` | Original shot-placement grid |
| Space | Cycle serve types in the 0.7 snapshot; Classic uses its three button-selected serve spins instead |
| `S` / `O` / `H` (menu) | Match setup / Options / How to play |
| `Esc` / `P` | Pause/resume |
| `Q` | Leave match; quit from main menu |
| `C` | Cycle tactical, broadcast and original-inspired cameras |
| `T` | Toggle ball trail |
| `F1` | Simulation status overlay |
| `F2` / `F4` | Graphics quality / original vs procedural player models |
| `F3` / `F11` | Save a screenshot / borderless fullscreen |
| `M` | Mute/unmute |

A swing starts on button **press**, not release. Mouse coordinates retain the
original **800×600 input space at every resolution**, and the pointer eases
1/16 toward center on each simulation tick. These details are important to
the original feel.

**Rally buttons are not three direct power levels.** In 0.7.0, accepted normal
swings set `m_pow=8`; the button argument helps select swing behavior and serve
spin/toss. Earlier 0.4.5/0.4.6 releases had hold-to-charge power, and the
official tutorial mentions drag-spin despite no active consumer in 0.7.0.
The [sourced mouse investigation](docs/MOUSE-INVESTIGATION.md) explains this
history without silently inventing a new control model.

## Stack and architecture

- **Go 1.27** for application, deterministic simulation, settings and tooling.
- **raylib-go / raylib** (CGo) for desktop window/input, OpenGL rendering and audio.
- Original **DAT + affine + quaternion** assets, embedded with `go:embed`.
- No external game engine, runtime package manager or server dependency.

```text
cmd/csmash/          executable entry point
internal/sim/        pure-Go fixed-step original simulation; no raylib imports
internal/app/        input sampling, accumulator, screens and event routing
internal/render/     modern court, camera, players and HUD
internal/original/   validated original model/animation/IK loader
internal/audio/      sequential voice queue, buses and original/enhanced audio
internal/settings/   validated, atomic per-user preferences
assets/              embedded original and newly created assets
tools/               deterministic enhanced-audio generator
scripts/             native release packaging
docs/                architecture, fidelity, provenance and validation
```

The renderer and audio system consume completed simulation state/events;
they never advance physics. See [ARCHITECTURE.md](docs/ARCHITECTURE.md).
Same-platform replays are deterministic; small native math-library differences
across OS/CPU architectures are documented in [NUMERICS.md](docs/NUMERICS.md).

## Build from source

Install **Go 1.27 or newer**, a C compiler and native desktop development
libraries. On Debian/Ubuntu:

```sh
sudo apt install build-essential pkg-config libgl1-mesa-dev libwayland-dev \
  libxkbcommon-dev libx11-dev libxrandr-dev libxinerama-dev \
  libxcursor-dev libxi-dev libdrm-dev libgbm-dev

go build -trimpath -o build/csmash ./cmd/csmash
./build/csmash
```

Windows uses a native MinGW-w64 toolchain; macOS uses Clang and system
Cocoa/OpenGL frameworks. CGo must be enabled. The included GitHub Actions
workflow is the authoritative native build recipe for all three platforms.

Useful launch options:

```sh
./build/csmash -mute                 # temporary mute; do not change preference
./build/csmash -no-save              # defaults; never read/write settings
./build/csmash -demo                 # diagnostic match
./build/csmash -width 960 -height 600 -fps 60
```

## Audio, graphics and settings

How to Play (`H`) now contains working actions: start guided movement/swing
practice or serve guidance, open the keyboard grid and timing references, cycle
the camera, view credits/license information, or open the official repository.
Menu items work with both mouse clicks and keyboard navigation.

![Interactive How to Play menu](docs/screenshots/how-to-play.png)

Options (`O`) saves quality, sound, audio mode/volumes, camera, trail, player
models and fullscreen. Match Setup (`S`) saves ruleset, length, difficulty and
both player styles. Settings live in the OS per-user config directory under
`cannonsmash-modern/settings.json`; malformed files do not prevent play.

**LOW** disables MSAA on next launch and simplifies arena/effects. BALANCED
and HIGH add presentation detail only. The benchmark prints real frame
percentiles and gameplay counters:

```sh
./build/csmash -mute -benchmark-quality 0 -benchmark-frames 300 \
  -width 960 -height 640 -fps 1000
```

The enhanced audio bank is generated deterministically by the included Go
synthesizer. See [AUDIO.md](docs/AUDIO.md) and [PERFORMANCE.md](docs/PERFORMANCE.md).

![Audio and graphics options](docs/screenshots/options.png)

## Verify

```sh
go test ./...
go vet ./...
```

The test suite includes deterministic replays, original animation/transform
regressions, settings corruption checks, mixer/queue tests and an 81-game
0.7 soak covering all style pairings and match lengths. A separate all-style
Classic soak drives 129,640 ticks, 1,124 hits and all three old serve buttons. On headless Linux, a real
OpenGL smoke test can run under Xvfb:

```sh
sudo apt install xvfb xauth
xvfb-run -a -s '-screen 0 1280x800x24' env LIBGL_ALWAYS_SOFTWARE=1 \
  ./build/csmash -mute -no-save -smoke-frames 20 \
  -screenshot /tmp/csmash-smoke.png
```

## Fidelity and roadmap

The behavioral authority is
[`nan/cannonsmash` at `31262b4`](https://github.com/nan/cannonsmash/tree/31262b4ae8d0ee9b6e08418250385a4f2850f69a),
whose `ttinc.h` identifies **0.7.0** (its `configure.in` still has stale 0.6.6
metadata). The Classic implementation is isolated from the 0.7 snapshot; selecting and
saving either ruleset preserves that choice on restart. The TypeScript remake is not the physics authority.
Classic is a solo-match compatibility preview, not an exact complete 0.6.6
application: training, smash replay and outer selection flow remain separate
roadmap work, and native C++ differential traces are still needed.

Known scope and next work are tracked in the [public roadmap](ROADMAP.md):

- More recorded human playtests and original-C++ differential comparisons.
- Training/practice and smash replays.
- Further low-spec tuning, accessibility and presentation polish.
- Native desktop graphics/audio feedback and packaging improvements.
- LAN/internet multiplayer later, behind the existing simulation/input boundary.

## Latest native preview

Download **v0.1.0-preview.3** from [GitHub Releases](https://github.com/jgbrwn/cannonsmash-modern-port/releases/tag/v0.1.0-preview.3)
for Windows x64, macOS Apple Silicon (macOS 13+) or Linux x64. This preview
adds native icons, working interactive help, improved music controls and
source-faithful input timing. Verify downloads with the published SHA256SUMS.
Windows DPI/mouse feel and physical audio listening remain important user
test targets; native CI is not a substitute for interactive desktop testing.

Read [original physics](docs/ORIGINAL-PHYSICS.md),
[original assets](docs/ORIGINAL-ASSETS.md),
[Classic audit](docs/CLASSIC-066.md) and
[provenance](docs/PROVENANCE.md) for exact implementation notes and limitations.
Screenshots are real captures of the current desktop app, not mockups.

## License and credits

CannonSmash was created by **Kanna Yoshihiro** and contributors. The original
source grants **GNU GPL version 2 or later**. This derivative and its bundled
original/new game assets use **GPL-2.0-or-later**; see [LICENSE](LICENSE),
[NOTICE](NOTICE) and [PROVENANCE.md](docs/PROVENANCE.md).

This is an unofficial port; no endorsement by the original authors is implied.
DejaVu fonts and third-party dependencies retain their separate licenses in
`assets/fonts/` and `licenses/`. Release archives include those notices and a
link to the corresponding public source.
