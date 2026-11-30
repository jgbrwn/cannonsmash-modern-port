# CannonSmash Modern brand icon

Original, lightweight GPL-2.0-or-later artwork; see [LICENSE.txt](LICENSE.txt).
The motif combines a coral paddle, cream ball, mint net and blue table over the
application's ink-colored background. All shapes use the same 1024-unit SVG
coordinate space so the mark remains recognizable at 16×16. There is no text,
external image, font, stock artwork or AI-generated source.

## Source and generated files

- `icon.svg` is the hand-authored vector source.
- `icon.png` is 1024×1024 RGBA. `icon-{16,24,32,48,64,128,256,512}.png`
  provide native UI/package sizes. All PNGs have transparent outer corners.
- `icon.ico` contains PNG-compressed RGBA frames at 16, 24, 32, 48, 64, 128
  and 256 pixels. `packaging/windows/csmash.rc` refers to this file.
- `icon.icns` contains 11 standard PNG chunks: legacy 16/32/64 icons,
  128/256/512/1024 icons and the corresponding Retina representations.

The checked-in derivatives are intentionally committed so native release jobs
do not need Python, Pillow, ImageMagick or macOS `iconutil`.

## Regenerate and verify

From the repository root, with Python 3.10 or newer:

```sh
python3 -m venv .venv
.venv/bin/pip install Pillow==11.3.0
.venv/bin/python tools/generate-icons --check
```

After editing `icon.svg`, run the same command without `--check`. The script
uses only Python's standard library plus Pillow. Its small SVG-subset renderer
is specific to this icon and reads the actual SVG geometry; it does not invoke
an external renderer or download anything. A 4× surface and Lanczos reduction
provide antialiasing. `--output-dir /tmp/icons` writes a disposable copy.

`--check` requires byte-identical outputs and validates PNG dimensions, the
complete ICO directory and each decoded ICO frame, ICNS magic/file length,
all chunk bounds/types and each decoded ICNS image. ICNS uses a standard
big-endian container writer in the script; `iconutil` is not required.

## Native packaging

- **Windows:** in the MinGW-w64 environment, `windres` turns
  `packaging/windows/csmash.rc` into `cmd/csmash/csmash_windows_amd64.syso`.
  The target suffix makes `go build` link the object automatically. CI creates
  it only on Windows; never check it in or use it as a Linux PE resource.
- **macOS:** `packaging/Info.plist` sets `CFBundleIconFile` to `icon.icns`;
  `scripts/package-release.sh` copies it into `Contents/Resources`.
- **Linux:** the package script copies `packaging/linux/cannonsmash-modern.desktop`
  and installs hicolor PNGs/SVG under the archive's `share/` directory.
  For a per-user install from an extracted package, run from that directory:

  ```sh
  cp share/applications/cannonsmash-modern.desktop ~/.local/share/applications/
  cp -R share/icons/hicolor ~/.local/share/icons/
  # Ensure csmash is on PATH, or change Exec= to its absolute path.
  ```

Regeneration and native package verification should be run after any brand
source change. Do not edit `docs/screenshots/` for this asset-only update.
