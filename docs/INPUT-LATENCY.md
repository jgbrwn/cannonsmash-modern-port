# Input latency and mouse fidelity (0.6.6 / 0.7)

## Bottom line

The reported sluggishness has a credible **host/input** explanation; it does not
justify changing ball, swing, stamina, or solver constants. Both originals poll
OS events, run every elapsed 10 ms tick, retain button history, and physically
warp the pointer after the tick batch. The app instead reads raylib state once
per render frame, reuses it for all ticks, clamps elapsed time to 100 ms, and
calls `SetMousePosition` after every tick. This makes movement and click timing
render-frame dependent.

Two separate arithmetic mismatches also existed: the C++ mouse-to-velocity
quotient is integer, not continuous; and scaling to/from 800x600 before every
recenter truncates repeatedly at non-800x600 sizes. `internal/sim/input.go` was
changed concurrently with this investigation to restore integer division; the
remaining frontend issues are unchanged.

**Windows is the reported platform and the primary concern.** The Linux/X11
measurements below only check raylib behavior; they are not Windows feel or
latency measurements. No native visual comparison was needed or performed.

## Actual original path

The sources are the official 0.6.6 archive and pinned 0.7 checkout
`31262b4ae8d0ee9b6e08418250385a4f2850f69a`.

| Stage | 0.6.6 | 0.7 |
|---|---|---|
| Drain events before ticking | `main.cpp:336-368` | `main.cpp:329-409` |
| Event callbacks update the current history slot | `Event.cpp:479-523` | `Event.cpp:479-532` |
| Compute all elapsed 10 ms ticks, with **no catch-up cap** | `Event.cpp:158-189` | `Event.cpp:192-221` |
| Run gameplay with the current slot | `Event.cpp:174-182`; `SoloPlay.cpp:117-124` | `Event.cpp:204-214,250-260`; `SoloPlay.cpp:135-138` |
| Advance history and recenter its coordinates after each tick | `Event.cpp:382-405,826-835` | `Event.cpp:342-375,838-847` |
| Physically `SDL_WarpMouse` once after the whole batch | `Event.cpp:199-203` | `Event.cpp:231-235` |
| Present if needed | `Event.cpp:205-207`; `BaseView.cpp:306` | `Event.cpp:237-238`; `BaseView.cpp:600` |

The old millisecond accumulator has a boundary quirk (`> 1000`, not `>= 1000`),
but it neither discards a long frame's whole ticks nor limits catch-up to 10/12.
Do not copy the commented-out `usleep` as evidence of a frame limiter.

Buttons are held state in the history slot, copied to the next slot after every
tick. `Player::Move`/`HumanController` then detects the edge. For a press and
release queued before a multi-tick batch, the release clears the *same current
slot*, so none of that batch sees a click that came and went entirely between
polls. If the button was already down when the batch began, however, every tick
before the release-processing poll retains it. The app's raylib state holds a
same-poll click for a render frame instead: its first tick sees the edge and its
second catch-up tick already sees release. Exact fidelity therefore requires
event timestamps/order, not just a generic promise never to drop clicks.

Both play views also **hide and grab** input (`0.6.6 PlayGameView.cpp:48-49`;
0.7 `PlayGameView.cpp:65-66`). Hiding alone is not grabbing, but raylib's
`DisableCursor` is not a drop-in SDL grab either (see below).

## Current app path and proven differences

`internal/app/app.go` currently:

1. Measures wall time at frame start and clamps `dt` to 0.1 s (`:171-179`), then
   samples mouse position, target key and held buttons once (`:502-508`).
2. Advances up to 12 ticks with that identical `sim.Input` (`:512-537`).
3. Recenters `g.input` and calls `SetMousePosition` after **each** tick
   (`:533-536`), then presents once (`draw`, `:556-592` in the baseline file).
4. Uses VSync plus `SetTargetFPS(120)` by default (`:92-94,113-125`). VSync may
   impose the lower refresh cap; target FPS is only a maximum. Raylib polls
   events at the end of `EndDrawing`, for the next update (`rcore.c:918-949`).

At a steady 30 FPS, input is sampled about every 33.3 ms and shared by 3-4
ticks; at 60 FPS, every 16.7 ms and shared by 1-2 ticks. Thus render stalls can
add tens of milliseconds before a movement or press reaches simulation. Frames
over 100 ms additionally lose simulation time because of `dt` clamping, unlike
both originals. Raising the target cannot make rendering faster, and no frame
interpolation removes input latency.

This is not an argument to run physics per render frame. Keep both rulesets at
100 Hz; improve event delivery to those ticks.

## Exact movement arithmetic

At the original 800x600 window:

```text
x velocity = trunc_toward_zero((mouseX - 400) / 20) * side / 4
y velocity = trunc_toward_zero(-(mouseY - 300) / 15) * side / 4
```

The first division is C++ `long`: pointers/history and window dimensions are
`long` (`0.7 Event.h:101-105`, `HumanController.cpp:139-146`; 0.6.6
`Event.h:86-90`, `Player.cpp:807-813`). In 0.7, `vector3d` is
`Vector<3,double>` (`Player.h:32-34,184`), whose `operator/=(float_t)` multiplies
by `1/a` (`matrix:377-419`). In 0.6.6, `m_vx/m_vy` are doubles
(`Player.h:139-141`) and `/= 4` is direct floating-point division. So only the
quotient before `/4` is quantized.

Examples for positive X displacement:

| pixels from center | original X velocity | former continuous Go velocity |
|---:|---:|---:|
| 0.99 | 0 | 0.012375 |
| 1 | 0.0125 | 0.0125 |
| 1.99 | 0.0125 | 0.024875 |
| 3.99 | 0.0375 | 0.049875 |

Small offsets therefore produce a real deadband/step difference, not a need to
retune movement speed. Keep the integer conversion truncating toward zero for
negative offsets too, and retain the original `/4` order.

`mapMouse` itself is a sensible host adaptation: 800x600 is the original fixed
window (`ttinc.h:42-43`, `BaseView.cpp:42-43`). But the repeated round trip
`native -> fractional virtual -> trunc/recenter -> trunc native` is lossy. For
example, at width 1280 the first native warp after virtual X=690 is 1048; the
second tick maps that to virtual 655 and warps to native 1044 (virtual 652.5).
Two recenters in uninterrupted integer virtual history instead give
690 -> 671 -> 654. Repeating the round trip every tick changes decay and speed.
This is a rounding/order bug, not a physics constant issue.

## Windows raylib semantics (raylib-go v0.63.0 / raylib 6.2)

For the default Windows backend (`cgo_windows_win32.go` selects
`PLATFORM_DESKTOP_WIN32`):

- `HideCursor` calls `SetCursor(NULL)` and only changes visibility
  (`platforms/rcore_desktop_win32.c:1702-1716`). Ordinary `WM_MOUSEMOVE` still
  supplies absolute client coordinates while unlocked (`:2878-2897`).
- `SetMousePosition` while unlocked converts client to screen coordinates,
  calls physical `SetCursorPos`, and on success immediately updates
  `CORE.Input.Mouse.currentPosition` (`:1865-1884`). Therefore a later
  `GetMousePosition` in that frame sees the set value; same-frame stale-cache
  behavior is **not** the Win32 explanation. Actual `WM_MOUSEMOVE` messages are
  drained in the next `PollInputEvents` (`:1953-2030`).
- Win32 also defers a press+release in one polling frame, keeping the press for
  that frame (`:3379-3414`). This prevents total loss of a short click, not the
  multi-tick held-history difference above.
- `DisableCursor` registers raw input, hides, and clips the OS cursor to a 1x1
  center (`:1748-1770,3331-3346`). Raw deltas then integrate the virtual
  position (`:3431-3477`), while `SetMousePosition` is refused with a warning
  (`:1865-1884`). It changes absolute coordinates into relative/raw behavior
  and disables the required physical recenter warp. The cursor-disable
  experiment was consequently reverted.

Windows DPI can matter: Win32 uses `roundf(x/scale)` for the OS warp and stores
that scaled value, while `GetMousePosition` applies raylib's mouse scale again
(`rcore.c:4258-4265`). Test the actual release at 100%, 125%, 150% and 200%
scaling before changing mapping. Do not infer this from X11.

For completeness, the default Linux/X11 backend also updates its cached position
and physically warps when unlocked (`rcore_desktop_x11.c:1830-1840`). Wayland
cannot generally warp an unlocked pointer (`rcore_desktop_wayland.c:1928-1939`),
but that is irrelevant to the Windows report.

## Measurements and limits

A small X11 runtime probe with a hidden, unlocked cursor called
`SetMousePosition(420+n,310+n)` and immediately read back the same coordinates
on every one of 10 frames. A separate 30 FPS probe observed an injected ~3 ms
click as down/pressed on one frame and released on the next. These confirm the
backend source behavior above; neither is a Windows benchmark.

Current source was also benchmarked on Linux Mesa llvmpipe at 960x640, LOW,
original models, 90 frames after 30 warmup frames:

| requested FPS cap | mean frame ms | p50 | p95 | sim ticks/frame |
|---:|---:|---:|---:|---:|
| 60 | 16.758 | 16.664 | 17.039 | 1.667 |
| 120 | 15.199 | 14.539 | 24.009 | 1.522 |
| 1000 | 16.140 | 16.011 | 21.538 | 1.622 |

This only demonstrates that the FPS argument cannot overcome rendering cost.
It is not representative of the reporter's Windows GPU, and `ticks_per_frame`
includes benchmark timing artifacts; it is not an end-to-end latency metric.

## Safe fixes, in order

1. **Preserve an input timeline in the frontend.** Drain timestamped OS events
   or add a narrow raylib/backend adapter that queues motion/button transitions
   with their times. Apply each event to the tick containing its timestamp and
   hold state between events. Keep `sim.Input` and both rulesets unchanged.
   At minimum, preserve a press indication when a render frame has no tick, and
   deliver it on the next tick. Do not blindly stretch every short click across
   a catch-up batch: C++ drops a press+release that occurred entirely between
   polls. That mitigation is only partial and does not restore motion timing.
2. **Keep integer virtual pointer history separate from the OS cursor.** Run
   `SetNextMousePointer` exactly once per tick in 800x600 integer space. Do not
   scale/truncate back to native between virtual ticks. Reconcile real motion
   into the current virtual slot, and convert once when issuing the OS warp.
   Add negative-coordinate and non-4:3 window tests.
3. **Warp once per event/tick batch, after stepping, like `IdleFunc`.** Use
   `HideCursor` plus unlocked `SetMousePosition` on Windows, not
   `DisableCursor`. Check `SetCursorPos` success and focus/foreground state;
   pause or show the cursor on focus loss. Avoid multiple native warps per
   render frame.
4. **Do not silently discard elapsed gameplay time.** Match original unbounded
   catch-up for ordinary stalls, or explicitly document and test a bounded
   overload policy. Any pause/reset policy belongs in host lifecycle code, not
   altered physics. Add a deterministic 150 ms/250 ms frame test proving ticks
   and button-held duration are preserved.
5. **Measure before tuning presentation.** On Windows record event timestamp,
   update tick, draw submit and actual frame time; test LOW, VSync on/off and
   30/60/120 caps. Lower render cost and sensible presentation pacing may reduce
   latency, but VSync/FPS changes alone do not fix tick-stream fidelity.
6. **Retain integer source arithmetic.** Add table tests around +/-0.99,
   +/-1.00, +/-1.99 and +/-20 pixels, plus 125/150/200% DPI and resized windows.
   No ball/swing/solver constants should change for these fixes.

### Minimum acceptance tests on the reporter's Windows setup

- A scripted slow left/right ramp produces identical per-tick integer velocity
  sequences at 30, 60 and 120 render FPS for the same timed OS event trace.
- Clicks around a 3-tick catch-up batch have the same swing-start tick and held
  history as the C++ event-order model: a press already held at batch start
  survives until its release-processing poll; a click wholly between polls does
  not create a spurious swing.
- Pointer history and physical warp destination match after 1, 2 and 10 ticks
  at 800x600, 1280x800, 1920x1080 and common DPI scales.
- A 150 ms stall does not silently drop ticks; an intentional drag/breakpoint
  policy, if retained, is explicit and tested.
- The same scripted input replay passes for Classic and 0.7 without changing
  their existing deterministic simulation fingerprints.

## Implemented follow-up (current source)

- Both rulesets now preserve the source's integer division before the floating
  `/4`, including C++ truncation toward zero. Table tests cover positive,
  negative and sub-unit offsets.
- The frontend retains virtual pointer history separately from native pixels,
  recenters it once per tick, and issues one physical warp after each batch.
  Hidden, unlocked `SetMousePosition` is retained; raw-delta `DisableCursor`
  was explicitly rejected.
- Elapsed-time clamping and the 12-tick catch-up cap are removed. Focus loss
  pauses active play, and paused frames establish a fresh time origin so the
  pause itself is not replayed on resume.
- A press already held at poll time remains down throughout that catch-up
  batch. A same-poll press+release is not stretched; this matches SDL's
  current history slot. A press on a render-only frame is deferred once to the
  next tick, avoiding high-FPS event loss without altering swing physics.

These are host/input fidelity fixes, not movement-speed or power tuning. Unit
tests cover pointer arithmetic and batch state; real X11 interaction has been
smoke-tested. **Windows DPI scaling, native event timing and subjective mouse
feel still require testing with the actual Windows release.**
