# Original CannonSmash single-player core

`sim` is a headless, fixed-step port of the authoritative C++ in
`reference/cannonsmash-original/csmash`. It is **not** based on the web remake's
integrator. The principal sources are `Ball.cpp`, `Player.cpp`, `PenAttack.cpp`,
`HumanController.cpp`, `ComController.cpp`, `ComPenAttackController.cpp`,
`PenDrive.cpp`, `ShakeCut.cpp`, `ComPenDriveController.cpp`,
`ComShakeCutController.cpp`, `SoloPlay.cpp`, `PlayGame.cpp`, and constants in
`ttinc.h`.

## Frontend API

```go
m := sim.NewMatch(sim.DefaultConfig())
// Optional: cfg.NearStyle/cfg.FarStyle select StylePenAttack (default),
// StylePenDrive or StyleShakeCut before calling NewMatch.
for each original 10 ms tick {
    m.Step(sim.Input{MouseX: 400, MouseY: 300, Swing1: pressed})
    s := m.Snapshot() // value copy; safe to retain
}
```

Call `Step` at 100 Hz. It has no wall-clock accumulator. `Input` is held state;
the match detects rising edges for swing/serve/pause. Mouse coordinates use the
configured window and original `HumanController` velocity formula. `TargetKey`
accepts the original target-grid runes; `Swing1/2/3` are left/middle/right
(power 1/2/3). `ServeType` cycles normal, poke, sidespin 1, sidespin 2. The
current serve type is `Snapshot.Human.SwingType`. `SwitchButtons` implements the
original left/right swap. Pause is a rising-edge toggle.

Snapshots expose ball position/velocity/spin/status, both complete player
states (including `PlayerState.Style`), score, service side, pause and
game-over/winner. `Events` belongs to the
latest step and contains hits, serves, table bounces, net contacts and points.
The frontend should stop or replace the match when `GameOver` becomes true.

`SolveRally` and `SolveServe` expose `TargetToV` and `TargetToVS` for tooling.
Like C++, they always return `true`; invalid degenerate inputs can produce NaN
or zero rather than a newly invented error result.

## Fidelity and scope

* Ball integration and collision use the original analytic exponential motion,
  sub-tick table/net collision, status machine, bounce response and arena
  boundaries. All simulation arithmetic is float64 except the original C
  `float` casts. In particular `TICK`, table dimensions, `PHY`, `TABLE_E`, and
  `GRAVITY(spin)` retain float32 rounding. Thus `TICK` is intentionally not
  exactly 0.01 and `TICK*100` is intentionally not exactly 1.
* Original shared `stype` swing tables, delayed serve swing, automatic
  backswing, positioning assist, stamina/status penalties, target solver levels,
  contact windows and directional hit error are retained. PenAttack, PenDrive
  and ShakeCut use their own C++ `SwingType`, class coefficients and status
  effects; ShakeCut also retains its serve-spin table and 0.95 after-swing
  compound-assignment truncation. Original quirks (including net-contact
  behavior and the lack of deuce in five-point mode) are not “fixed”.
* The far CPU dispatches to `ComPenAttackController`, `ComPenDriveController`
  or `ComShakeCutController`: prediction, style-specific hit-area/peak-point
  selection, acceleration increments, swing timing, level margin, home position,
  movement cap, target selection and all four difficulty configurations are
  retained. CPU targeting uses the opponent's class for the original PenDrive
  `RAND(4)` branch.
* `PlayGame` service rotation, point attribution and 5/11/21-point endings are
  implemented. This is one game per `Match`; the original outer mode/game-count
  menu flow is left to the frontend.

Near/far styles are independently selectable with `Config.NearStyle` and
`Config.FarStyle`; their zero values preserve the original near human PenAttack
versus far ComPenAttack setup. Training, networking, camera/view state, audio
and smash replay are intentionally out of scope. No replacement player type or
simplified arcade physics is used.

## Unavoidable/host adaptations

1. **Random sequence:** C++ used global libc `rand()` through `RAND(N)`, whose
   sequence is platform-dependent. Each match owns an explicit deterministic
   31-bit LCG and retains the original float32 `RAND(N)` expression and call
   order. Replays are deterministic in Go, but are not claimed to reproduce a
   particular libc's random sequence.
2. **Library math:** C++ delegated to the platform libm; Go uses `math`. The
   formulae, float casts and update ordering are the same, but a bit-identical
   cross-libm/cross-architecture golden is not promised.
3. **Pause/game over:** pause is an input-edge toggle rather than an external
   SDL/UI flag. The original `EndGame` switched global menus at the next ball
   reset; this package instead exposes immediate `GameOver`/`Winner` and leaves
   replacement/menu flow to the host.
4. **Events:** C++ invoked sound/view functions directly. They are represented
   as transient data events. The continuous status-8 ball reset is reported
   only once at initialization, not as an event on every idle serve tick.
5. **Input packaging:** SDL key/mouse history is represented by the current
   held input plus edges. Mouse drag history was used for view/replay state,
   not by `Player::HitBall`, so it is not part of this simulation API.

Run `go test ./internal/sim`. Tests include analytic ball goldens, float-cast
checks, bounce/net invariants, legal rally and two-bounce serve solver shots,
CPU toss/serve and return for every style, class parameter/swing/status branches,
style-specific AI movement/targeting, human service/input edges, pause,
scoring/deuce and seeded deterministic replay. The default 1200-tick PenAttack
replay fingerprint is also regression-checked.
