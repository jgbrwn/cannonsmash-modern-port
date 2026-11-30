# Roadmap

This roadmap separates the faithful single-player foundation from remaining
polish and later networking. Completed items are retained so the project does
not repeatedly lose sight of its original goals.

## Foundation — implemented

- [x] Authoritative **CannonSmash 0.7.0** C++ audit; TypeScript remake is not
      used as behavioral authority.
- [x] Pure-Go 100 Hz simulation: analytic ball flight/spin, original collision
      and shot solvers, service/scoring, timing, status/form and input assist.
- [x] Original PenAttack, PenDrive and ShakeCut player mechanics and AI,
      independently selectable for human and CPU; all four difficulty sets.
- [x] Original mouse mapping, three-button behavior, keyboard placement grid,
      serve types and 1/16-per-tick pointer recentering.
- [x] Original 20-part DAT models, eight motion clips, leg IK and visual reach.
      The original leg-mesh selection quirk was verified against the original
      renderer and corrected in the port.
- [x] Modern court/HUD, scalable quality presets, three cameras, trail/target,
      pause/rematch/fullscreen and embedded assets.
- [x] Persistent validated/atomic match and presentation settings.
- [x] Enhanced procedural impacts/table/net/UI sounds, optional ambience/music,
      Original audio mode, independent buses and sequential score speech.
- [x] Deterministic tests, original-derived model/transform regressions,
      replay fingerprints, mixer/queue/settings tests and an 81-game soak.
- [x] Real rendered LOW/BALANCED/HIGH benchmarks and software-OpenGL captures.
- [x] GPL-2.0-or-later license, original credits, asset provenance and
      dependency/font notices.

## Current milestone — public desktop preview

- [x] Public README, current real screenshots and documented fidelity target.
- [x] Native CI/package definitions for Windows x64, macOS arm64 and Linux x64.
- [x] Pass the public native CI matrix and publish
      [v0.1.0-preview.2](https://github.com/jgbrwn/cannonsmash-modern-port/releases/tag/v0.1.0-preview.2)
      with downloadable Windows/macOS/Linux archives and SHA-256 checksums.
      Preview 2 adds the default Classic compatibility preview and desktop UX.
      Published assets were downloaded and verified; the extracted Linux
      binary also passed an isolated OpenGL launch test.
- [x] Publish and verify [v0.1.0-preview.3](https://github.com/jgbrwn/cannonsmash-modern-port/releases/tag/v0.1.0-preview.3):
      native icons, actionable help, input/audio polish and compact menus.
      Archives match SHA-256; published Linux binary passed isolated OpenGL.
- [ ] Test the actual Windows/macOS archives interactively, record OS/GPU/audio
      results and fix native integration defects.
- [x] Hide the cursor only during focused play; restore it in menus/pause.
      Add persistent fullscreen and first-person default; native CI is green.
- [x] Make **0.6.6 Classic compatibility preview** the sticky desktop default with separate
      ball/serve/return/status/CPU paths, source audit and all-style soak.
- [x] Keep screenshots, README, release notes and fidelity docs synchronized
      through the current desktop-polish milestone; continue with each change.
- [x] Native branded icon resources (Windows PE/ICO, macOS ICNS, Linux desktop
      and hicolor assets) plus embedded multi-size live-window icons.
- [x] Actionable How to Play menu, guided match entry, control references,
      camera preview and source/license pages.
- [x] Correct source integer mouse quantization; persistent virtual pointer
      history, one post-batch physical warp, focus-safe catch-up and tested
      held-button/no-tick delivery. Windows DPI/feel validation remains open.
- [x] Rebalance audible music, separate Music/Room controls, honest device
      availability and explicit audio-device retry.

## Fidelity hardening — next development priority

- [ ] Record real human mouse sessions, especially serves, positioning assist,
      swing timing and small/high-DPI window mappings.
- [ ] Add original-C++ differential traces for complete rallies and class/AI
      decisions, not just isolated equations and animation matrices. This is
      required before calling either ruleset exact; Classic is a preview.
- [ ] Expand Classic from solo-match compatibility to old camera/look-at,
      training, smash replay and outer selection flow, with explicit scope
      while those remain unported.
- [ ] Extend long-run and interactive testing across every style and difficulty;
      check stuck states, scoring transitions and animation contact windows.
- [ ] Investigate any genuine released/forked implementation of the advertised
      drag-spin behavior before proposing an optional versioned input mode.
- [ ] Add recorded input/replay regression fixtures from real play.

## Desktop polish

- [x] Clearer first-run guidance and actionable serve/control help.
- [ ] Expand guided serve help into the original complete training/tutorial mode.
- [ ] Original training/practice mode and smash replays.
- [ ] Remaining original presentation details and optional modern player assets.
- [ ] Additional accessibility/input options that do not silently alter the
      default original mechanics.
- [ ] Speaker/headphone mastering on physical hardware; balance enhanced
      effects, speech, ambience and music through actual listening tests.
- [ ] More genuinely underpowered GPU profiling and quality tuning.
- [ ] Intel macOS, Windows arm64 or additional Linux architectures only when
      there is a tested build/packaging path and user demand.

## Phase 2 — LAN/internet play

- [ ] Prototype LAN synchronization behind the isolated simulation/input API.
- [ ] Measure divergence, latency, jitter and recovery under recorded inputs.
- [ ] Choose lockstep, rollback or authoritative state synchronization from
      evidence rather than assuming a networking model in advance.
- [ ] Preserve a reproducible offline mode and deterministic replay tooling.
- [ ] Add versioned protocol, compatibility tests, session discovery/security
      and public multiplayer documentation.

The near-term priority remains **proving and polishing the faithful offline
game**, not racing into networking before the native desktop experience is
well tested.
