# Performance and stability verification

These are development measurements, not a promise for every GPU. Run the same
command on the intended target to compare quality presets.

## Software OpenGL example

Environment: Linux, Mesa llvmpipe (LLVM 20.1.2), 960x640, original animated
players, `-mute -benchmark-frames 90 -fps 1000`, 30 warmup frames. This is a
single representative run; frame-time percentiles matter more than an averaged
FPS label.

| Preset | Actual MSAA | Mean frame | p50 | p95 | p99/max |
|---|---:|---:|---:|---:|---:|
| LOW | off | 8.372 ms | 7.979 | 10.583 | 13.857 |
| BALANCED | on | 20.885 ms | 18.988 | 25.471 | 26.022 |
| HIGH | on | 21.081 ms | 19.500 | 25.907 | 27.830 |

LOW was about 2.5x faster than HIGH by mean frame time in this environment.
Balanced/high were close because MSAA and pixel shading dominate this workload;
their remaining geometry/detail differences are not a guaranteed speedup. No
actual low-power hardware has been certified yet.

LOW reduces distant arena draw calls, shadow tessellation, trail/impact effects
and target-ring segments, and requests no MSAA at startup. It retains the
original players, ball shadow and target marker. MSAA cannot be changed on an
existing raylib context, so its preset component applies on the next launch.
No presentation preset is a simulation setting.

## Commands

```sh
make build
for q in 0 1 2; do
  xvfb-run -a -s '-screen 0 960x640x24' env LIBGL_ALWAYS_SOFTWARE=1 \
    ./build/csmash -mute -benchmark-quality "$q" -benchmark-frames 300 \
    -width 960 -height 640 -fps 1000
done

go test ./internal/sim -run LongMatchSoak -v
go test ./...
```

The frame benchmark runs a real app/render loop, not an empty court. Its
wall-clock-driven number of simulation ticks can differ by preset. That is not
a gameplay divergence; deterministic input replays use `Match.Step` directly.

## Soak coverage and limits

The deterministic soak exercises every near/far combination of PenAttack,
PenDrive and ShakeCut at 5, 11 and 21 points, reconstructing three matches per
scenario. All 27 scenarios complete within the test budget, with finite state,
valid scores/events, progress checks and deterministic repeat runs. The suite
also checks idle-state invariants without incorrectly requiring an idle human
to serve.

The reactive input program releases automatic backswings and exercised 3,592
rally hits, including 1,808 human returns and all four serve types, across the 27 configurations. This
is not a substitute for recorded real mouse/button traces or direct C++
differential traces; those remain high-priority fidelity work. See `SOAK.md`
for exact assertions, results and limitations.
