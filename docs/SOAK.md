# Deterministic match soak

`internal/sim/soak_test.go` runs long, headless matches through the same public
`Input`, `Match.Step`, and `Snapshot` API used by the frontend. It does not
inject balls, repair rallies, or add production debug hooks.

Run the soak and its per-configuration reports with:

```sh
go test -count=1 -run 'TestLongMatchSoak|TestClassicLongMatchSoak|TestIdleMatchSoak' -v ./internal/sim
```

Run all simulation tests, including deterministic replay checks, with:

```sh
go test -count=1 ./internal/sim
```

## Coverage and assertions

The driven test covers all nine near/far style pairings at 5, 11, and 21 points,
with three completed games requested per configuration. A deterministic,
reactive input schedule varies mouse movement, target keys, all three swing
powers, and serve types. It supplies swing edges to release the original
automatic backswing, so the soak exercises human returns rather than merely
watching the CPU win one-sided games. A new match replaces each `GameOver`
match. Work is bounded at 100,000 ticks and three matches per configuration.

Every stepped snapshot is checked for:

- finite ball position, velocity, and spin;
- finite player position, velocity, target, spin, and stamina;
- valid ball status (0–8 or the original -1 through -100 dead countdown),
  player side/style, stamina status, swing counter/type, and swing error;
- nonnegative scores, valid service side, and consistent game-over winner and
  point threshold (including the original no-deuce five-point rule);
- score deltas that agree exactly with point events and point winners;
- exactly one matching game-end event on transition to game over;
- advancement by exactly one simulation tick, and frozen state at game over.

The driver also rejects actual non-progress: an uninterrupted live-ball episode
without a hit/serve is limited to 1,200 ticks, a driven human service wait to
120 ticks, and a CPU service wait to 2,000 ticks. Hits and serves reset the live
episode counter, so a long legal rally is not itself a failure. Per-run logs
include serves, human and total hits, points, longest waits, and a full-state
replay digest.

`TestLongMatchSoakDeterministicReplay` repeats 6,000-tick driven runs for every
style at all three point counts and compares their digests and totals.
`TestIdleMatchSoakIsDiagnostic` checks invariants for 3,000 idle ticks per style
and point count, but only logs completion state: waiting forever for the first
human serve is valid original behavior, not a broken match.

## Classic all-style coverage

`TestClassicLongMatchSoak` runs all nine near/far style pairings through the
official 0.6.6 path. It uses the old three-button serve model rather than the
0.7 Space cycle and applies the same finite-state, legal-status, scoring,
progress and event checks. The current run drove **129,640 ticks**, **1,124
hits** including **544 human returns**, and **66 human serves**. Completed
serves covered all three button-selected spins (23/23/20). Eight configurations
completed their requested game; ShakeCut versus ShakeCut remained in active
play at its 30,000-tick budget (eight points, 285 hits) without an invariant or
progress failure. This is reported explicitly rather than counted as completed.

## Results with the current deterministic input driver

With the production sources at `c7518bd` and the deterministic input
schedule in the test, the 27 driven configurations completed all 81 games in
585,505 stepped ticks. They produced 1,424 points, 1,024 serves, and 3,592 rally
hits, of which 1,808 were human returns. Every configuration had human returns
and none exhausted its tick budget. The longest configuration used 74,036
ticks. The largest uninterrupted live-ball episode was 468 ticks; the longest
CPU service wait was 324 ticks. Completed human serves covered all four types
(108 normal, 93 backspin, 88 sidespin I, 81 sidespin II).

One run had a 2,505-tick interval
without a point while rallies continued. This is why total no-point duration is
reported but is not treated as a universal stall threshold. Idle runs all stayed
at 0–0 in status 8 waiting for the initial human serve, as expected.

On the development VM, the three soak tests together took about 9.9 seconds
(`go test -count=1`); the complete `internal/sim` suite took about 10 seconds.
No non-finite state, negative score, invalid status, replay divergence, or
impossible service/live-ball stall was observed. These are fixed-seed results,
not golden fingerprints: changing an input schedule or an intentional physics
change will legitimately change the logged totals and digests.
