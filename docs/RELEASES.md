# Native builds and releases

## For players

Download the matching archive from GitHub Releases:

| Platform | Package | Start |
|---|---|---|
| Windows 10/11, 64-bit Intel/AMD | `*-windows-amd64.zip` | `csmash.exe` |
| macOS 13+ (Ventura), Apple Silicon | `*-macos-arm64.zip` | `CannonSmash Modern.app` |
| Linux, 64-bit Intel/AMD | `*-linux-amd64.tar.gz` | `./csmash` |

Every archive contains the self-contained game assets, `START-HERE.txt`,
project license/notices, dependency licenses and selected fidelity documents.
No Go compiler, original game installation, or asset download is needed.

**Preview status:** early single-player development builds, not a finished
replacement for every original mode. Training, replays and networking remain
future work. Graphics and sound hardware still need desktop playtesting;
headless CI cannot certify the feel of mouse input or speaker output.

macOS packages are native **Apple Silicon (arm64)**, unsigned and unnotarized.
Go 1.27 requires macOS 13 or later, so the app declares that minimum explicitly.
If macOS blocks an unsigned downloaded app, use Finder's standard security
prompts or `xattr -dr com.apple.quarantine '/path/to/CannonSmash Modern.app'`
only after verifying the SHA-256 checksum. Do not bypass security for an
untrusted download. Intel macOS and Windows ARM64 builds are not currently
published. Linux requires a desktop OpenGL driver and the host window-system
libraries; LOW quality is available in Options.

## Next preview

`v0.1.0-preview.2` adds the default **0.6.6 Classic compatibility preview**
(old solo-match physics, serves, returns, status and three CPU styles), the
selectable/sticky pinned 0.7.0 snapshot, hidden in-play cursor, fullscreen
option, first-person default and refreshed docs/screenshots. Classic is not
claimed to be an exact complete 0.6.6 application; see `CLASSIC-066.md` in the
package. This section must be updated with artifact-verification results after
the tagged CI run; do not imply publication before it succeeds.

## Published preview

[v0.1.0-preview.1](https://github.com/jgbrwn/cannonsmash-modern-port/releases/tag/v0.1.0-preview.1)
is the first public native preview. Its Windows x64, macOS arm64, Linux x64
and exact-source archives were downloaded from GitHub Releases and checked
against the published combined SHA-256 file. The extracted Linux binary
passed an isolated Xvfb/OpenGL launch test. Native Windows and macOS CI
passed full tests, native-format checks and archive byte-comparison; physical
Windows/macOS graphics, mouse and audio playtesting remains outstanding.

## Workflow

CI builds each OS on its native GitHub-hosted runner. This is deliberate:
raylib-go uses CGo, OpenGL and native desktop/audio frameworks, so claiming a
cross-compiled executable is not equivalent to producing a native build.

- Every push and pull request: formatting, vet, full tests and native Linux build.
- Linux also runs a real Xvfb/llvmpipe OpenGL smoke test.
- Windows, macOS and Linux jobs test/build/package native binaries as artifacts.
- A `v*` tag publishes all three packages and combined SHA-256 checksums as a
  prerelease. Preview tags communicate the current development status.
- Actions are pinned to full commit SHAs, not mutable version tags.

To cut a preview release after updating release notes and version metadata:

```sh
git tag -a v0.1.0-preview.2 -m 'CannonSmash Modern v0.1.0 preview 2'
git push origin main v0.1.0-preview.2
```

Watch **Actions → CI**. When all jobs pass, the prerelease has separate
Windows/macOS/Linux downloads. CI-built does not imply that every platform has
had an interactive graphics/audio playtest; keep the README status accurate.

To package a local native build:

```sh
go build -trimpath -o build/csmash ./cmd/csmash
scripts/package-release.sh local linux amd64 build/csmash dist
```

Use `macos arm64` on Apple Silicon macOS or `windows amd64` in the Windows
MSYS2 MinGW64 environment. Do not use the Linux package script to manufacture
an untested foreign-OS executable. Package version strings become filenames,
not in-game version metadata; keep `packaging/Info.plist` in sync for macOS.

## Maintenance

When gameplay, controls, settings or visuals change, update the README and
relevant fidelity documents in the same change. Replace screenshots in
`docs/screenshots/` when the visible interface changes. Regenerate a Linux
archive with the packaging script after license or notice changes and inspect
its contents before publishing. Keep release packages aligned with the tagged
source revision, not a later working tree.
