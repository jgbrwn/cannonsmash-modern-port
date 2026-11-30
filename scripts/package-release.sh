#!/usr/bin/env bash
# Package a native, already-built desktop binary with all notices. Run on the
# target OS: CGo raylib binaries are not portable across operating systems.
set -euo pipefail
ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
VERSION=${1:?usage: scripts/package-release.sh VERSION OS ARCH BINARY [OUTPUT_DIR]}
OS=${2:?target OS: linux macos windows}
ARCH=${3:?target architecture: amd64 arm64}
BINARY=${4:?path to native binary}
OUTPUT=${5:-"$ROOT/dist"}
# zip runs inside STAGE. Resolve a caller's relative output directory first,
# or dist/archive.zip would incorrectly mean STAGE/dist/archive.zip.
mkdir -p "$OUTPUT"
OUTPUT=$(CDPATH= cd -- "$OUTPUT" && pwd)
if command -v cygpath >/dev/null 2>&1; then
  OUTPUT=$(cygpath -am "$OUTPUT")
fi
case "$OS" in linux|macos|windows) ;; *) echo "unsupported OS: $OS" >&2; exit 2;; esac
case "$ARCH" in amd64|arm64) ;; *) echo "unsupported architecture: $ARCH" >&2; exit 2;; esac
case "$VERSION" in *[!A-Za-z0-9._-]*|'') echo "unsafe version: $VERSION" >&2; exit 2;; esac
[ -f "$BINARY" ] || { echo "native binary not found: $BINARY" >&2; exit 1; }
STAGE=$(mktemp -d "${TMPDIR:-/tmp}/csmash-package.XXXXXX")
trap 'rm -rf "$STAGE"' EXIT
NAME="cannonsmash-modern-${VERSION}-${OS}-${ARCH}"
PACKAGE="$STAGE/$NAME"
umask 022
mkdir -p "$PACKAGE/licenses"
for file in LICENSE NOTICE README.md; do cp "$ROOT/$file" "$PACKAGE/$file"; done
cp "$ROOT/packaging/README.txt" "$PACKAGE/START-HERE.txt"
cp "$ROOT"/licenses/* "$PACKAGE/licenses/"
cp "$ROOT/assets/fonts/LICENSE-DejaVu.txt" "$PACKAGE/licenses/DejaVu-source-provenance.txt"
cp "$ROOT/assets/branding/LICENSE.txt" "$PACKAGE/licenses/Branding.txt"
mkdir -p "$PACKAGE/docs"
cp "$ROOT"/docs/{ARCHITECTURE,AUDIO,CLASSIC-066,MOUSE-INVESTIGATION,PROVENANCE}.md "$PACKAGE/docs/"
find "$PACKAGE" -type f -exec chmod 0644 {} +
if [ "$OS" = macos ]; then
  APP="$PACKAGE/CannonSmash Modern.app"
  mkdir -p "$APP/Contents/MacOS" "$APP/Contents/Resources"
  cp "$BINARY" "$APP/Contents/MacOS/csmash"
  chmod 755 "$APP/Contents/MacOS/csmash"
  cp "$ROOT/packaging/Info.plist" "$APP/Contents/Info.plist"
  cp "$ROOT/assets/branding/icon.icns" "$APP/Contents/Resources/icon.icns"
else
  cp "$BINARY" "$PACKAGE/csmash"
  [ "$OS" != windows ] || mv "$PACKAGE/csmash" "$PACKAGE/csmash.exe"
  if [ "$OS" = windows ]; then chmod 755 "$PACKAGE/csmash.exe"; else chmod 755 "$PACKAGE/csmash"; fi
fi
if [ "$OS" = linux ]; then
  # The package is directly runnable; these files also let a user or distro
  # install the launcher and hicolor icon without renaming source assets.
  mkdir -p "$PACKAGE/share/applications" "$PACKAGE/share/icons/hicolor"
  cp "$ROOT/packaging/linux/cannonsmash-modern.desktop" "$PACKAGE/share/applications/"
  for size in 16 32 48 64 128 256 512; do
    destination="$PACKAGE/share/icons/hicolor/${size}x${size}/apps"
    mkdir -p "$destination"
    cp "$ROOT/assets/branding/icon-${size}.png" "$destination/cannonsmash-modern.png"
  done
  mkdir -p "$PACKAGE/share/icons/hicolor/scalable/apps"
  cp "$ROOT/assets/branding/icon.svg" "$PACKAGE/share/icons/hicolor/scalable/apps/cannonsmash-modern.svg"
fi
# Normalize packaged data after adding native metadata and icon resources.
find "$PACKAGE" -type f ! -name csmash ! -name csmash.exe -exec chmod 0644 {} +
if [ "$OS" = linux ]; then
  ARCHIVE="$OUTPUT/$NAME.tar.gz"
  tar -C "$STAGE" -czf "$ARCHIVE" "$NAME"
else
  command -v zip >/dev/null
  ARCHIVE="$OUTPUT/$NAME.zip"
  (CDPATH= cd -- "$STAGE" && zip -q -r "$ARCHIVE" "$NAME")
fi
if command -v sha256sum >/dev/null 2>&1; then
  ( CDPATH= cd -- "$OUTPUT" && sha256sum "$NAME".* > "SHA256SUMS-${OS}-${ARCH}" )
elif command -v shasum >/dev/null 2>&1; then
  ( CDPATH= cd -- "$OUTPUT" && shasum -a 256 "$NAME".* > "SHA256SUMS-${OS}-${ARCH}" )
else
  echo "SHA-256 checksum tool not found" >&2
  exit 1
fi
printf '%s\n' "$ARCHIVE"
