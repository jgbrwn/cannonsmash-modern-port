# Source and asset provenance

## Authoritative upstream

- Repository: <https://github.com/nan/cannonsmash>
- Revision audited: `31262b4ae8d0ee9b6e08418250385a4f2850f69a`
- Version in `csmash/ttinc.h`: 0.7.0
- Original author: Kanna Yoshihiro and contributors listed in `csmash/CREDITS`
- Source notices: GPL-2.0-or-later; `csmash/COPYING` is copied to this project's `LICENSE`.

The local `reference/` checkout is an ignored development reference, not a submodule or required build dependency. Product code retains source-function comments so the original can be fetched independently for verification.

## Bundled original assets

`assets/wav/` contains byte-for-byte PCM WAV files from `csmash/wav/`: racket, table, click, score calls and number voices. No resampling or content edits have been applied. Localized French and Portuguese voices are not yet bundled.

`assets/Parts/` contains original model and animation assets selected from `csmash/Parts/`. The normal player renderer uses ASCII DAT meshes, center affine tracks and quaternion tracks. It does not use `.parts` files, despite the format's common description. Refer to the loader and fidelity ledger for exact selected files and any integration limitations.

## Modern replacements

The court, HUD, shader, temporary procedural player art and application design are new work in this repository. The interim UI fonts are unmodified DejaVu Sans files from the host distribution, renamed `InterimSans*.ttf`; their original copyright and license are included at `assets/fonts/LICENSE-DejaVu.txt`.

## License notes

The original source files explicitly grant GPL version 2 or later. The port and original game assets are treated as GPL-2.0-or-later for distribution. Original notices and credits are preserved in `NOTICE` and `LICENSE`. `parts.cpp` contains a separate ESESoft BSD-style code notice; this does not establish a separate permissive license for all game assets, so no such claim is made here.

Third-party Go dependencies retain their own licenses. Raylib-go bundles raylib at build time; release packaging must include appropriate dependency notices and comply with the GPL corresponding-source requirements.

## Reference material not used as authority

<https://github.com/jgbrwn/cannonsmash-web> was inspected as a secondary architectural reference. Its simpler Euler-style integrator is not the original `Ball::Move`; this port implements the C++ analytic exponential equations directly.
