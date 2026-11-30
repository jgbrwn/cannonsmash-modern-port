# Dependency and component notices

The game itself and original/new game assets are GPL-2.0-or-later; see LICENSE
and NOTICE at the package root. Third-party code retains its own licenses.
The following are the exact notices for the versions recorded in `go.mod`:

- raylib-go v0.63.0: `raylib-go.txt` (Milan Nikolic, zlib).
- raylib 6.2 bundled by that binding: `raylib.txt` (Ramon Santamaria, zlib).
- purego v0.10.2: `purego.txt` (Apache-2.0).
- ffi v0.8.0: `ffi.txt` (MIT).
- GLFW bundled by raylib: `glfw.md` (zlib).
- miniaudio bundled by raylib: `miniaudio.txt` (public domain / MIT-0 choice).
- stb image/truetype/resize/write and dr_wav components: corresponding `stb_*`
  and `dr_wav.txt` notices (public domain / MIT choices as stated).
- GLAD/Khronos declarations: `glad-khrplatform.txt`.
- Original CannonSmash CREDITS and ESESoft parts notice: corresponding files.
- DejaVu Sans 2.37: `DejaVu-fonts.txt` contains the complete embedded
  Bitstream/Arev notices; `DejaVu-source-provenance.txt` records the unmodified
  Debian source/package provenance in release archives.

Sources: <https://github.com/gen2brain/raylib-go/tree/aa2eb8968eea83ed735a9d8a03adf7c079dd9290/raylib>,
<https://github.com/ebitengine/purego/tree/v0.10.2>, and
<https://github.com/jupiterrider/ffi/tree/v0.8.0>. Dependency licenses are
not relicensed under the GPL; they are reproduced alongside it. When updating
dependencies, regenerate these notices from the new module versions and
review raylib's compiled-in third-party components again.
