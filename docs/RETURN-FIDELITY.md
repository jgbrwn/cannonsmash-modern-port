# Human return fidelity: original 0.6.6 versus the 0.7.0 port


> **Historical investigation note:** this report recommended an opt-in mode
> before implementation. The completed desktop feature now defaults to Classic
> per the project owner's decision, with a sticky selectable 0.7 snapshot.
> Its formulas and source comparisons remain useful; its old defaulting
> recommendation is superseded by `CLASSIC-066.md` and current README.

## Scope and conclusion

The user's actual comparator is **CannonSmash 0.6.6**, not 0.7.0. This audit therefore compares the official 0.6.6 source archive with the authoritative 0.7.0 checkout. It does not use the TypeScript remake as evidence, does not tune power, and does not change production simulation.

Sources:

* Official `csmash-0.6.6.tar.gz`, `AC_INIT(csmash, 0.6.6, ...)` and `ttinc.h` version `0.6.6`. The archive used here is `/tmp/csmash-0.6.6.tar.gz` (SHA-256 `1be0b27dac46ba891b955bf8f122151baea6ee05b3c29616a09423250cfd9d3d`), extracted read-only outside the tracked tree at `/tmp/csmash-return-fidelity-066/csmash-0.6.6`. Line numbers below are archive line numbers. Official download: <https://sourceforge.net/projects/cannonsmash/files/CannonSmash/0.6.6/csmash-0.6.6.tar.gz/download>.
* `reference/cannonsmash-original/csmash`, commit `31262b4ae8d0ee9b6e08418250385a4f2850f69a`, version 0.7.0. Paths without a `0.6.6/` prefix below refer to this checkout.
* Relevant upstream history identifies the always-on error change as `1069d99e1c92b00c1d3223c660d8562e64ad11a1` (2004-09-13), followed by the new cone in `0c08f393a070999749a1e59400797af8ed809cb0`. This is a real original-version behavior change, not a porting regression.

**Bottom line:** the report is plausible from source. The highest-confidence cause is not a wrong sign in the port, but the combination of 0.6.6's conditional shot-error gate and 0.7.0's always-on, larger contact/spin-dependent angular error. The old depth term in `CalcLevel` also differs, but **changing only that term is not a defensible fix**: both solvers recompute vertical velocity after level scaling, so level alone does not prove a longer ideal first bounce.

An explicitly labeled **0.6.6 Classic** mode is reasonable. It should be an opt-in behavior version with isolated old hit/ball calculations. The existing 0.7 path must remain isolated and replay-compatible; current desktop defaulting is documented above. A mode that advertises full 0.6.6 fidelity needs more than a `CalcLevel` switch; the old solver and Euler flight/bounce rules are part of landing behavior.

## Confirmed input-to-return chain

The following parts are materially unchanged between the two original versions and match the Go port's basic structure:

1. Keyboard target positions persist and use the same four-row grid. Number-row depth is `TABLELENGTH/12*5*side`; subsequent rows use 4, 3, and 2. The default is `TABLELENGTH/16*5` (0.6.6 `Player.cpp:63-64,672-736`; 0.7 `HumanController.cpp:301-369`; Go `internal/sim/input.go:9-48`). No missing-grid or same-side-target discrepancy was found.
2. Absolute mouse displacement sets player planar velocity and is divided by four. It is frozen during counters 11..20; drag values do not feed active hit spin/power (0.6.6 `Player.cpp:799-813`; 0.7 `HumanController.cpp:128-147`). Pointer recentering is the same integer `15/16` rule (0.6.6 `Event.cpp:826-835`; 0.7 `Event.cpp:838-847`).
3. Accepted rally input sets `m_pow=8`, so the multiplier is `8/20+0.5=0.9` in both versions (0.6.6 `PenAttack.cpp:84-113`; 0.7 `Player.cpp:901-942`). The mouse button number is not a rally power setting.
4. Contact counters and planar contact gates are the same: accepted status, `abs(xdiff)<0.6`, correct fore/back side, and `-0.6 < (playerY-ballY)*side < 0.3` (0.6.6 `PenAttack.cpp:207-213`; 0.7 `Player.cpp:1059-1064`). Solo order remains ball, human, CPU (0.6.6 `SoloPlay.cpp:117-124`; 0.7 `SoloPlay.cpp:135-138`).
5. PenAttack's `SwingType` spin choices are the same for corresponding scalar-spin cases: normal `.4`, poke `-.8`, drive `.8`, smash `.2` (0.6.6 `PenAttack.cpp:257-302`; 0.7 `PenAttack.cpp:104-149`).

These checks do **not** prove full tick-for-tick Classic equivalence: cloned-ball forecasts in 0.7 use the new analytic physics, while 0.6.6 used its old Euler physics. That can change backswing/style/contact timing before the formulas below are reached.

## Priority 1: error gate and cone (confirmed; strongest explanation)

### 0.6.6 behavior

All three human styles gate `AddError` in their `HitBall` implementations. For PenAttack, see 0.6.6 `PenAttack.cpp:225-230` (PenDrive `:225-227`, ShakeCut `:226-228`):

```cpp
if ((m_status-StatusBorder())*3/2000.0 <
    fabs(fabs(m_x-theBall.GetX())-0.3))
  AddError(vx, vy, vz);
```

`StatusBorder` (0.6.6 `Player.cpp:1497-1505`) is:

```text
nearEdge = TABLEWIDTH/2 - abs(targetX)
nearEdge = min(nearEdge,
               TABLELENGTH/4 - abs(abs(targetY)-TABLELENGTH/4))
StatusBorder = (long)(50 + (TABLELENGTH/4-nearEdge)*40)
```

Thus a centered, well-positioned, high-status return has **no random angular perturbation at all**. For the default center/deep target, `StatusBorder` truncates to 68. The gate depends on lateral contact offset as well as status and target edge; do not replace it with merely `status < StatusBorder` (that was an older historical rule, not the 0.6.6 release rule).

When the gate does fire, 0.6.6 `Player::AddError` (`:1462-1495`) uses only status for angular magnitude:

```text
radDiff = (200-status)/200 * 3.141592/12
```

At status 100 this is approximately **7.5 degrees**. Its random direction is integer degrees from `RAND(180)`; when `(playerY-ballY)*side < 0` it adds 180 degrees. The two perpendicular perturbation vectors are the same in both versions.

### 0.7.0 / current Go behavior

0.7 `Player::HitBall:1072-1075` calls `AddError(v)` unconditionally on every accepted rally contact. Go mirrors that at `internal/sim/player.go:382-385`. Its cone (`Player.cpp:1114-1120`) is:

```text
xDiff   = (abs(playerX-ballX)-0.3)/0.3
yDiff   = (playerY-ballY)/0.3
radDiff = hypot(xDiff*(1+abs(incomingSideSpin)),
                yDiff*(1+abs(incomingTopSpin)))
        * (200-status)/200 * 3.141592/12
```

This has two multiplicative changes relevant to the report: errors happen on well-formed shots that 0.6.6 leaves exact, and poor longitudinal contact or incoming spin can make the cone much wider. The random angle distribution still biases vertical error upward for early contact and downward for late contact, matching the source comments “too fast --- net miss” and “too slow --- over miss” (`Player.cpp:1133-1138`; 0.6.6 `Player.cpp:1485-1490`). A long-biased outcome is therefore expected for some contact/status distributions, without inventing extra power.

**Classic implementation:** branch before calling `addError`; preserve the original strict `<`, integer truncation in `StatusBorder`, and pre-hit status. If Classic, use the status-only `radDiff`; do not merely gate the current enlarged 0.7 cone. Keep 0.7's always-on call and enlarged cone on the default path. Do not consume RNG when the Classic gate is false.

## Priority 2: CalcLevel (confirmed, but not a standalone landing fix)

### Shared depth baseline

0.6.6 PenAttack `CalcLevel` (`PenAttack.cpp:328-345`) computes:

```text
D = |targetY|/(TABLELENGTH/16)
diff = longitudinalDistance * (0.1 if (playerY-ballY)*side < 0 else 0.15)
diff *= 1 + abs(incomingSpin)
level = (1 - D/40 - diff*D) * (power/20 + 0.5)
```

The 0.7 base `Player::CalcLevel` (`Player.cpp:856-890`) retains the old expression only in a comment and instead computes:

```text
level = (1 - D*diff*DIFF_COEFF[swingType]) * (power/20 + 0.5)
```

For a perfect PenAttack return (`diff=0`, `power=8`), the 0.6.6 versus 0.7 levels are:

| Target row | D | 0.6.6 level | 0.7 level | speed scale in solver |
|---|---:|---:|---:|---:|
| number row / default depth | 5 | 0.750 | 0.900 | 1.200x |
| Q row | 4 | 0.780 | 0.900 | 1.154x |
| A row | 3 | 0.810 | 0.900 | 1.111x |
| Z row | 2 | 0.840 | 0.900 | 1.071x |

(The default `TABLELENGTH*5/16` corresponds to D=5 even though its constructor expression differs from the number-key expression.)

Also confirmed:

* 0.6.6 selects `.1` versus `.15` by longitudinal sign, not by forehand/backhand. 0.7 selects `.15` for forehand and `.1` for backhand (0.6.6 `PenAttack.cpp:333-336`; 0.7 `Player.cpp:861-866`). These can differ by hand.
* PenDrive 0.6.6 uses the D/40 baseline and diff coefficients `.8` for drive, `1` for normal/smash, `1.2` otherwise (`PenDrive.cpp:339-347`). The current coefficient table already contains those values.
* ShakeCut 0.6.6 uses **D/(40*2)** and diff coefficient `.5` for cut/poke; other types use D/40 and `1.2` (`ShakeCut.cpp:331-336`). Its other speed/spin constants need to remain style-specific.
* 0.7 caps only `level>1`; no new lower clamp should be introduced for Classic.

**Important qualification:** 0.6.6 `Ball::TargetToV:480-493` multiplies the bisected Y velocity by level, then recomputes time and `vz`; 0.7 `Ball.cpp:329-333` scales total XY speed and also recomputes `vz`. Consequently, a clean analytic solve still lands at the selected target in either version. Higher level changes net clearance, flight time, and robustness, but it is not by itself proof of a long first bounce. Implement it for source fidelity, not as speculative “power tuning.”

## Priority 3: old target solver and ball flight/bounce (required for a faithful Classic trajectory)

The versions do not share landing integration:

### TargetToV

0.6.6 `Ball.cpp:415-495` reflects Y so the solve proceeds in a positive direction, bisects **Y velocity** with `vyMax = abs(targetY-y)/hypot(targetX-x,targetY-y)*vMax`, and independently computes:

```text
t2 = -LOG(1-PHY*(targetY-y)/vy)/PHY
t1 = -LOG(1-PHY*(-y)/vy)/PHY
vx = PHY*(targetX-x)/(1-exp(-PHY*t2))
vz = (PHY*(TABLEHEIGHT-z)+GRAVITY(spin)*t2)/(1-exp(-PHY*t2))
     - GRAVITY(spin)/PHY
```

It scales `vy *= level` before the final `t2/vz/vx` calculation. 0.7 instead bisects total XY speed and derives both components using `getTimeToReachTarget` (`Ball.cpp:288-335`). For zero side spin these are close algebraic formulations, but they are not the same implementation at degenerate/bisection-boundary cases. Classic should retain the 0.6.6 Y-based loop rather than reducing 0.7's solver level.

### Free flight

0.6.6 `Ball.cpp:159-170,309-316` uses explicit Euler updates:

```text
x += (vx*2 - PHY*vx*TICK)/2*TICK
y += (vy*2 - PHY*vy*TICK)/2*TICK
z += (vz*2 - GRAV*TICK - PHY*vz*TICK)/2*TICK

vz -= GRAV*TICK
vx += -PHY*vx*TICK
vy += -PHY*vy*TICK
vz += -PHY*vz*TICK
```

0.7 uses the analytic exponential drag/spin trajectory in `Ball.cpp:152-173`. This changes actual landing and all cloned forecasts; the old `CalcLevel`/solver should be paired with this old integration in Classic.

### Bounce and spin

0.6.6 `Ball.cpp:230-247` also uses Euler collision updates and applies top/back-spin kick **only along world Y with its sign**:

```text
vy += -PHY*vy*tableT
if (vy > 0) vy += spin*0.8
else        vy -= spin*0.8
vy += -PHY*vy*(TICK-tableT)
vx += -PHY*vx*TICK
spin *= 0.8
```

0.7 `Ball.cpp:584-636` reconstructs analytic impact/remainder motion and applies the bounce kick along the **horizontal velocity unit vector**, using both X and Y. This is a material outgoing/post-bounce difference, not a rendering nuance. A Classic ball path must isolate it rather than changing constants in the 0.7 collision routine.

The 0.6.6 release has scalar spin; 0.7 adds side spin (`f948656`, 2004-02-09). Do not attempt to emulate Classic side spin by setting the 0.7 side-spin component to zero while retaining the new vector bounce: the Y-kick rule itself differs.

## Status and recovery (confirmed; affects repeated human returns)

### Status max erosion

0.6.6 `Player::AddStatus:856-890` updates `statusMax` only when `diff < -3`:

* human Easy/Normal/Hard/Tsuborish: `diff/4`, `/3`, `/2`, `/2`;
* CPU: always `diff/4`;
* reset is the special `AddStatus(200)` path restoring both values to 200.

0.7 `Player.cpp:692-735` applies `statusMax` updates for **every** diff, including `0` and positive recovery bonuses:

* human: `/5`, `/4`, `/3`, `/3`;
* CPU: `/3`, `/4`, `/5`, `/5`.

Go mirrors 0.7 at `internal/sim/player.go:120-149`. These differences change later error magnitude and timing. For Classic, preserve the `diff < -3` gate and the `diff==200` reset exactly; blindly applying the old divisors to all diffs would be another hybrid, not 0.6.6.

### ShakeCut hit recovery

0.6.6 ShakeCut `HitBall:231-240` computes recovery with:

```text
hypot(incomingVX*.8-vx, incomingVY*.8+vy)*(1+diff*10)
    + abs(outgoingSpin)*3 + abs(incomingSpin)*2
```

It charges `-afterSwing` for poke/cut, `-afterSwing*2` for other forehands, and `-afterSwing*3` for other backhands. There is no `.95` multiplier in this release.

0.7 shared `Player::HitBall:1076-1086` uses spin-length `*5` and incoming spin `*4`, applies `AFTERSWING_PENALTY` (`.95` for ShakeCut), and gives ShakeCut only the forehand/poke exception rather than the old poke/cut exception. Classic needs this style-specific old branch if ShakeCut is selectable.

PenAttack and PenDrive retain `*5`/`*4` and the same forehand-or-poke status multipliers across these releases; their changed 0.7 `.95` handling is ShakeCut-specific.

## Serves (confirmed; relevant to full Classic, not required to explain ordinary returns)

Serve code differs substantially and should not silently remain 0.7 in a mode labeled full Classic:

* 0.6.6 `Ball::Toss:360-366` **always sets `vz=2.5`**, ignoring its `power` argument. 0.7 `Ball.cpp:229-239` sets `vz=power` (human left/middle/right = 1/2/3).
* 0.6.6 uses `StartSwing(spin)` on the toss and sets ordinary swing type `SWING_NORMAL` or `SWING_POKE`. It does not use 0.7's separate `SERVE_*` timing table and serve-type cycling (`PenAttack.cpp:124-178`; compare 0.7 `Player.cpp:992-1023` and `HumanController.cpp:110-114,163-192`).
* 0.6.6 PenAttack/PenDrive button spin is straight `.2`, knuckle `-.1`, backspin `-.6`; ShakeCut uses `.2`, `-.1`, `-1.0` (`PenAttack.cpp:143-158`; `ShakeCut.cpp:143-158`). 0.7 uses its `SERVEPARAM` tables, including side spin.
* Both releases share the serve-contact level bands (`.95`, `.93`, `.90`), but their `TargetToVS` algorithms differ (0.6.6 `Ball.cpp:499-577`; 0.7 `Ball.cpp:349-445`). Classic serve needs the old Y-bounce search as well, not merely old toss/spin constants.

For a narrowly scoped **Classic rally returns** experiment, serves can be explicitly excluded and labeled as such. They should not be presented as completed 0.6.6 serve fidelity.

## Camera and presentation (confirmed; no sim effect)

0.6.6 `SoloPlay::LookAt:169-175` uses exactly:

```text
src = playerPosition + playerEye
lookAt = playerLookAt
```

At the initial near-side position this is approximately `(0,-2.57,1.6)`. 0.7 `SoloPlay.cpp:191-198` adds another longitudinal offset: `playerY/2` when `abs(playerY)<2`, otherwise `-side`. At the same initial position, the eye is `(0,-3.57,1.6)`—one metre farther back. Both use a 60-degree perspective in their `BaseView`.

The modern renderer's “original first-person inspired” mode is not exact: `internal/render/scene.go:111-113` uses `(nearX*.7, nearY-1.25, 1.65)` and looks at `(ballX*.18,.5,.9)`, rather than either original formula. Camera cannot change `TargetToV`, but the different distance/look-at can change perceived depth, timing, and whether a ball looks long. A Classic camera option should implement the 0.6.6 eye and existing 0.6.6 `MoveLookAt` rule, separately from simulation versioning. Keep it presentation-only.

## Minimal safe increment

1. **Keep the current 0.7 path untouched.** Add an explicit behavior-version choice such as `0.7.0 (default)` versus `0.6.6 Classic (rally physics)`, persisted independently of `Style`. Do not reinterpret existing styles or old replay data.
2. **First Classic increment:** old `CalcLevel`, old error gate/cone, and old status/statusMax rules, with 0.7 ball integration temporarily documented as a limitation. This isolates the largest human-return difference and is small enough to verify. Do not claim full Classic fidelity at this stage.
3. **For source-honest landing parity:** route Classic cloned and live balls through a separate 0.6.6 scalar-spin `TargetToV`, free-flight, and bounce implementation. It must be used by forecasts as well as the live ball. Keep 0.7 vector-spin functions on their current path.
4. **Then add Classic ShakeCut recovery and serve rules**, or initially restrict/document the mode to PenAttack/PenDrive rallies. Do not mix the old serve toss/spin with the new serve timing table and call the result 0.6.6.
5. Add a separate exact 0.6.6 camera option; do not use it to compensate for physics.

For implementation, an immutable per-match rules struct is safer than scattered global flags. It can hold old/new level, error, status, and recovery policies plus a versioned ball-step/solver interface. The default instance should produce identical existing snapshots. Classic RNG must advance only on calls that 0.6.6 actually makes.

## Verification and remaining evidence

Before/after checks should be differential and source-derived, not “less long” assertions:

* At a perfect default-depth return, assert Classic PenAttack level `.75` and current 0.7 level `.9`; assert Q/A/Z values `.78/.81/.84`.
* At centered high-status contact, assert Classic makes no RNG call and leaves solved `v` unchanged. At the same state, current 0.7 behavior must remain unchanged.
* Exercise both sides of the exact 0.6.6 error-gate inequality, including non-integral truncation of `StatusBorder`, lateral offsets, and early/late random-angle ranges.
* Check 0.6.6 `statusMax` ignores `diff=-3..positive`, while a qualifying negative diff uses the old human/CPU divisors; verify ShakeCut poke/cut costs separately.
* Compare controlled identical contact/target cases through first bounce and floor/outcome, not just outgoing speed. Include cloned forecast steps so timing does not accidentally use 0.7 physics in Classic.
* Preserve a full existing 0.7 replay hash/snapshot sequence before adding Classic.

**Not established by this audit:** no user-side replay with exact target key, mouse/button tick stream, style, difficulty, status, incoming spin, and contact coordinates was available. Therefore source establishes plausible causes and required version deltas, not which single delta dominates that user's rallies. No independent original-source numerical harness was completed; formulas above are direct archive/source findings. CPU planning/AI details beyond their shared hit/status/physics path, network behavior, replay/smash effects, and a full automated 0.6.6-versus-0.7 trajectory sweep remain unexamined and should not be implied complete.

No production simulation files were edited for this investigation.
