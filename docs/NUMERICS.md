# Floating-point fidelity and platform determinism

The default simulation intentionally uses double-precision Go arithmetic with
original C++ `float` casts at the documented constants and expressions. The
same binary and input sequence is deterministic; replay and soak tests compare
complete snapshots exactly on that same platform.

Native `math.Exp`/trigonometric code generation is **not bit-identical across
all operating systems and CPU architectures**. Native Apple Silicon macOS CI
showed this concrete one-tick no-spin difference versus the Linux reference:

| Component | Linux | macOS arm64 | Absolute delta |
|---|---:|---:|---:|
| x position | 0.10999250352511325 | 0.109992503525114 | ~7.5e-16 |
| y position | -0.9600299858995456 | -0.960029985899544 | ~1.6e-15 |
| z position | 0.9194952519707694 | 0.919495251970769 | ~4.4e-16 |

Analytic physics golden tests therefore use a documented `1e-12` absolute
tolerance: enough to catch wrong formulas or lost float casts without
requiring a particular libm's last bits. The same-platform replay tests remain
bit-exact. The historical pre-style PenAttack hash is retained as a fixed
regression on Linux and Windows, but is not falsely asserted against a
Linux-generated value on macOS. Over long simulations, small floating-point
differences can change contact/AI branches and therefore the eventual hash.

This is **not evidence of a gameplay bug or of exact cross-platform lockstep**.
It is a known constraint for Phase 2. Before choosing lockstep/rollback,
prototype and measure cross-CPU/network divergence. If bit-exact deterministic
network simulation is required, evaluate explicitly reproducible transcendental
approximations and/or quantization, with original-source differential tests.
Do not introduce such approximations casually during the desktop port: they
would change the very mechanics being preserved.
