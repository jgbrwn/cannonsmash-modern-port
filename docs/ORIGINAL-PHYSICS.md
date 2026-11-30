# CannonSmash single-player simulation audit

**Authority:** original C++ checkout `reference/cannonsmash-original`, commit `31262b4ae8d0ee9b6e08418250385a4f2850f69a` (2008-03-26), principally `csmash/*.cpp`. All paths below are relative to `reference/cannonsmash-original/csmash/` unless stated otherwise. Line numbers refer to that checkout. The web implementation was not used as behavioral authority.

## Executive findings

* This is a **deterministic-state, 100 Hz, analytic table-tennis simulation**, not a general rigid-body engine. Ball state is position, velocity, a two-component abstract spin vector, and a rally-state integer. `float64`/C++ `double` is used for simulation vectors; global `TICK` and dimension constants are C `float` macros, so exact bit-for-bit parity is not automatically guaranteed by a Go rewrite.
* A normal solo tick runs **ball first, human second, AI third**. Each `Player::Move` advances swing state and tests racket contact *before* processing that player's current input/AI and before the controller's newly selected velocity affects movement until the next tick. This order matters at bounce/hit boundaries.
* Ball flight uses closed-form linear drag, horizontal Magnus-like rotation, and spin-dependent vertical acceleration. The vertical term is intentionally stylized: `GRAVITY(spinY) = 9.8 + 5*spinY`, applied downward, so positive/top spin increases downward acceleration and negative/back spin reduces it. Only side spin decays in free flight.
* Racket contact is not racket-mesh collision. It is a timed window plus status and player-relative planar gates. Outgoing velocity is **solved from a chosen landing target**, then accuracy error and spin are applied.
* The ball's integer status is the rally referee. Table bounces validate or kill the rally, `BallDead` scores from the still-live status and then changes it to `-1`; about one second later the ball resets for service.
* A useful faithful slice should first port **one PenAttack human vs PenAttack AI, one 11-point game, fixed 100 Hz headless simulation, and a simple raylib renderer**. Do not begin with models, replay, networking, all three styles, or a substitute physics library.

## 1. Coordinates, units, and shared constants

Simulation coordinates are right-handed world **metres and seconds**: `x` is table width, `y` is table length/net normal, and `z` is up. The net is the plane `y=0`; tabletop is `z=TABLEHEIGHT`. Side `+1` is the human's near court at negative `y`; side `-1` is the AI at positive `y` (`Player.h:175-181`, `SoloPlay.cpp:81-92`). There is no per-side simulation-coordinate reflection: tests repeatedly multiply by `m_side`. A serve targets the opponent's court (`target.y * side > 0`).

| Constant | Value | Meaning / source |
|---|---:|---|
| `TICK` | `0.01F` s | fixed logical step, `ttinc.h:72` |
| `TABLELENGTH` | 2.74 m | full length along `y`, `ttinc.h:54` |
| `TABLEWIDTH` | 1.525 m | full width along `x`, `ttinc.h:55` |
| `TABLEHEIGHT` | 0.76 m | playing surface, `ttinc.h:56` |
| `TABLETHICK` | 0.10 m | visual slab, not flight collision thickness, `ttinc.h:57` |
| `NETHEIGHT` | 0.1525 m | top is `0.9125`; also used as net extension each side, `ttinc.h:59`, `FieldView.cpp:566-584` |
| `BALL_R` | 0.019 m | rendering/model radius only in this physics, `ttinc.h:61` |
| `TABLE_E` | 0.8 | vertical restitution on table/floor; also scaled for walls, `ttinc.h:63` |
| `PHY` | 0.15 s⁻¹ | drag/spin coefficient, `ttinc.h:64` |
| `GRAVITY(s)` | `9.8 + 5*s` m/s² | downward effective gravity, `ttinc.h:70` |
| arena | 8 × 12 × 6 m | `x/y/z` limits, `ttinc.h:45-47` |

Human starts at `(0, -2.74/2-0.2, 1.4)`, AI mirrors `y`; default target magnitude is `TABLELENGTH*5/16` (`Player.cpp:79-85,135-148`). Player `z=1.4` is not locomotion height: player movement is planar `x += vx*TICK`, `y += vy*TICK` (`Player.cpp:579-624`).

**Important collision convention:** table and net tests use the **ball center**, not a swept sphere inflated by `BALL_R`. A table crossing is at `z=0.76`, not `0.76+0.019`; legal net height is based on center `0.76..0.9125`; net lateral extent is `±(TABLEWIDTH/2+NETHEIGHT)` (`Ball.cpp:521-545`). Preserve this initially even though sphere-shaped contact would be more physical.

## 2. Fixed timing and exact solo sequencing

`main.cpp:329-411` polls SDL then calls `Event::IdleFunc`. `Event::IdleFunc` (`Event.cpp:162-239`) measures wall-clock milliseconds, computes `diffcount = diffmsec/10`, and runs that many `Event::Move` calls, advancing its bookkeeping clock by 10 ms after each. There is **no accumulator cap, interpolation, or variable-dt physics**. Pause suppresses object updates but the timing bookkeeping still advances (`Event.cpp:204-220`). `Event::Move` calls the active `Control`, handles mode changes, then records history (`Event.cpp:250-262`).

For `SoloPlay`, the meaningful update is (`SoloPlay.cpp:105-156`):

```text
sampled input history for this tick
  -> Ball.Move()                         // flight + one collision pass + possible score
  -> human Player.Move(input)
  -> AI Player.Move(nil) -> AI Think()
  -> smash-replay bookkeeping (optional, defer in slice)
  -> Event.Record(): snapshot + advance 1024-entry ring
  -> render latest state when IdleFunc finishes
```

Inside `Player::Move` (`Player.cpp:495-681`) the exact order is:

1. Save old velocity; advance swing counter, with backswing/serve/follow-through stalls.
2. Update look direction.
3. If `hitStart <= swing <= hitEnd`, call `HitBall` and create a hit marker.
4. At `swingLength`, reset swing to zero and type to normal.
5. Human auto-move assistance (except highest difficulty).
6. Integrate player position using the velocity that existed on entry, and constrain movement around the table.
7. Clamp server behind the appropriate end line and select a serve type if needed.
8. If idle, simulate a cloned ball up to 30 ticks and automatically `StartSwing(3)` when a hittable ball approaches.
9. Run controller **last**: human samples mouse/keys and can toss/`Swing`; AI calls `Think`.
10. Update status/stamina; reset it on waiting/dead ball.

Consequences to preserve:

* A mouse click starts a toss or releases a backswing **after this tick's contact test**; its first effects are seen by later ticks. A toss does change the real ball immediately at the end of the current tick, so the next ball-first update advances it.
* `Swing` sets `swing=backswing+1` (normally 11), then the next player update increments to 12. With the normal table below, nominal contact is at counter 20, i.e. roughly 0.09 s after the click's controller update, not an instantaneous raycast.
* Both players integrate using the velocity selected on their previous update; a human's newly sampled velocity and the AI's newly thought velocity start affecting position on their next tick. AI think still sees the human's already-updated state because AI is second.
* New input should be latched into a per-tick command/snapshot. Do not call raylib input functions at arbitrary substeps or base simulation dt on render FPS.
* Keep simulation allocation-free in Go: C++ frequently copies a `Ball` and calls `Move` speculatively. Copying a plain Go struct is ideal, but speculative stepping must be side-effect free (see §7).

For a raylib desktop loop, use a monotonic accumulator (`frameSeconds` clamped only to avoid an extreme debugger catch-up), execute zero or more exact 10 ms ticks, and render once. A cap changes elapsed game time under sustained overload, so record it as a deliberate modernization rather than silent parity. Rendering may interpolate visual transforms, but all collision, AI, input edges, score, and RNG stay on integer ticks.

## 3. Ball state and flight equations

The canonical state is `Ball::{m_x,m_v,m_spin,m_status}` (`Ball.h:91-120`). `spin[0]` is horizontal curvature/side spin (positive documented as moving right), `spin[1]` is top/back spin (`Ball.h:93-105`). These are **gameplay coefficients**, not physical angular velocity in rad/s; do not feed them to a generic 3D angular-velocity integrator.

### 3.1 Free flight (`Ball::Move`, `Ball.cpp:135-179`)

Let `p=PHY`, `h=TICK`, `q=e^(-p*h)`, `s=(sx,sy)`, `g=9.8+5*sy`, and initial state `(x0,v0,s0)`. The method first computes a full-tick candidate:

```text
r = sx/p * (1-q)
vx = (vx0*cos(r) - vy0*sin(r))*q
vy = (vx0*sin(r) + vy0*cos(r))*q
vz = (vz0 + g/p)*q - g/p
sx_new = sx0*q
sy_new = sy0                       // no free-flight decay

if sx0 == 0:
  x = x0 + vx0/p*(1-q)
  y = y0 + vy0/p*(1-q)
else:
  x = x0 + vy0/sx0*(cos(r)-1) + vx0/sx0*sin(r)
  y = y0 + vy0/sx0*sin(r)     + vx0/sx0*(1-cos(r))
z = z0 + (p*vz0+g)/p^2*(1-q) - g*h/p
```

These are the equations at `Ball.cpp:152-173`, algebraically rearranged only for clarity. Horizontal speed has linear exponential drag and its direction rotates by `r`; side spin simultaneously decays. Vertical flight has linear drag and constant effective downward acceleration. Note the asymmetry: `spinY` does **not** decay until a bounce. If `sy < -1.96`, `g` becomes negative (upward acceleration in this model); do not clamp it if exact fidelity is required.

`CollisionCheck(oldX,oldV,oldSpin)` then may replace the candidate with a piecewise bounce result. If no bounce occurs, wall/floor/ceiling checks run against the full-tick candidate.

### 3.2 Racket hit and toss

`Ball::Hit` (`Ball.cpp:191-218`) sets `m_v` and both spin coefficients directly, plays sound, and maps status `6→4`, `7→5`, `3→0`, or `1→2`. It does **not** reposition the ball to the racket or preserve/inherit incoming velocity except insofar as `TargetToV`/`CalcLevel` used them. `Ball::Toss` (`Ball.cpp:229-240`) sets only `vz=power` and zeroes both spins; existing `x,y,vx,vy` remain (normally zero horizontal velocity at reset), then status becomes 6 for side +1 or 7 for side -1.

The active serve code tosses immediately on a button edge with power 1/2/3 m/s for left/middle/right (`HumanController.cpp:149-193`), or power 2 for AI (`ComPenAttackController.cpp:158-173`). `Player::Move` stalls a serving swing while `canServe && vz >= 0`, then increments it only once `vz < 0` (`Player.cpp:501-524`). Thus toss apex, not the nominal serve timing table alone, gates the forward serve. The disabled `#else` toss-at-counter code at `Player.cpp:525-546` and `swingType.toss` fields are **not active behavior**.

### 3.3 Net and table detection (`Ball::CollisionCheck`, `Ball.cpp:521-696`)

Detection compares the previous state with the full-tick candidate:

* A net crossing is possible when `oldY*newY <= 0`. Linear interpolation of **candidate endpoints** finds `netT=abs(oldY/((newY-oldY)/TICK))`; the interpolated `x,z` at that time must be within net height and width. Otherwise `netT=TICK*100` (sentinel “none”).
* A table crossing is possible when `(oldZ-TABLEHEIGHT)*(newZ-TABLEHEIGHT) <= 0`. Endpoint interpolation finds `tableT`, rejected if `<=0` or interpolated `x,y` are outside the rectangle.
* Only the earlier of net/table is handled in this pass. Equal times, crossings exactly at a surface, multiple bounces in one tick, and net followed by floor are not a robust continuous-collision system; preserve the broad algorithm first, then characterize edge cases with golden tests.

**Net (`netT < tableT`, `Ball.cpp:547-553`):** full-tick candidate velocity is modified as `vx *= 0.5`, `vy *= -0.2`, both spin components `*= -0.8`; then `newY = newVy*(TICK-netT)`. Notably `newX,newZ` remain the full-tick values and `x,z` are not reconstructed at impact. A net hit itself does not call `BallDead`; a later illegal bounce/floor/out event normally does.

**Table (`tableT < netT`, `Ball.cpp:555-639`):**

1. Update legality/status using `tableY = oldY + fullCandidateVy*tableT` (this is not the same interpolation used for tableT detection).
2. Reconstruct exact impact `x,y,z,v` and decayed `sx` at `tableT` from old state using the same analytic equations.
3. Apply bounce: `sx = oldSx*0.95` (source overwrites rather than multiplying the impact-decayed value), `sy = oldSy*0.8`; horizontal incoming impact velocity `(bvx,bvy)` gains `bvxy_unit * sy`; `bvz *= -0.8`.
4. Advance the remaining `TICK-tableT` from impact with the post-bounce state and the same closed-form flight equations.

The bounce source is `Ball.cpp:584-636`. Horizontal top/back-spin kick follows current horizontal velocity, **not world y**. There is no horizontal friction/restitution besides this kick. `hypot(bvx,bvy)==0`, invalid domains in targeting, and NaNs are not guarded in the original; Go should return an explicit invalid result in diagnostics but avoid silently changing normal trajectories.

### 3.4 Floor, walls, and ceiling

After net/table handling (except table returns immediately), `Ball.cpp:641-693` checks:

| Boundary | Position response | Velocity response | Rally |
|---|---|---|---|
| `abs(x)>4` | clamp to ±4 | `vx=-vx*TABLE_E/2` | `BallDead` |
| `abs(y)>6` | clamp to ±6 | `vy=-vy*TABLE_E/2` | `BallDead` |
| `z<0` | `z=0` | `vz=-vz*0.8`; `vy += sign(vy)*sy*0.8` | `BallDead` |
| `z>6` | `z=6` | `vz=-vz*0.1` | `BallDead` |

Floor `sign` is implemented as `vy>0 ? +1 : -1`, so zero uses -1. Bounds use strict `<`/`>`. These events can score during the ball-first phase before either player gets to hit.

## 4. Rally state machine, faults, scoring, and reset

### 4.1 Status meaning and legal transition graph

`Ball.h:107-119` defines the states; more precise operational interpretation is:

| State | Meaning |
|---:|---|
| 0 | side +1 hit/serve has completed its first required bounce; traveling before receiver's bounce |
| 1 | side +1 shot has bounced on side -1 court; **side -1 may hit** |
| 2 | side -1 hit/serve has completed its first required bounce; traveling before receiver's bounce |
| 3 | side -1 shot has bounced on side +1 court; **side +1 may hit** |
| 4 | side +1 serve hit, no valid bounce yet |
| 5 | side -1 serve hit, no valid bounce yet |
| 6 | side +1 toss, not yet racket-hit |
| 7 | side -1 toss, not yet racket-hit |
| 8 | waiting for server to toss |
| -1 | freshly dead; negative values count down |
| -1000 | initial state forcing reset |

Racket: `6→4`, `7→5`, `3→0`, `1→2` (`Ball.cpp:207-215`). Table on negative-y court: `2→3`, `4→0`, anything else dies. Table on positive-y court: `0→1`, `5→2`, anything else dies (`Ball.cpp:559-581`). This enforces one server-court bounce followed by one receiver-court bounce, and forbids a second bounce or volley before the receiver-court bounce. `Player::canHitBall` only permits `(3,+1)` or `(1,-1)` (`Player.cpp:1314-1321`), so hitting is not based solely on geometric proximity.

There is no separate “let”, service diagonal rule, edge-ball exception, or rally fault enum in this implementation. Any modern rule additions must be explicitly non-faithful options.

### 4.2 Point award

`BallDead` (`Ball.cpp:452-459`) only acts if current status is nonnegative. On the real global ball during play it calls `PlayGame::ChangeScore`, then sets status `-1`. `ChangeScore` (`PlayGame.cpp:185-201`) awards:

* **side -1 / `m_Score2`** when pre-death status is `0,3,4,6`;
* **side +1 / `m_Score1`** for every other live status (`1,2,5,7,8`).

In ordinary rallies this means “the side whose last hit/serve has not become a valid receiver-hittable shot loses”; states 3 and 6 are included in the explicit set, so a +1 fault after a valid incoming shot or an unstruck +1 toss also gives -1 the point. This is status-derived, not a separate last-hitter variable. Preserve the order **score using old status → set dead**, and ensure a point cannot be awarded twice.

`IsGameEnd` (`PlayGame.cpp:222-242`) implements:

* 5-point mode: first score >4, **no two-point lead requirement**;
* 11-point mode: either >10 and absolute lead >1;
* 21-point mode: either >20 and absolute lead >1.

Game end is checked only during the later ball reset (`Ball.cpp:468-508`), not immediately when `ChangeScore` increments. `EndGame` returns to selection on a win or title on a loss and resets points (`PlayGame.cpp:248-261`). `m_Game1/m_Game2` exist and affect service inversion but are never incremented in solo play, so there is effectively one game per solo match; do not invent best-of-N behavior.

### 4.3 Service rotation and dead-ball timing

`PlayGame::GetService` (`PlayGame.cpp:71-102`) starts side +1 and uses total points:

| Mode | Before deuce | At deuce |
|---|---|---|
| 5 | alternate every point (`total odd => -1`) | same rule (no separate branch) |
| 11 | alternate every 2 points via `total%4 >= 2` | both scores >9: alternate every point |
| 21 | alternate every 5 via `total%10 >= 5` | both scores >19: alternate every point |

The result is negated on odd `m_Game1+m_Game2`, though solo game counters never advance.

At every `Ball::Move`, negative status decrements. Status `-1` therefore becomes -2 on its first dead update; reset occurs once status `< -100`, i.e. the transition from -100 to -101 (`Ball.cpp:139-145`). That is **100 dead-ball Move calls / about 1.00 s after death**, not an independent render timer. Status 8 also calls `Reset` each tick, which keeps the waiting ball attached to the current server/racket (`Ball.cpp:468-505`). Reset sets `z=TABLEHEIGHT+0.15=0.91`, zeroes velocity (but not explicitly spin), chooses x/y from server position and swing hit offsets, then sets status 8. Human normal hit offsets are `(hitX=0.3,hitY=0)`; +1 adds x, -1 subtracts x, both add hitY.

`Player::Move` resets player status to 200 whenever ball state is 8 or exactly -1 (`Player.cpp:678-679,743-746`), which is another ordering-sensitive detail.

## 5. Player movement, swing timing, and racket outcome

### 5.1 Swing tables are counters, not seconds

`Player::Init` installs global `swingType` records (`Player.h:67-78`, `Player.cpp:396-430`). Every normal rally swing has the same active timing; type affects tactics and outcome, not animation duration:

| Type | backswing | hitStart | hitEnd | swingEnd | swingLength | hitX / hitY |
|---|---:|---:|---:|---:|---:|---:|
| normal, poke, smash, drive, cut, block | 10 | 20 | 20 | 30 | 50 | 0.3 / 0 |

Serve records are (`Player.cpp:416-419`):

| Serve | toss field (inactive) | backswing | hitStart=hitEnd | swingEnd | length | tossV field (inactive) |
|---|---:|---:|---:|---:|---:|---:|
| normal | 1 | 10 | 20 | 30 | 50 | 2.5 |
| poke | 20 | 85 | 100 | 115 | 200 | 4.0 |
| sidespin 1 | 20 | 60 | 80 | 95 | 150 | 3.2 |
| sidespin 2 | 20 | 80 | 100 | 120 | 200 | 4.0 |

Automatic backswing calls `StartSwing(3)` when a 30-step cloned forecast reaches a hittable state within relative-y interval `(-0.05,0.3)` (`Player.cpp:639-657`). At counter `backswing==10`, advancement pauses until the incoming ball status is 0 for +1 or 2 for -1; if the ball is exactly -1 it cancels (`Player.cpp:513-524`). `StartSwing` forecasts 20 ticks to choose fore/back and style (`Player.cpp:955-983`). `Swing` rejects mid-forward-swing calls, handles early/late status penalty, sets counter 11 and power 8, then forecasts 10 ticks and chooses style (`Player.cpp:901-943`).

The nominal rally sequence is therefore idle auto-backswing at 1 → counter 10 waits → click calls `Swing` → 11 → increments each tick → contact test at 20 → follow-through beyond 30, after which `m_afterSwing` may stall the counter → 50 resets. The stall applies only when `swing > swingEnd && afterSwing > 0` (`Player.cpp:501-507`). `m_afterSwing` is computed on a successful normal hit from incoming/outgoing speed difference, target difficulty, and spin (`Player.cpp:1076-1089`), then status is reduced by 2× (forehand/poke) or 3× (backhand), tripling recovery if status reached 1.

### 5.2 Contact gates

`Player::HitBall` (`Player.cpp:1033-1099`) executes on the single active contact counter (20 for all rally strokes). For serve, it requires `canServe` and:

```text
abs(player.x-ball.x) < 0.6
abs(player.y-ball.y) < 0.3
```

For a return it requires correct hittable status plus:

```text
abs(player.x-ball.x) < 0.6
forehand: (player.x-ball.x)*side < 0
backhand: (player.x-ball.x)*side > 0
-0.6 < (player.y-ball.y)*side < 0.3
```

There is **no ball-height/racket-z/racket-radius test**. On failure `swingError=MISS`; on success it computes a trajectory and calls `Ball.Hit`. Player spin intent is zeroed after every contact-window attempt (`Player.cpp:1096`), so style is chosen ahead of impact and does not continuously track mouse drag in the active code.

### 5.3 Return targeting (`CalcLevel`, `TargetToV`)

`Player::CalcLevel` (`Player.cpp:856-891`) computes:

```text
diff = abs(player.y-ball.y) * (forehand ? 0.15 : 0.10)
diff *= 1 + abs(incoming spinY)
level = 1 - abs(target.y)/(TABLELENGTH/16) * diff * DIFF_COEFF[style]
level *= power/20 + 0.5                  // power=8 on Swing => 0.9 factor
level = min(level,1)
maxSpeedXY = incomingSpeedXY * bounceRate + styleMaxSpeed
             - (abs(intended spinY)+abs(incoming spinY))*spinEffectRate
```

PenAttack/base defaults (`Player.cpp:60-63,101-121`) are bounce rates 0.6, spin-effect rates 3.0 forehand/4.0 backhand, all `DIFF_COEFF=1`, forehand max `{15,15,25,15,15,15}`, backhand `{12,12,18,12,12,12}` indexed by normal/poke/smash/drive/cut/block. `SwingError` separately labels y timing error perfect/great/good/boo at `<0.03`, `<0.1`, `<0.2`, otherwise (`Player.cpp:764-781`); the label itself does not directly modify the ball.

`Ball::TargetToV` (`Ball.cpp:288-336`) solves a shot to land exactly at `z=TABLEHEIGHT` at target x/y. If target and current ball are on the same y side, it directly uses `vMax*level*0.5` and does **not** solve net clearance. For an opponent-side target, it binary-searches horizontal speed in `[vMin=0.1,vMax=maxSpeedXY]` until width <=0.001, calculating time-to-target and time-to-net, choosing `vz` to land on target, and using net-crossing height `TABLEHEIGHT+NETHEIGHT` to shrink the interval. It then multiplies the last midpoint by `level` and recomputes velocity (`Ball.cpp:306-334`). The odd final-midpoint behavior and same-side shortcut should be retained in a fidelity port rather than replaced by an intuitive speed formula.

`getTimeToReachTarget` (`Ball.cpp:708-727`) analytically solves curved/dragged horizontal flight; no-side-spin time is `-ln(1-PHY*distance/speed)/PHY`. Side spin uses `theta=asin(distance*sx/(2*speed))`, rotates the initial horizontal vector by `-theta`, and uses `-ln(1-2*PHY*theta/sx)/PHY`. `getVz0ToReachTarget` is (`Ball.cpp:790-797`):

```text
vz0 = (PHY*targetDeltaZ + GRAVITY(sy)*t)/(1-exp(-PHY*t)) - GRAVITY(sy)/PHY
```

`Player::AddError` (`Player.cpp:1109-1141`) then rotates the solved 3D velocity by a random direction on a small error cone. Its magnitude derives from x/y offset, incoming spin, and `(200-status)/200 * pi/12`; early relative-y contact chooses random angle `[pi,2pi)` (net miss), otherwise `[0,pi)` (long miss). It uses process-global C `rand` via `RAND(N)` (`ttinc.h:141`), seeded once from milliseconds (`main.cpp:233-244`). For reproducible Go tests use an explicit seeded RNG injected into simulation and define the desired cross-language RNG policy; matching libc `rand` bit-for-bit is a separate compatibility task.

### 5.4 PenAttack shot selection

For the recommended first style, `PenAttack::SwingType` (`PenAttack.cpp:104-152`) always sets intended side spin to zero and chooses:

* Low ball on table (x/y within table and relative height/y slope below `NETHEIGHT/(TABLELENGTH/2)*0.5`): incoming backspin → poke, spinY=-0.8; otherwise normal, spinY=+0.4.
* Else ball below tabletop+net: forehand drive, spinY=+0.8; backhand repeats the poke/normal choice based on incoming backspin.
* Else high ball (`abs(y)<TABLELENGTH/2+1` and `z>TABLEHEIGHT+NETHEIGHT`): smash, spinY=+0.2.
* Else normal, spinY=+0.4.

The `spin` argument (mouse button 1/2/3) effectively decides fore/back in `Swing`, not topspin strength for PenAttack. Serve intent differs: `Player::StartServe` indexes a 4-serve × 3-button matrix (`Player.cpp:65-70,992-1024`), e.g. normal serve button 1 gives `(0,0)`, button 2 `(0,0.1)`, button 3 `(0,0.2)`; poke and side serves provide back/side spin.

### 5.5 Serve solver

`Player::HitBall` serve branch (`Player.cpp:1038-1058`) adjusts status for x offset, computes a level 0.90–0.95 based on target depth and y offset, calls `Ball::TargetToVS(target,level,spin,v)`, then `Ball.Hit`. `TargetToVS` (`Ball.cpp:349-445`) is a numerical search, not a simple toss:

* Scan candidate first-bounce y from `-TABLELENGTH/2` to `+TABLELENGTH/2` in **0.01 m increments** (the loop reuses `TICK` as a distance increment), retaining only server-side candidates.
* Nested binary searches solve horizontal speed (0.1..30, tolerance .001) and first-bounce x across table width (tolerance .001), using analytic pre/post-bounce flight to hit the requested second-bounce target.
* Bounce model in the solver approximates rotation as `spinX*t` before drag and adds `0.8*spinY` along horizontal velocity; this differs slightly from live collision code (`Ball.cpp:382-396`).
* Require post-first-bounce height near zero at target (`abs(z)<=0.01`) and net clearance above `NETHEIGHT+(1-level)*0.1`; among candidates choose greatest horizontal speed (`Ball.cpp:424-437`).

Port this solver faithfully before tuning serves. Add finite/domain guards around `asin`, square roots, zero velocity, and failed searches; the original can propagate NaN or return zero velocity on no solution.

### 5.6 Human controls relevant to the simulation

`HumanController::KeyCheck` (`HumanController.cpp:96-196`) maps keyboard rows to discrete opponent-side target x/y (`MoveTarget`, lines 301-369), space cycles serve type on key edge, and left/middle/right click selects 1/2/3. Mouse position maps to planar velocity, scaled by side and divided by 4; while counter is between backswing and hitStart it freezes movement and records drag (`lines 128-147`), although PenAttack's active swing selection does not use that drag. Human auto-assist forecasts to impact and adds a capped correction of up to 2 m/s per axis, divided by `gameLevel+1`; the y correction applies only for y error >0.3 (`Player.cpp:1260-1312`). The original pointer also eases 1/16 toward screen center per tick (`Event.cpp:369-375,838-847`). A modern input mapping can change presentation, but preserve the resulting tick commands if validating against original traces.

## 6. AI update architecture (PenAttack first)

AI is not a separate physics path. `Player::Create` attaches `ComPenAttackController` to the same `PenAttack` player (`Player.cpp:321-374`), and `ComController::Move` calls `Think` once per player tick, adding a status penalty if velocity change exceeds `0.8-gameLevel*0.1` (`ComController.cpp:89-102`). `gameLevel` is easy=0, normal=1, hard=2, tsuborish=3 (`ttinc.h:154`).

`ComPenAttackController::Think` (`ComPenAttackController.cpp:64-228`) has these stages:

1. **Refresh plan only on nonnegative ball-status changes.** `_prevBallstatus` change calls `Hitarea`; it is not updated on negative states. `ComController::Hitarea` (`ComController.cpp:163-190`) simulates a cloned ball to death when opponent has hit, chooses the highest forecast point on the receiver's side within `TABLELENGTH/2-0.5 < abs(y) < TABLELENGTH/2+1`, otherwise uses serve `(0, side*-(TABLELENGTH/2+0.2))` or home `(0, side*-(TABLELENGTH/2+0.5))`. Serve x can randomly be ±target.x. This uses perfect foresight of the deterministic model, limited by difficulty margins and tactical choices rather than sensor noise.
2. **Estimate arrival** with the deliberately simple `hitT=(_hitY-ball.y)/ball.vy-TICK` (not the full curved-flight inverse), and choose racket x at player x ±0.3 according to which is nearer the planned hit x.
3. **Accelerate toward plan.** While `10 < swing <= 20`, do not change velocity. Otherwise each axis moves current velocity toward required `(target-current)/hitT` by at most **0.1 velocity unit per tick**. With no positive hitT, a stopping-distance heuristic applies ±0.1. When rally-active, clamp each axis to ±5 m/s; otherwise cap PenAttack total speed to 1 m/s.
4. At **swing==19**, choose target x based on difficulty and opponent. Easy width is `TABLEWIDTH/4`, normal `TABLEWIDTH/2`, hard/tsuborish `TABLEWIDTH`; eight discrete lanes are ±1/16, ±3/16, ±5/16, ±7/16 of width. Compensate target for AI's own x velocity, then clamp (`ComPenAttackController.cpp:238-330`).
5. **Serve only when settled:** status 8, correct server, `abs(vx),abs(vy)<0.2`, position within 0.1 of plan, and swing 0. Then toss power 2, `StartServe(3)`, and set target depth `TABLELENGTH/6*side`.
6. **Decide return by forecast.** When `abs(ball.y+ball.vy*0.1-_hitY)<0.2`, simulate **9 ticks**; estimate player position 0.08 s ahead. If cloned ball is hittable, relative-y lies in `(-0.6,0.3)`, and swing<=10, simulate one additional tick and wait if y alignment would improve and current error exceeds `LEVELMARGIN = 0.30/(gameLevel²*2+1)` (`ComController.h:29`). Otherwise update hit plan, set target depth from predicted height, and call `Swing(3)` or `Swing(1)` according to fore/back (`ComPenAttackController.cpp:176-225`).

Because the base `Player::Move` auto-backswing runs before `Think`, AI shares the same counter-10 hold and `Swing` release machinery as the human. Preserve this; a direct “AI hits when near” controller will produce visibly different rallies.

**Original initialization defect:** `ComPenAttackController(Player*)` and `ComPenDriveController(Player*)` do not explicitly invoke `ComController(parent)`, so C++ default-constructs the base (`ComPenAttackController.cpp:46-48`, `ComPenDriveController.cpp:46-50`). The base's default constructor does not initialize built-in members `_prevBallstatus`, `SERVEPOSITION*`, or `HOMEPOSITION*` (`ComController.cpp:37-47`); only its `vector2d _hitX` gets a constructor. PenAttack/PenDrive planning fields are therefore indeterminate in this checkout. ShakeCut does invoke `ComController(parent)` and is initialized (`ComShakeCutController.cpp:47-50`). This is a portability/UB bug, not a useful gameplay constant: initialize Go AI deliberately to the documented/default values (`prevStatus=0`, hit `(0,-TABLELENGTH/3)`, serve y `-(TABLELENGTH/2+0.2)`, home y `-(TABLELENGTH/2+0.5)` for PenAttack), and record this as a justified deviation needed for reproducibility.

The other AI styles reuse most of this controller with different home positions, speeds, hit-area logic, and shot parameters (`ComPenDriveController.cpp`, `ComShakeCutController.cpp`, `PenDrive.cpp:148-200`, `ShakeCut.cpp:204-240`). They are appropriate follow-ups only after the shared player/ball core passes traces. For reference, PenDrive home is 1.0 m behind its end line and non-rally cap 1.5; ShakeCut home is also 1.0 m back with a roughly 1.99 m/s cap. PenDrive/ShakeCut also change bounce rate, speed, spin response, and serve parameters.

## 7. Critical sequencing and side-effect hazards

### Ball-first asymmetry

`SoloPlay.cpp:135-138` is authoritative. Ball collisions can change status, score, or reset before human contact. Human may hit and change the ball before AI's update in the same tick; AI therefore sees the newest outgoing status. Reordering to players-then-ball, or running controllers concurrently, changes timing and outcomes.

### Speculative `Ball::Move` must be pure

Forecasts call the same `Move` used for live play (`Player.cpp:643-656,925-929,967-970,1264-1271`; `ComController.cpp:112-133`; `ComPenAttackController.cpp:180-204`). C++ avoids scoring cloned balls through `this == &theBall` checks in `BallDead`, sound, and reset/game-end paths (`Ball.cpp:193-195,453-458,492-495,555-558`). A Go `Step(*Ball)` should naturally mutate only the supplied value, but it must return **events** (bounce, death/point candidate, reset needed) rather than play sounds, increment global score, reset players, or end the game. The live world commits events; forecasts discard them. This is cleaner than reproducing global-pointer identity checks and prevents forecast RNG/audio/score leaks.

There is a subtle original behavior to decide explicitly: a forecast reaching reset can call `Ball::Reset` and read live service/player state even though scoring is suppressed. For a clean slice, make `Step` take an immutable read-only world/context and return reset positioning data; never allow it to mutate the real match. Characterize forecasts that cross death/reset before promising exact long-horizon trace parity.

### Contact is attempted once, then intent clears

Rally `hitStart==hitEnd==20`, and player update increments before contact. Do not implement a multi-tick overlap that repeatedly re-hits the same ball. `Ball.Hit` changes status immediately, and the second player can only act on that new state.

### RNG and history

Global `rand` affects error, AI target, and serve positioning. Forecasts do not intentionally consume RNG, but `Hitarea` does on status-8 planning. If exact replay matters, record the seed/RNG stream and per-tick input commands. `MAX_HISTORY=1024` ticks (~10.24 s) is used for mouse edges, backtrack, and smash replay (`ttinc.h:88`, `Event.cpp:342-399`). Replay is optional and should not contaminate live simulation in the first port.

### Original quirks/bugs not to “fix” silently

* Center-point collisions and absent z test at racket (§1, §5.2).
* Net response mixes impact time with full-tick candidate coordinates (§3.3).
* Table legality uses `oldY + candidateVy*tableT`, while table detection interpolates endpoints (§3.3).
* Table bounce resets `sx` from old spin×0.95 instead of decaying impact spin first, while `sy` never decays in free flight.
* Dead state decrements once before the reset check, yielding the timing described in §4.3.
* `Event::IdleFunc` uses `millitm > 1000`, not `>=1000` (`Event.cpp:216-220`), allowing a nominal 1000 ms marker; avoid reproducing wall-clock bookkeeping bugs in a new accumulator.
* `Player::StartServe` uses a different matrix indexing expression from `ShakeCut::StartServe` (`Player.cpp:1007-1011` vs `ShakeCut.cpp:176-180`); the base/PenAttack expression is the one to validate first, not “correct” from intuition.
* The global ball is default status -1000 and resets on the first move (`Ball.cpp:63-65,143-145`); title mode also warps it to -1000 (`Title.cpp:135`). Initialize slice state deliberately to waiting-for-service rather than depending on menu side effects.
* PenAttack/PenDrive AI has the uninitialized planning fields described in §6; use explicit documented defaults rather than reproducing undefined behavior.
* `TargetToV`, `TargetToVS`, and bounce math contain unguarded zero divides, `asin`/sqrt domains, and possible no-solution outputs. Add checked math and fallback telemetry without changing valid-domain results.
* `RAND(N)` can theoretically return N when `rand()==RAND_MAX`, leaving switch values unchanged; a modern RNG should normally use `[0,N)`, but this is an observable parity difference at an extreme.

## 8. Practical playable vertical slice: port order

### Phase A — pure simulation kernel and golden tests (highest value)

Create a small Go package with no raylib imports:

```text
Vec2, Vec3 (float64)
Ball { X, V Vec3; Spin Vec2; Status int }
Player { Side, X, V, Target, Status, Swing, SwingType, SwingSide,
         AfterSwing, Power, SpinIntent, ... }
Match { Ball, Human, AI, Score[2], Tick, Phase, RNG, Config }
StepBall(b *Ball, ctx ReadOnlyWorld) []BallEvent
StepMatch(input TickInput) []MatchEvent
ForecastBall(b Ball, n int) Ball / trajectory
```

Port in this order:

1. Constants, coordinates, status enum, analytic `StepBall`, table/net/floor/wall response.
2. Pure forecast and solvers (`TargetToV`, time/height helpers), then `TargetToVS`.
3. Rally legality, point award, dead countdown, service rotation/reset, and 11-point end condition.
4. PenAttack player counters, automatic backswing, `Swing`, contact gates, style selection, `CalcLevel`, `AddError`, recovery/status.
5. Minimal tick-latched input: movement velocity, target grid, three click types, serve cycle.
6. `ComPenAttackController` exactly enough for serving, forecast hit area, acceleration, waiting, target choice, and swinging.

Use 11-point rules for the slice even though the original default config is easy/21 points (`RCFile.cpp:33-40`); expose 5/11/21 later. Defer replay, networking/backtrack, training/practice, other player styles, music, GUI menus, models/animation, camera niceties, and match ladder.

### Phase B — thinnest raylib shell

* One window, fixed 100 Hz accumulator, simple perspective camera from near side, table/net/floor lines, ball sphere, two capsule/box players, target marker, score and serve prompt.
* Render directly from latest simulation state first. Add interpolation only as a view concern; never feed interpolated positions back to simulation.
* Map mouse/keyboard to a `TickInput` snapshot and queue button edges so clicks between simulation ticks are not lost. Pause by freezing simulation accumulation/ticks explicitly.
* Consume committed events for racket/table sound and score display. Do not let audio, rendering, or particle code alter RNG or simulation state.

### Phase C — fidelity harness before content

Best tests are trace-based, not just “a rally eventually happens”:

1. **Equation fixture:** fixed x/v/spin for 1, 10, and 100 ticks, including zero/nonzero side spin and positive/negative spinY; assert positions/velocities/spin within tight tolerance.
2. **Collision fixtures:** bounce on each court, illegal second bounce, net crossing just below/inside/above top, floor/wall/ceiling, and simultaneous/near-simultaneous net-table cases. Assert event order and remaining-tick state.
3. **State/score table:** every legal and illegal status/court bounce transition; all pre-death statuses and correct recipient; no double point; 100-tick reset; 5/11/21 service and end rules, especially 10–10 and 20–20.
4. **Swing timeline:** auto-backswing hold, click release, contact exactly at 20, miss gates, fore/back sign, follow-through penalty, serve falling-ball gate.
5. **Targeting:** same-side and cross-net `TargetToV`, normal/poke/side serve solutions, max-speed/level behavior, net clearance and bounce landing error.
6. **Deterministic solo traces:** scripted tick inputs and seeded RNG; hash/log tick, ball state, both player states, score, and events. Compare with an instrumented original C++ build where feasible. If exact C++ `rand` parity is deferred, use a repeatable Go RNG and compare deterministic no-error fixtures separately.

For original differential tests, instrument around `Event::Move`/`SoloPlay::Move`, logging **after each full tick** in the same order as `Event::Record`. Separate live events from forecast calls. This will expose ordering errors much faster than visual tuning.

### Definition of “playable faithful slice”

A new game starts at 0–0; correct side serves; human can move, aim, toss, select a serve, and hit returns; PenAttack AI serves and rallies using the same state machine; legal/illegal bounces and net/floor faults award exactly one point; service rotates; dead ball resets after one second; an 11-point win-by-two game ends and can restart. Ball paths and hit timing should match original traces before adding visual polish or additional styles.

## 9. GPL and attribution considerations

The original source headers explicitly grant **GNU GPL version 2 or (at your option) any later version** (for example `Ball.cpp:8-22`, `Player.cpp:8-22`), and `csmash/COPYING` contains GPLv2. The current top-level port `LICENSE` is also GPLv2, which is a valid option under “version 2 or later,” but by itself it does not preserve every required notice or communicate the upstream provenance.

For a faithful code port/translation, treat the result as a derivative work, not as a clean-room reimplementation:

* Retain upstream copyright notices (notably Kanna Yoshihiro and other contributors listed in `AUTHORS`/`CREDITS`), license notices, and no-warranty notices in copied/translated source as appropriate. Add prominent notices identifying modified/port files and changes rather than implying the Go code is untouched upstream.
* Distribute the complete corresponding source and build scripts for distributed binaries under the chosen GPL terms, with a copy of the license and clear copyright/attribution notices. Do not relicense copied simulation code as MIT/BSD or make the combined distributed port proprietary. If selecting GPLv3 under “or later,” verify all other copied assets/dependencies and obtain legal review where needed; GPLv2-only is the simplest reading of the existing top-level license.
* The GPL requires an interactive-program copyright/no-warranty/redistribution notice in the circumstances described by GPLv2 §2(c); provide an accessible in-app/about notice and license text. This audit is not legal advice.
* Models, textures, sounds, and opening music can have distinct authorship. Audit each asset before reuse; `AUTHORS` credits, for example, Hideaki Tanabe for opening music and Dan for the player model prototype. Do not assume every binary asset is covered merely because code headers are GPL.
* raylib/raylib-go and other dependencies have their own licenses; keep their notices and verify compatibility when distributing a combined binary. Static linking does not remove GPL corresponding-source obligations.
* If reusing code/assets from `reference/cannonsmash-web`, audit its `LICENSE`, `NOTICE`, and provenance separately; the fact that it is a reference does not grant independent permissions. This report relies on the original C++ for behavior.

## Primary source map

| Concern | Original authority |
|---|---|
| Global dimensions, tick, drag/gravity, RNG | `ttinc.h:41-72,140-155` |
| Main wall-clock loop and history | `Event.cpp:162-262,342-399`; `main.cpp:329-411` |
| Solo tick order | `SoloPlay.cpp:105-156` |
| Ball state and docs | `Ball.h:39-129` |
| Flight/hit/toss/target solvers | `Ball.cpp:135-240,288-445,698-797` |
| Death/reset/collisions | `Ball.cpp:452-508,521-696` |
| Scoring/service/game end | `PlayGame.cpp:71-102,185-261` |
| Player update/counters/movement/status | `Player.cpp:396-430,495-746` |
| Swing/contact/outcome | `Player.cpp:764-781,856-1141,1184-1205,1260-1330`; `PenAttack.cpp:104-152` |
| Human commands | `HumanController.cpp:74-196,300-369` |
| AI shared forecast/planning | `ComController.cpp:89-190`; `ComController.h:29` |
| PenAttack AI | `ComPenAttackController.cpp:64-330` |
| Original defaults | `RCFile.cpp:33-52` |
| License/credits | `COPYING`; source headers; `AUTHORS`; `CREDITS` |
