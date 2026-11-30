# Original CannonSmash mouse mechanics investigation

## Conclusion

**For the authoritative 0.7.0 source, faster or harder mouse movement during a swing does not directly increase shot power.** `m_dragX/Y` are recorded, but no active gameplay code reads them. A normal accepted rally `Swing(...)` sets `m_pow = 8`; the outgoing shot is then solved from target, contact/position, incoming ball, spin intent, and status-derived quantities.

That conclusion needs two qualifications:

1. **The recollection has credible historical and documentary roots.** Official 0.4.5/0.4.6 releases charged power while a mouse button was held. The official 0.6.6/0.7.0 tutorial also says, “You can add spin to the ball by dragging the mouse while swinging.” Neither is evidence of mouse-*speed* setting power in 0.7.0.
2. **Mouse movement can still change whether and how well a shot is hit indirectly.** Before the forward-swing input freeze, it controls player velocity and therefore contact position. Contact position and click timing affect level, error, style selection, and misses. Correlation with harder-looking shots is therefore plausible without a direct drag-velocity-to-power mechanism.

No genuine drag-to-spin implementation was found in the 591 commits of the upstream Git history. Every historical `m_dragX/Y`/`GetDragX/Y` occurrence is declaration, mouse-delta assignment, copy/load, or logging—not a hit, spin, target, or power calculation. This is a source-history result, not proof that every unofficial patch or binary ever built behaved identically.

## Sources checked

- Authoritative checkout: [`nan/cannonsmash` at `31262b4ae8d0ee9b6e08418250385a4f2850f69a`](https://github.com/nan/cannonsmash/tree/31262b4ae8d0ee9b6e08418250385a4f2850f69a), identifying itself as 0.7.0 in `csmash/ttinc.h`. All GitHub file/line links below use this full commit unless noted otherwise.
- Complete upstream history fetched from the same repository: 591 commits, beginning with the 2000-04-01 initial check-in and ending at 0.7.0 (2008-03-26). No release tags are published there.
- Official SourceForge release tarballs, independently inspected rather than inferred from Git: [0.4.4](https://sourceforge.net/projects/cannonsmash/files/CannonSmash/0.4.4/csmash-0.4.4.tar.gz/download), [0.4.5](https://sourceforge.net/projects/cannonsmash/files/CannonSmash/0.4.5/csmash-0.4.5.tar.gz/download), [0.4.6](https://sourceforge.net/projects/cannonsmash/files/CannonSmash/0.4.6/csmash-0.4.6.tar.gz/download), [0.4.7](https://sourceforge.net/projects/cannonsmash/files/CannonSmash/0.4.7/csmash-0.4.7.tar.gz/download), and [0.6.6](https://sourceforge.net/projects/cannonsmash/files/CannonSmash/0.6.6/csmash-0.6.6.tar.gz/download). The [official project file feed](https://sourceforge.net/projects/cannonsmash/rss?path=/) corroborates their release identities/dates. Version 0.6.6 is the last source release listed on the official site; 0.7.0 is established by the authoritative Git source.
- Bundled official tutorial bitmaps and their demo source, plus the official English/Japanese homepages and archived early pages. The TypeScript/web remake was **not** used as authority.

## Exact 0.7.0 input-to-hit path

### Buttons and power: the earlier shorthand was wrong

[`HumanController::KeyCheck`, lines 163-192](https://github.com/nan/cannonsmash/blob/31262b4ae8d0ee9b6e08418250385a4f2850f69a/csmash/HumanController.cpp#L163-L192) calls `Swing(3)`, `Swing(2)`, or `Swing(1)` on right/middle/left button edges. It would therefore be misleading to say those calls assign `m_pow = 3/2/1` for rallies.

[`Player::Swing(long spin)`, lines 901-942](https://github.com/nan/cannonsmash/blob/31262b4ae8d0ee9b6e08418250385a4f2850f69a/csmash/Player.cpp#L901-L942) instead:

- sets the forward-swing counter;
- **sets `m_pow = 8` (line 921)**;
- uses `spin < 3` to choose backhand and `spin == 3` to choose forehand (lines 930-933);
- calls style-specific `SwingType` on a predicted ball.

For the active PenAttack implementation, [`SwingType`](https://github.com/nan/cannonsmash/blob/31262b4ae8d0ee9b6e08418250385a4f2850f69a/csmash/PenAttack.cpp#L104-L151) derives shot type/spin from the forecast ball and fore/back state; the formulas using the button's `spin` argument are commented out. Thus left/middle are not two distinct rally power strengths in this path.

[`CalcLevel`, lines 856-891](https://github.com/nan/cannonsmash/blob/31262b4ae8d0ee9b6e08418250385a4f2850f69a/csmash/Player.cpp#L856-L891) applies `level *= m_pow/20 + 0.5`, so ordinary human rally power gives the fixed **0.9 multiplier** before its cap. [`HitBall`, lines 1033-1098](https://github.com/nan/cannonsmash/blob/31262b4ae8d0ee9b6e08418250385a4f2850f69a/csmash/Player.cpp#L1033-L1098) supplies that level to `Ball::TargetToV`, adds position/status error, and calls `Ball::Hit`. The solver's [`vCurrent *= level`](https://github.com/nan/cannonsmash/blob/31262b4ae8d0ee9b6e08418250385a4f2850f69a/csmash/Ball.cpp#L288-L335) is part of a landing/net-clearance solve, not a mouse-racket-speed model. [`Ball::Hit`, lines 191-217](https://github.com/nan/cannonsmash/blob/31262b4ae8d0ee9b6e08418250385a4f2850f69a/csmash/Ball.cpp#L191-L217) simply installs the solved velocity and spin.

Serving is a separate case. The same button block calls `Toss(3/2/1)` and `StartServe(3/2/1)`; [`Ball::Toss`, lines 229-239](https://github.com/nan/cannonsmash/blob/31262b4ae8d0ee9b6e08418250385a4f2850f69a/csmash/Ball.cpp#L229-L239) really does assign the vertical toss velocity from that argument. [`StartServe`](https://github.com/nan/cannonsmash/blob/31262b4ae8d0ee9b6e08418250385a4f2850f69a/csmash/Player.cpp#L992-L1023) uses the button number to select serve spin and sets `m_pow = 0`; serve contact uses its own level/serve solver rather than the rally `m_pow` multiplier.

### Mouse position, drag, target, and network

- Outside forward-swing counters, [`HumanController.cpp:139-146`](https://github.com/nan/cannonsmash/blob/31262b4ae8d0ee9b6e08418250385a4f2850f69a/csmash/HumanController.cpp#L139-L146) maps **absolute pointer displacement from screen center** to player planar velocity, divided by 4. It is not integrating raw mouse speed into racket or ball speed.
- During forward-swing counters, [`HumanController.cpp:128-147`](https://github.com/nan/cannonsmash/blob/31262b4ae8d0ee9b6e08418250385a4f2850f69a/csmash/HumanController.cpp#L128-L147) stops replacing player velocity and computes `m_dragX/Y` as current-minus-start pointer position. The getters exist in [`HumanController.h:44-57`](https://github.com/nan/cannonsmash/blob/31262b4ae8d0ee9b6e08418250385a4f2850f69a/csmash/HumanController.h#L44-L57), but have no gameplay caller in 0.7.0.
- [`GetModifiedTarget`, lines 839-843](https://github.com/nan/cannonsmash/blob/31262b4ae8d0ee9b6e08418250385a4f2850f69a/csmash/Player.cpp#L839-L843) only copies `m_target`. Keyboard placement is set by [`MoveTarget`](https://github.com/nan/cannonsmash/blob/31262b4ae8d0ee9b6e08418250385a4f2850f69a/csmash/HumanController.cpp#L301-L369), not mouse drag.
- [`SetSwing`](https://github.com/nan/cannonsmash/blob/31262b4ae8d0ee9b6e08418250385a4f2850f69a/csmash/Player.cpp#L810-L818) copies already-decided network swing state; [`ReadSwing`](https://github.com/nan/cannonsmash/blob/31262b4ae8d0ee9b6e08418250385a4f2850f69a/csmash/Network.cpp#L538-L558) supplies it. It is synchronization, not an alternate local mouse-power path.
- The pointer is eased 1/16 toward center each tick by [`Event::SetNextMousePointer`](https://github.com/nan/cannonsmash/blob/31262b4ae8d0ee9b6e08418250385a4f2850f69a/csmash/Event.cpp#L838-L847). Camera offsets/look-at do not feed `HitBall`; the camera is derived from player position and look-at in [`SoloPlay.cpp:190-198`](https://github.com/nan/cannonsmash/blob/31262b4ae8d0ee9b6e08418250385a4f2850f69a/csmash/SoloPlay.cpp#L190-L198).

## Version history: what actually changed

| Version/source | Rally power behavior | Mouse-speed power? |
|---|---|---|
| Official **0.4.4** tarball | `PenAttack::Swing(long power, double spin)` sets `m_pow = power-1` (`PenAttack.cpp:75-83`); buttons supply 1/2/3. Power also influences then-active spin formulas. | No direct pointer-velocity term found. |
| Development [`e962b36` (2000-08-15, “version 0.4.4+”)](https://github.com/nan/cannonsmash/commit/e962b369c185ea41126a2652c162b895a618e166) | Changes `Swing` to initialize `m_pow=0` and adds held-button `m_pow++`, capped at 10 during counters 11-20. | Charge depends on button-held ticks, not pointer delta/speed. |
| Official **0.4.5** and **0.4.6** tarballs | Confirm the shipped hold-charge behavior: `Player.cpp:631-636` in 0.4.5 and `Player.cpp:652-657` in 0.4.6; `Swing` starts at zero (`PenAttack.cpp:75-83`). `level *= m_pow/20+0.5` makes held duration affect outgoing trajectory (`PenAttack.cpp:185` in 0.4.5; `:318` in 0.4.6). | No: this is **hold duration**, up to roughly the nine forward-swing ticks, not faster mouse movement. |
| Development [`8f3aa52` (2000-10-25, “V0.4.7 candidate”)](https://github.com/nan/cannonsmash/commit/8f3aa52f3bd0ea61310d3c4b4330873077625373) | Sets `m_pow=8` and wraps the old increment in `#if 0`. | No. |
| Official **0.4.7** tarball | Confirms this shipped immediately: `PenAttack.cpp:76-84` sets 8; `Player.cpp:669-677` disables the old increment. | No. |
| Official **0.6.6** tarball | Same fixed 8 in each style (e.g. `PenAttack.cpp:84-113`). Drag is only assigned/logged/copied; active target modification is disabled. | No direct path found. |
| Git **0.7.0**, `31262b4` | Same fixed 8 and dead drag data described above. | **No direct path.** |

The held-button increment was eventually deleted from disabled code in 2002. Some AI/controller and demo/opening paths explicitly override power (for example difficulty-dependent AI power), which is separate from human mouse input.

## The official tutorial contradiction

The official tutorial's `Howto5` bitmap says:

> “Click left mouse button to hit by backhand and right mouse button to hit by forehand. You can add spin to the ball by dragging the mouse while swinging.”

The same text is present in the official 0.6.6 tarball and the 0.7.0 checkout ([`Howto5.pbm`](https://github.com/nan/cannonsmash/blob/31262b4ae8d0ee9b6e08418250385a4f2850f69a/csmash/images/Howto5.pbm)); Git shows the instruction already present in 2002 tutorial assets. [`HowtoView.cpp:99-106`](https://github.com/nan/cannonsmash/blob/31262b4ae8d0ee9b6e08418250385a4f2850f69a/csmash/HowtoView.cpp#L99-L106) proves these bitmaps are the in-game tutorial text. `Howto6` separately describes middle-click cut and clicking again as a served ball falls.

The tutorial **is authoritative evidence of what the game told players**, but its drag-spin sentence does not match the active C++ path examined here. It should be treated as unimplemented or stale instruction, not silently used to infer working mouse-speed power. A nearby Japanese source comment at [`HumanController.cpp:116-125`](https://github.com/nan/cannonsmash/blob/31262b4ae8d0ee9b6e08418250385a4f2850f69a/csmash/HumanController.cpp#L116-L125) discusses freezing velocity for multiplayer synchronization and says that this approach might not be usable **if** drag after a swing were used to control ball spin—further evidence that drag-spin was contemplated, not proof it was completed.

The demo can also mislead analysis if treated as ordinary gameplay. In hit stages, [`Howto.cpp:259-288`](https://github.com/nan/cannonsmash/blob/31262b4ae8d0ee9b6e08418250385a4f2850f69a/csmash/Howto.cpp#L259-L288) calls `Swing(...)` and then directly assigns `m_pow = 10`; it animates scripted mouse state separately. That override bypasses normal human input and does not consume drag.

## Why “moving faster made shots harder” can still be a valid recollection

The following are supported indirect mechanisms, not speculation about a hidden formula:

1. **Position before the freeze.** Mouse position sets player velocity; [`Player::Move`](https://github.com/nan/cannonsmash/blob/31262b4ae8d0ee9b6e08418250385a4f2850f69a/csmash/Player.cpp#L495-L580) tests contact before controller input and integrates the existing velocity. Better or worse resulting contact position changes hit eligibility, `diff`/level, and error (`CalcLevel`, `HitBall`, and [`AddError`](https://github.com/nan/cannonsmash/blob/31262b4ae8d0ee9b6e08418250385a4f2850f69a/csmash/Player.cpp#L1109-L1141)).
2. **Timing and forecast.** Clicking releases the automatic backswing; `Swing` forecasts the ball and chooses fore/back and style. Different click timing can therefore produce a different normal/drive/smash/poke outcome even with identical drag deltas afterward.
3. **Status consequences.** Running, acceleration, early/late swing input, and shot recovery alter status through [`Player::Move`, lines 661-679](https://github.com/nan/cannonsmash/blob/31262b4ae8d0ee9b6e08418250385a4f2850f69a/csmash/Player.cpp#L661-L679) and [`AddStatus`](https://github.com/nan/cannonsmash/blob/31262b4ae8d0ee9b6e08418250385a4f2850f69a/csmash/Player.cpp#L692-L736). Status feeds error and future play. [`AutoMove`](https://github.com/nan/cannonsmash/blob/31262b4ae8d0ee9b6e08418250385a4f2850f69a/csmash/Player.cpp#L1260-L1312) also adjusts approach velocity during the forward swing on assisted difficulties.
4. **Memory across versions or tutorial language.** A player remembering 0.4.5/0.4.6 could be recalling genuine charge-by-holding. A player remembering the later tutorial could reasonably associate dragging with stronger/spun shots even though the active code does not implement that instruction.

Accordingly, the defensible response is **not** “the user imagined it.” It is: “There is no direct mouse-speed-to-power rule in 0.7.0; there was real hold-to-charge power in 0.4.5/0.4.6, official drag-spin documentation, and real indirect mouse-driven position/timing effects. The exact remembered behavior may depend on version and on what ‘power’ meant perceptually.”
